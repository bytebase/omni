package parser

import (
	"strings"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// parseCreateSchemaStmt parses a CREATE SCHEMA statement.
//
// Ref: gram.y CreateSchemaStmt
//
//	CreateSchemaStmt:
//	    CREATE SCHEMA opt_single_name AUTHORIZATION RoleSpec OptSchemaEltList
//	    | CREATE SCHEMA ColId OptSchemaEltList
//	    | CREATE SCHEMA IF_P NOT EXISTS opt_single_name AUTHORIZATION RoleSpec OptSchemaEltList
//	    | CREATE SCHEMA IF_P NOT EXISTS ColId OptSchemaEltList
//
// The CREATE keyword has already been consumed. Current token is SCHEMA.
func (p *Parser) parseCreateSchemaStmt(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume SCHEMA

	stmt := &nodes.CreateSchemaStmt{}

	// Check for IF NOT EXISTS
	if p.cur.Type == IF_P {
		p.advance() // consume IF
		if _, err := p.expect(NOT); err != nil {
			return nil, err
		}
		if _, err := p.expect(EXISTS); err != nil {
			return nil, err
		}
		stmt.IfNotExists = true
	}

	if p.cur.Type == AUTHORIZATION {
		p.advance() // consume AUTHORIZATION
		rs, err := p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		stmt.Authrole = rs
		options, err := p.parseRedshiftSchemaQuota()
		if err != nil {
			return nil, err
		}
		stmt.Options = options
		elts, err := p.parseOptSchemaEltList()
		if err != nil {
			return nil, err
		}
		stmt.SchemaElts = elts
		stmt.Loc = nodes.Loc{Start: stmtLoc, End: p.prev.End}
		return stmt, nil
	}

	name, err := p.parseColId()
	if err != nil {
		return nil, err
	}
	stmt.Schemaname = name

	if p.cur.Type == AUTHORIZATION {
		p.advance() // consume AUTHORIZATION
		rs, err := p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		stmt.Authrole = rs
	}

	options, err := p.parseRedshiftSchemaQuota()
	if err != nil {
		return nil, err
	}
	stmt.Options = options

	elts, err := p.parseOptSchemaEltList()
	if err != nil {
		return nil, err
	}
	stmt.SchemaElts = elts
	stmt.Loc = nodes.Loc{Start: stmtLoc, End: p.prev.End}
	return stmt, nil
}

// parseRedshiftSchemaQuota parses Redshift's optional schema storage quota:
// QUOTA { quota [MB | GB | TB] | UNLIMITED }.
func (p *Parser) parseRedshiftSchemaQuota() (*nodes.List, error) {
	if !p.redshiftWordEqual("quota") {
		return nil, nil
	}
	p.advance()

	quota, err := p.parseRedshiftSchemaQuotaValue()
	if err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{makeDefElem("quota", &nodes.String{Str: quota})}}, nil
}

func (p *Parser) parseRedshiftSchemaQuotaValue() (string, error) {
	if p.redshiftWordEqual("unlimited") {
		value := strings.ToUpper(p.advance().Str)
		return value, nil
	}

	if p.cur.Type != ICONST && p.cur.Type != FCONST {
		return "", p.syntaxErrorAtCur()
	}
	value := p.advance().Str
	if p.isColLabel() {
		unit := strings.ToUpper(p.cur.Str)
		switch unit {
		case "MB", "GB", "TB":
			p.advance()
			value += " " + unit
		}
	}
	return value, nil
}

// parseOptSchemaEltList parses an optional list of schema elements.
func (p *Parser) parseOptSchemaEltList() (*nodes.List, error) {
	var items []nodes.Node
	for {
		elt, err := p.parseSchemaStmt()
		if err != nil {
			return nil, err
		}
		if elt == nil {
			break
		}
		items = append(items, elt)
	}
	if len(items) == 0 {
		return nil, nil
	}
	return &nodes.List{Items: items}, nil
}

// parseSchemaStmt parses a schema_stmt (a statement allowed inside CREATE SCHEMA).
//
// Ref: gram.y schema_stmt:
//
//	CreateStmt | GrantStmt | ViewStmt
//
// CreateStmt and ViewStmt accept OptTemp before their lead keyword (TABLE /
// VIEW), and ViewStmt accepts CREATE OR REPLACE.
//
// PG's schema_element list is whitespace-separated — each element is a complete
// sub-statement and the list terminates when the next token is not a valid
// schema_stmt lead keyword. Returns (nil, nil) to signal end-of-list.
func (p *Parser) parseSchemaStmt() (nodes.Node, error) {
	switch p.cur.Type {
	case CREATE:
		next := p.peekNext()
		switch next.Type {
		case TABLE:
			return p.parseCreateOrCTAS()
		case VIEW:
			loc := p.pos()
			p.advance() // consume CREATE
			stmt, err := p.parseViewStmt(false)
			if stmt != nil {
				stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
			}
			return stmt, err
		case RECURSIVE:
			// CREATE RECURSIVE VIEW ... (permanent persistence)
			loc := p.pos()
			p.advance() // consume CREATE
			stmt, err := p.parseViewStmt(false)
			if stmt != nil {
				stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
			}
			return stmt, err
		case TEMP, TEMPORARY, LOCAL, GLOBAL:
			// OptTemp variants: applies to CreateStmt (TABLE) and
			// ViewStmt (VIEW / RECURSIVE VIEW).
			return p.parseSchemaStmtCreateOptTemp(false)
		case OR:
			loc := p.pos()
			p.advance() // consume CREATE
			p.advance() // consume OR
			if _, err := p.expect(REPLACE); err != nil {
				return nil, err
			}
			// CREATE OR REPLACE inside a schema_element covers ViewStmt and
			// CreateTrigStmt (the two schema_stmts that allow OR REPLACE).
			switch p.cur.Type {
			case TEMP, TEMPORARY, LOCAL, GLOBAL:
				// CREATE OR REPLACE OptTemp [RECURSIVE] VIEW ...
				stmt, err := p.parseViewStmtWithOptTemp(true)
				if stmt != nil {
					stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
				}
				return stmt, err
			default:
				// CREATE OR REPLACE [RECURSIVE] VIEW ...
				stmt, err := p.parseViewStmt(true)
				if stmt != nil {
					stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
				}
				return stmt, err
			}
		// exhaustive: gram.y:1598 schema_stmt CREATE sub-kind. Only a
		// schema_stmt can follow CREATE SCHEMA's name, so a CREATE there
		// starts one and the error is at the token after it.
		default:
			return nil, p.syntaxErrorAtTok(next)
		}
	case GRANT:
		p.advance() // consume GRANT
		return p.parseGrantStmt()
	// optional-probe: schema_element loop terminator — parseOptSchemaEltList breaks on nil
	default:
		return nil, nil
	}
}

// parseSchemaStmtCreateOptTemp handles the CREATE OptTemp ... arm of a
// schema_stmt: CreateStmt (TABLE) and ViewStmt ([RECURSIVE] VIEW). The CREATE token has NOT been consumed yet and the
// peek at the next token has already matched an OptTemp lead keyword.
//
// If orReplaceConsumed is true the caller has already consumed CREATE OR
// REPLACE — but that path is unreachable here because OR sits in the parent
// OR arm; this flag is kept for symmetry with parseViewStmtWithOptTemp.
func (p *Parser) parseSchemaStmtCreateOptTemp(orReplaceConsumed bool) (nodes.Node, error) {
	loc := p.pos()
	if !orReplaceConsumed {
		p.advance() // consume CREATE
	}
	relpersistence, err := p.parseOptTemp()
	if err != nil {
		return nil, err
	}

	switch p.cur.Type {
	case VIEW, RECURSIVE:
		stmt, err := p.parseViewStmt(false)
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			stmt.View.Relpersistence = relpersistence
			stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
		}
		return stmt, nil
	case TABLE:
		// CREATE OptTemp TABLE ... / CREATE OptTemp TABLE IF NOT EXISTS ...
		p.advance() // consume TABLE
		ifNotExists := false
		if p.cur.Type == IF_P {
			p.advance()
			if _, err := p.expect(NOT); err != nil {
				return nil, err
			}
			if _, err := p.expect(EXISTS); err != nil {
				return nil, err
			}
			ifNotExists = true
		}
		nameStart := p.pos()
		names, err := p.parseQualifiedName()
		if err != nil {
			return nil, err
		}
		nameLoc := nodes.Loc{Start: nameStart, End: p.prev.End}
		if p.cur.Type == '(' {
			node, err := p.parseCreateTableOrCTASAfterParen(names, nameLoc, relpersistence, ifNotExists)
			if err != nil {
				return node, err
			}
			if node != nil {
				switch n := node.(type) {
				case *nodes.CreateStmt:
					n.Loc = nodes.Loc{Start: loc, End: p.prev.End}
				case *nodes.CreateTableAsStmt:
					n.Loc = nodes.Loc{Start: loc, End: p.prev.End}
				}
			}
			return node, nil
		}
		if p.cur.Type == AS || p.cur.Type == USING {
			stmt, err := p.finishCTAS(names, nameLoc, nil, relpersistence, ifNotExists)
			if stmt != nil {
				stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
			}
			return stmt, err
		}
		stmt, err := p.finishCreateStmt(names, nameLoc, relpersistence, ifNotExists)
		if stmt != nil {
			stmt.Loc = nodes.Loc{Start: loc, End: p.prev.End}
		}
		return stmt, err
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// parseViewStmtWithOptTemp handles CREATE OR REPLACE OptTemp [RECURSIVE] VIEW
// inside a schema_element. CREATE and OR REPLACE have already been consumed
// by the caller; the current token is the OptTemp lead keyword.
func (p *Parser) parseViewStmtWithOptTemp(replace bool) (*nodes.ViewStmt, error) {
	relpersistence, err := p.parseOptTemp()
	if err != nil {
		return nil, err
	}
	stmt, err := p.parseViewStmt(replace)
	if err != nil {
		return nil, err
	}
	if stmt != nil {
		stmt.View.Relpersistence = relpersistence
	}
	return stmt, nil
}

// parseCommentStmt parses a COMMENT ON statement.
// COMMENT has already been consumed. Current token is ON.
func (p *Parser) parseCommentStmt() (nodes.Node, error) {
	if _, err := p.expect(ON); err != nil {
		return nil, err
	}

	stmt := &nodes.CommentStmt{}

	if p.collectMode() {
		p.cachedCollect("parseCommentStmt", func() {
			for _, t := range []int{COLUMN, TABLE, SCHEMA, FUNCTION, PROCEDURE, VIEW, MATERIALIZED, DOMAIN_P} {
				p.addTokenCandidate(t)
			}
		})
		return nil, nil
	}

	switch p.cur.Type {
	case COLUMN:
		p.advance()
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("qualified_name")
			return nil, nil
		}
		stmt.Objtype = nodes.OBJECT_COLUMN
		name, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		stmt.Object = name
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	case DOMAIN_P:
		p.advance()
		stmt.Objtype = nodes.OBJECT_DOMAIN
		name, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		stmt.Object = name
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	case CONSTRAINT:
		p.advance()
		constraintName, err := p.parseName()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(ON); err != nil {
			return nil, err
		}
		// DOMAIN is unreserved: with no name after it, it is the table's name.
		if p.cur.Type == DOMAIN_P && p.keywordLeads(isColIdToken) {
			p.advance()
			stmt.Objtype = nodes.OBJECT_DOMCONSTRAINT
			anyName, err := p.parseAnyName()
			if err != nil {
				return nil, err
			}
			stmt.Object = &nodes.List{Items: []nodes.Node{makeTypeNameFromNameList(anyName), &nodes.String{Str: constraintName}}}
			if _, err := p.expect(IS); err != nil {
				return nil, err
			}
			text, err := p.parseCommentText()
			if err != nil {
				return nil, err
			}
			stmt.Comment = text
			return stmt, nil
		}
		stmt.Objtype = nodes.OBJECT_TABCONSTRAINT
		anyName, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		stmt.Object = appendNodeToList(anyName, &nodes.String{Str: constraintName})
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	case CAST:
		p.advance()
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		srcType, err := p.parseTypename()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(AS); err != nil {
			return nil, err
		}
		dstType, err := p.parseTypename()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		stmt.Objtype = nodes.OBJECT_CAST
		stmt.Object = &nodes.List{Items: []nodes.Node{srcType, dstType}}
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	case OPERATOR:
		p.advance()
		if p.cur.Type == CLASS {
			p.advance()
			stmt.Objtype = nodes.OBJECT_OPCLASS
			name, err := p.parseAnyName()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(USING); err != nil {
				return nil, err
			}
			accessMethod, err := p.parseName()
			if err != nil {
				return nil, err
			}
			stmt.Object = prependNodeToList(&nodes.String{Str: accessMethod}, name)
			if _, err := p.expect(IS); err != nil {
				return nil, err
			}
			text, err := p.parseCommentText()
			if err != nil {
				return nil, err
			}
			stmt.Comment = text
			return stmt, nil
		}
		stmt.Objtype = nodes.OBJECT_OPERATOR
		obj, err := p.parseOperatorWithArgtypes()
		if err != nil {
			return nil, err
		}
		stmt.Object = obj
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	case AGGREGATE:
		p.advance()
		stmt.Objtype = nodes.OBJECT_AGGREGATE
		obj, err := p.parseAggregateWithArgtypesLocal()
		if err != nil {
			return nil, err
		}
		stmt.Object = obj
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	case FUNCTION:
		p.advance()
		stmt.Objtype = nodes.OBJECT_FUNCTION
		obj, err := p.parseFunctionWithArgtypes()
		if err != nil {
			return nil, err
		}
		stmt.Object = obj
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	case PROCEDURE:
		p.advance()
		stmt.Objtype = nodes.OBJECT_PROCEDURE
		obj, err := p.parseFunctionWithArgtypes()
		if err != nil {
			return nil, err
		}
		stmt.Object = obj
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	case MATERIALIZED:
		p.advance()
		if _, err := p.expect(VIEW); err != nil {
			return nil, err
		}
		stmt.Objtype = nodes.OBJECT_MATVIEW
		name, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		stmt.Object = name
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil

	default:
		if p.cur.Type == RULE {
			p.advance()
			stmt.Objtype = nodes.OBJECT_RULE
			objName, err := p.parseName()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(ON); err != nil {
				return nil, err
			}
			anyName, err := p.parseAnyName()
			if err != nil {
				return nil, err
			}
			stmt.Object = appendNodeToList(anyName, &nodes.String{Str: objName})
			if _, err := p.expect(IS); err != nil {
				return nil, err
			}
			text, err := p.parseCommentText()
			if err != nil {
				return nil, err
			}
			stmt.Comment = text
			return stmt, nil
		}

		// Try object_type_name: SCHEMA | DATABASE | ROLE
		if objType, ok := p.tryParseObjectTypeName(); ok {
			stmt.Objtype = nodes.ObjectType(objType)
			name, err := p.parseName()
			if err != nil {
				return nil, err
			}
			stmt.Object = &nodes.String{Str: name}
			if _, err := p.expect(IS); err != nil {
				return nil, err
			}
			text, err := p.parseCommentText()
			if err != nil {
				return nil, err
			}
			stmt.Comment = text
			return stmt, nil
		}

		// Remaining object_type_any_name
		objtype, err := p.parseObjectTypeAnyName()
		if err != nil {
			return nil, err
		}
		stmt.Objtype = objtype
		name, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		stmt.Object = name
		if _, err := p.expect(IS); err != nil {
			return nil, err
		}
		text, err := p.parseCommentText()
		if err != nil {
			return nil, err
		}
		stmt.Comment = text
		return stmt, nil
	}
}

// parseCommentText parses comment_text: Sconst | NULL_P.
func (p *Parser) parseCommentText() (string, error) {
	switch p.cur.Type {
	case NULL_P:
		p.advance()
		return "", nil
	case SCONST:
		return p.advance().Str, nil
	}
	return "", p.syntaxErrorAtCur()
}

// tryParseObjectTypeName tries to parse object_type_name.
func (p *Parser) tryParseObjectTypeName() (int64, bool) {
	switch p.cur.Type {
	case SCHEMA:
		p.advance()
		return int64(nodes.OBJECT_SCHEMA), true
	case DATABASE:
		p.advance()
		return int64(nodes.OBJECT_DATABASE), true
	case ROLE:
		p.advance()
		return int64(nodes.OBJECT_ROLE), true
	}
	return 0, false
}

// prependNodeToList prepends a node to a List.
func prependNodeToList(n nodes.Node, list *nodes.List) *nodes.List {
	if list == nil {
		return &nodes.List{Items: []nodes.Node{n}}
	}
	items := make([]nodes.Node, 0, len(list.Items)+1)
	items = append(items, n)
	items = append(items, list.Items...)
	return &nodes.List{Items: items}
}

// appendNodeToList appends a node to a List.
func appendNodeToList(list *nodes.List, n nodes.Node) *nodes.List {
	if list == nil {
		return &nodes.List{Items: []nodes.Node{n}}
	}
	list.Items = append(list.Items, n)
	return list
}
