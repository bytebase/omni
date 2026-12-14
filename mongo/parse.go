// Package mongo is what github.com/bytebase/gomongo, the client mongo/driver
// links, calls. Omni's own packages call mongo/parser.
package mongo

import (
	"github.com/bytebase/omni/mongo/ast"
	"github.com/bytebase/omni/mongo/parser"
	"github.com/bytebase/omni/review"
)

// Statement is one parsed mongosh command.
type Statement struct {
	AST   ast.Node
	Start Position
}

// Position is a 1-based line and column, the column counted in code points.
type Position struct {
	Line   int
	Column int
}

// Empty reports whether the statement has no node.
func (s *Statement) Empty() bool {
	return s.AST == nil
}

// Parse is parser.Parse with each statement's start position.
func Parse(input string) ([]Statement, error) {
	nodes, err := parser.Parse(input)
	if err != nil {
		return nil, err
	}
	text := review.Index(input)
	var statements []Statement
	for _, node := range nodes {
		line, column := text.Position(node.GetLoc().Start)
		statements = append(statements, Statement{AST: node, Start: Position{Line: line, Column: column}})
	}
	return statements, nil
}
