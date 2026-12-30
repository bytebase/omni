package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Listings, read as ast.ObjectStmt: CREATE EXTERNAL LISTING, CREATE
// ORGANIZATION LISTING, and ALTER and DROP LISTING, which act on both
// ---------------------------------------------------------------------------

func init() {
	registerObject(&objectForm{
		words:  []string{"EXTERNAL", "LISTING"},
		create: parseCreateExternalListing,
		// https://docs.snowflake.com/en/sql-reference/sql/create-listing
	})
	registerObject(&objectForm{
		words:  []string{"ORGANIZATION", "LISTING"},
		create: parseCreateOrganizationListing,
		mods:   modOrReplace, // the page writes none, and the server takes it
		// https://docs.snowflake.com/en/sql-reference/sql/create-organization-listing
	})
	registerObject(&objectForm{
		words:  []string{"LISTING"},
		create: parseCreatePlainListing,
		alter:  parseAlterListing,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-listing
		drop: true,
	})
}

// parseCreateExternalListing reads what follows the name of
//
//	CREATE EXTERNAL LISTING [ IF NOT EXISTS ] <name>
//	  [ { SHARE <share_name> | APPLICATION PACKAGE <package_name> } ]
//	  AS '<yaml_manifest_string>'
//	  [ PUBLISH = { TRUE | FALSE } ] [ REVIEW = { TRUE | FALSE } ] [ COMMENT = '<string>' ]
//	CREATE EXTERNAL LISTING [ IF NOT EXISTS ] <name>
//	  [ { SHARE <share_name> | APPLICATION PACKAGE <package_name> } ]
//	  FROM '<yaml_manifest_stage_location>'
//	  [ PUBLISH = { TRUE | FALSE } ] [ REVIEW = { TRUE | FALSE } ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-listing
func parseCreateExternalListing(p *Parser, s *ast.ObjectStmt) error {
	return p.parseCreateListing(s)
}

// parseCreateOrganizationListing reads what follows the name of
//
//	CREATE ORGANIZATION LISTING [ IF NOT EXISTS ] <name>
//	  [ { SHARE <share_name> | APPLICATION PACKAGE <package_name> } ]
//	  { AS '<yaml_manifest_string>' | FROM '<yaml_manifest_stage_location>' }
//	  [ PUBLISH = { TRUE | FALSE } ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-organization-listing
func parseCreateOrganizationListing(p *Parser, s *ast.ObjectStmt) error {
	return p.parseCreateListing(s)
}

// parseCreateListing reads a listing's source, its manifest and properties.
func (p *Parser) parseCreateListing(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.curIs(kwSHARE):
		p.advance() // consume SHARE
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "SHARE", start).Names = []*ast.ObjectName{name}
	case p.acceptWords("APPLICATION", "PACKAGE"):
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "APPLICATION PACKAGE", start).Names = []*ast.ObjectName{name}
	}
	var err error
	if p.curIs(kwFROM) && s.Kind != "LISTING" {
		err = p.parseObjectSource(s, "FROM")
	} else {
		err = p.parseObjectAsString(s)
	}
	if err != nil {
		return err
	}
	_, err = p.parseObjectProperties(s, "", false)
	return err
}

// parseCreatePlainListing reads what follows the name of CREATE LISTING, which
// no page documents: a CREATE EXTERNAL LISTING with no FROM, or
//
//	CREATE LISTING <name> IN DATA EXCHANGE <exchange> [ <property> = <value> ... ]
func parseCreatePlainListing(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if !p.acceptWords("IN", "DATA", "EXCHANGE") {
		return p.parseCreateListing(s)
	}
	name, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "IN DATA EXCHANGE", start).Names = []*ast.ObjectName{name}
	_, err = p.parseObjectProperties(s, "", false)
	return err
}

// parseAlterListing reads what follows the name of
//
//	ALTER LISTING [ IF EXISTS ] <name> [ { PUBLISH | UNPUBLISH | REVIEW } ]
//	ALTER LISTING [ IF EXISTS ] <name> AS '<yaml_manifest_string>'
//	  [ PUBLISH = { TRUE | FALSE } ] [ REVIEW = { TRUE | FALSE } ] [ COMMENT = '<string>' ]
//	ALTER LISTING <name> ADD VERSION [ [ IF NOT EXISTS ] <version_name> ]
//	  FROM <yaml_manifest_stage_location> [ COMMENT = '<string>' ]
//	ALTER LISTING [ IF EXISTS ] <name> { ADD | REMOVE } TARGETS <manifest>
//	ALTER LISTING [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER LISTING [ IF EXISTS ] <name> SET COMMENT = '<string>'
//
// The page's examples write the stage location as @<stage>[/<path>] and the
// manifest as a string ($$...$$).
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-listing
func parseAlterListing(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("PUBLISH"):
		p.addObjectKeywordsClause(s, "PUBLISH", start)
		return nil
	case p.acceptWords("UNPUBLISH"):
		p.addObjectKeywordsClause(s, "UNPUBLISH", start)
		return nil
	case p.acceptWords("REVIEW"):
		p.addObjectKeywordsClause(s, "REVIEW", start)
		return nil
	case p.curIs(kwAS):
		if err := p.parseObjectAsString(s); err != nil {
			return err
		}
		_, err := p.parseObjectProperties(s, "", false)
		return err
	case p.atWords("ADD", "TARGETS"), p.atWords("REMOVE", "TARGETS"):
		verb := p.advance().Str
		p.advance() // consume TARGETS
		if !p.curIs(tokString) {
			return p.syntaxErrorAtCur()
		}
		lit, err := p.parseCopyLiteral()
		if err != nil {
			return err
		}
		c := p.addObjectKeywordsClause(s, strings.ToUpper(verb)+" TARGETS", start)
		c.Options = []*ast.CopyOption{{Lit: lit, Loc: lit.Loc}}
		return nil
	case p.curIs(tokEOF) || p.curIs(';'):
		// ALTER LISTING <name> with no action: the page writes the action
		// in brackets.
		return nil
	}
	return p.parseAlterObjectActions(s, actSet|actUnset|actRename|actVersions)
}
