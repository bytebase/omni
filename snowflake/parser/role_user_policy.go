package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Roles and users
// ---------------------------------------------------------------------------

// parseCreateRoleStmt parses
//
//	CREATE [ OR { REPLACE | ALTER } ] ROLE [ IF NOT EXISTS ] <name>
//	  [ <property> = <value> ... ] [ [ WITH ] TAG ( ... ) ]
//	CREATE [ OR { REPLACE | ALTER } ] DATABASE ROLE [ IF NOT EXISTS ] <name>
//	  [ CLONE <source> ] [ <property> = <value> ... ]
//
// The server takes OR ALTER with no CLONE, and no tag on a database role.
// https://docs.snowflake.com/en/sql-reference/sql/create-role
// https://docs.snowflake.com/en/sql-reference/sql/create-database-role
func (p *Parser) parseCreateRoleStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	stmt := &ast.CreateRoleStmt{
		OrReplace: orReplace,
		OrAlter:   orAlter,
		Database:  p.acceptWords("DATABASE"),
		Loc:       ast.Loc{Start: start.Start},
	}
	p.advance() // consume ROLE
	err := p.parseIfNotExists(&stmt.IfNotExists)
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if stmt.Database {
		if !orAlter && p.acceptWords("CLONE") {
			if stmt.Clone, err = p.parseObjectName(); err != nil {
				return nil, err
			}
		}
		p.acceptWithProperties()
		stmt.Options, err = p.parseProperties()
	} else {
		stmt.Options, stmt.Tags, err = p.parseTrailer(false)
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterRoleStmt parses
//
//	ALTER [ DATABASE ] ROLE [ IF EXISTS ] [ <name> ] { SET <properties> | UNSET <property> [ , ... ] }
//	ALTER [ DATABASE ] ROLE [ IF EXISTS ] <name>
//	  { RENAME TO <new_name> | SET TAG ... | UNSET { TAG ... | DCM PROJECT } }
//
// cur is ROLE, before which database says DATABASE was read.
// https://docs.snowflake.com/en/sql-reference/sql/alter-role
// https://docs.snowflake.com/en/sql-reference/sql/alter-database-role
func (p *Parser) parseAlterRoleStmt(database bool) (ast.Node, error) {
	stmt := &ast.AlterRoleStmt{Database: database, Loc: ast.Loc{Start: p.advance().Loc.Start}}
	err := p.parseIfExists(&stmt.IfExists)
	if err != nil {
		return nil, err
	}
	if p.startsNamelessSet() {
		if stmt.Options, stmt.UnsetProps, err = p.parseNamelessSet(); err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterRoleSet
		if stmt.UnsetProps != nil {
			stmt.Action = ast.AlterRoleUnset
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	switch {
	case p.curIs(kwRENAME):
		stmt.Action = ast.AlterRoleRename
		stmt.NewName, err = p.parseRenameTo()
	case p.curIs(kwSET):
		stmt.Options, stmt.Tags, err = p.parseSet(false)
		stmt.Action = ast.AlterRoleSet
		if stmt.Tags != nil {
			stmt.Action = ast.AlterRoleSetTag
		}
	case p.curIs(kwUNSET):
		stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, true)
		stmt.Action = ast.AlterRoleUnset
		if stmt.UnsetTags != nil {
			stmt.Action = ast.AlterRoleUnsetTag
		}
	default:
		err = p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseCreateUserStmt parses
//
//	CREATE [ OR REPLACE ] USER [ IF NOT EXISTS ] <name>
//	  [ <property> = <value> ... ] [ [ WITH ] TAG ( ... ) ]
//
// cur is USER. https://docs.snowflake.com/en/sql-reference/sql/create-user
func (p *Parser) parseCreateUserStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume USER
	stmt := &ast.CreateUserStmt{OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	err := p.parseIfNotExists(&stmt.IfNotExists)
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if stmt.Options, stmt.Tags, err = p.parseTrailer(false); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterUserStmt parses
//
//	ALTER USER [ IF EXISTS ] [ <name> ]
//	  { SET <properties> | UNSET <property> [ , ... ]
//	  | RESET PASSWORD | ABORT ALL QUERIES
//	  | ADD DELEGATED AUTHORIZATION OF ROLE <r> TO SECURITY INTEGRATION <i>
//	  | REMOVE DELEGATED { AUTHORIZATION OF ROLE <r> | AUTHORIZATIONS [ OF ANY ROLE ] }
//	      FROM SECURITY INTEGRATION <i>
//	  | { ADD | MODIFY | REMOVE | ROTATE } <credential> ... | ENROLL MFA }
//	ALTER USER [ IF EXISTS ] <name>
//	  { RENAME TO <new_name> | SET TAG ... | UNSET TAG ...
//	  | SET { AUTHENTICATION | PASSWORD | SESSION | INGRESS } POLICY <policy> [ FORCE ]
//	  | UNSET { AUTHENTICATION | PASSWORD | SESSION | INGRESS } POLICY }
//
// Without a name it alters the current user. user_credential.go reads the
// credentials. cur is USER.
// https://docs.snowflake.com/en/sql-reference/sql/alter-user
// https://docs.snowflake.com/en/sql-reference/sql/alter-user-set-ingress-policy
func (p *Parser) parseAlterUserStmt() (ast.Node, error) {
	stmt := &ast.AlterUserStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	err := p.parseIfExists(&stmt.IfExists)
	if err != nil {
		return nil, err
	}
	named := !p.startsAlterUserAction()
	if named {
		if stmt.Name, err = p.parseObjectName(); err != nil {
			return nil, err
		}
	}

	switch {
	case named && p.curIs(kwRENAME):
		stmt.Action = ast.AlterUserRename
		stmt.NewName, err = p.parseRenameTo()
	case p.acceptWords("RESET", "PASSWORD"):
		stmt.Action = ast.AlterUserResetPassword
	case p.acceptWords("ABORT", "ALL", "QUERIES"):
		stmt.Action = ast.AlterUserAbortQueries
	case p.curIs(kwADD) && p.nextIs(kwDELEGATED):
		start := p.cur.Loc.Start
		stmt.Action = ast.AlterUserAddDelegated
		err = p.parseAddDelegatedAuthorization()
		stmt.Raw = p.srcSlice(start, p.prev.Loc.End)
	case p.curIs(kwREMOVE) && p.nextIs(kwDELEGATED):
		start := p.cur.Loc.Start
		stmt.Action = ast.AlterUserRemoveDelegated
		err = p.parseRemoveDelegatedAuthorization()
		stmt.Raw = p.srcSlice(start, p.prev.Loc.End)
	case named && p.curIs(kwSET) && p.startsUserPolicy():
		p.advance() // consume SET
		stmt.Action = ast.AlterUserSetPolicy
		stmt.PolicyKind = p.parseUserPolicyKind()
		stmt.PolicyName, err = p.parseObjectName()
		stmt.Force = p.acceptWords("FORCE")
	case named && p.curIs(kwUNSET) && p.startsUserPolicy():
		p.advance() // consume UNSET
		stmt.Action = ast.AlterUserUnsetPolicy
		stmt.PolicyKind = p.parseUserPolicyKind()
	case !named && (p.curIs(kwSET) || p.curIs(kwUNSET)) && p.nextStartsTag():
		p.advance() // consume SET or UNSET
		err = p.syntaxErrorAtCur()
	case p.curIs(kwSET):
		stmt.Options, stmt.Tags, err = p.parseSet(false)
		stmt.Action = ast.AlterUserSet
		if stmt.Tags != nil {
			stmt.Action = ast.AlterUserSetTag
		}
	case p.curIs(kwUNSET):
		stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false)
		stmt.Action = ast.AlterUserUnset
		if stmt.UnsetTags != nil {
			stmt.Action = ast.AlterUserUnsetTag
		}
	default:
		err = p.parseAlterUserCredential(stmt)
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// alterUserActions are the words that begin an ALTER USER action, besides SET.
var alterUserActions = map[string]bool{
	"RENAME": true, "RESET": true, "ABORT": true, "ADD": true, "REMOVE": true,
	"UNSET": true, "MODIFY": true, "ROTATE": true, "ENROLL": true,
}

// startsAlterUserAction reports whether cur, where ALTER USER names the user,
// begins the action instead. SET is reserved. The other words may name a user,
// and do where another action follows: ALTER USER reset RESET PASSWORD.
func (p *Parser) startsAlterUserAction() bool {
	if p.curIs(kwSET) {
		return true
	}
	action := func(t Token) bool {
		return (t.Type == tokIdent || t.Type >= 700) && alterUserActions[strings.ToUpper(t.Str)]
	}
	return action(p.cur) && !action(p.peekNext()) && !p.nextIs(kwSET) && !p.nextIs('.')
}

// userPolicyKinds are the kinds of policy ALTER USER sets.
var userPolicyKinds = []string{"AUTHENTICATION", "PASSWORD", "SESSION", "INGRESS"}

// startsUserPolicy reports whether a policy's kind and POLICY follow SET or
// UNSET at cur.
func (p *Parser) startsUserPolicy() bool {
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume SET or UNSET
	for _, kind := range userPolicyKinds {
		if p.atWords(kind, "POLICY") {
			return true
		}
	}
	return false
}

// parseUserPolicyKind reads a kind startsUserPolicy has seen, and POLICY, as
// "<KIND> POLICY".
func (p *Parser) parseUserPolicyKind() string {
	kind := strings.ToUpper(p.advance().Str)
	p.advance() // consume POLICY
	return kind + " POLICY"
}

// parseAddDelegatedAuthorization parses the body following ADD:
//
//	ADD DELEGATED AUTHORIZATION OF ROLE <r> TO SECURITY INTEGRATION <i>
//
// On entry cur is the ADD keyword. The identifiers are consumed but not modeled
// (the caller captures the verbatim tail via Raw).
func (p *Parser) parseAddDelegatedAuthorization() error {
	p.advance() // consume ADD
	if _, err := p.expect(kwDELEGATED); err != nil {
		return err
	}
	if _, err := p.expect(kwAUTHORIZATION); err != nil {
		return err
	}
	if _, err := p.expect(kwOF); err != nil {
		return err
	}
	if _, err := p.expect(kwROLE); err != nil {
		return err
	}
	if _, err := p.parseObjectName(); err != nil {
		return err
	}
	if _, err := p.expect(kwTO); err != nil {
		return err
	}
	if _, err := p.expect(kwSECURITY); err != nil {
		return err
	}
	if _, err := p.expect(kwINTEGRATION); err != nil {
		return err
	}
	if _, err := p.parseObjectName(); err != nil {
		return err
	}
	return nil
}

// parseRemoveDelegatedAuthorization parses the body following REMOVE:
//
//	REMOVE DELEGATED { AUTHORIZATION OF ROLE <r> | AUTHORIZATIONS [ OF ANY ROLE ] }
//	  FROM SECURITY INTEGRATION <i>
//
// On entry cur is the REMOVE keyword.
func (p *Parser) parseRemoveDelegatedAuthorization() error {
	p.advance() // consume REMOVE
	if _, err := p.expect(kwDELEGATED); err != nil {
		return err
	}
	switch {
	case p.curIs(kwAUTHORIZATION):
		p.advance() // consume AUTHORIZATION
		if _, err := p.expect(kwOF); err != nil {
			return err
		}
		if _, err := p.expect(kwROLE); err != nil {
			return err
		}
		if _, err := p.parseObjectName(); err != nil {
			return err
		}
	case p.curIs(kwAUTHORIZATIONS):
		p.advance() // consume AUTHORIZATIONS
		// AUTHORIZATIONS OF ANY ROLE is the same removal written out
		// (https://docs.snowflake.com/en/sql-reference/sql/alter-user).
		if p.curIs(kwOF) {
			p.advance() // consume OF
			if _, err := p.expect(kwANY); err != nil {
				return err
			}
			if _, err := p.expect(kwROLE); err != nil {
				return err
			}
		}
	default:
		return p.syntaxErrorAtCur()
	}
	if _, err := p.expect(kwFROM); err != nil {
		return err
	}
	if _, err := p.expect(kwSECURITY); err != nil {
		return err
	}
	if _, err := p.expect(kwINTEGRATION); err != nil {
		return err
	}
	if _, err := p.parseObjectName(); err != nil {
		return err
	}
	return nil
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

// curIsUnquotedWord reports whether cur is the unquoted identifier upper (a
// word the lexer does not keywordize), so a double-quoted name never matches.
func (p *Parser) curIsUnquotedWord(upper string) bool {
	if p.curIs(tokIdent) && strings.ToUpper(p.cur.Str) == upper {
		return true
	}
	p.wantWords(upper)
	return false
}

// parseIfNotExists consumes an optional IF NOT EXISTS clause, setting *flag.
func (p *Parser) parseIfNotExists(flag *bool) error {
	if p.curIs(kwIF) && p.nextIs(kwNOT) {
		p.advance() // consume IF
		p.advance() // consume NOT
		if _, err := p.expect(kwEXISTS); err != nil {
			return err
		}
		*flag = true
	}
	return nil
}

// parseIfExists consumes an optional IF EXISTS clause, setting *flag.
func (p *Parser) parseIfExists(flag *bool) error {
	if p.curIs(kwIF) && p.nextIs(kwEXISTS) {
		p.advance() // consume IF
		p.advance() // consume EXISTS
		*flag = true
	}
	return nil
}

// parseRenameTo consumes RENAME TO <new_name> and returns the new name. On entry
// cur is the RENAME keyword.
func (p *Parser) parseRenameTo() (*ast.ObjectName, error) {
	p.advance() // consume RENAME
	if _, err := p.expect(kwTO); err != nil {
		return nil, err
	}
	return p.parseObjectName()
}
