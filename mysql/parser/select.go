package parser

import (
	nodes "github.com/bytebase/omni/mysql/ast"
)

// parseWithClause parses a WITH clause (Common Table Expressions).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/with.html
//
//	with_clause:
//	    WITH [RECURSIVE]
//	        cte_name [(col_name [, col_name] ...)] AS (subquery)
//	        [, cte_name [(col_name [, col_name] ...)] AS (subquery)] ...
func (p *Parser) parseWithClause() ([]*nodes.CommonTableExpr, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	// Record CTE position for completion context (before consuming WITH).
	if p.completing {
		p.addCTEPosition(p.pos())
	}
	p.advance() // consume WITH

	// Completion: after WITH keyword, offer RECURSIVE and identifier context for CTE name.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwRECURSIVE)
		return nil, &ParseError{Message: "collecting"}
	}

	recursive := false
	if _, ok := p.match(kwRECURSIVE); ok {
		recursive = true
	}

	var ctes []*nodes.CommonTableExpr
	for {
		start := p.pos()
		name, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		// Two elements of one WITH under one name are 1066: with_list's action
		// (PT_with_list::push_back) compares the names byte for byte.
		for _, prev := range ctes {
			if prev.Name == name {
				return nil, &ParseError{Message: "Not unique table/alias: '" + name + "'", Position: start}
			}
		}

		cte := &nodes.CommonTableExpr{
			Loc:       nodes.Loc{Start: start},
			Name:      name,
			Recursive: recursive,
		}

		// Optional column list: (col1, col2, ...)
		if p.cur.Type == '(' {
			cols, err := p.parseParenIdentList()
			if err != nil {
				return nil, err
			}
			cte.Columns = cols
		}

		// AS (subquery)
		if _, err := p.expect(kwAS); err != nil {
			return nil, err
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}

		// Completion: inside CTE AS (, offer the query primaries a body may
		// begin with.
		p.checkCursor()
		if p.collectMode() {
			p.addTokenCandidate(kwSELECT)
			p.addTokenCandidate(kwTABLE)
			p.addTokenCandidate(kwVALUES)
			return nil, &ParseError{Message: "collecting"}
		}

		sel, err := p.parseSelectStmt()
		if err != nil {
			return nil, err
		}
		cte.Select = sel

		if _, err := p.expect(')'); err != nil {
			return nil, err
		}

		cte.Loc.End = p.prev.End
		ctes = append(ctes, cte)

		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	return ctes, nil
}

// parseWithStmt parses a statement starting with WITH: WITH ... SELECT, WITH ... UPDATE, WITH ... DELETE.
func (p *Parser) parseWithStmt() (nodes.Node, error) {
	start := p.pos()
	ctes, err := p.parseWithClause()
	if err != nil {
		return nil, err
	}

	switch p.cur.Type {
	case kwSELECT, kwTABLE, kwVALUES, '(':
		// A query primary or a parenthesized query body:
		//   WITH ... SELECT ...
		//   WITH ... TABLE t   |   WITH ... VALUES ROW(1)
		//   WITH ... (SELECT ...) [set-op] [ORDER BY / LIMIT]
		return p.parseQueryStatement(start, ctes)

	case kwINSERT, kwREPLACE:
		isReplace := p.cur.Type == kwREPLACE
		stmt, err := p.parseInsertOrReplace(isReplace)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = start
		return stmt, nil

	case kwUPDATE:
		stmt, err := p.parseUpdateStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = start
		return stmt, nil

	case kwDELETE:
		stmt, err := p.parseDeleteStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = start
		return stmt, nil

	default:
		return nil, &ParseError{
			Message:  "expected SELECT, INSERT, UPDATE, DELETE, or '(' after WITH clause",
			Position: p.cur.Loc,
		}
	}
}

// MySQL sql_yacc.yy: select_stmt_with_into permits INTO after a whole
// query expression. Keep it on the outer node, and out of subqueries and
// INSERT sources. A bare leaf already reads its own INTO.
func (p *Parser) parseQueryStatement(start int, ctes []*nodes.CommonTableExpr) (*nodes.SelectStmt, error) {
	sel, err := p.parseSelectClauseAndTrailing(start, ctes)
	if err != nil || sel == nil || p.cur.Type != kwINTO || p.noTrailingInto || selectHasInto(sel) {
		return sel, err
	}
	p.advance()
	into, err := p.parseIntoClause()
	if err != nil {
		return nil, err
	}
	sel.Into = into
	if sel.ForUpdate == nil {
		if err := p.parseLockingClauses(sel); err != nil {
			return nil, err
		}
	}
	sel.Loc.End = p.prev.End
	return sel, nil
}

// parseSelectStmt parses a complete query expression as a statement: an
// optional WITH clause, a query-expression body (a SELECT leaf, a parenthesized
// query, or a UNION/INTERSECT/EXCEPT chain), and any trailing ORDER BY / LIMIT.
// It is the entry point every query-bearing context uses (statement level,
// subqueries, INSERT/CTAS/VIEW sources, routine bodies).
func (p *Parser) parseSelectStmt() (*nodes.SelectStmt, error) {
	return p.parseSelectNoParens()
}

// parseSelectNoParens parses a query expression that is not itself wrapped in
// parentheses (PostgreSQL's select_no_parens): [WITH] select_clause
// [ORDER BY] [LIMIT/OFFSET]. The trailing ORDER BY / LIMIT bind at this OUTER
// level, which is what gives a parenthesized inner query and an outer clause
// distinct scopes.
func (p *Parser) parseSelectNoParens() (*nodes.SelectStmt, error) {
	start := p.pos()

	// Optional WITH clause (applies to the whole query expression).
	var ctes []*nodes.CommonTableExpr
	if p.cur.Type == kwWITH {
		var err error
		ctes, err = p.parseWithClause()
		if err != nil {
			return nil, err
		}
	}

	return p.parseSelectClauseAndTrailing(start, ctes)
}

// parseSelectClauseAndTrailing parses a select_clause followed by the trailing
// ORDER BY / LIMIT that applies to a parenthesized query or set-operation
// result. ctes (already parsed by the caller) and start (the position of the
// leading WITH / '(' / SELECT) are attached to the resulting node.
func (p *Parser) parseSelectClauseAndTrailing(start int, ctes []*nodes.CommonTableExpr) (*nodes.SelectStmt, error) {
	body, err := p.parseSelectClause(0)
	if err != nil {
		return nil, err
	}
	if body == nil { // collecting completion candidates
		return nil, nil
	}
	if len(ctes) > 0 {
		body.CTEs = ctes
	}
	body.Loc.Start = start

	// A trailing ORDER BY / LIMIT after a parenthesized query or a set operation
	// (i.e. after a ')') applies to the whole result. A bare SELECT leaf has
	// already consumed its own ORDER BY / LIMIT / locking greedily, so it is
	// skipped here (a second ORDER BY on a leaf is a duplicate the leaf rejects).
	if body.ParenSource != nil || body.SetOp != nodes.SetOpNone {
		if err := p.parseOuterOrderByLimit(body); err != nil {
			return nil, err
		}
	}

	body.Loc.End = p.prev.End
	return body, nil
}

// parseOuterOrderByLimit parses trailing ORDER BY, LIMIT/OFFSET, and locking
// clauses applying to a parenthesized query or set-operation result, onto stmt's
// own fields. MySQL accepts FOR UPDATE / LOCK IN SHARE MODE after a closing ')',
// unlike TiDB's leaf-only locking placement.
func (p *Parser) parseOuterOrderByLimit(stmt *nodes.SelectStmt) error {
	if p.cur.Type == kwORDER {
		p.advance()
		if _, err := p.expect(kwBY); err != nil {
			return err
		}
		orderBy, err := p.parseOrderByList()
		if err != nil {
			return err
		}
		stmt.OrderBy = orderBy
		if p.cur.Type == kwORDER {
			return &ParseError{Message: "duplicate ORDER BY clause", Position: p.cur.Loc}
		}
	}
	if _, ok := p.match(kwLIMIT); ok {
		limit, err := p.parseLimitClause()
		if err != nil {
			return err
		}
		stmt.Limit = limit
		if p.cur.Type == kwLIMIT {
			return &ParseError{Message: "duplicate LIMIT clause", Position: p.cur.Loc}
		}
	}
	return p.parseLockingClauses(stmt)
}

// parseSelectClause parses a select_clause: a query primary optionally combined
// with others via UNION / INTERSECT / EXCEPT, using precedence climbing
// (INTERSECT binds tighter than UNION/EXCEPT). minPrec is the minimum operator
// precedence this call will consume; the top-level no_parens call passes 0.
func (p *Parser) parseSelectClause(minPrec int) (*nodes.SelectStmt, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	left, err := p.parseSelectClausePrimary()
	if err != nil {
		return nil, err
	}
	if left == nil { // collecting completion candidates
		return nil, nil
	}

	for {
		prec := setOpPrecedence(p.cur.Type)
		if prec == 0 || prec < minPrec {
			return left, nil
		}

		var op nodes.SetOperation
		switch p.cur.Type {
		case kwUNION:
			op = nodes.SetOpUnion
		case kwEXCEPT:
			op = nodes.SetOpExcept
		case kwINTERSECT:
			op = nodes.SetOpIntersect
		}
		p.advance() // consume UNION/INTERSECT/EXCEPT

		// Completion: after the set-op keyword, offer ALL, DISTINCT, and the
		// query primaries an operand may begin with.
		p.checkCursor()
		if p.collectMode() {
			p.addTokenCandidate(kwALL)
			p.addTokenCandidate(kwDISTINCT)
			p.addTokenCandidate(kwSELECT)
			p.addTokenCandidate(kwTABLE)
			p.addTokenCandidate(kwVALUES)
			return nil, &ParseError{Message: "collecting"}
		}

		all := false
		if _, ok := p.match(kwALL); ok {
			all = true
		} else {
			p.match(kwDISTINCT)
		}

		// Completion: after ALL/DISTINCT, offer the query primaries.
		p.checkCursor()
		if p.collectMode() {
			p.addTokenCandidate(kwSELECT)
			p.addTokenCandidate(kwTABLE)
			p.addTokenCandidate(kwVALUES)
			return nil, &ParseError{Message: "collecting"}
		}

		// Right operand binds higher-precedence operators first; prec+1 keeps
		// same-precedence chains left-associative.
		right, err := p.parseSelectClause(prec + 1)
		if err != nil {
			return nil, err
		}

		// Hoist a trailing ORDER BY / LIMIT off an UNPARENTHESIZED last operand
		// onto the set-operation node: in MySQL they apply to the whole
		// combined result. A parenthesized operand is a ParenSource wrapper whose
		// own OrderBy/Limit are the OUTER scope, so the walk stops at it and its
		// inner clauses stay in place — e.g. "SELECT 1 UNION (SELECT 2 LIMIT 1)"
		// keeps LIMIT 1 on operand 2.
		var orderBy []*nodes.OrderByItem
		var limit *nodes.Limit
		rightLeaf := right
		for rightLeaf.SetOp != nodes.SetOpNone && rightLeaf.Right != nil {
			rightLeaf = rightLeaf.Right
		}
		if rightLeaf.ParenSource == nil {
			if len(rightLeaf.OrderBy) > 0 {
				orderBy = rightLeaf.OrderBy
				rightLeaf.OrderBy = nil
			}
			if rightLeaf.Limit != nil {
				limit = rightLeaf.Limit
				rightLeaf.Limit = nil
			}
		}

		left = &nodes.SelectStmt{
			Loc:     nodes.Loc{Start: left.Loc.Start, End: right.Loc.End},
			SetOp:   op,
			SetAll:  all,
			Left:    left,
			Right:   right,
			OrderBy: orderBy,
			Limit:   limit,
		}
	}
}

// parseSelectClausePrimary parses a single query primary: a parenthesized query
// (select_with_parens), a simple SELECT leaf, TABLE, or VALUES.
func (p *Parser) parseSelectClausePrimary() (*nodes.SelectStmt, error) {
	if p.cur.Type == '(' {
		return p.parseSelectWithParens()
	}
	if p.cur.Type == kwSELECT {
		return p.parseSimpleSelect()
	}
	// A TABLE or VALUES primary becomes a SelectStmt that holds the source and
	// is the only owner of the ORDER BY, LIMIT, and INTO after it, as in
	// MySQL's grammar (sql/sql_yacc.yy, 8.0.40): explicit_table (line 10064)
	// is TABLE table_ident and table_value_constructor (10057) is VALUES
	// values_row_list, while query_expression (9914) holds opt_order_clause
	// and opt_limit_clause and select_stmt_with_into (9863) the into_clause.
	// Had the source kept the clauses too, every walk would visit them twice,
	// and a TABLE nested in the ORDER BY of another would double the walk at
	// each level.
	if p.cur.Type == kwTABLE {
		table, err := p.parseExplicitTable()
		if err != nil {
			return nil, err
		}
		stmt := &nodes.SelectStmt{Loc: table.Loc, TableSource: table}
		if err := p.parseQueryPrimaryTail(stmt); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.End
		return stmt, nil
	}
	if p.cur.Type == kwVALUES {
		values, err := p.parseValuesConstructor()
		if err != nil {
			return nil, err
		}
		stmt := &nodes.SelectStmt{Loc: values.Loc, ValuesSource: values}
		if err := p.parseQueryPrimaryTail(stmt); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.End
		return stmt, nil
	}
	if p.cur.Type == tokEOF {
		return nil, p.syntaxErrorAtCur()
	}
	return nil, &ParseError{
		Message:  "expected SELECT, TABLE, VALUES, or '('",
		Position: p.cur.Loc,
	}
}

func isQueryPrimaryStartToken(tokenType int) bool {
	switch tokenType {
	case kwSELECT, kwWITH, kwTABLE, kwVALUES:
		return true
	default:
		return false
	}
}

func (p *Parser) isQueryExpressionStart() bool {
	if isQueryPrimaryStartToken(p.cur.Type) {
		return true
	}
	if p.cur.Type != '(' {
		return false
	}
	// A leading run of '(' may open either a parenthesized query expression
	// — `((SELECT ...))`, `((SELECT 1) UNION (SELECT 2))` — or a parenthesized
	// scalar expression — `((a = b))`, the redundant-paren form MySQL emits for
	// a view's join ON condition (SHOW CREATE VIEW renders `on(((a) and (b)))`).
	// A fixed one-token lookahead cannot tell them apart; scan past the run of
	// '(' to the first non-'(' token — a query primary (SELECT/WITH/TABLE/VALUES)
	// means a query expression, anything else means a scalar expression.
	return isQueryPrimaryStartToken(p.firstTokenPastParens().Type)
}

// scanState captures the full lexical scan position so a speculative lookahead
// can rewind without consuming input. The Lexer is a flat value (string + ints),
// so a shallow copy snapshots its position; the buffered next token and the
// current/previous tokens complete the parser's scan cursor. The completion
// `collecting` latch is position-derived (it arms when the scan reaches the
// cursor offset), so rewinding the scan rewinds it too — a speculative parse
// that crossed the cursor must not leave collect mode armed for the reparse.
type scanState struct {
	lexer      Lexer
	cur        Token
	prev       Token
	nextBuf    Token
	hasNext    bool
	collecting bool
	// Lengths of the CandidateSet's position slices at save time. Unlike the
	// set-valued token/rule candidates, these are plain appends, so a rewound
	// speculative parse would duplicate every offset it recorded; restore
	// truncates back to the snapshot.
	ctePosLen   int
	aliasPosLen int
}

func (p *Parser) saveScan() scanState {
	s := scanState{lexer: *p.lexer, cur: p.cur, prev: p.prev, nextBuf: p.nextBuf, hasNext: p.hasNext, collecting: p.collecting}
	if p.candidates != nil {
		s.ctePosLen = len(p.candidates.CTEPositions)
		s.aliasPosLen = len(p.candidates.SelectAliasPositions)
	}
	return s
}

func (p *Parser) restoreScan(s scanState) {
	*p.lexer = s.lexer
	p.cur = s.cur
	p.prev = s.prev
	p.nextBuf = s.nextBuf
	p.hasNext = s.hasNext
	p.collecting = s.collecting
	if p.candidates != nil {
		if len(p.candidates.CTEPositions) > s.ctePosLen {
			p.candidates.CTEPositions = p.candidates.CTEPositions[:s.ctePosLen]
		}
		if len(p.candidates.SelectAliasPositions) > s.aliasPosLen {
			p.candidates.SelectAliasPositions = p.candidates.SelectAliasPositions[:s.aliasPosLen]
		}
	}
}

// firstTokenPastParens returns the first token at or after the current position
// that is not an opening parenthesis, without consuming input. It is the
// disambiguator for constructs that begin with a run of '(' whose meaning turns
// on the innermost head:
//   - a FROM-clause table factor — a (possibly nested) derived-table subquery
//     `((SELECT ...))` vs. a parenthesized join group `((a JOIN b) JOIN c)`;
//   - an expression '(' — a parenthesized query expression `((SELECT ...))` vs.
//     a parenthesized scalar expression `((a = b))`.
//
// In each case MySQL's grammar distinguishes by whether the innermost head is a
// query primary (SELECT/WITH/TABLE/VALUES) or not; a fixed one-token lookahead
// on '(' cannot, so we scan past the parens speculatively and rewind.
//
// Every '(' of a run shares the run's answer, and the parser asks again at each
// nesting level as it descends, so the last scan is cached: a '(' starting
// between the run's first '(' and the token past it is in that run. Without
// the cache, n nested parens cost O(n²) token scans.
func (p *Parser) firstTokenPastParens() Token {
	if p.cur.Type == '(' && p.cur.Loc >= p.parenRunStart && p.cur.Loc < p.parenRunPast.Loc {
		return p.parenRunPast
	}
	saved := p.saveScan()
	defer p.restoreScan(saved)
	start := p.cur.Loc
	for p.cur.Type == '(' {
		p.advance()
	}
	p.parenRunStart, p.parenRunPast = start, p.cur
	return p.cur
}

// parseSelectWithParens parses a parenthesized query expression (PostgreSQL's
// select_with_parens): '(' select_no_parens ')'. It returns a WRAPPER node
// whose ParenSource is the inner query; the wrapper's own ORDER BY / LIMIT hold
// any OUTER trailing clauses attached by the enclosing no_parens. Unlike
// PostgreSQL (which unwraps the inner query and would overwrite its clause),
// MySQL accepts and must preserve BOTH scopes — e.g. "(SELECT 1 LIMIT 5) LIMIT
// 2" — so the parens materialize as a real node. The unconditional delegation to
// parseSelectNoParens left-factors the grammar so a nested "((...))" and a
// parenthesized set-op operand are parsed by the same path.
//
// The result depends only on where the parse starts and how deeply it is
// nested, so a failure is recorded (see parenQueryFail) and returned again
// without reparsing. Completion mode records its failures with the effects a
// reparse would repeat (see parenQueryReplay).
//
// A record made at nesting depth d stands for a parse that passed every
// enterNesting it reached from d; started no deeper, a reparse passes them
// all again and fails the same way, so the record is replayed only then.
// Started deeper, a reparse may reach the nesting limit first, so it parses
// again. A record never holds a nesting error, which depends on the depth the
// parse started at.
func (p *Parser) parseSelectWithParens() (*nodes.SelectStmt, error) {
	start := p.pos()
	if r, ok := p.parenQueryFail[start]; ok && p.depth <= r.depth {
		return nil, r.err
	}
	if p.completing {
		return p.parseSelectWithParensCompleting(start)
	}
	depth := p.depth
	sel, err := p.parseSelectWithParensAt(start)
	if err != nil && !isNestingError(err) {
		if p.parenQueryFail == nil {
			p.parenQueryFail = make(map[int]parenQueryFailRecord)
		}
		p.parenQueryFail[start] = parenQueryFailRecord{err: err, depth: depth}
	}
	return sel, err
}

// parenQueryFailRecord is a parseSelectWithParens failure outside completion
// mode and the nesting depth the failed parse started at.
type parenQueryFailRecord struct {
	err   error
	depth int
}

// parenQueryKey identifies a completion-mode parse of a parenthesized query
// expression: the offset of its '(' and whether collection was armed when it
// began, the one piece of parser state besides the input that steers it.
type parenQueryKey struct {
	start      int
	collecting bool
}

// parenQueryFailure is a completion-mode parseSelectWithParens failure and
// what reparsing from the same place would do again: stop the scan at the
// same token, and record the same CTE and select-alias positions. The token
// and rule candidates it collected are in their sets already, which a reparse
// would leave unchanged.
type parenQueryFailure struct {
	err      error
	end      scanState
	ctePos   []int
	aliasPos []int
	depth    int // the nesting depth the failed parse started at
}

// parseSelectWithParensCompleting is parseSelectWithParens in completion
// mode. Returning a failure again without its effects would lose candidates,
// so a replay restores them instead of reparsing, which keeps the speculation
// at every level of `((((SELECT 1) = 0) = 0) = 0)` linear: reparsing took 8 s
// at 10,000 levels. As outside completion mode, a record is replayed only at
// its own nesting depth or shallower, and a failure at the nesting limit is
// not recorded.
func (p *Parser) parseSelectWithParensCompleting(start int) (*nodes.SelectStmt, error) {
	key := parenQueryKey{start: start, collecting: p.collecting}
	if f, ok := p.parenQueryReplay[key]; ok && p.depth <= f.depth {
		e := f.end
		*p.lexer = e.lexer
		p.cur, p.prev, p.nextBuf, p.hasNext, p.collecting = e.cur, e.prev, e.nextBuf, e.hasNext, e.collecting
		if p.candidates != nil {
			p.candidates.CTEPositions = append(p.candidates.CTEPositions, f.ctePos...)
			p.candidates.SelectAliasPositions = append(p.candidates.SelectAliasPositions, f.aliasPos...)
		}
		return nil, f.err
	}
	depth := p.depth
	before := p.saveScan()
	sel, err := p.parseSelectWithParensAt(start)
	if err == nil {
		return sel, nil
	}
	if isNestingError(err) {
		return nil, err
	}
	f := &parenQueryFailure{err: err, end: p.saveScan(), depth: depth}
	if cs := p.candidates; cs != nil {
		if len(cs.CTEPositions) > before.ctePosLen {
			f.ctePos = append([]int(nil), cs.CTEPositions[before.ctePosLen:]...)
		}
		if len(cs.SelectAliasPositions) > before.aliasPosLen {
			f.aliasPos = append([]int(nil), cs.SelectAliasPositions[before.aliasPosLen:]...)
		}
	}
	if p.parenQueryReplay == nil {
		p.parenQueryReplay = make(map[parenQueryKey]*parenQueryFailure)
	}
	p.parenQueryReplay[key] = f
	return nil, err
}

func (p *Parser) parseSelectWithParensAt(start int) (*nodes.SelectStmt, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	inner, err := p.parseSelectNoParens()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.SelectStmt{
		Loc:         nodes.Loc{Start: start, End: p.prev.End},
		ParenSource: inner,
	}, nil
}

// parseSimpleSelect parses a single SELECT query primary (no leading WITH, no
// trailing set operation). It greedily consumes its own ORDER BY / LIMIT /
// locking; the enclosing select_clause hoists an unparenthesized last operand's
// ORDER BY / LIMIT onto the set-op node.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/select.html
//
//	SELECT
//	    [ALL | DISTINCT | DISTINCTROW] [HIGH_PRIORITY] [STRAIGHT_JOIN]
//	    [SQL_CALC_FOUND_ROWS] select_expr [, select_expr] ...
//	    [FROM table_references] [WHERE where_condition]
//	    [GROUP BY ... [WITH ROLLUP]] [HAVING ...] [WINDOW ...]
//	    [ORDER BY ...] [LIMIT {[offset,] row_count | row_count OFFSET offset}]
//	    [FOR {UPDATE | SHARE} ...] [INTO OUTFILE 'file_name']
func (p *Parser) parseSimpleSelect() (*nodes.SelectStmt, error) {
	start := p.pos()

	p.advance() // consume SELECT

	// Completion: after SELECT keyword, offer select-expression candidates.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwDISTINCT)
		p.addTokenCandidate(kwALL)
		p.addRuleCandidate("columnref")
		p.addRuleCandidate("func_name")
		return nil, &ParseError{Message: "collecting"}
	}

	stmt := &nodes.SelectStmt{Loc: nodes.Loc{Start: start}}

	// Parse SELECT options
	for {
		switch p.cur.Type {
		case kwALL:
			stmt.DistinctKind = nodes.DistinctAll
			p.advance()
			continue
		case kwDISTINCT, kwDISTINCTROW:
			stmt.DistinctKind = nodes.DistinctOn
			p.advance()
			continue
		case kwHIGH_PRIORITY:
			stmt.HighPriority = true
			p.advance()
			continue
		case kwSTRAIGHT_JOIN:
			stmt.StraightJoin = true
			p.advance()
			continue
		case kwSQL_CALC_FOUND_ROWS:
			stmt.CalcFoundRows = true
			p.advance()
			continue
		case kwSQL_SMALL_RESULT:
			stmt.SmallResult = true
			p.advance()
			continue
		case kwSQL_BIG_RESULT:
			stmt.BigResult = true
			p.advance()
			continue
		case kwSQL_BUFFER_RESULT:
			stmt.BufferResult = true
			p.advance()
			continue
		case kwSQL_NO_CACHE:
			stmt.NoCache = true
			p.advance()
			continue
		}
		break
	}

	// Parse select expression list
	targets, err := p.parseSelectExprList()
	if err != nil {
		return nil, err
	}
	stmt.TargetList = targets

	// Completion: after select target list, offer clause keywords.
	p.checkCursor()
	if p.collectMode() {
		for _, tok := range []int{kwINTO, kwFROM, kwWHERE, kwGROUP, kwHAVING, kwORDER, kwLIMIT, kwFOR} {
			p.addTokenCandidate(tok)
		}
		return nil, &ParseError{Message: "collecting"}
	}

	// INTO clause (position 1: after select_expr, before FROM)
	if p.cur.Type == kwINTO {
		p.advance()
		into, err := p.parseIntoClause()
		if err != nil {
			return nil, err
		}
		stmt.Into = into
	}

	// FROM clause
	if _, ok := p.match(kwFROM); ok {
		// FROM DUAL stands alone: `FROM t, dual`, `FROM dual JOIN t` and `FROM (dual)` are each
		// a 1064, and so is an alias on it.
		if p.cur.Type == kwDUAL {
			tok := p.advance()
			stmt.From = []nodes.TableExpr{&nodes.TableRef{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Name: "dual"}}
		} else {
			from, err := p.parseTableReferenceList()
			if err != nil {
				return nil, err
			}
			stmt.From = from
		}
	}

	// WHERE clause — MySQL allows WHERE without FROM (e.g., SELECT 1 WHERE 1=1)
	if p.cur.Type == kwWHERE {
		p.advance()
		where, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if !p.collectMode() && where == nil {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Where = where

		// Reject duplicate WHERE
		if p.cur.Type == kwWHERE {
			return nil, &ParseError{
				Message:  "duplicate WHERE clause",
				Position: p.cur.Loc,
			}
		}
	}

	// GROUP BY clause — MySQL allows GROUP BY without FROM
	if p.cur.Type == kwGROUP {
		p.advance()
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		groupBy, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		stmt.GroupBy = groupBy

		// Completion: after GROUP BY list, offer follow-set keywords.
		p.checkCursor()
		if p.collectMode() {
			p.addTokenCandidate(kwHAVING)
			p.addTokenCandidate(kwORDER)
			p.addTokenCandidate(kwLIMIT)
			p.addTokenCandidate(kwWITH)
			return nil, &ParseError{Message: "collecting"}
		}

		// WITH ROLLUP
		if p.cur.Type == kwWITH {
			p.advance()
			if _, ok := p.match(kwROLLUP); ok {
				stmt.WithRollup = true
			}
		}

		// Reject duplicate GROUP BY
		if p.cur.Type == kwGROUP {
			return nil, &ParseError{
				Message:  "duplicate GROUP BY clause",
				Position: p.cur.Loc,
			}
		}
	}

	// HAVING clause — MySQL allows HAVING without FROM
	if p.cur.Type == kwHAVING {
		p.advance()
		having, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if !p.collectMode() && having == nil {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Having = having
	}

	// WINDOW clause: WINDOW window_name AS (window_spec) [, ...]
	if p.cur.Type == kwWINDOW {
		p.advance()
		defs, err := p.parseNamedWindowList()
		if err != nil {
			return nil, err
		}
		stmt.WindowClause = defs
	}

	// ORDER BY clause
	if p.cur.Type == kwORDER {
		p.advance()
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		orderBy, err := p.parseOrderByList()
		if err != nil {
			return nil, err
		}
		stmt.OrderBy = orderBy

		// WITH ROLLUP (MySQL 8.0.12+)
		if p.cur.Type == kwWITH {
			next := p.peekNext()
			if next.Type == kwROLLUP {
				p.advance() // consume WITH
				p.advance() // consume ROLLUP
				stmt.OrderByWithRollup = true
			}
		}

		// Reject duplicate ORDER BY
		if p.cur.Type == kwORDER {
			return nil, &ParseError{
				Message:  "duplicate ORDER BY clause",
				Position: p.cur.Loc,
			}
		}
	}

	// LIMIT clause
	if _, ok := p.match(kwLIMIT); ok {
		limit, err := p.parseLimitClause()
		if err != nil {
			return nil, err
		}
		stmt.Limit = limit
	}

	// INTO clause (position 2: after LIMIT, before the locking clause).
	//
	// MySQL takes INTO after the whole query expression, not between its
	// clauses: select_stmt_with_into (sql/sql_yacc.yy line 9863) is
	// query_expression into_clause [locking_clause_list], and
	// query_expression (9914) is where opt_order_clause and opt_limit_clause
	// live. So "... INTO OUTFILE 'f' FOR UPDATE" parses and
	// "... INTO OUTFILE 'f' ORDER BY a" and "... INTO OUTFILE 'f' LIMIT 1" are
	// syntax errors (container-verified). An INTO before FROM (position 1
	// above) is a separate rule, query_specification's own into_clause.
	if !p.noTrailingInto && p.cur.Type == kwINTO && stmt.Into == nil {
		p.advance()
		into, err := p.parseIntoClause()
		if err != nil {
			return nil, err
		}
		stmt.Into = into
	}

	// FOR UPDATE / FOR SHARE / LOCK IN SHARE MODE
	if err := p.parseLockingClauses(stmt); err != nil {
		return nil, err
	}

	// INTO clause (position 3: after the locking clause)
	if !p.noTrailingInto && p.cur.Type == kwINTO && stmt.Into == nil {
		p.advance()
		into, err := p.parseIntoClause()
		if err != nil {
			return nil, err
		}
		stmt.Into = into
	}

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseSelectExprList parses a comma-separated list of select expressions.
func (p *Parser) parseSelectExprList() ([]nodes.ExprNode, error) {
	var list []nodes.ExprNode

	for {
		// Completion: at the start of each select expression, offer column/function candidates.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("func_name")
			return nil, &ParseError{Message: "collecting"}
		}

		// Soft-fail: if the current token is a clause keyword (e.g. FROM in
		// "SELECT FROM t"), return what we have instead of parsing it as an
		// identifier. MySQL keywords are non-reserved and would otherwise be
		// consumed as column names, preventing completion on subsequent clauses.
		if p.completing && p.isClauseKeyword() {
			break
		}

		// The bare `*` is an arm of the list itself and its first item only:
		// `SELECT a, *` and `SELECT *, *` are 1064s, where `SELECT *, a` and
		// `SELECT a, t.*` parse.
		//
		// Ref: select_item_list, `select_item_list ',' select_item | select_item |
		// '*'`, in MySQL 8.0 sql/sql_yacc.yy.
		if len(list) > 0 && p.cur.Type == '*' {
			return nil, p.syntaxErrorAtCur()
		}

		target, err := p.parseSelectExpr()
		if err != nil {
			return nil, err
		}
		if target == nil {
			break // soft-fail: no expression found, return what we have
		}
		list = append(list, target)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	return list, nil
}

// parseSelectExpr parses one item of a select list: a wildcard, or an expression
// and its alias (expr [AS alias]).
func (p *Parser) parseSelectExpr() (nodes.ExprNode, error) {
	start := p.pos()

	// A wildcard is a select item of its own and no expr, so it takes no alias and
	// no operator: the server answers 1064 for `SELECT * x`, `SELECT t.* x`,
	// `SELECT * = 1` and `SELECT t.* + 1`.
	//
	// Ref: the '*' arm of select_item_list, table_wild, and `expr select_alias`
	// of select_item in MySQL 8.0 sql/sql_yacc.yy.
	if wildcard, err := p.parseSelectWildcard(); wildcard != nil || err != nil {
		return wildcard, err
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, nil // soft-fail: no expression found (e.g. SELECT FROM)
	}
	// An INTERVAL literal is an operand of + and -, not an item: `SELECT INTERVAL
	// 1 DAY` and `DO INTERVAL 1 DAY a` are 1064s. Ref: simple_expr's `INTERVAL_SYM
	// expr interval '+' expr` in MySQL 8.0 sql/sql_yacc.yy.
	if isBareInterval(expr) {
		return nil, p.syntaxErrorAtCur()
	}

	// Check for AS alias or implicit alias
	var alias string
	if _, ok := p.match(kwAS); ok {
		aliasLoc := p.pos()
		name, _, err := p.parseIdentOrText()
		if err != nil {
			return nil, err
		}
		alias = name
		if p.completing {
			p.addSelectAliasPosition(aliasLoc)
		}
	} else if (p.isIdentToken() || p.cur.Type == tokSCONST) && !p.isSelectTerminator() {
		// Implicit alias (identifier or string literal without AS), but not if it's a keyword that starts the next clause
		aliasLoc := p.pos()
		alias, _, err = p.parseIdentOrText()
		if err != nil {
			return nil, err
		}
		if p.completing {
			p.addSelectAliasPosition(aliasLoc)
		}
	}

	if alias != "" {
		return &nodes.ResTarget{
			Loc:  nodes.Loc{Start: start, End: p.prev.End},
			Name: alias,
			Val:  expr,
		}, nil
	}

	return expr, nil
}

// parseSelectWildcard reads the wildcard at the current token: `*`, `tbl.*` or
// `db.tbl.*`. It returns nil and consumes nothing when the tokens spell none of
// them. A select list and DO are the only readers of a wildcard: parseExpr reads none,
// which is what keeps `*` and `t.*` out of every operand, argument and clause.
// COUNT(*) is COUNT's own production.
func (p *Parser) parseSelectWildcard() (nodes.ExprNode, error) {
	start := p.pos()
	if p.cur.Type == '*' {
		p.advance()
		return &nodes.StarExpr{Loc: nodes.Loc{Start: start, End: p.prev.End}}, nil
	}
	qualifiers := p.wildcardQualifiers()
	if qualifiers == 0 {
		return nil, nil
	}
	ref := &nodes.ColumnRef{Star: true}
	for i := 0; i < qualifiers; i++ {
		name, _, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}
		p.advance() // consume '.'

		// Completion: after "table." and "schema.table.", offer columnref
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			return nil, &ParseError{Message: "collecting"}
		}
		ref.Schema, ref.Table = ref.Table, name
	}
	// A three-part wildcard holds its database to check_db_name while it parses,
	// and an empty name is one it refuses, so the count of names decides and not
	// the name: table_wild in MySQL 8.0 sql/sql_yacc.yy.
	if qualifiers == 2 {
		if err := refuseDatabaseName(ref.Schema, start); err != nil {
			return nil, err
		}
	}
	p.advance() // consume '*'
	ref.Loc = nodes.Loc{Start: start, End: p.prev.End}
	return ref, nil
}

// wildcardQualifiers reports how many names qualify the `*` the next tokens
// spell: 1 for `tbl.*`, 2 for `db.tbl.*`, and 0 when they spell neither. It
// consumes nothing.
func (p *Parser) wildcardQualifiers() int {
	scan := p.saveScan()
	defer p.restoreScan(scan)
	for n := 1; n <= 2; n++ {
		if !p.isIdentToken() || p.peekNext().Type != '.' {
			return 0
		}
		p.advance() // the name
		p.advance() // '.'
		if p.cur.Type == '*' {
			return n
		}
	}
	return 0
}

// parseDerivedColumnList parses an optional parenthesized column alias list
// for derived tables: (col1, col2, ...).
// MySQL 8.0.14+ syntax: (SELECT ...) AS alias(c1, c2).
func (p *Parser) parseDerivedColumnList() ([]string, error) {
	p.advance() // consume '('
	var cols []string
	for {
		name, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		cols = append(cols, name)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return cols, nil
}

// isClauseKeyword returns true if the current token is a core SQL clause keyword.
// In MySQL, these keywords are non-reserved (can be used as identifiers), so the
// bottom-level expression parser won't soft-fail on them. This check is needed in
// completion mode to prevent clause keywords from being consumed as column names
// when the SELECT expression list is empty (e.g. "SELECT FROM t").
func (p *Parser) isClauseKeyword() bool {
	switch p.cur.Type {
	case kwFROM, kwWHERE, kwGROUP, kwHAVING, kwORDER, kwLIMIT, kwFOR, kwINTO,
		kwUNION, kwINTERSECT, kwEXCEPT:
		return true
	}
	return false
}

// isSelectTerminator returns true if the current token starts a clause that terminates
// the select expression list. Used to avoid consuming clause keywords as aliases.
func (p *Parser) isSelectTerminator() bool {
	switch p.cur.Type {
	case kwFROM, kwWHERE, kwGROUP, kwHAVING, kwORDER, kwLIMIT, kwFOR, kwINTO,
		kwUNION, kwINTERSECT, kwEXCEPT, kwON, kwUSING, kwJOIN, kwINNER, kwLEFT,
		kwRIGHT, kwCROSS, kwNATURAL, kwWINDOW, kwWITH, kwLOCK, ';', tokEOF:
		return true
	}
	return false
}

// parseTableReferenceList parses a comma-separated list of table references (with joins).
func (p *Parser) parseTableReferenceList() ([]nodes.TableExpr, error) {
	var refs []nodes.TableExpr

	for {
		// Completion: at the start of each table reference, offer table_ref candidates.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			p.addRuleCandidate("database_ref")
			return nil, &ParseError{Message: "collecting"}
		}

		ref, err := p.parseTableReference()
		if err != nil {
			return nil, err
		}
		refs = append(refs, ref)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	return refs, nil
}

func foldTableReferenceList(refs []nodes.TableExpr) nodes.TableExpr {
	if len(refs) == 0 {
		return nil
	}
	left := refs[0]
	for i := 1; i < len(refs); i++ {
		left = &nodes.JoinClause{
			Loc:   nodes.Loc{Start: tableExprLoc(left).Start, End: tableExprLoc(refs[i]).End},
			Type:  nodes.JoinInner,
			Left:  left,
			Right: refs[i],
		}
	}
	return left
}

// parseTableReference parses a table reference (table_factor with optional joins).
func (p *Parser) parseTableReference() (nodes.TableExpr, error) {
	var left nodes.TableExpr
	var err error
	if p.cur.Type == '{' {
		left, err = p.parseODBCTableReference()
	} else {
		left, err = p.parseTableFactor()
	}
	if err != nil {
		return nil, err
	}

	// Completion: after a table factor, offer join keywords and post-FROM keywords.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwWHERE)
		p.addTokenCandidate(kwJOIN)
		p.addTokenCandidate(kwLEFT)
		p.addTokenCandidate(kwRIGHT)
		p.addTokenCandidate(kwCROSS)
		p.addTokenCandidate(kwNATURAL)
		p.addTokenCandidate(kwINNER)
		p.addTokenCandidate(kwSTRAIGHT_JOIN)
		p.addTokenCandidate(kwORDER)
		p.addTokenCandidate(kwGROUP)
		p.addTokenCandidate(kwHAVING)
		p.addTokenCandidate(kwLIMIT)
		p.addTokenCandidate(kwUNION)
		p.addTokenCandidate(kwFOR)
		return nil, &ParseError{Message: "collecting"}
	}

	return p.parseJoinChain(left, true)
}

// parseJoinChain extends a table reference with the joins that follow it.
//
// MySQL's join grammar is ambiguous and yacc resolves it by precedence: a
// conditionless plain/cross/inner JOIN and an outer (LEFT/RIGHT) JOIN let their
// right operand absorb the joins that follow, so a trailing ON can bind to a
// nested join (`a JOIN b JOIN c ON x ON y` is `a JOIN (b JOIN c ON x) ON y`),
// while STRAIGHT_JOIN and NATURAL joins bind left-deep.
//
// It is parsed with an explicit stack rather than by recursion, so a long chain
// — including a conditionless one like `t0 JOIN t1 JOIN ... JOIN tN` — builds a
// left-deep tree in a loop and is bounded by maxTreeHeight, never deepening the
// Go stack. operands and joinTypes are parallel: joinTypes[i] is an absorbing
// join between operands[i] and operands[i+1] that is still open because it has
// not met its ON/USING. A condition closes the rightmost open joins, inner
// first, which is what nests a stacked ON; what is still open at the end has no
// condition and collapses left-deep. allowChain is false in the right operand of
// a non-absorbing join, where no further join may attach. Container-verified
// against mysql:8.0.
func (p *Parser) parseJoinChain(left nodes.TableExpr, allowChain bool) (nodes.TableExpr, error) {
	if !allowChain {
		return left, nil
	}

	operands := []nodes.TableExpr{left}
	var joinTypes []nodes.JoinType
	// built holds the join nodes this chain created — a closed absorbing join or
	// a bound NATURAL/STRAIGHT join — which a conditionless join to the left
	// re-associates into, descending their left spine. A table or an explicitly
	// parenthesized group (parseTableFactor's result) is not in built and is left
	// whole, so `a JOIN (b RIGHT JOIN c)` keeps its grouping while `a JOIN b RIGHT
	// JOIN c` binds left-deep.
	built := map[*nodes.JoinClause]bool{}

	// reduceTop closes the rightmost open join with the condition just read.
	reduceTop := func(cond nodes.Node) {
		n := len(operands)
		right, leftOp := operands[n-1], operands[n-2]
		jt := joinTypes[len(joinTypes)-1]
		joinTypes = joinTypes[:len(joinTypes)-1]
		operands = operands[:n-1]
		reduced := &nodes.JoinClause{
			Loc:       nodes.Loc{Start: tableExprLoc(leftOp).Start, End: p.prev.End},
			Type:      jt,
			Left:      leftOp,
			Right:     right,
			Condition: cond,
		}
		built[reduced] = true
		operands[n-2] = reduced
	}

	for {
		jt, ok, err := p.matchJoinType()
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}

		// Completion: after JOIN keyword, offer table_ref candidates for the right-side table.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			p.addRuleCandidate("database_ref")
			return nil, &ParseError{Message: "collecting"}
		}

		rf, err := p.parseTableFactor()
		if err != nil {
			return nil, err
		}

		if joinAbsorbsRight(jt) {
			// Shift: the join stays open so a trailing stacked ON can bind to it.
			operands = append(operands, rf)
			joinTypes = append(joinTypes, jt)
		} else {
			// NATURAL / STRAIGHT bind to the top operand only; the open
			// absorbing joins to the left resolve around the result.
			top := operands[len(operands)-1]
			join := &nodes.JoinClause{
				Loc:   nodes.Loc{Start: tableExprLoc(top).Start},
				Type:  jt,
				Left:  top,
				Right: rf,
			}
			if err := p.parseJoinCondition(join); err != nil {
				return nil, err
			}
			join.Loc.End = p.prev.End
			built[join] = true
			operands[len(operands)-1] = join
		}

		// A run of conditions closes the open absorbing joins, inner first.
		for len(joinTypes) > 0 {
			cond, present, err := p.parseJoinConditionNode()
			if err != nil {
				return nil, err
			}
			if !present {
				break
			}
			reduceTop(cond)
		}
	}

	return p.collapseLeftDeep(operands, joinTypes, built)
}

// collapseLeftDeep folds the operands still open after the chain — conditionless
// joins — into a left-deep tree. When the right operand is a join this chain
// built, the join is pushed down that subtree's chain-built left spine so it
// binds left-deep: `a JOIN b JOIN c ON x` is `(a JOIN b) JOIN c ON x`, and `a
// JOIN b NATURAL LEFT JOIN c` is `(a JOIN b) NATURAL LEFT JOIN c`. The descent
// stops at a table or an explicitly parenthesized group, which is joined whole
// so its grouping survives. An outer (LEFT/RIGHT) join still open here never
// found its required ON/USING, so it is a syntax error.
func (p *Parser) collapseLeftDeep(operands []nodes.TableExpr, joinTypes []nodes.JoinType, built map[*nodes.JoinClause]bool) (nodes.TableExpr, error) {
	left := operands[0]
	for i, jt := range joinTypes {
		if jt == nodes.JoinLeft || jt == nodes.JoinRight {
			return nil, p.syntaxErrorAtCur()
		}
		right := operands[i+1]
		if r, ok := right.(*nodes.JoinClause); ok && built[r] {
			// Descend the chain-built left spine to its leftmost leaf and insert
			// `left jt leaf` there, pulling each spine node's start back to left.
			// A node not in built — a table or an explicit group — ends the
			// descent, so an explicit group is never reassociated into.
			start := tableExprLoc(left).Start
			cur := r
			cur.Loc.Start = start
			for {
				l, ok := cur.Left.(*nodes.JoinClause)
				if !ok || !built[l] {
					break
				}
				l.Loc.Start = start
				cur = l
			}
			leaf := cur.Left
			cur.Left = &nodes.JoinClause{
				Loc:   nodes.Loc{Start: start, End: tableExprLoc(leaf).End},
				Type:  jt,
				Left:  left,
				Right: leaf,
			}
			left = r
			continue
		}
		left = &nodes.JoinClause{
			Loc:   nodes.Loc{Start: tableExprLoc(left).Start, End: tableExprLoc(right).End},
			Type:  jt,
			Left:  left,
			Right: right,
		}
	}
	return left, nil
}

// joinAbsorbsRight reports whether a join's right operand may absorb the joins
// that follow it. A plain/cross/inner JOIN and an outer (LEFT/RIGHT) JOIN do;
// STRAIGHT_JOIN and NATURAL joins bind left-deep. See parseJoinChain for the
// grammar; container-verified against mysql:8.0.
func joinAbsorbsRight(jt nodes.JoinType) bool {
	switch jt {
	case nodes.JoinInner, nodes.JoinCross, nodes.JoinLeft, nodes.JoinRight:
		return true
	default: // JoinStraight, JoinNatural, JoinNaturalLeft, JoinNaturalRight
		return false
	}
}

// parseJoinCondition reads the ON or USING clause for a non-absorbing join
// (NATURAL or STRAIGHT_JOIN) and records it. A NATURAL join forbids one;
// STRAIGHT_JOIN takes either or none. The absorbing joins read their condition
// through parseJoinConditionNode, which parseJoinChain attaches as it closes
// them. Container-verified against mysql:8.0.
func (p *Parser) parseJoinCondition(join *nodes.JoinClause) error {
	switch join.Type {
	case nodes.JoinNatural, nodes.JoinNaturalLeft, nodes.JoinNaturalRight:
		// A NATURAL join names no condition; an ON/USING that follows is a
		// syntax error, left where it sits for the caller to report.
		return nil
	}
	cond, present, err := p.parseJoinConditionNode()
	if err != nil {
		return err
	}
	if present {
		join.Condition = cond
	}
	return nil
}

// parseJoinConditionNode reads an ON or USING clause if one is present and
// returns it; present is false when the next token is neither.
func (p *Parser) parseJoinConditionNode() (nodes.Node, bool, error) {
	condStart := p.pos()
	if _, ok := p.match(kwON); ok {
		// Completion: after ON keyword, offer columnref candidates for join condition.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			return nil, false, &ParseError{Message: "collecting"}
		}
		condStart = p.pos()
		cond, err := p.parseExpr()
		if err != nil {
			return nil, false, err
		}
		if cond == nil {
			return nil, false, p.syntaxErrorAtCur()
		}
		return &nodes.OnCondition{Loc: nodes.Loc{Start: condStart, End: p.prev.End}, Expr: cond}, true, nil
	}
	if _, ok := p.match(kwUSING); ok {
		// For USING, we manually consume '(' so we can add a completion checkpoint inside.
		if _, err := p.expect('('); err != nil {
			return nil, false, err
		}
		// Completion: after USING (, offer columnref candidates for shared columns.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			return nil, false, &ParseError{Message: "collecting"}
		}
		var cols []string
		for {
			name, _, err := p.parseIdent()
			if err != nil {
				return nil, false, err
			}
			cols = append(cols, name)
			if p.cur.Type != ',' {
				break
			}
			p.advance()
		}
		if _, err := p.expect(')'); err != nil {
			return nil, false, err
		}
		return &nodes.UsingCondition{Loc: nodes.Loc{Start: condStart, End: p.prev.End}, Columns: cols}, true, nil
	}
	return nil, false, nil
}

// matchJoinType checks for a join keyword combination and returns the join type.
// Returns an error if a join modifier keyword (INNER, LEFT, etc.) is found but
// the required JOIN keyword is missing.
func (p *Parser) matchJoinType() (nodes.JoinType, bool, error) {
	switch p.cur.Type {
	case kwJOIN:
		p.advance()
		return nodes.JoinInner, true, nil
	case kwINNER:
		p.advance()
		if _, err := p.expect(kwJOIN); err != nil {
			return 0, false, err
		}
		return nodes.JoinInner, true, nil
	case kwLEFT:
		p.advance()
		p.match(kwOUTER)
		if _, err := p.expect(kwJOIN); err != nil {
			return 0, false, err
		}
		return nodes.JoinLeft, true, nil
	case kwRIGHT:
		p.advance()
		p.match(kwOUTER)
		if _, err := p.expect(kwJOIN); err != nil {
			return 0, false, err
		}
		return nodes.JoinRight, true, nil
	case kwCROSS:
		p.advance()
		if _, err := p.expect(kwJOIN); err != nil {
			return 0, false, err
		}
		return nodes.JoinCross, true, nil
	case kwNATURAL:
		p.advance()
		// NATURAL [LEFT|RIGHT] [OUTER] JOIN
		if _, ok := p.match(kwLEFT); ok {
			p.match(kwOUTER)
			if _, err := p.expect(kwJOIN); err != nil {
				return 0, false, err
			}
			return nodes.JoinNaturalLeft, true, nil
		}
		if _, ok := p.match(kwRIGHT); ok {
			p.match(kwOUTER)
			if _, err := p.expect(kwJOIN); err != nil {
				return 0, false, err
			}
			return nodes.JoinNaturalRight, true, nil
		}
		// NATURAL opt_inner JOIN: mysql:8.0.46 runs NATURAL INNER JOIN.
		// Ref: natural_join_type in MySQL 8.0 sql/sql_yacc.yy.
		p.match(kwINNER)
		if _, err := p.expect(kwJOIN); err != nil {
			return 0, false, err
		}
		return nodes.JoinNatural, true, nil
	case kwSTRAIGHT_JOIN:
		p.advance()
		return nodes.JoinStraight, true, nil
	}
	return 0, false, nil
}

// parenOpensQuery reports whether the '(' at p.cur opens a parenthesized
// query expression, as opposed to a join group or a parenthesized expression,
// without consuming input. It does when its content begins with a query
// primary, or begins with a block that opens a query and is followed by a
// token that continues a query expression: the ')', a set operator, ORDER BY,
// LIMIT, or a locking clause. Any other token past that inner block makes it
// the first operand of something else: a derived table in a join group,
// `((SELECT 1) d JOIN t ON ...)`, as MySQL writes a view over a derived table
// joined to a table.
//
// MySQL 8.0.46 sql/sql_yacc.yy: a derived_table (line 12072) is a
// query_expression_parens (9965) with its alias, and joined_table_parens
// (12067) and table_reference_list_parens (12045) may begin with one; inside
// query_expression_parens, a parenthesized operand is followed by UNION,
// EXCEPT, INTERSECT (query_expression_body, 9930), ORDER BY, LIMIT, a
// locking clause (query_expression_with_opt_locking_clauses, 13299), or the
// ')'.
//
// A block's verdict depends only on the run of '(' it starts and the token
// after each of their blocks, so the verdicts of a run are recorded together,
// and a scan records the token after every block it passes: asking again at
// each level as the parser descends costs nothing.
func (p *Parser) parenOpensQuery() bool {
	if p.cur.Type != '(' {
		return false
	}
	if v, ok := p.parenQuery[p.cur.Loc]; ok {
		return v
	}
	if !p.isQueryExpressionStart() {
		return false
	}
	saved := p.saveScan()
	defer p.restoreScan(saved)
	var run []int
	for p.cur.Type == '(' {
		run = append(run, p.cur.Loc)
		p.advance()
	}
	if len(run) == 1 {
		return true
	}
	if _, ok := p.parenAfter[run[0]]; !ok {
		p.restoreScan(saved)
		p.scanParenBlock()
	}
	if p.parenQuery == nil {
		p.parenQuery = make(map[int]bool)
	}
	query := true
	p.parenQuery[run[len(run)-1]] = query
	for i := len(run) - 2; i >= 0; i-- {
		query = query && continuesParenQuery(p.parenAfter[run[i+1]])
		p.parenQuery[run[i]] = query
	}
	return query
}

// continuesParenQuery reports whether a token of type tokenType, following a
// parenthesized query that opens a block, keeps the block a query expression.
// The end of input does, so an unclosed block reads as it did before the
// inner block was looked at.
func continuesParenQuery(tokenType int) bool {
	switch tokenType {
	case ')', kwUNION, kwEXCEPT, kwINTERSECT, kwORDER, kwLIMIT, kwFOR, kwLOCK, tokEOF:
		return true
	default:
		return false
	}
}

// scanParenBlock consumes the block the '(' at p.cur opens, through its
// matching ')', and records in parenAfter, for every '(' in it, the type of
// the token after its matching ')' (tokEOF for one never closed).
func (p *Parser) scanParenBlock() {
	if p.parenAfter == nil {
		p.parenAfter = make(map[int]int)
	}
	var open []int
	for {
		switch p.cur.Type {
		case '(':
			open = append(open, p.cur.Loc)
		case ')':
			loc := open[len(open)-1]
			open = open[:len(open)-1]
			p.advance()
			p.parenAfter[loc] = p.cur.Type
			if len(open) == 0 {
				return
			}
			continue
		case tokEOF:
			for _, loc := range open {
				p.parenAfter[loc] = tokEOF
			}
			return
		}
		p.advance()
	}
}

// parseTableFactor parses a table factor: table_ref, subquery, LATERAL subquery, or parenthesized table_references.
// parseOutfileFields parses the one-or-more items of a FIELDS clause in SELECT ... INTO
// OUTFILE, the same field_term list LOAD DATA reads: BY is required, the value is a string,
// hex or bit literal, and the items come in any order and may repeat.
//
// Ref: field_term in MySQL 8.0 sql/sql_yacc.yy.
func (p *Parser) parseOutfileFields(into *nodes.IntoClause) error {
	for n := 0; ; n++ {
		var target *string
		switch p.cur.Type {
		case kwTERMINATED:
			target = &into.FieldsTerminatedBy
		case kwOPTIONALLY:
			p.advance()
			if p.cur.Type != kwENCLOSED {
				return p.syntaxErrorAtCur()
			}
			into.FieldsOptionalEncl = true
			target = &into.FieldsEnclosedBy
		case kwENCLOSED:
			target = &into.FieldsEnclosedBy
		case kwESCAPED:
			target = &into.FieldsEscapedBy
		default:
			if n == 0 {
				return p.syntaxErrorAtCur()
			}
			return nil
		}
		if err := p.parseOutfileTerminator(target); err != nil {
			return err
		}
	}
}

// parseOutfileLines parses the one-or-more items of a LINES clause, line_term.
func (p *Parser) parseOutfileLines(into *nodes.IntoClause) error {
	for n := 0; ; n++ {
		var target *string
		switch p.cur.Type {
		case kwSTARTING:
			target = &into.LinesStartingBy
		case kwTERMINATED:
			target = &into.LinesTerminatedBy
		default:
			if n == 0 {
				return p.syntaxErrorAtCur()
			}
			return nil
		}
		if err := p.parseOutfileTerminator(target); err != nil {
			return err
		}
	}
}

// parseOutfileTerminator reads BY and the value after the word that opens an item.
func (p *Parser) parseOutfileTerminator(target *string) error {
	p.advance()
	if _, err := p.expect(kwBY); err != nil {
		return err
	}
	v, err := p.parseFieldTerminator()
	if err != nil {
		return err
	}
	*target = v
	return nil
}

// refuseDerivedTableWithoutAlias is 1248, ER_DERIVED_MUST_HAVE_ALIAS, which the action for
// a derived table raises while it parses.
//
// Ref: derived_table in MySQL 8.0 sql/sql_yacc.yy.
func refuseDerivedTableWithoutAlias(pos int) error {
	return &ParseError{Message: "Every derived table must have its own alias", Position: pos}
}

func (p *Parser) parseTableFactor() (nodes.TableExpr, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	// LATERAL (SELECT ...) — LATERAL derived table
	if p.cur.Type == kwLATERAL {
		latStart := p.pos()
		p.advance() // consume LATERAL

		// A derived table, whatever query expression it holds: VALUES, TABLE, WITH or
		// a parenthesized body as well as SELECT.
		if p.cur.Type != '(' || !p.parenOpensQuery() {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()

		sel, err := p.parseSelectStmt()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}

		sub := &nodes.SubqueryExpr{
			Loc:     nodes.Loc{Start: latStart},
			Select:  sel,
			Lateral: true,
		}

		// Optional alias: [AS] alias
		if _, ok := p.match(kwAS); ok {
			alias, _, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			sub.Alias = alias
		} else if p.isIdentToken() && !p.isSelectTerminator() {
			alias, _, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			sub.Alias = alias
		}

		// Optional derived column alias list: AS t(c1, c2)
		if sub.Alias != "" && p.cur.Type == '(' {
			cols, err := p.parseDerivedColumnList()
			if err != nil {
				return nil, err
			}
			sub.Columns = cols
		}

		if sub.Alias == "" {
			return nil, refuseDerivedTableWithoutAlias(latStart)
		}

		sub.Loc.End = p.prev.End
		return sub, nil
	}

	if p.cur.Type == '(' {
		startPos := p.pos()

		// Disambiguate the parenthesized table factor. A leading run of '(' may
		// open either a derived-table subquery — `(SELECT ...)`, `((SELECT ...))`,
		// `((SELECT ...) UNION (...))` — or a parenthesized join group using
		// MySQL nested-join semantics — `(a JOIN b ON ...)`,
		// `((a LEFT JOIN b ON ...) JOIN c ON ...)` (the canonical SHOW CREATE VIEW
		// form for multi-table joins), whose first operand may itself be a
		// derived table — `((SELECT ...) d JOIN b ON ...)`. parenOpensQuery
		// tells them apart.
		derived := p.parenOpensQuery()
		p.advance()
		if derived {
			sel, err := p.parseSelectStmt()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}

			sub := &nodes.SubqueryExpr{
				Loc:    nodes.Loc{Start: startPos},
				Select: sel,
			}

			// Optional alias: [AS] alias
			if _, ok := p.match(kwAS); ok {
				alias, _, err := p.parseIdent()
				if err != nil {
					return nil, err
				}
				sub.Alias = alias
			} else if p.isIdentToken() && !p.isSelectTerminator() {
				alias, _, err := p.parseIdent()
				if err != nil {
					return nil, err
				}
				sub.Alias = alias
			}

			// Optional derived column alias list: AS t(c1, c2)
			if sub.Alias != "" && p.cur.Type == '(' {
				cols, err := p.parseDerivedColumnList()
				if err != nil {
					return nil, err
				}
				sub.Columns = cols
			}

			if sub.Alias == "" {
				return nil, refuseDerivedTableWithoutAlias(startPos)
			}

			sub.Loc.End = p.prev.End
			return sub, nil
		}

		// Parenthesized table references use MySQL nested-join semantics.
		refs, err := p.parseTableReferenceList()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		// MySQL parenthesizes a single table, a join, or a list of two or
		// more table references, but not a lone derived table or table
		// function: table_factor (8.0.46 sql_yacc.yy line 12034) has
		// single_table_parens, joined_table_parens, and
		// table_reference_list_parens, and no parenthesized derived_table or
		// table_function, so `((SELECT 1) d)` is a 1064 at the ')'.
		if len(refs) == 1 {
			switch refs[0].(type) {
			case *nodes.SubqueryExpr, *nodes.JsonTableExpr:
				return nil, p.syntaxErrorAtTok(p.prev)
			}
		}
		return foldTableReferenceList(refs), nil
	}

	// JSON_TABLE(expr, path COLUMNS (...)) AS alias
	if p.cur.Type == kwJSON_TABLE {
		return p.parseJsonTable()
	}

	// Regular table reference with alias
	return p.parseTableRefWithAlias()
}

// parseJsonTable parses JSON_TABLE(expr, path COLUMNS (column_list)) [AS] alias.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/json-table-functions.html
//
//	JSON_TABLE(
//	    expr,
//	    path COLUMNS (column_list)
//	) [AS] alias
//
//	column_list:
//	    column[, column][, ...]
//
//	column:
//	    name FOR ORDINALITY
//	  | name type PATH string_path [on_empty] [on_error]
//	  | name type EXISTS PATH string_path
//	  | NESTED [PATH] path COLUMNS (column_list)
//
//	on_empty:
//	    {NULL | DEFAULT json_string | ERROR} ON EMPTY
//
//	on_error:
//	    {NULL | DEFAULT json_string | ERROR} ON ERROR
func (p *Parser) parseJsonTable() (nodes.TableExpr, error) {
	start := p.pos()
	p.advance() // consume JSON_TABLE

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Parse the JSON expression
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, p.syntaxErrorAtCur()
	}

	if _, err := p.expect(','); err != nil {
		return nil, err
	}

	// Parse the path expression
	path, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if path == nil {
		return nil, p.syntaxErrorAtCur()
	}

	// COLUMNS
	if p.cur.Type != kwCOLUMNS {
		return nil, &ParseError{Message: "expected COLUMNS in JSON_TABLE", Position: p.cur.Loc}
	}
	p.advance()

	cols, err := p.parseJsonTableColumns()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	// [AS] alias (required for JSON_TABLE)
	p.match(kwAS)
	alias, _, aErr := p.parseIdent()
	if aErr != nil {
		return nil, aErr
	}

	return &nodes.JsonTableExpr{
		Loc:     nodes.Loc{Start: start, End: p.prev.End},
		Expr:    expr,
		Path:    path,
		Columns: cols,
		Alias:   alias,
	}, nil
}

// parseJsonTableColumns parses (column_list) for JSON_TABLE.
func (p *Parser) parseJsonTableColumns() ([]*nodes.JsonTableColumn, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	var cols []*nodes.JsonTableColumn
	for {
		col, err := p.parseJsonTableColumn()
		if err != nil {
			return nil, err
		}
		cols = append(cols, col)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return cols, nil
}

// parseJsonTableColumn parses a single JSON_TABLE column definition.
func (p *Parser) parseJsonTableColumn() (*nodes.JsonTableColumn, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	start := p.pos()

	// NESTED [PATH] path COLUMNS (column_list)
	if p.cur.Type == kwNESTED {
		p.advance()
		p.match(kwPATH) // optional PATH keyword
		if p.cur.Type != tokSCONST {
			return nil, &ParseError{Message: "expected path string in NESTED", Position: p.cur.Loc}
		}
		nestedPath := p.cur.Str
		p.advance()

		if p.cur.Type != kwCOLUMNS {
			return nil, &ParseError{Message: "expected COLUMNS after NESTED PATH", Position: p.cur.Loc}
		}
		p.advance()
		nestedCols, err := p.parseJsonTableColumns()
		if err != nil {
			return nil, err
		}
		return &nodes.JsonTableColumn{
			Loc:        nodes.Loc{Start: start, End: p.prev.End},
			Nested:     true,
			NestedPath: nestedPath,
			NestedCols: nestedCols,
		}, nil
	}

	// name FOR ORDINALITY | name type PATH path | name type EXISTS PATH path
	name, _, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	col := &nodes.JsonTableColumn{
		Loc:  nodes.Loc{Start: start},
		Name: name,
	}

	// FOR ORDINALITY
	if p.cur.Type == kwFOR {
		p.advance()
		p.match(kwORDINALITY)
		col.Ordinality = true
		col.Loc.End = p.prev.End
		return col, nil
	}

	// type
	typeName, err := p.parseDataType()
	if err != nil {
		return nil, err
	}
	if err := p.parseTypeCollate(typeName); err != nil {
		return nil, err
	}
	col.TypeName = typeName

	// EXISTS PATH
	if p.cur.Type == kwEXISTS_KW {
		p.advance()
		col.Exists = true
	}

	// PATH
	if p.cur.Type == kwPATH {
		p.advance()
		if p.cur.Type != tokSCONST {
			return nil, &ParseError{Message: "expected path string", Position: p.cur.Loc}
		}
		col.Path = p.cur.Str
		p.advance()
	}

	// [on_empty] [on_error]
	// {NULL | DEFAULT json_string | ERROR} ON {EMPTY | ERROR}
	for p.cur.Type == kwNULL || p.cur.Type == kwDEFAULT || p.cur.Type == kwERROR_KW {
		option := ""
		switch p.cur.Type {
		case kwNULL:
			option = "NULL"
			p.advance()
		case kwDEFAULT:
			p.advance()
			if p.cur.Type == tokSCONST {
				option = "DEFAULT " + p.cur.Str
				p.advance()
			}
		case kwERROR_KW:
			option = "ERROR"
			p.advance()
		}

		if p.cur.Type != kwON {
			break
		}
		p.advance() // consume ON

		if p.cur.Type == kwEMPTY {
			col.EmptyOption = option
			p.advance()
		} else if p.cur.Type == kwERROR_KW {
			col.ErrorOption = option
			p.advance()
		}
	}

	col.Loc.End = p.prev.End
	return col, nil
}

// parseOrderByList parses ORDER BY items.
func (p *Parser) parseOrderByList() ([]*nodes.OrderByItem, error) {
	var items []*nodes.OrderByItem

	for {
		start := p.pos()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}

		item := &nodes.OrderByItem{
			Loc:  nodes.Loc{Start: start},
			Expr: expr,
		}

		// Completion: after ORDER BY expression, offer ASC/DESC/LIMIT and comma.
		p.checkCursor()
		if p.collectMode() {
			p.addTokenCandidate(kwASC)
			p.addTokenCandidate(kwDESC)
			p.addTokenCandidate(kwLIMIT)
			p.addTokenCandidate(',')
			return nil, &ParseError{Message: "collecting"}
		}

		if _, ok := p.match(kwDESC); ok {
			item.Direction = nodes.OrderDirectionDesc
			item.Desc = true
		} else if _, ok := p.match(kwASC); ok {
			item.Direction = nodes.OrderDirectionAsc
		} else {
			item.Direction = nodes.OrderDirectionDefault
		}

		item.Loc.End = p.prev.End
		items = append(items, item)

		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	return items, nil
}

// parseLimitValue reads one LIMIT or OFFSET value. It is no expression: the
// grammar's limit_option is an identifier, a parameter marker or an integer
// literal, so `LIMIT 1 + 1`, `LIMIT (1)`, `LIMIT -1`, `LIMIT 1 OR 2`, `LIMIT 1 || 2`,
// `LIMIT @a`, `LIMIT 0x10` and `LIMIT 1.5` are all 1064. The identifier is a stored
// program's local variable: inside one it must be in reach (checkSPVarRef), and outside
// one it parses, the server refusing it only once the statement is read.
func (p *Parser) parseLimitValue() (nodes.ExprNode, error) {
	if p.cur.Type == tokICONST {
		// limit_option takes the integer tokens up to ULONGLONG_NUM. What is past 64
		// bits lexes as DECIMAL_NUM, which it does not take.
		return p.parsePrimaryExpr()
	}
	if p.isIdentToken() && !p.isVariableRef() {
		start := p.pos()
		name, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		if err := p.checkSPVarRef(name, start, false); err != nil {
			return nil, err
		}
		return &nodes.ColumnRef{Loc: nodes.Loc{Start: start, End: p.prev.End}, Column: name}, nil
	}
	if p.cur.Type == '?' {
		tok := p.advance()
		return &nodes.ParamMarkerExpr{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}}, nil
	}
	return nil, p.syntaxErrorAtCur()
}

// parseLimitClause parses LIMIT [offset,] count or LIMIT count OFFSET offset.
func (p *Parser) parseLimitClause() (*nodes.Limit, error) {
	start := p.pos()

	count, err := p.parseLimitValue()
	if err != nil {
		return nil, err
	}
	if count == nil {
		return nil, p.syntaxErrorAtCur()
	}

	limit := &nodes.Limit{
		Loc:   nodes.Loc{Start: start},
		Count: count,
	}

	// LIMIT offset, count
	if p.cur.Type == ',' {
		p.advance()
		count2, err := p.parseLimitValue()
		if err != nil {
			return nil, err
		}
		if count2 == nil {
			return nil, p.syntaxErrorAtCur()
		}
		// In MySQL, LIMIT offset, count — first is offset, second is count
		limit.Offset = limit.Count
		limit.Count = count2
	}

	// LIMIT count OFFSET offset
	if _, ok := p.match(kwOFFSET); ok {
		offset, err := p.parseLimitValue()
		if err != nil {
			return nil, err
		}
		if offset == nil {
			return nil, p.syntaxErrorAtCur()
		}
		limit.Offset = offset
		limit.OffsetKeyword = true
	}

	limit.Loc.End = p.prev.End
	return limit, nil
}

// parseLockingClauses reads locking_clause_list, one locking clause or more, into
// stmt: the first is ForUpdate and the rest MoreLocking. mysql:8.0.46 runs `SELECT
// 1 FOR UPDATE FOR UPDATE` and `... FOR UPDATE LOCK IN SHARE MODE`; a clause that
// names a table another clause locks is the action's 3569 at execution.
//
// Ref: locking_clause_list and locking_clause in MySQL 8.0 sql/sql_yacc.yy.
func (p *Parser) parseLockingClauses(stmt *nodes.SelectStmt) error {
	for {
		var fu *nodes.ForUpdate
		var err error
		switch {
		case p.cur.Type == kwFOR:
			fu, err = p.parseForUpdateClause()
		case p.cur.Type == kwLOCK && (stmt.ForUpdate == nil || p.peekNext().Type == kwIN):
			fu, err = p.parseLockInShareMode()
		default:
			return nil
		}
		if err != nil {
			return err
		}
		if stmt.ForUpdate == nil {
			stmt.ForUpdate = fu
		} else {
			stmt.MoreLocking = append(stmt.MoreLocking, fu)
		}
	}
}

// parseForUpdateClause parses FOR UPDATE / FOR SHARE.
func (p *Parser) parseForUpdateClause() (*nodes.ForUpdate, error) {
	start := p.pos()
	p.advance() // consume FOR

	// Completion: after FOR keyword, offer UPDATE and SHARE.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwUPDATE)
		p.addTokenCandidate(kwSHARE)
		return nil, &ParseError{Message: "collecting"}
	}

	fu := &nodes.ForUpdate{Loc: nodes.Loc{Start: start}}

	if _, ok := p.match(kwSHARE); ok {
		fu.Share = true
	} else if _, ok := p.match(kwUPDATE); ok {
		// FOR UPDATE (default)
	} else {
		return nil, &ParseError{
			Message:  "expected UPDATE or SHARE after FOR",
			Position: p.cur.Loc,
		}
	}

	// Completion: after FOR UPDATE/SHARE, offer OF, NOWAIT, SKIP.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwNOWAIT)
		p.addTokenCandidate(kwSKIP)
		return nil, &ParseError{Message: "collecting"}
	}

	// OF table_list
	if p.cur.Type == kwOF {
		p.advance()
		for {
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			fu.Tables = append(fu.Tables, ref)
			if p.cur.Type != ',' {
				break
			}
			p.advance()
		}
	}

	// NOWAIT / SKIP LOCKED. LOCKED is required: MySQL 8.0 (sql/sql_yacc.yy, locking_clause line 9958) spells SKIP LOCKED as
	// one alternative, so SKIP alone is a syntax error (container-verified).
	if _, ok := p.match(kwNOWAIT); ok {
		fu.NoWait = true
	} else if _, ok := p.match(kwSKIP); ok {
		if _, err := p.expect(kwLOCKED); err != nil {
			return nil, err
		}
		fu.SkipLocked = true
	}

	fu.Loc.End = p.prev.End
	return fu, nil
}

// parseLockInShareMode parses LOCK IN SHARE MODE (legacy syntax).
//
//	LOCK IN SHARE MODE
func (p *Parser) parseLockInShareMode() (*nodes.ForUpdate, error) {
	start := p.pos()
	p.advance() // consume LOCK

	if _, err := p.expect(kwIN); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwSHARE); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwMODE); err != nil {
		return nil, err
	}

	return &nodes.ForUpdate{
		Loc:             nodes.Loc{Start: start, End: p.prev.End},
		Share:           true,
		LockInShareMode: true,
	}, nil
}

// parseOutfileS3Options parses the trailing Aurora MySQL export options of
// INTO OUTFILE S3, in documented order:
//
//	[MANIFEST {ON | OFF}]
//	[OVERWRITE {ON | OFF}]
//	[ENCRYPTION {ON | OFF | SSE_S3 | SSE_KMS ['cmk_id']}]
func (p *Parser) parseOutfileS3Options(into *nodes.IntoClause) error {
	if p.cur.Type == kwMANIFEST {
		p.advance()
		v, err := p.parseOnOff()
		if err != nil {
			return err
		}
		into.Manifest = v
	}
	if p.cur.Type == kwOVERWRITE {
		p.advance()
		v, err := p.parseOnOff()
		if err != nil {
			return err
		}
		into.Overwrite = v
	}
	if p.cur.Type == kwENCRYPTION {
		p.advance()
		switch p.cur.Type {
		case kwON:
			into.Encryption = "ON"
			p.advance()
		case kwOFF:
			into.Encryption = "OFF"
			p.advance()
		case kwSSE_S3:
			into.Encryption = "SSE_S3"
			p.advance()
		case kwSSE_KMS:
			into.Encryption = "SSE_KMS"
			p.advance()
			if p.cur.Type == tokSCONST {
				into.EncryptionKey = p.cur.Str
				p.advance()
			}
		default:
			return p.syntaxErrorAtCur()
		}
	}
	return nil
}

// parseOnOff consumes ON or OFF and returns its canonical spelling.
func (p *Parser) parseOnOff() (string, error) {
	switch p.cur.Type {
	case kwON:
		p.advance()
		return "ON", nil
	case kwOFF:
		p.advance()
		return "OFF", nil
	default:
		return "", p.syntaxErrorAtCur()
	}
}

// parseIntoClause parses INTO OUTFILE / DUMPFILE / var_list.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/select.html
//
//	into_option: {
//	    INTO OUTFILE 'file_name'
//	        [CHARACTER SET charset_name]
//	        [{FIELDS | COLUMNS}
//	            [TERMINATED BY 'string']
//	            [[OPTIONALLY] ENCLOSED BY 'char']
//	            [ESCAPED BY 'char']
//	        ]
//	        [LINES
//	            [STARTING BY 'string']
//	            [TERMINATED BY 'string']
//	        ]
//	  | INTO DUMPFILE 'file_name'
//	  | INTO var_name [, var_name] ...
//	}
//
// Aurora MySQL extension — export straight to S3. Aurora registers as the
// MYSQL engine, so the extension is accepted unconditionally; stock MySQL 8.0
// rejects it with ER_PARSE_ERROR (1064). The Aurora-only options (FORMAT,
// HEADER, MANIFEST, OVERWRITE, ENCRYPTION) are accepted only after OUTFILE S3.
//
// Ref: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraMySQL.Integrating.SaveIntoS3.html
//
//	INTO OUTFILE S3 's3_uri'
//	    [CHARACTER SET charset_name]
//	    [FORMAT {CSV | TEXT} [HEADER]]
//	    [{FIELDS | COLUMNS} ...]
//	    [LINES ...]
//	    [MANIFEST {ON | OFF}]
//	    [OVERWRITE {ON | OFF}]
//	    [ENCRYPTION {ON | OFF | SSE_S3 | SSE_KMS ['cmk_id']}]
func (p *Parser) parseIntoClause() (*nodes.IntoClause, error) {
	start := p.pos()
	into := &nodes.IntoClause{Loc: nodes.Loc{Start: start}}

	switch p.cur.Type {
	case kwOUTFILE:
		p.advance()
		// Completion: INTO OUTFILE | → a file literal or the Aurora S3 form.
		p.checkCursor()
		if p.collectMode() {
			p.addTokenCandidate(kwS3)
			return nil, &ParseError{Message: "collecting"}
		}
		// Aurora MySQL: INTO OUTFILE S3 's3_uri'
		if p.cur.Type == kwS3 {
			p.advance()
			into.OutfileS3 = true
			if p.cur.Type != tokSCONST {
				return nil, p.syntaxErrorAtCur()
			}
		}
		// OUTFILE TEXT_STRING_filesystem: the name is no option, and mysql:8.0.46
		// answers 1064 for INTO OUTFILE with nothing after it.
		if p.cur.Type != tokSCONST {
			return nil, p.syntaxErrorAtCur()
		}
		into.Outfile = p.cur.Str
		p.advance()

		// [CHARACTER SET charset_name]: opt_load_data_charset's character_set
		// is CHAR_SYM SET_SYM or CHARSET (sql_yacc.yy:7595), and CHAR_SYM is
		// both CHAR and CHARACTER (lex.h).
		if p.cur.Type == kwCHARACTER || p.cur.Type == kwCHAR {
			p.advance()
			if _, err := p.expect(kwSET); err != nil {
				return nil, err
			}
			charset, _, csErr := p.parseIdent()
			if csErr != nil {
				return nil, csErr
			}
			into.Charset = charset
		} else if p.cur.Type == kwCHARSET {
			p.advance()
			charset, _, csErr := p.parseIdent()
			if csErr != nil {
				return nil, csErr
			}
			into.Charset = charset
		}

		// Aurora MySQL: [FORMAT {CSV | TEXT} [HEADER]]
		if into.OutfileS3 && p.cur.Type == kwFORMAT {
			p.advance()
			switch p.cur.Type {
			case kwCSV:
				into.Format = "CSV"
			case kwTEXT:
				into.Format = "TEXT"
			default:
				return nil, p.syntaxErrorAtCur()
			}
			p.advance()
			if p.cur.Type == kwHEADER {
				into.Header = true
				p.advance()
			}
		}

		// [{FIELDS | COLUMNS} ...]
		if p.cur.Type == kwFIELDS || p.cur.Type == kwCOLUMNS {
			p.advance()
			into.HasFieldsClause = true
			if err := p.parseOutfileFields(into); err != nil {
				return nil, err
			}
		}

		// [LINES ...]
		if p.cur.Type == kwLINES {
			p.advance()
			into.HasLinesClause = true
			if err := p.parseOutfileLines(into); err != nil {
				return nil, err
			}
		}

		// Aurora MySQL: [MANIFEST {ON | OFF}] [OVERWRITE {ON | OFF}]
		//               [ENCRYPTION {ON | OFF | SSE_S3 | SSE_KMS ['cmk_id']}]
		if into.OutfileS3 {
			if err := p.parseOutfileS3Options(into); err != nil {
				return nil, err
			}
		}

	case kwDUMPFILE:
		p.advance()
		if p.cur.Type == tokSCONST {
			into.Dumpfile = p.cur.Str
			p.advance()
		}
	default:
		// INTO var_name [, var_name ...]. Accepts @user_vars as well as bare
		// identifiers (stored-program local variables / parameters declared
		// via DECLARE, per MySQL's select_var alternative).
		for {
			if p.isVariableRef() {
				v, err := p.parseVariableRef()
				if err != nil {
					return nil, err
				}
				into.Vars = append(into.Vars, v)
			} else if p.cur.Type == tokIDENT || (p.cur.Type >= 700 && isLvalueKeyword(p.cur.Type)) {
				// Bare identifier: SELECT ... INTO local_var (stored program)
				nameStart := p.pos()
				name, _, err := p.parseLvalueIdent()
				if err != nil {
					return nil, err
				}
				if err := p.checkSPVarRef(name, nameStart, false); err != nil {
					return nil, err
				}
				into.Vars = append(into.Vars, &nodes.VariableRef{
					Loc:  nodes.Loc{Start: nameStart, End: p.prev.End},
					Name: name,
				})
			} else if p.cur.Type == tokSCONST {
				// select_var_ident is ident_or_text, so a string names a local
				// variable too: mysql:8.0.46 parses SELECT 1 INTO 's' and answers
				// 1327 for the variable afterwards.
				tok := p.advance()
				into.Vars = append(into.Vars, &nodes.VariableRef{
					Loc:  nodes.Loc{Start: tok.Loc, End: tok.End},
					Name: tok.Str,
				})
			} else {
				break
			}
			if p.cur.Type != ',' {
				break
			}
			p.advance()
			// A comma is followed by another select_var_ident: `SELECT a INTO @a,` is a 1064.
			if !p.isVariableRef() && p.cur.Type != tokIDENT && (p.cur.Type < 700 || !isLvalueKeyword(p.cur.Type)) {
				return nil, p.syntaxErrorAtCur()
			}
		}
		// select_var_list takes at least one, so `SELECT a INTO FROM t` is a 1064.
		if len(into.Vars) == 0 {
			return nil, p.syntaxErrorAtCur()
		}
	}

	into.Loc.End = p.prev.End
	return into, nil
}

// setOpPrecedence returns the precedence for a set operation.
// INTERSECT has higher precedence than UNION/EXCEPT in MySQL 8.0.31+.
func setOpPrecedence(tokType int) int {
	switch tokType {
	case kwINTERSECT:
		return 2
	case kwUNION, kwEXCEPT:
		return 1
	}
	return 0
}

// parseParenIdentList parses a parenthesized comma-separated list of identifiers.
func (p *Parser) parseParenIdentList() ([]string, error) {
	return p.parseParenIdentListWithCompletion("")
}

// parseParenIdentListWithCompletion is like parseParenIdentList but emits the
// given completion rule (e.g. "columnref") at each identifier position. Pass ""
// to disable completion candidate emission.
func (p *Parser) parseParenIdentListWithCompletion(completionRule string) ([]string, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	var names []string
	for {
		// Completion: at each identifier position (including empty parens).
		if completionRule != "" {
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate(completionRule)
				return nil, &ParseError{Message: "collecting"}
			}
		}

		name, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		names = append(names, name)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return names, nil
}

// tableExprLoc returns the location of a TableExpr.
func tableExprLoc(te nodes.TableExpr) nodes.Loc {
	switch t := te.(type) {
	case *nodes.TableRef:
		return t.Loc
	case *nodes.JoinClause:
		return t.Loc
	case *nodes.SubqueryExpr:
		return t.Loc
	case *nodes.JsonTableExpr:
		return t.Loc
	}
	return nodes.NoLoc()
}

// parseNamedWindowList parses WINDOW window_name AS (window_spec) [, ...].
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/window-functions-named-windows.html
//
//	window_clause:
//	    WINDOW window_name AS (window_spec) [, window_name AS (window_spec)] ...
func (p *Parser) parseNamedWindowList() ([]*nodes.WindowDef, error) {
	var defs []*nodes.WindowDef
	for {
		start := p.pos()
		name, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(kwAS); err != nil {
			return nil, err
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}

		wd := &nodes.WindowDef{Loc: nodes.Loc{Start: start}, Name: name}

		// Optional reference to existing window
		if p.isIdentToken() && p.cur.Type != kwPARTITION && p.cur.Type != kwORDER &&
			p.cur.Type != kwROWS && p.cur.Type != kwRANGE && p.cur.Type != kwGROUPS {
			var refErr error
			wd.RefName, _, refErr = p.parseIdent()
			if refErr != nil {
				return nil, refErr
			}
		}

		if p.cur.Type == kwPARTITION {
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return nil, err
			}
			exprs, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			wd.PartitionBy = exprs
		}

		if p.cur.Type == kwORDER {
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return nil, err
			}
			orderBy, err := p.parseOrderByList()
			if err != nil {
				return nil, err
			}
			wd.OrderBy = orderBy
		}

		if p.cur.Type == kwROWS || p.cur.Type == kwRANGE || p.cur.Type == kwGROUPS {
			frame, err := p.parseFrameClause()
			if err != nil {
				return nil, err
			}
			wd.Frame = frame
		}

		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		wd.Loc.End = p.prev.End
		defs = append(defs, wd)

		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}
	return defs, nil
}

// parseExplicitTable parses TABLE table_name, MySQL's explicit_table, into a
// TableStmt that holds only the table.
func (p *Parser) parseExplicitTable() (*nodes.TableStmt, error) {
	start := p.pos()
	p.advance() // consume TABLE

	ref, err := p.parseTableRef()
	if err != nil {
		return nil, err
	}
	return &nodes.TableStmt{
		Loc:   nodes.Loc{Start: start, End: p.prev.End},
		Table: ref,
	}, nil
}

// parseQueryPrimaryTail parses onto stmt the ORDER BY, LIMIT, locking clause
// and INTO that may follow a TABLE or VALUES query primary. The primary holds
// only its table or rows, so these clauses have one owner; a SELECT leaf
// parses the same tail inline (see parseSimpleSelect).
//
// MySQL's grammar (sql/sql_yacc.yy, 8.0.40) puts them on the query expression
// around the primary, not on the primary: explicit_table (line 10064) is
// TABLE table_ident and table_value_constructor (10057) is VALUES
// values_row_list, while query_expression (9914) holds opt_order_clause and
// opt_limit_clause, select_stmt (9839) the locking_clause_list, and
// select_stmt_with_into (9863) the into_clause. Had the source kept the
// clauses too, every walk would visit them twice, and a TABLE nested in the
// ORDER BY of another would double the walk at each level.
//
// A second ORDER BY or LIMIT is rejected here rather than left for the caller,
// which would read it as the trailing clause of an enclosing query expression
// and accept "TABLE t ORDER BY a ORDER BY b" (container-verified: both are
// syntax errors).
func (p *Parser) parseQueryPrimaryTail(stmt *nodes.SelectStmt) error {
	if p.cur.Type == kwORDER {
		p.advance()
		if _, err := p.expect(kwBY); err != nil {
			return err
		}
		list, err := p.parseOrderByList()
		if err != nil {
			return err
		}
		stmt.OrderBy = list
		if p.cur.Type == kwORDER {
			return &ParseError{Message: "duplicate ORDER BY clause", Position: p.cur.Loc}
		}
	}

	if _, ok := p.match(kwLIMIT); ok {
		l, err := p.parseLimitClause()
		if err != nil {
			return err
		}
		stmt.Limit = l
		if p.cur.Type == kwLIMIT {
			return &ParseError{Message: "duplicate LIMIT clause", Position: p.cur.Loc}
		}
	}

	// INTO may come before the locking clause or after it, the two positions
	// select_stmt_with_into gives a query expression that stands alone
	// (container-verified: "... INTO OUTFILE 'f' FOR UPDATE" and
	// "... FOR UPDATE INTO OUTFILE 'f'" are both accepted).
	if !p.noTrailingInto && p.cur.Type == kwINTO {
		p.advance()
		i, err := p.parseIntoClause()
		if err != nil {
			return err
		}
		stmt.Into = i
	}

	if err := p.parseLockingClauses(stmt); err != nil {
		return err
	}

	if !p.noTrailingInto && p.cur.Type == kwINTO && stmt.Into == nil {
		p.advance()
		i, err := p.parseIntoClause()
		if err != nil {
			return err
		}
		stmt.Into = i
	}
	return nil
}

// parseValuesConstructor parses VALUES ROW(...) [, ROW(...)] ..., MySQL's
// table_value_constructor, into a ValuesStmt that holds only the rows.
func (p *Parser) parseValuesConstructor() (*nodes.ValuesStmt, error) {
	start := p.pos()
	p.advance() // consume VALUES

	stmt := &nodes.ValuesStmt{
		Loc: nodes.Loc{Start: start},
	}

	// Parse ROW(...) list
	for {
		if _, err := p.expect(kwROW); err != nil {
			return nil, err
		}
		row, err := p.parseRowValue()
		if err != nil {
			return nil, err
		}
		stmt.Rows = append(stmt.Rows, row)

		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseSubqueryExpr parses a subquery expression: SELECT ... or a
// parenthesized query expression. The caller owns the surrounding subquery
// parentheses used by IN/EXISTS/scalar-subquery syntax.
//
// Redundant bare paren-wrapper layers are folded into the SubqueryExpr, whose
// rendering owns the single canonical pair. This matches the engine: MySQL
// 8.0.32 and 5.7.25 both store `((SELECT ...))` (any extra depth, in any
// expression position — select item, binary operand, IN, EXISTS, quantified
// comparison) as exactly `(select ...)` in SHOW CREATE VIEW bodies, so keeping
// the extra layers would phantom-diff the user form against the stored form.
// A wrapper holding outer clauses (WITH / ORDER BY / LIMIT / locking)
// keeps its parens — they scope those clauses. The engine does NOT keep that
// pair: it merges wrapper clauses into the leaf and drops the parens
// (`(((SELECT 1) LIMIT 1) = 1)` is stored as `((select 1 limit 1) = 1)`;
// `((SELECT 1 LIMIT 2) LIMIT 1)` even discards the inner LIMIT). Keeping the
// wrapper is still safe — readbacks never contain the wrapper form — but
// user-form SDL written with clause-bearing wrappers phantom-diffs against
// the stored form (a perpetual no-op view replace), the same residual class
// as the unexpanded row-compare and set-op ARM paren forms.
func (p *Parser) parseSubqueryExpr() (*nodes.SubqueryExpr, error) {
	// A partition's method takes no subquery: 1064 from the action.
	if p.partitionExpr == partitionExprMethod {
		return nil, p.syntaxErrorAtCur()
	}
	start := p.pos()
	sel, err := p.parseSelectStmt()
	if err != nil {
		return nil, err
	}
	for sel != nil && sel.ParenSource != nil && len(sel.CTEs) == 0 &&
		len(sel.OrderBy) == 0 && sel.Limit == nil && sel.ForUpdate == nil {
		sel = sel.ParenSource
	}
	return &nodes.SubqueryExpr{
		Loc:    nodes.Loc{Start: start, End: p.prev.End},
		Select: sel,
	}, nil
}

// parseIndexHints parses an optional list of index hints following a table reference.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/index-hints.html
//
//	index_hint_list:
//	    index_hint [index_hint] ...
//
//	index_hint:
//	    USE {INDEX|KEY}
//	      [FOR {JOIN|ORDER BY|GROUP BY}] ([index_list])
//	  | {IGNORE|FORCE} {INDEX|KEY}
//	      [FOR {JOIN|ORDER BY|GROUP BY}] (index_list)
//
//	index_list:
//	    index_name [, index_name] ...
func (p *Parser) parseIndexHints() ([]*nodes.IndexHint, error) {
	var hints []*nodes.IndexHint
	for p.cur.Type == kwUSE || p.cur.Type == kwFORCE || p.cur.Type == kwIGNORE {
		hint, err := p.parseIndexHint()
		if err != nil {
			return hints, err
		}
		hints = append(hints, hint)
	}
	return hints, nil
}

// parseIndexHint parses a single index hint.
//
//	index_hint:
//	    USE {INDEX|KEY}
//	      [FOR {JOIN|ORDER BY|GROUP BY}] ([index_list])
//	  | {IGNORE|FORCE} {INDEX|KEY}
//	      [FOR {JOIN|ORDER BY|GROUP BY}] (index_list)
func (p *Parser) parseIndexHint() (*nodes.IndexHint, error) {
	start := p.pos()
	hint := &nodes.IndexHint{
		Loc: nodes.Loc{Start: start},
	}

	// Parse hint type: USE | FORCE | IGNORE
	switch p.cur.Type {
	case kwUSE:
		hint.Type = nodes.HintUse
	case kwFORCE:
		hint.Type = nodes.HintForce
	case kwIGNORE:
		hint.Type = nodes.HintIgnore
	default:
		return nil, &ParseError{Message: "expected USE, FORCE, or IGNORE", Position: p.cur.Loc}
	}
	p.advance()

	// Parse INDEX | KEY
	if p.cur.Type != kwINDEX && p.cur.Type != kwKEY {
		return nil, &ParseError{Message: "expected INDEX or KEY", Position: p.cur.Loc}
	}
	p.advance()

	// Optional FOR {JOIN | ORDER BY | GROUP BY}
	hint.Scope = nodes.HintScopeAll
	if p.cur.Type == kwFOR {
		p.advance()
		switch p.cur.Type {
		case kwJOIN:
			hint.Scope = nodes.HintScopeJoin
			p.advance()
		case kwORDER:
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return nil, err
			}
			hint.Scope = nodes.HintScopeOrderBy
		case kwGROUP:
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return nil, err
			}
			hint.Scope = nodes.HintScopeGroupBy
		default:
			return nil, &ParseError{Message: "expected JOIN, ORDER BY, or GROUP BY", Position: p.cur.Loc}
		}
	}

	// Parse (index_list) — required parens, list may be empty for USE
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Completion: inside index hint parentheses, offer index_ref candidates.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("index_ref")
		return nil, &ParseError{Message: "collecting"}
	}

	// Only USE takes an empty list (opt_key_usage_list); FORCE and IGNORE take
	// key_usage_list, and an element is a name or PRIMARY: mysql:8.0.46 answers 1064
	// for FORCE KEY () and runs FORCE KEY (PRIMARY).
	//
	// Ref: index_hint_definition and key_usage_element in MySQL 8.0 sql/sql_yacc.yy.
	if p.cur.Type == ')' && hint.Type != nodes.HintUse {
		return nil, p.syntaxErrorAtCur()
	}
	if p.cur.Type != ')' {
		// Parse comma-separated index names
		for {
			if p.cur.Type == kwPRIMARY {
				hint.Indexes = append(hint.Indexes, "PRIMARY")
				p.advance()
			} else {
				name, _, err := p.parseIdent()
				if err != nil {
					return nil, err
				}
				hint.Indexes = append(hint.Indexes, name)
			}
			if p.cur.Type != ',' {
				break
			}
			p.advance()
		}
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	hint.Loc.End = p.prev.End
	return hint, nil
}

// parseODBCTableReference reads `{ OJ esc_table_reference }`, ODBC's outer join
// escape, which is the reference itself. It is a table_reference and no
// table_factor, so it does not stand where a factor must (the right of a
// NATURAL JOIN), and esc_table_reference holds no bare escape of its own.
//
// Ref: table_reference and esc_table_reference in MySQL 8.0 sql/sql_yacc.yy.
func (p *Parser) parseODBCTableReference() (nodes.TableExpr, error) {
	p.advance() // consume '{'
	if _, err := p.expect(kwOJ); err != nil {
		return nil, err
	}
	if p.cur.Type == '{' {
		return nil, p.syntaxErrorAtCur()
	}
	ref, err := p.parseTableReference()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect('}'); err != nil {
		return nil, err
	}
	return ref, nil
}
