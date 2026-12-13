// Package deparse — resolver.go implements schema-aware column qualification.
// The resolver takes a TableLookup + SelectStmt and returns a new SelectStmt where
// all column references are fully qualified with their table name/alias.
package deparse

import (
	"fmt"
	"sort"
	"strings"

	ast "github.com/bytebase/omni/oceanbase/ast"
	scopepkg "github.com/bytebase/omni/oceanbase/scope"
)

// ResolverColumn is a type alias for scope.Column, preserving backward compatibility.
type ResolverColumn = scopepkg.Column

// ResolverTable is a type alias for scope.Table, preserving backward compatibility.
type ResolverTable = scopepkg.Table

// TableLookup is a function that looks up a table by name in the catalog.
// Returns nil if the table is not found.
type TableLookup func(tableName string) *ResolverTable

// Resolver resolves column references in a SelectStmt using catalog metadata.
type Resolver struct {
	Lookup TableLookup
	// DefaultCharset is the database's default character set (e.g., "utf8mb4", "latin1").
	// Used to populate CAST(... AS CHAR) charset when not explicitly specified.
	// If empty, defaults to "utf8mb4".
	DefaultCharset string
	// Source is the text the statement was parsed from, which the AST's Loc
	// offsets index into. When it is set, an unaliased select item is named
	// after its source text, as MySQL names it; otherwise the name is rebuilt
	// from the AST, which matches MySQL only for text written the way the
	// rebuilt name spells it.
	Source string
}

// Resolve takes a SelectStmt and returns a new SelectStmt with all column
// references fully qualified. The original AST is modified in-place.
func (r *Resolver) Resolve(stmt *ast.SelectStmt) *ast.SelectStmt {
	return r.resolveWithScope(stmt, nil, nil)
}

// resolveWithCTEs resolves a SelectStmt with optional CTE virtual tables
// available in scope. cteTables maps CTE names to virtual ResolverTables
// built from their SELECT target lists.
// resolveOrderByOrdinals rewrites positional ORDER BY items (ORDER BY 1) to the
// matching column alias from the leftmost SELECT's target list, matching MySQL
// 8.0 behavior.
func resolveOrderByOrdinals(orderBy []*ast.OrderByItem, leftmost *ast.SelectStmt) {
	if leftmost == nil {
		return
	}
	for _, item := range orderBy {
		lit, ok := item.Expr.(*ast.IntLit)
		if !ok {
			continue
		}
		idx := int(lit.Value) - 1 // 1-based to 0-based
		if idx < 0 || idx >= len(leftmost.TargetList) {
			continue
		}
		rt, ok := leftmost.TargetList[idx].(*ast.ResTarget)
		if !ok {
			continue
		}
		alias := rt.Name
		if alias == "" {
			// Derive alias from a bare column ref.
			if cr, ok := rt.Val.(*ast.ColumnRef); ok {
				alias = cr.Column
			}
		}
		if alias != "" {
			item.Expr = &ast.ColumnRef{Column: alias}
		}
	}
}

// resolveParenSource resolves a parenthesized query expression: the inner query
// (with the wrapper's CTEs visible), then any OUTER ORDER BY ordinals against
// the inner's leftmost SELECT target list.
func (r *Resolver) resolveParenSource(stmt *ast.SelectStmt, cteTables map[string]*ResolverTable, parent *fromScope) {
	mergedCTETables := cteTables
	if len(stmt.CTEs) > 0 {
		mergedCTETables = make(map[string]*ResolverTable)
		for k, v := range cteTables {
			mergedCTETables[k] = v
		}
		for _, cte := range stmt.CTEs {
			cteResolver := &Resolver{
				Lookup:         r.withCTELookup(mergedCTETables),
				DefaultCharset: r.DefaultCharset,
				Source:         r.Source,
			}
			cteResolver.resolveWithScope(cte.Select, mergedCTETables, parent)
			if vt := buildCTEVirtualTable(cte); vt != nil {
				mergedCTETables[strings.ToLower(cte.Name)] = vt
			}
		}
	}

	r.resolveWithScope(stmt.ParenSource, mergedCTETables, parent)

	if len(stmt.OrderBy) == 0 {
		return
	}
	// Outer ORDER BY ordinals resolve against the inner's leftmost output SELECT.
	resolveOrderByOrdinals(stmt.OrderBy, ast.LeftmostQueryLeaf(stmt.ParenSource))
}

func (r *Resolver) resolveWithScope(stmt *ast.SelectStmt, cteTables map[string]*ResolverTable, parent *fromScope) *ast.SelectStmt {
	if stmt == nil {
		return nil
	}
	// Handle set operations recursively
	if stmt.SetOp != ast.SetOpNone {
		// The query-expression WITH lives on the set-op root node; register it
		// so it is visible to both sides of the set operation (matching MySQL
		// semantics where WITH ... applies to the entire UNION).
		mergedCTETables := cteTables
		if leftCTEs := collectSetOpCTEs(stmt); len(leftCTEs) > 0 {
			mergedCTETables = make(map[string]*ResolverTable)
			if cteTables != nil {
				for k, v := range cteTables {
					mergedCTETables[k] = v
				}
			}
			for _, cte := range leftCTEs {
				cteResolver := &Resolver{
					Lookup:         r.withCTELookup(mergedCTETables),
					DefaultCharset: r.DefaultCharset,
					Source:         r.Source,
				}
				cteResolver.resolveWithScope(cte.Select, mergedCTETables, parent)
				vt := buildCTEVirtualTable(cte)
				if vt != nil {
					mergedCTETables[strings.ToLower(cte.Name)] = vt
				}
			}
		}
		if stmt.Left != nil {
			r.resolveWithScope(stmt.Left, mergedCTETables, parent)
		}
		if stmt.Right != nil {
			r.resolveWithScope(stmt.Right, mergedCTETables, parent)
		}
		// Resolve ORDER BY ordinals (e.g., ORDER BY 1) to column aliases
		// from the leftmost SELECT's target list, matching MySQL 8.0 behavior.
		if len(stmt.OrderBy) > 0 {
			resolveOrderByOrdinals(stmt.OrderBy, ast.LeftmostQueryLeaf(stmt))
		}
		return stmt
	}

	// Parenthesized query expression: resolve the inner query (with the
	// wrapper's CTEs visible) and the outer ORDER BY ordinals.
	if stmt.ParenSource != nil {
		r.resolveParenSource(stmt, cteTables, parent)
		return stmt
	}

	// Process CTEs: resolve each CTE's SELECT, then build virtual tables.
	// CTEs are resolved in order; later CTEs can reference earlier ones.
	localCTETables := make(map[string]*ResolverTable)
	if cteTables != nil {
		for k, v := range cteTables {
			localCTETables[k] = v
		}
	}
	for _, cte := range stmt.CTEs {
		if cte.Recursive && cte.Select != nil && ast.UnwrapParenSource(cte.Select).SetOp != ast.SetOpNone {
			// Recursive CTE: resolve left (non-recursive) branch first to get column info,
			// then add CTE to scope, then resolve right (recursive) branch. The body
			// may be a parenthesized set operation, so unwrap ParenSource first.
			sel := ast.UnwrapParenSource(cte.Select)

			// Step 1: Resolve the non-recursive (left) branch
			leftResolver := &Resolver{
				Lookup:         r.withCTELookup(localCTETables),
				DefaultCharset: r.DefaultCharset,
				Source:         r.Source,
			}
			leftResolver.resolveWithScope(sel.Left, localCTETables, parent)

			// Step 2: Build virtual table from left branch's target list and add CTE to scope
			vt := buildCTEVirtualTableFromSelect(cte.Name, cte.Columns, sel.Left)
			if vt != nil {
				localCTETables[strings.ToLower(cte.Name)] = vt
			}

			// Step 3: Resolve the recursive (right) branch — CTE is now in scope
			rightResolver := &Resolver{
				Lookup:         r.withCTELookup(localCTETables),
				DefaultCharset: r.DefaultCharset,
				Source:         r.Source,
			}
			rightResolver.resolveWithScope(sel.Right, localCTETables, parent)
		} else {
			// Non-recursive CTE: resolve entire SELECT, then build virtual table
			cteResolver := &Resolver{
				Lookup:         r.withCTELookup(localCTETables),
				DefaultCharset: r.DefaultCharset,
				Source:         r.Source,
			}
			cteResolver.resolveWithScope(cte.Select, localCTETables, parent)

			vt := buildCTEVirtualTable(cte)
			if vt != nil {
				localCTETables[strings.ToLower(cte.Name)] = vt
			}
		}
	}

	// Build scope from FROM clause, using a lookup that includes CTE virtual tables
	origLookup := r.Lookup
	if len(localCTETables) > 0 {
		r.Lookup = r.withCTELookup(localCTETables)
	}
	sc := r.buildScope(stmt.From, parent, localCTETables)
	r.Lookup = origLookup

	// Resolve JOIN ON conditions (walk FROM clause) BEFORE target list resolution
	// so that NATURAL JOIN expansion can mark coalesced columns for star expansion.
	r.resolveFromExprs(stmt.From, sc)

	// Resolve target list (may expand stars)
	stmt.TargetList = r.resolveTargetList(stmt.TargetList, sc)
	for _, te := range stmt.TargetList {
		if rt, ok := te.(*ast.ResTarget); ok && rt.Name != "" {
			if sc.selectAliases == nil {
				sc.selectAliases = make(map[string]bool)
			}
			sc.selectAliases[strings.ToLower(rt.Name)] = true
		}
	}

	// Resolve WHERE
	if stmt.Where != nil {
		stmt.Where = r.resolveExpr(stmt.Where, sc)
	}

	// Resolve GROUP BY
	sc.inAliasClause = true
	for _, item := range stmt.GroupBy {
		item.Expr = r.resolveExpr(item.Expr, sc)
	}

	// Resolve HAVING
	if stmt.Having != nil {
		stmt.Having = r.resolveExpr(stmt.Having, sc)
	}
	sc.inAliasClause = false

	// Resolve WINDOW clause
	for _, wd := range stmt.WindowClause {
		for i, expr := range wd.PartitionBy {
			wd.PartitionBy[i] = r.resolveExpr(expr, sc)
		}
		for _, item := range wd.OrderBy {
			item.Expr = r.resolveExpr(item.Expr, sc)
		}
	}

	// Resolve ORDER BY
	sc.inAliasClause = true
	for _, item := range stmt.OrderBy {
		item.Expr = r.resolveExpr(item.Expr, sc)
	}
	sc.inAliasClause = false

	return stmt
}

// buildScope constructs a scope from the FROM clause table expressions.
func (r *Resolver) buildScope(from []ast.TableExpr, parent *fromScope, cteTables map[string]*ResolverTable) *fromScope {
	sc := newFromScope(from)
	sc.parent = parent
	sc.cteTables = cteTables
	for _, tbl := range from {
		r.addTableExprToScope(tbl, sc)
	}
	return sc
}

// addTableExprToScope recursively adds table references from a table expression to the scope.
func (r *Resolver) addTableExprToScope(tbl ast.TableExpr, sc *fromScope) {
	defer sc.span(tbl, len(sc.tables))
	switch t := tbl.(type) {
	case *ast.TableRef:
		// A catalog-qualified or database-link table is external to the local
		// database: never resolve it against local tables, and leave its columns
		// unexpanded.
		if t.Catalog != "" || t.Dblink != "" {
			effectiveName := t.Name
			if t.Alias != "" {
				effectiveName = t.Alias
			}
			sc.unknownColumns[strings.ToLower(effectiveName)] = true
			return
		}
		table := r.Lookup(t.Name)
		if table == nil {
			return
		}
		effectiveName := t.Name
		if t.Alias != "" {
			effectiveName = t.Alias
		}
		sc.localTables[strings.ToLower(effectiveName)] = true
		sc.add(t, effectiveName, table)
	case *ast.JoinClause:
		r.addTableExprToScope(t.Left, sc)
		r.addTableExprToScope(t.Right, sc)
	case *ast.SubqueryExpr:
		// Derived table: resolve the inner SELECT, then build a virtual table
		// from its target list so outer queries can reference derived columns.
		// A derived table over a source whose columns are known only when the
		// query runs has no columns to expand either.
		if t.Select != nil {
			subParent := sc.parent
			if t.Lateral {
				subParent = sc
			}
			r.resolveSubquery(t.Select, subParent, sc.cteTables)
			if t.Alias != "" && selectHasUnknownColumns(t.Select) {
				sc.unknownColumns[strings.ToLower(t.Alias)] = true
			}
			vt := buildDerivedVirtualTable(t)
			if vt != nil && t.Alias != "" {
				sc.add(t, t.Alias, vt)
			}
		}
	case *ast.UnnestExpr:
		// A table function's outputs are the columns it declares, or, without a
		// column alias list, the arguments it returns rows from when every
		// argument has a statically known column name.
		names := t.Columns
		if len(names) == 0 && len(t.Args) > 0 {
			allNamed := true
			var argNames []string
			for _, arg := range t.Args {
				name := tableFunctionArgumentName(arg)
				if name == "" {
					allNamed = false
					break
				}
				argNames = append(argNames, name)
			}
			if allNamed {
				names = argNames
			}
		}
		if len(names) == 0 {
			if t.Alias != "" {
				sc.unknownColumns[strings.ToLower(t.Alias)] = true
			}
			return
		}
		var cols []ResolverColumn
		for i, name := range names {
			cols = append(cols, ResolverColumn{Name: name, Position: i + 1})
		}
		sc.add(t, t.Alias, &ResolverTable{Name: t.Alias, Columns: cols})
	case *ast.RbIterateExpr:
		name := t.Column
		if name == "" {
			name = tableFunctionArgumentName(t.Arg)
		}
		if name == "" {
			if t.Alias != "" {
				sc.unknownColumns[strings.ToLower(t.Alias)] = true
			}
			return
		}
		sc.add(t, t.Alias, &ResolverTable{Name: t.Alias, Columns: []ResolverColumn{{Name: name, Position: 1}}})
	case *ast.TableCollectionExpr:
		// A TABLE(...) collection unpacks runtime/UDT element columns rather than
		// naming its output after the collection expression itself.
		if t.Alias != "" {
			sc.unknownColumns[strings.ToLower(t.Alias)] = true
		}
	case *ast.ExternalTableRef:
		// The file's columns are known only when the query runs, so there is
		// nothing to expand here.
	}
}

// resolveTargetList resolves all target list entries, expanding qualified stars.
func (r *Resolver) resolveTargetList(targets []ast.ExprNode, sc *fromScope) []ast.ExprNode {
	var result []ast.ExprNode
	for i, target := range targets {
		expanded := r.resolveTarget(target, sc, i+1)
		result = append(result, expanded...)
	}
	return result
}

// resolveTarget resolves a single target list entry. Returns a slice because
// star expansion can produce multiple entries.
func (r *Resolver) resolveTarget(target ast.ExprNode, sc *fromScope, position int) []ast.ExprNode {
	rt, isRT := target.(*ast.ResTarget)

	var expr ast.ExprNode
	var explicitAlias string
	if isRT {
		expr = rt.Val
		explicitAlias = rt.Name
	} else {
		expr = target
	}

	// Check for qualified star: t1.* / db.t1.* / cat.db.t1.*
	if col, ok := expr.(*ast.ColumnRef); ok && col.Star {
		if col.Catalog != "" {
			return []ast.ExprNode{target}
		}
		lower := strings.ToLower(col.Table)
		if sc.unknownColumns[lower] && !sc.localTables[lower] {
			return []ast.ExprNode{target}
		}
		return r.expandQualifiedStar(col.Table, sc)
	}

	// Check for unqualified star: *
	if _, ok := expr.(*ast.StarExpr); ok {
		// A source whose columns are known only when the query runs — a table
		// read from a location — cannot be expanded: the star stays as it is.
		if sc.hasUnknownColumns() {
			return []ast.ExprNode{target}
		}
		return r.expandStar(sc)
	}

	// Apply CAST/CONVERT charset resolution before computing auto-alias.
	// This ensures the auto-alias includes the database charset (e.g., "charset latin1").
	r.resolveCastCharsets(expr)

	// Compute auto-alias from the pre-resolution expression when no explicit alias.
	// MySQL 8.0 uses the original (unqualified) expression text for auto-aliases,
	// so we must derive it before column qualification changes the expression.
	if explicitAlias == "" {
		explicitAlias = r.autoName(expr, position)
	}

	// Resolve the expression (column qualification, etc.)
	resolved := r.resolveExpr(expr, sc)

	if isRT {
		rt.Val = resolved
		rt.Name = explicitAlias
		return []ast.ExprNode{rt}
	}
	return []ast.ExprNode{&ast.ResTarget{Name: explicitAlias, Val: resolved}}
}

// autoName names an unaliased select item: from its source text when the
// resolver has it, otherwise rebuilt from the AST.
func (r *Resolver) autoName(expr ast.ExprNode, position int) string {
	if r.Source != "" {
		if name, ok := sourceAutoName(r.Source, expr, position); ok {
			return name
		}
	}
	return autoAlias(expr, "", position)
}

// expandStar expands * to the columns of the FROM clause in MySQL's order: a
// NATURAL or USING join lists the columns it joins on once, first (see
// fromScope).
func (r *Resolver) expandStar(sc *fromScope) []ast.ExprNode {
	listed := make(map[colKey]bool)
	var cols []joinColumn
	for _, te := range sc.from {
		cols = sc.columns(te, false, listed, cols)
	}
	result := make([]ast.ExprNode, 0, len(cols))
	for _, c := range cols {
		// A FULL join's surviving key is COALESCE(left, right); a qualified
		// star (l.*) keeps its own side's column instead.
		if merged, ok := sc.fullKeys[c.key()]; ok {
			result = append(result, &ast.ResTarget{Name: c.name, Val: merged})
			continue
		}
		result = append(result, &ast.ResTarget{
			Name: c.name,
			Val: &ast.ColumnRef{
				Table:  c.qualifier,
				Column: c.name,
			},
		})
	}
	return result
}

// expandQualifiedStar expands t1.* to the columns of table t1, INVISIBLE ones
// excepted.
func (r *Resolver) expandQualifiedStar(tableName string, sc *fromScope) []ast.ExprNode {
	table := sc.GetTable(tableName)
	if table == nil {
		// Table not found in scope; return as-is
		return []ast.ExprNode{&ast.ResTarget{
			Val: &ast.ColumnRef{Table: tableName, Star: true},
		}}
	}

	// Find the effective name from scope entries (preserves alias casing)
	effectiveName := tableName
	if entry, ok := sc.FirstEqualFold(tableName); ok {
		effectiveName = entry.Name
	}

	var result []ast.ExprNode
	cols := sortedResolverColumns(table)
	for _, col := range cols {
		if col.Invisible {
			continue
		}
		result = append(result, &ast.ResTarget{
			Name: col.Name,
			Val: &ast.ColumnRef{
				Table:  effectiveName,
				Column: col.Name,
			},
		})
	}
	return result
}

// sortedResolverColumns returns columns sorted by Position.
func sortedResolverColumns(table *ResolverTable) []ResolverColumn {
	cols := make([]ResolverColumn, len(table.Columns))
	copy(cols, table.Columns)
	sort.Slice(cols, func(i, j int) bool {
		return cols[i].Position < cols[j].Position
	})
	return cols
}

// resolveExpr resolves column references in an expression.
func (r *Resolver) resolveExpr(node ast.ExprNode, sc *fromScope) ast.ExprNode {
	if node == nil {
		return nil
	}
	switch n := node.(type) {
	case *ast.ColumnRef:
		return r.resolveColumnRef(n, sc)
	case *ast.BinaryExpr:
		n.Left = r.resolveExpr(n.Left, sc)
		n.Right = r.resolveExpr(n.Right, sc)
		return n
	case *ast.UnaryExpr:
		n.Operand = r.resolveExpr(n.Operand, sc)
		return n
	case *ast.ParenExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		return n
	case *ast.QuantifiedExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		return n
	case *ast.OdbcEscapeExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		return n
	case *ast.LambdaExpr:
		if sc == nil {
			return n
		}
		savedMasked := sc.maskedCols
		masked := make(map[string]bool, len(savedMasked)+len(n.Params))
		for k, v := range savedMasked {
			masked[k] = v
		}
		for _, param := range n.Params {
			masked[strings.ToLower(param)] = true
		}
		sc.maskedCols = masked
		n.Body = r.resolveExpr(n.Body, sc)
		sc.maskedCols = savedMasked
		return n
	case *ast.GroupingSet:
		for i, item := range n.Items {
			n.Items[i] = r.resolveExpr(item, sc)
		}
		return n
	case *ast.InExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		for i, item := range n.List {
			n.List[i] = r.resolveExpr(item, sc)
		}
		if n.Select != nil {
			r.resolveSubquery(n.Select, sc, sc.cteTables)
		}
		return n
	case *ast.BetweenExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		n.Low = r.resolveExpr(n.Low, sc)
		n.High = r.resolveExpr(n.High, sc)
		return n
	case *ast.LikeExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		n.Pattern = r.resolveExpr(n.Pattern, sc)
		if n.Escape != nil {
			n.Escape = r.resolveExpr(n.Escape, sc)
		}
		return n
	case *ast.IsExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		return n
	case *ast.CaseExpr:
		if n.Operand != nil {
			n.Operand = r.resolveExpr(n.Operand, sc)
		}
		for _, w := range n.Whens {
			w.Cond = r.resolveExpr(w.Cond, sc)
			w.Result = r.resolveExpr(w.Result, sc)
		}
		if n.Default != nil {
			n.Default = r.resolveExpr(n.Default, sc)
		}
		return n
	case *ast.FuncCallExpr:
		for i, arg := range n.Args {
			n.Args[i] = r.resolveExpr(arg, sc)
		}
		// Resolve ORDER BY in aggregate functions (e.g., GROUP_CONCAT)
		for _, item := range n.OrderBy {
			item.Expr = r.resolveExpr(item.Expr, sc)
		}
		// Resolve window function OVER clause
		if n.Over != nil {
			r.resolveWindowDef(n.Over, sc)
		}
		return n
	case *ast.CastExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		r.resolveCastCharset(n.TypeName)
		return n
	case *ast.ConvertExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		r.resolveCastCharset(n.TypeName)
		return n
	case *ast.PositionExpr:
		n.Substr = r.resolveExpr(n.Substr, sc)
		n.Str = r.resolveExpr(n.Str, sc)
		return n
	case *ast.CollateExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		return n
	case *ast.IntervalExpr:
		n.Value = r.resolveExpr(n.Value, sc)
		return n
	case *ast.ExtractExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		return n
	case *ast.WeightStringExpr:
		n.Expr = r.resolveExpr(n.Expr, sc)
		return n
	case *ast.RowExpr:
		for i, item := range n.Items {
			n.Items[i] = r.resolveExpr(item, sc)
		}
		return n
	case *ast.ExistsExpr:
		if n.Select != nil {
			r.resolveSubquery(n.Select, sc, sc.cteTables)
		}
		return n
	case *ast.SubqueryExpr:
		if n.Select != nil {
			r.resolveSubquery(n.Select, sc, sc.cteTables)
		}
		return n
	case *ast.ResTarget:
		n.Val = r.resolveExpr(n.Val, sc)
		return n
	default:
		// Leaf nodes (literals, etc.) — no resolution needed
		return node
	}
}

func (r *Resolver) resolveSubquery(sel *ast.SelectStmt, parent *fromScope, cteTables map[string]*ResolverTable) {
	sub := &Resolver{
		Lookup:         r.Lookup,
		DefaultCharset: r.DefaultCharset,
		Source:         r.Source,
	}
	sub.resolveWithScope(sel, cteTables, parent)
}

// resolveColumnRef qualifies an unqualified column reference by finding which
// table in scope (or an enclosing correlated scope) contains the column.
func (r *Resolver) resolveColumnRef(col *ast.ColumnRef, sc *fromScope) ast.ExprNode {
	if col.Catalog != "" {
		return col
	}
	// Already qualified — just validate the table name maps to an alias
	if col.Table != "" {
		for cur := sc; cur != nil; cur = cur.parent {
			if cur.GetTable(col.Table) != nil {
				if entry, ok := cur.FirstEqualFold(col.Table); ok {
					col.Table = entry.Name
				}
				return col
			}
			if cur.unknownColumns[strings.ToLower(col.Table)] {
				return col
			}
		}
		return col
	}

	lowerCol := strings.ToLower(col.Column)
	for cur := sc; cur != nil; cur = cur.parent {
		if cur.maskedCols[lowerCol] {
			return col
		}
		// A column a NATURAL or USING join joins on is the one copy the join
		// keeps, which comes from its right input in a RIGHT join. A FULL join
		// keeps COALESCE(left, right) instead, since either side may be the
		// null one.
		if c, ok := cur.coalesced[lowerCol]; ok {
			if merged, ok := cur.fullKeys[c.key()]; ok {
				return merged
			}
			col.Table = c.qualifier
			return col
		}
		if cur.unknownUsingCols[lowerCol] {
			return col
		}
		if entry, ok := cur.FirstWithColumn(col.Column); ok {
			col.Table = entry.Name
			return col
		}
		// In GROUP BY / HAVING / ORDER BY, a local SELECT alias shadows outer
		// correlated scopes; an inner scope with unknown columns may also own
		// the column at runtime.
		if cur == sc && sc.inAliasClause && sc.selectAliases[lowerCol] {
			return col
		}
		if cur.hasUnknownColumns() {
			return col
		}
	}
	return col
}

// resolveWindowDef resolves column references in a window definition.
func (r *Resolver) resolveWindowDef(wd *ast.WindowDef, sc *fromScope) {
	for i, expr := range wd.PartitionBy {
		wd.PartitionBy[i] = r.resolveExpr(expr, sc)
	}
	for _, item := range wd.OrderBy {
		item.Expr = r.resolveExpr(item.Expr, sc)
	}
}

// resolveFromExprs walks FROM clause table expressions and resolves
// ON condition expressions in JoinClauses.
func (r *Resolver) resolveFromExprs(from []ast.TableExpr, sc *fromScope) {
	for _, tbl := range from {
		r.resolveTableExpr(tbl, sc)
	}
}

// resolveTableExpr resolves expressions within a table expression (e.g., ON conditions).
// A NATURAL or USING join becomes the ON condition MySQL writes for it (see
// fromScope), comparing the columns it joins on.
func (r *Resolver) resolveTableExpr(tbl ast.TableExpr, sc *fromScope) {
	switch t := tbl.(type) {
	case *ast.JoinClause:
		r.resolveTableExpr(t.Left, sc)
		r.resolveTableExpr(t.Right, sc)

		// Expand NATURAL JOIN → find common columns → build ON condition
		if t.Type == ast.JoinNatural || t.Type == ast.JoinNaturalLeft || t.Type == ast.JoinNaturalRight || t.Type == ast.JoinNaturalFull {
			r.expandNaturalJoin(t, sc)
		}

		// Expand USING → build ON condition with qualified column refs
		if t.Condition != nil {
			if using, ok := t.Condition.(*ast.UsingCondition); ok {
				r.expandUsingCondition(t, using, sc)
			}
		}

		if t.Condition != nil {
			if on, ok := t.Condition.(*ast.OnCondition); ok {
				on.Expr = r.resolveExpr(on.Expr, sc)
			}
		}
	case *ast.TableCollectionExpr:
		t.Expr = r.resolveExpr(t.Expr, sc.prefixBefore(t))
	case *ast.RbIterateExpr:
		t.Arg = r.resolveExpr(t.Arg, sc.prefixBefore(t))
	case *ast.UnnestExpr:
		pre := sc.prefixBefore(t)
		for i, arg := range t.Args {
			t.Args[i] = r.resolveExpr(arg, pre)
		}
	}
}

// expandNaturalJoin joins a NATURAL join on the columns its inputs share and
// builds its ON condition. It also changes the join type:
//   - NATURAL JOIN → JoinInner
//   - NATURAL LEFT JOIN → JoinLeft
//   - NATURAL RIGHT JOIN → JoinRight (deparse will then swap to LEFT)
//
// When an input's columns are unknown, the join keeps no condition.
func (r *Resolver) expandNaturalJoin(j *ast.JoinClause, sc *fromScope) {
	if names, ok := sc.naturalColumns(j); ok {
		if len(names) > 0 {
			if on, ok := sc.joinOn(j, names); ok {
				j.Condition = &ast.OnCondition{Expr: on}
			}
		} else {
			// Inputs that share no column still make a NATURAL join, which
			// lists a RIGHT join's right input first; an outer join needs a
			// condition, and MySQL writes on(true) (SELECT * FROM p NATURAL
			// RIGHT JOIN q).
			sc.joinOnNothing(j)
			if j.Type != ast.JoinNatural {
				j.Condition = &ast.OnCondition{Expr: noColumnsCondition()}
			}
		}
	}

	// Change join type from NATURAL variant to standard variant unless an input
	// has unknown columns (remote/external), where no ON condition can be built.
	if sc.hasUnknownColumns() && j.Condition == nil && itemHasUnknownColumns(j) {
		return
	}
	switch j.Type {
	case ast.JoinNatural:
		j.Type = ast.JoinInner
	case ast.JoinNaturalLeft:
		j.Type = ast.JoinLeft
	case ast.JoinNaturalRight:
		j.Type = ast.JoinRight
	case ast.JoinNaturalFull:
		if j.Condition != nil {
			j.Type = ast.JoinFull
		}
	}
}

// expandUsingCondition converts a USING condition into an ON condition with
// fully qualified column references, then replaces the condition on the join.
// When an input's columns are unknown, keep USING intact and mark its columns
// so unqualified references do not bind solely to the local side.
func (r *Resolver) expandUsingCondition(j *ast.JoinClause, using *ast.UsingCondition, sc *fromScope) {
	if len(using.Columns) == 0 {
		return
	}
	if sc.hasUnknownColumns() && itemHasUnknownColumns(j) {
		if sc.unknownUsingCols == nil {
			sc.unknownUsingCols = make(map[string]bool)
		}
		for _, col := range using.Columns {
			sc.unknownUsingCols[strings.ToLower(col)] = true
		}
		// Clear tableExprName qualification fallback in writeJoinClause by
		// keeping UsingCondition only when one side is unknown.
		return
	}
	if on, ok := sc.joinOn(j, using.Columns); ok {
		j.Condition = &ast.OnCondition{Expr: on}
		return
	}

	leftName := tableExprEffectiveName(j.Left)
	rightName := tableExprEffectiveName(j.Right)
	if leftName != "" && rightName != "" {
		j.Condition = &ast.OnCondition{
			Expr: buildColumnEqualityChain(using.Columns, leftName, rightName),
		}
	}
}

// tableExprEffectiveName returns the effective name (alias or table name) of a table expression.
func tableExprEffectiveName(tbl ast.TableExpr) string {
	switch t := tbl.(type) {
	case *ast.TableRef:
		if t.Alias != "" {
			return t.Alias
		}
		return t.Name
	default:
		return ""
	}
}

// buildColumnEqualityChain builds an AND-chained equality expression for column pairs.
// e.g., columns [a, b] with left=t1, right=t2 →
//
//	((`t1`.`a` = `t2`.`a`) and (`t1`.`b` = `t2`.`b`))
func buildColumnEqualityChain(columns []string, leftName, rightName string) ast.ExprNode {
	if len(columns) == 0 {
		return nil
	}

	// Build individual equality expressions
	equalities := make([]ast.ExprNode, len(columns))
	for i, col := range columns {
		equalities[i] = &ast.BinaryExpr{
			Op:    ast.BinOpEq,
			Left:  &ast.ColumnRef{Table: leftName, Column: col},
			Right: &ast.ColumnRef{Table: rightName, Column: col},
		}
	}

	// Chain with AND if multiple
	if len(equalities) == 1 {
		return equalities[0]
	}
	result := equalities[0]
	for i := 1; i < len(equalities); i++ {
		result = &ast.BinaryExpr{
			Op:    ast.BinOpAnd,
			Left:  result,
			Right: equalities[i],
		}
	}
	return result
}

// resolveCastCharsets walks the expression tree and sets charset on CAST/CONVERT DataTypes.
func (r *Resolver) resolveCastCharsets(node ast.ExprNode) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.CastExpr:
		r.resolveCastCharset(n.TypeName)
		r.resolveCastCharsets(n.Expr)
	case *ast.ConvertExpr:
		r.resolveCastCharset(n.TypeName)
		r.resolveCastCharsets(n.Expr)
	case *ast.BinaryExpr:
		r.resolveCastCharsets(n.Left)
		r.resolveCastCharsets(n.Right)
	case *ast.UnaryExpr:
		r.resolveCastCharsets(n.Operand)
	case *ast.ParenExpr:
		r.resolveCastCharsets(n.Expr)
	case *ast.QuantifiedExpr:
		r.resolveCastCharsets(n.Expr)
	case *ast.OdbcEscapeExpr:
		r.resolveCastCharsets(n.Expr)
	case *ast.LambdaExpr:
		r.resolveCastCharsets(n.Body)
	case *ast.ResTarget:
		r.resolveCastCharsets(n.Val)
	case *ast.GroupingSet:
		for _, item := range n.Items {
			r.resolveCastCharsets(item)
		}
	case *ast.FuncCallExpr:
		for _, arg := range n.Args {
			r.resolveCastCharsets(arg)
		}
	case *ast.ExtractExpr:
		r.resolveCastCharsets(n.Expr)
	case *ast.WeightStringExpr:
		r.resolveCastCharsets(n.Expr)
	case *ast.CaseExpr:
		r.resolveCastCharsets(n.Operand)
		for _, w := range n.Whens {
			r.resolveCastCharsets(w.Cond)
			r.resolveCastCharsets(w.Result)
		}
		r.resolveCastCharsets(n.Default)
	}
}

// resolveCastCharset sets the charset on a CAST/CONVERT DataType for CHAR types.
// MySQL adds "charset <db_default>" when no charset is explicitly specified.
// The resolver uses DefaultCharset (from the catalog's database charset).
func (r *Resolver) resolveCastCharset(dt *ast.DataType) {
	if dt == nil {
		return
	}
	name := strings.ToLower(dt.Name)
	if name == "char" && dt.Charset == "" {
		charset := r.DefaultCharset
		if charset == "" {
			charset = "utf8mb4"
		}
		dt.Charset = charset
	}
}

// withCTELookup returns a TableLookup function that first checks CTE virtual tables,
// then falls back to the given fallback lookup.
// We capture fallback by value (not r.Lookup) to avoid infinite recursion when
// r.Lookup is later overwritten to point at the returned function itself.
func (r *Resolver) withCTELookup(cteTables map[string]*ResolverTable) TableLookup {
	fallback := r.Lookup // capture current value, not a reference to r.Lookup
	return func(tableName string) *ResolverTable {
		key := strings.ToLower(tableName)
		if vt, ok := cteTables[key]; ok {
			return vt
		}
		if fallback != nil {
			return fallback(tableName)
		}
		return nil
	}
}

// collectSetOpCTEs returns the WITH clause of a set-operation query expression.
// The parser attaches a query-expression-level WITH to the set-op ROOT node, so
// both operands can see it (matching MySQL, where WITH applies to the whole
// UNION). A parenthesized operand's own WITH lives inside its parens and is
// resolved when that operand is recursed into.
func collectSetOpCTEs(stmt *ast.SelectStmt) []*ast.CommonTableExpr {
	if len(stmt.CTEs) > 0 {
		return stmt.CTEs
	}
	return nil
}

// buildCTEVirtualTableFromSelect constructs a ResolverTable from a specific SELECT branch.
// Used for recursive CTEs where we need to build the virtual table from the non-recursive
// (left) branch before resolving the recursive (right) branch.
func buildCTEVirtualTableFromSelect(cteName string, cteColumns []string, sel *ast.SelectStmt) *ResolverTable {
	if sel == nil {
		return nil
	}

	// If the CTE has an explicit column list, use those names
	if len(cteColumns) > 0 {
		cols := make([]ResolverColumn, len(cteColumns))
		for i, name := range cteColumns {
			cols[i] = ResolverColumn{Name: name, Position: i + 1}
		}
		return &ResolverTable{Name: cteName, Columns: cols}
	}

	// Resolve to the leftmost output SELECT (unwrap parens, walk set-op left arms).
	sel = ast.LeftmostQueryLeaf(sel)

	var cols []ResolverColumn
	for i, target := range sel.TargetList {
		name := cteColumnName(target, i+1)
		cols = append(cols, ResolverColumn{Name: name, Position: i + 1})
	}
	if len(cols) == 0 {
		return nil
	}
	return &ResolverTable{Name: cteName, Columns: cols}
}

// buildCTEVirtualTable constructs a ResolverTable from a CTE's SELECT target list.
// This allows the main query to resolve column references to CTE columns.
func buildCTEVirtualTable(cte *ast.CommonTableExpr) *ResolverTable {
	if cte.Select == nil {
		return nil
	}

	// If the CTE has an explicit column list, use those names
	if len(cte.Columns) > 0 {
		cols := make([]ResolverColumn, len(cte.Columns))
		for i, name := range cte.Columns {
			cols[i] = ResolverColumn{Name: name, Position: i + 1}
		}
		return &ResolverTable{Name: cte.Name, Columns: cols}
	}

	// Otherwise, derive columns from the CTE's SELECT target list
	sel := cte.Select
	// Resolve to the leftmost output SELECT (unwrap parens, walk set-op left arms).
	sel = ast.LeftmostQueryLeaf(sel)

	var cols []ResolverColumn
	for i, target := range sel.TargetList {
		name := cteColumnName(target, i+1)
		cols = append(cols, ResolverColumn{Name: name, Position: i + 1})
	}
	if len(cols) == 0 {
		return nil
	}
	return &ResolverTable{Name: cte.Name, Columns: cols}
}

// cteColumnName extracts the column name from a target list entry.
// Uses alias if present, otherwise column ref name, otherwise positional name.
func cteColumnName(target ast.ExprNode, position int) string {
	if rt, ok := target.(*ast.ResTarget); ok {
		if rt.Name != "" {
			return rt.Name
		}
		if col, ok := rt.Val.(*ast.ColumnRef); ok {
			return col.Column
		}
		return fmt.Sprintf("Name_exp_%d", position)
	}
	if col, ok := target.(*ast.ColumnRef); ok {
		return col.Column
	}
	return fmt.Sprintf("Name_exp_%d", position)
}

// buildDerivedVirtualTable constructs a ResolverTable from a derived table's SELECT target list.
// This allows the outer query to resolve column references to derived table columns.
func buildDerivedVirtualTable(sub *ast.SubqueryExpr) *ResolverTable {
	if sub.Select == nil || sub.Alias == "" {
		return nil
	}

	sel := sub.Select
	// Resolve to the leftmost output SELECT (unwrap parens, walk set-op left arms).
	sel = ast.LeftmostQueryLeaf(sel)

	var cols []ResolverColumn
	for i, target := range sel.TargetList {
		name := cteColumnName(target, i+1)
		cols = append(cols, ResolverColumn{Name: name, Position: i + 1})
	}
	if len(cols) == 0 {
		return nil
	}
	return &ResolverTable{Name: sub.Alias, Columns: cols}
}

// AmbiguousColumnError is returned when a column reference matches multiple tables.
type AmbiguousColumnError struct {
	Column string
	Tables []string
}

func (e *AmbiguousColumnError) Error() string {
	return fmt.Sprintf("column %q is ambiguous, found in tables: %s", e.Column, strings.Join(e.Tables, ", "))
}

// tableFunctionArgumentName is the output name a table function takes from an
// argument: a column's name, and "" for an expression that has none.
func tableFunctionArgumentName(arg ast.ExprNode) string {
	if col, ok := arg.(*ast.ColumnRef); ok {
		return col.Column
	}
	return ""
}

// selectHasUnknownColumns reports whether a query reads a relation whose columns
// are known only when it runs, directly or through a derived table.
func selectHasUnknownColumns(sel *ast.SelectStmt) bool {
	if sel == nil {
		return false
	}
	return itemHasUnknownColumnsInList(sel.From)
}

func itemHasUnknownColumnsInList(items []ast.TableExpr) bool {
	for _, te := range items {
		if itemHasUnknownColumns(te) {
			return true
		}
	}
	return false
}
