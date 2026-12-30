package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Semantic view and dataset DDL — CREATE / ALTER
// ---------------------------------------------------------------------------
//
// The TABLES / RELATIONSHIPS / FACTS / DIMENSIONS / METRICS /
// AI_VERIFIED_QUERIES sections of a SEMANTIC VIEW are comma-separated definition
// lists whose inner grammar is large; each section's body is captured as a
// balanced raw group.

// ---------------------------------------------------------------------------
// CREATE SEMANTIC VIEW
// ---------------------------------------------------------------------------

// parseCreateSemanticViewStmt parses
//
//	CREATE [ OR REPLACE ] SEMANTIC VIEW [ IF NOT EXISTS ] <name>
//	  TABLES ( ... )
//	  [ RELATIONSHIPS ( ... ) ] [ FACTS ( ... ) ] [ DIMENSIONS ( ... ) ]
//	  [ METRICS ( ... ) ] [ AI_VERIFIED_QUERIES ( ... ) ]
//	  [ COMMENT = '<string>' ] [ AI_SQL_GENERATION '<...>' ] [ AI_QUESTION_CATEGORIZATION '<...>' ]
//	  [ [ WITH ] TAG ( ... ) ] [ COPY GRANTS ]
//
// The CREATE / OR REPLACE tokens have already been consumed by parseCreateStmt;
// start is the Loc of the CREATE token, and cur is the SEMANTIC keyword.
func (p *Parser) parseCreateSemanticViewStmt(start ast.Loc, orReplace, orAlter bool) (ast.Node, error) {
	p.advance() // consume SEMANTIC
	if _, err := p.expect(kwVIEW); err != nil {
		return nil, err
	}

	stmt := &ast.CreateSemanticViewStmt{
		OrReplace: orReplace,
		OrAlter:   orAlter,
		Loc:       ast.Loc{Start: start.Start},
	}

	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	// Body clauses, in one order-tolerant loop: the parenthesized definition-list
	// sections (TABLES first per the docs, then RELATIONSHIPS / FACTS / DIMENSIONS
	// / METRICS / AI_VERIFIED_QUERIES), the scalar options (COMMENT /
	// AI_SQL_GENERATION / AI_QUESTION_CATEGORIZATION), the [WITH] TAG clause, and
	// COPY GRANTS. The docs fix a section order and place AI_VERIFIED_QUERIES after
	// the scalar AI_* options, so a single loop that accepts any of them in any
	// order (mirrors STAGE's order-tolerant tail) parses every documented ordering;
	// the semantic layer enforces the canonical order.
	for {
		if p.startsSemanticViewSection() {
			section, err := p.parseSemanticViewSection()
			if err != nil {
				return nil, err
			}
			stmt.Sections = append(stmt.Sections, section)
			continue
		}
		if p.startsWithTags() {
			tags, err := p.parseWithTags()
			if err != nil {
				return nil, err
			}
			stmt.Tags = append(stmt.Tags, tags...)
			continue
		}
		if p.startsCopyGrants() {
			p.advance() // consume COPY
			p.advance() // consume GRANTS
			stmt.CopyGrants = true
			continue
		}
		if p.startsSemanticViewOption() {
			opt, err := p.parseSemanticViewOption()
			if err != nil {
				return nil, err
			}
			stmt.Options = append(stmt.Options, opt)
			continue
		}
		break
	}
	if len(stmt.Sections) == 0 {
		// A SEMANTIC VIEW with no section is invalid (the docs require at least the
		// TABLES section). Rejecting here also prevents a bare section keyword such
		// as TABLES from being silently absorbed as the view name.
		return nil, p.syntaxErrorAtCur()
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// startsSemanticViewSection reports whether the current token begins a SEMANTIC
// VIEW section (TABLES / RELATIONSHIPS / FACTS / DIMENSIONS / METRICS /
// AI_VERIFIED_QUERIES). AI_VERIFIED_QUERIES is not a reserved keyword, so it
// lexes as an identifier and is matched by text.
func (p *Parser) startsSemanticViewSection() bool {
	switch {
	case p.curIs(kwTABLES), p.curIs(kwRELATIONSHIPS), p.curIs(kwFACTS), p.curIs(kwDIMENSIONS), p.curIs(kwMETRICS):
		return true
	}
	return p.curIsWord("AI_VERIFIED_QUERIES")
}

// parseSemanticViewSection parses one `<KEYWORD> ( <body> )` section, capturing
// the body verbatim as a balanced raw group (the parentheses are not included in
// Body). cur is the section keyword.
func (p *Parser) parseSemanticViewSection() (*ast.SemanticViewSection, error) {
	kwTok := p.advance() // consume the section keyword
	section := &ast.SemanticViewSection{
		Keyword: strings.ToUpper(kwTok.Str),
		Loc:     ast.Loc{Start: kwTok.Loc.Start},
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	// Capture the inner body verbatim up to the matching ')'.
	bodyStart := p.cur.Loc.Start
	section.Body = p.captureBalancedRaw(bodyStart)
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	section.Loc.End = p.prev.Loc.End
	return section, nil
}

// startsSemanticViewOption reports whether the current token can begin a trailing
// scalar option (COMMENT / AI_SQL_GENERATION / AI_QUESTION_CATEGORIZATION). It is
// the COPY option predicate minus the structural keywords that anchor a trailing
// clause: WITH / TAG ([WITH] TAG) and COPY (COPY GRANTS).
func (p *Parser) startsSemanticViewOption() bool {
	switch {
	case p.curIs(kwWITH), p.curIs(kwTAG), p.curIs(kwCOPY):
		return false
	}
	return p.startsCopyOption()
}

// parseSemanticViewOption parses one trailing scalar option. COMMENT uses the
// `KEY = value` shape; AI_SQL_GENERATION / AI_QUESTION_CATEGORIZATION use a bare
// `KEY '<string>'` shape (no '='), captured here as a CopyOption whose Lit holds
// the string. A `KEY = value` option falls through to the shared parseCopyOption.
func (p *Parser) parseSemanticViewOption() (*ast.CopyOption, error) {
	// AI_SQL_GENERATION / AI_QUESTION_CATEGORIZATION '<string>' — the value
	// follows the keyword directly with no '='. A string literal immediately after
	// the option name (with no intervening '=') marks this bare form; COMMENT = '…'
	// instead has '=' as the next token and so falls through to parseCopyOption.
	if p.nextIs(tokString) {
		nameTok := p.advance() // consume the option name
		valTok := p.advance()  // consume the string literal
		return &ast.CopyOption{
			Name: strings.ToUpper(nameTok.Str),
			Lit:  &ast.Literal{Kind: ast.LitString, Value: valTok.Str, Loc: valTok.Loc},
			Loc:  ast.Loc{Start: nameTok.Loc.Start, End: valTok.Loc.End},
		}, nil
	}
	return p.parseCopyOption()
}

// ---------------------------------------------------------------------------
// ALTER SEMANTIC VIEW
// ---------------------------------------------------------------------------

// parseAlterSemanticViewStmt parses ALTER SEMANTIC VIEW [ IF EXISTS ] <name>
// <action>. The ALTER keyword has already been consumed; cur is the SEMANTIC
// keyword.
//
//	RENAME TO <new_name>
//	SET COMMENT = '<string_literal>'
//	UNSET COMMENT
//	SET TAG <tag> = '<value>' [ , ... ]
//	UNSET TAG <tag> [ , ... ]
func (p *Parser) parseAlterSemanticViewStmt() (ast.Node, error) {
	startLoc := p.cur.Loc // SEMANTIC keyword anchors Loc.Start (ALTER convention)
	p.advance()           // consume SEMANTIC
	if _, err := p.expect(kwVIEW); err != nil {
		return nil, err
	}
	stmt := &ast.AlterSemanticViewStmt{Loc: ast.Loc{Start: startLoc.Start}}

	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}

	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	// { ADD | DROP | SUSPEND | RESUME | REFRESH } MATERIALIZATION
	// (semantic_view_materialization.go).
	if ok, err := p.parseAlterSemanticViewMaterialization(stmt); ok {
		if err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}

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
		stmt.Action = ast.AlterSemanticViewRename
		stmt.NewName = newName

	case p.curIs(kwSET):
		p.advance() // consume SET
		if p.curIs(kwTAG) {
			// SET TAG <tag> = '<value>' [ , ... ]
			tags, err := p.parseSetTags()
			if err != nil {
				return nil, err
			}
			stmt.Action = ast.AlterSemanticViewSetTag
			stmt.Tags = tags
		} else {
			// SET COMMENT = '<string>' — open-ended (only COMMENT is documented).
			var opts []*ast.CopyOption
			for p.startsCopyOption() {
				opt, err := p.parseCopyOption()
				if err != nil {
					return nil, err
				}
				opts = append(opts, opt)
			}
			if len(opts) == 0 {
				return nil, p.syntaxErrorAtCur()
			}
			stmt.Action = ast.AlterSemanticViewSet
			stmt.Options = opts
		}

	case p.curIs(kwUNSET):
		p.advance() // consume UNSET
		if p.curIs(kwTAG) {
			// UNSET TAG <tag> [ , ... ]
			names, err := p.parseUnsetTags()
			if err != nil {
				return nil, err
			}
			stmt.Action = ast.AlterSemanticViewUnsetTag
			stmt.UnsetTags = names
		} else {
			// UNSET COMMENT (and, permissively, any other property word).
			props, err := p.parseUnsetProperties()
			if err != nil {
				return nil, err
			}
			stmt.Action = ast.AlterSemanticViewUnset
			stmt.UnsetProps = props
		}

	default:
		return nil, p.syntaxErrorAtCur()
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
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
