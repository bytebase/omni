package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
)

func TestDiagnose(t *testing.T) {
	at := func(line, column int) analysis.Position { return analysis.Position{Line: line, Column: column} }
	for _, tc := range []struct {
		name, script string
		want         []analysis.Diagnostic
	}{
		{"nothing", "", nil},
		{"comments and delimiters", "-- a\n;;/* b */", nil},
		{"valid script", "SELECT 1;\nBEGIN DECLARE x INT; SET x = 1; END;\nSELECT a:b.c FROM t |> LIMIT 1", nil},
		{"the word", "SELECT * FFROM t", []analysis.Diagnostic{
			{Start: at(1, 16), End: at(1, 17), Message: `unexpected trailing token "t"`},
		}},
		{"each statement, the valid ones between them left out", "SELECT a IS foo;\nSELECT 1;\n  CREATE TABEL t (a INT);", []analysis.Diagnostic{
			{Start: at(1, 13), End: at(1, 16), Message: `expected NULL, TRUE, FALSE, UNKNOWN or DISTINCT FROM after IS, got "foo"`},
			{Start: at(3, 10), End: at(3, 15), Message: `unexpected token "TABEL" after CREATE`},
		}},
		{"columns count code points", "SELECT '数据😀' x y", []analysis.Diagnostic{
			{Start: at(1, 16), End: at(1, 17), Message: `unexpected trailing token "y"`},
		}},
		{"the last token where the input ends", "SELECT * FROM t WHERE a =\n\n-- to do\n", []analysis.Diagnostic{
			{Start: at(1, 25), End: at(1, 26), Message: "unexpected end of input in expression"},
		}},
		{"the delimiter where the statement ends", "SELECT * FROM t WHERE a =;\nSELECT 1", []analysis.Diagnostic{
			{Start: at(1, 26), End: at(1, 27), Message: `unexpected token ";" in expression`},
		}},
		{"unclosed comment", "SELECT 1;\nSELECT 2 /* x", []analysis.Diagnostic{
			{Start: at(2, 10), Message: "unclosed block comment"},
		}},
		{"unclosed string", "SELECT 1;\nSELECT 'x", []analysis.Diagnostic{
			{Start: at(2, 8), Message: "unterminated string literal: missing closing '"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Engine.Diagnose(tc.script)
			require.NotNil(t, got)
			require.ElementsMatch(t, tc.want, got)
		})
	}
}

func TestStatementRanges(t *testing.T) {
	pos := func(line, character uint32) analysis.LSPPosition {
		return analysis.LSPPosition{Line: line, Character: character}
	}
	for _, tc := range []struct {
		name, script string
		want         []analysis.LSPRange
	}{
		{"nothing", " \n;\n-- a\n", nil},
		{"spaces around", "\n  SELECT 1 ;\n\n SELECT 2\n\n", []analysis.LSPRange{
			{Start: pos(1, 2), End: pos(1, 12)},
			{Start: pos(3, 1), End: pos(3, 9)},
		}},
		{"comments", "-- one\nSELECT 1; -- end\n/* two */ SELECT 2;\n-- tail\n", []analysis.LSPRange{
			{Start: pos(0, 0), End: pos(1, 16)},
			{Start: pos(2, 0), End: pos(2, 19)},
		}},
		{"a script is one statement", "BEGIN\nSELECT 1;\nSELECT 2;\nEND;\nSELECT 3", []analysis.LSPRange{
			{Start: pos(0, 0), End: pos(3, 4)},
			{Start: pos(4, 0), End: pos(4, 8)},
		}},
		{"a statement that does not parse", "SELECT FROM WHERE;SELECT '😀;'", []analysis.LSPRange{
			{Start: pos(0, 0), End: pos(0, 18)},
			{Start: pos(0, 18), End: pos(0, 30)},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, Engine.StatementRanges(tc.script))
		})
	}
}
