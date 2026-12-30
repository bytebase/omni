package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// STREAMLIT, read as an ast.ObjectStmt
// ---------------------------------------------------------------------------

func init() {
	registerObject(&objectForm{
		words:  []string{"STREAMLIT"},
		create: parseCreateStreamlit,
		alter:  parseAlterStreamlit,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-streamlit
		drop: true,
	})
}

// parseCreateStreamlit reads what follows the name of
//
//	CREATE [ OR REPLACE ] STREAMLIT [ IF NOT EXISTS ] <name>
//	  [ FROM <source_location> ]
//	  [ MAIN_FILE = '<path_to_main_file_in_root_directory>' ]
//	  [ QUERY_WAREHOUSE = <warehouse_name> ] [ RUNTIME_NAME = '<runtime_name>' ]
//	  [ COMPUTE_POOL = <compute_pool_name> ] [ COMMENT = '<string_literal>' ]
//	  [ TITLE = '<app_title>' ]
//	  [ IMPORTS = ( '<stage_path_and_file_name_to_read>' [ , ... ] ) ]
//	  [ EXTERNAL_ACCESS_INTEGRATIONS = ( <integration_name> [ , ... ] ) ]
//	  [ SECRETS = ( '<snowflake_secret_name>' = <snowflake_secret> [ , ... ] ) ]
//
//	CREATE [ OR REPLACE ] STREAMLIT [ IF NOT EXISTS ] <name>
//	  ROOT_LOCATION = '<stage_path_and_root_directory>'
//	  MAIN_FILE = '<path_to_main_file_in_root_directory>'
//	  [ QUERY_WAREHOUSE = <warehouse_name> ] [ COMMENT = '<string_literal>' ]
//	  [ TITLE = '<app_title>' ] [ IMPORTS = ( ... ) ]
//	  [ EXTERNAL_ACCESS_INTEGRATIONS = ( <integration_name> [ , ... ] ) ]
//
// The source location is written as a string ('@stage/path'), as the page's
// parameters do.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-streamlit
func parseCreateStreamlit(p *Parser, s *ast.ObjectStmt) error {
	if err := p.parseObjectOptionalSource(s); err != nil {
		return err
	}
	return p.parseObjectPropertiesAndTags(s)
}

// parseAlterStreamlit reads what follows the name of
//
//	ALTER STREAMLIT [ IF EXISTS ] <name> SET <property> [ ... ]
//	ALTER STREAMLIT [ IF EXISTS ] <name> UNSET <property> [ , ... ]
//	ALTER STREAMLIT [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER STREAMLIT <name> COMMIT
//	ALTER STREAMLIT <name> PUSH [ TO <git_branch_uri> ]
//	  [ { GIT_CREDENTIALS = <snowflake_secret>
//	    | USERNAME = <git_username> PASSWORD = <git_password> }
//	    NAME = <git_author_name> EMAIL = <git_author_email> ]
//	  [ COMMENT = <git_push_comment> ]
//	ALTER STREAMLIT <name> ABORT
//	ALTER STREAMLIT <name> PULL
//	ALTER STREAMLIT <name> ADD LIVE VERSION FROM LAST
//
// The page writes IF EXISTS only before SET, UNSET and RENAME TO.
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-streamlit
func parseAlterStreamlit(p *Parser, s *ast.ObjectStmt) error {
	return p.parseAlterObjectActions(s, actSet|actUnset|actTags|actRename|actVersions)
}
