package analysis

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oracle/ast"
	"github.com/bytebase/omni/oracle/parser"
)

// routineName is a function's name as written: name, owner.name, where owner is
// a schema or a package, or owner.pkg.name.
type routineName struct {
	owner, pkg, name, link string
}

// first is the first part of the name.
func (n routineName) first() string {
	return cmp.Or(n.owner, n.name)
}

// columnRoutine is column as the name of a function called without parentheses.
func columnRoutine(column *ast.ColumnRef) routineName {
	if column.Schema != "" {
		return routineName{owner: column.Schema, pkg: column.Table, name: column.Column}
	}
	return routineName{owner: column.Table, name: column.Column}
}

// calledRoutine is the name a call calls. The parser joins owner and pkg with
// the dot a quoted one may hold, so the text tells where owner ends.
func (q *querySpanExtractor) calledRoutine(name *ast.ObjectName) routineName {
	routine := routineName{owner: name.Schema, name: name.Name, link: name.DBLink}
	if !strings.Contains(name.Schema, ".") {
		return routine
	}
	owner := parser.NewLexerRange(q.source, name.Loc.Start, name.Loc.End).NextToken().Str
	if owner == name.Schema {
		return routine
	}
	pkg, ok := strings.CutPrefix(name.Schema, owner+".")
	if !ok {
		owner, pkg, _ = strings.Cut(name.Schema, ".")
	}
	routine.owner, routine.pkg = owner, pkg
	return routine
}

// routineDatabase is a Database that also knows its functions and packages,
// which a table function's name resolves through. Without it the name is taken
// as written.
type routineDatabase interface {
	HasFunction(name string) bool
	HasPackage(name string) bool
}

type noRoutines struct{}

func (noRoutines) HasFunction(string) bool { return false }
func (noRoutines) HasPackage(string) bool  { return false }

// collectionFunctions are Oracle's own functions that return the collection,
// or one of the collections, they are given, with the positions [from, to) of
// those among their arguments. A function of a schema cannot take one of these
// names unqualified.
var collectionFunctions = map[string]struct{ from, to int }{
	"COALESCE":                     {0, math.MaxInt},
	"NULLIF":                       {0, 1},
	"NVL":                          {0, 2},
	"NVL2":                         {1, 3},
	"POWERMULTISET":                {0, 1},
	"POWERMULTISET_BY_CARDINALITY": {0, 1},
	"SET":                          {0, 1},
}

// rowFunctions are Oracle's own functions that make rows of a value or of a
// cursor, unless a function of the schema has the name.
var rowFunctions = map[string]bool{
	"JSON_VALUE":    true,
	"VECTOR_CHUNKS": true,
	"XMLSEQUENCE":   true,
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
// read. What a function itself reads is not known here. conditional is set when
// the rows depend on more than constants: on the arguments of a call, or on
// what CASE and DECODE choose by.
func (q *querySpanExtractor) tableFunctions(root ast.Node) (functions []analysis.ColumnResource, arguments []accessResource, conditional bool) {
	c := &tableFunctionCollector{q: q, lookups: maxColumnLookups, names: map[*ast.ResTarget]string{}, followed: map[itemColumn]bool{}}
	c.visit(root, &queryScope{})
	return c.functions, c.arguments, c.conditional
}

type tableFunctionCollector struct {
	q           *querySpanExtractor
	functions   []analysis.ColumnResource
	arguments   []accessResource
	conditional bool
	// lookups bounds the FROM items the column lookups go through, which WITH
	// elements over each other multiply.
	lookups int
	// names caches outputName, and followed the columns collectColumn has seen.
	names    map[*ast.ResTarget]string
	followed map[itemColumn]bool
}

const maxColumnLookups = 10000

// itemColumn is a column of a FROM item.
type itemColumn struct {
	item   ast.TableExpr
	column outputColumn
}

// outputColumn is a column a query returns: the one called name or, without a
// name, the one at position, where -1 is any of them.
type outputColumn struct {
	name     string
	position int
}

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
	// variables is set in PL/SQL, where a name the catalog does not know is a
	// variable, and declared are the names of those declared so far, which hide
	// what the catalog knows.
	variables bool
	declared  []string
	// expressions is set in a select list, where no name is a table.
	expressions bool
}

// isolated is the scope of an inline view in s, which sees the queries around
// the one of s and no column of that one.
func (s *queryScope) isolated() *queryScope {
	return &queryScope{outer: s.outer, elements: s.elements, functions: s.functions, variables: s.variables, declared: s.declared}
}

// inElement is the scope inside the WITH element at i, which sees no column of
// any query around it. A recursive element reads itself.
func (s *queryScope) inElement(i int) *queryScope {
	return &queryScope{elements: s.elements[:i+1], functions: s.functions, variables: s.variables, declared: s.declared}
}

// unit is the scope of a PL/SQL unit in s, whose declarations end with it.
func (s *queryScope) unit() *queryScope {
	return &queryScope{variables: true, declared: slices.Clip(s.declared)}
}

// isVariable reports whether name is a variable declared in PL/SQL, or a part
// of one.
func (s *queryScope) isVariable(name routineName) bool {
	return name.link == "" && slices.Contains(s.declared, name.first())
}

// declare adds the functions and elements of a WITH clause to s.
func (s *queryScope) declare(with *ast.WithClause) {
	if with == nil {
		return
	}
	s.functions, s.elements = slices.Clone(s.functions), slices.Clone(s.elements)
	for _, declaration := range listItems(with.PLSQLDeclarations) {
		if function, ok := declaration.(*ast.CreateFunctionStmt); ok && function.Name != nil {
			s.functions = append(s.functions, function.Name.Name)
		}
	}
	for _, item := range listItems(with.CTEs) {
		if element, ok := item.(*ast.CTE); ok {
			s.elements = append(s.elements, element)
		}
	}
}

// elementOf returns the index of the WITH element table reads, or -1.
func (s *queryScope) elementOf(table *ast.TableRef) int {
	if table.Name == nil || table.Name.Schema != "" || tableLink(table) != "" {
		return -1
	}
	return s.element(table.Name.Name)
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
		case *ast.PLSQLBlock, *ast.CreateFunctionStmt, *ast.CreateProcedureStmt, *ast.CreatePackageStmt, *ast.CreateTriggerStmt, *ast.CreateTypeStmt,
			*ast.PLSQLCursorDecl, *ast.ChoiceAssocExpr:
			c.visitInside(n, s.unit())
			return false
		case *ast.PLSQLLoop:
			loop := s.unit()
			loop.declared = append(loop.declared, n.Iterator)
			c.visitInside(n, loop)
			return false
		case *ast.PLSQLForall:
			loop := s.unit()
			loop.declared = append(loop.declared, n.Index)
			c.visitInside(n, loop)
			return false
		case *ast.PLSQLVarDecl:
			s.declared = append(s.declared, n.Name)
		case *ast.Parameter:
			s.declared = append(s.declared, n.Name)
		case *ast.PLSQLIterand:
			s.declared = append(s.declared, n.Name)
		case *ast.PLSQLTypeDecl:
			// The fields of a record type are no variables.
			return false
		default:
		}
		return true
	})
}

// visitInside visits what root holds in scope s, except the nodes left out.
func (c *tableFunctionCollector) visitInside(root ast.Node, s *queryScope, except ...ast.Node) {
	ast.Inspect(root, func(n ast.Node) bool {
		if n != root && !slices.Contains(except, n) {
			c.visit(n, s)
		}
		return n == root
	})
}

func (c *tableFunctionCollector) visitQuery(query *ast.SelectStmt, outer *queryScope) {
	s := outer.inner()
	if with := query.WithClause; with != nil {
		// A declared function sees no element, and calls none of the others in
		// a query of its own.
		for _, declaration := range listItems(with.PLSQLDeclarations) {
			c.visit(declaration, &queryScope{variables: true})
		}
		s.declare(with)
		for i := len(outer.elements); i < len(s.elements); i++ {
			c.visit(s.elements[i], s.inElement(i))
		}
	}
	for _, branch := range []*ast.SelectStmt{query.Larg, query.Rarg} {
		if branch != nil {
			c.visitQuery(branch, s.isolated())
		}
	}
	for _, item := range listItems(query.FromClause) {
		c.visitItem(item, s)
	}
	c.visitInside(query, s, query.WithClause, query.FromClause, query.Larg, query.Rarg)
}

// visitWrite visits an UPDATE, DELETE or MERGE in scope outer. The items of its
// clause from do not see target's columns, and the rest of it sees both.
func (c *tableFunctionCollector) visitWrite(stmt ast.Node, target ast.TableExpr, from ast.Node, items []ast.Node, outer *queryScope) {
	s := outer.inner()
	for _, item := range items {
		c.visitItem(item, s)
	}
	s.items = append(s.items, target)
	c.visitInside(stmt, s, from)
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
			s.items = append(s.items, &ast.LateralRef{Subquery: right.Subquery, Alias: right.Alias, Loc: right.Loc})
		} else {
			c.visitItem(join.Right, s)
		}
		c.visitInside(join, s, join.Left, join.Right)
		return
	}
	c.visit(item, s)
	if item, ok := item.(ast.TableExpr); ok {
		s.items = append(s.items, item)
	}
}

// collect adds what the FROM item source, in scope s, reads its rows from.
func (c *tableFunctionCollector) collect(source *ast.TableCollectionExpr, s *queryScope) {
	if view := onlyView(source); view != nil {
		c.addArgument(view)
		return
	}
	c.collectCollection(source.Expr, s)
}

// onlyView returns the name of the view in ONLY (view), which reads it without
// its subviews, or nil for another source. The parser reads the form as the
// call of a function without TABLE.
func onlyView(source *ast.TableCollectionExpr) *ast.ColumnRef {
	call := source.FunctionCall
	if call == nil || call.Loc.Start != source.Loc.Start || !isBuiltin(call, "ONLY") || len(listItems(call.Args)) != 1 {
		return nil
	}
	view, _ := call.Args.Items[0].(*ast.ColumnRef)
	return view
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
		if item, name, scope := c.columnItem(expr, s); item != nil {
			c.collectColumn(item, outputColumn{name: name}, scope)
			return
		}
		name := columnRoutine(expr)
		if s.isVariable(name) {
			return
		}
		if _, known := c.q.functionResource(name); known || !s.variables {
			c.addFunction(name, s)
		}
	case *ast.SubqueryExpr:
		// Its one column holds the collection, which a call in its select list
		// may make.
		c.collectOutput(expr.Subquery, outputColumn{position: -1}, s.inner())
	case *ast.ParenExpr:
		c.collectCollection(expr.Expr, s)
	case *ast.UnaryExpr:
		// PRIOR and CONNECT_BY_ROOT.
		c.collectCollection(expr.Operand, s)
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
		c.dependOn(expr.Arg)
		for _, when := range listItems(expr.Whens) {
			if when, ok := when.(*ast.CaseWhen); ok {
				c.dependOn(when.Condition)
				c.collectCollection(when.Result, s)
			}
		}
		c.collectCollection(expr.Default, s)
	case *ast.DecodeExpr:
		c.dependOn(expr.Arg)
		for _, pair := range listItems(expr.Pairs) {
			if pair, ok := pair.(*ast.DecodePair); ok {
				c.dependOn(pair.Search)
				c.collectCollection(pair.Result, s)
			}
		}
		c.collectCollection(expr.Default, s)
	default:
		// A bind variable holds what its caller read.
	}
}

// collectColumn adds the functions that make the collections in a column of
// item, which is in scope s. It follows the column into the queries of the
// statement, and not into a view, which reads what it reads on its own.
func (c *tableFunctionCollector) collectColumn(item ast.TableExpr, column outputColumn, s *queryScope) {
	key := itemColumn{item, column}
	if c.followed[key] {
		return
	}
	c.followed[key] = true
	switch item := item.(type) {
	case *ast.TableRef:
		i := s.elementOf(item)
		if i < 0 {
			return
		}
		element := s.elements[i]
		if element.Columns != nil && column.name != "" {
			column = outputColumn{position: slices.Index(stringList(element.Columns), column.name)}
		}
		c.collectOutput(element.Query, column, s.inElement(i))
	case *ast.SubqueryRef:
		c.collectOutput(item.Subquery, column, s.isolated())
	case *ast.LateralRef:
		c.collectOutput(item.Subquery, column, s.inner())
	case *ast.JoinClause:
		c.collectColumn(item.Left, column, s)
		c.collectColumn(item.Right, column, s)
	case *ast.UnpivotClause:
		c.collectColumn(item.Source, column, s)
		if column.name == "" || namesColumn(column.name, item.ValueColumns) {
			c.collectColumns(item.InputMappings, item.Source, s)
		}
	case *ast.MatchRecognizeClause:
		c.collectColumn(item.Source, column, s)
		for _, measure := range listItems(item.Measures) {
			if measure, ok := measure.(*ast.ResTarget); ok && (column.name == "" || measure.Name == column.name) {
				c.collectColumns(measure.Expr, item.Source, s)
			}
		}
	default:
		// The rest hold tables' own columns, or no collection.
	}
}

// collectColumns follows each column of source that node names.
func (c *tableFunctionCollector) collectColumns(node ast.Node, source ast.TableExpr, s *queryScope) {
	ast.Inspect(node, func(n ast.Node) bool {
		if name, ok := n.(*ast.ColumnRef); ok {
			c.collectColumn(source, outputColumn{name: name.Column}, s)
		}
		return true
	})
}

// collectOutput adds the functions that make the collections in a column query
// returns, where s is the scope of the query's own names. It returns the
// column by its position, its place in every operand of a set operator.
func (c *tableFunctionCollector) collectOutput(query ast.StmtNode, column outputColumn, s *queryScope) outputColumn {
	sel, _ := query.(*ast.SelectStmt)
	// The operands of a set operator chain through Rarg, and Larg is a
	// parenthesized one.
	for ; sel != nil; sel = sel.Rarg {
		s.declare(sel.WithClause)
		operand := s.isolated()
		if sel.Larg != nil {
			column = c.collectOutput(sel.Larg, column, operand)
			continue
		}
		operand.items, operand.expressions = fromItems(listItems(sel.FromClause)), true
		column = c.collectTarget(listItems(sel.TargetList), column, operand)
	}
	return column
}

// collectTarget does what collectOutput does for one select list.
func (c *tableFunctionCollector) collectTarget(targets []ast.Node, column outputColumn, s *queryScope) outputColumn {
	place := outputColumn{position: -1}
	starred := false
	for i, target := range targets {
		target, ok := target.(*ast.ResTarget)
		if !ok {
			continue
		}
		star, qualifier := starTarget(target)
		switch {
		case column.name != "":
			if !star && c.outputName(target) != column.name {
				continue
			}
			if !star && !starred {
				place.position = i
			}
		// A star stands for one column or more, so it moves the next ones.
		case column.position >= 0 && (column.position < i || !starred && !star && column.position > i):
			continue
		default:
		}
		if !star {
			c.collectCollection(target.Expr, s)
			continue
		}
		starred = true
		for _, item := range s.items {
			if _, name := itemName(item); qualifier == "" || qualifier == name {
				c.collectColumn(item, outputColumn{name: column.name, position: -1}, s)
			}
		}
	}
	if column.name == "" {
		return column
	}
	return place
}

// starTarget reports whether target is a star, and the name of the item whose
// columns it stands for, empty for those of all.
func starTarget(target *ast.ResTarget) (star bool, qualifier string) {
	if column, ok := target.Expr.(*ast.ColumnRef); ok && column.Column == "*" {
		return true, column.Table
	}
	return isStar(target.Expr), ""
}

// outputName is the name of the column target gives its query: its alias, the
// column it is, or its text.
func (c *tableFunctionCollector) outputName(target *ast.ResTarget) string {
	if target.Name != "" {
		return target.Name
	}
	if column, ok := target.Expr.(*ast.ColumnRef); ok {
		return column.Column
	}
	name, ok := c.names[target]
	if !ok {
		name = c.q.exprName(getExprFullLoc(target.Expr), "")
		c.names[target] = name
	}
	return name
}

func (c *tableFunctionCollector) collectCall(call *ast.FuncCallExpr, s *queryScope) {
	// COLLECT gathers what the query around it reads.
	if call.FuncName == nil || isBuiltin(call, "COLLECT") {
		return
	}
	name := c.q.calledRoutine(call.FuncName)
	if s.isVariable(name) {
		// rows(1) is an element of it.
		return
	}
	c.dependOn(listItems(call.Args)...)
	collections, own := collectionFunctions[name.name]
	function, known := c.q.functionResource(name)
	system := function.Server == "" && function.Database == "SYS"
	switch {
	case own && isBuiltin(call, name.name):
		for i, arg := range listItems(call.Args) {
			if arg, ok := arg.(ast.ExprNode); ok && i >= collections.from && i < collections.to {
				c.collectCollection(arg, s)
			}
		}
	case rowFunctions[name.name] && isBuiltin(call, name.name) && (system || !known), system && systemCollectionTypes[function.Table]:
	default:
		c.addFunction(name, s)
		// No function of SYS takes a table: DBMS_XPLAN.DISPLAY_CURSOR(s.sql_id)
		// reads a column of V$SESSION, which the catalog does not have.
		if system {
			return
		}
		for _, arg := range listItems(call.Args) {
			c.collectArgument(arg, s)
		}
	}
}

// dependOn notes that the rows depend on nodes.
func (c *tableFunctionCollector) dependOn(nodes ...ast.Node) {
	c.conditional = c.conditional || !constant(nodes...)
}

// addFunction adds the function name calls in scope s, unless the statement's own
// WITH clause declares it.
func (c *tableFunctionCollector) addFunction(name routineName, s *queryScope) {
	if name.owner == "" && name.link == "" && slices.Contains(s.functions, name.name) {
		return
	}
	function, _ := c.q.functionResource(name)
	c.functions = append(c.functions, function)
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
	case *ast.UnaryExpr:
		// Oracle drops the sign of +t, and refuses a table under any other
		// operator.
		if arg.Op == "+" {
			c.collectArgument(arg.Operand, s)
		}
	case *ast.ColumnRef:
		if s.expressions || arg.Schema != "" || arg.Column == "*" || arg.Table == "" && s.element(arg.Column) >= 0 || s.isVariable(columnRoutine(arg)) {
			return
		}
		if item, _, _ := c.columnItem(arg, s); item == nil && (!s.variables || c.q.knownTable(arg)) {
			c.addArgument(arg)
		}
	default:
	}
}

// addArgument adds the table or view name names, unless it is a function of the
// current schema, called without parentheses. PKG.FN counts as a table: Oracle
// reads the table of a schema named like a package first.
func (c *tableFunctionCollector) addArgument(name *ast.ColumnRef) {
	table := c.q.tableNamed(name)
	if table.Unqualified && c.q.routines(table.Database).HasFunction(table.Table) && !c.q.existsTableMetadata(table) {
		return
	}
	c.arguments = append(c.arguments, table)
}

// tableNamed is the table name names where it names one.
func (q *querySpanExtractor) tableNamed(name *ast.ColumnRef) accessResource {
	if name.Table == "" {
		return accessResource{Database: q.defaultDatabase, Table: name.Column, Unqualified: true}
	}
	return accessResource{Database: name.Table, Table: name.Column}
}

// knownTable reports whether the catalog has a table, a view or a synonym
// called name.
func (q *querySpanExtractor) knownTable(name *ast.ColumnRef) bool {
	written, target := q.followSynonyms(q.tableNamed(name))
	return target.database != nil || target.column != written.column
}

// columnItem returns the FROM item that name, in scope s, is known to be a
// column of, or an attribute of one, with that column's name and the item's
// scope. It is nil for a name that is not known to be one.
func (c *tableFunctionCollector) columnItem(name *ast.ColumnRef, s *queryScope) (item ast.TableExpr, column string, scope *queryScope) {
	for ; s != nil; s = s.outer {
		for _, item := range s.items {
			schema, itemName := itemName(item)
			switch {
			case name.Table == "":
				if c.hasColumn(item, name.Column, s) {
					return item, name.Column, s
				}
			case name.Schema == "" || name.Schema == schema:
				if name.Table == itemName && c.hasColumn(item, name.Column, s) {
					return item, name.Column, s
				}
			// alias.column.attribute
			case name.Schema == itemName:
				if c.hasColumn(item, name.Table, s) {
					return item, name.Table, s
				}
			default:
			}
		}
	}
	return nil, "", nil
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
		if view := onlyView(item); view != nil && item.Alias == nil {
			return view.Table, view.Column
		}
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
		i := s.elementOf(item)
		if i < 0 {
			if isDual(item.Name) {
				return name == "DUMMY"
			}
			if item.Flashback != nil && item.Flashback.IsVersions && strings.HasPrefix(name, "VERSIONS_") {
				return true
			}
			return c.tableHasColumn(accessResource{Database: item.Name.Schema, Table: item.Name.Name, LinkedServer: tableLink(item)}, name)
		}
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
		if view := onlyView(item); view != nil {
			return c.tableHasColumn(accessResource{Database: view.Table, Table: view.Column}, name)
		}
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
	resolved := c.q.resolveAccessTable(table)
	if resolved.database == nil {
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
	inner := &queryScope{elements: s.elements}
	inner.declare(sel.WithClause)
	if sel.Larg != nil {
		return c.queryHasColumn(sel.Larg, name, inner)
	}
	for _, item := range listItems(sel.TargetList) {
		target, ok := item.(*ast.ResTarget)
		if !ok {
			continue
		}
		star, qualifier := starTarget(target)
		if !star {
			if c.outputName(target) == name {
				return true
			}
			continue
		}
		// MODEL puts its own columns in the place of those of the FROM clause.
		if sel.ModelClause != nil {
			if slices.ContainsFunc(modelColumns(sel.ModelClause), func(column ast.Node) bool {
				named, ok := column.(*ast.ResTarget)
				return ok && c.outputName(named) == name
			}) {
				return true
			}
			continue
		}
		for _, item := range fromItems(listItems(sel.FromClause)) {
			if _, itemName := itemName(item); qualifier != "" && qualifier != itemName {
				continue
			}
			if c.hasColumn(item, name, inner) {
				return true
			}
		}
	}
	return false
}

// modelColumns returns the columns a MODEL clause returns, as the targets that
// name them.
func modelColumns(model *ast.ModelClause) []ast.Node {
	if model.MainModel == nil || model.MainModel.ColumnClauses == nil {
		return nil
	}
	columns := model.MainModel.ColumnClauses
	return slices.Concat(listItems(columns.PartitionBy), listItems(columns.DimensionBy), listItems(columns.Measures))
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

// routines is a schema's functions and packages, of which it has none when the
// catalog does not know them.
func (q *querySpanExtractor) routines(schema string) routineDatabase {
	if database, err := q.getDatabaseMetadata(schema); err == nil {
		if routines, ok := database.(routineDatabase); ok {
			return routines
		}
	}
	return noRoutines{}
}

// functionResource names the function name calls as a table is named: FN of a
// schema, or PKG.FN of one for a package's function. Oracle reads the first
// part of a name as an object of the current schema, then as a public synonym,
// then as a schema, whose object may be a synonym too. known is set when the
// catalog has the function, its package or a synonym of either.
func (q *querySpanExtractor) functionResource(name routineName) (function analysis.ColumnResource, known bool) {
	if name.link != "" {
		written := accessResource{Database: name.owner, Table: name.name, LinkedServer: name.link}
		if name.pkg != "" {
			written.Table = name.pkg + "." + name.name
		}
		column, _ := q.linkedAccessColumn(written)
		return column, false
	}
	// target returns member of what an object of a schema stands for, and
	// whether the object is a synonym.
	target := func(object accessResource, member string) (analysis.ColumnResource, bool) {
		written := analysis.ColumnResource{Database: object.Database, Table: object.Table + member}
		source, stands := q.followSynonyms(object)
		if stands.column == source.column {
			return written, false
		}
		stands.column.Table += member
		return stands.column, true
	}
	member := "." + name.name
	current := q.routines(q.defaultDatabase)
	switch {
	case name.pkg != "":
		column, synonym := target(accessResource{Database: name.owner, Table: name.pkg}, member)
		return column, synonym || q.routines(name.owner).HasPackage(name.pkg)
	case name.owner == "":
		if current.HasFunction(name.name) {
			return analysis.ColumnResource{Database: q.defaultDatabase, Table: name.name}, true
		}
		return target(accessResource{Database: q.defaultDatabase, Table: name.name, Unqualified: true}, "")
	case current.HasPackage(name.owner):
		return analysis.ColumnResource{Database: q.defaultDatabase, Table: name.owner + member}, true
	default:
		if column, synonym := target(accessResource{Database: q.defaultDatabase, Table: name.owner, Unqualified: true}, member); synonym {
			return column, true
		}
		column, synonym := target(accessResource{Database: name.owner, Table: name.name}, "")
		return column, synonym || q.routines(name.owner).HasFunction(name.name)
	}
}
