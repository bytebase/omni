package analysis

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go/service/sql"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/internal/testcontainer"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
)

// spanSchemas are the schemas that a fixture of testdata/span makes.
const spanSchemas = "'omni_span', 'omni_span_hr'"

// TestQuerySpanFidelity holds Engine.QuerySpans to the workspace: for each query
// of testdata/span/queries.sql, the names of its columns, what each is made of
// and the tables read, as omni resolves them against what the workspace stored
// for the fixture, and as the workspace's plans state them. EXPLAIN and DESCRIBE
// run nothing. testdata/README.md says how the plans are read.
func TestQuerySpanFidelity(t *testing.T) {
	span.Check(t, span.Suite[*metadata.DatabaseSchemaMetadata]{
		Pins:    testcontainer.Pins,
		PinRole: testcontainer.Driver,
		Queries: span.ReadQueries(t),
		Omni: func(database *metadata.DatabaseSchemaMetadata, schema, query string) span.Answer {
			return omniSpan(t, database, schema, query)
		},
		Engine: func(tb testing.TB) span.Engine[*metadata.DatabaseSchemaMetadata] {
			client := testcontainer.Open(t)
			ask := func(schema, statement string) ([][]string, error) {
				response, err := client.StatementExecution.ExecuteStatement(context.Background(), sql.ExecuteStatementRequest{
					Statement: statement, WarehouseId: testcontainer.WarehouseID, Catalog: testcontainer.Catalog, Schema: schema, WaitTimeout: "50s",
				})
				if err != nil {
					return nil, err
				}
				switch response.Status.State {
				case sql.StatementStateSucceeded:
				case sql.StatementStateFailed:
					return nil, refusal(response.Status.Error.Message)
				default:
					return nil, fmt.Errorf("the statement is %s", response.Status.State)
				}
				if response.Result == nil {
					return nil, nil
				}
				return response.Result.DataArray, nil
			}
			tb.Cleanup(func() {
				if _, err := ask("default", "BEGIN DROP SCHEMA IF EXISTS omni_span CASCADE; DROP SCHEMA IF EXISTS omni_span_hr CASCADE; END"); err != nil {
					t.Errorf("drop the fixture: %v", err)
				}
			})
			return span.Engine[*metadata.DatabaseSchemaMetadata]{
				Build: func(ddl string) (*metadata.DatabaseSchemaMetadata, error) {
					if _, err := ask("default", ddl); err != nil {
						return nil, err
					}
					columns, err := ask("default", "SELECT table_schema, table_name, column_name, full_data_type FROM information_schema.columns WHERE table_schema IN ("+spanSchemas+") ORDER BY table_schema, table_name, ordinal_position")
					if err != nil {
						return nil, err
					}
					views, err := ask("default", "SELECT table_schema, table_name, view_definition FROM information_schema.views WHERE table_schema IN ("+spanSchemas+") ORDER BY table_schema, table_name")
					if err != nil {
						return nil, err
					}
					return spanMetadata(columns, views, ddl), nil
				},
				Ask: func(database *metadata.DatabaseSchemaMetadata, schema, query string) (span.Answer, error) {
					described, err := ask(schema, "DESCRIBE QUERY "+query)
					if _, ok := err.(refusal); ok {
						return span.Answer{Error: refused}, nil
					}
					if err != nil {
						return span.Answer{}, err
					}
					plan, err := ask(schema, "EXPLAIN EXTENDED "+query)
					if err != nil {
						return span.Answer{}, err
					}
					return planSpan(described, plan[0][0])
				},
			}
		},
	})
}

// refused is the answer of a side that resolves no span, whatever its reason.
const refused = "refused"

// refusal is what the workspace says of a statement it does not take.
type refusal string

func (r refusal) Error() string { return string(r) }

// planSpan reads the columns that DESCRIBE QUERY lists and the plan of a query.
func planSpan(described [][]string, plan string) (span.Answer, error) {
	var out span.Answer
	for _, row := range described {
		out.Results = append(out.Results, row[0])
	}
	reader := planReader{ctes: map[string][]attribute{}, tables: map[string]bool{}}
	columns := reader.read(readPlan(plan), nil, true)
	if len(reader.unread) > 0 {
		return out, fmt.Errorf("the plan is not understood: %s\n%s", strings.Join(reader.unread, "; "), plan)
	}
	if len(columns) != len(out.Results) {
		return out, fmt.Errorf("the plan returns %d columns and the query %d\n%s", len(columns), len(out.Results), plan)
	}
	for _, column := range columns {
		var sources []string
		for source := range column.sources {
			sources = append(sources, source)
		}
		out.Lineage = append(out.Lineage, sources)
	}
	for table := range reader.tables {
		out.Tables = append(out.Tables, table)
	}
	return out, nil
}

// omniSpan is omni's answer in schema. A plan reads through a view or a function
// and names neither as a source, so those are left out.
func omniSpan(t *testing.T, database *metadata.DatabaseSchemaMetadata, schema, query string) span.Answer {
	resolved, err := spanOf(t, database, schema, query)
	if err != nil {
		return span.Answer{Error: refused}
	}
	stored := func(c analysis.ColumnResource) bool {
		for _, s := range database.Schemas {
			if s.Name == c.Schema {
				return !slices.ContainsFunc(s.Views, func(v *metadata.ViewMetadata) bool { return v.Name == c.Table }) &&
					!slices.ContainsFunc(s.Functions, func(f *metadata.FunctionMetadata) bool { return f.Name == c.Table })
			}
		}
		return true
	}
	only := func(set analysis.ColumnSet) analysis.ColumnSet {
		out := analysis.ColumnSet{}
		for c := range set {
			if stored(c) {
				out[c] = true
			}
		}
		return out
	}
	resolved.SourceColumns, resolved.TablesBehindViews = only(resolved.SourceColumns), only(resolved.TablesBehindViews)
	for i := range resolved.Results {
		resolved.Results[i].SourceColumns = only(resolved.Results[i].SourceColumns)
	}
	return span.AnswerOf(resolved)
}

// spanOf resolves one query, and returns what keeps its lineage from being known
// as an error. It holds what the span reads to the statement's access.
func spanOf(t *testing.T, database *metadata.DatabaseSchemaMetadata, schema, query string) (*analysis.ResolvedSpan, error) {
	t.Helper()
	request := analysis.QuerySpanRequest{DefaultDatabase: database.Name, DefaultSchema: schema, Catalog: catalogOf(database)}
	statements := []analysis.QuerySpanStatement{{Text: query, Start: analysis.Position{Line: 1, Column: 1}}}
	spans, err := Engine.QuerySpans(context.Background(), request, statements)
	if err != nil {
		return nil, err
	}
	resolved := spans[0]
	accesses, err := Engine.Accesses(context.Background(), request, statements)
	if err != nil {
		accesses = []*analysis.StatementAccess{nil}
	}
	span.CheckAccess(t, query, resolved, accesses[0], err)
	switch {
	case resolved.NotFoundError != nil:
		return resolved, resolved.NotFoundError
	case resolved.LookupError != nil:
		return resolved, resolved.LookupError
	case resolved.UnresolvedColumnsError != nil:
		return resolved, resolved.UnresolvedColumnsError
	case resolved.FunctionNotSupportedError != nil:
		return resolved, resolved.FunctionNotSupportedError
	default:
		return resolved, nil
	}
}

func catalogOf(databases ...*metadata.DatabaseSchemaMetadata) analysis.Catalog {
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) {
			var names []string
			for _, database := range databases {
				names = append(names, database.Name)
			}
			return names, nil
		},
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			for _, database := range databases {
				if database.Name == name {
					return &analysis.Database{Name: name, Metadata: database}, nil
				}
			}
			return nil, nil
		},
	}
}

// spanMetadata is what a sync holds of a fixture: the relations the workspace
// stored, and the functions as the fixture makes them. columns are rows of a
// schema, table, column and type, and views of a schema, view and query.
func spanMetadata(columns, views [][]string, fixture string) *metadata.DatabaseSchemaMetadata {
	database := &metadata.DatabaseSchemaMetadata{Name: testcontainer.Catalog}
	schema := func(name string) *metadata.SchemaMetadata {
		for _, s := range database.Schemas {
			if s.Name == name {
				return s
			}
		}
		s := &metadata.SchemaMetadata{Name: name}
		database.Schemas = append(database.Schemas, s)
		return s
	}
	made := map[string]*metadata.ViewMetadata{}
	for _, row := range views {
		view := &metadata.ViewMetadata{Name: row[1], Definition: row[2]}
		made[row[0]+"."+row[1]] = view
		schema(row[0]).Views = append(schema(row[0]).Views, view)
	}
	for _, row := range columns {
		column := &metadata.ColumnMetadata{Name: row[2], Type: row[3]}
		if view := made[row[0]+"."+row[1]]; view != nil {
			view.Columns = append(view.Columns, column)
			continue
		}
		s := schema(row[0])
		if n := len(s.Tables); n == 0 || s.Tables[n-1].Name != row[1] {
			s.Tables = append(s.Tables, &metadata.TableMetadata{Name: row[1]})
		}
		table := s.Tables[len(s.Tables)-1]
		table.Columns = append(table.Columns, column)
	}
	for statement := range strings.SplitSeq(fixture, ";\n") {
		signature, ok := strings.CutPrefix(statement, "CREATE FUNCTION ")
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(signature, "(")
		in, name, _ := strings.Cut(name, ".")
		schema(in).Functions = append(schema(in).Functions, &metadata.FunctionMetadata{Name: name, Definition: statement})
	}
	return database
}
