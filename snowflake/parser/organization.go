package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Organization objects, read as ast.ObjectStmt: ORGANIZATION USER,
// ORGANIZATION USER GROUP, ORGANIZATION ACCOUNT, ORGANIZATION PROFILE, and
// ALTER ORGANIZATION itself
// ---------------------------------------------------------------------------

func init() {
	registerObject(&objectForm{
		words: []string{"ORGANIZATION"},
		alter: parseAlterOrganization,
		// ALTER ORGANIZATION names no object and takes no IF EXISTS.
		alterNoName: true,
	})
	registerObject(&objectForm{
		words:  []string{"ORGANIZATION", "USER"},
		create: parseCreateOrganizationUser,
		alter:  parseAlterOrganizationUser,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-organization-user
		strictDrop: true,
	})
	registerObject(&objectForm{
		words:  []string{"ORGANIZATION", "USER", "GROUP"},
		create: parseCreateOrganizationUserGroup,
		alter:  parseAlterOrganizationUserGroup,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-organization-user-group
		strictDrop: true,
	})
	registerObject(&objectForm{
		words:  []string{"ORGANIZATION", "ACCOUNT"},
		create: parseCreateOrganizationAccount,
		alter:  parseAlterOrganizationAccount,
		mods:   modOrReplace, // the page writes none, and the server takes it
		// ALTER ORGANIZATION ACCOUNT acts on the current account: it names
		// none and takes no IF EXISTS.
		alterNoName: true,
		noIfExists:  true,
	})
	registerObject(&objectForm{
		words:  []string{"ORGANIZATION", "PROFILE"},
		create: parseCreateOrganizationProfile,
		mods:   modOrReplace, // the page writes none, and the server takes it
		alter:  parseAlterOrganizationProfile,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-organization-profile
		drop: true,
	})
}

// parseCreateOrganizationUser reads what follows the name of
//
//	CREATE ORGANIZATION USER [ IF NOT EXISTS ] <name>
//	  [ EMAIL = '<string>' ] [ LOGIN_NAME = '<string>' ] [ DISPLAY_NAME = '<string>' ]
//	  [ FIRST_NAME = '<string>' ] [ MIDDLE_NAME = '<string>' ] [ LAST_NAME = '<string>' ]
//	  [ TYPE = { PERSON | SERVICE } ] [ COMMENT = '<string>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-organization-user
func parseCreateOrganizationUser(p *Parser, s *ast.ObjectStmt) error {
	return p.parseObjectPropertiesAndTags(s)
}

// parseAlterOrganizationUser reads what follows the name of
//
//	ALTER ORGANIZATION USER [ IF EXISTS ] <name> SET <property> [ ... ]
//	ALTER ORGANIZATION USER <name> UNSET <property> [ , ... ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-organization-user
func parseAlterOrganizationUser(p *Parser, s *ast.ObjectStmt) error {
	return p.parseAlterObjectActions(s, actSet|actUnset)
}

// parseCreateOrganizationUserGroup reads what follows the name of
//
//	CREATE ORGANIZATION USER GROUP [ IF NOT EXISTS ] <name>
//	  [ IS_GRANTABLE = { TRUE | FALSE } ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-organization-user-group
func parseCreateOrganizationUserGroup(p *Parser, s *ast.ObjectStmt) error {
	if !p.startsProperty() {
		return nil
	}
	return p.parseOrganizationUserGroupGrantable(s, "", p.cur.Loc.Start)
}

// parseOrganizationUserGroupGrantable reads IS_GRANTABLE = { TRUE | FALSE },
// the one property the server takes here, into a clause of keywords.
func (p *Parser) parseOrganizationUserGroupGrantable(s *ast.ObjectStmt, keywords string, start int) error {
	opt, err := p.parseNamedProperty("IS_GRANTABLE", propBool)
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, keywords, start).Options = []*ast.CopyOption{opt}
	return nil
}

// parseAlterOrganizationUserGroup reads what follows the name of
//
//	ALTER ORGANIZATION USER GROUP [ IF EXISTS ] <name>
//	  { ADD | REMOVE } ORGANIZATION USERS <user_name> [ , ... ]
//	ALTER ORGANIZATION USER GROUP [ IF EXISTS ] <name>
//	  SET VISIBILITY = { ALL | ACCOUNTS <account_name> [ , ... ]
//	                   | REGION GROUPS '<region_group>' [ , ... ] }
//	ALTER ORGANIZATION USER GROUP [ IF EXISTS ] <name>
//	  SET IS_GRANTABLE = { TRUE | FALSE }
//
// SET VISIBILITY's value is a clause of its own: SET VISIBILITY = ALL,
// SET VISIBILITY = ACCOUNTS with the accounts' names, or SET VISIBILITY =
// REGION GROUPS with each region group a nameless option.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-organization-user-group
func parseAlterOrganizationUserGroup(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	for _, verb := range []string{"ADD", "REMOVE"} {
		if p.acceptWords(verb, "ORGANIZATION", "USERS") {
			names, err := p.parseObjectNameList()
			if err != nil {
				return err
			}
			p.addObjectKeywordsClause(s, verb+" ORGANIZATION USERS", start).Names = names
			return nil
		}
	}
	if p.curIs(kwSET) && p.nextWord("VISIBILITY") {
		p.advance() // consume SET
		p.advance() // consume VISIBILITY
		if _, err := p.expect('='); err != nil {
			return err
		}
		switch {
		case p.acceptWords("ALL"):
			p.addObjectKeywordsClause(s, "SET VISIBILITY = ALL", start)
		case p.acceptWords("ACCOUNTS"):
			names, err := p.parseObjectNameList()
			if err != nil {
				return err
			}
			p.addObjectKeywordsClause(s, "SET VISIBILITY = ACCOUNTS", start).Names = names
		case p.acceptWords("REGION", "GROUPS"):
			groups, err := p.parseObjectStringList()
			if err != nil {
				return err
			}
			p.addObjectKeywordsClause(s, "SET VISIBILITY = REGION GROUPS", start).Options = groups
		default:
			return p.syntaxErrorAtCur()
		}
		return nil
	}
	if p.curIs(kwSET) {
		p.advance() // consume SET
		return p.parseOrganizationUserGroupGrantable(s, "SET", start)
	}
	return p.syntaxErrorAtCur()
}

// parseCreateOrganizationAccount reads what follows the name of
//
//	CREATE ORGANIZATION ACCOUNT <name>
//	  ADMIN_NAME = '<string>'
//	  { ADMIN_PASSWORD = '<string>' | ADMIN_RSA_PUBLIC_KEY = '<string>' }
//	  [ FIRST_NAME = '<string>' ] [ LAST_NAME = '<string>' ]
//	  EMAIL = '<string>' [ MUST_CHANGE_PASSWORD = { TRUE | FALSE } ]
//	  EDITION = { ENTERPRISE | BUSINESS_CRITICAL }
//	  [ REGION_GROUP = <region_group_id> ] [ REGION = <snowflake_region_id> ]
//	  [ COMMENT = '<string>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-organization-account
func parseCreateOrganizationAccount(p *Parser, s *ast.ObjectStmt) error {
	_, err := p.parseObjectProperties(s, "", false)
	return err
}

// parseAlterOrganizationAccount reads what follows ORGANIZATION ACCOUNT in
//
//	ALTER ORGANIZATION ACCOUNT SET { [ accountParams ] | [ objectParams ] | [ sessionParams ] }
//	ALTER ORGANIZATION ACCOUNT UNSET <param_name> [ , ... ]
//	ALTER ORGANIZATION ACCOUNT SET RESOURCE_MONITOR = <monitor_name>
//	ALTER ORGANIZATION ACCOUNT SET { PASSWORD | SESSION } POLICY <policy_name>
//	ALTER ORGANIZATION ACCOUNT UNSET { PASSWORD | SESSION } POLICY
//	ALTER ORGANIZATION ACCOUNT SET TAG <tag_name> = '<tag_value>' [ , ... ]
//	ALTER ORGANIZATION ACCOUNT UNSET TAG <tag_name> [ , ... ]
//
// The parameters are ALTER ACCOUNT's, which the page refers to.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-organization-account
func parseAlterOrganizationAccount(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if (p.curIs(kwSET) || p.curIs(kwUNSET)) &&
		(p.nextIs(kwPASSWORD) || p.nextIs(kwSESSION)) {
		verb := strings.ToUpper(p.cur.Str)
		snap := p.snapshot()
		p.advance() // consume SET or UNSET
		kind := strings.ToUpper(p.advance().Str)
		if p.curIs(kwPOLICY) {
			p.advance() // consume POLICY
			c := p.addObjectKeywordsClause(s, verb+" "+kind+" POLICY", start)
			if verb == "SET" {
				name, err := p.parseObjectName()
				if err != nil {
					return err
				}
				c.Names = []*ast.ObjectName{name}
				c.Loc.End = p.prev.Loc.End
			}
			return nil
		}
		// A parameter named PASSWORD or SESSION.
		p.restore(snap)
	}
	return p.parseAlterObjectActions(s, actSet|actUnset|actTags)
}

// parseCreateOrganizationProfile reads what follows the name of
//
//	CREATE ORGANIZATION PROFILE [ IF NOT EXISTS ] <name>
//	CREATE ORGANIZATION PROFILE [ IF NOT EXISTS ] <name> AS '<yaml_manifest_string>'
//	  [ VERSION <version_alias_name> ] [ PUBLISH = { TRUE | FALSE } ]
//	CREATE ORGANIZATION PROFILE [ IF NOT EXISTS ] <name> FROM @<yaml_manifest_stage_location>
//	  [ VERSION <version_alias_name> ] [ PUBLISH = { TRUE | FALSE } ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-organization-profile
func parseCreateOrganizationProfile(p *Parser, s *ast.ObjectStmt) error {
	switch {
	case p.curIs(kwAS):
		if err := p.parseObjectAsString(s); err != nil {
			return err
		}
	case p.curIs(kwFROM):
		if err := p.parseObjectSource(s, "FROM"); err != nil {
			return err
		}
	}
	if start := p.cur.Loc.Start; p.curIs(kwVERSION) && !p.nextIs('=') {
		p.advance() // consume VERSION
		name, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "VERSION", start).Names = []*ast.ObjectName{name}
	}
	_, err := p.parseObjectProperties(s, "", false)
	return err
}

// parseAlterOrganizationProfile reads what follows the name of
//
//	ALTER ORGANIZATION PROFILE [ IF EXISTS ] <name> AS '<yaml_manifest_string>'
//	ALTER ORGANIZATION PROFILE [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER ORGANIZATION PROFILE [ IF EXISTS ] <name> PUBLISH
//	ALTER ORGANIZATION PROFILE <name> ADD VERSION [ [ IF NOT EXISTS ] <version_name> ]
//	  FROM @<yaml_manifest_stage_location>
//	ALTER ORGANIZATION PROFILE <name> ADD LIVE VERSION [ [ IF NOT EXISTS ] <version_name> ] FROM LAST
//	ALTER ORGANIZATION PROFILE <name> { COMMIT | ABORT }
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-organization-profile
func parseAlterOrganizationProfile(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.curIs(kwAS):
		if err := p.parseObjectAsString(s); err != nil {
			return err
		}
		_, err := p.parseObjectProperties(s, "", false)
		return err
	case p.acceptWords("PUBLISH"):
		p.addObjectKeywordsClause(s, "PUBLISH", start)
		return nil
	}
	if ok, err := p.parseObjectVersionAction(s, false); ok || err != nil {
		return err
	}
	return p.parseAlterObjectActions(s, actRename)
}

// parseAlterOrganization reads what follows ALTER ORGANIZATION in
//
//	ALTER ORGANIZATION SET DEFAULT_TENANT_TYPE = { INTERNAL | EXTERNAL }
//	ALTER ORGANIZATION SET DOMAIN_NAMES = ( '<domain>' [ , ... ] )
//	ALTER ORGANIZATION UNSET DOMAIN_NAMES
//	ALTER ORGANIZATION SET EVENT ROUTING TABLE <name> FOR ALL APPLICATION LISTINGS
//	ALTER ORGANIZATION UNSET EVENT ROUTING TABLE FOR ALL APPLICATION LISTINGS
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-organization
// https://docs.snowflake.com/en/sql-reference/sql/alter-organization-set-event-routing-table
// https://docs.snowflake.com/en/sql-reference/sql/alter-organization-unset-event-routing-table
func parseAlterOrganization(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("SET", "EVENT", "ROUTING", "TABLE"):
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "SET EVENT ROUTING TABLE", start).Names = []*ast.ObjectName{name}
		forStart := p.cur.Loc.Start
		if err := p.expectWords("FOR", "ALL", "APPLICATION", "LISTINGS"); err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "FOR ALL APPLICATION LISTINGS", forStart)
		return nil
	case p.acceptWords("UNSET", "EVENT", "ROUTING", "TABLE", "FOR", "ALL", "APPLICATION", "LISTINGS"):
		p.addObjectKeywordsClause(s, "UNSET EVENT ROUTING TABLE FOR ALL APPLICATION LISTINGS", start)
		return nil
	}
	return p.parseAlterObjectActions(s, actSet|actUnset)
}

// parseShowOrganizationScope reads the scopes organization objects add to
// SHOW, once parseShowScope has consumed IN or FOR, and reports whether one
// started at cur:
//
//	SHOW ORGANIZATION USERS IN ORGANIZATION USER GROUP <name>
//	SHOW VERSIONS IN ORGANIZATION PROFILE <name>
//	SHOW EVENT ROUTING TABLE ON ORGANIZATION FOR ALL APPLICATION LISTINGS
//
// https://docs.snowflake.com/en/sql-reference/sql/show-organization-users
// https://docs.snowflake.com/en/sql-reference/sql/show-versions-in-organization-profile
// https://docs.snowflake.com/en/sql-reference/sql/show-event-routing-table-on-organization
func (p *Parser) parseShowOrganizationScope(stmt *ast.ShowStmt) (bool, error) {
	in := p.prev.Type == kwIN
	switch {
	case in && stmt.ObjectClass == "ORGANIZATION USERS" && p.acceptWords("ORGANIZATION", "USER", "GROUP"):
		stmt.ScopeText = "ORGANIZATION USER GROUP"
		name, err := p.parseObjectSimpleName()
		if err != nil {
			return true, err
		}
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeName = name
		return true, nil
	case in && stmt.ObjectClass == "VERSIONS" && p.acceptWords("ORGANIZATION", "PROFILE"):
		stmt.ScopeText = "ORGANIZATION PROFILE"
		name, err := p.parseObjectName()
		if err != nil {
			return true, err
		}
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeName = name
		return true, nil
	case !in && stmt.ObjectClass == "EVENT ROUTING TABLE ON ORGANIZATION" && p.acceptWords("ALL", "APPLICATION", "LISTINGS"):
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeText = "ALL APPLICATION LISTINGS"
		return true, nil
	}
	return false, nil
}
