package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// SERVICE and EXECUTE [ INFERENCE ] JOB SERVICE (Snowpark Container Services),
// read as an ast.ObjectStmt
// ---------------------------------------------------------------------------
//
// EXECUTE JOB SERVICE creates and runs a job service, so it is read as an
// ObjectStmt too: Verb "EXECUTE", Kind "JOB SERVICE" or "INFERENCE JOB
// SERVICE", and no Name (the job's name, when given, is its NAME property).
//
// A stage a FROM names (`FROM @<stage> SPECIFICATION_FILE = ...`, an
// inference job's `FROM @<stage>`) is the clause's first option, nameless,
// whose Words keep the reference verbatim, as CREATE STREAMLIT's FROM keeps
// one (streamlit.go).

func init() {
	registerObject(&objectForm{
		words:  []string{"SERVICE"},
		create: parseCreateService,
		alter:  parseAlterService,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-service
		//
		//	DROP SERVICE [ IF EXISTS ] <name> [ FORCE ]
		drop: true,
		mods: modOrReplace, // the page writes none, and the server takes it
	})
}

// parseCreateService reads what follows the name of
//
//	CREATE SERVICE [ IF NOT EXISTS ] <name>
//	  IN COMPUTE POOL <compute_pool_name>
//	  [ <property> ... ]   (as the guide's examples place them)
//	  { fromSpecification | fromSpecificationTemplate }
//	  [ AUTO_SUSPEND_SECS = <num> ]
//	  [ EXTERNAL_ACCESS_INTEGRATIONS = ( <EAI_name> [ , ... ] ) ]
//	  [ AUTO_RESUME = { TRUE | FALSE } ] [ MIN_INSTANCES = <num> ]
//	  [ MIN_READY_INSTANCES = <num> ] [ MAX_INSTANCES = <num> ]
//	  [ LOG_LEVEL = '<log_level>' ] [ QUERY_WAREHOUSE = <warehouse_name> ]
//	  [ [ WITH ] TAG ( <tag_name> = '<tag_value>' [ , ... ] ) ]
//	  [ COMMENT = '{string_literal}']
//
// https://docs.snowflake.com/en/sql-reference/sql/create-service
func parseCreateService(p *Parser, s *ast.ObjectStmt) error {
	if err := p.parseServiceComputePool(s); err != nil {
		return err
	}
	return p.parseServicePropertiesAndSpecification(s)
}

// parseAlterService reads what follows the name of
//
//	ALTER SERVICE [ IF EXISTS ] <name> { SUSPEND | RESUME }
//	ALTER SERVICE [ IF EXISTS ] <name> { fromSpecification | fromSpecificationTemplate }
//	ALTER SERVICE [ IF EXISTS ] <name> SET <property> [ ... ]
//	ALTER SERVICE [ IF EXISTS ] <name> UNSET <property> [ , ... ]
//	ALTER SERVICE [ IF EXISTS ] <name> SET [ TAG <tag_name> = '<tag_value>' [ , ... ] ]
//	ALTER SERVICE [ IF EXISTS ] <name> RESTORE VOLUME <volume_name>
//	  INSTANCES <comma_separated_instance_ids> FROM SNAPSHOT <snapshot_name>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-service
func parseAlterService(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("SUSPEND"):
		p.addObjectKeywordsClause(s, "SUSPEND", start)
		return nil
	case p.acceptWords("RESUME"):
		p.addObjectKeywordsClause(s, "RESUME", start)
		return nil
	case p.curIs(kwFROM):
		return p.parseServiceSpecification(s)
	case p.atWords("RESTORE", "VOLUME"):
		return p.parseServiceRestoreVolume(s)
	}
	return p.parseAlterObjectActions(s, actSet|actTags|actUnset)
}

// parseServiceRestoreVolume reads
//
//	RESTORE VOLUME <volume_name> INSTANCES <comma_separated_instance_ids>
//	  FROM SNAPSHOT <snapshot_name>
//
// into three clauses: RESTORE VOLUME naming the volume, INSTANCES holding each
// instance id (an integer, as the page's example writes INSTANCES 0,2) as a
// nameless option, and FROM SNAPSHOT naming the snapshot. cur is RESTORE.
func (p *Parser) parseServiceRestoreVolume(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	p.advance() // consume RESTORE
	p.advance() // consume VOLUME
	volume, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "RESTORE VOLUME", start).Names = []*ast.ObjectName{volume}

	start = p.cur.Loc.Start
	if err := p.expectWords("INSTANCES"); err != nil {
		return err
	}
	var ids []*ast.CopyOption
	for {
		tok, err := p.expect(tokInt)
		if err != nil {
			return err
		}
		ids = append(ids, &ast.CopyOption{
			Lit: &ast.Literal{Kind: ast.LitInt, Value: tok.Str, Ival: tok.Ival, Loc: tok.Loc},
			Loc: tok.Loc,
		})
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	p.addObjectKeywordsClause(s, "INSTANCES", start).Options = ids

	start = p.cur.Loc.Start
	if _, err := p.expect(kwFROM); err != nil {
		return err
	}
	if err := p.expectWords("SNAPSHOT"); err != nil {
		return err
	}
	snapshot, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "FROM SNAPSHOT", start).Names = []*ast.ObjectName{snapshot}
	return nil
}

// parseExecuteJobService reads
//
//	EXECUTE JOB SERVICE IN COMPUTE POOL <compute_pool_name>
//	  [ <property> ... ]   (as the usage notes and examples place them)
//	  { fromSpecification | fromSpecificationTemplate }
//	  [ NAME = [<db>.<schema>.]<name> ] [ ASYNC = { TRUE | FALSE } ]
//	  [ REPLICAS = <num> ] [ QUERY_WAREHOUSE = <warehouse_name> ]
//	  [ COMMENT = '<string_literal>' ]
//	  [ EXTERNAL_ACCESS_INTEGRATIONS = ( <EAI_name> [ , ... ] ) ]
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-job-service
//
//	EXECUTE INFERENCE JOB SERVICE IN COMPUTE POOL <compute_pool_name>
//	  WITH SPECIFICATION '<specification_text>'
//	  FROM { ( <query> ) | @<stage> }
//	  MODEL = [<db>.<schema>.]<model_name> [ VERSION = <version_name> ]
//	  [ FUNCTION = '<function_name>' ] [ NAME = [<db>.<schema>.]<name> ]
//	  [ ASYNC = { TRUE | FALSE } ] [ REPLICAS = <num> ]
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-inference-job-service
//
// cur is the word after EXECUTE; start is the EXECUTE token's Loc.
func (p *Parser) parseExecuteJobService(start ast.Loc) (ast.Node, error) {
	s := &ast.ObjectStmt{Verb: "EXECUTE", Kind: "JOB SERVICE", Loc: ast.Loc{Start: start.Start}}
	inference := p.acceptWords("INFERENCE")
	if inference {
		s.Kind = "INFERENCE JOB SERVICE"
	}
	if err := p.expectWords("JOB", "SERVICE"); err != nil {
		return nil, err
	}
	if err := p.parseServiceComputePool(s); err != nil {
		return nil, err
	}
	if !inference {
		if err := p.parseServicePropertiesAndSpecification(s); err != nil {
			return nil, err
		}
		s.Loc.End = p.prev.Loc.End
		return s, nil
	}

	// WITH SPECIFICATION '<specification_text>'
	withStart := p.cur.Loc.Start
	if _, err := p.expect(kwWITH); err != nil {
		return nil, err
	}
	if err := p.expectWords("SPECIFICATION"); err != nil {
		return nil, err
	}
	spec, err := p.parseServiceSpecText()
	if err != nil {
		return nil, err
	}
	p.addObjectKeywordsClause(s, "WITH SPECIFICATION", withStart).Options = []*ast.CopyOption{spec}

	// FROM { ( <query> ) | @[<namespace>.]<stage_name>[/<path>] }
	fromStart := p.cur.Loc.Start
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	if p.curIs('@') {
		stage, err := p.parseObjectStage()
		if err != nil {
			return nil, err
		}
		p.addObjectKeywordsClause(s, "FROM", fromStart).Options = []*ast.CopyOption{stage}
	} else {
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		var q ast.Node
		if p.curIs(kwWITH) {
			q, err = p.parseWithQueryExpr()
		} else {
			q, err = p.parseQueryExpr()
		}
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		p.addObjectKeywordsClause(s, "FROM", fromStart).Query = q
	}

	if err := p.parseInferenceJobProperties(s); err != nil {
		return nil, err
	}
	s.Loc.End = p.prev.Loc.End
	return s, nil
}

// parseInferenceJobProperties reads an inference job's properties. The server
// reads their names as keywords: MODEL first, then each of the others at most
// once.
func (p *Parser) parseInferenceJobProperties(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	model, err := p.parseNamedProperty("MODEL", propQName)
	if err != nil {
		return err
	}
	opts := []*ast.CopyOption{model}
	rest := objectProps{
		"NAME": propQName, "VERSION": propName, "FUNCTION": propString, "ASYNC": propBool, "REPLICAS": propUnsigned,
	}
	for p.startsProperty() {
		key := strings.ToUpper(p.cur.Str)
		opt, err := p.parseNamedProperty(key, rest[key])
		if err != nil {
			return err
		}
		delete(rest, key)
		opts = append(opts, opt)
	}
	p.addObjectKeywordsClause(s, "", start).Options = opts
	return nil
}

// startsExecuteJobService reports whether cur, the word after EXECUTE, begins
// JOB SERVICE or INFERENCE JOB SERVICE. It consumes nothing.
func (p *Parser) startsExecuteJobService() bool {
	return p.atWords("JOB", "SERVICE") || p.atWords("INFERENCE", "JOB", "SERVICE")
}

// parseServicePropertiesAndSpecification reads a service's specification with
// a property run before it or after it, but not both. The Syntax blocks write
// the properties after the specification; the pages' usage notes and examples
// also write them before it (CREATE SERVICE ... IN COMPUTE POOL p
// MIN_INSTANCES=1 FROM ...,
// https://docs.snowflake.com/en/developer-guide/snowpark-container-services/working-with-services#examples).
func (p *Parser) parseServicePropertiesAndSpecification(s *ast.ObjectStmt) error {
	properties := func() error {
		if s.Verb == "EXECUTE" { // a job service takes no tag
			_, err := p.parseObjectProperties(s, "", false)
			return err
		}
		return p.parseObjectPropertiesAndTags(s)
	}
	before := len(s.Clauses)
	if err := properties(); err != nil {
		return err
	}
	given := len(s.Clauses) > before
	if err := p.parseServiceSpecification(s); err != nil || given {
		return err
	}
	return properties()
}

// parseServiceComputePool reads IN COMPUTE POOL <compute_pool_name> into a
// clause.
func (p *Parser) parseServiceComputePool(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if err := p.expectWords("IN", "COMPUTE", "POOL"); err != nil {
		return err
	}
	name, err := p.parseObjectName()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "IN COMPUTE POOL", start).Names = []*ast.ObjectName{name}
	return nil
}

// parseServiceSpecification reads a service's specification, as the SERVICE
// and JOB SERVICE pages give it:
//
//	fromSpecification ::=
//	  { FROM SPECIFICATION_FILE = '<yaml_file_path>'
//	  | FROM @<stage> SPECIFICATION_FILE = '<yaml_file_path>'
//	  | FROM SPECIFICATION <specification_text> }
//	fromSpecificationTemplate ::=
//	  { FROM SPECIFICATION_TEMPLATE_FILE = '<yaml_file_path>'
//	  | FROM @<stage> SPECIFICATION_TEMPLATE_FILE = '<yaml_file_path>'
//	  | FROM SPECIFICATION_TEMPLATE <specification_text> }
//	  USING ( <key> => <value> [ , ... ] )
//
// A *_FILE form is a FROM clause holding the property (SPECIFICATION_FILE =
// '<path>'), after the stage when one is named; an inline form is a FROM
// SPECIFICATION or FROM SPECIFICATION_TEMPLATE clause holding the text as a
// nameless option. USING is a clause of its own. The server takes FROM @<stage>
// with no *_FILE too, and for a SERVICE FROM '<source>'.
func (p *Parser) parseServiceSpecification(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if _, err := p.expect(kwFROM); err != nil {
		return err
	}
	var opts []*ast.CopyOption
	keywords := "FROM"
	switch {
	case p.curIs('@') || p.curIs(tokString) && s.Verb != "EXECUTE" || p.startsServiceSpecFile():
		if !p.startsServiceSpecFile() {
			src, err := p.parseObjectSourceValue()
			if err != nil {
				return err
			}
			opts = append(opts, src)
		}
		if p.startsServiceSpecFile() {
			file, err := p.parseProperty()
			if err != nil {
				return err
			}
			opts = append(opts, file)
		}
	case p.curIsWord("SPECIFICATION") || p.curIsWord("SPECIFICATION_TEMPLATE"):
		keywords += " " + strings.ToUpper(p.advance().Str)
		spec, err := p.parseServiceSpecText()
		if err != nil {
			return err
		}
		opts = append(opts, spec)
	default:
		return p.syntaxErrorAtCur()
	}
	p.addObjectKeywordsClause(s, keywords, start).Options = opts
	// The page writes USING after every template, and the server does not ask
	// for it after a stage's template file.
	file := opts[len(opts)-1].Name == "SPECIFICATION_TEMPLATE_FILE"
	if keywords == "FROM SPECIFICATION_TEMPLATE" || file && (len(opts) == 1 || p.curIs(kwUSING)) {
		return p.parseServiceUsing(s)
	}
	return nil
}

// startsServiceSpecFile reports whether cur begins SPECIFICATION_FILE = or
// SPECIFICATION_TEMPLATE_FILE =. It consumes nothing.
func (p *Parser) startsServiceSpecFile() bool {
	return (p.curWord("SPECIFICATION_FILE") || p.curWord("SPECIFICATION_TEMPLATE_FILE")) &&
		p.nextIs('=')
}

// parseServiceSpecText reads '<specification_text>' (the text may be a $$
// string) into a nameless option.
func (p *Parser) parseServiceSpecText() (*ast.CopyOption, error) {
	text, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	return &ast.CopyOption{
		Lit: &ast.Literal{Kind: ast.LitString, Value: text.Str, Loc: text.Loc},
		Loc: text.Loc,
	}, nil
}

// parseServiceUsing reads a specification template's arguments,
//
//	USING ( <key> => <value> [ , <key> => <value> [ , ... ] ] )
//
// into a USING clause, one option per argument named by its key exactly as
// written: a template variable's name is case-sensitive ("Guidelines for
// passing values for specification variables",
// https://docs.snowflake.com/en/developer-guide/snowpark-container-services/working-with-services).
// The page does not say a key may not repeat, so a repeated key is read as
// written. A string, a number or a word is kept as a property's value is, and
// any other expression in Expr.
func (p *Parser) parseServiceUsing(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if _, err := p.expect(kwUSING); err != nil {
		return err
	}
	if _, err := p.expect('('); err != nil {
		return err
	}
	c := p.addObjectKeywordsClause(s, "USING", start)
	for {
		key, err := p.parseIdent()
		if err != nil {
			return err
		}
		if _, err := p.expect(tokAssoc); err != nil {
			return err
		}
		// A template variable's name is case-sensitive: keep it as written.
		arg := &ast.CopyOption{Name: p.srcSlice(key.Loc.Start, key.Loc.End), Loc: ast.Loc{Start: key.Loc.Start}}
		snap := p.snapshot()
		if err := p.parsePropertyItem(arg); err != nil || (!p.curIs(',') && !p.curIs(')')) {
			p.restore(snap)
			arg.Lit, arg.Words = nil, ""
			if arg.Expr, err = p.parseExpr(); err != nil {
				return err
			}
		}
		arg.Loc.End = p.prev.Loc.End
		c.Options = append(c.Options, arg)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if _, err := p.expect(')'); err != nil {
		return err
	}
	c.Loc.End = p.prev.Loc.End
	return nil
}
