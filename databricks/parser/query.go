package parser

import (
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// parseQuery parses:
//
//	query : ctes? queryTerm queryOrganization ;
func (p *Parser) parseQuery() (*ast.Query, error) {
	if p.inWindowFrameBound {
		return nil, p.errorf("subqueries are not allowed in window frame bounds")
	}
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	prevSeen := p.seen
	p.seen = seenCalls{}
	defer func() { p.seen = prevSeen }()

	p.queryDepth++
	defer func() { p.queryDepth-- }()
	prevCTEScopes := len(p.cteScopes)
	defer func() {
		if len(p.cteScopes) > prevCTEScopes {
			p.cteScopes = p.cteScopes[:prevCTEScopes]
		}
	}()

	q, start := &ast.Query{}, p.cur().Start
	var err error
	if p.cur().Kind == kwWITH {
		if q.CTEs, q.Recursive, err = p.parseCTEs(); err != nil {
			return nil, err
		}
	}
	if q.Body, err = p.parseQueryTerm(); err != nil {
		return nil, err
	}
	if q.Tail, err = p.parseQueryOrganization(false, p.queryDepth == 1); err != nil {
		return nil, err
	}
	if p.queryDepth == 1 && q.Tail != nil {
		// An outer queryOrganization clause (ORDER BY, SORT BY, WINDOW, etc.)
		// follows any pipe stages, so a trailing LIMIT must be a regular LIMIT
		// rather than a `|> LIMIT` pipe stage.
		p.hasPipe = false
	}
	q.Loc = p.from(start)
	return q, nil
}

func (p *Parser) looksLikeQueryStart() bool {
	return p.startsWithQueryKeywordAt(0, false)
}

// startsWithQueryKeywordAfterParens scans iteratively past any leading '('
// tokens and reports whether a query-introducing keyword follows. Scanning
// iteratively avoids exponential backtracking on deeply nested parenthesized
// expressions or parenthesized table relations.
func (p *Parser) startsWithQueryKeywordAfterParens() bool {
	return p.startsWithQueryKeywordAt(0, true)
}

// startsWithCompleteParenQuery reports whether the tokens starting at p.cur()
// (immediately after an opening '(') can form a complete parenthesized query
// up to its matching ')'. When p.cur() is itself '(', it checks that the
// token after the inner matching ')' is either ')' or a query continuation
// (set operator, pipe operator, or query organization clause), so expressions
// and row constructors like `((SELECT 1), 1)` or `((SELECT 1) + 1)` skip
// parseQuery() without reparsing the inner subquery.
func (p *Parser) startsWithCompleteParenQuery() bool {
	if !p.startsWithQueryKeywordAfterParens() {
		return false
	}
	if p.cur().Kind != tokLParen {
		return true
	}
	leadingParens := p.skipLParensOffset(0)
	checkClose := func(d int) bool {
		closeOff := p.matchingCloseOffset(d)
		if closeOff < 0 || p.peek(closeOff).Kind != tokRParen {
			return false
		}
		switch p.peek(closeOff + 1).Kind {
		case tokRParen, tokOperatorPipe,
			kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS,
			kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT, kwWINDOW, kwLIMIT, kwOFFSET:
			return true
		default:
			return false
		}
	}
	if !checkClose(0) {
		return false
	}
	for d := leadingParens - 1; d >= 1; d-- {
		if !checkClose(d) {
			return false
		}
	}
	return true
}

// isValuesQueryAt reports whether `VALUES` at offset i can introduce an
// inlineTable query (`VALUES expr, ... [tableAlias]`) rather than a column
// reference `values` or a `VALUES(...)` function call (with empty/star/quantified/
// named args, window/filter/within-group/nulls suffixes, or row-constructor comma
// after an alias). This avoids exponential reparsing on nested parenthesized
// `(VALUES(<expr>) OVER ())` calls.
func (p *Parser) isValuesQueryAt(i int, inParens bool) bool {
	next := p.peek(i + 1).Kind
	switch next {
	case tokEOF, tokSemicolon, tokRParen, tokRBracket, tokComma, tokOperatorPipe,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		tokArrow, tokFatArrow, kwAS:
		return false
	case kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN:
		if !inParens {
			return true
		}
		return false
	case tokLParen:
		inner := p.peek(i + 2).Kind
		if inner == tokRParen || inner == tokAsterisk {
			return false
		}
		if (inner == kwDISTINCT || inner == kwALL) && p.peek(i+3).Kind != tokRParen && p.peek(i+3).Kind != tokComma {
			return false
		}
		// Scan depth-1 tokens inside VALUES(...), checking for named arguments
		// (`k => v`), TABLE arguments (`TABLE ...`), and function-call suffixes
		// immediately after ')'.
		closeIdx := p.matchingCloseOffset(i + 1)
		if closeIdx < 0 {
			return false
		}
		for j := i + 2; j < closeIdx; j++ {
			k := p.peek(j).Kind
			if k == tokLParen || k == tokLBracket {
				c := p.matchingCloseOffset(j)
				if c < 0 {
					return false
				}
				j = c
				continue
			}
			if k == tokFatArrow || (k == kwTABLE && (j == i+2 || p.peek(j-1).Kind == tokComma)) {
				return false
			}
		}
		after := p.peek(closeIdx + 1).Kind
		switch after {
		case kwOVER:
			return false
		case kwFILTER:
			if p.peek(closeIdx+2).Kind == tokLParen {
				return false
			}
		case kwWITHIN:
			if p.peek(closeIdx+2).Kind == kwGROUP {
				return false
			}
		case kwIGNORE, kwRESPECT:
			if p.peek(closeIdx+2).Kind == kwNULLS {
				return false
			}
		}
	}
	if !inParens {
		return true
	}
	// In `(VALUES(...) AS a, 2)` or `(VALUES(...) a, 2)`, a depth-0 comma after
	// an alias indicates a row constructor rather than an inlineTable (whose
	// optional tableAlias only appears after all comma-separated expressions).
	for j := i + 1; ; j++ {
		k := p.peek(j).Kind
		switch k {
		case tokEOF, tokSemicolon, tokRParen, tokRBracket:
			return true
		case tokLParen, tokLBracket:
			c := p.matchingCloseOffset(j)
			if c < 0 {
				return true
			}
			j = c
			// `(...) alias ,` where alias is an identifier (not a query clause keyword)
			a := p.peek(j + 1).Kind
			if a == kwAS && p.peek(j+2).Kind.isIdentifier() && p.peek(j+3).Kind == tokComma {
				return false
			}
			if a.isIdentifier() && a != kwAS && a != kwUNION && a != kwINTERSECT && a != kwEXCEPT && a != kwMINUS &&
				a != kwORDER && a != kwCLUSTER && a != kwDISTRIBUTE && a != kwSORT && a != kwWINDOW && a != kwLIMIT && a != kwOFFSET &&
				p.peek(j+2).Kind == tokComma {
				return false
			}
		case kwAS:
			if p.peek(j+1).Kind.isIdentifier() && p.peek(j+2).Kind == tokComma {
				return false
			}
		}
	}
}

func (p *Parser) hasKeywordAtDepthZero(startOffset int, target TokenKind) bool {
	for i := startOffset; ; i++ {
		k := p.peek(i).Kind
		switch k {
		case tokEOF, tokSemicolon, tokRParen, tokRBracket:
			return false
		case tokLParen, tokLBracket:
			c := p.matchingCloseOffset(i)
			if c < 0 {
				return false
			}
			i = c
		default:
			if k == target {
				return true
			}
		}
	}
}

// parseCTEs parses a WITH clause and reports whether it is RECURSIVE.
func (p *Parser) parseCTEs() ([]*ast.CTE, bool, error) {
	if _, err := p.expect(kwWITH); err != nil {
		return nil, false, err
	}
	// RECURSIVE is non-reserved, so `WITH recursive AS (...)` and
	// `WITH recursive(x) AS (...)` name the CTE `recursive` rather than
	// using the RECURSIVE modifier.
	isRecursive := false
	if p.cur().Kind == kwRECURSIVE && p.peek(1).Kind != kwAS && p.peek(1).Kind != tokLParen {
		p.advance()
		isRecursive = true
	}
	scope := make(map[string]struct{})
	p.cteScopes = append(p.cteScopes, scope)
	seen := make(map[string]struct{})
	var ctes []*ast.CTE
	for {
		name, cte, err := p.parseNamedQuery(isRecursive, scope)
		if err != nil {
			return nil, false, err
		}
		key := normalizeIdentName(name)
		if _, dup := seen[key]; dup && name != dynamicIdentifier {
			return nil, false, p.errorf("duplicate CTE name %q in WITH clause", name)
		}
		seen[key] = struct{}{}
		ctes = append(ctes, cte)
		if !p.match(tokComma) {
			return ctes, isRecursive, nil
		}
	}
}

// parseNamedQuery parses one CTE and returns its name as written, too.
func (p *Parser) parseNamedQuery(isRecursive bool, scope map[string]struct{}) (string, *ast.CTE, error) {
	isClause := p.cur().Kind == kwIDENTIFIER && p.peek(1).Kind == tokLParen
	start, name := p.cur().Start, ""
	cteName, err := p.nameOf(func() (_ string, err error) {
		name, err = p.parseErrorCapturingIdentifier()
		return name, err
	})
	if err != nil {
		return "", nil, err
	}
	if isClause && name != dynamicIdentifier {
		return "", nil, p.errorf("IDENTIFIER needs a string here, got %q", p.peek(1).Text)
	}
	cte := &ast.CTE{Name: cteName}
	if p.cur().Kind == tokLParen {
		// Could be optional columnAliases=identifierList followed by AS? / MAX RECURSION LEVEL / (query), OR directly (query)!
		cp := p.save()
		columns, err := p.parseIdentifierList()
		if err == nil && (p.cur().Kind == kwAS || p.cur().Kind == tokLParen || p.isMaxRecursionLevelStart()) {
			cte.Columns = columns
		} else {
			p.restore(cp)
		}
	}
	// Databricks Runtime 17.0+ MAX RECURSION LEVEL <n> clause.
	if p.isMaxRecursionLevelStart() {
		if !isRecursive {
			return "", nil, p.errorf("MAX RECURSION LEVEL needs WITH RECURSIVE")
		}
		p.advance()
		p.advance()
		p.advance()
		p.advance()
	}
	p.match(kwAS)
	if _, err := p.expect(tokLParen); err != nil {
		return "", nil, err
	}
	normName := normalizeIdentName(name)
	if isRecursive {
		scope[normName] = struct{}{}
	}
	if cte.Query, err = p.parseQuery(); err != nil {
		return "", nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return "", nil, err
	}
	scope[normName] = struct{}{}
	cte.Loc = p.from(start)
	return name, cte, nil
}

func (p *Parser) isMaxRecursionLevelStart() bool {
	return isWord(p.cur(), "MAX") &&
		isWord(p.peek(1), "RECURSION") &&
		isWord(p.peek(2), "LEVEL") &&
		p.peek(3).Kind == tokInt
}

// parseQueryTerm parses queryPrimary, set operations (UNION/INTERSECT/EXCEPT/MINUS),
// and the Spark 4.0 / Databricks SQL pipe operator (|> / single-bar |).
// INTERSECT binds tighter than the others.
func (p *Parser) parseQueryTerm() (ast.Body, error) {
	start := p.cur().Start
	left, err := p.parseQueryPrimary()
	if err != nil {
		return nil, err
	}
	// loose is left while it is a UNION or EXCEPT, whose right side, from
	// rightStart on, an INTERSECT after it takes.
	var loose *ast.SetOperation
	var rightStart int
	for {
		switch p.cur().Kind {
		case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
			if p.queryDepth == 1 {
				p.hasPipe = false
			}
			set, setStart, err := p.parseSetOperation()
			if err != nil {
				return nil, err
			}
			if set.Op == "INTERSECT" && loose != nil {
				set.Loc, set.Left = p.from(rightStart), loose.Right
				loose.Loc, loose.Right = p.from(start), set
				continue
			}
			set.Loc, set.Left = p.from(start), left
			left, loose = set, nil
			if set.Op != "INTERSECT" {
				loose, rightStart = set, setStart
			}
		case tokOperatorPipe:
			p.advance()
			if p.queryDepth == 1 {
				p.hasPipe = true
			}
			beforePos := p.pos
			if left, err = p.parseOperatorPipeRightSide(start, left); err != nil {
				return nil, err
			}
			loose = nil
			if p.pos == beforePos {
				p.hasEmptyPipe = true
			}
		default:
			return left, nil
		}
	}
}

// parseSetOperation parses a set operator and the query after it, and returns
// where that query starts. The caller fills in the rest.
func (p *Parser) parseSetOperation() (*ast.SetOperation, int, error) {
	p.hasConditions = p.hasConditions || p.cur().Kind != kwUNION
	set := &ast.SetOperation{Op: strings.ToUpper(p.advance().Text)}
	if set.Op == "MINUS" {
		set.Op = "EXCEPT"
	}
	set.All = p.cur().Kind == kwALL
	p.match(kwDISTINCT, kwALL)
	start := p.cur().Start
	var err error
	set.Right, err = p.parseQueryPrimary()
	return set, start, err
}

// parseOperatorPipeRightSide parses what follows |> after input, which starts
// at start, and returns the two as one.
func (p *Parser) parseOperatorPipeRightSide(start int, input ast.Body) (ast.Body, error) {
	switch p.cur().Kind {
	case kwUNION, kwEXCEPT, kwMINUS, kwINTERSECT:
		set, _, err := p.parseSetOperation()
		if err != nil {
			return nil, err
		}
		set.Loc, set.Left = p.from(start), input
		return set, nil
	case kwTABLESAMPLE:
		return input, p.parseSample()
	}
	stage, err := p.parsePipeStage()
	if err != nil {
		return nil, err
	}
	if stage == nil {
		return input, nil
	}
	return &ast.Pipe{Loc: p.from(start), Input: input, Stage: stage}, nil
}

// parsePipeStage parses a stage of a pipe that the tree has a node for. The
// stage is nil where the pipe has nothing after it.
func (p *Parser) parsePipeStage() (ast.Stage, error) {
	start := p.cur().Start
	switch p.cur().Kind {
	case kwSELECT:
		prevSeen := p.seen
		p.seen = seenCalls{}
		defer func() { p.seen = prevSeen }()
		sel, err := p.parseSelectClause()
		if err != nil {
			return nil, err
		}
		// sql-ref-syntax-qry-select-pipeop: the one stage beside AGGREGATE
		// that groups.
		if p.cur().Kind == kwGROUP && p.peek(1).Kind == kwBY {
			if sel.GroupBy, err = p.parseAggregationClause(false); err != nil {
				return nil, err
			}
		}
		if p.cur().Kind == kwWINDOW {
			used := p.seen.windows
			if sel.Windows, err = p.parseWindowClause(); err != nil {
				return nil, err
			}
			for _, name := range used {
				if !slices.ContainsFunc(sel.Windows, func(w *ast.NamedWindow) bool { return w.Name == name }) {
					return nil, p.errorf("window %q is not in the WINDOW clause", name)
				}
			}
		}
		sel.Loc = p.from(start)
		return sel, nil
	case kwEXTEND:
		p.advance()
		items, err := p.parseNamedExpressionSeq()
		if err != nil {
			return nil, err
		}
		return &ast.Extend{Loc: p.from(start), Items: items}, nil
	case kwSET:
		p.advance()
		items, err := parseSeq(p, p.parsePipeAssignment)
		if err != nil {
			return nil, err
		}
		return &ast.Set{Loc: p.from(start), Items: items}, nil
	case kwDROP:
		p.advance()
		columns, err := parseSeq(p, func() (*ast.ColumnRef, error) { return p.columnOf(p.parseMultipartIdentifier) })
		if err != nil {
			return nil, err
		}
		return &ast.Drop{Loc: p.from(start), Columns: columns}, nil
	case kwAS:
		p.advance()
		alias, err := p.nameOf(p.parseErrorCapturingIdentifier)
		if err != nil {
			return nil, err
		}
		return &ast.As{Loc: p.from(start), Alias: alias}, nil
	case kwWHERE:
		// SqlBaseParser.g4:1561 notes WINDOW is not allowed in `|> WHERE`
		// (only captured in the grammar for diagnostics); strict Parse rejects it.
		cond, err := p.parseWhereClause()
		if err != nil {
			return nil, err
		}
		if p.cur().Kind == kwWINDOW {
			return nil, p.errorf("WINDOW clause is not allowed in WHERE pipe operator")
		}
		return &ast.Where{Loc: p.from(start), Cond: cond}, nil
	case kwPIVOT:
		// SqlBaseParser.g4:1565 notes combining PIVOT and UNPIVOT in one pipe operator
		// is invalid syntax captured only for diagnostics; strict Parse rejects it.
		pivot, err := p.parsePivotClause(start, nil)
		if err != nil {
			return nil, err
		}
		if p.cur().Kind == kwUNPIVOT {
			return nil, p.errorf("UNPIVOT cannot follow PIVOT in the same pipe operator")
		}
		return pivot, nil
	case kwUNPIVOT:
		unpivot, err := p.parseUnpivotClause(start, nil)
		if err != nil {
			return nil, err
		}
		if p.cur().Kind == kwPIVOT {
			return nil, p.errorf("PIVOT cannot follow UNPIVOT in the same pipe operator")
		}
		return unpivot, nil
	case kwAGGREGATE:
		return p.parsePipeAggregate()
	case kwJOIN, kwINNER, kwCROSS, kwLEFT, kwRIGHT, kwFULL, kwSEMI, kwANTI, kwNATURAL:
		join, err := p.parseJoinRelation(start, nil)
		if err != nil {
			return nil, err
		}
		return join, nil
	}
	// sql-ref-syntax-qry-pipeline: the stages whose words have no token.
	if p.atWords("GAP", "FILL") {
		gap, err := p.parseGapFill(start, nil)
		if err != nil {
			return nil, err
		}
		return gap, nil
	}
	if p.atWords("BIN", "BY") {
		bin, err := p.parseBinBy(start, nil)
		if err != nil {
			return nil, err
		}
		return bin, nil
	}
	// queryOrganization in a pipe operator forbids WINDOW and combining
	// ORDER/CLUSTER/DISTRIBUTE/SORT BY with LIMIT/OFFSET in one pipe stage.
	tail, err := p.parseQueryOrganization(true, false)
	if err != nil || tail == nil {
		return nil, err
	}
	return tail, nil
}

// parsePipeAssignment parses column = expression.
func (p *Parser) parsePipeAssignment() (*ast.NamedExpr, error) {
	// SqlBaseParser.g4:1579 notes dotted names in `|> SET` are invalid syntax
	// captured only for diagnostics; strict Parse accepts simple identifiers only.
	start := p.cur().Start
	name, err := p.nameOf(p.parseErrorCapturingIdentifier)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokEq); err != nil {
		return nil, err
	}
	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	return &ast.NamedExpr{Loc: p.from(start), Expr: value, Alias: name}, nil
}

func (p *Parser) parsePipeAggregate() (ast.Stage, error) {
	agg := &ast.Aggregate{}
	start := p.advance().Start
	prevSeen := p.seen
	defer func() { p.seen = prevSeen }()
	var err error
	// Spark v4.0.5 requires at least one aggregate expression or a GROUP BY
	// clause after |> AGGREGATE, and rejects window expressions in both the
	// aggregate and grouping lists whenever GROUP BY is present.
	if p.cur().Kind == kwGROUP && p.peek(1).Kind == kwBY {
		cpAgg := p.save()
		p.seen = seenCalls{}
		agg.GroupBy, err = p.parseAggregationClause(true)
		if err == nil && (p.isStatementEnd() || p.cur().Kind == tokRParen || p.cur().Kind == tokOperatorPipe || p.isQueryOrgStart()) {
			if err := p.checkPipeGrouping(agg); err != nil {
				return nil, err
			}
			agg.Loc = p.from(start)
			return agg, nil
		}
		p.restore(cpAgg)
		agg.GroupBy = nil
	}
	p.seen = seenCalls{}
	if p.cur().Kind != tokEOF && p.cur().Kind != tokSemicolon &&
		p.cur().Kind != tokRParen && p.cur().Kind != tokOperatorPipe && !p.isQueryOrgStart() {
		if agg.Items, err = p.parseNamedExpressionSeq(); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwGROUP {
		if agg.GroupBy, err = p.parseAggregationClause(true); err != nil {
			return nil, err
		}
		if err := p.checkPipeGrouping(agg); err != nil {
			return nil, err
		}
	} else if agg.Items == nil {
		return nil, p.errorf("AGGREGATE pipe operator requires aggregate expressions or a GROUP BY clause")
	}
	agg.Loc = p.from(start)
	return agg, nil
}

// checkPipeGrouping refuses what AGGREGATE of a pipeline does not take with GROUP
// BY: a window, grouping(x), and an alias of a key that is the number of a column.
func (p *Parser) checkPipeGrouping(agg *ast.Aggregate) error {
	if p.seen.window || p.seen.grouping {
		return p.errorf("window expressions and grouping functions are not allowed in pipe AGGREGATE with GROUP BY")
	}
	for _, key := range agg.GroupBy {
		if named, ok := key.(*ast.NamedExpr); ok && named.Alias != "" {
			loc := named.Expr.GetLoc()
			if number := strings.Trim(p.src[loc.Start:loc.End], "()- \t\n"); number != "" && strings.Trim(number, "0123456789") == "" {
				return p.errorf("the number of a column in GROUP BY cannot have an alias in pipe AGGREGATE")
			}
		}
	}
	return nil
}

func (p *Parser) isQueryOrgStart() bool {
	switch p.cur().Kind {
	case kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return p.peek(1).Kind == kwBY
	case kwWINDOW:
		return p.peek(1).Kind.isIdentifier() && p.peek(2).Kind == kwAS
	case kwLIMIT, kwOFFSET:
		switch p.peek(1).Kind {
		case tokEOF, tokSemicolon, tokRParen, tokRBracket, tokComma, tokOperatorPipe,
			tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
			tokAsterisk, tokSlash, tokPercent, kwDIV,
			tokConcatPipe, tokPipe, tokAmpersand, tokHat,
			tokShiftLeft, tokShiftRight, tokShiftRightU,
			tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
			kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
			kwAS, kwGROUP, tokArrow, tokFatArrow:
			return false
		case tokPlus, tokMinus:
			return !p.hasKeywordAtDepthZero(2, kwGROUP)
		}
		return true
	}
	return false
}

func (p *Parser) parseQueryPrimary() (ast.Body, error) {
	switch p.cur().Kind {
	case kwSELECT, kwMAP, kwREDUCE:
		sel, err := p.parseQuerySpecification()
		if err != nil {
			return nil, err
		}
		return sel, nil
	case kwFROM:
		from, err := p.parseFromStatement()
		if err != nil {
			return nil, err
		}
		return from, nil
	case kwTABLE:
		start := p.advance().Start
		table, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		table.Loc = p.from(start)
		return table, nil
	case kwVALUES:
		values, err := p.parseInlineTable()
		if err != nil {
			return nil, err
		}
		return values, nil
	case tokLParen:
		p.advance()
		q, err := p.parseQuery()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
		return q, nil
	default:
		return nil, p.errorf("expected query, got %q", p.cur().Text)
	}
}

func (p *Parser) parseFromStatement() (*ast.FromQuery, error) {
	start := p.cur().Start
	prev := p.inFromStatement
	p.inFromStatement = true
	from, err := p.parseFromClause()
	p.inFromStatement = prev
	if err != nil {
		return nil, err
	}
	q := &ast.FromQuery{From: from}
	for p.cur().Kind == kwSELECT || p.cur().Kind == kwMAP || p.cur().Kind == kwREDUCE {
		sel, err := p.parseFromStatementBody()
		if err != nil {
			return nil, err
		}
		q.Selects = append(q.Selects, sel)
	}
	q.Loc = p.from(start)
	return q, nil
}

func (p *Parser) parseFromStatementBody() (*ast.Select, error) {
	start := p.cur().Start
	sel, err := p.parseSelectList()
	if err != nil {
		return nil, err
	}
	if sel.Script == nil {
		if sel.From, err = p.parseLateralViews(p.cur().Start, nil); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwWHERE {
		if sel.Where, err = p.parseWhereClause(); err != nil {
			return nil, err
		}
	}
	if sel.Script == nil {
		if err := p.parseGrouping(sel); err != nil {
			return nil, err
		}
		if err := p.parseQualifyAndWindow(sel); err != nil {
			return nil, err
		}
	}
	if sel.Tail, err = p.parseQueryOrganization(false, false); err != nil {
		return nil, err
	}
	sel.Loc = p.from(start)
	return sel, nil
}

func (p *Parser) parseQuerySpecification() (*ast.Select, error) {
	start := p.cur().Start
	sel, err := p.parseSelectList()
	if err != nil {
		return nil, err
	}
	fromStart := p.peek(1).Start
	if p.cur().Kind == kwFROM {
		if sel.From, err = p.parseFromClause(); err != nil {
			return nil, err
		}
	} else {
		fromStart = p.cur().Start
	}
	if sel.From, err = p.parseLateralViews(fromStart, sel.From); err != nil {
		return nil, err
	}
	if p.cur().Kind == kwWHERE {
		if sel.Where, err = p.parseWhereClause(); err != nil {
			return nil, err
		}
	}
	if err := p.parseGrouping(sel); err != nil {
		return nil, err
	}
	if err := p.parseQualifyAndWindow(sel); err != nil {
		return nil, err
	}
	sel.Loc = p.from(start)
	return sel, nil
}

// parseQualifyAndWindow parses the QUALIFY and WINDOW clauses of sel, which come
// in either order.
func (p *Parser) parseQualifyAndWindow(sel *ast.Select) error {
	qualify := func() (err error) {
		if sel.Qualify == nil && p.atQualifyClause(0) {
			p.advance()
			sel.Qualify, err = p.parseCondition()
		}
		return err
	}
	if err := qualify(); err != nil {
		return err
	}
	if p.cur().Kind == kwWINDOW {
		var err error
		if sel.Windows, err = p.parseWindowClause(); err != nil {
			return err
		}
	}
	return qualify()
}

// parseSelectList parses SELECT and its items, or a script that transforms the
// rows. The caller parses the clauses after them.
func (p *Parser) parseSelectList() (*ast.Select, error) {
	if !p.isTransformStart() {
		return p.parseSelectClause()
	}
	script, err := p.parseTransformClause()
	if err != nil {
		return nil, err
	}
	return &ast.Select{Script: script}, nil
}

// parseGrouping parses the GROUP BY and HAVING clauses of sel.
func (p *Parser) parseGrouping(sel *ast.Select) error {
	var err error
	if p.cur().Kind == kwGROUP {
		if sel.GroupBy, err = p.parseAggregationClause(false); err != nil {
			return err
		}
	}
	if p.cur().Kind == kwHAVING {
		if sel.Having, err = p.parseHavingClause(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) isTransformStart() bool {
	if p.cur().Kind == kwMAP || p.cur().Kind == kwREDUCE {
		return true
	}
	if p.cur().Kind != kwSELECT || p.peek(1).Kind != kwTRANSFORM || p.peek(2).Kind != tokLParen {
		return false
	}
	return p.hasTransformClauseAfterParens(2)
}

// hasTransformClauseAfterParens scans from the '(' at lparenOffset to its
// matching ')' and reports whether the following tokens start a Hive
// transformClause (`ROW FORMAT`, `RECORDWRITER`, or `USING`), distinguishing
// script transformations from higher-order `SELECT TRANSFORM(arr, x -> x)`
// function calls without reparsing the arguments.
func (p *Parser) hasTransformClauseAfterParens(lparenOffset int) bool {
	closeOff := p.matchingCloseOffset(lparenOffset)
	if closeOff < 0 || p.peek(closeOff).Kind != tokRParen {
		return false
	}
	after := p.peek(closeOff + 1).Kind
	return after == kwUSING ||
		(after == kwROW && p.peek(closeOff+2).Kind == kwFORMAT) ||
		after == kwRECORDWRITER
}

func (p *Parser) parseTransformClause() (*ast.Script, error) {
	p.hasTransform = true
	script, start := &ast.Script{}, p.cur().Start
	var err error
	if p.match(kwSELECT) {
		if _, err := p.expect(kwTRANSFORM); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokLParen); err != nil {
			return nil, err
		}
		if p.matchSetQuantifierIfFollowedByExpr() {
			return nil, p.errorf("TRANSFORM with DISTINCT/ALL is not supported")
		}
		if script.Args, err = p.parseExpressionSeq(); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	} else if p.match(kwMAP, kwREDUCE) {
		if p.matchSetQuantifierIfFollowedByExpr() {
			return nil, p.errorf("TRANSFORM with DISTINCT/ALL is not supported")
		}
		if script.Args, err = p.parseExpressionSeq(); err != nil {
			return nil, err
		}
	} else {
		return nil, p.errorf("expected TRANSFORM, MAP, or REDUCE")
	}

	if p.cur().Kind == kwROW && p.peek(1).Kind == kwFORMAT {
		if _, err := p.parseRowFormatKind(); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwRECORDWRITER {
		return nil, p.errorf("custom RECORDWRITER is not supported in TRANSFORM")
	}
	if _, err := p.expect(kwUSING); err != nil {
		return nil, err
	}
	if err := p.parseStringLit(); err != nil {
		return nil, err
	}
	if p.match(kwAS) {
		inParens := p.match(tokLParen)
		cp := p.save()
		script.Columns, err = p.parseColTypeList()
		if err != nil || inParens && p.cur().Kind != tokRParen {
			p.restore(cp)
			if script.Columns, err = p.parseIdentifierSeq(); err != nil {
				return nil, err
			}
		}
		if inParens {
			if _, err := p.expect(tokRParen); err != nil {
				return nil, err
			}
		}
	}
	if p.cur().Kind == kwROW && p.peek(1).Kind == kwFORMAT {
		if _, err := p.parseRowFormatKind(); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwRECORDREADER {
		return nil, p.errorf("custom RECORDREADER is not supported in TRANSFORM")
	}
	script.Loc = p.from(start)
	return script, nil
}

func (p *Parser) matchSetQuantifierIfFollowedByExpr() bool {
	if p.cur().Kind != kwDISTINCT && p.cur().Kind != kwALL {
		return false
	}
	next := p.peek(1).Kind
	switch next {
	case tokAsterisk:
		// Distinguish a standalone star (`SELECT ALL * FROM t`,
		// `SELECT DISTINCT *, a FROM t`, `SELECT ALL * EXCEPT (a) FROM t`)
		// from multiplication on a column named `all` or `distinct`
		// (`SELECT all * 2 FROM t`, `SELECT distinct * 2 FROM t`).
		afterStar := p.peek(2).Kind
		switch afterStar {
		case tokEOF, tokSemicolon, tokComma, tokRParen, tokOperatorPipe,
			kwFROM, kwWHERE, kwUSING, kwROW, kwRECORDWRITER,
			kwGROUP, kwHAVING, kwWINDOW, kwORDER, kwCLUSTER, kwDISTRIBUTE,
			kwSORT, kwLIMIT, kwOFFSET, kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
			p.advance()
			return true
		case tokIdent:
			if p.atQualifyClause(2) {
				p.advance()
				return true
			}
		}
		return false
	case tokLParen:
		if p.peek(2).Kind == tokRParen {
			return false
		}
	case kwLATERAL:
		if p.peek(2).Kind == kwVIEW {
			return false
		}
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokOperatorPipe,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
		tokArrow, tokFatArrow, kwAS,
		kwFROM, kwWHERE, kwUSING, kwROW, kwRECORDWRITER,
		kwGROUP, kwHAVING, kwWINDOW, kwORDER, kwCLUSTER, kwDISTRIBUTE,
		kwSORT, kwLIMIT, kwOFFSET, kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		return false
	}
	p.advance()
	return true
}

func (p *Parser) parseSelectClause() (*ast.Select, error) {
	sel := &ast.Select{}
	start, err := p.expect(kwSELECT)
	if err != nil {
		return nil, err
	}
	for p.cur().Kind == tokHintStart {
		if err := p.parseHint(); err != nil {
			return nil, err
		}
	}
	isDistinct := p.cur().Kind == kwDISTINCT
	sel.Distinct = p.matchSetQuantifierIfFollowedByExpr() && isDistinct
	if sel.Items, err = p.parseNamedExpressionSeq(); err != nil {
		return nil, err
	}
	sel.Loc = p.from(start.Start)
	return sel, nil
}

func (p *Parser) parseHint() error {
	if _, err := p.expect(tokHintStart); err != nil {
		return err
	}
	if err := p.parseHintStatement(); err != nil {
		return err
	}
	for p.cur().Kind != tokHintEnd && p.cur().Kind != tokEOF {
		p.match(tokComma)
		if p.cur().Kind == tokHintEnd {
			return p.errorf("unexpected trailing comma in hint")
		}
		if err := p.parseHintStatement(); err != nil {
			return err
		}
	}
	_, err := p.expect(tokHintEnd)
	return err
}

func (p *Parser) parseHintStatement() error {
	if !p.cur().Kind.isIdentifier() {
		return p.errorf("expected the name of a hint, got %q", p.cur().Text)
	}
	p.advanceName() // IDENTIFIER, too, which computes no name here
	if p.match(tokLParen) {
		if _, err := parseSeq(p, p.parsePrimaryExpression); err != nil {
			return err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parseFromClause() (ast.Relation, error) {
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	start := p.cur().Start
	rel, err := p.parseRelation(start, nil, false)
	if err != nil {
		return nil, err
	}
	for p.match(tokComma) {
		if rel, err = p.parseRelation(start, rel, true); err != nil {
			return nil, err
		}
	}
	beforeViews := p.pos
	if rel, err = p.parseLateralViews(start, rel); err != nil {
		return nil, err
	}
	hasLateralView := p.pos != beforeViews
	if p.cur().Kind == kwPIVOT {
		if hasLateralView {
			return nil, p.errorf("LATERAL VIEW together with PIVOT is not allowed in FROM clause")
		}
		if rel, err = p.parsePivotClause(start, rel); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwUNPIVOT {
		if hasLateralView {
			return nil, p.errorf("LATERAL VIEW together with UNPIVOT is not allowed in FROM clause")
		}
		if rel, err = p.parseUnpivotClause(start, rel); err != nil {
			return nil, err
		}
	}
	return rel, nil
}

// parseRelation parses LATERAL? relationPrimary relationExtension*. After a
// comma, left is what comes before it, from start on: the relation is joined to
// it before its extensions apply, as Spark's AstBuilder.visitFromClause does.
func (p *Parser) parseRelation(start int, left ast.Relation, isJoinedOrComma bool) (ast.Relation, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()

	isLateral := false
	if p.isLateralRelationModifier() {
		isLateral = true
		p.advance()
	}
	rel, isSubqueryOrTVF, err := p.parseRelationPrimary()
	if err != nil {
		return nil, err
	}
	// Spark v4.0.5 AstBuilder only enforces LATERAL_WITHOUT_SUBQUERY_OR_TABLE_VALUED_FUNC
	// when LATERAL joins onto a preceding relation (via `, LATERAL ...` or `JOIN LATERAL ...`).
	if isJoinedOrComma && isLateral && !isSubqueryOrTVF {
		return nil, p.errorf("LATERAL can only be used with subqueries and table-valued functions")
	}
	if left != nil {
		rel = &ast.Join{Loc: p.from(start), Kind: ast.JoinCross, Lateral: isLateral, Left: left, Right: rel}
	}
	for {
		switch {
		case p.isJoinStart():
			rel, err = p.parseJoinRelation(start, rel)
		case p.cur().Kind == kwPIVOT:
			rel, err = p.parsePivotClause(start, rel)
		case p.cur().Kind == kwUNPIVOT:
			rel, err = p.parseUnpivotClause(start, rel)
		case p.atMatchRecognize():
			rel, err = p.parseMatchRecognize(start, rel)
		case p.atWords("BIN", "BY"):
			rel, err = p.parseBinBy(start, rel)
		case p.atWords("GAP", "FILL"):
			rel, err = p.parseGapFill(start, rel)
		default:
			return rel, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// isLateralRelationModifier reports whether a leading LATERAL keyword before a
// relationPrimary acts as the LATERAL modifier (e.g. `FROM t, LATERAL (SELECT ...)`,
// `JOIN LATERAL explode(arr)`, `JOIN LATERAL x`) rather than a table or schema
// named `lateral` (e.g. `JOIN lateral ON ...`, `JOIN lateral.t ON ...`).
func (p *Parser) isLateralRelationModifier() bool {
	if p.cur().Kind != kwLATERAL {
		return false
	}
	next := p.peek(1).Kind
	switch next {
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokOperatorPipe,
		tokDot, kwVIEW,
		kwON, kwUSING,
		kwPIVOT, kwUNPIVOT,
		kwJOIN, kwINNER, kwCROSS, kwLEFT, kwRIGHT, kwFULL, kwSEMI, kwANTI, kwNATURAL,
		kwWHERE, kwGROUP, kwHAVING, kwWINDOW, kwORDER, kwCLUSTER, kwDISTRIBUTE,
		kwSORT, kwLIMIT, kwOFFSET, kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS,
		kwSELECT, kwINSERT, kwMAP, kwREDUCE, kwSET, kwINTO:
		return false
	case kwTABLESAMPLE:
		// `FROM LATERAL TABLESAMPLE(10 PERCENT)` parses LATERAL as table + TABLESAMPLE clause,
		// whereas `FROM LATERAL TABLESAMPLE(expr)` (non-sample args) parses LATERAL + TVF `tablesample(expr)`.
		if p.peek(2).Kind != tokLParen {
			return false
		}
		cpSample := p.save()
		p.advance() // LATERAL
		err := p.parseSample()
		p.restore(cpSample)
		return err != nil
	case kwAS:
		// `lateral AS l` is LATERAL + table `AS` + alias `l`, which a join then
		// refuses as LATERAL_WITHOUT_SUBQUERY_OR_TABLE_VALUED_FUNC.
		return p.peek(2).Kind.isStrictIdentifier()
	case kwFOR:
		return p.peek(2).Kind != kwSYSTEM_TIME && p.peek(2).Kind != kwSYSTEM_VERSION && p.peek(2).Kind != kwVERSION
	case kwTIMESTAMP, kwVERSION, kwSYSTEM_TIME, kwSYSTEM_VERSION:
		return !(p.peek(2).Kind == kwAS && p.peek(3).Kind == kwOF)
	case kwWITH:
		return p.peek(2).Kind != tokLParen
	case kwLATERAL:
		return p.peek(2).Kind != kwVIEW
	case tokLParen:
		return p.isLateralParenRelation()
	case tokIdent:
		if p.atQualifyClause(1) {
			return false
		}
	}
	return true
}

// isLateralParenRelation reports whether `LATERAL (...)` (with p.cur() at
// kwLATERAL and p.peek(1) at tokLParen) is the LATERAL modifier before a
// parenthesized query or relation rather than a table-valued function call
// named `lateral(...)`.
func (p *Parser) isLateralParenRelation() bool {
	if p.peek(2).Kind == tokRParen {
		return false
	}
	if p.peek(2).Kind == kwLATERAL {
		return true
	}
	cp := p.save()
	p.advance() // LATERAL
	p.advance() // '('
	isQuery := p.startsWithCompleteParenQuery()
	p.restore(cp)
	if isQuery {
		return true
	}

	// Find the matching ')' for the opening '(' at offset 1 and determine how
	// many outermost paren pairs wrap the entire content.
	closeIdx := p.matchingCloseOffset(1)
	if closeIdx < 0 || p.peek(closeIdx).Kind != tokRParen {
		return false
	}
	if p.peek(closeIdx+1).Kind == kwTABLESAMPLE {
		return true
	}
	leadingParens := p.skipLParensOffset(1) - 1
	minDepth := 1
	for minDepth < leadingParens &&
		p.matchingCloseOffset(1+minDepth) == closeIdx-minDepth &&
		p.peek(closeIdx-minDepth).Kind == tokRParen {
		minDepth++
	}

	lo := 1 + minDepth
	hi := closeIdx - (minDepth - 1)
	if lo >= hi {
		return false
	}
	if p.peek(lo).Kind == kwLATERAL {
		return true
	}

	// Scan top-level tokens inside [lo, hi) for relation-only or function-arg-only markers.
	hasRelationMarker := false
	for j := lo; j < hi; j++ {
		k := p.peek(j).Kind
		if k == tokLParen || k == tokLBracket {
			c := p.matchingCloseOffset(j)
			if c < 0 || c >= hi {
				break
			}
			j = c
			continue
		}
		switch k {
		case tokComma, tokFatArrow:
			return false
		case kwTABLE:
			if j == lo && lo+1 < hi {
				return false
			}
		case kwJOIN, kwINNER, kwCROSS, kwLEFT, kwRIGHT, kwFULL, kwSEMI, kwANTI, kwNATURAL,
			kwPIVOT, kwUNPIVOT, kwTABLESAMPLE, kwAS:
			hasRelationMarker = true
		case kwFOR:
			n := p.peek(j + 1).Kind
			if n == kwSYSTEM_VERSION || n == kwVERSION || n == kwSYSTEM_TIME || n == kwTIMESTAMP {
				hasRelationMarker = true
			}
		case kwWITH:
			if p.peek(j+1).Kind == tokLParen {
				hasRelationMarker = true
			}
		}
	}
	if hasRelationMarker {
		return true
	}
	// Bare `LATERAL (t alias)` with two plain identifiers and no operator between them.
	isPlainIdent := func(k TokenKind) bool {
		return k == tokIdent || k == tokBackquoted
	}
	pos := lo
	if p.peek(pos).Kind.isIdentifier() {
		pos++
		for p.peek(pos).Kind == tokDot && p.peek(pos+1).Kind.isIdentifier() {
			pos += 2
		}
		// A parenthesized table or function, not an argument of one called
		// lateral. In a join, LATERAL cannot modify it.
		end := pos
		if p.peek(pos).Kind == tokLParen {
			end = p.matchingCloseOffset(pos) + 1
			for j := pos + 1; j < end-1; j++ {
				switch p.peek(j).Kind {
				case tokLParen, tokLBracket:
					if c := p.matchingCloseOffset(j); c > j {
						j = c
					}
				case kwAS, kwFROM, kwFOR, kwIN:
					return false // CAST(a AS INT) and its like, which are expressions
				}
			}
		}
		if end == hi {
			return true
		}
		if isPlainIdent(p.peek(pos).Kind) && pos+1 == hi {
			return true
		}
	}
	return false
}

func (p *Parser) isJoinStart() bool {
	k := p.cur().Kind
	switch k {
	case kwJOIN:
		return true
	case kwINNER, kwCROSS, kwSEMI, kwANTI:
		return p.peek(1).Kind == kwJOIN
	case kwLEFT, kwRIGHT, kwFULL:
		n := p.peek(1).Kind
		return n == kwJOIN || ((n == kwOUTER || n == kwSEMI || n == kwANTI) && p.peek(2).Kind == kwJOIN)
	case kwNATURAL:
		return true
	}
	return false
}

// parseJoinRelation parses a join of left, which starts at start and is nil
// after a pipe.
func (p *Parser) parseJoinRelation(start int, left ast.Relation) (*ast.Join, error) {
	join := &ast.Join{Left: left, Natural: p.match(kwNATURAL)}
	var err error
	if join.Kind, err = p.parseJoinType(); err != nil {
		return nil, err
	}
	if join.Natural && join.Kind == ast.JoinCross {
		return nil, p.errorf("NATURAL cannot be combined with CROSS JOIN")
	}
	// joinRelation's NATURAL joinType JOIN (SqlBaseParser.g4:915) admits
	// every join type, but Spark's NaturalJoin requires an inner or outer
	// one ("Unsupported natural join type LeftSemi").
	if join.Natural && (join.Kind == ast.JoinSemi || join.Kind == ast.JoinAnti) {
		return nil, p.errorf("NATURAL cannot be combined with SEMI or ANTI JOIN")
	}
	if _, err := p.expect(kwJOIN); err != nil {
		return nil, err
	}
	if p.isLateralRelationModifier() {
		join.Lateral = true
		p.advance()
	}
	if join.Natural && join.Lateral {
		return nil, p.errorf("NATURAL JOIN cannot be combined with LATERAL")
	}
	p.hasConditions = p.hasConditions || join.Natural
	if join.Lateral && join.Kind != ast.JoinInner && join.Kind != ast.JoinCross && join.Kind != ast.JoinLeft {
		return nil, p.errorf("LATERAL join is only supported for INNER, CROSS, and LEFT OUTER joins")
	}
	var isSubqueryOrTVF bool
	if join.Right, isSubqueryOrTVF, err = p.parseRelationPrimary(); err != nil {
		return nil, err
	}
	if join.Lateral && !isSubqueryOrTVF {
		return nil, p.errorf("LATERAL can only be used with subqueries and table-valued functions")
	}
	if !join.Natural {
		if p.atNearest() {
			p.hasConditions = true
			if join.Nearest, err = p.parseNearest(join.Kind, join.Lateral); err != nil {
				return nil, err
			}
		} else if p.match(kwON) {
			if join.On, err = p.parseCondition(); err != nil {
				return nil, err
			}
		} else if p.match(kwUSING) {
			p.hasConditions = true
			if join.Lateral {
				return nil, p.errorf("LATERAL join with USING criteria is not supported")
			}
			if join.Using, err = p.parseIdentifierList(); err != nil {
				return nil, err
			}
		}
	}
	join.Loc = p.from(start)
	return join, nil
}

func (p *Parser) parseJoinType() (ast.JoinKind, error) {
	switch p.cur().Kind {
	case kwINNER:
		p.advance()
		return ast.JoinInner, nil
	case kwCROSS:
		p.advance()
		return ast.JoinCross, nil
	case kwLEFT:
		p.advance()
		if p.match(kwSEMI) {
			return ast.JoinSemi, nil
		}
		if p.match(kwANTI) {
			return ast.JoinAnti, nil
		}
		p.match(kwOUTER)
		return ast.JoinLeft, nil
	case kwRIGHT:
		p.advance()
		p.match(kwOUTER)
		return ast.JoinRight, nil
	case kwFULL:
		p.advance()
		p.match(kwOUTER)
		return ast.JoinFull, nil
	case kwSEMI:
		p.advance()
		return ast.JoinSemi, nil
	case kwANTI:
		p.advance()
		return ast.JoinAnti, nil
	}
	return ast.JoinInner, nil
}

// parseRelationPrimary parses a relationPrimary and reports whether it is a
// subquery or table-valued function (the only forms Spark v4.0.5 allows after LATERAL).
func (p *Parser) parseRelationPrimary() (ast.Relation, bool, error) {
	start := p.cur().Start
	switch p.cur().Kind {
	case kwVALUES:
		if !p.isValuesFollowedByRelationClause() && p.isValuesQueryAt(0, false) {
			commit := p.peek(1).Kind == tokLParen
			cp := p.save()
			values, err := p.parseInlineTable()
			if err == nil && (commit || p.isValidRelationPrimaryEnd()) {
				return values, false, nil
			}
			if commit {
				return nil, false, err
			}
			p.restore(cp)
		}

	case tokLParen:
		p.advance()
		// Commit directly to (query) once identified as a complete parenthesized query
		// so nested malformed subqueries in FROM never reparse exponentially.
		if p.startsWithCompleteParenQuery() && !p.isJoinedValues() {
			sub, err := p.parseSubqueryAfter(start)
			if err != nil {
				return nil, false, err
			}
			if sub.Alias, err = p.parseSampleAndAlias(); err != nil {
				return nil, false, err
			}
			sub.Loc = p.from(start)
			return sub, true, nil
		}
		rel, err := p.parseRelation(p.cur().Start, nil, true)
		if err != nil {
			return nil, false, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, false, err
		}
		alias, err := p.parseSampleAndAlias()
		if err != nil {
			return nil, false, err
		}
		if alias != nil {
			rel = &ast.Alias{Loc: p.from(start), Input: rel, Alias: alias}
		}
		return rel, false, nil
	}

	if p.atStream() {
		return p.parseStream()
	}

	// functionTable (`funcName(...)` or `IDENTIFIER(expr)(...)`) or dynamic tableName (`IDENTIFIER(expr) ...`).
	// parseFunctionTable handles all of these in a single pass, so commit directly without retrying.
	if p.canStartFunctionCall() {
		return p.parseFunctionTable()
	}

	// tableName: identifierReference temporalClause? optionsClause? sample? tableAlias
	table, err := p.parseTableRef()
	if err != nil {
		return nil, false, err
	}
	if err := p.parseTableSuffix(table); err != nil {
		return nil, false, err
	}
	return table, false, nil
}

// parseSampleAndAlias parses what may follow a relation in parentheses.
func (p *Parser) parseSampleAndAlias() (*ast.TableAlias, error) {
	if p.cur().Kind == kwTABLESAMPLE && p.peek(1).Kind == tokLParen {
		if err := p.parseSample(); err != nil {
			return nil, err
		}
	}
	return p.parseRelationAlias()
}

func (p *Parser) isValuesFollowedByRelationClause() bool {
	next := p.peek(1).Kind
	switch next {
	case kwFOR:
		n := p.peek(2).Kind
		return n == kwSYSTEM_TIME || n == kwSYSTEM_VERSION || n == kwVERSION || n == kwTIMESTAMP
	case kwSYSTEM_TIME, kwSYSTEM_VERSION, kwVERSION, kwTIMESTAMP:
		return p.peek(2).Kind == kwAS && p.peek(3).Kind == kwOF
	case kwWITH:
		return p.peek(2).Kind == tokLParen
	case kwLATERAL:
		return p.peek(2).Kind == kwVIEW
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return p.peek(2).Kind == kwBY
	case kwWINDOW:
		return p.peek(2).Kind.isIdentifier() && p.peek(3).Kind == kwAS
	case kwPIVOT, kwUNPIVOT, kwTABLESAMPLE:
		return p.peek(2).Kind == tokLParen || (next == kwUNPIVOT && (p.peek(2).Kind == kwINCLUDE || p.peek(2).Kind == kwEXCLUDE))
	case kwJOIN, kwINNER, kwCROSS, kwLEFT, kwRIGHT, kwFULL, kwSEMI, kwANTI, kwNATURAL:
		return !p.isStatementEndAt(2) && p.peek(2).Kind != tokRParen && p.peek(2).Kind != tokComma
	case kwON, kwUSING, kwWHERE, kwHAVING, kwLIMIT, kwOFFSET,
		kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS,
		kwSELECT, kwFROM, kwMAP, kwREDUCE, kwSET, kwINTO:
		return !p.isStatementEndAt(2) && p.peek(2).Kind != tokRParen && p.peek(2).Kind != tokComma
	case tokIdent:
		if p.atQualifyClause(1) {
			return true
		}
	}
	return false
}

// isJoinedValues reports whether the VALUES here is the left side of a join that
// goes on to the end of the parentheses, and no query of its own.
func (p *Parser) isJoinedValues() bool {
	if p.cur().Kind != kwVALUES {
		return false
	}
	for i := 1; ; i++ {
		switch p.peek(i).Kind {
		case tokEOF, tokSemicolon, tokRParen, tokOperatorPipe:
			return false
		case tokLParen, tokLBracket:
			if i = p.matchingCloseOffset(i); i < 0 {
				return false
			}
		case kwJOIN:
			next := p.peek(i + 1).Kind
			return next.isIdentifier() || next == tokLParen
		}
	}
}

func (p *Parser) isValidRelationPrimaryEnd() bool {
	k := p.cur().Kind
	switch k {
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokOperatorPipe,
		kwJOIN, kwINNER, kwCROSS, kwLEFT, kwRIGHT, kwFULL, kwSEMI, kwANTI, kwNATURAL,
		kwPIVOT, kwUNPIVOT, kwLATERAL, kwON, kwUSING,
		kwWHERE, kwGROUP, kwHAVING, kwWINDOW, kwORDER, kwCLUSTER, kwDISTRIBUTE,
		kwSORT, kwLIMIT, kwOFFSET, kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS,
		kwSELECT, kwFROM, kwMAP, kwREDUCE, kwSET, kwINTO:
		return true
	case tokIdent:
		return isWord(p.cur(), "QUALIFY")
	}
	return false
}

func (p *Parser) isTemporalClauseStart() bool {
	switch p.cur().Kind {
	case kwFOR:
		n := p.peek(1).Kind
		return n == kwSYSTEM_VERSION || n == kwVERSION || n == kwSYSTEM_TIME || n == kwTIMESTAMP
	case kwSYSTEM_VERSION, kwVERSION, kwSYSTEM_TIME, kwTIMESTAMP:
		return p.peek(1).Kind == kwAS && p.peek(2).Kind == kwOF
	}
	return false
}

func (p *Parser) parseTemporalClause() error {
	p.match(kwFOR)
	if p.match(kwSYSTEM_VERSION, kwVERSION) {
		if err := p.expectWords("AS", "OF"); err != nil {
			return err
		}
		return p.parseVersion()
	}
	if p.match(kwSYSTEM_TIME, kwTIMESTAMP) {
		if err := p.expectWords("AS", "OF"); err != nil {
			return err
		}
		return p.parseVersionTime()
	}
	return p.errorf("expected temporal clause")
}

// parseVersion parses the number or the string that names a version of a table.
func (p *Parser) parseVersion() error {
	if p.match(tokInt) {
		return nil
	}
	return p.parseStringLit()
}

// parseVersionTime parses the time of a version, which reads no column.
func (p *Parser) parseVersionTime() error {
	prevDisallow := p.disallowColumnRefs
	p.disallowColumnRefs = true
	_, err := p.parseValueExpression()
	p.disallowColumnRefs = prevDisallow
	return err
}

func (p *Parser) parseOptionsClause() error {
	if _, err := p.expect(kwWITH); err != nil {
		return err
	}
	return p.parsePropertyList()
}

func (p *Parser) parseInlineTable() (*ast.Values, error) {
	start, err := p.expect(kwVALUES)
	if err != nil {
		return nil, err
	}
	values := &ast.Values{}
	if values.Rows, err = p.parseExpressionSeq(); err != nil {
		return nil, err
	}
	if values.Alias, err = p.parseRelationAlias(); err != nil {
		return nil, err
	}
	values.Loc = p.from(start.Start)
	return values, p.checkInlineTable(values)
}

func (p *Parser) parseFunctionTable() (ast.Relation, bool, error) {
	// Single-pass handling for IDENTIFIER(expr)(tableArgs) vs IDENTIFIER(tableArgs)
	// without reparsing nested IDENTIFIER(...) arguments.
	// Spark v4.0.5 rejects empty `IDENTIFIER()` with PARSE_SYNTAX_ERROR.
	start, first := p.cur().Start, p.pos
	if p.cur().Kind == kwIDENTIFIER && p.peek(1).Kind == tokLParen && !p.atIdentifierClausePart() {
		p.advance()
		p.advance()
		if p.cur().Kind == tokRParen {
			return nil, false, p.errorf("IDENTIFIER() requires an expression argument")
		}
		isTableOrNamed := p.isTableSubqueryArgAt(0) ||
			(p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow)
		args, err := parseSeq(p, p.parseFunctionTableArgument)
		if err != nil {
			return nil, false, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, false, err
		}
		singlePlainArg := !isTableOrNamed && len(args) == 1
		parts, loc := p.literalName(first, p.pos), p.from(start)
		if singlePlainArg && p.cur().Kind == tokLParen {
			p.recordRowsRef(parts, loc)
			function := &ast.TableFunction{Name: parts}
			return function, true, p.parseTableFunctionRest(first, function, false)
		}
		p.recordTableRef(parts, loc)
		if singlePlainArg {
			// IDENTIFIER(expr) without a second `(...)` is an identifierReference
			// tableName, which accepts temporalClause?, optionsClause?, sample?, tableAlias.
			table := &ast.Table{Loc: loc, Name: parts}
			return table, false, p.parseTableSuffix(table)
		}
		function := &ast.TableFunction{Name: parts, Args: args}
		if function.Alias, err = p.parseRelationAlias(); err != nil {
			return nil, false, err
		}
		function.Loc = p.from(start)
		return function, true, nil
	}

	// A table-valued function's name may be qualified (sql-ref-names-function-name).
	_, parts, loc, isDyn, err := p.parseIdentifierReferenceParts()
	if err != nil {
		return nil, false, err
	}
	if isDyn {
		parts = p.literalName(first, p.pos)
	}
	if isDyn && p.cur().Kind != tokLParen {
		p.recordTableRef(parts, loc)
		table := &ast.Table{Loc: loc, Name: parts}
		return table, false, p.parseTableSuffix(table)
	}
	wraps := p.pos == first+1 && (p.toks[first].Kind == kwTABLE || p.toks[first].Kind == tokIdent && isWord(p.toks[first], "STREAM"))
	if !wraps {
		p.recordRowsRef(parts, loc)
	}
	function := &ast.TableFunction{Name: parts}
	if err := p.parseTableFunctionRest(first, function, wraps); err != nil {
		return nil, false, err
	}
	if wraps {
		return unwrapped(function), true, nil
	}
	return function, true, nil
}

// unwrapped returns what TABLE(...) or STREAM(...) in FROM reads.
func unwrapped(function *ast.TableFunction) ast.Relation {
	if len(function.Args) != 1 {
		return function
	}
	switch arg := function.Args[0].(type) {
	case *ast.ColumnRef:
		return &ast.Table{Loc: function.Loc, Name: arg.Parts, Alias: function.Alias}
	case *ast.Call:
		return &ast.TableFunction{Loc: function.Loc, Name: arg.Name, Args: arg.Args, Alias: function.Alias}
	case *ast.TableArg:
		switch input := arg.Input.(type) {
		case *ast.Table:
			input.Loc, input.Alias = function.Loc, function.Alias
			return input
		case *ast.Subquery:
			input.Loc, input.Alias = function.Loc, function.Alias
			return input
		}
	}
	return function
}

// parseTableFunctionRest parses the arguments and the alias of a function, which
// starts at the token first. It records what one that wraps reads.
func (p *Parser) parseTableFunctionRest(first int, function *ast.TableFunction, wraps bool) error {
	name := ""
	if p.pos == first+1 {
		name = strings.ToUpper(p.toks[first].Text)
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	argPos, nameCount := p.pos, len(p.names)
	if !p.match(tokRParen) {
		var err error
		if function.Args, err = parseSeq(p, p.parseFunctionTableArgument); err != nil {
			return err
		}
		if name == "JSON_TABLE" && len(function.Args) == 2 && p.isStringLiteral(function.Args[1]) && p.matchWords("COLUMNS") {
			if function.Columns, err = p.parseJSONTableColumns(); err != nil {
				return err
			}
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
		if wraps {
			p.recordWrapped(argPos, p.pos-1, nameCount)
		}
	}
	p.condition(argPos)
	isNamed := func(arg ast.Expr) bool { _, ok := arg.(*ast.NamedArg); return ok }
	if name == "UNNEST" && len(function.Args) > 0 && !slices.ContainsFunc(function.Args, isNamed) && (first == 0 || !isWord(p.toks[first-1], "STREAM")) {
		function.Ordinality = p.matchWords("WITH", "ORDINALITY")
	}
	if err := p.matchSourceName(first); err != nil {
		return err
	}
	var err error
	if function.Ordinality || function.Columns != nil {
		function.Alias, err = p.parseTableAlias()
	} else {
		function.Alias, err = p.parseRelationAlias()
	}
	function.Loc = p.from(p.toks[first].Start)
	return err
}

// parseJSONTableColumns parses the columns of JSON_TABLE, and what it does with a
// text that is no JSON, as Spark's jsonTable does.
func (p *Parser) parseJSONTableColumns() ([]ast.TypedName, error) {
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	columns, err := parseSeq(p, func() (ast.TypedName, error) {
		name, err := p.nameOf(p.parseErrorCapturingIdentifier)
		if err != nil {
			return ast.TypedName{}, err
		}
		if p.matchWords("FOR", "ORDINALITY") {
			return ast.TypedName{Name: name, Type: "BIGINT"}, nil
		}
		typ, err := p.parseTypeText()
		if err != nil {
			return ast.TypedName{}, err
		}
		p.matchWords("EXISTS")
		if p.matchWords("PATH") {
			err = p.parseStringLit()
		}
		return ast.TypedName{Name: name, Type: typ}, err
	})
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if p.matchAnyWord("NULL", "ERROR") {
		err = p.expectWords("ON", "ERROR")
	}
	return columns, err
}

func (p *Parser) parseFunctionTableArgument() (ast.Expr, error) {
	if p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow && p.isTableSubqueryArgAt(2) {
		name := p.advance()
		p.advance()
		arg, err := p.parseFunctionTableSubqueryArgument()
		if err != nil {
			return nil, err
		}
		return &ast.NamedArg{Loc: p.from(name.Start), Name: unquoteIdentPart(name.Text), Value: arg}, nil
	}
	if p.isTableSubqueryArgAt(0) {
		arg, err := p.parseFunctionTableSubqueryArgument()
		if err != nil {
			return nil, err
		}
		return arg, nil
	}
	return p.parseFunctionArgument()
}

// isTableSubqueryArgAt reports whether `TABLE` at offset tOff starts a
// functionTableSubqueryArgument (`TABLE(identRef)` or `TABLE(query)`, with
// optional partitioning) rather than a bare column `table` or an ordinary
// `TABLE(...)` function call (e.g. `TABLE((query), k => 1)` or `TABLE(x) + 1`).
// Spark v4.0.5 rejects unparenthesized `TABLE identRef` in AstBuilder.
func (p *Parser) isTableSubqueryArgAt(tOff int) bool {
	if p.peek(tOff).Kind != kwTABLE {
		return false
	}
	if p.peek(tOff+1).Kind != tokLParen {
		return false
	}

	// `TABLE ( ... )`: find matching ')' of TABLE(...).
	outerClose := p.matchingCloseOffset(tOff + 1)
	if outerClose < 0 {
		return false
	}
	if outerClose == tOff+2 {
		return false // empty `TABLE()`
	}

	// Check that what follows `TABLE(...)` can end a functionTableSubqueryArgument.
	afterOuter := p.peek(outerClose + 1).Kind
	switch afterOuter {
	case tokRParen, tokComma:
	case kwWITH:
		if p.peek(outerClose+2).Kind != kwSINGLE || p.peek(outerClose+3).Kind != kwPARTITION {
			return false
		}
	case kwPARTITION, kwDISTRIBUTE:
		if p.peek(outerClose+2).Kind != kwBY {
			return false
		}
	default:
		return false
	}

	// Validate inside `TABLE ( <inner> )`: must be either `query` or `identifierReference`.
	innerOff := tOff + 2
	innerKind := p.peek(innerOff).Kind
	switch innerKind {
	case tokLParen:
		// Parenthesized query `TABLE((SELECT ...) [UNION ...])`: verify matching ')'
		// of the inner '(' is followed by a query continuation (or outerClose),
		// rejecting multi-arg calls like `TABLE((SELECT 1), k => 1)`.
		innerClose := p.matchingCloseOffset(innerOff)
		if innerClose < 0 || innerClose >= outerClose {
			return false
		}
		if innerClose+1 == outerClose {
			// `TABLE((...))`: confirm inner '(' starts a query.
			return p.startsWithQueryKeywordAt(innerOff, true)
		}
		switch p.peek(innerClose + 1).Kind {
		case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS, tokOperatorPipe,
			kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT, kwWINDOW, kwLIMIT, kwOFFSET:
			return p.startsWithQueryKeywordAt(innerOff, true)
		default:
			return false
		}
	case kwSELECT, kwFROM, kwWITH, kwTABLE, kwVALUES, kwMAP, kwREDUCE:
		if p.startsWithQueryKeywordAt(innerOff, true) {
			return true
		}
		// Could still be a table named `values`/`table`/`map`/`reduce` as `TABLE(values)` or `TABLE(values.t)`.
		return p.isIdentRefSpan(innerOff, outerClose)
	case kwIDENTIFIER:
		if p.peek(innerOff+1).Kind == tokLParen {
			// `TABLE(IDENTIFIER(expr))`: ensure the matching ')' is outerClose-1.
			return p.matchingCloseOffset(innerOff+1)+1 == outerClose
		}
		return p.isIdentRefSpan(innerOff, outerClose)
	default:
		return p.isIdentRefSpan(innerOff, outerClose)
	}
}

func (p *Parser) startsWithQueryKeywordAt(startOffset int, inParens bool) bool {
	i := p.skipLParensOffset(startOffset)
	if i > startOffset {
		inParens = true
	}
	switch p.peek(i).Kind {
	case kwSELECT:
		return p.isSelectQueryAt(i, inParens)
	case kwFROM:
		return p.isFromQueryAt(i)
	case kwVALUES:
		return p.isValuesQueryAt(i, inParens)
	case kwWITH:
		pos := i + 1
		if p.peek(pos).Kind == kwRECURSIVE && p.peek(pos+1).Kind != kwAS && p.peek(pos+1).Kind != tokLParen {
			pos++
		}
		if !p.peek(pos).Kind.isIdentifier() {
			return false
		}
		after := p.peek(pos + 1).Kind
		if after == kwAS {
			return p.peek(pos+2).Kind == tokLParen
		}
		return after == tokLParen && p.peek(pos).Kind != kwIN
	case kwTABLE:
		return p.isTableQueryAt(i)
	case kwMAP, kwREDUCE:
		return p.hasKeywordAtDepthZero(i+1, kwUSING)
	}
	return false
}

func (p *Parser) isSelectQueryAt(selectOffset int, inParens bool) bool {
	next := p.peek(selectOffset + 1).Kind
	switch next {
	case tokEOF, tokSemicolon, tokRParen, tokRBracket, tokComma, tokOperatorPipe,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast,
		tokSlash, tokPercent,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		tokArrow, tokFatArrow:
		return false
	case tokAsterisk:
		// `SELECT * ...` vs multiplication `(select * 2)` / `(select * x)`.
		switch p.peek(selectOffset + 2).Kind {
		case tokEOF, tokSemicolon, tokRParen, tokComma, tokOperatorPipe,
			kwEXCEPT, kwFROM, kwWHERE, kwGROUP, kwHAVING, kwWINDOW,
			kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT, kwLIMIT, kwOFFSET,
			kwUNION, kwINTERSECT, kwMINUS, kwLATERAL:
			return true
		case tokIdent:
			return isWord(p.peek(selectOffset+2), "QUALIFY")
		}
		return false
	case kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN:
		if !inParens {
			return true
		}
		if (next == kwLIKE || next == kwILIKE || next == kwRLIKE) && p.peek(selectOffset+2).Kind == tokLParen &&
			(p.peek(selectOffset+3).Kind == tokRParen || p.hasKeywordAtDepthZero(selectOffset+3, tokComma)) {
			return true // (SELECT like(a, 'x')) calls the function: a pattern is one value
		}
		switch p.peek(selectOffset + 2).Kind {
		case tokEOF, tokSemicolon, tokRParen, tokComma, tokOperatorPipe,
			kwAS, kwFROM, kwWHERE, kwGROUP, kwHAVING, kwWINDOW,
			kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT, kwLIMIT, kwOFFSET,
			kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS, kwLATERAL:
			return true
		}
		return false
	}
	return true
}

func (p *Parser) isFromQueryAt(fromOffset int) bool {
	next := p.peek(fromOffset + 1).Kind
	switch next {
	case tokEOF, tokSemicolon, tokRParen, tokRBracket, tokComma, tokOperatorPipe,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokPlus, tokMinus, tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
		tokArrow, tokFatArrow, kwAS:
		return false
	case tokLParen:
		inner := p.peek(fromOffset + 2).Kind
		if inner == tokRParen || (!inner.isIdentifier() && inner != tokLParen && inner != kwIDENTIFIER && inner != kwLATERAL) {
			return false
		}
		// Reject function calls like `(from(x) + 1)` or `(from(x), 1)` where an
		// expression operator immediately follows `from(...)`.
		closeOff := p.matchingCloseOffset(fromOffset + 1)
		if closeOff < 0 {
			return false
		}
		switch p.peek(closeOff + 1).Kind {
		case tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
			tokPlus, tokMinus, tokAsterisk, tokSlash, tokPercent, kwDIV,
			tokConcatPipe, tokPipe, tokAmpersand, tokHat,
			tokShiftLeft, tokShiftRight, tokShiftRightU,
			tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
			kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
			tokArrow, tokFatArrow:
			return false
		}
		return true
	}
	return true
}

// isTableQueryAt reports whether `TABLE` at tableOffset introduces a
// `TABLE identifierReference` queryPrimary (followed by end-of-query or a
// queryTerm/queryOrganization continuation) rather than a column/table
// identifier named `table` in a row constructor `(table a, b)` or joined
// relation `(table a JOIN t2)`.
func (p *Parser) isTableQueryAt(tableOffset int) bool {
	pos := tableOffset + 1
	if p.peek(pos).Kind == kwIDENTIFIER && p.peek(pos+1).Kind == tokLParen {
		closeOff := p.matchingCloseOffset(pos + 1)
		if closeOff < 0 || p.peek(closeOff).Kind != tokRParen || closeOff == pos+2 {
			return false
		}
		pos = closeOff + 1
	} else {
		if !p.peek(pos).Kind.isIdentifier() {
			return false
		}
		pos++
		for p.peek(pos).Kind == tokDot && p.peek(pos+1).Kind.isIdentifier() {
			pos += 2
		}
	}

	switch p.peek(pos).Kind {
	case tokEOF, tokSemicolon, tokRParen, tokOperatorPipe:
		return true
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		switch p.peek(pos + 1).Kind {
		case kwALL, kwDISTINCT, kwSELECT, kwFROM, kwTABLE, kwVALUES, kwMAP, kwREDUCE, tokLParen:
			return true
		}
		return false
	case kwLIMIT, kwOFFSET:
		switch p.peek(pos + 1).Kind {
		case tokEOF, tokSemicolon, tokRParen, tokRBracket, tokComma, tokOperatorPipe,
			tokDot, tokLBracket, tokDoubleColon, tokTryCast,
			tokAsterisk, tokSlash, tokPercent, kwDIV,
			tokConcatPipe, tokPipe, tokAmpersand, tokHat,
			tokShiftLeft, tokShiftRight, tokShiftRightU,
			tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
			kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
			tokArrow, tokFatArrow:
			return false
		}
		return true
	case kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return p.peek(pos+1).Kind == kwBY
	case kwWINDOW:
		return p.peek(pos+1).Kind.isIdentifier() && p.peek(pos+2).Kind == kwAS
	default:
		return false
	}
}

func (p *Parser) isIdentRefSpan(startOffset, endOffset int) bool {
	if startOffset >= endOffset {
		return false
	}
	if !p.peek(startOffset).Kind.isIdentifier() {
		return false
	}
	for j := startOffset + 1; j < endOffset; j += 2 {
		if p.peek(j).Kind != tokDot || j+1 >= endOffset || !p.peek(j+1).Kind.isIdentifier() {
			return false
		}
	}
	return true
}

func (p *Parser) parseFunctionTableSubqueryArgument() (*ast.TableArg, error) {
	start, err := p.expect(kwTABLE)
	if err != nil {
		return nil, err
	}
	paren, err := p.expect(tokLParen)
	if err != nil {
		return nil, err
	}
	arg := &ast.TableArg{}
	if p.startsWithQueryKeywordAfterParens() {
		cp := p.save()
		q, err := p.parseQuery()
		if err == nil && p.match(tokRParen) {
			arg.Input = &ast.Subquery{Loc: p.from(paren.Start), Query: q}
		} else {
			p.restore(cp)
		}
	}
	if arg.Input == nil {
		table, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		arg.Input = table
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	}
	if p.isTableArgPartitioningStart() {
		if err := p.parseTableArgumentPartitioning(arg); err != nil {
			return nil, err
		}
	}
	arg.Loc = p.from(start.Start)
	return arg, nil
}

func (p *Parser) isTableArgPartitioningStart() bool {
	if p.cur().Kind == kwWITH && p.peek(1).Kind == kwSINGLE && p.peek(2).Kind == kwPARTITION {
		return true
	}
	if (p.cur().Kind == kwPARTITION || p.cur().Kind == kwDISTRIBUTE) && p.peek(1).Kind == kwBY {
		return true
	}
	return false
}

func (p *Parser) parseTableArgumentPartitioning(arg *ast.TableArg) error {
	if p.match(kwWITH) {
		if _, err := p.expect(kwSINGLE); err != nil {
			return err
		}
		if _, err := p.expect(kwPARTITION); err != nil {
			return err
		}
	} else {
		if !p.match(kwPARTITION, kwDISTRIBUTE) {
			return p.errorf("expected PARTITION or DISTRIBUTE")
		}
		if _, err := p.expect(kwBY); err != nil {
			return err
		}
		var key ast.Expr
		var err error
		if p.cur().Kind == tokLParen && p.isParenthesizedPartitionList(true) {
			key, err = p.parseParenthesizedExprOrRow(false)
		} else {
			key, err = p.parseExpression()
			// Spark v4.0.5 rejects unparenthesized multi-expression PARTITION BY lists
			// (invalidMultiPartitionExpression); only a subsequent named or TABLE(...)
			// argument may follow a comma after an unparenthesized partition expression.
			if err == nil && p.cur().Kind == tokComma && !p.startsNextFunctionTableArgAfterComma() {
				return p.errorf("multiple PARTITION BY expressions in TABLE argument must be parenthesized")
			}
		}
		if err != nil {
			return err
		}
		arg.PartitionBy = []ast.Expr{key}
	}
	if (p.cur().Kind == kwORDER || p.cur().Kind == kwSORT) && p.peek(1).Kind == kwBY {
		p.advance()
		p.advance()
		if p.cur().Kind == tokLParen && p.isParenthesizedPartitionList(false) {
			keys, err := p.parseParenthesizedSortOrRow()
			if err != nil {
				return err
			}
			arg.OrderBy = keys
		} else {
			key, err := p.parseSortItem()
			if err != nil {
				return err
			}
			arg.OrderBy = []*ast.SortItem{key}
			// Spark v4.0.5 rejects unparenthesized multi-item ORDER/SORT BY lists
			// (invalidMultiSortItem); only a subsequent named or TABLE(...) argument
			// may follow a comma after an unparenthesized sort item.
			if p.cur().Kind == tokComma && !p.startsNextFunctionTableArgAfterComma() {
				return p.errorf("multiple ORDER BY items in TABLE argument must be parenthesized")
			}
		}
	}
	return nil
}

// startsNextFunctionTableArgAfterComma reports whether the token(s) after a
// comma in an unparenthesized tableArgumentPartitioning list unambiguously
// begin a subsequent functionTableArgument (a named argument `k => ...` or a
// `TABLE ...` argument) rather than another partition/sort expression.
func (p *Parser) startsNextFunctionTableArgAfterComma() bool {
	if p.peek(1).Kind.isIdentifier() && p.peek(2).Kind == tokFatArrow {
		return true
	}
	return p.isTableSubqueryArgAt(1)
}

// isParenthesizedPartitionList reports whether a '(' after PARTITION/DISTRIBUTE BY
// or ORDER/SORT BY is a parenthesized list (terminated at its matching ')' by
// ')', ',', or — for PARTITION BY — ORDER/SORT BY) rather than the start of a
// parenthesized expression with a continuation like `(x) + 1` or `(x) DESC`.
func (p *Parser) isParenthesizedPartitionList(allowOrderBy bool) bool {
	if p.cur().Kind != tokLParen {
		return false
	}
	closeOff := p.matchingCloseOffset(0)
	if closeOff < 0 {
		return false
	}
	after := p.peek(closeOff + 1).Kind
	if after == tokRParen || after == tokComma {
		return true
	}
	if allowOrderBy && (after == kwORDER || after == kwSORT) && p.peek(closeOff+2).Kind == kwBY {
		return true
	}
	return false
}

func (p *Parser) isAsImplicitTableAlias() bool {
	next := p.peek(1).Kind
	switch next {
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokOperatorPipe:
		return true
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return p.peek(2).Kind == kwBY
	case kwWINDOW:
		return p.peek(2).Kind.isIdentifier() && p.peek(3).Kind == kwAS
	case kwWHERE, kwHAVING, kwLIMIT, kwOFFSET, kwON:
		after := p.peek(2).Kind
		return after != tokEOF && after != tokSemicolon && after != tokComma &&
			after != tokRParen && after != tokOperatorPipe &&
			!p.isClauseStartAt(2) && !isExprContinuationOp(after)
	case kwUSING:
		return p.peek(2).Kind == tokLParen
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		switch p.peek(2).Kind {
		case kwALL, kwDISTINCT, kwSELECT, kwFROM, kwTABLE, kwVALUES, kwMAP, kwREDUCE, tokLParen:
			return true
		}
		return false
	case kwJOIN:
		return true
	case kwINNER, kwCROSS, kwSEMI, kwANTI:
		return p.peek(2).Kind == kwJOIN
	case kwLEFT, kwRIGHT, kwFULL:
		n2 := p.peek(2).Kind
		return n2 == kwJOIN || ((n2 == kwOUTER || n2 == kwSEMI || n2 == kwANTI) && p.peek(3).Kind == kwJOIN)
	case kwNATURAL:
		return p.peek(2).Kind == kwJOIN || p.peek(2).Kind == kwINNER || p.peek(2).Kind == kwLEFT ||
			p.peek(2).Kind == kwRIGHT || p.peek(2).Kind == kwFULL || p.peek(2).Kind == kwSEMI || p.peek(2).Kind == kwANTI
	case kwLATERAL:
		return p.peek(2).Kind == kwVIEW
	case kwPIVOT, kwTABLESAMPLE:
		return p.peek(2).Kind == tokLParen
	case kwUNPIVOT:
		n2 := p.peek(2).Kind
		return n2 == tokLParen || n2 == kwINCLUDE || n2 == kwEXCLUDE
	}
	return false
}

// parseTableAlias parses the alias of a relation, nil when it has none.
func (p *Parser) parseTableAlias() (*ast.TableAlias, error) {
	alias, start := &ast.TableAlias{}, p.cur().Start
	explicit := p.cur().Kind == kwAS
	if explicit {
		// `AS` itself as an implicit table alias when followed by a delimiter
		// or actual clause (e.g. `FROM t AS`, `FROM t AS WHERE a = 1`,
		// `FROM t AS JOIN s ON ...`), while `FROM t AS limit` and
		// `FROM t AS where WHERE a = 1` use the keyword as an explicit alias.
		isAlias := p.isAsImplicitTableAlias()
		word := p.advance().Text
		if isAlias {
			return &ast.TableAlias{Loc: p.from(start), Name: word}, nil
		}
	} else if !p.canBeImplicitTableAlias() {
		return nil, nil
	}
	var err error
	if !explicit || p.cur().Kind != tokLParen {
		if alias.Name, err = p.nameOf(p.parseStrictIdentifier); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == tokLParen {
		cp := p.save()
		if alias.Columns, err = p.parseIdentifierList(); err != nil {
			if explicit {
				return nil, err
			}
			p.restore(cp)
		}
	}
	alias.Loc = p.from(start)
	return alias, nil
}

// parseDMLTableAlias parses: (AS? strictIdentifier)?
// Spark v4.0.5 getTableAliasWithoutColumnAlias (used by DELETE, UPDATE, and
// MERGE) forbids column alias lists on DML table aliases.
func (p *Parser) parseDMLTableAlias() (*ast.TableAlias, error) {
	start := p.cur().Start
	if p.cur().Kind == kwAS && p.isAsDMLTableAlias() {
		word := p.advance().Text
		return &ast.TableAlias{Loc: p.from(start), Name: word}, nil
	}
	if !p.match(kwAS) && !p.canBeImplicitTableAlias() {
		return nil, nil
	}
	name, err := p.nameOf(p.parseStrictIdentifier)
	if err != nil {
		return nil, err
	}
	alias := &ast.TableAlias{Loc: p.from(start), Name: name}
	if p.cur().Kind == tokLParen {
		return nil, p.errorf("column aliases are not allowed in DML table alias")
	}
	return alias, nil
}

// isAsDMLTableAlias reports whether AS is the alias itself: DELETE FROM t AS
// WHERE a, where WHERE starts the clause, but not DELETE FROM t AS WHERE.
func (p *Parser) isAsDMLTableAlias() bool {
	if p.isStatementEndAt(1) {
		return true
	}
	switch next := p.peek(1).Kind; next {
	case kwWHERE, kwSET, kwUSING, kwON:
		return !p.isStatementEndAt(2) && p.peek(2).Kind != next
	}
	return false
}

func (p *Parser) canBeImplicitTableAlias() bool {
	k := p.cur().Kind
	if !k.isStrictIdentifier() || (p.keysClause > 0 && p.pos == p.keysClause) {
		return false
	}
	if k == tokIdent || k == tokBackquoted {
		// Don't swallow QUALIFY when followed by an expression.
		return !p.atQualifyClause(0) && !p.atRelationClause()
	}
	next := p.peek(1).Kind
	// If keyword is at end of relation (EOF, ';', ',', ')', '|>'), it is a valid strict alias.
	if next == tokEOF || next == tokSemicolon || next == tokComma || next == tokRParen || next == tokOperatorPipe {
		return true
	}
	switch k {
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return next != kwBY
	case kwWINDOW:
		return !(next.isIdentifier() && p.peek(2).Kind == kwAS)
	case kwPIVOT, kwTABLESAMPLE:
		return next != tokLParen
	case kwUNPIVOT:
		return next != tokLParen && next != kwINCLUDE && next != kwEXCLUDE
	case kwANTI, kwSEMI:
		return next != kwJOIN
	case kwWITH:
		return next != tokLParen && next != kwROLLUP && next != kwCUBE
	case kwFOR:
		return next != kwSYSTEM_TIME && next != kwSYSTEM_VERSION && next != kwVERSION && next != kwTIMESTAMP && !p.atWords("FOR", "READ", "ONLY")
	case kwWHERE, kwHAVING, kwLIMIT, kwOFFSET, kwON, kwSET,
		kwSELECT, kwINSERT, kwMAP, kwREDUCE, kwWHEN, kwTHEN, kwELSE, kwEND,
		kwVALUES, kwFROM, kwDO, kwUNTIL, kwINTO, kwAS, kwBY:
		if k == kwAS {
			return false
		}
		if p.inFromStatement && (k == kwSELECT || k == kwMAP || k == kwREDUCE) {
			return false
		}
		// Allow as implicit alias when followed by an unmistakable clause boundary.
		return p.keywordAliasBoundaryNext()
	}
	return true
}

// keywordAliasBoundaryNext reports whether the token after the current one
// starts an unmistakable clause boundary, so that the current keyword can be
// read as an alias in front of it.
func (p *Parser) keywordAliasBoundaryNext() bool {
	next := p.peek(1).Kind
	after := p.peek(2).Kind
	isClauseExprArg := func() bool {
		return !p.isClauseStartAt(2) && !isExprContinuationOp(after)
	}
	switch next {
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return after == kwBY
	case kwWINDOW:
		return after.isIdentifier() && p.peek(3).Kind == kwAS
	case kwLATERAL:
		return after == kwVIEW
	case kwWHERE, kwHAVING, kwLIMIT, kwOFFSET, kwON:
		return isClauseExprArg()
	case kwSET:
		return after.isIdentifier() && (p.peek(3).Kind == tokEq || p.peek(3).Kind == tokDot)
	case kwUSING:
		return after == tokLParen || isClauseExprArg()
	case kwJOIN:
		return isClauseExprArg()
	case kwINNER, kwCROSS, kwNATURAL, kwSEMI, kwANTI:
		return after == kwJOIN
	case kwLEFT, kwRIGHT, kwFULL:
		return after == kwJOIN || after == kwOUTER || after == kwSEMI || after == kwANTI
	case kwPIVOT, kwTABLESAMPLE:
		return after == tokLParen
	case kwUNPIVOT:
		return after == tokLParen || after == kwINCLUDE || after == kwEXCLUDE
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		switch after {
		case kwALL, kwDISTINCT, kwSELECT, kwFROM, kwTABLE, kwVALUES, kwMAP, kwREDUCE, tokLParen:
			return true
		}
	case tokIdent:
		return isWord(p.peek(1), "QUALIFY") && isClauseExprArg()
	}
	return false
}

// canBeImplicitIdentifierAlias reports whether the current token can be read
// as an AS-less name where SqlBaseParser.g4 takes an identifier rather than a
// strictIdentifier: UNPIVOT's alias (`(AS? errorCapturingIdentifier)?`,
// SqlBaseParser.g4:849) and LATERAL VIEW's column names (`(AS? colName+=
// identifier ...)?`, SqlBaseParser.g4:895). identifier also takes a
// strictNonReserved keyword (SqlBaseParser.g4:1491), so `UNPIVOT (...) ANTI`
// names the result ANTI; Spark's prediction takes such a keyword as the name
// whenever what follows it still parses, as at a statement or clause end, and
// otherwise reads it as the join or set operation it starts.
func (p *Parser) canBeImplicitIdentifierAlias() bool {
	if p.canBeImplicitTableAlias() {
		return true
	}
	if !p.cur().Kind.isStrictNonReservedOnly() {
		return false
	}
	switch p.peek(1).Kind {
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokOperatorPipe:
		return true
	case kwSELECT, kwMAP, kwREDUCE:
		// A FROM statement's body (SqlBaseParser.g4:688) follows its FROM.
		return p.inFromStatement
	case kwINSERT:
		// So does a multi-insert body (SqlBaseParser.g4:624).
		return p.inMultiInsertFrom
	}
	return p.keywordAliasBoundaryNext()
}

func (p *Parser) isClauseStartAt(offset int) bool {
	k := p.peek(offset).Kind
	n := p.peek(offset + 1).Kind
	switch k {
	case tokEOF, tokSemicolon, tokRParen, tokComma, tokOperatorPipe:
		return true
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return n == kwBY
	case kwWINDOW:
		return n.isIdentifier() && p.peek(offset+2).Kind == kwAS
	case kwLATERAL:
		return n == kwVIEW
	case kwWITH:
		return n == kwROLLUP || n == kwCUBE
	case kwGROUPING:
		return n == kwSETS && p.peek(offset+2).Kind == tokLParen
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		switch n {
		case kwALL, kwDISTINCT, kwSELECT, kwFROM, kwTABLE, kwVALUES, kwMAP, kwREDUCE, tokLParen:
			return true
		}
		return false
	case kwWHERE, kwHAVING, kwLIMIT, kwOFFSET, kwFROM:
		return n != tokEOF && n != tokSemicolon && n != tokRParen && n != tokComma && !isExprContinuationOp(n)
	case tokIdent:
		return isWord(p.peek(offset), "QUALIFY") && n != tokEOF && n != tokSemicolon && n != tokRParen && n != tokComma && !isExprContinuationOp(n)
	}
	return false
}

func (p *Parser) parseSample() error {
	if _, err := p.expect(kwTABLESAMPLE); err != nil {
		return err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if err := p.parseSampleMethod(); err != nil {
		return err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return err
	}
	if p.match(kwREPEATABLE) {
		if _, err := p.expect(tokLParen); err != nil {
			return err
		}
		if _, err := p.expect(tokInt); err != nil {
			return err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parseSampleMethod() error {
	// BUCKET int OUT OF int (Spark v4.0.5 rejects ON col/func, y <= 0, and x > y)
	if p.cur().Kind == kwBUCKET && p.peek(1).Kind == tokInt {
		p.advance()
		numTok := p.advance()
		if _, err := p.expect(kwOUT); err != nil {
			return err
		}
		if _, err := p.expect(kwOF); err != nil {
			return err
		}
		denTok, err := p.expect(tokInt)
		if err != nil {
			return err
		}
		num, err1 := strconv.ParseInt(numTok.Text, 10, 64)
		den, err2 := strconv.ParseInt(denTok.Text, 10, 64)
		if err1 != nil || err2 != nil || den <= 0 || num < 0 || num > den {
			return p.errorf("invalid TABLESAMPLE BUCKET %s OUT OF %s", numTok.Text, denTok.Text)
		}
		if p.cur().Kind == kwON {
			return p.errorf("TABLESAMPLE BUCKET ... ON is not supported")
		}
		return nil
	}
	// MINUS? (INT | DECIMAL) PERCENT (Spark requires percentage in [0, 100])
	cp := p.save()
	neg := p.match(tokMinus)
	numTok := p.cur()
	if p.match(tokInt, tokDecimal) && p.match(kwPERCENT) {
		val, err := strconv.ParseFloat(numTok.Text, 64)
		if neg {
			val = -val
		}
		if err != nil || val < 0 || val > 100 {
			return p.errorf("TABLESAMPLE percentage %v must be in [0, 100]", val)
		}
		return nil
	}
	p.restore(cp)

	// expression ROWS (Spark v4.0.5 rejects bare byte-length / unannotated expressions)
	if _, err := p.parseExpression(); err != nil {
		return err
	}
	if _, err := p.expect(kwROWS); err != nil {
		return err
	}
	return nil
}

// parseLateralViews parses the LATERAL VIEWs on rel, which starts at start and
// is nil in a query whose FROM clause comes before it.
func (p *Parser) parseLateralViews(start int, rel ast.Relation) (ast.Relation, error) {
	for p.cur().Kind == kwLATERAL && p.peek(1).Kind == kwVIEW {
		view, err := p.parseLateralView(start, rel)
		if err != nil {
			return nil, err
		}
		rel = view
	}
	return rel, nil
}

func (p *Parser) parseLateralView(start int, input ast.Relation) (*ast.LateralView, error) {
	if _, err := p.expect(kwLATERAL); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwVIEW); err != nil {
		return nil, err
	}
	if p.cur().Kind == kwOUTER && p.peek(1).Kind != tokLParen && p.peek(1).Kind != tokDot {
		p.advance()
	}
	name, first := p.cur().Start, p.pos
	if _, err := p.parseQualifiedName(); err != nil {
		return nil, err
	}
	view := &ast.LateralView{Input: input, Function: p.literalName(first, p.pos)}
	p.recordRowsRef(view.Function, p.from(name))
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	argPos := p.pos
	var err error
	if !p.match(tokRParen) {
		if view.Args, err = p.parseExpressionSeq(); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	}
	p.condition(argPos)
	identifier := func() (string, error) { return p.nameOf(p.parseIdentifier) }
	if view.Alias, err = identifier(); err != nil {
		return nil, err
	}
	// The column names may come without AS (careful not to steal clause keywords).
	if p.match(kwAS) || p.canBeImplicitIdentifierAlias() {
		if view.Columns, err = parseSeq(p, identifier); err != nil {
			return nil, err
		}
	}
	view.Loc = p.from(start)
	return view, nil
}

func (p *Parser) parsePivotClause(start int, input ast.Relation) (*ast.Pivot, error) {
	if _, err := p.expect(kwPIVOT); err != nil {
		return nil, err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	pivot := &ast.Pivot{Input: input}
	var err error
	if pivot.Aggregates, err = p.parseNamedExpressionSeq(); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwFOR); err != nil {
		return nil, err
	}
	column := func() (*ast.ColumnRef, error) { return p.columnOf(p.parseErrorCapturingIdentifier) }
	if p.match(tokLParen) {
		if pivot.For, err = parseSeq(p, column); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	} else {
		ref, err := column()
		if err != nil {
			return nil, err
		}
		pivot.For = []*ast.ColumnRef{ref}
	}
	if _, err := p.expect(kwIN); err != nil {
		return nil, err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	if pivot.In, err = parseSeq(p, p.parsePivotValue); err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	pivot.Loc = p.from(start)
	return pivot, nil
}

func (p *Parser) parsePivotValue() (*ast.NamedExpr, error) {
	start := p.cur().Start
	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	alias, err := p.parseListedAlias()
	if err != nil {
		return nil, err
	}
	return &ast.NamedExpr{Loc: p.from(start), Expr: value, Alias: alias}, nil
}

func (p *Parser) parseUnpivotClause(start int, input ast.Relation) (*ast.Unpivot, error) {
	if _, err := p.expect(kwUNPIVOT); err != nil {
		return nil, err
	}
	// Without INCLUDE NULLS a NULL value has no row.
	p.hasConditions = p.hasConditions || p.cur().Kind != kwINCLUDE
	if p.cur().Kind == kwINCLUDE || p.cur().Kind == kwEXCLUDE {
		p.advance()
		if _, err := p.expect(kwNULLS); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	unpivot := &ast.Unpivot{Input: input}
	identifier := func() (string, error) { return p.nameOf(p.parseIdentifier) }
	multiValue := p.match(tokLParen)
	var err error
	if multiValue {
		if unpivot.Values, err = parseSeq(p, identifier); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	} else {
		value, err := identifier()
		if err != nil {
			return nil, err
		}
		unpivot.Values = []string{value}
	}
	if _, err := p.expect(kwFOR); err != nil {
		return nil, err
	}
	if unpivot.Name, err = identifier(); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwIN); err != nil {
		return nil, err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	unpivot.In, err = parseSeq(p, func() (*ast.UnpivotColumns, error) { return p.parseUnpivotColumns(multiValue) })
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if aliasStart := p.cur().Start; p.match(kwAS) || p.canBeImplicitIdentifierAlias() {
		name, err := p.nameOf(p.parseErrorCapturingIdentifier)
		if err != nil {
			return nil, err
		}
		unpivot.Alias = &ast.TableAlias{Loc: p.from(aliasStart), Name: name}
	}
	unpivot.Loc = p.from(start)
	return unpivot, nil
}

// parseUnpivotColumns parses a column of the list of UNPIVOT, or (columns) where
// a row has several values, with its alias.
func (p *Parser) parseUnpivotColumns(multiValue bool) (*ast.UnpivotColumns, error) {
	columns, start := &ast.UnpivotColumns{}, p.cur().Start
	var err error
	if multiValue {
		columns.Columns, err = p.parseMultipartIdentifierParenList()
	} else {
		var column *ast.ColumnRef
		column, err = p.columnOf(p.parseMultipartIdentifier)
		columns.Columns = []*ast.ColumnRef{column}
	}
	if err != nil {
		return nil, err
	}
	if columns.Alias, err = p.parseListedAlias(); err != nil {
		return nil, err
	}
	columns.Loc = p.from(start)
	return columns, nil
}

// parseListedAlias parses the optional alias of a value in the list of PIVOT or
// UNPIVOT. AS with no name after it is the alias itself.
func (p *Parser) parseListedAlias() (string, error) {
	if p.cur().Kind == kwAS && p.peek(1).Kind != tokComma && p.peek(1).Kind != tokRParen {
		p.advance()
		return p.nameOf(p.parseErrorCapturingIdentifier)
	}
	if p.cur().Kind != tokComma && p.cur().Kind != tokRParen && p.cur().Kind.isIdentifier() {
		return p.nameOf(p.parseErrorCapturingIdentifier)
	}
	return "", nil
}

func (p *Parser) parseWhereClause() (ast.Expr, error) {
	if _, err := p.expect(kwWHERE); err != nil {
		return nil, err
	}
	return p.parseCondition()
}

func (p *Parser) parseHavingClause() (ast.Expr, error) {
	if _, err := p.expect(kwHAVING); err != nil {
		return nil, err
	}
	return p.parseCondition()
}

// parseCondition parses what a query keeps or drops rows by.
func (p *Parser) parseCondition() (ast.Expr, error) {
	start := p.pos
	cond, err := p.parseBooleanExpression()
	p.condition(start)
	return cond, err
}

func (p *Parser) parseAggregationClause(inPipeAggregate bool) ([]ast.Expr, error) {
	if _, err := p.expect(kwGROUP); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwBY); err != nil {
		return nil, err
	}
	if inPipeAggregate && p.cur().Kind == kwALL {
		next := p.peek(1).Kind
		if next == tokEOF || next == tokSemicolon || next == tokRParen || next == tokOperatorPipe || p.isQueryOrgStart() {
			return nil, p.errorf("GROUP BY ALL is not supported in AGGREGATE pipe operator")
		}
	}
	// Spark v4.0.5 parses regular GROUP BY via groupByClause (no aliases allowed),
	// whereas pipe `|> AGGREGATE ... GROUP BY` allows named expressions (aliases)
	// while forbidding GROUP BY ALL, ROLLUP, CUBE, and GROUPING SETS.
	hasGroupingAnalytics := false
	start := p.cur().Start
	keys, err := parseSeq(p, func() (ast.Expr, error) {
		if p.isGroupingAnalyticsStart() {
			if inPipeAggregate {
				return nil, p.errorf("ROLLUP, CUBE, and GROUPING SETS are not supported in AGGREGATE pipe operator")
			}
			hasGroupingAnalytics = true
			return p.parseGroupingAnalytics()
		}
		if inPipeAggregate {
			return p.parseNamedExpression()
		}
		return p.parseExpression()
	})
	if err != nil || hasGroupingAnalytics {
		return keys, err
	}
	// Optional WITH ROLLUP | WITH CUBE | GROUPING SETS (...).
	if p.cur().Kind == kwWITH && (p.peek(1).Kind == kwROLLUP || p.peek(1).Kind == kwCUBE) {
		if inPipeAggregate {
			return nil, p.errorf("WITH ROLLUP/CUBE is not supported in AGGREGATE pipe operator")
		}
		p.advance()
		kind := strings.ToUpper(p.advance().Text)
		return []ast.Expr{&ast.GroupingSet{Loc: p.from(start), Kind: kind, Sets: keys}}, nil
	} else if p.cur().Kind == kwGROUPING && p.peek(1).Kind == kwSETS {
		if inPipeAggregate {
			return nil, p.errorf("GROUPING SETS is not supported in AGGREGATE pipe operator")
		}
		sets, err := p.parseGroupingSets(p.parseGroupingSetItem)
		return append(keys, sets), err
	}
	return keys, nil
}

func (p *Parser) isGroupingAnalyticsStart() bool {
	if p.cur().Kind == kwGROUPING && p.peek(1).Kind == kwSETS && p.peek(2).Kind == tokLParen {
		return true
	}
	if (p.cur().Kind != kwROLLUP && p.cur().Kind != kwCUBE) || p.peek(1).Kind != tokLParen {
		return false
	}
	// Distinguish ROLLUP(...)/CUBE(...) grouping analytics from ordinary
	// function calls (e.g. `ROLLUP()`, `ROLLUP(k => x)`, `ROLLUP(x) + 1`,
	// `ROLLUP(x) AS r`, `ROLLUP(x) OVER ()`) before recursively parsing arguments.
	inner := p.peek(2).Kind
	if inner == tokRParen || inner == tokAsterisk {
		return false
	}
	if p.isFunctionSetQuantifierAt(2) {
		return false
	}
	closeIdx := p.matchingCloseOffset(1)
	if closeIdx < 0 {
		return false
	}
	for i := 2; i < closeIdx; i++ {
		k := p.peek(i).Kind
		if k == tokLParen || k == tokLBracket {
			c := p.matchingCloseOffset(i)
			if c < 0 {
				return false
			}
			i = c
			continue
		}
		if k == tokFatArrow {
			return false
		}
	}
	after := p.peek(closeIdx + 1).Kind
	after2 := p.peek(closeIdx + 2).Kind
	switch after {
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokOperatorPipe:
		return true
	case kwWITH:
		return after2 == kwROLLUP || after2 == kwCUBE
	case kwGROUPING:
		return after2 == kwSETS && p.peek(closeIdx+3).Kind == tokLParen
	case kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return after2 == kwBY
	case kwHAVING, kwWINDOW, kwLIMIT, kwOFFSET, kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		return after2 != tokEOF && after2 != tokSemicolon && after2 != tokComma && after2 != tokRParen
	case tokIdent:
		return p.atQualifyClause(closeIdx + 1)
	}
	return false
}

func (p *Parser) parseGroupingAnalytics() (ast.Expr, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()

	if p.cur().Kind != kwROLLUP && p.cur().Kind != kwCUBE {
		return p.parseGroupingSets(p.parseGroupingElement)
	}
	kind := p.advance()
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	sets, err := parseSeq(p, func() (ast.Expr, error) {
		set, isEmpty, err := p.parseGroupingSet()
		if isEmpty {
			return nil, p.errorf("empty set () in ROLLUP/CUBE is not supported")
		}
		return set, err
	})
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return &ast.GroupingSet{Loc: p.from(kind.Start), Kind: strings.ToUpper(kind.Text), Sets: sets}, nil
}

// parseGroupingSets parses GROUPING SETS (element, ...).
func (p *Parser) parseGroupingSets(element func() (ast.Expr, error)) (ast.Expr, error) {
	start, err := p.expect(kwGROUPING)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwSETS); err != nil {
		return nil, err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	sets, err := parseSeq(p, element)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return &ast.GroupingSet{Loc: p.from(start.Start), Kind: "GROUPING SETS", Sets: sets}, nil
}

func (p *Parser) parseGroupingElement() (ast.Expr, error) {
	if p.isGroupingAnalyticsStart() {
		return p.parseGroupingAnalytics()
	}
	return p.parseGroupingSetItem()
}

func (p *Parser) parseGroupingSetItem() (ast.Expr, error) {
	set, _, err := p.parseGroupingSet()
	return set, err
}

// parseGroupingSet parses a set of keys and reports whether it is the empty ().
func (p *Parser) parseGroupingSet() (ast.Expr, bool, error) {
	if p.cur().Kind == tokLParen && p.isParenthesizedGroupingSet() {
		if p.peek(1).Kind == tokRParen {
			start := p.advance().Start
			p.advance()
			return &ast.Row{Loc: p.from(start)}, true, nil
		}
		set, err := p.parseParenthesizedExprOrRow(true)
		return set, false, err
	}
	set, err := p.parseExpression()
	return set, false, err
}

// parseParenthesizedExprOrRow parses `()` (when allowEmpty), `(query)`,
// `(expr)`, `(expr, expr+)`, or a multi-element row constructor
// `(namedExpr, namedExpr+)` in a single pass without ever reparsing the first
// element.
func (p *Parser) parseParenthesizedExprOrRow(allowEmpty bool) (ast.Expr, error) {
	paren, err := p.expect(tokLParen)
	if err != nil {
		return nil, err
	}
	if allowEmpty && p.match(tokRParen) {
		return &ast.Row{Loc: p.from(paren.Start)}, nil
	}
	if p.startsWithCompleteParenQuery() {
		sub, err := p.parseSubqueryAfter(paren.Start)
		if err != nil {
			return nil, err
		}
		return sub, nil
	}
	start := p.cur().Start
	first, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.match(tokRParen) {
		return first, nil
	}
	if p.cur().Kind != tokComma {
		var named bool
		if first, named, err = p.parseItemAlias(start, first); err != nil {
			return nil, err
		}
		if !named {
			return nil, p.errorf("expected ')' or ',', got %q", p.cur().Text)
		}
		if !p.match(tokComma) {
			return nil, p.errorf("expected ',' after aliased row constructor element")
		}
	} else {
		p.advance() // ','
	}
	return p.parseRowRest(paren.Start, first)
}

// parseParenthesizedSortOrRow parses `(sortItem, sortItem*)` or a row
// constructor `(namedExpr, namedExpr+)` inside `ORDER BY (...)` in a single
// pass without reparsing the first element. The fields of a row are as many
// keys.
func (p *Parser) parseParenthesizedSortOrRow() ([]*ast.SortItem, error) {
	paren, err := p.expect(tokLParen)
	if err != nil {
		return nil, err
	}
	if p.startsWithCompleteParenQuery() {
		sub, err := p.parseSubqueryAfter(paren.Start)
		if err != nil {
			return nil, err
		}
		return []*ast.SortItem{{Loc: sub.Loc, Expr: sub}}, nil
	}
	var items []*ast.SortItem
	hasSortDir := false
	hasAlias := false
	for {
		item := &ast.SortItem{}
		start := p.cur().Start
		if item.Expr, err = p.parseExpression(); err != nil {
			return nil, err
		}
		if !hasAlias {
			sorted, err := p.matchSortDirection()
			if err != nil {
				return nil, err
			}
			hasSortDir = hasSortDir || sorted
		}
		isFirst := items == nil
		if isFirst && p.cur().Kind == tokRParen {
			p.advance()
			item.Loc = ast.NodeLoc(item.Expr)
			return []*ast.SortItem{item}, nil
		}
		if !hasSortDir && p.cur().Kind != tokComma && p.cur().Kind != tokRParen {
			var named bool
			if item.Expr, named, err = p.parseItemAlias(start, item.Expr); err != nil {
				return nil, err
			}
			hasAlias = hasAlias || named
		}
		item.Loc = p.from(start)
		items = append(items, item)
		if p.match(tokComma) {
			continue
		}
		if isFirst {
			if hasAlias {
				return nil, p.errorf("expected ',' after aliased row constructor element")
			}
			return nil, p.errorf("expected ')' or ',', got %q", p.cur().Text)
		}
		_, err = p.expect(tokRParen)
		return items, err
	}
}

// matchSortDirection parses (ASC | DESC)? (NULLS (FIRST | LAST))? and reports
// whether it is there.
func (p *Parser) matchSortDirection() (bool, error) {
	matched := p.match(kwASC, kwDESC)
	if p.match(kwNULLS) {
		if !p.match(kwFIRST, kwLAST) {
			return false, p.errorf("expected FIRST or LAST after NULLS")
		}
		matched = true
	}
	return matched, nil
}

// isParenthesizedGroupingSet reports whether '(' at p.cur() closes directly
// before ',' or ')' (as a parenthesized groupingSet `(e1, e2)` or `()`) rather
// than beginning a parenthesized expression with an operator continuation such
// as `ROLLUP(((<query>)) + 1)`.
func (p *Parser) isParenthesizedGroupingSet() bool {
	if p.cur().Kind != tokLParen {
		return false
	}
	closeOff := p.matchingCloseOffset(0)
	if closeOff < 0 {
		return false
	}
	after := p.peek(closeOff + 1).Kind
	return after == tokRParen || after == tokComma
}

func (p *Parser) parseWindowClause() ([]*ast.NamedWindow, error) {
	if _, err := p.expect(kwWINDOW); err != nil {
		return nil, err
	}
	// Map normalized window name -> true if defined with a concrete windowDef,
	// false if defined as a reference to another named window (`WINDOW w2 AS w1`).
	// Spark v4.0.5 AstBuilder.withWindows requires every window reference to
	// target a concrete window specification (rejecting self-references, cycles,
	// and reference chains).
	concrete := make(map[string]bool)
	var refs []string
	windows, err := parseSeq(p, func() (*ast.NamedWindow, error) {
		start, first := p.cur().Start, p.pos
		name, err := p.parseErrorCapturingIdentifier()
		if err != nil {
			return nil, err
		}
		window := &ast.NamedWindow{Name: p.nameFrom(first)}
		key := exactIdentName(name)
		if _, dup := concrete[key]; dup {
			return nil, p.errorf("repetitive window definition %q", name)
		}
		if _, err := p.expect(kwAS); err != nil {
			return nil, err
		}
		spec, ref, err := p.parseWindowSpec()
		if err != nil {
			return nil, err
		}
		concrete[key] = ref == ""
		if ref != "" {
			refs = append(refs, ref)
		}
		window.Loc, window.Spec = p.from(start), spec
		return window, nil
	})
	if err != nil {
		return nil, err
	}
	for _, ref := range refs {
		if !concrete[exactIdentName(ref)] {
			return nil, p.errorf("window reference %q does not target a concrete window specification", ref)
		}
	}
	return windows, nil
}

// parseWindowSpec parses the name of a window or (...). It returns the name as
// written, too.
func (p *Parser) parseWindowSpec() (*ast.WindowSpec, string, error) {
	spec, start, first := &ast.WindowSpec{}, p.cur().Start, p.pos
	var err error
	if !p.match(tokLParen) {
		if spec.Ref, err = p.nameOf(p.parseErrorCapturingIdentifier); err != nil {
			return nil, "", err
		}
		spec.Loc = p.from(start)
		return spec, p.toks[first].Text, nil
	}
	if p.match(tokRParen) {
		spec.Loc = p.from(start)
		return spec, "", nil
	}
	// Could be windowRef: (name) or windowDef: (CLUSTER BY ... | (PARTITION|DISTRIBUTE BY ...)? (ORDER|SORT BY ...)? windowFrame?)
	cp := p.save()
	if spec.Ref, err = p.nameOf(p.parseErrorCapturingIdentifier); err == nil && p.match(tokRParen) {
		spec.Loc = p.from(start)
		return spec, p.toks[cp.pos].Text, nil
	}
	spec.Ref = ""

	p.restore(cp)

	if p.cur().Kind == kwCLUSTER && p.peek(1).Kind == kwBY {
		p.advance()
		p.advance()
		if spec.PartitionBy, err = p.parseExpressionSeq(); err != nil {
			return nil, "", err
		}
	} else {
		if (p.cur().Kind == kwPARTITION || p.cur().Kind == kwDISTRIBUTE) && p.peek(1).Kind == kwBY {
			p.advance()
			p.advance()
			if spec.PartitionBy, err = p.parseExpressionSeq(); err != nil {
				return nil, "", err
			}
		}
		if (p.cur().Kind == kwORDER || p.cur().Kind == kwSORT) && p.peek(1).Kind == kwBY {
			p.advance()
			p.advance()
			if spec.OrderBy, err = p.parseSortItemList(); err != nil {
				return nil, "", err
			}
		}
	}
	if p.cur().Kind == kwRANGE || p.cur().Kind == kwROWS {
		if err := p.parseWindowFrame(); err != nil {
			return nil, "", err
		}
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, "", err
	}
	spec.Loc = p.from(start)
	return spec, "", nil
}

func (p *Parser) parseWindowFrame() error {
	if !p.match(kwRANGE, kwROWS) {
		return p.errorf("expected RANGE or ROWS")
	}
	if p.match(kwBETWEEN) {
		if err := p.parseFrameBound(); err != nil {
			return err
		}
		if _, err := p.expect(kwAND); err != nil {
			return err
		}
		return p.parseFrameBound()
	}
	return p.parseFrameBound()
}

func (p *Parser) parseFrameBound() error {
	if p.match(kwUNBOUNDED) {
		if !p.match(kwPRECEDING, kwFOLLOWING) {
			return p.errorf("expected PRECEDING or FOLLOWING after UNBOUNDED")
		}
		return nil
	}
	if p.cur().Kind == kwCURRENT && p.peek(1).Kind == kwROW {
		p.advance()
		p.advance()
		return nil
	}
	prevDisallow := p.disallowColumnRefs
	prevFrameBound := p.inWindowFrameBound
	p.disallowColumnRefs = true
	p.inWindowFrameBound = true
	_, err := p.parseExpression()
	p.disallowColumnRefs = prevDisallow
	p.inWindowFrameBound = prevFrameBound
	if err != nil {
		return err
	}
	if !p.match(kwPRECEDING, kwFOLLOWING) {
		return p.errorf("expected PRECEDING or FOLLOWING")
	}
	return nil
}

func (p *Parser) parseSortItemList() ([]*ast.SortItem, error) {
	return parseSeq(p, p.parseSortItem)
}

func (p *Parser) parseSortItem() (*ast.SortItem, error) {
	start := p.cur().Start
	key, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.matchSortDirection(); err != nil {
		return nil, err
	}
	return &ast.SortItem{Loc: p.from(start), Expr: key}, nil
}

// parseQueryOrganization parses what orders and limits the rows of a query. The
// result is nil where none of it is there.
func (p *Parser) parseQueryOrganization(inPipe bool, recordOutermost bool) (*ast.Tail, error) {
	tail, start, first := &ast.Tail{}, p.cur().Start, p.pos
	hasOrder := false
	hasCluster := false
	hasDistributeOrSort := false
	var err error
	if p.cur().Kind == kwORDER && p.peek(1).Kind == kwBY {
		hasOrder = true
		p.advance()
		p.advance()
		if tail.OrderBy, err = p.parseSortItemList(); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwCLUSTER && p.peek(1).Kind == kwBY {
		if hasOrder {
			return nil, p.errorf("CLUSTER BY cannot be combined with ORDER BY")
		}
		hasCluster = true
		p.advance()
		p.advance()
		if tail.DistributeBy, err = p.parseExpressionSeq(); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwDISTRIBUTE && p.peek(1).Kind == kwBY {
		if hasOrder || hasCluster {
			return nil, p.errorf("DISTRIBUTE BY cannot be combined with ORDER BY or CLUSTER BY")
		}
		hasDistributeOrSort = true
		p.advance()
		p.advance()
		if tail.DistributeBy, err = p.parseExpressionSeq(); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwSORT && p.peek(1).Kind == kwBY {
		if hasOrder || hasCluster {
			return nil, p.errorf("SORT BY cannot be combined with ORDER BY or CLUSTER BY")
		}
		hasDistributeOrSort = true
		p.advance()
		p.advance()
		if tail.OrderBy, err = p.parseSortItemList(); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwWINDOW {
		if inPipe {
			return nil, p.errorf("WINDOW clause is not supported directly after pipe operator")
		}
		if tail.Windows, err = p.parseWindowClause(); err != nil {
			return nil, err
		}
	}
	hasOrdering := hasOrder || hasCluster || hasDistributeOrSort
	if p.match(kwLIMIT) {
		if inPipe && hasOrdering {
			return nil, p.errorf("cannot combine ORDER/CLUSTER/DISTRIBUTE/SORT BY with LIMIT in the same pipe operator")
		}
		limStart, limPos := p.cur().Start, p.pos
		if p.isStandaloneLimitAll() {
			tok := p.advance()
			if recordOutermost {
				p.limitLoc = ast.Loc{Start: tok.Start, End: tok.End}
				p.limitAll = true
			}
		} else {
			if tail.Limit, err = p.parseExpression(); err != nil {
				return nil, err
			}
			p.condition(limPos)
			if recordOutermost {
				p.limitLoc = p.from(limStart)
				p.limitAll = false
			}
		}
	}
	if p.cur().Kind == kwOFFSET {
		offTok := p.advance()
		if inPipe && hasOrdering {
			return nil, p.errorf("cannot combine ORDER/CLUSTER/DISTRIBUTE/SORT BY with OFFSET in the same pipe operator")
		}
		offPos := p.pos
		if tail.Offset, err = p.parseExpression(); err != nil {
			return nil, err
		}
		p.condition(offPos)
		if recordOutermost {
			p.offsetLoc = ast.Loc{Start: offTok.Start, End: offTok.End}
		}
	}
	if p.pos == first {
		return nil, nil
	}
	tail.Loc = p.from(start)
	return tail, nil
}

// isStandaloneLimitAll reports whether `ALL` after `LIMIT` is the standalone
// `LIMIT ALL` form rather than the start of an expression (such as `all + 1`,
// `all.x`, or `all(1)`).
func (p *Parser) isStandaloneLimitAll() bool {
	if p.cur().Kind != kwALL {
		return false
	}
	switch p.peek(1).Kind {
	case tokEOF, tokSemicolon, tokRParen, tokComma, tokOperatorPipe,
		kwOFFSET, kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS,
		kwINSERT, kwEND, kwELSE, kwELSEIF, kwWHEN, kwTHEN:
		return true
	}
	return false
}
