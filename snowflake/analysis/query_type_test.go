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
		if got := analysis.QueryTypeOf(file.Stmts[0]); got != analysis.DML {
			t.Fatalf("QueryTypeOf(%q) = %v, want analysis.DML", sql, got)
		}
	}
}

func TestQueryTypeOf(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want analysis.QueryType
	}{
		{"SELECT 1;", analysis.Select},
		{"USE ROLE R1;", analysis.Select},
		{"SET X = 1;", analysis.Select},
		{"UNSET X;", analysis.Select},
		{"SHOW TABLES;", analysis.SelectInfoSchema},
		{"DESCRIBE TABLE T1;", analysis.SelectInfoSchema},
		{"LIST @S;", analysis.SelectInfoSchema},
		{"LS @S;", analysis.SelectInfoSchema},
		{"EXPLAIN SELECT 1;", analysis.Explain},
		{"SELECT 1 ->> SELECT * FROM $1;", analysis.Select},
		{"DELETE FROM T1 ->> SELECT * FROM $1;", analysis.DML},
		{"DROP TABLE T1 ->> SELECT * FROM $1;", analysis.DDL},
		{"TRUNCATE TABLE T1;", analysis.DML},
		{"TRUNCATE MATERIALIZED VIEW MV1;", analysis.DML},
		{"COPY INTO @S FROM T1;", analysis.DML},
		{"COPY FILES INTO @S FROM @T;", analysis.DML},
		{"PUT file:///tmp/a @S;", analysis.DML},
		{"GET @S file:///tmp/a;", analysis.DML},
		{"REMOVE @S;", analysis.DML},
		{"RM @S;", analysis.DML},
		{"BEGIN;", analysis.DML},
		{"START TRANSACTION;", analysis.DML},
		{"COMMIT;", analysis.DML},
		{"ROLLBACK;", analysis.DML},
		{"BEGIN SELECT 1; END;", analysis.DML},
		{"DECLARE X INT; BEGIN RETURN X; END;", analysis.DML},
		{"LET X := 1;", analysis.DML},
		{"OPEN C;", analysis.DML},
		{"FETCH C INTO X;", analysis.DML},
		{"EXECUTE NOTEBOOK N();", analysis.DML},
		{"GRANT SELECT ON TABLE T1 TO ROLE R1;", analysis.DDL},
		{"REVOKE SELECT ON TABLE T1 FROM ROLE R1;", analysis.DDL},
		{"ALTER SESSION SET QUERY_TAG = 'x';", analysis.DDL},
		{"UNDROP TABLE T1;", analysis.DDL},
		{"COMMENT ON TABLE T1 IS 'x';", analysis.DDL},
		{"CREATE TABLE T1 (A INT);", analysis.DDL},
		{"ALTER TABLE T1 ADD COLUMN B INT;", analysis.DDL},
		{"DROP TABLE T1;", analysis.DDL},
		{"CREATE COMPUTE POOL P MIN_NODES = 1 MAX_NODES = 1 INSTANCE_FAMILY = CPU_X64_XS;", analysis.DDL},
		{"ALTER COMPUTE POOL P SUSPEND;", analysis.DDL},
		{"DROP COMPUTE POOL P;", analysis.DDL},
		{"CREATE DBT PROJECT P FROM '@S/P';", analysis.DDL},
		{"ALTER DCM PROJECT P UNSET COMMENT;", analysis.DDL},
		{"DROP DBT PROJECT P;", analysis.DDL},
		{"CREATE SERVICE S IN COMPUTE POOL P FROM SPECIFICATION 'spec';", analysis.DDL},
		{"ALTER SERVICE S SUSPEND;", analysis.DDL},
	} {
		file, err := parser.Parse(tc.sql)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.sql, err)
		}
		if got := analysis.QueryTypeOf(file.Stmts[0]); got != tc.want {
			t.Errorf("QueryTypeOf(%q) = %v, want %v", tc.sql, got, tc.want)
		}
	}
	if got := analysis.QueryTypeOf(nil); got != analysis.QueryTypeUnknown {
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

// TestGetQueryType_ShowPipeClassifiesByQuery locks that SHOW ... ->> <query>
// classifies as the piped query's type (so the trailing SELECT is
// permission-checked and masked as a query, not as info-schema metadata).
func TestGetQueryType_ShowPipeClassifiesByQuery(t *testing.T) {
	file, err := parser.Parse("SHOW TABLES ->> SELECT * FROM SENSITIVE_T;")
	if err != nil {
		t.Fatal(err)
	}
	if got := analysis.QueryTypeOf(file.Stmts[0]); got != analysis.Select {
		t.Fatalf("got %v, want analysis.Select", got)
	}
	file, err = parser.Parse("SHOW TABLES;")
	if err != nil {
		t.Fatal(err)
	}
	if got := analysis.QueryTypeOf(file.Stmts[0]); got != analysis.SelectInfoSchema {
		t.Fatalf("got %v, want analysis.SelectInfoSchema", got)
	}
}
