package analysis

import "testing"

func TestStatementShape(t *testing.T) {
	for _, tc := range []struct {
		name        string
		statements  []string
		mysqlFamily bool
		want        string
	}{
		{
			name: "literals and spacing",
			statements: []string{
				"UPDATE t SET v = 'it''s' WHERE id = 1;",
				"UPDATE t SET v='x' WHERE id=20.5;",
				"UPDATE  t\n\tSET v = 'C:\\'  WHERE id = 3;",
			},
			want: "UPDATE t SET v=? WHERE id=?;",
		},
		{
			name: "MySQL family backslash escapes",
			statements: []string{
				"UPDATE t SET v = 'it\\'s' WHERE id = 1;",
				"UPDATE t SET v = 'C:\\\\' WHERE id = 2;",
			},
			mysqlFamily: true,
			want:        "UPDATE t SET v=? WHERE id=?;",
		},
		{
			name: "PostgreSQL escape strings",
			statements: []string{
				"UPDATE t SET v = E'it\\'s' WHERE id = 1;",
				"UPDATE t SET v = E'x' WHERE id = 2;",
			},
			want: "UPDATE t SET v=E? WHERE id=?;",
		},
		{
			name: "CockroachDB byte strings",
			statements: []string{
				"UPDATE t SET v = b'it\\'s' WHERE id = 1;",
				"UPDATE t SET v = b'x' WHERE id = 2;",
			},
			want: "UPDATE t SET v=b? WHERE id=?;",
		},
		{
			name: "ordinary comments",
			statements: []string{
				"-- row 1\nUPDATE t SET v = 1 WHERE id = 1;",
				"/* row 2 */ UPDATE t SET v = 2 /* it's */ WHERE id = 2; -- done",
				"UPDATE/**/t SET v = 3 WHERE id = 3;",
			},
			want: "UPDATE t SET v=? WHERE id=?;",
		},
		{
			name: "MySQL family # comments",
			statements: []string{
				"# row 1\nUPDATE t SET v = 1 WHERE id = 1;",
				"UPDATE t SET v = 2 WHERE id = 2; # row 2",
			},
			mysqlFamily: true,
			want:        "UPDATE t SET v=? WHERE id=?;",
		},
		{
			name: "MySQL family -- without whitespace is not a comment",
			statements: []string{
				"UPDATE t SET c = c--1 WHERE id = 1;",
				"UPDATE t SET c = c--2 WHERE id = 20;",
			},
			mysqlFamily: true,
			want:        "UPDATE t SET c=c--? WHERE id=?;",
		},
		{
			name: "lists of literals",
			statements: []string{
				"DELETE FROM t WHERE id IN (1, 2, 3)",
				"DELETE FROM t WHERE id IN ('a', 'b', 'c')",
			},
			want: "DELETE FROM t WHERE id IN(?,?,?)",
		},
		{
			name:       "numbers",
			statements: []string{"UPDATE t1 SET c2 = 0x1F WHERE t1.c3 > 1e3", "UPDATE t1 SET c2 = 7 WHERE t1.c3 > 1.5e-3", "UPDATE t1 SET c2 = 0B1010 WHERE t1.c3 > 0o17", "UPDATE t1 SET c2 = 0xFF_FF WHERE t1.c3 > 1_000.5"},
			want:       "UPDATE t1 SET c2=? WHERE t1.c3>?",
		},
		{
			name:       "leading-dot decimals",
			statements: []string{"UPDATE t SET v = .1 WHERE id > .5", "UPDATE t SET v = .10 WHERE id > .75e2"},
			want:       "UPDATE t SET v=.? WHERE id>.?",
		},
		{
			name:        "MySQL family numbers",
			statements:  []string{"UPDATE t1 SET c2 = 0x1F WHERE t1.c3 > 1e3", "UPDATE t1 SET c2 = 0b101 WHERE t1.c3 > 7"},
			mysqlFamily: true,
			want:        "UPDATE t1 SET c2=? WHERE t1.c3>?",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, statement := range tc.statements {
				if got := StatementShape(statement, tc.mysqlFamily); got != tc.want {
					t.Errorf("StatementShape(%q) = %q, want %q", statement, got, tc.want)
				}
			}
		})
	}

	t.Run("statements that differ beyond literals keep separate shapes", func(t *testing.T) {
		for _, pair := range [][2]string{
			{`UPDATE "Orders" SET v = 1`, `UPDATE "orders" SET v = 1`},
			{`UPDATE "2024_orders" SET v = 1`, `UPDATE "2025_orders" SET v = 1`},
			{"UPDATE `Orders` SET v = 1", "UPDATE `orders` SET v = 1"},
			{"UPDATE Orders SET v = 1", "UPDATE orders SET v = 1"},
			{"UPDATE [2024_orders] SET v = 1", "UPDATE [2025_orders] SET v = 1"},
			{"UPDATE [1] SET v = 1", "UPDATE [2] SET v = 1"},
			{"UPDATE [t]]1] SET v = 1", "UPDATE [t]]2] SET v = 1"},
			{"UPDATE 2024_orders SET v = 1", "UPDATE 2025_orders SET v = 1"},
			{"DELETE FROM t WHERE id IN (1)", "DELETE FROM t WHERE id IN (1, 2)"},
			{"UPDATE t SET v = 1 /*!80000 WHERE id = 1 */", "UPDATE t SET v = 1"},
			{"UPDATE /*+ CARDINALITY(t 1) */ t SET v = 1", "UPDATE /*+ CARDINALITY(t 1000000) */ t SET v = 1"},
			{"UPDATE t SET v = 1 /*!80000 WHERE id = 1 */", "UPDATE t SET v = 1 /*!99999 WHERE id = 1 */"},
			{"UPDATE t SET v = 1 /*M!100100 WHERE id = 1 */", "UPDATE t SET v = 1 /*M!999999 WHERE id = 1 */"},
			{"UPDATE t SET v = 1 /*T![feature] WHERE id = 1 */", "UPDATE t SET v = 1"},
			{"UPDATE --+ INDEX(t i1)\nt SET v = 1", "UPDATE --+ INDEX(t i2)\nt SET v = 1"},
			{"UPDATE /*+ CARDINALITY(t 1000000) */ t SET v = 1", "UPDATE t SET v = 1"},
			{"UPDATE [t--x] SET v = 1 WHERE id = 1", "UPDATE [t--x] SET v = 1"},
			{"UPDATE t SET v = $$--$$ WHERE id = 1", "UPDATE t SET v = $$--$$"},
			{"UPDATE t SET v = 1 -- don't\nWHERE id = 1", "UPDATE t SET v = 1 -- don't\n"},
			{"UPDATE t SET v = v - -1 WHERE flag", "UPDATE t SET v = v --? WHERE flag"},
			{"UPDATE t SET v = 1 -- x\nWHERE id = 1", "UPDATE t SET v = 1 -- x WHERE id=?"},
			{"UPDATE t SET note = q'{it's}' WHERE id = 1 -- don't", "UPDATE t SET note = q'{it's}' WHERE id > 0 -- don't"},
			{"UPDATE t SET v = 1 /* a /* b */ it's */ WHERE id = 1 -- don't", "UPDATE t SET v = 1 /* a /* b */ it's */ WHERE id > 0 -- don't"},
			{"UPDATE t SET a = ARRAY[']'] WHERE id = 1 AND note <> 'a--b'", "UPDATE t SET a = ARRAY[']'] WHERE true AND note <> 'a--b'"},
			// The quote never closes, so each statement keeps its own shape.
			{"UPDATE t SET v = $$it's$$ WHERE id = 1", "UPDATE t SET v = $$it's$$"},
		} {
			requireShapes(t, false, pair[0], pair[1], false)
			requireShapes(t, false, pair[0], pair[1], true)
		}
		// On MySQL, a word such as 0X1F, 0o17, or 1_000 is an identifier.
		for _, pair := range [][2]string{{"UPDATE t SET v = 0X1F", "UPDATE t SET v = 0X20"}, {"UPDATE t SET v = 0o17", "UPDATE t SET v = 0o20"}, {"UPDATE t SET v = 1_000", "UPDATE t SET v = 1_001"}} {
			requireShapes(t, false, pair[0], pair[1], true)
		}
		// -- starts a comment on PostgreSQL, but on MySQL only before whitespace.
		requireShapes(t, true, "UPDATE t SET v = v--1 WHERE id = 1", "UPDATE t SET v = v", false)
		requireShapes(t, false, "UPDATE t SET v = v--1 WHERE id = 1", "UPDATE t SET v = v", true)
		requireShapes(t, false, "UPDATE t SET v = 'it\\'s' WHERE id = 1", "UPDATE t SET v = 'it\\'s'", true)
		requireShapes(t, false, `UPDATE t SET v = "a\"b" WHERE id = 1`, `UPDATE t SET v = "a\"b"`, true)
		requireShapes(t, false, "UPDATE t SET v = 1 # x\nWHERE id = 1", "UPDATE t SET v = 1 # x WHERE id=?", true)
		requireShapes(t, false, "UPDATE t SET note = $$it's$$ WHERE id = 1 -- don't", "UPDATE t SET note = $$it's$$ WHERE id > 0 -- don't", false)
		requireShapes(t, false, "UPDATE t SET note = $x$it's$x$ WHERE id = 1 -- don't", "UPDATE t SET note = $x$it's$x$ WHERE id > 0 -- don't", false)
	})
}

// requireShapes fails unless a and b share a shape exactly when same holds.
func requireShapes(t *testing.T, same bool, a, b string, mysqlFamily bool) {
	t.Helper()
	if (StatementShape(a, mysqlFamily) == StatementShape(b, mysqlFamily)) != same {
		t.Errorf("StatementShape(%q) and StatementShape(%q) with mysqlFamily %v: same shape = %v, want %v", a, b, mysqlFamily, !same, same)
	}
}
