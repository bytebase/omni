package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// APPLICATION PACKAGE (Native Apps), read as an ast.ObjectStmt
// ---------------------------------------------------------------------------

func init() {
	registerObject(&objectForm{
		words:  []string{"APPLICATION", "PACKAGE"},
		with:   true,
		create: parseCreateApplicationPackage,
		alter:  parseAlterApplicationPackage,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-application-package
		drop: true,
	})
}

// parseCreateApplicationPackage reads what follows the name of
//
//	CREATE APPLICATION PACKAGE [ IF NOT EXISTS ] <name>
//	  [ DATA_RETENTION_TIME_IN_DAYS = <integer> ]
//	  [ MAX_DATA_EXTENSION_TIME_IN_DAYS = <integer> ]
//	  [ DEFAULT_DDL_COLLATION = '<collation_specification>' ]
//	  [ COMMENT = '<string_literal>' ] [ DISTRIBUTION = { INTERNAL | EXTERNAL } ]
//	  [ LISTING_AUTO_REFRESH = { TRUE | FALSE } ] [ MULTIPLE_INSTANCES = TRUE ]
//	  [ ENABLE_RELEASE_CHANNELS = { TRUE | FALSE } ]
//	  [ AUTOMATIC_APPLICATION_MAINTENANCE = { TRUE | FALSE } ]
//	  [ [ WITH ] TAG ( <tag_name> = '<tag_value>' [ , ... ] ) ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-application-package
func parseCreateApplicationPackage(p *Parser, s *ast.ObjectStmt) error {
	return p.parseObjectPropertiesAndTags(s)
}

// parseAlterApplicationPackage reads what follows the name of
//
//	ALTER APPLICATION PACKAGE [ IF EXISTS ] <name> SET <property> [ ... ]
//	ALTER APPLICATION PACKAGE [ IF EXISTS ] <name> UNSET <property> [ , ... ]
//	ALTER APPLICATION PACKAGE [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER APPLICATION PACKAGE <name> SET TAG <tag_name> = '<tag_value>' [ , ... ]
//	ALTER APPLICATION PACKAGE <name> UNSET TAG <tag_name> [ , ... ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-package
//
// and of its version, release channel and release directive pages:
//
//	ALTER APPLICATION PACKAGE <name> ADD VERSION [ <version> ] USING '<path>' [ LABEL = '<label>' ]
//	ALTER APPLICATION PACKAGE <name> DROP VERSION <version> [ ASYNC ]
//	ALTER APPLICATION PACKAGE <name> ADD PATCH [ <patch_num> ] FOR VERSION [ <version> ]
//	  USING '<path>' [ LABEL = '<label>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-package-version
//
//	ALTER APPLICATION PACKAGE <name> REGISTER VERSION [ <version> ] USING '<path>' [ LABEL = '<label>' ]
//	ALTER APPLICATION PACKAGE <name> DEREGISTER VERSION <version>
//	ALTER APPLICATION PACKAGE <name> MODIFY RELEASE CHANNEL <channel> <channel_action>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-package-release-channel
//
//	ALTER APPLICATION PACKAGE <name> MODIFY RELEASE DIRECTIVE <directive> <directive_action>
//	ALTER APPLICATION PACKAGE <name> SET DEFAULT RELEASE DIRECTIVE
//	  VERSION = <version> PATCH = <patch_num> [ <upgrade_property> ... ]
//	ALTER APPLICATION PACKAGE <name> SET RELEASE DIRECTIVE <directive>
//	  ACCOUNTS = ( <org>.<account> [ , ... ] ) VERSION = <version> PATCH = <patch_num>
//	  [ <upgrade_property> ... ] [ FORCE ]
//	ALTER APPLICATION PACKAGE <name> UNSET RELEASE DIRECTIVE <directive>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-package-release-directive
func parseAlterApplicationPackage(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case !s.IfExists && p.atWords("ADD", "VERSION", "FROM"):
		// No page writes ADD VERSION FROM, ADD LIVE VERSION or COMMIT.
		p.advance() // consume ADD
		p.advance() // consume VERSION
		p.addObjectKeywordsClause(s, "ADD VERSION", start)
		return p.parseObjectSource(s, "FROM")
	case !s.IfExists && p.acceptWords("ADD", "LIVE", "VERSION"):
		p.addObjectKeywordsClause(s, "ADD LIVE VERSION", start)
		return nil
	case !s.IfExists && p.acceptWords("COMMIT"):
		p.addObjectKeywordsClause(s, "COMMIT", start)
		return nil
	case p.acceptWords("ADD", "VERSION"):
		return p.parseApplicationPackageVersionUsing(s, "ADD VERSION", start)
	case p.acceptWords("REGISTER", "VERSION"):
		return p.parseApplicationPackageVersionUsing(s, "REGISTER VERSION", start)
	case p.acceptWords("ADD", "PATCH"):
		if p.curIs(tokInt) {
			if _, err := p.parseApplicationLiteralClause(s, "ADD PATCH", start, tokInt); err != nil {
				return err
			}
		} else {
			p.addObjectKeywordsClause(s, "ADD PATCH", start)
		}
		start := p.cur.Loc.Start
		if err := p.expectWords("FOR", "VERSION"); err != nil {
			return err
		}
		return p.parseApplicationPackageVersionUsing(s, "FOR VERSION", start)
	case p.acceptWords("DROP", "VERSION"):
		if _, err := p.parseApplicationNamedClause(s, "DROP VERSION", start); err != nil {
			return err
		}
		if start := p.cur.Loc.Start; p.acceptWords("ASYNC") {
			p.addObjectKeywordsClause(s, "ASYNC", start)
		}
		return nil
	case p.acceptWords("DEREGISTER", "VERSION"):
		_, err := p.parseApplicationNamedClause(s, "DEREGISTER VERSION", start)
		return err
	case p.acceptWords("MODIFY", "RELEASE", "CHANNEL"):
		if _, err := p.parseApplicationNamedClause(s, "MODIFY RELEASE CHANNEL", start); err != nil {
			return err
		}
		return p.parseApplicationReleaseChannelAction(s)
	case p.atWords("MODIFY", "RELEASE", "DIRECTIVE"):
		return p.parseApplicationModifyReleaseDirective(s)
	}
	if ok, err := p.parseApplicationSetReleaseDirective(s); err != nil || ok {
		return err
	}
	ok, err := p.parseObjectAlterCommon(s, actSet|actUnset|actRename|actTags)
	if err != nil || ok {
		return err
	}
	return p.syntaxErrorAtCur()
}

// parseApplicationPackageVersionUsing reads
// [ <version> ] USING { '<path>' | @<stage>[/<path>] } [ LABEL = '<label>' ] after ADD VERSION,
// REGISTER VERSION or ADD PATCH [ <num> ] FOR VERSION, whose keywords start
// began: a clause of those keywords naming the version, and a USING clause
// holding the path and label.
func (p *Parser) parseApplicationPackageVersionUsing(s *ast.ObjectStmt, keywords string, start int) error {
	c := p.addObjectKeywordsClause(s, keywords, start)
	if !p.curIsWord("USING") {
		version, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		c.Names = []*ast.ObjectName{version}
		c.Loc.End = p.prev.Loc.End
	}
	start = p.cur.Loc.Start
	if err := p.expectWords("USING"); err != nil {
		return err
	}
	src, err := p.parseObjectSourceValue()
	if err != nil {
		return err
	}
	using := p.addObjectKeywordsClause(s, "USING", start)
	using.Options = []*ast.CopyOption{src}
	if p.curWord("LABEL") {
		return p.parseApplicationSetting(using, "LABEL", propString)
	}
	return nil
}

// parseApplicationReleaseChannelAction reads what follows
// MODIFY RELEASE CHANNEL <channel>:
//
//	{ ADD | DROP } VERSION <version>
//	{ ADD | REMOVE | SET } ACCOUNTS = ( <org>.<account> [ , ... ] )
//	SET DEFAULT RELEASE DIRECTIVE VERSION = <version> PATCH = <patch_num> [ ... ]
//	SET RELEASE DIRECTIVE <directive> ACCOUNTS = ( ... ) VERSION = <version> PATCH = <patch_num> [ ... ]
//	MODIFY RELEASE DIRECTIVE <directive> <directive_action>
//	UNSET RELEASE DIRECTIVE <directive>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-package-release-channel
func (p *Parser) parseApplicationReleaseChannelAction(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("ADD", "VERSION"):
		_, err := p.parseApplicationNamedClause(s, "ADD VERSION", start)
		return err
	case p.acceptWords("DROP", "VERSION"):
		_, err := p.parseApplicationNamedClause(s, "DROP VERSION", start)
		return err
	case p.atWords("MODIFY", "RELEASE", "DIRECTIVE"):
		return p.parseApplicationModifyReleaseDirective(s)
	}
	if ok, err := p.parseApplicationSetReleaseDirective(s); err != nil || ok {
		return err
	}
	for _, verb := range []string{"ADD", "REMOVE", "SET"} {
		if p.curIsWord(verb) && p.peekIsWord("ACCOUNTS") {
			p.advance() // consume the verb
			return p.parseApplicationAccounts(p.addObjectKeywordsClause(s, verb, start))
		}
	}
	return p.syntaxErrorAtCur()
}

// parseApplicationSetReleaseDirective reads one of
//
//	SET DEFAULT RELEASE DIRECTIVE VERSION = <version> PATCH = <patch_num>
//	  [ UPGRADE_AFTER = '<timestamp>' ] [ UPGRADE_IN_MAINTENANCE_WINDOW = { TRUE | FALSE } ]
//	  [ UPGRADE_DEADLINE = '<timestamp>' ]
//	SET RELEASE DIRECTIVE <directive> ACCOUNTS = ( ... ) VERSION = <version>
//	  PATCH = <patch_num> [ ... ] [ FORCE ]
//	UNSET RELEASE DIRECTIVE <directive>
//
// when one starts at cur, and reports whether it did. The release channel page
// writes no FORCE, and the server reads it there too.
func (p *Parser) parseApplicationSetReleaseDirective(s *ast.ObjectStmt) (bool, error) {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("SET", "DEFAULT", "RELEASE", "DIRECTIVE"):
		return true, p.parseApplicationReleaseVersion(p.addObjectKeywordsClause(s, "SET DEFAULT RELEASE DIRECTIVE", start), true)
	case p.acceptWords("SET", "RELEASE", "DIRECTIVE"):
		c, err := p.parseApplicationNamedClause(s, "SET RELEASE DIRECTIVE", start)
		if err != nil {
			return true, err
		}
		if err := p.parseApplicationAccounts(c); err != nil {
			return true, err
		}
		if err := p.parseApplicationReleaseVersion(c, true); err != nil {
			return true, err
		}
		if start := p.cur.Loc.Start; p.acceptWords("FORCE") {
			p.addObjectKeywordsClause(s, "FORCE", start)
		}
		return true, nil
	case p.acceptWords("UNSET", "RELEASE", "DIRECTIVE"):
		_, err := p.parseApplicationNamedClause(s, "UNSET RELEASE DIRECTIVE", start)
		return true, err
	}
	return false, nil
}

// parseApplicationModifyReleaseDirective reads
//
//	MODIFY RELEASE DIRECTIVE <directive>
//	  { VERSION = <version> PATCH = <patch_num> [ <upgrade_property> ... ]
//	  | ADD ACCOUNTS = ( <org>.<account> [ , ... ] ) [ VERSION = <version> PATCH = <patch_num> ] [ FORCE ]
//	  | REMOVE ACCOUNTS = ( <org>.<account> [ , ... ] ) [ VERSION = <version> PATCH = <patch_num> ] }
//
// cur is MODIFY.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-application-package-release-directive
func (p *Parser) parseApplicationModifyReleaseDirective(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if err := p.expectWords("MODIFY", "RELEASE", "DIRECTIVE"); err != nil {
		return err
	}
	c, err := p.parseApplicationNamedClause(s, "MODIFY RELEASE DIRECTIVE", start)
	if err != nil {
		return err
	}
	start = p.cur.Loc.Start
	for _, verb := range []string{"ADD", "REMOVE"} {
		if p.curIsWord(verb) && p.peekIsWord("ACCOUNTS") {
			p.advance() // consume the verb
			c := p.addObjectKeywordsClause(s, verb, start)
			if err := p.parseApplicationAccounts(c); err != nil {
				return err
			}
			if p.curWord("VERSION") {
				if err := p.parseApplicationReleaseVersion(c, false); err != nil {
					return err
				}
			}
			if start := p.cur.Loc.Start; p.acceptWords("FORCE") {
				p.addObjectKeywordsClause(s, "FORCE", start)
			}
			return nil
		}
	}
	return p.parseApplicationReleaseVersion(c, true)
}

// parseApplicationAccounts reads ACCOUNTS = ( <org_name>.<account_name>
// [ , ... ] ) into c. The server takes a name of any number of parts.
func (p *Parser) parseApplicationAccounts(c *ast.ObjectClause) error {
	return p.parseApplicationSetting(c, "ACCOUNTS", propNames)
}

// parseApplicationReleaseVersion reads VERSION = <version> PATCH = <patch_num>
// into c, and the upgrade properties that may follow when more is set. The
// server reads VERSION and PATCH as keywords, in that order, and any property
// after them.
func (p *Parser) parseApplicationReleaseVersion(c *ast.ObjectClause, more bool) error {
	if err := p.parseApplicationSetting(c, "VERSION", propName); err != nil {
		return err
	}
	if err := p.parseApplicationSetting(c, "PATCH", propUnsigned); err != nil {
		return err
	}
	for more && p.startsProperty() {
		opt, err := p.parseProperty()
		if err != nil {
			return err
		}
		c.Options = append(c.Options, opt)
		c.Loc.End = p.prev.Loc.End
	}
	return nil
}
