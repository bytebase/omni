package analysis

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/parser"
)

// dataType is as much of a type as a column's name can lead into: the fields of
// a STRUCT, the element of an ARRAY, and the key and value of a MAP. A nil
// *dataType is a type that is not known.
type dataType struct {
	kind   string // in upper case, without what follows it
	fields []typedName
	args   []*dataType
}

type typedName struct {
	name string
	typ  *dataType
}

// readType reads a type as a sync stores it and as a CAST states it. What is no
// type has none.
func readType(text string) *dataType {
	tokens, err := parser.Tokenize(text)
	if err != nil {
		return nil
	}
	r := &typeReader{tokens: tokens}
	return r.read()
}

// readSchema reads the schema that from_json takes: a type, or the names and
// types of the fields of a struct.
func readSchema(text string) *dataType {
	tokens, err := parser.Tokenize(text)
	if err != nil {
		return nil
	}
	if len(tokens) > 1 && tokens[1].Text == "<" {
		return readType(text)
	}
	r := &typeReader{tokens: tokens}
	return &dataType{kind: "STRUCT", fields: r.fields("")}
}

// readParameters reads "name type, ..." in brackets, which declare the
// parameters and the columns of a function, from the bracket on. It returns the
// tokens after them.
func readParameters(tokens []parser.Token) ([]typedName, []parser.Token) {
	r := &typeReader{tokens: tokens, pos: 1}
	return r.fields(")"), r.tokens[min(r.pos, len(r.tokens)):]
}

type typeReader struct {
	tokens []parser.Token
	pos    int
	// closed counts the brackets that a >> or >>> has closed beside the one read.
	closed int
}

func (r *typeReader) text() string {
	if r.pos < len(r.tokens) {
		return r.tokens[r.pos].Text
	}
	return ""
}

func (r *typeReader) read() *dataType {
	if r.text() == "" {
		return nil
	}
	t := &dataType{kind: strings.ToUpper(r.text())}
	r.pos++
	if r.text() != "<" {
		return t
	}
	r.pos++
	if t.kind == "STRUCT" {
		t.fields = r.fields(">")
		return t
	}
	for r.text() != "" {
		t.args = append(t.args, r.read())
		if r.ends(">") {
			break
		}
	}
	return t
}

// fields reads names with their types up to the bracket end, past what else is
// said of each: NOT NULL, a COLLATE, a DEFAULT or a COMMENT.
func (r *typeReader) fields(end string) []typedName {
	var fields []typedName
	if r.text() == end {
		r.pos++
		return nil
	}
	for r.text() != "" {
		field := typedName{name: unquoted(r.text())}
		r.pos++
		if r.text() == ":" {
			r.pos++
		}
		field.typ = r.read()
		fields = append(fields, field)
		if r.ends(end) {
			break
		}
	}
	return fields
}

// ends skips to the comma after an item, and past it, or past the bracket end
// and says so.
func (r *typeReader) ends(end string) bool {
	if r.closed > 0 {
		r.closed--
		return true
	}
	depth := 0
	for ; r.text() != ""; r.pos++ {
		switch text := r.text(); {
		case depth == 0 && text == end:
			r.pos++
			return true
		case depth == 0 && end == ">" && strings.HasPrefix(text, ">>"):
			r.pos++
			r.closed += len(text) - 1
			return true
		case depth == 0 && text == ",":
			r.pos++
			return false
		case text == "(":
			depth++
		case text == ")":
			depth--
		default:
		}
	}
	return true
}

func unquoted(name string) string {
	if len(name) > 1 && name[0] == '`' {
		return strings.ReplaceAll(name[1:len(name)-1], "``", "`")
	}
	return name
}

// at returns the type of the part of a value that names lead to: a field of a
// struct, of every struct in an array, or the value a map has for a key. It is
// false when a value of the type has no such part.
func (t *dataType) at(names []string) (*dataType, bool) {
	for i, name := range names {
		if t == nil {
			return nil, true
		}
		switch {
		case t.kind == "STRUCT":
			at := slices.IndexFunc(t.fields, func(f typedName) bool { return strings.EqualFold(f.name, name) })
			if at < 0 {
				return nil, false
			}
			t = t.fields[at].typ
		case t.kind == "MAP" && len(t.args) == 2:
			t = t.args[1]
		case t.kind == "ARRAY" && len(t.args) == 1:
			element, ok := t.args[0].at(names[i:])
			return arrayOf(element), ok
		default:
			return nil, false
		}
	}
	return t, true
}

// element returns the type of value[index]; name is the index when that is a
// string.
func (t *dataType) element(name string) *dataType {
	switch {
	case t == nil:
	case t.kind == "ARRAY" && len(t.args) == 1:
		return t.args[0]
	case t.kind == "MAP" && len(t.args) == 2:
		return t.args[1]
	case t.kind == "STRUCT":
		field, _ := t.at([]string{name})
		return field
	default:
	}
	return nil
}

func arrayOf(element *dataType) *dataType {
	return &dataType{kind: "ARRAY", args: []*dataType{element}}
}
