package parser

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bytebase/omni/databricks/ast"
)

func (p *Parser) parseExpression() (ast.Expr, error) {
	return p.parseBooleanExpression()
}

// parseSeq parses item (COMMA item)*.
func parseSeq[T any](p *Parser, item func() (T, error)) ([]T, error) {
	var items []T
	for {
		it, err := item()
		if err != nil {
			return nil, err
		}
		items = append(items, it)
		if !p.match(tokComma) {
			return items, nil
		}
	}
}

// from is the range of what the parser has read from the offset start on.
func (p *Parser) from(start int) ast.Loc {
	return ast.Loc{Start: start, End: p.prevEnd()}
}

func (p *Parser) operation(start int, op string, args ...ast.Expr) *ast.Operation {
	return &ast.Operation{Loc: p.from(start), Op: op, Args: args}
}

func (p *Parser) parseExpressionSeq() ([]ast.Expr, error) {
	return parseSeq(p, p.parseExpression)
}

// parseNamedExpression parses:
//
//	namedExpression : expression (AS? (errorCapturingIdentifier | identifierList))? ;
func (p *Parser) parseNamedExpression() (*ast.NamedExpr, error) {
	start := p.cur().Start
	e, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	return p.parseOptionalNamedExprAlias(start, e)
}

// parseOptionalNamedExprAlias parses the names of e, which starts at start, if
// it has any.
func (p *Parser) parseOptionalNamedExprAlias(start int, e ast.Expr) (*ast.NamedExpr, error) {
	named := &ast.NamedExpr{Expr: e}
	var err error
	switch {
	case p.cur().Kind == kwAS && p.isAsImplicitExprAlias():
		// In Spark default mode, `AS` is non-reserved, so `SELECT 1 AS`,
		// `SELECT a AS FROM t`, and `SELECT 1 AS LIMIT 1` use `AS` itself as
		// an implicit alias when a delimiter or actual clause immediately
		// follows, while `SELECT 1 AS limit` and `SELECT 1 AS where FROM t`
		// use the keyword as an explicit alias.
		named.Alias = p.advanceName().Text
	case p.match(kwAS):
		if p.cur().Kind == tokLParen {
			named.Aliases, err = p.parseIdentifierList()
		} else {
			named.Alias, err = p.nameOf(p.parseErrorCapturingIdentifier)
		}
	case p.cur().Kind == tokLParen:
		cp := p.save()
		names, listErr := p.parseIdentifierList()
		if listErr != nil {
			p.restore(cp)
		}
		named.Aliases = names
	case p.canBeImplicitExprAlias():
		named.Alias, err = p.nameOf(p.parseErrorCapturingIdentifier)
	}
	if err != nil {
		return nil, err
	}
	named.Loc = p.from(start)
	return named, nil
}

// parseItemAlias is parseOptionalNamedExprAlias for a field of a row or a
// struct, which is e itself without a name. It reports whether there is one.
func (p *Parser) parseItemAlias(start int, e ast.Expr) (ast.Expr, bool, error) {
	before := p.pos
	named, err := p.parseOptionalNamedExprAlias(start, e)
	if err != nil {
		return nil, false, err
	}
	if p.pos == before {
		return e, false, nil
	}
	return named, true, nil
}

// parseRowItem parses a field of a row.
func (p *Parser) parseRowItem() (ast.Expr, error) {
	start := p.cur().Start
	e, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	e, _, err = p.parseItemAlias(start, e)
	return e, err
}

func (p *Parser) isAsImplicitExprAlias() bool {
	next := p.peek(1).Kind
	switch next {
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokOperatorPipe:
		return true
	case kwFROM:
		return p.isFromQueryAt(1)
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return p.peek(2).Kind == kwBY
	case kwWINDOW:
		return p.peek(2).Kind.isIdentifier() && p.peek(3).Kind == kwAS
	case kwWHERE, kwHAVING, kwLIMIT, kwOFFSET:
		after := p.peek(2).Kind
		return after != tokEOF && after != tokSemicolon && after != tokComma &&
			after != tokRParen && after != tokOperatorPipe &&
			!p.isClauseStartAt(2) && !isExprContinuationOp(after)
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		switch p.peek(2).Kind {
		case kwALL, kwDISTINCT, kwSELECT, kwFROM, kwTABLE, kwVALUES, kwMAP, kwREDUCE, tokLParen:
			return true
		}
		return false
	}
	return false
}

// canBeImplicitExprAlias checks whether the current token can serve as an
// implicit (no AS) column alias after an expression, without stealing a
// keyword that introduces a following SQL clause.
func (p *Parser) canBeImplicitExprAlias() bool {
	k := p.cur().Kind
	if !k.isIdentifier() {
		return false
	}
	if k == tokIdent || k == tokBackquoted {
		return !p.atQualifyClause(0)
	}
	// If the next token ends the current expression list / statement / paren / pipe,
	// a non-reserved keyword can safely be an implicit alias (e.g. SELECT a FROM,
	// SELECT a ALL, SELECT x asc, SELECT x rows, SELECT x limit |> SELECT *).
	next := p.peek(1).Kind
	if next == tokEOF || next == tokSemicolon || next == tokComma || next == tokRParen || next == tokOperatorPipe {
		switch k {
		case kwEND:
			return p.openCasesAtCurrentParenDepth() == 0
		case kwELSEIF, kwTHEN, kwDO:
			return false
		}
		return true
	}
	// Never treat CASE/control-flow terminators as implicit aliases.
	switch k {
	case kwEND, kwELSE, kwELSEIF, kwTHEN, kwWHEN, kwUNTIL, kwDO, kwAS:
		return false
	}
	// Clauses that require a specific second keyword can serve as implicit aliases
	// whenever that second keyword does not follow.
	switch k {
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return next != kwBY
	case kwGROUPING:
		return !(next == kwSETS && p.peek(2).Kind == tokLParen)
	case kwWINDOW:
		return !(next.isIdentifier() && p.peek(2).Kind == kwAS)
	case kwWITH:
		return next != kwROLLUP && next != kwCUBE
	case kwLATERAL:
		return next != kwVIEW
	case kwLIMIT, kwOFFSET, kwWHERE, kwHAVING, kwFROM:
		if next == kwFROM {
			return p.isFromQueryAt(1)
		}
		if (next == kwORDER || next == kwGROUP || next == kwCLUSTER || next == kwDISTRIBUTE || next == kwSORT) && p.peek(2).Kind == kwBY {
			return true
		}
		if next == kwWINDOW && p.peek(2).Kind.isIdentifier() && p.peek(3).Kind == kwAS {
			return true
		}
		if next == kwWITH && (p.peek(2).Kind == kwROLLUP || p.peek(2).Kind == kwCUBE) {
			return true
		}
		if next == kwGROUPING && p.peek(2).Kind == kwSETS && p.peek(3).Kind == tokLParen {
			return true
		}
		if next == kwLATERAL && p.peek(2).Kind == kwVIEW {
			return true
		}
		if next == kwLIMIT || next == kwOFFSET || next == kwWHERE || next == kwHAVING {
			after := p.peek(2).Kind
			if !p.isClauseStartAt(2) && !isExprContinuationOp(after) {
				return true
			}
		}
		if p.atQualifyClause(1) {
			return true
		}
		return false
	}
	// Allow a non-reserved keyword as implicit column alias right before a FROM
	// clause (e.g. `SELECT a IS FROM a`, `SELECT x pivot FROM t`, `SELECT x join FROM t`),
	// except set-operator keywords which can precede a `FROM ...` query term.
	if next == kwFROM && p.isFromQueryAt(1) {
		switch k {
		case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
			return false
		}
		return true
	}
	switch k {
	case kwOVER, kwFILTER, kwWITHIN, kwIGNORE, kwRESPECT,
		kwASC, kwDESC, kwNULLS, kwFIRST, kwLAST, kwROWS, kwRANGE, kwPRECEDING, kwFOLLOWING:
		switch next {
		case kwWHERE, kwGROUP, kwHAVING, kwWINDOW,
			kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT, kwLIMIT, kwOFFSET,
			kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS, kwLATERAL, kwFOR:
			return true
		case tokIdent:
			if p.atQualifyClause(1) {
				return true
			}
		}
		return false
	}
	// Otherwise disallow clause-introducing keywords as implicit aliases.
	switch k {
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS,
		kwPIVOT, kwUNPIVOT, kwJOIN, kwINNER, kwLEFT, kwRIGHT, kwFULL,
		kwCROSS, kwNATURAL, kwSEMI, kwANTI, kwON, kwUSING, kwINTO, kwSET, kwVALUES,
		kwSELECT, kwINSERT, kwFOR,
		kwBY, kwIN, kwIS, kwAND, kwOR, kwNOT, kwBETWEEN, kwLIKE,
		kwILIKE, kwRLIKE, kwESCAPE,
		kwRECORDWRITER, kwRECORDREADER, kwROW, kwPLACING, kwRETURNS, kwRETURN:
		return false
	}
	return true
}

func isExprContinuationOp(k TokenKind) bool {
	switch k {
	case tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokPlus, tokMinus, tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
		tokArrow, tokFatArrow:
		return true
	}
	return false
}

func (p *Parser) parseNamedExpressionSeq() ([]*ast.NamedExpr, error) {
	return parseSeq(p, p.parseNamedExpression)
}

func (p *Parser) parseFunctionArgument() (ast.Expr, error) {
	e, _, err := p.parseFunctionArgumentWithKind()
	return e, err
}

// parseFunctionArgumentWithKind parses a functionArgument and reports whether
// it is a plain valueExpression (not a named argument, logical NOT/AND/OR,
// EXISTS, or predicated expression). SQL-specific forms like POSITION(a IN b),
// SUBSTRING(s FROM pos [FOR len]), TRIM(c FROM s), and OVERLAY(s PLACING r ...)
// require valueExpression operands in SqlBaseParser.g4.
func (p *Parser) parseFunctionArgumentWithKind() (ast.Expr, bool, error) {
	if p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow {
		name := p.advanceName()
		p.advance()
		e, err := p.parseNamedArg(name)
		return e, false, err
	}
	return p.parseBooleanExpressionWithKind()
}

// parseNamedArg parses the value of the argument name =>.
func (p *Parser) parseNamedArg(name Token) (ast.Expr, error) {
	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	return &ast.NamedArg{Loc: p.from(name.Start), Name: unquoteIdentPart(name.Text), Value: value}, nil
}

// booleanExpression precedence: OR < AND < NOT/! < EXISTS / predicated.
func (p *Parser) parseBooleanExpression() (ast.Expr, error) {
	e, _, err := p.parseBooleanExpressionWithKind()
	return e, err
}

func (p *Parser) parseBooleanExpressionWithKind() (ast.Expr, bool, error) {
	return p.parseOrExpressionWithKind()
}

func (p *Parser) parseOrExpressionWithKind() (ast.Expr, bool, error) {
	start := p.cur().Start
	e, isVal, err := p.parseAndExpressionWithKind()
	if err != nil {
		return nil, false, err
	}
	e, isVal = p.parseOrTailWithKind(start, e, isVal)
	return e, isVal, nil
}

func (p *Parser) parseOrTailWithKind(start int, left ast.Expr, isVal bool) (ast.Expr, bool) {
	for p.cur().Kind == kwOR {
		cp := p.save()
		p.advance()
		right, _, err := p.parseAndExpressionWithKind()
		if err != nil {
			p.restore(cp)
			break
		}
		left, isVal = p.operation(start, "OR", left, right), false
	}
	return left, isVal
}

func (p *Parser) parseAndExpressionWithKind() (ast.Expr, bool, error) {
	start := p.cur().Start
	e, isVal, err := p.parseNotExpressionWithKind()
	if err != nil {
		return nil, false, err
	}
	e, isVal = p.parseAndTailWithKind(start, e, isVal)
	return e, isVal, nil
}

func (p *Parser) parseAndTailWithKind(start int, left ast.Expr, isVal bool) (ast.Expr, bool) {
	for p.cur().Kind == kwAND {
		cp := p.save()
		p.advance()
		right, _, err := p.parseNotExpressionWithKind()
		if err != nil {
			p.restore(cp)
			break
		}
		left, isVal = p.operation(start, "AND", left, right), false
	}
	return left, isVal
}

func (p *Parser) parseNotExpressionWithKind() (ast.Expr, bool, error) {
	var nots []int // where each NOT starts
	for p.cur().Kind == kwNOT || p.cur().Kind == tokBang {
		if p.cur().Kind == kwNOT && p.isNotIdentifierContinuation() {
			// NOT is in Spark's nonReserved list, so `not` followed by a clause
			// boundary, postfix operator (`.`, `[`, `::`, `COLLATE`), or
			// non-unary binary/predicate operator is an identifier expression
			// rather than unary NOT.
			break
		}
		if p.depth+len(nots)+1 > maxNestingDepth {
			return nil, false, p.errorf("maximum nesting depth exceeded")
		}
		nots = append(nots, p.advance().Start)
	}
	e, isVal, err := p.parsePredicated()
	if err != nil {
		return nil, false, err
	}
	for _, start := range slices.Backward(nots) {
		e = p.operation(start, "NOT", e)
	}
	return e, isVal && len(nots) == 0, nil
}

// parsePredicated parses EXISTS (query), or a value and its predicate. It
// reports whether there is no more than the value.
func (p *Parser) parsePredicated() (ast.Expr, bool, error) {
	start := p.cur().Start
	if p.cur().Kind == kwEXISTS && p.peek(1).Kind == tokLParen {
		cp := p.save()
		p.advance()
		paren := p.advance().Start
		if p.startsWithCompleteParenQuery() {
			sub, err := p.parseSubqueryAfter(paren)
			if err != nil {
				return nil, false, err
			}
			return p.operation(start, "EXISTS", sub), false, nil
		}
		p.restore(cp)
	}
	e, err := p.parseValueExpression()
	if err != nil {
		return nil, false, err
	}
	beforePred := p.pos
	e, err = p.parseOptionalPredicate(start, e)
	return e, p.pos == beforePred, err
}

// parseSubqueryAfter parses the rest of (query), whose parenthesis is at start.
func (p *Parser) parseSubqueryAfter(start int) (*ast.Subquery, error) {
	q, err := p.parseQuery()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return &ast.Subquery{Loc: p.from(start), Query: q}, nil
}

func (p *Parser) isNotIdentifierContinuation() bool {
	next := p.peek(1).Kind
	switch next {
	case tokAsterisk:
		return !p.isClauseStartAt(2) // NOT * negates the star
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokRBracket, tokOperatorPipe,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast,
		tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
		tokArrow, tokFatArrow:
		return true
	case tokLParen:
		return p.peek(2).Kind == tokRParen
	case kwLATERAL:
		return p.peek(2).Kind == kwVIEW
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return p.peek(2).Kind == kwBY
	case kwWINDOW:
		return p.peek(2).Kind.isIdentifier() && p.peek(3).Kind == kwAS
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		switch p.peek(2).Kind {
		case kwALL, kwDISTINCT, kwSELECT, kwTABLE, kwVALUES, kwMAP, kwREDUCE, tokLParen:
			return true
		}
		return false
	case kwUSING:
		after := p.peek(2).Kind
		return after == tokLParen || after == tokString || after == tokDoubleQuoted
	case kwNULLS:
		after := p.peek(2).Kind
		return after == kwFIRST || after == kwLAST
	case kwASC, kwDESC:
		after := p.peek(2).Kind
		return after == tokEOF || after == tokSemicolon || after == tokComma || after == tokRParen ||
			after == tokOperatorPipe || after == kwNULLS || after == kwROWS || after == kwRANGE ||
			after == kwLIMIT || after == kwOFFSET
	case kwROWS, kwRANGE:
		after := p.peek(2).Kind
		if after == kwBETWEEN || after == kwUNBOUNDED || (after == kwCURRENT && p.peek(3).Kind == kwROW) {
			return true
		}
		return p.hasKeywordAtDepthZero(2, kwPRECEDING) || p.hasKeywordAtDepthZero(2, kwFOLLOWING)
	case kwEND:
		return p.openCasesAtCurrentParenDepth() > 0
	case kwAS:
		after := p.peek(2).Kind
		if after == tokLParen {
			return true
		}
		if !after.isIdentifier() {
			return false
		}
		return !isNotOperandClauseEnd(after)
	case kwFROM, kwWHERE, kwHAVING, kwLIMIT, kwOFFSET, kwTHEN, kwELSE, kwWHEN, kwON, kwINTO, kwFOR:
		return !isNotOperandFollow(p.peek(2).Kind)
	case kwCOLLATE:
		// `not COLLATE utf8_binary` is a postfix COLLATE on column `not`,
		// whereas `NOT collate FROM t` negates a column named `collate`.
		after := p.peek(2).Kind
		return after == tokIdent || after == tokBackquoted
	}
	return false
}

func isNotOperandClauseEnd(k TokenKind) bool {
	switch k {
	case kwFROM, kwWHERE, kwGROUP, kwHAVING, kwWINDOW, kwORDER, kwCLUSTER,
		kwDISTRIBUTE, kwSORT, kwLIMIT, kwOFFSET, kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS,
		kwTHEN, kwELSE, kwEND, kwWHEN, kwON, kwUSING, kwINTO:
		return true
	}
	return false
}

func isNotOperandFollow(k TokenKind) bool {
	if isNotOperandClauseEnd(k) {
		return true
	}
	switch k {
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokRBracket, tokOperatorPipe,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
		tokArrow, tokFatArrow:
		return true
	}
	return false
}

// parseOptionalPredicate parses the predicate on left, which starts at start.
// It returns left where there is none.
func (p *Parser) parseOptionalPredicate(start int, left ast.Expr) (ast.Expr, error) {
	// IS [NOT] (NULL | TRUE | FALSE | UNKNOWN | DISTINCT FROM valueExpression)
	// Spark v4.0.5 discontinues `!` in place of NOT here (SYNTAX_DISCONTINUED.BANG_EQUALS_NOT).
	if p.cur().Kind == kwIS {
		cp := p.save()
		p.advance()
		op := "IS "
		if p.match(kwNOT) {
			op += "NOT "
		}
		word := strings.ToUpper(p.cur().Text)
		if p.match(kwNULL, kwTRUE, kwFALSE, kwUNKNOWN) {
			return p.operation(start, op+word, left), nil
		}
		if p.match(kwDISTINCT) {
			if _, err := p.expect(kwFROM); err != nil {
				return nil, err
			}
			right, err := p.parseValueExpression()
			if err != nil {
				return nil, err
			}
			return p.operation(start, op+"DISTINCT FROM", left, right), nil
		}
		p.stoppedBy(newParseError(p.cur(), "expected NULL, TRUE, FALSE, UNKNOWN or DISTINCT FROM after IS, got %q", p.cur().Text))
		p.restore(cp)
		return left, nil
	}

	// [NOT] (BETWEEN | IN | RLIKE | LIKE | ILIKE)
	// Spark v4.0.5 discontinues `!` in place of NOT here (SYNTAX_DISCONTINUED.BANG_EQUALS_NOT).
	cp := p.save()
	hasNot := p.match(kwNOT)
	op := strings.ToUpper(p.cur().Text)
	if hasNot {
		op = "NOT " + op
	}
	switch p.cur().Kind {
	case kwBETWEEN:
		p.advance()
		low, err := p.parseValueExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(kwAND); err != nil {
			return nil, err
		}
		high, err := p.parseValueExpression()
		if err != nil {
			return nil, err
		}
		return p.operation(start, op, left, low, high), nil

	case kwIN:
		if p.peek(1).Kind != tokLParen {
			p.stoppedBy(newParseError(p.peek(1), "expected '(' after IN, got %q", p.peek(1).Text))
			if hasNot {
				p.restore(cp)
			}
			return left, nil
		}
		p.advance()
		paren := p.advance().Start
		// Could be IN (query) or IN (expression (, expression)*)
		if p.startsWithCompleteParenQuery() {
			sub, err := p.parseSubqueryAfter(paren)
			if err != nil {
				return nil, err
			}
			return p.operation(start, op, left, sub), nil
		}
		list, err := p.parseExpressionSeq()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
		return p.operation(start, op, append([]ast.Expr{left}, list...)...), nil

	case kwRLIKE, kwLIKE, kwILIKE:
		isRegexp := p.advance().Kind == kwRLIKE
		if !isRegexp && (p.cur().Kind == kwANY || p.cur().Kind == kwSOME || p.cur().Kind == kwALL) && p.peek(1).Kind == tokLParen {
			op += " " + strings.ToUpper(p.advance().Text)
			p.advance()
			if p.cur().Kind == tokRParen {
				return nil, p.errorf("expected at least one pattern inside LIKE ANY/SOME/ALL (...)")
			}
			patterns, err := p.parseExpressionSeq()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(tokRParen); err != nil {
				return nil, err
			}
			return p.operation(start, op, append([]ast.Expr{left}, patterns...)...), nil
		}
		pattern, err := p.parseValueExpression()
		if err != nil {
			if !hasNot {
				p.restore(cp)
				return left, nil
			}
			return nil, err
		}
		if !isRegexp && p.cur().Kind == kwESCAPE && p.isStringLitAt(1) {
			p.advance()
			tok := p.advance()
			decoded := unquoteStringLit(tok.Text)
			r, size := utf8.DecodeRuneInString(decoded)
			if size == 0 || size != len(decoded) || r > 0xFFFF {
				return nil, p.errorf("LIKE/ILIKE ESCAPE string %s must be a single UTF-16 character", tok.Text)
			}
			return p.operation(start, op, left, pattern, &ast.Literal{Loc: p.from(tok.Start)}), nil
		}
		return p.operation(start, op, left, pattern), nil
	}

	if hasNot {
		p.restore(cp)
	}
	return left, nil
}

// valueExpression precedence (lowest to highest, matching SqlBaseParser.g4):
// comparison < | < ^ < & < shift (<< >> >>>) < + - || < * / % DIV < unary (+ - ~) < primary
func (p *Parser) parseValueExpression() (ast.Expr, error) {
	return p.parseComparisonExpression()
}

// parseBinary parses operands with any of the operators between them, which
// group from the left.
func (p *Parser) parseBinary(operand func() (ast.Expr, error), operators ...TokenKind) (ast.Expr, error) {
	start := p.cur().Start
	left, err := operand()
	if err != nil {
		return nil, err
	}
	for slices.Contains(operators, p.cur().Kind) {
		op := strings.ToUpper(p.advance().Text)
		right, err := operand()
		if err != nil {
			return nil, err
		}
		left = p.operation(start, op, left, right)
	}
	return left, nil
}

var comparisonOps = []TokenKind{tokEq, tokNeq, tokNeqBang, tokLT, tokLTE, tokGT, tokGTE, tokNullSafeEq}

func (p *Parser) parseComparisonExpression() (ast.Expr, error) {
	return p.parseBinary(p.parseBitOrExpression, comparisonOps...)
}

func (p *Parser) parseBitOrExpression() (ast.Expr, error) {
	return p.parseBinary(p.parseBitXorExpression, tokPipe)
}

func (p *Parser) parseBitXorExpression() (ast.Expr, error) {
	return p.parseBinary(p.parseBitAndExpression, tokHat)
}

func (p *Parser) parseBitAndExpression() (ast.Expr, error) {
	return p.parseBinary(p.parseShiftExpression, tokAmpersand)
}

func (p *Parser) parseShiftExpression() (ast.Expr, error) {
	return p.parseBinary(p.parseAddExpression, tokShiftLeft, tokShiftRight, tokShiftRightU)
}

func (p *Parser) parseAddExpression() (ast.Expr, error) {
	return p.parseBinary(p.parseMulExpression, tokPlus, tokMinus, tokConcatPipe)
}

func (p *Parser) parseMulExpression() (ast.Expr, error) {
	return p.parseBinary(p.parseUnaryExpression, tokAsterisk, tokSlash, tokPercent, kwDIV)
}

func (p *Parser) parseUnaryExpression() (ast.Expr, error) {
	var signs []Token
	for p.cur().Kind == tokMinus || p.cur().Kind == tokPlus || p.cur().Kind == tokTilde {
		if p.depth+len(signs)+1 > maxNestingDepth {
			p.advance()
			return nil, p.errorf("maximum nesting depth exceeded")
		}
		signs = append(signs, p.advance())
	}
	e, err := p.parsePrimaryExpressionNeg(len(signs) > 0 && signs[len(signs)-1].Kind == tokMinus)
	if err != nil {
		return nil, err
	}
	for _, sign := range slices.Backward(signs) {
		e = p.operation(sign.Start, sign.Text, e)
	}
	return e, nil
}

// parsePrimaryExpression parses Spark's primaryExpression + postfix operators
// (COLLATE, :: dataType, [index], .field).
func (p *Parser) parsePrimaryExpression() (ast.Expr, error) {
	return p.parsePrimaryExpressionNeg(false)
}

func (p *Parser) parsePrimaryExpressionNeg(negated bool) (ast.Expr, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()

	start := p.cur().Start
	// name is e while e is a name that .name continues.
	e, name, err := p.parsePrimaryAtom(negated)
	if err != nil {
		return nil, err
	}

	// Postfix loop: COLLATE, :: dataType, [index], .field (or .* [EXCEPT (...)] on qualified identifiers).
	for {
		switch p.cur().Kind {
		case kwCOLLATE:
			if !p.peek(1).Kind.isIdentifier() {
				return e, nil
			}
			if err := p.parseCollateClause(false); err != nil {
				return nil, err
			}
			e, name = p.operation(start, "COLLATE", e), nil
		case tokDoubleColon, tokTryCast:
			try := p.advance().Kind == tokTryCast
			typ, err := p.parseTypeText()
			if err != nil {
				return nil, err
			}
			e, name = &ast.Cast{Loc: p.from(start), Expr: e, Type: typ, Try: try}, nil
		case tokColon:
			last, err := p.parseColonPath()
			if err != nil {
				return nil, err
			}
			e, name = &ast.Path{Loc: p.from(start), Expr: e, Name: last}, nil
			// A subscript that is no part of the path may not be a name:
			// v:a[b] is refused where v:a[b + 1] is not.
			if p.cur().Kind == tokLBracket && p.peek(2).Kind == tokRBracket && (p.peek(1).Kind.isIdentifier() || p.peek(1).Kind == kwNULL || p.peek(1).Kind == kwTRUE || p.peek(1).Kind == kwFALSE) {
				return nil, p.errorf("the subscript of a path must be a literal, got %q", p.peek(1).Text)
			}
		case tokLBracket:
			p.advance()
			index, err := p.parseValueExpression()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(tokRBracket); err != nil {
				return nil, err
			}
			e, name = &ast.Field{Loc: p.from(start), Expr: e, Index: index}, nil
		case tokDot:
			p.advance()
			if p.cur().Kind == tokAsterisk {
				if name == nil {
					return nil, p.errorf("qualified star '.*' is only allowed on a qualified identifier")
				}
				star, err := p.parseStar(start, name.Parts)
				if err != nil {
					return nil, err
				}
				e, name = star, nil
				continue
			}
			field, err := p.partOf(p.parseIdentifier)
			if err != nil {
				return nil, err
			}
			if name == nil {
				e = &ast.Field{Loc: p.from(start), Expr: e, Name: field}
				continue
			}
			name.Loc = p.from(start)
			if name.Parts != nil {
				name.Parts = append(name.Parts, field)
			}
			if field == "" {
				name.Parts = nil
			}
		default:
			return e, nil
		}
	}
}

// parseTypeText parses a data type and returns it as written.
func (p *Parser) parseTypeText() (string, error) {
	start := p.cur().Start
	if err := p.parseDataType(); err != nil {
		return "", err
	}
	return p.src[start:p.prevEnd()], nil
}

// parseColonPath parses the JSON path after `:` in expr:path
// (sql-ref-json-path-expression): fields, and brackets that hold an integer,
// a string or `*`, never another expression. It returns the last field, empty
// where a bracket follows it.
func (p *Parser) parseColonPath() (string, error) {
	if _, err := p.expect(tokColon); err != nil {
		return "", err
	}
	last := ""
	for first := true; ; first = false {
		var err error
		switch {
		case p.cur().Kind == tokLBracket:
			cp := p.save()
			p.advance()
			literal := p.match(tokAsterisk, tokInt) || p.matchParameterMarker()
			if !literal && p.isStringLit() {
				key := p.advance().Text
				if quote := key[:1]; len(key) == 2 || strings.EqualFold(quote, "r") || strings.Contains(key, `\`+quote) {
					return "", p.errorf("a key of a JSON path is not empty, raw or with its quote in it, got %s", key)
				}
				if p.isStringLit() {
					return "", p.errorf("a key of a JSON path is one string")
				}
				literal = true
			}
			if !literal || !p.match(tokRBracket) {
				if first {
					return "", p.errorf("expected an index or a key, got %q", p.cur().Text)
				}
				// An ordinary subscript of the value the path reads.
				p.restore(cp)
				return last, nil
			}
			last = ""
		case first:
			last, err = p.partOf(p.parseIdentifier)
		case p.cur().Kind == tokColon && p.peek(1).Kind == tokLBracket:
			p.advance()
		case p.match(tokDot, tokColon):
			last, err = p.partOf(p.parseIdentifier)
		default:
			return last, nil
		}
		if err != nil {
			return "", err
		}
	}
}

// parseStar parses * [EXCEPT (...)] after the qualifier at start.
func (p *Parser) parseStar(start int, qualifier []string) (*ast.Star, error) {
	if _, err := p.expect(tokAsterisk); err != nil {
		return nil, err
	}
	star := &ast.Star{Qualifier: qualifier}
	if p.cur().Kind == kwEXCEPT && p.peek(1).Kind == tokLParen {
		var err error
		if star.Except, err = p.parseExceptClause(); err != nil {
			return nil, err
		}
	}
	star.Loc = p.from(start)
	return star, nil
}

func (p *Parser) parseExceptClause() ([]*ast.ColumnRef, error) {
	if _, err := p.expect(kwEXCEPT); err != nil {
		return nil, err
	}
	return p.parseMultipartIdentifierParenList()
}

// parsePrimaryAtom parses a primaryExpression without its postfix operators. A
// name that a dot continues is returned as the second value, too.
func (p *Parser) parsePrimaryAtom(negated bool) (ast.Expr, *ast.ColumnRef, error) {
	k, start := p.cur().Kind, p.cur().Start

	// Lambda: identifier -> expression
	if k.isIdentifier() && p.peek(1).Kind == tokArrow {
		if p.inWindowFrameBound {
			return nil, nil, p.errorf("lambda expressions are not allowed in window frame bounds")
		}
		param := unquoteIdentPart(p.advanceName().Text)
		p.advance()
		e, err := p.parseLambdaBody(start, param)
		return e, nil, err
	}

	// Parenthesized forms:
	// - (ident, ident+) -> expression   (multi-param lambda)
	// - (query)                         (subquery expression)
	// - (namedExpr, namedExpr+)         (row constructor)
	// - (expression)                    (parenthesized expression)
	if k == tokLParen {
		e, err := p.parseParenthesizedPrimary()
		return e, nil, err
	}

	// Star: * [EXCEPT (...)]
	if k == tokAsterisk {
		if p.inWindowFrameBound {
			return nil, nil, p.errorf("star expression is not allowed in window frame bounds")
		}
		star, err := p.parseStar(start, nil)
		if err != nil {
			return nil, nil, err
		}
		return star, nil, nil
	}

	// CASE ... END (searched or simple) vs ordinary function call CASE(...) or column `case`.
	if k == kwCASE {
		isCase, isCall := false, false
		if p.peek(1).Kind == kwWHEN && (p.openCasesAtCurrentParenDepth() == 0 || p.hasCaseWhenAndEndAhead()) {
			isCase = true
		} else if p.peek(1).Kind == tokLParen {
			isCall = true
			// O(1) fast check: if the matching ')' is absent or immediately
			// followed by a delimiter/EOF, `CASE(...)` cannot be `CASE (x) WHEN ... END`.
			if closeOff := p.matchingCloseOffset(1); closeOff > 0 {
				switch p.peek(closeOff + 1).Kind {
				case tokEOF, tokSemicolon, tokRParen, tokRBracket, tokComma, tokOperatorPipe:
				default:
					isCase = p.hasCaseWhenAndEndAhead()
				}
			}
		} else {
			isCase = !p.isCaseColumnReference() && p.hasCaseWhenAndEndAhead()
		}
		if isCase {
			e, err := p.parseCaseExpression()
			return e, nil, err
		}
		if isCall {
			e, err := p.parseCaseOrCaseFuncCall()
			return e, nil, err
		}
	}

	// Special keyword expressions that take parentheses.
	if p.peek(1).Kind == tokLParen && isSpecialKeywordCall(k) {
		if p.inWindowFrameBound && k != kwCAST && k != kwTRY_CAST {
			return nil, nil, p.errorf("function %q is not allowed in window frame bounds", p.cur().Text)
		}
		e, err := p.parseSpecialKeywordCall(k)
		return e, nil, err
	}

	if k == tokIdent && p.peek(1).Kind == tokLParen && jsonFunctions[strings.ToUpper(p.cur().Text)] {
		e, err := p.parseJSONCall()
		return e, nil, err
	}

	// Function call: functionName (...) [WITHIN GROUP (...)] [FILTER (WHERE ...)] [(IGNORE|RESPECT) NULLS] [OVER windowSpec]
	if p.canStartFunctionCall() {
		if p.inWindowFrameBound {
			return nil, nil, p.errorf("function calls are not allowed in window frame bounds")
		}
		cp := p.save()
		if e, err := p.parseFunctionCall(); err == nil {
			return e, nil, nil
		}
		p.restore(cp)
		if p.matchLiteralIdentifierClause() {
			ref := &ast.ColumnRef{Loc: p.from(start), Parts: p.literalName(cp.pos, p.pos)}
			return ref, ref, nil // IDENTIFIER('a').b
		}
	}

	// Constants (NULL, ?, :ident, INTERVAL ..., literalType '...', number, TRUE/FALSE, stringLit+).
	// In Spark default mode, TRUE/FALSE/NULL followed by '.' are qualified
	// identifiers (e.g. `SELECT FALSE.*`, `SELECT TRUE.x`), not constants.
	// Bare `INTERVAL` without a following numeric/string/signed literal (e.g.
	// `SELECT INTERVAL`, `SELECT INTERVAL zzz`, `SELECT INTERVAL NANOSECOND`)
	// falls back to a column reference, while malformed interval literals
	// (e.g. `INTERVAL 'abc' DAY`) fail immediately.
	if p.canStartConstant() && !((k == kwTRUE || k == kwFALSE || k == kwNULL) && p.peek(1).Kind == tokDot) {
		cp := p.save()
		next, afterNext := p.peek(1).Kind, p.peek(2).Kind
		err := p.parseConstantWithNeg(negated)
		if err == nil {
			return &ast.Literal{Loc: p.from(start)}, nil, nil
		}
		isLitTok := func(tk TokenKind) bool {
			return tk == tokString || tk == tokDoubleQuoted || tk == tokInt || tk == tokDecimal ||
				tk == tokFloat || tk == tokDouble || tk == tokBigInt || tk == tokSmallInt ||
				tk == tokTinyInt || tk == tokBigDecimal || tk == tokExponent
		}
		if k != kwINTERVAL || isLitTok(next) || ((next == tokPlus || next == tokMinus) && isLitTok(afterNext)) {
			return nil, nil, err
		}
		p.restore(cp)
	}

	// currentLike keywords: CURRENT_DATE | CURRENT_TIMESTAMP | CURRENT_USER | USER | SESSION_USER
	if k == kwCURRENT_DATE || k == kwCURRENT_TIMESTAMP || k == kwCURRENT_USER || k == kwUSER || k == kwSESSION_USER {
		if p.disallowColumnRefs {
			return nil, nil, p.errorf("column reference %q is not allowed in time travel expression", p.cur().Text)
		}
		word := p.advance().Text
		ref := &ast.ColumnRef{Loc: p.from(start), Parts: []string{word}}
		if k.isIdentifier() && p.cur().Kind == tokDot {
			return ref, ref, nil
		}
		return ref, nil, nil
	}

	// Column reference (identifier).
	if k.isIdentifier() {
		if p.disallowColumnRefs {
			return nil, nil, p.errorf("column reference %q is not allowed in time travel expression", p.cur().Text)
		}
		word := p.advanceName().Text
		ref := &ast.ColumnRef{Loc: p.from(start), Parts: []string{unquoteIdentPart(word)}}
		return ref, ref, nil
	}

	return nil, nil, p.errorf("unexpected token %q in expression", p.cur().Text)
}

// parseLambdaBody parses what follows the -> of a lambda that starts at start.
func (p *Parser) parseLambdaBody(start int, params ...string) (ast.Expr, error) {
	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	return &ast.Lambda{Loc: p.from(start), Params: params, Body: body}, nil
}

func isSpecialKeywordCall(k TokenKind) bool {
	switch k {
	case kwCAST, kwTRY_CAST, kwSTRUCT, kwFIRST, kwANY_VALUE, kwLAST,
		kwPOSITION, kwEXTRACT, kwSUBSTR, kwSUBSTRING, kwTRIM, kwOVERLAY,
		kwTIMESTAMPADD, kwDATEADD, kwDATE_ADD, kwTIMESTAMPDIFF, kwDATEDIFF, kwDATE_DIFF, kwTIMEDIFF:
		return true
	}
	return false
}

// isPositionInValueExpr reports whether `IN` at p.cur() inside POSITION(...)
// introduces SQL `POSITION(substr IN valueExpression)` rather than an
// `IN (list|query)` membership predicate of an ordinary function call argument.
// When `IN` is followed by `(...)` and then a valueExpression postfix or binary
// operator (such as `||`, `::`, `[`, `.`, `+`, `COLLATE`), the operand can only
// be a complete valueExpression in the SQL-specific POSITION form.
func (p *Parser) isPositionInValueExpr() bool {
	if p.cur().Kind != kwIN {
		return false
	}
	if p.peek(1).Kind != tokLParen {
		return true
	}
	closeIdx := p.matchingCloseOffset(1)
	if closeIdx < 0 {
		return false
	}
	switch p.peek(closeIdx + 1).Kind {
	case tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokPlus, tokMinus, tokConcatPipe,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokAmpersand, tokHat, tokPipe,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE:
		return true
	}
	return false
}

// parseSpecialKeywordCall parses a call whose name has a form of arguments of
// its own beside the ordinary one, in a single pass, so that nested calls never
// read their arguments twice.
func (p *Parser) parseSpecialKeywordCall(k TokenKind) (ast.Expr, error) {
	start := p.cur().Start
	call := &ast.Call{Name: []string{p.advance().Text}}
	p.advance() // '('
	if p.match(tokRParen) {
		return p.finishCall(start, call)
	}
	// argument, value and keyword parse one more argument of the call.
	argument := func() error {
		arg, err := p.parseFunctionArgument()
		call.Args = append(call.Args, arg)
		return err
	}
	value := func() error {
		arg, err := p.parseValueExpression()
		call.Args = append(call.Args, arg)
		return err
	}
	takeQuantifier := func() bool {
		call.Distinct = p.advance().Kind == kwDISTINCT
		return true
	}
	switch k {
	case kwCAST, kwTRY_CAST:
		// CAST/TRY_CAST(expr AS dataType)
		hasQuantifier := p.isFunctionSetQuantifier() &&
			!(p.isQuantifierAmbiguousWithOperand() && p.hasKeywordAtDepthZero(1, kwAS)) && takeQuantifier()
		isNamed := p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow
		if err := argument(); err != nil {
			return nil, err
		}
		if !hasQuantifier && !isNamed && p.match(kwAS) {
			typ, err := p.parseTypeText()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(tokRParen); err != nil {
				return nil, err
			}
			return &ast.Cast{Loc: p.from(start), Expr: call.Args[0], Type: typ, Try: k == kwTRY_CAST}, nil
		}

	case kwSTRUCT:
		// STRUCT(namedExpr | key => expr, ...)
		hasQuantifier := p.isFunctionSetQuantifier() &&
			!(p.isQuantifierAmbiguousWithOperand() && p.hasKeywordAtDepthZero(1, kwAS)) && takeQuantifier()
		hasAlias := false
		hasNamedArg := false
		for {
			itemStart := p.cur().Start
			var item ast.Expr
			var err error
			if p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow {
				if hasAlias {
					return nil, p.errorf("cannot mix field aliases and named arguments in STRUCT")
				}
				hasNamedArg = true
				name := p.advance()
				p.advance()
				item, err = p.parseNamedArg(name)
			} else {
				item, err = p.parseExpression()
				if err == nil && !hasQuantifier && !hasNamedArg && p.cur().Kind != tokComma && p.cur().Kind != tokRParen {
					var named bool
					item, named, err = p.parseItemAlias(itemStart, item)
					hasAlias = hasAlias || named
				}
			}
			if err != nil {
				return nil, err
			}
			call.Args = append(call.Args, item)
			if !p.match(tokComma) {
				break
			}
		}
		if hasAlias {
			return p.closeCall(start, call)
		}

	case kwFIRST, kwANY_VALUE, kwLAST:
		// Handle optional DISTINCT/ALL followed by arguments, or Spark's
		// `FIRST(expr IGNORE NULLS)` / `LAST(expr IGNORE NULLS)` / `ANY_VALUE(expr IGNORE NULLS)`.
		hasQuantifier := p.isFunctionSetQuantifier() &&
			!(p.peek(1).Kind == kwIGNORE && p.peek(2).Kind == kwNULLS && p.peek(3).Kind == tokRParen) &&
			!(p.isQuantifierAmbiguousWithOperand() && p.endsParenWithIgnoreNulls()) && takeQuantifier()
		isNamed := p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow
		if err := argument(); err != nil {
			return nil, err
		}
		if !hasQuantifier && !isNamed && p.cur().Kind == kwIGNORE && p.peek(1).Kind == kwNULLS && p.peek(2).Kind == tokRParen {
			p.advance()
			p.advance()
			return p.closeCall(start, call)
		}

	case kwPOSITION:
		// POSITION(substr IN str)
		hasQuantifier := p.isFunctionSetQuantifier() &&
			!(p.isQuantifierAmbiguousWithOperand() && p.hasKeywordAtDepthZero(1, kwIN)) && takeQuantifier()
		isNamed := p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow
		startsBoolOnly := p.cur().Kind == tokBang ||
			(p.cur().Kind == kwNOT && !p.isNotIdentifierContinuation())
		if !startsBoolOnly && p.cur().Kind == kwEXISTS && p.peek(1).Kind == tokLParen {
			cpExists := p.save()
			p.advance()
			p.advance()
			startsBoolOnly = p.startsWithCompleteParenQuery()
			p.restore(cpExists)
		}
		if hasQuantifier || isNamed || startsBoolOnly {
			if err := argument(); err != nil {
				return nil, err
			}
			break
		}
		argStart := p.cur().Start
		arg, err := p.parseValueExpression()
		if err != nil {
			return nil, err
		}
		if p.isPositionInValueExpr() {
			call.Args = append(call.Args, arg)
			p.advance() // IN
			if err := value(); err != nil {
				return nil, err
			}
			return p.closeCall(start, call)
		}
		if arg, err = p.parseOptionalPredicate(argStart, arg); err != nil {
			return nil, err
		}
		arg, _ = p.parseAndTailWithKind(argStart, arg, false)
		arg, _ = p.parseOrTailWithKind(argStart, arg, false)
		call.Args = append(call.Args, arg)

	case kwEXTRACT:
		// EXTRACT(field FROM src)
		if p.cur().Kind.isIdentifier() && p.peek(1).Kind == kwFROM {
			field := p.advanceName()
			call.Args = append(call.Args, &ast.Keyword{Loc: p.from(field.Start), Word: field.Text})
			p.advance()
			if err := value(); err != nil {
				return nil, err
			}
			return p.closeCall(start, call)
		}
		if p.isFunctionSetQuantifier() {
			takeQuantifier()
		}
		if err := argument(); err != nil {
			return nil, err
		}

	case kwSUBSTR, kwSUBSTRING:
		// SUBSTRING(s FROM pos [FOR len]) and SUBSTRING(s, pos FOR len)
		hasQuantifier := p.isFunctionSetQuantifier() &&
			!(p.isQuantifierAmbiguousWithOperand() && (p.hasKeywordAtDepthZero(1, kwFROM) || p.hasKeywordAtDepthZero(1, kwFOR))) && takeQuantifier()
		arg, isVal1, err := p.parseFunctionArgumentWithKind()
		if err != nil {
			return nil, err
		}
		call.Args = append(call.Args, arg)
		if !hasQuantifier && isVal1 && p.match(kwFROM) {
			if err := value(); err != nil {
				return nil, err
			}
			if p.match(kwFOR, tokComma) {
				if err := value(); err != nil {
					return nil, err
				}
			}
			return p.closeCall(start, call)
		}
		if p.match(tokComma) {
			arg, isVal2, err := p.parseFunctionArgumentWithKind()
			if err != nil {
				return nil, err
			}
			call.Args = append(call.Args, arg)
			if !hasQuantifier && isVal1 && isVal2 && p.match(kwFOR) {
				if err := value(); err != nil {
					return nil, err
				}
				return p.closeCall(start, call)
			}
		}

	case kwTRIM:
		// TRIM([BOTH|LEADING|TRAILING] [chars] FROM str), where `leading`,
		// `trailing`, and `both` can be columns, too.
		if (p.cur().Kind == kwBOTH || p.cur().Kind == kwLEADING || p.cur().Kind == kwTRAILING) &&
			p.startsTrimOptionForm() {
			side := p.advance()
			call.Args = append(call.Args, &ast.Keyword{Loc: p.from(side.Start), Word: side.Text})
			if !p.startsTrimFromSeparator(true) {
				if err := value(); err != nil {
					return nil, err
				}
			}
			if _, err := p.expect(kwFROM); err != nil {
				return nil, err
			}
			if err := value(); err != nil {
				return nil, err
			}
			return p.closeCall(start, call)
		}
		if p.startsTrimFromSeparator(false) {
			p.advance()
			if err := value(); err != nil {
				return nil, err
			}
			return p.closeCall(start, call)
		}
		hasQuantifier := p.isFunctionSetQuantifier() &&
			!(p.isQuantifierAmbiguousWithOperand() && p.hasKeywordAtDepthZero(1, kwFROM)) && takeQuantifier()
		arg, isVal, err := p.parseFunctionArgumentWithKind()
		if err != nil {
			return nil, err
		}
		call.Args = append(call.Args, arg)
		if !hasQuantifier && isVal && p.cur().Kind == kwFROM && p.peek(1).Kind != tokRParen {
			p.advance()
			if err := value(); err != nil {
				return nil, err
			}
			return p.closeCall(start, call)
		}

	case kwOVERLAY:
		// OVERLAY(input PLACING replace FROM pos [FOR len])
		hasQuantifier := p.isFunctionSetQuantifier() &&
			p.peek(1).Kind != kwPLACING &&
			!(p.isQuantifierAmbiguousWithOperand() && p.hasKeywordAtDepthZero(1, kwPLACING)) && takeQuantifier()
		arg, isVal, err := p.parseFunctionArgumentWithKind()
		if err != nil {
			return nil, err
		}
		call.Args = append(call.Args, arg)
		if !hasQuantifier && isVal && p.match(kwPLACING) {
			if err := value(); err != nil {
				return nil, err
			}
			if _, err := p.expect(kwFROM); err != nil {
				return nil, err
			}
			if err := value(); err != nil {
				return nil, err
			}
			if p.match(kwFOR) {
				if err := value(); err != nil {
					return nil, err
				}
			}
			return p.closeCall(start, call)
		}

	case kwTIMESTAMPADD, kwDATEADD, kwDATE_ADD, kwTIMESTAMPDIFF, kwDATEDIFF, kwDATE_DIFF, kwTIMEDIFF:
		// TIMESTAMPADD/DATEDIFF(unit, a, b)
		// Spark v4.0.5 rejects quoted string literals as the datetime unit in 3-arg forms
		// (INVALID_PARAMETER_VALUE.DATETIME_UNIT).
		hasQuant := p.isFunctionSetQuantifier() && takeQuantifier()
		firstIsStringLit := !hasQuant && p.isStringLit() && p.peek(1).Kind == tokComma
		if err := argument(); err != nil {
			return nil, err
		}
		for p.match(tokComma) {
			if err := argument(); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
		if len(call.Args) == 3 {
			if firstIsStringLit {
				return nil, p.errorf("datetime unit parameter must be an unquoted unit keyword, not a string literal")
			}
			if unit, ok := call.Args[0].(*ast.ColumnRef); ok && len(unit.Parts) == 1 {
				call.Args[0] = &ast.Keyword{Loc: unit.Loc, Word: unit.Parts[0]}
			}
		}
		return p.finishCall(start, call)

	default:
		return nil, p.errorf("unexpected special keyword %q", p.cur().Text)
	}
	return p.parseCallRest(start, call)
}

// parseCallRest parses the arguments of call after its first and what follows
// them. The call starts at start.
func (p *Parser) parseCallRest(start int, call *ast.Call) (ast.Expr, error) {
	for p.match(tokComma) {
		arg, err := p.parseFunctionArgument()
		if err != nil {
			return nil, err
		}
		call.Args = append(call.Args, arg)
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return p.finishCall(start, call)
}

// closeCall parses the end of a form that nothing may follow.
func (p *Parser) closeCall(start int, call *ast.Call) (ast.Expr, error) {
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	call.Loc = p.from(start)
	return call, nil
}

// finishCall parses what follows the arguments of a call.
func (p *Parser) finishCall(start int, call *ast.Call) (ast.Expr, error) {
	if err := p.parseFunctionCallSuffixes(call); err != nil {
		return nil, err
	}
	call.Loc = p.from(start)
	return call, nil
}

func (p *Parser) parseParenthesizedPrimary() (ast.Expr, error) {
	cp := p.save()

	// 1. Multi-parameter lambda: (ident, ident+) -> expression
	start := p.advance().Start // '('
	if p.cur().Kind.isIdentifier() {
		params := []string{unquoteIdentPart(p.advanceName().Text)}
		for p.cur().Kind == tokComma && p.peek(1).Kind.isIdentifier() {
			p.advance()
			params = append(params, unquoteIdentPart(p.advanceName().Text))
		}
		if len(params) > 1 && p.match(tokRParen) && p.match(tokArrow) {
			return p.parseLambdaBody(start, params...)
		}
	}
	p.restore(cp)

	// 2. Subquery: (query) — once identified as a complete parenthesized query,
	// commit directly without restoring/retrying as an expression so nested
	// malformed queries like `SELECT ((SELECT 1 +))` fail in linear time.
	p.advance() // '('
	if p.startsWithCompleteParenQuery() {
		sub, err := p.parseSubqueryAfter(start)
		if err != nil {
			return nil, err
		}
		return sub, nil
	}

	// 3. Single-pass parenthesized expression `(expr)` OR row constructor
	// `(namedExpr, namedExpr+)` without reparsing the first element.
	itemStart := p.cur().Start
	item, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.match(tokRParen) {
		return item, nil
	}
	if item, _, err = p.parseItemAlias(itemStart, item); err != nil {
		return nil, err
	}
	if !p.match(tokComma) {
		return nil, p.errorf("expected ')' or ',' in parenthesized expression, got %q", p.cur().Text)
	}
	return p.parseRowRest(start, item)
}

// parseRowRest parses the fields of a row after the first and its comma. The
// row starts at start.
func (p *Parser) parseRowRest(start int, first ast.Expr) (ast.Expr, error) {
	rest, err := parseSeq(p, p.parseRowItem)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return &ast.Row{Loc: p.from(start), Items: append([]ast.Expr{first}, rest...)}, nil
}

func (p *Parser) isCaseColumnReference() bool {
	next := p.peek(1).Kind
	if next == kwWHEN {
		return false
	}
	after := p.peek(2).Kind
	if after == kwWHEN {
		// `CASE <keyword> WHEN ...` uses the non-reserved keyword as the operand.
		return !next.isIdentifier() && isCaseColumnNext(next)
	}
	if next.isIdentifier() {
		// Compound expressions beginning with an operator-like non-reserved
		// identifier (e.g. `CASE and + 1 WHEN ...`, `CASE collate + 1 WHEN ...`,
		// `CASE and(1) WHEN ...`, `CASE in(1) WHEN ...`) are CASE operands.
		if isExprContinuationOp(after) {
			return false
		}
		if after == tokLParen {
			if next != kwIN {
				return false
			}
			closeOff := p.matchingCloseOffset(2)
			if closeOff > 0 {
				afterClose := p.peek(closeOff + 1).Kind
				if afterClose == kwWHEN || isExprContinuationOp(afterClose) {
					return false
				}
			}
		}
	}
	return isCaseColumnNext(next)
}

func isCaseColumnNext(next TokenKind) bool {
	switch next {
	case tokEOF, tokSemicolon, tokComma, tokRParen, tokRBracket,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN,
		tokArrow, tokFatArrow, kwAS,
		kwTHEN, kwELSE, kwEND:
		return true
	}
	return false
}

func (p *Parser) isCaseClauseBoundaryAt(i int) bool {
	k := p.peek(i).Kind
	switch k {
	case tokComma, tokOperatorPipe:
		return true
	case kwGROUP, kwORDER, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return p.peek(i+1).Kind == kwBY
	case kwWINDOW:
		return p.peek(i+1).Kind.isIdentifier() && p.peek(i+2).Kind == kwAS
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		switch p.peek(i + 1).Kind {
		case kwALL, kwDISTINCT, kwSELECT, kwFROM, kwTABLE, kwVALUES, kwMAP, kwREDUCE, tokLParen:
			return true
		}
		return false
	case kwFROM, kwWHERE, kwHAVING, kwLIMIT, kwOFFSET:
		if i > 0 && p.peek(i-1).Kind == tokDot {
			return false
		}
		switch p.peek(i + 1).Kind {
		case kwWHEN, kwTHEN, kwELSE, kwEND,
			tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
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
	return false
}

func (p *Parser) openCasesAtCurrentParenDepth() int {
	if n := len(p.openCaseRuns); n > 0 && p.openCaseRuns[n-1].parenDepth == p.parenDepth {
		return p.openCaseRuns[n-1].count
	}
	return 0
}

// hasCaseWhenAndEndAhead scans forward from p.pos+1 at paren/bracket depth 0
// to decide whether a `CASE` token starts a `CASE ... WHEN ... END` expression
// rather than a column reference `case` or a `CASE(...)` function call. When
// inside an outer open CASE at the same paren depth, it requires more unmatched
// `END` tokens than currently open CASEs at this depth so
// `SELECT CASE case + case + 1 WHEN 1 THEN 'ok' END` keeps the inner `case`s as
// columns while `SELECT CASE CASE -1 WHEN -1 THEN 2 END WHEN 2 THEN 3 END` and
// `SELECT CASE abs(CASE -1 WHEN -1 THEN 2 END) WHEN 2 THEN 3 END` parse nested
// CASE expressions cleanly. Results for the segment before the first unmatched
// END (including nested CASEs) and for all closed sibling/nested CASEs after it
// are memoized so arbitrarily deep nested or sibling CASEs parse in linear time.
func (p *Parser) hasCaseWhenAndEndAhead() bool {
	open := p.openCasesAtCurrentParenDepth()
	if maxOpen, ok := p.caseScanConfirmedOpen[p.pos]; ok && open <= maxOpen {
		return true
	}
	if p.parenDepth >= 0 && p.parenDepth < len(p.caseScanCache) {
		entry := p.caseScanCache[p.parenDepth]
		if p.pos >= entry.start && p.pos < entry.end {
			if p.pos >= entry.lastWhenPos {
				return false
			}
			return open == 0 || entry.ends > open
		}
	}
	sawWhen := false
	lastWhenPos := -1
	ends := 0
	firstEndPos := -1
	type siblingNode struct {
		pos       int
		parent    int
		closedAnc int
		hasWhen   bool
		closed    bool
		endsAtPop int
		maxOpen   int
	}
	var nodes []siblingNode
	var siblingStack []int
	finish := func(stopPos int) bool {
		if p.parenDepth >= 0 {
			endPos := stopPos
			if firstEndPos >= 0 && firstEndPos < endPos {
				endPos = firstEndPos
			}
			if p.parenDepth >= len(p.caseScanCache) {
				newCap := cap(p.caseScanCache) * 2
				if newCap <= p.parenDepth {
					newCap = p.parenDepth + 1
				}
				if newCap < 16 {
					newCap = 16
				}
				grown := make([]caseScanEntry, p.parenDepth+1, newCap)
				copy(grown, p.caseScanCache)
				p.caseScanCache = grown
			}
			p.caseScanCache[p.parenDepth] = caseScanEntry{
				start:       p.pos,
				end:         endPos,
				lastWhenPos: lastWhenPos,
				ends:        ends,
			}
		}
		if len(nodes) > 0 {
			for i := range nodes {
				par := nodes[i].parent
				if par < 0 {
					nodes[i].closedAnc = -1
				} else if nodes[par].closed {
					nodes[i].closedAnc = par
				} else {
					nodes[i].closedAnc = nodes[par].closedAnc
				}
				if !nodes[i].closed {
					continue
				}
				if anc := nodes[i].closedAnc; anc >= 0 {
					nodes[i].maxOpen = nodes[anc].maxOpen + 1
				} else {
					nodes[i].maxOpen = ends - nodes[i].endsAtPop
				}
				if p.caseScanConfirmedOpen == nil {
					p.caseScanConfirmedOpen = make(map[int]int, len(nodes))
				}
				spos := nodes[i].pos
				if prev, ok := p.caseScanConfirmedOpen[spos]; !ok || nodes[i].maxOpen > prev {
					p.caseScanConfirmedOpen[spos] = nodes[i].maxOpen
				}
			}
		}
		return sawWhen && (open == 0 || ends > open)
	}
	for i := 1; ; i++ {
		k := p.peek(i).Kind
		switch k {
		case tokEOF, tokSemicolon:
			return finish(p.pos + i)
		case tokLParen, tokLBracket:
			if closeOff := p.matchingCloseOffset(i); closeOff > i {
				i = closeOff
				continue
			}
			return finish(p.pos + i)
		case tokRParen, tokRBracket:
			return finish(p.pos + i)
		case kwWHEN:
			if open == 0 {
				return true
			}
			sawWhen = true
			lastWhenPos = p.pos + i
			if len(siblingStack) > 0 {
				nodes[siblingStack[len(siblingStack)-1]].hasWhen = true
			}
		case kwCASE:
			// After an END has closed the first CASE, a subsequent CASE at depth 0
			// may start a sibling CASE whose own END should not count toward closing
			// an enclosing open CASE.
			if ends > 0 {
				next := p.peek(i + 1).Kind
				if next == kwWHEN || (p.peek(i+2).Kind == kwWHEN && next.isIdentifier()) || !isCaseColumnNext(next) {
					parent := -1
					if len(siblingStack) > 0 {
						parent = siblingStack[len(siblingStack)-1]
					}
					siblingStack = append(siblingStack, len(nodes))
					nodes = append(nodes, siblingNode{pos: p.pos + i, parent: parent})
				}
			}
		case kwEND:
			next := p.peek(i + 1).Kind
			if !(p.peek(i-1).Kind == kwCASE && (next == kwWHEN || isExprContinuationOp(next) || next == tokLParen)) &&
				next != kwIF && next != kwCASE && next != kwLOOP && next != kwWHILE && next != kwREPEAT && next != kwFOR {
				// Discard any speculatively pushed sibling CASEs that never saw a WHEN
				// (they were column references like `case + 1`, not CASE expressions).
				for len(siblingStack) > 0 && !nodes[siblingStack[len(siblingStack)-1]].hasWhen {
					siblingStack = siblingStack[:len(siblingStack)-1]
				}
				if len(siblingStack) > 0 {
					topIdx := siblingStack[len(siblingStack)-1]
					siblingStack = siblingStack[:len(siblingStack)-1]
					nodes[topIdx].closed = true
					nodes[topIdx].endsAtPop = ends
				} else {
					if firstEndPos < 0 {
						firstEndPos = p.pos + i
					}
					ends++
				}
			}
		default:
			if p.isCaseClauseBoundaryAt(i) {
				return finish(p.pos + i)
			}
		}
	}
}

// parseCaseOrCaseFuncCall parses `CASE(...)` (either a function call or a simple
// `CASE (expr) WHEN ... END` expression) in a single pass without reparsing the
// parenthesized argument.
func (p *Parser) parseCaseOrCaseFuncCall() (ast.Expr, error) {
	name, err := p.expect(kwCASE)
	if err != nil {
		return nil, err
	}
	call := &ast.Call{Name: []string{name.Text}}
	paren, err := p.expect(tokLParen)
	if err != nil {
		return nil, err
	}
	if p.match(tokRParen) {
		return p.finishCall(name.Start, call)
	}
	hasQuantifier := p.isFunctionSetQuantifier()
	if hasQuantifier {
		call.Distinct = p.advance().Kind == kwDISTINCT
	}
	isNamed := p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow
	first, err := p.parseFunctionArgument()
	if err != nil {
		return nil, err
	}
	call.Args = append(call.Args, first)
	if hasQuantifier || isNamed {
		return p.parseCallRest(name.Start, call)
	}
	if p.match(tokRParen) {
		if p.cur().Kind == kwWHEN {
			return p.parseCaseWhenTail(name.Start, first)
		}
		return p.finishCall(name.Start, call)
	}
	// Multi-argument CASE(a, b, ...) function call or row constructor CASE (a, b) WHEN ... END.
	for p.match(tokComma) {
		arg, err := p.parseFunctionArgument()
		if err != nil {
			return nil, err
		}
		call.Args = append(call.Args, arg)
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if p.cur().Kind == kwWHEN {
		return p.parseCaseWhenTail(name.Start, &ast.Row{Loc: p.from(paren.Start), Items: call.Args})
	}
	return p.finishCall(name.Start, call)
}

func (p *Parser) parseCaseExpression() (ast.Expr, error) {
	start, err := p.expect(kwCASE)
	if err != nil {
		return nil, err
	}
	if n := len(p.openCaseRuns); n > 0 && p.openCaseRuns[n-1].parenDepth == p.parenDepth {
		p.openCaseRuns[n-1].count++
	} else {
		p.openCaseRuns = append(p.openCaseRuns, openCaseRun{parenDepth: p.parenDepth, count: 1})
	}
	defer func() {
		n := len(p.openCaseRuns)
		if p.openCaseRuns[n-1].count > 1 {
			p.openCaseRuns[n-1].count--
		} else {
			p.openCaseRuns = p.openCaseRuns[:n-1]
		}
	}()
	var operand ast.Expr
	if p.cur().Kind != kwWHEN {
		if operand, err = p.parseExpression(); err != nil {
			return nil, err
		}
	}
	return p.parseCaseWhenTail(start.Start, operand)
}

// parseCaseWhenTail parses the branches of the CASE that starts at start.
func (p *Parser) parseCaseWhenTail(start int, operand ast.Expr) (ast.Expr, error) {
	e := &ast.Case{Operand: operand}
	var err error
	for p.cur().Kind == kwWHEN {
		when := &ast.When{}
		whenStart := p.advance().Start
		if when.Cond, err = p.parseExpression(); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return nil, err
		}
		if when.Result, err = p.parseExpression(); err != nil {
			return nil, err
		}
		when.Loc = p.from(whenStart)
		e.Whens = append(e.Whens, when)
	}
	if len(e.Whens) == 0 {
		return nil, p.errorf("expected WHEN in CASE expression")
	}
	if p.match(kwELSE) {
		if e.Else, err = p.parseExpression(); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(kwEND); err != nil {
		return nil, err
	}
	e.Loc = p.from(start)
	return e, nil
}

func (p *Parser) canStartFunctionCall() bool {
	if p.cur().Kind == kwIDENTIFIER && p.peek(1).Kind == tokLParen {
		return true
	}
	if !p.cur().Kind.isIdentifier() {
		return false
	}
	// Look ahead past optional .ident segments to see if '(' follows.
	i := 1
	for p.peek(i).Kind == tokDot && p.peek(i+1).Kind.isIdentifier() {
		i += 2
	}
	return p.peek(i).Kind == tokLParen && (p.sourceParen == 0 || p.pos+i != p.sourceParen)
}

// startsTrimOptionForm reports whether a leading BOTH/LEADING/TRAILING token
// inside TRIM(...) introduces the SQL trim option syntax (e.g.
// `TRIM(BOTH FROM x)` or `TRIM(LEADING '0' FROM x)`) rather than an ordinary
// column/expression argument (e.g. `TRIM(leading)` or `TRIM(leading, 'x')` or
// `TRIM(leading || 'a')`).
func (p *Parser) startsTrimOptionForm() bool {
	next := p.peek(1).Kind
	if next == kwFROM {
		return true
	}
	switch next {
	case tokRParen, tokComma, tokEOF, tokSemicolon,
		tokDot, tokLParen, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokPlus, tokMinus, tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN, kwNOT,
		tokArrow, tokFatArrow:
		return false
	}
	return true
}

// startsTrimFromSeparator reports whether `FROM` at p.cur() inside `TRIM(...)`
// acts as the SQL-specific `FROM srcStr` separator (with omitted trimStr)
// rather than the start of an argument expression beginning with a column or
// function named `from` (e.g. `TRIM(from, s)`, `TRIM(from || x)`,
// `TRIM(from.x)`, `TRIM(from FROM s)`). When hasOption is true, a trim option
// (BOTH/LEADING/TRAILING) was already consumed so parenthesized or unary
// source expressions like `TRIM(BOTH FROM (s))` and `TRIM(BOTH FROM -s)` treat
// `FROM` as the separator unless another depth-0 `FROM` appears before ')'.
func (p *Parser) startsTrimFromSeparator(hasOption bool) bool {
	if p.cur().Kind != kwFROM {
		return false
	}
	next := p.peek(1).Kind
	if next == kwFROM {
		after := p.peek(2).Kind
		switch after {
		case tokRParen, tokDot, tokLParen, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
			tokPlus, tokMinus, tokAsterisk, tokSlash, tokPercent, kwDIV,
			tokConcatPipe, tokPipe, tokAmpersand, tokHat,
			tokShiftLeft, tokShiftRight, tokShiftRightU:
			return true
		}
		return false
	}
	if hasOption {
		switch next {
		case tokRParen, tokEOF, tokSemicolon:
			return false
		case tokLParen, tokPlus, tokMinus, tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
			tokAsterisk, tokSlash, tokPercent, kwDIV,
			tokConcatPipe, tokPipe, tokAmpersand, tokHat,
			tokShiftLeft, tokShiftRight, tokShiftRightU:
			return !p.hasKeywordAtDepthZero(1, kwFROM)
		}
		return true
	}
	if next == tokLParen {
		return p.startsWithQueryKeywordAt(2, true)
	}
	switch next {
	case tokString, tokDoubleQuoted: // read as a literal of the type FROM
		return false
	case tokRParen, tokComma, tokEOF, tokSemicolon,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokPlus, tokMinus, tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		tokArrow, tokFatArrow:
		return false
	case kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN, kwNOT:
		return p.peek(2).Kind == tokRParen
	}
	return true
}

func (p *Parser) parseFunctionCall() (ast.Expr, error) {
	start, first := p.cur().Start, p.pos
	// Single-pass handling for IDENTIFIER(expr) vs IDENTIFIER(expr)(args) so
	// deeply nested IDENTIFIER(IDENTIFIER(...)) never reparses its argument.
	// Spark v4.0.5 rejects empty `IDENTIFIER()` with PARSE_SYNTAX_ERROR.
	if p.cur().Kind == kwIDENTIFIER && p.peek(1).Kind == tokLParen && !p.atIdentifierClausePart() {
		call := &ast.Call{Name: []string{p.advance().Text}}
		p.advance()
		if p.cur().Kind == tokRParen {
			return nil, p.errorf("IDENTIFIER() requires an expression argument")
		}
		hasQuantifier := p.isFunctionSetQuantifier()
		if hasQuantifier {
			call.Distinct = p.advance().Kind == kwDISTINCT
		}
		isNamed := p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokFatArrow
		args, err := parseSeq(p, p.parseFunctionArgument)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
		if hasQuantifier || isNamed || len(args) > 1 {
			call.Args = args
			return p.finishCall(start, call)
		}
		name := p.literalName(first, p.pos)
		if p.cur().Kind == tokLParen {
			// It was `IDENTIFIER(expr)` as functionName; now parse the actual call argument list.
			p.recordRoutineRef(NameFunction, name, p.from(start))
			call = &ast.Call{Name: name}
			if name == nil {
				call.Computed = args[0]
			}
			if err := p.parseFunctionCallArgList(call); err != nil {
				return nil, err
			}
			return p.finishCall(start, call)
		}
		// The name of a column, which nothing that follows a call follows.
		ref, end := &ast.ColumnRef{Loc: p.from(start), Parts: name}, p.pos
		if err := p.parseFunctionCallSuffixes(call); err != nil {
			return nil, err
		}
		if p.pos == end {
			return ref, nil
		}
		call.Loc, call.Args = p.from(start), args
		return call, nil
	}

	if _, err := p.parseQualifiedName(); err != nil {
		return nil, err
	}
	call := &ast.Call{Name: p.literalName(first, p.pos)}
	p.recordRoutineRef(NameFunction, call.Name, p.from(start))
	if err := p.parseFunctionCallArgList(call); err != nil {
		return nil, err
	}
	if len(call.Name) == 1 && (strings.EqualFold(call.Name[0], "grouping") && len(call.Args) == 1 || strings.EqualFold(call.Name[0], "grouping_id") && len(call.Args) > 0) {
		p.seen.grouping = true
	}
	return p.finishCall(start, call)
}

func (p *Parser) parseFunctionCallArgList(call *ast.Call) error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if p.match(tokRParen) {
		return nil
	}
	if p.isFunctionSetQuantifier() {
		call.Distinct = p.advance().Kind == kwDISTINCT
	}
	var err error
	if call.Args, err = parseSeq(p, p.parseFunctionArgument); err != nil {
		return err
	}
	_, err = p.expect(tokRParen)
	return err
}

// isFunctionSetQuantifier reports whether a leading DISTINCT/ALL inside a
// function call argument list acts as a set quantifier (e.g. COUNT(DISTINCT x))
// rather than an ordinary column/expression named `distinct` or `all`.
func (p *Parser) isFunctionSetQuantifier() bool {
	return p.isFunctionSetQuantifierAt(0)
}

func (p *Parser) isFunctionSetQuantifierAt(offset int) bool {
	k := p.peek(offset).Kind
	if k != kwDISTINCT && k != kwALL {
		return false
	}
	next := p.peek(offset + 1).Kind
	switch next {
	case tokAsterisk:
		// Distinguish a standalone star argument (`count(ALL *)`,
		// `f(DISTINCT *, x)`) from multiplication on a column named `all` or
		// `distinct` (`f(all * 2)`).
		afterStar := p.peek(offset + 2).Kind
		return afterStar == tokRParen || afterStar == tokComma
	case tokRParen, tokComma, tokEOF, tokSemicolon,
		tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
		tokSlash, tokPercent, kwDIV,
		tokConcatPipe, tokPipe, tokAmpersand, tokHat,
		tokShiftLeft, tokShiftRight, tokShiftRightU,
		tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
		tokArrow, tokFatArrow:
		return false
	case kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN, kwFROM, kwAS:
		after := p.peek(offset + 2).Kind
		return after == tokRParen || after == tokComma
	}
	return true
}

// isQuantifierAmbiguousWithOperand reports whether a leading ALL/DISTINCT is
// followed by a token (`+`, `-`, `(`) that can either start a quantified unary/
// parenthesized expression (`ALL -1`, `DISTINCT (x)`) or continue an identifier
// operand (`all + 1`, `distinct - 1`, `all(1)`).
func (p *Parser) isQuantifierAmbiguousWithOperand() bool {
	next := p.peek(1).Kind
	return next == tokPlus || next == tokMinus || next == tokLParen
}

// endsParenWithIgnoreNulls reports whether the enclosing `(...)` whose '(' is
// at offset -1 ends with `IGNORE NULLS)`.
func (p *Parser) endsParenWithIgnoreNulls() bool {
	closeOff := p.matchingCloseOffset(-1)
	return closeOff >= 3 &&
		p.peek(closeOff-2).Kind == kwIGNORE &&
		p.peek(closeOff-1).Kind == kwNULLS
}

func (p *Parser) parseFunctionCallSuffixes(call *ast.Call) error {
	var err error
	// Optional WITHIN GROUP (ORDER BY sortItem (COMMA sortItem)*)
	if p.cur().Kind == kwWITHIN && p.peek(1).Kind == kwGROUP {
		p.advance()
		p.advance()
		if _, err := p.expect(tokLParen); err != nil {
			return err
		}
		if _, err := p.expect(kwORDER); err != nil {
			return err
		}
		if _, err := p.expect(kwBY); err != nil {
			return err
		}
		if call.WithinGroup, err = p.parseSortItemList(); err != nil {
			return err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
	}
	// Optional FILTER (WHERE booleanExpression)
	if p.cur().Kind == kwFILTER && p.peek(1).Kind == tokLParen {
		p.advance()
		p.advance()
		if _, err := p.expect(kwWHERE); err != nil {
			return err
		}
		if call.Filter, err = p.parseBooleanExpression(); err != nil {
			return err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
	}
	// Optional (IGNORE | RESPECT) NULLS
	if (p.cur().Kind == kwIGNORE || p.cur().Kind == kwRESPECT) && p.peek(1).Kind == kwNULLS {
		p.advance()
		p.advance()
	}
	// Optional OVER windowSpec (skip when OVER is immediately followed by a
	// clause boundary or delimiter, e.g. `SELECT count(*) over FROM t`, while
	// still allowing non-reserved keywords like `window` or `order` as named
	// window references such as `SELECT count(*) OVER window FROM t WINDOW window AS ()`).
	if p.cur().Kind == kwOVER {
		next := p.peek(1).Kind
		canStartWindow := next == tokLParen || (next.isIdentifier() && !p.isClauseAfterOverAlias())
		if canStartWindow {
			cpOver := p.save()
			p.advance()
			spec, _, err := p.parseWindowSpec()
			if err != nil {
				if p.isStatementEnd() || p.cur().Kind == tokComma || p.cur().Kind == tokRParen {
					p.restore(cpOver)
					return nil
				}
				return err
			}
			call.Over = spec
			p.seen.window = true
			if spec.Ref != "" {
				p.seen.windows = append(slices.Clip(p.seen.windows), spec.Ref)
			}
		}
	}
	return nil
}

// isClauseAfterOverAlias reports whether the tokens starting at p.peek(1)
// (immediately after `OVER`) introduce a following SQL clause — meaning `OVER`
// serves as an implicit column alias (e.g. `SELECT count(*) over FROM t` or
// `SELECT count(*) over ORDER BY 1`) rather than `OVER windowRef` (e.g.
// `SELECT count(*) OVER window FROM t WINDOW window AS ()`).
func (p *Parser) isClauseAfterOverAlias() bool {
	next := p.peek(1).Kind
	after := p.peek(2).Kind
	isBoundaryOrClause := func(k TokenKind, tok Token) bool {
		switch k {
		case tokEOF, tokSemicolon, tokComma, tokRParen, tokRBracket, tokOperatorPipe,
			kwAS, kwFROM, kwWHERE, kwGROUP, kwHAVING, kwWINDOW, kwORDER,
			kwCLUSTER, kwDISTRIBUTE, kwSORT, kwLIMIT, kwOFFSET,
			kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS, kwLATERAL,
			kwTHEN, kwELSE, kwELSEIF, kwEND, kwWHEN:
			return true
		case tokIdent:
			return isWord(tok, "QUALIFY")
		}
		return false
	}
	isBinaryOrPostfixOp := func(k TokenKind) bool {
		switch k {
		case tokDot, tokLBracket, tokDoubleColon, tokTryCast, kwCOLLATE,
			tokAsterisk, tokSlash, tokPercent, kwDIV,
			tokConcatPipe, tokPipe, tokAmpersand, tokHat,
			tokShiftLeft, tokShiftRight, tokShiftRightU,
			tokEq, tokNeq, tokNeqBang, tokNullSafeEq, tokLT, tokLTE, tokGT, tokGTE,
			kwAND, kwOR, kwIS, kwIN, kwLIKE, kwILIKE, kwRLIKE, kwBETWEEN:
			return true
		}
		return false
	}
	switch next {
	case kwORDER, kwGROUP, kwCLUSTER, kwDISTRIBUTE, kwSORT:
		return after == kwBY
	case kwLATERAL:
		return after == kwVIEW
	case kwWINDOW:
		return after.isIdentifier() && p.peek(3).Kind == kwAS
	case kwUNION, kwINTERSECT, kwEXCEPT, kwMINUS:
		switch after {
		case kwSELECT, kwTABLE, kwVALUES, kwWITH, tokLParen, kwALL, kwDISTINCT:
			return true
		case kwBY:
			return p.peek(3).Kind == kwNAME
		}
		return false
	case kwFROM:
		if isBoundaryOrClause(after, p.peek(2)) || isBinaryOrPostfixOp(after) ||
			after == tokPlus || after == tokMinus || after == tokTilde || after == tokBang {
			return false
		}
		if after.isIdentifier() && p.peek(3).Kind == kwFROM {
			return false
		}
		return true
	case kwWHERE, kwHAVING, kwLIMIT, kwOFFSET:
		if isBoundaryOrClause(after, p.peek(2)) || isBinaryOrPostfixOp(after) {
			return false
		}
		if after.isIdentifier() && p.peek(3).Kind == kwFROM {
			return false
		}
		return true
	case tokIdent:
		if !isWord(p.peek(1), "QUALIFY") {
			return false
		}
		if isBoundaryOrClause(after, p.peek(2)) || isBinaryOrPostfixOp(after) {
			return false
		}
		if after.isIdentifier() && p.peek(3).Kind == kwFROM {
			return false
		}
		return true
	}
	return false
}

func (p *Parser) isStringLitAt(offset int) bool {
	k := p.peek(offset).Kind
	return k == tokString || k == tokDoubleQuoted
}

func isSupportedLiteralType(tok Token) bool {
	switch tok.Kind {
	case kwDATE, kwTIME, kwTIMESTAMP, kwTIMESTAMP_LTZ, kwTIMESTAMP_NTZ, kwINTERVAL, kwBINARY_HEX:
		return true
	}
	return false
}

func (p *Parser) canStartConstant() bool {
	switch p.cur().Kind {
	case kwNULL, tokQuestion, tokColon, kwINTERVAL,
		tokInt, tokDecimal, tokExponent, tokBigInt, tokSmallInt, tokTinyInt,
		tokFloat, tokDouble, tokBigDecimal, tokMinus,
		kwTRUE, kwFALSE, tokString, tokDoubleQuoted:
		return true
	}
	// literalType stringLit: DATE '...', TIMESTAMP '...', TIMESTAMP_LTZ '...', TIMESTAMP_NTZ '...', X '...'
	if isSupportedLiteralType(p.cur()) && (p.peek(1).Kind == tokString || p.peek(1).Kind == tokDoubleQuoted) {
		return true
	}
	return false
}

func (p *Parser) parseConstant() error {
	return p.parseConstantWithNeg(false)
}

func (p *Parser) parseConstantWithNeg(negated bool) error {
	switch p.cur().Kind {
	case kwNULL, kwTRUE, kwFALSE:
		p.advance()
		return nil
	case tokString, tokDoubleQuoted, tokQuestion, tokColon:
		return p.parseStringLit()
	case kwINTERVAL:
		// Could be `INTERVAL 's'` (typeConstructor) or `INTERVAL 1 DAY` (interval literal).
		cp := p.save()
		if err := p.parseInterval(); err == nil {
			return nil
		}
		p.restore(cp)
		if p.peek(1).Kind == tokString || p.peek(1).Kind == tokDoubleQuoted {
			p.advance()
			litTok := p.advance()
			if !validateTypedLiteral(kwINTERVAL, litTok.Text) {
				return p.errorf("invalid INTERVAL typed literal %s", litTok.Text)
			}
			return nil
		}
		return p.errorf("invalid INTERVAL literal")
	case tokMinus, tokInt, tokDecimal, tokExponent, tokBigInt, tokSmallInt, tokTinyInt,
		tokFloat, tokDouble, tokBigDecimal:
		return p.parseNumberWithNeg(negated)
	}

	// literalType stringLit (DATE '...', TIMESTAMP '...', TIMESTAMP_LTZ '...', TIMESTAMP_NTZ '...', X '...')
	if isSupportedLiteralType(p.cur()) && (p.peek(1).Kind == tokString || p.peek(1).Kind == tokDoubleQuoted) {
		typeTok := p.advance()
		litTok := p.advance()
		if !validateTypedLiteral(typeTok.Kind, litTok.Text) {
			return p.errorf("invalid %s typed literal %s", typeTok.Text, litTok.Text)
		}
		return nil
	}
	return p.errorf("expected constant, got %q", p.cur().Text)
}

func (p *Parser) parseNumber() error {
	return p.parseNumberWithNeg(false)
}

func (p *Parser) parseNumberWithNeg(negated bool) error {
	cp := p.save()
	if p.match(tokMinus) {
		negated = true
	}
	tok := p.cur()
	switch tok.Kind {
	case tokInt, tokDecimal, tokExponent, tokBigInt, tokSmallInt, tokTinyInt,
		tokFloat, tokDouble, tokBigDecimal:
		if !validateNumericLiteral(tok.Kind, tok.Text, negated) {
			return p.errorf("numeric literal %q out of range", tok.Text)
		}
		p.advance()
		return nil
	}
	p.restore(cp)
	return p.errorf("expected numeric literal, got %q", p.cur().Text)
}

// parseInterval parses:
//
//	interval : INTERVAL (multiUnitsInterval | unitToUnitInterval) ;
//
// Spark's errorCapturingMultiUnitsInterval and errorCapturingUnitToUnitInterval
// grammar rules exist only so AstBuilder can throw tailored diagnostics for
// mixed/repeated interval continuations; strict Parse rejects them directly.
func (p *Parser) parseInterval() error {
	_, _, err := p.parseIntervalWithDuration()
	return err
}

func (p *Parser) parseIntervalWithDuration() (months int64, micros int64, err error) {
	if _, err := p.expect(kwINTERVAL); err != nil {
		return 0, 0, err
	}
	// Try unitToUnitInterval first if we see: intervalValue unitInUnitToUnit TO unitInUnitToUnit
	cp := p.save()
	if m, us, err := p.parseUnitToUnitInterval(); err == nil {
		return m, us, nil
	}
	p.restore(cp)
	return p.parseMultiUnitsInterval()
}

func (p *Parser) parseMultiUnitsInterval() (int64, int64, error) {
	count := 0
	var totalMonths, totalMicros int64
	hasYearMonth := false
	hasDayTime := false
	for {
		cp := p.save()
		sign, rawVal, isStr, err := p.parseIntervalValueToken()
		if err != nil {
			p.restore(cp)
			break
		}
		if !p.isUnitInMultiUnits() {
			p.restore(cp)
			break
		}
		unitTok := p.advance()
		// Don't steal the start of a unitToUnitInterval (value unit TO unit) if we already have >=1 unit.
		if count > 0 && p.cur().Kind == kwTO && p.isUnitInUnitToUnitAt(1) {
			p.restore(cp)
			break
		}
		// Spark v4.0.5 rejects NANOSECOND/NANOSECONDS in multi-unit intervals
		// (INVALID_INTERVAL_FORMAT.INVALID_UNIT).
		if !isSupportedMultiUnit(unitTok.Kind) {
			return 0, 0, p.errorf("unsupported interval unit %q", unitTok.Text)
		}
		switch unitTok.Kind {
		case kwYEAR, kwYEARS, kwMONTH, kwMONTHS:
			hasYearMonth = true
		default:
			hasDayTime = true
		}
		if hasYearMonth && hasDayTime {
			return 0, 0, p.errorf("cannot mix year-month and day-time interval units")
		}
		numStr := rawVal
		if isStr {
			numStr = strings.TrimSpace(unquoteStringLit(rawVal))
			if numStr != "" && (numStr[0] == '-' || numStr[0] == '+') {
				numStr = numStr[:1] + strings.TrimSpace(numStr[1:])
			}
		}
		if !isValidMultiUnitNumber(numStr, unitTok.Kind) {
			return 0, 0, p.errorf("invalid interval value %q for unit %q", rawVal, unitTok.Text)
		}
		m, us, ok := intervalUnitDuration(sign, numStr, unitTok.Kind)
		if !ok {
			return 0, 0, p.errorf("interval value %q overflows unit %q", rawVal, unitTok.Text)
		}
		totalMonths, ok = checkedAddInt32(totalMonths, m)
		if !ok {
			return 0, 0, p.errorf("year-month interval overflows int32 months")
		}
		totalMicros, ok = checkedAddInt64(totalMicros, us)
		if !ok {
			return 0, 0, p.errorf("day-time interval overflows int64 microseconds")
		}
		count++
	}
	if count == 0 {
		return 0, 0, p.errorf("expected interval value and unit")
	}
	return totalMonths, totalMicros, nil
}

func (p *Parser) isUnitInUnitToUnitAt(offset int) bool {
	switch p.peek(offset).Kind {
	case kwSECOND, kwMINUTE, kwHOUR, kwDAY, kwMONTH, kwYEAR:
		return true
	}
	return false
}

func (p *Parser) parseUnitToUnitInterval() (int64, int64, error) {
	sign, rawVal, isStr, err := p.parseIntervalValueToken()
	if err != nil {
		return 0, 0, err
	}
	if !p.isUnitInUnitToUnit() {
		return 0, 0, p.errorf("expected interval unit")
	}
	fromUnit := p.advance().Kind
	if _, err := p.expect(kwTO); err != nil {
		return 0, 0, err
	}
	if !p.isUnitInUnitToUnit() {
		return 0, 0, p.errorf("expected interval unit after TO")
	}
	toUnit := p.advance().Kind
	// Spark v4.0.5 requires a string literal for from-to intervals and validates
	// both the unit pair and the literal format.
	if !isStr {
		return 0, 0, p.errorf("from-to interval value must be a string literal")
	}
	months, micros, ok := parseUnitToUnitIntervalValue(unquoteStringLit(rawVal), fromUnit, toUnit, sign)
	if !ok {
		return 0, 0, p.errorf("invalid from-to interval %s", rawVal)
	}
	return months, micros, nil
}

func (p *Parser) parseIntervalValueToken() (sign int64, raw string, isStr bool, err error) {
	sign = 1
	if p.match(tokPlus) {
		sign = 1
	} else if p.match(tokMinus) {
		sign = -1
	}
	tok := p.cur()
	switch tok.Kind {
	case tokInt, tokDecimal:
		p.advance()
		return sign, tok.Text, false, nil
	case tokString, tokDoubleQuoted:
		p.advance()
		if !p.isStringLit() {
			return sign, tok.Text, true, nil
		}
		value := unquoteStringLit(tok.Text)
		for p.isStringLit() {
			value += unquoteStringLit(p.advance().Text)
		}
		return sign, "'" + value + "'", true, nil
	default:
		return 0, "", false, p.errorf("expected interval value")
	}
}

func (p *Parser) isUnitInMultiUnits() bool {
	switch p.cur().Kind {
	case kwNANOSECOND, kwNANOSECONDS, kwMICROSECOND, kwMICROSECONDS,
		kwMILLISECOND, kwMILLISECONDS, kwSECOND, kwSECONDS,
		kwMINUTE, kwMINUTES, kwHOUR, kwHOURS,
		kwDAY, kwDAYS, kwWEEK, kwWEEKS,
		kwMONTH, kwMONTHS, kwYEAR, kwYEARS:
		return true
	}
	return false
}

func (p *Parser) isUnitInUnitToUnit() bool {
	switch p.cur().Kind {
	case kwSECOND, kwMINUTE, kwHOUR, kwDAY, kwMONTH, kwYEAR:
		return true
	}
	return false
}
