package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// CORTEX SEARCH SERVICE, read as an ast.ObjectStmt
// ---------------------------------------------------------------------------
//
// Column lists (ON, TEXT INDEXES, ATTRIBUTES) are clauses whose Names hold
// one single-part name per column; a parenthesized one (PRIMARY KEY ( ... ),
// SET ATTRIBUTES ( ... )) is a clause whose one nameless option lists the
// columns as bare names. VECTOR INDEXES, whose columns may each carry a model,
// holds one bare option per column, with the model as its Group.

func init() {
	registerObject(&objectForm{
		words:  []string{"CORTEX", "SEARCH", "SERVICE"},
		create: parseCreateCortexSearch,
		alter:  parseAlterCortexSearch,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-cortex-search
		drop: true,
	})
}

// parseAiParenNames reads ( <col_name> [ , ... ] ) into a clause of keywords,
// begun at start and already consumed, whose one nameless option lists the
// columns as bare names. cur is '('.
func (p *Parser) parseAiParenNames(s *ast.ObjectStmt, keywords string, start int) error {
	cols, err := p.parseAiColumns()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, keywords, start).Options = []*ast.CopyOption{cols}
	return nil
}

// parseAiColumns reads ( <col_name> [ , ... ] ) into the Group of an option, as
// bare names.
func (p *Parser) parseAiColumns() (*ast.CopyOption, error) {
	cols := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	for {
		col, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		cols.Group = append(cols.Group, &ast.CopyOption{Name: identWord(col), Bare: true, Loc: col.Loc})
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	cols.Loc.End = p.prev.Loc.End
	return cols, nil
}

// identWord is a name as an option keeps it: uppercased, or quoted as written.
func identWord(id ast.Ident) string {
	if id.Quoted {
		return id.String()
	}
	return id.Normalize()
}

// parseCreateCortexSearch reads what follows the name of
//
//	CREATE [ OR REPLACE ] CORTEX SEARCH SERVICE [ IF NOT EXISTS ] <name>
//	  ON <search_column>
//	  [ PRIMARY KEY ( <col_name> [ , ... ] ) ]
//	  ATTRIBUTES <col_name> [ , ... ]
//	  WAREHOUSE = <warehouse_name>
//	  TARGET_LAG = '<num> { seconds | minutes | hours | days }'
//	  [ EMBEDDING_MODEL = <embedding_model_name> ]
//	  [ REFRESH_MODE = { FULL | INCREMENTAL } ]
//	  [ INITIALIZE = { ON_CREATE | ON_SCHEDULE } ]
//	  [ FULL_INDEX_BUILD_INTERVAL_DAYS = <num> ]
//	  [ REQUEST_LOGGING = { TRUE | FALSE } ]
//	  [ AUTO_SUSPEND = <num_seconds> ]
//	  [ COMMENT = '<comment>' ]
//	AS <query>
//
//	CREATE [ OR REPLACE ] CORTEX SEARCH SERVICE <name>
//	  TEXT INDEXES <text_column_name> [ , ... ]
//	  VECTOR INDEXES <column_specification> [ , ... ]
//	  [ PRIMARY KEY ( <col_name> [ , ... ] ) ]
//	  ATTRIBUTES <col_name> [ , ... ]
//	  WAREHOUSE = <warehouse_name>
//	  TARGET_LAG = '<num> { seconds | minutes | hours | days }'
//	  [ ... the properties above, but EMBEDDING_MODEL ... ]
//	AS <query>
//
// where a column specification is
// <vector_column_name> [ ( { model | query_model } = '<model_name>' ) ].
//
// https://docs.snowflake.com/en/sql-reference/sql/create-cortex-search
func parseCreateCortexSearch(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if p.curIs(kwON) {
		p.advance() // consume ON
		col, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "ON", start).Names = []*ast.ObjectName{col}
	} else {
		text := p.acceptWords("TEXT", "INDEXES")
		if text {
			if _, err := p.parseCortexColumnList(s, "TEXT INDEXES", start); err != nil {
				return err
			}
		}
		if !text || p.curWord("VECTOR") {
			if err := p.parseCortexVectorIndexes(s); err != nil {
				return err
			}
		}
	}
	if start := p.cur.Loc.Start; p.acceptWords("PRIMARY", "KEY") {
		if err := p.parseAiParenNames(s, "PRIMARY KEY", start); err != nil {
			return err
		}
	}
	if start := p.cur.Loc.Start; p.acceptWords("ATTRIBUTES") {
		if _, err := p.parseCortexColumnList(s, "ATTRIBUTES", start); err != nil {
			return err
		}
	}
	if _, err := p.parseObjectProperties(s, "", false); err != nil {
		return err
	}
	return p.parseObjectAsQuery(s)
}

// parseCortexVectorIndexes reads
// VECTOR INDEXES <vector_column_name> [ ( { model | query_model } = '<model_name>' ) ] [ , ... ]
// into a VECTOR INDEXES clause holding one bare option per column, named by
// the column, whose Group holds the column's settings.
func (p *Parser) parseCortexVectorIndexes(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if err := p.expectWords("VECTOR", "INDEXES"); err != nil {
		return err
	}
	c := p.addObjectKeywordsClause(s, "VECTOR INDEXES", start)
	for {
		col, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		opt := &ast.CopyOption{Name: identWord(col.Name), Bare: true, Loc: col.Loc}
		c.Options = append(c.Options, opt)
		if p.curIs('(') {
			p.advance() // consume '('
			settings, err := p.parsePropertyEntries()
			if err != nil {
				return err
			}
			if _, err := p.expect(')'); err != nil {
				return err
			}
			opt.Group = settings
			opt.Loc.End = p.prev.Loc.End
		}
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	c.Loc.End = p.prev.Loc.End
	return nil
}

// parseAlterCortexSearch reads what follows the name of
//
//	ALTER CORTEX SEARCH SERVICE [ IF EXISTS ] <name> { SUSPEND | RESUME } [ { INDEXING | SERVING } ]
//	ALTER CORTEX SEARCH SERVICE [ IF EXISTS ] <name> REFRESH
//	ALTER CORTEX SEARCH SERVICE [ IF EXISTS ] <name> SET
//	  [ TARGET_LAG = '<num> { seconds | minutes | hours | days }' ]
//	  [ WAREHOUSE = <warehouse_name> ]
//	  [ PRIMARY KEY = ( <col_name> [ , ... ] ) ]
//	  [ FULL_INDEX_BUILD_INTERVAL_DAYS = <num> ]
//	  [ REQUEST_LOGGING = { TRUE | FALSE } ]
//	  [ AUTO_SUSPEND = { <num_seconds> | NULL } ]
//	  [ COMMENT = '<string_literal>' ]
//	ALTER CORTEX SEARCH SERVICE [ IF EXISTS ] <name> UNSET [ PRIMARY KEY ]
//	ALTER CORTEX SEARCH SERVICE [ IF EXISTS ] <name> SET ATTRIBUTES ( <col_name> [ , ... ] )
//	ALTER CORTEX SEARCH SERVICE [ IF EXISTS ] <name> UNSET ATTRIBUTES
//	ALTER CORTEX SEARCH SERVICE <name> ADD SCORING PROFILE [ IF NOT EXISTS ] <profile_name> <scoring_profile>
//	ALTER CORTEX SEARCH SERVICE <name> DROP SCORING PROFILE [ IF EXISTS ] <profile_name>
//	ALTER CORTEX SEARCH SERVICE [ IF EXISTS ] <name> SET TAG <tag_name> = '<tag_value>' [ , ... ]
//	ALTER CORTEX SEARCH SERVICE [ IF EXISTS ] <name> UNSET TAG <tag_name> [ , ... ]
//
// The scoring profile is a JSON string. The page writes no UNSET of another
// property.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-cortex-search
func parseAlterCortexSearch(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if ok, err := p.parseObjectAlterCommon(s, actTags); ok || err != nil {
		return err
	}
	switch {
	case p.atWords("SUSPEND") || p.atWords("RESUME"):
		c := p.addObjectKeywordsClause(s, strings.ToUpper(p.advance().Str), start)
		c.Loc.End = p.prev.Loc.End
		if p.atWords("INDEXING") || p.atWords("SERVING") {
			c.Keywords += " " + strings.ToUpper(p.advance().Str)
			c.Loc.End = p.prev.Loc.End
		}
	case p.acceptWords("REFRESH"):
		p.addObjectKeywordsClause(s, "REFRESH", start)
	case p.acceptWords("SET", "ATTRIBUTES"):
		return p.parseAiParenNames(s, "SET ATTRIBUTES", start)
	case p.curIs(kwSET):
		return p.parseCortexSet(s)
	case p.acceptWords("UNSET", "PRIMARY", "KEY"):
		p.addObjectKeywordsClause(s, "UNSET PRIMARY KEY", start)
	case p.acceptWords("UNSET", "ATTRIBUTES"):
		p.addObjectKeywordsClause(s, "UNSET ATTRIBUTES", start)
	case p.acceptWords("ADD", "SCORING", "PROFILE"):
		c := p.addObjectKeywordsClause(s, "ADD SCORING PROFILE", start)
		if p.curIs(kwIF) && p.nextIs(kwNOT) {
			if err := p.parseIfNotExists(new(bool)); err != nil {
				return err
			}
			c.Keywords = "ADD SCORING PROFILE IF NOT EXISTS"
		}
		name, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		profile, err := p.expect(tokString)
		if err != nil {
			return err
		}
		c.Names = []*ast.ObjectName{name}
		c.Options = []*ast.CopyOption{{Lit: &ast.Literal{Kind: ast.LitString, Value: profile.Str, Loc: profile.Loc}, Loc: profile.Loc}}
		c.Loc.End = p.prev.Loc.End
	case p.acceptWords("DROP", "SCORING", "PROFILE"):
		c := p.addObjectKeywordsClause(s, "DROP SCORING PROFILE", start)
		if p.curIs(kwIF) && p.nextIs(kwEXISTS) {
			p.advance() // consume IF
			p.advance() // consume EXISTS
			c.Keywords = "DROP SCORING PROFILE IF EXISTS"
		}
		name, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		c.Names = []*ast.ObjectName{name}
		c.Loc.End = p.prev.Loc.End
	default:
		return p.syntaxErrorAtCur()
	}
	return nil
}

// parseCortexSet reads ALTER's SET <property> [ ... ] or SET PRIMARY KEY =
// ( <col_name> [ , ... ] ), the latter an option named PRIMARY KEY whose Group
// holds the columns as bare names. The server takes no property beside PRIMARY
// KEY. cur is SET.
func (p *Parser) parseCortexSet(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	p.advance() // consume SET
	if !p.atWords("PRIMARY", "KEY") {
		c, err := p.parseObjectProperties(s, "SET", true)
		if err == nil {
			c.Loc.Start = start
		}
		return err
	}
	keyStart := p.cur.Loc.Start
	p.advance() // consume PRIMARY
	p.advance() // consume KEY
	if _, err := p.expect('='); err != nil {
		return err
	}
	opt, err := p.parseAiColumns()
	if err != nil {
		return err
	}
	opt.Name, opt.Loc.Start = "PRIMARY KEY", keyStart
	p.addObjectKeywordsClause(s, "SET", start).Options = []*ast.CopyOption{opt}
	return nil
}

// parseCortexColumnList reads <col_name> [ , ... ] into a clause of keywords
// begun at start, and appends and returns it.
func (p *Parser) parseCortexColumnList(s *ast.ObjectStmt, keywords string, start int) (*ast.ObjectClause, error) {
	c := p.addObjectKeywordsClause(s, keywords, start)
	for {
		col, err := p.parseObjectSimpleName()
		if err != nil {
			return nil, err
		}
		c.Names = append(c.Names, col)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	c.Loc.End = p.prev.Loc.End
	return c, nil
}
