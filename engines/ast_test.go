package engines

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestEveryNodeTypeIsBuilt fails for a syntax tree node no omni code creates:
// its cases in the walker and the analyses can never run. A fork starts with
// its parent's nodes, so it is where they are left behind.
func TestEveryNodeTypeIsBuilt(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("..", "*", "ast"))
	if err != nil {
		t.Fatal(err)
	}
	nested, err := filepath.Glob(filepath.Join("..", "*", "*", "ast"))
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range append(dirs, nested...) {
		rel := filepath.ToSlash(strings.TrimPrefix(dir, ".."+string(filepath.Separator)))
		t.Run(rel, func(t *testing.T) {
			t.Parallel()
			nodes, built := map[string]bool{}, map[string]bool{}
			engine, _, _ := strings.Cut(rel, "/")
			err := filepath.WalkDir(filepath.Join("..", engine), func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
					return err
				}
				f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
				if err != nil {
					return err
				}
				if filepath.Dir(path) == dir {
					markNodes(f, nodes)
					markBuilt(f, "", built)
				} else if name := importName(f, "github.com/bytebase/omni/"+rel); name != "" {
					markBuilt(f, name, built)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(nodes) == 0 {
				t.Fatal("found no node types")
			}
			var unbuilt []string
			for name := range nodes {
				if !built[name] {
					unbuilt = append(unbuilt, name)
				}
			}
			slices.Sort(unbuilt)
			if len(unbuilt) > 0 {
				t.Errorf("no code creates %s: delete the types and the cases that handle them", strings.Join(unbuilt, ", "))
			}
		})
	}
}

// markNodes adds f's node types: those that embed Loc, or that f gives a node
// method, GetLoc or a marker such as stmtNode.
func markNodes(f *ast.File, nodes map[string]bool) {
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if st, ok := spec.Type.(*ast.StructType); ok {
			for _, field := range st.Fields.List {
				if id, ok := field.Type.(*ast.Ident); ok && id.Name == "Loc" && len(field.Names) == 0 {
					nodes[spec.Name.Name] = true
				}
			}
		}
		return true
	})
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil {
			continue
		}
		if name := fn.Name.Name; name != "GetLoc" && !strings.HasSuffix(name, "Node") {
			continue
		}
		recv := fn.Recv.List[0].Type
		if star, ok := recv.(*ast.StarExpr); ok {
			recv = star.X
		}
		if id, ok := recv.(*ast.Ident); ok {
			nodes[id.Name] = true
		}
	}
}

// markBuilt adds the types of package pkg that f creates a value of: a
// literal, new, a variable, or a field or element held by value. An empty pkg
// is f's own package.
func markBuilt(f *ast.File, pkg string, built map[string]bool) {
	mark := func(typ ast.Expr) {
		for {
			switch t := typ.(type) {
			case *ast.ArrayType:
				typ = t.Elt
			case *ast.MapType:
				typ = t.Value
			case *ast.SelectorExpr:
				if id, ok := t.X.(*ast.Ident); ok && pkg != "" && id.Name == pkg {
					built[t.Sel.Name] = true
				}
				return
			case *ast.Ident:
				if pkg == "" {
					built[t.Name] = true
				}
				return
			default:
				return
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			mark(n.Type)
			// The elements of []*T{{...}} are Ts.
			if list, ok := n.Type.(*ast.ArrayType); ok {
				if star, ok := list.Elt.(*ast.StarExpr); ok {
					mark(star.X)
				}
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "new" && len(n.Args) == 1 {
				mark(n.Args[0])
			}
		case *ast.ValueSpec:
			mark(n.Type)
		case *ast.StructType:
			for _, field := range n.Fields.List {
				mark(field.Type)
			}
		}
		return true
	})
}

// importName returns the name f gives the package at path, or "".
func importName(f *ast.File, path string) string {
	for _, spec := range f.Imports {
		if strings.Trim(spec.Path.Value, `"`) == path {
			if spec.Name != nil {
				return spec.Name.Name
			}
			return "ast"
		}
	}
	return ""
}
