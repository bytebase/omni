package parser

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// parseIdent parses one identifier from the token stream. Accepts:
//   - tokIdent (bare identifier)
//   - tokQuotedIdent (double-quoted identifier)
//   - Any keyword that can be a name (isNameToken)
//
// Returns a ParseError if the current token is none of the above.
func (p *Parser) parseIdent() (ast.Ident, error) {
	switch {
	case p.curIs(tokIdent):
		tok := p.advance()
		return ast.Ident{Name: tok.Str, Quoted: false, Loc: tok.Loc}, nil
	case p.curIs(tokQuotedIdent):
		tok := p.advance()
		return ast.Ident{Name: tok.Str, Quoted: true, Loc: tok.Loc}, nil
	case isNameToken(p.cur.Type):
		// A keyword used as an identifier.
		tok := p.advance()
		return ast.Ident{Name: tok.Str, Quoted: false, Loc: tok.Loc}, nil
	}
	return ast.Ident{}, &ParseError{
		Position: p.cur.Loc.Start, End: p.cur.Loc.End,
		Message: "expected identifier",
	}
}

// parseObjectName parses a dotted object name with 1, 2, or 3 parts:
//
//	table
//	schema.table
//	database.schema.table
//
// database..table leaves the schema out, which is then PUBLIC
// (https://docs.snowflake.com/en/sql-reference/name-resolution).
//
// Starts by parsing one identifier, then greedily consumes up to two more
// dot-separated identifiers if present. Returns *ast.ObjectName with the
// correct parts populated and Loc spanning all parts.
//
// The first part may also be Snowflake's IDENTIFIER(<expr>) literal form —
// USE WAREHOUSE IDENTIFIER($wh), UNDROP TABLE IDENTIFIER(408578) — which is
// captured verbatim as a single (unquoted) Ident part; see
// parseIdentifierFuncPart.
func (p *Parser) parseObjectName() (*ast.ObjectName, error) {
	var first ast.Ident
	var err error
	if p.curIs(kwIDENTIFIER) && p.nextIs('(') {
		first, err = p.parseIdentifierFuncPart(true)
	} else {
		first, err = p.parseIdent()
	}
	if err != nil {
		return nil, err
	}

	if !p.curIs('.') || isIdentifierCall(first) {
		// 1-part name. No other follows IDENTIFIER(...).
		return &ast.ObjectName{
			Name: first,
			Loc:  first.Loc,
		}, nil
	}
	p.advance() // consume first dot

	var second ast.Ident
	if p.curIs('.') {
		second = publicIdent(p.cur)
	} else if second, err = p.parseIdent(); err != nil {
		return nil, err
	}

	if !p.curIs('.') {
		// 2-part name: schema.table.
		return &ast.ObjectName{
			Schema: first,
			Name:   second,
			Loc:    ast.Loc{Start: first.Loc.Start, End: second.Loc.End},
		}, nil
	}
	p.advance() // consume second dot

	third, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	// 3-part name: database.schema.table.
	return &ast.ObjectName{
		Database: first,
		Schema:   second,
		Name:     third,
		Loc:      ast.Loc{Start: first.Loc.Start, End: third.Loc.End},
	}, nil
}

// parseIdentifierFuncPart parses Snowflake's IDENTIFIER(<expr>) name form,
// used wherever an object name is expected with the name supplied as a
// string / session variable / bind / object id:
//
//	USE WAREHOUSE IDENTIFIER($current_wh_name)
//	UNDROP TABLE IDENTIFIER(408578)
//	SELECT * FROM IDENTIFIER('db.sch.t')
//
// The whole construct is captured VERBATIM (source text, including the
// IDENTIFIER keyword and parentheses) as one unquoted Ident part, so
// consumers and deparse round-trip it unchanged.
//
// The argument is a string, a whole number, a variable or a bind, never an
// expression. Where names, it may be a name or $1 too, which an account reads
// in statements such as DROP TABLE.
//
// https://docs.snowflake.com/en/sql-reference/identifier-literal
//
// The caller must have checked cur == kwIDENTIFIER and peekNext == '('.
func (p *Parser) parseIdentifierFuncPart(names bool) (ast.Ident, error) {
	startTok := p.advance() // consume IDENTIFIER
	p.advance()             // consume '('
	switch {
	case p.curIs(tokString) && !p.cur.XPrefix, p.curIs(tokInt),
		p.curIs(tokVariable) && (names || !isAllDigits(p.cur.Str)):
		p.advance() // consume the constant or variable
	case p.curIs('?'), p.curIs(':'):
		if _, err := p.parseBind(); err != nil {
			return ast.Ident{}, err
		}
	case names:
		for parts := 1; ; parts++ {
			if _, err := p.parseIdent(); err != nil {
				return ast.Ident{}, err
			}
			if !p.curIs('.') || parts == 3 {
				break
			}
			p.advance() // consume '.'
		}
	default:
		return ast.Ident{}, p.syntaxErrorAtCur()
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return ast.Ident{}, err
	}
	loc := ast.Loc{Start: startTok.Loc.Start, End: closeTok.Loc.End}
	return ast.Ident{
		Name: p.srcSlice(loc.Start, loc.End),
		Loc:  loc,
	}, nil
}

// ParseObjectName parses an object name from a standalone string. Returns
// the ObjectName and any ParseErrors encountered. Useful for catalog
// lookups, tests, and callers that have a name string but not a token
// stream.
//
// Examples:
//
//	ParseObjectName("my_table")
//	ParseObjectName("schema.table")
//	ParseObjectName(`"My DB".schema."Quoted Table"`)
func ParseObjectName(input string) (*ast.ObjectName, []ParseError) {
	p := &Parser{
		lexer: NewLexer(input),
		input: input,
	}
	p.advance()

	obj, err := p.parseObjectName()
	if err != nil {
		if pe, ok := err.(*ParseError); ok {
			return nil, []ParseError{*pe}
		}
		return nil, []ParseError{{Message: err.Error()}}
	}

	// Check for trailing tokens (should be EOF).
	if !p.curIs(tokEOF) {
		return obj, []ParseError{{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "unexpected token after object name",
		}}
	}

	return obj, nil
}

// checkIdentifierCall refuses a call of IDENTIFIER in an expression whose
// argument, which starts with arg, is not one parseIdentifierFuncPart reads.
func checkIdentifierCall(call *ast.FuncCallExpr, arg Token) error {
	if len(call.Args) == 1 && !arg.XPrefix && !call.Distinct && call.OrderBy == nil {
		switch n := call.Args[0].(type) {
		case *ast.Literal:
			if n.Kind == ast.LitString || n.Kind == ast.LitInt {
				return nil
			}
		case *ast.DollarRef:
			if !n.Positional {
				return nil
			}
		case *ast.BindVariable:
			return nil
		}
	}
	return &ParseError{Position: arg.Loc.Start, End: arg.Loc.End, Message: "syntax error: IDENTIFIER takes one string, number or variable"}
}

// isIdentifierCall reports whether the parser read part from IDENTIFIER(...)
// or TABLE('...'), whose text it keeps as an unquoted name.
func isIdentifierCall(part ast.Ident) bool {
	return !part.Quoted && strings.Contains(part.Name, "(")
}

// WrittenName returns the name that name stands for: itself, or the name in
// the string of IDENTIFIER('...') or TABLE('...').
//
// https://docs.snowflake.com/en/sql-reference/identifier-literal
// https://docs.snowflake.com/en/sql-reference/literals-table
func WrittenName(name *ast.ObjectName) (*ast.ObjectName, error) {
	if !slices.ContainsFunc(name.Parts(), isIdentifierCall) {
		return name, nil
	}
	if name.Database.IsEmpty() && name.Schema.IsEmpty() {
		if text, ok := identifierLiteral(name.Name.Name); ok {
			if written, errs := ParseObjectName(text); len(errs) == 0 && !slices.ContainsFunc(written.Parts(), isIdentifierCall) {
				return written, nil
			}
		}
	}
	return nil, fmt.Errorf("the text of the statement does not say what %s names", name)
}

// identifierLiteral returns the string in the text of an IDENTIFIER('...') or a
// TABLE('...').
func identifierLiteral(call string) (string, bool) {
	_, argument, _ := strings.Cut(strings.TrimSuffix(call, ")"), "(")
	expr, errs := ParseExpr(argument)
	if len(errs) > 0 {
		return "", false
	}
	literal, ok := expr.(*ast.Literal)
	if !ok || literal.Kind != ast.LitString {
		return "", false
	}
	return literal.Value, true
}
