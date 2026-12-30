package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// parseDataType parses a Snowflake data type. Called from type positions
// like CAST(x AS type), CREATE TABLE column definitions, function
// signatures, etc.
//
// Handles all forms from the legacy SnowflakeParser.g4 data_type rule, and the
// types of https://docs.snowflake.com/en/sql-reference/intro-summary-data-types.
func (p *Parser) parseDataType() (*ast.TypeName, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	tok := p.cur

	// No built-in type is qualified, so a dot makes even TEXT.T a user-defined
	// type's name.
	names := p.isIdentToken() && !keywordReserved[tok.Type]
	if names && p.nextIs('.') {
		return p.parseUserType()
	}

	switch {
	// Integer types — no parameters.
	case p.curIs(kwINT), p.curIs(kwINTEGER), p.curIs(kwSMALLINT), p.curIs(kwTINYINT), p.curIs(kwBYTEINT), p.curIs(kwBIGINT):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeInt, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	// Numeric types — optional (precision [, scale]).
	case p.curIs(kwNUMBER), p.curIs(kwNUMERIC), p.curIs(kwDECIMAL):
		p.advance()
		params, endLoc, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		loc := tok.Loc
		if endLoc.End > loc.End {
			loc.End = endLoc.End
		}
		return &ast.TypeName{Kind: ast.TypeNumber, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil

	// DECFLOAT, or DECFLOAT(38) as DESC TABLE prints it. The docs give it no
	// other precision.
	// https://docs.snowflake.com/en/sql-reference/data-types-numeric
	case p.curWord("DECFLOAT"):
		p.advance()
		typ := &ast.TypeName{Kind: ast.TypeDecfloat, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}
		if p.curIs('(') {
			n, err := p.parseTypePrecision()
			if err != nil {
				return nil, err
			}
			typ.Loc.End = p.prev.Loc.End
			if n != 38 {
				return nil, &ParseError{Position: typ.Loc.Start, End: typ.Loc.End, Message: "DECFLOAT takes no precision but 38"}
			}
			typ.Params = []int{n}
		}
		return typ, nil

	// Float types — no parameters. DOUBLE has PRECISION lookahead.
	case p.curIs(kwFLOAT), p.curIs(kwFLOAT4), p.curIs(kwFLOAT8), p.curIs(kwREAL):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeFloat, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	case p.curIs(kwDOUBLE):
		p.advance()
		// Lookahead for PRECISION (comes as tokIdent since it's not a keyword).
		if p.curIsUnquotedWord("PRECISION") {
			precTok := p.advance()
			return &ast.TypeName{
				Kind:      ast.TypeFloat,
				Name:      "DOUBLE PRECISION",
				VectorDim: -1,
				Loc:       ast.Loc{Start: tok.Loc.Start, End: precTok.Loc.End},
			}, nil
		}
		return &ast.TypeName{Kind: ast.TypeFloat, Name: "DOUBLE", VectorDim: -1, Loc: tok.Loc}, nil

	// Boolean.
	case p.curIs(kwBOOLEAN):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeBoolean, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	// Date.
	case p.curIs(kwDATE):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeDate, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	// DateTime — optional (precision).
	case p.curIs(kwDATETIME):
		p.advance()
		params, endLoc, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		loc := tok.Loc
		if endLoc.End > loc.End {
			loc.End = endLoc.End
		}
		return &ast.TypeName{Kind: ast.TypeDateTime, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil

	// Time — optional (precision).
	case p.curIs(kwTIME):
		p.advance()
		params, endLoc, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		loc := tok.Loc
		if endLoc.End > loc.End {
			loc.End = endLoc.End
		}
		return &ast.TypeName{Kind: ast.TypeTime, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil

	// Timestamp variants — optional (precision).
	case p.curIs(kwTIMESTAMP):
		return p.parseTimestampType(ast.TypeTimestamp, tok)
	case p.curIs(kwTIMESTAMP_LTZ):
		return p.parseTimestampType(ast.TypeTimestampLTZ, tok)
	case p.curIs(kwTIMESTAMP_NTZ):
		return p.parseTimestampType(ast.TypeTimestampNTZ, tok)
	case p.curIs(kwTIMESTAMP_TZ):
		return p.parseTimestampType(ast.TypeTimestampTZ, tok)

	// Char types — optional (length). Lookahead for VARYING → TypeVarchar.
	case p.curIs(kwCHAR), p.curIs(kwNCHAR):
		p.advance()
		// Lookahead for VARYING (comes as tokIdent).
		if p.curIsUnquotedWord("VARYING") {
			varyTok := p.advance()
			name := tok.Str + " VARYING"
			params, endLoc, err := p.parseOptionalTypeParams()
			if err != nil {
				return nil, err
			}
			loc := ast.Loc{Start: tok.Loc.Start, End: varyTok.Loc.End}
			if endLoc.End > loc.End {
				loc.End = endLoc.End
			}
			return &ast.TypeName{Kind: ast.TypeVarchar, Name: name, Params: params, VectorDim: -1, Loc: loc}, nil
		}
		params, endLoc, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		loc := tok.Loc
		if endLoc.End > loc.End {
			loc.End = endLoc.End
		}
		return &ast.TypeName{Kind: ast.TypeChar, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil

	case p.curIs(kwCHARACTER):
		p.advance()
		params, endLoc, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		loc := tok.Loc
		if endLoc.End > loc.End {
			loc.End = endLoc.End
		}
		return &ast.TypeName{Kind: ast.TypeChar, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil

	// Varchar-family types — optional (length).
	case p.curIs(kwVARCHAR), p.curIs(kwNVARCHAR), p.curIs(kwNVARCHAR2), p.curIs(kwSTRING), p.curIs(kwTEXT):
		p.advance()
		params, endLoc, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		loc := tok.Loc
		if endLoc.End > loc.End {
			loc.End = endLoc.End
		}
		return &ast.TypeName{Kind: ast.TypeVarchar, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil

	// Binary types — optional (length).
	case p.curIs(kwBINARY):
		p.advance()
		params, endLoc, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		loc := tok.Loc
		if endLoc.End > loc.End {
			loc.End = endLoc.End
		}
		return &ast.TypeName{Kind: ast.TypeBinary, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil

	case p.curIs(kwVARBINARY):
		p.advance()
		params, endLoc, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		loc := tok.Loc
		if endLoc.End > loc.End {
			loc.End = endLoc.End
		}
		return &ast.TypeName{Kind: ast.TypeVarbinary, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil

	// Semi-structured types.
	case p.curIs(kwVARIANT):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeVariant, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	case p.curIs(kwOBJECT):
		return p.parseObjectType()

	case p.curIs(kwARRAY):
		p.advance()
		typ := &ast.TypeName{Kind: ast.TypeArray, Name: "ARRAY", VectorDim: -1, Loc: tok.Loc}
		if !p.curIs('(') {
			return typ, nil
		}
		p.advance() // consume (
		if err := p.parseElementType(typ); err != nil {
			return nil, err
		}
		return typ, nil

	case p.curWord("MAP"):
		return p.parseMapType()

	// Geospatial types.
	case p.curIs(kwGEOGRAPHY):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeGeography, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	case p.curIs(kwGEOMETRY):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeGeometry, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	// VECTOR(element_type, dimensions).
	case p.curIs(kwVECTOR):
		p.advance()
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		elemType, err := p.parseVectorElementType()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		dimTok := p.cur
		if !p.curIs(tokInt) {
			return nil, &ParseError{Position: dimTok.Loc.Start, End: dimTok.Loc.End, Message: "expected integer dimension for VECTOR"}
		}
		p.advance()
		closeTok, err := p.expect(')')
		if err != nil {
			return nil, err
		}
		return &ast.TypeName{
			Kind:        ast.TypeVector,
			Name:        "VECTOR",
			ElementType: elemType,
			VectorDim:   int(dimTok.Ival),
			Loc:         ast.Loc{Start: tok.Loc.Start, End: closeTok.Loc.End},
		}, nil

	// https://docs.snowflake.com/en/sql-reference/data-types-uuid
	case p.curWord("UUID"):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeUUID, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	// https://docs.snowflake.com/en/sql-reference/data-types-ipaddress
	case p.curWord("IPADDRESS"):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeIPAddress, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	// https://docs.snowflake.com/en/sql-reference/data-types-unstructured
	case p.curIs(kwFILE):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeFile, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil

	case p.curIs(kwINTERVAL):
		return p.parseIntervalType()

	case p.curWord("PERIOD"):
		return p.parsePeriodType()

	// A bare LANGUAGE or DEFAULT is the clause after a type that is missing, as
	// in CREATE FUNCTION f() RETURNS LANGUAGE SQL.
	case names && !p.curIs(kwLANGUAGE) && !p.curIs(kwDEFAULT) && (p.curIs(tokQuotedIdent) || !notTypes[strings.ToUpper(tok.Str)]):
		return p.parseUserType()
	}

	return nil, &ParseError{Position: tok.Loc.Start, End: tok.Loc.End, Message: "expected data type"}
}

// parseUserType reads the name of a type made by CREATE TYPE, which is a
// schema-level object: [ [ <database>. ] <schema>. ] <name>.
//
// https://docs.snowflake.com/en/sql-reference/data-types-user-defined
// https://docs.snowflake.com/en/sql-reference/sql/create-type
func (p *Parser) parseUserType() (*ast.TypeName, error) {
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	return &ast.TypeName{
		Kind:      ast.TypeUserDefined,
		Name:      p.srcSlice(name.Loc.Start, name.Loc.End),
		UserType:  name,
		VectorDim: -1,
		Loc:       name.Loc,
	}, nil
}

// parseObjectType reads OBJECT, or the structured
//
//	OBJECT( [ <key> <value_type> [ NOT NULL ] [ , ... ] ] )
//
// OBJECT() is a structured OBJECT with no keys.
//
// https://docs.snowflake.com/en/sql-reference/data-types-structured
func (p *Parser) parseObjectType() (*ast.TypeName, error) {
	tok := p.advance() // consume OBJECT
	typ := &ast.TypeName{Kind: ast.TypeObject, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}
	if !p.curIs('(') {
		return typ, nil
	}
	p.advance() // consume (
	typ.Fields = []*ast.ObjectTypeField{}
	for len(typ.Fields) > 0 || !p.curIs(')') {
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		value, err := p.parseDataType()
		if err != nil {
			return nil, err
		}
		notNull, err := p.parseTypeNotNull()
		if err != nil {
			return nil, err
		}
		typ.Fields = append(typ.Fields, &ast.ObjectTypeField{
			Name:    name,
			Type:    value,
			NotNull: notNull,
			Loc:     ast.Loc{Start: name.Loc.Start, End: p.prev.Loc.End},
		})
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ,
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	typ.Loc.End = p.prev.Loc.End
	return typ, nil
}

// parseMapType reads MAP( <key_type> , <value_type> [ NOT NULL ] ). The key is
// a VARCHAR or a NUMBER of scale 0.
//
// https://docs.snowflake.com/en/sql-reference/data-types-structured
func (p *Parser) parseMapType() (*ast.TypeName, error) {
	tok := p.advance() // consume MAP
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	key, err := p.parseDataType()
	if err != nil {
		return nil, err
	}
	switch key.Kind {
	case ast.TypeVarchar, ast.TypeChar, ast.TypeInt:
	case ast.TypeNumber:
		if len(key.Params) == 2 && key.Params[1] != 0 {
			return nil, mapKeyError(key)
		}
	default:
		return nil, mapKeyError(key)
	}
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	typ := &ast.TypeName{Kind: ast.TypeMap, Name: tok.Str, KeyType: key, VectorDim: -1, Loc: tok.Loc}
	if err := p.parseElementType(typ); err != nil {
		return nil, err
	}
	return typ, nil
}

func mapKeyError(key *ast.TypeName) error {
	return &ParseError{Position: key.Loc.Start, End: key.Loc.End, Message: "expected MAP key type (VARCHAR or NUMBER with scale 0)"}
}

// parseElementType reads <type> [ NOT NULL ] ), the end of an ARRAY or MAP
// type, into typ.
func (p *Parser) parseElementType(typ *ast.TypeName) error {
	elem, err := p.parseDataType()
	if err != nil {
		return err
	}
	typ.ElementType = elem
	if typ.ElementNotNull, err = p.parseTypeNotNull(); err != nil {
		return err
	}
	if _, err := p.expect(')'); err != nil {
		return err
	}
	typ.Loc.End = p.prev.Loc.End
	return nil
}

// parseTypeNotNull reads an optional NOT NULL inside a structured type.
func (p *Parser) parseTypeNotNull() (bool, error) {
	if !p.curIs(kwNOT) {
		return false, nil
	}
	p.advance() // consume NOT
	if _, err := p.expect(kwNULL); err != nil {
		return false, err
	}
	return true, nil
}

// parsePeriodType reads PERIOD( <element_type> ), the element being a DATE,
// TIME or TIMESTAMP type.
//
// https://docs.snowflake.com/en/sql-reference/data-types-period
func (p *Parser) parsePeriodType() (*ast.TypeName, error) {
	tok := p.advance() // consume PERIOD
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	elem, err := p.parseDataType()
	if err != nil {
		return nil, err
	}
	switch elem.Kind {
	case ast.TypeDate, ast.TypeTime, ast.TypeDateTime, ast.TypeTimestamp,
		ast.TypeTimestampLTZ, ast.TypeTimestampNTZ, ast.TypeTimestampTZ:
	default:
		return nil, &ParseError{Position: elem.Loc.Start, End: elem.Loc.End, Message: "expected PERIOD element type (DATE, TIME, or TIMESTAMP)"}
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	return &ast.TypeName{
		Kind:        ast.TypePeriod,
		Name:        tok.Str,
		ElementType: elem,
		VectorDim:   -1,
		Loc:         ast.Loc{Start: tok.Loc.Start, End: closeTok.Loc.End},
	}, nil
}

// intervalUnits lists the units an interval qualifier may start with, each with
// the units that may follow its TO.
var intervalUnits = []struct {
	from string
	to   []string
}{
	{"YEAR", []string{"MONTH"}},
	{"MONTH", nil},
	{"DAY", []string{"HOUR", "MINUTE", "SECOND"}},
	{"HOUR", []string{"MINUTE", "SECOND"}},
	{"MINUTE", []string{"SECOND"}},
	{"SECOND", nil},
}

// parseIntervalType reads INTERVAL <qualifier> (parseIntervalQualifier).
//
// https://docs.snowflake.com/en/sql-reference/data-types-datetime
func (p *Parser) parseIntervalType() (*ast.TypeName, error) {
	tok := p.advance() // consume INTERVAL
	q, err := p.parseIntervalQualifier(false)
	if err != nil {
		return nil, err
	}
	return &ast.TypeName{
		Kind:      ast.TypeInterval,
		Name:      tok.Str,
		Interval:  q,
		VectorDim: -1,
		Loc:       ast.Loc{Start: tok.Loc.Start, End: p.prev.Loc.End},
	}, nil
}

// curIntervalUnit reports whether cur is unit, or its plural where plural is
// set.
func (p *Parser) curIntervalUnit(unit string, plural bool) bool {
	return p.curWord(unit) || plural && p.curWord(unit+"S")
}

// startsIntervalQualifier reports whether cur is a unit an interval literal's
// qualifier may start with.
func (p *Parser) startsIntervalQualifier() bool {
	for _, u := range intervalUnits {
		if p.curIntervalUnit(u.from, true) {
			return true
		}
	}
	return false
}

// parseIntervalQualifier reads the qualifier of an interval type or literal:
//
//	{ YEAR [ (p) ] [ TO MONTH ] | MONTH [ (p) ]
//	| DAY [ (p) ] [ TO { HOUR | MINUTE | SECOND [ (f) ] } ]
//	| HOUR [ (p) ] [ TO { MINUTE | SECOND [ (f) ] } ]
//	| MINUTE [ (p) ] [ TO SECOND [ (f) ] ]
//	| SECOND [ (p [ , f ]) ] }
//
// A literal may also write a unit in the plural.
//
// https://docs.snowflake.com/en/sql-reference/data-types-datetime
func (p *Parser) parseIntervalQualifier(plural bool) (*ast.IntervalQualifier, error) {
	q := &ast.IntervalQualifier{Precision: -1, FractionalPrecision: -1}
	var to []string
	for _, u := range intervalUnits {
		if p.curIntervalUnit(u.from, plural) {
			q.From, to = u.from, u.to
			break
		}
	}
	if q.From == "" {
		return nil, p.syntaxErrorAtCur()
	}
	p.advance() // consume the unit

	switch {
	case !p.curIs('('):
	case q.From == "SECOND":
		params, _, err := p.parseOptionalTypeParams()
		if err != nil {
			return nil, err
		}
		q.Precision = params[0]
		if len(params) == 2 {
			q.FractionalPrecision = params[1]
		}
	default:
		n, err := p.parseTypePrecision()
		if err != nil {
			return nil, err
		}
		q.Precision = n
	}

	if len(to) > 0 && p.curIs(kwTO) {
		p.advance() // consume TO
		for _, u := range to {
			if p.curIntervalUnit(u, plural) {
				q.To = u
				break
			}
		}
		if q.To == "" {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance() // consume the unit
		if q.To == "SECOND" && p.curIs('(') {
			n, err := p.parseTypePrecision()
			if err != nil {
				return nil, err
			}
			q.FractionalPrecision = n
		}
	}
	return q, nil
}

// parseTypePrecision reads (n), cur being the parenthesis.
func (p *Parser) parseTypePrecision() (int, error) {
	p.advance() // consume (
	tok, err := p.expect(tokInt)
	if err != nil {
		return 0, err
	}
	if _, err := p.expect(')'); err != nil {
		return 0, err
	}
	return int(tok.Ival), nil
}

// parseTimestampType handles TIMESTAMP, TIMESTAMP_LTZ, TIMESTAMP_NTZ,
// TIMESTAMP_TZ — all with optional (precision) — and the synonyms TIMESTAMP
// WITH TIME ZONE, WITH LOCAL TIME ZONE and WITHOUT TIME ZONE.
//
// https://docs.snowflake.com/en/sql-reference/data-types-datetime
func (p *Parser) parseTimestampType(kind ast.TypeKind, tok Token) (*ast.TypeName, error) {
	p.advance()
	if kind == ast.TypeTimestamp {
		// WITH may also start a column's WITH TAG or WITH MASKING POLICY.
		var words []string
		switch {
		case p.curIs(kwWITH) && p.nextWord("TIME"):
			kind, words = ast.TypeTimestampTZ, []string{"WITH", "TIME", "ZONE"}
		case p.curIs(kwWITH) && p.nextWord("LOCAL"):
			kind, words = ast.TypeTimestampLTZ, []string{"WITH", "LOCAL", "TIME", "ZONE"}
		case p.curWord("WITHOUT"):
			kind, words = ast.TypeTimestampNTZ, []string{"WITHOUT", "TIME", "ZONE"}
		}
		if words != nil {
			if err := p.expectWords(words...); err != nil {
				return nil, err
			}
			return &ast.TypeName{
				Kind:      kind,
				Name:      "TIMESTAMP " + strings.Join(words, " "),
				VectorDim: -1,
				Loc:       ast.Loc{Start: tok.Loc.Start, End: p.prev.Loc.End},
			}, nil
		}
	}
	params, endLoc, err := p.parseOptionalTypeParams()
	if err != nil {
		return nil, err
	}
	loc := tok.Loc
	if endLoc.End > loc.End {
		loc.End = endLoc.End
	}
	return &ast.TypeName{Kind: kind, Name: tok.Str, Params: params, VectorDim: -1, Loc: loc}, nil
}

// parseOptionalTypeParams parses an optional parenthesized parameter list
// after a type keyword: (n) or (n, m). Returns nil if no opening paren.
// The returned ast.Loc is the span of the parenthesized expression (or
// NoLoc if no params).
func (p *Parser) parseOptionalTypeParams() ([]int, ast.Loc, error) {
	if !p.curIs('(') {
		return nil, ast.NoLoc(), nil
	}
	openTok := p.advance() // consume (

	if !p.curIs(tokInt) {
		return nil, ast.NoLoc(), &ParseError{Position: p.cur.Loc.Start, End: p.cur.Loc.End, Message: "expected integer type parameter"}
	}
	first := int(p.cur.Ival)
	p.advance()

	params := []int{first}

	if p.curIs(',') {
		p.advance() // consume ,
		if !p.curIs(tokInt) {
			return nil, ast.NoLoc(), &ParseError{Position: p.cur.Loc.Start, End: p.cur.Loc.End, Message: "expected integer type parameter"}
		}
		second := int(p.cur.Ival)
		p.advance()
		params = append(params, second)
	}

	closeTok, err := p.expect(')')
	if err != nil {
		return nil, ast.NoLoc(), err
	}
	_ = openTok
	return params, ast.Loc{Start: openTok.Loc.Start, End: closeTok.Loc.End}, nil
}

// parseVectorElementType parses the element type for VECTOR, which is
// restricted to INT | INTEGER | FLOAT | FLOAT4 | FLOAT8 per the grammar.
func (p *Parser) parseVectorElementType() (*ast.TypeName, error) {
	tok := p.cur
	switch {
	case p.curIs(kwINT), p.curIs(kwINTEGER):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeInt, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil
	case p.curIs(kwFLOAT), p.curIs(kwFLOAT4), p.curIs(kwFLOAT8):
		p.advance()
		return &ast.TypeName{Kind: ast.TypeFloat, Name: tok.Str, VectorDim: -1, Loc: tok.Loc}, nil
	}
	return nil, &ParseError{Position: tok.Loc.Start, End: tok.Loc.End, Message: "expected VECTOR element type (INT, INTEGER, FLOAT, FLOAT4, or FLOAT8)"}
}

// ParseDataType parses a data type from a standalone string. Useful for
// tests and catalog integration.
func ParseDataType(input string) (*ast.TypeName, []ParseError) {
	p := &Parser{
		lexer: NewLexer(input),
		input: input,
	}
	p.advance()

	first := p.cur.Loc
	dt, err := p.parseDataType()
	if err == nil && treeTooHigh(dt, p.prev.Loc.End-first.Start) {
		dt, err = nil, nestedTooDeeply(first)
	}
	if err != nil {
		if pe, ok := err.(*ParseError); ok {
			return nil, []ParseError{*pe}
		}
		return nil, []ParseError{{Message: err.Error()}}
	}

	if !p.curIs(tokEOF) {
		return dt, []ParseError{{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "unexpected token after data type",
		}}
	}

	return dt, nil
}

// notTypes are the keywords that are no reserved words and still name no type: a
// Snowflake account refuses SELECT 1::ADD, asked of every keyword in turn.
var notTypes = wordSet(`
	ABORT ACCESS ACCOUNTS ACTION ADD AFTER ALERT ALERTS ALLOWED_ACCOUNTS ALLOWED_DATABASES
	ALLOWED_INTEGRATION_TYPES ALLOWED_SHARES ALLOWED_VALUES API APPEND_ONLY APPLICATION APPLY ASC
	ASOF ASYNC AT ATTACH AUTHORIZATION AUTHORIZATIONS AUTO AUTOINCREMENT BEFORE BEGIN BERNOULLI
	BLOCK BODY BRANCHES BREAK CALL CALLED CALLER CASCADE CHANGES CHANNELS CLONE CLOSE CLUSTER
	CLUSTERING COLLATE COLUMNS COMMENT COMMIT CONDITION CONFIGURATION CONNECTIONS CONTINUE COPY
	CORTEX CUBE CURSOR CUSTOM DATABASES DATASET DATASETS DATE_PART DAYS DECLARE DEFERRABLE DEFERRED
	DEFINE DEFINITION DELEGATED DELTA DESC DESCRIBE DIMENSIONS DIRECTED DIRECTORY DISABLE DO
	DOWNSTREAM DYNAMIC EDITION ELSEIF EMPTY ENABLE END ENFORCED ERROR_INTEGRATION ESCAPE EVENT
	EXCEPT EXCEPTION EXCHANGE EXCLUDE EXECUTION EXIT EXPLAIN EXTENSION EXTERNAL FACTS FAILOVER FETCH
	FILES FIRST FIRST_VALUE FORCE FOREIGN FORMAT FORMATS FUNCTION FUNCTIONS FUTURE GENERATED GET GIT
	GLOBAL GRANTS GROUPING GROUPS HISTORY HOURS IDENTIFIER IDENTITY IF IGNORE IMMEDIATE IMMEDIATELY
	IMMUTABLE IMPORT IMPORTED IMPORTS INCLUDE INDEX INITIALLY INPUT INSERT_ONLY INTEGRATION
	INTEGRATIONS ITERATE KEY KEYS LAG LAST LAST_VALUE LEAD LET LIMIT LINEAR LIST LISTING LOCAL
	LOCATION LOCKS LOOP MANAGE MANAGED MASKING MATCH MATCHED MATCHES MATCH_CONDITION MATCH_RECOGNIZE
	MATERIALIZED MEASURES MEMOIZABLE MERGE METADATA METRIC METRICS MODE MODIFY MONITOR MONITORS MOVE
	NAME NETWORK NEXT NO NOORDER NORELY NOTIFICATION NOTIFY NOVALIDATE NULLS OBJECTS OBJECT_TYPES
	OFFSET OLD OMIT ONE ONLY OPEN OPERATE OPTIMIZATION OPTION ORIGIN OUTBOUND OUTER OVER OVERRIDE
	OVERWRITE OWNER OWNERSHIP PACKAGE PACKAGES PARAMETERS PARTIAL PARTITION PASSWORD PAST PATTERN
	PER PERCENT PIPE PIPES PIVOT POLICIES POLICY PRIMARY PRIOR PRIVATE PRIVILEGES PROCEDURE
	PROCEDURES PROVIDER PURGE PUT QUERIES QUERY RAISE READ RECLUSTER RECURSIVE REFERENCES
	REFERENCE_USAGE REFRESH REGION REGIONS REGION_GROUP RELATIONSHIPS RELY REMOVE RENAME REPEAT
	REPEATABLE REPLACE REPLICA REPLICATION_SCHEDULE REPOSITORIES REPOSITORY RESET RESOURCE RESPECT
	RESTRICT RESTRICTIONS RESULT RESULTSET RESUME RETRY RETURN RETURNS REVERSE ROLE ROLES ROLLBACK
	ROLLUP SCHEMAS SEARCH SECONDARY SECRET SECRETS SECURE SECURITY SEED SEMANTIC SEQUENCE SEQUENCES
	SERVICE SESSION SETS SHARE SHARES SHOW SIMPLE SKIP SOURCE STAGE STAGES STARTS STATEMENT STATUS
	STORAGE STORED STREAM STREAMS STRICT SUSPEND SUSPENDED SUSPEND_IMMEDIATE SWAP SYNONYMS SYSTEM
	TABLES TAG TAGS TASK TASKS TEMP TEMPORARY TERSE TOP TRANSACTION TRANSACTIONS TRANSIENT TRIGGERS
	TRUNCATE TYPE UNDROP UNMATCHED UNPIVOT UNSET UNTIL URL USAGE USE USER USERS USE_ANY_ROLE
	VALIDATE VALUE VARIABLES VERSION VERSIONS VIEWS VISIBILITY VOLATILE WAREHOUSE WAREHOUSES WHILE
	WITHIN WORK WRITE YEAR
`)

// noConstantTypes are the types no string constant may follow, as in DATE '...'.
var noConstantTypes = wordSet(`
	ARRAY BIGINT BINARY BOOLEAN BYTEINT CHAR CHARACTER DATA DATETIME DECIMAL DOUBLE FILE GEOGRAPHY
	GEOMETRY INFORMATION INT INTEGER NCHAR NUMERIC NVARCHAR NVARCHAR2 OBJECT PUBLIC REAL REPLICATION
	SMALLINT STRING TEXT TIMESTAMPLTZ TIMESTAMPNTZ TIMESTAMPTZ TIMESTAMP_LTZ TIMESTAMP_NTZ
	TIMESTAMP_TZ TINYINT VARBINARY VARCHAR VARIANT
`)

// wordSet makes a set of the words of text.
func wordSet(text string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(text) {
		set[w] = true
	}
	return set
}
