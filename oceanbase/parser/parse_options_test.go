package parser

import (
	"errors"
	"strings"
	"testing"
)

func TestParseNestingOption(t *testing.T) {
	const prefix = "SELECT 1; SELECT "
	sql := prefix + strings.Repeat("(", 32) + "1" + strings.Repeat(")", 32)
	for _, limit := range []int{8, 0, 64, 8, -1} {
		_, err := ParseWithOptions(sql, ParseOptions{MaxNestingDepth: limit})
		if limit == 8 {
			var pe *ParseError
			if !errors.As(err, &pe) || !isNestingError(err) || pe.Position < len(prefix) {
				t.Errorf("limit %d: want nesting error in second statement, got %v", limit, err)
			}
		} else if err != nil {
			t.Errorf("limit %d: %v", limit, err)
		}
	}
	if _, err := Parse(sql); err != nil {
		t.Fatal(err)
	}
	p := Parser{depth: maxNestingDepth, nestingLimit: maxNestingDepth + 1}
	if !isNestingError(p.enterNesting()) {
		t.Error("option raised the default limit")
	}
}

func TestRestartPreservesNestingLimit(t *testing.T) {
	sql := "/*! FROM */ SELECT " + strings.Repeat("(", 32) + "1" + strings.Repeat(")", 32)
	if _, err := Parse(sql); err != nil {
		t.Fatal(err)
	}
	_, err := ParseWithOptions(sql, ParseOptions{MaxNestingDepth: 8})
	if !isNestingError(err) {
		t.Fatalf("want nesting error on retry, got %v", err)
	}
}
