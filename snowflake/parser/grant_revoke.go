package parser

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// DCL — GRANT / REVOKE (roles, privileges, ownership, shares) [T6.1]
// ---------------------------------------------------------------------------
//
// The privileges and object types are the ones the server reads (object_types.go).
// Whether a privilege fits an object is not a question of syntax.

// ---------------------------------------------------------------------------
// GRANT dispatch
// ---------------------------------------------------------------------------

// parseGrantStmt parses a GRANT statement in any of its shapes:
//
//	GRANT { <privileges> | ALL [PRIVILEGES] } ON <target> TO <grantee> [WITH GRANT OPTION]
//	GRANT [DATABASE] ROLE <name> TO <grantee>
//	GRANT OWNERSHIP ON <target> TO <grantee> [{REVOKE|COPY} CURRENT GRANTS]
//
// The GRANT keyword has NOT yet been consumed when this function is called.
func (p *Parser) parseGrantStmt() (ast.Node, error) {
	grantTok := p.advance() // consume GRANT
	start := grantTok.Loc

	switch {
	case p.curIs(kwOWNERSHIP) && p.nextIs(kwON):
		return p.parseGrantOwnership(start)
	case p.curIs(kwROLE):
		return p.parseGrantRole(start, ast.GrantedAccountRole)
	case p.curIs(kwDATABASE) && p.nextIs(kwROLE):
		return p.parseGrantRole(start, ast.GrantedDatabaseRole)
	case p.curIs(kwAPPLICATION) && p.nextIs(kwROLE):
		return p.parseGrantRole(start, ast.GrantedApplicationRole)
	case p.atWords("SERVICE", "ROLE"):
		return p.parseGrantRole(start, ast.GrantedServiceRole)
	case p.startsClassRole():
		return p.parseGrantRole(start, ast.GrantedClassRole)
	default:
		return p.parseGrantPrivileges(start)
	}
}

// startsClassRole reports whether cur begins <class> ROLE, a class's qualified
// name (SNOWFLAKE.CORE.BUDGET) before ROLE. No privilege has a dot in its first
// word.
func (p *Parser) startsClassRole() bool {
	return p.nextIs('.')
}

// parseGrantRole parses a GRANT of roles. start is the Loc of the GRANT token;
// on entry cur is ROLE, or the word or class before it that roleKind stands for.
//
//	GRANT ROLE <name> [ , ... ] TO <grantee> [ WITH GRANT OPTION ]
//	  [ { FOR INTERVAL <interval> | UNTIL <timestamp> } [ RESET EXPIRATION ] ]
//	  https://docs.snowflake.com/en/sql-reference/sql/grant-role
//	GRANT { DATABASE | APPLICATION } ROLE <name> [ , ... ] TO <grantee> [ WITH GRANT OPTION ]
//	  https://docs.snowflake.com/en/sql-reference/sql/grant-database-role
//	  https://docs.snowflake.com/en/sql-reference/sql/grant-application-role
//	GRANT { SERVICE | <class> } ROLE <name>!<role> [ , ... ] TO <grantee>
//	  https://docs.snowflake.com/en/sql-reference/sql/grant-service-role
//
// The lists, the grantees (roleGrantees) and what may follow them are the
// server's, which takes more than the pages write.
func (p *Parser) parseGrantRole(start ast.Loc, roleKind ast.GrantedRoleKind) (ast.Node, error) {
	stmt := &ast.GrantStmt{
		Kind:     ast.GrantRole,
		RoleKind: roleKind,
		Loc:      ast.Loc{Start: start.Start},
	}
	var err error
	if stmt.RoleClass, stmt.Roles, err = p.parseGrantedRoles(roleKind); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTO); err != nil {
		return nil, err
	}
	if stmt.Grantee, err = p.parseRoleGrantee(roleKind); err != nil {
		return nil, err
	}

	if !memberRole(roleKind) && p.acceptWords("WITH", "GRANT", "OPTION") {
		stmt.GrantOption = true
	} else if roleKind == ast.GrantedAccountRole {
		// FOR INTERVAL and UNTIL each take a quoted string, and RESET
		// EXPIRATION follows either.
		var expiry *string
		if p.acceptWords("FOR", "INTERVAL") {
			expiry = &stmt.ExpireInterval
		} else if p.acceptWords("UNTIL") {
			expiry = &stmt.ExpireUntil
		}
		if expiry != nil {
			if *expiry, err = p.expectStringValue(); err != nil {
				return nil, err
			}
			stmt.ResetExpiration = p.acceptWords("RESET", "EXPIRATION")
		}
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// expectStringValue consumes a string literal and returns its value.
func (p *Parser) expectStringValue() (string, error) {
	if !p.curIs(tokString) {
		return "", p.syntaxErrorAtCur()
	}
	return p.advance().Str, nil
}

// memberRole reports whether a role of kind k is written <name>!<role>: it
// belongs to a service or to the instance of a class.
func memberRole(k ast.GrantedRoleKind) bool {
	return k == ast.GrantedServiceRole || k == ast.GrantedClassRole
}

// parseGrantedRoles reads the roles of a GRANT or REVOKE, from ROLE or the word
// or class before it, and the class.
func (p *Parser) parseGrantedRoles(kind ast.GrantedRoleKind) (class *ast.ObjectName, roles []*ast.GrantedRole, err error) {
	switch kind {
	case ast.GrantedAccountRole:
	case ast.GrantedClassRole:
		if class, err = p.parseObjectName(); err != nil {
			return nil, nil, err
		}
	default:
		p.advance() // consume DATABASE / APPLICATION / SERVICE
	}
	if _, err := p.expect(kwROLE); err != nil {
		return nil, nil, err
	}
	for {
		name, err := p.parseObjectName()
		if err != nil {
			return nil, nil, err
		}
		role := &ast.GrantedRole{Name: name, Loc: name.Loc}
		if memberRole(kind) {
			if _, err := p.expect(tokBang); err != nil {
				return nil, nil, err
			}
			if role.Member, err = p.parseIdent(); err != nil {
				return nil, nil, err
			}
			role.Loc.End = p.prev.Loc.End
		}
		roles = append(roles, role)
		if !p.curIs(',') {
			return class, roles, nil
		}
		p.advance() // consume ','
	}
}

// roleGrantees are the grantees a role of each kind goes to and comes from. A
// service or class role takes any of them.
var roleGrantees = map[ast.GrantedRoleKind][]ast.GranteeKind{
	ast.GrantedAccountRole:     {ast.GranteeRole, ast.GranteeUser, ast.GranteeDatabase},
	ast.GrantedDatabaseRole:    {ast.GranteeRole, ast.GranteeDatabaseRole, ast.GranteeUser, ast.GranteeShare, ast.GranteeApplication, ast.GranteeDatabase},
	ast.GrantedApplicationRole: {ast.GranteeRole, ast.GranteeApplicationRole, ast.GranteeUser, ast.GranteeApplication},
}

// parseRoleGrantee reads the grantee of a role, which names its kind: the ROLE
// that a privilege's grantee may leave out is required.
func (p *Parser) parseRoleGrantee(kind ast.GrantedRoleKind) (*ast.Grantee, error) {
	atRole := p.nameFollows("ROLE")
	g, err := p.parseGrantee()
	if err != nil {
		return nil, err
	}
	kinds, listed := roleGrantees[kind]
	bare := g.Kind == ast.GranteeRole && !atRole
	if bare || g.Kind == ast.GranteeClassRole || listed && !slices.Contains(kinds, g.Kind) {
		return nil, &ParseError{
			Position: g.Loc.Start, End: g.Loc.End,
			Message: "syntax error: this role is not granted to a " + g.Kind.String(),
		}
	}
	return g, nil
}

// parseGrantOwnership parses GRANT OWNERSHIP ON <target> TO <grantee>
// [{REVOKE|COPY} CURRENT GRANTS]. On entry cur is OWNERSHIP.
func (p *Parser) parseGrantOwnership(start ast.Loc) (ast.Node, error) {
	p.advance() // consume OWNERSHIP

	stmt := &ast.GrantStmt{
		Kind: ast.GrantOwnership,
		Loc:  ast.Loc{Start: start.Start},
	}

	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	target, err := p.parseGrantTarget()
	if err != nil {
		return nil, err
	}
	stmt.On = target

	if _, err := p.expect(kwTO); err != nil {
		return nil, err
	}
	grantee, err := p.parsePrivilegeGrantee()
	if err != nil {
		return nil, err
	}
	stmt.Grantee = grantee

	p.parseGrantTail(stmt)
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseGrantPrivileges parses
// GRANT { <privileges> | ALL [PRIVILEGES] } ON <target> TO <grantee>
// [WITH GRANT OPTION]. On entry cur is the first privilege token (or ALL).
func (p *Parser) parseGrantPrivileges(start ast.Loc) (ast.Node, error) {
	stmt := &ast.GrantStmt{
		Kind: ast.GrantPrivileges,
		Loc:  ast.Loc{Start: start.Start},
	}

	all, privs, err := p.parsePrivilegeList()
	if err != nil {
		return nil, err
	}
	stmt.AllPrivileges = all
	stmt.Privileges = privs

	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	target, err := p.parseGrantTargetFor(inheritedPrivileges(privs))
	if err != nil {
		return nil, err
	}
	stmt.On = target

	if _, err := p.expect(kwTO); err != nil {
		return nil, err
	}
	grantee, err := p.parsePrivilegeGrantee()
	if err != nil {
		return nil, err
	}
	stmt.Grantee = grantee

	if !allCallerPrivileges(privs) {
		p.parseGrantTail(stmt)
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseGrantTail reads what may follow the grantee of privileges or of
// OWNERSHIP: WITH GRANT OPTION, or { REVOKE | COPY } CURRENT GRANTS.
func (p *Parser) parseGrantTail(stmt *ast.GrantStmt) {
	switch {
	case p.acceptWords("WITH", "GRANT", "OPTION"):
		stmt.GrantOption = true
	case p.acceptWords("REVOKE", "CURRENT", "GRANTS"):
		stmt.CurrentGrants = ast.CurrentGrantsRevoke
	case p.acceptWords("COPY", "CURRENT", "GRANTS"):
		stmt.CurrentGrants = ast.CurrentGrantsCopy
	}
}

// ---------------------------------------------------------------------------
// REVOKE dispatch
// ---------------------------------------------------------------------------

// parseRevokeStmt parses a REVOKE statement in either of its shapes:
//
//	REVOKE [GRANT OPTION FOR] { <privileges> | ALL [PRIVILEGES] } ON <target> FROM <grantee> [CASCADE|RESTRICT]
//	REVOKE [DATABASE] ROLE <name> FROM <grantee>
//
// The REVOKE keyword has NOT yet been consumed when this function is called.
func (p *Parser) parseRevokeStmt() (ast.Node, error) {
	revokeTok := p.advance() // consume REVOKE
	start := revokeTok.Loc

	// GRANT OPTION FOR may precede the roles or the privileges.
	grantOptionFor := p.acceptWords("GRANT", "OPTION", "FOR")
	switch {
	case p.curIs(kwROLE):
		return p.parseRevokeRole(start, ast.GrantedAccountRole, grantOptionFor)
	case p.curIs(kwDATABASE) && p.nextIs(kwROLE):
		return p.parseRevokeRole(start, ast.GrantedDatabaseRole, grantOptionFor)
	case p.curIs(kwAPPLICATION) && p.nextIs(kwROLE):
		return p.parseRevokeRole(start, ast.GrantedApplicationRole, grantOptionFor)
	case p.atWords("SERVICE", "ROLE") && !grantOptionFor:
		return p.parseRevokeRole(start, ast.GrantedServiceRole, false)
	case p.startsClassRole() && !grantOptionFor:
		return p.parseRevokeRole(start, ast.GrantedClassRole, false)
	}
	return p.parseRevokePrivileges(start, grantOptionFor)
}

// parseRevokeRole parses a REVOKE of roles, from ROLE or what precedes it (see
// parseGrantRole). grantOptionFor reports that GRANT OPTION FOR came before.
//
//	REVOKE [ GRANT OPTION FOR ] [ DATABASE | APPLICATION ] ROLE <name> [ , ... ] FROM <grantee> [ RESTRICT | CASCADE ]
//	  https://docs.snowflake.com/en/sql-reference/sql/revoke-role
//	  https://docs.snowflake.com/en/sql-reference/sql/revoke-database-role
//	  https://docs.snowflake.com/en/sql-reference/sql/revoke-application-role
//	REVOKE { SERVICE | <class> } ROLE <name>!<role> [ , ... ] FROM <grantee>
//	  https://docs.snowflake.com/en/sql-reference/sql/revoke-service-role
func (p *Parser) parseRevokeRole(start ast.Loc, roleKind ast.GrantedRoleKind, grantOptionFor bool) (ast.Node, error) {
	stmt := &ast.RevokeStmt{
		Kind:           ast.RevokeRole,
		RoleKind:       roleKind,
		GrantOptionFor: grantOptionFor,
		Loc:            ast.Loc{Start: start.Start},
	}
	var err error
	if stmt.RoleClass, stmt.Roles, err = p.parseGrantedRoles(roleKind); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	if stmt.Grantee, err = p.parseRoleGrantee(roleKind); err != nil {
		return nil, err
	}
	if !memberRole(roleKind) {
		stmt.Cascade, stmt.Restrict = p.parseCascadeRestrict()
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseCascadeRestrict reads REVOKE's optional CASCADE or RESTRICT.
func (p *Parser) parseCascadeRestrict() (cascade, restrict bool) {
	if p.acceptWords("CASCADE") {
		return true, false
	}
	return false, p.acceptWords("RESTRICT")
}

// parseRevokePrivileges parses
// REVOKE [GRANT OPTION FOR] { <privileges> | ALL [PRIVILEGES] } ON <target>
// FROM <grantee> [CASCADE|RESTRICT]. On entry cur is the first privilege token
// (or ALL).
func (p *Parser) parseRevokePrivileges(start ast.Loc, grantOptionFor bool) (ast.Node, error) {
	stmt := &ast.RevokeStmt{
		Kind:           ast.RevokePrivileges,
		GrantOptionFor: grantOptionFor,
		Loc:            ast.Loc{Start: start.Start},
	}

	all, privs, err := p.parsePrivilegeList()
	if err != nil {
		return nil, err
	}
	stmt.AllPrivileges = all
	stmt.Privileges = privs
	if grantOptionFor && allCallerPrivileges(privs) {
		return nil, p.syntaxErrorAtCur()
	}

	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	target, err := p.parseGrantTargetFor(inheritedPrivileges(privs))
	if err != nil {
		return nil, err
	}
	stmt.On = target

	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	grantee, err := p.parsePrivilegeGrantee()
	if err != nil {
		return nil, err
	}
	stmt.Grantee = grantee

	if !allCallerPrivileges(privs) {
		stmt.Cascade, stmt.Restrict = p.parseCascadeRestrict()
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// Shared sub-grammar: privilege list, ON target, grantee
// ---------------------------------------------------------------------------

// parsePrivilegeList parses { <privileges> | ALL [ PRIVILEGES ] }, before ON. ALL
// alone is reported as such, with no privileges.
//
//	[ INHERITED ] [ CALLER ] <privilege> [ , <privilege> ... ]
//
// https://docs.snowflake.com/en/sql-reference/sql/grant-privilege
// https://docs.snowflake.com/en/sql-reference/sql/grant-caller
func (p *Parser) parsePrivilegeList() (bool, []*ast.Privilege, error) {
	start := p.cur.Loc.Start
	sole := p.acceptPhrase(func() bool { return p.curIs(kwON) }, solePrivileges)
	if sole != "" {
		return false, []*ast.Privilege{{Name: sole, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}}, nil
	}
	prefix := ""
	if p.acceptWords("INHERITED") {
		prefix = "INHERITED "
	}
	if p.acceptWords("CALLER") {
		prefix += "CALLER "
	}
	var privs []*ast.Privilege
	for {
		name, err := p.parsePrivilege(func() bool { return p.curIs(kwON) || p.curIs(',') })
		if err != nil {
			return false, nil, err
		}
		privs = append(privs, &ast.Privilege{Name: prefix + name, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}})
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
		start, prefix = p.cur.Loc.Start, ""
	}
	if first := privs[0].Name; len(privs) == 1 && (first == "ALL" || first == "ALL PRIVILEGES") {
		return true, nil, nil
	}
	return false, privs, nil
}

// parsePrivilege reads one privilege, which next is true after, and returns it in
// upper case.
func (p *Parser) parsePrivilege(next func() bool) (string, error) {
	if !p.isObjectTypeWord(p.cur.Type) || p.curIs(tokQuotedIdent) || !privilegeVerbs[strings.ToUpper(p.cur.Str)] {
		return "", p.syntaxErrorAtCur()
	}
	verb := strings.ToUpper(p.advance().Str)
	if next() {
		return verb, nil
	}
	if noun := p.acceptPhrase(next, objectTypes, privilegeNouns); noun != "" {
		return verb + " " + noun, nil
	}
	switch {
	case verb == "ALL" && p.acceptWords("PRIVILEGES"):
		return "ALL PRIVILEGES", nil
	case verb == "USE" && p.acceptWords("AI", "FUNCTION"):
		verb = "USE AI FUNCTION"
	case verb != "CREATE":
		return "", p.syntaxErrorAtCur()
	}
	name, err := p.parseObjectName()
	if err != nil {
		return "", err
	}
	if verb == "CREATE" && !isClassName(name) {
		return "", &ParseError{
			Position: name.Loc.Start, End: name.Loc.End,
			Message: "syntax error: no privilege creates " + name.String(),
		}
	}
	return verb + " " + strings.ToUpper(name.String()), nil
}

// parseGrantTarget parses the ON clause body (the ON keyword has already been
// consumed):
//
//	ACCOUNT
//	[ <object_type> ] <name> [ ( signature ) ]
//	ALL <object_type_plural> IN { DATABASE <db> | SCHEMA <schema> }
//	FUTURE <object_type_plural> IN { DATABASE <db> | SCHEMA <schema> }
func (p *Parser) parseGrantTarget() (*ast.GrantTarget, error) {
	return p.parseGrantTargetFor(false)
}

// inheritedPrivileges reports whether privs open with INHERITED (GRANT INHERITED
// [ CALLER ] <privilege>, ...) or are ALL INHERITED [ CALLER ] PRIVILEGES, whose
// ON ALL form takes the wider IN list.
// https://docs.snowflake.com/en/sql-reference/sql/grant-caller
func inheritedPrivileges(privs []*ast.Privilege) bool {
	if len(privs) == 0 {
		return false
	}
	switch first := privs[0].Name; first {
	case "INHERITED CALLER PRIVILEGES", "INHERITED PRIVILEGES":
		return false // names no privilege: the ALL form writes ALL
	default:
		return strings.HasPrefix(first, "INHERITED ") || strings.HasPrefix(first, "ALL INHERITED ")
	}
}

// allCallerPrivileges reports whether privs are ALL CALLER PRIVILEGES, which take
// nothing after the grantee.
func allCallerPrivileges(privs []*ast.Privilege) bool {
	return len(privs) == 1 && privs[0].Name == "ALL CALLER PRIVILEGES"
}

// parseGrantTargetFor parses the ON clause body like parseGrantTarget.
// inherited lets ON ALL ... IN also name ACCOUNT, APPLICATION <app> or
// APPLICATION PACKAGE <pkg>, which only INHERITED privileges take:
//
//	ON ALL <object_type_plural>
//	IN { ACCOUNT | DATABASE <db_name> | SCHEMA <schema_name> | APPLICATION <app_name> | APPLICATION PACKAGE <app_pkg_name> }
//
// https://docs.snowflake.com/en/sql-reference/sql/grant-caller
// https://docs.snowflake.com/en/sql-reference/sql/revoke-caller
func (p *Parser) parseGrantTargetFor(inherited bool) (*ast.GrantTarget, error) {
	startLoc := p.cur.Loc
	if inherited && !p.curIs(kwALL) {
		return nil, p.syntaxErrorAtCur() // INHERITED privileges are ON ALL ... IN only
	}

	switch {
	case p.curIs(kwACCOUNT):
		p.advance() // consume ACCOUNT
		return &ast.GrantTarget{
			Kind: ast.GrantTargetAccount,
			Loc:  ast.Loc{Start: startLoc.Start, End: p.prev.Loc.End},
		}, nil

	case p.curIs(kwALL):
		p.advance() // consume ALL
		return p.parseGrantTargetContainer(ast.GrantTargetAllIn, startLoc, inherited)

	case p.curIs(kwFUTURE):
		p.advance() // consume FUTURE
		return p.parseGrantTargetContainer(ast.GrantTargetFutureIn, startLoc, false)

	default:
		// [ <object_type> ] <name> [ ( signature ) ]
		return p.parseGrantTargetObject(startLoc)
	}
}

// parseGrantTargetObject parses the [ <object_type> ] <name> [ ( signature ) ] form
// of an ON clause. startLoc is the Loc of its first token.
func (p *Parser) parseGrantTargetObject(startLoc ast.Loc) (*ast.GrantTarget, error) {
	objectType, name, err := p.parseTypedName(true, objectTypes)
	if err != nil {
		return nil, err
	}
	return p.finishTargetObject(objectType, name, startLoc)
}

// finishTargetObject reads the optional signature of a target's object. Only a
// type of objectTypes takes one: a name with no type before it is a table's.
func (p *Parser) finishTargetObject(objectType string, name *ast.ObjectName, startLoc ast.Loc) (*ast.GrantTarget, error) {
	target := &ast.GrantTarget{Kind: ast.GrantTargetObject, ObjectType: objectType, Name: name}
	if p.curIs('(') && objectTypes[objectType] {
		sig, err := p.parseSignature()
		if err != nil {
			return nil, err
		}
		target.Signature = sig
	}
	target.Loc = ast.Loc{Start: startLoc.Start, End: p.prev.Loc.End}
	return target, nil
}

// parseGrantTargetContainer parses the tail of an ALL/FUTURE target:
//
//	<object_type_plural> IN { DATABASE <db> | SCHEMA <schema> }
//
// kind is GrantTargetAllIn or GrantTargetFutureIn. startLoc is the Loc of the
// ALL/FUTURE keyword. On entry ALL/FUTURE has already been consumed. inherited
// also admits IN ACCOUNT, IN APPLICATION <app> and IN APPLICATION PACKAGE
// <pkg> (see parseGrantTargetFor); those names take no qualifier.
func (p *Parser) parseGrantTargetContainer(kind ast.GrantTargetKind, startLoc ast.Loc, inherited bool) (*ast.GrantTarget, error) {
	plural, err := p.parsePluralObjectType()
	if err != nil {
		return nil, err
	}
	target := &ast.GrantTarget{
		Kind:             kind,
		ObjectTypePlural: plural,
		Loc:              ast.Loc{Start: startLoc.Start},
	}

	if _, err := p.expect(kwIN); err != nil {
		return nil, err
	}
	switch {
	case p.curIs(kwDATABASE):
		p.advance() // consume DATABASE
		target.Container = ast.GrantContainerDatabase
	case p.curIs(kwSCHEMA):
		p.advance() // consume SCHEMA
		target.Container = ast.GrantContainerSchema
	case p.curIs(kwACCOUNT):
		if !inherited {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance() // consume ACCOUNT
		target.Container = ast.GrantContainerAccount
		target.Loc.End = p.prev.Loc.End
		return target, nil
	case p.curIs(kwAPPLICATION):
		if !inherited {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance() // consume APPLICATION
		target.Container = ast.GrantContainerApplication
		if p.acceptWords("PACKAGE") {
			target.Container = ast.GrantContainerApplicationPackage
		}
		name, err := p.parseObjectSimpleName()
		if err != nil {
			return nil, err
		}
		target.ContainerName = name
		target.Loc.End = p.prev.Loc.End
		return target, nil
	default:
		return nil, p.syntaxErrorAtCur()
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	target.ContainerName = name

	target.Loc.End = p.prev.Loc.End
	return target, nil
}

// parsePluralObjectType reads the types of ON { ALL | FUTURE } <types> IN.
func (p *Parser) parsePluralObjectType() (string, error) {
	plural := p.acceptPhrase(func() bool { return p.curIs(kwIN) }, pluralObjectTypes)
	if plural == "" {
		return "", p.syntaxErrorAtCur()
	}
	return plural, nil
}

// isObjectTypeWord reports whether tokType can start/continue an object-type or
// object-name word. Identifiers (for object types not in the lexer keyword set,
// e.g. NOTEBOOK, WORKSPACE) and keywords both qualify; punctuation and EOF do
// not.
func (p *Parser) isObjectTypeWord(tokType int) bool {
	if tokType == tokIdent || tokType == tokQuotedIdent {
		return true
	}
	return tokType >= 700
}

// granteeKinds are the words before a grantee's name, the longer ones first.
var granteeKinds = []struct {
	words []string
	kind  ast.GranteeKind
}{
	{[]string{"DATABASE", "ROLE"}, ast.GranteeDatabaseRole},
	{[]string{"APPLICATION", "ROLE"}, ast.GranteeApplicationRole},
	{[]string{"ROLE"}, ast.GranteeRole},
	{[]string{"USER"}, ast.GranteeUser},
	{[]string{"SHARE"}, ast.GranteeShare},
	{[]string{"APPLICATION"}, ast.GranteeApplication},
	{[]string{"DATABASE"}, ast.GranteeDatabase},
}

// parseGrantee parses the recipient after TO (GRANT) or the subject after FROM
// (REVOKE). The TO/FROM keyword has already been consumed.
//
//	[ ROLE | DATABASE ROLE | USER | SHARE | APPLICATION | APPLICATION ROLE | DATABASE ] <name>
//	<class> ROLE <instance>!<role>
//
// A kind's words with no name after them are the name: TO ROLE is TO ROLE ROLE.
// No page has DATABASE; the server reads it.
func (p *Parser) parseGrantee() (*ast.Grantee, error) {
	start := p.cur.Loc.Start
	grantee := &ast.Grantee{Kind: ast.GranteeRole}
	bare := true
	for _, k := range granteeKinds {
		if p.nameFollows(k.words...) {
			p.acceptWords(k.words...)
			grantee.Kind, bare = k.kind, false
			break
		}
	}
	if bare && p.curIs(kwDATABASE) && !p.nextIs('.') {
		p.advance() // consume DATABASE, which never stands for a name
		return nil, p.syntaxErrorAtCur()
	}
	var err error
	if grantee.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	// Only a bare name can be a class's.
	if bare && p.curIs(kwROLE) {
		p.advance() // consume ROLE
		grantee.Kind, grantee.Class = ast.GranteeClassRole, grantee.Name
		if grantee.Name, err = p.parseObjectName(); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokBang); err != nil {
			return nil, err
		}
		if grantee.InstanceRole, err = p.parseIdent(); err != nil {
			return nil, err
		}
	}
	grantee.Loc = ast.Loc{Start: start, End: p.prev.Loc.End}
	return grantee, nil
}

// parsePackageShare reads SHARE IN APPLICATION PACKAGE <package>, the share a
// package's own content goes to. cur is SHARE.
//
// https://docs.snowflake.com/en/sql-reference/sql/grant-privilege-share
func (p *Parser) parsePackageShare() (*ast.Grantee, error) {
	grantee := &ast.Grantee{Kind: ast.GranteePackageShare, Loc: ast.Loc{Start: p.cur.Loc.Start}}
	err := p.expectWords("SHARE", "IN", "APPLICATION", "PACKAGE")
	if err != nil {
		return nil, err
	}
	grantee.Name, err = p.parseObjectName()
	grantee.Loc.End = p.prev.Loc.End
	return grantee, err
}

// nameFollows reports whether cur starts words and a name comes after them, not
// a clause of the statement.
func (p *Parser) nameFollows(words ...string) bool {
	if !p.atWords(words...) {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.acceptWords(words...)
	limit := p.curIs(kwLIMIT) && p.nextIs(tokInt)
	return p.startsName() && !limit && !p.atWords("COPY", "CURRENT", "GRANTS") && !p.atWords("INCLUDE", "HIERARCHY")
}

// parsePrivilegeGrantee reads the grantee of privileges or of OWNERSHIP, which
// is never a class instance's role: those hold the privileges their class gives.
func (p *Parser) parsePrivilegeGrantee() (*ast.Grantee, error) {
	if p.atWords("SHARE", "IN", "APPLICATION", "PACKAGE") {
		return p.parsePackageShare()
	}
	g, err := p.parseGrantee()
	if err == nil && g.Kind == ast.GranteeClassRole {
		return nil, &ParseError{
			Position: g.Loc.Start, End: g.Loc.End,
			Message: "syntax error: a class role takes no privileges",
		}
	}
	return g, err
}
