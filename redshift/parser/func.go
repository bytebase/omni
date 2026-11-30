package parser

import (
	nodes "github.com/bytebase/omni/redshift/ast"
)

// parseFuncExprWindowless parses the function call an index, partition or
// statistics element and a FROM item take: no WITHIN GROUP, FILTER or OVER,
// and no constant or other c_expr. A col_name_keyword leads a
// func_expr_common_subexpr or, before an indirection, a func_name.
//
// Ref: gram.y func_expr_windowless, func_name
//
//	func_expr_windowless:
//	    func_application
//	    | func_expr_common_subexpr
//	    | json_aggregate_func
//	func_name:
//	    type_function_name
//	    | ColId indirection
func (p *Parser) parseFuncExprWindowless() (nodes.Node, error) {
	if p.collectMode() {
		return p.parseCExpr()
	}
	loc := p.pos()
	if !p.startsIndirectFuncName() {
		if p.isColNameKeyword() && (p.peekNext().Type != '(' || !p.isFuncExprCommonSubexprStart()) {
			p.advance()
			return nil, p.syntaxErrorAtCur()
		}
		switch {
		case p.cur.Type == JSON_OBJECTAGG:
			return p.parseJsonObjectAgg(false)
		case p.cur.Type == JSON_ARRAYAGG:
			return p.parseJsonArrayAgg(false)
		case p.isFuncExprCommonSubexprStart():
			return p.parseCExpr()
		case !p.isTypeFunctionName():
			return nil, p.syntaxErrorAtCur()
		}
	}
	name, err := p.parseFuncName()
	if err != nil {
		return nil, err
	}
	// check_func_name: an indirection in a func_name holds only names.
	for _, item := range name.Items {
		if _, ok := item.(*nodes.String); !ok {
			return nil, p.syntaxErrorAtCur()
		}
	}
	if p.cur.Type != '(' {
		return nil, p.syntaxErrorAtCur()
	}
	fc, err := p.parseFuncApplication(name, loc)
	if err != nil {
		return nil, err
	}
	setNodeLoc(fc, loc, p.prev.End)
	return fc, nil
}

// parseWindowClause parses an optional WINDOW clause in a SELECT statement.
//
// Ref: gram.y opt_window_clause / window_clause
//
//	opt_window_clause:
//	    WINDOW window_definition_list
//	    | /* EMPTY */
func (p *Parser) parseWindowClause() (*nodes.List, error) {
	if p.cur.Type != WINDOW {
		return nil, nil
	}
	p.advance() // consume WINDOW
	return p.parseWindowDefinitionList()
}

// parseWindowDefinitionList parses a comma-separated list of window definitions.
//
//	window_definition_list:
//	    window_definition
//	    | window_definition_list ',' window_definition
func (p *Parser) parseWindowDefinitionList() (*nodes.List, error) {
	first, err := p.parseWindowDefinition()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{first}
	for p.cur.Type == ',' {
		p.advance()
		wd, err := p.parseWindowDefinition()
		if err != nil {
			return nil, err
		}
		items = append(items, wd)
	}
	return &nodes.List{Items: items}, nil
}

// parseWindowDefinition parses a single named window definition.
//
//	window_definition:
//	    ColId AS window_specification
func (p *Parser) parseWindowDefinition() (*nodes.WindowDef, error) {
	loc := p.pos()
	name, err := p.parseColId()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(AS); err != nil {
		return nil, err
	}
	wsNode, err := p.parseWindowSpecification()
	if err != nil {
		return nil, err
	}
	wd := wsNode.(*nodes.WindowDef)
	wd.Name = name
	wd.Loc = nodes.Loc{Start: loc, End: p.pos()}
	return wd, nil
}
