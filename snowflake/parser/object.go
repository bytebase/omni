package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Objects read by their documented shape (ast.ObjectStmt)
// ---------------------------------------------------------------------------
//
// Many of Snowflake's newer objects (compute pools, services, applications,
// Postgres instances, ...) share one statement shape: a name, a few structural
// clauses, and a bag of `KEY = value` properties. Each such object registers an
// objectForm in an init function of its own file: the keywords that name it,
// and a function that reads the clauses of its CREATE and of its ALTER after
// the name, by the form its docs page gives. The helpers below read the clauses most objects share.

// objectForm is one registered object.
type objectForm struct {
	words  []string // the object's keywords, uppercased: COMPUTE, POOL
	kind   string   // words joined by spaces
	create func(p *Parser, s *ast.ObjectStmt) error
	alter  func(p *Parser, s *ast.ObjectStmt) error
	mods   createMods // the modifiers its CREATE takes
	with   bool       // WITH may start its CREATE's properties
	// drop is set where the server takes DROP and UNDROP <kind> (drop.go), and
	// strictDrop where it takes only DROP <kind> [ IF EXISTS ] <name>.
	drop, strictDrop bool
	// orName is set where the last keyword may instead be the name of an object
	// of the shorter kind: CREATE NOTEBOOK project. A statement that does not read
	// to its end as this kind is read as the shorter one.
	orName bool
	// noIfExists is set where the server takes no ALTER or DROP ... IF EXISTS.
	noIfExists bool
	// alterNoName is set where ALTER <kind> names no object (ALTER
	// ORGANIZATION, ALTER ORGANIZATION ACCOUNT); the statement's Name is nil.
	alterNoName bool
}

// objectForms maps an object's first keyword to the objects it starts.
var objectForms = map[string][]*objectForm{}

// registerObject adds an object to the registry. It is called from init.
func registerObject(f *objectForm) {
	f.kind = strings.Join(f.words, " ")
	objectForms[f.words[0]] = append(objectForms[f.words[0]], f)
	if f.create != nil {
		registerCreate(f.kind, f.mods, func(p *Parser, start ast.Loc, m createMods) (ast.Node, error) {
			if !f.orName {
				return p.parseCreateObjectStmt(f, start, m)
			}
			return p.parseEither(func() (ast.Node, error) {
				return p.parseCreateObjectStmt(f, start, m)
			}, func() (ast.Node, error) {
				return p.parseCreateObjectStmt(f.shorter(), start, m)
			})
		})
	}
	if f.drop || f.strictDrop {
		dropKinds = append(dropKinds, &dropKind{words: f.words, kind: ast.DropObject, strict: f.strictDrop, orName: f.orName, noIfExists: f.noIfExists})
	}
}

// shorter is the kind whose keywords are f's but the last.
func (f *objectForm) shorter() *objectForm {
	kind := strings.Join(f.words[:len(f.words)-1], " ")
	for _, s := range objectForms[f.words[0]] {
		if s.kind == kind {
			return s
		}
	}
	return nil
}

// parseEither reads a statement by first when that reads to the statement's end,
// else by second. When neither does, it returns first's error.
func (p *Parser) parseEither(first, second func() (ast.Node, error)) (ast.Node, error) {
	snap := p.snapshot()
	node, ferr := first()
	if ferr == nil {
		// A result pipe (->>) after the statement is parseTopStmt's to read.
		if p.atStatementEnd() {
			return node, nil
		}
		ferr = p.syntaxErrorAtCur()
	}
	p.restore(snap)
	if node, err := second(); err == nil {
		return node, nil
	}
	return nil, ferr
}

// matchAlterForm reports the registered object ALTER takes whose keywords start
// at cur, preferring the longest. It consumes nothing.
func (p *Parser) matchAlterForm() *objectForm {
	if p.collecting(p.cur) {
		for _, forms := range objectForms {
			for _, f := range forms {
				if f.alter != nil {
					p.wants.words[f.words[0]] = true
				}
			}
		}
	}
	if !p.curIs(tokIdent) && p.cur.Type < 700 {
		return nil
	}
	var best *objectForm
	for _, f := range objectForms[strings.ToUpper(p.cur.Str)] {
		if f.alter != nil && (best == nil || len(f.words) > len(best.words)) && p.atWords(f.words...) {
			best = f
		}
	}
	return best
}

// isWordToken reports whether t is the word upper as SQL spells it: an
// unquoted identifier or a keyword whose uppercased text is upper. A string or
// a quoted identifier never stands for a keyword.
func isWordToken(t Token, upper string) bool {
	return (t.Type == tokIdent || t.Type >= 700) && strings.ToUpper(t.Str) == upper
}

// atWords reports whether the tokens from cur on spell words, each an
// unquoted identifier or a keyword (isWordToken). It consumes nothing.
func (p *Parser) atWords(words ...string) bool {
	if !p.curWord(words[0]) {
		return false
	}
	if len(words) == 1 {
		return true
	}
	if !p.nextWord(words[1]) {
		return false
	}
	if len(words) == 2 {
		return true
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance()
	p.advance()
	for _, w := range words[2:] {
		if !p.curWord(w) {
			return false
		}
		p.advance()
	}
	return true
}

// acceptWords consumes words if the tokens from cur spell them, and reports
// whether it did.
func (p *Parser) acceptWords(words ...string) bool {
	if !p.atWords(words...) {
		return false
	}
	for range words {
		p.advance()
	}
	return true
}

// expectWords consumes words, or fails at the first token that differs.
func (p *Parser) expectWords(words ...string) error {
	for _, w := range words {
		if !p.curWord(w) {
			return p.syntaxErrorAtCur()
		}
		p.advance()
	}
	return nil
}

// parseCreateObjectStmt reads a CREATE of a registered object. cur is the
// object's first keyword; start is the CREATE token's Loc.
func (p *Parser) parseCreateObjectStmt(f *objectForm, start ast.Loc, m createMods) (ast.Node, error) {
	p.acceptWords(f.words...)
	s := &ast.ObjectStmt{
		Verb:      "CREATE",
		Kind:      f.kind,
		OrReplace: m.has(modOrReplace),
		OrAlter:   m.has(modOrAlter),
		Temporary: m.has(modScope),
		Secure:    m.has(modSecure),
		Loc:       ast.Loc{Start: start.Start},
	}
	err := p.parseIfNotExists(&s.IfNotExists)
	if err != nil {
		return nil, err
	}
	if s.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if f.with {
		p.acceptWithProperties()
	}
	if err := f.create(p, s); err != nil {
		return nil, err
	}
	s.Loc.End = p.prev.Loc.End
	return s, nil
}

// parseAlterObjectStmt reads an ALTER of a registered object. cur is the object's
// first keyword; start is the ALTER token's Loc.
func (p *Parser) parseAlterObjectStmt(f *objectForm, start ast.Loc) (ast.Node, error) {
	p.acceptWords(f.words...)
	s := &ast.ObjectStmt{Verb: "ALTER", Kind: f.kind, Loc: ast.Loc{Start: start.Start}}
	var err error
	if !f.noIfExists {
		if err := p.parseIfExists(&s.IfExists); err != nil {
			return nil, err
		}
	}
	if !f.alterNoName {
		if s.Name, err = p.parseObjectName(); err != nil {
			return nil, err
		}
	}
	if err := f.alter(p, s); err != nil {
		return nil, err
	}
	s.Loc.End = p.prev.Loc.End
	return s, nil
}

// parseAlterComment reads the SET COMMENT = '<string>' or UNSET COMMENT of an
// object that has no other property.
func (p *Parser) parseAlterComment(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if p.acceptWords("UNSET", "COMMENT") {
		p.addObjectKeywordsClause(s, "UNSET", start).Keys = []string{"COMMENT"}
		return nil
	}
	if _, err := p.expect(kwSET); err != nil {
		return err
	}
	opt, err := p.parseNamedProperty("COMMENT", propString)
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "SET", start).Options = []*ast.CopyOption{opt}
	return nil
}

// parseObjectSimpleName reads a name a clause takes where the page writes a
// single <name>: one identifier part, with no database or schema.
func (p *Parser) parseObjectSimpleName() (*ast.ObjectName, error) {
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	if !name.Schema.IsEmpty() || !name.Database.IsEmpty() {
		return nil, &ParseError{
			Position: name.Loc.Start, End: name.Loc.End,
			Message: "syntax error: " + name.String() + " takes no qualifier here",
		}
	}
	return name, nil
}

// objectValue is the shape of value a documented property takes.
type objectValue struct {
	kind  objectValueKind
	words []string // valWord: the keywords it may be, uppercased (nil takes any name)
}

type objectValueKind int

const (
	valString   objectValueKind = iota + 1 // '<string>'
	valWord                                // a one-part name, or one of words
	valQName                               // a name db.schema.name may qualify
	valStrings                             // ( '<string>' [ , ... ] )
	valNames                               // ( <name> [ , ... ] )
	valGroup                               // ( <key> = <value> [ , ... ] ), as the page spells it
	valUnsigned                            // <num> with no sign
	valItem                                // any value but a list
)

// objectProps maps a documented property's name to its value's shape.
type objectProps map[string]objectValue

var (
	propString   = objectValue{kind: valString}
	propName     = objectValue{kind: valWord}
	propQName    = objectValue{kind: valQName}
	propBool     = objectValue{kind: valWord, words: []string{"TRUE", "FALSE"}}
	propStrings  = objectValue{kind: valStrings}
	propNames    = objectValue{kind: valNames}
	propGroup    = objectValue{kind: valGroup}
	propUnsigned = objectValue{kind: valUnsigned}
	propItem     = objectValue{kind: valItem}
)

// matches reports whether option o holds a value of v's shape.
func (v objectValue) matches(o *ast.CopyOption) bool {
	switch v.kind {
	case valUnsigned:
		return o.Lit != nil && o.Lit.Kind == ast.LitInt && !strings.HasPrefix(o.Lit.Value, "-")
	case valItem:
		return o.List == nil && o.Group == nil
	case valString:
		return o.Lit != nil && o.Lit.Kind == ast.LitString
	case valQName:
		return o.Words != "" && nameParts(o.Words) <= 3
	case valWord:
		if o.Words == "" || nameParts(o.Words) != 1 {
			return false
		}
		if v.words == nil {
			return true
		}
		for _, w := range v.words {
			if o.Words == w {
				return true
			}
		}
		return false
	case valStrings:
		return len(o.List) > 0 && allStrings(o.List)
	case valNames:
		if len(o.Group) == 0 {
			return false
		}
		for _, e := range o.Group {
			if !e.Bare {
				return false
			}
		}
		return true
	case valGroup:
		if len(o.Group) == 0 {
			return false
		}
		for _, e := range o.Group {
			if e.Bare {
				return false
			}
		}
		return true
	}
	return false
}

func allStrings(lits []*ast.Literal) bool {
	for _, l := range lits {
		if l.Kind != ast.LitString {
			return false
		}
	}
	return true
}

// parseObjectProperties reads a run of `KEY = value` properties into one
// clause, and appends and returns it when it holds anything (nil otherwise).
// need says whether an empty run is a syntax error. keywords names the clause
// ("" for a CREATE's run).
func (p *Parser) parseObjectProperties(s *ast.ObjectStmt, keywords string, need bool) (*ast.ObjectClause, error) {
	if !p.startsProperty() {
		if need {
			return nil, p.syntaxErrorAtCur()
		}
		return nil, nil
	}
	start := p.cur.Loc.Start
	opts, err := p.parseProperties()
	if err != nil {
		return nil, err
	}
	c := p.addObjectKeywordsClause(s, keywords, start)
	c.Options = opts
	return c, nil
}

// parseObjectTags reads a CREATE's [ WITH ] TAG ( ... ) into a clause, when it
// starts at cur.
func (p *Parser) parseObjectTags(s *ast.ObjectStmt) error {
	if !p.startsWithTags() {
		return nil
	}
	start := p.cur.Loc.Start
	tags, err := p.parseWithTags()
	if err != nil {
		return err
	}
	p.addObjectKeywordsClause(s, "", start).Tags = tags
	return nil
}

// parseObjectPropertiesAndTags reads a CREATE's properties and then its tags,
// each of which may be absent. The server takes no property after the tags,
// whatever order a page lists them in.
func (p *Parser) parseObjectPropertiesAndTags(s *ast.ObjectStmt) error {
	if _, err := p.parseObjectProperties(s, "", false); err != nil {
		return err
	}
	return p.parseObjectTags(s)
}

// objectActions selects the shared ALTER actions an object's docs give.
type objectActions int

const (
	actSet      objectActions = 1 << iota // SET <property> [ ... ]
	actUnset                              // UNSET <property> [ , ... ]
	actTags                               // SET TAG <tag> = '<value>' [ , ... ], UNSET TAG <tag> [ , ... ]
	actRename                             // RENAME TO <new_name>
	actVersions                           // ADD VERSION, COMMIT, PUSH, ... (versions.go)
)

// parseObjectAlterCommon reads one of the shared ALTER actions allow names,
// when one starts at cur, and reports whether it did.
func (p *Parser) parseObjectAlterCommon(s *ast.ObjectStmt, allow objectActions) (bool, error) {
	c := &ast.ObjectClause{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	var err error
	switch {
	case p.curIs(kwSET) && allow&actTags != 0 && p.nextStartsTag():
		c.Keywords = "SET TAG"
		p.advance() // consume SET
		c.Tags, err = p.parseSetTags()
	case p.curIs(kwUNSET) && allow&actTags != 0 && p.nextStartsTag():
		c.Keywords = "UNSET TAG"
		p.advance() // consume UNSET
		c.Names, err = p.parseUnsetTags()
	case allow&actSet != 0 && p.acceptWords("SET"):
		c.Keywords = "SET"
		c.Options, err = p.parseSetProperties()
	case allow&actUnset != 0 && p.acceptWords("UNSET"):
		c.Keywords = "UNSET"
		c.Keys, err = p.parseUnsetProperties()
	case allow&actRename != 0 && p.curIs(kwRENAME):
		c.Keywords = "RENAME TO"
		var name *ast.ObjectName
		name, err = p.parseRenameTo()
		c.Names = []*ast.ObjectName{name}
	case allow&actVersions != 0:
		return p.parseObjectVersionAction(s, true)
	default:
		return false, nil
	}
	c.Loc.End = p.prev.Loc.End
	s.Clauses = append(s.Clauses, c)
	return true, err
}

// addObjectKeywordsClause appends a clause of keywords alone (SUSPEND, RESUME,
// STOP ALL, ...) once the caller has consumed them; start is where they began.
func (p *Parser) addObjectKeywordsClause(s *ast.ObjectStmt, keywords string, start int) *ast.ObjectClause {
	c := &ast.ObjectClause{Keywords: keywords, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}}
	s.Clauses = append(s.Clauses, c)
	return c
}

// parseObjectAsQuery reads AS <query> into a clause, as CORTEX SEARCH
// SERVICE's body is written. cur is AS.
func (p *Parser) parseObjectAsQuery(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if _, err := p.expect(kwAS); err != nil {
		return err
	}
	q, err := p.parseQueryExpr()
	if err != nil {
		return err
	}
	s.Clauses = append(s.Clauses, &ast.ObjectClause{Keywords: "AS", Query: q, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}})
	return nil
}

// nameParts counts the '.'-joined parts of a word value parsePropertyWord read,
// leaving out dots inside a quoted part.
func nameParts(words string) int {
	n, quoted := 1, false
	for _, r := range words {
		switch {
		case r == '"':
			quoted = !quoted
		case r == '.' && !quoted:
			n++
		}
	}
	return n
}
