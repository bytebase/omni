package parser

import (
	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// NOTEBOOK, NOTEBOOK PROJECT and EXECUTE NOTEBOOK [ PROJECT ], read as an
// ast.ObjectStmt
// ---------------------------------------------------------------------------
//
// EXECUTE NOTEBOOK runs a notebook, so it is read as an ObjectStmt too, with
// Verb "EXECUTE": Kind "NOTEBOOK" with its arguments as a clause, or Kind
// "NOTEBOOK PROJECT" with its properties.

func init() {
	registerObject(&objectForm{
		words:  []string{"NOTEBOOK"},
		create: parseCreateNotebook,
		alter:  parseAlterNotebook,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-notebook writes
		// no IF EXISTS.
		drop: true,
	})
	registerObject(&objectForm{
		words:  []string{"NOTEBOOK", "PROJECT"},
		create: parseCreateNotebookProject,
		// No page gives an ALTER; the server takes one.
		alter:  parseAlterVersionedObject,
		mods:   modOrReplace,
		orName: true,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-notebook-project
		drop: true,
	})
}

// parseCreateNotebook reads what follows the name of
//
//	CREATE [ OR REPLACE ] NOTEBOOK [ IF NOT EXISTS ] <name>
//	  [ FROM '<source_location>' ]
//	  [ MAIN_FILE = '<main_file_name>' ]
//	  [ COMMENT = '<string_literal>' ]
//	  [ QUERY_WAREHOUSE = <warehouse_to_run_nb_and_sql_queries_in> ]
//	  [ IDLE_AUTO_SHUTDOWN_TIME_SECONDS = <number_of_seconds> ]
//	  [ RUNTIME_NAME = '<runtime_name>' ]
//	  [ COMPUTE_POOL = '<compute_pool_name>' ]
//	  [ WAREHOUSE = <warehouse_to_run_notebook_python_runtime> ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-notebook
func parseCreateNotebook(p *Parser, s *ast.ObjectStmt) error {
	if err := p.parseObjectOptionalSource(s); err != nil {
		return err
	}
	return p.parseObjectPropertiesAndTags(s)
}

// parseCreateNotebookProject reads what follows the name of
//
//	CREATE NOTEBOOK PROJECT <database_name>.<schema_name>.<project_name>
//	  FROM 'snow://workspace/<workspace_path>'
//	  [ COMMENT = '<string_literal>' ]
//
//	CREATE NOTEBOOK PROJECT [ IF NOT EXISTS ] <database_name>.<schema_name>.<project_name>
//	  FROM '@<database_name>.<schema_name>.<stage_name>'
//	  [ COMMENT = '<string_literal>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-notebook-project
func parseCreateNotebookProject(p *Parser, s *ast.ObjectStmt) error {
	if err := p.parseObjectOptionalSource(s); err != nil {
		return err
	}
	return p.parseObjectPropertiesAndTags(s)
}

// parseAlterNotebook reads what follows the name of
//
//	ALTER NOTEBOOK [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER NOTEBOOK [ IF EXISTS ] <name> SET
//	  [ COMMENT = '<string_literal>' ]
//	  [ QUERY_WAREHOUSE = <warehouse_to_run_nb_and_sql_queries_in> ]
//	  [ IDLE_AUTO_SHUTDOWN_TIME_SECONDS = <number_of_seconds> ]
//	  [ SECRETS = ( '<snowflake_secret_variable_name>' = <snowflake_secret_name> [ , ... ] ) ]
//	ALTER NOTEBOOK [ IF EXISTS ] <name> UNSET { QUERY_WAREHOUSE | COMMENT } [ , ... ]
//
// UNSET is in the page's parameters and example, not its syntax summary.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-notebook
func parseAlterNotebook(p *Parser, s *ast.ObjectStmt) error {
	return p.parseAlterObjectActions(s, actSet|actUnset|actTags|actRename|actVersions)
}

// parseExecuteNotebook reads
//
//	EXECUTE NOTEBOOK <name>( [ '<parameter_string>' [ , ... ] ] )
//
// (an argument that is not a string reaches the notebook as NULL, as the page
// says, so any argument of CALL is read; the server asks for no parentheses,
// and takes properties after them)
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-notebook
//
// with its arguments as a clause of no keywords, and
//
//	EXECUTE NOTEBOOK PROJECT <database_name>.<schema_name>.<project_name>
//	  MAIN_FILE = '<notebook_file_name>.ipynb'
//	  COMPUTE_POOL = '<compute_pool_name>'
//	  QUERY_WAREHOUSE = '<warehouse_name>'
//	  RUNTIME = '<runtime_version>'
//	  [ ARGUMENTS = '<string_of_args>' ]
//	  [ REQUIREMENTS_FILE = '<path/to/requirements.txt>' ]
//	  [ ARTIFACT_REPOSITORIES = ( <repository_name> [ , ... ] ) ]
//	  [ EXTERNAL_ACCESS_INTEGRATIONS = ( <integration_name> [ , ... ] ) ]
//	  [ SECRETS = ( <database_name>.<schema_name>.<secret_name> [ , ... ] ) ]
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-notebook-project
//
// A notebook named PROJECT needs its quotes here. cur is NOTEBOOK; start is the
// EXECUTE token's Loc.
func (p *Parser) parseExecuteNotebook(start ast.Loc) (ast.Node, error) {
	p.advance() // consume NOTEBOOK
	s := &ast.ObjectStmt{Verb: "EXECUTE", Kind: "NOTEBOOK", Loc: ast.Loc{Start: start.Start}}
	if p.acceptWords("PROJECT") {
		s.Kind = "NOTEBOOK PROJECT"
	}
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	s.Name = name
	if start := p.cur.Loc.Start; s.Kind == "NOTEBOOK" && p.curIs('(') {
		args, err := p.parseCallArgList()
		if err != nil {
			return nil, err
		}
		p.addObjectKeywordsClause(s, "", start).Args = args
	}
	if _, err := p.parseObjectProperties(s, "", false); err != nil {
		return nil, err
	}
	s.Loc.End = p.prev.Loc.End
	return s, nil
}
