package parser

import (
	nodes "github.com/bytebase/omni/redshift/ast"
)

// parseCreateRuleStmt parses a CREATE RULE statement.
// The CREATE keyword has been consumed; OR REPLACE may have been consumed.
// Current token is RULE.
//
//	RuleStmt:
//	    CREATE opt_or_replace RULE name AS
//	    ON event TO qualified_name where_clause
//	    DO opt_instead RuleActionList
func (p *Parser) parseCreateRuleStmt(replace bool, stmtLoc int) (nodes.Node, error) {
	p.advance() // consume RULE

	name, err := p.parseName()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(AS); err != nil {
		return nil, err
	}
	if _, err := p.expect(ON); err != nil {
		return nil, err
	}

	// event: SELECT | UPDATE | DELETE | INSERT
	event, err := p.parseRuleEvent()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(TO); err != nil {
		return nil, err
	}

	// qualified_name -> RangeVar
	nameStart := p.pos()
	names, err := p.parseQualifiedName()
	if err != nil {
		return nil, err
	}
	rel := makeRangeVarFromAnyName(names, nodes.Loc{Start: nameStart, End: p.prev.End})

	// where_clause (optional)
	whereClause, err := p.parseWhereClause()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(DO); err != nil {
		return nil, err
	}

	// opt_instead: INSTEAD | ALSO | /* EMPTY */
	instead := false
	if p.cur.Type == INSTEAD {
		p.advance()
		instead = true
	} else if p.cur.Type == ALSO {
		p.advance()
		instead = false
	}

	// RuleActionList: NOTHING | RuleActionStmt | '(' RuleActionMulti ')'
	actions, err := p.parseRuleActionList()
	if err != nil {
		return nil, err
	}

	return &nodes.RuleStmt{
		Replace:     replace,
		Relation:    rel,
		Rulename:    name,
		WhereClause: whereClause,
		Event:       nodes.CmdType(event),
		Instead:     instead,
		Actions:     actions,
		Loc:         nodes.Loc{Start: stmtLoc, End: p.prev.End},
	}, nil
}

// parseRuleEvent parses the event keyword for a rule.
//
//	event: SELECT | UPDATE | DELETE_P | INSERT
func (p *Parser) parseRuleEvent() (int, error) {
	switch p.cur.Type {
	case SELECT:
		p.advance()
		return int(nodes.CMD_SELECT), nil
	case UPDATE:
		p.advance()
		return int(nodes.CMD_UPDATE), nil
	case DELETE_P:
		p.advance()
		return int(nodes.CMD_DELETE), nil
	case INSERT:
		p.advance()
		return int(nodes.CMD_INSERT), nil
	}
	if p.collectMode() {
		for _, t := range []int{SELECT, UPDATE, DELETE_P, INSERT} {
			p.addTokenCandidate(t)
		}
		return 0, errCollecting
	}
	return 0, p.syntaxErrorAtCur()
}

// parseRuleActionList parses RuleActionList.
//
//	RuleActionList:
//	    NOTHING
//	    | RuleActionStmt
//	    | '(' RuleActionMulti ')'
func (p *Parser) parseRuleActionList() (*nodes.List, error) {
	if p.cur.Type == NOTHING {
		p.advance()
		return nil, nil
	}

	if p.cur.Type == '(' {
		p.advance() // consume '('
		actions, err := p.parseRuleActionMulti()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return actions, nil
	}

	// Single RuleActionStmt
	stmt, err := p.parseRuleActionStmt()
	if err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{stmt}}, nil
}

// parseRuleActionMulti parses RuleActionMulti.
//
//	RuleActionMulti:
//	    RuleActionMulti ';' RuleActionStmtOrEmpty
//	    | RuleActionStmtOrEmpty
func (p *Parser) parseRuleActionMulti() (*nodes.List, error) {
	var items []nodes.Node
	for {
		// RuleActionStmtOrEmpty: RuleActionStmt | /*EMPTY*/
		if p.cur.Type != ')' && p.cur.Type != ';' {
			stmt, err := p.parseRuleActionStmt()
			if err != nil {
				return nil, err
			}
			items = append(items, stmt)
		}
		if p.cur.Type != ';' {
			break
		}
		p.advance()
	}

	if len(items) == 0 {
		return nil, nil
	}
	return &nodes.List{Items: items}, nil
}

// parseRuleActionStmt parses a single rule action statement.
//
//	RuleActionStmt:
//	    SelectStmt | InsertStmt | UpdateStmt | DeleteStmt | NotifyStmt
func (p *Parser) parseRuleActionStmt() (nodes.Node, error) {
	if p.isSelectStart() {
		// WITH is in the SELECT FIRST set but dispatches to parseWithStmt
		// rather than parseSelectNoParens, so handle it as a sub-branch
		// inside the isSelectStart() gate.
		var stmt nodes.Node
		var err error
		if p.isWithClauseStart() {
			stmt, err = p.parseRuleActionWithStmt()
		} else {
			stmt, err = p.parseSelectNoParens()
		}
		if err == nil && stmt == nil {
			err = p.syntaxErrorAtCur()
		}
		return stmt, err
	}
	switch p.cur.Type {
	case INSERT:
		return p.parseInsertStmt(nil)
	case UPDATE:
		return p.parseUpdateStmt(nil)
	case DELETE_P:
		return p.parseDeleteStmt(nil)
	case NOTIFY:
		p.advance() // consume NOTIFY
		return p.parseNotifyStmt()
	}
	return nil, p.syntaxErrorAtCur()
}
