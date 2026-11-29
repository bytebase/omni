package v1review

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/parser"
	"github.com/bytebase/omni/v1review"
)

func TestStatementDMLDryRun(t *testing.T) {
	list, err := parser.Parse("INSERT INTO t VALUES (1); SELECT 1; BATCH ON id LIMIT 10 DELETE FROM t WHERE a = 1; EXPLAIN DELETE FROM t; UPDATE t SET a = 1; REPLACE INTO t VALUES (1)")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if diff := cmp.Diff([]int{0, 2, 4, 5}, StatementDMLDryRunProbes(list.Items)); diff != "" {
		t.Errorf("probes (-want +got):\n%s", diff)
	}
	got := StatementDMLDryRun(list.Items, map[int]v1review.Probe{2: {Error: "failed to extract inner DML"}, 4: {}})
	want := []v1review.Finding{{Code: v1review.DryRunFailed, Value: "failed to extract inner DML", Statement: 2}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("findings (-want +got):\n%s", diff)
	}
}

func TestBatchDMLDryRunSQL(t *testing.T) {
	tests := []struct {
		sql, dryRun, inner string
	}{
		{"BATCH ON id LIMIT 10 DELETE FROM t WHERE a = 1", "BATCH ON id LIMIT 10 DRY RUN DELETE FROM t WHERE a = 1", "DELETE FROM t WHERE a = 1"},
		{"BATCH LIMIT 10 UPDATE t SET a = 1", "BATCH LIMIT 10 DRY RUN UPDATE t SET a = 1", "UPDATE t SET a = 1"},
		{"BATCH ON id LIMIT 10 INSERT INTO t SELECT * FROM s", "BATCH ON id LIMIT 10 DRY RUN INSERT INTO t SELECT * FROM s", "INSERT INTO t SELECT * FROM s"},
		{"BATCH ON id LIMIT 10 DRY RUN DELETE FROM t", "BATCH ON id LIMIT 10 DRY RUN DELETE FROM t", "DELETE FROM t"},
		{"BATCH ON id LIMIT 10 DRY RUN QUERY DELETE FROM t", "BATCH ON id LIMIT 10 DRY RUN QUERY DELETE FROM t", "DELETE FROM t"},
	}
	for _, tt := range tests {
		list, err := parser.Parse(tt.sql)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.sql, err)
		}
		dryRun, inner, ok := BatchDMLDryRunSQL(list.Items[0].(*ast.BatchStmt), tt.sql)
		if !ok || dryRun != tt.dryRun || inner != tt.inner {
			t.Errorf("%q: got (%q, %q, %v), want (%q, %q, true)", tt.sql, dryRun, inner, ok, tt.dryRun, tt.inner)
		}
	}

	del := &ast.DeleteStmt{Loc: ast.Loc{Start: 6, End: -1}}
	if dryRun, inner, ok := BatchDMLDryRunSQL(&ast.BatchStmt{DML: del}, "BATCH DELETE FROM t"); !ok || dryRun != "BATCH DRY RUN DELETE FROM t" || inner != "DELETE FROM t" {
		t.Errorf("open-ended inner DML: got (%q, %q, %v)", dryRun, inner, ok)
	}
	for name, stmt := range map[string]*ast.BatchStmt{
		"no inner DML":       {},
		"inner DML at 0":     {DML: &ast.DeleteStmt{}},
		"inner DML past end": {DML: &ast.DeleteStmt{Loc: ast.Loc{Start: 100, End: 110}}},
	} {
		if _, _, ok := BatchDMLDryRunSQL(stmt, "BATCH DELETE FROM t"); ok {
			t.Errorf("%s: got ok", name)
		}
	}
}
