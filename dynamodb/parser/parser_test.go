package parser

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/dynamodb/ast"
	"github.com/bytebase/omni/enginetest/astdump"
)

// update regenerates golden files. Run with -update to refresh.
var update = flag.Bool("update", false, "update golden files")

// TestParser_Machinery verifies the low-level token buffer helpers
// without any expression parsing. Each case constructs a Parser
// directly and drives the helpers through their state transitions.
func TestParser_Machinery(t *testing.T) {
	t.Run("new_parser_primes_cur", func(t *testing.T) {
		p := NewParser("foo")
		if p.cur.Type != tokIDENT {
			t.Errorf("cur.Type = %d, want tokIDENT", p.cur.Type)
		}
		if p.cur.Str != "foo" {
			t.Errorf("cur.Str = %q, want %q", p.cur.Str, "foo")
		}
	})

	t.Run("advance_moves_cur_forward", func(t *testing.T) {
		p := NewParser("foo bar")
		if p.peek().Str != "foo" {
			t.Errorf("first peek() = %q, want foo", p.peek().Str)
		}
		p.advance()
		if p.peek().Str != "bar" {
			t.Errorf("second peek() = %q, want bar", p.peek().Str)
		}
		if p.prev.Str != "foo" {
			t.Errorf("prev.Str = %q, want foo", p.prev.Str)
		}
	})

	t.Run("peek_next_lookahead", func(t *testing.T) {
		p := NewParser("foo bar baz")
		if p.peek().Str != "foo" {
			t.Errorf("peek() = %q, want foo", p.peek().Str)
		}
		if p.peekNext().Str != "bar" {
			t.Errorf("peekNext() = %q, want bar", p.peekNext().Str)
		}
		if p.peek().Str != "foo" {
			t.Errorf("peek() after peekNext = %q, want foo", p.peek().Str)
		}
		if p.peekNext().Str != "bar" {
			t.Errorf("second peekNext() = %q, want bar", p.peekNext().Str)
		}
		p.advance()
		if p.peek().Str != "bar" {
			t.Errorf("peek() after advance = %q, want bar", p.peek().Str)
		}
		if p.peekNext().Str != "baz" {
			t.Errorf("peekNext() after advance = %q, want baz", p.peekNext().Str)
		}
	})

	t.Run("match_consumes_on_hit", func(t *testing.T) {
		p := NewParser("AND OR")
		if !p.match(tokAND) {
			t.Errorf("match(tokAND) returned false")
		}
		if p.cur.Type != tokOR {
			t.Errorf("cur.Type after match = %d, want tokOR", p.cur.Type)
		}
		if p.match(tokAND) {
			t.Errorf("match(tokAND) returned true for non-matching token")
		}
		if p.match(tokOR, tokAND) {
			if p.cur.Type != tokEOF {
				t.Errorf("cur.Type after match = %d, want tokEOF", p.cur.Type)
			}
		} else {
			t.Errorf("match(tokOR, tokAND) returned false when tokOR was cur")
		}
	})

	t.Run("expect_returns_error_on_miss", func(t *testing.T) {
		p := NewParser("foo")
		_, err := p.expect(tokCOMMA)
		if err == nil {
			t.Fatal("expect(tokCOMMA) returned nil error on non-matching token")
		}
		perr, ok := err.(*ParseError)
		if !ok {
			t.Fatalf("error type = %T, want *ParseError", err)
		}
		if !strings.Contains(perr.Message, "expected") {
			t.Errorf("error message = %q, want to contain 'expected'", perr.Message)
		}
		if perr.Position != 0 {
			t.Errorf("error Loc.Start = %d, want 0", perr.Position)
		}
	})

	t.Run("expect_consumes_on_hit", func(t *testing.T) {
		p := NewParser("foo, bar")
		tok, err := p.expect(tokIDENT)
		if err != nil {
			t.Fatalf("expect(tokIDENT) error: %v", err)
		}
		if tok.Str != "foo" {
			t.Errorf("expect returned %q, want foo", tok.Str)
		}
		if p.cur.Type != tokCOMMA {
			t.Errorf("cur.Type after expect = %d, want tokCOMMA", p.cur.Type)
		}
	})

	t.Run("lexer_error_propagation", func(t *testing.T) {
		p := NewParser("'unclosed")
		if p.cur.Type != tokEOF {
			t.Errorf("cur.Type = %d, want tokEOF for unterminated string", p.cur.Type)
		}
		err := p.checkLexerErr()
		if err == nil {
			t.Fatal("checkLexerErr returned nil, want lexer error")
		}
		perr, ok := err.(*ParseError)
		if !ok {
			t.Fatalf("error type = %T, want *ParseError", err)
		}
		if !strings.Contains(perr.Message, "unterminated string literal") {
			t.Errorf("error message = %q, want to contain 'unterminated string literal'", perr.Message)
		}
	})

	t.Run("parse_symbol_primitive_bare", func(t *testing.T) {
		p := NewParser("foo")
		name, caseSensitive, loc, err := p.parseSymbolPrimitive()
		if err != nil {
			t.Fatalf("parseSymbolPrimitive error: %v", err)
		}
		if name != "foo" {
			t.Errorf("name = %q, want foo", name)
		}
		if caseSensitive {
			t.Error("caseSensitive = true, want false for bare ident")
		}
		if loc.Start != 0 || loc.End != 3 {
			t.Errorf("loc = %+v, want {0, 3}", loc)
		}
	})

	t.Run("parse_symbol_primitive_quoted", func(t *testing.T) {
		p := NewParser(`"Foo"`)
		name, caseSensitive, _, err := p.parseSymbolPrimitive()
		if err != nil {
			t.Fatalf("parseSymbolPrimitive error: %v", err)
		}
		if name != "Foo" {
			t.Errorf("name = %q, want Foo", name)
		}
		if !caseSensitive {
			t.Error("caseSensitive = false, want true for quoted ident")
		}
	})

	t.Run("parse_var_ref_bare", func(t *testing.T) {
		p := NewParser("foo")
		expr, err := p.parseVarRef()
		if err != nil {
			t.Fatalf("parseVarRef error: %v", err)
		}
		v, ok := expr.(*ast.VarRef)
		if !ok {
			t.Fatalf("parseVarRef returned %T, want *ast.VarRef", expr)
		}
		if v.Name != "foo" || v.AtPrefixed || v.CaseSensitive {
			t.Errorf("VarRef = %+v, want {Name:foo AtPrefixed:false CaseSensitive:false}", v)
		}
	})

	t.Run("parse_var_ref_at_prefixed", func(t *testing.T) {
		p := NewParser("@x")
		expr, err := p.parseVarRef()
		if err != nil {
			t.Fatalf("parseVarRef error: %v", err)
		}
		v, ok := expr.(*ast.VarRef)
		if !ok {
			t.Fatalf("parseVarRef returned %T, want *ast.VarRef", expr)
		}
		if v.Name != "x" || !v.AtPrefixed {
			t.Errorf("VarRef = %+v, want {Name:x AtPrefixed:true}", v)
		}
	})

	t.Run("parse_var_ref_quoted", func(t *testing.T) {
		p := NewParser(`"Foo"`)
		expr, err := p.parseVarRef()
		if err != nil {
			t.Fatalf("parseVarRef error: %v", err)
		}
		v, ok := expr.(*ast.VarRef)
		if !ok {
			t.Fatalf("parseVarRef returned %T, want *ast.VarRef", expr)
		}
		if v.Name != "Foo" || !v.CaseSensitive {
			t.Errorf("VarRef = %+v, want {Name:Foo CaseSensitive:true}", v)
		}
	})
}

// TestParseType exhaustively tests parseType across the 30+ type
// forms in PartiQLParser.g4's `type` rule. Uses direct table-driven
// assertions because TypeRef is a leaf node (no child recursion) and
// inline expected values are clearer than filesystem goldens for
// exhaustive enumeration.
func TestParseType(t *testing.T) {
	cases := []struct {
		name       string
		input      string
		wantName   string
		wantArgs   []int
		wantWithTZ bool
	}{
		// Atomic types.
		{"null", "NULL", "NULL", nil, false},
		{"bool", "BOOL", "BOOL", nil, false},
		{"boolean", "BOOLEAN", "BOOLEAN", nil, false},
		{"smallint", "SMALLINT", "SMALLINT", nil, false},
		{"int2", "INT2", "INT2", nil, false},
		{"integer2", "INTEGER2", "INTEGER2", nil, false},
		{"int4", "INT4", "INT4", nil, false},
		{"integer4", "INTEGER4", "INTEGER4", nil, false},
		{"int8", "INT8", "INT8", nil, false},
		{"integer8", "INTEGER8", "INTEGER8", nil, false},
		{"int", "INT", "INT", nil, false},
		{"integer", "INTEGER", "INTEGER", nil, false},
		{"bigint", "BIGINT", "BIGINT", nil, false},
		{"real", "REAL", "REAL", nil, false},
		{"timestamp", "TIMESTAMP", "TIMESTAMP", nil, false},
		{"missing", "MISSING", "MISSING", nil, false},
		{"string", "STRING", "STRING", nil, false},
		{"symbol", "SYMBOL", "SYMBOL", nil, false},
		{"blob", "BLOB", "BLOB", nil, false},
		{"clob", "CLOB", "CLOB", nil, false},
		{"date", "DATE", "DATE", nil, false},
		{"struct", "STRUCT", "STRUCT", nil, false},
		{"tuple", "TUPLE", "TUPLE", nil, false},
		{"list", "LIST", "LIST", nil, false},
		{"sexp", "SEXP", "SEXP", nil, false},
		{"bag", "BAG", "BAG", nil, false},
		{"any", "ANY", "ANY", nil, false},

		// Two-token DOUBLE PRECISION.
		{"double_precision", "DOUBLE PRECISION", "DOUBLE PRECISION", nil, false},

		// Parameterized single-arg types.
		{"char", "CHAR", "CHAR", nil, false},
		{"char_n", "CHAR(10)", "CHAR", []int{10}, false},
		{"character_n", "CHARACTER(20)", "CHARACTER", []int{20}, false},
		{"varchar", "VARCHAR", "VARCHAR", nil, false},
		{"varchar_n", "VARCHAR(255)", "VARCHAR", []int{255}, false},
		{"float", "FLOAT", "FLOAT", nil, false},
		{"float_p", "FLOAT(53)", "FLOAT", []int{53}, false},

		// CHARACTER VARYING two-token form.
		{"character_varying", "CHARACTER VARYING", "CHARACTER VARYING", nil, false},
		{"character_varying_n", "CHARACTER VARYING(80)", "CHARACTER VARYING", []int{80}, false},

		// Parameterized two-arg types.
		{"decimal", "DECIMAL", "DECIMAL", nil, false},
		{"decimal_p", "DECIMAL(10)", "DECIMAL", []int{10}, false},
		{"decimal_p_s", "DECIMAL(10,2)", "DECIMAL", []int{10, 2}, false},
		{"dec_p_s", "DEC(5,0)", "DEC", []int{5, 0}, false},
		{"numeric_p_s", "NUMERIC(18,4)", "NUMERIC", []int{18, 4}, false},

		// TIME with precision and WITH TIME ZONE.
		{"time", "TIME", "TIME", nil, false},
		{"time_p", "TIME(6)", "TIME", []int{6}, false},
		{"time_wtz", "TIME WITH TIME ZONE", "TIME", nil, true},
		{"time_p_wtz", "TIME(3) WITH TIME ZONE", "TIME", []int{3}, true},

		// Custom types (symbolPrimitive fallback).
		{"custom_ident", "MyType", "MyType", nil, false},
		{"custom_quoted", `"MyType"`, "MyType", nil, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			typeRef, err := p.parseType()
			if err != nil {
				t.Fatalf("parseType error: %v", err)
			}
			if typeRef.Name != tc.wantName {
				t.Errorf("Name = %q, want %q", typeRef.Name, tc.wantName)
			}
			if !intSliceEq(typeRef.Args, tc.wantArgs) {
				t.Errorf("Args = %v, want %v", typeRef.Args, tc.wantArgs)
			}
			if typeRef.WithTimeZone != tc.wantWithTZ {
				t.Errorf("WithTimeZone = %v, want %v", typeRef.WithTimeZone, tc.wantWithTZ)
			}
		})
	}
}

func intSliceEq(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestParser_Goldens iterates every .partiql file under
// testdata/parser-foundation/ and compares the parser's pretty-printed
// output (via astdump.String) against the matching .golden file.
//
// Run with `go test -update -run TestParser_Goldens ./dynamodb/parser/...`
// to regenerate goldens after intentional AST shape changes.
func TestParser_Goldens(t *testing.T) {
	files, err := filepath.Glob("testdata/parser-foundation/*.partiql")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no golden inputs found under testdata/parser-foundation/")
	}
	for _, inPath := range files {
		name := strings.TrimSuffix(filepath.Base(inPath), ".partiql")
		t.Run(name, func(t *testing.T) {
			input, err := os.ReadFile(inPath)
			if err != nil {
				t.Fatal(err)
			}
			p := NewParser(string(input))
			expr, err := p.ParseExpr()
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got := astdump.String(expr)
			goldenPath := strings.TrimSuffix(inPath, ".partiql") + ".golden"
			if *update {
				if err := os.WriteFile(goldenPath, []byte(got+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("golden file missing: %s (run with -update to create)", goldenPath)
			}
			if got+"\n" != string(want) {
				t.Errorf("AST mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
			}
		})
	}
}

// TestParser_AWSCorpus loads every .partiql file from
// testdata/aws-corpus/, filters out the 2 known-bad syntax-skeleton
// files, and asserts each one either (a) fully parses or (b) hits a
// deferred-feature stub error. Any other error (or a panic) indicates
// a parser bug.
//
// At foundation milestone (DAG node 4), most corpus files start with
// SELECT and hit the parser-select stub — that's expected. The
// summary log reports how many fully parsed vs stubbed.
func TestParser_AWSCorpus(t *testing.T) {
	skip := map[string]bool{
		"select-001.partiql": true, // syntax skeleton (bracket placeholders)
		"insert-002.partiql": true, // syntax skeleton (backtick placeholders)
	}
	files, err := filepath.Glob("testdata/aws-corpus/*.partiql")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no AWS corpus files found under testdata/aws-corpus/")
	}
	var fullyParsed, stubbed, skipped int
	for _, f := range files {
		name := filepath.Base(f)
		if skip[name] {
			skipped++
			continue
		}
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			p := NewParser(string(data))
			_, err = p.ParseExpr()
			if err == nil {
				fullyParsed++
				return
			}
			if !strings.Contains(err.Error(), "deferred to") {
				t.Errorf("unexpected parse error (not a deferred-feature stub): %v", err)
				return
			}
			stubbed++
		})
	}
	t.Logf("AWS corpus: %d fully parsed, %d stubbed, %d skipped",
		fullyParsed, stubbed, skipped)
}

// TestParser_StmtGoldens iterates every .partiql file under
// testdata/parser-ddl/, testdata/parser-select/, and testdata/parser-dml/
// and compares ParseStatement output (via astdump.String) against the
// matching .golden file.
//
// Run with `go test -update -run TestParser_StmtGoldens ./dynamodb/parser/...`
// to regenerate goldens after intentional AST shape changes.
func TestParser_StmtGoldens(t *testing.T) {
	dirs := []string{
		"testdata/parser-ddl",
		"testdata/parser-select",
		"testdata/parser-dml",
	}
	var allFiles []string
	for _, dir := range dirs {
		files, err := filepath.Glob(dir + "/*.partiql")
		if err != nil {
			t.Fatal(err)
		}
		allFiles = append(allFiles, files...)
	}
	if len(allFiles) == 0 {
		t.Fatal("no golden inputs found")
	}
	for _, inPath := range allFiles {
		name := strings.TrimSuffix(filepath.Base(inPath), ".partiql")
		t.Run(name, func(t *testing.T) {
			input, err := os.ReadFile(inPath)
			if err != nil {
				t.Fatal(err)
			}
			p := NewParser(string(input))
			stmt, err := p.ParseStatement()
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got := astdump.String(stmt)
			goldenPath := strings.TrimSuffix(inPath, ".partiql") + ".golden"
			if *update {
				if err := os.WriteFile(goldenPath, []byte(got+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("golden file missing: %s (run with -update to create)", goldenPath)
			}
			if got+"\n" != string(want) {
				t.Errorf("AST mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
			}
		})
	}
}

// TestParser_DDLErrors verifies that malformed DDL statements produce
// the expected parse errors.
func TestParser_DDLErrors(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantErrIn string
	}{
		{
			name:      "create_alone",
			input:     "CREATE",
			wantErrIn: "expected TABLE or INDEX after CREATE",
		},
		{
			name:      "create_unknown_keyword",
			input:     "CREATE SLAB t",
			wantErrIn: "expected TABLE or INDEX after CREATE",
		},
		{
			name:      "drop_alone",
			input:     "DROP",
			wantErrIn: "expected TABLE or INDEX after DROP",
		},
		{
			name:      "drop_unknown_keyword",
			input:     "DROP SLAB t",
			wantErrIn: "expected TABLE or INDEX after DROP",
		},
		{
			name:      "drop_index_missing_on",
			input:     "DROP INDEX idx t",
			wantErrIn: "expected ON",
		},
		{
			name:      "create_index_missing_paren",
			input:     "CREATE INDEX ON t name",
			wantErrIn: "expected PAREN_LEFT",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			_, err := p.ParseStatement()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantErrIn) {
				t.Errorf("error = %q, want to contain %q", err.Error(), tc.wantErrIn)
			}
		})
	}
}

// TestParser_DMLErrors verifies that malformed DML statements produce
// the expected parse errors.
func TestParser_DMLErrors(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantErrIn string
	}{
		{
			name:      "insert_missing_into",
			input:     "INSERT t VALUE 1",
			wantErrIn: "expected INTO",
		},
		{
			name:      "insert_missing_value_or_expr",
			input:     "INSERT INTO",
			wantErrIn: "expected identifier",
		},
		{
			name:      "delete_missing_from",
			input:     "DELETE WHERE x = 1",
			wantErrIn: "expected FROM",
		},
		{
			name:      "update_missing_set",
			input:     "UPDATE t WHERE x = 1",
			wantErrIn: "expected SET",
		},
		{
			name:      "replace_missing_into",
			input:     "REPLACE t {'id': 1}",
			wantErrIn: "expected INTO",
		},
		{
			name:      "upsert_missing_into",
			input:     "UPSERT t {'id': 1}",
			wantErrIn: "expected INTO",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			_, err := p.ParseStatement()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantErrIn) {
				t.Errorf("error = %q, want to contain %q", err.Error(), tc.wantErrIn)
			}
		})
	}
}

// TestParser_Errors is the consolidated error-case test. It covers:
//
//  1. Deferred-feature stubs — one case per stub owner node, locking
//     in the exact error message for the grep contract (future DAG
//     node implementers grep for "deferred to parser-<name>" to find
//     their work items).
//  2. Real syntax errors — malformed inputs the parser must reject.
//
// This test replaces the per-task TestParser_Stubs_Task9 and
// TestParser_Stubs_Task10 stubs from earlier in the plan.
func TestParser_Errors(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantErrIn string
	}{
		// --- Deferred-feature stubs (one per owner node) ---
		{
			name:      "insert_stub",
			input:     "INSERT INTO t VALUE 1",
			wantErrIn: "INSERT is deferred to parser-dml (DAG node 6)",
		},
		{
			name:      "update_stub",
			input:     "UPDATE t SET x = 1",
			wantErrIn: "UPDATE is deferred to parser-dml (DAG node 6)",
		},
		{
			name:      "delete_stub",
			input:     "DELETE FROM t",
			wantErrIn: "DELETE is deferred to parser-dml (DAG node 6)",
		},
		// Note: the LAG/LEAD window-function deferred-stub case that
		// previously lived here was removed when DAG node 13 (parser-window)
		// implemented those forms. Their positive, negative, golden, and
		// round-trip coverage now lives in window_test.go. (`LAG(x)` without
		// OVER is now a real parse error — "expected OVER" — since the
		// windowFunction grammar makes the OVER clause mandatory.)
		// Note: the CAST/SUBSTRING/COALESCE/LIST deferred-stub cases that
		// previously lived here were removed when DAG node 15b
		// (parser-builtins-typed) implemented those forms. Their positive
		// and negative coverage now lives in builtins_typed_test.go.
		// Likewise the COUNT/SUM/AVG/MIN/MAX aggregate stub case was removed
		// when DAG node 14 (parser-aggregates) implemented those forms;
		// coverage now lives in aggregate_test.go.
		// And the graph_match_stub case was removed when DAG node 16
		// (parser-graph) implemented GPML MATCH; its positive and negative
		// coverage now lives in graph_test.go.
		// Note: the DATE/TIME deferred-stub cases that previously lived
		// here were removed when DAG node 18 (parser-datetime-literals)
		// implemented those forms. Their positive, negative, and golden
		// coverage now lives in datetime_literals_test.go. The TIMESTAMP
		// literal form is rejected (not a PartiQL literal) — covered by
		// TestDateTimeLiteral_Reject/timestamp_literal there.

		// --- Real syntax errors ---
		{
			name:      "case_no_when",
			input:     "CASE 1 + 1 END",
			wantErrIn: "CASE expression requires at least one WHEN clause",
		},
		{
			name:      "case_unclosed",
			input:     "CASE WHEN x > 0 THEN 1",
			wantErrIn: "expected END",
		},
		{
			name:      "case_missing_then",
			input:     "CASE WHEN x > 0",
			wantErrIn: "expected THEN",
		},
		{
			name:      "unclosed_paren",
			input:     "(1 + 2",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "unclosed_array",
			input:     "[1, 2",
			wantErrIn: "expected BRACKET_RIGHT",
		},
		{
			name:      "unclosed_bag",
			input:     "<<1, 2",
			wantErrIn: "expected ANGLE_DOUBLE_RIGHT",
		},
		{
			name:      "unclosed_tuple",
			input:     "{'a': 1",
			wantErrIn: "expected BRACE_RIGHT",
		},
		{
			name:      "tuple_missing_colon",
			input:     "{'a' 1}",
			wantErrIn: "expected COLON",
		},
		{
			name:      "between_missing_and",
			input:     "a BETWEEN 1 10",
			wantErrIn: "expected AND",
		},
		// Note: the former "is_invalid_type" case asserted `a IS INT` must
		// error ("IS predicate requires NULL, MISSING, TRUE, or FALSE"). That
		// was wrong — g4:486 is `lhs IS NOT? type` and the generated ANTLR
		// parser ACCEPTS `a IS INT` (INT is a type). The corrected accept/reject
		// coverage for the IS <type> predicate now lives in
		// is_in_predicate_test.go (TestIsPredicate_Accept / _Reject).
		{
			name:      "bare_comma",
			input:     ",",
			wantErrIn: "unexpected token",
		},
		{
			name:      "funcall_at_prefix",
			input:     "@foo(x)",
			wantErrIn: "@-prefix is not allowed before a function call",
		},
		{
			name:      "funcall_trailing_comma",
			input:     "foo(x,)",
			wantErrIn: "unexpected token",
		},
		{
			name:      "funcall_unclosed",
			input:     "foo(x",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "funcall_leading_comma",
			input:     "foo(,)",
			wantErrIn: "unexpected token",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			_, err := p.ParseExpr()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantErrIn) {
				t.Errorf("error = %q, want to contain %q", err.Error(), tc.wantErrIn)
			}
		})
	}
}

// TestParser_SelectErrors verifies that malformed SELECT statements
// produce the expected parse errors.
func TestParser_SelectErrors(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantErrIn string
	}{
		{
			name:      "select_missing_from",
			input:     "SELECT *",
			wantErrIn: "expected FROM",
		},
		{
			name:      "join_missing_on",
			input:     "SELECT * FROM t1 INNER JOIN t2",
			wantErrIn: "expected ON after JOIN",
		},
		{
			name:      "order_by_missing_by",
			input:     "SELECT * FROM t ORDER a",
			wantErrIn: "expected BY",
		},
		{
			name:      "nulls_missing_direction",
			input:     "SELECT * FROM t ORDER BY a NULLS MAYBE",
			wantErrIn: "expected FIRST or LAST after NULLS",
		},
		// LET clause rejects (letBinding requires `expr AS symbolPrimitive`;
		// AS is mandatory, the alias must be an identifier).
		{
			name:      "let_missing_binding",
			input:     "SELECT x FROM t LET",
			wantErrIn: "unexpected token",
		},
		{
			name:      "let_missing_as",
			input:     "SELECT x FROM t LET a x",
			wantErrIn: "expected AS",
		},
		{
			name:      "let_missing_alias",
			input:     "SELECT x FROM t LET a AS",
			wantErrIn: "expected identifier",
		},
		{
			name:      "let_alias_not_identifier",
			input:     "SELECT x FROM t LET a AS 1",
			wantErrIn: "expected identifier",
		},
		{
			name:      "let_trailing_comma",
			input:     "SELECT x FROM t LET a AS x,",
			wantErrIn: "unexpected token",
		},
		// PIVOT projection rejects (PIVOT expr AT expr; AT is mandatory, and
		// PIVOT is a SELECT-replacement so a FROM clause is still required).
		{
			name:      "pivot_missing_at",
			input:     "PIVOT v FROM t",
			wantErrIn: "expected AT",
		},
		{
			name:      "pivot_missing_value",
			input:     "PIVOT AT k FROM t",
			wantErrIn: "unexpected token",
		},
		{
			name:      "pivot_missing_at_expr",
			input:     "PIVOT v AT FROM t",
			wantErrIn: "unexpected token",
		},
		{
			name:      "pivot_missing_from",
			input:     "PIVOT v AT k",
			wantErrIn: "expected FROM",
		},
		// UNPIVOT rejects (UNPIVOT expr asIdent? atIdent? byIdent?; the source
		// expression is mandatory and a bare alias without AS is not allowed).
		{
			name:      "unpivot_missing_expr",
			input:     "SELECT * FROM UNPIVOT",
			wantErrIn: "unexpected token",
		},
		{
			name:      "unpivot_bare_alias",
			input:     "SELECT * FROM UNPIVOT t v",
			wantErrIn: "unexpected token",
		},
		{
			name:      "unpivot_missing_alias_after_as",
			input:     "SELECT * FROM UNPIVOT t AS",
			wantErrIn: "expected identifier",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			_, err := p.ParseStatement()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantErrIn) {
				t.Errorf("error = %q, want to contain %q", err.Error(), tc.wantErrIn)
			}
		})
	}
}

// TestParser_FuncCall verifies that generic IDENT(args) function calls
// produce *ast.FuncCall nodes per DAG node 15a (parser-builtins-generic-call).
// Compared against astdump.String output for compact shape assertion.
func TestParser_FuncCall(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_arg",
			input: "foo(x)",
			want:  `{FuncCall 0-6 :Name "foo" :Args ({VarRef 4-5 :Name "x"})}`,
		},
		{
			name:  "zero_args",
			input: "foo()",
			want:  `{FuncCall 0-5 :Name "foo"}`,
		},
		{
			name:  "multi_arg_literals",
			input: "foo(1, 2, 3)",
			want:  `{FuncCall 0-12 :Name "foo" :Args ({NumberLit 4-5 :Val "1"} {NumberLit 7-8 :Val "2"} {NumberLit 10-11 :Val "3"})}`,
		},
		{
			name:  "nested_calls",
			input: "f(g(x))",
			want:  `{FuncCall 0-7 :Name "f" :Args ({FuncCall 2-6 :Name "g" :Args ({VarRef 4-5 :Name "x"})})}`,
		},
		{
			name:  "call_with_path_step",
			input: "f(x).bar",
			want:  `{PathExpr 0-8 :Root {FuncCall 0-4 :Name "f" :Args ({VarRef 2-3 :Name "x"})} :Steps ({DotStep 4-8 :Field "bar"})}`,
		},
		{
			name:  "quoted_arg_name",
			input: `attribute_exists("a")`,
			want:  `{FuncCall 0-21 :Name "attribute_exists" :Args ({VarRef 17-20 :Name "a" :CaseSensitive true})}`,
		},
		{
			name:  "dynamodb_begins_with",
			input: `begins_with(addr, '7834')`,
			want:  `{FuncCall 0-25 :Name "begins_with" :Args ({VarRef 12-16 :Name "addr"} {StringLit 18-24 :Val "7834"})}`,
		},
		// DAG node 15b.1: reserved-name function calls (SIZE and EXISTS).
		{
			name:  "reserved_size",
			input: "SIZE(Awards)",
			want:  `{FuncCall 0-12 :Name "SIZE" :Args ({VarRef 5-11 :Name "Awards"})}`,
		},
		{
			name:  "reserved_size_path_arg",
			input: "SIZE(Music.Albums)",
			want:  `{FuncCall 0-18 :Name "SIZE" :Args ({PathExpr 5-17 :Root {VarRef 5-10 :Name "Music"} :Steps ({DotStep 10-17 :Field "Albums"})})}`,
		},
		{
			name:  "reserved_size_lowercase",
			input: "size(Awards)",
			want:  `{FuncCall 0-12 :Name "SIZE" :Args ({VarRef 5-11 :Name "Awards"})}`,
		},
		{
			name:  "reserved_exists_subquery",
			input: "EXISTS(SELECT * FROM Music)",
			want:  `{FuncCall 0-27 :Name "EXISTS" :Args ({SubLink 7-26 :Stmt {SelectStmt 7-26 :Star true :From {VarRef 21-26 :Name "Music"}}})}`,
		},
		{
			name:  "reserved_exists_via_path",
			input: "EXISTS(SELECT Awards FROM Music WHERE Artist = 'X')",
			want:  `{FuncCall 0-51 :Name "EXISTS" :Args ({SubLink 7-50 :Stmt {SelectStmt 7-50 :Targets ({TargetEntry 14-20 :Expr {VarRef 14-20 :Name "Awards"}}) :From {VarRef 26-31 :Name "Music"} :Where {BinaryExpr 38-50 :Op BinOpEq :Left {VarRef 38-44 :Name "Artist"} :Right {StringLit 47-50 :Val "X"}}}})}`,
		},
		{
			name:  "reserved_upper",
			input: "UPPER(Artist)",
			want:  `{FuncCall 0-13 :Name "UPPER" :Args ({VarRef 6-12 :Name "Artist"})}`,
		},
		{
			name:  "reserved_lower_lowercase_keyword",
			input: "lower(Artist)",
			want:  `{FuncCall 0-13 :Name "LOWER" :Args ({VarRef 6-12 :Name "Artist"})}`,
		},
		{
			name:  "reserved_char_length",
			input: "CHAR_LENGTH(SongTitle)",
			want:  `{FuncCall 0-22 :Name "CHAR_LENGTH" :Args ({VarRef 12-21 :Name "SongTitle"})}`,
		},
		{
			name:  "reserved_character_length",
			input: "CHARACTER_LENGTH(SongTitle)",
			want:  `{FuncCall 0-27 :Name "CHARACTER_LENGTH" :Args ({VarRef 17-26 :Name "SongTitle"})}`,
		},
		{
			name:  "reserved_octet_length",
			input: "OCTET_LENGTH(SongTitle)",
			want:  `{FuncCall 0-23 :Name "OCTET_LENGTH" :Args ({VarRef 13-22 :Name "SongTitle"})}`,
		},
		{
			name:  "reserved_bit_length",
			input: "BIT_LENGTH(SongTitle)",
			want:  `{FuncCall 0-21 :Name "BIT_LENGTH" :Args ({VarRef 11-20 :Name "SongTitle"})}`,
		},
		// DAG node 15b.3: CASE expressions (searched and simple forms).
		{
			name:  "case_searched_one_when",
			input: "CASE WHEN x > 0 THEN 1 END",
			want:  `{CaseExpr 0-26 :Whens ({CaseWhen 5-22 :When {BinaryExpr 10-15 :Op BinOpGt :Left {VarRef 10-11 :Name "x"} :Right {NumberLit 14-15 :Val "0"}} :Then {NumberLit 21-22 :Val "1"}})}`,
		},
		{
			name:  "case_searched_with_else",
			input: "CASE WHEN x > 0 THEN 1 ELSE 0 END",
			want:  `{CaseExpr 0-33 :Whens ({CaseWhen 5-22 :When {BinaryExpr 10-15 :Op BinOpGt :Left {VarRef 10-11 :Name "x"} :Right {NumberLit 14-15 :Val "0"}} :Then {NumberLit 21-22 :Val "1"}}) :Else {NumberLit 28-29 :Val "0"}}`,
		},
		{
			name:  "case_searched_multi_when",
			input: "CASE WHEN x > 0 THEN 1 WHEN x < 0 THEN -1 ELSE 0 END",
			want:  `{CaseExpr 0-52 :Whens ({CaseWhen 5-22 :When {BinaryExpr 10-15 :Op BinOpGt :Left {VarRef 10-11 :Name "x"} :Right {NumberLit 14-15 :Val "0"}} :Then {NumberLit 21-22 :Val "1"}} {CaseWhen 23-41 :When {BinaryExpr 28-33 :Op BinOpLt :Left {VarRef 28-29 :Name "x"} :Right {NumberLit 32-33 :Val "0"}} :Then {UnaryExpr 39-41 :Op UnOpNeg :Operand {NumberLit 40-41 :Val "1"}}}) :Else {NumberLit 47-48 :Val "0"}}`,
		},
		{
			name:  "case_simple",
			input: "CASE Artist WHEN 'Acme' THEN 1 ELSE 0 END",
			want:  `{CaseExpr 0-41 :Operand {VarRef 5-11 :Name "Artist"} :Whens ({CaseWhen 12-30 :When {StringLit 17-23 :Val "Acme"} :Then {NumberLit 29-30 :Val "1"}}) :Else {NumberLit 36-37 :Val "0"}}`,
		},
		{
			name:  "case_simple_multi_when",
			input: "CASE Artist WHEN 'X' THEN 1 WHEN 'Y' THEN 2 ELSE 0 END",
			want:  `{CaseExpr 0-54 :Operand {VarRef 5-11 :Name "Artist"} :Whens ({CaseWhen 12-27 :When {StringLit 17-20 :Val "X"} :Then {NumberLit 26-27 :Val "1"}} {CaseWhen 28-43 :When {StringLit 33-36 :Val "Y"} :Then {NumberLit 42-43 :Val "2"}}) :Else {NumberLit 49-50 :Val "0"}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			expr, err := p.ParseExpr()
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			got := astdump.String(expr)
			if got != tc.want {
				t.Errorf("AST mismatch\n got: %s\nwant: %s", got, tc.want)
			}
		})
	}
}

// TestParseExpr_TrailingLexerError verifies that trailing garbage which lexes
// to a LEXER error (an UNRECOGNIZED character like '#', or an unterminated
// block comment '/*') after an otherwise-complete expression is surfaced as a
// parse error rather than silently swallowed. The lexer uses first-error-and-
// stop: once the trailing garbage sets p.lexer.Err, advance() yields tokEOF,
// so the post-parse `cur==tokEOF` check passes and the pending lexer error
// would be dropped without an explicit post-parse checkLexerErr().
//
// Oracle (antlr_fallback, PartiQLLexer.g4): '#' matches only UNRECOGNIZED
// (line 372-373, default channel — a real token the parser sees, never hidden),
// and an unterminated '/*' cannot match COMMENT_BLOCK (line 369-370, which
// requires a closing '*/'). ANTLR therefore rejects both trailing forms; the
// valid HIDDEN-channel forms (closed block comment, line comment, whitespace)
// are invisible to the parser and must still be accepted.
func TestParseExpr_TrailingLexerError(t *testing.T) {
	// Each base expression is paired with trailing garbage that produces a
	// lexer error. Both the '#' (UNRECOGNIZED) and the unterminated '/*'
	// (unterminated block comment) forms must be rejected.
	bases := []struct {
		name string
		expr string
	}{
		{"int_literal", "42"},
		{"string_literal", "'str'"},
		{"identifier", "foo"},
		{"select", "SELECT a FROM t"},
		{"funccall", "f(x)"},
		{"path", "a.b.c"},
	}
	for _, b := range bases {
		t.Run(b.name+"_trailing_hash", func(t *testing.T) {
			input := b.expr + " #"
			p := NewParser(input)
			_, err := p.ParseExpr()
			if err == nil {
				t.Fatalf("ParseExpr(%q) = nil error, want trailing-lexer-error rejection", input)
			}
			if !strings.Contains(err.Error(), "unexpected character") {
				t.Errorf("ParseExpr(%q) error = %q, want to contain %q", input, err.Error(), "unexpected character")
			}
		})
		t.Run(b.name+"_trailing_unterminated_block", func(t *testing.T) {
			input := b.expr + " /*"
			p := NewParser(input)
			_, err := p.ParseExpr()
			if err == nil {
				t.Fatalf("ParseExpr(%q) = nil error, want trailing-lexer-error rejection", input)
			}
			if !strings.Contains(err.Error(), "unterminated block comment") {
				t.Errorf("ParseExpr(%q) error = %q, want to contain %q", input, err.Error(), "unterminated block comment")
			}
		})
	}

	// Trailing VALID tokens are already rejected by the existing EOF
	// "unexpected token after expression" check — verify the fix does not
	// disturb that path.
	t.Run("trailing_valid_token_still_rejected", func(t *testing.T) {
		for _, input := range []string{"42 99", "foo bar"} {
			p := NewParser(input)
			_, err := p.ParseExpr()
			if err == nil {
				t.Fatalf("ParseExpr(%q) = nil error, want rejection", input)
			}
			if !strings.Contains(err.Error(), "unexpected token") {
				t.Errorf("ParseExpr(%q) error = %q, want to contain %q", input, err.Error(), "unexpected token")
			}
		}
	})

	// Valid trailing whitespace and CLOSED comments must STILL be accepted —
	// they are HIDDEN-channel in the grammar and must not regress.
	t.Run("valid_trailing_accepted", func(t *testing.T) {
		for _, input := range []string{
			"42 -- ok",
			"42 /* closed */",
			"42   ",
			"42\t\n",
			"foo /* a */",
		} {
			p := NewParser(input)
			if _, err := p.ParseExpr(); err != nil {
				t.Errorf("ParseExpr(%q) unexpected error: %v", input, err)
			}
		}
	})
}

// TestParseStatement_TrailingLexerError mirrors TestParseExpr_TrailingLexerError
// for the statement entry point. Every fully-parsed statement form (DQL/DDL/DML)
// followed by lexer-error trailing garbage must be rejected, while valid hidden
// trailing content (closed comments, whitespace) is still accepted.
func TestParseStatement_TrailingLexerError(t *testing.T) {
	bases := []struct {
		name string
		stmt string
	}{
		{"select", "SELECT a FROM t"},
		{"create_table", "CREATE TABLE t"},
		{"drop_table", "DROP TABLE t"},
		{"insert", "INSERT INTO t VALUE 1"},
		{"update", "UPDATE t SET x = 1"},
		{"delete", "DELETE FROM t"},
	}
	for _, b := range bases {
		t.Run(b.name+"_trailing_hash", func(t *testing.T) {
			input := b.stmt + " #"
			p := NewParser(input)
			_, err := p.ParseStatement()
			if err == nil {
				t.Fatalf("ParseStatement(%q) = nil error, want trailing-lexer-error rejection", input)
			}
			if !strings.Contains(err.Error(), "unexpected character") {
				t.Errorf("ParseStatement(%q) error = %q, want to contain %q", input, err.Error(), "unexpected character")
			}
		})
		t.Run(b.name+"_trailing_unterminated_block", func(t *testing.T) {
			input := b.stmt + " /*"
			p := NewParser(input)
			_, err := p.ParseStatement()
			if err == nil {
				t.Fatalf("ParseStatement(%q) = nil error, want trailing-lexer-error rejection", input)
			}
			if !strings.Contains(err.Error(), "unterminated block comment") {
				t.Errorf("ParseStatement(%q) error = %q, want to contain %q", input, err.Error(), "unterminated block comment")
			}
		})
	}

	t.Run("valid_trailing_accepted", func(t *testing.T) {
		for _, input := range []string{
			"SELECT a FROM t -- ok",
			"SELECT a FROM t /* closed */",
			"CREATE TABLE t   ",
			"INSERT INTO t VALUE 1 /* c */",
		} {
			p := NewParser(input)
			if _, err := p.ParseStatement(); err != nil {
				t.Errorf("ParseStatement(%q) unexpected error: %v", input, err)
			}
		}
	})
}
