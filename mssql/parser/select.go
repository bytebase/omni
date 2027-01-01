// Package parser - select.go implements T-SQL SELECT statement parsing.
package parser

import (
	"errors"
	"fmt"
	"math"
	"strings"

	nodes "github.com/bytebase/omni/mssql/ast"
)

// parseSelectStmt parses a SELECT statement in a nested position: a derived
// table, a scalar/EXISTS/IN/quantified subquery, a CTE body, a set-operation
// operand, or the source of an INSERT.
//
// BNF: mssql/parser/bnf/select-transact-sql.bnf
//
//	<SELECT statement> ::=
//	    [ WITH { [ XMLNAMESPACES , ] [ <common_table_expression> [ , ...n ] ] } ]
//	    <query_expression>
//	    [ ORDER BY <order_by_expression> ]
//	    [ <FOR Clause> ]
//	    [ OPTION ( <query_hint> [ , ...n ] ) ]
//
//	<query_expression> ::=
//	    { <query_specification> | ( <query_expression> ) }
//	    [  { UNION [ ALL ] | EXCEPT | INTERSECT }
//	        <query_specification> | ( <query_expression> ) [ ...n ] ]
//
//	<query_specification> ::=
//	SELECT [ ALL | DISTINCT ]
//	    [ TOP ( expression ) [ PERCENT ] [ WITH TIES ] ]
//	    <select_list>
//	    [ INTO new_table ]
//	    [ FROM { <table_source> } [ , ...n ] ]
//	    [ WHERE <search_condition> ]
//	    [ <GROUP BY> ]
//	    [ HAVING <search_condition> ]
//	    [ WINDOW windowDefinition [ , windowDefinition ]* ]
func (p *Parser) parseSelectStmt() (*nodes.SelectStmt, error) {
	// A CTE list belongs to a statement (parseWithStmt) or to one of the
	// object bodies that call parseSelectStmtWithCTE. Every other position
	// (derived table, subquery, CTE body, set-operation operand, INSERT
	// source) is a query expression, and SQL Server reports a syntax error
	// at the WITH keyword there.
	if p.cur.Type == kwWITH {
		return nil, p.unexpectedToken()
	}
	if p.cur.Type != kwSELECT {
		return nil, nil
	}
	return p.parseSelectStmtAfterWith(p.pos(), nil)
}

// parseQueryParenthesisStmt parses a statement that starts with a
// parenthesized query expression and may continue as a set operation:
// (SELECT *) and (SELECT 1) UNION (SELECT 2) are both statements SQL Server
// accepts (measured).
func (p *Parser) parseQueryParenthesisStmt() (*nodes.SelectStmt, error) {
	left, err := p.parseQueryParenthesis()
	if err != nil {
		return nil, err
	}
	if p.cur.Type == kwUNION || p.cur.Type == kwINTERSECT || p.cur.Type == kwEXCEPT {
		if left, err = p.parseSetOperation(left); err != nil {
			return nil, err
		}
	}
	// The statement's own tails follow the last parenthesis: (SELECT 1)
	// ORDER BY 1 is accepted (measured).
	if err := p.parseSelectTails(left); err != nil {
		return nil, err
	}
	return left, nil
}

// parseQueryParenthesis parses queryParenthesis (TSql160.g:17998):
// LeftParenthesis queryExpression RightParenthesis. The node is the inner
// query expression, whose Loc widens to take the parentheses in.
func (p *Parser) parseQueryParenthesis() (*nodes.SelectStmt, error) {
	loc := p.pos()
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	p.advance() // consume (
	var inner *nodes.SelectStmt
	var err error
	if p.cur.Type == '(' {
		// queryParenthesis nests, and the inner unit may start a set operation
		// of its own: ((SELECT 1) UNION SELECT 2) and ((SELECT 1)) are both
		// statements SQL Server accepts (measured).
		inner, err = p.parseQueryParenthesisStmt()
	} else {
		inner, err = p.parseSelectStmt()
	}
	if err != nil {
		return nil, err
	}
	if inner == nil {
		return nil, p.unexpectedToken()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	inner.Loc = nodes.Loc{Start: loc, End: p.prevEnd()}
	return inner, nil
}

// parseSubquerySelect parses a subquery's query expression: the body of a
// parenthesized subquery, of a derived table, or of a CTE. SQL Server holds a
// subquery's ORDER BY to TOP, OFFSET or FOR and refuses FOR BROWSE there
// (Msg 1033 and 176, the action of subquerySpecification at TSql160.g:18117),
// so the parser records how deep in subqueries it is.
func (p *Parser) parseSubquerySelect() (*nodes.SelectStmt, error) {
	p.subqueryDepth++
	defer func() { p.subqueryDepth-- }()
	return p.parseSelectStmt()
}

// parseSelectStmtWithCTE parses [ WITH <cte> [ , ...n ] ] SELECT ... for the
// object bodies whose select_statement carries its own CTE list in T-SQL:
// CREATE/ALTER VIEW, an inline table-valued function's RETURN, DECLARE
// CURSOR FOR, and the CREATE ... TABLE AS SELECT family. Statement-level
// WITH is handled by parseWithStmt, and nested query expressions must use
// parseSelectStmt, which rejects a leading WITH.
func (p *Parser) parseSelectStmtWithCTE() (*nodes.SelectStmt, error) {
	loc := p.pos()

	// WITH clause (CTE)
	var withClause *nodes.WithClause
	if p.cur.Type == kwWITH {
		var err error
		withClause, err = p.parseWithClause(false)
		if err != nil {
			return nil, err
		}
		if p.cur.Type != kwSELECT {
			// The CTE list has been consumed, so returning nil here would
			// silently drop it and leave the caller with a typed-nil
			// statement. A WITH that is not followed by SELECT is only
			// legal at statement level (WITH ... INSERT/UPDATE/DELETE/MERGE),
			// which parseWithStmt handles before ever reaching here.
			return nil, p.unexpectedToken()
		}
	}

	if p.cur.Type != kwSELECT {
		return nil, nil
	}
	return p.parseSelectStmtAfterWith(loc, withClause)
}

// parseSelectStmtAfterWith parses a SELECT statement whose optional WITH
// clause has already been consumed. loc is the start of the whole statement
// (the WITH keyword when present, otherwise SELECT). The current token must
// be SELECT.
func (p *Parser) parseSelectStmtAfterWith(loc int, withClause *nodes.WithClause) (*nodes.SelectStmt, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	// Entering a SELECT (top-level or subquery) resets the search-condition
	// depth so that the select list / scalar subexpressions are parsed as
	// scalar expressions even if we entered from an outer WHERE or HAVING.
	// The SELECT's own WHERE / HAVING / JOIN ON clauses will increment the
	// depth back for their duration.
	savedDepth := p.searchCondDepth
	p.searchCondDepth = 0
	defer func() { p.searchCondDepth = savedDepth }()

	stmt, err := p.parseSelectOperand(loc, withClause)
	if err != nil {
		return nil, err
	}

	// UNION / INTERSECT / EXCEPT
	if p.cur.Type == kwUNION || p.cur.Type == kwINTERSECT || p.cur.Type == kwEXCEPT {
		return p.parseSetOperation(stmt)
	}

	stmt.Loc.End = p.prevEnd()
	return stmt, nil
}

// parseOwnSelect parses, with parse, a SELECT that is a statement of its own.
// Only its query specifications, each operand of a set operation among them,
// take INTO, and with it IDENTITY(...): SQL Server refuses both in a subquery,
// a CTE, an INSERT's source, a view and a function's RETURN (Msg 156) and in a
// cursor (Msg 154), and takes no FOR clause beside INTO (measured,
// compat.tsv).
func (p *Parser) parseOwnSelect(parse func() (*nodes.SelectStmt, error)) (*nodes.SelectStmt, error) {
	p.ownSelect = true
	stmt, err := parse()
	p.ownSelect = false
	if err != nil || stmt == nil {
		return stmt, err
	}
	into := false
	var forClause *nodes.ForClause
	for operands := []*nodes.SelectStmt{stmt}; len(operands) > 0; {
		s := operands[len(operands)-1]
		operands = operands[:len(operands)-1]
		if s.Op != nodes.SetOpNone {
			operands = append(operands, s.Larg, s.Rarg)
		}
		into = into || s.IntoTable != nil
		if s.ForClause != nil {
			forClause = s.ForClause
		}
	}
	if !into || forClause == nil {
		return stmt, nil
	}
	code := 171
	switch forClause.Mode {
	case nodes.ForXML:
		code = 6819
	case nodes.ForJSON:
		code = 13602
	}
	return nil, p.newCodedParseError(forClause.Loc.Start, code, "a SELECT with INTO takes no FOR clause")
}

// parseSelectOperand parses one SELECT of a query expression, through its
// ORDER BY, OFFSET, FOR and OPTION clauses, and stops before a following
// UNION, INTERSECT or EXCEPT. It leaves Loc.End unset; the caller sets it
// once it knows whether a set operation follows. The current token must be
// SELECT.
func (p *Parser) parseSelectOperand(loc int, withClause *nodes.WithClause) (*nodes.SelectStmt, error) {
	ownSelect := p.ownSelect
	own := ownSelect && p.subqueryDepth == 0
	p.ownSelect = false
	defer func() { p.ownSelect = ownSelect }()
	p.advance() // consume SELECT

	// Completion: after SELECT keyword → target list candidates
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		p.addRuleCandidate("func_name")
		p.addTokenCandidate(kwDISTINCT)
		p.addTokenCandidate(kwTOP)
		p.addTokenCandidate(kwALL)
		p.addTokenCandidate('*')
		return nil, errCollecting
	}

	stmt := &nodes.SelectStmt{
		WithClause: withClause,
		Loc:        nodes.Loc{Start: loc, End: -1},
	}

	// ALL | DISTINCT
	if _, ok := p.match(kwDISTINCT); ok {
		stmt.Distinct = true
		// Completion: after DISTINCT → columnref context
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			p.addTokenCandidate('*')
			return nil, errCollecting
		}
	} else if _, ok := p.match(kwALL); ok {
		stmt.All = true
	}

	// TOP clause
	if p.cur.Type == kwTOP {
		var err error
		stmt.Top, err = p.parseTopClause(false)
		if err != nil {
			return nil, err
		}
		// Completion: after TOP N → columnref context
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			p.addTokenCandidate('*')
			return nil, errCollecting
		}
	}

	// Target list — at least one result column is required per T-SQL.
	var err error
	stmt.TargetList, err = p.parseTargetList(own)
	if err != nil {
		return nil, err
	}
	if stmt.TargetList == nil || len(stmt.TargetList.Items) == 0 {
		return nil, p.unexpectedToken()
	}

	// INTO
	if p.cur.Type == kwINTO {
		intoLoc := p.pos()
		if !own {
			return nil, p.newCodedParseError(intoLoc, 156, "INTO needs a SELECT that is a statement of its own")
		}
		if target, ok := stmt.TargetList.Items[0].(*nodes.ResTarget); ok {
			if _, ok := target.Val.(*nodes.SelectAssign); ok {
				return nil, p.newCodedParseError(intoLoc, 194, "a SELECT that assigns a variable takes no INTO")
			}
		}
		p.advance() // consume INTO
		stmt.IntoTable, err = p.parseTableRef()
		if err != nil {
			return nil, err
		}
		if stmt.IntoTable == nil {
			return nil, p.newParseError(p.cur.Loc, "expected table name after INTO")
		}
		if stmt.IntoTable.Server != "" {
			return nil, p.newCodedParseError(stmt.IntoTable.Loc.Start, 117, "INTO takes a table name of at most three parts")
		}
		if p.cur.Type == kwON {
			if stmt.IntoFilegroup, err = p.parseOnFilegroup(); err != nil {
				return nil, err
			}
		}
	}

	// FROM
	if _, ok := p.match(kwFROM); ok {
		// Completion: after FROM → table_ref context
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			return nil, errCollecting
		}
		stmt.FromClause, err = p.parseFromClause()
		if err != nil {
			return nil, err
		}
		if stmt.FromClause == nil || len(stmt.FromClause.Items) == 0 {
			return nil, p.unexpectedToken()
		}
		// Completion: after FROM clause (before WHERE/JOIN/ORDER etc.)
		if p.collectMode() {
			p.addTokenCandidate(kwWHERE)
			p.addTokenCandidate(kwJOIN)
			p.addTokenCandidate(kwINNER)
			p.addTokenCandidate(kwLEFT)
			p.addTokenCandidate(kwRIGHT)
			p.addTokenCandidate(kwCROSS)
			p.addTokenCandidate(kwFULL)
			p.addTokenCandidate(kwOUTER)
			p.addTokenCandidate(kwAPPLY)
			p.addTokenCandidate(kwORDER)
			p.addTokenCandidate(kwGROUP)
			p.addTokenCandidate(kwHAVING)
			p.addTokenCandidate(kwUNION)
			p.addTokenCandidate(kwFOR)
			p.addTokenCandidate(kwOPTION)
			p.addTokenCandidate(kwPIVOT)
			p.addTokenCandidate(kwUNPIVOT)
			return nil, errCollecting
		}
	}

	// WHERE
	if _, ok := p.match(kwWHERE); ok {
		// Completion: after WHERE → columnref context
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			return nil, errCollecting
		}
		p.enterSearchCondition()
		stmt.WhereClause, err = p.parseExpr()
		p.leaveSearchCondition()
		if err != nil {
			return nil, err
		}
		if stmt.WhereClause == nil {
			return nil, p.unexpectedToken()
		}
	}

	// GROUP BY [ALL]
	if p.cur.Type == kwGROUP {
		p.advance()
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		// Completion: after GROUP BY → columnref context
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			return nil, errCollecting
		}
		if _, ok := p.match(kwALL); ok {
			stmt.GroupByAll = true
		}
		stmt.GroupByClause, stmt.GroupByDistributedAgg, stmt.GroupByOption, err = p.parseGroupByList()
		if err != nil {
			return nil, err
		}
		if stmt.GroupByClause == nil || len(stmt.GroupByClause.Items) == 0 {
			return nil, p.unexpectedToken()
		}
		// Completion: after GROUP BY list → clause keywords
		if p.collectMode() {
			p.addTokenCandidate(kwHAVING)
			p.addTokenCandidate(kwORDER)
			p.addTokenCandidate(kwFOR)
			p.addTokenCandidate(kwOPTION)
			p.addTokenCandidate(kwUNION)
			p.addTokenCandidate(kwINTERSECT)
			p.addTokenCandidate(kwEXCEPT)
			return nil, errCollecting
		}
	}

	// HAVING
	if _, ok := p.match(kwHAVING); ok {
		// Completion: after HAVING → columnref context
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			return nil, errCollecting
		}
		p.enterSearchCondition()
		stmt.HavingClause, err = p.parseExpr()
		p.leaveSearchCondition()
		if err != nil {
			return nil, err
		}
		if stmt.HavingClause == nil {
			return nil, p.unexpectedToken()
		}
	}

	// WINDOW clause (named window definitions)
	if p.cur.Type == kwWINDOW {
		stmt.WindowClause, err = p.parseWindowClause()
		if err != nil {
			return nil, err
		}
	}

	if err := p.parseSelectTails(stmt); err != nil {
		return nil, err
	}

	// IDENTITY(...) makes a column of the table INTO creates.
	if n := identityItem(stmt); n != nil && stmt.IntoTable == nil {
		return nil, p.newCodedParseError(n.Loc.Start, 177, "IDENTITY needs an INTO clause")
	}

	return stmt, nil
}

// parseSelectTails parses what a select may end with, after its operands:
// ORDER BY, OFFSET ... FETCH, FOR XML/JSON/BROWSE and OPTION, and the checks
// the finished statement must pass. A parenthesized query expression takes
// them too: `(SELECT 1) ORDER BY 1` is accepted (measured).
func (p *Parser) parseSelectTails(stmt *nodes.SelectStmt) error {
	var err error
	// ORDER BY
	if p.cur.Type == kwORDER {
		p.advance()
		if _, err := p.expect(kwBY); err != nil {
			return err
		}
		// Completion: after ORDER BY → columnref context
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			return errCollecting
		}
		stmt.OrderByClause, err = p.parseOrderByList()
		if err != nil {
			return err
		}
		if stmt.OrderByClause == nil || len(stmt.OrderByClause.Items) == 0 {
			return p.unexpectedToken()
		}
		// Completion: after ORDER BY list → sort direction, OFFSET, etc.
		if p.collectMode() {
			p.addTokenCandidate(kwASC)
			p.addTokenCandidate(kwDESC)
			p.addTokenCandidate(kwOFFSET)
			p.addTokenCandidate(kwFOR)
			p.addTokenCandidate(kwOPTION)
			return errCollecting
		}
	}

	// OFFSET ... FETCH
	if p.cur.Type == kwOFFSET {
		p.advance()
		// Completion: after OFFSET → numeric context (no specific candidates)
		// OFFSET n { ROW | ROWS } [ FETCH { FIRST | NEXT } n { ROW | ROWS }
		// ONLY ], every word required (offsetClause, TSql160.g; the ORDER BY
		// docs page).
		stmt.OffsetClause, err = p.parseExpr()
		if err != nil {
			return err
		}
		if stmt.OffsetClause == nil {
			return p.syntaxErrorAtCur()
		}
		if _, ok := p.match(kwROWS, kwROW); !ok {
			return p.syntaxErrorAtCur()
		}
		if p.cur.Type == kwFETCH {
			fetchLoc := p.pos()
			p.advance()
			if _, ok := p.match(kwNEXT, kwFIRST); !ok {
				return p.syntaxErrorAtCur()
			}
			count, err := p.parseExpr()
			if err != nil {
				return err
			}
			if count == nil {
				return p.syntaxErrorAtCur()
			}
			if _, ok := p.match(kwROWS, kwROW); !ok {
				return p.syntaxErrorAtCur()
			}
			if _, err := p.expect(kwONLY); err != nil {
				return err
			}
			stmt.FetchClause = &nodes.FetchClause{
				Count: count,
				Loc:   nodes.Loc{Start: fetchLoc, End: p.prevEnd()},
			}
		}
	}

	// FOR XML / FOR JSON / FOR BROWSE
	if p.cur.Type == kwFOR {
		next := p.peekNext()
		if next.Type == kwXML || next.Type == kwJSON || next.Type == kwBROWSE {
			stmt.ForClause, err = p.parseForClause()
			if err != nil {
				return err
			}
		}
	}

	// Completion: after OPTION clause or FOR clause position
	// This is checked here in case we fall through without FOR/OPTION.

	// OPTION clause
	if p.cur.Type == kwOPTION {
		stmt.OptionClause, err = p.parseOptionClause()
		if err != nil {
			return err
		}
	}

	// TOP ... WITH TIES needs an ORDER BY, which SQL Server checks while
	// parsing: SELECT TOP 1 WITH TIES * is Msg 1062 (measured).
	if stmt.Top != nil && stmt.Top.WithTies && stmt.OrderByClause == nil {
		return p.newCodedParseError(stmt.Top.Loc.Start, 1062, "TOP WITH TIES needs an ORDER BY")
	}

	// A subquery's ORDER BY needs TOP, OFFSET or FOR beside it, and FOR BROWSE
	// is no subquery clause at all: SQL Server answers Msg 1033 and Msg 176
	// (measured by SELECT (SELECT * ORDER BY 1) and SELECT (SELECT * FOR
	// BROWSE)).
	if p.subqueryDepth > 0 {
		if stmt.ForClause != nil && stmt.ForClause.Mode == nodes.ForBrowse {
			return p.newCodedParseError(stmt.ForClause.Loc.Start, 176, "FOR BROWSE is not allowed in a subquery")
		}
		if stmt.OrderByClause != nil && stmt.Top == nil && stmt.ForClause == nil && stmt.OffsetClause == nil {
			return p.newCodedParseError(nodes.NodeLoc(stmt.OrderByClause.Items[0]).Start, 1033, "ORDER BY is not allowed in a subquery without TOP, OFFSET or FOR")
		}
	}

	return nil
}

// parseSetOperation parses the UNION/INTERSECT/EXCEPT chain that follows
// left. The chain nests to the right, A UNION B EXCEPT C becoming
// Union(A, Except(B, C)), and each node takes the Loc of its left operand,
// widened to the last operand once the chain ends.
// The operands are parsed in a loop rather than by recursing once per
// operator, so a long flat chain neither grows the stack nor counts toward
// the nesting limit: SQL Server 2022 accepts 50,000 UNION operands.
func (p *Parser) parseSetOperation(left *nodes.SelectStmt) (*nodes.SelectStmt, error) {
	type setOperand struct {
		op   nodes.SetOperation
		all  bool
		left *nodes.SelectStmt
	}
	var chain []setOperand
	for p.cur.Type == kwUNION || p.cur.Type == kwINTERSECT || p.cur.Type == kwEXCEPT {
		var op nodes.SetOperation
		switch p.cur.Type {
		case kwUNION:
			op = nodes.SetOpUnion
		case kwINTERSECT:
			op = nodes.SetOpIntersect
		case kwEXCEPT:
			op = nodes.SetOpExcept
		}
		p.advance()

		// Completion: after UNION/INTERSECT/EXCEPT → ALL, SELECT
		if p.collectMode() {
			p.addTokenCandidate(kwALL)
			p.addTokenCandidate(kwSELECT)
			return nil, errCollecting
		}

		all := false
		if _, ok := p.match(kwALL); ok {
			all = true
			// Completion: after UNION ALL → SELECT
			if p.collectMode() {
				p.addTokenCandidate(kwSELECT)
				return nil, errCollecting
			}
		}

		// The right operand is a query expression unit: a parenthesized query
		// expression, or SELECT. As in parseSelectStmt, a leading WITH, or
		// anything else, is an error.
		chain = append(chain, setOperand{op: op, all: all, left: left})
		var err error
		if p.cur.Type == '(' {
			left, err = p.parseQueryParenthesis()
		} else if p.cur.Type == kwSELECT {
			left, err = p.parseSelectOperand(p.pos(), nil)
		} else {
			return nil, p.unexpectedToken()
		}
		if err != nil {
			return nil, err
		}
	}
	left.Loc.End = p.prevEnd()

	result := left
	if err := p.setOperandError(left); err != nil {
		return nil, err
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if err := p.setOperandError(chain[i].left); err != nil {
			return nil, err
		}
		result = &nodes.SelectStmt{
			Op:   chain[i].op,
			All:  chain[i].all,
			Larg: chain[i].left,
			Rarg: result,
			Loc:  chain[i].left.Loc,
		}
	}
	// The statement runs to its last operand, whatever the first one's Loc
	// ends at: `(SELECT 1) UNION SELECT 2` ends at 2, not at the first `)`.
	result.Loc.End = p.prevEnd()
	return result, nil
}

// setOperandError refuses IDENTITY(...) in an operand of a set operation,
// which SQL Server takes in none (Msg 1057, measured, compat.tsv).
func (p *Parser) setOperandError(operand *nodes.SelectStmt) error {
	if n := identityItem(operand); n != nil {
		return p.newCodedParseError(n.Loc.Start, 1057, "IDENTITY cannot be used with UNION, INTERSECT or EXCEPT")
	}
	return nil
}

// parseWithClause parses WITH [XMLNAMESPACES(...),] cte_name [(col_list)] AS (select), ...
//
// BNF: mssql/parser/bnf/select-transact-sql.bnf
//
//	[ WITH { [ XMLNAMESPACES , ] [ <common_table_expression> [ , ...n ] ] } ]
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/with-common-table-expression-transact-sql
// statementLevel says whether the clause is a statement's own (a batch's
// WITH ... SELECT/INSERT/UPDATE/DELETE/MERGE) or one written inside another
// statement, as a view's body. SQL Server takes CHANGE_TRACKING_CONTEXT only
// at statement level and without a CTE list (Msg 22108, measured), so the
// nested callers refuse it.
func (p *Parser) parseWithClause(statementLevel bool) (*nodes.WithClause, error) {
	loc := p.pos()
	// Record CTE position for completion module
	if p.completing {
		p.addCTEPosition(loc)
	}
	p.advance() // consume WITH

	// Completion: after WITH → identifier context for CTE name
	if p.collectMode() {
		p.addRuleCandidate("cte_name")
		return nil, errCollecting
	}

	wc := &nodes.WithClause{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// Optional XMLNAMESPACES (...) or CHANGE_TRACKING_CONTEXT ( binary_or_variable )
	firstComma := false
	if p.cur.Type == kwXMLNAMESPACES {
		var err error
		wc.XmlNamespaces, err = p.parseXmlNamespaces()
		if err != nil {
			return nil, err
		}
		// A comma after XMLNAMESPACES separates it from the CTE list, so it
		// commits the clause to having at least one CTE.
		_, firstComma = p.match(',')
	} else if p.atChangeTrackingContext() {
		if !statementLevel {
			return nil, p.newCodedParseError(p.pos(), 22108, "CHANGE_TRACKING_CONTEXT cannot be used with a SELECT statement")
		}
		var err error
		wc.CTContext, err = p.parseChangeTrackingContext()
		if err != nil {
			return nil, err
		}
		_, firstComma = p.match(',')
	}

	// CTE list terminator is multi-token (SELECT / INSERT / UPDATE / DELETE /
	// MERGE); parseCTE returns nil when the current token does not start a CTE
	// name, which lets us break the loop cleanly at non-SELECT DML statements.
	// parseCommaList's single-terminator contract does not fit here.
	var ctes []nodes.Node
	for !p.atWithClauseEnd() {
		cte, err := p.parseCTE()
		if err != nil {
			return nil, err
		}
		if cte == nil {
			break
		}
		ctes = append(ctes, cte)
		if _, ok := p.match(','); !ok {
			break
		}
		// Reject trailing comma: after consuming ',', we must have another CTE
		// before a terminator.
		if p.atWithClauseEnd() {
			return nil, p.unexpectedToken()
		}
	}
	// WITH must introduce something: a CTE list, or XMLNAMESPACES on its own.
	// Otherwise "WITH SELECT 1" / "WITH INSERT ..." would parse as a statement
	// carrying an empty clause, and "WITH XMLNAMESPACES (...), INSERT ..."
	// would parse with a dangling comma.
	if len(ctes) == 0 && (firstComma || (wc.XmlNamespaces == nil && wc.CTContext == nil)) {
		return nil, p.unexpectedToken()
	}
	if wc.CTContext != nil && len(ctes) > 0 {
		return nil, p.newCodedParseError(nodes.NodeLoc(wc.CTContext).Start, 22108, "CHANGE_TRACKING_CONTEXT cannot be used with a SELECT statement")
	}
	wc.CTEs = &nodes.List{Items: ctes}
	wc.Loc.End = p.prevEnd()
	return wc, nil
}

// atChangeTrackingContext reports whether the WITH clause opens with
// CHANGE_TRACKING_CONTEXT. ScriptDOM's keyword tables hold no such word: its
// grammar reads the text with a predicate, `{NextTokenMatches(
// CodeGenerationSupporter.ChangeTrackingContext)}?` (TSql160.g:21536,
// ctContext), so the word stays an identifier and is compared by its text
// here, as CLONE and OF are in parseCreateTableCloneStmt.
func (p *Parser) atChangeTrackingContext() bool {
	return p.withWordIs("CHANGE_TRACKING_CONTEXT")
}

// withWordIs reports whether the current token is the WITH-clause word `word`
// (upper case): its keyword token when the lexer has one, else an
// undelimited identifier with that text, as tableWordIs and indexWordIs do.
func (p *Parser) withWordIs(word string) bool {
	if kw := lookupKeyword(word); kw != tokIDENT {
		return p.cur.Type == kw
	}
	return p.cur.Type == tokIDENT && !p.isDelimited(p.cur) && strings.ToUpper(p.cur.Str) == word
}

// parseChangeTrackingContext parses ctContext (TSql160.g:21536):
//
//	CHANGE_TRACKING_CONTEXT ( binary_or_variable )
//
// The argument is a binary constant or a variable, and SQL Server takes
// nothing else there.
func (p *Parser) parseChangeTrackingContext() (nodes.ExprNode, error) {
	p.advance() // consume CHANGE_TRACKING_CONTEXT
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var value nodes.ExprNode
	switch {
	case p.cur.Type == tokVARIABLE || p.cur.Type == tokSYSVARIABLE:
		v, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		if v == nil {
			return nil, p.syntaxErrorAtCur()
		}
		value = v
	case (p.cur.Type == tokICONST || p.cur.Type == tokFCONST) && procIsBinary(p.cur):
		// A binary constant of more than 64 bits is a tokFCONST, since it does
		// not fit an int64, and SQL Server takes it here as it takes 0x00
		// (measured): its text is the value.
		tok := p.advance()
		if tok.Type == tokICONST {
			value = &nodes.Literal{Type: nodes.LitInteger, Ival: tok.Ival, Str: tok.Str, Loc: nodes.Loc{Start: tok.Loc, End: p.prevEnd()}}
		} else {
			value = &nodes.Literal{Type: nodes.LitFloat, Str: tok.Str, Loc: nodes.Loc{Start: tok.Loc, End: p.prevEnd()}}
		}
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return value, nil
}

// atWithClauseEnd reports whether the current token ends a CTE list: the
// statement the CTEs belong to (SELECT / INSERT / UPDATE / DELETE / MERGE),
// or end of input.
func (p *Parser) atWithClauseEnd() bool {
	switch p.cur.Type {
	case kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwMERGE, tokEOF, ';':
		return true
	}
	return false
}

// parseXmlNamespaces parses XMLNAMESPACES ( namespace_decl [, ...n] ).
//
//	XMLNAMESPACES ( uri AS prefix [, ...n] | DEFAULT uri [, ...n] )
//
// xmlNamespacesElement (TSql160.g:17727): DEFAULT and a string, or a string,
// AS and a prefix, each part required. SQL Server refuses a prefix, or
// DEFAULT, declared twice (Msg 6869).
func (p *Parser) parseXmlNamespaces() (*nodes.List, error) {
	p.advance() // consume XMLNAMESPACES
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	decls, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
		loc := p.pos()
		decl := &nodes.XmlNamespaceDecl{Loc: nodes.Loc{Start: loc, End: -1}}
		key := ""
		if _, ok := p.match(kwDEFAULT); ok {
			decl.IsDefault = true
			if p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST {
				return nil, p.syntaxErrorAtCur()
			}
			decl.URI = p.cur.Str
			p.advance()
		} else {
			if p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST {
				return nil, p.syntaxErrorAtCur()
			}
			decl.URI = p.cur.Str
			p.advance()
			if _, err := p.expect(kwAS); err != nil {
				return nil, err
			}
			name, ok := p.parseIdentifier()
			if !ok {
				return nil, p.syntaxErrorAtCur()
			}
			decl.Prefix = name
			key = "prefix " + name
		}
		if seen[key] {
			return nil, p.newParseError(loc, "namespace prefix declared twice in XMLNAMESPACES")
		}
		seen[key] = true
		decl.Loc.End = p.prevEnd()
		return decl, nil
	})
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	if len(decls) == 0 {
		return nil, nil
	}
	return &nodes.List{Items: decls}, nil
}

// parseCTE parses a single CTE: name [(columns)] AS (query).
func (p *Parser) parseCTE() (*nodes.CommonTableExpr, error) {
	loc := p.pos()
	name, ok := p.parseIdentifier()
	if !ok {
		return nil, nil
	}

	cte := &nodes.CommonTableExpr{
		Name: name,
		Loc:  nodes.Loc{Start: loc, End: -1},
	}

	// Optional column list
	if p.cur.Type == '(' {
		p.advance()
		// Completion: WITH cte (|) → identifier context for column names
		if p.collectMode() {
			p.addRuleCandidate("cte_column_name")
			return nil, errCollecting
		}
		cols, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
			colName, ok := p.parseIdentifier()
			if !ok {
				return nil, p.unexpectedToken()
			}
			return &nodes.String{Str: colName}, nil
		})
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		cte.Columns = &nodes.List{Items: cols}
	}

	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Completion: WITH cte AS (|) → SELECT keyword
	if p.collectMode() {
		p.addTokenCandidate(kwSELECT)
		return nil, errCollecting
	}

	var err error
	cte.Query, err = p.parseSubquerySelect()
	if err != nil {
		return nil, err
	}
	if cte.Query == nil {
		return nil, p.unexpectedToken()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	cte.Loc.End = p.prevEnd()
	return cte, nil
}

// parseTopClause parses TOP (expr) [PERCENT] [WITH TIES]. A SELECT may leave the
// parentheses out before a constant; INSERT, UPDATE, DELETE and MERGE, which
// dml says it is, may not, and take no WITH TIES (dmlTopRowFilter, TSql170.g).
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/top-transact-sql
func (p *Parser) parseTopClause(dml bool) (*nodes.TopClause, error) {
	loc := p.pos()
	p.advance() // consume TOP
	if dml && p.cur.Type != '(' && !p.collectMode() {
		return nil, p.syntaxErrorAtCur()
	}

	// Completion: after TOP → numeric context (no specific rule candidates)
	// Just return without candidates since this is a numeric context.

	tc := &nodes.TopClause{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// TOP (expr) or TOP and a number: TOP @n is Msg 102 (measured, compat.tsv).
	var err error
	if p.cur.Type == '(' {
		p.advance()
		tc.Count, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
		if tc.Count == nil {
			return nil, p.unexpectedToken()
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	} else {
		if p.cur.Type != tokICONST && p.cur.Type != tokFCONST && !p.collectMode() {
			return nil, p.unexpectedToken()
		}
		tc.Count, err = p.parsePrimary()
		if err != nil {
			return nil, err
		}
		if tc.Count == nil {
			return nil, p.unexpectedToken()
		}
	}

	// PERCENT
	if _, ok := p.match(kwPERCENT); ok {
		tc.Percent = true
	}

	// WITH TIES
	if p.cur.Type == kwWITH && !dml {
		next := p.peekNext()
		if next.Type == kwTIES {
			p.advance() // consume WITH
			p.advance() // consume TIES
			tc.WithTies = true
		}
	}

	tc.Loc.End = p.prevEnd()
	return tc, nil
}

// parseTargetList parses a comma-separated list of result columns.
//
// A list that assigns a variable assigns in every item: SELECT a, @c = 1 and
// SELECT @c += 1, 2 are Msg 141 (measured, compat.tsv).
//
// identity says whether an item may be IDENTITY(...).
func (p *Parser) parseTargetList(identity bool) (*nodes.List, error) {
	var targets []nodes.Node
	assigns, others := 0, 0
	for {
		// Completion: at start of each target list item → columnref, func_name
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			p.addTokenCandidate('*')
			return nil, errCollecting
		}
		targetLoc := p.pos()

		// T-SQL `column_alias = expression` and `@var = expression` forms.
		// Disambiguated by 2-token lookahead: { ident | @var } followed by '='
		// at the head of a select list item can only be the assignment form
		// (a bare expression that starts with `ident =` would be a top-level
		// comparison, which is not a valid select-list element shape).
		// selectSetVariable takes a compound operator too
		// (assignmentWithOptOp, TSql160.g:18500): SELECT @c += N'x' parses
		// (measured, compat.tsv).
		op := compoundAssignOp(p.peekNext().Type)
		if p.peekNext().Type == '=' || op != "" && p.cur.Type == tokVARIABLE {
			if p.cur.Type == tokVARIABLE {
				name := p.cur.Str
				p.advance() // consume @var
				p.advance() // consume = or the compound operator
				rhs, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				// selectSetVariable's expression is required: SELECT @a = is
				// Msg 102 (measured).
				if rhs == nil {
					return nil, p.syntaxErrorAtCur()
				}
				assign := &nodes.SelectAssign{
					Variable: name,
					Operator: op,
					Value:    rhs,
					Loc:      nodes.Loc{Start: targetLoc, End: p.prevEnd()},
				}
				targets = append(targets, &nodes.ResTarget{
					Val: assign,
					Loc: nodes.Loc{Start: targetLoc, End: p.prevEnd()},
				})
				assigns++
				if _, ok := p.match(','); !ok {
					break
				}
				continue
			}
			if p.isIdentLike() || p.cur.Type == tokSCONST || p.cur.Type == tokNSCONST {
				// 'alias' = expression takes a string as the alias
				// (selectColumnOrVariable, TSql160.g).
				aliasLoc := p.pos()
				alias, err := p.takeColumnAlias()
				if err != nil {
					return nil, err
				}
				p.advance() // consume =
				rhs, err := p.parseSelectItemExpr(identity)
				if err != nil {
					return nil, err
				}
				if rhs == nil {
					return nil, p.syntaxErrorAtCur()
				}
				targets = append(targets, &nodes.ResTarget{
					Name: alias,
					Val:  rhs,
					Loc:  nodes.Loc{Start: targetLoc, End: p.prevEnd()},
				})
				others++
				if p.completing {
					p.addSelectAliasPosition(aliasLoc)
				}
				if _, ok := p.match(','); !ok {
					break
				}
				continue
			}
		}

		expr, err := p.parseSelectItemExpr(identity)
		if err != nil {
			return nil, err
		}
		if expr == nil {
			if len(targets) > 0 {
				// Just consumed ',' with no expr to follow — trailing comma.
				return nil, p.unexpectedToken()
			}
			break
		}
		target := &nodes.ResTarget{
			Val: expr,
			Loc: nodes.Loc{Start: targetLoc, End: -1},
		}
		// Check for alias: AS name or just name (but not keywords that start clauses).
		// Reserved keywords (CoreKeyword) cannot be unquoted aliases per T-SQL —
		// writing `SELECT x AS FROM` requires `AS [FROM]` which the lexer emits
		// as tokIDENT and thus already passes isIdentLike.
		// A column alias may be a string, with or without AS (SQL Server takes
		// SELECT 1 'a' and SELECT 1 AS N'a'); AS needs an alias, and * takes
		// none (Msg 102).
		_, star := expr.(*nodes.StarExpr)
		if _, ok := p.match(kwAS); ok {
			if star || (!p.isIdentLike() && p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST) {
				return nil, p.syntaxErrorAtCur()
			}
			aliasLoc := p.pos()
			if target.Name, err = p.takeColumnAlias(); err != nil {
				return nil, err
			}
			if p.completing {
				p.addSelectAliasPosition(aliasLoc)
			}
		} else if star {
			// no alias
		} else if p.cur.Type == tokSCONST || p.cur.Type == tokNSCONST {
			if target.Name, err = p.takeColumnAlias(); err != nil {
				return nil, err
			}
		} else if p.isIdentLike() {
			aliasLoc := p.pos()
			if target.Name, err = p.takeColumnAlias(); err != nil {
				return nil, err
			}
			if p.completing {
				p.addSelectAliasPosition(aliasLoc)
			}
		}
		// IDENTITY(...) names the column it makes (Msg 156, measured), and
		// nothing beside it, + 1 or COLLATE, is part of the item.
		if _, ok := expr.(*nodes.IdentityExpr); ok && target.Name == "" {
			return nil, p.syntaxErrorAtCur()
		}
		target.Loc.End = p.prevEnd()
		targets = append(targets, target)
		others++
		if _, ok := p.match(','); !ok {
			break
		}
		// Completion: after comma in target list → columnref, func_name
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			p.addTokenCandidate('*')
			return nil, errCollecting
		}
	}
	if assigns > 0 && others > 0 {
		return nil, p.newParseError(nodes.NodeLoc(targets[len(targets)-1]).Start, "a SELECT statement that assigns a value to a variable must not be combined with data-retrieval operations")
	}
	return &nodes.List{Items: targets}, nil
}

// takeColumnAlias consumes the current token, a select-list item's alias. SQL
// Server refuses an empty one, a string or a bracketed name, as it parses (Msg
// 1038, measured, compat.tsv).
func (p *Parser) takeColumnAlias() (string, error) {
	if p.cur.Str == "" {
		return "", p.newCodedParseError(p.pos(), 1038, "a column alias is empty")
	}
	return p.advance().Str, nil
}

// parseSelectItemExpr parses the expression of a select-list item, which with
// identity may be IDENTITY(...) and is then nothing more: no operator, method
// or COLLATE follows it (selectColumnExpression, TSql160.g:18455).
func (p *Parser) parseSelectItemExpr(identity bool) (nodes.ExprNode, error) {
	if identity && p.cur.Type == kwIDENTITY {
		return p.parseIdentityExpr()
	}
	return p.parseExpr()
}

// parseIdentityExpr parses IDENTITY ( type [ , seed , increment ] )
// (identityFunction, TSql160.g:18463). The type is one identifier, with
// numbers after it: SQL Server refuses dbo.b, DOUBLE PRECISION, CHAR VARYING,
// XML(b) and VARCHAR(MAX) (measured, compat.tsv).
func (p *Parser) parseIdentityExpr() (nodes.ExprNode, error) {
	n := &nodes.IdentityExpr{Loc: nodes.Loc{Start: p.pos(), End: -1}}
	p.advance() // consume IDENTITY
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	if p.collectMode() {
		p.addRuleCandidate("type_name")
		return nil, errCollecting
	}
	if !p.isIdentLike() {
		return nil, p.syntaxErrorAtCur()
	}
	n.DataType = &nodes.DataType{Name: p.cur.Str, Loc: nodes.Loc{Start: p.pos(), End: -1}}
	p.advance() // consume the type's name
	var err error
	if p.cur.Type == '(' {
		p.advance()
		if n.DataType.Length, err = p.parseTypeParameter(); err != nil {
			return nil, err
		}
		if _, ok := p.match(','); ok {
			n.DataType.Precision, n.DataType.Length = n.DataType.Length, nil
			if n.DataType.Scale, err = p.parseTypeParameter(); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}
	n.DataType.Loc.End = p.prevEnd()
	if precision, ok := n.DataType.Precision.(*nodes.Literal); ok && n.DataType.Scale.(*nodes.Literal).Ival > precision.Ival {
		return nil, p.newCodedParseError(n.DataType.Loc.Start, 183, "the scale must be within the range 0 to the precision")
	}
	if _, ok := p.match(','); ok {
		if n.Seed, err = p.sequenceParseNumber(); err != nil {
			return nil, err
		}
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		if n.Increment, err = p.sequenceParseNumber(); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	n.Loc.End = p.prevEnd()
	return n, nil
}

// identityItem is the first IDENTITY(...) of a SELECT's select list, or nil.
func identityItem(stmt *nodes.SelectStmt) *nodes.IdentityExpr {
	if stmt.TargetList == nil {
		return nil
	}
	for _, item := range stmt.TargetList.Items {
		if target, ok := item.(*nodes.ResTarget); ok {
			if n, ok := target.Val.(*nodes.IdentityExpr); ok {
				return n
			}
		}
	}
	return nil
}

// parseFromClause parses a FROM clause table source list.
func (p *Parser) parseFromClause() (*nodes.List, error) {
	var sources []nodes.Node
	for {
		source, err := p.parseTableSource()
		if err != nil {
			return nil, err
		}
		if source == nil {
			// A comma in the FROM list promises another table source;
			// FROM t, and FROM t, WHERE ... are errors.
			if len(sources) > 0 {
				return nil, p.unexpectedToken()
			}
			break
		}
		sources = append(sources, source)
		if _, ok := p.match(','); !ok {
			break
		}
		// Completion: after comma in FROM list → table_ref
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			return nil, errCollecting
		}
	}
	return &nodes.List{Items: sources}, nil
}

// parseTableSource parses a single table source (table, subquery, join).
//
// BNF: https://learn.microsoft.com/en-us/sql/t-sql/queries/from-transact-sql
//
//	<joined_table> ::=
//	{
//	    <table_source> <join_type> <table_source> ON <search_condition>
//	    | <table_source> CROSS JOIN <table_source>
//	    | left_table_source { CROSS | OUTER } APPLY right_table_source
//	    | [ ( ] <joined_table> [ ) ]
//	}
//
// The right operand of a qualified join (INNER, LEFT, RIGHT, FULL) is a
// whole table source with joins of its own, so t JOIN t1 JOIN t2 ON c1 ON c2
// is t JOIN (t1 JOIN t2 ON c1) ON c2, and its ON is required. The right
// operand of CROSS JOIN and APPLY is a single table source. ScriptDOM's
// qualifiedJoin and unqualifiedJoin (bnf/TSql170.g) encode the same split.
//
// PIVOT and UNPIVOT follow a table source the way a join does and wrap
// everything to their left: t JOIN t1 ON c PIVOT (...) p pivots the join, and
// so does t CROSS JOIN t1 PIVOT (...) p, where SQL Server cannot bind t's
// columns outside p. ScriptDOM's selectTableReferenceAdditionalElement lists
// them beside joinElement.
func (p *Parser) parseTableSource() (nodes.TableExpr, error) {
	return p.parseTableSourceJoins(false)
}

// parseTableSourceJoins parses a primary table source and the joins, PIVOTs,
// and UNPIVOTs that follow it. onPending is true for the right operand of a
// qualified join, whose ON clause comes after the joins parsed here.
func (p *Parser) parseTableSourceJoins(onPending bool) (nodes.TableExpr, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	left, err := p.parsePrimaryTableSource()
	if err != nil {
		return nil, err
	}
	if left == nil {
		return nil, nil
	}

	// Completion: after primary table source → JOIN keyword candidates
	if p.collectMode() {
		return nil, p.collectAfterTableSource(onPending)
	}

	// Parse joins, PIVOT, and UNPIVOT
	for {
		if p.cur.Type == kwPIVOT || p.cur.Type == kwUNPIVOT {
			left, err = p.parsePivotUnpivot(left)
			if err != nil {
				return nil, err
			}
			// Completion: after PIVOT or UNPIVOT → JOIN keyword candidates
			if p.collectMode() {
				return nil, p.collectAfterTableSource(onPending)
			}
			continue
		}

		joinLoc := p.pos()
		jt, hint, ok, err := p.matchJoinType()
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		// Completion: after JOIN keyword → table_ref
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			return nil, errCollecting
		}
		qualified := jt != nodes.JoinCross && jt != nodes.JoinCrossApply && jt != nodes.JoinOuterApply
		var right nodes.TableExpr
		if qualified {
			right, err = p.parseTableSourceJoins(true)
		} else {
			right, err = p.parsePrimaryTableSource()
		}
		if err != nil {
			return nil, err
		}
		if right == nil {
			return nil, p.unexpectedToken()
		}
		start := nodes.NodeLoc(left).Start
		if start < 0 {
			start = joinLoc
		}
		join := &nodes.JoinClause{
			Type:  jt,
			Hint:  hint,
			Left:  left,
			Right: right,
			Loc:   nodes.Loc{Start: start, End: -1},
		}
		if qualified {
			if _, err := p.expect(kwON); err != nil {
				return nil, err
			}
			// Completion: after ON → columnref
			if p.collectMode() {
				p.addRuleCandidate("columnref")
				p.addRuleCandidate("func_name")
				return nil, errCollecting
			}
			p.enterSearchCondition()
			join.Condition, err = p.parseExpr()
			p.leaveSearchCondition()
			if err != nil {
				return nil, err
			}
			if join.Condition == nil {
				return nil, p.unexpectedToken()
			}
		}
		join.Loc.End = p.prevEnd()
		left = join
	}

	return left, nil
}

// collectAfterTableSource adds the completion candidates that may follow a
// table source in FROM and returns errCollecting. onPending adds the ON that
// the enclosing qualified join still owes.
func (p *Parser) collectAfterTableSource(onPending bool) error {
	if onPending {
		p.addTokenCandidate(kwON)
	}
	p.addTokenCandidate(kwJOIN)
	p.addTokenCandidate(kwINNER)
	p.addTokenCandidate(kwLEFT)
	p.addTokenCandidate(kwRIGHT)
	p.addTokenCandidate(kwCROSS)
	p.addTokenCandidate(kwFULL)
	p.addTokenCandidate(kwOUTER)
	p.addTokenCandidate(kwWHERE)
	p.addTokenCandidate(kwORDER)
	p.addTokenCandidate(kwGROUP)
	p.addTokenCandidate(kwHAVING)
	p.addTokenCandidate(kwUNION)
	p.addTokenCandidate(kwFOR)
	p.addTokenCandidate(kwOPTION)
	p.addTokenCandidate(kwAPPLY)
	return errCollecting
}

// parseParenthesizedJoin parses a joined table in parentheses. The current
// token is '(' and the token after it does not begin a query expression.
//
//	[ ( ] <joined_table> [ ) ]
//
// The content must hold at least one join: SQL Server rejects FROM (t1) and
// (SELECT 1) s in parentheses without a join, and an alias after the closing
// parenthesis. ScriptDOM's joinParenthesis and joinTableReference
// (bnf/TSql170.g) encode the same rule. The content must also end with a
// join: SQL Server rejects (t1 JOIN t2 ON c PIVOT (...) p), where the PIVOT
// wraps the join, but accepts a PIVOT that another join follows. ScriptDOM
// allows no PIVOT there at all, which is narrower than SQL Server. The
// JoinClause returned spans the parentheses.
func (p *Parser) parseParenthesizedJoin() (nodes.TableExpr, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	loc := p.pos()
	p.advance() // consume '('

	// Completion: after '(' in FROM → a derived table or a joined table
	if p.collectMode() {
		p.addTokenCandidate(kwSELECT)
		p.addTokenCandidate(kwVALUES)
		p.addRuleCandidate("table_ref")
		return nil, errCollecting
	}

	inner, err := p.parseTableSource()
	if err != nil {
		return nil, err
	}
	join, ok := inner.(*nodes.JoinClause)
	if !ok {
		return nil, p.unexpectedToken()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	join.Loc = nodes.Loc{Start: loc, End: p.prevEnd()}
	return join, nil
}

// parsePrimaryTableSource parses a base table, subquery, or function call as table source.
func (p *Parser) parsePrimaryTableSource() (nodes.TableExpr, error) {
	// Completion: at start of primary table source → table_ref
	if p.collectMode() {
		p.addRuleCandidate("table_ref")
		return nil, errCollecting
	}

	// Parenthesised derived table: (SELECT ...) or (VALUES ...). A derived
	// table's query expression starts with SELECT, and WITH is rejected by
	// parseSelectStmt; any other token after '(' starts a joined table.
	if p.cur.Type == '(' {
		if next := p.peekNext().Type; next != kwSELECT && next != kwVALUES && next != kwWITH {
			return p.parseParenthesizedJoin()
		}
		loc := p.pos()
		p.advance()

		var inner nodes.TableExpr
		if p.cur.Type == kwVALUES {
			vc, err := p.parseValuesClause()
			if err != nil {
				return nil, err
			}
			inner = vc
		} else {
			sub, err := p.parseSubquerySelect()
			if err != nil {
				return nil, err
			}
			if sub == nil {
				return nil, p.unexpectedToken()
			}
			inner = &nodes.SubqueryExpr{
				Query: sub,
				Loc:   nodes.Loc{Start: loc, End: -1},
			}
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}

		// FOR PATH precedes the alias of a derived table
		// (derivedTable, bnf/TSql170.g). SQL Server requires the alias:
		// FROM (SELECT 1) is an error, and FROM (SELECT 1) d is not.
		forPath, err := p.parseForPath()
		if err != nil {
			return nil, err
		}

		// Alias [ ( col1, col2, ... ) ]
		alias, cols, err := p.parseAliasAndOptionalColumnList()
		if err != nil {
			return nil, err
		}
		if alias == "" {
			return nil, p.newParseError(loc, "a derived table requires an alias")
		}
		return &nodes.AliasedTableRef{
			Table:   inner,
			Alias:   alias,
			Columns: cols,
			ForPath: forPath,
			Loc:     nodes.Loc{Start: loc, End: p.prevEnd()},
		}, nil
	}

	// Rowset functions: OPENROWSET, OPENQUERY, OPENJSON, OPENDATASOURCE, OPENXML
	if p.cur.Type == kwOPENROWSET || p.cur.Type == kwOPENQUERY || p.cur.Type == kwOPENJSON ||
		p.cur.Type == kwOPENDATASOURCE || p.cur.Type == kwOPENXML {
		return p.parseRowsetFunction()
	}

	// Full-text rowset functions: CONTAINSTABLE, FREETEXTTABLE
	if p.cur.Type == kwCONTAINSTABLE || p.cur.Type == kwFREETEXTTABLE {
		return p.parseFullTextTableRef()
	}

	// Semantic table functions: SEMANTICKEYPHRASETABLE,
	// SEMANTICSIMILARITYTABLE, SEMANTICSIMILARITYDETAILSTABLE
	if p.cur.Type == kwSEMANTICKEYPHRASETABLE ||
		p.cur.Type == kwSEMANTICSIMILARITYTABLE ||
		p.cur.Type == kwSEMANTICSIMILARITYDETAILSTABLE {
		return p.parseSemanticTableRef()
	}

	// T-SQL table variable: @t [alias] or @t.Method(args) [alias (cols)]
	if p.cur.Type == tokVARIABLE {
		return p.parseVariableTableSource()
	}

	// PREDICT ( MODEL = ..., DATA = ... ) WITH ( ... ) [ [AS] alias ]
	if p.predictAhead() {
		return p.parsePredictTableRef()
	}

	// Table reference
	ref, err := p.parseTableRef()
	if err != nil {
		return nil, err
	}
	if ref == nil {
		return nil, nil
	}

	// Check for legacy table hint syntax: table (hint) without WITH.
	// This must be checked before function call parsing because both start with '('.
	// Save parser state to allow fallback to function call parsing if not a valid hint.
	if p.cur.Type == '(' {
		savedLexerPos := p.lexer.pos
		savedCur := p.cur
		savedPrev := p.prev
		savedNextBuf := p.nextBuf
		savedHasNext := p.hasNext
		savedCollecting := p.collecting

		hints, err := p.parseOldStyleTableHint()
		if err == nil {
			// Valid legacy table hint parsed successfully.
			ref.Hints = hints
			ref.Loc.End = p.prevEnd()
		} else {
			// Check if the error indicates "not a recognized table hints option"
			// (error code 321) or a plain syntax error (Code == 0) - these mean it's not a legacy hint.
			isNotHint := false
			var parseErr *ParseError
			if errors.As(err, &parseErr) {
				if parseErr.Code == 321 || parseErr.Code == 0 {
					isNotHint = true
				}
			}

			if isNotHint {
				// Not a legacy hint - restore state and parse as function call.
				p.lexer.pos = savedLexerPos
				p.cur = savedCur
				p.prev = savedPrev
				p.nextBuf = savedNextBuf
				p.hasNext = savedHasNext
				p.collecting = savedCollecting

				tvf, err := p.parseTableValuedFunction(ref)
				if err != nil {
					return nil, err
				}
				return tvf, nil
			}
			// Some other parse error - return it.
			return nil, err
		}
	}

	// FOR SYSTEM_TIME follows the table name and precedes the alias, as in
	// ScriptDOM's schemaObjectTableReference (bnf/TSql170.g). FOR followed by
	// anything else is FOR XML, JSON, or BROWSE at the end of the query.
	if p.cur.Type == kwFOR && p.peekNext().Type == kwSYSTEM_TIME {
		ref.Temporal, err = p.parseTemporalClause()
		if err != nil {
			return nil, err
		}
		ref.Loc.End = p.prevEnd()
	}

	// FOR PATH follows FOR SYSTEM_TIME and precedes the alias in
	// schemaObjectTableReference (bnf/TSql170.g).
	if ref.ForPath, err = p.parseForPath(); err != nil {
		return nil, err
	}
	if ref.ForPath {
		ref.Loc.End = p.prevEnd()
	}

	// Alias
	alias := p.parseOptionalAlias()
	if alias != "" {
		ref.Alias = alias
		ref.Loc.End = p.prevEnd()
	}

	// TABLESAMPLE follows the alias and precedes the table hints:
	// t AS s TABLESAMPLE (10 PERCENT) WITH (NOLOCK). SQL Server rejects an
	// alias after it, and ScriptDOM's schemaObjectTableReference
	// (bnf/TSql170.g) has the same order.
	if p.cur.Type == kwTABLESAMPLE {
		ts, err := p.parseTableSampleClause()
		if err != nil {
			return nil, err
		}
		result := &nodes.AliasedTableRef{
			Table:       ref,
			Alias:       ref.Alias,
			TableSample: ts,
			Loc:         nodes.Loc{Start: ref.Loc.Start, End: -1},
		}
		if result.Hints, err = p.parseNamedTableHints(alias != ""); err != nil {
			return nil, err
		}
		result.Loc.End = p.prevEnd()
		return result, nil
	}

	// Table hints: WITH (NOLOCK), WITH (INDEX(idx1)), or t s (NOLOCK).
	// Only parse if we don't already have hints from legacy syntax.
	if ref.Hints == nil {
		if hints, err := p.parseNamedTableHints(alias != ""); err != nil {
			return nil, err
		} else if hints != nil {
			ref.Hints = hints
			ref.Loc.End = p.prevEnd()
		}
	}

	return ref, nil
}

// parseNamedTableHints parses the table hints after a named table, or
// returns nil when there are none: WITH ( hint [ , ...n ] ), or after an
// alias one hint in parentheses without WITH, which SQL Server still takes:
// FROM t s (NOLOCK). Without an alias, t (NOLOCK) reaches
// parseTableValuedFunction instead.
func (p *Parser) parseNamedTableHints(hasAlias bool) (*nodes.List, error) {
	if p.cur.Type == kwWITH && p.peekNext().Type == '(' {
		if procIsInteger(p.peekSecond()) {
			return p.parseOldForceIndex()
		}
		return p.parseTableHints()
	}
	if hasAlias && p.cur.Type == '(' {
		return p.parseOldStyleTableHint()
	}
	return nil, nil
}

// parseOldStyleTableHint parses one table hint in parentheses after a table
// alias. The current token is '('. SQL Server takes a single hint without
// arguments there and requires WITH for anything else: FROM t s (NOLOCK,
// READPAST), t s (INDEX(1)), and t s (FORCESEEK(1 (a))) are errors, and so
// is any other '(' after an alias, such as t s (SELECT 1).
func (p *Parser) parseOldStyleTableHint() (*nodes.List, error) {
	p.advance() // consume (

	// Completion: inside ( ... ) after an alias → table hint keywords
	if p.collectMode() {
		p.addRuleCandidate("table_hint")
		return nil, errCollecting
	}

	hint, err := p.parseTableHint()
	if err != nil {
		return nil, err
	}
	if hint == nil {
		// Any other word is Msg 321, "id is not a recognized table hints
		// option" for FROM t AS s (id, a) (measured,
		// mssql/catalog/testdata/queries/simulate.tsv).
		if p.isIdentLike() {
			return nil, p.newCodedParseError(p.cur.Loc, 321, fmt.Sprintf("%s is not a recognized table hints option", p.cur.Str))
		}
		return nil, p.unexpectedToken()
	}
	if hint.Name == "INDEX" || hint.Name == "SPATIAL_WINDOW_MAX_CELLS" || hint.IndexValues != nil {
		return nil, p.newParseError(hint.Loc.Start, fmt.Sprintf("table hint %s requires WITH", hint.Name))
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{hint}}, nil
}

// parsePivotUnpivot parses the PIVOT or UNPIVOT at the current token, which
// wraps source.
func (p *Parser) parsePivotUnpivot(source nodes.TableExpr) (nodes.TableExpr, error) {
	if p.cur.Type == kwPIVOT {
		return p.parsePivotExpr(source)
	}
	return p.parseUnpivotExpr(source)
}

// pivotStart returns where a PIVOT or UNPIVOT table source starts: at its
// source, which is a child of the node, or at the keyword when the source has
// no position.
func pivotStart(source nodes.TableExpr, keyword int) int {
	if start := nodes.NodeLoc(source).Start; start >= 0 {
		return start
	}
	return keyword
}

// parsePivotExpr parses the PIVOT at the current token, which wraps source.
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/from-using-pivot-and-unpivot
//
//	PIVOT ( aggregate_function ( value_column [ , ...n ] )
//	    FOR pivot_column IN ( column_name [ , ...n ] ) ) [ AS ] table_alias
//
// Every part is required. ScriptDOM's pivotedTableReference (bnf/TSql170.g)
// has the same shape; SQL Server 2022 settles what each part takes, see
// parsePivotAggregate, parsePivotColumn, and parsePivotAlias.
func (p *Parser) parsePivotExpr(source nodes.TableExpr) (*nodes.PivotExpr, error) {
	loc := pivotStart(source, p.pos())
	p.advance() // consume PIVOT

	pivot := &nodes.PivotExpr{
		Source: source,
		Loc:    nodes.Loc{Start: loc, End: -1},
	}

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Completion: inside PIVOT (...) → aggregate function context
	if p.collectMode() {
		p.addRuleCandidate("func_name")
		return nil, errCollecting
	}

	agg, err := p.parsePivotAggregate()
	if err != nil {
		return nil, err
	}
	pivot.AggFunc = agg
	if err := p.expectPivotKeyword(kwFOR); err != nil {
		return nil, err
	}
	if pivot.ForCol, err = p.parsePivotColumn(); err != nil {
		return nil, err
	}
	if err := p.expectPivotKeyword(kwIN); err != nil {
		return nil, err
	}
	if pivot.InValues, err = p.parsePivotColumnList(); err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	if pivot.Alias, err = p.parsePivotAlias(); err != nil {
		return nil, err
	}

	pivot.Loc.End = p.prevEnd()
	return pivot, nil
}

// parseUnpivotExpr parses the UNPIVOT at the current token, which wraps
// source.
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/from-using-pivot-and-unpivot
//
//	UNPIVOT ( value_column FOR pivot_column IN ( column_name [ , ...n ] ) )
//	    [ AS ] table_alias
//
// Every part is required. ScriptDOM's unpivotedTableReference
// (bnf/TSql170.g) takes a single identifier for value_column and
// pivot_column, but SQL Server parses a multi-part name there too and
// rejects a prefix only when it binds the query.
func (p *Parser) parseUnpivotExpr(source nodes.TableExpr) (*nodes.UnpivotExpr, error) {
	loc := pivotStart(source, p.pos())
	p.advance() // consume UNPIVOT

	unpivot := &nodes.UnpivotExpr{
		Source: source,
		Loc:    nodes.Loc{Start: loc, End: -1},
	}

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	var err error
	if unpivot.ValueCol, err = p.parsePivotColumn(); err != nil {
		return nil, err
	}
	if err := p.expectPivotKeyword(kwFOR); err != nil {
		return nil, err
	}
	if unpivot.ForCol, err = p.parsePivotColumn(); err != nil {
		return nil, err
	}
	if err := p.expectPivotKeyword(kwIN); err != nil {
		return nil, err
	}
	if unpivot.InCols, err = p.parsePivotColumnList(); err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	if unpivot.Alias, err = p.parsePivotAlias(); err != nil {
		return nil, err
	}

	unpivot.Loc.End = p.prevEnd()
	return unpivot, nil
}

// pivotAggregates are the built-in aggregates PIVOT takes by an unqualified
// name. SQL Server 2022 rejects every other unqualified name, GROUPING and
// ABS among them, with "is not a recognized aggregate function" even under
// SET PARSEONLY ON.
var pivotAggregates = map[string]bool{
	"APPROX_COUNT_DISTINCT":  true,
	"APPROX_PERCENTILE_CONT": true,
	"APPROX_PERCENTILE_DISC": true,
	"AVG":                    true,
	"CHECKSUM_AGG":           true,
	"COUNT":                  true,
	"COUNT_BIG":              true,
	"MAX":                    true,
	"MIN":                    true,
	"STDEV":                  true,
	"STDEVP":                 true,
	"STRING_AGG":             true,
	"SUM":                    true,
	"VAR":                    true,
	"VARP":                   true,
}

// parsePivotAggregate parses the aggregate function call of a PIVOT.
//
//	aggregate_function ( value_column [ , ...n ] )
//
// aggregate_function is one of pivotAggregates, undelimited, or a
// user-defined aggregate qualified by its schema and at most its database:
// SQL Server rejects [MAX](c) and srv.db.dbo.agg(c). Each argument is a
// column (parsePivotColumn); SQL Server rejects *, DISTINCT, literals,
// variables, and other expressions there, but leaves the argument count to
// binding.
func (p *Parser) parsePivotAggregate() (*nodes.FuncCallExpr, error) {
	loc := p.pos()
	first := p.cur
	var parts []string
	for {
		name, ok := p.parseIdentifier()
		if !ok {
			return nil, p.unexpectedToken()
		}
		parts = append(parts, name)
		if p.cur.Type != '.' || len(parts) == 3 {
			break
		}
		p.advance() // consume '.'
		// Completion: after a dot in the aggregate name → func_name
		if p.collectMode() {
			p.addRuleCandidate("func_name")
			return nil, errCollecting
		}
	}
	name := &nodes.TableRef{
		Object: parts[len(parts)-1],
		Loc:    nodes.Loc{Start: loc, End: p.prevEnd()},
	}
	switch len(parts) {
	case 1:
		if p.isDelimited(first) {
			return nil, p.newParseError(first.Loc, fmt.Sprintf("syntax error at or near \"%s\"", p.tokenText(first)))
		}
		if !pivotAggregates[strings.ToUpper(parts[0])] {
			return nil, p.newParseError(first.Loc, fmt.Sprintf("'%s' is not a recognized aggregate function", parts[0]))
		}
	case 2:
		name.Schema = parts[0]
	case 3:
		name.Database = parts[0]
		name.Schema = parts[1]
	}
	args, err := p.parsePivotColumnList()
	if err != nil {
		return nil, err
	}
	return &nodes.FuncCallExpr{
		Name: name,
		Args: args,
		Loc:  nodes.Loc{Start: loc, End: p.prevEnd()},
	}, nil
}

// isDelimited reports whether tok is a bracketed or double-quoted identifier.
func (p *Parser) isDelimited(tok Token) bool {
	if tok.Type != tokIDENT || tok.Loc < 0 || tok.Loc >= len(p.source) {
		return false
	}
	c := p.source[tok.Loc]
	return c == '[' || c == '"'
}

// parsePivotColumn parses a column of a PIVOT or UNPIVOT: a name of one to
// four parts. SQL Server parses a prefix on every column and rejects it, where
// the column is a new one, only when it binds the query. It rejects a fifth
// part, an empty part (db..c), a pseudo-column such as $IDENTITY or
// IDENTITYCOL, and anything else that is not a name.
func (p *Parser) parsePivotColumn() (*nodes.ColumnRef, error) {
	// Completion: at a PIVOT or UNPIVOT column → columnref
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		return nil, errCollecting
	}
	loc := p.pos()
	var parts []string
	for {
		name, ok := p.parseIdentifier()
		if !ok {
			return nil, p.unexpectedToken()
		}
		parts = append(parts, name)
		if p.cur.Type != '.' || len(parts) == 4 {
			break
		}
		p.advance() // consume '.'
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			return nil, errCollecting
		}
	}
	ref := &nodes.ColumnRef{
		Column: parts[len(parts)-1],
		Loc:    nodes.Loc{Start: loc, End: p.prevEnd()},
	}
	switch len(parts) {
	case 2:
		ref.Table = parts[0]
	case 3:
		ref.Schema, ref.Table = parts[0], parts[1]
	case 4:
		ref.Database, ref.Schema, ref.Table = parts[0], parts[1], parts[2]
	}
	return ref, nil
}

// parsePivotColumnList parses a parenthesized, non-empty list of columns.
//
//	( column [ , ...n ] )
func (p *Parser) parsePivotColumnList() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	cols, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
		return p.parsePivotColumn()
	})
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: cols}, nil
}

// expectPivotKeyword consumes FOR or IN, which PIVOT and UNPIVOT require,
// and offers it as a completion candidate at the cursor.
func (p *Parser) expectPivotKeyword(kw int) error {
	if p.collectMode() {
		p.addTokenCandidate(kw)
		return errCollecting
	}
	_, err := p.expect(kw)
	return err
}

// parsePivotAlias parses the alias PIVOT and UNPIVOT require.
//
//	[ AS ] table_alias
//
// SQL Server takes WINDOW here, which parseOptionalAlias leaves for a WINDOW
// clause.
func (p *Parser) parsePivotAlias() (string, error) {
	// Completion: before the alias → AS
	if p.collectMode() {
		p.addTokenCandidate(kwAS)
		return "", errCollecting
	}
	p.match(kwAS)
	name, ok := p.parseIdentifier()
	if !ok {
		return "", p.unexpectedToken()
	}
	return name, nil
}

// parseTemporalClause parses FOR SYSTEM_TIME on a table. The current token
// is FOR and the next is SYSTEM_TIME.
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/from-transact-sql
//
//	FOR SYSTEM_TIME { AS OF t | FROM t TO t | BETWEEN t AND t
//	    | CONTAINED IN ( t , t ) | ALL }
//
// parseForPath parses FOR PATH after a table reference or a derived table
// (forPathClause, bnf/TSql170.g). It reports whether it read one; FOR
// followed by anything else belongs to the query's FOR XML, JSON, or BROWSE.
func (p *Parser) parseForPath() (bool, error) {
	if p.cur.Type != kwFOR || p.isDelimited(p.peekNext()) || !p.isValidOptionToken(graphForPathWord, p.peekNext()) {
		return false, nil
	}
	p.advance() // consume FOR
	p.advance() // consume PATH
	return true, nil
}

func (p *Parser) parseTemporalClause() (*nodes.TemporalClause, error) {
	loc := p.pos()
	p.advance() // consume FOR
	p.advance() // consume SYSTEM_TIME

	tc := &nodes.TemporalClause{Loc: nodes.Loc{Start: loc, End: -1}}

	// Completion: after FOR SYSTEM_TIME → the forms of the clause
	if p.collectMode() {
		for _, tok := range []int{kwAS, kwFROM, kwBETWEEN, kwCONTAINED, kwALL} {
			p.addTokenCandidate(tok)
		}
		return nil, errCollecting
	}

	var err error
	switch {
	case p.cur.Type == kwAS:
		p.advance()
		if _, err := p.expect(kwOF); err != nil {
			return nil, err
		}
		tc.Kind = "AS OF"
		if tc.Start, err = p.parseTemporalTime(); err != nil {
			return nil, err
		}
	case p.cur.Type == kwFROM:
		p.advance()
		tc.Kind = "FROM"
		if tc.Start, err = p.parseTemporalTime(); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwTO); err != nil {
			return nil, err
		}
		if tc.End, err = p.parseTemporalTime(); err != nil {
			return nil, err
		}
	case p.cur.Type == kwBETWEEN:
		p.advance()
		tc.Kind = "BETWEEN"
		if tc.Start, err = p.parseTemporalTime(); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwAND); err != nil {
			return nil, err
		}
		if tc.End, err = p.parseTemporalTime(); err != nil {
			return nil, err
		}
	case p.cur.Type == kwCONTAINED:
		p.advance()
		tc.Kind = "CONTAINED IN"
		if _, err := p.expect(kwIN); err != nil {
			return nil, err
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		if tc.Start, err = p.parseTemporalTime(); err != nil {
			return nil, err
		}
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		if tc.End, err = p.parseTemporalTime(); err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	case p.cur.Type == kwALL:
		p.advance()
		tc.Kind = "ALL"
	default:
		return nil, p.unexpectedToken()
	}

	tc.Loc.End = p.prevEnd()
	return tc, nil
}

// parseTemporalTime parses a point in time of FOR SYSTEM_TIME. ScriptDOM's
// temporalClause (bnf/TSql170.g) takes a string or a variable; SQL Server
// 2022 also takes a number, money, or NULL, and rejects a sign, a function
// call such as GETDATE(), and any other expression.
func (p *Parser) parseTemporalTime() (nodes.ExprNode, error) {
	switch p.cur.Type {
	case tokSCONST, tokNSCONST, tokICONST, tokFCONST, tokMONEY, kwNULL, tokVARIABLE, tokSYSVARIABLE:
		return p.parsePrimary()
	}
	return nil, p.unexpectedToken()
}

// parseTableSampleClause parses a TABLESAMPLE clause.
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/from-transact-sql
//
//	TABLESAMPLE [ SYSTEM ] ( sample_number [ PERCENT | ROWS ] )
//	    [ REPEATABLE ( repeat_seed ) ]
//
// SQL Server takes SYSTEM and REPEATABLE only undelimited, and requires the
// sample number and the seed: it rejects TABLESAMPLE (), (PERCENT), and a
// REPEATABLE without its parenthesized seed.
func (p *Parser) parseTableSampleClause() (*nodes.TableSampleClause, error) {
	loc := p.pos()
	p.advance() // consume TABLESAMPLE

	ts := &nodes.TableSampleClause{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	if _, ok := p.match(kwSYSTEM); ok {
		ts.System = true
	}

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	var err error
	ts.Size, err = p.parseExpr()
	if err != nil {
		return nil, err
	}
	if ts.Size == nil {
		return nil, p.unexpectedToken()
	}

	// PERCENT or ROWS
	if _, ok := p.match(kwPERCENT); ok {
		ts.Unit = "PERCENT"
	} else if _, ok := p.match(kwROWS); ok {
		ts.Unit = "ROWS"
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	// REPEATABLE (seed)
	if _, ok := p.match(kwREPEATABLE); ok {
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		ts.Repeatable, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
		if ts.Repeatable == nil {
			return nil, p.unexpectedToken()
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}

	ts.Loc.End = p.prevEnd()
	return ts, nil
}

// parseTableValuedFunction parses a table-valued function call after the name.
func (p *Parser) parseTableValuedFunction(ref *nodes.TableRef) (nodes.TableExpr, error) {
	loc := ref.Loc.Start
	p.advance() // consume (

	fc := &nodes.FuncCallExpr{
		Name: ref,
		Loc:  nodes.Loc{Start: loc, End: -1},
	}

	args, err := p.parseCommaList(')', commaListAllowEmpty, func() (nodes.Node, error) {
		// HOLDLOCK is reserved, but SQL Server reads it where a name of the
		// list goes, as it reads t(NOLOCK): FROM t(HOLDLOCK), t(NOLOCK,
		// HOLDLOCK) and t(HOLDLOCK, zzz) parse (measured). It stands in the
		// list as the column NOLOCK does.
		if p.cur.Type == kwHOLDLOCK {
			if next := p.peekNext().Type; next == ',' || next == ')' {
				tok := p.advance()
				return &nodes.ColumnRef{Column: tok.Str, Loc: nodes.Loc{Start: tok.Loc, End: p.prevEnd()}}, nil
			}
		}
		arg, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if arg == nil {
			return nil, p.unexpectedToken()
		}
		// schemaObjectFunctionTableReference (TSql160.g:20177) takes
		// expressions, never a condition: SQL Server refuses t(b = 1),
		// t(b IS NULL) and t(SPATIAL_WINDOW_MAX_CELLS = 1) (measured).
		if procIsCondition(arg) {
			return nil, p.newParseError(nodes.NodeLoc(arg).Start, "a condition is not an argument of a table-valued function")
		}
		return arg, nil
	})
	if err != nil {
		return nil, err
	}
	if len(args) > 0 {
		fc.Args = &nodes.List{Items: args}
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	fc.Loc.End = p.prevEnd()

	alias, cols, err := p.parseAliasAndOptionalColumnList()
	if err != nil {
		return nil, err
	}
	aliasEnd := p.prevEnd()
	return &nodes.AliasedTableRef{
		Table:   fc,
		Alias:   alias,
		Columns: cols,
		Loc:     nodes.Loc{Start: loc, End: aliasEnd},
	}, nil
}

// parseOptionalAlias parses an optional alias (AS name or just name).
// Reserved keywords (CoreKeyword) cannot be unquoted aliases — a bracketed
// form like `AS [FROM]` is already tokIDENT at the lexer level. An AS that
// no name follows is left in place, so the caller rejects it as SQL Server
// does: FROM t AS WHERE ... and t AS TABLESAMPLE (...) are syntax errors.
func (p *Parser) parseOptionalAlias() string {
	if p.cur.Type == kwAS {
		if next := p.peekNext().Type; next != tokIDENT && !isContextKeyword(next) {
			return ""
		}
		p.advance() // consume AS
		name := p.cur.Str
		p.advance()
		return name
	}
	// Bare alias - accept identifiers and context keywords, but NOT clause/statement keywords
	if p.isIdentLike() && !p.isSelectClauseIdent() {
		name := p.cur.Str
		p.advance()
		return name
	}
	return ""
}

// parseAliasAndOptionalColumnList parses the `[ AS alias ] [ ( col1, col2, ... ) ]`
// tail that appears after a derived-table-like source (subquery, TVF, VALUES, rowset).
// The column list is only consumed when a non-empty alias was parsed.
// Returns ("", nil, nil) when no alias is present.
func (p *Parser) parseAliasAndOptionalColumnList() (string, *nodes.List, error) {
	alias := p.parseOptionalAlias()
	if alias == "" {
		return "", nil, nil
	}
	if p.cur.Type != '(' {
		return alias, nil, nil
	}
	p.advance() // consume '('
	cols, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
		name, ok := p.parseIdentifier()
		if !ok {
			return nil, p.unexpectedToken()
		}
		return &nodes.String{Str: name}, nil
	})
	if err != nil {
		return alias, nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return alias, nil, err
	}
	return alias, &nodes.List{Items: cols}, nil
}

// isSelectClauseIdent reports whether the current token, a context keyword
// that could be a bare alias, starts a clause of the query instead. WINDOW
// starts a WINDOW clause only as WINDOW name AS; SQL Server 2022 takes it as
// a table alias anywhere else, as in FROM t window WHERE ... and FROM t
// window WINDOW w AS (...). (ScriptDOM's TSql170 grammar no longer takes
// WINDOW as an alias, but the engine omni is checked against does.)
func (p *Parser) isSelectClauseIdent() bool {
	if p.cur.Type != kwWINDOW {
		return false
	}
	next := p.peekNext().Type
	return (next == tokIDENT || isContextKeyword(next)) && p.peekSecond().Type == kwAS
}

// joinHintTokens are the join hints that are keywords, offered as
// completion candidates.
var joinHintTokens = []int{kwLOOP, kwHASH, kwMERGE, kwREMOTE}

// joinHint returns the join hint the current token names, or "" when it
// names none.
//
//	<join_hint> ::= { LOOP | HASH | MERGE | REMOTE }
//
// SQL Server's parser also accepts REDUCE, REPLICATE, and REDISTRIBUTE, the
// distributed join hints of Azure Synapse. They are not keywords, and like
// the others they match only unquoted: SQL Server rejects INNER [HASH] JOIN.
func (p *Parser) joinHint() string {
	switch p.cur.Type {
	case kwLOOP:
		return "LOOP"
	case kwHASH:
		return "HASH"
	case kwMERGE:
		return "MERGE"
	case kwREMOTE:
		return "REMOTE"
	case tokIDENT:
		raw := p.source[p.cur.Loc:p.cur.End]
		for _, hint := range []string{"REDUCE", "REPLICATE", "REDISTRIBUTE"} {
			if strings.EqualFold(raw, hint) {
				return hint
			}
		}
	}
	return ""
}

// matchJoinType consumes the join operator at the current token and returns
// its type and join hint. ok is false, with nothing consumed, when the
// current token does not start a join operator.
//
// BNF: https://learn.microsoft.com/en-us/sql/t-sql/queries/from-transact-sql
//
//	<join_type> ::=
//	    [ { INNER | { { LEFT | RIGHT | FULL } [ OUTER ] } } [ <join_hint> ] ]
//	    JOIN
//
// A join hint needs the join type before it: in t HASH JOIN t1, HASH is the
// alias of t. SQL Server accepts REMOTE only after INNER.
func (p *Parser) matchJoinType() (jt nodes.JoinType, hint string, ok bool, err error) {
	switch p.cur.Type {
	case kwJOIN:
		p.advance()
		return nodes.JoinInner, "", true, nil
	case kwINNER:
		jt = nodes.JoinInner
	case kwLEFT:
		jt = nodes.JoinLeft
	case kwRIGHT:
		jt = nodes.JoinRight
	case kwFULL:
		jt = nodes.JoinFull
	case kwCROSS:
		p.advance()
		// Completion: after CROSS → JOIN or APPLY
		if p.collectMode() {
			p.addTokenCandidate(kwJOIN)
			p.addTokenCandidate(kwAPPLY)
			return 0, "", false, errCollecting
		}
		// CROSS JOIN vs CROSS APPLY
		if _, ok := p.match(kwAPPLY); ok {
			return nodes.JoinCrossApply, "", true, nil
		}
		if _, err := p.expect(kwJOIN); err != nil {
			return 0, "", false, err
		}
		return nodes.JoinCross, "", true, nil
	case kwOUTER:
		// OUTER APPLY
		if p.peekNext().Type == kwAPPLY {
			p.advance() // consume OUTER
			p.advance() // consume APPLY
			return nodes.JoinOuterApply, "", true, nil
		}
		return 0, "", false, nil
	default:
		return 0, "", false, nil
	}
	p.advance() // consume INNER, LEFT, RIGHT, or FULL
	if jt != nodes.JoinInner {
		// Completion: after LEFT / RIGHT / FULL → OUTER, a join hint, or JOIN
		if p.collectMode() {
			p.addTokenCandidate(kwOUTER)
		}
		p.match(kwOUTER)
	}
	// Completion: before the optional join hint → a join hint or JOIN
	if p.collectMode() {
		for _, tok := range joinHintTokens {
			p.addTokenCandidate(tok)
		}
		p.addTokenCandidate(kwJOIN)
		return 0, "", false, errCollecting
	}
	if hint = p.joinHint(); hint != "" {
		if hint == "REMOTE" && jt != nodes.JoinInner {
			return 0, "", false, p.unexpectedToken()
		}
		p.advance()
		// Completion: after the join hint → JOIN
		if p.collectMode() {
			p.addTokenCandidate(kwJOIN)
			return 0, "", false, errCollecting
		}
	}
	if _, err := p.expect(kwJOIN); err != nil {
		return 0, "", false, err
	}
	return jt, hint, true, nil
}

// parseForClause parses FOR BROWSE, FOR XML, or FOR JSON.
//
// BNF: mssql/parser/bnf/select-transact-sql.bnf
//
//	[ FOR { BROWSE | <XML> | <JSON> } ]
//
//	<XML> ::=
//	XML
//	{
//	    { RAW [ ( 'ElementName' ) ] | AUTO }
//	    [
//	        <CommonDirectivesForXML>
//	        [ , { XMLDATA | XMLSCHEMA [ ( 'TargetNameSpaceURI' ) ] } ]
//	        [ , ELEMENTS [ XSINIL | ABSENT ] ]
//	    ]
//	  | EXPLICIT
//	    [
//	        <CommonDirectivesForXML>
//	        [ , XMLDATA ]
//	    ]
//	  | PATH [ ( 'ElementName' ) ]
//	    [
//	        <CommonDirectivesForXML>
//	        [ , ELEMENTS [ XSINIL | ABSENT ] ]
//	    ]
//	}
//
//	<CommonDirectivesForXML> ::=
//	[ , BINARY BASE64 ]
//	[ , TYPE ]
//	[ , ROOT [ ( 'RootName' ) ] ]
//
//	<JSON> ::=
//	JSON
//	{
//	    { AUTO | PATH }
//	    [
//	        [ , ROOT [ ( 'RootName' ) ] ]
//	        [ , INCLUDE_NULL_VALUES ]
//	        [ , WITHOUT_ARRAY_WRAPPER ]
//	    ]
//	}
func (p *Parser) parseForClause() (*nodes.ForClause, error) {
	loc := p.pos()
	p.advance() // consume FOR

	// Completion: after FOR → XML, JSON, BROWSE
	if p.collectMode() {
		p.addTokenCandidate(kwXML)
		p.addTokenCandidate(kwJSON)
		p.addTokenCandidate(kwBROWSE)
		return nil, errCollecting
	}

	fc := &nodes.ForClause{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	if p.cur.Type == kwBROWSE {
		fc.Mode = nodes.ForBrowse
		p.advance()
		fc.Loc.End = p.prevEnd()
		return fc, nil
	}

	if p.cur.Type == kwXML {
		fc.Mode = nodes.ForXML
		p.advance()
		// Completion: after FOR XML → PATH, RAW, AUTO, EXPLICIT
		if p.collectMode() {
			p.addRuleCandidate("xml_mode") // PATH, RAW, AUTO, EXPLICIT
			return nil, errCollecting
		}
		// RAW, AUTO, EXPLICIT, PATH — SqlScriptDOM ForXmlMode enum; SQL
		// Server requires one (Msg 102 on FOR XML alone).
		if !p.isValidOption(forXmlModes) {
			return nil, p.syntaxErrorAtCur()
		}
		{
			fc.SubMode = strings.ToUpper(p.cur.Str)
			p.advance()
			// RAW('ElementName') or PATH('ElementName')
			if p.cur.Type == '(' {
				p.advance()
				str, err := p.forClauseString()
				if err != nil {
					return nil, err
				}
				fc.ElementName = str
				if _, err := p.expect(')'); err != nil {
					return nil, err
				}
			}
		}
		// Parse comma-separated XML options
		if err := p.parseForXmlOptions(fc); err != nil {
			return nil, err
		}
	} else if p.cur.Type == kwJSON {
		fc.Mode = nodes.ForJSON
		p.advance()
		// Completion: after FOR JSON → PATH, AUTO
		if p.collectMode() {
			p.addRuleCandidate("json_mode") // PATH, AUTO
			return nil, errCollecting
		}
		// AUTO or PATH — SqlScriptDOM ForJsonMode enum, required.
		if !p.isValidOption(forJsonModes) {
			return nil, p.syntaxErrorAtCur()
		}
		{
			fc.SubMode = strings.ToUpper(p.cur.Str)
			p.advance()
		}
		// Parse comma-separated JSON options
		if err := p.parseForJsonOptions(fc); err != nil {
			return nil, err
		}
	}

	fc.Loc.End = p.prevEnd()
	return fc, nil
}

// forXmlOptions defines the valid options for FOR XML clauses.
// Matches SqlScriptDOM XmlForClauseOptionsHelper: BINARY, TYPE, ROOT,
// XMLDATA, XMLSCHEMA, ELEMENTS.
var forXmlOptions = newOptionSet(
	kwBINARY, kwTYPE, kwROOT, kwXMLDATA, kwXMLSCHEMA, kwELEMENTS,
)

// forClauseString reads the string FOR XML and FOR JSON take in parentheses,
// a stringLiteral (TSql160.g:21574, 33464): plain or N'...', and required.
// FOR XML PATH(N”) parses, and FOR XML RAW() is Msg 102 (measured,
// compat.tsv).
func (p *Parser) forClauseString() (string, error) {
	if p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST {
		return "", p.syntaxErrorAtCur()
	}
	str := p.cur.Str
	p.advance()
	return str, nil
}

// parseForXmlOptions parses the comma-separated options after FOR XML {RAW|AUTO|EXPLICIT|PATH}.
//
//	[ , BINARY BASE64 ]
//	[ , TYPE ]
//	[ , ROOT [ ( 'RootName' ) ] ]
//	[ , { XMLDATA | XMLSCHEMA [ ( 'TargetNameSpaceURI' ) ] } ]
//	[ , ELEMENTS [ XSINIL | ABSENT ] ]
func (p *Parser) parseForXmlOptions(fc *nodes.ForClause) error {
	for {
		if p.cur.Type != ',' {
			return nil
		}
		// Peek: after the comma, validate that the next token is a known FOR XML option.
		next := p.peekNext()
		if !p.isValidOptionToken(forXmlOptions, next) {
			return nil
		}
		p.advance() // consume comma
		switch {
		case p.matchIdentCI("BINARY"):
			// BINARY BASE64
			p.matchIdentCI("BASE64")
			fc.BinaryBase64 = true
		case p.cur.Type == kwTYPE:
			p.advance()
			fc.Type = true
		case p.matchIdentCI("ROOT"):
			fc.Root = true
			if p.cur.Type == '(' {
				p.advance()
				str, err := p.forClauseString()
				if err != nil {
					return err
				}
				fc.RootName = str
				if _, err := p.expect(')'); err != nil {
					return err
				}
			}
		case p.matchIdentCI("XMLDATA"):
			fc.XmlData = true
		case p.matchIdentCI("XMLSCHEMA"):
			fc.XmlSchema = true
			if p.cur.Type == '(' {
				p.advance()
				str, err := p.forClauseString()
				if err != nil {
					return err
				}
				fc.XmlSchemaURI = str
				if _, err := p.expect(')'); err != nil {
					return err
				}
			}
		case p.matchIdentCI("ELEMENTS"):
			fc.Elements = true
			if p.matchIdentCI("XSINIL") {
				fc.ElementsMode = "XSINIL"
			} else if p.matchIdentCI("ABSENT") {
				fc.ElementsMode = "ABSENT"
			}
		default:
			return nil
		}
	}
}

// forJsonOptions defines the valid options for FOR JSON clauses.
// Matches SqlScriptDOM JsonForClauseOptionsHelper: ROOT, INCLUDE_NULL_VALUES,
// WITHOUT_ARRAY_WRAPPER.
var forJsonOptions = newOptionSet(
	kwROOT, kwINCLUDE_NULL_VALUES, kwWITHOUT_ARRAY_WRAPPER,
)

// parseForJsonOptions parses the comma-separated options after FOR JSON {AUTO|PATH}.
//
//	[ , ROOT [ ( 'RootName' ) ] ]
//	[ , INCLUDE_NULL_VALUES ]
//	[ , WITHOUT_ARRAY_WRAPPER ]
func (p *Parser) parseForJsonOptions(fc *nodes.ForClause) error {
	for {
		if p.cur.Type != ',' {
			return nil
		}
		// Peek: after the comma, validate that the next token is a known FOR JSON option.
		next := p.peekNext()
		if !p.isValidOptionToken(forJsonOptions, next) {
			return nil
		}
		p.advance() // consume comma
		switch {
		case p.matchIdentCI("ROOT"):
			fc.Root = true
			if p.cur.Type == '(' {
				p.advance()
				str, err := p.forClauseString()
				if err != nil {
					return err
				}
				fc.RootName = str
				if _, err := p.expect(')'); err != nil {
					return err
				}
			}
		case p.matchIdentCI("INCLUDE_NULL_VALUES"):
			fc.IncludeNullValues = true
		case p.matchIdentCI("WITHOUT_ARRAY_WRAPPER"):
			fc.WithoutArrayWrapper = true
		default:
			return nil
		}
	}
}

// parseExprList parses a comma-separated list of expressions.
// parseExprList parses a non-empty comma-separated list of expressions,
// stopping at the first non-expression token (which the caller then matches
// against its own terminator). At least one expression is required and a
// trailing comma is rejected — every current call site (VALUES row,
// ROLLUP/CUBE args, PARTITION BY) needs both invariants per SqlScriptDOM.
func (p *Parser) parseExprList() (*nodes.List, error) {
	var items []nodes.Node
	for {
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if expr == nil {
			// Empty list at head or trailing-comma tail — both invalid.
			return nil, p.unexpectedToken()
		}
		items = append(items, expr)
		if _, ok := p.match(','); !ok {
			break
		}
	}
	return &nodes.List{Items: items}, nil
}

// parseGroupByList parses a GROUP BY list which may contain GROUPING SETS, ROLLUP, CUBE.
// distributedAgg reports a WITH ( DISTRIBUTED_AGG ) on the list or one of its
// items, which SQL Server takes and a SelectStmt records; option is ROLLUP or
// CUBE for a trailing WITH ROLLUP or WITH CUBE.
func (p *Parser) parseGroupByList() (*nodes.List, bool, string, error) {
	var items []nodes.Node
	distributedAgg := false
	option := ""
	for {
		// GROUPING SETS (...)
		if p.cur.Type == kwGROUPING {
			next := p.peekNext()
			if next.Type == kwSETS {
				loc := p.pos()
				p.advance() // consume GROUPING
				p.advance() // consume SETS
				if _, err := p.expect('('); err != nil {
					return nil, distributedAgg, "", err
				}
				sets, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
					return p.parseGroupingSet()
				})
				if err != nil {
					return nil, distributedAgg, "", err
				}
				if _, err := p.expect(')'); err != nil {
					return nil, distributedAgg, "", err
				}
				items = append(items, &nodes.GroupingSetsExpr{
					Sets: &nodes.List{Items: sets},
					Loc:  nodes.Loc{Start: loc, End: p.prevEnd()},
				})
				if _, ok := p.match(','); !ok {
					break
				}
				continue
			}
		}
		// ROLLUP (...) / CUBE (...)
		if p.cur.Type == kwROLLUP || p.cur.Type == kwCUBE {
			item, err := p.parseRollupCube()
			if err != nil {
				return nil, distributedAgg, "", err
			}
			items = append(items, item)
			if _, ok := p.match(','); !ok {
				break
			}
			continue
		}
		// Regular expression, or grandTotal's empty grouping set ( ), which is
		// no expression and so does not come from parseExpr.
		var expr nodes.ExprNode
		var err error
		if p.cur.Type == '(' && p.peekNext().Type == ')' {
			loc := p.pos()
			p.advance() // (
			p.advance() // )
			expr = &nodes.ParenExpr{Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}
		} else {
			expr, err = p.parseExpr()
			if err != nil {
				return nil, distributedAgg, "", err
			}
		}
		// A comma in the list promises another item: SELECT * GROUP BY 1, is
		// Msg 102 (measured).
		if expr == nil {
			return nil, distributedAgg, "", p.unexpectedToken()
		}
		items = append(items, expr)
		if p.cur.Type == kwWITH && p.peekNext().Type == '(' {
			// One hint, and one only: Msg 10763, "GROUP BY clause can only
			// contain one query hint" (measured).
			if distributedAgg {
				return nil, distributedAgg, "", p.newParseError(p.cur.Loc, "GROUP BY takes one query hint")
			}
			if err := p.parseGroupByDistributedAgg(); err != nil {
				return nil, distributedAgg, "", err
			}
			distributedAgg = true
		}
		if _, ok := p.match(','); !ok {
			break
		}
		// Completion: after comma in GROUP BY → columnref
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			return nil, distributedAgg, "", errCollecting
		}
	}
	// The ISO-predating GROUP BY ... WITH { ROLLUP | CUBE }, which SQL Server
	// 2022 still takes (measured, mssql/catalog/testdata/queries/simulate.tsv).
	// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/select-group-by-transact-sql
	if p.cur.Type == kwWITH && (p.peekNext().Type == kwROLLUP || p.peekNext().Type == kwCUBE) {
		p.advance() // consume WITH
		option = strings.ToUpper(p.cur.Str)
		p.advance() // consume ROLLUP / CUBE
	}
	// groupByClause's own trailing ( With Identifier )?, after the last item.
	if p.cur.Type == kwWITH && p.peekNext().Type == '(' {
		if distributedAgg {
			return nil, distributedAgg, "", p.newParseError(p.cur.Loc, "GROUP BY takes one query hint")
		}
		if err := p.parseGroupByDistributedAgg(); err != nil {
			return nil, distributedAgg, "", err
		}
		distributedAgg = true
	}
	return &nodes.List{Items: items}, distributedAgg, option, nil
}

// parseGroupByDistributedAgg parses the WITH ( DISTRIBUTED_AGG ) a GROUP BY
// item or list may end with (simpleGroupByItem and groupByClause,
// TSql160.g:21380 and 21262). It is Azure Synapse's, and SQL Server 2022
// reads it too (measured).
func (p *Parser) parseGroupByDistributedAgg() error {
	p.advance() // consume WITH
	if _, err := p.expect('('); err != nil {
		return err
	}
	// DISTRIBUTED_AGG is no keyword: ScriptDOM writes the words in the
	// grammar's action, so it is compared by its text, as CLONE is.
	if p.cur.Type != tokIDENT || strings.ToUpper(p.cur.Str) != "DISTRIBUTED_AGG" {
		return p.syntaxErrorAtCur()
	}
	p.advance()
	if _, err := p.expect(')'); err != nil {
		return err
	}
	return nil
}

// parseGroupingSet parses a single grouping set: () or (expr, expr, ...) or just expr.
// The empty form `()` is a valid T-SQL grand-total marker and so is the one site
// in the parser that uses commaListAllowEmpty for a paren-delimited list.
func (p *Parser) parseGroupingSet() (*nodes.List, error) {
	if p.cur.Type == '(' {
		p.advance()
		items, err := p.parseCommaList(')', commaListAllowEmpty, func() (nodes.Node, error) {
			return p.parseGroupingSetItem()
		})
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return &nodes.List{Items: items}, nil
	}
	item, err := p.parseGroupingSetItem()
	if err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{item}}, nil
}

// parseGroupingSetItem parses an expression, ROLLUP ( ... ) or CUBE ( ... )
// inside GROUPING SETS (groupingSetItem, TSql160.g).
func (p *Parser) parseGroupingSetItem() (nodes.Node, error) {
	if p.cur.Type == kwROLLUP || p.cur.Type == kwCUBE {
		return p.parseRollupCube()
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, p.unexpectedToken()
	}
	return expr, nil
}

// parseRollupCube parses { ROLLUP | CUBE } ( element [ ,...n ] ), an element
// being an expression or a parenthesized list of them (rollupSpec, cubeSpec,
// TSql160.g). SQL Server refuses an empty list and an empty element.
func (p *Parser) parseRollupCube() (nodes.Node, error) {
	loc := p.pos()
	rollup := p.cur.Type == kwROLLUP
	p.advance() // consume ROLLUP / CUBE
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	args, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
		if p.cur.Type == '(' && p.groupingElementIsComposite() {
			p.advance()
			list, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
				return p.parseRequiredExpr()
			})
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			return &nodes.List{Items: list}, nil
		}
		return p.parseRequiredExpr()
	})
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, p.syntaxErrorAtCur()
	}
	if rollup {
		return &nodes.RollupExpr{Args: &nodes.List{Items: args}, Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
	}
	return &nodes.CubeExpr{Args: &nodes.List{Items: args}, Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
}

// groupingElementIsComposite reports whether the parenthesis at the current
// token opens a composite element (a, b) of ROLLUP or CUBE rather than a
// parenthesized expression: a comma at its own depth, or nothing inside. It
// reads the lexer's tokens ahead, so names, strings and comments, nested
// ones included, are skipped as the parser skips them; the lexer is put back
// after.
func (p *Parser) groupingElementIsComposite() bool {
	tok := p.peekNext()
	pos, start, lexErr := p.lexer.pos, p.lexer.start, p.lexer.Err
	defer func() { p.lexer.pos, p.lexer.start, p.lexer.Err = pos, start, lexErr }()
	if tok.Type == ')' {
		return true
	}
	depth := 1
	for ; tok.Type != tokEOF; tok = p.lexer.NextToken() {
		switch tok.Type {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return false
			}
		case ',':
			if depth == 1 {
				return true
			}
		}
	}
	return false
}

// parseWindowClause parses WINDOW window_name AS (window_spec) [, ...].
//
//	WINDOW window_name AS ( [ existing_window_name ]
//	    [ PARTITION BY expr [,...n] ]
//	    [ ORDER BY order_item [,...n] ]
//	    [ <window_frame> ]
//	)
func (p *Parser) parseWindowClause() (*nodes.List, error) {
	p.advance() // consume WINDOW

	var defs []nodes.Node
	seen := map[string]bool{}
	for {
		loc := p.pos()
		name, ok := p.parseIdentifier()
		if !ok {
			return nil, p.syntaxErrorAtCur()
		}
		// SQL Server refuses a window name defined twice (Msg 4123).
		if seen[strings.ToLower(name)] {
			return nil, &ParseError{Message: "window name " + name + " is defined twice", Position: loc}
		}
		seen[strings.ToLower(name)] = true
		def := &nodes.WindowDef{
			Name: name,
			Loc:  nodes.Loc{Start: loc, End: -1},
		}

		if _, err := p.expect(kwAS); err != nil {
			return nil, err
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}

		spec, err := p.parseWindowSpecBody(false)
		if err != nil {
			return nil, err
		}
		def.RefName, def.PartitionBy, def.OrderBy, def.Frame = spec.ref, spec.partitionBy, spec.orderBy, spec.frame

		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		def.Loc.End = p.prevEnd()
		defs = append(defs, def)

		if _, ok := p.match(','); !ok {
			break
		}
	}

	return &nodes.List{Items: defs}, nil
}

// parseOrderByList parses ORDER BY items.
func (p *Parser) parseOrderByList() (*nodes.List, error) {
	var items []nodes.Node
	for {
		// Completion: at start of each ORDER BY item → columnref
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			return nil, errCollecting
		}
		oloc := p.pos()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if expr == nil {
			if len(items) > 0 {
				// Just consumed ',' with no expr to follow — trailing comma.
				return nil, p.unexpectedToken()
			}
			break
		}
		dir := nodes.SortDefault
		if _, ok := p.match(kwASC); ok {
			dir = nodes.SortAsc
		} else if _, ok := p.match(kwDESC); ok {
			dir = nodes.SortDesc
		}
		// Completion: after ORDER BY item (direction) → next valid keywords
		if p.collectMode() {
			p.addTokenCandidate(kwASC)
			p.addTokenCandidate(kwDESC)
			p.addTokenCandidate(kwOFFSET)
			p.addTokenCandidate(kwFOR)
			p.addTokenCandidate(kwOPTION)
			return nil, errCollecting
		}
		items = append(items, &nodes.OrderByItem{
			Expr:    expr,
			SortDir: dir,
			Loc:     nodes.Loc{Start: oloc, End: p.prevEnd()},
		})
		if _, ok := p.match(','); !ok {
			break
		}
		// Completion: after comma in ORDER BY → columnref
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			return nil, errCollecting
		}
	}
	return &nodes.List{Items: items}, nil
}

// parseTableHints parses WITH ( <table_hint> [ [ , ] ...n ] ).
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/hints-transact-sql-table
//
//	WITH ( <table_hint> [ [ , ] ...n ] )
//
//	<table_hint> ::=
//	{ NOEXPAND
//	  | INDEX ( <index_value> [ , ...n ] ) | INDEX = <index_value>
//	  | FORCESEEK [ ( <index_value> ( <index_column_name> [ , ... ] ) ) ]
//	  | FORCESCAN
//	  | HOLDLOCK
//	  | NOLOCK
//	  | NOWAIT
//	  | PAGLOCK
//	  | READCOMMITTED
//	  | READCOMMITTEDLOCK
//	  | READPAST
//	  | READUNCOMMITTED
//	  | REPEATABLEREAD
//	  | ROWLOCK
//	  | SERIALIZABLE
//	  | SNAPSHOT
//	  | SPATIAL_WINDOW_MAX_CELLS = <integer_value>
//	  | TABLOCK
//	  | TABLOCKX
//	  | UPDLOCK
//	  | XLOCK
//	}
func (p *Parser) parseTableHints() (*nodes.List, error) {
	loc := p.pos()
	p.advance() // consume WITH
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Completion: inside WITH (...) → table hint keywords
	if p.collectMode() {
		p.addRuleCandidate("table_hint")
		return nil, errCollecting
	}

	// Table hints allow an OPTIONAL comma between hints, so this list is not
	// a standard comma-separated list (parseCommaList would mandate commas).
	// We do however reject a trailing comma before ')', matching SqlScriptDOM.
	var hints []nodes.Node
	for p.cur.Type != ')' && p.cur.Type != tokEOF {
		// Completion: at start of each hint slot → table hint keywords
		if p.collectMode() {
			p.addRuleCandidate("table_hint")
			return nil, errCollecting
		}
		hint, err := p.parseTableHint()
		if err != nil {
			return nil, err
		}
		if hint == nil {
			break
		}
		hints = append(hints, hint)
		// Optional comma between hints. If a comma is consumed, another hint
		// MUST follow — reject `WITH (NOLOCK,)`.
		if _, ok := p.match(','); ok {
			if p.collectMode() {
				p.addRuleCandidate("table_hint")
				return nil, errCollecting
			}
			if p.cur.Type == ')' || p.cur.Type == tokEOF {
				return nil, p.unexpectedToken()
			}
		}
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	if len(hints) == 0 {
		// tableHintsBody holds at least one hint: WITH () is an error.
		return nil, p.newParseError(loc, "a table hint is required in WITH ()")
	}
	return &nodes.List{Items: hints}, nil
}

// parseOldForceIndex parses WITH (n), the deprecated index hint that holds one
// index in place of tableHints (simpleTableHints, oldForceIndex,
// bnf/TSql170.g). The current token is WITH.
func (p *Parser) parseOldForceIndex() (*nodes.List, error) {
	loc := p.pos()
	p.advance() // consume WITH
	p.advance() // consume (
	idx, err := p.parseIndexValue()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{&nodes.TableHint{
		Name:          "INDEX",
		IndexValues:   &nodes.List{Items: []nodes.Node{idx}},
		OldForceIndex: true,
		Loc:           nodes.Loc{Start: loc, End: p.prevEnd()},
	}}}, nil
}

// parseTableHint parses a single table hint.
func (p *Parser) parseTableHint() (*nodes.TableHint, error) {
	loc := p.pos()

	// INDEX ( index [ ,...n ] ) or INDEX = index (indexTableHint, TSql160.g).
	// The reference page writes INDEX = ( index ), which SQL Server refuses
	// (Msg 102, measured, compat.tsv).
	if p.cur.Type == kwINDEX {
		p.advance()
		var indexes []nodes.Node
		var err error
		if _, ok := p.match('='); ok {
			var index nodes.Node
			index, err = p.parseIndexValue()
			indexes = []nodes.Node{index}
		} else if _, err = p.expect('('); err == nil {
			if indexes, err = p.parseCommaList(')', commaListStrict, p.parseIndexValue); err == nil {
				_, err = p.expect(')')
			}
		}
		if err != nil {
			return nil, err
		}
		return &nodes.TableHint{
			Name:        "INDEX",
			IndexValues: &nodes.List{Items: indexes},
			Loc:         nodes.Loc{Start: loc, End: p.prevEnd()},
		}, nil
	}

	// Check for keyword-based hints that are lexer keywords
	switch p.cur.Type {
	case kwHOLDLOCK:
		p.advance()
		return &nodes.TableHint{Name: "HOLDLOCK", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
	case kwNOLOCK:
		p.advance()
		return &nodes.TableHint{Name: "NOLOCK", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
	case kwNOWAIT:
		p.advance()
		return &nodes.TableHint{Name: "NOWAIT", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
	}

	// All remaining hints are identifiers (not lexer keywords). SQL Server
	// takes them only undelimited: WITH ([READPAST]) and ("ROWLOCK") are
	// errors, as in ScriptDOM's simpleTableHint (bnf/TSql170.g).
	if !p.isIdentLike() || p.isDelimited(p.cur) {
		return nil, nil
	}

	name := strings.ToUpper(p.cur.Str)
	switch name {
	case "FORCESEEK":
		p.advance()
		hint := &nodes.TableHint{
			Name: "FORCESEEK",
			Loc:  nodes.Loc{Start: loc, End: -1},
		}
		// Optional: FORCESEEK ( index_value ( col1, col2, ... ) )
		if p.cur.Type == '(' {
			p.advance()
			// index value
			idxVal, err := p.parseIndexValue()
			if err != nil {
				return nil, err
			}
			hint.IndexValues = &nodes.List{Items: []nodes.Node{idxVal}}
			// ( column [ ,...n ] ), which SQL Server requires
			if _, err := p.expect('('); err != nil {
				return nil, err
			}
			cols, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
				colName, ok := p.parseIdentifier()
				if !ok {
					return nil, p.unexpectedToken()
				}
				return &nodes.String{Str: colName}, nil
			})
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			hint.ForceSeekColumns = &nodes.List{Items: cols}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
		}
		hint.Loc.End = p.prevEnd()
		return hint, nil

	case "SPATIAL_WINDOW_MAX_CELLS":
		p.advance()
		hint := &nodes.TableHint{
			Name: "SPATIAL_WINDOW_MAX_CELLS",
			Loc:  nodes.Loc{Start: loc, End: -1},
		}
		if _, ok := p.match('='); ok {
			// literalTableHint holds SPATIAL_WINDOW_MAX_CELLS = <integer>.
			var err error
			hint.IntValue, err = p.parsePrimary()
			if err != nil {
				return nil, err
			}
			if hint.IntValue == nil {
				return nil, p.newParseError(p.pos(), "SPATIAL_WINDOW_MAX_CELLS takes a value")
			}
		}
		hint.Loc.End = p.prevEnd()
		return hint, nil

	case "FORCESCAN", "NOEXPAND",
		"PAGLOCK", "READCOMMITTED", "READCOMMITTEDLOCK",
		"READPAST", "READUNCOMMITTED", "REPEATABLEREAD",
		"ROWLOCK", "SERIALIZABLE", "SNAPSHOT",
		"TABLOCK", "TABLOCKX", "UPDLOCK", "XLOCK",
		"KEEPIDENTITY", "KEEPDEFAULTS", "IGNORE_CONSTRAINTS", "IGNORE_TRIGGERS":
		p.advance()
		return &nodes.TableHint{Name: name, Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil

	default:
		return nil, nil
	}
}

// parseIndexValue parses an index value: a name, or a number of 32 bits.
func (p *Parser) parseIndexValue() (nodes.Node, error) {
	if p.cur.Type == tokICONST {
		if p.cur.Ival < 0 || p.cur.Ival > math.MaxInt32 {
			return nil, p.syntaxErrorAtCur()
		}
		val := &nodes.Integer{Ival: p.cur.Ival}
		p.advance()
		return val, nil
	}
	if name, ok := p.parseIdentifier(); ok {
		return &nodes.String{Str: name}, nil
	}
	return nil, p.syntaxErrorAtCur()
}

// queryHintForceDisableSuffix defines valid suffixes after FORCE/DISABLE in query hints.
// FORCE ORDER is handled separately; the remaining are EXTERNALPUSHDOWN and SCALEOUTEXECUTION.
var queryHintForceDisableSuffix = newOptionSet().withIdents(
	"EXTERNALPUSHDOWN",
	"SCALEOUTEXECUTION",
)

// queryHintUseHintNames are the names USE HINT takes: sys.dm_exec_valid_use_hints
// on the pinned server (../testdata/pins.tsv).
var queryHintUseHintNames = map[string]bool{
	"ASSUME_FULL_INDEPENDENCE_FOR_FILTER_ESTIMATES": true, "ASSUME_JOIN_PREDICATE_DEPENDS_ON_FILTERS": true,
	"ASSUME_MIN_SELECTIVITY_FOR_FILTER_ESTIMATES": true, "ASSUME_PARTIAL_CORRELATION_FOR_FILTER_ESTIMATES": true,
	"DISABLE_BATCH_MODE_ADAPTIVE_JOINS": true, "DISABLE_BATCH_MODE_MEMORY_GRANT_FEEDBACK": true,
	"DISABLE_CE_FEEDBACK": true, "DISABLE_DEFERRED_COMPILATION_TV": true, "DISABLE_DOP_FEEDBACK": true,
	"DISABLE_INTERLEAVED_EXECUTION_TVF": true, "DISABLE_MEMORY_GRANT_FEEDBACK_PERSISTENCE": true,
	"DISABLE_OPTIMIZED_NESTED_LOOP": true, "DISABLE_OPTIMIZED_PLAN_FORCING": true, "DISABLE_OPTIMIZER_ROWGOAL": true,
	"DISABLE_PARAMETER_SNIFFING": true, "DISABLE_ROW_MODE_MEMORY_GRANT_FEEDBACK": true,
	"DISABLE_TSQL_SCALAR_UDF_INLINING": true, "DISALLOW_BATCH_MODE": true, "ENABLE_HIST_AMENDMENT_FOR_ASC_KEYS": true,
	"ENABLE_QUERY_OPTIMIZER_HOTFIXES": true, "FORCE_DEFAULT_CARDINALITY_ESTIMATION": true,
	"FORCE_LEGACY_CARDINALITY_ESTIMATION": true, "QUERY_OPTIMIZER_COMPATIBILITY_LEVEL_100": true,
	"QUERY_OPTIMIZER_COMPATIBILITY_LEVEL_110": true, "QUERY_OPTIMIZER_COMPATIBILITY_LEVEL_120": true,
	"QUERY_OPTIMIZER_COMPATIBILITY_LEVEL_130": true, "QUERY_OPTIMIZER_COMPATIBILITY_LEVEL_140": true,
	"QUERY_OPTIMIZER_COMPATIBILITY_LEVEL_150": true, "QUERY_OPTIMIZER_COMPATIBILITY_LEVEL_160": true,
	"QUERY_OPTIMIZER_COMPATIBILITY_LEVEL_170": true, "QUERY_PLAN_PROFILE": true,
}

// queryHintParameterizationMode defines valid modes after PARAMETERIZATION.
var queryHintParameterizationMode = newOptionSet().withIdents(
	"SIMPLE",
	"FORCED",
)

// queryHintDefaultNames defines valid hint names for the default (name = value) path
// in OPTION clauses. These are hints from SqlScriptDOM that are not handled by
// dedicated switch cases (RECOMPILE, OPTIMIZE, LOOP/HASH/MERGE, CONCAT, ORDER,
// FORCE, MAXDOP, MAXRECURSION, FAST, QUERYTRACEON, EXPAND, KEEP, KEEPFIXED,
// ROBUST, PARAMETERIZATION, USE, DISABLE, TABLE are all handled above).
//
// From MonoOptimizerHintHelper: IGNORE_NONCLUSTERED_COLUMNSTORE_INDEX, NO_PERFORMANCE_SPOOL
// From IntegerOptimizerHintHelper: CARDINALITY_TUNER_LIMIT
// From DoubleOptimizerHintHelper: MAX_GRANT_PERCENT, MIN_GRANT_PERCENT
// From StringOptimizerHintHelper: LABEL
// From PlanOptimizerHintHelper: SHRINKDB, ALTERCOLUMN, CHECKCONSTRAINTS
var queryHintDefaultNames = newOptionSet().withIdents(
	"IGNORE_NONCLUSTERED_COLUMNSTORE_INDEX",
	"NO_PERFORMANCE_SPOOL",
	"CARDINALITY_TUNER_LIMIT",
	"MAX_GRANT_PERCENT",
	"MIN_GRANT_PERCENT",
	"LABEL",
	"SHRINKDB",
	"ALTERCOLUMN",
	"CHECKCONSTRAINTS",
)

// parseOptionClause parses OPTION ( query_hint [,...n] ).
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/option-clause-transact-sql
//
//	OPTION ( query_hint [ ,...n ] )
//
//	query_hint ::=
//	    { HASH | ORDER } GROUP
//	  | { CONCAT | HASH | MERGE } UNION
//	  | { LOOP | MERGE | HASH } JOIN
//	  | EXPAND VIEWS
//	  | FAST number_rows
//	  | FORCE ORDER
//	  | { FORCE | DISABLE } EXTERNALPUSHDOWN
//	  | { FORCE | DISABLE } SCALEOUTEXECUTION
//	  | IGNORE_NONCLUSTERED_COLUMNSTORE_INDEX
//	  | KEEP PLAN
//	  | KEEPFIXED PLAN
//	  | MAX_GRANT_PERCENT = percent
//	  | MIN_GRANT_PERCENT = percent
//	  | MAXDOP number_of_processors
//	  | MAXRECURSION number
//	  | NO_PERFORMANCE_SPOOL
//	  | OPTIMIZE FOR ( @variable_name { UNKNOWN | = literal } [ , ...n ] )
//	  | OPTIMIZE FOR UNKNOWN
//	  | PARAMETERIZATION { SIMPLE | FORCED }
//	  | QUERYTRACEON trace_flag
//	  | RECOMPILE
//	  | ROBUST PLAN
//	  | USE HINT ( 'hint_name' [ , ...n ] )
//	  | USE PLAN N'xml_plan'
//	  | TABLE HINT ( exposed_object_name [ , hint [ , ...n ] ] )
func (p *Parser) parseOptionClause() (*nodes.List, error) {
	p.advance() // consume OPTION
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Completion: inside OPTION (...) → query hint keywords
	if p.collectMode() {
		p.addRuleCandidate("query_hint")
		return nil, errCollecting
	}

	var hints []nodes.Node
	for {
		hint, err := p.parseQueryHint()
		if err != nil {
			return nil, err
		}
		hints = append(hints, hint)
		if _, ok := p.match(','); !ok {
			break
		}
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	if len(hints) == 0 {
		return nil, nil
	}
	return &nodes.List{Items: hints}, nil
}

// parseQueryHint parses a single query hint within an OPTION clause.
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/hints-transact-sql-query
//
//	query_hint ::=
//	    { HASH | ORDER } GROUP
//	  | { CONCAT | HASH | MERGE } UNION
//	  | { LOOP | MERGE | HASH } JOIN
//	  | EXPAND VIEWS
//	  | FAST number_rows
//	  | FORCE ORDER
//	  | { FORCE | DISABLE } EXTERNALPUSHDOWN
//	  | { FORCE | DISABLE } SCALEOUTEXECUTION
//	  | IGNORE_NONCLUSTERED_COLUMNSTORE_INDEX
//	  | KEEP PLAN
//	  | KEEPFIXED PLAN
//	  | MAX_GRANT_PERCENT = percent
//	  | MIN_GRANT_PERCENT = percent
//	  | MAXDOP number_of_processors
//	  | MAXRECURSION number
//	  | NO_PERFORMANCE_SPOOL
//	  | OPTIMIZE FOR ( @variable_name { UNKNOWN | = literal } [ , ...n ] )
//	  | OPTIMIZE FOR UNKNOWN
//	  | PARAMETERIZATION { SIMPLE | FORCED }
//	  | QUERYTRACEON trace_flag
//	  | RECOMPILE
//	  | ROBUST PLAN
//	  | USE HINT ( 'hint_name' [ , ...n ] )
//	  | USE PLAN N'xml_plan'
//	  | TABLE HINT ( exposed_object_name [ , <table_hint> [ , ...n ] ] )
func (p *Parser) parseQueryHint() (nodes.Node, error) {
	loc := p.pos()

	switch {
	case p.cur.Type == kwRECOMPILE:
		p.advance()
		return &nodes.QueryHint{Kind: "RECOMPILE", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil

	case p.cur.Type == kwOPTIMIZE:
		p.advance()
		if p.cur.Type == kwFOR {
			p.advance()
			if p.cur.Type == kwUNKNOWN {
				p.advance()
				return &nodes.QueryHint{Kind: "OPTIMIZE FOR UNKNOWN", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
			}
			if p.cur.Type == '(' {
				p.advance()
				var params []nodes.Node
				for {
					param, err := p.parseOptimizeForParam()
					if err != nil {
						return nil, err
					}
					if param == nil {
						return nil, p.syntaxErrorAtCur()
					}
					params = append(params, param)
					if _, ok := p.match(','); !ok {
						break
					}
				}
				if _, err := p.expect(')'); err != nil {
					return nil, err
				}
				hint := &nodes.QueryHint{Kind: "OPTIMIZE FOR", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}
				if len(params) > 0 {
					hint.Params = &nodes.List{Items: params}
				}
				return hint, nil
			}
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwLOOP || p.cur.Type == kwHASH || p.cur.Type == kwMERGE:
		prefix := strings.ToUpper(p.cur.Str)
		p.advance()
		if p.cur.Type == kwJOIN {
			p.advance()
			return &nodes.QueryHint{Kind: prefix + " JOIN", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		} else if p.cur.Type == kwUNION {
			p.advance()
			return &nodes.QueryHint{Kind: prefix + " UNION", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		} else if p.cur.Type == kwGROUP {
			p.advance()
			return &nodes.QueryHint{Kind: prefix + " GROUP", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwCONCAT:
		p.advance()
		if p.cur.Type == kwUNION {
			p.advance()
			return &nodes.QueryHint{Kind: "CONCAT UNION", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwORDER:
		p.advance()
		if p.cur.Type == kwGROUP {
			p.advance()
			return &nodes.QueryHint{Kind: "ORDER GROUP", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwFORCE:
		p.advance()
		if p.cur.Type == kwORDER {
			p.advance()
			return &nodes.QueryHint{Kind: "FORCE ORDER", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		} else if p.isValidOption(queryHintForceDisableSuffix) {
			suffix := strings.ToUpper(p.cur.Str)
			p.advance()
			return &nodes.QueryHint{Kind: "FORCE " + suffix, Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwMAXDOP:
		p.advance()
		hint := &nodes.QueryHint{Kind: "MAXDOP", Loc: nodes.Loc{Start: loc, End: -1}}
		if p.cur.Type != tokICONST {
			return nil, p.syntaxErrorAtCur()
		}
		{
			var err error
			hint.Value, err = p.parsePrimary()
			if err != nil {
				return nil, err
			}
		}
		hint.Loc.End = p.prevEnd()
		return hint, nil

	case p.cur.Type == kwMAXRECURSION:
		p.advance()
		hint := &nodes.QueryHint{Kind: "MAXRECURSION", Loc: nodes.Loc{Start: loc, End: -1}}
		if p.cur.Type != tokICONST {
			return nil, p.syntaxErrorAtCur()
		}
		{
			var err error
			hint.Value, err = p.parsePrimary()
			if err != nil {
				return nil, err
			}
		}
		hint.Loc.End = p.prevEnd()
		return hint, nil

	case p.cur.Type == kwFAST:
		p.advance()
		hint := &nodes.QueryHint{Kind: "FAST", Loc: nodes.Loc{Start: loc, End: -1}}
		if p.cur.Type != tokICONST {
			return nil, p.syntaxErrorAtCur()
		}
		{
			var err error
			hint.Value, err = p.parsePrimary()
			if err != nil {
				return nil, err
			}
		}
		hint.Loc.End = p.prevEnd()
		return hint, nil

	case p.cur.Type == kwQUERYTRACEON:
		p.advance()
		hint := &nodes.QueryHint{Kind: "QUERYTRACEON", Loc: nodes.Loc{Start: loc, End: -1}}
		if p.cur.Type != tokICONST {
			return nil, p.syntaxErrorAtCur()
		}
		{
			var err error
			hint.Value, err = p.parsePrimary()
			if err != nil {
				return nil, err
			}
		}
		hint.Loc.End = p.prevEnd()
		return hint, nil

	case p.cur.Type == kwEXPAND:
		p.advance()
		if p.cur.Type == kwVIEWS {
			p.advance()
			return &nodes.QueryHint{Kind: "EXPAND VIEWS", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwKEEP:
		p.advance()
		if p.cur.Type == kwPLAN {
			p.advance()
			return &nodes.QueryHint{Kind: "KEEP PLAN", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwKEEPFIXED:
		p.advance()
		if p.cur.Type == kwPLAN {
			p.advance()
			return &nodes.QueryHint{Kind: "KEEPFIXED PLAN", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwROBUST:
		p.advance()
		if p.cur.Type == kwPLAN {
			p.advance()
			return &nodes.QueryHint{Kind: "ROBUST PLAN", Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwPARAMETERIZATION:
		p.advance()
		hint := &nodes.QueryHint{Kind: "PARAMETERIZATION", Loc: nodes.Loc{Start: loc, End: -1}}
		if !p.isValidOption(queryHintParameterizationMode) {
			return nil, p.syntaxErrorAtCur()
		}
		hint.StrValue = strings.ToUpper(p.cur.Str)
		p.advance()
		hint.Loc.End = p.prevEnd()
		return hint, nil

	case p.cur.Type == kwUSE:
		p.advance()
		if p.cur.Type == kwHINT {
			p.advance()
			hint := &nodes.QueryHint{Kind: "USE HINT", Loc: nodes.Loc{Start: loc, End: -1}}
			// USE HINT ( 'name' [ ,...n ] ): one name at least, each one
			// SQL Server knows (Msg 10794 otherwise).
			if _, err := p.expect('('); err != nil {
				return nil, err
			}
			var hintNames []nodes.Node
			for {
				if (p.cur.Type != tokSCONST && p.cur.Type != tokNSCONST) || !queryHintUseHintNames[strings.ToUpper(p.cur.Str)] {
					return nil, p.syntaxErrorAtCur()
				}
				hintNames = append(hintNames, &nodes.String{Str: p.cur.Str})
				p.advance()
				if _, ok := p.match(','); !ok {
					break
				}
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			hint.Params = &nodes.List{Items: hintNames}
			hint.Loc.End = p.prevEnd()
			return hint, nil
		} else if p.cur.Type == kwPLAN {
			p.advance()
			hint := &nodes.QueryHint{Kind: "USE PLAN", Loc: nodes.Loc{Start: loc, End: -1}}
			if p.cur.Type != tokNSCONST && p.cur.Type != tokSCONST {
				return nil, p.syntaxErrorAtCur()
			}
			hint.StrValue = p.cur.Str
			p.advance()
			hint.Loc.End = p.prevEnd()
			return hint, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwDISABLE:
		p.advance()
		if p.isValidOption(queryHintForceDisableSuffix) {
			suffix := strings.ToUpper(p.cur.Str)
			p.advance()
			return &nodes.QueryHint{Kind: "DISABLE " + suffix, Loc: nodes.Loc{Start: loc, End: p.prevEnd()}}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case p.cur.Type == kwTABLE:
		p.advance()
		if p.cur.Type == kwHINT {
			p.advance()
			hint := &nodes.QueryHint{Kind: "TABLE HINT", Loc: nodes.Loc{Start: loc, End: -1}}
			if p.cur.Type != '(' {
				return nil, p.syntaxErrorAtCur()
			}
			{
				p.advance()
				// Parse exposed_object_name as a TableRef
				var err error
				hint.TableName, err = p.parseTableRef()
				if err != nil {
					return nil, err
				}
				if hint.TableName == nil {
					return nil, p.syntaxErrorAtCur()
				}
				// After the table reference, zero-or-more hints may follow, each
				// introduced by a leading comma. When the first comma is present
				// the tail is a normal strict comma-separated list terminated by
				// ')' — empty slots and trailing commas are rejected.
				if _, ok := p.match(','); ok {
					hints, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
						th, err := p.parseTableHint()
						if err != nil {
							return nil, err
						}
						if th == nil {
							return nil, p.unexpectedToken()
						}
						return th, nil
					})
					if err != nil {
						return nil, err
					}
					hint.TableHints = &nodes.List{Items: hints}
				}
				if _, err := p.expect(')'); err != nil {
					return nil, err
				}
			}
			hint.Loc.End = p.prevEnd()
			return hint, nil
		}
		return nil, p.syntaxErrorAtCur()

	default:
		// Known hint with name = value pattern (e.g., MAX_GRANT_PERCENT = 10)
		if p.isValidOption(queryHintDefaultNames) {
			name := strings.ToUpper(p.cur.Str)
			p.advance()
			hint := &nodes.QueryHint{Kind: name, Loc: nodes.Loc{Start: loc, End: -1}}
			if p.cur.Type == '=' {
				p.advance()
				var err error
				hint.Value, err = p.parsePrimary()
				if err != nil {
					return nil, err
				}
				if hint.Value == nil {
					return nil, p.syntaxErrorAtCur()
				}
			}
			hint.Loc.End = p.prevEnd()
			return hint, nil
		}
		return nil, p.syntaxErrorAtCur()
	}
}

// parseOptimizeForParam parses a single OPTIMIZE FOR parameter.
//
//	@variable_name { UNKNOWN | = literal_constant }
func (p *Parser) parseOptimizeForParam() (*nodes.OptimizeForParam, error) {
	if p.cur.Type != tokVARIABLE {
		return nil, nil
	}
	loc := p.pos()
	param := &nodes.OptimizeForParam{
		Variable: p.cur.Str,
		Loc:      nodes.Loc{Start: loc, End: -1},
	}
	p.advance()
	// @variable { UNKNOWN | = possibleNegativeConstant }, one of them
	// required (variableValuePair, TSql160.g:21910). SQL Server takes a
	// negative number and refuses a variable as the value (Msg 320).
	if p.cur.Type == '=' {
		p.advance()
		var err error
		param.Value, err = p.parsePossibleNegativeConstant(false)
		if err != nil {
			return nil, err
		}
	} else if p.cur.Type == kwUNKNOWN {
		param.Unknown = true
		p.advance()
	} else {
		return nil, p.syntaxErrorAtCur()
	}
	param.Loc.End = p.prevEnd()
	return param, nil
}
