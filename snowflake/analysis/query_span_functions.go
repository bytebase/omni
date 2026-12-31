package analysis

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/internal/builtins"
	"github.com/bytebase/omni/snowflake/parser"
)

// functionResolver returns the overloads of a user-defined function by its
// folded names, none where the schema has no such function.
type functionResolver func(database, schema, name string) ([]*metadata.FunctionMetadata, error)

// bareBuiltins holds the built-in functions a call names without a schema.
var bareBuiltins = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{}
	for _, f := range builtins.Functions() {
		if f.Schema == "" {
			names[f.Name] = true
		}
	}
	return names
})

// unlistedFunctions are the built-in functions that the function index does not
// list: those of a clause, the operators that can be written as one, and those an
// account has and its reference does not.
//
// https://docs.snowflake.com/en/sql-reference/constructs/match_recognize
// https://docs.snowflake.com/en/sql-reference/constructs/connect-by
// https://docs.snowflake.com/en/sql-reference/functions/like
var unlistedFunctions = map[string]bool{
	"CLASSIFIER": true, "FIRST": true, "LAST": true, "MATCH_NUMBER": true, "MATCH_SEQUENCE_NUMBER": true,
	"SYS_CONNECT_BY_PATH": true,
	"ILIKE":               true, "ILIKE_ANY": true, "LIKE": true, "LIKE_ALL": true, "LIKE_ANY": true, "REGEXP": true, "RLIKE": true,
	"AI_NULL_IF_ERROR": true, "APPROXIMATE_COUNT_DISTINCT": true, "APPROX_PSI": true, "ARRAY_ANY": true,
	"BINARY_AS_STRING": true, "BITCOUNT": true, "FUZZY_SUBSEQUENCE_SCORE": true, "IS_VECTOR": true,
	"JACCARD_SIMILARITY": true, "NEGATE": true, "NORMALIZE": true, "STRING_AS_BINARY": true,
	"ST_ISREPAIRED": true, "SUM_REAL": true, "TRY_PARSE_IP": true, "TRY_VALIDATE_UTF8": true,
}

// isUnlisted reports whether name, called without a schema, may be a built-in
// function that the function index does not list.
func isUnlisted(name string) bool {
	return unlistedFunctions[name] || valueFunctions()[name] || strings.HasPrefix(name, "SYSTEM$")
}

// systemDatabase holds the functions Snowflake ships in a schema, as
// SNOWFLAKE.CORTEX.COMPLETE.
//
// https://docs.snowflake.com/en/sql-reference/snowflake-db
const systemDatabase = "SNOWFLAKE"

// argument stands in what a function reads for what a call passes to it.
var argument = analysis.ColumnResource{Server: "argument"}

// userFunction is one overload of a user-defined function and what it reads.
type userFunction struct {
	name analysis.ColumnResource
	// statement is the CREATE FUNCTION that made it, nil where the catalog does
	// not have it.
	statement *ast.CreateRoutineStmt
	// parameters is how many its signature has, or -1 where that is not known.
	parameters int
	// columns are what it returns, one without a name for a scalar function, and
	// conditions the columns that decide which rows its queries return.
	columns    []analysis.QuerySpanResult
	conditions analysis.ColumnSet
	// traced is set once columns and conditions, or err, are known.
	traced, tracing bool
	err             error
}

// accepts reports whether f takes the arguments of call, by their number. Their
// types, which also choose an overload, are not known.
func (f *userFunction) accepts(call *ast.FuncCallExpr) bool {
	if call.Star || slices.ContainsFunc(call.Args, func(arg ast.Node) bool {
		spread, ok := arg.(*ast.UnaryExpr)
		_, star := arg.(*ast.StarExpr)
		return star || ok && spread.Op == ast.UnarySpread
	}) {
		return true
	}
	if f.statement == nil {
		// Its signature does not say which arguments have a default.
		return f.parameters < 0 || len(call.Args) <= f.parameters
	}
	required := len(f.statement.Args)
	for _, arg := range f.statement.Args {
		if arg.Default != nil {
			required--
		}
	}
	return required <= len(call.Args) && len(call.Args) <= len(f.statement.Args)
}

// parameterCount returns how many parameters a signature has, as F(NUMBER,
// VARCHAR) has two, or -1 where it states none.
func parameterCount(name, signature string) int {
	types, ok := strings.CutPrefix(signature, name)
	if !ok || !strings.HasPrefix(types, "(") {
		return -1
	}
	count, depth := 0, 0
	tokens, errs := parser.Tokenize(types)
	if len(errs) > 0 {
		return -1
	}
	for _, token := range tokens {
		switch token.Type {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 1 {
				count++
			}
		default:
			if depth > 0 {
				count = max(count, 1)
			}
		}
	}
	return count
}

// functionsOf returns the user-defined functions call may run, a table function
// where table is set, or none for a call of a built-in function or of a method.
// A built-in function goes before one of a user with its name, and a function of
// the current schema before one of PUBLIC only where it takes the arguments, so
// both count.
//
// https://docs.snowflake.com/en/developer-guide/udf-stored-procedure-naming-conventions
func (q *querySpanExtractor) functionsOf(call *ast.FuncCallExpr, table bool) ([]*userFunction, error) {
	if !call.Method.IsEmpty() || isIdentifierFunction(call) {
		return nil, nil
	}
	name, err := parser.WrittenName(&call.Name)
	if err != nil {
		return nil, &analysis.FunctionNotSupportedError{Function: call.Name.String(), Err: err}
	}
	if unqualified(name) && bareBuiltins()[normalizeIdentifier(name.Name)] {
		return nil, nil
	}
	candidates := q.candidates(name, true)
	if candidates[0].Database == systemDatabase || candidates[0].Schema == informationSchema {
		return nil, nil
	}
	var functions []*userFunction
	for _, r := range candidates {
		overloads, err := q.resolveFunctions(r.Database, r.Schema, r.Table)
		if err != nil {
			return nil, err
		}
		for _, overload := range overloads {
			f := q.views.function(r, overload)
			if !f.accepts(call) {
				continue
			}
			if f.statement == nil {
				// Only a role that owns a secure function sees its definition.
				return nil, &analysis.FunctionNotSupportedError{Function: r.String(), Err: errors.New("the catalog has no definition of it")}
			}
			// One whose body calls its own name means another overload, as no
			// function runs that calls itself.
			if f == q.function || (f.statement.ReturnTable != nil) != table {
				continue
			}
			if err := q.traceFunction(f); err != nil {
				return nil, err
			}
			functions = append(functions, f)
		}
	}
	if len(functions) > 0 || unqualified(name) && isUnlisted(normalizeIdentifier(name.Name)) {
		return functions, nil
	}
	if unqualified(name) {
		// It may be a built-in function newer than the list, which no sync of
		// the database would find.
		return nil, &analysis.FunctionNotSupportedError{Function: name.String(), Err: errors.New("it is no built-in function and the catalog does not have it")}
	}
	r := candidates[0]
	return nil, &analysis.ResourceNotFoundError{Database: &r.Database, Schema: &r.Schema, Function: &r.Table}
}

// function returns the overload that the catalog has as r.
func (v *tracedViews) function(r analysis.ColumnResource, overload *metadata.FunctionMetadata) *userFunction {
	f := v.functions[overload]
	if f == nil {
		f = &userFunction{name: r, parameters: parameterCount(overload.GetName(), overload.GetSignature())}
		if file, err := parser.Parse(overload.GetDefinition()); err == nil && len(file.Stmts) == 1 {
			f.statement, _ = file.Stmts[0].(*ast.CreateRoutineStmt)
		}
		v.functions[overload] = f
	}
	return f
}

// traceFunction resolves what f reads, in f's own schema.
//
// https://docs.snowflake.com/en/developer-guide/udf/sql/udf-sql-introduction
func (q *querySpanExtractor) traceFunction(f *userFunction) error {
	if f.traced {
		return f.err
	}
	if f.tracing {
		return &analysis.FunctionNotSupportedError{Function: f.name.String(), Err: errors.New("it calls itself")}
	}
	f.tracing = true
	if err := q.traceBody(f); err != nil {
		f.err = &analysis.FunctionNotSupportedError{Function: f.name.String(), Err: err}
	}
	f.traced, f.tracing = true, false
	return f.err
}

func (q *querySpanExtractor) traceBody(f *userFunction) error {
	names := []string{""}
	if f.statement.ReturnTable != nil {
		names = nil
		for _, column := range f.statement.ReturnTable {
			names = append(names, normalizeIdentifier(column.Name))
		}
	}
	query, text, err := functionQuery(f.statement)
	if err != nil {
		return err
	}
	if query == nil {
		// It reads its arguments alone, which make all it returns.
		for _, name := range names {
			f.columns = append(f.columns, analysis.QuerySpanResult{Name: name, SourceColumns: analysis.ColumnSet{argument: true}})
		}
		f.conditions = analysis.ColumnSet{}
		if f.statement.ReturnTable != nil {
			f.conditions[argument] = true
		}
		return nil
	}

	b := q.definitionExtractor(f.name.Database, f.name.Schema, text)
	b.function, b.parameters = f, map[string]bool{}
	for _, arg := range f.statement.Args {
		b.parameters[normalizeIdentifier(arg.Name)] = true
	}
	sources := sourcesOf(query)
	if b.readsSystemAlone(sources) {
		for _, name := range names {
			f.columns = append(f.columns, analysis.QuerySpanResult{Name: name, SourceColumns: analysis.ColumnSet{}})
		}
		return nil
	}
	result, err := b.extractLineage(query, sources)
	if err = cmp.Or(err, b.untraced); err != nil {
		return err
	}
	if len(result.Columns) != len(names) {
		return errors.New("its body does not return the columns it states")
	}
	f.columns = slices.Clone(result.Columns)
	for i, name := range names {
		f.columns[i].Name = name
	}
	f.conditions = b.predicateColumns
	return nil
}

// functionQuery returns the query that the body of a function runs, an
// expression as the query that selects it, and its text. It is nil for a
// function that reads no table: one in another language, which has no session to
// run SQL in, or a block of Snowflake Scripting, where "SQL statements aren't
// supported".
//
// https://docs.snowflake.com/en/developer-guide/udf/sql/udf-sql-procedural-functions
func functionQuery(statement *ast.CreateRoutineStmt) (query ast.Node, text string, err error) {
	if statement.Kind == ast.RoutineExternalFunction {
		return nil, "", nil
	}
	if i := slices.IndexFunc(statement.Options, func(o *ast.CopyOption) bool { return o.Name == "LANGUAGE" }); i >= 0 && !strings.EqualFold(statement.Options[i].Words, "SQL") {
		return nil, "", nil
	}
	body, errs := parser.ParseExpr(statement.Body)
	literal, ok := body.(*ast.Literal)
	if len(errs) > 0 || !ok || literal.Kind != ast.LitString {
		return nil, "", errors.New("the catalog does not have its body")
	}
	text = literal.Value
	if file, err := parser.Parse(text); err == nil && len(file.Stmts) == 1 {
		if _, ok := file.Stmts[0].(*ast.ScriptBlockStmt); ok {
			return nil, "", nil
		}
		if isQuery(file.Stmts[0]) {
			return file.Stmts[0], text, nil
		}
	}
	text = "SELECT " + text
	file, err := parser.Parse(text)
	if err != nil {
		return nil, "", err
	}
	if len(file.Stmts) != 1 {
		return nil, "", errors.New("its body is no expression")
	}
	return file.Stmts[0], text, nil
}

// bound returns reads, what a function reads, for a call whose arguments read
// sources.
func bound(reads, sources analysis.ColumnSet) analysis.ColumnSet {
	out := analysis.ColumnSet{}
	mergeSourceColumnSetInto(out, reads)
	if out[argument] {
		delete(out, argument)
		mergeSourceColumnSetInto(out, sources)
	}
	return out
}

// scalarFunction returns the columns that a call of a user-defined function
// reads, itself and in its arguments. ok reports whether call is one. The rows a
// function's queries return tell of the columns their conditions compare with
// an argument, which are predicate columns then. Its other conditions are not,
// as a view's are not.
func (q *querySpanExtractor) scalarFunction(call *ast.FuncCallExpr) (sources analysis.ColumnSet, ok bool, err error) {
	functions, err := q.functionsOf(call, false)
	if err != nil || len(functions) == 0 {
		return nil, err != nil, err
	}
	passed, err := q.passedTo(call)
	if err != nil {
		return nil, true, err
	}
	sources = maps.Clone(passed)
	for _, f := range functions {
		mergeSourceColumnSetInto(sources, bound(f.columns[0].SourceColumns, passed))
		if f.conditions[argument] {
			mergeSourceColumnSetInto(q.predicateColumns, bound(f.conditions, passed))
		}
	}
	return sources, true, nil
}

// passedTo returns the columns that the arguments of call read, and those that
// group and order the rows it is called for.
func (q *querySpanExtractor) passedTo(call *ast.FuncCallExpr) (analysis.ColumnSet, error) {
	nodes := slices.Clone(call.Args)
	order := call.OrderBy
	if call.Over != nil {
		nodes = append(nodes, call.Over.PartitionBy...)
		order = slices.Concat(order, call.Over.OrderBy)
	}
	for _, item := range order {
		nodes = append(nodes, item.Expr)
	}
	passed := analysis.ColumnSet{}
	for _, node := range nodes {
		read, err := q.collectSourceColumnsFromExpr(node)
		if err != nil {
			return nil, err
		}
		mergeSourceColumnSetInto(passed, read)
	}
	return passed, nil
}

// recordFunction records what call, in a condition, reads where it is a
// user-defined function, but for its arguments. One that cannot be traced fails
// the span.
func (q *querySpanExtractor) recordFunction(call *ast.FuncCallExpr) {
	functions, err := q.functionsOf(call, false)
	q.untraced = cmp.Or(q.untraced, err)
	for _, f := range functions {
		mergeSourceColumnSetInto(q.predicateColumns, bound(f.columns[0].SourceColumns, nil))
		if f.conditions[argument] {
			mergeSourceColumnSetInto(q.predicateColumns, bound(f.conditions, nil))
		}
	}
}

// userTable returns the relation of call, a table function in FROM, or nil where
// it is not a user-defined one.
func (q *querySpanExtractor) userTable(call *ast.FuncCallExpr) (*derivedTable, error) {
	functions, err := q.functionsOf(call, true)
	if err != nil || len(functions) == 0 {
		return nil, err
	}
	passed, err := q.passedTo(call)
	if err != nil {
		return nil, err
	}
	table := &derivedTable{Name: functions[0].name.Table}
	for i, f := range functions {
		if f.conditions[argument] {
			mergeSourceColumnSetInto(q.predicateColumns, bound(f.conditions, passed))
		}
		if i > 0 && !slices.EqualFunc(table.Columns, f.columns, func(a, b analysis.QuerySpanResult) bool { return a.Name == b.Name }) {
			return nil, &analysis.FunctionNotSupportedError{Function: f.name.String(), Err: errors.New("the types of its arguments choose the columns it returns")}
		}
		for j, column := range f.columns {
			column.SourceColumns = bound(column.SourceColumns, passed)
			if i == 0 {
				table.Columns = append(table.Columns, column)
				continue
			}
			mergeSourceColumnSetInto(table.Columns[j].SourceColumns, column.SourceColumns)
			table.Columns[j].IsPlainField = table.Columns[j].IsPlainField && column.IsPlainField
		}
	}
	return table, nil
}
