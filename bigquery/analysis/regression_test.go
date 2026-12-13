package analysis

import (
	"sort"
	"testing"
)

// This file holds one permanent regression test per review finding (the Codex
// lens, review-gate.md), so a future change that reintroduces the defect fails
// loudly. Each test names the finding it pins.

// Finding #1: column-ref qualifiers must bucket by the SAME dialect rule as
// table paths, so a columnRef's Catalog/Database/Schema/Table line up with the
// matching tableAccess.
func TestRegression_ColumnRefDialectBucketing(t *testing.T) {
	// BigQuery proj.ds.t.c → column c of table proj.ds.t.
	span, err := syntacticQuerySpan("SELECT proj.ds.t.c FROM proj.ds.t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if len(span.AccessTables) != 1 {
		t.Fatalf("want 1 table, got %d (%v)", len(span.AccessTables), tableNames(span))
	}
	ta := span.AccessTables[0]
	if ta.Catalog != "proj" || ta.Database != "ds" || ta.Table != "t" {
		t.Fatalf("table buckets = {Catalog:%q Database:%q Schema:%q Table:%q}, want {proj ds \"\" t}",
			ta.Catalog, ta.Database, ta.Schema, ta.Table)
	}
	if len(span.Results) != 1 || len(span.Results[0].SourceColumns) != 1 {
		t.Fatalf("want 1 result with 1 source column, got %+v", span.Results)
	}
	col := span.Results[0].SourceColumns[0]
	// The column's qualifier fields must match the table's, NOT the old
	// table/schema/database/catalog-right-to-left bucketing.
	if col.Catalog != ta.Catalog || col.Database != ta.Database ||
		col.Schema != ta.Schema || col.Table != ta.Table || col.Column != "c" {
		t.Errorf("column ref = {Catalog:%q Database:%q Schema:%q Table:%q Column:%q}, "+
			"want it to match table {%q %q %q %q} with Column=c",
			col.Catalog, col.Database, col.Schema, col.Table, col.Column,
			ta.Catalog, ta.Database, ta.Schema, ta.Table)
	}
}

// Finding #3: DROP/ALTER of non-table objects (SCHEMA/DATABASE/INDEX) must NOT
// produce fake AccessTables entries.
func TestRegression_DDLNonTableObjects(t *testing.T) {
	tests := []struct {
		sql  string
		want int // expected AccessTables count
	}{
		{"DROP DATABASE d", 0},
		{"ALTER SCHEMA s SET OPTIONS ()", 0},
	}
	for _, tc := range tests {
		t.Run(tc.sql, func(t *testing.T) {
			span, err := syntacticQuerySpan(tc.sql)
			if err != nil {
				t.Fatalf("syntacticQuerySpan(%q) error: %v", tc.sql, err)
			}
			if len(span.AccessTables) != tc.want {
				t.Errorf("AccessTables = %v (%d), want %d", tableNames(span), len(span.AccessTables), tc.want)
			}
		})
	}
}

// Finding #4: CREATE TABLE source-table references (LIKE / CLONE / COPY /
// INTERLEAVE parent / FOREIGN KEY references) must appear in AccessTables.
func TestRegression_CreateTableSourceRefs(t *testing.T) {
	tests := []struct {
		name       string
		sql        string
		wantTables []string
	}{
		{
			name:       "like",
			sql:        "CREATE TABLE dst LIKE src",
			wantTables: []string{"dst", "src"},
		},
		{
			name:       "clone",
			sql:        "CREATE TABLE dst CLONE src",
			wantTables: []string{"dst", "src"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			span, err := syntacticQuerySpan(tc.sql)
			if err != nil {
				t.Fatalf("syntacticQuerySpan(%q) error: %v", tc.sql, err)
			}
			got := tableNames(span)
			if !eqStrings(got, tc.wantTables) {
				t.Errorf("tables = %v, want %v", got, tc.wantTables)
			}
		})
	}
}

// Finding #5: TRUNCATE TABLE ... WHERE must walk the WHERE clause (predicate
// columns + any subquery source tables).
func TestRegression_TruncateWhere(t *testing.T) {
	span, err := syntacticQuerySpan("TRUNCATE TABLE t WHERE id IN (SELECT id FROM s)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if got := tableNames(span); !eqStrings(got, []string{"s", "t"}) {
		t.Errorf("tables = %v, want [s t]", got)
	}
	// Only the outer `id` is a predicate column; the subquery's SELECT-list `id`
	// is a result item of the subquery, not a predicate.
	if got := predicateColumnNames(span); !eqStrings(got, []string{"id"}) {
		t.Errorf("predicate columns = %v, want [id]", got)
	}
}

// Finding #6: TVF arguments contribute predicate columns (the doc-promised
// behavior), not just subquery discovery.
func TestRegression_TVFArgsPredicateColumns(t *testing.T) {
	span, err := syntacticQuerySpan("SELECT x.a FROM my_tvf(t.id) AS x")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	got := predicateColumnNames(span)
	if !eqStrings(got, []string{"id"}) {
		t.Errorf("predicate columns = %v, want [id] (TVF arg t.id)", got)
	}
}

// Finding #7: WITH-expression local variables are excluded from the body's
// column refs, like lambda parameters.
func TestRegression_WithExprVarScoping(t *testing.T) {
	// `x` is a WITH-expr local binding; `y` is a table column. The body `x + y`
	// must contribute only `y`. The binding `x AS y_plus_1`'s value `y + 1` also
	// references `y` (a real column).
	span, err := syntacticQuerySpan("SELECT WITH(x AS y + 1, x + z) AS v FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if len(span.Results) != 1 {
		t.Fatalf("want 1 result, got %d", len(span.Results))
	}
	var cols []string
	for _, sc := range span.Results[0].SourceColumns {
		cols = append(cols, sc.Column)
	}
	sort.Strings(cols)
	// y (from the binding value), z (free in the body) — but NOT x (bound name).
	if !eqStrings(cols, []string{"y", "z"}) {
		t.Errorf("source columns = %v, want [y z] (WITH-expr var x excluded)", cols)
	}
}

// Re-review finding #1: a later WITH-expr binding may reference an earlier
// binding, which must also be treated as a local variable (not a table column).
func TestRegression_WithExprProgressiveScoping(t *testing.T) {
	// a AS c1; b AS a + c2 (a is the earlier local binding, c2 a table column);
	// body b + c3 (b is local, c3 a table column). Source columns: c1, c2, c3.
	span, err := syntacticQuerySpan("SELECT WITH(a AS c1, b AS a + c2, b + c3) AS v FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if len(span.Results) != 1 {
		t.Fatalf("want 1 result, got %d", len(span.Results))
	}
	var cols []string
	for _, sc := range span.Results[0].SourceColumns {
		cols = append(cols, sc.Column)
	}
	sort.Strings(cols)
	if !eqStrings(cols, []string{"c1", "c2", "c3"}) {
		t.Errorf("source columns = %v, want [c1 c2 c3] (locals a, b excluded)", cols)
	}
}

// Round-3 finding #1: non-recursive CTE visibility is sequential — a forward
// reference to a LATER sibling resolves to a base table, not the CTE.
func TestRegression_NonRecursiveCTEForwardRef(t *testing.T) {
	// CTE `a`'s body references `b`, which is a LATER sibling CTE. In
	// non-recursive GoogleSQL `b` is not yet visible inside `a`, so it is the base
	// table `b`. Tables: b (the real base table referenced from a) + src (from b's
	// body). Neither `a` nor the CTE-`b` reference is a base table.
	sql := "WITH a AS (SELECT * FROM b), b AS (SELECT * FROM src) SELECT * FROM a"
	span, err := syntacticQuerySpan(sql)
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if got := tableNames(span); !eqStrings(got, []string{"b", "src"}) {
		t.Errorf("tables = %v, want [b src] (forward ref to later sibling b is a base table)", got)
	}
}

// TestRegression_RecursiveCTESelfRef confirms a RECURSIVE CTE's self-reference
// is filtered (the name is visible inside its own body).
func TestRegression_RecursiveCTESelfRef(t *testing.T) {
	sql := "WITH RECURSIVE c AS ((SELECT 1 AS n) UNION ALL (SELECT n + 1 FROM c WHERE n < 3)) SELECT * FROM c"
	span, err := syntacticQuerySpan(sql)
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	// `c` references only itself; no base tables.
	if len(span.AccessTables) != 0 {
		t.Errorf("tables = %v, want [] (recursive self-ref c is not a base table)", tableNames(span))
	}
}

// Round-3 finding #2: a correlated array/field path off an earlier FROM alias
// (`FROM T t, t.arr`) is NOT a base table.
func TestRegression_CorrelatedArrayPath(t *testing.T) {
	span, err := syntacticQuerySpan("SELECT * FROM T1 t1, t1.array_column")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	// Only T1 is a base table; t1.array_column is a correlated unnest of its alias.
	if got := tableNames(span); !eqStrings(got, []string{"T1"}) {
		t.Errorf("tables = %v, want [T1] (t1.array_column is a correlated path, not a table)", got)
	}
	// A genuine 2-part table (dataset.table, root not a FROM alias) is still a
	// base table — the alias check must not over-suppress real qualified tables.
	span2, _ := syntacticQuerySpan("SELECT * FROM ds.users")
	if got := tableNames(span2); !eqStrings(got, []string{"ds.users"}) {
		t.Errorf("tables = %v, want [ds.users] (real qualified table)", got)
	}
}

// Round-4 finding: a correlated array path off a DERIVED (subquery) alias or a
// CHAINED correlated alias is also not a base table.
func TestRegression_CorrelatedPathDerivedAndChained(t *testing.T) {
	// Off a subquery alias: `s.arr` correlates the derived relation `s`.
	span, err := syntacticQuerySpan("SELECT * FROM (SELECT [1, 2] AS arr) s, s.arr")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if len(span.AccessTables) != 0 {
		t.Errorf("derived-alias correlated path: tables = %v, want [] (subquery has no base table; s.arr is correlated)", tableNames(span))
	}

	// Chained: `t.arr a` registers alias `a`, so `a.child` correlates off it.
	span2, err := syntacticQuerySpan("SELECT * FROM T t, t.arr a, a.child")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if got := tableNames(span2); !eqStrings(got, []string{"T"}) {
		t.Errorf("chained correlated path: tables = %v, want [T] (t.arr and a.child are correlated)", got)
	}
}

// Re-review finding #2: a project-qualified BigQuery INFORMATION_SCHEMA path
// keeps the project as Catalog, so two projects' info-schema do not collapse.
func TestRegression_ProjectQualifiedInfoSchema(t *testing.T) {
	span, err := syntacticQuerySpan("SELECT * FROM proj.ds.INFORMATION_SCHEMA.COLUMNS")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if len(span.AccessTables) != 1 {
		t.Fatalf("want 1 table, got %d", len(span.AccessTables))
	}
	ta := span.AccessTables[0]
	if ta.Catalog != "proj" || ta.Database != "ds" || ta.Schema != "INFORMATION_SCHEMA" || ta.Table != "COLUMNS" {
		t.Errorf("buckets = {Catalog:%q Database:%q Schema:%q Table:%q}, want {proj ds INFORMATION_SCHEMA COLUMNS}",
			ta.Catalog, ta.Database, ta.Schema, ta.Table)
	}
	if !ta.IsSystem {
		t.Errorf("IsSystem = false, want true")
	}

	// Two different projects must NOT collapse to one access identity.
	span2, _ := syntacticQuerySpan(
		"SELECT * FROM proj1.ds.INFORMATION_SCHEMA.COLUMNS, proj2.ds.INFORMATION_SCHEMA.COLUMNS")

	if len(span2.AccessTables) != 2 {
		t.Errorf("two projects collapsed: got %d tables (%v), want 2",
			len(span2.AccessTables), tableNames(span2))
	}
}
