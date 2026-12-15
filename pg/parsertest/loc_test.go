package parsertest

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocSelectStmt(t *testing.T) {
	sql := "SELECT a, b FROM t WHERE x > 0"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	if sel.Loc.Start == -1 || sel.Loc.End == -1 {
		t.Fatalf("SelectStmt Loc not set: %+v", sel.Loc)
	}
	got := sql[sel.Loc.Start:sel.Loc.End]
	if got != sql {
		t.Errorf("SelectStmt text = %q, want %q", got, sql)
	}
}

func TestLocSelectWithParens(t *testing.T) {
	// (SELECT 1) is not a valid top-level statement in this parser,
	// so test via UNION where the right side is a parenthesized select.
	sql := "SELECT 1 UNION (SELECT 2)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	// The top-level is UNION; check that Rarg (parenthesized select) has Loc for inner SELECT.
	rarg := sel.Rarg
	if rarg.Loc.Start == -1 || rarg.Loc.End == -1 {
		t.Fatalf("parenthesized SelectStmt Loc not set: %+v", rarg.Loc)
	}
	got := sql[rarg.Loc.Start:rarg.Loc.End]
	want := "SELECT 2"
	if got != want {
		t.Errorf("parenthesized SelectStmt text = %q, want %q", got, want)
	}
}

func TestLocSelectUnion(t *testing.T) {
	sql := "SELECT 1 UNION SELECT 2"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	if sel.Loc.Start == -1 || sel.Loc.End == -1 {
		t.Fatalf("union SelectStmt Loc not set: %+v", sel.Loc)
	}
	got := sql[sel.Loc.Start:sel.Loc.End]
	if got != sql {
		t.Errorf("union text = %q, want %q", got, sql)
	}
}

func TestLocSelectMultiStmt(t *testing.T) {
	sql := "SELECT 1; SELECT 2"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	for i, item := range list.Items {
		raw := item.(*nodes.RawStmt)
		sel := raw.Stmt.(*nodes.SelectStmt)
		if sel.Loc.Start == -1 || sel.Loc.End == -1 {
			t.Errorf("stmt %d: SelectStmt Loc not set: %+v", i, sel.Loc)
		}
	}
}

func TestLocInsertStmt(t *testing.T) {
	sql := "INSERT INTO t VALUES (1, 2)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	ins := raw.Stmt.(*nodes.InsertStmt)
	if ins.Loc.Start == -1 || ins.Loc.End == -1 {
		t.Fatalf("InsertStmt Loc not set: %+v", ins.Loc)
	}
	got := sql[ins.Loc.Start:ins.Loc.End]
	if got != sql {
		t.Errorf("InsertStmt text = %q, want %q", got, sql)
	}
}

func TestLocInsertWithCTE(t *testing.T) {
	sql := "WITH cte AS (SELECT 1) INSERT INTO t SELECT * FROM cte"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	ins := raw.Stmt.(*nodes.InsertStmt)
	if ins.Loc.Start == -1 || ins.Loc.End == -1 {
		t.Fatalf("InsertStmt Loc not set: %+v", ins.Loc)
	}
	got := sql[ins.Loc.Start:ins.Loc.End]
	if got != sql {
		t.Errorf("InsertStmt text = %q, want %q", got, sql)
	}
}

func TestLocUpdateStmt(t *testing.T) {
	sql := "UPDATE t SET a = 1 WHERE id = 5"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	upd := raw.Stmt.(*nodes.UpdateStmt)
	if upd.Loc.Start == -1 || upd.Loc.End == -1 {
		t.Fatalf("UpdateStmt Loc not set: %+v", upd.Loc)
	}
	got := sql[upd.Loc.Start:upd.Loc.End]
	if got != sql {
		t.Errorf("UpdateStmt text = %q, want %q", got, sql)
	}
}

func TestLocDeleteStmt(t *testing.T) {
	sql := "DELETE FROM t WHERE id = 5"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	del := raw.Stmt.(*nodes.DeleteStmt)
	if del.Loc.Start == -1 || del.Loc.End == -1 {
		t.Fatalf("DeleteStmt Loc not set: %+v", del.Loc)
	}
	got := sql[del.Loc.Start:del.Loc.End]
	if got != sql {
		t.Errorf("DeleteStmt text = %q, want %q", got, sql)
	}
}

func TestLocUpdateWithCTE(t *testing.T) {
	sql := "WITH cte AS (SELECT 1) UPDATE t SET a = 1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	upd := raw.Stmt.(*nodes.UpdateStmt)
	got := sql[upd.Loc.Start:upd.Loc.End]
	if got != sql {
		t.Errorf("UpdateStmt text = %q, want %q", got, sql)
	}
}

func TestLocDeleteWithUsing(t *testing.T) {
	sql := "DELETE FROM t USING t2 WHERE t.id = t2.id"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	del := raw.Stmt.(*nodes.DeleteStmt)
	got := sql[del.Loc.Start:del.Loc.End]
	if got != sql {
		t.Errorf("DeleteStmt text = %q, want %q", got, sql)
	}
}

func TestLocMergeStmt(t *testing.T) {
	sql := "MERGE INTO t USING s ON t.id = s.id WHEN MATCHED THEN UPDATE SET a = s.a WHEN NOT MATCHED THEN INSERT (a) VALUES (s.a)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	merge := raw.Stmt.(*nodes.MergeStmt)
	if merge.Loc.Start == -1 || merge.Loc.End == -1 {
		t.Fatalf("MergeStmt Loc not set: %+v", merge.Loc)
	}
	got := sql[merge.Loc.Start:merge.Loc.End]
	if got != sql {
		t.Errorf("MergeStmt text = %q, want %q", got, sql)
	}
}

// Integration tests: extract sub-clause text via Loc slicing

func TestLocWhereClauseExtraction(t *testing.T) {
	sql := "UPDATE t SET a = 1 WHERE id > 5"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	upd := raw.Stmt.(*nodes.UpdateStmt)

	loc := nodes.NodeLoc(upd.WhereClause)
	if loc.Start == -1 {
		t.Fatal("WhereClause has no Loc")
	}
	got := sql[loc.Start:loc.End]
	if got != "id > 5" {
		t.Errorf("WHERE expression = %q, want %q", got, "id > 5")
	}
}

func TestLocWithClauseExtraction(t *testing.T) {
	sql := "WITH cte AS (SELECT 1) SELECT * FROM cte"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)

	if sel.WithClause == nil {
		t.Fatal("WithClause is nil")
	}
	got := sql[sel.WithClause.Loc.Start:sel.WithClause.Loc.End]
	// Loc.End may include trailing whitespace (points to next token start).
	// Verify the extracted text starts with the expected clause.
	want := "WITH cte AS (SELECT 1)"
	if len(got) < len(want) || got[:len(want)] != want {
		t.Errorf("WITH clause = %q, want prefix %q", got, want)
	}
}

func TestLocFromClauseExtraction(t *testing.T) {
	sql := "SELECT * FROM t1, t2"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)

	span := nodes.ListSpan(sel.FromClause)
	if span.Start == -1 {
		t.Fatal("FromClause has no span")
	}
	got := sql[span.Start:span.End]
	if got != "t1, t2" {
		t.Errorf("FROM clause = %q, want %q", got, "t1, t2")
	}
}

func TestLocLimitCountExtraction(t *testing.T) {
	sql := "SELECT * FROM t LIMIT 100"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)

	loc := nodes.NodeLoc(sel.LimitCount)
	if loc.Start == -1 {
		t.Fatal("LimitCount has no Loc")
	}
	got := sql[loc.Start:loc.End]
	if got != "100" {
		t.Errorf("LIMIT value = %q, want %q", got, "100")
	}
}

func TestLocSortClauseExtraction(t *testing.T) {
	sql := "SELECT * FROM t ORDER BY a, b DESC"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)

	span := nodes.ListSpan(sel.SortClause)
	if span.Start == -1 {
		t.Fatal("SortClause has no span")
	}
	got := sql[span.Start:span.End]
	if got != "a, b DESC" {
		t.Errorf("ORDER BY items = %q, want %q", got, "a, b DESC")
	}
}

func TestLocRelationExtraction(t *testing.T) {
	sql := "DELETE FROM public.users WHERE id = 1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	del := raw.Stmt.(*nodes.DeleteStmt)

	got := sql[del.Relation.Loc.Start:del.Relation.Loc.End]
	// Loc.End may include trailing whitespace.
	want := "public.users"
	if len(got) < len(want) || got[:len(want)] != want {
		t.Errorf("relation = %q, want prefix %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// Alias.Loc tests — verify that the new Loc field on Alias correctly spans
// the alias text (including AS keyword when present).

func TestLocAliasUpdateWithAS(t *testing.T) {
	sql := "UPDATE test AS t1 SET name = 'new'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.UpdateStmt)

	if stmt.Relation.Alias == nil {
		t.Fatal("expected Alias to be set")
	}
	alias := stmt.Relation.Alias
	got := sql[alias.Loc.Start:alias.Loc.End]
	if got != "AS t1" {
		t.Errorf("alias text = %q, want %q", got, "AS t1")
	}

	// Combined: relation + alias
	full := sql[stmt.Relation.Loc.Start:alias.Loc.End]
	if full != "test AS t1" {
		t.Errorf("relation+alias text = %q, want %q", full, "test AS t1")
	}
}

func TestLocAliasUpdateBare(t *testing.T) {
	sql := "UPDATE test t1 SET name = 'new'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.UpdateStmt)

	if stmt.Relation.Alias == nil {
		t.Fatal("expected Alias to be set")
	}
	alias := stmt.Relation.Alias
	got := sql[alias.Loc.Start:alias.Loc.End]
	if got != "t1" {
		t.Errorf("alias text = %q, want %q", got, "t1")
	}

	// Combined: relation + alias
	full := sql[stmt.Relation.Loc.Start:alias.Loc.End]
	if full != "test t1" {
		t.Errorf("relation+alias text = %q, want %q", full, "test t1")
	}
}

func TestLocAliasDeleteWithAS(t *testing.T) {
	sql := "DELETE FROM test AS t1 WHERE t1.id = 1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DeleteStmt)

	if stmt.Relation.Alias == nil {
		t.Fatal("expected Alias to be set")
	}
	alias := stmt.Relation.Alias
	got := sql[alias.Loc.Start:alias.Loc.End]
	if got != "AS t1" {
		t.Errorf("alias text = %q, want %q", got, "AS t1")
	}
}

func TestLocAliasDeleteBare(t *testing.T) {
	sql := "DELETE FROM test t1 WHERE t1.id = 1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DeleteStmt)

	if stmt.Relation.Alias == nil {
		t.Fatal("expected Alias to be set")
	}
	alias := stmt.Relation.Alias
	got := sql[alias.Loc.Start:alias.Loc.End]
	if got != "t1" {
		t.Errorf("alias text = %q, want %q", got, "t1")
	}
}

func TestLocAliasInsertWithAS(t *testing.T) {
	sql := "INSERT INTO test AS t1 VALUES (1)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.InsertStmt)

	if stmt.Relation.Alias == nil {
		t.Fatal("expected Alias to be set")
	}
	alias := stmt.Relation.Alias
	got := sql[alias.Loc.Start:alias.Loc.End]
	if got != "AS t1" {
		t.Errorf("alias text = %q, want %q", got, "AS t1")
	}
}

func TestLocAliasMergeWithAS(t *testing.T) {
	sql := "MERGE INTO target AS t USING source AS s ON t.id = s.id WHEN MATCHED THEN UPDATE SET col = s.col"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.MergeStmt)

	if stmt.Relation.Alias == nil {
		t.Fatal("expected target Alias to be set")
	}
	got := sql[stmt.Relation.Alias.Loc.Start:stmt.Relation.Alias.Loc.End]
	if got != "AS t" {
		t.Errorf("target alias text = %q, want %q", got, "AS t")
	}
}

func TestLocAliasSelectFromWithAS(t *testing.T) {
	sql := "SELECT * FROM users AS u WHERE u.id = 1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)

	if sel.FromClause == nil || len(sel.FromClause.Items) == 0 {
		t.Fatal("expected FROM clause")
	}
	rv := sel.FromClause.Items[0].(*nodes.RangeVar)
	if rv.Alias == nil {
		t.Fatal("expected Alias to be set")
	}
	got := sql[rv.Alias.Loc.Start:rv.Alias.Loc.End]
	if got != "AS u" {
		t.Errorf("alias text = %q, want %q", got, "AS u")
	}

	// Combined: relation + alias
	full := sql[rv.Loc.Start:rv.Alias.Loc.End]
	if full != "users AS u" {
		t.Errorf("relation+alias text = %q, want %q", full, "users AS u")
	}
}

func TestLocAliasSelectFromBare(t *testing.T) {
	sql := "SELECT * FROM users u WHERE u.id = 1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)

	rv := sel.FromClause.Items[0].(*nodes.RangeVar)
	if rv.Alias == nil {
		t.Fatal("expected Alias to be set")
	}
	got := sql[rv.Alias.Loc.Start:rv.Alias.Loc.End]
	if got != "u" {
		t.Errorf("alias text = %q, want %q", got, "u")
	}
}

func TestLocAliasSelectFromWithColumnAliases(t *testing.T) {
	sql := "SELECT * FROM users AS u(id, name)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)

	rv := sel.FromClause.Items[0].(*nodes.RangeVar)
	if rv.Alias == nil {
		t.Fatal("expected Alias to be set")
	}
	got := sql[rv.Alias.Loc.Start:rv.Alias.Loc.End]
	if got != "AS u(id, name)" {
		t.Errorf("alias text = %q, want %q", got, "AS u(id, name)")
	}
}

func TestLocAliasNoAlias(t *testing.T) {
	sql := "UPDATE test SET name = 'new'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.UpdateStmt)

	if stmt.Relation.Alias != nil {
		t.Errorf("expected no alias, got %+v", stmt.Relation.Alias)
	}
}

func TestLocJoinExpr(t *testing.T) {
	sql := "SELECT * FROM t1 JOIN t2 ON t1.id = t2.id"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	j := sel.FromClause.Items[0].(*nodes.JoinExpr)
	got := sql[j.Loc.Start:j.Loc.End]
	want := "t1 JOIN t2 ON t1.id = t2.id"
	if got != want {
		t.Errorf("JoinExpr text = %q, want %q", got, want)
	}
}

func TestLocJoinExprLeft(t *testing.T) {
	sql := "SELECT * FROM t1 LEFT JOIN t2 ON t1.id = t2.id"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	j := sel.FromClause.Items[0].(*nodes.JoinExpr)
	got := sql[j.Loc.Start:j.Loc.End]
	want := "t1 LEFT JOIN t2 ON t1.id = t2.id"
	if got != want {
		t.Errorf("JoinExpr LEFT text = %q, want %q", got, want)
	}
}

func TestLocJoinExprCross(t *testing.T) {
	sql := "SELECT * FROM t1 CROSS JOIN t2"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	j := sel.FromClause.Items[0].(*nodes.JoinExpr)
	got := sql[j.Loc.Start:j.Loc.End]
	want := "t1 CROSS JOIN t2"
	if got != want {
		t.Errorf("JoinExpr CROSS text = %q, want %q", got, want)
	}
}

func TestLocJoinExprNatural(t *testing.T) {
	sql := "SELECT * FROM t1 NATURAL JOIN t2"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	j := sel.FromClause.Items[0].(*nodes.JoinExpr)
	got := sql[j.Loc.Start:j.Loc.End]
	want := "t1 NATURAL JOIN t2"
	if got != want {
		t.Errorf("JoinExpr NATURAL text = %q, want %q", got, want)
	}
}

func TestLocRangeSubselect(t *testing.T) {
	sql := "SELECT * FROM (SELECT 1) AS sub"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rs := sel.FromClause.Items[0].(*nodes.RangeSubselect)
	got := sql[rs.Loc.Start:rs.Loc.End]
	want := "(SELECT 1) AS sub"
	if got != want {
		t.Errorf("RangeSubselect text = %q, want %q", got, want)
	}
}

func TestLocRangeSubselectLateral(t *testing.T) {
	sql := "SELECT * FROM t1, LATERAL (SELECT * FROM t2) AS sub"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rs := sel.FromClause.Items[1].(*nodes.RangeSubselect)
	got := sql[rs.Loc.Start:rs.Loc.End]
	want := "LATERAL (SELECT * FROM t2) AS sub"
	if got != want {
		t.Errorf("RangeSubselect LATERAL text = %q, want %q", got, want)
	}
}

func TestLocRangeFunction(t *testing.T) {
	sql := "SELECT * FROM generate_series(1, 10)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rf := sel.FromClause.Items[0].(*nodes.RangeFunction)
	got := sql[rf.Loc.Start:rf.Loc.End]
	want := "generate_series(1, 10)"
	if got != want {
		t.Errorf("RangeFunction text = %q, want %q", got, want)
	}
}

func TestLocRangeFunctionWithOrdinality(t *testing.T) {
	sql := "SELECT * FROM generate_series(1, 10) WITH ORDINALITY"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rf := sel.FromClause.Items[0].(*nodes.RangeFunction)
	got := sql[rf.Loc.Start:rf.Loc.End]
	want := "generate_series(1, 10) WITH ORDINALITY"
	if got != want {
		t.Errorf("RangeFunction WITH ORDINALITY text = %q, want %q", got, want)
	}
}

func TestLocRangeFunctionRowsFrom(t *testing.T) {
	sql := "SELECT * FROM ROWS FROM(generate_series(1,3), generate_series(1,4))"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rf := sel.FromClause.Items[0].(*nodes.RangeFunction)
	got := sql[rf.Loc.Start:rf.Loc.End]
	want := "ROWS FROM(generate_series(1,3), generate_series(1,4))"
	if got != want {
		t.Errorf("RangeFunction ROWS FROM text = %q, want %q", got, want)
	}
}

func TestLocCurrentOfExpr(t *testing.T) {
	sql := "DELETE FROM t1 WHERE CURRENT OF cursor1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	del := raw.Stmt.(*nodes.DeleteStmt)
	co := del.WhereClause.(*nodes.CurrentOfExpr)
	got := sql[co.Loc.Start:co.Loc.End]
	want := "CURRENT OF cursor1"
	if got != want {
		t.Errorf("CurrentOfExpr text = %q, want %q", got, want)
	}
}

func TestLocLockingClause(t *testing.T) {
	sql := "SELECT * FROM t1 FOR UPDATE"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	if sel.LockingClause == nil || len(sel.LockingClause.Items) == 0 {
		t.Fatal("expected LockingClause")
	}
	lc := sel.LockingClause.Items[0].(*nodes.LockingClause)
	got := sql[lc.Loc.Start:lc.Loc.End]
	want := "FOR UPDATE"
	if got != want {
		t.Errorf("LockingClause text = %q, want %q", got, want)
	}
}

func TestLocIntoClause(t *testing.T) {
	sql := "SELECT * INTO newtable FROM t1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	if sel.IntoClause == nil {
		t.Fatal("expected IntoClause")
	}
	got := sql[sel.IntoClause.Loc.Start:sel.IntoClause.Loc.End]
	want := "INTO newtable"
	if got != want {
		t.Errorf("IntoClause text = %q, want %q", got, want)
	}
}

func TestLocAIndicesSingle(t *testing.T) {
	sql := "SELECT a[1] FROM t"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	// a[1] is parsed as A_Indirection{Arg: ColumnRef{a}, Indirection: [A_Indices{Uidx: 1}]}
	ind := sel.TargetList.Items[0].(*nodes.ResTarget).Val.(*nodes.A_Indirection)
	ai := ind.Indirection.Items[0].(*nodes.A_Indices)
	got := sql[ai.Loc.Start:ai.Loc.End]
	want := "[1]"
	if got != want {
		t.Errorf("A_Indices single text = %q, want %q", got, want)
	}
}

func TestLocAIndicesSlice(t *testing.T) {
	sql := "SELECT a[1:3] FROM t"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	ind := sel.TargetList.Items[0].(*nodes.ResTarget).Val.(*nodes.A_Indirection)
	ai := ind.Indirection.Items[0].(*nodes.A_Indices)
	got := sql[ai.Loc.Start:ai.Loc.End]
	want := "[1:3]"
	if got != want {
		t.Errorf("A_Indices slice text = %q, want %q", got, want)
	}
}

func TestLocAIndirection(t *testing.T) {
	sql := "SELECT (rec).field FROM t"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	ind := sel.TargetList.Items[0].(*nodes.ResTarget).Val.(*nodes.A_Indirection)
	got := sql[ind.Loc.Start:ind.Loc.End]
	want := ".field"
	if got != want {
		t.Errorf("A_Indirection text = %q, want %q", got, want)
	}
}

func TestLocAStar(t *testing.T) {
	sql := "SELECT * FROM t"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	cr := sel.TargetList.Items[0].(*nodes.ResTarget).Val.(*nodes.ColumnRef)
	star := cr.Fields.Items[0].(*nodes.A_Star)
	got := sql[star.Loc.Start:star.Loc.End]
	want := "*"
	if got != want {
		t.Errorf("A_Star text = %q, want %q", got, want)
	}
}

func TestLocMergeWhenClauseMatched(t *testing.T) {
	sql := "MERGE INTO t USING s ON t.id=s.id WHEN MATCHED THEN UPDATE SET x=1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	merge := raw.Stmt.(*nodes.MergeStmt)
	wc := merge.MergeWhenClauses.Items[0].(*nodes.MergeWhenClause)
	got := sql[wc.Loc.Start:wc.Loc.End]
	want := "WHEN MATCHED THEN UPDATE SET x=1"
	if got != want {
		t.Errorf("MergeWhenClause MATCHED text = %q, want %q", got, want)
	}
}

func TestLocMergeWhenClauseNotMatched(t *testing.T) {
	sql := "MERGE INTO t USING s ON t.id=s.id WHEN NOT MATCHED THEN INSERT VALUES(1)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	merge := raw.Stmt.(*nodes.MergeStmt)
	wc := merge.MergeWhenClauses.Items[0].(*nodes.MergeWhenClause)
	got := sql[wc.Loc.Start:wc.Loc.End]
	want := "WHEN NOT MATCHED THEN INSERT VALUES(1)"
	if got != want {
		t.Errorf("MergeWhenClause NOT MATCHED text = %q, want %q", got, want)
	}
}

func TestLocMultiAssignRef(t *testing.T) {
	sql := "UPDATE t SET (a, b) = (SELECT 1, 2)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	upd := raw.Stmt.(*nodes.UpdateStmt)
	rt := upd.TargetList.Items[0].(*nodes.ResTarget)
	mar := rt.Val.(*nodes.MultiAssignRef)
	got := sql[mar.Loc.Start:mar.Loc.End]
	// The MultiAssignRef's Loc tracks the source expression
	// (SELECT 1, 2) is the source — a SubLink
	want := "(SELECT 1, 2)"
	if got != want {
		t.Errorf("MultiAssignRef text = %q, want %q", got, want)
	}
}

func TestLocTableLikeClause(t *testing.T) {
	sql := "CREATE TABLE t2 (LIKE t1 INCLUDING ALL)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	cs := raw.Stmt.(*nodes.CreateStmt)
	tlc := cs.TableElts.Items[0].(*nodes.TableLikeClause)
	got := sql[tlc.Loc.Start:tlc.Loc.End]
	want := "LIKE t1 INCLUDING ALL"
	if got != want {
		t.Errorf("TableLikeClause text = %q, want %q", got, want)
	}
}

func TestLocJsonKeyValue(t *testing.T) {
	sql := "SELECT JSON_OBJECT('key' VALUE 'val')"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rt := sel.TargetList.Items[0].(*nodes.ResTarget)
	obj := rt.Val.(*nodes.JsonObjectConstructor)
	if obj.Exprs == nil || len(obj.Exprs.Items) == 0 {
		t.Fatal("expected key-value pairs")
	}
	kv := obj.Exprs.Items[0].(*nodes.JsonKeyValue)
	got := sql[kv.Loc.Start:kv.Loc.End]
	want := "'key' VALUE 'val'"
	if got != want {
		t.Errorf("JsonKeyValue text = %q, want %q", got, want)
	}
}

func TestLocJsonKeyValueColon(t *testing.T) {
	sql := "SELECT JSON_OBJECT('key': 'val')"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rt := sel.TargetList.Items[0].(*nodes.ResTarget)
	obj := rt.Val.(*nodes.JsonObjectConstructor)
	if obj.Exprs == nil || len(obj.Exprs.Items) == 0 {
		t.Fatal("expected key-value pairs")
	}
	kv := obj.Exprs.Items[0].(*nodes.JsonKeyValue)
	got := sql[kv.Loc.Start:kv.Loc.End]
	want := "'key': 'val'"
	if got != want {
		t.Errorf("JsonKeyValue text = %q, want %q", got, want)
	}
}

func TestLocJsonObjectAgg(t *testing.T) {
	sql := "SELECT JSON_OBJECTAGG(k VALUE v) FROM t"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rt := sel.TargetList.Items[0].(*nodes.ResTarget)
	agg := rt.Val.(*nodes.JsonObjectAgg)
	got := sql[agg.Loc.Start:agg.Loc.End]
	want := "JSON_OBJECTAGG(k VALUE v)"
	if got != want {
		t.Errorf("JsonObjectAgg text = %q, want %q", got, want)
	}
}

func TestLocJsonArrayAgg(t *testing.T) {
	sql := "SELECT JSON_ARRAYAGG(v) FROM t"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rt := sel.TargetList.Items[0].(*nodes.ResTarget)
	agg := rt.Val.(*nodes.JsonArrayAgg)
	got := sql[agg.Loc.Start:agg.Loc.End]
	want := "JSON_ARRAYAGG(v)"
	if got != want {
		t.Errorf("JsonArrayAgg text = %q, want %q", got, want)
	}
}

func TestLocJsonOutput(t *testing.T) {
	sql := "SELECT JSON_OBJECT('k': 'v' RETURNING text)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rt := sel.TargetList.Items[0].(*nodes.ResTarget)
	obj := rt.Val.(*nodes.JsonObjectConstructor)
	if obj.Output == nil {
		t.Fatal("expected JsonOutput to be set")
	}
	got := sql[obj.Output.Loc.Start:obj.Output.Loc.End]
	want := "RETURNING text"
	if got != want {
		t.Errorf("JsonOutput text = %q, want %q", got, want)
	}
}

func TestLocJsonValueExpr(t *testing.T) {
	// In JSON_OBJECT('key' VALUE expr), the value expression is a JsonValueExpr.
	sql := "SELECT JSON_OBJECT('key' VALUE 'val')"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rt := sel.TargetList.Items[0].(*nodes.ResTarget)
	obj := rt.Val.(*nodes.JsonObjectConstructor)
	if obj.Exprs == nil || len(obj.Exprs.Items) == 0 {
		t.Fatal("expected key-value pairs")
	}
	kv := obj.Exprs.Items[0].(*nodes.JsonKeyValue)
	if kv.Value == nil {
		t.Fatal("expected JsonValueExpr to be set")
	}
	got := sql[kv.Value.Loc.Start:kv.Value.Loc.End]
	want := "'val'"
	if got != want {
		t.Errorf("JsonValueExpr text = %q, want %q", got, want)
	}
}

func TestLocJsonArgument(t *testing.T) {
	// JsonArgument appears in PASSING clause of JSON_VALUE, JSON_QUERY, etc.
	sql := "SELECT JSON_VALUE('{\"x\":1}', '$.x' PASSING 42 AS val)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	sel := raw.Stmt.(*nodes.SelectStmt)
	rt := sel.TargetList.Items[0].(*nodes.ResTarget)
	fn := rt.Val.(*nodes.JsonFuncExpr)
	if fn.Passing == nil || len(fn.Passing.Items) == 0 {
		t.Fatal("expected PASSING arguments")
	}
	arg := fn.Passing.Items[0].(*nodes.JsonArgument)
	got := sql[arg.Loc.Start:arg.Loc.End]
	want := "42 AS val"
	if got != want {
		t.Errorf("JsonArgument text = %q, want %q", got, want)
	}
}

func TestLocDefineStmtType(t *testing.T) {
	sql := "CREATE TYPE mytype AS (a int, b text)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CompositeTypeStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocDefineStmtOperator(t *testing.T) {
	sql := "CREATE OPERATOR === (LEFTARG=int, RIGHTARG=int, FUNCTION=int4eq)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DefineStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocDefineStmtAggregate(t *testing.T) {
	sql := "CREATE AGGREGATE myagg(int) (SFUNC=int4pl, STYPE=int)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DefineStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCompositeTypeStmt(t *testing.T) {
	sql := "CREATE TYPE comptype AS (x int, y int)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CompositeTypeStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateEnumStmt(t *testing.T) {
	sql := "CREATE TYPE mood AS ENUM ('sad', 'ok', 'happy')"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateEnumStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateRangeStmt(t *testing.T) {
	sql := "CREATE TYPE floatrange AS RANGE (SUBTYPE = float8)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateRangeStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateOpClassStmt(t *testing.T) {
	sql := "CREATE OPERATOR CLASS myclass FOR TYPE int4 USING btree AS OPERATOR 1 <"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateOpClassStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateOpFamilyStmt(t *testing.T) {
	sql := "CREATE OPERATOR FAMILY myfam USING btree"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateOpFamilyStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateOpClassItem(t *testing.T) {
	sql := "CREATE OPERATOR CLASS myclass FOR TYPE int4 USING btree AS OPERATOR 1 <"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateOpClassStmt)
	require.NotNil(t, stmt.Items)
	require.True(t, len(stmt.Items.Items) > 0)
	item := stmt.Items.Items[0].(*nodes.CreateOpClassItem)
	got := sql[item.Loc.Start:item.Loc.End]
	assert.Equal(t, "OPERATOR 1 <", got)
}

func TestLocCreateConversionStmt(t *testing.T) {
	sql := "CREATE CONVERSION myconv FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateConversionStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateStatsStmt(t *testing.T) {
	sql := "CREATE STATISTICS mystats (dependencies) ON a, b FROM t"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateStatsStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterDefaultPrivilegesStmt(t *testing.T) {
	sql := "ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO public"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterDefaultPrivilegesStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterOpFamilyStmt(t *testing.T) {
	sql := "ALTER OPERATOR FAMILY myfam USING btree ADD OPERATOR 1 <(int4,int4)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterOpFamilyStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterOperatorStmt(t *testing.T) {
	sql := "ALTER OPERATOR ===(int4,int4) SET (RESTRICT=eqsel)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterOperatorStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterStatsStmt(t *testing.T) {
	sql := "ALTER STATISTICS mystats SET STATISTICS 100"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterStatsStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocStatsElem(t *testing.T) {
	sql := "CREATE STATISTICS mystats (dependencies) ON a, b FROM t"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateStatsStmt)
	require.NotNil(t, stmt.Exprs)
	require.True(t, len(stmt.Exprs.Items) >= 2)
	elem0 := stmt.Exprs.Items[0].(*nodes.StatsElem)
	got0 := sql[elem0.Loc.Start:elem0.Loc.End]
	assert.Equal(t, "a", got0)
	elem1 := stmt.Exprs.Items[1].(*nodes.StatsElem)
	got1 := sql[elem1.Loc.Start:elem1.Loc.End]
	assert.Equal(t, "b", got1)
}

func TestLocCreateExtensionStmt(t *testing.T) {
	sql := "CREATE EXTENSION hstore"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateExtensionStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreateExtensionStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateExtensionStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateAmStmt(t *testing.T) {
	sql := "CREATE ACCESS METHOD myam TYPE INDEX HANDLER myhandler"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateAmStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreateAmStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateAmStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateCastStmt(t *testing.T) {
	sql := "CREATE CAST (int AS text) WITH FUNCTION int4_to_text(int)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateCastStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreateCastStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateCastStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateTransformStmt(t *testing.T) {
	sql := "CREATE TRANSFORM FOR int LANGUAGE plpgsql (FROM SQL WITH FUNCTION int4_to_plpgsql(internal), TO SQL WITH FUNCTION plpgsql_to_int4(internal))"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateTransformStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreateTransformStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateTransformStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterExtensionStmt(t *testing.T) {
	sql := "ALTER EXTENSION hstore UPDATE TO '2.0'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterExtensionStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterExtensionStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterExtensionStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterExtensionContentsStmt(t *testing.T) {
	sql := "ALTER EXTENSION hstore ADD TABLE mytable"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterExtensionContentsStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterExtensionContentsStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterExtensionContentsStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateFdwStmt(t *testing.T) {
	sql := "CREATE FOREIGN DATA WRAPPER myfdw"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.CreateFdwStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "CREATE FOREIGN DATA WRAPPER myfdw"
	if got != want {
		t.Errorf("CreateFdwStmt text = %q, want %q", got, want)
	}
}

func TestLocCreateForeignServerStmt(t *testing.T) {
	sql := "CREATE SERVER myserver FOREIGN DATA WRAPPER myfdw"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.CreateForeignServerStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "CREATE SERVER myserver FOREIGN DATA WRAPPER myfdw"
	if got != want {
		t.Errorf("CreateForeignServerStmt text = %q, want %q", got, want)
	}
}

func TestLocCreateForeignTableStmt(t *testing.T) {
	sql := "CREATE FOREIGN TABLE ft (a int) SERVER myserver"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.CreateForeignTableStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "CREATE FOREIGN TABLE ft (a int) SERVER myserver"
	if got != want {
		t.Errorf("CreateForeignTableStmt text = %q, want %q", got, want)
	}
}

func TestLocCreatePLangStmt(t *testing.T) {
	sql := "CREATE LANGUAGE plmylang"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.CreatePLangStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "CREATE LANGUAGE plmylang"
	if got != want {
		t.Errorf("CreatePLangStmt text = %q, want %q", got, want)
	}
}

func TestLocCreateUserMappingStmt(t *testing.T) {
	sql := "CREATE USER MAPPING FOR current_user SERVER myserver"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.CreateUserMappingStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "CREATE USER MAPPING FOR current_user SERVER myserver"
	if got != want {
		t.Errorf("CreateUserMappingStmt text = %q, want %q", got, want)
	}
}

func TestLocAlterFdwStmt(t *testing.T) {
	sql := "ALTER FOREIGN DATA WRAPPER myfdw OPTIONS (ADD host 'foo')"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.AlterFdwStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "ALTER FOREIGN DATA WRAPPER myfdw OPTIONS (ADD host 'foo')"
	if got != want {
		t.Errorf("AlterFdwStmt text = %q, want %q", got, want)
	}
}

func TestLocAlterForeignServerStmt(t *testing.T) {
	sql := "ALTER SERVER myserver OPTIONS (SET host 'bar')"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.AlterForeignServerStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "ALTER SERVER myserver OPTIONS (SET host 'bar')"
	if got != want {
		t.Errorf("AlterForeignServerStmt text = %q, want %q", got, want)
	}
}

func TestLocAlterUserMappingStmt(t *testing.T) {
	sql := "ALTER USER MAPPING FOR current_user SERVER myserver OPTIONS (SET password 'x')"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.AlterUserMappingStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "ALTER USER MAPPING FOR current_user SERVER myserver OPTIONS (SET password 'x')"
	if got != want {
		t.Errorf("AlterUserMappingStmt text = %q, want %q", got, want)
	}
}

func TestLocDropUserMappingStmt(t *testing.T) {
	sql := "DROP USER MAPPING FOR current_user SERVER myserver"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.DropUserMappingStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "DROP USER MAPPING FOR current_user SERVER myserver"
	if got != want {
		t.Errorf("DropUserMappingStmt text = %q, want %q", got, want)
	}
}

func TestLocImportForeignSchemaStmt(t *testing.T) {
	sql := "IMPORT FOREIGN SCHEMA public FROM SERVER myserver INTO local_schema"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.ImportForeignSchemaStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "IMPORT FOREIGN SCHEMA public FROM SERVER myserver INTO local_schema"
	if got != want {
		t.Errorf("ImportForeignSchemaStmt text = %q, want %q", got, want)
	}
}

func TestLocAlterCollationStmt(t *testing.T) {
	sql := `ALTER COLLATION "C" REFRESH VERSION`
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterCollationStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterCollationStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterCollationStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterDomainStmt(t *testing.T) {
	sql := "ALTER DOMAIN mydom SET NOT NULL"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterDomainStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterDomainStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterDomainStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterEnumStmt(t *testing.T) {
	sql := "ALTER TYPE mood ADD VALUE 'great'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterEnumStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterEnumStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterEnumStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterEventTrigStmt(t *testing.T) {
	sql := "ALTER EVENT TRIGGER mytrig DISABLE"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterEventTrigStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterEventTrigStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterEventTrigStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterFunctionStmt(t *testing.T) {
	sql := "ALTER FUNCTION myfunc(int) STABLE"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterFunctionStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterFunctionStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterFunctionStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterObjectDependsStmt(t *testing.T) {
	sql := "ALTER FUNCTION myfunc DEPENDS ON EXTENSION hstore"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterObjectDependsStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterObjectDependsStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterObjectDependsStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterObjectSchemaStmt(t *testing.T) {
	sql := "ALTER TABLE t SET SCHEMA newschema"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterObjectSchemaStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterObjectSchemaStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterObjectSchemaStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterOwnerStmt(t *testing.T) {
	// ALTER TABLE ... OWNER TO produces AlterTableStmt with AT_ChangeOwner cmd,
	// not AlterOwnerStmt. Use ALTER SCHEMA which produces AlterOwnerStmt.
	sql := "ALTER SCHEMA myschema OWNER TO newowner"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterOwnerStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterOwnerStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterOwnerStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterTableSpaceOptionsStmt(t *testing.T) {
	sql := "ALTER TABLESPACE myts SET (seq_page_cost=2)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterTableSpaceOptionsStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterTableSpaceOptionsStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterTableSpaceOptionsStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterTSConfigurationStmt(t *testing.T) {
	sql := "ALTER TEXT SEARCH CONFIGURATION myconfig ADD MAPPING FOR word WITH simple"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterTSConfigurationStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterTSConfigurationStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterTSConfigurationStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterTSDictionaryStmt(t *testing.T) {
	sql := "ALTER TEXT SEARCH DICTIONARY mydict (STOPWORDS = 'english')"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterTSDictionaryStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterTSDictionaryStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterTSDictionaryStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterTypeStmt(t *testing.T) {
	sql := "ALTER TYPE comptype ADD ATTRIBUTE c int"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	// ALTER TYPE ... ADD ATTRIBUTE produces AlterTableStmt (composite type path)
	// so verify it parses and the AlterTableStmt is returned
	_, ok := raw.Stmt.(*nodes.AlterTableStmt)
	if !ok {
		t.Fatalf("expected AlterTableStmt for composite type ALTER, got %T", raw.Stmt)
	}
}

func TestLocAlterTableStmt(t *testing.T) {
	sql := "ALTER TABLE t ADD COLUMN x int"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterTableStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterTableCmd(t *testing.T) {
	sql := "ALTER TABLE t ADD COLUMN x int"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterTableStmt)
	require.NotNil(t, stmt.Cmds)
	require.Len(t, stmt.Cmds.Items, 1)
	cmd := stmt.Cmds.Items[0].(*nodes.AlterTableCmd)
	got := sql[cmd.Loc.Start:cmd.Loc.End]
	assert.Equal(t, "ADD COLUMN x int", got)
}

func TestLocAlterSeqStmt(t *testing.T) {
	sql := "ALTER SEQUENCE myseq RESTART WITH 1"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterSeqStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterTableMoveAllStmt(t *testing.T) {
	sql := "ALTER TABLE ALL IN TABLESPACE ts1 SET TABLESPACE ts2"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterTableMoveAllStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocPartitionCmd(t *testing.T) {
	sql := "ALTER TABLE t ATTACH PARTITION p FOR VALUES FROM (1) TO (10)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterTableStmt)
	require.NotNil(t, stmt.Cmds)
	require.Len(t, stmt.Cmds.Items, 1)
	cmd := stmt.Cmds.Items[0].(*nodes.AlterTableCmd)
	pcmd := cmd.Def.(*nodes.PartitionCmd)
	got := sql[pcmd.Loc.Start:pcmd.Loc.End]
	assert.Equal(t, "ATTACH PARTITION p FOR VALUES FROM (1) TO (10)", got)
}

func TestLocRenameStmt(t *testing.T) {
	sql := "ALTER TABLE t RENAME COLUMN old TO new"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.RenameStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocGrantStmt(t *testing.T) {
	sql := "GRANT SELECT ON t TO myrole"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.GrantStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocGrantRoleStmt(t *testing.T) {
	sql := "GRANT myrole TO otheruser"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.GrantRoleStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateRoleStmt(t *testing.T) {
	sql := "CREATE ROLE myrole WITH LOGIN"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateRoleStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterRoleStmt(t *testing.T) {
	sql := "ALTER ROLE myrole WITH SUPERUSER"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterRoleStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterRoleSetStmt(t *testing.T) {
	sql := "ALTER ROLE myrole SET search_path TO public"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterRoleSetStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterPolicyStmt(t *testing.T) {
	sql := "ALTER POLICY mypol ON t USING (true)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterPolicyStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreatePolicyStmt(t *testing.T) {
	sql := "CREATE POLICY mypol ON t USING (true)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreatePolicyStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocDropRoleStmt(t *testing.T) {
	sql := "DROP ROLE myrole"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DropRoleStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAccessPriv(t *testing.T) {
	sql := "GRANT SELECT ON t TO myrole"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.GrantStmt)
	require.NotNil(t, stmt.Privileges)
	require.Len(t, stmt.Privileges.Items, 1)
	priv := stmt.Privileges.Items[0].(*nodes.AccessPriv)
	got := sql[priv.Loc.Start:priv.Loc.End]
	assert.Equal(t, "SELECT", got)
}

func TestLocCreatePublicationStmt(t *testing.T) {
	sql := "CREATE PUBLICATION mypub FOR ALL TABLES"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreatePublicationStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreatePublicationStmtWithTable(t *testing.T) {
	sql := "CREATE PUBLICATION mypub FOR TABLE t1, t2"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreatePublicationStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreatePublicationStmtNameOnly(t *testing.T) {
	sql := "CREATE PUBLICATION mypub"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreatePublicationStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterPublicationStmt(t *testing.T) {
	sql := "ALTER PUBLICATION mypub ADD TABLE t"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterPublicationStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterPublicationStmtDrop(t *testing.T) {
	sql := "ALTER PUBLICATION mypub DROP TABLE t"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterPublicationStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateSubscriptionStmt(t *testing.T) {
	sql := "CREATE SUBSCRIPTION mysub CONNECTION 'conninfo' PUBLICATION mypub"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateSubscriptionStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterSubscriptionStmt(t *testing.T) {
	sql := "ALTER SUBSCRIPTION mysub SET PUBLICATION mypub"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterSubscriptionStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterSubscriptionStmtConnection(t *testing.T) {
	sql := "ALTER SUBSCRIPTION mysub CONNECTION 'newconn'"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterSubscriptionStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterSubscriptionStmtEnable(t *testing.T) {
	sql := "ALTER SUBSCRIPTION mysub ENABLE"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterSubscriptionStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocPublicationTable(t *testing.T) {
	sql := "CREATE PUBLICATION mypub FOR TABLE t1"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreatePublicationStmt)
	require.NotNil(t, stmt.Pubobjects)
	require.Greater(t, len(stmt.Pubobjects.Items), 0)
	spec := stmt.Pubobjects.Items[0].(*nodes.PublicationObjSpec)
	require.NotNil(t, spec.Pubtable)
	pt := spec.Pubtable
	got := sql[pt.Loc.Start:pt.Loc.End]
	assert.Equal(t, "t1", got)
}

func TestLocRuleStmt(t *testing.T) {
	sql := "CREATE RULE myrule AS ON INSERT TO t DO INSTEAD NOTHING"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.RuleStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocRuleStmtOrReplace(t *testing.T) {
	sql := "CREATE OR REPLACE RULE myrule AS ON INSERT TO t DO INSTEAD NOTHING"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.RuleStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreatedbStmt(t *testing.T) {
	sql := "CREATE DATABASE mydb"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreatedbStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreatedbStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreatedbStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreatedbStmtWithOptions(t *testing.T) {
	sql := "CREATE DATABASE mydb WITH OWNER myuser"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreatedbStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreatedbStmt text = %q, want %q", got, sql)
	}
}

func TestLocDropdbStmt(t *testing.T) {
	sql := "DROP DATABASE mydb"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DropdbStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("DropdbStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("DropdbStmt text = %q, want %q", got, sql)
	}
}

func TestLocDropdbStmtIfExists(t *testing.T) {
	sql := "DROP DATABASE IF EXISTS mydb"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DropdbStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("DropdbStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterDatabaseStmt(t *testing.T) {
	sql := "ALTER DATABASE mydb CONNECTION LIMIT 10"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterDatabaseStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterDatabaseStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterDatabaseStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterDatabaseSetStmt(t *testing.T) {
	sql := "ALTER DATABASE mydb SET search_path TO public"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterDatabaseSetStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterDatabaseSetStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterDatabaseSetStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterDatabaseResetStmt(t *testing.T) {
	sql := "ALTER DATABASE mydb RESET search_path"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterDatabaseSetStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterDatabaseSetStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateSchemaStmt(t *testing.T) {
	sql := "CREATE SCHEMA myschema"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateSchemaStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreateSchemaStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateSchemaStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateSchemaIfNotExists(t *testing.T) {
	sql := "CREATE SCHEMA IF NOT EXISTS myschema"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateSchemaStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateSchemaStmt text = %q, want %q", got, sql)
	}
}

func TestLocCommentStmt(t *testing.T) {
	sql := "COMMENT ON TABLE t IS 'a comment'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CommentStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CommentStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CommentStmt text = %q, want %q", got, sql)
	}
}

func TestLocCommentOnColumn(t *testing.T) {
	sql := "COMMENT ON COLUMN t.c IS 'column comment'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CommentStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CommentStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateSeqStmt(t *testing.T) {
	sql := "CREATE SEQUENCE myseq START 1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateSeqStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreateSeqStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateSeqStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateSeqStmtIfNotExists(t *testing.T) {
	sql := "CREATE SEQUENCE IF NOT EXISTS myseq"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateSeqStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateSeqStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateDomainStmt(t *testing.T) {
	sql := "CREATE DOMAIN posint AS int CHECK (VALUE > 0)"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateDomainStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreateDomainStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateDomainStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateFunctionStmt(t *testing.T) {
	sql := "CREATE FUNCTION myfunc(int) RETURNS int AS $$ SELECT $1 $$ LANGUAGE sql"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateFunctionStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CreateFunctionStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateFunctionStmt text = %q, want %q", got, sql)
	}
}

func TestLocCreateFunctionStmtOrReplace(t *testing.T) {
	sql := "CREATE OR REPLACE FUNCTION myfunc() RETURNS void AS $$ SELECT 1 $$ LANGUAGE sql"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateFunctionStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CreateFunctionStmt text = %q, want %q", got, sql)
	}
}

func TestLocFunctionParameter(t *testing.T) {
	sql := "CREATE FUNCTION myfunc(x int, y text) RETURNS int AS $$ SELECT $1 $$ LANGUAGE sql"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateFunctionStmt)
	if stmt.Parameters == nil || len(stmt.Parameters.Items) < 2 {
		t.Fatal("expected at least 2 parameters")
	}
	// First parameter: "x int"
	p1 := stmt.Parameters.Items[0].(*nodes.FunctionParameter)
	if p1.Loc.Start == -1 || p1.Loc.End == -1 {
		t.Fatalf("FunctionParameter Loc not set: %+v", p1.Loc)
	}
	got1 := sql[p1.Loc.Start:p1.Loc.End]
	if got1 != "x int" {
		t.Errorf("param 1 text = %q, want %q", got1, "x int")
	}
	// Second parameter: "y text"
	p2 := stmt.Parameters.Items[1].(*nodes.FunctionParameter)
	got2 := sql[p2.Loc.Start:p2.Loc.End]
	if got2 != "y text" {
		t.Errorf("param 2 text = %q, want %q", got2, "y text")
	}
}

func TestLocReturnStmt(t *testing.T) {
	sql := "CREATE FUNCTION myfunc() RETURNS int RETURN 42"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateFunctionStmt)
	if stmt.SqlBody == nil {
		t.Fatal("expected SqlBody to be set")
	}
	ret := stmt.SqlBody.(*nodes.ReturnStmt)
	if ret.Loc.Start == -1 || ret.Loc.End == -1 {
		t.Fatalf("ReturnStmt Loc not set: %+v", ret.Loc)
	}
	got := sql[ret.Loc.Start:ret.Loc.End]
	want := "RETURN 42"
	if got != want {
		t.Errorf("ReturnStmt text = %q, want %q", got, want)
	}
}

func TestLocCreateTrigStmt(t *testing.T) {
	sql := "CREATE TRIGGER mytrig BEFORE INSERT ON t EXECUTE FUNCTION myfunc()"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateTrigStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateEventTrigStmt(t *testing.T) {
	sql := "CREATE EVENT TRIGGER myevt ON ddl_command_start EXECUTE FUNCTION myfunc()"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateEventTrigStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocTriggerTransition(t *testing.T) {
	sql := "CREATE TRIGGER mytrig AFTER INSERT ON t REFERENCING NEW TABLE AS newtab FOR EACH ROW EXECUTE FUNCTION myfunc()"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateTrigStmt)
	require.NotNil(t, stmt.TransitionRels)
	require.Len(t, stmt.TransitionRels.Items, 1)
	tt := stmt.TransitionRels.Items[0].(*nodes.TriggerTransition)
	got := sql[tt.Loc.Start:tt.Loc.End]
	assert.Equal(t, "NEW TABLE AS newtab", got)
}

func TestLocIndexStmt(t *testing.T) {
	sql := "CREATE INDEX myidx ON t (col)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.IndexStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocIndexElem(t *testing.T) {
	sql := "CREATE INDEX myidx ON t (col)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.IndexStmt)
	require.NotNil(t, stmt.IndexParams)
	require.Len(t, stmt.IndexParams.Items, 1)
	elem := stmt.IndexParams.Items[0].(*nodes.IndexElem)
	got := sql[elem.Loc.Start:elem.Loc.End]
	assert.Equal(t, "col", got)
}

func TestLocViewStmt(t *testing.T) {
	sql := "CREATE VIEW myview AS SELECT * FROM t"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ViewStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateTableAsStmt(t *testing.T) {
	sql := "CREATE TABLE t AS SELECT 1"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateTableAsStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocRefreshMatViewStmt(t *testing.T) {
	sql := "REFRESH MATERIALIZED VIEW myview"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.RefreshMatViewStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateStmt(t *testing.T) {
	sql := "CREATE TABLE t (a int, b text)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocExplainStmt(t *testing.T) {
	sql := "EXPLAIN SELECT 1"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ExplainStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("ExplainStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("ExplainStmt text = %q, want %q", got, sql)
	}
}

func TestLocCallStmt(t *testing.T) {
	sql := "CALL myproc()"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CallStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CallStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CallStmt text = %q, want %q", got, sql)
	}
}

func TestLocDoStmt(t *testing.T) {
	sql := "DO $$ BEGIN RAISE NOTICE 'hi'; END $$"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DoStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("DoStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("DoStmt text = %q, want %q", got, sql)
	}
}

func TestLocCheckPointStmt(t *testing.T) {
	sql := "CHECKPOINT"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CheckPointStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("CheckPointStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("CheckPointStmt text = %q, want %q", got, sql)
	}
}

func TestLocDiscardStmt(t *testing.T) {
	sql := "DISCARD ALL"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DiscardStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("DiscardStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("DiscardStmt text = %q, want %q", got, sql)
	}
}

func TestLocListenStmt(t *testing.T) {
	sql := "LISTEN mychannel"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ListenStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("ListenStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("ListenStmt text = %q, want %q", got, sql)
	}
}

func TestLocNotifyStmt(t *testing.T) {
	sql := "NOTIFY mychannel, 'payload'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.NotifyStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("NotifyStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("NotifyStmt text = %q, want %q", got, sql)
	}
}

func TestLocUnlistenStmt(t *testing.T) {
	sql := "UNLISTEN mychannel"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.UnlistenStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("UnlistenStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("UnlistenStmt text = %q, want %q", got, sql)
	}
}

func TestLocLoadStmt(t *testing.T) {
	sql := "LOAD 'mylib'"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.LoadStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("LoadStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("LoadStmt text = %q, want %q", got, sql)
	}
}

func TestLocReassignOwnedStmt(t *testing.T) {
	sql := "REASSIGN OWNED BY oldrole TO newrole"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ReassignOwnedStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("ReassignOwnedStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("ReassignOwnedStmt text = %q, want %q", got, sql)
	}
}

func TestLocDeclareCursorStmt(t *testing.T) {
	sql := "DECLARE mycur CURSOR FOR SELECT 1"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DeclareCursorStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocFetchStmt(t *testing.T) {
	sql := "FETCH NEXT FROM mycur"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.FetchStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocClosePortalStmt(t *testing.T) {
	sql := "CLOSE mycur"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ClosePortalStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocPrepareStmt(t *testing.T) {
	sql := "PREPARE myplan AS SELECT 1"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.PrepareStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocExecuteStmt(t *testing.T) {
	sql := "EXECUTE myplan"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ExecuteStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCopyStmt(t *testing.T) {
	sql := "COPY t FROM STDIN"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CopyStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocLockStmt(t *testing.T) {
	sql := "LOCK TABLE t IN ACCESS EXCLUSIVE MODE"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.LockStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocVacuumStmt(t *testing.T) {
	sql := "VACUUM t"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.VacuumStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocVacuumRelation(t *testing.T) {
	sql := "VACUUM t"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.VacuumStmt)
	require.NotNil(t, stmt.Rels)
	require.Len(t, stmt.Rels.Items, 1)
	rel := stmt.Rels.Items[0].(*nodes.VacuumRelation)
	got := sql[rel.Loc.Start:rel.Loc.End]
	assert.Equal(t, "t", got)
}

func TestLocClusterStmt(t *testing.T) {
	sql := "CLUSTER t USING myidx"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ClusterStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocReindexStmt(t *testing.T) {
	sql := "REINDEX TABLE t"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ReindexStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocVariableSetStmt(t *testing.T) {
	sql := "SET search_path TO public"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.VariableSetStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocVariableShowStmt(t *testing.T) {
	sql := "SHOW search_path"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.VariableShowStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterSystemStmt(t *testing.T) {
	sql := "ALTER SYSTEM SET max_connections = 200"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterSystemStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocConstraintsSetStmt(t *testing.T) {
	sql := "SET CONSTRAINTS ALL DEFERRED"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.ConstraintsSetStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocDropStmt(t *testing.T) {
	sql := "DROP TABLE t"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DropStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocDropOwnedStmt(t *testing.T) {
	sql := "DROP OWNED BY myrole"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DropOwnedStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocDropSubscriptionStmt(t *testing.T) {
	sql := "DROP SUBSCRIPTION mysub"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DropSubscriptionStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocDropTableSpaceStmt(t *testing.T) {
	sql := "DROP TABLESPACE mytbs"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DropTableSpaceStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocTruncateStmt(t *testing.T) {
	sql := "TRUNCATE t"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.TruncateStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}
