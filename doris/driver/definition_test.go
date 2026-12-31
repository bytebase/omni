package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"fmt"
	"strings"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"
	"github.com/pkg/errors"

	"github.com/bytebase/omni/enginetest/stub"
)

// mysqlError is the answer the client library renders to *mysql.MySQLError. The
// numbers and messages are the ones the pinned 3.1.4 server answers with, and
// the ones its kernel without the PL/SQL grammar states, except where a test
// says otherwise.
func mysqlError(number uint16, sqlState, message string) *gomysql.MySQLError {
	err := &gomysql.MySQLError{Number: number, Message: message}
	copy(err.SQLState[:], sqlState)
	return err
}

// TestRoutineProbeRefusals holds the predicate that reads a routine probe's
// failure as an absent catalogue: only a refusal the server states about the
// probe itself counts, so a failure to answer the query still fails the sync
// rather than dropping every function and procedure from it.
func TestRoutineProbeRefusals(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	tests := []struct {
		name     string
		ctx      context.Context
		relation string
		err      error
		want     bool
	}{
		{
			name:     "the account has no privilege on the database",
			ctx:      context.Background(),
			relation: "routines",
			err:      mysqlError(1044, "42000", "errCode = 2, detailMessage = Access denied for user 'sync' to database 'omni_dump'"),
			want:     true,
		},
		{
			name:     "the account has no privilege on the object",
			ctx:      context.Background(),
			relation: "routines",
			err:      mysqlError(1142, "42000", "errCode = 2, detailMessage = SHOW CREATE TABLE command denied to user 'sync'@'10.0.0.1' for table 'omni_dump: proc'"),
			want:     true,
		},
		{
			name:     "the account has no privilege on the operation",
			ctx:      context.Background(),
			relation: "routines",
			err:      mysqlError(1227, "42000", "errCode = 2, detailMessage = Access denied; you need (at least one of) the ADMIN privilege(s) for this operation"),
			want:     true,
		},
		{
			name: "the parser refuses the statement",
			ctx:  context.Background(),
			err:  mysqlError(1105, "HY000", "errCode = 2, detailMessage = \nno viable alternative at input 'SHOW FULL FUNCTIONS'(line 1, pos 24)\n"),
			want: true,
		},
		{
			name:     "the catalogue has no such relation",
			ctx:      context.Background(),
			relation: "routines",
			err:      mysqlError(1105, "HY000", "errCode = 2, detailMessage = Table [routines] does not exist in database [information_schema]."),
			want:     true,
		},
		{
			name: "an internal error is not a refusal",
			ctx:  context.Background(),
			err:  mysqlError(1105, "HY000", "errCode = 2, detailMessage = No backend available as scan node, please check the status of your backends."),
			want: false,
		},
		{
			name: "an overload is not a refusal",
			ctx:  context.Background(),
			err:  mysqlError(1105, "HY000", "errCode = 2, detailMessage = Failed to wait for the available backend, timeout"),
			want: false,
		},
		{
			name: "a query timeout is not a refusal",
			ctx:  context.Background(),
			err:  mysqlError(1105, "HY000", "errCode = 2, detailMessage = Query timeout exceeded, 30000ms"),
			want: false,
		},
		{
			name:     "another missing relation says nothing about the catalogue",
			ctx:      context.Background(),
			relation: "routines",
			err:      mysqlError(1105, "HY000", "errCode = 2, detailMessage = Table [alias_abs] does not exist in database [omni_dump]."),
			want:     false,
		},
		{
			name:     "a probe that reads no relation cannot blame one",
			ctx:      context.Background(),
			relation: "",
			err:      mysqlError(1105, "HY000", "errCode = 2, detailMessage = Table [routines] does not exist in database [information_schema]."),
			want:     false,
		},
		{
			name: "an unknown database is not a refusal",
			ctx:  context.Background(),
			err:  mysqlError(1049, "42000", "errCode = 2, detailMessage = Unknown database 'omni_dump'"),
			want: false,
		},
		{
			name: "a dead connection is not a refusal",
			ctx:  context.Background(),
			err:  errors.New("driver: bad connection"),
			want: false,
		},
		{
			name:     "an ended context is not a refusal",
			ctx:      canceled,
			relation: "routines",
			err:      mysqlError(1044, "42000", "errCode = 2, detailMessage = Access denied for user 'sync' to database 'omni_dump'"),
			want:     false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := probeRefused(test.ctx, test.relation, test.err); got != test.want {
				t.Errorf("probeRefused(%v) = %v, want %v", test.err, got, test.want)
			}
		})
	}
}

// A Doris kernel built without the PL/SQL grammar (SelectDB 4.0.12+, 4.1.8+ and
// 5.0.5+, apache/doris#58700) answers a routine catalogue probe with the
// parser's refusal instead of an empty set. No public image of such a kernel
// exists to record from, so the sync's answer to that refusal is held here
// against a scripted connection: the objects it can state, and none of the
// routines.
func TestSyncToleratesRefusedRoutineCatalogues(t *testing.T) {
	refusal := mysqlError(1105, "HY000", "errCode = 2, detailMessage = \nno viable alternative at input 'SHOW FULL FUNCTIONS'(line 1, pos 42)\n")
	db := stubDatabase(t, func(query string) ([]string, [][]sqldriver.Value, error) {
		switch {
		case isRoutineProbe(query):
			return nil, nil, refusal
		default:
			return catalogueAnswer(query, tableAnswer{name: "orders", kind: "BASE TABLE"})
		}
	})
	d := &Driver{db: db, databaseName: "omni_stripped"}

	dump := dumpScript(t, d)
	if !strings.Contains(dump, "CREATE TABLE `orders`") {
		t.Errorf("the table is not in the dump:\n%s", dump)
	}
	for _, absent := range []string{"-- Function structure", "-- Procedure structure", "CREATE PROCEDURE"} {
		if strings.Contains(dump, absent) {
			t.Errorf("the dump carries %q although the server states no routines:\n%s", absent, dump)
		}
	}
}

// TestSyncFailsOnARoutineProbeTheServerDidNotAnswer pins the other side of the
// rule: only the refusals above are tolerated, so a probe the server failed to
// answer still fails the sync rather than writing a schema that silently lost
// its routines.
func TestSyncFailsOnARoutineProbeTheServerDidNotAnswer(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "an internal error",
			err:  mysqlError(1105, "HY000", "errCode = 2, detailMessage = No backend available as scan node, please check the status of your backends."),
		},
		{
			name: "a query timeout",
			err:  mysqlError(1105, "HY000", "errCode = 2, detailMessage = Query timeout exceeded, 30000ms"),
		},
		{
			name: "another missing table",
			err:  mysqlError(1105, "HY000", "errCode = 2, detailMessage = Table [routines] does not exist in database [omni_dump]."),
		},
		{
			name: "the database is gone",
			err:  mysqlError(1049, "42000", "errCode = 2, detailMessage = Unknown database 'omni_stripped'"),
		},
		{
			name: "the connection died",
			err:  errors.New("driver: bad connection"),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := stubDatabase(t, func(query string) ([]string, [][]sqldriver.Value, error) {
				if isRoutineProbe(query) {
					return nil, nil, test.err
				}
				return catalogueAnswer(query, tableAnswer{name: "orders", kind: "BASE TABLE"})
			})
			d := &Driver{db: db, databaseName: "omni_stripped"}

			if db, err := d.SyncDatabase(context.Background()); err == nil {
				t.Fatalf("SyncDatabase: want an error, got %v", db)
			}
		})
	}
}

// TestSyncRefusesAViewThatCallsAnOmittedFunction holds the dump to a replayable
// script: when the server refused the function catalogue, a view whose
// definition calls one of its functions names a function the script never
// creates, so the dump reports that instead of handing the caller a script that
// fails to restore. The corpus's af_function_view calls alias_abs this way.
func TestSyncRefusesAViewThatCallsAnOmittedFunction(t *testing.T) {
	refusal := mysqlError(1105, "HY000", "errCode = 2, detailMessage = \nno viable alternative at input 'SHOW FULL FUNCTIONS'(line 1, pos 42)\n")
	db := stubDatabase(t, func(query string) ([]string, [][]sqldriver.Value, error) {
		switch {
		case isRoutineProbe(query):
			return nil, nil, refusal
		default:
			return catalogueAnswer(query, tableAnswer{name: "orders", kind: "BASE TABLE"},
				tableAnswer{
					name: "af_function_view",
					kind: "VIEW",
					stmt: "CREATE VIEW `af_function_view`\n(k)\n AS SELECT `omni_stripped`.`alias_abs`(`internal`.`omni_stripped`.`orders`.`id`) AS `k` FROM `internal`.`omni_stripped`.`orders`",
				})
		}
	})
	d := &Driver{db: db, databaseName: "omni_stripped"}

	synced, err := d.SyncDatabase(context.Background())
	if err == nil {
		t.Fatalf("SyncDatabase: want an error, got %v", synced)
	}
	for _, want := range []string{"af_function_view", "alias_abs"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("SyncDatabase error %q does not name %q", err, want)
		}
	}
}

// TestSyncKeepsAViewThatCallsNoFunction pins the other side: a view that calls
// only a built-in reads nothing the dump omits, so a refused function catalogue
// still leaves a replayable script.
func TestSyncKeepsAViewThatCallsNoFunction(t *testing.T) {
	refusal := mysqlError(1044, "42000", "errCode = 2, detailMessage = Access denied for user 'sync' to database 'omni_stripped'")
	db := stubDatabase(t, func(query string) ([]string, [][]sqldriver.Value, error) {
		switch {
		case isRoutineProbe(query):
			return nil, nil, refusal
		default:
			return catalogueAnswer(query, tableAnswer{name: "orders", kind: "BASE TABLE"},
				tableAnswer{
					name: "abs_view",
					kind: "VIEW",
					stmt: "CREATE VIEW `abs_view`\n(k)\n AS SELECT abs(`internal`.`omni_stripped`.`orders`.`id`) AS `k` FROM `internal`.`omni_stripped`.`orders`",
				})
		}
	})
	d := &Driver{db: db, databaseName: "omni_stripped"}

	dump := dumpScript(t, d)
	for _, want := range []string{"CREATE TABLE `orders`", "CREATE VIEW `abs_view`"} {
		if !strings.Contains(dump, want) {
			t.Errorf("the dump does not carry %q:\n%s", want, dump)
		}
	}
}

// isRoutineProbe reports whether a statement is one of the probes of the
// routine catalogues.
func isRoutineProbe(query string) bool {
	return strings.HasPrefix(query, "SHOW FULL FUNCTIONS") || strings.HasPrefix(query, "SHOW GLOBAL FULL FUNCTIONS") || strings.Contains(query, "information_schema.routines")
}

// tableAnswer is one object the scripted server states for a database.
type tableAnswer struct {
	name string
	kind string
	stmt string
}

// TestSyncKeepsATableItCannotRead holds a sync to a table whose statement omni's
// parser does not take: Doris writes the quotes in a list partition's values
// unescaped, so its own statement does not parse. The database syncs with the table's columns, and the
// dump names the table rather than leaving it out.
func TestSyncKeepsATableItCannotRead(t *testing.T) {
	db := stubDatabase(t, func(query string) ([]string, [][]sqldriver.Value, error) {
		if strings.HasPrefix(query, "SHOW CREATE TABLE") {
			return []string{"Table", "Create Table"}, [][]sqldriver.Value{{"orders", "CREATE TABLE `orders` (\n  `id` int NULL\n) ENGINE=OLAP\nDUPLICATE KEY(`id`)\nPARTITION BY LIST (`id`)\n(PARTITION p1 VALUES IN (\"a\"b\"))"}}, nil
		}
		if isRoutineProbe(query) {
			return []string{"Signature"}, nil, nil
		}
		return catalogueAnswer(query, tableAnswer{name: "orders", kind: "BASE TABLE"})
	})
	d := &Driver{db: db, databaseName: "omni_stripped"}
	meta, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if table := meta.Schemas[0].Tables[0]; len(table.Columns) != 1 || len(table.Clauses) != 0 || table.PartitionBy != "" {
		t.Errorf("synced %v, want its column and no clause", table)
	}
	if err := d.Dump(context.Background(), &strings.Builder{}, meta); err == nil || !strings.Contains(err.Error(), `table "orders"`) {
		t.Errorf("Dump: %v, want an error naming the table", err)
	}
}

// catalogueAnswer answers the sync's other queries for one database holding
// the given objects, so a routine probe is the only thing a test can break.
func catalogueAnswer(query string, objects ...tableAnswer) ([]string, [][]sqldriver.Value, error) {
	switch {
	case strings.HasPrefix(query, "SELECT SCHEMA_NAME FROM information_schema.SCHEMATA"):
		return []string{"SCHEMA_NAME"}, [][]sqldriver.Value{{"omni_stripped"}}, nil
	case strings.Contains(query, "information_schema.columns"):
		return []string{"TABLE_NAME", "COLUMN_NAME", "ORDINAL_POSITION", "COLUMN_DEFAULT", "IS_NULLABLE", "COLUMN_TYPE", "CHARACTER_SET_NAME", "COLLATION_NAME", "COLUMN_COMMENT", "EXTRA"}, [][]sqldriver.Value{{"orders", "id", int64(1), nil, "YES", "int", "", "", "", ""}}, nil
	case strings.Contains(query, "mv_infos("):
		return []string{"Name"}, nil, nil
	case strings.Contains(query, "information_schema.TABLES"):
		rows := make([][]sqldriver.Value, 0, len(objects))
		for _, o := range objects {
			rows = append(rows, []sqldriver.Value{o.name, o.kind, "", "", int64(0), int64(0), int64(0), int64(0), ""})
		}
		return []string{"TABLE_NAME", "TABLE_TYPE", "ENGINE", "TABLE_COLLATION", "TABLE_ROWS", "DATA_LENGTH", "INDEX_LENGTH", "DATA_FREE", "TABLE_COMMENT"}, rows, nil
	case strings.HasPrefix(query, "DESC "):
		// No synchronous materialized views: the table's own index only.
		for _, o := range objects {
			if o.kind == "BASE TABLE" && strings.Contains(query, "`"+o.name+"`") {
				return []string{"IndexName", "IndexKeysType"}, [][]sqldriver.Value{{o.name, "DUPLICATE_KEYS"}}, nil
			}
		}
		return nil, nil, fmt.Errorf("no such table: %q", query)
	case strings.HasPrefix(query, "SHOW CREATE TABLE"):
		return []string{"Table", "Create Table"},
			[][]sqldriver.Value{{"orders", "CREATE TABLE `orders` (\n  `id` int NULL\n) ENGINE=OLAP\nDUPLICATE KEY(`id`)"}}, nil
	case strings.HasPrefix(query, "SHOW CREATE VIEW"):
		for _, o := range objects {
			if o.stmt != "" && strings.Contains(query, o.name) {
				return []string{"View", "Create View", "character_set_client", "collation_connection"},
					[][]sqldriver.Value{{o.name, o.stmt, "utf8", "utf8_bin"}}, nil
			}
		}
		return nil, nil, fmt.Errorf("no such view: %q", query)
	default:
		return nil, nil, fmt.Errorf("unexpected statement: %q", query)
	}
}

// stubDatabase returns a database/sql handle whose every query is answered by
// answer, so a test reaches a probe's failure without a server.
func stubDatabase(t *testing.T, answer func(query string) ([]string, [][]sqldriver.Value, error)) *sql.DB {
	t.Helper()
	return (&stub.Server{Answer: answer}).Open(t)
}
