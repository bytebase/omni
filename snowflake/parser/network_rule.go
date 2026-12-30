package parser

import "github.com/bytebase/omni/snowflake/ast"

// parseCreateNetworkRuleStmt parses
//
//	CREATE [ OR { REPLACE | ALTER } ] NETWORK RULE [ IF NOT EXISTS ] <name> [ <properties> ]
//
// start is the CREATE token's Loc, and cur is NETWORK.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-network-rule
func (p *Parser) parseCreateNetworkRuleStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume NETWORK
	p.advance() // consume RULE
	stmt := &ast.CreateNetworkRuleStmt{OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	err := p.parseIfNotExists(&stmt.IfNotExists)
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterNetworkRuleStmt parses
//
//	ALTER NETWORK RULE [ IF EXISTS ] <name> { SET <properties> | UNSET <property> [ , ... ] }
//
// cur is NETWORK.
//
//	https://docs.snowflake.com/en/sql-reference/sql/alter-network-rule
func (p *Parser) parseAlterNetworkRuleStmt() (ast.Node, error) {
	stmt := &ast.AlterNetworkRuleStmt{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	err := p.expectWords("NETWORK", "RULE")
	if err != nil {
		return nil, err
	}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case p.acceptWords("SET"):
		stmt.Action = ast.AlterNetworkRuleSet
		stmt.Options, err = p.parseSetProperties()
	case p.curIs(kwRENAME):
		stmt.Action = ast.AlterNetworkRuleRename
		stmt.NewName, err = p.parseRenameTo()
	case p.acceptWords("UNSET"):
		stmt.Action = ast.AlterNetworkRuleUnset
		stmt.UnsetKeys, err = p.parseUnsetProperties()
	default:
		err = p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}
