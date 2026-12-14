package analysis

import (
	"errors"
	"slices"
	"testing"

	"github.com/bytebase/omni/clickhouse/internal/testcontainer"
	"github.com/bytebase/omni/clickhouse/parser"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
)

// TestQuerySpanFidelity holds resolveQuerySpan to ClickHouse: for each query
// of testdata/span/queries.sql, the output column names, each column's
// lineage and the tables read, as omni resolves them against the schema
// ClickHouse stored for the fixture, and as ClickHouse states them.
// testdata/README.md says where each of ClickHouse's answers comes from.
func TestQuerySpanFidelity(t *testing.T) {
	span.Check(t, span.Suite[testcontainer.SpanFixture]{
		Pins:    testcontainer.Pins,
		Queries: span.ReadQueries(t),
		Omni:    omniSpan,
		Engine: func(t testing.TB) span.Engine[testcontainer.SpanFixture] {
			s := testcontainer.OpenSpans(t)
			return span.Engine[testcontainer.SpanFixture]{
				Build: s.Fixture,
				Ask: func(_ testcontainer.SpanFixture, session, statement string) (span.Answer, error) {
					a, err := s.Span(session, statement)
					if err != nil {
						return span.Answer{}, err
					}
					return engineSpan(a), nil
				},
			}
		},
	})
}

// omniSpan is resolveQuerySpan's answer, with the session's database as the
// default database, against the metadata a sync stores for the fixture.
func omniSpan(fx testcontainer.SpanFixture, session, statement string) span.Answer {
	resolved, err := resolveQuerySpan(statement, resolveOptions{
		DefaultDatabase: session,
		Catalog:         spanCatalog(fx),
	})
	var pe *parser.ParseError
	switch {
	case errors.As(err, &pe):
		return span.Answer{Error: "SYNTAX_ERROR"}
	case errors.Is(err, errAmbiguousColumn):
		return span.Answer{Error: "AMBIGUOUS_IDENTIFIER"}
	case err != nil:
		return span.Answer{Error: "omni: " + err.Error()}
	case resolved.NotFoundError != nil:
		// The error ClickHouse names for what is missing.
		nf := resolved.NotFoundError
		switch {
		case nf.Column != nil:
			return span.Answer{Error: "UNKNOWN_IDENTIFIER"}
		case nf.Table != nil:
			return span.Answer{Error: "UNKNOWN_TABLE"}
		default:
			return span.Answer{Error: "UNKNOWN_DATABASE"}
		}
	}
	return span.AnswerOf(resolved)
}

// spanCatalog is the stored schema as a sync records it: each database's
// tables and views with their columns, and each view's create_table_query
// as its definition.
func spanCatalog(fx testcontainer.SpanFixture) catalog {
	databases := map[string]spanDatabase{}
	for _, d := range fx.Databases {
		db := spanDatabase{tables: map[string]*metadata.TableMetadata{}, views: map[string]*metadata.ViewMetadata{}}
		columns := func(names []string) []*metadata.ColumnMetadata {
			var out []*metadata.ColumnMetadata
			for _, n := range names {
				out = append(out, &metadata.ColumnMetadata{Name: n})
			}
			return out
		}
		for _, t := range d.Tables {
			table := &metadata.TableMetadata{Name: t.Name, Columns: columns(t.Columns)}
			for _, c := range table.Columns {
				if computed, ok := t.Computed[c.Name]; ok {
					c.Generation = generation(computed)
				}
			}
			db.tables[t.Name] = table
		}
		for _, v := range d.Views {
			db.views[v.Name] = &metadata.ViewMetadata{Name: v.Name, Definition: v.Definition, Columns: columns(v.Columns)}
		}
		databases[d.Name] = db
	}
	return catalog{
		GetDatabase: func(name string) (Database, error) {
			if db, ok := databases[name]; ok {
				return db, nil
			}
			return nil, nil
		},
	}
}

// generation is an ALIAS or MATERIALIZED column as a sync records it.
func generation(c testcontainer.SpanComputed) *metadata.GenerationMetadata {
	g := &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_STORED, Expression: c.Expression}
	if c.Kind == "ALIAS" {
		g.Type = metadata.GenerationMetadata_TYPE_VIRTUAL
	}
	return g
}

type spanDatabase struct {
	tables map[string]*metadata.TableMetadata
	views  map[string]*metadata.ViewMetadata
}

func (d spanDatabase) GetTable(name string) *metadata.TableMetadata { return d.tables[name] }
func (d spanDatabase) GetView(name string) *metadata.ViewMetadata   { return d.views[name] }

// TableNames lists the tables and views, as a sync's metadata does.
func (d spanDatabase) TableNames() []string {
	var out []string
	for name := range d.tables {
		out = append(out, name)
	}
	for name := range d.views {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// engineSpan is ClickHouse's answer: the result set's column names, the
// analyzer's lineage of each, and query_log's tables.
func engineSpan(a testcontainer.SpanAnswer) span.Answer {
	if a.Error != "" {
		return span.Answer{Error: a.Error}
	}
	return span.Answer{Results: a.Columns, Lineage: a.Lineage, Tables: a.Tables}
}
