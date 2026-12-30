package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// MODEL and MODEL MONITOR (Snowflake ML), read as an ast.ObjectStmt
// ---------------------------------------------------------------------------
//
// A stage location (CREATE MODEL ... FROM @<stage>, CREATE AGENT ... FROM
// @<stage_path>) is a FROM clause whose one nameless option keeps the
// location verbatim in Words.

func init() {
	registerObject(&objectForm{
		words:  []string{"MODEL"},
		create: parseCreateModel,
		alter:  parseAlterModel,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-model
		drop: true,
	})
	registerObject(&objectForm{
		words:  []string{"MODEL", "MONITOR"},
		create: parseCreateModelMonitor,
		alter:  parseAlterModelMonitor,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-model-monitor
		drop: true,
	})
}

// parseCreateModel reads what follows the name of
//
//	CREATE [ OR REPLACE ] MODEL [ IF NOT EXISTS ] <name> [ WITH VERSION <version_name> ]
//	  FROM MODEL <source_model_name> [ VERSION <version_name> ]
//	CREATE [ OR REPLACE ] MODEL [ IF NOT EXISTS ] <name> [ WITH VERSION <version_name> ]
//	  FROM <internal_stage>
//
// https://docs.snowflake.com/en/sql-reference/sql/create-model
func parseCreateModel(p *Parser, s *ast.ObjectStmt) error {
	if start := p.cur.Loc.Start; p.acceptWords("WITH", "VERSION") {
		if err := p.parseAiNameClause(s, "WITH VERSION", start); err != nil {
			return err
		}
	}
	return p.parseModelFromModel(s)
}

// parseModelFromModel reads FROM MODEL <model_name> [ VERSION <version_name> ]
// into a FROM MODEL clause and, when given, a VERSION clause, or
// FROM { '<source>' | @<stage>[/<path>] } into a FROM clause.
func (p *Parser) parseModelFromModel(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if _, err := p.expect(kwFROM); err != nil {
		return err
	}
	if !p.acceptWords("MODEL") {
		src, err := p.parseObjectSourceValue()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "FROM", start).Options = []*ast.CopyOption{src}
		return nil
	}
	name, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "FROM MODEL", start).Names = []*ast.ObjectName{name}
	if start := p.cur.Loc.Start; p.acceptWords("VERSION") {
		return p.parseAiNameClause(s, "VERSION", start)
	}
	return nil
}

// parseAlterModel reads what follows the name of
//
//	ALTER MODEL [ IF EXISTS ] <name> SET
//	  [ COMMENT = '<string_literal>' ] [ DEFAULT_VERSION = '<version_name>' ]
//	ALTER MODEL [ IF EXISTS ] <name> SET TAG <tag_name> = '<tag_value>' [ , ... ]
//	ALTER MODEL [ IF EXISTS ] <name> UNSET TAG <tag_name> [ , ... ]
//	ALTER MODEL [ IF EXISTS ] <name> VERSION <version_or_alias_name> SET ALIAS = <alias_name>
//	ALTER MODEL [ IF EXISTS ] <name> VERSION <version_or_alias_name> UNSET ALIAS
//	ALTER MODEL <name> RENAME TO <new_name>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-model
//
//	ALTER MODEL [ IF EXISTS ] <name> ADD VERSION <version_name>
//	  FROM MODEL <source_model_name> [ VERSION <source_version_or_alias_name> ]
//	ALTER MODEL [ IF EXISTS ] <name> ADD VERSION <version_name> FROM <internal_stage>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-model-add-version
//
//	ALTER MODEL [ IF EXISTS ] <name> DROP VERSION <version_name>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-model-drop-version
//
//	ALTER MODEL [ IF EXISTS ] <name> MODIFY VERSION <version_name> SET
//	  [ COMMENT = '<string_literal>' ] [ METADATA = '<json_string>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-model-modify-version
func parseAlterModel(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("VERSION"):
		// VERSION <v> { SET ALIAS = <alias> | UNSET ALIAS }: a VERSION clause,
		// then a SET or UNSET one.
		if err := p.parseAiNameClause(s, "VERSION", start); err != nil {
			return err
		}
		start = p.cur.Loc.Start
		switch {
		case p.acceptWords("SET"):
			alias, err := p.parseNamedProperty("ALIAS", propName)
			if err != nil {
				return err
			}
			p.addObjectKeywordsClause(s, "SET", start).Options = []*ast.CopyOption{alias}
			return nil
		case p.acceptWords("UNSET", "ALIAS"):
			p.addObjectKeywordsClause(s, "UNSET", start).Keys = []string{"ALIAS"}
			return nil
		}
	case p.acceptWords("ADD", "VERSION"):
		if err := p.parseAiNameClause(s, "ADD VERSION", start); err != nil {
			return err
		}
		return p.parseModelFromModel(s)
	case p.acceptWords("DROP", "VERSION"):
		return p.parseAiNameClause(s, "DROP VERSION", start)
	case p.acceptWords("COMMIT", "VERSION"): // no page writes it
		return p.parseAiNameClause(s, "COMMIT VERSION", start)
	case p.acceptWords("MODIFY", "VERSION"):
		// MODIFY VERSION <v> SET <property> [ ... ]: a MODIFY VERSION clause,
		// then a SET one.
		if err := p.parseAiNameClause(s, "MODIFY VERSION", start); err != nil {
			return err
		}
		start = p.cur.Loc.Start
		if _, err := p.expect(kwSET); err != nil {
			return err
		}
		c, err := p.parseObjectProperties(s, "SET", true)
		if err != nil {
			return err
		}
		c.Loc.Start = start
		return nil
	default:
		return p.parseAlterObjectActions(s, actSet|actUnset|actTags|actRename)
	}
	return p.syntaxErrorAtCur()
}

// parseCreateModelMonitor reads what follows the name of
//
//	CREATE [ OR REPLACE ] MODEL MONITOR [ IF NOT EXISTS ] <monitor_name> WITH
//	  MODEL = <model_name> VERSION = '<version_name>' FUNCTION = '<function_name>'
//	  SOURCE = <source_name> WAREHOUSE = <warehouse_name>
//	  REFRESH_INTERVAL = '<refresh_interval>' AGGREGATION_WINDOW = '<aggregation_window>'
//	  TIMESTAMP_COLUMN = <timestamp_name>
//	  [ BASELINE = <baseline_name> ]
//	  [ ID_COLUMNS = <id_column_name_array> ]
//	  [ PREDICTION_CLASS_COLUMNS = <prediction_class_column_name_array> ]
//	  [ PREDICTION_SCORE_COLUMNS = <prediction_column_name_array> ]
//	  [ ACTUAL_CLASS_COLUMNS = <actual_class_column_name_array> ]
//	  [ ACTUAL_SCORE_COLUMNS = <actual_column_name_array> ]
//	  [ SEGMENT_COLUMNS = <segment_column_name_array> ]
//	  [ CUSTOM_METRIC_COLUMNS = <custom_metric_column_name_array> ]
//	  [ COMMENT = '<comment>' ]
//
//	CREATE [ OR REPLACE ] MODEL MONITOR [ IF NOT EXISTS ] <monitor_name> WITH
//	  MODEL = <model_name> GATEWAY = <gateway_name> FUNCTION = '<function_name>'
//	  WAREHOUSE = <warehouse_name>
//	  REFRESH_INTERVAL = '<refresh_interval>' AGGREGATION_WINDOW = '<aggregation_window>'
//	  [ GROUND_TRUTH = <ground_truth_table> ] [ ... the column arrays above ... ]
//	  [ COMMENT = '<comment>' ]
//
// The properties are one WITH clause. A monitor on a gateway needs no VERSION,
// SOURCE or TIMESTAMP_COLUMN.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-model-monitor
func parseCreateModelMonitor(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	with := p.acceptWords("WITH")
	props, err := p.parseObjectProperties(s, "", with)
	if err != nil {
		return err
	}
	if with {
		props.Keywords, props.Loc.Start = "WITH", start
	}
	return nil
}

// parseAlterModelMonitor reads what follows the name of
//
//	ALTER MODEL MONITOR [ IF EXISTS ] <monitor_name> { SUSPEND | RESUME }
//	ALTER MODEL MONITOR [ IF EXISTS ] <monitor_name> SET
//	  [ REFRESH_INTERVAL = '<refresh_interval>' ] [ WAREHOUSE = <warehouse_name> ]
//	  [ COMMENT = '<comment>' ]
//	ALTER MODEL MONITOR [ IF EXISTS ] <monitor_name> UNSET COMMENT
//	ALTER MODEL MONITOR [ IF EXISTS ] <monitor_name> SET BASELINE = '<baseline_table_name>'
//	ALTER MODEL MONITOR [ IF EXISTS ] <monitor_name> UNSET BASELINE
//	ALTER MODEL MONITOR [ IF EXISTS ] <monitor_name> ADD SEGMENT_COLUMN = '<segment_column>'
//	ALTER MODEL MONITOR [ IF EXISTS ] <monitor_name> DROP SEGMENT_COLUMN = '<segment_column>'
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-model-monitor
func parseAlterModelMonitor(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("SUSPEND"):
		p.addObjectKeywordsClause(s, "SUSPEND", start)
		return nil
	case p.acceptWords("RESUME"):
		p.addObjectKeywordsClause(s, "RESUME", start)
		return nil
	case p.atWords("ADD") || p.atWords("DROP"):
		verb := strings.ToUpper(p.advance().Str)
		if !p.startsProperty() {
			return p.syntaxErrorAtCur()
		}
		col, err := p.parseProperty()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, verb, start).Options = []*ast.CopyOption{col}
		return nil
	}
	if ok, err := p.parseObjectAlterCommon(s, actSet|actUnset); ok || err != nil {
		return err
	}
	return p.syntaxErrorAtCur()
}

// startsShowModelScope reports the ML scope word at cur (after SHOW's IN),
// MODEL, DATASET, EXPERIMENT or GATEWAY, when a name follows it, or "". A
// scope word with no name after it is still a schema's name. It consumes
// nothing. The scopes come from
//
//	SHOW VERSIONS [ LIKE '<pattern>' ] IN MODEL <model_name>
//	SHOW FUNCTIONS [ LIKE '<pattern>' ] IN MODEL <model_name>
//	SHOW VERSIONS [ LIKE '<pattern>' ] IN DATASET <dataset_name> [ LIMIT <rows> ]
//	SHOW RUNS [ LIKE '<pattern>' ] IN EXPERIMENT <experiment_name>
//	SHOW RUN { METRICS | PARAMETERS } [ LIKE '<pattern>' ] IN EXPERIMENT <experiment_name>
//	SHOW MODEL MONITORS IN GATEWAY <gateway_name>
//
// https://docs.snowflake.com/en/sql-reference/sql/show-versions-in-model
// https://docs.snowflake.com/en/sql-reference/sql/show-functions-in-model
// https://docs.snowflake.com/en/sql-reference/sql/show-versions-in-dataset
// https://docs.snowflake.com/en/sql-reference/sql/show-runs-in-experiment
// https://docs.snowflake.com/en/sql-reference/sql/show-run-in-experiment
func (p *Parser) startsShowModelScope() string {
	for _, w := range []string{"MODEL", "DATASET", "EXPERIMENT", "GATEWAY"} {
		if !p.atWords(w) {
			continue
		}
		switch next := p.peekNext().Type; next {
		case kwSTARTS, kwLIMIT, kwWITH, kwLIKE, kwFOR, tokFlow, tokEOF, ';':
			return ""
		default:
			if p.isObjectTypeWord(next) {
				return w
			}
		}
		return ""
	}
	return ""
}

// parseShowModelScope reads <word> <name> as SHOW's scope. cur is word.
func (p *Parser) parseShowModelScope(stmt *ast.ShowStmt, word string) error {
	p.advance() // consume the scope word
	name, err := p.parseObjectName()
	if err != nil {
		return err
	}
	stmt.Scope = ast.ShowScopeOther
	stmt.ScopeText = word
	stmt.ScopeName = name
	return nil
}
