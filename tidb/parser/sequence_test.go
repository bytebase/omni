package parser

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/enginetest/astdump"
	nodes "github.com/bytebase/omni/tidb/ast"
)

// TestParseSequenceDDL pins the AST of CREATE, ALTER, and DROP SEQUENCE.
// Acceptance itself is checked against TiDB in TestSequenceTiDBOracle.
func TestParseSequenceDDL(t *testing.T) {
	tests := []struct {
		sql  string
		want string
	}{
		{
			"CREATE SEQUENCE s",
			`{CreateSequenceStmt 0-17 :Name {TableRef 16-17 :Name "s"}}`,
		},
		{
			"CREATE SEQUENCE IF NOT EXISTS db.s INCREMENT BY -2 START WITH 10 MINVALUE -100 MAXVALUE 1000 CACHE 20 CYCLE",
			`{CreateSequenceStmt 0-107 :IfNotExists true :Name {TableRef 30-34 :Schema "db" :Name "s"} :Options ({SequenceOption 35-50 :Type SequenceOptionIncrementBy :Value -2} {SequenceOption 51-64 :Type SequenceOptionStartWith :Value 10} {SequenceOption 65-78 :Type SequenceOptionMinValue :Value -100} {SequenceOption 79-92 :Type SequenceOptionMaxValue :Value 1000} {SequenceOption 93-101 :Type SequenceOptionCache :Value 20} {SequenceOption 102-107 :Type SequenceOptionCycle})}`,
		},
		{
			// '=' in place of BY / WITH, and an explicit '+' sign.
			"CREATE SEQUENCE s INCREMENT = 2 START = +10 MINVALUE = 1 MAXVALUE = 9 CACHE = 3 NOCYCLE",
			`{CreateSequenceStmt 0-87 :Name {TableRef 16-17 :Name "s"} :Options ({SequenceOption 18-31 :Type SequenceOptionIncrementBy :Value 2} {SequenceOption 32-43 :Type SequenceOptionStartWith :Value 10} {SequenceOption 44-56 :Type SequenceOptionMinValue :Value 1} {SequenceOption 57-69 :Type SequenceOptionMaxValue :Value 9} {SequenceOption 70-79 :Type SequenceOptionCache :Value 3} {SequenceOption 80-87 :Type SequenceOptionNoCycle})}`,
		},
		{
			"CREATE SEQUENCE s INCREMENT 2 START 10 NOMINVALUE NOMAXVALUE NOCACHE NO CYCLE",
			`{CreateSequenceStmt 0-77 :Name {TableRef 16-17 :Name "s"} :Options ({SequenceOption 18-29 :Type SequenceOptionIncrementBy :Value 2} {SequenceOption 30-38 :Type SequenceOptionStartWith :Value 10} {SequenceOption 39-49 :Type SequenceOptionNoMinValue} {SequenceOption 50-60 :Type SequenceOptionNoMaxValue} {SequenceOption 61-68 :Type SequenceOptionNoCache} {SequenceOption 69-77 :Type SequenceOptionNoCycle})}`,
		},
		{
			// Options keep source order and repeats; TiDB applies them in order.
			"CREATE SEQUENCE s NO MINVALUE NO MAXVALUE NO CACHE START WITH 1 START WITH 2",
			`{CreateSequenceStmt 0-76 :Name {TableRef 16-17 :Name "s"} :Options ({SequenceOption 18-29 :Type SequenceOptionNoMinValue} {SequenceOption 30-41 :Type SequenceOptionNoMaxValue} {SequenceOption 42-50 :Type SequenceOptionNoCache} {SequenceOption 51-63 :Type SequenceOptionStartWith :Value 1} {SequenceOption 64-76 :Type SequenceOptionStartWith :Value 2})}`,
		},
		{
			// SignedNum bounds: '-' reaches -2^63, an unsigned value 2^63-1.
			"CREATE SEQUENCE s MINVALUE -9223372036854775808 MAXVALUE 9223372036854775807",
			`{CreateSequenceStmt 0-76 :Name {TableRef 16-17 :Name "s"} :Options ({SequenceOption 18-47 :Type SequenceOptionMinValue :Value -9223372036854775808} {SequenceOption 48-76 :Type SequenceOptionMaxValue :Value 9223372036854775807})}`,
		},
		{
			// Table options follow the sequence options, with or without commas.
			"CREATE SEQUENCE s START 1 COMMENT = 'ids', ENGINE = InnoDB COMMENT 'b'",
			`{CreateSequenceStmt 0-70 :Name {TableRef 16-17 :Name "s"} :Options ({SequenceOption 18-25 :Type SequenceOptionStartWith :Value 1}) :TableOptions ({TableOption 26-41 :Name "COMMENT" :Value "ids"} {TableOption 43-58 :Name "ENGINE" :Value "InnoDB"} {TableOption 59-70 :Name "COMMENT" :Value "b"})}`,
		},
		{
			// The grammar takes every table option; TiDB's DDL rejects this
			// one with 8227, not a syntax error.
			"CREATE SEQUENCE s AUTO_INCREMENT = 5",
			`{CreateSequenceStmt 0-36 :Name {TableRef 16-17 :Name "s"} :TableOptions ({TableOption 18-36 :Name "AUTO_INCREMENT" :Value "5"})}`,
		},
		{
			"ALTER SEQUENCE IF EXISTS s RESTART",
			`{AlterSequenceStmt 0-34 :IfExists true :Name {TableRef 25-26 :Name "s"} :Options ({SequenceOption 27-34 :Type SequenceOptionRestart})}`,
		},
		{
			"ALTER SEQUENCE s RESTART WITH 5 RESTART = -6 RESTART 7 RESTART +8 INCREMENT BY 3 NOCACHE",
			`{AlterSequenceStmt 0-88 :Name {TableRef 15-16 :Name "s"} :Options ({SequenceOption 17-31 :Type SequenceOptionRestartWith :Value 5} {SequenceOption 32-44 :Type SequenceOptionRestartWith :Value -6} {SequenceOption 45-54 :Type SequenceOptionRestartWith :Value 7} {SequenceOption 55-65 :Type SequenceOptionRestartWith :Value 8} {SequenceOption 66-80 :Type SequenceOptionIncrementBy :Value 3} {SequenceOption 81-88 :Type SequenceOptionNoCache})}`,
		},
		{
			"ALTER SEQUENCE s START WITH 3 RESTART NO CYCLE",
			`{AlterSequenceStmt 0-46 :Name {TableRef 15-16 :Name "s"} :Options ({SequenceOption 17-29 :Type SequenceOptionStartWith :Value 3} {SequenceOption 30-37 :Type SequenceOptionRestart} {SequenceOption 38-46 :Type SequenceOptionNoCycle})}`,
		},
		{
			"DROP SEQUENCE s",
			`{DropSequenceStmt 0-15 :Sequences ({TableRef 14-15 :Name "s"})}`,
		},
		{
			"DROP SEQUENCE IF EXISTS a, db.b, `c d`",
			`{DropSequenceStmt 0-38 :IfExists true :Sequences ({TableRef 24-25 :Name "a"} {TableRef 27-31 :Schema "db" :Name "b"} {TableRef 33-38 :Name "c d"})}`,
		},
		{
			// The sequence keywords are unreserved, so they name objects.
			"CREATE SEQUENCE sequence",
			`{CreateSequenceStmt 0-24 :Name {TableRef 16-24 :Name "sequence"}}`,
		},
		{
			"DROP SEQUENCE nocache, cycle",
			`{DropSequenceStmt 0-28 :Sequences ({TableRef 14-21 :Name "nocache"} {TableRef 23-28 :Name "cycle"})}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.sql, func(t *testing.T) {
			list, err := Parse(tt.sql)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if len(list.Items) != 1 {
				t.Fatalf("got %d statements, want 1", len(list.Items))
			}
			if got := astdump.String(list.Items[0]); got != tt.want {
				t.Errorf("AST mismatch\n got: %s\nwant: %s", got, tt.want)
			}
		})
	}
}

// TestParseSequenceRejects pins where each rejected statement fails.
// TestSequenceTiDBOracle confirms TiDB rejects these as syntax errors.
func TestParseSequenceRejects(t *testing.T) {
	tests := []struct {
		sql string
		pos int // byte offset of the ParseError
	}{
		{"CREATE OR REPLACE SEQUENCE s", 18},
		{"CREATE TEMPORARY SEQUENCE s", 17},
		{"CREATE SEQUENCE IF EXISTS s", 19},
		{"CREATE SEQUENCE s AS BIGINT", 18},
		{"CREATE SEQUENCE s RESTART", 18},
		{"CREATE SEQUENCE s CACHE", 23},
		{"CREATE SEQUENCE s MAXVALUE", 26},
		{"CREATE SEQUENCE s NO", 20},
		{"CREATE SEQUENCE s NO START", 21},
		{"CREATE SEQUENCE s START WITH 1.5", 29},
		{"CREATE SEQUENCE s START WITH '1'", 29},
		{"CREATE SEQUENCE s START WITH (1)", 29},
		{"CREATE SEQUENCE s START WITH 0x10", 29},
		{"CREATE SEQUENCE s START WITH = 1", 29},
		{"CREATE SEQUENCE s INCREMENT BY = 1", 31},
		{"CREATE SEQUENCE s START 9223372036854775808", 24},
		{"CREATE SEQUENCE s MINVALUE -9223372036854775809", 28},
		{"CREATE SEQUENCE s MINVALUE -18446744073709551616", 28},
		{"CREATE SEQUENCE s COMMENT 'x',", 30},
		{"ALTER SEQUENCE s", 16},
		{"ALTER SEQUENCE IF NOT EXISTS s RESTART", 18},
		{"ALTER SEQUENCE s RESTART WITH", 29},
		{"ALTER SEQUENCE s RESTART WITH = 5", 30},
		{"DROP SEQUENCE", 13},
		{"DROP SEQUENCE s,", 16},
		{"DROP TEMPORARY SEQUENCE s", 15},
		{"DROP SEQUENCE IF NOT EXISTS s", 17},
	}
	for _, tt := range tests {
		t.Run(tt.sql, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Fatal("Parse accepted, want a syntax error")
			}
			var pe *ParseError
			if !errors.As(err, &pe) {
				t.Fatalf("error %T is not a *ParseError: %v", err, err)
			}
			if pe.Position != tt.pos {
				t.Errorf("error position = %d, want %d (%v)", pe.Position, tt.pos, err)
			}
		})
	}
}

// TestSequenceLoc checks that statement and option Locs end at their last
// token and stay absolute in a multi-statement script.
func TestSequenceLoc(t *testing.T) {
	sql := "  CREATE SEQUENCE s CACHE 5  ;\nALTER SEQUENCE b RESTART WITH 3 ;\nDROP SEQUENCE a, b ;"
	list, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(list.Items) != 3 {
		t.Fatalf("got %d statements, want 3", len(list.Items))
	}

	create := list.Items[0].(*nodes.CreateSequenceStmt)
	checkLoc(t, sql, "create", create.Loc, "CREATE SEQUENCE s CACHE 5")
	checkLoc(t, sql, "create option", create.Options[0].Loc, "CACHE 5")

	alter := list.Items[1].(*nodes.AlterSequenceStmt)
	checkLoc(t, sql, "alter", alter.Loc, "ALTER SEQUENCE b RESTART WITH 3")
	checkLoc(t, sql, "alter option", alter.Options[0].Loc, "RESTART WITH 3")

	drop := list.Items[2].(*nodes.DropSequenceStmt)
	checkLoc(t, sql, "drop", drop.Loc, "DROP SEQUENCE a, b")

	if v := CheckLocations(t, sql); len(v) > 0 {
		t.Errorf("Loc violations: %v", v)
	}
}

func checkLoc(t *testing.T, sql, what string, loc nodes.Loc, want string) {
	t.Helper()
	if loc.Start < 0 || loc.End > len(sql) || loc.Start >= loc.End {
		t.Errorf("%s: invalid Loc %+v", what, loc)
		return
	}
	if got := sql[loc.Start:loc.End]; got != want {
		t.Errorf("%s: Loc %+v covers %q, want %q", what, loc, got, want)
	}
}

// TestSequenceKeywordsAsIdentifiers guards the new keyword tokens: TiDB
// keeps all of them unreserved (parser.y:7077-7085).
func TestSequenceKeywordsAsIdentifiers(t *testing.T) {
	for _, sql := range []string{
		"CREATE TABLE sequence (increment INT, minvalue INT, nominvalue INT, nomaxvalue INT, nocache INT, cycle INT, nocycle INT)",
		"SELECT increment, minvalue, nominvalue, nomaxvalue, nocache, cycle, nocycle FROM sequence",
		"SELECT s.cycle AS increment FROM sequence AS s",
		"CREATE SEQUENCE nocache",
		"ALTER SEQUENCE minvalue RESTART",
		"DROP SEQUENCE increment, nocycle",
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q): %v", sql, err)
		}
	}
}

// TestSequenceTruncationNoPanic parses every prefix of sequence DDL; each
// must return a result or a ParseError, never panic.
func TestSequenceTruncationNoPanic(t *testing.T) {
	for _, sql := range []string{
		"CREATE SEQUENCE IF NOT EXISTS db.s INCREMENT BY -2 START WITH +10 NO MINVALUE MAXVALUE = 9 NOCACHE CYCLE COMMENT 'x', ENGINE = InnoDB",
		"ALTER SEQUENCE IF EXISTS s RESTART WITH -5 NO CYCLE RESTART",
		"DROP SEQUENCE IF EXISTS a, db.b",
	} {
		for i := 0; i <= len(sql); i++ {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("Parse(%q) panicked: %v", sql[:i], r)
					}
				}()
				_, err := Parse(sql[:i])
				var pe *ParseError
				if err != nil && !errors.As(err, &pe) {
					t.Errorf("Parse(%q) returned %T, want *ParseError", sql[:i], err)
				}
			}()
		}
	}
}

// TestSetvalArgumentEndsAtItsNumber: what stands between the number and the `)` is not the number's.
func TestSetvalArgumentEndsAtItsNumber(t *testing.T) {
	sql := "SELECT SETVAL(s, 1 /* note */)"
	list, err := Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	call := list.Items[0].(*nodes.SelectStmt).TargetList[0].(*nodes.FuncCallExpr)
	loc := call.Args[1].(*nodes.IntLit).Loc
	if got := sql[loc.Start:loc.End]; got != "1" {
		t.Errorf("the argument covers %q, want %q", got, "1")
	}
}
