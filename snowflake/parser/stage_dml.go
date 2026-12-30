package parser

import (
	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Stage files — PUT / GET / LIST (LS) / REMOVE (RM)
// ---------------------------------------------------------------------------
//
// Each names a stage, and takes any properties (properties.go) with or without a
// WITH before them.

// parsePutStmt parses PUT <file> <stage> [ [ WITH ] <properties> ]. cur is PUT.
//
//	https://docs.snowflake.com/en/sql-reference/sql/put
func (p *Parser) parsePutStmt() (ast.Node, error) {
	stmt := &ast.PutStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	var err error
	if stmt.File, err = p.parseLocalFile(); err != nil {
		return nil, err
	}
	if stmt.Stage, err = p.parseStageLocation(); err != nil {
		return nil, err
	}
	p.acceptWithProperties()
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseGetStmt parses GET <stage> <directory> [ [ WITH ] <properties> ]. cur is
// GET.
//
//	https://docs.snowflake.com/en/sql-reference/sql/get
func (p *Parser) parseGetStmt() (ast.Node, error) {
	stmt := &ast.GetStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	var err error
	if stmt.Stage, err = p.parseStageLocation(); err != nil {
		return nil, err
	}
	if stmt.Target, err = p.parseLocalFile(); err != nil {
		return nil, err
	}
	p.acceptWithProperties()
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseListStmt parses { LIST | LS } <stage> [ [ WITH ] <properties> ]. short
// says it is LS, and cur is that word.
//
//	https://docs.snowflake.com/en/sql-reference/sql/list
func (p *Parser) parseListStmt(short bool) (ast.Node, error) {
	stmt := &ast.ListStmt{Short: short, Loc: ast.Loc{Start: p.advance().Loc.Start}}
	var err error
	if stmt.Stage, stmt.Options, err = p.parseStageAndProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseRemoveStmt parses { REMOVE | RM } <stage> [ [ WITH ] <properties> ].
// short says it is RM, and cur is that word.
//
//	https://docs.snowflake.com/en/sql-reference/sql/remove
func (p *Parser) parseRemoveStmt(short bool) (ast.Node, error) {
	stmt := &ast.RemoveStmt{Short: short, Loc: ast.Loc{Start: p.advance().Loc.Start}}
	var err error
	if stmt.Stage, stmt.Options, err = p.parseStageAndProperties(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseStageAndProperties reads <stage> [ [ WITH ] <properties> ].
func (p *Parser) parseStageAndProperties() (*ast.StageLocation, []*ast.CopyOption, error) {
	stage, err := p.parseStageLocation()
	if err != nil {
		return nil, nil, err
	}
	p.acceptWithProperties()
	opts, err := p.parseProperties()
	return stage, opts, err
}
