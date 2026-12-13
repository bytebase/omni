package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/dynamodb/ast"
	"github.com/bytebase/omni/dynamodb/parser"
)

// ValidateQuery reports a script of DQL only as read-only and returning rows,
// and anything else it parses as neither. A syntax error's Message is the
// parser's, which names the error's byte offset.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	list, err := parser.Parse(script)
	if err != nil {
		return false, false, syntaxError(script, err, analysis.Position{Line: 1, Column: 1})
	}
	for _, item := range list.Items {
		if !isReadOnly(item) {
			return false, false, nil
		}
	}
	return true, true, nil
}

func isReadOnly(node ast.Node) bool {
	switch node.(type) {
	case *ast.SelectStmt, *ast.SetOpStmt:
		return true
	case *ast.ExprStmt:
		// An expression as a query, such as EXISTS(SELECT ...).
		return true
	case *ast.ExplainStmt:
		// EXPLAIN is always allowed regardless of the inner statement,
		// matching the legacy ANTLR validator behavior. EXPLAIN is a
		// read-only operation even when wrapping DML/DDL.
		return true
	default:
		return false
	}
}
