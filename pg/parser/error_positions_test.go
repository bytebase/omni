package parser

import (
	"errors"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestGrammarActionPositionsMatchPG pins where the refusals of gram.y's
// actions point. PostgreSQL 18 reports a position for errors 17 raised with
// none: an unknown partitioning strategy at its name (PartitionSpec passes
// @3 to parsePartitionStrategy, gram.y:4615 at REL_18_7), CREATE ASSERTION
// and CREATE OR REPLACE CONSTRAINT TRIGGER at their CREATE (@1, gram.y:6339
// and gram.y:6050), and an unknown JSON encoding at its name (@4,
// gram.y:17082). Each action runs when its rule is reduced, before the
// parser reads past it, so what follows does not move the error.
func TestGrammarActionPositionsMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		// parsePartitionStrategy compares the ColId as written, unquoted
		// or quoted, without case.
		{"CREATE TABLE t (a int) PARTITION BY lIsT (a)", true},
		{`CREATE TABLE t (a int) PARTITION BY "List" (a)`, true},
		{"CREATE TABLE t (a int) PARTITION BY /* c */ foo (a)", false},
		{`CREATE TABLE t (a int) PARTITION BY U&"\0066oo" (a)`, false},
		{`CREATE TABLE t (a int) PARTITION BY "ÿfoo" (a)`, false},
		{"CREATE TABLE t (a int) PARTITION BY foo (a) zzz", false},
		{"CREATE TABLE t (a int) PARTITION BY foo (a) WITH (fillfactor = 10)", false},
		{"CREATE TABLE t (a int) PARTITION BY foo ()", false},
		{"CREATE TEMP TABLE t (a int) PARTITION BY foo (a)", false},
		{"CREATE UNLOGGED TABLE t (a int) PARTITION BY foo (a)", false},
		{"CREATE TABLE t OF typ PARTITION BY foo (a)", false},
		{"CREATE TABLE t PARTITION OF p FOR VALUES IN (1) PARTITION BY foo (a)", false},
		{"CREATE SCHEMA s CREATE TABLE t (a int) PARTITION BY foo (a)", false},

		// CREATE ASSERTION is read whole, attributes checked, then refused.
		{"CREATE ASSERTION a CHECK (true)", false},
		{"  CREATE /* c */ ASSERTION a CHECK (true)", false},
		{"CREATE ASSERTION s.a CHECK (true) DEFERRABLE INITIALLY DEFERRED", false},
		{"CREATE ASSERTION a CHECK (true) NOT VALID zzz", false},
		{"CREATE ASSERTION a CHECK (true) NOT zzz", false},
		{"CREATE ASSERTION a CHECK (true) DEFERRABLE NOT DEFERRABLE", false},
		{"CREATE ASSERTION a CHECK (true) INITIALLY DEFERRED NOT DEFERRABLE", false},

		// CREATE OR REPLACE CONSTRAINT TRIGGER, in a schema element too.
		{"CREATE OR REPLACE CONSTRAINT TRIGGER a AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION a()", false},
		{"CREATE OR REPLACE CONSTRAINT TRIGGER a AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION a() zzz", false},
		{"CREATE OR REPLACE CONSTRAINT TRIGGER a AFTER INSERT ON a DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE PROCEDURE a()", false},
		{"CREATE SCHEMA s CREATE OR REPLACE CONSTRAINT TRIGGER a AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION a()", false},
		{"CREATE OR REPLACE TRIGGER a AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION a()", true},

		// json_format_clause, wherever a FORMAT JSON may stand.
		{`SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING "UTF8")`, true},
		{"SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING utf16)", true},
		{"SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING a zzz)", false},
		{`SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING U&"\0061")`, false},
		{"SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING ÿ)", false},
		{"SELECT JSON_OBJECT('a' : 1 FORMAT JSON ENCODING latin1)", false},
		{"SELECT JSON_OBJECT('a' : 1 RETURNING bytea FORMAT JSON ENCODING latin1)", false},
		{"SELECT JSON_ARRAY(1 FORMAT JSON ENCODING latin1)", false},
		{"SELECT JSON_ARRAY(1 RETURNING bytea FORMAT JSON ENCODING foo)", false},
		{"SELECT JSON('{}' FORMAT JSON ENCODING foo)", false},
		{"SELECT JSON_SERIALIZE('{}' RETURNING bytea FORMAT JSON ENCODING foo)", false},
		{"SELECT JSON_QUERY('{}', '$' RETURNING bytea FORMAT JSON ENCODING foo)", false},
		{"SELECT JSON_VALUE('{}' FORMAT JSON ENCODING foo, '$')", false},
		{"SELECT * FROM JSON_TABLE('{}' FORMAT JSON ENCODING foo, '$' COLUMNS (a int))", false},
		{"SELECT * FROM JSON_TABLE('{}', '$' COLUMNS (a bytea FORMAT JSON ENCODING foo PATH '$'))", false},
		{"SELECT JSON_OBJECTAGG('a' : 1 FORMAT JSON ENCODING foo)", false},
	})
}

// TestOuterOffsetResetsWithTies pins insertSelectOptions on an OFFSET
// written outside a parenthesized FETCH ... WITH TIES. PostgreSQL 18 dropped
// 17's "multiple limit options not allowed" and stores the outer clause's
// limit option, a count, over the inner WITH TIES: 18.7 runs such a query
// with no ties and prints a view of it as OFFSET 1 LIMIT 1. A parse by a
// release before 18 refuses it as 17.12 does, with no position, and takes
// the forms 17 took.
func TestOuterOffsetResetsWithTies(t *testing.T) {
	for _, tc := range []struct {
		sql     string
		offset  bool              // the statement keeps an offset
		option  nodes.LimitOption // the limit option it keeps
		refuses bool              // ParseRelease(17) refuses it, as 17.12 does
	}{
		{"(SELECT 1 ORDER BY 1 FETCH FIRST 1 ROW WITH TIES) OFFSET 1", true, nodes.LIMIT_OPTION_COUNT, true},
		{"(SELECT 1 ORDER BY 1 FETCH FIRST 1 ROW WITH TIES) OFFSET 1 ROWS", true, nodes.LIMIT_OPTION_COUNT, true},
		{"(SELECT 1 ORDER BY 1 FETCH FIRST 1 ROW WITH TIES) OFFSET 1 FOR UPDATE SKIP LOCKED", true, nodes.LIMIT_OPTION_COUNT, true},
		{"(SELECT 1 FETCH FIRST 1 ROW ONLY) OFFSET 1", true, nodes.LIMIT_OPTION_COUNT, false},
		{"(SELECT 1 ORDER BY 1 FETCH FIRST 1 ROW WITH TIES) FOR UPDATE SKIP LOCKED", false, nodes.LIMIT_OPTION_WITH_TIES, false},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			list, err := Parse(tc.sql)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			stmt := list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.SelectStmt)
			if stmt.LimitCount == nil {
				t.Errorf("LimitCount = nil, want the inner count")
			}
			if got := stmt.LimitOffset != nil; got != tc.offset {
				t.Errorf("LimitOffset set = %v, want %v", got, tc.offset)
			}
			if stmt.LimitOption != tc.option {
				t.Errorf("LimitOption = %v, want %v", stmt.LimitOption, tc.option)
			}

			_, err = ParseRelease(tc.sql, 17)
			if !tc.refuses {
				if err != nil {
					t.Errorf("ParseRelease(17): %v", err)
				}
				return
			}
			var pe *ParseError
			if !errors.As(err, &pe) || pe.Message != "multiple limit options not allowed" || pe.Position != -1 {
				t.Errorf("ParseRelease(17) = %v, want multiple limit options not allowed with no position", err)
			}
		})
	}
}
