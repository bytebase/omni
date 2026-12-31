package parser

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Snowflake Scripting
//
// A Snowflake Scripting block is a structured procedural body:
//
//	[ DECLARE <declaration>; ... ] BEGIN [ ATOMIC ] <statement>; ... [ EXCEPTION <handler> ... ] END [ <label> ]
//
// The body is parsed structurally (control flow, declarations, cursors,
// exceptions); expressions and nested SQL reuse parseExpr and parseTopStmt. The
// grammar follows the Snowflake Scripting reference
// (https://docs.snowflake.com/en/sql-reference-snowflake-scripting) and, where
// that does not say, what the server takes.
//
// Blocks nest, so scriptDepth bounds them. Every list ends with an error at the
// end of the input, so a block that is never closed fails instead of looping.
// ---------------------------------------------------------------------------

// maxScriptDepth bounds Snowflake Scripting nesting. Real scripts nest only a
// handful of levels deep; this generous ceiling exists solely to fail fast on
// adversarial / corrupt input rather than recurse until the Go stack overflows.
const maxScriptDepth = 200

// errScriptTooDeep is returned when scriptDepth exceeds maxScriptDepth.
func (p *Parser) errScriptTooDeep() *ParseError {
	return &ParseError{Position: p.cur.Loc.Start, End: p.cur.Loc.End, Message: "snowflake scripting block nested too deeply"}
}

// enterScript increments the nesting depth and reports whether the new depth is
// within bounds. Callers must pair a true result with a deferred leaveScript.
func (p *Parser) enterScript() bool {
	p.scriptDepth++
	return p.scriptDepth <= maxScriptDepth
}

func (p *Parser) leaveScript() { p.scriptDepth-- }

// beginIsTransaction reports whether a BEGIN at the current position opens a
// TCL transaction (BEGIN [WORK|TRANSACTION] [NAME ...]) rather than a Snowflake
// Scripting block. cur must be the BEGIN keyword. The decision is made on the
// token AFTER BEGIN: WORK / TRANSACTION / NAME, or a statement boundary
// (`;` / EOF), means TCL; anything else (a statement opener) means a scripting
// block. This keeps every documented TCL BEGIN form working while routing a
// `BEGIN <statement> ... END` body to the scripting parser.
func (p *Parser) beginIsTransaction() bool {
	switch {
	case p.nextIs(kwWORK), p.nextIs(kwTRANSACTION), p.nextIs(kwNAME), p.nextIs(';'), p.nextIs(tokEOF):
		return true
	default:
		return false
	}
}

// ---------------------------------------------------------------------------
// Block
// ---------------------------------------------------------------------------

// parseScriptBlock parses a Snowflake Scripting block. cur is either DECLARE or
// BEGIN (already known to open a block, not a TCL BEGIN):
//
//	[ DECLARE <declaration>; ... ] BEGIN [ ATOMIC ] <statement>; ... [ EXCEPTION <handler> ... ] END [ <label> ]
func (p *Parser) parseScriptBlock() (ast.Node, error) {
	if !p.enterScript() {
		return nil, p.errScriptTooDeep()
	}
	defer p.leaveScript()

	start := p.cur.Loc.Start
	stmt := &ast.ScriptBlockStmt{Loc: ast.Loc{Start: start}}

	// Optional DECLARE section.
	if p.curIs(kwDECLARE) {
		p.advance() // consume DECLARE
		decls, err := p.parseScriptDeclarationList()
		if err != nil {
			return nil, err
		}
		stmt.Decls = decls
	}

	// BEGIN <statement_list>.
	if _, err := p.expect(kwBEGIN); err != nil {
		return nil, err
	}
	// https://docs.snowflake.com/en/sql-reference/sql/create-procedure
	if p.curWord("ATOMIC") && !p.isAssign(p.peekNext()) {
		p.advance() // consume ATOMIC
		stmt.Atomic = true
	}
	body, err := p.parseScriptStatementList(kwEND, kwSCRIPT_EXCEPTION)
	if err != nil {
		return nil, err
	}
	stmt.Body = body

	// Optional EXCEPTION section.
	if p.curIs(kwSCRIPT_EXCEPTION) {
		p.advance() // consume EXCEPTION
		handlers, err := p.parseScriptExceptionHandlers()
		if err != nil {
			return nil, err
		}
		stmt.Handlers = handlers
	}

	// END [ <label> ].
	if _, err := p.expect(kwEND); err != nil {
		return nil, err
	}
	if label, ok := p.tryParseScriptLabel(); ok {
		stmt.Label = label
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// tryParseScriptLabel consumes an optional trailing block/loop label after an
// END (or END FOR / END LOOP / ...) and reports whether one was present. A
// keyword is a label only where the statement ends after it: the CALL after the
// block of WITH <name> AS PROCEDURE is none.
func (p *Parser) tryParseScriptLabel() (ast.Ident, bool) {
	if !p.isScriptName() || p.cur.Type >= 700 && !p.nextIs(';') && !p.nextIs(tokEOF) {
		return ast.Ident{}, false
	}
	tok := p.advance()
	return ast.Ident{Name: tok.Str, Quoted: tok.Type == tokQuotedIdent, Loc: tok.Loc}, true
}

// isScriptName reports whether the current token can name a variable, a cursor,
// an exception or a label in a block. Unlike a column, none can be named BEGIN
// or END.
func (p *Parser) isScriptName() bool {
	return isNameToken(p.cur.Type) && !p.curIs(kwBEGIN) && !p.curIs(kwEND)
}

// parseScriptName parses a name that isScriptName accepts.
func (p *Parser) parseScriptName() (ast.Ident, error) {
	if !p.isScriptName() {
		return ast.Ident{}, p.syntaxErrorAtCur()
	}
	return p.parseIdent()
}

// ---------------------------------------------------------------------------
// DECLARE section
// ---------------------------------------------------------------------------

// parseScriptDeclarationList parses the declarations between DECLARE and BEGIN,
// at least one, each ended by a semicolon:
//
//	<declaration>; [ <declaration>; ... ] BEGIN
func (p *Parser) parseScriptDeclarationList() ([]ast.Node, error) {
	var decls []ast.Node
	for {
		if p.curIs(tokEOF) {
			return nil, p.unterminated("DECLARE section (expected BEGIN)")
		}
		var decl *ast.ScriptDeclaration
		var err error
		if p.isScriptName() && p.nextIs(kwPROCEDURE) {
			decl, err = p.parseScriptProcedure()
		} else {
			decl, err = p.parseScriptDeclaration()
		}
		if err != nil {
			return nil, err
		}
		decls = append(decls, decl)
		if err := p.expectScriptSeparator(); err != nil {
			return nil, err
		}
		if p.curIs(kwBEGIN) {
			return decls, nil
		}
	}
}

// parseScriptDeclaration parses one DECLARE entry, or what LET declares. The
// form is selected by the token that follows the declared name:
//
//	<name> CURSOR FOR { <query> | <call> | <resultset> }
//	<name> RESULTSET [ { DEFAULT | := } [ ASYNC ] ( <statement> ) ]
//	<name> EXCEPTION [ ( <number>, '<message>' ) ]
//	<name> PROCEDURE ( ... ) RETURNS ... AS <body>
//	<name> [ <type> ] [ { DEFAULT | := } <expr> ]
//
// https://docs.snowflake.com/en/developer-guide/snowflake-scripting/variables
// https://docs.snowflake.com/en/developer-guide/snowflake-scripting/cursors
// https://docs.snowflake.com/en/developer-guide/snowflake-scripting/resultsets
// https://docs.snowflake.com/en/developer-guide/snowflake-scripting/exceptions
func (p *Parser) parseScriptDeclaration() (*ast.ScriptDeclaration, error) {
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	decl := &ast.ScriptDeclaration{Name: name, Loc: ast.Loc{Start: name.Loc.Start}}

	switch {
	case p.curIs(kwSCRIPT_CURSOR):
		p.advance() // consume CURSOR
		decl.Kind = ast.ScriptDeclCursor
		if _, err := p.expect(kwFOR); err != nil {
			return nil, err
		}
		switch {
		case p.startsQuery(), p.curIs('('):
			decl.Query, err = p.parseQueryStmt()
		case p.curIs(kwCALL) && !p.nextIs(';'):
			decl.Query, err = p.parseCallStmt()
		default:
			decl.Source, err = p.parseScriptName()
		}

	case p.curIs(kwSCRIPT_RESULTSET):
		p.advance() // consume RESULTSET
		decl.Kind = ast.ScriptDeclResultset
		if p.tryParseAssignOp() {
			decl.Async, decl.Query, err = p.parseResultsetValue()
		}

	case p.curIs(kwSCRIPT_EXCEPTION):
		p.advance() // consume EXCEPTION
		decl.Kind = ast.ScriptDeclException
		if p.curIs('(') {
			decl.ExcArgs, err = p.parseScriptExceptionArgs()
		}

	default:
		decl.Kind = ast.ScriptDeclVar
		if !p.startsAssignOp() && !p.curIs(';') {
			if decl.Type, err = p.parseDataType(); err != nil {
				return nil, err
			}
		}
		if p.tryParseAssignOp() {
			decl.Default, err = p.parseExpr()
		}
	}
	if err != nil {
		return nil, err
	}
	decl.Loc.End = p.prev.Loc.End
	return decl, nil
}

// parseScriptExceptionArgs parses the ( <number>, '<message>' ) of an exception.
func (p *Parser) parseScriptExceptionArgs() ([]ast.Node, error) {
	p.advance() // consume '('
	if !p.curIs(tokInt) && !(p.curIs('-') && p.nextIs(tokInt)) {
		return nil, p.syntaxErrorAtCur()
	}
	number, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	if !p.curIs(tokString) {
		return nil, p.syntaxErrorAtCur()
	}
	message, err := p.parsePrimaryExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return []ast.Node{number, message}, nil
}

// parseScriptProcedure parses a procedure that a DECLARE section defines:
//
//	<name> PROCEDURE ( ... ) RETURNS ... AS <body>
//
// https://docs.snowflake.com/en/developer-guide/stored-procedure/stored-procedures-nested-stored-procedures
func (p *Parser) parseScriptProcedure() (*ast.ScriptDeclaration, error) {
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	p.advance() // consume PROCEDURE
	proc := &ast.CreateRoutineStmt{
		Kind: ast.RoutineProcedure,
		Name: &ast.ObjectName{Name: name, Loc: name.Loc},
		Loc:  name.Loc,
	}
	if err := p.parseRoutineDefinition(proc); err != nil {
		return nil, err
	}
	if proc.Body == "" {
		return nil, p.syntaxErrorAtCur()
	}
	return &ast.ScriptDeclaration{Kind: ast.ScriptDeclProcedure, Name: name, Procedure: proc, Loc: proc.Loc}, nil
}

// parseResultsetValue parses what a RESULTSET holds: [ ASYNC ] ( <statement> ).
func (p *Parser) parseResultsetValue() (async bool, stmt ast.Node, err error) {
	if p.curIs(kwSCRIPT_ASYNC) {
		p.advance() // consume ASYNC
		async = true
	}
	if _, err := p.expect('('); err != nil {
		return false, nil, err
	}
	if stmt, err = p.parseTopStmt(); err != nil {
		return false, nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return false, nil, err
	}
	return async, stmt, nil
}

// ---------------------------------------------------------------------------
// EXCEPTION section
// ---------------------------------------------------------------------------

// parseScriptExceptionHandlers parses the WHEN handlers before END, at least
// one:
//
//	WHEN { <exc_name> | OTHER } [ OR ... ] [ { EXIT | CONTINUE } ] THEN <stmts>
//
// https://docs.snowflake.com/en/developer-guide/snowflake-scripting/exceptions
func (p *Parser) parseScriptExceptionHandlers() ([]ast.Node, error) {
	var handlers []ast.Node
	for len(handlers) == 0 || p.curIs(kwWHEN) {
		whenTok, err := p.expect(kwWHEN)
		if err != nil {
			return nil, err
		}
		h := &ast.ScriptExceptionHandler{Loc: ast.Loc{Start: whenTok.Loc.Start}}
		for {
			if p.curIs(kwSCRIPT_OTHER) {
				p.advance() // consume OTHER
				h.Other = true
			} else {
				n, err := p.parseScriptName()
				if err != nil {
					return nil, err
				}
				h.Names = append(h.Names, n)
			}
			if !p.curIs(kwOR) {
				break
			}
			p.advance() // consume OR
		}
		if p.curIs(kwSCRIPT_EXIT) || p.curIs(kwCONTINUE) {
			h.Continue = p.advance().Type == kwCONTINUE
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return nil, err
		}
		if h.Body, err = p.parseScriptStatementList(kwWHEN, kwEND); err != nil {
			return nil, err
		}
		h.Loc.End = p.prev.Loc.End
		handlers = append(handlers, h)
	}
	return handlers, nil
}

// ---------------------------------------------------------------------------
// Statement list
// ---------------------------------------------------------------------------

// parseScriptStatementList parses the statements before one of the given
// keywords, which it leaves: at least one, each ended by a semicolon.
//
// https://docs.snowflake.com/en/developer-guide/snowflake-scripting/blocks
func (p *Parser) parseScriptStatementList(terminators ...int) ([]ast.Node, error) {
	var stmts []ast.Node
	for {
		if p.curIs(tokEOF) {
			return nil, p.unterminated("scripting block")
		}
		s, err := p.parseScriptStatement()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
		if err := p.expectScriptSeparator(); err != nil {
			return nil, err
		}
		// WHEN := 1 assigns a variable.
		if slices.Contains(terminators, p.cur.Type) && !p.nextIs(':') {
			return stmts, nil
		}
	}
}

// expectScriptSeparator consumes the semicolon after a statement or a
// declaration, and any more that follow it.
func (p *Parser) expectScriptSeparator() error {
	if p.curIs(tokEOF) {
		return p.unterminated("scripting block")
	}
	if _, err := p.expect(';'); err != nil {
		return err
	}
	for p.curIs(';') {
		p.advance()
	}
	return nil
}

// ---------------------------------------------------------------------------
// Statement dispatch
// ---------------------------------------------------------------------------

// parseScriptStatement parses one statement of a block. The first token selects
// the form, except that a keyword before := is a variable:
//
//	nested block ...................... DECLARE / BEGIN
//	IF / CASE / FOR / WHILE / REPEAT / LOOP ... control flow
//	BREAK / CONTINUE / RETURN / RAISE ... jump statements
//	LET ............................... declaration-statement
//	OPEN / FETCH / CLOSE .............. cursor statements
//	ASYNC / AWAIT / CANCEL ............ child jobs
//	NULL .............................. nothing
//	<var> := <expr> ................... assignment
//	<function>( <args> ) .............. a function called for its effect
//	<sql> ............................. any SQL statement (reuses parseTopStmt)
func (p *Parser) parseScriptStatement() (ast.Node, error) {
	if !p.enterScript() {
		return nil, p.errScriptTooDeep()
	}
	defer p.leaveScript()

	if p.isScriptName() && !p.curIs(kwDECLARE) && p.isAssign(p.peekNext()) {
		return p.parseScriptAssign()
	}
	switch {
	case p.curIs(kwDECLARE):
		return p.parseScriptBlock()
	case p.curIs(kwBEGIN):
		// In a block Snowflake takes BEGIN TRANSACTION, but refuses BEGIN WORK,
		// BEGIN NAME and a bare BEGIN.
		if p.nextIs(kwTRANSACTION) {
			return p.parseBeginStmt()
		}
		return p.parseScriptBlock()
	case p.curIs(kwIF):
		return p.parseScriptIf()
	case p.curIs(kwCASE):
		return p.parseScriptCase()
	case p.curIs(kwFOR):
		return p.parseScriptFor()
	case p.curIs(kwSCRIPT_WHILE):
		return p.parseScriptWhile()
	case p.curIs(kwSCRIPT_REPEAT):
		return p.parseScriptRepeat()
	case p.curIs(kwSCRIPT_LOOP):
		return p.parseScriptLoop()
	case p.curIs(kwSCRIPT_BREAK), p.curIs(kwSCRIPT_EXIT):
		return p.parseScriptBreak()
	case p.curIs(kwCONTINUE), p.curIs(kwSCRIPT_ITERATE):
		return p.parseScriptContinue()
	case p.curIs(kwRETURN):
		return p.parseScriptReturn()
	case p.curIs(kwSCRIPT_RAISE):
		return p.parseScriptRaise()
	case p.curIs(kwSCRIPT_LET):
		return p.parseScriptLet()
	case p.curIs(kwSCRIPT_OPEN):
		return p.parseScriptOpen()
	case p.curIs(kwFETCH):
		return p.parseScriptFetch()
	case p.curIs(kwSCRIPT_CLOSE):
		return p.parseScriptClose()
	case p.curIs(kwNULL):
		return &ast.ScriptNullStmt{Loc: p.advance().Loc}, nil
	case p.curIs(kwSCRIPT_ASYNC):
		return p.parseScriptAsync()
	case p.curWord("AWAIT"):
		return p.parseScriptAwait()
	case p.curWord("CANCEL"):
		return p.parseScriptCancel()
	case p.curIs(tokIdent) && p.nextIs('('):
		return p.parseScriptCallStmt()
	default:
		return p.parseTopStmt()
	}
}

// parseScriptAsync parses ASYNC ( <statement> ). cur is ASYNC.
//
// https://docs.snowflake.com/en/developer-guide/snowflake-scripting/asynchronous-child-jobs
func (p *Parser) parseScriptAsync() (ast.Node, error) {
	start := p.cur.Loc.Start
	_, stmt, err := p.parseResultsetValue()
	if err != nil {
		return nil, err
	}
	return &ast.ScriptAsyncStmt{Stmt: stmt, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}, nil
}

// parseScriptAwait parses AWAIT { ALL | <resultset> }. cur is AWAIT.
//
// https://docs.snowflake.com/en/sql-reference/snowflake-scripting/await
func (p *Parser) parseScriptAwait() (ast.Node, error) {
	stmt := &ast.ScriptAwaitStmt{Loc: p.advance().Loc}
	if p.curIs(kwALL) {
		p.advance() // consume ALL
		stmt.All = true
	} else {
		name, err := p.parseScriptName()
		if err != nil {
			return nil, err
		}
		stmt.Name = name
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseScriptCancel parses CANCEL <resultset>. cur is CANCEL.
//
// https://docs.snowflake.com/en/sql-reference/snowflake-scripting/cancel
func (p *Parser) parseScriptCancel() (ast.Node, error) {
	stmt := &ast.ScriptCancelStmt{Loc: p.advance().Loc}
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name
	stmt.Loc.End = name.Loc.End
	return stmt, nil
}

// parseScriptCallStmt parses <function>( [ <expr> [ , ... ] ] ). The server
// refuses a quoted or qualified name here, and named arguments.
//
// https://docs.snowflake.com/en/developer-guide/logging-tracing/logging-snowflake-scripting
func (p *Parser) parseScriptCallStmt() (ast.Node, error) {
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	call := &ast.FuncCallExpr{Name: ast.ObjectName{Name: name, Loc: name.Loc}, Loc: name.Loc}
	for !p.curIs(')') {
		arg, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		call.Args = append(call.Args, arg)
		if !p.curIs(',') {
			break
		}
		if p.advance(); p.curIs(')') {
			return nil, p.syntaxErrorAtCur()
		}
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	call.Loc.End = closeTok.Loc.End
	return &ast.ScriptCallStmt{Call: call, Loc: call.Loc}, nil
}

// parseScriptAssign parses an assignment. cur is the variable.
//
//	<var> := <expr>
//	<resultset> := [ ASYNC ] ( <statement> )
func (p *Parser) parseScriptAssign() (ast.Node, error) {
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	if p.curIs(kwDEFAULT) || !p.tryParseAssignOp() {
		return nil, p.syntaxErrorAtCur()
	}
	stmt := &ast.ScriptAssignStmt{Target: name, Loc: ast.Loc{Start: name.Loc.Start}}

	// Only the end tells a statement from an expression: (SELECT 1) + 1 is one,
	// (SELECT 1 ->> SELECT 2) is not.
	mayBeStmt := p.curIs('(') || p.curIs(kwSCRIPT_ASYNC) && p.nextIs('(')
	start := p.snapshot()
	stmt.Value, err = p.parseExpr()
	if mayBeStmt && (err != nil || !p.curIs(';')) {
		end := p.snapshot()
		p.restore(start)
		async, value, stmtErr := p.parseResultsetValue()
		switch {
		case stmtErr == nil:
			stmt.Async, stmt.Value, err = async, value, nil
		case err == nil:
			p.restore(end)
		}
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// LET
// ---------------------------------------------------------------------------

// parseScriptLet parses LET <declaration>. cur is LET.
//
// https://docs.snowflake.com/en/sql-reference/snowflake-scripting/let
func (p *Parser) parseScriptLet() (ast.Node, error) {
	letTok := p.advance() // consume LET
	decl, err := p.parseScriptDeclaration()
	if err != nil {
		return nil, err
	}
	return &ast.ScriptLetStmt{
		Kind:    decl.Kind,
		Name:    decl.Name,
		Type:    decl.Type,
		Default: decl.Default,
		Query:   decl.Query,
		Source:  decl.Source,
		Async:   decl.Async,
		ExcArgs: decl.ExcArgs,
		Loc:     ast.Loc{Start: letTok.Loc.Start, End: decl.Loc.End},
	}, nil
}

// ---------------------------------------------------------------------------
// IF
// ---------------------------------------------------------------------------

// parseScriptIf parses an IF statement. cur is IF:
//
//	IF ( <cond> ) THEN <stmts> [ ELSEIF ( <cond> ) THEN <stmts> ]* [ ELSE <stmts> ] END IF
func (p *Parser) parseScriptIf() (ast.Node, error) {
	ifTok := p.advance() // consume IF
	stmt := &ast.ScriptIfStmt{Loc: ast.Loc{Start: ifTok.Loc.Start}}

	// Leading IF arm.
	branch, err := p.parseScriptIfBranch()
	if err != nil {
		return nil, err
	}
	stmt.Branches = append(stmt.Branches, branch)

	// Zero or more ELSEIF arms.
	for p.curIs(kwSCRIPT_ELSEIF) {
		p.advance() // consume ELSEIF
		b, err := p.parseScriptIfBranch()
		if err != nil {
			return nil, err
		}
		stmt.Branches = append(stmt.Branches, b)
	}

	// Optional ELSE.
	if p.curIs(kwELSE) {
		p.advance() // consume ELSE
		body, err := p.parseScriptStatementList(kwEND)
		if err != nil {
			return nil, err
		}
		stmt.Else = body
	}

	// END IF.
	if _, err := p.expect(kwEND); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwIF); err != nil {
		return nil, err
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseScriptIfBranch parses `( <cond> ) THEN <stmts>` for one IF / ELSEIF arm.
// The body terminates at ELSEIF / ELSE / END (whichever comes first).
func (p *Parser) parseScriptIfBranch() (*ast.ScriptIfBranch, error) {
	startPos := p.cur.Loc.Start
	cond, err := p.parseScriptParenCondition()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTHEN); err != nil {
		return nil, err
	}
	body, err := p.parseScriptStatementList(kwSCRIPT_ELSEIF, kwELSE, kwEND)
	if err != nil {
		return nil, err
	}
	return &ast.ScriptIfBranch{
		Cond: cond,
		Body: body,
		Loc:  ast.Loc{Start: startPos, End: p.prev.Loc.End},
	}, nil
}

// ---------------------------------------------------------------------------
// CASE
// ---------------------------------------------------------------------------

// parseScriptCase parses a CASE statement (simple or searched). cur is CASE:
//
//	CASE [ ( <operand> ) ] WHEN <expr> THEN <stmts> [ WHEN ... ]* [ ELSE <stmts> ] END [ CASE ]
//
// The simple form has an operand expression after CASE (commonly parenthesized,
// e.g. `CASE (x)`); the searched form goes straight to WHEN. The operand is
// detected as "anything that is not the WHEN keyword".
func (p *Parser) parseScriptCase() (ast.Node, error) {
	caseTok := p.advance() // consume CASE
	stmt := &ast.ScriptCaseStmt{Loc: ast.Loc{Start: caseTok.Loc.Start}}

	// Optional operand (simple CASE). Searched CASE begins directly with WHEN.
	if !p.curIs(kwWHEN) {
		operand, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		stmt.Operand = operand
	}

	// One or more WHEN <expr> THEN <stmts> arms.
	for p.curIs(kwWHEN) {
		startPos := p.cur.Loc.Start
		p.advance() // consume WHEN
		match, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return nil, err
		}
		body, err := p.parseScriptStatementList(kwWHEN, kwELSE, kwEND)
		if err != nil {
			return nil, err
		}
		stmt.Whens = append(stmt.Whens, &ast.ScriptCaseWhen{
			Match: match,
			Body:  body,
			Loc:   ast.Loc{Start: startPos, End: p.prev.Loc.End},
		})
	}
	if len(stmt.Whens) == 0 {
		// CASE with no WHEN arm is malformed.
		return nil, p.syntaxErrorAtCur()
	}

	// Optional ELSE.
	if p.curIs(kwELSE) {
		p.advance() // consume ELSE
		body, err := p.parseScriptStatementList(kwEND)
		if err != nil {
			return nil, err
		}
		stmt.Else = body
	}

	// END [ CASE ].
	if _, err := p.expect(kwEND); err != nil {
		return nil, err
	}
	if p.curIs(kwCASE) {
		p.advance() // consume optional CASE
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// FOR
// ---------------------------------------------------------------------------

// parseScriptFor parses a FOR loop in either form. cur is FOR:
//
//	FOR <counter> IN [ REVERSE ] <start> TO <end> <loop body> [ <label> ]
//	FOR <row> IN <source> <loop body> [ <label> ]
//
// The source is a cursor, a RESULTSET or a query in parentheses, and the server
// reads it as any expression; TO tells the forms apart.
//
// https://docs.snowflake.com/en/sql-reference/snowflake-scripting/for
func (p *Parser) parseScriptFor() (ast.Node, error) {
	forTok := p.advance() // consume FOR
	stmt := &ast.ScriptForStmt{Loc: ast.Loc{Start: forTok.Loc.Start}}

	v, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	stmt.Var = v

	if _, err := p.expect(kwIN); err != nil {
		return nil, err
	}
	if p.curIs(kwSCRIPT_REVERSE) && p.startsReverseRange() {
		p.advance() // consume REVERSE
		stmt.Reverse = true
	}
	first, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if stmt.Reverse || p.curIs(kwTO) {
		stmt.Kind = ast.ScriptForCounter
		stmt.Start = first
		if _, err := p.expect(kwTO); err != nil {
			return nil, err
		}
		if stmt.End, err = p.parseExpr(); err != nil {
			return nil, err
		}
	} else {
		stmt.Kind = ast.ScriptForCursor
		stmt.Source = first
	}

	if stmt.Body, stmt.Label, err = p.parseScriptLoopBody(kwDO, kwFOR); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// startsReverseRange reports whether the REVERSE at cur is the modifier and not
// a name, which an operator or the loop's body follows.
func (p *Parser) startsReverseRange() bool {
	next := p.peekNext().Type
	return next != kwDO && next != kwSCRIPT_LOOP &&
		(next >= tokInt && next < tokDoubleColon || next >= 700 || next == '(' || next == '-' || next == '+' || next == ':')
}

// parseScriptLoopBody parses the body of a FOR or a WHILE and its label:
//
//	DO <stmts> END { FOR | WHILE } [ <label> ]
//	LOOP <stmts> END LOOP [ <label> ]
func (p *Parser) parseScriptLoopBody(opener, closer int) (body []ast.Node, label ast.Ident, err error) {
	if p.curIs(kwSCRIPT_LOOP) {
		opener, closer = kwSCRIPT_LOOP, kwSCRIPT_LOOP
	}
	if _, err := p.expect(opener); err != nil {
		return nil, label, err
	}
	if body, err = p.parseScriptStatementList(kwEND); err != nil {
		return nil, label, err
	}
	if label, err = p.parseScriptEnd(closer); err != nil {
		return nil, label, err
	}
	return body, label, nil
}

// parseScriptEnd parses the END <closer> [ <label> ] of a loop.
func (p *Parser) parseScriptEnd(closer int) (ast.Ident, error) {
	if _, err := p.expect(kwEND); err != nil {
		return ast.Ident{}, err
	}
	if _, err := p.expect(closer); err != nil {
		return ast.Ident{}, err
	}
	label, _ := p.tryParseScriptLabel()
	return label, nil
}

// ---------------------------------------------------------------------------
// WHILE / REPEAT / LOOP
// ---------------------------------------------------------------------------

// parseScriptWhile parses `WHILE ( <cond> ) { DO | LOOP } <stmts> END { WHILE | LOOP } [ <label> ]`.
func (p *Parser) parseScriptWhile() (ast.Node, error) {
	whileTok := p.advance() // consume WHILE
	stmt := &ast.ScriptWhileStmt{Loc: ast.Loc{Start: whileTok.Loc.Start}}

	cond, err := p.parseScriptParenCondition()
	if err != nil {
		return nil, err
	}
	stmt.Cond = cond
	if stmt.Body, stmt.Label, err = p.parseScriptLoopBody(kwDO, kwSCRIPT_WHILE); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseScriptRepeat parses `REPEAT <stmts> UNTIL ( <cond> ) END REPEAT [ <label> ]`.
func (p *Parser) parseScriptRepeat() (ast.Node, error) {
	repeatTok := p.advance() // consume REPEAT
	stmt := &ast.ScriptRepeatStmt{Loc: ast.Loc{Start: repeatTok.Loc.Start}}

	body, err := p.parseScriptStatementList(kwSCRIPT_UNTIL)
	if err != nil {
		return nil, err
	}
	stmt.Body = body
	if _, err := p.expect(kwSCRIPT_UNTIL); err != nil {
		return nil, err
	}
	if stmt.Cond, err = p.parseScriptParenCondition(); err != nil {
		return nil, err
	}
	if stmt.Label, err = p.parseScriptEnd(kwSCRIPT_REPEAT); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseScriptLoop parses `LOOP <stmts> END LOOP [ <label> ]`.
func (p *Parser) parseScriptLoop() (ast.Node, error) {
	stmt := &ast.ScriptLoopStmt{Loc: p.cur.Loc}
	var err error
	if stmt.Body, stmt.Label, err = p.parseScriptLoopBody(kwSCRIPT_LOOP, kwSCRIPT_LOOP); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// Jump statements: BREAK / CONTINUE / RETURN / RAISE
// ---------------------------------------------------------------------------

// parseScriptBreak parses `BREAK [ <label> ]` (alias EXIT). cur is BREAK/EXIT.
func (p *Parser) parseScriptBreak() (ast.Node, error) {
	tok := p.advance() // consume BREAK / EXIT
	stmt := &ast.ScriptBreakStmt{Loc: tok.Loc}
	if label, ok := p.tryParseScriptLabel(); ok {
		stmt.Label = label
		stmt.Loc.End = label.Loc.End
	}
	return stmt, nil
}

// parseScriptContinue parses `CONTINUE [ <label> ]` (alias ITERATE). cur is
// CONTINUE/ITERATE.
func (p *Parser) parseScriptContinue() (ast.Node, error) {
	tok := p.advance() // consume CONTINUE / ITERATE
	stmt := &ast.ScriptContinueStmt{Loc: tok.Loc}
	if label, ok := p.tryParseScriptLabel(); ok {
		stmt.Label = label
		stmt.Loc.End = label.Loc.End
	}
	return stmt, nil
}

// parseScriptReturn parses `RETURN [ <expr> ]`. cur is RETURN. A bare RETURN
// (followed by the semicolon) has no value.
func (p *Parser) parseScriptReturn() (ast.Node, error) {
	tok := p.advance() // consume RETURN
	stmt := &ast.ScriptReturnStmt{Loc: tok.Loc}
	if p.curIs(';') {
		return stmt, nil
	}
	var err error
	if p.curIs(kwTABLE) {
		stmt.Value, err = p.parseScriptReturnTable()
	} else {
		stmt.Value, err = p.parseExpr()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseScriptReturnTable parses what returns a table, as a call of TABLE:
//
//	TABLE( { <resultset> | RESULTSET_FROM_CURSOR( <cursor> ) } )
//
// https://docs.snowflake.com/en/sql-reference/snowflake-scripting/return
func (p *Parser) parseScriptReturnTable() (ast.Node, error) {
	return p.parseScriptCall(func() (ast.Node, error) {
		if p.curWord("RESULTSET_FROM_CURSOR") && p.nextIs('(') {
			return p.parseScriptCall(p.parseScriptVariable)
		}
		return p.parseScriptVariable()
	})
}

// parseScriptCall parses <word>( <arg> ) into a call. cur is the word.
func (p *Parser) parseScriptCall(parseArg func() (ast.Node, error)) (ast.Node, error) {
	tok := p.advance()
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	arg, err := parseArg()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &ast.FuncCallExpr{
		Name: ast.ObjectName{Name: ast.Ident{Name: tok.Str, Loc: tok.Loc}, Loc: tok.Loc},
		Args: []ast.Node{arg},
		Loc:  ast.Loc{Start: tok.Loc.Start, End: p.prev.Loc.End},
	}, nil
}

// parseScriptVariable parses a variable's name as an expression.
func (p *Parser) parseScriptVariable() (ast.Node, error) {
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	return &ast.ColumnRef{Parts: []ast.Ident{name}, Loc: name.Loc}, nil
}

// parseScriptRaise parses `RAISE [ <exc_name> ]`. cur is RAISE. A bare RAISE
// re-raises the current exception (valid only inside a handler, but parsed
// structurally regardless).
func (p *Parser) parseScriptRaise() (ast.Node, error) {
	tok := p.advance() // consume RAISE
	stmt := &ast.ScriptRaiseStmt{Loc: tok.Loc}
	if p.curIs(';') {
		return stmt, nil
	}
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name
	stmt.Loc.End = name.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// Cursor statements: OPEN / FETCH / CLOSE
// ---------------------------------------------------------------------------

// parseScriptOpen parses `OPEN <cursor> [ USING ( <bind> [ , ... ] ) ]`. cur is OPEN.
func (p *Parser) parseScriptOpen() (ast.Node, error) {
	openTok := p.advance() // consume OPEN
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	stmt := &ast.ScriptOpenStmt{Cursor: name, Loc: ast.Loc{Start: openTok.Loc.Start, End: name.Loc.End}}

	if p.curIs(kwUSING) {
		p.advance() // consume USING
		args, end, err := p.parseScriptParenExprList()
		if err != nil {
			return nil, err
		}
		stmt.Using = args
		stmt.Loc.End = end
	}
	return stmt, nil
}

// parseScriptFetch parses `FETCH <cursor> INTO [ : ] <var> [ , ... ]`. cur is FETCH.
func (p *Parser) parseScriptFetch() (ast.Node, error) {
	fetchTok := p.advance() // consume FETCH
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	stmt := &ast.ScriptFetchStmt{Cursor: name, Loc: ast.Loc{Start: fetchTok.Loc.Start, End: name.Loc.End}}

	if !p.curIs(kwINTO) {
		return nil, p.syntaxErrorAtCur()
	}
	if stmt.Into, err = p.parseIntoVariables(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseScriptClose parses `CLOSE <cursor>`. cur is CLOSE.
func (p *Parser) parseScriptClose() (ast.Node, error) {
	closeTok := p.advance() // consume CLOSE
	name, err := p.parseScriptName()
	if err != nil {
		return nil, err
	}
	return &ast.ScriptCloseStmt{
		Cursor: name,
		Loc:    ast.Loc{Start: closeTok.Loc.Start, End: name.Loc.End},
	}, nil
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

// parseScriptParenCondition parses `( <cond> )` — the condition shared by IF /
// ELSEIF / WHILE / UNTIL, whose parentheses hold the whole of it and which is an
// expression, not a query. The parentheses are kept, as a ParenExpr.
func (p *Parser) parseScriptParenCondition() (ast.Node, error) {
	open, err := p.expect('(')
	if err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	return &ast.ParenExpr{Expr: cond, Loc: ast.Loc{Start: open.Loc.Start, End: closeTok.Loc.End}}, nil
}

// parseScriptParenExprList parses `( <expr> [ , <expr> ... ] )` and returns the
// expressions plus the end offset of the closing ')'.
func (p *Parser) parseScriptParenExprList() ([]ast.Node, int, error) {
	if _, err := p.expect('('); err != nil {
		return nil, 0, err
	}
	args, err := p.parseExprList()
	if err != nil {
		return nil, 0, err
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, 0, err
	}
	return args, closeTok.Loc.End, nil
}

// startsAssignOp reports whether cur begins an assignment operator: either the
// `:=` operator (a ':' followed by '=') or the DEFAULT keyword. Used to decide
// whether a declaration / LET has reached its value (so the optional type slot
// is skipped).
func (p *Parser) startsAssignOp() bool {
	if p.curIs(kwDEFAULT) {
		return true
	}
	return p.isAssign(p.cur)
}

// isAssign reports whether tok starts :=, which holds no space.
func (p *Parser) isAssign(tok Token) bool {
	return tok.Type == ':' && strings.HasPrefix(p.input[tok.Loc.End-p.base:], "=")
}

// tryParseAssignOp consumes an assignment operator — `:=` or the DEFAULT keyword
// — if present, and reports whether one was consumed.
func (p *Parser) tryParseAssignOp() bool {
	if p.curIs(kwDEFAULT) {
		p.advance() // consume DEFAULT
		return true
	}
	if p.isAssign(p.cur) {
		p.advance() // consume ':'
		p.advance() // consume '='
		return true
	}
	return false
}

// unterminated returns a ParseError for a scripting construct that hit EOF
// before its closing keyword. This is the fast-fail path that prevents a
// never-closed block from looping.
func (p *Parser) unterminated(what string) *ParseError {
	return &ParseError{Position: p.cur.Loc.Start, End: p.cur.Loc.End, Message: "unterminated " + what + " at end of input"}
}
