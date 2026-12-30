package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// Versioned objects
// ---------------------------------------------------------------------------
//
// AGENT, CODE BUNDLE, DBT PROJECT, DCM PROJECT, LISTING, NOTEBOOK, NOTEBOOK
// PROJECT, ORGANIZATION PROFILE, STREAMLIT and WORKSPACE keep their files in
// versions, and the server reads one grammar for them, whichever of these forms
// an object's page gives:
//
//	CREATE <object> <name> [ FROM { '<source>' | @<stage>[/<path>] } ] ...
//	ALTER <object> <name>
//	  { ADD VERSION [ [ IF NOT EXISTS ] <version> ] FROM { '<source>' | @<stage>[/<path>] } [ <property> = <value> ... ]
//	  | ADD LIVE VERSION [ [ IF NOT EXISTS ] <version> ] FROM LAST [ <property> = <value> ... ]
//	  | COMMIT [ <property> = <value> ... ]
//	  | ABORT
//	  | PUSH [ TO { '<branch>' | @<stage>[/<path>] } ] [ <property> = <value> ... ]
//	  | PULL [ <property> = <value> ... ] }
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-streamlit
// https://docs.snowflake.com/en/sql-reference/sql/alter-listing
// https://docs.snowflake.com/en/sql-reference/sql/alter-organization-profile

// parseObjectVersionAction reads an ALTER action on an object's versions, when
// one starts at cur, and reports whether it did. git is set where PUSH and PULL
// are taken, which is everywhere but ORGANIZATION PROFILE, the one object that
// takes IF EXISTS before these actions.
func (p *Parser) parseObjectVersionAction(s *ast.ObjectStmt, git bool) (bool, error) {
	if !p.startsObjectVersionAction(git) {
		return false, nil
	}
	if s.IfExists && git {
		return true, p.syntaxErrorAtCur()
	}
	start := p.cur.Loc.Start
	var c *ast.ObjectClause
	switch {
	case p.acceptWords("ADD", "VERSION"):
		if err := p.parseObjectAddVersion(s, "ADD VERSION", start); err != nil {
			return true, err
		}
		if err := p.parseObjectSource(s, "FROM"); err != nil {
			return true, err
		}
		_, err := p.parseObjectProperties(s, "", false)
		return true, err
	case p.acceptWords("ADD", "LIVE", "VERSION"):
		if err := p.parseObjectAddVersion(s, "ADD LIVE VERSION", start); err != nil {
			return true, err
		}
		from := p.cur.Loc.Start
		if err := p.expectWords("FROM", "LAST"); err != nil {
			return true, err
		}
		p.addObjectKeywordsClause(s, "FROM LAST", from)
		_, err := p.parseObjectProperties(s, "", false)
		return true, err
	case p.acceptWords("ABORT"):
		p.addObjectKeywordsClause(s, "ABORT", start)
		return true, nil
	case p.acceptWords("COMMIT"):
		c = p.addObjectKeywordsClause(s, "COMMIT", start)
	case p.acceptWords("PULL"):
		c = p.addObjectKeywordsClause(s, "PULL", start)
	case p.acceptWords("PUSH", "TO"):
		branch, err := p.parseObjectSourceValue()
		if err != nil {
			return true, err
		}
		c = p.addObjectKeywordsClause(s, "PUSH TO", start)
		c.Options = []*ast.CopyOption{branch}
	default:
		p.advance() // consume PUSH
		c = p.addObjectKeywordsClause(s, "PUSH", start)
	}
	opts, err := p.parseProperties()
	if err != nil {
		return true, err
	}
	c.Options = append(c.Options, opts...)
	c.Loc.End = p.prev.Loc.End
	return true, nil
}

// startsObjectVersionAction reports whether cur begins an action
// parseObjectVersionAction reads. It consumes nothing.
func (p *Parser) startsObjectVersionAction(git bool) bool {
	return p.atWords("ADD", "VERSION") || p.atWords("ADD", "LIVE", "VERSION") ||
		p.atWords("COMMIT") || p.atWords("ABORT") ||
		git && (p.atWords("PUSH") || p.atWords("PULL"))
}

// parseObjectAddVersion reads the [ [ IF NOT EXISTS ] <version_name> ] after
// keywords (ADD VERSION, ADD LIVE VERSION), which the caller has consumed
// from start, into a clause. The name is absent when FROM follows.
func (p *Parser) parseObjectAddVersion(s *ast.ObjectStmt, keywords string, start int) error {
	c := p.addObjectKeywordsClause(s, keywords, start)
	if p.curIs(kwFROM) {
		return nil
	}
	ifNotExists := false
	if err := p.parseIfNotExists(&ifNotExists); err != nil {
		return err
	}
	if ifNotExists {
		c.Keywords += " IF NOT EXISTS"
	}
	name, err := p.parseVersionName()
	if err != nil {
		return err
	}
	c.Names = []*ast.ObjectName{name}
	c.Loc.End = p.prev.Loc.End
	return nil
}

// parseVersionName reads a version's name, which LAST is not: it stands for the
// newest version, in FROM LAST.
func (p *Parser) parseVersionName() (*ast.ObjectName, error) {
	if p.curWord("LAST") {
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseObjectSimpleName()
}

// parseObjectOptionalSource reads FROM { '<source>' | @<stage>[/<path>] }, when
// cur is FROM.
func (p *Parser) parseObjectOptionalSource(s *ast.ObjectStmt) error {
	if !p.curIs(kwFROM) {
		return nil
	}
	return p.parseObjectSource(s, "FROM")
}

// parseObjectSource reads FROM { '<source>' | @<stage>[/<path>] } into a clause
// of keywords.
func (p *Parser) parseObjectSource(s *ast.ObjectStmt, keywords string) error {
	start := p.cur.Loc.Start
	if _, err := p.expect(kwFROM); err != nil {
		return err
	}
	src, err := p.parseObjectSourceValue()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, keywords, start).Options = []*ast.CopyOption{src}
	return nil
}

// parseObjectSourceValue reads '<source>' or @<stage>[/<path>] as a nameless
// option, a stage verbatim in its Words.
func (p *Parser) parseObjectSourceValue() (*ast.CopyOption, error) {
	if p.curIs('@') {
		return p.parseObjectStage()
	}
	return p.parseObjectStringValue()
}

// parseObjectStage reads @<stage>[/<path>] as a nameless option whose Words
// keep the reference verbatim.
func (p *Parser) parseObjectStage() (*ast.CopyOption, error) {
	ref, err := p.parseStageRef()
	if err != nil {
		return nil, err
	}
	return &ast.CopyOption{Words: ref.Raw, Loc: ref.Loc}, nil
}

// parseObjectDropVersion reads DROP VERSION [ IF EXISTS ] <version>. cur is
// DROP.
func (p *Parser) parseObjectDropVersion(s *ast.ObjectStmt) error {
	if s.IfExists {
		return p.syntaxErrorAtCur()
	}
	start := p.cur.Loc.Start
	if err := p.expectWords("DROP", "VERSION"); err != nil {
		return err
	}
	ifExists := false
	if err := p.parseIfExists(&ifExists); err != nil {
		return err
	}
	name, err := p.parseVersionName()
	if err != nil {
		return err
	}
	c := p.addObjectKeywordsClause(s, "DROP VERSION", start)
	if ifExists {
		c.Keywords += " IF EXISTS"
	}
	c.Names = []*ast.ObjectName{name}
	return nil
}

func init() {
	registerObject(&objectForm{
		words: []string{"WORKSPACE"},
		// No page gives a CREATE or an ALTER of a workspace; the server takes both.
		create: func(p *Parser, s *ast.ObjectStmt) error {
			if err := p.parseObjectOptionalSource(s); err != nil {
				return err
			}
			return p.parseObjectPropertiesAndTags(s)
		},
		alter: func(p *Parser, s *ast.ObjectStmt) error {
			return p.parseAlterObjectActions(s, actRename|actVersions)
		},
		mods: modOrReplace,
		drop: true,
	})
}

// parseAlterVersionedObject reads the actions of a versioned object that has
// none of its own.
func parseAlterVersionedObject(p *Parser, s *ast.ObjectStmt) error {
	return p.parseAlterObjectActions(s, actSet|actUnset|actRename|actVersions)
}
