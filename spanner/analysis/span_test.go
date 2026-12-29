package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/internal/testcontainer"
)

// spanDatabase is the database omni resolves the span suite's queries in.
// The emulator's database has another name in every recording, and neither
// answer names it.
const spanDatabase = "spandb"

// TestQuerySpanFidelity holds the resolver to the pinned Spanner
// emulator: for each query of testdata/span/queries.sql, the output column
// names and the tables read, as omni resolves them against the schema the
// emulator stored for the fixture, and as the emulator states them.
// testdata/README.md says where each of its answers comes from.
func TestQuerySpanFidelity(t *testing.T) {
	span.Check(t, span.Suite[[]testcontainer.SpanSchema]{
		Pins:    testcontainer.Pins,
		Queries: span.ReadQueries(t),
		Omni: func(schemas []testcontainer.SpanSchema, _, statement string) span.Answer {
			return omniSpan(t, schemas, statement)
		},
		Engine: func(t testing.TB) span.Engine[[]testcontainer.SpanSchema] {
			o := testcontainer.Open(t)
			return span.Engine[[]testcontainer.SpanSchema]{
				Build: func(ddl string) ([]testcontainer.SpanSchema, error) {
					a, err := o.SpanFixture(ddl)
					return a.Schemas, err
				},
				Ask: func(_ []testcontainer.SpanSchema, _, statement string) (span.Answer, error) {
					a, err := o.Span(statement)
					if err != nil {
						return span.Answer{}, err
					}
					return engineSpan(a), nil
				},
			}
		},
	})
}

// omniSpan is the resolver's answer, resolved as Bytebase resolves it
// for Spanner, against the metadata its sync stores.
func omniSpan(t testing.TB, schemas []testcontainer.SpanSchema, statement string) span.Answer {
	meta := spanMetadata(schemas)
	opts := spannerResolveOptions()
	opts.DefaultDatabase = spanDatabase
	opts.GetDatabaseMetadata = func(database string) (*metadata.DatabaseSchemaMetadata, error) {
		if database == spanDatabase {
			return meta, nil
		}
		return nil, &analysis.ResourceNotFoundError{Database: &database}
	}
	resolved, err := checkedSpan(t, statement, opts)
	if err != nil {
		return span.Answer{Error: "omni"}
	}
	// Not span.AnswerOf: the names leave out the database (spanDatabase).
	var a span.Answer
	for _, read := range []analysis.ColumnSet{resolved.SourceColumns, resolved.TablesBehindViews} {
		for c := range read {
			a.Tables = append(a.Tables, qualifySpan(c.Schema, c.Table))
		}
	}
	for _, r := range resolved.Results {
		a.Results = append(a.Results, r.Name)
		var sources []string
		for c := range r.SourceColumns {
			sources = append(sources, qualifySpan(c.Schema, c.Table)+"."+c.Column)
		}
		a.Lineage = append(a.Lineage, sources)
	}
	return a
}

func qualifySpan(schema, name string) string {
	if schema == "" {
		return name
	}
	return schema + "." + name
}

// spanMetadata is the stored schema as Bytebase's sync records it
// (spanner/driver/sync.go): every schema, the default one named "", with its
// tables, and its views with their definitions and columns.
func spanMetadata(schemas []testcontainer.SpanSchema) *metadata.DatabaseSchemaMetadata {
	columns := func(cols []testcontainer.SpanColumn) []*metadata.ColumnMetadata {
		var out []*metadata.ColumnMetadata
		for _, c := range cols {
			out = append(out, &metadata.ColumnMetadata{Name: c.Name, Type: c.Type, Nullable: true})
		}
		return out
	}
	meta := &metadata.DatabaseSchemaMetadata{Name: spanDatabase}
	for _, s := range schemas {
		schema := &metadata.SchemaMetadata{Name: s.Name}
		for _, t := range s.Tables {
			schema.Tables = append(schema.Tables, &metadata.TableMetadata{Name: t.Name, Columns: columns(t.Columns)})
		}
		for _, v := range s.Views {
			schema.Views = append(schema.Views, &metadata.ViewMetadata{Name: v.Name, Definition: v.Definition, Columns: columns(v.Columns)})
		}
		meta.Schemas = append(meta.Schemas, schema)
	}
	return meta
}

// engineSpan is the emulator's answer. It states no column's sources, so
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
