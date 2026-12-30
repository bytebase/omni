package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// COPY INTO <table>, COPY INTO <location> and COPY FILES
// ---------------------------------------------------------------------------
//
// Every option after the source is a property (properties.go), whatever its name:
// the server looks FILE_FORMAT, ON_ERROR and the rest up once the statement runs.
//
// A stage reference and an unquoted file:// path hold text the lexer reads
// otherwise ('//' starts a comment), so both are read from the source.

// parseCopyStmt parses a COPY statement and dispatches on the destination:
//
//	COPY INTO <table>    ...    (load)   → parseCopyIntoTable
//	COPY INTO <location> ...    (unload) → parseCopyIntoLocation
//
// A location is a stage or a string. The COPY keyword has NOT been consumed.
func (p *Parser) parseCopyStmt() (ast.Node, error) {
	copyTok := p.advance() // consume COPY
	if p.curWord("FILES") && p.nextIs(kwINTO) {
		return p.parseCopyFiles(copyTok.Loc)
	}
	if _, err := p.expect(kwINTO); err != nil {
		return nil, err
	}

	if p.startsStageLocation() {
		return p.parseCopyIntoLocation(copyTok.Loc)
	}
	return p.parseCopyIntoTable(copyTok.Loc)
}

// ---------------------------------------------------------------------------
// COPY INTO <table> (load)
// ---------------------------------------------------------------------------

// parseCopyIntoTable parses the load form. cur is the target table; start is the
// Loc of the COPY keyword.
//
//	COPY INTO <table> [ ( <col> [ , ... ] ) ]
//	  [ FROM { <location> | ( <query> ) | TABLE( ... ) } ] [ <properties> ]
//
// No page has TABLE( ... ), and the page requires FROM; without it, the server
// loads the table's own stage.
//
//	https://docs.snowflake.com/en/sql-reference/sql/copy-into-table
func (p *Parser) parseCopyIntoTable(start ast.Loc) (ast.Node, error) {
	target, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt := &ast.CopyIntoTableStmt{Target: target, Loc: ast.Loc{Start: start.Start}}
	if p.curIs('(') {
		if stmt.Columns, err = p.parseIdentListInParens(); err != nil {
			return nil, err
		}
	}
	if p.curIs(kwFROM) {
		p.advance() // consume FROM
		switch {
		case p.curIs('('):
			var sub *ast.SubqueryExpr
			if sub, err = p.parseSubquery(); err == nil {
				stmt.FromQuery = sub.Query
			}
		case p.curIs(kwTABLE):
			stmt.FromTable = &ast.TableRef{Loc: p.cur.Loc}
			err = p.parseTableCall(stmt.FromTable)
			stmt.FromTable.Loc.End = p.prev.Loc.End
			if err == nil && stmt.FromTable.FuncCall == nil {
				loc := stmt.FromTable.Loc
				err = &ParseError{Position: loc.Start, End: loc.End, Message: "COPY INTO reads a TABLE( ... ) of a function call"}
			}
		default:
			stmt.From, err = p.parseStageLocation()
		}
		if err != nil {
			return nil, err
		}
	}
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// COPY INTO <location> (unload)
// ---------------------------------------------------------------------------

// parseCopyIntoLocation parses the unload form. cur is the location; start is
// the Loc of the COPY keyword.
//
//	COPY INTO <location> FROM { <table> | ( <query> ) }
//	  [ PARTITION BY <expr> ] [ <properties> ]
//
// The page writes an external location's STORAGE_INTEGRATION, CREDENTIALS and
// ENCRYPTION before FROM, and HEADER with no value; the server refuses both.
//
//	https://docs.snowflake.com/en/sql-reference/sql/copy-into-location
func (p *Parser) parseCopyIntoLocation(start ast.Loc) (ast.Node, error) {
	into, err := p.parseStageLocation()
	if err != nil {
		return nil, err
	}
	stmt := &ast.CopyIntoLocationStmt{Into: into, Loc: ast.Loc{Start: start.Start}}
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	if p.curIs('(') {
		sub, err := p.parseSubquery()
		if err != nil {
			return nil, err
		}
		stmt.FromQuery = sub.Query
	} else if stmt.FromTable, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if p.curIs(kwPARTITION) {
		p.advance() // consume PARTITION
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		if stmt.Partition, err = p.parseExpr(); err != nil {
			return nil, err
		}
	}
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// COPY FILES
// ---------------------------------------------------------------------------

// parseCopyFiles parses
//
//	COPY FILES INTO @[<namespace>.]<stage_name>[/<path>/]
//	  FROM @[<namespace>.]<stage_name>[/<path>/]
//	  [ FILES = ( '<file_name>' [ , ... ] ) ] [ PATTERN = '<regex_pattern>' ]
//	  [ DETAILED_OUTPUT = { TRUE | FALSE } ]
//	COPY FILES INTO @[<namespace>.]<stage_name>[/<path>/]
//	  FROM ( SELECT <existing_url> [ , <new_filename> ] FROM ... )
//	  [ DETAILED_OUTPUT = { TRUE | FALSE } ]
//
// cur is FILES; start is the Loc of the COPY keyword.
// https://docs.snowflake.com/en/sql-reference/sql/copy-files
func (p *Parser) parseCopyFiles(start ast.Loc) (ast.Node, error) {
	p.advance() // consume FILES
	p.advance() // consume INTO
	stmt := &ast.CopyFilesStmt{Loc: ast.Loc{Start: start.Start}}
	into, err := p.parseStageLocation()
	if err != nil {
		return nil, err
	}
	stmt.Into = into
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	if p.curIs('(') {
		p.advance() // consume '('
		if !p.curIs(kwSELECT) {
			return nil, p.syntaxErrorAtCur()
		}
		q, err := p.parseQueryExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		stmt.FromQuery = q
	} else {
		from, err := p.parseStageLocation()
		if err != nil {
			return nil, err
		}
		stmt.From = from
	}
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// Shared: stage / location parsing
// ---------------------------------------------------------------------------

// startsStageLocation reports whether cur begins a location, a stage or a
// string, and not a table's name.
func (p *Parser) startsStageLocation() bool {
	return p.curIs('@') || p.curIs(tokString)
}

// parseStageLocation reads
//
//	@<stage>[/<path>] | '<location>' | IDENTIFIER( ... )
//
// The server takes any string: it looks for the stage or the URI later.
func (p *Parser) parseStageLocation() (*ast.StageLocation, error) {
	switch {
	case p.curIs(tokString):
		tok := p.advance()
		loc := &ast.StageLocation{Kind: ast.StageExternal, Raw: tok.Str, Loc: tok.Loc}
		if strings.HasPrefix(tok.Str, "@") {
			loc.Kind = ast.StageRef
		}
		return loc, nil
	case p.curIs(kwIDENTIFIER) && p.nextIs('('):
		name, err := p.parseIdentifierFuncPart()
		if err != nil {
			return nil, err
		}
		return &ast.StageLocation{Kind: ast.StageRef, Raw: name.Name, Loc: name.Loc}, nil
	}
	return p.parseStageRef()
}

// parseStageRef reads a stage reference verbatim from the source, because a path
// holds text the lexer reads otherwise (@s/dt=2024-01-01//a.csv). The server
// reads a lone '@' as one.
func (p *Parser) parseStageRef() (*ast.StageLocation, error) {
	if !p.curIs('@') {
		return nil, p.syntaxErrorAtCur()
	}
	start := p.cur.Loc.Start - p.base
	i := stageRefEnd(p.input, start)
	if i < len(p.input) && (p.input[i] == '"' || p.input[i] == '\'') {
		return nil, p.syntaxErrorAtCur()
	}
	stage := &ast.StageLocation{
		Kind: ast.StageRef,
		Raw:  p.input[start:i],
		Loc:  ast.Loc{Start: start + p.base, End: i + p.base},
	}
	p.repositionLexer(i)
	p.prev = Token{Type: '@', Str: stage.Raw, Loc: stage.Loc}
	return stage, nil
}

// isStagePathToken reports whether a token type may appear inside a stage path
// after the leading '@'. Stage paths are composed of name parts and the
// separators % ~ / . — plus '$' which the lexer can emit when a path segment is
// scanned as a $-variable (rare but harmless to allow). Structural punctuation
// (comma, parens), operators, and EOF terminate the path.
func (p *Parser) isStagePathToken(tokType int) bool {
	switch tokType {
	case '%', '~', '/', '.', '$':
		return true
	case tokIdent, tokQuotedIdent, tokVariable:
		return true
	}
	// Numbers can appear in path segments (e.g. @stage/2020/data).
	if tokType == tokInt || tokType == tokFloat || tokType == tokReal {
		return true
	}
	// Keywords may appear as path segment names (the lexer keywordizes words
	// like DATA, RESULT, etc.). Any keyword constant is >= 700.
	return tokType >= 700
}

// ---------------------------------------------------------------------------
// Shared: local file paths (PUT source / GET target)
// ---------------------------------------------------------------------------

// parseLocalFile reads a client's path, which PUT and GET write as a string or
// as an unquoted file:// URI.
func (p *Parser) parseLocalFile() (*ast.StageLocation, error) {
	if p.curIs(tokString) {
		tok := p.advance()
		return &ast.StageLocation{Kind: ast.StageLocalFile, Raw: tok.Str, Loc: tok.Loc}, nil
	}
	if p.curIsWord("FILE") && p.lookaheadColonSlashSlash() {
		return p.scanRawLocation()
	}
	return nil, p.syntaxErrorAtCur()
}

// curIsWord reports whether the current token is an identifier or keyword whose
// uppercased text equals upper.
func (p *Parser) curIsWord(upper string) bool {
	if p.cur.Str != "" && strings.ToUpper(p.cur.Str) == upper {
		return true
	}
	p.wantWords(upper)
	return false
}

// peekIsWord reports whether the next token (one past cur) has the given
// uppercase spelling, treating keyword and identifier tokens uniformly by
// their text. Used for one-token lookahead disambiguation of non-reserved
// object qualifiers (e.g. NETWORK RULE vs NETWORK POLICY, where RULE is not a
// reserved keyword).
func (p *Parser) peekIsWord(upper string) bool {
	if next := p.peekNext(); next.Str != "" && strings.ToUpper(next.Str) == upper {
		return true
	}
	p.wantNextWords(upper)
	return false
}

// lookaheadColonSlashSlash reports whether the source immediately following the
// current token is "://" — i.e. the current 'file' word begins a file:// URI.
// It inspects the raw source rather than tokens because '//' is lexed as a
// comment and would not appear as a token.
func (p *Parser) lookaheadColonSlashSlash() bool {
	// Position just past the current token, in input-relative coordinates.
	i := p.cur.Loc.End - p.base
	return i >= 0 && i+3 <= len(p.input) && p.input[i:i+3] == "://"
}

// scanRawLocation scans an unquoted file:// location directly from the source,
// starting at the current token, consuming everything up to the next ASCII
// whitespace byte (or end of segment), then re-syncs the lexer to that point.
// file:// paths never contain spaces (a path with spaces is single-quoted), so
// whitespace is the correct terminator.
func (p *Parser) scanRawLocation() (*ast.StageLocation, error) {
	startAbs := p.cur.Loc.Start
	i := startAbs - p.base // input-relative scan cursor
	for i < len(p.input) {
		c := p.input[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			break
		}
		i++
	}
	endAbs := i + p.base
	raw := p.input[startAbs-p.base : i]

	// Re-sync the lexer to endAbs (input-relative) and re-prime cur. Because
	// scanRawLocation bypassed the token stream, both the buffered lookahead and
	// the current token must be discarded and re-read from the new position.
	p.lexer.pos = i
	p.hasNext = false
	p.advance()

	return &ast.StageLocation{
		Kind: ast.StageLocalFile,
		Raw:  raw,
		Loc:  ast.Loc{Start: startAbs, End: endAbs},
	}, nil
}

// srcSlice returns the verbatim source text spanning the absolute byte range
// [startAbs, endAbs). Token Locs are absolute (input-relative + base), while
// p.input is the input-relative segment, so the base offset is subtracted.
func (p *Parser) srcSlice(startAbs, endAbs int) string {
	lo := startAbs - p.base
	hi := endAbs - p.base
	if lo < 0 {
		lo = 0
	}
	if hi > len(p.input) {
		hi = len(p.input)
	}
	if lo > hi {
		return ""
	}
	return p.input[lo:hi]
}

// curIsLiteral reports whether the current token is a string or numeric literal.
func (p *Parser) curIsLiteral() bool {
	switch {
	case p.curIs(tokString), p.curIs(tokInt), p.curIs(tokFloat), p.curIs(tokReal):
		return true
	}
	return false
}

// parseCopyLiteral parses one string or number.
func (p *Parser) parseCopyLiteral() (*ast.Literal, error) {
	switch {
	case p.curIs(tokString):
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitString, Value: tok.Str, Loc: tok.Loc}, nil
	case p.curIs(tokInt):
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitInt, Value: tok.Str, Ival: tok.Ival, Loc: tok.Loc}, nil
	case p.curIs(tokFloat), p.curIs(tokReal):
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitFloat, Value: tok.Str, Loc: tok.Loc}, nil
	}
	return nil, p.syntaxErrorAtCur()
}
