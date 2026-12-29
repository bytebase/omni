package analysis

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oracle/ast"
)

// routineDatabase is a Database that also knows its functions and packages,
// which a table function's name resolves through. Without it the name is taken
// as written.
type routineDatabase interface {
	HasFunction(name string) bool
	HasPackage(name string) bool
}

// collectionFunctions are Oracle's own functions that return the collection,
// or one of the collections, they are given. A function of a schema cannot
// take one of these names unqualified.
var collectionFunctions = map[string]bool{
	"COALESCE":                     true,
	"NULLIF":                       true,
	"NVL":                          true,
	"NVL2":                         true,
	"POWERMULTISET":                true,
	"POWERMULTISET_BY_CARDINALITY": true,
	"SET":                          true,
}

// systemCollectionTypes are the collection types of SYS that every user may
// construct, which hold what they are given and read nothing.
var systemCollectionTypes = map[string]bool{
	"DBMS_DEBUG_VC2COLL": true,
	"ODCIBFILELIST":      true,
	"ODCIDATELIST":       true,
	"ODCIGRANULELIST":    true,
	"ODCINUMBERLIST":     true,
	"ODCINUMBERLIST2":    true,
	"ODCIRAWLIST":        true,
	"ODCIRIDLIST":        true,
	"ODCIVARCHAR2LIST":   true,
}

// tableFunctions returns the table functions root reads rows from, as
// resources named like its tables, a package's function FN as PKG.FN, and the
// tables it passes them, which a SQL macro and a polymorphic table function
// read. What a function itself reads is not known here.
func (q *querySpanExtractor) tableFunctions(root ast.Node) (functions []analysis.ColumnResource, arguments []accessResource) {
	c := &tableFunctionCollector{q: q, lookups: maxColumnLookups}
	c.visit(root, &queryScope{})
	return c.functions, c.arguments
}

type tableFunctionCollector struct {
	q         *querySpanExtractor
	functions []analysis.ColumnResource
	arguments []accessResource
	// lookups bounds the FROM items the column lookups go through, which WITH
	// elements over each other multiply.
	lookups int
}

const maxColumnLookups = 10000

// queryScope is what a name in a query may mean before it is an object of a
// schema.
type queryScope struct {
	outer *queryScope
	// items are the FROM items of the query read so far, whose columns a table
	// function's arguments can name.
	items []ast.TableExpr
	// elements are the WITH elements, of the enclosing queries too, innermost
	// last.
	elements []*ast.CTE
	// functions are the names of those the statement's WITH clause declares.
	functions []string
	// variables is set in PL/SQL, whose variables a name may be.
	variables bool
}

// isolated is the scope of an inline view or a WITH element in s, which sees
// no column of the query around it.
func (s *queryScope) isolated() *queryScope {
	return &queryScope{elements: s.elements, functions: s.functions, variables: s.variables}
}

// inner is the scope of a query inside s, which sees the columns around it.
func (s *queryScope) inner() *queryScope {
	scope := s.isolated()
	scope.outer = s
	return scope
}

// element returns the index of the WITH element an unqualified name means, or
// -1.
func (s *queryScope) element(name string) int {
	for i := len(s.elements) - 1; i >= 0; i-- {
		if s.elements[i].Name == name {
			return i
		}
	}
	return -1
}

// visit collects the table functions under root, which is in scope s.
func (c *tableFunctionCollector) visit(root ast.Node, s *queryScope) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			c.visitQuery(n, s)
			return false
		case *ast.UpdateStmt:
			c.visitWrite(n, n.Target, n.FromClause, listItems(n.FromClause), s)
			return false
		case *ast.DeleteStmt:
			c.visitWrite(n, n.Target, n.FromClause, listItems(n.FromClause), s)
			return false
		case *ast.MergeStmt:
			source := n.Source
			if table, ok := source.(*ast.TableRef); ok && n.SourceAlias != nil {
				source = &ast.TableRef{Name: table.Name, Alias: n.SourceAlias, Dblink: table.Dblink}
			}
			c.visitWrite(n, &ast.TableRef{Name: n.Target, Alias: n.TargetAlias}, n.Source, []ast.Node{source}, s)
			return false
		case *ast.SubqueryRef:
			c.visit(n.Subquery, s.isolated())
			return false
		case *ast.TableCollectionExpr:
			c.collect(n, s)
			// Its other fields hold the same expression again.
			c.visit(n.Expr, s)
			return false
		case *ast.PLSQLBlock, *ast.CreateFunctionStmt, *ast.CreateProcedureStmt, *ast.CreatePackageStmt, *ast.CreateTriggerStmt, *ast.CreateTypeStmt:
			if !s.variables {
				c.visit(n, &queryScope{variables: true})
				return false
			}
		default:
		}
		return true
	})
}

func (c *tableFunctionCollector) visitQuery(query *ast.SelectStmt, outer *queryScope) {
	s := outer.inner()
	if with := query.WithClause; with != nil {
		// A declared function sees no element, and calls none of the others in
		// a query of its own.
		for _, declaration := range listItems(with.PLSQLDeclarations) {
			c.visit(declaration, &queryScope{variables: true})
			if function, ok := declaration.(*ast.CreateFunctionStmt); ok && function.Name != nil {
				s.functions = append(s.functions, function.Name.Name)
			}
		}
		s.elements = slices.Clone(s.elements)
		for _, item := range listItems(with.CTEs) {
			if element, ok := item.(*ast.CTE); ok {
				s.elements = append(s.elements, element)
				c.visit(element, s.isolated())
			}
		}
	}
	for _, branch := range []*ast.SelectStmt{query.Larg, query.Rarg} {
		if branch != nil {
			c.visitQuery(branch, &queryScope{outer: outer, elements: s.elements, functions: s.functions, variables: s.variables})
		}
	}
	for _, item := range listItems(query.FromClause) {
		c.visitItem(item, s)
	}
	ast.Inspect(query, func(n ast.Node) bool {
		switch n {
		case ast.Node(query):
			return true
		case ast.Node(query.WithClause), ast.Node(query.FromClause), ast.Node(query.Larg), ast.Node(query.Rarg):
		default:
			c.visit(n, s)
		}
		return false
	})
}

// visitWrite visits an UPDATE, DELETE or MERGE in scope outer. The items of its
// clause from do not see target's columns, and the rest of it sees both.
func (c *tableFunctionCollector) visitWrite(stmt ast.Node, target ast.TableExpr, from ast.Node, items []ast.Node, outer *queryScope) {
	s := outer.inner()
	for _, item := range items {
		c.visitItem(item, s)
	}
	s.items = append(s.items, target)
	ast.Inspect(stmt, func(n ast.Node) bool {
		if n != stmt && n != from {
			c.visit(n, s)
		}
		return n == stmt
	})
}

// visitItem visits one item of s's FROM clause and adds it to those the next
// ones see.
func (c *tableFunctionCollector) visitItem(item ast.Node, s *queryScope) {
	if join, ok := item.(*ast.JoinClause); ok {
		c.visitItem(join.Left, s)
		right, ok := join.Right.(*ast.SubqueryRef)
		if ok && (join.Type == ast.JOIN_CROSS_APPLY || join.Type == ast.JOIN_OUTER_APPLY) {
			// APPLY's right operand sees the left one.
			c.visit(right.Subquery, s)
			s.items = append(s.items, right)
		} else {
			c.visitItem(join.Right, s)
		}
		ast.Inspect(join, func(n ast.Node) bool {
			if n != join && n != join.Left && n != join.Right {
				c.visit(n, s)
			}
			return n == join
		})
		return
	}
	c.visit(item, s)
	if item, ok := item.(ast.TableExpr); ok {
		s.items = append(s.items, item)
	}
}

// collect adds what the FROM item source, in scope s, reads its rows from.
func (c *tableFunctionCollector) collect(source *ast.TableCollectionExpr, s *queryScope) {
	if !isOnly(source) {
		c.collectCollection(source.Expr, s)
		return
	}
	for _, arg := range listItems(source.FunctionCall.Args) {
		if name, ok := arg.(*ast.ColumnRef); ok {
			c.addArgument(name)
		}
	}
}

// isOnly reports whether source is ONLY (view), which reads the view without
// its subviews. The parser reads it as the call of a function without TABLE.
func isOnly(source *ast.TableCollectionExpr) bool {
	call := source.FunctionCall
	return call != nil && call.Loc.Start == source.Loc.Start && isBuiltin(call, "ONLY")
}

func isBuiltin(call *ast.FuncCallExpr, name string) bool {
	return call.FuncName != nil && call.FuncName.Schema == "" && call.FuncName.DBLink == "" && call.FuncName.Name == name
}

// collectCollection adds the functions that make the collection expr.
func (c *tableFunctionCollector) collectCollection(expr ast.ExprNode, s *queryScope) {
	switch expr := expr.(type) {
	case *ast.FuncCallExpr:
		c.collectCall(expr, s)
	case *ast.ColumnRef:
		// TABLE(fn) calls fn as TABLE(fn()) does, and TABLE(t.c) reads the
		// nested table in a column.
		if !s.variables && !c.isColumn(expr, s) {
			qualifier := expr.Table
			if expr.Schema != "" {
				qualifier = expr.Schema + "." + qualifier
			}
			c.addFunction(&ast.ObjectName{Schema: qualifier, Name: expr.Column}, s)
		}
	case *ast.ParenExpr:
		c.collectCollection(expr.Expr, s)
	case *ast.CastExpr:
		c.collectCollection(expr.Arg, s)
	case *ast.TreatExpr:
		c.collectCollection(expr.Expr, s)
	case *ast.FieldAccessExpr:
		c.collectCollection(expr.Expr, s)
	case *ast.MultisetExpr:
		c.collectCollection(expr.Left, s)
		c.collectCollection(expr.Right, s)
	case *ast.CaseExpr:
		for _, when := range listItems(expr.Whens) {
			if when, ok := when.(*ast.CaseWhen); ok {
				c.collectCollection(when.Result, s)
			}
		}
		c.collectCollection(expr.Default, s)
	case *ast.DecodeExpr:
		for _, pair := range listItems(expr.Pairs) {
			if pair, ok := pair.(*ast.DecodePair); ok {
				c.collectCollection(pair.Result, s)
			}
		}
		c.collectCollection(expr.Default, s)
	default:
		// A subquery's tables are the statement's, and a bind variable holds
		// what its caller read.
	}
}

func (c *tableFunctionCollector) collectCall(call *ast.FuncCallExpr, s *queryScope) {
	name := call.FuncName
	switch {
	case name == nil:
	case name.Schema == "" && collectionFunctions[name.Name]:
		for _, arg := range listItems(call.Args) {
			if arg, ok := arg.(ast.ExprNode); ok {
				c.collectCollection(arg, s)
			}
		}
	// XMLSEQUENCE is Oracle's own function over an XML value or a cursor.
	case isBuiltin(call, "XMLSEQUENCE"), name.Schema == "SYS" && systemCollectionTypes[name.Name]:
	default:
		c.addFunction(name, s)
		for _, arg := range listItems(call.Args) {
			c.collectArgument(arg, s)
		}
	}
}

// addFunction adds the function name calls in scope s, unless the statement's own
// WITH clause declares it.
func (c *tableFunctionCollector) addFunction(name *ast.ObjectName, s *queryScope) {
	if name.Schema == "" && name.DBLink == "" && slices.Contains(s.functions, name.Name) {
		return
	}
	c.functions = append(c.functions, c.q.functionResource(name))
}

// collectArgument adds the table a table function's argument names. Oracle
// reads a name as a column of the FROM items before the function first, as a
// WITH element next, and as a table last, so a name it cannot tell from a
// table counts as one.
func (c *tableFunctionCollector) collectArgument(arg ast.Node, s *queryScope) {
	switch arg := arg.(type) {
	case *ast.NamedArgExpr:
		c.collectArgument(arg.Expr, s)
	case *ast.ParenExpr:
		c.collectArgument(arg.Expr, s)
	case *ast.ColumnRef:
		if s.variables || arg.Schema != "" || arg.Column == "*" || c.isColumn(arg, s) || arg.Table == "" && s.element(arg.Column) >= 0 {
			return
		}
		c.addArgument(arg)
	default:
	}
}

// addArgument adds the table or view name names, unless it is a function of the
// current schema, called without parentheses. PKG.FN counts as a table: Oracle
// reads the table of a schema named like a package first.
func (c *tableFunctionCollector) addArgument(name *ast.ColumnRef) {
	table := accessResource{Database: name.Table, Table: name.Column}
	if name.Table == "" {
		table.Database, table.Unqualified = c.q.defaultDatabase, true
		if routines := c.q.routines(); routines != nil && routines.HasFunction(name.Column) && !c.q.existsTableMetadata(table) {
			return
		}
	}
	c.arguments = append(c.arguments, table)
}

// isColumn reports whether name is known to be a column, or an attribute of
// one, of a FROM item in scope s.
func (c *tableFunctionCollector) isColumn(name *ast.ColumnRef, s *queryScope) bool {
	for ; s != nil; s = s.outer {
		for _, item := range s.items {
			schema, itemName := itemName(item)
			switch {
			case name.Table == "":
				if c.hasColumn(item, name.Column, s) {
					return true
				}
			case name.Schema == "" || name.Schema == schema:
				if name.Table == itemName && c.hasColumn(item, name.Column, s) {
					return true
				}
			// alias.column.attribute
			case name.Schema == itemName:
				if c.hasColumn(item, name.Table, s) {
					return true
				}
			default:
			}
		}
	}
	return false
}

// itemName is the name a FROM item's columns are qualified with, and the
// schema when that is a table's own name.
func itemName(item ast.TableExpr) (schema, name string) {
	var alias *ast.Alias
	switch item := item.(type) {
	case *ast.TableRef:
		if item.Alias == nil && item.Name != nil {
			return item.Name.Schema, item.Name.Name
		}
		alias = item.Alias
	case *ast.SubqueryRef:
		alias = item.Alias
	case *ast.LateralRef:
		alias = item.Alias
	case *ast.XmlTableRef:
		alias = item.Alias
	case *ast.JsonTableRef:
		alias = item.Alias
	case *ast.TableCollectionExpr:
		alias = item.Alias
	case *ast.PivotClause:
		alias = item.Alias
	case *ast.UnpivotClause:
		alias = item.Alias
	case *ast.MatchRecognizeClause:
		alias = item.Alias
	case *ast.ContainersExpr:
		alias = item.Alias
	case *ast.InlineExternalTable:
		alias = item.Alias
	case *ast.InlineAnalyticView:
		alias = item.Alias
	default:
	}
	if alias == nil {
		return "", ""
	}
	return "", alias.Name
}

// hasColumn reports whether item is known to have the column name, from the
// catalog or the query's own text.
func (c *tableFunctionCollector) hasColumn(item ast.TableExpr, name string, s *queryScope) bool {
	if c.lookups--; c.lookups < 0 {
		return false
	}
	switch item := item.(type) {
	case *ast.TableRef:
		if item.Name == nil {
			return false
		}
		if link := tableLink(item); item.Name.Schema != "" || link != "" || s.element(item.Name.Name) < 0 {
			return c.tableHasColumn(accessResource{Database: item.Name.Schema, Table: item.Name.Name, LinkedServer: link}, name)
		}
		i := s.element(item.Name.Name)
		element := s.elements[i]
		if element.Search != nil && element.Search.SetColumn == name || element.Cycle != nil && element.Cycle.SetColumn == name {
			return true
		}
		if element.Columns != nil {
			return slices.Contains(stringList(element.Columns), name)
		}
		if element.SubAV != nil {
			return c.analyticViewHasColumn(element.SubAV, name)
		}
		return c.queryHasColumn(element.Query, name, &queryScope{elements: s.elements[:i]})
	case *ast.SubqueryRef:
		return c.queryHasColumn(item.Subquery, name, s)
	case *ast.LateralRef:
		return c.queryHasColumn(item.Subquery, name, s)
	case *ast.JoinClause:
		return c.hasColumn(item.Left, name, s) || c.hasColumn(item.Right, name, s)
	case *ast.XmlTableRef:
		return slices.ContainsFunc(listItems(item.Columns), func(column ast.Node) bool {
			named, ok := column.(*ast.XmlTableColumn)
			return ok && named.Name == name
		})
	case *ast.JsonTableRef:
		return slices.ContainsFunc(extractJSONTableColumns(item.Columns, nil), func(column analysis.QuerySpanResult) bool { return column.Name == name })
	case *ast.TableCollectionExpr:
		return name == "COLUMN_VALUE"
	case *ast.ContainersExpr:
		return name == "CON_ID" || c.tableHasColumn(accessResource{Database: item.Name.Schema, Table: item.Name.Name}, name)
	case *ast.InlineExternalTable:
		return slices.ContainsFunc(extractInlineExternalTable(item).GetQuerySpanResult(), func(column analysis.QuerySpanResult) bool { return column.Name == name })
	case *ast.InlineAnalyticView:
		return c.analyticViewHasColumn(item.Clause, name)
	// Each of these puts its own columns in the place of those it reads from
	// its source, whose names mean no column of the item any more.
	case *ast.PivotClause:
		for _, in := range listItems(item.InItems) {
			for _, aggregate := range listItems(item.Aggregates) {
				in, ok1 := in.(*ast.PivotInItem)
				aggregate, ok2 := aggregate.(*ast.PivotAggregate)
				if ok1 && ok2 && pivotColumnName(pivotInItemName(c.q, in), aggregate.Alias, 0) == name {
					return true
				}
			}
		}
		return !namesColumn(name, item.ForColumns, item.Aggregates) && c.hasColumn(item.Source, name, s)
	case *ast.UnpivotClause:
		if namesColumn(name, item.ValueColumns, item.PivotColumn) {
			return true
		}
		return !namesColumn(name, item.InputMappings) && c.hasColumn(item.Source, name, s)
	case *ast.MatchRecognizeClause:
		for _, measure := range listItems(item.Measures) {
			if measure, ok := measure.(*ast.ResTarget); ok && measure.Name == name {
				return true
			}
		}
		return (namesColumn(name, item.PartitionBy) || strings.HasPrefix(item.RowsPerMatch, "ALL ROWS PER MATCH")) &&
			c.hasColumn(item.Source, name, s)
	default:
		return false
	}
}

// namesColumn reports whether nodes hold a reference to a column name.
func namesColumn(name string, nodes ...ast.Node) bool {
	found := false
	for _, node := range nodes {
		if list, ok := node.(*ast.List); ok && list == nil {
			continue
		}
		ast.Inspect(node, func(n ast.Node) bool {
			column, ok := n.(*ast.ColumnRef)
			found = found || ok && column.Column == name
			return !found
		})
	}
	return found
}

// analyticViewHasColumn reports whether the analytic view clause derives is
// known to have the column name, from the one it reads or as a measure it adds.
func (c *tableFunctionCollector) analyticViewHasColumn(clause *ast.SubAVClause, name string) bool {
	for _, option := range listItems(clause.Options) {
		option, ok := option.(*ast.DDLOption)
		if !ok || option.Key != "ADD MEASURES" {
			continue
		}
		for _, measure := range listItems(option.Items) {
			if measure, ok := measure.(*ast.ResTarget); ok && measure.Name == name {
				return true
			}
		}
	}
	return c.tableHasColumn(accessResource{Database: clause.Using.Schema, Table: clause.Using.Name}, name)
}

func (c *tableFunctionCollector) tableHasColumn(table accessResource, name string) bool {
	if table.Database == "" && table.LinkedServer == "" {
		table.Database, table.Unqualified = c.q.defaultDatabase, true
	}
	resolved, err := c.q.resolveAccessTable(table)
	if err != nil || resolved.database == nil {
		return false
	}
	// Every table has these beside its own columns.
	if name == "ROWID" || name == "ORA_ROWSCN" {
		return true
	}
	key := resolved.column.Table
	columns := resolved.database.GetTable(key).GetColumns()
	columns = append(columns[:len(columns):len(columns)], resolved.database.GetExternalTable(key).GetColumns()...)
	columns = append(columns, resolved.database.GetView(key).GetColumns()...)
	columns = append(columns, resolved.database.GetMaterializedView(key).GetColumns()...)
	for _, column := range columns {
		if column.GetName() == name {
			return true
		}
	}
	return false
}

// queryHasColumn reports whether query, in scope s, is known to return a
// column name.
func (c *tableFunctionCollector) queryHasColumn(query ast.StmtNode, name string, s *queryScope) bool {
	sel, ok := query.(*ast.SelectStmt)
	if !ok {
		return false
	}
	inner := &queryScope{elements: slices.Clone(s.elements)}
	if sel.WithClause != nil {
		for _, item := range listItems(sel.WithClause.CTEs) {
			if element, ok := item.(*ast.CTE); ok {
				inner.elements = append(inner.elements, element)
			}
		}
	}
	if sel.Larg != nil {
		return c.queryHasColumn(sel.Larg, name, inner)
	}
	for _, item := range listItems(sel.TargetList) {
		target, ok := item.(*ast.ResTarget)
		if !ok {
			continue
		}
		column, _ := target.Expr.(*ast.ColumnRef)
		switch {
		case target.Name != "":
			if target.Name == name {
				return true
			}
		case isStar(target.Expr) || column != nil && column.Column == "*":
			for _, item := range fromItems(listItems(sel.FromClause)) {
				if _, itemName := itemName(item); column != nil && column.Table != itemName {
					continue
				}
				if c.hasColumn(item, name, inner) {
					return true
				}
			}
		case column != nil && column.Column == name:
			return true
		default:
		}
	}
	return false
}

// fromItems returns the items of a FROM clause, each join's operands in its
// place.
func fromItems(nodes []ast.Node) []ast.TableExpr {
	var items []ast.TableExpr
	for _, node := range nodes {
		if join, ok := node.(*ast.JoinClause); ok {
			items = append(items, fromItems([]ast.Node{join.Left, join.Right})...)
		} else if item, ok := node.(ast.TableExpr); ok {
			items = append(items, item)
		}
	}
	return items
}

// routines is the current schema's functions and packages, or nil when the
// catalog does not know them.
func (q *querySpanExtractor) routines() routineDatabase {
	database, err := q.getDatabaseMetadata(q.defaultDatabase)
	if err != nil {
		return nil
	}
	routines, _ := database.(routineDatabase)
	return routines
}

// functionResource names the function name calls as a table is named: FN of a
// schema, or PKG.FN of one for a package's function. Oracle reads the first
// part of a name as an object of the current schema, then as a public synonym,
// then as a schema, whose object may be a synonym too.
func (q *querySpanExtractor) functionResource(name *ast.ObjectName) analysis.ColumnResource {
	schema, pkg, qualified := strings.Cut(name.Schema, ".")
	if name.DBLink != "" {
		written := accessResource{Database: schema, Table: name.Name, LinkedServer: name.DBLink}
		if qualified {
			written.Table = pkg + "." + name.Name
		}
		if column, err := q.linkedAccessColumn(written); err == nil {
			return column
		}
		return analysis.ColumnResource{Server: name.DBLink, Database: written.Database, Table: written.Table}
	}
	// target returns member of what an object of a schema stands for, and
	// whether the object is a synonym.
	target := func(object accessResource, member string) (analysis.ColumnResource, bool) {
		written := analysis.ColumnResource{Database: object.Database, Table: object.Table + member}
		source, stands, err := q.followSynonyms(object)
		if err != nil || stands.column == source.column {
			return written, false
		}
		stands.column.Table += member
		return stands.column, true
	}
	routines := q.routines()
	member := "." + name.Name
	switch {
	case qualified:
		column, _ := target(accessResource{Database: schema, Table: pkg}, member)
		return column
	case schema == "":
		if routines != nil && routines.HasFunction(name.Name) {
			return analysis.ColumnResource{Database: q.defaultDatabase, Table: name.Name}
		}
		column, _ := target(accessResource{Database: q.defaultDatabase, Table: name.Name, Unqualified: true}, "")
		return column
	case routines != nil && routines.HasPackage(schema):
		return analysis.ColumnResource{Database: q.defaultDatabase, Table: schema + member}
	default:
		if column, synonym := target(accessResource{Database: q.defaultDatabase, Table: schema, Unqualified: true}, member); synonym {
			return column
		}
		column, _ := target(accessResource{Database: schema, Table: name.Name}, "")
		return column
	}
}
