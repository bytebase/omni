package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mssql"
	"github.com/bytebase/omni/mssql/ast"
)

// ValidateQuery reports whether a script may run in the SQL editor's
// read-only mode, and whether its statements all return data. Only SELECT
// without INTO and SET of the read-only session options are allowed; a session
// option returns no data, so it clears returnsData. DECLARE and SET @variable
// are refused, and so is a script with no statement.
func (engine) ValidateQuery(script string) (readOnly bool, returnsData bool, err error) {
	statements, err := mssql.ParseScript(script)
	if err != nil {
		return false, false, syntaxError(script, err, analysis.Position{Line: 1, Column: 1})
	}
	if len(statements) == 0 {
		return false, false, nil
	}
	returnsData = true
	for _, s := range statements {
		if s.Empty() {
			continue
		}
		if isReadOnlySelect(s.AST) {
			continue
		}
		if !isReadOnlySessionOption(s.AST) {
			return false, false, nil
		}
		returnsData = false
	}
	return true, returnsData, nil
}

// readOnlySessionOptions are the SET options a read-only request may carry: they
// write nothing and add no result set, unlike SET STATISTICS XML.
var readOnlySessionOptions = map[string]bool{
	"TRANSACTION ISOLATION LEVEL": true,
	"NOCOUNT":                     true,
}

// isReadOnlySessionOption reports whether node is a SET whose options are all
// read-only session options. One SET can name several, as in SET NOCOUNT, FMTONLY ON.
func isReadOnlySessionOption(node ast.Node) bool {
	set, ok := node.(*ast.SetOptionStmt)
	if !ok {
		return false
	}
	for _, option := range set.Options {
		if !readOnlySessionOptions[option] {
			return false
		}
	}
	return true
}

// isReadOnlySelect returns true for SELECT statements without an INTO target.
// Non-SELECT nodes and SELECT ... INTO are rejected — INTO materialises a new
// table which is a DDL-like side effect.
func isReadOnlySelect(node ast.Node) bool {
	sel, ok := node.(*ast.SelectStmt)
	if !ok {
		return false
	}
	return !HasSelectInto(sel)
}

// HasSelectInto reports whether sel (or any branch of its set operations)
// carries an INTO clause.
func HasSelectInto(sel *ast.SelectStmt) bool {
	return selectIntoTarget(sel) != nil
}
