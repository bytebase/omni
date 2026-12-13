package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift"
	"github.com/bytebase/omni/redshift/ast"
)

// ValidateQuery judges the script's statements with the package function of the
// same name, which takes them parsed.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	statements, err := redshift.Parse(script)
	if err != nil {
		return false, false, syntaxError(script, err, analysis.Position{Line: 1, Column: 1})
	}
	nodes := make([]ast.Node, 0, len(statements))
	for _, statement := range statements {
		nodes = append(nodes, statement.AST)
	}
	readOnly, returnsData := ValidateQuery(nodes)
	return readOnly, returnsData, nil
}

// ValidateQuery reports whether parsed statements may run in the SQL editor's
// read-only mode, and whether every one of them returns rows. A nil node is
// skipped, and a script holding no statement is not read-only.
//
// A SELECT that carries INTO creates a table, and a CTE that holds DML writes,
// so neither runs read-only. EXPLAIN ANALYZE runs the statement it plans, which
// is read-only only when that statement is a plain SELECT.
func ValidateQuery(nodes []ast.Node) (readOnly bool, returnsData bool) {
	seen := false
	canRunReadOnly := true
	returnsData = true
	for _, node := range nodes {
		if node == nil {
			continue
		}
		seen = true
		stmtReadOnly, stmtReturnsData := validateEditorStatement(node)
		if !stmtReadOnly {
			canRunReadOnly = false
		}
		if !stmtReturnsData {
			returnsData = false
		}
	}
	return seen && canRunReadOnly, returnsData
}

func validateEditorStatement(node ast.Node) (bool, bool) {
	switch n := node.(type) {
	case *ast.SelectStmt:
		if hasSelectIntoClause(n) || hasDMLInWithClause(n.WithClause) {
			return false, false
		}
		return true, true
	case *ast.ExplainStmt:
		if hasExplainAnalyze(n) {
			if selectStmt, ok := n.Query.(*ast.SelectStmt); ok && !hasSelectIntoClause(selectStmt) && !hasDMLInWithClause(selectStmt.WithClause) {
				return true, false
			}
			return false, false
		}
		return true, true
	case *ast.RedshiftShowStmt, *ast.RedshiftDescStmt, *ast.VariableShowStmt:
		return true, true
	case *ast.CallStmt:
		// A procedure's OUT and INOUT parameters come back as one row, and the
		// call itself is not a read-only statement.
		return false, true
	case *ast.FetchStmt:
		// FETCH reads a cursor's rows; MOVE advances it and answers nothing.
		return true, !n.Ismove
	case *ast.VariableSetStmt:
		return true, false
	default:
		return false, false
	}
}

// UntracedRows reports whether statement answers rows the analysis cannot trace
// to columns: a procedure call's OUT and INOUT parameters. A caller that masks
// columns by tracing them has no lineage for those rows, so it withholds them.
func UntracedRows(statement string) bool {
	parsed, err := redshift.Parse(statement)
	if err != nil {
		return false
	}
	for _, stmt := range parsed {
		if stmt.Empty() {
			continue
		}
		switch node := stmt.AST.(type) {
		case *ast.CallStmt:
			return true
		case *ast.FetchStmt:
			// A cursor's rows have no column lineage the statement states.
			return !node.Ismove
		}
	}
	return false
}

func hasDMLInWithClause(withClause *ast.WithClause) bool {
	if withClause == nil || withClause.Ctes == nil {
		return false
	}
	for _, item := range withClause.Ctes.Items {
		cte, ok := item.(*ast.CommonTableExpr)
		if !ok {
			continue
		}
		if hasDMLNode(cte.Ctequery) {
			return true
		}
	}
	return false
}

func hasDMLNode(node ast.Node) bool {
	hasDML := false
	ast.Inspect(node, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.MergeStmt:
			hasDML = true
			return false
		default:
			return !hasDML
		}
	})
	return hasDML
}
