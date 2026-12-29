package parser

import (
	"testing"
)

func TestSplitCompoundBlocks(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{name: "BEGIN END", sql: "CREATE PROCEDURE p() BEGIN SELECT 1; SELECT 2; END; SELECT 3;",
			want: []string{"CREATE PROCEDURE p() BEGIN SELECT 1; SELECT 2; END", " SELECT 3"}},
		{name: "nested BEGIN", sql: "CREATE PROCEDURE p() BEGIN BEGIN SELECT 1; END; END; SELECT 2;",
			want: []string{"CREATE PROCEDURE p() BEGIN BEGIN SELECT 1; END; END", " SELECT 2"}},
		{name: "BEGIN WORK is not compound", sql: "BEGIN WORK; SELECT 1;",
			want: []string{"BEGIN WORK", " SELECT 1"}},
		{name: "BEGIN alone is transaction", sql: "BEGIN; SELECT 1;",
			want: []string{"BEGIN", " SELECT 1"}},
		{name: "XA BEGIN is not compound", sql: "XA BEGIN 'xid'; SELECT 1;",
			want: []string{"XA BEGIN 'xid'", " SELECT 1"}},
		{name: "IF END IF", sql: "CREATE FUNCTION f() RETURNS INT BEGIN IF x > 0 THEN SELECT 1; END IF; RETURN 0; END; SELECT 2;",
			want: []string{"CREATE FUNCTION f() RETURNS INT BEGIN IF x > 0 THEN SELECT 1; END IF; RETURN 0; END", " SELECT 2"}},
		{name: "IF EXISTS is not compound", sql: "DROP TABLE IF EXISTS t; SELECT 1;",
			want: []string{"DROP TABLE IF EXISTS t", " SELECT 1"}},
		{name: "IF NOT EXISTS is not compound", sql: "CREATE TABLE IF NOT EXISTS t (id INT); SELECT 1;",
			want: []string{"CREATE TABLE IF NOT EXISTS t (id INT)", " SELECT 1"}},
		{name: "CREATE DATABASE IF NOT EXISTS", sql: "CREATE DATABASE IF NOT EXISTS mydb; USE mydb;",
			want: []string{"CREATE DATABASE IF NOT EXISTS mydb", " USE mydb"}},
		{name: "CASE END", sql: "CREATE PROCEDURE p() BEGIN CASE x WHEN 1 THEN SELECT 1; END CASE; END; SELECT 2;",
			want: []string{"CREATE PROCEDURE p() BEGIN CASE x WHEN 1 THEN SELECT 1; END CASE; END", " SELECT 2"}},
		{name: "WHILE END WHILE", sql: "CREATE PROCEDURE p() BEGIN WHILE x > 0 DO SET x = x - 1; END WHILE; END; SELECT 1;",
			want: []string{"CREATE PROCEDURE p() BEGIN WHILE x > 0 DO SET x = x - 1; END WHILE; END", " SELECT 1"}},
		{name: "REPEAT END REPEAT", sql: "CREATE PROCEDURE p() BEGIN REPEAT SET x = x + 1; UNTIL x > 5 END REPEAT; END; SELECT 1;",
			want: []string{"CREATE PROCEDURE p() BEGIN REPEAT SET x = x + 1; UNTIL x > 5 END REPEAT; END", " SELECT 1"}},
		{name: "LOOP END LOOP", sql: "CREATE PROCEDURE p() BEGIN LOOP SELECT 1; END LOOP; END; SELECT 2;",
			want: []string{"CREATE PROCEDURE p() BEGIN LOOP SELECT 1; END LOOP; END", " SELECT 2"}},
		{name: "CREATE PACKAGE END", sql: "CREATE PACKAGE pk PROCEDURE p(); FUNCTION f() RETURNS INT; END; SELECT 1;",
			want: []string{"CREATE PACKAGE pk PROCEDURE p(); FUNCTION f() RETURNS INT; END", " SELECT 1"}},
		{name: "CREATE OR REPLACE DEFINER PACKAGE END", sql: "-- spec\nCREATE OR REPLACE DEFINER = `u`@`%` PACKAGE pk PROCEDURE p(); END; SELECT 1;",
			want: []string{"-- spec\nCREATE OR REPLACE DEFINER = `u`@`%` PACKAGE pk PROCEDURE p(); END", " SELECT 1"}},
		{name: "CREATE PACKAGE with comments and a quoted definer", sql: "CREATE /* c */ OR REPLACE DEFINER = 'a b'@'localhost' PACKAGE pk PROCEDURE p(); END; SELECT 1;",
			want: []string{"CREATE /* c */ OR REPLACE DEFINER = 'a b'@'localhost' PACKAGE pk PROCEDURE p(); END", " SELECT 1"}},
		{name: "CREATE PACKAGE with a CURRENT_ROLE() definer", sql: "CREATE DEFINER=CURRENT_ROLE() PACKAGE pk PROCEDURE p(); END; SELECT 1;",
			want: []string{"CREATE DEFINER=CURRENT_ROLE() PACKAGE pk PROCEDURE p(); END", " SELECT 1"}},
		{name: "a definer host named package", sql: "CREATE DEFINER=root@package VIEW v AS SELECT 1; SELECT 2;",
			want: []string{"CREATE DEFINER=root@package VIEW v AS SELECT 1", " SELECT 2"}},
		{name: "a definer user ending in package", sql: "CREATE DEFINER=foo$package VIEW v AS SELECT 1; CREATE DEFINER=用户package VIEW w AS SELECT 1; SELECT 2;",
			want: []string{"CREATE DEFINER=foo$package VIEW v AS SELECT 1", " CREATE DEFINER=用户package VIEW w AS SELECT 1", " SELECT 2"}},
		{name: "CREATE PACKAGE under SET STATEMENT", sql: "SET STATEMENT sql_mode='' FOR CREATE PACKAGE pk PROCEDURE p(); END; SELECT 1;",
			want: []string{"SET STATEMENT sql_mode='' FOR CREATE PACKAGE pk PROCEDURE p(); END", " SELECT 1"}},
		{name: "CREATE PACKAGE under nested SET STATEMENT", sql: "SET STATEMENT sql_mode='' FOR SET STATEMENT sql_mode='' FOR CREATE PACKAGE pk PROCEDURE p(); END; SELECT 1;",
			want: []string{"SET STATEMENT sql_mode='' FOR SET STATEMENT sql_mode='' FOR CREATE PACKAGE pk PROCEDURE p(); END", " SELECT 1"}},
		{name: "a dotted definer host ending in package", sql: "CREATE DEFINER=root@foo.package VIEW v AS SELECT 1; SELECT 2;",
			want: []string{"CREATE DEFINER=root@foo.package VIEW v AS SELECT 1", " SELECT 2"}},
		{name: "a definer host with package after a $", sql: "CREATE DEFINER=root@foo$package VIEW v AS SELECT 1; SELECT 2;",
			want: []string{"CREATE DEFINER=root@foo$package VIEW v AS SELECT 1", " SELECT 2"}},
		{name: "CREATE PACKAGE with an empty definer host", sql: "CREATE DEFINER=root@ PACKAGE pk PROCEDURE p(); END; SELECT 1;",
			want: []string{"CREATE DEFINER=root@ PACKAGE pk PROCEDURE p(); END", " SELECT 1"}},
		{name: "CREATE PACKAGE with a dotted definer host", sql: "CREATE DEFINER=root@127.0.0.1 PACKAGE pk PROCEDURE p(); END; SELECT 1;",
			want: []string{"CREATE DEFINER=root@127.0.0.1 PACKAGE pk PROCEDURE p(); END", " SELECT 1"}},
		{name: "CREATE PACKAGE with an executable comment", sql: "CREATE /*! DEFINER = root */ PACKAGE pk PROCEDURE p(); END; SELECT 1;",
			want: []string{"CREATE /*! DEFINER = root */ PACKAGE pk PROCEDURE p(); END", " SELECT 1"}},
		{name: "PACKAGE elsewhere is a word", sql: "DROP PACKAGE pk; SELECT package FROM t; SHOW CREATE PACKAGE pk; SELECT 1;",
			want: []string{"DROP PACKAGE pk", " SELECT package FROM t", " SHOW CREATE PACKAGE pk", " SELECT 1"}},
		{name: "REPEAT function is not compound", sql: "SELECT REPEAT('x', 3); SELECT 1;",
			want: []string{"SELECT REPEAT('x', 3)", " SELECT 1"}},
		{name: "IF function is not compound", sql: "SELECT IF(1, 'a', 'b'); SELECT 1;",
			want: []string{"SELECT IF(1, 'a', 'b')", " SELECT 1"}},
		{name: "CREATE DEFINER PROCEDURE bare IF body", sql: "CREATE DEFINER=root PROCEDURE p() IF 1 THEN COMMIT; END IF; SELECT 1;",
			want: []string{"CREATE DEFINER=root PROCEDURE p() IF 1 THEN COMMIT; END IF", " SELECT 1"}},
		{name: "CREATE OR REPLACE DEFINER PROCEDURE characteristics + bare IF body", sql: "CREATE OR REPLACE DEFINER=`root`@`%` PROCEDURE `p`()\n    DETERMINISTIC\n    COMMENT 'c'\nIF x THEN COMMIT; END IF; SELECT 1;",
			want: []string{"CREATE OR REPLACE DEFINER=`root`@`%` PROCEDURE `p`()\n    DETERMINISTIC\n    COMMENT 'c'\nIF x THEN COMMIT; END IF", " SELECT 1"}},
		{name: "CREATE DEFINER CURRENT_ROLE() PROCEDURE bare IF body", sql: "CREATE DEFINER=CURRENT_ROLE() PROCEDURE IF NOT EXISTS p() SQL SECURITY INVOKER IF x THEN COMMIT; END IF; SELECT 1;",
			want: []string{"CREATE DEFINER=CURRENT_ROLE() PROCEDURE IF NOT EXISTS p() SQL SECURITY INVOKER IF x THEN COMMIT; END IF", " SELECT 1"}},
		{name: "CREATE TABLE with unquoted procedure column before IF", sql: "CREATE TABLE t (procedure VARCHAR(10)) COMMENT 'c'; SELECT IF(1,2,3); SELECT 2;",
			want: []string{"CREATE TABLE t (procedure VARCHAR(10)) COMMENT 'c'", " SELECT IF(1,2,3)", " SELECT 2"}},
		{name: "bare IF body of a trigger", sql: "CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW PRECEDES `if` IF NEW.v THEN SET @x = 1; END IF; SELECT IF(1, 2, 3); SELECT 2;",
			want: []string{"CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW PRECEDES `if` IF NEW.v THEN SET @x = 1; END IF", " SELECT IF(1, 2, 3)", " SELECT 2"}},
		{name: "IF function in a trigger's statement", sql: "CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET NEW.v = IF(NEW.v, 1, 2); SELECT 1;",
			want: []string{"CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET NEW.v = IF(NEW.v, 1, 2)", " SELECT 1"}},
		{name: "bare IF body of a function", sql: "CREATE DEFINER=`root`@`%` FUNCTION f(a DECIMAL(10,2)) RETURNS VARCHAR(10) CHARSET utf8mb4\n    DETERMINISTIC\nIF a THEN RETURN 'x'; END IF; SELECT IF(1, 2, 3); SELECT 2;",
			want: []string{"CREATE DEFINER=`root`@`%` FUNCTION f(a DECIMAL(10,2)) RETURNS VARCHAR(10) CHARSET utf8mb4\n    DETERMINISTIC\nIF a THEN RETURN 'x'; END IF", " SELECT IF(1, 2, 3)", " SELECT 2"}},
		{name: "IF function in a function's RETURN", sql: "CREATE FUNCTION IF NOT EXISTS f(a INT) RETURNS INT RETURN IF(a, 1, 2); SELECT 1;",
			want: []string{"CREATE FUNCTION IF NOT EXISTS f(a INT) RETURNS INT RETURN IF(a, 1, 2)", " SELECT 1"}},
		{name: "loadable function and DROP FUNCTION IF EXISTS", sql: "CREATE FUNCTION f RETURNS STRING SONAME 'f.so'; DROP FUNCTION IF EXISTS f; SELECT (1), IF(1, 2, 3); SELECT 1;",
			want: []string{"CREATE FUNCTION f RETURNS STRING SONAME 'f.so'", " DROP FUNCTION IF EXISTS f", " SELECT (1), IF(1, 2, 3)", " SELECT 1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segs := Split(tt.sql)
			var got []string
			for _, s := range segs {
				got = append(got, s.Text)
			}
			if len(got) == 0 {
				got = nil
			}
			if len(got) != len(tt.want) {
				t.Fatalf("Split(%q) = %v, want %v", tt.sql, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Split(%q)[%d] = %q, want %q", tt.sql, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestSplitDelimiter(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{
			name: "basic DELIMITER change",
			sql:  "DELIMITER ;;\nSELECT 1;;\nDELIMITER ;\nSELECT 2;",
			want: []string{"SELECT 1", "SELECT 2"},
		},
		{
			name: "procedure with DELIMITER",
			sql:  "DELIMITER ;;\nCREATE PROCEDURE p()\nBEGIN\n  SELECT 1;\n  SELECT 2;\nEND;;\nDELIMITER ;\nSELECT 3;",
			want: []string{"CREATE PROCEDURE p()\nBEGIN\n  SELECT 1;\n  SELECT 2;\nEND", "SELECT 3"},
		},
		{
			name: "custom delimiter $$",
			sql:  "DELIMITER $$\nSELECT 1$$\nSELECT 2$$\nDELIMITER ;\nSELECT 3;",
			want: []string{"SELECT 1", "\nSELECT 2", "SELECT 3"},
		},
		{
			name: "delimiter with leading whitespace in segment",
			sql:  "DELIMITER ;;\n  SELECT 1 ;;\nDELIMITER ;",
			want: []string{"  SELECT 1 "},
		},
		{
			name: "DELIMITER is case-insensitive",
			sql:  "delimiter ;;\nSELECT 1;;\ndelimiter ;\nSELECT 2;",
			want: []string{"SELECT 1", "SELECT 2"},
		},
		{
			name: "DELIMITER restores normal splitting",
			sql:  "DELIMITER ;;\nSELECT 1;;\nDELIMITER ;\nSELECT 2; SELECT 3;",
			want: []string{"SELECT 1", "SELECT 2", " SELECT 3"},
		},
		{
			name: "DELIMITER // multichar",
			sql:  "DELIMITER //\nSELECT 1//\nDELIMITER ;\nSELECT 2;",
			want: []string{"SELECT 1", "SELECT 2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segs := Split(tt.sql)
			var got []string
			for _, s := range segs {
				got = append(got, s.Text)
			}
			if len(got) == 0 {
				got = nil
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d segments, want %d\n  got:  %q\n  want: %q",
					len(got), len(tt.want), got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("seg[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestSplitQuotingAndComments(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{
			name: "semicolon in single-quoted string",
			sql:  "SELECT 'a;b'; SELECT 1;",
			want: []string{"SELECT 'a;b'", " SELECT 1"},
		},
		{
			name: "semicolon in double-quoted string",
			sql:  `SELECT "a;b"; SELECT 1;`,
			want: []string{`SELECT "a;b"`, " SELECT 1"},
		},
		{
			name: "semicolon in backtick identifier",
			sql:  "SELECT `a;b`; SELECT 1;",
			want: []string{"SELECT `a;b`", " SELECT 1"},
		},
		{
			name: "escaped single quote with backslash",
			sql:  `SELECT 'it\'s'; SELECT 1;`,
			want: []string{`SELECT 'it\'s'`, " SELECT 1"},
		},
		{
			name: "escaped single quote with double",
			sql:  "SELECT 'it''s'; SELECT 1;",
			want: []string{"SELECT 'it''s'", " SELECT 1"},
		},
		{
			name: "semicolon in block comment",
			sql:  "SELECT /* ; */ 1; SELECT 2;",
			want: []string{"SELECT /* ; */ 1", " SELECT 2"},
		},
		{
			name: "semicolon in line comment --",
			sql:  "SELECT 1 -- ;\n; SELECT 2;",
			want: []string{"SELECT 1 -- ;\n", " SELECT 2"},
		},
		{
			name: "semicolon in hash comment",
			sql:  "SELECT 1 # ;\n; SELECT 2;",
			want: []string{"SELECT 1 # ;\n", " SELECT 2"},
		},
		{
			name: "nested block comments",
			sql:  "SELECT /* /* ; */ */ 1; SELECT 2;",
			want: []string{"SELECT /* /* ; */ */ 1", " SELECT 2"},
		},
		{
			// MySQL and MariaDB close a block comment at the first */, so text
			// after it -- including a ';' -- is live SQL, not comment content.
			// The depth-nesting bug used to read through to the LAST */ and
			// swallow the DROP TABLE statement as part of the comment.
			name: "text after a nested-looking comment is a live statement",
			sql:  "INSERT INTO t3 SELECT * FROM t /* /* */; DROP TABLE t4; -- */",
			want: []string{"INSERT INTO t3 SELECT * FROM t /* /* */", " DROP TABLE t4", " -- */"},
		},
		{
			// A plain comment nested inside an executable comment is consumed
			// whole, so its close does not end the executable comment early and the
			// ';' inside the body is not a statement boundary.
			name: "nested plain comment inside an executable comment",
			sql:  "/*! /* c */ SELECT 1; */ SELECT 2;",
			want: []string{"/*! /* c */ SELECT 1; */ SELECT 2"},
		},
		{
			// A "/*" inside a string opens nothing, so the executable comment closes
			// at the "*/" after it and the ';' that follows is a boundary. MySQL,
			// MariaDB, OceanBase and TiDB all read this as two statements.
			name: "quoted comment opener inside an executable comment",
			sql:  "SELECT 1 /*! + LENGTH('/*') */; SELECT 2;",
			want: []string{"SELECT 1 /*! + LENGTH('/*') */", " SELECT 2"},
		},
		{
			// Nor does a "*/" inside a string close the comment early.
			name: "quoted comment close inside an executable comment",
			sql:  "/*!50000 SELECT 'a*/' */; SELECT 2;",
			want: []string{"/*!50000 SELECT 'a*/' */", " SELECT 2"},
		},
		{
			name: "-- without space is not comment",
			sql:  "SELECT 1--2; SELECT 3;",
			want: []string{"SELECT 1--2", " SELECT 3"},
		},
		{
			name: "conditional comment",
			sql:  "SELECT /*!50000 1, */ 2; SELECT 3;",
			want: []string{"SELECT /*!50000 1, */ 2", " SELECT 3"},
		},
		{
			name: "CRLF line endings",
			sql:  "SELECT 1;\r\nSELECT 2;",
			want: []string{"SELECT 1", "\r\nSELECT 2"},
		},
		{
			name: "Unicode in identifiers",
			sql:  "SELECT * FROM 表名; SELECT 1;",
			want: []string{"SELECT * FROM 表名", " SELECT 1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segs := Split(tt.sql)
			var got []string
			for _, s := range segs {
				got = append(got, s.Text)
			}
			if len(got) == 0 {
				got = nil
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d segments, want %d\n  got:  %q\n  want: %q",
					len(got), len(tt.want), got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("seg[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestSplitByteOffsets(t *testing.T) {
	sql := "SELECT 1; SELECT 2; SELECT 3;"
	segs := Split(sql)
	for _, s := range segs {
		got := sql[s.ByteStart:s.ByteEnd]
		if got != s.Text {
			t.Errorf("sql[%d:%d] = %q, but Text = %q", s.ByteStart, s.ByteEnd, got, s.Text)
		}
	}
}

func TestSplitSimple(t *testing.T) {
	tests := []struct {
		sql  string
		want []string // expected segment texts, empty ones included
	}{
		{"SELECT 1", []string{"SELECT 1"}},
		{"SELECT 1;", []string{"SELECT 1"}},
		{"SELECT 1; SELECT 2;", []string{"SELECT 1", " SELECT 2"}},
		{"SELECT 1;  ", []string{"SELECT 1", "  "}},
		{"", nil},
		{";;;", []string{"", "", ""}},
		{" ; ; ", []string{" ", " ", " "}},
	}

	for _, tt := range tests {
		t.Run(tt.sql, func(t *testing.T) {
			segs := Split(tt.sql)
			var got []string
			for _, s := range segs {
				got = append(got, s.Text)
			}
			if len(got) == 0 {
				got = nil
			}
			if len(got) != len(tt.want) {
				t.Fatalf("Split(%q) = %v, want %v", tt.sql, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Split(%q)[%d] = %q, want %q", tt.sql, i, got[i], tt.want[i])
				}
				// Verify byte offset identity.
				seg := segs[i]
				if tt.sql[seg.ByteStart:seg.ByteEnd] != seg.Text {
					t.Errorf("Split(%q)[%d]: byte offset identity failed: sql[%d:%d] = %q, seg.Text = %q",
						tt.sql, i, seg.ByteStart, seg.ByteEnd, tt.sql[seg.ByteStart:seg.ByteEnd], seg.Text)
				}
			}
		})
	}
}

func TestDashCommentControlBytes(t *testing.T) {
	// The same line must disappear from the token stream, the statement
	// ranges and the scan for an executable comment's closing delimiter.
	for _, c := range []byte{1, '\v', '\f', '\r', 0x1f, 0x7f} {
		line := "--" + string(c) + " ignored; ?"
		sql := "SELECT 1 " + line + "\n+ 2"
		if parts := Split(sql); len(parts) != 1 || parts[0].Text != sql || parts[0].Empty() {
			t.Errorf("split after %#x: %+v", c, parts)
		}
		if tokens := Tokenize(sql); len(tokens) != 4 {
			t.Errorf("tokens after %#x: %+v", c, tokens)
		}
		if _, err := Parse(sql); err != nil {
			t.Errorf("parse after %#x: %v", c, err)
		}
		if _, err := Parse("SELECT 1 /*! " + line + " */\n + 2 */"); err != nil {
			t.Errorf("executable comment after %#x: %v", c, err)
		}
	}
	for _, sql := range []string{"SELECT 2--1; SELECT 3", "SELECT 1 --\x00; SELECT 3", "SELECT '--\x7f'; SELECT 3"} {
		if len(Split(sql)) != 2 {
			t.Errorf("unexpected comment in %q", sql)
		}
	}
}
