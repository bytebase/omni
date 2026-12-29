package tidbsource

import (
	"go/ast"
	"slices"
	"strings"
)

// A callGraph is who calls whom in the packages read, by name: a call of a
// method is taken for one of every method of that name, since no types are
// read.
type callGraph struct {
	funcs   map[string]*function   // by package and name: "ddl.checkAddColumn"
	methods map[string][]*function // by a method's own name: "AddColumn"
	all     []*function
	// keepsEmpty is keepsEmptyStack's answer.
	keepsEmpty bool
}

type function struct {
	name string // "ddl.(*executor).AddColumn"
	file string // "ddl/executor.go"
	// calls are the functions it calls, "<package>.<name>", and the methods,
	// ".<name>".
	calls   map[string]bool
	callers []*function
	// traces says it adds a stack to an error it was given, and passes that it
	// may return one as it got it.
	traces, passes bool
	// raises says it returns the error a value of its keeps in a field err.
	raises bool
}

func (f *function) frame() string { return f.name + " (" + f.file + ")" }

// tracers are the functions of the errors package that add a stack to an
// error that has none.
var tracers = map[string]bool{"Trace": true, "Annotate": true, "Annotatef": true, "AddStack": true, "WithStack": true, "Wrap": true, "Wrapf": true}

func (g *callGraph) add(pkg string, f *file) {
	for _, d := range f.ast.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		x := &function{name: pkg + "." + funcName(fn), file: pkg + "/" + f.name, calls: map[string]bool{}}
		if fn.Recv == nil {
			g.funcs[pkg+"."+fn.Name.Name] = x
		} else {
			g.methods[fn.Name.Name] = append(g.methods[fn.Name.Name], x)
		}
		g.all = append(g.all, x)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				callee, traces := calleeOf(pkg, f, n)
				x.traces = x.traces || traces
				if traces && len(n.Args) > 0 {
					s, ok := n.Args[0].(*ast.SelectorExpr)
					x.raises = x.raises || ok && s.Sel.Name == "err"
				}
				if callee != "" {
					x.calls[callee] = true
				}
			case *ast.Ident:
				// A function handed on, as a callback, is called for all a
				// reader by name can tell.
				x.calls[pkg+"."+n.Name] = true
			case *ast.ReturnStmt:
				if len(n.Results) == 0 {
					x.passes = true // a named result
					break
				}
				switch r := n.Results[len(n.Results)-1].(type) {
				case *ast.Ident:
					x.passes = x.passes || r.Name != "nil"
				case *ast.CallExpr:
					_, traces := calleeOf(pkg, f, r)
					x.passes = x.passes || !traces
				}
			}
			return true
		})
	}
}

// calleeOf names what a call calls, or says that it adds a stack to an error.
func calleeOf(pkg string, f *file, c *ast.CallExpr) (callee string, traces bool) {
	fun := c.Fun
	switch x := fun.(type) {
	case *ast.IndexExpr:
		fun = x.X
	case *ast.IndexListExpr:
		fun = x.X
	}
	switch x := fun.(type) {
	case *ast.Ident:
		return pkg + "." + x.Name, false
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			if id.Name == "errors" {
				return "", tracers[x.Sel.Name]
			}
			if of, ok := f.imports[id.Name]; ok {
				return of + "." + x.Sel.Name, false
			}
		}
		return "." + x.Sel.Name, false
	}
	return "", false
}

func (g *callGraph) link() {
	for _, f := range g.all {
		for c := range f.calls {
			if m, ok := strings.CutPrefix(c, "."); ok {
				for _, to := range g.methods[m] {
					to.callers = append(to.callers, f)
				}
			} else if to := g.funcs[c]; to != nil && to != f {
				to.callers = append(to.callers, f)
			}
		}
	}
}

// castFrame is what the server's log names a value's conversion by where a
// job makes it, for a column's new type, though the error has a stack of its
// own, or an empty one (measured on every release the DDL corpus records: a
// value that is no JSON, and a number with letters behind it).
const castFrame = "ddl.(*updateColumnWorker).fetchRowColVals (ddl/column.go)"

// frames are the frames an answer names a site by.
func (g *callGraph) frames(s Site) []string {
	own := s.Func + " (" + s.File + ")"
	bare := s.fast && g.keepsEmpty
	if s.Stack || bare {
		at := own
		if bare {
			at = NoFrame
		}
		if strings.HasPrefix(s.Func, "types.") || strings.HasPrefix(s.Func, "table.") {
			return []string{castFrame, at}
		}
		return []string{at}
	}
	if s.kept {
		pkg, _, _ := strings.Cut(own, ".")
		out := []string{NoFrame}
		for _, f := range g.all {
			if f.raises && strings.HasPrefix(f.name, pkg+".") {
				out = append(out, f.frame())
			}
		}
		slices.Sort(out)
		return out
	}
	i := slices.IndexFunc(g.all, func(f *function) bool { return f.frame() == own })
	if i < 0 {
		return []string{AnyFrame}
	}
	var out []string
	add := func(frame string) {
		if !slices.Contains(out, frame) {
			out = append(out, frame)
		}
	}
	seen := map[*function]bool{}
	var up func(f *function)
	up = func(f *function) {
		if seen[f] || len(out) > maxFrames {
			return
		}
		seen[f] = true
		if f.traces {
			add(f.frame())
		}
		if !f.passes {
			return
		}
		if len(f.callers) == 0 {
			add(NoFrame)
		}
		for _, c := range f.callers {
			up(c)
		}
	}
	// The function the site is in hands it on bare, or traces the variable it
	// keeps it in.
	f := g.all[i]
	seen[f] = true
	if f.traces {
		add(f.frame())
	}
	if len(f.callers) == 0 {
		add(NoFrame)
	}
	for _, c := range f.callers {
		up(c)
	}
	if len(out) > maxFrames {
		return []string{AnyFrame}
	}
	slices.Sort(out)
	return out
}
