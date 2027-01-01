package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// ValidateQuery reports whether every statement in a script may run in a
// read-only SQL editor, and whether every statement returns data. The error is
// a *analysis.SyntaxError, positioned in the script, for the first statement
// that does not parse.
//
// SELECT, set operations, SHOW, DESCRIBE, LIST, EXPLAIN, SET and UNSET are
// read-only, unless they call a procedure, which may write; SET and UNSET
// return no data. EXPLAIN is accepted whatever it plans. USE is rejected
// although QueryTypeOf calls it Select. A result pipe is read-only when all its
// statements are, and returns its last one's data. Statements that parse to
// nothing are skipped.
func (engine) ValidateQuery(script string) (readOnly bool, returnsData bool, err error) {
	returnsData = true
	for _, stmt := range splitScript(script) {
		if stmt.Empty || strings.TrimSpace(stmt.Text) == "" {
			continue
		}

		file, perr := parser.Parse(stmt.Text)
		if perr != nil {
			return false, false, syntaxError(stmt.Text, perr, analysis.PositionAt(script, stmt.Start))
		}
		if file == nil || len(file.Stmts) == 0 {
			continue
		}

		ok, isSet := classifyForEditor(file.Stmts[0])
		if !ok {
			return false, false, nil
		}
		if isSet {
			returnsData = false
		}
	}

	return true, returnsData, nil
}

// classifyForEditor returns whether a statement may run in the read-only
// editor, and whether it is a SET or UNSET (read-only, but returns no data).
func classifyForEditor(node ast.Node) (bool, bool) {
	switch n := node.(type) {
	case *ast.ResultScanStmt:
		sourceOK, _ := classifyForEditor(n.Source)
		queryOK, querySet := classifyForEditor(n.Query)
		return sourceOK && queryOK, querySet
	case *ast.UseStmt:
		return false, false
	case *ast.SetStmt, *ast.UnsetStmt:
		return QueryTypeOf(n) == analysis.Select, true
	default:
	}
	switch QueryTypeOf(node) {
	case analysis.Select, analysis.SelectInfoSchema, analysis.Explain:
		return true, false
	default:
		return false, false
	}
}
