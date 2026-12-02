package v1review

import (
	"maps"
	"strings"

	"github.com/bytebase/omni/bigquery/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

// Engine holds BigQuery's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	byteOffsetLine := func(sql string, offset int) int32 {
		if offset <= 0 {
			return 1
		}
		if offset > len(sql) {
			offset = len(sql)
		}
		return int32(1 + strings.Count(sql[:offset], "\n"))
	}
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{Mode: v1review.PosFindingOrFirstLine, ByteOffsetLine: byteOffsetLine})

	maps.Copy(e.Rules, map[string]v1review.Rule[ast.Node]{
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE": e.SimpleStmt(
			StatementWhereRequireUpdateDelete,
			code.StatementNoWhere,
			e.FmtName("WHERE clause is required for %s statement."),
		),
	})
	return e
}
