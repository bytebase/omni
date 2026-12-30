package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// PROVISIONED THROUGHPUT (Cortex AI), read as an ast.ObjectStmt
// ---------------------------------------------------------------------------
//
// The command reference documents CREATE alone.

func init() {
	registerObject(&objectForm{
		words:  []string{"PROVISIONED", "THROUGHPUT"},
		with:   true,
		create: parseCreateProvisionedThroughput,
		alter:  func(p *Parser, s *ast.ObjectStmt) error { return p.parseAlterObjectActions(s, actRename) },
		// https://docs.snowflake.com/en/sql-reference/sql/create-provisioned-throughput
		mods: modOrReplace,
		drop: true,
	})
}

// parseCreateProvisionedThroughput reads what follows the name of
//
//	CREATE [ OR REPLACE ] PROVISIONED THROUGHPUT <name>
//	  CLOUD_PROVIDER = '<cloud_provider>'
//	  MODEL = '<model_name>'
//	  PTUS = <num_ptus>
//	  TERM_START = '<start_date>'
//	  TERM_END = '<end_date>'
//
// https://docs.snowflake.com/en/sql-reference/sql/create-provisioned-throughput
func parseCreateProvisionedThroughput(p *Parser, s *ast.ObjectStmt) error {
	if _, err := p.parseObjectProperties(s, "", true); err != nil {
		return err
	}
	return p.parseObjectTags(s)
}
