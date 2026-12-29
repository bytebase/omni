package deparse

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// Statement is one statement of the script GET_DDL states for a database.
type Statement struct {
	// Kind is the object's kind as the statement states it: TRANSIENT TABLE,
	// SECURE VIEW, MASKING POLICY. A statement that is not a CREATE keeps its
	// verb: ALTER SCHEMA.
	Kind string
	// Schema and Name name the object. A schema's own statement has no Name, and
	// neither does a statement whose object is not known.
	Schema, Name string
	// Arguments is a routine's argument list, with its parentheses.
	Arguments string
	// Text is the statement without its terminator.
	Text string
}

// Split returns the statements of the script GET_DDL('DATABASE', ..., TRUE)
// states for database. No text is lost: a statement this does not know is
// returned as it is, in the schema whose statements it is among.
func Split(database, script string) []Statement {
	var statements []Statement
	schema := ""
	for _, text := range splitScript(script) {
		s := readHead(database, text)
		switch {
		case s.Schema != "":
			schema = s.Schema
		case !strings.HasSuffix(s.Kind, "DATABASE"):
			s.Schema = schema
		}
		statements = append(statements, s)
	}
	return statements
}

// splitScript cuts a script GET_DDL states into its statements.
//
// parser.Split does not fit the whole script. It reads BEGIN and DECLARE as the
// start of a block wherever they stand, and GET_DDL writes a column of that name
// unquoted. A statement that ends in a line comment has its semicolon inside the
// comment. Either would hide every statement after it, so a cut is made by what
// GET_DDL writes: a semicolon outside parentheses, and a CREATE OR REPLACE that
// starts a line after a semicolon, even one in a comment.
func splitScript(script string) []string {
	tokens := tokenize(script)
	var statements []string
	depth, first := 0, 0
	// body is the token a scripting body starts at, which holds semicolons.
	body := -1
	// cut ends a statement at the semicolon between two offsets, or at the last.
	cut := func(end, limit int) {
		if semicolon := strings.LastIndexByte(script[end:limit], ';'); semicolon >= 0 {
			limit = end + semicolon
		}
		end = limit
		if text := strings.TrimSpace(script[tokens[first].start:end]); text != "" {
			statements = append(statements, text)
		}
	}
	for i, t := range tokens {
		if i > first && depth == 0 && lineStart(script, t.start) && t.is("CREATE") && word(tokens, i+1, "OR") && word(tokens, i+2, "REPLACE") {
			end := tokens[i-1].end
			if strings.HasSuffix(strings.TrimSpace(script[end:t.start]), ";") && (body < 0 || closed(script[tokens[body].start:end])) {
				cut(end, t.start)
				first, body = i, -1
			}
		}
		switch t.text {
		case "(":
			depth++
		case ")":
			depth--
		case ";":
			if depth > 0 || body >= 0 && !closed(script[tokens[body].start:t.start]) {
				continue
			}
			cut(t.start, t.start)
			first, body, depth = i+1, -1, 0
		default:
			if body < 0 && depth == 0 && (t.is("BEGIN") || t.is("DECLARE")) && i > first && (tokens[i-1].is("AS") || tokens[i-1].is("THEN")) && holdsScript(tokens[first:i]) {
				body = i
			}
		}
	}
	if first < len(tokens) {
		cut(tokens[len(tokens)-1].end, len(script))
	}
	return statements
}

// closed reports whether a semicolon after body ends it, rather than one of the
// statements in it.
func closed(body string) bool {
	segments := parser.Split(body + ";")
	return len(segments) == 1 && segments[0].ByteEnd == len(body)
}

// holdsScript reports whether the statement head starts can hold a scripting
// body as it is, not in a literal.
func holdsScript(head []token) bool {
	return slices.ContainsFunc(head[:min(len(head), 8)], func(t token) bool {
		return t.is("TASK") || t.is("ALERT") || t.is("PROCEDURE")
	})
}

// lineStart reports whether offset is the first of a line of text.
func lineStart(text string, offset int) bool {
	return offset == 0 || text[offset-1] == '\n'
}

// readHead reads the kind and the name of the object a statement creates or
// alters. GET_DDL qualifies the name with the database, which ends the words of
// the kind.
func readHead(database, text string) Statement {
	s := Statement{Text: text}
	tokens := tokenize(text)
	i := 0
	if word(tokens, 0, "CREATE") {
		i = 1
		if word(tokens, 1, "OR") {
			i = 3
		}
	}
	for start := i; i < len(tokens); i++ {
		parts, end := readName(tokens, i)
		if parts == nil {
			return s
		}
		if parts[0] != database || len(parts) == 1 && !tokens[max(i-1, 0)].is("DATABASE") {
			if len(parts) > 1 || tokens[i].quoted() {
				return s
			}
			continue
		}
		words := make([]string, 0, i-start)
		for _, t := range tokens[start:i] {
			words = append(words, strings.ToUpper(t.text))
		}
		s.Kind = strings.Join(words, " ")
		switch len(parts) {
		case 2:
			s.Schema = parts[1]
		case 3:
			s.Schema, s.Name = parts[1], parts[2]
		}
		if strings.HasSuffix(s.Kind, "FUNCTION") || strings.HasSuffix(s.Kind, "PROCEDURE") {
			s.Arguments = parenthesized(text, tokens, end)
		}
		return s
	}
	return s
}

// parenthesized returns the text of the parentheses that open at tokens[i].
func parenthesized(text string, tokens []token, i int) string {
	depth := 0
	for j := i; j < len(tokens); j++ {
		switch tokens[j].text {
		case "(":
			depth++
		case ")":
			depth--
		}
		if depth == 0 {
			if j == i {
				return ""
			}
			return text[tokens[i].start:tokens[j].end]
		}
	}
	return ""
}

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
		sequence := parts[len(parts)-1] == "NEXTVAL" && len(parts) > 1
		if sequence {
			parts = parts[:len(parts)-1]
		}
		column := names.columns[t.start]
		if parts[0] == database && (len(parts) == 4 || len(parts) == 3 && (!column || sequence)) {
			e := edit{start: at(t.start), end: at(tokens[i+2].start)}
			if tokens[i+2].text == "." {
				e.end, e.text = at(tokens[i+3].start), publicSchema+"."
			}
			*edits = append(*edits, e)
			parts = parts[1:]
		}
		if sequence || !column && (names.objects[t.start] || names.unknown || stage || word(tokens, i-2, "FORMAT_NAME") || word(tokens, i-2, "FINALIZE")) {
			r.reads = append(r.reads, parts)
		}
		i = end - 1
	}
}

// nameArguments are the functions and options whose literal is a name.
var nameArguments = []string{"IDENTIFIER", "TABLE", "SYSTEM$STREAM_HAS_DATA", "FORMAT_NAME", "FILE_FORMAT", "ROOT_LOCATION"}

// holdsName reports whether the literal tokens[i] is a name, or a path in a
// stage: '@D.S.STAGE/file' after FROM, or in the IMPORTS list of a routine.
func holdsName(tokens []token, i int) bool {
	if inner, _ := decode(tokens[i].text); strings.HasPrefix(inner, "@") {
		list := i - 1
		for list > 0 && (tokens[list].text == "," || tokens[list].literal()) {
			list--
		}
		if word(tokens, i-1, "FROM") || word(tokens, list, "(") && word(tokens, list-2, "IMPORTS") {
			return true
		}
	}
	return i > 1 && slices.Contains([]string{"(", "=", "=>"}, tokens[i-1].text) &&
		slices.ContainsFunc(nameArguments, tokens[i-2].is)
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
