package v1review

import (
	"github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/v1review"
)

func addLive(e *v1review.Engine[ast.Node]) {
	e.AddMySQLLive(v1review.MySQLLiveRules[ast.Node]{
		Classifier:             analysis.Engine,
		OnlineMigration:        OnlineMigration,
		InsertRowLimitProbes:   StatementInsertRowLimitProbes,
		InsertRowLimit:         StatementInsertRowLimit,
		AffectedRowLimitProbes: StatementAffectedRowLimitProbes,
		AffectedRowLimit:       StatementAffectedRowLimit,
		DMLDryRunProbes:        StatementDMLDryRunProbes,
		DMLDryRun:              StatementDMLDryRun,
	})
}
