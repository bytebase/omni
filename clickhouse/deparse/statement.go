package deparse

import (
	"cmp"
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
	// Every table states its engine or the table function it is, every dictionary
	// its source, and every view its query.
	if table.GetQuery() == "" && (len(table.GetClauses()) == 0 || isMaterializedView(table)) {
		return "", fmt.Errorf("%s %q: %w", strings.ToLower(tableKind(table)), table.GetName(), errNotStated)
	}
	refresh, clauses := take(table.GetClauses(), "REFRESH ")
	target, clauses := take(clauses, "TO ")
	engine, clauses := take(clauses, "ENGINE ")

	var b strings.Builder
	b.WriteString("CREATE " + cmp.Or(table.GetKind(), "TABLE") + " " + qualify(database, table.GetName()))
	writeClause(&b, refresh)
	if target != "" {
		b.WriteString(" " + target)
	}
	switch {
	case isDictionary(table):
		var attributes []string
		for _, column := range table.GetColumns() {
			attributes = append(attributes, attributeDefinition(column))
		}
		writeElements(&b, attributes)
	case isMaterializedView(table):
		writeElements(&b, viewColumns(table.GetColumns()))
	default:
		writeElements(&b, tableElements(table))
	}
	writeClause(&b, engine)
	writeClause(&b, table.GetPartitionBy())
	if key := primaryKey(table); key != "" {
		writeClause(&b, "PRIMARY KEY "+key)
	}
	if engine != "" && len(table.GetSortingKeys()) > 0 && !oldMergeTree.MatchString(engine) {
		writeClause(&b, "ORDER BY "+keyList(table.GetSortingKeys()))
	}
	for _, clause := range clauses {
		writeClause(&b, clause)
	}
	writeComment(&b, table.GetComment())
	if query := table.GetQuery(); query != "" {
		writeClause(&b, "AS "+query)
	}
	return b.String(), nil
}

func tableElements(table *metadatapb.TableMetadata) []string {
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
		elements = append(elements, "CONSTRAINT "+QuoteIdentifier(check.GetName())+" CHECK "+check.GetExpression())
	}
	return append(elements, table.GetElements()...)
}

// implicitIndexPrefix starts the name of an index ClickHouse makes for a column
// because of the table's settings (add_minmax_index_for_numeric_columns and its
// like). It lists the index and refuses a statement that names one.
const implicitIndexPrefix = "auto_minmax_index_"

func viewStatement(database string, view *metadatapb.ViewMetadata) (string, error) {
	query := strings.TrimRight(strings.TrimSpace(view.GetDefinition()), "; \t\r\n")
	// An earlier omni synced the server's whole statement.
	if query == "" || strings.HasPrefix(query, "CREATE ") {
		return "", fmt.Errorf("view %q: %w", view.GetName(), errNotStated)
	}
	var b strings.Builder
	b.WriteString("CREATE VIEW " + qualify(database, view.GetName()))
	writeElements(&b, viewColumns(view.GetColumns()))
	for _, clause := range view.GetClauses() {
		writeClause(&b, clause)
	}
	if security := view.GetSqlSecurity(); security != "" {
		writeClause(&b, "SQL SECURITY "+security)
	}
	writeComment(&b, view.GetComment())
	b.WriteString("\nAS " + query)
	return b.String(), nil
}

// viewColumns writes the columns of a view, of which ClickHouse keeps the names
// and the types. A parameterized view has none.
func viewColumns(columns []*metadatapb.ColumnMetadata) []string {
	var list []string
	for _, column := range columns {
		list = append(list, QuoteIdentifier(column.GetName())+" "+column.GetType())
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
	parts := []string{QuoteIdentifier(column.GetName()), column.GetType()}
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
	return strings.Join(append(parts, clauses...), " ")
}

func attributeDefinition(column *metadatapb.ColumnMetadata) string {
	parts := []string{QuoteIdentifier(column.GetName()), column.GetType()}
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
	text := fmt.Sprintf("INDEX %s %s TYPE %s", QuoteIdentifier(index.GetName()), expression, index.GetType())
	if index.GetGranularity() > 0 {
		text += fmt.Sprintf(" GRANULARITY %d", index.GetGranularity())
	}
	return text
}

// qualify writes the name of an object of database.
func qualify(database, name string) string {
	if database == "" {
		return QuoteIdentifier(name)
	}
	return QuoteIdentifier(database) + "." + QuoteIdentifier(name)
}

func writeElements(b *strings.Builder, elements []string) {
	if len(elements) > 0 {
		b.WriteString("\n(\n    " + strings.Join(elements, ",\n    ") + "\n)")
	}
}

// oldMergeTree matches the engine of an old MergeTree(date, key, 8192), whose
// arguments hold the table's keys. No other form has an integer among them, which
// is the granularity of its index.
var oldMergeTree = regexp.MustCompile(`, \d+(,|\)$)`)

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

func writeComment(b *strings.Builder, comment string) {
	if comment != "" {
		b.WriteString("\nCOMMENT " + quoteStringLiteral(comment))
	}
}

func writeClause(b *strings.Builder, clause string) {
	if clause != "" {
		b.WriteString("\n" + clause)
	}
}

// take returns the clause that begins with word, and the others.
func take(clauses []string, word string) (string, []string) {
	i := slices.IndexFunc(clauses, func(clause string) bool { return strings.HasPrefix(clause, word) })
	if i < 0 {
		return "", clauses
	}
	return clauses[i], slices.Concat(clauses[:i], clauses[i+1:])
}
