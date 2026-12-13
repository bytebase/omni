package analysis

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// Table is a table as the catalog describes it.
type Table struct {
	// Name is the table's name as the catalog spells it.
	Name string
	// Columns are the column names in table order.
	Columns []string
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
}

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
	// querySpanResult returns the relation's columns. A derivedTable returns
	// its own slice, which callers must copy before modifying.
	querySpanResult() []analysis.QuerySpanResult
}

// derivedTable is a derived relation: a CTE, subquery, or join.
type derivedTable struct {
	Name    string
	Columns []analysis.QuerySpanResult
}

func (p *derivedTable) tableName() string                           { return p.Name }
func (*derivedTable) schemaName() string                            { return "" }
func (*derivedTable) databaseName() string                          { return "" }
func (p *derivedTable) querySpanResult() []analysis.QuerySpanResult { return p.Columns }

// catalogTable is a catalog table; each column is its own plain source.
type catalogTable struct {
	Database string
	Schema   string
	Name     string
	Columns  []string
}

func (p *catalogTable) tableName() string    { return p.Name }
func (p *catalogTable) schemaName() string   { return p.Schema }
func (p *catalogTable) databaseName() string { return p.Database }

func (p *catalogTable) querySpanResult() []analysis.QuerySpanResult {
	result := make([]analysis.QuerySpanResult, 0, len(p.Columns))
	for _, column := range p.Columns {
		result = append(result, p.column(column))
	}
	return result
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
	q := newQuerySpanExtractor(opts.DefaultDatabase, opts.DefaultSchema, opts.ResolveTable, opts.IgnoreCaseSensitive)
	q.schemaSelected = opts.DefaultSchema != ""
	span, err := q.getQuerySpan(statement)
	return span, q.use, err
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

	resolveTable tableResolver
	// Private fields.
	// ctes is used to record the common table expressions (CTEs) in the query.
	// It should be shrunk to 0 after each query span extraction.
	ctes []*derivedTable

	// fromScopes holds the FROM clause of each enclosing SELECT, outermost
	// first. A column reference resolves in the innermost scope that has it,
	// so an outer scope answers only a correlated reference.
	fromScopes []fromScope

	// statementText is the single statement being extracted; expression result
	// names slice it by node Loc.
	statementText string

	// accessTables are the tables the statement names, which a condition
	// column that cannot be resolved is matched against by name.
	accessTables analysis.ColumnSet
	// tableColumns caches the catalog columns of accessTables.
	tableColumns map[analysis.ColumnResource]*catalogTable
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
	// items is the SELECT's select list, which a condition may name by alias.
	items []analysis.QuerySpanResult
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

// addJoinMember records a named relation of the FROM clause being extracted.
func (q *querySpanExtractor) addJoinMember(member tableSource) {
	scope := &q.fromScopes[len(q.fromScopes)-1]
	scope.members = append(scope.members, member)
}

func newQuerySpanExtractor(defaultDatabase, defaultSchema string, resolveTable tableResolver, ignoreCaseSensitive bool) *querySpanExtractor {
	if defaultSchema == "" {
		// Fall back to the default schema `PUBLIC`.
		// Reference: https://docs.snowflake.com/en/sql-reference/name-resolution#name-resolution-in-queries
		defaultSchema = "PUBLIC"
	}
	return &querySpanExtractor{
		defaultDatbase:      defaultDatabase,
		defaultSchema:       defaultSchema,
		ignoreCaseSensitive: ignoreCaseSensitive,
		resolveTable:        resolveTable,
		tableColumns:        make(map[analysis.ColumnResource]*catalogTable),
		predicateColumns:    make(analysis.ColumnSet),
		ctePredicateColumns: make(map[*derivedTable]analysis.ColumnSet),
	}
}

func (q *querySpanExtractor) getQuerySpan(statement string) (*analysis.ResolvedSpan, error) {
	q.statementText = statement

	file, err := parser.Parse(statement)
	if err != nil {
		return nil, err
	}
	if file == nil || len(file.Stmts) == 0 {
		return nil, nil
	}
	if len(file.Stmts) != 1 {
		return nil, fmt.Errorf("expected exactly 1 statement, got %d", len(file.Stmts))
	}

	node := file.Stmts[0]
	if use, ok := node.(*ast.UseStmt); ok {
		database, schema := useTarget(use)
		// The driver sets the selected schema, or PUBLIC, before each
		// statement, relative to the current database, so a USE carries only
		// its database to the next statement. Setting PUBLIC fails in a
		// database without it and leaves this USE's schema in place, which
		// the span cannot tell, so such a USE is refused when no schema is
		// selected.
		if schema != "" && schema != "PUBLIC" && !q.schemaSelected {
			return &analysis.ResolvedSpan{Type: analysis.QueryTypeUnknown, SourceColumns: analysis.ColumnSet{}, Results: []analysis.QuerySpanResult{}}, nil
		}
		q.use = database
	}

	accessTables := getAccessTables(q.defaultDatbase, q.defaultSchema, node)
	q.accessTables = accessTables
	// We do not support simultaneous access to the system table and the user table
	// because we do not synchronize the schema of the system table.
	// As a result, we exclude getting query span results for accessing only the system table.
	allSystems, mixed := isMixedQuery(accessTables, q.ignoreCaseSensitive)
	if mixed {
		return nil, errMixUserSystemTables
	}

	queryType := QueryTypeOf(node)
	// A SELECT/set-op that touches only system tables is reclassified as
	// SelectInfoSchema.
	if queryType == analysis.Select && allSystems {
		queryType = analysis.SelectInfoSchema
	}

	if queryType != analysis.Select {
		return &analysis.ResolvedSpan{
			Type:          queryType,
			SourceColumns: accessTables,
			Results:       []analysis.QuerySpanResult{},
		}, nil
	}

	// USE, SET and UNSET are session commands that QueryTypeOf classifies as
	// Select, but they are not query expressions and produce no result columns.
	switch node.(type) {
	case *ast.UseStmt, *ast.SetStmt, *ast.UnsetStmt:
		return &analysis.ResolvedSpan{
			Type:          queryType,
			SourceColumns: accessTables,
			Results:       []analysis.QuerySpanResult{},
		}, nil
	default:
	}

	result, err := q.extractPseudoTableFromQueryNode(node)
	if err != nil {
		return nil, &resolveError{Type: queryType, SourceColumns: accessTables, Err: err}
	}

	return &analysis.ResolvedSpan{
		Type:             queryType,
		SourceColumns:    accessTables,
		Results:          result.querySpanResult(),
		PredicateColumns: q.predicateColumns,
	}, nil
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
	case ast.UseDatabase:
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
// expression node: a *ast.SelectStmt (optionally carrying a WITH clause) or a
// *ast.SetOperationStmt.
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
		// LEFTMOST SelectStmt, but its CTEs are visible to EVERY operand. Hoist them over
		// the whole set-op extraction; the leftmost SelectStmt pushes them
		// again during its own extraction, which is harmless shadowing.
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
	case *ast.ResultScanStmt:
		// FAIL CLOSED: a result-pipe (->>) query reads the previous statement's
		// result set, which has no resolvable schema here; resolving the trailing
		// SELECT against $1 would produce wrong lineage. Same posture as PIVOT.
		return nil, errors.New("result-pipe (->>) statements are not supported for query span extraction yet")
	case *ast.ShowStmt:
		// Only reachable for SHOW ... ->> <query> (a plain SHOW classifies
		// SelectInfoSchema and returns before extraction). Same fail-closed
		// posture as ResultScanStmt: $1's schema is not resolvable.
		return nil, errors.New("result-pipe (->>) statements are not supported for query span extraction yet")
	default:
		return nil, fmt.Errorf("unsupported query node type %T", node)
	}
}

// leftmostSelect descends a set-operation chain's left spine to the SelectStmt
// that textually leads the statement (where omni attaches a leading WITH).
func leftmostSelect(node ast.Node) *ast.SelectStmt {
	switch n := node.(type) {
	case *ast.SelectStmt:
		return n
	case *ast.SetOperationStmt:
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
		readerPredicateColumns := q.predicateColumns
		q.predicateColumns = make(analysis.ColumnSet)
		err := q.extractCTE(cte, recursiveWith)
		ctePredicateColumns := q.predicateColumns
		q.predicateColumns = readerPredicateColumns
		if err != nil {
			return err
		}
		q.ctePredicateColumns[q.ctes[len(q.ctes)-1]] = ctePredicateColumns
	}
	return nil
}

func (q *querySpanExtractor) extractCTE(cte *ast.CTE, recursiveWith bool) error {
	normalizedCTEName := normalizeIdentifier(cte.Name)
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

// queryNodeHasSetOperation reports whether a CTE body is (or wraps) a
// set-operation, which Snowflake treats as recursive-capable. omni nests
// set-ops as *ast.SetOperationStmt; a leading WITH-bearing SELECT whose body is
// a set-op is not representable here (omni hangs WITH on the SelectStmt), so a
// plain check of the top node suffices.
func queryNodeHasSetOperation(node ast.Node) bool {
	_, ok := node.(*ast.SetOperationStmt)
	return ok
}

// setOpChainHasByName reports whether any set operation in a (possibly nested)
// set-operation chain uses the BY NAME column-matching mode.
func setOpChainHasByName(node ast.Node) bool {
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
	setOp, ok := cte.Query.(*ast.SetOperationStmt)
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
	originalScopeCount := len(q.fromScopes)
	q.fromScopes = append(q.fromScopes, fromScope{})
	defer func() {
		q.fromScopes = q.fromScopes[:originalScopeCount]
	}()
	if len(ctx.From) > 0 {
		tableSourceFrom, err := q.extractTableSourceFromFrom(ctx.From)
		if err != nil {
			return nil, err
		}
		q.fromScopes[originalScopeCount].source = tableSourceFrom
	}

	result := &derivedTable{
		Name:    "",
		Columns: make([]analysis.QuerySpanResult, 0),
	}

	for _, target := range ctx.Targets {
		if target == nil {
			continue
		}
		if target.Star {
			// SELECT * or SELECT t.* [EXCLUDE (cols)].
			var normalizedDatabaseName, normalizedSchemaName, normalizedTableName string
			if star, ok := target.Expr.(*ast.StarExpr); ok && star != nil && star.Qualifier != nil {
				normalizedDatabaseName, normalizedSchemaName, normalizedTableName = normalizeObjectName(star.Qualifier, "", "")
			}
			left, err := q.getAllFieldsOfTableInFromOrOuterCTE(normalizedDatabaseName, normalizedSchemaName, normalizedTableName)
			if err != nil {
				return nil, fmt.Errorf("failed to extract sensitive fields of the query statement: %w", err)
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
	for {
		paren, ok := expr.(*ast.ParenExpr)
		if !ok {
			break
		}
		expr = paren.Expr
	}
	if colRef, ok := expr.(*ast.ColumnRef); ok {
		normalizedDatabaseName, normalizedSchemaName, normalizedTableName, normalizedColumnName := normalizeColumnRef(colRef)
		querySpanResult, err := q.getField(normalizedDatabaseName, normalizedSchemaName, normalizedTableName, normalizedColumnName)
		if err != nil {
			return "", analysis.QuerySpanResult{}, fmt.Errorf("failed to check whether the column %q is sensitive: %w", normalizedColumnName, err)
		}
		return querySpanResult.Name, querySpanResult, nil
	}

	// Positional column reference $N (optionally qualified, d.$1). Session
	// variables ($var, Positional=false) fall through to the generic path like
	// any other opaque expression.
	if dollar, ok := expr.(*ast.DollarRef); ok && dollar.Positional {
		querySpanResult, err := q.resolvePositionalRef(dollar)
		if err != nil {
			return "", analysis.QuerySpanResult{}, err
		}
		return querySpanResult.Name, querySpanResult, nil
	}

	name := q.exprDisplayName(expr)
	sourceColumns, err := q.collectSourceColumnsFromExpr(expr)
	if err != nil {
		return "", analysis.QuerySpanResult{}, err
	}
	return name, analysis.QuerySpanResult{
		Name:          name,
		SourceColumns: sourceColumns,
		IsPlainField:  false,
	}, nil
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
	ast.Inspect(expr, func(node ast.Node) bool {
		if node == nil || walkErr != nil {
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
		case *ast.ColumnRef:
			normalizedDatabaseName, normalizedSchemaName, normalizedTableName, normalizedColumnName := normalizeColumnRef(n)
			querySpanResult, err := q.getField(normalizedDatabaseName, normalizedSchemaName, normalizedTableName, normalizedColumnName)
			if err != nil {
				walkErr = fmt.Errorf("failed to check whether the column %q is sensitive: %w", normalizedColumnName, err)
				return false
			}
			result, _ = mergeColumnSet(result, querySpanResult.SourceColumns)
			return false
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
			// COUNT(*) and similar: a star with no resolvable column contributes no
			// specific source column.
			return false
		default:
		}
		return true
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return result, nil
}

// exprDisplayName picks the output column name for an unaliased non-star
// target: the trailing part of a column reference, or else the expression's
// source text by its Loc, which for a binary expression starts at the
// operator. It is empty when the Loc is unusable.
func (q *querySpanExtractor) exprDisplayName(expr ast.Node) string {
	switch e := expr.(type) {
	case *ast.ColumnRef:
		if len(e.Parts) > 0 {
			return normalizeIdentifier(e.Parts[len(e.Parts)-1])
		}
	case *ast.ParenExpr:
		return q.exprDisplayName(e.Expr)
	case *ast.CastExpr:
		return q.exprDisplayName(e.Expr)
	case *ast.CollateExpr:
		return q.exprDisplayName(e.Expr)
	default:
	}
	if loc := ast.NodeLoc(expr); loc.End > loc.Start && loc.Start >= 0 && loc.End <= len(q.statementText) {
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
		q.addJoinMember(tableSource)
		if result == nil {
			result = tableSource
			continue
		}
		result = &derivedTable{
			Name:    "",
			Columns: slices.Concat(result.querySpanResult(), tableSource.querySpanResult()),
		}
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
		q.addJoinMember(left)
	}
	right, err := q.extractTableSourceFromItem(join.Right)
	if err != nil {
		return nil, fmt.Errorf("failed to extract sensitive fields of the right part of the join: %w", err)
	}
	if right != nil {
		q.addJoinMember(right)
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

		var result []analysis.QuerySpanResult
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

	joined := &derivedTable{
		Name:    "",
		Columns: slices.Concat(leftColumns, rightColumns),
	}
	q.collectJoinConditions(join, joined)
	return joined, nil
}

func (q *querySpanExtractor) extractTableSourceFromTableRef(ref *ast.TableRef) (tableSource, error) {
	if ref == nil {
		return nil, nil
	}

	// FAIL CLOSED on PIVOT/UNPIVOT: the pivoted relation's projection (dynamic
	// pivot columns) is not modeled here yet, so resolving the bare base table
	// would silently produce wrong lineage/positions for masking. Returning an
	// error makes the caller degrade explicitly instead.
	if ref.Pivot != nil || ref.Unpivot != nil || ref.Nested != nil {
		return nil, errors.New("PIVOT/UNPIVOT table sources are not supported for query span extraction yet")
	}
	// MATCH_RECOGNIZE replaces the relation's columns with its PARTITION BY
	// expressions and MEASURES (ONE ROW PER MATCH, the default), or appends
	// the MEASURES to them (ALL ROWS PER MATCH), which the resolver does not
	// model; fail closed like PIVOT.
	// https://docs.snowflake.com/en/sql-reference/constructs/match_recognize
	if ref.MatchRecognize != nil {
		return nil, errors.New("MATCH_RECOGNIZE table sources are not supported for query span extraction yet")
	}

	var result []analysis.QuerySpanResult
	// underlying keeps the resolved (named) table source so an unaliased
	// reference retains its identity — qualified references (T2.B, T2.*) must
	// resolve by the original table name.
	var underlying tableSource

	switch {
	case ref.Name != nil:
		_, tableSource, err := q.findTableSchema(ref.Name, q.defaultDatbase, q.defaultSchema)
		if err != nil {
			return nil, err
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
		// NOTE(zp): In data-warehouse, defining a table function that returns
		// multiple rows is widespread; we should parse the function definition to
		// extract the sensitive fields. For now, a table function exposes no known
		// columns.
		result = nil
		q.collectTableFunctionArguments(ref.FuncCall)
	default:
		result = nil
	}

	// If the table reference carries an alias, expose its columns under the alias
	// name so qualified column references (alias.column) resolve to it.
	if !ref.Alias.IsEmpty() {
		aliasName := normalizeIdentifier(ref.Alias)
		// A derived column list (AS D(X, Y)) renames the columns in order,
		// keeping their lineage. result is this reference's own copy, so
		// renaming it in place is safe.
		for i, column := range ref.Columns {
			if i >= len(result) {
				break
			}
			result[i].Name = normalizeIdentifier(column)
		}
		return &derivedTable{
			Name:    aliasName,
			Columns: result,
		}, nil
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

func (q *querySpanExtractor) findTableSchema(objectName *ast.ObjectName, normalizedFallbackDatabaseName, normalizedFallbackSchemaName string) (string, tableSource, error) {
	normalizedDatabaseName, normalizedSchemaName, normalizedTableName := normalizeObjectName(objectName, "", "")
	// Scan CTEs newest-first so an inner scope's CTE shadows an outer one with
	// the same name (q.ctes is a stack of scopes; duplicate names within one
	// WITH list are a Snowflake error, so this only affects cross-scope shadowing).
	if normalizedDatabaseName == "" && normalizedSchemaName == "" {
		for i := len(q.ctes) - 1; i >= 0; i-- {
			cte := q.ctes[i]
			if normalizedTableName == cte.Name {
				mergeSourceColumnSetInto(q.predicateColumns, q.ctePredicateColumns[cte])
				return normalizedDatabaseName, cte, nil
			}
		}
	}
	normalizedDatabaseName, normalizedSchemaName, normalizedTableName = normalizeObjectName(objectName, normalizedFallbackDatabaseName, normalizedFallbackSchemaName)
	table, err := q.resolveTable(normalizedDatabaseName, normalizedSchemaName, normalizedTableName)
	if err != nil {
		return "", nil, err
	}
	return normalizedDatabaseName, &catalogTable{
		Name:     table.Name,
		Database: normalizedDatabaseName,
		Schema:   normalizedSchemaName,
		Columns:  table.Columns,
	}, nil
}

func (q *querySpanExtractor) getAllFieldsOfTableInFromOrOuterCTE(normalizedDatabaseName, normalizedSchemaName, normalizedTableName string) ([]analysis.QuerySpanResult, error) {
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

	if mask&maskDatabaseName == 0 && mask&maskSchemaName == 0 && mask&maskTableName != 0 {
		// Newest-first: inner-scope CTEs shadow outer ones (see findTableSchema).
		for i := len(q.ctes) - 1; i >= 0; i-- {
			cte := q.ctes[i]
			if normalizedTableName == cte.Name {
				result = append(result, cte.querySpanResult()...)
				return result, nil
			}
		}
	}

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
	}

	return analysis.QuerySpanResult{}, fmt.Errorf(`no matching column %q.%q.%q.%q`, normalizedDatabaseName, normalizedSchemaName, normalizedTableName, normalizedColumnName)
}

// getAccessTables extracts the list of resources from the SELECT statement, and
// normalizes the object names with the NON-EMPTY currentNormalizedDatabase and
// currentNormalizedSchema. It collects every *ast.TableRef with a table name —
// including CTE references and subquery tables.
//
// It descends into a SelectStmt's parts by hand rather than trusting
// ast.Inspect alone, so it does not depend on the generated walker's coverage.
func getAccessTables(currentNormalizedDatabase, currentNormalizedSchema string, node ast.Node) analysis.ColumnSet {
	resourceMap := make(analysis.ColumnSet)
	collectAccessTables(node, currentNormalizedDatabase, currentNormalizedSchema, resourceMap)
	return resourceMap
}

// collectAccessTables recursively records every table reference reachable from
// node into resourceMap. It explicitly descends into the SelectStmt sub-parts
// (WITH/targets/GROUP BY/ORDER BY/FETCH; redundant with the fixed omni walker,
// see getAccessTables); for everything else it falls back to ast.Inspect.
func collectAccessTables(node ast.Node, defaultDatabase, defaultSchema string, resourceMap analysis.ColumnSet) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.File:
		for _, stmt := range n.Stmts {
			collectAccessTables(stmt, defaultDatabase, defaultSchema, resourceMap)
		}
		return
	case *ast.SetOperationStmt:
		collectAccessTables(n.Left, defaultDatabase, defaultSchema, resourceMap)
		collectAccessTables(n.Right, defaultDatabase, defaultSchema, resourceMap)
		return
	case *ast.SelectStmt:
		for _, cte := range n.With {
			collectAccessTables(cte.Query, defaultDatabase, defaultSchema, resourceMap)
		}
		for _, item := range n.From {
			collectAccessTables(item, defaultDatabase, defaultSchema, resourceMap)
		}
		for _, target := range n.Targets {
			if target != nil {
				collectAccessTables(target.Expr, defaultDatabase, defaultSchema, resourceMap)
			}
		}
		collectAccessTables(n.Where, defaultDatabase, defaultSchema, resourceMap)
		if n.GroupBy != nil {
			for _, item := range n.GroupBy.Items {
				collectAccessTables(item, defaultDatabase, defaultSchema, resourceMap)
			}
		}
		collectAccessTables(n.Having, defaultDatabase, defaultSchema, resourceMap)
		collectAccessTables(n.Qualify, defaultDatabase, defaultSchema, resourceMap)
		for _, item := range n.OrderBy {
			if item != nil {
				collectAccessTables(item.Expr, defaultDatabase, defaultSchema, resourceMap)
			}
		}
		return
	case *ast.JoinExpr:
		collectAccessTables(n.Left, defaultDatabase, defaultSchema, resourceMap)
		collectAccessTables(n.Right, defaultDatabase, defaultSchema, resourceMap)
		collectAccessTables(n.On, defaultDatabase, defaultSchema, resourceMap)
		return
	case *ast.TableRef:
		if n.Name != nil {
			database, schema, table := normalizeObjectName(n.Name, defaultDatabase, defaultSchema)
			resourceMap[analysis.ColumnResource{
				Database: database,
				Schema:   schema,
				Table:    table,
			}] = true
		}
		if n.Subquery != nil {
			collectAccessTables(n.Subquery, defaultDatabase, defaultSchema, resourceMap)
		}
		if n.FuncCall != nil {
			collectAccessTables(n.FuncCall, defaultDatabase, defaultSchema, resourceMap)
		}
		return
	case *ast.SubqueryExpr:
		collectAccessTables(n.Query, defaultDatabase, defaultSchema, resourceMap)
		return
	case *ast.ExistsExpr:
		collectAccessTables(n.Query, defaultDatabase, defaultSchema, resourceMap)
		return
	}

	// For any other expression node, walk its children with ast.Inspect (which
	// fully traverses non-SelectStmt sub-trees) and recurse into the
	// query-bearing nodes it surfaces. This catches table refs nested inside
	// arbitrary expressions (e.g. a scalar subquery inside a CASE in WHERE).
	ast.Inspect(node, func(child ast.Node) bool {
		if child == nil || child == node {
			return true
		}
		switch child.(type) {
		case *ast.SelectStmt, *ast.SetOperationStmt, *ast.TableRef, *ast.JoinExpr, *ast.SubqueryExpr, *ast.ExistsExpr:
			collectAccessTables(child, defaultDatabase, defaultSchema, resourceMap)
			return false
		}
		return true
	})
}

// isMixedQuery checks whether the query accesses the user table and system table at the same time.
func isMixedQuery(m analysis.ColumnSet, ignoreCaseSensitive bool) (bool, bool) {
	hasSystem, hasUser := false, false
	for table := range m {
		if isSystemResource(table, ignoreCaseSensitive) {
			hasSystem = true
		} else {
			hasUser = true
		}
	}

	if hasSystem && hasUser {
		return false, true
	}

	return !hasUser && hasSystem, false
}

// isSystemResource recognizes no system table yet, so errMixUserSystemTables
// never fires and no query is reclassified as SelectInfoSchema.
func isSystemResource(analysis.ColumnResource, bool) bool {
	return false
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
	left, err := q.getAllFieldsOfTableInFromOrOuterCTE(normalizedDatabaseName, normalizedSchemaName, normalizedTableName)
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
	// internal slice (getAllFieldsOfTableInFromOrOuterCTE returns it directly,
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
