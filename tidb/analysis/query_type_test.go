package analysis

import (
	"context"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/parser"
)

func TestGetQueryType(t *testing.T) {
	tests := []struct {
		statement string
		want      analysis.QueryType
	}{
		{"SET PASSWORD = 'p'", analysis.DDL},
		{"SET PASSWORD FOR u = 'p'", analysis.DDL},
		{"SET DEFAULT ROLE r TO u", analysis.DDL},
		{"SET CONFIG tikv `log.level` = 'info'", analysis.DDL},
		{"SET BINDING DISABLED FOR SELECT * FROM t", analysis.DDL},
		{"SET GLOBAL tidb_mem_quota_query = 1", analysis.DDL},
		{"SET @@GLOBAL.tidb_mem_quota_query = 1", analysis.DDL},
		{"SET @@global.tidb_mem_quota_query = 1", analysis.DDL},
		{"SET sql_mode = '', GLOBAL tidb_mem_quota_query = 1", analysis.DDL},
		{"SET GLOBAL TRANSACTION ISOLATION LEVEL READ COMMITTED", analysis.DDL},
		{"SET sql_mode = ''", analysis.Select},
		{"SET SESSION sql_mode = ''", analysis.Select},
		{"SET @@SESSION.sql_mode = ''", analysis.Select},
		{"SET @x = 1", analysis.Select},
		{"SET NAMES utf8mb4", analysis.Select},
		{"SET TRANSACTION ISOLATION LEVEL READ COMMITTED", analysis.Select},
		{"SET RESOURCE GROUP rg", analysis.Select},
		{"SET ROLE r", analysis.Select},
		{"USE db", analysis.Select},
		{"HELP 'select'", analysis.SelectInfoSchema},
		{"CALIBRATE RESOURCE WORKLOAD TPCC", analysis.SelectInfoSchema},
		{"ADMIN SHOW DDL JOBS", analysis.SelectInfoSchema},
		{"ADMIN SHOW SLOW RECENT 10", analysis.SelectInfoSchema},
		{"ADMIN CHECK TABLE t", analysis.DML},
		{"ADMIN CANCEL DDL JOBS 1", analysis.DML},
		{"ADMIN FLUSH BINDINGS", analysis.DML},
		{"ADMIN PLUGINS ENABLE p", analysis.DDL},
		{"ADMIN REPAIR TABLE t CREATE TABLE t (a INT)", analysis.DDL},
		{"BACKUP DATABASE * TO 's3://bucket/path'", analysis.DML},
		{"BACKUP LOGS TO 's3://bucket/path'", analysis.DML},
		{"STOP BACKUP LOGS", analysis.DML},
		{"RESTORE DATABASE * FROM 's3://bucket/path'", analysis.DDL},
		{"RESTORE POINT FROM 's3://bucket/path'", analysis.DDL},
		{"SHOW BACKUP LOGS STATUS", analysis.SelectInfoSchema},
		{"SHOW BR JOB 1", analysis.SelectInfoSchema},
		{"CANCEL BR JOB 1", analysis.DML},
		{"RECOMMEND INDEX RUN", analysis.DML},
		{"RECOMMEND INDEX SET max_num_index = 10", analysis.DML},
		{"RECOMMEND INDEX SHOW", analysis.SelectInfoSchema},
		{"LOCK STATS t", analysis.DML},
		{"UNLOCK STATS t", analysis.DML},
		{"DISTRIBUTE TABLE t RULE 'leader-scatter' ENGINE 'tikv'", analysis.DML},
		{"CANCEL DISTRIBUTION JOB 1", analysis.DML},
		{"CANCEL IMPORT JOB 1", analysis.DML},
		{"BINLOG 'x'", analysis.DML},
	}
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: emptyDatabaseCatalog("db")}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			spans, err := Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: tc.statement}})
			require.NoError(t, err)
			require.Equal(t, tc.want, spans[0].Type)
		})
	}

	// These parse only inside a stored program's body, or are statements TiDB
	// does not run; they keep MySQL's classes.
	for _, node := range []ast.Node{
		&ast.BeginEndBlock{}, &ast.CaseStmtNode{}, &ast.IfStmt{}, &ast.WhileStmt{}, &ast.RepeatStmt{},
		&ast.LoopStmt{}, &ast.LeaveStmt{}, &ast.IterateStmt{}, &ast.ReturnStmt{},
		&ast.DeclareVarStmt{}, &ast.DeclareConditionStmt{}, &ast.DeclareHandlerStmt{}, &ast.DeclareCursorStmt{},
		&ast.OpenCursorStmt{}, &ast.FetchCursorStmt{}, &ast.CloseCursorStmt{},
		&ast.SignalStmt{}, &ast.ResignalStmt{}, &ast.GetDiagnosticsStmt{},
		&ast.HandlerOpenStmt{}, &ast.HandlerReadStmt{}, &ast.HandlerCloseStmt{},
		&ast.LockInstanceStmt{}, &ast.UnlockInstanceStmt{}, &ast.ResetPersistStmt{},
		&ast.ChangeReplicationSourceStmt{}, &ast.ChangeReplicationFilterStmt{},
		&ast.StartReplicaStmt{}, &ast.StopReplicaStmt{}, &ast.ResetReplicaStmt{},
		&ast.PurgeBinaryLogsStmt{}, &ast.ResetMasterStmt{},
		&ast.StartGroupReplicationStmt{}, &ast.StopGroupReplicationStmt{},
	} {
		got, _ := getQueryType(node, false)
		require.Equal(t, analysis.DML, got, "%T", node)
	}
}

// TestQueryTypeOfEveryAcceptedStatement resolves every statement that TiDB and
// the parser both accept in tidb/parser's compat.tsv through Engine.QuerySpans,
// the path Bytebase reads a statement's type from. Bytebase refuses
// QueryTypeUnknown, and a statement the read-only check allows must not be
// typed as a write. A statement whose span fails is refused before its type is
// read, so it is not counted.
func TestQueryTypeOfEveryAcceptedStatement(t *testing.T) {
	file, err := compat.ReadFile(filepath.Join("..", "parser", "testdata", "compat.tsv"))
	require.NoError(t, err)
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: emptyDatabaseCatalog("db")}
	resolved := 0
	for _, row := range file.Rows {
		if row.Expected != compat.Accept {
			continue
		}
		for _, statement := range splitScript(row.Statement) {
			if statement.Empty {
				continue
			}
			list, err := parser.Parse(statement.Text)
			if err != nil || len(list.Items) != 1 {
				continue
			}
			spans, err := Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: statement.Text}})
			if err != nil {
				continue
			}
			resolved++
			queryType := spans[0].Type
			if queryType == analysis.QueryTypeUnknown {
				t.Errorf("%T %q: QueryTypeUnknown", list.Items[0], statement.Text)
			}
			readOnly, _ := ValidateQuery(list.Items)
			if readOnly && queryType != analysis.Select && queryType != analysis.SelectInfoSchema && queryType != analysis.Explain {
				t.Errorf("%T %q: read-only, typed %s", list.Items[0], statement.Text, queryType)
			}
		}
	}
	require.Greater(t, resolved, 30000)
}

// TestGetQueryTypeNamesEveryStatementNode fails when tidb/ast has a statement
// node that getQueryType does not name, which would leave the statement
// QueryTypeUnknown.
func TestGetQueryTypeNamesEveryStatementNode(t *testing.T) {
	notClassified := map[string]string{
		"RawStmt": "Parse returns statement nodes unwrapped",
	}
	named := typeSwitchCases(t, "query_type.go", "getQueryType")
	for _, name := range statementNodes(t, filepath.Join("..", "ast", "parsenodes.go")) {
		if _, ok := notClassified[name]; ok {
			continue
		}
		if !named[name] {
			t.Errorf("getQueryType does not name ast.%s", name)
		}
	}
}

// statementNodes lists the types in an AST file with a stmtNode method.
func statementNodes(t *testing.T, path string) []string {
	t.Helper()
	file, err := goparser.ParseFile(token.NewFileSet(), path, nil, 0)
	require.NoError(t, err)
	var names []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*goast.FuncDecl)
		if !ok || fn.Name.Name != "stmtNode" || fn.Recv == nil || len(fn.Recv.List) != 1 {
			continue
		}
		if star, ok := fn.Recv.List[0].Type.(*goast.StarExpr); ok {
			if ident, ok := star.X.(*goast.Ident); ok {
				names = append(names, ident.Name)
			}
		}
	}
	require.NotEmpty(t, names)
	return names
}

// typeSwitchCases returns the ast types named by the case clauses in function
// fn of the package file path.
func typeSwitchCases(t *testing.T, path, fn string) map[string]bool {
	t.Helper()
	file, err := goparser.ParseFile(token.NewFileSet(), path, nil, 0)
	require.NoError(t, err)
	named := map[string]bool{}
	for _, decl := range file.Decls {
		f, ok := decl.(*goast.FuncDecl)
		if !ok || f.Name.Name != fn {
			continue
		}
		goast.Inspect(f.Body, func(n goast.Node) bool {
			clause, ok := n.(*goast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				if star, ok := expr.(*goast.StarExpr); ok {
					if sel, ok := star.X.(*goast.SelectorExpr); ok {
						named[sel.Sel.Name] = true
					}
				}
			}
			return true
		})
	}
	require.NotEmpty(t, named, "no case clauses in %s", fn)
	return named
}

// emptyDatabaseCatalog is a catalog holding one database with no tables.
func emptyDatabaseCatalog(name string) analysis.Catalog {
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{name}, nil },
		GetDatabase: func(_ context.Context, database string) (*analysis.Database, error) {
			if database != name {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: &metadata.DatabaseSchemaMetadata{
				Name:    name,
				Schemas: []*metadata.SchemaMetadata{{}},
			}}, nil
		},
	}
}
