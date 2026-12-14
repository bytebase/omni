package parser

import (
	nodes "github.com/bytebase/omni/redshift/ast"
)

// parseCreateDomainStmt parses a CREATE DOMAIN statement.
// The CREATE keyword has already been consumed. The current token is DOMAIN.
//
//	CreateDomainStmt:
//	    CREATE DOMAIN any_name opt_as Typename opt_column_constraints
func (p *Parser) parseCreateDomainStmt(startLoc int) (nodes.Node, error) {
	p.advance() // consume DOMAIN

	domainname, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}

	// opt_as: AS | /* EMPTY */
	if p.cur.Type == AS {
		p.advance()
	}

	typname, err := p.parseTypename()
	if err != nil {
		return nil, err
	}

	constraints, err := p.parseOptColumnConstraints()
	if err != nil {
		return nil, err
	}

	return &nodes.CreateDomainStmt{
		Domainname:  domainname,
		Typname:     typname,
		Constraints: constraints,
		Loc:         nodes.Loc{Start: startLoc, End: p.prev.End},
	}, nil
}

// parseNumericOnly parses a numeric constant (integer or float, optionally signed).
//
//	NumericOnly:
//	    FCONST | '+' FCONST | '-' FCONST
//	    | SignedIconst
func (p *Parser) parseNumericOnly() nodes.Node {
	n, err := p.parseNumericOnlyRequired()
	if err != nil {
		// Callers that predate parseNumericOnlyRequired read a missing number as 0.
		return &nodes.Integer{Ival: 0}
	}
	return n
}

// parseNumericOnlyRequired parses a NumericOnly and fails where none is.
func (p *Parser) parseNumericOnlyRequired() (nodes.Node, error) {
	negative := false
	if p.cur.Type == '+' || p.cur.Type == '-' {
		negative = p.cur.Type == '-'
		p.advance()
	}
	switch p.cur.Type {
	case ICONST:
		val := p.cur.Ival
		p.advance()
		if negative {
			val = -val
		}
		return &nodes.Integer{Ival: val}, nil
	case FCONST:
		str := p.cur.Str
		p.advance()
		if negative {
			str = "-" + str
		}
		return &nodes.Float{Fval: str}, nil
	}
	return nil, p.syntaxErrorAtCur()
}
