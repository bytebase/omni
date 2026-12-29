// Package tidbsource reads the places that raise an error from a TiDB
// release's Go source: which function of which file raises which error, and
// whether the error carries the Go stack a server's log names the function by.
package tidbsource

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// Unnumbered is the number a client gets of an error no code names:
// errors.New's, for one.
const Unnumbered = 1105

// A Site is a call that makes an error, or the name of one that is returned.
type Site struct {
	File  string // as a stack names it, less the source tree's path: "ddl/executor.go"
	Func  string // "ddl.(*executor).AddColumn"; a closure's sites are its function's
	Line  int
	Name  string // the error's: "ErrColumnExists", or "errors.New"
	Errno int    // 0 where Name is a parameter or a variable
	// Stack says whether the error is made with a Go stack.
	Stack bool
	// Warns says the error goes to SHOW WARNINGS and refuses nothing.
	Warns bool
	// kept says the error is stored in a field, which another function returns.
	kept bool
	// fast says a FastGen method makes the error, with an empty stack.
	fast bool
	// Frames are the functions an answer names the site by, as a recording
	// writes them ("ddl.checkAddColumn (ddl/column.go)"): its own where the
	// error is made with a stack, else those that trace it on its way up,
	// found by name through the callers. A function counts as tracing it, or
	// as handing it on bare, if it does so with any error, so a site can list
	// a frame no answer names it by. NoFrame is among them where a way up has
	// no function that traces it. AnyFrame stands alone for more than
	// maxFrames.
	Frames []string
}

// Row is the site as a sites file lists it.
func (s Site) Row() ddlcorpus.SiteRow {
	return ddlcorpus.SiteRow{File: s.File, Func: s.Func, Errno: s.Errno, Error: s.Name, Frames: s.Frames, Warns: s.Warns}
}

const (
	// NoFrame is the frame of an error with no stack.
	NoFrame = ddlcorpus.NoFrame
	// AnyFrame stands for every frame.
	AnyFrame = ddlcorpus.AnyFrame
)

const maxFrames = 16

// module begins every import path of the tree.
const module = "github.com/pingcap/tidb/"

// A tree is a release's source, parsed as far as its errors need.
type tree struct {
	root string
	// pkg is "pkg/" where the packages are under pkg, as from 7.5.
	pkg   string
	codes map[string]int // the errno and mysql packages' constants
	// errs are a package's error variables, by its directory: a number, or
	// the variable another package declares.
	errs map[string]map[string]errDef
}

type errDef struct {
	errno int
	// of is the package and the variable it is another name for.
	of, name string
}

// Sites lists the sites of the packages at dirs, each a directory under the
// tree's packages ("ddl", "planner/core"), of the source tree at root.
func Sites(root string, dirs []string) ([]Site, error) {
	t := &tree{root: root, codes: map[string]int{}, errs: map[string]map[string]errDef{}}
	if _, err := os.Stat(filepath.Join(root, "pkg", "ddl")); err == nil {
		t.pkg = "pkg/"
	}
	if err := t.readCodes(); err != nil {
		return nil, err
	}
	var out []Site
	calls := &callGraph{funcs: map[string]*function{}, methods: map[string][]*function{}}
	var err error
	if calls.keepsEmpty, err = keepsEmptyStack(root); err != nil {
		return nil, err
	}
	grammar, err := t.grammarSites()
	if err != nil {
		return nil, err
	}
	for _, dir := range dirs {
		files, err := t.parse(dir)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			calls.add(dir, f)
			sites, err := t.sites(dir, f)
			if err != nil {
				return nil, err
			}
			out = append(out, sites...)
		}
	}
	calls.link()
	for i := range out {
		out[i].Frames = calls.frames(out[i])
	}
	return append(out, grammar...), nil
}

// errorsVersion is the pingcap/errors a go.mod names: a version with no tag of
// its own, whose first group is its commit's time.
var errorsVersion = regexp.MustCompile(`(?m)^\s*(?:require )?github\.com/pingcap/errors v[\d.]+-(?:\w+\.)*(\d{14})-`)

// keepsEmptyStack reports whether errors.Trace takes the empty stack of an
// error FastGenByArgs makes for one, and adds none: so the library did until
// https://github.com/pingcap/errors/pull/69, whose commit's time is below.
func keepsEmptyStack(root string) (bool, error) {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return false, err
	}
	m := errorsVersion.FindSubmatch(b)
	if m == nil {
		return false, fmt.Errorf("%s: no version of github.com/pingcap/errors", filepath.Join(root, "go.mod"))
	}
	return string(m[1]) < "20240318064555", nil
}

// grammarFile is the parser's grammar, which its generated Go file repeats.
const grammarFile = "parser/parser.y"

var (
	grammarRule   = regexp.MustCompile(`^(\w+):\s*$`)
	grammarRaises = regexp.MustCompile(`\.Append(?:Error|Warn)\((?:(\w+)\.)?(Err[A-Z]\w+)`)
)

// grammarSites lists the errors the actions of the grammar's rules raise, but
// for those with no name, which are syntax errors. The server logs no stack of
// an error the parser returns.
func (t *tree) grammarSites() ([]Site, error) {
	b, err := os.ReadFile(t.dir(grammarFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Site
	rule := ""
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		if m := grammarRule.FindStringSubmatch(l); m != nil {
			rule = m[1]
		}
		m := grammarRaises.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		pkg := "parser"
		if m[1] != "" {
			pkg += "/" + m[1]
		}
		defs, err := t.errors(pkg)
		if err != nil {
			return nil, err
		}
		def, ok := defs[m[2]]
		if !ok {
			return nil, fmt.Errorf("%s:%d: no error %s", grammarFile, i+1, m[2])
		}
		warns := strings.Contains(m[0], "AppendWarn") || i+1 < len(lines) && strings.Contains(lines[i+1], "lastErrorAsWarn")
		out = append(out, Site{File: grammarFile, Func: RulePrefix + rule, Line: i + 1, Name: m[2], Errno: def.errno, Warns: warns, Frames: []string{NoFrame}})
	}
	return out, nil
}

// RulePrefix begins the Func of a site in the actions of a grammar rule.
const RulePrefix = "rule:"

type file struct {
	name string
	fset *token.FileSet
	ast  *ast.File
	// imports are the directories of the tree's packages, by the name the
	// file calls each.
	imports map[string]string
}

// dir is where a package of the tree is. The parser moved under pkg with the
// rest.
func (t *tree) dir(pkg string) string { return filepath.Join(t.root, filepath.FromSlash(t.pkg+pkg)) }

// parse reads the files of a package, its tests left out.
func (t *tree) parse(pkg string) ([]*file, error) {
	entries, err := os.ReadDir(t.dir(pkg))
	if err != nil {
		return nil, err
	}
	var out []*file
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") || generated[pkg+"/"+e.Name()] {
			continue
		}
		f := &file{name: e.Name(), fset: token.NewFileSet(), imports: map[string]string{}}
		if f.ast, err = parser.ParseFile(f.fset, filepath.Join(t.dir(pkg), e.Name()), nil, parser.SkipObjectResolution); err != nil {
			return nil, err
		}
		for _, im := range f.ast.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			rel, ok := strings.CutPrefix(p, module)
			if !ok {
				continue
			}
			rel = strings.TrimPrefix(rel, "pkg/")
			name := path.Base(rel)
			if im.Name != nil {
				name = im.Name.Name
			}
			f.imports[name] = rel
		}
		out = append(out, f)
	}
	return out, nil
}

// generated are the files the grammars make, whose errors parser.y names.
var generated = map[string]bool{"parser/parser.go": true, "parser/hintparser.go": true}

// readCodes reads the error numbers: constants the errno package declares, and
// the parser's own copy of MySQL's.
func (t *tree) readCodes() error {
	for _, pkg := range []string{"parser/mysql", "errno"} {
		files, err := t.parse(pkg)
		if err != nil {
			return err
		}
		for _, f := range files {
			for _, d := range f.ast.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.CONST {
					continue
				}
				for _, s := range g.Specs {
					v := s.(*ast.ValueSpec)
					for i, n := range v.Names {
						if i >= len(v.Values) || !strings.HasPrefix(n.Name, "Err") && !strings.HasPrefix(n.Name, "Warn") {
							continue
						}
						if l, ok := v.Values[i].(*ast.BasicLit); ok && l.Kind == token.INT {
							code, err := strconv.ParseInt(l.Value, 0, 64)
							if err != nil {
								return err
							}
							t.codes[n.Name] = int(code)
						}
					}
				}
			}
		}
	}
	if len(t.codes) < 1000 {
		return fmt.Errorf("%s: %d error numbers", t.root, len(t.codes))
	}
	return nil
}

// errors reads the error variables a package declares.
func (t *tree) errors(pkg string) (map[string]errDef, error) {
	if m, ok := t.errs[pkg]; ok {
		return m, nil
	}
	m := map[string]errDef{}
	t.errs[pkg] = m
	files, err := t.parse(pkg)
	if err != nil {
		if _, ok := err.(*fs.PathError); ok {
			return m, nil // not a package of this release's
		}
		return nil, err
	}
	for _, f := range files {
		for _, d := range f.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, s := range g.Specs {
				v := s.(*ast.ValueSpec)
				for i, n := range v.Names {
					if i < len(v.Values) {
						if def, ok := t.define(f, pkg, v.Values[i]); ok {
							m[n.Name] = def
						}
					}
				}
			}
		}
	}
	return m, nil
}

// define reads what an error variable is declared as: a class's error of a
// number, as dbterror.ClassDDL.NewStd(mysql.ErrDupFieldName) or
// NewStdErr(mysql.ErrUnsupportedDDLOperation, ...), or another variable.
func (t *tree) define(f *file, pkg string, x ast.Expr) (errDef, bool) {
	switch x := x.(type) {
	case *ast.CallExpr:
		s, ok := x.Fun.(*ast.SelectorExpr)
		if !ok {
			return errDef{}, false
		}
		switch s.Sel.Name {
		case "NewStd", "NewStdErr", "New":
			if len(x.Args) == 0 {
				return errDef{}, false
			}
			if id, ok := s.X.(*ast.Ident); ok && id.Name == "errors" {
				return errDef{errno: Unnumbered}, true
			}
			name := ""
			switch a := x.Args[0].(type) {
			case *ast.SelectorExpr:
				name = a.Sel.Name
			case *ast.Ident:
				name = a.Name
			}
			if n, ok := t.codes[name]; ok {
				return errDef{errno: n}, true
			}
			// A code the package numbers itself is no client's number.
			return errDef{errno: Unnumbered}, name != ""
		default:
			// ErrX.FastGenByArgs(...) as a variable: the same error.
			return t.define(f, pkg, s.X)
		}
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			if of, ok := f.imports[id.Name]; ok {
				return errDef{of: of, name: x.Sel.Name}, true
			}
		}
	case *ast.Ident:
		if strings.HasPrefix(strings.ToLower(x.Name), "err") {
			return errDef{of: pkg, name: x.Name}, true
		}
	}
	return errDef{}, false
}

// number is the number of the error an expression names: dbterror.ErrX, or
// ErrX of the package itself.
func (t *tree) number(f *file, pkg string, x ast.Expr) (name string, errno int, ok bool, err error) {
	of := pkg
	switch x := x.(type) {
	case *ast.SelectorExpr:
		id, isID := x.X.(*ast.Ident)
		if !isID {
			return "", 0, false, nil
		}
		if of, isID = f.imports[id.Name]; !isID {
			return "", 0, false, nil
		}
		name = x.Sel.Name
	case *ast.Ident:
		name = x.Name
	default:
		return "", 0, false, nil
	}
	at := name
	for range 8 {
		defs, err := t.errors(of)
		if err != nil {
			return "", 0, false, err
		}
		def, found := defs[at]
		if !found {
			return "", 0, false, nil
		}
		if def.name == "" {
			return name, def.errno, true, nil
		}
		of, at = def.of, def.name
	}
	return "", 0, false, fmt.Errorf("%s: %s names itself", pkg, name)
}

// stacked are the methods of an error that make one with a stack, and bare
// those that make one with none.
var (
	stacked = map[string]bool{"GenWithStack": true, "GenWithStackByArgs": true, "GenWithStackByCause": true}
	bare    = map[string]bool{"FastGen": true, "FastGenByArgs": true, "FastGenWithCause": true}
)

func (t *tree) sites(pkg string, f *file) ([]Site, error) {
	var out []Site
	for _, d := range f.ast.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		name := pkg + "." + funcName(fn)
		var fail error
		kept := false
		fast := false // within a call of a FastGen method
		add := func(p token.Pos, errName string, errno int, stack, warns bool) {
			out = append(out, Site{File: pkg + "/" + f.name, Func: name, Line: f.fset.Position(p).Line, Name: errName, Errno: errno, Stack: stack, Warns: warns, kept: kept, fast: fast})
		}
		// done are the expressions a site above them already counts.
		done := map[ast.Expr]bool{}
		// named adds the error x names, if it names one.
		named := func(at token.Pos, x ast.Expr, stack, warns bool) (is bool) {
			n, errno, ok, err := t.number(f, pkg, x)
			if err != nil {
				fail = err
			}
			if ok {
				done[x] = true
				add(at, n, errno, stack, warns)
			}
			return ok
		}
		var warning []ast.Node // the calls that take a warning, outermost first
		var visit func(n ast.Node) bool
		visit = func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if s, ok := x.Fun.(*ast.SelectorExpr); ok {
					warns := len(warning) > 0
					switch m := s.Sel.Name; {
					case m == "AppendWarning" || m == "AppendNote" || m == "AppendExtraWarning" || m == "AppendExtraNote":
						warning = append(warning, x)
						for _, a := range x.Args {
							named(a.Pos(), a, false, true)
							ast.Inspect(a, visit)
						}
						warning = warning[:len(warning)-1]
						return false
					case stacked[m] || bare[m]:
						fast = bare[m]
						if id, ok := s.X.(*ast.Ident); !named(x.Pos(), s.X, stacked[m], warns) && ok {
							add(x.Pos(), id.Name, 0, stacked[m], warns)
						}
						fast = false
					case m == "Trace" && len(x.Args) == 1:
						named(x.Pos(), x.Args[0], true, warns)
					case m == "New" || m == "Errorf":
						if id, ok := s.X.(*ast.Ident); ok && id.Name == "errors" {
							add(x.Pos(), "errors."+m, Unnumbered, true, warns)
						} else if ok && id.Name == "fmt" {
							add(x.Pos(), "fmt."+m, Unnumbered, false, warns)
						}
					}
				}
			case *ast.ReturnStmt:
				for _, r := range x.Results {
					if !done[r] {
						named(r.Pos(), r, false, false)
					}
				}
			case *ast.AssignStmt:
				// err = dbterror.ErrX, which a later return raises, or
				// p.err = dbterror.ErrX, which another function returns.
				// job.Warning = ..., which SHOW WARNINGS lists.
				if s, ok := x.Lhs[len(x.Lhs)-1].(*ast.SelectorExpr); ok {
					kept = s.Sel.Name == "err"
					if s.Sel.Name == "Warning" {
						warning = append(warning, x)
						defer func() { warning = warning[:len(warning)-1] }()
					}
				}
				for _, r := range x.Rhs {
					ast.Inspect(r, visit)
					if !done[r] {
						named(r.Pos(), r, false, false)
					}
				}
				kept = false
				return false
			}
			return true
		}
		ast.Inspect(fn.Body, visit)
		if fail != nil {
			return nil, fail
		}
	}
	return out, nil
}

// funcName is a function's name as a stack writes it: "(*executor).AddColumn".
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	x := fn.Recv.List[0].Type
	star := false
	if s, ok := x.(*ast.StarExpr); ok {
		star, x = true, s.X
	}
	generic := ""
	switch g := x.(type) {
	case *ast.IndexExpr:
		x, generic = g.X, "[...]"
	case *ast.IndexListExpr:
		x, generic = g.X, "[...]"
	}
	id, ok := x.(*ast.Ident)
	if !ok {
		return fn.Name.Name
	}
	if star {
		return "(*" + id.Name + generic + ")." + fn.Name.Name
	}
	return id.Name + generic + "." + fn.Name.Name
}
