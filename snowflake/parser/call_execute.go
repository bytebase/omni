package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// CALL / EXECUTE IMMEDIATE / EXECUTE TASK / EXPLAIN (T5.4)
//
// Triangulated oracle: legacy SnowflakeParser.g4 (truth2) + the official
// Snowflake docs (truth1, which win on conflict) + the official example corpus
// under testdata/official/{call,execute-immediate,explain}.
//
// Grammar:
//
//	CALL <proc_name> ( [ <arg> [ , ... ] ] )
//	  -- legacy: CALL object_name '(' expr_list? ')'.  Args are expressions;
//	  -- named arguments (name => value) are documented and accepted here even
//	  -- though the legacy expr_list rule omits them (docs win).
//
//	EXECUTE IMMEDIATE { '<string>' | $$<body>$$ | <variable> | $<session_var> }
//	                  [ USING ( <bind_var> [ , ... ] ) ]
//	  -- The string / dollar body is OPAQUE and raw-scanned VERBATIM (delimiters
//	  -- included).  The legacy grammar's USING list and the docs' bind-variable
//	  -- list are bare identifiers (matched by the official corpus).
//
//	EXECUTE TASK <name> [ USING CONFIG = <config_string> ]
//	EXECUTE TASK <name> RETRY LAST
//	  -- legacy: EXECUTE TASK object_name retry_last? .  USING CONFIG is docs-only.
//
//	EXPLAIN [ USING { TABULAR | JSON | TEXT } ] <statement>
//	  -- The inner statement is parsed structurally via parseStmt.
//
// EXECUTE is NOT an omni keyword (it is absent from the F2 keyword table), so it
// arrives as a plain identifier and is dispatched from parseStmt's default
// branch by its uppercased text (mirroring LS / RM).  CALL and EXPLAIN have
// dedicated dispatch cases.
//
// $-prefixed CALL arguments (CALL p($v)) depend on session-variable expression
// support owned by a separate node (expr-dollar-refs) and are NOT handled here;
// the EXECUTE IMMEDIATE $<session_var> form below reads the $-variable token
// directly (not through the expression parser) and is therefore self-contained.
// ---------------------------------------------------------------------------

// parseCallStmt parses
//
//	CALL <proc_name> ( [ <arg> [ , ... ] ] ) [ INTO [ : ]<snowflake_scripting_variable> ]
//	CALL <object>!<method> ( [ <arg> [ , ... ] ] ) [ INTO [ : ]<snowflake_scripting_variable> ]
//
// (https://docs.snowflake.com/en/sql-reference/sql/call). The CALL keyword has
// NOT yet been consumed when this function is called.
func (p *Parser) parseCallStmt() (ast.Node, error) {
	callTok := p.advance() // consume CALL
	stmt := &ast.CallStmt{
		Loc: ast.Loc{Start: callTok.Loc.Start},
	}

	var err error
	if stmt.Name = p.acceptModel(); stmt.Name == nil {
		if stmt.Name, err = p.parseObjectName(); err != nil {
			return nil, err
		}
	}
	if p.curIs(tokBang) {
		p.advance() // consume '!'
		if stmt.Method, err = p.parseIdent(); err != nil {
			return nil, err
		}
	}

	if stmt.Args, err = p.parseCallArgList(); err != nil {
		return nil, err
	}
	// INTO :<snowflake_scripting_variable>
	if p.curIs(kwINTO) {
		p.advance() // consume INTO
		if p.curIs(':') {
			p.advance() // consume ':'
		}
		v, err := p.parseScriptName()
		if err != nil {
			return nil, err
		}
		stmt.Into = v
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseCallEscape parses {call <procedure>( ... )}, as JDBC and ODBC write a CALL.
// cur is '{'.
//
// https://docs.snowflake.com/en/developer-guide/jdbc/jdbc-using
func (p *Parser) parseCallEscape() (ast.Node, error) {
	start := p.advance().Loc.Start // consume '{'
	if !p.curIs(kwCALL) {
		return nil, p.syntaxErrorAtCur()
	}
	node, err := p.parseCallStmt()
	if err != nil {
		return nil, err
	}
	end, err := p.expect('}')
	if err != nil {
		return nil, err
	}
	call := node.(*ast.CallStmt)
	call.Loc = ast.Loc{Start: start, End: end.Loc.End}
	return call, nil
}

// parseCallArgList reads ( [ <arg> [ , ... ] ] ), the arguments of CALL and
// EXECUTE NOTEBOOK. An empty list has none.
func (p *Parser) parseCallArgList() ([]*ast.CallArg, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var args []*ast.CallArg
	for !p.curIs(')') || len(args) > 0 {
		arg, err := p.parseCallArg()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
		if p.startsQuery() {
			return nil, p.syntaxErrorAtCur() // only the first argument
		}
	}
	_, err := p.expect(')')
	return args, err
}

// parseCallArg parses one CALL argument: either a positional expression or a
// named argument `<name> => <expr>`. A named argument is detected by a leading
// identifier immediately followed by the `=>` (tokAssoc) operator.
func (p *Parser) parseCallArg() (*ast.CallArg, error) {
	start := p.cur.Loc.Start

	// Named argument: <name> => <expr>.
	if isNameToken(p.cur.Type) && p.nextIs(tokAssoc) {
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		p.advance() // consume '=>'
		value, err := p.parseCallArgValue(false)
		if err != nil {
			return nil, err
		}
		return &ast.CallArg{
			Name:  name,
			Value: value,
			Loc:   ast.Loc{Start: start, End: p.prev.Loc.End},
		}, nil
	}

	value, err := p.parseCallArgValue(true)
	if err != nil {
		return nil, err
	}
	return &ast.CallArg{
		Value: value,
		Loc:   ast.Loc{Start: start, End: p.prev.Loc.End},
	}, nil
}

// parseCallArgValue parses a single CALL argument value. Arguments are
// expressions; the official docs additionally permit a bare scalar subquery
// (CALL p(SELECT COUNT(*) FROM t)) without surrounding parentheses, so a leading
// query is parsed as a query expression. (The legacy expr_list rule does
// not allow this; docs win.) A TABLE( ... ) is an argument too,
// and a positional one may be a stage.
func (p *Parser) parseCallArgValue(positional bool) (ast.Node, error) {
	switch {
	case p.startsQuery():
		return p.parseQueryExpr()
	case p.curIs(kwTABLE):
		return p.parseTableArg()
	case positional && p.curIs('@'):
		return p.parseStageArg(true)
	}
	return p.parseExpr()
}

// ---------------------------------------------------------------------------
// EXECUTE dispatch (EXECUTE IMMEDIATE | EXECUTE TASK)
// ---------------------------------------------------------------------------

// parseExecuteStmt dispatches an EXECUTE statement on the keyword that follows
// EXECUTE (IMMEDIATE, TASK, [ INFERENCE ] JOB SERVICE, or a dbt or DCM project
// or code bundle). The EXECUTE word (a plain identifier, not a keyword) has NOT
// yet been consumed when this function is called.
func (p *Parser) parseExecuteStmt() (ast.Node, error) {
	execTok := p.advance() // consume EXECUTE
	if p.startsExecuteJobService() {
		return p.parseExecuteJobService(execTok.Loc) // service.go
	}
	if p.startsExecuteProject() {
		return p.parseExecuteProject(execTok.Loc) // project.go
	}
	switch {
	case p.curIs(kwIMMEDIATE):
		return p.parseExecuteImmediateStmt(execTok.Loc)
	case p.curIs(kwTASK):
		if p.startsTaskGraph() {
			// EXECUTE TASK GRAPH <name>, or a task named GRAPH.
			return p.parseEither(func() (ast.Node, error) {
				return p.parseExecuteTaskStmt(execTok.Loc, true)
			}, func() (ast.Node, error) {
				return p.parseExecuteTaskStmt(execTok.Loc, false)
			})
		}
		return p.parseExecuteTaskStmt(execTok.Loc, false)
	case p.curIs(kwALERT):
		// EXECUTE ALERT <name>
		// https://docs.snowflake.com/en/sql-reference/sql/execute-alert
		p.advance() // consume ALERT
		name, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		return &ast.ExecuteAlertStmt{Name: name, Loc: ast.Loc{Start: execTok.Loc.Start, End: p.prev.Loc.End}}, nil
	default:
		if p.acceptWords("EXPERIMENT") {
			name, err := p.parseObjectName()
			if err != nil {
				return nil, err
			}
			return &ast.ObjectStmt{Verb: "EXECUTE", Kind: "EXPERIMENT", Name: name, Loc: ast.Loc{Start: execTok.Loc.Start, End: p.prev.Loc.End}}, nil
		}
		if p.atWords("NOTEBOOK") {
			return p.parseExecuteNotebook(execTok.Loc) // notebook.go
		}
		return nil, p.syntaxErrorAtCur()
	}
}

// parseExecuteImmediateStmt parses
//
//	EXECUTE IMMEDIATE { '<string>' | $$<body>$$ | <variable> | $<session_var> | <expr> }
//	                  [ USING ( <bind_var> [ , ... ] ) ]
//
// (https://docs.snowflake.com/en/sql-reference/sql/execute-immediate).
// An expression, 'a' || b or :x, is kept as one; a lone string, body or
// variable has its own Source.
//
// On entry cur is the IMMEDIATE keyword. start is the Loc of the EXECUTE word.
func (p *Parser) parseExecuteImmediateStmt(start ast.Loc) (ast.Node, error) {
	// Snapshot the lexer error count BEFORE consuming IMMEDIATE — consuming it
	// primes cur with the body's first token, and for a multi-line single-quoted
	// body that priming makes scanString append a spurious "unterminated string
	// literal" error that scanExecImmBody must later drop.
	errLenBefore := len(p.lexer.errors)

	p.advance() // consume IMMEDIATE
	stmt := &ast.ExecuteImmediateStmt{
		Loc: ast.Loc{Start: start.Start},
	}

	switch {
	case p.curIs(kwFROM):
		return p.parseExecuteImmediateFrom(stmt)

	case p.executesExpr():
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		stmt.Source = ast.ExecImmExpr
		stmt.Expr = expr
		stmt.Loc.End = p.prev.Loc.End

	case p.curIs(tokVariable):
		// $<session_variable>. The lexer strips the leading $; Str is the name.
		varTok := p.advance()
		stmt.Source = ast.ExecImmSessionVar
		stmt.Var = ast.Ident{Name: varTok.Str, Loc: varTok.Loc}
		stmt.Loc.End = varTok.Loc.End

	case p.curIsStringOrDollarBody():
		// '<string>' or $$<body>$$ — opaque body captured verbatim by raw-scan.
		body, dollar, end, err := p.scanExecImmBody(errLenBefore)
		if err != nil {
			return nil, err
		}
		if dollar {
			stmt.Source = ast.ExecImmDollar
		} else {
			stmt.Source = ast.ExecImmString
		}
		stmt.Body = body
		stmt.Loc.End = end

	case p.isIdentToken():
		// <variable> — a bare Snowflake Scripting local variable.
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		stmt.Source = ast.ExecImmVariable
		stmt.Var = name
		stmt.Loc.End = name.Loc.End

	default:
		return nil, p.syntaxErrorAtCur()
	}

	// Optional USING ( <bind_variable> [ , ... ] ).
	if p.curIs(kwUSING) {
		p.advance() // consume USING
		using, end, err := p.parseExecImmUsing()
		if err != nil {
			return nil, err
		}
		stmt.Using = using
		stmt.Loc.End = end
	}

	return stmt, nil
}

// executesExpr reports whether the text EXECUTE IMMEDIATE runs, at cur, is an
// expression other than a lone string, body or variable. A string that spans
// lines is no token of the lexer's, so it is only ever a lone one.
func (p *Parser) executesExpr() bool {
	if p.curIs(tokString) || p.curIs(tokVariable) || p.isIdentToken() {
		return p.nextIs('.') || p.nextIs('(') || p.nextIs(tokConcat)
	}
	return p.curIs(':') || p.curIs('?') || p.curIs('(') || p.curIs(tokInt)
}

// parseExecuteImmediateFrom parses the rest of
//
//	EXECUTE IMMEDIATE FROM { @<stage>/<path>/<file> | '<relative_path>' }
//	  [ USING ( <key> => <value> [ , ... ] ) ] [ DRY_RUN = { TRUE | FALSE } ]
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-immediate-from
//
// On entry cur is FROM; stmt holds EXECUTE's start.
func (p *Parser) parseExecuteImmediateFrom(stmt *ast.ExecuteImmediateStmt) (ast.Node, error) {
	p.advance() // consume FROM
	stmt.Source = ast.ExecImmFrom
	switch {
	case p.curIs('@'):
		// An absolute path: a file on a stage.
		file, err := p.parseStagedFilePath()
		if err != nil {
			return nil, err
		}
		stmt.File = file
	case p.curIs(tokString):
		// A path relative to the file that runs this statement.
		tok := p.advance()
		stmt.File = p.srcSlice(tok.Loc.Start, tok.Loc.End)
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if p.curIs(kwUSING) {
		p.advance() // consume USING
		vars, err := p.parseNamedArgList()
		if err != nil {
			return nil, err
		}
		stmt.Vars = vars
	}
	if p.atWords("DRY_RUN") {
		p.advance() // consume DRY_RUN
		if _, err := p.expect('='); err != nil {
			return nil, err
		}
		if !p.curWord("TRUE") && !p.curWord("FALSE") {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.DryRun = strings.ToUpper(p.advance().Str)
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseStagedFilePath reads @<stage>/<path>/<file> verbatim: the tokens
// written against each other from '@' on that a stage path holds, and '-',
// which a file's name may hold (create-inventory.sql in the page's example).
// cur is '@'.
func (p *Parser) parseStagedFilePath() (string, error) {
	at := p.advance() // consume '@'
	end := at.Loc.End
	for p.cur.Loc.Start == end && (p.curIs('-') || p.isStagePathToken(p.cur.Type)) {
		end = p.cur.Loc.End
		p.advance()
	}
	if end == at.Loc.End {
		// A lone '@' names no stage.
		return "", p.syntaxErrorAtCur()
	}
	return p.srcSlice(at.Loc.Start, end), nil
}

// curIsStringOrDollarBody reports whether the current token begins an EXECUTE
// IMMEDIATE string ('...') or dollar ($$...$$) body. The lexer emits tokString
// for both a single-line single-quoted string and a complete $$...$$ run; a
// multi-line single-quoted body fails to lex (emitting tokInvalid) but still
// begins with a single quote in the source, so the source byte is consulted as
// well.
func (p *Parser) curIsStringOrDollarBody() bool {
	if p.curIs(tokString) {
		return true
	}
	i := p.cur.Loc.Start - p.base
	if i < 0 || i >= len(p.input) {
		return false
	}
	return p.input[i] == '\'' || p.input[i] == '$'
}

// scanExecImmBody raw-scans the EXECUTE IMMEDIATE string / dollar body directly
// from the source text and returns it VERBATIM (delimiters included), whether
// the dollar form was used, and the absolute end offset. On entry cur is the
// body's first token.
//
// The body is raw-scanned rather than read from the token stream for the same
// reason routine bodies are (see function_procedure.go): omni's lexer rejects a
// single-quoted string that spans newlines, and the dollar form is scanned the
// same way for uniformity so the body never depends on the token stream.
//
// LOOP-GUARD: each scan loop is bounded by len(p.input) and advances its cursor
// by at least one byte every iteration; the bound and the unconditional j++
// guarantee termination. An unterminated or malformed body returns a ParseError
// rather than looping. A negative test (TestExecuteImmediate_Reject) feeds an
// unterminated body and asserts a fast error return.
//
// errLenBefore is the lexer's error count captured before cur was primed with
// the body token (see parseExecuteImmediateStmt); any spurious lex error the
// discarded body token produced is truncated back to it after a successful scan.
func (p *Parser) scanExecImmBody(errLenBefore int) (body string, dollar bool, end int, err error) {
	startLocal := p.cur.Loc.Start - p.base
	if startLocal < 0 || startLocal >= len(p.input) {
		return "", false, 0, p.syntaxErrorAtCur()
	}

	var endLocal int
	switch p.input[startLocal] {
	case '$':
		// Dollar-quoted body: $$ ... $$ (no nesting, no escapes).
		if startLocal+1 >= len(p.input) || p.input[startLocal+1] != '$' {
			return "", false, 0, p.syntaxErrorAtCur()
		}
		j := startLocal + 2
		closed := false
		for j+1 < len(p.input) {
			if p.input[j] == '$' && p.input[j+1] == '$' {
				j += 2 // include the closing $$
				closed = true
				break
			}
			j++ // LOOP-GUARD: always advances; bounded by len(p.input).
		}
		if !closed {
			return "", false, 0, &ParseError{
				Position: p.cur.Loc.Start, End: p.cur.Loc.End,
				Message: "unterminated dollar-quoted EXECUTE IMMEDIATE body",
			}
		}
		endLocal = j
		dollar = true

	case '\'':
		// Single-quoted body: ' ... ' where '' is an escaped quote and the body
		// may span newlines. Scan to the matching unescaped closing quote.
		j := startLocal + 1
		closed := false
		for j < len(p.input) {
			if p.input[j] == '\'' {
				if j+1 < len(p.input) && p.input[j+1] == '\'' {
					j += 2 // '' escaped quote; LOOP-GUARD: advances by two.
					continue
				}
				j++ // consume closing quote
				closed = true
				break
			}
			j++ // LOOP-GUARD: always advances; bounded by len(p.input).
		}
		if !closed {
			return "", false, 0, &ParseError{
				Position: p.cur.Loc.Start, End: p.cur.Loc.End,
				Message: "unterminated EXECUTE IMMEDIATE body string literal",
			}
		}
		endLocal = j
		dollar = false

	default:
		return "", false, 0, p.syntaxErrorAtCur()
	}

	body = p.input[startLocal:endLocal]
	end = endLocal + p.base

	// Drop any spurious lex error a discarded multi-line single-quoted body
	// token produced.
	if len(p.lexer.errors) > errLenBefore {
		p.lexer.errors = p.lexer.errors[:errLenBefore]
	}

	// Re-sync the lexer past the body and re-prime cur, discarding the buffered
	// lookahead the bypassed token stream left behind.
	p.lexer.pos = endLocal
	p.hasNext = false
	p.advance()

	return body, dollar, end, nil
}

// parseExecImmUsing parses the EXECUTE IMMEDIATE `USING ( <bind_variable>
// [ , ... ] )` list. The USING keyword has already been consumed. Returns the
// bind-variable identifiers and the absolute end offset (the closing ')'). The
// list must be non-empty.
func (p *Parser) parseExecImmUsing() ([]ast.Ident, int, error) {
	if _, err := p.expect('('); err != nil {
		return nil, 0, err
	}

	var binds []ast.Ident
	for {
		name, err := p.parseIdent()
		if err != nil {
			return nil, 0, err
		}
		binds = append(binds, name)

		if p.curIs(',') {
			p.advance() // consume ','
			continue
		}
		break
	}

	closeTok, err := p.expect(')')
	if err != nil {
		return nil, 0, err
	}
	return binds, closeTok.Loc.End, nil
}

// parseExecuteTaskStmt parses
//
//	EXECUTE TASK <name> [ USING CONFIG = <config_string> ] [ AWAIT ]
//	EXECUTE TASK <name> RETRY LAST
//	EXECUTE TASK <name> RETRY GRAPH RUN GROUP '<group_id>'
//
// and, with graph, the same forms of EXECUTE TASK GRAPH, which take no AWAIT.
// On entry cur is the TASK keyword. start is the Loc of the EXECUTE word.
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-task
// https://docs.snowflake.com/en/sql-reference/sql/execute-task-graph
func (p *Parser) parseExecuteTaskStmt(start ast.Loc, graph bool) (ast.Node, error) {
	p.advance() // consume TASK
	if graph {
		p.advance() // consume GRAPH
	}
	stmt := &ast.ExecuteTaskStmt{
		Graph: graph,
		Loc:   ast.Loc{Start: start.Start},
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	switch {
	case p.curIs(kwRETRY):
		p.advance() // consume RETRY
		if p.acceptWords("GRAPH", "RUN", "GROUP") {
			group, err := p.expect(tokString)
			if err != nil {
				return nil, err
			}
			stmt.RetryGroup = group.Str
			break
		}
		if _, err := p.expect(kwLAST); err != nil {
			return nil, err
		}
		stmt.RetryLast = true

	case p.curIs(kwUSING):
		p.advance() // consume USING
		if !p.curIsWord("CONFIG") {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance() // consume CONFIG
		if _, err := p.expect('='); err != nil {
			return nil, err
		}
		if !p.curIs(tokString) {
			return nil, p.syntaxErrorAtCur()
		}
		cfgTok := p.advance() // consume the config string literal
		stmt.UsingConfig = p.srcSlice(cfgTok.Loc.Start, cfgTok.Loc.End)
	}

	// AWAIT ends EXECUTE TASK's first form; a graph's takes none.
	if !graph && !stmt.RetryLast && stmt.RetryGroup == "" && p.acceptWords("AWAIT") {
		stmt.Await = true
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// EXPLAIN
// ---------------------------------------------------------------------------

// parseExplainStmt parses `EXPLAIN [ USING { TABULAR | JSON | TEXT } ]
// <statement>`. The EXPLAIN keyword has NOT yet been consumed when this function
// is called. The inner statement is parsed structurally via parseStmt.
func (p *Parser) parseExplainStmt() (ast.Node, error) {
	explainTok := p.advance() // consume EXPLAIN
	stmt := &ast.ExplainStmt{
		Format: ast.ExplainDefault,
		Loc:    ast.Loc{Start: explainTok.Loc.Start},
	}

	// Optional USING { TABULAR | JSON | TEXT }.
	if p.curIs(kwUSING) {
		p.advance() // consume USING
		switch {
		case p.curIs(kwTABULAR):
			stmt.Format = ast.ExplainTabular
		case p.curIs(kwJSON):
			stmt.Format = ast.ExplainJSON
		case p.curIs(kwTEXT):
			stmt.Format = ast.ExplainText
		default:
			return nil, p.syntaxErrorAtCur()
		}
		p.advance() // consume the format keyword
	}

	// The account also reads Oracle's EXPLAIN PLAN FOR.
	if p.curWord("PLAN") {
		if err := p.expectWords("PLAN", "FOR"); err != nil {
			return nil, err
		}
	}

	// The inner statement, parsed via the top-level statement dispatcher.
	inner, err := p.parseStmt()
	if err != nil {
		return nil, err
	}
	stmt.Stmt = inner
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}
