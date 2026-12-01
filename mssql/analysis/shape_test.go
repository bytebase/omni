package analysis

import "testing"

func TestStatementShape(t *testing.T) {
	same := [][]string{
		{
			"UPDATE t SET v = 'it''s' WHERE id = 1;",
			"UPDATE  t\n\tSET v='x' WHERE id=20.5;",
			"/* row 3 */ UPDATE t SET v = 3 -- done\nWHERE id = 3;",
		},
		{"UPDATE t SET v = N'a', w = $1.5", "UPDATE t SET v = 'b', w = 2"},
	}
	different := [][2]string{
		{"UPDATE t SET v = 1 WHERE id = 1", "UPDATE t SET v = 1"},
		{"UPDATE T SET v = 1", "UPDATE t SET v = 1"},
		{"DELETE FROM t WHERE id IN (1)", "DELETE FROM t WHERE id IN (1, 2)"},
		{`UPDATE "t" "x" SET v = 1`, `UPDATE "t""x" SET v = 1`},
		// A carriage return ends a line comment.
		{"UPDATE t SET v = 1 -- c\rWHERE id = 1", "UPDATE t SET v = 1"},
		{"UPDATE [t] [x] SET v = 1", "UPDATE [t]]x] SET v = 1"},
		{"UPDATE t SET v = 1 WHERE id = @1", "UPDATE t SET v = 1 WHERE id = @2"},
		{"UPDATE t SET v = 1 OPTION (MAXDOP 1)", "UPDATE t SET v = 1"},
	}
	for _, group := range same {
		for _, statement := range group[1:] {
			if got, want := statementShape(statement), statementShape(group[0]); got != want {
				t.Errorf("statementShape(%q) = %q, want %q, the shape of %q", statement, got, want, group[0])
			}
		}
	}
	for _, pair := range different {
		if shape := statementShape(pair[0]); shape == statementShape(pair[1]) {
			t.Errorf("%q and %q share the shape %q", pair[0], pair[1], shape)
		}
	}
	if unterminated := "UPDATE t SET v = 'x"; statementShape(unterminated) != unterminated {
		t.Errorf("statementShape(%q) = %q, want the statement itself", unterminated, statementShape(unterminated))
	}
}
