package v1review

import (
	"context"
	"fmt"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/oracle/analysis"
	"github.com/bytebase/omni/oracle/ast"
	"github.com/bytebase/omni/v1review"
)

func addLive(e *v1review.Engine[ast.Node]) {
	e.AddLiveRules(map[string]v1review.LiveRule[ast.Node]{
		"STATEMENT_DML_DRY_RUN": e.DMLDryRun(v1review.DMLDryRunConfig[ast.Node]{
			Probes:     StatementDMLDryRunProbes,
			Judge:      StatementDMLDryRun,
			Classifier: analysis.Engine,
			Probe: func(ctx context.Context, prober driver.Prober, stmt v1review.Statement[ast.Node], _ []string) v1review.Probe {
				// BEGIN opens a PL/SQL block in Oracle, so the dry run runs alone.
				return v1review.ExplainProbe(ctx, prober, driver.ProbeOptions{Autocommit: true}, "EXPLAIN PLAN FOR "+stmt.Text)
			},
			FormatContent: func(stmt v1review.Statement[ast.Node], f v1review.Finding) string {
				return fmt.Sprintf("Failed to dry run statement at line %d: %v", stmt.BaseLine()+1, f.Value)
			},
			Pos: func(stmt v1review.Statement[ast.Node], _ v1review.Finding) *v1review.Position {
				return v1review.LinePosition(stmt.BaseLine() + 1)
			},
		}),
	})
}
