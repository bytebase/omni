package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// The actions only ALTER ICEBERG TABLE takes
//
//	https://docs.snowflake.com/en/sql-reference/sql/alter-iceberg-table
//	https://docs.snowflake.com/en/user-guide/tables-iceberg-manage
// ---------------------------------------------------------------------------

// parseIcebergAction reads an action that begins with a word of its own:
//
//	CONVERT TO MANAGED [ <properties> ]
//	OPTIMIZE ( <operation> [ , ... ] )
//	REPLACE PARTITION BY ( <expr> ) WITH ( <expr> )
//	CREATE [ OR REPLACE ] VERSION_TAG [ IF NOT EXISTS ] <tag> [ AS OF ... ]
//	REPLACE VERSION_TAG <tag> AS OF ...
//	UPGRADE TO ICEBERG VERSION <n>
func (p *Parser) parseIcebergAction(a *ast.AlterTableAction) error {
	var err error
	switch {
	case p.acceptWords("CONVERT", "TO", "MANAGED"):
		a.Kind = ast.AlterTableConvertToManaged
		a.Options, err = p.parseProperties()
	case p.acceptWords("OPTIMIZE"):
		a.Kind = ast.AlterTableOptimize
		a.OptimizeOps, err = p.parseIdentListInParens()
	case p.acceptWords("REPLACE", "PARTITION", "BY"):
		a.Kind = ast.AlterTableReplacePartitionBy
		if a.Partition, err = p.parseParenCondition(); err != nil {
			return err
		}
		if _, err = p.expect(kwWITH); err != nil {
			return err
		}
		a.NewPartition, err = p.parseParenCondition()
	case p.acceptWords("REPLACE", "VERSION_TAG"):
		a.Kind = ast.AlterTableReplaceVersionTag
		if a.VersionTag, err = p.parseIdent(); err != nil {
			return err
		}
		err = p.parseVersionTagAsOf(a)
	case p.curIs(kwCREATE):
		p.advance() // consume CREATE
		a.Kind = ast.AlterTableCreateVersionTag
		a.OrReplace = p.acceptWords("OR", "REPLACE")
		if err = p.expectWords("VERSION_TAG"); err != nil {
			return err
		}
		if err = p.parseIfNotExists(&a.IfNotExists); err != nil {
			return err
		}
		if a.VersionTag, err = p.parseIdent(); err != nil {
			return err
		}
		if p.curIs(kwAS) {
			err = p.parseVersionTagAsOf(a)
		}
	case p.acceptWords("UPGRADE", "TO", "ICEBERG", "VERSION"):
		a.Kind = ast.AlterTableUpgradeIcebergVersion
		var version Token
		version, err = p.expect(tokInt)
		a.IcebergVersion = version.Str
	default:
		return p.syntaxErrorAtCur()
	}
	return err
}

// startsDropVersionTag reports whether cur begins VERSION_TAG [ IF EXISTS ] <tag>
// rather than a column of that name.
func (p *Parser) startsDropVersionTag() bool {
	return p.curWord("VERSION_TAG") && (p.nextIs(kwIF) || isNameToken(p.peekNext().Type) && !p.nextWord("CASCADE") && !p.nextWord("RESTRICT"))
}

// startsAlterVersionTag reports whether cur begins ALTER VERSION_TAG <tag> AS
// rather than a change to a column of that name.
func (p *Parser) startsAlterVersionTag() bool {
	if !p.atWords("ALTER", "VERSION_TAG") {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume ALTER
	p.advance() // consume VERSION_TAG
	return isNameToken(p.cur.Type) && p.nextIs(kwAS)
}

// parseAlterVersionTag reads VERSION_TAG <tag> AS OF ... after ALTER.
func (p *Parser) parseAlterVersionTag(a *ast.AlterTableAction) error {
	p.advance() // consume VERSION_TAG
	var err error
	if a.VersionTag, err = p.parseIdent(); err != nil {
		return err
	}
	return p.parseVersionTagAsOf(a)
}

// parseVersionTagAsOf reads
//
//	AS OF { VERSION | TIMESTAMP } <expr> [ RETAIN <n> { DAYS | HOURS | MINUTES } ]
func (p *Parser) parseVersionTagAsOf(a *ast.AlterTableAction) error {
	if err := p.expectWords("AS", "OF"); err != nil {
		return err
	}
	if !p.curWord("VERSION") && !p.curWord("TIMESTAMP") {
		return p.syntaxErrorAtCur()
	}
	a.AsOfKind = strings.ToUpper(p.advance().Str)
	var err error
	if a.AsOf, err = p.parseExpr(); err != nil {
		return err
	}
	if !p.acceptWords("RETAIN") {
		return nil
	}
	n, err := p.expect(tokInt)
	if err != nil {
		return err
	}
	a.RetainCount = &n.Ival
	if !p.curWord("DAYS") && !p.curWord("HOURS") && !p.curWord("MINUTES") {
		return p.syntaxErrorAtCur()
	}
	a.RetainUnit = strings.ToUpper(p.advance().Str)
	return nil
}
