package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// Sequence DDL — CREATE / ALTER SEQUENCE
// ---------------------------------------------------------------------------

// parseCreateSequenceStmt parses
//
//	CREATE [ OR REPLACE | OR ALTER ] SEQUENCE [ IF NOT EXISTS ] <name>
//	  { [ WITH ] <clauses> | CLONE <source> }
//
// start is the Loc of the CREATE token and cur is SEQUENCE.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-sequence
func (p *Parser) parseCreateSequenceStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume SEQUENCE
	stmt := &ast.CreateSequenceStmt{OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if p.curIs(kwCLONE) && !orAlter {
		p.advance() // consume CLONE
		if stmt.Clone, err = p.parseObjectName(); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}
	if p.curIs(kwWITH) {
		p.advance() // consume WITH
		if !p.startsSequenceClause() {
			return nil, p.syntaxErrorAtCur()
		}
	}
	if stmt.SequenceClauses, err = p.parseSequenceClauses(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterSequenceStmt parses ALTER SEQUENCE [ IF EXISTS ] <name> <action>.
// cur is SEQUENCE.
//
//	RENAME TO <new_name>
//	[ SET ] <clauses>
//	UNSET <property> [ , ... ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-sequence
func (p *Parser) parseAlterSequenceStmt() (ast.Node, error) {
	stmt := &ast.AlterSequenceStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case p.acceptWords("RENAME", "TO"):
		stmt.Action = ast.AlterSequenceRename
		stmt.NewName, err = p.parseObjectName()
	case p.curIs(kwUNSET):
		p.advance() // consume UNSET
		stmt.Action = ast.AlterSequenceUnset
		stmt.UnsetProps, err = p.parseUnsetProperties()
	default:
		p.match(kwSET)
		if !p.startsSequenceClause() {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Action = ast.AlterSequenceSet
		stmt.SequenceClauses, err = p.parseSequenceClauses()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// startsSequenceClause reports whether cur begins one of a sequence's clauses.
func (p *Parser) startsSequenceClause() bool {
	return p.curIs(kwSTART) || p.curIs(kwINCREMENT) || p.curIs(kwORDER) || p.curIs(kwNOORDER) || p.startsProperty()
}

// parseSequenceClauses reads a sequence's clauses, which the server takes in any
// order, more than once and with a comma between any two:
//
//	START [ WITH ] [ = ] <n>
//	INCREMENT [ BY ] [ = ] <n>
//	ORDER | NOORDER
//	<property> = <value>
func (p *Parser) parseSequenceClauses() (ast.SequenceClauses, error) {
	var c ast.SequenceClauses
	for p.startsSequenceClause() {
		switch {
		case p.curIs(kwSTART):
			n, err := p.parseSequenceNumber(kwWITH)
			if err != nil {
				return c, err
			}
			c.Start = &n
		case p.curIs(kwINCREMENT):
			n, err := p.parseSequenceNumber(kwBY)
			if err != nil {
				return c, err
			}
			c.Increment = &n
		case p.curIs(kwORDER), p.curIs(kwNOORDER):
			order := p.curIs(kwORDER)
			p.advance()
			c.Order = &order
		default:
			opt, err := p.parseProperty()
			if err != nil {
				return c, err
			}
			c.Options = append(c.Options, opt)
		}
		if p.curIs(',') {
			p.advance() // consume ','
			if !p.startsSequenceClause() {
				return c, p.syntaxErrorAtCur()
			}
		}
	}
	return c, nil
}

// parseSequenceNumber reads the number of START or INCREMENT, which cur is, after
// an optional connecting word and '='.
func (p *Parser) parseSequenceNumber(connector int) (int64, error) {
	p.advance() // consume START or INCREMENT
	p.match(connector)
	p.match('=')
	_, negative := p.match('-')
	tok, err := p.expect(tokInt)
	if err != nil {
		return 0, err
	}
	if negative {
		return -tok.Ival, nil
	}
	return tok.Ival, nil
}
