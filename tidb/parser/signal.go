package parser

import (
	nodes "github.com/bytebase/omni/tidb/ast"
)

// parseGetDiagnosticsStmt parses a GET DIAGNOSTICS statement.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/get-diagnostics.html
//
//	GET [CURRENT | STACKED] DIAGNOSTICS {
//	    statement_information_item
//	    [, statement_information_item] ...
//	  | CONDITION condition_number
//	    condition_information_item
//	    [, condition_information_item] ...
//	}
//
//	statement_information_item:
//	    target = statement_information_item_name
//
//	statement_information_item_name: {
//	    NUMBER
//	  | ROW_COUNT
//	}
//
//	condition_information_item:
//	    target = condition_information_item_name
//
//	condition_information_item_name: {
//	    CLASS_ORIGIN
//	  | SUBCLASS_ORIGIN
//	  | RETURNED_SQLSTATE
//	  | MESSAGE_TEXT
//	  | MYSQL_ERRNO
//	  | CONSTRAINT_CATALOG
//	  | CONSTRAINT_SCHEMA
//	  | CONSTRAINT_NAME
//	  | CATALOG_NAME
//	  | SCHEMA_NAME
//	  | TABLE_NAME
//	  | COLUMN_NAME
//	  | CURSOR_NAME
//	}
//
//	target:
//	    user_variable | local_variable | param
func (p *Parser) parseGetDiagnosticsStmt() (*nodes.GetDiagnosticsStmt, error) {
	start := p.pos()
	p.advance() // consume GET

	stmt := &nodes.GetDiagnosticsStmt{Loc: nodes.Loc{Start: start}}

	// Optional CURRENT | STACKED
	if p.cur.Type == kwCURRENT {
		p.advance()
	} else if p.cur.Type == kwSTACKED {
		p.advance()
		stmt.Stacked = true
	}

	// DIAGNOSTICS
	if _, err := p.expect(kwDIAGNOSTICS); err != nil {
		return nil, err
	}

	// CONDITION or statement_information_item
	if p.cur.Type == kwCONDITION {
		p.advance() // consume CONDITION
		stmt.StatementInfo = false

		// condition_number
		condNum, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if !p.collectMode() && condNum == nil {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.ConditionNumber = condNum

		// condition_information_item [, condition_information_item] ...
		items, err := p.parseDiagnosticsItems()
		if err != nil {
			return nil, err
		}
		stmt.Items = items
	} else {
		// statement_information_item [, statement_information_item] ...
		stmt.StatementInfo = true
		items, err := p.parseDiagnosticsItems()
		if err != nil {
			return nil, err
		}
		stmt.Items = items
	}

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseDiagnosticsItems parses target = item_name [, target = item_name] ...
func (p *Parser) parseDiagnosticsItems() ([]*nodes.DiagnosticsItem, error) {
	var items []*nodes.DiagnosticsItem
	for {
		item, err := p.parseDiagnosticsItem()
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		if p.cur.Type != ',' {
			break
		}
		p.advance() // consume ','
	}
	return items, nil
}

// parseDiagnosticsItem parses a single diagnostics item (target = item_name).
func (p *Parser) parseDiagnosticsItem() (*nodes.DiagnosticsItem, error) {
	start := p.pos()

	// target: user_variable (@var) | local_variable (identifier) | param
	var target nodes.Node
	if p.isVariableRef() {
		t, err := p.parseVariableRef()
		if err != nil {
			return nil, err
		}
		target = t
	} else if p.isIdentToken() {
		name, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		target = &nodes.ColumnRef{
			Loc:    nodes.Loc{Start: start, End: p.prev.End},
			Column: name,
		}
	} else {
		return nil, &ParseError{
			Message:  "expected variable or identifier as diagnostics target",
			Position: p.cur.Loc,
		}
	}

	// '='
	if _, err := p.expect('='); err != nil {
		return nil, err
	}

	// item_name (identifier-like keyword: NUMBER, ROW_COUNT, MESSAGE_TEXT, etc.)
	// These are typically plain identifiers; some may overlap with keywords.
	var name string
	if p.cur.Type == tokIDENT {
		name = p.cur.Str
		p.advance()
	} else {
		// Accept any keyword token as name (e.g. NUMBER might not be a keyword)
		name = p.cur.Str
		p.advance()
	}

	return &nodes.DiagnosticsItem{
		Loc:    nodes.Loc{Start: start, End: p.prev.End},
		Target: target,
		Name:   name,
	}, nil
}
