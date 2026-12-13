package analysis

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestDiagnose(t *testing.T) {
	if got := Engine.Diagnose("SELECT 1\nSELECT 2"); len(got) != 0 {
		t.Errorf("valid script: got %+v", got)
	}
	for _, script := range []string{"SELECT 1;\nSELECT FROM", "SELECT N'你好';\nSELECT FROM"} {
		want := []analysis.Diagnostic{{Start: analysis.Position{Line: 2, Column: 8}, Message: `syntax error at or near "FROM"`}}
		if got := Engine.Diagnose(script); !slices.Equal(got, want) {
			t.Errorf("Diagnose(%q) = %+v, want %+v", script, got, want)
		}
	}
}
