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
// Snowflake's GRANT/REVOKE grammar is large and continuously extended with new
// privileges and object types. Rather than mirror the legacy ANTLR grammar's
// finite privilege/object enumerations — which the official documentation
// corpus already exceeds (e.g. ON NOTEBOOK, ON WORKSPACE, CREATE PROVISIONED
// THROUGHPUT, CREATE SNOWFLAKE.CORE.BUDGET) — these parse functions treat
// privileges and object types as free-form token runs. Structural keywords
// (ON, TO, FROM, IN, ALL, FUTURE, WITH GRANT OPTION, CURRENT GRANTS,
// CASCADE/RESTRICT, GRANT OPTION FOR) anchor the grammar; the spans between
// them are captured verbatim. Validating that a privilege is legal for an
// object is the catalog/semantic layer's job, not the parser's.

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
	case p.curIs(kwOWNERSHIP):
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
	ast.GrantedAccountRole:     {ast.GranteeRole, ast.GranteeUser},
	ast.GrantedDatabaseRole:    {ast.GranteeRole, ast.GranteeDatabaseRole, ast.GranteeUser, ast.GranteeShare, ast.GranteeApplication},
	ast.GrantedApplicationRole: {ast.GranteeRole, ast.GranteeApplicationRole, ast.GranteeUser, ast.GranteeApplication},
}

// parseRoleGrantee reads the grantee of a role, which names its kind: the ROLE
// that a privilege's grantee may leave out is required.
func (p *Parser) parseRoleGrantee(kind ast.GrantedRoleKind) (*ast.Grantee, error) {
	atRole := p.curIs(kwROLE)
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

// parsePrivilegeList parses { <privileges> | ALL [PRIVILEGES] }, the span
// immediately before ON. Returns (allPrivileges, privileges, err); exactly one
// of the two result paths applies.
//
//	ALL [PRIVILEGES]          -> (true, nil, nil)
//	priv [, priv ...]         -> (false, [...], nil)
//
// A single privilege is one or more consecutive name tokens (keywords and/or
// identifiers, including dotted class names like SNOWFLAKE.CORE.BUDGET),
// captured verbatim and uppercased. Privileges are separated by commas and the
// whole list is terminated by ON.
func (p *Parser) parsePrivilegeList() (bool, []*ast.Privilege, error) {
	// ALL [PRIVILEGES] — but only treat a leading ALL as "all privileges" when
	// it is immediately followed by PRIVILEGES or ON (i.e. ALL is the entire
	// privilege spec). A privilege literally beginning with ALL is not a
	// documented Snowflake form, so this is unambiguous.
	if p.curIs(kwALL) {
		if p.nextIs(kwPRIVILEGES) || p.nextIs(kwON) {
			p.advance() // consume ALL
			if p.curIs(kwPRIVILEGES) {
				p.advance() // consume PRIVILEGES
			}
			return true, nil, nil
		}
	}

	var privs []*ast.Privilege
	for {
		priv, err := p.parsePrivilege()
		if err != nil {
			return false, nil, err
		}
		privs = append(privs, priv)

		if p.curIs(',') {
			p.advance() // consume ','
			continue
		}
		break
	}
	return false, privs, nil
}

// parsePrivilege parses one privilege: a run of one or more name tokens
// (keywords or identifiers), joining multi-word privileges (e.g.
// CREATE MATERIALIZED VIEW) with single spaces and dotted class names (e.g.
// SNOWFLAKE.CORE.BUDGET) with dots. The run stops at ON, a comma, or any
// non-name token. Requires at least one name token.
func (p *Parser) parsePrivilege() (*ast.Privilege, error) {
	if !p.isPrivilegeWord(p.cur.Type) || p.curIs(kwGRANT) {
		return nil, p.syntaxErrorAtCur()
	}

	startLoc := p.cur.Loc
	var b strings.Builder
	endLoc := p.cur.Loc

	first := p.advance()
	b.WriteString(strings.ToUpper(first.Str))
	endLoc = first.Loc

	for {
		// Dotted continuation: name . name (class privilege).
		if p.curIs('.') && p.isPrivilegeWord(p.peekNext().Type) {
			p.advance() // consume '.'
			part := p.advance()
			b.WriteByte('.')
			b.WriteString(strings.ToUpper(part.Str))
			endLoc = part.Loc
			continue
		}
		// Space-separated continuation: stop at ON / comma / structural tokens.
		if p.curIs(kwON) || p.curIs(',') {
			break
		}
		if !p.isPrivilegeWord(p.cur.Type) {
			break
		}
		part := p.advance()
		b.WriteByte(' ')
		b.WriteString(strings.ToUpper(part.Str))
		endLoc = part.Loc
	}

	name := b.String()
	if strings.HasPrefix(name, "ALL ") && !strings.HasSuffix(name, " PRIVILEGES") && name != "ALL PROCEDURE" {
		// ALL [ INHERITED ] [ CALLER ] PRIVILEGES. The server takes ALL
		// PROCEDURE too, which no page documents.
		return nil, p.syntaxErrorAtCur()
	}
	return &ast.Privilege{
		Name: name,
		Loc:  ast.Loc{Start: startLoc.Start, End: endLoc.End},
	}, nil
}

// isPrivilegeWord reports whether a token type may appear inside a privilege
// name. Identifiers and any keyword qualify; structural punctuation and EOF do
// not. ON is excluded because it terminates the privilege list. The lexer emits
// most privilege words (SELECT, USAGE, CREATE, ...) as keywords, but some
// (e.g. PROVISIONED, THROUGHPUT, BUDGET) arrive as identifiers.
func (p *Parser) isPrivilegeWord(tokType int) bool {
	if tokType == kwON {
		return false
	}
	if tokType == tokIdent || tokType == tokQuotedIdent {
		return true
	}
	// Any keyword token (kw* constants are >= 700) is a valid privilege word.
	return tokType >= 700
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
// of an ON clause. startLoc is the Loc of the first object-type token.
//
// The object type is open-ended and may be multiple words (TABLE, MATERIALIZED
// VIEW, CORTEX SEARCH SERVICE, STORAGE LIFECYCLE POLICY, ...). The boundary
// between the type and the object name is purely structural: the words of the
// ON target are a sequence of space-separated "name units" (each unit a dotted
// identifier path such as mydb.public.t), and the LAST unit is the object name
// while every preceding unit forms the object type. This needs no fixed type
// vocabulary, so new Snowflake object types parse without code changes.
func (p *Parser) parseGrantTargetObject(startLoc ast.Loc) (*ast.GrantTarget, error) {
	// Collect the type words (everything before the final name unit). We read
	// one name unit, then keep reading while another name unit follows, shifting
	// the previous unit into the type. The final unit is the object name.
	var typeWords []string
	typed := p.curIs(kwTABLE) // reserved, so never the name itself
	name, err := p.parseGrantNameUnit()
	if err != nil {
		return nil, err
	}

	for p.startsGrantNameUnit() {
		// The unit we just parsed is actually part of the type; absorb it and
		// read the next unit as the new (tentative) name.
		typeWords = append(typeWords, objectNameToType(name))
		name, err = p.parseGrantNameUnit()
		if err != nil {
			return nil, err
		}
	}

	if typed && len(typeWords) == 0 {
		return nil, p.syntaxErrorAtCur()
	}
	target := &ast.GrantTarget{
		Kind:       ast.GrantTargetObject,
		ObjectType: strings.Join(typeWords, " "),
		Name:       name,
		Loc:        ast.Loc{Start: startLoc.Start},
	}

	// Optional FUNCTION/PROCEDURE argument-type signature. A name with no type
	// before it is a table's.
	if p.curIs('(') && len(typeWords) > 0 {
		sig, err := p.parseGrantSignature()
		if err != nil {
			return nil, err
		}
		target.Signature = sig
	}

	target.Loc.End = p.prev.Loc.End
	return target, nil
}

// startsGrantNameUnit reports whether the current token can begin another
// space-separated name unit inside an ON target — i.e. it is a name word and
// not a clause terminator. The object form's run ends at TO/FROM (the grantee
// clause), '(' (a signature), comma, or EOF.
func (p *Parser) startsGrantNameUnit() bool {
	switch {
	case p.curIs(kwTO), p.curIs(kwFROM), p.curIs('('), p.curIs(','), p.curIs(tokEOF):
		return false
	}
	return p.isObjectTypeWord(p.cur.Type)
}

// parseGrantNameUnit parses one space-separated name unit: a dotted identifier
// path (one or more name parts joined by dots). Mirrors parseObjectName but is
// used to walk the ON target word-by-word. The type-vs-name split is decided by
// the caller; this only consumes a single dotted unit.
func (p *Parser) parseGrantNameUnit() (*ast.ObjectName, error) {
	if !p.isObjectTypeWord(p.cur.Type) {
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseObjectName()
}

// objectNameToType renders a single-word object-type unit (parsed as an
// ObjectName) back to its uppercased source word. Object-type words are always
// single, unquoted identifiers/keywords, so the unit's Name part carries the
// text. A dotted unit here would be malformed input; we still render it
// faithfully so the error surfaces downstream rather than silently dropping it.
func objectNameToType(n *ast.ObjectName) string {
	return strings.ToUpper(n.String())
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

// parsePluralObjectType parses the plural object-type words of an
// ALL/FUTURE ... IN form (e.g. TABLES, EXTERNAL TABLES, MATERIALIZED VIEWS).
// It consumes name words until the IN keyword, so it is open-ended over
// Snowflake's growing object-type set. The loop also stops at the grantee
// keywords (TO/FROM) so that malformed input missing IN fails at a meaningful
// position rather than swallowing the grantee clause. Requires at least one
// word.
func (p *Parser) parsePluralObjectType() (string, error) {
	if !p.isObjectTypeWord(p.cur.Type) || p.curIs(kwIN) {
		return "", p.syntaxErrorAtCur()
	}

	var words []string
	for p.isObjectTypeWord(p.cur.Type) {
		switch {
		case p.curIs(kwIN), p.curIs(kwTO), p.curIs(kwFROM):
			return strings.Join(words, " "), nil
		}
		tok := p.advance()
		words = append(words, strings.ToUpper(tok.Str))
	}
	return strings.Join(words, " "), nil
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

// parseGrantSignature parses a FUNCTION/PROCEDURE argument-type signature
// following the object name: ( [ data_type [, data_type ...] ] ). Each argument
// is a full Snowflake data type, so it reuses parseDataType and therefore
// handles parameterized and multi-word types such as NUMBER(38,0),
// VARCHAR(100), DOUBLE PRECISION, and ARRAY. Returns a non-nil (possibly empty)
// slice so callers can distinguish "()" from "no signature". On entry cur is
// '('.
func (p *Parser) parseGrantSignature() ([]*ast.TypeName, error) {
	p.advance() // consume '('

	sig := []*ast.TypeName{}
	for !p.curIs(')') && !p.curIs(tokEOF) {
		dt, err := p.parseDataType()
		if err != nil {
			return nil, err
		}
		sig = append(sig, dt)
		if p.curIs(',') {
			p.advance() // consume ','
			continue
		}
		break
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return sig, nil
}

// parseGrantee parses the recipient after TO (GRANT) or the subject after FROM
// (REVOKE). The TO/FROM keyword has already been consumed.
//
//	[ROLE] <name>            (bare name defaults to ROLE)
//	DATABASE ROLE <name>
//	USER <name>
//	SHARE <name>
//	APPLICATION <name>
//	APPLICATION ROLE <name>
//	<class> ROLE <instance>!<role>   (class instance role)
func (p *Parser) parseGrantee() (*ast.Grantee, error) {
	startLoc := p.cur.Loc
	var kind ast.GranteeKind
	bare := false

	switch {
	case p.curIs(kwROLE):
		p.advance() // consume ROLE
		kind = ast.GranteeRole
	case p.curIs(kwDATABASE):
		p.advance() // consume DATABASE
		if _, err := p.expect(kwROLE); err != nil {
			return nil, err
		}
		kind = ast.GranteeDatabaseRole
	case p.curIs(kwUSER):
		p.advance() // consume USER
		kind = ast.GranteeUser
	case p.curIs(kwSHARE):
		p.advance() // consume SHARE
		kind = ast.GranteeShare
	case p.curIs(kwAPPLICATION):
		p.advance() // consume APPLICATION
		if p.curIs(kwROLE) {
			p.advance() // consume ROLE
			kind = ast.GranteeApplicationRole
		} else {
			kind = ast.GranteeApplication
		}
	default:
		// Bare role name: TO <role_name> with the ROLE keyword omitted.
		// Only a name-like token is acceptable here.
		if !p.isGranteeNameStart(p.cur.Type) {
			return nil, p.syntaxErrorAtCur()
		}
		kind = ast.GranteeRole
		bare = true
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}

	// Class instance role: <class_name> ROLE <instance>!<role>, e.g.
	// SHOW GRANTS TO SNOWFLAKE.CORE.BUDGET ROLE cost.budgets.my_budget!ADMIN.
	// Only a bare leading name can be a class name (the keyworded forms above
	// already consumed their kind keyword).
	if bare && p.curIs(kwROLE) {
		p.advance() // consume ROLE
		instance, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokBang); err != nil {
			return nil, err
		}
		role, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		return &ast.Grantee{
			Kind:         ast.GranteeClassRole,
			Name:         instance,
			Class:        name,
			InstanceRole: role,
			Loc:          ast.Loc{Start: startLoc.Start, End: p.prev.Loc.End},
		}, nil
	}

	return &ast.Grantee{
		Kind: kind,
		Name: name,
		Loc:  ast.Loc{Start: startLoc.Start, End: p.prev.Loc.End},
	}, nil
}

// parsePrivilegeGrantee reads the grantee of privileges or of OWNERSHIP, which
// is never a class instance's role: those hold the privileges their class gives.
func (p *Parser) parsePrivilegeGrantee() (*ast.Grantee, error) {
	g, err := p.parseGrantee()
	if err == nil && g.Kind == ast.GranteeClassRole {
		return nil, &ParseError{
			Position: g.Loc.Start, End: g.Loc.End,
			Message: "syntax error: a class role takes no privileges",
		}
	}
	return g, err
}

// isGranteeNameStart reports whether tokType can begin a bare grantee role
// name. Identifiers and keywords qualify (so a system role like PUBLIC, which
// the lexer emits as a keyword, is accepted), but structural punctuation and
// EOF do not — guarding against "GRANT ... TO" with nothing following.
func (p *Parser) isGranteeNameStart(tokType int) bool {
	if tokType == tokIdent || tokType == tokQuotedIdent {
		return true
	}
	return tokType >= 700
}
