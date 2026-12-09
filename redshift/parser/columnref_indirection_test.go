package parser

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// indirectionShape writes the columnref, func_name and indirection nodes of
// an expression compactly: Col(a.b) for a ColumnRef, Ind(<arg>; [1], f, *)
// for an A_Indirection, Func(a.b.c) for a FuncCall's name, Cast(a.b 'x') for
// a typed constant.
func indirectionShape(n nodes.Node) string {
	names := func(l *nodes.List) string {
		var parts []string
		for _, item := range l.Items {
			parts = append(parts, indirectionShape(item))
		}
		return strings.Join(parts, ".")
	}
	switch v := n.(type) {
	case *nodes.ColumnRef:
		return "Col(" + names(v.Fields) + ")"
	case *nodes.A_Indirection:
		var parts []string
		for _, item := range v.Indirection.Items {
			parts = append(parts, indirectionShape(item))
		}
		return "Ind(" + indirectionShape(v.Arg) + "; " + strings.Join(parts, ", ") + ")"
	case *nodes.A_Indices:
		if v.IsSlice {
			return "[" + indirectionShape(v.Lidx) + ":" + indirectionShape(v.Uidx) + "]"
		}
		return "[" + indirectionShape(v.Uidx) + "]"
	case *nodes.String:
		return v.Str
	case *nodes.A_Star:
		return "*"
	case *nodes.A_Const:
		if i, ok := v.Val.(*nodes.Integer); ok {
			return fmt.Sprint(i.Ival)
		}
		if s, ok := v.Val.(*nodes.String); ok {
			return "'" + s.Str + "'"
		}
	case *nodes.ParamRef:
		return fmt.Sprintf("$%d", v.Number)
	case *nodes.FuncCall:
		return "Func(" + names(v.Funcname) + ")"
	case *nodes.TypeCast:
		return "Cast(" + names(v.TypeName.Names) + " " + indirectionShape(v.Arg) + ")"
	case nil:
		return ""
	}
	return fmt.Sprintf("%T", n)
}

// firstTarget parses sql, a SELECT, and returns its first target's value.
func firstTarget(t *testing.T, sql string) nodes.Node {
	t.Helper()
	list, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q): %v", sql, err)
	}
	sel := list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.SelectStmt)
	return sel.TargetList.Items[0].(*nodes.ResTarget).Val
}

// TestColumnRefIndirectionShape: a columnref reads its whole indirection,
// fields after subscripts included, and builds what gram.y's makeColumnRef
// builds: the fields before the first subscript in the ColumnRef, the
// subscript and everything after it in one A_Indirection over it. A '(' or a
// string constant after the indirection makes it a func_name of any length.
func TestColumnRefIndirectionShape(t *testing.T) {
	tests := []struct {
		sql  string
		want string
	}{
		{"SELECT a FROM t", "Col(a)"},
		{"SELECT a.b.c.d FROM t", "Col(a.b.c.d)"},
		{"SELECT a.b.* FROM t", "Col(a.b.*)"},
		{"SELECT a[1] FROM t", "Ind(Col(a); [1])"},
		{"SELECT c2[2].f2 FROM t", "Ind(Col(c2); [2], f2)"},
		{"SELECT s.t.a[1].b[2] FROM t", "Ind(Col(s.t.a); [1], b, [2])"},
		{"SELECT a[1][2] FROM t", "Ind(Col(a); [1], [2])"},
		{"SELECT a[1:2].f FROM t", "Ind(Col(a); [1:2], f)"},
		{"SELECT a[1].* FROM t", "Ind(Col(a); [1], *)"},
		{"SELECT value[1].r FROM t", "Ind(Col(value); [1], r)"},
		{"SELECT $1[1].f", "Ind($1; [1], f)"},
		{"SELECT a.b.c(1)", "Func(a.b.c)"},
		{"SELECT a.b.c.d()", "Func(a.b.c.d)"},
		{"SELECT a.b.c 'x'", "Cast(a.b.c 'x')"},
		{"SELECT a 'x'", "Cast(a 'x')"},
		// SUPER navigation, as AWS's "Querying semistructured data" page
		// writes it: anywhere a column reference may stand.
		{"SELECT c_orders[0].o_orderkey FROM customer_orders_lineitem", "Ind(Col(c_orders); [0], o_orderkey)"},
		{"SELECT c.c_orders[1][1] FROM customer_orders_lineitem c", "Ind(Col(c.c_orders); [1], [1])"},
		{"SELECT all_data.data.pnr.events[0].\"eventType\" FROM test_json", "Ind(Col(all_data.data.pnr.events); [0], eventType)"},
	}
	for _, tc := range tests {
		if got := indirectionShape(firstTarget(t, tc.sql)); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.sql, got, tc.want)
		}
	}
}

// TestColumnRefIndirectionLoc: the ColumnRef spans its fields before the
// first subscript, and the A_Indirection the whole columnref.
func TestColumnRefIndirectionLoc(t *testing.T) {
	sql := "SELECT s.t.a[1].b[2] FROM t"
	ind := firstTarget(t, sql).(*nodes.A_Indirection)
	if got := sql[ind.Loc.Start:ind.Loc.End]; got != "s.t.a[1].b[2]" {
		t.Errorf("A_Indirection text = %q", got)
	}
	cr := ind.Arg.(*nodes.ColumnRef)
	if got := sql[cr.Loc.Start:cr.Loc.End]; got != "s.t.a" {
		t.Errorf("ColumnRef text = %q", got)
	}
	ai := ind.Indirection.Items[0].(*nodes.A_Indices)
	if got := sql[ai.Loc.Start:ai.Loc.End]; got != "[1]" {
		t.Errorf("A_Indices text = %q", got)
	}
}

// TestIndirectionErrors: what Redshift's parser refuses in an indirection,
// with the message. check_func_name refuses a func_name holding a subscript
// or '*', at the '(' or the string constant after it; a field after a '*'
// is refused at its '.' (parseRedshiftNavigation).
func TestIndirectionErrors(t *testing.T) {
	tests := []struct {
		sql  string
		want string
	}{
		{"SELECT a.*.b FROM t", `syntax error at or near "."`},
		{"SELECT a[1].*.b FROM t", `syntax error at or near "."`},
		{"SELECT t.*[1].b FROM t", `syntax error at or near "."`},
		{"SELECT a[1].b(1) FROM t", `syntax error at or near "("`},
		{"SELECT a.*(1) FROM t", `syntax error at or near "("`},
		{"SELECT a[1].b 'x' FROM t", `syntax error at or near "'x'"`},
		{"SELECT json_parse('[1]')[0](1)", `syntax error at or near "("`},
		{"SELECT f(x).*", `syntax error at or near "*"`},
	}
	for _, tc := range tests {
		_, err := Parse(tc.sql)
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Errorf("%s: err = %v, want %s", tc.sql, err, tc.want)
			continue
		}
		if pe.Message != tc.want {
			t.Errorf("%s: message %q, want %q", tc.sql, pe.Message, tc.want)
		}
	}
}

// TestNavigationAfterAnyOperand: SUPER navigation, subscripts and fields in
// any order, follows any operand, a function result included. AWS places it
// "anywhere in a query where there are normally column references" and
// shows no form refused, so the parser keeps every subscript it took before
// a field could follow a subscript (a constant's, an ARRAY's, a CASE's,
// t.*[1], $1.*.a) and reads a field after a function result
// (json_parse(...).a), which PostgreSQL's grammar refuses.
func TestNavigationAfterAnyOperand(t *testing.T) {
	tests := []struct {
		sql  string
		want string
	}{
		{`SELECT json_parse('[1,2]')[0]`, "Ind(Func(json_parse); [0])"},
		{`SELECT json_parse('{"a":1}').a`, "Ind(Func(json_parse); a)"},
		{`SELECT json_parse('{"a":[1]}').a[0]`, "Ind(Func(json_parse); a, [0])"},
		{`SELECT json_parse('{"a":{"b":1}}').a.b`, "Ind(Func(json_parse); a, b)"},
		{`SELECT json_parse('[[1]]')[0][0]`, "Ind(Func(json_parse); [0], [0])"},
		{`SELECT (json_parse('[1,2]'))[0]`, "Ind(Func(json_parse); [0])"},
		{`SELECT (json_parse('{"a":1}')).a`, "Ind(Func(json_parse); a)"},
		{`SELECT f(x)[1].a`, "Ind(Func(f); [1], a)"},
		{`SELECT ARRAY[1, 2][1]`, "Ind(*ast.A_ArrayExpr; [1])"},
		{`SELECT 1[1]`, "Ind(1; [1])"},
		{`SELECT CASE WHEN true THEN a END[1] FROM t`, "Ind(*ast.CaseExpr; [1])"},
		{`SELECT t.*[1] FROM t`, "Ind(Col(t.*); [1])"},
		{`SELECT $1.*.a`, "Ind($1; *, a)"},
		{`SELECT json_table.data.ITEMS.Name FROM (SELECT json_parse('{"ITEMS":{"Name":"TV"}}') AS data) AS json_table`, "Col(json_table.data.items.name)"},
	}
	for _, tc := range tests {
		if got := indirectionShape(firstTarget(t, tc.sql)); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.sql, got, tc.want)
		}
	}
	// Navigation binds as a cast does: before a unary minus, an operator or
	// a cast after it.
	for _, sql := range []string{
		`SELECT -json_parse('[1,2]')[0]`,
		`SELECT json_parse('{"a":1}').a::varchar`,
		`SELECT x FROM t WHERE json_parse(s).a = 1`,
		`SELECT json_typeof(json_parse('[1,2]')[0])`,
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("%s: %v", sql, err)
		}
	}
}

// TestColumnRefQuotedOneName: a ColumnRef of one delimited name records it
// (Quoted, which CONNECT BY's LEVEL reads), subscripted or not; a qualified
// one does not.
func TestColumnRefQuotedOneName(t *testing.T) {
	tests := []struct {
		sql  string
		want bool
	}{
		{`SELECT "level" FROM t`, true},
		{`SELECT "level"[1] FROM t`, true},
		{`SELECT "level"[1].a FROM t`, true},
		{`SELECT level FROM t`, false},
		{`SELECT "t".level FROM t`, false},
		{`SELECT "t".level[1] FROM t`, false},
	}
	for _, tc := range tests {
		n := firstTarget(t, tc.sql)
		if ind, ok := n.(*nodes.A_Indirection); ok {
			n = ind.Arg
		}
		if got := n.(*nodes.ColumnRef).Quoted; got != tc.want {
			t.Errorf("%s: Quoted = %v, want %v", tc.sql, got, tc.want)
		}
	}
}
