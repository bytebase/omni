package parser

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestReturningClause pins the tree PostgreSQL 18's returning_clause builds
// (gram.y:12377 at REL_18_7) in each statement that takes one: the
// ReturningClause with its options, each a ReturningOption with its kind and
// alias, and its target list. The clause runs from RETURNING to the end of
// the target list, and an option from OLD or NEW, where PostgreSQL reports
// an error about it, to the end of its alias.
func TestReturningClause(t *testing.T) {
	type option struct {
		kind  nodes.ReturningOptionKind
		alias string
		text  string // the option's text, which its Loc spans
	}
	for _, tc := range []struct {
		sql     string
		options []option
		exprs   int
	}{
		{sql: "DELETE FROM t RETURNING a", exprs: 1},
		{sql: "DELETE FROM t RETURNING WITH (OLD AS o) o.a", options: []option{{nodes.RETURNING_OPTION_OLD, "o", "OLD AS o"}}, exprs: 1},
		{sql: "UPDATE t SET a = 1 RETURNING WITH (OLD AS o, NEW AS n) o.a, n.*", options: []option{
			{nodes.RETURNING_OPTION_OLD, "o", "OLD AS o"},
			{nodes.RETURNING_OPTION_NEW, "n", "NEW AS n"},
		}, exprs: 2},
		{sql: `INSERT INTO t VALUES (1) RETURNING with(new as "N e")"N e".a`, options: []option{{nodes.RETURNING_OPTION_NEW, "N e", `new as "N e"`}}, exprs: 1},
		{sql: "INSERT INTO t VALUES (1) ON CONFLICT (a) DO UPDATE SET a = 2 RETURNING WITH (NEW AS old) old", options: []option{{nodes.RETURNING_OPTION_NEW, "old", "NEW AS old"}}, exprs: 1},
		{sql: "MERGE INTO t USING s ON t.a = s.a WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS o, OLD AS p) o.a, p.a", options: []option{
			{nodes.RETURNING_OPTION_OLD, "o", "OLD AS o"},
			{nodes.RETURNING_OPTION_OLD, "p", "OLD AS p"},
		}, exprs: 2},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			stmt := parseOneStmt(t, tc.sql)
			var rc *nodes.ReturningClause
			var stmtLoc nodes.Loc
			switch s := stmt.(type) {
			case *nodes.InsertStmt:
				rc, stmtLoc = s.ReturningClause, s.Loc
			case *nodes.UpdateStmt:
				rc, stmtLoc = s.ReturningClause, s.Loc
			case *nodes.DeleteStmt:
				rc, stmtLoc = s.ReturningClause, s.Loc
			case *nodes.MergeStmt:
				rc, stmtLoc = s.ReturningClause, s.Loc
			}
			if rc == nil {
				t.Fatalf("%T has no ReturningClause", stmt)
			}
			if want := (nodes.Loc{Start: strings.Index(tc.sql, "RETURNING"), End: len(tc.sql)}); rc.Loc != want {
				t.Errorf("ReturningClause.Loc = %+v, want %+v", rc.Loc, want)
			}
			if stmtLoc.End != rc.Loc.End {
				t.Errorf("statement ends at %d, its RETURNING clause at %d", stmtLoc.End, rc.Loc.End)
			}
			if rc.Exprs == nil || len(rc.Exprs.Items) != tc.exprs {
				t.Fatalf("Exprs = %v, want %d targets", rc.Exprs, tc.exprs)
			}
			if len(tc.options) == 0 {
				if rc.Options != nil {
					t.Errorf("Options = %v, want none", rc.Options)
				}
				return
			}
			if rc.Options == nil || len(rc.Options.Items) != len(tc.options) {
				t.Fatalf("Options = %v, want %d", rc.Options, len(tc.options))
			}
			from := 0
			for i, want := range tc.options {
				got := rc.Options.Items[i].(*nodes.ReturningOption)
				start := strings.Index(tc.sql[from:], want.text) + from
				from = start + len(want.text)
				wantLoc := nodes.Loc{Start: start, End: start + len(want.text)}
				if got.Option != want.kind || got.Value != want.alias || got.Loc != wantLoc {
					t.Errorf("option %d = {%d %q %+v}, want {%d %q %+v}", i, got.Option, got.Value, got.Loc, want.kind, want.alias, wantLoc)
				}
			}
		})
	}
}

// TestReturningClauseWalked pins that ast.Walk reaches a RETURNING clause's
// options and its target list.
func TestReturningClauseWalked(t *testing.T) {
	stmt := parseOneStmt(t, "DELETE FROM t RETURNING WITH (OLD AS o) o.a")
	var options, columnRefs int
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		switch n.(type) {
		case *nodes.ReturningOption:
			options++
		case *nodes.ColumnRef:
			columnRefs++
		}
		return true
	})
	if options != 1 || columnRefs != 1 {
		t.Errorf("walked %d options and %d column references, want 1 and 1", options, columnRefs)
	}
}

// TestReturningWithSyntaxMatchesPG holds RETURNING WITH (...) to the parser
// pin's raw parser in every statement returning_clause reaches: INSERT
// (with ON CONFLICT), UPDATE, DELETE and MERGE, nested in WITH, COPY,
// EXPLAIN, PREPARE, a rule and a SQL-standard function body, and the
// near-misses of returning_with_clause, returning_options and
// returning_option. Naming OLD twice, or an alias the statement already
// uses, is parse analysis's refusal (transformReturningClause), which the
// raw parser takes.
func TestReturningWithSyntaxMatchesPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"INSERT INTO t VALUES (1) RETURNING WITH (OLD AS o) o.a", true},
		{"INSERT INTO t DEFAULT VALUES RETURNING WITH (NEW AS n) n.a", true},
		{"INSERT INTO t VALUES (1) ON CONFLICT (a) DO UPDATE SET a = 2 RETURNING WITH (OLD AS o, NEW AS n) o.a, n.a", true},
		{"UPDATE t SET a = 1 RETURNING WITH (NEW AS n) n.*", true},
		{"UPDATE t SET a = 1 FROM u WHERE t.a = u.a RETURNING WITH (OLD AS o) *", true},
		{"UPDATE t SET a = 1 RETURNING WITH (NEW AS n) n.a + 1 AS x", true},
		{"DELETE FROM t USING u RETURNING WITH (OLD AS o, NEW AS n) o, n", true},
		{"DELETE FROM t WHERE CURRENT OF c RETURNING WITH (OLD AS o) o.a", true},
		{"MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS o) o.a, merge_action()", true},
		{"WITH x AS (UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a) SELECT * FROM x", true},
		{"COPY (DELETE FROM t RETURNING WITH (OLD AS o) o.a) TO STDOUT", true},
		{"EXPLAIN DELETE FROM t RETURNING WITH (OLD AS o) o.a", true},
		{"PREPARE p AS UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a", true},
		{"CREATE RULE r AS ON UPDATE TO t DO INSTEAD UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a", true},
		{"CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS o) o.a; END", true},
		{"DELETE FROM t RETURNING WITH (OLD AS o, OLD AS p) o.a", true},
		{"DELETE FROM t RETURNING WITH (OLD AS t) t.a", true},
		{"DELETE FROM t RETURNING WITH (OLD AS old, NEW AS new) old.a", true},
		{"DELETE FROM t RETURNING WITH (OLD AS new, NEW AS old) new.a", true},
		{`DELETE FROM t RETURNING WITH (OLD AS "O") "O".a`, true},
		{"DELETE FROM t RETURNING WITH (OLD AS a, NEW AS b, OLD AS c) 1", true},
		{"DELETE FROM t RETURNING with(old as o)o.a", true},
		{"DELETE FROM t RETURNING WITH (OLD AS int) 1", true},     // a col_name_keyword is a ColId
		{"DELETE FROM t RETURNING WITH (OLD AS between) 1", true}, // and so is this one
		{"DELETE FROM t RETURNING WITH (OLD AS left) 1", false},   // a type_func_name_keyword is not
		{"DELETE FROM t RETURNING WITH (OLD AS with) 1", false},   // nor a reserved one
		{"DELETE FROM t RETURNING WITH (OLD AS o)", false},
		{"DELETE FROM t RETURNING WITH () o.a", false},
		{"DELETE FROM t RETURNING WITH (OLD AS o,) 1", false},
		{"DELETE FROM t RETURNING WITH (OLD o) 1", false},
		{"DELETE FROM t RETURNING WITH OLD AS o 1", false},
		{"DELETE FROM t RETURNING WITH (OLD AS o) WITH (NEW AS n) 1", false},
		{"DELETE FROM t RETURNING old.a, WITH (OLD AS o) 1", false},
		{"DELETE FROM t RETURNING WITH (OLD AS 'o') 1", false},
		{"DELETE FROM t RETURNING WITH (OLD AS o.p) 1", false},
		{"DELETE FROM t RETURNING WITH (OLD = o) 1", false},
		{"DELETE FROM t RETURNING WITH (BOTH AS o) 1", false},
		{"DELETE FROM t RETURNING WITH (OLD AS o) o.a INTO x", false},
		{"DELETE FROM t RETURNING WITH", false},
		{"SELECT 1 RETURNING WITH (OLD AS o) 1", false},
	})
}
