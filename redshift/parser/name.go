package parser

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// Keyword category predicates for identifier parsing.

// isColId returns true if the current token can be used as a ColId.
//
//	ColId: IDENT | unreserved_keyword | col_name_keyword
func (p *Parser) isColId() bool {
	if p.collectMode() {
		p.addTokenCandidate(IDENT)
		p.addKeywordsByCategory(UnreservedKeyword, ColNameKeyword)
		return true
	}
	if p.cur.Type == IDENT {
		return true
	}
	if kw := LookupKeyword(p.cur.Str); kw != nil && kw.Token == p.cur.Type {
		return kw.Category == UnreservedKeyword || kw.Category == ColNameKeyword
	}
	return false
}

// isColLabel returns true if the current token can be used as a ColLabel.
//
//	ColLabel: IDENT | unreserved_keyword | col_name_keyword | type_func_name_keyword | reserved_keyword
func (p *Parser) isColLabel() bool {
	if p.collectMode() {
		p.addTokenCandidate(IDENT)
		p.addKeywordsByCategory(UnreservedKeyword, ColNameKeyword, TypeFuncNameKeyword, ReservedKeyword)
		return true
	}
	if p.cur.Type == IDENT {
		return true
	}
	if kw := LookupKeyword(p.cur.Str); kw != nil && kw.Token == p.cur.Type {
		return true
	}
	return false
}

// isColNameKeyword reports whether the current token is a col_name_keyword.
func (p *Parser) isColNameKeyword() bool {
	kw := LookupKeyword(p.cur.Str)
	return kw != nil && kw.Token == p.cur.Type && kw.Category == ColNameKeyword
}

// isTypeFunctionName returns true if the current token can be used as a type_function_name.
//
//	type_function_name: IDENT | unreserved_keyword | type_func_name_keyword
func (p *Parser) isTypeFunctionName() bool {
	if p.collectMode() {
		p.addTokenCandidate(IDENT)
		p.addKeywordsByCategory(UnreservedKeyword, TypeFuncNameKeyword)
		return true
	}
	if p.cur.Type == IDENT {
		return true
	}
	if kw := LookupKeyword(p.cur.Str); kw != nil && kw.Token == p.cur.Type {
		return kw.Category == UnreservedKeyword || kw.Category == TypeFuncNameKeyword
	}
	return false
}

// isNonReservedWord returns true if the current token can be used as a NonReservedWord.
//
//	NonReservedWord: IDENT | unreserved_keyword | col_name_keyword | type_func_name_keyword
func (p *Parser) isNonReservedWord() bool {
	if p.collectMode() {
		p.addTokenCandidate(IDENT)
		p.addKeywordsByCategory(UnreservedKeyword, ColNameKeyword, TypeFuncNameKeyword)
		return true
	}
	if p.cur.Type == IDENT {
		return true
	}
	if kw := LookupKeyword(p.cur.Str); kw != nil && kw.Token == p.cur.Type {
		return kw.Category == UnreservedKeyword || kw.Category == ColNameKeyword || kw.Category == TypeFuncNameKeyword
	}
	return false
}

// isColIdToken reports whether tok, the token after the current one, can be
// a ColId: IDENT, an unreserved keyword or a column name keyword.
func isColIdToken(tok Token) bool {
	if tok.Type == IDENT {
		return true
	}
	if kw := LookupKeyword(tok.Str); kw != nil && kw.Token == tok.Type {
		return kw.Category == UnreservedKeyword || kw.Category == ColNameKeyword
	}
	return false
}

// isNameToken reports whether tok is IDENT or a keyword no category
// reserves: an unreserved, column name, or type or function name keyword.
func isNameToken(tok Token) bool {
	if tok.Type == IDENT {
		return true
	}
	if kw := LookupKeyword(tok.Str); kw != nil && kw.Token == tok.Type {
		return kw.Category != ReservedKeyword
	}
	return false
}

// isStmtEndToken reports whether tok ends the statement.
func isStmtEndToken(tok Token) bool {
	return tok.Type == ';' || tok.Type == 0
}

// completingAtNext reports whether completion's cursor is at the token after
// the current one. A keyword that may be a name or lead a clause then leads
// the clause, so the candidates after it are offered.
func (p *Parser) completingAtNext() bool {
	if !p.completing || p.collecting {
		return false
	}
	next := p.peekNext()
	return next.Loc >= p.cursorOff || next.Type == 0
}

// keywordLeads reports whether the current unreserved keyword leads its
// optional clause rather than being the name after it. gram.y reads it as
// the name when the token after it cannot go on with the clause: RELEASE
// savepoint, FETCH next, SELECT INTO temp.
func (p *Parser) keywordLeads(goesOn func(Token) bool) bool {
	return p.collectMode() || p.completingAtNext() || goesOn(p.peekNext())
}

// parseColId parses a ColId (identifier or unreserved/col_name keyword).
//
//	ColId: IDENT | unreserved_keyword | col_name_keyword
func (p *Parser) parseColId() (string, error) {
	if p.isColId() {
		tok := p.advance()
		return tok.Str, nil
	}
	return "", p.syntaxErrorAtCur()
}

// parseNonReservedWord parses a NonReservedWord, the name of a role among others.
//
//	NonReservedWord: IDENT | unreserved_keyword | col_name_keyword | type_func_name_keyword
func (p *Parser) parseNonReservedWord() (string, error) {
	if p.isNonReservedWord() {
		tok := p.advance()
		return tok.Str, nil
	}
	return "", p.syntaxErrorAtCur()
}

// parseNonReservedWordOrSconstStrict parses NonReservedWord_or_Sconst and
// fails on anything else, unlike parseNonReservedWordOrSconst, which takes
// whatever token comes.
//
//	NonReservedWord_or_Sconst: NonReservedWord | Sconst
func (p *Parser) parseNonReservedWordOrSconstStrict() (string, error) {
	if p.cur.Type == SCONST && !p.collectMode() {
		return p.advance().Str, nil
	}
	return p.parseNonReservedWord()
}

// parseColLabel parses a ColLabel (any identifier or keyword).
//
//	ColLabel: IDENT | unreserved_keyword | col_name_keyword | type_func_name_keyword | reserved_keyword
func (p *Parser) parseColLabel() (string, error) {
	if p.isColLabel() {
		tok := p.advance()
		return tok.Str, nil
	}
	return "", p.syntaxErrorAtCur()
}

// parseName parses a name (same as ColId).
//
//	name: ColId
func (p *Parser) parseName() (string, error) {
	return p.parseColId()
}

// parseAttrName parses an attribute name (same as ColLabel).
//
//	attr_name: ColLabel
func (p *Parser) parseAttrName() (string, error) {
	return p.parseColLabel()
}

// parseTypeFunctionName parses a type_function_name.
//
//	type_function_name: IDENT | unreserved_keyword | type_func_name_keyword
func (p *Parser) parseTypeFunctionName() (string, error) {
	if p.isTypeFunctionName() {
		tok := p.advance()
		return tok.Str, nil
	}
	return "", p.syntaxErrorAtCur()
}

// parseQualifiedName parses a qualified name (up to 3 parts).
//
// Ref: gram.y qualified_name rule
//
//	qualified_name:
//	    ColId
//	    | ColId indirection
//
// The grammar reads any indirection, as func_name does, and
// makeRangeVarFromQualifiedName then refuses what a relation name cannot
// hold: a subscript or '*' as a syntax error at the token after the name
// (check_qualified_name's parser_yyerror), and more than three parts as an
// improper qualified name at the first.
func (p *Parser) parseQualifiedName() (*nodes.List, error) {
	if p.collectMode() {
		p.addRuleCandidate("qualified_name")
		return nil, errCollecting
	}
	loc := p.pos()
	id, err := p.parseColId()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{&nodes.String{Str: id}}

	subscripted := false
	for p.cur.Type == '.' || p.cur.Type == '[' {
		if p.cur.Type == '[' {
			if _, err := p.parseIndirectionEl(); err != nil {
				return nil, err
			}
			subscripted = true
			continue
		}
		p.advance()
		// After "name.", we may have reached the cursor position.
		// Emit rule candidates so callers (relation_expr, etc.) are recognized.
		if p.collectMode() {
			p.addRuleCandidate("qualified_name")
		}
		if p.cur.Type == '*' {
			p.advance()
			subscripted = true
			continue
		}
		attr, err := p.parseAttrName()
		if err != nil {
			return nil, err
		}
		items = append(items, &nodes.String{Str: attr})
	}
	if subscripted {
		return nil, p.syntaxErrorAtCur()
	}
	if len(items) > 3 {
		parts := make([]string, len(items))
		for i, item := range items {
			parts[i] = item.(*nodes.String).Str
		}
		return nil, &ParseError{
			Message:  fmt.Sprintf("improper qualified name (too many dotted names): %s", strings.Join(parts, ".")),
			Position: loc,
		}
	}

	return &nodes.List{Items: items}, nil
}

// parseAnyName parses an any_name: a ColId and then any number of
// '.' attr_name.
//
//	any_name: ColId | ColId attrs
//	attrs: '.' attr_name | attrs '.' attr_name
func (p *Parser) parseAnyName() (*nodes.List, error) {
	if p.collectMode() {
		p.addRuleCandidate("any_name")
		return nil, errCollecting
	}
	id, err := p.parseColId()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{&nodes.String{Str: id}}

	for p.cur.Type == '.' {
		p.advance()
		// After "name.", we may have reached the cursor position.
		// Emit rule candidates so callers can recognize schema-qualified names.
		// Also emit "columnref" because in qualified contexts like
		// COMMENT ON COLUMN table.col, the element after the dot is a column.
		if p.collectMode() {
			p.addRuleCandidate("any_name")
			p.addRuleCandidate("columnref")
			p.addRuleCandidate("qualified_name")
			return &nodes.List{Items: items}, errCollecting
		}
		id2, err := p.parseAttrName()
		if err != nil {
			return nil, err
		}
		items = append(items, &nodes.String{Str: id2})
	}

	return &nodes.List{Items: items}, nil
}

// parseAnyNameList parses a comma-separated list of any_name.
//
//	any_name_list:
//	    any_name
//	    | any_name_list ',' any_name
func (p *Parser) parseAnyNameList() (*nodes.List, error) {
	name, err := p.parseAnyName()
	if err != nil {
		return nil, err
	}
	result := &nodes.List{Items: []nodes.Node{name}}

	for p.cur.Type == ',' {
		p.advance()
		name, err = p.parseAnyName()
		if err != nil {
			return nil, err
		}
		result.Items = append(result.Items, name)
	}

	return result, nil
}

// parseOptNameList parses an optional name list.
//
//	opt_name_list:
//	    name_list
//	    | /* EMPTY */
func (p *Parser) parseOptNameList() (*nodes.List, error) {
	if p.isColId() {
		return p.parseNameList()
	}
	return nil, nil
}

// parseNameList parses a comma-separated list of names.
//
//	name_list:
//	    name
//	    | name_list ',' name
func (p *Parser) parseNameList() (*nodes.List, error) {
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

// makeColumnRef builds the columnref ColId indirection, whose elements are
// fields (the ColId first), as gram.y's makeColumnRef does: the fields
// before the first subscript are the ColumnRef's, and the subscript and all
// after it an A_Indirection over it. loc is where the ColId starts and
// fieldsEnd where the ColumnRef's fields end. quoted records that the ColId
// was a delimited identifier, which a ColumnRef of that one name keeps
// (Quoted).
//
// A '*' anywhere but last is refused at the token after the columnref
// (makeColumnRef's and check_indirection's parser_yyerror).
func (p *Parser) makeColumnRef(fields []nodes.Node, loc, fieldsEnd int, quoted bool) (nodes.Node, error) {
	if err := p.checkIndirection(fields); err != nil {
		return nil, err
	}
	for i, f := range fields {
		if _, ok := f.(*nodes.A_Indices); !ok {
			continue
		}
		cr := &nodes.ColumnRef{Fields: &nodes.List{Items: fields[:i]}, Quoted: quoted && i == 1, Loc: nodes.Loc{Start: loc, End: fieldsEnd}}
		return &nodes.A_Indirection{
			Arg:         cr,
			Indirection: &nodes.List{Items: fields[i:]},
			Loc:         nodes.Loc{Start: loc, End: p.prev.End},
		}, nil
	}
	return &nodes.ColumnRef{Fields: &nodes.List{Items: fields}, Quoted: quoted && len(fields) == 1, Loc: nodes.Loc{Start: loc, End: p.prev.End}}, nil
}

// checkIndirection refuses an indirection holding '*' anywhere but last,
// as gram.y's check_indirection does: its parser_yyerror reports the token
// after the indirection, which bison has read to see that it ends.
func (p *Parser) checkIndirection(items []nodes.Node) error {
	for i, item := range items {
		if _, ok := item.(*nodes.A_Star); ok && i < len(items)-1 {
			return p.yyErrorAtTok(`improper use of "*"`, p.cur)
		}
	}
	return nil
}

// checkFuncName refuses a func_name whose indirection holds a subscript or
// '*', as gram.y's check_func_name does, with a syntax error at the token
// after the name: the '(' or the string constant that made it a func_name.
func (p *Parser) checkFuncName(names []nodes.Node) error {
	for _, n := range names {
		if _, ok := n.(*nodes.String); !ok {
			return p.syntaxErrorAtCur()
		}
	}
	return nil
}

// parseIndirection parses one or more indirection elements.
//
//	indirection:
//	    indirection_el
//	    | indirection indirection_el
func (p *Parser) parseIndirection() (*nodes.List, error) {
	el, err := p.parseIndirectionEl()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{el}

	for p.cur.Type == '.' || p.cur.Type == '[' {
		el, err = p.parseIndirectionEl()
		if err != nil {
			return nil, err
		}
		items = append(items, el)
	}

	return &nodes.List{Items: items}, nil
}

// parseIndirectionEl parses a single indirection element.
//
//	indirection_el:
//	    '.' attr_name
//	    | '.' '*'
//	    | '[' a_expr ']'
//	    | '[' opt_slice_bound ':' opt_slice_bound ']'
func (p *Parser) parseIndirectionEl() (nodes.Node, error) {
	if p.cur.Type == '.' {
		p.advance()
		if p.cur.Type == '*' {
			starLoc := p.pos()
			p.advance()
			return &nodes.A_Star{Loc: nodes.Loc{Start: starLoc, End: p.prev.End}}, nil
		}
		name, err := p.parseAttrName()
		if err != nil {
			return nil, err
		}
		return &nodes.String{Str: name}, nil
	}

	if p.cur.Type == '[' {
		idxLoc := p.pos()
		p.advance()

		// Check for empty lower bound followed by ':'
		if p.cur.Type == ':' {
			// Slice with empty lower bound: [ : opt_slice_bound ]
			p.advance()
			var uidx nodes.Node
			if p.cur.Type != ']' {
				var err error
				uidx, err = p.parseAExpr(0)
				if err != nil {
					return nil, err
				}
			}
			if _, err := p.expect(']'); err != nil {
				return nil, err
			}
			return &nodes.A_Indices{IsSlice: true, Uidx: uidx, Loc: nodes.Loc{Start: idxLoc, End: p.prev.End}}, nil
		}

		// Parse first expression
		expr, err := p.parseRequiredAExpr(0)
		if err != nil {
			return nil, err
		}

		if p.cur.Type == ':' {
			// Slice: [ expr : opt_slice_bound ]
			p.advance()
			var uidx nodes.Node
			if p.cur.Type != ']' {
				uidx, err = p.parseAExpr(0)
				if err != nil {
					return nil, err
				}
			}
			if _, err := p.expect(']'); err != nil {
				return nil, err
			}
			return &nodes.A_Indices{IsSlice: true, Lidx: expr, Uidx: uidx, Loc: nodes.Loc{Start: idxLoc, End: p.prev.End}}, nil
		}

		// Simple subscript: [ expr ]
		if _, err := p.expect(']'); err != nil {
			return nil, err
		}
		return &nodes.A_Indices{Uidx: expr, Loc: nodes.Loc{Start: idxLoc, End: p.prev.End}}, nil
	}

	return nil, p.syntaxErrorAtCur()
}

// parseOptIndirection parses optional indirection.
//
//	opt_indirection:
//	    indirection
//	    | /* EMPTY */
func (p *Parser) parseOptIndirection() (*nodes.List, error) {
	if p.cur.Type == '.' || p.cur.Type == '[' {
		return p.parseIndirection()
	}
	return nil, nil
}

// parseAttrs parses dot-separated attribute names.
//
//	attrs:
//	    '.' attr_name
//	    | attrs '.' attr_name
func (p *Parser) parseAttrs() (*nodes.List, error) {
	if _, err := p.expect('.'); err != nil {
		return nil, err
	}
	name, err := p.parseAttrName()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{&nodes.String{Str: name}}

	for p.cur.Type == '.' {
		p.advance()
		name, err = p.parseAttrName()
		if err != nil {
			return nil, err
		}
		items = append(items, &nodes.String{Str: name})
	}

	return &nodes.List{Items: items}, nil
}

// parseFuncName parses a function name.
//
//	func_name:
//	    type_function_name
//	    | ColId indirection
func (p *Parser) parseFuncName() (*nodes.List, error) {
	if p.collectMode() {
		p.addRuleCandidate("func_name")
		return nil, errCollecting
	}
	// If token is a ColId and indirection follows, parse as ColId + indirection
	if p.isColId() {
		id, _ := p.parseColId()
		if p.cur.Type == '.' || p.cur.Type == '[' {
			indir, err := p.parseIndirection()
			if err != nil {
				return nil, err
			}
			items := []nodes.Node{&nodes.String{Str: id}}
			if indir != nil {
				items = append(items, indir.Items...)
			}
			return &nodes.List{Items: items}, nil
		}
		// No indirection - single name (ColId is a subset of type_function_name for
		// the IDENT and unreserved_keyword cases)
		return &nodes.List{Items: []nodes.Node{&nodes.String{Str: id}}}, nil
	}

	// Try type_function_name (handles type_func_name_keyword not in ColId)
	if p.isTypeFunctionName() {
		name, _ := p.parseTypeFunctionName()
		return &nodes.List{Items: []nodes.Node{&nodes.String{Str: name}}}, nil
	}

	return nil, p.syntaxErrorAtCur()
}

// parseFileName parses a file name (string constant).
//
//	file_name: Sconst
func (p *Parser) parseFileName() (string, error) {
	if p.cur.Type == SCONST {
		tok := p.advance()
		return tok.Str, nil
	}
	return "", p.syntaxErrorAtCur()
}

// parseCursorName parses a cursor name.
//
//	cursor_name: name
func (p *Parser) parseCursorName() (string, error) {
	return p.parseName()
}

// parseAnyOperator parses a possibly-qualified operator name.
//
//	any_operator:
//	    all_Op
//	    | ColId '.' any_operator
func (p *Parser) parseAnyOperator() (*nodes.List, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	// Check if this could be ColId '.' any_operator
	// We need lookahead: if current is ColId and next is '.', it might be qualified.
	if p.isColId() && p.cur.Type != Op {
		// Save position to check for '.' after ColId
		// Since we can't easily backtrack, use a heuristic:
		// If the token is a ColId (but not an operator), check if next is '.'
		// Actually, all_Op only matches Op and single-char math ops.
		// ColId never matches Op. So if current is ColId, check for '.'.
		// But we need to also check if it could be an all_Op (which it can't if it's ColId).
		// So if current is ColId, we try the qualified path.
		// If current is Op or math op, we do all_Op.

		// Peek: is there a '.' next? We need two-token lookahead.
		// Save current state
		saved := p.cur
		id, _ := p.parseColId()
		if p.cur.Type == '.' {
			p.advance()
			rest, err := p.parseAnyOperator()
			if err != nil {
				return nil, err
			}
			items := make([]nodes.Node, 0, 1+len(rest.Items))
			items = append(items, &nodes.String{Str: id})
			items = append(items, rest.Items...)
			return &nodes.List{Items: items}, nil
		}
		// Not qualified - this is wrong, we consumed a ColId but it's not an operator.
		// Restore (we can't easily backtrack in this parser design).
		// This case shouldn't happen if the caller knows an operator is expected.
		_ = saved
		return nil, p.syntaxErrorAtCur()
	}

	// Parse all_Op
	op, err := p.parseAllOp()
	if err != nil {
		return nil, err
	}
	return &nodes.List{Items: []nodes.Node{&nodes.String{Str: op}}}, nil
}

// parseAllOp parses an operator token or math operator.
//
//	all_Op: Op | MathOp
//	MathOp: '+' | '-' | '*' | '/' | '%' | '^' | '<' | '>' | '='
//	        | LESS_EQUALS | GREATER_EQUALS | NOT_EQUALS
func (p *Parser) parseAllOp() (string, error) {
	if op, ok := p.parseMathOp(); ok {
		return op, nil
	}
	if p.cur.Type == Op {
		tok := p.advance()
		return tok.Str, nil
	}
	return "", p.syntaxErrorAtCur()
}

// parseMathOp tries to parse a math operator. Returns the operator string and true if matched.
func (p *Parser) parseMathOp() (string, bool) {
	switch p.cur.Type {
	case '+', '-', '*', '/', '%', '^', '<', '>', '=':
		tok := p.advance()
		return string(rune(tok.Type)), true
	case LESS_EQUALS:
		p.advance()
		return "<=", true
	case GREATER_EQUALS:
		p.advance()
		return ">=", true
	case NOT_EQUALS:
		p.advance()
		return "<>", true
	}
	return "", false
}

// parseQualifiedNameList parses a comma-separated list of qualified names as RangeVars.
//
//	qualified_name_list:
//	    qualified_name
//	    | qualified_name_list ',' qualified_name
func (p *Parser) parseQualifiedNameList() (*nodes.List, error) {
	start := p.pos()
	names, err := p.parseQualifiedName()
	if err != nil {
		return nil, err
	}
	result := &nodes.List{Items: []nodes.Node{makeRangeVarFromNames(names, nodes.Loc{Start: start, End: p.prev.End})}}

	for p.cur.Type == ',' {
		p.advance()
		start = p.pos()
		names, err = p.parseQualifiedName()
		if err != nil {
			return nil, err
		}
		result.Items = append(result.Items, makeRangeVarFromNames(names, nodes.Loc{Start: start, End: p.prev.End}))
	}

	return result, nil
}

// makeRangeVarFromNames creates a RangeVar from a list of name String nodes.
// loc is the span of the name in the source text, from its first token
// through its last.
func makeRangeVarFromNames(names *nodes.List, loc nodes.Loc) *nodes.RangeVar {
	rv := &nodes.RangeVar{Inh: true, Relpersistence: 'p', Loc: loc}
	if names != nil && len(names.Items) > 0 {
		switch len(names.Items) {
		case 1:
			rv.Relname = names.Items[0].(*nodes.String).Str
		case 2:
			rv.Schemaname = names.Items[0].(*nodes.String).Str
			rv.Relname = names.Items[1].(*nodes.String).Str
		case 3:
			rv.Catalogname = names.Items[0].(*nodes.String).Str
			rv.Schemaname = names.Items[1].(*nodes.String).Str
			rv.Relname = names.Items[2].(*nodes.String).Str
		}
	}
	return rv
}

// makeRangeVarFromAnyName creates a RangeVar from an any_name list. loc is
// the span of the name in the source text, from its first token through its
// last.
func makeRangeVarFromAnyName(names *nodes.List, loc nodes.Loc) *nodes.RangeVar {
	rv := &nodes.RangeVar{
		Inh:            true,
		Relpersistence: 'p',
		Loc:            loc,
	}
	if names == nil {
		return rv
	}
	switch len(names.Items) {
	case 1:
		rv.Relname = names.Items[0].(*nodes.String).Str
	case 2:
		rv.Schemaname = names.Items[0].(*nodes.String).Str
		rv.Relname = names.Items[1].(*nodes.String).Str
	case 3:
		rv.Catalogname = names.Items[0].(*nodes.String).Str
		rv.Schemaname = names.Items[1].(*nodes.String).Str
		rv.Relname = names.Items[2].(*nodes.String).Str
	}
	return rv
}
