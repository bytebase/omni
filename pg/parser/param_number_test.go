package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestParamNumber pins the number a $n parameter carries up to int32's
// largest, with leading zeros, which pg_strtoint32_safe reads.
func TestParamNumber(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want int
	}{
		{"SELECT $1", 1},
		{"SELECT $0", 0},
		{"SELECT $2147483647", 2147483647},
		{"SELECT $00000000002147483647", 2147483647},
	} {
		var got *nodes.ParamRef
		nodes.Inspect(parseOneStmt(t, tc.sql), func(n nodes.Node) bool {
			if p, ok := n.(*nodes.ParamRef); ok {
				got = p
			}
			return true
		})
		if got == nil || got.Number != tc.want {
			t.Errorf("%s: ParamRef = %+v, want number %d", tc.sql, got, tc.want)
		}
	}
}

// TestParamNumberMatchesPG holds the scanner's {param} rule to the parser
// pin's: PostgreSQL 18 reads the number with pg_strtoint32_safe and refuses
// one past int32 with "parameter number too large" at the '$' (scan.l:994 at
// REL_18_7), wherever the parameter stands; 17 wrapped it. {param_junk}, the
// longer match, still wins when an identifier follows.
func TestParamNumberMatchesPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"SELECT $2147483647", true},
		{"SELECT $00000000002147483647", true},
		{"SELECT $0", true},
		{"PREPARE p(int) AS SELECT $2147483647", true},
		{"SELECT $2147483648", false},
		{"SELECT $00000000002147483648", false},
		{"SELECT $4294967297", false},
		{"SELECT $99999999999999999999999", false},
		{"SELECT 1 + $2147483648", false},
		{"SELECT $2147483648::int", false},
		{"SELECT $2147483648.5", false},
		{"SELECT $2147483648 /* c */", false},
		{"PREPARE p AS SELECT $2147483648", false},
		{"SELECT $2147483648abc", false},
		{"SELECT $2147483648_", false},
		{"SELECT $1abc", false},
		{"SELECT $1.5", false},
	})
}
