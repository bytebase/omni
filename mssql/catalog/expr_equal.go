package catalog

import (
	"reflect"
	"strings"

	"github.com/bytebase/omni/mssql/ast"
	mssqlparser "github.com/bytebase/omni/mssql/parser"
)

// sameParsedExpression reports whether two expressions parse to the same
// tree once SQL Server's stored rewriting is undone, so a written
// CHECK (a BETWEEN 1 AND 10) matches the stored ([a]>=(1) AND [a]<=(10)).
// Parentheses, identifier quoting and the case of keywords, built-in
// functions and built-in types are ignored; names and string literals are
// compared as written. Text either side cannot parse is never the same.
func sameParsedExpression(a, b string) bool {
	x, y := parseExpression("SELECT 1 WHERE "+a), parseExpression("SELECT 1 WHERE "+b)
	if x == nil || y == nil {
		x, y = parseExpression("SELECT "+a), parseExpression("SELECT "+b)
	}
	if x == nil || y == nil {
		return false
	}
	return reflect.DeepEqual(canonicalExpr(x), canonicalExpr(y))
}

// computedTypesEqual compares two computed column types, "AS <expression>"
// with an optional " PERSISTED".
func computedTypesEqual(a, b string) bool {
	if expressionsEqual(a, b) {
		return true
	}
	ea, pa, oka := splitComputedType(a)
	eb, pb, okb := splitComputedType(b)
	return oka && okb && pa == pb && sameParsedExpression(ea, eb)
}

func splitComputedType(columnType string) (expression string, persisted bool, ok bool) {
	expression, ok = strings.CutPrefix(strings.TrimSpace(columnType), "AS ")
	if !ok {
		return "", false, false
	}
	if len(expression) > len(" PERSISTED") && strings.EqualFold(expression[len(expression)-len(" PERSISTED"):], " PERSISTED") {
		return expression[:len(expression)-len(" PERSISTED")], true, true
	}
	return expression, false, true
}

// parseExpression returns the WHERE predicate of sql, or else its single
// select-list expression.
func parseExpression(sql string) ast.Node {
	list, err := mssqlparser.Parse(sql + "\n")
	if err != nil || list == nil || len(list.Items) != 1 {
		return nil
	}
	stmt, ok := list.Items[0].(*ast.SelectStmt)
	if !ok {
		return nil
	}
	if stmt.WhereClause != nil {
		return stmt.WhereClause
	}
	if stmt.TargetList == nil || len(stmt.TargetList.Items) != 1 {
		return nil
	}
	target, ok := stmt.TargetList.Items[0].(*ast.ResTarget)
	if !ok || target.Name != "" {
		return nil
	}
	return target.Val
}

// canonicalExpr rewrites a freshly parsed tree, in place, into the form SQL
// Server stores: BETWEEN and IN become comparisons (IN's in reverse order, as
// the server writes them), NOT LIKE becomes NOT over LIKE, CAST becomes
// CONVERT, IIF becomes CASE and a niladic keyword becomes its function. It
// drops parentheses and unary plus, zeroes positions, and folds case where
// SQL Server ignores it.
func canonicalExpr(n ast.Node) ast.Node {
	switch v := n.(type) {
	case *ast.ParenExpr:
		return canonicalExpr(v.Expr)
	case *ast.UnaryExpr:
		if v.Op == ast.UnaryPlus {
			return canonicalExpr(v.Operand)
		}
	case *ast.BetweenExpr:
		e := ast.ExprNode(&ast.BinaryExpr{
			Op:    ast.BinOpAnd,
			Left:  &ast.BinaryExpr{Op: ast.BinOpGte, Left: v.Expr, Right: v.Low},
			Right: &ast.BinaryExpr{Op: ast.BinOpLte, Left: v.Expr, Right: v.High},
		})
		return canonicalExpr(negate(e, v.Not))
	case *ast.InExpr:
		if v.Subquery == nil && v.List != nil && len(v.List.Items) > 0 {
			var e ast.ExprNode
			for i := len(v.List.Items) - 1; i >= 0; i-- {
				item, ok := v.List.Items[i].(ast.ExprNode)
				if !ok {
					break
				}
				eq := &ast.BinaryExpr{Op: ast.BinOpEq, Left: v.Expr, Right: item}
				if e == nil {
					e = eq
				} else {
					e = &ast.BinaryExpr{Op: ast.BinOpOr, Left: e, Right: eq}
				}
			}
			return canonicalExpr(negate(e, v.Not))
		}
	case *ast.LikeExpr:
		if v.Not {
			v.Not = false
			return canonicalExpr(negate(v, true))
		}
	case *ast.CastExpr:
		return canonicalExpr(&ast.ConvertExpr{DataType: v.DataType, Expr: v.Expr})
	case *ast.FuncCallExpr:
		// A built-in function is never schema-qualified, and a user-defined
		// scalar function always is; only a built-in's name ignores case.
		if name := v.Name; name != nil && name.Schema == "" && name.Database == "" && name.Server == "" {
			name.Object = strings.ToLower(name.Object)
			if stored, ok := niladicFunctions[name.Object]; ok && v.Args == nil {
				name.Object = stored
			}
		}
	case *ast.DataType:
		if name := strings.ToLower(v.Name); v.Schema == "" && isBuiltinSQLServerType(strings.ReplaceAll(name, " ", "")) {
			v.Name = name
		}
	case *ast.IifExpr:
		return canonicalExpr(&ast.CaseExpr{
			WhenList: &ast.List{Items: []ast.Node{&ast.CaseWhen{Condition: v.Condition, Result: v.TrueVal}}},
			ElseExpr: v.FalseVal,
		})
	}
	if n == nil || reflect.ValueOf(n).IsNil() {
		return n
	}
	canonicalFields(reflect.ValueOf(n).Elem(), keepsCase(n))
	return n
}

// niladicFunctions are the functions SQL Server stores in place of the
// niladic keywords.
var niladicFunctions = map[string]string{
	"current_timestamp": "getdate",
	"current_user":      "user_name",
	"session_user":      "user_name",
	"user":              "user_name",
	"system_user":       "suser_sname",
}

func negate(e ast.ExprNode, not bool) ast.ExprNode {
	if !not {
		return e
	}
	return &ast.UnaryExpr{Op: ast.UnaryNot, Operand: e}
}

// keepsCase reports whether n's strings are compared as written: a string
// literal's, and names, which a case-sensitive database tells apart.
func keepsCase(n ast.Node) bool {
	switch v := n.(type) {
	case *ast.Literal:
		return v.Type == ast.LitString
	case *ast.ColumnRef, *ast.TableRef, *ast.DataType:
		return true
	}
	return false
}

var (
	locType  = reflect.TypeFor[ast.Loc]()
	nodeType = reflect.TypeFor[ast.Node]()
)

func canonicalFields(s reflect.Value, keepCase bool) {
	for i := 0; i < s.NumField(); i++ {
		f := s.Field(i)
		switch {
		case f.Type() == locType:
			f.Set(reflect.Zero(locType))
		case f.Kind() == reflect.String && !keepCase:
			f.SetString(strings.ToLower(f.String()))
		case f.Kind() == reflect.Slice && f.Type().Elem() == nodeType:
			for j := 0; j < f.Len(); j++ {
				if item := f.Index(j); !item.IsNil() {
					item.Set(reflect.ValueOf(canonicalExpr(item.Interface().(ast.Node))))
				}
			}
		case f.Type().Implements(nodeType) && !f.IsNil():
			if c := canonicalExpr(f.Interface().(ast.Node)); reflect.TypeOf(c).AssignableTo(f.Type()) {
				f.Set(reflect.ValueOf(c))
			}
		}
	}
}
