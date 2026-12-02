package analysis

import "testing"

func TestPositionAt(t *testing.T) {
	script := "ab\r\nc\rdé😀x\nz"
	for _, tc := range []struct {
		offset int
		want   Position
	}{
		{-1, Position{1, 1}},
		{0, Position{1, 1}},
		{2, Position{1, 3}},
		{3, Position{2, 1}}, // between \r and \n
		{4, Position{2, 1}},
		{6, Position{3, 1}},
		{8, Position{3, 2}},  // inside é
		{9, Position{3, 3}},  // after é
		{11, Position{3, 3}}, // inside 😀
		{13, Position{3, 4}}, // after 😀
		{len(script), Position{4, 2}},
		{len(script) + 5, Position{4, 2}},
	} {
		if got := PositionAt(script, tc.offset); got != tc.want {
			t.Errorf("PositionAt(%d) = %+v, want %+v", tc.offset, got, tc.want)
		}
	}
	if got := (Position{1, 3}).Shift(Position{4, 5}); got != (Position{4, 7}) {
		t.Errorf("Shift first line = %+v", got)
	}
	if got := (Position{2, 3}).Shift(Position{4, 5}); got != (Position{5, 3}) {
		t.Errorf("Shift later line = %+v", got)
	}
}

func TestLSPRanges(t *testing.T) {
	script := "a😀\nbc"
	got := LSPRanges(script, []ByteRange{{0, 5}, {6, 8}, {1, 3}, {5, 2}, {0, 99}})
	want := []LSPRange{
		{Start: LSPPosition{0, 0}, End: LSPPosition{0, 3}},
		{Start: LSPPosition{1, 0}, End: LSPPosition{1, 2}},
		{Start: LSPPosition{0, 1}, End: LSPPosition{}},
	}
	if len(got) != len(want) {
		t.Fatalf("LSPRanges = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("range %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if LSPRanges(script, nil) != nil {
		t.Error("nil ranges should stay nil")
	}
}

func TestDiagnosticLSPRange(t *testing.T) {
	script := "SELECT 1;\nSELECT 你好 😀 x"
	for _, tc := range []struct {
		name string
		d    Diagnostic
		want LSPRange
	}{
		{"zero end marks one character", Diagnostic{Start: Position{2, 8}}, LSPRange{LSPPosition{1, 7}, LSPPosition{1, 8}}},
		{"surrogate pair counts two", Diagnostic{Start: Position{2, 8}, End: Position{2, 12}}, LSPRange{LSPPosition{1, 7}, LSPPosition{1, 12}}},
		{"zero start", Diagnostic{}, LSPRange{LSPPosition{0, 0}, LSPPosition{0, 1}}},
		{"line past the end", Diagnostic{Start: Position{9, 3}}, LSPRange{LSPPosition{1, 2}, LSPPosition{1, 3}}},
		{"column past the end", Diagnostic{Start: Position{1, 99}, End: Position{2, 99}}, LSPRange{LSPPosition{0, 9}, LSPPosition{1, 14}}},
	} {
		if got := tc.d.LSPRange(script); got != tc.want {
			t.Errorf("%s: LSPRange = %+v, want %+v", tc.name, got, tc.want)
		}
	}
	if got := (Diagnostic{Start: Position{1, 1}}).LSPRange(""); got != (LSPRange{End: LSPPosition{0, 1}}) {
		t.Errorf("empty script: LSPRange = %+v", got)
	}
}

func TestTrimStatement(t *testing.T) {
	if got := TrimStatement("\n  SELECT 1 ;; \n"); got != "SELECT 1" {
		t.Errorf("TrimStatement = %q", got)
	}
}

func TestPositionsMatchPositionAt(t *testing.T) {
	for _, script := range []string{"", "a", "ab\r\nc\rdé😀x\nz", "\r\r\n\n\r", "x\n", "\xff\xfe\r\n\xe2\x82", "a\r\n\r\nb😀\rc"} {
		positions := NewPositions(script)
		for _, order := range [][]int{ascending(len(script)), descending(len(script))} {
			for _, offset := range order {
				if got, want := positions.At(offset), PositionAt(script, offset); got != want {
					t.Errorf("%q: At(%d) = %+v, PositionAt = %+v", script, offset, got, want)
				}
			}
		}
	}
}

func ascending(n int) []int {
	offsets := make([]int, 0, n+3)
	for offset := -1; offset <= n+1; offset++ {
		offsets = append(offsets, offset)
	}
	return offsets
}

func descending(n int) []int {
	offsets := ascending(n)
	for i, j := 0, len(offsets)-1; i < j; i, j = i+1, j-1 {
		offsets[i], offsets[j] = offsets[j], offsets[i]
	}
	return offsets
}
