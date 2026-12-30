package parser

import (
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
	lastParen := leftParen
	for {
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
			Loc:       ast.Loc{Start: ast.NodeLoc(left).Start, End: ast.NodeLoc(right).End},
		}
		leftParen = false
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
	if query.Offset != nil && query.Limit == nil && query.Fetch == nil {
		return nil, p.syntaxErrorAtCur()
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
		topExpr, err := p.parseTopCount()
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

	// START WITH ... CONNECT BY ... (hierarchical query). Snowflake places
	// these after WHERE; START WITH is optional and, when present, precedes
	// CONNECT BY.
	if err := p.parseConnectBy(stmt); err != nil {
		return nil, err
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
	return p.parseOrderByList()
}

// startsTopCount reports whether the TOP at cur begins the TOP clause rather
// than a select item named top. TOP <n> takes a non-negative integer constant
// (https://docs.snowflake.com/en/sql-reference/constructs/top_n), so only a
// number or a variable begins it; a name, a comma, a clause keyword or
// `(` leaves TOP to the identifier and function-call parser.
func (p *Parser) startsTopCount() bool {
	switch {
	case p.nextIs(tokInt), p.nextIs(tokFloat), p.nextIs(tokReal), p.nextIs(tokVariable), p.nextIs(':'):
		return true
	}
	return false
}

// parseTopCount parses the count following TOP. Snowflake documents TOP <n>
// as taking an integer constant, so this deliberately parses a single primary
// expression (number literal or $variable) rather than a full expression: in
// `SELECT TOP 125 * FROM t` the `*` is the star select target, not a
// multiplication operator applied to 125.
func (p *Parser) parseTopCount() (ast.Node, error) {
	switch {
	case p.curIs(tokInt), p.curIs(tokFloat), p.curIs(tokReal), p.curIs(tokVariable), p.curIs(':'):
		return p.parsePrimaryExpr()
	default:
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "expected a number after TOP",
		}
	}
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
//
// The expression parser already handles * (StarExpr) and qualifier.*
// (StarExpr with Qualifier), so we parse an expression first and then
// check the result type.
func (p *Parser) parseSelectTarget() (*ast.SelectTarget, error) {
	startLoc := p.cur.Loc

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	target := &ast.SelectTarget{
		Loc: ast.Loc{Start: startLoc.Start},
	}

	// Star ILIKE transform: ILIKE is an infix operator, so for
	// `* ILIKE '<pattern>'` (and `tbl.* ILIKE ...`) the expression parser has
	// already bound the star into LikeExpr(StarExpr, pattern) before this
	// function can see it. A star is not a scalar operand, so in a SELECT
	// list that shape is unambiguously Snowflake's star ILIKE
	// column-transform, not a boolean expression — unwrap it here, at the
	// select-target boundary, so other expression contexts are untouched.
	// The unwrap keys on the exact documented shape (plain ILIKE with a
	// string-literal pattern); NOT/ANY/ESCAPE variants and non-literal
	// patterns are not transforms and stay expressions.
	if star, pattern := starIlike(expr); star != nil {
		expr = star
		target.Ilike = pattern
	}

	// Check if the expression is a star (* or qualifier.*)
	if _, ok := expr.(*ast.StarExpr); ok {
		target.Star = true
		target.Expr = expr

		// Star column-transforms, in Snowflake's documented order: ILIKE
		// (unwrapped above), then EXCLUDE, then REPLACE, then RENAME (any
		// subset may be present; the docs forbid combining ILIKE with
		// EXCLUDE, which the parser over-accepts — the combination is
		// positionally in order and parses soundly).
		//   ILIKE '<pattern>'
		//   EXCLUDE <col> | EXCLUDE (<col>, ...)
		//   REPLACE (<expr> AS <col>, ...)
		//   RENAME <col> AS <alias> | RENAME (<col> AS <alias>, ...)
		if p.curIs(kwEXCLUDE) {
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
		// A transform keyword still pending here is out of documented order
		// (e.g. `* RENAME (...) REPLACE (...)`, or ILIKE after any other
		// transform — ILIKE must come first, and in first position it was
		// already consumed by the expression parse and unwrapped above).
		// parseSingle ignores tokens after a completed statement, so without
		// this check the rest of the statement — including FROM — would be
		// dropped silently. Fail loudly instead.
		switch {
		case p.curIs(kwILIKE), p.curIs(kwEXCLUDE), p.curIs(kwREPLACE), p.curIs(kwRENAME):
			return nil, &ParseError{
				Position: p.cur.Loc.Start, End: p.cur.Loc.End,
				Message: "star column-transforms must appear in ILIKE/EXCLUDE, REPLACE, RENAME order",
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
//   - LATERAL → consume, recurse, set Lateral=true
//   - TABLE → TABLE(func(...)) or TABLE('<name>')
//   - @ or a string → staged files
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

	// LATERAL prefix
	if p.curIs(kwLATERAL) {
		p.advance() // consume LATERAL
		// LATERAL can be followed by a subquery, TABLE(func), FLATTEN(...) or
		// another table function
		// (https://docs.snowflake.com/en/sql-reference/constructs/join-lateral).
		var source ast.Node
		var err error
		if p.isIdentToken() && !p.curIs(kwLATERAL) {
			source, err = p.parseLateralFunction()
		} else {
			source, err = p.parsePrimarySource()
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
	case p.curIs('@'), p.curIs(tokString):
		err = p.parseStageSource(ref)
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
	if p.nextIs(kwSELECT) || p.nextIs(kwWITH) || p.nextIs(kwVALUES) {
		// Derived table in FROM: ( SELECT … ) | ( VALUES … ) [AS] alias
		var query ast.Node
		if p.nextIs(kwVALUES) {
			p.advance() // consume '('
			values, err := p.parseValuesClause()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			query = values
		} else {
			sub, err := p.parseSubquery()
			if err != nil {
				return nil, err
			}
			query = sub.Query
		}
		ref := &ast.TableRef{Subquery: query, Loc: ast.Loc{Start: start}}
		if err := p.parseTableSuffix(ref); err != nil {
			return nil, err
		}
		return ref, nil
	}

	// Parenthesized from-item: (t1 JOIN t2 ON ...)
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
// function, or a table.
func (p *Parser) parseLateralFunction() (*ast.TableRef, error) {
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

	// FLATTEN(...) as a bare function in FROM (common Snowflake pattern)
	if p.curIs(kwFLATTEN) {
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

// parseJoinChain builds a left-associative JoinExpr tree from any
// JOIN keywords following the left source.
func (p *Parser) parseJoinChain(left ast.Node) (ast.Node, error) {
	for {
		joinType, natural, directed, ok := p.parseJoinKeywords()
		if !ok {
			break
		}

		right, err := p.parsePrimarySource()
		if err != nil {
			return nil, err
		}

		join := &ast.JoinExpr{
			Type:     joinType,
			Left:     left,
			Right:    right,
			Natural:  natural,
			Directed: directed,
			Loc:      ast.Loc{Start: ast.NodeLoc(left).Start},
		}

		// Parse join condition
		switch {
		case joinType == ast.JoinAsof:
			// ASOF JOIN: expect MATCH_CONDITION(expr)
			if p.curIs(kwMATCH_CONDITION) ||
				(p.curIsUnquotedWord("MATCH_CONDITION")) {
				p.advance() // consume MATCH_CONDITION
				if _, err := p.expect('('); err != nil {
					return nil, err
				}
				cond, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				if _, err := p.expect(')'); err != nil {
					return nil, err
				}
				join.MatchCondition = cond
			}
			// ASOF may also have ON or USING
			if join.MatchCondition != nil && p.curIs(kwUSING) {
				p.advance() // consume USING
				if join.Using, err = p.parseColumnNames(); err != nil {
					return nil, err
				}
			}
			if p.curIs(kwON) {
				p.advance() // consume ON
				onExpr, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				join.On = onExpr
			}

		case joinType == ast.JoinCross || natural:
			// CROSS JOIN and NATURAL JOIN: no condition required

		case p.curIs(kwON):
			p.advance() // consume ON
			onExpr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			join.On = onExpr

		case p.curIs(kwUSING):
			p.advance() // consume USING
			if join.Using, err = p.parseColumnNames(); err != nil {
				return nil, err
			}
		}

		join.Loc.End = p.prev.Loc.End
		left = join
	}
	return left, nil
}

// parseJoinKeywords checks whether the current token position starts a
// JOIN keyword sequence. If so, it consumes the tokens and returns
// (joinType, natural, directed, true). If not, returns (0, false, false, false)
// without consuming any tokens.
func (p *Parser) parseJoinKeywords() (ast.JoinType, bool, bool, bool) {
	// NATURAL [INNER | {LEFT|RIGHT|FULL} [OUTER]] JOIN
	if p.curIs(kwNATURAL) {
		// NATURAL JOIN
		if p.nextIs(kwJOIN) {
			p.advance() // consume NATURAL
			p.advance() // consume JOIN
			return ast.JoinInner, true, false, true
		}
		// NATURAL INNER JOIN
		if p.nextIs(kwINNER) {
			p.advance() // consume NATURAL
			p.advance() // consume INNER
			if p.curIs(kwJOIN) {
				p.advance() // consume JOIN
				return ast.JoinInner, true, false, true
			}
			return 0, false, false, false
		}
		// NATURAL LEFT/RIGHT/FULL [OUTER] JOIN
		if p.nextIs(kwLEFT) || p.nextIs(kwRIGHT) || p.nextIs(kwFULL) {
			p.advance() // consume NATURAL
			jt, _ := p.consumeDirectionAndJoin()
			return jt, true, false, true
		}
		return 0, false, false, false
	}

	// DIRECTED [INNER|LEFT|RIGHT|FULL|CROSS] JOIN
	if p.curIs(kwDIRECTED) {
		switch {
		case p.nextIs(kwJOIN):
			p.advance() // consume DIRECTED
			p.advance() // consume JOIN
			return ast.JoinInner, false, true, true
		case p.nextIs(kwINNER):
			p.advance() // consume DIRECTED
			p.advance() // consume INNER
			if _, err := p.expect(kwJOIN); err == nil {
				return ast.JoinInner, false, true, true
			}
			return 0, false, false, false
		case p.nextIs(kwLEFT), p.nextIs(kwRIGHT), p.nextIs(kwFULL):
			p.advance() // consume DIRECTED
			jt, _ := p.consumeDirectionAndJoin()
			return jt, false, true, true
		case p.nextIs(kwCROSS):
			p.advance() // consume DIRECTED
			p.advance() // consume CROSS
			if _, err := p.expect(kwJOIN); err == nil {
				return ast.JoinCross, false, true, true
			}
			return 0, false, false, false
		}
		return 0, false, false, false
	}

	// ASOF JOIN
	if p.curIs(kwASOF) {
		if p.nextIs(kwJOIN) {
			p.advance() // consume ASOF
			p.advance() // consume JOIN
			return ast.JoinAsof, false, false, true
		}
		return 0, false, false, false
	}

	// INNER [DIRECTED] JOIN — Snowflake's documented placement of DIRECTED is
	// between the join-type keyword and JOIN (t1 INNER DIRECTED JOIN t2).
	if p.curIs(kwINNER) {
		if p.nextIs(kwJOIN) {
			p.advance() // consume INNER
			p.advance() // consume JOIN
			return ast.JoinInner, false, false, true
		}
		if p.nextIs(kwDIRECTED) {
			saved := p.snapshot()
			p.advance() // consume INNER
			p.advance() // consume DIRECTED
			if p.curIs(kwJOIN) {
				p.advance() // consume JOIN
				return ast.JoinInner, false, true, true
			}
			p.restore(saved) // the caller refuses the word
			return 0, false, false, false
		}
		return 0, false, false, false
	}

	// LEFT [OUTER] [DIRECTED] JOIN
	if p.curIs(kwLEFT) {
		jt, directed := p.consumeDirectionAndJoin()
		if jt == ast.JoinLeft {
			return jt, false, directed, true
		}
		return 0, false, false, false
	}

	// RIGHT [OUTER] [DIRECTED] JOIN
	if p.curIs(kwRIGHT) {
		jt, directed := p.consumeDirectionAndJoin()
		if jt == ast.JoinRight {
			return jt, false, directed, true
		}
		return 0, false, false, false
	}

	// FULL [OUTER] [DIRECTED] JOIN
	if p.curIs(kwFULL) {
		jt, directed := p.consumeDirectionAndJoin()
		if jt == ast.JoinFull {
			return jt, false, directed, true
		}
		return 0, false, false, false
	}

	// CROSS JOIN
	if p.curIs(kwCROSS) {
		if p.nextIs(kwJOIN) {
			p.advance() // consume CROSS
			p.advance() // consume JOIN
			return ast.JoinCross, false, false, true
		}
		return 0, false, false, false
	}

	// Bare JOIN (= INNER)
	if p.curIs(kwJOIN) {
		p.advance() // consume JOIN
		return ast.JoinInner, false, false, true
	}

	return 0, false, false, false
}

// consumeDirectionAndJoin consumes LEFT/RIGHT/FULL [OUTER] [DIRECTED] JOIN
// and returns the corresponding JoinType plus whether the DIRECTED keyword
// was present. The caller must have already checked that p.cur.Type is
// kwLEFT, kwRIGHT, or kwFULL.
// If the sequence does not end with JOIN, it consumes nothing and returns JoinInner
// as a sentinel (the caller checks the return value).
func (p *Parser) consumeDirectionAndJoin() (ast.JoinType, bool) {
	saved := p.snapshot()
	dir := p.cur.Type
	p.advance() // consume LEFT/RIGHT/FULL

	// Optional OUTER
	if p.curIs(kwOUTER) {
		p.advance() // consume OUTER
	}

	// Optional DIRECTED (Snowflake places it directly before JOIN).
	directed := false
	if p.curIs(kwDIRECTED) {
		p.advance() // consume DIRECTED
		directed = true
	}

	// Expect JOIN
	if !p.curIs(kwJOIN) {
		p.restore(saved) // the caller refuses the word
		return ast.JoinInner, false
	}
	p.advance() // consume JOIN

	switch dir {
	case kwLEFT:
		return ast.JoinLeft, directed
	case kwRIGHT:
		return ast.JoinRight, directed
	case kwFULL:
		return ast.JoinFull, directed
	default:
		return ast.JoinInner, directed
	}
}

// parseTableRef parses one simple table reference: object_name followed by
// the Snowflake table-attached clause chain (AT/BEFORE, CHANGES,
// MATCH_RECOGNIZE, PIVOT/UNPIVOT, alias, SAMPLE).
func (p *Parser) parseTableRef() (*ast.TableRef, error) {
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}

	ref := &ast.TableRef{Name: name, Loc: name.Loc}

	// AT | BEFORE ( … )
	if p.curIs(kwAT) || p.curIs(kwBEFORE) {
		tt, err := p.parseTimeTravelClause()
		if err != nil {
			return nil, err
		}
		ref.TimeTravel = tt
		ref.Loc.End = tt.Loc.End
	}

	// CHANGES ( … ) AT|BEFORE ( … ) [END ( … )]
	if p.curIs(kwCHANGES) {
		ch, err := p.parseChangesClause()
		if err != nil {
			return nil, err
		}
		ref.Changes = ch
		ref.Loc.End = ch.Loc.End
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
	return p.curIs(kwMATCH_RECOGNIZE) || p.curIs(kwPIVOT) || p.curIs(kwUNPIVOT)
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
		if p.curIs('(') && p.nextIs(')') {
			start := p.advance().Loc.Start
			item = &ast.RowExpr{Loc: ast.Loc{Start: start, End: p.advance().Loc.End}}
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

// parseLimitOffsetFetch fills limit, offset, and fetch
// by consuming any LIMIT, OFFSET, and FETCH clauses in any valid order.
func (p *Parser) parseLimitOffsetFetch(limit, offset *ast.Node, fetch **ast.FetchClause) error {
	// LIMIT n [OFFSET n]
	if p.curIs(kwLIMIT) {
		p.advance() // consume LIMIT
		limitExpr, err := p.parseExpr()
		if err != nil {
			return err
		}
		*limit = limitExpr

		if p.curIs(kwOFFSET) {
			p.advance() // consume OFFSET
			offsetExpr, err := p.parseExpr()
			if err != nil {
				return err
			}
			*offset = offsetExpr
		}
		return nil
	}

	// OFFSET n [[ROW|ROWS] FETCH ...]
	if p.curIs(kwOFFSET) {
		p.advance() // consume OFFSET
		offsetExpr, err := p.parseExpr()
		if err != nil {
			return err
		}
		*offset = offsetExpr
		if (p.curIs(kwROWS) || p.curIs(kwROW)) && p.nextIs(kwFETCH) {
			p.advance() // consume ROWS or ROW
		}
	}

	// FETCH [FIRST|NEXT] n [ROW|ROWS] [ONLY]
	//
	// FIRST/NEXT, ROW/ROWS, and ONLY are all optional noise words in
	// Snowflake: `FETCH 123` is equivalent to `FETCH FIRST 123 ROWS ONLY`.
	if p.curIs(kwFETCH) {
		fetchTok := p.advance() // consume FETCH

		// Optional FIRST or NEXT
		if p.curIs(kwFIRST) || p.curIs(kwNEXT) {
			p.advance() // consume FIRST or NEXT
		}

		// Parse count expression
		countExpr, err := p.parseExpr()
		if err != nil {
			return err
		}

		// Optional ROWS or ROW
		if p.curIs(kwROWS) || p.curIs(kwROW) {
			p.advance() // consume ROWS or ROW
		}

		// Optional ONLY
		if p.curIs(kwONLY) {
			p.advance() // consume ONLY
		}

		*fetch = &ast.FetchClause{
			Count: countExpr,
			// p.prev is the last token consumed: ONLY, ROW/ROWS, or the
			// end of the count expression.
			Loc: ast.Loc{Start: fetchTok.Loc.Start, End: p.prev.Loc.End},
		}
	}

	return nil
}

// ---------------------------------------------------------------------------
// Alias helper
// ---------------------------------------------------------------------------

// parseOptionalAlias parses the alias of a table, if there is one: AS <alias>,
// or a name that does not start the next clause.
func (p *Parser) parseOptionalAlias() (ast.Ident, bool) {
	return p.parseAlias(func(t int) bool { return !isClauseKeyword(t) })
}

// parseColumnAlias is parseOptionalAlias for a column. No join follows a
// column, so the words of one are names there: SELECT 1 left.
func (p *Parser) parseColumnAlias() (ast.Ident, bool) {
	return p.parseAlias(isColumnAlias)
}

func isColumnAlias(t int) bool {
	_, named := reservedNames[t]
	return named || !isClauseKeyword(t)
}

// parseTargetAlias is parseOptionalAlias for the table that UPDATE, DELETE or
// MERGE changes. No join follows it either, but USING does.
func (p *Parser) parseTargetAlias() (ast.Ident, bool) {
	return p.parseAlias(func(t int) bool { return t != kwUSING && isColumnAlias(t) })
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
