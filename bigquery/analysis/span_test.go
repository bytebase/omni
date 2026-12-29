package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/bigquery/internal/testcontainer"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
)

// TestQuerySpanFidelity holds the resolver to BigQuery: for each query of
// testdata/span/queries.sql, the output column names and the tables read, as
// omni resolves them against the relations BigQuery stored for the fixture,
// and as a dry run of the query states them. testdata/README.md says where
// each of BigQuery's answers comes from.
func TestQuerySpanFidelity(t *testing.T) {
	span.Check(t, span.Suite[[]testcontainer.SpanRelation]{
		Pins:    testcontainer.Pins,
		PinRole: testcontainer.Span,
		Queries: span.ReadQueries(t),
		Omni: func(relations []testcontainer.SpanRelation, session, statement string) span.Answer {
			return omniSpan(t, relations, session, statement)
		},
		Engine: func(t testing.TB) span.Engine[[]testcontainer.SpanRelation] {
			o := testcontainer.OpenSpan(t)
			return span.Engine[[]testcontainer.SpanRelation]{
				Build: func(ddl string) ([]testcontainer.SpanRelation, error) {
					a, err := o.Fixture(ddl)
					return a.Relations, err
				},
				Ask: func(_ []testcontainer.SpanRelation, _, statement string) (span.Answer, error) {
					a, err := o.Query(statement)
					if err != nil {
						return span.Answer{}, err
					}
					return engineSpan(a), nil
				},
			}
		},
	})
}

// omniSpan is the resolver's answer, resolved as Bytebase resolves it for
// BigQuery, with the session's dataset as the default one, against the
// metadata its sync stores.
func omniSpan(t testing.TB, relations []testcontainer.SpanRelation, session, statement string) span.Answer {
	meta := spanMetadata(session, relations)
	opts := bigqueryResolveOptions()
	opts.DefaultDatabase = session
	opts.GetDatabaseMetadata = func(database string) (*metadata.DatabaseSchemaMetadata, error) {
		if database == session {
			return meta, nil
		}
		return nil, &analysis.ResourceNotFoundError{Database: &database}
	}
	resolved, err := checkedSpan(t, statement, opts)
	if err != nil {
		return span.Answer{Error: "omni"}
	}
	return span.AnswerOf(resolved)
}

// qualifySpan names a table as BigQuery's dry run does: dataset.table, or
// dataset.INFORMATION_SCHEMA.view for a system view.
func qualifySpan(c analysis.ColumnResource) string {
	if c.Schema != "" {
		return c.Database + "." + c.Schema + "." + c.Table
	}
	return c.Database + "." + c.Table
}

// spanMetadata is the stored dataset as bigquery/driver's sync records it
// (bigquery/driver/sync.go): one unnamed schema holding every table of the
// dataset with its columns in order, and every view with its columns in order
// and its definition.
func spanMetadata(dataset string, relations []testcontainer.SpanRelation) *metadata.DatabaseSchemaMetadata {
	schema := &metadata.SchemaMetadata{}
	for _, r := range relations {
		var columns []*metadata.ColumnMetadata
		for i, c := range r.Columns {
			columns = append(columns, &metadata.ColumnMetadata{Name: c, Position: int32(i + 1), Nullable: true})
		}
		if r.View {
			schema.Views = append(schema.Views, &metadata.ViewMetadata{Name: r.Name, Definition: r.Definition, Columns: columns})
			continue
		}
		schema.Tables = append(schema.Tables, &metadata.TableMetadata{Name: r.Name, Columns: columns})
	}
	return &metadata.DatabaseSchemaMetadata{Name: dataset, Schemas: []*metadata.SchemaMetadata{schema}}
}

// engineSpan is BigQuery's answer. A dry run states no column's sources, so
// every column's lineage is unstated.
func engineSpan(a testcontainer.SpanAnswer) span.Answer {
	if a.Error != "" {
		return span.Answer{Error: a.Error}
	}
	out := span.Answer{Results: a.Columns, Tables: a.Tables}
	for range a.Columns {
		out.Lineage = append(out.Lineage, []string{span.Unstated})
	}
	return out
}
