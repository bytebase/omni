package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// File-format DDL — CREATE / ALTER FILE FORMAT (T4.2)
// ---------------------------------------------------------------------------
//
// A file format is a TYPE and the options of that type, all of them properties
// (properties.go). TYPE selects which options are legal, so the tree holds it in a
// field of its own. FILE FORMAT may be spelled FILE_FORMAT.

// ---------------------------------------------------------------------------
// CREATE FILE FORMAT
// ---------------------------------------------------------------------------

// parseCreateFileFormatStmt parses
//
//	CREATE [ OR { REPLACE | ALTER } ] [ TEMP | TEMPORARY | VOLATILE ]
//	  FILE FORMAT [ IF NOT EXISTS ] <name> [ CLONE <source> ] [ <properties> ]
//
// start is the CREATE token's Loc, and cur is FILE FORMAT's first token. OR ALTER
// takes no CLONE.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-file-format
func (p *Parser) parseCreateFileFormatStmt(start ast.Loc, m createMods) (ast.Node, error) {
	stmt := &ast.CreateFileFormatStmt{
		OrReplace: m.has(modOrReplace),
		OrAlter:   m.has(modOrAlter),
		Temporary: m.has(modScope),
		Loc:       ast.Loc{Start: start.Start},
	}
	err := p.consumeFileFormatKeyword()
	if err != nil {
		return nil, err
	}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if p.curIs(kwCLONE) && !stmt.OrAlter {
		p.advance() // consume CLONE
		if stmt.Clone, err = p.parseObjectName(); err != nil {
			return nil, err
		}
	}
	p.acceptWithProperties()
	opts, err := p.parseProperties()
	if err != nil {
		return nil, err
	}
	for _, o := range opts {
		if o.Name != "TYPE" || o.Lit == nil && o.Words == "" {
			stmt.Options = append(stmt.Options, o)
			continue
		}
		stmt.Type = o.Words
		if o.Lit != nil {
			stmt.Type = strings.ToUpper(o.Lit.Value)
		}
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// ALTER FILE FORMAT
// ---------------------------------------------------------------------------

// parseAlterFileFormatStmt parses
//
//	ALTER FILE FORMAT [ IF EXISTS ] <name>
//	  { RENAME TO <new_name> | SET <properties> | UNSET <property> [ , ... ] }
//
// cur is FILE FORMAT's first token.
//
//	https://docs.snowflake.com/en/sql-reference/sql/alter-file-format
func (p *Parser) parseAlterFileFormatStmt() (ast.Node, error) {
	stmt := &ast.AlterFileFormatStmt{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	err := p.consumeFileFormatKeyword()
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
	case p.curIs(kwRENAME):
		stmt.Action = ast.AlterFileFormatRename
		stmt.NewName, err = p.parseRenameTo()
	case p.acceptWords("SET"):
		stmt.Action = ast.AlterFileFormatSet
		stmt.Options, err = p.parseSetProperties()
	case p.acceptWords("UNSET"):
		stmt.Action = ast.AlterFileFormatUnset
		stmt.UnsetProps, err = p.parseUnsetProperties()
	default:
		err = p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// Shared file-format helpers
// ---------------------------------------------------------------------------

// consumeFileFormatKeyword consumes the FILE FORMAT object keyword in either of
// its two lexings: the single FILE_FORMAT keyword token, or the two separate
// FILE and FORMAT tokens. On entry cur is the FILE_FORMAT or FILE keyword
// (callers dispatch on exactly those). Mirrors the DROP FILE FORMAT handling.
func (p *Parser) consumeFileFormatKeyword() error {
	switch {
	case p.curIs(kwFILE_FORMAT):
		p.advance() // consume FILE_FORMAT (single keyword token)
		return nil
	case p.curIs(kwFILE):
		p.advance() // consume FILE
		if _, err := p.expect(kwFORMAT); err != nil {
			return err
		}
		return nil
	default:
		return p.syntaxErrorAtCur()
	}
}
