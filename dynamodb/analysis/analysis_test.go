package analysis

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/analysis"
)

// --- ValidateQuery ---

// checkValidateQuery checks that input parses, and is read-only and returns
// rows exactly when allowed.
func checkValidateQuery(t *testing.T, input string, allowed bool) {
	t.Helper()
	readOnly, returnsData, err := Engine.ValidateQuery(input)
	if err != nil || readOnly != allowed || returnsData != allowed {
		t.Errorf("ValidateQuery(%q) = %v, %v, %v, want %v, %v, nil", input, readOnly, returnsData, err, allowed, allowed)
	}
}

func TestValidateQuery_DQLAllowed(t *testing.T) {
	cases := []string{
		"SELECT * FROM t",
		"SELECT a, b FROM t WHERE x = 1",
		"SELECT * FROM t1 UNION SELECT * FROM t2",
		"SELECT * FROM t1 INTERSECT SELECT * FROM t2",
		"EXPLAIN SELECT * FROM t",
		"EXPLAIN UPDATE t SET a = 1", // EXPLAIN is always read-only
	}
	for _, input := range cases {
		input := input
		t.Run(input[:min(len(input), 30)], func(t *testing.T) {
			checkValidateQuery(t, input, true)
		})
	}
}

func TestValidateQuery_DMLRejected(t *testing.T) {
	cases := []struct {
		input string
	}{
		{"INSERT INTO t VALUE 1"},
		{"DELETE FROM t"},
		{"UPDATE t SET a = 1"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.input[:min(len(tc.input), 30)], func(t *testing.T) {
			checkValidateQuery(t, tc.input, false)
		})
	}
}

func TestValidateQuery_DDLRejected(t *testing.T) {
	cases := []struct {
		input string
	}{
		{"CREATE TABLE t"},
		{"DROP TABLE t"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.input[:min(len(tc.input), 30)], func(t *testing.T) {
			checkValidateQuery(t, tc.input, false)
		})
	}
}

func TestValidateQuery_EXECRejected(t *testing.T) {
	checkValidateQuery(t, "EXEC myProc", false)
}

func TestValidateQuery_ParseError(t *testing.T) {
	// Should propagate a parse error, not panic.
	readOnly, returnsData, err := Engine.ValidateQuery("SELECT FROM WHERE")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) || readOnly || returnsData {
		t.Fatalf("ValidateQuery(invalid SQL) = %v, %v, %v, want a syntax error", readOnly, returnsData, err)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
