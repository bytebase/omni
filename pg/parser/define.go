package parser

import (
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// ---------------------------------------------------------------------------
// DefineStmt: CREATE AGGREGATE / OPERATOR / TYPE / TEXT SEARCH / COLLATION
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
	if p.cur.Type == FAMILY {
		return p.parseCreateOpFamilyStmt(stmtLoc)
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

// parseDefineStmtType parses CREATE TYPE ...
// CREATE has already been consumed. Current token is TYPE.
// stmtLoc is the byte offset of CREATE.
func (p *Parser) parseDefineStmtType(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume TYPE
	typeStart := p.pos()
	typeName, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}
	typeLoc := nodes.Loc{Start: typeStart, End: p.prev.End}

	switch p.cur.Type {
	case AS:
		p.advance()
		switch p.cur.Type {
		case ENUM_P:
			p.advance()
			if _, err := p.expect('('); err != nil {
				return nil, err
			}
			vals, err := p.parseOptEnumValList()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			return &nodes.CreateEnumStmt{TypeName: typeName, Vals: vals, Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End}}, nil
		case RANGE:
			p.advance()
			params, err := p.parseDefinition()
			if err != nil {
				return nil, err
			}
			return &nodes.CreateRangeStmt{TypeName: typeName, Params: params, Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End}}, nil
		default:
			// CompositeTypeStmt
			if _, err := p.expect('('); err != nil {
				return nil, err
			}
			var coldeflist *nodes.List
			if p.cur.Type != ')' {
				coldeflist, err = p.parseTableFuncElementList()
				if err != nil {
					return nil, err
				}
			}
			if _, err := p.expect(')'); err != nil {
				return nil, err
			}
			return &nodes.CompositeTypeStmt{
				Typevar:    makeRangeVarFromAnyName(typeName, typeLoc),
				Coldeflist: coldeflist,
				Loc:        nodes.Loc{Start: stmtLoc, End: p.prev.End},
			}, nil
		}
	case '(':
		def, err := p.parseDefinition()
		if err != nil {
			return nil, err
		}
		return &nodes.DefineStmt{Kind: nodes.OBJECT_TYPE, Defnames: typeName, Definition: def, Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End}}, nil
	default:
		return &nodes.DefineStmt{Kind: nodes.OBJECT_TYPE, Defnames: typeName, Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End}}, nil
	}
}

// parseDefineStmtTextSearch parses CREATE TEXT SEARCH ...
// CREATE has already been consumed. Current token is TEXT.
// stmtLoc is the byte offset of CREATE.
func (p *Parser) parseDefineStmtTextSearch(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume TEXT
	if _, err := p.expect(SEARCH); err != nil {
		return nil, err
	}
	var kind nodes.ObjectType
	switch p.cur.Type {
	case PARSER:
		kind = nodes.OBJECT_TSPARSER
	case DICTIONARY:
		kind = nodes.OBJECT_TSDICTIONARY
	case TEMPLATE:
		kind = nodes.OBJECT_TSTEMPLATE
	case CONFIGURATION:
		kind = nodes.OBJECT_TSCONFIGURATION
	default:
		return nil, p.syntaxErrorAtCur()
	}
	p.advance()
	defnames, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}
	def, err := p.parseDefinition()
	if err != nil {
		return nil, err
	}
	return &nodes.DefineStmt{Kind: kind, Defnames: defnames, Definition: def, Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End}}, nil
}

// parseDefineStmtCollation parses CREATE COLLATION ...
// CREATE has already been consumed. Current token is COLLATION.
// stmtLoc is the byte offset of CREATE.
func (p *Parser) parseDefineStmtCollation(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume COLLATION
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
	defnames, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}
	if p.cur.Type == FROM {
		p.advance()
		fromName, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		return &nodes.DefineStmt{
			Kind:        nodes.OBJECT_COLLATION,
			Defnames:    defnames,
			Definition:  &nodes.List{Items: []nodes.Node{makeDefElem("from", fromName)}},
			IfNotExists: ifNotExists,
			Loc:         nodes.Loc{Start: stmtLoc, End: p.prev.End},
		}, nil
	}
	def, err := p.parseDefinition()
	if err != nil {
		return nil, err
	}
	return &nodes.DefineStmt{
		Kind:        nodes.OBJECT_COLLATION,
		Defnames:    defnames,
		Definition:  def,
		IfNotExists: ifNotExists,
		Loc:         nodes.Loc{Start: stmtLoc, End: p.prev.End},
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
	// qual_all_Op's MathOp (gram.y:16478) holds + and - too: a sign not
	// followed by a number, which NumericOnly took above, is an operator.
	if opStr, ok := p.parseMathOp(); ok {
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
		arg, err := p.parseAggrArg()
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

// parseAggrArg parses aggr_arg: a func_arg that is no output argument.
//
// pg: src/backend/parser/gram.y — aggr_arg
func (p *Parser) parseAggrArg() (*nodes.FunctionParameter, error) {
	arg, err := p.parseFuncArg()
	if err != nil {
		return nil, err
	}
	switch arg.Mode {
	case nodes.FUNC_PARAM_DEFAULT, nodes.FUNC_PARAM_IN, nodes.FUNC_PARAM_VARIADIC:
		return arg, nil
	}
	return nil, &ParseError{Code: "0A000", Message: "aggregates cannot have output arguments", Position: arg.Loc.Start}
}

// makeOrderedSetArgs joins an ordered-set aggregate's direct and aggregated
// arguments into one list, with the number of direct ones. A VARIADIC last
// direct argument must be followed by one VARIADIC aggregated argument of
// the same type, which stands for the same arguments and is dropped.
//
// pg: src/backend/parser/gram.y — makeOrderedSetArgs
func makeOrderedSetArgs(directArgs *nodes.List, orderedArgs *nodes.List) (*nodes.List, error) {
	lastd := directArgs.Items[len(directArgs.Items)-1].(*nodes.FunctionParameter)
	if lastd.Mode == nodes.FUNC_PARAM_VARIADIC {
		firsto := orderedArgs.Items[0].(*nodes.FunctionParameter)
		if len(orderedArgs.Items) != 1 || firsto.Mode != nodes.FUNC_PARAM_VARIADIC || !equalTypeNames(lastd.ArgType, firsto.ArgType) {
			return nil, &ParseError{Code: "0A000", Message: "an ordered-set aggregate with a VARIADIC direct argument must have one VARIADIC aggregated argument of the same data type", Position: firsto.Loc.Start}
		}
		orderedArgs = nil
	}
	combined := slices.Clone(directArgs.Items)
	if orderedArgs != nil {
		combined = append(combined, orderedArgs.Items...)
	}
	return &nodes.List{Items: []nodes.Node{
		&nodes.List{Items: combined},
		&nodes.Integer{Ival: int64(len(directArgs.Items))},
	}}, nil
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

// ---------------------------------------------------------------------------
// TableFuncElementList (for CompositeTypeStmt)
// parseTableFuncElement is in alter_misc.go
// ---------------------------------------------------------------------------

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

// isRecheckKeyword reports whether the current token is RECHECK as
// PostgreSQL 17 lexed it, an unreserved keyword: the word unquoted, in any
// case. PostgreSQL 18 removed the keyword, so the lexer reads it as an
// identifier, which a quoted "recheck" also is.
func (p *Parser) isRecheckKeyword() bool {
	return p.cur.Type == IDENT && strings.EqualFold(p.source[p.cur.Loc:p.cur.End], "recheck")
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
		// PostgreSQL 18's opclass_item ends at opclass_purpose (gram.y:6698
		// at REL_18_7); 17's ended with opt_recheck, which it read and ignored.
		if p.before(18) && p.isRecheckKeyword() {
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
// CreateOpFamilyStmt
// ---------------------------------------------------------------------------

func (p *Parser) parseCreateOpFamilyStmt(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume FAMILY
	opfamilyname, err := p.parseAnyName()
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
	return &nodes.CreateOpFamilyStmt{Opfamilyname: opfamilyname, Amname: amname, Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End}}, nil
}

// ---------------------------------------------------------------------------
// AlterOpFamilyStmt (ADD/DROP items)
// This handles ALTER OPERATOR FAMILY name USING name ADD/DROP ...
// which is distinct from the ALTER ... SET SCHEMA / OWNER / RENAME
// handled by alter_misc.go's parseAlterOperatorClassOrFamily.
// ---------------------------------------------------------------------------

func (p *Parser) parseAlterOpFamilyAddDrop(names *nodes.List, amname string, stmtLoc int) (nodes.Node, error) {
	if p.cur.Type == ADD_P {
		p.advance()
		items, err := p.parseOpclassItemList()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterOpFamilyStmt{
			Opfamilyname: names,
			Amname:       amname,
			IsDrop:       false,
			Items:        items,
			Loc:          nodes.Loc{Start: stmtLoc, End: p.prev.End},
		}, nil
	}
	if _, err := p.expect(DROP); err != nil {
		return nil, err
	}
	items, err := p.parseOpclassDropList()
	if err != nil {
		return nil, err
	}
	return &nodes.AlterOpFamilyStmt{
		Opfamilyname: names,
		Amname:       amname,
		IsDrop:       true,
		Items:        items,
		Loc:          nodes.Loc{Start: stmtLoc, End: p.prev.End},
	}, nil
}

func (p *Parser) parseOpclassDropList() (*nodes.List, error) {
	item, err := p.parseOpclassDrop()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{item}
	for p.cur.Type == ',' {
		p.advance()
		item, err := p.parseOpclassDrop()
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return &nodes.List{Items: items}, nil
}

func (p *Parser) parseOpclassDrop() (nodes.Node, error) {
	itemLoc := p.pos()
	var itemtype int
	switch p.cur.Type {
	case OPERATOR:
		itemtype = nodes.OPCLASS_ITEM_OPERATOR
	case FUNCTION:
		itemtype = nodes.OPCLASS_ITEM_FUNCTION
	// exhaustive: gram.y:6703 — opclass_drop enumerates OPERATOR and
	// FUNCTION only. Unknown item kind in ALTER OPERATOR FAMILY ... DROP
	// must raise so callers don't append nil into the drop-item list.
	default:
		return nil, p.syntaxErrorAtCur()
	}
	p.advance()
	numTok, err := p.expect(ICONST)
	if err != nil {
		return nil, err
	}
	number := int(numTok.Ival)
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	classArgs, err := p.parseTypeList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.CreateOpClassItem{
		Itemtype:  itemtype,
		Number:    number,
		ClassArgs: classArgs,
		Loc:       nodes.Loc{Start: itemLoc, End: p.prev.End},
	}, nil
}

// ---------------------------------------------------------------------------
// CreateStatsStmt
// ---------------------------------------------------------------------------

func (p *Parser) parseCreateStatsStmt(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume STATISTICS
	if p.cur.Type == IF_P {
		p.advance()
		if _, err := p.expect(NOT); err != nil {
			return nil, err
		}
		if _, err := p.expect(EXISTS); err != nil {
			return nil, err
		}
		defnames, err := p.parseAnyName()
		if err != nil {
			return nil, err
		}
		statTypes, err := p.parseOptStatNameList()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(ON); err != nil {
			return nil, err
		}
		exprs, err := p.parseStatsParams()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(FROM); err != nil {
			return nil, err
		}
		relations, err := p.parseStatsFromList()
		if err != nil {
			return nil, err
		}
		return &nodes.CreateStatsStmt{
			Defnames: defnames, StatTypes: statTypes,
			Exprs: exprs, Relations: relations, IfNotExists: true,
			Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End},
		}, nil
	}
	var defnames *nodes.List
	if p.cur.Type != ON && p.cur.Type != '(' {
		var err error
		defnames, err = p.parseAnyName()
		if err != nil {
			return nil, err
		}
	}
	statTypes, err := p.parseOptStatNameList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(ON); err != nil {
		return nil, err
	}
	exprs, err := p.parseStatsParams()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(FROM); err != nil {
		return nil, err
	}
	relations, err := p.parseStatsFromList()
	if err != nil {
		return nil, err
	}
	return &nodes.CreateStatsStmt{
		Defnames: defnames, StatTypes: statTypes,
		Exprs: exprs, Relations: relations, IfNotExists: false,
		Loc: nodes.Loc{Start: stmtLoc, End: p.prev.End},
	}, nil
}

// parseStatsFromList parses CreateStatsStmt's from_list, which needs at
// least one table_ref.
func (p *Parser) parseStatsFromList() (*nodes.List, error) {
	relations, err := p.parseFromList()
	if err != nil {
		return nil, err
	}
	if relations == nil {
		return nil, p.syntaxErrorAtCur()
	}
	return relations, nil
}

func (p *Parser) parseOptStatNameList() (*nodes.List, error) {
	if p.cur.Type != '(' {
		return nil, nil
	}
	p.advance()
	names, err := p.parseNameList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return names, nil
}

func (p *Parser) parseStatsParams() (*nodes.List, error) {
	param, err := p.parseStatsParam()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{param}
	for p.cur.Type == ',' {
		p.advance()
		param, err := p.parseStatsParam()
		if err != nil {
			return nil, err
		}
		items = append(items, param)
	}
	return &nodes.List{Items: items}, nil
}

func (p *Parser) parseStatsParam() (nodes.Node, error) {
	elemLoc := p.pos()
	if p.cur.Type == '(' {
		p.advance()
		expr, err := p.parseAExpr(0)
		if err != nil {
			return nil, err
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		return &nodes.StatsElem{Expr: expr, Loc: nodes.Loc{Start: elemLoc, End: p.prev.End}}, nil
	}
	if p.isColIdElemStart() {
		name, err := p.parseColId()
		if err != nil {
			return nil, err
		}
		return &nodes.StatsElem{Name: name, Loc: nodes.Loc{Start: elemLoc, End: p.prev.End}}, nil
	}
	expr, err := p.parseFuncExprWindowless()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, p.syntaxErrorAtCur()
	}
	return &nodes.StatsElem{Expr: expr, Loc: nodes.Loc{Start: elemLoc, End: p.prev.End}}, nil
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
		return makeOrderedSetArgs(args, orderedArgs)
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
		args, modesGiven, err := p.parseFuncArgsList()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		argtypes := extractArgTypes(args)
		return &nodes.ObjectWithArgs{Objname: funcname, Objargs: argtypes, ArgModesGiven: modesGiven}, nil
	}
	return &nodes.ObjectWithArgs{Objname: funcname, ArgsUnspecified: true}, nil
}

// parseFuncArgsList parses func_args_list, and reports whether an argument
// was written with an arg_class.
//
//	func_args_list: func_arg | func_args_list ',' func_arg
func (p *Parser) parseFuncArgsList() (*nodes.List, bool, error) {
	var items []nodes.Node
	modesGiven := false
	for {
		arg, modeGiven, err := p.parseFuncArgMode()
		if err != nil {
			return nil, false, err
		}
		items = append(items, arg)
		modesGiven = modesGiven || modeGiven
		if p.cur.Type != ',' {
			return &nodes.List{Items: items}, modesGiven, nil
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
	// DefACLAction has no opt_granted_by (gram.y:8130 at REL_18_7), unlike
	// GrantStmt and RevokeStmt.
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

// parseDefACLPrivilegeTarget parses defacl_privilege_target (gram.y:8176
// at REL_18_7), where PostgreSQL 18 added LARGE OBJECTS.
//
//	defacl_privilege_target:
//	    TABLES | FUNCTIONS | ROUTINES | SEQUENCES | TYPES_P | SCHEMAS
//	    | LARGE_P OBJECTS_P
func (p *Parser) parseDefACLPrivilegeTarget() (int, error) {
	targets := map[int]nodes.ObjectType{
		TABLES: nodes.OBJECT_TABLE, FUNCTIONS: nodes.OBJECT_FUNCTION,
		ROUTINES: nodes.OBJECT_FUNCTION, SEQUENCES: nodes.OBJECT_SEQUENCE,
		TYPES_P: nodes.OBJECT_TYPE, SCHEMAS: nodes.OBJECT_SCHEMA,
	}
	if p.collectMode() {
		for _, t := range []int{TABLES, FUNCTIONS, ROUTINES, SEQUENCES, TYPES_P, SCHEMAS, LARGE_P} {
			p.addTokenCandidate(t)
		}
		return 0, errCollecting
	}
	if p.cur.Type == LARGE_P {
		p.advance()
		if _, err := p.expect(OBJECTS_P); err != nil {
			return 0, err
		}
		return int(nodes.OBJECT_LARGEOBJECT), nil
	}
	objtype, ok := targets[p.cur.Type]
	if !ok {
		return 0, p.syntaxErrorAtCur()
	}
	p.advance()
	return int(objtype), nil
}

// parseAlterStatisticsStmt parses ALTER STATISTICS ...
// ALTER has already been consumed. Current token is STATISTICS.
//
// Ref: https://www.postgresql.org/docs/17/sql-alterstatistics.html
//
//	ALTER STATISTICS name RENAME TO new_name
//	ALTER STATISTICS name OWNER TO { new_owner | CURRENT_ROLE | CURRENT_USER | SESSION_USER }
//	ALTER STATISTICS name SET SCHEMA new_schema
//	ALTER STATISTICS name SET STATISTICS target
//	ALTER STATISTICS IF EXISTS name SET STATISTICS target
func (p *Parser) parseAlterStatisticsStmt(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume STATISTICS

	// IF EXISTS only applies to SET STATISTICS variant
	missingOk := false
	if p.cur.Type == IF_P {
		p.advance()
		if _, err := p.expect(EXISTS); err != nil {
			return nil, err
		}
		missingOk = true
	}

	defnames, err := p.parseAnyName()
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
			RenameType: nodes.OBJECT_STATISTIC_EXT,
			Object:     defnames,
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
			ObjectType: nodes.OBJECT_STATISTIC_EXT,
			Object:     defnames,
			Newowner:   roleSpec,
		}, nil
	}

	if _, err := p.expect(SET); err != nil {
		return nil, err
	}

	// SET SCHEMA vs SET STATISTICS
	if p.cur.Type == SCHEMA {
		p.advance()
		newschema, err := p.parseName()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterObjectSchemaStmt{
			ObjectType: nodes.OBJECT_STATISTIC_EXT,
			Object:     defnames,
			Newschema:  newschema,
		}, nil
	}

	if _, err := p.expect(STATISTICS); err != nil {
		return nil, err
	}
	stmt := &nodes.AlterStatsStmt{Defnames: defnames, MissingOk: missingOk}
	// set_statistics_value: SignedIconst | DEFAULT
	if p.cur.Type == DEFAULT {
		p.advance()
	} else {
		neg := false
		if p.cur.Type == '+' || p.cur.Type == '-' {
			neg = p.cur.Type == '-'
			p.advance()
		}
		tok, err := p.expect(ICONST)
		if err != nil {
			return nil, err
		}
		stmt.Stxstattarget = int(tok.Ival)
		if neg {
			stmt.Stxstattarget = -stmt.Stxstattarget
		}
	}
	stmt.Loc = nodes.Loc{Start: stmtLoc, End: p.prev.End}
	return stmt, nil
}

// parseAlterOperatorStmt parses ALTER OPERATOR ...
// ALTER has already been consumed. Current token is OPERATOR.
func (p *Parser) parseAlterOperatorStmt(stmtLoc int) (nodes.Node, error) {
	p.advance() // consume OPERATOR
	if p.cur.Type == CLASS || p.cur.Type == FAMILY {
		// ALTER OPERATOR CLASS/FAMILY ... (SET SCHEMA, OWNER, RENAME, or ADD/DROP)
		isClass := p.cur.Type == CLASS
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
		// Check for ADD/DROP (AlterOpFamilyStmt) vs SET/OWNER/RENAME
		if !isClass && (p.cur.Type == ADD_P || p.cur.Type == DROP) {
			return p.parseAlterOpFamilyAddDrop(names, amName, stmtLoc)
		}
		// Handle SET SCHEMA, OWNER TO, RENAME TO
		var objtype nodes.ObjectType
		if isClass {
			objtype = nodes.OBJECT_OPCLASS
		} else {
			objtype = nodes.OBJECT_OPFAMILY
		}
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
