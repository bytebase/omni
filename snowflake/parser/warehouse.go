package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// CREATE WAREHOUSE
// ---------------------------------------------------------------------------

// parseCreateWarehouseStmt parses the body of a
//
//	CREATE [ OR REPLACE | OR ALTER ] [ ADAPTIVE ] WAREHOUSE [ IF NOT EXISTS ] <name>
//	  [ WITH ] <prop> [ <prop> ... ]
//	  [ [ WITH ] TAG ( <tag> = '<value>' [ , ... ] ) ]
//
// statement. The CREATE keyword and the optional OR REPLACE / OR ALTER
// modifiers have already been consumed by parseCreateStmt; start is the Loc of
// the CREATE token, and cur is the first keyword after them.
func (p *Parser) parseCreateWarehouseStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	adaptive := p.acceptWords("ADAPTIVE")
	p.advance() // consume WAREHOUSE

	stmt := &ast.CreateWarehouseStmt{
		Adaptive:  adaptive,
		OrReplace: orReplace,
		OrAlter:   orAlter,
		Loc:       ast.Loc{Start: start.Start},
	}

	// IF NOT EXISTS
	if p.curIs(kwIF) && p.nextIs(kwNOT) {
		p.advance() // consume IF
		p.advance() // consume NOT
		if _, err := p.expect(kwEXISTS); err != nil {
			return nil, err
		}
		stmt.IfNotExists = true
	}

	// Warehouse name.
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	if stmt.Options, stmt.Tags, err = p.parseTrailer(true); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// CREATE INTERACTIVE WAREHOUSE
// ---------------------------------------------------------------------------

// parseCreateInteractiveWarehouseStmt parses
//
//	CREATE [ OR REPLACE ] INTERACTIVE WAREHOUSE [ IF NOT EXISTS ] <name>
//	  [ TABLES ( <table_name> [ , <table_name> ... ] ) ]
//	  [ <properties, tags and contacts, as CREATE WAREHOUSE takes them> ]
//
// The page writes some of the parameters after the tags, which the server
// refuses.
// (https://docs.snowflake.com/en/sql-reference/sql/create-interactive-warehouse).
// cur is INTERACTIVE; start is the CREATE token's Loc.
func (p *Parser) parseCreateInteractiveWarehouseStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume INTERACTIVE
	p.advance() // consume WAREHOUSE
	stmt := &ast.CreateWarehouseStmt{
		OrReplace:   orReplace,
		OrAlter:     orAlter,
		Interactive: true,
		Loc:         ast.Loc{Start: start.Start},
	}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	if p.curNameWord("TABLES") {
		p.advance() // consume TABLES
		tables, err := p.parseWarehouseTableList()
		if err != nil {
			return nil, err
		}
		stmt.Tables = tables
	}

	if stmt.Options, stmt.Tags, err = p.parseTrailer(true); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// ALTER WAREHOUSE
// ---------------------------------------------------------------------------

// parseAlterWarehouseStmt parses ALTER WAREHOUSE [ IF EXISTS ] <name> <action>.
// The ALTER keyword has already been consumed; cur is the WAREHOUSE keyword.
//
//	SUSPEND
//	RESUME [ IF SUSPENDED ]
//	ABORT ALL QUERIES
//	RENAME TO <new_name>
//	SET <prop> [ <prop> ... ]               -- open-ended KEY = value params
//	UNSET <key> [ , ... ]
//	ADD TABLES ( <id> [ , ... ] )           -- Unistore/interactive variant
//	DROP TABLES ( <id> [ , ... ] )
func (p *Parser) parseAlterWarehouseStmt() (ast.Node, error) {
	whTok := p.advance() // consume WAREHOUSE (anchors Loc.Start at the object keyword)
	stmt := &ast.AlterWarehouseStmt{Loc: ast.Loc{Start: whTok.Loc.Start}}

	// Optional IF EXISTS.
	if p.curIs(kwIF) && p.nextIs(kwEXISTS) {
		p.advance() // consume IF
		p.advance() // consume EXISTS
		stmt.IfExists = true
	}

	// Warehouse name, which SUSPEND, RESUME and ABORT ALL QUERIES may leave
	// out to act on the session's current warehouse.
	var err error
	if !p.startsNamelessWarehouseAction() {
		if stmt.Name, err = p.parseObjectName(); err != nil {
			return nil, err
		}
	}

	// Action branch.
	switch {
	case p.curIs(kwENABLE), p.curIs(kwDISABLE):
		stmt.Action = ast.AlterWarehouseEnable
		if p.advance().Type == kwDISABLE {
			stmt.Action = ast.AlterWarehouseDisable
		}

	case p.curIs(kwSUSPEND):
		p.advance() // consume SUSPEND
		stmt.Action = ast.AlterWarehouseSuspend

	case p.curIs(kwRESUME):
		p.advance() // consume RESUME
		stmt.Action = ast.AlterWarehouseResume
		// Optional IF SUSPENDED.
		if p.curIs(kwIF) && p.nextIs(kwSUSPENDED) {
			p.advance() // consume IF
			p.advance() // consume SUSPENDED
			stmt.ResumeIfSuspended = true
		}

	case p.curIs(kwABORT):
		// ABORT ALL QUERIES
		p.advance() // consume ABORT
		if _, err := p.expect(kwALL); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwQUERIES); err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterWarehouseAbort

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
		stmt.Action = ast.AlterWarehouseRename
		stmt.NewName = newName

	case stmt.Name == nil && (p.curIs(kwSET) || p.curIs(kwUNSET)):
		stmt.Options, stmt.UnsetKeys, err = p.parseNamelessSet()
		stmt.Action = ast.AlterWarehouseSet
		if stmt.UnsetKeys != nil {
			stmt.Action = ast.AlterWarehouseUnset
		}
	case p.curIs(kwSET):
		stmt.Action = ast.AlterWarehouseSet
		if stmt.Options, stmt.Tags, err = p.parseSet(true); stmt.Tags != nil {
			stmt.Action = ast.AlterWarehouseSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterWarehouseUnset
		if stmt.UnsetKeys, stmt.UnsetTags, err = p.parseUnset(true, true); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterWarehouseUnsetTag
		}
	case p.curIs(kwADD):
		// ADD TABLES ( <id> [ , ... ] )
		p.advance() // consume ADD
		if _, err := p.expect(kwTABLES); err != nil {
			return nil, err
		}
		ids, err := p.parseWarehouseTableList()
		if err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterWarehouseAddTables
		stmt.Tables = ids

	case p.curIs(kwDROP):
		// DROP TABLES ( <id> [ , ... ] )
		p.advance() // consume DROP
		if _, err := p.expect(kwTABLES); err != nil {
			return nil, err
		}
		ids, err := p.parseWarehouseTableList()
		if err != nil {
			return nil, err
		}
		stmt.Action = ast.AlterWarehouseRemoveTables
		stmt.Tables = ids

	default:
		return nil, p.syntaxErrorAtCur()
	}

	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// startsNamelessWarehouseAction reports whether cur begins an ALTER WAREHOUSE
// action written without a warehouse name
// (https://docs.snowflake.com/en/sql-reference/sql/alter-warehouse):
//
//	ALTER WAREHOUSE [ IF EXISTS ] [ <name> ] { SUSPEND | RESUME [ IF SUSPENDED ] }
//	ALTER WAREHOUSE [ IF EXISTS ] [ <name> ] ABORT ALL QUERIES
//
// SUSPEND, RESUME and ABORT are not reserved, so each also names a warehouse:
// it is the action only where no action follows it (SUSPEND or RESUME at the
// statement's end, RESUME IF SUSPENDED, ABORT ALL). It consumes nothing.
func (p *Parser) startsNamelessWarehouseAction() bool {
	next := p.peekNext().Type
	end := next == tokEOF || next == ';' || next == tokFlow
	switch {
	case p.curIs(kwSUSPEND):
		return end
	case p.curIs(kwRESUME):
		if end {
			return true
		}
		if next != kwIF {
			return false
		}
		snap := p.snapshot()
		defer p.restore(snap)
		p.advance() // RESUME
		p.advance() // IF
		return p.curIs(kwSUSPENDED)
	case p.curIs(kwABORT):
		return next == kwALL
	case p.curIs(kwADD), p.curIs(kwDROP):
		return next == kwTABLES
	case p.curIs(kwENABLE), p.curIs(kwDISABLE):
		return end
	}
	return p.startsNamelessSet()
}

// ---------------------------------------------------------------------------
// Shared warehouse helpers
// ---------------------------------------------------------------------------

// parseWarehouseTableList parses a parenthesized comma-separated identifier list
// for ADD / REMOVE / DROP TABLES ( <id> [ , ... ] ). On entry cur is '('. At
// least one identifier is required.
func (p *Parser) parseWarehouseTableList() ([]*ast.ObjectName, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var ids []*ast.ObjectName
	for {
		id, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
		if p.curIs(',') {
			p.advance() // consume ','
			continue
		}
		break
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return ids, nil
}
