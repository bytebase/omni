package parser

import (
	"strconv"
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// Binding power constants for Pratt parsing (low to high).
const (
	bpNone       = 0
	bpOr         = 10 // OR
	bpAnd        = 20 // AND
	bpNot        = 30 // NOT (prefix)
	bpComparison = 40 // =, <>, <, >, <=, >=, != + IS, IN, BETWEEN, LIKE
	bpAdd        = 50 // +, -, ||
	bpMul        = 60 // *, /, %
	bpUnary      = 70 // unary -, +
	bpPostfix    = 80 // ::, COLLATE, OVER
	bpAccess     = 90 // :, [], .
)

// ---------------------------------------------------------------------------
// Core Pratt loop
// ---------------------------------------------------------------------------

// parseExpr is the entry point for expression parsing. It parses an
// expression using Pratt parsing / precedence climbing.
func (p *Parser) parseExpr() (ast.Node, error) {
	return p.parseExprPrec(bpNone + 1)
}

// parseExprPrec parses an expression with the given minimum binding power.
func (p *Parser) parseExprPrec(minBP int) (ast.Node, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	if minBP > bpNot && (p.curIs(kwNOT) || p.curIs(kwEXISTS) && p.nextIs('(')) {
		return nil, p.syntaxErrorAtCur() // a condition is no operand: a = NOT b
	}
	left, err := p.parsePrefixExpr()
	if err != nil {
		return nil, err
	}
	return p.parseInfix(left, minBP)
}

// parseInfix continues the expression left with the operators after it that
// bind at least as tightly as minBP.
func (p *Parser) parseInfix(left ast.Node, minBP int) (ast.Node, error) {
	var err error
	for {
		bp, op, special, ok := p.infixBindingPower()
		if !ok || bp < minBP || special == "DOT_ACCESS" && !takesDot(left) {
			break
		}
		if !takesOperator(left, bp, special) {
			return nil, p.syntaxErrorAtCur()
		}

		if special != "" {
			switch special {
			case "IS":
				left, err = p.parseIsExpr(left)
			case "BETWEEN":
				left, err = p.parseBetweenExpr(left)
			case "NOT_BETWEEN":
				left, err = p.parseBetweenExpr(left)
			case "IN":
				left, err = p.parseInExpr(left)
			case "NOT_IN":
				left, err = p.parseInExpr(left)
			case "LIKE":
				left, err = p.parseLikeExpr(left, ast.LikeOpLike, false)
			case "NOT_LIKE":
				left, err = p.parseLikeExpr(left, ast.LikeOpLike, true)
			case "ILIKE":
				left, err = p.parseLikeExpr(left, ast.LikeOpILike, false)
			case "NOT_ILIKE":
				left, err = p.parseLikeExpr(left, ast.LikeOpILike, true)
			case "RLIKE":
				left, err = p.parseLikeExpr(left, ast.LikeOpRLike, false)
			case "NOT_RLIKE":
				left, err = p.parseLikeExpr(left, ast.LikeOpRLike, true)
			case "REGEXP":
				left, err = p.parseLikeExpr(left, ast.LikeOpRegexp, false)
			case "NOT_REGEXP":
				left, err = p.parseLikeExpr(left, ast.LikeOpRegexp, true)
			case "DOUBLE_COLON":
				left, err = p.parseCastPostfix(left)
			case "COLLATE":
				left, err = p.parseCollatePostfix(left)
			case "OVER":
				left, err = p.parseOverPostfix(left)
			case "OUTER_JOIN":
				left, err = p.parseOuterJoinPostfix(left)
			case "COLON_ACCESS":
				left, err = p.parseColonAccess(left)
			case "BRACKET_ACCESS":
				left, err = p.parseBracketAccess(left)
			case "DOT_ACCESS":
				left, err = p.parseDotAccess(left)
			}
			if err != nil {
				return nil, err
			}
			continue
		}

		// Regular binary operator: consume the operator, parse right side.
		p.advance()
		var right ast.Node
		if bp == bpComparison && (p.curIs(kwANY) || p.curIs(kwALL) || p.curIs(kwSOME)) {
			right, err = p.parseQuantified()
		} else {
			right, err = p.parseExprPrec(bp + 1)
		}
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{
			Op:    op,
			Left:  left,
			Right: right,
			Loc:   ast.Loc{Start: ast.NodeLoc(left).Start, End: ast.NodeLoc(right).End},
		}
	}

	return left, nil
}

// takesOperator reports whether an operator that binds with bp may follow left.
// The account refuses an EXISTS as an operand, and after an IS, an IN or the ESCAPE
// of a LIKE another IS and what binds tighter than a comparison: a IS NULL IS NULL,
// a IN (1) + 1. In parentheses each is an operand.
func takesOperator(left ast.Node, bp int, special string) bool {
	switch left := left.(type) {
	case *ast.ExistsExpr:
		return bp < bpComparison
	case *ast.InExpr, *ast.IsExpr:
		return bp <= bpComparison && special != "IS"
	case *ast.LikeExpr:
		return left.Escape == nil || bp <= bpComparison && special != "IS"
	default:
		return true
	}
}

// takesDot reports whether a .field may follow left: a name or a path does. A
// colon or a bracket reads the parts of any other value, and the account refuses
// (a).b, f(a).b and a::VARIANT.b.
//
// https://docs.snowflake.com/en/user-guide/querying-semistructured
func takesDot(left ast.Node) bool {
	switch left.(type) {
	case *ast.AccessExpr, *ast.ColumnRef, *ast.DollarRef:
		return true
	default:
		return false
	}
}

// parseQuantified parses the ANY, ALL or SOME (<subquery>) of a comparison.
//
// https://docs.snowflake.com/en/sql-reference/operators-subquery
func (p *Parser) parseQuantified() (ast.Node, error) {
	tok := p.advance() // consume ANY, ALL or SOME
	query, err := p.parseSubquery()
	if err != nil {
		return nil, err
	}
	return &ast.QuantifiedExpr{
		All:   tok.Type == kwALL,
		Query: query,
		Loc:   ast.Loc{Start: tok.Loc.Start, End: query.Loc.End},
	}, nil
}

// infixBindingPower returns (bp, op, special, ok) for the current token.
// If special is non-empty, the caller must dispatch to the named handler
// instead of building a BinaryExpr.
func (p *Parser) infixBindingPower() (int, ast.BinaryOp, string, bool) {
	switch {
	// Logical
	case p.curIs(kwOR):
		return bpOr, ast.BinOr, "", true
	case p.curIs(kwAND):
		return bpAnd, ast.BinAnd, "", true

	// NOT as infix prefix for BETWEEN, IN, LIKE, ILIKE, RLIKE, REGEXP
	case p.curIs(kwNOT):
		switch {
		case p.nextIs(kwBETWEEN):
			return bpComparison, 0, "NOT_BETWEEN", true
		case p.nextIs(kwIN):
			return bpComparison, 0, "NOT_IN", true
		case p.nextIs(kwLIKE):
			return bpComparison, 0, "NOT_LIKE", true
		case p.nextIs(kwILIKE):
			return bpComparison, 0, "NOT_ILIKE", true
		case p.nextIs(kwRLIKE):
			return bpComparison, 0, "NOT_RLIKE", true
		default:
			// Check for REGEXP via tokIdent
			if p.nextIsUnquotedWord("REGEXP") {
				return bpComparison, 0, "NOT_REGEXP", true
			}
		}
		return 0, 0, "", false

	// Comparison operators
	case p.curIs('='):
		return bpComparison, ast.BinEq, "", true
	case p.curIs(tokNotEq):
		return bpComparison, ast.BinNe, "", true
	case p.curIs('<'):
		return bpComparison, ast.BinLt, "", true
	case p.curIs('>'):
		return bpComparison, ast.BinGt, "", true
	case p.curIs(tokLessEq):
		return bpComparison, ast.BinLe, "", true
	case p.curIs(tokGreaterEq):
		return bpComparison, ast.BinGe, "", true
	case p.curIs(kwIS):
		return bpComparison, 0, "IS", true
	case p.curIs(kwBETWEEN):
		return bpComparison, 0, "BETWEEN", true
	case p.curIs(kwIN):
		return bpComparison, 0, "IN", true
	case p.curIs(kwLIKE):
		return bpComparison, 0, "LIKE", true
	case p.curIs(kwILIKE):
		return bpComparison, 0, "ILIKE", true
	case p.curIs(kwRLIKE):
		return bpComparison, 0, "RLIKE", true

	// Arithmetic
	case p.curIs('+'):
		return bpAdd, ast.BinAdd, "", true
	case p.curIs('-'):
		return bpAdd, ast.BinSub, "", true
	case p.curIs(tokConcat):
		return bpAdd, ast.BinConcat, "", true
	case p.curIs('*'):
		return bpMul, ast.BinMul, "", true
	case p.curIs('/'):
		return bpMul, ast.BinDiv, "", true
	case p.curIs('%'):
		return bpMul, ast.BinMod, "", true

	// Postfix: (+) legacy Oracle-style outer-join marker. Only treat a '('
	// as an operator when it forms exactly `(+)`; otherwise a leading '(' is
	// not an infix operator here (function-call parens are consumed by the
	// primary parser).
	case p.curIs('('):
		if p.atOuterJoinMarker() {
			return bpPostfix, 0, "OUTER_JOIN", true
		}
		return 0, 0, "", false

	// Postfix: :: cast
	case p.curIs(tokDoubleColon):
		return bpPostfix, 0, "DOUBLE_COLON", true

	// Postfix: COLLATE
	case p.curIs(kwCOLLATE) && !p.clauseWordIsAlias(columnAliasWords):
		return bpPostfix, 0, "COLLATE", true

	// Postfix: OVER
	case p.curIs(kwOVER):
		return bpPostfix, 0, "OVER", true

	// Access: : (JSON path)
	case p.curIs(':'):
		return bpAccess, 0, "COLON_ACCESS", true

	// Access: [ (array subscript)
	case p.curIs('['):
		return bpAccess, 0, "BRACKET_ACCESS", true

	// Access: . (dot path) — only for semi-structured chaining after :/[]
	case p.curIs('.'):
		// Dot access is tricky: we only want to treat . as an access operator
		// when the left side is an AccessExpr (semi-structured chaining).
		// Otherwise . is not an infix expression operator (it's handled in
		// identifier parsing for column refs).
		return bpAccess, 0, "DOT_ACCESS", true
	}

	// Check for REGEXP via tokIdent (not a keyword in F2)
	if p.curIsUnquotedWord("REGEXP") {
		return bpComparison, 0, "REGEXP", true
	}

	return 0, 0, "", false
}

// ---------------------------------------------------------------------------
// Prefix dispatch
// ---------------------------------------------------------------------------

// startsPriorOperand reports whether cur starts what an account reads after PRIOR:
// a column, a bind, a sign, an array or parentheses, but no literal and no call.
func (p *Parser) startsPriorOperand() bool {
	for _, start := range []int{'(', '[', '-', '+', ':', tokVariable, kwCURRENT_DATE, kwCURRENT_TIME, kwCURRENT_TIMESTAMP} {
		if p.curIs(start) {
			return true
		}
	}
	return p.isIdentToken() && !p.curIs(kwPRIOR) && !p.nextIs('(') && !p.nextIs(tokString)
}

// parsePrefixExpr handles prefix unary operators (-, +, NOT) and delegates
// everything else to parsePrimaryExpr.
func (p *Parser) parsePrefixExpr() (ast.Node, error) {
	switch {
	case p.atSpread():
		// ** <array>
		// https://docs.snowflake.com/en/sql-reference/operators-expansion
		start := p.advance().Loc.Start
		p.advance() // consume the second *
		operand, err := p.parseExprPrec(bpUnary)
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{
			Op:   ast.UnarySpread,
			Expr: operand,
			Loc:  ast.Loc{Start: start, End: ast.NodeLoc(operand).End},
		}, nil

	case p.curIs('-'):
		start := p.cur.Loc
		p.advance()
		operand, err := p.parseExprPrec(bpUnary)
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{
			Op:   ast.UnaryMinus,
			Expr: operand,
			Loc:  ast.Loc{Start: start.Start, End: ast.NodeLoc(operand).End},
		}, nil

	case p.curIs('+'):
		start := p.cur.Loc
		p.advance()
		operand, err := p.parseExprPrec(bpUnary)
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{
			Op:   ast.UnaryPlus,
			Expr: operand,
			Loc:  ast.Loc{Start: start.Start, End: ast.NodeLoc(operand).End},
		}, nil

	case p.curIs(kwNOT):
		start := p.cur.Loc
		p.advance()
		operand, err := p.parseExprPrec(bpNot)
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{
			Op:   ast.UnaryNot,
			Expr: operand,
			Loc:  ast.Loc{Start: start.Start, End: ast.NodeLoc(operand).End},
		}, nil

	case p.curIs(kwPRIOR):
		// PRIOR <operand> — hierarchical-query prefix operator used inside
		// CONNECT BY conditions. Binds tightly to the following operand. Only
		// treated as an operator inside a CONNECT BY clause; elsewhere PRIOR is
		// a non-reserved identifier and falls through to parsePrimaryExpr.
		if p.inConnectBy {
			start := p.cur.Loc
			p.advance()
			if !p.startsPriorOperand() {
				return nil, p.syntaxErrorAtCur()
			}
			operand, err := p.parseExprPrec(bpUnary)
			if err != nil {
				return nil, err
			}
			return &ast.UnaryExpr{
				Op:   ast.UnaryPrior,
				Expr: operand,
				Loc:  ast.Loc{Start: start.Start, End: ast.NodeLoc(operand).End},
			}, nil
		}
		return p.parsePrimaryExpr()

	case p.curIs(kwEXISTS):
		existsTok := p.advance()
		sub, err := p.parseRowsSubquery()
		if err != nil {
			return nil, err
		}
		return &ast.ExistsExpr{Query: sub.Query, Loc: ast.Loc{Start: existsTok.Loc.Start, End: sub.Loc.End}}, nil

	default:
		return p.parsePrimaryExpr()
	}
}

// ---------------------------------------------------------------------------
// Primary expression dispatch
// ---------------------------------------------------------------------------

// parsePrimaryExpr parses atomic expressions: literals, identifiers,
// function calls, parenthesized expressions, CASE, CAST, IFF, array/JSON
// literals, and lambda expressions.
func (p *Parser) parsePrimaryExpr() (ast.Node, error) {
	switch {
	case p.curIs(tokInt):
		tok := p.advance()
		return &ast.Literal{
			Kind:  ast.LitInt,
			Value: tok.Str,
			Ival:  tok.Ival,
			Loc:   tok.Loc,
		}, nil

	case p.curIs(tokFloat), p.curIs(tokReal):
		tok := p.advance()
		return &ast.Literal{
			Kind:  ast.LitFloat,
			Value: tok.Str,
			Loc:   tok.Loc,
		}, nil

	case p.curIs(tokString):
		tok := p.advance()
		return &ast.Literal{
			Kind:  ast.LitString,
			Value: tok.Str,
			Loc:   tok.Loc,
		}, nil

	case p.curIs(kwTRUE):
		tok := p.advance()
		return &ast.Literal{
			Kind:  ast.LitBool,
			Value: tok.Str,
			Bval:  true,
			Loc:   tok.Loc,
		}, nil

	case p.curIs(kwFALSE):
		tok := p.advance()
		return &ast.Literal{
			Kind:  ast.LitBool,
			Value: tok.Str,
			Bval:  false,
			Loc:   tok.Loc,
		}, nil

	case p.curIs(kwNULL):
		tok := p.advance()
		return &ast.Literal{
			Kind:  ast.LitNull,
			Value: tok.Str,
			Loc:   tok.Loc,
		}, nil

	case p.curIs('('):
		return p.parseParenExpr()

	case p.curIs(kwCASE):
		return p.parseCaseExpr()

	case p.curIs(kwCAST):
		return p.parseCastExpr()

	case p.curIs(kwTRY_CAST):
		return p.parseTryCastExpr()

	case p.curIs(kwIFF) && p.nextIs('('):
		return p.parseIffExpr()

	case p.curIs(kwROW) && p.nextIs('('):
		start := p.advance().Loc.Start
		p.advance() // consume (
		items, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		end, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		return &ast.RowExpr{Items: items, Loc: ast.Loc{Start: start, End: end.Loc.End}}, nil

	case p.curIs('['):
		return p.parseArrayLiteral()

	case p.curIs('{'):
		if p.startsEscape() {
			return p.parseEscape()
		}
		return p.parseJsonLiteral()

	case p.curIs(tokVariable):
		// $N positional column ref or $<name> session/scripting variable. The
		// lexer strips the leading '$' (Str holds the bare name) and folds both
		// forms into tokVariable. A lone '$' is emitted as a bare ASCII token,
		// not tokVariable, so it falls through to the default error branch.
		return p.parseDollarRef(nil), nil

	case p.curIs(':'), p.curIs('?'):
		return p.parseBind()

	// Reserved keywords that are also common zero-argument functions:
	// CURRENT_TIMESTAMP([prec]), CURRENT_DATE, CURRENT_TIME([prec]).
	// Snowflake allows them both with and without parentheses.
	case p.curIs(kwCURRENT_TIMESTAMP), p.curIs(kwCURRENT_DATE), p.curIs(kwCURRENT_TIME):
		tok := p.advance()
		name := ast.ObjectName{
			Name: ast.Ident{Name: tok.Str, Loc: tok.Loc},
			Loc:  tok.Loc,
		}
		if p.curIs('(') {
			return p.parseFuncCall(name, tok.Loc)
		}
		// Without parens — treat as a no-arg function call.
		return &ast.FuncCallExpr{Name: name, Loc: tok.Loc}, nil

	default:
		// INTERVAL '<value>' literal (e.g. INTERVAL '1 day'). INTERVAL is a
		// non-reserved keyword, so it is only treated as an interval literal when
		// immediately followed by a string literal; otherwise it falls through to
		// identifier handling so a column literally named "interval" still parses.
		if p.curIs(kwINTERVAL) && p.nextIs(tokString) && !p.peekNext().XPrefix {
			return p.parseIntervalExpr()
		}

		if p.startsTypedLiteral() {
			return p.parseTypedLiteral()
		}

		// Identifier-based: column ref or function call
		if p.isIdentToken() {
			return p.parseIdentExpr()
		}

		if p.atKeywordFunction() {
			tok := p.advance()
			return p.parseFuncCall(ast.ObjectName{Name: ast.Ident{Name: tok.Str, Loc: tok.Loc}, Loc: tok.Loc}, tok.Loc)
		}

		return nil, p.syntaxErrorAtCur()
	}
}

// parseBind parses a value given when the statement runs: a ?, :<n> or a
// Snowflake Scripting :<variable>, which any keyword may name.
//
// https://docs.snowflake.com/en/sql-reference/bind-variables
func (p *Parser) parseBind() (*ast.BindVariable, error) {
	mark := p.advance() // consume ? or :
	bind := &ast.BindVariable{Placeholder: true, Loc: mark.Loc}
	if mark.Type == '?' {
		return bind, nil
	}
	if !p.curIs(tokInt) && !p.curIs(tokIdent) && p.cur.Type < 700 {
		return nil, p.syntaxErrorAtCur()
	}
	name := p.advance()
	bind.Name = ast.Ident{Name: name.Str, Loc: name.Loc}
	bind.Placeholder = name.Type == tokInt
	bind.Loc.End = name.Loc.End
	return bind, nil
}

// keywordFunctions are the reserved words that also name a built-in function.
//
// https://docs.snowflake.com/en/sql-reference/functions-string
var keywordFunctions = map[int]bool{
	kwILIKE: true, kwINSERT: true, kwLEFT: true, kwLIKE: true, kwRIGHT: true, kwRLIKE: true,
}

// atKeywordFunction reports whether cur is a reserved word that calls the
// function of its name, as in LEFT(a, 1).
func (p *Parser) atKeywordFunction() bool {
	return keywordFunctions[p.cur.Type] && p.nextIs('(')
}

// parseIntervalExpr parses an interval constant or literal. On entry cur is the
// INTERVAL keyword and the following token is a string literal (the caller has
// confirmed both).
//
//	INTERVAL '<integer> [ <date_time_part> ] [ , ... ]'
//	INTERVAL '[ <sign> ] <string>' <qualifier>
//
// A unit after the string is the qualifier, never an alias, even where the
// string names units too: a Snowflake account parses INTERVAL '1 day' DAY AS a.
// The string is kept as written.
//
// https://docs.snowflake.com/en/sql-reference/data-types-datetime
func (p *Parser) parseIntervalExpr() (ast.Node, error) {
	kwTok := p.advance() // consume INTERVAL
	tok, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	iv := &ast.IntervalExpr{Value: &ast.Literal{Kind: ast.LitString, Value: tok.Str, Loc: tok.Loc}}
	if p.startsIntervalQualifier() {
		if iv.Qualifier, err = p.parseIntervalQualifier(true); err != nil {
			return nil, err
		}
	}
	iv.Loc = ast.Loc{Start: kwTok.Loc.Start, End: p.prev.Loc.End}
	return iv, nil
}

// atString reports whether cur is a string that is not a binary one, X'01'.
func (p *Parser) atString() bool {
	return p.curIs(tokString) && !p.cur.XPrefix
}

// startsTypedLiteral reports whether cur is the type of a typed string
// constant, which is a type directly before a string:
//
//	<type> '<string>'
//	PERIOD(<element_type>) '<string>'
//
// The pages write DATE, TIME, TIMESTAMP, DECFLOAT, IPADDRESS and UUID. The server
// reads any word that may name a type, but those of noConstantTypes, so
// FULL_TEXT(c, ANALYZER 'x') needs no grammar of its own.
//
// https://docs.snowflake.com/en/sql-reference/data-types-datetime
// https://docs.snowflake.com/en/sql-reference/data-types-numeric
// https://docs.snowflake.com/en/sql-reference/data-types-ipaddress
// https://docs.snowflake.com/en/sql-reference/data-types-uuid
// https://docs.snowflake.com/en/sql-reference/data-types-period
func (p *Parser) startsTypedLiteral() bool {
	if p.startsPeriodLiteral() {
		return true
	}
	if !p.isIdentToken() || p.curIs(tokQuotedIdent) || keywordReserved[p.cur.Type] {
		return false
	}
	word := strings.ToUpper(p.cur.Str)
	return !notTypes[word] && !noConstantTypes[word] && p.nextIs(tokString) && !p.peekNext().XPrefix
}

// startsPeriodLiteral reports whether cur is a PERIOD type directly before a
// string. PERIOD(X) alone calls a function, so it looks past the parenthesis.
func (p *Parser) startsPeriodLiteral() bool {
	if !p.curWord("PERIOD") || !p.nextIs('(') {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume PERIOD
	p.advance() // consume (
	switch {
	case p.curIs(kwDATE), p.curIs(kwTIME), p.curIs(kwDATETIME), p.curIs(kwTIMESTAMP),
		p.curIs(kwTIMESTAMP_LTZ), p.curIs(kwTIMESTAMP_NTZ), p.curIs(kwTIMESTAMP_TZ):
	default:
		return false
	}
	if _, err := p.parseDataType(); err != nil || !p.curIs(')') {
		return false
	}
	p.advance() // consume )
	return p.curIs(tokString)
}

// parseTypedLiteral reads the constant startsTypedLiteral found.
func (p *Parser) parseTypedLiteral() (ast.Node, error) {
	typ, err := p.parseDataType()
	if err != nil {
		return nil, err
	}
	tok, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	return &ast.TypedLiteral{
		Type:  typ,
		Value: &ast.Literal{Kind: ast.LitString, Value: tok.Str, Loc: tok.Loc},
		Loc:   ast.Loc{Start: typ.Loc.Start, End: tok.Loc.End},
	}, nil
}

// isIdentToken reports whether the current token is usable as an identifier
// in expression context: tokIdent, tokQuotedIdent, or a keyword that can name a
// column there (reservedNames).
func (p *Parser) isIdentToken() bool {
	switch {
	case p.curIs(tokIdent), p.curIs(tokQuotedIdent):
		return true
	}
	return p.cur.Type >= 700 && (!keywordReserved[p.cur.Type] || reservedNames[p.cur.Type])
}

// ---------------------------------------------------------------------------
// Primary expression helpers
// ---------------------------------------------------------------------------

// parseIdentExpr parses an identifier that could be a column ref, function
// call, or a multi-part dotted name followed by function call/star.
func (p *Parser) parseIdentExpr() (ast.Node, error) {
	if model := p.acceptModel(); model != nil {
		return p.parseMethodCall(*model)
	}
	first, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	// Check for function call: name( — but a following `(+)` is the
	// Oracle-style outer-join marker, not a call, so leave it for the infix
	// postfix loop to consume.
	if p.curIs('(') && !p.atOuterJoinMarker() {
		arg, inTableCall := p.peekNext(), p.inTableCall
		call, err := p.parseFuncCall(ast.ObjectName{Name: first, Loc: first.Loc}, first.Loc)
		if err != nil {
			return nil, err
		}
		if first.Quoted || !strings.EqualFold(first.Name, "IDENTIFIER") || inTableCall {
			return call, nil // TABLE(IDENTIFIER(...)) calls a function of that name
		}
		if err := checkIdentifierCall(call, arg); err != nil {
			return nil, err
		}
		if !p.curIs('(') || p.atOuterJoinMarker() {
			return call, nil
		}
		// IDENTIFIER('f')(1) calls the function the string names. The name is
		// kept as written, as parseIdentifierFuncPart keeps one.
		//
		// https://docs.snowflake.com/en/sql-reference/identifier-literal
		name := ast.Ident{Name: p.srcSlice(call.Loc.Start, call.Loc.End), Loc: call.Loc}
		return p.parseFuncCall(ast.ObjectName{Name: name, Loc: call.Loc}, call.Loc)
	}

	if p.curIs(tokBang) {
		return p.parseMethodCall(ast.ObjectName{Name: first, Loc: first.Loc})
	}

	// Check for qualified name: name.name or name.name.name
	if p.curIs('.') {
		// Could be schema.table.column or table.column or table.*
		// But be careful: dot access for semi-structured data is handled in
		// the infix loop (DOT_ACCESS). Here we only handle standard SQL
		// dotted column references.
		return p.parseDottedIdentOrFunc(first)
	}

	// Simple column ref (1 part).
	return &ast.ColumnRef{
		Parts: []ast.Ident{first},
		Loc:   first.Loc,
	}, nil
}

// parseDollarRef builds a *ast.DollarRef from the current tokVariable token,
// consuming it. qualifier is the optional leading table/alias qualifier (e.g.
// the d in d.$1) or nil for a bare $-reference. The leading '$' was stripped by
// the lexer, so the token text is the bare name; Positional is set when that
// text is composed solely of decimal digits ($1, $2, ...).
//
// The caller must ensure p.cur.Type == tokVariable.
func (p *Parser) parseDollarRef(qualifier *ast.ObjectName) *ast.DollarRef {
	tok := p.advance() // consume the $-token
	start := tok.Loc.Start
	if qualifier != nil {
		start = qualifier.Loc.Start
	}
	return &ast.DollarRef{
		Qualifier:  qualifier,
		Name:       tok.Str,
		Positional: isAllDigits(tok.Str),
		Loc:        ast.Loc{Start: start, End: tok.Loc.End},
	}
}

// isAllDigits reports whether s is non-empty and every byte is a decimal digit.
// A tokVariable text is always non-empty (the lexer only emits it for '$'
// followed by at least one [A-Za-z0-9_] character), but the empty guard keeps
// the predicate honest for any other caller.
func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// parseDottedIdentOrFunc handles dotted names after the first ident.
// Returns a ColumnRef, DollarRef, or FuncCallExpr depending on what
// follows.
func (p *Parser) parseDottedIdentOrFunc(first ast.Ident) (ast.Node, error) {
	parts := []ast.Ident{first}
	leftOut := false // whether the name leaves its schema out: db..t

	for p.curIs('.') {
		p.advance() // consume '.'
		if len(parts) == 1 && p.curIs('.') {
			parts = append(parts, publicIdent(p.advance()))
			leftOut = true
			if p.curIs(tokVariable) {
				return nil, p.syntaxErrorAtCur()
			}
		}

		// table.$N — positional column ref qualified by a table alias/name
		// (e.g. d.$1 in a COPY transform). The accumulated dotted parts become
		// the DollarRef qualifier, mirroring the table.* case above.
		if p.curIs(tokVariable) {
			qualifier := objectNameOf(parts)
			return p.parseDollarRef(&qualifier), nil
		}

		if p.atKeywordFunction() {
			tok := p.advance()
			parts = append(parts, ast.Ident{Name: tok.Str, Loc: tok.Loc})
		} else {
			ident, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			parts = append(parts, ident)
		}

		// Check for function call: schema.func( — but a following `(+)` is the
		// Oracle-style outer-join marker on a qualified column ref (e.g.
		// t2.c2(+)), not a call, so leave it for the infix postfix loop.
		if p.curIs('(') && !p.atOuterJoinMarker() {
			return p.parseFuncCall(objectNameOf(parts), ast.Loc{Start: first.Loc.Start})
		}
		if p.curIs(tokBang) && !leftOut && len(parts) <= 3 {
			return p.parseMethodCall(objectNameOf(parts))
		}

		if len(parts) >= 4 {
			break // max 4 parts for column ref
		}
	}
	if leftOut && (len(parts) < 4 || p.curIs('.')) {
		// db..t is a table, not a column.
		return nil, p.syntaxErrorAtCur()
	}

	return &ast.ColumnRef{
		Parts: parts,
		Loc:   ast.Loc{Start: parts[0].Loc.Start, End: parts[len(parts)-1].Loc.End},
	}, nil
}

// objectNameOf returns the object that the one to three parts name, or for
// more the last of them.
func objectNameOf(parts []ast.Ident) ast.ObjectName {
	last := parts[len(parts)-1]
	name := ast.ObjectName{Name: last, Loc: ast.Loc{Start: parts[0].Loc.Start, End: last.Loc.End}}
	switch len(parts) {
	case 1:
	case 2:
		name.Schema = parts[0]
	case 3:
		name.Database, name.Schema = parts[0], parts[1]
	default:
		name.Loc = last.Loc
	}
	return name
}

// publicIdent returns the schema that <database>..<object> leaves out, at the
// second dot.
//
// https://docs.snowflake.com/en/sql-reference/name-resolution
func publicIdent(dot Token) ast.Ident {
	return ast.Ident{Name: "PUBLIC", Loc: ast.Loc{Start: dot.Loc.Start, End: dot.Loc.Start}}
}

// acceptModel consumes the MODEL( <name> [ , <version> ] ) that names a version of a
// model before a !<method>, and returns it as written, as parseIdentifierFuncPart
// does an IDENTIFIER( ... ). Any other MODEL is a name, for which it returns nil.
//
// https://docs.snowflake.com/en/sql-reference/commands-model
func (p *Parser) acceptModel() *ast.ObjectName {
	if !p.nextIs('(') || !p.curIsUnquotedWord("MODEL") {
		return nil
	}
	snap := p.snapshot()
	start := p.advance().Loc.Start
	p.advance() // consume '('
	_, err := p.parseObjectName()
	if _, ok := p.match(','); err == nil && ok {
		_, err = p.parseIdent()
	}
	if _, ok := p.match(')'); err != nil || !ok || !p.curIs(tokBang) {
		p.restore(snap)
		return nil
	}
	loc := ast.Loc{Start: start, End: p.prev.Loc.End}
	return &ast.ObjectName{Name: ast.Ident{Name: p.srcSlice(loc.Start, loc.End), Loc: loc}, Loc: loc}
}

// parseMethodCall parses the !<method>( ... ) after the object it is called on.
//
// https://docs.snowflake.com/en/sql-reference/snowflake-db-classes
func (p *Parser) parseMethodCall(object ast.ObjectName) (*ast.FuncCallExpr, error) {
	p.advance() // consume '!'
	method, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	if !p.curIs('(') {
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseCallRest(&ast.FuncCallExpr{Name: object, Method: method, Loc: ast.Loc{Start: object.Loc.Start}})
}

// parseFuncCall parses a function call starting after the opening '('.
// The name and startLoc identify the function name and its starting position.
func (p *Parser) parseFuncCall(name ast.ObjectName, startLoc ast.Loc) (*ast.FuncCallExpr, error) {
	return p.parseCallRest(&ast.FuncCallExpr{Name: name, Loc: ast.Loc{Start: startLoc.Start}})
}

// parseCallRest parses the arguments of the call fc, whose '(' is cur, and the
// clauses after them.
func (p *Parser) parseCallRest(fc *ast.FuncCallExpr) (*ast.FuncCallExpr, error) {
	p.advance() // consume '('
	ofTable := p.inTableCall
	p.inTableCall = false

	// builtin is the name of a call that can be of a built-in function whose
	// arguments have a syntax of their own.
	var builtin string
	if fc.Method.IsEmpty() && fc.Name.Schema.IsEmpty() && !fc.Name.Name.Quoted {
		builtin = strings.ToUpper(fc.Name.Name.Name)
	}

	// COUNT(*) special handling
	if fc.Method.IsEmpty() && strings.EqualFold(fc.Name.Name.Name, "COUNT") && p.curIs('*') && p.nextIs(')') {
		p.advance()
		fc.Star = true
		fc.Loc.End = p.advance().Loc.End
		return fc, nil
	}

	// DISTINCT handling for aggregates like COUNT(DISTINCT x). ALL is the default.
	if fc.Method.IsEmpty() && p.curIs(kwDISTINCT) {
		p.advance()
		fc.Distinct = true
	} else if fc.Method.IsEmpty() && !ofTable && p.curIs(kwALL) {
		p.advance()
	}

	// TRIM special handling: TRIM( expr ) or TRIM( LEADING|TRAILING|BOTH expr FROM expr )
	// We parse TRIM as a regular function call with arguments.

	if twoArgs := builtin == "DATE_PART" || builtin == "EXTRACT" || builtin == "POSITION"; twoArgs || !p.curIs(')') {
		if twoArgs && fc.Distinct {
			return nil, p.syntaxErrorAtCur()
		}
		args, err := p.parseCallArgs(builtin, ofTable)
		if err != nil {
			return nil, err
		}
		fc.Args = args
		if len(args) == 1 && (builtin == "FIRST_VALUE" || builtin == "LAST_VALUE") {
			fc.Nulls = p.parseNullTreatment()
		}
	}

	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	fc.Loc.End = closeTok.Loc.End

	if nullTreatmentFunctions[builtin] {
		if builtin == "NTH_VALUE" && p.atFromFirstOrLast() {
			p.advance() // consume FROM
			fc.FromLast = p.advance().Type == kwLAST
		}
		if nulls := p.parseNullTreatment(); nulls != ast.NullsDefault {
			fc.Nulls = nulls
		}
		fc.Loc.End = p.prev.Loc.End
	}

	// Check for WITHIN GROUP (ORDER BY ...)
	if p.curIs(kwWITHIN) {
		p.advance() // consume WITHIN
		if _, err := p.expect(kwGROUP); err != nil {
			return nil, err
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwORDER); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		orderItems, err := p.parseOrderByList()
		if err != nil {
			return nil, err
		}
		fc.OrderBy = orderItems
		closeOrd, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		fc.Loc.End = closeOrd.Loc.End
	}

	return fc, nil
}

// parseCallArgs parses the arguments of a call. builtin is the upper-case name
// of the built-in function it can be of, and ofTable whether it is the call in
// TABLE(...).
func (p *Parser) parseCallArgs(builtin string, ofTable bool) ([]ast.Node, error) {
	switch {
	case (builtin == "EXTRACT" || builtin == "DATE_PART") && isNameToken(p.cur.Type) && p.nextIs(kwFROM):
		// EXTRACT(<part> FROM <expr>)
		// https://docs.snowflake.com/en/sql-reference/functions/extract
		// https://docs.snowflake.com/en/sql-reference/functions/date_part
		part := p.advance()
		p.advance() // consume FROM
		from, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return []ast.Node{&ast.Literal{Kind: ast.LitString, Value: part.Str, Loc: part.Loc}, from}, nil

	case builtin == "EXTRACT" || builtin == "DATE_PART":
		// EXTRACT(<part>, <expr>)
		part, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		from, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return []ast.Node{part, from}, nil

	case p.startsQuery():
		// A query can be the only argument without parentheses of its own.
		start := p.cur.Loc.Start
		query, err := p.parseQueryExpr()
		if err != nil {
			return nil, err
		}
		return []ast.Node{&ast.SubqueryExpr{Query: query, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}}, nil

	case builtin == "POSITION" && !p.nextIs(tokAssoc):
		// POSITION(<expr1> IN <expr2>)
		// https://docs.snowflake.com/en/sql-reference/functions/position
		first, err := p.parseExprPrec(bpComparison + 1)
		if err != nil {
			return nil, err
		}
		if p.curIs(kwIN) {
			p.advance() // consume IN
			second, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			return []ast.Node{first, second}, nil
		}
		if p.curIs(kwIS) { // the one comparison it reads here
			if first, err = p.parseInfix(first, bpComparison); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		rest, err := p.parseFuncArgList(ofTable)
		if err != nil {
			return nil, err
		}
		return append([]ast.Node{first}, rest...), nil
	}

	args, err := p.parseFuncArgList(ofTable)
	if err != nil || len(args) > 1 {
		return args, err
	}
	args[0], err = p.parseQueryRest(args[0], ast.NodeLoc(args[0]).Start)
	return args, err
}

// nullTreatmentFunctions are the window functions that take IGNORE NULLS or
// RESPECT NULLS after their arguments.
//
// https://docs.snowflake.com/en/sql-reference/functions-window-syntax
var nullTreatmentFunctions = map[string]bool{
	"FIRST_VALUE": true, "LAG": true, "LAST_VALUE": true, "LEAD": true, "NTH_VALUE": true,
}

func (p *Parser) parseNullTreatment() ast.NullTreatment {
	nulls := ast.NullsDefault
	switch {
	case p.curIs(kwIGNORE) && p.nextIs(kwNULLS):
		nulls = ast.NullsIgnore
	case p.curIs(kwRESPECT) && p.nextIs(kwNULLS):
		nulls = ast.NullsRespect
	default:
		return nulls
	}
	p.advance() // consume IGNORE or RESPECT
	p.advance() // consume NULLS
	return nulls
}

// atFromFirstOrLast reports whether cur starts the FROM FIRST or FROM LAST of
// NTH_VALUE rather than a FROM clause that reads a table of that name.
func (p *Parser) atFromFirstOrLast() bool {
	if !p.curIs(kwFROM) || !p.nextIs(kwFIRST) && !p.nextIs(kwLAST) {
		return false
	}
	saved := p.snapshot()
	defer p.restore(saved)
	p.advance() // consume FROM
	p.advance() // consume FIRST or LAST
	return p.curIs(kwOVER) || (p.curIs(kwIGNORE) || p.curIs(kwRESPECT)) && p.nextIs(kwNULLS)
}

// atOuterJoinMarker reports whether the parser is positioned exactly at a
// legacy Oracle-style outer-join marker `(+)` — i.e. cur is '(', the next
// token is '+', and the one after that is ')'. It performs a side-effect-free
// three-token lookahead by snapshotting and restoring the token-stream state
// (cur/prev/buffered-next plus the lexer byte position and error count), so it
// can be called speculatively at any '(' to decide whether that paren opens a
// function-call argument list or is the outer-join marker.
//
// Going through the lexer (rather than raw byte scanning) makes the check
// robust to intervening whitespace and comments, e.g. `t2.c2 (+)` and
// `t2.c2 /* */ ( + )` both match.
func (p *Parser) atOuterJoinMarker() bool {
	if !p.curIs('(') {
		return false
	}
	// First lookahead token (immediately after '(') must be '+'.
	if !p.nextIs('+') {
		return false
	}

	// Need one more token of lookahead (past '+'). Snapshot the full
	// token-stream state, advance twice, inspect, then restore exactly.
	savedCur := p.cur
	savedPrev := p.prev
	savedNextBuf := p.nextBuf
	savedHasNext := p.hasNext
	savedLexPos := p.lexer.pos
	savedErrCount := len(p.lexer.errors)

	p.advance() // consume '('  (cur is now '+')
	p.advance() // consume '+'  (cur is the token after '+')
	isMarker := p.curIs(')')

	// Restore.
	p.cur = savedCur
	p.prev = savedPrev
	p.nextBuf = savedNextBuf
	p.hasNext = savedHasNext
	p.lexer.pos = savedLexPos
	if len(p.lexer.errors) > savedErrCount {
		p.lexer.errors = p.lexer.errors[:savedErrCount]
	}

	return isMarker
}

// parseOuterJoinPostfix consumes a `(+)` outer-join marker (cur is '(') and
// wraps left in an *ast.OuterJoinExpr. The caller (the infix loop) only invokes
// this when atOuterJoinMarker has already confirmed the `( + )` shape, so each
// expect here is guaranteed to succeed and the function always makes progress.
func (p *Parser) parseOuterJoinPostfix(left ast.Node) (ast.Node, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	if _, err := p.expect('+'); err != nil {
		return nil, err
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	return &ast.OuterJoinExpr{
		Operand: left,
		Loc:     ast.Loc{Start: ast.NodeLoc(left).Start, End: closeTok.Loc.End},
	}, nil
}

// parseParenExpr parses a parenthesized expression or subquery.
// A query after the open paren is a SubqueryExpr. Several expressions are a RowExpr.
func (p *Parser) parseParenExpr() (ast.Node, error) {
	if p.startsParenQuery() {
		return p.parseSubquery()
	}
	openTok := p.advance() // consume '('

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	rest, err := p.parseQueryRest(expr, openTok.Loc.Start)
	if err != nil {
		return nil, err
	}
	if sub, ok := rest.(*ast.SubqueryExpr); ok && rest != expr {
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		sub.Loc.End = closeTok.Loc.End
		return sub, nil
	}

	if p.curIs(',') {
		p.advance() // consume ','
		items, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		return &ast.RowExpr{
			Items: append([]ast.Node{expr}, items...),
			Loc:   ast.Loc{Start: openTok.Loc.Start, End: closeTok.Loc.End},
		}, nil
	}

	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}

	return &ast.ParenExpr{
		Expr: expr,
		Loc:  ast.Loc{Start: openTok.Loc.Start, End: closeTok.Loc.End},
	}, nil
}

// parseRowsSubquery parses the subquery of FROM or EXISTS, which may be a CALL that
// defines its procedure in place:
//
//	( { <query> | WITH <name> AS PROCEDURE ... CALL <name> ( ... ) } )
//
// https://docs.snowflake.com/en/sql-reference/sql/call-with
func (p *Parser) parseRowsSubquery() (*ast.SubqueryExpr, error) {
	if !p.curIs('(') || !p.nextIs(kwWITH) {
		return p.parseSubquery()
	}
	snap := p.snapshot()
	start := p.advance().Loc.Start // consume '('
	if !p.startsCallWith() {
		p.restore(snap)
		return p.parseSubquery()
	}
	call, err := p.parseWithStmt()
	if err != nil {
		return nil, err
	}
	end, err := p.expect(')')
	return &ast.SubqueryExpr{Query: call, Loc: ast.Loc{Start: start, End: end.Loc.End}}, err
}

// startsCallWith reports whether cur starts WITH <name> AS PROCEDURE.
func (p *Parser) startsCallWith() bool {
	if !p.curIs(kwWITH) {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume WITH
	if !isNameToken(p.cur.Type) {
		return false
	}
	p.advance() // consume the name
	return p.curIs(kwAS) && p.nextIs(kwPROCEDURE)
}

// parseSubquery parses ( <query> ).
func (p *Parser) parseSubquery() (*ast.SubqueryExpr, error) {
	openTok, err := p.expect('(')
	if err != nil {
		return nil, err
	}
	query, err := p.parseQueryExpr()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	return &ast.SubqueryExpr{Query: query, Loc: ast.Loc{Start: openTok.Loc.Start, End: closeTok.Loc.End}}, nil
}

// parseQueryRest returns expr, or where expr is a query in parentheses that
// more of a query follows, as in ((SELECT 1) UNION (SELECT 2)), the whole of
// that query, which starts at start.
func (p *Parser) parseQueryRest(expr ast.Node, start int) (ast.Node, error) {
	sub, ok := expr.(*ast.SubqueryExpr)
	if !ok || !p.startsSetOp() && !p.startsQueryTail() {
		return expr, nil
	}
	query, err := p.parseSetOpChain(sub.Query, sub.Loc.Start, true)
	if err != nil {
		return nil, err
	}
	return &ast.SubqueryExpr{Query: query, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}, nil
}

// parseCaseExpr parses a CASE expression (simple or searched).
func (p *Parser) parseCaseExpr() (*ast.CaseExpr, error) {
	caseTok := p.advance() // consume CASE

	ce := &ast.CaseExpr{
		Loc: ast.Loc{Start: caseTok.Loc.Start},
	}

	// Determine if this is a simple CASE (CASE expr WHEN ...) or
	// searched CASE (CASE WHEN ...).
	if !p.curIs(kwWHEN) {
		// Simple CASE: parse the operand expression.
		operand, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		ce.Kind = ast.CaseSimple
		ce.Operand = operand
	} else {
		ce.Kind = ast.CaseSearched
	}

	// Parse WHEN clauses.
	for p.curIs(kwWHEN) {
		whenTok := p.advance() // consume WHEN
		cond, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return nil, err
		}
		result, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		ce.Whens = append(ce.Whens, &ast.WhenClause{
			Cond:   cond,
			Result: result,
			Loc:    ast.Loc{Start: whenTok.Loc.Start, End: ast.NodeLoc(result).End},
		})
	}

	if len(ce.Whens) == 0 {
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "expected WHEN in CASE expression",
		}
	}

	// Optional ELSE.
	if p.curIs(kwELSE) {
		p.advance() // consume ELSE
		elseExpr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		ce.Else = elseExpr
	}

	endTok, err := p.expect(kwEND)
	if err != nil {
		return nil, err
	}
	ce.Loc.End = endTok.Loc.End

	return ce, nil
}

// parseCastExpr parses CAST( expr AS type ).
func (p *Parser) parseCastExpr() (*ast.CastExpr, error) {
	castTok := p.advance() // consume CAST
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	return p.parseCastRest(&ast.CastExpr{Expr: expr, Loc: castTok.Loc})
}

// parseCastRest parses the type of a CAST or a TRY_CAST, its option and its ')'.
//
//	<type> [ RENAME FIELDS | ADD FIELDS ] )
//
// https://docs.snowflake.com/en/sql-reference/functions/cast
func (p *Parser) parseCastRest(cast *ast.CastExpr) (*ast.CastExpr, error) {
	typeName, err := p.parseDataType()
	if err != nil {
		return nil, err
	}
	cast.TypeName = typeName
	if (p.curIs(kwRENAME) || p.curIs(kwADD)) && p.nextIsUnquotedWord("FIELDS") {
		option := p.advance()
		p.advance() // consume FIELDS
		cast.RenameFields = option.Type == kwRENAME
		cast.AddFields = option.Type == kwADD
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	cast.Loc.End = closeTok.Loc.End
	return cast, nil
}

// parseTryCastExpr parses TRY_CAST( expr AS type ).
func (p *Parser) parseTryCastExpr() (*ast.CastExpr, error) {
	castTok := p.advance() // consume TRY_CAST
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	return p.parseCastRest(&ast.CastExpr{Expr: expr, TryCast: true, Loc: castTok.Loc})
}

// parseIffExpr parses IFF( cond, then, else ).
func (p *Parser) parseIffExpr() (*ast.IffExpr, error) {
	iffTok := p.advance() // consume IFF
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	cond, err := p.parseArgValue()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	thenExpr, err := p.parseArgValue()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	elseExpr, err := p.parseArgValue()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	return &ast.IffExpr{
		Cond: cond,
		Then: thenExpr,
		Else: elseExpr,
		Loc:  ast.Loc{Start: iffTok.Loc.Start, End: closeTok.Loc.End},
	}, nil
}

// parseArrayLiteral parses [ elem, elem, ... ].
func (p *Parser) parseArrayLiteral() (*ast.ArrayLiteralExpr, error) {
	openTok := p.advance() // consume '['

	arr := &ast.ArrayLiteralExpr{
		Loc: ast.Loc{Start: openTok.Loc.Start},
	}

	if !p.curIs(']') {
		elems, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		arr.Elements = elems
	}

	closeTok, err := p.expect(']')
	if err != nil {
		return nil, err
	}
	arr.Loc.End = closeTok.Loc.End

	return arr, nil
}

// startsEscape reports whether cur starts an escape of JDBC and ODBC and not an
// object, whose keys are strings.
func (p *Parser) startsEscape() bool {
	if !isNameToken(p.peekNext().Type) {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume '{'
	return p.curIsUnquotedWord("FN") && !p.nextIs('.') ||
		p.nextIs(tokString) && (p.curIsUnquotedWord("D") || p.curIsUnquotedWord("T") || p.curIsUnquotedWord("TS"))
}

// parseEscape parses an escape, which JDBC and ODBC leave for the server to read:
//
//	{fn <function>( ... )} | {d '<date>'} | {t '<time>'} | {ts '<timestamp>'}
//
// https://docs.snowflake.com/en/developer-guide/odbc/odbc-api
func (p *Parser) parseEscape() (ast.Node, error) {
	start := p.advance().Loc.Start // consume '{'
	word := p.advance()
	if strings.EqualFold(word.Str, "FN") {
		name := p.advance()
		if !isNameToken(name.Type) && !keywordFunctions[name.Type] || !p.curIs('(') {
			return nil, p.syntaxErrorAtCur()
		}
		call, err := p.parseFuncCall(ast.ObjectName{Name: ast.Ident{Name: name.Str, Loc: name.Loc}, Loc: name.Loc}, name.Loc)
		if err != nil {
			return nil, err
		}
		end, err := p.expect('}')
		return &ast.ParenExpr{Expr: call, Loc: ast.Loc{Start: start, End: end.Loc.End}}, err
	}
	typ := &ast.TypeName{Name: word.Str, VectorDim: -1, Loc: word.Loc}
	switch strings.ToUpper(word.Str) {
	case "D":
		typ.Kind = ast.TypeDate
	case "T":
		typ.Kind = ast.TypeTime
	default:
		typ.Kind = ast.TypeTimestamp
	}
	value, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	end, err := p.expect('}')
	return &ast.TypedLiteral{
		Type:  typ,
		Value: &ast.Literal{Kind: ast.LitString, Value: value.Str, Loc: value.Loc},
		Loc:   ast.Loc{Start: start, End: end.Loc.End},
	}, err
}

// parseJsonLiteral parses { key: value, key: value, ... }.
// Keys can be quoted strings or identifiers. {*} and {t.*} make an object of the
// columns.
//
// https://docs.snowflake.com/en/sql-reference/data-types-semistructured
func (p *Parser) parseJsonLiteral() (*ast.JsonLiteralExpr, error) {
	openTok := p.advance() // consume '{'

	jl := &ast.JsonLiteralExpr{
		Loc: ast.Loc{Start: openTok.Loc.Start},
	}

	if p.curIs('*') || p.isIdentToken() && p.nextIs('.') {
		expr, err := p.parseExprOrStar()
		if err != nil {
			return nil, err
		}
		if expr, err = p.parseStarFilter(expr); err != nil {
			return nil, err
		}
		star, ok := expr.(*ast.StarExpr)
		if !ok {
			return nil, p.syntaxErrorAtCur()
		}
		jl.Star = star
	} else if !p.curIs('}') {
		for {
			pairLoc := p.cur.Loc
			if !p.atString() {
				return nil, p.syntaxErrorAtCur()
			}
			key := p.advance().Str

			if _, err := p.expect(':'); err != nil {
				return nil, err
			}

			val, err := p.parseExpr()
			if err != nil {
				return nil, err
			}

			jl.Pairs = append(jl.Pairs, ast.KeyValuePair{
				Key:   key,
				Value: val,
				Loc:   ast.Loc{Start: pairLoc.Start, End: ast.NodeLoc(val).End},
			})

			if !p.curIs(',') {
				break
			}
			p.advance() // consume ','
		}
	}

	closeTok, err := p.expect('}')
	if err != nil {
		return nil, err
	}
	jl.Loc.End = closeTok.Loc.End

	return jl, nil
}

// parseExprOrStar parses an expression, or a star with no filter yet:
//
//	[ <name>. [ ... ] ] *
//	IDENTIFIER( ... ).*
//
// The server reads a star as an item of a SELECT list, an argument of a call and
// in { }, and nowhere inside an expression.
func (p *Parser) parseExprOrStar() (ast.Node, error) {
	start := p.cur.Loc.Start
	snap := p.snapshot()
	var qualifier []ast.Ident
	for !p.curIs('*') || p.atSpread() {
		var name ast.Ident
		var err error
		switch {
		case p.isIdentToken() && p.nextIs('.'):
			name, err = p.parseIdent()
		case p.curIs('.') && len(qualifier) == 1:
			name = publicIdent(p.cur) // db..t.*
		case p.curIs(kwIDENTIFIER) && p.nextIs('(') && qualifier == nil:
			name, err = p.parseIdentifierFuncPart(false)
			if !p.nextIs('*') {
				name = ast.Ident{} // no other name follows it
			}
		}
		if qualifier = append(qualifier, name); err != nil || name.IsEmpty() || !p.curIs('.') || len(qualifier) > 3 {
			p.restore(snap)
			return p.parseExpr()
		}
		p.advance() // consume '.'
	}
	star := &ast.StarExpr{Loc: ast.Loc{Start: start, End: p.advance().Loc.End}}
	if qualifier != nil {
		name := objectNameOf(qualifier)
		star.Qualifier = &name
	}
	return star, nil
}

// atSpread reports whether cur is the first * of **.
func (p *Parser) atSpread() bool {
	return p.curIs('*') && p.nextIs('*') && p.peekNext().Loc.Start == p.cur.Loc.End
}

// parseStarIlike parses the ILIKE '<pattern>' of a star, or returns nil.
func (p *Parser) parseStarIlike() (*ast.Literal, error) {
	if !p.curIs(kwILIKE) {
		return nil, nil
	}
	p.advance() // consume ILIKE
	tok, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	return &ast.Literal{Kind: ast.LitString, Value: tok.Str, Loc: tok.Loc}, nil
}

// parseStarFilter parses the ILIKE or the EXCLUDE of expr where that is a star
// outside a SELECT list, and returns expr as it is otherwise.
func (p *Parser) parseStarFilter(expr ast.Node) (ast.Node, error) {
	star, ok := expr.(*ast.StarExpr)
	if !ok {
		return expr, nil
	}
	var err error
	if star.Ilike, err = p.parseStarIlike(); err != nil {
		return nil, err
	}
	if star.Ilike == nil && p.curIs(kwEXCLUDE) {
		p.advance() // consume EXCLUDE
		if star.Exclude, err = p.parseStarExclude(); err != nil {
			return nil, err
		}
	}
	star.Loc.End = p.prev.Loc.End
	return star, nil
}

// tryLambdaParams parses the parameters of a lambda and the -> after them, or
// where cur starts something else reads nothing and returns ok false.
//
//	<name> [ <type> ] ->
//	( <name> [ <type> ] [ , ... ] ) ->
//
// https://docs.snowflake.com/en/user-guide/querying-semistructured
func (p *Parser) tryLambdaParams() (params []ast.Ident, types []*ast.TypeName, ok bool) {
	saved, wants := p.snapshot(), p.wants
	p.wants = nil // a failed try says nothing of what the grammar takes
	defer func() {
		p.wants = wants
		if !ok {
			p.restore(saved)
		}
	}()
	paren := p.curIs('(')
	if paren {
		p.advance()
	}
	typed := false
	for {
		if !isNameToken(p.cur.Type) {
			return nil, nil, false
		}
		name, err := p.parseIdent()
		if err != nil {
			return nil, nil, false
		}
		var typeName *ast.TypeName
		if !p.curIs(',') && !p.curIs(')') && !p.curIs(tokArrow) {
			if typeName, err = p.parseDataType(); err != nil {
				return nil, nil, false
			}
			typed = true
		}
		params, types = append(params, name), append(types, typeName)
		if !paren || !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if paren {
		if !p.curIs(')') {
			return nil, nil, false
		}
		p.advance()
	}
	if !p.curIs(tokArrow) {
		return nil, nil, false
	}
	p.advance()
	if !typed {
		types = nil
	}
	return params, types, true
}

// ---------------------------------------------------------------------------
// Infix/postfix handlers
// ---------------------------------------------------------------------------

// parseIsExpr parses IS [NOT] NULL or IS [NOT] DISTINCT FROM expr.
func (p *Parser) parseIsExpr(left ast.Node) (ast.Node, error) {
	p.advance() // consume IS

	notFlag := false
	if p.curIs(kwNOT) {
		p.advance()
		notFlag = true
	}

	// IS [NOT] DISTINCT FROM expr
	if p.curIs(kwDISTINCT) {
		p.advance() // consume DISTINCT
		if _, err := p.expect(kwFROM); err != nil {
			return nil, err
		}
		right, err := p.parseExprPrec(bpComparison + 1)
		if err != nil {
			return nil, err
		}
		return &ast.IsExpr{
			Expr:         left,
			Not:          notFlag,
			Null:         false,
			DistinctFrom: right,
			Loc:          ast.Loc{Start: ast.NodeLoc(left).Start, End: ast.NodeLoc(right).End},
		}, nil
	}

	// IS [NOT] NULL
	if !p.curIs(kwNULL) {
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "expected NULL or DISTINCT after IS [NOT]",
		}
	}
	nullTok := p.advance()

	return &ast.IsExpr{
		Expr: left,
		Not:  notFlag,
		Null: true,
		Loc:  ast.Loc{Start: ast.NodeLoc(left).Start, End: nullTok.Loc.End},
	}, nil
}

// parseBetweenExpr parses [NOT] BETWEEN low AND high.
func (p *Parser) parseBetweenExpr(left ast.Node) (ast.Node, error) {
	notFlag := false
	if p.curIs(kwNOT) {
		p.advance() // consume NOT
		notFlag = true
	}

	p.advance() // consume BETWEEN

	// Parse low bound at bpComparison+1 to avoid re-consuming AND as an
	// infix binary operator. Of the comparisons, the account reads an IS there.
	low, err := p.parseExprPrec(bpComparison + 1)
	if err != nil {
		return nil, err
	}
	if p.curIs(kwIS) {
		if low, err = p.parseIsExpr(low); err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(kwAND); err != nil {
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "expected AND in BETWEEN expression",
		}
	}

	high, err := p.parseExprPrec(bpComparison + 1)
	if err != nil {
		return nil, err
	}

	return &ast.BetweenExpr{
		Expr: left,
		Low:  low,
		High: high,
		Not:  notFlag,
		Loc:  ast.Loc{Start: ast.NodeLoc(left).Start, End: ast.NodeLoc(high).End},
	}, nil
}

// parseInExpr parses [NOT] IN ( values ).
func (p *Parser) parseInExpr(left ast.Node) (ast.Node, error) {
	notFlag := false
	if p.curIs(kwNOT) {
		p.advance() // consume NOT
		notFlag = true
	}

	p.advance() // consume IN

	if p.startsParenQuery() {
		sub, err := p.parseSubquery()
		if err != nil {
			return nil, err
		}
		return &ast.InExpr{
			Expr:   left,
			Values: []ast.Node{sub},
			Not:    notFlag,
			Loc:    ast.Loc{Start: ast.NodeLoc(left).Start, End: sub.Loc.End},
		}, nil
	}

	openTok, err := p.expect('(')
	if err != nil {
		return nil, err
	}
	values, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	var whole *ast.SubqueryExpr // IN ((SELECT ...) UNION (SELECT ...))
	if len(values) == 1 {
		rest, err := p.parseQueryRest(values[0], openTok.Loc.Start)
		if err != nil {
			return nil, err
		}
		if rest != values[0] {
			values[0] = rest
			whole, _ = rest.(*ast.SubqueryExpr)
		}
	}

	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	if whole != nil {
		whole.Loc.End = closeTok.Loc.End
	}

	return &ast.InExpr{
		Expr:   left,
		Values: values,
		Not:    notFlag,
		Loc:    ast.Loc{Start: ast.NodeLoc(left).Start, End: closeTok.Loc.End},
	}, nil
}

// parseLikeExpr parses [NOT] LIKE/ILIKE/RLIKE/REGEXP pattern [ESCAPE esc],
// LIKE/ILIKE ANY patterns [ESCAPE esc] or LIKE ALL patterns [ESCAPE esc], whose
// patterns are a list or a subquery
// (https://docs.snowflake.com/en/sql-reference/functions/like_any,
// https://docs.snowflake.com/en/sql-reference/functions/like_all). The NOT has already been consumed if present (notFlag=true).
// The likeOp and notFlag are determined by the caller (infixBindingPower).
func (p *Parser) parseLikeExpr(left ast.Node, likeOp ast.LikeOp, notFlag bool) (ast.Node, error) {
	// If we have NOT, it was recognized in infixBindingPower; need to
	// consume it here if present.
	if notFlag && p.curIs(kwNOT) {
		p.advance() // consume NOT
	}

	// Consume the LIKE/ILIKE/RLIKE keyword (or REGEXP ident).
	if p.curIsUnquotedWord("REGEXP") {
		p.advance()
	} else {
		p.advance() // consume kwLIKE, kwILIKE, kwRLIKE
	}

	le := &ast.LikeExpr{Expr: left, Op: likeOp, Not: notFlag}
	switch {
	case (likeOp == ast.LikeOpLike || likeOp == ast.LikeOpILike) && !notFlag && p.curIs(kwANY):
		le.Any = true
	case likeOp == ast.LikeOpLike && !notFlag && p.curIs(kwALL):
		le.All = true
	}
	if le.Any || le.All {
		p.advance() // consume ANY or ALL
	}

	pattern, err := p.parseExprPrec(bpComparison + 1)
	if err != nil {
		return nil, err
	}
	le.Loc = ast.Loc{Start: ast.NodeLoc(left).Start, End: ast.NodeLoc(pattern).End}
	if le.Any || le.All {
		switch pattern := pattern.(type) {
		case *ast.RowExpr:
			le.AnyValues = pattern.Items
		case *ast.ParenExpr:
			le.AnyValues = []ast.Node{pattern.Expr}
		default:
			le.AnyValues = []ast.Node{pattern}
		}
	} else {
		le.Pattern = pattern
	}

	// ESCAPE '<char>', or {escape '<char>'} as JDBC and ODBC write it.
	_, braced := p.match('{')
	if braced && !p.curIs(kwESCAPE) {
		return nil, p.syntaxErrorAtCur()
	}
	if _, ok := p.match(kwESCAPE); ok {
		if !p.curIs(tokString) && !p.curIs(tokVariable) && !p.curIs(':') && !p.curIs('?') {
			return nil, p.syntaxErrorAtCur()
		}
		if le.Escape, err = p.parsePrimaryExpr(); err != nil {
			return nil, err
		}
		if braced {
			if _, err := p.expect('}'); err != nil {
				return nil, err
			}
		}
		le.Loc.End = p.prev.Loc.End
	}

	return le, nil
}

// parseCastPostfix parses the :: type cast postfix operator.
func (p *Parser) parseCastPostfix(left ast.Node) (ast.Node, error) {
	p.advance() // consume ::

	typeName, err := p.parseDataType()
	if err != nil {
		return nil, err
	}

	return &ast.CastExpr{
		Expr:       left,
		TypeName:   typeName,
		ColonColon: true,
		Loc:        ast.Loc{Start: ast.NodeLoc(left).Start, End: typeName.Loc.End},
	}, nil
}

// parseCollatePostfix parses COLLATE collation_name.
func (p *Parser) parseCollatePostfix(left ast.Node) (ast.Node, error) {
	p.advance() // consume COLLATE
	collation, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	return &ast.CollateExpr{
		Expr:      left,
		Collation: collation.Str,
		Loc:       ast.Loc{Start: ast.NodeLoc(left).Start, End: collation.Loc.End},
	}, nil
}

// parseOverPostfix parses OVER ( window_spec ) after left. The server reads one
// after any expression.
func (p *Parser) parseOverPostfix(left ast.Node) (ast.Node, error) {
	p.advance() // consume OVER
	ws, err := p.parseOverClause()
	if err != nil {
		return nil, err
	}
	if fc, ok := left.(*ast.FuncCallExpr); ok && fc.Over == nil {
		fc.Over = ws
		fc.Loc.End = ws.Loc.End
		return fc, nil
	}
	return &ast.WindowExpr{Expr: left, Over: ws, Loc: ast.Loc{Start: ast.NodeLoc(left).Start, End: ws.Loc.End}}, nil
}

// parseOverClause parses ( PARTITION BY ... ORDER BY ... frame ).
func (p *Parser) parseOverClause() (*ast.WindowSpec, error) {
	openTok, err := p.expect('(')
	if err != nil {
		return nil, err
	}

	ws := &ast.WindowSpec{
		Loc: ast.Loc{Start: openTok.Loc.Start},
	}

	// PARTITION BY
	if p.curIs(kwPARTITION) {
		p.advance() // consume PARTITION
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		ws.Excluding = p.inSemanticView && p.acceptWords("EXCLUDING")
		parts, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		ws.PartitionBy = parts
	}

	// ORDER BY
	if p.curIs(kwORDER) {
		p.advance() // consume ORDER
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		orderItems, err := p.parseOrderByList()
		if err != nil {
			return nil, err
		}
		ws.OrderBy = orderItems
	}

	// Window frame: ROWS | RANGE
	if p.curIs(kwROWS) || p.curIsUnquotedWord("RANGE") {
		frame, err := p.parseWindowFrame()
		if err != nil {
			return nil, err
		}
		ws.Frame = frame
	}

	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	ws.Loc.End = closeTok.Loc.End

	return ws, nil
}

// parseWindowFrame parses ROWS|RANGE BETWEEN start AND end.
func (p *Parser) parseWindowFrame() (*ast.WindowFrame, error) {
	startLoc := p.cur.Loc

	var kind ast.WindowFrameKind
	switch {
	case p.curIs(kwROWS):
		kind = ast.FrameRows
		p.advance()
	case p.curIsUnquotedWord("RANGE"):
		kind = ast.FrameRange
		p.advance()
	default:
		return nil, p.syntaxErrorAtCur()
	}

	frame := &ast.WindowFrame{
		Kind: kind,
		Loc:  ast.Loc{Start: startLoc.Start},
	}

	// BETWEEN start AND end
	if p.curIs(kwBETWEEN) {
		p.advance() // consume BETWEEN

		startBound, err := p.parseWindowBound()
		if err != nil {
			return nil, err
		}
		frame.Start = startBound

		if _, err := p.expect(kwAND); err != nil {
			return nil, err
		}

		endBound, err := p.parseWindowBound()
		if err != nil {
			return nil, err
		}
		frame.End = endBound
		frame.Loc.End = p.prev.Loc.End
	} else {
		// Single bound (no BETWEEN): just the start bound
		startBound, err := p.parseWindowBound()
		if err != nil {
			return nil, err
		}
		frame.Start = startBound
		frame.Loc.End = p.prev.Loc.End
	}

	return frame, nil
}

// parseWindowBound parses one window frame bound:
//   - UNBOUNDED PRECEDING
//   - UNBOUNDED FOLLOWING
//   - CURRENT ROW
//   - N PRECEDING
//   - N FOLLOWING
//
// N is a number, a session variable or INTERVAL '...', and no other expression.
//
// https://docs.snowflake.com/en/sql-reference/functions-window-syntax
func (p *Parser) parseWindowBound() (ast.WindowBound, error) {
	// UNBOUNDED PRECEDING / UNBOUNDED FOLLOWING
	if p.isUnbounded() {
		p.advance() // consume UNBOUNDED

		if p.isPreceding() {
			p.advance()
			return ast.WindowBound{Kind: ast.BoundUnboundedPreceding}, nil
		}
		if p.isFollowing() {
			p.advance()
			return ast.WindowBound{Kind: ast.BoundUnboundedFollowing}, nil
		}
		return ast.WindowBound{}, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "expected PRECEDING or FOLLOWING after UNBOUNDED",
		}
	}

	// CURRENT ROW
	if p.curIs(kwCURRENT) {
		p.advance() // consume CURRENT
		if p.curIs(kwROW) {
			p.advance()
			return ast.WindowBound{Kind: ast.BoundCurrentRow}, nil
		}
		return ast.WindowBound{}, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "expected ROW after CURRENT",
		}
	}

	// N PRECEDING / N FOLLOWING
	if !p.curIs(tokInt) && !p.curIs(tokFloat) && !p.curIs(tokReal) && !p.curIs(tokVariable) && !p.curIs(kwINTERVAL) {
		return ast.WindowBound{}, p.syntaxErrorAtCur()
	}
	offset, err := p.parsePrimaryExpr()
	if err != nil {
		return ast.WindowBound{}, err
	}
	if interval, ok := offset.(*ast.IntervalExpr); ok && interval.Qualifier != nil { // INTERVAL '1' DAY
		return ast.WindowBound{}, p.syntaxErrorAtCur()
	}

	if p.isPreceding() {
		p.advance()
		return ast.WindowBound{Kind: ast.BoundPreceding, Offset: offset}, nil
	}
	if p.isFollowing() {
		p.advance()
		return ast.WindowBound{Kind: ast.BoundFollowing, Offset: offset}, nil
	}

	return ast.WindowBound{}, &ParseError{
		Position: p.cur.Loc.Start, End: p.cur.Loc.End,
		Message: "expected PRECEDING or FOLLOWING",
	}
}

// isUnbounded checks if the current token is the UNBOUNDED keyword.
// UNBOUNDED is not in F2's keyword table, so we check via tokIdent.
func (p *Parser) isUnbounded() bool {
	return p.curIsUnquotedWord("UNBOUNDED")
}

// isPreceding checks if the current token is the PRECEDING keyword.
// PRECEDING is not in F2's keyword table, so we check via tokIdent.
func (p *Parser) isPreceding() bool {
	return p.curIsUnquotedWord("PRECEDING")
}

// isFollowing checks if the current token is the FOLLOWING keyword.
// FOLLOWING is not in F2's keyword table, so we check via tokIdent.
func (p *Parser) isFollowing() bool {
	return p.curIsUnquotedWord("FOLLOWING")
}

// ---------------------------------------------------------------------------
// Access operators
// ---------------------------------------------------------------------------

// parseFieldName reads the name of a field of semi-structured data, which may be
// any keyword, the reserved ones included.
//
// https://docs.snowflake.com/en/user-guide/querying-semistructured
func (p *Parser) parseFieldName() (ast.Ident, error) {
	if p.cur.Type < 700 {
		return p.parseIdent()
	}
	tok := p.advance()
	return ast.Ident{Name: tok.Str, Loc: tok.Loc}, nil
}

// parseColonAccess parses : field (JSON path access).
func (p *Parser) parseColonAccess(left ast.Node) (ast.Node, error) {
	p.advance() // consume ':'

	ident, err := p.parseFieldName()
	if err != nil {
		return nil, err
	}

	return &ast.AccessExpr{
		Expr:  left,
		Kind:  ast.AccessColon,
		Field: ident,
		Loc:   ast.Loc{Start: ast.NodeLoc(left).Start, End: ident.Loc.End},
	}, nil
}

// parseBracketAccess parses [ index ] (array subscript).
func (p *Parser) parseBracketAccess(left ast.Node) (ast.Node, error) {
	p.advance() // consume '['

	idx, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	closeTok, err := p.expect(']')
	if err != nil {
		return nil, err
	}

	return &ast.AccessExpr{
		Expr:  left,
		Kind:  ast.AccessBracket,
		Index: idx,
		Loc:   ast.Loc{Start: ast.NodeLoc(left).Start, End: closeTok.Loc.End},
	}, nil
}

// parseDotAccess parses .field (dot path chaining for semi-structured data).
func (p *Parser) parseDotAccess(left ast.Node) (ast.Node, error) {
	p.advance() // consume '.'

	// What follows a path is a field. What follows a call is a name.
	parse := p.parseIdent
	if _, path := left.(*ast.AccessExpr); path {
		parse = p.parseFieldName
	}
	ident, err := parse()
	if err != nil {
		return nil, err
	}

	return &ast.AccessExpr{
		Expr:  left,
		Kind:  ast.AccessDot,
		Field: ident,
		Loc:   ast.Loc{Start: ast.NodeLoc(left).Start, End: ident.Loc.End},
	}, nil
}

// ---------------------------------------------------------------------------
// Utilities
// ---------------------------------------------------------------------------

// parseExprList parses a comma-separated list of expressions.
func (p *Parser) parseExprList() ([]ast.Node, error) {
	var exprs []ast.Node

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	exprs = append(exprs, expr)

	for p.curIs(',') {
		p.advance() // consume ','
		expr, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, expr)
	}

	return exprs, nil
}

// parseFuncArgList parses a comma-separated function-call argument list where
// each argument is either a positional expression or a named (keyword) argument
// `<name> => <value>` (e.g. INFER_SCHEMA(LOCATION => '@s'), FLATTEN(INPUT => x,
// PATH => 'p'), DATA_SOURCE(TYPE => 'STREAMING')). Positional and named
// arguments may be freely intermixed; Snowflake itself requires positional
// first, but the parser is lenient. A named argument is represented as an
// *ast.CallArg with a non-zero Name placed directly in the arg slice; a
// positional argument is the bare expression node.
//
// The loop is progress-guarded: each iteration must consume at least one token,
// otherwise it returns a syntax error rather than spinning.
//
// ofTable is whether the call is the one in TABLE(...), whose arguments can be
// tables.
func (p *Parser) parseFuncArgList(ofTable bool) ([]ast.Node, error) {
	var args []ast.Node
	for {
		before := p.cur.Loc.Start
		arg, err := p.parseFuncArg(ofTable)
		if err != nil {
			return nil, err
		}
		// Progress guard: parseFuncArg must always consume at least one token.
		// parseExpr already errors on an empty production, so this is a
		// defensive backstop against an infinite loop.
		if p.cur.Loc.Start == before {
			return nil, p.syntaxErrorAtCur()
		}
		args = append(args, arg)

		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	return args, nil
}

// parseFuncArg parses one function-call argument: a named argument
// `<name> => <value>` when the current token is an identifier (or non-reserved
// word) immediately followed by `=>` (tokAssoc), otherwise a positional
// expression. The value of a named argument may be any expression (so casts,
// `$N` refs, colon paths, nested calls compose through).
func (p *Parser) parseFuncArg(ofTable bool) (ast.Node, error) {
	if isNameToken(p.cur.Type) && p.nextIs(tokAssoc) {
		start := p.cur.Loc.Start
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		p.advance() // consume '=>'
		var value ast.Node
		switch {
		case ofTable && p.curIs(kwTABLE):
			value, err = p.parseTableArg()
		case ofTable && p.curIs(kwSELECT):
			value, err = p.parseQueryExpr()
		default:
			value, err = p.parseExpr()
		}
		if err != nil {
			return nil, err
		}
		return &ast.CallArg{
			Name:  name,
			Value: value,
			Loc:   ast.Loc{Start: start, End: p.prev.Loc.End},
		}, nil
	}
	if ofTable && p.curIs(kwTABLE) {
		return p.parseTableArg()
	}
	if p.curIs('@') {
		return p.parseStageArg(ofTable)
	}
	if next := p.peekNext().Type; p.curIs('(') || isNameToken(p.cur.Type) && (next == tokArrow || next == tokIdent || next >= 700) {
		start := p.cur.Loc.Start
		if params, types, ok := p.tryLambdaParams(); ok {
			body, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			return &ast.LambdaExpr{
				Params: params,
				Types:  types,
				Body:   body,
				Loc:    ast.Loc{Start: start, End: ast.NodeLoc(body).End},
			}, nil
		}
	}
	expr, err := p.parseExprOrStar()
	if err != nil {
		return nil, err
	}
	return p.parseStarFilter(expr)
}

// parseArgValue parses a positional argument that is a value or a stage.
func (p *Parser) parseArgValue() (ast.Node, error) {
	if p.curIs('@') {
		return p.parseStageArg(false)
	}
	return p.parseExpr()
}

// parseStageArg parses a stage that is an argument, as in
//
//	BUILD_SCOPED_FILE_URL(@<stage>, '<path>')
//
// Only a cast and a path into the value may follow it. A path in the stage, which
// withPath allows, an account reads in TABLE( ... ) and CALL alone.
//
// https://docs.snowflake.com/en/sql-reference/functions/build_scoped_file_url
func (p *Parser) parseStageArg(withPath bool) (ast.Node, error) {
	parse := p.parseStageName
	if withPath {
		parse = p.parseStageRef
	}
	stage, err := parse()
	var arg ast.Node = stage
	for err == nil {
		switch {
		case p.curIs(tokDoubleColon):
			arg, err = p.parseCastPostfix(arg)
		case p.curIs(':'):
			arg, err = p.parseColonAccess(arg)
		case p.curIs('['):
			arg, err = p.parseBracketAccess(arg)
		default:
			return arg, nil
		}
	}
	return nil, err
}

// parseTableArg parses a table function's argument that is a table:
//
//	TABLE( { <name> | <query> } )
//
// https://docs.snowflake.com/en/developer-guide/udf/sql/udf-sql-tabular-functions
func (p *Parser) parseTableArg() (*ast.TableRef, error) {
	ref := &ast.TableRef{Loc: p.cur.Loc}
	p.advance() // consume TABLE
	if p.startsParenQuery() {
		sub, err := p.parseSubquery()
		if err != nil {
			return nil, err
		}
		ref.Subquery = sub.Query
		ref.Loc.End = sub.Loc.End
		return ref, nil
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	ref.Name = name
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	ref.Loc.End = closeTok.Loc.End
	return ref, nil
}

// parseOrderByList parses ORDER BY items: expr [ASC|DESC] [NULLS FIRST|LAST].
func (p *Parser) parseOrderByList() ([]*ast.OrderItem, error) {
	var items []*ast.OrderItem

	for {
		item, err := p.parseOrderItem()
		if err != nil {
			return nil, err
		}
		items = append(items, item)

		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}

	return items, nil
}

// parseOrderItem parses a single ORDER BY item.
func (p *Parser) parseOrderItem() (*ast.OrderItem, error) {
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	item := &ast.OrderItem{
		Expr: expr,
		Loc:  ast.NodeLoc(expr),
	}

	if err := p.parseOrderItemModifiers(item); err != nil {
		return nil, err
	}

	return item, nil
}

// parseOrderItemModifiers consumes the optional [ASC|DESC] and
// [NULLS {FIRST|LAST}] modifiers that may follow an ORDER BY term, recording
// them on item. Shared by the expression and the `ORDER BY ALL` forms.
func (p *Parser) parseOrderItemModifiers(item *ast.OrderItem) error {
	// ASC / DESC
	if p.curIs(kwASC) {
		p.advance()
		item.Desc = false
		item.Loc.End = p.prev.Loc.End
	} else if p.curIs(kwDESC) {
		p.advance()
		item.Desc = true
		item.Loc.End = p.prev.Loc.End
	}

	// NULLS FIRST / NULLS LAST
	if p.curIs(kwNULLS) {
		p.advance() // consume NULLS
		if p.curIs(kwFIRST) {
			p.advance()
			nf := true
			item.NullsFirst = &nf
			item.Loc.End = p.prev.Loc.End
		} else if p.curIs(kwLAST) {
			p.advance()
			nf := false
			item.NullsFirst = &nf
			item.Loc.End = p.prev.Loc.End
		} else {
			return &ParseError{
				Position: p.cur.Loc.Start, End: p.cur.Loc.End,
				Message: "expected FIRST or LAST after NULLS",
			}
		}
	}

	return nil
}

// ---------------------------------------------------------------------------
// Public helper
// ---------------------------------------------------------------------------

// ParseExpr parses an expression from a standalone string. Returns the
// parsed AST node and any errors. Useful for tests and callers that have
// an expression string but not a token stream.
func ParseExpr(input string) (ast.Node, []ParseError) {
	p := &Parser{
		lexer: NewLexer(input),
		input: input,
	}
	p.advance()

	first := p.cur.Loc
	node, err := p.parseExpr()
	if err == nil && treeTooHigh(node, p.prev.Loc.End-first.Start) {
		node, err = nil, nestedTooDeeply(first)
	}
	if err != nil {
		if pe, ok := err.(*ParseError); ok {
			return nil, []ParseError{*pe}
		}
		return nil, []ParseError{{Message: err.Error()}}
	}

	if !p.curIs(tokEOF) {
		return node, []ParseError{{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "unexpected token after expression: " + tokenDesc(p.cur),
		}}
	}

	return node, nil
}

// tokenDesc returns a human-readable description of a token for error messages.
func tokenDesc(tok Token) string {
	if tok.Str != "" {
		return strconv.Quote(tok.Str)
	}
	return TokenName(tok.Type)
}
