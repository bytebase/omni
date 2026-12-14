package catalog

import (
	"testing"
)

// TestAnalyzeKeywordArg covers the analyzer's half of the
// keyword-argument contract: the unit is a keyword, not a column, so it must
// contribute no lineage.
//
// The table deliberately holds a column named after a unit. That is the case
// that used to resolve: while the unit was a column reference the analyzer
// succeeded and attributed a read of `second` that the statement never makes.
func TestAnalyzeKeywordArg(t *testing.T) {
	c := New()
	for _, ddl := range []string{
		"CREATE DATABASE kwdb",
		"USE kwdb",
		"CREATE TABLE t (second INT, a DATETIME, b DATETIME)",
	} {
		results, err := c.Exec(ddl, nil)
		if err != nil {
			t.Fatalf("exec %q: %v", ddl, err)
		}
		for _, r := range results {
			if r.Error != nil {
				t.Fatalf("exec %q: %v", ddl, r.Error)
			}
		}
	}

	for _, tc := range []struct {
		sql  string
		unit string
	}{
		{"SELECT TIMESTAMPDIFF(SECOND, a, b) FROM t", "SECOND"},
		{"SELECT TIMESTAMPADD(MINUTE, 5, a) FROM t", "MINUTE"},
		{"SELECT GET_FORMAT(DATE, 'USA') FROM t", "DATE"},
	} {
		q, err := c.AnalyzeSelectStmt(parseSelect(t, tc.sql))
		if err != nil {
			t.Fatalf("analyze %q: %v", tc.sql, err)
		}
		arg := q.TargetList[0].Expr.(*FuncCallExprQ).Args[0]
		if c, ok := arg.(*ConstExprQ); !ok || !c.Keyword || c.Value != tc.unit {
			t.Errorf("%q: the unit is %#v, want the keyword %s", tc.sql, arg, tc.unit)
		}
	}
}

// TestAnalyzeKeywordArgView pins the consequence, not just the shape.
// A view body the analyzer cannot read is stored with AnalyzedQuery nil and no
// error (define.go documents that), so the view's columns silently get no type. Before the
// analyzer learned KeywordArg, that was the standing behaviour for every view
// over TIMESTAMPDIFF, TIMESTAMPADD or GET_FORMAT.
func TestAnalyzeKeywordArgView(t *testing.T) {
	c := New()
	for _, ddl := range []string{
		"CREATE DATABASE vdb",
		"USE vdb",
		"CREATE TABLE t (second INT, a DATETIME, b DATETIME)",
		"CREATE VIEW v AS SELECT TIMESTAMPDIFF(SECOND, a, b) AS d FROM t",
	} {
		results, err := c.Exec(ddl, nil)
		if err != nil {
			t.Fatalf("exec %q: %v", ddl, err)
		}
		for _, r := range results {
			if r.Error != nil {
				t.Fatalf("exec %q: %v", ddl, r.Error)
			}
		}
	}

	view := c.GetDatabase("vdb").Views["v"]
	if view == nil {
		t.Fatal("view v was not created")
	}
	if view.AnalyzedQuery == nil {
		t.Fatal("view v has no AnalyzedQuery, so its columns cannot be typed")
	}
}
