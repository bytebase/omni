package analysis

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/parser"
	"github.com/bytebase/omni/metadata"
)

const maxTableNameLength = 64

// DMLType is the change a backed-up statement makes to its table.
type DMLType int

const (
	DMLTypeUnknown DMLType = iota
	DMLTypeUpdate
	dmlTypeInsert
	dmlTypeDelete
)

// TableReference is a table a statement names. Database is the statement's
// default database when the reference is unqualified.
type TableReference struct {
	Database      string
	Table         string
	Alias         string
	StatementType DMLType
	// qualified is true when the reference names its database. Only an
	// unqualified reference can name a CTE.
	qualified bool
}

// isCTE reports whether ref names one of the statement's CTEs rather than a
// table.
func (ref *TableReference) isCTE(cteNames map[string]bool) bool {
	return !ref.qualified && cteNames[ref.Table]
}

// dmlTarget is a table an UPDATE or DELETE changes, with the statement that
// changes it.
type dmlTarget struct {
	// Offset is the index of the statement's split segment.
	Offset    int
	Statement string
	Node      ast.Node
	Table     *TableReference
	// FullSQL is the text Node's locations are relative to.
	FullSQL string
	// ByteStart and ByteEnd are the statement's split segment in the script.
	ByteStart int
	ByteEnd   int
}

// BackupOptions configures TransformDMLToSelect.
type BackupOptions struct {
	// DefaultDatabase is the database of unqualified tables.
	DefaultDatabase string
	// BackupDatabase is where the backup tables are created.
	BackupDatabase string
	// TablePrefix starts each backup table's name.
	TablePrefix string
	// CaseSensitive makes database and table lookups case-sensitive.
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

// BackupStatement backs up the rows one table loses or changes.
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

// TransformDMLToSelect returns, for each table the UPDATE and DELETE
// statements of a script change, a statement that copies the rows they touch
// into a backup table, ordered by position and then table name.
func TransformDMLToSelect(statement string, opts BackupOptions) ([]BackupStatement, error) {
	targets, err := prepareTransformation(opts.DefaultDatabase, statement, opts.Catalog, opts.CaseSensitive)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare transformation: %w", err)
	}

	result, err := generateSQL(targets, opts)
	if err != nil {
		return nil, err
	}
	// A clause in an executable comment ends before the comment does, so a
	// copied slice can open a comment it does not close.
	for _, backup := range result {
		if unclosedComment(backup.Statement) {
			return nil, fmt.Errorf("prior backup cannot back up %s: its statement has clauses in an executable comment", backup.SourceTable)
		}
	}
	return result, nil
}

func prepareTransformation(databaseName, statement string, catalog Catalog, caseSensitive bool) ([]dmlTarget, error) {
	var result []dmlTarget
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
			tables, err := ExtractTables(databaseName, node, text, i, catalog)
			if err != nil {
				return nil, fmt.Errorf("failed to extract tables: %w", err)
			}
			// REPLACE and INSERT ... ON DUPLICATE KEY UPDATE overwrite rows no
			// backup holds.
			if insert, ok := node.(*ast.InsertStmt); ok && (insert.IsReplace || len(insert.OnDuplicateKey) > 0) {
				return nil, errors.New("prior backup does not support REPLACE or INSERT ... ON DUPLICATE KEY UPDATE statements")
			}
			// ANALYZE runs the statement it carries, which no backup covers.
			if explain, ok := node.(*ast.ExplainStmt); ok && explain.Analyze {
				switch n := explain.Stmt.(type) {
				case *ast.UpdateStmt, *ast.DeleteStmt:
					return nil, errors.New("prior backup does not support ANALYZE of an UPDATE or DELETE statement")
				case *ast.InsertStmt:
					if n.IsReplace || len(n.OnDuplicateKey) > 0 {
						return nil, errors.New("prior backup does not support ANALYZE of a REPLACE or INSERT ... ON DUPLICATE KEY UPDATE statement")
					}
				default:
				}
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
				if name := repeatedTableName(node, text); name != "" {
					return nil, fmt.Errorf("prior backup cannot tell apart the tables named %s without aliases", name)
				}
				if name := volatileFunction(node, text); name != "" {
					return nil, fmt.Errorf("prior backup cannot back up a statement whose rows depend on %s, whose value can differ when the backup runs", name)
				}
				if err := checkPeriods(node); err != nil {
					return nil, err
				}
				// The first table changed is named; reads, a set, are sorted
				// so a case variant is named the same on every run.
				reads := slices.SortedFunc(maps.Keys(statementReads(databaseName, node, text, tables)), func(a, b analysis.ColumnResource) int {
					return strings.Compare(a.String(), b.String())
				})
				for _, changed := range written {
					for _, read := range reads {
						if equalIdentifier(read.Database, changed.Database, caseSensitive) && equalIdentifier(read.Table, changed.Table, caseSensitive) {
							return nil, fmt.Errorf("prior backup cannot handle a statement that reads %s.%s after an earlier statement changes it", read.Database, read.Table)
						}
					}
				}
			}
			written = append(written, statementWrites(databaseName, node, tables)...)
			assignVariables(node, text, assigned)
			if use, ok := node.(*ast.UseStmt); ok {
				used = use.Database
				if equalIdentifier(used, databaseName, caseSensitive) {
					used = ""
				}
			}
			for _, table := range tables {
				table.ByteStart = segment.ByteStart
				table.ByteEnd = segment.ByteEnd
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

// checkPeriods refuses the MariaDB forms whose rows the backup does not read
// as written: FOR PORTION OF can split a row in two or three, and DELETE
// HISTORY removes history rows.
func checkPeriods(node ast.Node) error {
	switch n := node.(type) {
	case *ast.UpdateStmt:
		if n.ForPortionOf != nil {
			return errors.New("prior backup cannot back up an UPDATE ... FOR PORTION OF, which can split rows")
		}
	case *ast.DeleteStmt:
		if n.ForPortionOf != nil {
			return errors.New("prior backup cannot back up a DELETE ... FOR PORTION OF, which can split rows")
		}
		if n.History {
			return errors.New("prior backup cannot back up DELETE HISTORY, which removes history rows")
		}
	}
	return nil
}

// repeatedTableName returns a name two of a statement's table references are
// known by, which the backup cannot tell apart, or "" if there is none. A
// reference to a CTE does not count.
func repeatedTableName(node ast.Node, fullSQL string) string {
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
				} else if ref.Schema == "" && cteNames[ref.Name] {
					return false
				}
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

// volatileFunction returns a function of volatileFunctions, UNIX_TIMESTAMP of
// the clock, or a NEXT or PREVIOUS VALUE FOR, that the rows a statement
// changes depend on, or "" if there is none.
func volatileFunction(node ast.Node, fullSQL string) string {
	var found string
	for _, n := range rowSelection(node, fullSQL) {
		ast.Inspect(n, func(n ast.Node) bool {
			if call, ok := n.(*ast.FuncCallExpr); ok && found == "" && (slices.Contains(volatileFunctions, call.Name) || call.Name == "UNIX_TIMESTAMP" && len(call.Args) == 0) {
				found = call.Name + "()"
			}
			switch n.(type) {
			case *ast.NextValueForExpr:
				found = "NEXT VALUE FOR"
			case *ast.PreviousValueForExpr:
				found = "PREVIOUS VALUE FOR"
			}
			return found == ""
		})
	}
	return found
}

// statementReads returns the tables an UPDATE or DELETE reads other than
// through its targets: subqueries, CTEs, the other tables it joins, and every
// target when it changes more than one table.
func statementReads(databaseName string, node ast.Node, fullSQL string, targets []dmlTarget) analysis.ColumnSet {
	result := make(analysis.ColumnSet)
	scope := &accessScope{defaultDatabase: databaseName}
	// A target reads only its own rows, unless the statement changes another
	// table too, whose rows pick its rows.
	target := make(map[string]bool)
	for _, t := range targets {
		if t.Table.Database != targets[0].Table.Database || t.Table.Table != targets[0].Table.Table {
			clear(target)
			break
		}
		key := t.Table.Table
		if t.Table.Alias != "" {
			key = t.Table.Alias
		}
		target[key] = true
	}
	var loc ast.Loc
	var tables []ast.TableExpr
	switch n := node.(type) {
	case *ast.UpdateStmt:
		loc, tables = n.Loc, n.Tables
		for _, assign := range n.SetList {
			collectAccessTablesFromExpr(result, assign.Value, scope)
		}
		collectAccessTablesFromExpr(result, n.Where, scope)
		collectAccessTablesFromOrderBy(result, n.OrderBy, scope)
	case *ast.DeleteStmt:
		loc, tables = n.Loc, n.Tables
		if len(n.Using) > 0 {
			tables = n.Using
		}
		collectAccessTablesFromExpr(result, n.Where, scope)
		collectAccessTablesFromOrderBy(result, n.OrderBy, scope)
	default:
		return result
	}
	cteNames := make(map[string]bool)
	for _, cte := range parseCTEs(withClause(fullSQL, loc)) {
		cteNames[cte.Name] = true
		collectAccessTablesFromNode(result, cte.Select, scope)
	}
	var walk func(expr ast.TableExpr)
	walk = func(expr ast.TableExpr) {
		switch e := expr.(type) {
		case *ast.TableRef:
			key := e.Name
			if e.Alias != "" {
				key = e.Alias
			}
			if target[key] || (e.Schema == "" && cteNames[e.Name]) {
				return
			}
			collectAccessTablesFromTableRef(result, e, scope)
		case *ast.JoinClause:
			walk(e.Left)
			walk(e.Right)
			if on, ok := e.Condition.(*ast.OnCondition); ok {
				collectAccessTablesFromExpr(result, on.Expr, scope)
			}
		default:
			collectAccessTablesFromTableExpr(result, expr, scope)
		}
	}
	for _, table := range tables {
		walk(table)
	}
	return result
}

// statementWrites returns the tables a statement changes: an UPDATE's or
// DELETE's targets, or an INSERT's or REPLACE's table.
func statementWrites(databaseName string, node ast.Node, targets []dmlTarget) []analysis.ColumnResource {
	var result []analysis.ColumnResource
	for _, t := range targets {
		result = append(result, analysis.ColumnResource{Database: t.Table.Database, Table: t.Table.Table})
	}
	// ANALYZE runs the INSERT it carries.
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

// ExtractTables returns the tables a DELETE or UPDATE changes. catalog's
// metadata, where it has the database of each table the statement names,
// finds the table an unqualified SET column belongs to.
func ExtractTables(databaseName string, node ast.Node, fullSQL string, offset int, catalog Catalog) ([]dmlTarget, error) {
	switch n := node.(type) {
	case *ast.DeleteStmt:
		return extractTablesFromDelete(databaseName, n, fullSQL, offset)
	case *ast.UpdateStmt:
		return extractTablesFromUpdate(databaseName, n, fullSQL, offset, catalog)
	default:
		return nil, nil
	}
}

func extractTablesFromDelete(databaseName string, n *ast.DeleteStmt, fullSQL string, offset int) ([]dmlTarget, error) {
	cteNames := collectCTENames(fullSQL, n.Loc)
	stmtText := extractStatementText(fullSQL, n.Loc)

	singleTables, keys := collectSingleTables(databaseName, n.Tables)

	if len(n.Using) == 0 {
		// Single-table DELETE: DELETE FROM t WHERE ...
		if len(singleTables) == 0 {
			return nil, nil
		}
		for _, ref := range singleTables {
			ref.StatementType = dmlTypeDelete
		}
		first := singleTables[keys[0]]
		return []dmlTarget{{
			Offset:    offset,
			Statement: stmtText,
			Node:      n,
			Table:     first,
			FullSQL:   fullSQL,
		}}, nil
	}

	// Multi-table DELETE: DELETE t1, t2 FROM t1 JOIN t2 ... WHERE ...
	// Tables = targets to delete from, Using = referenced table list.
	refTables, _ := collectSingleTables(databaseName, n.Using)

	var result []dmlTarget
	for _, key := range keys {
		target := singleTables[key]
		name := target.Table
		if target.Alias != "" {
			name = target.Alias
		}
		ref, ok := refTables[name]
		if !ok {
			if cteNames[name] {
				continue
			}
			return nil, fmt.Errorf("cannot extract reference table: no matched table %q in referenced table list", name)
		}
		// A table whose alias is a CTE's name is still a target; only a
		// reference to the CTE itself is not.
		if ref.isCTE(cteNames) {
			continue
		}
		ref.StatementType = dmlTypeDelete
		result = append(result, dmlTarget{
			Offset:    offset,
			Statement: stmtText,
			Node:      n,
			Table:     ref,
			FullSQL:   fullSQL,
		})
	}
	return result, nil
}

func extractTablesFromUpdate(databaseName string, n *ast.UpdateStmt, fullSQL string, offset int, catalog Catalog) ([]dmlTarget, error) {
	cteNames := collectCTENames(fullSQL, n.Loc)
	stmtText := extractStatementText(fullSQL, n.Loc)
	singleTables, keys := collectSingleTables(databaseName, n.Tables)

	// Determine which tables are updated via SET clause column prefixes.
	updatedTables := make(map[string]bool)
	var unqualifiedColumns []string
	for _, assign := range n.SetList {
		if assign.Column != nil {
			table := assign.Column.Table
			ref, ok := singleTables[table]
			if !ok && table != "" && !cteNames[table] {
				return nil, fmt.Errorf("cannot extract reference table: no matched updated table %q in referenced table list", table)
			}
			if (ok && !ref.isCTE(cteNames)) || (!ok && !cteNames[table]) {
				updatedTables[table] = true
				if table == "" {
					unqualifiedColumns = append(unqualifiedColumns, assign.Column.Column)
				}
			}
		}
	}

	// Resolve unqualified columns using metadata.
	if updatedTables[""] {
		delete(updatedTables, "")
		resolved := resolveUnqualifiedColumns(unqualifiedColumns, singleTables, catalog)
		for t := range resolved {
			updatedTables[t] = true
		}
	}

	// Single-table UPDATE (only one table, no explicit qualification needed).
	if len(updatedTables) == 0 && len(singleTables) == 1 {
		for _, ref := range singleTables {
			ref.StatementType = DMLTypeUpdate
			return []dmlTarget{{
				Offset:    offset,
				Statement: stmtText,
				Node:      n,
				Table:     ref,
				FullSQL:   fullSQL,
			}}, nil
		}
	}

	var result []dmlTarget
	for _, table := range keys {
		if !updatedTables[table] {
			continue
		}
		ref := singleTables[table]
		ref.StatementType = DMLTypeUpdate
		result = append(result, dmlTarget{
			Offset:    offset,
			Statement: stmtText,
			Node:      n,
			Table:     ref,
			FullSQL:   fullSQL,
		})
	}
	return result, nil
}

// collectSingleTables walks TableExpr slices and collects TableRef entries keyed
// by alias or name, and the keys in the order the statement first names them.
func collectSingleTables(databaseName string, exprs []ast.TableExpr) (map[string]*TableReference, []string) {
	result := make(map[string]*TableReference)
	var keys []string
	for _, expr := range exprs {
		keys = collectSingleTablesFromExpr(databaseName, expr, result, keys)
	}
	return result, keys
}

func collectSingleTablesFromExpr(databaseName string, expr ast.TableExpr, out map[string]*TableReference, keys []string) []string {
	switch e := expr.(type) {
	case *ast.TableRef:
		db := e.Schema
		if db == "" {
			db = databaseName
		}
		ref := &TableReference{
			Database:  db,
			Table:     e.Name,
			Alias:     e.Alias,
			qualified: e.Schema != "",
		}
		key := e.Name
		if e.Alias != "" {
			key = e.Alias
		}
		if _, ok := out[key]; !ok {
			keys = append(keys, key)
		}
		out[key] = ref
	case *ast.JoinClause:
		if e.Left != nil {
			keys = collectSingleTablesFromExpr(databaseName, e.Left, out, keys)
		}
		if e.Right != nil {
			keys = collectSingleTablesFromExpr(databaseName, e.Right, out, keys)
		}
	default:
	}
	return keys
}

// collectCTENames returns the names of the CTEs the statement at stmtLoc opens with.
func collectCTENames(fullSQL string, stmtLoc ast.Loc) map[string]bool {
	result := make(map[string]bool)
	for _, cte := range parseCTEs(withClause(fullSQL, stmtLoc)) {
		result[cte.Name] = true
	}
	return result
}

// extractCTE returns the WITH clause the statement at stmtLoc opens with, or ""
// when it has none or the clause does not parse.
func extractCTE(fullSQL string, stmtLoc ast.Loc) string {
	clause := withClause(fullSQL, stmtLoc)
	if len(parseCTEs(clause)) == 0 {
		return ""
	}
	return clause
}

// withClause returns the WITH clause that opens the UPDATE or DELETE at loc, or "".
func withClause(sql string, loc ast.Loc) string {
	start := dmlKeywordStart(sql, loc)
	if start <= loc.Start {
		return ""
	}
	return strings.TrimSpace(sql[loc.Start:start])
}

// parseCTEs returns the CTEs of a WITH clause, or nil when it does not parse.
func parseCTEs(clause string) []*ast.CommonTableExpr {
	if clause == "" {
		return nil
	}
	// Wrap the clause with a dummy SELECT to make it parseable.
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
	end := loc.End
	if end <= 0 || end > len(fullSQL) {
		end = len(fullSQL)
	}
	start := 0
	if loc.Start > 0 {
		start = loc.Start
	}
	return strings.TrimSpace(fullSQL[start:end])
}

// writeSuffixSelectClause writes the FROM ... WHERE ... suffix of a DML
// statement, with filter, if any, added to its WHERE.
func writeSuffixSelectClause(buf *strings.Builder, node ast.Node, fullSQL string, filter string) error {
	switch n := node.(type) {
	case *ast.UpdateStmt:
		writeUpdateSuffix(buf, n, fullSQL, filter)
	case *ast.DeleteStmt:
		return writeDeleteSuffix(buf, n, fullSQL, filter)
	}
	return nil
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
	loc, _ := nodeLoc(where)
	return sql[start:loc.Start] + "(" + sql[loc.Start:loc.End] + ") AND " + filter + sql[loc.End:end]
}

func writeUpdateSuffix(buf *strings.Builder, n *ast.UpdateStmt, sql string, filter string) {
	// For UPDATE: write "table_refs WHERE ... ORDER BY ... LIMIT ..."
	// Use the last table's Loc.End as the boundary — everything from first table
	// to last table's end is the table reference list.
	if len(n.Tables) > 0 {
		start := nodeLocStart(n.Tables[0])
		end := nodeLocEnd(n.Tables[len(n.Tables)-1])
		if start >= 0 && end > start && end <= len(sql) {
			// A table location leaves out the parentheses that group it, so
			// the slice can hold only one of a pair.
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
		suffix := strings.TrimSpace(withFilter(sql, afterSet, stmtEnd, n.Where, filter))
		if suffix != "" {
			fmt.Fprintf(buf, " %s", suffix)
		}
	}
}

func writeDeleteSuffix(buf *strings.Builder, n *ast.DeleteStmt, sql string, filter string) error {
	// For single-table DELETE: everything from the table ref to statement end.
	// For multi-table DELETE: everything from the USING/reference table list to end.
	end, err := endBeforeReturning(n.Returning, sql, n.Loc.End)
	if err != nil {
		return err
	}
	var start int
	switch {
	case len(n.Using) > 0:
		start = nodeLocStart(n.Using[0])
	case len(n.Tables) > 0:
		start = nodeLocStart(n.Tables[0])
	default:
		return nil
	}
	if start < 0 || end <= start {
		return nil
	}
	buf.WriteString(balancedTableRefs(withFilter(sql, start, end, n.Where, filter)))
	return nil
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

// unclosedComment reports whether s opens a /* */ comment it does not close.
func unclosedComment(s string) bool {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\'' || c == '"' || c == '`':
			i = skipQuoted(s, i)
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			end := skipBlockComment(s, i)
			if end < i+3 || s[end-1] != '*' || s[end] != '/' {
				return true
			}
			i = end
		case c == '-' && i+1 < len(s) && s[i+1] == '-' && (i+2 >= len(s) || isASCIISpace(s[i+2])):
			i = skipLineComment(s, i)
		case c == '#':
			i = skipLineComment(s, i)
		default:
		}
	}
	return false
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
	}
	return -1
}

func nodeLocEnd(expr ast.TableExpr) int {
	switch e := expr.(type) {
	case *ast.TableRef:
		return e.Loc.End
	case *ast.JoinClause:
		return e.Loc.End
	}
	return -1
}

// resolveUnqualifiedColumns resolves unqualified column names to owning tables
// using each table's own database's metadata. Without the metadata of every
// table's database, every table may own the columns.
func resolveUnqualifiedColumns(columns []string, singleTables map[string]*TableReference, catalog Catalog) map[string]bool {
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

// hasColumn reports whether table has the column. MariaDB column names are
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

func generateSQL(targets []dmlTarget, opts BackupOptions) ([]BackupStatement, error) {
	// Tables are visited in the order the script first changes them, so an
	// error names the same table on every run.
	groupByTable := make(map[string][]dmlTarget)
	var tableKeys []string
	for _, item := range targets {
		key := fmt.Sprintf("%s.%s", item.Table.Database, item.Table.Table)
		if _, ok := groupByTable[key]; !ok {
			tableKeys = append(tableKeys, key)
		}
		groupByTable[key] = append(groupByTable[key], item)
	}

	for _, key := range tableKeys {
		list := groupByTable[key]
		stmtType := DMLTypeUnknown
		for _, item := range list {
			if stmtType == DMLTypeUnknown {
				stmtType = item.Table.StatementType
			}
			if stmtType != item.Table.StatementType {
				return nil, fmt.Errorf("prior backup cannot handle mixed DML statements on the same table %s", key)
			}
		}
		// The backup reads every statement's rows before any runs, so a later
		// statement's LIMIT may pick rows the backup never read.
		for i, item := range list {
			if i > 0 && hasLimit(item.Node) {
				return nil, fmt.Errorf("prior backup cannot handle a statement with LIMIT after another statement on the same table %s", key)
			}
		}
	}

	type keyed struct {
		key       string
		statement BackupStatement
	}
	var backups []keyed
	for _, key := range tableKeys {
		backupStatement, err := generateSQLForTable(groupByTable[key], opts)
		if err != nil {
			return nil, fmt.Errorf("failed to generate SQL for table %s: %w", key, err)
		}
		backups = append(backups, keyed{key: key, statement: *backupStatement})
	}

	slices.SortFunc(backups, func(a, b keyed) int {
		i, j := a.statement, b.statement
		if i.ByteStart != j.ByteStart {
			if i.ByteStart < j.ByteStart {
				return -1
			}
			return 1
		}
		if i.SourceTable < j.SourceTable {
			return -1
		}
		if i.SourceTable > j.SourceTable {
			return 1
		}
		return 0
	})

	// Truncation can give two tables' backups one name.
	var result []BackupStatement
	for i, backup := range backups {
		for _, earlier := range backups[:i] {
			if equalIdentifier(backup.statement.BackupTable, earlier.statement.BackupTable, opts.CaseSensitive) {
				first, second := min(earlier.key, backup.key), max(earlier.key, backup.key)
				return nil, fmt.Errorf("prior backup cannot name the backups of %s and %s apart: both are %s", first, second, backup.statement.BackupTable)
			}
		}
		result = append(result, backup.statement)
	}

	return result, nil
}

func generateSQLForTable(targets []dmlTarget, opts BackupOptions) (*BackupStatement, error) {
	table := targets[0].Table

	columns, err := opts.classifyColumns(table.Database, table.Table)
	if err != nil {
		return nil, fmt.Errorf("failed to classify columns: %w", err)
	}
	// Without a row key, a row a join repeats or two statements both read
	// cannot be told from rows that are equal.
	if !columns.RowKey {
		if len(targets) > 1 {
			return nil, errors.New("prior backup cannot combine several statements on a table without a primary key or a unique key of non-null columns")
		}
		if joins(targets[0].Node) {
			return nil, errors.New("prior backup cannot back up a table without a primary key or a unique key of non-null columns from a statement that joins other tables")
		}
	}
	if err := checkForeignKeys(opts, table, targets); err != nil {
		return nil, err
	}
	if err := checkTriggers(opts, table); err != nil {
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
	for i, item := range targets {
		if i != 0 {
			buf.WriteString("\n  UNION DISTINCT\n")
		}
		tableNameOrAlias := item.Table.Table
		if len(item.Table.Alias) > 0 {
			tableNameOrAlias = item.Table.Alias
		}
		// Each arm keeps its own ORDER BY and LIMIT only inside parentheses.
		buf.WriteString("  ")
		if len(targets) > 1 {
			buf.WriteByte('(')
		}

		stmtLoc := nodeStmtLoc(item.Node)
		cteString := extractCTE(item.FullSQL, stmtLoc)
		if len(cteString) > 0 {
			fmt.Fprintf(&buf, "%s ", cteString)
		}

		buf.WriteString("SELECT ")
		// A join repeats a row once per match; the row key makes the copies
		// equal, so DISTINCT keeps one.
		if joins(item.Node) {
			buf.WriteString("DISTINCT ")
		}
		if len(columns.Normal) == 0 {
			fmt.Fprintf(&buf, "%s.*", quoteIdentifier(tableNameOrAlias))
		} else {
			buf.WriteString(quoteColumnList(columns.Normal, quoteIdentifier(tableNameOrAlias)+".", ","))
		}
		buf.WriteString(" FROM ")
		filter, err := outerJoinFilter(item, tableNameOrAlias, columns)
		if err != nil {
			return nil, err
		}
		if err := writeSuffixSelectClause(&buf, item.Node, item.FullSQL, filter); err != nil {
			return nil, fmt.Errorf("failed to extract suffix select statement: %w", err)
		}
		if len(targets) > 1 {
			buf.WriteByte(')')
		}
	}

	buf.WriteByte(';')

	return &BackupStatement{
		Statement:   buf.String(),
		SourceTable: table.Table,
		BackupTable: targetTable,
		ByteStart:   targets[0].ByteStart,
		ByteEnd:     targets[len(targets)-1].ByteEnd,
	}, nil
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

// outerJoinFilter returns the condition that drops the rows an outer join
// makes up for item's target, which hold NULL in every column, or "" when the
// target is on no outer join's nullable side.
func outerJoinFilter(item dmlTarget, tableNameOrAlias string, columns TableColumns) (string, error) {
	var tables []ast.TableExpr
	var where ast.ExprNode
	switch n := item.Node.(type) {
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
		if _, ok := nodeLoc(where); !ok {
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
			if key == name {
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
func checkForeignKeys(opts BackupOptions, table *TableReference, targets []dmlTarget) error {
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
	// setColumns holds the columns the UPDATEs set, and those the server
	// sets ON UPDATE.
	setColumns := make(map[string]bool)
	for _, item := range targets {
		if update, ok := item.Node.(*ast.UpdateStmt); ok {
			for _, assign := range update.SetList {
				if assign.Column != nil {
					setColumns[strings.ToLower(assign.Column.Column)] = true
				}
			}
			tableMetadata := db.GetTable(table.Table)
			if tableMetadata == nil && !opts.CaseSensitive {
				tableMetadata = tableFoldingCase(db, table.Table)
			}
			for _, column := range tableMetadata.GetColumns() {
				if column.GetOnUpdate() != "" {
					setColumns[strings.ToLower(column.GetName())] = true
				}
			}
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
				action, event := fk.GetOnDelete(), "DELETE"
				if table.StatementType == DMLTypeUpdate {
					action, event = fk.GetOnUpdate(), "UPDATE"
					referenced := false
					for _, column := range fk.GetReferencedColumns() {
						referenced = referenced || setColumns[strings.ToLower(column)]
					}
					if !referenced {
						continue
					}
				}
				switch strings.ToUpper(action) {
				case "CASCADE", "SET NULL", "SET DEFAULT":
					childName := child.GetName()
					if i > 0 {
						childName = holder.Name() + "." + childName
					}
					return fmt.Errorf("prior backup cannot back up %s.%s: foreign key %s of %s is ON %s %s, and the rows it changes are not backed up", table.Database, table.Table, fk.GetName(), childName, event, strings.ToUpper(action))
				default:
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

// checkTriggers refuses a backup of a table with a trigger on the statement's
// event, whose changes the backup leaves out, or on an event its restore
// fires, which would change the rows the restore writes back.
func checkTriggers(opts BackupOptions, table *TableReference) error {
	if opts.Catalog.GetDatabase == nil {
		return nil
	}
	db, err := findDatabase(opts.Catalog, opts.CaseSensitive, table.Database)
	if err != nil {
		return fmt.Errorf("prior backup cannot read the triggers of %s.%s: %w", table.Database, table.Table, err)
	}
	if db == nil || !db.HasSchema() {
		return fmt.Errorf("prior backup cannot read the triggers of %s.%s: the database has no metadata", table.Database, table.Table)
	}
	event := "DELETE"
	if table.StatementType == DMLTypeUpdate {
		event = "UPDATE"
	}
	tableMetadata := db.GetTable(table.Table)
	if tableMetadata == nil && !opts.CaseSensitive {
		tableMetadata = tableFoldingCase(db, table.Table)
	}
	for _, trigger := range tableMetadata.GetTriggers() {
		if e := strings.ToUpper(trigger.GetEvent()); e == event || e == "INSERT" {
			return fmt.Errorf("prior backup cannot back up %s.%s: trigger %s runs on %s, and the backup and its restore do not account for it", table.Database, table.Table, trigger.GetName(), e)
		}
	}
	return nil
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

func nodeStmtLoc(node ast.Node) ast.Loc {
	switch n := node.(type) {
	case *ast.UpdateStmt:
		return n.Loc
	case *ast.DeleteStmt:
		return n.Loc
	}
	return ast.Loc{}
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

	var tableSchema *metadata.TableMetadata
	if !caseSensitive {
		for _, tableName := range db.ListTableNames() {
			if strings.EqualFold(tableName, table) {
				tableSchema = db.GetTable(tableName)
				break
			}
		}
	} else {
		tableSchema = db.GetTable(table)
	}
	if tableSchema == nil {
		return TableColumns{}, fmt.Errorf("table %s not found in schema", table)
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

func equalIdentifier(a, b string, caseSensitive bool) bool {
	if caseSensitive {
		return a == b
	}
	return strings.EqualFold(a, b)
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
