package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/parser"
)

// ValidateQuery positions a syntax error in the script.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	list, err := parser.Parse(script)
	if err != nil {
		return false, false, syntaxError(err, script, analysis.Position{Line: 1, Column: 1})
	}
	readOnly, returnsData := ValidateQuery(list.Items)
	return readOnly, returnsData, nil
}

// ValidateQuery reports whether parsed statements may run in the SQL editor's
// read-only mode, and whether they return rows rather than only setting
// session state. Only SELECT, EXPLAIN, SHOW, DESCRIBE and a SET of the
// session's own state are allowed.
// EXPLAIN ANALYZE executes what it wraps, so it is allowed only over a read.
func ValidateQuery(nodes []ast.Node) (readOnly bool, returnsData bool) {
	hasExecute := false
	readOnly = true
	for _, node := range nodes {
		switch stmt := node.(type) {
		case *ast.SelectStmt:
			// INTO OUTFILE and INTO DUMPFILE write a file on the server, so
			// they are writes (pg refuses its own SELECT ... INTO likewise).
			// INTO <variable> returns no rows: the SET case, not a write.
			writesFile, assignsVariables := selectIntoTargets(stmt)
			if writesFile {
				return false, false
			}
			if assignsVariables {
				hasExecute = true
			}
		case *ast.ExplainStmt:
			if !explainReads(stmt) {
				readOnly = false
			}
		case *ast.ShowStmt:
			// SHOW is always allowed.
		case *ast.SetStmt, *ast.SetRoleStmt, *ast.SetResourceGroupStmt, *ast.SetTransactionStmt:
			if setsBeyondSession(stmt) {
				return false, false
			}
			hasExecute = true
		case *ast.CatalogStmt:
			if stmt.Action != "SET" {
				return false, false
			}
			hasExecute = true
		default:
			return false, false
		}
	}
	return readOnly, !hasExecute
}

// selectIntoTargets reports what a SELECT's INTO clause targets. It searches
// the whole statement rather than its root because the parser attaches INTO to
// an arm of a set operation or to a parenthesized query, not necessarily to the
// node the caller holds — the same reason pg's intoClause walks its arms.
//
// A subquery cannot carry INTO in MySQL, so reaching into the tree cannot
// over-match a legal statement; if the grammar ever allowed it, the answer here
// would be conservative rather than permissive.
func selectIntoTargets(n *ast.SelectStmt) (writesFile, assignsVariables bool) {
	ast.Inspect(n, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectStmt)
		if !ok || sel.Into == nil {
			return true
		}
		// The clause form decides, not the filename it carries: those fields
		// hold the decoded path, so "INTO OUTFILE ''" leaves both empty while
		// still being a file write.
		if len(sel.Into.Vars) > 0 {
			assignsVariables = true
		} else {
			writesFile = true
		}
		return true
	})
	return writesFile, assignsVariables
}

// explainReads reports whether an EXPLAIN is a read.
//
// A plain EXPLAIN only plans, so it reads whatever it wraps, DML included — the
// editor has always allowed that. An export is the exception: INTO OUTFILE
// under EXPLAIN is still a request to write a file on the server, and the
// editor must not label as a read what it refuses when asked directly.
// EXPLAIN ANALYZE runs what it wraps, so there the wrapped statement has to be
// a read in full.
func explainReads(explain *ast.ExplainStmt) bool {
	// EXPLAIN INTO stores the plan in the table it names.
	if explain.Into != "" {
		return false
	}
	if sel, ok := explain.Stmt.(*ast.SelectStmt); ok {
		if writesFile, _ := selectIntoTargets(sel); writesFile {
			return false
		}
	}
	if explain.Analyze {
		return explainAnalyzeReads(explain.Stmt)
	}
	return true
}

// explainAnalyzeReads reports whether EXPLAIN ANALYZE over stmt only reads.
//
// EXPLAIN ANALYZE runs the statement to report actual row counts and timings,
// so it is a read exactly when what it wraps is one: a SELECT that writes no
// file and assigns no variable. Postgres gates its own EXPLAIN ANALYZE the
// same way. Anything else is refused, which matters most for DML — EXPLAIN
// ANALYZE DELETE really deletes, and a plain EXPLAIN does not.
func explainAnalyzeReads(stmt ast.StmtNode) bool {
	sel, ok := stmt.(*ast.SelectStmt)
	if !ok {
		return false
	}
	writesFile, assignsVariables := selectIntoTargets(sel)
	return !writesFile && !assignsVariables
}

// setsBeyondSession reports whether a SET statement changes state that outlives
// or reaches past the session: a GLOBAL, PERSIST or PERSIST_ONLY variable,
// written as a scope word or an @@scope. prefix, the global transaction
// characteristics, or the resource group of other threads.
func setsBeyondSession(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.SetStmt:
		for _, a := range n.Assignments {
			if isServerScope(a.Scope) {
				return true
			}
			if a.CharsetForm || a.Column == nil {
				continue
			}
			if name, ok := strings.CutPrefix(a.Column.Column, "@@"); ok {
				if scope, _, ok := strings.Cut(name, "."); ok && isServerScope(scope) {
					return true
				}
			}
		}
	case *ast.SetTransactionStmt:
		return isServerScope(n.Scope)
	case *ast.SetResourceGroupStmt:
		return len(n.ThreadIDs) > 0
	}
	return false
}

func isServerScope(scope string) bool {
	switch strings.ToUpper(scope) {
	case "GLOBAL", "PERSIST", "PERSIST_ONLY":
		return true
	}
	return false
}
