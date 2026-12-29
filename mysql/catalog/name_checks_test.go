package catalog

import (
	"strings"
	"testing"
)

// TestStatementNames checks what MySQL 8.0.46 answers for the names a
// statement gives, ahead of or after what it looks up.
func TestStatementNames(t *testing.T) {
	long, max := strings.Repeat("x", 65), strings.Repeat("x", 64)
	for _, tc := range []struct {
		sql  string
		code int
	}{
		{"CREATE TABLE " + max + " (a INT)", 0},
		{"CREATE TABLE " + strings.Repeat("é", 64) + " (a INT)", 0},
		{"CREATE TABLE " + long + " (a INT)", ErrTooLongIdent},
		{"CREATE TABLE " + strings.Repeat("é", 65) + " (a INT)", ErrTooLongIdent},
		{"CREATE TABLE " + strings.Repeat("x", 193) + " (a INT)", ErrWrongTableName},
		{"CREATE TABLE `n ` (a INT)", ErrWrongTableName},
		{"CREATE TABLE `` (a INT)", ErrWrongTableName},
		{"CREATE TABLE " + long + ".n (a INT)", ErrTooLongIdent},
		{"CREATE TEMPORARY TABLE " + long + " LIKE t", ErrTooLongIdent},
		{"CREATE TABLE n (" + long + " INT)", ErrTooLongIdent},
		{"CREATE TABLE n (`a ` INT)", 1166},
		{"CREATE TABLE n (a INT, KEY " + long + " (a))", ErrTooLongIdent},
		{"CREATE TABLE n (a INT, KEY `k ` (a))", ErrWrongNameForIndex},
		{"CREATE TABLE n (a INT, CONSTRAINT " + long + " PRIMARY KEY (a))", ErrTooLongIdent},
		{"CREATE TABLE n (a INT, CONSTRAINT " + long + " FOREIGN KEY (a) REFERENCES p (id))", ErrTooLongIdent},
		{"CREATE TABLE n (a INT, FOREIGN KEY " + long + " (a) REFERENCES p (id))", ErrTooLongIdent},
		{"CREATE TABLE n (a INT, FOREIGN KEY (a) REFERENCES " + long + " (id))", ErrWrongTableName},
		{"CREATE TABLE " + max + " (a INT, FOREIGN KEY (a) REFERENCES p (id))", ErrTooLongIdent},
		{"CREATE TABLE " + max + " (a INT, FOREIGN KEY (a) REFERENCES p (id)) ENGINE = MyISAM", 0},
		{"CREATE TABLE n (a INT) PARTITION BY RANGE (a) (PARTITION " + long + " VALUES LESS THAN MAXVALUE)", ErrTooLongIdent},
		{"CREATE TABLE n (a INT) PARTITION BY RANGE (a) (PARTITION `p ` VALUES LESS THAN MAXVALUE)", 1567},
		{"CREATE TABLE n (a INT) PARTITION BY RANGE (a) SUBPARTITION BY HASH (a) SUBPARTITIONS 2 (PARTITION " + max + " VALUES LESS THAN MAXVALUE)", ErrTooLongIdent},
		{"CREATE DATABASE " + long, ErrTooLongIdent},
		{"CREATE DATABASE `d `", ErrWrongDBName},
		{"DROP DATABASE " + long, ErrTooLongIdent},
		{"DROP DATABASE IF EXISTS " + long, ErrTooLongIdent},
		{"ALTER DATABASE " + long + " CHARACTER SET latin1", ErrTooLongIdent},
		{"CREATE INDEX " + long + " ON t (a)", ErrTooLongIdent},
		{"CREATE INDEX k ON " + long + " (a)", ErrTooLongIdent},
		{"ALTER TABLE missing ADD COLUMN " + long + " INT", ErrTooLongIdent},
		{"ALTER TABLE missing ADD KEY " + long + " (a)", ErrNoSuchTable},
		{"ALTER TABLE t ADD KEY " + long + " (a)", ErrTooLongIdent},
		{"ALTER TABLE t CHANGE a " + long + " INT", ErrTooLongIdent},
		{"ALTER TABLE t RENAME COLUMN a TO " + long, 1166},
		{"ALTER TABLE t RENAME TO " + long, ErrTooLongIdent},
		{"ALTER TABLE t RENAME TO ``", ErrWrongTableName},
		{"ALTER TABLE t RENAME KEY k TO " + long, ErrTooLongIdent},
		{"ALTER TABLE t ADD CONSTRAINT " + long + " FOREIGN KEY (a) REFERENCES p (id)", ErrTooLongIdent},
		// The foreign key's name the server made follows the table's.
		{"RENAME TABLE c TO " + max, ErrTooLongIdent},
		{"ALTER TABLE c RENAME TO " + max, ErrTooLongIdent},
		{"RENAME TABLE t TO " + max, 0},
		{"CREATE VIEW v AS SELECT 1 AS " + long, 1166},
	} {
		c := wtSetup(t)
		mustExec(t, c, "CREATE TABLE p (id INT PRIMARY KEY)")
		mustExec(t, c, "CREATE TABLE t (a INT, KEY k (a))")
		mustExec(t, c, "CREATE TABLE c (a INT, FOREIGN KEY (a) REFERENCES p (id))")
		results, err := c.Exec(tc.sql, nil)
		if err != nil {
			t.Errorf("%.80s: %v", tc.sql, err)
			continue
		}
		code := 0
		if e, ok := results[0].Error.(*Error); ok {
			code = e.Code
		} else if results[0].Error != nil {
			t.Errorf("%.80s: %v", tc.sql, results[0].Error)
			continue
		}
		if code != tc.code {
			t.Errorf("%.80s...: %d (%v), want %d", tc.sql, code, results[0].Error, tc.code)
		}
	}
}
