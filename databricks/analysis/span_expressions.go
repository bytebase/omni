package analysis

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/ast"
)

// collect adds the columns that decide the value of an expression to into: those
// it names, those a window divides and orders by, and what a query in it
// returns. EXISTS returns no value of its query. The conditions of such a query
// are the statement's.
func (s *scope) collect(e ast.Expr, into analysis.ColumnSet) {
	switch n := e.(type) {
	case nil, *ast.Literal, *ast.Keyword:
	case *ast.ColumnRef:
		if hit, ok := s.lookup(n.Parts); ok {
			addTo(into, hit.sources)
		} else if !s.lenient {
			s.u.fail(s.u.columnNotFound(n.Parts))
		}
	case *ast.Star:
		for _, c := range s.star(n) {
			addTo(into, c.sources)
		}
	case *ast.Operation:
		if n.Op == "EXISTS" {
			s.subquery(n.Args[0])
			return
		}
		s.collectAll(n.Args, into)
	case *ast.Cast:
		s.collect(n.Expr, into)
	case *ast.Case:
		s.collect(n.Operand, into)
		for _, when := range n.Whens {
			s.collect(when.Cond, into)
			s.collect(when.Result, into)
		}
		s.collect(n.Else, into)
	case *ast.Call:
		s.call(n, into)
	case *ast.NamedArg:
		s.collect(n.Value, into)
	case *ast.Lambda:
		// Its parameters are parts of the arguments beside it.
		s.inLambda(n).collect(n.Body, into)
	case *ast.Row:
		s.collectAll(n.Items, into)
	case *ast.NamedExpr:
		s.collect(n.Expr, into)
	case *ast.Field:
		s.collect(n.Expr, into)
		s.collect(n.Index, into)
	case *ast.Path:
		s.collect(n.Expr, into)
	case *ast.Subquery:
		for _, c := range s.subquery(n).shown() {
			addTo(into, c.sources)
		}
	case *ast.TableArg:
		for _, c := range s.u.from(n.Input, nil, s.inside()).shown() {
			addTo(into, c.sources)
		}
	case *ast.GroupingSet:
		s.collectAll(n.Sets, into)
	default:
	}
}

// inLambda returns the scope of a lambda's body, whose parameters are of types,
// as far as those are known.
func (s *scope) inLambda(n *ast.Lambda, types ...*dataType) *scope {
	inner := &scope{u: s.u, place: place{ctes: s.ctes, outer: s}, lenient: s.lenient, names: []column{}}
	for i, name := range n.Params {
		c := column{name: name}
		if i < len(types) {
			c.typ = types[i]
		}
		inner.names = append(inner.names, c)
	}
	return inner
}

func (s *scope) collectAll(exprs []ast.Expr, into analysis.ColumnSet) {
	for _, e := range exprs {
		s.collect(e, into)
	}
}

func (s *scope) subquery(e ast.Expr) *relation {
	n, ok := e.(*ast.Subquery)
	if !ok {
		return &relation{}
	}
	if out := s.u.subqueries[n]; out != nil {
		return out
	}
	around := s.u.reading
	s.u.reading = n
	out := s.u.query(n.Query, s.inside())
	s.u.reading = around
	s.u.subqueries[n] = out
	return out
}

// call collects what a call of a function reads: its arguments, its window, and
// what the body of a function of a schema does.
func (s *scope) call(n *ast.Call, into analysis.ColumnSet) {
	args := s
	if s.output != nil && !s.argument {
		inner := *s
		inner.argument = true
		args = &inner
	}
	name, builtin := isBuiltin(n.Name)
	if builtin && (name == "grouping" || name == "grouping_id") {
		return // it says which columns the row is grouped by
	}
	var f *tracedFunction
	if !builtin && n.Name != nil {
		f = s.u.functionOf(n.Name, s.u.in)
	}
	if f != nil && f.err == nil {
		for _, sources := range args.bind(f, n.Args) {
			addTo(into, sources)
		}
	} else {
		for _, arg := range n.Args {
			if _, ok := arg.(*ast.Star); ok && builtin && name == "count" && !n.Distinct {
				continue // it counts rows
			}
			args.collect(arg, into)
		}
	}
	for _, item := range n.WithinGroup {
		args.collect(item.Expr, into)
	}
	args.collect(n.Filter, into)
	args.window(n.Over, into, 0)

	if n.Name == nil {
		args.collect(n.Computed, into)
		s.u.fail(&analysis.FunctionNotSupportedError{Function: s.u.textAt(n), Err: errComputedName})
		return
	}
	switch {
	case f == nil && !builtin:
		s.u.fail(&analysis.FunctionNotSupportedError{Function: strings.Join(n.Name, "."), Err: errUnknownDefinition})
	case f == nil:
	case f.err != nil:
		s.u.fail(f.err)
	default:
		for _, c := range f.columns {
			for source := range c.sources {
				if source.Server != parameterServer {
					into[source] = true
				}
			}
		}
	}
}

// window collects what divides and orders the rows of a window.
func (s *scope) window(w *ast.WindowSpec, into analysis.ColumnSet, depth int) {
	if w == nil {
		return
	}
	s.collectAll(w.PartitionBy, into)
	for _, item := range w.OrderBy {
		s.collect(item.Expr, into)
	}
	if w.Ref == "" || depth > len(s.windows) {
		return
	}
	at := slices.IndexFunc(s.windows, func(named *ast.NamedWindow) bool { return strings.EqualFold(named.Name, w.Ref) })
	if at >= 0 {
		s.window(s.windows[at].Spec, into, depth+1)
	}
}

// typeOf returns the type of an expression, where a name can lead into a value
// of it or a generator takes it apart, and nil for others.
func (s *scope) typeOf(e ast.Expr) *dataType {
	switch n := e.(type) {
	case *ast.ColumnRef:
		hit, _ := s.lookup(n.Parts)
		return hit.typ
	case *ast.NamedExpr:
		return s.typeOf(n.Expr)
	case *ast.NamedArg:
		return s.typeOf(n.Value)
	case *ast.Cast:
		return readType(n.Type)
	case *ast.Field:
		inner := s.typeOf(n.Expr)
		if n.Index == nil {
			field, _ := inner.at([]string{n.Name})
			return field
		}
		name, _ := s.u.literal(n.Index)
		return inner.element(name)
	case *ast.Row:
		return s.structOf(n.Items)
	case *ast.Subquery:
		if out := s.u.subqueries[n]; out != nil {
			if columns := out.shown(); len(columns) > 0 {
				return columns[0].typ
			}
		}
	case *ast.Case:
		for _, when := range n.Whens {
			if t := s.typeOf(when.Result); t != nil {
				return t
			}
		}
		return s.typeOf(n.Else)
	case *ast.Call:
		return s.typeOfCall(n)
	default:
	}
	return nil
}

// structOf returns the type of a struct of items, each a field by its alias, its
// name or its place.
func (s *scope) structOf(items []ast.Expr) *dataType {
	t := &dataType{kind: "STRUCT"}
	for _, item := range items {
		if star, ok := item.(*ast.Star); ok {
			for _, c := range s.star(star) {
				if c.open {
					return nil
				}
				t.fields = append(t.fields, typedName{name: c.name, typ: c.typ})
			}
			continue
		}
		t.fields = append(t.fields, typedName{name: s.fieldName(item, len(t.fields)), typ: s.typeOf(item)})
	}
	return t
}

func (s *scope) typeOfCall(n *ast.Call) *dataType {
	name, builtin := isBuiltin(n.Name)
	if n.Name == nil {
		return nil
	}
	if !builtin {
		if f := s.u.functionOf(n.Name, s.u.in); f != nil && len(f.columns) == 1 {
			return f.columns[0].typ
		}
		return nil
	}
	of := func(i int) *dataType {
		if i < len(n.Args) {
			return s.typeOf(n.Args[i])
		}
		return nil
	}
	switch name {
	case "struct":
		return s.structOf(n.Args)
	case "named_struct":
		t := &dataType{kind: "STRUCT"}
		for i := 0; i+1 < len(n.Args); i += 2 {
			field, ok := s.u.literal(n.Args[i])
			if !ok {
				return nil
			}
			t.fields = append(t.fields, typedName{name: field, typ: of(i + 1)})
		}
		return t
	case "array":
		return arrayOf(of(0))
	case "map":
		return &dataType{kind: "MAP", args: []*dataType{of(0), of(1)}}
	case "window", "session_window":
		return &dataType{kind: "STRUCT", fields: []typedName{{name: "start"}, {name: "end"}}}
	case "from_json", "from_csv", "from_xml":
		if len(n.Args) > 1 {
			if schema, ok := s.u.literal(n.Args[1]); ok {
				return readSchema(schema)
			}
		}
		return nil
	case "if", "iff":
		return cmp.Or(of(1), of(2))
	case "arrays_zip":
		t := &dataType{kind: "STRUCT"}
		for i, arg := range n.Args {
			name := strconv.Itoa(i)
			if ref, ok := arg.(*ast.ColumnRef); ok && len(ref.Parts) > 0 {
				name = ref.Parts[len(ref.Parts)-1]
			}
			t.fields = append(t.fields, typedName{name: name, typ: of(i).element("")})
		}
		return arrayOf(t)
	case "map_entries":
		t := &dataType{kind: "STRUCT", fields: []typedName{{name: "key"}, {name: "value"}}}
		if m := of(0); m != nil && len(m.args) == 2 {
			t.fields[0].typ, t.fields[1].typ = m.args[0], m.args[1]
		}
		return arrayOf(t)
	case "transform":
		if len(n.Args) == 2 {
			if lambda, ok := n.Args[1].(*ast.Lambda); ok {
				return arrayOf(s.inLambda(lambda, of(0).element("")).typeOf(lambda.Body))
			}
		}
		return arrayOf(nil)
	case "split", "sequence", "map_keys", "map_values":
		return arrayOf(nil)
	case "collect_list", "collect_set", "array_agg", "array_repeat":
		return arrayOf(of(0))
	case "flatten":
		return cmp.Or(of(0).element(""), arrayOf(nil))
	case "map_from_arrays", "map_from_entries", "str_to_map", "map_zip_with", "transform_keys", "transform_values":
		return &dataType{kind: "MAP", args: []*dataType{nil, nil}}
	case "coalesce", "nvl", "ifnull", "first", "first_value", "last", "last_value", "any_value", "max", "min", "filter", "sort_array", "array_sort",
		"array_distinct", "slice", "reverse", "shuffle", "array_union", "array_except", "array_intersect", "array_remove", "array_compact",
		"array_append", "array_prepend", "array_insert",
		"map_concat", "map_filter", "explode", "lag", "lead":
		return of(0)
	case "element_at", "try_element_at":
		return of(0).element("")
	default:
		return nil
	}
}
