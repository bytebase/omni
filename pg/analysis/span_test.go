package analysis

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/span"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// TestQuerySpanFidelity holds getQuerySpan to PostgreSQL: for each query
// of testdata/span/queries.sql, the output column names, each column's
// lineage and the relations read, as omni resolves them against the schema
// PostgreSQL stored for the fixture, and as PostgreSQL states them.
// testdata/README.md says where each of PostgreSQL's answers comes from.
func TestQuerySpanFidelity(t *testing.T) {
	span.Check(t, span.Suite[testcontainer.SpanFixture]{
		Pins:    testcontainer.Pins,
		PinRole: testcontainer.PG18,
		Queries: span.ReadQueries(t),
		Omni: func(fx testcontainer.SpanFixture, session, statement string) span.Answer {
			return omniSpan(t, fx, session, statement)
		},
		Engine: func(t testing.TB) span.Engine[testcontainer.SpanFixture] {
			o := testcontainer.OpenSpans(t, testcontainer.PG18)
			return span.Engine[testcontainer.SpanFixture]{
				Build: o.Fixture,
				Ask: func(_ testcontainer.SpanFixture, session, statement string) (span.Answer, error) {
					a, err := o.Span(session, statement)
					if err != nil {
						return span.Answer{}, err
					}
					return engineSpan(a), nil
				},
			}
		},
	})
}

// omniSpan is getQuerySpan's answer, resolved as Bytebase resolves it for
// PostgreSQL: in the fixture's database, under the session's search_path,
// against the metadata a sync stores, with names matched exactly.
func omniSpan(t testing.TB, fx testcontainer.SpanFixture, session, statement string) span.Answer {
	meta := spanMetadata(fx)
	extractor := func() *querySpanExtractor {
		return newQuerySpanExtractor(meta.GetName(), strings.Split(session, ","), testCatalog(meta))
	}
	resolved, err := extractor().getQuerySpan(context.Background(), statement)
	if err == nil {
		access, err := extractor().resolveAccess(statement)
		checkAccess(t, statement, resolved, access, err)
	}
	switch {
	case err != nil:
		return span.Answer{Error: "omni"}
	case resolved.NotFoundError != nil:
		return span.Answer{Error: "omni: not found"}
	}
	return span.AnswerOf(resolved)
}

// spanMetadata is the stored schema as Bytebase's sync records it.
func spanMetadata(fx testcontainer.SpanFixture) *metadatapb.DatabaseSchemaMetadata {
	columns := func(cols []testcontainer.SpanColumn) []*metadatapb.ColumnMetadata {
		var out []*metadatapb.ColumnMetadata
		for _, c := range cols {
			out = append(out, &metadatapb.ColumnMetadata{Name: c.Name, Type: c.Type, Nullable: true})
		}
		return out
	}
	meta := &metadatapb.DatabaseSchemaMetadata{Name: fx.Database}
	for _, s := range fx.Schemas {
		schema := &metadatapb.SchemaMetadata{Name: s.Name}
		for _, t := range s.Tables {
			table := &metadatapb.TableMetadata{Name: t.Name, Columns: columns(t.Columns)}
			for _, p := range t.Partitions {
				table.Partitions = append(table.Partitions, &metadatapb.TablePartitionMetadata{Name: p})
			}
			schema.Tables = append(schema.Tables, table)
		}
		for _, v := range s.Views {
			schema.Views = append(schema.Views, &metadatapb.ViewMetadata{Name: v.Name, Definition: v.Definition, Columns: columns(v.Columns)})
		}
		for _, v := range s.MaterializedViews {
			schema.MaterializedViews = append(schema.MaterializedViews, &metadatapb.MaterializedViewMetadata{Name: v.Name, Definition: v.Definition})
		}
		meta.Schemas = append(meta.Schemas, schema)
	}
	return meta
}

// engineSpan is PostgreSQL's answer. Its RowDescription names the table
// column of an output column that is a plain column reference, followed
// through subqueries, common table expressions and joins, and nothing for
// any other: a column it names nothing for is span.Unstated. A whole-row
// reference names its relation and attribute number 0, which stands for
// every column of the relation.
func engineSpan(a testcontainer.SpanAnswer) span.Answer {
	if a.Error != "" {
		return span.Answer{Error: a.Error}
	}
	out := span.Answer{Tables: a.Tables}
	for _, c := range a.Columns {
		out.Results = append(out.Results, c.Name)
		sources := c.Sources
		if len(sources) == 0 {
			sources = []string{span.Unstated}
		}
		out.Lineage = append(out.Lineage, sources)
	}
	return out
}
