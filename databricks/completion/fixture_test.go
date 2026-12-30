package completion

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// fixtureSchema is the scratch schema the recorded tests create and drop, in the
// catalog of testcontainer.Catalog.
const fixtureSchema = "omni_completion"

// fixtureDDL creates in fixtureSchema what fixture describes.
var fixtureDDL = []string{
	"CREATE TABLE t (a INT, b STRING, `Mixed Case` INT, arr ARRAY<INT>) TBLPROPERTIES ('delta.columnMapping.mode' = 'name')",
	"CREATE TABLE u (a INT, c STRING, `order` INT)",
	"CREATE VIEW v AS SELECT a AS va, c AS vc FROM u",
	"CREATE FUNCTION f(x INT) RETURNS INT RETURN x + 1",
	"CREATE FUNCTION tf(n INT) RETURNS TABLE (tx INT, ty STRING) RETURN SELECT n, 'y'",
	"CREATE FUNCTION nested(n INT) RETURNS TABLE (payload STRUCT<x: INT, y: MAP<STRING, INT>>, id INT) RETURN SELECT named_struct('x', n, 'y', map('k', n)), n",
}

func columnsNamed(typed ...string) []*metadata.ColumnMetadata {
	var out []*metadata.ColumnMetadata
	for _, c := range typed {
		name, typ, _ := strings.Cut(c, ":")
		out = append(out, &metadata.ColumnMetadata{Name: name, Type: typ})
	}
	return out
}

// fixture is the synced metadata of two catalogs: workspace, whose
// omni_completion schema a recording creates, and other.
func fixture() analysis.Catalog {
	databases := map[string]*metadata.DatabaseSchemaMetadata{
		"workspace": {Name: "workspace", Schemas: []*metadata.SchemaMetadata{
			{Name: fixtureSchema,
				Tables: []*metadata.TableMetadata{
					{Name: "t", Comment: "the t table", Columns: columnsNamed("a:INT", "b:STRING", "Mixed Case:INT", "arr:ARRAY<INT>")},
					{Name: "u", Columns: columnsNamed("a:INT", "c:STRING", "order:INT")},
				},
				Views: []*metadata.ViewMetadata{{Name: "v", Columns: columnsNamed("va:INT", "vc:STRING")}},
				Functions: []*metadata.FunctionMetadata{
					{Name: "f", Signature: "f(x INT)", Definition: "CREATE FUNCTION f(x INT) RETURNS INT RETURN x + 1"},
					{Name: "tf", Signature: "tf(n INT)", Definition: "CREATE FUNCTION tf(n INT) RETURNS TABLE (tx INT, ty STRING) RETURN SELECT n, 'y'"},
					{Name: "nested", Signature: "nested(n INT)", Definition: "CREATE FUNCTION nested(n INT) RETURNS TABLE (payload STRUCT<x: INT, y: MAP<STRING, INT>>, id INT) RETURN SELECT named_struct('x', n, 'y', map('k', n)), n"},
				},
				Procedures: []*metadata.ProcedureMetadata{{Name: "refresh_all", Signature: "refresh_all()"}},
			},
			{Name: "sales",
				Tables:            []*metadata.TableMetadata{{Name: "orders", Columns: columnsNamed("id:BIGINT", "total:DECIMAL(10,2)")}},
				ExternalTables:    []*metadata.ExternalTableMetadata{{Name: "raw", Columns: columnsNamed("line:STRING")}},
				MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "daily", Columns: columnsNamed("day:DATE")}},
			},
		}},
		"other": {Name: "other", Schemas: []*metadata.SchemaMetadata{
			{Name: "default", Tables: []*metadata.TableMetadata{{Name: "far", Columns: columnsNamed("z:INT")}}},
		}},
	}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"other", "workspace"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if meta := databases[name]; meta != nil {
				return &analysis.Database{Name: name, Metadata: meta}, nil
			}
			return nil, nil
		},
	}
}

func fixtureRequest() analysis.CompletionRequest {
	return analysis.CompletionRequest{DefaultDatabase: "workspace", DefaultSchema: fixtureSchema, Catalog: fixture()}
}

// completeAt completes sql, whose caret is the first ‸.
func completeAt(t testing.TB, request analysis.CompletionRequest, sql string) []analysis.Candidate {
	t.Helper()
	before, after, ok := strings.Cut(sql, "‸")
	require.True(t, ok, "no caret in %s", sql)
	line := strings.Count(before, "\n") + 1
	column := 0
	for _, r := range before[strings.LastIndex(before, "\n")+1:] {
		column++
		if r > 0xFFFF {
			column++
		}
	}
	return Engine.Complete(context.Background(), request, before+after, line, column)
}

// texts returns the texts of the candidates of a type.
func texts(candidates []analysis.Candidate, types ...analysis.CandidateType) []string {
	var out []string
	for _, c := range candidates {
		if slices.Contains(types, c.Type) {
			out = append(out, c.Text)
		}
	}
	return out
}
