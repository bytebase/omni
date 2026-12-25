package parser

import (
	nodes "github.com/bytebase/omni/pg/ast"
)

// View check option constants matching PostgreSQL's VIEW_CHECK_OPTION_* values.
const (
	VIEW_CHECK_OPTION_NONE     = 0
	VIEW_CHECK_OPTION_LOCAL    = 1
	VIEW_CHECK_OPTION_CASCADED = 2
)

// parseViewStmt parses a CREATE [OR REPLACE] [TEMP|TEMPORARY] [RECURSIVE] VIEW statement.
// The CREATE keyword has already been consumed by the caller (parseCreateDispatch).
//
//	ViewStmt:
//	    CREATE OptTemp VIEW qualified_name opt_column_list opt_reloptions AS SelectStmt opt_check_option
//	    | CREATE OR REPLACE OptTemp VIEW qualified_name opt_column_list opt_reloptions AS SelectStmt opt_check_option
//	    | CREATE OptTemp RECURSIVE VIEW qualified_name '(' columnList ')' opt_reloptions AS SelectStmt opt_check_option
//	    | CREATE OR REPLACE OptTemp RECURSIVE VIEW qualified_name '(' columnList ')' opt_reloptions AS SelectStmt opt_check_option
func (p *Parser) parseViewStmt(replace bool) (*nodes.ViewStmt, error) {
	// OptTemp
	relpersistence, err := p.parseOptTemp()
	if err != nil {
		return nil, err
	}

	// RECURSIVE?
	recursive := false
	if p.cur.Type == RECURSIVE {
		p.advance()
		recursive = true
	}

	// VIEW
	if _, err := p.expect(VIEW); err != nil {
		return nil, err
	}

	// qualified_name
	nameStart := p.pos()
	names, err := p.parseQualifiedName()
	if err != nil {
		return nil, err
	}
	rv := makeRangeVarFromNames(names, nodes.Loc{Start: nameStart, End: p.prev.End})
	rv.Relpersistence = relpersistence

	var aliases *nodes.List
	if recursive {
		// '(' columnList ')'
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		var err error
		if aliases, err = p.parseColumnList(); err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	} else {
		// opt_column_list
		if aliases, err = p.parseOptColumnList(); err != nil {
			return nil, err
		}
	}

	// opt_reloptions
	options, err := p.parseOptReloptions()
	if err != nil {
		return nil, err
	}

	// AS
	if _, err := p.expect(AS); err != nil {
		return nil, err
	}

	// SelectStmt
	var query nodes.Node

	if recursive {
		// For RECURSIVE VIEW, we need to wrap the select in a CTE.
		selectStmt, err := p.parseRequiredSelectNoParens()
		if err != nil {
			return nil, err
		}

		cte := &nodes.CommonTableExpr{
			Ctename:       rv.Relname,
			Ctequery:      selectStmt,
			Aliascolnames: aliases,
		}
		wc := &nodes.WithClause{
			Ctes:      &nodes.List{Items: []nodes.Node{cte}},
			Recursive: true,
		}
		cr := &nodes.ColumnRef{
			Fields: &nodes.List{Items: []nodes.Node{&nodes.A_Star{Loc: nodes.NoLoc()}}},
			Loc:    nodes.NoLoc(),
		}
		rt := &nodes.ResTarget{Val: cr, Loc: nodes.NoLoc()}
		fromRv := &nodes.RangeVar{Relname: rv.Relname, Inh: true, Relpersistence: 'p', Loc: nodes.NoLoc()}
		sel := &nodes.SelectStmt{
			TargetList: &nodes.List{Items: []nodes.Node{rt}},
			FromClause: &nodes.List{Items: []nodes.Node{fromRv}},
			WithClause: wc,
		}
		query = sel
	} else {
		sel, err := p.parseRequiredSelectNoParens()
		if err != nil {
			return nil, err
		}
		query = sel
	}

	// opt_check_option
	checkLoc := p.cur.Loc
	checkOption, err := p.parseOptCheckOption()
	if err != nil {
		return nil, err
	}
	// gram.y:11218 and 11237: a recursive view's action refuses a check
	// option, at the option.
	if recursive && checkOption != VIEW_CHECK_OPTION_NONE {
		return nil, &ParseError{Code: "0A000", Message: "WITH CHECK OPTION not supported on recursive views", Position: checkLoc}
	}

	return &nodes.ViewStmt{
		View:            rv,
		Aliases:         aliases,
		Options:         options,
		Query:           query,
		Replace:         replace,
		WithCheckOption: checkOption,
	}, nil
}

// parseOptCheckOption parses opt_check_option. It ends the view, after
// its SelectStmt, so WITH here can only lead it.
//
//	opt_check_option:
//	    WITH CHECK OPTION
//	    | WITH CASCADED CHECK OPTION
//	    | WITH LOCAL CHECK OPTION
//	    | /* EMPTY */
//
// A bare WITH CHECK OPTION is CASCADED (gram.y:11355, REL_18_7; the same
// on every release from 12).
func (p *Parser) parseOptCheckOption() (int, error) {
	if p.cur.Type != WITH {
		return VIEW_CHECK_OPTION_NONE, nil
	}
	p.advance() // WITH

	option := VIEW_CHECK_OPTION_CASCADED
	switch p.cur.Type {
	case CASCADED:
		p.advance()
	case LOCAL:
		p.advance()
		option = VIEW_CHECK_OPTION_LOCAL
	}
	if _, err := p.expect(CHECK); err != nil {
		return 0, err
	}
	if _, err := p.expect(OPTION); err != nil {
		return 0, err
	}
	return option, nil
}

// parseOptReloptions parses opt_reloptions.
//
//	opt_reloptions:
//	    WITH reloptions
//	    | /* EMPTY */
//
// Both callers (ViewStmt, gram.y:11178, and create_mv_target, gram.y:4784) put
// AS or TABLESPACE after it, so WITH starts nothing else there, and a WITH
// not followed by '(' is an error at the token after it, as gram.y reports it.
func (p *Parser) parseOptReloptions() (*nodes.List, error) {
	if p.cur.Type == WITH {
		p.advance() // WITH
		return p.parseReloptions()
	}
	return nil, nil
}

// parseCreateMatViewStmt parses a CREATE [UNLOGGED] MATERIALIZED VIEW statement.
// The CREATE keyword has already been consumed by the caller.
// The MATERIALIZED keyword has NOT been consumed yet.
//
//	CreateMatViewStmt:
//	    CREATE OptNoLog MATERIALIZED VIEW create_mv_target AS SelectStmt opt_with_data
//	    | CREATE OptNoLog MATERIALIZED VIEW IF NOT EXISTS create_mv_target AS SelectStmt opt_with_data
func (p *Parser) parseCreateMatViewStmt(relpersistence byte) (*nodes.CreateTableAsStmt, error) {
	// MATERIALIZED has already been consumed by the caller.
	// VIEW
	if _, err := p.expect(VIEW); err != nil {
		return nil, err
	}

	// IF NOT EXISTS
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

	// create_mv_target: qualified_name opt_column_list OptAccessMethod opt_reloptions OptTableSpace
	into, err := p.parseCreateMvTarget()
	if err != nil {
		return nil, err
	}
	into.Rel.Relpersistence = relpersistence

	// AS
	if _, err := p.expect(AS); err != nil {
		return nil, err
	}

	// SelectStmt
	query, err := p.parseRequiredSelectNoParens()
	if err != nil {
		return nil, err
	}

	// opt_with_data
	withData, err := p.parseOptWithData()
	if err != nil {
		return nil, err
	}
	into.SkipData = !withData

	return &nodes.CreateTableAsStmt{
		Query:       query,
		Into:        into,
		Objtype:     nodes.OBJECT_MATVIEW,
		IfNotExists: ifNotExists,
	}, nil
}

// parseCreateMvTarget parses create_mv_target.
//
//	create_mv_target:
//	    qualified_name opt_column_list OptAccessMethod opt_reloptions OptTableSpace
func (p *Parser) parseCreateMvTarget() (*nodes.IntoClause, error) {
	loc := p.pos()
	names, err := p.parseQualifiedName()
	if err != nil {
		return nil, err
	}
	rv := makeRangeVarFromAnyName(names, nodes.Loc{Start: loc, End: p.prev.End})

	colNames, err := p.parseOptColumnList()
	if err != nil {
		return nil, err
	}
	accessMethod, err := p.parseOptAccessMethod()
	if err != nil {
		return nil, err
	}
	options, err := p.parseOptReloptions()
	if err != nil {
		return nil, err
	}
	tableSpace, err := p.parseOptTableSpace()
	if err != nil {
		return nil, err
	}

	return &nodes.IntoClause{
		Rel:            rv,
		ColNames:       colNames,
		AccessMethod:   accessMethod,
		Options:        options,
		TableSpaceName: tableSpace,
		Loc:            nodes.Loc{Start: loc, End: p.prev.End},
	}, nil
}

// parseOptWithData parses opt_with_data. It ends its statement, so WITH
// here can only lead it.
//
//	opt_with_data:
//	    WITH DATA
//	    | WITH NO DATA
//	    | /* EMPTY */
func (p *Parser) parseOptWithData() (bool, error) {
	if p.cur.Type != WITH {
		return true, nil // default: WITH DATA
	}
	p.advance() // WITH
	withData := true
	if p.cur.Type == NO {
		p.advance() // NO
		withData = false
	}
	if _, err := p.expect(DATA_P); err != nil {
		return false, err
	}
	return withData, nil
}

// parseRefreshMatViewStmt parses a REFRESH MATERIALIZED VIEW statement.
// The REFRESH keyword has already been consumed by the caller.
//
//	RefreshMatViewStmt:
//	    REFRESH MATERIALIZED VIEW opt_concurrently qualified_name opt_with_data
func (p *Parser) parseRefreshMatViewStmt() (*nodes.RefreshMatViewStmt, error) {
	// MATERIALIZED
	if _, err := p.expect(MATERIALIZED); err != nil {
		return nil, err
	}
	// VIEW
	if _, err := p.expect(VIEW); err != nil {
		return nil, err
	}

	// opt_concurrently
	concurrent := false
	if p.cur.Type == CONCURRENTLY {
		p.advance()
		concurrent = true
	}

	// qualified_name
	nameStart := p.pos()
	names, err := p.parseQualifiedName()
	if err != nil {
		return nil, err
	}
	rv := makeRangeVarFromAnyName(names, nodes.Loc{Start: nameStart, End: p.prev.End})

	// opt_with_data
	withData, err := p.parseOptWithData()
	if err != nil {
		return nil, err
	}

	return &nodes.RefreshMatViewStmt{
		Concurrent: concurrent,
		SkipData:   !withData,
		Relation:   rv,
	}, nil
}

// parseExecuteParamClause parses execute_param_clause.
//
//	execute_param_clause:
//	    '(' expr_list ')'
//	    | /* EMPTY */
func (p *Parser) parseExecuteParamClause() (*nodes.List, error) {
	if p.cur.Type != '(' {
		return nil, nil
	}
	p.advance() // '('
	list, err := p.parseExprListFull()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return list, nil
}
