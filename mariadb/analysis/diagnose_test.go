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

	want := []analysis.Diagnostic{{Start: analysis.Position{Line: 2, Column: 1}, Message: `syntax error at or near "SELEC"`}}
	require.Equal(t, want, Engine.Diagnose("SELECT 1;\nSELEC 2"))
	// Multibyte text before the error does not move it.
	require.Equal(t, want, Engine.Diagnose("SELECT 'é😀';\nSELEC 2;"))
}
