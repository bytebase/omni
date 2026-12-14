package parser

import (
	nodes "github.com/bytebase/omni/redshift/ast"
)

// parseCreateCastStmt parses CREATE CAST statement.
func (p *Parser) parseCreateCastStmt() (nodes.Node, error) {
	loc := p.prev.Loc // start of CREATE
	p.advance()       // consume CAST
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	srcType, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(AS); err != nil {
		return nil, err
	}
	tgtType, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	stmt := &nodes.CreateCastStmt{Sourcetype: srcType, Targettype: tgtType}

	if p.cur.Type == WITHOUT {
		p.advance()
		if _, err := p.expect(FUNCTION); err != nil {
			return nil, err
		}
		if stmt.Context, err = p.parseCastContext(); err != nil {
			return nil, err
		}
		stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
		return stmt, nil
	}
	if _, err := p.expect(WITH); err != nil {
		return nil, err
	}
	if p.cur.Type == INOUT {
		p.advance()
		if stmt.Context, err = p.parseCastContext(); err != nil {
			return nil, err
		}
		stmt.Inout = true
		stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
		return stmt, nil
	}
	if _, err := p.expect(FUNCTION); err != nil {
		return nil, err
	}
	fn, err := p.parseFunctionWithArgtypes()
	if err != nil {
		return nil, err
	}
	stmt.Func = fn
	if stmt.Context, err = p.parseCastContext(); err != nil {
		return nil, err
	}
	stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
	return stmt, nil
}

// parseCastContext parses cast_context, which ends CREATE CAST: AS starts
// nothing else there.
//
//	cast_context: AS IMPLICIT_P | AS ASSIGNMENT | /* EMPTY */
func (p *Parser) parseCastContext() (nodes.CoercionContext, error) {
	if p.cur.Type != AS {
		return nodes.COERCION_EXPLICIT, nil
	}
	p.advance() // AS
	switch p.cur.Type {
	case IMPLICIT_P:
		p.advance()
		return nodes.COERCION_IMPLICIT, nil
	case ASSIGNMENT:
		p.advance()
		return nodes.COERCION_ASSIGNMENT, nil
	}
	if p.collectMode() {
		p.addTokenCandidate(IMPLICIT_P)
		p.addTokenCandidate(ASSIGNMENT)
		return nodes.COERCION_EXPLICIT, errCollecting
	}
	return nodes.COERCION_EXPLICIT, p.syntaxErrorAtCur()
}

// parseDropCastStmt parses DROP CAST statement.
func (p *Parser) parseDropCastStmt() (nodes.Node, error) {
	p.advance() // consume CAST
	missingOk, err := p.parseIfExistsBeforeKeyword()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	srcType, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(AS); err != nil {
		return nil, err
	}
	tgtType, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	behavior := p.parseOptDropBehavior()
	return &nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_CAST),
		Objects:    &nodes.List{Items: []nodes.Node{&nodes.List{Items: []nodes.Node{srcType, tgtType}}}},
		Behavior:   behavior, Missing_ok: missingOk,
	}, nil
}
