package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Tag DDL — CREATE / ALTER TAG
// ---------------------------------------------------------------------------

// parseCreateTagStmt parses
//
//	CREATE [ OR REPLACE | OR ALTER ] TAG [ IF NOT EXISTS ] <name>
//	  [ ALLOWED_VALUES <value> [ , ... ] ] [ <properties> ]
//
// start is the Loc of the CREATE token and cur is TAG.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-tag
func (p *Parser) parseCreateTagStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume TAG
	stmt := &ast.CreateTagStmt{OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if p.startsAllowedValues() {
		values, err := p.parseAllowedValues()
		if err != nil {
			return nil, err
		}
		stmt.Options = append(stmt.Options, values)
	} else {
		p.acceptWithProperties()
	}
	opts, err := p.parseProperties()
	if err != nil {
		return nil, err
	}
	stmt.Options = append(stmt.Options, opts...)
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// startsAllowedValues reports whether cur begins the clause ALLOWED_VALUES
// <value> [ , ... ]. ALLOWED_VALUES = <value> sets a property of that name.
func (p *Parser) startsAllowedValues() bool {
	return p.curIs(kwALLOWED_VALUES) && !p.nextIs('=')
}

// parseAllowedValues reads ALLOWED_VALUES <value> [ , ... ] into an option whose
// List holds the values, or whose Group does when one of them is no literal.
func (p *Parser) parseAllowedValues() (*ast.CopyOption, error) {
	opt := &ast.CopyOption{Name: "ALLOWED_VALUES", Loc: ast.Loc{Start: p.advance().Loc.Start}}
	for {
		value := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		if err := p.parsePropertyValue(value); err != nil {
			return nil, err
		}
		value.Loc.End = p.prev.Loc.End
		if value.Lit != nil {
			opt.List = append(opt.List, value.Lit)
		}
		opt.Group = append(opt.Group, value)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if len(opt.List) == len(opt.Group) {
		opt.Group = nil
	} else {
		opt.List = nil
	}
	opt.Loc.End = p.prev.Loc.End
	return opt, nil
}

// parseAlterTagStmt parses ALTER TAG [ IF EXISTS ] <name> <action>. cur is TAG.
//
//	RENAME TO <new_name>
//	{ ADD | DROP } ALLOWED_VALUES <value> [ , ... ]
//	SET { ALLOWED_VALUES <value> [ , ... ] | <properties> }
//	UNSET { ALLOWED_VALUES | <property> [ , ... ] | DCM PROJECT }
//	SET <kind> POLICY <policy> [ FORCE ]
//	UNSET <kind> POLICY <policy>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-tag
func (p *Parser) parseAlterTagStmt() (ast.Node, error) {
	stmt := &ast.AlterTagStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case p.acceptWords("RENAME", "TO"):
		stmt.Action = ast.AlterTagRename
		stmt.NewName, err = p.parseObjectName()
	case p.curIs(kwADD), p.curIs(kwDROP):
		stmt.Action = ast.AlterTagAddAllowedValues
		if p.curIs(kwDROP) {
			stmt.Action = ast.AlterTagDropAllowedValues
		}
		p.advance() // consume ADD or DROP
		if !p.startsAllowedValues() {
			return nil, p.syntaxErrorAtCur()
		}
		err = p.parseTagAllowedValues(stmt)
	case p.curIs(kwSET):
		p.advance() // consume SET
		if kind := p.acceptTagPolicyKind(); kind != "" {
			stmt.Action, stmt.PolicyKind = ast.AlterTagSetPolicy, kind
			if err = p.parseTagPolicies(stmt); err == nil {
				_, stmt.Force = p.match(kwFORCE)
			}
			break
		}
		stmt.Action = ast.AlterTagSet
		if p.startsAllowedValues() {
			err = p.parseTagAllowedValues(stmt)
		} else {
			stmt.Options, err = p.parseSetProperties()
		}
	case p.curIs(kwUNSET):
		p.advance() // consume UNSET
		if kind := p.acceptTagPolicyKind(); kind != "" {
			stmt.Action, stmt.PolicyKind = ast.AlterTagUnsetPolicy, kind
			err = p.parseTagPolicies(stmt)
			break
		}
		stmt.Action = ast.AlterTagUnset
		if _, ok := p.match(kwALLOWED_VALUES); ok { // which no other name may follow
			stmt.UnsetProps = []string{"ALLOWED_VALUES"}
		} else {
			stmt.UnsetProps, err = p.parseUnsetPropertiesOrProject()
		}
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseTagAllowedValues reads ALLOWED_VALUES <value> [ , ... ] as the statement's
// one option.
func (p *Parser) parseTagAllowedValues(stmt *ast.AlterTagStmt) error {
	values, err := p.parseAllowedValues()
	stmt.Options = []*ast.CopyOption{values}
	return err
}

// tagPolicyKinds are the kinds of policy a tag carries to what it is set on.
var tagPolicyKinds = []string{"MASKING", "ROW ACCESS", "AGGREGATION", "PROJECTION", "JOIN", "DATA MOVEMENT"}

// acceptTagPolicyKind consumes <kind> POLICY and returns the kind, or "" when cur
// begins none.
func (p *Parser) acceptTagPolicyKind() string {
	for _, kind := range tagPolicyKinds {
		if p.acceptWords(append(strings.Fields(kind), "POLICY")...) {
			return kind
		}
	}
	return ""
}

// parseTagPolicies reads what follows <kind> POLICY: a name, which more MASKING
// POLICY <policy> may follow and a row access policy's columns.
func (p *Parser) parseTagPolicies(stmt *ast.AlterTagStmt) error {
	for {
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		stmt.Policies = append(stmt.Policies, name)
		if stmt.PolicyKind != "MASKING" || !p.curIs(',') {
			break
		}
		p.advance() // consume ','
		if err := p.expectWords("MASKING", "POLICY"); err != nil {
			return err
		}
	}
	if stmt.PolicyKind != "ROW ACCESS" || !p.curIs(kwON) {
		return nil
	}
	p.advance() // consume ON
	var err error
	stmt.PolicyArgs, err = p.parsePolicyArgs()
	return err
}
