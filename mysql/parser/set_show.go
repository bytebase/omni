package parser

import (
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// parseSetStmt parses a SET statement.
//
// Ref: option_value, option_type and lvalue_variable in MySQL 8.0.46 sql/sql_yacc.yy (lines
// 15910, 15918, 15995).
//
//	SET assignment [, assignment] ...
//	assignment: { [GLOBAL | SESSION | LOCAL | PERSIST | PERSIST_ONLY] name {= | :=} expr
//	    | @@[scope.]name {= | :=} expr
//	    | @user_var {= | :=} expr }
//	name: lvalue_ident [. ident] | DEFAULT . ident
//	SET NAMES {charset_name [COLLATE collation_name] | DEFAULT}
//	SET {CHARACTER SET | CHARSET} {charset_name | DEFAULT}
//
// Every assignment may write a scope, and a scope names the system variable after it, so
// `SET SESSION @a = 1` is a 1064. The unreserved words that start a form below are also
// variable names; see nextEndsVariableName.
func (p *Parser) parseSetStmt() (nodes.Node, error) {
	start := p.pos()
	p.advance() // consume SET

	// Completion: after SET, offer variable/scope candidates.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwGLOBAL)
		p.addTokenCandidate(kwSESSION)
		p.addTokenCandidate(kwCHARACTER)
		p.addRuleCandidate("variable")
		return nil, &ParseError{Message: "collecting"}
	}

	stmt := &nodes.SetStmt{Loc: nodes.Loc{Start: start}}

	// Whether the first word names a variable, whichever form it could start.
	named := p.nextEndsVariableName()

	// Check for SET DEFAULT ROLE
	if p.cur.Type == kwDEFAULT && !named {
		p.advance() // consume DEFAULT
		if p.cur.Type == kwROLE {
			p.advance() // consume ROLE
			return p.parseSetDefaultRoleStmt(start)
		}
		return nil, &ParseError{Message: "expected ROLE after SET DEFAULT", Position: p.cur.Loc}
	}

	// Check for SET ROLE
	if p.cur.Type == kwROLE && !named {
		p.advance() // consume ROLE
		return p.parseSetRoleStmt(start)
	}

	// Check for SET PASSWORD
	if p.cur.Type == kwPASSWORD && !named {
		return p.parseSetPasswordStmt(start)
	}

	// Check for SET RESOURCE GROUP
	if p.cur.Type == kwRESOURCE && !named {
		return p.parseSetResourceGroupStmt(start)
	}

	// The scope the first assignment writes, or SET TRANSACTION's.
	assignStart := p.pos()
	scope := ""
	if !named {
		scope = p.parseSetScope()
	}

	// Completion: after SET GLOBAL/SESSION, offer variable candidates.
	if scope != "" {
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("variable")
			return nil, &ParseError{Message: "collecting"}
		}
	}

	// SET [option_type] TRANSACTION ... option_type holds every scope read above
	// (sql_yacc.yy:15918). TRANSACTION is also a name when `=`, `:=` or `.` follows.
	if p.cur.Type == kwTRANSACTION && !p.nextEndsVariableName() {
		return p.parseSetTransactionStmt(start, scope)
	}

	stmt.Scope = scope

	// Parse assignment list. Each assignment writes its own scope.
	for {
		if err := p.parseSetItem(stmt, assignStart, scope); err != nil {
			return nil, err
		}

		if p.cur.Type != ',' {
			break
		}
		p.advance() // consume ','

		// Completion: where an assignment starts, offer its scope words and variables.
		p.checkCursor()
		if p.collectMode() {
			p.addTokenCandidate(kwGLOBAL)
			p.addTokenCandidate(kwSESSION)
			p.addRuleCandidate("variable")
			return nil, &ParseError{Message: "collecting"}
		}
		assignStart = p.pos()
		scope = ""
		if !p.nextEndsVariableName() {
			scope = p.parseSetScope()
		}
		if scope != "" {
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate("variable")
				return nil, &ParseError{Message: "collecting"}
			}
		}
	}

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseSetPasswordStmt parses a SET PASSWORD statement.
// SET has already been consumed; p.cur is PASSWORD.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/set-password.html
//
//	SET PASSWORD [FOR user] auth_option
//	    [REPLACE 'current_auth_string']
//	    [RETAIN CURRENT PASSWORD]
//
//	auth_option: {
//	    = 'auth_string'
//	  | TO RANDOM
//	}
func (p *Parser) parseSetPasswordStmt(start int) (*nodes.SetPasswordStmt, error) {
	p.advance() // consume PASSWORD

	stmt := &nodes.SetPasswordStmt{
		Loc: nodes.Loc{Start: start},
	}

	// Optional FOR user[@host]
	if p.cur.Type == kwFOR {
		p.advance() // consume FOR
		user, err := p.parseUserSpec()
		if err != nil {
			return nil, err
		}
		stmt.User = user
	}

	// auth_option: = 'auth_string' | TO RANDOM
	if p.cur.Type == kwTO {
		p.advance() // consume TO
		if _, err := p.expect(kwRANDOM); err != nil {
			return nil, err
		}
		stmt.ToRandom = true
	} else {
		// The = or := is required here: PASSWORD equal, and a bare string is a 1064
		// (measured).
		if err := p.expectEqual(); err != nil {
			return nil, err
		}

		// Password value: either a string literal or PASSWORD('string')
		if p.cur.Type == kwPASSWORD {
			// PASSWORD('auth_string') form
			p.advance() // consume PASSWORD
			p.match('(')
			if p.cur.Type == tokSCONST {
				stmt.Password = "PASSWORD(" + p.cur.Str + ")"
				p.advance()
			}
			p.match(')')
		} else if p.cur.Type == tokSCONST {
			stmt.Password = p.cur.Str
			p.advance()
		} else {
			return nil, &ParseError{Message: "expected password string", Position: p.cur.Loc}
		}
	}

	// [REPLACE 'current_auth_string']
	if p.cur.Type == kwREPLACE {
		p.advance()
		if p.cur.Type != tokSCONST {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Replace = p.cur.Str
		p.advance()
	}

	// [RETAIN CURRENT PASSWORD]
	if p.cur.Type == kwRETAIN {
		p.advance() // consume RETAIN
		if _, err := p.expect(kwCURRENT); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwPASSWORD); err != nil {
			return nil, err
		}
		stmt.RetainCurrentPassword = true
	}

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseSetItem reads one assignment of the list into stmt, after its scope. NAMES and the
// charset forms are assignments, so they may sit anywhere in the list, and a written scope
// takes a name and nothing else, so `SET GLOBAL NAMES utf8` is a 1064.
func (p *Parser) parseSetItem(stmt *nodes.SetStmt, start int, scope string) error {
	if scope == "" {
		switch {
		// `=` after NAMES is left to parseSetVariableAssignment, which refuses it.
		case p.cur.Type == kwNAMES && p.peekNext().Type != '=' && p.peekNext().Type != tokAssign:
			return p.parseSetNames(stmt)
		case p.cur.Type == kwCHARSET && p.peekNext().Type != '=' && p.peekNext().Type != tokAssign,
			(p.cur.Type == kwCHARACTER || p.cur.Type == kwCHAR) && p.peekNext().Type == kwSET:
			return p.parseSetCharset(stmt)
		}
	}
	asgn, err := p.parseSetVariableAssignment(start, scope)
	if err != nil {
		return err
	}
	stmt.Assignments = append(stmt.Assignments, asgn)
	return nil
}

// parseSetNames reads NAMES {charset_name [COLLATE collation_name] | DEFAULT} as one assignment for the charset and one for the
// collation. p.cur is NAMES.
func (p *Parser) parseSetNames(stmt *nodes.SetStmt) error {
	p.advance() // consume NAMES

	// Completion: after SET NAMES, offer charset candidates.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("charset")
		return &ParseError{Message: "collecting"}
	}

	if p.cur.Type == kwDEFAULT {
		tok := p.advance()
		appendSetWord(stmt, "NAMES", "DEFAULT", tok.Loc, p.prev.End)
		return nil
	}
	charset, loc, err := p.parseSetCharsetName()
	if err != nil {
		return err
	}
	appendSetWord(stmt, "NAMES", charset, loc, p.prev.End)

	if _, ok := p.match(kwCOLLATE); !ok {
		return nil
	}
	collPos := p.pos()
	collation, loc, err := p.parseSetCharsetName()
	if err != nil {
		return err
	}
	p.checkCollation(collation, collPos)
	appendSetWord(stmt, "COLLATE", collation, loc, p.prev.End)
	return nil
}

// parseSetCharset reads {CHARACTER SET | CHAR SET | CHARSET} {charset_name | DEFAULT}. p.cur is
// its first word, and the caller has seen that CHARACTER and CHAR have their SET.
func (p *Parser) parseSetCharset(stmt *nodes.SetStmt) error {
	if p.cur.Type != kwCHARSET {
		p.advance() // consume CHARACTER or CHAR
	}
	p.advance() // consume SET or CHARSET

	// Completion: after SET CHARACTER SET, offer charset candidates.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("charset")
		return &ParseError{Message: "collecting"}
	}

	if p.cur.Type == kwDEFAULT {
		tok := p.advance()
		appendSetWord(stmt, "CHARACTER SET", "DEFAULT", tok.Loc, p.prev.End)
		return nil
	}
	charset, loc, err := p.parseSetCharsetName()
	if err != nil {
		return err
	}
	appendSetWord(stmt, "CHARACTER SET", charset, loc, p.prev.End)
	return nil
}

// parseSetCharsetName reads a charset or collation name: a string, a name, or BINARY. The
// lexer hands a user variable over as an identifier, and `SET NAMES @a` is a 1064.
func (p *Parser) parseSetCharsetName() (string, int, error) {
	if p.cur.Type == kwBINARY {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.isVariableRef() {
		return "", 0, p.syntaxErrorAtCur()
	}
	return p.parseIdentOrText()
}

// appendSetWord adds the assignment a NAMES or charset word stands for.
func appendSetWord(stmt *nodes.SetStmt, column, value string, start, end int) {
	loc := nodes.Loc{Start: start, End: end}
	stmt.Assignments = append(stmt.Assignments, &nodes.Assignment{
		Loc:         loc,
		Column:      &nodes.ColumnRef{Loc: loc, Column: column},
		Value:       &nodes.StringLit{Loc: loc, Value: value},
		CharsetForm: true,
	})
}

// parseSetValue reads the value of an assignment to col. A name and @@name take
// set_expr_or_default: ON, ALL, BINARY, ROW, SYSTEM, DEFAULT or an expression. ON is a true, as
// the review walk reads it, and the other words are the value as text. @name takes an
// expression alone, so `SET @a = ON` and `SET @a = DEFAULT` are 1064s.
//
// ALL, BINARY, ROW and SYSTEM are the value only where the assignment ends, because `SET a =
// BINARY 'x'` is an expression. ON and a bare DEFAULT are the value and nothing more, so `SET a
// = ON + 1` and `SET a = DEFAULT + 1` are 1064s, where parseExpr would go on to read the sum.
// DEFAULT(b) is an expression.
func (p *Parser) parseSetValue(col *nodes.ColumnRef) (nodes.ExprNode, error) {
	next := p.peekNext().Type
	bareDefault := p.cur.Type == kwDEFAULT && next != '('
	if strings.HasPrefix(col.Column, "@") && !strings.HasPrefix(col.Column, "@@") {
		if bareDefault {
			return nil, p.syntaxErrorAtCur()
		}
	} else {
		ends := next == ',' || next == ';' || next == tokEOF
		switch {
		case p.cur.Type == kwON:
			tok := p.advance()
			return &nodes.BoolLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: true}, nil
		case (p.cur.Type == kwALL || p.cur.Type == kwBINARY || p.cur.Type == kwROW || p.cur.Type == kwSYSTEM) && ends:
			tok := p.advance()
			return &nodes.StringLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: strings.ToUpper(tok.Str)}, nil
		case bareDefault:
			return p.parseDefaultExpr()
		}
	}
	// An expr holds no bare DEFAULT, so `SET a = (DEFAULT)` and `SET a = 1 + DEFAULT` are 1064s.
	outer := p.noBareDefault
	p.noBareDefault = true
	val, err := p.parseExpr()
	p.noBareDefault = outer
	if err != nil {
		return nil, err
	}
	if val == nil {
		return nil, p.syntaxErrorAtCur()
	}
	return val, nil
}

// nextEndsVariableName reports whether the word at p.cur is a variable's name rather than
// the keyword of a SET form. ROLE, RESOURCE, CHARSET and TRANSACTION are unreserved
// (lvalue_ident), so `=` or `:=` after one ends a name; NAMES and PASSWORD have forms of
// their own that take `=`. A word directly before a dot and a name already arrives as an
// identifier; see beforeDotName.
//
// A next token at or past the completion cursor is text the user has not reached, so
// `SET TRANSACTION <cursor> = 1` still offers what follows the keyword.
func (p *Parser) nextEndsVariableName() bool {
	next := p.peekNext()
	if p.completing && next.Loc >= p.cursorOff {
		return false
	}
	switch p.cur.Type {
	case kwROLE, kwRESOURCE, kwCHARSET, kwTRANSACTION:
		if next.Type == '=' || next.Type == tokAssign {
			return true
		}
	}
	return (next.Type == '.' && (isLvalueKeyword(p.cur.Type) || p.cur.Type == kwDEFAULT))
}

// parseSetScope consumes the scope word at p.cur, if there is one.
func (p *Parser) parseSetScope() string {
	scope := ""
	switch p.cur.Type {
	case kwGLOBAL:
		scope = "GLOBAL"
	case kwSESSION:
		scope = "SESSION"
	case kwLOCAL:
		scope = "LOCAL"
	case kwPERSIST:
		scope = "PERSIST"
	case kwPERSIST_ONLY:
		scope = "PERSIST_ONLY"
	default:
		return ""
	}
	p.advance()
	return scope
}

// parseSetVariableAssignment parses one assignment of a SET statement, after the scope it
// wrote, if any. start is where the assignment began.
func (p *Parser) parseSetVariableAssignment(start int, scope string) (*nodes.Assignment, error) {
	var col *nodes.ColumnRef
	sysvar := "" // the system variable a stored program's SET names

	if p.isVariableRef() {
		// A scope names the system variable after it, never a variable reference.
		if scope != "" {
			return nil, p.syntaxErrorAtCur()
		}
		// @@ takes a scope word only before a dot.
		atScope := false
		if p.cur.Type == tokAt2 {
			switch p.peekNext().Type {
			case kwGLOBAL, kwSESSION, kwLOCAL, kwPERSIST, kwPERSIST_ONLY:
				atScope = true
			}
		}
		vref, err := p.parseVariableRef()
		if err != nil {
			return nil, err
		}
		if atScope && vref.Scope == "" {
			return nil, &ParseError{Message: "unexpected scope", Position: vref.Loc.Start}
		}
		prefix := "@"
		if vref.System {
			prefix = "@@"
			if vref.Scope != "" {
				prefix = "@@" + vref.Scope + "."
			}
			if p.spChecks() {
				sysvar = vref.Name
			}
		}
		col = &nodes.ColumnRef{
			Loc:    vref.Loc,
			Column: prefix + vref.Name,
		}
	} else if (p.cur.Type == kwNEW || p.cur.Type == kwOLD) && p.peekNext().Type == '.' {
		// Trigger-only assignment form: SET NEW.col = val / SET OLD.col = val.
		colStart := p.pos()
		qual := strings.ToUpper(p.advance().Str)
		p.advance() // consume '.'
		if err := p.refuseTriggerRowWrite(qual, colStart); err != nil {
			return nil, err
		}
		colName, _, err := p.parseLvalueIdent()
		if err != nil {
			return nil, err
		}
		col = &nodes.ColumnRef{
			Loc:    nodes.Loc{Start: colStart, End: p.prev.End},
			Table:  qual,
			Column: colName,
		}
	} else {
		colStart, nameTok := p.pos(), p.cur
		var name string
		// lvalue_variable. A word the lexer reads as an identifier needs no category.
		switch {
		case p.cur.Type == kwDEFAULT && p.peekNext().Type == '.':
			name = p.advance().Str
		// NAMES has a form of its own that takes `=`, so a later `NAMES = 1` with no scope
		// is a 1064.
		case scope == "" && p.cur.Type == kwNAMES:
			return nil, p.syntaxErrorAtCur()
		default:
			var err error
			name, _, err = p.parseLvalueIdent()
			if err != nil {
				return nil, err
			}
		}
		col = &nodes.ColumnRef{
			Loc:    nodes.Loc{Start: colStart},
			Column: name,
		}
		// The part after the dot is an ident, which no user variable is.
		if p.cur.Type == '.' {
			p.advance()
			if p.isVariableRef() {
				return nil, p.syntaxErrorAtCur()
			}
			name2, _, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			col.Table = name
			col.Column = name2
		}
		col.Loc.End = p.prev.End

		// A bare name is the program's variable when it declares one in reach, and a system
		// variable otherwise, even in a list after SET GLOBAL a = 1. After a scope, a name the
		// program declares is a 1064, though it be a system variable's too.
		// Ref: PT_set_variable and PT_set_scoped_system_variable in MySQL 8.0
		// sql/parse_tree_nodes.cc.
		if p.spChecks() && scope != "" && col.Table == "" && p.routine.sp.declaresVar(name) {
			return nil, p.syntaxErrorAtTok(nameTok)
		}
		if p.spChecks() && (scope != "" || col.Table != "" || !p.routine.sp.findVar(name)) {
			sysvar = name
			if col.Table != "" {
				sysvar += "." + col.Column
			}
		}
	}

	// equal: `=` or `:=`.
	if p.cur.Type == tokAssign {
		p.advance()
	} else if _, err := p.expect('='); err != nil {
		return nil, err
	}

	val, err := p.parseSetValue(col)
	if err != nil {
		return nil, err
	}

	return &nodes.Assignment{
		Loc:            nodes.Loc{Start: start, End: p.prev.End},
		Scope:          scope,
		Column:         col,
		Value:          val,
		SystemVariable: sysvar,
	}, nil
}

// parseSetAssignment parses a single var = expr of INSTALL COMPONENT ... SET.
func (p *Parser) parseSetAssignment() (*nodes.Assignment, error) {
	start := p.pos()

	var col *nodes.ColumnRef

	// Handle @var and @@var references
	if p.isVariableRef() {
		vref, err := p.parseVariableRef()
		if err != nil {
			return nil, err
		}
		// Convert VariableRef to ColumnRef for the assignment
		prefix := "@"
		if vref.System {
			prefix = "@@"
			if vref.Scope != "" {
				prefix = "@@" + vref.Scope + "."
			}
		}
		col = &nodes.ColumnRef{
			Loc:    vref.Loc,
			Column: prefix + vref.Name,
		}
	} else if p.cur.Type == kwNEW || p.cur.Type == kwOLD {
		// Trigger-only assignment form: SET NEW.col = val / SET OLD.col = val.
		// NEW/OLD are reserved keywords that parseLvalueIdent rejects, so we
		// special-case them here as qualifier tokens.
		colStart := p.pos()
		qualTok := p.advance()
		qual := strings.ToUpper(qualTok.Str)
		if _, err := p.expect('.'); err != nil {
			return nil, err
		}
		if err := p.refuseTriggerRowWrite(qual, colStart); err != nil {
			return nil, err
		}
		colName, _, err := p.parseLvalueIdent()
		if err != nil {
			return nil, err
		}
		col = &nodes.ColumnRef{
			Loc:    nodes.Loc{Start: colStart, End: p.prev.End},
			Table:  qual,
			Column: colName,
		}
	} else {
		// SET variable names use lvalue_ident context: excludes ambiguous_4
		// keywords (GLOBAL, SESSION, LOCAL) which are scope modifiers, not variables.
		colStart := p.pos()
		name, _, err := p.parseLvalueIdent()
		if err != nil {
			return nil, err
		}
		col = &nodes.ColumnRef{
			Loc:    nodes.Loc{Start: colStart},
			Column: name,
		}
		// Support dot-qualified variable names: schema.var
		if p.cur.Type == '.' {
			p.advance()
			name2, _, err := p.parseLvalueIdent()
			if err != nil {
				return nil, err
			}
			col.Table = name
			col.Column = name2
		}
		col.Loc.End = p.prev.End
	}

	// Expect '=' or ':='
	if p.cur.Type == tokAssign {
		p.advance()
	} else if _, err := p.expect('='); err != nil {
		return nil, err
	}

	// install_set_rvalue: an expr or ON.
	if p.cur.Type == kwON {
		tok := p.advance()
		return &nodes.Assignment{
			Loc:    nodes.Loc{Start: start, End: p.prev.End},
			Column: col,
			Value:  &nodes.BoolLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: true},
		}, nil
	}

	// Parse value expression
	val, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if val == nil {
		return nil, p.syntaxErrorAtCur()
	}

	return &nodes.Assignment{
		Loc:    nodes.Loc{Start: start, End: p.prev.End},
		Column: col,
		Value:  val,
	}, nil
}

// parseShowStmt parses a SHOW statement.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/show.html
func (p *Parser) parseShowStmt() (*nodes.ShowStmt, error) {
	start := p.pos()
	p.advance() // consume SHOW

	// Completion: after SHOW, offer keyword candidates.
	p.checkCursor()
	if p.collectMode() {
		for _, t := range []int{
			kwTABLES, kwCOLUMNS, kwINDEX, kwDATABASES,
			kwCREATE, kwSTATUS, kwVARIABLES, kwPROCESSLIST,
			kwWARNINGS, kwERRORS, kwENGINE, kwENGINES,
			kwGLOBAL, kwSESSION, kwFULL, kwBINARY,
		} {
			p.addTokenCandidate(t)
		}
		return nil, &ParseError{Message: "collecting"}
	}

	stmt := &nodes.ShowStmt{Loc: nodes.Loc{Start: start}}

	// SHOW COUNT(*) {ERRORS | WARNINGS}. The parens are part of the
	// production (sql_yacc.yy: SHOW COUNT_SYM '(' '*' ')' WARNINGS_SYM), so
	// neither they nor the target word is optional.
	if p.cur.Type == kwCOUNT {
		p.advance() // consume COUNT
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		if _, err := p.expect('*'); err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		switch p.cur.Type {
		case kwERRORS:
			stmt.Type = "COUNT ERRORS"
		case kwWARNINGS:
			stmt.Type = "COUNT WARNINGS"
		default:
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		stmt.Loc.End = p.prev.End
		return stmt, nil
	}

	switch p.cur.Type {
	case kwDATABASES:
		stmt.Type = "DATABASES"
		p.advance()
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwTABLES:
		stmt.Type = "TABLES"
		p.advance()
		// Optional FROM|IN db
		if p.matchFromOrIn() {
			// Completion: after SHOW TABLES FROM, offer database_ref.
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate("database_ref")
				return nil, &ParseError{Message: "collecting"}
			}
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		}
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwFULL:
		p.advance() // consume FULL
		if p.cur.Type == kwCOLUMNS || p.cur.Type == kwFIELDS {
			stmt.Type = "FULL COLUMNS"
			p.advance()
			// FROM|IN tbl
			if _, err := p.expectFromOrIn(); err != nil {
				return nil, err
			}
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
			// Optional FROM|IN db
			if p.matchFromOrIn() {
				dbRef, err := p.parseTableRef()
				if err != nil {
					return nil, err
				}
				// Merge: set schema on From
				stmt.From.Schema = dbRef.Name
			}
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else if p.cur.Type == kwTABLES {
			stmt.Type = "FULL TABLES"
			p.advance()
			// Optional FROM|IN db
			if p.matchFromOrIn() {
				ref, err := p.parseTableRef()
				if err != nil {
					return nil, err
				}
				stmt.From = ref
			}
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else if p.cur.Type == kwPROCESSLIST {
			stmt.Type = "FULL PROCESSLIST"
			p.advance()
		} else if p.cur.Type == kwTRIGGERS {
			// SHOW opt_full TRIGGERS_SYM opt_db opt_wild_or_where
			// (sql_yacc.yy:13594).
			stmt.Type = "FULL TRIGGERS"
			p.advance()
			if err := p.parseShowFromLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else {
			return nil, p.syntaxErrorAtCur()
		}

	case kwCOLUMNS, kwFIELDS:
		stmt.Type = "COLUMNS"
		p.advance()
		// FROM|IN tbl
		if _, err := p.expectFromOrIn(); err != nil {
			return nil, err
		}
		// Completion: after SHOW COLUMNS FROM, offer table_ref.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			return nil, &ParseError{Message: "collecting"}
		}
		ref, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		stmt.From = ref
		// Optional FROM|IN db
		if p.matchFromOrIn() {
			dbRef, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From.Schema = dbRef.Name
		}
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwCREATE:
		p.advance() // consume CREATE
		switch p.cur.Type {
		case kwTABLE:
			stmt.Type = "CREATE TABLE"
			p.advance()
			// Completion: after SHOW CREATE TABLE, offer table_ref.
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate("table_ref")
				return nil, &ParseError{Message: "collecting"}
			}
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		case kwDATABASE, kwSCHEMA:
			stmt.Type = "CREATE DATABASE"
			p.advance()
			// Optional IF NOT EXISTS, whose three words are one token
			// in the grammar: a bare IF, or an IF NOT, is a 1064.
			if p.cur.Type == kwIF {
				p.advance()
				if _, err := p.expect(kwNOT); err != nil {
					return nil, err
				}
				if _, err := p.expect(kwEXISTS_KW); err != nil {
					return nil, err
				}
				stmt.IfNotExists = true
			}
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		case kwVIEW:
			stmt.Type = "CREATE VIEW"
			p.advance()
			// Completion: after SHOW CREATE VIEW, offer view_ref.
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate("view_ref")
				return nil, &ParseError{Message: "collecting"}
			}
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		case kwPROCEDURE:
			stmt.Type = "CREATE PROCEDURE"
			p.advance()
			// Completion: after SHOW CREATE PROCEDURE, offer procedure_ref.
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate("procedure_ref")
				return nil, &ParseError{Message: "collecting"}
			}
			ref, err := p.parseNamedRoutineRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		case kwFUNCTION:
			stmt.Type = "CREATE FUNCTION"
			p.advance()
			// Completion: after SHOW CREATE FUNCTION, offer function_ref.
			p.checkCursor()
			if p.collectMode() {
				p.addRuleCandidate("function_ref")
				return nil, &ParseError{Message: "collecting"}
			}
			ref, err := p.parseNamedRoutineRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		case kwTRIGGER:
			stmt.Type = "CREATE TRIGGER"
			p.advance()
			ref, err := p.parseNamedRoutineRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		case kwEVENT:
			stmt.Type = "CREATE EVENT"
			p.advance()
			ref, err := p.parseNamedRoutineRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		case kwUSER:
			stmt.Type = "CREATE USER"
			p.advance()
			// Handle CURRENT_USER / CURRENT_USER()
			if p.cur.Type == kwCURRENT_USER {
				start := p.pos()
				p.advance()
				if p.cur.Type == '(' {
					p.advance()
					p.match(')')
				}
				stmt.ForUser = &nodes.UserSpec{
					Loc:  nodes.Loc{Start: start, End: p.prev.End},
					Name: "CURRENT_USER",
				}
			} else {
				user, err := p.parseUserSpec()
				if err != nil {
					return nil, err
				}
				stmt.ForUser = user
			}
		default:
			// SHOW CREATE with nothing after it, or with an object this
			// engine has no SHOW CREATE for, is a 1064.
			return nil, p.syntaxErrorAtCur()
		}

	case kwEXTENDED:
		p.advance() // consume EXTENDED
		if p.cur.Type == kwINDEX || p.cur.Type == kwKEY || p.cur.Type == kwKEYS || p.cur.Type == kwINDEXES {
			// SHOW EXTENDED {INDEX | INDEXES | KEYS} ...
			stmt.Type = "EXTENDED INDEX"
			p.advance()
			if _, err := p.expectFromOrIn(); err != nil {
				return nil, err
			}
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
			if p.matchFromOrIn() {
				dbRef, err := p.parseTableRef()
				if err != nil {
					return nil, err
				}
				stmt.From.Schema = dbRef.Name
			}
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else if p.cur.Type == kwFULL {
			p.advance() // consume FULL
			// SHOW EXTENDED FULL COLUMNS ...
			if p.cur.Type == kwCOLUMNS || p.cur.Type == kwFIELDS {
				stmt.Type = "EXTENDED FULL COLUMNS"
				p.advance()
				if _, err := p.expectFromOrIn(); err != nil {
					return nil, err
				}
				ref, err := p.parseTableRef()
				if err != nil {
					return nil, err
				}
				stmt.From = ref
				if p.matchFromOrIn() {
					dbRef, err := p.parseTableRef()
					if err != nil {
						return nil, err
					}
					stmt.From.Schema = dbRef.Name
				}
				if err := p.parseShowLikeOrWhere(stmt); err != nil {
					return nil, err
				}
			} else if p.cur.Type == kwTABLES {
				// SHOW EXTENDED FULL TABLES ...
				stmt.Type = "EXTENDED FULL TABLES"
				p.advance()
				if p.matchFromOrIn() {
					ref, err := p.parseTableRef()
					if err != nil {
						return nil, err
					}
					stmt.From = ref
				}
				if err := p.parseShowLikeOrWhere(stmt); err != nil {
					return nil, err
				}
			}
		} else if p.cur.Type == kwCOLUMNS || p.cur.Type == kwFIELDS {
			// SHOW EXTENDED COLUMNS ...
			stmt.Type = "EXTENDED COLUMNS"
			p.advance()
			if _, err := p.expectFromOrIn(); err != nil {
				return nil, err
			}
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
			if p.matchFromOrIn() {
				dbRef, err := p.parseTableRef()
				if err != nil {
					return nil, err
				}
				stmt.From.Schema = dbRef.Name
			}
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else if p.cur.Type == kwTABLES {
			// SHOW EXTENDED TABLES ...
			stmt.Type = "EXTENDED TABLES"
			p.advance()
			if p.matchFromOrIn() {
				ref, err := p.parseTableRef()
				if err != nil {
					return nil, err
				}
				stmt.From = ref
			}
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else {
			return nil, p.syntaxErrorAtCur()
		}

	case kwINDEX:
		// INDEX, INDEXES and KEYS are the three spellings (ShowIndexKwd);
		// KEY on its own is not one of them and is a 1064.
		stmt.Type = "INDEX"
		p.advance()
		// FROM|IN tbl
		if _, err := p.expectFromOrIn(); err != nil {
			return nil, err
		}
		// Completion: after SHOW INDEX FROM, offer table_ref.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			return nil, &ParseError{Message: "collecting"}
		}
		ref, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		stmt.From = ref
		// Optional FROM|IN db
		if p.matchFromOrIn() {
			dbRef, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From.Schema = dbRef.Name
		}
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwGLOBAL, kwSESSION, kwLOCAL:
		// opt_var_type: LOCAL is SESSION's other spelling.
		scope := "GLOBAL"
		if p.cur.Type != kwGLOBAL {
			scope = "SESSION"
		}
		p.advance()
		if p.cur.Type == kwVARIABLES {
			stmt.Type = scope + " VARIABLES"
			p.advance()
		} else if p.cur.Type == kwSTATUS {
			stmt.Type = scope + " STATUS"
			p.advance()
		} else {
			return nil, p.syntaxErrorAtCur()
		}
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwVARIABLES:
		stmt.Type = "VARIABLES"
		p.advance()
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwSTATUS:
		stmt.Type = "STATUS"
		p.advance()
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwWARNINGS:
		stmt.Type = "WARNINGS"
		p.advance()
		// Optional LIMIT [offset,] count
		if err := p.parseShowLimit(stmt); err != nil {
			return nil, err
		}

	case kwERRORS:
		stmt.Type = "ERRORS"
		p.advance()
		// Optional LIMIT [offset,] count
		if err := p.parseShowLimit(stmt); err != nil {
			return nil, err
		}

	case kwSTORAGE:
		// SHOW STORAGE ENGINES
		p.advance() // consume STORAGE
		if _, err := p.expect(kwENGINES); err != nil {
			return nil, err
		}
		stmt.Type = "ENGINES"

	case kwENGINES:
		stmt.Type = "ENGINES"
		p.advance()

	case kwENGINE:
		// SHOW ENGINE engine_name {STATUS | MUTEX | LOGS}. LOGS is in
		// sql_yacc.yy (SHOW ENGINE_SYM engine_or_all LOGS_SYM) though the
		// manual documents only the other two, and MySQL 8.0 parses it.
		p.advance() // consume ENGINE
		// engine_or_all: ALL, or a name written as an ident or a string.
		var engineName string
		var nameLoc int
		var err error
		if p.cur.Type == kwALL {
			nameLoc = p.pos()
			engineName = strings.ToUpper(p.advance().Str)
		} else if engineName, nameLoc, err = p.parseIdentOrText(); err != nil {
			return nil, err
		}
		stmt.From = &nodes.TableRef{
			Loc:  nodes.Loc{Start: nameLoc, End: p.prev.End},
			Name: engineName,
		}
		switch p.cur.Type {
		case kwSTATUS:
			stmt.Type = "ENGINE STATUS"
		case kwMUTEX:
			stmt.Type = "ENGINE MUTEX"
		case kwLOGS:
			stmt.Type = "ENGINE LOGS"
		default:
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()

	case kwPLUGINS:
		stmt.Type = "PLUGINS"
		p.advance()

	case kwMASTER:
		p.advance() // consume MASTER
		if p.cur.Type == kwSTATUS {
			stmt.Type = "MASTER STATUS"
			p.advance()
		} else if p.cur.Type == kwLOGS {
			// SHOW MASTER LOGS (synonym for SHOW BINARY LOGS)
			stmt.Type = "BINARY LOGS"
			p.advance()
		} else {
			return nil, p.syntaxErrorAtCur()
		}

	case kwSLAVE:
		p.advance() // consume SLAVE
		if p.cur.Type == kwSTATUS {
			stmt.Type = "SLAVE STATUS"
			p.advance()
			if err := p.parseShowChannel(stmt); err != nil {
				return nil, err
			}
		} else if p.cur.Type == kwHOSTS {
			stmt.Type = "REPLICAS"
			p.advance()
		} else {
			return nil, p.syntaxErrorAtCur()
		}

	case kwREPLICA:
		p.advance() // consume REPLICA
		if _, err := p.expect(kwSTATUS); err != nil {
			return nil, err
		}
		stmt.Type = "REPLICA STATUS"
		if err := p.parseShowChannel(stmt); err != nil {
			return nil, err
		}

	case kwBINARY:
		p.advance() // consume BINARY
		if _, err := p.expect(kwLOGS); err != nil {
			return nil, err
		}
		stmt.Type = "BINARY LOGS"

	case kwBINLOG:
		p.advance() // consume BINLOG
		if _, err := p.expect(kwEVENTS); err != nil {
			return nil, err
		}
		stmt.Type = "BINLOG EVENTS"
		// Optional IN 'log_name'
		if p.cur.Type == kwIN {
			p.advance()
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if expr == nil {
				return nil, p.syntaxErrorAtCur()
			}
			stmt.Like = expr
		}
		// Optional FROM pos
		if _, ok := p.match(kwFROM); ok {
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if expr == nil {
				return nil, p.syntaxErrorAtCur()
			}
			stmt.FromPos = expr
		}
		// Optional LIMIT [offset,] count
		if err := p.parseShowLimit(stmt); err != nil {
			return nil, err
		}

	case kwTABLE:
		// STATUS and nothing else: SHOW TABLE tbl {REGIONS | DISTRIBUTIONS |
		// NEXT_ROW_ID} is TiDB's, and a 1064 here.
		p.advance() // consume TABLE
		if _, err := p.expect(kwSTATUS); err != nil {
			return nil, err
		}
		stmt.Type = "TABLE STATUS"
		if err := p.parseShowFromLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwTRIGGERS:
		// Plural only: SHOW TRIGGER is a 1064.
		stmt.Type = "TRIGGERS"
		p.advance()
		if err := p.parseShowFromLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwEVENTS:
		// Plural only: SHOW EVENT is a 1064.
		stmt.Type = "EVENTS"
		p.advance()
		if err := p.parseShowFromLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwPROCEDURE:
		p.advance() // consume PROCEDURE
		if p.cur.Type == kwSTATUS {
			stmt.Type = "PROCEDURE STATUS"
			p.advance()
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else if p.cur.Type == kwCODE {
			stmt.Type = "PROCEDURE CODE"
			p.advance() // consume CODE
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		} else {
			return nil, p.syntaxErrorAtCur()
		}

	case kwFUNCTION:
		p.advance() // consume FUNCTION
		if p.cur.Type == kwSTATUS {
			stmt.Type = "FUNCTION STATUS"
			p.advance()
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else if p.cur.Type == kwCODE {
			stmt.Type = "FUNCTION CODE"
			p.advance() // consume CODE
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
		} else {
			return nil, p.syntaxErrorAtCur()
		}

	case kwOPEN:
		p.advance() // consume OPEN
		if _, err := p.expect(kwTABLES); err != nil {
			return nil, err
		}
		stmt.Type = "OPEN TABLES"
		if err := p.parseShowFromLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwPRIVILEGES:
		stmt.Type = "PRIVILEGES"
		p.advance()

	case kwPROFILES:
		stmt.Type = "PROFILES"
		p.advance()

	case kwRELAYLOG:
		p.advance() // consume RELAYLOG
		if _, err := p.expect(kwEVENTS); err != nil {
			return nil, err
		}
		stmt.Type = "RELAYLOG EVENTS"
		// Optional IN 'log_name'
		if p.cur.Type == kwIN {
			p.advance()
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if expr == nil {
				return nil, p.syntaxErrorAtCur()
			}
			stmt.Like = expr
		}
		// Optional FROM pos
		if _, ok := p.match(kwFROM); ok {
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if expr == nil {
				return nil, p.syntaxErrorAtCur()
			}
			stmt.FromPos = expr
		}
		// Optional LIMIT [offset,] count
		if err := p.parseShowLimit(stmt); err != nil {
			return nil, err
		}
		if err := p.parseShowChannel(stmt); err != nil {
			return nil, err
		}

	case kwCHARACTER:
		p.advance() // consume CHARACTER
		if _, err := p.expect(kwSET); err != nil {
			return nil, err
		}
		stmt.Type = "CHARACTER SET"
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwCHAR:
		// SHOW CHAR SET, a synonym for SHOW CHARACTER SET (MySQL's charset
		// rule, CHAR SET | CHARSET | CHARACTER SET). CHAR is reserved, so
		// nothing else reaches this arm.
		p.advance() // consume CHAR
		if _, err := p.expect(kwSET); err != nil {
			return nil, err
		}
		stmt.Type = "CHARACTER SET"
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwCHARSET:
		// SHOW CHARSET (synonym for SHOW CHARACTER SET)
		stmt.Type = "CHARACTER SET"
		p.advance()
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	case kwCOLLATION:
		stmt.Type = "COLLATION"
		p.advance()
		if err := p.parseShowLikeOrWhere(stmt); err != nil {
			return nil, err
		}

	default:
		// SHOW PROFILE [type [, type] ...] [FOR QUERY n] [LIMIT row_count [OFFSET offset]]
		if p.cur.Type == kwPROFILE {
			stmt.Type = "PROFILE"
			p.advance() // consume PROFILE
			if err := p.parseShowProfileOptions(stmt); err != nil {
				return nil, err
			}
			stmt.Loc.End = p.prev.End
			return stmt, nil
		}

		// SHOW REPLICAS
		if p.cur.Type == kwREPLICAS {
			stmt.Type = "REPLICAS"
			p.advance()
			stmt.Loc.End = p.prev.End
			return stmt, nil
		}

		// Handle GRANTS and PROCESSLIST as identifier-based keywords
		if p.cur.Type == kwGRANT || p.cur.Type == kwGRANTS {
			stmt.Type = "GRANTS"
			p.advance()
			// Optional FOR user_or_role
			if _, ok := p.match(kwFOR); ok {
				// Handle CURRENT_USER / CURRENT_USER()
				if p.cur.Type == kwCURRENT_USER {
					start := p.pos()
					p.advance()
					// Optional ()
					if p.cur.Type == '(' {
						p.advance()
						p.match(')')
					}
					stmt.ForUser = &nodes.UserSpec{
						Loc:  nodes.Loc{Start: start, End: p.prev.End},
						Name: "CURRENT_USER",
					}
				} else {
					user, err := p.parseUserSpec()
					if err != nil {
						return nil, err
					}
					stmt.ForUser = user
				}
				// Optional USING role [, role] ...
				if _, ok := p.match(kwUSING); ok {
					for {
						role, err := p.parseUserSpec()
						if err != nil {
							return nil, err
						}
						stmt.Using = append(stmt.Using, role)
						if p.cur.Type != ',' {
							break
						}
						p.advance() // consume ','
					}
				}
			}
		} else if p.cur.Type == kwPROCESSLIST {
			stmt.Type = "PROCESSLIST"
			p.advance()
		} else if p.cur.Type == kwKEYS || p.cur.Type == kwINDEXES {
			// SHOW INDEXES|KEYS (synonyms for SHOW INDEX)
			stmt.Type = "INDEX"
			p.advance()
			if _, err := p.expectFromOrIn(); err != nil {
				return nil, err
			}
			ref, err := p.parseTableRef()
			if err != nil {
				return nil, err
			}
			stmt.From = ref
			if p.matchFromOrIn() {
				dbRef, err := p.parseTableRef()
				if err != nil {
					return nil, err
				}
				stmt.From.Schema = dbRef.Name
			}
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else if p.cur.Type == kwSCHEMAS {
			// SHOW SCHEMAS (synonym for SHOW DATABASES)
			stmt.Type = "DATABASES"
			p.advance()
			if err := p.parseShowLikeOrWhere(stmt); err != nil {
				return nil, err
			}
		} else {
			return nil, p.syntaxErrorAtCur()
		}
	}

	if p.cur.Type != tokEOF && p.cur.Type != ';' {
		// A SHOW statement ends where its target ends: Split has already cut
		// on the delimiter, so anything left in this segment is a second
		// statement, and the statement loop takes one without needing a
		// separator. That turned `SHOW DATABASES TABLE t` into a SHOW plus a
		// `TABLE t` -- a 1064 on MySQL 8.0, two statements here -- and did the
		// same for every other target with a statement after it. The check
		// belongs to SHOW rather than to the loop: `CREATE TABLE ta TABLE tb`
		// is one statement the loop reads as two, and closing it there needs
		// CREATE TABLE ... [AS] {TABLE t | VALUES ...} first.
		return nil, p.syntaxErrorAtCur()
	}

	if stmt.Type == "" {
		// Unreachable: every arm above either sets Type or returns an
		// error. The guard is here because the arms used to fall through
		// silently, which left an empty SHOW in front of the rest of the
		// text -- `SHOW FULL` parsed as a statement, and `SHOW ANALYZE
		// STATUS`, which is TiDB's, parsed as an empty SHOW plus an
		// ANALYZE TABLE.
		return nil, p.syntaxErrorAtCur()
	}
	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseShowChannel reads the optional FOR CHANNEL of SHOW {SLAVE | REPLICA}
// STATUS and SHOW RELAYLOG EVENTS. The channel is MySQL's
// TEXT_STRING_sys_nonewline (sql_yacc.yy, opt_channel): a string literal, so
// `FOR CHANNEL c` names no channel and is a 1064, and a FOR with no CHANNEL
// after it is one too.
func (p *Parser) parseShowChannel(stmt *nodes.ShowStmt) error {
	if p.cur.Type != kwFOR {
		return nil
	}
	p.advance() // consume FOR
	if _, err := p.expect(kwCHANNEL); err != nil {
		return err
	}
	if p.cur.Type != tokSCONST {
		return p.syntaxErrorAtCur()
	}
	stmt.Channel = p.advance().Str
	return nil
}

// parseShowLikeOrWhere parses the optional LIKE or WHERE of a SHOW statement.
// The two read different things: LIKE takes MySQL's TEXT_STRING_sys
// (sql_yacc.yy, opt_wild_or_where: LIKE_SYM TEXT_STRING_sys), one string
// literal and nothing else, while WHERE takes a whole expression. Reading an
// expression after LIKE took far more than the engine does -- `LIKE @v`,
// `LIKE concat('a','%')`, `LIKE 1`, `LIKE ('t')`, `LIKE -1`, `LIKE NULL`, and
// a second filter in `LIKE 't' LIKE 'u'` and `LIKE 't' AND 1`, every one of
// them a 1064.
func (p *Parser) parseShowLikeOrWhere(stmt *nodes.ShowStmt) error {
	if p.cur.Type == kwLIKE {
		p.advance()
		if p.cur.Type != tokSCONST {
			return p.syntaxErrorAtCur()
		}
		tok := p.advance()
		stmt.Like = &nodes.StringLit{Loc: nodes.Loc{Start: tok.Loc, End: p.prev.End}, Value: tok.Str}
	} else if p.cur.Type == kwWHERE {
		p.advance()
		expr, err := p.parseExpr()
		if err != nil {
			return err
		}
		if expr == nil {
			return p.syntaxErrorAtCur()
		}
		stmt.Where = expr
	}
	return nil
}

// parseShowFromLikeOrWhere parses optional FROM|IN db, LIKE, or WHERE for SHOW statements.
func (p *Parser) parseShowFromLikeOrWhere(stmt *nodes.ShowStmt) error {
	if p.matchFromOrIn() {
		ref, err := p.parseTableRef()
		if err != nil {
			return err
		}
		stmt.From = ref
	}
	return p.parseShowLikeOrWhere(stmt)
}

// parseShowProfileOptions parses the optional parts of SHOW PROFILE.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/show-profile.html
//
//	SHOW PROFILE [type [, type] ... ]
//	    [FOR QUERY n]
//	    [LIMIT row_count [OFFSET offset]]
//
//	type: {
//	    ALL
//	  | BLOCK IO
//	  | CONTEXT SWITCHES
//	  | CPU
//	  | IPC
//	  | MEMORY
//	  | PAGE FAULTS
//	  | SOURCE
//	  | SWAPS
//	}
func (p *Parser) parseShowProfileOptions(stmt *nodes.ShowStmt) error {
	// Parse optional profile type list
	// profile_defs: a type follows each comma.
	for {
		pt, err := p.parseShowProfileType()
		if err != nil {
			return err
		}
		if pt == "" {
			if len(stmt.ProfileTypes) > 0 {
				return p.syntaxErrorAtCur()
			}
			break
		}
		stmt.ProfileTypes = append(stmt.ProfileTypes, pt)
		if p.cur.Type != ',' {
			break
		}
		p.advance() // consume ','
	}

	// Optional FOR QUERY n
	if p.cur.Type == kwFOR {
		p.advance() // consume FOR
		if _, err := p.expect(kwQUERY); err != nil {
			return err
		}
		// The id is the NUM token, an integer that fits 31 bits, and no expression:
		// FOR QUERY 2147483648 and FOR QUERY 1+1 are each a 1064.
		if !p.cur.isNum() {
			return p.syntaxErrorAtCur()
		}
		expr, err := p.parsePrimaryExpr()
		if err != nil {
			return err
		}
		stmt.ForQuery = expr
	}

	// Optional LIMIT {row_count | offset ',' row_count | row_count OFFSET
	// offset}. SHOW PROFILE reads a whole opt_limit_clause, which is the
	// comma form as well as the OFFSET one, and the two cannot be combined.
	if err := p.parseShowLimit(stmt); err != nil {
		return err
	}

	return nil
}

// parseShowProfileType tries to parse a single SHOW PROFILE type keyword.
// Returns "" if the current token is not a valid profile type.
func (p *Parser) parseShowProfileType() (string, error) {
	switch p.cur.Type {
	case kwALL, kwCPU, kwIPC, kwMEMORY, kwSOURCE, kwSWAPS:
		return strings.ToUpper(p.advance().Str), nil
	}
	// The two-word types, each whole (profile_def in MySQL 8.0 sql/sql_yacc.yy).
	for _, two := range []struct {
		first, second int
		name          string
	}{{kwBLOCK, kwIO, "BLOCK_IO"}, {kwCONTEXT, kwSWITCHES, "CONTEXT_SWITCHES"}, {kwPAGE, kwFAULTS, "PAGE_FAULTS"}} {
		if p.cur.Type == two.first {
			p.advance()
			if _, err := p.expect(two.second); err != nil {
				return "", err
			}
			return two.name, nil
		}
	}
	return "", nil
}

// expectFromOrIn expects FROM or IN keyword (both are equivalent in SHOW statements).
func (p *Parser) expectFromOrIn() (Token, error) {
	if p.cur.Type == kwFROM || p.cur.Type == kwIN {
		tok := p.cur
		p.advance()
		return tok, nil
	}
	return Token{}, &ParseError{Message: "expected FROM or IN", Position: p.cur.Loc}
}

// matchFromOrIn matches FROM or IN keyword (both are equivalent in SHOW statements).
func (p *Parser) matchFromOrIn() bool {
	if p.cur.Type == kwFROM || p.cur.Type == kwIN {
		p.advance()
		return true
	}
	return false
}

// parseUseStmt parses a USE statement.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/use.html
//
//	USE db_name
func (p *Parser) parseUseStmt() (*nodes.UseStmt, error) {
	start := p.pos()
	p.advance() // consume USE

	// Completion: after USE, offer database_ref.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("database_ref")
		return nil, &ParseError{Message: "collecting"}
	}

	name, _, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}

	return &nodes.UseStmt{
		Loc:      nodes.Loc{Start: start, End: p.prev.End},
		Database: name,
	}, nil
}

// parseExplainStmt parses an EXPLAIN, DESCRIBE or DESC statement.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/explain.html; describe_stmt,
// opt_explain_format and explainable_stmt in MySQL 8.0.46 sql/sql_yacc.yy.
//
//	{EXPLAIN | DESCRIBE | DESC} tbl_name [col_name | wild]
//	{EXPLAIN | DESCRIBE | DESC} [ANALYZE] [FORMAT = format] {explainable_stmt | FOR CONNECTION connection_id}
//	format: ident_or_text
//	explainable_stmt: {SELECT | TABLE | VALUES | DELETE | INSERT | REPLACE | UPDATE}
//
// The modifier list is MySQL 8.0's. EXPLAIN EXTENDED and EXPLAIN PARTITIONS
// are gone -- 8.0 folded both into the default output and each is a 1064 on
// 8.0.46, as it is on TiDB; MariaDB is the engine in this family that still
// takes them. ANALYZE reaches FOR CONNECTION as well as an explainable
// statement: MySQL parses EXPLAIN ANALYZE FOR CONNECTION 1 and answers 1235,
// while TiDB rejects it outright. A modifier rules the table form out, so
// FORMAT = JSON t and ANALYZE t are each a 1064.
//
// No DDL is explainable: EXPLAIN ALTER TABLE is a 1064 on MySQL 8.0.46, and
// TiDB is the engine in this family that explains it.
//
// DESC and DESCRIBE read only the table form here. MySQL takes them as full
// EXPLAIN synonyms -- DESC FORMAT = JSON SELECT 1 parses on 8.0.46 -- which is
// a gap this file records rather than closes.
// explainTakesStatement reports what can only open the statement form of DESCRIBE, where
// a name opens the table form.
func (p *Parser) explainTakesStatement() bool {
	switch p.cur.Type {
	case kwFORMAT:
		return p.peekNext().Type == '='
	case kwANALYZE, kwFOR, kwSELECT, kwWITH, kwTABLE, kwVALUES, kwINSERT, kwUPDATE, kwDELETE, kwREPLACE, '(':
		return true
	}
	return false
}

func (p *Parser) parseExplainStmt() (*nodes.ExplainStmt, error) {
	start := p.pos()
	isDescribe := p.cur.Type == kwDESCRIBE || p.cur.Type == kwDESC
	p.advance() // consume EXPLAIN, DESCRIBE, or DESC

	stmt := &nodes.ExplainStmt{Loc: nodes.Loc{Start: start}}

	// DESCRIBE and DESC are EXPLAIN by another name: only what follows tells the table
	// form from the statement form, on either word.
	if isDescribe && !p.explainTakesStatement() {
		// Completion: after DESCRIBE/DESC, offer table_ref.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			return nil, &ParseError{Message: "collecting"}
		}
		// DESCRIBE tbl_name [col_name | wild]
		ref, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		// Wrap as a ShowStmt for DESCRIBE (which is equivalent to SHOW COLUMNS FROM tbl)
		showStmt := &nodes.ShowStmt{
			Loc:  nodes.Loc{Start: start},
			Type: "COLUMNS",
			From: ref,
		}
		if err := p.parseExplainColumn(showStmt); err != nil {
			return nil, err
		}
		showStmt.Loc.End = p.prev.End
		stmt.Stmt = showStmt
		stmt.Loc.End = p.prev.End
		return stmt, nil
	}

	if p.cur.Type == kwANALYZE {
		stmt.Analyze = true
		p.advance()
	}

	// FORMAT = format, whose name is ident_or_text: an identifier, a
	// non-reserved keyword, a backquoted identifier, or a string literal in
	// either quote. An integer and a reserved word are a 1064: FORMAT = 1,
	// FORMAT = binary and FORMAT = select are syntax errors. A name that is no
	// format is 1791, ER_UNKNOWN_EXPLAIN_FORMAT, from the action, so it does not
	// parse either. FORMAT with no equals sign after it is a table.
	hasFormat := false
	if p.cur.Type == kwFORMAT && p.peekNext().Type == '=' {
		hasFormat = true
		p.advance() // consume FORMAT
		p.advance() // consume =
		nameStart := p.pos()
		name, _, err := p.parseIdentOrText()
		if err != nil {
			return nil, err
		}
		switch strings.ToUpper(name) {
		case "TRADITIONAL", "JSON", "TREE":
		default:
			return nil, &ParseError{Message: "Unknown EXPLAIN format name: '" + name + "'", Position: nameStart}
		}
		stmt.Format = name
	}

	// EXPLAIN [ANALYZE] [FORMAT = format] FOR CONNECTION connection_id.
	// CONNECTION and the id are both required, and the id is an unsigned
	// integer: FOR 1, FOR CONNECTION and FOR CONNECTION 'x' are each a 1064.
	if p.cur.Type == kwFOR {
		p.advance() // consume FOR
		if _, err := p.expect(kwCONNECTION); err != nil {
			return nil, err
		}
		// real_ulong_num takes HEX_NUM too, which is both 0x01 and X'01' here:
		// mysql:8.0.46 parses FOR CONNECTION 0x1 and X'01'.
		if p.cur.Type == tokXCONST {
			tok := p.advance()
			// The digits are held to the literal's own rules: X'GG' and X'4' are 1064.
			if _, err := p.decodeByteLiteral(tok); err != nil {
				return nil, err
			}
			digits := tok.Str
			if p.inputText(tok.Loc, tok.Loc+1) == "0" {
				digits = digits[2:]
			}
			// An id past 64 bits is no connection's, and is left 0.
			if v, err := strconv.ParseUint(digits, 16, 64); err == nil {
				stmt.ForConnection = int64(v)
			}
			stmt.Loc.End = p.prev.End
			return stmt, nil
		}
		tok, err := p.expect(tokICONST)
		if err != nil {
			return nil, err
		}
		stmt.ForConnection = tok.Ival
		stmt.Loc.End = p.prev.End
		return stmt, nil
	}

	// Completion: after EXPLAIN [options], offer explainable statement keywords.
	p.checkCursor()
	if p.collectMode() {
		for _, t := range []int{
			kwANALYZE, kwFORMAT, kwFOR,
			kwSELECT, kwWITH, kwTABLE, kwINSERT, kwUPDATE, kwDELETE, kwREPLACE, kwVALUES,
		} {
			p.addTokenCandidate(t)
		}
		if !stmt.Analyze && !hasFormat {
			// The table form is still reachable here, and EXPLAIN t is as
			// valid as EXPLAIN SELECT.
			p.addRuleCandidate("table_ref")
		}
		return nil, &ParseError{Message: "collecting"}
	}

	// Parse the explainable statement
	switch p.cur.Type {
	case kwSELECT, kwWITH, '(':
		// A query expression, which parseSelectStmt reads whole: a SELECT
		// leaf, a WITH clause in front of one, a parenthesized body, or a
		// set operation over them.
		sel, err := p.parseSelectStmt()
		if err != nil {
			return nil, err
		}
		stmt.Stmt = sel
	case kwINSERT:
		ins, err := p.parseInsertStmt()
		if err != nil {
			return nil, err
		}
		stmt.Stmt = ins
	case kwUPDATE:
		upd, err := p.parseUpdateStmt()
		if err != nil {
			return nil, err
		}
		stmt.Stmt = upd
	case kwDELETE:
		del, err := p.parseDeleteStmt()
		if err != nil {
			return nil, err
		}
		stmt.Stmt = del
	case kwREPLACE:
		rep, err := p.parseReplaceStmt()
		if err != nil {
			return nil, err
		}
		stmt.Stmt = rep
	case kwTABLE, kwVALUES:
		// A TABLE or VALUES target is the query expression it begins, so
		// "EXPLAIN TABLE t1 UNION TABLE t2" explains the set operation.
		sel, err := p.parseSelectStmt()
		if err != nil {
			return nil, err
		}
		stmt.Stmt = sel
	default:
		// EXPLAIN tbl_name [col_name | wild], which no modifier stands in
		// front of.
		// hasFormat rather than Format != "": the name may be an empty
		// string, and FORMAT = '' is a modifier all the same.
		if stmt.Analyze || hasFormat {
			return nil, p.syntaxErrorAtCur()
		}
		ref, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		showStmt := &nodes.ShowStmt{
			Loc:  nodes.Loc{Start: ref.Loc.Start, End: p.prev.End},
			Type: "COLUMNS",
			From: ref,
		}
		if err := p.parseExplainColumn(showStmt); err != nil {
			return nil, err
		}
		showStmt.Loc.End = p.prev.End
		stmt.Stmt = showStmt
	}

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseExplainColumn parses the column name or wild pattern EXPLAIN and
// DESCRIBE take after a table name, into the ShowStmt the table form lowers
// to. MySQL's slot is opt_describe_column, which is ident or text_string and
// nothing else: EXPLAIN t a, EXPLAIN t `a` and EXPLAIN t 'a%' all parse, while
// a qualified name, an integer and a reserved word are each a 1064 --
// EXPLAIN t a.b and EXPLAIN t 123 are syntax errors on 8.0.46, where TiDB
// takes the qualified name and refuses the string.
//
// It is held in ShowStmt.Like, which is where the EXPLAIN table form has always
// put it; ShowStmt has no column field of its own.
//
// Ref: opt_describe_column in MySQL 8.0.46 sql/sql_yacc.yy.
func (p *Parser) parseExplainColumn(showStmt *nodes.ShowStmt) error {
	if p.cur.Type == tokEOF || p.cur.Type == ';' {
		return nil
	}
	if p.cur.Type == tokSCONST {
		tok := p.advance()
		showStmt.Like = &nodes.StringLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: tok.Str}
		return nil
	}
	// The string is text_string, which is TEXT_STRING_literal, HEX_NUM or BIN_NUM:
	// mysql:8.0.46 parses DESC t 0x41, x'41', b'1' and 0b1, each the string its
	// bytes spell.
	if p.cur.Type == tokXCONST || p.cur.Type == tokBCONST {
		tok := p.advance()
		value, err := p.decodeByteLiteral(tok)
		if err != nil {
			return err
		}
		showStmt.Like = &nodes.StringLit{Loc: nodes.Loc{Start: tok.Loc, End: tok.End}, Value: value}
		return nil
	}
	start := p.pos()
	name, _, err := p.parseIdent()
	if err != nil {
		return err
	}
	showStmt.Like = &nodes.ColumnRef{Loc: nodes.Loc{Start: start, End: p.prev.End}, Column: name}
	return nil
}

// parseShowLimit parses the optional LIMIT of a SHOW statement, which is the limit_clause
// a SELECT takes: LIMIT count, LIMIT offset, count or LIMIT count OFFSET offset.
//
// Ref: opt_limit_clause and limit_options in MySQL 8.0 sql/sql_yacc.yy.
func (p *Parser) parseShowLimit(stmt *nodes.ShowStmt) error {
	if _, ok := p.match(kwLIMIT); !ok {
		return nil
	}
	first, err := p.parseLimitValue()
	if err != nil {
		return err
	}
	switch p.cur.Type {
	case ',':
		p.advance()
		count, err := p.parseLimitValue()
		if err != nil {
			return err
		}
		stmt.LimitOffset = first
		stmt.LimitCount = count
	case kwOFFSET:
		p.advance()
		offset, err := p.parseLimitValue()
		if err != nil {
			return err
		}
		stmt.LimitCount = first
		stmt.LimitOffset = offset
	default:
		stmt.LimitCount = first
	}
	return nil
}
