package catalog

import (
	"testing"
)

// =============================================================================
// Phase 5: Type System Deepening Tests
// =============================================================================

// --- 5c. Array coercion ---

func TestPhase5_ArrayCoercion(t *testing.T) {
	c := New()

	// int4[] → int8[] should be possible via element implicit coercion.
	int4ArrayOID := c.findArrayType(INT4OID)
	int8ArrayOID := c.findArrayType(INT8OID)
	if int4ArrayOID == 0 || int8ArrayOID == 0 {
		t.Skip("missing array types for INT4/INT8")
	}

	if !c.CanCoerce(int4ArrayOID, int8ArrayOID, 'i') {
		t.Errorf("expected int4[] → int8[] implicit coercion to be possible")
	}
}

func TestPhase5_ArrayCoercionExplicit(t *testing.T) {
	c := New()

	// text[] → int4[] should NOT be possible implicitly.
	textArrayOID := c.findArrayType(TEXTOID)
	int4ArrayOID := c.findArrayType(INT4OID)
	if textArrayOID == 0 || int4ArrayOID == 0 {
		t.Skip("missing array types for TEXT/INT4")
	}

	if c.CanCoerce(textArrayOID, int4ArrayOID, 'i') {
		t.Errorf("expected text[] → int4[] implicit coercion to NOT be possible")
	}
}

func TestPhase5_ArrayCoercionSameType(t *testing.T) {
	c := New()

	// int4[] → int4[] should be relabel (same type).
	int4ArrayOID := c.findArrayType(INT4OID)
	if int4ArrayOID == 0 {
		t.Skip("missing array type for INT4")
	}

	p, _ := c.FindCoercionPathway(int4ArrayOID, int4ArrayOID, 'i')
	if p != CoercionRelabel {
		t.Errorf("expected CoercionRelabel for same array type, got %d", p)
	}
}

func TestPhase5_ArrayCoercionInView(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `
		CREATE TABLE arr_test (vals int[]);
		CREATE VIEW v_arr_cast AS SELECT vals::bigint[] AS bvals FROM arr_test;
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	rel := c.GetRelation("", "v_arr_cast")
	if rel == nil {
		t.Fatal("view not found")
	}
	if len(rel.Columns) < 1 {
		t.Fatal("expected at least 1 column")
	}
	int8ArrayOID := c.findArrayType(INT8OID)
	if int8ArrayOID == 0 {
		t.Skip("missing array type for INT8")
	}
	if rel.Columns[0].TypeOID != int8ArrayOID {
		t.Errorf("expected column type %d (int8[]), got %d", int8ArrayOID, rel.Columns[0].TypeOID)
	}
}
