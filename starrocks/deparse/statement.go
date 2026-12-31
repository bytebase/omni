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
		elements = append(elements, "  "+indexDefinition(index))
	}
	b.WriteString(strings.Join(elements, ",\n"))
	b.WriteString("\n) ENGINE=")
	if external {
		b.WriteString(table.GetEngine())
	} else {
		// information_schema calls the engine StarRocks; the clause takes OLAP.
		fmt.Fprintf(&b, "OLAP\n%s KEY(%s)", layout.GetKeyModel(), quoteIdentifiers(layout.GetKeyColumns()))
	}
	if comment := table.GetComment(); comment != "" {
		b.WriteString("\nCOMMENT " + quoteString(comment))
	}
	if by := layout.GetPartitionBy(); by != "" {
		b.WriteString("\nPARTITION BY " + by)
		if partitions := table.GetPartitions(); len(partitions) > 0 {
			var items []string
			for _, partition := range partitions {
				items = append(items, "  PARTITION "+quoteIdentifier(partition.GetName())+" VALUES "+partition.GetValue())
			}
			b.WriteString(" (\n" + strings.Join(items, ",\n") + "\n)")
		} else if strings.HasPrefix(by, "RANGE") {
			// A RANGE clause takes its list, empty or not.
			b.WriteString(" ()")
		}
	}
	writeStorage(&b, layout, table.GetSortingKeys())
	writeProperties(&b, layout)
	return b.String()
}

func columnDefinition(column *metadatapb.ColumnMetadata) string {
	parts := []string{quoteIdentifier(column.GetName()), column.GetType()}
	if aggregation := column.GetAggregation(); aggregation != "" {
		parts = append(parts, aggregation)
	}
	if column.GetNullable() {
		parts = append(parts, "NULL")
	} else {
		parts = append(parts, "NOT NULL")
	}
	switch value := column.GetDefault(); {
	case column.GetGeneration() != nil:
		parts = append(parts, "AS "+column.GetGeneration().GetExpression())
	case value == "AUTO_INCREMENT":
		parts = append(parts, value)
	case value != "" && value != "NULL":
		parts = append(parts, "DEFAULT "+value)
	default:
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
			stmt += "(" + strings.Join(optionList(options), ", ") + ")"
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
	stmt := "CREATE VIEW " + quoteIdentifier(view.GetName()) + viewColumns(view.GetColumns(), nil)
	if comment := view.GetComment(); comment != "" {
		stmt += "\nCOMMENT " + quoteString(comment)
	}
	if security := view.GetSqlSecurity(); security != "" {
		stmt += " SECURITY " + security
	}
	return stmt + " AS " + view.GetDefinition()
}

// materializedViewStatement writes an asynchronous materialized view's CREATE
// MATERIALIZED VIEW, or "" when the metadata does not state its query.
func materializedViewStatement(view *metadatapb.MaterializedViewMetadata) string {
	if !statesQuery(view.GetDefinition()) {
		return ""
	}
	layout := view.GetLayout()
	var b strings.Builder
	b.WriteString("CREATE MATERIALIZED VIEW " + quoteIdentifier(view.GetName()) + viewColumns(view.GetColumns(), view.GetIndexes()))
	if comment := view.GetComment(); comment != "" {
		b.WriteString("\nCOMMENT " + quoteString(comment))
	}
	if by := layout.GetPartitionBy(); by != "" {
		b.WriteString("\nPARTITION BY " + by)
	}
	writeStorage(&b, layout, view.GetSortingKeys())
	if refresh := view.GetRefresh(); refresh != "" {
		b.WriteString("\n" + refresh)
	}
	writeProperties(&b, layout)
	b.WriteString("\nAS " + view.GetDefinition())
	return b.String()
}

// viewColumns writes a view's column list, which names each column, may comment
// on it, and ends with a materialized view's indexes.
func viewColumns(columns []*metadatapb.ColumnMetadata, indexes []*metadatapb.IndexMetadata) string {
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
	for _, index := range indexes {
		list = append(list, indexDefinition(index))
	}
	return " (" + strings.Join(list, ", ") + ")"
}

func writeStorage(b *strings.Builder, layout *metadatapb.TableLayoutMetadata, sortingKeys []string) {
	if by := layout.GetDistribution(); by != nil {
		b.WriteString("\nDISTRIBUTED BY " + by.GetType())
		if len(by.GetColumns()) > 0 {
			b.WriteString("(" + quoteIdentifiers(by.GetColumns()) + ")")
		}
		if by.GetBuckets() > 0 {
			fmt.Fprintf(b, " BUCKETS %d", by.GetBuckets())
		}
	}
	if len(sortingKeys) > 0 {
		b.WriteString("\nORDER BY(" + strings.Join(sortingKeys, ", ") + ")")
	}
}

func writeProperties(b *strings.Builder, layout *metadatapb.TableLayoutMetadata) {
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
