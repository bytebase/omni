package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// CREATE STAGE
// ---------------------------------------------------------------------------

// parseCreateStageStmt parses the body of a
//
//	CREATE [OR REPLACE] [TEMP|TEMPORARY] STAGE [IF NOT EXISTS] <name>
//	  <stageParams> [DIRECTORY=(...)] [FILE_FORMAT=(...)] [COPY_OPTIONS=(...)]
//	  [COMMENT='<string>'] [[WITH] TAG (<tag>='<value>' [,...])]
//
//	CREATE ... STAGE [IF NOT EXISTS] <name> CLONE <source> [ ... ]
//
// start is the CREATE token's Loc, and cur is STAGE.
func (p *Parser) parseCreateStageStmt(start ast.Loc, m createMods) (ast.Node, error) {
	p.advance() // consume STAGE

	stmt := &ast.CreateStageStmt{
		OrReplace: m.has(modOrReplace),
		OrAlter:   m.has(modOrAlter),
		Temporary: m.has(modScope),
		Loc:       ast.Loc{Start: start.Start},
	}

	err := p.parseIfNotExists(&stmt.IfNotExists)
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if p.curIs(kwCLONE) {
		p.advance() // consume CLONE
		if stmt.Clone, err = p.parseObjectName(); err != nil {
			return nil, err
		}
	}
	if stmt.Options, stmt.Tags, err = p.parseTrailer(false); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// ALTER STAGE
// ---------------------------------------------------------------------------

// parseAlterStageStmt parses ALTER STAGE [IF EXISTS] <name> <action>.
// The ALTER keyword has already been consumed; cur is the STAGE keyword.
//
//	RENAME TO <new_name>
//	SET <options>
//	SET TAG <tag> = '<value>' [, ...]
//	UNSET TAG <tag> [, ...]
//	UNSET <property> [, ...]
//	REFRESH [ SUBPATH = '<relative-path>' ]
func (p *Parser) parseAlterStageStmt() (ast.Node, error) {
	altTok := p.advance() // consume STAGE
	stmt := &ast.AlterStageStmt{Loc: ast.Loc{Start: altTok.Loc.Start}}

	// Optional IF EXISTS
	if p.curIs(kwIF) {
		if p.nextIs(kwEXISTS) {
			p.advance() // consume IF
			p.advance() // consume EXISTS
			stmt.IfExists = true
		}
	}

	// Stage name.
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	// Action branch.
	switch {
	case p.curIs(kwRENAME):
		// RENAME TO <new_name>
		p.advance() // consume RENAME
		if _, err := p.expect(kwTO); err != nil {
			return nil, err
		}
		newName, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterStageRename
		stmt.NewName = newName

	case p.curIs(kwSET):
		stmt.Action = ast.AlterStageSet
		if stmt.Options, stmt.Tags, err = p.parseSet(false); stmt.Tags != nil {
			stmt.Action = ast.AlterStageSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterStageUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, true); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterStageUnsetTag
		}
	case p.curIs(kwREFRESH):
		// REFRESH [ SUBPATH = '<relative-path>' ]
		p.advance() // consume REFRESH
		stmt.Action = ast.AlterStageRefresh
		opts, err := p.parseProperties()
		if err != nil {
			return nil, err
		}
		stmt.Options = opts

	default:
		return nil, p.syntaxErrorAtCur()
	}

	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}
