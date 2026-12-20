package pgsource

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// A Site is one place in PostgreSQL's source that raises an error (design
// §3.1). Its name is Name together with Formats: the function, and inside a
// function that raises one format set at several places, an ordinal.
type Site struct {
	File      string // path under src/, e.g. "backend/commands/tablecmds.c"
	StartLine int    // line of the call that raises (ereport, elog, parser_yyerror, ...), or of a table entry
	EndLine   int    // line of the call's closing parenthesis, or the entry's last line
	Function  string // the C function that raises; base_yyparse or core_yylex for a grammar's actions
	// Via is how the site raises:
	//   ereport          ereport(ERROR, ...)
	//   ereport-elevel   ereport(level, ...) whose level is a variable or expression that can be ERROR
	//   elog             elog(ERROR, ...), or elog(level, ...) whose level can be ERROR
	//   errsave          errsave(...) or ereturn(...) (16 and later), which raise ERROR without a soft-error context
	//   parser_yyerror   parser_yyerror("...") in gram.y: a check that reports as a syntax error
	//   scanner_yyerror  yyerror("...") in scan.l, or scanner_yyerror("...")
	//   plpgsql_yyerror  yyerror(...) in PL/pgSQL's pl_gram.y
	//   table:<Function> one message of those Function picks at run time: an entry of a message
	//                    table (DropErrorMsgNonExistent, DropErrorMsgWrongType) or a message
	//                    assigned before the call that raises it (aclcheck_error, the expression
	//                    kinds of parse_agg.c, parse_expr.c and parse_func.c)
	Via      string
	SQLSTATE string   // five characters; "" when the code is computed or one of several
	Formats  []string // every message format the site can raise, unescaped, in source order; nil when computed
	Ordinal  int      // 0 when (Function, format set) is unique in the release; else 1-based in source order
	Name     string   // Function, or Function#Ordinal
	DDL      bool     // in the code DDL runs (ddlFile)
}

// Key names a site uniquely within a release: its name and its formats.
func (s Site) Key() string {
	return s.Name + "\t" + strings.Join(s.Formats, "\t")
}

// siteDirs are the directories of src/ whose sites Sites reads.
var siteDirs = []string{"backend", "pl/plpgsql", "common"}

// ddlFiles are the DDL code: the files and directories, under src/, whose
// sites count for DDL operations and through which the call graph walks
// (reach.go). The first seven are design §3.1's DDL directories. The rest
// check the inputs a DDL statement hands to shared analysis, which §3.1 puts
// in the inventory: expression analysis (parse_agg.c, parse_expr.c,
// parse_func.c) and storage options (reloptions.c), and, on the evidence of
// the regression suite, type names (parse_type.c, 74 refused DDL statements
// on 18.7 whose message only a site there matches) and column and relation
// references (parse_relation.c, 75), and, on the evidence of the corpus's
// answers, the relation kind checks of opening a table (access/table/table.c:
// CREATE INDEX on an index is refused there on every release), coercion
// (parse_coerce.c: a CHECK whose expression is not boolean), operator
// lookup (parse_oper.c: a domain's check naming an operator its new type
// lacks) and the relation kind check of opening a sequence
// (access/sequence/sequence.c, from 17: ALTER SEQUENCE on a table is
// refused there). An answer whose site is in none of these files fails the
// corpus's inventory check until its file is added here or the site is
// listed as a check of rows (design §3.1).
var ddlFiles = []string{
	"backend/commands/",
	"backend/catalog/",
	"backend/parser/parse_utilcmd.c",
	"backend/parser/gram.y",
	"backend/rewrite/",
	"backend/partitioning/",
	"backend/tcop/utility.c",

	"backend/parser/parse_agg.c",
	"backend/parser/parse_expr.c",
	"backend/parser/parse_func.c",
	"backend/access/common/reloptions.c",
	"backend/parser/parse_type.c",
	"backend/parser/parse_relation.c",
	"backend/access/table/table.c",
	"backend/parser/parse_coerce.c",
	"backend/parser/parse_oper.c",
	"backend/access/sequence/sequence.c",
}

// ddlFunctions are functions of other files that check a DDL statement's
// input, which count as ddlFiles do without the rest of their file: the
// role lookups of acl.c, which OWNER TO and every role a statement names
// go through (the rest of acl.c is privilege checks, out of the corpus),
// indexam.c's check of an operator class's options, which an index
// element or a constraint's column names (from 13), analyze.c's checks of
// CREATE TABLE AS and CREATE MATERIALIZED VIEW, which parse analysis runs
// before the statement reaches utility.c (a materialized view's UNLOGGED,
// temporary relations, data-modifying WITH and parameters), foreign.c's
// lookups of a server and of a foreign-data wrapper by name, which CREATE
// FOREIGN TABLE's SERVER, CREATE SERVER's FOREIGN DATA WRAPPER and every
// statement naming a server or a wrapper go through, tupdesc.c's
// descriptor of a new relation's columns, which refuses a SETOF column
// (12-16; tablecmds.c holds it from 17), amapi.c's lookups of an index
// access method's routines, which refuse a table access method in an
// index, an operator class or a family, and lsyscache.c's lookups of a
// cast by its types (from 13; functioncmds.c holds it on 12) and of a
// publication and a subscription by name (from 16; pg_publication.c and
// pg_subscription.c hold them before), which every statement naming one
// goes through.
var ddlFunctions = map[string][]string{
	"backend/utils/adt/acl.c":         {"get_role_oid", "get_role_oid_or_public", "get_rolespec_oid", "get_rolespec_tuple", "get_rolespec_name", "check_rolespec_name"},
	"backend/access/index/indexam.c":  {"index_opclass_options"},
	"backend/parser/analyze.c":        {"transformCreateTableAsStmt"},
	"backend/foreign/foreign.c":       {"GetForeignServerByName", "get_foreign_server_oid", "GetForeignDataWrapperByName", "get_foreign_data_wrapper_oid"},
	"backend/access/common/tupdesc.c": {"BuildDescForRelation"},
	"backend/access/index/amapi.c":    {"GetIndexAmRoutine", "GetIndexAmRoutineByAmId"},
	"backend/utils/cache/lsyscache.c": {"get_cast_oid", "get_publication_oid", "get_subscription_oid"},
}

func ddlFile(rel string) bool {
	for _, d := range ddlFiles {
		if rel == d || strings.HasSuffix(d, "/") && strings.HasPrefix(rel, d) {
			return true
		}
	}
	return false
}

// ddlCode reports whether a function of a file is DDL code: its file is,
// or it is one of ddlFunctions.
func ddlCode(rel, fn string) bool {
	return ddlFile(rel) || slices.Contains(ddlFunctions[rel], fn)
}

// Sites reads every site of the tree at root: the .c, .y and .l files of
// src/backend, src/pl/plpgsql and src/common. A .c file generated from a .y
// or .l beside it (a release tarball before 18 ships them) is skipped for
// its source. Sites are in file and line order.
func Sites(root string) ([]Site, error) {
	t, err := load(root)
	if err != nil {
		return nil, err
	}
	return t.sites, nil
}

// A tree is a source tree as read: its files and its sites.
type tree struct {
	root   string
	files  []*srcfile
	byRel  map[string]*srcfile
	codes  map[string]string // ERRCODE_* macro -> SQLSTATE
	sites  []Site
	offs   []int           // offset of each site's call (or table entry) in its file
	errLvl map[string]bool // memo of canBeError
}

// A located site is a site and the offset of its call in its file.
type located struct {
	Site
	off int
}

func load(root string) (*tree, error) {
	codes, err := readErrcodes(filepath.Join(root, "src", "backend", "utils", "errcodes.txt"))
	if err != nil {
		return nil, err
	}
	t := &tree{root: root, byRel: map[string]*srcfile{}, codes: codes, errLvl: map[string]bool{}}
	for _, d := range siteDirs {
		base := filepath.Join(root, "src", filepath.FromSlash(d))
		var rels []string
		err := filepath.WalkDir(base, func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			ext := filepath.Ext(p)
			if ext != ".c" && ext != ".y" && ext != ".l" {
				return nil
			}
			if ext == ".c" {
				stem := strings.TrimSuffix(p, ext)
				if exists(stem+".y") || exists(stem+".l") {
					return nil
				}
			}
			rel, err := filepath.Rel(filepath.Join(root, "src"), p)
			if err != nil {
				return err
			}
			rels = append(rels, filepath.ToSlash(rel))
			return nil
		})
		if err != nil {
			return nil, err
		}
		sort.Strings(rels)
		for _, rel := range rels {
			f, err := readSrcfile(root, rel)
			if err != nil {
				return nil, err
			}
			t.files = append(t.files, f)
			t.byRel[rel] = f
		}
	}
	var all []located
	for _, f := range t.files {
		all = append(all, t.fileSites(f)...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.StartLine < b.StartLine
	})
	for _, l := range all {
		t.sites = append(t.sites, l.Site)
		t.offs = append(t.offs, l.off)
	}
	name(t.sites)
	return t, nil
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// readErrcodes reads src/backend/utils/errcodes.txt: sqlstate, E/W/S,
// macro, spec name.
func readErrcodes(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 3 && len(fields[0]) == 5 && strings.HasPrefix(fields[2], "ERRCODE_") {
			out[fields[2]] = fields[0]
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s holds no error code", path)
	}
	return out, sc.Err()
}

// A raise is a call that raises, before its site is named.
type raise struct {
	at, open, close int // the callee's name, its '(' and ')'
	fn              *function
}

// fileSites reads the sites of one file.
func (t *tree) fileSites(f *srcfile) []located {
	var out []located
	inBody := func(at int) (*function, bool) {
		if at >= f.actions[0] && at < f.actions[1] {
			return nil, true
		}
		fn := f.funcAt(at)
		return fn, fn != nil && at > fn.open
	}
	// tableVars and tableFields gather, per function, what picks a message
	// at run time, for the table sites read after every call.
	type pick struct {
		fn       *function
		expr     string // the variable, or var->field
		sqlstate string
		codeExpr string // var->field naming the code, for a struct table
	}
	var picks []pick
	each := func(callee string, visit func(r raise, args [][2]int)) {
		for _, open := range calls(f.code, 0, len(f.code), callee) {
			at := bytes.LastIndex(f.code[:open], []byte(callee))
			fn, ok := inBody(at)
			if !ok {
				continue // a definition, declaration or macro
			}
			close := matchForward(f.code, open)
			if close < 0 {
				continue
			}
			visit(raise{at: at, open: open, close: close, fn: fn}, splitArgs(f.code, open+1, close))
		}
	}
	site := func(r raise, via, sqlstate string, formats []string) located {
		return located{off: r.at, Site: Site{
			File:      f.rel,
			StartLine: f.line(r.at),
			EndLine:   f.line(r.close),
			Function:  f.funcName(r.at),
			Via:       via,
			SQLSTATE:  sqlstate,
			Formats:   formats,
			DDL:       ddlCode(f.rel, f.funcName(r.at)),
		}}
	}
	// the body of an ereport, errsave or ereturn: its code and messages
	body := func(r raise, via string, from int) {
		sqlstate, codeExpr := t.sqlstate(f, from, r.close)
		formats, table := t.messages(f, from, r.close)
		out = append(out, site(r, via, sqlstate, formats))
		if table != "" && r.fn != nil {
			picks = append(picks, pick{fn: r.fn, expr: table, sqlstate: sqlstate, codeExpr: codeExpr})
		}
	}
	each("ereport", func(r raise, args [][2]int) {
		if len(args) < 2 {
			return
		}
		level := strings.TrimSpace(string(f.code[args[0][0]:args[0][1]]))
		via := "ereport"
		if level != "ERROR" {
			if !t.canBeError(f, r.fn, level, 0) {
				return
			}
			via = "ereport-elevel"
		}
		body(r, via, args[1][0])
	})
	each("errsave", func(r raise, args [][2]int) {
		if len(args) >= 2 {
			body(r, "errsave", args[1][0])
		}
	})
	each("ereturn", func(r raise, args [][2]int) {
		if len(args) >= 3 {
			body(r, "errsave", args[2][0])
		}
	})
	each("elog", func(r raise, args [][2]int) {
		if len(args) < 2 {
			return
		}
		level := strings.TrimSpace(string(f.code[args[0][0]:args[0][1]]))
		if level != "ERROR" && !t.canBeError(f, r.fn, level, 0) {
			return
		}
		formats, _ := f.alternatives(args[1][0], args[1][1], false)
		out = append(out, site(r, "elog", "XX000", formats))
	})
	message := func(via string, arg int) func(r raise, args [][2]int) {
		return func(r raise, args [][2]int) {
			if len(args) == 0 {
				return
			}
			a := args[len(args)-1]
			if arg >= 0 {
				a = args[arg]
			}
			formats, _ := f.alternatives(a[0], a[1], false)
			out = append(out, site(r, via, "42601", formats))
		}
	}
	switch f.rel {
	case "backend/parser/gram.y":
		each("parser_yyerror", message("parser_yyerror", 0))
	case "backend/parser/scan.l":
		each("yyerror", message("scanner_yyerror", 0))
	case "pl/plpgsql/src/pl_gram.y":
		each("yyerror", message("plpgsql_yyerror", -1))
	}
	if strings.HasPrefix(f.rel, "backend/parser/") {
		each("scanner_yyerror", message("scanner_yyerror", 0))
	}
	// messages picked at run time
	for _, p := range picks {
		out = append(out, t.tableSites(f, p.fn, p.expr, p.sqlstate, p.codeExpr)...)
	}
	return dedupe(out)
}

// dedupe keeps one table site per message a function picks: entries that
// pick the same format with the same code (DropErrorMsgNonExistent's for a
// table and for a partitioned table, a message two switch arms assign, or
// one read for each of two calls that raise the variable) raise errors
// nothing tells apart, so they are one site, at the first entry. Sites stay
// in line order.
func dedupe(sites []located) []located {
	sort.SliceStable(sites, func(i, j int) bool { return sites[i].StartLine < sites[j].StartLine })
	seen := map[string]bool{}
	var out []located
	for _, s := range sites {
		if !strings.HasPrefix(s.Via, "table:") {
			out = append(out, s)
			continue
		}
		k := fmt.Sprintf("%s\t%s\t%s\t%s", s.Function, s.Via, s.SQLSTATE, strings.Join(s.Formats, "\t"))
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, s)
	}
	return out
}

// sqlstate reads the code a raise's body sets: the one ERRCODE_* its
// errcode() names, XX000 when it names none (errstart's default for ERROR),
// and "" when the code comes from errno or from several. codeExpr is a
// struct field the code is read from, for a message table.
func (t *tree) sqlstate(f *srcfile, from, to int) (sqlstate, codeExpr string) {
	for _, other := range []string{"errcode_for_file_access", "errcode_for_socket_access"} {
		if len(calls(f.code, from, to, other)) > 0 {
			return "", ""
		}
	}
	found := map[string]bool{}
	n := 0
	for _, open := range calls(f.code, from, to, "errcode") {
		n++
		close := matchForward(f.code, open)
		if close < 0 {
			continue
		}
		arg := strings.TrimSpace(string(f.code[open+1 : close]))
		if fieldRE.MatchString(arg) {
			codeExpr = arg
		}
		for _, id := range identRE.FindAllString(arg, -1) {
			if c, ok := t.codes[id]; ok {
				found[c] = true
			}
		}
	}
	if n == 0 {
		return "XX000", ""
	}
	if len(found) == 1 {
		for c := range found {
			return c, codeExpr
		}
	}
	return "", codeExpr
}

var (
	fieldRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\s*(->|\.)\s*[A-Za-z_][A-Za-z0-9_]*$`)
	varRE   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	transRE = regexp.MustCompile(`^_\s*\(\s*([A-Za-z_][A-Za-z0-9_]*)\s*\)$`)
)

// messages reads the formats of a raise's errmsg, errmsg_plural and
// errmsg_internal calls. table is what the message is picked from at run
// time when the format is a variable (errmsg(msg, ...)), a struct field
// (errmsg(rentry->nonexistent_msg, ...)), or "%s" applied to a variable
// (errmsg_internal("%s", err)).
func (t *tree) messages(f *srcfile, from, to int) (formats []string, table string) {
	seen := map[string]bool{}
	add := func(alts []string) {
		for _, a := range alts {
			if !seen[a] {
				seen[a] = true
				formats = append(formats, a)
			}
		}
	}
	for _, callee := range []string{"errmsg", "errmsg_internal", "errmsg_plural"} {
		for _, open := range calls(f.code, from, to, callee) {
			close := matchForward(f.code, open)
			if close < 0 {
				continue
			}
			args := splitArgs(f.code, open+1, close)
			if len(args) == 0 {
				continue
			}
			nfmt := 1
			if callee == "errmsg_plural" && len(args) >= 2 {
				nfmt = 2
			}
			for _, a := range args[:nfmt] {
				alts, ok := f.alternatives(a[0], a[1], false)
				add(alts)
				first := strings.TrimSpace(string(f.code[a[0]:a[1]]))
				if !ok && (varRE.MatchString(first) || fieldRE.MatchString(first)) {
					table = first
				}
			}
			if nfmt == 1 && len(args) >= 2 && len(formats) > 0 && formats[len(formats)-1] == "%s" {
				arg := strings.TrimSpace(string(f.code[args[1][0]:args[1][1]]))
				if m := transRE.FindStringSubmatch(arg); m != nil {
					arg = m[1]
				}
				if varRE.MatchString(arg) {
					table = arg
				}
			}
		}
	}
	return formats, table
}

// tableSites reads the messages a raise picks at run time, one site each:
// for a variable, every translatable literal the function assigns to it; for
// a struct field, the field of every entry of each array of that struct the
// file defines.
func (t *tree) tableSites(f *srcfile, fn *function, expr, sqlstate, codeExpr string) []located {
	via := "table:" + fn.name
	var out []located
	if varRE.MatchString(expr) {
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(expr) + `\s*=[^=]`)
		body := f.code[fn.open:fn.close]
		for _, m := range re.FindAllIndex(body, -1) {
			from := fn.open + m[1] - 1
			to := from
			for d := 0; to < fn.close; to++ {
				c := f.code[to]
				if c == '(' || c == '[' || c == '{' {
					d++
				} else if c == ')' || c == ']' || c == '}' {
					d--
				} else if (c == ';' || c == ',') && d == 0 {
					break
				}
			}
			alts, _ := f.alternatives(from, to, true)
			for _, a := range alts {
				out = append(out, located{off: fn.open + m[0], Site: Site{
					File: f.rel, StartLine: f.line(fn.open + m[0]), EndLine: f.line(to),
					Function: fn.name, Via: via, SQLSTATE: sqlstate, Formats: []string{a}, DDL: ddlCode(f.rel, fn.name),
				}})
			}
		}
		return out
	}
	// var->field: the struct the field belongs to, and its arrays
	field := identRE.FindAllString(expr, -1)[1]
	codeField := ""
	if codeExpr != "" {
		codeField = identRE.FindAllString(codeExpr, -1)[1]
	}
	for _, sm := range structRE.FindAllSubmatchIndex(f.code, -1) {
		name := string(f.code[sm[2]:sm[3]])
		open := sm[1] - 1
		close := matchForward(f.code, open)
		if close < 0 {
			continue
		}
		var fields []string
		for _, decl := range strings.Split(string(f.code[open+1:close]), ";") {
			ids := identRE.FindAllString(decl, -1)
			if len(ids) > 0 {
				fields = append(fields, ids[len(ids)-1])
			}
		}
		idx, codeIdx := index(fields, field), index(fields, codeField)
		if idx < 0 {
			continue
		}
		arrRE := regexp.MustCompile(`struct\s+` + name + `\s+[A-Za-z_][A-Za-z0-9_]*\s*\[\s*\]\s*=\s*\{`)
		for _, am := range arrRE.FindAllIndex(f.code, -1) {
			aopen := am[1] - 1
			aclose := matchForward(f.code, aopen)
			if aclose < 0 {
				continue
			}
			for _, entry := range splitArgs(f.code, aopen+1, aclose) {
				if entry[0] >= entry[1] || f.code[entry[0]] != '{' {
					continue
				}
				elems := splitArgs(f.code, entry[0]+1, entry[1]-1)
				if idx >= len(elems) {
					continue
				}
				e := elems[idx]
				alts, _ := f.alternatives(e[0], e[1], true)
				code := sqlstate
				if codeIdx >= 0 && codeIdx < len(elems) {
					c := elems[codeIdx]
					code = t.codes[strings.TrimSpace(string(f.code[c[0]:c[1]]))]
				}
				for _, a := range alts {
					out = append(out, located{off: e[0], Site: Site{
						File: f.rel, StartLine: f.line(e[0]), EndLine: f.line(e[1]),
						Function: fn.name, Via: via, SQLSTATE: code, Formats: []string{a}, DDL: ddlCode(f.rel, fn.name),
					}})
				}
			}
		}
	}
	return out
}

var structRE = regexp.MustCompile(`struct\s+([A-Za-z_][A-Za-z0-9_]*)\s*\{`)

func index(list []string, s string) int {
	if s == "" {
		return -1
	}
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
}

// formatMacros are the macros PostgreSQL writes between the literals of a
// message format, as an LP64 Linux build (the pinned images) expands them.
var formatMacros = map[string]string{
	"INT64_FORMAT":   "%ld",
	"UINT64_FORMAT":  "%lu",
	"INT64_MODIFIER": "l",
	"PRId64":         "ld",
	"PRIi64":         "li",
	"PRIu64":         "lu",
	"PRIx64":         "lx",
	"PRIX64":         "lX",
	"PRIo64":         "lo",
	"PRId32":         "d",
	"PRIu32":         "u",
	"PRIx32":         "x",
	"PRIxPTR":        "lx",
}

// translators are the gettext markers a message literal may be wrapped in.
var translators = map[string]bool{"_": true, "gettext_noop": true, "gettext": true, "N_": true}

// alternatives returns each string the expression code[from:to] can be:
// adjacent literals joined, with the format macros between them expanded,
// through parentheses, ternaries and gettext markers. ok is false when some
// branch is computed. With marked set, only literals inside a gettext marker
// count: a message table's entries are marked for translation.
func (f *srcfile) alternatives(from, to int, marked bool) (alts []string, ok bool) {
	return f.alts(from, to, marked, false)
}

func (f *srcfile) alts(from, to int, marked, inMarker bool) ([]string, bool) {
	code := f.code
	for from < to && isSpace(code[from]) {
		from++
	}
	for to > from && isSpace(code[to-1]) {
		to--
	}
	if from >= to {
		return nil, false
	}
	// (expr)
	if code[from] == '(' && matchForward(code, from) == to-1 {
		return f.alts(from+1, to-1, marked, inMarker)
	}
	// cond ? a : b
	if q, c := ternary(code, from, to); q >= 0 {
		a, okA := f.alts(q+1, c, marked, inMarker)
		b, okB := f.alts(c+1, to, marked, inMarker)
		return append(a, b...), okA && okB
	}
	// _("...") and the like
	if m := identRE.FindIndex(code[from:to]); m != nil && m[0] == 0 {
		name := string(code[from : from+m[1]])
		p := from + m[1]
		for p < to && isSpace(code[p]) {
			p++
		}
		if translators[name] && p < to && code[p] == '(' && matchForward(code, p) == to-1 {
			return f.alts(p+1, to-1, marked, true)
		}
	}
	// a run of literals and format macros
	var b strings.Builder
	sawLiteral := false
	for i := from; i < to; {
		c := code[i]
		switch {
		case isSpace(c):
			i++
		case c == '"':
			end := bytes.IndexByte(code[i+1:to], '"')
			if end < 0 {
				return nil, false
			}
			b.WriteString(unescapeC(f.src[i+1 : i+1+end]))
			sawLiteral = true
			i += end + 2
		case isIdent(c):
			j := i
			for j < to && isIdent(code[j]) {
				j++
			}
			v, known := formatMacros[string(code[i:j])]
			if !known {
				return nil, false
			}
			b.WriteString(v)
			i = j
		default:
			return nil, false
		}
	}
	if !sawLiteral || marked && !inMarker {
		return nil, false
	}
	return []string{b.String()}, true
}

// ternary finds the top-level '?' of code[from:to] and its ':'.
func ternary(code []byte, from, to int) (q, c int) {
	d := 0
	q = -1
	nested := 0
	for i := from; i < to; i++ {
		switch code[i] {
		case '(', '[', '{':
			d++
		case ')', ']', '}':
			d--
		case '?':
			if d == 0 {
				if q < 0 {
					q = i
				} else {
					nested++
				}
			}
		case ':':
			if d == 0 && q >= 0 {
				if nested == 0 {
					return q, i
				}
				nested--
			}
		}
	}
	return -1, -1
}

// unescapeC reads the contents of a C string literal.
func unescapeC(b []byte) string {
	var out strings.Builder
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c != '\\' || i+1 >= len(b) {
			out.WriteByte(c)
			continue
		}
		i++
		switch e := b[i]; e {
		case 'n':
			out.WriteByte('\n')
		case 't':
			out.WriteByte('\t')
		case 'r':
			out.WriteByte('\r')
		case 'a':
			out.WriteByte('\a')
		case 'b':
			out.WriteByte('\b')
		case 'f':
			out.WriteByte('\f')
		case 'v':
			out.WriteByte('\v')
		case 'x':
			j := i + 1
			for j < len(b) && strings.IndexByte("0123456789abcdefABCDEF", b[j]) >= 0 {
				j++
			}
			v, _ := strconv.ParseUint(string(b[i+1:j]), 16, 8)
			out.WriteByte(byte(v))
			i = j - 1
		case '0', '1', '2', '3', '4', '5', '6', '7':
			j := i
			for j < len(b) && j < i+3 && b[j] >= '0' && b[j] <= '7' {
				j++
			}
			v, _ := strconv.ParseUint(string(b[i:j]), 8, 8)
			out.WriteByte(byte(v))
			i = j - 1
		case '\n':
			// a line continuation inside a literal
		default:
			out.WriteByte(e) // \" \\ \' \?
		}
	}
	return out.String()
}

var errorRE = regexp.MustCompile(`\bERROR\b`)

// canBeError reports whether a level expression in fn can be ERROR: it
// names ERROR, or it is a variable that fn assigns an expression naming
// ERROR, or a parameter that some caller passes such an expression. Callers
// are found by name in every file, so a static function another file names
// alike can add a caller; that only ever adds a site.
func (t *tree) canBeError(f *srcfile, fn *function, expr string, depth int) bool {
	if errorRE.MatchString(expr) {
		return true
	}
	if fn == nil || depth > 3 || !varRE.MatchString(expr) {
		return false
	}
	key := f.rel + "\x00" + fn.name + "\x00" + expr
	if v, ok := t.errLvl[key]; ok {
		return v
	}
	t.errLvl[key] = false // a cycle answers no
	result := false
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(expr) + `\s*=[^=]`)
	body := f.code[fn.open:fn.close]
	for _, m := range re.FindAllIndex(body, -1) {
		from := fn.open + m[1] - 1
		end := bytes.IndexByte(f.code[from:fn.close], ';')
		if end < 0 {
			continue
		}
		rhs := strings.TrimSpace(string(f.code[from : from+end]))
		if t.canBeError(f, fn, rhs, depth+1) {
			result = true
			break
		}
	}
	if k := index(fn.params, expr); !result && k >= 0 {
	search:
		for _, g := range t.files {
			for _, open := range calls(g.code, 0, len(g.code), fn.name) {
				at := bytes.LastIndex(g.code[:open], []byte(fn.name))
				caller := g.funcAt(at)
				if caller == nil || at <= caller.open {
					continue
				}
				close := matchForward(g.code, open)
				if close < 0 {
					continue
				}
				args := splitArgs(g.code, open+1, close)
				if k < len(args) && t.canBeError(g, caller, strings.TrimSpace(string(g.code[args[k][0]:args[k][1]])), depth+1) {
					result = true
					break search
				}
			}
		}
	}
	t.errLvl[key] = result
	return result
}

// name sets each site's Ordinal and Name: sites that share a function and a
// format set are numbered in file and line order.
func name(sites []Site) {
	groups := map[string][]int{}
	for i, s := range sites {
		set := append([]string(nil), s.Formats...)
		sort.Strings(set)
		k := s.Function + "\x00" + strings.Join(set, "\x00")
		groups[k] = append(groups[k], i)
	}
	for _, g := range groups {
		sort.SliceStable(g, func(a, b int) bool {
			sa, sb := sites[g[a]], sites[g[b]]
			if sa.File != sb.File {
				return sa.File < sb.File
			}
			return sa.StartLine < sb.StartLine
		})
		for n, i := range g {
			sites[i].Name = sites[i].Function
			if len(g) > 1 {
				sites[i].Ordinal = n + 1
				sites[i].Name = fmt.Sprintf("%s#%d", sites[i].Function, n+1)
			}
		}
	}
}
