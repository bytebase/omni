package parser

import (
	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// CREATE VIEW
// ---------------------------------------------------------------------------

// parseCreateViewStmt parses
//
//	VIEW [ IF NOT EXISTS ] <name> [ IF NOT EXISTS ] [ <clauses> ] [ ( <items> ) ] [ <clauses> ] AS <query>
//
// start is the Loc of CREATE and cur is VIEW.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-view
func (p *Parser) parseCreateViewStmt(start ast.Loc, orReplace, orAlter, secure, recursive bool) (ast.Node, error) {
	p.advance() // consume VIEW
	stmt := &ast.CreateViewStmt{
		OrReplace: orReplace, OrAlter: orAlter, Secure: secure, Recursive: recursive,
		Loc: ast.Loc{Start: start.Start},
	}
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
	if stmt.Columns, stmt.Constraints, stmt.Query, err = p.parseViewBody(clausesView, columnOfView, &c); err != nil {
		return nil, err
	}
	stmt.Comment, stmt.Options, stmt.Tags = c.takeComment(), c.Options, c.Tags
	stmt.CopyGrants, stmt.RowPolicy = c.CopyGrants, c.RowPolicy
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseViewBody reads what follows the name of a view or a materialized view.
func (p *Parser) parseViewBody(allowed tableClause, kind columnKind, c *tableClauses) (cols []*ast.ViewColumn, cons []*ast.TableConstraint, query ast.Node, err error) {
	if err := p.parseTableClauses(allowed, c); err != nil {
		return nil, nil, nil, err
	}
	if p.curIs('(') {
		items, err := p.parseTableItems(kind)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, col := range items.Columns {
			cols = append(cols, &ast.ViewColumn{
				Name:          col.Name,
				MaskingPolicy: col.MaskingPolicy, MaskingUsing: col.MaskingUsing, ProjectionPolicy: col.ProjectionPolicy,
				Tags: col.Tags, Comment: col.Comment, InlineConstraint: col.InlineConstraint, Loc: col.Loc,
			})
		}
		cons = items.Constraints
		if err := p.parseTableClauses(allowed, c); err != nil {
			return nil, nil, nil, err
		}
	}
	if _, err := p.expect(kwAS); err != nil {
		return nil, nil, nil, err
	}
	query, err = p.parseViewQuery()
	return cols, cons, query, err
}

// parseViewQuery parses the query body after AS in CREATE VIEW / CREATE MATERIALIZED VIEW.
// Handles both plain SELECT and WITH ... SELECT (CTE) forms.
func (p *Parser) parseViewQuery() (ast.Node, error) {
	if p.curIs(kwWITH) {
		return p.parseWithQueryExpr()
	}
	return p.parseQueryExpr()
}

// ---------------------------------------------------------------------------
// CREATE MATERIALIZED VIEW
// ---------------------------------------------------------------------------

// parseCreateMaterializedViewStmt parses
//
//	[ INTERACTIVE ] MATERIALIZED VIEW [ IF NOT EXISTS ] <name> [ COPY GRANTS ]
//	  [ <clauses> ] [ ( <items> ) ] [ <clauses> ] AS <query>
//
// start is the Loc of CREATE and cur is the first keyword after the modifiers.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-materialized-view
func (p *Parser) parseCreateMaterializedViewStmt(start ast.Loc, m createMods) (ast.Node, error) {
	stmt := &ast.CreateMaterializedViewStmt{
		OrReplace: m.has(modOrReplace), Secure: m.has(modSecure),
		Interactive: p.acceptWords("INTERACTIVE"),
		Loc:         ast.Loc{Start: start.Start},
	}
	p.advance() // consume MATERIALIZED
	p.advance() // consume VIEW
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	c := tableClauses{CopyGrants: p.acceptWords("COPY", "GRANTS")}
	if stmt.Columns, stmt.Constraints, stmt.Query, err = p.parseViewBody(clausesMaterializedView, columnOfMaterializedView, &c); err != nil {
		return nil, err
	}
	stmt.Comment, stmt.Options, stmt.Tags = c.takeComment(), c.Options, c.Tags
	stmt.ClusterBy, stmt.Linear = c.ClusterBy, c.Linear
	stmt.CopyGrants, stmt.RowPolicy = c.CopyGrants, c.RowPolicy
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}
