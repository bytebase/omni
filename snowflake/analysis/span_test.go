package analysis

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/deparse"
	"github.com/bytebase/omni/snowflake/internal/testcontainer"
)

// TestQuerySpanFidelity holds Engine.QuerySpans to Snowflake: for each query of
// testdata/span/queries.sql, the output column names, each column's lineage and
// the tables read, as omni resolves them against the relations the account
// stored for the fixture, and as the account's plans state them.
// testdata/README.md says where each of the account's answers comes from.
func TestQuerySpanFidelity(t *testing.T) {
	span.Check(t, span.Suite[testcontainer.SpanFixture]{
		Pins:    testcontainer.Pins,
		PinRole: testcontainer.Span,
		Queries: span.ReadQueries(t),
		Omni:    omniSpan,
		Engine: func(t testing.TB) span.Engine[testcontainer.SpanFixture] {
			o := testcontainer.OpenSpans(t)
			return span.Engine[testcontainer.SpanFixture]{
				Build: o.Fixture,
				Ask: func(fixture testcontainer.SpanFixture, schema, query string) (span.Answer, error) {
					a, err := o.Span(schema, query)
					return accountSpan(fixture.Relations, a), err
				},
			}
		},
	})
}

// refused is the answer of a side that resolves no span, whatever its reason.
const refused = "refused"

// omniSpan is omni's answer in schema, against the metadata a sync stores. A
// plan reads through a view and names none, so the views are left out.
func omniSpan(fixture testcontainer.SpanFixture, schema, query string) span.Answer {
	database := spanMetadata(fixture)
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{
		DefaultDatabase: database.Name,
		DefaultSchema:   schema,
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) { return []string{database.Name}, nil },
			GetDatabase: func(context.Context, string) (*analysis.Database, error) {
				return &analysis.Database{Name: database.Name, Metadata: database, ObjectCaseSensitive: true}, nil
			},
		},
	}, []analysis.QuerySpanStatement{{Text: query, Start: analysis.Position{Line: 1, Column: 1}}})
	if err == nil && (spans[0].NotFoundError != nil || spans[0].FunctionNotSupportedError != nil) {
		err = errors.New("not resolved")
	}
	if err != nil {
		return span.Answer{Error: refused}
	}
	isView := func(c analysis.ColumnResource) bool {
		return slices.ContainsFunc(fixture.Relations, func(r testcontainer.SpanRelation) bool {
			return r.Schema == c.Schema && r.Name == c.Table && r.Kind == "VIEW"
		})
	}
	resolved := *spans[0]
	resolved.Results = slices.Clone(resolved.Results)
	resolved.SourceColumns = without(resolved.SourceColumns, isView)
	resolved.TablesBehindViews = without(resolved.TablesBehindViews, isView)
	for i := range resolved.Results {
		resolved.Results[i].SourceColumns = without(resolved.Results[i].SourceColumns, isView)
	}
	return span.AnswerOf(&resolved)
}

func without(set analysis.ColumnSet, drop func(analysis.ColumnResource) bool) analysis.ColumnSet {
	out := analysis.ColumnSet{}
	for c := range set {
		if !drop(c) {
			out[c] = true
		}
	}
	return out
}

// spanMetadata is the stored fixture as snowflake/driver's sync records them.
func spanMetadata(fixture testcontainer.SpanFixture) *metadata.DatabaseSchemaMetadata {
	database := &metadata.DatabaseSchemaMetadata{Name: testcontainer.Database}
	schemas := map[string]*metadata.SchemaMetadata{}
	for _, name := range []string{"HR", "PUBLIC", "SALES"} {
		schemas[name] = &metadata.SchemaMetadata{Name: name}
		database.Schemas = append(database.Schemas, schemas[name])
	}
	for _, r := range fixture.Relations {
		var columns []*metadata.ColumnMetadata
		for _, name := range r.Columns {
			columns = append(columns, &metadata.ColumnMetadata{Name: name})
		}
		schema := schemas[r.Schema]
		if r.Kind == "VIEW" {
			query, _ := deparse.ViewQuery(r.Definition)
			schema.Views = append(schema.Views, &metadata.ViewMetadata{Name: r.Name, Definition: query, Columns: columns})
			continue
		}
		schema.Tables = append(schema.Tables, &metadata.TableMetadata{Name: r.Name, Columns: columns})
	}
	for _, f := range fixture.Functions {
		schemas[f.Schema].Functions = append(schemas[f.Schema].Functions, &metadata.FunctionMetadata{Name: f.Name, Definition: f.Definition})
	}
	return database
}

// accountSpan is the account's answer. The plan for one output column also
// scans the columns that decide which rows there are, so those are not stated
// as its sources, nor as not being them. Neither is a column read in part,
// which the scan leaves unnamed.
func accountSpan(relations []testcontainer.SpanRelation, a testcontainer.SpanAnswer) span.Answer {
	out := span.Answer{Results: a.Columns, Tables: a.Tables}
	if a.Error != "" {
		return span.Answer{Error: refused}
	}
	for _, scanned := range a.Scanned {
		var sources []string
		for _, column := range scanned {
			if slices.Contains(a.Rows, column) || strings.HasSuffix(column, ".") {
				column = span.Unstated
			}
			sources = append(sources, positionNamed(relations, column))
		}
		out.Lineage = append(out.Lineage, sources)
	}
	return out
}

// positionNamed returns column by its name where the scan has its position, $n.
func positionNamed(relations []testcontainer.SpanRelation, column string) string {
	table, position, ok := strings.Cut(column, ".$")
	if !ok {
		return column
	}
	n, err := strconv.Atoi(position)
	for _, r := range relations {
		if err == nil && table == testcontainer.Database+"."+r.Schema+"."+r.Name && 0 < n && n <= len(r.Columns) {
			return table + "." + r.Columns[n-1]
		}
	}
	return column
}
