package parsertest

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/parser"
)

// ---------------------------------------------------------------------------
// Section 2.3: Foreign data wrapper nodes
// ---------------------------------------------------------------------------

func TestLocCreatePLangStmt(t *testing.T) {
	sql := "CREATE LANGUAGE plmylang"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	n := raw.Stmt.(*nodes.CreatePLangStmt)
	got := sql[n.Loc.Start:n.Loc.End]
	want := "CREATE LANGUAGE plmylang"
	if got != want {
		t.Errorf("CreatePLangStmt text = %q, want %q", got, want)
	}
}
