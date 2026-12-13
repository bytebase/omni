package astdump

import (
	"testing"

	"github.com/bytebase/omni/mysql/ast"
)

func TestPrint(t *testing.T) {
	alias := "x"
	for _, tc := range []struct {
		name         string
		node         any
		want, shaped string
	}{
		{"nil", nil, `<nil>`, `<nil>`},
		{"nil pointer", (*ast.IntLit)(nil), `<nil>`, `<nil>`},
		{"zero fields left out", &ast.IntLit{Loc: ast.Loc{Start: 7, End: 8}}, `{IntLit 7-8}`, `{IntLit}`},
		{"unknown position", &ast.ColumnRef{Column: `a"b`, Loc: ast.NoLoc()}, `{ColumnRef -1--1 :Column "a\"b"}`, `{ColumnRef :Column "a\"b"}`},
		{
			"enum whose zero is a value",
			&ast.BinaryExpr{Op: ast.BinOpAdd, Left: &ast.IntLit{Value: 1}, Right: &ast.IntLit{Value: -2}},
			`{BinaryExpr 0-0 :Op BinOpAdd :Left {IntLit 0-0 :Value 1} :Right {IntLit 0-0 :Value -2}}`,
			`{BinaryExpr :Op BinOpAdd :Left {IntLit :Value 1} :Right {IntLit :Value -2}}`,
		},
		{"enum with no such constant", &ast.BinaryExpr{Op: 999}, `{BinaryExpr 0-0 :Op 999}`, `{BinaryExpr :Op 999}`},
		{"enum whose zero is none", &ast.SelectStmt{}, `{SelectStmt 0-0}`, `{SelectStmt}`},
		{"empty list is not no list", &ast.InsertStmt{Columns: []*ast.ColumnRef{}}, `{InsertStmt 0-0 :Columns ()}`, `{InsertStmt :Columns ()}`},
		{"list", []*string{&alias, nil}, `("x" <nil>)`, `("x" <nil>)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := String(tc.node); got != tc.want {
				t.Errorf("String = %s, want %s", got, tc.want)
			}
			if got := Shape(tc.node); got != tc.shaped {
				t.Errorf("Shape = %s, want %s", got, tc.shaped)
			}
		})
	}
}
