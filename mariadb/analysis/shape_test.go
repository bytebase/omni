package analysis

import "testing"

func TestStatementShape(t *testing.T) {
	same := [][]string{
		{
			"UPDATE t SET v = 'it''s' WHERE id = 1;",
			"UPDATE  t\n\tSET v='x' WHERE id=20.5;",
			"/* row 3 */ UPDATE t SET v = 3 -- done\nWHERE id = 3;",
		},
		{"UPDATE t SET v = 1 /*M!100100 WHERE id = 1 */", "UPDATE t SET v = 2 /*M!100100 WHERE id = 2 */"},
		{"UPDATE t SET v = 0x1F, w = X'1F', x = b'1'", "UPDATE t SET v = 7, w = '', x = 1e3"},
		// A carriage return does not end a line comment.
		{"UPDATE t SET v = 1 -- c\rWHERE id = 1", "UPDATE t SET v = 2"},
		{"UPDATE t SET v = 1 # c\rWHERE id = 1", "UPDATE t SET v = 2"},
	}
	different := [][2]string{
		{"UPDATE t SET v = 1 WHERE id = 1", "UPDATE t SET v = 1"},
		{"UPDATE T SET v = 1", "UPDATE t SET v = 1"},
		{"DELETE FROM t WHERE id IN (1)", "DELETE FROM t WHERE id IN (1, 2)"},
		{"UPDATE `t` `x` SET v = 1", "UPDATE `t``x` SET v = 1"},
		{"UPDATE t SET v = 1 WHERE id = @1", "UPDATE t SET v = 1 WHERE id = @2"},
		{`UPDATE t SET v = 1 WHERE "a" = 1`, `UPDATE t SET v = 1 WHERE "b" = 1`},
		{"UPDATE t SET v = v--1", "UPDATE t SET v = v"},
		{"UPDATE t SET v = 1 /*M!100100 + 1 */ WHERE id = 1", "UPDATE t SET v = 1 /*M!100100 + 1 WHERE id = 1 */"},
		{"UPDATE /*+ MAX_EXECUTION_TIME(1) */ t SET v = 1", "UPDATE /*+ MAX_EXECUTION_TIME(2) */ t SET v = 1"},
		{"UPDATE t SET v = 1 /*M!100100 WHERE id = 1 */", "UPDATE t SET v = 1 /*M!999999 WHERE id = 1 */"},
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
