package parser

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/mssql/ast"
)

// TestLexerLongIdentifierAcceptedForReviewLayer pins that mssql/parser's lexer
// accepts identifiers longer than SQL Server's 128-character limit rather than
// reporting a syntax error. The length limit is intentionally enforced by the
// review layer (mssql/review WT403 / NameTooLong) so users receive a named
// lint finding instead of a parse failure.
func TestLexerLongIdentifierAcceptedForReviewLayer(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
		sql  string
	}{
		{
			name: "bare_128",
			id:   strings.Repeat("a", 128),
			sql:  "SELECT " + strings.Repeat("a", 128),
		},
		{
			name: "bare_129",
			id:   strings.Repeat("a", 129),
			sql:  "SELECT " + strings.Repeat("a", 129),
		},
		{
			name: "bracketed_129",
			id:   strings.Repeat("b", 129),
			sql:  "SELECT [" + strings.Repeat("b", 129) + "]",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list, err := Parse(tc.sql)
			if err != nil {
				t.Fatalf("Parse(%q): unexpected error: %v", tc.sql, err)
			}
			if list == nil || len(list.Items) != 1 {
				t.Fatalf("Parse(%q): got %d statements, want 1", tc.sql, list.Len())
			}
			sel, ok := list.Items[0].(*ast.SelectStmt)
			if !ok || sel.TargetList == nil || len(sel.TargetList.Items) != 1 {
				t.Fatalf("Parse(%q): unexpected AST %#v", tc.sql, list.Items[0])
			}
			rt, ok := sel.TargetList.Items[0].(*ast.ResTarget)
			if !ok {
				t.Fatalf("Parse(%q): target = %T, want *ast.ResTarget", tc.sql, sel.TargetList.Items[0])
			}
			col, ok := rt.Val.(*ast.ColumnRef)
			if !ok || col.Column != tc.id {
				t.Fatalf("Parse(%q): column = %#v, want Column=%q", tc.sql, rt.Val, tc.id)
			}
		})
	}
}

// TestLexerUnicodeWhitespace pins that Unicode whitespace characters
// (WS_CHAR_WO_NEWLINE per TSql160.g) are treated as whitespace, not identifier
// characters. This matches SQL Server's behavior.
func TestLexerUnicodeWhitespace(t *testing.T) {
	// Unicode whitespace characters that should be treated as whitespace:
	// U+0085 (Next Line), U+00A0 (No-Break Space), U+1680 (Ogham Space Mark),
	// U+2000..U+200B (En Quad .. Zero Width Space), U+2028 (Line Separator),
	// U+2029 (Paragraph Separator), U+202F (Narrow No-Break Space),
	// U+205F (Medium Mathematical Space), U+3000 (Ideographic Space)
	whitespaceChars := []struct {
		name string
		char string
	}{
		{"U+0085_NextLine", "\u0085"},
		{"U+00A0_NoBreakSpace", "\u00a0"},
		{"U+1680_OghamSpaceMark", "\u1680"},
		{"U+2000_EnQuad", "\u2000"},
		{"U+2001_EmQuad", "\u2001"},
		{"U+2002_EnSpace", "\u2002"},
		{"U+2003_EmSpace", "\u2003"},
		{"U+2004_ThreePerEmSpace", "\u2004"},
		{"U+2005_FourPerEmSpace", "\u2005"},
		{"U+2006_SixPerEmSpace", "\u2006"},
		{"U+2007_FigureSpace", "\u2007"},
		{"U+2008_PunctuationSpace", "\u2008"},
		{"U+2009_ThinSpace", "\u2009"},
		{"U+200A_HairSpace", "\u200a"},
		{"U+200B_ZeroWidthSpace", "\u200b"},
		{"U+2028_LineSeparator", "\u2028"},
		{"U+2029_ParagraphSeparator", "\u2029"},
		{"U+202F_NarrowNoBreakSpace", "\u202f"},
		{"U+205F_MediumMathSpace", "\u205f"},
		{"U+3000_IdeographicSpace", "\u3000"},
	}

	for _, wc := range whitespaceChars {
		t.Run(wc.name, func(t *testing.T) {
			// Test 1: Whitespace between tokens should be skipped
			sql := "SELECT 1" + wc.char + "DELETE FROM t"
			list, err := Parse(sql)
			if err != nil {
				t.Fatalf("Parse(%q): unexpected error: %v", sql, err)
			}
			if list.Len() != 2 {
				t.Fatalf("Parse(%q): got %d statements, want 2", sql, list.Len())
			}

			// Test 2: Whitespace before identifier should be skipped
			sql = "SELECT" + wc.char + "col FROM t"
			list, err = Parse(sql)
			if err != nil {
				t.Fatalf("Parse(%q): unexpected error: %v", sql, err)
			}
			if list.Len() != 1 {
				t.Fatalf("Parse(%q): got %d statements, want 1", sql, list.Len())
			}
			sel := list.Items[0].(*ast.SelectStmt)
			col := sel.TargetList.Items[0].(*ast.ResTarget).Val.(*ast.ColumnRef)
			if col.Column != "col" {
				t.Errorf("Parse(%q): column = %q, want %q", sql, col.Column, "col")
			}

			// Test 3: Whitespace alone should not produce a token
			sql = wc.char
			list, err = Parse(sql)
			if err != nil {
				t.Fatalf("Parse(%q): unexpected error: %v", sql, err)
			}
			if list.Len() != 0 {
				t.Errorf("Parse(%q): got %d statements, want 0", sql, list.Len())
			}
		})
	}
}
