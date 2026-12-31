package deparse

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// errNotStated is the error of an object whose definition the metadata does not
// hold: one the sync could not read whole, or one an earlier omni synced. What
// the metadata does hold would make another object.
var errNotStated = errors.New("its definition is not in the metadata, sync the catalog again")

// relation is what the statement of a table or view is written from.
type relation struct {
	// create is the words before the name.
	create  string
	columns []*metadatapb.ColumnMetadata
	comment string
	// elements are what stands beside the columns and keys.
	elements, clauses []string
	partitionBy       string
	// catalog is the relation's own, which its foreign keys leave out of the
	// tables they reference.
	catalog     string
	sortingKeys []string
	location    string
	indexes     []*metadatapb.IndexMetadata
	foreignKeys []*metadatapb.ForeignKeyMetadata
	// refresh is when a materialized view is refreshed, and query what a view
	// reads.
	refresh, query string
}

// tableStatement writes the statement that creates a table, and apart from it
// the table's foreign keys, which can name a table that comes later.
func tableStatement(name string, r relation) (stmt string, foreignKeys []string, err error) {
	// Every table states at least its format.
	if len(r.clauses) == 0 {
		return "", nil, errNotStated
	}
	elements, err := typedColumns(r.columns)
	if err != nil {
		return "", nil, err
	}
	for _, index := range r.indexes {
		elements = append(elements, indexDefinition(index))
	}
	for _, key := range r.foreignKeys {
		foreignKeys = append(foreignKeys, foreignKeyDefinition(r.catalog, key))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", r.create, name)
	writeElements(&b, elements)
	writeClauses(&b, r)
	return b.String(), foreignKeys, nil
}

// viewStatement writes the statement that creates a view, whose columns take
// their types from its query.
func viewStatement(name string, r relation) (string, error) {
	// A view states its schema mode at least, or that it is a metric view. An older
	// sync stored the definition alone.
	if r.query == "" || len(r.clauses) == 0 {
		return "", errNotStated
	}
	// The service makes a view with a column list WITH SCHEMA TYPE EVOLUTION, so
	// one that takes on new columns states none.
	evolves := slices.Contains(r.clauses, "WITH SCHEMA EVOLUTION")
	var elements, comments []string
	for _, column := range r.columns {
		element, comment := QuoteIdentifier(column.GetName()), QuoteString(column.GetComment())
		switch {
		case evolves && column.GetComment() != "":
			comments = append(comments, "COMMENT ON COLUMN "+name+"."+element+" IS "+comment)
		case evolves:
		case column.GetComment() != "":
			elements = append(elements, element+" COMMENT "+comment)
		default:
			elements = append(elements, element)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", r.create, name)
	writeElements(&b, elements)
	writeClauses(&b, r)
	if slices.Contains(r.clauses, MetricView) {
		// Whole, where SHOW CREATE TABLE adds a line at each end.
		quote := DollarQuote(r.query)
		fmt.Fprintf(&b, "\nAS %s%s%s", quote, r.query, quote)
		return b.String(), nil
	}
	fmt.Fprintf(&b, "\nAS %s", r.query)
	return strings.Join(append([]string{b.String()}, comments...), ";\n"), nil
}

// MetricView is the clause of a view whose definition is YAML.
const MetricView = "WITH METRICS\nLANGUAGE YAML"

// materializedViewStatement writes the statement that creates a materialized
// view or a streaming table. Its foreign keys stay in it: every table comes
// before the first view.
func materializedViewStatement(name string, r relation) (string, error) {
	// An older sync stored no columns.
	if r.query == "" || len(r.columns) == 0 {
		return "", errNotStated
	}
	elements, err := typedColumns(r.columns)
	if err != nil {
		return "", err
	}
	elements = append(elements, r.elements...)
	for _, index := range r.indexes {
		elements = append(elements, indexDefinition(index))
	}
	for _, key := range r.foreignKeys {
		elements = append(elements, foreignKeyDefinition(r.catalog, key))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", r.create, name)
	writeElements(&b, elements)
	writeClauses(&b, r)
	fmt.Fprintf(&b, "\nAS %s", r.query)
	return b.String(), nil
}

func typedColumns(columns []*metadatapb.ColumnMetadata) ([]string, error) {
	elements := make([]string, len(columns))
	for i, column := range columns {
		if column.GetDeclaredType() == "" {
			return nil, fmt.Errorf("column %s: %w", QuoteIdentifier(column.GetName()), errNotStated)
		}
		elements[i] = columnDefinition(column)
	}
	return elements, nil
}

func columnDefinition(column *metadatapb.ColumnMetadata) string {
	text := QuoteIdentifier(column.GetName()) + " " + column.GetDeclaredType()
	if !column.GetNullable() {
		text += " NOT NULL"
	}
	switch {
	case column.GetIsIdentity():
		kind := "ALWAYS"
		if column.GetIdentityGeneration() == metadatapb.ColumnMetadata_BY_DEFAULT {
			kind = "BY DEFAULT"
		}
		text += fmt.Sprintf(" GENERATED %s AS IDENTITY (START WITH %d INCREMENT BY %d)", kind, column.GetIdentitySeed(), column.GetIdentityIncrement())
	case column.GetGeneration().GetExpression() != "":
		text += " GENERATED ALWAYS AS ( " + column.GetGeneration().GetExpression() + " )"
	case column.GetDefault() != "":
		text += " DEFAULT " + column.GetDefault()
	default:
	}
	if column.GetComment() != "" {
		text += " COMMENT " + QuoteString(column.GetComment())
	}
	for _, clause := range column.GetClauses() {
		text += " " + clause
	}
	return text
}

// timeSeries is the word after the column of a primary key that is one.
const timeSeries = " TIMESERIES"

// TimeSeriesKey returns the expression of an index for a column of a primary key
// that is a time series. The one of any other column is its name.
func TimeSeriesKey(column string) string { return QuoteIdentifier(column) + timeSeries }

func indexDefinition(index *metadatapb.IndexMetadata) string {
	columns := make([]string, len(index.GetExpressions()))
	for i, column := range index.GetExpressions() {
		if columns[i] = column; !strings.HasPrefix(column, "`") || !strings.HasSuffix(column, "`"+timeSeries) {
			columns[i] = QuoteIdentifier(column)
		}
	}
	kind := "UNIQUE"
	if index.GetPrimary() {
		kind = "PRIMARY KEY"
	}
	return ConstraintName(index.GetName()) + kind + " (" + strings.Join(columns, ", ") + ")" + rely(index.GetRely())
}

func foreignKeyDefinition(catalog string, key *metadatapb.ForeignKeyMetadata) string {
	return ConstraintName(key.GetName()) + "FOREIGN KEY (" + quoteIdentifiers(key.GetColumns()) + ") REFERENCES " +
		QualifiedName(cmp.Or(key.GetReferencedDatabase(), catalog), key.GetReferencedSchema(), key.GetReferencedTable()) +
		" (" + quoteIdentifiers(key.GetReferencedColumns()) + ")" + rely(key.GetRely())
}

// ConstraintName writes the words that name a constraint, before what it states.
func ConstraintName(name string) string {
	if name == "" {
		return ""
	}
	return "CONSTRAINT " + QuoteIdentifier(name) + " "
}

func rely(rely bool) string {
	if rely {
		return " RELY"
	}
	return ""
}

func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = QuoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}

func writeElements(b *strings.Builder, elements []string) {
	if len(elements) > 0 {
		fmt.Fprintf(b, " (\n  %s)", strings.Join(elements, ",\n  "))
	}
}

// clauseOrder is how the clauses start, in the order a statement writes them.
var clauseOrder = []string{
	"USING ", "OPTIONS ", "PARTITIONED BY ", "COMMENT ", "LOCATION ", "DEFAULT COLLATION ", "WITH ROW FILTER ", "CLUSTER BY ",
	"TBLPROPERTIES ", "SCHEDULE ", "TRIGGER ", "REFRESH POLICY ", "WITH SCHEMA ", MetricView,
}

// writeClauses writes the clauses between the columns and what a view reads. No
// kind of object states them all.
func writeClauses(b *strings.Builder, r relation) {
	clauses := slices.Clone(r.clauses)
	add := func(words, value, end string) {
		if value != "" {
			clauses = append(clauses, words+value+end)
		}
	}
	add("", r.partitionBy, "")
	if r.comment != "" {
		add("COMMENT ", QuoteString(r.comment), "")
	}
	if r.location != "" {
		add("LOCATION ", QuoteString(r.location), "")
	}
	add("CLUSTER BY (", strings.Join(r.sortingKeys, ", "), ")")
	add("", r.refresh, "")
	place := func(clause string) int {
		return slices.IndexFunc(clauseOrder, func(words string) bool { return strings.HasPrefix(clause, words) })
	}
	slices.SortStableFunc(clauses, func(a, b string) int { return cmp.Compare(place(a), place(b)) })
	for _, clause := range clauses {
		b.WriteString("\n" + clause)
	}
}

var stringEscapes = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

// QuoteString writes text as a string literal.
func QuoteString(text string) string { return "'" + stringEscapes.Replace(text) + "'" }

// DollarQuote returns the first of $$, $body$, $bodyy$ and so on that ends a body
// where the body does: not in it, nor with the last of it, as $body does before
// $body$. The tag takes letters only.
func DollarQuote(body string) string {
	quote := "$$"
	for next := "$body$"; strings.Index(body+quote, quote) < len(body); next = next[:len(next)-1] + "y$" {
		quote = next
	}
	return quote
}

// sortedColumns returns columns in the order of the table.
func sortedColumns(columns []*metadatapb.ColumnMetadata) []*metadatapb.ColumnMetadata {
	return slices.SortedStableFunc(slices.Values(columns), func(a, b *metadatapb.ColumnMetadata) int {
		return cmp.Compare(a.GetPosition(), b.GetPosition())
	})
}
