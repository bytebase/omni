package parser

import (
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// parseCreateTriggerStmt parses a CREATE TRIGGER statement.
//
// Ref: plsql_trigger_source and trigger_definition in OceanBase's
// src/pl/parser/pl_parser_mysql_mode.y (v4.3.5_CE_BP6, lines 1165 to 1199), where every
// name is an sp_name:
//
//	CREATE [DEFINER = user] TRIGGER [IF NOT EXISTS] sp_name
//	    trigger_time trigger_event
//	    ON sp_name FOR EACH ROW
//	    [{FOLLOWS | PRECEDES} sp_name]
//	    trigger_body
func (p *Parser) parseCreateTriggerStmt(start int) (*nodes.CreateTriggerStmt, error) {
	p.advance() // consume TRIGGER

	// Completion: after CREATE TRIGGER, identifier context.
	p.checkCursor()
	if p.collectMode() {
		// No specific candidates — user defines a new trigger name.
		return nil, &ParseError{Message: "collecting"}
	}

	stmt := &nodes.CreateTriggerStmt{Loc: nodes.Loc{Start: start}}

	// IF NOT EXISTS
	// IF must be followed by NOT EXISTS: no grammar of OceanBase's reads IF alone here.
	ifNotExists, err := p.parseOptIfNotExists()
	if err != nil {
		return nil, err
	}
	stmt.IfNotExists = ifNotExists

	// Trigger name, with its database or without. The migration generator writes the
	// database, and OceanBase stores the statement as it was written.
	schema, name, err := p.parseSpName()
	if err != nil {
		return nil, err
	}
	stmt.Schema = schema
	stmt.Name = name

	// Completion: after trigger name, offer BEFORE/AFTER.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwBEFORE)
		p.addTokenCandidate(kwAFTER)
		return nil, &ParseError{Message: "collecting"}
	}

	// trigger_time: BEFORE | AFTER
	switch p.cur.Type {
	case kwBEFORE:
		stmt.Timing = "BEFORE"
		p.advance()
	case kwAFTER:
		stmt.Timing = "AFTER"
		p.advance()
	default:
		return nil, p.syntaxErrorAtCur()
	}

	// Completion: after BEFORE/AFTER, offer INSERT/UPDATE/DELETE.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwINSERT)
		p.addTokenCandidate(kwUPDATE)
		p.addTokenCandidate(kwDELETE)
		return nil, &ParseError{Message: "collecting"}
	}

	// trigger_event: INSERT | UPDATE | DELETE
	switch p.cur.Type {
	case kwINSERT:
		stmt.Event = "INSERT"
		p.advance()
	case kwUPDATE:
		stmt.Event = "UPDATE"
		p.advance()
	case kwDELETE:
		stmt.Event = "DELETE"
		p.advance()
	default:
		return nil, p.syntaxErrorAtCur()
	}

	// ON tbl_name
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}

	// Completion: after ON, offer table_ref.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("table_ref")
		return nil, &ParseError{Message: "collecting"}
	}

	ref, err := p.parseTableRef()
	if err != nil {
		return nil, err
	}
	stmt.Table = ref

	// FOR EACH ROW
	if _, err := p.expect(kwFOR); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwEACH); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwROW); err != nil {
		return nil, err
	}

	// Optional trigger_order: { FOLLOWS | PRECEDES } other_trigger_name
	if p.cur.Type == kwFOLLOWS || p.cur.Type == kwPRECEDES {
		follows := p.cur.Type == kwFOLLOWS
		orderStart := p.pos()
		p.advance()
		trigSchema, trigName, err := p.parseSpName()
		if err != nil {
			return nil, err
		}
		stmt.Order = &nodes.TriggerOrder{
			Loc:         nodes.Loc{Start: orderStart, End: p.prev.End},
			Follows:     follows,
			Schema:      trigSchema,
			TriggerName: trigName,
		}
	}

	// Trigger body — parse via the grammar.
	bodyStart := p.pos()
	body, err := p.parseProgramBody(p.parseCompoundStmtOrStmt)
	if err != nil {
		return nil, err
	}
	bodyEnd := p.pos()
	stmt.Body = body
	stmt.BodyText = p.inputText(bodyStart, bodyEnd)

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseCreateEventStmt parses a CREATE EVENT statement.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/create-event.html
//
//	CREATE [DEFINER = user] EVENT [IF NOT EXISTS] event_name
//	    ON SCHEDULE schedule
//	    [ON COMPLETION [NOT] PRESERVE]
//	    [ENABLE | DISABLE | DISABLE ON SLAVE]
//	    [COMMENT 'string']
//	    DO event_body
func (p *Parser) parseCreateEventStmt(start int) (*nodes.CreateEventStmt, error) {
	p.advance() // consume EVENT

	// Completion: after CREATE EVENT, identifier context.
	p.checkCursor()
	if p.collectMode() {
		// No specific candidates — user defines a new event name.
		return nil, &ParseError{Message: "collecting"}
	}

	stmt := &nodes.CreateEventStmt{Loc: nodes.Loc{Start: start}}

	// IF NOT EXISTS
	// IF must be followed by NOT EXISTS: no grammar of OceanBase's reads IF alone here.
	ifNotExists, err := p.parseOptIfNotExists()
	if err != nil {
		return nil, err
	}
	stmt.IfNotExists = ifNotExists

	// Event name
	name, _, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	// ON SCHEDULE
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwSCHEDULE); err != nil {
		return nil, err
	}

	// Completion: after ON SCHEDULE, offer AT/EVERY keywords.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwAT)
		return nil, &ParseError{Message: "collecting"}
	}

	sched, err := p.parseEventSchedule()
	if err != nil {
		return nil, err
	}
	stmt.Schedule = sched

	// Optional: ON COMPLETION [NOT] PRESERVE
	if p.cur.Type == kwON {
		next := p.peekNext()
		if next.Type == kwCOMPLETION {
			p.advance() // ON
			p.advance() // COMPLETION
			if _, ok := p.match(kwNOT); ok {
				stmt.OnCompletion = "NOT PRESERVE"
			} else {
				stmt.OnCompletion = "PRESERVE"
			}
			if _, err := p.expect(kwPRESERVE); err != nil {
				return nil, err
			}
		}
	}

	// Optional: ENABLE | DISABLE [ON SLAVE]
	if p.cur.Type == kwENABLE {
		stmt.Enable = "ENABLE"
		p.advance()
	} else if p.cur.Type == kwDISABLE {
		stmt.Enable = "DISABLE"
		p.advance()
		if p.cur.Type == kwON {
			next := p.peekNext()
			if next.Type == kwSLAVE {
				p.advance()
				p.advance()
				stmt.Enable = "DISABLE ON SLAVE"
			}
		}
	}

	// Optional: COMMENT 'string'
	if p.cur.Type == kwCOMMENT {
		p.advance()
		if p.cur.Type != tokSCONST {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Comment = p.cur.Str
		p.advance()
	}

	// DO event_body
	if _, err := p.expect(kwDO); err != nil {
		return nil, err
	}

	bodyStart := p.pos()
	body, err := p.parseProgramBody(p.parseEventBody)
	if err != nil {
		return nil, err
	}
	bodyEnd := p.pos()
	stmt.Body = body
	stmt.BodyText = p.inputText(bodyStart, bodyEnd)

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseEventBody parses event_body: one SQL statement or CALL, or BEGIN ... END around SQL
// statements. OceanBase stores the statements and runs each on its own, so the body holds
// none of a stored program's: a DECLARE, an IF, a label or a RETURN there is a 1064, where
// MySQL takes a compound statement.
//
// Ref: event_body and event_body_stmts in src/pl/parser/pl_parser_mysql_mode.y
// (v4.3.5_CE_BP6, lines 2229-2278).
func (p *Parser) parseEventBody() (nodes.Node, error) {
	if p.cur.Type != kwBEGIN {
		return p.parseEventStmt(false)
	}
	block := &nodes.BeginEndBlock{Loc: nodes.Loc{Start: p.pos()}}
	p.advance() // consume BEGIN
	for p.cur.Type != kwEND || len(block.Stmts) == 0 {
		stmt, err := p.parseEventStmt(true)
		if err != nil {
			return nil, err
		}
		block.Stmts = append(block.Stmts, stmt)
		if err := p.expectStoredProgramStmtTerminator(); err != nil {
			return nil, err
		}
	}
	p.advance() // consume END
	block.Loc.End = p.prev.End
	return block, nil
}

// parseEventStmt parses one statement of an event body, which is a CALL only where the body
// has no BEGIN.
func (p *Parser) parseEventStmt(inBlock bool) (nodes.Node, error) {
	start := p.cur
	stmt, err := p.parseCompoundStmtOrStmt()
	if err != nil {
		return nil, err
	}
	switch stmt.(type) {
	case *nodes.BeginEndBlock, *nodes.IfStmt, *nodes.CaseStmtNode, *nodes.WhileStmt, *nodes.RepeatStmt, *nodes.LoopStmt,
		*nodes.DeclareVarStmt, *nodes.DeclareConditionStmt, *nodes.DeclareCursorStmt, *nodes.DeclareHandlerStmt,
		*nodes.OpenCursorStmt, *nodes.FetchCursorStmt, *nodes.CloseCursorStmt,
		*nodes.LeaveStmt, *nodes.IterateStmt, *nodes.ReturnStmt,
		*nodes.SignalStmt, *nodes.ResignalStmt, *nodes.DoStmt:
		return nil, p.syntaxErrorAtTok(start)
	case *nodes.CallStmt:
		if inBlock {
			return nil, p.syntaxErrorAtTok(start)
		}
	}
	return stmt, nil
}

// parseEventSchedule parses an event schedule.
//
//	AT timestamp [+ INTERVAL interval] ...
//	EVERY interval [STARTS timestamp] [ENDS timestamp]
func (p *Parser) parseEventSchedule() (*nodes.EventSchedule, error) {
	start := p.pos()
	sched := &nodes.EventSchedule{Loc: nodes.Loc{Start: start}}

	if p.cur.Type == kwAT {
		p.advance()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		sched.At = expr
	} else if p.cur.Type == kwEVERY {
		p.advance()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		sched.Every = expr
		// Consume optional interval unit (HOUR, DAY, MINUTE, SECOND, WEEK, MONTH, YEAR, QUARTER)
		// Consume optional interval unit (HOUR, DAY, MINUTE, SECOND, WEEK, MONTH, YEAR, QUARTER)
		if isIntervalUnitToken(p.cur) {
			p.advance()
		}

		// Optional STARTS
		if p.cur.Type == kwSTARTS {
			p.advance()
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if expr == nil {
				return nil, p.syntaxErrorAtCur()
			}
			sched.Starts = expr
		}

		// Optional ENDS
		if p.cur.Type == kwENDS {
			p.advance()
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if expr == nil {
				return nil, p.syntaxErrorAtCur()
			}
			sched.Ends = expr
		}
	} else {
		// ev_schedule_time starts with AT or EVERY.
		return nil, p.syntaxErrorAtCur()
	}

	sched.Loc.End = p.prev.End
	sched.RawText = strings.TrimSpace(p.inputText(start, sched.Loc.End))
	return sched, nil
}

// isIntervalUnitToken returns true if the token represents a MySQL interval unit keyword.
func isIntervalUnitToken(tok Token) bool {
	switch tok.Type {
	case kwYEAR, kwHOUR, kwDAY, kwMINUTE, kwSECOND, kwWEEK, kwMONTH, kwQUARTER,
		kwHOUR_MINUTE, kwHOUR_SECOND, kwHOUR_MICROSECOND,
		kwDAY_HOUR, kwDAY_MINUTE, kwDAY_SECOND, kwDAY_MICROSECOND,
		kwMINUTE_SECOND, kwMINUTE_MICROSECOND, kwSECOND_MICROSECOND:
		return true
	}
	if tok.Type == tokIDENT {
		switch strings.ToUpper(tok.Str) {
		case "HOUR", "DAY", "MINUTE", "SECOND", "WEEK", "MONTH", "QUARTER",
			"HOUR_MINUTE", "HOUR_SECOND", "DAY_HOUR", "DAY_MINUTE", "DAY_SECOND",
			"YEAR_MONTH", "MINUTE_SECOND":
			return true
		}
	}
	return false
}
