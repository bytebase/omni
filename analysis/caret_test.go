package analysis

import "testing"

func TestCaretOffset(t *testing.T) {
	for _, tc := range []struct {
		name         string
		script       string
		line, column int
		want         int
	}{
		{"start", "abc", 1, 0, 0},
		{"later line", "ab\ncd", 2, 1, 4},
		{"a character outside the BMP is two units", "'😀', x", 1, 6, 8},
		{"a column inside one ends after it", "😀x", 1, 1, 4},
		{"a multi-byte character is one unit", "é x", 1, 2, 3},
		{"past the line's end stops at its newline", "abc\ndef", 1, 99, 3},
		{"past the last line", "abc\ndef", 9, 0, 7},
		{"invalid UTF-8 is a unit a byte", "\xff\xffx", 1, 2, 2},
	} {
		if got := CaretOffset(tc.script, tc.line, tc.column); got != tc.want {
			t.Errorf("%s: CaretOffset(%q, %d, %d) = %d, want %d", tc.name, tc.script, tc.line, tc.column, got, tc.want)
		}
	}
}
