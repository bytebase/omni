package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// Policies
// ---------------------------------------------------------------------------
//
// The policies of every kind share ast.CreatePolicyStmt, ast.AlterPolicyStmt
// and one grammar, of which a policyForm says the parts its kind takes:
//
//	CREATE [ OR { REPLACE | ALTER } ] <kind> POLICY [ IF NOT EXISTS ] <name>
//	  [ AS ( [ <arg> [ <type> ] [ , ... ] ] ) RETURNS <type> -> <body> ]
//	  [ LANGUAGE <language> ]
//	  [ <property> = <value> [ ... ] ]
//	  [ [ WITH ] TAG ( <tag> = <value> [ , ... ] ) ]
//	  [ AS '<definition>' ]
//	ALTER <kind> POLICY [ IF EXISTS ] <name>
//	  { RENAME TO <new_name>
//	  | SET BODY -> <body>
//	  | SET <property> = <value> [ ... ] [ AS '<definition>' ]
//	  | AS '<definition>'
//	  | UNSET <property> [ , ... ]
//	  | SET TAG <tag> = <value> [ , ... ]
//	  | UNSET TAG <tag> [ , ... ]
//	  | { ADD | REMOVE } <property> = <value> }
//
// JOIN and PRIVACY POLICY, whose edition the account behind compat.tsv does not
// have, are read as the AGGREGATION and PROJECTION POLICY their pages resemble.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-masking-policy
// https://docs.snowflake.com/en/sql-reference/sql/alter-masking-policy
// and the CREATE and ALTER page of each other kind.

// policyForm is the grammar of one kind of policy.
type policyForm struct {
	words []string // the kind's keywords, POLICY included
	kind  ast.PolicyKind
	// orAlter is set where CREATE OR ALTER is taken, body where AS ( ) RETURNS
	// ... -> <body> and CREATE's TAG are, and language where LANGUAGE is.
	orAlter, body, language bool
	// rename, tags, definition and lists are set where RENAME TO, SET TAG and
	// UNSET TAG, AS '<definition>', and ADD and REMOVE are taken.
	rename, tags, definition, lists bool
	// commentOnly is set where only the page speaks for the kind, and it names no
	// property but COMMENT.
	commentOnly bool
}

var policyForms = []*policyForm{
	{words: []string{"MASKING", "POLICY"}, kind: ast.PolicyMasking, orAlter: true, body: true, rename: true, tags: true},
	{words: []string{"ROW", "ACCESS", "POLICY"}, kind: ast.PolicyRowAccess, orAlter: true, body: true, rename: true, tags: true},
	{words: []string{"AGGREGATION", "POLICY"}, kind: ast.PolicyAggregation, body: true, rename: true, tags: true},
	{words: []string{"PROJECTION", "POLICY"}, kind: ast.PolicyProjection, body: true, rename: true, tags: true},
	{words: []string{"JOIN", "POLICY"}, kind: ast.PolicyJoin, body: true, rename: true, tags: true, commentOnly: true},
	{words: []string{"PRIVACY", "POLICY"}, kind: ast.PolicyPrivacy, body: true, rename: true, tags: true, commentOnly: true},
	{words: []string{"SESSION", "POLICY"}, kind: ast.PolicySession, orAlter: true, rename: true, tags: true},
	{words: []string{"PASSWORD", "POLICY"}, kind: ast.PolicyPassword, orAlter: true, rename: true, tags: true},
	// The server refuses the SET TAG and UNSET TAG that ALTER AUTHENTICATION
	// POLICY's page writes.
	{words: []string{"AUTHENTICATION", "POLICY"}, kind: ast.PolicyAuthentication, orAlter: true, rename: true, tags: true},
	{words: []string{"NETWORK", "POLICY"}, kind: ast.PolicyNetwork, orAlter: true, rename: true, tags: true, lists: true},
	{words: []string{"PACKAGES", "POLICY"}, kind: ast.PolicyPackages, language: true, rename: true, tags: true},
	{words: []string{"FEATURE", "POLICY"}, kind: ast.PolicyFeature, orAlter: true, rename: true, tags: true, definition: true},
	{words: []string{"MAINTENANCE", "POLICY"}, kind: ast.PolicyMaintenance, rename: true, tags: true},
	{words: []string{"INGRESS", "POLICY"}, kind: ast.PolicyIngress, definition: true},
}

// startsPolicy reports the form of the policy whose keywords start at cur, or
// nil. It consumes nothing.
func (p *Parser) startsPolicy() *policyForm {
	for _, f := range policyForms {
		if p.atWords(f.words...) {
			return f
		}
	}
	return nil
}

// parseCreatePolicyStmt reads CREATE of a policy of form f. cur is f's first
// keyword; start is the CREATE token's Loc.
func (p *Parser) parseCreatePolicyStmt(start ast.Loc, orReplace, orAlter bool, f *policyForm) (ast.Node, error) {
	if orAlter && !f.orAlter {
		return nil, p.syntaxErrorAtCur()
	}
	for range f.words {
		p.advance()
	}
	stmt := &ast.CreatePolicyStmt{Kind: f.kind, OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	if f.body {
		if _, err := p.expect(kwAS); err != nil {
			return nil, err
		}
		if stmt.Args, err = p.parsePolicyArgs(); err != nil {
			return nil, err
		}
		if stmt.Returns, stmt.Body, err = p.parseBodyReturns(); err != nil {
			return nil, err
		}
	}
	if f.language {
		if err := p.expectWords("LANGUAGE"); err != nil {
			return nil, err
		}
		language, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		stmt.Language = language.Normalize()
	}
	if f.kind == ast.PolicyNetwork {
		p.acceptWithProperties()
	}
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}
	if err := f.checkProperties(stmt.Options); err != nil {
		return nil, err
	}
	if f.body && p.startsWithTags() {
		if stmt.Tags, err = p.parseWithTags(); err != nil {
			return nil, err
		}
	}
	if f.definition && p.curIs(kwAS) {
		if stmt.Definition, err = p.parsePolicyDefinition(); err != nil {
			return nil, err
		}
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parsePolicyArgs reads a body's signature: ( [ <arg> [ <type> ] [ , ... ] ] ).
func (p *Parser) parsePolicyArgs() ([]*ast.PolicyArg, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	if p.curIs(')') {
		p.advance() // consume ')'
		return nil, nil
	}
	var args []*ast.PolicyArg
	for {
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		arg := &ast.PolicyArg{Name: name, Loc: name.Loc}
		if !p.curIs(',') && !p.curIs(')') {
			if arg.DataType, err = p.parseDataType(); err != nil {
				return nil, err
			}
			arg.Loc.End = arg.DataType.Loc.End
		}
		args = append(args, arg)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return args, nil
}

// parseBodyReturns reads RETURNS <type> -> <body>.
func (p *Parser) parseBodyReturns() (*ast.TypeName, ast.Node, error) {
	if _, err := p.expect(kwRETURNS); err != nil {
		return nil, nil, err
	}
	ret, err := p.parseDataType()
	if err != nil {
		return nil, nil, err
	}
	body, err := p.parsePolicyBody()
	return ret, body, err
}

// parsePolicyBody reads -> <body>.
func (p *Parser) parsePolicyBody() (ast.Node, error) {
	if _, err := p.expect(tokArrow); err != nil {
		return nil, err
	}
	return p.parseExpr()
}

// parsePolicyDefinition reads AS '<definition>'.
func (p *Parser) parsePolicyDefinition() (*string, error) {
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	tok, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	return &tok.Str, nil
}

// parseAlterPolicyStmt reads ALTER of a policy of form f. cur is f's first
// keyword; start is the ALTER token's Loc.
func (p *Parser) parseAlterPolicyStmt(start ast.Loc, f *policyForm) (ast.Node, error) {
	for range f.words {
		p.advance()
	}
	stmt := &ast.AlterPolicyStmt{Kind: f.kind, Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	switch {
	case p.curIs(kwRENAME) && f.rename:
		stmt.Action = ast.AlterPolicyRename
		stmt.NewName, err = p.parseRenameTo()

	case f.body && p.atWords("SET", "BODY") && !p.atSetProperty():
		p.advance() // consume SET
		p.advance() // consume BODY
		stmt.Action = ast.AlterPolicySetBody
		stmt.Body, err = p.parsePolicyBody()

	case f.commentOnly && p.curIs(kwUNSET) && !p.nextStartsTag():
		p.advance() // consume UNSET
		stmt.Action = ast.AlterPolicyUnset
		stmt.UnsetProps = []string{"COMMENT"}
		err = p.expectWords("COMMENT")

	case f.tags && p.curIs(kwUNSET):
		stmt.Action = ast.AlterPolicyUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterPolicyUnsetTag
		}

	case p.curIs(kwSET):
		stmt.Action = ast.AlterPolicySet
		if f.tags {
			stmt.Options, stmt.Tags, err = p.parseSet(false)
		} else {
			p.advance() // consume SET
			stmt.Options, err = p.parseSetProperties()
		}
		if stmt.Tags != nil {
			stmt.Action = ast.AlterPolicySetTag
			break
		}
		if err == nil && f.definition && p.curIs(kwAS) {
			stmt.Definition, err = p.parsePolicyDefinition()
		}

	case p.curIs(kwUNSET):
		p.advance() // consume UNSET
		stmt.Action = ast.AlterPolicyUnset
		stmt.UnsetProps, err = p.parseUnsetProperties()

	case p.curIs(kwAS) && f.definition:
		stmt.Action = ast.AlterPolicyAs
		stmt.Definition, err = p.parsePolicyDefinition()

	case (p.curIs(kwADD) || p.curIs(kwREMOVE)) && f.lists:
		stmt.Action = ast.AlterPolicyAdd
		if p.advance().Type == kwREMOVE {
			stmt.Action = ast.AlterPolicyRemove
		}
		if !p.startsProperty() {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.Options, err = p.parseProperties()

	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err == nil {
		err = f.checkProperties(stmt.Options)
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// checkProperties reports the first of opts that a commentOnly kind lacks.
func (f *policyForm) checkProperties(opts []*ast.CopyOption) error {
	for _, o := range opts {
		if f.commentOnly && o.Name != "COMMENT" {
			return propertyError(o)
		}
	}
	return nil
}
