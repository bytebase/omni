package parser

import (
	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Clauses several objects read by their documented shape share
// ---------------------------------------------------------------------------

// parseObjectStringList reads '<string>' [ , ... ], each string a nameless
// option, as a clause's list of strings is kept.
func (p *Parser) parseObjectStringList() ([]*ast.CopyOption, error) {
	var out []*ast.CopyOption
	for {
		if !p.curIs(tokString) {
			return nil, p.syntaxErrorAtCur()
		}
		lit, err := p.parseCopyLiteral()
		if err != nil {
			return nil, err
		}
		out = append(out, &ast.CopyOption{Lit: lit, Loc: lit.Loc})
		if !p.curIs(',') {
			return out, nil
		}
		p.advance() // consume ','
	}
}

// parseObjectAsString reads AS '<string>' into a clause holding the string as
// a nameless option.
func (p *Parser) parseObjectAsString(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if _, err := p.expect(kwAS); err != nil {
		return err
	}
	if !p.curIs(tokString) {
		return p.syntaxErrorAtCur()
	}
	lit, err := p.parseCopyLiteral()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "AS", start).Options = []*ast.CopyOption{{Lit: lit, Loc: lit.Loc}}
	return nil
}
