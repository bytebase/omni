package catalog

import (
	"strings"
	"testing"
)

// TestColumnTypeByLength holds the type a declared length or precision
// chooses to what mysql:8.0.46 stored for the same columns: FLOAT(p) a float
// or a double with no precision, BLOB(n) and TEXT(n) the smallest blob or
// text type that holds n bytes, or n characters of the column's character
// set.
func TestColumnTypeByLength(t *testing.T) {
	c := New()
	mustExec(t, c, `CREATE DATABASE rel; USE rel;
		CREATE TABLE ty (f0 FLOAT(0), f10 FLOAT(10), f24 FLOAT(24), f25 FLOAT(25), f53 FLOAT(53), fu FLOAT(30) UNSIGNED, fz FLOAT(10) ZEROFILL,
			b0 BLOB(0), b1 BLOB(1), b255 BLOB(255), b256 BLOB(256), b65535 BLOB(65535), b65536 BLOB(65536), b16m BLOB(16777215), b16m1 BLOB(16777216), b3g BLOB(3000000000));
		CREATE TABLE tx (t63 TEXT(63), t64 TEXT(64), t100 TEXT(100), l100 TEXT(100) CHARACTER SET latin1, l300 TEXT(300) CHARACTER SET latin1, u3 TEXT(100) CHARACTER SET utf8mb3) DEFAULT CHARSET=utf8mb4;
		CREATE TABLE tl (t100 TEXT(100), t300 TEXT(300), b TEXT(100) BINARY) DEFAULT CHARSET=latin1;
		CREATE TABLE tb (t TEXT(100) CHARACTER SET binary, t2 TEXT(300) CHARACTER SET binary);
		CREATE TABLE t0 (a TEXT(0), b TEXT(64) CHARACTER SET binary, d TEXT(85) CHARACTER SET utf8mb3, e TEXT(86) CHARACTER SET utf8mb3, g TEXT(16384), h TEXT(5000000));
		CREATE TABLE fz (a FLOAT(10,0), b DOUBLE(10,0), c FLOAT(30,0), d REAL(10,0));
		CREATE TABLE fd (f FLOAT(10,2), f2 FLOAT(30,2), d DOUBLE(30,2));
		CREATE TABLE mz (a INT);
		ALTER TABLE mz MODIFY a FLOAT(30), ADD b BLOB(70000), ADD c TEXT(100) CHARACTER SET latin1;
		CREATE TABLE ca1 (a TEXT(64) NOT NULL COLLATE utf8mb4_bin) DEFAULT CHARSET=latin1;
		CREATE TABLE ca2 (a TEXT(64) COLLATE utf8mb4_bin NOT NULL) DEFAULT CHARSET=latin1;
		CREATE TABLE ca3 (a TEXT(100) NOT NULL COLLATE latin1_bin) DEFAULT CHARSET=utf8mb4;
		CREATE TABLE ca4 (a TEXT(300) NOT NULL COLLATE binary) DEFAULT CHARSET=latin1;
		ALTER TABLE ca1 ADD COLUMN b TEXT(64) NULL COLLATE utf8mb4_bin;
		ALTER TABLE ca3 MODIFY a TEXT(100) NULL COLLATE latin1_bin, ADD COLUMN c TEXT(100) NULL COLLATE utf8mb4_bin;`)
	for table, want := range map[string]string{
		"ty": "  `f0` float DEFAULT NULL,\n  `f10` float DEFAULT NULL,\n  `f24` float DEFAULT NULL,\n  `f25` double DEFAULT NULL,\n  `f53` double DEFAULT NULL,\n" +
			"  `fu` double unsigned DEFAULT NULL,\n  `fz` float unsigned zerofill DEFAULT NULL,\n" +
			"  `b0` tinyblob,\n  `b1` tinyblob,\n  `b255` tinyblob,\n  `b256` blob,\n  `b65535` blob,\n  `b65536` mediumblob,\n" +
			"  `b16m` mediumblob,\n  `b16m1` longblob,\n  `b3g` longblob",
		"tx": "  `t63` tinytext,\n  `t64` text,\n  `t100` text,\n  `l100` tinytext CHARACTER SET latin1 COLLATE latin1_swedish_ci,\n" +
			"  `l300` text CHARACTER SET latin1 COLLATE latin1_swedish_ci,\n  `u3` text CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci",
		"tl": "  `t100` tinytext,\n  `t300` text,\n  `b` tinytext CHARACTER SET latin1 COLLATE latin1_bin",
		"tb": "  `t` tinyblob,\n  `t2` blob",
		"t0": "  `a` tinytext,\n  `b` tinyblob,\n  `d` tinytext CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci,\n" +
			"  `e` text CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci,\n" +
			"  `g` mediumtext,\n  `h` longtext",
		"fz": "  `a` float(10,0) DEFAULT NULL,\n  `b` double(10,0) DEFAULT NULL,\n  `c` float(30,0) DEFAULT NULL,\n  `d` double(10,0) DEFAULT NULL",
		"fd": "  `f` float(10,2) DEFAULT NULL,\n  `f2` float(30,2) DEFAULT NULL,\n  `d` double(30,2) DEFAULT NULL",
		"mz": "  `a` double DEFAULT NULL,\n  `b` mediumblob,\n  `c` tinytext CHARACTER SET latin1 COLLATE latin1_swedish_ci",
		// A COLLATE after another attribute sets the character set TEXT(n) is
		// sized in.
		"ca1": "  `a` text CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,\n  `b` text CHARACTER SET utf8mb4 COLLATE utf8mb4_bin",
		"ca2": "  `a` text CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL",
		"ca3": "  `a` tinytext CHARACTER SET latin1 COLLATE latin1_bin,\n  `c` text CHARACTER SET utf8mb4 COLLATE utf8mb4_bin",
		"ca4": "  `a` blob NOT NULL",
	} {
		text := c.ShowCreateTable("rel", table)
		got := text[strings.Index(text, "\n")+1 : strings.LastIndex(text, "\n")]
		if got != want {
			t.Errorf("%s:\n got:\n%s\nwant:\n%s", table, got, want)
		}
	}
}
