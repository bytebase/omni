package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
)

func TestDiagnose(t *testing.T) {
	for _, s := range []string{"", "  \n", "SELECT 1", "SELECT 1;", "SELECT 1;\nSELECT 2", "SELECT 1; -- c", `SET sql_mode = 'ANSI'; CREATE TABLE "t" (a INT)`} {
		require.Equalf(t, []analysis.Diagnostic{}, Engine.Diagnose(s), "%q", s)
	}

	// The column counts code points.
	require.Equal(t, []analysis.Diagnostic{{Start: analysis.Position{Line: 2, Column: 25}, Message: "syntax error at end of input"}},
		Engine.Diagnose("SELECT 1;\nSELECT 'é😀' FROM t WHERE;\nSELECT 3;"))
}
