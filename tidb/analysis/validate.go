package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/parser"
)

// ValidateQuery parses each non-empty segment. A syntax error is positioned in
// the script.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	var nodes []ast.Node
	for _, segment := range splitScript(script) {
		if segment.Empty {
			continue
		}
		list, err := parser.Parse(segment.Text)
		if err != nil {
			return false, false, syntaxError(err, segment.Text, analysis.PositionAt(script, segment.Start))
		}
		nodes = append(nodes, list.Items...)
	}
	readOnly, returnsData := ValidateQuery(nodes)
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
		switch n := node.(type) {
		case *ast.SelectStmt:
			// omni folds UNION/INTERSECT/EXCEPT into SelectStmt, so this covers
			// a set operation too. INTO OUTFILE writes a file on the database
			// server, so the statement is not a read whatever the query itself
			// does — pg refuses its own SELECT ... INTO on the same grounds.
			if hasSelectInto(n) {
				return false, false
			}
		case *ast.SetStmt, *ast.SetTransactionStmt:
			// omni splits SET TRANSACTION into its own node; pingcap folded it
			// into SetStmt, which the editor allowed as a session setting that
			// requires execution. query span classifies both the same way.
			if setsBeyondSession(n) {
				return false, false
			}
			hasExecute = true
		case *ast.ShowStmt:
		case *ast.ExplainStmt:
			if !explainReads(n) {
				readOnly = false
			}
		default:
			return false, false
		}
	}
	return readOnly, !hasExecute
}

// explainReads reports whether an EXPLAIN is a read. The two EXPLAIN forms are
// decided here together so the export gate below is the only one either goes
// through: a second gate on the ANALYZE path could only drift from this one.
//
// A statement-less EXPLAIN (FOR CONNECTION / by digest) has no wrapped
// statement; the nil guard refuses it, matching the validator's default.
func explainReads(explain *ast.ExplainStmt) bool {
	if explain.Stmt == nil {
		return false
	}
	// An export is refused under either form. A plain EXPLAIN does not run it,
	// but the editor must not label as a read what it refuses when asked
	// directly.
	if hasSelectInto(explain.Stmt) {
		return false
	}
	if !explain.Analyze {
		// A plain EXPLAIN only plans, so it reads whatever it wraps, DML
		// included — the editor has always allowed that.
		return true
	}
	// EXPLAIN ANALYZE runs the statement to report actual row counts and
	// timings, so only the SELECT family is a read. Postgres gates its own
	// EXPLAIN ANALYZE the same way. The refusal matters most for DML: EXPLAIN
	// ANALYZE DELETE really deletes, and a plain EXPLAIN does not. omni folds a
	// set operation into SelectStmt, so this one case covers both.
	if _, ok := explain.Stmt.(*ast.SelectStmt); ok {
		return true
	}
	return false
}

// hasSelectInto reports whether any SELECT in node carries an INTO clause.
//
// The whole tree is searched rather than the node the caller holds, because the
// parser attaches INTO to an arm of a set operation and not to the set
// operation itself: `SELECT 1 UNION SELECT a FROM t INTO OUTFILE '/x'` carries
// the export on its second arm. The parser also accepts INTO inside a subquery
// or a CTE, so the search reaches statements whose root is an ordinary SELECT;
// refusing those is the conservative answer for a clause that writes a file on
// the server, and it is what the MySQL validator already does.
//
// Every INTO form counts, not just OUTFILE: a form a later parser accepts is
// refused by default.
func hasSelectInto(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}
		if sel, ok := n.(*ast.SelectStmt); ok && sel.Into != nil {
			found = true
			return false
		}
		return true
	})
	return found
}

// setsBeyondSession reports whether a SET statement changes state that outlives
// the session: a GLOBAL, PERSIST or PERSIST_ONLY variable, written as a scope
// word or an @@scope. prefix, or the global transaction characteristics.
func setsBeyondSession(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.SetStmt:
		for _, a := range n.Assignments {
			if isServerScope(a.Scope) {
				return true
			}
			if a.Column == nil {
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
