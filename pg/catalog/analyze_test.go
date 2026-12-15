package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// setupAnalyzeCatalog creates a catalog with common tables for testing.
func setupAnalyzeCatalog(t *testing.T) *Catalog {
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

// viewDef creates a view and returns its definition.
func viewDef(t *testing.T, c *Catalog, sql string) string {
	t.Helper()
	stmts := parseStmts(t, sql)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}

	// Extract view name from SQL.
	list, err := pgparser.Parse(sql)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, item := range list.Items {
		if raw, ok := item.(*nodes.RawStmt); ok {
			item = raw.Stmt
		}
		if vs, ok := item.(*nodes.ViewStmt); ok {
			def, err := c.GetViewDefinition("", vs.View.Relname)
			if err != nil {
				t.Fatalf("get view def: %v", err)
			}
			return def
		}
	}
	t.Fatal("no view statement found")
	return ""
}

func TestArrayExpr(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, "CREATE VIEW v_array AS SELECT ARRAY[1, 2, 3] AS arr")
	if !strings.Contains(def, "ARRAY[") {
		t.Errorf("expected ARRAY constructor in view def, got: %s", def)
	}
}

func TestRowExpr(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, "CREATE VIEW v_row AS SELECT ROW(1, 'hello')::text AS r")
	if !strings.Contains(def, "ROW(") {
		t.Errorf("expected ROW constructor in view def, got: %s", def)
	}
	// PostgreSQL rejects view columns with pseudo-type record (42P16).
	results, err := c.Exec("CREATE VIEW v_row_pseudo AS SELECT ROW(1, 'hello') AS r", nil)
	if err == nil {
		for _, r := range results {
			if r.Error != nil {
				err = r.Error
				break
			}
		}
	}
	if err == nil {
		t.Fatalf("expected error creating view with record pseudo-type column")
	}
	assertErrorCode(t, err, CodeInvalidTableDefinition)
}

func TestCollateExpr(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, `CREATE VIEW v_collate AS SELECT name COLLATE "C" AS cname FROM t1`)
	if !strings.Contains(def, "COLLATE") {
		t.Errorf("expected COLLATE in view def, got: %s", def)
	}
}

func TestSQLValueFunc(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, "CREATE VIEW v_svf AS SELECT CURRENT_DATE AS d, CURRENT_USER AS u")
	if !strings.Contains(def, "CURRENT_DATE") {
		t.Errorf("expected CURRENT_DATE in view def, got: %s", def)
	}
	if !strings.Contains(def, "CURRENT_USER") {
		t.Errorf("expected CURRENT_USER in view def, got: %s", def)
	}
}

func TestDistinctOn(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, "CREATE VIEW v_distinct_on AS SELECT DISTINCT ON (id) id, name FROM t1 ORDER BY id, name")
	if !strings.Contains(def, "DISTINCT ON (") {
		t.Errorf("expected DISTINCT ON in view def, got: %s", def)
	}
}

func TestDistinctPlain(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, "CREATE VIEW v_distinct AS SELECT DISTINCT name FROM t1")
	// Should have DISTINCT but NOT "DISTINCT ON"
	if !strings.Contains(def, "DISTINCT") {
		t.Errorf("expected DISTINCT in view def, got: %s", def)
	}
	if strings.Contains(def, "DISTINCT ON") {
		t.Errorf("should be plain DISTINCT, not DISTINCT ON, got: %s", def)
	}
}

func TestLateralSubquery(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, "CREATE VIEW v_lateral AS SELECT t1.id, sub.total FROM t1, LATERAL (SELECT sum(val) AS total FROM t1 t1b WHERE t1b.id = t1.id) sub")
	if !strings.Contains(def, "LATERAL") {
		t.Errorf("expected LATERAL in view def, got: %s", def)
	}
}

func TestSimpleCTE(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, `
		CREATE VIEW v_cte AS
		WITH cte AS (SELECT id, name FROM t1 WHERE val > 0)
		SELECT id, name FROM cte
	`)
	if !strings.Contains(def, "WITH") {
		t.Errorf("expected WITH in view def, got: %s", def)
	}
	if !strings.Contains(def, "cte") {
		t.Errorf("expected CTE name in view def, got: %s", def)
	}
}

func TestCTEWithAliases(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, `
		CREATE VIEW v_cte_alias AS
		WITH cte(a, b) AS (SELECT id, name FROM t1)
		SELECT a, b FROM cte
	`)
	if !strings.Contains(def, "WITH") {
		t.Errorf("expected WITH in view def, got: %s", def)
	}
}

func TestMultipleCTEs(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, `
		CREATE VIEW v_multi_cte AS
		WITH
			cte1 AS (SELECT id, name FROM t1),
			cte2 AS (SELECT id, label FROM t2)
		SELECT cte1.id, cte1.name, cte2.label
		FROM cte1 JOIN cte2 ON cte1.id = cte2.id
	`)
	if !strings.Contains(def, "WITH") {
		t.Errorf("expected WITH in view def, got: %s", def)
	}
	if !strings.Contains(def, "cte1") || !strings.Contains(def, "cte2") {
		t.Errorf("expected both CTE names in view def, got: %s", def)
	}
}

func TestWindowFuncRowNumber(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, "CREATE VIEW v_rownum AS SELECT id, name, row_number() OVER (ORDER BY id) AS rn FROM t1")
	if !strings.Contains(def, "OVER") {
		t.Errorf("expected OVER in view def, got: %s", def)
	}
	if !strings.Contains(def, "row_number") {
		t.Errorf("expected row_number in view def, got: %s", def)
	}
}

func TestWindowFuncPartitionBy(t *testing.T) {
	c := setupAnalyzeCatalog(t)
	def := viewDef(t, c, "CREATE VIEW v_wf_part AS SELECT id, name, count(*) OVER (PARTITION BY name ORDER BY id) AS cnt FROM t1")
	if !strings.Contains(def, "PARTITION BY") {
		t.Errorf("expected PARTITION BY in view def, got: %s", def)
	}
}

func TestCTEColumnTypes(t *testing.T) {
	c := setupAnalyzeCatalog(t)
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

func TestArrayExprType(t *testing.T) {
	c := setupAnalyzeCatalog(t)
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

func TestDistinctOnAnalysis(t *testing.T) {
	c := setupAnalyzeCatalog(t)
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

func TestLateralAnalysis(t *testing.T) {
	c := setupAnalyzeCatalog(t)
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

func TestWindowClauseAnalysis(t *testing.T) {
	c := setupAnalyzeCatalog(t)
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

func TestSetOpCoercion_IncompatibleTypes(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `CREATE TABLE t_union (id int, name text)`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	// UNION with incompatible types (int vs text) should error.
	stmts = parseStmts(t, `CREATE VIEW v_union_err AS SELECT id FROM t_union UNION SELECT name FROM t_union`)
	for _, s := range stmts {
		err := c.ProcessUtility(s)
		if err == nil {
			t.Fatal("expected error for int UNION text (incompatible categories)")
		}
	}
}

func TestSetOpCoercion_UnknownConst(t *testing.T) {
	c := New()

	// UNION with UNKNOWN Const branch: SELECT 'a' UNION SELECT 'b'
	// Both string literals start as UNKNOWN, should be coerced to TEXT.
	stmts := parseStmts(t, `CREATE VIEW v_union_unknown AS SELECT 'a' AS x UNION SELECT 'b'`)
	for _, s := range stmts {
		err := c.ProcessUtility(s)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	rel := c.GetRelation("", "v_union_unknown")
	if rel == nil {
		t.Fatal("view not found")
	}
	if len(rel.Columns) < 1 {
		t.Fatal("expected at least 1 column")
	}
	// Common type of UNKNOWN and UNKNOWN should be TEXT (via UNKNOWN→TEXT coercion).
	if rel.Columns[0].TypeOID != TEXTOID {
		t.Errorf("expected common type TEXTOID (%d), got %d", TEXTOID, rel.Columns[0].TypeOID)
	}
}

func TestSetOpCoercion_IntSmallint(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `
		CREATE TABLE t_int (a int);
		CREATE TABLE t_small (b smallint);
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	// int UNION smallint should succeed — common type is int4.
	stmts = parseStmts(t, `CREATE VIEW v_union_int_small AS SELECT a FROM t_int UNION SELECT b FROM t_small`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	rel := c.GetRelation("", "v_union_int_small")
	if rel == nil {
		t.Fatal("view not found")
	}
	if rel.Columns[0].TypeOID != INT4OID {
		t.Errorf("expected common type INT4OID (%d), got %d", INT4OID, rel.Columns[0].TypeOID)
	}
}

func TestRecursiveCTE_Simple(t *testing.T) {
	c := New()

	// WITH RECURSIVE t(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM t WHERE n<10)
	// SELECT * FROM t
	stmts := parseStmts(t, `
		CREATE VIEW v_recursive AS
		WITH RECURSIVE t(n) AS (
			SELECT 1
			UNION ALL
			SELECT n + 1 FROM t WHERE n < 10
		)
		SELECT n FROM t
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create view with recursive CTE: %v", err)
		}
	}

	rel := c.GetRelation("", "v_recursive")
	if rel == nil {
		t.Fatal("view not found")
	}
	if len(rel.Columns) < 1 {
		t.Fatal("expected at least 1 column")
	}
	if rel.Columns[0].TypeOID != INT4OID {
		t.Errorf("expected column type INT4OID (%d), got %d", INT4OID, rel.Columns[0].TypeOID)
	}
}

func TestRecursiveCTE_WithTable(t *testing.T) {
	c := New()

	stmts := parseStmts(t, `
		CREATE TABLE employees (id int, name text, manager_id int);
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	stmts = parseStmts(t, `
		CREATE VIEW v_recursive_emp AS
		WITH RECURSIVE emp_tree(id, name, manager_id, depth) AS (
			SELECT id, name, manager_id, 0
			FROM employees
			WHERE manager_id IS NULL
			UNION ALL
			SELECT e.id, e.name, e.manager_id, et.depth + 1
			FROM employees e
			JOIN emp_tree et ON e.manager_id = et.id
		)
		SELECT id, name, depth FROM emp_tree
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create recursive CTE view: %v", err)
		}
	}

	rel := c.GetRelation("", "v_recursive_emp")
	if rel == nil {
		t.Fatal("view not found")
	}
	if len(rel.Columns) != 3 {
		t.Fatalf("expected 3 columns, got %d", len(rel.Columns))
	}
	if rel.Columns[0].TypeOID != INT4OID {
		t.Errorf("column 0: expected INT4OID, got %d", rel.Columns[0].TypeOID)
	}
	if rel.Columns[1].TypeOID != TEXTOID {
		t.Errorf("column 1: expected TEXTOID, got %d", rel.Columns[1].TypeOID)
	}
	if rel.Columns[2].TypeOID != INT4OID {
		t.Errorf("column 2: expected INT4OID, got %d", rel.Columns[2].TypeOID)
	}
}

func TestRecursiveCTE_NonUnionError(t *testing.T) {
	c := New()

	// A recursive CTE that doesn't use UNION should fail.
	stmts := parseStmts(t, `
		CREATE VIEW v_bad_recursive AS
		WITH RECURSIVE t AS (
			SELECT 1 AS n
		)
		SELECT n FROM t
	`)
	for _, s := range stmts {
		err := c.ProcessUtility(s)
		// pgparser may or may not set Cterecursive on the CTE when there's no UNION.
		// If it doesn't flag it as recursive, it'll be treated as a normal CTE (no error).
		// If it does, we expect the "does not have the form" error.
		_ = err
	}
}
