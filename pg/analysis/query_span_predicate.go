package analysis

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/catalog"
)

// collectPredicateColumns records the columns that decide which rows q and
// every query nested in it return: those read by WHERE, JOIN ON, HAVING, and
// aggregate FILTER conditions, LIMIT and OFFSET, and the arguments of
// set-returning functions. The database evaluates conditions on unmasked values, so these columns
// decide which rows come back even when their values are masked.
func (e *querySpanExtractor) collectPredicateColumns(q *catalog.Query) {
	e.collectPredicateColumnsInStack([]*catalog.Query{q}, make(map[*catalog.Query]bool))
}

// collectStatementPredicateColumns records the predicate columns of sel,
// analyzed as query, that reads accesses.
func (e *querySpanExtractor) collectStatementPredicateColumns(query *catalog.Query, sel *ast.SelectStmt, accesses analysis.ColumnSet) {
	e.collectPredicateColumns(query)
	// The analyzer leaves a set operation's LIMIT and OFFSET out of its tree,
	// so they are resolved by name.
	r := newPredicateNameResolver(sel, e.namedFunctionReturnsSet)
	limited := false
	ast.Inspect(sel, func(n ast.Node) bool {
		if v, ok := n.(*ast.SelectStmt); ok && v.Op != ast.SETOP_NONE {
			for _, limit := range []ast.Node{v.LimitCount, v.LimitOffset} {
				if limit != nil {
					r.addReferences(limit)
					e.analyzeFunctionsCalledIn(limit)
					limited = true
				}
			}
		}
		return true
	})
	if limited {
		e.recordPredicateNames(r, accesses)
	}
}

// collectDiscardedOutputColumns records the columns a SELECT whose rows are
// discarded reads in its output. It still evaluates the output, so those
// columns decide how long it takes. query is nil when sel failed analysis.
func (e *querySpanExtractor) collectDiscardedOutputColumns(query *catalog.Query, sel *ast.SelectStmt, accesses analysis.ColumnSet) {
	if query != nil {
		for _, set := range e.extractFuncLineage(query) {
			mergeSourceColumnSetInto(e.predicateColumns, set)
		}
		return
	}
	if sel.TargetList == nil {
		return
	}
	r := newPredicateNameResolver(sel, e.namedFunctionReturnsSet)
	r.addReferences(sel.TargetList)
	e.recordPredicateNames(r, accesses)
}

func (e *querySpanExtractor) collectPredicateColumnsInStack(queryStack []*catalog.Query, visited map[*catalog.Query]bool) {
	q := currentQuery(queryStack)
	if q == nil || visited[q] {
		return
	}
	visited[q] = true

	for _, cte := range q.CTEList {
		if cte != nil {
			e.collectPredicateColumnsInStack(appendQuery(queryStack, cte.Query), visited)
		}
	}
	e.collectConditionColumns(queryStack, q.LimitCount, visited)
	e.collectConditionColumns(queryStack, q.LimitOffset, visited)
	if q.SetOp != catalog.SetOpNone {
		// INTERSECT and EXCEPT keep a row by whether the other branch has it,
		// so their branches' output columns decide which rows come back.
		filters := q.SetOp == catalog.SetOpIntersect || q.SetOp == catalog.SetOpIntersectAll ||
			q.SetOp == catalog.SetOpExcept || q.SetOp == catalog.SetOpExceptAll
		for _, branch := range []*catalog.Query{q.LArg, q.RArg} {
			if filters && branch != nil {
				for _, te := range branch.TargetList {
					if te != nil && !te.ResJunk {
						e.walkExprWithVisited(pushQuery(queryStack, branch), te.Expr, e.predicateColumns, make(map[queryExprKey]bool))
					}
				}
			}
			e.collectPredicateColumnsInStack(pushQuery(queryStack, branch), visited)
		}
		return
	}
	for _, rte := range q.RangeTable {
		if rte == nil {
			continue
		}
		if rte.Kind == catalog.RTESubquery {
			e.collectPredicateColumnsInStack(appendQuery(queryStack, rte.Subquery), visited)
		}
		if rte.Kind == catalog.RTETableFunc && rte.TableFunc != nil {
			e.collectConditionColumns(queryStack, rte.TableFunc.DocExpr, visited)
			e.collectConditionColumns(queryStack, rte.TableFunc.RowExpr, visited)
			for _, ns := range rte.TableFunc.Namespaces {
				e.collectConditionColumns(queryStack, ns.Expr, visited)
			}
			for _, col := range rte.TableFunc.Columns {
				e.collectConditionColumns(queryStack, col.ColExpr, visited)
				e.collectConditionColumns(queryStack, col.DefaultExpr, visited)
			}
		}
		for _, row := range rte.ValuesLists {
			for _, expr := range row {
				e.collectConditionColumns(queryStack, expr, visited)
			}
		}
		for _, expr := range rte.FuncExprs {
			// A function in FROM returns the rows its arguments and the
			// conditions in its body ask for.
			call, ok := expr.(*catalog.FuncCallExpr)
			if !ok {
				e.collectConditionColumns(queryStack, expr, visited)
				continue
			}
			for _, arg := range call.Args {
				e.collectConditionColumns(queryStack, arg, visited)
			}
			for _, proc := range e.userProcsCalled(call) {
				e.analyzeFunctionBody(proc)
			}
		}
	}
	if q.JoinTree != nil {
		e.collectConditionColumns(queryStack, q.JoinTree.Quals, visited)
		for _, node := range q.JoinTree.FromList {
			e.collectJoinConditionColumns(queryStack, node, visited)
		}
	}
	e.collectConditionColumns(queryStack, q.HavingQual, visited)
	for _, te := range q.TargetList {
		if te != nil {
			e.collectNestedPredicateColumns(queryStack, te.Expr, visited)
		}
	}
}

func (e *querySpanExtractor) collectJoinConditionColumns(queryStack []*catalog.Query, node catalog.JoinNode, visited map[*catalog.Query]bool) {
	join, ok := node.(*catalog.JoinExprNode)
	if !ok || join == nil {
		return
	}
	// The analyzer turns USING and NATURAL joins into equality quals.
	e.collectConditionColumns(queryStack, join.Quals, visited)
	e.collectJoinConditionColumns(queryStack, join.Left, visited)
	e.collectJoinConditionColumns(queryStack, join.Right, visited)
}

// collectConditionColumns records every column condition reads, including the
// output columns of its subqueries, and the conditions nested in it.
func (e *querySpanExtractor) collectConditionColumns(queryStack []*catalog.Query, condition catalog.AnalyzedExpr, visited map[*catalog.Query]bool) {
	if condition == nil {
		return
	}
	e.walkExprWithVisited(queryStack, condition, e.predicateColumns, make(map[queryExprKey]bool))
	e.collectNestedPredicateColumns(queryStack, condition, visited)
}

// collectNestedPredicateColumns records the conditions nested in expr: the
// FILTER of an aggregate or window function, the arguments of a set-returning
// function, which decide how many rows it returns, the conditions of its
// subqueries, and those in the body of each user function it calls. It also
// runs for target entries that are not output, as for ORDER BY or GROUP BY,
// whose function calls lineage extraction never reaches.
func (e *querySpanExtractor) collectNestedPredicateColumns(queryStack []*catalog.Query, expr catalog.AnalyzedExpr, visited map[*catalog.Query]bool) {
	catalog.WalkAnalyzedExpr(expr, func(n catalog.AnalyzedExpr) bool {
		var inputs []catalog.AnalyzedExpr
		switch v := n.(type) {
		case *catalog.SubLinkExpr:
			if v.SubQuery != nil {
				e.collectPredicateColumnsInStack(appendQuery(queryStack, v.SubQuery), visited)
			}
		case *catalog.JsonConstructorExprQ:
			if v.Subquery != nil {
				e.collectPredicateColumnsInStack(appendQuery(queryStack, v.Subquery), visited)
			}
			if v.AggFilter != nil {
				inputs = []catalog.AnalyzedExpr{v.AggFilter}
			}
		case *catalog.AggExpr:
			inputs = []catalog.AnalyzedExpr{v.AggFilter}
		case *catalog.WindowFuncExpr:
			inputs = []catalog.AnalyzedExpr{v.AggFilter}
		case *catalog.FuncCallExpr:
			for _, proc := range e.userProcsCalled(v) {
				e.analyzeFunctionBody(proc)
			}
			if e.returnsSet(v.FuncOID) {
				inputs = v.Args
			}
		default:
		}
		for _, input := range inputs {
			if input != nil {
				e.walkExprWithVisited(queryStack, input, e.predicateColumns, make(map[queryExprKey]bool))
			}
		}
		return true
	})
}

// analyzeFunctionsCalledIn analyzes the body of every user function node calls,
// which merges the body's predicates, as walkExpr does for an analyzed call.
// Without argument types the overload is unknown, so every one of the name is
// analyzed.
func (e *querySpanExtractor) analyzeFunctionsCalledIn(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.FuncCall); ok {
			for _, proc := range e.userProcsNamed(astStrings(call.Funcname)) {
				e.analyzeFunctionBody(proc)
			}
		}
		return true
	})
}

// userProcsCalled returns the user function an analyzed call invokes. An
// opaque call, which the analyzer could not match to a function (as for a
// stand-in), may invoke any user function of its name.
func (e *querySpanExtractor) userProcsCalled(call *catalog.FuncCallExpr) []*catalog.UserProc {
	if proc := e.cat.GetUserProcByOID(call.FuncOID); proc != nil {
		return []*catalog.UserProc{proc}
	}
	if call.FuncOID == 0 {
		return e.userProcsNamed([]string{call.FuncName})
	}
	return nil
}

// userProcsNamed returns every user function, overloads included, that a
// possibly schema-qualified name may call.
func (e *querySpanExtractor) userProcsNamed(names []string) []*catalog.UserProc {
	if len(names) == 0 {
		return nil
	}
	name := names[len(names)-1]
	schemas := e.searchPath
	if len(names) > 1 {
		schemas = []string{names[len(names)-2]}
	}
	var procs []*catalog.UserProc
	for _, schema := range schemas {
		for _, row := range e.cat.QueryPgProc(schema) {
			if strings.EqualFold(row.ProName, name) {
				if proc := e.cat.GetUserProcByOID(row.OID); proc != nil {
					procs = append(procs, proc)
				}
			}
		}
	}
	return procs
}

// namedFunctionReturnsSet reports whether a function of that name is known to
// return a set.
func (e *querySpanExtractor) namedFunctionReturnsSet(name string) bool {
	for _, proc := range e.userProcsNamed([]string{name}) {
		if proc.RetSet {
			return true
		}
	}
	for _, proc := range e.cat.LookupProcByName(strings.ToLower(name)) {
		if proc.RetSet {
			return true
		}
	}
	return false
}

// returnsSet reports whether the function is known to return a set. An
// unknown function, analyzed opaquely, is not.
func (e *querySpanExtractor) returnsSet(oid uint32) bool {
	if proc := e.cat.GetUserProcByOID(oid); proc != nil {
		return proc.RetSet
	}
	if proc := e.cat.LookupProcByOID(oid); proc != nil {
		return proc.RetSet
	}
	return false
}

// collectFallbackPredicateColumns stands in for collectPredicateColumns when
// analysis fails. Without scopes it over-approximates by name, so that an
// analysis failure never lets a condition on a masked column through.
func (e *querySpanExtractor) collectFallbackPredicateColumns(stmt ast.Node, accesses analysis.ColumnSet) {
	e.analyzeFunctionsCalledIn(stmt)
	r := newPredicateNameResolver(stmt, e.namedFunctionReturnsSet)
	for _, name := range r.usingNames {
		r.addName(name)
	}
	for _, condition := range r.conditions {
		r.addReferences(condition)
	}
	// The joined columns are unknown without scopes, so a NATURAL JOIN reads
	// every column of both sides.
	for _, join := range r.naturalJoins {
		r.addJoinedRelation(join.Larg)
		r.addJoinedRelation(join.Rarg)
	}
	for _, setOperation := range r.filteringSetOperations {
		r.addSetOperationOutputs(setOperation)
	}
	e.recordPredicateNames(r, accesses)
}

func (e *querySpanExtractor) recordPredicateNames(r *predicateNameResolver, accesses analysis.ColumnSet) {
	mergeSourceColumnSetInto(e.predicateColumns, e.columnsNamed(r, accesses))
}

// columnsNamed returns the columns of accesses that r's names match.
func (e *querySpanExtractor) columnsNamed(r *predicateNameResolver, accesses analysis.ColumnSet) analysis.ColumnSet {
	columns := make(analysis.ColumnSet)
	for resource := range accesses {
		rel := e.cat.GetRelation(resource.Schema, resource.Table)
		if rel == nil {
			continue
		}
		table := strings.ToLower(resource.Table)
		for _, column := range rel.Columns {
			name := strings.ToLower(column.Name)
			if r.wholeRows[table] || r.anyTable[name] || r.ofTable[table][name] {
				columns[analysis.ColumnResource{
					Database: resource.Database,
					Schema:   resource.Schema,
					Table:    resource.Table,
					Column:   column.Name,
				}] = true
			}
		}
	}
	return columns
}

// returningLineage returns, for each column a DML statement's RETURNING list
// outputs, the columns of accesses it reads, matched by name. It returns nil
// for a statement without RETURNING.
func (e *querySpanExtractor) returningLineage(stmt ast.Node, accesses analysis.ColumnSet) []analysis.ColumnSet {
	var returning *ast.ReturningClause
	var target *ast.RangeVar
	switch v := stmt.(type) {
	case *ast.InsertStmt:
		returning, target = v.ReturningClause, v.Relation
	case *ast.UpdateStmt:
		returning, target = v.ReturningClause, v.Relation
	case *ast.DeleteStmt:
		returning, target = v.ReturningClause, v.Relation
	case *ast.MergeStmt:
		returning, target = v.ReturningClause, v.Relation
	default:
	}
	if returning == nil || returning.Exprs == nil {
		return nil
	}
	rowNames := catalog.ReturningRowNames(stmt)
	resolver := func() *predicateNameResolver {
		r := newPredicateNameResolver(stmt, e.namedFunctionReturnsSet)
		if target != nil {
			for _, name := range rowNames {
				r.addRelationName(name, strings.ToLower(target.Relname))
			}
		}
		return r
	}
	var lineage []analysis.ColumnSet
	for _, item := range returning.Exprs.Items {
		rt, ok := item.(*ast.ResTarget)
		if !ok {
			continue
		}
		if cr, ok := rt.Val.(*ast.ColumnRef); ok && isStarTarget(rt) {
			qualifier := ""
			if n := len(cr.Fields.Items); n >= 2 {
				if s, ok := cr.Fields.Items[n-2].(*ast.String); ok {
					qualifier = s.Str
				}
			}
			var items []ast.Node
			switch {
			case qualifier == "":
				items = returningStarItems(stmt)
			case target != nil && slices.Contains(rowNames, qualifier):
				items = []ast.Node{target}
			default:
				item, usingAlias := fromItemNamed(returningStarItems(stmt), qualifier)
				if usingAlias {
					// A JOIN's USING alias outputs the USING columns alone.
					lineage = append(lineage, e.usingAliasStarLineage(stmt, item.(*ast.JoinExpr), accesses, resolver)...)
					continue
				}
				if item != nil {
					items = []ast.Node{item}
				}
			}
			if len(items) == 0 {
				r := resolver()
				r.addWholeRow(qualifier)
				lineage = append(lineage, e.columnsNamed(r, accesses))
				continue
			}
			for _, item := range items {
				lineage = append(lineage, e.starItemLineage(stmt, item, accesses, resolver)...)
			}
			continue
		}
		r := resolver()
		r.addReferences(rt.Val)
		lineage = append(lineage, e.columnsNamed(r, accesses))
	}
	return lineage
}

// returningStarItems returns the relations a RETURNING list's * expands, in
// PostgreSQL's order: an INSERT's target; an UPDATE's or DELETE's target and
// then its FROM or USING items; a MERGE's source and then its target.
func returningStarItems(stmt ast.Node) []ast.Node {
	var items []ast.Node
	add := func(list *ast.List) {
		if list != nil {
			items = append(items, list.Items...)
		}
	}
	switch v := stmt.(type) {
	case *ast.InsertStmt:
		items = append(items, v.Relation)
	case *ast.UpdateStmt:
		items = append(items, v.Relation)
		add(v.FromClause)
	case *ast.DeleteStmt:
		items = append(items, v.Relation)
		add(v.UsingClause)
	case *ast.MergeStmt:
		items = append(items, v.SourceRelation, v.Relation)
	default:
	}
	return items
}

// fromItemNamed returns the item of items, or the relation inside an
// unaliased join among them, that name refers to, and whether name is that
// join's USING alias.
func fromItemNamed(items []ast.Node, name string) (ast.Node, bool) {
	for _, item := range items {
		if join, ok := item.(*ast.JoinExpr); ok && join.Alias == nil {
			if join.JoinUsing != nil && join.JoinUsing.Aliasname == name {
				return join, true
			}
			if found, usingAlias := fromItemNamed([]ast.Node{join.Larg, join.Rarg}, name); found != nil {
				return found, usingAlias
			}
			continue
		}
		if refname := catalog.RangeRefname(item); refname != "" && refname == name {
			return item, false
		}
	}
	return nil, false
}

// usingAliasStarLineage returns the lineage of each column a * over a
// JOIN's USING alias outputs, the USING columns, as the SELECT analysis
// reads SELECT alias.* FROM join; where that fails, each USING column
// matched by name.
func (e *querySpanExtractor) usingAliasStarLineage(stmt ast.Node, join *ast.JoinExpr, accesses analysis.ColumnSet, resolver func() *predicateNameResolver) []analysis.ColumnSet {
	if lineage, ok := e.analyzedStarLineage(stmt, join, join.JoinUsing.Aliasname); ok {
		return lineage
	}
	var lineage []analysis.ColumnSet
	for _, column := range astStrings(join.UsingClause) {
		r := resolver()
		r.addName(column)
		lineage = append(lineage, e.columnsNamed(r, accesses))
	}
	return lineage
}

// starItemLineage returns the lineage of each column a * over item, an
// item of stmt's FROM, USING or MERGE source or its target, outputs: each
// column of a table; each column a data-modifying CTE's RETURNING list
// outputs; and each output of anything else (a subquery, a function, a
// CTE, a join), as the SELECT analysis reads SELECT * FROM item, which
// merges a join's USING columns as PostgreSQL does. Where that analysis
// fails, a join's sides are expanded in turn, a subquery's or CTE's outputs
// are matched by name one by one, and anything else is one set of every
// column its name reads.
func (e *querySpanExtractor) starItemLineage(stmt, item ast.Node, accesses analysis.ColumnSet, resolver func() *predicateNameResolver) []analysis.ColumnSet {
	var cte *ast.CommonTableExpr
	if rv, ok := item.(*ast.RangeVar); ok {
		// The statement's target is a table, whatever CTE shares its name
		// (setTargetTable reads no CTE).
		if rv.Schemaname == "" && rv != dmlTarget(stmt) {
			cte = cteNamed(stmt, rv.Relname)
		}
		switch {
		case cte != nil:
			if _, isSelect := cte.Ctequery.(*ast.SelectStmt); !isSelect {
				return e.returningLineage(cte.Ctequery, accesses)
			}
		default:
			for _, resource := range sortedColumnSet(accesses) {
				if !strings.EqualFold(resource.Table, rv.Relname) || (rv.Schemaname != "" && !strings.EqualFold(resource.Schema, rv.Schemaname)) {
					continue
				}
				if rel := e.cat.GetRelation(resource.Schema, resource.Table); rel != nil {
					var lineage []analysis.ColumnSet
					for _, column := range rel.Columns {
						lineage = append(lineage, analysis.ColumnSet{{
							Database: resource.Database,
							Schema:   resource.Schema,
							Table:    resource.Table,
							Column:   column.Name,
						}: true})
					}
					return lineage
				}
			}
		}
	}
	if lineage, ok := e.analyzedStarLineage(stmt, item, ""); ok {
		return lineage
	}
	name := catalog.RangeRefname(item)
	var query ast.Node
	switch v := item.(type) {
	case *ast.RangeVar:
		if cte != nil {
			query = cte.Ctequery
		}
	case *ast.RangeSubselect:
		query = v.Subquery
	case *ast.JoinExpr:
		if v.Alias == nil {
			return append(e.starItemLineage(stmt, v.Larg, accesses, resolver), e.starItemLineage(stmt, v.Rarg, accesses, resolver)...)
		}
	default:
	}
	if sel, ok := query.(*ast.SelectStmt); ok {
		if n := starFreeOutputCount(sel); n > 0 {
			lineage := make([]analysis.ColumnSet, 0, n)
			for i := 0; i < n; i++ {
				r := resolver()
				for _, output := range outputsAt(sel, i) {
					r.addReferences(output)
				}
				lineage = append(lineage, e.columnsNamed(r, accesses))
			}
			return lineage
		}
	}
	if name == "" {
		return nil
	}
	r := resolver()
	r.addWholeRow(name)
	return []analysis.ColumnSet{e.columnsNamed(r, accesses)}
}

// cteNamed returns the CTE of stmt's WITH that name refers to, nil for none.
func cteNamed(stmt ast.Node, name string) *ast.CommonTableExpr {
	with := withClauseOf(stmt)
	if with == nil || with.Ctes == nil {
		return nil
	}
	for _, item := range with.Ctes.Items {
		if cte, ok := item.(*ast.CommonTableExpr); ok && cte.Ctename == name {
			return cte
		}
	}
	return nil
}

// analyzedStarLineage analyzes SELECT * FROM item, or SELECT qualifier.*
// FROM item, under stmt's WITH, and returns the lineage of each column it
// outputs.
func (e *querySpanExtractor) analyzedStarLineage(stmt, item ast.Node, qualifier string) ([]analysis.ColumnSet, bool) {
	if e.cat == nil {
		return nil, false
	}
	with := withClauseOf(stmt)
	none := ast.Loc{Start: -1, End: -1}
	star := []ast.Node{&ast.A_Star{Loc: none}}
	if qualifier != "" {
		star = []ast.Node{&ast.String{Str: qualifier}, &ast.A_Star{Loc: none}}
	}
	sel := &ast.SelectStmt{
		TargetList: &ast.List{Items: []ast.Node{&ast.ResTarget{
			Val: &ast.ColumnRef{Fields: &ast.List{Items: star}, Loc: none},
			Loc: none,
		}}},
		FromClause: &ast.List{Items: []ast.Node{item}},
		WithClause: with,
		Loc:        none,
	}
	query, err := e.analyzeSelect(sel)
	if err != nil {
		return nil, false
	}
	var lineage []analysis.ColumnSet
	for _, result := range e.extractLineage(query, sel) {
		lineage = append(lineage, result.SourceColumns)
	}
	return lineage, true
}

// starFreeOutputCount is the number of columns sel outputs when its first
// branch lists them without a star, and 0 otherwise.
func starFreeOutputCount(sel *ast.SelectStmt) int {
	for sel != nil && sel.Op != ast.SETOP_NONE {
		sel = sel.Larg
	}
	if sel == nil || sel.TargetList == nil {
		return 0
	}
	for _, item := range sel.TargetList.Items {
		if rt, ok := item.(*ast.ResTarget); !ok || isStarTarget(rt) {
			return 0
		}
	}
	return len(sel.TargetList.Items)
}

// predicateNameResolver resolves the column references of conditions by name.
// A reference qualified by a table or its alias matches that table's column;
// any other reference matches the same-named column of every table, and an
// output name of a subquery or CTE also reads the columns that produce it.
type predicateNameResolver struct {
	// The WHERE (of SELECT, UPDATE, and DELETE), JOIN ON, HAVING, and FILTER
	// conditions, LIMIT and OFFSET,
	// arguments of FROM and set-returning functions, USING column names,
	// NATURAL joins, and INTERSECT and EXCEPT operations of the statement, at
	// any depth.
	conditions             []ast.Node
	usingNames             []string
	naturalJoins           []*ast.JoinExpr
	filteringSetOperations []*ast.SelectStmt
	// projections maps an output name to the expressions that produce it. A
	// subquery or CTE name maps to its whole query, so a whole-row reference
	// to it reads every column.
	projections map[string][]ast.Node
	// relations maps a name or alias in FROM to the relations it may name; an
	// alias reused across scopes names several.
	relations map[string]map[string]bool
	// derived holds the names of subqueries and CTEs.
	derived map[string]bool

	anyTable  map[string]bool
	ofTable   map[string]map[string]bool
	wholeRows map[string]bool
}

func newPredicateNameResolver(stmt ast.Node, returnsSet func(name string) bool) *predicateNameResolver {
	r := &predicateNameResolver{
		projections: make(map[string][]ast.Node),
		relations:   make(map[string]map[string]bool),
		derived:     make(map[string]bool),
		anyTable:    make(map[string]bool),
		ofTable:     make(map[string]map[string]bool),
		wholeRows:   make(map[string]bool),
	}
	project := func(name string, nodes ...ast.Node) {
		if name != "" {
			r.projections[strings.ToLower(name)] = append(r.projections[strings.ToLower(name)], nodes...)
		}
	}
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.SelectStmt:
			r.conditions = append(r.conditions, v.WhereClause, v.HavingClause, v.LimitCount, v.LimitOffset)
			if v.Op == ast.SETOP_INTERSECT || v.Op == ast.SETOP_EXCEPT {
				r.filteringSetOperations = append(r.filteringSetOperations, v)
			}
			if v.TargetList != nil {
				for _, item := range v.TargetList.Items {
					if rt, ok := item.(*ast.ResTarget); ok {
						name := rt.Name
						if name == "" {
							name = figureResTargetName(rt)
						}
						project(name, rt.Val)
					}
				}
			}
		case *ast.UpdateStmt:
			r.conditions = append(r.conditions, v.WhereClause)
		case *ast.DeleteStmt:
			r.conditions = append(r.conditions, v.WhereClause)
		case *ast.JoinExpr:
			r.conditions = append(r.conditions, v.Quals)
			r.usingNames = append(r.usingNames, astStrings(v.UsingClause)...)
			if v.IsNatural {
				r.naturalJoins = append(r.naturalJoins, v)
			}
		case *ast.FuncCall:
			r.conditions = append(r.conditions, v.AggFilter)
			if names := astStrings(v.Funcname); len(names) > 0 && returnsSet(names[len(names)-1]) {
				r.conditions = append(r.conditions, v.Args)
			}
		case *ast.RangeFunction:
			// A function in FROM returns the rows its arguments ask for.
			r.conditions = append(r.conditions, v.Functions)
		case *ast.CommonTableExpr:
			r.derived[strings.ToLower(v.Ctename)] = true
			project(v.Ctename, v.Ctequery)
			for i, name := range astStrings(v.Aliascolnames) {
				project(name, outputsAt(v.Ctequery, i)...)
			}
		case *ast.RangeSubselect:
			if v.Alias != nil {
				r.derived[strings.ToLower(v.Alias.Aliasname)] = true
				project(v.Alias.Aliasname, v.Subquery)
				for i, name := range astStrings(v.Alias.Colnames) {
					project(name, outputsAt(v.Subquery, i)...)
				}
			}
		case *ast.RangeVar:
			relation := strings.ToLower(v.Relname)
			r.addRelationName(relation, relation)
			if v.Alias != nil {
				r.addRelationName(v.Alias.Aliasname, relation)
			}
		default:
		}
		return true
	})
	return r
}

func (r *predicateNameResolver) addRelationName(name, relation string) {
	name = strings.ToLower(name)
	if name == "" {
		return
	}
	if r.relations[name] == nil {
		r.relations[name] = make(map[string]bool)
	}
	r.relations[name][relation] = true
}

// relationsNamed returns the tables name may refer to, and the subqueries or
// CTEs it may refer to instead.
func (r *predicateNameResolver) relationsNamed(name string) (map[string]bool, []string) {
	name = strings.ToLower(name)
	tables := make(map[string]bool)
	var derived []string
	if r.derived[name] {
		derived = append(derived, name)
	}
	for relation := range r.relations[name] {
		if r.derived[relation] {
			derived = append(derived, relation)
		} else {
			tables[relation] = true
		}
	}
	return tables, derived
}

// addSetOperationOutputs adds the outputs of every branch of sel, which an
// INTERSECT or EXCEPT compares.
func (r *predicateNameResolver) addSetOperationOutputs(sel *ast.SelectStmt) {
	if sel == nil {
		return
	}
	if sel.Op != ast.SETOP_NONE {
		r.addSetOperationOutputs(sel.Larg)
		r.addSetOperationOutputs(sel.Rarg)
		return
	}
	if sel.TargetList == nil {
		return
	}
	for _, item := range sel.TargetList.Items {
		rt, ok := item.(*ast.ResTarget)
		if !ok {
			continue
		}
		if !isStarTarget(rt) {
			r.addReferences(rt.Val)
			continue
		}
		if sel.FromClause != nil {
			for _, from := range sel.FromClause.Items {
				r.addJoinedRelation(from)
			}
		}
	}
}

func (r *predicateNameResolver) addJoinedRelation(node ast.Node) {
	switch v := node.(type) {
	case *ast.RangeVar:
		if v.Alias != nil && v.Alias.Aliasname != "" {
			r.addWholeRow(v.Alias.Aliasname)
		} else {
			r.addWholeRow(v.Relname)
		}
	case *ast.RangeSubselect:
		r.addReferences(v.Subquery)
	case *ast.JoinExpr:
		r.addJoinedRelation(v.Larg)
		r.addJoinedRelation(v.Rarg)
	default:
	}
}

func (r *predicateNameResolver) addReferences(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		if ref, ok := n.(*ast.ColumnRef); ok {
			r.addReference(ref)
		}
		return true
	})
}

func (r *predicateNameResolver) addReference(ref *ast.ColumnRef) {
	if ref.Fields == nil {
		return
	}
	var fields []string
	star := false
	for _, field := range ref.Fields.Items {
		switch v := field.(type) {
		case *ast.String:
			fields = append(fields, v.Str)
		case *ast.A_Star:
			star = true
		default:
		}
	}
	if len(fields) == 0 {
		return
	}
	last := fields[len(fields)-1]
	// t.* reads every column of t; a bare t may be a column or a whole-row
	// reference.
	if star || len(fields) == 1 {
		r.addWholeRow(last)
		return
	}
	tables, derived := r.relationsNamed(fields[len(fields)-2])
	for table := range tables {
		if r.ofTable[table] == nil {
			r.ofTable[table] = make(map[string]bool)
		}
		r.ofTable[table][strings.ToLower(last)] = true
	}
	if len(derived) > 0 || len(tables) == 0 {
		r.addName(last)
	}
}

func (r *predicateNameResolver) addWholeRow(name string) {
	tables, derived := r.relationsNamed(name)
	for table := range tables {
		r.wholeRows[table] = true
	}
	for _, relation := range derived {
		r.addName(relation)
	}
	r.addName(name)
}

func (r *predicateNameResolver) addName(name string) {
	name = strings.ToLower(name)
	if name == "" || r.anyTable[name] {
		return
	}
	r.anyTable[name] = true
	for _, projection := range r.projections[name] {
		r.addReferences(projection)
	}
}

// outputsAt returns the expressions that produce the i-th output column of
// query, or query itself when they cannot be told apart.
func outputsAt(query ast.Node, i int) []ast.Node {
	sel, ok := query.(*ast.SelectStmt)
	if !ok || sel == nil {
		return []ast.Node{query}
	}
	if sel.Op != ast.SETOP_NONE {
		return append(outputsAt(sel.Larg, i), outputsAt(sel.Rarg, i)...)
	}
	if sel.TargetList == nil || i >= len(sel.TargetList.Items) {
		return []ast.Node{query}
	}
	for _, item := range sel.TargetList.Items[:i+1] {
		if rt, ok := item.(*ast.ResTarget); !ok || isStarTarget(rt) {
			return []ast.Node{query}
		}
	}
	return []ast.Node{sel.TargetList.Items[i].(*ast.ResTarget).Val}
}

func astStrings(list *ast.List) []string {
	if list == nil {
		return nil
	}
	var result []string
	for _, item := range list.Items {
		if s, ok := item.(*ast.String); ok {
			result = append(result, s.Str)
		}
	}
	return result
}
