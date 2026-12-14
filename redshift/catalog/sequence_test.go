package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// ---------------------------------------------------------------------------
// Test helpers for sequence statements
// ---------------------------------------------------------------------------

func makeCreateSeqStmt(schema, name string, ifNotExists bool, opts ...*nodes.DefElem) *nodes.CreateSeqStmt {
	stmt := &nodes.CreateSeqStmt{
		Sequence:    &nodes.RangeVar{Schemaname: schema, Relname: name},
		IfNotExists: ifNotExists,
	}
	if len(opts) > 0 {
		items := make([]nodes.Node, len(opts))
		for i, o := range opts {
			items[i] = o
		}
		stmt.Options = &nodes.List{Items: items}
	}
	return stmt
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestCreateSequenceIfNotExists(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))
	err := c.DefineSequence(makeCreateSeqStmt("", "s", true))
	if err != nil {
		t.Fatal(err)
	}
}

func TestSequenceConflictsWithRelation(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, false))
	err := c.DefineSequence(makeCreateSeqStmt("", "t", false))
	assertCode(t, err, CodeDuplicateTable)
}

func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with code %s, got nil", code)
	}
	pgErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T: %v", err, err)
	}
	if pgErr.Code != code {
		t.Errorf("code: got %s, want %s (msg: %s)", pgErr.Code, code, pgErr.Message)
	}
}
