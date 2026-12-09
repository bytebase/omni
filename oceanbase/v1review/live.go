package v1review

import (
	"context"
	"fmt"

	"github.com/bytebase/omni/oceanbase/analysis"
	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

func addLive(e *v1review.Engine[ast.Node]) {
	e.AddMySQLLive(v1review.MySQLLiveRules[ast.Node]{
		Classifier:      analysis.Engine,
		DMLDryRunProbes: StatementDMLDryRunProbes,
		DMLDryRun:       StatementDMLDryRun,
	})
	e.AddLiveRules(map[string]v1review.LiveRule[ast.Node]{
		"STATEMENT_INSERT_ROW_LIMIT":     rowLimit(e, StatementInsertRowLimitProbes, StatementInsertRowLimit, code.InsertTooManyRows, "inserts"),
		"STATEMENT_AFFECTED_ROW_LIMIT":   rowLimit(e, StatementAffectedRowLimitProbes, StatementAffectedRowLimit, code.StatementAffectedRowExceedsLimit, "affected"),
		"STATEMENT_DISALLOW_OFFLINE_DDL": disallowOfflineDDL(e),
	})
}

// rowLimit estimates a statement's rows from its JSON EXPLAIN plan and quotes
// the statement as written.
func rowLimit(
	e *v1review.Engine[ast.Node],
	probes func([]ast.Node) []int,
	judge func([]ast.Node, map[int]v1review.Probe, int) []v1review.Finding,
	exceededCode code.Code,
	verb string,
) v1review.LiveRule[ast.Node] {
	return e.RowLimit(v1review.RowLimitConfig[ast.Node]{
		Probes:        probes,
		Judge:         judge,
		ExceededCode:  exceededCode,
		ExceededVerb:  verb,
		StatementText: func(stmt v1review.Statement[ast.Node], _ ast.Node) string { return stmt.Text },
		Estimate: func(ctx context.Context, live *v1review.Live, stmt v1review.Statement[ast.Node], _ ast.Node, _ []string) (v1review.Probe, error) {
			return v1review.PlanRows(ctx, live, nil, "EXPLAIN format=json "+stmt.Text, analysis.EstimateAffectedRowsFromExplainJSON)
		},
		BudgetPos: func(stmt v1review.Statement[ast.Node], node ast.Node) *v1review.Position {
			start := DMLStart(node)
			return e.PosFindingOrFirstLine(stmt, v1review.Finding{Start: start, End: start})
		},
		Pos: e.PosFindingOrFirstLine,
	})
}

// disallowOfflineDDL builds STATEMENT_DISALLOW_OFFLINE_DDL, reading each
// column's catalog extra the rule asks for; a lookup that fails leaves the
// extra unknown.
func disallowOfflineDDL(e *v1review.Engine[ast.Node]) v1review.LiveRule[ast.Node] {
	return func(ctx context.Context, in *v1review.Input[ast.Node], live *v1review.Live) ([]v1review.Advice, error) {
		lookup, err := live.RequireColumnExtra()
		if err != nil {
			return nil, err
		}
		var advices []v1review.Advice
		for i, stmt := range in.Statements {
			stmtNodes := in.Nodes[i : i+1 : i+1]
			extras := make(map[v1review.ColumnRef]string)
			for _, ref := range StatementDisallowOfflineDDLLookups(stmtNodes, in.CurrentDatabase) {
				if extra, err := lookup.ColumnExtra(ctx, ref.Database, ref.Table, ref.Column); err == nil {
					extras[ref] = extra
				}
			}
			for _, f := range StatementDisallowOfflineDDL(stmtNodes, in.CurrentDatabase, extras) {
				advices = append(advices, v1review.Advice{Code: code.StatementOfflineDDL, Content: fmt.Sprintf("%s is an offline DDL operation.", f.Name), Start: e.PosFindingOrFirstLine(stmt, f)})
			}
		}
		return advices, nil
	}
}
