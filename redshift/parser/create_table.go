package parser

import (
	nodes "github.com/bytebase/omni/redshift/ast"
)

// finishCreateStmtTail parses what follows CreateStmt's
// '(' OptTableElementList ')': WITHOUT OIDS, OnCommitOption and Redshift's
// table attributes.
func (p *Parser) finishCreateStmtTail(stmt *nodes.CreateStmt) (*nodes.CreateStmt, error) {
	var err error
	if err = p.parseOptWithoutOids(); err != nil {
		return nil, err
	}
	if stmt.OnCommit, err = p.parseOnCommitOption(); err != nil {
		return nil, err
	}
	if stmt.Options, err = p.parseRedshiftCreateTableAttributes(); err != nil {
		return nil, err
	}
	return stmt, nil
}

// parseOptTemp parses OptTemp production.
//
//	OptTemp: TEMPORARY | TEMP | LOCAL TEMPORARY | LOCAL TEMP | /* EMPTY */
func (p *Parser) parseOptTemp() (byte, error) {
	switch p.cur.Type {
	case TEMPORARY, TEMP:
		p.advance()
		return 't', nil
	case LOCAL, GLOBAL:
		// GLOBAL is accepted and ignored, as gram.y does with a warning.
		p.advance()
		if p.cur.Type != TEMPORARY && p.cur.Type != TEMP {
			return 0, p.syntaxErrorAtCur()
		}
		p.advance()
		return 't', nil
	default:
		return 'p', nil
	}
}

// makeTypeNameFromNameList creates a TypeName from an any_name list.
func makeTypeNameFromNameList(names *nodes.List) *nodes.TypeName {
	return &nodes.TypeName{
		Names: names,
		Loc:   nodes.NoLoc(),
	}
}

// parseOptTableElementList parses OptTableElementList.
//
//	OptTableElementList: TableElementList | /* EMPTY */
func (p *Parser) parseOptTableElementList() (*nodes.List, error) {
	if p.cur.Type == ')' {
		return nil, nil
	}
	return p.parseTableElementList()
}

// parseTableElementList parses a comma-separated list of TableElements.
//
//	TableElementList: TableElement | TableElementList ',' TableElement
func (p *Parser) parseTableElementList() (*nodes.List, error) {
	elem, err := p.parseTableElement()
	if err != nil {
		return nil, err
	}
	if elem == nil {
		return nil, nil
	}
	items := []nodes.Node{elem}
	for p.cur.Type == ',' {
		p.advance()
		elem, err = p.parseTableElement()
		if err != nil {
			return nil, err
		}
		if elem == nil {
			return nil, p.syntaxErrorAtCur()
		}
		items = append(items, elem)
	}
	return &nodes.List{Items: items}, nil
}

// parseTableElement parses a single table element.
//
//	TableElement: columnDef | TableConstraint | TableLikeClause
func (p *Parser) parseTableElement() (nodes.Node, error) {
	if p.isTableConstraintStart() {
		return p.parseTableConstraint()
	}
	if p.cur.Type == LIKE {
		return p.parseTableLikeClause()
	}
	// columnDef: ColId Typename opt_column_constraints
	return p.parseColumnDef()
}

// parseColumnDef parses a column definition.
//
// Ref: gram.y columnDef
//
//	columnDef: ColId Typename opt_column_constraints
func (p *Parser) parseColumnDef() (*nodes.ColumnDef, error) {
	start := p.pos()
	colname, err := p.parseColId()
	if err != nil {
		return nil, err
	}

	tn, err := p.parseTypename()
	if err != nil {
		return nil, err
	}

	n := &nodes.ColumnDef{
		Colname:  colname,
		TypeName: tn,
		IsLocal:  true,
		Loc:      nodes.NoLoc(),
	}

	// opt_column_constraints
	qualList, err := p.parseOptColumnConstraints()
	if err != nil {
		return nil, err
	}
	splitColQualList(qualList, n)
	n.Loc = nodes.Loc{Start: start, End: p.prev.End}

	return n, nil
}

// parseOptColumnConstraints parses opt_column_constraints.
//
//	opt_column_constraints: ColConstraintList | /* EMPTY */
func (p *Parser) parseOptColumnConstraints() (*nodes.List, error) {
	var items []nodes.Node
	for {
		c, err := p.parseColConstraint()
		if err != nil {
			return nil, err
		}
		if c == nil {
			break
		}
		items = append(items, c)
	}
	if len(items) == 0 {
		return nil, nil
	}
	return &nodes.List{Items: items}, nil
}

// parseColConstraint parses a single ColConstraint.
//
//	ColConstraint:
//	    CONSTRAINT name ColConstraintElem
//	    | ColConstraintElem
//	    | COLLATE any_name
//	    | ConstraintAttr
//
// A constraint spans from its first token, CONSTRAINT when it is named, to
// its last (gram.y sets location = @1).
func (p *Parser) parseColConstraint() (nodes.Node, error) {
	start := p.pos()
	n, err := p.parseColConstraintBody()
	if c, ok := n.(*nodes.Constraint); ok && err == nil {
		c.Loc = nodes.Loc{Start: start, End: p.prev.End}
	}
	return n, err
}

// parseColConstraintBody parses the ColConstraint parseColConstraint
// locates.
func (p *Parser) parseColConstraintBody() (nodes.Node, error) {
	switch p.cur.Type {
	case CONSTRAINT:
		p.advance()
		name, err := p.parseName()
		if err != nil {
			return nil, err
		}
		c, err := p.parseColConstraintElem()
		if err != nil {
			return nil, err
		}
		if c == nil {
			return nil, nil
		}
		c.(*nodes.Constraint).Conname = name
		return c, nil
	case NOT:
		// NOT NULL or NOT DEFERRABLE
		next := p.peekNext()
		if next.Type == NULL_P {
			p.advance() // NOT
			p.advance() // NULL
			return &nodes.Constraint{
				Contype: nodes.CONSTR_NOTNULL,
				Loc:     nodes.NoLoc(),
			}, nil
		}
		if next.Type == DEFERRABLE {
			p.advance() // NOT
			p.advance() // DEFERRABLE
			return &nodes.Constraint{
				Contype: nodes.CONSTR_ATTR_NOT_DEFERRABLE,
				Loc:     nodes.NoLoc(),
			}, nil
		}
		// Nothing else follows NOT in a column's constraint list, which
		// takes no NOT VALID.
		if !p.collectMode() {
			return nil, p.syntaxErrorAtTok(next)
		}
		return nil, nil
	case NULL_P:
		p.advance()
		return &nodes.Constraint{
			Contype: nodes.CONSTR_NULL,
			Loc:     nodes.NoLoc(),
		}, nil
	case UNIQUE, PRIMARY, DEFAULT, REFERENCES, GENERATED:
		return p.parseColConstraintElem()
	case IDENTITY_P:
		p.advance()
		return p.parseRedshiftIdentityOptions('d')
	case COLLATE:
		p.advance()
		collname, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		if !p.collectMode() && collname == nil {
			return nil, p.syntaxErrorAtCur()
		}
		return &nodes.CollateClause{
			Collname: collname,
			Loc:      nodes.NoLoc(),
		}, nil
	case DEFERRABLE:
		p.advance()
		return &nodes.Constraint{
			Contype: nodes.CONSTR_ATTR_DEFERRABLE,
			Loc:     nodes.NoLoc(),
		}, nil
	case INITIALLY:
		p.advance()
		if p.cur.Type == DEFERRED {
			p.advance()
			return &nodes.Constraint{
				Contype: nodes.CONSTR_ATTR_DEFERRED,
				Loc:     nodes.NoLoc(),
			}, nil
		}
		if p.cur.Type == IMMEDIATE {
			p.advance()
			return &nodes.Constraint{
				Contype: nodes.CONSTR_ATTR_IMMEDIATE,
				Loc:     nodes.NoLoc(),
			}, nil
		}
		if p.collectMode() {
			p.addTokenCandidate(DEFERRED)
			p.addTokenCandidate(IMMEDIATE)
			return nil, errCollecting
		}
		return nil, p.syntaxErrorAtCur()
	// optional-probe: ColConstraint loop terminator — parseOptColumnConstraints breaks on nil
	default:
		if attr, err := p.parseRedshiftColumnAttribute(); attr != nil || err != nil {
			return attr, err
		}
		return nil, nil
	}
}

// parseColConstraintElem parses a ColConstraintElem.
//
//	ColConstraintElem:
//	    NOT NULL | NULL | UNIQUE | PRIMARY KEY | DEFAULT b_expr
//	    | REFERENCES qualified_name opt_column_list key_match key_actions ConstraintAttributeSpec
//	    | GENERATED { ALWAYS | BY DEFAULT } AS IDENTITY [ '(' seed ',' step ')' ]
func (p *Parser) parseColConstraintElem() (nodes.Node, error) {
	switch p.cur.Type {
	case NOT:
		p.advance() // NOT
		if _, err := p.expect(NULL_P); err != nil {
			return nil, err
		}
		return &nodes.Constraint{
			Contype: nodes.CONSTR_NOTNULL,
			Loc:     nodes.NoLoc(),
		}, nil
	case NULL_P:
		p.advance()
		return &nodes.Constraint{
			Contype: nodes.CONSTR_NULL,
			Loc:     nodes.NoLoc(),
		}, nil
	case UNIQUE:
		p.advance()
		return &nodes.Constraint{
			Contype: nodes.CONSTR_UNIQUE,
			Loc:     nodes.NoLoc(),
		}, nil
	case PRIMARY:
		p.advance() // PRIMARY
		if _, err := p.expect(KEY); err != nil {
			return nil, err
		}
		return &nodes.Constraint{
			Contype: nodes.CONSTR_PRIMARY,
			Loc:     nodes.NoLoc(),
		}, nil
	case DEFAULT:
		p.advance()
		expr, err := p.parseBExpr(0)
		if err != nil {
			return nil, err
		}
		if !p.collectMode() && expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		return &nodes.Constraint{
			Contype: nodes.CONSTR_DEFAULT,
			RawExpr: expr,
			Loc:     nodes.NoLoc(),
		}, nil
	case REFERENCES:
		p.advance()
		refStart := p.pos()
		refNames, err := p.parseQualifiedName()
		if err != nil {
			return nil, err
		}
		if !p.collectMode() && refNames == nil {
			return nil, p.syntaxErrorAtCur()
		}
		refRv := makeRangeVarFromNames(refNames, nodes.Loc{Start: refStart, End: p.prev.End})
		pkAttrs, err := p.parseOptColumnList()
		if err != nil {
			return nil, err
		}
		matchType, err := p.parseKeyMatch()
		if err != nil {
			return nil, err
		}
		updAction, delAction, err := p.parseKeyActions()
		if err != nil {
			return nil, err
		}
		// The column's DEFERRABLE and INITIALLY clauses that follow are
		// kept on the key.
		attrs, err := p.parseConstraintAttrs()
		if err != nil {
			return nil, err
		}
		n := &nodes.Constraint{
			Contype:     nodes.CONSTR_FOREIGN,
			Pktable:     refRv,
			PkAttrs:     pkAttrs,
			FkMatchtype: matchType,
			FkUpdaction: updAction,
			FkDelaction: delAction,
			Loc:         nodes.NoLoc(),
		}
		applyConstraintAttrs(n, attrs)
		return n, nil
	case GENERATED:
		return p.parseGeneratedConstraint()
	// exhaustive: ColConstraintElem's alternatives are above. A `CONSTRAINT
	// name <bad>` should raise rather than be silently dropped at the caller.
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// parseGeneratedConstraint parses a column's GENERATED constraint. AWS
// documents the BY DEFAULT form only.
//
//	GENERATED { ALWAYS | BY DEFAULT } AS IDENTITY [ ( seed, step ) ]
func (p *Parser) parseGeneratedConstraint() (*nodes.Constraint, error) {
	p.advance() // GENERATED
	when, rest := byte('d'), []int{BY, DEFAULT, AS}
	if p.cur.Type == ALWAYS {
		when, rest = 'a', []int{ALWAYS, AS}
	}
	for _, tok := range rest {
		if _, err := p.expect(tok); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(IDENTITY_P); err != nil {
		return nil, err
	}
	return p.parseRedshiftIdentityOptions(when)
}

// parseRedshiftIdentitySeedStepOptions parses IDENTITY's ( seed, step ). Both
// numbers are required once '(' is read, as the docs write them:
//
//	IDENTITY [ ( seed, step ) ]
//
// Grammar reference: createTableNew_column_attributes in RedshiftDocs.g4.
func (p *Parser) parseRedshiftIdentitySeedStepOptions() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var items []nodes.Node
	for i, name := range []string{"start", "increment"} {
		if i > 0 {
			if _, err := p.expect(','); err != nil {
				return nil, err
			}
		}
		if !p.isRedshiftNumberStart() {
			return nil, p.syntaxErrorAtCur()
		}
		items = append(items, makeDefElem(name, p.parseNumericOnly()))
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: items}, nil
}

// makeDefElem creates a DefElem with Loc=NoLoc().
func makeDefElem(name string, arg nodes.Node) *nodes.DefElem {
	return &nodes.DefElem{
		Defname: name,
		Arg:     arg,
		Loc:     nodes.NoLoc(),
	}
}

// parseTableConstraint parses a TableConstraint.
//
//	TableConstraint:
//	    CONSTRAINT name ConstraintElem
//	    | ConstraintElem
//
// The constraint spans from its first token, CONSTRAINT when it is named,
// to its last (gram.y sets location = @1).
func (p *Parser) parseTableConstraint() (*nodes.Constraint, error) {
	start := p.pos()
	named := p.cur.Type == CONSTRAINT
	var name string
	if named {
		p.advance()
		var err error
		if name, err = p.parseName(); err != nil {
			return nil, err
		}
	}
	c, err := p.parseConstraintElem()
	if err != nil {
		return nil, err
	}
	if c != nil {
		if named {
			c.Conname = name
		}
		c.Loc = nodes.Loc{Start: start, End: p.prev.End}
	}
	return c, nil
}

// parseConstraintElem parses a ConstraintElem.
//
//	ConstraintElem:
//	    UNIQUE '(' columnList ')' ConstraintAttributeSpec
//	    | PRIMARY KEY '(' columnList ')' ConstraintAttributeSpec
//	    | FOREIGN KEY '(' columnList ')' REFERENCES qualified_name opt_column_list key_match key_actions ConstraintAttributeSpec
func (p *Parser) parseConstraintElem() (*nodes.Constraint, error) {
	n := &nodes.Constraint{Loc: nodes.NoLoc()}
	var err error
	switch p.cur.Type {
	case UNIQUE:
		p.advance()
		n.Contype = nodes.CONSTR_UNIQUE
		if n.Keys, err = p.parseParenColumnList(); err != nil {
			return nil, err
		}
	case PRIMARY:
		p.advance() // PRIMARY
		if _, err := p.expect(KEY); err != nil {
			return nil, err
		}
		n.Contype = nodes.CONSTR_PRIMARY
		if n.Keys, err = p.parseParenColumnList(); err != nil {
			return nil, err
		}
	case FOREIGN:
		p.advance() // FOREIGN
		if _, err := p.expect(KEY); err != nil {
			return nil, err
		}
		n.Contype = nodes.CONSTR_FOREIGN
		if n.FkAttrs, err = p.parseParenColumnList(); err != nil {
			return nil, err
		}
		if _, err := p.expect(REFERENCES); err != nil {
			return nil, err
		}
		refStart := p.pos()
		refNames, err := p.parseQualifiedName()
		if err != nil {
			return nil, err
		}
		n.Pktable = makeRangeVarFromNames(refNames, nodes.Loc{Start: refStart, End: p.prev.End})
		if n.PkAttrs, err = p.parseOptColumnList(); err != nil {
			return nil, err
		}
		if n.FkMatchtype, err = p.parseKeyMatch(); err != nil {
			return nil, err
		}
		if n.FkUpdaction, n.FkDelaction, err = p.parseKeyActions(); err != nil {
			return nil, err
		}
	default:
		// CONSTRAINT name followed by anything else is refused here rather
		// than dropped by the caller.
		if p.collectMode() {
			return nil, nil
		}
		return nil, p.syntaxErrorAtCur()
	}
	attrs, err := p.parseConstraintAttrs()
	if err != nil {
		return nil, err
	}
	applyConstraintAttrs(n, attrs)
	return n, nil
}

// parseOptCollate parses opt_collate.
//
//	opt_collate: COLLATE any_name | /* EMPTY */
func (p *Parser) parseOptCollate() (*nodes.List, error) {
	if p.cur.Type != COLLATE {
		return nil, nil
	}
	p.advance()
	return p.parseAnyName()
}

// parseOptQualifiedName parses opt_qualified_name.
//
//	opt_qualified_name: any_name | /* EMPTY */
//
// Predicate is isColId only — parseAnyName calls parseColId
// downstream, which rejects TypeFuncNameKeyword. PG's any_name
// production is `ColId | ColId attrs`, also using ColId. The
// previous `|| p.isTypeFunctionName()` was dead code.
func (p *Parser) parseOptQualifiedName() (*nodes.List, error) {
	if !p.isColId() {
		return nil, nil
	}
	return p.parseAnyName()
}

// parseOptAscDesc parses opt_asc_desc.
func (p *Parser) parseOptAscDesc() int {
	switch p.cur.Type {
	case ASC:
		p.advance()
		return int(nodes.SORTBY_ASC)
	case DESC:
		p.advance()
		return int(nodes.SORTBY_DESC)
	default:
		return int(nodes.SORTBY_DEFAULT)
	}
}

// parseOptNullsOrder parses opt_nulls_order.
func (p *Parser) parseOptNullsOrder() int {
	if p.cur.Type == NULLS_LA {
		p.advance()
		switch p.cur.Type {
		case FIRST_P:
			p.advance()
			return int(nodes.SORTBY_NULLS_FIRST)
		case LAST_P:
			p.advance()
			return int(nodes.SORTBY_NULLS_LAST)
		}
	}
	return int(nodes.SORTBY_NULLS_DEFAULT)
}

// parseTableLikeClause parses a LIKE clause in CREATE TABLE.
//
//	LIKE parent_table [ { INCLUDING | EXCLUDING } DEFAULTS ]
func (p *Parser) parseTableLikeClause() (*nodes.TableLikeClause, error) {
	likeLoc := p.pos()
	p.advance() // LIKE
	nameStart := p.pos()
	names, err := p.parseQualifiedName()
	if err != nil {
		return nil, err
	}
	if !p.collectMode() && names == nil {
		return nil, p.syntaxErrorAtCur()
	}
	rv := makeRangeVarFromNames(names, nodes.Loc{Start: nameStart, End: p.prev.End})
	includingDefaults := p.cur.Type == INCLUDING
	if includingDefaults || p.cur.Type == EXCLUDING {
		p.advance()
		if _, err := p.expect(DEFAULTS); err != nil {
			return nil, err
		}
	}
	return &nodes.TableLikeClause{
		Relation:          rv,
		IncludingDefaults: includingDefaults,
		Loc:               nodes.Loc{Start: likeLoc, End: p.prev.End},
	}, nil
}

// splitColQualList distributes constraint items to a ColumnDef.
func splitColQualList(qualList *nodes.List, coldef *nodes.ColumnDef) {
	if qualList == nil {
		return
	}
	var constraints []nodes.Node
	for _, item := range qualList.Items {
		if cc, ok := item.(*nodes.CollateClause); ok {
			coldef.CollClause = cc
		} else if de, ok := item.(*nodes.DefElem); ok && de.Defname == "encode" {
			if s, ok := de.Arg.(*nodes.String); ok {
				coldef.Compression = s.Str
			}
		} else {
			constraints = append(constraints, item)
		}
	}
	if len(constraints) > 0 {
		coldef.Constraints = &nodes.List{Items: constraints}
	}
}

// parseOptColumnList parses opt_column_list.
//
//	opt_column_list: '(' columnList ')' | /* EMPTY */
func (p *Parser) parseOptColumnList() (*nodes.List, error) {
	if p.cur.Type != '(' {
		return nil, nil
	}
	p.advance()
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		return nil, nil
	}
	list, err := p.parseColumnList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return list, nil
}

// parseParenColumnList parses '(' columnList ')'.
func (p *Parser) parseParenColumnList() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	list, err := p.parseColumnList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return list, nil
}

// parseColumnList parses a comma-separated list of column names.
//
//	columnList: columnElem | columnList ',' columnElem
//
// Every element is a name, so the list is never empty and a comma with no
// name after it is a syntax error at the token after the comma. In
// collect mode it offers column names and returns no list.
func (p *Parser) parseColumnList() (*nodes.List, error) {
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		return nil, nil
	}
	name, err := p.parseName()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{&nodes.String{Str: name}}
	for p.cur.Type == ',' {
		p.advance()
		name, err = p.parseName()
		if err != nil {
			return nil, err
		}
		items = append(items, &nodes.String{Str: name})
	}
	return &nodes.List{Items: items}, nil
}

// parseKeyMatch parses key_match.
//
//	key_match: MATCH FULL | MATCH PARTIAL | MATCH SIMPLE | /* EMPTY */
func (p *Parser) parseKeyMatch() (byte, error) {
	if p.cur.Type != MATCH {
		return 's', nil // default SIMPLE
	}
	matchLoc := p.pos()
	p.advance()
	switch p.cur.Type {
	case FULL:
		p.advance()
		return 'f', nil
	case PARTIAL:
		// gram.y refuses MATCH PARTIAL in its action.
		p.advance()
		return 0, &ParseError{Code: "0A000", Message: "MATCH PARTIAL not yet implemented", Position: matchLoc}
	case SIMPLE:
		p.advance()
		return 's', nil
	default:
		return 0, p.syntaxErrorAtCur()
	}
}

// parseKeyActions parses key_actions, returning (update action, delete action).
//
//	key_actions:
//	    key_update | key_delete | key_update key_delete | key_delete key_update | /* EMPTY */
//	key_update: ON UPDATE key_action
//	key_delete: ON DELETE_P key_action
func (p *Parser) parseKeyActions() (updAction byte, delAction byte, err error) {
	updAction = 'a' // default NO ACTION
	delAction = 'a' // default NO ACTION

	// Nothing else after a key's references starts with ON, so ON leads
	// a key action until both are read.
	var sawUpdate, sawDelete bool
	for p.cur.Type == ON && !(sawUpdate && sawDelete) {
		p.advance() // ON
		switch {
		case p.cur.Type == UPDATE && !sawUpdate:
			p.advance() // UPDATE
			if updAction, err = p.parseKeyActionType(); err != nil {
				return
			}
			sawUpdate = true
		case p.cur.Type == DELETE_P && !sawDelete:
			p.advance() // DELETE
			if delAction, err = p.parseKeyActionType(); err != nil {
				return
			}
			sawDelete = true
		default:
			if p.collectMode() {
				if !sawUpdate {
					p.addTokenCandidate(UPDATE)
				}
				if !sawDelete {
					p.addTokenCandidate(DELETE_P)
				}
				err = errCollecting
				return
			}
			err = p.syntaxErrorAtCur()
			return
		}
	}
	return
}

// parseKeyActionType parses a key_action.
//
//	key_action: NO ACTION | RESTRICT | CASCADE | SET NULL_P | SET DEFAULT
func (p *Parser) parseKeyActionType() (byte, error) {
	switch p.cur.Type {
	case NO:
		p.advance()
		if _, err := p.expect(ACTION); err != nil {
			return 0, err
		}
		return 'a', nil
	case RESTRICT:
		p.advance()
		return 'r', nil
	case CASCADE:
		p.advance()
		return 'c', nil
	case SET:
		p.advance()
		var action byte
		switch p.cur.Type {
		case NULL_P:
			action = 'n'
		case DEFAULT:
			action = 'd'
		default:
			if p.collectMode() {
				p.addTokenCandidate(NULL_P)
				p.addTokenCandidate(DEFAULT)
				return 0, errCollecting
			}
			return 0, p.syntaxErrorAtCur()
		}
		p.advance()
		return action, nil
	}
	if p.collectMode() {
		for _, t := range []int{NO, RESTRICT, CASCADE, SET} {
			p.addTokenCandidate(t)
		}
		return 0, errCollecting
	}
	return 0, p.syntaxErrorAtCur()
}

// parseConstraintAttrs parses ConstraintAttributeSpec and returns its CAS
// bits. It refuses INITIALLY DEFERRED with NOT DEFERRABLE, and DEFERRABLE
// with NOT DEFERRABLE or INITIALLY IMMEDIATE with INITIALLY DEFERRED, at the
// attribute that conflicts. A NOT before anything but DEFERRABLE ends the
// list: after a column's key, it is NOT NULL's.
//
//	ConstraintAttributeSpec: { [NOT] DEFERRABLE | INITIALLY { IMMEDIATE | DEFERRED } } [...]
func (p *Parser) parseConstraintAttrs() (int64, error) {
	var attrs int64
	for {
		loc := p.cur.Loc
		var bit int64
		switch p.cur.Type {
		case NOT:
			if p.peekNext().Type != DEFERRABLE {
				return attrs, nil
			}
			p.advance()
			p.advance()
			bit = int64(nodes.CAS_NOT_DEFERRABLE)
		case DEFERRABLE:
			p.advance()
			bit = int64(nodes.CAS_DEFERRABLE)
		case INITIALLY:
			p.advance()
			switch p.cur.Type {
			case IMMEDIATE:
				bit = int64(nodes.CAS_INITIALLY_IMMEDIATE)
			case DEFERRED:
				bit = int64(nodes.CAS_INITIALLY_DEFERRED)
			default:
				if p.collectMode() {
					return attrs, nil
				}
				return 0, p.syntaxErrorAtCur()
			}
			p.advance()
		default:
			return attrs, nil
		}
		attrs |= bit
		notDeferrable, deferrable := int64(nodes.CAS_NOT_DEFERRABLE), int64(nodes.CAS_DEFERRABLE)
		immediate, deferred := int64(nodes.CAS_INITIALLY_IMMEDIATE), int64(nodes.CAS_INITIALLY_DEFERRED)
		switch {
		case attrs&(notDeferrable|deferred) == notDeferrable|deferred:
			return 0, &ParseError{Message: "constraint declared INITIALLY DEFERRED must be DEFERRABLE", Position: loc}
		case attrs&(notDeferrable|deferrable) == notDeferrable|deferrable, attrs&(immediate|deferred) == immediate|deferred:
			return 0, &ParseError{Message: "conflicting constraint properties", Position: loc}
		}
	}
}

// applyConstraintAttrs applies constraint attribute flags to a Constraint node.
func applyConstraintAttrs(n *nodes.Constraint, attrs int64) {
	if attrs&int64(nodes.CAS_DEFERRABLE) != 0 {
		n.Deferrable = true
	}
	if attrs&int64(nodes.CAS_INITIALLY_DEFERRED) != 0 {
		n.Initdeferred = true
		n.Deferrable = true
	}
}

// parseOptWithoutOids parses WITHOUT OIDS. Tables have none, so it says
// nothing.
func (p *Parser) parseOptWithoutOids() error {
	if p.cur.Type != WITHOUT {
		return nil
	}
	p.advance()
	_, err := p.expect(OIDS)
	return err
}

// parseReloptions parses reloptions.
//
//	reloptions: '(' reloption_list ')'
func (p *Parser) parseReloptions() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	list, err := p.parseReloptionList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return list, nil
}

// parseReloptionList parses reloption_list.
func (p *Parser) parseReloptionList() (*nodes.List, error) {
	list := &nodes.List{}
	for {
		elem, err := p.parseReloptionElem()
		if err != nil {
			return nil, err
		}
		list.Items = append(list.Items, elem)
		if p.cur.Type != ',' {
			return list, nil
		}
		p.advance()
	}
}

// parseReloptionElem parses a single reloption_elem.
//
//	reloption_elem:
//	    ColLabel '=' def_arg
//	    | ColLabel
//	    | ColLabel '.' ColLabel '=' def_arg
//	    | ColLabel '.' ColLabel
func (p *Parser) parseReloptionElem() (*nodes.DefElem, error) {
	elem := &nodes.DefElem{Loc: nodes.NoLoc()}
	label, err := p.parseColLabel()
	if err != nil {
		return nil, err
	}
	elem.Defname = label
	if p.cur.Type == '.' {
		p.advance()
		sublabel, err := p.parseColLabel()
		if err != nil {
			return nil, err
		}
		elem.Defnamespace, elem.Defname = label, sublabel
	}
	if p.cur.Type == '=' {
		p.advance()
		arg, err := p.parseDefArg()
		if err != nil {
			return nil, err
		}
		elem.Arg = arg
	}
	return elem, nil
}

// parseOnCommitOption parses OnCommitOption.
//
//	OnCommitOption: ON COMMIT DROP | ON COMMIT DELETE ROWS | ON COMMIT PRESERVE ROWS | /* EMPTY */
//
// ON starts nothing else where the option stands, so it is read from ON.
func (p *Parser) parseOnCommitOption() (nodes.OnCommitAction, error) {
	if p.cur.Type != ON {
		return nodes.ONCOMMIT_NOOP, nil
	}
	p.advance() // ON
	if _, err := p.expect(COMMIT); err != nil {
		return 0, err
	}
	switch p.cur.Type {
	case DROP:
		p.advance()
		return nodes.ONCOMMIT_DROP, nil
	case DELETE_P:
		p.advance()
		if _, err := p.expect(ROWS); err != nil {
			return 0, err
		}
		return nodes.ONCOMMIT_DELETE_ROWS, nil
	case PRESERVE:
		p.advance()
		if _, err := p.expect(ROWS); err != nil {
			return 0, err
		}
		return nodes.ONCOMMIT_PRESERVE_ROWS, nil
	}
	return 0, p.syntaxErrorAtCur()
}
