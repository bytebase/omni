package mysqlsource

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// A Site is a place in the server's source that raises an error.
type Site struct {
	File string // its path in the tree: sql/sql_table.cc
	// Func is the function it is in ("Sql_cmd_create_trigger::execute"),
	// or, for a grammar action, the parser's ("MYSQLparse"), with Rule the
	// rule whose action it is.
	Func string
	Rule string
	// Errno is the error it raises, 0 when the code it passes is no
	// constant (Code then holds the expression).
	Errno int
	Name  string // the error's name: ER_NO_SUCH_TABLE
	// Warns says the site pushes a warning, which a strict sql_mode makes
	// an error where the server checks it.
	Warns bool
	Code  string
	Line  int
	// Frames are the trace frames an answer names the site by: the
	// function's own when it opens one, else those of the functions that
	// call it, through callers that open none (frame (file.cc), as a
	// recording writes it). ddlcorpus.AnyFrame alone when more than MaxFrames do, or
	// none: a function no traced caller calls by name is reached through
	// what a text search cannot follow (an object a standard algorithm
	// calls, as std::any_of calls a checker's operator()) or not at all.
	Frames []string
}

// Row is the site as a sites file lists it: a grammar action's under its
// rule, and one whose code is no constant with the code's expression.
func (s Site) Row() ddlcorpus.SiteRow {
	r := ddlcorpus.SiteRow{File: s.File, Func: s.Func, Errno: s.Errno, Error: s.Name, Frames: s.Frames, Warns: s.Warns}
	if s.Rule != "" {
		r.Func = "rule:" + s.Rule
	}
	if s.Errno == 0 {
		r.Error = s.Code
	}
	return r
}

// MaxFrames is the most frames a site lists. A function no trace frame
// opens that many functions call, through callers as plain, is one a text
// search cannot place: its errors could come from anywhere.
const MaxFrames = 16

// raisers are the calls that raise an error, and which argument holds the
// error's code: the server's, InnoDB's (an error at IB_LOG_LEVEL_ERROR, a
// warning otherwise), and a field's warning, which a strict sql_mode makes
// an error.
var raisers = map[string]int{
	"my_error":           0,
	"my_printf_error":    0,
	"my_message":         0,
	"raise_error":        0,
	"raise_error_printf": 0,
	"ib_senderrf":        2,
	"ib_errf":            2,
	"set_warning":        1,
	// An error handler's own report of the error it raises instead.
	"report_error": 1,
	// MariaDB's, in a grammar action, of my_error's arguments in parentheses
	// of their own.
	"my_yyabort_error": 0,
	// MariaDB's, whose argument is the text of the syntax error.
	"parse_error": 0,
}

// warners are the calls that push a warning, and which argument holds its
// code.
var warners = map[string]int{
	"push_warning":        2,
	"push_warning_printf": 2,
}

// errorLevel is, for a raiser that also warns, the argument that says it
// raises an error, and what it holds then.
var errorLevel = map[string]struct {
	arg  int
	text string
}{
	"ib_senderrf": {1, "IB_LOG_LEVEL_ERROR"},
	"ib_errf":     {1, "IB_LOG_LEVEL_ERROR"},
}

// reRaisers are the functions that raise an error in place of another
// one being raised: an error handler's, which every raise passes through.
// The frame a trace names for their errors is the first error's.
var reRaisers = map[string]bool{"handle_condition": true}

// Inventory reads the sites of the files under root that files matches
// (paths relative to root, with forward slashes), naming each error by
// the release's error messages.
func Inventory(root string, files func(string) bool) ([]Site, error) {
	codes, err := errorCodes(root)
	if err != nil {
		return nil, err
	}
	names := make(map[int]string, len(codes))
	for name, n := range codes {
		names[n] = name
	}
	hier := map[string][]string{} // class -> its bases
	type fileFuncs struct {
		path  string
		funcs []function
	}
	var all []fileFuncs
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		switch path.Ext(rel) {
		case ".cc", ".h", ".ic", ".yy", ".cpp", ".c":
		default:
			return nil
		}
		if generated(rel) {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		toks := lex(string(b))
		bases(toks, hier)
		var fs []function
		switch path.Ext(rel) {
		case ".yy":
			fs = grammarActions(toks)
		case ".h", ".ic":
			// A header's static function is each includer's own.
			fs = functions(toks)
			for i := range fs {
				fs[i].Local = false
			}
		default:
			fs = functions(toks)
		}
		all = append(all, fileFuncs{rel, fs})
		return nil
	})
	if err != nil {
		return nil, err
	}

	// A class's ancestors, for a call a method makes of a method it
	// inherits or that a derived class overrides.
	ancestors := map[string]map[string]bool{}
	var walk func(c string, seen map[string]bool)
	walk = func(c string, seen map[string]bool) {
		for _, b := range hier[c] {
			if !seen[b] {
				seen[b] = true
				walk(b, seen)
			}
		}
	}
	for c := range hier {
		seen := map[string]bool{}
		walk(c, seen)
		ancestors[c] = seen
	}
	related := func(a, b string) bool {
		return a == b || ancestors[a][b] || ancestors[b][a]
	}

	// The calls in each function, by the bare name of what they call.
	callers := map[string][]call{}
	for i := range all {
		for j := range all[i].funcs {
			f := &all[i].funcs[j]
			seen := map[string]bool{}
			for k := 0; k+1 < len(f.body); k++ {
				c, ok := callAt(f.body, k)
				if !ok {
					continue
				}
				key := c.name + "\x00" + c.qualifier + "\x00" + strconv.FormatBool(c.member)
				if seen[key] {
					continue
				}
				seen[key] = true
				c.file, c.f = all[i].path, f
				callers[c.name] = append(callers[c.name], c)
			}
		}
	}
	frames := func(file string, f *function) []string {
		set := map[string]bool{}
		visited := map[*function]bool{}
		type item struct {
			file string
			f    *function
		}
		queue := []item{{file, f}}
		for depth := 0; len(queue) > 0 && depth < 8; depth++ {
			var next []item
			for _, it := range queue {
				if visited[it.f] {
					continue
				}
				visited[it.f] = true
				if it.f.Frame != "" {
					set[FrameKey(it.f.Frame+" ("+path.Base(it.file)+")")] = true
					continue
				}
				for _, c := range callers[bare(it.f.Name)] {
					if c.reaches(it.file, it.f, related) {
						next = append(next, item{c.file, c.f})
					}
				}
			}
			queue = next
		}
		if len(set) > MaxFrames || len(set) == 0 {
			return []string{ddlcorpus.AnyFrame}
		}
		out := make([]string, 0, len(set))
		for s := range set {
			out = append(out, s)
		}
		sort.Strings(out)
		return out
	}

	var sites []Site
	for i := range all {
		if !files(all[i].path) {
			continue
		}
		for j := range all[i].funcs {
			f := &all[i].funcs[j]
			var fr []string
			for k := 0; k+2 < len(f.body); k++ {
				arg, ok := raisers[f.body[k].text]
				warns := false
				if !ok {
					arg, warns = warners[f.body[k].text]
				}
				if !ok && !warns || f.body[k+1].text != "(" {
					continue
				}
				if k > 0 && (f.body[k-1].text == "::" && f.body[k].text != "raise_error") {
					continue
				}
				if lv, ok := errorLevel[f.body[k].text]; ok && !strings.Contains(argument(f.body[k+1:], lv.arg), lv.text) {
					continue
				}
				args := f.body[k+1:]
				if f.body[k].text == "my_yyabort_error" && args[1].text == "(" {
					args = args[1:]
				}
				code := argument(args, arg)
				if f.body[k].text == "parse_error" {
					code = "ER_PARSE_ERROR"
				}
				if code == "" {
					continue // another overload, as push_warning(thd, condition)
				}
				if fr == nil {
					fr = frames(all[i].path, f)
					if reRaisers[bare(f.Name)] {
						fr = []string{ddlcorpus.AnyFrame}
					}
				}
				at := fr
				if inLambda(f.body, k) {
					// A lambda runs where it is called, which may be after
					// the function that made it returns (get_viability's
					// error reporters run in its callers).
					at = []string{ddlcorpus.AnyFrame}
				}
				for _, n := range errnos(code, f, codes) {
					sites = append(sites, Site{File: all[i].path, Func: f.Name, Rule: f.Rule, Errno: n, Name: names[n], Warns: warns, Code: code, Line: f.body[k].line, Frames: at})
				}
			}
		}
	}
	return sites, nil
}

// A call is one function's call of a name, as far as its text tells what
// it calls.
type call struct {
	name      string
	qualifier string // Q of Q::name(, "" for none
	member    bool   // obj.name( or ptr->name(
	ref       bool   // &Q::name, a method a walk calls on each item
	file      string // the caller's
	f         *function
}

// callAt reads a call at k: an identifier before "(", or a member function
// taken by address (&Item::walk_processor) for a walk to call.
func callAt(body []token, k int) (call, bool) {
	if !body[k].ident() {
		return call{}, false
	}
	c := call{name: body[k].text}
	if k > 0 && (body[k-1].text == "." || body[k-1].text == "->") {
		c.member = true
	}
	if k >= 2 && body[k-1].text == "::" && body[k-2].ident() {
		c.qualifier = body[k-2].text
	}
	switch {
	case k+1 < len(body) && body[k+1].text == "(":
		return c, true
	case k >= 3 && c.qualifier != "" && body[k-3].text == "&":
		c.ref = true
		return c, true
	}
	return call{}, false
}

// reaches says whether a call can be one of f, defined in file: by the
// qualifier it names, as a method when it calls one on an object, and
// otherwise as a free function or one of the caller's own class or
// namespace. A file's own function is called from that file alone.
func (c call) reaches(file string, f *function, related func(a, b string) bool) bool {
	if f.Local && c.file != file {
		return false
	}
	qual := ""
	if i := strings.LastIndex(f.Name, "::"); i >= 0 {
		qual = f.Name[:i]
	}
	switch {
	case c.qualifier != "":
		// A method taken by address is called on each object as a
		// virtual: &Item::replace_field_processor runs Item_field's.
		return qual == c.qualifier || strings.HasSuffix(qual, "::"+c.qualifier) ||
			c.ref && qual != "" && related(c.qualifier, bare(qual))
	case c.member:
		return qual != ""
	case qual == "" || strings.HasPrefix(c.f.Name, qual+"::"):
		return true
	default:
		// A method's unqualified call of another class's method: one it
		// inherits, or one a derived class overrides.
		i := strings.LastIndex(c.f.Name, "::")
		return i >= 0 && related(bare(c.f.Name[:i]), bare(qual))
	}
}

// generated says whether a file is one the build makes and the tarball
// ships anyway: bison's output for a grammar beside it.
func generated(rel string) bool {
	for _, suffix := range []string{".yy.cc", ".yy.h"} {
		if strings.HasSuffix(rel, suffix) {
			return true
		}
	}
	switch rel {
	case "sql/sql_yacc.cc", "sql/sql_yacc.h",
		// MariaDB's, one for each of the two grammars sql_yacc.yy holds.
		"sql/yy_mariadb.cc", "sql/yy_mariadb.hh", "sql/yy_oracle.cc", "sql/yy_oracle.hh":
		return true
	}
	return false
}

// FrameKey is a site as a recording writes it, "bool
// Sql_cmd_create_trigger::execute (sql_trigger.cc)", as Site.Frames names
// it: a DBUG_TRACE frame starts with the function's return type and names
// a template's parameters, which the source does not show the same way.
func FrameKey(site string) string {
	name, file, ok := strings.Cut(site, " (")
	if !ok {
		return site
	}
	if i := strings.LastIndex(name, " "); i >= 0 {
		name = name[i+1:]
	}
	name = strings.ReplaceAll(name, "{anonymous}::", "")
	name = strings.ReplaceAll(name, "(anonymous namespace)::", "")
	for {
		open := strings.IndexByte(name, '<')
		close := strings.LastIndexByte(name, '>')
		if open < 0 || close < open {
			break
		}
		name = name[:open] + name[close+1:]
	}
	return name + " (" + file
}

// bare is a qualified name's last part.
func bare(name string) string {
	if i := strings.LastIndex(name, "::"); i >= 0 {
		return name[i+2:]
	}
	return name
}

// errnos are the errors a raising call's code argument can be: the error
// a constant names, each one a conditional names (a ? ER_A : ER_B), or each
// one the function assigns a variable it passes (textno = ER_DUP_KEY), and
// 0 besides when that variable is a parameter, whose code the callers
// choose (mysys's my_register_filename). It is 0 alone when the code is
// none of these.
func errnos(code string, f *function, codes map[string]int) []int {
	body := f.body
	if n, err := strconv.Atoi(code); err == nil {
		return []int{n}
	}
	var out []int
	for _, name := range erNames.FindAllString(code, -1) {
		if n, ok := codes[name]; ok {
			out = append(out, n)
		}
	}
	if len(out) > 0 || !isIdentStart(code[0]) || strings.ContainsAny(code, "()") {
		if len(out) == 0 {
			out = []int{0}
		}
		return out
	}
	seen := map[int]bool{}
	for k := 0; k+2 < len(body); k++ {
		if body[k].text != code || body[k+1].text != "=" || k > 0 && (body[k-1].text == "." || body[k-1].text == "->") {
			continue
		}
		if n, ok := codes[body[k+2].text]; ok && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	if len(out) > 0 && slices.ContainsFunc(f.head, func(t token) bool { return t.text == code }) {
		out = append(out, 0)
	}
	if len(out) == 0 {
		out = []int{0}
	}
	return out
}

// erNames are the names of errors: the server's, and mysys's global ones.
var erNames = regexp.MustCompile(`\b(?:ER|EE)_[A-Z0-9_]+\b`)

// argument is the text of a call's argument n, from its opening
// parenthesis.
func argument(toks []token, n int) string {
	depth, arg := 0, 0
	var b strings.Builder
	for _, t := range toks {
		switch t.text {
		case "(", "[", "{":
			depth++
			if depth == 1 {
				continue
			}
		case ")", "]", "}":
			depth--
			if depth == 0 {
				return b.String()
			}
		case ",":
			if depth == 1 {
				if arg == n {
					return b.String()
				}
				arg++
				continue
			}
		}
		if arg == n && depth >= 1 {
			b.WriteString(t.text)
		}
	}
	return b.String()
}

// grammarActions reads a bison grammar's C++: the functions its prologue
// (%{ ... %} and %code blocks) and epilogue define, and the parser's own
// (MYSQLparse, or my_sql_parser_parse from 8.4, as the grammar's
// api.prefix names it), which parse_sql calls: one for each rule, holding
// its actions, and one for the call of the grammar's error function that
// bison's skeleton makes.
func grammarActions(toks []token) []function {
	// The sections are declarations %% rules [%% epilogue]; the lexer reads
	// each % as punctuation.
	var marks []int
	for k := 0; k+1 < len(toks); k++ {
		if toks[k].text == "%" && toks[k+1].text == "%" && (k == 0 || toks[k-1].line != toks[k].line) {
			marks = append(marks, k)
		}
	}
	if len(marks) == 0 {
		return functions(toks)
	}
	// The prologue's %{ and %} only fence C++ off from bison.
	var decls []token
	for k := 0; k < marks[0]; k++ {
		if toks[k].text == "%" && k+1 < marks[0] && (toks[k+1].text == "{" || toks[k+1].text == "}") && toks[k+1].line == toks[k].line {
			k++
			continue
		}
		decls = append(decls, toks[k])
	}
	out := functions(decls)
	// 5.7 and 8.0 name the parser on bison's command line, MYSQL.
	prefix := "MYSQL"
	for k := 0; k+7 < len(decls); k++ {
		if decls[k].text == "%" && decls[k+1].text == "define" && decls[k+2].text == "api" && decls[k+3].text == "." && decls[k+4].text == "prefix" && decls[k+5].text == "{" && decls[k+7].text == "}" {
			prefix = decls[k+6].text
		}
	}
	parser := prefix + "parse"
	end := len(toks)
	if len(marks) > 1 {
		end = marks[1]
		out = append(out, functions(toks[marks[1]+2:])...)
	}
	// A rule opens with its name and a colon outside any action.
	rules := toks[marks[0]+2 : end]
	depth, from, rule := 0, 0, ""
	flush := func(to int) {
		if rule != "" {
			out = append(out, function{Name: parser, Rule: rule, Line: rules[from].line, body: rules[from:to]})
		}
	}
	for k := 0; k < len(rules); k++ {
		switch rules[k].text {
		case "{":
			depth++
		case "}":
			depth--
		default:
			if depth == 0 && k+1 < len(rules) && rules[k+1].text == ":" && rules[k].ident() && (k == 0 || rules[k-1].text != "%") {
				flush(k)
				from, rule = k, rules[k].text
			}
		}
	}
	flush(len(rules))
	// The parser also calls the grammar's error function, from bison's
	// skeleton rather than an action.
	body := []token{{text: prefix + "error", line: toks[marks[0]].line}, {text: "("}, {text: ")"}}
	return append(out, function{Name: parser, Line: toks[marks[0]].line, body: body})
}

// errorCodes maps each error's name to its number, from the release's
// message file: share/messages_to_clients.txt from 8.0 on, else 5.7's and
// MariaDB's sql/share/errmsg-utf8.txt.
func errorCodes(root string) (map[string]int, error) {
	file := filepath.Join(root, "share", "messages_to_clients.txt")
	if _, err := os.Stat(file); err != nil {
		file = filepath.Join(root, "sql", "share", "errmsg-utf8.txt")
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	codes := map[string]int{}
	next := -1
	// 5.7.16 writes one name with a trailing comma, which comp_err
	// reads as the end of the name.
	name := regexp.MustCompile(`^([A-Z][A-Z0-9_]+)(\s|,|$)`)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		rest, ok := strings.CutPrefix(line, "start-error-number ")
		if !ok {
			rest, ok = strings.CutPrefix(line, "skip-to-error-number ") // MariaDB's
		}
		if ok {
			n, err := strconv.Atoi(strings.TrimSpace(rest))
			if err != nil {
				return nil, fmt.Errorf("%s: %q", file, line)
			}
			next = n
			continue
		}
		if strings.HasPrefix(line, "reserved-error-section") || strings.HasPrefix(line, "languages") || strings.HasPrefix(line, "default-language") {
			continue
		}
		if m := name.FindStringSubmatch(line); m != nil && next >= 0 {
			codes[m[1]] = next
			next++
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return codes, globalCodes(root, codes)
}

// globalCodes adds mysys's global errors, which include/mysys_err.h
// numbers from 1 (EE_CANTCREATEFILE) and mysys raises when a file a
// statement reads or writes fails.
func globalCodes(root string, codes map[string]int) error {
	b, err := os.ReadFile(filepath.Join(root, "include", "mysys_err.h"))
	if err != nil {
		return err
	}
	define := regexp.MustCompile(`(?m)^#define\s+(EE_[A-Z0-9_]+)\s+([0-9]+)\b`)
	for _, m := range define.FindAllStringSubmatch(string(b), -1) {
		if m[1] == "EE_ERROR_FIRST" || m[1] == "EE_ERROR_LAST" {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		codes[m[1]] = n
	}
	return nil
}

// inLambda says whether the token at k of a body is inside a lambda's
// body: a brace after "]", after "](...)", or after either with
// specifiers or a trailing return type between.
func inLambda(body []token, k int) bool {
	var open []bool // for each brace open at k, whether it opens a lambda
	for i := 0; i < k; i++ {
		switch body[i].text {
		case "{":
			open = append(open, opensLambda(body, i))
		case "}":
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
		}
	}
	for _, l := range open {
		if l {
			return true
		}
	}
	return false
}

// opensLambda says whether the brace at i opens a lambda's body.
func opensLambda(body []token, i int) bool {
	j := i - 1
	// A trailing return type: "-> type" just before the brace.
	for back := j; back >= 0 && back > j-8; back-- {
		if t := body[back].text; t == "->" {
			j = back - 1
			break
		} else if t == ")" || t == ";" || t == "{" || t == "}" {
			break
		}
	}
	for j >= 0 && (body[j].text == "mutable" || body[j].text == "noexcept" || body[j].text == "constexpr") {
		j--
	}
	if j >= 0 && body[j].text == ")" {
		depth := 0
		for ; j >= 0; j-- {
			if body[j].text == ")" {
				depth++
			} else if body[j].text == "(" {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		j--
	}
	return j >= 0 && body[j].text == "]"
}
