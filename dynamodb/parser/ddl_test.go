package parser

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/dynamodb/ast"
	"github.com/bytebase/omni/enginetest/astdump"
)

// TestParser_CreateIndexBracketKeyLiteral verifies the literal keys a
// bracket path step takes in a CREATE INDEX path list.
//
// Grammar (PartiQLParser.g4:141):
//
//	pathSimpleSteps : BRACKET_LEFT key=literal BRACKET_RIGHT  # PathSimpleLiteral
//
// The grammar takes any literal, and the reference parser's visitor takes a
// number or a string and refuses the rest (PartiQLParserDefault.kt:859-876,
// "Expected an integer or string literal"): see
// TestParser_CreateIndexBracketKeyReject.
func TestParser_CreateIndexBracketKeyLiteral(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "string_key",
			input: "CREATE INDEX ON t (a['k'])",
			want:  `{CreateIndexStmt 0-26 :Table {VarRef 16-17 :Name "t"} :Paths ({PathExpr 19-25 :Root {VarRef 19-20 :Name "a"} :Steps ({IndexStep 20-25 :Index {StringLit 21-24 :Val "k"}})})}`,
		},
		{
			name:  "int_key",
			input: "CREATE INDEX ON t (a[42])",
			want:  `{CreateIndexStmt 0-25 :Table {VarRef 16-17 :Name "t"} :Paths ({PathExpr 19-24 :Root {VarRef 19-20 :Name "a"} :Steps ({IndexStep 20-24 :Index {NumberLit 21-23 :Val "42"}})})}`,
		},
		{
			name:  "decimal_key",
			input: "CREATE INDEX ON t (a[3.14])",
			want:  `{CreateIndexStmt 0-27 :Table {VarRef 16-17 :Name "t"} :Paths ({PathExpr 19-26 :Root {VarRef 19-20 :Name "a"} :Steps ({IndexStep 20-26 :Index {NumberLit 21-25 :Val "3.14"}})})}`,
		},
		{
			name:  "symbol_key",
			input: "CREATE INDEX ON t (a[b])",
			want:  `{CreateIndexStmt 0-24 :Table {VarRef 16-17 :Name "t"} :Paths ({PathExpr 19-23 :Root {VarRef 19-20 :Name "a"} :Steps ({IndexStep 20-23 :Index {VarRef 21-22 :Name "b"}})})}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			stmt, err := p.ParseStatement()
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got := astdump.String(stmt)
			if got != tc.want {
				t.Errorf("AST mismatch\ngot:  %s\nwant: %s", got, tc.want)
			}
		})
	}
}

// TestParser_CreateIndexBracketKeyReject verifies that the bracket-key path
// step still rejects everything the grammar forbids: a non-literal/
// non-symbol bracket key is not a valid `pathSimpleSteps`. Oracle (the
// generated ANTLR parser) rejects every input below.
//
// Negative coverage is required: routing the literal set through
// parseLiteral must NOT loosen the gate into accepting general expressions
// (e.g. `a[1+1]`, `a[(null)]`), an empty bracket, or a literal that is no
// number or string.
func TestParser_CreateIndexBracketKeyReject(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantErrIn string
	}{
		{
			name:      "empty_bracket",
			input:     "CREATE INDEX ON t (a[])",
			wantErrIn: "expected",
		},
		{
			name:      "missing_rbracket",
			input:     "CREATE INDEX ON t (a['k')",
			wantErrIn: "BRACKET_RIGHT",
		},
		{
			name:      "expr_not_literal",
			input:     "CREATE INDEX ON t (a[1+1])",
			wantErrIn: "BRACKET_RIGHT",
		},
		{
			name:      "paren_literal",
			input:     "CREATE INDEX ON t (a[(null)])",
			wantErrIn: "expected",
		},
		// Literals the grammar takes as a key and the reference parser's
		// visitor refuses (PartiQLParserDefault.kt:859-876).
		{name: "null_key", input: "CREATE INDEX ON t (a[null])", wantErrIn: "integer or string literal"},
		{name: "true_key", input: "CREATE INDEX ON t (a[true])", wantErrIn: "integer or string literal"},
		{name: "false_key", input: "CREATE INDEX ON t (a[false])", wantErrIn: "integer or string literal"},
		{name: "missing_key", input: "CREATE INDEX ON t (a[missing])", wantErrIn: "integer or string literal"},
		{name: "ion_key", input: "CREATE INDEX ON t (a[`42`])", wantErrIn: "integer or string literal"},
		{name: "dot_then_null_key", input: "CREATE INDEX ON t (a.b[null])", wantErrIn: "integer or string literal"},
		{name: "date_key", input: "CREATE INDEX ON t (a[DATE '2020-01-01'])", wantErrIn: "integer or string literal"},
		{name: "time_key", input: "CREATE INDEX ON t (a[TIME '12:00:00'])", wantErrIn: "integer or string literal"},
		{name: "timestamp_key", input: "CREATE INDEX ON t (a[TIMESTAMP '2020-01-01 00:00:00'])", wantErrIn: "integer or string literal"},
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

// TestParser_CreateTableDefinition covers CREATE TABLE's qualified name and
// column declarations, and DROP TABLE's qualified name
// (PartiQLParser.g4:75, 87-112), which the reference parser's visitor takes
// (visitCreateTable, visitColumnDeclaration, visitColumnConstraint).
func TestParser_CreateTableDefinition(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{
			"CREATE TABLE a.b",
			`{CreateTableStmt 0-16 :Name {VarRef 15-16 :Name "b"} :Qualifier ({VarRef 13-14 :Name "a"})}`,
		},
		{
			`CREATE TABLE "s".a.b`,
			`{CreateTableStmt 0-20 :Name {VarRef 19-20 :Name "b"} :Qualifier ({VarRef 13-16 :Name "s" :CaseSensitive true} {VarRef 17-18 :Name "a"})}`,
		},
		{
			"CREATE TABLE t(a INT)",
			`{CreateTableStmt 0-21 :Name {VarRef 13-14 :Name "t"} :Columns ({ColumnDef 15-20 :Name {VarRef 15-16 :Name "a"} :Type {TypeRef 17-20 :Name "INT"}})}`,
		},
		{
			"CREATE TABLE t(a NULL NULL, b DECIMAL(5, 2) NOT NULL, c zzz CONSTRAINT nn NOT NULL NULL)",
			`{CreateTableStmt 0-88 :Name {VarRef 13-14 :Name "t"} :Columns ({ColumnDef 15-26 :Name {VarRef 15-16 :Name "a"} :Type {TypeRef 17-21 :Name "NULL"} :Constraints ({ColumnConstraint 22-26})} {ColumnDef 28-52 :Name {VarRef 28-29 :Name "b"} :Type {TypeRef 30-43 :Name "DECIMAL" :Args (5 2)} :Constraints ({ColumnConstraint 44-52 :NotNull true})} {ColumnDef 54-87 :Name {VarRef 54-55 :Name "c"} :Type {TypeRef 56-59 :Name "zzz"} :Constraints ({ColumnConstraint 60-82 :Name {VarRef 71-73 :Name "nn"} :NotNull true} {ColumnConstraint 83-87})})}`,
		},
		{
			"DROP TABLE a.b",
			`{DropTableStmt 0-14 :Name {VarRef 13-14 :Name "b"} :Qualifier ({VarRef 11-12 :Name "a"})}`,
		},
	}
	for _, tc := range cases {
		stmt, err := NewParser(tc.input).ParseStatement()
		if err != nil {
			t.Errorf("ParseStatement(%q): %v", tc.input, err)
			continue
		}
		if got := astdump.String(stmt); got != tc.want {
			t.Errorf("ParseStatement(%q)\ngot:  %s\nwant: %s", tc.input, got, tc.want)
		}
		if loc := stmt.GetLoc(); loc != (ast.Loc{Start: 0, End: len(tc.input)}) {
			t.Errorf("ParseStatement(%q).Loc = %+v, want 0..%d", tc.input, loc, len(tc.input))
		}
	}
}
