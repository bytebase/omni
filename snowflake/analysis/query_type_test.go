package analysis_test

import (
	"context"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"strings"
	"testing"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/snowflake/analysis"
	"github.com/bytebase/omni/snowflake/parser"
)

// TestGetQueryType_CallExecuteAreDML locks the classification of
// CALL / EXECUTE IMMEDIATE / EXECUTE TASK [ GRAPH ] / EXECUTE ALERT /
// EXECUTE [ INFERENCE ] JOB SERVICE as DML (procedures, tasks, alerts and jobs
// can mutate data; the DDL fallback would map them to the wrong ACL bucket).
func TestGetQueryType_CallExecuteAreDML(t *testing.T) {
	for _, sql := range []string{
		"CALL P(1);",
		"EXECUTE IMMEDIATE 'SELECT 1';",
		"EXECUTE TASK T1;",
		"EXECUTE IMMEDIATE FROM @S/SETUP.SQL USING (ENV => 'dev');",
		"EXECUTE DBT PROJECT P ARGS = 'run';",
		"EXECUTE DCM PROJECT P DEPLOY FROM '@S/DEFS';",
		"EXECUTE CODE BUNDLE D.S.B ENTRYPOINT = 'main.py';",
		"EXECUTE TASK GRAPH G1;",
		"EXECUTE ALERT A1;",
		"EXECUTE JOB SERVICE IN COMPUTE POOL P FROM SPECIFICATION 'spec' NAME = J;",
		"EXECUTE INFERENCE JOB SERVICE IN COMPUTE POOL P WITH SPECIFICATION 'spec' FROM (SELECT 1) MODEL = M;",
	} {
		file, err := parser.Parse(sql)
		if err != nil {
			t.Fatalf("parse %q: %v", sql, err)
		}
		if got := analysis.QueryTypeOf(file.Stmts[0]); got != omnianalysis.DML {
			t.Fatalf("QueryTypeOf(%q) = %v, want analysis.DML", sql, got)
		}
	}
}

func TestQueryTypeOf(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want omnianalysis.QueryType
	}{
		{"TABLE T;", omnianalysis.Select},
		{"SELECT 1;", omnianalysis.Select},
		{"(SELECT 1) ORDER BY 1;", omnianalysis.Select},
		{"SELECT * FROM T1 FOR UPDATE;", omnianalysis.Select},
		{"WITH P AS PROCEDURE () RETURNS INT LANGUAGE SQL AS 'BEGIN RETURN 1; END' CALL P();", omnianalysis.DML},
		{"SELECT * FROM (WITH P AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS 'X' CALL P());", omnianalysis.DML},
		{"SELECT 1 UNION SELECT 2 FROM T WHERE EXISTS (WITH P AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS 'X' CALL P());", omnianalysis.DML},
		{"(SELECT * FROM (WITH P AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS 'X' CALL P())) LIMIT 1;", omnianalysis.DML},
		{"SET X = (SELECT 1 FROM (WITH P AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS 'X' CALL P()));", omnianalysis.DML},
		{"USE ROLE R1;", omnianalysis.Select},
		{"SET X = 1;", omnianalysis.Select},
		{"UNSET X;", omnianalysis.Select},
		{"SHOW TABLES;", omnianalysis.SelectInfoSchema},
		{"DESCRIBE TABLE T1;", omnianalysis.SelectInfoSchema},
		{"LIST @S;", omnianalysis.SelectInfoSchema},
		{"LS @S;", omnianalysis.SelectInfoSchema},
		{"EXPLAIN SELECT 1;", omnianalysis.Explain},
		{"SELECT 1 ->> SELECT * FROM $1;", omnianalysis.Select},
		{"DELETE FROM T1 ->> SELECT * FROM $1;", omnianalysis.DML},
		{"DROP TABLE T1 ->> SELECT * FROM $1;", omnianalysis.DDL},
		{"TRUNCATE TABLE T1;", omnianalysis.DML},
		{"COPY INTO @S FROM T1;", omnianalysis.DML},
		{"COPY FILES INTO @S FROM @T;", omnianalysis.DML},
		{"PUT file:///tmp/a @S;", omnianalysis.DML},
		{"GET @S file:///tmp/a;", omnianalysis.DML},
		{"REMOVE @S;", omnianalysis.DML},
		{"RM @S;", omnianalysis.DML},
		{"BEGIN;", omnianalysis.DML},
		{"START TRANSACTION;", omnianalysis.DML},
		{"COMMIT;", omnianalysis.DML},
		{"ROLLBACK;", omnianalysis.DML},
		{"BEGIN SELECT 1; END;", omnianalysis.DML},
		{"DECLARE X INT; BEGIN RETURN X; END;", omnianalysis.DML},
		{"BEGIN LET X := 1; OPEN C; FETCH C INTO X; END;", omnianalysis.DML},
		{"EXECUTE NOTEBOOK N();", omnianalysis.DML},
		{"GRANT SELECT ON TABLE T1 TO ROLE R1;", omnianalysis.DDL},
		{"REVOKE SELECT ON TABLE T1 FROM ROLE R1;", omnianalysis.DDL},
		{"ALTER SESSION SET QUERY_TAG = 'x';", omnianalysis.DDL},
		{"UNDROP TABLE T1;", omnianalysis.DDL},
		{"COMMENT ON TABLE T1 IS 'x';", omnianalysis.DDL},
		{"CREATE TABLE T1 (A INT);", omnianalysis.DDL},
		{"ALTER TABLE T1 ADD COLUMN B INT;", omnianalysis.DDL},
		{"DROP TABLE T1;", omnianalysis.DDL},
		{"CREATE COMPUTE POOL P MIN_NODES = 1 MAX_NODES = 1 INSTANCE_FAMILY = CPU_X64_XS;", omnianalysis.DDL},
		{"ALTER COMPUTE POOL P SUSPEND;", omnianalysis.DDL},
		{"DROP COMPUTE POOL P;", omnianalysis.DDL},
		{"CREATE DBT PROJECT P FROM '@S/P';", omnianalysis.DDL},
		{"ALTER DCM PROJECT P UNSET COMMENT;", omnianalysis.DDL},
		{"DROP DBT PROJECT P;", omnianalysis.DDL},
		{"CREATE SERVICE S IN COMPUTE POOL P FROM SPECIFICATION 'spec';", omnianalysis.DDL},
		{"ALTER SERVICE S SUSPEND;", omnianalysis.DDL},
	} {
		file, err := parser.Parse(tc.sql)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.sql, err)
		}
		if got := analysis.QueryTypeOf(file.Stmts[0]); got != tc.want {
			t.Errorf("QueryTypeOf(%q) = %v, want %v", tc.sql, got, tc.want)
		}
	}
	if got := analysis.QueryTypeOf(nil); got != omnianalysis.QueryTypeUnknown {
		t.Errorf("QueryTypeOf(nil) = %v", got)
	}
}

// TestQueryTypeOfCoversTheCompatCorpus resolves every statement the engine
// and the parser both accept through Engine.QuerySpans, as Bytebase reads its
// type. Every database is missing from the catalog, so a query takes the
// not-found span. A query the span cannot resolve fails with an error rather
// than a type, and is held to QueryTypeOf instead.
func TestQueryTypeOfCoversTheCompatCorpus(t *testing.T) {
	file, err := compat.ReadFile("../parser/testdata/compat.tsv")
	if err != nil {
		t.Fatal(err)
	}
	catalog := omnianalysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"DB"}, nil },
		GetDatabase: func(_ context.Context, name string) (*omnianalysis.Database, error) {
			return nil, &omnianalysis.ResourceNotFoundError{Database: &name}
		},
	}
	accepted := 0
	for _, row := range file.Rows {
		if row.Expected != compat.Accept {
			continue
		}
		parsed, err := parser.Parse(row.Statement)
		if err != nil || len(parsed.Stmts) != 1 {
			continue
		}
		accepted++
		// A schema is selected, so a USE SCHEMA is typed: see useTarget.
		spans, err := analysis.Engine.QuerySpans(context.Background(), omnianalysis.QuerySpanRequest{DefaultDatabase: "DB", DefaultSchema: "PUBLIC", Catalog: catalog}, []omnianalysis.QuerySpanStatement{{Text: row.Statement}})
		got := omnianalysis.QueryTypeUnknown
		if err == nil {
			got = spans[0].Type
		} else {
			got = analysis.QueryTypeOf(parsed.Stmts[0])
		}
		if got == omnianalysis.QueryTypeUnknown {
			t.Errorf("%T is untyped: %s", parsed.Stmts[0], row.Statement)
		}
	}
	if accepted == 0 {
		t.Fatal("no accepted statement in the corpus")
	}
}

// TestQueryTypeOfNamesEveryStatementNode fails when parsenodes.go declares a
// statement node (a type named *Stmt) that QueryTypeOf has no case for, so a
// new statement cannot fall through to QueryTypeUnknown unnoticed.
func TestQueryTypeOfNamesEveryStatementNode(t *testing.T) {
	fset := token.NewFileSet()
	nodes, err := goparser.ParseFile(fset, "../ast/parsenodes.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	classifier, err := goparser.ParseFile(fset, "query_type.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	cased := map[string]bool{}
	goast.Inspect(classifier, func(n goast.Node) bool {
		if fn, ok := n.(*goast.FuncDecl); ok && fn.Name.Name != "QueryTypeOf" {
			return false
		}
		clause, ok := n.(*goast.CaseClause)
		if !ok {
			return true
		}
		for _, expr := range clause.List {
			if star, ok := expr.(*goast.StarExpr); ok {
				if sel, ok := star.X.(*goast.SelectorExpr); ok {
					cased[sel.Sel.Name] = true
				}
			}
		}
		return true
	})
	statements := 0
	for _, decl := range nodes.Decls {
		gen, ok := decl.(*goast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			name := spec.(*goast.TypeSpec).Name.Name
			if !strings.HasSuffix(name, "Stmt") {
				continue
			}
			statements++
			if !cased[name] {
				t.Errorf("QueryTypeOf has no case for ast.%s", name)
			}
		}
	}
	if statements == 0 {
		t.Fatal("found no statement node in parsenodes.go")
	}
}

// TestQueryTypeOfPipe holds a result pipe to the type of its statement that needs
// the most, since all of them run.
func TestQueryTypeOfPipe(t *testing.T) {
	for sql, want := range map[string]omnianalysis.QueryType{
		"SHOW TABLES":                                        omnianalysis.SelectInfoSchema,
		"SHOW TABLES ->> SHOW VIEWS":                         omnianalysis.SelectInfoSchema,
		"SHOW TABLES ->> SELECT * FROM t":                    omnianalysis.Select,
		"SELECT * FROM t ->> SHOW TABLES":                    omnianalysis.Select,
		"SELECT * FROM t ->> EXPLAIN SELECT 1":               omnianalysis.Select,
		"EXPLAIN SELECT 1 ->> INSERT INTO t VALUES (1)":      omnianalysis.DML,
		"SELECT 1 ->> INSERT INTO t VALUES (1) ->> SELECT 1": omnianalysis.DML,
		"SHOW TABLES ->> SELECT 1 ->> DROP TABLE t":          omnianalysis.DDL,
		"DELETE FROM t ->> SELECT * FROM $1":                 omnianalysis.DML,
		"BEGIN USE DATABASE d; END ->> SELECT 1":             omnianalysis.QueryTypeUnknown,
		"SELECT 1 ->> BEGIN USE DATABASE d; END":             omnianalysis.QueryTypeUnknown,
	} {
		file, err := parser.Parse(sql)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		if got := analysis.QueryTypeOf(file.Stmts[0]); got != want {
			t.Errorf("%s: got %v, want %v", sql, got, want)
		}
	}
}
