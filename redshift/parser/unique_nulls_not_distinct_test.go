package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

func singleStmt(t *testing.T, sql string) nodes.Node {
	t.Helper()
	list, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q): %v", sql, err)
	}
	if list == nil || len(list.Items) != 1 {
		t.Fatalf("Parse(%q): expected 1 stmt, got %d", sql, len(list.Items))
	}
	raw := list.Items[0].(*nodes.RawStmt)
	return raw.Stmt
}

func TestOrderByNullsOrder(t *testing.T) {
	parseOK(t, "SELECT x FROM t ORDER BY x NULLS FIRST")
	parseOK(t, "SELECT x FROM t ORDER BY x NULLS LAST")
}
