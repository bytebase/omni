package review

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/catalog"
	"github.com/bytebase/omni/review/walk"
)

// queryNeeds checks that each relation a view's query reads exists, and that
// one a sequence function names is a sequence (1146, 4089). ctes are the names,
// folded, of the WITH clauses around the query. One of them, or of the query's
// own, may be what a name reads, and is left alone.
func (b *builder) queryNeeds(sel *ast.SelectStmt, ctes []string) {
	if sel == nil {
		return
	}
	ctes = slices.Clone(ctes)
	for _, c := range sel.CTEs {
		ctes = append(ctes, strings.ToLower(c.Name))
	}
	ast.Inspect(sel, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectStmt:
			if x != sel {
				b.queryNeeds(x, ctes)
				return false
			}
		case *ast.NextValueForExpr:
			b.sequenceNeeds(x.Sequence, ctes)
			return false
		case *ast.PreviousValueForExpr:
			b.sequenceNeeds(x.Sequence, ctes)
			return false
		case *ast.FuncCallExpr:
			if tr := sequenceCallTarget(x); tr != nil {
				b.sequenceNeeds(tr, ctes)
			}
			b.functionNeeds(x)
		case *ast.TableRef:
			b.sourceNeeds(x, ctes)
		}
		return true
	})
}

// functionNeeds checks that the stored function of the current database a call
// can only name exists (1630): a lexer word that is no builtin. Any other name
// may be a loadable function's, which the sync does not list.
func (b *builder) functionNeeds(x *ast.FuncCallExpr) {
	if x.Schema != "" || x.NameQuoted || x.SpacedParen || b.w.lost || b.w.noDatabase || !catalog.StoredFunctionOnly(x.Name) {
		return
	}
	name := x.RawName
	if name == "" {
		name = x.Name
	}
	if k, ok := b.key(spaceFunction, name); ok {
		b.need(objKey(spaceFunction, b.w.current, k), walk.Present, nil, rangeOf(x.Loc), notFound("function", ident(name), ""), "")
	}
}

// sequenceCallTarget returns the sequence a call of NEXTVAL, LASTVAL, or SETVAL
// names, nil for any other call, which a quoted name makes: that of a stored
// function.
func sequenceCallTarget(x *ast.FuncCallExpr) *ast.TableRef {
	switch strings.ToUpper(x.Name) {
	case "NEXTVAL", "LASTVAL", "SETVAL":
	default:
		return nil
	}
	if x.Schema != "" || x.NameQuoted || len(x.Args) == 0 {
		return nil
	}
	ref, ok := x.Args[0].(*ast.ColumnRef)
	if !ok || ref.Star || ref.Schema != "" {
		return nil
	}
	return &ast.TableRef{Loc: ref.Loc, Schema: ref.Table, Name: ref.Column}
}

// sequenceNeeds checks that a sequence function's relation exists (1146)
// and is a sequence (4089). A temporary table of the name shadows it, and
// a common table expression's name is left alone.
func (b *builder) sequenceNeeds(tr *ast.TableRef, ctes []string) {
	if tr == nil || tr.Schema == "" && slices.Contains(ctes, strings.ToLower(tr.Name)) {
		return
	}
	r, st := b.ref(tr)
	if st != refOK {
		return
	}
	if f, temp, _ := b.resolve(r); temp || f == walk.Unknown {
		return
	}
	b.needKind(relKey(r.db, r.name), []string{relSequence}, r.rng, notFound("table", r.written, ""), r.written, "sequence")
}

// sourceNeeds checks that a relation a query reads exists (1146): a
// table, a view, or a sequence. DUAL and a common table expression's name
// are none, and a temporary table of the name may shadow it.
func (b *builder) sourceNeeds(tr *ast.TableRef, ctes []string) {
	if tr.Schema == "" && slices.Contains(ctes, strings.ToLower(tr.Name)) || b.isDual(tr) {
		return
	}
	r, st := b.ref(tr)
	if st != refOK {
		return
	}
	if f, temp, _ := b.resolve(r); temp || f == walk.Unknown {
		return
	}
	b.need(relKey(r.db, r.name), walk.Present, nil, r.rng, notFound("table", r.written, ""), "")
}

// isDual reports whether a table reference is the keyword DUAL, which reads
// no table; a quoted `dual` names one.
func (b *builder) isDual(tr *ast.TableRef) bool {
	if tr.Schema != "" || !strings.EqualFold(tr.Name, "dual") {
		return false
	}
	start := tr.Loc.Start
	return start >= 0 && start < len(b.w.sql) && b.w.sql[start] != '`' && b.w.sql[start] != '"'
}
