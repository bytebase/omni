package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// correlatedDDL is the database every correlated-subquery test reads.
const correlatedDDL = `CREATE TABLE employees (id INT PRIMARY KEY, name VARCHAR(100), salary DECIMAL(10,2), department_id INT);
CREATE TABLE departments (id INT PRIMARY KEY, name VARCHAR(100))`

// correlatedCatalog returns a catalog holding correlatedDDL's tables in db.
func correlatedCatalog(t *testing.T, db string) *Catalog {
	t.Helper()
	c := New()
	results, err := c.Exec(fmt.Sprintf("CREATE DATABASE %s; USE %s; %s;", db, db, correlatedDDL), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Error != nil {
			t.Fatal(r.Error)
		}
	}
	return c
}

// correlatedCases are subqueries that read a column of an enclosing query, with
// the columns each reads, as columnRefs lists them.
var correlatedCases = []struct {
	name, sql, refs string
}{
	{
		"in",
		"SELECT e.id, e.salary IN (SELECT d.id FROM departments d WHERE d.id = e.department_id) AS x FROM employees e",
		"e.id e.salary d.id d.id e.department_id",
	},
	{
		"exists",
		"SELECT e.id FROM employees e WHERE EXISTS (SELECT 1 FROM departments d WHERE d.id = e.department_id)",
		"e.id d.id e.department_id",
	},
	{
		"scalar",
		"SELECT e.id, (SELECT d.name FROM departments d WHERE d.id = e.department_id) AS dept FROM employees e",
		"e.id d.name d.id e.department_id",
	},
	{
		"any",
		"SELECT e.id FROM employees e WHERE e.salary > ANY (SELECT o.salary FROM employees o WHERE o.department_id = e.department_id)",
		"e.id e.salary o.salary o.department_id e.department_id",
	},
	{
		"all",
		"SELECT e.id FROM employees e WHERE e.salary >= ALL (SELECT o.salary FROM employees o WHERE o.department_id = e.department_id)",
		"e.id e.salary o.salary o.department_id e.department_id",
	},
	{
		// The innermost subquery reads both enclosing queries: d one level
		// out and e two.
		"two levels",
		"SELECT e.id FROM employees e WHERE EXISTS (SELECT 1 FROM departments d WHERE d.id = e.department_id AND EXISTS (SELECT 1 FROM employees o WHERE o.department_id = d.id AND o.salary > e.salary))",
		"e.id d.id e.department_id o.department_id d.id o.salary e.salary",
	},
	{
		// An outer column as the subquery's select item keeps its own name,
		// so it needs no alias.
		"outer column as select item",
		"SELECT (SELECT e.name FROM departments d WHERE d.id = e.department_id) AS n FROM employees e",
		"e.name d.id e.department_id",
	},
	{
		// The arms of a set operation see what the set operation sees.
		"set operation arm",
		"SELECT e.id FROM employees e WHERE e.department_id IN (SELECT d.id FROM departments d WHERE d.name = e.name UNION ALL SELECT o.department_id FROM employees o WHERE o.id = e.id)",
		"e.id e.department_id d.id d.name e.name o.department_id o.id e.id",
	},
	{
		"cte in subquery",
		"SELECT e.id FROM employees e WHERE EXISTS (WITH c AS (SELECT d.id FROM departments d) SELECT 1 FROM c WHERE c.id = e.department_id)",
		"e.id d.id c.id e.department_id",
	},
	{
		// A CTE body sees what the query holding its WITH clause sees.
		"cte body reads outer query",
		"SELECT e.id FROM employees e WHERE EXISTS (WITH c AS (SELECT d.id FROM departments d WHERE d.id = e.department_id) SELECT 1 FROM c)",
		"e.id d.id d.id e.department_id",
	},
	{
		// A LATERAL derived table sees the query whose FROM holds it.
		"lateral",
		"SELECT e.id, l.n FROM employees e, LATERAL (SELECT d.name AS n FROM departments d WHERE d.id = e.department_id) AS l",
		"e.id l.n d.name d.id e.department_id",
	},
}

// columnRefs lists the columns q and its subqueries read, WITH and FROM first,
// each as relation.column resolved LevelsUp queries out from where it is read.
// outer is the queries around q, nearest first.
func columnRefs(t *testing.T, q *Query, outer []*Query) []string {
	t.Helper()
	if q.SetOp != SetOpNone {
		return append(columnRefs(t, q.LArg, outer), columnRefs(t, q.RArg, outer)...)
	}
	scopes := append([]*Query{q}, outer...)
	var refs []string
	var expr func(e AnalyzedExpr)
	expr = func(e AnalyzedExpr) {
		switch e := e.(type) {
		case nil, *ConstExprQ, *LambdaParamExprQ:
		case *VarExprQ:
			rte := scopes[e.LevelsUp].RangeTable[e.RangeIdx]
			refs = append(refs, rte.ERef+"."+rte.ColNames[e.AttNum-1])
		case *OpExprQ:
			expr(e.Left)
			expr(e.Right)
		case *BoolExprQ:
			for _, arg := range e.Args {
				expr(arg)
			}
		case *FuncCallExprQ:
			for _, arg := range e.Args {
				expr(arg)
			}
		case *InListExprQ:
			expr(e.Arg)
			for _, item := range e.List {
				expr(item)
			}
		case *LambdaExprQ:
			expr(e.Body)
		case *SubLinkExprQ:
			expr(e.TestExpr)
			refs = append(refs, columnRefs(t, e.Subquery, scopes)...)
		default:
			t.Fatalf("columnRefs does not read %T", e)
		}
	}
	// A CTE body sees only what the query around q does.
	for _, cte := range q.CTEList {
		refs = append(refs, columnRefs(t, cte.Query, outer)...)
	}
	for _, te := range q.TargetList {
		expr(te.Expr)
	}
	for _, rte := range q.RangeTable {
		if rte.Kind == RTESubquery && rte.Lateral {
			refs = append(refs, columnRefs(t, rte.Subquery, scopes)...)
		}
	}
	expr(q.JoinTree.Quals)
	return refs
}

// TestCorrelatedSubqueryResolution checks a column of an enclosing query
// resolves against that query, not against the subquery's own tables.
func TestCorrelatedSubqueryResolution(t *testing.T) {
	c := correlatedCatalog(t, "corr")
	for _, tc := range correlatedCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := strings.Join(columnRefs(t, analyzeQuantified(t, c, tc.sql), nil), " "); got != tc.refs {
				t.Errorf("columns read:\n got: %s\nwant: %s", got, tc.refs)
			}
		})
	}
}
