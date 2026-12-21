package parser

import (
	"slices"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// ---------------------------------------------------------------------------
// DefineStmt: CREATE AGGREGATE / OPERATOR
// ---------------------------------------------------------------------------

// parseDefineStmtAggregate parses CREATE [OR REPLACE] AGGREGATE ...
// CREATE has already been consumed. Current token is AGGREGATE.
// stmtLoc is the byte offset of CREATE.
func (p *Parser) parseDefineStmtAggregate(replace bool, stmtLoc int) (nodes.Node, error) {
	p.advance() // consume AGGREGATE
	defnames, err := p.parseFuncName()
	if err != nil {
		return nil, err
	}

	// Both forms start with '('. The old form's elements are IDENT '='
	// def_arg, and in aggr_args an IDENT is never followed by '=', so that
	// pair after the '(' is the old form and anything else the new one
	// (aggr_args definition), whose errors are then the statement's. While
	// completing, a new form that does not parse falls back to the old one
	// as well, for its candidates.
	snap := p.snapshotTokenStream()
	oldStyle := false
	if p.cur.Type == '(' {
		p.advance()
		oldStyle = p.cur.Type == IDENT && p.peekNext().Type == '='
		p.restoreTokenStream(snap)
	}
	if !oldStyle {
		args, err := p.parseAggrArgs()
		if err == nil && args == nil {
			err = p.syntaxErrorAtCur()
		}
		var def *nodes.List
		if err == nil {
			def, err = p.parseDefinition()
		}
		if err == nil {
			return &nodes.DefineStmt{
				Kind:       nodes.OBJECT_AGGREGATE,
				Oldstyle:   false,
				Replace:    replace,
				Defnames:   defnames,
				Args:       args,
				Definition: def,
				Loc:        nodes.Loc{Start: stmtLoc, End: p.prev.End},
			}, nil
		}
		if !p.collectMode() {
			return nil, err
		}
		p.restoreTokenStream(snap)
	}

	def, err := p.parseOldAggrDefinition()
	if err != nil {
		return nil, err
	}
	return &nodes.DefineStmt{
		Kind:       nodes.OBJECT_AGGREGATE,
		Oldstyle:   true,
		Replace:    replace,
		Defnames:   defnames,
		Definition: def,
		Loc:        nodes.Loc{Start: stmtLoc, End: p.prev.End},
	}, nil
}

// parseDefineStmtOperator parses CREATE OPERATOR ...
// CREATE has already been consumed. Current token is OPERATOR.
// stmtLoc is the byte offset of CREATE.
func (p *Parser) parseDefineStmtOperator(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume OPERATOR
	if p.cur.Type == CLASS {
		return p.parseCreateOpClassStmt(stmtLoc)
	}
	opname, err := p.parseAnyOperator()
	if err != nil {
		return nil, err
	}
	def, err := p.parseDefinition()
	if err != nil {
		return nil, err
	}
	return &nodes.DefineStmt{
		Kind:       nodes.OBJECT_OPERATOR,
		Defnames:   opname,
		Definition: def,
		Loc:        nodes.Loc{Start: stmtLoc, End: p.prev.End},
	}, nil
}

// ---------------------------------------------------------------------------
// definition / def_list / def_elem / def_arg
// ---------------------------------------------------------------------------

func (p *Parser) parseDefinition() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	list, err := p.parseDefList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return list, nil
}

func (p *Parser) parseDefList() (*nodes.List, error) {
	elem, err := p.parseDefElem()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{elem}
	for p.cur.Type == ',' {
		p.advance()
		elem, err := p.parseDefElem()
		if err != nil {
			return nil, err
		}
		items = append(items, elem)
	}
	return &nodes.List{Items: items}, nil
}

func (p *Parser) parseDefElem() (*nodes.DefElem, error) {
	label, err := p.parseColLabel()
	if err != nil {
		return nil, err
	}
	if p.cur.Type == '=' {
		p.advance()
		arg, err := p.parseDefArg()
		if err != nil {
			return nil, err
		}
		return makeDefElem(label, arg), nil
	}
	return makeDefElem(label, nil), nil
}

// parseDefArg parses def_arg:
//
//	func_type | reserved_keyword | qual_all_Op | NumericOnly | Sconst | NONE
func (p *Parser) parseDefArg() (nodes.Node, error) {
	if p.cur.Type == NONE {
		p.advance()
		return &nodes.String{Str: "none"}, nil
	}
	if p.cur.Type == SCONST {
		s := p.cur.Str
		p.advance()
		return &nodes.String{Str: s}, nil
	}
	if p.cur.Type == ICONST || p.cur.Type == FCONST {
		return p.parseNumericOnly(), nil
	}
	if (p.cur.Type == '+' || p.cur.Type == '-') && (p.peekNext().Type == ICONST || p.peekNext().Type == FCONST) {
		return p.parseNumericOnly(), nil
	}
	if p.cur.Type == OPERATOR && p.peekNext().Type == '(' {
		return p.parseQualAllOp()
	}
	if p.cur.Type == Op {
		op := p.cur.Str
		p.advance()
		return &nodes.List{Items: []nodes.Node{&nodes.String{Str: op}}}, nil
	}
	switch p.cur.Type {
	case '*', '/', '%', '^', '<', '>', '=', LESS_EQUALS, GREATER_EQUALS, NOT_EQUALS:
		opStr, _ := p.parseMathOp()
		return &nodes.List{Items: []nodes.Node{&nodes.String{Str: opStr}}}, nil
	}
	if p.isReservedKeyword() {
		s := p.cur.Str
		p.advance()
		return &nodes.String{Str: s}, nil
	}
	tn, err := p.parseFuncType()
	if err != nil {
		return nil, err
	}
	return tn, nil
}

func (p *Parser) parseQualAllOp() (nodes.Node, error) {
	if p.cur.Type == OPERATOR {
		p.advance()
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		op, err := p.parseAnyOperator()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return op, nil
	}
	opStr, err := p.parseAllOp()
	if err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{&nodes.String{Str: opStr}}}, nil
}

func (p *Parser) isReservedKeyword() bool {
	if kw := LookupKeyword(p.cur.Str); kw != nil && kw.Token == p.cur.Type {
		return kw.Category == ReservedKeyword
	}
	return false
}

// ---------------------------------------------------------------------------
// old_aggr_definition / old_aggr_list / old_aggr_elem
// ---------------------------------------------------------------------------

func (p *Parser) parseOldAggrDefinition() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	list, err := p.parseOldAggrList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return list, nil
}

func (p *Parser) parseOldAggrList() (*nodes.List, error) {
	elem, err := p.parseOldAggrElem()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{elem}
	for p.cur.Type == ',' {
		p.advance()
		elem, err := p.parseOldAggrElem()
		if err != nil {
			return nil, err
		}
		items = append(items, elem)
	}
	return &nodes.List{Items: items}, nil
}

func (p *Parser) parseOldAggrElem() (*nodes.DefElem, error) {
	// old_aggr_elem: IDENT '=' def_arg. Reject punctuation up front so that
	// "CREATE AGGREGATE b() (...)" reports the ")" token like gram.y does,
	// instead of taking ")" as the element name and failing at the next "(".
	if !p.isColLabel() {
		return nil, p.syntaxErrorAtCur()
	}
	name := p.cur.Str
	p.advance()
	if _, err := p.expect('='); err != nil {
		return nil, err
	}
	arg, err := p.parseDefArg()
	if err != nil {
		return nil, err
	}
	return makeDefElem(name, arg), nil
}

// ---------------------------------------------------------------------------
// aggr_args_list helper and makeOrderedSetArgs
// ---------------------------------------------------------------------------

// parseAggrArgsList parses aggr_args_list: aggr_arg (',' aggr_arg)*.
//
// gram.y requires at least one aggr_arg, so "DROP AGGREGATE b()" is a syntax
// error at the ")" token; "b(*)" is the no-argument form.
func (p *Parser) parseAggrArgsList() (*nodes.List, error) {
	var items []nodes.Node
	for {
		arg, err := p.parseFuncArg()
		if err != nil {
			return nil, err
		}
		items = append(items, arg)
		if p.cur.Type != ',' {
			return &nodes.List{Items: items}, nil
		}
		p.advance()
	}
}

// makeOrderedSetArgs joins an ordered-set aggregate's direct and aggregated
// arguments into one list, with the number of direct ones.
//
// A VARIADIC last direct argument followed by one VARIADIC aggregated
// argument of the same type stands for one argument list, as in
// PostgreSQL's makeOrderedSetArgs (src/backend/parser/gram.y), so the
// aggregated one is dropped. PostgreSQL refuses every other aggregated
// list after a VARIADIC direct argument; Redshift documents no ordered-set
// CREATE AGGREGATE, so those lists stay accepted as before.
func makeOrderedSetArgs(directArgs *nodes.List, orderedArgs *nodes.List) *nodes.List {
	combined := make([]nodes.Node, 0)
	if directArgs != nil {
		combined = append(combined, directArgs.Items...)
	}
	directCount := 0
	if directArgs != nil {
		directCount = len(directArgs.Items)
	}
	if duplicatesVariadic(directArgs, orderedArgs) {
		orderedArgs = nil
	}
	if orderedArgs != nil {
		combined = append(combined, orderedArgs.Items...)
	}
	return &nodes.List{Items: []nodes.Node{
		&nodes.List{Items: combined},
		&nodes.Integer{Ival: int64(directCount)},
	}}
}

// duplicatesVariadic reports whether the aggregated arguments are one
// VARIADIC argument written as the VARIADIC last direct argument is.
func duplicatesVariadic(directArgs, orderedArgs *nodes.List) bool {
	if directArgs == nil || orderedArgs == nil || len(directArgs.Items) == 0 || len(orderedArgs.Items) != 1 {
		return false
	}
	lastd, ok1 := directArgs.Items[len(directArgs.Items)-1].(*nodes.FunctionParameter)
	firsto, ok2 := orderedArgs.Items[0].(*nodes.FunctionParameter)
	if !ok1 || !ok2 || lastd.Mode != nodes.FUNC_PARAM_VARIADIC || firsto.Mode != nodes.FUNC_PARAM_VARIADIC {
		return false
	}
	return equalTypeNames(lastd.ArgType, firsto.ArgType)
}

// equalTypeNames reports whether two type names are written alike, as
// equal() compares them: name, SETOF, %TYPE, modifiers and array bounds,
// not where they were written.
//
// pg: src/backend/nodes/equalfuncs.c — _equalTypeName
func equalTypeNames(a, b *nodes.TypeName) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.TypeOid == b.TypeOid && a.Setof == b.Setof && a.PctType == b.PctType && a.Typemod == b.Typemod &&
		equalNodeLists(a.Names, b.Names) && equalNodeLists(a.Typmods, b.Typmods) && equalNodeLists(a.ArrayBounds, b.ArrayBounds)
}

// equalNodeLists compares the names, constants and column references a type
// name is written with, by value.
func equalNodeLists(a, b *nodes.List) bool {
	var x, y []nodes.Node
	if a != nil {
		x = a.Items
	}
	if b != nil {
		y = b.Items
	}
	return slices.EqualFunc(x, y, equalTypeNamePart)
}

// equalTypeNamePart compares one part of a type name.
func equalTypeNamePart(a, b nodes.Node) bool {
	switch a := a.(type) {
	case *nodes.String:
		b, ok := b.(*nodes.String)
		return ok && a.Str == b.Str
	case *nodes.Integer:
		b, ok := b.(*nodes.Integer)
		return ok && a.Ival == b.Ival
	case *nodes.Float:
		b, ok := b.(*nodes.Float)
		return ok && a.Fval == b.Fval
	case *nodes.A_Const:
		b, ok := b.(*nodes.A_Const)
		return ok && a.Isnull == b.Isnull && equalTypeNamePart(a.Val, b.Val)
	case *nodes.ColumnRef:
		b, ok := b.(*nodes.ColumnRef)
		return ok && equalNodeLists(a.Fields, b.Fields)
	case nil:
		return b == nil
	}
	return false
}

func (p *Parser) parseTableFuncElementList() (*nodes.List, error) {
	elem, err := p.parseTableFuncElement()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{elem}
	for p.cur.Type == ',' {
		p.advance()
		elem, err := p.parseTableFuncElement()
		if err != nil {
			return nil, err
		}
		items = append(items, elem)
	}
	return &nodes.List{Items: items}, nil
}

// ---------------------------------------------------------------------------
// CreateOpClassStmt
// ---------------------------------------------------------------------------

func (p *Parser) parseCreateOpClassStmt(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume CLASS
	opclassname, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}
	isDefault := false
	if p.cur.Type == DEFAULT {
		p.advance()
		isDefault = true
	}
	if _, err := p.expect(FOR); err != nil {
		return nil, err
	}
	if _, err := p.expect(TYPE_P); err != nil {
		return nil, err
	}
	datatype, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(USING); err != nil {
		return nil, err
	}
	amname, err := p.parseName()
	if err != nil {
		return nil, err
	}
	var opfamilyname *nodes.List
	if p.cur.Type == FAMILY {
		p.advance()
		opfamilyname, err = p.parseAnyName()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(AS); err != nil {
		return nil, err
	}
	items, err := p.parseOpclassItemList()
	if err != nil {
		return nil, err
	}
	return &nodes.CreateOpClassStmt{
		Opclassname:  opclassname,
		IsDefault:    isDefault,
		Datatype:     datatype,
		Amname:       amname,
		Opfamilyname: opfamilyname,
		Items:        items,
		Loc:          nodes.Loc{Start: stmtLoc, End: p.prev.End},
	}, nil
}

func (p *Parser) parseOpclassItemList() (*nodes.List, error) {
	item, err := p.parseOpclassItem()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{item}
	for p.cur.Type == ',' {
		p.advance()
		item, err := p.parseOpclassItem()
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return &nodes.List{Items: items}, nil
}

func (p *Parser) parseOpclassItem() (nodes.Node, error) {
	itemLoc := p.pos()
	switch p.cur.Type {
	case OPERATOR:
		p.advance()
		numTok, err := p.expect(ICONST)
		if err != nil {
			return nil, err
		}
		number := int(numTok.Ival)
		opname, err := p.parseAnyOperator()
		if err != nil {
			return nil, err
		}
		var owa *nodes.ObjectWithArgs
		if p.cur.Type == '(' {
			argtypes, err := p.parseOperArgtypes()
			if err != nil {
				return nil, err
			}
			owa = &nodes.ObjectWithArgs{Objname: opname, Objargs: argtypes}
		} else {
			owa = &nodes.ObjectWithArgs{Objname: opname}
		}
		orderFamily, err := p.parseOpclassPurpose()
		if err != nil {
			return nil, err
		}
		if p.cur.Type == RECHECK {
			p.advance()
		}
		return &nodes.CreateOpClassItem{
			Itemtype:    nodes.OPCLASS_ITEM_OPERATOR,
			Name:        owa,
			Number:      number,
			OrderFamily: orderFamily,
			Loc:         nodes.Loc{Start: itemLoc, End: p.prev.End},
		}, nil
	case FUNCTION:
		p.advance()
		numTok, err := p.expect(ICONST)
		if err != nil {
			return nil, err
		}
		number := int(numTok.Ival)
		// If '(' immediately after Iconst, it's '(' type_list ')' function_with_argtypes
		var classArgs *nodes.List
		if p.cur.Type == '(' {
			p.advance()
			var err error
			classArgs, err = p.parseTypeList()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
		}
		fwa, err := p.parseFunctionWithArgtypes()
		if err != nil {
			return nil, err
		}
		return &nodes.CreateOpClassItem{
			Itemtype:  nodes.OPCLASS_ITEM_FUNCTION,
			Name:      fwa,
			Number:    number,
			ClassArgs: classArgs,
			Loc:       nodes.Loc{Start: itemLoc, End: p.prev.End},
		}, nil
	case STORAGE:
		p.advance()
		storedtype, err := p.parseTypename()
		if err != nil {
			return nil, err
		}
		return &nodes.CreateOpClassItem{
			Itemtype:   nodes.OPCLASS_ITEM_STORAGETYPE,
			Storedtype: storedtype,
			Loc:        nodes.Loc{Start: itemLoc, End: p.prev.End},
		}, nil
	// exhaustive: gram.y:6579 — opclass_item enumerates OPERATOR /
	// FUNCTION / STORAGE only. Unknown item kind in a CREATE OPERATOR
	// CLASS body must raise here so callers don't append nil into the
	// item list.
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

func (p *Parser) parseOpclassPurpose() (*nodes.List, error) {
	if p.cur.Type != FOR {
		return nil, nil
	}
	p.advance()
	if p.cur.Type == SEARCH {
		p.advance()
		return nil, nil
	}
	if _, err := p.expect(ORDER); err != nil {
		return nil, err
	}
	if _, err := p.expect(BY); err != nil {
		return nil, err
	}
	name, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}
	return name, nil
}

// ---------------------------------------------------------------------------
// Helper functions that define.go needs
// ---------------------------------------------------------------------------

// parseAggrArgs parses aggregate arguments.
func (p *Parser) parseAggrArgs() (*nodes.List, error) {
	if p.cur.Type != '(' {
		return nil, nil
	}
	p.advance()
	if p.cur.Type == '*' {
		p.advance()
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return &nodes.List{Items: []nodes.Node{nil, &nodes.Integer{Ival: -1}}}, nil
	}
	if p.cur.Type == ORDER {
		p.advance()
		if _, err := p.expect(BY); err != nil {
			return nil, err
		}
		args, err := p.parseAggrArgsList()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return &nodes.List{Items: []nodes.Node{args, &nodes.Integer{Ival: 0}}}, nil
	}
	args, err := p.parseAggrArgsList()
	if err != nil {
		return nil, err
	}
	if p.cur.Type == ORDER {
		p.advance()
		if _, err := p.expect(BY); err != nil {
			return nil, err
		}
		orderedArgs, err := p.parseAggrArgsList()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return makeOrderedSetArgs(args, orderedArgs), nil
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{args, &nodes.Integer{Ival: -1}}}, nil
}

// parseTableFuncElement parses: ColId Typename opt_collate_clause
func (p *Parser) parseTableFuncElement() (*nodes.ColumnDef, error) {
	start := p.pos()
	colname, err := p.parseColId()
	if err != nil {
		return nil, err
	}
	typename, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	coldef := &nodes.ColumnDef{
		Colname:  colname,
		TypeName: typename,
		IsLocal:  true,
		Loc:      nodes.NoLoc(),
	}
	if p.cur.Type == COLLATE {
		p.advance()
		collname, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		coldef.CollClause = &nodes.CollateClause{
			Collname: collname,
			Loc:      nodes.NoLoc(),
		}
	}
	coldef.Loc = nodes.Loc{Start: start, End: p.prev.End}
	return coldef, nil
}

// parseOperArgtypes parses oper_argtypes: '(' Typename ',' Typename ')' etc.
func (p *Parser) parseOperArgtypes() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	if p.cur.Type == NONE {
		p.advance()
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		right, err := p.parseTypename()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return &nodes.List{Items: []nodes.Node{nil, right}}, nil
	}
	left, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	if p.cur.Type == ')' && !p.collectMode() {
		// gram.y's '(' Typename ')' alternative raises "missing argument"
		// at the ')': a unary operator names NONE for its missing side.
		return nil, &ParseError{Message: "missing argument", Position: p.cur.Loc}
	}
	if _, err := p.expect(','); err != nil {
		return nil, err
	}
	if p.cur.Type == NONE {
		p.advance()
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return &nodes.List{Items: []nodes.Node{left, nil}}, nil
	}
	right, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{left, right}}, nil
}

// parseFunctionWithArgtypes parses function_with_argtypes.
func (p *Parser) parseFunctionWithArgtypes() (*nodes.ObjectWithArgs, error) {
	funcname, err := p.parseFuncName()
	if err != nil {
		return nil, err
	}
	if p.cur.Type == '(' {
		p.advance()
		if p.cur.Type == ')' {
			p.advance()
			return &nodes.ObjectWithArgs{Objname: funcname, Objargs: nil}, nil
		}
		args, err := p.parseFuncArgsList()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		argtypes := extractArgTypes(args)
		return &nodes.ObjectWithArgs{Objname: funcname, Objargs: argtypes}, nil
	}
	return &nodes.ObjectWithArgs{Objname: funcname, ArgsUnspecified: true}, nil
}

// parseFuncArgsList parses func_args_list.
//
//	func_args_list: func_arg | func_args_list ',' func_arg
func (p *Parser) parseFuncArgsList() (*nodes.List, error) {
	var items []nodes.Node
	for {
		arg, err := p.parseFuncArg()
		if err != nil {
			return nil, err
		}
		items = append(items, arg)
		if p.cur.Type != ',' {
			return &nodes.List{Items: items}, nil
		}
		p.advance()
	}
}

// extractArgTypes extracts TypeName nodes from a list of FunctionParameter.
func extractArgTypes(args *nodes.List) *nodes.List {
	if args == nil {
		return nil
	}
	var types []nodes.Node
	for _, item := range args.Items {
		if fp, ok := item.(*nodes.FunctionParameter); ok {
			if fp.Mode == nodes.FUNC_PARAM_OUT || fp.Mode == nodes.FUNC_PARAM_TABLE {
				continue
			}
			types = append(types, fp.ArgType)
		}
	}
	if len(types) == 0 {
		return nil
	}
	return &nodes.List{Items: types}
}

// parseAlterDefaultPrivilegesStmt parses ALTER DEFAULT PRIVILEGES ...
// ALTER has already been consumed. Current token is DEFAULT.
// stmtLoc is the byte offset of ALTER.
func (p *Parser) parseAlterDefaultPrivilegesStmt(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume DEFAULT
	if _, err := p.expect(PRIVILEGES); err != nil {
		return nil, err
	}
	var optItems []nodes.Node
	for {
		if p.cur.Type == IN_P {
			p.advance()
			if _, err := p.expect(SCHEMA); err != nil {
				return nil, err
			}
			names, err := p.parseNameList()
			if err != nil {
				return nil, err
			}
			optItems = append(optItems, &nodes.DefElem{Defname: "schemas", Arg: names, Loc: nodes.NoLoc()})
		} else if p.cur.Type == FOR {
			// DefACLOption: FOR ROLE role_list | FOR USER role_list
			p.advance()
			if p.collectMode() {
				p.addTokenCandidate(ROLE)
				p.addTokenCandidate(USER)
				return nil, errCollecting
			}
			if p.cur.Type != ROLE && p.cur.Type != USER {
				return nil, p.syntaxErrorAtCur()
			}
			p.advance()
			roles, err := p.parseRoleList()
			if err != nil {
				return nil, err
			}
			optItems = append(optItems, &nodes.DefElem{Defname: "roles", Arg: roles, Loc: nodes.NoLoc()})
		} else {
			break
		}
	}
	var options *nodes.List
	if len(optItems) > 0 {
		options = &nodes.List{Items: optItems}
	}
	// DefACLAction: GRANT ... | REVOKE ...
	var action *nodes.GrantStmt
	var err error
	switch p.cur.Type {
	case GRANT:
		p.advance()
		action, err = p.parseDefACLGrantAction()
	case REVOKE:
		p.advance()
		action, err = p.parseDefACLRevokeAction()
	default:
		if p.collectMode() {
			for _, t := range []int{IN_P, FOR, GRANT, REVOKE} {
				p.addTokenCandidate(t)
			}
			return nil, errCollecting
		}
		err = p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	return &nodes.AlterDefaultPrivilegesStmt{Options: options, Action: action, Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End}}, nil
}

func (p *Parser) parseDefACLGrantAction() (*nodes.GrantStmt, error) {
	privs, err := p.parsePrivileges()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(ON); err != nil {
		return nil, err
	}
	objtype, err := p.parseDefACLPrivilegeTarget()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(TO); err != nil {
		return nil, err
	}
	grantees, err := p.parseGranteeList()
	if err != nil {
		return nil, err
	}
	grantOption := false
	if p.cur.Type == WITH {
		p.advance()
		if _, err := p.expect(GRANT); err != nil {
			return nil, err
		}
		if _, err := p.expect(OPTION); err != nil {
			return nil, err
		}
		grantOption = true
	}
	// DefACLAction has no opt_granted_by, unlike GrantStmt and RevokeStmt:
	// neither PostgreSQL's gram.y nor Redshift's ALTER DEFAULT PRIVILEGES
	// (https://docs.aws.amazon.com/redshift/latest/dg/r_ALTER_DEFAULT_PRIVILEGES.html)
	// takes GRANTED BY.
	return &nodes.GrantStmt{
		IsGrant: true, Privileges: privs, Targtype: nodes.ACL_TARGET_DEFAULTS,
		Objtype: nodes.ObjectType(objtype), Grantees: grantees,
		GrantOption: grantOption,
	}, nil
}

func (p *Parser) parseDefACLRevokeAction() (*nodes.GrantStmt, error) {
	grantOption := false
	if p.cur.Type == GRANT {
		p.advance()
		if _, err := p.expect(OPTION); err != nil {
			return nil, err
		}
		if _, err := p.expect(FOR); err != nil {
			return nil, err
		}
		grantOption = true
	}
	privs, err := p.parsePrivileges()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(ON); err != nil {
		return nil, err
	}
	objtype, err := p.parseDefACLPrivilegeTarget()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(FROM); err != nil {
		return nil, err
	}
	grantees, err := p.parseGranteeList()
	if err != nil {
		return nil, err
	}
	behavior := p.parseOptDropBehavior()
	return &nodes.GrantStmt{
		IsGrant: false, GrantOption: grantOption, Privileges: privs,
		Targtype: nodes.ACL_TARGET_DEFAULTS, Objtype: nodes.ObjectType(objtype),
		Grantees: grantees, Behavior: nodes.DropBehavior(behavior),
	}, nil
}

// parseDefACLPrivilegeTarget parses defacl_privilege_target, with
// Redshift's PROCEDURES.
func (p *Parser) parseDefACLPrivilegeTarget() (int, error) {
	targets := map[int]nodes.ObjectType{
		TABLES: nodes.OBJECT_TABLE, FUNCTIONS: nodes.OBJECT_FUNCTION,
		PROCEDURES: nodes.OBJECT_PROCEDURE,
	}
	if p.collectMode() {
		for _, t := range []int{TABLES, FUNCTIONS, PROCEDURES} {
			p.addTokenCandidate(t)
		}
		return 0, errCollecting
	}
	objtype, ok := targets[p.cur.Type]
	if !ok {
		return 0, p.syntaxErrorAtCur()
	}
	p.advance()
	return int(objtype), nil
}

// parseAlterOperatorStmt parses ALTER OPERATOR ...
// ALTER has already been consumed. Current token is OPERATOR.
func (p *Parser) parseAlterOperatorStmt(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume OPERATOR
	if p.cur.Type == CLASS {
		// ALTER OPERATOR CLASS ... (SET SCHEMA, OWNER or RENAME)
		p.advance()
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
		objtype := nodes.OBJECT_OPCLASS
		object := &nodes.List{Items: append([]nodes.Node{&nodes.String{Str: amName}}, names.Items...)}
		if p.cur.Type == SET {
			// SET leads only SET SCHEMA here.
			p.advance()
			if _, err := p.expect(SCHEMA); err != nil {
				return nil, err
			}
			newschema, err := p.parseName()
			if err != nil {
				return nil, err
			}
			return &nodes.AlterObjectSchemaStmt{ObjectType: objtype, Object: object, Newschema: newschema}, nil
		}
		if p.cur.Type == OWNER {
			p.advance()
			if _, err := p.expect(TO); err != nil {
				return nil, err
			}
			roleSpec, err := p.parseRoleSpec()
			if err != nil {
				return nil, err
			}
			return &nodes.AlterOwnerStmt{ObjectType: objtype, Object: object, Newowner: roleSpec}, nil
		}
		if p.cur.Type == RENAME {
			p.advance()
			if _, err := p.expect(TO); err != nil {
				return nil, err
			}
			newname, err := p.parseName()
			if err != nil {
				return nil, err
			}
			return &nodes.RenameStmt{RenameType: objtype, Object: object, Newname: newname}, nil
		}
		if p.collectMode() {
			p.addTokenCandidate(OWNER)
			p.addTokenCandidate(RENAME)
			return nil, errCollecting
		}
		return nil, p.syntaxErrorAtCur()
	}
	// Plain ALTER OPERATOR op_with_argtypes ...
	opname, err := p.parseAnyOperator()
	if err != nil {
		return nil, err
	}
	operArgs, err := p.parseOperArgtypes()
	if err != nil {
		return nil, err
	}
	owa := &nodes.ObjectWithArgs{Objname: opname, Objargs: operArgs}

	switch p.cur.Type {
	case SET:
		next := p.peekNext()
		if next.Type == SCHEMA {
			p.advance()
			p.advance()
			newschema, err := p.parseName()
			if err != nil {
				return nil, err
			}
			return &nodes.AlterObjectSchemaStmt{
				ObjectType: nodes.OBJECT_OPERATOR,
				Object:     owa,
				Newschema:  newschema,
			}, nil
		}
		// ALTER OPERATOR op SET (operator_def_list)
		p.advance() // consume SET
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		opts, err := p.parseOperatorDefList()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return &nodes.AlterOperatorStmt{
			Opername: owa,
			Options:  opts,
			Loc:      nodes.Loc{Start: stmtLoc, End: p.prev.End},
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
			ObjectType: nodes.OBJECT_OPERATOR,
			Object:     owa,
			Newowner:   roleSpec,
		}, nil
	default:
		if p.collectMode() {
			p.addTokenCandidate(SET)
			p.addTokenCandidate(OWNER)
			return nil, errCollecting
		}
		return nil, p.syntaxErrorAtCur()
	}
}

// parseOperatorDefList parses: operator_def_elem (',' operator_def_elem)*
func (p *Parser) parseOperatorDefList() (*nodes.List, error) {
	elem, err := p.parseOperatorDefElem()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{elem}
	for p.cur.Type == ',' {
		p.advance()
		elem, err := p.parseOperatorDefElem()
		if err != nil {
			return nil, err
		}
		items = append(items, elem)
	}
	return &nodes.List{Items: items}, nil
}

func (p *Parser) parseOperatorDefElem() (*nodes.DefElem, error) {
	label, err := p.parseColLabel()
	if err != nil {
		return nil, err
	}
	if p.cur.Type == '=' {
		p.advance()
		if p.cur.Type == NONE {
			p.advance()
			return &nodes.DefElem{Defname: label, Loc: nodes.NoLoc()}, nil
		}
		arg, err := p.parseDefArg()
		if err != nil {
			return nil, err
		}
		return &nodes.DefElem{Defname: label, Arg: arg, Loc: nodes.NoLoc()}, nil
	}
	return &nodes.DefElem{Defname: label, Loc: nodes.NoLoc()}, nil
}

// parseCreateConversionStmt parses CREATE [DEFAULT] CONVERSION.
// CREATE has already been consumed. Current token is DEFAULT or CONVERSION_P.
//
// Ref: https://www.postgresql.org/docs/17/sql-createconversion.html
//
//	CREATE [ DEFAULT ] CONVERSION name
//	    FOR source_encoding TO dest_encoding FROM function_name
func (p *Parser) parseCreateConversionStmt(isDef bool, stmtLoc int) (nodes.Node, error) {
	if _, err := p.expect(CONVERSION_P); err != nil {
		return nil, err
	}

	convName, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(FOR); err != nil {
		return nil, err
	}
	srcEnc := p.cur.Str
	if _, err := p.expect(SCONST); err != nil {
		return nil, err
	}
	if _, err := p.expect(TO); err != nil {
		return nil, err
	}
	dstEnc := p.cur.Str
	if _, err := p.expect(SCONST); err != nil {
		return nil, err
	}
	if _, err := p.expect(FROM); err != nil {
		return nil, err
	}
	funcName, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}

	return &nodes.CreateConversionStmt{
		ConversionName:  convName,
		ForEncodingName: srcEnc,
		ToEncodingName:  dstEnc,
		FuncName:        funcName,
		Def:             isDef,
		Loc:             nodes.Loc{Start: stmtLoc, End: p.prev.End},
	}, nil
}
