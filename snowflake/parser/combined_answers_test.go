package parser

import (
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// The forms in this file are the answers of a real account. The suite:combined rows
// of testdata/compat.tsv hold its verdict on each of their variants.

func TestDirectory_AsServer(t *testing.T) {
	in := "SELECT * FROM DIRECTORY(@db.s.st) d"
	call := firstSelect(t, in).From[0].(*ast.TableRef).FuncCall
	stage, ok := call.Args[0].(*ast.StageLocation)
	if call.Name.String() != "DIRECTORY" || !ok || in[stage.Loc.Start:stage.Loc.End] != "@db.s.st" {
		t.Errorf("call = %+v", call)
	}
	stream := mustParseOne(t, "CREATE STREAM m ON DIRECTORY(@st)").(*ast.CreateStreamStmt)
	if stream.Directory == nil {
		t.Errorf("stream = %+v", stream)
	}
	mustParseOne(t, "SELECT BUILD_SCOPED_FILE_URL(@st, relative_path) FROM DIRECTORY(@st)")
	requireParseErrors(t, "SELECT * FROM DIRECTORY(@st/path)")
}

func TestURL_AsServer(t *testing.T) {
	file, err := Parse("PUT file:///tmp/a--b.csv @st; PUT file://~/a @st; COPY INTO t FROM s3://b/c//d STORAGE_INTEGRATION = i; SELECT 1")
	if err != nil || len(file.Stmts) != 4 {
		t.Fatalf("got %+v, %v", file, err)
	}
	if n := len(Split("PUT file:///tmp/a--b.csv @st; SELECT 1")); n != 2 {
		t.Errorf("Split: %d segments, want 2", n)
	}
	requireParseErrors(t, "PUT file:///a~b @st")
}

func TestBackticks_AsServer(t *testing.T) {
	ref := firstSelect(t, "SELECT * FROM `a.b-c`").From[0].(*ast.TableRef)
	if ref.Name.Name.Name != "`a.b-c`" {
		t.Errorf("name = %+v", ref.Name)
	}
	requireParseErrors(t, "SELECT `a b`", "SELECT `a", "SELECT ``")
}

func TestEscapes_AsServer(t *testing.T) {
	in := "SELECT {fn UPPER(a)}, {d '2024-01-01'}, {ts '2024-01-01 00:00:00'} FROM {oj t LEFT JOIN u ON t.a = u.a}"
	sel := firstSelect(t, in)
	if paren, ok := sel.Targets[0].Expr.(*ast.ParenExpr); !ok || in[paren.Loc.Start:paren.Loc.End] != "{fn UPPER(a)}" {
		t.Errorf("target = %+v", sel.Targets[0].Expr)
	}
	if date, ok := sel.Targets[1].Expr.(*ast.TypedLiteral); !ok || date.Type.Kind != ast.TypeDate {
		t.Errorf("target = %+v", sel.Targets[1].Expr)
	}
	mustParseOne(t, "{CALL p(1)}")
	requireParseErrors(t, "SELECT {fn a}", "SELECT {d 1}", "SELECT {fn UPPER(a) FROM t")
}

func TestSetQuery_AsServer(t *testing.T) {
	set := mustParseOne(t, "SET (a, b) = ((SELECT 1, 2))").(*ast.SetStmt)
	if set.Query == nil || len(set.Vars) != 2 || set.Vars[1].Value != nil {
		t.Errorf("set = %+v", set)
	}
	set = mustParseOne(t, "SET (a, b) = ((SELECT 1), 2)").(*ast.SetStmt)
	if set.Query != nil || len(set.Vars) != 2 || set.Vars[0].Value == nil {
		t.Errorf("set = %+v", set)
	}
}

func TestOrderByAll_AsServer(t *testing.T) {
	sel := firstSelect(t, "SELECT a FROM t ORDER BY ALL DESC LIMIT 1")
	if len(sel.OrderBy) != 1 || !sel.OrderBy[0].All || sel.Limit == nil {
		t.Errorf("select = %+v", sel)
	}
	requireParseErrors(t, "SELECT a FROM t ORDER BY ALL, a", "SELECT a FROM t ORDER BY a, ALL", "SELECT RANK() OVER (ORDER BY ALL)")
}

func TestTimeTravel_AsServer(t *testing.T) {
	ref := firstSelect(t, "SELECT * FROM t CHANGES() AT(OFFSET => -9) END(OFFSET => -1)").From[0].(*ast.TableRef)
	if ref.Changes == nil || ref.Changes.Start == nil || ref.Changes.End == nil {
		t.Errorf("changes = %+v", ref.Changes)
	}
	ref = firstSelect(t, "SELECT * FROM t AT(VERSION => 1) END(VERSION => 2)").From[0].(*ast.TableRef)
	if ref.TimeTravel == nil || ref.TimeTravel.Anchor != ast.TimeTravelVersion || ref.TimeTravelEnd == nil {
		t.Errorf("time travel = %+v, %+v", ref.TimeTravel, ref.TimeTravelEnd)
	}
}

func TestSubqueryOfCall_AsServer(t *testing.T) {
	sel := firstSelect(t, "SELECT * FROM (WITH p AS PROCEDURE () RETURNS TABLE (a INT) LANGUAGE SQL AS 'x' CALL p()) x")
	if _, ok := sel.From[0].(*ast.TableRef).Subquery.(*ast.CallStmt); !ok {
		t.Errorf("from = %+v", sel.From[0])
	}
	call := mustParseOne(t, "CALL p(TABLE(t), a => TABLE(SELECT 1))").(*ast.CallStmt)
	if len(call.Args) != 2 {
		t.Errorf("call = %+v", call)
	}
	requireParseErrors(t, "SELECT * FROM (CALL p()) x")
}

func TestClassInstances_AsServer(t *testing.T) {
	in := "CREATE OR REPLACE SNOWFLAKE.ML.FORECAST m(INPUT_DATA => TABLE(v), TARGET_COLNAME => 'a') COMMENT = 'c'"
	s := mustParseOne(t, in).(*ast.ObjectStmt)
	if s.Kind != "SNOWFLAKE.ML.FORECAST" || s.Name.String() != "m" || !s.OrReplace || len(s.Clauses) != 2 || s.Loc.End != len(in) {
		t.Errorf("got %+v", s)
	}
	if d := mustParseOne(t, "DROP SNOWFLAKE.ML.FORECAST IF EXISTS m").(*ast.DropStmt); d.Object != "SNOWFLAKE.ML.FORECAST" || !d.IfExists {
		t.Errorf("got %+v", d)
	}
	mustParseOne(t, "ALTER SNOWFLAKE.ML.ANOMALY_DETECTION m RENAME TO n")
	requireParseErrors(t, "CREATE FOO m()", "DROP FOO m")
}

func TestDefine_AsServer(t *testing.T) {
	task := mustParseOne(t, "DEFINE TASK t SCHEDULE = '1 minute' WHEN TRUE STARTED AS SELECT 1").(*ast.CreateTaskStmt)
	if n := len(task.Options); n != 2 || task.Options[1].Name != "STARTED" {
		t.Errorf("task = %+v", task)
	}
	mustParseOne(t, "DEFINE ALERT a SUSPENDED IF (EXISTS (SELECT 1)) THEN SELECT 1")
	requireParseErrors(t, "CREATE TASK t STARTED AS SELECT 1", "DEFINE TASK t STARTED")
}

func TestBeginAtomic_AsServer(t *testing.T) {
	in := "BEGIN ATOMIC INSERT INTO t VALUES (1); IF (TRUE) THEN DELETE FROM t; END IF; END; SELECT 1"
	file, err := Parse(in)
	if err != nil || len(file.Stmts) != 2 {
		t.Fatalf("got %+v, %v", file, err)
	}
	if block, ok := file.Stmts[0].(*ast.ScriptBlockStmt); !ok || !block.Atomic {
		t.Errorf("got %+v", file.Stmts[0])
	}
	if n := len(Split(in)); n != 2 {
		t.Errorf("Split: %d segments, want 2", n)
	}
	mustParseOne(t, "BEGIN atomic := 1; END")
	requireParseErrors(t, "BEGIN ATOMIC END")
}

func TestStatements_AsServer(t *testing.T) {
	update := mustParseOne(t, "UPDATE t FROM u SET a = u.a WHERE t.a = u.a").(*ast.UpdateStmt)
	if len(update.From) != 1 || len(update.Sets) != 1 {
		t.Errorf("update = %+v", update)
	}
	merge := mustParseOne(t, "MERGE INTO t USING (VALUES (1)) AS v ON t.a = v.column1 WHEN MATCHED THEN DELETE").(*ast.MergeStmt)
	if merge.SourceAlias.Name != "v" {
		t.Errorf("merge = %+v", merge)
	}
	table := mustParseOne(t, "CREATE TEMP TABLE t AS SELECT a FROM u ON COMMIT PRESERVE ROWS").(*ast.CreateTableStmt)
	if table.AsSelect == nil {
		t.Errorf("table = %+v", table)
	}
	view := mustParseOne(t, "CREATE VIEW v COMMENT = 'c' IF NOT EXISTS AS SELECT 1 a").(*ast.CreateViewStmt)
	if !view.IfNotExists {
		t.Errorf("view = %+v", view)
	}
	mustParseOne(t, "USE APPLICATION PACKAGE p")
	requireParseErrors(t,
		"CREATE TABLE t AS SELECT 1 a COMMENT = 'x'",
		"SELECT POSITION(a = b, c)",
		"SELECT f(CONNECT_BY_ROOT a) FROM t",
		"SELECT a FROM t CONNECT BY PRIOR f(a) = b",
	)
}
