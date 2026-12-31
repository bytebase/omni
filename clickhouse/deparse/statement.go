package deparse

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// errNotStated is the error of an object whose definition the metadata does not
// hold: one whose statement the sync could not read, or one an earlier omni
// synced. What the metadata does hold would make another object.
var errNotStated = errors.New("its definition is not in the metadata, sync the database again")

// tableStatement writes the CREATE statement of what a sync lists as a table: a
// table, a dictionary, or a materialized or window view. It names the object in
// database, or without one when that is empty.
func tableStatement(database string, table *metadatapb.TableMetadata) (string, error) {
	switch view := table.GetClickhouse().GetMaterializedView(); {
	case table.GetClickhouse() == nil:
		return "", fmt.Errorf("%s %q: %w", strings.ToLower(tableKind(table)), table.GetName(), errNotStated)
	case isDictionary(table):
		return dictionaryStatement(database, table), nil
	case view != nil && view.GetQuery() == "":
		return "", fmt.Errorf("materialized view %q: %w", table.GetName(), errNotStated)
	case view != nil:
		return materializedViewStatement(database, table), nil
	default:
	}
	stated := table.GetClickhouse()
	var b strings.Builder
	b.WriteString("CREATE TABLE " + qualify(database, table.GetName()))
	var elements []string
	for _, column := range table.GetColumns() {
		elements = append(elements, columnDefinition(column))
	}
	for _, index := range table.GetIndexes() {
		if index.GetPrimary() || strings.HasPrefix(index.GetName(), implicitIndexPrefix) {
			continue
		}
		elements = append(elements, indexDefinition(index))
	}
	for _, check := range table.GetCheckConstraints() {
		elements = append(elements, "CONSTRAINT "+quoteIdentifier(check.GetName())+" CHECK "+check.GetExpression())
	}
	for _, assumption := range stated.GetAssumptions() {
		elements = append(elements, "CONSTRAINT "+quoteIdentifier(assumption.GetName())+" ASSUME "+assumption.GetExpression())
	}
	for _, projection := range stated.GetProjections() {
		elements = append(elements, "PROJECTION "+quoteIdentifier(projection.GetName())+" "+projection.GetDefinition())
	}
	writeElements(&b, elements)
	if stated.GetTableFunction() == "" {
		writeStorage(&b, table.GetEngine(), table)
	}
	writeClause(&b, "", stated.GetInnerStorage())
	writeComment(&b, table.GetComment())
	writeClause(&b, "AS ", stated.GetTableFunction())
	return b.String(), nil
}

// implicitIndexPrefix starts the name of an index ClickHouse makes for a column
// because of the table's settings (add_minmax_index_for_numeric_columns and its
// like). It lists the index and refuses a statement that names one.
const implicitIndexPrefix = "auto_minmax_index_"

func dictionaryStatement(database string, table *metadatapb.TableMetadata) string {
	stated := table.GetClickhouse()
	dictionary := stated.GetDictionary()
	var b strings.Builder
	b.WriteString("CREATE DICTIONARY " + qualify(database, table.GetName()))
	var attributes []string
	for _, column := range table.GetColumns() {
		attributes = append(attributes, attributeDefinition(column))
	}
	writeElements(&b, attributes)
	writeClause(&b, "PRIMARY KEY ", primaryKey(table))
	for _, c := range []struct{ keyword, text string }{
		{"SOURCE", dictionary.GetSource()},
		{"LIFETIME", dictionary.GetLifetime()},
		{"LAYOUT", dictionary.GetLayout()},
		{"RANGE", dictionary.GetRange()},
		{"SETTINGS", settingList(table.GetOptions())},
	} {
		if c.text != "" {
			b.WriteString("\n" + c.keyword + "(" + c.text + ")")
		}
	}
	writeComment(&b, table.GetComment())
	return b.String()
}

func materializedViewStatement(database string, table *metadatapb.TableMetadata) string {
	stated := table.GetClickhouse()
	view := stated.GetMaterializedView()
	var b strings.Builder
	if table.GetEngine() == "WindowView" {
		b.WriteString("CREATE WINDOW VIEW ")
	} else {
		b.WriteString("CREATE MATERIALIZED VIEW ")
	}
	b.WriteString(qualify(database, table.GetName()))
	writeClause(&b, "REFRESH ", view.GetRefresh())
	if view.GetTarget() != "" {
		b.WriteString(" TO " + view.GetTarget())
	}
	writeElements(&b, viewColumns(table.GetColumns()))
	writeStorage(&b, view.GetEngine(), table)
	writeClause(&b, "", stated.GetInnerStorage())
	writeClause(&b, "WATERMARK = ", view.GetWatermark())
	writeClause(&b, "ALLOWED_LATENESS = ", view.GetAllowedLateness())
	writeSecurity(&b, view.GetDefiner(), view.GetSqlSecurity())
	writeComment(&b, table.GetComment())
	b.WriteString("\nAS " + view.GetQuery())
	return b.String()
}

func viewStatement(database string, view *metadatapb.ViewMetadata) (string, error) {
	query := strings.TrimRight(strings.TrimSpace(view.GetDefinition()), "; \t\r\n")
	// An earlier omni synced the server's whole statement.
	if query == "" || strings.HasPrefix(query, "CREATE ") {
		return "", fmt.Errorf("view %q: %w", view.GetName(), errNotStated)
	}
	var b strings.Builder
	b.WriteString("CREATE VIEW " + qualify(database, view.GetName()))
	writeElements(&b, viewColumns(view.GetColumns()))
	writeSecurity(&b, view.GetDefiner(), view.GetSqlSecurity())
	writeComment(&b, view.GetComment())
	b.WriteString("\nAS " + query)
	return b.String(), nil
}

// viewColumns writes the columns of a view, of which ClickHouse keeps the names
// and the types. A parameterized view has none.
func viewColumns(columns []*metadatapb.ColumnMetadata) []string {
	var list []string
	for _, column := range columns {
		list = append(list, quoteIdentifier(column.GetName())+" "+column.GetType())
	}
	return list
}

func columnDefinition(column *metadatapb.ColumnMetadata) string {
	clauses := column.GetClauses()
	// A sync records NULL for a column that states no default. A column that
	// states DEFAULT NULL is Nullable, and has that default without saying so.
	value := column.GetDefault()
	if value == "NULL" {
		value = ""
	}
	parts := []string{quoteIdentifier(column.GetName()), column.GetType()}
	switch generation := column.GetGeneration(); {
	case generation.GetType() == metadatapb.GenerationMetadata_TYPE_VIRTUAL:
		parts = append(parts, "ALIAS", generation.GetExpression())
	case generation.GetType() == metadatapb.GenerationMetadata_TYPE_STORED:
		parts = append(parts, "MATERIALIZED", generation.GetExpression())
	case len(clauses) > 0 && strings.HasPrefix(clauses[0], "EPHEMERAL"):
		// It is in the place of a default, before the comment.
		parts, clauses = append(parts, clauses[0]), clauses[1:]
	case value != "":
		parts = append(parts, "DEFAULT", value)
	default:
	}
	if comment := column.GetComment(); comment != "" {
		parts = append(parts, "COMMENT", quoteStringLiteral(comment))
	}
	parts = append(parts, clauses...)
	if settings := column.GetOptions(); len(settings) > 0 {
		parts = append(parts, "SETTINGS ("+settingList(settings)+")")
	}
	return strings.Join(parts, " ")
}

func attributeDefinition(column *metadatapb.ColumnMetadata) string {
	parts := []string{quoteIdentifier(column.GetName()), column.GetType()}
	if value := column.GetDefault(); value != "" && value != "NULL" {
		parts = append(parts, "DEFAULT", value)
	}
	return strings.Join(append(parts, column.GetClauses()...), " ")
}

func indexDefinition(index *metadatapb.IndexMetadata) string {
	expression := strings.Join(index.GetExpressions(), ", ")
	if len(index.GetExpressions()) > 1 {
		expression = "(" + expression + ")"
	}
	text := fmt.Sprintf("INDEX %s %s TYPE %s", quoteIdentifier(index.GetName()), expression, index.GetType())
	if index.GetGranularity() > 0 {
		text += fmt.Sprintf(" GRANULARITY %d", index.GetGranularity())
	}
	return text
}

// qualify writes the name of an object of database.
func qualify(database, name string) string {
	if database == "" {
		return quoteIdentifier(name)
	}
	return quoteIdentifier(database) + "." + quoteIdentifier(name)
}

func writeElements(b *strings.Builder, elements []string) {
	if len(elements) > 0 {
		b.WriteString("\n(\n    " + strings.Join(elements, ",\n    ") + "\n)")
	}
}

// writeStorage writes an engine, and the clauses that belong to it.
func writeStorage(b *strings.Builder, engine string, table *metadatapb.TableMetadata) {
	if engine == "" {
		return
	}
	b.WriteString("\nENGINE = " + engine)
	stated := table.GetClickhouse()
	if arguments := stated.GetEngineArguments(); arguments != "" {
		b.WriteString("(" + arguments + ")")
	}
	writeClause(b, "PARTITION BY ", table.GetLayout().GetPartitionBy())
	writeClause(b, "PRIMARY KEY ", primaryKey(table))
	if !oldMergeTree.MatchString(stated.GetEngineArguments()) {
		writeClause(b, "ORDER BY ", keyList(table.GetSortingKeys()))
	}
	writeClause(b, "SAMPLE BY ", stated.GetSampleBy())
	writeClause(b, "TTL ", stated.GetTtl())
	writeClause(b, "SETTINGS ", settingList(table.GetOptions()))
}

// oldMergeTree matches the arguments of an old MergeTree(date, key, 8192), which
// hold the table's keys. No other form has an integer among them, which is the
// granularity of its index.
var oldMergeTree = regexp.MustCompile(`, \d+(,|$)`)

// primaryKey returns what follows PRIMARY KEY, or "" for a table whose
// statement states none: its sorting key is the one it has.
func primaryKey(table *metadatapb.TableMetadata) string {
	for _, index := range table.GetIndexes() {
		if index.GetPrimary() && index.GetIsConstraint() {
			return keyList(index.GetExpressions())
		}
	}
	return ""
}

// keyList writes the expressions of a key as ClickHouse does: a tuple that
// states a direction by the function's name.
func keyList(keys []string) string {
	if len(keys) < 2 {
		return strings.Join(keys, "")
	}
	list := "(" + strings.Join(keys, ", ") + ")"
	if slices.ContainsFunc(keys, func(key string) bool { return strings.HasSuffix(key, " DESC") }) {
		return "tuple" + list
	}
	return list
}

func writeSecurity(b *strings.Builder, definer, security string) {
	writeClause(b, "DEFINER = ", definer)
	writeClause(b, "SQL SECURITY ", security)
}

func writeComment(b *strings.Builder, comment string) {
	if comment != "" {
		b.WriteString("\nCOMMENT " + quoteStringLiteral(comment))
	}
}

func writeClause(b *strings.Builder, keyword, text string) {
	if text != "" {
		b.WriteString("\n" + keyword + text)
	}
}

// settingList writes settings, each "name=value" in SQL, as SETTINGS lists them.
func settingList(settings []string) string {
	list := make([]string, len(settings))
	for i, setting := range settings {
		name, value, _ := strings.Cut(setting, "=")
		list[i] = name + " = " + value
	}
	return strings.Join(list, ", ")
}
