package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Account and share DDL — CREATE / ALTER ACCOUNT, MANAGED ACCOUNT, SHARE
// ---------------------------------------------------------------------------

// parseCreateAccountStmt parses
//
//	CREATE [ OR REPLACE ] [ MANAGED ] ACCOUNT [ IF NOT EXISTS ] <name> [ WITH ] <properties>
//
// start is the Loc of the CREATE token and cur is MANAGED or ACCOUNT.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-account
// https://docs.snowflake.com/en/sql-reference/sql/create-managed-account
func (p *Parser) parseCreateAccountStmt(start ast.Loc, orReplace, _ bool) (ast.Node, error) {
	stmt := &ast.CreateAccountStmt{OrReplace: orReplace, Loc: ast.Loc{Start: start.Start}}
	_, stmt.Managed = p.match(kwMANAGED)
	p.advance() // consume ACCOUNT
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	p.acceptWithProperties()
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterAccountStmt parses ALTER ACCOUNT. cur is ACCOUNT. Without a name it
// changes the current account:
//
//	{ ADD | REMOVE } ORGANIZATION USER GROUP <group>
//	[ IF EXISTS ] { SET <properties> | UNSET <property> [ , ... ] }
//	SET { TAG ... | CONTACT ... | <kind> POLICY <policy> [ <scope> ] [ FORCE ] }
//	UNSET { TAG ... | CONTACT ... | <kind> POLICY [ <scope> ] }
//
// and with one it is an organization administrator's:
//
//	[ IF EXISTS ] <name> { SET | UNSET } { TAG ... | <properties> }
//	[ IF EXISTS ] <name> RENAME TO <new_name> [ <properties> ]
//	[ IF EXISTS ] <name> DROP OLD [ ORGANIZATION ] URL
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-account
func (p *Parser) parseAlterAccountStmt() (ast.Node, error) {
	stmt := &ast.AlterAccountStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	if !stmt.IfExists {
		if done, err := p.parseCurrentAccountAction(stmt); done || err != nil {
			stmt.Loc.End = p.prev.Loc.End
			return stmt, err
		}
	}
	var err error
	if p.curIs(kwSET) || p.curIs(kwUNSET) {
		// Only properties are left without a name.
		if p.advance(); p.prev.Type == kwSET {
			stmt.Action = ast.AlterAccountSet
			stmt.Options, err = p.parseSetProperties()
		} else {
			stmt.Action = ast.AlterAccountUnset
			stmt.UnsetProps, err = p.parseUnsetProperties()
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case p.curIs(kwSET):
		stmt.Action = ast.AlterAccountSet
		if stmt.Options, stmt.Tags, err = p.parseSet(false); stmt.Tags != nil {
			stmt.Action = ast.AlterAccountSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterAccountUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterAccountUnsetTag
		}
	case p.acceptWords("RENAME", "TO"):
		stmt.Action = ast.AlterAccountRename
		if stmt.NewName, err = p.parseObjectName(); err == nil {
			stmt.Options, err = p.parseProperties()
		}
	case p.acceptWords("DROP", "OLD"):
		stmt.Action = ast.AlterAccountDropURL
		_, stmt.Organization = p.match(kwORGANIZATION)
		_, err = p.expect(kwURL)
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseCurrentAccountAction reads an action that only the current account takes.
// It consumes nothing and returns false when cur begins none.
func (p *Parser) parseCurrentAccountAction(stmt *ast.AlterAccountStmt) (bool, error) {
	var err error
	switch {
	case p.acceptWords("ADD", "ORGANIZATION", "USER", "GROUP"):
		stmt.Action = ast.AlterAccountAddOrganizationUserGroup
		stmt.UserGroup, err = p.parseObjectName()
		return true, err
	case p.acceptWords("REMOVE", "ORGANIZATION", "USER", "GROUP"):
		stmt.Action = ast.AlterAccountRemoveOrganizationUserGroup
		stmt.UserGroup, err = p.parseObjectName()
		return true, err
	case !p.curIs(kwSET) && !p.curIs(kwUNSET):
		return false, nil
	}
	snap := p.snapshot()
	set := p.curIs(kwSET)
	p.advance() // consume SET or UNSET
	if kind := p.acceptAccountPolicyKind(); kind != nil {
		return true, p.parseAccountPolicy(stmt, kind, set)
	}
	switch {
	case p.startsTag() && set:
		stmt.Action = ast.AlterAccountSetTag
		stmt.Tags, err = p.parseSetTags()
	case p.startsTag():
		stmt.Action = ast.AlterAccountUnsetTag
		stmt.UnsetTags, err = p.parseUnsetTags()
	case p.startsContact() && set:
		var contact *ast.CopyOption
		contact, err = p.parseSetContacts()
		stmt.Action, stmt.Options = ast.AlterAccountSet, []*ast.CopyOption{contact}
	case p.startsContact():
		stmt.Action = ast.AlterAccountUnset
		stmt.UnsetProps, err = p.parseUnsetContacts()
	default:
		p.restore(snap)
		return false, nil
	}
	return true, err
}

// accountPolicyKind is a kind of policy an account takes.
type accountPolicyKind struct {
	name     string
	scopes   []string // what FOR ALL may name; nil when the policy takes no scope
	required bool     // whether the scope must be written
}

var accountPolicyKinds = []accountPolicyKind{
	{name: "AUTHENTICATION", scopes: []string{"PERSON USERS", "SERVICE USERS"}},
	{name: "SESSION", scopes: []string{"PERSON USERS", "SERVICE USERS"}},
	{name: "FEATURE", scopes: []string{"APPLICATIONS", "DATABASES", "PERSONAL DATABASES"}, required: true},
	{name: "MAINTENANCE", scopes: []string{"APPLICATIONS"}, required: true},
	{name: "PASSWORD"},
	{name: "PACKAGES"},
	{name: "INGRESS"},
	{name: "DATA MOVEMENT"},
	{name: "MULTI PARTY APPROVAL"},
}

// acceptAccountPolicyKind consumes <kind> POLICY, or returns nil when cur begins
// none.
func (p *Parser) acceptAccountPolicyKind() *accountPolicyKind {
	for i := range accountPolicyKinds {
		kind := &accountPolicyKinds[i]
		if p.acceptWords(append(strings.Fields(kind.name), "POLICY")...) {
			return kind
		}
	}
	return nil
}

// parseAccountPolicy reads what follows SET or UNSET <kind> POLICY.
func (p *Parser) parseAccountPolicy(stmt *ast.AlterAccountStmt, kind *accountPolicyKind, set bool) error {
	stmt.Action, stmt.PolicyKind = ast.AlterAccountUnsetPolicy, kind.name+" POLICY"
	if set {
		stmt.Action = ast.AlterAccountSetPolicy
		var err error
		if stmt.PolicyName, err = p.parseObjectName(); err != nil {
			return err
		}
	}
	for _, scope := range kind.scopes {
		scope = "FOR ALL " + scope
		if p.acceptWords(strings.Fields(scope)...) {
			stmt.PolicyScope = scope
			break
		}
	}
	if kind.required && stmt.PolicyScope == "" {
		return p.syntaxErrorAtCur()
	}
	if set {
		_, stmt.Force = p.match(kwFORCE)
	}
	return nil
}

// parseCreateShareStmt parses
//
//	CREATE [ OR REPLACE | OR ALTER ] SHARE [ IF NOT EXISTS ] <name> [ WITH ] <properties>
//
// start is the Loc of the CREATE token and cur is SHARE.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-share
func (p *Parser) parseCreateShareStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume SHARE
	stmt := &ast.CreateShareStmt{OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	p.acceptWithProperties()
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterShareStmt parses ALTER SHARE [ IF EXISTS ] <name> <action>. cur is
// SHARE.
//
//	ADD ACCOUNTS = <account> [ , ... ] [ <property> ]
//	REMOVE ACCOUNTS = <account> [ , ... ]
//	SET { TAG ... | { ACCOUNTS = <account> [ , ... ] | <property> } ... }
//	UNSET { TAG ... | <property> [ , ... ] }
//	REFRESH
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-share
func (p *Parser) parseAlterShareStmt() (ast.Node, error) {
	stmt := &ast.AlterShareStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case p.curIs(kwADD), p.curIs(kwREMOVE):
		add := p.curIs(kwADD)
		p.advance() // consume ADD or REMOVE
		if !p.startsShareAccounts() {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Action = ast.AlterShareRemove
		if stmt.Accounts, err = p.parseShareAccounts(); err != nil {
			return nil, err
		}
		if add {
			stmt.Action = ast.AlterShareAdd
			if p.startsProperty() {
				var opt *ast.CopyOption
				opt, err = p.parseProperty()
				stmt.Options = []*ast.CopyOption{opt}
			}
		}
	case p.curIs(kwSET):
		p.advance() // consume SET
		if p.startsTag() {
			stmt.Action = ast.AlterShareSetTag
			stmt.Tags, err = p.parseSetTags()
			break
		}
		stmt.Action = ast.AlterShareSet
		err = p.parseShareProperties(stmt)
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterShareUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterShareUnsetTag
		}
	case p.curIs(kwREFRESH):
		p.advance() // consume REFRESH
		stmt.Action = ast.AlterShareRefresh
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseShareProperties reads what SET takes: properties, and ACCOUNTS, whose
// value may be a list without parentheses.
func (p *Parser) parseShareProperties(stmt *ast.AlterShareStmt) error {
	if !p.startsProperty() {
		return p.syntaxErrorAtCur()
	}
	for p.startsProperty() {
		if p.startsShareAccounts() {
			accounts, err := p.parseShareAccounts()
			if err != nil {
				return err
			}
			stmt.Accounts = accounts
		} else {
			opt, err := p.parseProperty()
			if err != nil {
				return err
			}
			stmt.Options = append(stmt.Options, opt)
		}
		p.acceptPropertyComma()
	}
	return nil
}

// startsShareAccounts reports whether cur begins ACCOUNTS = <account>. A string
// or a parenthesized list makes ACCOUNTS a property like any other.
func (p *Parser) startsShareAccounts() bool {
	if !p.curIs(kwACCOUNTS) || !p.nextIs('=') {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume ACCOUNTS
	p.advance() // consume '='
	return isNameToken(p.cur.Type)
}

// parseShareAccounts reads ACCOUNTS = <account> [ , ... ]. A comma that a
// property follows stays unread.
func (p *Parser) parseShareAccounts() ([]*ast.ObjectName, error) {
	p.advance() // consume ACCOUNTS
	p.advance() // consume '='
	var accounts []*ast.ObjectName
	for {
		account, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
		if !p.curIs(',') {
			return accounts, nil
		}
		snap := p.snapshot()
		p.advance() // consume ','
		if p.startsProperty() {
			p.restore(snap)
			return accounts, nil
		}
	}
}
