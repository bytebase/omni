package catalog

import (
	"testing"
)

// =============================================================================
// SETOF Column Rejection Tests
// =============================================================================

func TestNonSetofColumnOK(t *testing.T) {
	c := New()

	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, false)
	if err := c.DefineRelation(stmt); err != nil {
		t.Fatal(err)
	}
}

// =============================================================================
// Column Count Limit Tests
// =============================================================================

func TestColumnCountAtLimit(t *testing.T) {
	c := New()

	// Build a table with exactly MaxHeapAttributeNumber columns.
	cols := make([]ColumnDef, MaxHeapAttributeNumber)
	for i := range cols {
		cols[i] = ColumnDef{Name: colName(i), Type: TypeName{Name: "int4", TypeMod: -1}}
	}
	stmt := makeCreateTableStmt("", "t", cols, false)
	if err := c.DefineRelation(stmt); err != nil {
		t.Fatal(err)
	}
}

func TestColumnCountOverLimit(t *testing.T) {
	c := New()

	cols := make([]ColumnDef, MaxHeapAttributeNumber+1)
	for i := range cols {
		cols[i] = ColumnDef{Name: colName(i), Type: TypeName{Name: "int4", TypeMod: -1}}
	}
	stmt := makeCreateTableStmt("", "t", cols, false)
	err := c.DefineRelation(stmt)
	assertErrorCode(t, err, CodeTooManyColumns)
}

func colName(i int) string {
	return "c" + string(rune('a'+i/26)) + string(rune('a'+i%26))
}

// =============================================================================
// Error Code Tests
// =============================================================================

func TestErrorCodeInvalidTableDefinition(t *testing.T) {
	if CodeInvalidTableDefinition != "42P16" {
		t.Errorf("CodeInvalidTableDefinition: got %q, want %q", CodeInvalidTableDefinition, "42P16")
	}
}

func TestErrorCodeInvalidColumnDefinition(t *testing.T) {
	if CodeInvalidColumnDefinition != "42611" {
		t.Errorf("CodeInvalidColumnDefinition: got %q, want %q", CodeInvalidColumnDefinition, "42611")
	}
}

func TestErrorCodeSyntaxError(t *testing.T) {
	if CodeSyntaxError != "42601" {
		t.Errorf("CodeSyntaxError: got %q, want %q", CodeSyntaxError, "42601")
	}
}

func TestErrorCodeTooManyColumns(t *testing.T) {
	if CodeTooManyColumns != "54011" {
		t.Errorf("CodeTooManyColumns: got %q, want %q", CodeTooManyColumns, "54011")
	}
}
