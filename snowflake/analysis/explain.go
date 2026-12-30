package analysis

import (
	"errors"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// Explain returns the statement that plans statement: EXPLAIN USING JSON for
// the JSON format, otherwise EXPLAIN, which returns a table. An EXPLAIN is
// rebuilt around the statement it plans. A statement that does not parse returns
// the parser's error, and a result pipe is refused: an account plans its first
// statement and runs the others.
func (engine) Explain(statement string, format analysis.ExplainFormat) (string, error) {
	node, text, err := singleStatement(statement)
	if err != nil {
		return "", err
	}
	planned := text
	switch n := node.(type) {
	case *ast.ExplainStmt:
		planned = explainedText(n, text)
	case *ast.ResultScanStmt:
		return "", errors.New("EXPLAIN cannot plan a result pipe (->>): it would run the statements after the first")
	default:
	}
	if format == analysis.ExplainFormatJSON {
		return "EXPLAIN USING JSON " + planned, nil
	}
	return "EXPLAIN " + planned, nil
}

// DescribeExplain returns the output format of an EXPLAIN statement, "json"
// or "text", and whether it executes the statement it plans. Snowflake's
// EXPLAIN compiles a statement without running it, so executed is always
// false. ok is false when statement is not one EXPLAIN.
func DescribeExplain(statement string) (format string, executed bool, ok bool) {
	node, _, err := singleStatement(statement)
	if err != nil {
		return "", false, false
	}
	explain, ok := node.(*ast.ExplainStmt)
	if !ok {
		return "", false, false
	}
	if explain.Format == ast.ExplainJSON {
		return "json", false, true
	}
	// The tabular and text formats are both tables of operations.
	return "text", false, true
}

var errNoStatement = errors.New("EXPLAIN needs a statement to plan")

// singleStatement returns the one statement in text and that statement's own
// text, which its node's positions are relative to: an explain request plans
// one statement at a time.
func singleStatement(text string) (ast.Node, string, error) {
	var stmts []analysis.Statement
	for _, stmt := range splitScript(text) {
		if !stmt.Empty {
			stmts = append(stmts, stmt)
		}
	}
	if len(stmts) == 0 {
		return nil, "", errNoStatement
	}
	if len(stmts) > 1 {
		return nil, "", errors.New("EXPLAIN plans a single statement")
	}
	file, err := parser.Parse(stmts[0].Text)
	if err != nil {
		return nil, "", err
	}
	if file == nil || len(file.Stmts) == 0 {
		return nil, "", errNoStatement
	}
	return file.Stmts[0], stmts[0].Text, nil
}

// explainedText returns the text of the statement explain plans, its parentheses
// included, which no node of its query holds.
func explainedText(explain *ast.ExplainStmt, text string) string {
	lexer := parser.NewLexer(text)
	lexer.NextToken() // EXPLAIN
	planned := lexer.NextToken()
	if strings.EqualFold(text[planned.Loc.Start:planned.Loc.End], "USING") {
		lexer.NextToken() // the format
		planned = lexer.NextToken()
	}
	return text[planned.Loc.Start:explain.Loc.End]
}
