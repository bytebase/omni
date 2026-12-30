package analysis

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// namedSources is what a statement names where a relation goes.
type namedSources struct {
	// tables are the tables and views the statement reads or writes.
	tables []*ast.ObjectName
	// ctes are the references to a CTE of the statement.
	ctes []*ast.ObjectName
	// functions are the table functions the statement reads rows from, apart
	// from the built-in ones that read no table.
	functions []*ast.ObjectName
	// selectors are the built-in table functions it reads the rows of a query
	// or a table from that only their arguments select.
	selectors []string
	// unnamed says why the text does not name everything the statement reads,
	// or is nil.
	unnamed error
}

// sourcesOf returns what node names. A statement that defines or maintains an
// object names the tables its query reads, and not the object.
func sourcesOf(node ast.Node) *namedSources {
	sources := &namedSources{}
	ast.Walk(sourceWalker{sources: sources}, node)
	return sources
}

func (s *namedSources) addTable(name *ast.ObjectName) {
	if name != nil {
		s.tables = append(s.tables, name)
	}
}

func (s *namedSources) addUnnamed(err error) {
	if s.unnamed == nil {
		s.unnamed = err
	}
}

// addSelector adds a built-in function that selects what it reads by its
// arguments.
func (s *namedSources) addSelector(name string) {
	s.selectors = append(s.selectors, name)
	s.addUnnamed(fmt.Errorf("%s reads what its arguments select when it runs, which its text does not name", name))
}

// resolveWrittenNames replaces each name written as IDENTIFIER('...') by the
// one its string holds. It leaves one that a variable or an expression gives
// when the statement runs, and returns an error for the first of them.
func (s *namedSources) resolveWrittenNames() error {
	var unnamed error
	for _, names := range [][]*ast.ObjectName{s.tables, s.functions} {
		for i, name := range names {
			written, err := writtenName(name)
			if err != nil {
				unnamed = cmp.Or(unnamed, err)
				continue
			}
			names[i] = written
		}
	}
	return unnamed
}

// tableResources returns names as table-level resources, those without a
// database or a schema in the given ones.
func tableResources(names []*ast.ObjectName, database, schema string) analysis.ColumnSet {
	resources := make(analysis.ColumnSet, len(names))
	for _, name := range names {
		resources[tableResource(name, database, schema)] = true
	}
	return resources
}

func tableResource(name *ast.ObjectName, database, schema string) analysis.ColumnResource {
	database, schema, table := normalizeObjectName(name, database, schema)
	return analysis.ColumnResource{Database: database, Schema: schema, Table: table}
}

// sourceWalker adds to sources what the tree it walks names. It reads the
// whole tree rather than the clauses it knows of, so a clause that holds a
// subquery needs no case here.
type sourceWalker struct {
	sources *namedSources
	// ctes are the CTEs in scope, innermost first.
	ctes *cteScope
	// recursive holds the references a recursive CTE makes to itself.
	recursive map[*ast.TableRef]bool
	// results is how many statements the result pipe ran before this one,
	// whose results $1 and up read.
	results int
}

type cteScope struct {
	name  string
	outer *cteScope
}

func (w sourceWalker) Visit(node ast.Node) ast.Visitor {
	switch n := node.(type) {
	case nil:
		return nil
	case *ast.SelectStmt:
		if len(n.With) > 0 {
			w.query(n, "")
			return nil
		}
	case *ast.SetOperationStmt:
		w.query(n, "")
		return nil
	case *ast.QueryExpr:
		if n.Query != nil {
			w.query(n, "")
			return nil
		}
	case *ast.CallStmt:
		if len(n.With) > 0 {
			call := *n
			call.With = nil
			ast.Walk(w.with(n.With), &call)
			return nil
		}
	case *ast.ResultScanStmt:
		w.pipe(n)
		return nil
	case *ast.ShowStmt:
		// Its Pipe reads its result.
		w.results = 1
	case *ast.TableRef:
		w.tableRef(n)
	case *ast.InsertStmt:
		w.sources.addTable(n.Target)
	case *ast.InsertMultiStmt:
		for _, branch := range n.Branches {
			if branch != nil {
				w.sources.addTable(branch.Target)
			}
		}
	case *ast.UpdateStmt:
		w.sources.addTable(n.Target)
	case *ast.DeleteStmt:
		w.sources.addTable(n.Target)
	case *ast.MergeStmt:
		w.sources.addTable(n.Target)
	case *ast.TruncateStmt:
		w.sources.addTable(n.Name)
	case *ast.CopyIntoTableStmt:
		w.sources.addTable(n.Target)
	case *ast.CopyIntoLocationStmt:
		w.sources.addTable(n.FromTable)
	default:
	}
	return w
}

// query walks a query, the body of the CTE named self when that is not empty.
// The parser hangs a WITH clause on the leftmost SELECT of a set operation,
// and it reaches every operand unless a parenthesis closes before one.
func (w sourceWalker) query(node ast.Node, self string) {
	if query, ok := node.(*ast.QueryExpr); ok {
		inner := w.with(query.With)
		inner.query(query.Query, self)
		tail := *query
		tail.With, tail.Query = nil, nil
		ast.Walk(inner, &tail)
		return
	}
	var operations []*ast.SetOperationStmt
	for op, ok := node.(*ast.SetOperationStmt); ok; op, ok = node.(*ast.SetOperationStmt) {
		operations = append(operations, op)
		node = op.Left
	}
	inner := w
	if sel, ok := node.(*ast.SelectStmt); ok && len(sel.With) > 0 {
		inner = w.with(sel.With)
		body := *sel
		body.With = nil
		node = &body
	}
	ast.Walk(inner, node)
	for i, op := range slices.Backward(operations) {
		if op.LeftParen {
			inner = w
		}
		operand := inner
		if i == 0 && self != "" && op.Op == ast.SetOpUnion && op.All && !op.ByName {
			operand.recursive = selfReferences(op.Right, self)
		}
		ast.Walk(operand, op.Right)
	}
}

// with walks the bodies of a WITH clause and returns a walker with its CTEs in
// scope. A body sees the CTEs before it, and none after it.
//
// https://docs.snowflake.com/en/sql-reference/constructs/with
func (w sourceWalker) with(ctes []*ast.CTE) sourceWalker {
	for _, cte := range ctes {
		name := normalizeIdentifier(cte.Name)
		w.query(cte.Query, name)
		w.ctes = &cteScope{name: name, outer: w.ctes}
	}
	return w
}

// selfReferences returns the references that query, the recursive term of the
// CTE named self, makes to the CTE: those in its own FROM clause. A CTE is
// recursive with or without the RECURSIVE keyword, in the last operand of a
// UNION ALL. The documentation does not say what its name means anywhere else
// in its body, so there it counts as a table's.
//
// https://docs.snowflake.com/en/sql-reference/constructs/with
func selfReferences(query ast.Node, self string) map[*ast.TableRef]bool {
	sel, ok := query.(*ast.SelectStmt)
	if !ok {
		return nil
	}
	references := map[*ast.TableRef]bool{}
	var add func(from ast.Node)
	add = func(from ast.Node) {
		switch n := from.(type) {
		case *ast.JoinExpr:
			add(n.Left)
			add(n.Right)
		case *ast.TableRef:
			if n.Name != nil && unqualified(n.Name) && normalizeIdentifier(n.Name.Name) == self {
				references[n] = true
			}
		default:
		}
	}
	for _, from := range sel.From {
		add(from)
	}
	return references
}

func unqualified(name *ast.ObjectName) bool {
	return name.Database.IsEmpty() && name.Schema.IsEmpty()
}

// isCTE reports whether name names a CTE in scope, which takes precedence over
// a table. A qualified name never does.
//
// https://docs.snowflake.com/en/user-guide/queries-cte
func (w sourceWalker) isCTE(name *ast.ObjectName) bool {
	if !unqualified(name) {
		return false
	}
	normalized := normalizeIdentifier(name.Name)
	for scope := w.ctes; scope != nil; scope = scope.outer {
		if scope.name == normalized {
			return true
		}
	}
	return false
}

// pipe walks the statements of a result pipe in the order they run.
func (w sourceWalker) pipe(node ast.Node) {
	var queries []ast.Node
	for pipe, ok := node.(*ast.ResultScanStmt); ok; pipe, ok = node.(*ast.ResultScanStmt) {
		queries = append(queries, pipe.Query)
		node = pipe.Source
	}
	ast.Walk(w, node)
	w.results = 1
	if show, ok := node.(*ast.ShowStmt); ok && show.Pipe != nil {
		w.results++
	}
	for _, query := range slices.Backward(queries) {
		ast.Walk(w, query)
		w.results++
	}
}

func (w sourceWalker) tableRef(ref *ast.TableRef) {
	switch {
	case ref.Name != nil:
		if w.recursive[ref] || w.isCTE(ref.Name) {
			w.sources.ctes = append(w.sources.ctes, ref.Name)
		} else {
			w.sources.addTable(ref.Name)
		}
	case ref.FuncCall != nil:
		w.tableFunction(ref.FuncCall)
	case ref.DollarN != nil:
		// $1 is the result of the statement before this one in the pipe, $2 of
		// the one before that, and a statement outside a pipe has none.
		//
		// https://docs.snowflake.com/en/sql-reference/operators-flow
		if n, err := strconv.Atoi(ref.DollarN.Name); err != nil || n < 1 || n > w.results {
			w.sources.addUnnamed(fmt.Errorf("$%s in FROM names no statement of a result pipe", ref.DollarN.Name))
		}
	case ref.Stage != nil:
		// Its files hold what no table's name tells.
		w.sources.addUnnamed(fmt.Errorf("%s in FROM is files, not a table", ref.Stage.Raw))
	case ref.SemanticView != nil:
		w.sources.addTable(ref.SemanticView.Name)
	default:
	}
}

// selectorFunctions are the built-in functions that return the rows of a query
// or of a table that only their arguments select. An unqualified name of a
// built-in function is that function.
//
// https://docs.snowflake.com/en/sql-reference/functions-table
var selectorFunctions = map[string]bool{
	"CORTEX_SEARCH_BATCH":     true,
	"CORTEX_SEARCH_DATA_SCAN": true,
	"RESULT_SCAN":             true,
	"SYSTEM$DATA_METRIC_SCAN": true,
	"TO_QUERY":                true,
}

// tablelessFunctions are the built-in table functions that return no table's
// rows: they read their arguments, a sequence, or the shape of staged files.
//
// https://docs.snowflake.com/en/sql-reference/functions-table
var tablelessFunctions = map[string]bool{
	"FLATTEN":               true,
	"GENERATOR":             true,
	"GETNEXTVAL":            true,
	"INFER_SCHEMA":          true,
	"SPLIT_TO_TABLE":        true,
	"STRTOK_SPLIT_TO_TABLE": true,
}

func (w sourceWalker) tableFunction(call *ast.FuncCallExpr) {
	name := normalizeIdentifier(call.Name.Name)
	builtin := unqualified(&call.Name) && call.Method.IsEmpty()
	switch {
	case builtin && tablelessFunctions[name]:
	case builtin && selectorFunctions[name]:
		w.sources.addSelector(name)
	case builtin && name == "VALIDATE":
		// It returns the rows a past COPY INTO the table rejected.
		//
		// https://docs.snowflake.com/en/sql-reference/functions/validate
		if len(call.Args) > 0 {
			if table, ok := call.Args[0].(*ast.ColumnRef); ok && len(table.Parts) <= 3 {
				w.sources.addTable(objectNameOf(table))
				return
			}
		}
		w.sources.addSelector(name)
	default:
		w.sources.functions = append(w.sources.functions, &call.Name)
	}
}

// objectNameOf reads ref, of one to three parts, as an object's name.
func objectNameOf(ref *ast.ColumnRef) *ast.ObjectName {
	name := &ast.ObjectName{Loc: ref.Loc}
	into := []*ast.Ident{&name.Name, &name.Schema, &name.Database}
	for i, part := range slices.Backward(ref.Parts) {
		*into[len(ref.Parts)-1-i] = part
	}
	return name
}

// isIdentifierCall reports whether the parser read part from IDENTIFIER(...)
// or TABLE('...'), whose text it keeps as an unquoted name.
func isIdentifierCall(part ast.Ident) bool {
	return !part.Quoted && strings.Contains(part.Name, "(")
}

// isUnnamedDatabase reports whether database is what a USE leaves of a name
// given as IDENTIFIER(...): the text of the call.
func isUnnamedDatabase(database string) bool {
	return strings.HasPrefix(database, "IDENTIFIER") && strings.Contains(database, "(")
}

// writtenName returns the name that name stands for: itself, or the name in
// the string of IDENTIFIER('...') or TABLE('...').
//
// https://docs.snowflake.com/en/sql-reference/identifier-literal
// https://docs.snowflake.com/en/sql-reference/literals-table
func writtenName(name *ast.ObjectName) (*ast.ObjectName, error) {
	if !slices.ContainsFunc(name.Parts(), isIdentifierCall) {
		return name, nil
	}
	if unqualified(name) {
		if text, ok := identifierLiteral(name.Name.Name); ok {
			if written, errs := parser.ParseObjectName(text); len(errs) == 0 && !slices.ContainsFunc(written.Parts(), isIdentifierCall) {
				return written, nil
			}
		}
	}
	return nil, fmt.Errorf("the text of the statement does not say what %s names", name)
}

// identifierLiteral returns the string in the text of an IDENTIFIER('...') or a
// TABLE('...').
func identifierLiteral(call string) (string, bool) {
	_, argument, _ := strings.Cut(strings.TrimSuffix(call, ")"), "(")
	expr, errs := parser.ParseExpr(argument)
	if len(errs) > 0 {
		return "", false
	}
	literal, ok := expr.(*ast.Literal)
	if !ok || literal.Kind != ast.LitString {
		return "", false
	}
	return literal.Value, true
}

// stringArgument returns the string call has for its one argument.
func stringArgument(call *ast.FuncCallExpr) (string, bool) {
	if len(call.Args) != 1 {
		return "", false
	}
	literal, ok := call.Args[0].(*ast.Literal)
	if !ok || literal.Kind != ast.LitString {
		return "", false
	}
	return literal.Value, true
}
