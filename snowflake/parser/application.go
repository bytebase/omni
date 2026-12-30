package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// Native Apps: APPLICATION, APPLICATION ROLE and the ALTER APPLICATION
// subcommand pages, read as ast.ObjectStmt
// ---------------------------------------------------------------------------
//
// A clause keyword followed by a bare literal rather than `= value`
// (USING '<path>', PATCH <num>) is recorded as a clause of that keyword with a
// nameless option holding the literal, which deparse writes back as written.

func init() {
	registerObject(&objectForm{
		words:  []string{"APPLICATION"},
		create: parseCreateApplication,
		alter:  parseAlterApplication,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-application
		drop: true,
	})
	registerObject(&objectForm{
		words:  []string{"APPLICATION", "ROLE"},
		create: parseCreateApplicationRole,
		alter:  parseAlterApplicationRole,
		// https://docs.snowflake.com/en/sql-reference/sql/create-application-role
		mods: modsObject,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-application-role
		drop: true,
		// nameParts stays 0: the pages write the name QNAME (<app_name>.<role_name>).
	})
	// The pages below write ALTER APPLICATION with no application name: they
	// run in an app's setup script against the app itself. Each registers its
	// leading keywords as the object's, so the name read after them is the
	// specification's or the configuration's.
	registerObject(&objectForm{
		words: []string{"APPLICATION", "SET", "SPECIFICATION"},
		alter: parseAlterApplicationSetAppSpec,
	})
	registerObject(&objectForm{
		words: []string{"APPLICATION", "DROP", "SPECIFICATION"},
		alter: parseAlterApplicationDropNamed,
	})
	registerObject(&objectForm{
		words: []string{"APPLICATION", "SET", "CONFIGURATION", "DEFINITION"},
		alter: parseAlterApplicationSetConfigurationDefinition,
	})
	registerObject(&objectForm{
		words: []string{"APPLICATION", "DROP", "CONFIGURATION", "DEFINITION"},
		alter: parseAlterApplicationDropNamed,
	})
}

// parseCreateApplication reads what follows the name of
//
//	CREATE APPLICATION <name> FROM APPLICATION PACKAGE <package_name>
//	  [ USING RELEASE CHANNEL { QA | ALPHA | DEFAULT }
//	  | USING '<path_to_version_directory>'
//	  | USING VERSION <version_identifier> [ PATCH <patch_num> ] ]
//	  [ DEBUG_MODE = { TRUE | FALSE } ] [ COMMENT = '<string_literal>' ]
//	  [ [ WITH ] TAG ( <tag_name> = '<tag_value>' [ , ... ] ) ]
//	  [ AUTHORIZE_TELEMETRY_EVENT_SHARING = { TRUE | FALSE } ]
//	  [ AUTHORIZE_RESTRICTED_PROVIDER_REMOTE_OPERATIONS_UNTIL = '<value>' ]
//	  [ WITH FEATURE POLICY = <policy_name> ]
//	CREATE APPLICATION <name> FROM LISTING <listing_name>
//	  [ USING RELEASE CHANNEL { QA | ALPHA | DEFAULT } ]
//	  [ COMMENT = ... ] [ [ WITH ] TAG ( ... ) ] [ BACKGROUND_INSTALL = { TRUE | FALSE } ]
//	  [ AUTHORIZE_TELEMETRY_EVENT_SHARING = ... ]
//	  [ AUTHORIZE_RESTRICTED_PROVIDER_REMOTE_OPERATIONS_UNTIL = ... ]
//	  [ WITH FEATURE POLICY = <policy_name> ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-application
func parseCreateApplication(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	keywords := "FROM APPLICATION PACKAGE"
	switch {
	case p.acceptWords("FROM", "APPLICATION", "PACKAGE"):
	case p.acceptWords("FROM", "LISTING"):
		keywords = "FROM LISTING"
	default:
		return p.syntaxErrorAtCur()
	}
	src, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, keywords, start).Names = []*ast.ObjectName{src}

	if start := p.cur.Loc.Start; p.curIsWord("USING") {
		switch {
		case p.acceptWords("USING", "RELEASE", "CHANNEL"):
			if _, err := p.parseApplicationNamedClause(s, "USING RELEASE CHANNEL", start); err != nil {
				return err
			}
		case keywords == "FROM LISTING":
			return p.syntaxErrorAtCur()
		case p.acceptWords("USING", "VERSION"):
			if err := p.parseApplicationUsingVersion(s, "USING VERSION", start); err != nil {
				return err
			}
		default:
			p.advance() // consume USING
			if _, err := p.parseApplicationLiteralClause(s, "USING", start, tokString); err != nil {
				return err
			}
		}
	}
	if err := p.parseObjectPropertiesAndTags(s); err != nil {
		return err
	}
	// WITH FEATURE POLICY = <policy_name>, as the page writes it, holds the
	// policy as an option, so deparse writes its '=' back. The server reads the
	// policy without the '=', which names it as SET FEATURE POLICY does.
	if start := p.cur.Loc.Start; p.acceptWords("WITH", "FEATURE", "POLICY") {
		assigned := p.curIs('=')
		if assigned {
			p.advance() // consume '='
		}
		policy, err := p.parseObjectName()
		if err != nil {
			return err
		}
		if !assigned {
			p.addObjectKeywordsClause(s, "WITH FEATURE POLICY", start).Names = []*ast.ObjectName{policy}
			return nil
		}
		opt := &ast.CopyOption{Name: "FEATURE POLICY", Words: policy.String(), Loc: ast.Loc{Start: start + len("WITH "), End: policy.Loc.End}}
		p.addObjectKeywordsClause(s, "WITH", start).Options = []*ast.CopyOption{opt}
	}
	return nil
}

// parseApplicationUsingVersion reads <version_identifier> [ PATCH <num> ] after
// USING VERSION, which start began, into a clause named keywords and a PATCH
// clause.
func (p *Parser) parseApplicationUsingVersion(s *ast.ObjectStmt, keywords string, start int) error {
	if _, err := p.parseApplicationNamedClause(s, keywords, start); err != nil {
		return err
	}
	if start := p.cur.Loc.Start; p.acceptWords("PATCH") {
		_, err := p.parseApplicationLiteralClause(s, "PATCH", start, tokInt)
		return err
	}
	return nil
}

// parseAlterApplication reads what follows the name of
//
//	ALTER APPLICATION [ IF EXISTS ] <name> SET [ COMMENT = '<string>' ]
//	  [ SHARE_EVENTS_WITH_PROVIDER = { TRUE | FALSE } ] [ DEBUG_MODE = { TRUE | FALSE } ]
//	  [ AUTHORIZE_RESTRICTED_PROVIDER_REMOTE_OPERATIONS_UNTIL = '<value>' ]
//	ALTER APPLICATION [ IF EXISTS ] <name> UNSET <property> [ , ... ]
//	ALTER APPLICATION [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER APPLICATION <name> { SET | UNSET } { FEATURE | MAINTENANCE } POLICY ...
//	ALTER APPLICATION <name> SET TAG <tag_name> = '<tag_value>' [ , ... ]
//	ALTER APPLICATION <name> UNSET TAG <tag_name> [ , ... ]
//	ALTER APPLICATION <name> SET SHARED TELEMETRY EVENTS ( '<event_definition>' [ , ... ] )
//	ALTER APPLICATION <name> SET AUTHORIZE_TELEMETRY_EVENT_SHARING = { TRUE | FALSE }
//	ALTER APPLICATION <name> UNSET REFERENCES [ ( '<reference_name>' [ , '<reference_alias>' ] ) ]
//	ALTER APPLICATION <name> UPGRADE
//	  [ USING VERSION <version_identifier> [ PATCH <patch_num> ] | USING '<path>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application
//
// and the subcommand pages that name the application:
//
//	ALTER APPLICATION <name> { APPROVE | DECLINE } SPECIFICATION <app_spec_name>
//	  SEQUENCE_NUMBER = <sequence_number>
//	ALTER APPLICATION <name> SET CONFIGURATION <config> VALUE = '<value>'
//	ALTER APPLICATION <name> UNSET CONFIGURATION <config>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-sequence-number
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-set-configuration-value
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-unset-configuration
func parseAlterApplication(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("SET", "FEATURE", "POLICY"):
		return p.parseApplicationPolicy(s, "SET FEATURE POLICY", start)
	case p.acceptWords("SET", "MAINTENANCE", "POLICY"):
		return p.parseApplicationPolicy(s, "SET MAINTENANCE POLICY", start)
	case p.acceptWords("UNSET", "FEATURE", "POLICY"):
		p.addObjectKeywordsClause(s, "UNSET FEATURE POLICY", start)
		return nil
	case p.acceptWords("UNSET", "MAINTENANCE", "POLICY"):
		p.addObjectKeywordsClause(s, "UNSET MAINTENANCE POLICY", start)
		return nil
	case p.acceptWords("SET", "SHARED", "TELEMETRY", "EVENTS"):
		opt := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		if p.curIs('(') && p.nextIs(')') {
			p.advance() // consume '('
			opt.Loc.End = p.advance().Loc.End
		} else if err := p.parseApplicationStringList(opt, 0); err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "SET SHARED TELEMETRY EVENTS", start).Options = []*ast.CopyOption{opt}
		return nil
	case p.acceptWords("UNSET", "REFERENCES"):
		c := p.addObjectKeywordsClause(s, "UNSET REFERENCES", start)
		if p.curIs('(') {
			opt := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
			if err := p.parseApplicationStringList(opt, 2); err != nil {
				return err
			}
			c.Options = []*ast.CopyOption{opt}
			c.Loc.End = p.prev.Loc.End
		}
		return nil
	case p.acceptWords("SET", "CONFIGURATION"):
		c, err := p.parseApplicationNamedClause(s, "SET CONFIGURATION", start)
		if err != nil {
			return err
		}
		return p.parseApplicationSetting(c, "VALUE", propItem)
	case p.acceptWords("UNSET", "CONFIGURATION"):
		_, err := p.parseApplicationNamedClause(s, "UNSET CONFIGURATION", start)
		return err
	case p.acceptWords("APPROVE", "SPECIFICATION"):
		c, err := p.parseApplicationNamedClause(s, "APPROVE SPECIFICATION", start)
		if err != nil {
			return err
		}
		return p.parseApplicationSetting(c, "SEQUENCE_NUMBER", propUnsigned)
	case p.acceptWords("DECLINE", "SPECIFICATION"):
		c, err := p.parseApplicationNamedClause(s, "DECLINE SPECIFICATION", start)
		if err != nil {
			return err
		}
		return p.parseApplicationSetting(c, "SEQUENCE_NUMBER", propUnsigned)
	case p.acceptWords("UPGRADE"):
		if p.acceptWords("USING", "VERSION") {
			return p.parseApplicationUsingVersion(s, "UPGRADE USING VERSION", start)
		}
		p.addObjectKeywordsClause(s, "UPGRADE", start)
		if start := p.cur.Loc.Start; p.acceptWords("USING") {
			_, err := p.parseApplicationLiteralClause(s, "USING", start, tokString)
			return err
		}
		return nil
	}
	ok, err := p.parseObjectAlterCommon(s, actSet|actUnset|actRename|actTags)
	if err != nil || ok {
		return err
	}
	return p.syntaxErrorAtCur()
}

// parseApplicationPolicy reads <policy_name> [ FORCE ] after SET FEATURE
// POLICY or SET MAINTENANCE POLICY, which start began.
func (p *Parser) parseApplicationPolicy(s *ast.ObjectStmt, keywords string, start int) error {
	policy, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, keywords, start).Names = []*ast.ObjectName{policy}
	if start := p.cur.Loc.Start; p.acceptWords("FORCE") {
		p.addObjectKeywordsClause(s, "FORCE", start)
	}
	return nil
}

// parseApplicationNamedClause reads the one name a clause takes after its
// keywords, which start began, and appends the clause. The pages write each
// such name (a version, channel, directive, specification, configuration,
// package or listing) as a single <name>.
func (p *Parser) parseApplicationNamedClause(s *ast.ObjectStmt, keywords string, start int) (*ast.ObjectClause, error) {
	name, err := p.parseObjectSimpleName()
	if err != nil {
		return nil, err
	}
	c := p.addObjectKeywordsClause(s, keywords, start)
	c.Names = []*ast.ObjectName{name}
	return c, nil
}

// parseApplicationSetting reads the property key = <value> a clause requires
// into c.
func (p *Parser) parseApplicationSetting(c *ast.ObjectClause, key string, shape objectValue) error {
	opt, err := p.parseNamedProperty(key, shape)
	if err != nil {
		return err
	}
	c.Options = append(c.Options, opt)
	c.Loc.End = p.prev.Loc.End
	return nil
}

// parseApplicationLiteralClause reads the bare literal of type typ that
// follows a clause's keywords (USING '<path>', PATCH <num>), which the caller
// consumed from start, into a clause holding it as a nameless option.
func (p *Parser) parseApplicationLiteralClause(s *ast.ObjectStmt, keywords string, start, typ int) (*ast.ObjectClause, error) {
	if !p.curIs(typ) {
		return nil, p.syntaxErrorAtCur()
	}
	lit, err := p.parseCopyLiteral()
	if err != nil {
		return nil, err
	}
	c := p.addObjectKeywordsClause(s, keywords, start)
	c.Options = []*ast.CopyOption{{Lit: lit, Loc: lit.Loc}}
	return c, nil
}

// parseApplicationStringList reads ( '<string>' [ , ... ] ) into opt.List,
// holding at most max strings when max is positive. cur is '('.
func (p *Parser) parseApplicationStringList(opt *ast.CopyOption, max int) error {
	if _, err := p.expect('('); err != nil {
		return err
	}
	for {
		if !p.curIs(tokString) || (max > 0 && len(opt.List) == max) {
			return p.syntaxErrorAtCur()
		}
		lit, err := p.parseCopyLiteral()
		if err != nil {
			return err
		}
		opt.List = append(opt.List, lit)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if _, err := p.expect(')'); err != nil {
		return err
	}
	opt.Loc.End = p.prev.Loc.End
	return nil
}

// parseAlterApplicationSetAppSpec reads what follows the specification's name
// in
//
//	ALTER APPLICATION SET SPECIFICATION <app_spec_name>
//	  TYPE = { EXTERNAL_ACCESS | SECURITY_INTEGRATION | LISTING | CONNECTION | SETTING }
//	  LABEL = '<label>' DESCRIPTION = '<description>' <type_properties>
//
// where the properties of each TYPE follow it (HOST_PORTS = ( ... ),
// OAUTH_TYPE = '...', TARGET_ACCOUNTS = '...', SERVER_APPLICATION = <name>,
// SETTING = <name>, ...).
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-set-app-spec
func parseAlterApplicationSetAppSpec(p *Parser, s *ast.ObjectStmt) error {
	_, err := p.parseObjectProperties(s, "", true)
	return err
}

// parseAlterApplicationSetConfigurationDefinition reads what follows the
// configuration's name in
//
//	ALTER APPLICATION SET CONFIGURATION DEFINITION <config>
//	  TYPE = { APPLICATION_NAME | STRING | SECRET_AUTHORIZATION } [ SECRET = <secret_name> ]
//	  LABEL = '<label>' DESCRIPTION = '<description>'
//	  APPLICATION_ROLES = ( <app_role> [ , ... ] ) [ SENSITIVE = { TRUE | FALSE } ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-set-configuration-definition
func parseAlterApplicationSetConfigurationDefinition(p *Parser, s *ast.ObjectStmt) error {
	_, err := p.parseObjectProperties(s, "", true)
	return err
}

// parseAlterApplicationDropNamed reads the end of
//
//	ALTER APPLICATION DROP SPECIFICATION <app_spec_name>
//	ALTER APPLICATION DROP CONFIGURATION DEFINITION <config>
//
// which take nothing after the name.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-drop-app-spec
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-drop-configuration-definition
func parseAlterApplicationDropNamed(p *Parser, s *ast.ObjectStmt) error {
	return nil
}

// parseCreateApplicationRole reads what follows the name of
//
//	CREATE [ OR REPLACE ] APPLICATION ROLE [ IF NOT EXISTS ] <name>
//	  [ COMMENT = '<string_literal>' ]
//	CREATE OR ALTER APPLICATION ROLE <name> [ COMMENT = '<string_literal>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-application-role
func parseCreateApplicationRole(p *Parser, s *ast.ObjectStmt) error {
	_, err := p.parseObjectProperties(s, "", false)
	return err
}

// parseAlterApplicationRole reads what follows the name of
//
//	ALTER APPLICATION ROLE [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER APPLICATION ROLE [ IF EXISTS ] <name> SET COMMENT = '<string_literal>'
//	ALTER APPLICATION ROLE [ IF EXISTS ] <name> UNSET COMMENT
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-role
func parseAlterApplicationRole(p *Parser, s *ast.ObjectStmt) error {
	ok, err := p.parseObjectAlterCommon(s, actSet|actUnset|actRename)
	if err != nil || ok {
		return err
	}
	return p.syntaxErrorAtCur()
}

// startsShowApplicationPackageScope reports whether cur, after a SHOW's
// IN APPLICATION, is PACKAGE followed by the package's name. It consumes
// nothing.
func (p *Parser) startsShowApplicationPackageScope() bool {
	return p.curIsWord("PACKAGE") && p.nextStartsShowScopeName()
}

// startsShowListingScope reports whether cur, after a SHOW's IN, is LISTING
// followed by the listing's name. It consumes nothing.
func (p *Parser) startsShowListingScope() bool {
	return p.curIsWord("LISTING") && p.nextStartsShowScopeName()
}

// nextStartsShowScopeName reports whether the token after cur can begin a
// SHOW scope's name. It consumes nothing.
func (p *Parser) nextStartsShowScopeName() bool {
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance()
	return p.startsScopeName()
}
