package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// Tags and contacts
// ---------------------------------------------------------------------------
//
// The server reads tags and contacts by the same grammar on every object that
// has them:
//
//	[ WITH ] TAG ( <tag> = <value> [ , ... ] )               in a CREATE
//	[ WITH ] CONTACT ( <purpose> = <contact> [ , ... ] )
//	SET TAG <tag> = <value> [ , ... ]                        in an ALTER
//	SET CONTACT <purpose> = <contact> [ , ... ]
//	UNSET TAG <tag> [ , ... ]
//	UNSET CONTACT <purpose> [ , ... ]
//
// The pages write a string for a tag's <value>, and the server takes any
// property value (properties.go) there. A purpose and a contact are names of up
// to four parts.

// startsWithTags reports whether cur begins [ WITH ] TAG ( ... ). TAG = <value>
// sets a property named TAG.
func (p *Parser) startsWithTags() bool {
	return p.curIs(kwTAG) && p.nextIs('(') || p.curIs(kwWITH) && p.nextIs(kwTAG)
}

// parseWithTags reads [ WITH ] TAG ( <tag> = <value> [ , ... ] ).
func (p *Parser) parseWithTags() ([]*ast.TagAssignment, error) {
	p.match(kwWITH)
	if _, err := p.expect(kwTAG); err != nil {
		return nil, err
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	tags, err := p.parseTagList()
	if err != nil {
		return nil, err
	}
	_, err = p.expect(')')
	return tags, err
}

// startsTag reports whether cur, after SET or UNSET, begins TAG <tag>. TAG alone
// or before '=' is a property's name.
func (p *Parser) startsTag() bool {
	return p.curIs(kwTAG) && isNameToken(p.peekNext().Type)
}

// nextStartsTag reports whether TAG <tag> follows cur, SET or UNSET.
func (p *Parser) nextStartsTag() bool {
	if !p.nextIs(kwTAG) {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume SET or UNSET
	return p.startsTag()
}

// atSetProperty reports whether cur begins SET <property> =.
func (p *Parser) atSetProperty() bool {
	if !p.curIs(kwSET) {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume SET
	return p.startsProperty()
}

// parseSetTags reads what follows SET. cur is TAG.
func (p *Parser) parseSetTags() ([]*ast.TagAssignment, error) {
	p.advance() // consume TAG
	return p.parseTagList()
}

// parseUnsetTags reads what follows UNSET. cur is TAG.
func (p *Parser) parseUnsetTags() ([]*ast.ObjectName, error) {
	p.advance() // consume TAG
	var names []*ast.ObjectName
	for {
		name, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		names = append(names, name)
		// `, COLUMN <col> ...` is ALTER TABLE's next column action.
		if !p.curIs(',') || p.nextIs(kwCOLUMN) {
			return names, nil
		}
		p.advance() // consume ','
	}
}

// parseSet reads what follows SET: tags, contacts where the object has them, or
// properties, of which only one kind goes in a statement. Contacts become an
// option named CONTACT. cur is SET.
func (p *Parser) parseSet(contacts bool) (opts []*ast.CopyOption, tags []*ast.TagAssignment, err error) {
	p.advance() // consume SET
	switch {
	case p.startsTag():
		tags, err = p.parseSetTags()
	case contacts && p.startsContact():
		var contact *ast.CopyOption
		contact, err = p.parseSetContacts()
		opts = []*ast.CopyOption{contact}
	default:
		opts, err = p.parseSetProperties()
	}
	return opts, tags, err
}

// parseUnset reads what follows UNSET: tags, contacts or DCM PROJECT where the
// object has them, or names of properties. cur is UNSET.
func (p *Parser) parseUnset(contacts, project bool) (keys []string, tags []*ast.ObjectName, err error) {
	p.advance() // consume UNSET
	switch {
	case p.startsTag():
		tags, err = p.parseUnsetTags()
	case contacts && p.startsContact():
		keys, err = p.parseUnsetContacts()
	case project:
		keys, err = p.parseUnsetPropertiesOrProject()
	default:
		keys, err = p.parseUnsetProperties()
	}
	return keys, tags, err
}

// startsNamelessSet reports whether cur, where an ALTER names its object, begins
// SET <property> = <value> or UNSET <property> of the current object instead. SET
// is reserved; UNSET may be a name.
func (p *Parser) startsNamelessSet() bool {
	if p.curIs(kwSET) {
		return true
	}
	if !p.curIs(kwUNSET) || !isNameToken(p.peekNext().Type) {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume UNSET
	p.advance() // consume the name
	return p.curIs(',') || p.atStatementEnd()
}

// parseTagList reads <tag> = <value> [ , ... ]. A comma that no assignment
// follows stays unread: in ALTER TABLE it starts the next column action.
func (p *Parser) parseTagList() ([]*ast.TagAssignment, error) {
	var tags []*ast.TagAssignment
	for {
		name, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect('='); err != nil {
			return nil, err
		}
		start := p.cur.Loc.Start
		var value ast.CopyOption
		if err := p.parsePropertyValue(&value); err != nil {
			return nil, err
		}
		tag := &ast.TagAssignment{Name: name, Value: p.srcSlice(start, p.prev.Loc.End)}
		if value.Lit != nil && value.Lit.Kind == ast.LitString {
			tag.Value = value.Lit.Value
		}
		tags = append(tags, tag)
		if !p.curIs(',') || !p.commaStartsTagAssignment() {
			return tags, nil
		}
		p.advance() // consume ','
	}
}

// commaStartsTagAssignment reports whether the ',' at cur is followed by
// <tag> =.
func (p *Parser) commaStartsTagAssignment() bool {
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume ','
	if _, err := p.parseObjectName(); err != nil {
		return false
	}
	return p.curIs('=')
}

// parseTrailer reads the clauses that end most CREATE statements: properties,
// which WITH may start, then one tag clause and, where contacts is set, one
// contact clause. The server takes no property after a tag, whatever order a
// page lists them in. The contacts become an option named CONTACT.
func (p *Parser) parseTrailer(contacts bool) (opts []*ast.CopyOption, tags []*ast.TagAssignment, err error) {
	p.acceptWithProperties()
	if opts, err = p.parseProperties(); err != nil {
		return nil, nil, err
	}
	if p.startsWithTags() {
		if tags, err = p.parseWithTags(); err != nil {
			return nil, nil, err
		}
	}
	if contacts && p.startsWithContacts() {
		contact, err := p.parseWithContacts()
		if err != nil {
			return nil, nil, err
		}
		opts = append(opts, contact)
	}
	return opts, tags, nil
}

// startsWithContacts reports whether cur begins [ WITH ] CONTACT ( ... ).
func (p *Parser) startsWithContacts() bool {
	return p.curWord("CONTACT") && p.nextIs('(') || p.curIs(kwWITH) && p.nextWord("CONTACT")
}

// parseWithContacts reads [ WITH ] CONTACT ( <purpose> = <contact> [ , ... ] )
// into an option named CONTACT whose Group holds the entries.
func (p *Parser) parseWithContacts() (*ast.CopyOption, error) {
	start := p.cur.Loc.Start
	p.match(kwWITH)
	p.advance() // consume CONTACT
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	entries, err := p.parseContactList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &ast.CopyOption{Name: "CONTACT", Group: entries, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}, nil
}

// startsContact reports whether cur, after SET or UNSET, begins CONTACT
// <purpose>. CONTACT alone or before '=' is a property's name.
func (p *Parser) startsContact() bool {
	return p.curWord("CONTACT") && isNameToken(p.peekNext().Type)
}

// parseSetContacts reads what follows SET into an option named CONTACT. cur is
// CONTACT.
func (p *Parser) parseSetContacts() (*ast.CopyOption, error) {
	start := p.advance().Loc.Start // consume CONTACT
	entries, err := p.parseContactList()
	if err != nil {
		return nil, err
	}
	return &ast.CopyOption{Name: "CONTACT", Group: entries, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}, nil
}

// parseUnsetContacts reads what follows UNSET as "CONTACT <purpose>" names. cur
// is CONTACT.
func (p *Parser) parseUnsetContacts() ([]string, error) {
	p.advance() // consume CONTACT
	var names []string
	for {
		purpose, err := p.parseDottedName()
		if err != nil {
			return nil, err
		}
		names = append(names, "CONTACT "+purpose)
		if !p.curIs(',') {
			return names, nil
		}
		p.advance() // consume ','
	}
}

// parseContactList reads <purpose> = <contact> [ , ... ].
func (p *Parser) parseContactList() ([]*ast.CopyOption, error) {
	var entries []*ast.CopyOption
	for {
		e := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		var err error
		if e.Name, err = p.parseDottedName(); err != nil {
			return nil, err
		}
		if _, err := p.expect('='); err != nil {
			return nil, err
		}
		if e.Words, err = p.parseDottedName(); err != nil {
			return nil, err
		}
		e.Loc.End = p.prev.Loc.End
		entries = append(entries, e)
		if !p.curIs(',') {
			return entries, nil
		}
		p.advance() // consume ','
	}
}

// parseDottedName reads a name of up to four parts as text.
func (p *Parser) parseDottedName() (string, error) {
	if !isNameToken(p.cur.Type) {
		return "", p.syntaxErrorAtCur()
	}
	return p.parsePropertyWord()
}

// parseMixedTrailer reads the clauses the server takes on a table, a view or a
// pipe in any order and more than once: properties, tags and, where contacts is
// set, contacts. A comma may end the properties.
func (p *Parser) parseMixedTrailer(contacts bool) (opts []*ast.CopyOption, tags []*ast.TagAssignment, err error) {
	for {
		switch {
		case p.startsWithTags():
			more, err := p.parseWithTags()
			if err != nil {
				return nil, nil, err
			}
			tags = append(tags, more...)
		case contacts && p.startsWithContacts():
			contact, err := p.parseWithContacts()
			if err != nil {
				return nil, nil, err
			}
			opts = append(opts, contact)
		case p.startsProperty():
			opt, err := p.parseProperty()
			if err != nil {
				return nil, nil, err
			}
			opts = append(opts, opt)
			p.match(',')
		default:
			return opts, tags, nil
		}
	}
}
