// Package parser - go_batch.go implements T-SQL GO batch separator parsing.
package parser

import (
	nodes "github.com/bytebase/omni/mssql/ast"
)

// parseGoStmt parses a GO batch separator.
//
//	GO [count]
func (p *Parser) parseGoStmt() (*nodes.GoStmt, error) {
	tok := p.advance() // the lexer reads GO and its count as one token
	p.procedureBatch = false
	return &nodes.GoStmt{
		Count: int(tok.Ival),
		Loc:   nodes.Loc{Start: tok.Loc, End: tok.Loc + len(tok.Str)},
	}, nil
}
