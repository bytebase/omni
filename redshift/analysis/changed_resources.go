package analysis

import (
	"sort"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift"
	"github.com/bytebase/omni/redshift/ast"
)

// ChangedResource is a resource a script writes.
type ChangedResource = analysis.ChangedResource

// StatementChanges is what a script changes.
type StatementChanges = analysis.StatementChanges

// ExtractChangedResources returns the resources a script writes and its DML
// counts. database and schema are the session's current database and schema;
// an empty schema means "public".
func ExtractChangedResources(statement, database, schema string) (*StatementChanges, error) {
	if schema == "" {
		schema = "public"
	}
	stmts, err := redshift.Parse(statement)
	if err != nil {
		return nil, err
	}
	rawSummary := redshift.ExtractChangedResourcesFromStatements(stmts, database, schema)
	ddlAffected := ddlAffectedTables(stmts, database, schema)

	changes := &StatementChanges{}
	for _, table := range rawSummary.Tables {
		changes.Resources = append(changes.Resources, ChangedResource{
			Database:    table.Database,
			Schema:      table.Schema,
			Table:       table.Name,
			AffectsData: ddlAffected[tableKey{database: table.Database, schema: table.Schema, name: table.Name}],
		})
	}

	segments := redshift.Split(statement)
	// paths tracks the search path set after the starting one, which the EXPLAIN connection
	// does not have.
	var paths redshift.SearchPathTracker
	sampleDML := func(stmt redshift.Statement) {
		changes.DMLCount++
		text := strings.TrimSpace(sampleText(segments, stmt))
		if replay := paths.Current(); len(replay) > 0 {
			text = analysis.WithSearchPath(text, replay)
		}
		changes.DMLStatements = append(changes.DMLStatements, text)
	}
	addTable := func(rv *ast.RangeVar, affectedTable bool) {
		tableDatabase, tableSchema := rv.Catalogname, rv.Schemaname
		if tableDatabase == "" {
			tableDatabase = database
		}
		if tableSchema == "" {
			tableSchema = schema
			// Like redshift.ExtractChangedResources, unqualified names resolve to the first schema.
			if current := paths.Current(); len(current) > 0 {
				tableSchema = current[0]
			}
		}
		changes.Resources = append(changes.Resources, ChangedResource{
			Database:    tableDatabase,
			Schema:      tableSchema,
			Table:       rv.Relname,
			AffectsData: affectedTable,
		})
	}
	for _, stmt := range stmts {
		switch n := stmt.AST.(type) {
		case *ast.InsertStmt:
			if rows, ok := insertValuesRowCount(n); ok {
				changes.InsertCount += rows
			} else {
				sampleDML(stmt)
			}
		case *ast.UpdateStmt, *ast.DeleteStmt:
			sampleDML(stmt)
		case *ast.MergeStmt:
			// Redshift documents EXPLAIN only for SELECT, CREATE TABLE AS, INSERT, UPDATE, and DELETE.
			changes.DMLCount++
			// omni records no MERGE target.
			if n.Relation != nil {
				addTable(n.Relation, false)
			}
		case *ast.TruncateStmt:
			if n.Relations == nil {
				continue
			}
			for _, item := range n.Relations.Items {
				if rv, ok := item.(*ast.RangeVar); ok {
					addTable(rv, true)
				}
			}
		default:
		}
		paths.Apply(stmt.AST)
	}
	return changes, nil
}

type tableKey struct {
	database string
	schema   string
	name     string
}

// ddlAffectedTables returns the tables whose existing rows the script's DDL affects.
// redshift's walk also flags DML targets and merges flags across statements, so it
// reads the script's DDL statements only.
func ddlAffectedTables(stmts []redshift.Statement, database, schema string) map[tableKey]bool {
	var ddlStatements []redshift.Statement
	for _, stmt := range stmts {
		switch stmt.AST.(type) {
		case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.MergeStmt:
		default:
			ddlStatements = append(ddlStatements, stmt)
		}
	}
	summary := redshift.ExtractChangedResourcesFromStatements(ddlStatements, database, schema)
	affected := make(map[tableKey]bool)
	for _, table := range summary.Tables {
		if table.Affected {
			affected[tableKey{database: table.Database, schema: table.Schema, name: table.Name}] = true
		}
	}
	return affected
}

// sampleText returns the script's text of one statement, from its first token
// through its terminating semicolon. The parser's own Text ends at the
// statement's last token, so a comment before that semicolon would move into
// the next statement's text; a sample taken from the splitter keeps it, and
// stays one statement EXPLAIN can run.
func sampleText(segments []redshift.Segment, stmt redshift.Statement) string {
	start := ast.NodeLoc(stmt.AST).Start
	if start < 0 {
		return stmt.Text
	}
	// The segments are ordered by offset, so a script of many DML statements
	// costs one binary search each rather than a scan from the beginning.
	i := sort.Search(len(segments), func(i int) bool { return segments[i].ByteEnd > start })
	if i < len(segments) && segments[i].ByteStart <= start {
		segment := segments[i]
		if offset := start - segment.ByteStart; offset <= len(segment.Text) {
			return segment.Text[offset:]
		}
	}
	return stmt.Text
}

// insertValuesRowCount returns how many rows INSERT ... VALUES or INSERT ... DEFAULT
// VALUES adds, and false for an INSERT whose rows come from a query.
func insertValuesRowCount(n *ast.InsertStmt) (int, bool) {
	if n.SelectStmt == nil {
		return 1, true
	}
	if s, ok := n.SelectStmt.(*ast.SelectStmt); ok && s.ValuesLists != nil {
		return len(s.ValuesLists.Items), true
	}
	return 0, false
}

// scriptSearchPath is the search path a script's next statement resolves under.
type scriptSearchPath struct {
	initial []string
	changes redshift.SearchPathTracker
}

// callsSearchPathSetConfig reports whether node calls set_config on the
// search path, or on a setting it does not name as a literal. The change
// lasts past the statement, which the search path tracker cannot follow
// through an expression.
func callsSearchPathSetConfig(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.FuncCall)
		if !ok || call.Funcname == nil || len(call.Funcname.Items) == 0 {
			return true
		}
		name, ok := call.Funcname.Items[len(call.Funcname.Items)-1].(*ast.String)
		if !ok || !strings.EqualFold(name.Str, "set_config") {
			return true
		}
		found = true
		if call.Args != nil && len(call.Args.Items) > 0 {
			if c, ok := call.Args.Items[0].(*ast.A_Const); ok {
				if setting, ok := c.Val.(*ast.String); ok {
					found = strings.EqualFold(strings.TrimSpace(setting.Str), "search_path")
				}
			}
		}
		return !found
	})
	return found
}

// current returns the search path the next statement resolves under.
func (p *scriptSearchPath) current() []string {
	if current := p.changes.Current(); len(current) > 0 {
		return current
	}
	return p.initial
}

// searchPathPrefix starts the statement analysis.WithSearchPath puts before a DML statement.
const searchPathPrefix = "SET LOCAL search_path TO "

// SplitSearchPath returns the SET LOCAL search_path statement that analysis.WithSearchPath
// put before statement, or "" when there is none, and the statement after it.
func SplitSearchPath(statement string) (string, string) {
	if !strings.HasPrefix(statement, searchPathPrefix) {
		return "", statement
	}
	// The splitter finds the boundary outside a quoted identifier, which may
	// itself hold a semicolon.
	segments := redshift.Split(statement)
	if len(segments) < 2 {
		return "", statement
	}
	setup := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(segments[0].Text), ";"))
	// The newline the prefix wrote after the semicolon separates the two.
	return setup, strings.TrimLeft(statement[segments[0].ByteEnd:], " \t\r\n")
}
