package deparse

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// tableStatement writes a table's CREATE TABLE, or "" when the metadata does
// not state the table's layout.
func tableStatement(table *metadatapb.TableMetadata) string {
	layout := table.GetLayout()
	if layout == nil {
		return ""
	}
	// Only an external table has no key model: its rows are elsewhere.
	external := layout.GetKeyModel() == ""
	var b strings.Builder
	b.WriteString("CREATE ")
	if external {
		b.WriteString("EXTERNAL ")
	}
	fmt.Fprintf(&b, "TABLE %s (\n", quoteIdentifier(table.GetName()))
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
	if external {
		b.WriteString(table.GetEngine())
	} else {
		// information_schema calls the engine Doris; the clause takes OLAP.
		b.WriteString("OLAP")
	}
	writeKey(&b, layout, table.GetSortingKeys())
	if comment := table.GetComment(); comment != "" {
		b.WriteString("\nCOMMENT " + quoteString(comment))
	}
	if by := layout.GetPartitionBy(); by != "" {
		b.WriteString("\n")
		if layout.GetAutoPartition() {
			b.WriteString("AUTO ")
		}
		// The clause takes its list, empty or not.
		b.WriteString("PARTITION BY " + by + " (")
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
	writeStorage(&b, layout)
	return b.String()
}

func columnDefinition(column *metadatapb.ColumnMetadata) string {
	parts := []string{quoteIdentifier(column.GetName()), column.GetType()}
	if aggregation := column.GetAggregation(); aggregation != "" {
		parts = append(parts, aggregation)
	}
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
	layout := view.GetLayout()
	var b strings.Builder
	b.WriteString("CREATE MATERIALIZED VIEW " + quoteIdentifier(view.GetName()) + viewColumns(view.GetColumns()))
	if refresh := view.GetRefresh(); refresh != "" {
		b.WriteString("\n" + refresh)
	}
	writeKey(&b, layout, view.GetSortingKeys())
	if comment := view.GetComment(); comment != "" {
		b.WriteString("\nCOMMENT " + quoteString(comment))
	}
	if by := layout.GetPartitionBy(); by != "" {
		b.WriteString("\nPARTITION BY " + by)
	}
	writeStorage(&b, layout)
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

func writeKey(b *strings.Builder, layout *metadatapb.TableLayoutMetadata, sortingKeys []string) {
	if columns := layout.GetKeyColumns(); len(columns) > 0 {
		b.WriteString("\n" + strings.TrimSpace(layout.GetKeyModel()+" KEY") + "(" + quoteIdentifiers(columns) + ")")
	}
	if len(sortingKeys) > 0 {
		b.WriteString("\nCLUSTER BY(" + strings.Join(sortingKeys, ", ") + ")")
	}
}

func writeStorage(b *strings.Builder, layout *metadatapb.TableLayoutMetadata) {
	if by := layout.GetDistribution(); by != nil {
		b.WriteString("\nDISTRIBUTED BY " + by.GetType())
		if len(by.GetColumns()) > 0 {
			b.WriteString("(" + quoteIdentifiers(by.GetColumns()) + ")")
		}
		if by.GetBuckets() > 0 {
			fmt.Fprintf(b, " BUCKETS %d", by.GetBuckets())
		} else {
			b.WriteString(" BUCKETS AUTO")
		}
	}
	if properties := layout.GetProperties(); len(properties) > 0 {
		b.WriteString("\nPROPERTIES (\n  " + strings.Join(propertyList(properties), ",\n  ") + "\n)")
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

func propertyList(properties map[string]string) []string {
	var list []string
	for _, name := range slices.Sorted(maps.Keys(properties)) {
		list = append(list, quoteString(name)+" = "+quoteString(properties[name]))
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
