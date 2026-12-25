// Package parser implements a recursive descent SQL parser for T-SQL (SQL Server).
//
// This parser reuses the lexer and keyword definitions from this package
// and produces AST nodes from the mssql/ast package.
package parser

import (
	"fmt"
	"reflect"
	"strings"

	nodes "github.com/bytebase/omni/mssql/ast"
)

// Parser is a recursive descent parser for T-SQL.
type Parser struct {
	lexer   *Lexer
	source  string // original SQL input (for error context extraction)
	cur     Token  // current token
	prev    Token  // previous token (for error reporting)
	nextBuf Token  // buffered next token for 2-token lookahead
	hasNext bool   // whether nextBuf is valid

	// Completion mode fields.
	completing bool          // true when running in completion mode
	cursorOff  int           // byte offset of the cursor
	candidates *CandidateSet // collected candidates
	collecting bool          // true once cursor position has been reached
	maxCollect int           // max candidates before stopping

	// searchCondDepth is non-zero while parsing a T-SQL <search_condition>
	// (WHERE / HAVING / JOIN ON / CASE WHEN / MERGE WHEN / IF / WHILE /
	// CHECK). Full-text predicates (CONTAINS / FREETEXT) are only allowed
	// when this depth is > 0, matching SqlScriptDOM's separation of
	// booleanExpressionWithFlags from expressionWithFlags.
	searchCondDepth int
	// subqueryDepth is non-zero while parsing a subquery's query expression,
	// whose ORDER BY SQL Server holds to TOP, OFFSET or FOR and which takes no
	// FOR BROWSE (Msg 1033, 176).
	subqueryDepth int
	// dmlTrigger is set while the body of a DML trigger is parsed, where a
	// search condition may test UPDATE ( column ) (updateCall, TSql160.g).
	dmlTrigger bool
	// tableTypeBody is set while the body of a table variable, a table type
	// or a function's returned table is parsed, which take no FOREIGN KEY or
	// REFERENCES (ThrowSyntaxErrorIfNotCreateAlterTable, TSql160.g:29933).
	tableTypeBody bool
	// createTypeBody is set while the body of CREATE TYPE ... AS TABLE is
	// parsed, whose keys name no filegroup (Msg 156, measured), though a
	// table variable's and a function's returned table's do.
	createTypeBody bool
	// alterTableAddColumn is set while a column of ALTER TABLE's ADD list is
	// parsed, the one place a column's DEFAULT takes WITH VALUES
	// (defaultColumnConstraint, TSql160.g:29639).
	alterTableAddColumn bool
	depth               int // nesting depth of the productions being parsed (see enterNesting)

	// procWhileDepth, procCatchDepth and procRoutineDepth count the WHILE
	// bodies, CATCH blocks and procedure or function bodies being parsed:
	// BREAK and CONTINUE need a WHILE, THROW without arguments a CATCH
	// block, and RETURN with a value a routine (control_flow.go).
	procWhileDepth   int
	procCatchDepth   int
	procRoutineDepth int
	// batchStart is set while the statement about to be parsed is the first
	// of its batch (the start of the text, or after a GO): batch
	// (TSql160.g:158) takes optSimpleExecute there, a procedure called by
	// name without EXEC (execute.go, parseImpliedExecStmt).
	batchStart bool
	// procedureBatch is set by CREATE or ALTER PROCEDURE and cleared by GO:
	// a procedure's body runs to the end of its batch, so every statement
	// after AS is the procedure's (procedureStatementBody, TSql160.g), and a
	// RETURN there may take a value.
	procedureBatch bool
	// topLevel is set while the statement about to be parsed stands in its
	// batch itself, outside another statement and, under placement, a
	// procedure's or trigger's body: only there may one that must begin its
	// batch stand (batchStatement).
	topLevel bool
	// ownSelect is set while the query specifications of a SELECT that is a
	// statement of its own are parsed, and cleared inside each: only they take
	// INTO (parseOwnSelect).
	ownSelect bool
	// placement holds each batch to where SQL Server lets such a statement
	// stand in it (ParseScript).
	placement bool
}

// enterSearchCondition / leaveSearchCondition push and pop the boolean
// search-condition context. Use as:
//
//	p.enterSearchCondition(); defer p.leaveSearchCondition()
//	expr, err := p.parseExpr()
func (p *Parser) enterSearchCondition() { p.searchCondDepth++ }
func (p *Parser) leaveSearchCondition() { p.searchCondDepth-- }

// inSearchCondition reports whether we are currently parsing a search
// condition (WHERE-like boolean context).
func (p *Parser) inSearchCondition() bool { return p.searchCondDepth > 0 }

// Parse parses a T-SQL string into an AST list. A GO line ends a batch, and
// each batch is parsed alone, as SQL Server reads it: its statements end where
// the batch does, so none reads the GO as a name.
//
// A view, procedure, function, trigger, schema, default or rule may follow
// another statement of its batch, as a desired-state script holds them
// without GO; ParseScript refuses that, as SQL Server does.
func Parse(sql string) (*nodes.List, error) {
	return parse(sql, false)
}

// ParseScript parses sql as Parse does and holds each batch to where SQL
// Server lets a statement stand in it, as the server refuses a batch (both
// measured on SQL Server 2022): a view, procedure, function, trigger, schema,
// default or rule only first (Msg 111); nothing after a view, function,
// schema, default or rule; and none of them in a procedure's or trigger's
// body, which runs to the end of the batch (Msg 156).
func ParseScript(sql string) (*nodes.List, error) {
	return parse(sql, true)
}

func parse(sql string, placement bool) (*nodes.List, error) {
	var stmts []nodes.Node
	start := 0
	for _, sep := range BatchSeparators(sql) {
		// The batch ends at the line break before its GO line.
		batch, err := parseBatch(sql, start, max(start, strings.LastIndexByte(sql[:sep.Loc], '\n')), placement)
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, batch...)
		stmts = append(stmts, &nodes.GoStmt{Count: int(sep.Ival), Loc: nodes.Loc{Start: sep.Loc, End: sep.End}})
		start = sep.End
	}
	batch, err := parseBatch(sql, start, len(sql), placement)
	if err != nil {
		return nil, err
	}
	stmts = append(stmts, batch...)

	if len(stmts) == 0 {
		return &nodes.List{}, nil
	}
	return &nodes.List{Items: stmts}, nil
}

// BatchSeparators returns the GO lines of sql, each from its GO to its line
// break, with its count in Ival.
func BatchSeparators(sql string) []Token {
	var seps []Token
	l := NewLexer(sql)
	// The lexer returns tokEOF for a "" too, which the GO lines after it
	// still follow.
	for tok := l.NextToken(); tok.Type != tokEOF || l.pos < len(sql); tok = l.NextToken() {
		if tok.Type == tokGO {
			seps = append(seps, tok)
		}
	}
	return seps
}

// ParseStatement parses sql, one statement of a batch that a caller has
// parsed whole, as its batch reads it: GO in it is a word, as the batch is
// cut at its GO lines already. The statement may stand where its batch
// allows the most, first and in a procedure's body, which the whole parse
// has checked.
func ParseStatement(sql string) (*nodes.List, error) {
	p := &Parser{lexer: &Lexer{input: sql, goIsWord: true}, source: sql, procedureBatch: true}
	stmts, err := p.parseBatch()
	if err != nil {
		return nil, err
	}
	return &nodes.List{Items: stmts}, nil
}

// parseBatch parses the batch sql[start:end], with positions in sql.
func parseBatch(sql string, start, end int, placement bool) ([]nodes.Node, error) {
	p := &Parser{
		lexer:     &Lexer{input: sql[:end], pos: start},
		source:    sql[:end],
		placement: placement,
	}
	return p.parseBatch()
}

func (p *Parser) parseBatch() ([]nodes.Node, error) {
	p.advance()

	var stmts []nodes.Node
	// The batch's first statement may be a procedure called by name without
	// EXEC: batch (TSql160.g:158), script (TSql160.g:118). impliedBatch is set
	// while that is so, and declared holds the variables the batch declares so
	// far.
	batchStart := true
	impliedBatch := false
	declared := map[string]int{}
	// Under placement, a view, function, schema, default or rule closes its
	// batch, and the rest of a procedure's or trigger's batch is its body.
	closed, body := false, false
	for p.cur.Type != tokEOF {
		// Skip semicolons. A batch's first statement may not follow one: SQL
		// Server refuses `; my_proc` (Msg 102), so the name is no longer the
		// batch's first statement (batch, TSql160.g:158).
		if p.cur.Type == ';' {
			p.advance()
			batchStart = false
			continue
		}
		// Check for lexer errors before parsing statement.
		if p.lexer.Err != nil {
			return nil, p.lexerError()
		}
		stmtStart := p.cur.Loc
		name := p.batchStatement()
		// SQL Server reads the statement after a procedure called by name as
		// it reads one nested in another (Msg 156, measured).
		afterImplied := p.placement && impliedBatch && len(stmts) == 1
		switch {
		case !p.placement || len(stmts) == 0 || afterImplied:
		case closed:
			return nil, p.syntaxErrorAtCur()
		case name != "" && !body:
			return nil, p.newCodedParseError(stmtStart, 111, "'"+name+"' must be the first statement in a query batch.")
		}
		p.topLevel = !body && !afterImplied
		first := batchStart
		p.batchStart = first
		stmt, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		// Check for lexer errors after parsing statement.
		if p.lexer.Err != nil {
			return nil, p.lexerError()
		}
		if isNilNode(stmt) {
			// A typed nil means a statement parser consumed input and gave
			// up without an error; report it even at EOF instead of dropping
			// the statement.
			if stmt != nil || p.cur.Type != tokEOF {
				return nil, p.syntaxErrorAtCur()
			}
			break
		}
		if first {
			e, ok := stmt.(*nodes.ExecStmt)
			impliedBatch = ok && e.Implied
		}
		if treeTooHigh(stmt, p.prev.End-stmtStart) {
			return nil, nestedTooDeeply(stmtStart)
		}
		// After the height check: the read below walks the tree (AGENTS.md,
		// "No input overflows the stack").
		if impliedBatch {
			if name, at := p.impliedBatchVariable(stmt, stmtStart, p.prev.End, declared); name != "" {
				return nil, p.newParseError(at, "Must declare the scalar variable \""+name+"\".")
			}
		}
		if p.placement && len(stmts) == 0 && name != "" {
			body = runsToBatchEnd(stmt)
			closed = !body
		}
		batchStart = false
		stmts = append(stmts, stmt)
	}
	// A comment or string left open at the end ends the text without a token.
	if p.lexer.Err != nil {
		return nil, p.lexerError()
	}
	return stmts, nil
}

// batchStatement returns the name SQL Server's Msg 111 gives the statement
// at p.cur when it must begin its batch, or "" (measured on SQL Server 2022,
// which names CREATE OR ALTER as CREATE).
func (p *Parser) batchStatement() string {
	if p.cur.Type != kwCREATE && p.cur.Type != kwALTER {
		return ""
	}
	verb, object := "CREATE", p.peekNext()
	switch {
	case p.cur.Type == kwALTER:
		verb = "ALTER"
	case object.Type == kwOR:
		object = p.peekThird()
	}
	switch object.Type {
	case kwPROC, kwPROCEDURE:
		return "CREATE/ALTER PROCEDURE"
	case kwVIEW, kwFUNCTION, kwTRIGGER:
		return verb + " " + strings.ToUpper(object.Str)
	case kwSCHEMA, kwDEFAULT, kwRULE:
		if verb == "CREATE" && p.peekNext().Type != kwOR {
			return verb + " " + strings.ToUpper(object.Str)
		}
	}
	return ""
}

// runsToBatchEnd reports whether the statements after stmt in its batch are
// its body: a procedure's or trigger's not written in a CLR assembly.
func runsToBatchEnd(stmt nodes.Node) bool {
	switch v := stmt.(type) {
	case *nodes.CreateProcedureStmt:
		return v.ExternalName == ""
	case *nodes.CreateTriggerStmt:
		return v.ExternalName == ""
	}
	return false
}

// impliedBatchVariable records the variables stmt declares and returns the
// first it uses that its batch has not declared before it, with its offset.
//
// SQL Server's parser reports Msg 137 ("Must declare the scalar variable") for
// a batch that uses a variable it does not declare, and a batch beginning with
// a call without EXEC can hold statements after the call (measured: `my_proc
// DECLARE @a INT` and `my_proc; SELECT 1` are accepted, `my_proc SET @a = 1`
// and `my_proc @a` are Msg 137). omni reads the variables of such a batch
// only: a row of compat.tsv is one statement, and its judge declares the
// variable it names before asking again, which it cannot do for a
// declaration that would take the call's place as the batch's first
// statement. Every other batch is read as written, variable or not.
//
// A DECLARE declares a variable where its @name is, so a use before it in the
// same statement is still undeclared, and an EXEC's `@p = ...` names a
// parameter at its own @p rather than using a variable: `@p = @p` names the
// first and uses the second. Every other @name is a use, which a token read of
// the statement finds whether the AST carries it as a node (VariableRef) or as
// a field (SET @a = ..., FETCH ... INTO @a, ...).
func (p *Parser) impliedBatchVariable(stmt nodes.Node, start, end int, declared map[string]int) (string, int) {
	names := map[int]bool{}
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		switch v := n.(type) {
		case *nodes.DeclareStmt:
			if v.Variables == nil {
				return true
			}
			for _, item := range v.Variables.Items {
				decl, ok := item.(*nodes.VariableDecl)
				if !ok {
					continue
				}
				name := strings.ToLower(decl.Name)
				if at, seen := declared[name]; !seen || decl.Loc.Start < at {
					declared[name] = decl.Loc.Start
				}
			}
		case *nodes.ExecArg:
			if v.Name != "" {
				names[v.Loc.Start] = true
			}
		}
		return true
	})
	if end <= start || end > len(p.source) {
		return "", -1
	}
	lexer := NewLexer(p.source[start:end])
	for {
		tok := lexer.NextToken()
		if tok.Type == tokEOF {
			return "", -1
		}
		if tok.Type != tokVARIABLE {
			continue
		}
		at := start + tok.Loc
		if names[at] {
			continue
		}
		// The declaration's own @name is no use of the variable.
		if declaredAt, ok := declared[strings.ToLower(tok.Str)]; ok && declaredAt <= at {
			continue
		}
		return tok.Str, at
	}
}

// isNilNode reports whether n is nil, including a typed nil such as a
// (*nodes.SelectStmt)(nil) stored in the interface. Sub-parsers return
// concrete pointer types, so a nil result converts to a non-nil interface
// that a plain == nil check would let through as a statement.
func isNilNode(n nodes.Node) bool {
	if n == nil {
		return true
	}
	v := reflect.ValueOf(n)
	return v.Kind() == reflect.Ptr && v.IsNil()
}

// parseWithStmt parses a statement that starts with a WITH (CTE) clause.
//
// BNF: mssql/parser/bnf/select-transact-sql.bnf
//
//	[ WITH <common_table_expression> [ ,...n ] ]
//	{ SELECT | INSERT | UPDATE | DELETE | MERGE } ...
//
// T-SQL attaches the CTE list to the DML statement that follows it, so the
// WITH clause is parsed once here and handed to the matching statement
// parser. The resulting node starts at the WITH keyword.
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/queries/with-common-table-expression-transact-sql
func (p *Parser) parseWithStmt() (nodes.StmtNode, error) {
	loc := p.pos()
	withClause, err := p.parseWithClause(true)
	if err != nil {
		return nil, err
	}

	// Completion: after the CTE list → the statement it belongs to.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwSELECT)
		p.addTokenCandidate(kwINSERT)
		p.addTokenCandidate(kwUPDATE)
		p.addTokenCandidate(kwDELETE)
		p.addTokenCandidate(kwMERGE)
		return nil, errCollecting
	}

	switch p.cur.Type {
	case kwSELECT:
		return p.parseOwnSelect(func() (*nodes.SelectStmt, error) {
			return p.parseSelectStmtAfterWith(loc, withClause)
		})
	case kwINSERT:
		stmt, err := p.parseInsertStmt()
		if err != nil {
			return nil, err
		}
		stmt.WithClause = withClause
		stmt.Loc.Start = loc
		return stmt, nil
	case kwUPDATE:
		stmt, err := p.parseUpdateStmt()
		if err != nil {
			return nil, err
		}
		stmt.WithClause = withClause
		stmt.Loc.Start = loc
		return stmt, nil
	case kwDELETE:
		stmt, err := p.parseDeleteStmt()
		if err != nil {
			return nil, err
		}
		stmt.WithClause = withClause
		stmt.Loc.Start = loc
		return stmt, nil
	case kwMERGE:
		stmt, err := p.parseMergeStmt()
		if err != nil {
			return nil, err
		}
		stmt.WithClause = withClause
		stmt.Loc.Start = loc
		return stmt, nil
	}
	return nil, p.unexpectedToken()
}

// parseStmt dispatches to statement-specific parsers. It returns no
// statement and no error only where no statement begins.
func (p *Parser) parseStmt() (stmt nodes.StmtNode, err error) {
	// Only the statement Parse asks for is a batch's first; a statement
	// inside it, as an IF body, is not (control_flow.go).
	batchStart := p.batchStart
	p.batchStart = false
	topLevel := p.topLevel
	p.topLevel = false
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	// A statement parser that read words and found no statement after them,
	// as at a lone ALTER, gives up with neither; SQL Server refuses them (Msg
	// 102, measured).
	start := p.cur.Loc
	defer func() {
		if stmt == nil && err == nil && p.cur.Loc != start {
			err = p.syntaxErrorAtCur()
		}
	}()
	// Completion: when in collect mode, offer all top-level statement keywords,
	// or a procedure's name when the cursor is on one that begins a batch:
	// that is where a call by name stands (optSimpleExecute, TSql160.g:567).
	if p.collectMode() {
		if batchStart && p.isImpliedExecName() {
			p.addRuleCandidate("proc_ref")
			return nil, errCollecting
		}
		for _, t := range topLevelKeywords {
			p.addTokenCandidate(t)
		}
		return nil, errCollecting
	}
	p.checkCursor()
	// SQL Server reads such a statement elsewhere as a syntax error at the
	// word after its CREATE or ALTER (Msg 156, measured).
	if !topLevel && !p.completing && p.batchStatement() != "" {
		p.advance()
		return nil, p.syntaxErrorAtCur()
	}

	switch p.cur.Type {
	case kwSELECT:
		return p.parseOwnSelect(p.parseSelectStmt)
	case '(':
		// A parenthesized query expression is a statement of its own.
		return p.parseOwnSelect(p.parseQueryParenthesisStmt)
	case kwWITH:
		return p.parseWithStmt()
	case kwINSERT:
		// Check for INSERT BULK
		{
			next := p.peekNext()
			if next.Type == kwBULK {
				loc := p.pos()
				p.advance() // consume INSERT
				p.advance() // consume BULK
				stmt, err := p.parseInsertBulkStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
		}
		return p.parseInsertStmt()
	case kwUPDATE:
		// Could be UPDATE table... or UPDATE STATISTICS
		next := p.peekNext()
		if next.Type == kwSTATISTICS {
			loc := p.pos()
			p.advance() // consume UPDATE
			p.advance() // consume STATISTICS
			stmt, err := p.parseUpdateStatisticsStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		return p.parseUpdateStmt()
	case kwDELETE:
		return p.parseDeleteStmt()
	case kwMERGE:
		return p.parseMergeStmt()
	case kwCREATE:
		return p.parseCreateStmt()
	case kwALTER:
		return p.parseAlterStmt()
	case kwDROP:
		return p.parseDropOrSecurityStmt()
	case kwTRUNCATE:
		return p.parseTruncateStmt()
	case kwIF:
		return p.parseIfStmt()
	case kwWHILE:
		return p.parseWhileStmt()
	case kwBEGIN:
		return p.parseBeginStmt()
	case kwRETURN:
		return p.parseReturnStmt()
	case kwBREAK:
		return p.parseBreakStmt()
	case kwCONTINUE:
		return p.parseContinueStmt()
	case kwGOTO:
		return p.parseGotoStmt()
	case kwWAITFOR:
		return p.parseWaitForStmt()
	case kwDECLARE:
		// Check if this is DECLARE cursor_name CURSOR (named cursor declaration).
		// Named cursors use a plain identifier (not @variable) after DECLARE.
		next := p.peekNext()
		if next.Type != tokVARIABLE {
			return p.parseDeclareCursorStmt()
		}
		return p.parseDeclareStmt()
	case kwSET:
		return p.parseSetStmt()
	case kwCOMMIT:
		return p.parseCommitStmt()
	case kwROLLBACK:
		return p.parseRollbackStmt()
	case kwSAVE:
		return p.parseSaveTransStmt()
	case kwEXEC, kwEXECUTE:
		// Check for EXECUTE AS (context switching) vs EXEC proc;
		// execStart (TSql160.g:26214) is either word.
		if p.peekNext().Type == kwAS {
			return p.parseExecuteAsStmt()
		}
		return p.parseExecStmt()
	case kwGRANT:
		return p.parseGrantStmt()
	case kwREVOKE:
		return p.parseRevokeStmt()
	case kwDENY:
		return p.parseDenyStmt()
	case kwUSE:
		// Check for USE FEDERATION ... distinguished by its actual continuation
		// (ROOT WITH ... or identifier '(' ...); otherwise fall through to
		// parseUseStmt so switching to a database named FEDERATION works with
		// or without a semicolon before another statement.
		if p.peekNext().Type == kwFEDERATION {
			after := p.peekSecond()
			third := p.peekThird()
			isFed := (after.Type == kwROOT && third.Type == kwWITH) ||
				((after.Type == tokIDENT || isContextKeyword(after.Type)) && third.Type == '(')
			if isFed {
				loc := p.pos()
				p.advance() // consume USE
				p.advance() // consume FEDERATION
				stmt, err := p.parseUseFederationStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
		}
		return p.parseUseStmt()
	case kwPRINT:
		return p.parsePrintStmt()
	case kwRAISERROR:
		return p.parseRaiseErrorStmt()
	case kwTHROW:
		return p.parseThrowStmt()
	case kwOPEN:
		// Check for OPEN SYMMETRIC KEY / OPEN MASTER KEY vs OPEN cursor
		next := p.peekNext()
		if next.Type == kwSYMMETRIC {
			return p.parseOpenSymmetricKeyStmt()
		}
		if next.Type == kwMASTER {
			return p.parseOpenMasterKeyStmt()
		}
		return p.parseOpenCursorStmt()
	case kwFETCH:
		return p.parseFetchCursorStmt()
	case kwCLOSE:
		// Check for CLOSE SYMMETRIC KEY / CLOSE ALL SYMMETRIC KEYS / CLOSE MASTER KEY vs CLOSE cursor
		next := p.peekNext()
		if next.Type == kwMASTER {
			return p.parseCloseMasterKeyStmt()
		}
		if (next.Type == kwSYMMETRIC) ||
			next.Type == kwALL {
			return p.parseCloseSymmetricKeyStmt()
		}
		return p.parseCloseCursorStmt()
	case kwDEALLOCATE:
		return p.parseDeallocateCursorStmt()
	case tokGO:
		return p.parseGoStmt()
	case kwBULK:
		return p.parseBulkInsertStmt()
	case kwDBCC:
		return p.parseDbccStmt()
	case kwLINENO:
		return p.parseLinenoStmt()
	case kwBACKUP:
		// Check for BACKUP SERVICE MASTER KEY / BACKUP CERTIFICATE / BACKUP MASTER KEY vs BACKUP DATABASE/LOG
		next := p.peekNext()
		if next.Type == kwSERVICE {
			loc := p.pos()
			p.advance() // consume BACKUP
			p.advance() // consume SERVICE
			if err := p.keysExpectWords("MASTER", "KEY"); err != nil {
				return nil, err
			}
			stmt, err := p.parseBackupServiceMasterKeyStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if (next.Type == kwCERTIFICATE) ||
			(next.Type == kwMASTER) ||
			(next.Type == kwSYMMETRIC) {
			return p.parseBackupCertificateStmt()
		}
		return p.parseBackupStmt()
	case kwRESTORE:
		// Check for RESTORE MASTER KEY / RESTORE SYMMETRIC KEY / RESTORE SERVICE MASTER KEY
		next := p.peekNext()
		if next.Type == kwMASTER {
			return p.parseRestoreMasterKeyStmt()
		}
		if next.Type == kwSYMMETRIC {
			return p.parseRestoreSymmetricKeyStmt()
		}
		if next.Type == kwSERVICE {
			loc := p.pos()
			p.advance() // consume RESTORE
			p.advance() // consume SERVICE
			if err := p.keysExpectWords("MASTER", "KEY"); err != nil {
				return nil, err
			}
			stmt, err := p.parseRestoreServiceMasterKeyStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		return p.parseRestoreStmt()
	case kwCHECKPOINT:
		return p.parseCheckpointStmt()
	case kwRECONFIGURE:
		return p.parseReconfigureStmt()
	case kwSHUTDOWN:
		return p.parseShutdownStmt()
	case kwKILL:
		return p.parseKillStmt()
	case kwSETUSER:
		return p.parseSetuserStmt()
	case kwREADTEXT:
		return p.parseReadtextStmt()
	case kwWRITETEXT:
		return p.parseWritetextStmt()
	case kwUPDATETEXT:
		return p.parseUpdatetextStmt()
	case kwEND:
		// END CONVERSATION (service broker)
		next := p.peekNext()
		if next.Type == kwCONVERSATION {
			return p.parseEndConversationStmt()
		}
		// END without matching BEGIN — return nil to let caller handle
		return nil, p.lexerError()
	case kwREVERT:
		return p.parseRevertStmt()
	default:
		// Check for label: identifier followed by ':'
		if p.isIdentLike() {
			next := p.peekNext()
			// A label's colon touches its name: SQL Server reads `a: SELECT 1`
			// as a label and `a : SELECT 1` as the name `a` and a stray colon
			// (Msg 102, measured), so a separated colon is no label here and
			// the statement falls through to the error.
			if next.Type == ':' && next.Loc == p.cur.End {
				// Labels must be identifiers; reject reserved keywords here.
				if !p.isIdentLike() {
					return nil, p.syntaxErrorAtCur()
				}
				return p.parseLabelStmt()
			}
			// SEND ON CONVERSATION ... (service broker)
			if p.cur.Type == kwSEND {
				return p.parseSendStmt()
			}
			// RECEIVE (service broker)
			if p.cur.Type == kwRECEIVE {
				return p.parseReceiveStmt()
			}
			// END CONVERSATION (service broker) - must check next token
			if p.cur.Type == kwEND &&
				next.Type == kwCONVERSATION {
				return p.parseEndConversationStmt()
			}
			// GET CONVERSATION GROUP (service broker)
			if p.cur.Type == kwGET &&
				next.Type == kwCONVERSATION {
				return p.parseGetConversationGroupStmt()
			}
			// ENABLE TRIGGER
			if p.cur.Type == kwENABLE &&
				next.Type == kwTRIGGER {
				return p.parseEnableDisableTriggerStmt(true)
			}
			// DISABLE TRIGGER
			if p.cur.Type == kwDISABLE &&
				next.Type == kwTRIGGER {
				return p.parseEnableDisableTriggerStmt(false)
			}
			// MOVE CONVERSATION (service broker)
			if p.cur.Type == kwMOVE &&
				next.Type == kwCONVERSATION {
				return p.parseMoveConversationStmt()
			}
			// COPY INTO (Azure Synapse/Fabric bulk load)
			if p.cur.Type == kwCOPY &&
				next.Type == kwINTO {
				return p.parseCopyIntoStmt()
			}
			// RENAME OBJECT/DATABASE (Azure Synapse/PDW). SQL Server 2022
			// has no RENAME statement, and its grammar's bare
			// renameEntityStatement, `RENAME a TO a`, is Msg 156 there
			// (measured): only the documented Synapse forms are read, and a
			// RENAME without one of their two words falls through to the
			// procedure call SQL Server reads it as.
			if p.cur.Type == kwRENAME &&
				(next.Type == kwOBJECT || next.Type == kwDATABASE) {
				return p.parseRenameStmt()
			}
			// REVERT (security context)
			if p.cur.Type == kwREVERT {
				return p.parseRevertStmt()
			}
			// ADD SENSITIVITY CLASSIFICATION / ADD [COUNTER] SIGNATURE
			if p.cur.Type == kwADD {
				return p.parseAddStmt()
			}
		}
		// kwADD is handled here too
		if p.cur.Type == kwADD {
			return p.parseAddStmt()
		}
		// A procedure called by name without EXEC as the batch's first
		// statement (optSimpleExecute, TSql160.g:567). Everything else that
		// starts with a name is not a statement.
		if batchStart && p.isImpliedExecName() {
			return p.parseImpliedExecStmt()
		}
		return nil, nil
	}
}

// parseAddStmt dispatches ADD SENSITIVITY CLASSIFICATION and ADD [COUNTER] SIGNATURE.
func (p *Parser) parseAddStmt() (nodes.StmtNode, error) {
	loc := p.pos()
	p.advance() // consume ADD

	// ADD SENSITIVITY CLASSIFICATION: both words, as the grammar names them.
	if p.cur.Type == kwSENSITIVITY {
		p.advance() // consume SENSITIVITY
		if _, err := p.expect(kwCLASSIFICATION); err != nil {
			return nil, err
		}
		stmt, err := p.parseAddSensitivityClassificationStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	}

	// ADD [COUNTER] SIGNATURE
	isCounter := false
	if p.cur.Type == kwCOUNTER {
		isCounter = true
		p.advance() // consume COUNTER
	}
	if p.cur.Type == kwSIGNATURE {
		p.advance() // consume SIGNATURE
		stmt, err := p.parseSignatureStmt("ADD")
		if err != nil {
			return nil, err
		}
		stmt.IsCounter = isCounter
		stmt.Loc.Start = loc
		return stmt, nil
	}

	// ADD names one of its two statements, and bare ADD is Msg 102 (measured).
	return nil, p.syntaxErrorAtCur()
}

// parseCreateStmt dispatches CREATE to the appropriate sub-parser.
func (p *Parser) parseCreateStmt() (nodes.StmtNode, error) {
	loc := p.pos()
	p.advance() // consume CREATE

	// Completion: offer object type keywords after CREATE.
	if p.collectMode() {
		for _, kw := range []int{
			kwTABLE, kwINDEX, kwVIEW, kwPROCEDURE, kwFUNCTION, kwTRIGGER,
			kwDATABASE, kwSCHEMA, kwTYPE, kwUSER, kwLOGIN, kwROLE, kwSTATISTICS,
		} {
			p.addTokenCandidate(kw)
		}
		// Context-sensitive identifiers: SEQUENCE, SYNONYM
		p.addRuleCandidate("SEQUENCE")
		p.addRuleCandidate("SYNONYM")
		return nil, errCollecting
	}

	// OR ALTER
	orAlter := false
	if p.cur.Type == kwOR {
		next := p.peekNext()
		if next.Type == kwALTER {
			p.advance() // OR
			p.advance() // ALTER
			orAlter = true
			// createOrAlterStatements (TSql160.g:774) is CREATE OR ALTER
			// followed by FUNCTION, PROC/PROCEDURE, TRIGGER or VIEW only:
			// SQL Server refuses CREATE OR ALTER TABLE (measured, Msg 102).
			switch p.cur.Type {
			case kwFUNCTION, kwPROC, kwPROCEDURE, kwTRIGGER, kwVIEW:
			default:
				return nil, p.syntaxErrorAtCur()
			}
		}
	}

	// UNIQUE for CREATE UNIQUE INDEX
	unique := false
	if p.cur.Type == kwUNIQUE {
		unique = true
		p.advance()
	}

	switch p.cur.Type {
	case kwDEFAULT:
		p.advance() // consume DEFAULT
		stmt, err := p.parseCreateDefaultStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwRULE:
		p.advance() // consume RULE
		stmt, err := p.parseCreateRuleStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwTABLE:
		p.advance() // consume TABLE
		// Check if this is CREATE TABLE ... AS CLONE OF (Fabric) or CTAS (Synapse)
		// Save lexer state for potential lookahead detection
		savedLexerPos := p.lexer.pos
		savedCur := p.cur
		savedPrev := p.prev
		savedNextBuf := p.nextBuf
		savedHasNext := p.hasNext
		savedCollecting := p.collecting
		tableName, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}

		// Check for AS CLONE OF
		if p.cur.Type == kwAS {
			next := p.peekNext()
			if next.Type == kwCLONE {
				p.advance() // consume AS
				cloneStmt, err := p.parseCreateTableCloneStmt(tableName)
				if err != nil {
					return nil, err
				}
				cloneStmt.Loc.Start = loc
				return cloneStmt, nil
			}
		}

		// Check for CTAS (CREATE TABLE ... AS SELECT / WITH ... AS SELECT)
		// Patterns after table name:
		//   1. WITH (...) AS SELECT ...        (WITH is table options, not CTE)
		//   2. (col_list) WITH (...) AS SELECT ...
		//   3. AS SELECT ...                   (no WITH, no columns)
		// A column list and the WITH options go together, so the CTAS parser
		// refuses a column list with no WITH; see isCTAS.
		if p.isCTAS(tableName) {
			// Restore and re-parse as CTAS
			p.lexer.pos = savedLexerPos
			p.cur = savedCur
			p.prev = savedPrev
			p.nextBuf = savedNextBuf
			p.hasNext = savedHasNext
			p.collecting = savedCollecting
			ctasStmt, err := p.parseCreateTableAsSelectStmt()
			if err != nil {
				return nil, err
			}
			ctasStmt.Loc.Start = loc
			return ctasStmt, nil
		}

		// Not a clone or CTAS — restore lexer state and parse normally
		p.lexer.pos = savedLexerPos
		p.cur = savedCur
		p.prev = savedPrev
		p.nextBuf = savedNextBuf
		p.hasNext = savedHasNext
		p.collecting = savedCollecting
		stmt, err := p.parseCreateTableStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwINDEX, kwCLUSTERED, kwNONCLUSTERED, kwCOLUMNSTORE:
		stmt, err := p.parseCreateIndexStmt(unique)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwPRIMARY:
		// CREATE PRIMARY XML INDEX
		p.advance() // consume PRIMARY
		if p.cur.Type == kwXML {
			p.advance() // consume XML
			p.match(kwINDEX)
			stmt, err := p.parseCreateXmlIndexStmt(true)
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		return nil, nil
	case kwMATERIALIZED:
		// CREATE MATERIALIZED VIEW
		p.advance() // consume MATERIALIZED
		if p.cur.Type == kwVIEW {
			p.advance() // consume VIEW
			return nil, p.parseCreateMaterializedViewStmt()
		}
		return nil, nil
	case kwVIEW:
		p.advance() // consume VIEW
		stmt, err := p.parseCreateViewStmt(orAlter)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwPROCEDURE, kwPROC:
		p.advance() // consume PROCEDURE/PROC
		stmt, err := p.parseCreateProcedureStmt(orAlter)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwFUNCTION:
		p.advance() // consume FUNCTION
		stmt, err := p.parseCreateFunctionStmt(orAlter)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwCOLUMN:
		// CREATE COLUMN ENCRYPTION KEY / CREATE COLUMN MASTER KEY
		p.advance() // consume COLUMN
		stmt, err := p.parseSecurityKeyStmtColumn("CREATE")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwDATABASE:
		// Check for CREATE DATABASE AUDIT SPECIFICATION
		{
			next := p.peekNext()
			if next.Type == kwAUDIT {
				p.advance() // consume DATABASE
				p.advance() // consume AUDIT
				if _, err := p.expect(kwSPECIFICATION); err != nil {
					return nil, err
				}
				stmt, err := p.parseCreateDatabaseAuditSpecStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			// CREATE DATABASE ENCRYPTION KEY / CREATE DATABASE SCOPED CREDENTIAL
			if next.Str != "" && ((next.Type == kwENCRYPTION && p.peekSecond().Type == kwKEY) ||
				(next.Type == kwSCOPED && p.peekSecond().Type == kwCREDENTIAL)) {
				p.advance() // consume DATABASE
				stmt, err := p.parseSecurityKeyStmtDatabaseEncryption("CREATE")
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
		}
		p.advance() // consume DATABASE
		stmt, err := p.parseCreateDatabaseStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwTRIGGER:
		p.advance() // consume TRIGGER
		stmt, err := p.parseCreateTriggerStmt(orAlter)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwSCHEMA:
		p.advance() // consume SCHEMA
		stmt, err := p.parseCreateSchemaStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwTYPE:
		p.advance() // consume TYPE
		stmt, err := p.parseCreateTypeStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwUSER:
		p.advance() // consume USER
		stmt, err := p.parseSecurityUserStmt("CREATE")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwLOGIN:
		p.advance() // consume LOGIN
		stmt, err := p.parseSecurityLoginStmt("CREATE")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwROLE:
		p.advance() // consume ROLE
		stmt, err := p.parseSecurityRoleStmt("CREATE")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	default:
		if p.matchIdentCI("SEQUENCE") {
			stmt, err := p.parseCreateSequenceStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if p.matchIdentCI("SYNONYM") {
			stmt, err := p.parseCreateSynonymStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if p.matchIdentCI("ASSEMBLY") {
			stmt, err := p.parseCreateAssemblyStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if p.cur.Type == kwMASTER {
			stmt, err := p.parseSecurityKeyStmt("CREATE")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if p.isIdentLike() && (p.cur.Type == kwSYMMETRIC ||
			p.cur.Type == kwASYMMETRIC ||
			p.cur.Type == kwCERTIFICATE ||
			p.cur.Type == kwCREDENTIAL ||
			p.cur.Type == kwCRYPTOGRAPHIC) {
			stmt, err := p.parseSecurityKeyStmt("CREATE")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// Check for APPLICATION ROLE (context-sensitive keyword)
		if p.cur.Type == kwAPPLICATION {
			next := p.peekNext()
			if next.Type == kwROLE {
				p.advance() // consume APPLICATION
				stmt, err := p.parseSecurityApplicationRoleStmt("CREATE")
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
		}
		// CREATE STATISTICS name ON table (col, ...)
		if p.cur.Type == kwSTATISTICS {
			p.advance() // consume STATISTICS
			stmt, err := p.parseCreateStatisticsStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE PARTITION FUNCTION / PARTITION SCHEME
		if p.cur.Type == kwPARTITION {
			p.advance() // consume PARTITION
			if p.cur.Type == kwFUNCTION {
				p.advance() // consume FUNCTION
				stmt, err := p.parseCreatePartitionFunctionStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwSCHEME {
				p.advance() // consume SCHEME
				stmt, err := p.parseCreatePartitionSchemeStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// CREATE FULLTEXT INDEX / FULLTEXT CATALOG / FULLTEXT STOPLIST
		if p.cur.Type == kwFULLTEXT {
			p.advance() // consume FULLTEXT
			if p.cur.Type == kwINDEX {
				p.advance() // consume INDEX
				stmt, err := p.parseCreateFulltextIndexStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwCATALOG {
				p.advance() // consume CATALOG
				stmt, err := p.parseCreateFulltextCatalogStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwSTOPLIST {
				p.advance() // consume STOPLIST
				stmt, err := p.parseCreateFulltextStoplistStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, p.syntaxErrorAtCur()
		}
		// CREATE XML SCHEMA COLLECTION / CREATE XML INDEX
		if p.cur.Type == kwXML {
			p.advance() // consume XML
			if p.cur.Type == kwSCHEMA {
				p.advance() // consume SCHEMA
				if p.cur.Type == kwCOLLECTION {
					p.advance() // consume COLLECTION
					stmt, err := p.parseCreateXmlSchemaCollectionStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
			}
			if p.cur.Type == kwINDEX {
				p.advance() // consume INDEX
				stmt, err := p.parseCreateXmlIndexStmt(false)
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// CREATE SELECTIVE XML INDEX
		if p.cur.Type == kwSELECTIVE {
			p.advance() // consume SELECTIVE
			if p.cur.Type == kwXML {
				p.advance() // consume XML
				p.match(kwINDEX)
				stmt, err := p.parseCreateSelectiveXmlIndexStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// CREATE JSON INDEX
		if p.cur.Type == kwJSON {
			p.advance() // consume JSON
			p.match(kwINDEX)
			stmt, err := p.parseCreateJsonIndexStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE VECTOR INDEX
		if p.cur.Type == kwVECTOR {
			p.advance() // consume VECTOR
			p.match(kwINDEX)
			stmt, err := p.parseCreateVectorIndexStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE SPATIAL INDEX
		if p.cur.Type == kwSPATIAL {
			p.advance() // consume SPATIAL
			p.match(kwINDEX)
			stmt, err := p.parseCreateSpatialIndexStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE AGGREGATE
		if p.cur.Type == kwAGGREGATE {
			p.advance() // consume AGGREGATE
			stmt, err := p.parseCreateAggregateStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE SECURITY POLICY
		if p.cur.Type == kwSECURITY {
			p.advance() // consume SECURITY
			if p.cur.Type == kwPOLICY {
				p.advance() // consume POLICY
				stmt, err := p.parseCreateSecurityPolicyStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// CREATE SEARCH PROPERTY LIST
		if p.cur.Type == kwSEARCH {
			p.advance() // consume SEARCH
			if p.cur.Type == kwPROPERTY {
				p.advance() // consume PROPERTY
				if p.cur.Type == kwLIST {
					p.advance() // consume LIST
					stmt, err := p.parseCreateSearchPropertyListStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
			}
			return nil, p.syntaxErrorAtCur()
		}
		// CREATE MESSAGE TYPE (service broker)
		if p.cur.Type == kwMESSAGE {
			p.advance() // consume MESSAGE
			if p.cur.Type == kwTYPE {
				p.advance() // consume TYPE
				stmt, err := p.parseCreateMessageTypeStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// CREATE CONTRACT (service broker)
		if p.cur.Type == kwCONTRACT {
			p.advance() // consume CONTRACT
			stmt, err := p.parseCreateContractStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE QUEUE (service broker)
		if p.cur.Type == kwQUEUE {
			p.advance() // consume QUEUE
			stmt, err := p.parseCreateQueueStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE SERVICE (service broker)
		if p.cur.Type == kwSERVICE {
			p.advance() // consume SERVICE
			stmt, err := p.parseCreateServiceStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE ROUTE (service broker)
		if p.cur.Type == kwROUTE {
			p.advance() // consume ROUTE
			stmt, err := p.parseCreateRouteStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE ENDPOINT
		if p.cur.Type == kwENDPOINT {
			p.advance() // consume ENDPOINT
			stmt, err := p.parseCreateEndpointStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE REMOTE TABLE AS SELECT (CRTAS) / CREATE REMOTE SERVICE BINDING (service broker)
		if p.cur.Type == kwREMOTE {
			p.advance() // consume REMOTE
			if p.cur.Type == kwTABLE {
				// CREATE REMOTE TABLE ... AT (...) AS SELECT
				p.advance() // consume TABLE
				stmt, err := p.parseCreateRemoteTableAsSelectStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if _, err := p.expect(kwSERVICE); err != nil {
				return nil, err
			}
			if _, err := p.expect(kwBINDING); err != nil {
				return nil, err
			}
			stmt, err := p.parseCreateRemoteServiceBindingStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE SERVER AUDIT [SPECIFICATION] / CREATE SERVER ROLE
		if p.cur.Type == kwSERVER {
			p.advance() // consume SERVER
			if p.cur.Type == kwAUDIT {
				p.advance() // consume AUDIT
				if p.cur.Type == kwSPECIFICATION {
					p.advance() // consume SPECIFICATION
					stmt, err := p.parseCreateServerAuditSpecStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
				stmt, err := p.parseCreateServerAuditStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwROLE {
				p.advance() // consume ROLE
				stmt, err := p.parseCreateServerRoleStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// CREATE EVENT NOTIFICATION / EVENT SESSION
		if p.cur.Type == kwEVENT {
			p.advance() // consume EVENT
			if p.cur.Type == kwNOTIFICATION {
				p.advance() // consume NOTIFICATION
				stmt, err := p.parseCreateEventNotificationStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwSESSION {
				p.advance() // consume SESSION
				stmt, err := p.parseCreateEventSessionStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// CREATE EXTERNAL DATA SOURCE / EXTERNAL TABLE / EXTERNAL FILE FORMAT / EXTERNAL RESOURCE POOL
		if p.cur.Type == kwEXTERNAL {
			p.advance() // consume EXTERNAL
			if p.cur.Type == kwDATA {
				p.advance() // consume DATA
				if _, err := p.expect(kwSOURCE); err != nil {
					return nil, err
				}
				stmt, err := p.parseCreateExternalDataSourceStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwTABLE {
				p.advance() // consume TABLE
				externalStmt, err := p.parseCreateExternalTableStmt(loc)
				if err != nil {
					return nil, err
				}
				return externalStmt, nil
			}
			if p.cur.Type == kwFILE {
				p.advance() // consume FILE
				if _, err := p.expect(kwFORMAT); err != nil {
					return nil, err
				}
				stmt, err := p.parseCreateExternalFileFormatStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwRESOURCE {
				p.advance() // consume RESOURCE
				if _, err := p.expect(kwPOOL); err != nil {
					return nil, err
				}
				stmt, err := p.parseCreateExternalResourcePoolStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwLIBRARY {
				p.advance() // consume LIBRARY
				stmt, err := p.parseCreateExternalLibraryStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwLANGUAGE {
				p.advance() // consume LANGUAGE
				stmt, err := p.parseCreateExternalLanguageStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwMODEL {
				p.advance() // consume MODEL
				stmt, err := p.parseCreateExternalModelStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwSTREAM {
				p.advance() // consume STREAM
				stmt, err := p.parseCreateExternalStreamStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwSTREAMING {
				p.advance() // consume STREAMING
				if _, err := p.expect(kwJOB); err != nil {
					return nil, err
				}
				stmt, err := p.parseCreateExternalStreamingJobStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, p.syntaxErrorAtCur()
		}
		// CREATE AVAILABILITY GROUP: the GROUP is required.
		if p.cur.Type == kwAVAILABILITY {
			p.advance() // consume AVAILABILITY
			if _, err := p.expect(kwGROUP); err != nil {
				return nil, err
			}
			stmt, err := p.parseCreateAvailabilityGroupStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE BROKER PRIORITY (service broker)
		if p.cur.Type == kwBROKER {
			p.advance() // consume BROKER
			if _, err := p.expect(kwPRIORITY); err != nil {
				return nil, err
			}
			stmt, err := p.parseCreateBrokerPriorityStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE WORKLOAD GROUP / CREATE WORKLOAD CLASSIFIER
		if p.cur.Type == kwWORKLOAD {
			p.advance() // consume WORKLOAD
			if p.cur.Type == kwCLASSIFIER {
				p.advance() // consume CLASSIFIER
				stmt, err := p.parseCreateWorkloadClassifierStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if _, err := p.expect(kwGROUP); err != nil {
				return nil, err
			}
			stmt, err := p.parseCreateWorkloadGroupStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// CREATE RESOURCE POOL
		if p.cur.Type == kwRESOURCE {
			p.advance() // consume RESOURCE
			if p.cur.Type == kwPOOL {
				p.advance() // consume POOL
				stmt, err := p.parseCreateResourcePoolStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// CREATE FEDERATION
		if p.cur.Type == kwFEDERATION {
			p.advance() // consume FEDERATION
			stmt, err := p.parseCreateFederationStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// A CREATE with no object after it names nothing: bare CREATE is
		// Msg 102 (measured).
		return nil, p.syntaxErrorAtCur()
	}
}

// parseAlterStmt dispatches ALTER to the appropriate sub-parser.
func (p *Parser) parseAlterStmt() (nodes.StmtNode, error) {
	loc := p.pos()
	p.advance() // consume ALTER

	// Completion: offer object type keywords after ALTER.
	if p.collectMode() {
		for _, kw := range []int{
			kwTABLE, kwINDEX, kwVIEW, kwPROCEDURE, kwFUNCTION, kwTRIGGER,
			kwDATABASE, kwSCHEMA, kwUSER, kwLOGIN, kwROLE,
		} {
			p.addTokenCandidate(kw)
		}
		// Context-sensitive identifier: SEQUENCE
		p.addRuleCandidate("SEQUENCE")
		return nil, errCollecting
	}

	switch p.cur.Type {
	case kwTABLE:
		p.advance() // consume TABLE
		stmt, err := p.parseAlterTableStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwCOLUMN:
		// ALTER COLUMN ENCRYPTION KEY / ALTER COLUMN MASTER KEY
		p.advance() // consume COLUMN
		stmt, err := p.parseSecurityKeyStmtColumn("ALTER")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwDATABASE:
		// Check for ALTER DATABASE AUDIT SPECIFICATION
		{
			next := p.peekNext()
			if next.Type == kwAUDIT {
				p.advance() // consume DATABASE
				p.advance() // consume AUDIT
				if _, err := p.expect(kwSPECIFICATION); err != nil {
					return nil, err
				}
				stmt, err := p.parseAlterDatabaseAuditSpecStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			// ALTER DATABASE ENCRYPTION KEY / ALTER DATABASE SCOPED CREDENTIAL / ALTER DATABASE SCOPED CONFIGURATION
			if next.Type == kwSCOPED {
				// Peek further to distinguish SCOPED CREDENTIAL from SCOPED CONFIGURATION
				p.advance() // consume DATABASE
				p.advance() // consume SCOPED
				if p.cur.Type == kwCONFIGURATION {
					p.advance() // consume CONFIGURATION
					stmt, err := p.parseAlterDatabaseScopedConfigStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
				// Otherwise it's DATABASE SCOPED CREDENTIAL - reparse via existing handler
				// At this point we've consumed DATABASE SCOPED, and cur is CREDENTIAL or similar
				if p.matchIdentCI("CREDENTIAL") {
					return p.keysAlterDatabaseScopedCredential(loc)
				}
				return nil, nil
			}
			if next.Type == kwENCRYPTION && p.peekSecond().Type == kwKEY {
				p.advance() // consume DATABASE
				stmt, err := p.parseSecurityKeyStmtDatabaseEncryption("ALTER")
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
		}
		p.advance() // consume DATABASE
		stmt, err := p.parseAlterDatabaseStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwINDEX:
		p.advance() // consume INDEX
		stmt, err := p.parseAlterIndexStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwMATERIALIZED:
		// ALTER MATERIALIZED VIEW
		p.advance() // consume MATERIALIZED
		if p.cur.Type == kwVIEW {
			p.advance() // consume VIEW
			return nil, p.parseAlterMaterializedViewStmt()
		}
		return nil, nil
	case kwVIEW:
		p.advance() // consume VIEW
		stmt, err := p.parseCreateViewStmt(true /* orAlter */)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwPROCEDURE, kwPROC:
		p.advance() // consume PROCEDURE/PROC
		stmt, err := p.parseCreateProcedureStmt(true /* orAlter */)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwFUNCTION:
		p.advance() // consume FUNCTION
		stmt, err := p.parseCreateFunctionStmt(true /* orAlter */)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwTRIGGER:
		p.advance() // consume TRIGGER
		stmt, err := p.parseCreateTriggerStmt(true /* orAlter */)
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwSCHEMA:
		p.advance() // consume SCHEMA
		stmt, err := p.parseAlterSchemaStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwUSER:
		p.advance() // consume USER
		stmt, err := p.parseSecurityUserStmt("ALTER")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwLOGIN:
		p.advance() // consume LOGIN
		stmt, err := p.parseSecurityLoginStmt("ALTER")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwROLE:
		p.advance() // consume ROLE
		stmt, err := p.parseSecurityRoleStmt("ALTER")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	default:
		if p.matchIdentCI("SEQUENCE") {
			stmt, err := p.parseAlterSequenceStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if p.matchIdentCI("ASSEMBLY") {
			stmt, err := p.parseAlterAssemblyStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if p.isIdentLike() && (p.cur.Type == kwMASTER ||
			p.cur.Type == kwSYMMETRIC ||
			p.cur.Type == kwASYMMETRIC ||
			p.cur.Type == kwCERTIFICATE ||
			p.cur.Type == kwCREDENTIAL ||
			p.cur.Type == kwCRYPTOGRAPHIC) {
			stmt, err := p.parseSecurityKeyStmt("ALTER")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// Check for APPLICATION ROLE (context-sensitive keyword)
		if p.cur.Type == kwAPPLICATION {
			next := p.peekNext()
			if next.Type == kwROLE {
				p.advance() // consume APPLICATION
				stmt, err := p.parseSecurityApplicationRoleStmt("ALTER")
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
		}
		// ALTER PARTITION FUNCTION / PARTITION SCHEME
		if p.cur.Type == kwPARTITION {
			p.advance() // consume PARTITION
			if p.cur.Type == kwFUNCTION {
				p.advance() // consume FUNCTION
				stmt, err := p.parseAlterPartitionFunctionStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwSCHEME {
				p.advance() // consume SCHEME
				stmt, err := p.parseAlterPartitionSchemeStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// ALTER FULLTEXT INDEX / FULLTEXT CATALOG / FULLTEXT STOPLIST
		if p.cur.Type == kwFULLTEXT {
			p.advance() // consume FULLTEXT
			if p.cur.Type == kwINDEX {
				p.advance() // consume INDEX
				stmt, err := p.parseAlterFulltextIndexStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwCATALOG {
				p.advance() // consume CATALOG
				stmt, err := p.parseAlterFulltextCatalogStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwSTOPLIST {
				p.advance() // consume STOPLIST
				stmt, err := p.parseAlterFulltextStoplistStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, p.syntaxErrorAtCur()
		}
		// ALTER SECURITY POLICY
		if p.cur.Type == kwSECURITY {
			p.advance() // consume SECURITY
			if p.cur.Type == kwPOLICY {
				p.advance() // consume POLICY
				stmt, err := p.parseAlterSecurityPolicyStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// ALTER SEARCH PROPERTY LIST
		if p.cur.Type == kwSEARCH {
			p.advance() // consume SEARCH
			if p.cur.Type == kwPROPERTY {
				p.advance() // consume PROPERTY
				if p.cur.Type == kwLIST {
					p.advance() // consume LIST
					stmt, err := p.parseAlterSearchPropertyListStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
			}
			return nil, p.syntaxErrorAtCur()
		}
		// ALTER ENDPOINT
		if p.cur.Type == kwENDPOINT {
			p.advance() // consume ENDPOINT
			stmt, err := p.parseAlterEndpointStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER SERVER AUDIT [SPECIFICATION] / ALTER SERVER ROLE / ALTER SERVER CONFIGURATION
		if p.cur.Type == kwSERVER {
			next := p.peekNext()
			if next.Type == kwAUDIT {
				p.advance() // consume SERVER
				p.advance() // consume AUDIT
				if p.cur.Type == kwSPECIFICATION {
					p.advance() // consume SPECIFICATION
					stmt, err := p.parseAlterServerAuditSpecStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
				stmt, err := p.parseAlterServerAuditStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if next.Type == kwROLE {
				p.advance() // consume SERVER
				p.advance() // consume ROLE
				stmt, err := p.parseAlterServerRoleStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if next.Type == kwCONFIGURATION {
				p.advance() // consume SERVER
				p.advance() // consume CONFIGURATION
				stmt, err := p.parseAlterServerConfigurationStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
		}
		// ALTER DATABASE AUDIT SPECIFICATION (handled via kwDATABASE case)
		// ALTER AUTHORIZATION
		if p.cur.Type == kwAUTHORIZATION {
			p.advance() // consume AUTHORIZATION
			stmt, err := p.parseAlterAuthorizationStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER QUEUE (service broker)
		if p.cur.Type == kwQUEUE {
			p.advance() // consume QUEUE
			stmt, err := p.parseAlterQueueStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER SERVICE (service broker) / ALTER SERVICE MASTER KEY
		if p.cur.Type == kwSERVICE {
			next := p.peekNext()
			if next.Type == kwMASTER {
				// ALTER SERVICE MASTER KEY
				p.advance() // consume SERVICE
				if err := p.keysExpectWords("MASTER", "KEY"); err != nil {
					return nil, err
				}
				stmt, err := p.parseAlterServiceMasterKeyStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			p.advance() // consume SERVICE
			stmt, err := p.parseAlterServiceStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER ROUTE (service broker)
		if p.cur.Type == kwROUTE {
			p.advance() // consume ROUTE
			stmt, err := p.parseAlterRouteStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER REMOTE SERVICE BINDING (service broker)
		if p.cur.Type == kwREMOTE {
			p.advance() // consume REMOTE
			if _, err := p.expect(kwSERVICE); err != nil {
				return nil, err
			}
			if _, err := p.expect(kwBINDING); err != nil {
				return nil, err
			}
			stmt, err := p.parseAlterRemoteServiceBindingStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER BROKER PRIORITY (service broker)
		if p.cur.Type == kwBROKER {
			p.advance() // consume BROKER
			if _, err := p.expect(kwPRIORITY); err != nil {
				return nil, err
			}
			stmt, err := p.parseAlterBrokerPriorityStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER EVENT SESSION
		if p.cur.Type == kwEVENT {
			p.advance() // consume EVENT
			if p.cur.Type == kwSESSION {
				p.advance() // consume SESSION
				stmt, err := p.parseAlterEventSessionStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// ALTER MESSAGE TYPE (service broker)
		if p.cur.Type == kwMESSAGE {
			p.advance() // consume MESSAGE
			if _, err := p.expect(kwTYPE); err != nil {
				return nil, err
			}
			stmt, err := p.parseAlterMessageTypeStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER CONTRACT (service broker)
		if p.cur.Type == kwCONTRACT {
			p.advance() // consume CONTRACT
			stmt, err := p.parseAlterContractStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER XML SCHEMA COLLECTION
		if p.cur.Type == kwXML {
			p.advance() // consume XML
			if p.cur.Type == kwSCHEMA {
				p.advance() // consume SCHEMA
				if p.cur.Type == kwCOLLECTION {
					p.advance() // consume COLLECTION
					stmt, err := p.parseAlterXmlSchemaCollectionStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
			}
			return nil, nil
		}
		// ALTER EXTERNAL DATA SOURCE / ALTER EXTERNAL RESOURCE POOL
		if p.cur.Type == kwEXTERNAL {
			p.advance() // consume EXTERNAL
			if p.cur.Type == kwDATA {
				p.advance() // consume DATA
				if _, err := p.expect(kwSOURCE); err != nil {
					return nil, err
				}
				stmt, err := p.parseAlterExternalDataSourceStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwRESOURCE {
				p.advance() // consume RESOURCE
				if _, err := p.expect(kwPOOL); err != nil {
					return nil, err
				}
				stmt, err := p.parseAlterExternalResourcePoolStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwLIBRARY {
				p.advance() // consume LIBRARY
				stmt, err := p.parseAlterExternalLibraryStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwLANGUAGE {
				p.advance() // consume LANGUAGE
				stmt, err := p.parseAlterExternalLanguageStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwMODEL {
				p.advance() // consume MODEL
				stmt, err := p.parseAlterExternalModelStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, p.syntaxErrorAtCur()
		}
		// ALTER AVAILABILITY GROUP: the GROUP is required, and ALTER
		// AVAILABILITY a FAILOVER is Msg 102 (measured).
		if p.cur.Type == kwAVAILABILITY {
			p.advance() // consume AVAILABILITY
			if _, err := p.expect(kwGROUP); err != nil {
				return nil, err
			}
			stmt, err := p.parseAlterAvailabilityGroupStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER WORKLOAD GROUP / ALTER WORKLOAD CLASSIFIER
		if p.cur.Type == kwWORKLOAD {
			p.advance() // consume WORKLOAD
			if p.cur.Type == kwCLASSIFIER {
				p.advance() // consume CLASSIFIER
				stmt, err := p.parseAlterWorkloadClassifierStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if _, err := p.expect(kwGROUP); err != nil {
				return nil, err
			}
			stmt, err := p.parseAlterWorkloadGroupStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// ALTER RESOURCE POOL / ALTER RESOURCE GOVERNOR
		if p.cur.Type == kwRESOURCE {
			p.advance() // consume RESOURCE
			if p.cur.Type == kwPOOL {
				p.advance() // consume POOL
				stmt, err := p.parseAlterResourcePoolStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwGOVERNOR {
				p.advance() // consume GOVERNOR
				stmt, err := p.parseAlterResourceGovernorStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// ALTER FEDERATION
		if p.cur.Type == kwFEDERATION {
			p.advance() // consume FEDERATION
			stmt, err := p.parseAlterFederationStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		return nil, nil
	}
}

// parseDropOrSecurityStmt dispatches DROP to either parseDropStmt (for tables,
// views, etc.) or the security principal parsers (for USER, LOGIN, ROLE,
// APPLICATION ROLE).
func (p *Parser) parseDropOrSecurityStmt() (nodes.StmtNode, error) {
	loc := p.pos()
	next := p.peekNext()

	// Completion: after DROP, offer object type keywords.
	// We must advance past DROP to trigger checkCursor, but only return
	// candidates if we're now in collect mode. Otherwise fall through to
	// the normal dispatch which expects DROP not yet consumed — so we
	// only enter this block when we know the cursor is right after DROP.
	if p.completing && !p.collecting {
		// Speculatively advance to trigger checkCursor.
		savedLexerPos := p.lexer.pos
		savedCur := p.cur
		savedPrev := p.prev
		savedNextBuf := p.nextBuf
		savedHasNext := p.hasNext
		savedCollecting := p.collecting

		p.advance() // consume DROP — triggers checkCursor
		if p.collectMode() {
			for _, kw := range []int{
				kwTABLE, kwINDEX, kwVIEW, kwPROCEDURE, kwFUNCTION, kwTRIGGER,
				kwDATABASE, kwSCHEMA, kwTYPE, kwUSER, kwLOGIN, kwROLE,
				kwSTATISTICS, kwIF,
			} {
				p.addTokenCandidate(kw)
			}
			// Context-sensitive identifiers: SEQUENCE, SYNONYM
			p.addRuleCandidate("SEQUENCE")
			p.addRuleCandidate("SYNONYM")
			return nil, errCollecting
		}
		// Not collecting yet — restore state and let normal dispatch handle it.
		p.lexer.pos = savedLexerPos
		p.cur = savedCur
		p.prev = savedPrev
		p.nextBuf = savedNextBuf
		p.hasNext = savedHasNext
		p.collecting = savedCollecting
	}

	// Check for DROP DATABASE AUDIT SPECIFICATION — need to match DATABASE + AUDIT
	// We already have `next` pointing to the token after DROP.
	// For DATABASE AUDIT SPECIFICATION, we need to check if next is DATABASE and
	// the token after that is AUDIT. Since we can only peek one ahead, handle this
	// by falling through to parseDropStmt if it's just DROP DATABASE (no AUDIT).

	switch next.Type {
	case kwCOLUMN:
		// DROP COLUMN ENCRYPTION KEY / DROP COLUMN MASTER KEY
		p.advance() // consume DROP
		p.advance() // consume COLUMN
		stmt, err := p.parseSecurityKeyStmtColumn("DROP")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwAUDIT:
		// DROP AUDIT name (SQL Server 2022 accepts it; see parseDropAuditStmt)
		p.advance() // consume DROP
		p.advance() // consume AUDIT
		stmt, err := p.parseDropAuditStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwDATABASE:
		// Could be DROP DATABASE, DROP DATABASE AUDIT SPECIFICATION,
		// DROP DATABASE ENCRYPTION KEY, or DROP DATABASE SCOPED CREDENTIAL
		p.advance() // consume DROP
		p.advance() // consume DATABASE
		if p.cur.Type == kwAUDIT {
			p.advance() // consume AUDIT
			if _, err := p.expect(kwSPECIFICATION); err != nil {
				return nil, err
			}
			stmt, err := p.parseDropDatabaseAuditSpecStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP DATABASE ENCRYPTION KEY / DROP DATABASE SCOPED CREDENTIAL
		if (p.cur.Type == kwENCRYPTION && p.peekNext().Type == kwKEY) ||
			(p.cur.Type == kwSCOPED && p.peekNext().Type == kwCREDENTIAL) {
			stmt, err := p.parseSecurityKeyStmtDatabaseEncryption("DROP")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// Not AUDIT/ENCRYPTION/SCOPED — it's a regular DROP DATABASE. We already consumed DROP + DATABASE.
		// We need to call parseDropStmt logic but we've already consumed DROP + DATABASE.
		// Let's just handle it inline.
		dropStmt := &nodes.DropStmt{
			ObjectType: nodes.DropDatabase,
			Loc:        nodes.Loc{Start: loc, End: -1},
		}
		if p.cur.Type == kwIF {
			p.advance()
			if _, err := p.expect(kwEXISTS); err != nil {
				return nil, err
			}
			dropStmt.IfExists = true
		}
		// Completion: after DROP DATABASE [IF EXISTS] → database_ref
		if p.collectMode() {
			p.addRuleCandidate("database_ref")
			return nil, errCollecting
		}
		// DROP DATABASE names at least one database, and a comma promises
		// another; with neither, SQL Server answers "Incorrect syntax near the
		// end of the statement".
		var nameItems []nodes.Node
		for {
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			if ref == nil {
				return nil, p.syntaxErrorAtCur()
			}
			nameItems = append(nameItems, ref)
			if _, ok := p.match(','); !ok {
				break
			}
		}
		dropStmt.Names = &nodes.List{Items: nameItems}
		dropStmt.Loc.End = p.prevEnd()
		return dropStmt, nil
	case kwUSER:
		p.advance() // consume DROP
		p.advance() // consume USER
		stmt, err := p.parseSecurityUserStmt("DROP")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwLOGIN:
		p.advance() // consume DROP
		p.advance() // consume LOGIN
		stmt, err := p.parseSecurityLoginStmt("DROP")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwROLE:
		p.advance() // consume DROP
		p.advance() // consume ROLE
		stmt, err := p.parseSecurityRoleStmt("DROP")
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	case kwSTATISTICS:
		// DROP STATISTICS table.stats_name [, ...]
		p.advance() // consume DROP
		p.advance() // consume STATISTICS
		stmt, err := p.parseDropStatisticsStmt()
		if err != nil {
			return nil, err
		}
		stmt.Loc.Start = loc
		return stmt, nil
	default:
		// Check for DROP APPLICATION ROLE
		if next.Type == kwAPPLICATION {
			p.advance() // consume DROP
			p.advance() // consume APPLICATION
			stmt, err := p.parseSecurityApplicationRoleStmt("DROP")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP ENDPOINT
		if next.Type == kwENDPOINT {
			p.advance() // consume DROP
			p.advance() // consume ENDPOINT
			stmt, err := p.parseDropEndpointStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP SERVER AUDIT [SPECIFICATION] / DROP SERVER ROLE
		if next.Type == kwSERVER {
			p.advance() // consume DROP
			p.advance() // consume SERVER
			if p.cur.Type == kwAUDIT {
				p.advance() // consume AUDIT
				if p.cur.Type == kwSPECIFICATION {
					p.advance() // consume SPECIFICATION
					stmt, err := p.parseDropServerAuditSpecStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
				stmt, err := p.parseDropServerAuditStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwROLE {
				p.advance() // consume ROLE
				stmt, err := p.parseDropServerRoleStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// DROP SERVICE BROKER objects
		if next.Type == kwMESSAGE {
			p.advance() // consume DROP
			p.advance() // consume MESSAGE
			if _, err := p.expect(kwTYPE); err != nil {
				return nil, err
			}
			stmt, err := p.parseDropServiceBrokerStmt("MESSAGE TYPE")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if next.Type == kwCONTRACT {
			p.advance() // consume DROP
			p.advance() // consume CONTRACT
			stmt, err := p.parseDropServiceBrokerStmt("CONTRACT")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if next.Type == kwQUEUE {
			p.advance() // consume DROP
			p.advance() // consume QUEUE
			stmt, err := p.parseDropServiceBrokerStmt("QUEUE")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if next.Type == kwSERVICE {
			p.advance() // consume DROP
			p.advance() // consume SERVICE
			stmt, err := p.parseDropServiceBrokerStmt("SERVICE")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if next.Type == kwROUTE {
			p.advance() // consume DROP
			p.advance() // consume ROUTE
			stmt, err := p.parseDropServiceBrokerStmt("ROUTE")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if next.Type == kwREMOTE {
			p.advance() // consume DROP
			p.advance() // consume REMOTE
			if _, err := p.expect(kwSERVICE); err != nil {
				return nil, err
			}
			if _, err := p.expect(kwBINDING); err != nil {
				return nil, err
			}
			stmt, err := p.parseDropServiceBrokerStmt("REMOTE SERVICE BINDING")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		if next.Type == kwBROKER {
			p.advance() // consume DROP
			p.advance() // consume BROKER
			if _, err := p.expect(kwPRIORITY); err != nil {
				return nil, err
			}
			stmt, err := p.parseDropServiceBrokerStmt("BROKER PRIORITY")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP EXTERNAL DATA SOURCE / EXTERNAL TABLE / EXTERNAL FILE FORMAT
		if next.Type == kwEXTERNAL {
			p.advance() // consume DROP
			p.advance() // consume EXTERNAL
			stmt, err := p.parseDropExternalStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP AVAILABILITY GROUP: the GROUP is required, and DROP
		// AVAILABILITY a is Msg 102 (measured).
		if next.Type == kwAVAILABILITY {
			p.advance() // consume DROP
			p.advance() // consume AVAILABILITY
			if _, err := p.expect(kwGROUP); err != nil {
				return nil, err
			}
			stmt, err := p.parseDropAvailabilityGroupStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP EVENT NOTIFICATION / EVENT SESSION
		if next.Type == kwEVENT {
			p.advance() // consume DROP
			p.advance() // consume EVENT
			if p.cur.Type == kwNOTIFICATION {
				p.advance() // consume NOTIFICATION
				stmt, err := p.parseDropEventNotificationStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if p.cur.Type == kwSESSION {
				p.advance() // consume SESSION
				stmt, err := p.parseDropEventSessionStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// DROP CRYPTOGRAPHIC PROVIDER
		if next.Type == kwCRYPTOGRAPHIC {
			p.advance() // consume DROP
			stmt, err := p.parseSecurityKeyStmt("DROP")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP WORKLOAD GROUP / DROP WORKLOAD CLASSIFIER
		if next.Type == kwWORKLOAD {
			p.advance() // consume DROP
			p.advance() // consume WORKLOAD
			if p.cur.Type == kwCLASSIFIER {
				p.advance() // consume CLASSIFIER
				stmt, err := p.parseDropWorkloadClassifierStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			if _, err := p.expect(kwGROUP); err != nil {
				return nil, err
			}
			stmt, err := p.parseDropWorkloadGroupStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP RESOURCE POOL
		if next.Type == kwRESOURCE {
			p.advance() // consume DROP
			p.advance() // consume RESOURCE
			if p.cur.Type == kwPOOL {
				p.advance() // consume POOL
				stmt, err := p.parseDropResourcePoolStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// DROP SECURITY POLICY
		if next.Type == kwSECURITY {
			p.advance() // consume DROP
			p.advance() // consume SECURITY
			if p.cur.Type == kwPOLICY {
				p.advance() // consume POLICY
				stmt, err := p.parseDropSecurityPolicyStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// DROP SENSITIVITY CLASSIFICATION: both words, as the grammar names them.
		if next.Type == kwSENSITIVITY {
			p.advance() // consume DROP
			p.advance() // consume SENSITIVITY
			if _, err := p.expect(kwCLASSIFICATION); err != nil {
				return nil, err
			}
			stmt, err := p.parseDropSensitivityClassificationStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP [COUNTER] SIGNATURE
		if (next.Type == tokIDENT || (next.Type >= kwADD && next.Str != "")) &&
			(next.Type == kwSIGNATURE || next.Type == kwCOUNTER) {
			p.advance() // consume DROP
			isCounter := false
			if p.cur.Type == kwCOUNTER {
				isCounter = true
				p.advance() // consume COUNTER
			}
			if p.cur.Type == kwSIGNATURE {
				p.advance() // consume SIGNATURE
				stmt, err := p.parseSignatureStmt("DROP")
				if err != nil {
					return nil, err
				}
				stmt.IsCounter = isCounter
				stmt.Loc.Start = loc
				return stmt, nil
			}
			return nil, nil
		}
		// DROP FULLTEXT STOPLIST
		if next.Type == kwFULLTEXT {
			// Peek further: need to distinguish FULLTEXT STOPLIST from FULLTEXT INDEX/CATALOG
			// FULLTEXT INDEX/CATALOG are handled in parseDropStmt, but STOPLIST is a separate stmt type
			p.advance() // consume DROP
			p.advance() // consume FULLTEXT
			if p.cur.Type == kwSTOPLIST {
				p.advance() // consume STOPLIST
				stmt, err := p.parseDropFulltextStoplistStmt()
				if err != nil {
					return nil, err
				}
				stmt.Loc.Start = loc
				return stmt, nil
			}
			// Not STOPLIST — must be INDEX or CATALOG.
			return p.parseDropFulltextIndexOrCatalogStmt(loc)
		}
		// DROP AGGREGATE
		if next.Type == kwAGGREGATE {
			p.advance() // consume DROP
			p.advance() // consume AGGREGATE
			stmt, err := p.parseDropAggregateStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP SEARCH PROPERTY LIST
		if next.Type == kwSEARCH {
			p.advance() // consume DROP
			p.advance() // consume SEARCH
			if p.cur.Type == kwPROPERTY {
				p.advance() // consume PROPERTY
				if p.cur.Type == kwLIST {
					p.advance() // consume LIST
					stmt, err := p.parseDropSearchPropertyListStmt()
					if err != nil {
						return nil, err
					}
					stmt.Loc.Start = loc
					return stmt, nil
				}
			}
			return nil, p.syntaxErrorAtCur()
		}
		// DROP MASTER KEY
		if next.Type == kwMASTER {
			p.advance() // consume DROP
			stmt, err := p.parseSecurityKeyStmt("DROP")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP SYMMETRIC KEY
		if next.Type == kwSYMMETRIC {
			p.advance() // consume DROP
			stmt, err := p.parseSecurityKeyStmt("DROP")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP ASYMMETRIC KEY
		if next.Type == kwASYMMETRIC {
			p.advance() // consume DROP
			stmt, err := p.parseSecurityKeyStmt("DROP")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP CERTIFICATE
		if next.Type == kwCERTIFICATE {
			p.advance() // consume DROP
			stmt, err := p.parseSecurityKeyStmt("DROP")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP CREDENTIAL
		if next.Type == kwCREDENTIAL {
			p.advance() // consume DROP
			stmt, err := p.parseSecurityKeyStmt("DROP")
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		// DROP FEDERATION
		if next.Type == kwFEDERATION {
			p.advance() // consume DROP
			p.advance() // consume FEDERATION
			stmt, err := p.parseDropFederationStmt()
			if err != nil {
				return nil, err
			}
			stmt.Loc.Start = loc
			return stmt, nil
		}
		stmt, err := p.parseDropStmt()
		if err != nil {
			return nil, err
		}
		return stmt, nil
	}
}

// parseLabelStmt parses a label: statement.
func (p *Parser) parseLabelStmt() (*nodes.LabelStmt, error) {
	loc := p.pos()
	label := p.cur.Str
	p.advance() // consume identifier
	p.advance() // consume :
	return &nodes.LabelStmt{
		Label: label,
		Loc:   nodes.Loc{Start: loc, End: p.prevEnd()},
	}, nil
}

// advance consumes the current token and moves to the next one.
func (p *Parser) advance() Token {
	p.prev = p.cur
	if p.hasNext {
		p.cur = p.nextBuf
		p.hasNext = false
	} else {
		p.cur = p.lexer.NextToken()
	}
	if p.completing {
		p.checkCursor()
	}
	return p.prev
}

// peekNext returns the next token after cur without consuming it.
func (p *Parser) peekNext() Token {
	if !p.hasNext {
		p.nextBuf = p.lexer.NextToken()
		p.hasNext = true
	}
	return p.nextBuf
}

// peekSecond returns the token after the next one without consuming either.
func (p *Parser) peekSecond() Token {
	p.peekNext()
	pos, start, lexErr := p.lexer.pos, p.lexer.start, p.lexer.Err
	tok := p.lexer.NextToken()
	p.lexer.pos, p.lexer.start, p.lexer.Err = pos, start, lexErr
	return tok
}

// peekThird returns the third token after cur without consuming any.
func (p *Parser) peekThird() Token {
	p.peekNext()
	pos, start, lexErr := p.lexer.pos, p.lexer.start, p.lexer.Err
	p.lexer.NextToken()
	tok := p.lexer.NextToken()
	p.lexer.pos, p.lexer.start, p.lexer.Err = pos, start, lexErr
	return tok
}

// match checks if the current token type matches any of the given types.
// If it matches, the token is consumed and returned with ok=true.
func (p *Parser) match(types ...int) (Token, bool) {
	for _, t := range types {
		if p.cur.Type == t {
			return p.advance(), true
		}
	}
	return Token{}, false
}

// expect consumes the current token if it matches the expected type.
// Returns an error if the token does not match.
func (p *Parser) expect(tokenType int) (Token, error) {
	if p.cur.Type == tokenType {
		return p.advance(), nil
	}
	return Token{}, p.syntaxErrorAtCur()
}

// pos returns the byte position of the current token.
func (p *Parser) pos() int {
	return p.cur.Loc
}

// prevEnd returns the exclusive end offset of the previously consumed token.
func (p *Parser) prevEnd() int {
	return p.prev.End
}

// unexpectedToken returns a ParseError for the current token position.
func (p *Parser) unexpectedToken() error {
	return p.syntaxErrorAtCur()
}

// tokenText extracts the source text for a token. It uses the token's Str
// field if available, otherwise falls back to the single-character representation
// for operator tokens. Returns "" for EOF or unknown tokens.
func (p *Parser) tokenText(tok Token) string {
	if tok.Type == tokEOF {
		return ""
	}
	if tok.Str != "" {
		return tok.Str
	}
	// For single-char operator tokens (e.g. '+', '-', '*', '/', etc.)
	if tok.Type > 0 && tok.Type < 256 {
		return string(rune(tok.Type))
	}
	return ""
}

// lexerError wraps the lexer's error (p.lexer.Err) into a ParseError with
// position information from the current token.
func (p *Parser) lexerError() *ParseError {
	msg := "lexer error"
	if p.lexer.Err != nil {
		msg = p.lexer.Err.Error()
	}
	return &ParseError{
		Message:  msg,
		Position: p.cur.Loc,
		Source:   p.source,
	}
}

// syntaxErrorAtCur returns a ParseError with "at or near" context for the
// current token, or "at end of input" if the current token is EOF.
func (p *Parser) syntaxErrorAtCur() *ParseError {
	text := p.tokenText(p.cur)
	var msg string
	if text == "" {
		msg = "syntax error at end of input"
	} else {
		msg = fmt.Sprintf("syntax error at or near \"%s\"", text)
	}
	return &ParseError{
		Message:  msg,
		Position: p.cur.Loc,
		Source:   p.source,
	}
}

// newParseError creates a ParseError with Source automatically set from the parser.
func (p *Parser) newParseError(pos int, msg string) *ParseError {
	return &ParseError{
		Message:  msg,
		Position: pos,
		Source:   p.source,
	}
}

// newCodedParseError is newParseError for a refusal SQL Server's parser
// reports with a message number of its own.
func (p *Parser) newCodedParseError(pos, code int, msg string) *ParseError {
	e := p.newParseError(pos, msg)
	e.Code = code
	return e
}

// ParseError represents a parse error with position information.
type ParseError struct {
	Message  string
	Position int
	Source   string // original SQL input (for error context extraction)
	// Code is the number of SQL Server's message for a refusal its parser
	// gives a number of its own (Msg 195, 1033, ...); 0 for a plain syntax
	// error, which SQL Server reports as Msg 102 or 156.
	Code int
}

func (e *ParseError) Error() string {
	// If Source is set, generate a contextual error message.
	if e.Source != "" {
		if e.Position >= len(e.Source) {
			return "syntax error at end of input"
		}
		// Extract the token text at Position from Source.
		text := extractNearText(e.Source, e.Position)
		if text == "" {
			return "syntax error at end of input"
		}
		return fmt.Sprintf("syntax error at or near \"%s\"", text)
	}
	return e.Message
}

// extractNearText extracts a meaningful token near the given byte position in src.
// It returns the word or operator at that position, or "" if at end/whitespace-only.
func extractNearText(src string, pos int) string {
	if pos >= len(src) {
		return ""
	}
	// Skip any leading whitespace at pos.
	i := pos
	for i < len(src) && (src[i] == ' ' || src[i] == '\t' || src[i] == '\n' || src[i] == '\r') {
		i++
	}
	if i >= len(src) {
		return ""
	}
	// If it's a letter or underscore, read an identifier/keyword.
	if isIdentStart(src[i]) {
		j := i
		for j < len(src) && isIdentCont(src[j]) {
			j++
		}
		return src[i:j]
	}
	// For quoted strings, return the first few chars.
	if src[i] == '\'' {
		j := i + 1
		for j < len(src) && src[j] != '\'' {
			j++
		}
		if j < len(src) {
			j++ // include closing quote
		}
		return src[i:j]
	}
	// For operators and punctuation, return single char (or two-char operators).
	if i+1 < len(src) {
		two := src[i : i+2]
		if two == "<>" || two == "<=" || two == ">=" || two == "!=" {
			return two
		}
	}
	return string(src[i])
}

// Note: isIdentStart and isIdentCont are defined in lexer.go and reused here.
