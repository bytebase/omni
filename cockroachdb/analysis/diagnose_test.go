package analysis

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
)

func TestDiagnose(t *testing.T) {
	for _, tc := range []struct {
		script string
		want   []analysis.Diagnostic
	}{
		{script: "SELECT 1", want: []analysis.Diagnostic{}},
		{script: "", want: []analysis.Diagnostic{}},
		{script: "-- comment only", want: []analysis.Diagnostic{}},
		// CockroachDB-only syntax the PostgreSQL grammar rejects.
		{script: "UPSERT INTO t VALUES (1); SELECT * FROM t AS OF SYSTEM TIME '-10s'; SELECT * FROM t@idx", want: []analysis.Diagnostic{}},
		{script: "ALTER TABLE t CONFIGURE ZONE USING num_replicas = 3", want: []analysis.Diagnostic{}},
		{script: "SELEC 1", want: []analysis.Diagnostic{{Start: analysis.Position{Line: 1, Column: 1}, Message: `at or near "selec": syntax error`}}},
		{script: "SELECT 1;\nSELECT * FROM", want: []analysis.Diagnostic{{Start: analysis.Position{Line: 2, Column: 14}, Message: `at or near "EOF": syntax error`}}},
		{script: "SELECT '你好' FROM WHERE", want: []analysis.Diagnostic{{Start: analysis.Position{Line: 1, Column: 18}, Message: `at or near "where": syntax error`}}},
	} {
		t.Run(tc.script, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, Engine.Diagnose(tc.script)); diff != "" {
				t.Errorf("Diagnose() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDiagnoseAgreesWithEngine(t *testing.T) {
	for _, row := range corpus(t) {
		accepted := len(Engine.Diagnose(row.Statement)) == 0
		if want := row.Expected == compat.Accept; accepted != want {
			t.Errorf("Diagnose(%q) accepts=%v, CockroachDB accepts=%v", row.Statement, accepted, want)
		}
	}
}
