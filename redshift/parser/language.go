package parser

import (
	nodes "github.com/bytebase/omni/redshift/ast"
)

// parseHandlerName parses handler_name: name | name attrs
func (p *Parser) parseHandlerName() (*nodes.List, error) {
	name, err := p.parseName()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{&nodes.String{Str: name}}
	if p.cur.Type == '.' {
		attrs, err := p.parseAttrs()
		if err != nil {
			return nil, err
		}
		items = append(items, attrs.Items...)
	}
	return &nodes.List{Items: items}, nil
}

func (p *Parser) parseCreatePLangStmt(replace bool) (nodes.Node, error) {
	trusted := false
	if p.cur.Type == TRUSTED {
		p.advance()
		trusted = true
	}
	if p.cur.Type == PROCEDURAL {
		p.advance()
	}
	if _, err := p.expect(LANGUAGE); err != nil {
		return nil, err
	}
	name, err := p.parseName()
	if err != nil {
		return nil, err
	}
	stmt := &nodes.CreatePLangStmt{
		Replace:   replace,
		Plname:    name,
		Pltrusted: trusted,
	}
	if p.cur.Type == HANDLER {
		p.advance()
		if stmt.Plhandler, err = p.parseHandlerName(); err != nil {
			return nil, err
		}
		if p.cur.Type == INLINE_P {
			p.advance()
			if stmt.Plinline, err = p.parseHandlerName(); err != nil {
				return nil, err
			}
		}
		if p.cur.Type == VALIDATOR {
			p.advance()
			if stmt.Plvalidator, err = p.parseHandlerName(); err != nil {
				return nil, err
			}
		} else if p.cur.Type == NO {
			// opt_validator: NO starts nothing else here.
			p.advance()
			if _, err := p.expect(VALIDATOR); err != nil {
				return nil, err
			}
		}
	}
	stmt.Loc = nodes.Loc{Start: p.stmtStart, End: p.prev.End}
	return stmt, nil
}
