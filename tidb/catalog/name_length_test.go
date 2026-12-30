package catalog

import (
	"strings"
	"testing"
)

// TestNameLengths checks which names TiDB holds to 64 characters. Each row is a
// case of the DDL corpus (testdata/exec), whose five releases answer it alike.
func TestNameLengths(t *testing.T) {
	long, max := strings.Repeat("x", 65), strings.Repeat("x", 64)
	for _, tc := range []struct {
		sql  string
		code int
	}{
		{"CREATE DATABASE " + max, 0},
		{"CREATE DATABASE " + long, ErrTooLongIdent},
		{"CREATE TABLE " + max + " (a INT)", 0},
		{"CREATE TABLE " + long + " (a INT)", ErrTooLongIdent},
		{"CREATE TABLE " + strings.Repeat("é", 64) + " (a INT)", 0},
		{"CREATE TABLE " + long + " LIKE t", ErrTooLongIdent},
		{"CREATE TEMPORARY TABLE " + long + " (a INT)", ErrTooLongIdent},
		{"CREATE TEMPORARY TABLE " + long + " LIKE t", 0},
		{"RENAME TABLE t TO " + long, ErrTooLongIdent},
		{"ALTER TABLE t RENAME TO " + long, ErrTooLongIdent},
		{"CREATE SEQUENCE " + long, ErrTooLongIdent},
		{"CREATE VIEW " + long + " AS SELECT 1 AS x", ErrTooLongIdent},
		{"CREATE VIEW v (" + long + ") AS SELECT a FROM t", ErrTooLongIdent},

		{"CREATE TABLE n (" + long + " INT)", ErrTooLongIdent},
		{"ALTER TABLE t ADD COLUMN " + long + " INT", ErrTooLongIdent},
		{"ALTER TABLE t RENAME COLUMN a TO " + long, 0},
		{"ALTER TABLE t CHANGE a " + long + " INT", 0},

		{"CREATE TABLE n (a INT, KEY " + long + " (a))", ErrTooLongIdent},
		{"ALTER TABLE t ADD INDEX " + long + " (b)", ErrTooLongIdent},
		{"CREATE INDEX " + long + " ON t (b)", ErrTooLongIdent},
		{"ALTER TABLE t RENAME INDEX k_b TO " + long, 0},
		// The hidden column of an expression is named _V$_<index>_0.
		{"ALTER TABLE t ADD INDEX " + strings.Repeat("x", 58) + " ((a + 1))", 0},
		{"ALTER TABLE t ADD INDEX " + strings.Repeat("x", 59) + " ((a + 1))", ErrTooLongIdent},
		{"CREATE TABLE n (a INT, CONSTRAINT " + long + " PRIMARY KEY (a))", 0},
		{"ALTER TABLE t ADD CONSTRAINT " + long + " PRIMARY KEY (a)", ErrTooLongIdent},

		{"CREATE TABLE n (a INT, CONSTRAINT " + long + " FOREIGN KEY (a) REFERENCES p (a))", ErrTooLongIdent},
		{"ALTER TABLE t ADD CONSTRAINT " + long + " FOREIGN KEY (b) REFERENCES p (a)", ErrTooLongIdent},
		{"ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES " + long + " (a)", ErrTooLongIdent},
		{"ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (" + long + ")", ErrTooLongIdent},

		{"CREATE TABLE n (a INT) PARTITION BY RANGE (a) (PARTITION " + long + " VALUES LESS THAN (10))", ErrTooLongIdent},
		{"ALTER TABLE r ADD PARTITION (PARTITION " + long + " VALUES LESS THAN (20))", ErrTooLongIdent},
		{"ALTER TABLE r REORGANIZE PARTITION p0 INTO (PARTITION " + long + " VALUES LESS THAN (10))", ErrTooLongIdent},
		{"CREATE TABLE n (a INT) PARTITION BY HASH (a) (PARTITION " + long + ", PARTITION p1)", 0},
	} {
		c := setupWithDB(t)
		mustExec(t, c, "CREATE TABLE p (a INT PRIMARY KEY)")
		mustExec(t, c, "CREATE TABLE t (a INT, b INT, KEY k_b (b))")
		mustExec(t, c, "CREATE TABLE r (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10))")
		if got := execCode(t, c, tc.sql); got != tc.code {
			t.Errorf("%.90s: got %d, want %d", tc.sql, got, tc.code)
		}
	}
}

// TestCheckConstraintNameLength checks that a check constraint's name is held to
// 64 bytes, where the others are held to 64 characters, and the one TiDB makes
// for it as well.
func TestCheckConstraintNameLength(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		code int
	}{
		{"CREATE TABLE n (a INT CONSTRAINT " + strings.Repeat("x", 65) + " CHECK (a > 0))", ErrTooLongIdent},
		{"CREATE TABLE " + strings.Repeat("x", 64) + " (a INT CHECK (a > 0))", ErrTooLongIdent},
		{"ALTER TABLE t ADD CONSTRAINT " + strings.Repeat("约", 21) + " CHECK (a > 0)", 0},
		{"ALTER TABLE t ADD CONSTRAINT " + strings.Repeat("约", 22) + " CHECK (a > 0)", ErrTooLongIdent},
	} {
		c := setupWithDB(t)
		mustExec(t, c, "SET GLOBAL tidb_enable_check_constraint = ON")
		mustExec(t, c, "CREATE TABLE t (a INT)")
		if got := execCode(t, c, tc.sql); got != tc.code {
			t.Errorf("%.90s: got %d, want %d", tc.sql, got, tc.code)
		}
	}
}
