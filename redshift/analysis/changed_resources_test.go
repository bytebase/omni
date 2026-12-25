package analysis

import (
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/enginetest/cputime"
)

func TestExtractChangedResources(t *testing.T) {
	type table struct {
		database string
		schema   string
		name     string
		affected bool
	}
	for _, tc := range []struct {
		name          string
		statement     string
		tables        []table
		dmlStatements []string
		dmlCount      int
		insertCount   int
	}{
		{
			name: "ddl_affects_a_table_that_dml_also_changes",
			statement: `CREATE TABLE t1 (c1 INT);
ALTER TABLE t1 ADD COLUMN c2 INT;
INSERT INTO t1 VALUES (1);
UPDATE t1 SET c2 = 2;`,
			tables:        []table{{database: "db", schema: "public", name: "t1", affected: true}},
			dmlStatements: []string{"UPDATE t1 SET c2 = 2;"},
			dmlCount:      1,
			insertCount:   1,
		},
		{
			name: "dml_targets_are_not_affected",
			statement: `UPDATE t SET c = 1 WHERE id = 1;
DELETE FROM t WHERE id = 2;`,
			tables: []table{{database: "db", schema: "public", name: "t"}},
			dmlStatements: []string{
				"UPDATE t SET c = 1 WHERE id = 1;",
				"DELETE FROM t WHERE id = 2;",
			},
			dmlCount: 2,
		},
		{
			name: "insert_values_counts_rows_without_a_sample",
			statement: `INSERT INTO t VALUES (1), (2), (3);
INSERT INTO t (c) VALUES (4);
INSERT INTO t DEFAULT VALUES;`,
			tables:      []table{{database: "db", schema: "public", name: "t"}},
			insertCount: 5,
		},
		{
			name:          "insert_select_is_sampled",
			statement:     `INSERT INTO t SELECT * FROM s WHERE c > 1;`,
			tables:        []table{{database: "db", schema: "public", name: "t"}},
			dmlStatements: []string{"INSERT INTO t SELECT * FROM s WHERE c > 1;"},
			dmlCount:      1,
		},
		{
			name: "merge_is_counted_without_a_sample",
			statement: `MERGE INTO m USING s ON m.id = s.id WHEN MATCHED THEN UPDATE SET c = s.c;
UPDATE t SET c = 1 WHERE id = 1;`,
			tables:        []table{{database: "db", schema: "public", name: "m"}, {database: "db", schema: "public", name: "t"}},
			dmlStatements: []string{"UPDATE t SET c = 1 WHERE id = 1;"},
			dmlCount:      2,
		},
		{
			name: "truncate_affects_tables_resolved_against_the_search_path",
			statement: `TRUNCATE a;
SET search_path TO analytics;
TRUNCATE TABLE b, public.c, other.s.d;
RESET search_path;
TRUNCATE e;`,
			tables: []table{
				{database: "db", schema: "public", name: "a", affected: true},
				{database: "db", schema: "analytics", name: "b", affected: true},
				{database: "db", schema: "public", name: "c", affected: true},
				{database: "other", schema: "s", name: "d", affected: true},
				{database: "db", schema: "public", name: "e", affected: true},
			},
		},
		{
			name: "search_path_drop_and_select_into",
			statement: `SET search_path TO analytics;
CREATE TABLE unqualified(id INT);
SELECT * INTO copied_rows FROM public.rows;
DROP TABLE old_rows;
DELETE FROM copied_rows WHERE id = 1;`,
			tables: []table{
				{database: "db", schema: "analytics", name: "unqualified"},
				{database: "db", schema: "analytics", name: "copied_rows"},
				{database: "db", schema: "analytics", name: "old_rows", affected: true},
			},
			dmlStatements: []string{"SET LOCAL search_path TO \"analytics\";\nDELETE FROM copied_rows WHERE id = 1;"},
			dmlCount:      1,
		},
		{
			name: "sampled_dml_replays_the_search_path",
			statement: `SET search_path TO '$user', analytics, public;
UPDATE t SET c = 1;
RESET search_path;
UPDATE t SET c = 2;`,
			tables: []table{
				{database: "db", schema: "analytics", name: "t"},
				{database: "db", schema: "public", name: "t"},
			},
			dmlStatements: []string{
				"SET LOCAL search_path TO \"analytics\", \"public\";\nUPDATE t SET c = 1;",
				"UPDATE t SET c = 2;",
			},
			dmlCount: 2,
		},
		{
			name: "reset_all_restores_the_search_path",
			statement: `SET search_path TO analytics;
UPDATE t SET c = 1;
RESET ALL;
UPDATE t SET c = 2;`,
			tables: []table{
				{database: "db", schema: "analytics", name: "t"},
				{database: "db", schema: "public", name: "t"},
			},
			dmlStatements: []string{
				"SET LOCAL search_path TO \"analytics\";\nUPDATE t SET c = 1;",
				"UPDATE t SET c = 2;",
			},
			dmlCount: 2,
		},
		{
			name: "rollback_undoes_a_set",
			statement: `BEGIN;
SET search_path TO analytics;
UPDATE t SET c = 1;
ROLLBACK;
TRUNCATE b;
UPDATE t SET c = 2;`,
			tables: []table{
				{database: "db", schema: "analytics", name: "t"},
				{database: "db", schema: "public", name: "b", affected: true},
				{database: "db", schema: "public", name: "t"},
			},
			dmlStatements: []string{
				"SET LOCAL search_path TO \"analytics\";\nUPDATE t SET c = 1;",
				"UPDATE t SET c = 2;",
			},
			dmlCount: 2,
		},
		{
			name: "truncate_commits_its_transaction",
			statement: `BEGIN;
SET search_path TO analytics;
SET LOCAL search_path TO staging;
TRUNCATE a;
ROLLBACK;
UPDATE t SET c = 1;`,
			tables: []table{
				{database: "db", schema: "analytics", name: "t"},
				{database: "db", schema: "staging", name: "a", affected: true},
			},
			dmlStatements: []string{
				"SET LOCAL search_path TO \"analytics\";\nUPDATE t SET c = 1;",
			},
			dmlCount: 1,
		},
		{
			name: "set_local_ends_at_commit",
			statement: `BEGIN;
SET LOCAL search_path TO analytics;
UPDATE t SET c = 1;
COMMIT;
UPDATE t SET c = 2;`,
			tables: []table{
				{database: "db", schema: "analytics", name: "t"},
				{database: "db", schema: "public", name: "t"},
			},
			dmlStatements: []string{
				"SET LOCAL search_path TO \"analytics\";\nUPDATE t SET c = 1;",
				"UPDATE t SET c = 2;",
			},
			dmlCount: 2,
		},
		{
			name: "comment_before_semicolon_between_ddl_and_dml",
			statement: `ALTER TABLE a ADD COLUMN c INT /* note */;
INSERT INTO b VALUES (1);
DROP TABLE c;`,
			tables: []table{
				{database: "db", schema: "public", name: "a", affected: true},
				{database: "db", schema: "public", name: "b"},
				{database: "db", schema: "public", name: "c", affected: true},
			},
			insertCount: 1,
		},
		{
			name: "comment_before_the_semicolon_stays_in_the_sample",
			statement: `UPDATE t SET c = 1 /* note */;
DELETE FROM x;`,
			tables: []table{
				{database: "db", schema: "public", name: "t"},
				{database: "db", schema: "public", name: "x"},
			},
			dmlStatements: []string{
				"UPDATE t SET c = 1 /* note */;",
				"DELETE FROM x;",
			},
			dmlCount: 2,
		},
		{
			name:          "every_dml_statement_is_listed",
			statement:     strings.Repeat("UPDATE t SET c = 1;\n", 12),
			tables:        []table{{database: "db", schema: "public", name: "t"}},
			dmlStatements: slices.Repeat([]string{"UPDATE t SET c = 1;"}, 12),
			dmlCount:      12,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := extractChangedResources(tc.statement, "db", "public")
			require.NoError(t, err)

			// The caller deduplicates the resources it is handed, keeping a flag
			// any occurrence set.
			affected := make(map[table]bool)
			var order []table
			for _, resource := range got.Resources {
				key := table{database: resource.Database, schema: resource.Schema, name: resource.Table}
				if _, ok := affected[key]; !ok {
					order = append(order, key)
				}
				affected[key] = affected[key] || resource.AffectsData
			}
			var gotTables []table
			for _, key := range order {
				key.affected = affected[key]
				gotTables = append(gotTables, key)
			}
			require.ElementsMatch(t, tc.tables, gotTables)
			require.Equal(t, tc.dmlStatements, got.DMLStatements)
			require.Equal(t, tc.dmlCount, got.DMLCount)
			require.Equal(t, tc.insertCount, got.InsertCount)
		})
	}
}

func TestExtractChangedResourcesScalesLinearlyForManyDMLStatements(t *testing.T) {
	// Interleaved runs see the same machine load, and the fastest of each is the
	// one load disturbed least.
	small, large := time.Duration(math.MaxInt64), time.Duration(math.MaxInt64)
	for range 5 {
		small = min(small, timeExtractChangedResources(t, 8000))
		large = min(large, timeExtractChangedResources(t, 128000))
	}

	// 16x the statements costs about 16x when linear, and over 50x with a scan of
	// every earlier statement per statement.
	require.Lessf(t, large, small*40, "16x more statements should not be 40x slower: %s vs %s", large, small)
}

func timeExtractChangedResources(t *testing.T, count int) time.Duration {
	t.Helper()
	statement := strings.Repeat("UPDATE t SET c = 1;\n", count)
	runtime.GC()
	start := cputime.Now()
	changes, err := extractChangedResources(statement, "db", "public")
	elapsed := cputime.Now() - start
	require.NoError(t, err)
	require.Len(t, changes.DMLStatements, count)
	return elapsed
}

func TestChangedTables(t *testing.T) {
	stmts, err := parseStatements(`
CREATE TABLE public.created(id INT);
ALTER TABLE public.changed ADD COLUMN name TEXT;
DROP TABLE public.removed;
INSERT INTO public.rows SELECT 1;
UPDATE public.rows SET id = 2;
DELETE FROM public.rows WHERE id = 2;
SET search_path TO analytics;
CREATE TABLE unqualified(id INT);
SELECT * INTO copied_rows FROM public.rows;
`)
	if err != nil {
		t.Fatal(err)
	}
	tables := changedTables(stmts, "dev", "public")

	assertChangedTable(t, tables, "dev", "public", "created", false)
	assertChangedTable(t, tables, "dev", "public", "changed", true)
	assertChangedTable(t, tables, "dev", "public", "removed", true)
	assertChangedTable(t, tables, "dev", "public", "rows", true)
	assertChangedTable(t, tables, "dev", "analytics", "unqualified", false)
	assertChangedTable(t, tables, "dev", "analytics", "copied_rows", false)
}

func TestChangedTablesScopeSetToItsTransaction(t *testing.T) {
	stmts, err := parseStatements(`
BEGIN;
SET search_path TO analytics;
CREATE TABLE rolled_back(id INT);
ROLLBACK;
CREATE TABLE after_rollback(id INT);
BEGIN;
SET LOCAL search_path TO analytics;
CREATE TABLE local(id INT);
COMMIT;
CREATE TABLE after_commit(id INT);
BEGIN;
SET search_path TO staging;
TRUNCATE kept;
ROLLBACK;
CREATE TABLE after_truncate(id INT);
`)
	if err != nil {
		t.Fatal(err)
	}
	tables := changedTables(stmts, "dev", "public")
	assertChangedTable(t, tables, "dev", "analytics", "rolled_back", false)
	assertChangedTable(t, tables, "dev", "public", "after_rollback", false)
	assertChangedTable(t, tables, "dev", "analytics", "local", false)
	assertChangedTable(t, tables, "dev", "public", "after_commit", false)
	assertChangedTable(t, tables, "dev", "staging", "after_truncate", false)
}

func assertChangedTable(t *testing.T, tables []changedTable, database, schema, name string, affected bool) {
	t.Helper()
	want := changedTable{tableKey{database, schema, name}, affected}
	if !slices.Contains(tables, want) {
		t.Errorf("changed tables %+v, want %+v in them", tables, want)
	}
}
