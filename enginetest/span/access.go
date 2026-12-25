package span

import (
	"maps"
	"testing"

	"github.com/bytebase/omni/analysis"
)

// CheckAccess holds a statement's access (analysis.AccessResolver) to the span
// omni resolved for the same statement on the same catalog, so the two cannot
// drift apart: a caller may authorize on either. A span that misses a resource
// is not checked.
//
// A view's own conditions are among some engines' predicate columns and never
// make HasConditions, so a statement reading a view is not held to that.
func CheckAccess(t testing.TB, statement string, resolved *analysis.ResolvedSpan, access *analysis.StatementAccess, err error) {
	t.Helper()
	if resolved.NotFoundError != nil {
		return
	}
	if err != nil {
		t.Errorf("a statement with a span has no access: %v\n    %s", err, statement)
		return
	}
	if access.Type != resolved.Type || access.ExplainAnalyze != resolved.ExplainAnalyze {
		t.Errorf("the access is %s (ExplainAnalyze %t), the span %s (%t)\n    %s", access.Type, access.ExplainAnalyze, resolved.Type, resolved.ExplainAnalyze, statement)
	}
	if !maps.Equal(access.Tables, resolved.SourceColumns) {
		t.Errorf("the access names %v, the span %v\n    %s", access.Tables, resolved.SourceColumns, statement)
	}
	if resolved.Type == analysis.Select && !maps.Equal(access.TablesBehindViews, resolved.TablesBehindViews) {
		t.Errorf("the access has %v behind views, the span %v\n    %s", access.TablesBehindViews, resolved.TablesBehindViews, statement)
	}
	if len(resolved.PredicateColumns) > 0 && !access.HasConditions && len(access.TablesBehindViews) == 0 {
		t.Errorf("the span's conditions read %v and the access has none\n    %s", resolved.PredicateColumns, statement)
	}
}
