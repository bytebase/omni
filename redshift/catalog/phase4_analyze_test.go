package catalog

import (
	"testing"
)

// =============================================================================
// Phase 4: Analyze + Deparse Extension Tests
// =============================================================================

// setupPhase4 creates a catalog with common tables for testing.
func setupPhase4(t *testing.T) *Catalog {
	t.Helper()
	c := New()
	stmts := parseStmts(t, `
		CREATE TABLE t1 (id int, name text, val int);
		CREATE TABLE t2 (id int, label text, amount numeric);
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	return c
}

// --- Analyze correctness ---

func TestPhase4_CTEColumnTypes(t *testing.T) {
	c := setupPhase4(t)
	stmts := parseStmts(t, `
		CREATE VIEW v_cte_types AS
		WITH cte AS (SELECT id, name FROM t1)
		SELECT id, name FROM cte
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}

	rel := c.GetRelation("", "v_cte_types")
	if rel == nil {
		t.Fatal("view not found")
	}
	if len(rel.Columns) < 2 {
		t.Fatalf("expected at least 2 columns, got %d", len(rel.Columns))
	}
	if rel.Columns[0].TypeOID != INT4OID {
		t.Errorf("expected column 0 type INT4OID, got %d", rel.Columns[0].TypeOID)
	}
	if rel.Columns[1].TypeOID != TEXTOID {
		t.Errorf("expected column 1 type TEXTOID, got %d", rel.Columns[1].TypeOID)
	}
}

func TestPhase4_ArrayExprType(t *testing.T) {
	c := setupPhase4(t)
	stmts := parseStmts(t, "CREATE VIEW v_arr_type AS SELECT ARRAY[1, 2, 3] AS arr")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}

	rel := c.GetRelation("", "v_arr_type")
	if rel == nil {
		t.Fatal("view not found")
	}
	if len(rel.Columns) < 1 {
		t.Fatal("expected at least 1 column")
	}
	// Array of INT4 should be INT4ARRAYOID (1007).
	arrType := c.findArrayType(INT4OID)
	if arrType == 0 {
		t.Skip("no array type for INT4OID in catalog")
	}
	if rel.Columns[0].TypeOID != arrType {
		t.Errorf("expected column type %d (int4[]), got %d", arrType, rel.Columns[0].TypeOID)
	}
}

func TestPhase4_DistinctOnAnalysis(t *testing.T) {
	c := setupPhase4(t)
	stmts := parseStmts(t, "CREATE VIEW v_don_test AS SELECT DISTINCT ON (id) id, name FROM t1 ORDER BY id, name")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}

	rel := c.GetRelation("", "v_don_test")
	if rel == nil {
		t.Fatal("view not found")
	}
	if rel.AnalyzedQuery == nil {
		t.Fatal("no analyzed query")
	}
	if !rel.AnalyzedQuery.Distinct {
		t.Error("expected Distinct=true")
	}
	if len(rel.AnalyzedQuery.DistinctOn) == 0 {
		t.Error("expected DistinctOn to be populated")
	}
}

func TestPhase4_LateralAnalysis(t *testing.T) {
	c := setupPhase4(t)
	sql := "CREATE VIEW v_lat_test AS SELECT t1.id, sub.total FROM t1, LATERAL (SELECT sum(val) AS total FROM t1 t1b WHERE t1b.id = t1.id) sub"
	stmts := parseStmts(t, sql)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}

	rel := c.GetRelation("", "v_lat_test")
	if rel == nil {
		t.Fatal("view not found")
	}
	if rel.AnalyzedQuery == nil {
		t.Fatal("no analyzed query")
	}

	// Check that one RTE is marked LATERAL.
	foundLateral := false
	for _, rte := range rel.AnalyzedQuery.RangeTable {
		if rte.Lateral {
			foundLateral = true
			break
		}
	}
	if !foundLateral {
		t.Error("expected one RTE with Lateral=true")
	}
}

func TestPhase4_WindowClauseAnalysis(t *testing.T) {
	c := setupPhase4(t)
	stmts := parseStmts(t, "CREATE VIEW v_wc_test AS SELECT id, name, row_number() OVER (ORDER BY id) AS rn FROM t1")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}

	rel := c.GetRelation("", "v_wc_test")
	if rel == nil {
		t.Fatal("view not found")
	}
	if rel.AnalyzedQuery == nil {
		t.Fatal("no analyzed query")
	}
	if len(rel.AnalyzedQuery.WindowClause) == 0 {
		t.Error("expected WindowClause to be populated")
	}
}
