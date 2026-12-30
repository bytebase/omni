package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Objects around sharing and governance, read as ast.ObjectStmt: EXTERNAL
// CONSUMER (with its programmatic access tokens), CONTACT, MULTI PARTY
// APPROVAL POLICY and RESTRICTED SESSION SCOPE (RSS)
// ---------------------------------------------------------------------------

func init() {
	registerObject(&objectForm{
		words:  []string{"EXTERNAL", "CONSUMER"},
		create: parseCreateExternalConsumer,
		alter:  parseAlterExternalConsumer,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-external-consumer
		drop: true,
		mods: modOrReplace,
	})
	registerObject(&objectForm{
		words:  []string{"CONTACT"},
		create: parseCreateContact,
		alter:  parseAlterContact,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-contact
		drop: true,
		mods: modOrReplace,
	})
	registerObject(&objectForm{
		words:  []string{"MULTI", "PARTY", "APPROVAL", "POLICY"},
		create: parseObjectAsBody,
		alter:  parseAlterMultiPartyApprovalPolicy,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-multi-party-approval-policy
		drop: true,
		mods: modOrReplace,
	})
	for _, words := range [][]string{{"RESTRICTED", "SESSION", "SCOPE"}, {"RSS"}} {
		registerObject(&objectForm{
			words:  words,
			create: parseCreateRestrictedSessionScope,
			mods:   modsObject, // the page writes no OR REPLACE, and the server takes it
			alter:  parseAlterRestrictedSessionScope,
			// https://docs.snowflake.com/en/sql-reference/sql/drop-restricted-session-scope
			drop: true,
		})
	}
}

// parseCreateExternalConsumer reads what follows the name of
//
//	CREATE [ OR REPLACE ] EXTERNAL CONSUMER [ IF NOT EXISTS ] <name>
//	  [ REGION = '<region>' ] [ COMMENT = '<string>' ] [ EMAIL = '<email>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-external-consumer
func parseCreateExternalConsumer(p *Parser, s *ast.ObjectStmt) error {
	_, err := p.parseObjectProperties(s, "", false)
	return err
}

// parseAlterExternalConsumer reads what follows the name of
//
//	ALTER EXTERNAL CONSUMER [ IF EXISTS ] <name> SET { COMMENT = '<string>' | EMAIL = '<email>' } [ ... ]
//	ALTER EXTERNAL CONSUMER [ IF EXISTS ] <name> UNSET { COMMENT | EMAIL } [ , ... ]
//	ALTER EXTERNAL CONSUMER [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER EXTERNAL CONSUMER <name> ADD <pat> [ IF NOT EXISTS ] <token_name>
//	  [ DAYS_TO_EXPIRY = <integer> ] [ COMMENT = '<string>' ]
//	ALTER EXTERNAL CONSUMER <name> MODIFY <pat> [ IF EXISTS ] <token_name>
//	  [ SET { DAYS_TO_EXPIRY = <integer> | COMMENT = '<string>' } [ ... ] ] [ UNSET COMMENT ]
//	ALTER EXTERNAL CONSUMER [ IF EXISTS ] <name> REMOVE <pat> [ IF EXISTS ] <token_name>
//	ALTER EXTERNAL CONSUMER <name> ROTATE <pat> [ IF EXISTS ] <token_name>
//	  [ EXPIRE_ROTATED_TOKEN_AFTER_HOURS = <integer> ]
//
// where <pat> is PROGRAMMATIC ACCESS TOKEN or PAT. A token action is a clause
// of its keywords as written (ADD PAT, MODIFY PROGRAMMATIC ACCESS TOKEN IF
// EXISTS, ...) holding the token's name; its properties follow as a run (ADD,
// ROTATE) or as SET and UNSET clauses (MODIFY).
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-external-consumer
// https://docs.snowflake.com/en/sql-reference/sql/alter-external-consumer-add-programmatic-access-token
// https://docs.snowflake.com/en/sql-reference/sql/alter-external-consumer-modify-programmatic-access-token
// https://docs.snowflake.com/en/sql-reference/sql/alter-external-consumer-remove-programmatic-access-token
// https://docs.snowflake.com/en/sql-reference/sql/alter-external-consumer-rotate-programmatic-access-token
func parseAlterExternalConsumer(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	for _, verb := range []string{"ADD", "MODIFY", "REMOVE", "ROTATE"} {
		if !p.curWord(verb) {
			continue
		}
		next := p.peekNext()
		if !isWordToken(next, "PAT") && !isWordToken(next, "PROGRAMMATIC") {
			break
		}
		return p.parseExternalConsumerToken(s, verb, start)
	}
	return p.parseAlterObjectActions(s, actSet|actUnset|actRename)
}

// parseExternalConsumerToken reads a token action of ALTER EXTERNAL
// CONSUMER. cur is verb (ADD, MODIFY, REMOVE or ROTATE), which start begins.
func (p *Parser) parseExternalConsumerToken(s *ast.ObjectStmt, verb string, start int) error {
	p.advance() // consume verb
	keywords := verb + " PAT"
	if !p.acceptWords("PAT") {
		if err := p.expectWords("PROGRAMMATIC", "ACCESS", "TOKEN"); err != nil {
			return err
		}
		keywords = verb + " PROGRAMMATIC ACCESS TOKEN"
	}
	if verb == "ADD" {
		ifNotExists := false
		if err := p.parseIfNotExists(&ifNotExists); err != nil {
			return err
		}
		if ifNotExists {
			keywords += " IF NOT EXISTS"
		}
	} else {
		ifExists := false
		if err := p.parseIfExists(&ifExists); err != nil {
			return err
		}
		if ifExists {
			keywords += " IF EXISTS"
		}
	}
	name, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, keywords, start).Names = []*ast.ObjectName{name}
	switch verb {
	case "ADD", "ROTATE":
		_, err := p.parseObjectProperties(s, "", false)
		return err
	case "MODIFY":
		ok, err := p.parseObjectAlterCommon(s, actSet|actUnset)
		if err != nil {
			return err
		}
		if !ok {
			return p.syntaxErrorAtCur()
		}
		if s.Clauses[len(s.Clauses)-1].Keywords == "SET" && p.curIs(kwUNSET) {
			return p.parseAlterObjectActions(s, actUnset)
		}
	}
	return nil
}

// parseCreateContact reads what follows the name of
//
//	CREATE [ OR REPLACE ] CONTACT [ IF NOT EXISTS ] <name>
//	  [ { USERS = ( '<user_name>' [ , ... ] ) | EMAIL_DISTRIBUTION_LIST = '<email>'
//	    | URL = '<url>' } ]
//	  [ COMMENT = '<string>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-contact
func parseCreateContact(p *Parser, s *ast.ObjectStmt) error {
	_, err := p.parseObjectProperties(s, "", false)
	return err
}

// parseAlterContact reads what follows the name of
//
//	ALTER CONTACT [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER CONTACT [ IF EXISTS ] <name> SET
//	  { { USERS = ( '<user_name>' [ , ... ] ) | EMAIL_DISTRIBUTION_LIST = '<email>'
//	    | URL = '<url>' } [ COMMENT = '<string>' ] | COMMENT = '<string>' }
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-contact
func parseAlterContact(p *Parser, s *ast.ObjectStmt) error {
	return p.parseAlterObjectActions(s, actSet|actUnset|actRename)
}

// parseObjectAsBody reads the AS '<string>' a statement ends with, as
//
//	CREATE [ OR REPLACE ] MULTI PARTY APPROVAL POLICY [ IF NOT EXISTS ] <name> AS '<policy_body>'
//
// https://docs.snowflake.com/en/sql-reference/sql/create-multi-party-approval-policy
func parseObjectAsBody(p *Parser, s *ast.ObjectStmt) error {
	if !p.curIs(kwAS) {
		return p.syntaxErrorAtCur()
	}
	return p.parseObjectAsString(s)
}

// parseAlterMultiPartyApprovalPolicy reads what follows the name of
//
//	ALTER MULTI PARTY APPROVAL POLICY <name> RENAME TO <new_name>
//	ALTER MULTI PARTY APPROVAL POLICY <name> AS '<policy_body>'
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-multi-party-approval-policy
func parseAlterMultiPartyApprovalPolicy(p *Parser, s *ast.ObjectStmt) error {
	if p.curIs(kwRENAME) {
		return p.parseAlterObjectActions(s, actRename)
	}
	return parseObjectAsBody(p, s)
}

// parseCreateRestrictedSessionScope reads what follows the name of
//
//	CREATE { RESTRICTED SESSION SCOPE | RSS } [ IF NOT EXISTS ] <name>
//	  [ COMMENT = '<string>' ] AS '<definition>'
//	CREATE OR ALTER { RESTRICTED SESSION SCOPE | RSS } <name>
//	  [ COMMENT = '<string>' ] AS '<definition>'
//
// https://docs.snowflake.com/en/sql-reference/sql/create-restricted-session-scope
func parseCreateRestrictedSessionScope(p *Parser, s *ast.ObjectStmt) error {
	if _, err := p.parseObjectProperties(s, "", false); err != nil {
		return err
	}
	return parseObjectAsBody(p, s)
}

// parseAlterRestrictedSessionScope reads what follows the name of
//
//	ALTER { RESTRICTED SESSION SCOPE | RSS } [ IF EXISTS ] <name> AS '<definition>'
//	ALTER { RESTRICTED SESSION SCOPE | RSS } [ IF EXISTS ] <name> { ADD | REMOVE } [ AS ] '<definition>'
//	ALTER { RESTRICTED SESSION SCOPE | RSS } [ IF EXISTS ] <name> SET COMMENT = '<string>'
//	ALTER { RESTRICTED SESSION SCOPE | RSS } [ IF EXISTS ] <name> UNSET COMMENT
//
// ADD AS and REMOVE AS are clauses of their own keywords.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-restricted-session-scope
func parseAlterRestrictedSessionScope(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.curIs(kwAS):
		return p.parseObjectAsString(s)
	case p.curWord("ADD"), p.curWord("REMOVE"):
		keywords := strings.ToUpper(p.advance().Str)
		if p.curIs(kwAS) {
			p.advance() // consume AS
			keywords += " AS"
		}
		def, err := p.parseObjectStringValue()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, keywords, start).Options = []*ast.CopyOption{def}
		return nil
	}
	return p.parseAlterObjectActions(s, actSet|actUnset)
}

// parseShowExternalConsumerScope reads the scope SHOW USER { PROGRAMMATIC
// ACCESS TOKENS | PATS } takes, once parseShowScope has consumed FOR and cur
// is EXTERNAL:
//
//	SHOW USER { PROGRAMMATIC ACCESS TOKENS | PATS } FOR EXTERNAL CONSUMER <name>
//
// https://docs.snowflake.com/en/sql-reference/sql/show-external-consumer-programmatic-access-tokens
func (p *Parser) parseShowExternalConsumerScope(stmt *ast.ShowStmt) error {
	if p.prev.Type != kwFOR || (stmt.ObjectClass != "USER PATS" && stmt.ObjectClass != "USER PROGRAMMATIC ACCESS TOKENS") {
		return p.syntaxErrorAtCur()
	}
	if err := p.expectWords("EXTERNAL", "CONSUMER"); err != nil {
		return err
	}
	name, err := p.parseObjectName()
	if err != nil {
		return err
	}
	stmt.Scope = ast.ShowScopeOther
	stmt.ScopeText = "EXTERNAL CONSUMER"
	stmt.ScopeName = name
	return nil
}
