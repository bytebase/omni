package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// parseStageSource parses into ref the files FROM reads:
//
//	{ @<stage>[/<path>] | '<location>' } [ ( <option> => <value> [ , ... ] ) ]
//
// https://docs.snowflake.com/en/user-guide/querying-stage
func (p *Parser) parseStageSource(ref *ast.TableRef) error {
	if p.curIs('@') {
		stage, err := p.parseStageRef()
		if err != nil {
			return err
		}
		ref.Stage = stage
	} else {
		tok := p.advance()
		ref.Stage = &ast.StageLocation{Kind: ast.StageExternal, Raw: tok.Str, Loc: tok.Loc}
	}
	if !p.curIs('(') {
		return nil
	}
	p.advance() // consume '('
	for !p.curIs(')') || len(ref.StageOptions) > 0 {
		name, err := p.parseIdent()
		if err != nil {
			return err
		}
		if !p.curIs(tokAssoc) && !p.curIs('=') {
			return p.syntaxErrorAtCur()
		}
		p.advance() // consume '=>' or '='
		value, err := p.parseExpr()
		if err != nil {
			return err
		}
		ref.StageOptions = append(ref.StageOptions, &ast.CallArg{
			Name:  name,
			Value: value,
			Loc:   ast.Loc{Start: name.Loc.Start, End: p.prev.Loc.End},
		})
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	_, err := p.expect(')')
	return err
}

// startsDirectory reports whether cur starts DIRECTORY( in FROM.
func (p *Parser) startsDirectory() bool {
	return p.nextIs('(') && p.curWord("DIRECTORY")
}

// parseDirectory parses the list of the files of a stage, as the call of a table
// function:
//
//	DIRECTORY( [ @<stage> | '<stage>' | $<variable> | :<variable> | ? ] )
//
// https://docs.snowflake.com/en/user-guide/data-load-dirtables-query
func (p *Parser) parseDirectory() (*ast.FuncCallExpr, error) {
	name := p.advance() // consume DIRECTORY
	call := &ast.FuncCallExpr{
		Name: ast.ObjectName{Name: ast.Ident{Name: name.Str, Loc: name.Loc}, Loc: name.Loc},
		Loc:  ast.Loc{Start: name.Loc.Start},
	}
	p.advance() // consume '('
	var stage ast.Node
	var err error
	switch {
	case p.curIs('@'):
		stage, err = p.parseStageName()
	case p.curIs(tokString), p.curIs(tokVariable), p.curIs(':'), p.curIs('?'):
		stage, err = p.parsePrimaryExpr()
	}
	if err != nil {
		return nil, err
	}
	if stage != nil {
		call.Args = []ast.Node{stage}
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	call.Loc.End = p.prev.Loc.End
	return call, nil
}

// parseSemanticViewSource parses
//
//	SEMANTIC_VIEW( <name> { METRICS | DIMENSIONS | FACTS } <item> [ , ... ] ... [ WHERE <predicate> ] )
//
// https://docs.snowflake.com/en/sql-reference/constructs/semantic_view
func (p *Parser) parseSemanticViewSource() (*ast.SemanticViewSource, error) {
	view := &ast.SemanticViewSource{Loc: p.cur.Loc}
	p.advance() // consume SEMANTIC_VIEW
	p.advance() // consume '('
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	view.Name = name
	for len(view.Clauses) == 0 || p.startsSemanticViewClause() {
		if !p.startsSemanticViewClause() {
			return nil, p.syntaxErrorAtCur()
		}
		word := p.advance()
		clause := &ast.SemanticViewClause{Kind: strings.ToUpper(word.Str), Loc: word.Loc}
		for {
			item, err := p.parseSemanticViewItem()
			if err != nil {
				return nil, err
			}
			clause.Items = append(clause.Items, item)
			if !p.curIs(',') {
				break
			}
			p.advance() // consume ','
		}
		clause.Loc.End = p.prev.Loc.End
		view.Clauses = append(view.Clauses, clause)
	}
	if p.curIs(kwWHERE) {
		p.advance() // consume WHERE
		if view.Where, err = p.parseExpr(); err != nil {
			return nil, err
		}
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return nil, err
	}
	view.Loc.End = closeTok.Loc.End
	return view, nil
}

func (p *Parser) startsSemanticViewClause() bool {
	return p.curIs(kwMETRICS) || p.curIs(kwDIMENSIONS) || p.curIs(kwFACTS)
}

// parseSemanticViewItem parses <expr> [ [ AS ] <alias> ], or a star.
func (p *Parser) parseSemanticViewItem() (*ast.SelectTarget, error) {
	item := &ast.SelectTarget{Loc: p.cur.Loc}
	expr, err := p.parseExprOrStar()
	if err != nil {
		return nil, err
	}
	item.Expr = expr
	_, item.Star = expr.(*ast.StarExpr)
	if !item.Star && !p.startsSemanticViewClause() {
		item.Alias, _ = p.parseColumnAlias()
	}
	item.Loc.End = p.prev.Loc.End
	return item, nil
}

// parseResample parses the optional
//
//	RESAMPLE( USING <column> INCREMENT BY <constant> [ PARTITION BY <expr> [ , ... ] ]
//	          [ METADATA_COLUMNS <function>() [ [ AS ] <alias> ] [ , ... ] ] )
//
// into ref.
//
// https://docs.snowflake.com/en/sql-reference/constructs/resample
func (p *Parser) parseResample(ref *ast.TableRef) error {
	if !p.curIsUnquotedWord("RESAMPLE") || !p.nextIs('(') {
		return nil
	}
	resample := &ast.ResampleClause{Loc: p.cur.Loc}
	p.advance() // consume RESAMPLE
	p.advance() // consume '('
	if _, err := p.expect(kwUSING); err != nil {
		return err
	}
	using, err := p.parsePrimaryExpr()
	if err != nil {
		return err
	}
	column, ok := using.(*ast.ColumnRef)
	if !ok {
		return p.syntaxErrorAtCur()
	}
	resample.Using = column
	if err := p.expectWords("INCREMENT", "BY"); err != nil {
		return err
	}
	if !p.curIs(tokInt) && !p.curIs(tokFloat) && !p.curIs(tokReal) && !p.curIs(kwINTERVAL) {
		return p.syntaxErrorAtCur()
	}
	if resample.Increment, err = p.parsePrimaryExpr(); err != nil {
		return err
	}
	if p.curIs(kwPARTITION) {
		p.advance() // consume PARTITION
		if _, err := p.expect(kwBY); err != nil {
			return err
		}
		if resample.PartitionBy, err = p.parseExprList(); err != nil {
			return err
		}
	}
	if p.acceptWords("METADATA_COLUMNS") {
		for {
			column := &ast.SelectTarget{Loc: p.cur.Loc}
			if column.Expr, err = p.parsePrimaryExpr(); err != nil {
				return err
			}
			column.Alias, _ = p.parseColumnAlias()
			column.Loc.End = p.prev.Loc.End
			resample.Metadata = append(resample.Metadata, column)
			if !p.curIs(',') {
				break
			}
			p.advance() // consume ','
		}
	}
	closeTok, err := p.expect(')')
	if err != nil {
		return err
	}
	resample.Loc.End = closeTok.Loc.End
	ref.Resample = resample
	ref.Loc.End = closeTok.Loc.End
	return nil
}
