package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// ansiSession is a session whose sql_mode holds ANSI_QUOTES until a statement
// runs, and then the default.
type ansiSession struct{ ran int }

func (s *ansiSession) ANSIQuotes() bool        { return s.ran == 0 }
func (s *ansiSession) Exec(nodes.Node, string) { s.ran++ }

func TestParseInSessionANSIQuotes(t *testing.T) {
	list, err := ParseInSession(`CREATE TABLE "a""b" ("c\d" INT, "_utf8mb4" INT); SELECT "x";`, &ansiSession{})
	if err != nil {
		t.Fatal(err)
	}
	create := list.Items[0].(*nodes.CreateTableStmt)
	if create.Table.Name != `a"b` || create.Columns[0].Name != `c\d` || create.Columns[1].Name != "_utf8mb4" {
		t.Errorf("got table %q, columns %q and %q", create.Table.Name, create.Columns[0].Name, create.Columns[1].Name)
	}
	if target := list.Items[1].(*nodes.SelectStmt).TargetList[0]; !isStringLit(target) {
		t.Errorf(`after the session runs a statement, "x" is %T, want a string`, target)
	}

	list, err = ParseInSession(`SELECT @"saved"`, &ansiSession{})
	if err != nil {
		t.Fatal(err)
	}
	if ref, ok := list.Items[0].(*nodes.SelectStmt).TargetList[0].(*nodes.VariableRef); !ok || ref.Name != "saved" {
		t.Errorf(`@"saved" is %#v, want the variable saved`, list.Items[0].(*nodes.SelectStmt).TargetList[0])
	}

	list, err = ParseInSession(`SELECT "_utf8mb4" 'label' FROM t`, &ansiSession{})
	if err != nil {
		t.Fatal(err)
	}
	if target := list.Items[0].(*nodes.SelectStmt).TargetList[0]; isStringLit(target) {
		t.Errorf(`"_utf8mb4" 'label' reads as a string, want the column _utf8mb4`)
	}
	for _, sql := range []string{`SELECT "@v" FROM t`, "SELECT `@v` FROM t"} {
		list, err = ParseInSession(sql, &ansiSession{})
		if err != nil {
			t.Fatal(err)
		}
		if ref, ok := list.Items[0].(*nodes.SelectStmt).TargetList[0].(*nodes.ColumnRef); !ok || ref.Column != "@v" {
			t.Errorf("%s reads %#v, want the column @v", sql, list.Items[0].(*nodes.SelectStmt).TargetList[0])
		}
	}

	for _, sql := range []string{
		`CREATE TABLE t (a INT COMMENT "c")`,
		`CREATE TABLE t (a VARCHAR(1) DEFAULT "x")`,
	} {
		if _, err := ParseInSession(sql, &ansiSession{}); err == nil {
			t.Errorf("%s parses under ANSI_QUOTES, which reads its '\"' as an identifier", sql)
		}
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%s): %v", sql, err)
		}
	}
}

func isStringLit(e nodes.ExprNode) bool {
	if r, ok := e.(*nodes.ResTarget); ok {
		e = r.Val
	}
	_, ok := e.(*nodes.StringLit)
	return ok
}
