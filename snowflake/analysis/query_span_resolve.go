package analysis

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// Table is a table, a view or a stream as the catalog describes it.
type Table struct {
	// Name is the relation's name as the catalog spells it.
	Name string
	// Columns are the column names in order. A view may have none stated.
	Columns []string
	// View is set for a view, and Definition is then the statement that made
	// it, empty where the account does not show it.
	View       bool
	Definition string
	// StreamOf is the table or the view whose changes a stream reads, nil for
	// any other relation.
	StreamOf *ast.ObjectName
}

// tableResolver looks up a table by its folded names, with the defaults
// already applied to an unqualified name. Its errors are returned to the
// caller of resolveQuerySpan, wrapped in a *resolveError.
type tableResolver func(database, schema, table string) (*Table, error)

// resolveOptions configures resolveQuerySpan.
type resolveOptions struct {
	// DefaultDatabase and DefaultSchema qualify unqualified names. An empty
	// DefaultSchema means PUBLIC.
	DefaultDatabase string
	DefaultSchema   string
	// IgnoreCaseSensitive is passed to the system-table check.
	IgnoreCaseSensitive bool
	ResolveTable        tableResolver
	ResolveFunctions    functionResolver
}

// publicSchema is the schema of an unqualified name when none is selected, and
// informationSchema holds a database's system views.
const (
	publicSchema      = "PUBLIC"
	informationSchema = "INFORMATION_SCHEMA"
)

// errMixUserSystemTables reports a statement that reads user and system
// tables together.
var errMixUserSystemTables = analysis.ErrMixUserSystemTables

// resolveError is an error raised while resolving a query's lineage. The
// statement's type and the tables it accesses are known by then and carried
// with it.
type resolveError struct {
	Type          analysis.QueryType
	SourceColumns analysis.ColumnSet
	Err           error
}

func (e *resolveError) Error() string { return e.Err.Error() }

func (e *resolveError) Unwrap() error { return e.Err }

// mergeColumnSet returns the union of m and n, and whether it is larger than m.
func mergeColumnSet(m, n analysis.ColumnSet) (analysis.ColumnSet, bool) {
	r := make(analysis.ColumnSet)
	for k := range m {
		r[k] = true
	}
	for k := range n {
		if _, ok := r[k]; !ok {
			r[k] = true
		}
	}
	return r, len(r) != len(m)
}

// tableSource is a relation in scope: a catalog table or a derived one.
type tableSource interface {
	tableName() string
	schemaName() string
	databaseName() string
	// querySpanResult returns the relation's columns, in its own slice, which
	// callers must copy before modifying.
	querySpanResult() []analysis.QuerySpanResult
}

// derivedTable is a derived relation: a CTE, subquery, join, or a view, which
// alone has a database and a schema.
type derivedTable struct {
	Database string
	Schema   string
	Name     string
	Columns  []analysis.QuerySpanResult
}

func (p *derivedTable) tableName() string                           { return p.Name }
func (p *derivedTable) schemaName() string                          { return p.Schema }
func (p *derivedTable) databaseName() string                        { return p.Database }
func (p *derivedTable) querySpanResult() []analysis.QuerySpanResult { return p.Columns }

// catalogTable is a catalog table; each column is its own plain source.
type catalogTable struct {
	Database string
	Schema   string
	Name     string
	Columns  []string
	// result is what querySpanResult returned.
	result []analysis.QuerySpanResult
}

func (p *catalogTable) tableName() string    { return p.Name }
func (p *catalogTable) schemaName() string   { return p.Schema }
func (p *catalogTable) databaseName() string { return p.Database }

func (p *catalogTable) querySpanResult() []analysis.QuerySpanResult {
	if p.result == nil {
		p.result = make([]analysis.QuerySpanResult, 0, len(p.Columns))
		for _, column := range p.Columns {
			p.result = append(p.result, p.column(column))
		}
	}
	return p.result
}

func (p *catalogTable) column(name string) analysis.QuerySpanResult {
	return analysis.QuerySpanResult{
		Name: name,
		SourceColumns: analysis.ColumnSet{{
			Database: p.Database,
			Schema:   p.Schema,
			Table:    p.Name,
			Column:   name,
		}: true},
		IsPlainField: true,
	}
}

// columnsNamed returns the columns of source whose names accept takes. It
// builds a catalog table's lineage only for those columns, so a name looked up
// through many enclosing scopes costs no allocation per scope.
func columnsNamed(source tableSource, accept func(string) bool) []analysis.QuerySpanResult {
	var result []analysis.QuerySpanResult
	if table, ok := source.(*catalogTable); ok {
		for _, column := range table.Columns {
			if accept(column) {
				result = append(result, table.column(column))
			}
		}
		return result
	}
	for _, column := range source.querySpanResult() {
		if accept(column.Name) {
			result = append(result, column)
		}
	}
	return result
}

// resolveQuerySpan returns the column lineage of one Snowflake statement,
// resolving every table it names through opts.ResolveTable, and the database a
// USE statement switches the session to.
//
// It expands stars and checks column references against the tables the resolver
// returns, and reports the error when one cannot be resolved. It returns a nil
// span and no error when the statement holds no SQL, and
// errMixUserSystemTables when the statement reads user and system tables
// together. An error raised while resolving lineage, after the accessed tables
// are known, is a *resolveError.
//
// Statements that are not queries return their QueryType and the tables they
// access, with empty Results.
func resolveQuerySpan(statement string, opts resolveOptions) (*analysis.ResolvedSpan, string, error) {
	q := opts.extractor()
	span, err := q.getQuerySpan(statement)
	return span, q.use, err
}

func (opts resolveOptions) extractor() *querySpanExtractor {
	q := newQuerySpanExtractor(opts.DefaultDatabase, opts.DefaultSchema, opts.ResolveTable, opts.IgnoreCaseSensitive)
	q.schemaSelected, q.resolveFunctions = opts.DefaultSchema != "", opts.ResolveFunctions
	return q
}

// querySpanExtractor walks an omni Snowflake AST and produces a ResolvedSpan
// describing the column-level lineage of a single SELECT/set-operation query.
type querySpanExtractor struct {
	defaultDatbase string
	defaultSchema  string
	// schemaSelected reports that the caller set the default schema rather
	// than leaving it PUBLIC.
	schemaSelected bool
	// use is the database a USE statement switches the session to.
	use string
	// https://docs.snowflake.com/en/sql-reference/identifiers-syntax
	ignoreCaseSensitive bool

	resolveTable     tableResolver
	resolveFunctions functionResolver
	// views holds the views and functions traced so far, shared with the
	// extractors that trace them.
	views *tracedViews
	// inView is set for the query of a view or a function, which looks an
	// unqualified table up in the schema of the view or the function alone.
	inView bool
	// function is the one whose body is being extracted, or nil, and parameters
	// its parameters, each of which goes before any column of its name.
	function   *userFunction
	parameters map[string]bool
	// Private fields.
	// ctes is used to record the common table expressions (CTEs) in the query.
	// It should be shrunk to 0 after each query span extraction.
	ctes []*derivedTable

	// fromScopes holds the FROM clause of each enclosing SELECT, outermost
	// first. A column reference resolves in the innermost scope that has it,
	// so an outer scope answers only a correlated reference.
	fromScopes []fromScope
	// lambda holds the parameters of the lambdas around the expression being
	// read. A query inside one is read without them.
	lambda map[string]bool

	// statementText is the single statement being extracted; expression result
	// names slice it by node Loc.
	statementText string

	// accessTables are the tables the statement names, and its references to
	// CTEs as if to tables, which a condition column that cannot be resolved is
	// matched against by name.
	accessTables analysis.ColumnSet
	// tableColumns caches the catalog columns of accessTables.
	tableColumns map[analysis.ColumnResource]tableSource
	// predicateColumns collects the columns that decide which rows return,
	// shared by every nested query of the statement.
	predicateColumns analysis.ColumnSet
	// ctePredicateColumns holds each CTE's predicate columns until a query
	// reads the CTE.
	ctePredicateColumns map[*derivedTable]analysis.ColumnSet
	// inCondition and outputInCondition hide an EXISTS subquery's output,
	// which decides nothing: inCondition within a condition of the SELECT
	// being extracted, outputInCondition when that SELECT's output feeds a
	// condition.
	inCondition       bool
	outputInCondition bool

	// untraced is the error of the first column read that the text of the
	// statement does not name. It fails the whole span, even where the error of
	// a nested query does not.
	untraced error
	// ignoreIdentifierColumns reads a column that IDENTIFIER(...) names as an
	// expression without sources, for a caller that needs no columns.
	ignoreIdentifierColumns bool
}

// fromScope is one SELECT's FROM clause. source is the relation the clause
// produces, merged and unnamed when it joins several, and is nil while the
// clause is being extracted. members are the named relations inside its
// JOIN trees and comma lists, which only a qualified reference (T2.B, T2.*)
// can reach; they are visible as soon as they are extracted, so a LATERAL
// item on a JOIN's right side can name its left side.
type fromScope struct {
	source  tableSource
	members []tableSource
	// items is the SELECT's select list as far as it is extracted, whose
	// aliases a later item and a condition may name.
	items []analysis.QuerySpanResult
	// pseudo holds the names that stand for a value of no column, as LEVEL
	// does in a hierarchical query.
	pseudo map[string]bool
}

// candidates returns the relations a reference can resolve against in s.
func (s fromScope) candidates(qualified bool) []tableSource {
	var relations []tableSource
	if s.source != nil {
		relations = append(relations, s.source)
	}
	if qualified {
		relations = append(relations, s.members...)
	}
	return relations
}

// addJoinMember records the relation that item of the FROM clause being extracted
// names. A join names none, and its relations are recorded already.
func (q *querySpanExtractor) addJoinMember(item ast.Node, member tableSource) {
	if isJoin(item) {
		return
	}
	scope := &q.fromScopes[len(q.fromScopes)-1]
	scope.members = append(scope.members, member)
}

func newQuerySpanExtractor(defaultDatabase, defaultSchema string, resolveTable tableResolver, ignoreCaseSensitive bool) *querySpanExtractor {
	if defaultSchema == "" {
		// Fall back to the default schema `PUBLIC`.
		// Reference: https://docs.snowflake.com/en/sql-reference/name-resolution#name-resolution-in-queries
		defaultSchema = publicSchema
	}
	return &querySpanExtractor{
		defaultDatbase:      defaultDatabase,
		defaultSchema:       defaultSchema,
		ignoreCaseSensitive: ignoreCaseSensitive,
		resolveTable:        resolveTable,
		views:               &tracedViews{sources: map[analysis.ColumnResource]tableSource{}, tracing: map[analysis.ColumnResource]bool{}, functions: map[*metadata.FunctionMetadata]*userFunction{}},
		tableColumns:        make(map[analysis.ColumnResource]tableSource),
		predicateColumns:    make(analysis.ColumnSet),
		ctePredicateColumns: make(map[*derivedTable]analysis.ColumnSet),
	}
}

func (q *querySpanExtractor) getQuerySpan(statement string) (*analysis.ResolvedSpan, error) {
	node, queryType, sources, err := q.getAccess(statement)
	if err != nil || node == nil {
		return nil, err
	}
	accessTables := q.readTables(node, sources.tables)
	// A sync stores no system view, so no lineage covers one beside a table.
	if queryType == analysis.Select && slices.ContainsFunc(slices.Collect(maps.Keys(accessTables)), isSystemResource) {
		return nil, errMixUserSystemTables
	}
	span := &analysis.ResolvedSpan{
		Type:          queryType,
		SourceColumns: accessTables,
		Results:       []analysis.QuerySpanResult{},
	}
	if queryType != analysis.Select {
		return span, nil
	}

	if isSessionCommand(node) {
		return span, nil
	}
	result, err := q.extractLineage(node, sources)
	if err == nil {
		err = q.untraced
	}
	if err != nil {
		return nil, &resolveError{Type: queryType, SourceColumns: accessTables, Err: err}
	}
	span.Results = result.querySpanResult()
	span.PredicateColumns = q.predicateColumns
	return span, nil
}

// isSessionCommand reports whether node is a USE, SET or UNSET, which
// QueryTypeOf classifies as Select, but which is not a query expression and
// produces no result columns.
func isSessionCommand(node ast.Node) bool {
	switch node.(type) {
	case *ast.UseStmt, *ast.SetStmt, *ast.UnsetStmt:
		return true
	default:
		return false
	}
}

// extractLineage extracts the result columns of node, a query that names
// sources, and its predicate columns into q.
func (q *querySpanExtractor) extractLineage(node ast.Node, sources *namedSources) (*derivedTable, error) {
	q.accessTables = q.readTables(node, slices.Concat(sources.tables, sources.ctes))
	return q.extractPseudoTableFromQueryNode(node)
}

// getAccess parses one statement and returns its node, its type and what it
// names: the part of its span that needs no lineage. The node is nil for text
// that holds no statement.
func (q *querySpanExtractor) getAccess(statement string) (ast.Node, analysis.QueryType, *namedSources, error) {
	q.statementText = statement
	file, err := parser.Parse(statement)
	if err != nil {
		return nil, 0, nil, err
	}
	if file == nil || len(file.Stmts) == 0 {
		return nil, 0, nil, nil
	}
	if len(file.Stmts) != 1 {
		return nil, 0, nil, fmt.Errorf("expected exactly 1 statement, got %d", len(file.Stmts))
	}

	node := file.Stmts[0]
	if use, ok := node.(*ast.UseStmt); ok {
		database, schema := useTarget(use)
		// The driver sets the selected schema, or PUBLIC, before each
		// statement, relative to the current database, so a USE carries only
		// its database to the next statement. Setting PUBLIC fails in a
		// database without it and leaves this USE's schema in place, which
		// neither the span nor the access can tell, so such a USE is refused
		// when no schema is selected.
		if schema != "" && schema != publicSchema && !q.schemaSelected {
			return node, analysis.QueryTypeUnknown, &namedSources{}, nil
		}
		q.use = database
	}

	sources := sourcesOf(node)
	queryType := QueryTypeOf(node)
	if _, pipe := node.(*ast.ResultScanStmt); queryType == analysis.Select && !pipe && !isSessionCommand(node) && q.readsSystemAlone(sources) {
		queryType = analysis.SelectInfoSchema
	}
	return node, queryType, sources, nil
}

// useTarget returns the database and the schema a USE statement switches the
// session to, each empty when the statement leaves it. A bare one-part name is
// a database, and a bare two-part name a schema in a database.
func useTarget(use *ast.UseStmt) (database, schema string) {
	if use.Name == nil {
		return "", ""
	}
	parts := use.Name.Parts()
	switch use.Kind {
	case ast.UseDatabase, ast.UseApplication:
		if len(parts) == 1 {
			return parts[0].Normalize(), ""
		}
	case ast.UseSchema, ast.UseDefault:
		switch {
		case len(parts) == 1 && use.Kind == ast.UseDefault:
			return parts[0].Normalize(), ""
		case len(parts) == 1:
			return "", parts[0].Normalize()
		case len(parts) == 2:
			return parts[0].Normalize(), parts[1].Normalize()
		default:
		}
	default:
	}
	return "", ""
}

// extractPseudoTableFromQueryNode extracts the result columns of a query
// expression node: a *ast.SelectStmt (optionally carrying a WITH clause), a
// *ast.SetOperationStmt or a *ast.QueryExpr.
func (q *querySpanExtractor) extractPseudoTableFromQueryNode(node ast.Node) (*derivedTable, error) {
	switch n := node.(type) {
	case *ast.SelectStmt:
		// A WITH clause on this SELECT introduces CTEs visible to the SELECT body
		// and to later CTEs; push them, then pop on the way out so sibling scopes
		// don't see them.
		if len(n.With) > 0 {
			// The deferred cleanup also drops the CTEs before a failing one.
			originalCTECount := len(q.ctes)
			defer func() {
				q.ctes = q.ctes[:originalCTECount]
			}()
			if err := q.extractCTEFromWith(n.With, isRecursiveWith(n.With)); err != nil {
				return nil, err
			}
		}
		return q.extractPseudoTableFromSelectStmt(n)
	case *ast.SetOperationStmt:
		// A WITH clause preceding a set operation is attached by omni to the
		// LEFTMOST SelectStmt, but its CTEs are visible to EVERY operand outside
		// the parentheses it may be in. Hoist them over the whole set-op
		// extraction; the leftmost SelectStmt pushes them again during its own
		// extraction, which skips the names already there.
		if leftmost := leftmostSelect(n); leftmost != nil && len(leftmost.With) > 0 {
			originalCTECount := len(q.ctes)
			defer func() {
				q.ctes = q.ctes[:originalCTECount]
			}()
			if err := q.extractCTEFromWith(leftmost.With, isRecursiveWith(leftmost.With)); err != nil {
				return nil, err
			}
		}
		return q.extractPseudoTableFromSetOperation(n)
	case *ast.QueryExpr:
		originalCTECount := len(q.ctes)
		defer func() {
			q.ctes = q.ctes[:originalCTECount]
		}()
		if err := q.extractCTEFromWith(n.With, isRecursiveWith(n.With)); err != nil {
			return nil, err
		}
		table, err := q.extractPseudoTableFromQueryNode(n.Query)
		if err != nil {
			return nil, err
		}
		q.collectOrderPredicates(n.OrderBy)
		return table, nil
	case *ast.ValuesClause:
		return q.valuesTable(n)
	case *ast.ResultScanStmt:
		// FAIL CLOSED: a result-pipe (->>) query reads the previous statement's
		// result set, which has no resolvable schema here; resolving the trailing
		// SELECT against $1 would produce wrong lineage.
		return nil, errors.New("result-pipe (->>) statements are not supported for query span extraction yet")
	default:
		return nil, fmt.Errorf("unsupported query node type %T", node)
	}
}

// leftmostSelect descends a set-operation chain's left spine to the SelectStmt
// that textually leads the statement (where omni attaches a leading WITH). It
// is nil when that SelectStmt is in parentheses, where its WITH ends.
func leftmostSelect(node ast.Node) *ast.SelectStmt {
	switch n := node.(type) {
	case *ast.SelectStmt:
		return n
	case *ast.SetOperationStmt:
		if n.LeftParen {
			return nil
		}
		return leftmostSelect(n.Left)
	default:
		return nil
	}
}

// isRecursiveWith reports whether any CTE in the WITH list carries the RECURSIVE
// flag. Snowflake applies RECURSIVE to the whole WITH list, so a single
// recursive CTE makes the list recursive.
func isRecursiveWith(ctes []*ast.CTE) bool {
	for _, cte := range ctes {
		if cte.Recursive {
			return true
		}
	}
	return false
}

// extractCTEFromWith extracts each CTE into its own predicate set, which
// findTableSchema merges into the predicate set of a query that reads the CTE.
func (q *querySpanExtractor) extractCTEFromWith(ctes []*ast.CTE, recursiveWith bool) error {
	for _, cte := range ctes {
		before := len(q.ctes)
		readerPredicateColumns := q.predicateColumns
		q.predicateColumns = make(analysis.ColumnSet)
		err := q.extractCTE(cte, recursiveWith)
		ctePredicateColumns := q.predicateColumns
		q.predicateColumns = readerPredicateColumns
		if err != nil {
			return err
		}
		if len(q.ctes) > before {
			q.ctePredicateColumns[q.ctes[len(q.ctes)-1]] = ctePredicateColumns
		}
	}
	return nil
}

// cteNamed returns the CTE in scope that name names, or nil.
func (q *querySpanExtractor) cteNamed(name string) *derivedTable {
	for _, cte := range q.ctes {
		if cte.Name == name {
			return cte
		}
	}
	return nil
}

func (q *querySpanExtractor) extractCTE(cte *ast.CTE, recursiveWith bool) error {
	normalizedCTEName := normalizeIdentifier(cte.Name)
	if q.cteNamed(normalizedCTEName) != nil {
		// The CTE of an enclosing query keeps the name, and nothing reads this
		// one: https://docs.snowflake.com/en/sql-reference/constructs/with does
		// not say so, but the account's plans do.
		return nil
	}
	isRecursiveCTE := recursiveWith || cte.Recursive || queryNodeHasSetOperation(cte.Query)
	// UNION [ALL] BY NAME merges columns by name, which the recursive
	// fixed-point merge below does not model (it merges positionally and
	// would attribute A's lineage to B for swapped columns). Route BY NAME
	// set-op bodies through the plain extraction path, which handles BY
	// NAME correctly; a genuinely self-referencing BY NAME CTE then fails
	// resolution explicitly instead of producing wrong lineage.
	if isRecursiveCTE && setOpChainHasByName(cte.Query) {
		isRecursiveCTE = false
	}
	if isRecursiveCTE {
		return q.extractRecursiveCTE(normalizedCTEName, cte)
	}

	pseudoTable, err := q.extractPseudoTableFromQueryNode(cte.Query)
	if err != nil {
		return fmt.Errorf("failed to extract sensitive fields of the CTE %q: %w", normalizedCTEName, err)
	}
	pseudoTable, err = applyCTEColumnList(normalizedCTEName, pseudoTable, cte.Columns)
	if err != nil {
		return fmt.Errorf("failed to extract sensitive fields of the CTE %q: %w", normalizedCTEName, err)
	}
	q.ctes = append(q.ctes, pseudoTable)
	return nil
}

// queryNodeHasSetOperation reports whether a CTE body is a set operation, which
// Snowflake treats as recursive-capable, whatever sorts or limits it.
func queryNodeHasSetOperation(node ast.Node) bool {
	_, ok := withoutTail(node).(*ast.SetOperationStmt)
	return ok
}

// withoutTail returns the query that the clauses after a parenthesis sort or
// limit. It keeps a WITH, inside which a CTE does not see itself.
func withoutTail(node ast.Node) ast.Node {
	for {
		query, ok := node.(*ast.QueryExpr)
		if !ok || len(query.With) > 0 {
			return node
		}
		node = query.Query
	}
}

// setOpChainHasByName reports whether any set operation in a (possibly nested)
// set-operation chain uses the BY NAME column-matching mode.
func setOpChainHasByName(node ast.Node) bool {
	if query, ok := node.(*ast.QueryExpr); ok {
		return setOpChainHasByName(query.Query)
	}
	setOp, ok := node.(*ast.SetOperationStmt)
	if !ok {
		return false
	}
	if setOp.ByName {
		return true
	}
	return setOpChainHasByName(setOp.Left) || setOpChainHasByName(setOp.Right)
}

func (q *querySpanExtractor) extractRecursiveCTE(cteName string, cte *ast.CTE) error {
	setOp, ok := withoutTail(cte.Query).(*ast.SetOperationStmt)
	if !ok {
		// A recursive CTE whose body is not a set-operation has no recursive term
		// to iterate; treat it as a plain CTE (extract its single SELECT body).
		pseudoTable, err := q.extractPseudoTableFromQueryNode(cte.Query)
		if err != nil {
			return fmt.Errorf("failed to extract sensitive fields of recursive CTE %q: %w", cteName, err)
		}
		pseudoTable, err = applyCTEColumnList(cteName, pseudoTable, cte.Columns)
		if err != nil {
			return err
		}
		q.ctes = append(q.ctes, pseudoTable)
		return nil
	}

	// Anchor term: the left branch of the set-operation. It must be resolvable
	// without the CTE itself being visible yet.
	anchorTableSource, err := q.extractPseudoTableFromQueryNode(setOp.Left)
	if err != nil {
		return fmt.Errorf("failed to extract sensitive fields of the anchor clause of recursive CTE %q: %w", cteName, err)
	}
	anchorTableSource, err = applyCTEColumnList(cteName, anchorTableSource, cte.Columns)
	if err != nil {
		return fmt.Errorf("failed to extract sensitive fields of the anchor clause of recursive CTE %q: %w", cteName, err)
	}

	q.ctes = append(q.ctes, anchorTableSource)
	// Iterate the recursive term (the right branch) until the lineage of the CTE
	// columns reaches a fixed point.
	for {
		recursivePartTableSource, err := q.extractPseudoTableFromQueryNode(setOp.Right)
		if err != nil {
			return fmt.Errorf("failed to extract sensitive fields of the recursive clause of recursive CTE %q: %w", cteName, err)
		}
		recursivePartTableSource, err = applyCTEColumnList(cteName, recursivePartTableSource, cte.Columns)
		if err != nil {
			return fmt.Errorf("failed to extract sensitive fields of the recursive clause of recursive CTE %q: %w", cteName, err)
		}

		currentCTE := q.ctes[len(q.ctes)-1]
		mergedColumns, changed, err := mergeQuerySpanResults(currentCTE.querySpanResult(), recursivePartTableSource.querySpanResult(), cteName)
		if err != nil {
			return err
		}
		q.ctes[len(q.ctes)-1] = &derivedTable{
			Name:    cteName,
			Columns: mergedColumns,
		}
		if !changed {
			break
		}
	}
	// The merged columns hold both branches' output lineage.
	q.recordSetOperationOutputs(setOp.Op, q.ctes[len(q.ctes)-1])
	for query, ok := cte.Query.(*ast.QueryExpr); ok; query, ok = query.Query.(*ast.QueryExpr) {
		q.collectOrderPredicates(query.OrderBy)
	}
	return nil
}

func applyCTEColumnList(cteName string, pseudoTable *derivedTable, columns []ast.Ident) (*derivedTable, error) {
	if pseudoTable == nil {
		pseudoTable = &derivedTable{
			Name:    cteName,
			Columns: []analysis.QuerySpanResult{},
		}
	}

	result := &derivedTable{
		Name:    cteName,
		Columns: make([]analysis.QuerySpanResult, len(pseudoTable.querySpanResult())),
	}
	copy(result.Columns, pseudoTable.querySpanResult())

	if len(columns) == 0 {
		return result, nil
	}
	if len(columns) != len(result.querySpanResult()) {
		return nil, fmt.Errorf("the number of columns in the CTE %q returns %d fields, but the column list returns %d fields", cteName, len(result.querySpanResult()), len(columns))
	}
	for i, columnName := range columns {
		result.Columns[i].Name = normalizeIdentifier(columnName)
	}
	return result, nil
}

func mergeQuerySpanResults(currentColumns, newColumns []analysis.QuerySpanResult, cteName string) ([]analysis.QuerySpanResult, bool, error) {
	if len(currentColumns) != len(newColumns) {
		return nil, false, fmt.Errorf("recursive clause returns %d fields, but anchor clause returns %d fields in recursive CTE %q", len(newColumns), len(currentColumns), cteName)
	}

	mergedColumns := make([]analysis.QuerySpanResult, len(currentColumns))
	copy(mergedColumns, currentColumns)
	changed := false
	for i := range mergedColumns {
		var hasChange bool
		mergedColumns[i].SourceColumns, hasChange = mergeColumnSet(mergedColumns[i].SourceColumns, newColumns[i].SourceColumns)
		if mergedColumns[i].IsPlainField && !newColumns[i].IsPlainField {
			mergedColumns[i].IsPlainField = false
			hasChange = true
		}
		changed = changed || hasChange
	}
	return mergedColumns, changed, nil
}

// extractPseudoTableFromSetOperation extracts result columns from a
// set-operation query (UNION/INTERSECT/EXCEPT). omni nests chained set-ops
// left-associatively, so the left branch may itself be a *ast.SetOperationStmt.
// The left branch's column names are kept; each right branch is merged into the
// left's columns — positionally for plain set operators (the executor requires
// matching column counts), or by column name for UNION [ALL] BY NAME.
func (q *querySpanExtractor) extractPseudoTableFromSetOperation(setOp *ast.SetOperationStmt) (*derivedTable, error) {
	left, err := q.extractPseudoTableFromQueryNode(setOp.Left)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the left part of the set operation: %w", err)
	}
	right, err := q.extractPseudoTableFromQueryNode(setOp.Right)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the right part of the set operation: %w", err)
	}
	if left == nil {
		return right, nil
	}
	if right == nil {
		return left, nil
	}
	q.recordSetOperationOutputs(setOp.Op, left, right)
	if err := mergeSetOperatorColumns(left, right, setOp.ByName); err != nil {
		return nil, err
	}
	return left, nil
}

func mergeSetOperatorColumns(left, right *derivedTable, byName bool) error {
	if left == nil || right == nil {
		return nil
	}
	leftColumns := left.querySpanResult()
	rightColumns := right.querySpanResult()

	if byName {
		// UNION [ALL] BY NAME (Snowflake-specific) aligns the branches by
		// column name instead of by position, and the column counts may differ
		// (columns missing on one side are NULL-filled by the engine). Keep the
		// left columns in order, merging in the lineage of the same-named right
		// column, then append the right-only columns. Names are already
		// normalized, so comparing them exactly folds unquoted identifiers and
		// keeps quoted ones case-sensitive, as Snowflake matches them.
		rightByName := make(map[string]analysis.QuerySpanResult, len(rightColumns))
		for _, rightColumn := range rightColumns {
			rightByName[rightColumn.Name] = rightColumn
		}
		seen := make(map[string]bool, len(leftColumns))
		merged := make([]analysis.QuerySpanResult, 0, len(leftColumns))
		for _, leftColumn := range leftColumns {
			seen[leftColumn.Name] = true
			if rightColumn, ok := rightByName[leftColumn.Name]; ok {
				leftColumn.SourceColumns, _ = mergeColumnSet(leftColumn.SourceColumns, rightColumn.SourceColumns)
				leftColumn.IsPlainField = leftColumn.IsPlainField && rightColumn.IsPlainField
			}
			merged = append(merged, leftColumn)
		}
		for _, rightColumn := range rightColumns {
			if !seen[rightColumn.Name] {
				merged = append(merged, rightColumn)
			}
		}
		left.Columns = merged
		return nil
	}

	if len(leftColumns) != len(rightColumns) {
		return fmt.Errorf("the number of columns in the left part of the set operation returns %d fields, but the right part returns %d fields", len(leftColumns), len(rightColumns))
	}
	for i := range rightColumns {
		left.Columns[i].SourceColumns, _ = mergeColumnSet(leftColumns[i].SourceColumns, rightColumns[i].SourceColumns)
		left.Columns[i].IsPlainField = leftColumns[i].IsPlainField && rightColumns[i].IsPlainField
	}
	return nil
}

func (q *querySpanExtractor) extractPseudoTableFromSelectStmt(ctx *ast.SelectStmt) (*derivedTable, error) {
	if ctx == nil {
		return nil, nil
	}

	// Every SELECT has a scope, which holds its select list even without FROM.
	originalScopeCount, lambda := len(q.fromScopes), q.lambda
	q.fromScopes, q.lambda = append(q.fromScopes, fromScope{}), nil
	defer func() {
		q.fromScopes, q.lambda = q.fromScopes[:originalScopeCount], lambda
	}()
	if len(ctx.From) > 0 {
		tableSourceFrom, err := q.extractTableSourceFromFrom(ctx.From)
		if err != nil {
			return nil, err
		}
		q.fromScopes[originalScopeCount].source = tableSourceFrom
	}
	if len(ctx.ConnectBy) > 0 {
		// https://docs.snowflake.com/en/sql-reference/constructs/connect-by
		q.fromScopes[originalScopeCount].pseudo = map[string]bool{"LEVEL": true}
	}

	result := &derivedTable{
		Name:    "",
		Columns: make([]analysis.QuerySpanResult, 0),
	}

	for _, target := range ctx.Targets {
		if target == nil {
			continue
		}
		q.fromScopes[originalScopeCount].items = result.Columns
		if spread, ok := target.Expr.(*ast.UnaryExpr); ok && spread.Op == ast.UnarySpread {
			columns, err := q.spreadColumns(spread)
			if err != nil {
				return nil, err
			}
			result.Columns = append(result.Columns, columns...)
			continue
		}
		if target.Star {
			// SELECT * or SELECT t.* [EXCLUDE (cols)].
			star, ok := target.Expr.(*ast.StarExpr)
			if !ok {
				star = &ast.StarExpr{}
			}
			left, err := q.starColumns(star)
			if err != nil {
				return nil, err
			}
			left = filterIlikeColumns(left, target.Ilike)
			left = filterExcludedColumns(left, target.Exclude)
			left, err = q.applyStarReplaces(left, target.Replace)
			if err != nil {
				return nil, err
			}
			left = applyStarRenames(left, target.Rename)
			result.Columns = append(result.Columns, left...)
			continue
		}

		// Non-star target: a column reference resolves to a single source column;
		// any other expression collects every column it references.
		columnName, querySpanResult, err := q.extractQuerySpanResultFromTargetExpr(target.Expr)
		if err != nil {
			return nil, err
		}
		if !target.Alias.IsEmpty() {
			columnName = normalizeIdentifier(target.Alias)
		}
		result.Columns = append(result.Columns, analysis.QuerySpanResult{
			Name:          columnName,
			SourceColumns: querySpanResult.SourceColumns,
			IsPlainField:  querySpanResult.IsPlainField,
		})
	}

	q.fromScopes[originalScopeCount].items = result.Columns
	q.collectSelectPredicates(ctx)
	return result, nil
}

// extractQuerySpanResultFromTargetExpr resolves one non-star SELECT-list
// expression into its output name and source columns. A bare column reference
// (the IsPlainField case) is resolved against the FROM scope back to its
// physical source column; any compound expression instead unions the source
// columns of every column reference inside it (IsPlainField=false).
func (q *querySpanExtractor) extractQuerySpanResultFromTargetExpr(expr ast.Node) (string, analysis.QuerySpanResult, error) {
	inner := expr
	for {
		paren, ok := inner.(*ast.ParenExpr)
		if !ok {
			break
		}
		inner = paren.Expr
	}
	if result, ok, err := q.resolveColumn(inner); ok {
		return result.Name, result, err
	}

	// Positional column reference $N (optionally qualified, d.$1), which names
	// its result $N. Session variables ($var, Positional=false) fall through to
	// the generic path like any other opaque expression.
	if dollar, ok := inner.(*ast.DollarRef); ok && dollar.Positional {
		result, err := q.resolvePositionalRef(dollar)
		return "$" + dollar.Name, result, err
	}

	sourceColumns, err := q.collectSourceColumnsFromExpr(expr)
	if err != nil {
		return "", analysis.QuerySpanResult{}, err
	}
	name := q.exprDisplayName(expr)
	return name, analysis.QuerySpanResult{Name: name, SourceColumns: sourceColumns}, nil
}

// collectSourceColumnsFromExpr walks an arbitrary SELECT-list / predicate
// expression and unions the source columns of every column reference it
// contains. Column references are resolved against the current FROM scope;
// subqueries nested in the expression contribute their own source columns.
func (q *querySpanExtractor) collectSourceColumnsFromExpr(expr ast.Node) (analysis.ColumnSet, error) {
	result := make(analysis.ColumnSet)
	if expr == nil {
		return result, nil
	}

	var walkErr error
	q.inspectReads(expr, func(node ast.Node) bool {
		if node == nil || walkErr != nil {
			return false
		}
		if querySpanResult, ok, err := q.resolveColumn(node); ok {
			if err != nil {
				walkErr = err
				return false
			}
			result, _ = mergeColumnSet(result, querySpanResult.SourceColumns)
			return false
		}
		switch n := node.(type) {
		case *ast.DollarRef:
			// Positional $N inside a compound expression (e.g. TO_DATE($1),
			// $1 + 1) contributes the N-th FROM-scope column's lineage. Session
			// variables ($var) carry no column lineage.
			if !n.Positional {
				return true
			}
			querySpanResult, err := q.resolvePositionalRef(n)
			if err != nil {
				walkErr = err
				return false
			}
			result, _ = mergeColumnSet(result, querySpanResult.SourceColumns)
		case *ast.SubqueryExpr:
			sub, err := q.extractPseudoTableFromQueryNode(n.Query)
			if err != nil {
				walkErr = err
				return false
			}
			for _, field := range sub.querySpanResult() {
				result, _ = mergeColumnSet(result, field.SourceColumns)
			}
			return false
		case *ast.ExistsExpr:
			sub, err := q.extractPseudoTableFromQueryNode(n.Query)
			if err != nil {
				walkErr = err
				return false
			}
			if q.outputInCondition {
				// EXISTS reports whether a row comes back, not what the row holds.
				return false
			}
			for _, field := range sub.querySpanResult() {
				result, _ = mergeColumnSet(result, field.SourceColumns)
			}
			return false
		case *ast.StarExpr:
			// COUNT(*) has none, as it reads no column.
			columns, err := q.starColumns(n)
			if err != nil {
				walkErr = err
				return false
			}
			for _, column := range columns {
				mergeSourceColumnSetInto(result, column.SourceColumns)
			}
			return false
		case *ast.FuncCallExpr:
			sources, ok, err := q.scalarFunction(n)
			if err != nil {
				// It fails a query whose nested one a condition only reads.
				q.untraced = cmp.Or(q.untraced, err)
				walkErr = err
			}
			mergeSourceColumnSetInto(result, sources)
			return !ok
		default:
		}
		return true
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return result, nil
}

// takesTable reports whether an argument of call is TABLE(...), whose rows the
// function returns in a form of its own.
func takesTable(call *ast.FuncCallExpr) bool {
	return slices.ContainsFunc(call.Args, func(arg ast.Node) bool {
		if named, ok := arg.(*ast.CallArg); ok {
			arg = named.Value
		}
		_, ok := arg.(*ast.TableRef)
		return ok
	})
}

// starColumns returns the columns of star, a function's argument or what fills
// an object, as in HASH(*) and {t.* EXCLUDE a}.
func (q *querySpanExtractor) starColumns(star *ast.StarExpr) ([]analysis.QuerySpanResult, error) {
	var database, schema, table string
	if star.Qualifier != nil {
		database, schema, table = normalizeObjectName(star.Qualifier, "", "")
	}
	columns, err := q.getAllFieldsOfTableInFrom(database, schema, table)
	if err != nil {
		return nil, fmt.Errorf("failed to extract sensitive fields of the query statement: %w", err)
	}
	return filterExcludedColumns(filterIlikeColumns(columns, star.Ilike), star.Exclude), nil
}

// resolveColumn resolves the column node names, as it is or in IDENTIFIER(...),
// against the FROM scopes. ok reports whether node names a column at all.
func (q *querySpanExtractor) resolveColumn(node ast.Node) (field analysis.QuerySpanResult, ok bool, err error) {
	ref, ok := node.(*ast.ColumnRef)
	if !ok {
		if ref, ok = identifierColumn(node); !ok || q.ignoreIdentifierColumns {
			return analysis.QuerySpanResult{}, false, nil
		}
		if ref == nil {
			q.setUntraced(node)
			return analysis.QuerySpanResult{}, true, q.untraced
		}
	}
	database, schema, table, column := normalizeColumnRef(ref)
	field, err = q.getField(database, schema, table, column)
	if err != nil {
		return analysis.QuerySpanResult{}, true, fmt.Errorf("failed to check whether the column %q is sensitive: %w", column, err)
	}
	return field, true, nil
}

// identifierColumn reports whether node reads a column named by IDENTIFIER(...),
// and returns the reference its string holds. ref is nil when the text of the
// statement does not say which column that is: the argument is a variable or
// another expression, the string holds more than a column's name, or the call
// is one part of a dotted name.
//
// https://docs.snowflake.com/en/sql-reference/identifier-literal
func identifierColumn(node ast.Node) (ref *ast.ColumnRef, ok bool) {
	if access, ok := node.(*ast.AccessExpr); ok && access.Kind == ast.AccessDot {
		call, ok := access.Expr.(*ast.FuncCallExpr)
		return nil, ok && isIdentifierFunction(call)
	}
	call, ok := node.(*ast.FuncCallExpr)
	if !ok || !isIdentifierFunction(call) {
		return nil, false
	}
	text, ok := stringArgument(call)
	if !ok || !unqualified(&call.Name) || call.Distinct || len(call.OrderBy) > 0 || call.Over != nil {
		return nil, true
	}
	expr, errs := parser.ParseExpr(text)
	if len(errs) > 0 {
		return nil, true
	}
	ref, ok = expr.(*ast.ColumnRef)
	if !ok || len(ref.Parts) > 4 || ref.Loc != (ast.Loc{Start: 0, End: len(text)}) {
		return nil, true
	}
	return ref, true
}

func isIdentifierFunction(call *ast.FuncCallExpr) bool {
	return !call.Name.Name.Quoted && strings.EqualFold(call.Name.Name.Name, "IDENTIFIER")
}

// setUntraced fails the span because the text of the statement does not say
// which column node reads.
func (q *querySpanExtractor) setUntraced(node ast.Node) {
	if q.untraced == nil {
		q.untraced = fmt.Errorf("the text of the statement does not say which column %s names", q.sourceText(node))
	}
}

// exprDisplayName is the name of an unaliased expression's column: its text, in
// upper case whatever it holds, or the column that CONNECT_BY_ROOT reads.
func (q *querySpanExtractor) exprDisplayName(expr ast.Node) string {
	if root, ok := expr.(*ast.UnaryExpr); ok && root.Op == ast.UnaryConnectByRoot {
		if ref, ok := root.Expr.(*ast.ColumnRef); ok && len(ref.Parts) > 0 {
			return normalizeIdentifier(ref.Parts[len(ref.Parts)-1])
		}
	}
	return strings.ToUpper(q.sourceText(expr))
}

// sourceText returns node's text by its Loc. It is empty when the Loc is
// unusable.
func (q *querySpanExtractor) sourceText(node ast.Node) string {
	if loc := ast.NodeLoc(node); loc.End > loc.Start && loc.Start >= 0 && loc.End <= len(q.statementText) {
		if name := strings.TrimSpace(q.statementText[loc.Start:loc.End]); utf8.ValidString(name) {
			return name
		}
	}
	return ""
}

// normalizeColumnRef splits an omni ColumnRef (1-4 parts) into its normalized
// (database, schema, table, column) components. A 1-part ref is a bare column;
// 2-part is table.column; 3-part is schema.table.column; 4-part is
// database.schema.table.column.
func normalizeColumnRef(ref *ast.ColumnRef) (database, schema, table, column string) {
	if ref == nil {
		return "", "", "", ""
	}
	parts := ref.Parts
	switch len(parts) {
	case 1:
		return "", "", "", normalizeIdentifier(parts[0])
	case 2:
		return "", "", normalizeIdentifier(parts[0]), normalizeIdentifier(parts[1])
	case 3:
		return "", normalizeIdentifier(parts[0]), normalizeIdentifier(parts[1]), normalizeIdentifier(parts[2])
	case 4:
		return normalizeIdentifier(parts[0]), normalizeIdentifier(parts[1]), normalizeIdentifier(parts[2]), normalizeIdentifier(parts[3])
	default:
		if len(parts) == 0 {
			return "", "", "", ""
		}
		return "", "", "", normalizeIdentifier(parts[len(parts)-1])
	}
}

func filterExcludedColumns(columns []analysis.QuerySpanResult, exclude []ast.Ident) []analysis.QuerySpanResult {
	if len(exclude) == 0 {
		return columns
	}

	excludedColumns := make(map[string]bool, len(exclude))
	for _, columnName := range exclude {
		excludedColumns[normalizeIdentifier(columnName)] = true
	}

	var result []analysis.QuerySpanResult
	for _, column := range columns {
		if !excludedColumns[column.Name] {
			result = append(result, column)
		}
	}
	return result
}

// extractTableSourceFromFrom resolves a FROM clause (a list of *ast.TableRef and
// *ast.JoinExpr items) into a single combined table source exposing every column
// it provides. Multiple top-level FROM items are an implicit CROSS JOIN, so
// their columns are concatenated into one pseudo-table. A single FROM item is returned as-is so
// its alias/name is preserved for qualified column resolution; two or more items
// collapse into an unnamed pseudo-table.
func (q *querySpanExtractor) extractTableSourceFromFrom(froms []ast.Node) (tableSource, error) {
	var result tableSource
	owned := false
	for _, item := range froms {
		tableSource, err := q.extractTableSourceFromItem(item)
		if err != nil {
			return nil, err
		}
		if tableSource == nil {
			continue
		}
		// Comma-list FROM items merge into one unnamed scope for positional/star
		// purposes; record each named item as a scope member so qualified
		// references (alias.col, table.col) keep resolving, from a later
		// LATERAL item too — the same fallback JOIN trees use.
		q.addJoinMember(item, tableSource)
		if result == nil {
			result, owned = tableSource, isJoin(item)
			continue
		}
		result, owned = joinColumns(result, tableSource, owned), true
	}
	return result, nil
}

func (q *querySpanExtractor) extractTableSourceFromItem(item ast.Node) (tableSource, error) {
	switch n := item.(type) {
	case *ast.TableRef:
		return q.extractTableSourceFromTableRef(n)
	case *ast.JoinExpr:
		return q.extractTableSourceFromJoin(n)
	default:
		return nil, nil
	}
}

func (q *querySpanExtractor) extractTableSourceFromJoin(join *ast.JoinExpr) (tableSource, error) {
	if join == nil {
		return nil, nil
	}
	left, err := q.extractTableSourceFromItem(join.Left)
	if err != nil {
		return nil, fmt.Errorf("failed to extract sensitive fields of the left part of the join: %w", err)
	}
	if left != nil {
		q.addJoinMember(join.Left, left)
	}
	right, err := q.extractTableSourceFromItem(join.Right)
	if err != nil {
		return nil, fmt.Errorf("failed to extract sensitive fields of the right part of the join: %w", err)
	}
	if right != nil {
		q.addJoinMember(join.Right, right)
	}

	var leftColumns, rightColumns []analysis.QuerySpanResult
	if left != nil {
		leftColumns = left.querySpanResult()
	}
	if right != nil {
		rightColumns = right.querySpanResult()
	}

	// Snowflake has 6 join types: INNER, LEFT OUTER, RIGHT OUTER, FULL OUTER,
	// CROSS, and NATURAL. NATURAL JOIN and JOIN ... USING collapse the shared
	// join keys to a single output column; getting the collapse wrong is worse
	// than wrong lineage, because a duplicated shared column shifts every later
	// positional mask by one.

	if join.Natural {
		// NATURAL JOIN: each shared column appears once, carrying the lineage of
		// BOTH sides. Left columns keep their order, then the right-only
		// columns follow.
		rightIndexByName := make(map[string]int, len(rightColumns))
		for i, rightColumn := range rightColumns {
			if _, ok := rightIndexByName[rightColumn.Name]; !ok {
				rightIndexByName[rightColumn.Name] = i
			}
		}
		sharedNames := make(map[string]bool)
		var result []analysis.QuerySpanResult
		for _, leftColumn := range leftColumns {
			if i, ok := rightIndexByName[leftColumn.Name]; ok {
				sharedNames[leftColumn.Name] = true
				leftColumn.SourceColumns, _ = mergeColumnSet(leftColumn.SourceColumns, rightColumns[i].SourceColumns)
			}
			result = append(result, leftColumn)
		}
		for _, rightColumn := range rightColumns {
			if !sharedNames[rightColumn.Name] {
				result = append(result, rightColumn)
			}
		}
		for _, column := range result {
			if sharedNames[column.Name] {
				mergeSourceColumnSetInto(q.predicateColumns, column.SourceColumns)
			}
		}
		joined := &derivedTable{
			Name:    "",
			Columns: result,
		}
		q.collectJoinConditions(join, joined)
		return joined, nil
	}

	if len(join.Using) > 0 {
		// JOIN ... USING (cols): per
		// https://docs.snowflake.com/en/sql-reference/constructs/join the output
		// contains the USING columns first (in the order specified, each ONCE,
		// carrying the merged lineage of both sides), then the left table
		// columns not in USING, then the right table columns not in USING.
		usingNames := make([]string, 0, len(join.Using))
		usingSet := make(map[string]bool, len(join.Using))
		for _, col := range join.Using {
			name := normalizeIdentifier(col)
			if usingSet[name] {
				// Defensive: a duplicated USING column is invalid SQL; keep one.
				continue
			}
			usingSet[name] = true
			usingNames = append(usingNames, name)
		}

		result := make([]analysis.QuerySpanResult, 0, len(leftColumns)+len(rightColumns))
		for _, name := range usingNames {
			var merged *analysis.QuerySpanResult
			for _, leftColumn := range leftColumns {
				if leftColumn.Name == name {
					columnCopy := leftColumn
					merged = &columnCopy
					break
				}
			}
			for _, rightColumn := range rightColumns {
				if rightColumn.Name == name {
					if merged == nil {
						columnCopy := rightColumn
						merged = &columnCopy
					} else {
						merged.SourceColumns, _ = mergeColumnSet(merged.SourceColumns, rightColumn.SourceColumns)
					}
					break
				}
			}
			if merged == nil {
				// The USING column resolves on neither side (invalid SQL or an
				// unresolvable source); emit an empty-lineage column to keep the
				// positional column count stable.
				merged = &analysis.QuerySpanResult{
					Name:          name,
					SourceColumns: make(analysis.ColumnSet),
					IsPlainField:  false,
				}
			}
			mergeSourceColumnSetInto(q.predicateColumns, merged.SourceColumns)
			result = append(result, *merged)
		}
		for _, leftColumn := range leftColumns {
			if !usingSet[leftColumn.Name] {
				result = append(result, leftColumn)
			}
		}
		for _, rightColumn := range rightColumns {
			if !usingSet[rightColumn.Name] {
				result = append(result, rightColumn)
			}
		}
		joined := &derivedTable{
			Name:    "",
			Columns: result,
		}
		q.collectJoinConditions(join, joined)
		return joined, nil
	}

	joined := joinColumns(left, right, isJoin(join.Left))
	q.collectJoinConditions(join, joined)
	return joined, nil
}

func isJoin(item ast.Node) bool {
	_, ok := item.(*ast.JoinExpr)
	return ok
}

// joinColumns returns the columns of left and then of right. When owned, left
// was made by a join, which nothing else reads, and the columns grow in place,
// so that a chain of joins does not copy its columns again at every join.
func joinColumns(left, right tableSource, owned bool) *derivedTable {
	var columns []analysis.QuerySpanResult
	if left != nil {
		columns = left.querySpanResult()
	}
	if !owned {
		columns = slices.Clip(columns)
	}
	if right != nil {
		columns = append(columns, right.querySpanResult()...)
	}
	return &derivedTable{Columns: columns}
}

func (q *querySpanExtractor) extractTableSourceFromTableRef(ref *ast.TableRef) (tableSource, error) {
	if ref == nil {
		return nil, nil
	}

	// FAIL CLOSED on a source whose columns the catalog does not tell, wherever
	// in the statement it is: its columns' names say nothing of what they hold.
	if ref.Stage != nil || ref.SemanticView != nil || ref.Resample != nil || ref.FuncCall != nil && takesTable(ref.FuncCall) {
		q.untraced = cmp.Or(q.untraced, errors.New("stages, semantic views, RESAMPLE and functions of a table are not supported for query span extraction yet"))
		return nil, q.untraced
	}

	if ref.Pivot != nil || ref.Unpivot != nil || ref.MatchRecognize != nil {
		return q.extractClauseTable(ref)
	}

	var result []analysis.QuerySpanResult
	// underlying keeps the resolved (named) table source so an unaliased
	// reference retains its identity — qualified references (T2.B, T2.*) must
	// resolve by the original table name.
	var underlying tableSource

	switch {
	case ref.Name != nil:
		name, err := parser.WrittenName(ref.Name)
		if err != nil {
			return nil, err
		}
		tableSource, err := q.findTable(name)
		if err != nil {
			return nil, err
		}
		if ref.Changes != nil {
			tableSource = withChangeColumns(tableSource, changeColumns)
		}
		underlying = tableSource
		result = append(result, tableSource.querySpanResult()...)
	case ref.Subquery != nil:
		tableSource, err := q.extractPseudoTableFromQueryNode(ref.Subquery)
		if err != nil {
			return nil, fmt.Errorf("failed to extract sensitive fields of subquery in FROM: %w", err)
		}
		result = append(result, tableSource.querySpanResult()...)
	case ref.FuncCall != nil:
		function, err := q.tableFunction(ref.FuncCall)
		if err != nil {
			return nil, err
		}
		underlying = function
		result = append(result, function.Columns...)
	default:
		result = nil
	}

	// If the table reference carries an alias, expose its columns under the alias
	// name so qualified column references (alias.column) resolve to it.
	if !ref.Alias.IsEmpty() {
		return aliased(ref.Alias, ref.Columns, result), nil
	}

	// No alias: keep the resolved table source (with its real name) so
	// qualified lookups by the original table name still match.
	if underlying != nil {
		return underlying, nil
	}

	return &derivedTable{
		Name:    "",
		Columns: result,
	}, nil
}

// aliased returns columns, which the caller owns, as the relation alias names. A
// derived column list (AS D(X, Y)) renames the first of them in order, keeping
// their lineage.
func aliased(alias ast.Ident, names []ast.Ident, columns []analysis.QuerySpanResult) *derivedTable {
	for i, name := range names[:min(len(names), len(columns))] {
		columns[i].Name = normalizeIdentifier(name)
	}
	return &derivedTable{Name: normalizeIdentifier(alias), Columns: columns}
}

// findTable returns the CTE, table, view or stream objectName names.
func (q *querySpanExtractor) findTable(objectName *ast.ObjectName) (tableSource, error) {
	if unqualified(objectName) {
		if cte := q.cteNamed(normalizeIdentifier(objectName.Name)); cte != nil {
			mergeSourceColumnSetInto(q.predicateColumns, q.ctePredicateColumns[cte])
			return cte, nil
		}
	}
	var notFound error
	for _, r := range q.candidates(objectName, !q.inView) {
		table, err := q.resolveTable(r.Database, r.Schema, r.Table)
		if err == nil {
			return q.relation(r, table)
		}
		notFound = cmp.Or(notFound, err)
	}
	return nil, notFound
}

func (q *querySpanExtractor) getAllFieldsOfTableInFrom(normalizedDatabaseName, normalizedSchemaName, normalizedTableName string) ([]analysis.QuerySpanResult, error) {
	type maskType = uint8
	const (
		maskNone         maskType = 0
		maskDatabaseName maskType = 1 << iota
		maskSchemaName
		maskTableName
	)
	mask := maskNone
	if normalizedTableName != "" {
		mask |= maskTableName
	}
	if normalizedSchemaName != "" {
		if mask&maskTableName == 0 {
			return nil, fmt.Errorf(`table name %s is specified without column name`, normalizedTableName)
		}
		mask |= maskSchemaName
	}
	if normalizedDatabaseName != "" {
		if mask&maskSchemaName == 0 {
			return nil, fmt.Errorf(`database name %s is specified without schema name`, normalizedDatabaseName)
		}
		mask |= maskDatabaseName
	}

	var result []analysis.QuerySpanResult

	for i := len(q.fromScopes) - 1; i >= 0; i-- {
		for _, tableSource := range q.fromScopes[i].candidates(mask&maskTableName != 0) {
			if mask&maskDatabaseName != 0 && normalizedDatabaseName != tableSource.databaseName() {
				continue
			}
			if mask&maskSchemaName != 0 && normalizedSchemaName != tableSource.schemaName() {
				continue
			}
			if mask&maskTableName != 0 && normalizedTableName != tableSource.tableName() {
				continue
			}
			result = append(result, tableSource.querySpanResult()...)
			return result, nil
		}
	}

	return nil, fmt.Errorf(`no matching table %q.%q.%q`, normalizedDatabaseName, normalizedSchemaName, normalizedTableName)
}

// getField returns the first column matching the reference, searching the FROM
// scopes from the innermost out.
func (q *querySpanExtractor) getField(normalizedDatabaseName, normalizedSchemaName, normalizedTableName, normalizedColumnName string) (analysis.QuerySpanResult, error) {
	type maskType = uint8
	const (
		maskNone         maskType = 0
		maskDatabaseName maskType = 1 << iota
		maskSchemaName
		maskTableName
		maskColumnName
	)
	mask := maskNone
	if normalizedColumnName != "" {
		mask |= maskColumnName
	}
	if normalizedTableName != "" {
		if mask&maskColumnName == 0 {
			return analysis.QuerySpanResult{}, fmt.Errorf(`table name %s is specified without column name`, normalizedTableName)
		}
		mask |= maskTableName
	}
	if normalizedSchemaName != "" {
		if mask&maskTableName == 0 {
			return analysis.QuerySpanResult{}, fmt.Errorf(`schema name %s is specified without table name`, normalizedSchemaName)
		}
		mask |= maskSchemaName
	}
	if normalizedDatabaseName != "" {
		if mask&maskSchemaName == 0 {
			return analysis.QuerySpanResult{}, fmt.Errorf(`database name %s is specified without schema name`, normalizedDatabaseName)
		}
		mask |= maskDatabaseName
	}

	if mask == maskNone {
		return analysis.QuerySpanResult{}, fmt.Errorf(`no object name is specified`)
	}
	if mask == maskColumnName && q.parameters[normalizedColumnName] {
		return analysis.QuerySpanResult{Name: normalizedColumnName, SourceColumns: analysis.ColumnSet{argument: true}}, nil
	}

	// Within one scope the first match wins. It is safe if two relations of a scope have the same column name, because the executor
	// will throw a compilation error if the column name is ambiguous.
	// For example, there are two tables T1 and T2, and both of them have a column named "C1". The following query will throw
	// a compilation error:
	// SELECT C1 FROM T1, T2;
	//
	// But users can specify the table name to avoid the compilation error:
	// SELECT T1.C1 FROM T1, T2;
	//
	// Further more, users can not use the original table name if they specify the alias name:
	// SELECT T1.C1 FROM T1 AS T3, T2; -- invalid identifier 'ADDRESS.ID'

	for i := len(q.fromScopes) - 1; i >= 0; i-- {
		if q.fromScopes[i].pseudo[normalizedColumnName] {
			return analysis.QuerySpanResult{Name: normalizedColumnName, SourceColumns: analysis.ColumnSet{}}, nil
		}
		for _, tableSource := range q.fromScopes[i].candidates(mask&maskTableName != 0) {
			if mask&maskDatabaseName != 0 && normalizedDatabaseName != tableSource.databaseName() {
				continue
			}
			if mask&maskSchemaName != 0 && normalizedSchemaName != tableSource.schemaName() {
				continue
			}
			if mask&maskTableName != 0 && normalizedTableName != tableSource.tableName() {
				continue
			}
			if fields := columnsNamed(tableSource, func(name string) bool { return name == normalizedColumnName }); len(fields) > 0 {
				return fields[0], nil
			}
		}
		// An alias of the SELECT gives way to a column of its FROM clause, and
		// goes before one of an outer query. A nested query does not see it.
		if i == len(q.fromScopes)-1 && normalizedTableName == "" {
			for _, item := range q.fromScopes[i].items {
				if item.Name == normalizedColumnName {
					return item, nil
				}
			}
		}
	}

	return analysis.QuerySpanResult{}, fmt.Errorf(`no matching column %q.%q.%q.%q`, normalizedDatabaseName, normalizedSchemaName, normalizedTableName, normalizedColumnName)
}

// readsSystemAlone reports whether system views are all that sources names,
// without a function of a user, which may read any table.
func (q *querySpanExtractor) readsSystemAlone(sources *namedSources) bool {
	if len(sources.tables) == 0 {
		return false
	}
	for r := range tableResources(sources.tables, q.defaultDatbase, q.defaultSchema) {
		if !isSystemResource(r) {
			return false
		}
	}
	return !slices.ContainsFunc(sources.calls, func(call *ast.FuncCallExpr) bool {
		functions, err := q.functionsOf(call, false)
		return len(functions) > 0 || err != nil
	})
}

// isSystemResource reports whether r is a system view of its database.
//
// https://docs.snowflake.com/en/sql-reference/info-schema
func isSystemResource(r analysis.ColumnResource) bool {
	return r.Schema == informationSchema
}

// resolvePositionalRef resolves a positional column reference $N (optionally
// qualified, d.$1) to the N-th column of the FROM scope (or of the qualified
// relation): errors on a non-numeric, < 1, or out-of-range position.
func (q *querySpanExtractor) resolvePositionalRef(dollar *ast.DollarRef) (analysis.QuerySpanResult, error) {
	position, err := strconv.Atoi(dollar.Name)
	if err != nil {
		return analysis.QuerySpanResult{}, fmt.Errorf("failed to parse column position %q to integer: %w", dollar.Name, err)
	}
	if position < 1 {
		return analysis.QuerySpanResult{}, fmt.Errorf("column position %d is invalid because it is less than 1", position)
	}
	var normalizedDatabaseName, normalizedSchemaName, normalizedTableName string
	if dollar.Qualifier != nil {
		normalizedDatabaseName, normalizedSchemaName, normalizedTableName = normalizeObjectName(dollar.Qualifier, "", "")
	}
	left, err := q.getAllFieldsOfTableInFrom(normalizedDatabaseName, normalizedSchemaName, normalizedTableName)
	if err != nil {
		return analysis.QuerySpanResult{}, fmt.Errorf("failed to resolve positional column reference $%s: %w", dollar.Name, err)
	}
	if position > len(left) {
		return analysis.QuerySpanResult{}, fmt.Errorf("column position $%d is invalid: the FROM clause only returns %d columns", position, len(left))
	}
	return left[position-1], nil
}

// applyStarRenames applies the `SELECT * RENAME (col AS alias, ...)` transform
// to a star expansion: the matching result columns keep their lineage but take
// the alias as their output name (Snowflake returns the renamed column).
// Matching uses normalized identifiers, like the rest of the resolver.
func applyStarRenames(columns []analysis.QuerySpanResult, renames []ast.StarRename) []analysis.QuerySpanResult {
	if len(renames) == 0 {
		return columns
	}
	aliasByColumn := make(map[string]string, len(renames))
	for _, r := range renames {
		aliasByColumn[normalizeIdentifier(r.Col)] = normalizeIdentifier(r.Alias)
	}
	// Copy before renaming: columns may be the FROM-scope table source's
	// internal slice (getAllFieldsOfTableInFrom returns it directly,
	// and pseudoTable documents that callers must copy before modifying);
	// mutating it in place would corrupt the scope for later references.
	renamed := make([]analysis.QuerySpanResult, len(columns))
	copy(renamed, columns)
	for i := range renamed {
		if alias, ok := aliasByColumn[renamed[i].Name]; ok {
			renamed[i].Name = alias
		}
	}
	return renamed
}

// filterIlikeColumns applies the `SELECT * ILIKE '<pattern>'` transform: only
// columns whose name matches the pattern (case-insensitive; % = any run,
// _ = any single character) survive the star expansion. Applied FIRST, before
// EXCLUDE/REPLACE/RENAME, per the documented transform order. The positional
// masker depends on the span matching the actual result-set shape, so this
// must genuinely filter (not over-attribute).
func filterIlikeColumns(columns []analysis.QuerySpanResult, pattern *ast.Literal) []analysis.QuerySpanResult {
	if pattern == nil {
		return columns
	}
	matcher := ilikeMatcher(pattern.Value)
	filtered := make([]analysis.QuerySpanResult, 0, len(columns))
	for _, column := range columns {
		if matcher(column.Name) {
			filtered = append(filtered, column)
		}
	}
	return filtered
}

// ilikeMatcher compiles a Snowflake ILIKE pattern into a case-insensitive
// matcher over the whole name (% -> any run, _ -> any single rune). Go regexp
// (?i) covers ASCII case-insensitivity; it does not replicate Snowflake SQL
// collation for non-ASCII identifiers (low risk: column names are near-always
// ASCII).
func ilikeMatcher(pattern string) func(string) bool {
	var sb strings.Builder
	sb.WriteString(`(?is)\A`)
	for _, r := range pattern {
		switch r {
		case '%':
			sb.WriteString(`.*`)
		case '_':
			sb.WriteString(`.`)
		default:
			sb.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	sb.WriteString(`\z`)
	re, err := regexp.Compile(sb.String())
	if err != nil {
		// A pattern that fails to compile matches nothing (fail closed).
		return func(string) bool { return false }
	}
	return re.MatchString
}

// applyStarReplaces applies the `SELECT * REPLACE (expr AS col, ...)` transform
// to a star expansion: the matching result column keeps its position and name
// but its lineage becomes the replacement EXPRESSION's source columns
// (Snowflake returns expr in place of the original column value). Copy-on-write
// like applyStarRenames — the input may be a table source's internal slice.
func (q *querySpanExtractor) applyStarReplaces(columns []analysis.QuerySpanResult, replaces []ast.StarReplace) ([]analysis.QuerySpanResult, error) {
	if len(replaces) == 0 {
		return columns, nil
	}
	exprByColumn := make(map[string]ast.Node, len(replaces))
	for _, r := range replaces {
		exprByColumn[normalizeIdentifier(r.Col)] = r.Expr
	}
	replaced := make([]analysis.QuerySpanResult, len(columns))
	copy(replaced, columns)
	for i := range replaced {
		expr, ok := exprByColumn[replaced[i].Name]
		if !ok {
			continue
		}
		sourceColumns, err := q.collectSourceColumnsFromExpr(expr)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve star REPLACE expression for column %q: %w", replaced[i].Name, err)
		}
		replaced[i].SourceColumns = sourceColumns
		replaced[i].IsPlainField = false
	}
	return replaced, nil
}
