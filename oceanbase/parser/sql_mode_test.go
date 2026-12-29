package parser

import (
	"testing"

	"github.com/bytebase/omni/oceanbase/ast"
)

const singleQuotedBatch = `SELECT 'a\' AS s; SELECT 2 AS n -- '`
const doubleQuotedBatch = `SELECT 1 AS "a\"; SELECT 2 AS n -- "`

func TestSQLModeBoundaries(t *testing.T) {
	for _, mode := range []LexOptions{{}, {ANSIQuotes: true}, {NoBackslashEscapes: true}, {ANSIQuotes: true, NoBackslashEscapes: true}} {
		for _, sql := range []string{singleQuotedBatch, doubleQuotedBatch} {
			want := 1
			if mode.NoBackslashEscapes || (mode.ANSIQuotes && sql == doubleQuotedBatch) {
				want = 2
			}
			parts := mode.Split(sql)
			if len(parts) != want {
				t.Errorf("Split %q, mode %+v: %+v", sql, mode, parts)
			}
			n := 0
			for _, tok := range mode.Tokenize(sql) {
				if tok.Type == kwSELECT {
					n++
				}
			}
			if n != want {
				t.Errorf("Tokenize %q, mode %+v: %d SELECTs", sql, mode, n)
			}
			list, err := ParseWithOptions(sql, ParseOptions{Lex: mode})
			if err != nil || len(list.Items) != want {
				t.Errorf("Parse %q, mode %+v: %v, %v", sql, mode, list, err)
			}
		}
	}
}

type quotingSession struct{ noEscapes bool }

func (*quotingSession) ANSIQuotes() bool           { return false }
func (s *quotingSession) NoBackslashEscapes() bool { return s.noEscapes }
func (s *quotingSession) Exec(n ast.Node, _ string) {
	if _, ok := n.(*ast.SetStmt); ok {
		s.noEscapes = !s.noEscapes
	}
}

func TestSQLModeChangesBetweenSegments(t *testing.T) {
	sql := "SET sql_mode='NO_BACKSLASH_ESCAPES'; " + singleQuotedBatch + "\n; SET sql_mode=''; " + singleQuotedBatch
	list, err := ParseInSession(sql, &quotingSession{})
	if err != nil || len(list.Items) != 5 {
		t.Fatalf("ParseInSession: %v, %v", list, err)
	}
	loc := list.Items[2].GetLoc()
	if got := sql[loc.Start:loc.End]; got != "SELECT 2 AS n" {
		t.Errorf("second SELECT: %q", got)
	}
}
