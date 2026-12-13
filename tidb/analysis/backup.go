package analysis

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/parser"
)

const (
	maxTableNameLength = 64
	maxMixedDMLCount   = 5
)

// BackupOptions configures TransformDMLToSelect.
type BackupOptions struct {
	// DefaultDatabase is the database of unqualified tables. Prior backup
	// refuses a statement that changes a table in another database.
	DefaultDatabase string
	// BackupDatabase is where the backup tables are created.
	BackupDatabase string
	// TablePrefix starts each backup table's name.
	TablePrefix string
	// CaseSensitive makes identifier comparisons case-sensitive.
	CaseSensitive bool
	// Catalog is the instance's metadata.
	Catalog Catalog
	// Columns returns what the backup needs of a table's columns and keys.
	// Nil means ClassifyColumns over Catalog.
	Columns func(database, table string) (TableColumns, error)
	// ReferencingDatabases lists the databases, besides the one given, that
	// may hold a foreign key into it; backup reads their foreign keys. It may
	// list more than those that do. Nil means every database Catalog lists,
	// which reads each one's metadata.
	ReferencingDatabases func(database string) ([]string, error)
}

// TableColumns is what a backup and its restore need of a table.
type TableColumns struct {
	// Generated are the generated columns, which a backup leaves out.
	Generated []string
	// Normal are the other columns, invisible ones included, in table order.
	Normal []string
	// RowKey reports whether a primary key, or a unique key whose parts are
	// all non-nullable columns, tells the table's rows apart.
	RowKey bool
	// RowKeyColumns are the parts of that key.
	RowKeyColumns []string
}

// BackupStatement backs up the rows one or more statements remove or change.
type BackupStatement struct {
	// Statement creates the backup table and copies the rows into it.
	Statement   string
	SourceTable string
	BackupTable string
	// ByteStart is where the first split segment the backup covers starts, and
	// ByteEnd where the last one ends.
	ByteStart int
	ByteEnd   int
}

type tableReference struct {
	Database string
	Table    string
	Alias    string
	// ExplicitSchema is true when the reference carried an explicit schema
	// qualifier (e.g. db.test). A CTE reference is always unqualified, so a
	// schema-qualified table is never a CTE even if its name matches one.
	ExplicitSchema bool
}

type statementInfo struct {
	offset    int
	statement string
	table     *tableReference
	node      ast.Node
	fullSQL   string
	byteStart int
	byteEnd   int
}

// TransformDMLToSelect returns statements that copy the rows the UPDATE and
// DELETE statements of a script touch into backup tables. Up to
// maxMixedDMLCount statements get a backup each; more must all change one
// table and share a backup.
func TransformDMLToSelect(statement string, opts BackupOptions) ([]BackupStatement, error) {
	statementInfoList, err := prepareTransformation(opts.DefaultDatabase, statement, opts.Catalog, opts.CaseSensitive)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare transformation: %w", err)
	}

	return generateSQL(statementInfoList, opts)
}

func prepareTransformation(databaseName, statement string, catalog Catalog, isCaseSensitive bool) ([]statementInfo, error) {
	var result []statementInfo
	// written holds the tables the statements before the current one change,
	// and assigned the variables they set.
	var written []analysis.ColumnResource
	assigned := make(map[string]bool)
	// used is the database a USE switched to, if not databaseName.
	var used string
	// The index i, a DMLTarget's Offset, counts only the segments that hold a
	// statement, so an empty one (a lone ';') does not shift it.
	for i, segment := range statementSegments(statement) {
		text := segmentText(statement, segment)
		if len(text) == 0 {
			continue
		}

		parsed, err := parser.Parse(text)
		if err != nil {
			return nil, fmt.Errorf("failed to parse sql: %w", err)
		}
		if parsed == nil || len(parsed.Items) == 0 {
			continue
		}

		for _, node := range parsed.Items {
			tables, err := extractTables(databaseName, node, text, catalog, isCaseSensitive)
			if err != nil {
				return nil, fmt.Errorf("failed to extract tables: %w", err)
			}
			// The backups read their rows before any statement runs, so a
			// statement must not read a table or a user variable an earlier
			// one changes.
			if len(tables) > 0 {
				if name := assignedVariable(node, text, assigned); name != "" {
					return nil, fmt.Errorf("prior backup cannot handle a statement that reads %s after an earlier statement sets it", name)
				}
				if name := rowSelectionAssignment(node, text); name != "" {
					return nil, fmt.Errorf("prior backup cannot back up a statement whose row selection sets @%s, as the backup sets it too", name)
				}
				if used != "" {
					return nil, fmt.Errorf("prior backup cannot handle a statement after USE %s changes the database", used)
				}
				if name := repeatedTableName(node, text, isCaseSensitive); name != "" {
					return nil, fmt.Errorf("prior backup cannot tell apart the tables named %s without aliases", name)
				}
				if name := volatileFunction(node, text); name != "" {
					return nil, fmt.Errorf("prior backup cannot back up a statement whose rows depend on %s, whose value can differ when the backup runs", name)
				}
				// The first table changed is named; reads, a set, are sorted
				// so a case variant is named the same on every run.
				reads := slices.SortedFunc(maps.Keys(statementReads(databaseName, node, text, tables, isCaseSensitive)), func(a, b analysis.ColumnResource) int {
					return strings.Compare(a.String(), b.String())
				})
				for _, changed := range written {
					for _, read := range reads {
						if equalIdentifier(read.Database, changed.Database, isCaseSensitive) && equalIdentifier(read.Table, changed.Table, isCaseSensitive) {
							return nil, fmt.Errorf("prior backup cannot handle a statement that reads %s.%s after an earlier statement changes it", read.Database, read.Table)
						}
					}
				}
			}
			written = append(written, statementWrites(databaseName, node, tables)...)
			assignVariables(node, text, assigned)
			if use, ok := node.(*ast.UseStmt); ok {
				used = use.Database
				if equalIdentifier(used, databaseName, isCaseSensitive) {
					used = ""
				}
			}
			for _, table := range tables {
				// A BackupStatement carries no source database, and the executor
				// records the task database for the backed-up table. Reject
				// cross-database mutations (DELETE or UPDATE) so a rollback can't
				// be written to the wrong database.
				if !equalIdentifier(table.table.Database, databaseName, isCaseSensitive) {
					return nil, fmt.Errorf("prior backup does not support cross-database mutations: %s.%s (task database %q)", table.table.Database, table.table.Table, databaseName)
				}
				table.offset = i
				table.byteStart = segment.ByteStart
				table.byteEnd = segment.ByteEnd
				result = append(result, table)
			}
		}
	}

	return result, nil
}

// withCTEs returns node and, for an UPDATE or DELETE, the CTEs of its WITH
// clause, which the parser leaves out of the node.
func withCTEs(node ast.Node, fullSQL string) []ast.Node {
	result := []ast.Node{node}
	var loc ast.Loc
	switch n := node.(type) {
	case *ast.UpdateStmt:
		loc = n.Loc
	case *ast.DeleteStmt:
		loc = n.Loc
	default:
		return result
	}
	for _, cte := range parseCTEs(withClause(fullSQL, loc)) {
		result = append(result, cte)
	}
	return result
}

// rowSelection returns the parts of a statement that choose the rows it
// changes: all of a DELETE, and all of an UPDATE but its SET list.
func rowSelection(node ast.Node, fullSQL string) []ast.Node {
	nodes := withCTEs(node, fullSQL)
	n, ok := node.(*ast.UpdateStmt)
	if !ok {
		return nodes
	}
	result := nodes[1:]
	for _, table := range n.Tables {
		result = append(result, table)
	}
	if n.Where != nil {
		result = append(result, n.Where)
	}
	for _, item := range n.OrderBy {
		result = append(result, item)
	}
	if n.Limit != nil {
		result = append(result, n.Limit)
	}
	return result
}

// rowSelectionAssignment returns a user variable the parts of a statement
// that choose its rows set with :=, or "" if they set none.
func rowSelectionAssignment(node ast.Node, fullSQL string) string {
	var found string
	for _, n := range rowSelection(node, fullSQL) {
		ast.Inspect(n, func(n ast.Node) bool {
			if e, ok := n.(*ast.BinaryExpr); ok && e.Op == ast.BinOpAssign && found == "" {
				if v, ok := e.Left.(*ast.VariableRef); ok && !v.System {
					found = v.Name
				}
			}
			return found == ""
		})
	}
	return found
}

// assignVariables adds to assigned the variables a statement sets: user
// variables by SET, SELECT ... INTO or :=, and system variables by SET.
func assignVariables(node ast.Node, fullSQL string, assigned map[string]bool) {
	for _, n := range withCTEs(node, fullSQL) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SetStmt:
				for _, assignment := range n.Assignments {
					if assignment.Column != nil {
						assigned[setVariableKey(assignment.Column.Column)] = true
					}
				}
			case *ast.IntoClause:
				for _, v := range n.Vars {
					assigned[variableKey(v)] = true
				}
			case *ast.BinaryExpr:
				if v, ok := n.Left.(*ast.VariableRef); ok && n.Op == ast.BinOpAssign {
					assigned[variableKey(v)] = true
				}
			}
			return true
		})
	}
}

// variableKey is how assigned names a variable: @name for a user variable,
// @@name for a system variable of any scope. Variable names are
// case-insensitive.
func variableKey(v *ast.VariableRef) string {
	if v.System {
		return "@@" + strings.ToLower(v.Name)
	}
	return "@" + strings.ToLower(v.Name)
}

// setVariableKey is variableKey for the variable a SET assignment names,
// which writes a system variable bare, with a scope word, or as @@scope.name.
func setVariableKey(column string) string {
	name := strings.ToLower(column)
	if rest, ok := strings.CutPrefix(name, "@@"); ok {
		for _, scope := range []string{"session.", "global.", "local.", "persist.", "persist_only."} {
			if r, ok := strings.CutPrefix(rest, scope); ok {
				return "@@" + r
			}
		}
		return "@@" + rest
	}
	if strings.HasPrefix(name, "@") {
		return name
	}
	return "@@" + name
}

// assignedVariable returns a variable assigned holds that the rows a
// statement changes depend on, as written, or "" if there is none.
func assignedVariable(node ast.Node, fullSQL string, assigned map[string]bool) string {
	var found string
	for _, n := range rowSelection(node, fullSQL) {
		ast.Inspect(n, func(n ast.Node) bool {
			if v, ok := n.(*ast.VariableRef); ok && assigned[variableKey(v)] && found == "" {
				found = "@" + v.Name
				if v.System {
					found = "@@" + v.Name
				}
			}
			return found == ""
		})
	}
	return found
}

// repeatedTableName returns a name two of a statement's table references are
// known by, which the backup cannot tell apart, or "" if there is none. A
// reference to a CTE does not count.
func repeatedTableName(node ast.Node, fullSQL string, caseSensitive bool) string {
	var lists [][]ast.TableExpr
	var loc ast.Loc
	switch n := node.(type) {
	case *ast.UpdateStmt:
		loc, lists = n.Loc, [][]ast.TableExpr{n.Tables}
	case *ast.DeleteStmt:
		loc, lists = n.Loc, [][]ast.TableExpr{n.Tables, n.Using}
	default:
		return ""
	}
	cteNames := collectCTENames(fullSQL, loc)
	for _, list := range lists {
		seen := make(map[string]bool)
		var found string
		for _, expr := range list {
			ast.Inspect(expr, func(n ast.Node) bool {
				ref, ok := n.(*ast.TableRef)
				if !ok || found != "" {
					return found == ""
				}
				key := ref.Name
				if ref.Alias != "" {
					key = ref.Alias
				} else if ref.Schema == "" && cteNames[strings.ToLower(ref.Name)] {
					return false
				}
				key = identifierKey(key, caseSensitive)
				if seen[key] {
					found = key
				}
				seen[key] = true
				return false
			})
		}
		if found != "" {
			return found
		}
	}
	return ""
}

// volatileFunctions are the functions whose value can differ when the backup
// runs: random values, the clock, the session's last statement, and sequences.
// The parser upper-cases a built-in function's name.
var volatileFunctions = []string{
	"RAND", "UUID", "UUID_SHORT", "UUID_V4", "UUID_V7", "RANDOM_BYTES", "SYS_GUID", "NEXTVAL",
	"NOW", "CURRENT_TIMESTAMP", "LOCALTIME", "LOCALTIMESTAMP", "SYSDATE", "CURDATE", "CURRENT_DATE", "CURTIME", "CURRENT_TIME", "UTC_DATE", "UTC_TIME", "UTC_TIMESTAMP",
	"LAST_INSERT_ID", "ROW_COUNT", "FOUND_ROWS", "LASTVAL", "SETVAL",
}

// volatileFunction returns a function of volatileFunctions, or UNIX_TIMESTAMP
// of the clock, that the rows a statement changes depend on, or "" if there
// is none.
func volatileFunction(node ast.Node, fullSQL string) string {
	var found string
	for _, n := range rowSelection(node, fullSQL) {
		ast.Inspect(n, func(n ast.Node) bool {
			if call, ok := n.(*ast.FuncCallExpr); ok && found == "" && (slices.Contains(volatileFunctions, call.Name) || call.Name == "UNIX_TIMESTAMP" && len(call.Args) == 0) {
				found = call.Name + "()"
			}
			return found == ""
		})
	}
	return found
}

// statementReads returns the tables an UPDATE or DELETE reads other than
// through its targets: subqueries, CTEs, the other tables it joins, and every
// target when it changes more than one table.
func statementReads(databaseName string, node ast.Node, fullSQL string, targets []statementInfo, isCaseSensitive bool) analysis.ColumnSet {
	result := make(analysis.ColumnSet)
	collect := func(n ast.Node) {
		if n == nil {
			return
		}
		c := &accessTableCollector{}
		ast.Walk(c, n)
		for _, table := range c.tables {
			database := table.Schema
			if database == "" {
				database = databaseName
			}
			result[analysis.ColumnResource{Database: database, Table: table.Name}] = true
		}
	}
	// A target reads only its own rows, unless the statement changes another
	// table too, whose rows pick its rows.
	target := make(map[string]bool)
	for _, t := range targets {
		if !equalTable(t.table, targets[0].table, isCaseSensitive) {
			clear(target)
			break
		}
		key := t.table.Table
		if t.table.Alias != "" {
			key = t.table.Alias
		}
		target[identifierKey(key, isCaseSensitive)] = true
	}
	var loc ast.Loc
	var tables []ast.TableExpr
	switch n := node.(type) {
	case *ast.UpdateStmt:
		loc, tables = n.Loc, n.Tables
		for _, assign := range n.SetList {
			if assign != nil && assign.Value != nil {
				collect(assign.Value)
			}
		}
		if n.Where != nil {
			collect(n.Where)
		}
		for _, item := range n.OrderBy {
			collect(item)
		}
	case *ast.DeleteStmt:
		loc, tables = n.Loc, n.Tables
		if len(n.Using) > 0 {
			tables = n.Using
		}
		if n.Where != nil {
			collect(n.Where)
		}
		for _, item := range n.OrderBy {
			collect(item)
		}
	default:
		return result
	}
	cteNames := collectCTENames(fullSQL, loc)
	for _, cte := range parseCTEs(withClause(fullSQL, loc)) {
		collect(cte.Select)
	}
	var walk func(expr ast.TableExpr)
	walk = func(expr ast.TableExpr) {
		switch e := expr.(type) {
		case *ast.TableRef:
			key := e.Name
			if e.Alias != "" {
				key = e.Alias
			}
			if target[identifierKey(key, isCaseSensitive)] || (e.Schema == "" && cteNames[strings.ToLower(e.Name)]) {
				return
			}
			collect(e)
		case *ast.JoinClause:
			walk(e.Left)
			walk(e.Right)
			if on, ok := e.Condition.(*ast.OnCondition); ok {
				collect(on.Expr)
			}
		default:
			collect(expr)
		}
	}
	for _, table := range tables {
		walk(table)
	}
	return result
}

// statementWrites returns the tables a statement changes: an UPDATE's or
// DELETE's targets, or an INSERT's or REPLACE's table.
func statementWrites(databaseName string, node ast.Node, targets []statementInfo) []analysis.ColumnResource {
	var result []analysis.ColumnResource
	for _, t := range targets {
		result = append(result, analysis.ColumnResource{Database: t.table.Database, Table: t.table.Table})
	}
	// EXPLAIN ANALYZE runs the INSERT it carries.
	if explain, ok := node.(*ast.ExplainStmt); ok && explain.Analyze {
		node = explain.Stmt
	}
	if insert, ok := node.(*ast.InsertStmt); ok && insert.Table != nil {
		database := insert.Table.Schema
		if database == "" {
			database = databaseName
		}
		result = append(result, analysis.ColumnResource{Database: database, Table: insert.Table.Name})
	}
	return result
}

// segmentText is the segment's text with its ';', if any.
// statementSegments returns the segments of parser.Split that hold a
// statement.
func statementSegments(sql string) []parser.Segment {
	var segments []parser.Segment
	for _, segment := range parser.Split(sql) {
		if !segment.Empty() {
			segments = append(segments, segment)
		}
	}
	return segments
}

func segmentText(sql string, segment parser.Segment) string {
	end := segment.ByteEnd
	if end < len(sql) && sql[end] == ';' {
		end++
	}
	return sql[segment.ByteStart:end]
}

// extractTables extracts the affected table references from a single DML node.
func extractTables(databaseName string, node ast.Node, fullSQL string, catalog Catalog, isCaseSensitive bool) ([]statementInfo, error) {
	switch n := node.(type) {
	case *ast.DeleteStmt:
		infos, err := extractTablesFromDelete(databaseName, n, fullSQL, isCaseSensitive)
		return requireTargets(infos, err, "DELETE")
	case *ast.UpdateStmt:
		infos, err := extractTablesFromUpdate(databaseName, n, fullSQL, catalog, isCaseSensitive)
		return requireTargets(infos, err, "UPDATE")
	case *ast.BatchStmt:
		// TiDB BATCH (non-transactional DML) is not supported by prior backup.
		// Reject it explicitly rather than returning an empty list, which the
		// task executor would treat as a successful no-op and then run the
		// mutation with no backup.
		return nil, errors.New("prior backup does not support TiDB BATCH (non-transactional DML) statements")
	case *ast.ExplainStmt:
		// EXPLAIN ANALYZE executes the wrapped statement (TiDB modifies data for
		// a DML), but prior backup can't unwrap/restore it — reject the ANALYZE
		// form of an UPDATE/DELETE/BATCH. Plain EXPLAIN does not execute, so it
		// needs no backup and is skipped.
		if n.Analyze {
			switch s := n.Stmt.(type) {
			case *ast.UpdateStmt, *ast.DeleteStmt, *ast.BatchStmt:
				return nil, errors.New("prior backup does not support EXPLAIN ANALYZE of an UPDATE/DELETE/BATCH statement")
			case *ast.InsertStmt:
				if isOverwritingInsert(s) {
					return nil, errors.New("prior backup does not support EXPLAIN ANALYZE of a REPLACE or INSERT ... ON DUPLICATE KEY UPDATE statement")
				}
			default:
			}
		}
		return nil, nil
	case *ast.InsertStmt:
		// REPLACE and INSERT ... ON DUPLICATE KEY UPDATE can overwrite or delete
		// existing rows, but prior backup cannot back them up. Reject them rather
		// than returning an empty list, which the task executor would treat as a
		// successful no-op and then run the mutation unprotected. A plain INSERT
		// only adds rows (nothing to restore), so it needs no backup.
		if isOverwritingInsert(n) {
			return nil, errors.New("prior backup does not support REPLACE or INSERT ... ON DUPLICATE KEY UPDATE statements")
		}
		return nil, nil
	default:
		return nil, nil
	}
}

// isOverwritingInsert reports whether an INSERT can overwrite or delete
// existing rows (REPLACE, or INSERT ... ON DUPLICATE KEY UPDATE), which prior
// backup cannot back up. A plain INSERT only adds rows.
func isOverwritingInsert(n *ast.InsertStmt) bool {
	return n.IsReplace || len(n.OnDuplicateKey) > 0
}

// identifierKey normalizes an identifier for use as a map key/lookup, honoring
// the instance's case sensitivity. TiDB resolves table-name and alias
// qualifiers case-insensitively by default, so a case-mismatched reference
// (UPDATE test AS T SET t.c = ...) must still resolve to the same table.
func identifierKey(name string, isCaseSensitive bool) string {
	if isCaseSensitive {
		return name
	}
	return strings.ToLower(name)
}

// requireTargets fails when a recognized DML statement yields no backup target.
// Returning an empty list with no error would let the task executor treat the
// backup as a successful no-op and run the mutation unprotected (e.g. when a
// table alias collides with a CTE name, so the only target gets filtered out).
func requireTargets(infos []statementInfo, err error, kind string) ([]statementInfo, error) {
	if err != nil {
		return nil, err
	}
	if len(infos) == 0 {
		return nil, fmt.Errorf("prior backup could not determine a backup target for the %s statement", kind)
	}
	return infos, nil
}

func extractTablesFromDelete(databaseName string, n *ast.DeleteStmt, fullSQL string, isCaseSensitive bool) ([]statementInfo, error) {
	cteNames := collectCTENames(fullSQL, n.Loc)
	stmtText := extractStatementText(fullSQL, n.Loc)

	singleTables, keys := collectSingleTables(databaseName, cteNames, n.Tables, isCaseSensitive)

	if len(n.Using) == 0 {
		// Single-table DELETE: DELETE FROM t WHERE ...
		if len(singleTables) == 0 {
			return nil, nil
		}
		first := singleTables[keys[0]]
		return []statementInfo{{
			statement: stmtText,
			table:     first,
			node:      n,
			fullSQL:   fullSQL,
		}}, nil
	}

	// Multi-table DELETE: DELETE t1, t2 FROM t1 JOIN t2 ... WHERE ...
	// Tables = targets to delete from; Using = the referenced table list.
	refTables, _ := collectSingleTables(databaseName, cteNames, n.Using, isCaseSensitive)

	var result []statementInfo
	for _, key := range keys {
		target := singleTables[key]
		name := target.Table
		if target.Alias != "" {
			name = target.Alias
		}
		ref, ok := refTables[identifierKey(name, isCaseSensitive)]
		if !ok {
			return nil, fmt.Errorf("cannot extract reference table: no matched table %q in referenced table list", name)
		}
		// Skip only if the target resolves to a CTE reference (you can't delete a
		// CTE). A real table aliased with a CTE's name is still a delete target.
		if isCTERef(cteNames, ref) {
			continue
		}
		result = append(result, statementInfo{
			statement: stmtText,
			table:     ref,
			node:      n,
			fullSQL:   fullSQL,
		})
	}
	return result, nil
}

func extractTablesFromUpdate(databaseName string, n *ast.UpdateStmt, fullSQL string, catalog Catalog, isCaseSensitive bool) ([]statementInfo, error) {
	cteNames := collectCTENames(fullSQL, n.Loc)
	stmtText := extractStatementText(fullSQL, n.Loc)

	singleTables, keys := collectSingleTables(databaseName, cteNames, n.Tables, isCaseSensitive)

	// Determine which tables the SET clause writes, via column table prefixes.
	updatedTables := make(map[string]bool)
	var unqualifiedColumns []string
	for _, assign := range n.SetList {
		if assign == nil || assign.Column == nil {
			continue
		}
		table := assign.Column.Table
		if table == "" {
			updatedTables[""] = true
			unqualifiedColumns = append(unqualifiedColumns, assign.Column.Column)
			continue
		}
		// Look up the qualifier case-insensitively (TiDB default): the alias/name
		// resolves regardless of the case used in the SET clause.
		key := identifierKey(table, isCaseSensitive)
		// Skip only if the qualifier resolves to a CTE reference in the FROM — a
		// CTE can't be a mutation target. A real table aliased with a CTE's name
		// (its resolved table is real) is still an update target.
		ref, ok := singleTables[key]
		if !ok {
			return nil, fmt.Errorf("cannot extract reference table: no matched updated table %q in referenced table list", key)
		}
		if isCTERef(cteNames, ref) {
			continue
		}
		updatedTables[key] = true
	}

	// Resolve unqualified SET columns to their owning table(s) via metadata.
	// Exclude CTE refs from the candidates: a CTE can't be a mutation target,
	// and resolveUnqualifiedColumns' metadata-unavailable/unresolved fallback
	// would otherwise mark every candidate (CTEs included).
	if updatedTables[""] {
		delete(updatedTables, "")
		candidates := make(map[string]*tableReference, len(singleTables))
		for key, ref := range singleTables {
			if isCTERef(cteNames, ref) {
				continue
			}
			candidates[key] = ref
		}
		for t := range resolveUnqualifiedColumns(unqualifiedColumns, candidates, catalog) {
			updatedTables[t] = true
		}
	}

	// Single-table UPDATE: no explicit qualification needed.
	if len(updatedTables) == 0 && len(singleTables) == 1 {
		for _, ref := range singleTables {
			return []statementInfo{{
				statement: stmtText,
				table:     ref,
				node:      n,
				fullSQL:   fullSQL,
			}}, nil
		}
	}

	var result []statementInfo
	for _, table := range keys {
		if !updatedTables[table] {
			continue
		}
		ref := singleTables[table]
		result = append(result, statementInfo{
			statement: stmtText,
			table:     ref,
			node:      n,
			fullSQL:   fullSQL,
		})
	}
	return result, nil
}

// collectSingleTables walks TableExpr slices and collects TableReference entries
// keyed by alias or table name, and the keys in the order the statement first
// names them. A table's database is its explicit schema, or the statement's
// database when unqualified.
func collectSingleTables(databaseName string, cteNames map[string]bool, exprs []ast.TableExpr, isCaseSensitive bool) (map[string]*tableReference, []string) {
	result := make(map[string]*tableReference)
	var keys []string
	for _, expr := range exprs {
		keys = collectSingleTablesFromExpr(databaseName, cteNames, expr, isCaseSensitive, result, keys)
	}
	return result, keys
}

func collectSingleTablesFromExpr(databaseName string, cteNames map[string]bool, expr ast.TableExpr, isCaseSensitive bool, out map[string]*tableReference, keys []string) []string {
	switch e := expr.(type) {
	case *ast.TableRef:
		db := e.Schema
		if db == "" {
			db = databaseName
		}
		ref := &tableReference{Database: db, Table: e.Name, Alias: e.Alias, ExplicitSchema: e.Schema != ""}
		// Key by alias-or-name, normalized for case-insensitive instances (TiDB
		// default) so a case-mismatched qualifier still resolves. The original
		// Table/Alias on ref are preserved for the emitted SQL.
		key := e.Name
		if e.Alias != "" {
			key = e.Alias
		}
		key = identifierKey(key, isCaseSensitive)
		// A schema-qualified physical table and an unqualified same-named CTE can
		// coexist in one FROM (TiDB keeps them distinct) but collapse to the same
		// map key. Keep the real table: a CTE is never a backup target, and
		// letting it shadow a physical target would drop that target's backup.
		existing, ok := out[key]
		if ok && !isCTERef(cteNames, existing) && isCTERef(cteNames, ref) {
			return keys
		}
		if !ok {
			keys = append(keys, key)
		}
		out[key] = ref
	case *ast.JoinClause:
		if e.Left != nil {
			keys = collectSingleTablesFromExpr(databaseName, cteNames, e.Left, isCaseSensitive, out, keys)
		}
		if e.Right != nil {
			keys = collectSingleTablesFromExpr(databaseName, cteNames, e.Right, isCaseSensitive, out, keys)
		}
	default:
	}
	return keys
}

// resolveUnqualifiedColumns resolves unqualified SET column names to their
// owning table(s) using each table's own database's metadata. Falls back to
// all referenced tables when that metadata is unavailable or a column cannot
// be located.
func resolveUnqualifiedColumns(columns []string, singleTables map[string]*tableReference, catalog Catalog) map[string]bool {
	result := make(map[string]bool)

	databases := make(map[string]Database)
	for _, ref := range singleTables {
		if _, ok := databases[ref.Database]; ok {
			continue
		}
		var database Database
		if catalog.GetDatabase != nil {
			if db, err := catalog.GetDatabase(ref.Database); err == nil {
				database = db
			}
		}
		if database == nil || !database.HasSchema() {
			for t := range singleTables {
				result[t] = true
			}
			return result
		}
		databases[ref.Database] = database
	}

	for _, col := range columns {
		resolved := false
		for aliasOrName, ref := range singleTables {
			tableMetadata := databases[ref.Database].GetTable(ref.Table)
			if tableMetadata == nil {
				continue
			}
			if hasColumn(tableMetadata, col) {
				result[aliasOrName] = true
				resolved = true
			}
		}
		if !resolved {
			for t := range singleTables {
				result[t] = true
			}
			return result
		}
	}
	return result
}

// hasColumn reports whether table has the column. TiDB column names are
// case-insensitive.
func hasColumn(table *metadata.TableMetadata, name string) bool {
	name = strings.ToLower(name)
	for _, column := range table.GetColumns() {
		if strings.ToLower(column.GetName()) == name {
			return true
		}
	}
	return false
}

// collectCTENames returns the names of the CTEs the statement opens with,
// lower-cased for case-insensitive matching.
func collectCTENames(fullSQL string, stmtLoc ast.Loc) map[string]bool {
	result := make(map[string]bool)
	for _, cte := range parseCTEs(withClause(fullSQL, stmtLoc)) {
		result[strings.ToLower(cte.Name)] = true
	}
	return result
}

// isCTERef reports whether ref resolves to a CTE. A CTE reference is always
// unqualified, so a schema-qualified physical table (db.test) is never a CTE
// even if its name matches one. CTE names match case-insensitively (TiDB
// resolves a case-mismatched reference to the CTE, which shadows a same-named
// real table), consistent with the file's other identifier comparisons.
func isCTERef(cteNames map[string]bool, ref *tableReference) bool {
	return !ref.ExplicitSchema && cteNames[strings.ToLower(ref.Table)]
}

// writeCTEPrefix writes the statement's WITH (CTE) clause before the backup
// SELECT, so a SELECT whose FROM references a CTE stays valid.
func writeCTEPrefix(buf *strings.Builder, node ast.Node, fullSQL string) {
	cte := extractCTE(fullSQL, nodeStmtLoc(node))
	if cte == "" {
		return
	}
	fmt.Fprintf(buf, "%s ", cte)
}

// extractCTE returns the WITH clause the statement opens with, or "" when it
// has none or the clause does not parse.
func extractCTE(fullSQL string, stmtLoc ast.Loc) string {
	clause := withClause(fullSQL, stmtLoc)
	if len(parseCTEs(clause)) == 0 {
		return ""
	}
	return clause
}

// withClause returns the WITH clause that opens the UPDATE or DELETE at loc, or
// "". omni starts the node at its WITH clause and keeps no CTE on it, so the
// clause is the text before the UPDATE or DELETE keyword outside parentheses.
func withClause(sql string, loc ast.Loc) string {
	if loc.Start < 0 || loc.End > len(sql) || loc.Start >= loc.End {
		return ""
	}
	text := sql[loc.Start:loc.End]
	tokens := parser.Tokenize(text)
	if len(tokens) == 0 || parser.TokenName(tokens[0].Type) != "WITH" {
		return ""
	}
	depth := 0
	for _, token := range tokens[1:] {
		switch token.Type {
		case '(':
			depth++
		case ')':
			depth--
		default:
			if depth != 0 {
				continue
			}
			if name := parser.TokenName(token.Type); name == "UPDATE" || name == "DELETE" {
				return strings.TrimSpace(text[:token.Loc])
			}
		}
	}
	return ""
}

// nodeStmtLoc returns the source Loc of a DML statement node.
func nodeStmtLoc(node ast.Node) ast.Loc {
	switch n := node.(type) {
	case *ast.UpdateStmt:
		return n.Loc
	case *ast.DeleteStmt:
		return n.Loc
	}
	return ast.Loc{}
}

// parseCTEs returns the CTEs of a WITH clause, or nil when it does not parse.
func parseCTEs(clause string) []*ast.CommonTableExpr {
	if clause == "" {
		return nil
	}
	// Wrap the clause with a dummy SELECT so it parses as a complete statement.
	parsed, err := parser.Parse(clause + " SELECT 1")
	if err != nil || parsed == nil {
		return nil
	}
	for _, item := range parsed.Items {
		if sel, ok := item.(*ast.SelectStmt); ok && len(sel.CTEs) > 0 {
			return sel.CTEs
		}
	}
	return nil
}

func extractStatementText(fullSQL string, loc ast.Loc) string {
	start := max(0, loc.Start)
	end := loc.End
	if end <= start || end > len(fullSQL) {
		end = len(fullSQL)
	}
	return strings.TrimSpace(fullSQL[start:end])
}

func generateSQL(statementInfoList []statementInfo, opts BackupOptions) ([]BackupStatement, error) {
	// Every backup reads its rows before any statement runs, so a statement's
	// LIMIT after another statement on its table may pick rows no backup read.
	for i, item := range statementInfoList {
		if !hasLimit(item.node) {
			continue
		}
		for _, earlier := range statementInfoList[:i] {
			if equalTable(earlier.table, item.table, opts.CaseSensitive) {
				return nil, fmt.Errorf("prior backup cannot handle a statement with LIMIT after another statement on the same table %s.%s", item.table.Database, item.table.Table)
			}
		}
	}
	if len(statementInfoList) <= maxMixedDMLCount {
		// Each statement's backup reads the table before any statement runs,
		// so two backups can hold one row; restoring a DELETE's backup inserts
		// it, and the other restore inserts it again.
		for i, item := range statementInfoList {
			for _, earlier := range statementInfoList[:i] {
				if equalTable(earlier.table, item.table, opts.CaseSensitive) && (isDelete(earlier.node) || isDelete(item.node)) {
					return nil, fmt.Errorf("prior backup cannot back up a DELETE and another statement on the same table %s.%s separately", item.table.Database, item.table.Table)
				}
			}
		}
		if err := checkDependentUpdates(statementInfoList, opts); err != nil {
			return nil, err
		}
		if err := checkSeparateUniqueKeys(statementInfoList, opts); err != nil {
			return nil, err
		}
		return generateSQLForMixedDML(statementInfoList, opts)
	}
	return generateSQLForSingleTable(statementInfoList, opts)
}

// checkDependentUpdates refuses an UPDATE that picks its rows by a column an
// earlier UPDATE of its table changes, unless the earlier restore covers every
// column it sets. Its own backup reads the rows before the earlier UPDATE
// runs, so only the earlier backup holds a row the earlier UPDATE makes it
// match.
func checkDependentUpdates(statementInfoList []statementInfo, opts BackupOptions) error {
	for i, item := range statementInfoList {
		update, ok := item.node.(*ast.UpdateStmt)
		if !ok {
			continue
		}
		for _, earlier := range statementInfoList[:i] {
			earlierUpdate, ok := earlier.node.(*ast.UpdateStmt)
			if !ok || !equalTable(earlier.table, item.table, opts.CaseSensitive) {
				continue
			}
			table := item.table
			columns, err := opts.classifyColumns(table.Database, table.Table)
			if err != nil {
				return fmt.Errorf("failed to classify columns: %w", err)
			}
			restored := make(map[string]bool)
			for _, column := range restoredColumns(earlierUpdate, table, columns.Normal) {
				restored[strings.ToLower(column)] = true
			}
			if !slices.ContainsFunc(restoredColumns(update, table, columns.Normal), func(column string) bool { return !restored[strings.ToLower(column)] }) {
				continue
			}
			changed := make(map[string]bool)
			for _, assignment := range earlierUpdate.SetList {
				if assignment.Column != nil {
					changed[strings.ToLower(assignment.Column.Column)] = true
				}
			}
			for _, column := range columns.Generated {
				changed[strings.ToLower(column)] = true
			}
			onUpdate, err := onUpdateColumns(opts, table)
			if err != nil {
				return err
			}
			for _, column := range onUpdate {
				changed[strings.ToLower(column)] = true
			}
			if selectsBy(update, changed) {
				return fmt.Errorf("prior backup cannot back up UPDATEs of %s.%s separately when one picks its rows by a column an earlier one changes", table.Database, table.Table)
			}
		}
	}
	return nil
}

// checkSeparateUniqueKeys refuses UPDATEs of one table that together change a
// unique key as the restore of one backup would refuse them: each backup's
// restore sees only its own UPDATE.
func checkSeparateUniqueKeys(statementInfoList []statementInfo, opts BackupOptions) error {
	for i, item := range statementInfoList {
		if _, ok := item.node.(*ast.UpdateStmt); !ok || opts.Catalog.GetDatabase == nil {
			continue
		}
		var updates []*ast.UpdateStmt
		for j, other := range statementInfoList {
			update, ok := other.node.(*ast.UpdateStmt)
			if !ok || !equalTable(other.table, item.table, opts.CaseSensitive) {
				continue
			}
			if j < i {
				// The table's first UPDATE checked them all.
				updates = nil
				break
			}
			if !slices.Contains(updates, update) {
				updates = append(updates, update)
			}
		}
		if len(updates) < 2 {
			continue
		}
		table := item.table
		columns, err := opts.classifyColumns(table.Database, table.Table)
		if err != nil {
			return fmt.Errorf("failed to classify columns: %w", err)
		}
		db, err := findDatabase(opts.Catalog, opts.CaseSensitive, table.Database)
		if err != nil {
			return fmt.Errorf("prior backup cannot read the unique keys of %s.%s: %w", table.Database, table.Table, err)
		}
		var tableMetadata *metadata.TableMetadata
		if db != nil && db.HasSchema() {
			tableMetadata = db.GetTable(table.Table)
		}
		if tableMetadata == nil {
			return fmt.Errorf("prior backup cannot read the unique keys of %s.%s: the table has no metadata", table.Database, table.Table)
		}
		updateColumns, assignments := updateChanges(tableMetadata, updates, table.Database, table.Table, columns.Normal)
		if key := changedUniqueKey(tableMetadata, updateColumns, assignments); key != "" {
			return fmt.Errorf("prior backup cannot back up UPDATEs of %s.%s separately: together they change unique key %s, so a restore could match another row", table.Database, table.Table, key)
		}
	}
	return nil
}

// restoredColumns returns the columns of table an UPDATE's restore sets back.
func restoredColumns(n *ast.UpdateStmt, table *tableReference, normalColumns []string) []string {
	singleTables := extractSingleTablesFromTableExprs(table.Database, n.Tables)
	return extractUpdateColumns(n.SetList, table.Database, table.Table, singleTables, normalColumns)
}

// onUpdateColumns returns the columns of table the server sets ON UPDATE.
func onUpdateColumns(opts BackupOptions, table *tableReference) ([]string, error) {
	if opts.Catalog.GetDatabase == nil {
		return nil, nil
	}
	db, err := findDatabase(opts.Catalog, opts.CaseSensitive, table.Database)
	if err != nil {
		return nil, fmt.Errorf("prior backup cannot read the columns of %s.%s: %w", table.Database, table.Table, err)
	}
	if db == nil || !db.HasSchema() {
		return nil, fmt.Errorf("prior backup cannot read the columns of %s.%s: the database has no metadata", table.Database, table.Table)
	}
	tableMetadata := db.GetTable(table.Table)
	if tableMetadata == nil {
		return nil, fmt.Errorf("prior backup cannot read the columns of %s.%s: the table has no metadata", table.Database, table.Table)
	}
	var result []string
	for _, column := range tableMetadata.Columns {
		if column.GetOnUpdate() != "" {
			result = append(result, column.GetName())
		}
	}
	return result, nil
}

// selectsBy reports whether an UPDATE's WHERE or joins may read a column
// named in columns. A NATURAL join reads columns it does not name.
func selectsBy(n *ast.UpdateStmt, columns map[string]bool) bool {
	found := false
	inspect := func(node ast.Node) {
		ast.Inspect(node, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.ColumnRef:
				found = found || columns[strings.ToLower(node.Column)]
			case *ast.UsingCondition:
				for _, column := range node.Columns {
					found = found || columns[strings.ToLower(column)]
				}
			case *ast.JoinClause:
				found = found || node.Type == ast.JoinNatural || node.Type == ast.JoinNaturalLeft || node.Type == ast.JoinNaturalRight
			}
			return !found
		})
	}
	for _, table := range n.Tables {
		inspect(table)
	}
	if n.Where != nil {
		inspect(n.Where)
	}
	return found
}

func generateSQLForSingleTable(statementInfoList []statementInfo, opts BackupOptions) ([]BackupStatement, error) {
	table := statementInfoList[0].table

	for _, item := range statementInfoList {
		if !equalTable(table, item.table, opts.CaseSensitive) {
			return nil, fmt.Errorf("prior backup cannot handle statements on different tables more than %d", maxMixedDMLCount)
		}
		// This path unions the statements into one backup SELECT. A WITH
		// (CTE) prefix can't be emitted per union arm (TiDB rejects WITH after
		// UNION), so reject CTE statements here. CTEs are still supported on
		// the per-statement mixed-DML path (<= maxMixedDMLCount).
		if extractCTE(item.fullSQL, nodeStmtLoc(item.node)) != "" {
			return nil, fmt.Errorf("prior backup does not support WITH (CTE) statements when more than %d DML statements target the same table", maxMixedDMLCount)
		}
	}
	columns, err := opts.classifyColumns(table.Database, table.Table)
	if err != nil {
		return nil, fmt.Errorf("failed to classify columns: %w", err)
	}
	// Without a row key, a row two statements both read cannot be told from
	// rows that are equal.
	if !columns.RowKey {
		return nil, errors.New("prior backup cannot combine several statements on a table without a primary key or a unique key of non-null columns")
	}
	var nodes []ast.Node
	for _, item := range statementInfoList {
		nodes = append(nodes, item.node)
	}
	if err := checkForeignKeys(opts, table, nodes); err != nil {
		return nil, err
	}

	targetTable := fmt.Sprintf("%s_%s_%s", opts.TablePrefix, table.Table, table.Database)
	targetTable, _ = truncateString(targetTable, maxTableNameLength)
	var buf strings.Builder
	fmt.Fprintf(&buf, "CREATE TABLE %s.%s LIKE %s.%s;\n", quoteIdentifier(opts.BackupDatabase), quoteIdentifier(targetTable), quoteIdentifier(table.Database), quoteIdentifier(table.Table))

	// The columns are listed, as a wildcard leaves invisible columns out.
	fmt.Fprintf(&buf, "INSERT INTO %s.%s", quoteIdentifier(opts.BackupDatabase), quoteIdentifier(targetTable))
	if len(columns.Normal) > 0 {
		fmt.Fprintf(&buf, " (%s)", quoteColumnList(columns.Normal, "", ","))
	}
	for i, item := range statementInfoList {
		if i != 0 {
			// Statements that read the same row back it up once; the row key
			// makes the copies equal.
			buf.WriteString("\n  UNION DISTINCT\n")
		}
		tableNameOrAlias := item.table.Table
		if len(item.table.Alias) > 0 {
			tableNameOrAlias = item.table.Alias
		}
		// Each arm keeps its own ORDER BY and LIMIT only inside parentheses.
		buf.WriteString("  (")
		writeSelectList(&buf, item.node, tableNameOrAlias, columns.Normal)
		buf.WriteString(" FROM ")
		filter, err := outerJoinFilter(item.node, tableNameOrAlias, columns)
		if err != nil {
			return nil, err
		}
		writeSuffixSelectClause(&buf, item.node, item.fullSQL, filter)
		buf.WriteByte(')')
	}

	buf.WriteByte(';')

	return []BackupStatement{
		{
			Statement:   buf.String(),
			SourceTable: table.Table,
			BackupTable: targetTable,
			ByteStart:   statementInfoList[0].byteStart,
			ByteEnd:     statementInfoList[len(statementInfoList)-1].byteEnd,
		},
	}, nil
}

// equalIdentifier compares two SQL identifiers honoring the instance's case
// sensitivity. Bytebase treats TiDB instances as case-insensitive today, but
// honoring the flag keeps this consistent with ClassifyColumns.
func equalIdentifier(a, b string, caseSensitive bool) bool {
	if caseSensitive {
		return a == b
	}
	return strings.EqualFold(a, b)
}

func equalTable(a, b *tableReference, caseSensitive bool) bool {
	if a == nil || b == nil {
		return false
	}
	if a.Database != "" && b.Database != "" && !equalIdentifier(a.Database, b.Database, caseSensitive) {
		return false
	}
	return equalIdentifier(a.Table, b.Table, caseSensitive)
}

func generateSQLForMixedDML(statementInfoList []statementInfo, opts BackupOptions) ([]BackupStatement, error) {
	var result []BackupStatement
	offsetLength := 1
	if len(statementInfoList) > 1 {
		offsetLength = digitCount(statementInfoList[len(statementInfoList)-1].offset)
	}

	for _, statementInfo := range statementInfoList {
		table := statementInfo.table
		targetTable := fmt.Sprintf("%s_%0*d_%s", opts.TablePrefix, offsetLength, statementInfo.offset, table.Table)
		targetTable, _ = truncateString(targetTable, maxTableNameLength)
		// If enforce_gtid_consistency = true, we cannot run CREATE TABLE .. AS SELECT.
		// So we create the table first and then run INSERT INTO .. SELECT.
		var buf strings.Builder
		fmt.Fprintf(&buf, "CREATE TABLE %s.%s LIKE %s.%s;\n", quoteIdentifier(opts.BackupDatabase), quoteIdentifier(targetTable), quoteIdentifier(table.Database), quoteIdentifier(table.Table))
		columns, err := opts.classifyColumns(table.Database, table.Table)
		if err != nil {
			return nil, fmt.Errorf("failed to classify columns: %w", err)
		}
		// Without a row key, a row a join repeats cannot be told from rows
		// that are equal.
		if !columns.RowKey && joins(statementInfo.node) {
			return nil, errors.New("prior backup cannot back up a table without a primary key or a unique key of non-null columns from a statement that joins other tables")
		}
		if err := checkForeignKeys(opts, table, []ast.Node{statementInfo.node}); err != nil {
			return nil, err
		}
		tableNameOrAlias := table.Table
		if len(table.Alias) > 0 {
			tableNameOrAlias = table.Alias
		}
		filter, err := outerJoinFilter(statementInfo.node, tableNameOrAlias, columns)
		if err != nil {
			return nil, err
		}
		// The columns are listed, as a wildcard leaves invisible columns out.
		fmt.Fprintf(&buf, "INSERT INTO %s.%s ", quoteIdentifier(opts.BackupDatabase), quoteIdentifier(targetTable))
		if len(columns.Normal) > 0 {
			fmt.Fprintf(&buf, "(%s) ", quoteColumnList(columns.Normal, "", ","))
		}
		writeCTEPrefix(&buf, statementInfo.node, statementInfo.fullSQL)
		writeSelectList(&buf, statementInfo.node, tableNameOrAlias, columns.Normal)
		buf.WriteString(" FROM ")
		writeSuffixSelectClause(&buf, statementInfo.node, statementInfo.fullSQL, filter)
		buf.WriteByte(';')
		result = append(result, BackupStatement{
			Statement:   buf.String(),
			SourceTable: table.Table,
			BackupTable: targetTable,
			ByteStart:   statementInfo.byteStart,
			ByteEnd:     statementInfo.byteEnd,
		})
	}
	// Truncation can give two backups one name.
	for i := range result {
		for j := range i {
			if equalIdentifier(result[i].BackupTable, result[j].BackupTable, opts.CaseSensitive) {
				a := statementInfoList[j].table.Database + "." + statementInfoList[j].table.Table
				b := statementInfoList[i].table.Database + "." + statementInfoList[i].table.Table
				return nil, fmt.Errorf("prior backup cannot name the backups of %s and %s apart: both are %s", min(a, b), max(a, b), result[i].BackupTable)
			}
		}
	}
	return result, nil
}

// writeSelectList writes the SELECT of a backup: DISTINCT when a join can
// repeat a row, which the row key makes equal copies of, then the columns.
func writeSelectList(buf *strings.Builder, node ast.Node, tableNameOrAlias string, columns []string) {
	buf.WriteString("SELECT ")
	if joins(node) {
		buf.WriteString("DISTINCT ")
	}
	if len(columns) == 0 {
		fmt.Fprintf(buf, "%s.*", quoteIdentifier(tableNameOrAlias))
		return
	}
	buf.WriteString(quoteColumnList(columns, quoteIdentifier(tableNameOrAlias)+".", ","))
}

// hasLimit reports whether an UPDATE or DELETE has a LIMIT.
func hasLimit(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.UpdateStmt:
		return n.Limit != nil
	case *ast.DeleteStmt:
		return n.Limit != nil
	}
	return false
}

// joins reports whether an UPDATE or DELETE reads more than one table, so a
// row it changes may come once per match.
func joins(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.UpdateStmt:
		return !singleTable(n.Tables)
	case *ast.DeleteStmt:
		if len(n.Using) > 0 {
			return !singleTable(n.Using)
		}
		return !singleTable(n.Tables)
	}
	return false
}

func singleTable(exprs []ast.TableExpr) bool {
	if len(exprs) != 1 {
		return false
	}
	_, ok := exprs[0].(*ast.TableRef)
	return ok
}

// quoteIdentifier quotes name in backticks, doubling any backtick in it.
func quoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// quoteColumnList quotes each column, after prefix, and joins them with sep.
func quoteColumnList(columns []string, prefix, sep string) string {
	quoted := make([]string, 0, len(columns))
	for _, column := range columns {
		quoted = append(quoted, prefix+quoteIdentifier(column))
	}
	return strings.Join(quoted, sep)
}

// outerJoinFilter returns the condition that drops the rows an outer join
// makes up for node's target, which hold NULL in every column, or "" when the
// target is on no outer join's nullable side.
func outerJoinFilter(node ast.Node, tableNameOrAlias string, columns TableColumns) (string, error) {
	var tables []ast.TableExpr
	var where ast.ExprNode
	switch n := node.(type) {
	case *ast.UpdateStmt:
		tables, where = n.Tables, n.Where
	case *ast.DeleteStmt:
		tables, where = n.Tables, n.Where
		if len(n.Using) > 0 {
			tables = n.Using
		}
	}
	if !onNullableSide(tables, tableNameOrAlias, false) {
		return "", nil
	}
	if where != nil {
		if _, ok := exprLoc(where); !ok {
			return "", fmt.Errorf("prior backup cannot place the filter for %s's outer join", tableNameOrAlias)
		}
	}
	if len(columns.RowKeyColumns) == 0 {
		return "", fmt.Errorf("prior backup cannot tell %s's rows from the rows its outer join makes up", tableNameOrAlias)
	}
	return quoteIdentifier(tableNameOrAlias) + "." + quoteIdentifier(columns.RowKeyColumns[0]) + " IS NOT NULL", nil
}

// onNullableSide reports whether the table named name (its alias, if any) is
// on the side of an outer join that the join fills with NULLs.
func onNullableSide(exprs []ast.TableExpr, name string, nullable bool) bool {
	for _, expr := range exprs {
		switch e := expr.(type) {
		case *ast.TableRef:
			key := e.Name
			if e.Alias != "" {
				key = e.Alias
			}
			if strings.EqualFold(key, name) {
				return nullable
			}
		case *ast.JoinClause:
			left, right := nullable, nullable
			switch e.Type {
			case ast.JoinLeft, ast.JoinNaturalLeft:
				right = true
			case ast.JoinRight, ast.JoinNaturalRight:
				left = true
			default:
			}
			if onNullableSide([]ast.TableExpr{e.Left}, name, left) || onNullableSide([]ast.TableExpr{e.Right}, name, right) {
				return true
			}
		}
	}
	return false
}

// checkForeignKeys refuses a backup when a foreign key, in the table's own
// database or another, cascades the change to rows the backup leaves out: ON
// DELETE for a DELETE, and ON UPDATE for an UPDATE that sets a column the key
// references. A catalog without GetDatabase has no foreign keys to read.
func checkForeignKeys(opts BackupOptions, table *tableReference, nodes []ast.Node) error {
	if opts.Catalog.GetDatabase == nil {
		return nil
	}
	db, err := findDatabase(opts.Catalog, opts.CaseSensitive, table.Database)
	if err != nil {
		return fmt.Errorf("prior backup cannot read the foreign keys of %s.%s: %w", table.Database, table.Table, err)
	}
	if db == nil || !db.HasSchema() {
		return fmt.Errorf("prior backup cannot read the foreign keys of %s.%s: the database has no metadata", table.Database, table.Table)
	}
	deletes := false
	setColumns := make(map[string]bool)
	for _, node := range nodes {
		switch n := node.(type) {
		case *ast.DeleteStmt:
			deletes = true
		case *ast.UpdateStmt:
			for _, assign := range n.SetList {
				if assign != nil && assign.Column != nil {
					setColumns[strings.ToLower(assign.Column.Column)] = true
				}
			}
			// The server sets the ON UPDATE columns too.
			for _, column := range db.GetTable(table.Table).GetColumns() {
				if column.GetOnUpdate() != "" {
					setColumns[strings.ToLower(column.GetName())] = true
				}
			}
		default:
		}
	}
	others, err := referencingDatabases(opts, table.Database)
	if err != nil {
		return fmt.Errorf("prior backup cannot read the foreign keys into %s.%s: %w", table.Database, table.Table, err)
	}
	for i, holder := range append([]Database{db}, others...) {
		for _, name := range holder.ListTableNames() {
			child := holder.GetTable(name)
			for _, fk := range child.GetForeignKeys() {
				// An empty referenced database is the key's own.
				referencedDatabase := fk.GetReferencedSchema()
				if referencedDatabase == "" {
					referencedDatabase = holder.Name()
				}
				if !equalIdentifier(referencedDatabase, table.Database, opts.CaseSensitive) || !equalIdentifier(fk.GetReferencedTable(), table.Table, opts.CaseSensitive) {
					continue
				}
				childName := child.GetName()
				if i > 0 {
					childName = holder.Name() + "." + childName
				}
				if deletes && changesChild(fk.GetOnDelete()) {
					return fmt.Errorf("prior backup cannot back up %s.%s: foreign key %s of %s is ON DELETE %s, and the rows it changes are not backed up", table.Database, table.Table, fk.GetName(), childName, strings.ToUpper(fk.GetOnDelete()))
				}
				referenced := false
				for _, column := range fk.GetReferencedColumns() {
					referenced = referenced || setColumns[strings.ToLower(column)]
				}
				if referenced && changesChild(fk.GetOnUpdate()) {
					return fmt.Errorf("prior backup cannot back up %s.%s: foreign key %s of %s is ON UPDATE %s, and the rows it changes are not backed up", table.Database, table.Table, fk.GetName(), childName, strings.ToUpper(fk.GetOnUpdate()))
				}
			}
		}
	}
	return nil
}

// referencingDatabases returns the synced databases besides database whose
// foreign keys may reference it. A database without metadata is skipped: its
// foreign keys are unknown.
func referencingDatabases(opts BackupOptions, database string) ([]Database, error) {
	list := opts.Catalog.ListDatabaseNames
	if opts.ReferencingDatabases != nil {
		list = func() ([]string, error) { return opts.ReferencingDatabases(database) }
	}
	names, err := list()
	if err != nil {
		return nil, err
	}
	var result []Database
	for _, name := range names {
		if equalIdentifier(name, database, opts.CaseSensitive) {
			continue
		}
		db, err := opts.Catalog.GetDatabase(name)
		if err != nil {
			return nil, err
		}
		if db != nil && db.HasSchema() {
			result = append(result, db)
		}
	}
	return result, nil
}

// changesChild reports whether a foreign key action changes the child rows.
func changesChild(action string) bool {
	switch strings.ToUpper(action) {
	case "CASCADE", "SET NULL", "SET DEFAULT":
		return true
	}
	return false
}

// findDatabase returns the database the catalog lists under name, or nil.
func findDatabase(catalog Catalog, caseSensitive bool, name string) (Database, error) {
	if catalog.ListDatabaseNames == nil {
		return nil, errors.New("the catalog has no ListDatabaseNames")
	}
	names, err := catalog.ListDatabaseNames()
	if err != nil {
		return nil, err
	}
	for _, listed := range names {
		if equalIdentifier(listed, name, caseSensitive) {
			return catalog.GetDatabase(listed)
		}
	}
	return nil, nil
}

// isDelete reports whether node is a DELETE.
func isDelete(node ast.Node) bool {
	_, ok := node.(*ast.DeleteStmt)
	return ok
}

// digitCount returns the number of decimal digits of n.
func digitCount(n int) int {
	length := 1
	for {
		if n < 10 {
			return length
		}
		n /= 10
		length++
	}
}

// writeSuffixSelectClause writes the "<table refs> WHERE ... ORDER BY ... LIMIT ..."
// suffix of a DML statement, sliced from the original SQL via the node's Loc.
func writeSuffixSelectClause(buf *strings.Builder, node ast.Node, fullSQL string, filter string) {
	switch n := node.(type) {
	case *ast.UpdateStmt:
		writeUpdateSuffix(buf, n, fullSQL, filter)
	case *ast.DeleteStmt:
		writeDeleteSuffix(buf, n, fullSQL, filter)
	}
}

// withFilter returns sql[start:end] with filter ANDed to where, which lies in
// that range, or appended as a WHERE when where is nil. A statement whose
// target an outer join can leave NULL joins tables, so it has no ORDER BY or
// LIMIT after its WHERE.
func withFilter(sql string, start, end int, where ast.ExprNode, filter string) string {
	if filter == "" {
		return sql[start:end]
	}
	if where == nil {
		return strings.TrimSpace(sql[start:end]) + " WHERE " + filter
	}
	loc, _ := exprLoc(where)
	return sql[start:loc.Start] + "(" + sql[loc.Start:loc.End] + ") AND " + filter + sql[loc.End:end]
}

func writeUpdateSuffix(buf *strings.Builder, n *ast.UpdateStmt, sql string, filter string) {
	// "table_refs": from the first table ref to the last table ref's end.
	if len(n.Tables) > 0 {
		start := nodeLocStart(n.Tables[0])
		end := nodeLocEnd(n.Tables[len(n.Tables)-1])
		if start >= 0 && end > start && end <= len(sql) {
			// omni excludes parentheses wrapping the table-ref list, so a
			// parenthesized join operand can leave the slice unbalanced.
			buf.WriteString(balancedTableRefs(sql[start:end]))
		}
	}

	// Everything after the last SET assignment is WHERE + ORDER BY + LIMIT.
	if len(n.SetList) > 0 {
		lastAssign := n.SetList[len(n.SetList)-1]
		afterSet := lastAssign.Loc.End
		stmtEnd := n.Loc.End
		if stmtEnd <= 0 || stmtEnd > len(sql) {
			stmtEnd = len(sql)
		}
		// With no WHERE, ORDER BY or LIMIT, the suffix is empty but for the
		// filter.
		if afterSet >= 0 && afterSet <= stmtEnd {
			suffix := strings.TrimSpace(withFilter(sql, afterSet, stmtEnd, n.Where, filter))
			if suffix != "" {
				fmt.Fprintf(buf, " %s", suffix)
			}
		}
	}
}

func writeDeleteSuffix(buf *strings.Builder, n *ast.DeleteStmt, sql string, filter string) {
	// Single-table DELETE: from the table ref to statement end.
	// Multi-table DELETE: from the USING/reference table list to statement end.
	var start int
	switch {
	case len(n.Using) > 0:
		start = nodeLocStart(n.Using[0])
	case len(n.Tables) > 0:
		start = nodeLocStart(n.Tables[0])
	default:
		return
	}
	end := n.Loc.End
	if end <= 0 || end > len(sql) {
		end = len(sql)
	}
	if start >= 0 && end > start {
		// omni excludes parentheses wrapping the table-ref list, so the slice can
		// carry an unmatched ")"; rebalance it before emitting.
		buf.WriteString(balancedTableRefs(withFilter(sql, start, end, n.Where, filter)))
	}
}

// balancedTableRefs returns s (trimmed) with parentheses balanced. omni's
// JoinClause/TableRef Loc excludes a wrapping "(" or ")", so a sliced table-ref
// list can carry an unmatched ")" (a parenthesized left join operand) and/or an
// unmatched "(" (a right operand). The missing parentheses only group, so their
// source position is irrelevant — prepend "(" and append ")" to balance.
func balancedTableRefs(s string) string {
	leading, trailing := parenDeficit(s)
	s = strings.TrimSpace(s)
	if leading > 0 {
		s = strings.Repeat("(", leading) + s
	}
	if trailing > 0 {
		s += strings.Repeat(")", trailing)
	}
	return s
}

// parenDeficit returns how many "(" must be prepended and ")" appended to
// balance s, ignoring parentheses inside string/identifier literals ('...',
// "...", `...`) and comments (/* */, -- , #).
func parenDeficit(s string) (leading int, trailing int) {
	open := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\'' || c == '"' || c == '`':
			i = skipQuoted(s, i)
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			i = skipBlockComment(s, i)
		case c == '-' && i+1 < len(s) && s[i+1] == '-' && (i+2 >= len(s) || isASCIISpace(s[i+2])):
			i = skipLineComment(s, i)
		case c == '#':
			i = skipLineComment(s, i)
		case c == '(':
			open++
		case c == ')':
			if open > 0 {
				open--
			} else {
				leading++
			}
		default:
		}
	}
	return leading, open
}

// skipQuoted returns the index of the closing quote of the string/identifier
// literal opened at i (s[i] is the opening quote), or len(s)-1 if unterminated.
func skipQuoted(s string, i int) int {
	quote := s[i]
	for j := i + 1; j < len(s); {
		switch {
		case s[j] == '\\' && quote != '`':
			j += 2 // backslash escape ('...'/"..." only)
		case s[j] == quote && j+1 < len(s) && s[j+1] == quote:
			j += 2 // doubled-quote escape ('' "" ``)
		case s[j] == quote:
			return j
		default:
			j++
		}
	}
	return len(s) - 1
}

// skipBlockComment returns the index of the closing "/" of the /* */ comment
// opened at i, or len(s)-1 if unterminated.
func skipBlockComment(s string, i int) int {
	for j := i + 2; j+1 < len(s); j++ {
		if s[j] == '*' && s[j+1] == '/' {
			return j + 1
		}
	}
	return len(s) - 1
}

// skipLineComment returns the index of the newline ending the -- or # comment
// opened at i, or len(s)-1 if it runs to the end.
func skipLineComment(s string, i int) int {
	for j := i; j < len(s); j++ {
		if s[j] == '\n' {
			return j
		}
	}
	return len(s) - 1
}

func isASCIISpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func nodeLocStart(expr ast.TableExpr) int {
	switch e := expr.(type) {
	case *ast.TableRef:
		return e.Loc.Start
	case *ast.JoinClause:
		return e.Loc.Start
	case *ast.SubqueryExpr:
		return e.Loc.Start
	}
	return -1
}

func nodeLocEnd(expr ast.TableExpr) int {
	switch e := expr.(type) {
	case *ast.TableRef:
		return e.Loc.End
	case *ast.JoinClause:
		return e.Loc.End
	case *ast.SubqueryExpr:
		return e.Loc.End
	}
	return -1
}

func (opts BackupOptions) classifyColumns(database, table string) (TableColumns, error) {
	if opts.Columns != nil {
		return opts.Columns(database, table)
	}
	return ClassifyColumns(opts.Catalog, opts.CaseSensitive, database, table)
}

// ClassifyColumns returns what a backup needs of database.table: its
// generated and other columns, in table order, and whether a key tells its
// rows apart. The database is matched against ListDatabaseNames; a database
// the catalog does not have is a *NotFoundError.
func ClassifyColumns(catalog Catalog, caseSensitive bool, database, table string) (TableColumns, error) {
	if catalog.GetDatabase == nil {
		return TableColumns{}, errors.New("the catalog has no GetDatabase")
	}
	if catalog.ListDatabaseNames == nil {
		return TableColumns{}, errors.New("the catalog has no ListDatabaseNames")
	}

	var db Database
	allDatabaseNames, err := catalog.ListDatabaseNames()
	if err != nil {
		return TableColumns{}, fmt.Errorf("failed to list databases names: %w", err)
	}
	for _, name := range allDatabaseNames {
		if equalIdentifier(name, database, caseSensitive) {
			db, err = catalog.GetDatabase(name)
			if err != nil {
				return TableColumns{}, fmt.Errorf("failed to get database metadata for database %q: %w", name, err)
			}
			break
		}
	}
	if db == nil {
		return TableColumns{}, &analysis.ResourceNotFoundError{Database: &database}
	}

	if !db.HasSchema() {
		return TableColumns{}, errors.New("failed to get schema metadata")
	}

	tableSchema := db.GetTable(table)
	if tableSchema == nil {
		return TableColumns{}, fmt.Errorf("failed to get table metadata for table %q", table)
	}

	var columns TableColumns
	for _, column := range tableSchema.GetColumns() {
		if column.GetGeneration() != nil {
			columns.Generated = append(columns.Generated, column.GetName())
		} else {
			columns.Normal = append(columns.Normal, column.GetName())
		}
	}
	columns.RowKeyColumns = rowKey(tableSchema)
	columns.RowKey = columns.RowKeyColumns != nil
	return columns, nil
}

// rowKey returns the parts of a primary key, or of a unique key whose parts
// are all non-nullable columns, which tells table's rows apart, or nil. NULLs
// never collide, and an expression part may be NULL.
func rowKey(table *metadata.TableMetadata) []string {
	nullable := make(map[string]bool)
	for _, column := range table.GetColumns() {
		nullable[strings.ToLower(column.GetName())] = column.GetNullable()
	}
	for _, index := range table.GetIndexes() {
		if index.GetPrimary() {
			return index.GetExpressions()
		}
		if !index.GetUnique() || len(index.GetExpressions()) == 0 {
			continue
		}
		key := true
		for _, part := range index.GetExpressions() {
			if isNullable, ok := nullable[strings.ToLower(part)]; !ok || isNullable {
				key = false
				break
			}
		}
		if key {
			return index.GetExpressions()
		}
	}
	return nil
}

// truncateString returns str cut to limit runes, and whether it was cut.
func truncateString(str string, limit int) (string, bool) {
	chars := 0
	for i := range str {
		if chars >= limit {
			return str[:i], true
		}
		chars++
	}
	return str, false
}
