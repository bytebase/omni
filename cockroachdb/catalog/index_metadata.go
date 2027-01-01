package catalog

import (
	"fmt"
	"slices"
	"strings"

	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/idxtype"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"
	"google.golang.org/protobuf/proto"

	metadatapb "github.com/bytebase/omni/metadata"
)

// SetIndexParts sets the parts of index that its CREATE INDEX states, but for
// its name.
func SetIndexParts(index *metadatapb.IndexMetadata, n *tree.CreateIndex) {
	index.Unique = n.Unique
	index.Type = "btree"
	switch n.Type {
	case idxtype.INVERTED:
		index.Type = "gin"
	case idxtype.VECTOR:
		index.Type = "cspann"
	}
	index.Expressions, index.Descending, index.OpclassNames, index.OpclassDefaults = nil, nil, nil, nil
	for i := range n.Columns {
		elem := &n.Columns[i]
		expression := elem.Column.String()
		if elem.Expr != nil {
			expression = tree.AsString(elem.Expr)
		}
		index.Expressions = append(index.Expressions, expression)
		index.Descending = append(index.Descending, elem.Direction == tree.Descending)
		index.OpclassDefaults = append(index.OpclassDefaults, elem.OpClass == "")
		class := ""
		if elem.OpClass != "" {
			class = elem.OpClass.String()
		}
		index.OpclassNames = append(index.OpclassNames, class)
	}
	if !slices.Contains(index.OpclassDefaults, false) {
		index.OpclassNames, index.OpclassDefaults = nil, nil
	}
	index.StoringColumns = nil
	for _, column := range n.Storing {
		index.StoringColumns = append(index.StoringColumns, string(column))
	}
	setClauses(index, n)
	index.Predicate = ""
	if n.Predicate != nil {
		index.Predicate = tree.AsString(n.Predicate)
	}
}

// SetIndexStorage sets the storage parameters and partitions of an index that
// its table states: the catalogs state neither, but for the bucket_count of a
// hash-sharded index.
func SetIndexStorage(index *metadatapb.IndexMetadata, params tree.StorageParams, partition *tree.PartitionByIndex) {
	n := parseClauses(index)
	if n == nil {
		return
	}
	if len(params) > 0 {
		n.StorageParams = params
	}
	n.PartitionByIndex = partition
	setClauses(index, n)
}

// setClauses sets what the CREATE INDEX of an index states beside its keys,
// stored columns and predicate.
func setClauses(index *metadatapb.IndexMetadata, n *tree.CreateIndex) {
	index.Options, index.Clauses = nil, nil
	if n.Sharded != nil {
		index.Clauses = append(index.Clauses, "USING HASH")
		if n.Sharded.ShardBuckets != nil && n.Sharded.ShardBuckets != (tree.DefaultVal{}) {
			index.Options = append(index.Options, "bucket_count="+tree.AsString(n.Sharded.ShardBuckets))
		}
	}
	for _, param := range n.StorageParams {
		index.Options = append(index.Options, param.Key+"="+tree.AsString(param.Value))
	}
	if n.Sharded != nil && !slices.ContainsFunc(index.Options, func(option string) bool { return strings.HasPrefix(option, "bucket_count=") }) {
		// CockroachDB stores a hash-sharded index's default bucket count.
		index.Options = append(index.Options, "bucket_count=16")
	}
	if n.PartitionByIndex.ContainsPartitions() {
		index.Clauses = append(index.Clauses, strings.TrimSpace(tree.AsString(n.PartitionByIndex)))
	}
	index.Visible = n.Invisibility.Value < 1
	switch {
	case n.Invisibility.Value == 1:
		index.Clauses = append(index.Clauses, "NOT VISIBLE")
	case n.Invisibility.Value > 0:
		index.Clauses = append(index.Clauses, fmt.Sprintf("VISIBILITY %.2f", 1-n.Invisibility.Value))
	}
}

// clausesText writes the options and clauses of an index held by its parts. A
// statement has its options after its other clauses but for its visibility.
func clausesText(index *metadatapb.IndexMetadata) string {
	var clauses, visibility []string
	for _, clause := range index.Clauses {
		switch {
		case clause == withoutIndexClause:
			// It stands in the constraint, not in a CREATE INDEX.
		case clause == "NOT VISIBLE" || strings.HasPrefix(clause, "VISIBILITY "):
			visibility = append(visibility, clause)
		default:
			clauses = append(clauses, clause)
		}
	}
	if len(index.Options) > 0 {
		options := make([]string, len(index.Options))
		for i, option := range index.Options {
			name, value, _ := strings.Cut(option, "=")
			options[i] = tree.AsString(tree.NewDString(name)) + " = " + value
		}
		clauses = append(clauses, "WITH ("+strings.Join(options, ", ")+")")
	}
	text := ""
	for _, clause := range append(clauses, visibility...) {
		text += " " + clause
	}
	return text
}

// parseClauses parses the options and clauses of an index held by its parts,
// and returns nil when they do not parse.
func parseClauses(index *metadatapb.IndexMetadata) *tree.CreateIndex {
	stmt, err := parseOne("CREATE INDEX i ON t (c)" + clausesText(index))
	if err != nil {
		return nil
	}
	n, _ := stmt.(*tree.CreateIndex)
	return n
}

// upgradedIndex returns an index by its parts: index itself, or with the parts
// of the CREATE INDEX that an older sync stored.
func upgradedIndex(index *metadatapb.IndexMetadata) *metadatapb.IndexMetadata {
	if index.GetDefinition() == "" {
		return index
	}
	upgraded := proto.CloneOf(index)
	upgraded.Definition = ""
	if stmt, err := parseOne(index.Definition); err == nil {
		if n, ok := stmt.(*tree.CreateIndex); ok {
			SetIndexParts(upgraded, n)
			upgraded.Unique = index.Unique
		}
	}
	return upgraded
}

// parseIndex returns the CREATE INDEX of an index on schema.table.
func parseIndex(schema, table string, index *metadatapb.IndexMetadata) (*tree.CreateIndex, bool) {
	index = upgradedIndex(index)
	stmt, err := parseOne(indexText(index))
	if err != nil {
		return nil, false
	}
	parsed, ok := stmt.(*tree.CreateIndex)
	if !ok {
		return nil, false
	}
	parsed.Table = tree.MakeTableNameWithSchema("", tree.Name(schema), tree.Name(table))
	parsed.Table.ExplicitCatalog = false
	for _, column := range index.StoringColumns {
		parsed.Storing = append(parsed.Storing, tree.Name(column))
	}
	if index.Predicate != "" {
		if parsed.Predicate, err = crparser.ParseExpr(index.Predicate); err != nil {
			return nil, false
		}
	}
	return parsed, true
}

// indexText is the CREATE INDEX of an index held by its parts, on a table
// named t and without its stored columns and predicate, which stand among its
// clauses.
func indexText(index *metadatapb.IndexMetadata) string {
	var b strings.Builder
	b.WriteString("CREATE ")
	if index.Unique {
		b.WriteString("UNIQUE ")
	}
	method := index.Type
	if method == "" {
		method = "btree"
	}
	keys := make([]string, len(index.Expressions))
	for i, expression := range index.Expressions {
		key := expression
		if !isColumnName(expression) {
			key = "(" + expression + ")"
		}
		if i < len(index.OpclassNames) && index.OpclassNames[i] != "" {
			key += " " + index.OpclassNames[i]
		}
		switch {
		case i < len(index.Descending) && index.Descending[i]:
			key += " DESC"
		case method == "btree" || i < len(index.Expressions)-1:
			// The last key of any other index has no order.
			key += " ASC"
		}
		keys[i] = key
	}
	fmt.Fprintf(&b, "INDEX %s ON t USING %s (%s)", quoteIdent(index.Name), method, strings.Join(keys, ", "))
	b.WriteString(clausesText(index))
	return b.String()
}

// isColumnName reports whether a key of an index is a column's name, not an
// expression.
func isColumnName(expression string) bool {
	parsed, err := crparser.ParseExpr(expression)
	if err != nil {
		return false
	}
	name, ok := parsed.(*tree.UnresolvedName)
	return ok && name.NumParts == 1 && !name.Star
}
