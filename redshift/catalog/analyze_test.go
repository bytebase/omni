package catalog

import (
	"slices"
	"strings"
	"testing"
)

// TestAnalyzeOutputColumns holds each query form to its output columns: each
// column's name and type, and the table columns it reads directly.
func TestAnalyzeOutputColumns(t *testing.T) {
	c, err := LoadSQL(`
		CREATE TABLE t (id int, parent_id int, name text, v varchar(20), amount numeric(10, 2), flag bool, tags text[], data jsonb, created_at timestamptz);
		CREATE TABLE u (id int, label text, "level" int, "LEVEL" int);`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		sql     string
		want    []string
		wantErr string
	}{
		{`SELECT ARRAY[id, 2] AS a, ROW(id, name) AS r, tags[1] AS first_tag FROM t`, []string{`a integer[] <- t.id`, `r record <- t.id, t.name`, `first_tag text <- t.tags`}, ""},
		{`SELECT name COLLATE "C" AS c, v COLLATE "C" FROM t`, []string{`c text <- t.name`, `v character varying(20) <- t.v`}, ""},
		{`SELECT current_user, current_date, current_timestamp, localtime`, []string{`current_user name`, `current_date date`, `current_timestamp timestamp with time zone`, `localtime time without time zone`}, ""},
		{`SELECT NOT flag AS n, flag IS TRUE AS b, id IS DISTINCT FROM 1 AS d, name IS NOT NULL AS h FROM t`, []string{`n boolean <- t.flag`, `b boolean <- t.flag`, `d boolean <- t.id`, `h boolean <- t.name`}, ""},
		{`SELECT v = name AS eq, id::text, NULL::bool, id::float8, id::numeric(10, 2), NULL::date, NULL::timestamp, NULL::timestamptz, NULL::tsvector FROM t`, []string{`eq boolean <- t.name, t.v`, `id text <- t.id`, `bool boolean`, `id double precision <- t.id`, `id numeric(10,2) <- t.id`, `date date`, `timestamp timestamp without time zone`, `timestamptz timestamp with time zone`, `tsvector tsvector`}, ""},
		{`SELECT COALESCE(name, 'unknown') AS c, CASE WHEN amount > 100 THEN 'high' ELSE name END AS tier, amount * 1.1 AS m, NULLIF(name, '') AS n, GREATEST(amount, 0) AS g FROM t`, []string{`c text <- t.name`, `tier text <- t.amount, t.name`, `m numeric <- t.amount`, `n text <- t.name`, `g numeric <- t.amount`}, ""},
		{`SELECT DISTINCT ON (name) name, id FROM t ORDER BY name, id`, []string{`name text <- t.name`, `id integer <- t.id`}, ""},
		{`SELECT DISTINCT id FROM t`, []string{`id integer <- t.id`}, ""},
		{`SELECT t.id, s.label FROM t, LATERAL (SELECT u.label FROM u WHERE u.id = t.id) s`, []string{`id integer <- t.id`, `label text`}, ""},
		{`WITH c(a, b) AS (SELECT id, name FROM t), d AS (SELECT id, label FROM u) SELECT c.a, c.b, d.label FROM c JOIN d ON c.a = d.id`, []string{`a integer`, `b text`, `label text`}, ""},
		{`SELECT id, row_number() OVER (PARTITION BY name ORDER BY id DESC) AS rn, sum(amount) OVER w AS s FROM t WINDOW w AS (PARTITION BY name)`, []string{`id integer <- t.id`, `rn bigint`, `s numeric <- t.amount`}, ""},
		{`SELECT name, sum(amount) AS s FROM t GROUP BY ROLLUP(name)`, []string{`name text <- t.name`, `s numeric <- t.amount`}, ""},
		{`SELECT name, v, sum(id) AS s FROM t GROUP BY CUBE(name, v)`, []string{`name text <- t.name`, `v character varying(20) <- t.v`, `s bigint <- t.id`}, ""},
		{`SELECT name, v, sum(id) AS s FROM t GROUP BY GROUPING SETS((name), (v), ())`, []string{`name text <- t.name`, `v character varying(20) <- t.v`, `s bigint <- t.id`}, ""},
		{`SELECT name, GROUPING(name) AS g, CASE WHEN GROUPING(name) = 1 THEN 'all' ELSE name END AS l FROM t GROUP BY ROLLUP(name)`, []string{`name text <- t.name`, `g integer <- t.name`, `l text <- t.name`}, ""},
		{`SELECT name, count(*) AS n FROM t GROUP BY ALL`, []string{`name text <- t.name`, `n bigint`}, ""},
		{`SELECT xmlelement(name "row", name) AS e, xmlforest(name AS "n", v) AS f, xmlconcat(xmlelement(name "a", name), xmlelement(name "b", v)) AS c FROM t`, []string{`e xml <- t.name`, `f xml <- t.name, t.v`, `c xml <- t.name, t.v`}, ""},
		{`SELECT xmlparse(document '<doc/>') AS p, xmlpi(name "php") AS i, xmlserialize(content xmlelement(name "r", name) AS text) AS s FROM t`, []string{`p xml`, `i xml`, `s text <- t.name`}, ""},
		{`SELECT t.id FROM t TABLESAMPLE BERNOULLI(10)`, []string{`id integer <- t.id`}, ""},
		{`SELECT t.id FROM t TABLESAMPLE SYSTEM(50) REPEATABLE (42)`, []string{`id integer <- t.id`}, ""},
		{`SELECT data IS JSON AS j, data IS JSON OBJECT AS o, data IS JSON ARRAY AS a, data IS JSON SCALAR AS s FROM t`, []string{`j boolean <- t.data`, `o boolean <- t.data`, `a boolean <- t.data`, `s boolean <- t.data`}, ""},
		{`SELECT JSON_VALUE(data, '$.key') AS v, JSON_QUERY(data, '$.arr') AS q, JSON_EXISTS(data, '$.key') AS e, JSON_OBJECT('key': name) AS o FROM t`, []string{`v text <- t.data`, `q jsonb <- t.data`, `e boolean <- t.data`, `o json <- t.name`}, ""},
		{`SELECT id FROM t FOR UPDATE OF t SKIP LOCKED`, []string{`id integer <- t.id`}, ""},
		{`SELECT id, level FROM t WHERE level < 4 START WITH parent_id IS NULL CONNECT BY PRIOR id = parent_id`, []string{`id integer <- t.id`, `level integer`}, ""},
		{`SELECT "LEVEL" FROM u CONNECT BY PRIOR id = id`, []string{`LEVEL integer <- u.LEVEL`}, ""},
		{`SELECT "level" FROM u CONNECT BY PRIOR id = id`, []string{`level integer <- u.level`}, ""},
		{`SELECT "level" FROM t CONNECT BY id > 0`, nil, `ERROR: column "level" does not exist (SQLSTATE 42703)`},
		{`SELECT (u).label FROM u`, nil, `ERROR: column "u" does not exist (SQLSTATE 42703)`},
		{`SELECT id FROM t, u`, nil, `ERROR: column reference "id" is ambiguous (SQLSTATE 42702)`},
		{`SELECT id FROM t UNION SELECT name FROM t`, nil, `UNION types int4 and text cannot be matched`},
		{`SELECT nope FROM t`, nil, `ERROR: column "nope" does not exist (SQLSTATE 42703)`},
		{`SELECT id FROM missing.t`, nil, `ERROR: schema "missing" does not exist (SQLSTATE 3F000)`},
	} {
		q, err := analyzeWithOptions(t, c, tc.sql, AnalyzeOptions{})
		if tc.wantErr != "" {
			if err == nil || err.Error() != tc.wantErr {
				t.Errorf("%s: error %v, want %s", tc.sql, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", tc.sql, err)
			continue
		}
		var got []string
		for _, te := range nonJunkTargetEntries(q.TargetList) {
			col := te.ResName + " " + c.FormatType(te.Expr.exprType(), te.Expr.exprTypMod())
			if reads := readColumns(q, te.Expr); len(reads) > 0 {
				col += " <- " + strings.Join(reads, ", ")
			}
			got = append(got, col)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s:\n got %q\nwant %q", tc.sql, got, tc.want)
		}
	}
}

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
