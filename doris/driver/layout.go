package driver

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/doris/ast"
	dorisparser "github.com/bytebase/omni/doris/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// parseStatement parses the one statement a SHOW CREATE form states.
func parseStatement[T ast.Node](stmt string) (T, error) {
	var none T
	file, err := dorisparser.Parse(stmt)
	if err != nil {
		return none, err
	}
	if len(file.Stmts) != 1 {
		return none, fmt.Errorf("%d statements, want one", len(file.Stmts))
	}
	node, ok := file.Stmts[0].(T)
	if !ok {
		return none, fmt.Errorf("unexpected statement %T", file.Stmts[0])
	}
	return node, nil
}

func nodeText(text string, node ast.Node) string {
	loc := ast.NodeLoc(node)
	return text[loc.Start:loc.End]
}

// setTableParts reads from the statement the server states for a table what
// information_schema leaves out or states as something else: a column's
// aggregation, expression and first AUTO_INCREMENT value, its type and its
// default as DDL takes them, the table's layout, partitions and indexes.
// information_schema.table_options has the key and DISTRIBUTED BY too, but its
// bucket count is the one BUCKETS AUTO came to, and table_properties lists
// properties no statement takes, so the layout is read from the statement. The
// statement itself is not kept.
func setTableParts(table *metadatapb.TableMetadata, text string) error {
	text = requoteStatedStrings(text)
	stmt, err := parseStatement[*ast.CreateTableStmt](text)
	if err != nil {
		return err
	}
	if len(stmt.Columns) != len(table.Columns) {
		return fmt.Errorf("%d columns stated, %d in information_schema", len(stmt.Columns), len(table.Columns))
	}
	for i, def := range stmt.Columns {
		column := table.Columns[i]
		if def.Name != column.Name {
			return fmt.Errorf("column %q stated where information_schema has %q", def.Name, column.Name)
		}
		if err := setColumnParts(column, def, text); err != nil {
			return fmt.Errorf("column %q: %w", column.Name, err)
		}
	}
	table.Layout = &metadatapb.TableLayoutMetadata{
		Distribution: distribution(stmt.DistributedBy),
		Properties:   propertyMap(stmt.Properties),
	}
	if key := stmt.KeyDesc; key != nil {
		table.Layout.KeyModel, table.Layout.KeyColumns = key.Type, key.Columns
		table.SortingKeys = quoteBackticks(key.ClusterBy)
	} else {
		// A table with no key of its own holds its rows elsewhere.
		table.Engine = stmt.Engine
	}
	for _, index := range stmt.Indexes {
		table.Indexes = append(table.Indexes, &metadatapb.IndexMetadata{
			Name:        index.Name,
			Type:        strings.ToUpper(index.IndexType),
			Expressions: index.Columns,
			Comment:     index.Comment,
			Options:     indexOptions(index.Properties),
		})
	}
	return setPartitions(table, stmt.PartitionBy, text)
}

var (
	statedDefault      = regexp.MustCompile("(?m)^(  `.* DEFAULT )\"(.*)\"((?: ON UPDATE CURRENT_TIMESTAMP(?:\\(\\d\\))?)?(?: COMMENT \".*\")?,?)$")
	statedIndexComment = regexp.MustCompile(`(?m)^(  INDEX .* COMMENT )'(.*)'(,?)$`)
	unescapedQuote     = regexp.MustCompile(`(?:^|[^\\])(?:\\\\)*"`)
)

// requoteStatedStrings writes the strings of a SHOW CREATE TABLE statement that
// the server states with their quotes as they are, so that the statement parses:
// a default's double quotes, and the single quotes of an index's comment.
func requoteStatedStrings(text string) string {
	text = statedDefault.ReplaceAllStringFunc(text, func(line string) string {
		m := statedDefault.FindStringSubmatch(line)
		if !unescapedQuote.MatchString(m[2]) {
			return line
		}
		return m[1] + "'" + m[2] + "'" + m[3]
	})
	return statedIndexComment.ReplaceAllStringFunc(text, func(line string) string {
		m := statedIndexComment.FindStringSubmatch(line)
		value := strings.ReplaceAll(m[2], `\"`, `"`)
		return m[1] + `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"` + m[3]
	})
}

func setColumnParts(column *metadatapb.ColumnMetadata, def *ast.ColumnDef, text string) error {
	column.Type = nodeText(text, def.Type)
	column.Aggregation = def.AggType
	column.Default = ""
	if column.Nullable {
		column.Default = "NULL"
	}
	switch {
	case def.AutoInc:
		column.Default = autoIncrementSymbol
		// AUTO_INCREMENT(n) starts at n.
		if argument := argumentOf(nodeText(text, def), autoIncrementSymbol); argument != "" {
			start, err := strconv.ParseInt(argument, 10, 64)
			if err != nil {
				return fmt.Errorf("AUTO_INCREMENT(%s): %w", argument, err)
			}
			column.IdentitySeed = start
		}
	case def.Generated != nil:
		column.Default = ""
		column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: nodeText(text, def.Generated)}
	case def.Default != nil:
		column.Default = nodeText(text, def.Default)
	default:
	}
	if def.OnUpdate != "" {
		column.OnUpdate = def.OnUpdate
		if precision := argumentOf(nodeText(text, def), "ON UPDATE "+def.OnUpdate); precision != "" {
			column.OnUpdate += "(" + precision + ")"
		}
	}
	return nil
}

// argumentOf returns what the parentheses after the words clause hold, or ""
// when there are none. The words are matched as tokens, so a string that spells
// them is not one.
func argumentOf(text, clause string) string {
	words := strings.Fields(clause)
	tokens, _ := dorisparser.Tokenize(text)
	at := func(i int) string {
		if i >= len(tokens) {
			return ""
		}
		return text[tokens[i].Loc.Start:tokens[i].Loc.End]
	}
	for i := range tokens {
		matched := true
		for j, word := range words {
			matched = matched && strings.EqualFold(at(i+j), word)
		}
		if next := i + len(words); matched && at(next) == "(" && at(next+2) == ")" {
			return at(next + 1)
		}
	}
	return ""
}

// indexOptions returns what an index type takes, each name=value.
func indexOptions(properties []*ast.Property) []string {
	var options []string
	for _, property := range properties {
		options = append(options, property.Key+"="+property.Value)
	}
	return options
}

func propertyMap(properties []*ast.Property) map[string]string {
	if len(properties) == 0 {
		return nil
	}
	m := make(map[string]string, len(properties))
	for _, property := range properties {
		m[property.Key] = property.Value
	}
	return m
}

// setPartitions reads a table's PARTITION BY. Each partition's value is what
// follows VALUES, as the server states it: a range of its bounds, or IN and its
// list. A list table's default partition states none.
func setPartitions(table *metadatapb.TableMetadata, partition *ast.PartitionDesc, text string) error {
	if partition == nil {
		return nil
	}
	clause := nodeText(text, partition)
	if len(partition.Partitions) > 0 {
		clause = text[partition.Loc.Start:partition.Partitions[0].Loc.Start]
	} else {
		clause = strings.TrimSuffix(clause, ")")
	}
	clause = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(clause), "("))
	if partition.Auto {
		clause = strings.TrimPrefix(clause, "AUTO ")
	}
	by, ok := strings.CutPrefix(clause, "PARTITION BY ")
	if !ok {
		return fmt.Errorf("%q is not a PARTITION BY clause", clause)
	}
	kind := metadatapb.TablePartitionMetadata_RANGE
	if partition.Type == "LIST" {
		kind = metadatapb.TablePartitionMetadata_LIST
	}
	table.Layout.PartitionBy, table.Layout.AutoPartition = by, partition.Auto
	for _, item := range partition.Partitions {
		_, value, _ := strings.Cut(nodeText(text, item), " VALUES ")
		table.Partitions = append(table.Partitions, &metadatapb.TablePartitionMetadata{
			Name: item.Name, Type: kind, Expression: by, Value: strings.TrimSpace(value),
		})
	}
	return nil
}

// setViewParts reads a view's query from its statement.
func setViewParts(view *metadatapb.ViewMetadata, text string) error {
	stmt, err := parseStatement[*ast.CreateViewStmt](text)
	if err != nil {
		return err
	}
	view.Definition = nodeText(text, stmt.Query)
	return nil
}

// setMaterializedViewParts reads a materialized view's query, layout
// and refresh from its statement.
func setMaterializedViewParts(view *metadatapb.MaterializedViewMetadata, text string) error {
	stmt, err := parseStatement[*ast.CreateMTMVStmt](text)
	if err != nil {
		return err
	}
	view.Definition = nodeText(text, stmt.Query)
	view.Layout = &metadatapb.TableLayoutMetadata{
		KeyColumns:   stmt.Keys,
		Distribution: distribution(stmt.DistributedBy),
		Properties:   propertyMap(stmt.Properties),
	}
	if stmt.DuplicateKey {
		view.Layout.KeyModel = "DUPLICATE"
	}
	if by := stmt.PartitionBy; by != nil {
		view.Layout.PartitionBy = strings.TrimSpace(strings.TrimPrefix(nodeText(text, by), "PARTITION BY"))
	}
	view.Refresh = refreshClause(text)
	return nil
}

// setSyncMaterializedViewParts reads a synchronous materialized view's query
// and properties from its statement.
func setSyncMaterializedViewParts(index *metadatapb.IndexMetadata, text string) error {
	stmt, err := parseStatement[*ast.CreateMTMVStmt](text)
	if err != nil {
		return err
	}
	index.Clauses = []string{"AS " + nodeText(text, stmt.Query)}
	index.Options = indexOptions(stmt.Properties)
	return nil
}

func distribution(by *ast.DistributionDesc) *metadatapb.DistributionMetadata {
	if by == nil {
		return nil
	}
	return &metadatapb.DistributionMetadata{Type: by.Type, Columns: by.Columns, Buckets: int32(by.Buckets)}
}

// refreshClause returns the BUILD and REFRESH clauses, up to the clause after
// them.
func refreshClause(text string) string {
	tokens, _ := dorisparser.Tokenize(text)
	depth, start := 0, -1
	for i, token := range tokens {
		word := text[token.Loc.Start:token.Loc.End]
		switch {
		case word == "(":
			depth++
		case word == ")":
			depth--
		case depth > 0:
		case start < 0 && (word == "BUILD" || word == "REFRESH"):
			start = token.Loc.Start
		case slices.Contains(clausesAfterRefresh, word) && start >= 0:
			return strings.TrimSpace(text[start:tokens[i].Loc.Start])
		case word == "AS":
			return ""
		default:
		}
	}
	return ""
}

// clausesAfterRefresh are the words that start a clause after REFRESH.
var clausesAfterRefresh = []string{"DUPLICATE", "KEY", "COMMENT", "PARTITION", "DISTRIBUTED", "PROPERTIES", "AS"}

// quoteBackticks quotes each name.
func quoteBackticks(names []string) []string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteBacktick(name)
	}
	return quoted
}
