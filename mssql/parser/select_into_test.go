package parser

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/mssql/ast"
)

// TestSelectIdentity holds the node of IDENTITY(...) in a SELECT ... INTO:
// its type, its two values and the column it names. What SQL Server takes is
// suite:select-identity of compat.tsv.
func TestSelectIdentity(t *testing.T) {
	for _, tc := range []struct {
		item, name, function, dataType, seed, increment string
	}{
		{"IDENTITY(INT, 1, 1) AS b", "b", "IDENTITY(INT, 1, 1)", "INT", "1", "1"},
		{"IDENTITY(INT) b", "b", "IDENTITY(INT)", "INT", "", ""},
		{"b = identity (DECIMAL(38, 0), -5, + 2)", "b", "identity (DECIMAL(38, 0), -5, + 2)", "DECIMAL(38, 0)", "-5", "+ 2"},
		{"'b' = IDENTITY([int], 1, 1)", "b", "IDENTITY([int], 1, 1)", "[int]", "1", "1"},
		{"IDENTITY(b, 1, 1) 'c d'", "c d", "IDENTITY(b, 1, 1)", "b", "1", "1"},
	} {
		sql := "SELECT a, " + tc.item + " INTO c FROM a"
		stmt := ParseAndCheck(t, sql).Items[0].(*ast.SelectStmt)
		target := stmt.TargetList.Items[1].(*ast.ResTarget)
		n, ok := target.Val.(*ast.IdentityExpr)
		if !ok {
			t.Errorf("%s: the item is a %T", sql, target.Val)
			continue
		}
		var seed, increment string
		if n.Seed != nil {
			seed = nodeSource(sql, n.Seed)
		}
		if n.Increment != nil {
			increment = nodeSource(sql, n.Increment)
		}
		if target.Name != tc.name || nodeSource(sql, target) != tc.item || nodeSource(sql, n) != tc.function ||
			nodeSource(sql, n.DataType) != tc.dataType || seed != tc.seed || increment != tc.increment {
			t.Errorf("%s: name %q, item %q, function %q, type %q, seed %q, increment %q", sql, target.Name,
				nodeSource(sql, target), nodeSource(sql, n), nodeSource(sql, n.DataType), seed, increment)
		}
	}
}

// TestSelectIntoFilegroup holds what ON after INTO's table names.
func TestSelectIntoFilegroup(t *testing.T) {
	for _, tc := range []struct{ clause, filegroup string }{
		{"INTO dbo.c", ""},
		{"INTO c ON [PRIMARY]", "PRIMARY"},
		{`INTO #c ON "default"`, "default"},
		{"INTO c ON 'fg'", "fg"},
		{"INTO c ON ps(b)", "ps(b)"},
	} {
		sql := "SELECT 1 AS b " + tc.clause + " FROM a UNION SELECT 2"
		stmt := ParseAndCheck(t, sql).Items[0].(*ast.SelectStmt).Larg
		if stmt.IntoTable == nil || stmt.IntoFilegroup != tc.filegroup || stmt.FromClause == nil {
			t.Errorf("%s: INTO %+v ON %q, FROM %+v", sql, stmt.IntoTable, stmt.IntoFilegroup, stmt.FromClause)
		}
	}
}

// TestSelectIntoRefusals holds the refusals of INTO and of IDENTITY(...) that
// SQL Server gives a number of their own, and where each points (measured).
func TestSelectIntoRefusals(t *testing.T) {
	for _, tc := range []struct {
		sql      string
		code     int
		position int
	}{
		{"SELECT a, IDENTITY(INT, 1, 1) AS b FROM a", 177, 10},
		{"SELECT IDENTITY(INT, 1, 1) AS b INTO c FROM a UNION ALL SELECT 1", 1057, 7},
		{"SELECT 1 AS b UNION ALL SELECT IDENTITY(INT, 1, 1) AS b INTO c FROM a", 1057, 31},
		{"SELECT IDENTITY(DECIMAL(1, 2), 1, 1) AS b INTO c FROM a", 183, 16},
		{"SELECT IDENTITY(INT, 1, 1) AS '' INTO c FROM a", 1038, 30},
		{"SELECT IDENTITY(INT, 1, 1) INTO c FROM a", 0, 27},
		{"SELECT (SELECT IDENTITY(INT, 1, 1) AS b) AS c INTO d", 0, 15},
		{"SELECT 1 + IDENTITY(INT, 1, 1) AS b INTO c", 0, 11},
		{"SELECT (SELECT 1 AS b INTO c)", 156, 22},
		{"CREATE VIEW b AS SELECT 1 AS b INTO c", 156, 31},
		{"INSERT INTO a SELECT 1 AS b INTO c", 156, 28},
		{"SELECT 1 AS b INTO e.d.dbo.c", 117, 19},
		{"DECLARE @b INT; SELECT @b = 1 INTO c", 194, 30},
		{"SELECT 1 AS b INTO c UNION ALL SELECT 2 FOR XML PATH", 6819, 40},
		{"SELECT 1 AS b INTO c FOR JSON PATH", 13602, 21},
		{"SELECT 1 AS b INTO c FOR BROWSE", 171, 21},
	} {
		_, err := Parse(tc.sql)
		var perr *ParseError
		if !errors.As(err, &perr) {
			t.Errorf("Parse(%q) = %v, want a ParseError", tc.sql, err)
			continue
		}
		if perr.Code != tc.code || perr.Position != tc.position {
			t.Errorf("Parse(%q): code %d at %d, want %d at %d", tc.sql, perr.Code, perr.Position, tc.code, tc.position)
		}
	}
}
