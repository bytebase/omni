package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
)

// checkAccess holds resolveAccess to the span of the same statement.
func checkAccess(t testing.TB, statement string, opts resolveOptions, resolved *analysis.ResolvedSpan) {
	t.Helper()
	access, _, err := resolveAccess(statement, opts)
	span.CheckAccess(t, statement, resolved, access, err)
}

// checkedSpan is resolveQuerySpan, holding resolveAccess to the span it
// returns.
func checkedSpan(t testing.TB, statement string, opts resolveOptions) (*analysis.ResolvedSpan, error) {
	t.Helper()
	resolved, _, err := resolveQuerySpan(statement, opts)
	if err == nil {
		checkAccess(t, statement, opts, resolved)
	}
	return resolved, err
}
