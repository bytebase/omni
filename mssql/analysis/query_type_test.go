package analysis

import (
	"context"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
)

func TestQueryTypeStatements(t *testing.T) {
	tests := []struct {
		statement string
		want      analysis.QueryType
	}{
		{"GO", analysis.Select},
		{"GOTO a", analysis.Select},
		{"a:", analysis.Select},
		{"RETURN", analysis.Select},
		{"LINENO 1", analysis.Select},
		{"PRINT 'a'", analysis.Select},
		{"THROW 50000, 'a', 1", analysis.Select},
		{"RAISERROR('a', 16, 1)", analysis.Select},
		{"RAISERROR('a', 16, 1) WITH NOWAIT", analysis.Select},
		{"RAISERROR('a', 16, 1) WITH LOG", analysis.DML},
		{"WAITFOR DELAY '00:00:01'", analysis.Select},
		{"WAITFOR TIME '10:00'", analysis.Select},
		{"WAITFOR (RECEIVE * FROM q)", analysis.DML},

		{"IF 1 = 1 SELECT a FROM t", analysis.DML},
		{"IF 1 = 1 INSERT INTO t (a) VALUES (1) ELSE DELETE FROM t", analysis.DML},
		{"IF 1 = 1 SELECT 1 ELSE CREATE TABLE t2 (a INT)", analysis.DDL},
		{"WHILE 1 = 1 SELECT 1", analysis.DML},
		{"WHILE 1 = 1 BEGIN IF 1 = 1 DROP TABLE t END", analysis.DDL},
		{"BEGIN SELECT 1 END", analysis.DML},
		{"BEGIN SELECT a INTO t2 FROM t END", analysis.DDL},
		{"BEGIN TRY SELECT 1 END TRY BEGIN CATCH END CATCH", analysis.DML},
		{"BEGIN TRY SELECT 1 END TRY BEGIN CATCH EXEC sp_rename 't', 't2' END CATCH", analysis.DML},
		{"BEGIN TRY ALTER TABLE t ADD d INT END TRY BEGIN CATCH END CATCH", analysis.DDL},

		{"BEGIN TRAN", analysis.DML},
		{"BEGIN DISTRIBUTED TRAN", analysis.DML},
		{"COMMIT", analysis.DML},
		{"ROLLBACK", analysis.DML},
		{"SAVE TRAN s", analysis.DML},
		{"DECLARE c CURSOR FOR SELECT a FROM t", analysis.DML},
		{"OPEN c", analysis.DML},
		{"FETCH NEXT FROM c", analysis.DML},
		{"CLOSE c", analysis.DML},
		{"DEALLOCATE c", analysis.DML},
		{"USE db", analysis.Select},
		{"IF 1 = 1 USE db", analysis.QueryTypeUnknown},
		{"BACKUP DATABASE db TO DISK = 'a.bak'", analysis.DML},
		{"RESTORE HEADERONLY FROM DISK = 'a.bak'", analysis.DML},
		{"RESTORE DATABASE db FROM DISK = 'a.bak'", analysis.DDL},
		{"RESTORE LOG db FROM DISK = 'a.trn'", analysis.DDL},
		{"CHECKPOINT", analysis.DML},
		{"SHUTDOWN", analysis.DML},
		{"KILL 1", analysis.DML},
		{"KILL STATS JOB 1", analysis.DML},
		{"KILL QUERY NOTIFICATION SUBSCRIPTION ALL", analysis.DML},
		{"RECONFIGURE", analysis.DDL},

		{"DBCC OPENTRAN", analysis.SelectInfoSchema},
		{"DBCC USEROPTIONS", analysis.SelectInfoSchema},
		{"DBCC INPUTBUFFER(1)", analysis.SelectInfoSchema},
		{"DBCC TRACESTATUS", analysis.SelectInfoSchema},
		{"DBCC SQLPERF(LOGSPACE)", analysis.SelectInfoSchema},
		{"DBCC SQLPERF('sys.dm_os_wait_stats', CLEAR)", analysis.DML},
		{"DBCC SHOW_STATISTICS('t', a)", analysis.DML},
		{"DBCC CHECKDB", analysis.DML},
		{"DBCC FREEPROCCACHE", analysis.DML},

		{"CREATE QUEUE q", analysis.DDL},
		{"ALTER QUEUE q WITH STATUS = OFF", analysis.DDL},
		{"DROP SERVICE s", analysis.DDL},
		{"SEND ON CONVERSATION @h MESSAGE TYPE m", analysis.DML},
		{"END CONVERSATION @h", analysis.DML},
		{"GET CONVERSATION GROUP @g FROM q", analysis.DML},
	}
	for _, tc := range tests {
		if got := resolve(t, tc.statement).Type; got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.statement, got, tc.want)
		}
	}
	// BREAK and CONTINUE parse only inside a loop.
	for _, node := range []ast.Node{&ast.BreakStmt{}, &ast.ContinueStmt{}} {
		if got := classifyQueryType(node, false); got != analysis.Select {
			t.Errorf("%T: got %v, want Select", node, got)
		}
	}
}

// TestQueryTypeCompatCorpus types every statement SQL Server and omni both
// accept through Engine.QuerySpans, the path Bytebase reads the type from, and
// holds the type to the read-only validator's verdict.
func TestQueryTypeCompatCorpus(t *testing.T) {
	file, err := compat.ReadFile("../parser/testdata/compat.tsv")
	if err != nil {
		t.Fatal(err)
	}
	typed := 0
	for _, row := range file.Rows {
		if row.Expected != compat.Accept {
			continue
		}
		if _, err := Engine.Parse(row.Statement); err != nil {
			continue
		}
		for _, segment := range splitScript(row.Statement) {
			if segment.Empty {
				continue
			}
			queryType := corpusQueryType(t, segment.Text)
			typed++
			if queryType == analysis.QueryTypeUnknown && !isUse(segment.Text) {
				t.Errorf("%s: %q: QueryTypeUnknown", row.Rule, segment.Text)
				continue
			}
			if valid, _, err := Engine.ValidateQuery(segment.Text); err == nil && valid && !isReadQueryType(queryType) {
				t.Errorf("%s: %q: read-only validator accepts it, but it is typed %v", row.Rule, segment.Text, queryType)
			}
		}
	}
	if typed < 4000 {
		t.Fatalf("typed %d statements; the corpus should hold over 4000", typed)
	}
}

// corpusQueryType returns the type QuerySpans gives a statement. A SELECT whose
// lineage the resolver refuses returns an error, so its type is the
// classifier's.
func corpusQueryType(t *testing.T, statement string) analysis.QueryType {
	t.Helper()
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: mssqlSpanCatalog()}, []analysis.QuerySpanStatement{{Text: statement}})
	if err == nil {
		return spans[0].Type
	}
	list, parseErr := parser.Parse(statement)
	if parseErr != nil || len(list.Items) != 1 {
		t.Fatalf("%q: resolve: %v; parse: %v, %d statements", statement, err, parseErr, len(list.Items))
	}
	return classifyQueryType(list.Items[0], false)
}

// isUse reports a USE statement, which stays Unknown: the span does not follow
// a default-database change.
func isUse(statement string) bool {
	list, err := parser.Parse(statement)
	if err != nil || len(list.Items) != 1 {
		return false
	}
	_, ok := list.Items[0].(*ast.UseStmt)
	return ok
}

func isReadQueryType(queryType analysis.QueryType) bool {
	return queryType == analysis.Select || queryType == analysis.SelectInfoSchema || queryType == analysis.Explain
}

// TestQueryTypeHandlesEveryStatementNode fails when the AST gains a statement
// node that classifyQueryType has no case for.
func TestQueryTypeHandlesEveryStatementNode(t *testing.T) {
	fset := token.NewFileSet()
	astFiles, err := filepath.Glob("../ast/*.go")
	if err != nil {
		t.Fatal(err)
	}
	var statementNodes []string
	for _, path := range astFiles {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := goparser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*goast.FuncDecl)
			if !ok || fn.Name.Name != "stmtNode" || fn.Recv == nil {
				continue
			}
			if star, ok := fn.Recv.List[0].Type.(*goast.StarExpr); ok {
				statementNodes = append(statementNodes, star.X.(*goast.Ident).Name)
			}
		}
	}
	if len(statementNodes) < 100 {
		t.Fatalf("found %d statement nodes in ../ast; the walk is broken", len(statementNodes))
	}

	source, err := os.ReadFile("query_type.go")
	if err != nil {
		t.Fatal(err)
	}
	f, err := goparser.ParseFile(fset, "query_type.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	var handled []string
	for _, decl := range f.Decls {
		fn, ok := decl.(*goast.FuncDecl)
		if !ok || fn.Name.Name != "classifyQueryType" {
			continue
		}
		goast.Inspect(fn.Body, func(node goast.Node) bool {
			clause, ok := node.(*goast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				if star, ok := expr.(*goast.StarExpr); ok {
					if sel, ok := star.X.(*goast.SelectorExpr); ok {
						handled = append(handled, sel.Sel.Name)
					}
				}
			}
			return true
		})
	}
	for _, name := range statementNodes {
		if !slices.Contains(handled, name) {
			t.Errorf("classifyQueryType has no case for *ast.%s", name)
		}
	}
}
