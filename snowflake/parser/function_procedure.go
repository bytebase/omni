package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Functions and procedures
// ---------------------------------------------------------------------------
//
// The server reads every kind of function, and a procedure, by one grammar:
//
//	CREATE [ OR { REPLACE | ALTER } ] [ TEMP | TEMPORARY | VOLATILE ] [ SECURE ]
//	  { [ AGGREGATE | EXTERNAL | DATA METRIC | AI ] FUNCTION | PROCEDURE } [ IF NOT EXISTS ] <name>
//	  ( [ <arg> [ , ... ] ] )
//	  [ COPY GRANTS ]
//	  [ RETURNS { <type> | TABLE ( [ <arg> [ , ... ] ] ) } [ [ NOT ] NULL ] ]
//	  [ LANGUAGE <language> ]
//	  [ STRICT | CALLED ON NULL INPUT | RETURNS NULL ON NULL INPUT ]
//	  [ VOLATILE | IMMUTABLE ]
//	  [ MEMOIZABLE ]
//	  [ [ WITH ] <property> = <value> [ ... ] ]
//	  [ EXECUTE AS { OWNER | CALLER | RESTRICTED CALLER } ]
//	  [ AS <body> | FROM EXPERIMENT <experiment> RUN <run> ]
//
//	<arg> ::= <type>
//	        | <name> [ IN | INPUT | OUT | OUTPUT ] <type>
//	        | <name> <type> DEFAULT <expr>
//	        | <name> TABLE ( <name> <type> [ , ... ] )
//
//	ALTER { FUNCTION | PROCEDURE } [ IF EXISTS ] <name> <signature>
//	  { RENAME TO <new_name>
//	  | SET <property> = <value> [ ... ]
//	  | SET SECURE                                              a function's
//	  | UNSET <property> [ , ... ]
//	  | SET TAG <tag> = <value> [ , ... ]
//	  | UNSET TAG <tag> [ , ... ]
//	  | EXECUTE AS { OWNER | CALLER | RESTRICTED CALLER } }      a procedure's
//
// The clauses come in that order, whatever order a page lists them in. The body
// is not read, except a procedure's BEGIN block written without quotes.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-function
// https://docs.snowflake.com/en/sql-reference/sql/create-procedure
// https://docs.snowflake.com/en/sql-reference/sql/create-external-function
// https://docs.snowflake.com/en/sql-reference/sql/create-data-metric-function
// https://docs.snowflake.com/en/sql-reference/sql/create-ai-function
// https://docs.snowflake.com/en/sql-reference/sql/alter-function
// https://docs.snowflake.com/en/sql-reference/sql/alter-procedure

// parseCreateRoutineStmt parses CREATE of a function or procedure. cur is the
// first keyword of its kind.
func (p *Parser) parseCreateRoutineStmt(start ast.Loc, m createMods) (ast.Node, error) {
	stmt := &ast.CreateRoutineStmt{
		OrReplace: m.has(modOrReplace),
		OrAlter:   m.has(modOrAlter),
		Secure:    m.has(modSecure),
		Temporary: m.has(modScope),
		Loc:       ast.Loc{Start: start.Start},
	}
	switch {
	case p.acceptWords("PROCEDURE"):
		stmt.Kind = ast.RoutineProcedure
	case p.acceptWords("AGGREGATE", "FUNCTION"):
		stmt.Aggregate = true
	case p.acceptWords("EXTERNAL", "FUNCTION"):
		stmt.Kind = ast.RoutineExternalFunction
	case p.acceptWords("DATA", "METRIC", "FUNCTION"):
		stmt.Kind = ast.RoutineDataMetricFunction
	case p.acceptWords("AI", "FUNCTION"):
		stmt.Kind = ast.RoutineAIFunction
	default:
		if err := p.expectWords("FUNCTION"); err != nil {
			return nil, err
		}
	}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if err := p.parseRoutineDefinition(stmt); err != nil {
		return nil, err
	}
	return stmt, nil
}

// parseRoutineDefinition parses a function or procedure from its arguments on
// into stmt.
func (p *Parser) parseRoutineDefinition(stmt *ast.CreateRoutineStmt) error {
	var err error
	if stmt.Args, err = p.parseRoutineArgs(); err != nil {
		return err
	}
	stmt.CopyGrants = p.acceptWords("COPY", "GRANTS")
	if p.curIs(kwRETURNS) {
		p.advance() // consume RETURNS
		if err := p.parseRoutineReturns(stmt); err != nil {
			return err
		}
	}
	if stmt.Options, err = p.parseRoutineModifiers(); err != nil {
		return err
	}
	p.acceptWithProperties()
	props, err := p.parseProperties()
	if err != nil {
		return err
	}
	stmt.Options = append(stmt.Options, props...)
	if p.curWord("EXECUTE") {
		if stmt.ExecuteAs, err = p.parseRoutineExecuteAs(); err != nil {
			return err
		}
	}
	stmt.Loc.End = p.prev.Loc.End

	switch {
	case p.curIs(kwAS):
		stmt.Body, stmt.BodyDollar, stmt.Loc.End, err = p.parseRoutineBody()
		return err
	case p.curIs(kwFROM):
		p.advance() // consume FROM
		if err := p.expectWords("EXPERIMENT"); err != nil {
			return err
		}
		if stmt.Experiment, err = p.parseObjectName(); err != nil {
			return err
		}
		if err := p.expectWords("RUN"); err != nil {
			return err
		}
		if stmt.Run, err = p.parseIdent(); err != nil {
			return err
		}
		stmt.Loc.End = p.prev.Loc.End
	}
	return nil
}

// parseRoutineArgs parses ( [ <arg> [ , ... ] ] ), which RETURNS TABLE takes too.
// It returns nil for an empty list.
func (p *Parser) parseRoutineArgs() ([]*ast.RoutineArg, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	if p.curIs(')') {
		p.advance() // consume ')'
		return nil, nil
	}
	var args []*ast.RoutineArg
	for {
		arg, err := p.parseRoutineArg()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
		if !p.curIs(',') {
			_, err := p.expect(')')
			return args, err
		}
		p.advance() // consume ','
	}
}

// parseRoutineArg parses one <arg>. A lone word is its type.
func (p *Parser) parseRoutineArg() (*ast.RoutineArg, error) {
	arg := &ast.RoutineArg{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	named := !p.nextIs('(') && !p.nextIs(',') && !p.nextIs(')')
	var err error
	if named {
		if arg.Name, err = p.parseIdent(); err != nil {
			return nil, err
		}
		if p.curIs(kwTABLE) {
			p.advance() // consume TABLE
			if arg.Table, err = p.parseRoutineTableArg(); err != nil {
				return nil, err
			}
			arg.Loc.End = p.prev.Loc.End
			return arg, nil
		}
		for _, mode := range []string{"IN", "INPUT", "OUT", "OUTPUT"} {
			if p.acceptWords(mode) {
				arg.Mode = mode
				break
			}
		}
	}
	if arg.Type, err = p.parseDataType(); err != nil {
		return nil, err
	}
	if named && arg.Mode == "" && p.curIs(kwDEFAULT) {
		p.advance() // consume DEFAULT
		if arg.Default, err = p.parseExpr(); err != nil {
			return nil, err
		}
	}
	arg.Loc.End = p.prev.Loc.End
	return arg, nil
}

// parseRoutineTableArg parses the ( <name> <type> [ , ... ] ) of an argument
// that is a table.
func (p *Parser) parseRoutineTableArg() ([]*ast.RoutineArg, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var cols []*ast.RoutineArg
	for {
		col := &ast.RoutineArg{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		var err error
		if col.Name, err = p.parseIdent(); err != nil {
			return nil, err
		}
		if col.Type, err = p.parseDataType(); err != nil {
			return nil, err
		}
		col.Loc.End = p.prev.Loc.End
		cols = append(cols, col)
		if !p.curIs(',') {
			_, err := p.expect(')')
			return cols, err
		}
		p.advance() // consume ','
	}
}

// parseRoutineReturns parses what follows RETURNS.
func (p *Parser) parseRoutineReturns(stmt *ast.CreateRoutineStmt) error {
	var err error
	if p.curIs(kwTABLE) {
		p.advance() // consume TABLE
		if stmt.ReturnTable, err = p.parseRoutineArgs(); err != nil {
			return err
		}
		if stmt.ReturnTable == nil {
			stmt.ReturnTable = []*ast.RoutineArg{} // tells TABLE () from no TABLE
		}
	} else if stmt.ReturnType, err = p.parseDataType(); err != nil {
		return err
	}
	if p.acceptWords("NOT", "NULL") {
		stmt.ReturnNotNull = true
	} else if p.acceptWords("NULL") {
		stmt.ReturnNull = true
	}
	return nil
}

// parseRoutineModifiers parses the clauses between RETURNS and the properties:
// an option named LANGUAGE, and a bare one for each modifier.
func (p *Parser) parseRoutineModifiers() ([]*ast.CopyOption, error) {
	var opts []*ast.CopyOption
	if p.curWord("LANGUAGE") && !p.nextIs('=') {
		start := p.advance().Loc.Start // consume LANGUAGE
		if !p.curIs(tokIdent) && p.cur.Type < 700 {
			return nil, p.syntaxErrorAtCur()
		}
		lang := p.advance()
		opts = append(opts, &ast.CopyOption{
			Name: "LANGUAGE", Words: strings.ToUpper(lang.Str), Loc: ast.Loc{Start: start, End: lang.Loc.End},
		})
	}
	for _, alternatives := range [][]string{
		{"STRICT", "CALLED ON NULL INPUT", "RETURNS NULL ON NULL INPUT"},
		{"VOLATILE", "IMMUTABLE"},
		{"MEMOIZABLE"},
	} {
		for _, modifier := range alternatives {
			start := p.cur.Loc.Start
			if p.acceptWords(strings.Fields(modifier)...) {
				opts = append(opts, &ast.CopyOption{Name: modifier, Bare: true, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}})
				break
			}
		}
	}
	return opts, nil
}

// parseRoutineExecuteAs parses EXECUTE AS { OWNER | CALLER | RESTRICTED CALLER }.
// cur is EXECUTE.
func (p *Parser) parseRoutineExecuteAs() (ast.ExecuteAs, error) {
	p.advance() // consume EXECUTE
	if _, err := p.expect(kwAS); err != nil {
		return 0, err
	}
	switch {
	case p.acceptWords("OWNER"):
		return ast.ExecuteAsOwner, nil
	case p.acceptWords("CALLER"):
		return ast.ExecuteAsCaller, nil
	case p.acceptWords("RESTRICTED", "CALLER"):
		return ast.ExecuteAsRestrictedCaller, nil
	}
	return 0, p.syntaxErrorAtCur()
}

// parseRoutineBody parses the AS <body> clause. On entry cur is the AS keyword
// (NOT yet consumed). The body is one of:
//
//	'<...>'            single-quoted (may span newlines; '' is an escaped quote)
//	$$<...>$$          dollar-quoted (always spans newlines)
//
// and is returned VERBATIM, delimiters included, together with whether the
// dollar-quoted form was used and the absolute end offset of the body.
//
// The body is read by RAW-SCANNING the source text rather than from the lexer
// token stream. This is mandatory for the single-quoted form: omni's scanString
// rejects an embedded newline ("unterminated string literal"), so a multi-line
// single-quoted body (a SQL / JS / Python handler) never lexes to a usable
// token. To stay uniform — and to never depend on the lexer for an opaque body —
// the dollar-quoted form is raw-scanned too. After the body, the lexer is
// re-synced past it (pos set to the byte after the closing delimiter, the
// buffered lookahead cleared) and cur is re-primed; any spurious lex error the
// (now-discarded) token scan recorded for a multi-line single-quoted body is
// truncated away.
func (p *Parser) parseRoutineBody() (body string, dollar bool, end int, err error) {
	// Snapshot the lexer's error count BEFORE consuming AS's following token, so
	// a spurious "unterminated string literal" from a multi-line single-quoted
	// body (which the about-to-run scan triggers) can be dropped.
	errLenBefore := len(p.lexer.errors)

	asTok := p.advance() // consume AS; cur is now the body's first token
	_ = asTok

	if p.curIs(tokEOF) {
		// AS with no body is a syntax error.
		return "", false, 0, p.syntaxErrorAtCur()
	}

	// Local (input-relative) scan cursor at the body's first byte. Token Locs are
	// absolute (input-relative + base); p.input is the input-relative segment.
	startLocal := p.cur.Loc.Start - p.base
	if startLocal < 0 || startLocal >= len(p.input) {
		return "", false, 0, p.syntaxErrorAtCur()
	}

	// Bare Snowflake Scripting body: AS DECLARE ... BEGIN ... END (no quotes, no
	// $$). A SQL stored procedure may give its body directly as a scripting block
	// instead of a quoted literal. This is NOT raw-scanned: it is parsed through
	// the scripting parser (which validates the block and leaves cur positioned
	// just past the terminating END), and the verbatim block text is captured into
	// Body for parity with the quoted forms. A leading BEGIN here is unambiguously
	// a block opener (we are in a routine body, not at the statement top where
	// BEGIN could start a transaction).
	if p.curIs(kwDECLARE) || p.curIs(kwBEGIN) {
		if _, berr := p.parseScriptBlock(); berr != nil {
			return "", false, 0, berr
		}
		// p.prev is the last token the block consumed (END or its trailing label);
		// its absolute End bounds the verbatim body.
		blockEnd := p.prev.Loc.End - p.base
		if blockEnd < startLocal || blockEnd > len(p.input) {
			return "", false, 0, p.syntaxErrorAtCur()
		}
		return p.input[startLocal:blockEnd], false, p.prev.Loc.End, nil
	}

	var endLocal int
	switch p.input[startLocal] {
	case '$':
		// Dollar-quoted body: $$ ... $$. Snowflake's dollar-quoted body is a
		// single $$-delimited run (no nesting, no escapes).
		if startLocal+1 >= len(p.input) || p.input[startLocal+1] != '$' {
			// A single '$' is not a body opener.
			return "", false, 0, p.syntaxErrorAtCur()
		}
		j := startLocal + 2
		for j+1 < len(p.input) && !(p.input[j] == '$' && p.input[j+1] == '$') {
			j++
		}
		if j+1 >= len(p.input) {
			// Unterminated $$ body.
			return "", false, 0, &ParseError{
				Position: p.cur.Loc.Start, End: p.cur.Loc.End,
				Message: "unterminated dollar-quoted routine body",
			}
		}
		endLocal = j + 2 // include the closing $$
		dollar = true

	case '\'':
		// Single-quoted body: ' ... ' where '' and a backslash escape (\' and
		// \\, as in any string constant) stand for one character, and the body
		// may span newlines (unlike a lexer string literal). Scan to the matching
		// unescaped closing quote.
		// https://docs.snowflake.com/en/sql-reference/data-types-text#escape-sequences-in-single-quoted-string-constants
		j := startLocal + 1
		closed := false
		for j < len(p.input) {
			if p.input[j] == '\\' {
				j += 2 // a backslash escapes the character after it
				continue
			}
			if p.input[j] == '\'' {
				if j+1 < len(p.input) && p.input[j+1] == '\'' {
					j += 2 // '' escaped quote
					continue
				}
				j++ // consume closing quote
				closed = true
				break
			}
			j++
		}
		if !closed {
			return "", false, 0, &ParseError{
				Position: p.cur.Loc.Start, End: p.cur.Loc.End,
				Message: "unterminated routine body string literal",
			}
		}
		endLocal = j
		dollar = false

	default:
		return "", false, 0, p.syntaxErrorAtCur()
	}

	body = p.input[startLocal:endLocal]
	end = endLocal + p.base

	// Drop any spurious lex error the discarded body token produced (a multi-line
	// single-quoted body makes scanString append an unterminated-string error).
	if len(p.lexer.errors) > errLenBefore {
		p.lexer.errors = p.lexer.errors[:errLenBefore]
	}

	// Re-sync the lexer past the body and re-prime cur. Because the body bypassed
	// the token stream, the buffered lookahead and current token must be
	// discarded and re-read from endLocal.
	p.lexer.pos = endLocal
	p.hasNext = false
	p.advance()

	return body, dollar, end, nil
}

// parseSignature parses the argument types that tell overloads apart, which
// ALTER, DROP, DESCRIBE and GRANT write after a function's or procedure's name:
//
//	( [ { <type> | DEFAULT <type> | TABLE ( <type> [ , ... ] ) } [ , ... ] ] )
//
// DEFAULT, which the server takes and no page mentions, is not kept. The result
// is not nil.
func (p *Parser) parseSignature() ([]*ast.TypeName, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	types := []*ast.TypeName{}
	if p.curIs(')') {
		p.advance() // consume ')'
		return types, nil
	}
	// A data metric function's arguments are all tables, and no other
	// function's is one.
	tables := p.curIs(kwTABLE)
	for {
		if p.curIs(kwTABLE) != tables {
			return nil, p.syntaxErrorAtCur()
		}
		var (
			t   *ast.TypeName
			err error
		)
		if tables {
			t, err = p.parseTableType()
		} else {
			p.match(kwDEFAULT)
			t, err = p.parseDataType()
		}
		if err != nil {
			return nil, err
		}
		types = append(types, t)
		if !p.curIs(',') {
			_, err := p.expect(')')
			return types, err
		}
		p.advance() // consume ','
	}
}

// parseTableType parses the TABLE ( <type> [ , ... ] ) of a signature. cur is
// TABLE.
func (p *Parser) parseTableType() (*ast.TypeName, error) {
	t := &ast.TypeName{Kind: ast.TypeTable, Name: "TABLE", VectorDim: -1, Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	for {
		col, err := p.parseDataType()
		if err != nil {
			return nil, err
		}
		t.Columns = append(t.Columns, col)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	t.Loc.End = p.prev.Loc.End
	return t, nil
}

// parseAlterRoutineStmt parses ALTER FUNCTION and ALTER PROCEDURE. cur is
// FUNCTION or PROCEDURE.
func (p *Parser) parseAlterRoutineStmt() (ast.Node, error) {
	stmt := &ast.AlterRoutineStmt{Procedure: p.curIs(kwPROCEDURE), Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if stmt.ArgTypes, err = p.parseSignature(); err != nil {
		return nil, err
	}
	switch {
	case p.curIs(kwRENAME):
		stmt.Action = ast.AlterRoutineRename
		stmt.NewName, err = p.parseRenameTo()
	case p.curIs(kwSET):
		p.advance() // consume SET
		switch {
		case p.startsTag():
			stmt.Action = ast.AlterRoutineSetTag
			stmt.Tags, err = p.parseSetTags()
		case !stmt.Procedure && p.curWord("SECURE") && !p.nextIs('='):
			stmt.Action = ast.AlterRoutineSet
			stmt.Options = []*ast.CopyOption{{Name: "SECURE", Bare: true, Loc: p.advance().Loc}}
		default:
			stmt.Action = ast.AlterRoutineSet
			stmt.Options, err = p.parseSetProperties()
		}
	case !stmt.Procedure && p.curIs(kwUNSET) && p.nextWord("SECURE"):
		// UNSET SECURE stands alone, though UNSET COMMENT, SECURE is a list.
		stmt.Action = ast.AlterRoutineUnset
		p.advance() // consume UNSET
		p.advance() // consume SECURE
		stmt.UnsetProps = []string{"SECURE"}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterRoutineUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, !stmt.Procedure); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterRoutineUnsetTag
		}
	case stmt.Procedure && p.curWord("EXECUTE"):
		stmt.Action = ast.AlterRoutineExecuteAs
		stmt.ExecuteAs, err = p.parseRoutineExecuteAs()
	default:
		err = p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}
