package parser

import (
	"testing"

	"github.com/bytebase/omni/mysql/ast"
)

func TestOuterInto(t *testing.T) {
	const sql = "(SELECT 1) INTO @v"
	list, err := Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	sel := list.Items[0].(*ast.SelectStmt)
	if sel.Into == nil || sel.ParenSource == nil || sel.ParenSource.Into != nil || sel.Loc.End != len(sql) || sql[sel.ParenSource.Loc.Start:sel.ParenSource.Loc.End] != "SELECT 1" {
		t.Fatalf("unexpected tree: %+v", sel)
	}
}

func TestOuterIntoOracle(t *testing.T) {
	o := startParserOracle(t)
	for _, sql := range []string{
		"(SELECT 1) INTO @v",
		"((SELECT 1)) ORDER BY 1 LIMIT 1 INTO @v",
		"WITH c AS (SELECT 1) (SELECT * FROM c) INTO @v",
		"(SELECT 1) UNION (SELECT 2) LIMIT 1 INTO @v",
		"(SELECT 1) INTO @v FOR UPDATE",
		"(SELECT 1) FOR UPDATE INTO @v",
		"(SELECT 1) INTO @v INTO @w",
		"INSERT INTO t (SELECT 1) INTO @v",
		"SELECT * FROM ((SELECT 1) INTO @v) t",
		"(SELECT 1) INTO",
	} {
		want := o.prepareAccepts(t, sql)
		_, err := Parse(sql)
		if (err == nil) != want {
			t.Errorf("%q: MySQL accepts=%v, Parse returned %v", sql, want, err)
		}
	}
}
