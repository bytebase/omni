package parser

import (
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// Precedence levels for Pratt parsing (low to high).
//
// The levels follow the rules in OceanBase's MySQL-mode grammar, which has the
// shape of MySQL's and which a flat precedence table cannot say on its own:
//
//	expr:      expr OR expr | expr XOR expr | expr AND expr | NOT expr
//	         | USER_VARIABLE := expr
//	         | bool_pri IS [NOT] {TRUE|FALSE|UNKNOWN} | bool_pri
//	bool_pri:  bool_pri IS [NOT] NULL | bool_pri comp_op predicate
//	         | bool_pri comp_op {ANY|ALL} (subquery) | predicate
//	predicate: bit_expr [NOT] IN (...) | bit_expr [NOT] BETWEEN bit_expr AND predicate
//	         | bit_expr SOUNDS LIKE simple_expr | bit_expr [NOT] LIKE simple_expr
//	         | bit_expr [NOT] REGEXP bit_expr | bit_expr MEMBER [OF] (simple_expr)
//	         | bit_expr
//
// So a predicate binds tighter than a comparison (`a = b IN (1)` is `a = (b IN
// (1))`), its left operand is a bit_expr and so never another predicate, IS TRUE
// is an expr and takes no comparison after it, and NOT and := reach only as far
// down as an expr goes: `1 + NOT 2` and `1 = @a := 2` are syntax errors here.
// Measured on oceanbase/oceanbase-ce:4.3.5-lts (see operator_forms_test.go).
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
	precJsonAccess = 16 // ->, ->>
)

// parseExpr parses an expression using Pratt parsing / precedence climbing.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/expressions.html
func (p *Parser) parseExpr() (nodes.ExprNode, error) {
	return p.parseExprPrec(precAssign)
}

// parseExprPrec parses an expression with the given minimum precedence.
func (p *Parser) parseExprPrec(minPrec int) (nodes.ExprNode, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	start := p.pos()
	// NOT is an expr, not a primary: it stands where an expr may stand and its
	// operand runs down to the next AND, so it is read here where the level the
	// caller asked for is known.
	// NOT before a dot and a reserved word is a table's name (column_ref's K.K), not the
	// operator: `SELECT not . not FROM t` parses.
	if p.cur.Type == kwNOT && !p.reservedPairAhead() {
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
	// `@name := expr` is an expr here too, which is why `not @a := 1` and `1 or
	// @a := 1` parse and `1 + @a := 1` does not.
	if minPrec <= precNot && p.atUserVarAssign() {
		left, err := p.parseUserVarAssign(precAssign)
		if err != nil {
			return nil, err
		}
		return p.parseInfixExprPrec(left, start, minPrec, precNot)
	}
	left, err := p.parsePrefixExpr()
	if err != nil {
		return nil, err
	}
	if _, ok := left.(*nodes.IntervalExpr); ok {
		// An INTERVAL literal in an expression only opens `INTERVAL expr
		// date_unit '+' bit_expr` (sql_parser_mysql_mode.y, line 1747): it is
		// no operand of a unary operator (minPrec > precAdd) and '+' must follow
		// it directly.
		if minPrec > precAdd || p.cur.Type != '+' {
			return nil, p.syntaxErrorAtCur()
		}
	}
	return p.parseInfixExprPrec(left, start, minPrec, precJsonAccess)
}

// parseInfixExprPrec continues Pratt parsing with an already-parsed left
// operand, folding infix operators of at least minPrec. start is the offset
// of the left operand's first token, where every folded expression starts.
// Split from
// parseExprPrec so callers that produce the leading primary themselves — a
// parenthesized query expression that turns out to be the left operand of a
// scalar expression, `((SELECT ...) = 0)` — can resume the operator loop.
//
// level is the highest operator that may take left as its left operand; it
// starts at the top for a primary and drops as operators fold. That is what
// says the grammar's non-associative rules: nothing above a predicate follows
// a predicate, and nothing above AND follows IS TRUE.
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
		case p.cur.Type == kwMEMBER:
			left, err = p.parseMemberOfExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precComparison
			continue

		case p.cur.Type == kwIS:
			left, err = p.parseIsExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precComparison
			if is, ok := left.(*nodes.IsExpr); ok && is.Test != nodes.IsNull {
				// IS [NOT] TRUE/FALSE/UNKNOWN is an expr, so only AND, XOR and
				// OR may follow it, where IS [NOT] NULL is still a bool_pri.
				level = precNot
			}
			continue

		case p.cur.Type == kwBETWEEN || (p.cur.Type == kwNOT && p.peekNext().Type == kwBETWEEN):
			left, err = p.parseBetweenExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precComparison
			continue

		case p.cur.Type == kwIN || (p.cur.Type == kwNOT && p.peekNext().Type == kwIN):
			left, err = p.parseInExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precComparison
			continue

		case p.cur.Type == kwLIKE || (p.cur.Type == kwNOT && p.peekNext().Type == kwLIKE):
			left, err = p.parseLikeExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precComparison
			continue

		case p.cur.Type == kwSOUNDS:
			left, err = p.parseSoundsLikeExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precComparison
			continue

		case p.cur.Type == kwREGEXP || p.cur.Type == kwRLIKE ||
			(p.cur.Type == kwNOT && (p.peekNext().Type == kwREGEXP || p.peekNext().Type == kwRLIKE)):
			left, err = p.parseRegexpExpr(left, start)
			if err != nil {
				return nil, err
			}
			level = precComparison
			continue

		case p.cur.Type == kwCOLLATE:
			p.advance() // consume COLLATE
			// collation_name is a name or a string literal, and a string keeps
			// its quoting: `a COLLATE 'x y'` is no identifier.
			quoted := p.cur.Type == tokSCONST
			collation, _, err := p.parseIdentOrText()
			if err != nil {
				return nil, err
			}
			left = &nodes.CollateExpr{
				Loc:       nodes.Loc{Start: start, End: p.prev.End},
				Expr:      left,
				Collation: collation,
				Quoted:    quoted,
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
		// -> and ->> are `column_definition_ref JSON_EXTRACT[_UNQUOTED]
		// complex_string_literal` (sql_parser_mysql_mode.y, lines 24938-24968):
		// the left side is a 1..3-part column reference without a star or
		// reserved-word escape, and the right side is a string literal.
		if prec == precJsonAccess {
			colRef, ok := left.(*nodes.ColumnRef)
			if !ok || colRef.Star || colRef.Catalog != "" || (p.reservedColumnRef != nil && left == nodes.ExprNode(p.reservedColumnRef)) {
				return nil, p.syntaxErrorAtCur()
			}
			p.advance() // consume -> or ->>
			right, err := p.parseComplexStringLiteral()
			if err != nil {
				return nil, err
			}
			left = &nodes.BinaryExpr{
				Loc:   nodes.Loc{Start: start, End: p.prev.End},
				Op:    binOp,
				Left:  left,
				Right: right,
			}
			level = prec
			continue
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
			quantLoc := quantTok.Loc
			quantifier := strings.ToUpper(quantTok.Str)
			if _, err := p.expect('('); err != nil {
				return nil, err
			}
			if !p.isQueryExpressionStart() {
				// any_expr's other arm is `bool_pri COMP_EQ sub_query_flag
				// any_expr` and belongs to '=' alone: every other comparison
				// takes a select_with_parens, so `a <= ALL(a)` is a 1064.
				if binOp != nodes.BinOpEq {
					return nil, p.syntaxErrorAtCur()
				}
				// The arm's any_expr is '(' expr_list ')', which holds exactly
				// one expression -- `a = ALL(a)` and `a = ANY(a)` parse, and
				// `a = ALL(a, b)` is a 1064.
				only, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				if only == nil || p.cur.Type == ',' {
					return nil, p.syntaxErrorAtCur()
				}
				if _, err := p.expect(')'); err != nil {
					return nil, err
				}
				left = &nodes.BinaryExpr{
					Loc:        nodes.Loc{Start: start, End: p.prev.End},
					Op:         binOp,
					Left:       left,
					Right:      &nodes.QuantifiedExpr{Loc: nodes.Loc{Start: quantLoc, End: p.prev.End}, Quantifier: quantifier, Expr: only},
					OriginalOp: originalOp,
				}
				level = precComparison
				continue
			}
			subStart := p.pos()
			sub, err := p.parseSubqueryExpr()
			if err != nil {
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

		// `bit_expr '+' INTERVAL expr date_unit` and `bit_expr '-' INTERVAL expr
		// date_unit` (sql_parser_mysql_mode.y, lines 1734-1765). When left itself
		// is an INTERVAL literal (`INTERVAL ... '+' bit_expr`), its right operand
		// is a bit_expr, which may open with another `INTERVAL ... '+' ...` at
		// precAdd.
		if prec == precAdd && p.cur.Type == kwINTERVAL {
			if _, leftIsInterval := left.(*nodes.IntervalExpr); leftIsInterval {
				right, err := p.parseExprPrec(precAdd)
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
				continue
			}
			ivStart := p.pos()
			iv, ivErr := p.parseIntervalExpr()
			if ivErr != nil {
				return nil, ivErr
			}
			if _, isLit := iv.(*nodes.IntervalExpr); isLit {
				left = &nodes.BinaryExpr{
					Loc:        nodes.Loc{Start: start, End: p.prev.End},
					Op:         binOp,
					Left:       left,
					Right:      iv,
					OriginalOp: originalOp,
				}
				level = precBitXor
				continue
			}
			// INTERVAL(a, b, ...) function call: resume higher-precedence infix
			// folding without reparsing the call.
			right, err := p.parseInfixExprPrec(iv, ivStart, prec+1, precJsonAccess)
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
	case kwLIKE, kwREGEXP, kwRLIKE, kwIN, kwBETWEEN, kwSOUNDS, kwMEMBER:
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

	// JSON column-path operators
	case tokJsonExtract:
		return precJsonAccess, nodes.BinOpJsonExtract, true
	case tokJsonUnquote:
		return precJsonAccess, nodes.BinOpJsonUnquote, true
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

	// column_ref's forms that open with a dot or a reserved word: .t.c and K.K.
	if p.cur.Type == '.' || p.reservedPairAhead() {
		return p.parseReservedColumnRef()
	}

	switch p.cur.Type {
	case '-':
		return p.parseUnaryExpr(nodes.UnaryMinus)
	case '+':
		// Unary plus — drop the sign and parse the operand at unary precedence,
		// so `+ INTERVAL a DAY` is refused just like `- INTERVAL a DAY`.
		p.advance()
		return p.parseExprPrec(precUnary)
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
	case kwMATCH:
		return p.parseMatchExpr()
	case kwBINARY:
		return p.parseUnaryExpr(nodes.UnaryBinary)
	case '{':
		return p.parseOdbcEscape()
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
func (p *Parser) parseUnaryExpr(op nodes.UnaryOp) (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume operator

	operand, err := p.parseExprPrec(precUnary)
	if err != nil {
		return nil, err
	}

	return &nodes.UnaryExpr{
		Loc:     nodes.Loc{Start: start, End: p.prev.End},
		Op:      op,
		Operand: operand,
	}, nil
}

// foldAdjacentStringLits folds MySQL's adjacent string-literal concatenation
// into lit: quoted strings placed next to each other are a single literal whose
// value is the concatenation of the segments ('a' 'b' → 'ab', manual 9.1.1).
// The rule lives on text_literal only — continuation segments must be bare
// quoted strings (never a charset introducer, hex/bit literal, or temporal
// literal; MySQL 8.0.32 and 5.7.25 both reject or alias those forms), and the
// character set of the run is that of the first segment. FirstSegment records
// the first segment's value because the implicit output column name derives
// from it, not from the folded value (SELECT 'a' 'b' → column "a", value "ab").
func (p *Parser) foldAdjacentStringLits(lit *nodes.StringLit) {
	if p.cur.Type != tokSCONST {
		return
	}
	var sb strings.Builder
	sb.WriteString(lit.Value)
	lit.FirstSegment = lit.Value
	lit.Concatenated = true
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
		// Carry the exact source digits in Text: tok.Ival is clamped to math.MaxInt64 for
		// an unsigned literal beyond int64 range (e.g. BIGINT UNSIGNED DEFAULT
		// 18446744073709551615), so consumers that must round-trip the literal exactly
		// (column defaults) read Text instead of the truncated Value.
		return &nodes.IntLit{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Value: tok.Ival, Text: tok.Str}, nil

	case tokFCONST:
		tok := p.advance()
		if tok.isWideDigits() {
			// A digit run past 64 bits is a decimal to the grammar and an integer to
			// read: it keeps the node it has as a column default, with its digits in Text.
			return &nodes.IntLit{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Value: tok.Ival, Text: tok.Str}, nil
		}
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

	case kwNULL:
		tok := p.advance()
		return &nodes.NullLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}}, nil

	case kwDEFAULT:
		return p.parseDefaultExpr()

	case kwCURRENT_DATE, kwCURRENT_TIME, kwCURRENT_TIMESTAMP, kwCURRENT_USER, kwLOCALTIME, kwLOCALTIMESTAMP,
		kwUTC_DATE, kwUTC_TIME, kwUTC_TIMESTAMP:
		return p.parseTemporalKeyword()

	// A `?` parameter marker is a simple_expr alternative in OceanBase's MySQL
	// mode (shared with MySQL), so it is a valid operand anywhere an expression
	// is: a bare `DO ?`, the offset of LEAD/LAG (read as an ordinary argument),
	// and a window-frame bound (read through parseFrameBound's expr). The engine
	// accepts `?` only under PREPARE; the catalog analyzer boundary rejects any
	// statement carrying an unbound marker.
	case '?':
		tok := p.advance()
		return &nodes.ParamMarkerExpr{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}}, nil

	case '(':
		return p.parseParenExpr()

	case '[':
		// func_expr's array-literal arm: '[' expr_list ']'. The engine builds
		// the same T_FUN_SYS_ARRAY node as ARRAY(expr_list), so it is that
		// call's AST shape.
		return p.parseArrayLiteral()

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
		// OceanBase's ROW is in unreserved_keyword, so it is a name unless a '(' makes it the
		// constructor. ROW(1) is the constructor too, and refused there, rather
		// than a call of a function named row (measured).
		if p.peekNext().Type == '(' {
			return p.parseRowConstructor()
		}
		return p.parseIdentExpr()

	case kwVALUES:
		return p.parseValuesFunc()

	// Words the parser reads as function calls by token. Unless `(` follows they are names, as
	// in `SELECT count FROM t`, where the server's lexer reads them as identifiers; parseIdentExpr
	// then refuses the words the server reserves.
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
		kwCHAR, kwCHARACTER, kwCHECK, kwINSERT, kwLEFT, kwRIGHT, kwDATABASE,
		kwSCHEMA, kwMOD, kwREPEAT, kwREPLACE:
		if p.funcWordIsName() {
			return p.parseIdentExpr()
		}
		start := p.pos()
		tok := p.advance()
		return p.parseFuncCall(start, "", strings.ToUpper(tok.Str))

	default:
		// Variable reference
		if p.isVariableRef() {
			ref, err := p.parseVariableRef()
			if err != nil {
				return nil, err
			}
			// expr_const's global_or_session_alias writes the dot and the name
			// after it, so `SELECT @@global a` is a 1064 and not the item
			// @@global aliased a. A SET target keeps taking @@persist as a
			// variable called persist.
			if ref.System && ref.Scope == "" && scopeWords[strings.ToLower(ref.Name)] {
				return nil, p.syntaxErrorAtCur()
			}
			return ref, nil
		}

		// Temporal literals: DATE '2024-01-01', TIME '12:00:00', TIMESTAMP '2024-01-01 12:00:00'
		if (p.cur.Type == kwDATE || p.cur.Type == kwTIME || p.cur.Type == kwTIMESTAMP) && p.peekNext().Type == tokSCONST {
			typeTok := p.advance() // consume DATE/TIME/TIMESTAMP keyword
			valTok := p.advance()  // consume the string literal
			return &nodes.TemporalLit{
				Loc:   nodes.Loc{Start: typeTok.Loc, End: valTok.End},
				Type:  strings.ToUpper(typeTok.Str),
				Value: valTok.Str,
			}, nil
		}

		// N'text' is NATIONAL_LITERAL (sql_parser_mysql_mode.l: ("N"|"n"){sqbegin}).
		// The lexer folds adjacent quoted strings into the one it is reading
		// (<sq>{sqnewline}, sql_parser_mysql_mode.l:429), so N'x' 'y' 'z' is 'xyz'.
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

		// Charset introducer: _utf8mb4'hello', _latin1'world'. Only a real charset name,
		// unquoted, forms one: `_latin1`'x' is a column with an alias (mysql:8.0.46 answers 1054
		// for it after parsing), and `_latin1` X'61' is a 1064. Only a real
		// charset name forms an introducer — MySQL lexes _typo'abc' as an
		// identifier followed by a separate string literal (oracle 8.0.32 +
		// 5.7.25: SELECT _typo'abc' → 1054 unknown column, not a syntax
		// error), so an unknown name falls through to identifier parsing.
		if p.cur.Type == tokIDENT && isCharsetIntroducer(p.cur.Str) && !p.backtickQuotedAt(p.cur.Loc) && p.peekNext().Type == tokSCONST {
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

		// An introducer takes a hex or bit literal too, and makes it a string of that charset:
		// mysql:8.0.46 stores _latin1 X'61' as _latin1'a'.
		if p.cur.Type == tokIDENT && isCharsetIntroducer(p.cur.Str) && !p.backtickQuotedAt(p.cur.Loc) {
			if next := p.peekNext().Type; next == tokXCONST || next == tokBCONST {
				charsetTok := p.advance()
				litTok := p.advance()
				// The digits are held to the literal's own rules: X'GG', b'2' and X'6' are 1064.
				value, err := p.decodeByteLiteral(litTok)
				if err != nil {
					return nil, err
				}
				return &nodes.StringLit{
					Loc:     nodes.Loc{Start: charsetTok.Loc, End: litTok.End},
					Value:   value,
					Charset: charsetTok.Str,
				}, nil
			}
		}

		// Identifier — could be column ref or function call
		if p.isIdentToken() {
			return p.parseIdentExpr()
		}

		return nil, p.syntaxErrorAtCur()
	}
}

// funcWordIsName reports whether the function word at p.cur is a name here, which is when no
// `(` follows.
func (p *Parser) funcWordIsName() bool {
	return p.peekNext().Type != '('
}

// parseIdentExpr parses an identifier that could be a column ref or function call.
func (p *Parser) parseIdentExpr() (nodes.ExprNode, error) {
	if p.refusesFunctionName() {
		return nil, p.syntaxErrorAtTok(p.peekNext())
	}
	start := p.pos()
	// function_name carries SCHEMA beside NAME_OB, so `SCHEMA()` is a call even
	// though SCHEMA is reserved and no column is called it.
	if p.cur.Type == kwSCHEMA && p.peekNext().Type == '(' {
		tok := p.advance()
		return p.parseFuncCall(start, "", tok.Str)
	}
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
		firstEnd := p.prev.End
		dot1 := p.cur
		p.advance()

		// Completion: after "table.", offer columnref
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			return nil, &ParseError{Message: "collecting"}
		}

		// table.*
		if p.cur.Type == '*' {
			p.advance()
			return &nodes.ColumnRef{
				Loc:   nodes.Loc{Start: start, End: p.prev.End},
				Table: name,
				Star:  true,
			}, nil
		}

		// function_name lists DATABASE, SCHEMA, REPEAT, RIGHT and REPLACE
		// explicitly, so `db.schema()` and `db.replace(...)` are qualified
		// function calls even though those keywords also appear in
		// reservedNamesAfterDot, and cur_user_func carries `relation_name '.'
		// CURRENT_USER '(' ')'` (sql_parser_mysql_mode.y, line 3842).
		if p.peekNext().Type == '(' {
			switch p.cur.Type {
			case kwDATABASE, kwSCHEMA, kwREPEAT, kwRIGHT, kwREPLACE:
				tok := p.advance()
				return p.parseFuncCall(start, name, tok.Str)
			case kwCURRENT_USER:
				p.advance() // consume CURRENT_USER
				p.advance() // consume '('
				if _, err := p.expect(')'); err != nil {
					return nil, err
				}
				return &nodes.FuncCallExpr{
					Loc:       nodes.Loc{Start: start, End: p.prev.End},
					Schema:    name,
					Name:      "CURRENT_USER",
					HasParens: true,
				}, nil
			}
		}

		// r.K and r.K.K: a reserved word is a name after a dot (column_ref).
		if reservedNamesAfterDot[p.cur.Type] {
			return p.parseColumnRefReservedTail(start, name)
		}

		name2Start := p.cur.Loc
		name2, _, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}
		name2End := p.prev.End
		// id_dot_id is one token of OceanBase's lexer: `a.a`, with nothing
		// between the names or the dot.
		idDotID := dot1.Loc == firstEnd && name2Start == dot1.End

		// name.name( — schema.func()
		if p.cur.Type == '(' {
			// Without adjacency (`a . f()`), the grammar uses `relation_name '.'
			// function_name '(' opt_expr_as_list ')'` rather than `id_dot_id`, so an
			// unquoted OceanBase keyword outside function_name is a 1064 (`SELECT a .
			// STATS_AUTO_RECALC()`).
			if !idDotID && !p.backtickQuotedAt(name2Start) {
				lower := strings.ToLower(name2)
				if !functionNameKeywords[lower] && (keywordsNotFunctionNames[lower] || keywordCallsRefused[lower]) {
					return nil, p.syntaxErrorAtCur()
				}
			}
			return p.parseFuncCall(start, name, name2)
		}

		// Check for third part: schema.table.col or schema.table.*
		if p.cur.Type == '.' {
			dot2 := p.cur
			p.advance()

			// Completion: after "schema.table.", offer columnref
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate("columnref")
				return nil, &ParseError{Message: "collecting"}
			}

			if p.cur.Type == '*' {
				p.advance()
				return &nodes.ColumnRef{
					Loc:    nodes.Loc{Start: start, End: p.prev.End},
					Schema: name,
					Table:  name2,
					Star:   true,
				}, nil
			}
			reserved := reservedNamesAfterDot[p.cur.Type]
			name3Start := p.cur.Loc
			name3, err := p.parseNameAfterDot()
			if err != nil {
				return nil, err
			}
			ref := &nodes.ColumnRef{
				Loc:    nodes.Loc{Start: start, End: p.prev.End},
				Schema: name,
				Table:  name2,
				Column: name3,
			}
			if reserved {
				p.reservedColumnRef = ref
			}
			// column_ref's four-part arms: id_dot_id_dot_id '.' column_name and
			// id_dot_id_dot_id '.' '*', where the first name is the catalog.
			//
			// Ref: id_dot_id_dot_id in sql_parser_mysql_mode.y (v4.3.5_CE_BP6,
			// lines 24405-24421): a single ID_DOT_ID_DOT_ID token (a.a.a), or a
			// left ID_DOT_ID followed by a relation_name (a.a . a), or a
			// relation_name followed by a right ID_DOT_ID (a . a.a). The dot
			// before the column of the four-part arm is a token of its own, so
			// `SELECT a.a . a . a` is one: only a prefix that matches none of
			// the three arms is a 1064, like `select d . t . key . a`.
			// id_dot_id_dot_id is built here only from names; a reserved word
			// after a dot is the column_ref's r.K form, which has no four-part
			// arm.
			idDotIDDotID := dot2.Loc == name2End && name3Start == dot2.End
			threePartAdjacent := idDotID || idDotIDDotID
			if p.cur.Type == '.' && threePartAdjacent && !reserved {
				p.advance()
				if p.cur.Type == '*' {
					p.advance()
					ref.Catalog, ref.Schema, ref.Table, ref.Column, ref.Star = name, name2, name3, "", true
					ref.Loc.End = p.prev.End
					return ref, nil
				}
				off := p.pos()
				name4, _, err := p.parseIdent()
				if err != nil {
					return nil, err
				}
				// The fourth part is a column_name, which is NAME_OB |
				// unreserved_keyword, so a number or reserved word there is a
				// 1064: `SELECT t.1.2.3 FROM t` and `SELECT c.d.t.key FROM c.d.t`
				// are 1064s, and simple_expr has no four-part `@link` arm.
				if c := p.byteAt(off); c >= '0' && c <= '9' {
					return nil, p.syntaxErrorAtCur()
				}
				if !p.backtickQuotedAt(off) {
					if kw, ok := keywords[strings.ToLower(name4)]; ok && isReserved(kw) {
						return nil, p.syntaxErrorAtCur()
					}
				}
				ref.Catalog, ref.Schema, ref.Table, ref.Column = name, name2, name3, name4
				ref.Loc.End = p.prev.End
				return ref, nil
			}
			name2Digit := p.byteAt(name2Start) >= '0' && p.byteAt(name2Start) <= '9'
			name3Digit := p.byteAt(name3Start) >= '0' && p.byteAt(name3Start) <= '9'
			if p.isUserVariable() && !reserved && !name2Digit && !name3Digit {
				return p.parseRemoteSequence(ref)
			}
			return ref, nil
		}

		// table.col
		ref := &nodes.ColumnRef{
			Loc:    nodes.Loc{Start: start, End: p.prev.End},
			Table:  name,
			Column: name2,
		}
		// simple_expr's remote sequence arms: `t.col@link`, `db.t.col@link`.
		if p.isUserVariable() && !(p.byteAt(name2Start) >= '0' && p.byteAt(name2Start) <= '9') {
			return p.parseRemoteSequence(ref)
		}
		return ref, nil
	}

	// Plain column ref
	return &nodes.ColumnRef{
		Loc:    nodes.Loc{Start: start, End: p.prev.End},
		Column: name,
	}, nil
}

// parseOdbcEscape reads simple_expr's ODBC escape sequence `'{' relation_name
// expr '}'`, such as `{fn CONCAT(a, b)}`. p.cur is the '{'.
//
// Ref: simple_expr's '{' relation_name expr '}' arm in sql_parser_mysql_mode.y
// (v4.3.5_CE_BP6, line 1948).
func (p *Parser) parseOdbcEscape() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume '{'
	name, _, err := p.parseIdent()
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
	return &nodes.OdbcEscapeExpr{
		Loc:  nodes.Loc{Start: start, End: p.prev.End},
		Name: name,
		Expr: expr,
	}, nil
}

// parseRemoteSequence reads the `@link` after a qualified name, which makes it
// a sequence read through a database link: `t.col@link`, `db.t.col@link`,
// `catalog.db.t.col@link`. ref is the name the caller read.
//
// Ref: simple_expr's USER_VARIABLE arms in sql_parser_mysql_mode.y
// (v4.3.5_CE_BP6, lines 1938-1990).
func (p *Parser) parseRemoteSequence(ref *nodes.ColumnRef) (nodes.ExprNode, error) {
	vref, err := p.parseVariableRef()
	if err != nil {
		return nil, err
	}
	return &nodes.RemoteSequenceExpr{
		Loc:    nodes.Loc{Start: ref.Loc.Start, End: p.prev.End},
		Ref:    ref,
		Dblink: p.variableRefText(vref),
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
	// The builtins below take their special argument syntax (COUNT(*),
	// DISTINCT, TRIM's FROM, SUBSTRING's FROM and FOR, GROUP_CONCAT's ORDER BY
	// and SEPARATOR, the keyword arguments, OVER) from the grammar's keyword for
	// the name, and only the unqualified, unquoted name is that keyword. A
	// schema-qualified name is a stored function and a backtick-quoted name an
	// identifier: either way the call is an ordinary one, with ordinary
	// expressions for arguments and no window. OceanBase 4.3.5 runs
	// `timestampdiff`(1, 2, 3) and reads SECOND in `timestampdiff`(SECOND, a, b)
	// as a column, and answers 1064 for `count`(*), `trim`(LEADING 'x' FROM b),
	// test.substring(b FROM 1), `sum`(a) OVER () and the other special forms
	// under a quoted or qualified name. p.prev is the name's token.
	builtin := schema == "" && !p.backtickQuotedAt(p.prev.Loc)
	nameTok := p.prev
	p.advance() // consume '('

	fc := &nodes.FuncCallExpr{
		Loc:       nodes.Loc{Start: start},
		Schema:    schema,
		Name:      strings.ToUpper(name),
		HasParens: true,
	}

	// Handle special function forms
	upperName := strings.ToUpper(name)

	if builtin && upperName == "JSON_VALUE" {
		return p.parseJSONValueFunc(fc)
	}
	if builtin && upperName == "JSON_QUERY" {
		return p.parseJSONQueryFunc(fc)
	}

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
		case "SUBSTRING", "SUBSTR":
			// SUBSTRING(str, pos, len) or SUBSTRING(str FROM pos FOR len)
			return p.parseSubstringFunc(fc)
		// Keyword-argument builtins: their first argument (or a trailing
		// clause) is a bare keyword the engine lexes as a token, never an
		// identifier — a backtick-quoted unit is a syntax error (oracle 8.0.32
		// + 5.7.25).
		case "TIMESTAMPDIFF", "TIMESTAMPADD":
			return p.parseTimestampFunc(fc)
		case "GET_FORMAT":
			return p.parseGetFormatFunc(fc)
		case "WEIGHT_STRING":
			return p.parseWeightStringFunc(fc)
		case "ARRAY_AGG":
			// ARRAY_AGG(opt_distinct expr order_by_opt_null), the one
			// aggregate whose arm carries an ORDER BY and NULLS order.
			return p.parseArrayAggFunc(fc)
		case "ARRAY_MAP", "ARRAY_FIRST", "ARRAY_SORTBY", "ARRAY_FILTER":
			// ARRAY_MAP / ARRAY_FIRST / ARRAY_SORTBY / ARRAY_FILTER take
			// `(lambda_expr, expr_list)` in func_expr (sql_parser_mysql_mode.y,
			// lines 3563-3578).
			return p.parseArrayLambdaFunc(fc)
		case "PERCENTILE_CONT":
			// func_expr's `PERCENTILE_CONT '(' opt_distinct_or_all expr ','
			// expr_list ')'` (sql_parser_mysql_mode.y:2791) takes ALL, DISTINCT
			// or UNIQUE before two or more arguments. Unquantified, the name is
			// also an unreserved keyword and so an ordinary call's name, which
			// the generic path below reads.
			switch p.cur.Type {
			case kwALL, kwDISTINCT, kwDISTINCTROW, kwUNIQUE:
				q, err := p.parseAggQuantifier(quantDistinct | quantAll)
				if err != nil {
					return nil, err
				}
				fc.Quantifier = q
				if err := p.parseAggArgs(fc, aggArgSpec{args: argList}); err != nil {
					return nil, err
				}
				if len(fc.Args) < 2 {
					return nil, p.syntaxErrorAtTok(p.prev)
				}
				return p.finishFuncCall(fc, builtin)
			}
		}

		// An aggregate's arguments may carry a quantifier prefix, and which
		// prefixes and how many arguments is per-aggregate (see funcargs.go).
		// A builtin that is not an aggregate takes neither: OceanBase 4.3.5 answers 1064
		// for `abs(distinct c1)`.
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
			// LISTAGG's arm takes GROUP_CONCAT's argument list, ORDER BY and
			// SEPARATOR included (sql_parser_mysql_mode.y:2302).
			if upperName == "GROUP_CONCAT" || upperName == "LISTAGG" {
				return p.parseGroupConcatFunc(fc)
			}
			if err := p.parseAggArgs(fc, spec); err != nil {
				return nil, err
			}
			return p.finishFuncCall(fc, builtin)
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

	// Empty argument list. CHAR's expr_list is never empty (CHARACTER '(' expr_list ')',
	// sql_parser_mysql_mode.y), so CHAR() is a 1064, and so is every other
	// builtin whose own production takes an expr or an expr_list.
	if p.cur.Type == ')' {
		if builtin && requiresFuncArgs[upperName] {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		return p.finishFuncCall(fc, builtin)
	}

	// Regular argument list
	allowArgAlias := funcTakesExprAsList(builtin, upperName, nameTok)
	for {
		argStart := p.pos()
		// A call's arguments are expressions, which neither * nor a bare
		// INTERVAL is: OceanBase 4.3.5 answers 1064 for abs(*), `count`(*) and
		// `date_add`(d, INTERVAL 1 DAY), and parses `f`(d + INTERVAL 1 DAY).
		// COUNT is the one builtin whose grammar has a star, in its own
		// production (see parseCountFunc).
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
		if allowArgAlias && p.cur.Type != ',' && p.cur.Type != ')' {
			arg, err = p.parseFuncArgOptAlias(arg, argStart)
			if err != nil {
				return nil, err
			}
		}
		fc.Args = append(fc.Args, arg)
		// win_fun_first_last_params and win_fun_lead_lag_params write RESPECT
		// NULLS or IGNORE NULLS after the first parameter. LEAD and LAG may go
		// on with more parameters, `LEAD(a RESPECT NULLS, 2)`, and the others
		// close their list there.
		if builtin && len(fc.Args) == 1 && inArgumentNullsTreatment[upperName] && p.atNullsTreatment() {
			t, err := p.parseNullsTreatment()
			if err != nil {
				return nil, err
			}
			fc.NullTreatment = t
			fc.NullTreatmentInArgs = true
			if p.cur.Type != ')' && !(upperName == "LEAD" || upperName == "LAG") {
				return nil, p.syntaxErrorAtCur()
			}
		}
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}

	// CHAR(n, ... USING charset_name). Ref: CHARACTER '(' expr_list USING
	// charset_name ')' in sql_parser_mysql_mode.y (v4.3.5_CE_BP6). CHARACTER
	// is that same production's other spelling.
	if builtin && (upperName == "CHAR" || upperName == "CHARACTER") && p.cur.Type == kwUSING {
		p.advance()
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("charset")
			return nil, &ParseError{Message: "collecting"}
		}
		fc.UsingQuoted = p.cur.Type == tokSCONST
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

	return p.finishFuncCall(fc, builtin)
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
	// A dedicated window function takes a fixed argument count in its
	// WindowFuncCall arm (MySQL-compatible window_func_call grammar), so a call
	// outside those bounds is a 1064 before OVER is even reached: NTILE(),
	// NTILE(a, b), LEAD() and FIRST_VALUE() are all rejected on OceanBase 4.3.5.
	if builtin {
		// NTH_VALUE's opt_from_first_or_last and the trailing
		// opt_respect_or_ignore_nulls of FIRST_VALUE, LAST_VALUE, LEAD and LAG
		// follow the argument list.
		if fc.Name == "NTH_VALUE" && p.cur.Type == kwFROM && (p.peekNext().Type == kwFIRST || p.peekNext().Type == kwLAST) {
			p.advance() // consume FROM
			fc.FromFirstLast = strings.ToUpper(p.advance().Str)
		}
		if fc.NullTreatment == "" && nullsTreatmentNames[fc.Name] && p.atNullsTreatment() {
			t, err := p.parseNullsTreatment()
			if err != nil {
				return nil, err
			}
			fc.NullTreatment = t
		}
		if bounds, ok := windowFuncArity[fc.Name]; ok {
			if len(fc.Args) < bounds[0] || len(fc.Args) > bounds[1] {
				return nil, p.syntaxErrorAtCur()
			}
		}
		if bounds, ok := fixedFuncArity[fc.Name]; ok {
			if len(fc.Args) < bounds[0] || len(fc.Args) > bounds[1] {
				return nil, p.syntaxErrorAtCur()
			}
		}
		// VECTOR_DISTANCE's and VECTOR_SIMILARITY's third argument is one of four
		// metric words and no other expression.
		if fc.Name == "VECTOR_DISTANCE" || fc.Name == "VECTOR_SIMILARITY" {
			if len(fc.Args) == 3 {
				arg := fc.Args[2]
				ref, ok := arg.(*nodes.ColumnRef)
				if !ok || ref.Table != "" || ref.Schema != "" || !vectorMetricNames[strings.ToLower(ref.Column)] {
					return nil, p.syntaxErrorAtCur()
				}
				// The metric is one of the grammar's own words, so a quoted
				// spelling is no metric.
				if p.backtickQuotedAt(ref.Loc.Start) {
					return nil, p.syntaxErrorAtCur()
				}
				// It is a keyword argument, not a column of the table.
				fc.Args[2] = &nodes.KeywordArg{Loc: ref.Loc, Keyword: strings.ToUpper(ref.Column)}
			}
		}
		// The histograms fix an INTNUM in one argument position, so a
		// non-integer expression there is a 1064 even with the right count.
		switch fc.Name {
		case "TOP_K_FRE_HIST":
			if _, ok := fc.Args[2].(*nodes.IntLit); !ok {
				return nil, p.syntaxErrorAtCur()
			}
		case "HYBRID_HIST":
			if _, ok := fc.Args[1].(*nodes.IntLit); !ok {
				return nil, p.syntaxErrorAtCur()
			}
		}
		// A dedicated window function has no arm outside window_function, and
		// LISTAGG's only arm is there too, so without OVER each is a 1064:
		// OceanBase 4.3.5 rejects SELECT ROW_NUMBER() a and SELECT LISTAGG(a) a,
		// where `a` would otherwise read as an alias.
		if _, ok := windowFuncArity[fc.Name]; ok || fc.Name == "LISTAGG" {
			if p.cur.Type != kwOVER {
				return nil, p.syntaxErrorAtCur()
			}
		}
	}
	// A window clause follows only a dedicated window function or an aggregate
	// (overEligible). On any other builtin, or a stored/quoted call (builtin is
	// false), OVER is not consumed here: OceanBase lexes OVER as an unreserved
	// word, so a bare `over` after such a call is an implicit column alias
	// (`SELECT abs(1) over`, `SELECT interval(1, 2) over`, `` SELECT `abs`(1)
	// over ``), which OceanBase accepts. Leaving the token to the caller keeps
	// that alias and still rejects `abs(c1) over ()`: the alias parser reads
	// `over` and then the stray `(` is a 1064, as on the engine.
	if p.cur.Type == kwOVER && builtin && overEligible(fc.Name) {
		p.advance()
		wd, err := p.parseOverClause()
		if err != nil {
			return nil, err
		}
		fc.Over = wd
	}

	fc.Loc.End = p.prev.End
	return fc, nil
}

// vectorMetricNames are the words vector_distance_metric and
// vector_similarity_metric take as VECTOR_DISTANCE's and VECTOR_SIMILARITY's
// third argument. The set is closed, so a third argument that is another
// keyword -- COUNT, EVENT, MANUAL -- is a 1064.
//
// Ref: vector_distance_metric and vector_similarity_metric in
// sql_parser_mysql_mode.y (v4.3.5_CE_BP6, lines 3630-3694).
var vectorMetricNames = wordSet(`cosine dot euclidean manhattan`)

// nullsTreatmentNames are the window functions whose grammar carries
// RESPECT NULLS or IGNORE NULLS: win_fun_first_last_params for FIRST_VALUE and
// LAST_VALUE, win_fun_lead_lag_params for LEAD and LAG, and NTH_VALUE's own
// arm. opt_respect_or_ignore_nulls writes the second word; the pair is
// `respect_or_ignore NULLS`.
//
// inArgumentNullsTreatment is the subset that writes it inside the argument
// list: FIRST_VALUE's, LAST_VALUE's and LEAD/LAG's parameters end with it, and
// NTH_VALUE takes it only after its closing parenthesis.
//
// Ref: respect_or_ignore and opt_respect_or_ignore_nulls in
// sql_parser_mysql_mode.y (v4.3.5_CE_BP6, lines 2409-2437).
var nullsTreatmentNames = map[string]bool{
	"FIRST_VALUE": true, "LAST_VALUE": true, "LEAD": true, "LAG": true, "NTH_VALUE": true,
}

// inArgumentNullsTreatment is the window functions that write RESPECT NULLS or
// IGNORE NULLS inside their parameter list.
var inArgumentNullsTreatment = map[string]bool{
	"FIRST_VALUE": true, "LAST_VALUE": true, "LEAD": true, "LAG": true,
}

// atNullsTreatment reports whether the tokens are RESPECT NULLS or IGNORE NULLS.
func (p *Parser) atNullsTreatment() bool {
	if p.cur.Type != kwRESPECT && p.cur.Type != kwIGNORE {
		return false
	}
	return p.peekNext().Type == kwNULLS
}

// parseNullsTreatment reads RESPECT NULLS or IGNORE NULLS.
func (p *Parser) parseNullsTreatment() (string, error) {
	treatment := strings.ToUpper(p.advance().Str)
	if _, err := p.expect(kwNULLS); err != nil {
		return "", err
	}
	return treatment, nil
}

// scopeWords are global_or_session_alias's words, which a system variable in an
// expression must follow with a dot and a name.
var scopeWords = wordSet(`global session local persist persist_only`)

// windowFuncArity is the inclusive [min, max] argument count each dedicated
// window function takes in its window_func_call arm (MySQL-compatible
// grammar): the rank family takes none, NTILE/FIRST_VALUE/LAST_VALUE one,
// NTH_VALUE two, and LEAD/LAG one to three (expr opt_lead_lag_info). OceanBase
// 4.3.5 answers 1064 for a call outside these bounds, e.g. NTILE(), NTILE(a,
// b), LEAD() and FIRST_VALUE().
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
// the dedicated window functions (window_func_call) and the aggregate
// functions (sum_expr: each ends in opt_windowing_clause) carry a windowing
// clause. Any other builtin with OVER — INTERVAL, GROUPING, a generic builtin —
// is a 1064 on OceanBase 4.3.5, e.g. `abs(c1) over ()` and
// `interval(c1) over ()`.
func overEligible(name string) bool {
	if _, ok := windowFuncArity[name]; ok {
		return true
	}
	if _, ok := aggArgSpecs[name]; ok {
		return true
	}
	switch name {
	case "COUNT",
		// window_function's own aggregates, which have an arm in func_expr
		// as well (APPROX_COUNT_DISTINCT_SYNOPSIS_MERGE there takes one expr).
		"APPROX_COUNT_DISTINCT", "APPROX_COUNT_DISTINCT_SYNOPSIS",
		"APPROX_COUNT_DISTINCT_SYNOPSIS_MERGE",
		"TOP_K_FRE_HIST", "HYBRID_HIST":
		return true
	}
	return false
}

// fixedFuncArity is the inclusive [min, max] argument count of the builtins
// whose grammar fixes it outside the aggregate and window tables: CHECK(expr),
// APPROX_COUNT_DISTINCT_SYNOPSIS_MERGE(expr), TOP_K_FRE_HIST's four
// parameters, and HYBRID_HIST's two.
var fixedFuncArity = map[string][2]int{
	"CHECK":                                {1, 1},
	"APPROX_COUNT_DISTINCT_SYNOPSIS_MERGE": {1, 1},
	"TOP_K_FRE_HIST":                       {4, 4},
	"HYBRID_HIST":                          {2, 2},
}

// requiresFuncArgs are the builtins whose grammar takes an expr or expr_list,
// so an empty call is a 1064 rather than a zero-argument stored function.
// OceanBase 4.3.5 answers 1064 for each, e.g. SELECT DATE() and SELECT ISNULL().
var requiresFuncArgs = map[string]bool{
	"APPROX_COUNT_DISTINCT":                true,
	"APPROX_COUNT_DISTINCT_SYNOPSIS":       true,
	"APPROX_COUNT_DISTINCT_SYNOPSIS_MERGE": true,
	"GROUPING":                             true,
	"GROUPING_ID":                          true,
	"ISNULL":                               true,
	"DATE":                                 true,
	"DAY":                                  true,
	"YEAR":                                 true,
	"TIME":                                 true,
	"TIMESTAMP":                            true,
	"MONTH":                                true,
	"WEEK":                                 true,
	"QUARTER":                              true,
	"SECOND":                               true,
	"MINUTE":                               true,
	"MICROSECOND":                          true,
	"HOUR":                                 true,
	"ASCII":                                true,
	"LOG":                                  true,
	"LN":                                   true,
	"LINESTRING":                           true,
	"MULTIPOINT":                           true,
	"MULTILINESTRING":                      true,
	"POLYGON":                              true,
	"MULTIPOLYGON":                         true,
	"_ST_ASMVT":                            true,
	"LAST_REFRESH_SCN":                     true,
	"SUM_OPNSIZE":                          true,
	"ARRAY":                                true,
	"MAP":                                  true,
	"RB_BUILD_AGG":                         true,
	"RB_OR_AGG":                            true,
	"RB_AND_AGG":                           true,
	"RB_ITERATE":                           true,
	"ARRAY_AGG":                            true,
	"RB_OR_CARDINALITY_AGG":                true,
	"RB_AND_CARDINALITY_AGG":               true,
	"CHARACTER":                            true,
	"CHAR":                                 true,
	"CHECK":                                true,
}

// parseTrimFunc parses TRIM([LEADING|TRAILING|BOTH] [remstr FROM] str).
// parseMemberOfExpr parses value MEMBER OF(json_array).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/json-search-functions.html
//
//	value MEMBER OF(json_array)
func (p *Parser) parseMemberOfExpr(value nodes.ExprNode, start int) (nodes.ExprNode, error) {
	p.advance() // consume MEMBER

	// OF is optional: `1 MEMBER ('[1]')` parses (MEMBER_SYM opt_of).
	p.match(kwOF)

	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	array, err := p.parseExprPrec(precCollate) // a simple_expr: `MEMBER OF (1+1)` is 1064
	if err != nil {
		return nil, err
	}
	if array == nil {
		return nil, p.syntaxErrorAtCur()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	return &nodes.MemberOfExpr{
		Loc:   nodes.Loc{Start: start, End: p.prev.End},
		Value: value,
		Array: array,
	}, nil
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

	// frame_extent: frame_start | BETWEEN frame_start AND frame_end
	if _, ok := p.match(kwBETWEEN); ok {
		startBound, err := p.parseFrameBound()
		if err != nil {
			return nil, err
		}
		frame.Start = startBound
		if _, err := p.expect(kwAND); err != nil {
			return nil, err
		}
		endBound, err := p.parseFrameBound()
		if err != nil {
			return nil, err
		}
		frame.End = endBound
	} else {
		// Single frame_start
		startBound, err := p.parseFrameBound()
		if err != nil {
			return nil, err
		}
		frame.Start = startBound
	}

	frame.Loc.End = p.prev.End
	return frame, nil
}

// parseFrameBound parses a window frame bound.
func (p *Parser) parseFrameBound() (*nodes.WindowFrameBound, error) {
	start := p.pos()
	bound := &nodes.WindowFrameBound{Loc: nodes.Loc{Start: start}}

	if p.cur.Type == kwCURRENT {
		// CURRENT ROW is both words: `ROWS BETWEEN CURRENT AND ...` is a 1064.
		p.advance()
		if _, err := p.expect(kwROW); err != nil {
			return nil, err
		}
		bound.Type = nodes.BoundCurrentRow
	} else if p.cur.Type == kwUNBOUNDED {
		p.advance()
		if _, ok := p.match(kwPRECEDING); ok {
			bound.Type = nodes.BoundUnboundedPreceding
		} else if _, ok := p.match(kwFOLLOWING); ok {
			bound.Type = nodes.BoundUnboundedFollowing
		} else {
			return nil, &ParseError{
				Message:  "expected PRECEDING or FOLLOWING after UNBOUNDED",
				Position: p.cur.Loc,
			}
		}
	} else {
		// win_interval PRECEDING | win_interval FOLLOWING, where win_interval is
		// an integer, a decimal, a parameter marker, UNBOUNDED or INTERVAL expr
		// date_unit -- and no other expression, so `ROWS UNCOMMITTED PRECEDING`
		// and `ROWS a PRECEDING` are 1064s.
		//
		// Ref: win_interval in sql_parser_mysql_mode.y (v4.3.5_CE_BP6, lines
		// 2567-2593).
		var expr nodes.ExprNode
		var err error
		switch p.cur.Type {
		case kwINTERVAL:
			expr, err = p.parseIntervalExpr()
		case tokICONST, tokFCONST, '?':
			expr, err = p.parsePrimaryExpr()
		default:
			return nil, p.syntaxErrorAtCur()
		}
		if err != nil {
			return nil, err
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		bound.Offset = expr
		if _, ok := p.match(kwPRECEDING); ok {
			bound.Type = nodes.BoundPreceding
		} else if _, ok := p.match(kwFOLLOWING); ok {
			bound.Type = nodes.BoundFollowing
		} else {
			return nil, &ParseError{
				Message:  "expected PRECEDING or FOLLOWING",
				Position: p.cur.Loc,
			}
		}
	}

	bound.Loc.End = p.prev.End
	return bound, nil
}

// parseTrimFunc parses TRIM's argument list, after the '('. A direction is
// carried in the name (TRIM_LEADING, TRIM_TRAILING, TRIM_BOTH) and Args are
// [remstr, str], or [str] when no remstr is written, which trims spaces.
//
// Ref: parameterized_trim in sql_parser_mysql_mode.y (v4.3.5_CE_BP6):
//
//	expr | expr FROM expr | {BOTH | LEADING | TRAILING} expr FROM expr
//	| {BOTH | LEADING | TRAILING} FROM expr
//
// A direction always takes FROM, so TRIM(LEADING 'x') is a 1064.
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
		if fc.Name == "TRIM" {
			// No direction keyword: TRIM(remstr FROM str). The engine keeps
			// this form as-is in stored bodies — trim(' x' from 'axa'), not
			// a comma-argument call (oracle 8.0.32 + 5.7.25) — so mark it
			// for the deparser the same way the directional forms are.
			fc.Name = "TRIM_FROM"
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

// normalizeTimeUnit uppercases unit.
//
// MySQL also takes the eight SQL_TSI_ synonyms (SQL_TSI_SECOND ... SQL_TSI_YEAR)
// wherever a unit goes and folds them to the plain unit. OceanBase does not: its
// date_unit in sql_parser_mysql_mode.y (v4.3.5_CE_BP6) lists the twenty plain
// units and no SQL_TSI_ one, and every unit position reads date_unit, so 4.3.5.6
// answers 1064 for a SQL_TSI_ unit in TIMESTAMPDIFF, TIMESTAMPADD, EXTRACT,
// DATE_ADD and its family, INTERVAL arithmetic and a window frame
// (sqlTSIUnitCases). The words stay unreserved there, so they still name columns.
func normalizeTimeUnit(unit string) string {
	return strings.ToUpper(unit)
}

// parseTimeUnitKeyword parses a bare temporal-unit keyword and returns it as
// a normalized KeywordArg. The engine lexes the unit as a keyword token —
// quoted identifiers and string literals are syntax errors in this position
// (oracle 8.0.32 + 5.7.25, and 4.3.5.6) — so only keyword tokens are accepted;
// all valid units are registered keywords.
//
// Every position takes the full unit set, compound units included. MySQL limits
// TIMESTAMPDIFF and TIMESTAMPADD to the nine simple units (interval_time_stamp in
// sql_yacc.yy) and answers 1064 for TIMESTAMPDIFF(DAY_HOUR, ...), but OceanBase's
// timestamp_params reads the same date_unit as EXTRACT and INTERVAL
// (sql_parser_mysql_mode.y, v4.3.5_CE_BP6), and 4.3.5.6 parses DAY_HOUR,
// YEAR_MONTH and MINUTE_SECOND there (sqlTSIUnitCases).
func (p *Parser) parseTimeUnitKeyword() (*nodes.KeywordArg, error) {
	if p.cur.Type < 700 {
		return nil, &ParseError{Message: "expected time unit keyword", Position: p.cur.Loc}
	}
	tok := p.advance()
	unit := normalizeTimeUnit(tok.Str)
	if !isValidIntervalUnit(unit) {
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
	unit, err := p.parseTimeUnitKeyword()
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
// literals — is a syntax error (oracle 8.0.32 + 5.7.25).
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

// parseWeightStringFunc parses
//
//	WEIGHT_STRING(expr [AS {CHAR|BINARY}(n)] [LEVEL n [ASC|DESC|REVERSE] [, ...] | LEVEL n - n])
//
// The plain no-suffix form stays a generic FuncCallExpr (its round-trip
// predates this parser and is pinned by tests); AS/LEVEL forms build a
// WeightStringExpr. AS BINARY(n) is not stored by the engine — it desugars
// to weight_string(cast(expr as char(n) charset binary)) (oracle 8.0.32 +
// 5.7.25), so the parser produces that shape directly. LEVEL is the MySQL
// 5.7 clause, which OceanBase keeps where MySQL 8.0 removed it; 5.7 stores
// a plain level list such as "level 1 desc", with ASC dropped and ranges
// collapsed.
//
// OceanBase's grammar has opt_ws_levels on the plain and AS CHAR(n) arms
// only, and its range is two bare numbers, so LEVEL after AS BINARY(n) and
// a range whose first number carries ASC, DESC or REVERSE are both 1064
// (measured on OceanBase 4.3.5.6).
//
// Ref: the WEIGHT_STRING arms of func_expr, opt_ws_levels and
// ws_level_range in src/sql/parser/sql_parser_mysql_mode.y
// (oceanbase/oceanbase v4.3.5_CE_BP6);
// https://dev.mysql.com/doc/refman/5.7/en/string-functions.html#function_weight-string
func (p *Parser) parseWeightStringFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	// Completion parity with the generic argument path.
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

	if isBareInterval(arg) {
		return nil, p.syntaxErrorAtCur()
	}

	// WEIGHT_STRING(expr, INTNUM, INTNUM, INTNUM, INTNUM): the engine's
	// internal five-argument form, which its own SHOW CREATE prints as
	// weight_string(`s`,0,4,64,0), and which a user may write too without the
	// AS/LEVEL suffixes. It stays a generic call, as the plain form does.
	if p.cur.Type == ',' {
		args := []nodes.ExprNode{arg}
		for i := 0; i < 4; i++ {
			if p.cur.Type != ',' {
				return nil, p.syntaxErrorAtCur()
			}
			p.advance()
			if p.cur.Type != tokICONST {
				return nil, &ParseError{Message: "expected WEIGHT_STRING parameter", Position: p.cur.Loc}
			}
			tok := p.advance()
			args = append(args, &nodes.IntLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: tok.Ival, Text: tok.Str})
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		fc.Args = args
		fc.Loc.End = p.prev.End
		return fc, nil
	}

	ws := &nodes.WeightStringExpr{Loc: fc.Loc, Expr: arg}
	asBinary := false

	if p.cur.Type == kwAS {
		p.advance()
		var typeName string
		switch p.cur.Type {
		case kwCHAR, kwCHARACTER:
			// CHARACTER is a spelling of CHAR_SYM (MySQL-compatible grammar),
			// so WEIGHT_STRING('x' AS CHARACTER(1)) parses on OceanBase (MySQL
			// mode) as WEIGHT_STRING('x' AS CHAR(1)) does.
			typeName = "CHAR"
		case kwBINARY:
			typeName = "BINARY"
		default:
			return nil, &ParseError{Message: "expected CHAR or BINARY", Position: p.cur.Loc}
		}
		typeTok := p.advance()
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		// The length is an integer that fits 63 bits: OceanBase 4.3.5 answers 1064
		// for AS CHAR(9223372036854775808).
		if !p.cur.isInt64() {
			return nil, &ParseError{Message: "expected length", Position: p.cur.Loc}
		}
		if p.cur.Ival < 1 {
			// The engine requires N >= 1: WEIGHT_STRING('x' AS CHAR(0)) is a
			// 1064 syntax error (oracle 8.0.32 + 5.7.25).
			return nil, &ParseError{Message: "WEIGHT_STRING AS length must be at least 1", Position: p.cur.Loc}
		}
		lenTok := p.advance()
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		dt := &nodes.DataType{
			Loc:    nodes.Loc{Start: typeTok.Loc, End: p.prev.End},
			Name:   typeName,
			Length: int(lenTok.Ival),
		}
		ws.AsChar = dt
		if typeName == "BINARY" {
			// OceanBase 4.3.5.6 stores WEIGHT_STRING(expr AS BINARY(n)) as
			// weight_string(expr,0,n,64,1) rather than MySQL's CAST wrapper.
			asBinary = true
			ws.AsBinary = true
		}
	}

	// AS BINARY(n) takes no LEVEL: the ')' expected below then refuses it at
	// the LEVEL token.
	if p.cur.Type == kwLEVEL && !asBinary {
		p.advance()
		for {
			if p.cur.Type != tokICONST {
				return nil, &ParseError{Message: "expected level number", Position: p.cur.Loc}
			}
			lvTok := p.advance()
			// The engine clamps out-of-range levels rather than rejecting:
			// LEVEL 0 stores as level 1 (oracle 5.7.25). The collation-max
			// upper clamp (LEVEL 7 also stored level 1 on a single-level
			// collation) is collation-dependent and stays a flagged
			// user-form residual.
			lvNum := int(lvTok.Ival)
			if lvNum < 1 {
				lvNum = 1
			}
			level := nodes.WeightStringLevel{Level: lvNum}
			// Grammar: n [ASC|DESC] [REVERSE] — direction first, then an
			// optional REVERSE (LEVEL 1 DESC REVERSE stores as
			// "level 1 desc reverse"; REVERSE DESC is a 1064 and ASC
			// normalizes away — oracle 5.7.25).
			flagged := false
			switch p.cur.Type {
			case kwASC:
				p.advance() // ASC is the default; normalize away
				flagged = true
			case kwDESC:
				p.advance()
				level.Desc = true
				flagged = true
			}
			if p.cur.Type == kwREVERSE {
				p.advance()
				level.Reverse = true
				flagged = true
			}
			ws.Levels = append(ws.Levels, level)
			// Range form LEVEL n - m: expand to the full list. Weight levels
			// are 1..6 per the MySQL reference (no collation has more), so
			// the expansion is capped — an absurd range like LEVEL 1 - 1e18
			// parses without materializing entries beyond the domain. A range
			// is two bare numbers, so a written ASC ends the item like DESC
			// and REVERSE do, and the '-' after it is refused below.
			if len(ws.Levels) == 1 && !flagged && p.cur.Type == '-' {
				p.advance()
				if p.cur.Type != tokICONST {
					return nil, &ParseError{Message: "expected level number", Position: p.cur.Loc}
				}
				hiTok := p.advance()
				const maxWeightLevels = 6
				for l := level.Level + 1; l <= int(hiTok.Ival) && len(ws.Levels) < maxWeightLevels; l++ {
					ws.Levels = append(ws.Levels, nodes.WeightStringLevel{Level: l})
				}
				break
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

	if ws.AsChar == nil && !asBinary && len(ws.Levels) == 0 {
		// Plain WEIGHT_STRING(expr) — keep the generic function-call shape.
		fc.Args = append(fc.Args, arg)
		fc.Loc.End = p.prev.End
		return fc, nil
	}
	ws.Loc.End = p.prev.End
	return ws, nil
}

// parseGroupConcatFunc parses GROUP_CONCAT([DISTINCT] expr [, expr ...] [ORDER BY ...] [SEPARATOR str]).
func (p *Parser) parseGroupConcatFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	// Parse arguments. The grammar takes an expr_list, so group_concat() is a
	// syntax error (OceanBase 4.3.5: 1064).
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

	// SEPARATOR STRING_VALUE (opt_separator, sql_parser_mysql_mode.y:3975),
	// which the lexer folds adjacent quoted strings into. No other expression
	// stands for it: OceanBase 4.3.5 answers 1064 for SEPARATOR 1, N's',
	// _utf8mb4's', 0x41, ? and @v.
	if p.cur.Type == kwSEPARATOR {
		p.advance()
		if p.cur.Type != tokSCONST {
			return nil, p.syntaxErrorAtCur()
		}
		strTok := p.advance()
		lit := &nodes.StringLit{Loc: nodes.Loc{Start: strTok.Loc, End: strTok.End}, Value: strTok.Str}
		p.foldAdjacentStringLits(lit)
		fc.Separator = lit
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	// The production ends in an optional windowing clause, so the call takes a
	// window: OceanBase 4.3.5 parses `group_concat(c1) over ()` and answers 1235, the
	// unsupported-feature error, after it.
	return p.finishFuncCall(fc, true)
}

// subqueryHeadOutcome classifies what a '(' run that looked like a query
// expression (isQueryExpressionStart) actually turned out to be.
type subqueryHeadOutcome int

const (
	// subqueryHeadClosed: the query expression parsed and the next token is
	// ')' — plain subquery parens. The caller consumes the ')' and owns the
	// Loc fixups.
	subqueryHeadClosed subqueryHeadOutcome = iota
	// subqueryHeadOperand: the query expression parsed but more tokens follow
	// inside the parens — the subquery heads a scalar expression
	// (`((SELECT ...) = 0)`) or list. The caller resumes the infix loop.
	subqueryHeadOperand
	// subqueryHeadScalar: the query parse failed on a head nested behind
	// extra parens — a scalar paren layer wraps a subquery-headed expression
	// (`(((SELECT 1) = 0))`). The scan has been rewound; the caller reparses
	// as a scalar expression. The discarded speculative error accompanies
	// this outcome (see parseSubqueryHead) for furthest-error reporting.
	subqueryHeadScalar
)

// furthestErr picks the error that made it furthest into the input — the
// standard heuristic when two alternative parses of the same region both
// fail. Used to keep error positions truthful when a rewound speculative
// query parse failed DEEPER than the scalar reparse does (e.g.
// `((SELECT 1) UNION (SELECT 2 FROM))`: the speculation reports the real
// mistake after FROM, while the scalar reparse only gets as far as UNION).
func furthestErr(reparse, speculative error) error {
	rp, ok1 := reparse.(*ParseError)
	sp, ok2 := speculative.(*ParseError)
	if ok1 && ok2 && sp.Position > rp.Position {
		return speculative
	}
	return reparse
}

// parseSubqueryHead speculatively parses the query expression behind a '('
// run that isQueryExpressionStart matched, and classifies the result. Only
// tokens PAST the query expression distinguish `((SELECT 1))` from
// `((SELECT 1) = 0)` from `(((SELECT 1) = 0))`, so the parse must be
// speculative when the query-primary head is nested behind more parens:
// on failure there, the scan (and the completion collect latch — see
// scanState) is rewound and the caller re-reads the run as a scalar
// expression, peeling one paren per recursion level. When the head token
// itself is the query primary there is nothing to unwrap, so a parse error
// is a real subquery syntax error and is returned at its true position.
func (p *Parser) parseSubqueryHead() (*nodes.SubqueryExpr, subqueryHeadOutcome, error) {
	nested := p.cur.Type == '('
	var save scanState
	if nested {
		save = p.saveScan() // only the nested-head failure path rewinds
	}
	sub, err := p.parseSubqueryExpr()
	switch {
	case err == nil && p.cur.Type == ')':
		return sub, subqueryHeadClosed, nil
	case err == nil && nested && p.prev.Type == ')':
		// The query expression ended at a closing paren and more tokens
		// follow: the parenthesized subquery is a scalar operand.
		sub.Loc.End = p.prev.End
		return sub, subqueryHeadOperand, nil
	case err == nil:
		// Trailing tokens after a query expression that did NOT end at its
		// own ')': a BARE head — `(TABLE t = 1)`, `(VALUES ROW(1) = 1)` — or
		// unparenthesized trailing clauses — `((SELECT 1) LIMIT 1 = 1)`,
		// `((SELECT 1) ORDER BY 1 DESC = 1)`. MySQL rejects these forms
		// (1064 on 8.0.32 and 5.7.25; the legal spellings are
		// `((SELECT 1)) = 1` and `(((SELECT 1) LIMIT 1) = 1)`). Keep the
		// pre-fix hard ')' expectation and error position.
		//
		// The operand gate above (prev == ')') is a deliberate harmless
		// SUPERSET: it also matches the closing paren of a right set-op ARM,
		// so `((SELECT 1) UNION (SELECT 2) = 1)` parses here even though the
		// engine 1064s it (both versions). The accepted parse deparses to the
		// legal extra-wrapped spelling, and readbacks never contain the raw
		// form, so nothing invalid round-trips.
		_, errP := p.expect(')')
		return nil, 0, errP
	case isNestingError(err):
		// A nesting error ends the parse. Retrying the scalar reading would
		// repeat both readings at every enclosing '(', which takes time
		// exponential in the depth, since parseSelectWithParens does not
		// record a nesting error.
		return nil, 0, err
	case nested:
		// Rewind and let the caller reparse as a scalar expression. The
		// discarded error rides along with the scalar outcome (it is NOT a
		// failure): if the reparse also fails, the caller reports whichever
		// error lies further into the input.
		p.restoreScan(save)
		return nil, subqueryHeadScalar, err
	default:
		return nil, 0, err
	}
}

// parseParenExpr parses a parenthesized expression or subquery.
func (p *Parser) parseParenExpr() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume '('

	var expr nodes.ExprNode
	var specErr error // discarded speculative error (subqueryHeadScalar only)
	// Check for subquery. isQueryExpressionStart scans past a leading run of
	// '(' to the innermost head, so `((SELECT ...` lands here whether the
	// parens wrap a query expression — `((SELECT 1))`, `((SELECT 1) UNION
	// (SELECT 2))` — or a scalar expression whose first primary is a
	// parenthesized subquery — `((SELECT 1) = 0)`, `(((SELECT 1) = 0))`.
	if p.isQueryExpressionStart() {
		subStart := p.pos()
		sub, outcome, err := p.parseSubqueryHead()
		if outcome == subqueryHeadScalar {
			specErr = err
		} else if err != nil {
			return nil, err
		}
		switch outcome {
		case subqueryHeadClosed:
			// Plain parenthesized query expression `(SELECT ...)`.
			p.advance()
			sub.Loc.Start = start
			sub.Loc.End = p.prev.End
			return sub, nil
		case subqueryHeadOperand:
			// The query expression is the LEFT operand of a scalar expression
			// inside the parens — `((SELECT ...) = 0)`, `(((SELECT ...)) + 1)`
			// — or the first item of a row constructor `((SELECT ...), 2)`.
			// MySQL 8.0.32 and 5.7.25 both accept every binary operator here
			// (oracle-probed; the stock sys.metrics view stores this shape).
			// Resume the infix loop with the subquery as the parsed primary
			// and fall through to the shared row-constructor / ')' handling.
			expr, err = p.parseInfixExprPrec(sub, subStart, precAssign, precJsonAccess)
			if err != nil {
				return nil, err
			}
		default: // subqueryHeadScalar
			// The paren run was not a query expression after all: a scalar
			// paren layer wraps a subquery-headed expression, e.g. the
			// `(((SELECT 1) = 0))` shape. The scan was rewound; expr stays
			// nil and the shared scalar parse below re-reads the content —
			// the recursion (parsePrimaryExpr → this function) peels exactly
			// one paren per level and re-decides, so it terminates, and the
			// innermost level reports real subquery syntax errors at their
			// true position.
		}
	}
	if expr == nil {
		var err error
		expr, err = p.parseExpr()
		if err != nil {
			return nil, furthestErr(err, specErr)
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
	}

	if p.cur.Type == ',' {
		if err := checkRowItem(expr, start+1); err != nil {
			return nil, err
		}
		row := &nodes.RowExpr{Loc: nodes.Loc{Start: start}, Items: []nodes.ExprNode{expr}}
		for p.cur.Type == ',' {
			p.advance()
			item, err := p.parseRowItem()
			if err != nil {
				return nil, furthestErr(err, specErr)
			}
			row.Items = append(row.Items, item)
		}
		if _, err := p.expect(')'); err != nil {
			return nil, furthestErr(err, specErr)
		}
		row.Loc.End = p.prev.End
		return row, nil
	}

	if _, err := p.expect(')'); err != nil {
		return nil, furthestErr(err, specErr)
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

	// Optional trailing ARRAY for multi-valued functional indexes (8.0.17+):
	// CAST(expr AS type ARRAY). Maps to the grammar's opt_array_cast. ARRAY is a
	// non-reserved keyword, consumed only in this cast-target position.
	isArray := false
	if _, ok := p.match(kwARRAY); ok {
		isArray = true
	}

	// sys_view_cast_opt: OceanBase's IGNORE after the target type, which turns a
	// value that cannot be converted into the default instead of an error.
	ignore := false
	if _, ok := p.match(kwIGNORE); ok {
		ignore = true
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	return &nodes.CastExpr{
		Loc:      nodes.Loc{Start: start, End: p.prev.End},
		Expr:     expr,
		TypeName: dt,
		Array:    isArray,
		Ignore:   ignore,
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

	// Parse the unit keyword. EXTRACT accepts the full interval-unit set,
	// including compound units (DAY_HOUR, YEAR_MONTH, ...), which are
	// reserved keywords — so this must accept keyword tokens, not
	// identifiers (oracle 8.0.32 + 5.7.25: extract(day_hour from ...) is
	// the engine-stored form).
	unit, err := p.parseTimeUnitKeyword()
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
		// charset_name is ident_or_text | BINARY_SYM (MySQL-compatible
		// grammar): an identifier, a string literal, or the reserved word
		// BINARY, so CONVERT(x USING BINARY) parses on OceanBase (MySQL mode).
		conv.CharsetQuoted = p.cur.Type == tokSCONST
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
	low, err := p.parseExprPrec(precBitOr)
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

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	inExpr := &nodes.InExpr{
		Loc:  nodes.Loc{Start: start},
		Not:  not,
		Expr: left,
	}

	// Check for subquery. Speculative for the same reason as parseParenExpr:
	// `IN ((SELECT ...))` is a table subquery, but the same leading tokens may
	// open a VALUE list instead — `IN ((SELECT 1) = 1)`, `IN ((SELECT 1), 2)`,
	// `IN (((SELECT 1) = 1))` (all accepted by MySQL 8.0.32 and 5.7.25).
	var specErr error // discarded speculative error (subqueryHeadScalar only)
	if p.isQueryExpressionStart() {
		subStart := p.pos()
		sub, outcome, err := p.parseSubqueryHead()
		if outcome == subqueryHeadScalar {
			specErr = err
		} else if err != nil {
			return nil, err
		}
		switch outcome {
		case subqueryHeadClosed:
			// Table subquery: `x IN (SELECT ...)` / `x IN ((SELECT ...))`.
			p.advance()
			inExpr.Select = sub.Select
			inExpr.Loc.End = p.prev.End
			return inExpr, nil
		case subqueryHeadOperand:
			// The query expression starts the first VALUE-LIST element:
			// resume the infix loop for that element and seed the shared
			// value-list loop below with it.
			first, err := p.parseInfixExprPrec(sub, subStart, precAssign, precJsonAccess)
			if err != nil {
				return nil, err
			}
			inExpr.List = append(inExpr.List, first)
		default: // subqueryHeadScalar
			// A scalar paren layer wraps the subquery-headed first element,
			// e.g. `IN (((SELECT 1) = 1))`; the scan was rewound — parse as
			// an ordinary value list below.
		}
	}

	// Value list; may already be seeded with a subquery-headed first element.
	for len(inExpr.List) == 0 || p.cur.Type == ',' {
		if len(inExpr.List) > 0 {
			p.advance() // consume ','
		}
		val, err := p.parseExpr()
		if err != nil {
			return nil, furthestErr(err, specErr)
		}
		if val == nil {
			return nil, p.syntaxErrorAtCur()
		}
		inExpr.List = append(inExpr.List, val)
	}

	if _, err := p.expect(')'); err != nil {
		return nil, furthestErr(err, specErr)
	}

	inExpr.Loc.End = p.prev.End
	return inExpr, nil
}

// parseLikeExpr parses [NOT] LIKE pattern [ESCAPE escape_char].
func (p *Parser) parseLikeExpr(left nodes.ExprNode, start int) (nodes.ExprNode, error) {
	not := false
	if _, ok := p.match(kwNOT); ok {
		not = true
	}
	p.advance() // consume LIKE

	pattern, err := p.parseExprPrec(precCollate)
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
		esc, err := p.parseExprPrec(precCollate)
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

	pattern, err := p.parseExprPrec(precBitOr)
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
	// comma tells them apart: OceanBase 4.3.5 parses `select a + interval (1) day from t`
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
	// are registered as reserved keywords. A SQL_TSI_ synonym is not a unit
	// here (see normalizeTimeUnit), and the error is at the unit, where
	// OceanBase reports it.
	unitStart := p.pos()
	unit, _, err := p.parseKeywordOrIdent()
	if err != nil {
		return nil, err
	}

	upper := normalizeTimeUnit(unit)
	if !isValidIntervalUnit(upper) {
		return nil, &ParseError{
			Position: unitStart,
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

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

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

	if _, err := p.expect(')'); err != nil {
		return nil, err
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

	right, err := p.parseExprPrec(precCollate)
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

// parseArrayLiteral parses func_expr's '[' expr_list ']' arm. The engine
// builds the same T_FUN_SYS_ARRAY node ARRAY(expr_list) does, so this is that
// call's AST shape and deparses as array(...).
func (p *Parser) parseArrayLiteral() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume '['

	args, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	for _, arg := range args {
		// A bare INTERVAL is an operand of date arithmetic, not an
		// expression of its own, as in the ordinary argument path.
		if isBareInterval(arg) {
			return nil, p.syntaxErrorAtCur()
		}
	}
	if _, err := p.expect(']'); err != nil {
		return nil, err
	}
	return &nodes.FuncCallExpr{
		Loc:       nodes.Loc{Start: start, End: p.prev.End},
		Name:      "ARRAY",
		Args:      args,
		HasParens: true,
	}, nil
}

// parseArrayAggFunc parses ARRAY_AGG(opt_distinct expr order_by_opt_null),
// the aggregate whose own arm carries an ORDER BY. The '(' has already been
// consumed.
func (p *Parser) parseArrayAggFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	q, err := p.parseAggQuantifier(quantDistinct)
	if err != nil {
		return nil, err
	}
	fc.Quantifier = q

	arg, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if arg == nil || isBareInterval(arg) {
		return nil, p.syntaxErrorAtCur()
	}
	fc.Args = append(fc.Args, arg)

	if p.cur.Type == kwORDER {
		p.advance()
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		items, err := p.parseArrayAggOrderByList()
		if err != nil {
			return nil, err
		}
		fc.OrderBy = items
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return p.finishFuncCall(fc, true)
}

// parseArrayAggOrderByList parses order_by_opt_null's sort list: an ORDER BY
// item may carry NULLS FIRST or NULLS LAST, which ORDER BY elsewhere does not.
func (p *Parser) parseArrayAggOrderByList() ([]*nodes.OrderByItem, error) {
	var items []*nodes.OrderByItem
	for {
		start := p.pos()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if expr == nil || isBareInterval(expr) {
			return nil, p.syntaxErrorAtCur()
		}
		item := &nodes.OrderByItem{Loc: nodes.Loc{Start: start}, Expr: expr}
		if _, ok := p.match(kwDESC); ok {
			item.Direction = nodes.OrderDirectionDesc
			item.Desc = true
		} else if _, ok := p.match(kwASC); ok {
			item.Direction = nodes.OrderDirectionAsc
		}
		if p.cur.Type == kwNULLS {
			p.advance()
			switch p.cur.Type {
			case kwFIRST:
				p.advance()
				v := true
				item.NullsFirst = &v
			case kwLAST:
				p.advance()
				v := false
				item.NullsFirst = &v
			default:
				return nil, p.syntaxErrorAtCur()
			}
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
// Ref: OceanBase 4.3.5 sql_parser_mysql_mode.y: expr's ROW '(' expr_list ',' expr ')'.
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
	return nil
}

// parseDefaultExpr parses DEFAULT(col_name) in an expression. Bare DEFAULT
// belongs to expr_or_default and set_expr_or_default alone; see
// parseExprOrDefault.
func (p *Parser) parseDefaultExpr() (nodes.ExprNode, error) {
	if p.peekNext().Type != '(' {
		return nil, p.syntaxErrorAtCur()
	}
	start := p.pos()
	p.advance() // consume DEFAULT

	de := &nodes.DefaultExpr{Loc: nodes.Loc{Start: start}}

	p.advance() // consume '('
	col, _, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}
	de.Column = col
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	de.Loc.End = p.prev.End
	return de, nil
}

// parseExprOrDefault parses expr_or_default: bare DEFAULT, or an expression.
func (p *Parser) parseExprOrDefault() (nodes.ExprNode, error) {
	if p.cur.Type == kwDEFAULT && p.peekNext().Type != '(' {
		tok := p.advance()
		return &nodes.DefaultExpr{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}}, nil
	}
	return p.parseExpr()
}

// parseComplexStringLiteral parses complex_string_literal (sql_parser_mysql_mode.y,
// lines 1083-1115): STRING_VALUE or charset_introducer STRING_VALUE (including N”).
func (p *Parser) parseComplexStringLiteral() (*nodes.StringLit, error) {
	switch {
	case p.cur.Type == tokSCONST:
		tok := p.advance()
		lit := &nodes.StringLit{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Value: tok.Str}
		p.foldAdjacentStringLits(lit)
		return lit, nil
	case p.atNationalString():
		nTok := p.advance()
		strTok := p.advance()
		lit := &nodes.StringLit{
			Loc:      nodes.Loc{Start: nTok.Loc, End: strTok.End},
			Value:    strTok.Str,
			National: true,
		}
		p.foldAdjacentStringLits(lit)
		return lit, nil
	case p.cur.Type == tokIDENT && isCharsetIntroducer(p.cur.Str) && !p.backtickQuotedAt(p.cur.Loc) && p.peekNext().Type == tokSCONST:
		charsetTok := p.advance()
		strTok := p.advance()
		lit := &nodes.StringLit{
			Loc:     nodes.Loc{Start: charsetTok.Loc, End: strTok.End},
			Value:   strTok.Str,
			Charset: charsetTok.Str,
		}
		p.foldAdjacentStringLits(lit)
		return lit, nil
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// parseArrayLambdaFunc parses `(lambda_expr, expr_list)` after the opening '('
// of ARRAY_MAP, ARRAY_FIRST, ARRAY_SORTBY or ARRAY_FILTER.
//
// Ref: lambda_expr and lambda_expr_params in sql_parser_mysql_mode.y
// (v4.3.5_CE_BP6, lines 3563-3625).
func (p *Parser) parseArrayLambdaFunc(fc *nodes.FuncCallExpr) (nodes.ExprNode, error) {
	lambdaStart := p.pos()
	var params []string
	if p.cur.Type == '(' {
		p.advance()
		for {
			name, _, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			params = append(params, name)
			if p.cur.Type != ',' {
				break
			}
			p.advance()
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	} else {
		name, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		params = []string{name}
	}
	if _, err := p.expect(tokJsonExtract); err != nil {
		return nil, err
	}
	body, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if body == nil {
		return nil, p.syntaxErrorAtCur()
	}
	fc.Args = append(fc.Args, &nodes.LambdaExpr{
		Loc:    nodes.Loc{Start: lambdaStart, End: p.prev.End},
		Params: params,
		Body:   body,
	})
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	rest, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	fc.Args = append(fc.Args, rest...)
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	fc.Loc.End = p.prev.End
	return fc, nil
}

// funcTakesExprAsList reports whether a function call uses opt_expr_as_list
// (`function_name (...)`, `relation_name . function_name (...)` or
// `id_dot_id (...)` in sql_parser_mysql_mode.y, lines 3311-3355), where each
// argument may carry `[AS] column_label | STRING_VALUE`.
func funcTakesExprAsList(builtin bool, upperName string, nameTok Token) bool {
	if !builtin {
		return true
	}
	if functionNameKeywords[strings.ToLower(upperName)] {
		return true
	}
	if nameTok.Type != tokIDENT {
		return false
	}
	if requiresFuncArgs[upperName] {
		return false
	}
	if _, ok := fixedFuncArity[upperName]; ok {
		return false
	}
	if _, ok := windowFuncArity[upperName]; ok {
		return false
	}
	if _, ok := aggArgSpecs[upperName]; ok {
		return false
	}
	switch upperName {
	case "VECTOR_DISTANCE", "VECTOR_SIMILARITY", "LISTAGG",
		"PERCENTILE_CONT", "PERCENTILE_DISC",
		"CALC_PARTITION_ID", "SPLIT", "CONTAINS",
		"POINT", "GEOMETRYCOLLECTION", "GEOMCOLLECTION":
		return false
	}
	return true
}

// parseFuncArgOptAlias reads the optional `[AS] column_label | STRING_VALUE` of
// expr_with_opt_alias (sql_parser_mysql_mode.y, lines 822-865). `t.*` takes no
// alias there (`table.* as label is invalid`).
func (p *Parser) parseFuncArgOptAlias(arg nodes.ExprNode, argStart int) (nodes.ExprNode, error) {
	starCol := false
	if ref, ok := arg.(*nodes.ColumnRef); ok && ref.Star {
		starCol = true
	}
	var alias string
	switch {
	case p.cur.Type == kwAS:
		p.advance()
		if starCol {
			return nil, p.syntaxErrorAtCur()
		}
		if p.cur.Type == tokSCONST {
			alias = p.parseStringRun()
		} else {
			var err error
			alias, _, err = p.parseIdent()
			if err != nil {
				return nil, err
			}
		}
	case p.cur.Type == tokSCONST:
		if starCol {
			return nil, p.syntaxErrorAtCur()
		}
		alias = p.parseStringRun()
	case p.isIdentToken() && !p.curIsVariableOrIntroducer():
		if starCol {
			return nil, p.syntaxErrorAtCur()
		}
		var err error
		alias, _, err = p.parseIdent()
		if err != nil {
			return nil, err
		}
	default:
		return arg, nil
	}
	return &nodes.ResTarget{
		Loc:  nodes.Loc{Start: argStart, End: p.prev.End},
		Name: alias,
		Val:  arg,
	}, nil
}

// parseValuesFunc parses VALUES(col_name) used in INSERT ... ON DUPLICATE KEY UPDATE.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/miscellaneous-functions.html#function_values
//
//	VALUES(col_name)
func (p *Parser) parseValuesFunc() (nodes.ExprNode, error) {
	start := p.pos()
	p.advance() // consume VALUES

	// VALUES without '(' is handled elsewhere (e.g., VALUES row constructor in INSERT)
	// Here we handle the function form VALUES(col_name)
	if p.cur.Type != '(' {
		// Not a function call — this shouldn't be reached from parsePrimaryExpr
		// since VALUES without '(' is not a valid expression
		return nil, &ParseError{
			Message:  "expected '(' after VALUES in expression context",
			Position: p.cur.Loc,
		}
	}
	p.advance() // consume '('

	col, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if col == nil {
		return nil, p.syntaxErrorAtCur()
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
