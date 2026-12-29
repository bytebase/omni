package parser

import (
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
)

// Precedence levels for Pratt parsing (low to high).
//
// The levels follow the rules in MariaDB's sql_yacc.yy, which are not MySQL's:
//
//	expr:         expr OR expr | expr XOR expr | expr AND expr | NOT expr | boolean_test
//	boolean_test: boolean_test IS [NOT] {TRUE|FALSE|UNKNOWN|NULL}
//	            | boolean_test comp_op predicate
//	            | boolean_test comp_op {ANY|ALL} (subquery) | predicate
//	predicate:    predicate [NOT] IN (...) | predicate [NOT] BETWEEN predicate AND predicate
//	            | predicate SOUNDS LIKE predicate | predicate [NOT] LIKE predicate
//	            | predicate [NOT] REGEXP predicate | bit_expr
//
// So a predicate binds tighter than a comparison (`a = b IN (1)` is `a = (b IN
// (1))`), and NOT reaches only as far down as an expr goes: `1 + NOT 2` is a
// syntax error and `NOT a = b` is `NOT (a = b)`. Unlike MySQL both predicates
// and IS TRUE chain: `1 IN (1) IN (1)`, `1 LIKE 2 LIKE 3` and `1 IS TRUE = 1`
// all parse. Measured on mariadb:11.8.8 (see operator_forms_test.go).
const (
	precNone       = 0
	precAssign     = 1  // the lowest level: a whole expression
	precOr         = 2  // OR, ||
	precXor        = 3  // XOR
	precAnd        = 4  // AND, &&
	precNot        = 5  // NOT (prefix)
	precComparison = 6  // =, <=>, >=, >, <=, <, <>, !=, IS
	precPredicate  = 7  // [NOT] IN, BETWEEN, LIKE, REGEXP, SOUNDS LIKE, MEMBER OF
	precBitOr      = 8  // | (the bottom of a bit_expr)
	precBitAnd     = 9  // &
	precShift      = 10 // <<, >>
	precAdd        = 11 // +, -
	precMul        = 12 // *, /, DIV, %, MOD
	precBitXor     = 13 // ^
	precUnary      = 14 // -, ~, !
	precCollate    = 15 // COLLATE (the bottom of a simple_expr)

	// precTop is above every infix operator: a primary starts here, so any
	// operator may take it as its left operand. MySQL's -> and ->> held this
	// level (16) until MariaDB's parser stopped reading them.
	precTop = 16
)

// parseExpr parses an expression using Pratt parsing / precedence climbing.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/expressions.html
func (p *Parser) parseExpr() (nodes.ExprNode, error) {
	return p.parseExprPrec(precAssign)
}

// parseBitExpr reads a bit_expr: arithmetic, bitwise and unary operators over
// primaries, and none of NOT, AND, OR, XOR, a comparison, IS, IN, BETWEEN, LIKE or
// REGEXP outside parentheses. A partition expression and a partition bound are
// each one, which is why `PARTITION BY HASH (a OR 1)` and `VALUES LESS THAN (NOT
// 1)` are 1064 while `HASH ((a OR 1))` parses.
func (p *Parser) parseBitExpr() (nodes.ExprNode, error) {
	return p.parseExprPrec(precBitOr)
}

// parseExprPrec parses an expression with the given minimum precedence.
// start is the offset of the left operand's first token, where every folded
// expression starts.
func (p *Parser) parseExprPrec(minPrec int) (nodes.ExprNode, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	start := p.pos()
	// NOT is an expr, not a primary: it stands where an expr may stand and its
	// operand runs down to the next AND, so it is read here where the level the
	// caller asked for is known.
	if p.cur.Type == kwNOT {
		if err := p.offerExprCandidates(); err != nil {
			return nil, err
		}
		if minPrec > precNot {
			return nil, p.syntaxErrorAtCur()
		}
		left, err := p.parseNotExpr(start)
		if err != nil {
			return nil, err
		}
		return p.parseInfixExprPrec(left, start, minPrec, precNot)
	}
	left, err := p.parsePrefixExpr()
	if err != nil {
		return nil, err
	}
	return p.parseInfixExprPrec(left, start, minPrec, precTop)
}

// parseInfixExprPrec continues Pratt parsing with an already-parsed left
// operand, folding infix operators of at least minPrec. start is the offset of
// the left operand's first token, where every folded expression starts.
//
// level is the highest operator that may take left as its left operand; it
// starts at the top for a primary and drops as operators fold. That is what
// says the grammar's non-associative rules.
func (p *Parser) parseInfixExprPrec(left nodes.ExprNode, start int, minPrec int, level int) (nodes.ExprNode, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	var err error
	for {
		prec, binOp, ok := p.infixPrecedence()
		if !ok || prec < minPrec || prec > level {
			break
		}

		// Handle special infix operators
		switch {
		case p.cur.Type == kwIS:
			left, err = p.parseIsExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precComparison
			continue

		case p.cur.Type == kwBETWEEN || (p.cur.Type == kwNOT && p.peekNext().Type == kwBETWEEN):
			left, err = p.parseBetweenExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precPredicate
			continue

		case p.cur.Type == kwIN || (p.cur.Type == kwNOT && p.peekNext().Type == kwIN):
			left, err = p.parseInExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precPredicate
			continue

		case p.cur.Type == kwLIKE || (p.cur.Type == kwNOT && p.peekNext().Type == kwLIKE):
			left, err = p.parseLikeExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precPredicate
			continue

		case p.cur.Type == kwSOUNDS:
			left, err = p.parseSoundsLikeExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precPredicate
			continue

		case p.cur.Type == kwREGEXP || p.cur.Type == kwRLIKE ||
			(p.cur.Type == kwNOT && (p.peekNext().Type == kwREGEXP || p.peekNext().Type == kwRLIKE)):
			left, err = p.parseRegexpExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precPredicate
			continue

		case p.cur.Type == kwCOLLATE:
			p.advance() // consume COLLATE
			// MariaDB 11.8 answers 1064 for `x COLLATE BINARY` (the reserved
			// word) and for the column option `... COLLATE BINARY` alike,
			// unlike MySQL 8.0, which takes the column-option form. Measured on
			// mariadb:11.8.8.
			collation, _, err := p.parseIdentifier()
			if err != nil {
				return nil, err
			}
			left = &nodes.CollateExpr{
				Loc:       nodes.Loc{Start: start, End: p.prev.End},
				Expr:      left,
				Collation: collation,
			}
			continue
		}

		// Regular binary operator
		// Capture original operator text for auto-alias when it differs from canonical form.
		var originalOp string
		switch {
		case p.cur.Type == kwMOD:
			originalOp = "MOD"
		case p.cur.Type == tokNotEq && p.cur.Str == "!=":
			originalOp = "!="
		case p.cur.Type == tokOrOr:
			originalOp = "||"
		case p.cur.Type == tokAndAnd:
			originalOp = "&&"
		}
		isComparison := prec == precComparison
		p.advance() // consume operator

		// Quantified-subquery RHS: `expr comp_op {ANY|SOME|ALL} (subquery)`.
		// Only after a comparison operator, and <=> is not a comp_op: `a <=> ANY
		// (q)` is 1064. The quantifier is recorded on the SubqueryExpr so
		// consumers can distinguish from a scalar subquery comparison.
		if isComparison && binOp != nodes.BinOpNullSafeEq && (p.cur.Type == kwALL || ((p.cur.Type == kwANY || p.cur.Type == kwSOME) && p.peekNext().Type == '(')) {
			// ANY and SOME are not reserved: `1 = any` compares with a column.
			quantTok := p.advance()
			quantifier := strings.ToUpper(quantTok.Str)
			if _, err := p.expect('('); err != nil {
				return nil, err
			}
			if !p.isQueryExpressionStart() {
				return nil, p.syntaxErrorAtCur()
			}
			subStart := p.pos()
			sub, err := p.parseSubqueryExpr()
			if err != nil {
				return nil, err
			}
			if err := refuseLimitedSubquery(sub.Select, subStart); err != nil {
				return nil, err
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			sub.Loc.Start = subStart
			sub.Loc.End = p.prev.End
			sub.Quantifier = quantifier
			left = &nodes.BinaryExpr{
				Loc:        nodes.Loc{Start: start, End: p.prev.End},
				Op:         binOp,
				Left:       left,
				Right:      sub,
				OriginalOp: originalOp,
			}
			level = precComparison
			continue
		}

		right, err := p.parseExprPrec(prec + 1)
		if err != nil {
			return nil, err
		}

		left = &nodes.BinaryExpr{
			Loc:        nodes.Loc{Start: start, End: p.prev.End},
			Op:         binOp,
			Left:       left,
			Right:      right,
			OriginalOp: originalOp,
		}
		level = prec
	}

	return left, nil
}

// infixPrecedence returns the precedence and operator for the current token
// if it is an infix operator.
//
// MySQL's -> and ->> are not among them. MariaDB's sql_yacc.yy has no such
// token, and the pinned 10.7.8, 10.11.19, 11.4.13 and 11.8.8 servers all answer
// SELECT CAST('{"k":1}' AS JSON)->'$.k' with 1064; a column path is
// JSON_EXTRACT() or JSON_UNQUOTE() there.
func (p *Parser) infixPrecedence() (int, nodes.BinaryOp, bool) {
	switch p.cur.Type {
	case kwOR, tokOrOr:
		return precOr, nodes.BinOpOr, true
	case kwXOR:
		return precXor, nodes.BinOpXor, true
	case kwAND, tokAndAnd:
		return precAnd, nodes.BinOpAnd, true

	// NOT as infix: NOT IN, NOT LIKE, NOT BETWEEN, NOT REGEXP
	case kwNOT:
		switch p.peekNext().Type {
		case kwIN, kwLIKE, kwBETWEEN, kwREGEXP, kwRLIKE:
			return precPredicate, 0, true // handled specially
		}
		return 0, 0, false

	// Comparison operators
	case '=':
		return precComparison, nodes.BinOpEq, true
	case tokNullSafeEq:
		return precComparison, nodes.BinOpNullSafeEq, true
	case tokNotEq:
		return precComparison, nodes.BinOpNe, true
	case '<':
		return precComparison, nodes.BinOpLt, true
	case '>':
		return precComparison, nodes.BinOpGt, true
	case tokLessEq:
		return precComparison, nodes.BinOpLe, true
	case tokGreaterEq:
		return precComparison, nodes.BinOpGe, true
	case kwIS:
		return precComparison, 0, true // handled specially
	case kwLIKE, kwREGEXP, kwRLIKE, kwIN, kwBETWEEN, kwSOUNDS:
		return precPredicate, 0, true

	// Bit operators
	case '|':
		return precBitOr, nodes.BinOpBitOr, true
	case '&':
		return precBitAnd, nodes.BinOpBitAnd, true
	case tokShiftLeft:
		return precShift, nodes.BinOpShiftLeft, true
	case tokShiftRight:
		return precShift, nodes.BinOpShiftRight, true

	// Arithmetic
	case '+':
		return precAdd, nodes.BinOpAdd, true
	case '-':
		return precAdd, nodes.BinOpSub, true
	case '*':
		return precMul, nodes.BinOpMul, true
	case '/':
		return precMul, nodes.BinOpDiv, true
	case kwDIV:
		return precMul, nodes.BinOpDivInt, true
	case '%':
		return precMul, nodes.BinOpMod, true
	case kwMOD:
		return precMul, nodes.BinOpMod, true

	case '^':
		return precBitXor, nodes.BinOpBitXor, true

	case kwCOLLATE:
		return precCollate, 0, true

	}

	return 0, 0, false
}

// offerExprCandidates is the completion hook at the start of any expression: it
// offers column and function candidates when the cursor is here.
func (p *Parser) offerExprCandidates() error {
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		p.addRuleCandidate("func_name")
		return &ParseError{Message: "collecting"}
	}
	return nil
}

// parseNotExpr reads `NOT expr`, whose operand runs down to the next AND, XOR or
// OR. `!` is not this: it is a simple_expr and binds to the next primary.
func (p *Parser) parseNotExpr(start int) (nodes.ExprNode, error) {
	p.advance() // consume NOT
	operand, err := p.parseExprPrec(precNot)
	if err != nil {
		return nil, err
	}
	if operand == nil {
		return nil, p.syntaxErrorAtCur()
	}
	return &nodes.UnaryExpr{
		Loc:     nodes.Loc{Start: start, End: p.prev.End},
		Op:      nodes.UnaryNot,
		Operand: operand,
	}, nil
}

// parsePrefixExpr parses prefix/primary expressions.
func (p *Parser) parsePrefixExpr() (nodes.ExprNode, error) {
	if err := p.offerExprCandidates(); err != nil {
		return nil, err
	}

	switch p.cur.Type {
	case '-':
		return p.parseUnaryExpr(nodes.UnaryMinus)
	case '+':
		// Unary plus — just parse the operand. It recurses here rather than
		// through parseExprPrec, so it counts its own nesting.
		if err := p.enterNesting(); err != nil {
			return nil, err
		}
		defer p.leaveNesting()
		p.advance()
		operand, err := p.parsePrefixExpr()
		if err != nil {
			return nil, err
		}
		if err := p.refuseBareIntervalOperand(operand); err != nil {
			return nil, err
		}
		return operand, nil
	case '~':
		return p.parseUnaryExpr(nodes.UnaryBitNot)
	case '!':
		expr, err := p.parseUnaryExpr(nodes.UnaryNot)
		if err == nil {
			if ue, ok := expr.(*nodes.UnaryExpr); ok {
				ue.OriginalOp = "!"
			}
		}
		return expr, err
	case kwEXISTS_KW:
		return p.parseExistsExpr()
	case kwCASE:
		return p.parseCaseExpr()
	case kwINTERVAL:
		return p.parseIntervalExpr()
	case '{':
		return p.parseODBCEscape()
	case kwMATCH:
		return p.parseMatchExpr()
	case kwBINARY:
		return p.parseUnaryExpr(nodes.UnaryBinary)
	default:
		return p.parsePrimaryExpr()
	}
}

// atUserVarAssign reports whether the next two tokens start `@name := ...`. A
// user variable is the only thing := assigns to here: `a := 1`, `1 := 2` and
// `(@a) := 1` are syntax errors, and so is `@@a := 1`, since the lexer gives a
// system variable as tokAt2.
func (p *Parser) atUserVarAssign() bool {
	if p.atQuotedUserVar() {
		lookahead := *p.lexer
		return lookahead.NextToken().Type == tokAssign
	}
	return p.cur.Type == tokIDENT && len(p.cur.Str) > 1 && p.cur.Str[0] == '@' && !p.backtickQuotedAt(p.cur.Loc) &&
		p.peekNext().Type == tokAssign
}

// parseUserVarAssign reads `@name := expr`, with the right side read at rhsPrec.
func (p *Parser) parseUserVarAssign(rhsPrec int) (nodes.ExprNode, error) {
	start := p.pos()
	ref, err := p.parseVariableRef()
	if err != nil {
		return nil, err
	}
	p.advance() // consume :=
	right, err := p.parseExprPrec(rhsPrec)
	if err != nil {
		return nil, err
	}
	if right == nil {
		return nil, p.syntaxErrorAtCur()
	}
	return &nodes.BinaryExpr{
		Loc:   nodes.Loc{Start: start, End: p.prev.End},
		Op:    nodes.BinOpAssign,
		Left:  ref,
		Right: right,
	}, nil
}

// parseUnaryExpr parses a unary expression.
// refuseBareIntervalOperand refuses an INTERVAL literal as the operand of a
// prefix operator: '-', '+', '~', '!' and BINARY take a simple_expr, and the
// literal is one only as `INTERVAL_SYM expr interval '+' expr`, so `DO - INTERVAL
// a DAY` is a 1064. A '+' after it is that production's, read by the caller.
// Ref: simple_expr in sql/sql_yacc.yy.
func (p *Parser) refuseBareIntervalOperand(operand nodes.ExprNode) error {
	if isBareInterval(operand) && p.cur.Type != '+' {
		return p.syntaxErrorAtCur()
	}
	return nil
}

func (p *Parser) parseUnaryExpr(op nodes.UnaryOp) (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume operator

	operand, err := p.parseExprPrec(precUnary)
	if err != nil {
		return nil, err
	}
	if err := p.refuseBareIntervalOperand(operand); err != nil {
		return nil, err
	}

	return &nodes.UnaryExpr{
		Loc:     nodes.Loc{Start: start, End: p.prev.End},
		Op:      op,
		Operand: operand,
	}, nil
}

// foldAdjacentStringLits folds a run of adjacent quoted strings into lit:
// 'a' 'b' is one literal with the value ab (text_literal, MariaDB 11.8
// sql/sql_yacc.yy). A run may start with an introduced or national string, whose
// character set it keeps, and continues only with bare strings: on 11.8.8
// _utf8mb4'a' 'b' and N'a' 'b' are ab, while 'a' _utf8mb4'b' and 'a' x'62' are
// 1064s. MariaDB names the column after the whole value: SELECT 'a' 'b' is
// column ab.
func (p *Parser) foldAdjacentStringLits(lit *nodes.StringLit) {
	if p.cur.Type != tokSCONST {
		return
	}
	var sb strings.Builder
	sb.WriteString(lit.Value)
	for p.cur.Type == tokSCONST {
		next := p.advance()
		sb.WriteString(next.Str)
	}
	lit.Value = sb.String()
	lit.Loc.End = p.prev.End
}

// parsePrimaryExpr parses atoms: literals, column refs, subqueries, func calls, parenthesized exprs.
func (p *Parser) parsePrimaryExpr() (nodes.ExprNode, error) {
	switch p.cur.Type {
	case tokICONST:
		tok := p.advance()
		return intLit(tok, p.prev.End), nil

	case tokFCONST:
		tok := p.advance()
		return &nodes.FloatLit{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Value: tok.Str}, nil

	case tokSCONST:
		tok := p.advance()
		lit := &nodes.StringLit{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Value: tok.Str}
		p.foldAdjacentStringLits(lit)
		return lit, nil

	case tokXCONST:
		tok := p.advance()
		return &nodes.HexLit{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Value: tok.Str}, nil

	case tokBCONST:
		tok := p.advance()
		return &nodes.BitLit{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Value: tok.Str}, nil

	case kwTRUE:
		tok := p.advance()
		return &nodes.BoolLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: true}, nil

	case kwFALSE:
		tok := p.advance()
		return &nodes.BoolLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: false}, nil

	case kwOFF:
		tok := p.advance()
		return &nodes.BoolLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: false}, nil

	case kwNULL:
		tok := p.advance()
		return &nodes.NullLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}}, nil

	case kwDEFAULT:
		return p.parseDefaultExpr()

	case kwCURRENT_DATE, kwCURRENT_TIME, kwCURRENT_TIMESTAMP, kwCURRENT_USER, kwCURRENT_ROLE, kwLOCALTIME,
		kwLOCALTIMESTAMP, kwUTC_DATE, kwUTC_TIME, kwUTC_TIMESTAMP:
		// The refusals read the keyword before parseTemporalKeyword consumes it.
		if err := p.refusePartitionFunction(strings.ToUpper(p.cur.Str), false, p.cur.Loc); err != nil {
			return nil, err
		}
		if err := p.refuseStoredExprClock(p.cur.Loc); err != nil {
			return nil, err
		}
		return p.parseTemporalKeyword()

	// A `?` parameter marker is a simple_expr alternative in MariaDB (shared
	// with MySQL), so it is a valid operand anywhere an expression is: a bare
	// `DO ?`, the offset of LEAD/LAG (read as an ordinary argument), and a
	// window-frame bound (read through parseFrameBound's expr). MariaDB accepts
	// `?` only under PREPARE; the catalog analyzer boundary rejects any
	// statement carrying an unbound marker.
	case '?':
		tok := p.advance()
		return &nodes.ParamMarkerExpr{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}}, nil

	case '(':
		return p.parseParenExpr()

	case kwCAST:
		if p.funcWordIsName() {
			return p.parseIdentExpr()
		}
		return p.parseCastExpr()

	case kwEXTRACT:
		if p.funcWordIsName() {
			return p.parseIdentExpr()
		}
		return p.parseExtractExpr()

	case kwCONVERT:
		return p.parseConvertExpr()

	case kwROW:
		// MariaDB's ROW_SYM is no reserved word, so it is a name unless a '(' makes it the
		// constructor. ROW(1) is the constructor too, and refused there, rather
		// than a call of a function named row (measured).
		if p.peekNext().Type == '(' {
			return p.parseRowConstructor()
		}
		return p.parseIdentExpr()

	case kwVALUES:
		return p.parseValuesFunc()

	case kwNEXT:
		// NEXT VALUE FOR seq — MariaDB sequence value function. NEXT is otherwise
		// a plain identifier (e.g. a column named "next").
		if p.peekNext().Type == kwVALUE {
			return p.parseNextValueFor()
		}
		return p.parseIdentExpr()

	case kwPREVIOUS:
		// PREVIOUS VALUE FOR seq — likewise a plain identifier otherwise.
		if p.peekNext().Type == kwVALUE {
			return p.parsePreviousValueFor()
		}
		return p.parseIdentExpr()

	// Words the parser reads as function calls by token. Unless `(` follows they are
	// names, as in `SELECT count FROM t` and `SELECT rank FROM t`, where MariaDB does not
	// reserve them.
	case kwRANK, kwDENSE_RANK, kwROW_NUMBER, kwNTILE,
		kwLAG, kwLEAD, kwFIRST_VALUE, kwLAST_VALUE, kwNTH_VALUE,
		kwPERCENT_RANK, kwCUME_DIST, kwGROUPING,
		// Reserved function-name keywords registered in Phase 2
		kwNOW, kwCURDATE, kwCURTIME, kwSYSDATE,
		kwDATE_ADD, kwDATE_SUB, kwMID, kwSUBSTR,
		kwSTD, kwSTDDEV, kwSTDDEV_POP, kwSTDDEV_SAMP,
		kwBIT_AND, kwBIT_OR, kwBIT_XOR,
		kwJSON_ARRAYAGG, kwJSON_OBJECTAGG, kwJSON_DUALITY_OBJECT,
		kwVAR_POP, kwVAR_SAMP, kwVARIANCE,
		// Aggregate/scalar function keywords classified reserved in Phase 3
		kwCOUNT, kwSUM, kwMIN, kwMAX, kwGROUP_CONCAT,
		kwSUBSTRING, kwTRIM, kwPOSITION,
		// IF(cond, val, val) — reserved keyword also used as function
		kwIF,
		// Reserved keywords that are also function names (function_call_keyword / function_call_conflict)
		kwCHAR, kwINSERT, kwLEFT, kwRIGHT, kwDATABASE,
		kwMOD, kwREPEAT, kwREPLACE:
		if p.funcWordIsName() {
			return p.parseIdentExpr()
		}
		start := p.pos()
		tok := p.advance()
		return p.parseFuncCall(start, "", strings.ToUpper(tok.Str))

	default:
		// `@name := expr` is a primary here (variable_aux in sql_yacc.yy), so it
		// stands wherever a primary does and takes all of the expression to its
		// right: `1 + @a := 2 + 3` is 6, with @a set to 5.
		if p.atUserVarAssign() {
			return p.parseUserVarAssign(precAssign)
		}

		// Variable reference
		if p.isVariableRef() {
			return p.parseVariableRef()
		}

		// Temporal literals: DATE '2024-01-01', TIME '12:00:00', TIMESTAMP '2024-01-01 12:00:00'
		if (p.cur.Type == kwDATE || p.cur.Type == kwTIME || p.cur.Type == kwTIMESTAMP) && p.peekNext().Type == tokSCONST {
			typeTok := p.advance() // consume DATE/TIME/TIMESTAMP keyword
			valTok := p.advance()  // consume the string literal
			if err := temporalLiteralRefused(typeTok, valTok); err != nil {
				return nil, err
			}
			return &nodes.TemporalLit{
				Loc:   nodes.Loc{Start: typeTok.Loc, End: valTok.End},
				Type:  strings.ToUpper(typeTok.Str),
				Value: valTok.Str,
			}, nil
		}

		// N'text' is a string in the national character set (NCHAR_STRING in
		// text_literal, MariaDB 11.8 sql/sql_yacc.yy): the lexer reads N or n
		// directly before a quote as one token.
		if p.atNationalString() {
			nTok := p.advance() // consume N
			strTok := p.advance()
			lit := &nodes.StringLit{
				Loc:      nodes.Loc{Start: nTok.Loc, End: strTok.End},
				Value:    strTok.Str,
				National: true,
			}
			p.foldAdjacentStringLits(lit)
			return lit, nil
		}

		// Charset introducer: _utf8mb4'hello', _latin1'world'
		if p.cur.Type == tokIDENT && strings.HasPrefix(p.cur.Str, "_") && !p.backtickQuotedAt(p.cur.Loc) && p.peekNext().Type == tokSCONST {
			charsetTok := p.advance() // consume the charset identifier
			strTok := p.advance()     // consume the string literal
			lit := &nodes.StringLit{
				Loc:     nodes.Loc{Start: charsetTok.Loc, End: strTok.End},
				Value:   strTok.Str,
				Charset: charsetTok.Str,
			}
			p.foldAdjacentStringLits(lit)
			return lit, nil
		}

		// An introducer takes a hex or bit literal too and makes it a string of that
		// character set (UNDERSCORE_CHARSET hex_or_bin_String in literal):
		// mariadb:11.8.8 stores _latin1 X'61' as _latin1'a'.
		if p.cur.Type == tokIDENT && isCharsetIntroducer(p.cur.Str) && !p.backtickQuotedAt(p.cur.Loc) {
			if next := p.peekNext().Type; next == tokXCONST || next == tokBCONST {
				return p.parseIntroducedByteString()
			}
		}

		// Identifier — could be column ref or function call
		if p.isIdentToken() {
			return p.parseIdentExpr()
		}

		return nil, p.syntaxErrorAtCur()
	}
}

// funcWordIsName reports whether the function word at p.cur is a name here, which is when
// no `(` follows. parseIdentExpr then refuses the words MariaDB reserves.
func (p *Parser) funcWordIsName() bool {
	return p.peekNext().Type != '('
}

// parseIdentExpr parses an identifier that could be a column ref or function call.
func (p *Parser) parseIdentExpr() (nodes.ExprNode, error) {
	if p.refusesFunctionName() {
		return nil, p.syntaxErrorAtTok(p.peekNext())
	}
	start := p.pos()
	name, _, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}

	// Check for function call: name(
	if p.cur.Type == '(' {
		// But first check if this could be a schema-qualified function: name.name(
		// No — MySQL doesn't use schema.func() syntax in expressions (use schema.func())
		return p.parseFuncCall(start, "", name)
	}

	// Check for qualified name: name.name or name.name.name
	if p.cur.Type == '.' {
		p.advance()

		// Completion: after "table.", offer columnref
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			return nil, &ParseError{Message: "collecting"}
		}

		name2, _, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}

		// name.name( — schema.func()
		if p.cur.Type == '(' {
			return p.parseFuncCall(start, name, name2)
		}

		// Check for third part: schema.table.col or schema.table.*
		if p.cur.Type == '.' {
			p.advance()

			// Completion: after "schema.table.", offer columnref
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate("columnref")
				return nil, &ParseError{Message: "collecting"}
			}

			name3, _, err := p.parseIdentifier()
			if err != nil {
				return nil, err
			}
			// db.package.routine( — a stored package's routine.
			if p.cur.Type == '(' {
				return p.parsePackageFuncCall(start, name, name2, name3)
			}
			if err := p.refuseNoFieldsName(name3, true, start); err != nil {
				return nil, err
			}
			return &nodes.ColumnRef{
				Loc:    nodes.Loc{Start: start, End: p.prev.End},
				Schema: name,
				Table:  name2,
				Column: name3,
			}, nil
		}

		// A trigger's NEW and OLD answer to its event as they are read.
		if err := p.refuseTriggerRowRead(name, start); err != nil {
			return nil, err
		}

		if err := p.refuseNoFieldsName(name2, true, start); err != nil {
			return nil, err
		}

		// table.col
		return &nodes.ColumnRef{
			Loc:    nodes.Loc{Start: start, End: p.prev.End},
			Table:  name,
			Column: name2,
		}, nil
	}

	if err := p.refuseNoFieldsName(name, false, start); err != nil {
		return nil, err
	}

	// Plain column ref
	return &nodes.ColumnRef{
		Loc:    nodes.Loc{Start: start, End: p.prev.End},
		Column: name,
	}, nil
}

// backtickQuotedAt reports whether the token at absolute offset off is a
// quoted identifier: in backticks, or in '"' under ANSI_QUOTES.
func (p *Parser) backtickQuotedAt(off int) bool {
	b := p.byteAt(off)
	return b == '`' || b == '"' && p.lexer.mode.ANSIQuotes
}

// byteAt returns the input byte at offset off, or 0 outside the input.
func (p *Parser) byteAt(off int) byte {
	if i := off - p.lexer.baseOffset; i >= 0 && i < len(p.lexer.input) {
		return p.lexer.input[i]
	}
	return 0
}

// atNationalString reports whether the current token is the N of N'text': an unquoted N or n
// with a single-quoted string directly after it. N"x" and N 'x' are the column N with an alias.
func (p *Parser) atNationalString() bool {
	if !strings.EqualFold(p.cur.Str, "N") || p.cur.Type != tokIDENT || p.backtickQuotedAt(p.cur.Loc) {
		return false
	}
	next := p.peekNext()
	return next.Type == tokSCONST && next.Loc == p.cur.End && p.byteAt(next.Loc) == '\''
}

// parseFuncCall parses a function call after the name has been consumed.
func (p *Parser) parseFuncCall(start int, schema, name string) (nodes.ExprNode, error) {
	// NEXTVAL, LASTVAL and SETVAL name a sequence, a table, which no expression context holds
	// to a variable (sp_fields.go).
	if schema == "" {
		switch strings.ToUpper(name) {
		case "NEXTVAL", "LASTVAL", "SETVAL":
			defer p.enterQuery()()
		}
	}
	// The builtins below take their special argument syntax (COUNT(*),
	// DISTINCT, TRIM's FROM, SUBSTRING's FROM and FOR, GROUP_CONCAT's ORDER BY
	// and SEPARATOR, the keyword arguments, OVER) from the grammar's keyword for
	// the name, and only an unquoted name is that keyword. A backtick-quoted
	// name is an identifier, and a schema-qualified one a stored function: the
	// call is an ordinary one, with ordinary expressions for arguments and no
	// window. MariaDB 11.8.8 parses `count`(a) and `trim`(b, 'x') and answers
	// 1630 for the missing stored function, and answers 1064 for `count`(*),
	// `trim`(LEADING 'x' FROM b), test.count(DISTINCT a), `sum`(a) OVER ()
	// and the other special forms under a quoted name or a qualified one. The
	// exception is below: a qualified TRIM or SUBSTRING. p.prev is the name's
	// token, the one after the dot when the name is qualified.
	nameQuoted := p.backtickQuotedAt(p.prev.Loc)
	// spacedGeneric records that a gated builtin keyword became a generic call
	// only because a space sits before its '(' (see spacedFuncWords); deparse
	// keeps the space so the call does not re-lex as the builtin.
	spacedGeneric := schema == "" && !nameQuoted && p.spacedFuncWordIsName(strings.ToUpper(name))
	builtin := schema == "" && !nameQuoted && !spacedGeneric
	// A spaced gated keyword is a generic stored-function call, which a stored
	// expression (a generated column, a column CHECK or DEFAULT) forbids like a
	// qualified one: mariadb:11.8.8 rejects b INT AS (position (a)) where the
	// adjacent builtin is allowed.
	if err := p.refuseStoredExprFunction(strings.ToUpper(name), schema != "" || spacedGeneric, start); err != nil {
		return nil, err
	}
	// A stored function's database is held to check_db_name as its call parses.
	if schema != "" || strings.Contains(p.inputText(start, p.prev.Loc), ".") {
		if err := refuseDatabaseName(schema, start); err != nil {
			return nil, err
		}
	}
	// A spaced gated keyword is a generic stored-function call, which a partition
	// expression forbids like any qualified or quoted one: mariadb:11.8.8 accepts
	// HASH(sum(a)) but rejects HASH(sum (a)) and HASH(`sum`(a)).
	if err := p.refusePartitionFunction(strings.ToUpper(name), schema != "" || nameQuotedFunction(p, schema) || spacedGeneric, start); err != nil {
		return nil, err
	}
	p.advance() // consume '('

	fc := &nodes.FuncCallExpr{
		Loc:         nodes.Loc{Start: start},
		Schema:      schema,
		Name:        strings.ToUpper(name),
		RawName:     name,
		HasParens:   true,
		SpacedParen: spacedGeneric,
		NameQuoted:  nameQuoted,
	}

	// Handle special function forms
	upperName := strings.ToUpper(name)

	if builtin {
		switch upperName {
		case "COUNT":
			// COUNT(*), COUNT(DISTINCT ...) and the rest of its own
			// productions.
			return p.parseCountFunc(fc)
		case "POSITION":
			// POSITION(substr IN str) — the keyword is the only separator.
			return p.parsePositionFunc(start)
		case "TRIM":
			// TRIM([LEADING|TRAILING|BOTH] [remstr FROM] str)
			return p.parseTrimFunc(fc)
		case "TRIM_ORACLE":
			// TRIM_ORACLE '(' trim_operands ')', the TRIM of sql_mode=ORACLE, which
			// the server stores as oracle_schema.trim(...): it reads as that call.
			fc.Schema, fc.Name, fc.RawName = "oracle_schema", "TRIM", "trim"
			return p.parseTrimFunc(fc)
		case "COLUMN_ADD", "COLUMN_CREATE", "COLUMN_DELETE", "COLUMN_GET":
			return p.parseDynColFunc(fc)
		case "PERCENTILE_CONT", "PERCENTILE_DISC", "MEDIAN":
			return p.parsePercentileFunc(fc)
		case "VALUE":
			return p.parseValueFunc(fc)
		case "SUBSTRING", "SUBSTR":
			// SUBSTRING(str, pos, len) or SUBSTRING(str FROM pos FOR len)
			return p.parseSubstringFunc(fc)
		// Keyword-argument builtins: their first argument (or a trailing
		// clause) is a bare keyword the engine lexes as a token, never an
		// identifier — a backtick-quoted unit is a syntax error (oracle
		// mariadb 11.8.8).
		case "TIMESTAMPDIFF", "TIMESTAMPADD":
			return p.parseTimestampFunc(fc)
		case "GET_FORMAT":
			return p.parseGetFormatFunc(fc)
		case "WEIGHT_STRING":
			// WEIGHT_STRING(expr [AS CHAR(n) | AS BINARY(n)]) — the AS clause
			// is weight_string's own grammar, not a general cast.
			return p.parseWeightStringFunc(fc)
		}

		// An aggregate's arguments may carry a quantifier prefix, and which
		// prefixes and how many arguments is per-aggregate (see funcargs.go).
		// A builtin that is not an aggregate takes neither: mariadb:11.8.8
		// answers 1064 for `abs(distinct c1)`.
		if spec, ok := aggArgSpecs[upperName]; ok {
			// An aggregate whose grammar puts the quantifier before each
			// argument reads it there instead, so ALL appears at most once per
			// argument.
			if !spec.allPerArg {
				q, err := p.parseAggQuantifier(spec.quant)
				if err != nil {
					return nil, err
				}
				fc.Quantifier = q
			}
			if upperName == "GROUP_CONCAT" {
				return p.parseGroupConcatFunc(fc)
			}
			if err := p.parseAggArgs(fc, spec); err != nil {
				return nil, err
			}
			return p.finishFuncCall(fc, builtin)
		}
	} else if schema != "" && !nameQuoted {
		switch upperName {
		case "TRIM", "SUBSTRING", "SUBSTR":
			return p.parseQualifiedTrimSubstring(fc)
		}
	}

	// Completion: at the start of the function argument list (including
	// empty parens), offer columnref/func_name candidates.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		p.addRuleCandidate("func_name")
		return nil, &ParseError{Message: "collecting"}
	}

	if builtin {
		if done, err := p.parseTemporalCall(fc); done {
			if err != nil {
				return nil, err
			}
			return fc, nil
		}
	}

	// Empty argument list. CHAR's expr_list is never empty: mariadb:11.8.8 answers 1064 for
	// CHAR().
	if p.cur.Type == ')' {
		if builtin && upperName == "CHAR" {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		if schema == "" {
			if err := refuseNativeArgCount(upperName, 0, start); err != nil {
				return nil, err
			}
		}
		if builtin {
			if err := p.refuseSequenceCall(fc); err != nil {
				return nil, err
			}
		}
		return p.finishFuncCall(fc, builtin)
	}

	// Regular argument list
	for {
		var arg nodes.ExprNode
		var err error
		if builtin {
			arg, err = p.parseExpr()
		} else {
			arg, err = p.parseOrdinaryCallArg()
		}
		if err != nil {
			return nil, err
		}
		// A call's arguments are expressions, which neither * nor a bare INTERVAL
		// is: mariadb:11.8.8 answers 1064 for abs(*), sum(*) and
		// abs(INTERVAL 1 DAY). COUNT is the one builtin whose grammar has a star,
		// in its own production (see parseCountFunc), and the date arithmetic
		// builtins read theirs in parseDateArgs.
		if arg == nil || isBareInterval(arg) {
			return nil, p.syntaxErrorAtCur()
		}
		fc.Args = append(fc.Args, arg)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	// CHAR(n, ... USING charset_name). Ref: CHAR_SYM '(' expr_list USING
	// charset_name ')' in MariaDB 11.8 sql/sql_yacc.yy.
	if builtin && upperName == "CHAR" && p.cur.Type == kwUSING {
		p.advance()
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("charset")
			return nil, &ParseError{Message: "collecting"}
		}
		cs, err := p.parseCharsetName()
		if err != nil {
			return nil, err
		}
		fc.Using = cs
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		// The production has no window.
		fc.Loc.End = p.prev.End
		return fc, nil
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	if schema == "" {
		if err := refuseNativeArgCount(upperName, len(fc.Args), start); err != nil {
			return nil, err
		}
	}
	if builtin {
		if err := p.refuseSequenceCall(fc); err != nil {
			return nil, err
		}
	}

	return p.finishFuncCall(fc, builtin)
}

// parseWeightStringFunc parses weight_string '(' Expression
// [ "AS" Char FieldLen | "AS" "BINARY" FieldLen ] ')', where Char is
// CHAR | CHARACTER and FieldLen is '(' LengthNum ')'. The AS clause is
// optional and names no general cast type, so `WEIGHT_STRING(c AS DECIMAL(1))`
// and a bare `WEIGHT_STRING(c AS CHAR)` without the length are 1064s on
// MariaDB 11.8. The LEVEL clause is a separate, still-unsupported form.
// p.cur is just past '('.
func (p *Parser) parseWeightStringFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	// Completion parity with the generic argument path this intercepts.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		p.addRuleCandidate("func_name")
		return nil, &ParseError{Message: "collecting"}
	}
	arg, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if arg == nil {
		return nil, p.syntaxErrorAtCur()
	}
	fc.Args = []nodes.ExprNode{arg}

	// WEIGHT_STRING(expr, result_length, nweights, flags), each a ulong_num: the
	// form MariaDB stores every WEIGHT_STRING as. The numbers are its arguments.
	if p.cur.Type == ',' {
		for range 3 {
			p.advance() // consume ','
			if p.cur.Type != tokICONST && p.cur.Type != tokFCONST && !p.atHexNum() {
				return nil, p.syntaxErrorAtCur()
			}
			num, err := p.parsePrimaryExpr()
			if err != nil {
				return nil, err
			}
			fc.Args = append(fc.Args, num)
			if len(fc.Args) < 4 && p.cur.Type != ',' {
				return nil, p.syntaxErrorAtCur()
			}
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return p.finishFuncCall(fc, true)
	}

	asChar := false
	if p.cur.Type == kwAS {
		p.advance() // consume AS
		switch p.cur.Type {
		case kwCHAR, kwCHARACTER:
			fc.WeightAs = "CHAR"
		case kwBINARY:
			fc.WeightAs = "BINARY"
		default:
			return nil, &ParseError{Message: "expected CHAR or BINARY", Position: p.cur.Loc}
		}
		p.advance() // consume CHAR/CHARACTER/BINARY
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		if p.cur.Type != tokICONST {
			return nil, p.syntaxErrorAtCur()
		}
		if p.cur.Ival < 1 {
			// MariaDB 11.8 requires N >= 1: WEIGHT_STRING('x' AS CHAR(0)) is a
			// 1064 syntax error. Measured on mariadb:11.8.8.
			return nil, &ParseError{Message: "WEIGHT_STRING AS length must be at least 1", Position: p.cur.Loc}
		}
		lenTok := p.advance()
		fc.WeightAsLen = uint64(lenTok.Ival)
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		asChar = fc.WeightAs == "CHAR"
	}

	// opt_ws_levels follows the bare argument and AS CHAR(n), not AS BINARY(n).
	if p.cur.Type == kwLEVEL && (fc.WeightAs == "" || asChar) {
		levels, err := p.parseWeightStringLevels()
		if err != nil {
			return nil, err
		}
		fc.WeightLevels = levels
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return p.finishFuncCall(fc, true)
}

// parseWeightStringLevels reads WEIGHT_STRING's LEVEL clause, p.cur at LEVEL, and
// returns it as written after LEVEL, its words in upper case: a list of levels,
// each with ASC or DESC and REVERSE, or a range of two.
//
// Ref: opt_ws_levels, ws_level_list_or_range, ws_level_list_item,
// ws_level_range and ws_level_flags in MariaDB 11.8 sql/sql_yacc.yy. A level is
// real_ulong_num, an integer or a 0x number.
func (p *Parser) parseWeightStringLevels() (string, error) {
	p.advance() // consume LEVEL
	var sb strings.Builder
	first, err := p.parseWeightStringLevelNumber()
	if err != nil {
		return "", err
	}
	sb.WriteString(first)
	if p.cur.Type == '-' {
		p.advance()
		last, err := p.parseWeightStringLevelNumber()
		if err != nil {
			return "", err
		}
		sb.WriteString(" - " + last)
		return sb.String(), nil
	}
	for {
		switch p.cur.Type {
		case kwASC, kwDESC:
			sb.WriteString(" " + strings.ToUpper(p.advance().Str))
			if p.cur.Type == kwREVERSE {
				p.advance()
				sb.WriteString(" REVERSE")
			}
		case kwREVERSE:
			p.advance()
			sb.WriteString(" REVERSE")
		}
		if p.cur.Type != ',' {
			return sb.String(), nil
		}
		p.advance() // consume ','
		next, err := p.parseWeightStringLevelNumber()
		if err != nil {
			return "", err
		}
		sb.WriteString(", " + next)
	}
}

// parseWeightStringLevelNumber reads ws_level_number, which is real_ulong_num.
func (p *Parser) parseWeightStringLevelNumber() (string, error) {
	if p.cur.Type != tokICONST && !p.atHexNum() {
		return "", p.syntaxErrorAtCur()
	}
	tok := p.advance()
	return p.inputText(tok.Loc, tok.End), nil
}

// atHexNum reports whether p.cur is HEX_NUM, a 0x number, and not x'..'.
func (p *Parser) atHexNum() bool {
	return p.cur.Type == tokXCONST && strings.HasPrefix(strings.ToLower(p.inputText(p.cur.Loc, p.cur.End)), "0x")
}

// finishFuncCall reads the optional OVER clause of a builtin call and closes
// the call's Loc. A quoted or schema-qualified name is a stored function and
// takes no window, which is what builtin says.
func (p *Parser) finishFuncCall(fc *nodes.FuncCallExpr, builtin bool) (nodes.ExprNode, error) {
	// OVER clause for window functions
	//
	// Ref: https://dev.mysql.com/doc/refman/8.0/en/window-functions-usage.html
	//
	//   over_clause:
	//       {OVER (window_spec) | OVER window_name}
	//
	//   window_spec:
	//       [window_name] [partition_clause] [order_clause] [frame_clause]
	//
	//   partition_clause:
	//       PARTITION BY expr [, expr] ...
	//
	//   order_clause:
	//       ORDER BY expr [ASC|DESC] [, expr [ASC|DESC]] ...
	//
	//   frame_clause:
	//       frame_units frame_extent
	//
	//   frame_units:
	//       {ROWS | RANGE | GROUPS}
	//
	//   frame_extent:
	//       {frame_start | frame_between}
	//
	//   frame_between:
	//       BETWEEN frame_start AND frame_end
	//
	//   frame_start, frame_end: {
	//       CURRENT ROW
	//     | UNBOUNDED PRECEDING
	//     | UNBOUNDED FOLLOWING
	//     | expr PRECEDING
	//     | expr FOLLOWING
	//   }
	// A function the grammar spells with its own keyword takes the argument
	// counts its productions list (keywordFuncArity). LAST_VALUE with OVER is
	// the window function, whose count windowFuncArity holds.
	if builtin && !fc.SpacedParen && !(fc.Name == "LAST_VALUE" && p.cur.Type == kwOVER) {
		if bounds, ok := keywordFuncArity[fc.Name]; ok {
			if len(fc.Args) < bounds[0] || (bounds[1] >= 0 && len(fc.Args) > bounds[1]) {
				return nil, p.syntaxErrorAtCur()
			}
		}
	}
	// A dedicated window function takes a fixed argument count in its
	// WindowFuncCall arm (MariaDB window_func grammar), so a call outside those
	// bounds is a 1064 before OVER is even reached: NTILE(), NTILE(a, b),
	// LEAD() and FIRST_VALUE() are all rejected on mariadb:11.8.8, with or
	// without OVER, since MariaDB has no scalar function of those names. The one
	// exception is LAST_VALUE, which MariaDB also exposes as a variadic scalar
	// function (`LAST_VALUE(expr,...)` returns its last argument), so its window
	// arity binds only in window position: `SELECT LAST_VALUE(1, 2)` is the
	// valid scalar form, while `LAST_VALUE(1, 2) OVER (...)` is a 1064.
	//
	// Each of them but LAST_VALUE is a window_func only, which window_func_expr
	// reads with its OVER, so the call without one is a 1064 too: `SELECT
	// ROW_NUMBER()` and `DO LEAD(a)`.
	if builtin {
		if bounds, ok := windowFuncArity[fc.Name]; ok {
			if fc.Name != "LAST_VALUE" || p.cur.Type == kwOVER {
				if len(fc.Args) < bounds[0] || len(fc.Args) > bounds[1] {
					return nil, p.syntaxErrorAtCur()
				}
			}
			if fc.Name != "LAST_VALUE" && p.cur.Type != kwOVER {
				return nil, p.syntaxErrorAtCur()
			}
		}
	}
	// OVER is grammatical only on a dedicated window function or an aggregate
	// (overEligible). On any other builtin, including INTERVAL, or a
	// stored/quoted call (builtin is false), OVER is a 1064: mariadb:11.8.8
	// rejects `abs(c1) over ()`, `interval(c1) over ()` and
	// `` `sum`(a) over () ``.
	if p.cur.Type == kwOVER {
		if !builtin || !overEligible(fc.Name) {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		wd, err := p.parseOverClause()
		if err != nil {
			return nil, err
		}
		fc.Over = wd
	}

	fc.Loc.End = p.prev.End
	if builtin {
		if err := p.refuseStoredExprArgCount(fc, false); err != nil {
			return nil, err
		}
	}
	return fc, nil
}

// keywordFuncArity is the inclusive [min, max] argument count (-1: no max) of
// each function whose name is a keyword the grammar gives its own productions,
// so no other call of that name parses: `SELECT DATE()` is a 1064. CONTAINS,
// OVERLAPS and WITHIN are keywords function_call_generic hands to the native
// function of that name, which takes two arguments and refuses other counts
// while the statement parses (make_item_func_call_native_or_parse_error).
//
// Ref: function_call_keyword, function_call_keyword_timestamp,
// function_call_conflict and function_call_generic in MariaDB 11.8
// sql/sql_yacc.yy.
var keywordFuncArity = map[string][2]int{
	"DATE": {1, 1}, "DAY": {1, 1}, "HOUR": {1, 1}, "INSERT": {4, 4},
	"LEFT": {2, 2}, "MINUTE": {1, 1}, "MONTH": {1, 1}, "RIGHT": {2, 2},
	"SECOND": {1, 1}, "SESSION_USER": {0, 0}, "TIME": {1, 1}, "TIMESTAMP": {1, 2},
	"USER": {0, 0}, "YEAR": {1, 1},
	"ASCII": {1, 1}, "CHARSET": {1, 1}, "IF": {3, 3}, "LAST_VALUE": {1, -1},
	"MOD": {2, 2}, "PASSWORD": {1, 1}, "REPEAT": {2, 2}, "REPLACE": {3, 3},
	"TRUNCATE": {2, 2},
	"CONTAINS": {2, 2}, "OVERLAPS": {2, 2}, "WITHIN": {2, 2},
}

// windowFuncArity is the inclusive [min, max] argument count each dedicated
// window function takes in its window_func arm (MariaDB grammar): the rank
// family takes none, NTILE/FIRST_VALUE/LAST_VALUE one, NTH_VALUE two, and
// LEAD/LAG one to three (expr opt_lead_lag_info). mariadb:11.8.8 answers 1064
// for a call outside these bounds, e.g. NTILE(), NTILE(a, b), LEAD() and
// FIRST_VALUE(). MEDIAN has no fixed arm here: it reads its own grammar and is
// gated only by overEligible, not an arity bound.
var windowFuncArity = map[string][2]int{
	"ROW_NUMBER":   {0, 0},
	"RANK":         {0, 0},
	"DENSE_RANK":   {0, 0},
	"CUME_DIST":    {0, 0},
	"PERCENT_RANK": {0, 0},
	"NTILE":        {1, 1},
	"LEAD":         {1, 3},
	"LAG":          {1, 3},
	"FIRST_VALUE":  {1, 1},
	"LAST_VALUE":   {1, 1},
	"NTH_VALUE":    {2, 2},
}

// overEligible reports whether an OVER clause may follow a builtin call. Only
// the dedicated window functions (window_func) and the aggregate functions
// (sum_expr: each ends in opt_windowing_clause) carry a windowing clause.
// MEDIAN, PERCENTILE_CONT and PERCENTILE_DISC read their own window in
// parsePercentileFunc. Any other builtin with OVER — INTERVAL, GROUPING, a
// generic builtin — is a 1064 on mariadb:11.8.8.
func overEligible(name string) bool {
	if _, ok := windowFuncArity[name]; ok {
		return true
	}
	if _, ok := aggArgSpecs[name]; ok {
		return true
	}
	return name == "COUNT"
}

// parseOverClause parses OVER (window_spec) or OVER window_name.
func (p *Parser) parseOverClause() (*nodes.WindowDef, error) {
	start := p.pos()

	// OVER window_name (identifier reference)
	if p.cur.Type != '(' {
		name, _, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}
		return &nodes.WindowDef{
			Loc:     nodes.Loc{Start: start, End: p.prev.End},
			RefName: name,
			BareRef: true,
		}, nil
	}

	// OVER (window_spec)
	p.advance() // consume '('

	// Completion: inside OVER (, offer PARTITION BY, ORDER BY, and frame keywords.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwPARTITION)
		p.addTokenCandidate(kwORDER)
		p.addTokenCandidate(kwROWS)
		p.addTokenCandidate(kwRANGE)
		p.addTokenCandidate(kwGROUPS)
		return nil, &ParseError{Message: "collecting"}
	}

	wd := &nodes.WindowDef{Loc: nodes.Loc{Start: start}}

	// Optional window_name reference
	if p.isIdentToken() && p.cur.Type != kwPARTITION && p.cur.Type != kwORDER &&
		p.cur.Type != kwROWS && p.cur.Type != kwRANGE && p.cur.Type != kwGROUPS {
		var err error
		wd.RefName, _, err = p.parseIdentifier()
		if err != nil {
			return nil, err
		}
	}

	// PARTITION BY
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

	// ORDER BY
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

	// frame_clause: {ROWS | RANGE | GROUPS} frame_extent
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
	return wd, nil
}

// parseFrameClause parses a window frame clause.
func (p *Parser) parseFrameClause() (*nodes.WindowFrame, error) {
	start := p.pos()
	frame := &nodes.WindowFrame{Loc: nodes.Loc{Start: start}}

	switch p.cur.Type {
	case kwROWS:
		frame.Type = nodes.FrameRows
	case kwRANGE:
		frame.Type = nodes.FrameRange
	case kwGROUPS:
		frame.Type = nodes.FrameGroups
	}
	p.advance()

	// Completion: after ROWS/RANGE/GROUPS, offer frame extent keywords.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwBETWEEN)
		p.addTokenCandidate(kwUNBOUNDED)
		p.addTokenCandidate(kwCURRENT)
		return nil, &ParseError{Message: "collecting"}
	}

	// frame_extent: frame_start | BETWEEN frame_bound AND frame_bound. A lone
	// bound is a window_frame_start, which never FOLLOWING.
	if _, ok := p.match(kwBETWEEN); ok {
		startBound, err := p.parseFrameBound(false)
		if err != nil {
			return nil, err
		}
		frame.Start = startBound
		if _, err := p.expect(kwAND); err != nil {
			return nil, err
		}
		endBound, err := p.parseFrameBound(false)
		if err != nil {
			return nil, err
		}
		frame.End = endBound
	} else {
		startBound, err := p.parseFrameBound(true)
		if err != nil {
			return nil, err
		}
		frame.Start = startBound
	}

	// opt_window_frame_exclusion.
	if _, ok := p.match(kwEXCLUDE); ok {
		switch p.cur.Type {
		case kwCURRENT:
			p.advance()
			if _, err := p.expect(kwROW); err != nil {
				return nil, err
			}
			frame.Exclude = "CURRENT ROW"
		case kwGROUP:
			p.advance()
			frame.Exclude = "GROUP"
		case kwTIES:
			p.advance()
			frame.Exclude = "TIES"
		case kwNO:
			p.advance()
			if _, err := p.expect(kwOTHERS); err != nil {
				return nil, err
			}
			frame.Exclude = "NO OTHERS"
		default:
			return nil, p.syntaxErrorAtCur()
		}
	}

	frame.Loc.End = p.prev.End
	return frame, nil
}

// parseFrameBound parses a window frame bound: window_frame_start, or with
// between window_frame_bound, which may also be FOLLOWING.
//
// Ref: window_frame_start and window_frame_bound in MariaDB 11.8 sql/sql_yacc.yy: UNBOUNDED, CURRENT ROW or a literal, and
// PRECEDING, or with BETWEEN FOLLOWING.
func (p *Parser) parseFrameBound(single bool) (*nodes.WindowFrameBound, error) {
	start := p.pos()
	at := p.cur
	bound := &nodes.WindowFrameBound{Loc: nodes.Loc{Start: start}}

	if p.cur.Type == kwCURRENT {
		p.advance()
		if _, err := p.expect(kwROW); err != nil {
			return nil, err
		}
		bound.Type = nodes.BoundCurrentRow
		bound.Loc.End = p.prev.End
		return bound, nil
	}
	if p.cur.Type == kwUNBOUNDED {
		p.advance()
	} else {
		// literal: `1 + 1 PRECEDING`, `a PRECEDING` and `? PRECEDING` are
		// 1064s.
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		switch expr.(type) {
		case *nodes.IntLit, *nodes.FloatLit, *nodes.StringLit, *nodes.BoolLit,
			*nodes.NullLit, *nodes.HexLit, *nodes.BitLit, *nodes.TemporalLit:
		default:
			return nil, p.syntaxErrorAtTok(at)
		}
		bound.Offset = expr
	}
	following := false
	if _, ok := p.match(kwPRECEDING); ok {
		following = false
	} else if _, ok := p.match(kwFOLLOWING); ok && !single {
		following = true
	} else {
		return nil, p.syntaxErrorAtCur()
	}
	switch {
	case bound.Offset == nil && following:
		bound.Type = nodes.BoundUnboundedFollowing
	case bound.Offset == nil:
		bound.Type = nodes.BoundUnboundedPreceding
	case following:
		bound.Type = nodes.BoundFollowing
	default:
		bound.Type = nodes.BoundPreceding
	}

	bound.Loc.End = p.prev.End
	return bound, nil
}

// parseTrimFunc parses TRIM's argument list, after the '('. A direction is
// carried in the name (TRIM_LEADING, TRIM_TRAILING, TRIM_BOTH) and Args are
// [remstr, str], or [str] when no remstr is written, which trims spaces.
//
// Ref: trim_operands_regular and trim_operands_special in MariaDB 11.8
// sql/sql_yacc.yy:
//
//	expr | LEADING expr FROM expr | LEADING FROM expr | expr FROM expr | ...
//
// A direction always takes FROM: mariadb:11.8.8 answers 1064 for TRIM(LEADING 'x').
func (p *Parser) parseTrimFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	direction := false
	switch p.cur.Type {
	case kwLEADING, kwTRAILING, kwBOTH:
		fc.Name = "TRIM_" + strings.ToUpper(p.cur.Str)
		p.advance()
		direction = true
		if p.cur.Type == kwFROM {
			// TRIM(LEADING FROM str)
			p.advance()
			str, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if str == nil {
				return nil, p.syntaxErrorAtCur()
			}
			fc.Args = []nodes.ExprNode{str}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			fc.Loc.End = p.prev.End
			return fc, nil
		}
	}

	arg, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if arg == nil {
		return nil, p.syntaxErrorAtCur()
	}

	if p.cur.Type == kwFROM {
		p.advance()
		// remstr FROM str
		str, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if str == nil {
			return nil, p.syntaxErrorAtCur()
		}
		fc.Args = []nodes.ExprNode{arg, str}
	} else if direction {
		return nil, p.syntaxErrorAtCur()
	} else {
		fc.Args = []nodes.ExprNode{arg}
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	fc.Loc.End = p.prev.End
	return fc, nil
}

// parseSubstringFunc parses SUBSTRING(str, pos, len) or SUBSTRING(str FROM pos [FOR len]).
func (p *Parser) parseSubstringFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	arg, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if arg == nil {
		return nil, p.syntaxErrorAtCur()
	}
	fc.Args = append(fc.Args, arg)

	if p.cur.Type == kwFROM {
		p.advance()
		pos, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if pos == nil {
			return nil, p.syntaxErrorAtCur()
		}
		fc.Args = append(fc.Args, pos)

		if p.cur.Type == kwFOR {
			p.advance()
			length, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if length == nil {
				return nil, p.syntaxErrorAtCur()
			}
			fc.Args = append(fc.Args, length)
		}
	} else if p.cur.Type == ',' {
		p.advance()
		pos, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if pos == nil {
			return nil, p.syntaxErrorAtCur()
		}
		fc.Args = append(fc.Args, pos)

		if p.cur.Type == ',' {
			p.advance()
			length, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if length == nil {
				return nil, p.syntaxErrorAtCur()
			}
			fc.Args = append(fc.Args, length)
		}
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	fc.Loc.End = p.prev.End
	return fc, nil
}

// parseOrdinaryCallArg parses one argument of an ordinary call: a stored
// function's, or a builtin's under a quoted or qualified name. It is an
// expression, which neither * nor a bare INTERVAL is: MariaDB 11.8.8 answers
// 1064 for `count`(*) and `date_add`(d, INTERVAL 1 DAY), and parses
// `f`(d + INTERVAL 1 DAY).
func (p *Parser) parseOrdinaryCallArg() (nodes.ExprNode, error) {
	if p.cur.Type == '*' {
		return nil, p.syntaxErrorAtCur()
	}
	arg, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if arg == nil {
		return nil, p.syntaxErrorAtCur()
	}
	if isBareInterval(arg) {
		return nil, p.syntaxErrorAtCur()
	}
	return arg, nil
}

// parseQualifiedTrimSubstring parses a schema-qualified TRIM, SUBSTRING or
// SUBSTR whose name is unquoted. MariaDB reads that name as the builtin's
// keyword, and takes the builtin's own argument syntax or an ordinary argument
// list after it (MariaDB 11.8.8):
//
//	test.trim(LEADING 'x' FROM b), test.trim('x' FROM b),
//	test.substring(b FROM 1 FOR 2)            1128, the function is not defined
//	test.trim(b, 'x', 1), test.substring()    1630, no such stored function
//	test.`trim`(LEADING 'x' FROM b)           1064, an ordinary call
//
// The arguments are ordinary ones either way, and the call has no window:
// test.trim(DISTINCT b), test.substring(b FROM INTERVAL 1 DAY) and
// test.trim(b) OVER () are 1064.
func (p *Parser) parseQualifiedTrimSubstring(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	trim := fc.Name == "TRIM"
	if trim {
		switch p.cur.Type {
		case kwLEADING, kwTRAILING, kwBOTH:
			fc.SpecialSyntax = true
			return p.parseTrimFunc(fc)
		}
	}
	if p.cur.Type != ')' {
		arg, err := p.parseOrdinaryCallArg()
		if err != nil {
			return nil, err
		}
		fc.Args = append(fc.Args, arg)
		if p.cur.Type == kwFROM {
			// TRIM(remstr FROM str) or SUBSTRING(str FROM pos [FOR len]).
			fc.SpecialSyntax = true
			p.advance()
			next, err := p.parseOrdinaryCallArg()
			if err != nil {
				return nil, err
			}
			fc.Args = append(fc.Args, next)
			if !trim && p.cur.Type == kwFOR {
				p.advance()
				length, err := p.parseOrdinaryCallArg()
				if err != nil {
					return nil, err
				}
				fc.Args = append(fc.Args, length)
			}
		} else {
			for p.cur.Type == ',' {
				p.advance()
				arg, err := p.parseOrdinaryCallArg()
				if err != nil {
					return nil, err
				}
				fc.Args = append(fc.Args, arg)
			}
		}
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	fc.Loc.End = p.prev.End
	return fc, nil
}

// parseGroupConcatFunc parses GROUP_CONCAT([DISTINCT] expr [, expr ...] [ORDER BY ...] [SEPARATOR str] [LIMIT ...]).
func (p *Parser) parseGroupConcatFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	// Parse arguments. The grammar takes an expr_list, so group_concat() is a
	// syntax error (mariadb:11.8.8: 1064).
	for {
		arg, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if arg == nil {
			return nil, p.syntaxErrorAtCur()
		}
		fc.Args = append(fc.Args, arg)

		if p.cur.Type == ',' {
			// Peek to see if next is ORDER or SEPARATOR — if so, don't consume comma
			next := p.peekNext()
			if next.Type == kwORDER || next.Type == kwSEPARATOR {
				break
			}
			p.advance()
		} else {
			break
		}
	}

	// ORDER BY
	if p.cur.Type == kwORDER {
		p.advance()
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		orderBy, err := p.parseOrderByList()
		if err != nil {
			return nil, err
		}
		fc.OrderBy = orderBy
	}

	// SEPARATOR text_string: one string, hex or bit literal, never an
	// expression or adjacent strings, and the hex and bit forms decoded to the
	// bytes they stand for, which is what the server stores.
	//
	// Ref: opt_gconcat_separator in MariaDB 11.8 sql/sql_yacc.yy:11618.
	if p.cur.Type == kwSEPARATOR {
		p.advance()
		start := p.cur.Loc
		sep, err := p.parseFieldTerminator()
		if err != nil {
			return nil, err
		}
		fc.Separator = &nodes.StringLit{Loc: nodes.Loc{Start: start, End: p.prev.End}, Value: sep}
	}

	// LIMIT limit_options: the query's own LIMIT forms, `LIMIT n`, `LIMIT
	// offset, n` and `LIMIT n OFFSET offset`, since MariaDB 10.3.3.
	//
	// Ref: glimit_clause in MariaDB 11.8 sql/sql_yacc.yy:11652;
	// https://mariadb.com/kb/en/group_concat/.
	if _, ok := p.match(kwLIMIT); ok {
		limit, err := p.parseLimitClause()
		if err != nil {
			return nil, err
		}
		fc.Limit = limit
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	// The production ends in an optional windowing clause, so the call takes a
	// window: mariadb:11.8.8 parses `group_concat(c1) over ()` and answers 1235, the
	// unsupported-feature error, after it.
	return p.finishFuncCall(fc, true)
}

// parseParenExpr parses a parenthesized expression or subquery.
func (p *Parser) parseParenExpr() (nodes.ExprNode, error) {
	start := p.pos()
	// Check for subquery: `(SELECT ...)`, `((SELECT 1) UNION (SELECT 2))`, but
	// not an expression that begins with one, `((SELECT 1) + 0)` (see
	// parenOpensQuery).
	query := p.parenOpensQuery()
	p.advance() // consume '('

	if query {
		sub, err := p.parseSubqueryExpr()
		if err != nil {
			return nil, err
		}
		if _, errP := p.expect(')'); errP != nil {
			return nil, errP
		}
		sub.Loc.Start = start
		sub.Loc.End = p.prev.End
		return sub, nil
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, p.syntaxErrorAtCur()
	}

	// A comma after the first expression makes this a row constructor:
	// `(expr, expr, ...)` with >= 2 elements (e.g. `(a, b) IN ((1, 2))`,
	// keyset `(a, b) > (?, ?)`). A single `(expr)` stays a ParenExpr; empty
	// parens and a trailing comma remain syntax errors, matching MariaDB.
	if p.cur.Type == ',' {
		if err := checkRowItem(expr, start+1); err != nil {
			return nil, err
		}
		row := &nodes.RowExpr{Loc: nodes.Loc{Start: start}, Items: []nodes.ExprNode{expr}}
		for p.cur.Type == ',' {
			p.advance() // consume ','
			item, err := p.parseRowItem()
			if err != nil {
				return nil, err
			}
			row.Items = append(row.Items, item)
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		row.Loc.End = p.prev.End
		return row, nil
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	return &nodes.ParenExpr{
		Loc:  nodes.Loc{Start: start, End: p.prev.End},
		Expr: expr,
	}, nil
}

// parseCastExpr parses CAST(expr AS type).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/cast-functions.html
//
//	CAST(expr AS data_type)
func (p *Parser) parseCastExpr() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume CAST

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, p.syntaxErrorAtCur()
	}

	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}

	dt, err := p.parseCastDataType()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	return &nodes.CastExpr{
		Loc:      nodes.Loc{Start: start, End: p.prev.End},
		Expr:     expr,
		TypeName: dt,
	}, nil
}

// parseExtractExpr parses EXTRACT(unit FROM expr).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/date-and-time-functions.html#function_extract
//
//	EXTRACT(unit FROM expr)
func (p *Parser) parseExtractExpr() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume EXTRACT

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Parse the unit keyword. EXTRACT takes the full interval-unit set,
	// compound units (DAY_HOUR, YEAR_MONTH, ...) included. Those are reserved
	// keywords, so this reads a keyword token and not an identifier:
	// mariadb:11.8.8 answers 1064 for extract(`day_hour` from ...) and for a
	// unit that is not one, where an identifier would make the unit a column
	// reference and the statement mean something else.
	unit, err := p.parseTimeUnitKeyword(false)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, p.syntaxErrorAtCur()
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	return &nodes.ExtractExpr{
		Loc:  nodes.Loc{Start: start, End: p.prev.End},
		Unit: unit.Keyword,
		Expr: expr,
	}, nil
}

// parseConvertExpr parses CONVERT(expr, type) or CONVERT(expr USING charset).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/cast-functions.html
//
//	CONVERT(expr, type)
//	CONVERT(expr USING transcoding_name)
func (p *Parser) parseConvertExpr() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume CONVERT

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, p.syntaxErrorAtCur()
	}

	conv := &nodes.ConvertExpr{
		Loc:  nodes.Loc{Start: start},
		Expr: expr,
	}

	if p.cur.Type == kwUSING {
		p.advance()
		// Completion: after CONVERT(... USING, offer charset candidates.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("charset")
			return nil, &ParseError{Message: "collecting"}
		}
		// charset_name is ident_or_text | BINARY (MariaDB yy_mariadb.yy): an
		// identifier, a string literal, or the reserved word BINARY, so
		// CONVERT(x USING BINARY) parses on MariaDB 11.8.
		charset, err := p.parseCharsetName()
		if err != nil {
			return nil, err
		}
		conv.Charset = charset
	} else if p.cur.Type == ',' {
		p.advance()
		dt, err := p.parseCastDataType()
		if err != nil {
			return nil, err
		}
		conv.TypeName = dt
	} else {
		// CONVERT(expr) has no one-argument form: every engine answers 1064 for it.
		return nil, p.syntaxErrorAtCur()
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	conv.Loc.End = p.prev.End
	return conv, nil
}

// parseIsExpr parses IS [NOT] NULL / TRUE / FALSE / UNKNOWN.
func (p *Parser) parseIsExpr(left nodes.ExprNode, start int) (nodes.ExprNode, error) {
	p.advance() // consume IS

	// Completion: after IS, offer NULL/NOT/TRUE/FALSE/UNKNOWN.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwNULL)
		p.addTokenCandidate(kwNOT)
		p.addTokenCandidate(kwTRUE)
		p.addTokenCandidate(kwFALSE)
		return nil, &ParseError{Message: "collecting"}
	}

	not := false
	if _, ok := p.match(kwNOT); ok {
		not = true
	}

	is := &nodes.IsExpr{
		Loc:  nodes.Loc{Start: start},
		Not:  not,
		Expr: left,
	}

	switch p.cur.Type {
	case kwNULL:
		is.Test = nodes.IsNull
		p.advance()
	case kwTRUE:
		is.Test = nodes.IsTrue
		p.advance()
	case kwFALSE:
		is.Test = nodes.IsFalse
		p.advance()
	default:
		// IS [NOT] UNKNOWN — check for identifier "unknown"
		if p.cur.Type == kwUNKNOWN {
			is.Test = nodes.IsUnknown
			p.advance()
		} else if p.cur.Type == tokEOF {
			return nil, p.syntaxErrorAtCur()
		} else {
			return nil, &ParseError{
				Message:  "expected NULL, TRUE, FALSE, or UNKNOWN after IS",
				Position: p.cur.Loc,
			}
		}
	}

	is.Loc.End = p.prev.End
	return is, nil
}

// parseBetweenExpr parses [NOT] BETWEEN low AND high.
func (p *Parser) parseBetweenExpr(left nodes.ExprNode, start int) (nodes.ExprNode, error) {
	not := false
	if _, ok := p.match(kwNOT); ok {
		not = true
	}
	p.advance() // consume BETWEEN

	// Each side is read above AND, which is what keeps this AND the separator.
	low, err := p.parseExprPrec(precPredicate)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(kwAND); err != nil {
		return nil, err
	}

	high, err := p.parseExprPrec(precPredicate)
	if err != nil {
		return nil, err
	}

	return &nodes.BetweenExpr{
		Loc:  nodes.Loc{Start: start, End: p.prev.End},
		Not:  not,
		Expr: left,
		Low:  low,
		High: high,
	}, nil
}

// parseInExpr parses [NOT] IN (value_list) or [NOT] IN (subquery).
func (p *Parser) parseInExpr(left nodes.ExprNode, start int) (nodes.ExprNode, error) {
	not := false
	if _, ok := p.match(kwNOT); ok {
		not = true
	}
	p.advance() // consume IN

	// Check for subquery: `IN (SELECT ...)`, `IN ((SELECT 1) UNION (SELECT
	// 2))`, but not a value list that begins with one, `IN ((SELECT 1) + 0,
	// 2)` (see parenOpensQuery).
	query := p.parenOpensQuery()
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	inExpr := &nodes.InExpr{
		Loc:  nodes.Loc{Start: start},
		Not:  not,
		Expr: left,
	}

	if query {
		subStart := p.pos()
		sub, err := p.parseSubqueryExpr()
		if err != nil {
			return nil, err
		}
		if err := refuseLimitedSubquery(sub.Select, subStart); err != nil {
			return nil, err
		}
		if _, errP := p.expect(')'); errP != nil {
			return nil, errP
		}
		inExpr.Select = sub.Select
		inExpr.Loc.End = p.prev.End
		return inExpr, nil
	}

	// Value list
	for {
		val, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if val == nil {
			return nil, p.syntaxErrorAtCur()
		}
		inExpr.List = append(inExpr.List, val)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	inExpr.Loc.End = p.prev.End
	return inExpr, nil
}

// parsePredicateRHS reads the right side of LIKE, REGEXP and SOUNDS LIKE: a
// bit_expr, plus any NOT predicate after it. NOT outranks those three in
// MariaDB's precedence declarations where IN, LIKE and REGEXP themselves do not,
// so bison shifts at `a LIKE b . NOT REGEXP c` and that is `a LIKE (b NOT REGEXP
// c)`, while `a LIKE b REGEXP c` reduces first and is `(a LIKE b) REGEXP c`. The
// expression sweep in operator_sweep_oracle_test.go holds this to mariadb:11.8.8.
func (p *Parser) parsePredicateRHS() (nodes.ExprNode, error) {
	// `1 LIKE 1 NOT LIKE 1 NOT LIKE ...` recurses here once per term, and the
	// parseExprPrec below has returned before each step, so it counts nothing.
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()

	start := p.pos()
	right, err := p.parseExprPrec(precBitOr)
	if err != nil {
		return nil, err
	}
	for right != nil && p.cur.Type == kwNOT {
		switch p.peekNext().Type {
		case kwIN:
			right, err = p.parseInExpr(right, start)
		case kwBETWEEN:
			right, err = p.parseBetweenExpr(right, start)
		case kwLIKE:
			right, err = p.parseLikeExpr(right, start)
		case kwREGEXP, kwRLIKE:
			right, err = p.parseRegexpExpr(right, start)
		default:
			return right, nil
		}
		if err != nil {
			return nil, err
		}
	}
	return right, nil
}

// parseLikeExpr parses [NOT] LIKE pattern [ESCAPE escape_char].
func (p *Parser) parseLikeExpr(left nodes.ExprNode, start int) (nodes.ExprNode, error) {
	not := false
	if _, ok := p.match(kwNOT); ok {
		not = true
	}
	p.advance() // consume LIKE

	pattern, err := p.parsePredicateRHS()
	if err != nil {
		return nil, err
	}

	like := &nodes.LikeExpr{
		Loc:     nodes.Loc{Start: start},
		Not:     not,
		Expr:    left,
		Pattern: pattern,
	}

	if _, ok := p.match(kwESCAPE); ok {
		esc, err := p.parseExprPrec(precBitOr)
		if err != nil {
			return nil, err
		}
		like.Escape = esc
	}

	like.Loc.End = p.prev.End
	return like, nil
}

// parseRegexpExpr parses [NOT] REGEXP pattern.
func (p *Parser) parseRegexpExpr(left nodes.ExprNode, start int) (nodes.ExprNode, error) {
	not := false
	if _, ok := p.match(kwNOT); ok {
		not = true
	}
	p.advance() // consume REGEXP or RLIKE

	pattern, err := p.parsePredicateRHS()
	if err != nil {
		return nil, err
	}

	// Represent as BinaryExpr with BinOpRegexp
	expr := &nodes.BinaryExpr{
		Loc:   nodes.Loc{Start: start, End: p.prev.End},
		Op:    nodes.BinOpRegexp,
		Left:  left,
		Right: pattern,
	}

	if not {
		return &nodes.UnaryExpr{
			Loc:     nodes.Loc{Start: start, End: p.prev.End},
			Op:      nodes.UnaryNot,
			Operand: expr,
		}, nil
	}

	return expr, nil
}

// parseCaseExpr parses a CASE expression.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/flow-control-functions.html#operator_case
//
//	CASE [operand]
//	    WHEN condition THEN result
//	    [WHEN condition THEN result ...]
//	    [ELSE result]
//	END
func (p *Parser) parseCaseExpr() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume CASE

	ce := &nodes.CaseExpr{Loc: nodes.Loc{Start: start}}

	// Simple CASE: CASE operand WHEN ...
	if p.cur.Type != kwWHEN {
		operand, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if operand == nil {
			return nil, p.syntaxErrorAtCur()
		}
		ce.Operand = operand
	}

	// WHEN clauses
	for p.cur.Type == kwWHEN {
		whenStart := p.pos()
		p.advance() // consume WHEN
		cond, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if cond == nil {
			return nil, p.syntaxErrorAtCur()
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return nil, err
		}
		result, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if result == nil {
			return nil, p.syntaxErrorAtCur()
		}
		ce.Whens = append(ce.Whens, &nodes.CaseWhen{
			Loc:    nodes.Loc{Start: whenStart, End: p.prev.End},
			Cond:   cond,
			Result: result,
		})
	}

	// ELSE
	if _, ok := p.match(kwELSE); ok {
		def, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if def == nil {
			return nil, p.syntaxErrorAtCur()
		}
		ce.Default = def
	}

	if _, err := p.expect(kwEND); err != nil {
		return nil, err
	}

	ce.Loc.End = p.prev.End
	return ce, nil
}

// parseExistsExpr parses EXISTS (subquery).
func (p *Parser) parseExistsExpr() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume EXISTS

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Completion: after EXISTS (, offer SELECT keyword.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwSELECT)
		return nil, &ParseError{Message: "collecting"}
	}

	if !p.isQueryExpressionStart() {
		return nil, p.syntaxErrorAtCur()
	}
	sub, err := p.parseSubqueryExpr()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	return &nodes.ExistsExpr{
		Loc:    nodes.Loc{Start: start, End: p.prev.End},
		Select: sub.Select,
	}, nil
}

// parseIntervalExpr parses INTERVAL value unit.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/expressions.html#temporal-intervals
//
//	INTERVAL expr unit
//
// The value is a full expression (bit_expr in MySQL yacc), so arithmetic like
// `INTERVAL DAY(d) - 1 DAY` and `INTERVAL @n + 1 HOUR` is valid. Unit
// keywords (DAY, HOUR, ...) are not infix operators, so Pratt parsing halts
// naturally before the unit.
func (p *Parser) parseIntervalExpr() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume INTERVAL

	// INTERVAL(expr, expr, ...) is a function, not the interval literal. The
	// grammar has both `INTERVAL_SYM '(' expr ',' expr_list ')'` and
	// `INTERVAL_SYM expr interval`, whose value may be parenthesized, so the
	// comma tells them apart: mariadb:11.8.8 parses `select a + interval (1) day from t`
	// as the literal and answers 1064 for `select interval(1) day`.
	if p.cur.Type == '(' && p.parenGroupHasComma() {
		return p.parseFuncCall(start, "", "INTERVAL")
	}

	val, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	// Parse unit: DAY, HOUR, MINUTE, SECOND, MONTH, YEAR, etc.
	// Use parseKeywordOrIdent because compound interval units (DAY_HOUR, etc.)
	// are registered as reserved keywords. SQL_TSI_ synonyms fold to their
	// canonical unit, matching the engine's stored form.
	unit, _, err := p.parseKeywordOrIdent()
	if err != nil {
		return nil, err
	}

	upper := normalizeTimeUnit(unit)
	if !isValidIntervalUnit(upper) {
		return nil, &ParseError{
			Position: p.pos(),
			Message:  "invalid INTERVAL unit: " + unit,
		}
	}

	return &nodes.IntervalExpr{
		Loc:   nodes.Loc{Start: start, End: p.prev.End},
		Value: val,
		Unit:  upper,
	}, nil
}

// validIntervalUnits is the set of valid MySQL INTERVAL unit keywords.
var validIntervalUnits = map[string]bool{
	"MICROSECOND":        true,
	"SECOND":             true,
	"MINUTE":             true,
	"HOUR":               true,
	"DAY":                true,
	"WEEK":               true,
	"MONTH":              true,
	"QUARTER":            true,
	"YEAR":               true,
	"SECOND_MICROSECOND": true,
	"MINUTE_MICROSECOND": true,
	"MINUTE_SECOND":      true,
	"HOUR_MICROSECOND":   true,
	"HOUR_SECOND":        true,
	"HOUR_MINUTE":        true,
	"DAY_MICROSECOND":    true,
	"DAY_SECOND":         true,
	"DAY_MINUTE":         true,
	"DAY_HOUR":           true,
	"YEAR_MONTH":         true,
}

// isValidIntervalUnit returns true if unit (already uppercased) is a valid MySQL interval unit.
func isValidIntervalUnit(unit string) bool {
	return validIntervalUnits[unit]
}

// sqlTSIUnits maps the SQL_TSI_-prefixed unit synonyms MySQL's lexer
// registers to their canonical unit. Only these eight exist —
// SQL_TSI_MICROSECOND is not a token and the engine rejects it
// (oracle mariadb 11.8.8: error 1064).
var sqlTSIUnits = map[string]string{
	"SQL_TSI_SECOND":  "SECOND",
	"SQL_TSI_MINUTE":  "MINUTE",
	"SQL_TSI_HOUR":    "HOUR",
	"SQL_TSI_DAY":     "DAY",
	"SQL_TSI_WEEK":    "WEEK",
	"SQL_TSI_MONTH":   "MONTH",
	"SQL_TSI_QUARTER": "QUARTER",
	"SQL_TSI_YEAR":    "YEAR",
}

// normalizeTimeUnit uppercases unit and folds a SQL_TSI_ synonym to its
// canonical name. This mirrors the engine's stored form: SHOW CREATE VIEW
// renders timestampdiff(sql_tsi_second,...) as timestampdiff(SECOND,...)
// (oracle mariadb 11.8.8).
func normalizeTimeUnit(unit string) string {
	u := strings.ToUpper(unit)
	if canon, ok := sqlTSIUnits[u]; ok {
		return canon
	}
	return u
}

// simpleTimeUnits is the unit set TIMESTAMPDIFF/TIMESTAMPADD accept
// (interval_time_stamp in sql_yacc.yy): the nine simple units only.
// Compound units are a syntax error there (oracle mariadb 11.8.8:
// TIMESTAMPDIFF(DAY_HOUR,...) → 1064).
var simpleTimeUnits = map[string]bool{
	"MICROSECOND": true,
	"SECOND":      true,
	"MINUTE":      true,
	"HOUR":        true,
	"DAY":         true,
	"WEEK":        true,
	"MONTH":       true,
	"QUARTER":     true,
	"YEAR":        true,
}

// parseTimeUnitKeyword parses a bare temporal-unit keyword and returns it as
// a normalized KeywordArg. The engine lexes the unit as a keyword token —
// quoted identifiers and string literals are syntax errors in this position
// (oracle mariadb 11.8.8) — so only keyword tokens are accepted; all valid
// units are registered keywords. simpleOnly restricts to the
// TIMESTAMPDIFF/TIMESTAMPADD set; otherwise the full interval-unit set
// (including compound units) is allowed.
func (p *Parser) parseTimeUnitKeyword(simpleOnly bool) (*nodes.KeywordArg, error) {
	if p.cur.Type < 700 {
		return nil, &ParseError{Message: "expected time unit keyword", Position: p.cur.Loc}
	}
	tok := p.advance()
	unit := normalizeTimeUnit(tok.Str)
	valid := isValidIntervalUnit(unit)
	if simpleOnly {
		valid = simpleTimeUnits[unit]
	}
	if !valid {
		return nil, &ParseError{Message: "invalid time unit: " + tok.Str, Position: tok.Loc}
	}
	return &nodes.KeywordArg{
		Loc:     nodes.Loc{Start: tok.Loc, End: p.prev.End},
		Keyword: unit,
	}, nil
}

// parseTimestampFunc parses TIMESTAMPDIFF(unit, expr, expr) and
// TIMESTAMPADD(unit, expr, expr) — the unit is a bare keyword argument.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/date-and-time-functions.html#function_timestampdiff
func (p *Parser) parseTimestampFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	// Completion parity with the generic argument path.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		p.addRuleCandidate("func_name")
		return nil, &ParseError{Message: "collecting"}
	}
	unit, err := p.parseTimeUnitKeyword(true)
	if err != nil {
		return nil, err
	}
	fc.Args = append(fc.Args, unit)
	for range 2 {
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		arg, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if arg == nil {
			return nil, p.syntaxErrorAtCur()
		}
		fc.Args = append(fc.Args, arg)
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	fc.Loc.End = p.prev.End
	return fc, nil
}

// parseGetFormatFunc parses GET_FORMAT({DATE|TIME|DATETIME|TIMESTAMP}, expr).
// The first argument is a bare keyword; TIMESTAMP is a synonym the engine
// stores as DATETIME, and anything else — including YEAR and string
// literals — is a syntax error (oracle mariadb 11.8.8).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/date-and-time-functions.html#function_get-format
func (p *Parser) parseGetFormatFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	// Completion parity with the generic argument path.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		p.addRuleCandidate("func_name")
		return nil, &ParseError{Message: "collecting"}
	}
	if p.cur.Type < 700 {
		return nil, &ParseError{Message: "expected DATE, TIME, DATETIME, or TIMESTAMP", Position: p.cur.Loc}
	}
	tok := p.advance()
	kind := strings.ToUpper(tok.Str)
	switch kind {
	case "DATE", "TIME", "DATETIME":
	case "TIMESTAMP":
		kind = "DATETIME"
	default:
		return nil, &ParseError{Message: "invalid GET_FORMAT type: " + tok.Str, Position: tok.Loc}
	}
	fc.Args = append(fc.Args, &nodes.KeywordArg{
		Loc:     nodes.Loc{Start: tok.Loc, End: p.prev.End},
		Keyword: kind,
	})
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	arg, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if arg == nil {
		return nil, p.syntaxErrorAtCur()
	}
	fc.Args = append(fc.Args, arg)
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	fc.Loc.End = p.prev.End
	return fc, nil
}

// parseMatchExpr parses MATCH (col_list) AGAINST (expr [modifier]).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/fulltext-search.html
//
//	MATCH (col1 [, col2, ...]) AGAINST (expr [search_modifier])
//
//	search_modifier:
//	  {
//	       IN NATURAL LANGUAGE MODE
//	     | IN NATURAL LANGUAGE MODE WITH QUERY EXPANSION
//	     | IN BOOLEAN MODE
//	     | WITH QUERY EXPANSION
//	  }
func (p *Parser) parseMatchExpr() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume MATCH

	// ident_list_arg: the column list, in parentheses or not.
	//
	// Ref: simple_expr's `MATCH ident_list_arg AGAINST` and ident_list_arg in
	// MariaDB 11.8 sql/sql_yacc.yy.
	_, parenthesized := p.match('(')

	me := &nodes.MatchExpr{Loc: nodes.Loc{Start: start}}

	// Column list
	for {
		ref, err := p.parseColumnRef()
		if err != nil {
			return nil, err
		}
		me.Columns = append(me.Columns, ref)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	if parenthesized {
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(kwAGAINST); err != nil {
		return nil, err
	}

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	// Parse against expression with high enough precedence to avoid consuming
	// IN (which is precComparison) as part of the expression — IN here starts
	// the search modifier, not an IN-list comparison.
	against, err := p.parseExprPrec(precBitOr)
	if err != nil {
		return nil, err
	}
	me.Against = against

	// Search modifier
	if p.cur.Type == kwIN {
		p.advance()
		if p.cur.Type == kwNATURAL {
			// IN NATURAL LANGUAGE MODE [WITH QUERY EXPANSION]
			p.advance() // consume NATURAL
			if _, err := p.expect(kwLANGUAGE); err != nil {
				return nil, err
			}
			if _, err := p.expect(kwMODE); err != nil {
				return nil, err
			}
			// Check for optional WITH QUERY EXPANSION
			if p.cur.Type == kwWITH && p.peekNext().Type == kwQUERY {
				p.advance() // consume WITH
				p.advance() // consume QUERY
				if _, err := p.expect(kwEXPANSION); err != nil {
					return nil, err
				}
				me.Modifier = "IN NATURAL LANGUAGE MODE WITH QUERY EXPANSION"
			} else {
				me.Modifier = "IN NATURAL LANGUAGE MODE"
			}
		} else {
			// IN BOOLEAN MODE
			if _, err := p.expect(kwBOOLEAN); err != nil {
				return nil, err
			}
			if _, err := p.expect(kwMODE); err != nil {
				return nil, err
			}
			me.Modifier = "IN BOOLEAN MODE"
		}
	} else if p.cur.Type == kwWITH && p.peekNext().Type == kwQUERY {
		// WITH QUERY EXPANSION
		p.advance() // consume WITH
		p.advance() // consume QUERY
		if _, err := p.expect(kwEXPANSION); err != nil {
			return nil, err
		}
		me.Modifier = "WITH QUERY EXPANSION"
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	me.Loc.End = p.prev.End
	return me, nil
}

// parseSoundsLikeExpr parses expr SOUNDS LIKE expr.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/string-comparison-functions.html
//
//	expr1 SOUNDS LIKE expr2
//
// This is equivalent to SOUNDEX(expr1) = SOUNDEX(expr2).
func (p *Parser) parseSoundsLikeExpr(left nodes.ExprNode, start int) (nodes.ExprNode, error) {
	p.advance() // consume SOUNDS

	if _, err := p.expect(kwLIKE); err != nil {
		return nil, err
	}

	right, err := p.parsePredicateRHS()
	if err != nil {
		return nil, err
	}

	return &nodes.BinaryExpr{
		Loc:   nodes.Loc{Start: start, End: p.prev.End},
		Op:    nodes.BinOpSoundsLike,
		Left:  left,
		Right: right,
	}, nil
}

// parseRowConstructor parses a ROW(expr, expr, ...) constructor.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/row-subqueries.html
//
//	ROW(val1, val2, ..., valN)
func (p *Parser) parseRowConstructor() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume ROW

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	row := &nodes.RowExpr{Loc: nodes.Loc{Start: start}}

	for {
		expr, err := p.parseRowItem()
		if err != nil {
			return nil, err
		}
		row.Items = append(row.Items, expr)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	// A row has at least two elements: ROW(1) is a 1064 (measured).
	if len(row.Items) < 2 {
		return nil, p.syntaxErrorAtCur()
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	row.Loc.End = p.prev.End
	return row, nil
}

// parseRowItem parses one element of a row constructor. It is an expression, so
// not the bare DEFAULT that parseExpr also reads, and not *.
//
// Ref: MariaDB 11.8 sql/sql_yacc.yy: simple_expr's ROW_SYM '(' expr ',' expr_list ')'.
func (p *Parser) parseRowItem() (nodes.ExprNode, error) {
	start := p.pos()
	e, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, p.syntaxErrorAtCur()
	}
	if err := checkRowItem(e, start); err != nil {
		return nil, err
	}
	return e, nil
}

// checkRowItem refuses what parseExpr reads and a row does not hold, at start, where
// the element began.
func checkRowItem(e nodes.ExprNode, start int) error {
	if d, ok := e.(*nodes.DefaultExpr); ok && d.Column == "" {
		return &ParseError{Message: `syntax error at or near "DEFAULT"`, Position: start}
	}
	// A row element is an expr, and a bare INTERVAL literal is none: it is only
	// an operand of + and -. Ref: simple_expr's `'(' expr ',' expr_list ')'` and
	// `INTERVAL_SYM expr interval '+' expr` in sql/sql_yacc.yy.
	if isBareInterval(e) {
		return &ParseError{Message: `syntax error at or near "INTERVAL"`, Position: start}
	}
	return nil
}

// parseDefaultExpr parses DEFAULT or DEFAULT(col_name).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/miscellaneous-functions.html#function_default
//
//	DEFAULT
//	DEFAULT(col_name)
func (p *Parser) parseDefaultExpr() (nodes.ExprNode, error) {
	if p.noBareDefault && p.peekNext().Type != '(' {
		return nil, p.syntaxErrorAtCur()
	}
	start := p.pos()
	p.advance() // consume DEFAULT

	de := &nodes.DefaultExpr{Loc: nodes.Loc{Start: start}}

	// Check for DEFAULT(simple_ident) form: col, tbl.col, or db.tbl.col
	if p.cur.Type == '(' {
		p.advance() // consume '('
		part1, _, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}
		if p.cur.Type == '.' {
			p.advance()
			part2, _, err := p.parseIdentifier()
			if err != nil {
				return nil, err
			}
			if p.cur.Type == '.' {
				p.advance()
				part3, _, err := p.parseIdentifier()
				if err != nil {
					return nil, err
				}
				de.Schema = part1
				de.Table = part2
				de.Column = part3
			} else {
				de.Table = part1
				de.Column = part2
			}
		} else {
			de.Column = part1
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}

	de.Loc.End = p.prev.End
	return de, nil
}

// parseValuesFunc parses the VALUES(col_name) function. MariaDB reads it
// only in the assignments of INSERT ... ON DUPLICATE KEY UPDATE and in the
// expression of PARTITION BY LIST (see valuesIsFunction); anywhere else
// VALUES begins a table value constructor, and VALUE(col_name) is the
// function. Its argument is a column name, possibly qualified, not an
// expression.
//
// Ref: https://mariadb.com/kb/en/values-value/
// MariaDB 11.8.8 sql/sql_yacc.yy: function_call_nonkeyword (line 10286),
// VALUE_SYM '(' simple_ident_nospvar ')', which the lexer makes of VALUES
// in those two places.
func (p *Parser) parseValuesFunc() (nodes.ExprNode, error) {
	if !p.valuesIsFunction {
		return nil, p.syntaxErrorAtCur()
	}
	start := p.pos()
	p.advance() // consume VALUES

	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	if p.isVariableRef() {
		return nil, p.syntaxErrorAtCur()
	}
	col, err := p.parseColumnRef()
	if err != nil {
		return nil, err
	}
	if col.Star {
		return nil, p.syntaxErrorAtTok(p.prev)
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	fc := &nodes.FuncCallExpr{
		Loc:       nodes.Loc{Start: start, End: p.prev.End},
		Name:      "VALUES",
		HasParens: true,
		Args:      []nodes.ExprNode{col},
	}
	return fc, nil
}

// parseExprList parses a comma-separated list of expressions.
func (p *Parser) parseExprList() ([]nodes.ExprNode, error) {
	var list []nodes.ExprNode
	for {
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		list = append(list, expr)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}
	return list, nil
}

// nameQuotedFunction reports a call whose name was backquoted, which is a stored function's
// and no built-in's where a partition clause is concerned.
func nameQuotedFunction(p *Parser, schema string) bool {
	return schema == "" && p.backtickQuotedAt(p.prev.Loc)
}

// parseODBCEscape reads `{ident expr}`, ODBC's escape. With d, t or ts and a
// string the server makes it that DATE, TIME or TIMESTAMP literal, and keeps
// the string when the conversion fails. omni converts only a string in the
// canonical form with its fields in range (odbcTemporalValid) and keeps every
// other one as the string, so it never writes a literal the server refuses.
//
// Ref: `'{' ident expr '}'` and PTI_odbc_date in MariaDB 11.8 sql/sql_yacc.yy.
func (p *Parser) parseODBCEscape() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume '{'
	word, _, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, p.syntaxErrorAtCur()
	}
	if _, err := p.expect('}'); err != nil {
		return nil, err
	}
	// Parentheses are transparent here, as `'(' expr ')'` is in the grammar:
	// `{d ('2020-01-01')}` is the DATE too.
	inner := expr
	for {
		pe, ok := inner.(*nodes.ParenExpr)
		if !ok {
			break
		}
		inner = pe.Expr
	}
	if lit, ok := inner.(*nodes.StringLit); ok {
		// The word is compared as written: `{D '...'}` is the string.
		kind := map[string]string{"d": "DATE", "t": "TIME", "ts": "TIMESTAMP"}[word]
		if kind != "" && odbcTemporalValid(kind, lit.Value) {
			return &nodes.TemporalLit{Loc: nodes.Loc{Start: start, End: p.prev.End}, Type: kind, Value: lit.Value}, nil
		}
	}
	return expr, nil
}

// odbcTemporalValid reports whether v reads as kind the way the server's
// str_to_datetime and str_to_time mostly do, fields in range:
//   - a date: digits alone (YYMMDD or YYYYMMDD), or three numbers split by
//     punctuation, month and day one or two digits (`2020-1-1`, `2020/01/01`);
//   - a TIME: [-]H:M[:S][.fraction], hours up to 838, or digits alone (HHMMSS);
//   - a TIMESTAMP: digits alone (YYYYMMDDhhmmss or YYMMDDhhmmss), or a date, a
//     space or T, and a clock time of two or three numbers, hours up to 23.
//
// A rarer spelling the server also takes keeps the string, which writes back
// as the same value; a string that is no temporal value never becomes one.
func odbcTemporalValid(kind, v string) bool {
	v = strings.TrimSpace(v)
	fields := func(part string, seps string) ([]int, []int, bool) {
		var vals, widths []int
		cur, w := 0, 0
		for i := 0; i < len(part); i++ {
			c := part[i]
			switch {
			case c >= '0' && c <= '9':
				cur, w = cur*10+int(c-'0'), w+1
				if w > 4 {
					return nil, nil, false
				}
			case w > 0 && strings.IndexByte(seps, c) >= 0:
				vals, widths = append(vals, cur), append(widths, w)
				cur, w = 0, 0
			default:
				return nil, nil, false
			}
		}
		if w == 0 {
			return nil, nil, false
		}
		return append(vals, cur), append(widths, w), true
	}
	digits := func(s string) bool { _, ok := atoiDigits(s); return ok }
	num := func(s string) int { n, _ := atoiDigits(s); return n }
	dateOK := func(y, m, d int) bool {
		if m < 1 || m > 12 || d < 1 {
			return false
		}
		days := [13]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[m]
		if m == 2 && y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			days = 29
		}
		return d <= days
	}
	date := func(d string) bool {
		if digits(d) {
			switch len(d) {
			case 6:
				return dateOK(2000+num(d[:2]), num(d[2:4]), num(d[4:]))
			case 8:
				return dateOK(num(d[:4]), num(d[4:6]), num(d[6:]))
			}
			return false
		}
		f, w, ok := fields(d, "-/.:_")
		return ok && len(f) == 3 && w[1] <= 2 && w[2] <= 2 && dateOK(f[0], f[1], f[2])
	}
	frac := func(t string) (string, bool) {
		if i := strings.IndexByte(t, '.'); i >= 0 {
			if !digits(t[i+1:]) {
				return "", false
			}
			return t[:i], true
		}
		return t, true
	}
	clock := func(t string, maxHour int) bool {
		t, ok := frac(t)
		if !ok {
			return false
		}
		f, w, ok := fields(t, ":")
		if !ok || len(f) < 2 || len(f) > 3 || w[1] > 2 || (len(f) == 3 && w[2] > 2) {
			return false
		}
		sec := 0
		if len(f) == 3 {
			sec = f[2]
		}
		return f[0] <= maxHour && f[1] <= 59 && sec <= 59
	}
	switch kind {
	case "DATE":
		return date(v)
	case "TIME":
		t := strings.TrimPrefix(v, "-")
		if d, ok := frac(t); ok && digits(d) && len(d) == 6 {
			return num(d[:2]) <= 23 && num(d[2:4]) <= 59 && num(d[4:]) <= 59
		}
		return clock(t, 838)
	default:
		if digits(v) && (len(v) == 12 || len(v) == 14) {
			d, t := v[:len(v)-6], v[len(v)-6:]
			return date(d) && num(t[:2]) <= 23 && num(t[2:4]) <= 59 && num(t[4:]) <= 59
		}
		i := strings.IndexAny(v, " T")
		return i > 0 && date(v[:i]) && clock(strings.TrimSpace(v[i+1:]), 23)
	}
}

// atoiDigits reads s as a run of decimal digits.
func atoiDigits(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, true
}

// intLit is the IntLit of an ICONST token that ends at end, with its digits
// kept as Text where they do not fit Value.
func intLit(tok Token, end int) *nodes.IntLit {
	lit := &nodes.IntLit{Loc: nodes.Loc{Start: tok.Loc, End: end}, Value: tok.Ival}
	if _, err := strconv.ParseInt(tok.Str, 10, 64); err != nil {
		lit.Text = tok.Str
	}
	return lit
}
