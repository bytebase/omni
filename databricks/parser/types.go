package parser

import (
	"strconv"
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// normalizeIdentName unquotes a backtick-quoted identifier (unescaping “) and
// lowercases it for case-insensitive duplicate checks (e.g. CTE names).
func normalizeIdentName(s string) string {
	if len(s) >= 2 && s[0] == '`' && s[len(s)-1] == '`' {
		s = strings.ReplaceAll(s[1:len(s)-1], "``", "`")
	}
	return strings.ToLower(s)
}

// parseIdentifier parses Spark's identifier rule:
//
//	identifier : strictIdentifier | strictNonReserved ;
//
// or IDENTIFIER('name') in its place (sql-ref-names-identifier-clause), whose
// argument is a string or a parameter marker where one name is expected. After
// a dot, IDENTIFIER before a parenthesis that opens neither is refused:
// a.IDENTIFIER(b) is no call of a function named identifier.
func (p *Parser) parseIdentifier() (string, error) {
	if p.matchLiteralIdentifierClause() {
		return dynamicIdentifier, nil
	}
	if p.cur().Kind == kwIDENTIFIER && p.peek(1).Kind == tokLParen && p.pos > 0 && p.toks[p.pos-1].Kind == tokDot &&
		!p.isStringLitAt(2) && !p.atParameterMarker(2) {
		return "", p.errorf("IDENTIFIER after a dot needs a string, got %q", p.peek(2).Text)
	}
	if !p.cur().Kind.isIdentifier() {
		return "", p.errorf("expected identifier, got %q", p.cur().Text)
	}
	tok := p.advanceName()
	return tok.Text, nil
}

// dynamicIdentifier stands for a name an IDENTIFIER clause computes. It is
// quoted so that its dots do not read as qualification.
const dynamicIdentifier = "`IDENTIFIER(...)`"

// matchLiteralIdentifierClause consumes IDENTIFIER('name'), the form of the
// clause that stands for one part of a name.
func (p *Parser) matchLiteralIdentifierClause() bool {
	if p.cur().Kind != kwIDENTIFIER || p.peek(1).Kind != tokLParen {
		return false
	}
	cp := p.save()
	p.advance()
	p.advance()
	if p.parseStringLit() == nil && p.match(tokRParen) {
		return true
	}
	p.restore(cp)
	return false
}

// atIdentifierClausePart reports whether IDENTIFIER('name') comes next as the
// first part of a longer name.
func (p *Parser) atIdentifierClausePart() bool {
	cp := p.save()
	defer p.restore(cp)
	return p.matchLiteralIdentifierClause() && p.cur().Kind == tokDot
}

// parseStrictIdentifier parses Spark's strictIdentifier rule, or
// IDENTIFIER('name') in its place.
func (p *Parser) parseStrictIdentifier() (string, error) {
	if p.cur().Kind == kwIDENTIFIER && p.peek(1).Kind == tokLParen {
		if p.matchLiteralIdentifierClause() {
			return dynamicIdentifier, nil
		}
		return "", p.errorf("IDENTIFIER needs a string here, got %q", p.peek(2).Text)
	}
	if !p.cur().Kind.isStrictIdentifier() {
		return "", p.errorf("expected identifier, got %q", p.cur().Text)
	}
	tok := p.advanceName()
	return tok.Text, nil
}

// parseErrorCapturingIdentifier parses Spark's errorCapturingIdentifier rule
// (SqlBaseParser.g4:1479): an identifier, rejecting the error-capturing
// unquoted hyphenated alternative (`a-b`) with a positioned ParseError just as
// Spark's AstBuilder does.
func (p *Parser) parseErrorCapturingIdentifier() (string, error) {
	first, err := p.parseIdentifier()
	if err != nil {
		return "", err
	}
	if p.cur().Kind == tokMinus && p.peek(1).Kind.isIdentifier() {
		return "", p.errorf("unquoted identifier cannot contain '-'; quote it with backticks")
	}
	return first, nil
}

// parseQualifiedName parses: identifier (DOT identifier)*
func (p *Parser) parseQualifiedName() (string, error) {
	first, err := p.parseIdentifier()
	if err != nil {
		return "", err
	}
	if p.cur().Kind != tokDot {
		return first, nil
	}
	var b strings.Builder
	b.WriteString(first)
	for p.match(tokDot) {
		part, err := p.parseIdentifier()
		if err != nil {
			return "", err
		}
		b.WriteByte('.')
		b.WriteString(part)
	}
	return b.String(), nil
}

// unquoteIdentPart strips surrounding backticks and unescapes doubled
// backticks without changing character case.
func unquoteIdentPart(s string) string {
	if len(s) >= 2 && s[0] == '`' && s[len(s)-1] == '`' {
		return strings.ReplaceAll(s[1:len(s)-1], "``", "`")
	}
	return s
}

// parseMultipartIdentifier parses: errorCapturingIdentifier (DOT errorCapturingIdentifier)*
func (p *Parser) parseMultipartIdentifier() (string, error) {
	raw, _, _, err := p.parseMultipartIdentifierParts()
	return raw, err
}

// nameOf returns the name parse reads, unquoted, and an empty one where an
// IDENTIFIER clause computes it. A clause that states the name states just one.
func (p *Parser) nameOf(parse func() (string, error)) (string, error) {
	first := p.pos
	name, err := p.partOf(parse)
	if err != nil || name != "" || p.toks[first].Kind != kwIDENTIFIER || p.pos < first+4 {
		return name, err
	}
	for _, tok := range p.toks[first+2 : p.pos-1] {
		if tok.Kind != tokString && tok.Kind != tokDoubleQuoted {
			return name, nil
		}
	}
	return "", p.errorAt(p.toks[first], "IDENTIFIER does not state one name here")
}

// partOf is nameOf for a part of a longer name, which IDENTIFIER may state more
// of.
func (p *Parser) partOf(parse func() (string, error)) (string, error) {
	first := p.pos
	if _, err := parse(); err != nil {
		return "", err
	}
	return p.nameFrom(first), nil
}

// nameFrom returns the name the tokens from first on write, as nameOf does.
func (p *Parser) nameFrom(first int) string {
	if parts := p.literalName(first, p.pos); len(parts) == 1 {
		return parts[0]
	}
	return ""
}

// columnOf returns the column whose name parse reads.
func (p *Parser) columnOf(parse func() (string, error)) (*ast.ColumnRef, error) {
	start, first := p.cur().Start, p.pos
	if _, err := parse(); err != nil {
		return nil, err
	}
	return &ast.ColumnRef{Loc: p.from(start), Parts: p.literalName(first, p.pos)}, nil
}

// parseMultipartIdentifierParts returns the name as written, its unquoted
// parts and its range. A name with an IDENTIFIER clause in it has no parts:
// the workspace computes them. IDENTIFIER(expression) is a whole name, and
// IDENTIFIER('name') may be a part of one.
func (p *Parser) parseMultipartIdentifierParts() (string, []string, ast.Loc, error) {
	start := p.cur().Start
	if !p.atIdentifierClausePart() {
		if ok, err := p.matchIdentifierClause(); ok || err != nil {
			return dynamicIdentifier, nil, ast.Loc{Start: start, End: p.prevEnd()}, err
		}
	}
	first, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return "", nil, ast.Loc{}, err
	}
	if p.cur().Kind != tokDot {
		return first, []string{unquoteIdentPart(first)}, ast.Loc{Start: start, End: p.prevEnd()}, nil
	}
	var b strings.Builder
	b.WriteString(first)
	dynamic := first == dynamicIdentifier
	parts := []string{unquoteIdentPart(first)}
	for p.match(tokDot) {
		part, err := p.parseErrorCapturingIdentifier()
		if err != nil {
			return "", nil, ast.Loc{}, err
		}
		b.WriteByte('.')
		b.WriteString(part)
		dynamic = dynamic || part == dynamicIdentifier
		parts = append(parts, unquoteIdentPart(part))
	}
	if dynamic {
		parts = nil
	}
	return b.String(), parts, ast.Loc{Start: start, End: p.prevEnd()}, nil
}

// matchIdentifierClause consumes IDENTIFIER(expression)
// (sql-ref-names-identifier-clause). Unquoted, IDENTIFIER before a
// parenthesis is always the clause: CREATE TABLE identifier (a INT) is
// refused.
func (p *Parser) matchIdentifierClause() (bool, error) {
	if p.cur().Kind != kwIDENTIFIER || p.peek(1).Kind != tokLParen {
		return false, nil
	}
	p.advance()
	p.advance()
	if _, err := p.parseExpression(); err != nil {
		return false, err
	}
	_, err := p.expect(tokRParen)
	return err == nil, err
}

// parseMultipartIdentifierList parses: multipartIdentifier (COMMA multipartIdentifier)*
func (p *Parser) parseMultipartIdentifierList() ([]*ast.ColumnRef, error) {
	return parseSeq(p, func() (*ast.ColumnRef, error) { return p.columnOf(p.parseMultipartIdentifier) })
}

// parseTableIdentifier parses: (errorCapturingIdentifier DOT)? errorCapturingIdentifier
func (p *Parser) parseTableIdentifier() (string, error) {
	first, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return "", err
	}
	if p.match(tokDot) {
		second, err := p.parseErrorCapturingIdentifier()
		if err != nil {
			return "", err
		}
		return first + "." + second, nil
	}
	return first, nil
}

// parseIdentifierReference parses:
//
//	identifierReference
//	    : IDENTIFIER_KW LEFT_PAREN expression RIGHT_PAREN
//	    | multipartIdentifier
//	    ;
func (p *Parser) parseIdentifierReference() (string, error) {
	raw, _, _, _, err := p.parseIdentifierReferenceParts()
	return raw, err
}

func (p *Parser) parseIdentifierReferenceParts() (string, []string, ast.Loc, bool, error) {
	raw, parts, loc, err := p.parseMultipartIdentifierParts()
	return raw, parts, loc, err == nil && parts == nil, err
}

// parseCatalogIdentifierReference parses:
//
//	catalogIdentifierReference
//	    : IDENTIFIER_KW LEFT_PAREN expression RIGHT_PAREN
//	    | errorCapturingIdentifier
//	    | stringLit
//	    ;
func (p *Parser) parseCatalogIdentifierReference() (string, error) {
	if ok, err := p.matchIdentifierClause(); err != nil {
		return "", err
	} else if ok {
		return dynamicIdentifier, nil
	}
	if p.atStringLit() {
		return p.parseStringName()
	}
	return p.parseErrorCapturingIdentifier()
}

// parseStringName parses the name of a catalog in a string of one or more
// literals and returns it as a quoted identifier.
func (p *Parser) parseStringName() (string, error) {
	first := p.pos
	if err := p.parseStringLit(); err != nil {
		return "", err
	}
	var name strings.Builder
	for _, tok := range p.toks[first:p.pos] {
		if tok.Kind != tokString && tok.Kind != tokDoubleQuoted {
			return dynamicIdentifier, nil
		}
		name.WriteString(unquoteStringLit(tok.Text))
	}
	return "`" + strings.ReplaceAll(name.String(), "`", "``") + "`", nil
}

// parseIdentifierSeq parses: errorCapturingIdentifier (COMMA errorCapturingIdentifier)*
func (p *Parser) parseIdentifierSeq() ([]string, error) {
	return parseSeq(p, func() (string, error) { return p.nameOf(p.parseErrorCapturingIdentifier) })
}

// parseIdentifierList parses: LEFT_PAREN identifierSeq RIGHT_PAREN
func (p *Parser) parseIdentifierList() ([]string, error) {
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	names, err := p.parseIdentifierSeq()
	if err != nil {
		return nil, err
	}
	_, err = p.expect(tokRParen)
	return names, err
}

func (p *Parser) parseIdentifierCommentList() error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	for {
		if _, err := p.nameOf(p.parseIdentifier); err != nil {
			return err
		}
		if p.cur().Kind == kwCOMMENT {
			if err := p.parseCommentSpec(); err != nil {
				return err
			}
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseStringLit parses a string literal: one or more adjacent strings, any of
// which may be a parameter marker, as 'a' 'b' and 'a' :b are.
func (p *Parser) parseStringLit() error {
	if !p.atStringLit() {
		return p.errorf("expected string literal, got %q", p.cur().Text)
	}
	for p.atStringLit() {
		if !p.matchParameterMarker() {
			p.advance()
		}
	}
	return nil
}

// atStringLit reports whether parseStringLit would read something here.
func (p *Parser) atStringLit() bool {
	return p.isStringLit() || p.atParameterMarker(0)
}

func (p *Parser) isStringLit() bool {
	return p.cur().Kind == tokString || p.cur().Kind == tokDoubleQuoted
}

func (p *Parser) matchNot() bool {
	return p.match(kwNOT)
}

func (p *Parser) isNot() bool {
	return p.cur().Kind == kwNOT
}

// isErrorCapturingNot reports whether the current token is errorCapturingNot
// (SqlBaseParser.g4:1127, NOT or !) at a site whose AstBuilder visitor does
// not call blockBang, so Spark v4.0.5 takes `!` for NOT there: colType,
// complexColType, ALTER COLUMN SET/DROP NOT NULL and MERGE's WHEN NOT
// MATCHED. Column definitions, predicates and IF NOT EXISTS reject `!`
// (SYNTAX_DISCONTINUED.BANG_EQUALS_NOT) and read NOT only.
func (p *Parser) isErrorCapturingNot() bool {
	return p.cur().Kind == kwNOT || p.cur().Kind == tokBang
}

// matchErrorCapturingNot consumes NOT or ! where isErrorCapturingNot allows it.
func (p *Parser) matchErrorCapturingNot() bool {
	return p.match(kwNOT, tokBang)
}

func (p *Parser) matchNamespace() bool {
	return p.match(kwNAMESPACE, kwDATABASE, kwSCHEMA)
}

func (p *Parser) isNamespace() bool {
	k := p.cur().Kind
	return k == kwNAMESPACE || k == kwDATABASE || k == kwSCHEMA
}

func (p *Parser) matchVariable() bool {
	return p.match(kwVARIABLE, kwVAR)
}

func (p *Parser) parseCommentSpec() error {
	if _, err := p.expect(kwCOMMENT); err != nil {
		return err
	}
	return p.parseStringLit()
}

func (p *Parser) parseLocationSpec() error {
	if _, err := p.expect(kwLOCATION); err != nil {
		return err
	}
	return p.parseStringLit()
}

func (p *Parser) parseCollationSpec() error {
	if _, err := p.expect(kwDEFAULT); err != nil {
		return err
	}
	if _, err := p.expect(kwCOLLATION); err != nil {
		return err
	}
	name, err := p.parseIdentifier()
	if err != nil {
		return err
	}
	if !isValidSparkCollation(name) {
		return p.errorf("invalid collation name %q", name)
	}
	return nil
}

func (p *Parser) parseCollateClause(strictName bool) error {
	if _, err := p.expect(kwCOLLATE); err != nil {
		return err
	}
	name, err := p.parseMultipartIdentifier()
	if err != nil {
		return err
	}
	if strictName && !isValidSparkCollation(name) {
		return p.errorf("invalid collation name %q", name)
	}
	return nil
}

func (p *Parser) parseSchemaBinding() error {
	if _, err := p.expect(kwWITH); err != nil {
		return err
	}
	if _, err := p.expect(kwSCHEMA); err != nil {
		return err
	}
	if p.match(kwBINDING, kwCOMPENSATION, kwEVOLUTION) {
		return nil
	}
	if p.match(kwTYPE) {
		_, err := p.expect(kwEVOLUTION)
		return err
	}
	return p.errorf("expected BINDING, COMPENSATION, EVOLUTION, or TYPE EVOLUTION")
}

// parseDataType parses Spark/Databricks data types:
//
//	dataType
//	    : ARRAY < dataType >
//	    | MAP < dataType , dataType >
//	    | STRUCT ( < complexColTypeList? > | <> )
//	    | INTERVAL (YEAR | MONTH) (TO MONTH)?
//	    | INTERVAL (DAY | HOUR | MINUTE | SECOND) (TO (HOUR | MINUTE | SECOND))?
//	    | type ( ( INTEGER_VALUE (, INTEGER_VALUE)* ) )?
//	    ;
func (p *Parser) parseDataType() error {
	_, err := p.parseDataTypeWithKind()
	return err
}

func (p *Parser) parseDataTypeWithKind() (TokenKind, error) {
	if err := p.enterNesting(); err != nil {
		return tokEOF, err
	}
	defer p.leaveNesting()

	switch p.cur().Kind {
	case kwARRAY:
		if p.peek(1).Kind == tokLT {
			p.advance()
			p.advance()
			if err := p.parseDataType(); err != nil {
				return tokEOF, err
			}
			return kwARRAY, p.expectGT()
		}
		return tokEOF, p.errorf("incomplete ARRAY type definition; expected ARRAY<elementType>")
	case kwMAP:
		if p.peek(1).Kind == tokLT {
			p.advance()
			p.advance()
			if err := p.parseDataType(); err != nil {
				return tokEOF, err
			}
			if _, err := p.expect(tokComma); err != nil {
				return tokEOF, err
			}
			if err := p.parseDataType(); err != nil {
				return tokEOF, err
			}
			return kwMAP, p.expectGT()
		}
		return tokEOF, p.errorf("incomplete MAP type definition; expected MAP<keyType, valueType>")
	case kwSTRUCT:
		if p.peek(1).Kind == tokNeq {
			p.advance()
			p.advance()
			return kwSTRUCT, nil
		}
		if p.peek(1).Kind == tokLT {
			p.advance()
			p.advance()
			if p.cur().Kind != tokGT && p.cur().Kind != tokShiftRight && p.cur().Kind != tokShiftRightU {
				if err := p.parseComplexColTypeList(); err != nil {
					return tokEOF, err
				}
			}
			return kwSTRUCT, p.expectGT()
		}
		return tokEOF, p.errorf("incomplete STRUCT type definition; expected STRUCT<...>")
	case kwINTERVAL:
		p.advance()
		if p.cur().Kind == kwYEAR || p.cur().Kind == kwMONTH {
			startUnit := p.advance().Kind
			if p.match(kwTO) {
				if startUnit != kwYEAR {
					return tokEOF, p.errorf("INTERVAL MONTH TO ... is not supported")
				}
				if _, err := p.expect(kwMONTH); err != nil {
					return tokEOF, err
				}
			}
			return kwINTERVAL, nil
		}
		if startRank, ok := dayTimeIntervalRank(p.cur().Kind); ok {
			p.advance()
			if p.match(kwTO) {
				endRank, endOK := dayTimeIntervalRank(p.cur().Kind)
				if !endOK || endRank <= startRank {
					return tokEOF, p.errorf("invalid DAY-TIME interval range; ending field must be less significant than starting field")
				}
				p.advance()
			}
			return kwINTERVAL, nil
		}
		// Plain INTERVAL primitive type (no parameters): CalendarIntervalType.
		p.sawCalendarInterval = true
		return kwINTERVAL, p.parseOptionalTypeParams(kwINTERVAL, 0, false, "INTERVAL")
	}

	if ok, err := p.parseDatabricksType(); ok {
		return tokIdent, err
	}

	// Primitive / named type.
	kind, maxParams, requireParams, typeName, err := p.parsePrimitiveTypeName()
	if err != nil {
		return tokEOF, err
	}
	return kind, p.parseOptionalTypeParams(kind, maxParams, requireParams, typeName)
}

// parseDatabricksType parses the types Spark 4.0 does not have
// (sql-ref-datatypes): TIME, BLOB, FILE, GEOMETRY, GEOGRAPHY, and TIMESTAMP
// with the words for its time zone. It reports false when none comes next.
func (p *Parser) parseDatabricksType() (bool, error) {
	switch {
	case p.atWords("TIMESTAMP"), p.atWords("TIMESTAMP_NTZ"), p.atWords("TIMESTAMP_LTZ"):
		zoned := p.advance().Kind != kwTIMESTAMP
		if err := p.parsePrecision(6); err != nil {
			return true, err
		}
		if !zoned && !p.matchWords("WITH", "LOCAL", "TIME", "ZONE") {
			p.matchWords("WITHOUT", "TIME", "ZONE")
		}
		return true, nil
	case p.matchWords("BLOB"):
		return true, nil
	case p.matchWords("TIME"):
		if err := p.parsePrecision(0); err != nil {
			return true, err
		}
		p.matchWords("WITHOUT", "TIME", "ZONE")
		return true, nil
	case p.matchWords("FILE"):
		p.matchWords("EXTERNAL")
		return true, nil
	case p.matchWords("GEOMETRY"), p.matchWords("GEOGRAPHY"):
		if _, err := p.expect(tokLParen); err != nil {
			return true, err
		}
		if !p.matchAnyWord("4326", "ANY") {
			return true, p.errorf("unsupported spatial reference system %q", p.cur().Text)
		}
		_, err := p.expect(tokRParen)
		return true, err
	}
	return false, nil
}

// parsePrecision parses, in parentheses, the digits of fraction that a time
// keeps, 9 at most.
func (p *Parser) parsePrecision(least int) error {
	if p.cur().Kind != tokLParen || p.peek(1).Kind != tokInt && !p.atParameterMarker(1) {
		return nil
	}
	p.advance()
	if digits, err := strconv.Atoi(p.cur().Text); err == nil && (digits < least || digits > 9) {
		return p.errorf("expected %d to 9 digits of fraction, got %d", least, digits)
	}
	if err := p.parseIntegerLit(); err != nil {
		return err
	}
	_, err := p.expect(tokRParen)
	return err
}

func dayTimeIntervalRank(k TokenKind) (int, bool) {
	switch k {
	case kwDAY:
		return 0, true
	case kwHOUR:
		return 1, true
	case kwMINUTE:
		return 2, true
	case kwSECOND:
		return 3, true
	}
	return 0, false
}

func (p *Parser) parsePrimitiveTypeName() (TokenKind, int, bool, string, error) {
	tok := p.cur()
	switch tok.Kind {
	case kwSTRING:
		p.advance()
		if p.cur().Kind == kwCOLLATE {
			if err := p.parseCollateClause(true); err != nil {
				return tokEOF, 0, false, "", err
			}
		}
		return kwSTRING, 0, false, tok.Text, nil
	case kwCHARACTER, kwCHAR, kwVARCHAR:
		p.advance()
		return tok.Kind, 1, true, tok.Text, nil
	case kwDECIMAL, kwDEC, kwNUMERIC:
		p.advance()
		return tok.Kind, 2, false, tok.Text, nil
	case kwBOOLEAN, kwTINYINT, kwBYTE, kwSMALLINT, kwSHORT,
		kwINT, kwINTEGER, kwBIGINT, kwLONG, kwFLOAT, kwREAL, kwDOUBLE,
		kwDATE, kwBINARY, kwVOID, kwINTERVAL, kwVARIANT:
		p.advance()
		return tok.Kind, 0, false, tok.Text, nil
	default:
		if !tok.Kind.isIdentifier() {
			return tokEOF, 0, false, "", p.errorf("expected a data type, got %q", tok.Text)
		}
		return tokEOF, 0, false, "", p.errorf("unsupported data type %q", tok.Text)
	}
}

func (p *Parser) parseOptionalTypeParams(kind TokenKind, maxParams int, requireParams bool, typeName string) error {
	if p.cur().Kind != tokLParen {
		if requireParams {
			return p.errorf("data type %q requires a length parameter", typeName)
		}
		return nil
	}
	cp := p.save()
	p.advance()
	if p.cur().Kind != tokInt && !p.atParameterMarker(0) {
		p.restore(cp)
		if requireParams {
			return p.errorf("data type %q requires a length parameter", typeName)
		}
		return nil
	}
	if maxParams == 0 {
		return p.errorf("data type %q does not accept parameters", typeName)
	}
	params := []string{p.typeParamText()}
	if err := p.parseIntegerLit(); err != nil {
		return err
	}
	for p.match(tokComma) {
		params = append(params, p.typeParamText())
		if err := p.parseIntegerLit(); err != nil {
			p.restore(cp)
			return err
		}
		if len(params) > maxParams {
			return p.errorf("data type %q accepts at most %d parameter(s)", typeName, maxParams)
		}
	}
	if _, err := p.expect(tokRParen); err != nil {
		return err
	}
	if requireParams && p.cur().Kind == kwCOLLATE { // CHAR and VARCHAR
		return p.parseCollateClause(true)
	}
	if kind == kwDECIMAL || kind == kwDEC || kind == kwNUMERIC {
		prec, err := strconv.Atoi(params[0])
		if err != nil || prec > 38 {
			return p.errorf("DECIMAL precision %s exceeds maximum precision 38", params[0])
		}
		if len(params) == 2 {
			scale, err := strconv.Atoi(params[1])
			if err != nil || scale > prec {
				return p.errorf("DECIMAL scale %s cannot exceed precision %d", params[1], prec)
			}
		}
	}
	return nil
}

// typeParamText returns the coming type parameter, or 0 for a parameter
// marker, whose value no parser knows.
func (p *Parser) typeParamText() string {
	if p.atParameterMarker(0) {
		return "0"
	}
	return p.cur().Text
}

func (p *Parser) parseComplexColTypeList() error {
	if err := p.parseComplexColType(); err != nil {
		return err
	}
	for p.match(tokComma) {
		if err := p.parseComplexColType(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parseComplexColType() error {
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return err
	}
	p.match(tokColon)
	if err := p.parseDataType(); err != nil {
		return err
	}
	if p.isErrorCapturingNot() && p.peek(1).Kind == kwNULL {
		p.advance()
		p.advance()
	}
	if p.cur().Kind == kwCOMMENT {
		if err := p.parseCommentSpec(); err != nil {
			return err
		}
	}
	return nil
}

// parseColTypeList parses columns with their types and returns their names.
func (p *Parser) parseColTypeList() ([]string, error) {
	return parseSeq(p, p.parseColType)
}

func (p *Parser) parseColType() (string, error) {
	name, err := p.nameOf(p.parseErrorCapturingIdentifier)
	if err != nil {
		return "", err
	}
	if err := p.parseDataType(); err != nil {
		return "", err
	}
	if p.isErrorCapturingNot() && p.peek(1).Kind == kwNULL {
		p.advance()
		p.advance()
	}
	if p.cur().Kind == kwCOMMENT {
		if err := p.parseCommentSpec(); err != nil {
			return "", err
		}
	}
	return name, nil
}

func (p *Parser) parseDefaultExpression() error {
	if _, err := p.expect(kwDEFAULT); err != nil {
		return err
	}
	_, err := p.parseExpression()
	return err
}

func isIdentityColumnType(k TokenKind) bool {
	switch k {
	case kwBIGINT, kwLONG:
		return true
	}
	return false
}

func (p *Parser) parseGenerationExpression(colType TokenKind) error {
	if _, err := p.expect(kwGENERATED); err != nil {
		return err
	}
	if p.match(kwALWAYS) {
		if _, err := p.expect(kwAS); err != nil {
			return err
		}
		if p.match(kwIDENTITY) {
			if !isIdentityColumnType(colType) {
				return p.errorf("IDENTITY column requires BIGINT data type")
			}
			return p.parseOptionalIdentityColSpec()
		}
		if _, err := p.expect(tokLParen); err != nil {
			return err
		}
		if _, err := p.parseExpression(); err != nil {
			return err
		}
		_, err := p.expect(tokRParen)
		return err
	}
	if _, err := p.expect(kwBY); err != nil {
		return err
	}
	if _, err := p.expect(kwDEFAULT); err != nil {
		return err
	}
	if _, err := p.expect(kwAS); err != nil {
		return err
	}
	if _, err := p.expect(kwIDENTITY); err != nil {
		return err
	}
	if !isIdentityColumnType(colType) {
		return p.errorf("IDENTITY column requires BIGINT data type")
	}
	return p.parseOptionalIdentityColSpec()
}

func (p *Parser) parseOptionalIdentityColSpec() error {
	if !p.match(tokLParen) {
		return nil
	}
	var seenStart, seenIncrement bool
	for p.cur().Kind != tokRParen && p.cur().Kind != tokEOF {
		if p.match(kwSTART) {
			if seenStart {
				return p.errorf("duplicate START WITH option in IDENTITY column")
			}
			seenStart = true
			if _, err := p.expect(kwWITH); err != nil {
				return err
			}
			neg := p.match(tokMinus)
			tok := p.cur()
			if !p.match(tokInt, tokBigInt) {
				return p.errorf("expected integer or bigint for START WITH")
			}
			if !validateNumericLiteral(tok.Kind, tok.Text, neg) {
				return p.errorf("START WITH value %q out of range", tok.Text)
			}
		} else if p.match(kwINCREMENT) {
			if seenIncrement {
				return p.errorf("duplicate INCREMENT BY option in IDENTITY column")
			}
			seenIncrement = true
			if _, err := p.expect(kwBY); err != nil {
				return err
			}
			neg := p.match(tokMinus)
			tok := p.cur()
			if !p.match(tokInt, tokBigInt) {
				return p.errorf("expected integer or bigint for INCREMENT BY")
			}
			if !validateNumericLiteral(tok.Kind, tok.Text, neg) {
				return p.errorf("INCREMENT BY value %q out of range", tok.Text)
			}
			numStr := tok.Text
			if tok.Kind == tokBigInt {
				numStr = numStr[:len(numStr)-1]
			}
			if strings.TrimLeft(numStr, "0") == "" {
				return p.errorf("IDENTITY column INCREMENT BY step cannot be 0")
			}
		} else {
			return p.errorf("expected START WITH or INCREMENT BY, got %q", p.cur().Text)
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

func (p *Parser) parseQualifiedColTypeWithPositionList() error {
	if err := p.parseQualifiedColTypeWithPosition(); err != nil {
		return err
	}
	for p.match(tokComma) {
		if err := p.parseQualifiedColTypeWithPosition(); err != nil {
			return err
		}
	}
	return nil
}

// parseTableSchemaDataType parses the type of a column ALTER TABLE ADD or
// REPLACE COLUMNS adds. Spark v4.0.5 refuses a calendar INTERVAL anywhere in
// it (_LEGACY_ERROR_TEMP_1183: Cannot use "INTERVAL" type in the table
// schema); INTERVAL YEAR, INTERVAL DAY and the other ANSI intervals are
// allowed.
func (p *Parser) parseTableSchemaDataType() error {
	prev := p.sawCalendarInterval
	p.sawCalendarInterval = false
	err := p.parseDataType()
	saw := p.sawCalendarInterval
	p.sawCalendarInterval = prev
	if err != nil {
		return err
	}
	if saw {
		return p.errorf("cannot use INTERVAL type in the table schema")
	}
	return nil
}

func (p *Parser) parseQualifiedColTypeWithPosition() error {
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	if err := p.parseTableSchemaDataType(); err != nil {
		return err
	}
	var seenNotNull, seenDefault, seenComment, seenPosition, seenMask bool
	for {
		switch {
		case p.isNot() && p.peek(1).Kind == kwNULL:
			if seenNotNull {
				return p.errorf("duplicate NOT NULL descriptor in column definition")
			}
			seenNotNull = true
			p.advance()
			p.advance()
		case p.cur().Kind == kwDEFAULT:
			if seenDefault {
				return p.errorf("duplicate DEFAULT descriptor in column definition")
			}
			seenDefault = true
			if err := p.parseDefaultExpression(); err != nil {
				return err
			}
		case p.cur().Kind == kwCOMMENT:
			if seenComment {
				return p.errorf("duplicate COMMENT descriptor in column definition")
			}
			seenComment = true
			if err := p.parseCommentSpec(); err != nil {
				return err
			}
		case p.cur().Kind == kwFIRST || p.cur().Kind == kwAFTER:
			if seenPosition {
				return p.errorf("duplicate column position descriptor in column definition")
			}
			seenPosition = true
			if err := p.parseColPosition(); err != nil {
				return err
			}
		case p.atWords("MASK"):
			if seenMask {
				return p.errorf("duplicate MASK descriptor in column definition")
			}
			seenMask = true
			if err := p.parseColumnMask(); err != nil {
				return err
			}
		default:
			return nil
		}
	}
}

func (p *Parser) parseColPosition() error {
	if p.match(kwFIRST) {
		return nil
	}
	if p.match(kwAFTER) {
		_, err := p.parseErrorCapturingIdentifier()
		return err
	}
	return p.errorf("expected FIRST or AFTER")
}

// parsePropertyList parses setter key-value property lists
// (`TBLPROPERTIES`, `DBPROPERTIES`, `SERDEPROPERTIES`, `OPTIONS`, `WITH (...)`),
// requiring a value for every property and rejecting duplicate keys just as
// Spark v4.0.5 visitPropertyList / visitPropertyKeyValues does.
func (p *Parser) parsePropertyList() error {
	_, err := p.parsePropertyListWithKeys()
	return err
}

func (p *Parser) parsePropertyListWithKeys() (map[string]struct{}, error) {
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	for {
		key, err := p.parseProperty()
		if err != nil {
			return nil, err
		}
		if _, dup := seen[key]; dup {
			return nil, p.errorf("duplicate property key %q", key)
		}
		seen[key] = struct{}{}
		if !p.match(tokComma) {
			break
		}
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return seen, nil
}

// parseTablePropertyList parses a table property list and rejects Spark v4.0.5
// reserved table property keys (provider, location, owner, external).
func (p *Parser) parseTablePropertyList() error {
	keys, err := p.parsePropertyListWithKeys()
	if err != nil {
		return err
	}
	return checkReservedTablePropertyKeys(p, keys)
}

// parseTablePropertyKeyList parses an UNSET TBLPROPERTIES key list and rejects
// Spark v4.0.5 reserved table property keys.
func (p *Parser) parseTablePropertyKeyList() error {
	keys, err := p.parsePropertyKeyListWithKeys()
	if err != nil {
		return err
	}
	return checkReservedTablePropertyKeys(p, keys)
}

func checkReservedTablePropertyKeys(p *Parser, keys map[string]struct{}) error {
	for k := range keys {
		switch k {
		case "provider", "location", "owner", "external":
			return p.errorf("%q is a reserved table property", k)
		}
	}
	return nil
}

// parseNamespacePropertyList parses a namespace property list and rejects
// Spark v4.0.5 reserved namespace property keys (location, owner).
func (p *Parser) parseNamespacePropertyList() error {
	keys, err := p.parsePropertyListWithKeys()
	if err != nil {
		return err
	}
	return checkReservedNamespacePropertyKeys(p, keys)
}

// parseNamespacePropertyKeyList parses an UNSET NAMESPACE PROPERTIES key list
// and rejects Spark v4.0.5 reserved namespace property keys.
func (p *Parser) parseNamespacePropertyKeyList() error {
	keys, err := p.parsePropertyKeyListWithKeys()
	if err != nil {
		return err
	}
	return checkReservedNamespacePropertyKeys(p, keys)
}

func checkReservedNamespacePropertyKeys(p *Parser, keys map[string]struct{}) error {
	for k := range keys {
		switch k {
		case "location", "owner":
			return p.errorf("%q is a reserved namespace property", k)
		}
	}
	return nil
}

// parsePropertyKeyList parses unsetter key-only property lists
// (`UNSET TBLPROPERTIES`, `UNSET DBPROPERTIES/PROPERTIES`), forbidding values
// and duplicate keys just as Spark v4.0.5 visitPropertyKeys does.
func (p *Parser) parsePropertyKeyList() error {
	_, err := p.parsePropertyKeyListWithKeys()
	return err
}

func (p *Parser) parsePropertyKeyListWithKeys() (map[string]struct{}, error) {
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	for {
		key, err := p.parsePropertyKey()
		if err != nil {
			return nil, err
		}
		if _, dup := seen[key]; dup {
			return nil, p.errorf("duplicate property key %q", key)
		}
		seen[key] = struct{}{}
		if !p.match(tokComma) {
			break
		}
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return seen, nil
}

func (p *Parser) parseProperty() (string, error) {
	key, err := p.parsePropertyKey()
	if err != nil {
		return "", err
	}
	p.match(tokEq)
	if err := p.parsePropertyValue(); err != nil {
		return "", err
	}
	return key, nil
}

func (p *Parser) parsePropertyKey() (string, error) {
	if p.atStringLit() {
		first := p.pos
		if err := p.parseStringLit(); err != nil {
			return "", err
		}
		// 'key' 'value' is a pair without its =, not a key of two strings.
		if p.pos > first+1 && p.toks[first].Kind != tokColon && (p.cur().Kind == tokComma || p.cur().Kind == tokRParen) {
			p.pos = first + 1
		}
		var key strings.Builder
		for _, tok := range p.toks[first:p.pos] {
			if tok.Kind == tokString || tok.Kind == tokDoubleQuoted {
				key.WriteString(decodePropertyKey(tok.Text, true))
			} else {
				key.WriteString(tok.Text)
			}
		}
		return key.String(), nil
	}
	raw, err := p.parseMultipartIdentifier()
	if err != nil {
		return "", err
	}
	parts := splitMultipartIdent(raw)
	for i := range parts {
		parts[i] = exactIdentName(parts[i])
	}
	return strings.Join(parts, "."), nil
}

func (p *Parser) parsePropertyValue() error {
	if p.atStringLit() {
		return p.parseStringLit()
	}
	switch p.cur().Kind {
	case tokInt, tokDecimal, kwTRUE, kwFALSE:
		p.advance()
		return nil
	default:
		return p.errorf("expected property value, got %q", p.cur().Text)
	}
}

func (p *Parser) parseExpressionPropertyList() (hasPath bool, err error) {
	if _, err := p.expect(tokLParen); err != nil {
		return false, err
	}
	for {
		key, err := p.parseExpressionProperty()
		if err != nil {
			return false, err
		}
		if strings.EqualFold(key, "path") {
			hasPath = true
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err = p.expect(tokRParen)
	return hasPath, err
}

func (p *Parser) parseExpressionProperty() (string, error) {
	key, err := p.parsePropertyKey()
	if err != nil {
		return "", err
	}
	if !p.match(tokEq) && (p.cur().Kind == tokComma || p.cur().Kind == tokRParen) {
		return "", p.errorf("a value must be specified for OPTIONS property key")
	}
	valStart := p.pos
	if _, err := p.parseExpression(); err != nil {
		return "", err
	}
	if strings.EqualFold(key, "path") && !isStringLiteralTokens(p.toks[valStart:p.pos]) {
		return "", p.errorf("table option 'path' must be a string literal")
	}
	return key, nil
}

// isStringLiteralTokens reports whether toks consists solely of one or more
// adjacent string literal tokens, optionally wrapped in balanced parentheses
// (matching Spark v4.0.5 AstBuilder.cleanTableOptions for the 'path' option).
func isStringLiteralTokens(toks []Token) bool {
	for len(toks) >= 2 && toks[0].Kind == tokLParen && toks[len(toks)-1].Kind == tokRParen {
		depth := 0
		wrapsWhole := true
		for i := 0; i < len(toks)-1; i++ {
			switch toks[i].Kind {
			case tokLParen:
				depth++
			case tokRParen:
				depth--
				if depth == 0 {
					wrapsWhole = false
				}
			}
		}
		if !wrapsWhole {
			break
		}
		toks = toks[1 : len(toks)-1]
	}
	if len(toks) == 0 {
		return false
	}
	for _, t := range toks {
		if t.Kind != tokString && t.Kind != tokDoubleQuoted {
			return false
		}
	}
	return true
}

func (p *Parser) parsePartitionSpec(requireValues bool) error {
	_, err := p.parsePartitionSpecDynamic(requireValues)
	return err
}

func (p *Parser) parsePartitionSpecDynamic(requireValues bool) (hasDynamic bool, err error) {
	if _, err := p.expect(kwPARTITION); err != nil {
		return false, err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return false, err
	}
	seen := make(map[string]struct{})
	for {
		key, err := p.parseIdentifier()
		if err != nil {
			return false, err
		}
		norm := normalizeIdentName(key)
		if _, dup := seen[norm]; dup {
			return false, p.errorf("duplicate partition key %q in PARTITION specification", key)
		}
		seen[norm] = struct{}{}
		if p.match(tokEq) {
			if p.cur().Kind == kwDEFAULT {
				return false, p.errorf("DEFAULT is not allowed in PARTITION specification")
			}
			if err := p.parseConstant(); err != nil {
				return false, err
			}
		} else {
			if requireValues {
				return false, p.errorf("partition key %q must specify a value", key)
			}
			hasDynamic = true
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err = p.expect(tokRParen)
	return hasDynamic, err
}

func (p *Parser) parsePartitionSpecLocation() error {
	if err := p.parsePartitionSpec(true); err != nil {
		return err
	}
	if p.cur().Kind == kwLOCATION {
		return p.parseLocationSpec()
	}
	return nil
}

func (p *Parser) parseTableProvider() error {
	if _, err := p.expect(kwUSING); err != nil {
		return err
	}
	_, err := p.parseMultipartIdentifier()
	return err
}

func (p *Parser) parseClusterBySpec() error {
	if _, err := p.expect(kwCLUSTER); err != nil {
		return err
	}
	if _, err := p.expect(kwBY); err != nil {
		return err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if _, err := p.parseMultipartIdentifierList(); err != nil {
		return err
	}
	_, err := p.expect(tokRParen)
	return err
}

func (p *Parser) parseBucketSpec() error {
	if _, err := p.expect(kwCLUSTERED); err != nil {
		return err
	}
	if _, err := p.expect(kwBY); err != nil {
		return err
	}
	if _, err := p.parseIdentifierList(); err != nil {
		return err
	}
	if p.match(kwSORTED) {
		if _, err := p.expect(kwBY); err != nil {
			return err
		}
		if err := p.parseBucketOrderedIdentifierList(); err != nil {
			return err
		}
	}
	if _, err := p.expect(kwINTO); err != nil {
		return err
	}
	if p.matchParameterMarker() {
		_, err := p.expect(kwBUCKETS)
		return err
	}
	numTok, err := p.expect(tokInt)
	if err != nil {
		return err
	}
	n, convErr := strconv.ParseInt(numTok.Text, 10, 32)
	if convErr != nil || n <= 0 || n > 100000 {
		return p.errorf("number of buckets must be between 1 and 100000, got %q", numTok.Text)
	}
	_, err = p.expect(kwBUCKETS)
	return err
}

func (p *Parser) parseBucketOrderedIdentifierList() error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	for {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
		if p.match(kwDESC) {
			return p.errorf("bucket sort column ordering must be ASC")
		}
		p.match(kwASC)
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

type rowFormatKind int

const (
	rowFormatNone rowFormatKind = iota
	rowFormatDelimited
	rowFormatSerde
)

func (p *Parser) parseRowFormatKind() (rowFormatKind, error) {
	if _, err := p.expect(kwROW); err != nil {
		return rowFormatNone, err
	}
	if _, err := p.expect(kwFORMAT); err != nil {
		return rowFormatNone, err
	}
	if p.match(kwSERDE) {
		if err := p.parseStringLit(); err != nil {
			return rowFormatNone, err
		}
		if p.match(kwWITH) {
			if _, err := p.expect(kwSERDEPROPERTIES); err != nil {
				return rowFormatNone, err
			}
			return rowFormatSerde, p.parsePropertyList()
		}
		return rowFormatSerde, nil
	}
	if _, err := p.expect(kwDELIMITED); err != nil {
		return rowFormatNone, err
	}
	if p.match(kwFIELDS) {
		if _, err := p.expect(kwTERMINATED); err != nil {
			return rowFormatNone, err
		}
		if _, err := p.expect(kwBY); err != nil {
			return rowFormatNone, err
		}
		if err := p.parseStringLit(); err != nil {
			return rowFormatNone, err
		}
		if p.match(kwESCAPED) {
			if _, err := p.expect(kwBY); err != nil {
				return rowFormatNone, err
			}
			if err := p.parseStringLit(); err != nil {
				return rowFormatNone, err
			}
		}
	}
	if p.match(kwCOLLECTION) {
		if _, err := p.expect(kwITEMS); err != nil {
			return rowFormatNone, err
		}
		if _, err := p.expect(kwTERMINATED); err != nil {
			return rowFormatNone, err
		}
		if _, err := p.expect(kwBY); err != nil {
			return rowFormatNone, err
		}
		if err := p.parseStringLit(); err != nil {
			return rowFormatNone, err
		}
	}
	if p.match(kwMAP) {
		if _, err := p.expect(kwKEYS); err != nil {
			return rowFormatNone, err
		}
		if _, err := p.expect(kwTERMINATED); err != nil {
			return rowFormatNone, err
		}
		if _, err := p.expect(kwBY); err != nil {
			return rowFormatNone, err
		}
		if err := p.parseStringLit(); err != nil {
			return rowFormatNone, err
		}
	}
	if p.match(kwLINES) {
		if _, err := p.expect(kwTERMINATED); err != nil {
			return rowFormatNone, err
		}
		if _, err := p.expect(kwBY); err != nil {
			return rowFormatNone, err
		}
		if !p.isStringLit() {
			return rowFormatNone, p.errorf("expected string literal after LINES TERMINATED BY")
		}
		tok := p.advance()
		if unquoteStringLit(tok.Text) != "\n" {
			return rowFormatNone, p.errorf("LINES TERMINATED BY only supports newline '\\n'")
		}
	}
	if p.match(kwNULL) {
		if _, err := p.expect(kwDEFINED); err != nil {
			return rowFormatNone, err
		}
		if _, err := p.expect(kwAS); err != nil {
			return rowFormatNone, err
		}
		if err := p.parseStringLit(); err != nil {
			return rowFormatNone, err
		}
	}
	return rowFormatDelimited, nil
}

// validateRowAndFileFormat checks Spark v4.0.5 AstBuilder compatibility rules
// between ROW FORMAT and STORED AS <format>:
//   - ROW FORMAT DELIMITED is only compatible with 'textfile' (or INPUTFORMAT/OUTPUTFORMAT).
//   - ROW FORMAT SERDE is incompatible with formats that specify their own serde
//     ('parquet', 'orc', 'avro').
func validateRowAndFileFormat(rf rowFormatKind, fileFormat string) string {
	if rf == rowFormatNone || fileFormat == "" {
		return ""
	}
	fmtLower := strings.ToLower(exactIdentName(fileFormat))
	switch rf {
	case rowFormatDelimited:
		if fmtLower != "textfile" {
			return "ROW FORMAT DELIMITED is only compatible with TEXTFILE"
		}
	case rowFormatSerde:
		switch fmtLower {
		case "textfile", "sequencefile", "rcfile":
		default:
			return "ROW FORMAT SERDE is incompatible with " + fileFormat
		}
	}
	return ""
}

func (p *Parser) parseCreateFileFormat(validateHiveSerDe bool) (string, error) {
	if _, err := p.expect(kwSTORED); err != nil {
		return "", err
	}
	if p.match(kwAS) {
		if p.match(kwINPUTFORMAT) {
			if err := p.parseStringLit(); err != nil {
				return "", err
			}
			if _, err := p.expect(kwOUTPUTFORMAT); err != nil {
				return "", err
			}
			return "", p.parseStringLit()
		}
		name, err := p.parseIdentifier()
		if err != nil {
			return "", err
		}
		if validateHiveSerDe && !isValidHiveSerDeFormat(name) {
			return "", p.errorf("unsupported STORED AS file format %q", name)
		}
		return name, nil
	}
	return "", p.errorf("STORED BY is not valid")
}

func (p *Parser) parsePartitionFieldList() (bool, error) {
	if _, err := p.expect(tokLParen); err != nil {
		return false, err
	}
	hasTypedCol, hasTransform := false, false
	for {
		typed, err := p.parsePartitionField()
		if err != nil {
			return false, err
		}
		if typed {
			hasTypedCol = true
		} else {
			hasTransform = true
		}
		if !p.match(tokComma) {
			break
		}
	}
	if _, err := p.expect(tokRParen); err != nil {
		return false, err
	}
	// AstBuilder.partitionExpressions (Spark v4.0.5) refuses a list holding
	// both a transform and a typed column: "PARTITION BY: Cannot mix
	// partition expressions and partition columns".
	if hasTypedCol && hasTransform {
		return false, p.errorf("PARTITION BY: cannot mix partition expressions and partition columns")
	}
	return hasTypedCol, nil
}

func (p *Parser) parsePartitionField() (bool, error) {
	// partitionField : transform | colType ;
	// Try transform first if it's ident(args) or ident(.ident)* followed by ',' or ')'.
	cp := p.save()
	builtinErr, err := p.parseTransform()
	if builtinErr != nil {
		return false, builtinErr
	}
	if err == nil && (p.cur().Kind == tokComma || p.cur().Kind == tokRParen) {
		return false, nil
	}
	p.restore(cp)
	_, err = p.parseColType()
	return true, err
}

type transformArgKind int

const (
	transformArgCol transformArgKind = iota
	transformArgInt
	transformArgOtherLit
)

func (p *Parser) parseTransform() (builtinErr error, parseErr error) {
	if p.cur().Kind.isIdentifier() && p.peek(1).Kind == tokLParen {
		nameTok := p.advanceName()
		p.advance() // '('
		var argKinds []transformArgKind
		for {
			cp := p.save()
			tok0 := p.cur().Kind
			tok1 := p.peek(1).Kind
			isIntLit := tok0 == tokInt || ((tok0 == tokMinus || tok0 == tokPlus) && tok1 == tokInt)
			if err := p.parseConstant(); err == nil && (p.cur().Kind == tokComma || p.cur().Kind == tokRParen) {
				if isIntLit {
					argKinds = append(argKinds, transformArgInt)
				} else {
					argKinds = append(argKinds, transformArgOtherLit)
				}
			} else {
				p.restore(cp)
				if _, err := p.parseQualifiedName(); err != nil {
					return nil, err
				}
				argKinds = append(argKinds, transformArgCol)
			}
			if !p.match(tokComma) {
				break
			}
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
		// Enforce Spark v4.0.5 AstBuilder.visitPartitionTransform built-in rules.
		switch strings.ToLower(exactIdentName(nameTok.Text)) {
		case "years", "months", "days", "hours", "identity":
			if len(argKinds) != 1 {
				return p.errorf("partition transform %q requires exactly 1 argument", nameTok.Text), nil
			}
			if argKinds[0] != transformArgCol {
				return p.errorf("partition transform %q requires a column reference argument", nameTok.Text), nil
			}
		case "bucket":
			if len(argKinds) == 0 || argKinds[0] != transformArgInt {
				return p.errorf("bucket partition transform requires an integer number of buckets as first argument"), nil
			}
			for _, ak := range argKinds[1:] {
				if ak != transformArgCol {
					return p.errorf("bucket partition transform requires column reference arguments after bucket count"), nil
				}
			}
		}
		return nil, nil
	}
	_, err := p.parseQualifiedName()
	return nil, err
}

func (p *Parser) parseRoutineCharacteristics() error {
	var seenLanguage, seenDet, seenDataAccess, seenNullCall, seenComment, seenSecurity, seenCollation bool
	for {
		switch {
		case p.atWords("DEFAULT", "COLLATION"):
			if seenCollation {
				return p.errorf("duplicate DEFAULT COLLATION clause in CREATE FUNCTION")
			}
			seenCollation = true
			if err := p.parseCollationSpec(); err != nil {
				return err
			}
		case p.match(kwLANGUAGE):
			if seenLanguage {
				return p.errorf("duplicate LANGUAGE clause in CREATE FUNCTION")
			}
			seenLanguage = true
			if !p.match(kwSQL) {
				return p.errorf("unsupported language for SQL user-defined function: %q", p.cur().Text)
			}
		case p.cur().Kind == kwSPECIFIC:
			return p.errorf("SQL function with SPECIFIC name is not supported")
		case p.match(kwDETERMINISTIC):
			if seenDet {
				return p.errorf("duplicate DETERMINISTIC clause in CREATE FUNCTION")
			}
			seenDet = true
		case p.cur().Kind == kwNOT && p.peek(1).Kind == kwDETERMINISTIC:
			if seenDet {
				return p.errorf("duplicate DETERMINISTIC clause in CREATE FUNCTION")
			}
			seenDet = true
			p.advance()
			p.advance()
		case p.cur().Kind == kwNO:
			return p.errorf("SQL function with NO SQL is not supported")
		case p.match(kwCONTAINS):
			if seenDataAccess {
				return p.errorf("duplicate SQL data access clause in CREATE FUNCTION")
			}
			seenDataAccess = true
			if _, err := p.expect(kwSQL); err != nil {
				return err
			}
		case p.match(kwREADS):
			if seenDataAccess {
				return p.errorf("duplicate SQL data access clause in CREATE FUNCTION")
			}
			seenDataAccess = true
			if _, err := p.expect(kwSQL); err != nil {
				return err
			}
			if _, err := p.expect(kwDATA); err != nil {
				return err
			}
		case p.cur().Kind == kwMODIFIES:
			return p.errorf("SQL function with MODIFIES SQL DATA is not supported")
		case p.cur().Kind == kwRETURNS && p.peek(1).Kind == kwNULL:
			return p.errorf("SQL function with RETURNS NULL ON NULL INPUT is not supported")
		case p.match(kwCALLED):
			if seenNullCall {
				return p.errorf("duplicate CALLED ON NULL INPUT clause in CREATE FUNCTION")
			}
			seenNullCall = true
			if _, err := p.expect(kwON); err != nil {
				return err
			}
			if _, err := p.expect(kwNULL); err != nil {
				return err
			}
			if _, err := p.expect(kwINPUT); err != nil {
				return err
			}
		case p.cur().Kind == kwCOMMENT:
			if seenComment {
				return p.errorf("duplicate COMMENT clause in CREATE FUNCTION")
			}
			seenComment = true
			if err := p.parseCommentSpec(); err != nil {
				return err
			}
		case p.cur().Kind == kwSQL && p.peek(1).Kind == kwSECURITY:
			if seenSecurity {
				return p.errorf("duplicate SQL SECURITY clause in CREATE FUNCTION")
			}
			seenSecurity = true
			p.advance()
			p.advance()
			if !p.match(kwDEFINER) {
				return p.errorf("SQL function with SQL SECURITY %q is not supported", p.cur().Text)
			}
		default:
			return nil
		}
	}
}
