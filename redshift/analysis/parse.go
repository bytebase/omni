package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/parser"
)

// parseNodes parses sql into its statements' nodes.
func parseNodes(sql string) ([]ast.Node, error) {
	list, err := parser.Parse(sql)
	if err != nil {
		return nil, err
	}
	nodes := make([]ast.Node, 0, len(list.Items))
	for _, item := range list.Items {
		nodes = append(nodes, item.(*ast.RawStmt).Stmt)
	}
	return nodes, nil
}

// parseStatements parses script whole, where Engine.Parse parses each segment
// alone. A statement's text runs from the end of the one before it through its
// semicolon.
func parseStatements(script string) ([]analysis.ParsedStatement, error) {
	list, err := parser.Parse(script)
	if err != nil {
		return nil, err
	}
	var statements []analysis.ParsedStatement
	start := 0
	for _, item := range list.Items {
		raw := item.(*ast.RawStmt)
		end := raw.Loc.End
		semicolon := end
		for semicolon < len(script) && isSpace(script[semicolon]) {
			semicolon++
		}
		if semicolon < len(script) && script[semicolon] == ';' {
			end = semicolon + 1
		}
		statements = append(statements, analysis.ParsedStatement{
			Statement: analysis.Statement{Text: script[start:end], Start: start, End: end},
			Node:      raw.Stmt,
		})
		start = end
	}
	return statements, nil
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}
