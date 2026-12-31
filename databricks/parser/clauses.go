package parser

import (
	"errors"
	"strconv"
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// The words and small clauses that the statements of the Databricks SQL
// reference share. A word the lexer has no keyword token for is matched by
// its text, so a quoted name never reads as one.

// atWords reports whether the coming tokens are these words, in upper case.
func (p *Parser) atWords(words ...string) bool {
	p.compare(words)
	for i, w := range words {
		if !isWord(p.peek(i), w) {
			return false
		}
	}
	return true
}

// matchWords consumes these words when they come next, all or none.
func (p *Parser) matchWords(words ...string) bool {
	if !p.atWords(words...) {
		return false
	}
	for range words {
		p.advance()
	}
	return true
}

// matchAnyWord consumes the coming word when it is one of these.
func (p *Parser) matchAnyWord(words ...string) bool {
	for _, w := range words {
		if p.matchWords(w) {
			return true
		}
	}
	return false
}

func (p *Parser) expectWords(words ...string) error {
	for _, w := range words {
		if !p.matchWords(w) {
			return p.errorf("expected %s, got %q", w, p.cur().Text)
		}
	}
	return nil
}

// clauseSet refuses a clause written twice, as the workspace does with
// DUPLICATE_CLAUSES.
type clauseSet map[string]bool

func (p *Parser) once(seen clauseSet, clause string) error {
	if seen[clause] {
		return p.errorf("duplicate %s clause", clause)
	}
	seen[clause] = true
	return nil
}

// firstComplete runs each form from the current position until one reads the
// whole statement. Databricks parses with ANTLR, which tries every
// alternative of a rule over the whole statement, so a word such as TABLE is
// a keyword in one form and an object's name in the next.
func (p *Parser) firstComplete(forms ...func() error) error {
	for i, form := range forms {
		forms[i] = func() error {
			if err := form(); err != nil {
				return err
			}
			if !p.isStatementEnd() {
				return p.errorf("unexpected token %q", p.cur().Text)
			}
			return nil
		}
	}
	return p.firstOf(forms...)
}

// firstOf runs each form from the current position until one parses. The
// error of the form that read furthest is returned when none does.
func (p *Parser) firstOf(forms ...func() error) error {
	start := p.save()
	var furthest error
	furthestPos := -1
	for _, form := range forms {
		p.restore(start)
		err := form()
		if err == nil {
			return nil
		}
		var pe *ParseError
		if errors.As(err, &pe) && pe.Position > furthestPos {
			furthest, furthestPos = err, pe.Position
		}
	}
	return furthest
}

// stmtFrom builds a statement that ends at the last token read.
func (p *Parser) stmtFrom(start int, kind StmtKind, objectType, target string) *ParsedStmt {
	return &ParsedStmt{
		Kind:       kind,
		ObjectType: objectType,
		Target:     target,
		Loc:        ast.Loc{Start: start, End: p.prevEnd()},
	}
}

// atParameterMarker reports whether a parameter marker, `?` or `:name`, comes
// at offset (sql-ref-parameter-marker).
func (p *Parser) atParameterMarker(offset int) bool {
	switch p.peek(offset).Kind {
	case tokQuestion:
		return true
	case tokColon:
		return p.peek(offset + 1).Kind.isIdentifier()
	}
	return false
}

func (p *Parser) matchParameterMarker() bool {
	if !p.atParameterMarker(0) {
		return false
	}
	at := p.pos + 1
	if p.advance().Kind == tokColon {
		p.advance()
		p.markers.named = at
	} else {
		p.markers.positional = at
	}
	return true
}

// parseIntegerLit parses an INTEGER_VALUE, or a parameter marker in its
// place.
func (p *Parser) parseIntegerLit() error {
	if p.matchParameterMarker() {
		return nil
	}
	_, err := p.expect(tokInt)
	return err
}

// isPartCount reports whether a parsed name has exactly n parts.
func isPartCount(name string, n int) bool {
	return len(splitMultipartIdent(name)) == n
}

// parsePrincipal parses one principal (sql-ref-principal): a single
// identifier. The workspace takes no string, no list and no USER or GROUP
// prefix here.
func (p *Parser) parsePrincipal() error {
	_, err := p.parseErrorCapturingIdentifier()
	return err
}

func (p *Parser) parsePrincipalList() error {
	_, err := p.parseIdentifierSeq()
	return err
}

// atOwnerTo reports whether [SET] OWNER TO comes next.
func (p *Parser) atOwnerTo() bool {
	return p.atWords("OWNER", "TO") || p.atWords("SET", "OWNER", "TO")
}

// parseOwnerTo parses [SET] OWNER TO principal.
func (p *Parser) parseOwnerTo() error {
	p.matchWords("SET")
	if err := p.expectWords("OWNER", "TO"); err != nil {
		return err
	}
	return p.parsePrincipal()
}

func (p *Parser) parseRenameTo() error {
	if err := p.expectWords("RENAME", "TO"); err != nil {
		return err
	}
	_, err := p.parseErrorCapturingIdentifier()
	return err
}

func (p *Parser) atTagsClause() bool {
	return p.atWords("SET", "TAGS") || p.atWords("UNSET", "TAGS")
}

// parseTagsClause parses SET TAGS (...) or UNSET TAGS (...)
// (sql-ref-syntax-ddl-alter-table). A SET list holds either 'key' = 'value'
// pairs or bare keys; the workspace refuses a list that mixes them.
func (p *Parser) parseTagsClause() error {
	set := p.matchWords("SET")
	if !set {
		if err := p.expectWords("UNSET"); err != nil {
			return err
		}
	}
	if err := p.expectWords("TAGS"); err != nil {
		return err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	pairs := false
	for i := 0; ; i++ {
		if err := p.parseStringLit(); err != nil {
			return err
		}
		if i == 0 {
			pairs = set && p.cur().Kind == tokEq
		}
		if pairs {
			if _, err := p.expect(tokEq); err != nil {
				return err
			}
			if err := p.parseStringLit(); err != nil {
				return err
			}
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseRetainDropped parses RETAIN DROPPED (FOR | TO) n (HOURS | DAYS | WEEKS)
// (sql-ref-syntax-ddl-create-catalog).
func (p *Parser) parseRetainDropped(preposition string) error {
	if err := p.expectWords("RETAIN", "DROPPED", preposition); err != nil {
		return err
	}
	if err := p.parseIntegerLit(); err != nil {
		return err
	}
	return p.parseRetentionUnit()
}

func (p *Parser) parseRetentionUnit() error {
	if !p.matchAnyWord("HOUR", "HOURS", "DAY", "DAYS", "WEEK", "WEEKS") {
		return p.errorf("expected HOURS, DAYS or WEEKS, got %q", p.cur().Text)
	}
	return nil
}

// atPredictiveOptimization reports whether (ENABLE | DISABLE | INHERIT) PREDICTIVE
// OPTIMIZATION comes next.
func (p *Parser) atPredictiveOptimization() bool {
	return isWord(p.peek(1), "PREDICTIVE") &&
		(p.atWords("ENABLE") || p.atWords("DISABLE") || p.atWords("INHERIT"))
}

func (p *Parser) parsePredictiveOptimization() error {
	p.advance()
	return p.expectWords("PREDICTIVE", "OPTIMIZATION")
}

func (p *Parser) parseManagedLocation() error {
	if err := p.expectWords("MANAGED", "LOCATION"); err != nil {
		return err
	}
	return p.parseStringLit()
}

// parseOptionList parses OPTIONS (key [=] value, ...) whose values are
// expressions, as secret('scope', 'key') is
// (sql-ref-syntax-ddl-create-connection).
func (p *Parser) parseOptionList() error {
	_, err := p.parseOptionKeys()
	return err
}

// parseOptionKeys is parseOptionList and returns the first key written twice.
func (p *Parser) parseOptionKeys() (string, error) {
	if err := p.expectWords("OPTIONS"); err != nil {
		return "", err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return "", err
	}
	seen := map[string]bool{}
	repeated := ""
	for {
		key, err := p.parsePropertyKey()
		if err != nil {
			return "", err
		}
		if seen[key] {
			repeated = key
		}
		seen[key] = true
		p.match(tokEq)
		if _, err := p.parseExpression(); err != nil {
			return "", err
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return repeated, err
}

// parseLooseProperties parses the PROPERTIES list of a recipient, where a key
// may stand alone (sql-ref-syntax-ddl-create-recipient).
func (p *Parser) parseLooseProperties() error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	for {
		if _, err := p.parsePropertyKey(); err != nil {
			return err
		}
		if p.match(tokEq) || (p.cur().Kind != tokComma && p.cur().Kind != tokRParen) {
			if err := p.parsePropertyValue(); err != nil {
				return err
			}
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseCredentialClause parses WITH ([STORAGE] CREDENTIAL name).
func (p *Parser) parseCredentialClause(allowStorage bool) error {
	if err := p.expectWords("WITH"); err != nil {
		return err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if allowStorage {
		p.matchWords("STORAGE")
	}
	if err := p.expectWords("CREDENTIAL"); err != nil {
		return err
	}
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return err
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseLikePattern parses [LIKE] 'pattern', if there is one.
func (p *Parser) parseLikePattern() error {
	if p.match(kwLIKE) || p.atStringLit() {
		return p.parseStringLit()
	}
	return nil
}

// parseLimitInteger parses LIMIT n, if there is one.
func (p *Parser) parseLimitInteger() error {
	if !p.match(kwLIMIT) {
		return nil
	}
	return p.parseIntegerLit()
}

// parseUUIDLit parses a string holding a UUID (sql-ref-syntax-ddl-undrop-table).
func (p *Parser) parseUUIDLit() error {
	tok := p.cur()
	if err := p.parseStringLit(); err != nil {
		return err
	}
	if tok.Kind != tokString && tok.Kind != tokDoubleQuoted {
		return nil
	}
	groups := strings.Split(unquoteStringLit(tok.Text), "-")
	if len(groups) != 5 {
		return p.errorf("invalid UUID %s", tok.Text)
	}
	for _, g := range groups {
		if _, err := strconv.ParseUint(g, 16, 64); err != nil {
			return p.errorf("invalid UUID %s", tok.Text)
		}
	}
	return nil
}

// nameParts says what name a securable's keyword is followed by.
type nameParts int

const (
	noName nameParts = iota
	oneName
	columnName // at least table.column
	stringOrName
	anyName
)

func (p *Parser) parseNameOf(parts nameParts) (string, error) {
	switch parts {
	case noName:
		return "", nil
	case oneName:
		return p.parseErrorCapturingIdentifier()
	case stringOrName:
		if p.atStringLit() {
			return p.parseStringName()
		}
		return p.parseErrorCapturingIdentifier()
	case columnName:
		name, err := p.parseMultipartIdentifier()
		if err == nil && !isQualifiedIdent(name) {
			err = p.errorf("a column name must be qualified by its table")
		}
		return name, err
	}
	return p.parseMultipartIdentifier()
}

// securable is one form of an object that privileges, tags, comments and
// policies are attached to (sql-ref-privileges).
type securable struct {
	words string // as `EXTERNAL LOCATION`
	name  nameParts
}

// parseSecurable parses one of the forms, or a bare table name. What follows
// the object decides whether its first word is the form's keyword or the
// name: `DENY SELECT ON SCHEMA TO a` denies on a table named schema. It
// returns the words of the form, empty for a bare name.
func (p *Parser) parseSecurable(forms []securable, follows func() bool) (string, string, error) {
	start := p.save()
	for _, form := range forms {
		if !p.matchWords(strings.Fields(form.words)...) {
			continue
		}
		name, err := p.parseNameOf(form.name)
		if err == nil && follows() {
			return form.words, name, nil
		}
		p.restore(start)
	}
	name, err := p.parseMultipartIdentifier()
	if err != nil {
		return "", "", err
	}
	if !follows() {
		return "", "", p.errorf("unexpected token %q after object name", p.cur().Text)
	}
	return "", name, nil
}
