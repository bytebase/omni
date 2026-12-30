package parser

// Databricks routines beyond Spark's SQL functions: functions in Python and
// other languages, and procedures. Each function names its page of
// https://docs.databricks.com/aws/en/sql/language-manual/.

// parseExternalFunctionTail parses what follows the parameters of a function
// written in another language (sql-ref-syntax-ddl-create-sql-function): its
// characteristics in any order, each once, then AS and a dollar-quoted body in
// Python. A Java or Scala function names its code by HANDLER and ENVIRONMENT.
func (p *Parser) parseExternalFunctionTail() error {
	seen := clauseSet{}
	isJVM, returnsTable := false, false
	for p.cur().Kind != kwAS && !p.isStatementEnd() {
		var clause string
		var parse func() error
		switch {
		case p.atWords("RETURNS") && p.peek(1).Kind != kwNULL:
			clause = "RETURNS"
			parse = func() error {
				p.advance()
				if !p.matchWords("TABLE") {
					return p.parseDataType()
				}
				returnsTable = true
				if !p.match(tokLParen) {
					return nil
				}
				if _, err := p.parseColTypeList(); err != nil {
					return err
				}
				_, err := p.expect(tokRParen)
				return err
			}
		case p.atWords("LANGUAGE"):
			clause = "LANGUAGE"
			parse = func() error {
				p.advance()
				isJVM = p.matchAnyWord("JAVA", "SCALA")
				if !isJVM && !p.matchAnyWord("PYTHON") {
					return p.errorf("unsupported LANGUAGE %q of a function", p.cur().Text)
				}
				return nil
			}
		case p.atWords("DETERMINISTIC"), p.atWords("NOT", "DETERMINISTIC"):
			clause = "DETERMINISTIC"
			parse = func() error {
				p.matchWords("NOT")
				return p.expectWords("DETERMINISTIC")
			}
		case p.atWords("COMMENT"):
			clause, parse = "COMMENT", p.parseCommentSpec
		case p.atWords("CONTAINS", "SQL"), p.atWords("READS", "SQL"):
			clause = "SQL data access"
			parse = func() error {
				if p.matchWords("CONTAINS", "SQL") {
					return nil
				}
				return p.expectWords("READS", "SQL", "DATA")
			}
		case p.atWords("PARAMETER", "STYLE"):
			clause = "PARAMETER STYLE"
			parse = func() error { return p.expectWords("PARAMETER", "STYLE", "PANDAS") }
		case p.atWords("HANDLER"):
			clause = "HANDLER"
			parse = func() error {
				p.advance()
				return p.parseStringLit()
			}
		case p.atWords("ENVIRONMENT"):
			clause = "ENVIRONMENT"
			parse = func() error {
				p.advance()
				return p.parsePropertyList()
			}
		case p.atWords("CREDENTIALS"):
			clause, parse = "CREDENTIALS", p.parseFunctionCredentials
		case p.atWords("SECRETS"):
			clause, parse = "SECRETS", p.parseFunctionSecrets
		default:
			return p.errorf("unexpected token %q in CREATE FUNCTION", p.cur().Text)
		}
		if err := p.once(seen, clause); err != nil {
			return err
		}
		if err := parse(); err != nil {
			return err
		}
	}
	if !seen["LANGUAGE"] {
		return p.errorf("a function with a dollar-quoted body needs a LANGUAGE")
	}
	if isJVM {
		if !seen["HANDLER"] || !seen["ENVIRONMENT"] {
			return p.errorf("a Java or Scala function needs a HANDLER and an ENVIRONMENT")
		}
		for _, clause := range []string{"CREDENTIALS", "PARAMETER STYLE", "SQL data access"} {
			if seen[clause] {
				return p.errorf("%s is not supported for a Java or Scala function", clause)
			}
		}
		return nil // before AS, which it does not take
	}
	if returnsTable && !seen["HANDLER"] {
		return p.errorf("a Python function that returns a table needs a HANDLER")
	}
	if seen["PARAMETER STYLE"] && !seen["HANDLER"] {
		return p.errorf("PARAMETER STYLE PANDAS needs a HANDLER")
	}
	if _, err := p.expect(kwAS); err != nil {
		return err
	}
	return p.parseDollarQuoted()
}

// parseFunctionCredentials parses CREDENTIALS (name [DEFAULT | AS alias], ...).
func (p *Parser) parseFunctionCredentials() error {
	p.advance()
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if p.match(tokRParen) {
		return nil
	}
	for {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
		if !p.match(kwDEFAULT) && p.match(kwAS) {
			if _, err := p.parseErrorCapturingIdentifier(); err != nil {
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

// parseFunctionSecrets parses SECRETS (catalog.schema.key, ...).
func (p *Parser) parseFunctionSecrets() error {
	p.advance()
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	for {
		name, err := p.parseMultipartIdentifier()
		if err != nil {
			return err
		}
		if !isPartCount(name, 3) {
			return p.errorf("a secret must have a three-part name, got %q", name)
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseCreateProcedure parses CREATE PROCEDURE from PROCEDURE on
// (sql-ref-syntax-ddl-create-procedure). The page makes SQL SECURITY INVOKER
// one of the characteristics; the workspace requires one of the two.
func (p *Parser) parseCreateProcedure(start int, orReplace bool) (Statement, error) {
	if err := p.expectWords("PROCEDURE"); err != nil {
		return nil, err
	}
	if p.matchIfNotExists() && orReplace {
		return nil, p.errorf("CREATE OR REPLACE PROCEDURE cannot specify IF NOT EXISTS")
	}
	target, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	if !p.match(tokRParen) {
		for {
			if err := p.parseProcedureParameter(); err != nil {
				return nil, err
			}
			if !p.match(tokComma) {
				break
			}
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	}
	seen := clauseSet{}
	for {
		var clause string
		var parse func() error
		switch {
		case p.atWords("LANGUAGE"):
			clause = "LANGUAGE"
			parse = func() error { return p.expectWords("LANGUAGE", "SQL") }
		case p.atWords("SQL", "SECURITY"):
			clause = "SQL SECURITY"
			parse = func() error {
				p.matchWords("SQL", "SECURITY")
				if !p.matchAnyWord("INVOKER", "DEFINER") {
					return p.errorf("expected INVOKER or DEFINER, got %q", p.cur().Text)
				}
				return nil
			}
		case p.atWords("NOT", "DETERMINISTIC"):
			clause = "DETERMINISTIC"
			parse = func() error { return p.expectWords("NOT", "DETERMINISTIC") }
		case p.atWords("COMMENT"):
			clause, parse = "COMMENT", p.parseCommentSpec
		case p.atWords("DEFAULT", "COLLATION"):
			clause, parse = "DEFAULT COLLATION", p.parseCollationSpec
		case p.atWords("MODIFIES"):
			clause = "SQL data access"
			parse = func() error { return p.expectWords("MODIFIES", "SQL", "DATA") }
		}
		if clause == "" {
			break
		}
		if err := p.once(seen, clause); err != nil {
			return nil, err
		}
		if err := parse(); err != nil {
			return nil, err
		}
	}
	if !seen["SQL SECURITY"] {
		return nil, p.errorf("CREATE PROCEDURE requires SQL SECURITY")
	}
	p.match(kwAS)
	prev := p.scriptScopes
	p.scriptScopes = nil
	err = p.parseBeginEndCompoundBlock()
	p.scriptScopes = prev
	if err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtCreateProcedure, "", target), nil
}

// parseProcedureParameter parses [IN | OUT | INOUT] name type [NOT NULL]
// [DEFAULT expression] [COMMENT 'comment'].
func (p *Parser) parseProcedureParameter() error {
	return p.firstOf(
		func() error {
			output := p.matchAnyWord("OUT", "INOUT")
			if !output && !p.matchWords("IN") {
				return p.errorf("expected IN, OUT or INOUT")
			}
			return p.parseRoutineParameter(!output)
		},
		func() error { return p.parseRoutineParameter(true) },
	)
}

func (p *Parser) parseRoutineParameter(allowDefault bool) error {
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return err
	}
	if err := p.parseDataType(); err != nil {
		return err
	}
	seen := clauseSet{}
	for {
		var clause string
		var parse func() error
		switch {
		case p.atWords("NOT", "NULL"):
			clause = "NOT NULL"
			parse = func() error { return p.expectWords("NOT", "NULL") }
		case allowDefault && p.cur().Kind == kwDEFAULT:
			clause, parse = "DEFAULT", p.parseDefaultExpression
		case p.cur().Kind == kwCOMMENT:
			clause, parse = "COMMENT", p.parseCommentSpec
		default:
			return nil
		}
		if err := p.once(seen, clause); err != nil {
			return err
		}
		if err := parse(); err != nil {
			return err
		}
	}
}
