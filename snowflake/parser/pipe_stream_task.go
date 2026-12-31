package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// CREATE PIPE
// ---------------------------------------------------------------------------

// parseCreatePipeStmt parses
//
//	CREATE [ OR REPLACE ] PIPE [ IF NOT EXISTS ] <name>
//	  [ <config options> ] AS <copy_into_table>
//
// The CREATE keyword and the optional OR REPLACE modifier have already been
// consumed by parseCreateStmt; start is the Loc of the CREATE token and cur is
// the PIPE keyword. Every option before AS (AUTO_INGEST / ERROR_INTEGRATION /
// AWS_SNS_TOPIC / INTEGRATION / COMMENT / …) is captured open-ended. AS is the
// structural anchor; its body is a COPY INTO, optionally wrapped in parens.
func (p *Parser) parseCreatePipeStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume PIPE

	stmt := &ast.CreatePipeStmt{
		OrReplace: orReplace,
		OrAlter:   orAlter,
		Loc:       ast.Loc{Start: start.Start},
	}

	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	p.acceptWithProperties()
	if stmt.Options, stmt.Tags, err = p.parseMixedTrailer(false); err != nil {
		return nil, err
	}

	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}

	copyNode, err := p.parseCopyStmt()
	if err != nil {
		return nil, err
	}
	stmt.Copy = copyNode

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// ALTER PIPE
// ---------------------------------------------------------------------------

// parseAlterPipeStmt parses ALTER PIPE [ IF EXISTS ] <name> <action>.
// The ALTER keyword has already been consumed; cur is the PIPE keyword.
//
//	SET <options>
//	SET TAG <tag> = '<value>' [ , ... ]
//	UNSET TAG <tag> [ , ... ]
//	UNSET <property> [ , ... ]                 (e.g. PIPE_EXECUTION_PAUSED, COMMENT)
//	REFRESH [ PREFIX = '<path>' ] [ MODIFIED_AFTER = '<timestamp>' ]
func (p *Parser) parseAlterPipeStmt() (ast.Node, error) {
	altTok := p.advance() // consume PIPE
	stmt := &ast.AlterPipeStmt{Loc: ast.Loc{Start: altTok.Loc.Start}}

	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	switch {
	case p.curIs(kwSET):
		stmt.Action = ast.AlterPipeSet
		if stmt.Options, stmt.Tags, err = p.parseSet(false); stmt.Tags != nil {
			stmt.Action = ast.AlterPipeSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterPipeUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterPipeUnsetTag
		}
	case p.curIs(kwREFRESH):
		// REFRESH [ PREFIX = '<path>' ] [ MODIFIED_AFTER = '<timestamp>' ]
		p.advance() // consume REFRESH
		stmt.Action = ast.AlterPipeRefresh
		if stmt.Options, err = p.parseProperties(); err != nil {
			return nil, err
		}

	default:
		return nil, p.syntaxErrorAtCur()
	}

	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// CREATE STREAM
// ---------------------------------------------------------------------------

// parseCreateStreamStmt parses
//
//	CREATE [ OR REPLACE ] STREAM [ IF NOT EXISTS ] <name>
//	  [ [ WITH ] TAG ( … ) ] [ COPY GRANTS ]
//	  ON { TABLE | VIEW | STAGE | EXTERNAL TABLE | EVENT TABLE | DYNAMIC TABLE } <object_name>
//	  [ { AT | BEFORE } ( <key> => <value> ) ]   -- not ON EVENT or DYNAMIC TABLE
//	  [ <config options> ]
//
//	CREATE [ OR REPLACE ] STREAM <name> CLONE <source> [ { AT | BEFORE } ( ... ) ]
//	  [ COPY GRANTS ] [ COPY = ( GRANTS ) ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-stream
//
// The CREATE keyword and OR REPLACE have been consumed; cur is the STREAM
// keyword. Per the docs the [WITH] TAG clause precedes COPY GRANTS, which
// precedes ON. The trailing config options (APPEND_ONLY / INSERT_ONLY /
// SHOW_INITIAL_ROWS / COMMENT / …) are captured open-ended.
func (p *Parser) parseCreateStreamStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume STREAM

	stmt := &ast.CreateStreamStmt{
		OrReplace: orReplace,
		OrAlter:   orAlter,
		Loc:       ast.Loc{Start: start.Start},
	}

	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	// CLONE form: CREATE STREAM <name> CLONE <source> [ COPY GRANTS ]
	// [ COPY = ( GRANTS ) ].
	if p.curIs(kwCLONE) {
		p.advance() // consume CLONE
		src, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		stmt.Clone = src
		if p.curIs(kwAT) || p.curIs(kwBEFORE) {
			if stmt.TimeTravel, err = p.parseStreamTimeTravel(); err != nil {
				return nil, err
			}
		}
		stmt.CopyGrants = p.acceptGrants()
		if stmt.Options, err = p.parseProperties(); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}

	if p.startsWithTags() {
		if stmt.Tags, err = p.parseWithTags(); err != nil {
			return nil, err
		}
	}
	stmt.CopyGrants = p.acceptGrants()

	// ON { TABLE | VIEW | STAGE | EXTERNAL TABLE } <object_name> — mandatory.
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	switch {
	case p.curIs(kwTABLE):
		p.advance() // consume TABLE
		stmt.SourceKind = ast.StreamOnTable
	case p.curIs(kwVIEW), p.curIs(kwMATERIALIZED) && p.nextIs(kwVIEW):
		p.match(kwMATERIALIZED)
		p.advance() // consume VIEW
		stmt.SourceKind = ast.StreamOnView
	case p.curIs(kwSTAGE):
		p.advance() // consume STAGE
		stmt.SourceKind = ast.StreamOnStage
	case p.curIs(kwEXTERNAL), p.curIs(kwEVENT), p.curIs(kwDYNAMIC):
		stmt.SourceKind = ast.StreamOnExternalTable
		if p.curIs(kwEVENT) {
			stmt.SourceKind = ast.StreamOnEventTable
		} else if p.curIs(kwDYNAMIC) {
			stmt.SourceKind = ast.StreamOnDynamicTable
		}
		p.advance() // consume EXTERNAL / EVENT / DYNAMIC
		if _, err := p.expect(kwTABLE); err != nil {
			return nil, err
		}
	case p.startsDirectory():
		stmt.SourceKind = ast.StreamOnStage
		if stmt.Directory, err = p.parseStreamDirectory(); err != nil {
			return nil, err
		}
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if stmt.Directory == nil {
		if stmt.Source, err = p.parseObjectName(); err != nil {
			return nil, err
		}
	}

	if p.curIs(kwAT) || p.curIs(kwBEFORE) {
		tt, err := p.parseStreamTimeTravel()
		if err != nil {
			return nil, err
		}
		stmt.TimeTravel = tt
	}

	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseStreamDirectory reads DIRECTORY( @<stage> | '<stage>' ), a stream's other way
// to write ON STAGE <stage>.
func (p *Parser) parseStreamDirectory() (*ast.StageLocation, error) {
	p.advance() // consume DIRECTORY
	p.advance() // consume '('
	stage := &ast.StageLocation{Kind: ast.StageRef, Raw: p.cur.Str, Loc: p.cur.Loc}
	if p.curIs('@') {
		var err error
		if stage, err = p.parseStageName(); err != nil {
			return nil, err
		}
	} else if _, err := p.expect(tokString); err != nil {
		return nil, err
	}
	_, err := p.expect(')')
	return stage, err
}

// parseStreamTimeTravel parses a stream's { AT | BEFORE } ( <key> => <value> )
// clause. cur is AT or BEFORE. key is TIMESTAMP, OFFSET, STATEMENT, STREAM or VERSION; the
// value after => is a general expression (the corpus shows TO_TIMESTAMP(...),
// arithmetic like -60*5, and string literals), parsed by the shared expression
// parser.
func (p *Parser) parseStreamTimeTravel() (*ast.StreamTimeTravel, error) {
	atTok := p.advance() // consume AT or BEFORE
	tt := &ast.StreamTimeTravel{
		AtBefore: strings.ToUpper(atTok.Str),
		Loc:      ast.Loc{Start: atTok.Loc.Start},
	}

	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	if !p.curWord("TIMESTAMP") && !p.curWord("OFFSET") && !p.curWord("STATEMENT") && !p.curWord("STREAM") && !p.curWord("VERSION") {
		return nil, p.syntaxErrorAtCur()
	}
	tt.Key = strings.ToUpper(p.advance().Str)

	if _, err := p.expect(tokAssoc); err != nil {
		return nil, err
	}

	val, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	tt.Value = val

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	tt.Loc.End = p.prev.Loc.End
	return tt, nil
}

// ---------------------------------------------------------------------------
// ALTER STREAM
// ---------------------------------------------------------------------------

// parseAlterStreamStmt parses ALTER STREAM [ IF EXISTS ] <name> <action>.
// The ALTER keyword has already been consumed; cur is the STREAM keyword.
//
//	SET <options>                              (COMMENT = '…', …)
//	SET TAG <tag> = '<value>' [ , ... ]
//	UNSET TAG <tag> [ , ... ]
//	UNSET <property> [ , ... ]                  (e.g. COMMENT)
func (p *Parser) parseAlterStreamStmt() (ast.Node, error) {
	altTok := p.advance() // consume STREAM
	stmt := &ast.AlterStreamStmt{Loc: ast.Loc{Start: altTok.Loc.Start}}

	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	switch {
	case p.curIs(kwSET):
		stmt.Action = ast.AlterStreamSet
		if stmt.Options, stmt.Tags, err = p.parseSet(false); stmt.Tags != nil {
			stmt.Action = ast.AlterStreamSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterStreamUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterStreamUnsetTag
		}
	default:
		return nil, p.syntaxErrorAtCur()
	}

	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// CREATE TASK
// ---------------------------------------------------------------------------

// parseCreateTaskStmt parses
//
//	CREATE [ OR REPLACE ] TASK [ IF NOT EXISTS ] <name>
//	  [ [ WITH ] TAG ( … ) ]
//	  [ WITH CONTACT ( <purpose> = <contact> [ , ... ] ) ]
//	  [ <properties> ]
//	  [ AFTER <predecessor> [ , ... ] ]
//	  [ EXECUTE AS USER <user> ]
//	  [ WHEN <boolean_expr> ]
//	  [ AS <sql> ]
//
// The CREATE keyword and OR REPLACE have been consumed; cur is the TASK keyword.
// The config options (WAREHOUSE / SCHEDULE / CONFIG / OVERLAP_POLICY /
// session params / …) are captured open-ended, with AFTER / WHEN / AS as the
// structural anchors. AS's body is parsed by parseEmbeddedBody (reuses
// parseStmt, with verbatim fallback for scripting / unsupported bodies).
func (p *Parser) parseCreateTaskStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume TASK

	stmt := &ast.CreateTaskStmt{
		OrReplace: orReplace,
		OrAlter:   orAlter,
		Loc:       ast.Loc{Start: start.Start},
	}

	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	// CLONE form: CREATE [OR REPLACE] TASK <name> CLONE <source_task>.
	if p.curIs(kwCLONE) {
		p.advance() // consume CLONE
		src, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		stmt.Clone = src
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}

	if p.startsWithTags() {
		if stmt.Tags, err = p.parseWithTags(); err != nil {
			return nil, err
		}
	}
	if p.startsWithContacts() {
		contact, err := p.parseWithContacts()
		if err != nil {
			return nil, err
		}
		stmt.Contacts = contact.Group
	}
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	if p.curIs(kwAFTER) {
		if stmt.After, err = p.parseTaskAfterList(); err != nil {
			return nil, err
		}
	}
	// The page puts EXECUTE AS USER before AFTER, and the server reads it only
	// after it.
	if p.atWords("EXECUTE", "AS", "USER") {
		opt, err := p.parseExecuteAsUserOption()
		if err != nil {
			return nil, err
		}
		stmt.Options = append(stmt.Options, opt)
	}
	if p.curIs(kwWHEN) {
		p.advance() // consume WHEN
		if stmt.When, err = p.parseExpr(); err != nil {
			return nil, err
		}
	}
	if state := p.parseDefinedState(); state != nil {
		if !p.curIs(kwAS) {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Options = append(stmt.Options, state...)
	}
	// The server parses a task with no AS, and refuses to create it.
	if p.curIs(kwAS) {
		p.advance() // consume AS
		if stmt.Body, stmt.BodyRaw, err = p.parseEmbeddedBody(); err != nil {
			return nil, err
		}
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseDefinedState reads the { STARTED | SUSPENDED } of DEFINE TASK and DEFINE ALERT,
// which say in what state the object is kept, into an option of that name.
//
// https://docs.snowflake.com/en/user-guide/dcm-projects/dcm-projects-files
func (p *Parser) parseDefinedState() []*ast.CopyOption {
	if !p.inDefine || !p.curWord("STARTED") && !p.curWord("SUSPENDED") {
		return nil
	}
	state := p.advance()
	return []*ast.CopyOption{{Name: strings.ToUpper(state.Str), Bare: true, Loc: state.Loc}}
}

// parseExecuteAsUserOption reads EXECUTE AS USER <user> into an option of that name.
func (p *Parser) parseExecuteAsUserOption() (*ast.CopyOption, error) {
	start := p.cur.Loc.Start
	if err := p.expectWords("EXECUTE", "AS", "USER"); err != nil {
		return nil, err
	}
	user, err := p.parseDottedName()
	if err != nil {
		return nil, err
	}
	return &ast.CopyOption{Name: "EXECUTE AS USER", Words: user, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}, nil
}

// parseTaskAfterList parses AFTER <predecessor> [ , <predecessor> , ... ]. The
// docs spell predecessors as strings while the corpus uses bare identifiers;
// parseObjectName covers both (a bare/quoted name). The AFTER keyword is
// consumed here.
func (p *Parser) parseTaskAfterList() ([]*ast.ObjectName, error) {
	if _, err := p.expect(kwAFTER); err != nil {
		return nil, err
	}
	var names []*ast.ObjectName
	for {
		name, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		names = append(names, name)
		if p.curIs(',') {
			p.advance() // consume ','
			continue
		}
		break
	}
	return names, nil
}

// ---------------------------------------------------------------------------
// ALTER TASK
// ---------------------------------------------------------------------------

// parseAlterTaskStmt parses ALTER TASK [ IF EXISTS ] <name> <action>.
// The ALTER keyword has already been consumed; cur is the TASK keyword.
//
//	RESUME | SUSPEND
//	{ ADD | REMOVE } AFTER <task> [ , ... ]
//	SET <options>
//	SET TAG <tag> = '<value>' [ , ... ]
//	UNSET TAG <tag> [ , ... ]
//	UNSET <property> [ , ... ]
//	MODIFY AS <sql>
//	MODIFY WHEN <boolean_expr>
//	REMOVE WHEN
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-task
func (p *Parser) parseAlterTaskStmt() (ast.Node, error) {
	altTok := p.advance() // consume TASK
	stmt := &ast.AlterTaskStmt{Loc: ast.Loc{Start: altTok.Loc.Start}}

	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	switch {
	case p.curIs(kwRESUME):
		p.advance()
		stmt.Action = ast.AlterTaskResume

	case p.curIs(kwSUSPEND):
		p.advance()
		stmt.Action = ast.AlterTaskSuspend

	case p.curIs(kwADD):
		p.advance() // consume ADD
		after, err := p.parseTaskAfterList()
		if err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterTaskAddAfter
		stmt.After = after

	case p.curIs(kwREMOVE):
		p.advance() // consume REMOVE
		if p.curIs(kwWHEN) {
			// REMOVE WHEN
			p.advance() // consume WHEN
			stmt.Action = ast.AlterTaskRemoveWhen
			break
		}
		after, err := p.parseTaskAfterList()
		if err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterTaskRemoveAfter
		stmt.After = after

	case p.atWords("SET", "EXECUTE", "AS", "USER"):
		p.advance() // consume SET
		var user *ast.CopyOption
		user, err = p.parseExecuteAsUserOption()
		stmt.Action = ast.AlterTaskSet
		stmt.Options = []*ast.CopyOption{user}
	case p.acceptWords("UNSET", "EXECUTE", "AS", "USER"):
		stmt.Action = ast.AlterTaskUnset
		stmt.UnsetProps = []string{"EXECUTE AS USER"}
	case p.curIs(kwSET):
		stmt.Action = ast.AlterTaskSet
		if stmt.Options, stmt.Tags, err = p.parseSet(true); stmt.Tags != nil {
			stmt.Action = ast.AlterTaskSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterTaskUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(true, true); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterTaskUnsetTag
		}
	case p.curIs(kwMODIFY):
		p.advance() // consume MODIFY
		switch {
		case p.curIs(kwAS):
			p.advance() // consume AS
			body, raw, err := p.parseEmbeddedBody()
			if err != nil {
				return nil, err
			}
			stmt.Action = ast.AlterTaskModifyAs
			stmt.Body = body
			stmt.BodyRaw = raw
		case p.curIs(kwWHEN):
			p.advance() // consume WHEN
			when, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			stmt.Action = ast.AlterTaskModifyWhen
			stmt.When = when
		default:
			return nil, p.syntaxErrorAtCur()
		}

	default:
		return nil, p.syntaxErrorAtCur()
	}

	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// CREATE ALERT
// ---------------------------------------------------------------------------

// parseCreateAlertStmt parses
//
//	CREATE [ OR REPLACE ] ALERT [ IF NOT EXISTS ] <name>
//	  [ [ WITH ] TAG ( … ) ]
//	  [ <config options> ]                     (WAREHOUSE / SCHEDULE / COMMENT / …)
//	  IF ( EXISTS ( <condition> ) )
//	  THEN <action>
//
// The CREATE keyword and OR REPLACE have been consumed; cur is the ALERT
// keyword. WAREHOUSE and SCHEDULE are NOT lifted out — WAREHOUSE is optional for
// serverless alerts and SCHEDULE's value grows — so all config is open-ended.
// IF / THEN are the structural anchors. The condition reuses parseQueryExpr; the
// action reuses parseEmbeddedBody (parseStmt + verbatim fallback).
//
// The page also gives CREATE [ OR REPLACE ] ALERT <name> CLONE <source> and
// CREATE ... ALERT <name> FROM TEMPLATE <template> [ [ WITH ] TAG ( ... ) ]
// [ <option> ... ], which take no condition or action.
// https://docs.snowflake.com/en/sql-reference/sql/create-alert
func (p *Parser) parseCreateAlertStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume ALERT

	stmt := &ast.CreateAlertStmt{
		OrReplace: orReplace,
		OrAlter:   orAlter,
		Loc:       ast.Loc{Start: start.Start},
	}

	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	// CREATE [ OR REPLACE ] ALERT <name> CLONE <source_alert>
	if p.curIs(kwCLONE) && !orAlter {
		p.advance() // consume CLONE
		if stmt.Clone, err = p.parseObjectName(); err != nil {
			return nil, err
		}
		if stmt.Options, err = p.parseProperties(); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}

	// CREATE ... ALERT <name> FROM TEMPLATE <template> [ [ WITH ] TAG ( ... ) ]
	//   [ <option> ... ]
	if p.curIs(kwFROM) && !(orAlter && stmt.IfNotExists) {
		p.advance() // consume FROM
		if err := p.expectWords("TEMPLATE"); err != nil {
			return nil, err
		}
		if stmt.Template, err = p.parseObjectName(); err != nil {
			return nil, err
		}
		if p.startsWithTags() {
			if stmt.Tags, err = p.parseWithTags(); err != nil {
				return nil, err
			}
		}
		if stmt.Options, err = p.parseProperties(); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}

	if p.startsWithTags() {
		if stmt.Tags, err = p.parseWithTags(); err != nil {
			return nil, err
		}
	}
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}

	stmt.Options = append(stmt.Options, p.parseDefinedState()...)

	// IF ( EXISTS ( <condition> ) ) THEN <action>.
	if _, err := p.expect(kwIF); err != nil {
		return nil, err
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwEXISTS); err != nil {
		return nil, err
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	cond, condRaw, err := p.parseAlertCondition()
	if err != nil {
		return nil, err
	}
	stmt.Condition = cond
	stmt.ConditionRaw = condRaw
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}

	if _, err := p.expect(kwTHEN); err != nil {
		return nil, err
	}

	action, actionRaw, err := p.parseEmbeddedBody()
	if err != nil {
		return nil, err
	}
	stmt.Action = action
	stmt.ActionRaw = actionRaw

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlertCondition parses the query inside IF(EXISTS(<condition>)). Per the
// docs the condition is a SELECT, SHOW, or CALL. SELECT/WITH reuse the shared
// query-expression parser; SHOW reuses parseShowStmt; any other condition
// (e.g. CALL, unsupported by parseStmt) is captured verbatim by consuming
// balanced tokens up to the closing ')' so the alert still parses. Returns the
// parsed node (nil for the verbatim case) and the verbatim condition text.
func (p *Parser) parseAlertCondition() (ast.Node, string, error) {
	condStartAbs := p.cur.Loc.Start

	switch {
	case p.startsCallWith():
		node, err := p.parseWithStmt()
		if err != nil {
			return nil, "", err
		}
		return node, p.srcSlice(condStartAbs, p.prev.Loc.End), nil
	case p.startsQuery(), p.curIs('('):
		node, err := p.parseQueryExpr()
		if err != nil {
			return nil, "", err
		}
		return node, p.srcSlice(condStartAbs, p.prev.Loc.End), nil
	case p.curIs(kwSHOW):
		node, err := p.parseShowStmt()
		if err != nil {
			return nil, "", err
		}
		return node, p.srcSlice(condStartAbs, p.prev.Loc.End), nil
	default:
		// CALL or any other condition: capture verbatim up to the matching ')'
		// that closes EXISTS( … ), tracking nested parens.
		raw := p.captureBalancedRaw(condStartAbs)
		return nil, raw, nil
	}
}

// captureBalancedRaw consumes tokens from the current position until the parser
// reaches the ')' that closes the paren level the caller is already inside (i.e.
// until nesting depth would go negative), without consuming that ')'. It returns
// the verbatim source text from startAbs to the end of the last consumed token.
// Used to capture an embedded condition (e.g. a CALL) that no available
// sub-parser handles, so the enclosing statement still parses cleanly.
func (p *Parser) captureBalancedRaw(startAbs int) string {
	depth := 0
	endAbs := startAbs
	for !p.curIs(tokEOF) {
		if p.curIs(')') && depth == 0 {
			break
		}
		switch {
		case p.curIs('('):
			depth++
		case p.curIs(')'):
			depth--
		}
		endAbs = p.cur.Loc.End
		p.advance()
	}
	return p.srcSlice(startAbs, endAbs)
}

// ---------------------------------------------------------------------------
// ALTER ALERT
// ---------------------------------------------------------------------------

// parseAlterAlertStmt parses ALTER ALERT [ IF EXISTS ] <name> <action>.
// The ALTER keyword has already been consumed; cur is the ALERT keyword.
//
//	RESUME | SUSPEND
//	SET <options>                              (WAREHOUSE = … | SCHEDULE = … | COMMENT = …)
//	UNSET <property> [ , ... ]                  (WAREHOUSE | SCHEDULE | COMMENT)
//	SET TAG <tag> = '<value>' [ , ... ]
//	UNSET TAG <tag> [ , ... ]
//	MODIFY CONDITION EXISTS ( <query> )
//	MODIFY ACTION <action>
//	FROM TEMPLATE <template> SET <option> [ ... ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-alert
func (p *Parser) parseAlterAlertStmt() (ast.Node, error) {
	altTok := p.advance() // consume ALERT
	stmt := &ast.AlterAlertStmt{Loc: ast.Loc{Start: altTok.Loc.Start}}

	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	switch {
	case p.curIs(kwRESUME):
		p.advance()
		stmt.Action = ast.AlterAlertResume

	case p.curIs(kwSUSPEND):
		p.advance()
		stmt.Action = ast.AlterAlertSuspend

	case p.curIs(kwFROM):
		// FROM TEMPLATE <template> SET <option> [ ... ]
		p.advance() // consume FROM
		if err := p.expectWords("TEMPLATE"); err != nil {
			return nil, err
		}
		tmpl, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(kwSET); err != nil {
			return nil, err
		}
		opts, err := p.parseSetProperties()
		if err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterAlertSet
		stmt.Template = tmpl
		stmt.Options = opts

	case p.curIs(kwSET):
		stmt.Action = ast.AlterAlertSet
		if stmt.Options, stmt.Tags, err = p.parseSet(false); stmt.Tags != nil {
			stmt.Action = ast.AlterAlertSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterAlertUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterAlertUnsetTag
		}
	case p.curIs(kwMODIFY):
		p.advance() // consume MODIFY
		switch {
		case p.curIs(kwCONDITION):
			// MODIFY CONDITION EXISTS ( <query> )
			p.advance() // consume CONDITION
			if _, err := p.expect(kwEXISTS); err != nil {
				return nil, err
			}
			if _, err := p.expect('('); err != nil {
				return nil, err
			}
			cond, condRaw, err := p.parseAlertCondition()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			stmt.Action = ast.AlterAlertModifyCondition
			stmt.Condition = cond
			stmt.ConditionRaw = condRaw
		case p.curIs(kwACTION):
			// MODIFY ACTION <action>
			p.advance() // consume ACTION
			action, raw, err := p.parseEmbeddedBody()
			if err != nil {
				return nil, err
			}
			stmt.Action = ast.AlterAlertModifyAction
			stmt.ActionBody = action
			stmt.ActionRaw = raw
		default:
			return nil, p.syntaxErrorAtCur()
		}

	default:
		return nil, p.syntaxErrorAtCur()
	}

	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

// parseEmbeddedBody parses the statement that a TASK runs (AS <sql>) or an ALERT
// does (THEN <action>), a Snowflake Scripting block included. It returns the
// statement and its source text.
func (p *Parser) parseEmbeddedBody() (ast.Node, string, error) {
	start := p.cur.Loc.Start
	body, err := p.parseTopStmt()
	if err != nil {
		return nil, "", err
	}
	return body, p.srcSlice(start, p.prev.Loc.End), nil
}

// parserSnapshot captures enough Parser state to roll back a speculative parse
// (used where only the end of a form tells it from another). The Lexer is a value-copyable struct (string + int
// cursors + an error slice), so a shallow copy plus the buffered-token and
// error-length fields fully restores the position.
type parserSnapshot struct {
	lexer     Lexer
	cur       Token
	prev      Token
	nextBuf   Token
	hasNext   bool
	numErrors int
}

// snapshot records the current Parser state for a later restore.
func (p *Parser) snapshot() parserSnapshot {
	return parserSnapshot{
		lexer:     *p.lexer,
		cur:       p.cur,
		prev:      p.prev,
		nextBuf:   p.nextBuf,
		hasNext:   p.hasNext,
		numErrors: len(p.errors),
	}
}

// restore rolls the Parser back to a previously captured snapshot, discarding
// any tokens consumed and any errors appended since.
func (p *Parser) restore(s parserSnapshot) {
	*p.lexer = s.lexer
	p.cur = s.cur
	p.prev = s.prev
	p.nextBuf = s.nextBuf
	p.hasNext = s.hasNext
	p.errors = p.errors[:s.numErrors]
}
