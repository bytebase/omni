package parser

import (
	nodes "github.com/bytebase/omni/redshift/ast"
)

// parseDropStmt parses a DROP statement. The DROP keyword has already been consumed by parseStmt.
//
//	DropStmt:
//	    DROP object_type_any_name IF_P EXISTS any_name_list opt_drop_behavior
//	    | DROP object_type_any_name any_name_list opt_drop_behavior
//	    | DROP DOMAIN_P [IF EXISTS] any_name_list opt_drop_behavior
//	    | DROP SCHEMA [IF EXISTS] name_list opt_drop_behavior
//	    | DROP FUNCTION|PROCEDURE|AGGREGATE [IF EXISTS] any_name_list opt_drop_behavior
//	    | DROP RULE [IF EXISTS] name ON any_name opt_drop_behavior
//	    | DROP LANGUAGE [IF EXISTS] name opt_drop_behavior
func (p *Parser) parseDropStmt(stmtLoc int) (nodes.Node, error) {
	result, err := p.parseDropStmtInner()
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	if n, ok := result.(*nodes.DropStmt); ok {
		n.Loc = nodes.Loc{Start: stmtLoc, End: p.prev.End}
	}
	return result, nil
}

func (p *Parser) parseDropStmtInner() (nodes.Node, error) {
	if p.isRedshiftTemplateLead(p.cur) {
		return p.parseRedshiftDropTemplateStmt(p.stmtStart)
	}
	if objectType := p.redshiftDropObjectType(); objectType != "" {
		return p.parseRedshiftObjectStmt("drop", objectType, p.stmtStart)
	}
	switch p.cur.Type {
	case TABLE, VIEW, CONVERSION_P:
		return p.parseDropObjectTypeAnyName()
	case MATERIALIZED:
		// MATERIALIZED VIEW
		return p.parseDropObjectTypeAnyName()
	case DOMAIN_P:
		return p.parseDropDomain()
	case SCHEMA:
		return p.parseDropSchema()
	case FUNCTION:
		return p.parseDropFuncStmt(nodes.OBJECT_FUNCTION)
	case PROCEDURE:
		return p.parseDropFuncStmt(nodes.OBJECT_PROCEDURE)
	case AGGREGATE:
		return p.parseDropAggrStmt()
	case RULE:
		return p.parseDropRule()
	case LANGUAGE:
		return p.parseDropLanguage()
	case DATABASE:
		return p.parseDropdbStmt(p.stmtStart)
	case ROLE, GROUP_P:
		return p.parseDropRoleStmt()
	case USER:
		return p.parseDropRoleStmt()
	case CAST:
		return p.parseDropCastStmt()
	case OPERATOR:
		return p.parseDropOperatorOrClass()
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// parseDropObjectTypeAnyName parses DROP of object_type_any_name objects.
//
//	object_type_any_name:
//	    TABLE | VIEW | MATERIALIZED VIEW | CONVERSION_P
func (p *Parser) parseDropObjectTypeAnyName() (nodes.Node, error) {
	objType, err := p.parseObjectTypeAnyName()
	if err != nil {
		return nil, err
	}

	missingOk := p.parseOptIfExists()

	objects, err := p.parseAnyNameList()
	if err != nil {
		return nil, err
	}

	behavior := p.parseOptDropBehavior()

	return &nodes.DropStmt{
		Objects:    objects,
		RemoveType: int(objType),
		Behavior:   behavior,
		Missing_ok: missingOk,
	}, nil
}

// parseObjectTypeAnyName parses the object_type_any_name rule and returns the ObjectType.
// It consumes the relevant tokens.
//
//	object_type_any_name:
//	    TABLE | VIEW | MATERIALIZED VIEW | CONVERSION_P
func (p *Parser) parseObjectTypeAnyName() (nodes.ObjectType, error) {
	expectAfter := func(tok int, t nodes.ObjectType) (nodes.ObjectType, error) {
		p.advance()
		if _, err := p.expect(tok); err != nil {
			return 0, err
		}
		return t, nil
	}
	switch p.cur.Type {
	case TABLE:
		p.advance()
		return nodes.OBJECT_TABLE, nil
	case VIEW:
		p.advance()
		return nodes.OBJECT_VIEW, nil
	case MATERIALIZED:
		return expectAfter(VIEW, nodes.OBJECT_MATVIEW)
	case CONVERSION_P:
		p.advance()
		return nodes.OBJECT_CONVERSION, nil
	}
	return 0, p.syntaxErrorAtCur()
}

// parseDropDomain parses DROP DOMAIN statements.
//
//	DROP DOMAIN_P [IF EXISTS] any_name_list opt_drop_behavior
func (p *Parser) parseDropDomain() (nodes.Node, error) {
	p.advance() // consume DOMAIN

	missingOk := p.parseOptIfExists()

	objects, err := p.parseDropTypeNameList()
	if err != nil {
		return nil, err
	}

	behavior := p.parseOptDropBehavior()

	return &nodes.DropStmt{
		Objects:    objects,
		RemoveType: int(nodes.OBJECT_DOMAIN),
		Behavior:   behavior,
		Missing_ok: missingOk,
	}, nil
}

// parseDropTypeNameList parses the types of DROP DOMAIN.
//
//	type_name_list: Typename | type_name_list ',' Typename
//
// gram.y (DropStmt) takes any Typename. A plain name is given as its list
// of strings, as any_name gives it; one with modifiers, array bounds or
// SETOF stays a TypeName.
func (p *Parser) parseDropTypeNameList() (*nodes.List, error) {
	var items []nodes.Node
	for {
		start := p.pos()
		tn, err := p.parseTypename()
		if err != nil {
			return nil, err
		}
		if tn.Typmods == nil && tn.ArrayBounds == nil && !tn.Setof && !tn.PctType {
			items = append(items, tn.Names)
		} else {
			tn.Loc = nodes.Loc{Start: start, End: p.prev.End}
			items = append(items, tn)
		}
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}
	return &nodes.List{Items: items}, nil
}

// parseDropSchema parses DROP SCHEMA, whose names are simple, not qualified.
//
//	DROP SCHEMA [IF EXISTS] name_list [DROP EXTERNAL DATABASE] opt_drop_behavior
func (p *Parser) parseDropSchema() (nodes.Node, error) {
	p.advance() // consume SCHEMA

	missingOk := p.parseOptIfExists()

	nameList, err := p.parseNameList()
	if err != nil {
		return nil, err
	}

	options, err := p.parseRedshiftDropSchemaOptions()
	if err != nil {
		return nil, err
	}

	behavior := p.parseOptDropBehavior()

	return &nodes.DropStmt{
		Objects:    makeNameListAsAnyNameList(nameList),
		RemoveType: int(nodes.OBJECT_SCHEMA),
		Behavior:   behavior,
		Missing_ok: missingOk,
		Options:    options,
	}, nil
}

func (p *Parser) parseRedshiftDropSchemaOptions() (*nodes.List, error) {
	if p.cur.Type != DROP {
		return nil, nil
	}
	p.advance() // consume DROP
	if _, err := p.expect(EXTERNAL); err != nil {
		return nil, err
	}
	if _, err := p.expect(DATABASE); err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{
		makeDefElem("drop_external_database", &nodes.Boolean{Boolval: true}),
	}}, nil
}

// parseDropRule parses DROP RULE name ON any_name.
//
//	DROP RULE [IF EXISTS] name ON any_name opt_drop_behavior
func (p *Parser) parseDropRule() (nodes.Node, error) {
	p.advance() // consume RULE

	missingOk := p.parseOptIfExists()

	// parse name (the rule name)
	objName, err := p.parseName()
	if err != nil {
		return nil, err
	}

	// ON
	if _, err := p.expect(ON); err != nil {
		return nil, err
	}

	// any_name (the table name, possibly schema-qualified)
	anyName, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}

	behavior := p.parseOptDropBehavior()

	// Build the combined list: [schema?, table, trigger/policy/rule name].
	// The catalog expects Objects to contain sublists where the last element
	// is the object name and the preceding elements identify the relation.
	combined := append(anyName.Items, &nodes.String{Str: objName})

	return &nodes.DropStmt{
		Objects:    &nodes.List{Items: []nodes.Node{&nodes.List{Items: combined}}},
		RemoveType: int(nodes.OBJECT_RULE),
		Behavior:   behavior,
		Missing_ok: missingOk,
	}, nil
}

// parseDropLanguage parses DROP LANGUAGE statements.
//
//	DROP LANGUAGE [IF EXISTS] name opt_drop_behavior
func (p *Parser) parseDropLanguage() (nodes.Node, error) {
	p.advance() // consume LANGUAGE

	missingOk := p.parseOptIfExists()

	name, err := p.parseName()
	if err != nil {
		return nil, err
	}

	behavior := p.parseOptDropBehavior()

	nameList := &nodes.List{Items: []nodes.Node{&nodes.String{Str: name}}}
	return &nodes.DropStmt{
		Objects:    makeNameListAsAnyNameList(nameList),
		RemoveType: int(nodes.OBJECT_LANGUAGE),
		Behavior:   behavior,
		Missing_ok: missingOk,
	}, nil
}

// parseIfExistsBeforeKeyword parses opt_if_exists where what follows it
// cannot start with a name (DROP CAST's '(', DROP TRANSFORM's FOR), so IF
// is not a name there and EXISTS must follow it.
//
//	opt_if_exists:
//	    IF_P EXISTS
//	    | /* EMPTY */
func (p *Parser) parseIfExistsBeforeKeyword() (bool, error) {
	if p.cur.Type != IF_P {
		return false, nil
	}
	p.advance() // consume IF
	if _, err := p.expect(EXISTS); err != nil {
		return false, err
	}
	return true, nil
}

// parseOptIfExists parses the optional IF EXISTS clause.
//
//	opt_if_exists:
//	    IF_P EXISTS
//	    | /* EMPTY */
func (p *Parser) parseOptIfExists() bool {
	if p.cur.Type == IF_P {
		next := p.peekNext()
		if next.Type == EXISTS {
			p.advance() // consume IF
			p.advance() // consume EXISTS
			return true
		}
	}
	return false
}

// makeNameListAsAnyNameList wraps each name in a name_list as a single-element
// any_name (a *List wrapping a *String), matching the yacc helper
// makeNameListAsAnyNameList.
func makeNameListAsAnyNameList(nameList *nodes.List) *nodes.List {
	if nameList == nil {
		return nil
	}
	result := &nodes.List{}
	for _, item := range nameList.Items {
		// Each item is a *String; wrap it in a *List (as a single-element any_name)
		result.Items = append(result.Items, &nodes.List{Items: []nodes.Node{item}})
	}
	return result
}

// parseTruncateStmt parses a TRUNCATE statement. The TRUNCATE keyword has already been consumed by parseStmt.
//
//	TruncateStmt:
//	    TRUNCATE opt_table relation_expr_list opt_restart_seqs opt_drop_behavior
func (p *Parser) parseTruncateStmt() (nodes.Node, error) {
	loc := p.prev.Loc // TRUNCATE was already consumed

	// opt_table
	if p.cur.Type == TABLE {
		p.advance()
	}

	// relation_expr_list
	relations, err := p.parseRelationExprList()
	if err != nil {
		return nil, err
	}

	// opt_restart_seqs
	restartSeqs, err := p.parseOptRestartSeqs()
	if err != nil {
		return nil, err
	}

	// opt_drop_behavior
	behavior := p.parseOptDropBehavior()

	return &nodes.TruncateStmt{
		Relations:   relations,
		RestartSeqs: restartSeqs,
		Behavior:    nodes.DropBehavior(behavior),
		Loc:         nodes.Loc{Start: loc, End: p.prev.End},
	}, nil
}

// parseRelationExprList parses a comma-separated list of relation_expr.
//
//	relation_expr_list:
//	    relation_expr
//	    | relation_expr_list ',' relation_expr
//
// Every element is a relation, so a comma with no relation after it is a
// syntax error at the token after the comma.
func (p *Parser) parseRelationExprList() (*nodes.List, error) {
	rel, err := p.parseRelationExpr()
	if err != nil {
		return nil, err
	}
	if rel == nil {
		return nil, nil
	}
	result := &nodes.List{Items: []nodes.Node{rel}}

	for p.cur.Type == ',' {
		p.advance()
		rel, err = p.parseRelationExpr()
		if err != nil {
			return nil, err
		}
		if rel == nil {
			if p.collectMode() {
				break
			}
			return nil, p.syntaxErrorAtCur()
		}
		result.Items = append(result.Items, rel)
	}

	return result, nil
}

// parseOptRestartSeqs parses the optional RESTART IDENTITY / CONTINUE IDENTITY clause.
//
//	opt_restart_seqs:
//	    CONTINUE_P IDENTITY_P  -> false
//	    | RESTART IDENTITY_P   -> true
//	    | /* EMPTY */          -> false
func (p *Parser) parseOptRestartSeqs() (bool, error) {
	if p.cur.Type != RESTART && p.cur.Type != CONTINUE_P {
		return false, nil
	}
	restart := p.cur.Type == RESTART
	p.advance()
	if _, err := p.expect(IDENTITY_P); err != nil {
		return false, err
	}
	return restart, nil
}

// parseDropOperatorOrClass parses DROP OPERATOR and DROP OPERATOR CLASS.
// Current token is OPERATOR (DROP already consumed).
func (p *Parser) parseDropOperatorOrClass() (nodes.Node, error) {
	p.advance() // consume OPERATOR

	if p.cur.Type != CLASS {
		return p.parseDropOperator()
	}
	p.advance() // consume CLASS

	missingOk := false
	if p.cur.Type == IF_P {
		p.advance() // IF
		if _, err := p.expect(EXISTS); err != nil {
			return nil, err
		}
		missingOk = true
	}

	names, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(USING); err != nil {
		return nil, err
	}
	amName, err := p.parseName()
	if err != nil {
		return nil, err
	}
	behavior := p.parseOptDropBehavior()

	// Prepend access method name to the object list (matches yacc grammar)
	items := []nodes.Node{&nodes.String{Str: amName}}
	if names != nil {
		items = append(items, names.Items...)
	}

	return &nodes.DropStmt{
		Objects:    &nodes.List{Items: []nodes.Node{&nodes.List{Items: items}}},
		RemoveType: int(nodes.OBJECT_OPCLASS),
		Behavior:   int(behavior),
		Missing_ok: missingOk,
	}, nil
}

// parseDropOperator parses DROP OPERATOR (RemoveOperStmt).
// Current token is the first token after OPERATOR (DROP OPERATOR already consumed).
//
// Ref: https://www.postgresql.org/docs/17/sql-dropoperator.html
//
//	DROP OPERATOR [ IF EXISTS ] operator_with_argtypes_list [ CASCADE | RESTRICT ]
//	DROP OPERATOR IF EXISTS operator_with_argtypes_list [ CASCADE | RESTRICT ]
func (p *Parser) parseDropOperator() (nodes.Node, error) {
	missingOk := false
	if p.cur.Type == IF_P {
		p.advance()
		if _, err := p.expect(EXISTS); err != nil {
			return nil, err
		}
		missingOk = true
	}

	objects, err := p.parseOperatorWithArgtypesList()
	if err != nil {
		return nil, err
	}
	behavior := p.parseOptDropBehavior()

	return &nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_OPERATOR),
		Objects:    objects,
		Behavior:   int(behavior),
		Missing_ok: missingOk,
	}, nil
}

// parseOperatorWithArgtypesList parses a comma-separated list of operator_with_argtypes.
func (p *Parser) parseOperatorWithArgtypesList() (*nodes.List, error) {
	owa, err := p.parseOperatorWithArgtypes()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{owa}
	for p.cur.Type == ',' {
		p.advance()
		next, err := p.parseOperatorWithArgtypes()
		if err != nil {
			return nil, err
		}
		items = append(items, next)
	}
	return &nodes.List{Items: items}, nil
}

// parseOperatorWithArgtypes parses operator_with_argtypes: any_operator oper_argtypes.
//
// Returns an error if the operator name is missing (e.g. "DROP OPERATOR (int, int)"
// with no operator token before the argtypes paren) — PG rejects this as a
// syntax error, so omni must not silently accept it.
func (p *Parser) parseOperatorWithArgtypes() (*nodes.ObjectWithArgs, error) {
	opName, err := p.parseAnyOperator()
	if err != nil {
		return nil, err
	}
	args, err := p.parseOperArgtypes()
	if err != nil {
		return nil, err
	}
	return &nodes.ObjectWithArgs{Objname: opName, Objargs: args}, nil
}

// parseDropFuncStmt parses DROP FUNCTION/PROCEDURE/ROUTINE (RemoveFuncStmt).
// Current token is FUNCTION/PROCEDURE/ROUTINE.
//
//	DROP FUNCTION [IF EXISTS] function_with_argtypes_list [CASCADE|RESTRICT]
//	DROP PROCEDURE [IF EXISTS] function_with_argtypes_list [CASCADE|RESTRICT]
//	DROP ROUTINE [IF EXISTS] function_with_argtypes_list [CASCADE|RESTRICT]
func (p *Parser) parseDropFuncStmt(objType nodes.ObjectType) (nodes.Node, error) {
	p.advance() // consume FUNCTION/PROCEDURE/ROUTINE

	missingOk := p.parseOptIfExists()

	objects, err := p.parseFunctionWithArgtypesList()
	if err != nil {
		return nil, err
	}
	behavior := p.parseOptDropBehavior()

	return &nodes.DropStmt{
		RemoveType: int(objType),
		Objects:    objects,
		Behavior:   int(behavior),
		Missing_ok: missingOk,
	}, nil
}

// parseFunctionWithArgtypesList parses a comma-separated list of function_with_argtypes.
//
// Propagates errors from parseFunctionWithArgtypes so that inputs like
// "DROP FUNCTION ()" (empty name before argtypes paren) reject with a syntax
// error rather than silently double-parsing.
func (p *Parser) parseFunctionWithArgtypesList() (*nodes.List, error) {
	fwa, err := p.parseFunctionWithArgtypes()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{fwa}
	for p.cur.Type == ',' {
		p.advance()
		f, err := p.parseFunctionWithArgtypes()
		if err != nil {
			return nil, err
		}
		items = append(items, f)
	}
	return &nodes.List{Items: items}, nil
}

// parseDropAggrStmt parses DROP AGGREGATE (RemoveAggrStmt).
// Current token is AGGREGATE.
//
//	DROP AGGREGATE [IF EXISTS] aggregate_with_argtypes_list [CASCADE|RESTRICT]
func (p *Parser) parseDropAggrStmt() (nodes.Node, error) {
	p.advance() // consume AGGREGATE

	missingOk := p.parseOptIfExists()

	objects, err := p.parseAggregateWithArgtypesList()
	if err != nil {
		return nil, err
	}
	behavior := p.parseOptDropBehavior()

	return &nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_AGGREGATE),
		Objects:    objects,
		Behavior:   int(behavior),
		Missing_ok: missingOk,
	}, nil
}

// parseAggregateWithArgtypesList parses a comma-separated list of aggregate_with_argtypes.
//
// Propagates errors from parseAggregateWithArgtypesLocal so that inputs like
// "DROP AGGREGATE ()" (empty name before aggr_args paren) reject with a
// syntax error rather than silently double-parsing.
func (p *Parser) parseAggregateWithArgtypesList() (*nodes.List, error) {
	agg, err := p.parseAggregateWithArgtypesLocal()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{agg}
	for p.cur.Type == ',' {
		p.advance()
		a, err := p.parseAggregateWithArgtypesLocal()
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return &nodes.List{Items: items}, nil
}
