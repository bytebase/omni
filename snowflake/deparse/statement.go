package deparse

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// token is one token of a statement: its text, as the statement writes it, and
// the bytes it spans.
type token struct {
	text       string
	start, end int
}

func tokenize(text string) []token {
	read, _ := parser.Tokenize(text)
	tokens := make([]token, 0, len(read))
	for _, t := range read {
		if t.Loc.End > t.Loc.Start {
			tokens = append(tokens, token{text: text[t.Loc.Start:t.Loc.End], start: t.Loc.Start, end: t.Loc.End})
		}
	}
	return tokens
}

func (t token) is(keyword string) bool { return strings.EqualFold(t.text, keyword) }

func (t token) quoted() bool { return t.text[0] == '"' }

// literal reports whether the token is a string literal: '...', $$...$$ or
// X'...'.
func (t token) literal() bool {
	return t.text[0] == '\'' || strings.HasPrefix(t.text, "$$") || !t.quoted() && strings.HasSuffix(t.text, "'")
}

// identifier returns the name the token spells, and whether it spells one.
func (t token) identifier() (string, bool) {
	switch c := t.text[0]; {
	case c == '"':
		return strings.ReplaceAll(t.text[1:max(1, len(t.text)-1)], `""`, `"`), true
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '_':
		return strings.ToUpper(t.text), true
	}
	return "", false
}

func word(tokens []token, i int, keyword string) bool {
	return i >= 0 && i < len(tokens) && tokens[i].is(keyword)
}

// readName reads the name that starts at tokens[i] and returns its parts and
// the token after it. The schema that D..T leaves out is PUBLIC.
func readName(tokens []token, i int) (parts []string, end int) {
	for i < len(tokens) {
		part, ok := tokens[i].identifier()
		if !ok {
			// The star of T.* and the $1 of T.$1 are not a part of the name.
			break
		}
		parts = append(parts, part)
		i++
		if !word(tokens, i, ".") {
			break
		}
		i++
		if len(parts) == 1 && word(tokens, i, ".") {
			parts = append(parts, publicSchema)
			i++
		}
	}
	return parts, i
}

// rewritten is a statement whose names do not name its database.
type rewritten struct {
	text string
	// reads are the names of the objects the server looks up to run it.
	reads [][]string
}

// edit replaces the bytes of a statement from start to end.
type edit struct {
	start, end int
	text       string
}

// unqualify takes the database off every name text qualifies with it, so that
// the statement creates and reads the objects of the database it runs in. A
// literal and a comment keep their text, but for a literal that holds a name or
// SQL. sqlBody is whether a literal after AS is a routine's body in SQL.
func unqualify(database, text string, sqlBody bool) rewritten {
	var r rewritten
	var edits []edit
	collect(&r, &edits, database, text, sqlBody, readNames(text), func(offset int) int { return offset })
	slices.SortFunc(edits, func(a, b edit) int { return a.start - b.start })
	var b strings.Builder
	kept := 0
	for _, e := range edits {
		b.WriteString(text[kept:e.start])
		b.WriteString(e.text)
		kept = e.end
	}
	b.WriteString(text[kept:])
	r.text = b.String()
	return r
}

// collect finds the edits unqualify makes in text and the names text reads. at
// maps an offset of text to one of the statement text is a part of, and names
// are the ones the parser finds in text.
func collect(r *rewritten, edits *[]edit, database, text string, sqlBody bool, names parsedNames, at func(int) int) {
	tokens := tokenize(text)
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		if t.literal() {
			name := holdsName(tokens, i)
			if name || word(tokens, i-1, "IMMEDIATE") || sqlBody && word(tokens, i-1, "AS") {
				inner, offsets := decode(t.text)
				innerNames := parsedNames{unknown: true}
				if !name {
					innerNames = readNames(inner)
				}
				collect(r, edits, database, inner, false, innerNames, func(offset int) int { return at(t.start + offsets[offset]) })
			}
			continue
		}
		parts, end := readName(tokens, i)
		if parts == nil || i > 0 && tokens[i-1].text == ":" {
			// A path into a value (V:a.b.c) names no object.
			i = max(i, end-1)
			continue
		}
		stage := word(tokens, i-1, "@")
		if stage {
			if word(tokens, end, "%") && end+1 < len(tokens) {
				// The stage of a table: @S.%T.
				if table, ok := tokens[end+1].identifier(); ok {
					parts, end = append(parts, table), end+2
				}
			}
			// The path in the stage is not a name.
			for end < len(tokens) && tokens[end].start == tokens[end-1].end && tokens[end].text != ")" && tokens[end].text != "," && tokens[end].text != ";" {
				end++
			}
		}
		column := names.columns[t.start]
		object := names.objects[t.start] || stage || word(tokens, i-2, "FORMAT_NAME") || word(tokens, i-2, "FINALIZE")
		sequence := !object && len(parts) > 1 && parts[len(parts)-1] == "NEXTVAL"
		if sequence {
			parts = parts[:len(parts)-1]
		}
		if parts[0] == database && (len(parts) == 4 || len(parts) == 3 && (!column || sequence)) {
			e := edit{start: at(t.start), end: at(tokens[i+2].start)}
			if tokens[i+2].text == "." {
				e.end, e.text = at(tokens[i+3].start), publicSchema+"."
			}
			*edits = append(*edits, e)
			parts = parts[1:]
		}
		if sequence || !column && (object || names.unknown) {
			r.reads = append(r.reads, parts)
		}
		i = end - 1
	}
}

// nameFunctions and nameOptions are the functions and the options whose literal
// is a name.
var (
	nameFunctions = []string{"IDENTIFIER", "TABLE", "SYSTEM$STREAM_HAS_DATA"}
	nameOptions   = []string{"FORMAT_NAME", "FILE_FORMAT", "ROOT_LOCATION"}
)

// holdsName reports whether the literal tokens[i] is a name, or a path in a
// stage: '@D.S.STAGE/file' after FROM or LOCATION =>, or in the IMPORTS list of a
// routine.
func holdsName(tokens []token, i int) bool {
	if inner, _ := decode(tokens[i].text); strings.HasPrefix(inner, "@") {
		list := i - 1
		for list > 0 && (tokens[list].text == "," || tokens[list].literal()) {
			list--
		}
		if word(tokens, i-1, "FROM") || word(tokens, i-1, "=>") && word(tokens, i-2, "LOCATION") || word(tokens, list, "(") && word(tokens, list-2, "IMPORTS") {
			return true
		}
	}
	switch {
	case i < 2:
		return false
	case word(tokens, i-1, "("):
		return slices.ContainsFunc(nameFunctions, tokens[i-2].is)
	case word(tokens, i-1, "=>"):
		return slices.ContainsFunc(nameOptions, tokens[i-2].is)
	case !word(tokens, i-1, "="):
		return false
	case word(tokens, i-2, "FORMAT_NAME"):
		return word(tokens, i-3, "(") && word(tokens, i-4, "=") && word(tokens, i-5, "FILE_FORMAT")
	}
	return slices.ContainsFunc(nameOptions, tokens[i-2].is) && !inExpression(tokens, i-2)
}

// inExpression reports whether the word tokens[i] is a column, as in WHERE
// FILE_FORMAT = 'a', and not an option, which follows a name or a value.
func inExpression(tokens []token, i int) bool {
	if i == 0 {
		return true
	}
	before := tokens[i-1]
	if _, ok := before.identifier(); ok {
		return slices.ContainsFunc(expressionKeywords, before.is)
	}
	return before.text != ")" && !before.literal() && (before.text[0] < '0' || before.text[0] > '9')
}

// expressionKeywords are the keywords an expression can follow.
var expressionKeywords = []string{
	"AND", "BETWEEN", "BY", "CASE", "DISTINCT", "ELSE", "ELSEIF", "HAVING", "IF", "ILIKE", "LIKE", "NOT", "ON", "OR",
	"QUALIFY", "RETURN", "RLIKE", "SELECT", "SET", "THEN", "UNTIL", "WHEN", "WHERE", "WHILE",
}

// parsedNames are the offsets at which a statement names an object and a column.
type parsedNames struct {
	objects, columns map[int]bool
	// unknown is whether the parser does not read the statement, so that any
	// name in it can be an object's.
	unknown bool
}

func readNames(text string) parsedNames {
	names := parsedNames{objects: map[int]bool{}, columns: map[int]bool{}}
	var nodes []ast.Node
	if file, err := parser.Parse(text); err == nil {
		nodes = file.Stmts
	} else if expression, errs := parser.ParseExpr(text); len(errs) == 0 {
		nodes = []ast.Node{expression}
	} else {
		names.unknown = true
		return names
	}
	for _, node := range nodes {
		ast.Inspect(node, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ObjectName:
				names.objects[n.Loc.Start] = true
			case *ast.ColumnRef:
				names.columns[n.Loc.Start] = true
			default:
			}
			return true
		})
	}
	return names
}

// decode returns what a string literal holds, and the offset in the literal of
// each byte of it and of its end.
func decode(literal string) (string, []int) {
	if strings.HasPrefix(literal, "$$") {
		inner := literal[2 : len(literal)-2]
		offsets := make([]int, len(inner)+1)
		for i := range offsets {
			offsets[i] = i + 2
		}
		return inner, offsets
	}
	var b strings.Builder
	offsets := make([]int, 0, len(literal))
	for i := 1; i < len(literal)-1; i++ {
		offsets = append(offsets, i)
		c := literal[i]
		if c == '\'' || c == '\\' {
			i++
			c = literal[i]
			if literal[i-1] == '\\' {
				switch c {
				case 'n':
					c = '\n'
				case 't':
					c = '\t'
				case 'r':
					c = '\r'
				}
			}
		}
		b.WriteByte(c)
	}
	return b.String(), append(offsets, len(literal)-1)
}
