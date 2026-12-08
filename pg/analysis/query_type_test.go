package analysis

import (
	"context"
	goast "go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	omnipg "github.com/bytebase/omni/pg"
	"github.com/bytebase/omni/pg/ast"
)

// TestQueryTypeCoversCompatCorpus resolves every statement of
// pg/parser/testdata/compat.tsv that PostgreSQL and omni both accept through
// QuerySpans, the path Bytebase reads a statement's permission from, and
// fails on any that comes back QueryTypeUnknown. A statement whose span fails
// for another reason is classified on its AST instead.
func TestQueryTypeCoversCompatCorpus(t *testing.T) {
	f, err := compat.ReadFile(filepath.Join("..", "parser", "testdata", "compat.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range f.Rows {
		if row.Omni != compat.Accept || row.Expected != compat.Accept {
			continue
		}
		stmts, err := omnipg.Parse(row.Statement)
		if err != nil {
			t.Fatalf("%s: %q: compat.tsv says omni accepts it, but Parse fails: %v", row.Rule, row.Statement, err)
		}
		for _, stmt := range stmts {
			if stmt.Empty() {
				continue
			}
			got, _ := classifyQueryType(stmt.AST, false)
			spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: spanEngineCatalog()}, []analysis.QuerySpanStatement{{Text: stmt.Text}})
			if err == nil {
				got = spans[0].Type
			}
			if got == QueryTypeUnknown {
				t.Errorf("%s: %q (%T) is QueryTypeUnknown", row.Rule, stmt.Text, stmt.AST)
			}
		}
	}
}

// notTopLevelStmts are the statement nodes of pg/ast that the parser never
// returns as a statement of its own.
var notTopLevelStmts = []string{
	"RawStmt",             // the wrapper pg.Parse unwraps
	"ReplicaIdentityStmt", // a subcommand of ALTER TABLE
	"ReturnStmt",          // the body of a SQL-standard function
	"SetOperationStmt",    // a node of the planner's tree; the parser builds SelectStmt
}

// TestClassifyQueryTypeHandlesEveryStatementNode fails when pg/ast declares a
// statement node that classifyQueryType has no case for, which it would
// leave QueryTypeUnknown.
func TestClassifyQueryTypeHandlesEveryStatementNode(t *testing.T) {
	fset := token.NewFileSet()
	nodes, err := parser.ParseFile(fset, filepath.Join("..", "ast", "parsenodes.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	declared := map[string]bool{}
	for _, decl := range nodes.Decls {
		gen, ok := decl.(*goast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			if name := spec.(*goast.TypeSpec).Name.Name; strings.HasSuffix(name, "Stmt") {
				declared[name] = true
			}
		}
	}
	handled := switchCaseTypes(t, "query_type.go", "classifyQueryType")
	for _, name := range notTopLevelStmts {
		if !declared[name] {
			t.Errorf("notTopLevelStmts names %s, which pg/ast no longer declares", name)
		}
		delete(declared, name)
	}
	for name := range declared {
		if !handled[name] {
			t.Errorf("classifyQueryType has no case for *ast.%s", name)
		}
	}
}

// switchCaseTypes returns the ast types named in the case clauses of the
// function fn in file.
func switchCaseTypes(t *testing.T, file, fn string) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]bool{}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*goast.FuncDecl); ok && fd.Name.Name == fn {
			goast.Inspect(fd.Body, func(n goast.Node) bool {
				if clause, ok := n.(*goast.CaseClause); ok {
					for _, expr := range clause.List {
						if star, ok := expr.(*goast.StarExpr); ok {
							if sel, ok := star.X.(*goast.SelectorExpr); ok {
								types[sel.Sel.Name] = true
							}
						}
					}
				}
				return true
			})
		}
	}
	if len(types) == 0 {
		t.Fatalf("found no case clauses in %s's %s", file, fn)
	}
	return types
}

func TestClassifyQueryType(t *testing.T) {
	testCases := []struct {
		statement string
		want      QueryType
	}{
		{"BEGIN", DML},
		{"START TRANSACTION READ ONLY", DML},
		{"COMMIT", DML},
		{"ROLLBACK", DML},
		{"SAVEPOINT s", DML},
		{"RELEASE SAVEPOINT s", DML},
		{"ROLLBACK TO SAVEPOINT s", DML},
		{"PREPARE TRANSACTION 'x'", DML},
		{"COMMIT PREPARED 'x'", DML},
		{"PREPARE p AS SELECT 1", DML},
		{"PREPARE p AS DELETE FROM t", DML},
		{"EXECUTE p", DML},
		{"DEALLOCATE p", DML},
		{"DEALLOCATE ALL", DML},
		{"DECLARE c CURSOR FOR SELECT * FROM t", DML},
		{"CLOSE c", DML},
		{"CLOSE ALL", DML},
		{"LISTEN ch", DML},
		{"UNLISTEN *", DML},
		{"NOTIFY ch, 'x'", DML},
		{"LOAD 'auto_explain'", DML},
		{"CREATE AGGREGATE a (int) (SFUNC = f, STYPE = int)", DDL},
		{"CREATE OPERATOR === (LEFTARG = int, RIGHTARG = int, FUNCTION = f)", DDL},
		{"CREATE TYPE ty (INPUT = i, OUTPUT = o)", DDL},
		{"CREATE COLLATION c (LOCALE = 'C')", DDL},
		{"CREATE TEXT SEARCH DICTIONARY d (TEMPLATE = simple)", DDL},
		{"CREATE TYPE r AS RANGE (SUBTYPE = int)", DDL},
		{"IMPORT FOREIGN SCHEMA s FROM SERVER srv INTO public", DDL},
		{"DROP TABLESPACE ts", DDL},
		{"ALTER TABLE ALL IN TABLESPACE ts SET TABLESPACE ts2", DDL},
		{"ALTER DATABASE d REFRESH COLLATION VERSION", DDL},
		{"ANALYZE ONLY t", DDL},
		{"ANALYZE t *", DDL},
		{"VACUUM (ANALYZE) ONLY (t) (a)", DDL},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO r", DDL},

		// EXPLAIN ANALYZE runs what it explains.
		{"EXPLAIN ANALYZE EXECUTE p", DML},
		{"EXPLAIN EXECUTE p", Explain},
		{"EXPLAIN ANALYZE DECLARE c CURSOR FOR SELECT 1", Select},
	}
	for _, tc := range testCases {
		t.Run(tc.statement, func(t *testing.T) {
			stmts, err := omnipg.Parse(tc.statement)
			if err != nil {
				t.Fatal(err)
			}
			if len(stmts) != 1 {
				t.Fatalf("got %d statements", len(stmts))
			}
			if got, _ := classifyQueryType(stmts[0].AST, false); got != tc.want {
				t.Errorf("classifyQueryType = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestClassifyQueryTypeAgreesWithValidateQuery holds the read-only check and
// the permission check to the same answer: a statement ValidateQuery lets run
// read-only must be typed as a read.
func TestClassifyQueryTypeAgreesWithValidateQuery(t *testing.T) {
	f, err := compat.ReadFile(filepath.Join("..", "parser", "testdata", "compat.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	reads := []QueryType{Select, SelectInfoSchema, Explain}
	for _, row := range f.Rows {
		if row.Omni != compat.Accept {
			continue
		}
		stmts, err := omnipg.Parse(row.Statement)
		if err != nil {
			t.Fatal(err)
		}
		for _, stmt := range stmts {
			if stmt.Empty() {
				continue
			}
			readOnly, _ := ValidateQuery([]ast.Node{stmt.AST})
			got, _ := classifyQueryType(stmt.AST, false)
			if readOnly && !slices.Contains(reads, got) {
				t.Errorf("%q: ValidateQuery allows it read-only, but classifyQueryType = %v", stmt.Text, got)
			}
		}
	}
}
