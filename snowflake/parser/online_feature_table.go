package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// ONLINE FEATURE TABLE (Snowflake Feature Store), read as an ast.ObjectStmt
// ---------------------------------------------------------------------------

func init() {
	registerObject(&objectForm{
		words:  []string{"ONLINE", "FEATURE", "TABLE"},
		create: parseCreateOnlineFeatureTable,
		alter:  parseAlterOnlineFeatureTable,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-online-feature-table
		drop: true,
	})
}

// parseCreateOnlineFeatureTable reads what follows the name of
//
//	CREATE [ OR REPLACE ] ONLINE FEATURE TABLE <name>
//	  PRIMARY KEY ( <col_name> [ , ... ] )
//	  TARGET_LAG = '<num> { seconds | minutes | hours | days }'
//	  WAREHOUSE = <warehouse_name>
//	  [ REFRESH_MODE = { AUTO | FULL | INCREMENTAL } ]
//	  [ TIMESTAMP_COLUMN = <col_name> ]
//	  [ [ WITH ] COMMENT = '<string_literal>' ]
//	  [ [ WITH ] TAG ( <tag_name> = '<tag_value>' [ , ... ] ) ]
//	  FROM <source>
//
// The page writes no IF NOT EXISTS.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-online-feature-table
func parseCreateOnlineFeatureTable(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if err := p.expectWords("PRIMARY", "KEY"); err != nil {
		return err
	}
	if err := p.parseAiParenNames(s, "PRIMARY KEY", start); err != nil {
		return err
	}

	// The properties, each of which may follow WITH as TAG may.
	props := &ast.ObjectClause{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	for {
		if p.curIs(kwWITH) && !p.nextIs(kwTAG) {
			p.advance() // consume WITH
			if !p.startsProperty() {
				return p.syntaxErrorAtCur()
			}
		}
		switch {
		case p.startsWithTags() && (p.curIs(kwWITH) || p.nextIs('(')):
			tags, err := p.parseWithTags()
			if err != nil {
				return err
			}
			props.Tags = append(props.Tags, tags...)
			continue
		case p.startsProperty():
			opt, err := p.parseProperty()
			if err != nil {
				return err
			}
			props.Options = append(props.Options, opt)
			continue
		}
		break
	}
	if len(props.Options) > 0 || len(props.Tags) > 0 {
		props.Loc.End = p.prev.Loc.End
		s.Clauses = append(s.Clauses, props)
	}

	start = p.cur.Loc.Start
	if _, err := p.expect(kwFROM); err != nil {
		return err
	}
	src, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "FROM", start).Names = []*ast.ObjectName{src}
	return nil
}

// parseAlterOnlineFeatureTable reads what follows the name of
//
//	ALTER ONLINE FEATURE TABLE [ IF EXISTS ] <name> { SUSPEND | RESUME }
//	ALTER ONLINE FEATURE TABLE [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER ONLINE FEATURE TABLE [ IF EXISTS ] <name> REFRESH
//	ALTER ONLINE FEATURE TABLE [ IF EXISTS ] <name> SET COMMENT = '<string_literal>'
//	ALTER ONLINE FEATURE TABLE [ IF EXISTS ] <name> SET
//	  { TARGET_LAG = '<num> { seconds | minutes | hours | days }' [ WAREHOUSE = <warehouse_name> ]
//	  | WAREHOUSE = <warehouse_name> }
//	ALTER ONLINE FEATURE TABLE [ IF EXISTS ] <name> <tagAction>
//
// where tagAction is SET TAG <tag_name> = '<tag_value>' [ , ... ] or
// UNSET TAG <tag_name> [ , ... ].
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-online-feature-table
func parseAlterOnlineFeatureTable(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("SUSPEND"):
		p.addObjectKeywordsClause(s, "SUSPEND", start)
		return nil
	case p.acceptWords("RESUME"):
		p.addObjectKeywordsClause(s, "RESUME", start)
		return nil
	case p.acceptWords("REFRESH"):
		p.addObjectKeywordsClause(s, "REFRESH", start)
		return nil
	}
	if ok, err := p.parseObjectAlterCommon(s, actSet|actTags|actRename); ok || err != nil {
		return err
	}
	return p.syntaxErrorAtCur()
}
