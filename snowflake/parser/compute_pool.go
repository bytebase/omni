package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// COMPUTE POOL (Snowpark Container Services), read as an ast.ObjectStmt
// ---------------------------------------------------------------------------

func init() {
	registerObject(&objectForm{
		words:  []string{"COMPUTE", "POOL"},
		with:   true,
		create: parseCreateComputePool,
		alter:  parseAlterComputePool,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-compute-pool
		drop: true,
		mods: modOrReplace, // the page writes none, and the server takes it
	})
}

// parseCreateComputePool reads what follows the name of
//
//	CREATE COMPUTE POOL [ IF NOT EXISTS ] <name>
//	  [ FOR APPLICATION <app_name> ]
//	  MIN_NODES = <num> MAX_NODES = <num> INSTANCE_FAMILY = <instance_family_name>
//	  [ AUTO_RESUME = { TRUE | FALSE } ] [ INITIALLY_SUSPENDED = { TRUE | FALSE } ]
//	  [ AUTO_SUSPEND_SECS = <num> ] [ [ WITH ] TAG ( ... ) ] [ COMMENT = '<string>' ]
//	  [ PLACEMENT_GROUP = '<name>' ] [ BACKUP_INSTANCE_FAMILIES = ( '<name>' [ , ... ] ) ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-compute-pool
func parseCreateComputePool(p *Parser, s *ast.ObjectStmt) error {
	if start := p.cur.Loc.Start; p.acceptWords("FOR", "APPLICATION") {
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "FOR APPLICATION", start).Names = []*ast.ObjectName{name}
	}
	return p.parseObjectPropertiesAndTags(s)
}

// parseAlterComputePool reads what follows the name of
//
//	ALTER COMPUTE POOL [ IF EXISTS ] <name> { SUSPEND | RESUME }
//	ALTER COMPUTE POOL [ IF EXISTS ] <name> STOP ALL [ OF TYPE <type> [ , ... ] ]
//	ALTER COMPUTE POOL [ IF EXISTS ] <name> SET <property> [ ... ]
//	ALTER COMPUTE POOL [ IF EXISTS ] <name> UNSET <property> [ , ... ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-compute-pool
func parseAlterComputePool(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("SUSPEND"):
		p.addObjectKeywordsClause(s, "SUSPEND", start)
		return nil
	case p.acceptWords("RESUME"):
		p.addObjectKeywordsClause(s, "RESUME", start)
		return nil
	case p.acceptWords("STOP", "ALL"):
		c := p.addObjectKeywordsClause(s, "STOP ALL", start)
		if p.acceptWords("OF", "TYPE") {
			c.Keywords = "STOP ALL OF TYPE"
			for {
				name, err := p.parseObjectSimpleName()
				if err != nil {
					return err
				}
				c.Names = append(c.Names, name)
				c.Loc.End = p.prev.Loc.End
				if !p.curIs(',') {
					return nil
				}
				p.advance() // consume ','
			}
		}
		return nil
	}
	ok, err := p.parseObjectAlterCommon(s, actSet|actUnset|actTags)
	if err != nil || ok {
		return err
	}
	return p.syntaxErrorAtCur()
}
