package catalog

import (
	"strings"
	"testing"
)

// TestNameLengths checks the errors for names that run past 64 characters, 1103
// for a table's and 1059 for the others. All but the last two are cases of the
// DDL corpus (testdata/exec), whose releases answer them alike.
func TestNameLengths(t *testing.T) {
	long, max := strings.Repeat("x", 65), strings.Repeat("x", 64)
	for _, tc := range []struct {
		sql  string
		code int
	}{
		{"CREATE TABLE " + max + " (a INT)", 0},
		{"CREATE TABLE " + long + " (a INT)", 1103},
		{"CREATE TABLE " + long + " LIKE t", 1103},
		{"CREATE SEQUENCE " + long, 1103},
		{"RENAME TABLE t TO " + long, 1103},

		{"ALTER TABLE t ADD COLUMN " + long + " INT", ErrTooLongIdent},
		{"ALTER TABLE t ADD CONSTRAINT " + long + " PRIMARY KEY (a)", ErrTooLongIdent},
		{"ALTER TABLE t ADD CONSTRAINT " + long + " UNIQUE (a)", ErrTooLongIdent},
		{"ALTER TABLE t ADD CONSTRAINT u UNIQUE KEY " + long + " (a)", ErrTooLongIdent},
		{"ALTER TABLE t ADD CONSTRAINT " + max + " UNIQUE (a)", 0},
		{"ALTER TABLE t ADD CONSTRAINT " + long + " CHECK (a > 0)", ErrTooLongIdent},
		{"ALTER TABLE t ADD CONSTRAINT " + long + " FOREIGN KEY (b) REFERENCES p (a)", ErrTooLongIdent},
		{"ALTER TABLE t ADD FOREIGN KEY " + long + " (b) REFERENCES p (a)", ErrTooLongIdent},
		// The name after FOREIGN KEY is not used beside a CONSTRAINT name (11.8.9).
		{"ALTER TABLE t ADD CONSTRAINT fk FOREIGN KEY " + long + " (b) REFERENCES p (a)", 0},
	} {
		c := setupWithDB(t)
		mustExec(t, c, "CREATE TABLE p (a INT PRIMARY KEY)")
		mustExec(t, c, "CREATE TABLE t (a INT, b INT)")
		if got := execCode(t, c, tc.sql); got != tc.code {
			t.Errorf("%.90s: got %d, want %d", tc.sql, got, tc.code)
		}
	}
}
