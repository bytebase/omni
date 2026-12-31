package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// The time travel of a table in FROM
// ---------------------------------------------------------------------------
//
//	[ CHANGES ( [ INFORMATION => { DEFAULT | APPEND_ONLY } ] ) ]
//	  [ { AT | BEFORE } ( <anchor> => <expr> ) ] [ END ( <anchor> => <expr> ) ]
//
// The pages have CHANGES need an AT or a BEFORE, END need a CHANGES, and no
// VERSION anchor. An account reads them as above.
//
//	https://docs.snowflake.com/en/sql-reference/constructs/at-before
//	https://docs.snowflake.com/en/sql-reference/constructs/changes

// parseTableTimeTravel reads the clauses above into ref. A name after the table
// such as CHANGES or AT may be its alias instead.
func (p *Parser) parseTableTimeTravel(ref *ast.TableRef) error {
	start, end := &ref.TimeTravel, &ref.TimeTravelEnd
	var err error
	if p.curIs(kwCHANGES) && !p.clauseWordIsAlias(tableAliasWords) {
		if ref.Changes, err = p.parseChanges(); err != nil {
			return err
		}
		start, end = &ref.Changes.Start, &ref.Changes.End
	}
	if (p.curIs(kwAT) || p.curIs(kwBEFORE)) && !p.clauseWordIsAlias(tableAliasWords) {
		if *start, err = p.parseTimeTravelClause(); err != nil {
			return err
		}
	}
	if p.curIs(kwEND) && p.nextIs('(') && (*start != nil || ref.Changes != nil) {
		if *end, err = p.parseTimeTravelClause(); err != nil {
			return err
		}
	}
	ref.Loc.End = p.prev.Loc.End
	if ref.Changes != nil {
		ref.Changes.Loc.End = ref.Loc.End
	}
	return nil
}

// parseChanges reads CHANGES ( [ INFORMATION => { DEFAULT | APPEND_ONLY } ] ).
func (p *Parser) parseChanges() (*ast.ChangesClause, error) {
	changes := &ast.ChangesClause{Loc: ast.Loc{Start: p.advance().Loc.Start}} // consume CHANGES
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	if p.acceptWords("INFORMATION") {
		if _, err := p.expect(tokAssoc); err != nil {
			return nil, err
		}
		switch {
		case p.acceptWords("DEFAULT"):
		case p.acceptWords("APPEND_ONLY"):
			changes.Info = ast.ChangesAppendOnly
		default:
			return nil, p.syntaxErrorAtCur()
		}
	}
	_, err := p.expect(')')
	return changes, err
}

// parseTimeTravelClause reads { AT | BEFORE | END } ( <anchor> => <expr> ). cur is
// the first word. An END, whose place tells it, has the Kind of an AT.
func (p *Parser) parseTimeTravelClause() (*ast.TimeTravelClause, error) {
	kind := p.advance() // consume AT, BEFORE or END
	clause := &ast.TimeTravelClause{Loc: ast.Loc{Start: kind.Loc.Start}}
	if kind.Type == kwBEFORE {
		clause.Kind = ast.TimeTravelBefore
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	switch {
	case p.acceptWords("TIMESTAMP"):
		clause.Anchor = ast.TimeTravelTimestamp
	case p.acceptWords("OFFSET"):
		clause.Anchor = ast.TimeTravelOffset
	case p.acceptWords("STATEMENT"):
		clause.Anchor = ast.TimeTravelStatement
	case p.acceptWords("STREAM"):
		clause.Anchor = ast.TimeTravelStream
	case p.acceptWords("VERSION"):
		clause.Anchor = ast.TimeTravelVersion
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if _, err := p.expect(tokAssoc); err != nil {
		return nil, err
	}
	var err error
	if clause.Expr, err = p.parseExpr(); err != nil {
		return nil, err
	}
	if _, err = p.expect(')'); err != nil {
		return nil, err
	}
	clause.Loc.End = p.prev.Loc.End
	return clause, nil
}
