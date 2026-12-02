package v1review

import (
	"maps"

	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

// Engine holds Redshift's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{Mode: v1review.PosContentStart})

	// V1 anchored every finding on where the splitter starts the statement,
	// which can include leading whitespace or comments before the node.
	maps.Copy(e.Rules, map[string]v1review.Rule[ast.Node]{
		"TABLE_DROP_NAMING_CONVENTION": e.NamingRule(
			TableDropNaming,
			code.TableDropNamingConventionMismatch,
			"naming_payload is required for table drop naming convention rule",
			"drop table",
			false,
			v1review.BacktickName,
			e.PosStmtStart,
		),
	})
	return e
}
