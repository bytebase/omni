package driver

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// tableStatement is what SHOW CREATE TABLE states of a table or a materialized
// view that DESCRIBE FORMATTED does not, or states in a form that cannot be read
// back: it joins names and values with commas, pads a property's value with
// spaces, and leaves out whether a constraint is enforced.
type tableStatement struct {
	partitionColumns    []string
	partitionSpec       string
	bucketColumns       []string
	sortColumns         []sortColumn
	buckets             int32
	skewedColumns       []string
	skewedValues        [][]string
	skewedAsDirectories bool
	storageHandler      string
	serdeProperties     map[string]string
	properties          map[string]string
	constraints         []statedConstraint
}

type sortColumn struct {
	name       string
	descending bool
}

// statedConstraint is the name and the options a stated constraint has. Hive
// leaves a DEFAULT's name out, so its column says which one it is.
type statedConstraint struct {
	name, column, options string
}

// readTableStatement reads a stated CREATE TABLE and the ALTER TABLE lines Hive
// writes after it. A clause it does not know is an error, so that a definition
// never leaves one out without a word.
func readTableStatement(stmt string) (*tableStatement, error) {
	r := &reader{text: stmt}
	s := &tableStatement{}
	for {
		t := r.next()
		if t.kind == end {
			return nil, r.failure("no column list")
		}
		if t.is("(") {
			break
		}
	}
	r.skipGroup()
	for {
		start := r.pos
		t := r.next()
		switch {
		case r.err != nil:
			return nil, r.err
		case t.kind == end:
			return s, nil
		case t.is("COMMENT"), t.is("LOCATION"):
			r.expect(text)
		case t.is("PARTITIONED"):
			r.words("BY")
			spec := r.next()
			if !spec.is("SPEC") {
				if !spec.is("(") {
					return nil, r.failure("PARTITIONED BY")
				}
				s.partitionColumns = r.firstNames()
				continue
			}
			r.words("(")
			open := r.pos
			r.skipGroup()
			if r.err == nil {
				s.partitionSpec = strings.Join(strings.Fields(r.text[open:r.pos-1]), " ")
			}
		case t.is("CLUSTERED"):
			r.words("BY", "(")
			s.bucketColumns = r.firstNames()
		case t.is("SORTED"):
			r.words("BY", "(")
			s.sortColumns = r.sortColumns()
		case t.is("INTO"):
			n, err := strconv.ParseInt(r.expect(word), 10, 32)
			if err != nil {
				return nil, r.failure("INTO BUCKETS")
			}
			s.buckets = int32(n)
			r.words("BUCKETS")
		case t.is("SKEWED"):
			r.words("BY", "(")
			s.skewedColumns = r.firstNames()
			r.words("ON", "(")
			s.skewedValues = r.valueLists()
		case t.is("ROW"):
			r.words("FORMAT", "SERDE")
			r.expect(text)
		case t.is("WITH"):
			r.words("SERDEPROPERTIES", "(")
			s.serdeProperties = r.properties()
		case t.is("STORED"):
			switch t := r.next(); {
			case t.is("BY"):
				s.storageHandler = r.expect(text)
			case t.is("AS"):
				if t := r.next(); t.is("DIRECTORIES") {
					s.skewedAsDirectories = true
				} else if t.is("INPUTFORMAT") {
					r.expect(text)
					r.words("OUTPUTFORMAT")
					r.expect(text)
				} else {
					return nil, r.failure("STORED AS")
				}
			default:
				return nil, r.failure("STORED")
			}
		case t.is("TBLPROPERTIES"):
			rest := ""
			var err error
			if s.properties, rest, err = readTableProperties(stmt[r.pos:]); err != nil {
				return nil, err
			}
			s.constraints, err = readConstraints(rest)
			return s, err
		case t.is("ALTER"):
			var err error
			s.constraints, err = readConstraints(stmt[start:])
			return s, err
		default:
			return nil, r.failure("a clause that begins with " + t.text)
		}
		if r.err != nil {
			return nil, r.err
		}
	}
}

// readTableProperties reads the list after TBLPROPERTIES, and returns the text
// after it. Hive writes a property a line and escapes its value, but not its
// key, so a quote in the text does not end a key: '=' does.
func readTableProperties(list string) (map[string]string, string, error) {
	failure := errors.New("the stated TBLPROPERTIES cannot be read")
	_, list, ok := strings.Cut(list, "(")
	if !ok {
		return nil, "", failure
	}
	properties := map[string]string{}
	entry := ""
	for list != "" {
		var line string
		line, list, _ = strings.Cut(list, "\n")
		entry += line
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" {
			entry = ""
			continue
		}
		body, more := strings.CutSuffix(trimmed, "',")
		last := false
		if !more {
			body, last = strings.CutSuffix(trimmed, "')")
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(body, "'"), "'='")
		if !ok || !more && !last {
			// A release that does not escape a line break continues the value.
			entry += "\n"
			continue
		}
		properties[key] = unescapeLiteral(value)
		if last {
			return properties, list, nil
		}
		entry = ""
	}
	return nil, "", failure
}

// readConstraints reads the ALTER TABLE statements that follow a stated CREATE
// TABLE, for the options that end each.
func readConstraints(statements string) ([]statedConstraint, error) {
	r := &reader{text: statements}
	var constraints []statedConstraint
	for {
		var tokens []token
		for {
			t := r.next()
			if r.err != nil {
				return nil, r.err
			}
			if t.kind == end || t.is(";") {
				break
			}
			// A server that ends no statement starts the next on a line of its own.
			if t.is("ALTER") && len(tokens) > 0 {
				r.pos -= len("ALTER")
				break
			}
			tokens = append(tokens, t)
		}
		if len(tokens) == 0 {
			if r.pos >= len(r.text) {
				return constraints, nil
			}
			continue
		}
		var c statedConstraint
		at := -1
		for i, t := range tokens {
			if t.is("COLUMN") && i+1 < len(tokens) {
				c.column = tokens[i+1].text
			}
			if t.is("CONSTRAINT") {
				at = i
				break
			}
		}
		if at < 0 || at+4 >= len(tokens) {
			return nil, r.failure("a constraint")
		}
		if tokens[at+1].kind == name {
			c.name = tokens[at+1].text
		}
		options := tokens[len(tokens)-3:]
		if !options[0].is("ENABLE") && !options[0].is("DISABLE") {
			return nil, r.failure("the options of a constraint")
		}
		c.options = options[0].text + " " + options[1].text + " " + options[2].text
		constraints = append(constraints, c)
	}
}

// readViewStatement reads a stated CREATE VIEW: the columns it is partitioned
// on, and its query.
func readViewStatement(stmt string) (partitionColumns []string, query string, err error) {
	r := &reader{text: stmt}
	for {
		t := r.next()
		switch {
		case r.err != nil:
			return nil, "", r.err
		case t.kind == end:
			return nil, "", r.failure("no query")
		case t.is("PARTITIONED"):
			r.words("ON", "(")
			partitionColumns = r.firstNames()
		case t.is("AS"):
			return partitionColumns, strings.TrimSpace(stmt[r.pos:]), nil
		}
	}
}

type tokenKind int

const (
	end tokenKind = iota
	// name is a backquoted identifier, and text a literal; a token holds what
	// each spells.
	name
	text
	// word is a keyword or a number, and symbol any other character.
	word
	symbol
)

type token struct {
	kind tokenKind
	text string
}

// is reports whether t is the keyword or the symbol s.
func (t token) is(s string) bool { return (t.kind == word || t.kind == symbol) && t.text == s }

// reader reads the tokens of a statement Hive states. Its first error stops it.
type reader struct {
	text string
	pos  int
	err  error
}

func (r *reader) failure(what string) error {
	if r.err == nil {
		r.err = fmt.Errorf("the stated definition has %s that cannot be read", what)
	}
	return r.err
}

func (r *reader) next() token {
	for r.pos < len(r.text) && strings.IndexByte(" \t\r\n", r.text[r.pos]) >= 0 {
		r.pos++
	}
	if r.err != nil || r.pos >= len(r.text) {
		return token{}
	}
	start := r.pos
	switch c := r.text[start]; {
	case c == '`':
		// Hive spells an identifier's own backquote as two.
		for i := start + 1; i < len(r.text); i++ {
			if r.text[i] != '`' {
				continue
			}
			if i+1 < len(r.text) && r.text[i+1] == '`' {
				i++
				continue
			}
			r.pos = i + 1
			return token{name, strings.ReplaceAll(r.text[start+1:i], "``", "`")}
		}
		_ = r.failure("an unterminated identifier")
		return token{}
	case c == '\'' || c == '"':
		for i := start + 1; i < len(r.text); i++ {
			if r.text[i] == '\\' {
				i++
				continue
			}
			if r.text[i] == c {
				r.pos = i + 1
				return token{text, unescapeLiteral(r.text[start+1 : i])}
			}
		}
		_ = r.failure("an unterminated literal")
		return token{}
	case wordByte(c):
		for r.pos < len(r.text) && wordByte(r.text[r.pos]) {
			r.pos++
		}
		return token{word, r.text[start:r.pos]}
	default:
		r.pos++
		return token{symbol, r.text[start:r.pos]}
	}
}

func wordByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_' || c >= 0x80
}

// expect reads a token of the kind and returns what it spells.
func (r *reader) expect(kind tokenKind) string {
	t := r.next()
	if t.kind != kind {
		_ = r.failure("an unexpected " + strconv.Quote(t.text))
	}
	return t.text
}

// words reads the keywords or symbols.
func (r *reader) words(want ...string) {
	for _, w := range want {
		if t := r.next(); !t.is(w) {
			_ = r.failure("an unexpected " + strconv.Quote(t.text))
			return
		}
	}
}

// skipGroup reads past the parenthesis that closes the one just read.
func (r *reader) skipGroup() {
	for depth := 1; depth > 0; {
		switch t := r.next(); {
		case t.kind == end:
			_ = r.failure("an unclosed parenthesis")
			return
		case t.is("("):
			depth++
		case t.is(")"):
			depth--
		}
	}
}

// firstNames reads a parenthesized list whose elements each begin with a name,
// and returns the names.
func (r *reader) firstNames() []string {
	var names []string
	for {
		names = append(names, r.expect(name))
		for {
			t := r.next()
			if t.is(")") {
				return names
			}
			if t.is(",") {
				break
			}
			if t.is("(") {
				r.skipGroup()
			}
			if t.kind == end {
				_ = r.failure("an unclosed parenthesis")
				return nil
			}
		}
	}
}

func (r *reader) sortColumns() []sortColumn {
	var columns []sortColumn
	for {
		column := sortColumn{name: r.expect(name)}
		t := r.next()
		if t.is("ASC") || t.is("DESC") {
			column.descending = t.is("DESC")
			t = r.next()
		}
		columns = append(columns, column)
		if t.is(")") {
			return columns
		}
		if !t.is(",") {
			_ = r.failure("SORTED BY")
			return nil
		}
	}
}

// valueLists reads the values after SKEWED BY ... ON.
func (r *reader) valueLists() [][]string {
	var lists [][]string
	for {
		r.words("(")
		var list []string
		for {
			list = append(list, r.expect(text))
			t := r.next()
			if t.is(")") {
				break
			}
			if !t.is(",") {
				_ = r.failure("SKEWED BY")
				return nil
			}
		}
		lists = append(lists, list)
		t := r.next()
		if t.is(")") {
			return lists
		}
		if !t.is(",") {
			_ = r.failure("SKEWED BY")
			return nil
		}
	}
}

func (r *reader) properties() map[string]string {
	properties := map[string]string{}
	for {
		key := r.expect(text)
		r.words("=")
		properties[key] = r.expect(text)
		t := r.next()
		if t.is(")") {
			return properties
		}
		if !t.is(",") {
			_ = r.failure("SERDEPROPERTIES")
			return nil
		}
	}
}

// unescapeLiteral reads the inside of a literal Hive writes in a statement.
func unescapeLiteral(value string) string { return unescape(value, false) }

// unescapeDescribed reads a value DESCRIBE FORMATTED renders: the formatter
// escapes a parameter Java's way, so a quote comes back as \" and a backslash
// as \\, which is not the value that was stored.
func unescapeDescribed(value string) string { return unescape(value, true) }

// unescape reads the escapes Hive writes. keep leaves the backslash of any
// other.
func unescape(value string, keep bool) string {
	if !strings.Contains(value, `\`) {
		return value
	}
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] != '\\' || i+1 == len(value) {
			b.WriteByte(value[i])
			continue
		}
		i++
		switch value[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'u':
			if i+5 <= len(value) {
				if code, err := strconv.ParseUint(value[i+1:i+5], 16, 16); err == nil {
					b.WriteRune(rune(code))
					i += 4
					continue
				}
			}
			b.WriteString(`\u`)
		case '\\', '\'', '"':
			b.WriteByte(value[i])
		default:
			if keep {
				b.WriteByte('\\')
			}
			b.WriteByte(value[i])
		}
	}
	return b.String()
}
