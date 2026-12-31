package parser

import (
	"slices"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// SELECT statement parser
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Query-expression wrappers (SELECT + optional set operators)
// ---------------------------------------------------------------------------

// parseQueryExpr parses a SELECT statement optionally followed by set
// operators (UNION/EXCEPT/MINUS/INTERSECT). Returns either a bare
// *SelectStmt or a *SetOperationStmt wrapping chained SELECTs.
//
// Also handles the case where the query starts with ( SELECT ... ), i.e.
// a parenthesized SELECT as the leftmost operand in a set-op chain.
func (p *Parser) parseQueryExpr() (ast.Node, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	start := p.cur.Loc.Start
	switch {
	case p.curIs('('):
		sub, err := p.parseSubquery()
		if err != nil {
			return nil, err
		}
		return p.parseSetOpChain(sub.Query, start, true)
	case p.curIs(kwWITH):
		return p.parseWithQueryExpr()
	default:
		left, err := p.parseSelectStmt()
		if err != nil {
			return nil, err
		}
		return p.parseSetOpChain(left, start, false)
	}
}

// parseWithQueryExpr parses WITH ... and the query it belongs to.
func (p *Parser) parseWithQueryExpr() (ast.Node, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	start := p.cur.Loc.Start
	recursive, err := p.parseWithKeyword()
	if err != nil {
		return nil, err
	}
	ctes, err := p.parseCTEList(recursive)
	if err != nil {
		return nil, err
	}
	return p.parseWithBody(ctes, start)
}

// parseWithBody parses the query after a WITH list. ctes is the list, and start
// where its WITH is.
func (p *Parser) parseWithBody(ctes []*ast.CTE, start int) (ast.Node, error) {
	if p.curIs('(') {
		query, err := p.parseQueryExpr()
		if err != nil {
			return nil, err
		}
		return &ast.QueryExpr{
			With:  ctes,
			Query: query,
			Loc:   ast.Loc{Start: start, End: p.prev.Loc.End},
		}, nil
	}
	stmt, err := p.parseSelectStmt()
	if err != nil {
		return nil, err
	}
	stmt.With = ctes
	stmt.Loc.Start = ctes[0].Loc.Start
	return p.parseSetOpChain(stmt, start, false)
}

// parseQueryStmt parses a query that is a statement of its own, which alone
// can lock what it reads:
//
//	<query> [ FOR UPDATE [ NOWAIT | WAIT <seconds> ] ]
//
// https://docs.snowflake.com/en/sql-reference/constructs/for-update
func (p *Parser) parseQueryStmt() (ast.Node, error) {
	start := p.cur.Loc.Start
	query, err := p.parseQueryExpr()
	if err != nil {
		return nil, err
	}
	return p.parseForUpdate(query, start)
}

// parseForUpdate parses the optional FOR UPDATE of query, which starts at start.
func (p *Parser) parseForUpdate(query ast.Node, start int) (ast.Node, error) {
	if !p.curIs(kwFOR) {
		return query, nil
	}
	forUpdate := &ast.ForUpdateClause{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if _, err := p.expect(kwUPDATE); err != nil {
		return nil, err
	}
	switch {
	case p.acceptWords("NOWAIT"):
		forUpdate.Nowait = true
	case p.acceptWords("WAIT"):
		if !p.curIs(tokInt) && !p.curIs('?') && !p.curIs(':') {
			return nil, p.syntaxErrorAtCur()
		}
		wait, err := p.parsePrimaryExpr()
		if err != nil {
			return nil, err
		}
		forUpdate.Wait = wait
	}
	forUpdate.Loc.End = p.prev.Loc.End
	return &ast.QueryExpr{
		Query:     query,
		ForUpdate: forUpdate,
		Loc:       ast.Loc{Start: start, End: p.prev.Loc.End},
	}, nil
}

// parseSetOpChain parses the UNION/EXCEPT/MINUS/INTERSECT operands after left
// into a left-associative SetOperationStmt chain, and the ORDER BY and the limit
// after a last operand in parentheses. start is where the query starts, and
// leftParen reports whether left was parenthesized.
func (p *Parser) parseSetOpChain(left ast.Node, start int, leftParen bool) (ast.Node, error) {
	last, lastParen := left, leftParen
	// A set operation takes an operand's ORDER BY or limit only in parentheses.
	//
	// https://docs.snowflake.com/en/sql-reference/operators-query
	for lastParen || !hasQueryTail(last) {
		op, all, byName, ok := p.tryParseSetOp()
		if !ok {
			break
		}
		// The right side may be parenthesized: (SELECT ...)
		var right ast.Node
		lastParen = p.curIs('(')
		if lastParen {
			sub, err := p.parseSubquery()
			if err != nil {
				return nil, err
			}
			right = sub.Query
		} else {
			sel, err := p.parseSelectStmt()
			if err != nil {
				return nil, err
			}
			right = sel
		}
		left = &ast.SetOperationStmt{
			Op:        op,
			All:       all,
			ByName:    byName,
			Left:      left,
			Right:     right,
			LeftParen: leftParen,
			Loc:       ast.Loc{Start: start, End: p.prev.Loc.End},
		}
		last, leftParen = right, false
	}
	if !lastParen || !p.startsQueryTail() {
		return left, nil
	}

	query := &ast.QueryExpr{With: p.takeWith(left), Query: left, Loc: ast.Loc{Start: start}}
	var err error
	if query.OrderBy, err = p.parseOrderByClause(); err != nil {
		return nil, err
	}
	if err := p.parseLimitOffsetFetch(&query.Limit, &query.Offset, &query.Fetch); err != nil {
		return nil, err
	}
	query.Loc.End = p.prev.Loc.End
	return query, nil
}

// takeWith takes the WITH that leads query off it, for the ORDER BY and the
// limit after query to see too. The WITH of a first operand in parentheses
// ends with them.
//
// https://docs.snowflake.com/en/sql-reference/constructs/with
func (p *Parser) takeWith(query ast.Node) []*ast.CTE {
	var operations []*ast.SetOperationStmt
	for op, ok := query.(*ast.SetOperationStmt); ok; op, ok = query.(*ast.SetOperationStmt) {
		if op.LeftParen {
			return nil
		}
		operations = append(operations, op)
		query = op.Left
	}
	var with []*ast.CTE
	var loc *ast.Loc
	switch q := query.(type) {
	case *ast.SelectStmt:
		with, q.With, loc = q.With, nil, &q.Loc
	case *ast.QueryExpr:
		with, q.With, loc = q.With, nil, &q.Loc
	}
	if len(with) == 0 {
		return nil
	}
	// The query starts at the token after the last CTE.
	end := with[len(with)-1].Loc.End
	loc.Start = end + NewLexer(p.input[end-p.base:]).NextToken().Loc.Start
	for _, op := range operations {
		op.Loc.Start = loc.Start
	}
	return with
}

// startsSetOp reports whether cur is a set operator.
func (p *Parser) startsSetOp() bool {
	return p.curIs(kwUNION) || p.curIs(kwEXCEPT) || p.curIs(kwMINUS) || p.curIs(kwINTERSECT)
}

// startsQueryTail reports whether cur starts an ORDER BY or a limit.
func (p *Parser) startsQueryTail() bool {
	return p.curIs(kwORDER) || p.curIs(kwLIMIT) || p.curIs(kwOFFSET) || p.curIs(kwFETCH)
}

// hasQueryTail reports whether query ends with an ORDER BY or a limit.
func hasQueryTail(query ast.Node) bool {
	sel, ok := query.(*ast.SelectStmt)
	return ok && (len(sel.OrderBy) > 0 || sel.Limit != nil || sel.Offset != nil || sel.Fetch != nil)
}

// tryParseSetOp checks if the current token starts a set operator.
// Returns (op, all, byName, ok). Consumes the operator tokens on match.
func (p *Parser) tryParseSetOp() (ast.SetOp, bool, bool, bool) {
	switch {
	case p.curIs(kwUNION):
		p.advance() // consume UNION
		all := false
		byName := false
		if p.curIs(kwALL) {
			all = true
			p.advance() // consume ALL
		} else if p.curIs(kwDISTINCT) {
			p.advance() // consume DISTINCT, the default
		}
		// UNION [ALL | DISTINCT] BY NAME — Snowflake-specific
		if p.curIs(kwBY) {
			if p.nextIs(kwNAME) {
				p.advance() // consume BY
				p.advance() // consume NAME
				byName = true
			}
		}
		return ast.SetOpUnion, all, byName, true
	case p.curIs(kwEXCEPT):
		p.advance() // consume EXCEPT
		return ast.SetOpExcept, false, false, true
	case p.curIs(kwMINUS):
		p.advance() // consume MINUS (alias for EXCEPT in Snowflake)
		return ast.SetOpExcept, false, false, true
	case p.curIs(kwINTERSECT):
		p.advance() // consume INTERSECT
		return ast.SetOpIntersect, false, false, true
	}
	return 0, false, false, false
}

// ---------------------------------------------------------------------------
// SELECT statement parser
// ---------------------------------------------------------------------------

// parseSelectStmt parses a SELECT statement:
//
//	SELECT [DISTINCT|ALL] [TOP n] target_list
//	  [INTO :variable [, ...]]
//	  [FROM table_refs]
//	  [WHERE expr]
//	  [GROUP BY ...]
//	  [HAVING expr]
//	  [QUALIFY expr]
//	  [ORDER BY ...]
//	  [LIMIT n [OFFSET n]]
//	  [FETCH [FIRST|NEXT] n [ROW|ROWS] [ONLY]]
func (p *Parser) parseSelectStmt() (*ast.SelectStmt, error) {
	if p.startsTableQuery() {
		return p.parseTableQuery()
	}
	selectTok, err := p.expect(kwSELECT)
	if err != nil {
		return nil, err
	}

	stmt := &ast.SelectStmt{
		Loc: ast.Loc{Start: selectTok.Loc.Start},
	}

	// DISTINCT / ALL
	if p.curIs(kwDISTINCT) {
		p.advance()
		stmt.Distinct = true
	} else if p.curIs(kwALL) {
		p.advance()
		stmt.All = true
	}

	// TOP n. TOP is a non-reserved keyword with no limitation on its use, so
	// it names a column wherever no count follows it: `SELECT top FROM t`
	// reads a select item named top, and only `SELECT TOP <n>` is the clause.
	// https://docs.snowflake.com/en/sql-reference/reserved-keywords
	// https://docs.snowflake.com/en/sql-reference/sql/select
	if p.curIs(kwTOP) && p.startsTopCount() {
		p.advance() // consume TOP
		topExpr, err := p.parsePrimaryExpr()
		if err != nil {
			return nil, err
		}
		stmt.Top = topExpr
	}

	// SELECT list
	targets, err := p.parseSelectList()
	if err != nil {
		return nil, err
	}
	stmt.Targets = targets

	// INTO :a, :b sets variables in Snowflake Scripting.
	// https://docs.snowflake.com/en/developer-guide/snowflake-scripting/variables
	if p.curIs(kwINTO) {
		if stmt.Into, err = p.parseIntoVariables(); err != nil {
			return nil, err
		}
	}

	// FROM clause
	if p.curIs(kwFROM) {
		p.advance() // consume FROM
		from, err := p.parseFromClause()
		if err != nil {
			return nil, err
		}
		stmt.From = from
	}

	// WHERE clause
	if p.curIs(kwWHERE) {
		p.advance() // consume WHERE
		where, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		stmt.Where = where
	}

	// GROUP BY clause
	if p.curIs(kwGROUP) {
		groupBy, err := p.parseGroupByClause()
		if err != nil {
			return nil, err
		}
		stmt.GroupBy = groupBy
	}

	// HAVING clause
	if p.curIs(kwHAVING) {
		p.advance() // consume HAVING
		having, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		stmt.Having = having
	}

	// QUALIFY clause (Snowflake-specific)
	if p.curIs(kwQUALIFY) {
		p.advance() // consume QUALIFY
		qualify, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		stmt.Qualify = qualify
	}

	// START WITH ... CONNECT BY ... (hierarchical query). An account reads it
	// after GROUP BY, HAVING and QUALIFY, and none of them after it.
	if err := p.parseConnectBy(stmt); err != nil {
		return nil, err
	}

	if stmt.OrderBy, err = p.parseOrderByClause(); err != nil {
		return nil, err
	}

	// LIMIT / OFFSET / FETCH
	if err := p.parseLimitOffsetFetch(&stmt.Limit, &stmt.Offset, &stmt.Fetch); err != nil {
		return nil, err
	}

	// Set End location to the last consumed token.
	stmt.Loc.End = p.prev.Loc.End

	return stmt, nil
}

// startsQuery reports whether cur starts a query that is not in parentheses.
func (p *Parser) startsQuery() bool {
	return p.curIs(kwSELECT) || p.curIs(kwWITH) || p.startsTableQuery()
}

// startsParenQuery reports whether cur is a ( directly before a query.
func (p *Parser) startsParenQuery() bool {
	if !p.curIs('(') {
		return false
	}
	if !p.nextIs(kwTABLE) {
		return p.nextIs(kwSELECT) || p.nextIs(kwWITH)
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume (
	return p.startsTableQuery()
}

// startsTableQuery reports whether cur starts TABLE <name>. TABLE( calls a table
// function.
func (p *Parser) startsTableQuery() bool {
	return p.curIs(kwTABLE) && !p.nextIs('(')
}

// parseTableQuery parses the query that reads the whole of a table:
//
//	TABLE <name> [ { AT | BEFORE } ( ... ) ] [ ORDER BY ... ] [ LIMIT ... ]
//
// No page describes it: a real account runs it as SELECT * FROM <name>.
func (p *Parser) parseTableQuery() (*ast.SelectStmt, error) {
	table := p.advance() // consume TABLE
	if keywordReserved[p.cur.Type] && !reservedTableNames[p.cur.Type] {
		return nil, p.syntaxErrorAtCur()
	}
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	ref := &ast.TableRef{Name: name, Loc: name.Loc}
	if p.curIs(kwAT) || p.curIs(kwBEFORE) {
		if ref.TimeTravel, err = p.parseTimeTravelClause(); err != nil {
			return nil, err
		}
		ref.Loc.End = p.prev.Loc.End
	}
	stmt := &ast.SelectStmt{
		Table:   true,
		Targets: []*ast.SelectTarget{{Star: true, Loc: table.Loc}},
		From:    []ast.Node{ref},
		Loc:     ast.Loc{Start: table.Loc.Start},
	}
	if stmt.OrderBy, err = p.parseOrderByClause(); err != nil {
		return nil, err
	}
	if err := p.parseLimitOffsetFetch(&stmt.Limit, &stmt.Offset, &stmt.Fetch); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseIntoVariables parses INTO [ : ] <variable> [ , ... ]. cur is INTO.
func (p *Parser) parseIntoVariables() ([]ast.Ident, error) {
	p.advance() // consume INTO
	var vars []ast.Ident
	for {
		if p.curIs(':') {
			p.advance() // consume ':'
		}
		v, err := p.parseScriptName()
		if err != nil {
			return nil, err
		}
		vars = append(vars, v)
		if !p.curIs(',') {
			return vars, nil
		}
		p.advance() // consume ','
	}
}

// parseOrderByClause parses an optional ORDER BY.
func (p *Parser) parseOrderByClause() ([]*ast.OrderItem, error) {
	if !p.curIs(kwORDER) {
		return nil, nil
	}
	p.advance() // consume ORDER
	if _, err := p.expect(kwBY); err != nil {
		return nil, err
	}
	return p.parseOrderByAll()
}

// parseOrderByAll parses the terms of the ORDER BY of a query or of PIVOT, which may
// be ALL, every column of the SELECT list.
//
// https://docs.snowflake.com/en/sql-reference/constructs/order-by
func (p *Parser) parseOrderByAll() ([]*ast.OrderItem, error) {
	if !p.curIs(kwALL) {
		return p.parseOrderByList()
	}
	item := &ast.OrderItem{All: true, Loc: p.advance().Loc}
	return []*ast.OrderItem{item}, p.parseOrderItemModifiers(item)
}

// startsTopCount reports whether the TOP at cur begins TOP <n>, whose count is an
// integer, rather than a SELECT item named top: TOP :v reads a path of that column.
//
// https://docs.snowflake.com/en/sql-reference/constructs/top_n
func (p *Parser) startsTopCount() bool {
	return p.nextIs(tokInt)
}

// ---------------------------------------------------------------------------
// WITH ... SELECT (CTEs)
// ---------------------------------------------------------------------------

// parseWithKeyword parses WITH [RECURSIVE].
func (p *Parser) parseWithKeyword() (recursive bool, err error) {
	if _, err := p.expect(kwWITH); err != nil {
		return false, err
	}
	if p.curIs(kwRECURSIVE) {
		p.advance()
		return true, nil
	}
	return false, nil
}

// parseWithStmt parses a statement that starts with WITH: a query, or a CALL
// that can define its procedure in place.
//
//	WITH { <name> AS PROCEDURE ( ... ) RETURNS ... AS '<body>' | <cte> } [ , ... ]
//	  { <query> | CALL <name> ( ... ) [ INTO :<variable> ] }
//
// https://docs.snowflake.com/en/sql-reference/sql/call-with
func (p *Parser) parseWithStmt() (ast.Node, error) {
	start := p.cur.Loc.Start
	recursive, err := p.parseWithKeyword()
	if err != nil {
		return nil, err
	}
	var procedures []*ast.CreateRoutineStmt
	var ctes []*ast.CTE
	for {
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		if p.curIs(kwAS) && p.nextIs(kwPROCEDURE) {
			p.advance() // consume AS
			p.advance() // consume PROCEDURE
			proc := &ast.CreateRoutineStmt{
				Kind: ast.RoutineProcedure,
				Name: &ast.ObjectName{Name: name, Loc: name.Loc},
				Loc:  name.Loc,
			}
			if err := p.parseRoutineDefinition(proc); err != nil {
				return nil, err
			}
			procedures = append(procedures, proc)
		} else {
			cte, err := p.parseCTE(name, recursive)
			if err != nil {
				return nil, err
			}
			ctes = append(ctes, cte)
		}
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if procedures != nil || p.curIs(kwCALL) {
		if !p.curIs(kwCALL) {
			return nil, p.syntaxErrorAtCur()
		}
		node, err := p.parseCallStmt()
		if err != nil {
			return nil, err
		}
		call := node.(*ast.CallStmt)
		call.Procedures = procedures
		call.With = ctes
		call.Loc.Start = start
		return call, nil
	}
	query, err := p.parseWithBody(ctes, start)
	if err != nil {
		return nil, err
	}
	return p.parseForUpdate(query, start)
}

// parseCTEList parses a comma-separated list of CTEs.
func (p *Parser) parseCTEList(recursive bool) ([]*ast.CTE, error) {
	var ctes []*ast.CTE
	for {
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		cte, err := p.parseCTE(name, recursive)
		if err != nil {
			return nil, err
		}
		ctes = append(ctes, cte)
		if !p.curIs(',') {
			return ctes, nil
		}
		p.advance() // consume ','
	}
}

// parseCTE parses one CTE after its name: [(columns)] AS (SELECT ...)
func (p *Parser) parseCTE(name ast.Ident, recursive bool) (*ast.CTE, error) {
	cte := &ast.CTE{
		Name:      name,
		Recursive: recursive,
		Loc:       ast.Loc{Start: name.Loc.Start},
	}

	// Optional column list: (col1, col2, ...)
	if p.curIs('(') {
		p.advance() // consume '('
		for {
			col, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			cte.Columns = append(cte.Columns, col)
			if !p.curIs(',') {
				break
			}
			p.advance() // consume ','
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}

	// AS
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}

	// ( SELECT ... ) — the CTE body must be parenthesized
	sub, err := p.parseSubquery()
	if err != nil {
		return nil, err
	}
	cte.Query = sub.Query
	cte.Loc.End = sub.Loc.End

	return cte, nil
}

// parseValuesClause parses a VALUES query expression used as a row source:
//
//	VALUES (expr, …) [, (expr, …) …]
//
// It is reached from parsePrimarySource when a parenthesized derived table
// opens with VALUES (i.e. `( VALUES … )`). Row parsing is delegated to the
// shared parseValuesRows (the same code path INSERT uses); its loop makes
// progress only on a `, (` and so cannot spin. Rows need not be uniform in
// arity — Snowflake accepts ragged VALUES lists.
func (p *Parser) parseValuesClause() (ast.Node, error) {
	start := p.cur.Loc.Start
	rows, err := p.parseValuesRows()
	if err != nil {
		return nil, err
	}
	return &ast.ValuesClause{
		Rows: rows,
		Loc:  ast.Loc{Start: start, End: p.prev.Loc.End},
	}, nil
}

// ---------------------------------------------------------------------------
// SELECT list
// ---------------------------------------------------------------------------

// parseSelectList parses comma-separated SELECT targets.
//
// Snowflake permits a trailing comma right before the clause that follows the
// SELECT list (e.g. `SELECT a, b, FROM t`). After consuming a comma, if the
// next token terminates the list (FROM or another query clause, a `)`, `;`, or
// EOF) we stop without parsing — and erroring on — an empty target.
func (p *Parser) parseSelectList() ([]*ast.SelectTarget, error) {
	var targets []*ast.SelectTarget

	target, err := p.parseSelectTarget()
	if err != nil {
		return nil, err
	}
	targets = append(targets, target)

	for p.curIs(',') {
		p.advance() // consume ','
		if p.selectListTerminator() {
			// Trailing comma before a clause terminator — allowed.
			break
		}
		target, err = p.parseSelectTarget()
		if err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}

	return targets, nil
}

// selectListTerminator reports whether the current token ends the SELECT list.
// Used to accept a trailing comma: a comma immediately followed by one of these
// tokens is a permitted trailing comma rather than an empty list item. It is
// deliberately narrow — only genuine list-ending tokens — so a stray comma in
// the middle of the list (e.g. `SELECT a, , b`) still errors.
func (p *Parser) selectListTerminator() bool {
	switch {
	case p.curIs(tokEOF), p.curIs(')'), p.curIs(';'):
		return true
	case p.nextIs('.'): // a column of a table named OFFSET
		return false
	case p.curIs(kwFROM), p.curIs(kwWHERE), p.curIs(kwGROUP), p.curIs(kwHAVING), p.curIs(kwQUALIFY), p.curIs(kwORDER),
		p.curIs(kwLIMIT), p.curIs(kwOFFSET), p.curIs(kwFETCH), p.curIs(kwUNION), p.curIs(kwEXCEPT), p.curIs(kwMINUS), p.curIs(kwINTERSECT),
		p.curIs(kwINTO), p.curIs(kwSTART), p.curIs(kwCONNECT):
		return true
	}
	return false
}

// parseSelectTarget parses one item in the SELECT list:
//   - * [ILIKE 'pattern'] [EXCLUDE (col, ...)] [REPLACE (expr AS col, ...)] [RENAME (col AS alias, ...)]
//   - expr [AS alias]
func (p *Parser) parseSelectTarget() (*ast.SelectTarget, error) {
	startLoc := p.cur.Loc

	var expr ast.Node
	var err error
	if p.startsConnectByRoot() {
		expr, err = p.parseConnectByRoot()
	} else {
		expr, err = p.parseExprOrStar()
	}
	if err != nil {
		return nil, err
	}

	target := &ast.SelectTarget{
		Loc: ast.Loc{Start: startLoc.Start},
	}

	// Check if the expression is a star (* or qualifier.*)
	if _, ok := expr.(*ast.StarExpr); ok {
		target.Star = true
		target.Expr = expr
		if target.Ilike, err = p.parseStarIlike(); err != nil {
			return nil, err
		}

		// Then EXCLUDE where there is no ILIKE, REPLACE and RENAME, in that order.
		//   ILIKE '<pattern>'
		//   EXCLUDE <col> | EXCLUDE (<col>, ...)
		//   REPLACE (<expr> AS <col>, ...)
		//   RENAME <col> AS <alias> | RENAME (<col> AS <alias>, ...)
		if target.Ilike == nil && p.curIs(kwEXCLUDE) {
			p.advance() // consume EXCLUDE
			if target.Exclude, err = p.parseStarExclude(); err != nil {
				return nil, err
			}
		}
		if p.curIs(kwREPLACE) {
			p.advance() // consume REPLACE
			if err := p.parseStarReplace(target); err != nil {
				return nil, err
			}
		}
		if p.curIs(kwRENAME) {
			p.advance() // consume RENAME
			if err := p.parseStarRename(target); err != nil {
				return nil, err
			}
		}
		// ParseBestEffort drops what follows a statement, so a transform out of
		// order is an error here.
		switch {
		case p.curIs(kwILIKE), p.curIs(kwEXCLUDE), p.curIs(kwREPLACE), p.curIs(kwRENAME):
			return nil, &ParseError{
				Position: p.cur.Loc.Start, End: p.cur.Loc.End,
				Message: "star column-transforms must appear in ILIKE or EXCLUDE, REPLACE, RENAME order",
			}
		}
	} else {
		target.Expr = expr
	}

	// Check for optional alias (only for non-star targets, or after EXCLUDE)
	if !target.Star {
		alias, hasAlias := p.parseColumnAlias()
		if hasAlias {
			target.Alias = alias
		}
	}

	target.Loc.End = p.prev.Loc.End
	return target, nil
}

// startsConnectByRoot reports whether cur is the operator CONNECT_BY_ROOT, which
// starts an item of a SELECT list. Elsewhere, and before what is no operand, an
// account reads a name.
//
// https://docs.snowflake.com/en/sql-reference/constructs/connect-by
func (p *Parser) startsConnectByRoot() bool {
	if !p.curIsUnquotedWord("CONNECT_BY_ROOT") {
		return false
	}
	next := p.peekNext().Type
	switch next {
	case '-', '?', '{':
		return true
	case kwAS, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN, kwAND, kwOR, kwCOLLATE:
		return false
	}
	return next >= tokInt && next <= tokVariable || next >= 700 && !slices.Contains(afterAlias, next)
}

// parseConnectByRoot parses CONNECT_BY_ROOT <operand> and the operators after it.
func (p *Parser) parseConnectByRoot() (ast.Node, error) {
	start := p.advance().Loc.Start
	operand, err := p.parseExprPrec(bpUnary)
	if err != nil {
		return nil, err
	}
	root := &ast.UnaryExpr{Op: ast.UnaryConnectByRoot, Expr: operand, Loc: ast.Loc{Start: start, End: ast.NodeLoc(operand).End}}
	return p.parseInfix(root, bpNone+1)
}

// parseStarExclude parses the columns of a star's EXCLUDE, whose keyword has
// already been consumed: a single bare column or a parenthesized list.
//
//	EXCLUDE <col>
//	EXCLUDE (<col>, <col>, ...)
func (p *Parser) parseStarExclude() ([]ast.Ident, error) {
	if p.curIs('(') {
		return p.parseColumnNames()
	}
	col, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	return []ast.Ident{col}, nil
}

// parseStarRename parses the RENAME column-transform that may follow a star in
// a SELECT list. The RENAME keyword has already been consumed. Accepts either a
// single bare `col AS alias` or a parenthesized comma-separated list of them:
//
//	RENAME <col> AS <alias>
//	RENAME (<col> AS <alias>, <col> AS <alias>, ...)
func (p *Parser) parseStarRename(target *ast.SelectTarget) error {
	if p.curIs('(') {
		p.advance() // consume '('
		for {
			// Progress guard: the cursor must strictly advance each iteration.
			before := p.cur.Loc.Start
			pair, err := p.parseStarRenamePair()
			if err != nil {
				return err
			}
			target.Rename = append(target.Rename, pair)
			if !p.curIs(',') {
				break
			}
			p.advance() // consume ','
			if p.cur.Loc.Start <= before {
				return &ParseError{Position: p.cur.Loc.Start, End: p.cur.Loc.End, Message: "malformed RENAME list"}
			}
		}
		if _, err := p.expect(')'); err != nil {
			return err
		}
		return nil
	}
	// Single bare `col AS alias`.
	pair, err := p.parseStarRenamePair()
	if err != nil {
		return err
	}
	target.Rename = append(target.Rename, pair)
	return nil
}

// parseStarRenamePair parses one `<col> AS <alias>` pair of a RENAME transform.
// The AS keyword is required (Snowflake's documented syntax).
func (p *Parser) parseStarRenamePair() (ast.StarRename, error) {
	col, err := p.parseIdent()
	if err != nil {
		return ast.StarRename{}, err
	}
	if _, err := p.expect(kwAS); err != nil {
		return ast.StarRename{}, err
	}
	alias, err := p.parseIdent()
	if err != nil {
		return ast.StarRename{}, err
	}
	return ast.StarRename{Col: col, Alias: alias}, nil
}

// parseStarReplace parses the REPLACE column-transform that may follow a star
// in a SELECT list. The REPLACE keyword has already been consumed. Unlike
// EXCLUDE and RENAME, Snowflake documents only the parenthesized form (the
// replacement is an arbitrary expression, so the parentheses are required):
//
//	REPLACE (<expr> AS <col> [, <expr> AS <col>, ...])
func (p *Parser) parseStarReplace(target *ast.SelectTarget) error {
	if _, err := p.expect('('); err != nil {
		return err
	}
	for {
		// Progress guard: the cursor must strictly advance each iteration.
		before := p.cur.Loc.Start
		pair, err := p.parseStarReplacePair()
		if err != nil {
			return err
		}
		target.Replace = append(target.Replace, pair)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
		if p.cur.Loc.Start <= before {
			return &ParseError{Position: p.cur.Loc.Start, End: p.cur.Loc.End, Message: "malformed REPLACE list"}
		}
	}
	if _, err := p.expect(')'); err != nil {
		return err
	}
	return nil
}

// parseStarReplacePair parses one `<expr> AS <col>` pair of a REPLACE
// transform. The AS keyword is required (Snowflake's documented syntax); Col
// must name an existing column of the star expansion, which the parser cannot
// check — it records whatever identifier follows AS.
func (p *Parser) parseStarReplacePair() (ast.StarReplace, error) {
	expr, err := p.parseExpr()
	if err != nil {
		return ast.StarReplace{}, err
	}
	if _, err := p.expect(kwAS); err != nil {
		return ast.StarReplace{}, err
	}
	col, err := p.parseIdent()
	if err != nil {
		return ast.StarReplace{}, err
	}
	return ast.StarReplace{Expr: expr, Col: col}, nil
}

// ---------------------------------------------------------------------------
// FROM clause
// ---------------------------------------------------------------------------

// parseFromClause parses comma-separated FROM items, where each item is
// a primary source optionally followed by a chain of JOINs. As in the SELECT
// list, a comma may stand before the clause that follows.
// The FROM keyword has already been consumed by the caller.
func (p *Parser) parseFromClause() ([]ast.Node, error) {
	var items []ast.Node

	item, err := p.parseFromItem()
	if err != nil {
		return nil, err
	}
	items = append(items, item)

	for p.curIs(',') {
		p.advance() // consume ','
		if !p.collecting(p.cur) && p.selectListTerminator() {
			break
		}
		item, err = p.parseFromItem()
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

// parseFromItem parses one comma-separated FROM item: a primary source
// optionally followed by a join chain.
func (p *Parser) parseFromItem() (ast.Node, error) {
	left, err := p.parsePrimarySource()
	if err != nil {
		return nil, err
	}
	return p.parseJoinChain(left)
}

// parsePrimarySource dispatches on the current token to parse a single
// FROM source:
//   - ( → subquery or parenthesized from-item
//   - LATERAL → a source in parentheses or a table function, with Lateral=true
//   - TABLE → TABLE(func(...)) or TABLE('<name>')
//   - @, a string or a URL → files
//   - DIRECTORY( → the files of a stage
//   - SEMANTIC_VIEW( → a query of a semantic view
//   - otherwise → parseTableRef (ObjectName + alias)
func (p *Parser) parsePrimarySource() (ast.Node, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	startLoc := p.cur.Loc

	// Parenthesized: subquery, VALUES row-source, or parenthesized from-item.
	if p.curIs('(') {
		return p.parseParenSource()
	}

	// {oj a LEFT OUTER JOIN b ON ...}, the outer join of JDBC and ODBC.
	if p.curIs('{') {
		p.advance() // consume '{'
		if err := p.expectWords("OJ"); err != nil {
			return nil, err
		}
		join, err := p.parseFromItem()
		if err != nil {
			return nil, err
		}
		_, err = p.expect('}')
		return join, err
	}

	// LATERAL prefix
	if p.curIs(kwLATERAL) {
		p.advance() // consume LATERAL
		// A subquery, other sources in parentheses or a table function follows
		// (https://docs.snowflake.com/en/sql-reference/constructs/join-lateral).
		var source ast.Node
		var err error
		switch {
		case p.curIs('('):
			source, err = p.parseParenSource()
		case p.startsDirectory():
			source, err = p.parsePrimarySource()
		default:
			source, err = p.parseLateralFunction()
		}
		if err != nil {
			return nil, err
		}
		// Set Lateral on the resulting TableRef
		if ref, ok := source.(*ast.TableRef); ok {
			ref.Lateral = true
			ref.Loc.Start = startLoc.Start
			return ref, nil
		}
		// If it's not a TableRef (shouldn't normally happen), wrap it
		return source, nil
	}

	ref := &ast.TableRef{Loc: startLoc}
	var err error
	switch {
	case p.curIs(kwTABLE):
		err = p.parseTableCall(ref)
	case p.startsStageLocation():
		err = p.parseStageSource(ref)
	case p.startsDirectory():
		ref.FuncCall, err = p.parseDirectory()
	case p.curIsUnquotedWord("SEMANTIC_VIEW") && p.nextIs('('):
		ref.SemanticView, err = p.parseSemanticViewSource()
	default:
		return p.parseNamedSource()
	}
	if err != nil {
		return nil, err
	}
	if err := p.parseTableSuffix(ref); err != nil {
		return nil, err
	}
	return ref, nil
}

// parseParenSource parses a FROM source in parentheses: a subquery, a VALUES
// list, or another source or join. cur is '('.
func (p *Parser) parseParenSource() (ast.Node, error) {
	start := p.cur.Loc.Start
	if p.startsParenQuery() {
		sub, err := p.parseRowsSubquery()
		if err != nil {
			return nil, err
		}
		ref := &ast.TableRef{Subquery: sub.Query, Loc: ast.Loc{Start: start}}
		if err := p.parseTableSuffix(ref); err != nil {
			return nil, err
		}
		return ref, nil
	}

	// (t1 JOIN t2 ON ...) or (VALUES (1), (2))
	p.advance() // consume '('
	inner, err := p.parseFromItem()
	if err != nil {
		return nil, err
	}
	ref, bare := bareSource(inner)
	if bare && ref.Subquery != nil && (p.startsSetOp() || p.startsQueryTail()) {
		// ((SELECT ...) UNION (SELECT ...))
		if _, ok := ref.Subquery.(*ast.ValuesClause); ok {
			return nil, p.syntaxErrorAtCur()
		}
		ref.Subquery, err = p.parseSetOpChain(ref.Subquery, ref.Loc.Start, true)
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	if bare {
		// (t) x names the table as t x does.
		ref.Loc.Start = start
		if err := p.parseTableSuffix(ref); err != nil {
			return nil, err
		}
	}
	return inner, nil
}

// bareSource returns the source n is and whether nothing follows it: no alias
// and no clause.
func bareSource(n ast.Node) (ref *ast.TableRef, bare bool) {
	ref, ok := n.(*ast.TableRef)
	return ref, ok && ref.Alias.IsEmpty() && ref.TimeTravel == nil && ref.Changes == nil &&
		ref.MatchRecognize == nil && ref.Pivot == nil && ref.Unpivot == nil &&
		ref.Resample == nil && ref.Sample == nil
}

// parseSourceCall parses a function call that is a FROM source.
func (p *Parser) parseSourceCall() (*ast.FuncCallExpr, error) {
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	call, ok := expr.(*ast.FuncCallExpr)
	if !ok {
		return nil, &ParseError{
			Position: ast.NodeLoc(expr).Start, End: ast.NodeLoc(expr).End,
			Message: "expected a function call",
		}
	}
	return call, nil
}

// parseTableCall parses into ref
//
//	TABLE( { <function>( ... ) | '<name>' | $<variable> | :<variable> | ? } )
//
// https://docs.snowflake.com/en/sql-reference/literals-table
func (p *Parser) parseTableCall(ref *ast.TableRef) error {
	p.advance() // consume TABLE
	if _, err := p.expect('('); err != nil {
		return err
	}
	named := p.curIs(tokString) || p.curIs(tokVariable) || p.curIs(':') || p.curIs('?')
	var err error
	if named {
		_, err = p.parsePrimaryExpr()
	} else {
		p.inTableCall = true
		ref.FuncCall, err = p.parseSourceCall()
		p.inTableCall = false
	}
	if err != nil {
		return err
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return err
	}
	if named {
		// Kept as written, as IDENTIFIER('<name>') is.
		loc := ast.Loc{Start: ref.Loc.Start, End: closeTok.Loc.End}
		ref.Name = &ast.ObjectName{Name: ast.Ident{Name: p.srcSlice(loc.Start, loc.End), Loc: loc}, Loc: loc}
	}
	return nil
}

// parseLateralFunction parses what follows LATERAL by name: the call of a table
// function, or IDENTIFIER( ... ).
func (p *Parser) parseLateralFunction() (*ast.TableRef, error) {
	literal := p.curIs(kwIDENTIFIER)
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	ref := &ast.TableRef{Name: name, Loc: name.Loc}
	if p.curIs('(') {
		ref.Name = nil
		if ref.FuncCall, err = p.parseFuncCall(*name, name.Loc); err != nil {
			return nil, err
		}
	} else if !literal {
		return nil, p.syntaxErrorAtCur()
	}
	if err := p.parseTableSuffix(ref); err != nil {
		return nil, err
	}
	return ref, nil
}

// reservedTableNames are the reserved words that still name a table in FROM: the
// ones the page reserves for one use only, such as a scalar expression or SHOW.
//
// https://docs.snowflake.com/en/sql-reference/reserved-keywords
var reservedTableNames = map[int]bool{
	kwACCOUNT:           true,
	kwCASE:              true,
	kwCAST:              true,
	kwCONNECTION:        true,
	kwCONSTRAINT:        true,
	kwCURRENT_DATE:      true,
	kwCURRENT_TIME:      true,
	kwCURRENT_TIMESTAMP: true,
	kwDATABASE:          true,
	kwFALSE:             true,
	kwORGANIZATION:      true,
	kwSCHEMA:            true,
	kwTRUE:              true,
	kwTRY_CAST:          true,
	kwVIEW:              true,
	kwWHEN:              true,
}

// parseNamedSource parses a FLATTEN, a VALUES list without parentheses, a $N
// result, or a table by name.
func (p *Parser) parseNamedSource() (ast.Node, error) {
	startLoc := p.cur.Loc
	if (p.curIs(kwASOF) || p.curIs(kwMATCH_CONDITION)) && !p.nextIs('.') {
		return nil, p.syntaxErrorAtCur() // reserved for ASOF JOIN here
	}

	// FLATTEN(...) as a bare function in FROM (common Snowflake pattern)
	if p.curIs(kwFLATTEN) && p.nextIs('(') {
		call, err := p.parseSourceCall()
		if err != nil {
			return nil, err
		}
		ref := &ast.TableRef{FuncCall: call, Loc: startLoc}
		if alias, ok := p.parseOptionalAlias(); ok {
			ref.Alias = alias
		}
		ref.Loc.End = p.prev.Loc.End
		return ref, nil
	}

	// Bare (unparenthesized) VALUES row source: FROM VALUES (1, 'a'), (2, 'b').
	// Snowflake accepts the inline VALUES list without the surrounding
	// parentheses that the derived-table form above requires. VALUES is a
	// reserved keyword, so `VALUES (` in FROM position is unambiguous.
	if p.curIs(kwVALUES) && p.nextIs('(') {
		query, err := p.parseValuesClause()
		if err != nil {
			return nil, err
		}
		if p.curIs(',') {
			// Only another row follows a comma here.
			p.advance()
			return nil, p.syntaxErrorAtCur()
		}
		ref := &ast.TableRef{
			Subquery: query,
			Loc:      ast.Loc{Start: startLoc.Start},
		}
		if err := p.parseTableSuffix(ref); err != nil {
			return nil, err
		}
		return ref, nil
	}

	// $N result-set table reference: FROM $1. A bare positional $-reference in
	// FROM position names the result set of the preceding statement (the source
	// of a `->>` result-pipe). A qualified $N (t.$1) is a column expression, not
	// a source, and never reaches FROM position, so only the bare token is
	// handled here.
	if p.curIs(tokVariable) {
		dollar := p.parseDollarRef(nil)
		ref := &ast.TableRef{
			DollarN: dollar,
			Loc:     ast.Loc{Start: startLoc.Start, End: dollar.Loc.End},
		}
		if err := p.parseTableSuffix(ref); err != nil {
			return nil, err
		}
		return ref, nil
	}

	if keywordReserved[p.cur.Type] && !reservedTableNames[p.cur.Type] {
		// SELECT * FROM WHERE a = 1
		return nil, p.syntaxErrorAtCur()
	}

	// Default: simple table reference (ObjectName + alias)
	return p.parseTableRef()
}

// parseJoinChain builds a left-associative JoinExpr tree from the joins after
// left. A join may leave its condition out, and where one more condition comes
// after a later join, it is that join's: a JOIN b JOIN c ON 1 ON 2 joins a to
// (b JOIN c ON 1). MATCH_CONDITION is the last waiting ASOF join's.
//
// https://docs.snowflake.com/en/sql-reference/constructs/join
func (p *Parser) parseJoinChain(left ast.Node) (ast.Node, error) {
	// waiting holds the joins without a condition, each with the join whose left
	// side it is.
	type waitingJoin struct{ join, parent *ast.JoinExpr }
	var waiting []waitingJoin
	for {
		for p.curIs(kwMATCH_CONDITION) && len(waiting) > 0 && waiting[len(waiting)-1].join.Type != ast.JoinAsof {
			waiting = waiting[:len(waiting)-1] // it stays without a condition
		}
		n := len(waiting)
		if n > 0 && waiting[n-1].parent != nil && p.startsJoinCondition() {
			w := waiting[n-1]
			waiting = waiting[:n-1]
			// left becomes the right side of w.join, which it held.
			w.parent.Left = w.join.Right
			for node := left; node != w.parent.Left; node = node.(*ast.JoinExpr).Left {
				node.(*ast.JoinExpr).Loc.Start = ast.NodeLoc(w.join.Right).Start
			}
			w.join.Right = left
			if has, err := p.parseJoinCondition(w.join); err != nil {
				return nil, err
			} else if !has {
				return nil, p.syntaxErrorAtCur() // the other kind of join's condition
			}
			left = w.join
			continue
		}

		join, ok := p.parseJoinKeywords()
		if !ok {
			break
		}
		var err error
		if join.Right, err = p.parsePrimarySource(); err != nil {
			return nil, err
		}
		join.Left = left
		join.Loc = ast.Loc{Start: ast.NodeLoc(left).Start, End: p.prev.Loc.End}
		if n > 0 && waiting[n-1].parent == nil {
			waiting[n-1].parent = join
		}
		left = join
		if join.Natural || join.Type == ast.JoinCross {
			continue
		}
		if has, err := p.parseJoinCondition(join); err != nil {
			return nil, err
		} else if !has {
			waiting = append(waiting, waitingJoin{join: join})
		}
	}
	for _, w := range waiting {
		if w.join.Type == ast.JoinAsof {
			return nil, p.syntaxErrorAtCur() // MATCH_CONDITION is required
		}
	}
	return left, nil
}

func (p *Parser) startsJoinCondition() bool {
	return p.curIs(kwON) || p.curIs(kwUSING) || p.curIs(kwMATCH_CONDITION)
}

// parseJoinCondition reads the condition of join, or returns false when there is
// none:
//
//	[ MATCH_CONDITION ( <expr> ) ] [ ON <expr> | USING ( <column> [ , ... ] ) ]
//
// Only an ASOF join takes MATCH_CONDITION, without which it takes no other.
//
// https://docs.snowflake.com/en/sql-reference/constructs/asof-join
func (p *Parser) parseJoinCondition(join *ast.JoinExpr) (bool, error) {
	var err error
	asof := join.Type == ast.JoinAsof
	if asof && !p.curIs(kwMATCH_CONDITION) || !asof && !p.curIs(kwON) && !p.curIs(kwUSING) {
		return false, nil
	}
	if asof {
		p.advance() // consume MATCH_CONDITION
		if join.MatchCondition, err = p.parseParenCondition(); err != nil {
			return false, err
		}
	}
	switch {
	case p.curIs(kwON):
		p.advance() // consume ON
		join.On, err = p.parseExpr()
	case p.curIs(kwUSING):
		p.advance() // consume USING
		join.Using, err = p.parseUsingColumns()
	}
	join.Loc.End = p.prev.Loc.End
	return true, err
}

// parseJoinKeywords reads the words of a join into a new JoinExpr, or reads
// nothing and returns false:
//
//	[ NATURAL ] [ { INNER | { LEFT | RIGHT | FULL } [ OUTER ] } [ DIRECTED ] ] JOIN
//	CROSS [ DIRECTED ] JOIN
//	ASOF JOIN
func (p *Parser) parseJoinKeywords() (*ast.JoinExpr, bool) {
	if !p.curIs(kwJOIN) && !p.curIs(kwNATURAL) && !p.curIs(kwINNER) && !p.curIs(kwLEFT) && !p.curIs(kwRIGHT) &&
		!p.curIs(kwFULL) && !p.curIs(kwCROSS) && !p.curIs(kwASOF) {
		return nil, false
	}
	snap := p.snapshot()
	join := &ast.JoinExpr{Type: ast.JoinInner}
	_, join.Natural = p.match(kwNATURAL)
	kind := p.cur.Type
	switch {
	case p.curIs(kwLEFT):
		join.Type = ast.JoinLeft
	case p.curIs(kwRIGHT):
		join.Type = ast.JoinRight
	case p.curIs(kwFULL):
		join.Type = ast.JoinFull
	case p.curIs(kwCROSS) && !join.Natural:
		join.Type = ast.JoinCross
	case p.curIs(kwASOF) && !join.Natural:
		join.Type = ast.JoinAsof
	case !p.curIs(kwINNER):
		kind = kwJOIN
	}
	if kind != kwJOIN {
		p.advance() // consume the kind
		if kind == kwLEFT || kind == kwRIGHT || kind == kwFULL {
			p.match(kwOUTER)
		}
		if kind != kwASOF {
			_, join.Directed = p.match(kwDIRECTED)
		}
	}
	if !p.curIs(kwJOIN) {
		p.restore(snap) // the caller refuses the word
		return nil, false
	}
	p.advance() // consume JOIN
	return join, true
}

// parseTableRef parses one simple table reference: object_name followed by
// the Snowflake table-attached clause chain (CHANGES, AT/BEFORE, END,
// MATCH_RECOGNIZE, PIVOT/UNPIVOT, alias, SAMPLE).
func (p *Parser) parseTableRef() (*ast.TableRef, error) {
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}

	ref := &ast.TableRef{Name: name, Loc: name.Loc}

	if err := p.parseTableTimeTravel(ref); err != nil {
		return nil, err
	}
	if err := p.parseTableSuffix(ref); err != nil {
		return nil, err
	}
	return ref, nil
}

// parseTableSuffix parses the chain of Snowflake clauses that may follow a
// table primary, in the documented source order:
//
//	[AS] alias → MATCH_RECOGNIZE | PIVOT|UNPIVOT … → SAMPLE
//
// RESAMPLE stands before or after the alias, and MATCH_RECOGNIZE, PIVOT and
// UNPIVOT take an alias of their own after them. ref already has its source set
// (Name / Subquery / FuncCall); this fills the clause fields, Alias, and the
// final End location. Each branch is guarded by a keyword, so the function
// makes progress only when a clause is actually present and is otherwise a
// no-op (leaving ref.Loc.End at the source's end).
func (p *Parser) parseTableSuffix(ref *ast.TableRef) error {
	ref.Loc.End = p.prev.Loc.End

	if err := p.parseResample(ref); err != nil {
		return err
	}

	// [AS] alias
	if p.startsSourceTransform() {
		// The clause has no alias before it.
	} else if alias, has := p.parseOptionalAlias(); has {
		ref.Alias = alias
		ref.Loc.End = p.prev.Loc.End
		if err := p.parseAliasColumns(ref); err != nil {
			return err
		}
	}
	if ref.Resample == nil {
		if err := p.parseResample(ref); err != nil {
			return err
		}
	}

	// MATCH_RECOGNIZE ( … ), or PIVOT ( … ) | UNPIVOT ( … ), possibly chained
	// (`src PIVOT(...) PIVOT(...)`, official docs). A clause applies to all that
	// stands before it, so after another clause or an alias the ref is re-rooted
	// in place with its contents moved to Nested. Each clause consumes its own
	// trailing alias.
	for p.startsSourceTransform() {
		if ref.MatchRecognize != nil {
			return p.syntaxErrorAtCur()
		}
		if ref.Pivot != nil || ref.Unpivot != nil || !ref.Alias.IsEmpty() {
			inner := *ref
			*ref = ast.TableRef{Nested: &inner, Loc: inner.Loc}
		}
		var alias ast.Ident
		var err error
		switch {
		case p.curIs(kwPIVOT):
			if ref.Pivot, err = p.parsePivotClause(); err == nil {
				alias = ref.Pivot.Alias
			}
		case p.curIs(kwUNPIVOT):
			if ref.Unpivot, err = p.parseUnpivotClause(); err == nil {
				alias = ref.Unpivot.Alias
			}
		default:
			if ref.MatchRecognize, err = p.parseMatchRecognizeClause(); err == nil {
				alias = ref.MatchRecognize.Alias
			}
		}
		if err != nil {
			return err
		}
		ref.Loc.End = p.prev.Loc.End
		if !alias.IsEmpty() {
			if err := p.parseAliasColumns(ref); err != nil {
				return err
			}
		}
	}

	// SAMPLE | TABLESAMPLE ( … )
	return p.parseTrailingSample(ref)
}

// parseAliasColumns parses the optional column list after an alias:
// t (c1, c2, …).
func (p *Parser) parseAliasColumns(ref *ast.TableRef) error {
	if !p.curIs('(') {
		return nil
	}
	cols, err := p.parseColumnNames()
	if err != nil {
		return err
	}
	ref.Columns = cols
	ref.Loc.End = p.prev.Loc.End
	return nil
}

// startsSourceTransform reports whether cur starts a MATCH_RECOGNIZE, a PIVOT or
// an UNPIVOT.
func (p *Parser) startsSourceTransform() bool {
	return (p.curIs(kwMATCH_RECOGNIZE) || p.curIs(kwPIVOT) || p.curIs(kwUNPIVOT)) && !p.clauseWordIsAlias(tableAliasWords)
}

// parseColumnNames parses a parenthesized list of column names:
//
//	( col1 [, col2 …] )
//
// The caller must have already verified p.cur is '('. The list must be
// non-empty (an empty "()" is rejected). Each iteration consumes one
// identifier and either a ',' (continue) or ')' (stop), so the loop always
// makes progress.
func (p *Parser) parseColumnNames() ([]ast.Ident, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var cols []ast.Ident
	for {
		col, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		cols = append(cols, col)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return cols, nil
}

// parseUsingColumns parses the columns of a join's USING. An account lets one
// name its table, USING (a.x), which reads as USING (x).
func (p *Parser) parseUsingColumns() ([]ast.Ident, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var cols []ast.Ident
	for {
		col, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		if _, ok := p.match('.'); ok {
			if col, err = p.parseIdent(); err != nil {
				return nil, err
			}
		}
		cols = append(cols, col)
		if _, ok := p.match(','); !ok {
			_, err := p.expect(')')
			return cols, err
		}
	}
}

// parseTrailingSample parses an optional SAMPLE / TABLESAMPLE clause and
// updates ref. It is a no-op when no sampling clause is present.
func (p *Parser) parseTrailingSample(ref *ast.TableRef) error {
	if p.curIs(kwSAMPLE) || p.curIs(kwTABLESAMPLE) {
		s, err := p.parseSampleClause()
		if err != nil {
			return err
		}
		ref.Sample = s
		ref.Loc.End = s.Loc.End
	}
	return nil
}

// ---------------------------------------------------------------------------
// START WITH / CONNECT BY (hierarchical queries)
// ---------------------------------------------------------------------------

// parseConnectBy parses the optional hierarchical-query clauses:
//
//	[ START WITH <condition> ] CONNECT BY [PRIOR] <condition> [ , … ]
//
// START WITH may also follow CONNECT BY. PRIOR appears as a prefix operator
// inside the condition expressions (handled by the shared expression parser). A
// bare START WITH with no following CONNECT BY is a syntax error, surfaced by
// the CONNECT BY expect below.
//
// https://docs.snowflake.com/en/sql-reference/constructs/connect-by
func (p *Parser) parseConnectBy(stmt *ast.SelectStmt) error {
	if !p.curIs(kwSTART) && !p.curIs(kwCONNECT) {
		return nil
	}
	if err := p.parseStartWith(stmt); err != nil {
		return err
	}

	// CONNECT BY <condition> [ , … ] (required when hierarchical clauses appear).
	if _, err := p.expect(kwCONNECT); err != nil {
		return err
	}
	if _, err := p.expect(kwBY); err != nil {
		return err
	}
	// Enable PRIOR-as-prefix only for the duration of the CONNECT BY conditions.
	saved := p.inConnectBy
	p.inConnectBy = true
	conds, err := p.parseExprList()
	p.inConnectBy = saved
	if err != nil {
		return err
	}
	stmt.ConnectBy = conds
	if len(conds) > 1 {
		return nil
	}
	return p.parseStartWith(stmt)
}

// parseStartWith parses START WITH <condition> where stmt has none yet.
func (p *Parser) parseStartWith(stmt *ast.SelectStmt) error {
	if stmt.StartWith != nil || !p.curIs(kwSTART) {
		return nil
	}
	p.advance() // consume START
	if _, err := p.expect(kwWITH); err != nil {
		return err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return err
	}
	stmt.StartWith = cond
	return nil
}

// ---------------------------------------------------------------------------
// GROUP BY clause
// ---------------------------------------------------------------------------

// parseGroupByClause parses GROUP BY variants:
//   - GROUP BY ALL
//   - GROUP BY CUBE (expr, expr)
//   - GROUP BY ROLLUP (expr, expr)
//   - GROUP BY GROUPING SETS ((expr), (expr))
//   - GROUP BY expr, expr, whose list may hold the three terms above
//
// https://docs.snowflake.com/en/sql-reference/constructs/group-by
func (p *Parser) parseGroupByClause() (*ast.GroupByClause, error) {
	groupTok := p.advance() // consume GROUP
	if _, err := p.expect(kwBY); err != nil {
		return nil, err
	}

	clause := &ast.GroupByClause{
		Loc: ast.Loc{Start: groupTok.Loc.Start},
	}

	// GROUP BY ALL
	if p.curIs(kwALL) {
		p.advance()
		clause.Kind = ast.GroupByAll
		clause.Loc.End = p.prev.Loc.End
		return clause, nil
	}

	for {
		item, err := p.parseGroupingTerm(true)
		if err != nil {
			return nil, err
		}
		clause.Items = append(clause.Items, item)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if grouping, ok := clause.Items[0].(*ast.GroupingExpr); ok && len(clause.Items) == 1 {
		clause.Kind = grouping.Kind
		clause.Items = grouping.Items
	}
	clause.Loc.End = p.prev.Loc.End
	return clause, nil
}

// parseGroupingTerm parses one GROUP BY term: an expression, or a
// *ast.GroupingExpr. A term of GROUPING SETS holds no GROUPING SETS itself,
// which sets says.
func (p *Parser) parseGroupingTerm(sets bool) (ast.Node, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()

	grouping := &ast.GroupingExpr{Loc: p.cur.Loc}
	switch {
	case p.curIs(kwCUBE) && p.nextIs('('):
		grouping.Kind = ast.GroupByCube
	case p.curIs(kwROLLUP) && p.nextIs('('):
		grouping.Kind = ast.GroupByRollup
	case sets && p.curIs(kwGROUPING) && p.nextIs(kwSETS):
		grouping.Kind = ast.GroupByGroupingSets
		p.advance() // consume GROUPING
	default:
		return p.parseExpr()
	}
	p.advance() // consume CUBE, ROLLUP or SETS
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	for {
		var item ast.Node
		var err error
		if p.curIs('(') {
			// A list, which no operator follows: ROLLUP ((a) + 1) is an error.
			row := &ast.RowExpr{Loc: p.cur.Loc}
			if p.nextIs(')') {
				p.advance() // consume '('
				p.advance() // consume ')'
			} else if row.Items, err = p.parseParenExprList(); err != nil {
				return nil, err
			}
			row.Loc.End = p.prev.Loc.End
			if item = row; len(row.Items) == 1 {
				item = &ast.ParenExpr{Expr: row.Items[0], Loc: row.Loc}
			}
		} else if item, err = p.parseGroupingTerm(false); err != nil {
			return nil, err
		}
		grouping.Items = append(grouping.Items, item)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	grouping.Loc.End = closeTok.Loc.End
	return grouping, nil
}

// parseParenExprList parses ( expr, expr, ... ) — a parenthesized list of
// expressions.
func (p *Parser) parseParenExprList() ([]ast.Node, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	items, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return items, nil
}

// ---------------------------------------------------------------------------
// LIMIT / OFFSET / FETCH
// ---------------------------------------------------------------------------

// parseLimitOffsetFetch reads the row limit of a query, if there is one:
//
//	LIMIT <count> [ OFFSET <start> ]
//	[ OFFSET <start> [ ROW | ROWS ] ] FETCH [ FIRST | NEXT ] <count> [ ROW | ROWS ] [ ONLY ]
//
// https://docs.snowflake.com/en/sql-reference/constructs/limit
func (p *Parser) parseLimitOffsetFetch(limit, offset *ast.Node, fetch **ast.FetchClause) error {
	var err error
	if p.curIs(kwLIMIT) {
		p.advance() // consume LIMIT
		if *limit, err = p.parseRowCount(); err == nil && p.curIs(kwOFFSET) {
			p.advance() // consume OFFSET
			*offset, err = p.parseRowCount()
		}
		return err
	}

	if p.curIs(kwOFFSET) {
		p.advance() // consume OFFSET
		if *offset, err = p.parseRowCount(); err != nil {
			return err
		}
		if p.curIs(kwROWS) || p.curIs(kwROW) {
			p.advance() // consume ROWS or ROW
		}
		if !p.curIs(kwFETCH) {
			return p.syntaxErrorAtCur()
		}
	}

	if p.curIs(kwFETCH) {
		start := p.advance().Loc.Start // consume FETCH
		if p.curIs(kwFIRST) || p.curIs(kwNEXT) {
			p.advance() // consume FIRST or NEXT
		}
		count, err := p.parseRowCount()
		if err != nil {
			return err
		}
		if p.curIs(kwROWS) || p.curIs(kwROW) {
			p.advance() // consume ROWS or ROW
		}
		if p.curIs(kwONLY) {
			p.advance() // consume ONLY
		}
		*fetch = &ast.FetchClause{Count: count, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}
	}
	return nil
}

// parseRowCount parses the count of LIMIT, OFFSET or FETCH: a number, a string,
// NULL, $<variable> or a bind. The server reads no other expression.
func (p *Parser) parseRowCount() (ast.Node, error) {
	switch {
	case p.curIs(tokInt), p.curIs(tokFloat), p.curIs(tokReal), p.atString(), p.curIs(kwNULL),
		p.curIs(':'), p.curIs('?'), p.curIs(tokVariable) && !isAllDigits(p.cur.Str):
		return p.parsePrimaryExpr()
	}
	return nil, p.syntaxErrorAtCur()
}

// ---------------------------------------------------------------------------
// Alias helper
// ---------------------------------------------------------------------------

// parseOptionalAlias parses the alias of a table, if there is one: AS <alias>,
// or a name that does not start the next clause.
func (p *Parser) parseOptionalAlias() (ast.Ident, bool) {
	return p.parseAlias(func(t int) bool { return !isClauseKeyword(t) || p.clauseWordIsAlias(tableAliasWords) })
}

// parseColumnAlias is parseOptionalAlias for a column. No join follows a
// column, so the words of one are names there: SELECT 1 left.
func (p *Parser) parseColumnAlias() (ast.Ident, bool) {
	return p.parseAlias(func(t int) bool { return isColumnAlias(t) || p.clauseWordIsAlias(columnAliasWords) })
}

func isColumnAlias(t int) bool {
	_, named := reservedNames[t]
	return named || !isClauseKeyword(t)
}

// parseTargetAlias is parseOptionalAlias for the table that UPDATE, DELETE or
// MERGE changes. No join follows it either, but USING does.
func (p *Parser) parseTargetAlias() (ast.Ident, bool) {
	return p.parseAlias(func(t int) bool {
		return t != kwUSING && isColumnAlias(t) || p.clauseWordIsAlias(tableAliasWords) ||
			(t == kwASOF || t == kwMATCH_CONDITION) && p.clauseWordIsAlias(columnAliasWords)
	})
}

// The words of clauses that name a column or a table where their clause cannot
// follow: SELECT 1 FROM b LIMIT.
var (
	columnAliasWords = map[int]bool{
		kwASOF: true, kwCOLLATE: true, kwDIRECTED: true, kwEXCEPT: true, kwFETCH: true, kwGROUPS: true,
		kwLIMIT: true, kwMATCH_CONDITION: true, kwOFFSET: true, kwOUTER: true,
	}
	tableAliasWords = map[int]bool{
		kwAT: true, kwBEFORE: true, kwCHANGES: true, kwDIRECTED: true, kwEXCEPT: true, kwFETCH: true,
		kwGROUPS: true, kwLIMIT: true, kwMATCH_RECOGNIZE: true, kwOFFSET: true, kwOUTER: true,
		kwOVER: true, kwPIVOT: true, kwUNPIVOT: true,
	}
)

// afterAlias are the tokens that end an item of a SELECT list or a source of
// FROM, or start what follows one.
var afterAlias = []int{
	tokEOF, ';', ',', ')', tokFlow,
	kwFROM, kwWHERE, kwGROUP, kwHAVING, kwQUALIFY, kwORDER, kwLIMIT, kwFETCH, kwSTART, kwCONNECT,
	kwUNION, kwEXCEPT, kwMINUS, kwINTERSECT, kwINTO, kwON, kwUSING, kwSET,
	kwJOIN, kwINNER, kwLEFT, kwRIGHT, kwFULL, kwCROSS, kwNATURAL, kwASOF,
	kwSAMPLE, kwTABLESAMPLE, kwPIVOT, kwUNPIVOT, kwMATCH_CONDITION,
}

// clauseWordIsAlias reports whether cur is one of words and names the item
// before it, by the token after it.
func (p *Parser) clauseWordIsAlias(words map[int]bool) bool {
	return words[p.cur.Type] && slices.ContainsFunc(afterAlias, func(t int) bool { return p.nextIs(t) })
}

// parseAlias parses an optional alias. Without AS, only a name for which
// implicit is true is one.
func (p *Parser) parseAlias(implicit func(tokType int) bool) (ast.Ident, bool) {
	if p.curIs(kwAS) {
		if !isNameToken(p.peekNext().Type) {
			return ast.Ident{}, false // the caller refuses the AS
		}
		p.advance() // consume AS
	} else if p.inDatasetQuery && p.startsDatasetVersionClause() || !implicit(p.cur.Type) {
		return ast.Ident{}, false
	}
	id, err := p.parseIdent()
	return id, err == nil
}

// isClauseKeyword returns true for keywords that start SQL clauses and
// should NOT be consumed as implicit aliases.
func isClauseKeyword(t int) bool {
	switch t {
	case kwFROM, kwWHERE, kwGROUP, kwHAVING, kwQUALIFY, kwORDER,
		kwLIMIT, kwOFFSET, kwFETCH, kwUNION, kwEXCEPT, kwMINUS, kwINTERSECT,
		kwINTO, kwON, kwJOIN, kwINNER, kwLEFT, kwRIGHT, kwFULL,
		kwCROSS, kwNATURAL, kwWITH, kwSELECT, kwSET,
		kwTHEN, kwELSE, kwROWS, kwGROUPS, kwOVER,
		kwUSING, kwOUTER, kwASOF, kwDIRECTED, kwLATERAL, kwMATCH_CONDITION:
		return true
	}
	return false
}
