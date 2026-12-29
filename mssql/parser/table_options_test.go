package parser

import (
	"errors"
	"reflect"
	"testing"

	"github.com/bytebase/omni/mssql/ast"
)

// createTable parses one CREATE TABLE statement.
func createTable(t *testing.T, sql string) *ast.CreateTableStmt {
	t.Helper()
	stmt, ok := ParseAndCheck(t, sql).Items[0].(*ast.CreateTableStmt)
	if !ok {
		t.Fatalf("Parse(%q): no CREATE TABLE", sql)
	}
	return stmt
}

// tableOption is the first option of CREATE TABLE a (a INT) WITH (option).
func tableOption(t *testing.T, option string) (sql string, opt *ast.TableOption) {
	t.Helper()
	sql = "CREATE TABLE a (a INT) WITH (" + option + ")"
	opt = createTable(t, sql).TableOptions.Items[0].(*ast.TableOption)
	if got := nodeSource(sql, opt); got != option {
		t.Errorf("%s: the option covers %q", sql, got)
	}
	return sql, opt
}

func TestCreateTableStorage(t *testing.T) {
	for _, tc := range []struct{ clauses, on, textImageOn, filestreamOn string }{
		{"ON 'fg'", "fg", "", ""},
		{"ON N'fg'", "fg", "", ""},
		{`ON "default" TEXTIMAGE_ON [PRIMARY]`, "default", "PRIMARY", ""},
		{"ON ps(a)", "ps(a)", "", ""},
		{"ON 'ps'(a, [b])", "ps(a, b)", "", ""},
		{"ON fg FILESTREAM_ON 'fs' TEXTIMAGE_ON 'ti'", "fg", "ti", "fs"},
		{"AS NODE ON fg", "fg", "", ""},
	} {
		sql := "CREATE TABLE a (a INT, b INT) " + tc.clauses
		stmt := createTable(t, sql)
		if stmt.OnFilegroup != tc.on || stmt.TextImageOn != tc.textImageOn || stmt.FilestreamOn != tc.filestreamOn {
			t.Errorf("%s: ON %q TEXTIMAGE_ON %q FILESTREAM_ON %q", sql, stmt.OnFilegroup, stmt.TextImageOn, stmt.FilestreamOn)
		}
		if got := nodeSource(sql, stmt); got != sql {
			t.Errorf("%s: the statement covers %q", sql, got)
		}
	}
}

func TestCreateTableCompressionPartitions(t *testing.T) {
	sql, opt := tableOption(t, "DATA_COMPRESSION = PAGE ON PARTITIONS (1, 3 TO 4)")
	if opt.Name != "DATA_COMPRESSION" || opt.Value != "PAGE" || opt.Partitions.Len() != 2 {
		t.Fatalf("%s: %+v", sql, opt)
	}
	one, two := opt.Partitions.Items[0].(*ast.PartitionRange), opt.Partitions.Items[1].(*ast.PartitionRange)
	if one.To != nil || nodeSource(sql, one) != "1" || nodeSource(sql, two) != "3 TO 4" || nodeSource(sql, two.To) != "4" {
		t.Errorf("%s: ranges %q and %q", sql, nodeSource(sql, one), nodeSource(sql, two))
	}

	sql = "CREATE TABLE a (a INT) WITH (DATA_COMPRESSION = ROW ON PARTITIONS (1), DATA_COMPRESSION = PAGE ON PARTITIONS (2), XML_COMPRESSION = ON)"
	options := createTable(t, sql).TableOptions
	if options.Len() != 3 || options.Items[2].(*ast.TableOption).Partitions != nil {
		t.Errorf("%s: %d options", sql, options.Len())
	}
}

func TestCreateTableSystemVersioning(t *testing.T) {
	sql, opt := tableOption(t, "SYSTEM_VERSIONING = ON (HISTORY_RETENTION_PERIOD = 6 months, DATA_CONSISTENCY_CHECK = OFF, HISTORY_TABLE = [a.b].h)")
	if opt.Value != "ON" || opt.HistorySchema != "a.b" || opt.HistoryTable != "h" || opt.DataConsistencyCheck != "OFF" || opt.HistoryRetentionPeriod != "6 MONTHS" {
		t.Errorf("%s: %+v", sql, opt)
	}
	sql, opt = tableOption(t, "SYSTEM_VERSIONING = ON (HISTORY_TABLE = .h)")
	if opt.HistorySchema != "" || opt.HistoryTable != "h" {
		t.Errorf("%s: %q.%q", sql, opt.HistorySchema, opt.HistoryTable)
	}
}

func TestCreateTableRemoteDataArchive(t *testing.T) {
	for _, tc := range []struct{ option, value, state, filter string }{
		{"REMOTE_DATA_ARCHIVE = ON (MIGRATION_STATE = OUTBOUND)", "ON", "OUTBOUND", ""},
		{"REMOTE_DATA_ARCHIVE = ON (FILTER_PREDICATE = dbo.f(a, 1), MIGRATION_STATE = inbound)", "ON", "INBOUND", "dbo.f(a, 1)"},
		{"REMOTE_DATA_ARCHIVE = OFF (MIGRATION_STATE = PAUSED, FILTER_PREDICATE = NULL)", "OFF", "PAUSED", "NULL"},
		{"REMOTE_DATA_ARCHIVE = OFF (FILTER_PREDICATE = f(a))", "OFF", "", "f(a)"},
		{"REMOTE_DATA_ARCHIVE (MIGRATION_STATE = PAUSED)", "", "PAUSED", ""},
	} {
		sql, opt := tableOption(t, tc.option)
		filter := ""
		if opt.FilterPredicate != nil {
			filter = nodeSource(sql, opt.FilterPredicate)
		}
		if opt.Name != "REMOTE_DATA_ARCHIVE" || opt.Value != tc.value || opt.MigrationState != tc.state || filter != tc.filter {
			t.Errorf("%s: value %q, state %q, filter %q", sql, opt.Value, opt.MigrationState, filter)
		}
	}
}

func TestCreateTableLedger(t *testing.T) {
	sql, opt := tableOption(t, "LEDGER = ON (LEDGER_VIEW = s.v (TRANSACTION_ID_COLUMN_NAME = a, SEQUENCE_NUMBER_COLUMN_NAME = [b c], OPERATION_TYPE_COLUMN_NAME = d, OPERATION_TYPE_DESC_COLUMN_NAME = e), APPEND_ONLY = ON)")
	view := opt.LedgerView
	if opt.Value != "ON" || opt.AppendOnly != "ON" || view == nil {
		t.Fatalf("%s: %+v", sql, opt)
	}
	columns := []string{view.TransactionIDColumn, view.SequenceNumberColumn, view.OperationTypeColumn, view.OperationTypeDescColumn}
	if view.Name.Schema != "s" || view.Name.Object != "v" || !reflect.DeepEqual(columns, []string{"a", "b c", "d", "e"}) {
		t.Errorf("%s: view %q.%q with columns %q", sql, view.Name.Schema, view.Name.Object, columns)
	}

	sql, opt = tableOption(t, "LEDGER = ON (APPEND_ONLY = OFF, LEDGER_VIEW = v)")
	if opt.AppendOnly != "OFF" || nodeSource(sql, opt.LedgerView) != "v" {
		t.Errorf("%s: APPEND_ONLY %q, view %q", sql, opt.AppendOnly, nodeSource(sql, opt.LedgerView))
	}
}

func TestCreateTableFileTableOptions(t *testing.T) {
	sql := "CREATE TABLE a AS FILETABLE FILESTREAM_ON 'fs' WITH (FILETABLE_DIRECTORY = N'docs', FILETABLE_COLLATE_FILENAME = database_default, FILETABLE_PRIMARY_KEY_CONSTRAINT_NAME = pk_Docs)"
	var got []string
	for _, item := range createTable(t, sql).TableOptions.Items {
		got = append(got, item.(*ast.TableOption).Value)
	}
	if want := []string{"N'docs'", "database_default", "pk_Docs"}; !reflect.DeepEqual(got, want) {
		t.Errorf("%s: values %q, want %q", sql, got, want)
	}
}

func TestHashKey(t *testing.T) {
	key := func(items ...ast.Node) *ast.ConstraintDef {
		for _, item := range items {
			switch item := item.(type) {
			case *ast.ConstraintDef:
				return item
			case *ast.ColumnDef:
				if item.Constraints != nil {
					return item.Constraints.Items[0].(*ast.ConstraintDef)
				}
			}
		}
		return nil
	}
	for _, sql := range []string{
		"CREATE TABLE a (a INT PRIMARY KEY NONCLUSTERED HASH WITH (BUCKET_COUNT = 8)) WITH (MEMORY_OPTIMIZED = ON)",
		"CREATE TABLE a (a INT, CONSTRAINT c PRIMARY KEY NONCLUSTERED HASH (a) WITH (BUCKET_COUNT = 8)) WITH (MEMORY_OPTIMIZED = ON)",
		"ALTER TABLE a ADD CONSTRAINT c UNIQUE HASH (a) WITH (BUCKET_COUNT = 8)",
		"CREATE TYPE a AS TABLE (a INT, UNIQUE NONCLUSTERED HASH (a) WITH (BUCKET_COUNT = 8)) WITH (MEMORY_OPTIMIZED = ON)",
	} {
		var c *ast.ConstraintDef
		switch stmt := ParseAndCheck(t, sql).Items[0].(type) {
		case *ast.CreateTableStmt:
			c = key(stmt.Columns.Items...)
			if c == nil {
				c = key(stmt.Constraints.Items...)
			}
		case *ast.AlterTableStmt:
			c = stmt.Actions.Items[0].(*ast.AlterTableAction).Constraint
		case *ast.CreateTypeStmt:
			c = key(stmt.TableDef.Items...)
		}
		if c == nil || !c.Hash || c.IndexOptions.Len() != 1 || c.IndexOptions.Items[0].(*ast.String).Str != "BUCKET_COUNT=8" {
			t.Errorf("%s: key %+v", sql, c)
		}
	}
}

func TestTableTypeIndexFilter(t *testing.T) {
	sql := "CREATE TYPE a AS TABLE (a INT, INDEX i UNIQUE (a) WHERE a > 1 WITH (IGNORE_DUP_KEY = ON))"
	idx := ParseAndCheck(t, sql).Items[0].(*ast.CreateTypeStmt).TableDef.Items[1].(*ast.InlineIndexDef)
	if !idx.Unique || nodeSource(sql, idx.WhereClause) != "a > 1" || idx.Options.Len() != 1 {
		t.Errorf("%s: %+v", sql, idx)
	}
}

// TestTableOptionsRefusedAt holds where the forms beside the ones above are
// refused.
func TestTableOptionsRefusedAt(t *testing.T) {
	for _, tc := range []struct {
		sql string
		at  int
	}{
		{"CREATE TABLE a (a INT) ON PRIMARY", 26},
		{"CREATE TABLE a (a INT) ON ''", 26},
		{"CREATE TABLE a (a INT) ON a()", 28},
		{"CREATE TABLE a (a INT) TEXTIMAGE_ON b(a)", 38},
		{"CREATE TABLE a (a INT) TEXTIMAGE_ON b ON a", 38},
		{"CREATE TABLE a (a INT) FILESTREAM_ON b FILESTREAM_ON c", 39},
		{"CREATE TABLE a (a INT) WITH (DATA_COMPRESSION = PAGE) ON a", 54},
		{"CREATE TABLE a (a INT) ON a AS NODE", 28},
		{"CREATE TABLE a (a INT) WITH ()", 29},
		{"CREATE TABLE a (a INT) WITH (LOCK_ESCALATION = AUTO)", 29},
		{"CREATE TABLE a (a INT) WITH ([LEDGER] = ON)", 29},
		{"CREATE TABLE a (a INT) WITH (FILETABLE_DIRECTORY = 'a')", 29},
		{"CREATE TABLE a (a INT) WITH (DATA_COMPRESSION = COLUMNSTORE)", 48},
		{"CREATE TABLE a (a INT) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (a))", 68},
		{"CREATE TABLE a (a INT) WITH (MEMORY_OPTIMIZED = ON, DATA_COMPRESSION = PAGE)", 28},
		{"CREATE TABLE a (a INT) WITH (DURABILITY = SCHEMA_ONLY)", 28},
		{"CREATE TABLE a (a INT) WITH (LEDGER = ON, LEDGER = ON)", 42},
		{"CREATE TABLE a (a INT) WITH (LEDGER = OFF (APPEND_ONLY = ON))", 42},
		{"CREATE TABLE a (a INT) WITH (LEDGER = ON (LEDGER_VIEW = a.b.c.d))", 56},
		{"CREATE TABLE a (a INT) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = h))", 69},
		{"CREATE TABLE a (a INT) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = d..h))", 69},
		{"CREATE TABLE a (a INT) WITH (REMOTE_DATA_ARCHIVE = ON)", 53},
		{"CREATE TABLE a (a INT) WITH (REMOTE_DATA_ARCHIVE = ON (FILTER_PREDICATE = NULL))", 54},
		{"CREATE TABLE a (a INT) WITH (REMOTE_DATA_ARCHIVE = OFF (MIGRATION_STATE = OUTBOUND))", 55},
		{"CREATE TABLE a (a INT) WITH (REMOTE_DATA_ARCHIVE (MIGRATION_STATE = PAUSED, FILTER_PREDICATE = d.dbo.f(a)))", 95},
		{"CREATE TABLE a (a INT PRIMARY KEY HASH WITH (BUCKET_COUNT = 8))", 34},
		{"CREATE TABLE a (a INT UNIQUE CLUSTERED HASH WITH (BUCKET_COUNT = 8))", 39},
		{"CREATE TABLE a (a INT, UNIQUE HASH (a))", 30},
		{"CREATE TABLE a (a INT, UNIQUE HASH (a DESC) WITH (BUCKET_COUNT = 8))", 36},
		{"CREATE TABLE a (a INT UNIQUE WITH (BUCKET_COUNT = 8))", 35},
		{"CREATE TABLE a (a INT UNIQUE WITH (ONLINE = ON))", 35},
		{"CREATE TYPE a AS TABLE (a INT UNIQUE WITH (FILLFACTOR = 80))", 43},
		{"CREATE TYPE a AS TABLE (a INT, INDEX i (a) ON b)", 43},
		{"CREATE TYPE a AS TABLE (a INT, INDEX i CLUSTERED (a) WHERE a > 1)", 53},
		{"ALTER TABLE a ALTER INDEX i REBUILD", 35},
		{"ALTER TABLE a ALTER INDEX i REBUILD WITH (BUCKET_COUNT = 0)", 57},
		{"ALTER TABLE a ALTER INDEX i REORGANIZE", 28},
		{"CREATE INDEX i ON a(a) WHERE a > b", 33},
		{"CREATE INDEX i ON a(a) WHERE a IN (1, @a)", 38},
		{"CREATE INDEX i ON a(a) WHERE a > 1 + 1", 33},
		{"CREATE INDEX i ON a(a) WHERE a = 1 OR a = 2", 35},
	} {
		_, err := Parse(tc.sql)
		var perr *ParseError
		if !errors.As(err, &perr) {
			t.Errorf("Parse(%q) = %v, want a ParseError", tc.sql, err)
		} else if perr.Position != tc.at {
			t.Errorf("Parse(%q): refused at %d, want %d (%v)", tc.sql, perr.Position, tc.at, err)
		}
	}
}

func TestAlterTableAlterIndex(t *testing.T) {
	sql := "ALTER TABLE s.a ALTER INDEX [i x] REBUILD WITH (BUCKET_COUNT = 16)"
	action := ParseAndCheck(t, sql).Items[0].(*ast.AlterTableStmt).Actions.Items[0].(*ast.AlterTableAction)
	if action.Type != ast.ATRebuildIndex || action.IndexName != "i x" || action.Options.Items[0].(*ast.String).Str != "BUCKET_COUNT=16" {
		t.Errorf("%s: %+v", sql, action)
	}
	if got := nodeSource(sql, action); got != sql[len("ALTER TABLE s.a "):] {
		t.Errorf("%s: the action covers %q", sql, got)
	}
}

func TestIndexFilterOperands(t *testing.T) {
	const head = "CREATE INDEX i ON a(a) WHERE "
	for _, filter := range []string{
		"(a) > 1",
		"((a) IS NOT NULL AND (b IN (1, 2)))",
		"a = CAST('1' AS INT) AND b >= -1.5",
		"a IS DISTINCT FROM CONVERT(DATE, '2020-01-01', 120)",
	} {
		sql := head + filter
		stmt := ParseAndCheck(t, sql).Items[0].(*ast.CreateIndexStmt)
		if got := nodeSource(sql, stmt.WhereClause); got != filter {
			t.Errorf("%s: the filter covers %q", sql, got)
		}
	}
}
