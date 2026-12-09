package review

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
)

func TestPosition(t *testing.T) {
	const sql = "SELECT 1;\n-- 你好 comment\r\nDELETE FROM t;"
	tests := []struct {
		name   string
		offset int
		line   int
		column int
	}{
		{"start", 0, 1, 1},
		{"inside first line", 7, 1, 8},
		{"newline byte itself", 9, 1, 10},
		{"first byte of second line", 10, 2, 1},
		{"before the first multi-byte rune", 13, 2, 4},
		{"second byte of a multi-byte rune stops before it", 14, 2, 4},
		{"third byte of the same rune gives the same column", 15, 2, 4},
		{"after the first multi-byte rune", 16, 2, 5},
		{"after two multi-byte runes", 19, 2, 6},
		{"carriage return ends the line", 27, 2, 14},
		{"newline after a carriage return starts the next line", 28, 3, 1},
		{"third line", 29, 3, 1},
		{"after the first rune of the third line", 30, 3, 2},
		{"end of input", len(sql), 3, 15},
		{"past the end clamps", len(sql) + 10, 3, 15},
		{"negative clamps", -1, 1, 1},
	}
	index := Index(sql)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line, column := Position(sql, tt.offset)
			if line != tt.line || column != tt.column {
				t.Fatalf("Position(%d) = %d:%d, want %d:%d", tt.offset, line, column, tt.line, tt.column)
			}
			if l, c := index.Position(tt.offset); l != line || c != column {
				t.Fatalf("Index.Position(%d) = %d:%d, Position = %d:%d", tt.offset, l, c, line, column)
			}
		})
	}
}

func TestPositionEmpty(t *testing.T) {
	if line, column := Position("", 0); line != 1 || column != 1 {
		t.Fatalf("Position(\"\", 0) = %d:%d, want 1:1", line, column)
	}
}

// TestIndexMatchesScan checks the indexed conversion against
// analysis.PositionAt at every byte offset: many short lines with blank
// lines, CRLF and lone CR, then one line far longer than a checkpoint
// interval whose 9-byte period puts checkpoint thresholds inside
// multi-byte runes.
func TestIndexMatchesScan(t *testing.T) {
	for _, sql := range []string{"", "\r", "\n", "\r\n", "\r\r\n\n\r", "a\r\n\r\nb𝄞\rc", "\xff\xfe\r\n\xe2\x82"} {
		assertScan(t, sql, Index(sql))
	}
	sql := strings.Repeat("a\n\nб𝄞\r\nSELECT '你好';\r\r", 20) + "\n\n" +
		strings.Repeat("你好abc", 4*checkpointBytes/9) + "\n" +
		strings.Repeat("𝄞", checkpointBytes)
	if n := 4 * checkpointBytes / 9 * 9; n <= 3*checkpointBytes {
		t.Fatalf("long line is %d bytes, not longer than three checkpoints", n)
	}
	index := Index(sql)
	if got, min := len(index.checkpointAt), len(sql)/(checkpointBytes+utf8.UTFMax); got < min {
		t.Fatalf("%d checkpoints for %d bytes, want at least %d", got, len(sql), min)
	}
	for i := 1; i < len(index.checkpointAt); i++ {
		if gap := index.checkpointAt[i] - index.checkpointAt[i-1]; gap < checkpointBytes || gap > checkpointBytes+utf8.UTFMax {
			t.Fatalf("checkpoint gap %d at %d", gap, i)
		}
	}
	assertScan(t, sql, index)
}

func assertScan(t *testing.T, sql string, index *Text) {
	t.Helper()
	for offset := 0; offset <= len(sql); offset++ {
		want := analysis.PositionAt(sql, offset)
		if l, c := index.Position(offset); l != want.Line || c != want.Column {
			t.Fatalf("%q offset %d: index gives %d:%d, analysis.PositionAt gives %d:%d", sql, offset, l, c, want.Line, want.Column)
		}
	}
}
