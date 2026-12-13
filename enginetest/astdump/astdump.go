// Package astdump prints an engine's AST as text for tests to compare.
package astdump

import (
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

// String prints node as {Type start-end :Field value ...}, an enum as its
// constant's name. It leaves out a field at its zero value, except an enum
// whose zero is a value of its own rather than a None.
func String(node any) string {
	return dump(node, true)
}

// Shape is String without positions, for trees parsed from different text.
func Shape(node any) string {
	return dump(node, false)
}

func dump(node any, positions bool) string {
	p := printer{positions: positions}
	p.value(reflect.ValueOf(node))
	return p.String()
}

type printer struct {
	strings.Builder
	positions bool
}

func (p *printer) value(v reflect.Value) {
	switch v.Kind() {
	case reflect.Invalid:
		p.WriteString("<nil>")
	case reflect.Interface, reflect.Pointer:
		p.value(v.Elem())
	case reflect.Struct:
		if isPosition(v.Type()) {
			fmt.Fprintf(p, "%d-%d", v.FieldByName("Start").Int(), v.FieldByName("End").Int())
			return
		}
		p.WriteString("{" + v.Type().Name())
		if loc := v.FieldByName("Loc"); loc.IsValid() && p.positions {
			p.WriteByte(' ')
			p.value(loc)
		}
		for i := range v.NumField() {
			field, typ := v.Field(i), v.Type().Field(i)
			switch {
			case typ.Name == "Loc":
				continue
			case isPosition(typ.Type):
				if !p.positions {
					continue
				}
			case field.IsZero():
				if name, ok := enumName(field); !ok || strings.HasSuffix(name, "None") {
					continue
				}
			}
			p.WriteString(" :" + typ.Name + " ")
			p.value(field)
		}
		p.WriteByte('}')
	case reflect.Slice, reflect.Array:
		p.WriteByte('(')
		for i := range v.Len() {
			if i > 0 {
				p.WriteByte(' ')
			}
			p.value(v.Index(i))
		}
		p.WriteByte(')')
	case reflect.String:
		fmt.Fprintf(p, "%q", v.String())
	default:
		if name, ok := enumName(v); ok {
			p.WriteString(name)
			return
		}
		fmt.Fprint(p, v)
	}
}

func isPosition(t reflect.Type) bool {
	return t.Kind() == reflect.Struct && t.Name() == "Loc"
}

func isEnum(t reflect.Type) bool {
	return t.PkgPath() != "" && reflect.Int <= t.Kind() && t.Kind() <= reflect.Uint64
}

func enumName(v reflect.Value) (string, bool) {
	t := v.Type()
	if !isEnum(t) {
		return "", false
	}
	names, ok := enums.Load(t.PkgPath())
	if !ok {
		names, _ = enums.LoadOrStore(t.PkgPath(), enumNames(t.PkgPath()))
	}
	var number string
	if v.CanInt() {
		number = strconv.FormatInt(v.Int(), 10)
	} else {
		number = strconv.FormatUint(v.Uint(), 10)
	}
	name, ok := names.(map[string]string)[t.Name()+" "+number]
	return name, ok
}

// enums holds enumNames of each package seen, by import path.
var enums sync.Map

// enumNames reads the names of a package's typed constants from its source,
// since reflection has none, keyed by type name and value.
func enumNames(pkgPath string) map[string]string {
	dir, err := sourceDir(pkgPath)
	if err != nil {
		panic(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		panic(err)
	}
	fset := token.NewFileSet()
	var parsed []*ast.File
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			panic(err)
		}
		parsed = append(parsed, f)
	}
	// Constants need none of the package's imports, so failing to resolve
	// those is no error here.
	config := types.Config{IgnoreFuncBodies: true, Importer: noImports{}, Error: func(error) {}}
	pkg, _ := config.Check(pkgPath, fset, parsed, nil)
	names := map[string]string{}
	for _, name := range pkg.Scope().Names() {
		c, ok := pkg.Scope().Lookup(name).(*types.Const)
		if !ok || c.Val().Kind() != constant.Int {
			continue
		}
		if named, ok := c.Type().(*types.Named); ok {
			names[named.Obj().Name()+" "+c.Val().ExactString()] = name
		}
	}
	return names
}

type noImports struct{}

func (noImports) Import(path string) (*types.Package, error) {
	return nil, errors.New("not imported: " + path)
}

// sourceDir finds a package of this module from a test's working directory,
// which is inside it.
func sourceDir(pkgPath string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, strings.TrimPrefix(pkgPath, "github.com/bytebase/omni/")), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod above the working directory")
		}
		dir = parent
	}
}
