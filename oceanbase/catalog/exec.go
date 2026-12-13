package catalog

import (
	"errors"
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
	obparser "github.com/bytebase/omni/oceanbase/parser"
)

type ExecOptions struct {
	ContinueOnError bool
}

type ExecResult struct {
	Index   int
	SQL     string
	Line    int // 1-based start line in the original SQL
	Skipped bool
	Error   error
}

func (c *Catalog) Exec(sql string, opts *ExecOptions) ([]ExecResult, error) {
	list, err := obparser.ParseInSession(sql, c.sqlModes.clone())
	if err != nil {
		return nil, err
	}
	if list == nil || len(list.Items) == 0 {
		return nil, nil
	}

	lineIndex := buildLineIndex(sql)

	continueOnError := false
	if opts != nil {
		continueOnError = opts.ContinueOnError
	}

	results := make([]ExecResult, 0, len(list.Items))
	for i, item := range list.Items {
		locStart := stmtLocStart(item)
		result := ExecResult{
			Index: i,
			Line:  offsetToLine(lineIndex, locStart),
		}

		if isDML(item) {
			if err := validateExpressionSemantics(item); err != nil {
				result.Error = err
				results = append(results, result)
				if !continueOnError {
					break
				}
				continue
			}
			result.Skipped = true
			results = append(results, result)
			continue
		}

		// A `?` parameter marker binds a value only in a prepared statement, so
		// it is never valid in catalog DDL. The parser accepts it as a general
		// operand (a default, generated-column or CHECK expression, a view
		// body), so refuse it here before processUtility stores the expression.
		// Parse has already bounded the tree height, so the walk is safe.
		if containsParamMarker(item) {
			result.Error = &Error{
				Code:     1064,
				SQLState: "42000",
				Message:  "parameter marker (?) is not allowed in a DDL statement",
			}
			results = append(results, result)
			if !continueOnError {
				break
			}
			continue
		}

		execErr := c.processUtility(item, sql)
		result.Error = execErr
		results = append(results, result)

		if execErr != nil && !continueOnError {
			break
		}
	}
	return results, nil
}

func LoadSQL(sql string) (*Catalog, error) {
	c := New()
	results, err := c.Exec(sql, nil)
	if err != nil {
		return nil, err
	}
	for _, r := range results {
		if r.Error != nil {
			return c, r.Error
		}
	}
	return c, nil
}

// execSet handles SET statements that affect catalog behavior.
// Most SET variables are silently accepted (session-level settings like NAMES,
// CHARACTER SET, sql_mode). Variables that affect DDL behavior (foreign_key_checks)
// update the catalog state.
func (c *Catalog) execSet(stmt *nodes.SetStmt) error {
	for _, asgn := range stmt.Assignments {
		varName := normalizeSetVariableName(asgn.Column)
		switch varName {
		case "foreign_key_checks":
			if v, ok := parseSetBool(asgn.Value); ok {
				c.foreignKeyChecks = v
				c.session.ForeignKeyChecks = v
			}
		case "sql_generate_invisible_primary_key", "show_gipk_in_create_table_and_information_schema":
			// MySQL's generated invisible primary key. OceanBase has no such feature and
			// knows neither variable (TestOracle_OceanBaseRefusals).
			return &Error{Code: 1193, SQLState: "HY000", Message: fmt.Sprintf("Unknown system variable '%s'", varName)}
		case "explicit_defaults_for_timestamp":
			if isDefaultSetValue(asgn.Value) {
				c.session.ExplicitDefaultsForTimestamp = true
			} else if v, ok := parseSetBool(asgn.Value); ok {
				c.session.ExplicitDefaultsForTimestamp = v
			}
		case "sql_mode":
			c.session.SQLMode = nodeToSQLValue(asgn.Value)
			if c.session.SQLMode == "" && isDefaultSetValue(asgn.Value) {
				c.session.SQLMode = "DEFAULT"
			}
		case "names", "character set":
			charset := normalizeCharsetName(nodeToSQLValue(asgn.Value))
			if strings.EqualFold(charset, "DEFAULT") || charset == "" {
				charset = c.defaultCharset
			}
			c.charsetClient = charset
			c.session.CharsetClient = charset
			if coll, ok := defaultCollationForCharset[toLower(charset)]; ok {
				c.collationConn = coll
				c.session.CollationConnection = coll
			}
		case "collate":
			collation := nodeToSQLValue(asgn.Value)
			if collation != "" {
				c.collationConn = collation
				c.session.CollationConnection = collation
			}
		default:
			// Silently accept all other SET variables (sql_mode, etc.).
		}
	}
	return nil
}

func normalizeSetVariableName(col *nodes.ColumnRef) string {
	if col == nil {
		return ""
	}
	name := col.Column
	if col.Table != "" {
		name = col.Table + "." + name
	}
	name = strings.TrimPrefix(name, "@@")
	name = toLower(name)
	for _, prefix := range []string{"session.", "global.", "local.", "persist.", "persist_only."} {
		name = strings.TrimPrefix(name, prefix)
	}
	return name
}

func parseSetBool(expr nodes.ExprNode) (bool, bool) {
	switch toLower(nodeToSQLValue(expr)) {
	case "0", "off", "false":
		return false, true
	case "1", "on", "true":
		return true, true
	default:
		return false, false
	}
}

func isDefaultSetValue(expr nodes.ExprNode) bool {
	return strings.EqualFold(nodeToSQLValue(expr), "DEFAULT")
}

// nodeToSQLValue extracts a simple string value from an expression node.
func nodeToSQLValue(expr nodes.ExprNode) string {
	switch e := expr.(type) {
	case *nodes.StringLit:
		return e.Value
	case *nodes.IntLit:
		return fmt.Sprintf("%d", e.Value)
	case *nodes.FloatLit:
		return e.Value
	case *nodes.BoolLit:
		if e.Value {
			return "1"
		}
		return "0"
	case *nodes.ColumnRef:
		return e.Column
	case *nodes.DefaultExpr:
		return "DEFAULT"
	default:
		return ""
	}
}

func isDML(stmt nodes.Node) bool {
	switch stmt.(type) {
	case *nodes.SelectStmt, *nodes.InsertStmt, *nodes.UpdateStmt, *nodes.DeleteStmt:
		return true
	default:
		return false
	}
}

// errExternalTable is why the catalog refuses the external-table statements.
// Their definitions live in metadata.ExternalTableMetadata, which the catalog
// holds from a sync, not from DDL; applying one as a plain table would leave a
// table the server does not have, so it refuses the statement instead.
var errExternalTable = errors.New("the catalog does not model external tables, so it does not apply CREATE or ALTER EXTERNAL TABLE")

// processUtility applies one statement. source is the text it was parsed
// from, which its Loc offsets index into, or "" when there is none.
func (c *Catalog) processUtility(stmt nodes.Node, source string) error {
	if err := validateExpressionSemantics(stmt); err != nil {
		return err
	}
	switch s := stmt.(type) {
	case *nodes.CreateDatabaseStmt:
		return c.createDatabase(s)
	case *nodes.CreateTableStmt:
		if s.External {
			return errExternalTable
		}
		var prior *Database
		var priorKey string
		existed := false
		if s.Table != nil {
			if db, err := c.resolveDatabase(s.Table.Schema); err == nil {
				prior, priorKey = db, toLower(s.Table.Name)
				existed = db.Tables[priorKey] != nil
			}
		}
		if err := c.createTable(s); err != nil {
			return err
		}
		if prior != nil && !existed {
			// A table this statement created has no materialized view log. One
			// it found already there keeps whatever the catalog knew.
			prior.MaterializedViewLogsKnown[priorKey] = true
			delete(prior.MaterializedViewLogs, priorKey)
		}
		return nil
	case *nodes.CreateIndexStmt:
		return c.createIndex(s)
	case *nodes.CreateViewStmt:
		return c.createView(s, source, true, false)
	case *nodes.CreateMaterializedViewStmt:
		return c.createMaterializedView(s, source)
	case *nodes.AlterViewStmt:
		return c.alterView(s, source)
	case *nodes.AlterMaterializedViewStmt:
		return c.alterMaterializedView(s)
	case *nodes.CreateMaterializedViewLogStmt:
		return c.createMaterializedViewLog(s)
	case *nodes.AlterMaterializedViewLogStmt:
		return c.alterMaterializedViewLog(s)
	case *nodes.DropMaterializedViewLogStmt:
		return c.dropMaterializedViewLog(s)
	case *nodes.AlterTableStmt:
		if s.External {
			return errExternalTable
		}
		return c.alterTable(s)
	case *nodes.AlterDatabaseStmt:
		return c.alterDatabase(s)
	case *nodes.DropTableStmt:
		return c.dropTable(s)
	case *nodes.DropDatabaseStmt:
		return c.dropDatabase(s)
	case *nodes.DropIndexStmt:
		return c.dropIndex(s)
	case *nodes.DropViewStmt:
		return c.dropView(s)
	case *nodes.RenameTableStmt:
		return c.renameTable(s)
	case *nodes.TruncateStmt:
		return c.truncateTable(s)
	case *nodes.UseStmt:
		return c.useDatabase(s)
	case *nodes.FlashbackStmt:
		// Restoring an object out of the recycle bin needs the recycle bin's
		// state, which this catalog does not hold: reporting success would leave
		// the statements after it in a catalog without the restored table.
		return errNotSupported("flashback")
	case *nodes.CatalogStmt:
		// SET CATALOG switches the session to another catalog's database, which
		// this catalog does not model: reporting success would leave the
		// statements after it in the local catalog.
		if s.Action == "SET" {
			return errNotSupported("catalog")
		}
		return nil
	case *nodes.CreateFunctionStmt:
		return c.createRoutine(s, true)
	case *nodes.DropRoutineStmt:
		return c.dropRoutine(s)
	case *nodes.AlterRoutineStmt:
		return c.alterRoutine(s)
	case *nodes.CreateTriggerStmt:
		return c.createTrigger(s, true)
	case *nodes.DropTriggerStmt:
		return c.dropTrigger(s)
	case *nodes.CreateEventStmt:
		return c.createEvent(s)
	case *nodes.AlterEventStmt:
		return c.alterEvent(s)
	case *nodes.DropEventStmt:
		return c.dropEvent(s)
	case *nodes.SetStmt:
		c.sqlModes.Exec(s, "")
		return c.execSet(s)
	case *nodes.ObjectDDLStmt:
		// Of OceanBase's own objects, the catalog models sequences.
		if strings.HasSuffix(s.Action, " SEQUENCE") {
			return c.execSequence(s)
		}
		return nil
	case *nodes.CreateUserStmt, *nodes.AlterUserStmt, *nodes.DropUserStmt,
		*nodes.RenameUserStmt, *nodes.CreateRoleStmt, *nodes.DropRoleStmt,
		*nodes.SetPasswordStmt, *nodes.GrantStmt, *nodes.RevokeStmt,
		*nodes.GrantRoleStmt, *nodes.RevokeRoleStmt, *nodes.SetRoleStmt,
		*nodes.SetDefaultRoleStmt:
		// The user and privilege statements. A change script holds them
		// next to its DDL -- a GRANT on the table a migration just made,
		// a CREATE USER for the service that will read it -- and none of
		// them changes a schema the catalog holds: it models no user, no
		// role and no grant. Each is applied as a no-op rather than left
		// to the default arm, where an unmodelled statement and a
		// deliberate no-op read the same.
		return nil
	default:
		return nil
	}
}

// buildLineIndex returns the byte offset of each line start.
func buildLineIndex(sql string) []int {
	index := []int{0}
	for i := 0; i < len(sql); i++ {
		if sql[i] == '\n' {
			index = append(index, i+1)
		}
	}
	return index
}

// offsetToLine converts a byte offset to a 1-based line number.
func offsetToLine(lineIndex []int, offset int) int {
	lo, hi := 0, len(lineIndex)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if lineIndex[mid] <= offset {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo + 1
}

// stmtLocStart extracts Loc.Start from a statement node.
// Uses a type switch over the statement types handled by processUtility,
// plus common DML types. All have a Loc field set by the parser.
func stmtLocStart(node nodes.Node) int {
	switch s := node.(type) {
	case *nodes.CreateDatabaseStmt:
		return s.Loc.Start
	case *nodes.CreateTableStmt:
		return s.Loc.Start
	case *nodes.MethodOptStmt:
		return s.Loc.Start
	case *nodes.CreateIndexStmt:
		return s.Loc.Start
	case *nodes.CreateViewStmt:
		return s.Loc.Start
	case *nodes.CreateMaterializedViewStmt:
		return s.Loc.Start
	case *nodes.CreateMaterializedViewLogStmt:
		return s.Loc.Start
	case *nodes.AlterViewStmt:
		return s.Loc.Start
	case *nodes.AlterMaterializedViewStmt:
		return s.Loc.Start
	case *nodes.AlterMaterializedViewLogStmt:
		return s.Loc.Start
	case *nodes.AlterTableStmt:
		return s.Loc.Start
	case *nodes.AlterDatabaseStmt:
		return s.Loc.Start
	case *nodes.DropTableStmt:
		return s.Loc.Start
	case *nodes.DropDatabaseStmt:
		return s.Loc.Start
	case *nodes.DropIndexStmt:
		return s.Loc.Start
	case *nodes.DropViewStmt:
		return s.Loc.Start
	case *nodes.DropMaterializedViewLogStmt:
		return s.Loc.Start
	case *nodes.RenameTableStmt:
		return s.Loc.Start
	case *nodes.TruncateStmt:
		return s.Loc.Start
	case *nodes.UseStmt:
		return s.Loc.Start
	case *nodes.PurgeStmt:
		return s.Loc.Start
	case *nodes.FlashbackStmt:
		return s.Loc.Start
	case *nodes.DumpMemoryStmt:
		return s.Loc.Start
	case *nodes.RestorePointStmt:
		return s.Loc.Start
	case *nodes.CatalogStmt:
		return s.Loc.Start
	case *nodes.DatabaseLinkStmt:
		return s.Loc.Start
	case *nodes.CreateFunctionStmt:
		return s.Loc.Start
	case *nodes.DropRoutineStmt:
		return s.Loc.Start
	case *nodes.AlterRoutineStmt:
		return s.Loc.Start
	case *nodes.CreateTriggerStmt:
		return s.Loc.Start
	case *nodes.DropTriggerStmt:
		return s.Loc.Start
	case *nodes.CreateEventStmt:
		return s.Loc.Start
	case *nodes.AlterEventStmt:
		return s.Loc.Start
	case *nodes.DropEventStmt:
		return s.Loc.Start
	case *nodes.SetStmt:
		return s.Loc.Start
	case *nodes.SelectStmt:
		return s.Loc.Start
	case *nodes.InsertStmt:
		return s.Loc.Start
	case *nodes.UpdateStmt:
		return s.Loc.Start
	case *nodes.DeleteStmt:
		return s.Loc.Start
	case *nodes.CreateUserStmt:
		return s.Loc.Start
	case *nodes.AlterUserStmt:
		return s.Loc.Start
	case *nodes.DropUserStmt:
		return s.Loc.Start
	case *nodes.RenameUserStmt:
		return s.Loc.Start
	case *nodes.CreateRoleStmt:
		return s.Loc.Start
	case *nodes.DropRoleStmt:
		return s.Loc.Start
	case *nodes.SetPasswordStmt:
		return s.Loc.Start
	case *nodes.GrantStmt:
		return s.Loc.Start
	case *nodes.RevokeStmt:
		return s.Loc.Start
	case *nodes.GrantRoleStmt:
		return s.Loc.Start
	case *nodes.RevokeRoleStmt:
		return s.Loc.Start
	case *nodes.SetRoleStmt:
		return s.Loc.Start
	case *nodes.SetDefaultRoleStmt:
		return s.Loc.Start
	case *nodes.ObjectDDLStmt:
		return s.Loc.Start
	default:
		return 0
	}
}
