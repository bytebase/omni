package analysis

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/ast"
	"github.com/bytebase/omni/databricks/parser"
)

var _ analysis.QuerySpanResolver = Engine

// QuerySpans resolves every statement in the default catalog and schema, as
// Accesses does, and names the same tables.
//
// A query whose lineage cannot be told still has a span, which says why: a table
// or a column that is not synced is its NotFoundError, a function whose body is
// not known its FunctionNotSupportedError, and a view whose definition cannot be
// read its LookupError. A statement that is no query has no Results.
func (engine) QuerySpans(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	r := newRelations(ctx, request.Catalog)
	return eachStatement(r, request, statements, func(text string, in namespace) (*analysis.ResolvedSpan, error) {
		access, query, err := r.access(text, in)
		if err != nil {
			return nil, err
		}
		span := &analysis.ResolvedSpan{
			Type:              access.Type,
			ExplainAnalyze:    access.ExplainAnalyze,
			SourceColumns:     access.Tables,
			TablesBehindViews: access.TablesBehindViews,
			Results:           []analysis.QuerySpanResult{},
			PredicateColumns:  analysis.ColumnSet{},
		}
		if query.tree == nil {
			return span, nil
		}
		u := r.unit(query.text, in)
		out := u.query(query.tree, place{})
		u.settle(out)
		span.PredicateColumns = u.conditions
		if u.err != nil {
			setFailure(span, u.err)
			return span, nil
		}
		for _, c := range out.columns {
			if !c.hidden {
				span.Results = append(span.Results, analysis.QuerySpanResult{
					Name: c.name, SourceColumns: maps.Clone(c.sources), IsPlainField: c.plain, SelectAsterisk: c.open,
				})
			}
		}
		return span, nil
	})
}

func setFailure(span *analysis.ResolvedSpan, err error) {
	if notFound, ok := errors.AsType[*analysis.ResourceNotFoundError](err); ok {
		span.NotFoundError = notFound
	} else if unresolved, ok := errors.AsType[*analysis.UnresolvedColumnsError](err); ok {
		span.UnresolvedColumnsError = unresolved
	} else if function, ok := errors.AsType[*analysis.FunctionNotSupportedError](err); ok {
		span.FunctionNotSupportedError = function
	} else {
		span.LookupError = err
	}
}

// value is what an expression is made of.
type value struct {
	// sources are the columns it reads. The set is shared, and not changed.
	sources analysis.ColumnSet
	// plain says that it is one column, as stored.
	plain bool
	typ   *dataType
}

// column is a column of a relation.
type column struct {
	value
	name string
	// qualifier is the catalog, schema and table it can be named by, or an
	// alias, in lower case.
	qualifier []string
	// hidden leaves the column out of *: a table's _metadata, or a column that
	// USING merged with another, which qualified then says needs its table's
	// name.
	hidden, qualified bool
	// open stands for columns whose names are not known, such as those of a
	// file. Any name may be one of them.
	open bool
}

// relation is what a query or an item of a FROM clause returns.
type relation struct{ columns []column }

// unit resolves one text: a statement, or the definition of a view or function.
type unit struct {
	*relations
	text string
	in   namespace
	// conditions are the columns that decide which rows there are.
	conditions analysis.ColumnSet
	// standIns holds what each column of a recursive CTE reads, whose name is
	// used before that is known.
	standIns   map[analysis.ColumnResource]analysis.ColumnSet
	recursions int
	// subqueries are those resolved, for their columns' types.
	subqueries map[*ast.Subquery]*relation
	// reading is the query in an expression that is being resolved, and
	// outerNames what each names from outside, which its value is named by.
	reading    *ast.Subquery
	outerNames map[*ast.Subquery][]string
	// err is the first failure.
	err error
}

func (r *relations) unit(text string, in namespace) *unit {
	return &unit{
		relations: r, text: text, in: in, conditions: analysis.ColumnSet{},
		standIns: map[analysis.ColumnResource]analysis.ColumnSet{}, subqueries: map[*ast.Subquery]*relation{}, outerNames: map[*ast.Subquery][]string{},
	}
}

func (u *unit) fail(err error) {
	if u.err == nil {
		u.err = err
	}
}

// settle puts what the stand-ins stand for in their place, in out and in the
// conditions.
func (u *unit) settle(out *relation) {
	if len(u.standIns) == 0 {
		return
	}
	for i := range out.columns {
		out.columns[i].sources = replaced(out.columns[i].sources, u.standIns)
	}
	u.conditions = replaced(u.conditions, u.standIns)
}

// replaced returns set with each column that standIns has replaced by what it
// stands for, which can hold others.
func replaced(set analysis.ColumnSet, standIns map[analysis.ColumnResource]analysis.ColumnSet) analysis.ColumnSet {
	out, seen := analysis.ColumnSet{}, analysis.ColumnSet{}
	var add func(analysis.ColumnSet)
	add = func(set analysis.ColumnSet) {
		for c := range set {
			switch standsFor, ok := standIns[c]; {
			case !ok:
				out[c] = true
			case !seen[c]:
				seen[c] = true
				add(standsFor)
			default:
			}
		}
	}
	add(set)
	return out
}

// place is where a query or a relation stands.
type place struct {
	// ctes are the CTEs it sees, the nearest first.
	ctes *cte
	// outer is the scope around it, whose columns it can name.
	outer *scope
}

// scope is where a name in an expression is looked up.
type scope struct {
	u *unit
	place
	// names are the parameters of a lambda or a function.
	names []column
	from  *relation
	// output holds the columns of the select list, for the clauses that see
	// them, which HAVING and QUALIFY look at first. An argument of a function
	// there may mean either.
	output   *relation
	argument bool
	// aliases are the names given in the select list so far, which the items
	// after them can use.
	aliases []column
	// generators are the generators of the select list, whose columns every item
	// of it can use.
	generators []*generatorItem
	windows    []*ast.NamedWindow
	// lenient ignores a name that is not found, in a clause that decides
	// neither the rows nor their values.
	lenient bool
}

// inside returns the place of a query in the scope: it sees no alias of the
// select list it is in.
func (s *scope) inside() place {
	outer := *s
	outer.aliases, outer.generators = nil, nil
	return place{ctes: s.ctes, outer: &outer}
}

// found is what a name stands for.
type found struct {
	value
	// fields are how many of the last parts of the name name fields.
	fields int
	// qualifier is that of the column, for a name that is only a column.
	qualifier []string
	alias     bool // an item before it in the select list
	outer     bool // a column of a query around this one
}

// keywordFunctions are called without parentheses, by a name that is no column,
// and grouping__id is the grouping set of a row. Each has the name of its result.
var keywordFunctions = map[string]string{
	"current_date": "current_date()", "current_time": "current_time(6)", "current_timestamp": "current_timestamp()",
	"current_path": "current_path()", "current_user": "current_user()", "grouping__id": "grouping__id",
	"localtime": "current_time(6)", "session_user": "current_user()", "user": "current_user()",
}

// lookup finds the column, the field of one, or the parameter that parts name.
//
// https://docs.databricks.com/aws/en/sql/language-manual/sql-ref-name-resolution
func (s *scope) lookup(parts []string) (found, bool) {
	if len(parts) == 0 {
		return found{}, false
	}
	for at := s; at != nil; at = at.outer {
		var sources []*relation
		switch {
		case at.output == nil:
			sources = []*relation{at.from}
		default:
			sources = []*relation{at.output, at.from}
		}
		if len(at.names) > 0 {
			sources = append([]*relation{{at.names}}, sources...)
		}
		var hits []found
		for _, source := range sources {
			if hit, ok := source.find(parts); ok {
				hits = append(hits, hit)
				if !at.argument {
					break
				}
			}
		}
		if len(hits) == 0 && at.names == nil && isLambda(s, at) && len(parts) == 1 && keywordFunctions[strings.ToLower(parts[0])] != "" {
			return found{}, true
		}
		if len(hits) == 0 && len(at.aliases) > 0 {
			if hit, ok := (&relation{at.aliases}).find(parts); ok {
				hit.alias, hit.qualifier = true, nil
				hits = append(hits, hit)
			}
		}
		if len(hits) == 0 {
			for _, g := range at.generators {
				if !g.mayHave(parts[0]) {
					continue
				}
				if hit, ok := (&relation{at.resolve(g)}).find(parts); ok {
					hits = append(hits, hit)
					break
				}
			}
		}
		if len(hits) > 0 {
			hit := hits[0]
			for _, other := range hits[1:] {
				hit.sources, hit.plain = union(hit.sources, other.sources), false
			}
			hit.outer = !isLambda(s, at)
			if name := parts[len(parts)-1]; hit.outer && !slices.Contains(s.u.outerNames[s.u.reading], name) {
				s.u.outerNames[s.u.reading] = append(s.u.outerNames[s.u.reading], name)
			}
			return hit, true
		}
	}
	return found{}, false
}

// isLambda reports whether at is s, or only lambdas are between them.
func isLambda(s, at *scope) bool {
	for ; s != at; s = s.outer {
		if s.from != nil || s.names == nil {
			return false
		}
	}
	return true
}

// find returns what parts name in a relation: a column by as much of its table's
// name as can be, and then its fields. More columns of the name, which the
// workspace refuses, are all of them.
func (r *relation) find(parts []string) (found, bool) {
	if r == nil {
		return found{}, false
	}
	at, fields := r.match(parts)
	if len(at) == 0 {
		return found{}, false
	}
	c := r.columns[at[0]]
	out := found{value: c.value, fields: fields, qualifier: c.qualifier}
	for _, i := range at[1:] {
		out.sources, out.plain = union(out.sources, r.columns[i].sources), false
	}
	if fields > 0 {
		out.typ, _ = out.typ.at(parts[len(parts)-fields:])
		out.plain, out.qualifier = false, nil
	}
	return out, true
}

// match returns the columns that parts name, and how many of the parts are
// fields of theirs. A column that * shows comes before a hidden one, and one
// that is known before what an open relation may have.
func (r *relation) match(parts []string) (at []int, fields int) {
	for pass := range 3 {
		for q := min(3, len(parts)-1); q >= 0; q-- {
			name, qualifier := parts[q], parts[:q]
			for i := range r.columns {
				c := &r.columns[i]
				switch pass {
				case 0:
					if c.hidden || c.open {
						continue
					}
				case 1:
					if !c.hidden || c.qualified && q == 0 {
						continue
					}
				default:
					if !c.open {
						continue
					}
				}
				if !c.open && !strings.EqualFold(c.name, name) || !c.of(qualifier) {
					continue
				}
				if _, ok := c.typ.at(parts[q+1:]); ok {
					at = append(at, i)
				}
			}
			if len(at) > 0 {
				return at, len(parts) - q - 1
			}
		}
	}
	return nil, 0
}

// of reports whether the column can be named with qualifier before it.
func (c *column) of(qualifier []string) bool {
	skipped := len(c.qualifier) - len(qualifier)
	if skipped < 0 {
		return false
	}
	for i, part := range qualifier {
		if !strings.EqualFold(c.qualifier[skipped+i], part) {
			return false
		}
	}
	return true
}

func union(sets ...analysis.ColumnSet) analysis.ColumnSet {
	var first analysis.ColumnSet
	copied := false
	for _, set := range sets {
		if len(first) == 0 {
			first, copied = set, false
			continue
		}
		for c := range set {
			if first[c] {
				continue
			}
			if !copied {
				first, copied = maps.Clone(first), true
			}
			first[c] = true
		}
	}
	return first
}

// named returns the columns of r under the name of a relation, and with names of
// their own where it gives those.
func (r *relation) named(alias *ast.TableAlias) *relation {
	if alias == nil {
		return r
	}
	out := &relation{columns: make([]column, 0, len(r.columns))}
	named := 0
	for i, c := range r.columns {
		if alias.Name != "" {
			if c.qualified {
				continue
			}
			c.qualifier = []string{alias.Name}
		}
		if !c.hidden && named < len(alias.Columns) {
			c.name = alias.Columns[named]
			named++
			if c.open {
				// How many columns it stands for is not known, so the names from
				// here may be those of the columns after it too. Its own stay
				// behind them.
				if after := (&relation{r.columns[i+1:]}).shown(); len(after) > 0 {
					c.value = value{sources: union(c.sources, sourcesOf(after))}
				}
				out.columns = append(out.columns, column{value: c.value, name: c.name, qualifier: c.qualifier})
				for _, name := range alias.Columns[named:] {
					out.columns = append(out.columns, column{value: c.value, name: name, qualifier: c.qualifier})
				}
				return out
			}
		}
		out.columns = append(out.columns, c)
	}
	return out
}

// shown returns the columns that * stands for.
func (r *relation) shown() []column {
	out := make([]column, 0, len(r.columns))
	for _, c := range r.columns {
		if !c.hidden {
			out = append(out, c)
		}
	}
	return out
}

// textAt returns what a node says in its text.
func (u *unit) textAt(node ast.Node) string {
	loc := node.GetLoc()
	if loc.Start < 0 || loc.End > len(u.text) || loc.Start >= loc.End {
		return ""
	}
	return u.text[loc.Start:loc.End]
}

// literal returns the string an expression is, when it is only that.
func (u *unit) literal(e ast.Expr) (string, bool) {
	if named, ok := e.(*ast.NamedExpr); ok && named.Alias == "" {
		e = named.Expr
	}
	if _, ok := e.(*ast.Literal); !ok {
		return "", false
	}
	tokens, err := parser.Tokenize(u.textAt(e))
	if err != nil {
		return "", false
	}
	var b strings.Builder
	n := 0
	for _, token := range tokens {
		switch token.Kind {
		case parser.TokString, parser.TokDoubleQuoted:
			b.WriteString(parser.StringValue(token.Text))
			n++
		case parser.TokEOF:
		default:
			return "", false
		}
	}
	return b.String(), n > 0
}

func (u *unit) columnNotFound(parts []string) error {
	name := strings.Join(parts, ".")
	return &analysis.ResourceNotFoundError{Err: fmt.Errorf("no relation of the query has the column %s", name), Column: &name}
}
