package analysis

import (
	"strings"

	"github.com/bytebase/omni/trino/parser"
)

// predicateRefs returns the columns that decide which rows q returns: those
// read by WHERE, JOIN ON and USING, HAVING, aggregate FILTER, NEAREST, UNNEST
// and table-function arguments, the conditions of every nested query, the
// outputs of a subquery a condition compares, and the outputs of INTERSECT
// and EXCEPT branches. The engine evaluates them on unmasked values, so they
// decide which rows come back even when their values are masked.
//
// A reference resolves in the select block that reads it, or, when no
// relation there has the column, in the enclosing blocks. A column read
// through a derived table or CTE resolves to the columns beneath it. Where a
// relation's columns are unknown the written reference is kept, and the
// caller matches it by name, which over-includes rather than misses a column.
func predicateRefs(q *parser.Query, vs *viewState) []ColumnRef {
	p := &predicateWalk{out: refSet{refs: []ColumnRef{}, seen: make(map[ColumnRef]bool)}}
	p.query(q, &cteDefs{views: vs, defined: make(map[string]int), memo: make(map[*parser.Query][]outCol)})
	return p.out.refs
}

type predicateWalk struct {
	scopes []*rscope // the enclosing select blocks, innermost last
	out    refSet
}

func (p *predicateWalk) query(q *parser.Query, parent *cteDefs) {
	if q == nil {
		return
	}
	// An inline function's body runs outside the query's scopes.
	scopes := p.scopes
	p.scopes = nil
	for _, fn := range q.Functions {
		routineExprs(fn.Body, func(e parser.Expr) { p.condition(e, parent) })
	}
	p.scopes = scopes
	cte := buildCTEDefs(q, parent)
	if q.With != nil {
		for _, c := range q.With.CTEs {
			p.query(c.Query, cte)
		}
	}
	p.node(q.Body, cte)
	for _, item := range q.OrderBy {
		p.nested(item.Expr, cte)
	}
}

func (p *predicateWalk) node(node parser.QueryNode, cte *cteDefs) {
	switch n := node.(type) {
	case *parser.QuerySpec:
		if n == nil {
			return
		}
		p.scopes = append(p.scopes, newRScope(n.From, cte))
		for _, rel := range n.From {
			p.relation(rel, cte)
		}
		p.condition(n.Where, cte)
		if n.GroupBy != nil {
			for _, el := range n.GroupBy.Elements {
				for _, e := range el.Exprs {
					p.nested(e, cte)
				}
				for _, set := range el.Sets {
					for _, e := range set {
						p.nested(e, cte)
					}
				}
			}
		}
		p.condition(n.Having, cte)
		for _, item := range n.Items {
			p.nested(item.Expr, cte)
		}
		p.scopes = p.scopes[:len(p.scopes)-1]
	case *parser.SetOperation:
		if n == nil {
			return
		}
		// INTERSECT and EXCEPT keep a row by whether the other branch has it,
		// so their branches' output columns decide which rows come back.
		if op := strings.ToUpper(n.Op); op == "INTERSECT" || op == "EXCEPT" {
			for _, branch := range []parser.QueryNode{n.Left, n.Right} {
				p.addCols(resolveNodeCols(branch, cte))
			}
		}
		p.node(n.Left, cte)
		p.node(n.Right, cte)
	case *parser.ParenQuery:
		if n != nil {
			p.query(n.Inner, cte)
		}
	case *parser.ValuesQuery:
		if n != nil {
			for _, row := range n.Rows {
				p.nested(row, cte)
			}
		}
	}
}

func (p *predicateWalk) relation(rel parser.Relation, cte *cteDefs) {
	switch n := rel.(type) {
	case *parser.AliasedRelation:
		p.relation(n.Inner, cte)
	case *parser.ParenRelation:
		p.relation(n.Inner, cte)
	case *parser.Join:
		p.relation(n.Left, cte)
		p.relation(n.Right, cte)
		p.condition(n.On, cte)
		for _, id := range n.Using {
			if name := identName(id); name != "" {
				p.resolve(ColumnRef{Column: name})
			}
		}
	case *parser.SubqueryRelation:
		p.query(n.Query, cte)
	case *parser.LateralRelation:
		p.query(n.Query, cte)
	case *parser.UnnestRelation:
		// UNNEST returns a row for each element of its arguments.
		for _, e := range n.Exprs {
			p.condition(e, cte)
		}
	case *parser.TableFunctionRelation:
		if n.Call == nil {
			return
		}
		for _, arg := range n.Call.Args {
			switch arg.Kind {
			case parser.TFArgExpr:
				p.condition(arg.Expr, cte)
			case parser.TFArgTable:
				if arg.Table != nil {
					p.query(arg.Table.Query, cte)
				}
			}
		}
	case *parser.JSONTableRelation:
		p.walker(cte).walkJSONPath(n.Path)
	case *parser.NearestRelation:
		p.relation(n.From, cte)
		p.condition(n.Where, cte)
		p.condition(n.Match, cte)
	}
}

// condition collects every column expr reads, the outputs of the subqueries
// it compares, and the conditions nested in it.
func (p *predicateWalk) condition(expr parser.Expr, cte *cteDefs) {
	if expr != nil {
		p.walker(cte).walk(expr)
	}
}

func (p *predicateWalk) walker(cte *cteDefs) exprWalk {
	return exprWalk{
		onColumn: p.resolve,
		onNestedQuery: func(sub *parser.SubqueryExpr, compared bool) {
			for _, q := range subqueryQueries(sub) {
				if compared {
					p.addCols(resolveQueryCols(q, cte))
				}
				p.query(q, cte)
			}
		},
	}
}

// nested collects the conditions nested in expr, an expression whose own
// columns decide no rows: those of its subqueries and aggregate FILTERs.
func (p *predicateWalk) nested(expr parser.Expr, cte *cteDefs) {
	if expr == nil {
		return
	}
	exprWalk{
		onNestedQuery: func(sub *parser.SubqueryExpr, _ bool) {
			for _, q := range subqueryQueries(sub) {
				p.query(q, cte)
			}
		},
		onFilter: func(filter parser.Expr) { p.condition(filter, cte) },
	}.walk(expr)
}

// resolve collects the columns ref reads, resolved in the innermost select
// block with a relation that has the column.
func (p *predicateWalk) resolve(ref ColumnRef) {
	for i := len(p.scopes) - 1; i >= 0; i-- {
		s := p.scopes[i]
		if s.binds(ref) {
			out := s.recoverRef(ref)
			if s.cte.viewState().resolving() && s.known() && allQualified(out[1:]) {
				// The columns beneath the relation are its whole lineage; a
				// column with none, such as a literal, reads nothing.
				out = out[1:]
			}
			for _, r := range out {
				p.out.add(r)
			}
			return
		}
		if !s.known() {
			// The column may belong to a relation here whose columns are
			// unknown.
			break
		}
	}
	p.out.add(ref)
}

func (p *predicateWalk) addCols(cols []outCol) {
	for _, c := range cols {
		for _, ref := range c.sources {
			p.out.add(ref)
		}
	}
}

// binds reports whether a relation in s has the column ref names.
func (s *rscope) binds(ref ColumnRef) bool {
	for _, rb := range s.rels {
		if ref.Table != "" && !strings.EqualFold(rb.name, ref.Table) {
			continue
		}
		if _, ok := lookupOutCol(rb.cols, ref.Column); ok {
			return true
		}
	}
	return false
}

// subqueryQueries returns the queries of a subquery placeholder: the tree the
// strict parse built in place, or else its raw text parsed again.
func subqueryQueries(sub *parser.SubqueryExpr) []*parser.Query {
	if sub == nil {
		return nil
	}
	if sub.Query != nil {
		return []*parser.Query{sub.Query}
	}
	file, err := parser.Parse(sub.RawText)
	if err != nil || file == nil {
		return nil
	}
	var queries []*parser.Query
	for _, stmt := range file.Stmts {
		if qs, ok := stmt.(*parser.QueryStmt); ok {
			queries = append(queries, qs.Query)
		}
	}
	return queries
}
