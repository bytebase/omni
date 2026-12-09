package v1review

import (
	"context"
	"errors"
	"fmt"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

func addLive(e *v1review.Engine[ast.Node]) {
	e.AddLiveRules(map[string]v1review.LiveRule[ast.Node]{
		"STATEMENT_INSERT_ROW_LIMIT":   rowLimit(e, StatementInsertRowLimitProbes, analysis.EstimatedInsertedRowsFromExplainJSON, StatementInsertRowLimit, code.InsertTooManyRows, "inserts"),
		"STATEMENT_AFFECTED_ROW_LIMIT": rowLimit(e, StatementAffectedRowLimitProbes, analysis.EstimatedAffectedRowsFromExplainJSON, StatementAffectedRowLimit, code.StatementAffectedRowExceedsLimit, "affected"),
		"STATEMENT_DML_DRY_RUN": e.DMLDryRun(v1review.DMLDryRunConfig[ast.Node]{
			Probes:        StatementDMLDryRunProbes,
			Judge:         StatementDMLDryRun,
			Classifier:    analysis.Engine,
			StatementText: func(stmt v1review.Statement[ast.Node]) string { return probeText(stmt, stmt.Node) },
			PreExecutions: probeEach,
		}),
		"STATEMENT_OBJECT_OWNER_CHECK": objectOwnerCheck(e),
	})
}

// rowLimit estimates a statement's rows from its JSON EXPLAIN plan, run
// under the session settings the script made before it.
func rowLimit(
	e *v1review.Engine[ast.Node],
	probes func([]ast.Node) []int,
	parsePlan func(string) (int64, error),
	judge func([]ast.Node, map[int]v1review.Probe, int) []v1review.Finding,
	exceededCode code.Code,
	verb string,
) v1review.LiveRule[ast.Node] {
	return e.RowLimit(v1review.RowLimitConfig[ast.Node]{
		Probes:         probes,
		Judge:          judge,
		ExceededCode:   exceededCode,
		ExceededVerb:   verb,
		ExceededPrefix: "The statement ",
		PositiveOnly:   true,
		StatementText:  probeText,
		Estimate: func(ctx context.Context, live *v1review.Live, stmt v1review.Statement[ast.Node], node ast.Node, settings []string) (v1review.Probe, error) {
			return v1review.PlanRows(ctx, live, settings, "EXPLAIN (FORMAT JSON) "+probeText(stmt, node), parsePlan)
		},
		PreExecutions: probeEach,
	})
}

// objectOwnerCheck builds STATEMENT_OBJECT_OWNER_CHECK. Outside tenant mode
// the current role is the session's CURRENT_USER, else, or when that cannot
// be read, the synced database owner.
func objectOwnerCheck(e *v1review.Engine[ast.Node]) v1review.LiveRule[ast.Node] {
	return func(ctx context.Context, in *v1review.Input[ast.Node], live *v1review.Live) ([]v1review.Advice, error) {
		// No synced schema panics, as the V1 advisor did, and Bytebase recovers
		// it into the rule's error.
		currentRole := in.DBSchema.Owner
		if !live.TenantMode {
			prober, err := live.RequireProber()
			if err != nil {
				return nil, err
			}
			if role, err := currentUser(ctx, prober); err == nil {
				currentRole = role
			}
		}
		var advices []v1review.Advice
		for i, stmt := range in.Statements {
			for _, f := range StatementObjectOwnerCheck(in.Nodes[i:i+1:i+1], in.DB(), currentRole) {
				advices = append(advices, v1review.Advice{
					Code:    code.StatementObjectOwnerCheck,
					Content: fmt.Sprintf("%s \"%s\" is owned by \"%s\", but the current role is \"%s\".", f.Name, f.Table, f.Value, currentRole),
					Start:   e.PosContentStart(stmt, f),
				})
			}
		}
		return advices, nil
	}
}

func currentUser(ctx context.Context, prober driver.Prober) (string, error) {
	res, err := prober.Probe(ctx, "SELECT CURRENT_USER", driver.ProbeOptions{})
	if err != nil {
		return "", err
	}
	if len(res.Rows) != 1 || len(res.Rows[0]) != 1 || res.Rows[0][0].Kind != driver.String {
		return "", errors.New("CURRENT_USER did not return one string")
	}
	return res.Rows[0][0].String, nil
}

// probeText is the statement a probe runs: the statement an EXPLAIN ANALYZE
// would run, trimmed of whitespace and semicolons.
func probeText(stmt v1review.Statement[ast.Node], node ast.Node) string {
	_, text := analysis.UnwrapExplainAnalyze(node, stmt.Text)
	return v1review.TrimmedText(text)
}

// probeEach probes the wanted statements in script order, each after the
// session settings the script made before it.
func probeEach(stmts []v1review.Statement[ast.Node], nodes []ast.Node, want []int, probe func(i int, settings []string)) {
	texts := make([]string, len(stmts))
	for i, stmt := range stmts {
		texts[i] = v1review.TrimmedText(stmt.Text)
	}
	settings := ProbeSessionSettings(nodes, texts, want)
	for i := range nodes {
		if s, ok := settings[i]; ok {
			probe(i, s)
		}
	}
}
