package catalog

import (
	"fmt"
	"testing"

	nodes "github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/parser"
)

// quantifiedOps are the comparison operators TiDB v8.5.5 takes before ANY,
// SOME and ALL (parser.y CompareOp), with the operator the analyzer records.
// <=> parses too, but the planner refuses it: TestQuantifiedComparisonTiDB
// holds the deparsed text to the same refusal.
var quantifiedOps = []struct{ src, op string }{
	{"=", "="},
	{"<>", "!="},
	{"!=", "!="},
	{"<", "<"},
	{"<=", "<="},
	{">", ">"},
	{">=", ">="},
	{"<=>", "<=>"},
}

var quantifiers = []struct {
	src  string
	kind SubLinkKind
}{
	{"ANY", SubLinkAny},
	{"SOME", SubLinkAny},
	{"ALL", SubLinkAll},
}

// quantifiedCatalog returns a catalog holding tables qt, qn and qe in db.
func quantifiedCatalog(t *testing.T, db string) *Catalog {
	t.Helper()
	c := New()
	results, err := c.Exec(fmt.Sprintf("CREATE DATABASE %s; USE %s; CREATE TABLE qt (a INT); CREATE TABLE qn (a INT); CREATE TABLE qe (a INT);", db, db), nil)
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

func analyzeQuantified(t *testing.T, c *Catalog, sql string) *Query {
	t.Helper()
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q): %v", sql, err)
	}
	if list.Len() != 1 {
		t.Fatalf("Parse(%q): %d statements, want 1", sql, list.Len())
	}
	sel, ok := list.Items[0].(*nodes.SelectStmt)
	if !ok {
		t.Fatalf("Parse(%q): %T, want *ast.SelectStmt", sql, list.Items[0])
	}
	q, err := c.AnalyzeSelectStmt(sel)
	if err != nil {
		t.Fatalf("AnalyzeSelectStmt(%q): %v", sql, err)
	}
	return q
}

// checkQuantifiedLink fails unless e is the quantified comparison `1 op
// quantifier (subquery)`.
func checkQuantifiedLink(t *testing.T, e AnalyzedExpr, kind SubLinkKind, op string) {
	t.Helper()
	link, ok := e.(*SubLinkExprQ)
	if !ok {
		t.Fatalf("expression is %T, want *SubLinkExprQ", e)
	}
	if link.Kind != kind {
		t.Errorf("Kind = %d, want %d", link.Kind, kind)
	}
	if link.Op != op {
		t.Errorf("Op = %q, want %q", link.Op, op)
	}
	if c, ok := link.TestExpr.(*ConstExprQ); !ok || c.Value != "1" {
		t.Errorf("TestExpr = %#v, want the constant 1", link.TestExpr)
	}
	if link.Subquery == nil {
		t.Errorf("Subquery is nil")
	}
}

// TestQuantifiedComparisonAnalyze checks `x op {ANY|SOME|ALL} (subquery)` is
// analyzed as the quantified link it is, not as a comparison with a scalar
// subquery.
func TestQuantifiedComparisonAnalyze(t *testing.T) {
	c := quantifiedCatalog(t, "d")
	for _, op := range quantifiedOps {
		for _, qu := range quantifiers {
			sql := fmt.Sprintf("SELECT 1 %s %s (SELECT a FROM qt) AS r", op.src, qu.src)
			t.Run(sql, func(t *testing.T) {
				q := analyzeQuantified(t, c, sql)
				checkQuantifiedLink(t, q.TargetList[0].Expr, qu.kind, op.op)
			})
		}
	}

	t.Run("aggregate in the left operand", func(t *testing.T) {
		for _, sql := range []string{
			"SELECT MAX(a) > ALL (SELECT a FROM qn) AS r FROM qt",
			"SELECT MAX(a) = SOME (SELECT a FROM qn) AS r FROM qt",
			"SELECT MAX(a) IN (SELECT a FROM qn) AS r FROM qt",
		} {
			if q := analyzeQuantified(t, c, sql); !q.HasAggs {
				t.Errorf("%s: HasAggs = false, want true", sql)
			}
		}
		// An aggregate inside the subquery is the subquery's own.
		q := analyzeQuantified(t, c, "SELECT a > ALL (SELECT MAX(a) FROM qn) AS r FROM qt")
		if q.HasAggs {
			t.Errorf("HasAggs = true for an aggregate only inside the subquery")
		}
		if link, ok := q.TargetList[0].Expr.(*SubLinkExprQ); !ok || !link.Subquery.HasAggs {
			t.Errorf("the subquery lost its own HasAggs: %#v", q.TargetList[0].Expr)
		}
	})

	t.Run("scalar subquery stays scalar", func(t *testing.T) {
		q := analyzeQuantified(t, c, "SELECT 1 > (SELECT 0) AS r")
		op, ok := q.TargetList[0].Expr.(*OpExprQ)
		if !ok {
			t.Fatalf("expression is %T, want *OpExprQ", q.TargetList[0].Expr)
		}
		if link, ok := op.Right.(*SubLinkExprQ); !ok || link.Kind != SubLinkScalar {
			t.Errorf("right operand = %#v, want a scalar SubLinkExprQ", op.Right)
		}
	})

	t.Run("view", func(t *testing.T) {
		vc := quantifiedCatalog(t, "d")
		results, err := vc.Exec("CREATE VIEW v AS SELECT a FROM qt WHERE a >= ALL (SELECT a FROM qt)", nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range results {
			if r.Error != nil {
				t.Fatal(r.Error)
			}
		}
		v := vc.GetDatabase("d").Views["v"]
		if v == nil || v.AnalyzedQuery == nil {
			t.Fatalf("view v has no analyzed query: %#v", v)
		}
		link, ok := v.AnalyzedQuery.JoinTree.Quals.(*SubLinkExprQ)
		if !ok || link.Kind != SubLinkAll || link.Op != ">=" {
			t.Fatalf("WHERE = %#v, want a >= ALL link", v.AnalyzedQuery.JoinTree.Quals)
		}
	})
}
