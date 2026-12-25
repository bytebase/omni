package analysis

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
	"github.com/bytebase/omni/mysql/parser"
)

// TestQuerySpanFidelity holds resolveQuerySpan to MySQL: for each query of
// testdata/span/queries.sql, the output column names, each column's lineage
// and the tables read, as omni resolves them against the schema MySQL
// stored for the fixture, and as MySQL states them. testdata/README.md says
// where each of MySQL's answers comes from.
func TestQuerySpanFidelity(t *testing.T) {
	span.Check(t, span.Suite[testcontainer.SpanFixture]{
		Pins:    testcontainer.Pins,
		PinRole: testcontainer.SpanRole,
		Queries: span.ReadQueries(t),
		Omni: func(stored testcontainer.SpanFixture, session, statement string) span.Answer {
			return omniSpan(t, stored, session, statement)
		},
		Engine: func(t testing.TB) span.Engine[testcontainer.SpanFixture] {
			s := testcontainer.OpenSpans(t)
			return span.Engine[testcontainer.SpanFixture]{
				Build: s.Fixture,
				Ask: func(stored testcontainer.SpanFixture, session, statement string) (span.Answer, error) {
					a, err := s.Span(session, statement)
					if err != nil {
						return span.Answer{}, err
					}
					return engineSpan(stored, a)
				},
			}
		},
	})
}

// omniSpan is resolveQuerySpan's answer, resolved as Bytebase resolves it
// for MySQL: the session's database is the default database, against the
// metadata a sync stores, case-sensitively, as on a server with
// lower_case_table_names 0, the pinned server's.
func omniSpan(t testing.TB, fx testcontainer.SpanFixture, session, statement string) span.Answer {
	resolved, err := checkedSpan(t, statement, resolveOptions{
		DefaultDatabase: session,
		Catalog:         spanCatalog(fx),
	})
	var pe *parser.ParseError
	switch {
	case errors.As(err, &pe):
		return span.Answer{Error: "1064"}
	case err != nil:
		return span.Answer{Error: "omni"}
	case resolved.NotFoundError != nil:
		// The error MySQL gives for what is missing.
		nf := resolved.NotFoundError
		switch {
		case nf.Column != nil:
			return span.Answer{Error: "1054"}
		case nf.Table != nil:
			return span.Answer{Error: "1146"}
		default:
			return span.Answer{Error: "1049"}
		}
	}
	return span.AnswerOf(resolved)
}

// spanCatalog is the stored schema as Bytebase's sync records it: each
// database's tables and views with their columns, and each view's
// definition as information_schema holds it.
func spanCatalog(fx testcontainer.SpanFixture) Catalog {
	databases := map[string]spanDatabase{}
	var names []string
	for _, d := range fx.Databases {
		db := spanDatabase{name: d.Name, tables: map[string]*metadata.TableMetadata{}, views: map[string]*metadata.ViewMetadata{}}
		columns := func(r testcontainer.SpanRelation) []*metadata.ColumnMetadata {
			var out []*metadata.ColumnMetadata
			for _, n := range r.Columns {
				out = append(out, &metadata.ColumnMetadata{Name: n, Nullable: true, IsInvisible: slices.Contains(r.Invisible, n)})
			}
			return out
		}
		for _, t := range d.Tables {
			db.tableNames = append(db.tableNames, t.Name)
			db.tables[t.Name] = &metadata.TableMetadata{Name: t.Name, Columns: columns(t)}
		}
		for _, v := range d.Views {
			db.viewNames = append(db.viewNames, v.Name)
			db.views[v.Name] = &metadata.ViewMetadata{Name: v.Name, Definition: v.Definition, Columns: columns(v)}
		}
		databases[d.Name] = db
		names = append(names, d.Name)
	}
	return Catalog{
		ListDatabaseNames: func() ([]string, error) { return names, nil },
		GetDatabase: func(name string) (Database, error) {
			if db, ok := databases[name]; ok {
				return db, nil
			}
			return nil, nil
		},
	}
}

type spanDatabase struct {
	name                  string
	tableNames, viewNames []string
	tables                map[string]*metadata.TableMetadata
	views                 map[string]*metadata.ViewMetadata
}

func (d spanDatabase) Name() string                                 { return d.name }
func (d spanDatabase) HasSchema() bool                              { return true }
func (d spanDatabase) ListTableNames() []string                     { return d.tableNames }
func (d spanDatabase) GetTable(name string) *metadata.TableMetadata { return d.tables[name] }
func (d spanDatabase) ListViewNames() []string                      { return d.viewNames }
func (d spanDatabase) GetView(name string) *metadata.ViewMetadata   { return d.views[name] }

// engineSpan is MySQL's answer:
//
//   - results: each column definition's name in the prepared statement's
//     result set.
//   - lineage: read from the query MySQL resolved (span_resolved_test.go),
//     where a view's column reads through the view's definition.
//   - tables: the tables the plan accesses. The plan names a view's tables
//     and never the view, and leaves out a table it read while optimizing,
//     so a query that reads a view or whose plan hides a table states its
//     tables with Unstated.
func engineSpan(fx testcontainer.SpanFixture, a testcontainer.SpanAnswer) (span.Answer, error) {
	if a.Error != "" {
		return span.Answer{Error: a.Error}, nil
	}
	var out span.Answer
	for _, c := range a.Columns {
		out.Results = append(out.Results, c.Name)
	}
	lineage, err := resolvedLineage(fx, a.Resolved)
	if err != nil {
		return out, fmt.Errorf("read the resolved query: %w\n    %s", err, a.Resolved)
	}
	if len(lineage) != len(out.Results) {
		return out, fmt.Errorf("the resolved query has %d columns and the result set %d:\n    %s", len(lineage), len(out.Results), a.Resolved)
	}
	out.Lineage = lineage
	out.Tables = a.Tables
	if a.ReadsView || a.Hidden {
		out.Tables = append(out.Tables, span.Unstated)
	}
	return out, nil
}
