package analysis

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/ast"
	"github.com/bytebase/omni/databricks/internal/builtins"
	"github.com/bytebase/omni/databricks/parser"
	"github.com/bytebase/omni/metadata"
)

// from returns the rows of an item of a FROM clause. before are the rows ahead
// of a clause that has no item of its own.
func (u *unit) from(rel ast.Relation, before *relation, at place) *relation {
	switch n := rel.(type) {
	case nil:
		return cmp.Or(before, &relation{})
	case *ast.Table:
		return u.table(n.Name, at).named(n.Alias)
	case *ast.TableFunction:
		s := &scope{u: u, place: at}
		return s.rows(n).named(n.Alias)
	case *ast.Subquery:
		out := &relation{}
		for _, c := range u.query(n.Query, at).shown() {
			c.qualifier = nil
			out.columns = append(out.columns, c)
		}
		return out.named(n.Alias)
	case *ast.Values:
		return u.values(n, at)
	case *ast.Alias:
		return u.from(n.Input, before, at).named(n.Alias)
	case *ast.Join:
		return u.join(n, before, at)
	case *ast.LateralView:
		input := u.from(n.Input, before, at)
		s := &scope{u: u, place: at, from: input}
		rows := s.function(n.Function, n.Args).named(&ast.TableAlias{Name: n.Alias, Columns: n.Columns})
		return &relation{columns: append(slices.Clip(input.columns), rows.columns...)}
	case *ast.Pivot:
		return u.pivot(n, u.from(n.Input, before, at), at)
	case *ast.Unpivot:
		return u.unpivot(n, u.from(n.Input, before, at)).named(n.Alias)
	case *ast.BinBy:
		return u.binBy(n, u.from(n.Input, before, at)).named(n.Alias)
	case *ast.GapFill:
		return u.gapFill(n, u.from(n.Input, before, at)).named(n.Alias)
	case *ast.MatchRecognize:
		return u.matchRecognize(n, u.from(n.Input, before, at), at).named(n.Alias)
	default:
		return &relation{}
	}
}

// join puts two relations side by side. What it compares decides the rows.
func (u *unit) join(j *ast.Join, before *relation, at place) *relation {
	left := u.from(j.Left, before, at)
	inner := at
	if j.Lateral {
		inner.outer = &scope{u: u, place: at, from: left}
	}
	right := u.from(j.Right, nil, inner)
	both := &relation{columns: append(slices.Clip(left.columns), right.columns...)}
	s := &scope{u: u, place: at, from: both}
	s.collect(j.On, u.conditions)
	s.collect(j.Nearest, u.conditions)

	using := j.Using
	if j.Natural {
		merged := map[string]int{}
		for _, c := range left.shown() {
			// A name that both sides have twice is merged twice.
			name := strings.ToLower(c.name)
			if at, _ := right.match([]string{name}); len(at) > merged[name] && !c.open && !right.columns[at[0]].hidden {
				using = append(using, c.name)
				merged[name]++
			}
		}
	}
	if len(using) > 0 {
		both = u.using(j.Kind, left, right, using)
	}
	if j.Kind == ast.JoinSemi || j.Kind == ast.JoinAnti {
		both = &relation{columns: both.columns[:len(left.columns):len(left.columns)]}
	}
	return both
}

// using merges the columns that both sides of a join have by a name of names:
// they come first, once, from the side that has every row, or from both in a
// FULL JOIN. The other is still there by its table's name.
func (u *unit) using(kind ast.JoinKind, left, right *relation, names []string) *relation {
	l, r := slices.Clone(left.columns), slices.Clone(right.columns)
	var merged []column
	drop := map[*column]bool{}
	for _, name := range names {
		a, okLeft := left.find([]string{name})
		b, okRight := right.find([]string{name})
		if !okLeft || !okRight {
			u.fail(u.columnNotFound([]string{name}))
			continue
		}
		addTo(u.conditions, a.sources)
		addTo(u.conditions, b.sources)
		atLeft, _ := left.match([]string{name})
		atRight, _ := right.match([]string{name})
		kept, hidden := &l[atLeft[0]], &r[atRight[0]]
		if kind == ast.JoinRight {
			kept, hidden = hidden, kept
		}
		c := *kept
		if kind == ast.JoinFull {
			c = column{name: c.name, value: value{sources: union(a.sources, b.sources), typ: a.typ}}
			kept.hidden, kept.qualified = true, true
		} else if !kept.open {
			drop[kept] = true
		}
		if c.open {
			c.open, c.name = false, name
		}
		if !hidden.open {
			hidden.hidden, hidden.qualified = true, true
		}
		merged = append(merged, c)
	}
	out := &relation{columns: merged}
	for _, side := range [][]column{l, r} {
		for i := range side {
			if !drop[&side[i]] {
				out.columns = append(out.columns, side[i])
			}
		}
	}
	return out
}

// pivot returns the rows of a PIVOT: the columns it does not use, then one for
// each value and aggregate. Which row a value comes from depends on the FOR
// columns.
func (u *unit) pivot(p *ast.Pivot, input *relation, at place) *relation {
	s := &scope{u: u, place: at, from: input}
	used := map[int]bool{}
	use := func(ref *ast.ColumnRef) {
		at, _ := input.match(ref.Parts)
		for _, i := range at {
			used[i] = true
		}
	}
	by := analysis.ColumnSet{}
	for _, ref := range p.For {
		use(ref)
		s.collect(ref, by)
	}
	aggregates := make([]column, len(p.Aggregates))
	for i, aggregate := range p.Aggregates {
		ast.Inspect(aggregate, func(n ast.Node) bool {
			if ref, ok := n.(*ast.ColumnRef); ok {
				use(ref)
			}
			return true
		})
		sources := maps.Clone(by)
		s.collect(aggregate.Expr, sources)
		aggregates[i] = column{value: value{sources: sources}, name: cmp.Or(aggregate.Alias, s.name(aggregate.Expr))}
	}
	out := &relation{}
	for i, c := range input.columns {
		if !used[i] && !c.hidden {
			out.columns = append(out.columns, c)
		}
	}
	for _, item := range p.In {
		name := cmp.Or(item.Alias, s.pivotValue(item.Expr))
		for _, c := range aggregates {
			if len(aggregates) > 1 {
				c.name = name + "_" + c.name
			} else {
				c.name = name
			}
			out.columns = append(out.columns, c)
		}
	}
	return out
}

// pivotValue returns the name a value of PIVOT gives its columns, which is its
// text as a string, or {a, b} for a row.
func (s *scope) pivotValue(e ast.Expr) string {
	if row, ok := e.(*ast.Row); ok {
		texts := make([]string, len(row.Items))
		for i, item := range row.Items {
			texts[i] = s.pivotValue(item)
		}
		return "{" + strings.Join(texts, ", ") + "}"
	}
	text := s.u.textAt(e)
	if word, rest, ok := strings.Cut(text, " "); ok && (strings.EqualFold(word, "DATE") || strings.EqualFold(word, "TIMESTAMP")) {
		return strings.Trim(rest, " '\"")
	}
	if strings.EqualFold(text, "NULL") {
		return "null"
	}
	return s.nameInside(e)
}

// unpivot returns the rows of an UNPIVOT: the columns it does not use, the name
// of the columns a row comes from, and their values.
func (u *unit) unpivot(p *ast.Unpivot, input *relation) *relation {
	used := map[int]bool{}
	values := make([]column, len(p.Values))
	for i, name := range p.Values {
		values[i] = column{name: name, value: value{plain: true}}
	}
	for _, in := range p.In {
		for i, ref := range in.Columns {
			at, _ := input.match(ref.Parts)
			hit, ok := input.find(ref.Parts)
			if !ok {
				u.fail(u.columnNotFound(ref.Parts))
				continue
			}
			if len(at) > 0 && !input.columns[at[0]].open {
				used[at[0]] = true
			}
			if i < len(values) {
				v := &values[i]
				v.sources, v.plain, v.typ = union(v.sources, hit.sources), v.plain && hit.plain, hit.typ
			}
		}
	}
	out := &relation{}
	for i, c := range input.columns {
		if !used[i] && !c.hidden {
			out.columns = append(out.columns, c)
		}
	}
	out.columns = append(out.columns, column{name: p.Name})
	out.columns = append(out.columns, values...)
	return out
}

// binBy returns the rows of a BIN BY, which spreads the columns it distributes
// over the bins of a range and adds the bin and its share.
func (u *unit) binBy(b *ast.BinBy, input *relation) *relation {
	s := &scope{u: u, from: input}
	bounds := analysis.ColumnSet{}
	s.collect(b.Start, bounds)
	s.collect(b.End, bounds)
	out := &relation{columns: slices.Clone(input.columns)}
	for _, ref := range b.Distribute {
		at, _ := input.match(ref.Parts)
		if len(at) == 0 {
			u.fail(u.columnNotFound(ref.Parts))
			continue
		}
		c := &out.columns[at[0]]
		c.sources, c.plain, c.qualifier = union(c.sources, bounds), false, nil
	}
	added := computed(bounds, "", cmp.Or(b.BinStart, "bin_start"), cmp.Or(b.BinEnd, "bin_end"), cmp.Or(b.BinRatio, "bin_distribute_ratio"))
	out.columns = append(out.columns, added.columns...)
	return out
}

// gapFill returns the rows of a GAP FILL. Every column can be filled with one of
// another row, which the order picks.
func (u *unit) gapFill(g *ast.GapFill, input *relation) *relation {
	s := &scope{u: u, from: input}
	order := analysis.ColumnSet{}
	s.collect(g.OrderBy, order)
	for _, bin := range g.Bins {
		s.collect(bin, order)
	}
	out := &relation{columns: slices.Clone(input.columns)}
	for _, fill := range g.Fill {
		at, _ := input.match(fill.Column.Parts)
		if len(at) == 0 {
			u.fail(u.columnNotFound(fill.Column.Parts))
			continue
		}
		constant := analysis.ColumnSet{}
		s.collect(fill.Constant, constant)
		c := &out.columns[at[0]]
		c.sources, c.plain = union(c.sources, order, constant), false
	}
	for _, name := range []string{g.BinStart, g.IsGenerated} {
		if name != "" {
			out.columns = append(out.columns, computed(order, "", name).columns...)
		}
	}
	return out
}

// matchRecognize returns the rows of a MATCH_RECOGNIZE: the columns that divide
// the rows, those that order them where each row stays, the measures, and then
// the others.
func (u *unit) matchRecognize(m *ast.MatchRecognize, input *relation, at place) *relation {
	s := &scope{u: u, place: at, from: input.matched(m)}
	for _, define := range m.Define {
		s.collect(define.Expr, u.conditions)
	}
	out := &relation{}
	taken := map[int]bool{}
	take := func(e ast.Expr) {
		ref, ok := e.(*ast.ColumnRef)
		if !ok {
			return
		}
		at, _ := input.match(ref.Parts)
		if len(at) > 0 && !taken[at[0]] {
			taken[at[0]] = true
			out.columns = append(out.columns, input.columns[at[0]])
		}
	}
	for _, ref := range m.PartitionBy {
		take(ref)
	}
	if m.AllRows {
		for _, item := range m.OrderBy {
			take(item.Expr)
		}
	}
	out.columns = append(out.columns, s.items(m.Measures)...)
	if m.AllRows {
		for i, c := range input.columns {
			if !taken[i] && !c.hidden {
				out.columns = append(out.columns, c)
			}
		}
	}
	return out
}

// matched returns the columns of r with, beside each, the one that a variable of
// the pattern names, as in a.amount. The variables are those that DEFINE and the
// measures name.
func (r *relation) matched(m *ast.MatchRecognize) *relation {
	variables := map[string]bool{}
	for _, exprs := range [][]*ast.NamedExpr{m.Define, m.Measures} {
		for _, e := range exprs {
			ast.Inspect(e, func(n ast.Node) bool {
				if ref, ok := n.(*ast.ColumnRef); ok && len(ref.Parts) > 1 {
					variables[strings.ToLower(ref.Parts[0])] = true
				}
				return true
			})
		}
	}
	out := &relation{columns: slices.Clone(r.columns)}
	for variable := range variables {
		if slices.ContainsFunc(r.columns, func(c column) bool {
			return strings.EqualFold(c.name, variable) || c.of([]string{variable}) && len(c.qualifier) > 0
		}) {
			continue
		}
		for _, c := range r.columns {
			if !c.hidden {
				c.hidden, c.qualified, c.qualifier = true, true, []string{variable}
				out.columns = append(out.columns, c)
			}
		}
	}
	return out
}

// table returns the rows of the CTE, table or view that parts name.
func (u *unit) table(parts []string, at place) *relation {
	if len(parts) == 0 {
		u.fail(errors.New("a table's name is not in the text of the query"))
		return &relation{}
	}
	if len(parts) == 1 {
		for c := at.ctes; c != nil; c = c.next {
			if strings.EqualFold(c.Name, parts[0]) {
				return u.cteRows(c)
			}
		}
	}
	if !isName(parts) {
		return &relation{columns: []column{{open: true, name: "*", qualifier: parts}}}
	}
	resource := u.resourceOf(parts, u.in)
	columns, err := u.columnsOf(resource)
	if err != nil {
		u.fail(err)
	}
	return &relation{columns: slices.Clip(columns)}
}

// tracedRelation is the lineage of a table or view. A nil one is being traced.
type tracedRelation struct {
	columns []column
	err     error
}

// columnsOf returns the columns of the table or view resource names. Those of a
// view read what its query reads.
func (r *relations) columnsOf(resource analysis.ColumnResource) ([]column, error) {
	traced, ok := r.traced[resource]
	if !ok {
		r.traced[resource] = nil
		traced = &tracedRelation{}
		traced.columns, traced.err = r.trace(resource)
		r.traced[resource] = traced
	}
	if traced == nil {
		return nil, fmt.Errorf("the view %s reads itself", resource)
	}
	return traced.columns, traced.err
}

func (r *relations) trace(resource analysis.ColumnResource) ([]column, error) {
	qualifier := []string{resource.Database, resource.Schema, resource.Table}
	if resource.Schema == informationSchema || resource.Database == systemCatalog {
		// No sync reads these.
		return []column{{open: true, name: "*", qualifier: qualifier, value: value{plain: true}}}, nil
	}
	schema := r.lookup(resource.Database).Schema(resource.Schema)
	var stored []*metadata.ColumnMetadata
	definition, isView := "", false
	if schema != nil {
		if table := schema.Table(resource.Table); table != nil {
			stored = table.GetColumns()
		} else if table := schema.ExternalTable(resource.Table); table != nil {
			stored = table.GetColumns()
		} else if view := schema.View(resource.Table); view != nil {
			stored, definition, isView = view.GetColumns(), view.GetDefinition(), true
		} else if view := schema.MaterializedView(resource.Table); view != nil {
			stored, definition, isView = view.GetColumns(), view.GetDefinition(), true
		} else {
			schema = nil
		}
	}
	if schema == nil {
		return nil, &analysis.ResourceNotFoundError{Database: &resource.Database, Schema: &resource.Schema, Table: &resource.Table}
	}
	if isView {
		return r.traceView(resource, qualifier, stored, definition)
	}
	if len(stored) == 0 {
		return nil, &analysis.UnresolvedColumnsError{Relations: []analysis.ColumnResource{resource}}
	}
	columns := make([]column, 0, len(stored)+1)
	for _, c := range stored {
		own := resource
		own.Column = c.GetName()
		columns = append(columns, column{name: c.GetName(), qualifier: qualifier, value: value{
			sources: analysis.ColumnSet{own: true}, plain: true, typ: readType(cmp.Or(c.GetDatabricks().GetType(), c.GetType())),
		}})
	}
	return append(columns, column{name: "_metadata", qualifier: qualifier, hidden: true, value: value{plain: true}}), nil
}

// traceView returns the columns of a view, each with its own among its sources
// and what the view's query reads for it, in the view's own schema.
func (r *relations) traceView(resource analysis.ColumnResource, qualifier []string, stored []*metadata.ColumnMetadata, definition string) ([]column, error) {
	result, err := parser.Parse(definition)
	if err != nil {
		return nil, fmt.Errorf("the columns that the view %s reads are not known: %w", resource, err)
	}
	statement, ok := result.Statements[0].(*parser.ParsedStmt)
	if len(result.Statements) != 1 || !ok || statement.Query == nil {
		return nil, fmt.Errorf("the columns that the view %s reads are not known: its definition is no query", resource)
	}
	u := r.unit(definition, namespace{catalog: resource.Database, schema: resource.Schema})
	out := u.query(statement.Query, place{})
	u.settle(out)
	if u.err != nil {
		return nil, fmt.Errorf("failed to trace the view %s: %w", resource, u.err)
	}
	columns := out.shown()
	if len(stored) > 0 {
		// A query that selects * returns what its tables have gained since the
		// view was made, too.
		byPlace := len(columns) == len(stored) && !slices.ContainsFunc(columns, func(c column) bool { return c.open })
		made := &relation{columns: columns}
		columns = make([]column, len(stored))
		for i, c := range stored {
			switch {
			case byPlace:
				columns[i].value = made.columns[i].value
			default:
				hit, ok := made.find([]string{c.GetName()})
				if !ok {
					return nil, fmt.Errorf("the query of the view %s has no column %s", resource, c.GetName())
				}
				columns[i].value = hit.value
			}
			columns[i].name, columns[i].typ = c.GetName(), readType(cmp.Or(c.GetDatabricks().GetType(), c.GetType()))
		}
	}
	for i := range columns {
		c := &columns[i]
		c.qualifier = qualifier
		if !c.open {
			own := resource
			own.Column = c.name
			c.sources = union(analysis.ColumnSet{own: true}, c.sources)
		}
	}
	return columns, nil
}

// generators are the functions that return rows for each row of a select list.
var generators = wordSet(`explode explode_outer inline inline_outer json_tuple posexplode posexplode_outer stack
	variant_explode variant_explode_outer`)

// isBuiltin reports whether parts name a built-in function, which hides one of
// the same name in the current schema, and returns the name.
func isBuiltin(parts []string) (string, bool) {
	if len(parts) == 0 {
		return "", false
	}
	name, qualifier := strings.ToLower(parts[len(parts)-1]), strings.ToLower(strings.Join(parts[:len(parts)-1], "."))
	return name, (qualifier == "" || qualifier == "builtin" || qualifier == "system.builtin") && builtins.Has(name)
}

func isGenerator(parts []string) bool {
	name, ok := isBuiltin(parts)
	return ok && generators[name]
}

// rows returns the rows of a call of a table function in FROM.
func (s *scope) rows(call *ast.TableFunction) *relation {
	out := s.function(call.Name, call.Args)
	if name, ok := isBuiltin(call.Name); !ok || name != "unnest" && call.Columns == nil {
		return out
	}
	sources := analysis.ColumnSet{}
	for _, arg := range call.Args {
		s.collect(arg, sources)
	}
	out = &relation{}
	for _, c := range call.Columns { // of JSON_TABLE
		out.columns = append(out.columns, column{name: c.Name, value: value{sources: sources, typ: readType(c.Type)}})
	}
	if call.Columns != nil {
		return out
	}
	for i, arg := range call.Args {
		name := "col"
		if len(call.Args) > 1 {
			name += strconv.Itoa(i)
		}
		v := value{sources: analysis.ColumnSet{}, typ: s.typeOf(arg).element("")}
		s.collect(arg, v.sources)
		out.columns = append(out.columns, column{name: name, value: v})
	}
	if call.Ordinality {
		out.columns = append(out.columns, column{name: "ordinality", value: value{sources: sources}})
	}
	return out
}

// function returns the rows of a table function.
func (s *scope) function(parts []string, args []ast.Expr) *relation {
	sources := analysis.ColumnSet{}
	for _, arg := range args {
		s.collect(arg, sources)
	}
	name, builtin := isBuiltin(parts)
	if !builtin {
		return s.called(parts, args)
	}
	switch name {
	case "range":
		return computed(sources, "", "id")
	case "sql_keywords":
		return computed(sources, "", "keyword", "reserved")
	case "collations":
		return computed(sources, "", "CATALOG", "SCHEMA", "NAME", "LANGUAGE", "COUNTRY", "ACCENT_SENSITIVITY", "CASE_SENSITIVITY", "PAD_ATTRIBUTE", "ICU_VERSION")
	case "table_changes", "vector_search":
		return s.indexed(name, args, sources)
	default:
	}
	switch {
	case generators[name]:
		return s.generatedBy(name, args, sources)
	case rowlessFunctions[name] || otherFunctions[name] || fileFunctions[name] != "":
		return &relation{columns: []column{{open: true, name: "*", value: value{sources: sources}}}}
	default:
		return s.called(parts, args)
	}
}

// indexed returns the rows of table_changes and vector_search: those of the
// table that an argument names, and what they add.
func (s *scope) indexed(name string, args []ast.Expr, sources analysis.ColumnSet) *relation {
	table, named := "", false
	for i, arg := range args {
		if n, ok := arg.(*ast.NamedArg); ok && strings.EqualFold(n.Name, tableFunctions[name]) {
			table, named = s.u.literal(n.Value)
		} else if !ok && i == 0 {
			table, named = s.u.literal(arg)
		}
	}
	result, err := parser.Parse("TABLE " + table)
	if !named || err != nil || len(result.Names) != 1 {
		s.u.fail(fmt.Errorf("the table that %s reads is not in the text of the query", name))
		return &relation{}
	}
	resource := s.u.resourceOf(result.Names[0].Parts, s.u.in)
	columns, err := s.u.columnsOf(resource)
	if err != nil {
		s.u.fail(err)
		return &relation{}
	}
	added := []string{"_change_type", "_commit_version", "_commit_timestamp"}
	if name == "vector_search" {
		added = []string{"search_score"}
	}
	return &relation{columns: append((&relation{columns}).shown(), computed(sources, "", added...).columns...)}
}

// generatedBy returns the columns of a generator.
func (s *scope) generatedBy(name string, args []ast.Expr, sources analysis.ColumnSet) *relation {
	var input *dataType
	if len(args) > 0 {
		input = s.typeOf(args[0])
	}
	name = strings.TrimSuffix(strings.ToLower(name), "_outer")
	v := value{sources: sources}
	switch name {
	case "variant_explode":
		return computed(sources, "", "pos", "key", "value")
	case "explode", "posexplode":
		out := &relation{}
		if name == "posexplode" {
			out.columns = append(out.columns, column{name: "pos", value: v})
		}
		if input != nil && input.kind == "MAP" && len(input.args) == 2 {
			return &relation{columns: append(out.columns,
				column{name: "key", value: value{sources: sources, typ: input.args[0]}},
				column{name: "value", value: value{sources: sources, typ: input.args[1]}})}
		}
		if input == nil {
			// It has one column more for a MAP.
			return &relation{columns: append(out.columns, column{name: "*", open: true, value: v})}
		}
		v.typ = input.element("")
		return &relation{columns: append(out.columns, column{name: "col", value: v})}
	case "inline":
		return &relation{columns: fieldsOf(value{sources: sources, typ: input.element("")})}
	case "json_tuple":
		out := &relation{}
		for i := range max(len(args)-1, 0) {
			out.columns = append(out.columns, column{name: "c" + strconv.Itoa(i), value: v})
		}
		return out
	default: // stack: so many rows, and their values
		rows, err := 0, error(nil)
		if len(args) > 0 {
			rows, err = strconv.Atoi(s.u.textAt(args[0]))
		}
		if err != nil || rows < 1 {
			return &relation{columns: []column{{name: "*", open: true, value: v}}}
		}
		out := &relation{}
		for i := 0; i*rows < len(args)-1; i++ {
			out.columns = append(out.columns, column{name: "col" + strconv.Itoa(i), value: v})
		}
		return out
	}
}

// tracedFunction is a function of a schema.
type tracedFunction struct {
	name       []string
	parameters []typedName
	// columns are what its body returns: those of its rows, or its value. A
	// parameter stands in for the argument it takes.
	columns []column
	// conditions are the columns that decide which rows it returns.
	conditions analysis.ColumnSet
	err        error
}

// functionOf returns the function that parts name, or nil when the schema has
// none.
func (r *relations) functionOf(parts []string, in namespace) *tracedFunction {
	resource := r.resourceOf(parts, in)
	traced, ok := r.functions[resource]
	if ok {
		return traced
	}
	stored := r.lookup(resource.Database).Schema(resource.Schema).Function(resource.Table)
	if stored == nil {
		r.functions[resource] = nil
		return nil
	}
	// It has no lineage in its own body, which cannot call it.
	r.functions[resource] = &tracedFunction{err: errors.New("it calls itself")}
	traced = r.traceFunction(resource, stored.GetDefinition())
	if traced.err != nil {
		traced.err = &analysis.FunctionNotSupportedError{Err: traced.err, Function: resource.String(), Definition: stored.GetDefinition()}
	}
	r.functions[resource] = traced
	return traced
}

// traceFunction reads the CREATE FUNCTION that a sync stores of a function
// (databricks/driver's functionDefinition). A function in Python reads its
// arguments alone.
func (r *relations) traceFunction(resource analysis.ColumnResource, definition string) *tracedFunction {
	f := &tracedFunction{name: []string{resource.Database, resource.Schema, resource.Table}, conditions: analysis.ColumnSet{}}
	tokens, err := parser.Tokenize(definition)
	open := slices.IndexFunc(tokens, func(t parser.Token) bool { return t.Kind == parser.TokLParen })
	if err != nil || open < 0 {
		f.err = errors.New("its definition is not known")
		return f
	}
	is := func(tokens []parser.Token, i int, word string) bool {
		return i < len(tokens) && strings.EqualFold(tokens[i].Text, word)
	}
	parameters, rest := readParameters(tokens[open:])
	f.parameters = parameters
	all := analysis.ColumnSet{}
	names := make([]column, len(parameters))
	for i, p := range parameters {
		standIn := analysis.ColumnSet{{Server: parameterServer, Column: strconv.Itoa(i)}: true}
		addTo(all, standIn)
		names[i] = column{name: p.name, qualifier: []string{resource.Table}, value: value{sources: standIn, typ: p.typ}}
	}
	var returned []typedName
	if is(rest, 0, "RETURNS") && is(rest, 1, "TABLE") && is(rest, 2, "(") {
		returned, rest = readParameters(rest[2:])
	} else if is(rest, 0, "RETURNS") && len(rest) > 1 {
		returned = []typedName{{name: resource.Table, typ: readType(definition[rest[1].Start:])}}
	}
	depth := 0
	for i, token := range rest {
		switch {
		case token.Kind == parser.TokLParen:
			depth++
		case token.Kind == parser.TokRParen:
			depth--
		case depth == 0 && is(rest, i, "LANGUAGE") && is(rest, i+1, "PYTHON"):
			for _, c := range returned {
				f.columns = append(f.columns, column{name: c.name, qualifier: []string{resource.Table}, value: value{sources: all, typ: c.typ}})
			}
			return f
		case depth == 0 && is(rest, i, "RETURN"):
			f.err = f.traceBody(r, definition[token.End:], namespace{catalog: resource.Database, schema: resource.Schema}, names, returned)
			return f
		default:
		}
	}
	f.err = errors.New("its definition is not known")
	return f
}

// traceBody reads the body of a function: a query, or an expression.
func (f *tracedFunction) traceBody(r *relations, body string, in namespace, names []column, returned []typedName) error {
	result, err := parser.Parse(body)
	if err != nil {
		body = "SELECT " + body
		result, err = parser.Parse(body)
	}
	if err != nil {
		return err
	}
	statement, ok := result.Statements[0].(*parser.ParsedStmt)
	if len(result.Statements) != 1 || !ok || statement.Query == nil {
		return errors.New("its body is no query")
	}
	u := r.unit(body, in)
	out := u.query(statement.Query, place{outer: &scope{u: u, names: names}})
	u.settle(out)
	if u.err != nil {
		return u.err
	}
	f.columns, f.conditions = out.shown(), u.conditions
	if len(returned) > 0 && len(returned) != len(f.columns) {
		return fmt.Errorf("it returns %d columns and its body %d", len(returned), len(f.columns))
	}
	for i := range returned {
		f.columns[i].name, f.columns[i].typ = returned[i].name, returned[i].typ
	}
	for i := range f.columns {
		f.columns[i].qualifier = f.name[2:]
	}
	return nil
}

// called returns the rows of a call of a schema's table function.
func (s *scope) called(parts []string, args []ast.Expr) *relation {
	if len(parts) == 0 {
		s.u.fail(&analysis.FunctionNotSupportedError{Err: errComputedName, Function: "IDENTIFIER"})
		return &relation{}
	}
	f := s.u.functionOf(parts, s.u.in)
	if f == nil {
		f = &tracedFunction{err: &analysis.FunctionNotSupportedError{Err: errUnknownDefinition, Function: strings.Join(parts, ".")}}
	}
	if f.err != nil {
		s.u.fail(f.err)
		return &relation{}
	}
	given := s.bind(f, args)
	out := &relation{columns: slices.Clone(f.columns)}
	for i := range out.columns {
		c := &out.columns[i]
		c.sources = replaced(c.sources, given)
	}
	return out
}

// bind returns what the arguments of a call read, by the parameters that they
// are given for. What the body compares with one decides something as a condition
// of the statement does.
func (s *scope) bind(f *tracedFunction, args []ast.Expr) map[analysis.ColumnResource]analysis.ColumnSet {
	given := map[analysis.ColumnResource]analysis.ColumnSet{}
	parameter := func(i int) analysis.ColumnResource {
		return analysis.ColumnResource{Server: parameterServer, Column: strconv.Itoa(i)}
	}
	for i := range f.parameters {
		given[parameter(i)] = analysis.ColumnSet{}
	}
	for i, arg := range args {
		if named, ok := arg.(*ast.NamedArg); ok {
			i = slices.IndexFunc(f.parameters, func(p typedName) bool { return strings.EqualFold(p.name, named.Name) })
		}
		if into, ok := given[parameter(i)]; ok {
			s.collect(arg, into)
		}
	}
	for p, sources := range given {
		if f.conditions[p] {
			addTo(s.u.conditions, sources)
		}
	}
	return given
}
