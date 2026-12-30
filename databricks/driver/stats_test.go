package driver

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/driver"
)

// TestCountAffectedRows holds each estimate to the rows the statement then
// changes, on a table of 10,000 in one file, which the service has no reason to
// compact while the test runs. The recording creates and drops the schema
// omni_changes.
func TestCountAffectedRows(t *testing.T) {
	ctx := context.Background()
	d := openTape(t)
	const drop = "DROP SCHEMA IF EXISTS omni_changes CASCADE"
	execute(t, d, drop)
	t.Cleanup(func() { execute(t, d, drop) })
	execute(t, d, `CREATE SCHEMA omni_changes;
		CREATE TABLE omni_changes.t AS SELECT id, id % 10 AS grp, concat('n', id) AS name FROM range(0, 10000, 1, 1);
		ANALYZE TABLE omni_changes.t COMPUTE STATISTICS FOR ALL COLUMNS`)

	const use = "USE workspace.omni_changes;\n"
	tests := []struct {
		statement        string
		estimate, actual int64
	}{
		{"DELETE FROM omni_changes.t WHERE id < 100", 101, 100},
		{"DELETE FROM omni_changes.t", 10000, 10000},
		{use + "DELETE FROM t AS x WHERE x.grp = 3", 1000, 1000},
		{use + "UPDATE t x SET name = 'WHERE' WHERE x.grp IN (1, 2)", 2000, 2000},
		{use + "WITH c AS (SELECT 5 AS a) DELETE FROM t WHERE id IN (SELECT a FROM c)", 2, 1},
		{use + "INSERT INTO t (id) SELECT id FROM t WHERE grp = 3", 1000, 1000},
		{use + "WITH c AS (SELECT * FROM t LIMIT 7) INSERT INTO t SELECT * FROM c", 7, 7},
		{use + "INSERT INTO t TABLE t", 10000, 10000},
		{use + "MERGE INTO t USING (SELECT * FROM t WHERE grp = 3) AS s ON t.id = s.id WHEN MATCHED THEN DELETE", 1000, 1000},
		{use + "MERGE INTO t USING (SELECT 1 AS a) AS s ON true WHEN MATCHED THEN DELETE", 10000, 10000},
		{use + "MERGE INTO t USING (SELECT id + 9950 AS id FROM t WHERE id < 100) AS s ON t.id = s.id WHEN NOT MATCHED THEN INSERT (id) VALUES (s.id)", 101, 50},
		// The planner cannot tell how many rows a computed key matches.
		{use + "MERGE INTO t USING (SELECT id + 9950 AS id FROM t WHERE id < 100) AS s ON t.id = s.id WHEN MATCHED THEN DELETE", 10000, 50},
		// The service counts what these write, not what they replace.
		{use + "INSERT OVERWRITE t VALUES (1, 1, 'a')", 10000, 1},
		{use + "INSERT INTO t REPLACE WHERE grp = 3 SELECT 1, 3, 'a'", 1000, 1},
	}
	for _, tt := range tests {
		got, err := d.CountAffectedRows(ctx, tt.statement)
		require.NoError(t, err, tt.statement)
		assert.Equal(t, tt.estimate, got, tt.statement)
	}
	for _, statement := range []string{
		"DELETE FROM samples.nyctaxi.trips", // shared, without a number of rows
		"DELETE FROM omni_changes.missing",
		"COPY INTO omni_changes.t FROM '/Volumes/a/b/c' FILEFORMAT = CSV",
	} {
		_, err := d.CountAffectedRows(ctx, statement)
		require.Error(t, err, statement)
	}
	for _, tt := range tests {
		got, err := d.Execute(ctx, tt.statement, driver.ExecuteOptions{})
		require.NoError(t, err, tt.statement)
		assert.Equal(t, tt.actual, got, tt.statement)
		execute(t, d, "RESTORE TABLE omni_changes.t TO VERSION AS OF 0")
	}
}

func TestPlannedRows(t *testing.T) {
	for plan, want := range map[string]int64{
		"Project [1 AS 1#1], Statistics(sizeInBytes=1212.0 B, rowCount=101, ColumnStat: N/A)\n+- Filter, Statistics(sizeInBytes=4.0 KiB, rowCount=7)": 101,
		"Union, Statistics(sizeInBytes=118.4 KiB, rowCount=1.01E+4, ColumnStat: N/A)":                                                                 10100,
		"LocalRelation <empty>, Statistics(sizeInBytes=0.0 B, rowCount=0)":                                                                            0,
		"Join, Statistics(sizeInBytes=1.0E+40 B, rowCount=1.00E+30)":                                                                                  math.MaxInt64,
	} {
		got, err := plannedRows(plan)
		require.NoError(t, err, plan)
		require.Equal(t, want, got, plan)
	}
	for _, plan := range []string{
		"",
		"Project, Statistics(sizeInBytes=28.8 MiB, ColumnStat: N/A)\n+- LocalLimit, Statistics(sizeInBytes=1.0 B, rowCount=1)",
	} {
		_, err := plannedRows(plan)
		require.Error(t, err, plan)
	}
}
