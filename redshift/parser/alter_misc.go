package parser

import (
	nodes "github.com/bytebase/omni/redshift/ast"
)

// ---------------------------------------------------------------------------
// ALTER FUNCTION / PROCEDURE
// ---------------------------------------------------------------------------

// parseAlterFunctionStmt parses ALTER FUNCTION/PROCEDURE/ROUTINE ...
// ALTER has already been consumed. Current token is FUNCTION/PROCEDURE/ROUTINE.
func (p *Parser) parseAlterFunctionStmt() (nodes.Node, error) {
	loc := p.prev.Loc // start of ALTER
	var objtype nodes.ObjectType
	switch p.cur.Type {
	case FUNCTION:
		objtype = nodes.OBJECT_FUNCTION
	case PROCEDURE:
		objtype = nodes.OBJECT_PROCEDURE
	}
	p.advance() // consume FUNCTION/PROCEDURE/ROUTINE

	fwa, err := p.parseFunctionWithArgtypes()
	if err != nil {
		return nil, err
	}

	// Dispatch on the next token to determine which ALTER variant.
	switch p.cur.Type {
	case RENAME:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		newname, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.RenameStmt{
			RenameType: objtype,
			Object:     fwa,
			Newname:    newname,
		}, nil
	case OWNER:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		roleSpec, err := p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterOwnerStmt{
			ObjectType: objtype,
			Object:     fwa,
			Newowner:   roleSpec,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	case SET:
		next := p.peekNext()
		if next.Type == SCHEMA {
			p.advance() // consume SET
			p.advance() // consume SCHEMA
			newschema, err := p.parseName()
			if err != nil {
				return nil, err
			}
			return &nodes.AlterObjectSchemaStmt{
				ObjectType: objtype,
				Object:     fwa,
				Newschema:  newschema,
				Loc:        nodes.Loc{Start: loc, End: p.prev.End},
			}, nil
		}
		// Otherwise it's alterfunc_opt_list (e.g., SET search_path ...)
		actions, err := p.parseAlterfuncOptList()
		if err != nil {
			return nil, err
		}
		if actions == nil {
			return nil, p.syntaxErrorAtCur()
		}
		p.parseOptRestrict()
		return &nodes.AlterFunctionStmt{
			Objtype: objtype,
			Func:    fwa,
			Actions: actions,
			Loc:     nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	default:
		// alterfunc_opt_list opt_restrict (e.g., IMMUTABLE, STABLE, etc.)
		actions, err := p.parseAlterfuncOptList()
		if err != nil {
			return nil, err
		}
		if actions == nil {
			return nil, p.syntaxErrorAtCur()
		}
		p.parseOptRestrict()
		return &nodes.AlterFunctionStmt{
			Objtype: objtype,
			Func:    fwa,
			Actions: actions,
			Loc:     nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	}
}

// parseAlterfuncOptList parses alterfunc_opt_list: one or more common_func_opt_item.
func (p *Parser) parseAlterfuncOptList() (*nodes.List, error) {
	item, err := p.parseCommonFuncOptItem()
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, nil
	}
	items := []nodes.Node{item}
	for {
		item, err = p.parseCommonFuncOptItem()
		if err != nil {
			return nil, err
		}
		if item == nil {
			break
		}
		items = append(items, item)
	}
	return &nodes.List{Items: items}, nil
}

// parseOptRestrict consumes an optional RESTRICT keyword (ignored, for SQL compliance).
func (p *Parser) parseOptRestrict() {
	if p.cur.Type == RESTRICT {
		p.advance()
	}
}

// ---------------------------------------------------------------------------
// ALTER DOMAIN
// ---------------------------------------------------------------------------

// parseAlterDomainOwnerOrOther parses ALTER DOMAIN ...
// ALTER has already been consumed. Current token is DOMAIN_P.
func (p *Parser) parseAlterDomainOwnerOrOther() (nodes.Node, error) {
	loc := p.prev.Loc // start of ALTER
	p.advance()       // consume DOMAIN

	names, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}

	switch p.cur.Type {
	case SET:
		next := p.peekNext()
		if next.Type == SCHEMA {
			p.advance() // consume SET
			p.advance() // consume SCHEMA
			newschema, err := p.parseName()
			if err != nil {
				return nil, err
			}
			return &nodes.AlterObjectSchemaStmt{
				ObjectType: nodes.OBJECT_DOMAIN,
				Object:     names,
				Newschema:  newschema,
				Loc:        nodes.Loc{Start: loc, End: p.prev.End},
			}, nil
		}
		if next.Type == NOT {
			// SET NOT NULL
			p.advance() // consume SET
			p.advance() // consume NOT
			if _, err := p.expect(NULL_P); err != nil {
				return nil, err
			}
			return &nodes.AlterDomainStmt{
				Subtype: 'O',
				Typname: names,
				Loc:     nodes.Loc{Start: loc, End: p.prev.End},
			}, nil
		}
		if next.Type == DEFAULT {
			// SET DEFAULT a_expr
			p.advance() // consume SET
			p.advance() // consume DEFAULT
			expr, err := p.parseRequiredAExpr(0)
			if err != nil {
				return nil, err
			}
			return &nodes.AlterDomainStmt{
				Subtype: 'T',
				Typname: names,
				Def:     expr,
				Loc:     nodes.Loc{Start: loc, End: p.prev.End},
			}, nil
		}
		// SET leads only these, so the error is at the token after it.
		return nil, p.syntaxErrorAtTok(next)
	case DROP:
		p.advance() // consume DROP
		if p.cur.Type == NOT {
			// DROP NOT NULL
			p.advance()
			if _, err := p.expect(NULL_P); err != nil {
				return nil, err
			}
			return &nodes.AlterDomainStmt{
				Subtype: 'N',
				Typname: names,
				Loc:     nodes.Loc{Start: loc, End: p.prev.End},
			}, nil
		}
		if p.cur.Type == DEFAULT {
			// DROP DEFAULT
			p.advance()
			return &nodes.AlterDomainStmt{
				Subtype: 'T',
				Typname: names,
				Loc:     nodes.Loc{Start: loc, End: p.prev.End},
			}, nil
		}
		if p.cur.Type == CONSTRAINT {
			// DROP CONSTRAINT [IF EXISTS] name opt_drop_behavior
			p.advance()
			missingOk := false
			if p.cur.Type == IF_P {
				p.advance()
				if _, err := p.expect(EXISTS); err != nil {
					return nil, err
				}
				missingOk = true
			}
			cname, err := p.parseName()
			if err != nil {
				return nil, err
			}
			behavior := p.parseOptDropBehavior()
			return &nodes.AlterDomainStmt{
				Subtype:   'X',
				Typname:   names,
				Name:      cname,
				Behavior:  nodes.DropBehavior(behavior),
				MissingOk: missingOk,
				Loc:       nodes.Loc{Start: loc, End: p.prev.End},
			}, nil
		}
		return nil, p.syntaxErrorAtCur()
	case ADD_P:
		// ADD [CONSTRAINT name] CHECK (expr)
		p.advance() // consume ADD
		result, err := p.parseDomainConstraintForAlter(names)
		if err != nil {
			return nil, err
		}
		if result != nil {
			result.Loc = nodes.Loc{Start: loc, End: p.prev.End}
		}
		return result, nil
	case VALIDATE:
		p.advance() // consume VALIDATE
		if _, err := p.expect(CONSTRAINT); err != nil {
			return nil, err
		}
		cname, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterDomainStmt{
			Subtype: 'V',
			Typname: names,
			Name:    cname,
			Loc:     nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	case OWNER:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		roleSpec, err := p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterOwnerStmt{
			ObjectType: nodes.OBJECT_DOMAIN,
			Object:     names,
			Newowner:   roleSpec,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	case RENAME:
		p.advance()
		if p.cur.Type == CONSTRAINT {
			p.advance()
			subname, err := p.parseName()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(TO); err != nil {
				return nil, err
			}
			newname, err := p.parseName()
			if err != nil {
				return nil, err
			}
			return &nodes.RenameStmt{
				RenameType: nodes.OBJECT_DOMCONSTRAINT,
				Object:     names,
				Subname:    subname,
				Newname:    newname,
			}, nil
		}
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		newname, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.RenameStmt{
			RenameType: nodes.OBJECT_DOMAIN,
			Object:     names,
			Newname:    newname,
		}, nil
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// parseDomainConstraintForAlter parses DomainConstraint for ALTER DOMAIN ... ADD.
func (p *Parser) parseDomainConstraintForAlter(typname *nodes.List) (*nodes.AlterDomainStmt, error) {
	var conname string
	if p.cur.Type == CONSTRAINT {
		p.advance()
		var err error
		conname, err = p.parseName()
		if err != nil {
			return nil, err
		}
	}
	var constraint *nodes.Constraint
	switch p.cur.Type {
	case CHECK:
		// DomainConstraintElem: CHECK '(' a_expr ')' ConstraintAttributeSpec
		p.advance()
		expr, err := p.parseParenRequiredAExpr()
		if err != nil {
			return nil, err
		}
		constraint = &nodes.Constraint{
			Contype: nodes.CONSTR_CHECK,
			Conname: conname,
			RawExpr: expr,
			Loc:     nodes.NoLoc(),
		}
	case NOT:
		// DomainConstraintElem: NOT NULL ConstraintAttributeSpec
		p.advance()
		if _, err := p.expect(NULL_P); err != nil {
			return nil, err
		}
		constraint = &nodes.Constraint{
			Contype: nodes.CONSTR_NOTNULL,
			Conname: conname,
			Keys:    &nodes.List{Items: []nodes.Node{&nodes.String{Str: "value"}}},
			Loc:     nodes.NoLoc(),
		}
	default:
		return nil, p.syntaxErrorAtCur()
	}

	// A domain's check takes NOT VALID and NO INHERIT, its NOT NULL only
	// NO INHERIT.
	var attrs int64
	var err error
	if constraint.Contype == nodes.CONSTR_CHECK {
		attrs, err = p.parseKindAttributes("CHECK", false, true, true)
	} else {
		attrs, err = p.parseKindAttributes("NOT NULL", false, false, true)
	}
	if err != nil {
		return nil, err
	}
	applyConstraintAttrs(constraint, attrs)
	return &nodes.AlterDomainStmt{
		Subtype: 'C',
		Typname: typname,
		Def:     constraint,
	}, nil
}

// ---------------------------------------------------------------------------
// ALTER SCHEMA
// ---------------------------------------------------------------------------

// parseAlterSchemaOwner parses ALTER SCHEMA ...
// ALTER has already been consumed. Current token is SCHEMA.
func (p *Parser) parseAlterSchemaOwner() (nodes.Node, error) {
	loc := p.prev.Loc // start of ALTER
	p.advance()       // consume SCHEMA
	name, err := p.parseName()
	if err != nil {
		return nil, err
	}

	switch p.cur.Type {
	case OWNER:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		roleSpec, err := p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterOwnerStmt{
			ObjectType: nodes.OBJECT_SCHEMA,
			Object:     &nodes.String{Str: name},
			Newowner:   roleSpec,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	case RENAME:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		newname, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.RenameStmt{
			RenameType: nodes.OBJECT_SCHEMA,
			Subname:    name,
			Newname:    newname,
		}, nil
	case IDENT:
		if !p.redshiftWordEqual("quota") {
			return nil, nil
		}
		options, err := p.parseRedshiftSchemaQuota()
		if err != nil {
			return nil, err
		}
		return &nodes.RedshiftObjectStmt{
			Command:    "alter",
			ObjectType: "schema",
			Name:       &nodes.List{Items: []nodes.Node{&nodes.String{Str: name}}},
			Options:    options,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// ---------------------------------------------------------------------------
// ALTER CONVERSION
// ---------------------------------------------------------------------------

// parseAlterConversionStmt parses ALTER CONVERSION ...
// ALTER has already been consumed. Current token is CONVERSION_P.
func (p *Parser) parseAlterConversionStmt() (nodes.Node, error) {
	loc := p.prev.Loc // start of ALTER
	p.advance()       // consume CONVERSION
	names, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}

	switch p.cur.Type {
	case RENAME:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		newname, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.RenameStmt{
			RenameType: nodes.OBJECT_CONVERSION,
			Object:     names,
			Newname:    newname,
		}, nil
	case OWNER:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		roleSpec, err := p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterOwnerStmt{
			ObjectType: nodes.OBJECT_CONVERSION,
			Object:     names,
			Newowner:   roleSpec,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	case SET:
		p.advance()
		if _, err := p.expect(SCHEMA); err != nil {
			return nil, err
		}
		newschema, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterObjectSchemaStmt{
			ObjectType: nodes.OBJECT_CONVERSION,
			Object:     names,
			Newschema:  newschema,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// ---------------------------------------------------------------------------
// ALTER AGGREGATE
// ---------------------------------------------------------------------------

// parseAlterAggregateStmt parses ALTER AGGREGATE ...
// ALTER has already been consumed. Current token is AGGREGATE.
func (p *Parser) parseAlterAggregateStmt() (nodes.Node, error) {
	loc := p.prev.Loc // start of ALTER
	p.advance()       // consume AGGREGATE
	agg, err := p.parseAggregateWithArgtypesLocal()
	if err != nil {
		return nil, err
	}

	switch p.cur.Type {
	case RENAME:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		newname, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.RenameStmt{
			RenameType: nodes.OBJECT_AGGREGATE,
			Object:     agg,
			Newname:    newname,
		}, nil
	case OWNER:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		roleSpec, err := p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterOwnerStmt{
			ObjectType: nodes.OBJECT_AGGREGATE,
			Object:     agg,
			Newowner:   roleSpec,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	case SET:
		p.advance()
		if _, err := p.expect(SCHEMA); err != nil {
			return nil, err
		}
		newschema, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterObjectSchemaStmt{
			ObjectType: nodes.OBJECT_AGGREGATE,
			Object:     agg,
			Newschema:  newschema,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// parseAggregateWithArgtypesLocal parses aggregate_with_argtypes: func_name aggr_args
func (p *Parser) parseAggregateWithArgtypesLocal() (*nodes.ObjectWithArgs, error) {
	funcname, err := p.parseFuncName()
	if err != nil {
		return nil, err
	}
	// aggr_args is required here, so its '(' is too.
	if p.cur.Type != '(' {
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
	}
	aggrArgs, err := p.parseAggrArgs()
	if err != nil {
		return nil, err
	}
	return &nodes.ObjectWithArgs{
		Objname: funcname,
		Objargs: extractAggrArgTypesLocal(aggrArgs),
	}, nil
}

// extractAggrArgTypesLocal extracts types from aggregate args.
func extractAggrArgTypesLocal(args *nodes.List) *nodes.List {
	if args == nil || len(args.Items) < 1 {
		return nil
	}
	argsList, ok := args.Items[0].(*nodes.List)
	if !ok || argsList == nil {
		return nil
	}
	result := &nodes.List{}
	for _, item := range argsList.Items {
		if fp, ok := item.(*nodes.FunctionParameter); ok && fp.ArgType != nil {
			result.Items = append(result.Items, fp.ArgType)
		}
	}
	return result
}

// ---------------------------------------------------------------------------
// ALTER LANGUAGE
// ---------------------------------------------------------------------------

// parseAlterLanguageStmt parses ALTER [PROCEDURAL] LANGUAGE ...
// ALTER has already been consumed. Current token is LANGUAGE or PROCEDURAL.
func (p *Parser) parseAlterLanguageStmt() (nodes.Node, error) {
	loc := p.prev.Loc // start of ALTER
	if p.cur.Type == PROCEDURAL {
		p.advance() // consume PROCEDURAL
	}
	p.advance() // consume LANGUAGE
	name, err := p.parseName()
	if err != nil {
		return nil, err
	}

	switch p.cur.Type {
	case RENAME:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		newname, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.RenameStmt{
			RenameType: nodes.OBJECT_LANGUAGE,
			Object:     &nodes.String{Str: name},
			Newname:    newname,
		}, nil
	case OWNER:
		p.advance()
		if _, err := p.expect(TO); err != nil {
			return nil, err
		}
		roleSpec, err := p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterOwnerStmt{
			ObjectType: nodes.OBJECT_LANGUAGE,
			Object:     &nodes.String{Str: name},
			Newowner:   roleSpec,
			Loc:        nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// ---------------------------------------------------------------------------
// ALTER RULE
// ---------------------------------------------------------------------------

// parseAlterRuleStmt parses ALTER RULE name ON qualified_name RENAME TO name.
// ALTER has already been consumed. Current token is RULE.
//
// Ref: https://www.postgresql.org/docs/17/sql-alterrule.html
//
//	ALTER RULE name ON table_name RENAME TO new_name
func (p *Parser) parseAlterRuleStmt() (nodes.Node, error) {
	p.advance() // consume RULE
	subname, err := p.parseName()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(ON); err != nil {
		return nil, err
	}
	relStart := p.pos()
	names, err := p.parseQualifiedName()
	if err != nil {
		return nil, err
	}
	rel := makeRangeVarFromNames(names, nodes.Loc{Start: relStart, End: p.prev.End})
	if _, err := p.expect(RENAME); err != nil {
		return nil, err
	}
	if _, err := p.expect(TO); err != nil {
		return nil, err
	}
	newname, err := p.parseName()
	if err != nil {
		return nil, err
	}
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_RULE,
		Relation:   rel,
		Subname:    subname,
		Newname:    newname,
	}, nil
}
