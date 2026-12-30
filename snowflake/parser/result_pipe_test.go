package parser

import (
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// TestResultPipe holds ->> to chaining any statements, as an account reads them.
func TestResultPipe(t *testing.T) {
	for _, sql := range []string{
		`SHOW TERSE TABLES ->> SELECT * FROM $1 ORDER BY "created_on" DESC`,
		`SHOW TABLES IN ACCOUNT ->> SELECT "database_name" || '.' || "name" AS n FROM $1 ORDER BY n`,
		`SHOW GRANTS ON TABLE t ->> SELECT * FROM $1`,
		`SELECT 1 ->> INSERT INTO t SELECT * FROM $1`,
		`EXPLAIN SELECT 1 ->> INSERT INTO t VALUES (1)`,
		`DESC TABLE t ->> SHOW TABLES`,
		`LIST @~ ->> DROP TABLE t`,
		`SELECT 1 ->> BEGIN SELECT 1; END`,
		`SELECT 1 ->> SET x = 1`,
	} {
		pipe, ok := mustParseOne(t, sql).(*ast.ResultScanStmt)
		if !ok {
			t.Errorf("%s: no *ast.ResultScanStmt", sql)
			continue
		}
		if got, want := pipe.Loc, (ast.Loc{Start: 0, End: len(sql)}); got != want {
			t.Errorf("%s: Loc %v, want %v", sql, got, want)
		}
	}
	task := requireStmt[*ast.CreateTaskStmt](t, "CREATE TASK k AS SELECT 1 ->> INSERT INTO t SELECT * FROM $1")
	if _, ok := task.Body.(*ast.ResultScanStmt); !ok {
		t.Errorf("task body = %T", task.Body)
	}
	requireParseErrors(t, "->> SELECT 1", "SELECT * FROM (SELECT 1 ->> SELECT 2)")
}

// TestResultPipe_GeneralStmt verifies a chain is a
// *ast.ResultScanStmt with Source and Query set, and a valid span Loc.
func TestResultPipe_GeneralStmt(t *testing.T) {
	node, errs := parseSingle(`SELECT 1 AS x ->> SELECT * FROM $1`, 0)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	rs, ok := node.(*ast.ResultScanStmt)
	if !ok {
		t.Fatalf("got %T, want *ast.ResultScanStmt", node)
	}
	if _, ok := rs.Source.(*ast.SelectStmt); !ok {
		t.Errorf("Source = %T, want *ast.SelectStmt", rs.Source)
	}
	sel, ok := rs.Query.(*ast.SelectStmt)
	if !ok {
		t.Fatalf("Query = %T, want *ast.SelectStmt", rs.Query)
	}
	ref, ok := sel.From[0].(*ast.TableRef)
	if !ok || ref.DollarN == nil {
		t.Errorf("Query.From[0] = %T, want *ast.TableRef with DollarN", sel.From[0])
	}
	if !rs.Loc.IsValid() {
		t.Errorf("ResultScanStmt.Loc invalid: %+v", rs.Loc)
	}
}

// TestResultPipe_Chained verifies a ->> b ->> c nests left-associatively into
// two ResultScanStmt levels (outer.Source is the inner ResultScanStmt).
func TestResultPipe_Chained(t *testing.T) {
	node, errs := parseSingle(`SELECT 1 ->> SELECT * FROM $1 ->> SELECT * FROM $1`, 0)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	outer, ok := node.(*ast.ResultScanStmt)
	if !ok {
		t.Fatalf("got %T, want *ast.ResultScanStmt", node)
	}
	if _, ok := outer.Source.(*ast.ResultScanStmt); !ok {
		t.Errorf("outer.Source = %T, want nested *ast.ResultScanStmt", outer.Source)
	}
}

// Negative: `->>` with no following statement is an error.
func TestResultPipe_NoFollowingQuery(t *testing.T) {
	result := ParseBestEffort(`SELECT 1 ->>`)
	if len(result.Errors) == 0 {
		t.Error("expected an error for trailing `->>` with no query, got none")
	}
}

// Regression: the single-arrow operator `->` (tokArrow, e.g. lambda) is not
// confused with `->>` (tokFlow) by max-munch. A lambda x -> x + 1 still parses
// as an expression, not a result pipe.
func TestResultPipe_SingleArrowUnaffected(t *testing.T) {
	// TRANSFORM-style higher-order function with a lambda using ->.
	sel, errs := testParseSelectStmt(`SELECT FILTER(a, x -> x > 0) FROM t`)
	if len(errs) > 0 {
		t.Fatalf("single-arrow lambda should parse, got: %v", errs)
	}
	if _, ok := sel.Targets[0].Expr.(*ast.FuncCallExpr); !ok {
		t.Errorf("target[0] = %T, want *ast.FuncCallExpr", sel.Targets[0].Expr)
	}
}
