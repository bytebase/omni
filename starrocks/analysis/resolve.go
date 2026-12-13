package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/ast"
	"github.com/bytebase/omni/starrocks/parser"
)

// resolveOptions carries the session facts the caller resolves before the
// analysis. DefaultDatabase fills in a table reference with no database
// qualifier. IgnoreCaseSensitive folds database names when the caller's
// metadata is case-insensitive. Catalog, when set, resolves a query's
// columns and the views it reads.
type resolveOptions struct {
	DefaultDatabase     string
	IgnoreCaseSensitive bool
	Catalog             catalog
}

// errMixUserSystemTables reports a statement that reads user and system tables
// at once, which the permission check cannot authorize as either.
var errMixUserSystemTables = analysis.ErrMixUserSystemTables

// resolveQuerySpan analyzes a single statement for the session described by
// opts and returns the tables it reads, its classification and, as use, the
// database a USE switches the session to. Results is the outermost query's
// output columns: with a catalog each names the table columns it reads;
// without one, each names the column references its expression holds, qualified
// as written. NotFoundError is set when the catalog lacks a database, table or
// column the query names; Results is then empty.
//
// A text with no statement yields an empty span; more than one statement is an
// error, matching the one-statement contract every engine's query span keeps.
// An EXPLAIN is unwrapped to the statement it plans, so table-level access
// checks see the tables the plan reads. The span fails closed on a parse error
// exactly as syntacticQuerySpan does.
func resolveQuerySpan(statement string, opts resolveOptions) (span *analysis.ResolvedSpan, use string, err error) {
	// Validate the whole text before splitting: a buffer that holds only a
	// broken comment ("/*") splits into no statement, and an unterminated
	// comment after a real statement is not part of any segment, so both would
	// otherwise answer a span for text the engine rejects.
	if err := firstLexError(statement); err != nil {
		return nil, "", err
	}

	stmts := splitScript(statement)
	nonEmpty := 0
	var single string
	var singleStart int
	for _, s := range stmts {
		if s.Empty {
			continue
		}
		nonEmpty++
		single = s.Text
		singleStart = s.Start
	}
	if nonEmpty == 0 {
		return &analysis.ResolvedSpan{
			SourceColumns: analysis.ColumnSet{},
			Results:       []analysis.QuerySpanResult{},
		}, "", nil
	}
	if nonEmpty > 1 {
		return nil, "", fmt.Errorf("expecting only one statement to get query span, but got %d", nonEmpty)
	}

	// Parse once: EXPLAIN resolution, the span walk and the classification
	// all read this tree.
	file, err := parser.Parse(single)
	if err != nil {
		// The segment was cut out of the script, so its parse errors are
		// relative to the segment; move them back into script coordinates.
		return nil, "", offsetParseError(parser.FirstError(err), singleStart)
	}
	var node ast.Node
	if file != nil && len(file.Stmts) > 0 {
		node = file.Stmts[0]
	}
	queryType := classify(single)
	if classified, ok := astQueryType(node); ok {
		queryType = classified
	}
	written, err := getQuerySpan(queryType, &ast.File{Stmts: []ast.Node{node}})
	if err != nil {
		return nil, "", err
	}

	defaultDatabase := opts.DefaultDatabase
	if submit, ok := node.(*ast.SubmitTaskStmt); ok {
		// A qualified task name selects the database its statement runs in.
		if taskDB, _ := objectName(submit.Name, ""); taskDB != "" {
			defaultDatabase = taskDB
		}
	}
	sources := make(analysis.ColumnSet, len(written.AccessTables))
	for _, table := range written.AccessTables {
		database := table.Database
		if database == "" {
			database = defaultDatabase
		}
		sources[analysis.ColumnResource{Database: database, Table: table.Table}] = true
	}
	results := syntacticResults(written.Results)
	var notFound *analysis.ResourceNotFoundError
	// An EXPLAIN or a TRACE plans a query: it reads what the query reads,
	// and answers with a plan or a trace, not the query's columns.
	query, explained := node, false
	switch n := node.(type) {
	case *ast.ExplainStmt:
		if isQuery(n.Query) {
			query, explained = n.Query, true
		}
	case *ast.OptimizerTraceStmt:
		if isQuery(n.Query) {
			query, explained = n.Query, true
		}
	}
	if opts.Catalog.GetDatabase != nil && isQuery(query) {
		// The catalog resolves each column to the table columns it reads,
		// and each view to the tables behind it, which the plan reads too.
		r := newSpanResolver(opts, single)
		cols := r.query(query, nil, nil)
		if r.err != nil {
			return nil, "", r.err
		}
		sources, notFound = r.tables, r.notFound
		if !explained {
			results = results[:0]
			if notFound == nil {
				results = resolvedResults(cols)
			}
		}
	}

	allSystems, mixed := isMixedQuery(sources, opts.IgnoreCaseSensitive)
	if mixed {
		return nil, "", errMixUserSystemTables
	}

	queryType = promoteAllSystemQuery(queryType, allSystems)

	span = &analysis.ResolvedSpan{
		Type:          queryType,
		SourceColumns: sources,
		Results:       results,
		NotFoundError: notFound,
	}
	if explain, ok := node.(*ast.ExplainStmt); ok {
		span.ExplainAnalyze = explain.Type == "ANALYZE"
	}
	if stmt, ok := node.(*ast.UseStmt); ok {
		use, _ = followedUse(stmt)
	}
	return span, use, nil
}

// followedUse returns the database a USE switches the session to when
// QuerySpans can follow it: a database of the internal catalog, the one whose
// databases the catalog syncs.
func followedUse(use *ast.UseStmt) (string, bool) {
	if use.Database == "" || (use.Catalog != "" && use.Catalog != "default_catalog") {
		return "", false
	}
	return use.Database, true
}

// promoteAllSystemQuery promotes a user SELECT to SelectInfoSchema when every
// table it reads is a system table.
func promoteAllSystemQuery(queryType analysis.QueryType, allSystems bool) analysis.QueryType {
	if queryType == analysis.Select && allSystems {
		return analysis.SelectInfoSchema
	}
	return queryType
}

// isMixedQuery reports whether the resources mix user and system tables, and
// whether every resource is a system table.
func isMixedQuery(resources analysis.ColumnSet, ignoreCaseSensitive bool) (bool, bool) {
	hasSystem, hasUser := false, false
	for resource := range resources {
		if isSystemResource(resource, ignoreCaseSensitive) {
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

// systemDatabases contains StarRocks system databases: the information schema,
// the read-only `sys` metadatabase, and `_statistics_`. StatisticsMetaManager
// sleeps statistic_manager_sleep_time_sec (60s) before creating `_statistics_`,
// so a fresh server can miss it in SHOW DATABASES (starrocks/testdata/pins.tsv),
// while starrocks/driver/sync.go excludes it and CBO queries join `_statistics_`
// with `information_schema`. StarRocks does not have Doris's `mysql` or
// `__internal_schema`. Reference:
// https://docs.starrocks.io/docs/administration/management/system_catalogs/sys/
var systemDatabases = map[string]bool{
	"information_schema": true,
	"sys":                true,
	"_statistics_":       true,
}

// isSystemDatabase reports whether name is one of the engine's system
// databases. A case-insensitive caller folds the name first.
func isSystemDatabase(name string, ignoreCaseSensitive bool) bool {
	if ignoreCaseSensitive {
		name = strings.ToLower(name)
	}
	return systemDatabases[name]
}

func isSystemResource(resource analysis.ColumnResource, ignoreCaseSensitive bool) bool {
	return isSystemDatabase(resource.Database, ignoreCaseSensitive)
}
