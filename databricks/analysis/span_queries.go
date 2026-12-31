package analysis

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/ast"
)

// cte is one query of a WITH clause, resolved where it is first read, so that
// one that nothing reads decides nothing.
type cte struct {
	*ast.CTE
	recursive bool
	next      *cte // the one before it
	outer     *scope
	rows      *relation
	// self is what its own query reads by its name while it is resolved.
	self *relation
}

func (u *unit) cteRows(c *cte) *relation {
	if c.rows != nil {
		return c.rows
	}
	if c.self != nil {
		return c.self
	}
	alias := &ast.TableAlias{Name: c.Name, Columns: c.Columns}
	at := place{ctes: c.next, outer: c.outer}
	branches := []ast.Body{c.Query.Body}
	if c.recursive {
		branches = unionBranches(c.Query.Body)
	}
	if len(branches) == 1 {
		// Its name is a table's, or a CTE's before it.
		c.rows = u.query(c.Query, at).named(alias)
		c.rows.columns = slices.Clip(c.rows.columns)
		return c.rows
	}

	// The first branch names the columns, and the others can read them. A column
	// of the CTE stands in for what its branches read, until all are known.
	at.ctes = c
	at = at.with(c.Query)
	c.self = &relation{}
	first, _ := u.body(branches[0], at)
	out := &relation{columns: first.shown()}
	c.self = &relation{columns: slices.Clone(out.columns)}
	u.recursions++
	standIns := make([]analysis.ColumnResource, len(out.columns))
	for i := range out.columns {
		standIns[i] = analysis.ColumnResource{Server: recursionServer, Table: strconv.Itoa(u.recursions), Column: strconv.Itoa(i)}
		c.self.columns[i].sources = analysis.ColumnSet{standIns[i]: true}
	}
	c.self = c.self.named(alias)
	for _, branch := range branches[1:] {
		rows, _ := u.body(branch, at)
		out = u.merged(out, rows)
	}
	u.tail(c.Query.Tail, &scope{u: u, place: at, output: out})
	computed := slices.ContainsFunc(out.columns, func(c column) bool { return !c.plain })
	for i := range out.columns {
		if i < len(standIns) {
			u.standIns[standIns[i]] = out.columns[i].sources
		}
		// One column may read another of the CTE.
		out.columns[i].plain = !computed
	}
	c.rows = out.named(alias)
	return c.rows
}

// recursionServer and parameterServer mark a column that stands for others, as
// no server is called.
const (
	recursionServer = "\x00recursion"
	parameterServer = "\x00parameter"
)

// unionBranches returns the bodies that a UNION, or a chain of them, puts
// together.
func unionBranches(body ast.Body) []ast.Body {
	var branches []ast.Body
	for {
		switch b := body.(type) {
		case *ast.Query:
			if b.CTEs == nil && b.Tail == nil {
				body = b.Body
				continue
			}
		case *ast.SetOperation:
			if b.Op == "UNION" {
				branches = append(branches, b.Right)
				body = b.Left
				continue
			}
		default:
		}
		branches = append(branches, body)
		slices.Reverse(branches)
		return branches
	}
}

// with returns the place after the WITH clause of a query.
func (at place) with(q *ast.Query) place {
	for _, c := range q.CTEs {
		at.ctes = &cte{CTE: c, recursive: q.Recursive, next: at.ctes, outer: at.outer}
	}
	return at
}

func (u *unit) query(q *ast.Query, at place) *relation {
	at = at.with(q)
	out, from := u.body(q.Body, at)
	u.tail(q.Tail, &scope{u: u, place: at, output: out, from: from})
	return out
}

// tail reads the queries in what follows a query's body. Its columns order the
// rows, and only a limit decides them.
func (u *unit) tail(tail *ast.Tail, s *scope) {
	if tail == nil {
		return
	}
	s.collect(tail.Limit, u.conditions)
	s.collect(tail.Offset, u.conditions)
	s.lenient = true
	for _, item := range tail.OrderBy {
		s.visit(item.Expr)
	}
	s.visit(tail.DistributeBy...)
}

// visit reads the queries in expressions, whose conditions decide something even
// where the expression's own value does not.
func (s *scope) visit(exprs ...ast.Expr) {
	for _, e := range exprs {
		s.collect(e, analysis.ColumnSet{})
	}
}

// body returns the rows of a query's body, and those that they were selected
// from, whose columns an ORDER BY can still name.
func (u *unit) body(body ast.Body, at place) (out, from *relation) {
	switch b := body.(type) {
	case *ast.Query:
		return u.query(b, at), nil
	case *ast.Select:
		return u.selected(b, nil, at)
	case *ast.FromQuery:
		from := u.from(b.From, nil, at)
		if len(b.Selects) == 0 {
			return from, nil
		}
		for _, s := range b.Selects {
			rows, _ := u.selected(s, from, at)
			if out == nil {
				out = rows
				continue
			}
			out = u.merged(out, rows)
		}
		return out, from
	case *ast.Values:
		return u.values(b, at), nil
	case *ast.Table:
		return u.from(b, nil, at), nil
	case *ast.SetOperation:
		return u.setOperation(b, at), nil
	case *ast.Pipe:
		input, _ := u.body(b.Input, at)
		return u.stage(b.Stage, input, at), nil
	default:
		return &relation{}, nil
	}
}

// setOperation returns the rows of two bodies as one, with the names of the
// first. INTERSECT and EXCEPT keep a row by what the other has.
func (u *unit) setOperation(op *ast.SetOperation, at place) *relation {
	chain := []*ast.SetOperation{op}
	left := op.Left
	for {
		next, ok := left.(*ast.SetOperation)
		if !ok {
			break
		}
		chain = append(chain, next)
		left = next.Left
	}
	out, _ := u.body(left, at)
	out = &relation{columns: out.shown()}
	for _, op := range slices.Backward(chain) {
		right, _ := u.body(op.Right, at)
		if op.Op != "UNION" {
			for _, side := range []*relation{out, right} {
				for _, c := range side.columns {
					if !c.hidden {
						addTo(u.conditions, c.sources)
					}
				}
			}
		}
		out = u.merged(out, right)
	}
	return out
}

func addTo(into, set analysis.ColumnSet) {
	for c := range set {
		into[c] = true
	}
}

// merged puts the rows of right under the columns of left.
func (u *unit) merged(left, right *relation) *relation {
	a, b := left.shown(), right.shown()
	isOpen := func(c column) bool { return c.open }
	if slices.ContainsFunc(a, isOpen) || slices.ContainsFunc(b, isOpen) {
		// Which column goes under which is not known.
		all := value{sources: union(sourcesOf(a), sourcesOf(b))}
		for i := range a {
			a[i].value = all
		}
		return &relation{columns: a}
	}
	if len(a) != len(b) {
		u.fail(errors.New("a set operation has queries of different numbers of columns"))
		return left
	}
	for i := range a {
		a[i].sources, a[i].plain = union(a[i].sources, b[i].sources), a[i].plain && b[i].plain
	}
	return &relation{columns: a}
}

func sourcesOf(columns []column) analysis.ColumnSet {
	sets := make([]analysis.ColumnSet, len(columns))
	for i, c := range columns {
		sets[i] = c.sources
	}
	return union(sets...)
}

// selected returns the rows of a SELECT, and those it selects from: its FROM
// clause, or before, the rows ahead of it.
func (u *unit) selected(sel *ast.Select, before *relation, at place) (out, from *relation) {
	from = u.from(sel.From, before, at)
	s := &scope{u: u, place: at, from: from, windows: sel.Windows}
	if sel.Tail != nil {
		s.windows = append(slices.Clip(s.windows), sel.Tail.Windows...)
	}
	s.collect(sel.Where, u.conditions)
	if made := s.windowsOf(sel.GroupBy); made != nil {
		from = &relation{columns: append(made, from.columns...)}
		s.from = from
	}
	switch {
	case sel.Script != nil:
		sources := analysis.ColumnSet{}
		for _, arg := range sel.Script.Args {
			s.collect(arg, sources)
		}
		names := sel.Script.Columns
		if names == nil {
			names = []string{"key", "value"}
		}
		out = computed(sources, "", names...)
	default:
		out = &relation{columns: s.items(sel.Items)}
	}

	after := *s
	after.output, after.aliases, after.generators = out, nil, nil
	after.collect(sel.Having, u.conditions)
	after.collect(sel.Qualify, u.conditions)
	after.lenient = true
	after.visit(sel.GroupBy...)
	u.tail(sel.Tail, &after)
	return out, from
}

// computed returns a relation of columns that all read sources, by the name of a
// relation if it has one.
func computed(sources analysis.ColumnSet, qualifier string, names ...string) *relation {
	out := &relation{columns: make([]column, len(names))}
	for i, name := range names {
		out.columns[i] = column{value: value{sources: sources}, name: name}
		if qualifier != "" {
			out.columns[i].qualifier = []string{qualifier}
		}
	}
	return out
}

// timeWindows are the functions that divide the rows by time. Such a call is a
// struct named by the function.
var timeWindows = wordSet("window session_window")

// windowsOf returns the columns that the calls of timeWindows in a GROUP BY add
// to the rows, ahead of the others.
func (s *scope) windowsOf(groupBy []ast.Expr) []column {
	var made []column
	for _, key := range groupBy {
		ast.Inspect(key, func(n ast.Node) bool {
			if call, ok := n.(*ast.Call); ok {
				if name, builtin := isBuiltin(call.Name); builtin && timeWindows[name] {
					// Grouping sets can repeat one.
					at := slices.IndexFunc(made, func(c column) bool { return c.name == name })
					if at < 0 {
						at = len(made)
						made = append(made, column{name: name, value: value{sources: analysis.ColumnSet{}, typ: s.typeOf(call)}})
					}
					s.collect(call, made[at].sources)
				}
			}
			_, isQuery := n.(*ast.Subquery)
			return !isQuery
		})
	}
	return made
}

// generatorItem is an item of a select list that calls a generator, which makes
// rows of its own. The columns are resolved where one is first named, which can
// be in the item before it.
type generatorItem struct {
	item *ast.NamedExpr
	call *ast.Call
	// names are the aliases of the columns, none where they keep their own.
	names    []string
	columns  []column
	resolved bool
}

func generatorOf(item *ast.NamedExpr) *generatorItem {
	call, ok := item.Expr.(*ast.Call)
	if !ok || !isGenerator(call.Name) {
		return nil
	}
	names := item.Aliases
	if item.Alias != "" {
		names = []string{item.Alias}
	}
	return &generatorItem{item: item, call: call, names: names}
}

// mayHave reports whether a column of the generator can have a name.
func (g *generatorItem) mayHave(name string) bool {
	return len(g.names) == 0 || slices.ContainsFunc(g.names, func(own string) bool { return strings.EqualFold(own, name) })
}

func (s *scope) resolve(g *generatorItem) []column {
	if g.resolved {
		return g.columns
	}
	g.resolved = true // an argument that names its own column finds none
	sources := analysis.ColumnSet{}
	for _, arg := range g.call.Args {
		s.collect(arg, sources)
	}
	g.columns = s.generatedBy(g.call.Name[len(g.call.Name)-1], g.call.Args, sources).named(&ast.TableAlias{Columns: g.names}).columns
	return g.columns
}

// items returns the columns of a select list.
func (s *scope) items(items []*ast.NamedExpr) []column {
	s.generators = nil
	for _, item := range items {
		if g := generatorOf(item); g != nil {
			s.generators = append(s.generators, g)
		}
	}
	columns := make([]column, 0, len(items))
	for _, item := range items {
		made := s.item(item)
		if len(made) == 1 && (item.Alias != "" || s.isField(item.Expr)) {
			s.aliases = append(s.aliases, made[0])
		}
		columns = append(columns, made...)
	}
	return columns
}

// isField reports whether an item is a field of a column, which the items after
// it can use by the field's name.
func (s *scope) isField(e ast.Expr) bool {
	switch n := e.(type) {
	case *ast.ColumnRef:
		hit, _ := s.lookup(n.Parts)
		return hit.fields > 0
	case *ast.Field:
		return n.Index == nil
	case *ast.Path:
		return n.Name != ""
	case *ast.Cast:
		path, ok := n.Expr.(*ast.Path)
		return ok && path.Name != ""
	default:
		return false
	}
}

// item returns the columns that one item of a select list makes.
func (s *scope) item(item *ast.NamedExpr) []column {
	switch e := item.Expr.(type) {
	case *ast.Star:
		return s.star(e)
	case *ast.ColumnRef:
		c := column{name: item.Alias}
		if hit, ok := s.lookup(e.Parts); ok {
			c.value = hit.value
			if c.name == "" && !hit.outer {
				c.qualifier = hit.qualifier
			}
		} else if !s.lenient {
			s.u.fail(s.u.columnNotFound(e.Parts))
		}
		if c.name == "" {
			c.name = s.name(e)
		}
		return []column{c}
	case *ast.Call:
		if at := slices.IndexFunc(s.generators, func(g *generatorItem) bool { return g.item == item }); at >= 0 {
			return s.resolve(s.generators[at])
		}
	default:
	}
	c := column{name: item.Alias, value: value{sources: analysis.ColumnSet{}}}
	s.collect(item.Expr, c.sources)
	c.typ = s.typeOf(item.Expr) // of a query, once it is resolved
	if c.name == "" {
		c.name = s.name(item.Expr)
	}
	if len(item.Aliases) > 0 {
		return computed(c.sources, "", item.Aliases...).columns
	}
	return []column{c}
}

// star returns the columns that * or t.* stands for, or the fields of a struct.
// The nearest scope that has a relation or a struct of the name says which.
func (s *scope) star(star *ast.Star) []column {
	var from relation
	for at := s; at != nil; at = at.outer {
		if at.from != nil {
			for _, c := range at.from.columns {
				if c.of(star.Qualifier) && (!c.hidden || c.qualified && len(star.Qualifier) > 0) {
					c.hidden, c.qualified = false, false
					from.columns = append(from.columns, c)
				}
			}
		}
		if len(from.columns) > 0 || len(star.Qualifier) == 0 {
			return s.except(&from, star.Except).columns
		}
		if hit, ok := at.lookup(star.Qualifier); ok && !hit.outer {
			from.columns = fieldsOf(hit.value)
			return s.except(&from, star.Except).columns
		}
	}
	s.u.fail(s.u.columnNotFound(append(slices.Clone(star.Qualifier), "*")))
	return nil
}

// except returns from, which it may change, without the columns names name.
func (s *scope) except(from *relation, names []*ast.ColumnRef) *relation {
	drop := map[int]bool{}
	for _, name := range names {
		at, fields := from.match(name.Parts)
		if len(at) == 0 {
			s.u.fail(s.u.columnNotFound(name.Parts))
		}
		for _, i := range at {
			switch {
			case from.columns[i].open:
			case fields == 0:
				drop[i] = true
			default:
				// The struct is made again without the field.
				from.columns[i].plain = false
				from.columns[i].typ = nil
			}
		}
	}
	out := from.columns[:0]
	for i, c := range from.columns {
		if !drop[i] {
			out = append(out, c)
		}
	}
	return &relation{columns: out}
}

// fieldsOf returns the fields of a struct as columns.
func fieldsOf(v value) []column {
	if v.typ == nil || v.typ.kind != "STRUCT" {
		return []column{{value: value{sources: v.sources}, open: true}}
	}
	columns := make([]column, len(v.typ.fields))
	for i, field := range v.typ.fields {
		columns[i] = column{value: value{sources: v.sources, typ: field.typ}, name: field.name}
	}
	return columns
}

// values returns the rows of VALUES, whose columns are col1, col2 and so on.
func (u *unit) values(values *ast.Values, at place) *relation {
	s := &scope{u: u, place: at}
	out := &relation{}
	for _, row := range values.Rows {
		cells := []ast.Expr{row}
		if named, ok := row.(*ast.NamedExpr); ok {
			row = named.Expr
		}
		if r, ok := row.(*ast.Row); ok {
			cells = r.Items
		} else if call, ok := row.(*ast.Call); ok && len(call.Name) == 1 && strings.EqualFold(call.Name[0], "struct") {
			cells = call.Args
		}
		for i, cell := range cells {
			if i == len(out.columns) {
				out.columns = append(out.columns, column{name: "col" + strconv.Itoa(i+1), value: value{sources: analysis.ColumnSet{}}})
			}
			c := &out.columns[i]
			s.collect(cell, c.sources)
			if c.typ == nil {
				c.typ = s.typeOf(cell)
			}
		}
	}
	return out.named(values.Alias)
}

// stage returns the rows that a stage of a pipe makes of input.
//
// https://docs.databricks.com/aws/en/sql/language-manual/sql-ref-syntax-qry-pipeline
func (u *unit) stage(stage ast.Stage, input *relation, at place) *relation {
	s := &scope{u: u, place: at, from: input}
	switch st := stage.(type) {
	case *ast.Select:
		out, _ := u.selected(st, input, at)
		return out
	case *ast.Extend:
		return &relation{columns: append(input.columns, s.items(st.Items)...)}
	case *ast.Set:
		return s.set(st)
	case *ast.Drop:
		return s.except(&relation{columns: slices.Clone(input.columns)}, st.Columns)
	case *ast.As:
		return input.named(&ast.TableAlias{Name: st.Alias})
	case *ast.Where:
		s.collect(st.Cond, u.conditions)
		return input
	case *ast.Aggregate:
		return s.aggregate(st)
	case *ast.Tail:
		u.tail(st, s)
		return input
	case ast.Relation:
		return u.from(st, input, at)
	default:
		return input
	}
}

// set returns the rows of a SET stage: each item takes the place of the column
// it names, and those after it read the new one.
func (s *scope) set(set *ast.Set) *relation {
	out := &relation{columns: slices.Clone(s.from.columns)}
	s.from = out
	for _, item := range set.Items {
		made := s.item(item)
		at, _ := out.match([]string{item.Alias})
		if len(made) != 1 || len(at) == 0 {
			s.u.fail(s.u.columnNotFound([]string{item.Alias}))
			continue
		}
		made[0].name = out.columns[at[0]].name
		out.columns[at[0]] = made[0]
	}
	return out
}

// aggregate returns the rows of an AGGREGATE stage: its keys, then its items. A
// number is a key that names a column by its place.
func (s *scope) aggregate(st *ast.Aggregate) *relation {
	out := &relation{}
	for _, key := range st.GroupBy {
		named, ok := key.(*ast.NamedExpr)
		if !ok {
			named = &ast.NamedExpr{Loc: key.GetLoc(), Expr: key}
		}
		if _, ok := named.Expr.(*ast.Literal); ok {
			input := s.from.shown()
			if n, err := strconv.Atoi(s.u.textAt(named.Expr)); err == nil && 0 < n && n <= len(input) {
				out.columns = append(out.columns, input[n-1])
				continue
			}
		}
		out.columns = append(out.columns, s.items([]*ast.NamedExpr{named})...)
	}
	out.columns = append(out.columns, s.items(st.Items)...)
	return out
}
