package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// EXPERIMENT (Snowflake ML experiment tracking), read as an ast.ObjectStmt
// ---------------------------------------------------------------------------

func init() {
	registerObject(&objectForm{
		words:  []string{"EXPERIMENT"},
		create: parseCreateExperiment,
		alter:  parseAlterExperiment,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-experiment
		// writes no IF EXISTS, as alter-experiment does not.
		drop: true,
	})
}

// parseCreateExperiment reads what follows the name of
//
//	CREATE [ OR REPLACE ] EXPERIMENT [ IF NOT EXISTS ] <name>
//	  [ <properties> ] [ FROM SPECIFICATION '<specification>' ]
//
// The page writes neither; the server takes any property.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-experiment
func parseCreateExperiment(p *Parser, s *ast.ObjectStmt) error {
	if _, err := p.parseObjectProperties(s, "", false); err != nil {
		return err
	}
	start := p.cur.Loc.Start
	if !p.acceptWords("FROM", "SPECIFICATION") {
		return nil
	}
	spec, err := p.parseObjectStringValue()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "FROM SPECIFICATION", start).Options = []*ast.CopyOption{spec}
	return nil
}

// parseAlterExperiment reads what follows the name of
//
//	ALTER EXPERIMENT <name> ADD RUN <run_name>
//	ALTER EXPERIMENT <name> COMMIT RUN <run_name>
//	  [ WITH STATUS = { 'FINISHED' | 'FAILED' | 'CANCELLED' } ]
//	ALTER EXPERIMENT <name> MODIFY RUN <run_name> SET STATUS = { 'RUNNING' | 'PAUSED' }
//	ALTER EXPERIMENT <name> DROP RUN <run_name>
//
// The page writes no IF EXISTS, and no ABORT, which the server takes. WITH and
// SET are clauses of their own.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-experiment
func parseAlterExperiment(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	var verb string
	for _, v := range []string{"ADD", "COMMIT", "MODIFY", "DROP"} {
		if p.atWords(v, "RUN") {
			verb = v
		}
	}
	if verb == "" {
		if !p.acceptWords("ABORT") {
			return p.syntaxErrorAtCur()
		}
		p.addObjectKeywordsClause(s, "ABORT", start)
		return nil
	}
	p.advance() // consume the verb
	p.advance() // consume RUN
	if err := p.parseAiNameClause(s, verb+" RUN", start); err != nil {
		return err
	}
	start = p.cur.Loc.Start
	switch verb {
	case "COMMIT":
		if p.curIs(kwWITH) {
			p.advance() // consume WITH
			return p.parseExperimentStatus(s, "WITH", start)
		}
	case "MODIFY":
		if _, err := p.expect(kwSET); err != nil {
			return err
		}
		return p.parseExperimentStatus(s, "SET", start)
	}
	return nil
}

// parseExperimentStatus reads STATUS = '<status>' into a clause of keywords,
// begun at start and already consumed.
func (p *Parser) parseExperimentStatus(s *ast.ObjectStmt, keywords string, start int) error {
	c, err := p.parseObjectProperties(s, keywords, true)
	if err != nil {
		return err
	}
	c.Loc.Start = start
	return nil
}
