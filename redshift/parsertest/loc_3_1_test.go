package parsertest

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/parser"
)

func TestLocAlterDomainStmt(t *testing.T) {
	sql := "ALTER DOMAIN mydom SET NOT NULL"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterDomainStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterDomainStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterDomainStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterFunctionStmt(t *testing.T) {
	sql := "ALTER FUNCTION myfunc(int) STABLE"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterFunctionStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterFunctionStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterFunctionStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterObjectSchemaStmt(t *testing.T) {
	sql := "ALTER DOMAIN t SET SCHEMA newschema"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterObjectSchemaStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterObjectSchemaStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterObjectSchemaStmt text = %q, want %q", got, sql)
	}
}

func TestLocAlterOwnerStmt(t *testing.T) {
	// ALTER TABLE ... OWNER TO produces AlterTableStmt with AT_ChangeOwner cmd,
	// not AlterOwnerStmt. Use ALTER SCHEMA which produces AlterOwnerStmt.
	sql := "ALTER SCHEMA myschema OWNER TO newowner"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterOwnerStmt)
	if stmt.Loc.Start == -1 || stmt.Loc.End == -1 {
		t.Fatalf("AlterOwnerStmt Loc not set: %+v", stmt.Loc)
	}
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	if got != sql {
		t.Errorf("AlterOwnerStmt text = %q, want %q", got, sql)
	}
}
