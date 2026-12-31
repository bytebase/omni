package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// AGENT and EXTERNAL AGENT (Cortex Agents), read as an ast.ObjectStmt
// ---------------------------------------------------------------------------

func init() {
	// CORTEX AGENT is what the server calls an agent, and reads as one.
	for _, words := range [][]string{{"AGENT"}, {"CORTEX", "AGENT"}} {
		registerObject(&objectForm{
			words:  words,
			with:   true,
			create: parseCreateAgent,
			alter:  parseAlterAgent,
			mods:   modOrReplace | modTemp | modSecure | modTempSecure,
			// https://docs.snowflake.com/en/sql-reference/sql/drop-agent
			drop: true,
		})
	}
	registerObject(&objectForm{
		words:  []string{"SNOWFLAKE", "INTELLIGENCE"},
		create: (*Parser).parseObjectPropertiesAndTags,
		alter:  parseAlterSnowflakeIntelligence,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-snowflake-intelligence
		strictDrop: true,
	})
	registerObject(&objectForm{
		words:  []string{"EXTERNAL", "AGENT"},
		create: parseCreateExternalAgent,
		alter:  parseAlterExternalAgent,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-external-agent
		drop: true,
	})
}

// parseAlterSnowflakeIntelligence reads what follows the name of
//
//	ALTER SNOWFLAKE INTELLIGENCE [ IF EXISTS ] <name>
//	  { { ADD | DROP } AGENT <agent> | SET <properties> | UNSET <property> [ , ... ]
//	  | SET TAG <tag> = <value> [ , ... ] | UNSET TAG <tag> [ , ... ] }
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-snowflake-intelligence
func parseAlterSnowflakeIntelligence(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	for _, action := range []string{"ADD", "DROP"} {
		if !p.acceptWords(action, "AGENT") {
			continue
		}
		agent, err := p.parseObjectName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, action+" AGENT", start).Names = []*ast.ObjectName{agent}
		return nil
	}
	return p.parseAlterObjectActions(s, actSet|actUnset|actTags)
}

// parseCreateAgent reads what follows the name of
//
//	CREATE [ OR REPLACE ] [ { TEMP | TEMPORARY } ] [ SECURE ] AGENT [ IF NOT EXISTS ] <name>
//	  [ COPY GRANTS ]
//	  [ SECURE = { TRUE | FALSE } ]
//	  [ COMMENT = '<comment>' ]
//	  [ PROFILE = '<profile_object>' ]
//	  FROM SPECIFICATION '<specification_text>'
//
//	CREATE [ OR REPLACE ] [ SECURE ] AGENT [ IF NOT EXISTS ] <name>
//	  [ COPY GRANTS ]
//	  [ COMMENT = '<comment>' ]
//	  FROM @<stage_path>
//
// https://docs.snowflake.com/en/sql-reference/sql/create-agent
//
// The server takes a CREATE AGENT with no FROM too, and COPY GRANTS after the
// properties.
//
// The FROM SPECIFICATION clause holds the specification as its one nameless
// option; a FROM clause holds the stage path the same way, verbatim in Words.
func parseCreateAgent(p *Parser, s *ast.ObjectStmt) error {
	copyGrants := func() {
		if start := p.cur.Loc.Start; p.startsGrants() {
			p.addObjectKeywordsClause(s, strings.ToUpper(p.cur.Str)+" GRANTS", start)
			p.acceptGrants()
			s.Clauses[len(s.Clauses)-1].Loc.End = p.prev.Loc.End
		}
	}
	copyGrants()
	if _, err := p.parseObjectProperties(s, "", false); err != nil {
		return err
	}
	if len(s.Clauses) > 0 && s.Clauses[0].Keywords == "" {
		copyGrants()
	}
	start := p.cur.Loc.Start
	if !p.curIs(kwFROM) {
		return nil
	}
	p.advance() // consume FROM
	read, keywords := p.parseObjectStage, "FROM"
	if p.acceptWords("SPECIFICATION") {
		read, keywords = p.parseObjectStringValue, "FROM SPECIFICATION"
	}
	src, err := read()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, keywords, start).Options = []*ast.CopyOption{src}
	return nil
}

// parseAlterAgent reads what follows the name of
//
//	ALTER AGENT <name> SET
//	  [ COMMENT = '<string>' ] [ PROFILE = '<string>' ] [ SECURE = { TRUE | FALSE } ]
//	ALTER AGENT <name> MODIFY LIVE VERSION SET SPECIFICATION = <specification>
//	ALTER AGENT <name> SET TAG <tag_name> = '<tag_value>' [ , ... ]
//	ALTER AGENT <name> UNSET TAG <tag_name> [ , ... ]
//
// The specification is a quoted (or dollar-quoted) YAML or JSON string.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-agent
func parseAlterAgent(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("MODIFY"):
		c := &ast.ObjectClause{Keywords: "MODIFY LIVE VERSION"}
		if !p.acceptWords("LIVE", "VERSION") {
			c.Keywords = "MODIFY VERSION"
			if err := p.expectWords("VERSION"); err != nil {
				return err
			}
			name, err := p.parseVersionName()
			if err != nil {
				return err
			}
			c.Names = []*ast.ObjectName{name}
		}
		if p.acceptWords("UNSET", "ALIAS") {
			c.Keywords += " UNSET"
			c.Keys = []string{"ALIAS"}
		} else {
			c.Keywords += " SET"
			if err := p.expectWords("SET"); err != nil {
				return err
			}
			if err := p.parseAgentVersionProperties(c); err != nil {
				return err
			}
		}
		c.Loc = ast.Loc{Start: start, End: p.prev.Loc.End}
		s.Clauses = append(s.Clauses, c)
		return nil
	case p.atWords("DROP", "VERSION"):
		return p.parseObjectDropVersion(s)
	}
	if err := p.parseAlterObjectActions(s, actSet|actUnset|actTags|actVersions); err != nil {
		return err
	}
	// The server takes SET's properties, unlike UNSET's, only by these names.
	if c := s.Clauses[len(s.Clauses)-1]; c.Keywords == "SET" {
		for _, o := range c.Options {
			switch o.Name {
			case "COMMENT", "PROFILE", "SPECIFICATION", "DEFAULT_VERSION":
				if propString.matches(o) {
					continue
				}
			case "SECURE":
				if propString.matches(o) || propBool.matches(o) {
					continue
				}
			}
			return propertyError(o)
		}
	}
	return nil
}

// parseAgentVersionProperties reads the comma-separated properties MODIFY
// VERSION ... SET takes, whose names the server reads as keywords.
func (p *Parser) parseAgentVersionProperties(c *ast.ObjectClause) error {
	for {
		key, shape := "ALIAS", propItem
		for _, k := range []string{"SPECIFICATION", "COMMENT"} {
			if p.curWord(k) {
				key, shape = k, propString
			}
		}
		opt, err := p.parseNamedProperty(key, shape)
		if err != nil {
			return err
		}
		c.Options = append(c.Options, opt)
		if !p.curIs(',') {
			return nil
		}
		p.advance() // consume ','
	}
}

// parseCreateExternalAgent reads what follows the name of
//
//	CREATE [ OR REPLACE ] EXTERNAL AGENT [ IF NOT EXISTS ] <name>
//	  [ WITH VERSION <version_name> ]
//	  [ COMMENT = '<string_literal>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-external-agent
func parseCreateExternalAgent(p *Parser, s *ast.ObjectStmt) error {
	if start := p.cur.Loc.Start; p.acceptWords("WITH", "VERSION") {
		if err := p.parseAiNameClause(s, "WITH VERSION", start); err != nil {
			return err
		}
	}
	if p.curWord("COMMENT") {
		comment, err := p.parseNamedProperty("COMMENT", propString)
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "", comment.Loc.Start).Options = []*ast.CopyOption{comment}
	}
	return nil
}

// parseAlterExternalAgent reads what follows the name of
//
//	ALTER EXTERNAL AGENT [ IF EXISTS ] <name> SET COMMENT = '<string_literal>'
//	ALTER EXTERNAL AGENT [ IF EXISTS ] <name> ADD VERSION <version_name>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-external-agent
func parseAlterExternalAgent(p *Parser, s *ast.ObjectStmt) error {
	if start := p.cur.Loc.Start; p.acceptWords("ADD", "VERSION") {
		return p.parseAiNameClause(s, "ADD VERSION", start)
	}
	if start := p.cur.Loc.Start; !s.IfExists && p.acceptWords("DROP", "VERSION") {
		return p.parseAiNameClause(s, "DROP VERSION", start)
	}
	if ok, err := p.parseObjectAlterCommon(s, actSet); ok || err != nil {
		return err
	}
	return p.syntaxErrorAtCur()
}

// parseAiNameClause reads one name (a version, run or column) into a clause of keywords,
// begun at start and already consumed.
func (p *Parser) parseAiNameClause(s *ast.ObjectStmt, keywords string, start int) error {
	name, err := p.parseObjectSimpleName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, keywords, start).Names = []*ast.ObjectName{name}
	return nil
}
