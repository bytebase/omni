package v1review

import (
	"context"
	"strings"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/tidb/analysis"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/v1review"
)

func addLive(e *v1review.Engine[ast.Node]) {
	e.AddLiveRules(map[string]v1review.LiveRule[ast.Node]{
		"STATEMENT_DML_DRY_RUN": e.DMLDryRun(v1review.DMLDryRunConfig[ast.Node]{
			Probes:        StatementDMLDryRunProbes,
			Judge:         StatementDMLDryRun,
			Classifier:    analysis.Engine,
			StatementText: func(stmt v1review.Statement[ast.Node]) string { return strings.TrimSpace(stmt.Text) },
			Probe: func(ctx context.Context, prober driver.Prober, stmt v1review.Statement[ast.Node], _ []string) v1review.Probe {
				return probeDML(ctx, prober, stmt)
			},
			Pos: e.PosStatement,
		}),
	})
}

// probeDML explains a DML; a BATCH runs its DRY RUN form outside a
// transaction first, then explains its inner DML.
func probeDML(ctx context.Context, prober driver.Prober, stmt v1review.Statement[ast.Node]) v1review.Probe {
	explain := func(sql string) v1review.Probe {
		return v1review.ExplainProbe(ctx, prober, driver.ProbeOptions{}, "EXPLAIN "+sql)
	}
	node, ok := stmt.Node.(*ast.BatchStmt)
	if !ok {
		return explain(v1review.TrimmedText(stmt.Text))
	}
	dryRunSQL, inner, ok := BatchDMLDryRunSQL(node, stmt.Text)
	if !ok {
		return v1review.Probe{Error: "failed to extract inner DML"}
	}
	if p := v1review.ExplainProbe(ctx, prober, driver.ProbeOptions{Autocommit: true}, dryRunSQL); p.Error != "" {
		return p
	}
	return explain(v1review.TrimmedText(inner))
}
