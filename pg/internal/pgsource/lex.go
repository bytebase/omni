package pgsource

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A srcfile is one C, bison or flex file of PostgreSQL's source, with a view
// of it that holds only C code: code is src with comments, preprocessor
// directives, the contents of string and character literals, and whatever a
// .y or .l file holds that is not C, all replaced by spaces. Newlines stay,
// so an offset or line of code is the same in src. Everything structural
// (function boundaries, calls, argument lists) is read from code, so a name
// in a comment or a parenthesis in a message never counts; only literals are
// read from src.
type srcfile struct {
	rel   string // path under src/, slash-separated
	src   []byte
	code  []byte
	lines []int // offset of each line's first byte

	funcs []function
	// actions is the byte range of a .y or .l file's rules section, whose C
	// code runs inside the generated parse or lex function, actionFunc.
	actions    [2]int
	actionFunc string
	// macros holds each function-like macro the file defines: its name and
	// the code of its body, so that a call through one is still a call.
	macros map[string]string
	tokens []token // the identifiers of code, once the call graph reads them
}

// A function is one function definition.
type function struct {
	name        string
	nameAt      int // offset of the name
	open, close int // offsets of the body's braces
	params      []string
}

func (f *srcfile) line(off int) int {
	return sort.Search(len(f.lines), func(i int) bool { return f.lines[i] > off })
}

// funcAt names the function whose code holds off, or "".
func (f *srcfile) funcAt(off int) *function {
	i := sort.Search(len(f.funcs), func(i int) bool { return f.funcs[i].close >= off })
	if i < len(f.funcs) && f.funcs[i].nameAt <= off {
		return &f.funcs[i]
	}
	return nil
}

// funcName names the function that runs the code at off: a definition's
// name, or the generated parser or scanner for a grammar's actions.
func (f *srcfile) funcName(off int) string {
	if off >= f.actions[0] && off < f.actions[1] {
		return f.actionFunc
	}
	if fn := f.funcAt(off); fn != nil {
		return fn.name
	}
	return ""
}

func readSrcfile(root, rel string) (*srcfile, error) {
	b, err := os.ReadFile(filepath.Join(root, "src", filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	f := &srcfile{rel: rel, src: b, macros: map[string]string{}}
	f.lines = []int{0}
	for i, c := range b {
		if c == '\n' {
			f.lines = append(f.lines, i+1)
		}
	}
	switch filepath.Ext(rel) {
	case ".y":
		f.code = maskGrammar(b, false, f)
	case ".l":
		f.code = maskGrammar(b, true, f)
	default:
		m := newMasker(b, f)
		m.feed(0, len(b))
		f.code = m.out
	}
	f.findFunctions()
	return f, nil
}

// A masker writes the code view of C text, one range at a time, so a grammar
// file can feed it only the parts that are C. Its state carries across
// ranges.
type masker struct {
	src, out []byte
	file     *srcfile
	state    int
	lineHead bool // only whitespace since the last newline
	ppStart  int  // where the current directive began
}

const (
	inCode = iota
	inBlockComment
	inLineComment
	inString
	inChar
	inDirective
	inDirectiveBlockComment
)

func newMasker(src []byte, f *srcfile) *masker {
	out := make([]byte, len(src))
	for i, c := range src {
		if c == '\n' {
			out[i] = '\n'
		} else {
			out[i] = ' '
		}
	}
	return &masker{src: src, out: out, file: f, lineHead: true}
}

// feed writes the code view of src[from:to]. Bytes it does not copy stay
// blank.
func (m *masker) feed(from, to int) {
	src, out := m.src, m.out
	for i := from; i < to; i++ {
		c := src[i]
		switch m.state {
		case inCode:
			switch {
			case c == '/' && i+1 < len(src) && src[i+1] == '*':
				m.state = inBlockComment
				i++
			case c == '/' && i+1 < len(src) && src[i+1] == '/':
				m.state = inLineComment
				i++
			case c == '"':
				out[i] = c
				m.state = inString
			case c == '\'':
				out[i] = c
				m.state = inChar
			case c == '#' && m.lineHead:
				m.state = inDirective
				m.ppStart = i
			default:
				out[i] = c
			}
		case inBlockComment, inDirectiveBlockComment:
			if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				i++
				if m.state == inBlockComment {
					m.state = inCode
				} else {
					m.state = inDirective
				}
			}
		case inLineComment:
			if c == '\n' && src[i-1] != '\\' {
				m.state = inCode
			}
		case inString, inChar:
			quote := byte('"')
			if m.state == inChar {
				quote = '\''
			}
			switch c {
			case '\\':
				i++
			case quote:
				out[i] = c
				m.state = inCode
			case '\n':
				m.state = inCode // an unterminated literal ends with its line
			}
		case inDirective:
			switch {
			case c == '/' && i+1 < len(src) && src[i+1] == '*':
				m.state = inDirectiveBlockComment
				i++
			case c == '\n' && src[i-1] != '\\' && !(src[i-1] == '\r' && i >= 2 && src[i-2] == '\\'):
				m.directive(m.ppStart, i)
				m.state = inCode
			}
		}
		if c == '\n' {
			m.lineHead = true
		} else if c != ' ' && c != '\t' && c != '\r' && c != '\f' && c != '\v' {
			m.lineHead = false
		}
	}
}

var defineRE = regexp.MustCompile(`^#\s*define\s+([A-Za-z_][A-Za-z0-9_]*)\(([^)]*)\)`)

// directive records a function-like macro's body, with comments and literal
// contents blanked as code is.
func (m *masker) directive(from, to int) {
	if m.file == nil {
		return
	}
	sub := newMasker(m.src[from:to], nil)
	sub.lineHead = false
	sub.feed(0, to-from)
	text := strings.ReplaceAll(string(sub.out), "\\\n", " ")
	// the masker left the directive itself blank; read it raw up to the
	// name and parameters, which hold no comment
	head := strings.ReplaceAll(string(m.src[from:to]), "\\\n", " ")
	if mm := defineRE.FindStringSubmatchIndex(head); mm != nil {
		name := head[mm[2]:mm[3]]
		if mm[1] <= len(text) {
			m.file.macros[name] = text[mm[1]:]
		}
	}
}

// maskGrammar writes the code view of a bison (.y) or flex (.l) file: the C
// of its %{ %} blocks, of its rules' actions and of the code after the
// second %%. Code in the rules section runs in the generated yyparse or
// yylex, whose name the file's prefix option gives.
func maskGrammar(src []byte, flex bool, f *srcfile) []byte {
	m := newMasker(src, f)
	prefix := "yy"
	if mm := prefixRE.FindSubmatch(src); mm != nil {
		prefix = string(bytes.Join(mm[1:], nil))
	}
	if flex {
		f.actionFunc = prefix + "lex"
	} else {
		f.actionFunc = prefix + "parse"
	}
	lines := splitLines(src)
	section := 1
	inBlock := false // inside %{ %}
	inAction := false
	for _, ln := range lines {
		text := src[ln[0]:ln[1]]
		trimmed := bytes.TrimRight(text, " \t\r\n")
		if !inBlock && !inAction && bytes.Equal(trimmed, []byte("%%")) {
			section++
			if section == 2 {
				f.actions[0] = ln[1]
			} else if section == 3 {
				f.actions[1] = ln[0]
				m.feed(ln[1], len(src))
				break
			}
			continue
		}
		if inBlock {
			if bytes.HasPrefix(trimmed, []byte("%}")) {
				inBlock = false
				continue
			}
			m.feed(ln[0], ln[1])
			continue
		}
		if bytes.HasPrefix(text, []byte("%{")) || bytes.HasPrefix(text, []byte("%top{")) {
			inBlock = true
			continue
		}
		if section == 1 {
			continue // declarations: not C
		}
		if !flex {
			m.feed(ln[0], ln[1]) // a bison rules section lexes as C
			continue
		}
		// flex rules: a pattern at column 0, then its action
		if inAction {
			m.feed(ln[0], ln[1])
			inAction = braceDepth(m.out, f.actions[0], ln[1]) > 0
			continue
		}
		if len(trimmed) == 0 || text[0] == ' ' || text[0] == '\t' || bytes.HasPrefix(text, []byte("/*")) {
			m.feed(ln[0], ln[1])
			continue
		}
		if text[0] == '}' { // the end of a start-condition scope
			m.feed(ln[0]+1, ln[1])
			continue
		}
		end := patternEnd(text)
		rest := bytes.TrimSpace(text[end:])
		if text[0] == '<' && len(rest) == 0 && bytes.HasSuffix(text[:end], []byte(">{")) {
			continue // a start-condition scope opens
		}
		m.feed(ln[0]+end, ln[1])
		inAction = braceDepth(m.out, f.actions[0], ln[1]) > 0
	}
	if f.actions[1] == 0 {
		f.actions[1] = len(src)
	}
	return m.out
}

var prefixRE = regexp.MustCompile(`(?m)^%(?:name-prefix\s*=?\s*"([A-Za-z_]+)"|option\s+prefix="([A-Za-z_]+)"|define\s+api\.prefix\s*\{([A-Za-z_]+)\})`)

// braceDepth counts the unclosed braces of code[from:to].
func braceDepth(code []byte, from, to int) int {
	d := 0
	for _, c := range code[from:to] {
		switch c {
		case '{':
			d++
		case '}':
			d--
		}
	}
	return d
}

// patternEnd returns the offset in line just past a flex pattern: the first
// whitespace outside a quoted string, a character class or an escape.
func patternEnd(line []byte) int {
	inQuote, inClass := false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '\\':
			i++
		case inQuote:
			if c == '"' {
				inQuote = false
			}
		case inClass:
			if c == ']' {
				inClass = false
			}
		case c == '"':
			inQuote = true
		case c == '[':
			inClass = true
			if i+1 < len(line) && line[i+1] == '^' {
				i++
			}
			if i+1 < len(line) && line[i+1] == ']' {
				i++
			}
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			return i
		}
	}
	return len(line)
}

// splitLines returns each line's [start, end) with its newline included.
func splitLines(b []byte) [][2]int {
	var out [][2]int
	start := 0
	for i, c := range b {
		if c == '\n' {
			out = append(out, [2]int{start, i + 1})
			start = i + 1
		}
	}
	if start < len(b) {
		out = append(out, [2]int{start, len(b)})
	}
	return out
}

// findFunctions reads every function definition of the code view: a brace
// at the top level that follows a parameter list. PostgreSQL's style opens
// and closes a function body at column 0, so a brace there resynchronizes
// the count when conditional compilation leaves it unbalanced.
func (f *srcfile) findFunctions() {
	code := f.code
	depth := 0
	cur := -1 // index in f.funcs of the open function, or -1
	for i, c := range code {
		if i >= f.actions[0] && i < f.actions[1] {
			continue
		}
		col0 := i == 0 || code[i-1] == '\n'
		switch c {
		case '{':
			if depth > 0 && col0 {
				depth = 0
				cur = -1
			}
			if depth == 0 {
				cur = -1
				if fn, ok := f.definitionBefore(i); ok {
					f.funcs = append(f.funcs, fn)
					cur = len(f.funcs) - 1
				}
			}
			depth++
		case '}':
			depth--
			if col0 && depth != 0 {
				depth = 0
			}
			if depth <= 0 {
				depth = 0
				if cur >= 0 {
					f.funcs[cur].close = i
					cur = -1
				}
			}
		}
	}
	if cur >= 0 {
		f.funcs[cur].close = len(code) - 1
	}
}

// definitionBefore reads the function whose body opens at code[open]: the
// name before the parameter list that ends just before the brace.
func (f *srcfile) definitionBefore(open int) (function, bool) {
	code := f.code
	j := open - 1
	for j >= 0 && isSpace(code[j]) {
		j--
	}
	if j < 0 || code[j] != ')' {
		return function{}, false
	}
	closeParen := j
	lp := matchBack(code, j)
	if lp < 0 {
		return function{}, false
	}
	k := lp - 1
	for k >= 0 && isSpace(code[k]) {
		k--
	}
	end := k + 1
	for k >= 0 && isIdent(code[k]) {
		k--
	}
	name := string(code[k+1 : end])
	if name == "" || isKeyword(name) || (name[0] >= '0' && name[0] <= '9') {
		return function{}, false
	}
	fn := function{name: name, nameAt: k + 1, open: open}
	for _, p := range splitArgs(code, lp+1, closeParen) {
		ids := identRE.FindAllString(string(code[p[0]:p[1]]), -1)
		if len(ids) > 0 {
			fn.params = append(fn.params, ids[len(ids)-1])
		} else {
			fn.params = append(fn.params, "")
		}
	}
	return fn, true
}

var identRE = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

func isIdent(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

var keywords = map[string]bool{
	"if": true, "while": true, "for": true, "switch": true, "return": true, "sizeof": true,
	"case": true, "do": true, "else": true, "goto": true, "defined": true, "default": true,
	"break": true, "continue": true, "struct": true, "union": true, "enum": true, "typedef": true,
	"static": true, "const": true, "volatile": true, "extern": true, "inline": true,
	"unsigned": true, "signed": true, "int": true, "char": true, "long": true, "short": true,
	"void": true, "double": true, "float": true, "bool": true, "_Static_assert": true,
	"StaticAssertDecl": true, "StaticAssertStmt": true, "pg_attribute_noreturn": true,
}

func isKeyword(s string) bool { return keywords[s] }

// matchBack returns the offset of the '(' that the ')' at code[close]
// closes, or -1.
func matchBack(code []byte, close int) int {
	d := 0
	for i := close; i >= 0; i-- {
		switch code[i] {
		case ')':
			d++
		case '(':
			d--
			if d == 0 {
				return i
			}
		}
	}
	return -1
}

// matchForward returns the offset of the bracket that closes the one at
// code[open], or -1. It counts every kind of bracket, so a stray one in
// unbalanced code shows as a mismatch rather than a wrong span.
func matchForward(code []byte, open int) int {
	d := 0
	for i := open; i < len(code); i++ {
		switch code[i] {
		case '(', '[', '{':
			d++
		case ')', ']', '}':
			d--
			if d == 0 {
				if pair(code[open]) != code[i] {
					return -1
				}
				return i
			}
		}
	}
	return -1
}

func pair(c byte) byte {
	switch c {
	case '(':
		return ')'
	case '[':
		return ']'
	}
	return '}'
}

// splitArgs splits code[from:to] at its top-level commas, each part trimmed
// of surrounding whitespace.
func splitArgs(code []byte, from, to int) [][2]int {
	var out [][2]int
	d := 0
	start := from
	emit := func(end int) {
		s, e := start, end
		for s < e && isSpace(code[s]) {
			s++
		}
		for e > s && isSpace(code[e-1]) {
			e--
		}
		out = append(out, [2]int{s, e})
	}
	for i := from; i < to; i++ {
		switch code[i] {
		case '(', '[', '{':
			d++
		case ')', ']', '}':
			d--
		case ',':
			if d == 0 {
				emit(i)
				start = i + 1
			}
		}
	}
	emit(to)
	if len(out) == 1 && out[0][0] == out[0][1] {
		return nil
	}
	return out
}

// calls returns the offset of the '(' of each call of name in code[from:to].
func calls(code []byte, from, to int, name string) []int {
	var out []int
	n := len(name)
	for i := from; i+n <= to; {
		k := bytes.Index(code[i:to], []byte(name))
		if k < 0 {
			break
		}
		at := i + k
		i = at + n
		if at > 0 && isIdent(code[at-1]) || at+n < len(code) && isIdent(code[at+n]) {
			continue
		}
		j := at + n
		for j < to && isSpace(code[j]) {
			j++
		}
		if j < to && code[j] == '(' {
			out = append(out, j)
		}
	}
	return out
}
