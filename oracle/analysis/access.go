package analysis

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oracle/ast"
)

var _ analysis.AccessResolver = Engine

// Accesses reads each statement in the default database, the schema of
// unqualified names, or in the one an earlier ALTER SESSION SET
// CURRENT_SCHEMA switched to, as QuerySpans does. A query through a database
// link is not refused: Oracle's links reach instances the caller knows, so a
// table read through one carries that instance, or Server alone when the
// catalog does not know what the link reaches.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	return resolveStatements(ctx, request, statements, resolveAccess, func(access *analysis.StatementAccess, database string) { access.Database = database })
}

// resolveAccess returns what one statement accesses, and the schema an ALTER
// SESSION SET CURRENT_SCHEMA switches the session to. Text that holds no
// statement, which has no span, has an access of QueryTypeUnknown.
func resolveAccess(statement string, opts ResolveOptions) (*analysis.StatementAccess, string, error) {
	q := newQuerySpanExtractor(opts.DefaultDatabase, opts.Instance, opts.Catalog)
	named, err := q.getAccess(statement)
	if err != nil {
		return nil, "", err
	}
	if named == nil {
		return &analysis.StatementAccess{Type: analysis.QueryTypeUnknown, Tables: analysis.ColumnSet{}}, "", nil
	}
	access := &analysis.StatementAccess{
		Type:          named.queryType,
		Tables:        analysis.ColumnSet{},
		HasConditions: hasConditions(named.stmt),
	}
	names := slices.Concat(named.written, named.arguments)
	tables := make([]accessTable, 0, len(names))
	for _, name := range names {
		table, err := q.resolveAccessTable(name)
		if err != nil {
			return nil, "", err
		}
		access.Tables[table.column] = true
		tables = append(tables, table)
	}
	access.TablesBehindViews, access.Unexpanded = q.expandViews(tables)
	for _, function := range named.functions {
		access.Tables[function] = true
		access.Unexpanded[function] = true
	}
	return access, q.use, nil
}

// statementNames is what a statement's span and its access share: its node,
// its type and the tables it names.
type statementNames struct {
	stmt      ast.StmtNode
	queryType analysis.QueryType
	// written is each table as the statement names it.
	written []accessResource
	// local and linked are the tables here and through a database link, each
	// name a synonym gives replaced by the table it stands for.
	local, linked []accessResource
	// functions are the table functions it reads rows from, and arguments the
	// tables it passes them. A span names neither.
	functions []analysis.ColumnResource
	arguments []accessResource
}

// getAccess parses one statement and returns the part of its span that needs
// no lineage, or nil for text that holds no statement. It notes the schema an
// ALTER SESSION SET CURRENT_SCHEMA switches to in q.use.
func (q *querySpanExtractor) getAccess(statement string) (*statementNames, error) {
	q.source = statement
	stmt, err := parseStatement(statement)
	if err != nil || stmt == nil {
		return nil, err
	}
	q.use, _ = currentSchema(stmt)
	local, linked := collectAccessTables(q.defaultDatabase, stmt)
	named := &statementNames{stmt: stmt, written: slices.Concat(local, linked)}
	named.local, named.linked = q.resolveSynonyms(local, linked)
	allSystem, mixed := isMixedQuery(named.local, named.linked)
	if mixed {
		return nil, errMixUserSystemTables
	}
	// A table function that is not the system's may read a user table.
	named.functions, named.arguments = q.tableFunctions(stmt)
	allSystem = allSystem &&
		!slices.ContainsFunc(named.functions, func(function analysis.ColumnResource) bool {
			return function.Server != "" || !systemSchemaMap[function.Database]
		}) &&
		!slices.ContainsFunc(named.arguments, func(argument accessResource) bool { return !systemSchemaMap[argument.Database] })
	named.queryType = queryType(stmt, allSystem)
	return named, nil
}

// parseStatement returns the node of the one statement text holds, or nil when
// it holds none.
func parseStatement(text string) (ast.StmtNode, error) {
	list, err := Parse(text)
	if err != nil {
		return nil, err
	}
	if list == nil || len(list.Items) == 0 {
		return nil, nil
	}
	if len(list.Items) > 1 {
		return nil, fmt.Errorf("query span extraction only supports single statement, got %d statements", len(list.Items))
	}
	raw, ok := list.Items[0].(*ast.RawStmt)
	if !ok {
		return nil, nil
	}
	return raw.Stmt, nil
}

// accessTable is the table or view a name stands for.
type accessTable struct {
	// column names it in an access.
	column analysis.ColumnResource
	// instance is the instance it is on, and database its schema there, nil
	// when the catalog does not have it.
	instance string
	database Database
}

// view returns t's metadata when it is a view, looked up as a query's lineage
// looks it up. A materialized view is none: it stores its rows.
func (t accessTable) view() *metadata.ViewMetadata {
	if t.database.GetTable(t.column.Table) != nil || t.database.GetExternalTable(t.column.Table) != nil {
		return nil
	}
	return t.database.GetView(t.column.Table)
}

// resolveAccessTable returns the table or view name stands for. A synonym
// stands for its target whether the catalog has that or not, except that a
// name for an object of a system schema the catalog does not have, such as the
// dictionary view DBA_USERS, stays as written, as in a span.
func (q *querySpanExtractor) resolveAccessTable(name accessResource) (accessTable, error) {
	written, target, err := q.followSynonyms(name)
	if target.database == nil && systemSchemaMap[target.column.Database] && target.column.Server == written.column.Server && target.instance == written.instance {
		return written, err
	}
	return target, err
}

// followSynonyms returns what name names as it is written, and the end of the
// synonyms it goes through, private ones and, for an unqualified name, a
// public one, here and on the instance a database link reaches. Synonyms that
// loop, which Oracle refuses, end where they start.
func (q *querySpanExtractor) followSynonyms(name accessResource) (written, target accessTable, err error) {
	// site reads the instance the name is on, reached through link.
	site, link := q, analysis.ColumnResource{}
	for hop := 0; hop < maxSynonymChain; hop++ {
		var database Database
		if name.LinkedServer != "" {
			column, err := site.linkedAccessColumn(name)
			if err != nil {
				return accessTable{}, accessTable{}, err
			}
			if column.Instance == "" {
				target = accessTable{column: column}
				if hop == 0 {
					written = target
				}
				return written, target, nil
			}
			if _, _, database, err = site.getLinkedDatabaseMetadata(name.LinkedServer, name.Database); err != nil {
				return accessTable{}, accessTable{}, err
			}
			site = newQuerySpanExtractor(column.Database, column.Instance, q.catalog)
			link = analysis.ColumnResource{Instance: column.Instance, Server: column.Server}
			name = accessResource{Database: column.Database, Table: name.Table, Unqualified: name.Database == ""}
		} else if database, err = site.getDatabaseMetadata(name.Database); err != nil {
			// A schema that cannot be looked up is one the catalog does not have.
			database = nil
		}
		target = accessTable{column: link, instance: site.instance}
		target.column.Database, target.column.Table = name.Database, name.Table
		if database != nil && database.HasSchema() && holdsTable(database, name.Table) {
			target.database = database
		}
		if hop == 0 {
			written = target
		}
		if target.database != nil {
			return written, target, nil
		}
		next, ok := site.synonymTarget(database, name.Table, name.Unqualified)
		if !ok {
			return written, target, nil
		}
		name = next
	}
	return written, written, nil
}

// expandViews returns the tables and views that the views among named read,
// through views over views, leaving out named itself and, as a span does, the
// tables of system schemas, and the names whose own reads it cannot tell. What
// a view reached through a database link reads is named through that link.
func (q *querySpanExtractor) expandViews(named []accessTable) (behind, unexpanded analysis.ColumnSet) {
	behind, unexpanded = analysis.ColumnSet{}, analysis.ColumnSet{}
	seen := make(analysis.ColumnSet, len(named))
	var queue []accessTable
	add := func(table accessTable) bool {
		if seen[table.column] || table.column.Server == "" && systemSchemaMap[table.column.Database] {
			return false
		}
		seen[table.column] = true
		queue = append(queue, table)
		return true
	}
	for _, table := range named {
		add(table)
	}
	for len(queue) > 0 {
		table := queue[0]
		queue = queue[1:]
		if table.database == nil {
			unexpanded[table.column] = true
			continue
		}
		view := table.view()
		if view == nil {
			continue
		}
		// The definition Oracle stored parses, but the synced one may be
		// missing or cut short.
		stmt, err := parseStatement(view.GetDefinition())
		if err != nil || stmt == nil {
			unexpanded[table.column] = true
			continue
		}
		reader := newQuerySpanExtractor(table.column.Database, table.instance, q.catalog)
		reader.source = view.GetDefinition()
		through := func(read analysis.ColumnResource) analysis.ColumnResource {
			if read.Server == "" {
				read.Instance, read.Server = table.column.Instance, table.column.Server
			}
			return read
		}
		functions, reads := reader.tableFunctions(stmt)
		for _, function := range functions {
			unexpanded[through(function)] = true
		}
		local, linked := collectAccessTables(reader.defaultDatabase, stmt)
		for _, name := range slices.Concat(reads, local, linked) {
			read, err := reader.resolveAccessTable(name)
			if err != nil {
				read = accessTable{column: analysis.ColumnResource{Server: name.LinkedServer, Database: name.Database, Table: name.Table}}
			}
			if read.column.Server == "" && systemSchemaMap[read.column.Database] {
				continue
			}
			read.column = through(read.column)
			if add(read) {
				behind[read.column] = true
			}
		}
	}
	return behind, unexpanded
}

// hasConditions reports whether root has a clause PredicateColumns holds the
// columns of, other than one of constants alone, among which ROWNUM and LEVEL
// count: WHERE ROWNUM <= 10 is Oracle's LIMIT 10.
func hasConditions(root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			switch n.Op {
			case ast.SETOP_INTERSECT, ast.SETOP_MINUS, ast.SETOP_EXCEPT:
				found = true
			default:
			}
			found = found || !constant(n.WhereClause, n.HavingClause, n.QualifyClause)
		case *ast.HierarchicalClause:
			found = found || !constant(n.StartWith, n.ConnectBy)
		case *ast.FetchFirstClause:
			found = found || !constant(n.Offset, n.Count)
		case *ast.JoinClause:
			found = found || isNaturalJoin(n.Type) || len(listItems(n.Using)) > 0 || !constant(n.On)
		// UNPIVOT drops a row whose input columns are all null.
		case *ast.UnpivotClause:
			found = found || !n.IncludeNulls
		// The DEFINE conditions decide which rows match the pattern.
		case *ast.MatchRecognizeClause:
			for _, definition := range listItems(n.Definitions) {
				found = found || !constant(definition)
			}
		// RETURN UPDATED ROWS returns the rows a rule assigns.
		case *ast.ModelClause:
			found = found || strings.EqualFold(n.ReturnRows, "UPDATED")
		case *ast.SubAVClause:
			for _, option := range listItems(n.Options) {
				option, ok := option.(*ast.DDLOption)
				found = found || ok && option.Key == "FILTER FACT"
			}
		// A table function's arguments, and the document of XMLTABLE and
		// JSON_TABLE, decide which rows it returns.
		case *ast.XmlTableRef:
			found = found || !constant(n.Passing)
		case *ast.JsonTableRef:
			found = found || !constant(n.Expr)
		case *ast.TableCollectionExpr:
			found = found || !isOnly(n) && collectionHasConditions(n.Expr)
		default:
		}
		return !found
	})
	return found
}

// collectionHasConditions reports whether the collection expr depends on more
// than constants for the rows it holds: a function's arguments, or what CASE
// and DECODE choose by. A column holding a nested table is what the query
// reads, no condition, and a subquery inside expr is judged on its own.
func collectionHasConditions(expr ast.ExprNode) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			return false
		case *ast.FuncCallExpr:
			found = found || n.Args != nil && !constant(n.Args)
		case *ast.CaseExpr:
			found = found || !constant(n.Arg)
			for _, when := range listItems(n.Whens) {
				when, ok := when.(*ast.CaseWhen)
				found = found || ok && !constant(when.Condition)
			}
		case *ast.DecodeExpr:
			found = found || !constant(n.Arg)
			for _, pair := range listItems(n.Pairs) {
				pair, ok := pair.(*ast.DecodePair)
				found = found || ok && !constant(pair.Search)
			}
		default:
		}
		return !found
	})
	return found
}

// constant reports whether nodes are made of literals, ROWNUM and LEVEL alone.
// A node this does not list counts as reading something.
func constant(nodes ...ast.Node) bool {
	only := true
	for _, node := range nodes {
		ast.Inspect(node, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.NumberLiteral, *ast.StringLiteral, *ast.NullLiteral, *ast.DateTimeLiteral, *ast.IntervalExpr,
				*ast.List, *ast.ResTarget, *ast.NamedArgExpr, *ast.ParenExpr, *ast.BinaryExpr, *ast.UnaryExpr, *ast.BoolExpr, *ast.BetweenExpr:
			case *ast.PseudoColumn:
				only = only && (n.Type == ast.PSEUDO_ROWNUM || n.Type == ast.PSEUDO_LEVEL)
			default:
				only = false
			}
			return only
		})
	}
	return only
}
