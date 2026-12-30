package parser

import (
	"strconv"
	"strings"
	"unicode"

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
	left, err := p.parsePrefixExpr()
	if err != nil {
		return nil, err
	}

	for {
		bp, op, special, ok := p.infixBindingPower()
		if !ok || bp < minBP {
			break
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
		right, err := p.parseExprPrec(bp + 1)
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
	case p.curIs(kwCOLLATE):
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

// parsePrefixExpr handles prefix unary operators (-, +, NOT) and delegates
// everything else to parsePrimaryExpr.
func (p *Parser) parsePrefixExpr() (ast.Node, error) {
	switch {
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
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		var query ast.Node
		var err error
		if p.curIs(kwWITH) {
			query, err = p.parseWithQueryExpr()
		} else {
			query, err = p.parseQueryExpr()
		}
		if err != nil {
			return nil, err
		}
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		return &ast.ExistsExpr{Query: query, Loc: ast.Loc{Start: existsTok.Loc.Start, End: closeTok.Loc.End}}, nil

	default:
		// CONNECT_BY_ROOT <operand> — hierarchical-query prefix operator. It
		// arrives as a plain identifier (not a reserved keyword). Treat it as a
		// prefix only when it is NOT immediately followed by '(' (which would
		// make it an ordinary function call).
		if p.curIsUnquotedWord("CONNECT_BY_ROOT") && !p.nextIs('(') {
			start := p.cur.Loc
			p.advance()
			operand, err := p.parseExprPrec(bpUnary)
			if err != nil {
				return nil, err
			}
			return &ast.UnaryExpr{
				Op:   ast.UnaryConnectByRoot,
				Expr: operand,
				Loc:  ast.Loc{Start: start.Start, End: ast.NodeLoc(operand).End},
			}, nil
		}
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

	case p.curIs(kwIFF):
		return p.parseIffExpr()

	case p.curIs('['):
		return p.parseArrayLiteral()

	case p.curIs('{'):
		return p.parseJsonLiteral()

	case p.curIs('*'):
		tok := p.advance()
		return &ast.StarExpr{Loc: tok.Loc}, nil

	case p.curIs(tokVariable):
		// $N positional column ref or $<name> session/scripting variable. The
		// lexer strips the leading '$' (Str holds the bare name) and folds both
		// forms into tokVariable. A lone '$' is emitted as a bare ASCII token,
		// not tokVariable, so it falls through to the default error branch.
		return p.parseDollarRef(nil), nil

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
		if p.curIs(kwINTERVAL) && p.nextIs(tokString) {
			return p.parseIntervalExpr()
		}

		if p.startsTypedLiteral() {
			return p.parseTypedLiteral()
		}

		// Lambda detection: single ident followed by ->
		if p.isIdentToken() && p.nextIs(tokArrow) {
			return p.parseLambdaExpr()
		}

		// Identifier-based: column ref or function call
		if p.isIdentToken() {
			return p.parseIdentExpr()
		}

		return nil, p.syntaxErrorAtCur()
	}
}

// parseIntervalExpr parses an interval constant or literal. On entry cur is the
// INTERVAL keyword and the following token is a string literal (the caller has
// confirmed both).
//
//	INTERVAL '<integer> [ <date_time_part> ] [ , ... ]'
//	INTERVAL '[ <sign> ] <string>' <qualifier>
//
// Only the constant's string names units, and it takes no qualifier: the DAY of
// INTERVAL '1 day' DAY is an alias, that of INTERVAL '1' DAY the qualifier. The
// string is kept as written.
//
// https://docs.snowflake.com/en/sql-reference/data-types-datetime
func (p *Parser) parseIntervalExpr() (ast.Node, error) {
	kwTok := p.advance() // consume INTERVAL
	tok, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	iv := &ast.IntervalExpr{Value: &ast.Literal{Kind: ast.LitString, Value: tok.Str, Loc: tok.Loc}}
	if !strings.ContainsFunc(tok.Str, unicode.IsLetter) && p.startsIntervalQualifier() {
		if iv.Qualifier, err = p.parseIntervalQualifier(true); err != nil {
			return nil, err
		}
	}
	iv.Loc = ast.Loc{Start: kwTok.Loc.Start, End: p.prev.Loc.End}
	return iv, nil
}

// startsTypedLiteral reports whether cur is the type of a typed string
// constant, which is a type word directly before a string:
//
//	{ DATE | TIME | TIMESTAMP } '<string>'
//	DECFLOAT '<string>'
//	IPADDRESS '<string>'
//	UUID '<string>'
//	PERIOD(<element_type>) '<string>'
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
	return (p.curIs(kwDATE) || p.curIs(kwTIME) || p.curIs(kwTIMESTAMP) ||
		p.curWord("DECFLOAT") || p.curWord("IPADDRESS") || p.curWord("UUID")) &&
		p.nextIs(tokString)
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
// in expression context: tokIdent, tokQuotedIdent, or a non-reserved keyword.
func (p *Parser) isIdentToken() bool {
	switch {
	case p.curIs(tokIdent), p.curIs(tokQuotedIdent):
		return true
	}
	return p.cur.Type >= 700 && !keywordReserved[p.cur.Type]
}

// ---------------------------------------------------------------------------
// Primary expression helpers
// ---------------------------------------------------------------------------

// parseIdentExpr parses an identifier that could be a column ref, function
// call, or a multi-part dotted name followed by function call/star.
func (p *Parser) parseIdentExpr() (ast.Node, error) {
	first, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	// Check for function call: name( — but a following `(+)` is the
	// Oracle-style outer-join marker, not a call, so leave it for the infix
	// postfix loop to consume.
	if p.curIs('(') && !p.atOuterJoinMarker() {
		objName := ast.ObjectName{Name: first, Loc: first.Loc}
		return p.parseFuncCall(objName, first.Loc)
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
// Returns a ColumnRef, StarExpr, DollarRef, or FuncCallExpr depending on what
// follows.
func (p *Parser) parseDottedIdentOrFunc(first ast.Ident) (ast.Node, error) {
	parts := []ast.Ident{first}

	for p.curIs('.') {
		p.advance() // consume '.'

		// table.*
		if p.curIs('*') {
			starTok := p.advance()
			var qualifier *ast.ObjectName
			switch len(parts) {
			case 1:
				qualifier = &ast.ObjectName{
					Name: parts[0],
					Loc:  parts[0].Loc,
				}
			case 2:
				qualifier = &ast.ObjectName{
					Schema: parts[0],
					Name:   parts[1],
					Loc:    ast.Loc{Start: parts[0].Loc.Start, End: parts[1].Loc.End},
				}
			case 3:
				qualifier = &ast.ObjectName{
					Database: parts[0],
					Schema:   parts[1],
					Name:     parts[2],
					Loc:      ast.Loc{Start: parts[0].Loc.Start, End: parts[2].Loc.End},
				}
			}
			return &ast.StarExpr{
				Qualifier: qualifier,
				Loc:       ast.Loc{Start: first.Loc.Start, End: starTok.Loc.End},
			}, nil
		}

		// table.$N — positional column ref qualified by a table alias/name
		// (e.g. d.$1 in a COPY transform). The accumulated dotted parts become
		// the DollarRef qualifier, mirroring the table.* case above.
		if p.curIs(tokVariable) {
			var qualifier *ast.ObjectName
			switch len(parts) {
			case 1:
				qualifier = &ast.ObjectName{
					Name: parts[0],
					Loc:  parts[0].Loc,
				}
			case 2:
				qualifier = &ast.ObjectName{
					Schema: parts[0],
					Name:   parts[1],
					Loc:    ast.Loc{Start: parts[0].Loc.Start, End: parts[1].Loc.End},
				}
			case 3:
				qualifier = &ast.ObjectName{
					Database: parts[0],
					Schema:   parts[1],
					Name:     parts[2],
					Loc:      ast.Loc{Start: parts[0].Loc.Start, End: parts[2].Loc.End},
				}
			}
			return p.parseDollarRef(qualifier), nil
		}

		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		parts = append(parts, ident)

		// Check for function call: schema.func( — but a following `(+)` is the
		// Oracle-style outer-join marker on a qualified column ref (e.g.
		// t2.c2(+)), not a call, so leave it for the infix postfix loop.
		if p.curIs('(') && !p.atOuterJoinMarker() {
			var objName ast.ObjectName
			switch len(parts) {
			case 2:
				objName = ast.ObjectName{
					Schema: parts[0],
					Name:   parts[1],
					Loc:    ast.Loc{Start: parts[0].Loc.Start, End: parts[1].Loc.End},
				}
			case 3:
				objName = ast.ObjectName{
					Database: parts[0],
					Schema:   parts[1],
					Name:     parts[2],
					Loc:      ast.Loc{Start: parts[0].Loc.Start, End: parts[2].Loc.End},
				}
			default:
				objName = ast.ObjectName{
					Name: parts[len(parts)-1],
					Loc:  parts[len(parts)-1].Loc,
				}
			}
			return p.parseFuncCall(objName, ast.Loc{Start: first.Loc.Start})
		}

		if len(parts) >= 4 {
			break // max 4 parts for column ref
		}
	}

	return &ast.ColumnRef{
		Parts: parts,
		Loc:   ast.Loc{Start: parts[0].Loc.Start, End: parts[len(parts)-1].Loc.End},
	}, nil
}

// parseFuncCall parses a function call starting after the opening '('.
// The name and startLoc identify the function name and its starting position.
func (p *Parser) parseFuncCall(name ast.ObjectName, startLoc ast.Loc) (*ast.FuncCallExpr, error) {
	p.advance() // consume '('

	funcName := strings.ToUpper(name.Name.Name)
	fc := &ast.FuncCallExpr{
		Name: name,
		Loc:  ast.Loc{Start: startLoc.Start},
	}

	// COUNT(*) special handling
	if funcName == "COUNT" && p.curIs('*') {
		p.advance()
		fc.Star = true
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		fc.Loc.End = closeTok.Loc.End
		return fc, nil
	}

	// DISTINCT handling for aggregates like COUNT(DISTINCT x)
	if p.curIs(kwDISTINCT) {
		p.advance()
		fc.Distinct = true
	}

	// TRIM special handling: TRIM( expr ) or TRIM( LEADING|TRAILING|BOTH expr FROM expr )
	// We parse TRIM as a regular function call with arguments.

	if !p.curIs(')') {
		args, err := p.parseFuncArgList()
		if err != nil {
			return nil, err
		}
		fc.Args = args
	}

	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	fc.Loc.End = closeTok.Loc.End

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
// If it encounters SELECT or WITH after the open paren, it parses a
// subquery and wraps it in SubqueryExpr.
func (p *Parser) parseParenExpr() (ast.Node, error) {
	openTok := p.advance() // consume '('
	startLoc := openTok.Loc.Start

	// Subquery: (SELECT ...) or (WITH ... SELECT ...), optionally with set ops
	if p.curIs(kwSELECT) || p.curIs(kwWITH) {
		var query ast.Node
		var err error
		if p.curIs(kwWITH) {
			query, err = p.parseWithQueryExpr()
		} else {
			query, err = p.parseQueryExpr()
		}
		if err != nil {
			return nil, err
		}
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		return &ast.SubqueryExpr{Query: query, Loc: ast.Loc{Start: startLoc, End: closeTok.Loc.End}}, nil
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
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
	typeName, err := p.parseDataType()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	return &ast.CastExpr{
		Expr:     expr,
		TypeName: typeName,
		Loc:      ast.Loc{Start: castTok.Loc.Start, End: closeTok.Loc.End},
	}, nil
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
	typeName, err := p.parseDataType()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	return &ast.CastExpr{
		Expr:     expr,
		TypeName: typeName,
		TryCast:  true,
		Loc:      ast.Loc{Start: castTok.Loc.Start, End: closeTok.Loc.End},
	}, nil
}

// parseIffExpr parses IFF( cond, then, else ).
func (p *Parser) parseIffExpr() (*ast.IffExpr, error) {
	iffTok := p.advance() // consume IFF
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	thenExpr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	elseExpr, err := p.parseExpr()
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

// parseJsonLiteral parses { key: value, key: value, ... }.
// Keys can be quoted strings or identifiers.
func (p *Parser) parseJsonLiteral() (*ast.JsonLiteralExpr, error) {
	openTok := p.advance() // consume '{'

	jl := &ast.JsonLiteralExpr{
		Loc: ast.Loc{Start: openTok.Loc.Start},
	}

	if !p.curIs('}') {
		for {
			pairLoc := p.cur.Loc
			var key string
			if p.curIs(tokString) {
				tok := p.advance()
				key = tok.Str
			} else if p.isIdentToken() {
				tok := p.advance()
				key = tok.Str
			} else {
				return nil, &ParseError{
					Position: p.cur.Loc.Start, End: p.cur.Loc.End,
					Message: "expected string or identifier key in JSON literal",
				}
			}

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

// parseLambdaExpr parses a lambda expression: x -> body or (x, y) -> body.
// Called when we know the current token is an ident followed by ->.
func (p *Parser) parseLambdaExpr() (*ast.LambdaExpr, error) {
	startLoc := p.cur.Loc

	ident, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	params := []ast.Ident{ident}

	// Consume ->
	if _, err := p.expect(tokArrow); err != nil {
		return nil, err
	}

	body, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &ast.LambdaExpr{
		Params: params,
		Body:   body,
		Loc:    ast.Loc{Start: startLoc.Start, End: ast.NodeLoc(body).End},
	}, nil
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
	// infix binary operator.
	low, err := p.parseExprPrec(bpComparison + 1)
	if err != nil {
		return nil, err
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

	openTok, err := p.expect('(')
	if err != nil {
		return nil, err
	}

	// Subquery: IN (SELECT ...) or IN (WITH ... SELECT ...), optionally with set ops
	if p.curIs(kwSELECT) || p.curIs(kwWITH) {
		var query ast.Node
		var err error
		if p.curIs(kwWITH) {
			query, err = p.parseWithQueryExpr()
		} else {
			query, err = p.parseQueryExpr()
		}
		if err != nil {
			return nil, err
		}
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		subq := &ast.SubqueryExpr{Query: query, Loc: ast.Loc{Start: openTok.Loc.Start, End: closeTok.Loc.End}}
		return &ast.InExpr{
			Expr:   left,
			Values: []ast.Node{subq},
			Not:    notFlag,
			Loc:    ast.Loc{Start: ast.NodeLoc(left).Start, End: closeTok.Loc.End},
		}, nil
	}

	values, err := p.parseExprList()
	if err != nil {
		return nil, err
	}

	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}

	return &ast.InExpr{
		Expr:   left,
		Values: values,
		Not:    notFlag,
		Loc:    ast.Loc{Start: ast.NodeLoc(left).Start, End: closeTok.Loc.End},
	}, nil
}

// parseLikeExpr parses [NOT] LIKE/ILIKE/RLIKE/REGEXP pattern [ESCAPE esc]
// or LIKE ANY (...). The NOT has already been consumed if present (notFlag=true).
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

	// LIKE ANY (...)
	if likeOp == ast.LikeOpLike && p.curIs(kwANY) {
		p.advance() // consume ANY
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		values, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		return &ast.LikeExpr{
			Expr:      left,
			Op:        likeOp,
			Not:       notFlag,
			Any:       true,
			AnyValues: values,
			Loc:       ast.Loc{Start: ast.NodeLoc(left).Start, End: closeTok.Loc.End},
		}, nil
	}

	// ILIKE ANY (...)
	if likeOp == ast.LikeOpILike && p.curIs(kwANY) {
		p.advance() // consume ANY
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		values, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		return &ast.LikeExpr{
			Expr:      left,
			Op:        likeOp,
			Not:       notFlag,
			Any:       true,
			AnyValues: values,
			Loc:       ast.Loc{Start: ast.NodeLoc(left).Start, End: closeTok.Loc.End},
		}, nil
	}

	// Regular LIKE/ILIKE/RLIKE/REGEXP pattern
	pattern, err := p.parseExprPrec(bpComparison + 1)
	if err != nil {
		return nil, err
	}

	le := &ast.LikeExpr{
		Expr:    left,
		Pattern: pattern,
		Op:      likeOp,
		Not:     notFlag,
		Loc:     ast.Loc{Start: ast.NodeLoc(left).Start, End: ast.NodeLoc(pattern).End},
	}

	// Optional ESCAPE clause (only for LIKE and ILIKE)
	if p.curIs(kwESCAPE) {
		p.advance() // consume ESCAPE
		escExpr, err := p.parseExprPrec(bpComparison + 1)
		if err != nil {
			return nil, err
		}
		le.Escape = escExpr
		le.Loc.End = ast.NodeLoc(escExpr).End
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

	// Collation can be a string literal or an identifier.
	var collation string
	switch {
	case p.curIs(tokString):
		tok := p.advance()
		collation = tok.Str
		return &ast.CollateExpr{
			Expr:      left,
			Collation: collation,
			Loc:       ast.Loc{Start: ast.NodeLoc(left).Start, End: tok.Loc.End},
		}, nil
	default:
		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		collation = ident.Name
		return &ast.CollateExpr{
			Expr:      left,
			Collation: collation,
			Loc:       ast.Loc{Start: ast.NodeLoc(left).Start, End: ident.Loc.End},
		}, nil
	}
}

// parseOverPostfix parses OVER ( window_spec ) and attaches it to the
// preceding function call.
func (p *Parser) parseOverPostfix(left ast.Node) (ast.Node, error) {
	fc, ok := left.(*ast.FuncCallExpr)
	if !ok {
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "OVER can only follow a function call",
		}
	}

	p.advance() // consume OVER

	ws, err := p.parseOverClause()
	if err != nil {
		return nil, err
	}
	fc.Over = ws
	fc.Loc.End = ws.Loc.End

	return fc, nil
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

	// Window frame: ROWS | RANGE | GROUPS
	if p.curIs(kwROWS) || p.isFrameKeyword() {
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

// isFrameKeyword checks if the current token is RANGE or GROUPS. Since
// RANGE is not a keyword in F2, we check by ident comparison. GROUPS is
// a keyword (kwGROUPS). ROWS is also a keyword (kwROWS).
func (p *Parser) isFrameKeyword() bool {
	if p.curIs(kwGROUPS) {
		return true
	}
	if p.curIsUnquotedWord("RANGE") {
		return true
	}
	return false
}

// parseWindowFrame parses ROWS|RANGE|GROUPS BETWEEN start AND end.
func (p *Parser) parseWindowFrame() (*ast.WindowFrame, error) {
	startLoc := p.cur.Loc

	var kind ast.WindowFrameKind
	switch {
	case p.curIs(kwROWS):
		kind = ast.FrameRows
		p.advance()
	case p.curIs(kwGROUPS):
		kind = ast.FrameGroups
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
	offset, err := p.parseExprPrec(bpComparison + 1)
	if err != nil {
		return ast.WindowBound{}, err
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

// parseColonAccess parses : field (JSON path access).
func (p *Parser) parseColonAccess(left ast.Node) (ast.Node, error) {
	p.advance() // consume ':'

	ident, err := p.parseIdent()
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

	// In dot access context, allow '$' prefix identifiers and general identifiers.
	ident, err := p.parseIdent()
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
func (p *Parser) parseFuncArgList() ([]ast.Node, error) {
	var args []ast.Node
	for {
		before := p.cur.Loc.Start
		arg, err := p.parseFuncArg()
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
func (p *Parser) parseFuncArg() (ast.Node, error) {
	if p.isIdentToken() && p.nextIs(tokAssoc) {
		start := p.cur.Loc.Start
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		p.advance() // consume '=>'
		value, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &ast.CallArg{
			Name:  name,
			Value: value,
			Loc:   ast.Loc{Start: start, End: p.prev.Loc.End},
		}, nil
	}
	return p.parseExpr()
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
	// ORDER BY ALL — the reserved keyword ALL stands for "all columns of the
	// SELECT list" (Snowflake). It is only the all-columns marker when it is
	// the entire order term: a lone ALL followed by a sort modifier (ASC/DESC/
	// NULLS) or a list/clause terminator (`,`, `;`, `)`, EOF). Because ALL is
	// reserved it can never begin a real ORDER BY expression, so this never
	// shadows a legitimate `ORDER BY <expr>`.
	if p.curIs(kwALL) && p.orderByAllFollows() {
		allTok := p.advance() // consume ALL
		item := &ast.OrderItem{
			All: true,
			Loc: allTok.Loc,
		}
		if err := p.parseOrderItemModifiers(item); err != nil {
			return nil, err
		}
		return item, nil
	}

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

// orderByAllFollows reports whether a `kwALL` at the current position is the
// `ORDER BY ALL` all-columns marker rather than something else. It is the
// marker only when, after ALL, the next token is a sort modifier (ASC/DESC/
// NULLS) or a term/clause terminator (`,`, `;`, `)`, EOF). The caller must
// already be positioned on the ALL token; this peeks one token ahead.
func (p *Parser) orderByAllFollows() bool {
	switch {
	case p.nextIs(kwASC), p.nextIs(kwDESC), p.nextIs(kwNULLS), p.nextIs(','), p.nextIs(';'), p.nextIs(')'), p.nextIs(tokEOF):
		return true
	}
	return false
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
