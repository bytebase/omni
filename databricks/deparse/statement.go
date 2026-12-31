package deparse

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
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
	stated  *metadatapb.DatabricksTableMetadata
	layout  *metadatapb.TableLayoutMetadata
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
	if r.stated.GetFormat() == "" {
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
	if r.stated == nil || r.query == "" {
		return "", errNotStated
	}
	elements := make([]string, len(r.columns))
	for i, column := range r.columns {
		elements[i] = QuoteIdentifier(column.GetName())
		if column.GetComment() != "" {
			elements[i] += " COMMENT " + QuoteString(column.GetComment())
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", r.create, name)
	writeElements(&b, elements)
	writeClauses(&b, r)
	if r.stated.GetMetricView() {
		// Whole, where SHOW CREATE TABLE adds a line at each end.
		quote := DollarQuote(r.query)
		fmt.Fprintf(&b, "\nWITH METRICS\nLANGUAGE YAML\nAS %s%s%s", quote, r.query, quote)
		return b.String(), nil
	}
	if mode := r.stated.GetSchemaMode(); mode != "" {
		fmt.Fprintf(&b, "\nWITH SCHEMA %s", mode)
	}
	fmt.Fprintf(&b, "\nAS %s", r.query)
	return b.String(), nil
}

// materializedViewStatement writes the statement that creates a materialized
// view or a streaming table. Its foreign keys stay in it: every table comes
// before the first view.
func materializedViewStatement(name string, r relation) (string, error) {
	if r.stated == nil || r.query == "" {
		return "", errNotStated
	}
	elements, err := typedColumns(r.columns)
	if err != nil {
		return "", err
	}
	elements = append(elements, r.stated.GetExpectations()...)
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
		if column.GetDatabricks().GetType() == "" {
			return nil, fmt.Errorf("column %s: %w", QuoteIdentifier(column.GetName()), errNotStated)
		}
		elements[i] = columnDefinition(column)
	}
	return elements, nil
}

func columnDefinition(column *metadatapb.ColumnMetadata) string {
	text := QuoteIdentifier(column.GetName()) + " " + column.GetDatabricks().GetType()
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
	if mask := column.GetDatabricks().GetMask(); mask != nil {
		text += " MASK " + quoteFullName(mask.GetFunction())
		if len(mask.GetArguments()) > 0 {
			text += " USING COLUMNS (" + strings.Join(mask.GetArguments(), ", ") + ")"
		}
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

// writeClauses writes the clauses between the columns and what a view reads. No
// kind of object states them all.
func writeClauses(b *strings.Builder, r relation) {
	if format := r.stated.GetFormat(); format != "" {
		fmt.Fprintf(b, "\nUSING %s", format)
	}
	writePairs(b, "OPTIONS", r.stated.GetReaderOptions())
	if by := r.layout.GetPartitionBy(); by != "" {
		fmt.Fprintf(b, "\nPARTITIONED BY (%s)", by)
	}
	if r.comment != "" {
		fmt.Fprintf(b, "\nCOMMENT %s", QuoteString(r.comment))
	}
	if r.location != "" {
		fmt.Fprintf(b, "\nLOCATION %s", QuoteString(r.location))
	}
	if collation := r.stated.GetCollation(); collation != "" {
		fmt.Fprintf(b, "\nDEFAULT COLLATION %s", collation)
	}
	if filter := r.stated.GetRowFilter(); filter != nil {
		fmt.Fprintf(b, "\nWITH ROW FILTER %s ON (%s)", quoteFullName(filter.GetFunction()), strings.Join(filter.GetArguments(), ", "))
	}
	switch {
	case len(r.sortingKeys) > 0:
		fmt.Fprintf(b, "\nCLUSTER BY (%s)", strings.Join(r.sortingKeys, ", "))
	case r.stated.GetClusterByAuto():
		b.WriteString("\nCLUSTER BY AUTO")
	default:
	}
	writePairs(b, "TBLPROPERTIES", r.layout.GetProperties())
	if r.refresh != "" {
		b.WriteString("\n" + r.refresh)
	}
	if policy := r.stated.GetRefreshPolicy(); policy != "" {
		fmt.Fprintf(b, "\nREFRESH POLICY %s", policy)
	}
}

// writePairs writes a clause of pairs in name order.
func writePairs(b *strings.Builder, clause string, pairs map[string]string) {
	if len(pairs) == 0 {
		return
	}
	written := make([]string, 0, len(pairs))
	for _, name := range slices.Sorted(maps.Keys(pairs)) {
		written = append(written, QuoteString(name)+" = "+QuoteString(pairs[name]))
	}
	fmt.Fprintf(b, "\n%s (\n  %s)", clause, strings.Join(written, ",\n  "))
}

// quoteFullName quotes the parts of a full name. Unity Catalog allows no dot in
// one.
func quoteFullName(name string) string { return QualifiedName(strings.Split(name, ".")...) }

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
