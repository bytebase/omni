package deparse

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// tableStatement writes a table's CREATE TABLE, or "" when the metadata does
// not state the clauses of the table.
func tableStatement(table *metadatapb.TableMetadata) string {
	kind, clauses := table.GetKind(), table.GetClauses()
	if kind == "" && len(clauses) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE %s %s (\n", cmp.Or(kind, "TABLE"), quoteIdentifier(table.GetName()))
	var elements []string
	for _, column := range table.GetColumns() {
		elements = append(elements, "  "+columnDefinition(column))
	}
	for _, index := range table.GetIndexes() {
		if index.GetType() != SyncMaterializedViewType {
			elements = append(elements, "  "+indexDefinition(index))
		}
	}
	b.WriteString(strings.Join(elements, ",\n"))
	b.WriteString("\n) ENGINE=")
	if kind != "" {
		b.WriteString(table.GetEngine())
	} else {
		// information_schema calls the engine Doris; the clause takes OLAP.
		b.WriteString("OLAP")
	}
	writeKey(&b, clauses, table.GetSortingKeys())
	if comment := table.GetComment(); comment != "" {
		b.WriteString("\nCOMMENT " + quoteString(comment))
	}
	if by := table.GetPartitionBy(); by != "" {
		// The clause takes its list, empty or not.
		b.WriteString("\n" + by + " (")
		var items []string
		for _, partition := range table.GetPartitions() {
			item := "\n  PARTITION " + quoteIdentifier(partition.GetName())
			if value := partition.GetValue(); value != "" {
				item += " VALUES " + value
			}
			items = append(items, item)
		}
		b.WriteString(strings.Join(items, ","))
		if len(items) > 0 {
			b.WriteString("\n")
		}
		b.WriteString(")")
	}
	writeClauses(&b, clauses, "DISTRIBUTED BY", "PROPERTIES")
	return b.String()
}

func columnDefinition(column *metadatapb.ColumnMetadata) string {
	parts := []string{quoteIdentifier(column.GetName()), column.GetType()}
	parts = append(parts, column.GetClauses()...)
	if generation := column.GetGeneration(); generation != nil {
		parts = append(parts, "AS ("+generation.GetExpression()+")")
	}
	if column.GetNullable() {
		parts = append(parts, "NULL")
	} else {
		parts = append(parts, "NOT NULL")
	}
	switch value := column.GetDefault(); {
	case value == "AUTO_INCREMENT":
		if start := column.GetIdentitySeed(); start != 0 {
			value = fmt.Sprintf("%s(%d)", value, start)
		}
		parts = append(parts, value)
	case value != "" && value != "NULL":
		parts = append(parts, "DEFAULT "+value)
	default:
	}
	if value := column.GetOnUpdate(); value != "" {
		parts = append(parts, "ON UPDATE "+value)
	}
	if comment := column.GetComment(); comment != "" {
		parts = append(parts, "COMMENT "+quoteString(comment))
	}
	return strings.Join(parts, " ")
}

func indexDefinition(index *metadatapb.IndexMetadata) string {
	stmt := fmt.Sprintf("INDEX %s (%s)", quoteIdentifier(index.GetName()), quoteIdentifiers(index.GetExpressions()))
	if kind := index.GetType(); kind != "" {
		stmt += " USING " + kind
		if options := index.GetOptions(); len(options) > 0 {
			stmt += " PROPERTIES(" + strings.Join(optionList(options), ", ") + ")"
		}
	}
	if comment := index.GetComment(); comment != "" {
		stmt += " COMMENT " + quoteString(comment)
	}
	return stmt
}

// viewStatement writes a view's CREATE VIEW, or "" when the metadata does not
// state its query.
func viewStatement(view *metadatapb.ViewMetadata) string {
	if !statesQuery(view.GetDefinition()) {
		return ""
	}
	stmt := "CREATE VIEW " + quoteIdentifier(view.GetName()) + viewColumns(view.GetColumns())
	if comment := view.GetComment(); comment != "" {
		stmt += "\nCOMMENT " + quoteString(comment)
	}
	return stmt + "\nAS " + view.GetDefinition()
}

// materializedViewStatement writes an asynchronous materialized view's CREATE
// MATERIALIZED VIEW, or "" when the metadata does not state its query.
func materializedViewStatement(view *metadatapb.MaterializedViewMetadata) string {
	if !statesQuery(view.GetDefinition()) {
		return ""
	}
	clauses := view.GetClauses()
	var b strings.Builder
	b.WriteString("CREATE MATERIALIZED VIEW " + quoteIdentifier(view.GetName()) + viewColumns(view.GetColumns()))
	if refresh := view.GetRefresh(); refresh != "" {
		b.WriteString("\n" + refresh)
	}
	writeKey(&b, clauses, view.GetSortingKeys())
	if comment := view.GetComment(); comment != "" {
		b.WriteString("\nCOMMENT " + quoteString(comment))
	}
	if by := view.GetPartitionBy(); by != "" {
		b.WriteString("\n" + by)
	}
	writeClauses(&b, clauses, "DISTRIBUTED BY", "PROPERTIES")
	b.WriteString("\nAS " + view.GetDefinition())
	return b.String()
}

// syncMaterializedViewStatement writes a synchronous materialized view's CREATE
// MATERIALIZED VIEW, or "" when the metadata does not state its query.
func syncMaterializedViewStatement(index *metadatapb.IndexMetadata) string {
	clauses := index.GetClauses()
	if query := index.GetDefinition(); query != "" {
		// An older sync stored the query alone.
		clauses = []string{"AS " + query}
	}
	if len(clauses) == 0 {
		return ""
	}
	stmt := "CREATE MATERIALIZED VIEW " + quoteIdentifier(index.GetName())
	if options := index.GetOptions(); len(options) > 0 {
		stmt += " PROPERTIES(" + strings.Join(optionList(options), ", ") + ")"
	}
	return stmt + " " + strings.Join(clauses, " ")
}

// viewColumns writes a view's column list, which names each column and may
// comment on it.
func viewColumns(columns []*metadatapb.ColumnMetadata) string {
	if len(columns) == 0 {
		return ""
	}
	var list []string
	for _, column := range columns {
		name := quoteIdentifier(column.GetName())
		if comment := column.GetComment(); comment != "" {
			name += " COMMENT " + quoteString(comment)
		}
		list = append(list, name)
	}
	return " (" + strings.Join(list, ", ") + ")"
}

// keyWords are the words a key's clause may begin with.
var keyWords = []string{"DUPLICATE KEY", "UNIQUE KEY", "AGGREGATE KEY", "KEY"}

// writeClauses writes the clauses that begin with one of words, each on a line.
func writeClauses(b *strings.Builder, clauses []string, words ...string) {
	for _, clause := range clauses {
		if slices.ContainsFunc(words, func(word string) bool { return strings.HasPrefix(clause, word) }) {
			b.WriteString("\n" + clause)
		}
	}
}

func writeKey(b *strings.Builder, clauses, sortingKeys []string) {
	writeClauses(b, clauses, keyWords...)
	if len(sortingKeys) > 0 {
		b.WriteString("\nCLUSTER BY(" + strings.Join(sortingKeys, ", ") + ")")
	}
}

func optionList(options []string) []string {
	list := make([]string, len(options))
	for i, option := range options {
		name, value, _ := strings.Cut(option, "=")
		list[i] = quoteString(name) + " = " + quoteString(value)
	}
	return list
}

func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}

// quoteString writes s as a string literal, in which a backslash escapes.
func quoteString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// statesQuery reports whether a view's definition is its query. Releases that
// synced the whole CREATE statement leave a definition that is not.
func statesQuery(definition string) bool {
	return definition != "" && !strings.HasPrefix(definition, "CREATE ")
}
