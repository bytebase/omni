package catalog

import (
	"slices"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Lineage types and walker — test-only reference implementation.
// ---------------------------------------------------------------------------

// columnLineage represents one source column contributing to a target column.
type columnLineage struct {
	DB     string
	Table  string
	Column string
}

// resultLineage represents the lineage of one output column.
type resultLineage struct {
	Name       string
	SourceCols []columnLineage
}

// collectColumnLineage walks the analyzed Query and extracts column-level
// lineage for each non-junk target entry.
func collectColumnLineage(_ *Catalog, q *Query) []resultLineage {
	var results []resultLineage
	for _, te := range q.TargetList {
		if te.ResJunk {
			continue
		}
		var sources []columnLineage
		collectVarExprs(q, te.Expr, &sources)
		results = append(results, resultLineage{
			Name:       te.ResName,
			SourceCols: sources,
		})
	}
	return results
}

// collectVarExprs recursively walks an expression tree to find all VarExprQ
// nodes and resolves them to (db, table, column) tuples via the RangeTable.
func collectVarExprs(q *Query, expr AnalyzedExpr, out *[]columnLineage) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *VarExprQ:
		resolveVar(q, e, out)
	case *OpExprQ:
		collectVarExprs(q, e.Left, out)
		collectVarExprs(q, e.Right, out)
	case *BoolExprQ:
		for _, arg := range e.Args {
			collectVarExprs(q, arg, out)
		}
	case *FuncCallExprQ:
		for _, arg := range e.Args {
			collectVarExprs(q, arg, out)
		}
	case *CaseExprQ:
		collectVarExprs(q, e.TestExpr, out)
		for _, w := range e.Args {
			collectVarExprs(q, w.Cond, out)
			collectVarExprs(q, w.Then, out)
		}
		collectVarExprs(q, e.Default, out)
	case *CoalesceExprQ:
		for _, arg := range e.Args {
			collectVarExprs(q, arg, out)
		}
	case *CastExprQ:
		collectVarExprs(q, e.Arg, out)
	case *NullTestExprQ:
		collectVarExprs(q, e.Arg, out)
	case *InListExprQ:
		collectVarExprs(q, e.Arg, out)
		for _, item := range e.List {
			collectVarExprs(q, item, out)
		}
	case *BetweenExprQ:
		collectVarExprs(q, e.Arg, out)
		collectVarExprs(q, e.Lower, out)
		collectVarExprs(q, e.Upper, out)
	case *LikeExprQ:
		collectVarExprs(q, e.Arg, out)
		collectVarExprs(q, e.Pattern, out)
		if e.Escape != nil {
			collectVarExprs(q, e.Escape, out)
		}
	case *SubLinkExprQ:
		if e.Subquery != nil {
			for _, innerTE := range e.Subquery.TargetList {
				if !innerTE.ResJunk {
					collectVarExprs(e.Subquery, innerTE.Expr, out)
				}
			}
		}
	case *ConstExprQ:
		// No column references in constants.
	case *RowExprQ:
		for _, arg := range e.Args {
			collectVarExprs(q, arg, out)
		}
	case *IntervalExprQ:
		collectVarExprs(q, e.Value, out)
	case *QuantifiedExprQ:
		collectVarExprs(q, e.Arg, out)
	case *OdbcEscapeExprQ:
		collectVarExprs(q, e.Arg, out)
	case *LambdaExprQ:
		collectVarExprs(q, e.Body, out)
	case *ResTargetExprQ:
		collectVarExprs(q, e.Val, out)
	case *GroupingSetExprQ:
		for _, arg := range e.Args {
			collectVarExprs(q, arg, out)
		}
	}
}

// resolveVar resolves a VarExprQ to (db, table, column) by walking the RangeTable.
func resolveVar(q *Query, v *VarExprQ, out *[]columnLineage) {
	if v.RangeIdx < 0 || v.RangeIdx >= len(q.RangeTable) {
		return
	}
	rte := q.RangeTable[v.RangeIdx]
	colIdx := v.AttNum - 1 // convert to 0-based
	if colIdx < 0 || colIdx >= len(rte.ColNames) {
		return
	}

	switch rte.Kind {
	case RTERelation:
		if rte.Subquery != nil {
			// MERGE view expanded — recurse into the view's analyzed query.
			if colIdx < len(rte.Subquery.TargetList) {
				collectVarExprs(rte.Subquery, rte.Subquery.TargetList[colIdx].Expr, out)
			}
		} else {
			// Physical table or opaque view — terminal.
			*out = append(*out, columnLineage{
				DB:     rte.DBName,
				Table:  rte.TableName,
				Column: rte.ColNames[colIdx],
			})
		}
	case RTESubquery:
		if rte.Subquery != nil && colIdx < len(rte.Subquery.TargetList) {
			collectVarExprs(rte.Subquery, rte.Subquery.TargetList[colIdx].Expr, out)
		}
	case RTECTE:
		if rte.Subquery != nil && colIdx < len(rte.Subquery.TargetList) {
			collectVarExprs(rte.Subquery, rte.Subquery.TargetList[colIdx].Expr, out)
		}
	case RTEJoin:
		*out = append(*out, columnLineage{
			DB:     rte.DBName,
			Table:  rte.TableName,
			Column: rte.ColNames[colIdx],
		})
	}
}

// ---------------------------------------------------------------------------
// Helpers for lineage assertions.
// ---------------------------------------------------------------------------

// assertLineage checks that the lineage results match the expected values.
func assertLineage(t *testing.T, got []resultLineage, expected []resultLineage) {
	t.Helper()
	if len(got) != len(expected) {
		t.Fatalf("lineage: want %d columns, got %d", len(expected), len(got))
	}
	for i, want := range expected {
		g := got[i]
		if g.Name != want.Name {
			t.Errorf("column[%d].Name: want %q, got %q", i, want.Name, g.Name)
		}
		if len(g.SourceCols) != len(want.SourceCols) {
			t.Errorf("column[%d] %q: want %d sources, got %d: %v",
				i, want.Name, len(want.SourceCols), len(g.SourceCols), g.SourceCols)
			continue
		}
		for j, ws := range want.SourceCols {
			gs := g.SourceCols[j]
			if gs.DB != ws.DB || gs.Table != ws.Table || gs.Column != ws.Column {
				t.Errorf("column[%d] %q source[%d]: want %s.%s.%s, got %s.%s.%s",
					i, want.Name, j,
					ws.DB, ws.Table, ws.Column,
					gs.DB, gs.Table, gs.Column)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Phase 2 lineage tests.
// ---------------------------------------------------------------------------

// TestLineage_14_1_SimpleView tests lineage through a simple view.
func TestLineage_14_1_SimpleView(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), salary DECIMAL(10,2), department_id INT, is_active TINYINT);
		CREATE VIEW emp_names AS SELECT id, name FROM employees;
	`)

	sel := parseSelect(t, "SELECT * FROM emp_names")
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	expanded := q.ExpandMergeViews(c)
	lineage := collectColumnLineage(c, expanded)

	assertLineage(t, lineage, []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "id"}}},
		{Name: "name", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "name"}}},
	})
}

// TestLineage_14_2_ViewWithExpression tests lineage through a view with an expression.
func TestLineage_14_2_ViewWithExpression(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), salary DECIMAL(10,2), department_id INT, is_active TINYINT);
		CREATE VIEW emp_salary AS SELECT name, salary * 12 AS annual FROM employees;
	`)

	sel := parseSelect(t, "SELECT * FROM emp_salary")
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	expanded := q.ExpandMergeViews(c)
	lineage := collectColumnLineage(c, expanded)

	assertLineage(t, lineage, []resultLineage{
		{Name: "name", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "name"}}},
		{Name: "annual", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "salary"}}},
	})
}

// TestLineage_14_3_ViewOfView tests lineage through nested views (view-of-view).
func TestLineage_14_3_ViewOfView(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), salary DECIMAL(10,2), department_id INT, is_active TINYINT);
		CREATE VIEW v1 AS SELECT id, name FROM employees;
		CREATE VIEW v2 AS SELECT name FROM v1;
	`)

	sel := parseSelect(t, "SELECT * FROM v2")
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	expanded := q.ExpandMergeViews(c)
	lineage := collectColumnLineage(c, expanded)

	assertLineage(t, lineage, []resultLineage{
		{Name: "name", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "name"}}},
	})
}

// TestLineage_14_4_ViewWithJoin tests lineage through a view with a JOIN.
func TestLineage_14_4_ViewWithJoin(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), salary DECIMAL(10,2), department_id INT, is_active TINYINT);
		CREATE TABLE departments (id INT, name VARCHAR(100), budget DECIMAL(15,2));
		CREATE VIEW emp_dept AS SELECT e.name, d.name AS dept FROM employees e JOIN departments d ON e.department_id = d.id;
	`)

	sel := parseSelect(t, "SELECT * FROM emp_dept")
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	expanded := q.ExpandMergeViews(c)
	lineage := collectColumnLineage(c, expanded)

	assertLineage(t, lineage, []resultLineage{
		{Name: "name", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "name"}}},
		{Name: "dept", SourceCols: []columnLineage{{DB: "testdb", Table: "departments", Column: "name"}}},
	})
}

func TestLineage_14_4b_ParenthesizedTableReferenceList(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), department_id INT);
		CREATE TABLE departments (id INT, name VARCHAR(100));
	`)

	sel := parseSelect(t, `SELECT e.name AS employee_name, d.name AS department_name FROM (employees e, departments d) WHERE e.department_id = d.id`)
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	lineage := collectColumnLineage(c, q)
	assertLineage(t, lineage, []resultLineage{
		{Name: "employee_name", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "name"}}},
		{Name: "department_name", SourceCols: []columnLineage{{DB: "testdb", Table: "departments", Column: "name"}}},
	})
}

// TestLineage_14_5_TemptableView tests that a view written ALGORITHM=TEMPTABLE is read
// through like any other: OceanBase keeps no algorithm
// (TestOracle_OceanBaseViewAttributes), where MySQL's TEMPTABLE view is opaque.
func TestLineage_14_5_TemptableView(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), salary DECIMAL(10,2), department_id INT, is_active TINYINT);
		CREATE ALGORITHM=TEMPTABLE VIEW temp_v AS SELECT name FROM employees;
	`)

	sel := parseSelect(t, "SELECT * FROM temp_v")
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	expanded := q.ExpandMergeViews(c)
	lineage := collectColumnLineage(c, expanded)

	assertLineage(t, lineage, []resultLineage{
		{Name: "name", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "name"}}},
	})
}

// TestLineage_14_6_CTELineage tests lineage through a CTE.
func TestLineage_14_6_CTELineage(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), salary DECIMAL(10,2), department_id INT, is_active TINYINT);
	`)

	sel := parseSelect(t, `
		WITH active AS (SELECT id, name FROM employees WHERE is_active = 1)
		SELECT * FROM active
	`)
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	expanded := q.ExpandMergeViews(c)
	lineage := collectColumnLineage(c, expanded)

	assertLineage(t, lineage, []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "id"}}},
		{Name: "name", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "name"}}},
	})
}

// TestLineage_14_7_SubqueryLineage tests lineage through a FROM subquery with aggregate.
func TestLineage_14_7_SubqueryLineage(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), salary DECIMAL(10,2), department_id INT, is_active TINYINT);
	`)

	sel := parseSelect(t, "SELECT x.total FROM (SELECT COUNT(*) AS total FROM employees) AS x")
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	expanded := q.ExpandMergeViews(c)
	lineage := collectColumnLineage(c, expanded)

	// COUNT(*) has no physical column source — sources should be empty.
	assertLineage(t, lineage, []resultLineage{
		{Name: "total", SourceCols: []columnLineage{}},
	})
}

// TestLineage_14_8_ViewInJoin tests lineage when a view is used in a JOIN.
func TestLineage_14_8_ViewInJoin(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE employees (id INT, name VARCHAR(100), salary DECIMAL(10,2), department_id INT, is_active TINYINT);
		CREATE TABLE departments (id INT, name VARCHAR(100), budget DECIMAL(15,2));
		CREATE VIEW dept_info AS SELECT id, name, budget FROM departments;
	`)

	sel := parseSelect(t, "SELECT e.name, di.budget FROM employees e JOIN dept_info di ON e.department_id = di.id")
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)

	expanded := q.ExpandMergeViews(c)
	lineage := collectColumnLineage(c, expanded)

	assertLineage(t, lineage, []resultLineage{
		{Name: "name", SourceCols: []columnLineage{{DB: "testdb", Table: "employees", Column: "name"}}},
		{Name: "budget", SourceCols: []columnLineage{{DB: "testdb", Table: "departments", Column: "budget"}}},
	})
}

func TestLineageQuantifiedExprAndRemoteViewIsolation(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE orders (id INT, tags INT, secret INT);
		CREATE VIEW v_quant AS SELECT id = ANY(tags) AS hit_any, id = ALL(tags) AS hit_all FROM orders;
		CREATE VIEW v_remote AS SELECT * FROM orders@remote_link;
		CREATE VIEW v_cat AS SELECT * FROM ext_cat.other_db.orders;
	`)

	db := c.GetDatabase("testdb")
	vq := db.Views["v_quant"]
	if vq == nil || vq.AnalyzedQuery == nil {
		t.Fatal("expected v_quant to have AnalyzedQuery")
	}
	for i, want := range []string{"ANY", "ALL"} {
		op, ok := vq.AnalyzedQuery.TargetList[i].Expr.(*OpExprQ)
		if !ok {
			t.Fatalf("target[%d] = %T, want *OpExprQ", i, vq.AnalyzedQuery.TargetList[i].Expr)
		}
		if quantified, ok := op.Right.(*QuantifiedExprQ); !ok || quantified.Quantifier != want {
			t.Errorf("target[%d] right side = %#v, want %s", i, op.Right, want)
		}
	}

	sel := parseSelect(t, "SELECT hit_any, hit_all FROM v_quant")
	q, err := c.AnalyzeSelectStmt(sel)
	assertNoError(t, err)
	lineage := collectColumnLineage(c, q.ExpandMergeViews(c))
	assertLineage(t, lineage, []resultLineage{
		{Name: "hit_any", SourceCols: []columnLineage{
			{DB: "testdb", Table: "orders", Column: "id"},
			{DB: "testdb", Table: "orders", Column: "tags"},
		}},
		{Name: "hit_all", SourceCols: []columnLineage{
			{DB: "testdb", Table: "orders", Column: "id"},
			{DB: "testdb", Table: "orders", Column: "tags"},
		}},
	})

	// Aggregate inside QuantifiedExpr sets HasAggs.
	aggQ, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT id = ANY(MAX(tags)) FROM orders"))
	assertNoError(t, err)
	if !aggQ.HasAggs {
		t.Error("expected HasAggs=true for aggregate inside QuantifiedExpr")
	}

	// Remote/catalog views must not expand `*` to local `orders` columns (`id`, `tags`, `secret`).
	for _, viewName := range []string{"v_remote", "v_cat"} {
		v := db.Views[viewName]
		if v == nil {
			t.Fatalf("missing view %s", viewName)
		}
		for _, col := range v.Columns {
			if col == "secret" {
				t.Errorf("view %s leaked local table column %q into view columns %v", viewName, col, v.Columns)
			}
		}
	}
}

func TestFullJoinQualifiedStarsKeepSideColumns(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE l (id INT, lx INT);
		CREATE TABLE r (id INT, rx INT);
		CREATE VIEW v_star AS SELECT * FROM l FULL JOIN r USING (id);
		CREATE VIEW v_lstar AS SELECT l.* FROM l FULL JOIN r USING (id);
		CREATE VIEW v_rstar AS SELECT r.* FROM l FULL JOIN r USING (id);
	`)

	db := c.GetDatabase("testdb")
	assertLineage(t, collectColumnLineage(c, db.Views["v_star"].AnalyzedQuery), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "id"}, {DB: "testdb", Table: "r", Column: "id"}}},
		{Name: "lx", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "lx"}}},
		{Name: "rx", SourceCols: []columnLineage{{DB: "testdb", Table: "r", Column: "rx"}}},
	})
	assertLineage(t, collectColumnLineage(c, db.Views["v_lstar"].AnalyzedQuery), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "id"}}},
		{Name: "lx", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "lx"}}},
	})
	assertLineage(t, collectColumnLineage(c, db.Views["v_rstar"].AnalyzedQuery), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "r", Column: "id"}}},
		{Name: "rx", SourceCols: []columnLineage{{DB: "testdb", Table: "r", Column: "rx"}}},
	})

	lQuery, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT id, lx FROM v_lstar"))
	assertNoError(t, err)
	assertLineage(t, collectColumnLineage(c, lQuery.ExpandMergeViews(c)), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "id"}}},
		{Name: "lx", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "lx"}}},
	})
}

func TestRemoteCatalogQualifiedColumnResolution(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE t (a INT);
		CREATE VIEW v_multi_cat AS SELECT c1.d.t.a AS a1, c2.d.t.b AS b2 FROM c1.d.t, c2.d.t;
	`)

	vq := c.GetDatabase("testdb").Views["v_multi_cat"].AnalyzedQuery
	if vq == nil {
		t.Fatal("expected v_multi_cat to have AnalyzedQuery")
	}
	v0, ok0 := vq.TargetList[0].Expr.(*VarExprQ)
	v1, ok1 := vq.TargetList[1].Expr.(*VarExprQ)
	if !ok0 || !ok1 || v0.RangeIdx != 0 || v1.RangeIdx != 1 {
		t.Fatalf("expected c1->RangeIdx 0 and c2->RangeIdx 1, got %+v and %+v", vq.TargetList[0].Expr, vq.TargetList[1].Expr)
	}
	if v0.Name != "a" || v1.Name != "b" {
		t.Errorf("columns = %q and %q, want a and b", v0.Name, v1.Name)
	}

	// Unqualified-catalog `t.a` across two remote `t` relations is ambiguous (1052).
	if _, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT t.a FROM c1.d.t, c2.d.t")); err == nil {
		t.Fatal("expected ambiguity error for SELECT t.a FROM c1.d.t, c2.d.t")
	} else if catErr, ok := err.(*Error); !ok || catErr.Code != 1052 {
		t.Fatalf("expected error 1052, got %v", err)
	}

	// Four-part `c1.d.t.a` alongside local `t` binds to `c1.d.t` (RangeIdx 1), not local `t` (RangeIdx 0).
	mixedQ, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT c1.d.t.a FROM t, c1.d.t"))
	assertNoError(t, err)
	if mv, ok := mixedQ.TargetList[0].Expr.(*VarExprQ); !ok || mv.RangeIdx != 1 {
		t.Fatalf("expected c1.d.t.a to bind to RangeIdx 1, got %+v", mixedQ.TargetList[0].Expr)
	}
}

func TestFullJoinNestedLeftOperandCoalesces(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE l (id INT, lx INT);
		CREATE TABLE m (id INT, mx INT);
		CREATE TABLE r (id INT, rx INT);
		CREATE VIEW v_nested_join AS SELECT * FROM (l JOIN m USING(id)) FULL JOIN r USING(id);
		CREATE VIEW v_nested_full AS SELECT * FROM (l FULL JOIN m USING(id)) FULL JOIN r USING(id);
	`)

	db := c.GetDatabase("testdb")

	// The surviving id under an inner join is l.id; the outer FULL join makes it
	// COALESCE(l.id, r.id) so an r-only row keeps r.id.
	assertLineage(t, collectColumnLineage(c, db.Views["v_nested_join"].AnalyzedQuery), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "id"}, {DB: "testdb", Table: "r", Column: "id"}}},
		{Name: "lx", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "lx"}}},
		{Name: "mx", SourceCols: []columnLineage{{DB: "testdb", Table: "m", Column: "mx"}}},
		{Name: "rx", SourceCols: []columnLineage{{DB: "testdb", Table: "r", Column: "rx"}}},
	})

	// A nested FULL join nests the coalesce, and the lineage reaches every side.
	assertLineage(t, collectColumnLineage(c, db.Views["v_nested_full"].AnalyzedQuery), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "id"}, {DB: "testdb", Table: "m", Column: "id"}, {DB: "testdb", Table: "r", Column: "id"}}},
		{Name: "lx", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "lx"}}},
		{Name: "mx", SourceCols: []columnLineage{{DB: "testdb", Table: "m", Column: "mx"}}},
		{Name: "rx", SourceCols: []columnLineage{{DB: "testdb", Table: "r", Column: "rx"}}},
	})
	q, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT id FROM v_nested_full"))
	assertNoError(t, err)
	assertLineage(t, collectColumnLineage(c, q.ExpandMergeViews(c)), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{
			{DB: "testdb", Table: "l", Column: "id"},
			{DB: "testdb", Table: "m", Column: "id"},
			{DB: "testdb", Table: "r", Column: "id"},
		}},
	})
}

func TestCorrelatedUnqualifiedRemoteColumn(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE VIEW v_correlated AS SELECT (SELECT a) AS a FROM cat.db.t")

	vq := c.GetDatabase("testdb").Views["v_correlated"].AnalyzedQuery
	if vq == nil {
		t.Fatal("expected v_correlated to have AnalyzedQuery")
	}
	sub, ok := vq.TargetList[0].Expr.(*SubLinkExprQ)
	if !ok {
		t.Fatalf("target = %T, want *SubLinkExprQ", vq.TargetList[0].Expr)
	}
	v, ok := sub.Subquery.TargetList[0].Expr.(*VarExprQ)
	if !ok || v.LevelsUp != 1 || v.Name != "a" {
		t.Fatalf("inner target = %+v, want a with LevelsUp 1", sub.Subquery.TargetList[0].Expr)
	}
}

func TestOrderByOrdinalCountsVisibleTargets(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE t (a INT, b INT)")

	// ROLLUP(a) adds a junk target that is no select-list column, so ORDER BY 2
	// is out of range over a one-column select list.
	if _, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT a FROM t GROUP BY ROLLUP(a) ORDER BY 2")); err == nil {
		t.Fatal("expected ORDER BY position error for a one-column select list")
	}
	// ORDER BY 1, the one visible column, still resolves.
	if _, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT a FROM t GROUP BY ROLLUP(a) ORDER BY 1")); err != nil {
		t.Fatalf("ORDER BY 1 over one visible column: %v", err)
	}

	// A RIGHT-nested FULL join keeps the inner merge, so an r-only row still has r.id.
	wtExec(t, c, `CREATE TABLE l (id INT, lx INT);
		CREATE TABLE m (id INT, mx INT);
		CREATE TABLE r (id INT, rx INT);
		CREATE VIEW v_right_nested AS SELECT * FROM l FULL JOIN (m FULL JOIN r USING(id)) USING(id);`)
	assertLineage(t, collectColumnLineage(c, c.GetDatabase("testdb").Views["v_right_nested"].AnalyzedQuery), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "id"}, {DB: "testdb", Table: "m", Column: "id"}, {DB: "testdb", Table: "r", Column: "id"}}},
		{Name: "lx", SourceCols: []columnLineage{{DB: "testdb", Table: "l", Column: "lx"}}},
		{Name: "mx", SourceCols: []columnLineage{{DB: "testdb", Table: "m", Column: "mx"}}},
		{Name: "rx", SourceCols: []columnLineage{{DB: "testdb", Table: "r", Column: "rx"}}},
	})
}

func TestOdbcEscapeViewMetadata(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE t (
			s VARCHAR(10) NULL,
			u VARCHAR(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin
		);
		CREATE VIEW v_escape AS SELECT {fn CONCAT(t.s, 'x')} AS e FROM t;
		CREATE VIEW v_temporal AS SELECT
			{d '2026-01-01'} AS d1,
			{D ('2026-01-01')} AS d2,
			{t '12:30:45'} AS t1,
			{ts '2026-01-01 12:30:45'} AS ts1,
			({d _latin1'2026-01-01'} = t.u) AS cmp,
			{d 'not-a-date'} AS fallback_str
		FROM t;
	`)

	v := c.GetDatabase("testdb").Views["v_escape"]
	if v == nil {
		t.Fatal("missing v_escape")
	}
	if len(v.Columns) != 1 {
		t.Fatalf("v_escape columns = %v, want one", v.Columns)
	}
	// The escape wraps the call, whose argument is a nullable column, so the
	// view column is nullable; the collation comes from that argument too.
	if len(v.ColumnMetadata) != 1 {
		t.Fatalf("v_escape metadata = %+v, want one column", v.ColumnMetadata)
	}
	col := v.ColumnMetadata[0]
	if !col.Nullable {
		t.Errorf("v_escape column %q recorded NOT NULL", col.Name)
	}
	if col.Collation == "" {
		t.Errorf("v_escape column %q recorded no collation", col.Name)
	}

	vt := c.GetDatabase("testdb").Views["v_temporal"]
	if vt == nil || len(vt.ColumnMetadata) != 6 {
		t.Fatalf("v_temporal metadata = %+v, want 6 columns", vt)
	}
	for i, name := range []string{"d1", "d2", "t1", "ts1"} {
		mc := vt.ColumnMetadata[i]
		if mc.Nullable || mc.Charset != "" || mc.Collation != "" {
			t.Errorf("temporal escape column %q inherited string metadata: %+v", name, mc)
		}
	}
	if fb := vt.ColumnMetadata[5]; fb.Charset == "" || fb.Collation == "" {
		t.Errorf("invalid temporal escape fallback lost string metadata: %+v", fb)
	}

	wantTypes := []MySQLBaseType{BaseTypeDate, BaseTypeDate, BaseTypeTime, BaseTypeTimestamp}
	for i, want := range wantTypes {
		rt := vt.AnalyzedQuery.TargetList[i].Expr.exprType()
		if rt == nil || rt.BaseType != want {
			t.Errorf("target[%d] exprType = %+v, want BaseType %v", i, rt, want)
		}
		if coll := vt.AnalyzedQuery.TargetList[i].Expr.exprCollation(); coll != "" {
			t.Errorf("target[%d] exprCollation = %q, want empty", i, coll)
		}
	}
}

func TestFullJoinExplicitKeyProjection(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE l (id INT, lx INT);
		CREATE TABLE r (id INT, rx INT);
		CREATE VIEW v_key AS SELECT id FROM l FULL JOIN r USING (id);
	`)

	q, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT id FROM v_key"))
	assertNoError(t, err)
	assertLineage(t, collectColumnLineage(c, q.ExpandMergeViews(c)), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{
			{DB: "testdb", Table: "l", Column: "id"},
			{DB: "testdb", Table: "r", Column: "id"},
		}},
	})
}

func TestCorrelatedUnknownColumnStopsAtNearestScope(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE local_no_a (b INT)")

	// The inner query's own remote relation is the nearest unknown source, so
	// `a` binds to it rather than to the outer query's remote relation.
	q, err := c.AnalyzeSelectStmt(parseSelect(t, "SELECT (SELECT a FROM cat1.db.r, local_no_a) FROM cat2.db.o"))
	assertNoError(t, err)
	sub, ok := q.TargetList[0].Expr.(*SubLinkExprQ)
	if !ok {
		t.Fatalf("target = %T, want *SubLinkExprQ", q.TargetList[0].Expr)
	}
	v, ok := sub.Subquery.TargetList[0].Expr.(*VarExprQ)
	if !ok || v.LevelsUp != 0 {
		t.Fatalf("inner target = %+v, want a local reference with LevelsUp 0", sub.Subquery.TargetList[0].Expr)
	}
	if rte := sub.Subquery.RangeTable[v.RangeIdx]; rte.TableName != "r" {
		t.Errorf("inner target binds to %q, want r", rte.TableName)
	}
}

func TestCorrelatedFullJoinKeyKeepsCoalesce(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE l (id INT, lx INT);
		CREATE TABLE r (id INT, rx INT);
		CREATE VIEW v_corr_key AS SELECT (SELECT id) AS id FROM l FULL JOIN r USING (id);
	`)

	vq := c.GetDatabase("testdb").Views["v_corr_key"].AnalyzedQuery
	if vq == nil {
		t.Fatal("expected v_corr_key to have AnalyzedQuery")
	}
	sub, ok := vq.TargetList[0].Expr.(*SubLinkExprQ)
	if !ok {
		t.Fatalf("target = %T, want *SubLinkExprQ", vq.TargetList[0].Expr)
	}
	coalesce, ok := sub.Subquery.TargetList[0].Expr.(*CoalesceExprQ)
	if !ok {
		t.Fatalf("inner target = %T, want the merged *CoalesceExprQ", sub.Subquery.TargetList[0].Expr)
	}
	for _, arg := range coalesce.Args {
		if v, ok := arg.(*VarExprQ); !ok || v.LevelsUp != 1 {
			t.Fatalf("coalesce argument = %+v, want a variable one level up", arg)
		}
	}
	// View.Definition must also qualify the correlated key rather than leaving bare `id`.
	if def := c.GetDatabase("testdb").Views["v_corr_key"].Definition; !strings.Contains(def, "coalesce(`l`.`id`,`r`.`id`)") {
		t.Errorf("v_corr_key.Definition lost correlated coalesce: %s", def)
	}
}

func TestRemoteViewMetadataAndMixedFullJoins(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, `
		CREATE TABLE t (
			a VARCHAR(10) NOT NULL COLLATE utf8mb4_general_ci,
			b VARCHAR(10) NOT NULL COLLATE utf8mb4_unicode_ci
		);
		-- Remote relations (catalog or dblink) must not inherit local t's NOT NULL or collations.
		CREATE VIEW v_remote_alias AS SELECT x.a FROM cat.db.t AS x WHERE x.a = x.b;
		CREATE VIEW v_remote_both AS SELECT cat.other.t.a FROM t, cat.other.t WHERE cat.other.t.a = cat.other.t.b;
		CREATE VIEW v_remote_star AS SELECT * FROM cat.db.t;
		CREATE VIEW v_over_remote_star AS SELECT unknown_col FROM v_remote_star;
	`)

	db := c.GetDatabase("testdb")
	for _, name := range []string{"v_remote_alias", "v_remote_both"} {
		v := db.Views[name]
		if v == nil || len(v.ColumnMetadata) != 1 {
			t.Fatalf("%s missing metadata: %+v", name, v)
		}
		if !v.ColumnMetadata[0].Nullable || v.ColumnMetadata[0].Collation != "" {
			t.Errorf("%s inherited local table metadata: %+v", name, v.ColumnMetadata[0])
		}
	}

	// Mixed local + remote star must not silently drop remote columns in AnalyzedQuery.
	wtExec(t, c, `CREATE VIEW v_mixed_star AS SELECT * FROM t, cat.db.remote_u`)
	if db.Views["v_mixed_star"].AnalyzedQuery != nil {
		t.Errorf("expected nil AnalyzedQuery on mixed local+remote star, got %+v", db.Views["v_mixed_star"].AnalyzedQuery)
	}

	// SELECT alias in ORDER BY / HAVING must win over soleUnknownColumnInChain.
	wtExec(t, c, `CREATE VIEW v_remote_order_alias AS SELECT 1 AS x FROM cat.db.u ORDER BY x`)
	if q := db.Views["v_remote_order_alias"].AnalyzedQuery; q != nil {
		if _, ok := q.TargetList[q.SortClause[0].TargetIdx-1].Expr.(*ConstExprQ); !ok {
			t.Errorf("ORDER BY x took a remote column over the select alias: %#v", q.TargetList[q.SortClause[0].TargetIdx-1].Expr)
		}
	}

	// Outer LEFT JOIN over inner FULL JOIN resolves unqualified key to surviving left side,
	// and GROUP BY / ORDER BY over FULL JOIN key analyze cleanly.
	wtExec(t, c, `
		CREATE TABLE ja (id INT, ax INT);
		CREATE TABLE jb (id INT, bx INT);
		CREATE TABLE jc (id INT, cx INT);
		CREATE VIEW v_left_over_full AS SELECT id FROM ja LEFT JOIN (jb FULL JOIN jc USING (id)) USING (id);
		CREATE VIEW v_full_group_order AS SELECT COUNT(*) AS cnt FROM jb FULL JOIN jc USING (id) GROUP BY id ORDER BY id;
		CREATE VIEW v_right_then_full AS SELECT * FROM (ja RIGHT JOIN jb USING (id)) FULL JOIN jc USING (id);
		CREATE VIEW v_row_grouping_set AS SELECT id, ax FROM ja GROUP BY GROUPING SETS ((id, ax), ());
	`)
	assertLineage(t, collectColumnLineage(c, db.Views["v_left_over_full"].AnalyzedQuery), []resultLineage{
		{Name: "id", SourceCols: []columnLineage{{DB: "testdb", Table: "ja", Column: "id"}}},
	})
	if db.Views["v_full_group_order"].AnalyzedQuery == nil {
		t.Fatal("expected v_full_group_order to analyze")
	}
	for _, got := range collectColumnLineage(c, db.Views["v_right_then_full"].AnalyzedQuery) {
		if got.Name == "id" && !slices.Equal(got.SourceCols, []columnLineage{{DB: "testdb", Table: "jb", Column: "id"}, {DB: "testdb", Table: "jc", Column: "id"}}) {
			t.Errorf("v_right_then_full id reads %v, want jb.id and jc.id", got.SourceCols)
		}
	}
	if db.Views["v_row_grouping_set"].AnalyzedQuery == nil {
		t.Fatal("expected v_row_grouping_set to analyze")
	}

	wtExec(t, c, `CREATE VIEW v_lambda_lineage AS SELECT ARRAY_FILTER(id -> id > ax, bx) AS filtered FROM ja JOIN jb USING (id)`)
	if db.Views["v_lambda_lineage"].AnalyzedQuery == nil {
		t.Fatal("expected v_lambda_lineage to analyze")
	}
	lin := collectColumnLineage(c, db.Views["v_lambda_lineage"].AnalyzedQuery)
	if len(lin) != 1 || len(lin[0].SourceCols) != 2 {
		t.Fatalf("unexpected v_lambda_lineage lineage: %+v", lin)
	}
}
