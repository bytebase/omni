package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/dynamodb/ast"
	"github.com/bytebase/omni/enginetest/astdump"
	"github.com/bytebase/omni/enginetest/cputime"
)

// TestParser_BuiltinsTyped_Goldens iterates every .partiql file under
// testdata/parser-builtins-typed/ and compares the parser's pretty-printed
// output (via astdump.String) against the matching .golden file.
//
// These golden inputs exercise the keyword-bearing typed builtins owned by
// DAG node 15b (parser-builtins-typed): CAST / CAN_CAST / CAN_LOSSLESS_CAST,
// EXTRACT, TRIM, SUBSTRING, DATE_ADD, DATE_DIFF, COALESCE, NULLIF, and the
// LIST / SEXP sequence constructors.
//
// Run with:
//
//	go test -update -run TestParser_BuiltinsTyped_Goldens ./dynamodb/parser/...
//
// to regenerate goldens after intentional AST shape changes.
func TestParser_BuiltinsTyped_Goldens(t *testing.T) {
	files, err := filepath.Glob("testdata/parser-builtins-typed/*.partiql")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no golden inputs found under testdata/parser-builtins-typed/")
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

// TestParser_BuiltinsTyped is the inline AST-shape test for the typed
// builtins. It mirrors the table-driven style of TestParser_FuncCall and
// asserts the exact astdump.String output. These complement the golden
// files by locking the shape inline (easier to review the parse contract
// at a glance) and by covering structural edge cases.
func TestParser_BuiltinsTyped(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		// ----------------------------------------------------------------
		// CAST family (cast / canCast / canLosslessCast grammar rules).
		// ----------------------------------------------------------------
		{
			name:  "cast_int",
			input: "CAST(x AS INT)",
			want:  `{CastExpr 0-14 :Kind CastKindCast :Expr {VarRef 5-6 :Name "x"} :AsType {TypeRef 10-13 :Name "INT"}}`,
		},
		{
			name:  "cast_decimal_args",
			input: "CAST(Price AS DECIMAL(10,2))",
			want:  `{CastExpr 0-28 :Kind CastKindCast :Expr {VarRef 5-10 :Name "Price"} :AsType {TypeRef 14-27 :Name "DECIMAL" :Args (10 2)}}`,
		},
		{
			name:  "cast_lowercase_keyword",
			input: "cast(x as int)",
			want:  `{CastExpr 0-14 :Kind CastKindCast :Expr {VarRef 5-6 :Name "x"} :AsType {TypeRef 10-13 :Name "INT"}}`,
		},
		{
			name:  "cast_expr_arg",
			input: "CAST(a + b AS FLOAT)",
			want:  `{CastExpr 0-20 :Kind CastKindCast :Expr {BinaryExpr 5-10 :Op BinOpAdd :Left {VarRef 5-6 :Name "a"} :Right {VarRef 9-10 :Name "b"}} :AsType {TypeRef 14-19 :Name "FLOAT"}}`,
		},
		{
			name:  "can_cast",
			input: "CAN_CAST(x AS INT)",
			want:  `{CastExpr 0-18 :Kind CastKindCanCast :Expr {VarRef 9-10 :Name "x"} :AsType {TypeRef 14-17 :Name "INT"}}`,
		},
		{
			name:  "can_lossless_cast",
			input: "CAN_LOSSLESS_CAST(x AS DECIMAL(10,2))",
			want:  `{CastExpr 0-37 :Kind CastKindCanLosslessCast :Expr {VarRef 18-19 :Name "x"} :AsType {TypeRef 23-36 :Name "DECIMAL" :Args (10 2)}}`,
		},
		{
			name:  "cast_custom_type",
			input: `CAST(x AS "MyType")`,
			want:  `{CastExpr 0-19 :Kind CastKindCast :Expr {VarRef 5-6 :Name "x"} :AsType {TypeRef 10-18 :Name "MyType"}}`,
		},
		{
			name:  "cast_double_precision",
			input: "CAST(x AS DOUBLE PRECISION)",
			want:  `{CastExpr 0-27 :Kind CastKindCast :Expr {VarRef 5-6 :Name "x"} :AsType {TypeRef 10-26 :Name "DOUBLE PRECISION"}}`,
		},
		// CAST result can itself carry path steps: CAST(...).field.
		{
			name:  "cast_with_path_step",
			input: "CAST(x AS STRUCT).a",
			want:  `{PathExpr 0-19 :Root {CastExpr 0-17 :Kind CastKindCast :Expr {VarRef 5-6 :Name "x"} :AsType {TypeRef 10-16 :Name "STRUCT"}} :Steps ({DotStep 17-19 :Field "a"})}`,
		},

		// ----------------------------------------------------------------
		// EXTRACT (field FROM expr). Field is an IDENTIFIER per the
		// grammar (extract: EXTRACT '(' IDENTIFIER FROM expr ')'), stored
		// as the raw token text.
		// ----------------------------------------------------------------
		{
			name:  "extract_year",
			input: "EXTRACT(YEAR FROM ts)",
			want:  `{ExtractExpr 0-21 :Field "YEAR" :From {VarRef 18-20 :Name "ts"}}`,
		},
		{
			name:  "extract_month_lower",
			input: "EXTRACT(month FROM ts)",
			want:  `{ExtractExpr 0-22 :Field "month" :From {VarRef 19-21 :Name "ts"}}`,
		},
		{
			name:  "extract_timezone_hour",
			input: "EXTRACT(timezone_hour FROM ts)",
			want:  `{ExtractExpr 0-30 :Field "timezone_hour" :From {VarRef 27-29 :Name "ts"}}`,
		},
		{
			name:  "extract_path_from",
			input: "EXTRACT(SECOND FROM t.created)",
			want:  `{ExtractExpr 0-30 :Field "SECOND" :From {PathExpr 20-29 :Root {VarRef 20-21 :Name "t"} :Steps ({DotStep 21-29 :Field "created"})}}`,
		},

		// ----------------------------------------------------------------
		// TRIM ([ [LEADING|TRAILING|BOTH] [sub] FROM ] target). The
		// LEADING/TRAILING/BOTH modifier and the removal char only apply
		// when a FROM follows; otherwise a bare LEADING/BOTH is the target.
		// ----------------------------------------------------------------
		{
			name:  "trim_bare",
			input: "TRIM(s)",
			want:  `{TrimExpr 0-7 :From {VarRef 5-6 :Name "s"}}`,
		},
		{
			name:  "trim_from_only",
			input: "TRIM(FROM s)",
			want:  `{TrimExpr 0-12 :From {VarRef 10-11 :Name "s"}}`,
		},
		{
			name:  "trim_leading",
			input: "TRIM(LEADING FROM s)",
			want:  `{TrimExpr 0-20 :Spec TrimSpecLeading :From {VarRef 18-19 :Name "s"}}`,
		},
		{
			name:  "trim_trailing",
			input: "TRIM(TRAILING FROM s)",
			want:  `{TrimExpr 0-21 :Spec TrimSpecTrailing :From {VarRef 19-20 :Name "s"}}`,
		},
		{
			name:  "trim_both",
			input: "TRIM(BOTH FROM s)",
			want:  `{TrimExpr 0-17 :Spec TrimSpecBoth :From {VarRef 15-16 :Name "s"}}`,
		},
		{
			name:  "trim_lowercase_mod",
			input: "TRIM(both FROM s)",
			want:  `{TrimExpr 0-17 :Spec TrimSpecBoth :From {VarRef 15-16 :Name "s"}}`,
		},
		{
			name:  "trim_sub_only",
			input: "TRIM(' ' FROM s)",
			want:  `{TrimExpr 0-16 :Sub {StringLit 5-8 :Val " "} :From {VarRef 14-15 :Name "s"}}`,
		},
		{
			name:  "trim_both_sub",
			input: "TRIM(BOTH ' ' FROM s)",
			want:  `{TrimExpr 0-21 :Spec TrimSpecBoth :Sub {StringLit 10-13 :Val " "} :From {VarRef 19-20 :Name "s"}}`,
		},
		{
			name:  "trim_leading_sub",
			input: "TRIM(LEADING '0' FROM acct)",
			want:  `{TrimExpr 0-27 :Spec TrimSpecLeading :Sub {StringLit 13-16 :Val "0"} :From {VarRef 22-26 :Name "acct"}}`,
		},
		// A bare LEADING/BOTH with no FROM is the target, not a modifier.
		{
			name:  "trim_keyword_as_target",
			input: "TRIM(both)",
			want:  `{TrimExpr 0-10 :From {VarRef 5-9 :Name "both"}}`,
		},
		// LEADING followed by an infix operator is a target expression,
		// not a modifier (the modifier only precedes a removal char/FROM).
		{
			name:  "trim_keyword_in_concat",
			input: "TRIM(leading || x)",
			want:  `{TrimExpr 0-18 :From {BinaryExpr 5-17 :Op BinOpConcat :Left {VarRef 5-12 :Name "leading"} :Right {VarRef 16-17 :Name "x"}}}`,
		},
		// A non-LEADING/TRAILING/BOTH identifier before a FROM-less close
		// is just the target.
		{
			name:  "trim_other_ident_target",
			input: "TRIM(col)",
			want:  `{TrimExpr 0-9 :From {VarRef 5-8 :Name "col"}}`,
		},
		// A trim-keyword spelling that is actually a FUNCTION CALL is the
		// target: there is no FROM, so `both(x)` is the call both(x). The
		// '(' after BOTH must NOT be mistaken for the start of a removal
		// char that would commit BOTH as the modifier (Codex re-review).
		{
			name:  "trim_keyword_funccall_target",
			input: "TRIM(both(x))",
			want:  `{TrimExpr 0-13 :From {FuncCall 5-12 :Name "both" :Args ({VarRef 10-11 :Name "x"})}}`,
		},
		// A bare trim keyword as the sole target, no FROM anywhere.
		{
			name:  "trim_keyword_bare_leading",
			input: "TRIM(leading)",
			want:  `{TrimExpr 0-13 :From {VarRef 5-12 :Name "leading"}}`,
		},
		// A trim keyword that begins an arithmetic target expression.
		{
			name:  "trim_keyword_arith_target",
			input: "TRIM(trailing + 1)",
			want:  `{TrimExpr 0-18 :From {BinaryExpr 5-17 :Op BinOpAdd :Left {VarRef 5-13 :Name "trailing"} :Right {NumberLit 16-17 :Val "1"}}}`,
		},
		// Plain non-keyword target (control case from the finding).
		{
			name:  "trim_plain_target",
			input: "TRIM(x)",
			want:  `{TrimExpr 0-7 :From {VarRef 5-6 :Name "x"}}`,
		},
		// Top-level-FROM detection must track nesting: the FROM inside a
		// parenthesized subquery is at paren depth 1, so it is NOT the
		// prefix delimiter — only the depth-0 FROM separating sub from
		// target selects the spec form. (Guards the linear lookahead's
		// depth tracking; a naive "first FROM" scan would mis-split here.)
		{
			name:  "trim_sub_with_nested_from",
			input: "TRIM((SELECT a FROM t) FROM s)",
			want:  `{TrimExpr 0-30 :Sub {SubLink 5-22 :Stmt {SelectStmt 6-21 :Targets ({TargetEntry 13-14 :Expr {VarRef 13-14 :Name "a"}}) :From {VarRef 20-21 :Name "t"}}} :From {VarRef 28-29 :Name "s"}}`,
		},
		// A nested TRIM in the removal-char (sub) position: the inner
		// TRIM's parens nest the depth, so the outer depth-0 FROM is the
		// one that splits sub from target.
		{
			name:  "trim_nested_trim_sub",
			input: "TRIM(TRIM(x) FROM s)",
			want:  `{TrimExpr 0-20 :Sub {TrimExpr 5-12 :From {VarRef 10-11 :Name "x"}} :From {VarRef 18-19 :Name "s"}}`,
		},
		// A nested TRIM as the bare target (no top-level FROM): the whole
		// argument is one target expression.
		{
			name:  "trim_nested_trim_bare",
			input: "TRIM(TRIM(x))",
			want:  `{TrimExpr 0-13 :From {TrimExpr 5-12 :From {VarRef 10-11 :Name "x"}}}`,
		},

		// ----------------------------------------------------------------
		// SUBSTRING — both the FROM/FOR keyword form and the comma form.
		// ----------------------------------------------------------------
		{
			name:  "substring_from",
			input: "SUBSTRING(s FROM 2)",
			want:  `{SubstringExpr 0-19 :Expr {VarRef 10-11 :Name "s"} :From {NumberLit 17-18 :Val "2"}}`,
		},
		{
			name:  "substring_from_for",
			input: "SUBSTRING(s FROM 2 FOR 3)",
			want:  `{SubstringExpr 0-25 :Expr {VarRef 10-11 :Name "s"} :From {NumberLit 17-18 :Val "2"} :For {NumberLit 23-24 :Val "3"}}`,
		},
		{
			name:  "substring_comma",
			input: "SUBSTRING(s, 2)",
			want:  `{SubstringExpr 0-15 :Expr {VarRef 10-11 :Name "s"} :From {NumberLit 13-14 :Val "2"}}`,
		},
		{
			name:  "substring_comma_len",
			input: "SUBSTRING(s, 2, 3)",
			want:  `{SubstringExpr 0-18 :Expr {VarRef 10-11 :Name "s"} :From {NumberLit 13-14 :Val "2"} :For {NumberLit 16-17 :Val "3"}}`,
		},
		{
			name:  "substring_expr_args",
			input: "SUBSTRING(name FROM start FOR len)",
			want:  `{SubstringExpr 0-34 :Expr {VarRef 10-14 :Name "name"} :From {VarRef 20-25 :Name "start"} :For {VarRef 30-33 :Name "len"}}`,
		},

		// ----------------------------------------------------------------
		// DATE_ADD / DATE_DIFF — generic FuncCall, the date-part is an
		// IDENTIFIER argument (parses as a VarRef).
		// ----------------------------------------------------------------
		{
			name:  "date_add_year",
			input: "DATE_ADD(year, 5, ts)",
			want:  `{FuncCall 0-21 :Name "DATE_ADD" :Args ({VarRef 9-13 :Name "year"} {NumberLit 15-16 :Val "5"} {VarRef 18-20 :Name "ts"})}`,
		},
		{
			name:  "date_add_lowercase_keyword",
			input: "date_add(day, n, ts)",
			want:  `{FuncCall 0-20 :Name "DATE_ADD" :Args ({VarRef 9-12 :Name "day"} {VarRef 14-15 :Name "n"} {VarRef 17-19 :Name "ts"})}`,
		},
		{
			name:  "date_diff_month",
			input: "DATE_DIFF(month, t1, t2)",
			want:  `{FuncCall 0-24 :Name "DATE_DIFF" :Args ({VarRef 10-15 :Name "month"} {VarRef 17-19 :Name "t1"} {VarRef 21-23 :Name "t2"})}`,
		},
		// Only the date-part (arg 1) is constrained; args 2 and 3 are
		// general expressions (here an arithmetic expr and a path).
		{
			name:  "date_add_expr_value_args",
			input: "DATE_ADD(day, n + 1, t.created)",
			want:  `{FuncCall 0-31 :Name "DATE_ADD" :Args ({VarRef 9-12 :Name "day"} {BinaryExpr 14-19 :Op BinOpAdd :Left {VarRef 14-15 :Name "n"} :Right {NumberLit 18-19 :Val "1"}} {PathExpr 21-30 :Root {VarRef 21-22 :Name "t"} :Steps ({DotStep 22-30 :Field "created"})})}`,
		},

		// ----------------------------------------------------------------
		// COALESCE (1+ args) and NULLIF (exactly 2).
		// ----------------------------------------------------------------
		{
			name:  "coalesce_two",
			input: "COALESCE(a, b)",
			want:  `{CoalesceExpr 0-14 :Args ({VarRef 9-10 :Name "a"} {VarRef 12-13 :Name "b"})}`,
		},
		{
			name:  "coalesce_one",
			input: "COALESCE(x)",
			want:  `{CoalesceExpr 0-11 :Args ({VarRef 9-10 :Name "x"})}`,
		},
		{
			name:  "coalesce_many",
			input: "COALESCE(a, b, c, d)",
			want:  `{CoalesceExpr 0-20 :Args ({VarRef 9-10 :Name "a"} {VarRef 12-13 :Name "b"} {VarRef 15-16 :Name "c"} {VarRef 18-19 :Name "d"})}`,
		},
		{
			name:  "nullif",
			input: "NULLIF(a, b)",
			want:  `{NullIfExpr 0-12 :Left {VarRef 7-8 :Name "a"} :Right {VarRef 10-11 :Name "b"}}`,
		},
		{
			name:  "nullif_string",
			input: "NULLIF(status, 'active')",
			want:  `{NullIfExpr 0-24 :Left {VarRef 7-13 :Name "status"} :Right {StringLit 15-23 :Val "active"}}`,
		},

		// ----------------------------------------------------------------
		// LIST / SEXP sequence constructors — generic FuncCall.
		// ----------------------------------------------------------------
		{
			name:  "list_three",
			input: "LIST(1, 2, 3)",
			want:  `{FuncCall 0-13 :Name "LIST" :Args ({NumberLit 5-6 :Val "1"} {NumberLit 8-9 :Val "2"} {NumberLit 11-12 :Val "3"})}`,
		},
		{
			name:  "list_empty",
			input: "LIST()",
			want:  `{FuncCall 0-6 :Name "LIST"}`,
		},
		{
			name:  "sexp_two",
			input: "SEXP(1, 2)",
			want:  `{FuncCall 0-10 :Name "SEXP" :Args ({NumberLit 5-6 :Val "1"} {NumberLit 8-9 :Val "2"})}`,
		},
		{
			name:  "sexp_empty",
			input: "SEXP()",
			want:  `{FuncCall 0-6 :Name "SEXP"}`,
		},
		{
			name:  "list_lowercase_keyword",
			input: "list('a', x)",
			want:  `{FuncCall 0-12 :Name "LIST" :Args ({StringLit 5-8 :Val "a"} {VarRef 10-11 :Name "x"})}`,
		},

		// ----------------------------------------------------------------
		// Nesting — the typed builtins compose with each other.
		// ----------------------------------------------------------------
		{
			name:  "nested_cast_extract",
			input: "CAST(EXTRACT(YEAR FROM ts) AS INT)",
			want:  `{CastExpr 0-34 :Kind CastKindCast :Expr {ExtractExpr 5-26 :Field "YEAR" :From {VarRef 23-25 :Name "ts"}} :AsType {TypeRef 30-33 :Name "INT"}}`,
		},
		{
			name:  "nested_coalesce_nullif",
			input: "COALESCE(NULLIF(a, b), c)",
			want:  `{CoalesceExpr 0-25 :Args ({NullIfExpr 9-21 :Left {VarRef 16-17 :Name "a"} :Right {VarRef 19-20 :Name "b"}} {VarRef 23-24 :Name "c"})}`,
		},
		{
			name:  "trim_inside_upper",
			input: "UPPER(TRIM(s))",
			want:  `{FuncCall 0-14 :Name "UPPER" :Args ({TrimExpr 6-13 :From {VarRef 11-12 :Name "s"}})}`,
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

// TestParser_BuiltinsTyped_Errors covers the REJECT cases for the typed
// builtins — malformed forms the grammar does not accept. The parser must
// reject each (NEGATIVE tests are required by the correctness protocol).
func TestParser_BuiltinsTyped_Errors(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantErrIn string
	}{
		// --- CAST family: require expr AS type ---
		{
			name:      "cast_missing_as",
			input:     "CAST(x INT)",
			wantErrIn: "expected AS",
		},
		{
			name:      "cast_missing_type",
			input:     "CAST(x AS)",
			wantErrIn: "expected type",
		},
		{
			name:      "cast_missing_paren",
			input:     "CAST x AS INT",
			wantErrIn: "expected PAREN_LEFT",
		},
		{
			name:      "cast_unclosed",
			input:     "CAST(x AS INT",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "cast_empty",
			input:     "CAST()",
			wantErrIn: "unexpected token",
		},
		{
			name:      "can_cast_missing_as",
			input:     "CAN_CAST(x INT)",
			wantErrIn: "expected AS",
		},

		// --- EXTRACT: require IDENTIFIER FROM expr ---
		{
			name:      "extract_missing_from",
			input:     "EXTRACT(YEAR ts)",
			wantErrIn: "expected FROM",
		},
		{
			name:      "extract_missing_field",
			input:     "EXTRACT(FROM ts)",
			wantErrIn: "expected identifier",
		},
		{
			name:      "extract_quoted_field",
			input:     `EXTRACT("YEAR" FROM ts)`,
			wantErrIn: "EXTRACT field must be an unquoted identifier",
		},
		{
			name:      "extract_unclosed",
			input:     "EXTRACT(YEAR FROM ts",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "extract_empty",
			input:     "EXTRACT()",
			wantErrIn: "expected identifier",
		},

		// --- TRIM: when a modifier/sub is given, FROM is required ---
		{
			name:      "trim_unclosed",
			input:     "TRIM(s",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "trim_empty",
			input:     "TRIM()",
			wantErrIn: "unexpected token",
		},
		// A modifier + removal char with no terminating FROM is not the
		// prefix form: the linear lookahead finds no top-level FROM, so the
		// argument is parsed as a plain target. `LEADING` parses as a
		// complete var-ref target, leaving `'0' acct` with no home — the
		// closing paren is then expected where `'0'` appears. Still a
		// syntax rejection (ANTLR rejects it too: `mod sub FROM` needs the
		// FROM, and `target=expr` matches only the single `LEADING`).
		{
			name:      "trim_mod_sub_no_from",
			input:     "TRIM(LEADING '0' acct)",
			wantErrIn: "expected PAREN_RIGHT",
		},
		// FROM is present (so the spec/sub prefix matched) but the target
		// expression after FROM is missing — must reject, not fall back to
		// the plain-target form.
		{
			name:      "trim_spec_from_no_target",
			input:     "TRIM(BOTH FROM)",
			wantErrIn: "unexpected token",
		},
		// Two adjacent identifiers (BOTH x) is not a single target
		// expression and there is no FROM, so the trailing identifier has
		// no home — reject at the closing paren.
		{
			name:      "trim_keyword_then_ident_no_from",
			input:     "TRIM(BOTH x)",
			wantErrIn: "expected PAREN_RIGHT",
		},

		// --- SUBSTRING: cannot mix comma and FROM/FOR ---
		{
			name:      "substring_unclosed",
			input:     "SUBSTRING(s FROM 2",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "substring_empty",
			input:     "SUBSTRING()",
			wantErrIn: "unexpected token",
		},
		{
			name:      "substring_for_without_from",
			input:     "SUBSTRING(s FOR 3)",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "substring_comma_then_for",
			input:     "SUBSTRING(s, 2 FOR 3)",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "substring_too_many_commas",
			input:     "SUBSTRING(s, 1, 2, 3)",
			wantErrIn: "expected PAREN_RIGHT",
		},

		// --- DATE_ADD / DATE_DIFF: part IDENTIFIER then 2 exprs ---
		// Too few args: after the second arg the third COMMA is required.
		{
			name:      "date_add_too_few_args",
			input:     "DATE_ADD(year, 5)",
			wantErrIn: "expected COMMA",
		},
		// Too many args: after the third arg the closing paren is required.
		{
			name:      "date_diff_too_many_args",
			input:     "DATE_DIFF(year, a, b, c)",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "date_add_unclosed",
			input:     "DATE_ADD(year, 5, ts",
			wantErrIn: "expected PAREN_RIGHT",
		},
		// The date-part (dt=IDENTIFIER in the dateFunction rule) must be a
		// bare unquoted identifier — reject a quoted string, an expression,
		// or a path in the first-argument position.
		{
			name:      "date_add_quoted_part",
			input:     `DATE_ADD('year', 5, ts)`,
			wantErrIn: "date part must be an unquoted identifier",
		},
		{
			name:      "date_add_double_quoted_part",
			input:     `DATE_ADD("year", 5, ts)`,
			wantErrIn: "date part must be an unquoted identifier",
		},
		// The date-part is `dt=IDENTIFIER COMMA` — a single bare identifier
		// immediately followed by a comma. An expression (year + 1) or a
		// path (a.b) starts with an identifier but is then followed by an
		// operator/dot instead of the required comma, so it is rejected
		// there rather than being consumed as a compound part.
		{
			name:      "date_add_expr_part",
			input:     "DATE_ADD(year + 1, 5, ts)",
			wantErrIn: "expected COMMA",
		},
		{
			name:      "date_diff_path_part",
			input:     "DATE_DIFF(a.b, x, y)",
			wantErrIn: "expected COMMA",
		},
		{
			name:      "date_add_numeric_part",
			input:     "DATE_ADD(1, 5, ts)",
			wantErrIn: "date part must be an unquoted identifier",
		},
		{
			name:      "date_add_missing_part",
			input:     "DATE_ADD(, 5, ts)",
			wantErrIn: "date part must be an unquoted identifier",
		},

		// --- NULLIF: exactly 2 args ---
		{
			name:      "nullif_one_arg",
			input:     "NULLIF(a)",
			wantErrIn: "expected COMMA",
		},
		{
			name:      "nullif_three_args",
			input:     "NULLIF(a, b, c)",
			wantErrIn: "expected PAREN_RIGHT",
		},
		{
			name:      "nullif_empty",
			input:     "NULLIF()",
			wantErrIn: "unexpected token",
		},

		// --- COALESCE: at least 1 arg ---
		{
			name:      "coalesce_empty",
			input:     "COALESCE()",
			wantErrIn: "unexpected token",
		},
		{
			name:      "coalesce_trailing_comma",
			input:     "COALESCE(a,)",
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

// TestParser_BuiltinsTyped_RoundTrip is the structural gate substitute for
// the typed builtins. There is no reference parser for PartiQL, so per the
// correctness protocol we use AST-shape stability: parsing a form and then
// re-parsing should yield a structurally identical AST (the printed tree is the
// canonical structural fingerprint). This catches accidental Loc-dependent
// or order-dependent parse instability.
func TestParser_BuiltinsTyped_RoundTrip(t *testing.T) {
	inputs := []string{
		"CAST(x AS INT)",
		"CAN_CAST(x AS DECIMAL(10,2))",
		"CAN_LOSSLESS_CAST(x AS FLOAT)",
		"EXTRACT(YEAR FROM ts)",
		"TRIM(BOTH ' ' FROM s)",
		"TRIM(s)",
		"TRIM(LEADING '0' FROM acct)",
		"SUBSTRING(s FROM 2 FOR 3)",
		"SUBSTRING(s, 2, 3)",
		"DATE_ADD(year, 5, ts)",
		"DATE_DIFF(month, t1, t2)",
		"COALESCE(a, b, c)",
		"NULLIF(a, b)",
		"LIST(1, 2, 3)",
		"SEXP()",
		"CAST(EXTRACT(YEAR FROM ts) AS INT)",
	}
	for _, in := range inputs {
		t.Run(in, func(t *testing.T) {
			p1 := NewParser(in)
			e1, err := p1.ParseExpr()
			if err != nil {
				t.Fatalf("first parse error: %v", err)
			}
			s1 := astdump.String(e1)

			p2 := NewParser(in)
			e2, err := p2.ParseExpr()
			if err != nil {
				t.Fatalf("second parse error: %v", err)
			}
			s2 := astdump.String(e2)

			if s1 != s2 {
				t.Errorf("re-parse instability\nfirst:  %s\nsecond: %s", s1, s2)
			}
		})
	}
}

// TestParser_Trim_DeepNestingLinear guards against the exponential-time
// TRIM regression. An earlier revision disambiguated the optional
// `( mod? sub? FROM )` prefix by speculatively parsing the WHOLE argument
// via parseExprTop, discarding it, then re-parsing the same argument as
// the bare target. For a nested bare target like TRIM(TRIM(...TRIM(x)...))
// that doubled the work at every level — O(2^n) — so even ~30 levels hung
// the parser for seconds on live SQL-editor input (a DoS-class risk).
//
// The form is now decided by a bounded linear token scan
// (trimHasTopLevelFrom), parsing each part exactly once, so a 64-deep nest
// parses in microseconds. We bound the parse with a wall-clock deadline so
// a reintroduced blowup fails fast (hangs) instead of stalling the suite,
// and we assert the AST is the correct 64-deep chain of TrimExprs.
func TestParser_Trim_DeepNestingLinear(t *testing.T) {
	const depth = 64
	input := strings.Repeat("TRIM(", depth) + "x" + strings.Repeat(")", depth)

	// Generous ceiling: the linear parse finishes in well under a
	// millisecond; the pre-fix exponential parse blew past seconds by
	// depth ~30, so any value this small reliably catches a regression.
	const budget = 2 * time.Second
	var got string
	var err error
	cputime.Within(t, budget, fmt.Sprintf("parsing TRIM nested %d deep", depth), func() {
		p := NewParser(input)
		var expr ast.ExprNode
		expr, err = p.ParseExpr()
		if err != nil {
			return
		}
		got = astdump.Shape(expr)
	})
	if err != nil {
		t.Fatalf("parse error at depth %d: %v", depth, err)
	}
	want := strings.Repeat("{TrimExpr :From ", depth) + `{VarRef :Name "x"}` + strings.Repeat("}", depth)
	if got != want {
		t.Errorf("AST mismatch at depth %d\ngot:  %s\nwant: %s", depth, got, want)
	}
}

// TestParser_ExprGrammarForms covers expression forms of PartiQLParser.g4
// that the reference parser's visitor takes: POSITION and OVERLAY in both
// forms (g4:666-678, visitPosition, visitOverlay), the EVERY, ANY and SOME
// aggregates (g4:682), CURRENT_USER and CURRENT_DATE (g4:627-628),
// EXCLUDED as a variable (g4:745-750), a qualified function name
// (g4:721-724), & (g4:576), VALUES (g4:645-649) and a value list
// (g4:651-652). Each expression spans the whole input.
func TestParser_ExprGrammarForms(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"POSITION(a IN b)", `{FuncCall 0-16 :Name "POSITION" :Args ({VarRef 9-10 :Name "a"} {VarRef 14-15 :Name "b"})}`},
		{"POSITION(a, b)", `{FuncCall 0-14 :Name "POSITION" :Args ({VarRef 9-10 :Name "a"} {VarRef 12-13 :Name "b"})}`},
		// The first operand of the IN form leaves its IN to POSITION.
		{"POSITION(x = a IN b)", `{FuncCall 0-20 :Name "POSITION" :Args ({BinaryExpr 9-14 :Op BinOpEq :Left {VarRef 9-10 :Name "x"} :Right {VarRef 13-14 :Name "a"}} {VarRef 18-19 :Name "b"})}`},
		{"POSITION(NOT a IN b AND c)", `{FuncCall 0-26 :Name "POSITION" :Args ({UnaryExpr 9-14 :Op UnOpNot :Operand {VarRef 13-14 :Name "a"}} {BinaryExpr 18-25 :Op BinOpAnd :Left {VarRef 18-19 :Name "b"} :Right {VarRef 24-25 :Name "c"}})}`},
		{"POSITION(POSITION(a IN b) IN c)", `{FuncCall 0-31 :Name "POSITION" :Args ({FuncCall 9-25 :Name "POSITION" :Args ({VarRef 18-19 :Name "a"} {VarRef 23-24 :Name "b"})} {VarRef 29-30 :Name "c"})}`},
		// An IN in parentheses or in the comma form is a predicate.
		{"POSITION((a IN b) IN c)", `{FuncCall 0-23 :Name "POSITION" :Args ({InExpr 10-16 :Expr {VarRef 10-11 :Name "a"} :List ({VarRef 15-16 :Name "b"})} {VarRef 21-22 :Name "c"})}`},
		{"POSITION(a IN b, c)", `{FuncCall 0-19 :Name "POSITION" :Args ({InExpr 9-15 :Expr {VarRef 9-10 :Name "a"} :List ({VarRef 14-15 :Name "b"})} {VarRef 17-18 :Name "c"})}`},
		{"OVERLAY(a PLACING b FROM c)", `{FuncCall 0-27 :Name "OVERLAY" :Args ({VarRef 8-9 :Name "a"} {VarRef 18-19 :Name "b"} {VarRef 25-26 :Name "c"})}`},
		{"OVERLAY(a PLACING b FROM c FOR d)", `{FuncCall 0-33 :Name "OVERLAY" :Args ({VarRef 8-9 :Name "a"} {VarRef 18-19 :Name "b"} {VarRef 25-26 :Name "c"} {VarRef 31-32 :Name "d"})}`},
		{"OVERLAY(a, b, c)", `{FuncCall 0-16 :Name "OVERLAY" :Args ({VarRef 8-9 :Name "a"} {VarRef 11-12 :Name "b"} {VarRef 14-15 :Name "c"})}`},
		{"OVERLAY(a, b, c, d)", `{FuncCall 0-19 :Name "OVERLAY" :Args ({VarRef 8-9 :Name "a"} {VarRef 11-12 :Name "b"} {VarRef 14-15 :Name "c"} {VarRef 17-18 :Name "d"})}`},
		{"EVERY(a)", `{FuncCall 0-8 :Name "EVERY" :Args ({VarRef 6-7 :Name "a"})}`},
		{"ANY(a)", `{FuncCall 0-6 :Name "ANY" :Args ({VarRef 4-5 :Name "a"})}`},
		{"some(DISTINCT a)", `{FuncCall 0-16 :Name "SOME" :Args ({VarRef 14-15 :Name "a"}) :Quantifier QuantifierDistinct}`},
		{"CURRENT_USER", `{SessionAttribute 0-12 :Name "CURRENT_USER"}`},
		{"current_date", `{SessionAttribute 0-12 :Name "CURRENT_DATE"}`},
		{"EXCLUDED", `{VarRef 0-8 :Name "EXCLUDED"}`},
		{"@excluded", `{VarRef 0-9 :Name "excluded" :AtPrefixed true}`},
		{"a.b(c)", `{FuncCall 0-6 :Name "b" :Qualifier ({VarRef 0-1 :Name "a"}) :Args ({VarRef 4-5 :Name "c"})}`},
		{`"a".b.char_length(x)`, `{FuncCall 0-20 :Name "CHAR_LENGTH" :Qualifier ({VarRef 0-3 :Name "a" :CaseSensitive true} {VarRef 4-5 :Name "b"}) :Args ({VarRef 18-19 :Name "x"})}`},
		{"a & b || c", `{BinaryExpr 0-10 :Op BinOpConcat :Left {BinaryExpr 0-5 :Op BinOpBitAnd :Left {VarRef 0-1 :Name "a"} :Right {VarRef 4-5 :Name "b"}} :Right {VarRef 9-10 :Name "c"}}`},
		{"1 + 2 & 3", `{BinaryExpr 0-9 :Op BinOpBitAnd :Left {BinaryExpr 0-5 :Op BinOpAdd :Left {NumberLit 0-1 :Val "1"} :Right {NumberLit 4-5 :Val "2"}} :Right {NumberLit 8-9 :Val "3"}}`},
		{"VALUES (1, 2), (3)", `{ValuesExpr 0-18 :Rows ({ValueList 7-13 :Items ({NumberLit 8-9 :Val "1"} {NumberLit 11-12 :Val "2"})} {ValueList 15-18 :Items ({NumberLit 16-17 :Val "3"})})}`},
		{"(1, (2, 3))", `{ValueList 0-11 :Items ({NumberLit 1-2 :Val "1"} {ValueList 4-10 :Items ({NumberLit 5-6 :Val "2"} {NumberLit 8-9 :Val "3"})})}`},
	}
	for _, tc := range cases {
		expr, err := NewParser(tc.input).ParseExpr()
		if err != nil {
			t.Errorf("ParseExpr(%q): %v", tc.input, err)
			continue
		}
		if got := astdump.String(expr); got != tc.want {
			t.Errorf("ParseExpr(%q)\ngot:  %s\nwant: %s", tc.input, got, tc.want)
		}
		if loc := expr.GetLoc(); loc != (ast.Loc{Start: 0, End: len(tc.input)}) {
			t.Errorf("ParseExpr(%q).Loc = %+v, want 0..%d", tc.input, loc, len(tc.input))
		}
	}
	for _, bad := range []string{
		"POSITION(a)",
		"POSITION(a NOT IN b)",
		"OVERLAY(a, b)",
		"OVERLAY(a PLACING b)",
		"OVERLAY(a PLACING b FROM c, d)",
		"EVERY(*)",
		"SOME(a, b)",
		"CURRENT_TIME",
		"EXCLUDED(a)",
		"@a.b(c)",
		"a.COUNT(*)",
		"a.(b)",
		"VALUES",
		"VALUES ()",
		"VALUES (1),",
		"(1,)",
		"a &",
	} {
		if _, err := NewParser(bad).ParseExpr(); err == nil {
			t.Errorf("ParseExpr(%q): want an error", bad)
		}
	}
}
