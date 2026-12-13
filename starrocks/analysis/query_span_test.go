package analysis

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/cputime"
	"github.com/bytebase/omni/starrocks/ast"
	"github.com/bytebase/omni/starrocks/parser"
)

// tableSig is a compact form of tableAccess used for order-insensitive
// comparison in tests.
type tableSig struct {
	Database string
	Table    string
	Alias    string
}

func toSigs(tables []tableAccess) []tableSig {
	out := make([]tableSig, len(tables))
	for i, t := range tables {
		out[i] = tableSig{Database: t.Database, Table: t.Table, Alias: t.Alias}
	}
	return out
}

func containsSig(haystack []tableSig, needle tableSig) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}

func TestSyntacticQuerySpan_Basics(t *testing.T) {
	tests := []struct {
		name        string
		sql         string
		wantType    analysis.QueryType
		wantTables  []tableSig
		wantResults []string // output column names, in order
		wantCTEs    []string
	}{
		{
			name:        "simple select",
			sql:         "SELECT a FROM t",
			wantType:    analysis.Select,
			wantTables:  []tableSig{{Table: "t"}},
			wantResults: []string{"a"},
		},
		{
			name:        "qualified table",
			sql:         "SELECT * FROM db.t",
			wantType:    analysis.Select,
			wantTables:  []tableSig{{Database: "db", Table: "t"}},
			wantResults: []string{"*"},
		},
		{
			name:        "three-part table name",
			sql:         "SELECT * FROM catalog1.db1.t1",
			wantType:    analysis.Select,
			wantTables:  []tableSig{{Database: "db1", Table: "t1"}},
			wantResults: []string{"*"},
		},
		{
			name:        "alias",
			sql:         "SELECT a FROM t AS x",
			wantType:    analysis.Select,
			wantTables:  []tableSig{{Table: "t", Alias: "x"}},
			wantResults: []string{"a"},
		},
		{
			name:        "select item alias",
			sql:         "SELECT a AS col_a, b FROM t",
			wantType:    analysis.Select,
			wantTables:  []tableSig{{Table: "t"}},
			wantResults: []string{"col_a", "b"},
		},
		{
			name:     "join of two tables",
			sql:      "SELECT a, b FROM t1 JOIN t2 ON t1.id = t2.id",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "t1"},
				{Table: "t2"},
			},
			wantResults: []string{"a", "b"},
		},
		{
			name:     "inner and left join",
			sql:      "SELECT a FROM t1 INNER JOIN t2 ON t1.id = t2.id LEFT JOIN db.t3 ON t1.x = t3.x",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "t1"},
				{Table: "t2"},
				{Database: "db", Table: "t3"},
			},
			wantResults: []string{"a"},
		},
		{
			name:     "cte exclusion",
			sql:      "WITH c AS (SELECT * FROM real_t) SELECT * FROM c",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "real_t"},
			},
			wantResults: []string{"*"},
			wantCTEs:    []string{"c"},
		},
		{
			name: "multiple ctes chained",
			sql: `WITH a AS (SELECT id FROM t1),
			      b AS (SELECT id FROM a JOIN t2 ON a.id = t2.id)
			      SELECT id FROM b`,
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "t1"},
				{Table: "t2"},
			},
			wantResults: []string{"id"},
			wantCTEs:    []string{"a", "b"},
		},
		{
			name:     "subquery in where IN",
			sql:      "SELECT a FROM t WHERE b IN (SELECT b FROM other)",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "t"},
				{Table: "other"},
			},
			wantResults: []string{"a"},
		},
		{
			name:     "scalar subquery in select",
			sql:      "SELECT a, (SELECT MAX(x) FROM agg) FROM t",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "t"},
				{Table: "agg"},
			},
		},
		{
			name:     "exists subquery",
			sql:      "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM other WHERE other.id = t.id)",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "t"},
				{Table: "other"},
			},
			wantResults: []string{"a"},
		},
		{
			name:     "from subquery",
			sql:      "SELECT x.a FROM (SELECT a FROM inner_t) AS x",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "inner_t"},
			},
		},
		{
			name:     "union two tables",
			sql:      "SELECT a FROM t1 UNION SELECT a FROM t2",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "t1"},
				{Table: "t2"},
			},
			wantResults: []string{"a"},
		},
		{
			name:     "union all three tables",
			sql:      "SELECT a FROM t1 UNION ALL SELECT a FROM t2 UNION ALL SELECT a FROM db.t3",
			wantType: analysis.Select,
			wantTables: []tableSig{
				{Table: "t1"},
				{Table: "t2"},
				{Database: "db", Table: "t3"},
			},
			wantResults: []string{"a"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			span, err := syntacticQuerySpan(tt.sql)
			if err != nil {
				t.Fatalf("syntacticQuerySpan returned error: %v", err)
			}
			if span.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", span.Type, tt.wantType)
			}

			gotSigs := toSigs(span.AccessTables)
			if len(gotSigs) != len(tt.wantTables) {
				t.Errorf("AccessTables len = %d (%v), want %d (%v)",
					len(gotSigs), gotSigs, len(tt.wantTables), tt.wantTables)
			}
			for _, want := range tt.wantTables {
				if !containsSig(gotSigs, want) {
					t.Errorf("AccessTables missing %+v (got %+v)", want, gotSigs)
				}
			}

			if tt.wantResults != nil {
				if len(span.Results) != len(tt.wantResults) {
					t.Fatalf("Results len = %d, want %d (got %+v)",
						len(span.Results), len(tt.wantResults), span.Results)
				}
				for i, want := range tt.wantResults {
					if span.Results[i].Name != want {
						t.Errorf("Results[%d].Name = %q, want %q", i, span.Results[i].Name, want)
					}
				}
			}

			if tt.wantCTEs != nil {
				if len(span.CTEs) != len(tt.wantCTEs) {
					t.Fatalf("CTEs = %v, want %v", span.CTEs, tt.wantCTEs)
				}
				for i, want := range tt.wantCTEs {
					if span.CTEs[i] != want {
						t.Errorf("CTEs[%d] = %q, want %q", i, span.CTEs[i], want)
					}
				}
			}
		})
	}
}

func TestSyntacticQuerySpan_NonSelect(t *testing.T) {
	tests := []struct {
		sql      string
		wantType analysis.QueryType
	}{
		{"CREATE TABLE t (id INT)", analysis.DDL},
		{"SHOW TABLES", analysis.SelectInfoSchema},
		{"INSERT INTO t VALUES (1)", analysis.DML},
	}
	for _, tt := range tests {
		t.Run(tt.sql, func(t *testing.T) {
			span, err := syntacticQuerySpan(tt.sql)
			if err != nil {
				t.Fatalf("syntacticQuerySpan returned error: %v", err)
			}
			if span.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", span.Type, tt.wantType)
			}
			// Non-SELECT statements should not populate AccessTables via our
			// SELECT walker. (They may still land here in future when DML
			// parsing is wired through — for now we only assert Type.)
		})
	}
}

func TestSyntacticQuerySpan_Empty(t *testing.T) {
	span, err := syntacticQuerySpan("")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if span.Type != analysis.QueryTypeUnknown {
		t.Errorf("Type = %v, want QueryTypeUnknown", span.Type)
	}
	if len(span.AccessTables) != 0 {
		t.Errorf("AccessTables = %v, want empty", span.AccessTables)
	}
	if len(span.Results) != 0 {
		t.Errorf("Results = %v, want empty", span.Results)
	}
}

func TestSyntacticQuerySpan_DedupTables(t *testing.T) {
	// Same unaliased table referenced twice — should only appear once.
	span, err := syntacticQuerySpan("SELECT a FROM t WHERE b IN (SELECT b FROM t)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.AccessTables) != 1 {
		t.Errorf("AccessTables = %v, want one entry for t", span.AccessTables)
	}
}

func TestSyntacticQuerySpan_SameTableDifferentAliases(t *testing.T) {
	// Self-join — two aliases of the same physical table should each appear.
	span, err := syntacticQuerySpan("SELECT * FROM t AS a JOIN t AS b ON a.id = b.id")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.AccessTables) != 2 {
		t.Errorf("AccessTables = %+v, want two (a, b)", span.AccessTables)
	}
	sigs := toSigs(span.AccessTables)
	if !containsSig(sigs, tableSig{Table: "t", Alias: "a"}) {
		t.Errorf("missing alias a: %+v", sigs)
	}
	if !containsSig(sigs, tableSig{Table: "t", Alias: "b"}) {
		t.Errorf("missing alias b: %+v", sigs)
	}
}

func TestSyntacticQuerySpan_SelectItemSourceColumns(t *testing.T) {
	// Parser quirk: a SELECT item that starts with a qualified identifier
	// (t.a) takes a fast path and only produces a ColumnRef, so we use bare
	// identifiers here to exercise the full expression parser.
	span, err := syntacticQuerySpan("SELECT a + b AS total FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.Results) != 1 {
		t.Fatalf("Results len = %d, want 1 (%+v)", len(span.Results), span.Results)
	}
	r := span.Results[0]
	if r.Name != "total" {
		t.Errorf("Results[0].Name = %q, want total", r.Name)
	}
	if len(r.SourceColumns) != 2 {
		t.Fatalf("SourceColumns len = %d, want 2 (%+v)", len(r.SourceColumns), r.SourceColumns)
	}
	want := []columnRef{
		{Column: "a"},
		{Column: "b"},
	}
	for i, w := range want {
		if r.SourceColumns[i] != w {
			t.Errorf("SourceColumns[%d] = %+v, want %+v", i, r.SourceColumns[i], w)
		}
	}
}

func TestSyntacticQuerySpan_InlineTable(t *testing.T) {
	// A VALUES table constructor is literal-derived: it must parse and must NOT
	// leak a phantom physical table (named "v" or "VALUES") into AccessTables.
	span, err := syntacticQuerySpan("SELECT * FROM (VALUES (1,'a'),(2,'b')) AS v(id,name)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.AccessTables) != 0 {
		t.Errorf("AccessTables = %+v, want empty (inline table is not physical)", span.AccessTables)
	}
	if len(span.Results) != 1 || span.Results[0].Name != "*" {
		t.Errorf("Results = %+v, want [*]", span.Results)
	}
}

func TestSyntacticQuerySpan_InlineTableSubqueryRow(t *testing.T) {
	// A subquery embedded in a VALUES row must still contribute its physical
	// table to AccessTables (this is the discriminating lineage probe: it fails
	// unless visitFromItem walks the inline table's row expressions).
	span, err := syntacticQuerySpan("SELECT * FROM (VALUES ((SELECT a FROM inner_t))) AS v(x)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	if len(sigs) != 1 || sigs[0].Table != "inner_t" {
		t.Errorf("AccessTables = %+v, want [inner_t]", sigs)
	}
}

func TestSyntacticQuerySpan_TableFunction(t *testing.T) {
	// A table function (unnest) is not a physical table: only the left table t
	// must appear in AccessTables — never a phantom table named "unnest"/"u".
	span, err := syntacticQuerySpan("SELECT * FROM t, unnest(t.arr) AS u")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	if len(sigs) != 1 || sigs[0].Table != "t" {
		t.Errorf("AccessTables = %+v, want [t] (no phantom unnest)", sigs)
	}
}

func TestSyntacticQuerySpan_LateralUnnest(t *testing.T) {
	// LATERAL unnest correlated against t: t is the only physical table.
	span, err := syntacticQuerySpan("SELECT t.id, u.unnest FROM t, LATERAL unnest(t.arr) AS u")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	if len(sigs) != 1 || sigs[0].Table != "t" {
		t.Errorf("AccessTables = %+v, want [t] (no phantom unnest)", sigs)
	}
}

func TestSyntacticQuerySpan_LateralInParenList(t *testing.T) {
	// LATERAL after a comma inside a parenthesized relation list must parse so
	// lineage is not silently dropped: t and the unnest-arg subquery table both
	// surface.
	span, err := syntacticQuerySpan("SELECT * FROM (t, LATERAL unnest((SELECT arr FROM latn)) AS u)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	if !containsSig(sigs, tableSig{Table: "t"}) || !containsSig(sigs, tableSig{Table: "latn"}) {
		t.Errorf("AccessTables = %+v, want both t and latn", sigs)
	}
}

func TestSyntacticQuerySpan_BinaryOperator(t *testing.T) {
	// BINARY is a unary cast operator: the inner column must flow to lineage, a
	// hex/bit literal contributes no source column.
	span, err := syntacticQuerySpan("SELECT BINARY col1 AS c, X'4142' AS h FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if !containsSig(toSigs(span.AccessTables), tableSig{Table: "t"}) {
		t.Errorf("AccessTables = %+v, want t", span.AccessTables)
	}
	if len(span.Results) != 2 {
		t.Fatalf("Results len = %d, want 2 (%+v)", len(span.Results), span.Results)
	}
	if got := span.Results[0].SourceColumns; len(got) != 1 || got[0].Column != "col1" {
		t.Errorf("Results[0].SourceColumns = %+v, want [col1]", got)
	}
	if got := span.Results[1].SourceColumns; len(got) != 0 {
		t.Errorf("Results[1].SourceColumns = %+v, want empty (hex literal)", got)
	}
}

func TestSyntacticQuerySpan_CollectionLiteral(t *testing.T) {
	// Column refs inside a map/array literal's value expressions must flow to the
	// output column's SourceColumns (a literal key contributes nothing).
	span, err := syntacticQuerySpan("SELECT map<varchar,int>{'x':a_col} AS m, array<int>[b_col, c_col] AS arr FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if !containsSig(toSigs(span.AccessTables), tableSig{Table: "t"}) {
		t.Errorf("AccessTables = %+v, want t", span.AccessTables)
	}
	if len(span.Results) != 2 {
		t.Fatalf("Results len = %d, want 2 (%+v)", len(span.Results), span.Results)
	}
	if got := span.Results[0].SourceColumns; len(got) != 1 || got[0].Column != "a_col" {
		t.Errorf("map literal SourceColumns = %+v, want [a_col]", got)
	}
	gotArr := span.Results[1].SourceColumns
	if len(gotArr) != 2 || gotArr[0].Column != "b_col" || gotArr[1].Column != "c_col" {
		t.Errorf("array literal SourceColumns = %+v, want [b_col c_col]", gotArr)
	}
}

func TestSyntacticQuerySpan_CTEShadowsTable(t *testing.T) {
	// Even if a physical table exists elsewhere named "real_t", a CTE with
	// the same name inside the WITH clause means the outer reference resolves
	// to the CTE — AccessTables should only contain the CTE's body tables.
	span, err := syntacticQuerySpan(`
		WITH real_t AS (SELECT id FROM underlying)
		SELECT id FROM real_t
	`)
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	if len(sigs) != 1 || sigs[0].Table != "underlying" {
		t.Errorf("AccessTables = %+v, want [underlying]", sigs)
	}
}

func TestSyntacticQuerySpan_SetOpOuterOrderBySubquery(t *testing.T) {
	// After hoisting, ORDER BY with a subquery lives on SetOpStmt.OrderBy.
	// visitSetOp must walk it so t3 appears in AccessTables.
	span, err := syntacticQuerySpan("SELECT a FROM t1 UNION SELECT b FROM t2 ORDER BY (SELECT max(c) FROM t3)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	for _, want := range []string{"t1", "t2", "t3"} {
		if !containsSig(sigs, tableSig{Table: want}) {
			t.Errorf("AccessTables missing %s (got %+v)", want, sigs)
		}
	}
}

func TestSyntacticQuerySpan_SetOpOuterLimitInteger(t *testing.T) {
	// limitElement (StarRocks.g4:2135) takes INTEGER_VALUE, so a set-op's
	// outer limit holds no subquery to walk; the subquery cases above cover
	// the outer clauses that do.
	span, err := syntacticQuerySpan("SELECT a FROM t1 UNION SELECT b FROM t2 LIMIT 10")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	for _, want := range []string{"t1", "t2"} {
		if !containsSig(sigs, tableSig{Table: want}) {
			t.Errorf("AccessTables missing %s (got %+v)", want, sigs)
		}
	}
	if _, err := syntacticQuerySpan("SELECT a FROM t1 UNION SELECT b FROM t2 LIMIT (SELECT max(c) FROM t3)"); err == nil {
		t.Error("a subquery LIMIT parsed, want a syntax error")
	}
}

func TestSyntacticQuerySpan_IntersectOuterOrderBySubquery(t *testing.T) {
	// Same regression test but for INTERSECT (previously never hoisted).
	span, err := syntacticQuerySpan("SELECT a FROM t1 INTERSECT SELECT b FROM t2 ORDER BY (SELECT max(c) FROM t3)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	for _, want := range []string{"t1", "t2", "t3"} {
		if !containsSig(sigs, tableSig{Table: want}) {
			t.Errorf("AccessTables missing %s (got %+v)", want, sigs)
		}
	}
}

func TestSyntacticQuerySpan_ExtractSourceColumns(t *testing.T) {
	// EXTRACT(unit FROM col) must expose col as a source column so masking and
	// lineage see through the expression.
	span, err := syntacticQuerySpan("SELECT EXTRACT(YEAR FROM created_at) AS y FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.Results) != 1 {
		t.Fatalf("Results len = %d, want 1 (%+v)", len(span.Results), span.Results)
	}
	r := span.Results[0]
	if r.Name != "y" {
		t.Errorf("Results[0].Name = %q, want y", r.Name)
	}
	want := []columnRef{{Column: "created_at"}}
	if len(r.SourceColumns) != len(want) {
		t.Fatalf("SourceColumns = %+v, want %+v", r.SourceColumns, want)
	}
	for i, w := range want {
		if r.SourceColumns[i] != w {
			t.Errorf("SourceColumns[%d] = %+v, want %+v", i, r.SourceColumns[i], w)
		}
	}
}

func TestSyntacticQuerySpan_LambdaSourceColumns(t *testing.T) {
	// Columns referenced inside a lambda body must reach lineage, but the
	// lambda's own parameters must not: they are local bindings, not columns,
	// and reporting one would feed a nonexistent column to masking.
	tests := []struct {
		name    string
		sql     string
		want    []string
		notWant []string
	}{
		{
			name:    "single parameter",
			sql:     "SELECT array_map(x -> x + bonus, scores) AS adj FROM t",
			want:    []string{"bonus", "scores"},
			notWant: []string{"x"},
		},
		{
			name:    "multiple parameters",
			sql:     "SELECT array_map((x, y) -> x + y + bonus, a, b) AS adj FROM t",
			want:    []string{"bonus", "a", "b"},
			notWant: []string{"x", "y"},
		},
		{
			name: "qualified name is a column even when it shadows a parameter",
			sql:  "SELECT array_map(x -> t.x + bonus, scores) AS adj FROM t",
			want: []string{"x", "bonus", "scores"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			span, err := syntacticQuerySpan(tt.sql)
			if err != nil {
				t.Fatalf("syntacticQuerySpan returned error: %v", err)
			}
			if len(span.Results) != 1 {
				t.Fatalf("Results len = %d, want 1 (%+v)", len(span.Results), span.Results)
			}
			got := map[string]bool{}
			for _, sc := range span.Results[0].SourceColumns {
				got[sc.Column] = true
			}
			for _, want := range tt.want {
				if !got[want] {
					t.Errorf("SourceColumns %+v missing %q", span.Results[0].SourceColumns, want)
				}
			}
			for _, notWant := range tt.notWant {
				if got[notWant] {
					t.Errorf("SourceColumns %+v contains lambda parameter %q", span.Results[0].SourceColumns, notWant)
				}
			}
		})
	}
}

func TestSyntacticQuerySpan_JSONArrowSourceColumns(t *testing.T) {
	// The reason the JSON path operator is a BinaryExpr and not a lambda
	// (BYT-10088). Both readings parse `secret_col->'$.a'`, but a LambdaExpr
	// would bind secret_col as a parameter, and columnRefCollector drops bound
	// names — the column masking keys on would vanish from SourceColumns while
	// the query still returned its value. So assert the column is there, in
	// every position the operator can appear.
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{
			name: "select item",
			sql:  "SELECT secret_col->'$.a' FROM sensitive_table",
			want: []string{"secret_col"},
		},
		{
			name: "qualified left operand",
			sql:  "SELECT t.secret_col->'$.a' FROM sensitive_table t",
			want: []string{"secret_col"},
		},
		{
			name: "inside a function call",
			sql:  "SELECT length(secret_col->'$.a') FROM sensitive_table",
			want: []string{"secret_col"},
		},
		{
			name: "chained paths",
			sql:  "SELECT secret_col->'$.a'->'$.b' FROM sensitive_table",
			want: []string{"secret_col"},
		},
		{
			name: "interleaved with a subscript",
			sql:  "SELECT secret_col['a']->'$.b' FROM sensitive_table",
			want: []string{"secret_col"},
		},
		{
			name: "compared in the select list",
			sql:  "SELECT secret_col->'$.a' = other_col FROM sensitive_table",
			want: []string{"secret_col", "other_col"},
		},
		{
			name: "in higher-order argument position, where a lambda also lives",
			sql:  "SELECT array_map(secret_col -> '$.a', scores) FROM sensitive_table",
			want: []string{"secret_col", "scores"},
		},
		{
			name: "arrow inside a lambda body keeps the body's column",
			sql:  "SELECT array_map(x -> secret_col->'$.a', scores) FROM sensitive_table",
			want: []string{"secret_col", "scores"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			span, err := syntacticQuerySpan(tt.sql)
			if err != nil {
				t.Fatalf("syntacticQuerySpan(%q) error: %v", tt.sql, err)
			}
			if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "sensitive_table" {
				t.Fatalf("AccessTables = %+v, want [sensitive_table]", span.AccessTables)
			}
			if len(span.Results) != 1 {
				t.Fatalf("Results len = %d, want 1 (%+v)", len(span.Results), span.Results)
			}
			got := map[string]bool{}
			for _, sc := range span.Results[0].SourceColumns {
				got[sc.Column] = true
			}
			for _, want := range tt.want {
				if !got[want] {
					t.Errorf("SourceColumns %+v missing %q", span.Results[0].SourceColumns, want)
				}
			}
		})
	}
}

func TestSyntacticQuerySpan_SubscriptKeepsTableAccess(t *testing.T) {
	// Before BYT-10084 the parser silently dropped everything after `[`, so
	// this query lost its FROM clause and the span reported no table access —
	// a fail-open blind spot for masking.
	span, err := syntacticQuerySpan("SELECT secret_col[1] FROM sensitive_table")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "sensitive_table" {
		t.Fatalf("AccessTables = %+v, want [sensitive_table]", span.AccessTables)
	}
	if len(span.Results) != 1 {
		t.Fatalf("Results = %+v, want one column", span.Results)
	}
	got := map[string]bool{}
	for _, sc := range span.Results[0].SourceColumns {
		got[sc.Column] = true
	}
	if !got["secret_col"] {
		t.Errorf("SourceColumns %+v missing secret_col", span.Results[0].SourceColumns)
	}
}

func TestSyntacticQuerySpan_EmptyStringAlias(t *testing.T) {
	// SELECT c AS '' names the result column with the explicit empty alias;
	// it must not fall back to the expression name.
	span, err := syntacticQuerySpan("SELECT c AS '' FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.Results) != 1 || span.Results[0].Name != "" {
		t.Fatalf("Results = %+v, want one column named \"\"", span.Results)
	}
}

func TestSyntacticQuerySpan_QualifiedSubscriptKeepsTableAccess(t *testing.T) {
	// The qualified twin of the subscript fail-open: the select-item fast
	// path used to bypass the expression parser for t.col and drop the rest.
	span, err := syntacticQuerySpan("SELECT t.secret_col[1] FROM sensitive_table t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "sensitive_table" {
		t.Fatalf("AccessTables = %+v, want [sensitive_table]", span.AccessTables)
	}
}

func TestSyntacticQuerySpan_FailsClosedOnParseError(t *testing.T) {
	// Engine-invalid SQL the parser used to swallow must now yield an error,
	// never a silently smaller span (BYT-10085).
	// `->` is the JSON path operator as of BYT-10088; `->>` is the shape this
	// engine still has no form of.
	if _, err := syntacticQuerySpan("SELECT j->>'$.a' FROM t"); err == nil {
		t.Fatal("syntacticQuerySpan accepted a statement with trailing junk")
	}

	// A subquery that does not fully parse fails the whole span: its table
	// reads would otherwise vanish from AccessTables.
	if _, err := syntacticQuerySpan("SELECT (SELECT j->>'$.a' FROM t2) x FROM t1"); err == nil {
		t.Fatal("syntacticQuerySpan accepted an unparseable subquery")
	}

	// Empty input keeps the zero-span contract.
	span, err := syntacticQuerySpan("")
	if err != nil || span == nil || span.Type != analysis.QueryTypeUnknown {
		t.Fatalf("empty input: span=%+v err=%v, want zero span and nil error", span, err)
	}
}

func TestSyntacticQuerySpan_TableNamesResemblingKeywords(t *testing.T) {
	// The FROM-subquery detection is an explicit AST discriminator, not a
	// prefix heuristic: tables named selected/within (and a quoted `select`)
	// are ordinary tables, not query text to re-parse.
	for _, tc := range []struct{ sql, table string }{
		{"SELECT * FROM selected", "selected"},
		{"SELECT * FROM within", "within"},
		{"SELECT * FROM `select`", "select"},
	} {
		span, err := syntacticQuerySpan(tc.sql)
		if err != nil {
			t.Fatalf("syntacticQuerySpan(%q) error: %v", tc.sql, err)
		}
		if len(span.AccessTables) != 1 || span.AccessTables[0].Table != tc.table {
			t.Errorf("syntacticQuerySpan(%q) AccessTables = %+v, want [%s]", tc.sql, span.AccessTables, tc.table)
		}
	}
}

func TestSyntacticQuerySpan_DMLSubqueriesFailClosed(t *testing.T) {
	// The fail-closed contract holds for statements that produce no lineage
	// of their own: a malformed subquery inside DML surfaces as an error.
	if _, err := syntacticQuerySpan("DELETE FROM t WHERE id IN (SELECT 1 */ 2 FROM secret)"); err == nil {
		t.Fatal("malformed DML subquery accepted")
	}
	// A well-formed one contributes its table reads.
	span, err := syntacticQuerySpan("DELETE FROM t WHERE id IN (SELECT id FROM other)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	found := false
	for _, a := range span.AccessTables {
		if a.Table == "other" {
			found = true
		}
	}
	if !found {
		t.Errorf("AccessTables = %+v, want to include other", span.AccessTables)
	}
}

func TestSyntacticQuerySpan_SubqueryErrorLocationsAreOuter(t *testing.T) {
	// Errors from re-parsing a subquery's raw text must be shifted into the
	// outer statement's coordinates so diagnostics highlight the right spot.
	sql := "SELECT (SELECT 1 */ 2 FROM t2) x FROM t1"
	_, err := syntacticQuerySpan(sql)
	if err == nil {
		t.Fatal("malformed subquery accepted")
	}
	pe, ok := err.(*parser.ParseError)
	if !ok {
		t.Fatalf("err = %T, want *parser.ParseError", err)
	}
	want := strings.Index(sql, "*/")
	if pe.Position != want {
		t.Errorf("error Loc.Start = %d, want %d (the */ in the outer text)", pe.Position, want)
	}
}

func TestSyntacticQuerySpan_TableFunctionArgSubqueriesFailClosed(t *testing.T) {
	// Subqueries embedded in table-function arguments are validated too: the
	// function call is walked, so a malformed one fails the span.
	if _, err := syntacticQuerySpan("SELECT * FROM numbers(EXISTS (SELECT 1 */ 2 FROM secret)) x"); err == nil {
		t.Fatal("malformed subquery in table-function argument accepted")
	}
}

func TestSyntacticQuerySpan_NestedSubqueryErrorLocationsAccumulate(t *testing.T) {
	// Each nesting level's TextStart is relative to its own extracted text;
	// the walker must accumulate ancestor bases so a deeply nested error
	// still points into the original statement.
	sql := "SELECT (SELECT (SELECT 1 */ 2 FROM t3) FROM t2) FROM t1"
	_, err := syntacticQuerySpan(sql)
	if err == nil {
		t.Fatal("malformed nested subquery accepted")
	}
	pe, ok := err.(*parser.ParseError)
	if !ok {
		t.Fatalf("err = %T, want *parser.ParseError", err)
	}
	if want := strings.Index(sql, "*/"); pe.Position != want {
		t.Errorf("error Loc.Start = %d, want %d", pe.Position, want)
	}
}

func TestSyntacticQuerySpan_NonQuerySubqueryFailsClosed(t *testing.T) {
	// A placeholder body that parses cleanly as a non-query statement is not
	// a valid subquery; accepting it would hide its reads from the span.
	if _, err := syntacticQuerySpan("SELECT EXISTS (DELETE FROM secret) FROM public"); err == nil {
		t.Fatal("EXISTS with a DML body accepted")
	}
}

func TestSyntacticQuerySpan_EmptySubqueryPlaceholdersFailClosed(t *testing.T) {
	// Empty or comment-only placeholder bodies parse to zero statements and
	// used to bypass the query-node validation entirely.
	for _, sql := range []string{
		"SELECT EXISTS () FROM public",
		"SELECT EXISTS (/*comment*/) FROM public",
	} {
		if _, err := syntacticQuerySpan(sql); err == nil {
			t.Errorf("syntacticQuerySpan(%q) accepted an empty subquery body", sql)
		}
	}
}

func TestSyntacticQuerySpan_InsertSelectRecordsReads(t *testing.T) {
	// A parsed query child inside DML carries real table reads: the SELECT
	// side of INSERT ... SELECT must land in AccessTables.
	span, err := syntacticQuerySpan("INSERT INTO dest SELECT * FROM secret")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	found := false
	for _, a := range span.AccessTables {
		if a.Table == "secret" {
			found = true
		}
	}
	if !found {
		t.Errorf("AccessTables = %+v, want to include secret", span.AccessTables)
	}
}

func TestSyntacticQuerySpan_TopLevelParenSelect(t *testing.T) {
	// (SELECT * FROM secret) parses as ParenSelect; it is the outermost query,
	// so both its table reads and its Results must populate.
	span, err := syntacticQuerySpan("(SELECT * FROM secret)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "secret" {
		t.Fatalf("AccessTables = %+v, want [secret]", span.AccessTables)
	}
	if len(span.Results) != 1 {
		t.Errorf("Results = %+v, want the wrapped SELECT's output", span.Results)
	}
}

func TestSyntacticQuerySpan_DMLSourceTablesRecorded(t *testing.T) {
	// Physical tables read by DML — UPDATE ... FROM, DELETE ... USING — must
	// reach AccessTables for access checks. MERGE is not one of them: StarRocks
	// has no MERGE statement.
	for _, sql := range []string{
		"UPDATE target SET x = secret.x FROM secret",
		"DELETE FROM target USING secret",
	} {
		span, err := syntacticQuerySpan(sql)
		if err != nil {
			t.Fatalf("syntacticQuerySpan(%q) error: %v", sql, err)
		}
		found := false
		for _, a := range span.AccessTables {
			if a.Table == "secret" {
				found = true
			}
		}
		if !found {
			t.Errorf("syntacticQuerySpan(%q) AccessTables = %+v, want to include secret", sql, span.AccessTables)
		}
	}
}

func TestSyntacticQuerySpan_ReparsedTableAccessLocationsAreOuter(t *testing.T) {
	// tableAccess locations from a reparsed subquery must be rebased into
	// outer-statement coordinates, like the parse errors already are.
	sql := "UPDATE dest SET x=(SELECT x FROM secret)"
	span, err := syntacticQuerySpan(sql)
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if len(span.AccessTables) != 1 {
		t.Fatalf("AccessTables = %+v, want [secret]", span.AccessTables)
	}
	if want := strings.Index(sql, "secret"); span.AccessTables[0].Loc.Start != want {
		t.Errorf("Loc.Start = %d, want %d", span.AccessTables[0].Loc.Start, want)
	}
}

func TestSyntacticQuerySpan_DMLWithClauseScopesCTEs(t *testing.T) {
	// WITH-prefixed DML: the CTE name must not surface as a physical table —
	// an access check against nonexistent `c` could falsely deny the query —
	// and the CTE body's real read must.
	span, err := syntacticQuerySpan("WITH c AS (SELECT id FROM secret) DELETE FROM dest WHERE id IN (SELECT id FROM c)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	for _, a := range span.AccessTables {
		if a.Table == "c" {
			t.Errorf("CTE c reported as physical table: %+v", span.AccessTables)
		}
	}
	foundSecret := false
	for _, a := range span.AccessTables {
		if a.Table == "secret" {
			foundSecret = true
		}
	}
	if !foundSecret {
		t.Errorf("AccessTables = %+v, want secret from the CTE body", span.AccessTables)
	}
	if len(span.CTEs) != 1 || span.CTEs[0] != "c" {
		t.Errorf("CTEs = %v, want [c]", span.CTEs)
	}
}

func TestSyntacticQuerySpan_CTASReadsRecordedAndValidated(t *testing.T) {
	// CTAS keeps its query as raw text; the read it performs must reach
	// AccessTables, and a malformed body must fail the span.
	span, err := syntacticQuerySpan("CREATE TABLE dest AS SELECT * FROM secret")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	found := false
	for _, a := range span.AccessTables {
		if a.Table == "secret" {
			found = true
		}
	}
	if !found {
		t.Errorf("AccessTables = %+v, want to include secret", span.AccessTables)
	}
	if _, err := syntacticQuerySpan("CREATE TABLE dest AS SELECT 1 */ 2 FROM secret"); err == nil {
		t.Error("malformed CTAS body accepted")
	}
}

func TestSyntacticQuerySpan_MultiStatementPlaceholderFailsClosed(t *testing.T) {
	// A subquery placeholder must hold exactly one query; embedded delimiters
	// smuggle in extra statements the engine would reject.
	if _, err := syntacticQuerySpan("SELECT EXISTS (SELECT * FROM secret; SELECT * FROM other)"); err == nil {
		t.Fatal("multi-statement placeholder accepted")
	}
}

func TestSyntacticQuerySpan_NestedParenSelect(t *testing.T) {
	span, err := syntacticQuerySpan("((SELECT * FROM secret))")
	if err != nil {
		t.Fatalf("syntacticQuerySpan error: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "secret" {
		t.Fatalf("AccessTables = %+v, want [secret]", span.AccessTables)
	}
}

func TestSyntacticQuerySpan_ParenOuterOrderBySubquery(t *testing.T) {
	// Clauses outside the parens live on the ParenSelect wrapper;
	// visitSetOpArm must walk them so t3 appears in AccessTables.
	span, err := syntacticQuerySpan("(SELECT a FROM t1) ORDER BY (SELECT max(c) FROM t3)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	for _, want := range []string{"t1", "t3"} {
		if !containsSig(sigs, tableSig{Table: want}) {
			t.Errorf("AccessTables missing %s (got %+v)", want, sigs)
		}
	}
}

func TestSyntacticQuerySpan_ParenInnerClausesPreserved(t *testing.T) {
	// An outer clause must not erase an inner one: the subquery inside the
	// inner ORDER BY keeps contributing its table read.
	span, err := syntacticQuerySpan("((SELECT a FROM t1 ORDER BY (SELECT max(c) FROM t3))) ORDER BY 1")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	for _, want := range []string{"t1", "t3"} {
		if !containsSig(sigs, tableSig{Table: want}) {
			t.Errorf("AccessTables missing %s (got %+v)", want, sigs)
		}
	}
}

func TestSyntacticQuerySpan_CTEScopeCoversSetOp(t *testing.T) {
	// The WITH clause on the leftmost SELECT scopes over the whole set
	// operation (engine-verified): the right arm's c is a CTE reference,
	// not a physical table.
	span, err := syntacticQuerySpan("WITH c AS (SELECT * FROM secret) SELECT 1 UNION SELECT * FROM c")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	sigs := toSigs(span.AccessTables)
	if !containsSig(sigs, tableSig{Table: "secret"}) {
		t.Errorf("AccessTables missing secret (got %+v)", sigs)
	}
	if containsSig(sigs, tableSig{Table: "c"}) {
		t.Errorf("CTE c misreported as a physical table (got %+v)", sigs)
	}
}

// TestSyntacticQuerySpanNestedSubqueriesStayLinear: the strict parse already parses
// every subquery body in place, and the span walks that tree. Parsing each
// body again from its raw text did it once per level, so 2,000 nested
// subqueries took 4s; these take milliseconds.
func TestSyntacticQuerySpanNestedSubqueriesStayLinear(t *testing.T) {
	const depth = 2000
	nest := func(innermost, wrap string) string {
		open, closing, _ := strings.Cut(wrap, "?")
		return strings.Repeat(open, depth) + innermost + strings.Repeat(closing, depth)
	}
	for _, tc := range []struct{ name, sql string }{
		{"scalar", nest("SELECT 1", "SELECT (?)")},
		{"derived table", nest("SELECT * FROM t", "SELECT * FROM (?) x")},
		{"EXISTS", nest("SELECT 1 FROM t", "SELECT 1 FROM t WHERE EXISTS (?)")},
		{"IN", nest("SELECT a FROM t", "SELECT a FROM t WHERE a IN (?)")},
		{"WITH", "SELECT * FROM (" + nest("SELECT * FROM t", "WITH c AS (?) SELECT * FROM c, t") + ") x"},
	} {
		var err error
		cputime.Within(t, 2*time.Second, fmt.Sprintf("%s: syntacticQuerySpan through %d nested subqueries", tc.name, depth), func() {
			_, err = syntacticQuerySpan(tc.sql)
		})
		if err != nil {
			t.Fatalf("%s: syntacticQuerySpan error = %v", tc.name, err)
		}
	}
}

// spanWithin runs syntacticQuerySpan against a deadline, so a walk gone quadratic
// fails the test instead of hanging it.
func spanWithin(t *testing.T, name, sql string) *querySpan {
	t.Helper()
	var span *querySpan
	var err error
	cputime.Within(t, 5*time.Second, fmt.Sprintf("%s: syntacticQuerySpan", name), func() {
		span, err = syntacticQuerySpan(sql)
	})
	if err != nil {
		t.Fatalf("%s: syntacticQuerySpan error = %v", name, err)
	}
	return span
}

// TestSyntacticQuerySpanSetOpChainsStayLinear: a set operation installs the WITH
// of its leftmost SELECT, which scopes over every arm. Each level of a
// left-deep chain searched the left spine for it again, so 99,990 arms took
// two minutes; the chain now searches once.
func TestSyntacticQuerySpanSetOpChainsStayLinear(t *testing.T) {
	const arms = 50000
	chain := func(first, op, arm string) string {
		return first + strings.Repeat(" "+op+" "+arm, arms-1)
	}
	for _, tc := range []struct{ name, sql string }{
		{"UNION ALL", chain("SELECT 1", "UNION ALL", "SELECT 1")},
		{"UNION", chain("SELECT 1", "UNION", "SELECT 1")},
		{"INTERSECT", chain("SELECT 1", "INTERSECT", "SELECT 1")},
		{"EXCEPT", chain("SELECT 1", "EXCEPT", "SELECT 1")},
		{"WITH", chain("WITH c AS (SELECT a FROM t) SELECT a FROM c", "UNION ALL", "SELECT a FROM c")},
	} {
		span := spanWithin(t, tc.name, tc.sql)
		if len(span.Results) != 1 {
			t.Errorf("%s: Results = %+v, want one column", tc.name, span.Results)
		}
		want := []tableSig(nil)
		if tc.name == "WITH" {
			// Every arm's c is the CTE; only its body reads a table.
			want = []tableSig{{Table: "t"}}
		}
		if got := toSigs(span.AccessTables); len(got) != len(want) || (len(want) > 0 && got[0] != want[0]) {
			t.Errorf("%s: AccessTables = %+v, want %+v", tc.name, got, want)
		}
	}
}

// TestSyntacticQuerySpanNestedLambdasStayLinear: an output column's source columns
// skip the names its enclosing lambdas bind. Copying the bound names into
// each nested lambda, and its columns back out, made 4,000 nested lambdas
// take 4s.
func TestSyntacticQuerySpanNestedLambdasStayLinear(t *testing.T) {
	const depth = 8000
	var b strings.Builder
	b.WriteString("SELECT ")
	for i := range depth {
		b.WriteString("array_map(x" + strconv.Itoa(i) + " -> ")
	}
	b.WriteString("x0 + y" + strings.Repeat(", arr)", depth) + " FROM t")
	span := spanWithin(t, "nested lambdas", b.String())
	if len(span.Results) != 1 {
		t.Fatalf("Results = %+v, want one column", span.Results)
	}
	// y and every level's arr, but not the lambda parameter x0.
	cols := span.Results[0].SourceColumns
	if len(cols) != depth+1 || cols[0] != (columnRef{Column: "y"}) {
		t.Fatalf("SourceColumns: %d columns starting %+v, want y then %d of arr", len(cols), cols[:min(len(cols), 2)], depth)
	}
	for _, c := range cols[1:] {
		if c != (columnRef{Column: "arr"}) {
			t.Fatalf("SourceColumns holds %+v, want only y and arr", c)
		}
	}
}

// The new statement nodes classify from the tree, and CACHE SELECT's source is
// an access table even though its FROM is a bare name rather than a TableRef.
func TestSyntacticQuerySpanNewStatements(t *testing.T) {
	for _, tc := range []struct {
		sql      string
		wantType analysis.QueryType
	}{
		{"TRACE ALL SELECT a FROM t", analysis.Explain},
		{"CACHE SELECT a FROM t", analysis.DDL},
		{"SUBMIT TASK AS INSERT INTO t SELECT 1", analysis.DDL},
		{"DROP TASK t", analysis.DDL},
		{"ALTER LOAD FOR t", analysis.DDL},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			span, err := syntacticQuerySpan(tc.sql)
			if err != nil {
				t.Fatalf("syntacticQuerySpan returned error: %v", err)
			}
			if span.Type != tc.wantType {
				t.Errorf("Type = %v, want %v", span.Type, tc.wantType)
			}
		})
	}

	span, err := syntacticQuerySpan("CACHE SELECT a FROM db.secret")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Database != "db" || span.AccessTables[0].Table != "secret" {
		t.Errorf("AccessTables = %+v, want db.secret", span.AccessTables)
	}

	span, err = syntacticQuerySpan("TRACE ALL SELECT secret AS exposed FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.Results) != 0 {
		t.Errorf("Results = %+v, want none: TRACE answers with trace rows, not the query's columns", span.Results)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "t" {
		t.Errorf("AccessTables = %+v, want t", span.AccessTables)
	}

	span, err = syntacticQuerySpan("CACHE SELECT secret AS exposed FROM t")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.Results) != 0 {
		t.Errorf("Results = %+v, want none: CACHE SELECT prints no data", span.Results)
	}

	span, err = syntacticQuerySpan("CREATE TABLE dst AS TRACE ALL SELECT * FROM src")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "src" {
		t.Errorf("AccessTables = %+v, want src", span.AccessTables)
	}
}

// An outer WITH on a parenthesized group and the inner query's own WITH are
// separate lexical scopes: the inner name must not shadow the outer CTE body.
func TestSyntacticQuerySpanNestedWithScopes(t *testing.T) {
	span, err := syntacticQuerySpan("WITH o AS (SELECT * FROM denied) (WITH denied AS (SELECT * FROM allowed) SELECT * FROM o)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan returned error: %v", err)
	}
	got := map[string]bool{}
	for _, table := range span.AccessTables {
		got[table.Table] = true
	}
	if !got["denied"] || !got["allowed"] {
		t.Errorf("AccessTables = %+v, want denied and allowed", span.AccessTables)
	}
}

// A wrapped grouped WITH keeps its scope: c is the CTE, not a physical table.
func TestSyntacticQuerySpanWrappedGroupedWith(t *testing.T) {
	for _, sql := range []string{
		"TRACE ALL WITH c AS (SELECT * FROM secret) (SELECT * FROM c)",
		"CREATE TABLE dst AS TRACE ALL WITH c AS (SELECT * FROM secret) (SELECT * FROM c)",
	} {
		span, err := syntacticQuerySpan(sql)
		if err != nil {
			t.Fatalf("syntacticQuerySpan(%q): %v", sql, err)
		}
		if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "secret" {
			t.Errorf("%q: AccessTables = %+v, want secret", sql, span.AccessTables)
		}
	}
}

// An outer WITH scopes over the whole set operation, not just its left arm.
func TestSyntacticQuerySpanWithSetOperation(t *testing.T) {
	for _, sql := range []string{
		"WITH c AS (SELECT * FROM secret) (SELECT 1) UNION SELECT * FROM c",
		"TRACE ALL WITH c AS (SELECT * FROM secret) (SELECT 1) UNION SELECT * FROM c",
	} {
		span, err := syntacticQuerySpan(sql)
		if err != nil {
			t.Fatalf("syntacticQuerySpan(%q): %v", sql, err)
		}
		if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "secret" {
			t.Errorf("%q: AccessTables = %+v, want secret", sql, span.AccessTables)
		}
	}
}

// A nested wrapper in an INSERT source uses the same scoped query visitor.
func TestSyntacticQuerySpanNestedWrappedInsertSource(t *testing.T) {
	span, err := syntacticQuerySpan("INSERT INTO dst TRACE ALL WITH c AS (SELECT * FROM secret) (SELECT * FROM c)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "secret" {
		t.Errorf("AccessTables = %+v, want secret", span.AccessTables)
	}
}

// Each CTE name enters scope only after its body, so a forward reference in
// an earlier body is a physical table.
func TestSyntacticQuerySpanSequentialCTEBodies(t *testing.T) {
	span, err := syntacticQuerySpan("WITH a AS (SELECT * FROM b), b AS (SELECT * FROM allowed) (SELECT * FROM a)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan: %v", err)
	}
	got := map[string]bool{}
	for _, table := range span.AccessTables {
		got[table.Table] = true
	}
	if !got["b"] || !got["allowed"] {
		t.Errorf("AccessTables = %+v, want b and allowed", span.AccessTables)
	}
}

// DML CTE bodies also see only earlier siblings, not every name up front.
func TestSyntacticQuerySpanDMLSequentialCTEBodies(t *testing.T) {
	span, err := syntacticQuerySpan("WITH a AS (SELECT * FROM b), b AS (SELECT * FROM allowed) UPDATE target SET x = 1")
	if err != nil {
		t.Fatalf("syntacticQuerySpan: %v", err)
	}
	got := map[string]bool{}
	for _, table := range span.AccessTables {
		got[table.Table] = true
	}
	if !got["b"] || !got["allowed"] {
		t.Errorf("AccessTables = %+v, want b and allowed", span.AccessTables)
	}
}

// A CTE from one statement must not leak into the next statement's scope.
func TestSyntacticQuerySpanCTEDoesNotLeakAcrossStatements(t *testing.T) {
	span, err := syntacticQuerySpan("CREATE VIEW v AS WITH c AS (SELECT * FROM real) SELECT 1 UNION SELECT 2; SELECT * FROM c")
	if err != nil {
		t.Fatalf("syntacticQuerySpan: %v", err)
	}
	got := map[string]bool{}
	for _, table := range span.AccessTables {
		got[table.Table] = true
	}
	if !got["real"] || !got["c"] {
		t.Errorf("AccessTables = %+v, want real and c", span.AccessTables)
	}
}

// A grouped WITH under a non-query statement keeps its scope.
func TestSyntacticQuerySpanNestedParenSelectScope(t *testing.T) {
	span, err := syntacticQuerySpan("INSERT INTO dst WITH c AS (SELECT * FROM secret) (SELECT * FROM c)")
	if err != nil {
		t.Fatalf("syntacticQuerySpan: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "secret" {
		t.Errorf("AccessTables = %+v, want secret", span.AccessTables)
	}
}

// A view's CTE body may read a physical table with the same name as the CTE.
func TestSyntacticQuerySpanViewCTEBodyBeforeName(t *testing.T) {
	span, err := syntacticQuerySpan("CREATE VIEW v AS WITH c AS (SELECT * FROM c) SELECT 1 UNION SELECT 2")
	if err != nil {
		t.Fatalf("syntacticQuerySpan: %v", err)
	}
	if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "c" {
		t.Errorf("AccessTables = %+v, want c", span.AccessTables)
	}
}

func TestSyntacticQuerySpanPreparedStringLocationsAndScopes(t *testing.T) {
	for _, sql := range []string{
		`PREPARE p FROM 'SELECT ''x'' FROM secret'`,
		`PREPARE p FROM 'SELECT ''x'' FROM (SELECT * FROM secret) sub'`,
		`PREPARE p FROM 'SELECT 1 -- comment\nFROM secret;'`,
		`PREPARE p FROM 'CREATE TABLE dst AS SELECT ''x'' FROM secret'`,
	} {
		span, err := syntacticQuerySpan(sql)
		if err != nil {
			t.Fatalf("syntacticQuerySpan(%q): %v", sql, err)
		}
		if len(span.AccessTables) != 1 || span.AccessTables[0].Table != "secret" {
			t.Fatalf("syntacticQuerySpan(%q) AccessTables = %+v, want [secret]", sql, span.AccessTables)
		}
		loc := span.AccessTables[0].Loc
		if got := sql[loc.Start:loc.End]; got != "secret" {
			t.Errorf("syntacticQuerySpan(%q) Loc %+v slices %q, want \"secret\"", sql, loc, got)
		}
	}

	// A CTE-prefixed DELETE or UPDATE inside PREPARE must walk its CTE body
	// and keep the CTE name out of physical AccessTables.
	const cteDelete = `PREPARE p FROM 'WITH c AS (SELECT * FROM secret) DELETE FROM target USING extra WHERE a IN (SELECT a FROM c)'`
	span, err := syntacticQuerySpan(cteDelete)
	if err != nil {
		t.Fatalf("syntacticQuerySpan(cteDelete): %v", err)
	}
	got := map[string]ast.Loc{}
	for _, tbl := range span.AccessTables {
		got[tbl.Table] = tbl.Loc
	}
	if _, hasC := got["c"]; hasC {
		t.Errorf("AccessTables = %+v, must not include CTE c", span.AccessTables)
	}
	for _, name := range []string{"secret", "extra"} {
		loc, ok := got[name]
		if !ok {
			t.Errorf("AccessTables = %+v, missing %s", span.AccessTables, name)
			continue
		}
		if sliced := cteDelete[loc.Start:loc.End]; sliced != name {
			t.Errorf("%s Loc %+v slices %q, want %q", name, loc, sliced, name)
		}
	}
}

// A PIVOT reads its FROM's tables, and the tables a subquery in one of its
// aggregates or INTERVAL values reads.
func TestSyntacticQuerySpan_Pivot(t *testing.T) {
	span, err := syntacticQuerySpan("SELECT * FROM t PIVOT (SUM((SELECT MAX(x) FROM u)) FOR b IN (INTERVAL (SELECT MAX(y) FROM v) DAY))")
	if err != nil {
		t.Fatal(err)
	}
	sigs := toSigs(span.AccessTables)
	for _, want := range []tableSig{{Table: "t"}, {Table: "u"}, {Table: "v"}} {
		if !containsSig(sigs, want) {
			t.Errorf("AccessTables %v, want %v", sigs, want)
		}
	}
}
