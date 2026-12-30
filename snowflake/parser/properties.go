package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Properties: KEY = <value>
// ---------------------------------------------------------------------------
//
// Snowflake reads the properties of nearly every statement by one grammar and
// looks their names up later: ALTER WAREHOUSE w SET NO_SUCH = 1 parses, and
// fails as an unknown property once it runs. So a property here is any name with
// any value, and a page that lists properties says nothing about syntax. The
// grammar is the server's own answer, asked of it form by form:
//
//	<properties> ::= <name> = <value> [ [ , ] <name> = <value> ... ]
//	<value>      ::= <item> | ALL | @<stage> | <scheme>://<path> | ( <list> )
//	<item>       ::= [ - ] <number> | '<string>' | $<variable> | :<bind> | ?
//	               | <name>[.<name> ... ] of up to four parts | IDENTIFIER( ... )
//	<list>       ::= [ <item> [ , ... ] ]
//	               | <key> = <value> [ [ , ] <key> = <value> ... ]
//	               | ( <key> = <value> ... ) [ , ... ]
//	<key>        ::= <name> | '<string>'
//
// A name is any identifier but a reserved word.

// maxPropertyNameParts is how many parts a name in a property's value may have.
const maxPropertyNameParts = 4

// startsProperty reports whether cur begins a `KEY = value` property.
func (p *Parser) startsProperty() bool {
	return isNameToken(p.cur.Type) && p.nextIs('=')
}

// parseProperties reads a run of properties, which may be empty. A comma stays
// unread when no property follows it, for the caller to judge.
func (p *Parser) parseProperties() ([]*ast.CopyOption, error) {
	var opts []*ast.CopyOption
	for p.startsProperty() {
		opt, err := p.parseProperty()
		if err != nil {
			return nil, err
		}
		opts = append(opts, opt)
		p.acceptPropertyComma()
	}
	return opts, nil
}

// acceptWithProperties consumes the WITH that may start the properties of many a
// CREATE, when a property follows it.
func (p *Parser) acceptWithProperties() {
	if !p.curIs(kwWITH) || !isNameToken(p.peekNext().Type) {
		return
	}
	snap := p.snapshot()
	p.advance() // consume WITH
	if !p.startsProperty() {
		p.restore(snap)
	}
}

// parseSetProperties reads the properties after SET, one or more.
func (p *Parser) parseSetProperties() ([]*ast.CopyOption, error) {
	if !p.startsProperty() {
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseProperties()
}

// parseUnsetProperties reads the names after UNSET, <name> [ , ... ]. A quoted
// name keeps its quotes, as a property's key does (parseProperty).
func (p *Parser) parseUnsetProperties() ([]string, error) {
	var keys []string
	for {
		if !isNameToken(p.cur.Type) {
			return nil, p.syntaxErrorAtCur()
		}
		keys = append(keys, p.wordText(p.advance()))
		if !p.curIs(',') {
			return keys, nil
		}
		p.advance() // consume ','
	}
}

// parseUnsetPropertiesOrProject reads the names after UNSET, or DCM PROJECT
// alone, which detaches an object from the project that manages it.
func (p *Parser) parseUnsetPropertiesOrProject() ([]string, error) {
	if p.acceptWords("DCM", "PROJECT") {
		return []string{"DCM PROJECT"}, nil
	}
	return p.parseUnsetProperties()
}

// wordText is a name token's text: uppercased, or with its quotes.
func (p *Parser) wordText(t Token) string {
	if t.Type == tokQuotedIdent {
		return p.srcSlice(t.Loc.Start, t.Loc.End)
	}
	return strings.ToUpper(t.Str)
}

// acceptPropertyComma consumes a ',' at cur when a property follows it.
func (p *Parser) acceptPropertyComma() {
	if !p.curIs(',') || !isNameToken(p.peekNext().Type) {
		return
	}
	snap := p.snapshot()
	p.advance() // consume ','
	if !p.startsProperty() {
		p.restore(snap)
	}
}

// parseProperty reads one `KEY = value` property. cur is the key, which
// startsProperty or startsPropertyEntry has seen followed by '='. A quoted key
// keeps its quotes, so it stays apart from a word.
func (p *Parser) parseProperty() (*ast.CopyOption, error) {
	key := p.advance()
	opt := &ast.CopyOption{Name: strings.ToUpper(key.Str), Loc: ast.Loc{Start: key.Loc.Start}}
	if key.Type == tokQuotedIdent || key.Type == tokString {
		opt.Name = p.srcSlice(key.Loc.Start, key.Loc.End)
	}
	p.advance() // consume '='
	if err := p.parsePropertyValue(opt); err != nil {
		return nil, err
	}
	opt.Loc.End = p.prev.Loc.End
	return opt, nil
}

// parsePropertyValue reads a property's value into opt: a literal into Lit, a
// list of literals into List, any other list into Group, and the rest into
// Words.
func (p *Parser) parsePropertyValue(opt *ast.CopyOption) error {
	switch {
	case p.curIs('('):
		return p.parsePropertyList(opt)
	case p.curIs('@'):
		stage, err := p.parseStageRef()
		if err != nil {
			return err
		}
		opt.Words = stage.Raw
		return nil
	case p.curIs(kwALL):
		p.advance()
		opt.Words = "ALL"
		return nil
	case isNameToken(p.cur.Type) && p.lookaheadColonSlashSlash():
		loc, err := p.scanRawLocation()
		if err != nil {
			return err
		}
		opt.Words = loc.Raw
		return nil
	}
	return p.parsePropertyItem(opt)
}

// startsPropertyLiteral reports whether cur begins a literal, a '-' and a
// number included.
func (p *Parser) startsPropertyLiteral() bool {
	return p.curIsLiteral() || p.curIs('-')
}

// parsePropertyLiteral reads a string or an optionally negated number.
func (p *Parser) parsePropertyLiteral() (*ast.Literal, error) {
	if !p.curIs('-') {
		return p.parseCopyLiteral()
	}
	minus := p.advance()
	if p.curIs(tokString) {
		return nil, p.syntaxErrorAtCur()
	}
	lit, err := p.parseCopyLiteral()
	if err != nil {
		return nil, err
	}
	lit.Value = "-" + lit.Value
	lit.Ival = -lit.Ival
	lit.Loc.Start = minus.Loc.Start
	return lit, nil
}

// parsePropertyItem reads a value that is no list: a literal into opt.Lit, and
// anything else into opt.Words.
func (p *Parser) parsePropertyItem(opt *ast.CopyOption) error {
	var err error
	if p.startsPropertyLiteral() {
		opt.Lit, err = p.parsePropertyLiteral()
	} else {
		opt.Words, err = p.parsePropertyWord()
	}
	return err
}

// parsePropertyWord reads a variable, a bind or a name. A name's keywords and
// unquoted parts are uppercased; a quoted part keeps its quotes, so "TRUE" never
// reads as the keyword TRUE.
func (p *Parser) parsePropertyWord() (string, error) {
	start := p.cur.Loc.Start
	switch {
	case p.curIs(tokVariable), p.curIs('?'):
		p.advance()
		return p.srcSlice(start, p.prev.Loc.End), nil
	case p.curIs(':'):
		p.advance()
		if !isNameToken(p.cur.Type) && !p.curIs(tokInt) {
			return "", p.syntaxErrorAtCur()
		}
		p.advance()
		return p.srcSlice(start, p.prev.Loc.End), nil
	case p.curIs(kwNULL):
		p.advance()
		return "NULL", nil
	case p.curIs(kwIDENTIFIER) && p.nextIs('('):
		name, err := p.parseIdentifierFuncPart(false)
		if err != nil {
			return "", err
		}
		return name.Name, nil
	case p.curIs(kwCASE), p.curIs(kwCAST), p.curIs(kwTRY_CAST), p.curIs(kwWHEN):
		// They name a property but no value.
		return "", p.syntaxErrorAtCur()
	}
	var b strings.Builder
	for parts := 1; ; parts++ {
		if !isNameToken(p.cur.Type) || parts > maxPropertyNameParts {
			return "", p.syntaxErrorAtCur()
		}
		b.WriteString(p.wordText(p.advance()))
		if !p.curIs('.') {
			return b.String(), nil
		}
		p.advance() // consume '.'
		b.WriteByte('.')
	}
}

// parsePropertyList reads a parenthesized value. cur is '('.
func (p *Parser) parsePropertyList(opt *ast.CopyOption) error {
	if err := p.enterNesting(); err != nil {
		return err
	}
	defer p.leaveNesting()
	p.advance()                     // consume '('
	opt.Group = []*ast.CopyOption{} // "()" is recorded as an empty group
	switch {
	case p.curIs(')'):
	case p.curIs('('):
		for {
			entry := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
			p.advance() // consume '('
			entries, err := p.parsePropertyEntries()
			if err != nil {
				return err
			}
			if _, err := p.expect(')'); err != nil {
				return err
			}
			entry.Group = entries
			entry.Loc.End = p.prev.Loc.End
			opt.Group = append(opt.Group, entry)
			if !p.curIs(',') {
				break
			}
			p.advance() // consume ','
			if !p.curIs('(') {
				return p.syntaxErrorAtCur()
			}
		}
	case p.startsPropertyEntry():
		entries, err := p.parsePropertyEntries()
		if err != nil {
			return err
		}
		opt.Group = entries
	default:
		if err := p.parsePropertyItems(opt); err != nil {
			return err
		}
	}
	_, err := p.expect(')')
	return err
}

// startsPropertyEntry reports whether cur begins a `KEY = value` entry of a
// list, whose key may be a string.
func (p *Parser) startsPropertyEntry() bool {
	return (isNameToken(p.cur.Type) || p.curIs(tokString)) && p.nextIs('=')
}

// parsePropertyEntries reads the `KEY = value` entries of a list, one or more.
func (p *Parser) parsePropertyEntries() ([]*ast.CopyOption, error) {
	var entries []*ast.CopyOption
	for {
		if !p.startsPropertyEntry() {
			return nil, p.syntaxErrorAtCur()
		}
		entry, err := p.parseProperty()
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
		if p.curIs(',') {
			p.advance()
		} else if p.curIs(')') {
			return entries, nil
		}
	}
}

// parsePropertyItems reads <item> [ , ... ] into opt.List when every item is a
// literal, and otherwise into opt.Group as bare entries.
func (p *Parser) parsePropertyItems(opt *ast.CopyOption) error {
	var lits []*ast.Literal
	for {
		item := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		if err := p.parsePropertyItem(item); err != nil {
			return err
		}
		item.Loc.End = p.prev.Loc.End
		if item.Lit != nil {
			lits = append(lits, item.Lit)
		} else {
			item.Name, item.Words, item.Bare = item.Words, "", true
		}
		opt.Group = append(opt.Group, item)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if len(lits) == len(opt.Group) {
		opt.List, opt.Group = lits, nil
	}
	return nil
}

// parseNamedProperty reads the one property key = <value> a clause takes, for
// the few places where the server reads the key as a keyword and holds the
// value to a shape.
func (p *Parser) parseNamedProperty(key string, shape objectValue) (*ast.CopyOption, error) {
	if !p.curWord(key) || !p.startsProperty() {
		return nil, p.syntaxErrorAtCur()
	}
	opt, err := p.parseProperty()
	if err != nil {
		return nil, err
	}
	if !shape.matches(opt) {
		return nil, propertyError(opt)
	}
	return opt, nil
}

// propertyError reports a property where the server takes another name or value.
func propertyError(o *ast.CopyOption) error {
	return &ParseError{Position: o.Loc.Start, End: o.Loc.End, Message: "syntax error at or near " + o.Name}
}
