package parser

import "strings"

// Databricks SQL scripting beyond Spark's: cursors, conditions and their
// diagnostics, and transactions. Each function names its page of
// https://docs.databricks.com/aws/en/sql/language-manual/.

// The parts of a compound body, in the order they must come
// (control-flow/compound-stmt).
const (
	phaseVariables = iota // variables and conditions
	phaseCursors
	phaseHandlers
	phaseStatements
)

// matchAtomic consumes [NOT] ATOMIC after BEGIN.
func (p *Parser) matchAtomic() {
	if !p.matchWords("NOT", "ATOMIC") && p.cur().Kind == kwATOMIC && p.peek(1).Kind != tokColon {
		p.advance()
	}
}

// atTransaction reports whether BEGIN [TRANSACTION | WORK], COMMIT or
// ROLLBACK is the whole statement here (sql-ref-syntax-txn-begin-transaction
// and its siblings). The workspace refuses START TRANSACTION.
func (p *Parser) atTransaction() bool {
	option := func(offset int) bool {
		if p.isStatementEndAt(offset) {
			return true
		}
		return (isWord(p.peek(offset), "TRANSACTION") || isWord(p.peek(offset), "WORK")) && p.isStatementEndAt(offset+1)
	}
	switch p.cur().Kind {
	case kwBEGIN:
		return !p.isStatementEndAt(1) && option(1)
	case kwCOMMIT, kwROLLBACK:
		return option(1)
	}
	return false
}

func (p *Parser) parseTransaction() Statement {
	start := p.cur().Start
	for !p.isStatementEnd() {
		p.advance()
	}
	return p.stmtFrom(start, StmtTransaction, "", "")
}

// isDeclareCursorAhead reports whether DECLARE name [sensitivity] CURSOR comes
// next.
func (p *Parser) isDeclareCursorAhead() bool {
	cp := p.save()
	defer p.restore(cp)
	if !p.match(kwDECLARE) {
		return false
	}
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return false
	}
	p.matchAnyWord("ASENSITIVE", "INSENSITIVE")
	return p.atWords("CURSOR", "FOR")
}

// parseDeclareCursor parses DECLARE name CURSOR FOR query [FOR READ ONLY]
// (control-flow/compound-stmt).
func (p *Parser) parseDeclareCursor() error {
	if err := p.expectWords("DECLARE"); err != nil {
		return err
	}
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return err
	}
	p.matchAnyWord("ASENSITIVE", "INSENSITIVE")
	if err := p.expectWords("CURSOR", "FOR"); err != nil {
		return err
	}
	if _, err := p.parseQuery(); err != nil {
		return err
	}
	if p.matchWords("FOR") {
		return p.expectWords("READ", "ONLY")
	}
	return nil
}

// parseScriptOnlyStatement parses the statements that only a script holds. It
// reports false when none of them comes next.
func (p *Parser) parseScriptOnlyStatement() (bool, error) {
	switch {
	case p.matchWords("OPEN"):
		return true, p.parseOpen()
	case p.matchWords("FETCH"):
		return true, p.parseFetch()
	case p.matchWords("CLOSE"):
		_, err := p.parseMultipartIdentifier()
		return true, err
	case p.matchWords("SIGNAL"):
		return true, p.parseSignal()
	case p.matchWords("RESIGNAL"):
		if !p.inHandler {
			return true, p.errorf("RESIGNAL is only allowed in a handler's block")
		}
		return true, nil
	case p.matchWords("GET", "DIAGNOSTICS"):
		return true, p.parseGetDiagnostics()
	}
	return false, nil
}

// parseCursorStatement parses the statements of a script that the workspace
// also takes on their own: DECLARE CURSOR, OPEN, FETCH, CLOSE and GET
// DIAGNOSTICS.
func (p *Parser) parseCursorStatement() (Statement, error) {
	start := p.cur().Start
	if p.cur().Kind == kwDECLARE {
		if err := p.parseDeclareCursor(); err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtCursor, "", ""), nil
	}
	kind := StmtCursor
	if p.atWords("GET") {
		kind = StmtSet
	}
	if _, err := p.parseScriptOnlyStatement(); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, kind, "", ""), nil
}

// parseOpen: control-flow/open-stmt.
func (p *Parser) parseOpen() error {
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	if !p.match(kwUSING) {
		return nil
	}
	_, err := p.parseNamedExpressionSeq()
	return err
}

// parseFetch: control-flow/fetch-stmt.
func (p *Parser) parseFetch() error {
	if err := p.firstOf(
		func() error {
			p.matchWords("NEXT")
			if _, err := p.expect(kwFROM); err != nil {
				return err
			}
			_, err := p.parseMultipartIdentifier()
			return p.beforeInto(err)
		},
		func() error {
			_, err := p.parseMultipartIdentifier()
			return p.beforeInto(err)
		},
	); err != nil {
		return err
	}
	p.advance() // INTO
	_, err := p.parseMultipartIdentifierList()
	return err
}

func (p *Parser) beforeInto(err error) error {
	if err == nil && p.cur().Kind != kwINTO {
		return p.errorf("expected INTO, got %q", p.cur().Text)
	}
	return err
}

// parseSignal: control-flow/signal-stmt.
func (p *Parser) parseSignal() error {
	named := false
	if p.cur().Kind == kwSQLSTATE && (p.peek(1).Kind == kwVALUE || p.peek(1).Kind == tokString || p.peek(1).Kind == tokDoubleQuoted) {
		p.advance()
		p.match(kwVALUE)
		if !p.isStringLit() {
			return p.errorf("expected SQLSTATE string literal, got %q", p.cur().Text)
		}
		tok := p.cur()
		if !validateSQLState(unquoteStringLit(tok.Text)) {
			return p.errorf("invalid SQLSTATE value %s", tok.Text)
		}
		p.advance()
	} else {
		named = true
		name, err := p.parseMultipartIdentifier()
		if err != nil {
			return err
		}
		if !p.hasConditionInScope(normalizeIdentName(name)) && !isBuiltinSparkErrorCondition(name) {
			return p.errorf("condition %q is not declared", name)
		}
	}
	if !p.match(kwSET) {
		return nil
	}
	if !p.matchWords("MESSAGE_TEXT") {
		if !named || !p.matchWords("MESSAGE_ARGUMENTS") {
			return p.errorf("unexpected token %q after SET in SIGNAL", p.cur().Text)
		}
	}
	if _, err := p.expect(tokEq); err != nil {
		return err
	}
	_, err := p.parseExpression()
	return err
}

// parseGetDiagnostics: control-flow/get-diagnostics-stmt.
func (p *Parser) parseGetDiagnostics() error {
	items := []string{"ROW_COUNT", "TRANSACTION_ACTIVE"}
	if p.matchWords("CONDITION", "1") {
		if !p.inHandler {
			return p.errorf("GET DIAGNOSTICS CONDITION is only allowed in a handler's block")
		}
		items = []string{"MESSAGE_TEXT", "RETURNED_SQLSTATE", "MESSAGE_ARGUMENTS", "CONDITION_IDENTIFIER", "LINE_NUMBER"}
	}
	for {
		if _, err := p.parseMultipartIdentifier(); err != nil {
			return err
		}
		if _, err := p.expect(tokEq); err != nil {
			return err
		}
		if !p.matchAnyWord(items...) {
			return p.errorf("expected one of %s, got %q", strings.Join(items, ", "), p.cur().Text)
		}
		if !p.match(tokComma) {
			return nil
		}
	}
}
