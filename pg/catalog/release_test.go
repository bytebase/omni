package catalog

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// releaseName matches the constants that name a PostgreSQL release.
var releaseName = regexp.MustCompile(`^PG[0-9]+$`)

// TestReleaseDecidedInReleaseGo holds the package's code to release.go's
// rule: a release number decides something only in newRelease, and the rest
// of the code reads a field of c.release. It fails a file other than
// release.go that names a release constant or compares a Version() with
// anything.
func TestReleaseDecidedInReleaseGo(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		if name == "release.go" || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := goparser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				if releaseName.MatchString(n.Name) {
					t.Errorf("%s: %s names a release; read a field of c.release, which newRelease sets (release.go)", fset.Position(n.Pos()), n.Name)
				}
			case *ast.BinaryExpr:
				switch n.Op {
				case token.LSS, token.LEQ, token.GTR, token.GEQ, token.EQL, token.NEQ:
					if isVersionCall(n.X) || isVersionCall(n.Y) {
						t.Errorf("%s: compares Version(); read a field of c.release, which newRelease sets (release.go)", fset.Position(n.Pos()))
					}
				}
			}
			return true
		})
	}
}

// isVersionCall reports whether e is a call x.Version().
func isVersionCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Version"
}

// TestReleaseFollowsVersion checks that a catalog's release is its
// version's, as SetVersion and Clone leave it.
func TestReleaseFollowsVersion(t *testing.T) {
	for _, v := range []Version{0, PG12, PG13, PG14, PG15, PG16, PG17, PG18} {
		want := newRelease(v)
		if v == 0 {
			want = newRelease(defaultVersion)
		}
		c := NewWithVersion(v)
		for name, got := range map[string]*Catalog{"NewWithVersion": c, "Clone": c.Clone()} {
			if got.release.notNullConstraints != want.notNullConstraints || (got.release.refuseSyntax == nil) != (want.refuseSyntax == nil) {
				t.Errorf("%s(%d): release %+v, want %+v", name, v, got.release, want)
			}
		}
	}
}

// loadSQL17 is LoadSQL on PostgreSQL 17, for the tests written when a catalog
// given no release simulated 17.
func loadSQL17(sql string) (*Catalog, error) {
	return LoadSQLWithVersion(sql, PG17)
}
