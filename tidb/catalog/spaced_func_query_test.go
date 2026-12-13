package catalog

import (
	"testing"
)

// TestSpacedFuncQuery pins that the analyzer keeps the generic-call identity of a
// spaced gated keyword. TiDB's gated set is COUNT and SYSDATE: a space before '('
// turns each into a generic stored-function call, not the builtin.
func TestSpacedFuncQuery(t *testing.T) {
	q := analyzeQuantified(t, correlatedCatalog(t, "d"),
		"SELECT count (salary), count (id, department_id), count (), sysdate (id) FROM employees")
	for i, want := range []string{"count", "count", "count", "sysdate"} {
		fc, ok := q.TargetList[i].Expr.(*FuncCallExprQ)
		if !ok {
			t.Fatalf("TargetList[%d].Expr: want *FuncCallExprQ, got %T", i, q.TargetList[i].Expr)
		}
		if fc.Name != want {
			t.Errorf("TargetList[%d] name: want %q, got %q", i, want, fc.Name)
		}
		if !fc.SpacedParen {
			t.Errorf("TargetList[%d] (%s): want SpacedParen set", i, want)
		}
		if fc.IsAggregate {
			t.Errorf("TargetList[%d] (%s): a spaced generic call must not be an aggregate", i, want)
		}
	}
}
