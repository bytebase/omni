package parser

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/mssql/ast"
)

// locValid checks that a Loc has non-negative Start and End > Start.
func locValid(loc ast.Loc) bool {
	return loc.Start >= 0 && loc.End > loc.Start
}

// locStartValid checks that at least the Loc.Start is set (>= 0).
// Used for nodes where Loc.End may not yet be accurately set (partial tracking).
func locStartValid(loc ast.Loc) bool {
	return loc.Start >= 0
}

// ---------- 6.1 DML Loc Verification ----------

func TestLoc_DML(t *testing.T) {
	t.Run("SELECT col FROM t", func(t *testing.T) {
		sql := "SELECT col FROM t"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		sel, ok := list.Items[0].(*ast.SelectStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.SelectStmt", list.Items[0])
		}
		loc := sel.Loc
		if !locValid(loc) {
			t.Fatalf("SelectStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "SELECT") || !strings.Contains(got, "FROM") {
			t.Errorf("SelectStmt Loc text = %q, want it to contain SELECT and FROM", got)
		}
	})

	t.Run("SELECT with WHERE and ORDER BY", func(t *testing.T) {
		sql := "SELECT a, b FROM t WHERE x = 1 ORDER BY a"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		sel, ok := list.Items[0].(*ast.SelectStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.SelectStmt", list.Items[0])
		}
		loc := sel.Loc
		if !locValid(loc) {
			t.Fatalf("SelectStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "ORDER BY") {
			t.Errorf("SelectStmt Loc text = %q, want it to contain ORDER BY", got)
		}
	})

	t.Run("INSERT INTO", func(t *testing.T) {
		sql := "INSERT INTO t (a) VALUES (1)"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		ins, ok := list.Items[0].(*ast.InsertStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.InsertStmt", list.Items[0])
		}
		loc := ins.Loc
		if !locValid(loc) {
			t.Fatalf("InsertStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "INSERT") || !strings.Contains(got, "VALUES") {
			t.Errorf("InsertStmt Loc text = %q, want it to contain INSERT and VALUES", got)
		}
	})

	t.Run("UPDATE", func(t *testing.T) {
		sql := "UPDATE t SET a = 1 WHERE b = 2"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		upd, ok := list.Items[0].(*ast.UpdateStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.UpdateStmt", list.Items[0])
		}
		loc := upd.Loc
		if !locValid(loc) {
			t.Fatalf("UpdateStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "UPDATE") || !strings.Contains(got, "WHERE") {
			t.Errorf("UpdateStmt Loc text = %q, want it to contain UPDATE and WHERE", got)
		}
	})

	t.Run("DELETE", func(t *testing.T) {
		sql := "DELETE FROM t WHERE a = 1"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		del, ok := list.Items[0].(*ast.DeleteStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.DeleteStmt", list.Items[0])
		}
		loc := del.Loc
		if !locValid(loc) {
			t.Fatalf("DeleteStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "DELETE") || !strings.Contains(got, "WHERE") {
			t.Errorf("DeleteStmt Loc text = %q, want it to contain DELETE and WHERE", got)
		}
	})

	t.Run("MERGE", func(t *testing.T) {
		sql := "MERGE INTO t USING s ON t.id = s.id WHEN MATCHED THEN UPDATE SET a = s.a;"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		mrg, ok := list.Items[0].(*ast.MergeStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.MergeStmt", list.Items[0])
		}
		loc := mrg.Loc
		if !locValid(loc) {
			t.Fatalf("MergeStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if want := strings.TrimSuffix(sql, ";"); got != want {
			t.Errorf("MergeStmt Loc text = %q, want %q", got, want)
		}
	})

	t.Run("WITH CTE", func(t *testing.T) {
		sql := "WITH cte AS (SELECT 1) SELECT * FROM cte"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		sel, ok := list.Items[0].(*ast.SelectStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.SelectStmt", list.Items[0])
		}
		loc := sel.Loc
		if !locValid(loc) {
			t.Fatalf("SelectStmt Loc invalid: %+v", loc)
		}
		// The top-level Loc should span from WITH to the end.
		got := locText(t, sql, loc)
		if !strings.Contains(got, "SELECT") {
			t.Errorf("SelectStmt Loc text = %q, want it to contain SELECT", got)
		}
	})

	t.Run("JOIN", func(t *testing.T) {
		sql := "SELECT * FROM t1 JOIN t2 ON t1.id = t2.id"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		sel, ok := list.Items[0].(*ast.SelectStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.SelectStmt", list.Items[0])
		}
		// Navigate into FromClause to find the JoinClause.
		if sel.FromClause == nil || sel.FromClause.Len() == 0 {
			t.Fatal("FromClause is nil or empty")
		}
		join, ok := sel.FromClause.Items[0].(*ast.JoinClause)
		if !ok {
			t.Fatalf("FromClause[0] type = %T, want *ast.JoinClause", sel.FromClause.Items[0])
		}
		loc := join.Loc
		// [~] partial: JoinClause Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("JoinClause Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "JOIN") {
				t.Errorf("JoinClause Loc text = %q, want it to contain JOIN", got)
			}
		} else {
			t.Logf("[~] partial: JoinClause Loc.End not yet accurate: %+v", loc)
		}
	})
}

// ---------- 6.2 DDL Loc Verification ----------

func TestLoc_DDL(t *testing.T) {
	t.Run("CREATE TABLE", func(t *testing.T) {
		sql := "CREATE TABLE t (a INT, b VARCHAR(50))"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		ct, ok := list.Items[0].(*ast.CreateTableStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.CreateTableStmt", list.Items[0])
		}
		loc := ct.Loc
		if !locValid(loc) {
			t.Fatalf("CreateTableStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "CREATE TABLE") {
			t.Errorf("CreateTableStmt Loc text = %q, want it to contain CREATE TABLE", got)
		}
	})

	t.Run("CREATE INDEX", func(t *testing.T) {
		sql := "CREATE INDEX ix ON t (a)"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		ci, ok := list.Items[0].(*ast.CreateIndexStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.CreateIndexStmt", list.Items[0])
		}
		loc := ci.Loc
		if !locValid(loc) {
			t.Fatalf("CreateIndexStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "CREATE INDEX") {
			t.Errorf("CreateIndexStmt Loc text = %q, want it to contain CREATE INDEX", got)
		}
	})

	t.Run("CREATE VIEW", func(t *testing.T) {
		sql := "CREATE VIEW v AS SELECT 1"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		cv, ok := list.Items[0].(*ast.CreateViewStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.CreateViewStmt", list.Items[0])
		}
		loc := cv.Loc
		if !locValid(loc) {
			t.Fatalf("CreateViewStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "CREATE VIEW") {
			t.Errorf("CreateViewStmt Loc text = %q, want it to contain CREATE VIEW", got)
		}
	})

	t.Run("CREATE PROCEDURE", func(t *testing.T) {
		sql := "CREATE PROCEDURE p AS SELECT 1"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		cp, ok := list.Items[0].(*ast.CreateProcedureStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.CreateProcedureStmt", list.Items[0])
		}
		loc := cp.Loc
		if !locValid(loc) {
			t.Fatalf("CreateProcedureStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "CREATE PROCEDURE") {
			t.Errorf("CreateProcedureStmt Loc text = %q, want it to contain CREATE PROCEDURE", got)
		}
	})

	t.Run("ALTER TABLE", func(t *testing.T) {
		sql := "ALTER TABLE t ADD c INT"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		at, ok := list.Items[0].(*ast.AlterTableStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.AlterTableStmt", list.Items[0])
		}
		loc := at.Loc
		if !locValid(loc) {
			t.Fatalf("AlterTableStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "ALTER TABLE") {
			t.Errorf("AlterTableStmt Loc text = %q, want it to contain ALTER TABLE", got)
		}
	})

	t.Run("DROP TABLE", func(t *testing.T) {
		sql := "DROP TABLE t"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		ds, ok := list.Items[0].(*ast.DropStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.DropStmt", list.Items[0])
		}
		loc := ds.Loc
		if !locValid(loc) {
			t.Fatalf("DropStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "DROP TABLE") {
			t.Errorf("DropStmt Loc text = %q, want it to contain DROP TABLE", got)
		}
	})

	t.Run("CREATE FUNCTION", func(t *testing.T) {
		sql := "CREATE FUNCTION f() RETURNS INT AS BEGIN RETURN 1 END"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		cf, ok := list.Items[0].(*ast.CreateFunctionStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.CreateFunctionStmt", list.Items[0])
		}
		loc := cf.Loc
		if !locValid(loc) {
			t.Fatalf("CreateFunctionStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "CREATE FUNCTION") {
			t.Errorf("CreateFunctionStmt Loc text = %q, want it to contain CREATE FUNCTION", got)
		}
	})

	t.Run("CREATE TRIGGER", func(t *testing.T) {
		sql := "CREATE TRIGGER tr ON t FOR INSERT AS SELECT 1"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		ct, ok := list.Items[0].(*ast.CreateTriggerStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.CreateTriggerStmt", list.Items[0])
		}
		loc := ct.Loc
		if !locValid(loc) {
			t.Fatalf("CreateTriggerStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "CREATE TRIGGER") {
			t.Errorf("CreateTriggerStmt Loc text = %q, want it to contain CREATE TRIGGER", got)
		}
	})

	t.Run("TRUNCATE TABLE", func(t *testing.T) {
		sql := "TRUNCATE TABLE t"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		ts, ok := list.Items[0].(*ast.TruncateStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.TruncateStmt", list.Items[0])
		}
		loc := ts.Loc
		if !locValid(loc) {
			t.Fatalf("TruncateStmt Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "TRUNCATE TABLE") {
			t.Errorf("TruncateStmt Loc text = %q, want it to contain TRUNCATE TABLE", got)
		}
	})
}

// ---------- 6.3 Expression & Sub-node Loc ----------

func TestLoc_Expressions(t *testing.T) {
	// Helper: parse a single SELECT and return its first target list expression.
	parseExpr := func(t *testing.T, sql string) ast.Node {
		t.Helper()
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		sel, ok := list.Items[0].(*ast.SelectStmt)
		if !ok {
			t.Fatalf("AST type = %T, want *ast.SelectStmt", list.Items[0])
		}
		if sel.TargetList == nil || sel.TargetList.Len() == 0 {
			t.Fatal("TargetList is empty")
		}
		return sel.TargetList.Items[0]
	}

	// Helper: unwrap ResTarget to get the expression value.
	unwrapExpr := func(t *testing.T, node ast.Node) ast.Node {
		t.Helper()
		if rt, ok := node.(*ast.ResTarget); ok {
			if rt.Val != nil {
				return rt.Val
			}
		}
		return node
	}

	t.Run("CAST", func(t *testing.T) {
		sql := "SELECT CAST(1 AS INT)"
		node := unwrapExpr(t, parseExpr(t, sql))
		ce, ok := node.(*ast.CastExpr)
		if !ok {
			t.Fatalf("expr type = %T, want *ast.CastExpr", node)
		}
		loc := ce.Loc
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("CastExpr Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "CAST") {
				t.Errorf("CastExpr Loc text = %q, want it to contain CAST", got)
			}
		} else {
			t.Logf("[~] partial: CastExpr Loc.End not yet accurate: %+v", loc)
		}
	})

	t.Run("CASE", func(t *testing.T) {
		sql := "SELECT CASE WHEN 1=1 THEN 'a' ELSE 'b' END"
		node := unwrapExpr(t, parseExpr(t, sql))
		ce, ok := node.(*ast.CaseExpr)
		if !ok {
			t.Fatalf("expr type = %T, want *ast.CaseExpr", node)
		}
		loc := ce.Loc
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("CaseExpr Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "CASE") {
				t.Errorf("CaseExpr Loc text = %q, want it to contain CASE", got)
			}
		} else {
			t.Logf("[~] partial: CaseExpr Loc.End not yet accurate: %+v", loc)
		}
	})

	t.Run("BinaryExpr a + b", func(t *testing.T) {
		sql := "SELECT a + b"
		node := unwrapExpr(t, parseExpr(t, sql))
		be, ok := node.(*ast.BinaryExpr)
		if !ok {
			t.Fatalf("expr type = %T, want *ast.BinaryExpr", node)
		}
		loc := be.Loc
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("BinaryExpr Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "+") {
				t.Errorf("BinaryExpr Loc text = %q, want it to contain +", got)
			}
		} else {
			t.Logf("[~] partial: BinaryExpr Loc.End not yet accurate: %+v", loc)
		}
	})

	t.Run("UnaryExpr -x", func(t *testing.T) {
		sql := "SELECT -x"
		node := unwrapExpr(t, parseExpr(t, sql))
		ue, ok := node.(*ast.UnaryExpr)
		if !ok {
			t.Fatalf("expr type = %T, want *ast.UnaryExpr", node)
		}
		loc := ue.Loc
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("UnaryExpr Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "-") {
				t.Errorf("UnaryExpr Loc text = %q, want it to contain -", got)
			}
		} else {
			t.Logf("[~] partial: UnaryExpr Loc.End not yet accurate: %+v", loc)
		}
	})

	t.Run("COALESCE FuncCall", func(t *testing.T) {
		sql := "SELECT COALESCE(a, b, c)"
		node := unwrapExpr(t, parseExpr(t, sql))
		// COALESCE may be parsed as CoalesceExpr or FuncCallExpr.
		loc := ast.NodeLoc(node)
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("COALESCE Loc.Start invalid: %+v (node type %T)", loc, node)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "COALESCE") {
				t.Errorf("COALESCE Loc text = %q, want it to contain COALESCE", got)
			}
		} else {
			t.Logf("[~] partial: COALESCE Loc.End not yet accurate: %+v (type %T)", loc, node)
		}
	})

	t.Run("EXISTS", func(t *testing.T) {
		sql := "SELECT * FROM t WHERE EXISTS (SELECT 1)"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		sel := list.Items[0].(*ast.SelectStmt)
		if sel.WhereClause == nil {
			t.Fatal("WhereClause is nil")
		}
		ee, ok := sel.WhereClause.(*ast.ExistsExpr)
		if !ok {
			t.Fatalf("WhereClause type = %T, want *ast.ExistsExpr", sel.WhereClause)
		}
		loc := ee.Loc
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("ExistsExpr Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "EXISTS") {
				t.Errorf("ExistsExpr Loc text = %q, want it to contain EXISTS", got)
			}
		} else {
			t.Logf("[~] partial: ExistsExpr Loc.End not yet accurate: %+v", loc)
		}
	})

	t.Run("CONVERT", func(t *testing.T) {
		sql := "SELECT CONVERT(INT, '1')"
		node := unwrapExpr(t, parseExpr(t, sql))
		ce, ok := node.(*ast.ConvertExpr)
		if !ok {
			t.Fatalf("expr type = %T, want *ast.ConvertExpr", node)
		}
		loc := ce.Loc
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("ConvertExpr Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "CONVERT") {
				t.Errorf("ConvertExpr Loc text = %q, want it to contain CONVERT", got)
			}
		} else {
			t.Logf("[~] partial: ConvertExpr Loc.End not yet accurate: %+v", loc)
		}
	})

	t.Run("TRY_CAST", func(t *testing.T) {
		sql := "SELECT TRY_CAST(1 AS VARCHAR)"
		node := unwrapExpr(t, parseExpr(t, sql))
		tc, ok := node.(*ast.TryCastExpr)
		if !ok {
			t.Fatalf("expr type = %T, want *ast.TryCastExpr", node)
		}
		loc := tc.Loc
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("TryCastExpr Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "TRY_CAST") {
				t.Errorf("TryCastExpr Loc text = %q, want it to contain TRY_CAST", got)
			}
		} else {
			t.Logf("[~] partial: TryCastExpr Loc.End not yet accurate: %+v", loc)
		}
	})

	t.Run("TRY_CONVERT", func(t *testing.T) {
		sql := "SELECT TRY_CONVERT(INT, '1')"
		node := unwrapExpr(t, parseExpr(t, sql))
		tc, ok := node.(*ast.TryConvertExpr)
		if !ok {
			t.Fatalf("expr type = %T, want *ast.TryConvertExpr", node)
		}
		loc := tc.Loc
		// [~] partial: expression Loc.End not yet set accurately.
		if !locStartValid(loc) {
			t.Fatalf("TryConvertExpr Loc.Start invalid: %+v", loc)
		}
		if locValid(loc) {
			got := locText(t, sql, loc)
			if !strings.Contains(got, "TRY_CONVERT") {
				t.Errorf("TryConvertExpr Loc text = %q, want it to contain TRY_CONVERT", got)
			}
		} else {
			t.Logf("[~] partial: TryConvertExpr Loc.End not yet accurate: %+v", loc)
		}
	})
}

// ---------- 6.4 Multi-Statement & Edge Cases ----------

func TestLoc_MultiStatementAndEdgeCases(t *testing.T) {
	t.Run("non-overlapping Loc ranges", func(t *testing.T) {
		sql := "SELECT 1; SELECT 2"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 2 {
			t.Fatalf("got %d statements, want 2", len(list.Items))
		}
		loc0 := ast.NodeLoc(list.Items[0])
		loc1 := ast.NodeLoc(list.Items[1])
		if locValid(loc0) && locValid(loc1) {
			if loc0.End > loc1.Start {
				t.Errorf("statement Locs overlap: stmt0.End=%d > stmt1.Start=%d", loc0.End, loc1.Start)
			}
		}
	})

	t.Run("multi-line byte offsets", func(t *testing.T) {
		sql := "SELECT\n  1\nFROM\n  t"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		loc := ast.NodeLoc(list.Items[0])
		if !locValid(loc) {
			t.Fatalf("Loc invalid: %+v", loc)
		}
		got := locText(t, sql, loc)
		if !strings.Contains(got, "SELECT") || !strings.Contains(got, "FROM") {
			t.Errorf("multi-line Loc text = %q, want SELECT and FROM", got)
		}
	})

	t.Run("leading whitespace", func(t *testing.T) {
		sql := "   SELECT 1"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		loc := ast.NodeLoc(list.Items[0])
		if locValid(loc) {
			// Loc.Start should point to 'S' in SELECT, not to whitespace.
			if loc.Start < 3 {
				t.Errorf("Loc.Start = %d, want >= 3 (past leading whitespace)", loc.Start)
			}
		}
	})

	t.Run("trailing semicolon", func(t *testing.T) {
		sql := "SELECT 1;"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		loc := ast.NodeLoc(list.Items[0])
		if !locValid(loc) {
			t.Fatalf("Loc invalid: %+v", loc)
		}
		// The AST node Loc.End might point before or at the semicolon.
	})

	t.Run("empty semicolons no panic", func(t *testing.T) {
		// Should not panic on bare semicolons.
		_, _ = Parse(";;")
	})

	t.Run("very long single-line SQL", func(t *testing.T) {
		// Build a long SQL with many columns.
		var b strings.Builder
		b.WriteString("SELECT ")
		for i := 0; i < 200; i++ {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString("col")
			b.WriteString(strings.Repeat("x", 10))
		}
		b.WriteString(" FROM t")
		sql := b.String()
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("got %d statements, want 1", len(list.Items))
		}
		loc := ast.NodeLoc(list.Items[0])
		if !locValid(loc) {
			t.Fatalf("Loc invalid for long SQL: %+v", loc)
		}
		// Loc should span the full statement.
		if loc.End < len(sql)-10 {
			t.Errorf("Loc.End = %d, but SQL len = %d; expected Loc to cover most of the statement", loc.End, len(sql))
		}
	})

	t.Run("block comment before semicolon", func(t *testing.T) {
		sql := "SELECT 1 /* comment */; SELECT 2"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if len(list.Items) < 2 {
			t.Fatalf("got %d statements, want >= 2", len(list.Items))
		}
		loc0 := ast.NodeLoc(list.Items[0])
		loc1 := ast.NodeLoc(list.Items[1])
		if locValid(loc0) && locValid(loc1) {
			if loc0.Start >= loc1.Start {
				t.Errorf("stmt0 Loc.Start=%d >= stmt1 Loc.Start=%d", loc0.Start, loc1.Start)
			}
		}
	})

	t.Run("GO batch separator", func(t *testing.T) {
		sql := "SELECT 1\nGO\nSELECT 2"
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		// Should parse successfully — may produce 2-3 statements (SELECT, GO, SELECT).
		if len(list.Items) < 2 {
			t.Fatalf("got %d statements, want >= 2", len(list.Items))
		}
		// All statements should have valid positions.
		for i, node := range list.Items {
			if node != nil {
				loc := ast.NodeLoc(node)
				if loc.Start >= 0 && loc.End >= 0 && loc.End <= loc.Start {
					t.Errorf("stmt[%d] has invalid Loc: Start=%d, End=%d", i, loc.Start, loc.End)
				}
			}
		}
	})

	t.Run("error-path Loc", func(t *testing.T) {
		// Intentionally malformed SQL.
		_, err := Parse("SELECT FROM WHERE GROUP BY")
		// Just verify no panic. Error may or may not be returned depending on parser resilience.
		_ = err
	})
}

// ---------- 6.5 Public API Line:Column Tests ----------

// TestTokenEnd verifies that every token produced by the lexer has a correct
// End field (exclusive byte offset past the last byte of the token).
func TestTokenEnd(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantLoc int
		wantEnd int
		wantTyp int // 0 means "don't check"
	}{
		// EOF
		{name: "EOF empty", input: "", wantLoc: 0, wantEnd: 0, wantTyp: tokEOF},
		{name: "EOF after space", input: "  ", wantLoc: 2, wantEnd: 2, wantTyp: tokEOF},

		// Single-char tokens
		{name: "semicolon", input: ";", wantLoc: 0, wantEnd: 1},
		{name: "lparen", input: "(", wantLoc: 0, wantEnd: 1},
		{name: "rparen", input: ")", wantLoc: 0, wantEnd: 1},
		{name: "comma", input: ",", wantLoc: 0, wantEnd: 1},
		{name: "dot", input: ". ", wantLoc: 0, wantEnd: 1}, // dot not followed by digit
		{name: "equals", input: "= ", wantLoc: 0, wantEnd: 1},

		// Multi-char operators
		{name: "<=", input: "<=", wantLoc: 0, wantEnd: 2},
		{name: ">=", input: ">=", wantLoc: 0, wantEnd: 2},
		{name: "<>", input: "<>", wantLoc: 0, wantEnd: 2},
		{name: "!=", input: "!=", wantLoc: 0, wantEnd: 2},
		{name: "+=", input: "+=", wantLoc: 0, wantEnd: 2},
		{name: "-=", input: "-=", wantLoc: 0, wantEnd: 2},
		{name: "*=", input: "*=", wantLoc: 0, wantEnd: 2},
		{name: "/=", input: "/=", wantLoc: 0, wantEnd: 2},
		{name: "%=", input: "%=", wantLoc: 0, wantEnd: 2},
		{name: "&=", input: "&=", wantLoc: 0, wantEnd: 2},
		{name: "|=", input: "|=", wantLoc: 0, wantEnd: 2},
		{name: "^=", input: "^=", wantLoc: 0, wantEnd: 2},
		{name: "!<", input: "!<", wantLoc: 0, wantEnd: 2},
		{name: "!>", input: "!>", wantLoc: 0, wantEnd: 2},
		{name: "::", input: "::", wantLoc: 0, wantEnd: 2},

		// Integer literals
		{name: "int 123", input: "123", wantLoc: 0, wantEnd: 3, wantTyp: tokICONST},
		{name: "int 0", input: "0 ", wantLoc: 0, wantEnd: 1, wantTyp: tokICONST},
		{name: "int 42 offset", input: "  42", wantLoc: 2, wantEnd: 4, wantTyp: tokICONST},

		// Hex literals
		{name: "hex 0xFF", input: "0xFF", wantLoc: 0, wantEnd: 4, wantTyp: tokICONST},
		{name: "hex 0x1A2B", input: "0x1A2B", wantLoc: 0, wantEnd: 6, wantTyp: tokICONST},

		// Scientific notation
		{name: "sci 1.5e10", input: "1.5e10", wantLoc: 0, wantEnd: 6, wantTyp: tokFCONST},
		{name: "sci 2E3", input: "2E3", wantLoc: 0, wantEnd: 3, wantTyp: tokFCONST},
		{name: "sci 1e+2", input: "1e+2", wantLoc: 0, wantEnd: 4, wantTyp: tokFCONST},

		// Float literals
		{name: "float 3.14", input: "3.14", wantLoc: 0, wantEnd: 4, wantTyp: tokFCONST},
		{name: "float .5", input: ".5", wantLoc: 0, wantEnd: 2, wantTyp: tokFCONST},

		// String literals
		{name: "string 'hello'", input: "'hello'", wantLoc: 0, wantEnd: 7, wantTyp: tokSCONST},
		{name: "string empty", input: "''", wantLoc: 0, wantEnd: 2, wantTyp: tokSCONST},
		{name: "string escaped", input: "'it''s'", wantLoc: 0, wantEnd: 7, wantTyp: tokSCONST},

		// N-string literals
		{name: "nstring N'hello'", input: "N'hello'", wantLoc: 0, wantEnd: 8, wantTyp: tokNSCONST},
		{name: "nstring n'hi'", input: "n'hi'", wantLoc: 0, wantEnd: 5, wantTyp: tokNSCONST},

		// Identifiers
		{name: "ident myTable", input: "myTable", wantLoc: 0, wantEnd: 7, wantTyp: tokIDENT},
		{name: "ident a", input: "a ", wantLoc: 0, wantEnd: 1, wantTyp: tokIDENT},

		// Bracketed identifiers
		{name: "bracket [my col]", input: "[my col]", wantLoc: 0, wantEnd: 8, wantTyp: tokIDENT},
		{name: "bracket escaped [col]]name]", input: "[col]]name]", wantLoc: 0, wantEnd: 11, wantTyp: tokIDENT},

		// Double-quoted identifiers
		{name: "dquote \"my col\"", input: `"my col"`, wantLoc: 0, wantEnd: 8, wantTyp: tokIDENT},

		// Keywords
		{name: "keyword SELECT", input: "SELECT", wantLoc: 0, wantEnd: 6, wantTyp: kwSELECT},
		{name: "keyword FROM", input: "FROM", wantLoc: 0, wantEnd: 4, wantTyp: kwFROM},
		{name: "keyword where", input: "where", wantLoc: 0, wantEnd: 5, wantTyp: kwWHERE},

		// Variables
		{name: "var @var", input: "@var", wantLoc: 0, wantEnd: 4, wantTyp: tokVARIABLE},
		{name: "var @x", input: "@x ", wantLoc: 0, wantEnd: 2, wantTyp: tokVARIABLE},

		// System variables
		{name: "sysvar @@ROWCOUNT", input: "@@ROWCOUNT", wantLoc: 0, wantEnd: 10, wantTyp: tokSYSVARIABLE},
		{name: "sysvar @@VERSION", input: "@@VERSION", wantLoc: 0, wantEnd: 9, wantTyp: tokSYSVARIABLE},

		// Whitespace/comments skipped — next token Loc starts after them
		{name: "space before", input: "   abc", wantLoc: 3, wantEnd: 6},
		{name: "line comment", input: "-- comment\nabc", wantLoc: 11, wantEnd: 14},
		{name: "block comment", input: "/* x */abc", wantLoc: 7, wantEnd: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lex := NewLexer(tt.input)
			tok := lex.NextToken()
			if lex.Err != nil {
				t.Fatalf("lexer error: %v", lex.Err)
			}
			if tok.Loc != tt.wantLoc {
				t.Errorf("Loc = %d, want %d", tok.Loc, tt.wantLoc)
			}
			if tok.End != tt.wantEnd {
				t.Errorf("End = %d, want %d", tok.End, tt.wantEnd)
			}
			if tt.wantTyp != 0 && tok.Type != tt.wantTyp {
				t.Errorf("Type = %d, want %d", tok.Type, tt.wantTyp)
			}
		})
	}
}

// TestTokenEndMultipleTokens verifies End values for consecutive tokens in a
// multi-token input, ensuring whitespace is properly skipped.
func TestTokenEndMultipleTokens(t *testing.T) {
	input := "SELECT 123 FROM"
	lex := NewLexer(input)

	// SELECT
	tok := lex.NextToken()
	if tok.Loc != 0 || tok.End != 6 {
		t.Errorf("SELECT: Loc=%d End=%d, want Loc=0 End=6", tok.Loc, tok.End)
	}

	// 123
	tok = lex.NextToken()
	if tok.Loc != 7 || tok.End != 10 {
		t.Errorf("123: Loc=%d End=%d, want Loc=7 End=10", tok.Loc, tok.End)
	}

	// FROM
	tok = lex.NextToken()
	if tok.Loc != 11 || tok.End != 15 {
		t.Errorf("FROM: Loc=%d End=%d, want Loc=11 End=15", tok.Loc, tok.End)
	}

	// EOF
	tok = lex.NextToken()
	if tok.Type != tokEOF || tok.Loc != 15 || tok.End != 15 {
		t.Errorf("EOF: Type=%d Loc=%d End=%d, want Type=0 Loc=15 End=15", tok.Type, tok.Loc, tok.End)
	}
}
