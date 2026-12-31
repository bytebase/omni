package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// CREATE DYNAMIC TABLE
// ---------------------------------------------------------------------------

// parseCreateDynamicTableStmt parses
//
//	CREATE [ OR REPLACE | OR ALTER ] [ TRANSIENT ] DYNAMIC [ ICEBERG ] TABLE [ IF NOT EXISTS ] <name> [ <clauses> ] {
//	    [ ( <items> ) ] [ <clauses> ] { AS <query> | REFRESH USING ( <dml> ) }
//	  | CLONE <source> [ { AT | BEFORE } ( ... ) ] [ COPY GRANTS ] [ <clauses> ]
//	  | FROM BACKUP SET <backup_set> IDENTIFIER '<backup_id>' }
//
// The page documents REFRESH USING, which the server refuses in the accounts it
// was asked in.
//
// start is the Loc of CREATE and cur is DYNAMIC.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-dynamic-table
func (p *Parser) parseCreateDynamicTableStmt(start ast.Loc, orReplace, orAlter, transient bool) (ast.Node, error) {
	p.advance() // consume DYNAMIC
	stmt := &ast.CreateDynamicTableStmt{
		OrReplace: orReplace, OrAlter: orAlter, Transient: transient,
		Iceberg: p.acceptWords("ICEBERG"),
		Loc:     ast.Loc{Start: start.Start},
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	// Any clause may come before CLONE and FROM too.
	var c tableClauses
	allowed := clausesDynamicTable
	if stmt.Iceberg {
		allowed |= clausePartition
	}
	if err := p.parseTableClauses(allowed, &c); err != nil {
		return nil, err
	}
	partitioned := c.PartitionBy != nil
	switch {
	case !partitioned && p.curIs(kwFROM):
		p.advance() // consume FROM
		stmt.FromBackup, err = p.parseBackupSource()
	case !partitioned && p.curIs(kwCLONE):
		if stmt.Clone, err = p.parseCloneSource(); err != nil {
			return nil, err
		}
		c.CopyGrants = p.acceptGrants() || c.CopyGrants
		err = p.parseTableClauses(clausesDynamicClone, &c)
	default:
		err = p.parseDynamicTableBody(stmt, &c)
	}
	if err != nil {
		return nil, err
	}
	stmt.Options, stmt.Tags = c.Options, c.Tags
	stmt.ClusterBy, stmt.Linear, stmt.PartitionBy = c.ClusterBy, c.Linear, c.PartitionBy
	stmt.CopyGrants = c.CopyGrants
	stmt.IfNotExists = stmt.IfNotExists || c.IfNotExists
	stmt.ExecuteAs, stmt.RequireUser = c.ExecuteAs, c.RequireUser
	stmt.ImmutableKind, stmt.ImmutableWhere = c.ImmutableKind, c.ImmutableWhere
	stmt.StartAt, stmt.Backfill = c.StartAt, c.Backfill
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseDynamicTableBody reads what follows the first clauses of a dynamic table
// that is no clone.
func (p *Parser) parseDynamicTableBody(stmt *ast.CreateDynamicTableStmt, c *tableClauses) error {
	if p.curIs('(') && c.PartitionBy == nil {
		items, err := p.parseTableItems(columnOfDynamicTable)
		if err != nil {
			return err
		}
		stmt.Columns, stmt.Constraints, stmt.Indexes = items.Columns, items.Constraints, items.Indexes
		if stmt.Iceberg && p.startsPartitionBy() {
			if c.PartitionBy, err = p.parsePartitionBy(); err != nil {
				return err
			}
		}
		if err := p.parseTableClauses(clausesDynamicTable, c); err != nil {
			return err
		}
	}
	var err error
	if p.acceptWords("REFRESH", "USING") {
		if _, err := p.expect('('); err != nil {
			return err
		}
		if stmt.RefreshUsing, err = p.parseStmt(); err != nil {
			return err
		}
		_, err = p.expect(')')
		return err
	}
	if _, err := p.expect(kwAS); err != nil {
		return err
	}
	stmt.AsQuery, err = p.parseQueryExpr()
	return err
}

// parseExecuteAsUser parses
//
//	EXECUTE AS USER <user> [ USE SECONDARY ROLES { ALL | NONE | <role> [ , ... ] } ]
//
// (https://docs.snowflake.com/en/sql-reference/sql/create-dynamic-table).
func (p *Parser) parseExecuteAsUser() (*ast.ExecuteAsUser, error) {
	if err := p.expectWords("EXECUTE", "AS", "USER"); err != nil {
		return nil, err
	}
	user, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	as := &ast.ExecuteAsUser{User: user}
	if !p.acceptWords("USE", "SECONDARY", "ROLES") {
		return as, nil
	}
	if p.curIs(kwALL) || p.curIs(kwNONE) {
		as.RolesKeyword = strings.ToUpper(p.advance().Str)
		return as, nil
	}
	for {
		role, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		as.Roles = append(as.Roles, role)
		if _, ok := p.match(','); !ok {
			return as, nil
		}
	}
}

// startsImmutableWhere reports whether cur begins a { IMMUTABLE | FROZEN } WHERE
// clause: the IMMUTABLE keyword (or the contextual FROZEN word) immediately
// followed by WHERE.
func (p *Parser) startsImmutableWhere() bool {
	if p.curIs(kwIMMUTABLE) && p.nextIs(kwWHERE) {
		return true
	}
	return p.curWord("FROZEN") && p.nextIs(kwWHERE)
}

// parseImmutableWhere parses a { IMMUTABLE | FROZEN } WHERE ( <expr> ) clause,
// returning the uppercased selector ("IMMUTABLE" or "FROZEN") and the predicate
// expression. The caller must have confirmed startsImmutableWhere.
func (p *Parser) parseImmutableWhere() (string, ast.Node, error) {
	kind := strings.ToUpper(p.advance().Str) // consume IMMUTABLE / FROZEN
	if _, err := p.expect(kwWHERE); err != nil {
		return "", nil, err
	}
	if _, err := p.expect('('); err != nil {
		return "", nil, err
	}
	expr, err := p.parseExpr()
	if err != nil {
		return "", nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return "", nil, err
	}
	return kind, expr, nil
}

// ---------------------------------------------------------------------------
// CREATE EXTERNAL TABLE
// ---------------------------------------------------------------------------

// parseCreateExternalTableStmt parses
//
//	CREATE [ OR REPLACE ] EXTERNAL TABLE [ IF NOT EXISTS ] <name>
//	  [ ( <items> ) | USING TEMPLATE ( <query> ) ] [ PARTITION BY ( ... ) ] [ <clauses> ]
//
// LOCATION is a property like the others, which the server misses only once it
// runs the statement. start is the Loc of CREATE and cur is EXTERNAL.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-external-table
func (p *Parser) parseCreateExternalTableStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume EXTERNAL
	p.advance() // consume TABLE
	stmt := &ast.CreateExternalTableStmt{OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case !stmt.IfNotExists && p.curIs(kwIF):
		// Only the clauses may follow this one.
		if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
			return nil, err
		}
	case p.curIs('('):
		items, err := p.parseTableItems(columnOfExternalTable)
		if err != nil {
			return nil, err
		}
		stmt.Columns, stmt.Constraints, stmt.Indexes = items.Columns, items.Constraints, items.Indexes
	case p.curIs(kwUSING):
		if stmt.UsingTemplate, err = p.parseUsingTemplate(); err != nil {
			return nil, err
		}
	}
	var c tableClauses
	if p.startsPartitionBy() {
		if c.PartitionBy, err = p.parsePartitionBy(); err != nil {
			return nil, err
		}
	}
	if err := p.parseTableClauses(clausesExternalTable, &c); err != nil {
		return nil, err
	}
	for _, opt := range c.Options {
		if stage := stageOf(opt); opt.Name == "LOCATION" && stage != nil {
			stmt.Location = stage
		} else {
			stmt.Options = append(stmt.Options, opt)
		}
	}
	stmt.PartitionBy, stmt.CopyGrants, stmt.Tags = c.PartitionBy, c.CopyGrants, c.Tags
	stmt.IfNotExists = stmt.IfNotExists || c.IfNotExists
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// CREATE EVENT TABLE
// ---------------------------------------------------------------------------

// parseCreateEventTableStmt parses
//
//	CREATE [ OR REPLACE ] EVENT TABLE [ IF NOT EXISTS ] <name> [ IF NOT EXISTS ]
//	  [ <clauses> ] [ CLONE <source> [ { AT | BEFORE } ( ... ) ] ]
//
// An event table's columns are fixed. start is the Loc of CREATE and cur is EVENT.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-event-table
func (p *Parser) parseCreateEventTableStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume EVENT
	p.advance() // consume TABLE
	stmt := &ast.CreateEventTableStmt{OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if !stmt.IfNotExists {
		if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
			return nil, err
		}
	}
	var c tableClauses
	if err := p.parseTableClauses(clausesEventTable, &c); err != nil {
		return nil, err
	}
	if p.curIs(kwCLONE) {
		if stmt.Clone, err = p.parseCloneSource(); err != nil {
			return nil, err
		}
	}
	stmt.Options, stmt.Tags = c.Options, c.Tags
	stmt.ClusterBy, stmt.Linear, stmt.CopyGrants = c.ClusterBy, c.Linear, c.CopyGrants
	stmt.IfNotExists = stmt.IfNotExists || c.IfNotExists
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}
