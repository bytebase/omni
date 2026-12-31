package parser

import (
	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Semantic views
// ---------------------------------------------------------------------------
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-semantic-view
//	https://docs.snowflake.com/en/sql-reference/sql/alter-semantic-view
//
// The pages leave out VARIABLES, EXTENSION and ALTER MATERIALIZATION, which the
// server reads, and it holds the clauses to one order.

// parseCreateSemanticViewStmt parses CREATE SEMANTIC VIEW, whose clauses
// ast.CreateSemanticViewStmt lists. start is the Loc of CREATE; cur is SEMANTIC.
func (p *Parser) parseCreateSemanticViewStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume SEMANTIC
	if _, err := p.expect(kwVIEW); err != nil {
		return nil, err
	}
	stmt := &ast.CreateSemanticViewStmt{OrReplace: orReplace, OrAlter: orAlter, Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}

	p.inSemanticView = true
	defer func() { p.inSemanticView = false }()
	for _, s := range []struct {
		keyword string
		item    func() error
	}{
		{"IMPORTS", p.parseSemanticImport},
		{"TABLES", p.parseSemanticTable},
		{"RELATIONSHIPS", p.parseSemanticRelationship},
		{"VARIABLES", p.parseSemanticVariable},
		{"FACTS", func() error { return p.parseSemanticExpression(false) }},
		{"DIMENSIONS", func() error { return p.parseSemanticExpression(false) }},
		{"METRICS", func() error { return p.parseSemanticExpression(true) }},
	} {
		if err := p.parseSemanticSection(stmt, s.keyword, s.item); err != nil {
			return nil, err
		}
	}
	if p.curWord("COMMENT") {
		comment, err := p.parseNamedProperty("COMMENT", propString)
		if err != nil {
			return nil, err
		}
		stmt.Options = append(stmt.Options, comment)
	}
	for _, key := range []string{"AI_SQL_GENERATION", "AI_QUESTION_CATEGORIZATION"} {
		if !p.curWord(key) {
			continue
		}
		opt := &ast.CopyOption{Name: key, Loc: ast.Loc{Start: p.advance().Loc.Start}}
		text, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		opt.Lit = &ast.Literal{Kind: ast.LitString, Value: text.Str, Loc: text.Loc}
		opt.Loc.End = text.Loc.End
		stmt.Options = append(stmt.Options, opt)
	}
	if err := p.parseSemanticSection(stmt, "AI_VERIFIED_QUERIES", p.parseVerifiedQuery); err != nil {
		return nil, err
	}
	optStart := p.cur.Loc.Start
	if p.acceptWords("WITH", "EXTENSION") || p.acceptWords("EXTENSION") {
		ext := &ast.CopyOption{Name: "EXTENSION", Loc: ast.Loc{Start: optStart}}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		if ext.Group, err = p.parsePropertyEntries(); err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		ext.Loc.End = p.prev.Loc.End
		stmt.Options = append(stmt.Options, ext)
	}
	if p.startsWithTags() {
		if stmt.Tags, err = p.parseWithTags(); err != nil {
			return nil, err
		}
	}
	stmt.CopyGrants = p.acceptGrants()
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseSemanticSection reads keyword ( <item> [ , ... ] ) into stmt when cur is
// keyword.
func (p *Parser) parseSemanticSection(stmt *ast.CreateSemanticViewStmt, keyword string, item func() error) error {
	start := p.cur.Loc.Start
	if !p.acceptWords(keyword) {
		return nil
	}
	open, err := p.expect('(')
	if err != nil {
		return err
	}
	for {
		if err := item(); err != nil {
			return err
		}
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	end, err := p.expect(')')
	if err != nil {
		return err
	}
	stmt.Sections = append(stmt.Sections, &ast.SemanticViewSection{
		Keyword: keyword,
		Body:    p.srcSlice(open.Loc.End, end.Loc.Start),
		Loc:     ast.Loc{Start: start, End: end.Loc.End},
	})
	return nil
}

// parseSemanticImport reads an item of IMPORTS, another semantic view and what of it:
//
//	<semantic_view> [ { DIMENSIONS | METRICS | FACTS } ( { * | <name> [ , ... ] } ) ... ]
func (p *Parser) parseSemanticImport() error {
	if _, err := p.parseObjectName(); err != nil {
		return err
	}
	for p.acceptWords("DIMENSIONS") || p.acceptWords("METRICS") || p.acceptWords("FACTS") {
		if _, err := p.expect('('); err != nil {
			return err
		}
		if _, all := p.match('*'); !all {
			for {
				if _, err := p.parseObjectName(); err != nil {
					return err
				}
				if _, ok := p.match(','); !ok {
					break
				}
			}
		}
		if _, err := p.expect(')'); err != nil {
			return err
		}
	}
	return nil
}

// parseSemanticTable reads an item of TABLES:
//
//	[ <alias> AS ] { <table> | ( <query> ) }
//	  [ PRIMARY KEY ( <col> [ , ... ] ) ] [ UNIQUE ( <col> [ , ... ] ) ... ]
//	  [ [ CONSTRAINT <name> ] DISTINCT RANGE BETWEEN <col> AND <col> EXCLUSIVE ... ]
//	  [ WITH SYNONYMS [ = ] ( '<synonym>' [ , ... ] ) ]
//	  [ [ WITH ] TAG ( ... ) ] [ COMMENT = '<string>' ]
func (p *Parser) parseSemanticTable() error {
	aliased := isNameToken(p.cur.Type) && p.nextIs(kwAS)
	if aliased {
		p.advance() // consume the alias
		p.advance() // consume AS
	}
	var err error
	if aliased && p.curIs('(') {
		_, err = p.parseSubquery()
	} else {
		_, err = p.parseObjectName()
	}
	if err != nil {
		return err
	}
	if p.acceptWords("PRIMARY", "KEY") {
		if _, err := p.parseIdentListInParens(); err != nil {
			return err
		}
	}
	for p.acceptWords("UNIQUE") {
		if _, err := p.parseIdentListInParens(); err != nil {
			return err
		}
	}
	for p.curIs(kwCONSTRAINT) || p.curIs(kwDISTINCT) {
		if p.acceptWords("CONSTRAINT") {
			if _, err := p.parseIdent(); err != nil {
				return err
			}
		}
		if err := p.expectWords("DISTINCT", "RANGE"); err != nil {
			return err
		}
		if err := p.parseSemanticRange(); err != nil {
			return err
		}
	}
	return p.parseSemanticDescription()
}

// parseSemanticRange reads BETWEEN <col> AND <col> EXCLUSIVE.
func (p *Parser) parseSemanticRange() error {
	if err := p.expectWords("BETWEEN"); err != nil {
		return err
	}
	if _, err := p.parseIdent(); err != nil {
		return err
	}
	if err := p.expectWords("AND"); err != nil {
		return err
	}
	if _, err := p.parseIdent(); err != nil {
		return err
	}
	return p.expectWords("EXCLUSIVE")
}

// parseSemanticDescription reads
//
//	[ WITH SYNONYMS [ = ] ( '<synonym>' [ , ... ] ) ]
//	[ [ WITH ] TAG ( ... ) ] [ COMMENT = '<string>' ]
func (p *Parser) parseSemanticDescription() error {
	if p.acceptWords("WITH", "SYNONYMS") {
		p.match('=')
		if _, err := p.expect('('); err != nil {
			return err
		}
		if _, err := p.parseTagStringList(); err != nil {
			return err
		}
		if _, err := p.expect(')'); err != nil {
			return err
		}
	}
	if p.startsWithTags() {
		if _, err := p.parseWithTags(); err != nil {
			return err
		}
	}
	if p.curWord("COMMENT") {
		if _, err := p.parseNamedProperty("COMMENT", propString); err != nil {
			return err
		}
	}
	return nil
}

// parseSemanticRelationship reads an item of RELATIONSHIPS:
//
//	[ <name> AS ] <table> [ ( <col> [ , ... ] ) ]
//	  REFERENCES <table> [ ( <referenced> [ , ... ] ) ]
//	<referenced> ::= [ ASOF ] <col> | BETWEEN <col> AND <col> EXCLUSIVE
func (p *Parser) parseSemanticRelationship() error {
	if _, err := p.parseIdent(); err != nil {
		return err
	}
	if p.acceptWords("AS") {
		if _, err := p.parseIdent(); err != nil {
			return err
		}
	}
	if p.curIs('(') {
		if _, err := p.parseIdentListInParens(); err != nil {
			return err
		}
	}
	if err := p.expectWords("REFERENCES"); err != nil {
		return err
	}
	if _, err := p.parseIdent(); err != nil {
		return err
	}
	if !p.curIs('(') {
		return nil
	}
	for {
		p.advance() // consume '(' or ','
		if p.curIs(kwBETWEEN) {
			if err := p.parseSemanticRange(); err != nil {
				return err
			}
		} else {
			if p.curIs(kwASOF) && isNameToken(p.peekNext().Type) {
				p.advance() // consume ASOF
			}
			if _, err := p.parseIdent(); err != nil {
				return err
			}
		}
		if !p.curIs(',') {
			_, err := p.expect(')')
			return err
		}
	}
}

// parseSemanticVariable reads an item of VARIABLES:
//
//	<name> [ <type> ] [ { DEFAULT | := } <expr> ] [ COMMENT = '<string>' ]
func (p *Parser) parseSemanticVariable() error {
	if _, err := p.parseIdent(); err != nil {
		return err
	}
	if isNameToken(p.cur.Type) && !p.curWord("DEFAULT") && !p.curWord("COMMENT") {
		if _, err := p.parseDataType(); err != nil {
			return err
		}
	}
	if p.tryParseAssignOp() || p.acceptWords("DEFAULT") {
		if _, err := p.parseExpr(); err != nil {
			return err
		}
	}
	if p.curWord("COMMENT") {
		_, err := p.parseNamedProperty("COMMENT", propString)
		return err
	}
	return nil
}

// parseSemanticExpression reads an item of FACTS, DIMENSIONS or METRICS:
//
//	[ PRIVATE | PUBLIC ] [ <table>. ]<name> [ LABELS = ( FILTER ) ]
//	  [ USING ( <relationship> [ , ... ] ) ]
//	  [ NON ADDITIVE BY ( <expr> [ ASC | DESC ] [ NULLS { FIRST | LAST } ] [ , ... ] ) ]
//	  AS <expr> [ WITH SYNONYMS ... ] [ [ WITH ] TAG ( ... ) ] [ COMMENT = '<string>' ]
//	  [ WITH CORTEX SEARCH SERVICE <name> [ USING <col> ] ]
//
// Only a metric takes NON ADDITIVE BY, and it takes no LABELS or search service.
func (p *Parser) parseSemanticExpression(metric bool) error {
	if (p.curWord("PRIVATE") || p.curWord("PUBLIC")) && isNameToken(p.peekNext().Type) && !p.nextIs(kwAS) {
		p.advance() // consume PRIVATE or PUBLIC
	}
	if _, err := p.parseIdent(); err != nil {
		return err
	}
	if p.curIs('.') {
		p.advance() // consume '.'
		if _, err := p.parseIdent(); err != nil {
			return err
		}
	}
	if !metric && p.acceptWords("LABELS") {
		if _, err := p.expect('='); err != nil {
			return err
		}
		if _, err := p.expect('('); err != nil {
			return err
		}
		if err := p.expectWords("FILTER"); err != nil {
			return err
		}
		if _, err := p.expect(')'); err != nil {
			return err
		}
	}
	if p.acceptWords("USING") {
		if _, err := p.parseIdentListInParens(); err != nil {
			return err
		}
	}
	if metric && p.acceptWords("NON", "ADDITIVE") {
		if err := p.expectWords("BY"); err != nil {
			return err
		}
		if _, err := p.expect('('); err != nil {
			return err
		}
		if _, err := p.parseOrderByList(); err != nil {
			return err
		}
		if _, err := p.expect(')'); err != nil {
			return err
		}
	}
	if err := p.expectWords("AS"); err != nil {
		return err
	}
	if _, err := p.parseExpr(); err != nil {
		return err
	}
	if err := p.parseSemanticDescription(); err != nil {
		return err
	}
	if metric || !p.acceptWords("WITH", "CORTEX", "SEARCH", "SERVICE") {
		return nil
	}
	if _, err := p.parseObjectName(); err != nil {
		return err
	}
	if p.acceptWords("USING") {
		_, err := p.parseIdent()
		return err
	}
	return nil
}

// parseVerifiedQuery reads an item of AI_VERIFIED_QUERIES:
//
//	<name> AS ( <key> <value> [ ... ] )
//
// The page lists QUESTION, VERIFIED_AT, ONBOARDING_QUESTION, VERIFIED_BY and SQL;
// the server reads any key, with a property's value.
func (p *Parser) parseVerifiedQuery() error {
	if _, err := p.parseIdent(); err != nil {
		return err
	}
	if err := p.expectWords("AS"); err != nil {
		return err
	}
	if _, err := p.expect('('); err != nil {
		return err
	}
	for {
		if _, err := p.parseIdent(); err != nil {
			return err
		}
		if err := p.parsePropertyValue(&ast.CopyOption{}); err != nil {
			return err
		}
		if p.curIs(')') {
			p.advance() // consume ')'
			return nil
		}
	}
}

// parseAlterSemanticViewStmt parses ALTER SEMANTIC VIEW [ IF EXISTS ] <name>
// <action>, whose actions ast.AlterSemanticViewStmt lists. cur is SEMANTIC.
func (p *Parser) parseAlterSemanticViewStmt() (ast.Node, error) {
	stmt := &ast.AlterSemanticViewStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if _, err := p.expect(kwVIEW); err != nil {
		return nil, err
	}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case p.acceptWords("RENAME", "TO"):
		stmt.Action = ast.AlterSemanticViewRename
		stmt.NewName, err = p.parseObjectName()
	case p.curIs(kwSET):
		stmt.Action = ast.AlterSemanticViewSet
		if stmt.Options, stmt.Tags, err = p.parseSet(false); stmt.Tags != nil {
			stmt.Action = ast.AlterSemanticViewSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterSemanticViewUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterSemanticViewUnsetTag
		}
	default:
		err = p.parseAlterSemanticViewMaterialization(stmt)
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// semanticViewMaterializationActions are the actions that take a
// materialization's name alone, by their verb.
var semanticViewMaterializationActions = map[string]ast.AlterSemanticViewAction{
	"DROP":    ast.AlterSemanticViewDropMaterialization,
	"SUSPEND": ast.AlterSemanticViewSuspendMaterialization,
	"RESUME":  ast.AlterSemanticViewResumeMaterialization,
	"REFRESH": ast.AlterSemanticViewRefreshMaterialization,
}

// parseAlterSemanticViewMaterialization reads an action on a materialization into
// stmt. cur is its verb.
func (p *Parser) parseAlterSemanticViewMaterialization(stmt *ast.AlterSemanticViewStmt) error {
	var err error
	for verb, action := range semanticViewMaterializationActions {
		if p.acceptWords(verb, "MATERIALIZATION") {
			stmt.Action = action
			stmt.Materialization, err = p.parseObjectSimpleName()
			return err
		}
	}
	if p.acceptWords("ALTER", "MATERIALIZATION") {
		if stmt.Materialization, err = p.parseObjectSimpleName(); err != nil {
			return err
		}
		if p.acceptWords("UNSET") {
			stmt.Action = ast.AlterSemanticViewUnsetMaterialization
			stmt.UnsetProps, err = p.parseUnsetProperties()
			return err
		}
		if err = p.expectWords("SET"); err != nil {
			return err
		}
		stmt.Action = ast.AlterSemanticViewSetMaterialization
		stmt.Options, err = p.parseSetProperties()
		return err
	}

	if err = p.expectWords("ADD", "MATERIALIZATION"); err != nil {
		return err
	}
	stmt.Action = ast.AlterSemanticViewAddMaterialization
	if stmt.Materialization, err = p.parseObjectSimpleName(); err != nil {
		return err
	}
	if stmt.Options, err = p.parseSetProperties(); err != nil {
		return err
	}
	if p.acceptWords("IMMUTABLE", "WHERE") {
		if stmt.ImmutableWhere, err = p.parseParenCondition(); err != nil {
			return err
		}
	}
	if err = p.expectWords("AS", "DIMENSIONS"); err != nil {
		return err
	}
	if stmt.Dimensions, err = p.parseExprList(); err != nil {
		return err
	}
	if err = p.expectWords("METRICS"); err != nil {
		return err
	}
	if stmt.Metrics, err = p.parseExprList(); err != nil {
		return err
	}
	if p.acceptWords("WHERE") {
		stmt.Where, err = p.parseParenCondition()
	}
	return err
}

// parseParenCondition reads ( <condition> ).
func (p *Parser) parseParenCondition() (ast.Node, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return cond, nil
}

// ---------------------------------------------------------------------------
// CREATE DATASET
// ---------------------------------------------------------------------------

// parseCreateDatasetStmt parses CREATE [ OR REPLACE ] DATASET [ IF NOT EXISTS ]
// <name>. The page writes CREATE IF NOT EXISTS DATASET <name>, which the server
// refuses; both are read. cur is DATASET or IF; start is the CREATE token's Loc.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-dataset
func (p *Parser) parseCreateDatasetStmt(start ast.Loc, orReplace, _ bool) (ast.Node, error) {
	stmt := &ast.CreateDatasetStmt{OrReplace: orReplace, Loc: ast.Loc{Start: start.Start}}
	stmt.IfNotExists = p.acceptWords("IF", "NOT", "EXISTS")
	p.advance() // consume DATASET
	if !stmt.IfNotExists {
		if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
			return nil, err
		}
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// startsDatasetVersionClause reports whether cur begins one of ADD VERSION's
// clauses after its query: PARTITION BY, COMMENT =, or METADATA =. It
// consumes nothing.
func (p *Parser) startsDatasetVersionClause() bool {
	if p.curIs(kwPARTITION) {
		return p.nextIs(kwBY)
	}
	return (p.curWord("COMMENT") || p.curWord("METADATA")) && p.nextIs('=')
}

// ---------------------------------------------------------------------------
// ALTER DATASET
// ---------------------------------------------------------------------------

// parseAlterDatasetStmt parses
//
//	ALTER DATASET <name> ADD VERSION <version_name>
//	  FROM <select_statement>
//	  [ PARTITION BY <string_expr> ]
//	  [ COMMENT = '<comment>' ]
//	  [ METADATA = '<metadata>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-dataset-add-version
//
//	ALTER DATASET [ IF EXISTS ] <name> DROP VERSION <version_name>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-dataset-drop-version
//
// A version's name is an identifier or, as the ADD VERSION example writes it,
// a string; the example also parenthesizes the query. cur is DATASET; start is
// the ALTER token's Loc.
func (p *Parser) parseAlterDatasetStmt(start ast.Loc) (ast.Node, error) {
	p.advance() // consume DATASET
	stmt := &ast.AlterDatasetStmt{Loc: ast.Loc{Start: start.Start}}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	switch {
	case p.acceptWords("DROP", "VERSION"):
		stmt.Drop = true
	case !stmt.IfExists && p.acceptWords("ADD", "VERSION"):
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if p.curIs(tokString) {
		tok := p.advance()
		stmt.Version = ast.Ident{Name: tok.Str, Quoted: true, Loc: tok.Loc}
	} else {
		stmt.Version, err = p.parseIdent()
		if err != nil {
			return nil, err
		}
	}
	if stmt.Drop {
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}

	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	// The query may run up to the version's clauses unparenthesized, so its
	// last item or table takes no implicit alias that starts one of them.
	outer := p.inDatasetQuery
	p.inDatasetQuery = true
	if p.curIs(kwWITH) {
		stmt.Query, err = p.parseWithQueryExpr()
	} else {
		stmt.Query, err = p.parseQueryExpr()
	}
	p.inDatasetQuery = outer
	if err != nil {
		return nil, err
	}
	if p.curIs(kwPARTITION) {
		p.advance() // consume PARTITION
		if _, err := p.expect(kwBY); err != nil {
			return nil, err
		}
		if stmt.PartitionBy, err = p.parseExpr(); err != nil {
			return nil, err
		}
	}
	for _, key := range []string{"COMMENT", "METADATA"} {
		if !p.curIsWord(key) || !p.startsProperty() {
			continue
		}
		opt, err := p.parseProperty()
		if err != nil {
			return nil, err
		}
		if opt.Lit == nil || opt.Lit.Kind != ast.LitString {
			return nil, &ParseError{Position: opt.Loc.Start, End: opt.Loc.End, Message: "syntax error: " + key + " is a string"}
		}
		stmt.Options = append(stmt.Options, opt)
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

// parseTagStringList parses a comma-separated list of string literals:
// '<v1>' [ , '<v2>' ... ]. Consumes at least one.
func (p *Parser) parseTagStringList() ([]string, error) {
	var values []string
	for {
		tok, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		values = append(values, tok.Str)
		if p.curIs(',') {
			p.advance() // consume ','
			continue
		}
		break
	}
	return values, nil
}
