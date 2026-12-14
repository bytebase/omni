package v1review

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/parser"
)

// probeSettings returns the settings ProbeSessionSettings gives each
// statement of sql, keyed by statement index.
func probeSettings(t *testing.T, sql string) [][]string {
	t.Helper()
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var nodes []ast.Node
	var texts []string
	var want []int
	for i, item := range list.Items {
		raw := item.(*ast.RawStmt)
		nodes = append(nodes, raw.Stmt)
		texts = append(texts, sql[raw.Loc.Start:raw.Loc.End])
		want = append(want, i)
	}
	result := ProbeSessionSettings(nodes, texts, want)
	got := make([][]string, len(nodes))
	for i := range nodes {
		got[i] = result[i]
	}
	return got
}

func TestProbeSessionSettingsKinds(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{
			name: "set role keyword syntax",
			sql:  "SET ROLE admin; INSERT INTO t VALUES (1);",
			want: []string{"SET ROLE admin"},
		},
		{
			name: "set role generic syntax",
			sql:  "SET role = 'admin'; INSERT INTO t VALUES (1);",
			want: []string{"SET role = 'admin'"},
		},
		{
			name: "set search path",
			sql:  "SET search_path = myschema, public; UPDATE t SET a = 1;",
			want: []string{"SET search_path = myschema, public"},
		},
		{
			name: "reset all",
			sql:  "SET search_path = myschema; RESET ALL; UPDATE t SET a = 1;",
			want: []string{"SET search_path = myschema", "RESET ALL"},
		},
		{
			name: "ignore unrelated set variable",
			sql:  "SET statement_timeout = '1s'; DELETE FROM t;",
			want: nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := probeSettings(t, tc.sql)
			if diff := cmp.Diff(tc.want, got[len(got)-1]); diff != "" {
				t.Errorf("settings (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProbeSessionSettingsTransactions(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{
			name: "local, rollback, chain and reset",
			sql: `SET search_path = z;
DISCARD ALL;
SET search_path = a;
BEGIN;
SET LOCAL search_path = b;
SET ROLE r;
COMMIT;
BEGIN;
SET search_path = c;
ROLLBACK;
BEGIN;
SET search_path = d;
COMMIT AND CHAIN;
ROLLBACK;
SET LOCAL search_path = e;
SET statement_timeout = '1s';
RESET search_path;
SELECT 1;`,
			// RESET replays after the SET LOCAL it overrides.
			want: []string{"SET search_path = a", "SET ROLE r", "SET search_path = d", "SET LOCAL search_path = e", "RESET search_path"},
		},
		{
			name: "nested begin rolls back to the first",
			sql: `SET search_path = a;
BEGIN;
SET search_path = f;
BEGIN;
SET search_path = g;
SET LOCAL ROLE l;
ROLLBACK;
SELECT 1;`,
			want: []string{"SET search_path = a"},
		},
		{
			name: "rollback outside a transaction keeps session settings",
			sql: `SET search_path = h;
SET LOCAL search_path = i;
ROLLBACK;
SELECT 1;`,
			want: []string{"SET search_path = h"},
		},
		{
			name: "set from current keeps its local value",
			sql: `BEGIN;
SET LOCAL ROLE s;
SET LOCAL search_path = j;
SET search_path FROM CURRENT;
COMMIT;
SELECT 1;`,
			want: []string{"SET LOCAL search_path = j", "SET search_path FROM CURRENT"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := probeSettings(t, tc.sql)
			if diff := cmp.Diff(tc.want, got[len(got)-1]); diff != "" {
				t.Errorf("settings (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProbeSessionSettingsWant(t *testing.T) {
	const sql = "SET ROLE r; SELECT 1; SET search_path = a; SELECT 2"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var nodes []ast.Node
	var texts []string
	for _, item := range list.Items {
		raw := item.(*ast.RawStmt)
		nodes = append(nodes, raw.Stmt)
		texts = append(texts, sql[raw.Loc.Start:raw.Loc.End])
	}
	got := ProbeSessionSettings(nodes, texts, []int{3, 1, 1, 9})
	want := map[int][]string{
		1: {"SET ROLE r"},
		3: {"SET ROLE r", "SET search_path = a"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("settings (-want +got):\n%s", diff)
	}
}
