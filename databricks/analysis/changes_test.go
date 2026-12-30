package analysis

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
)

func extractChanges(t *testing.T, request analysis.ChangeRequest) *analysis.Changes {
	t.Helper()
	statements, err := Engine.Parse(request.Script)
	require.NoError(t, err, request.Script)
	changes, err := Engine.ExtractChanges(request, statements)
	require.NoError(t, err, request.Script)
	return changes
}

func TestChangedResources(t *testing.T) {
	written := func(database, schema, table string) analysis.ChangedResource {
		return analysis.ChangedResource{Database: database, Schema: schema, Table: table}
	}
	affected := func(database, schema, table string) analysis.ChangedResource {
		return analysis.ChangedResource{Database: database, Schema: schema, Table: table, AffectsData: true}
	}
	in := func(database string) analysis.ChangedResource {
		return analysis.ChangedResource{Database: database, DatabaseOnly: true}
	}
	for script, want := range map[string][]analysis.ChangedResource{
		"SELECT * FROM t":            nil,
		"EXPLAIN DELETE FROM t":      nil,
		"DECLARE v INT; SHOW TABLES": nil,

		// Tables.
		"CREATE TABLE T (a INT)":                              {written("Main", "default", "t")},
		"CREATE TABLE t AS SELECT * FROM u":                   {written("Main", "default", "t")},
		"CREATE TABLE s.t LIKE u":                             {written("Main", "s", "t")},
		"CREATE OR REPLACE TABLE t AS SELECT 1":               {affected("Main", "default", "t")},
		"ALTER TABLE MAIN.S.`My T` ADD COLUMN b INT":          {affected("Main", "s", "my t")},
		"ALTER TABLE Other.s.t DROP COLUMN b":                 {affected("other", "s", "t")},
		"DROP TABLE IF EXISTS s.t":                            {affected("Main", "s", "t")},
		"TRUNCATE TABLE t":                                    {affected("Main", "default", "t")},
		"RESTORE TABLE t TO VERSION AS OF 1":                  {affected("Main", "default", "t")},
		"CREATE STREAMING TABLE t AS SELECT * FROM u":         {written("Main", "default", "t")},
		"UNDROP TABLE s.t":                                    {written("Main", "s", "t")},
		"COMMENT ON TABLE t IS 'x'":                           {written("Main", "default", "t")},
		"COMMENT ON COLUMN s.t.c IS 'x'":                      {written("Main", "s", "t")},
		"SET TAG ON TABLE t k = v":                            {written("Main", "default", "t")},
		"OPTIMIZE t":                                          {written("Main", "default", "t")},
		"VACUUM s.t":                                          {written("Main", "s", "t")},
		"CREATE BLOOMFILTER INDEX ON TABLE t FOR COLUMNS (a)": {written("Main", "default", "t")},
		"DELETE FROM IDENTIFIER('s.t')":                       nil,
		"DELETE FROM delta.`/Volumes/a/b/c`":                  nil,

		// Rows.
		"INSERT INTO t SELECT * FROM u":                                             {written("Main", "default", "t")},
		"INSERT INTO t TABLE u":                                                     {written("Main", "default", "t")},
		"UPDATE s.t x SET a = 1":                                                    {written("Main", "s", "t")},
		"DELETE FROM t WHERE a IN (SELECT a FROM u)":                                {written("Main", "default", "t")},
		"MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE":                {written("Main", "default", "t")},
		"WITH c AS (SELECT 1) INSERT INTO t SELECT * FROM c":                        {written("Main", "default", "t")},
		"COPY INTO t FROM '/Volumes/a/b/c' FILEFORMAT = CSV":                        {written("Main", "default", "t")},
		"FROM u INSERT INTO t SELECT a INSERT OVERWRITE s.v SELECT b":               {written("Main", "default", "t"), written("Main", "s", "v")},
		"INSERT OVERWRITE DIRECTORY '/Volumes/a/b/c' USING parquet SELECT * FROM t": nil,

		// What is no table counts for its catalog, once the script names one.
		"CREATE VIEW v AS SELECT * FROM t":            nil,
		"CREATE VIEW s.v AS SELECT 1":                 nil,
		"CREATE VIEW Main.s.v AS SELECT 1":            {in("Main")},
		"DROP VIEW other.s.v":                         {in("other")},
		"CREATE MATERIALIZED VIEW c.s.v AS SELECT 1":  {in("c")},
		"DROP FUNCTION c.s.f":                         {in("c")},
		"DROP PROCEDURE c.s.p":                        {in("c")},
		"DROP VOLUME c.s.v":                           {in("c")},
		"CREATE SCHEMA s":                             nil,
		"DROP SCHEMA c.s CASCADE":                     {in("c")},
		"DROP CATALOG c CASCADE":                      {in("c")},
		"COMMENT ON CATALOG c IS 'x'":                 {in("c")},
		"DROP SHARE c":                                nil,
		"USE CATALOG c; CREATE VIEW v AS SELECT 1":    {in("c")},
		"USE CATALOG main; CREATE VIEW v AS SELECT 1": nil,

		// Where names are looked up.
		"USE s; DROP TABLE t; USE CATALOG C; DROP TABLE t; USE x; DROP TABLE t; DROP TABLE y.t": {
			affected("Main", "s", "t"), affected("c", "default", "t"), affected("c", "x", "t"), affected("c", "y", "t"),
		},
		"USE c.s; DROP TABLE t; SET CATALOG MAIN; DROP TABLE t": {affected("c", "s", "t"), affected("Main", "default", "t")},
		"USE CATALOG 'Ot' \"her\"; DROP TABLE t; SET CATALOG 'a-b'; DROP TABLE t; USE CATALOG :c; DROP TABLE t": {
			affected("other", "default", "t"), affected("a-b", "default", "t"),
		},
		"CREATE CATALOG 'c'":                                  {in("c")},
		"DROP CATALOG 'a-b'":                                  {in("a-b")},
		"REFRESH STREAMING TABLE Other.s.t FULL SYNC":         {written("other", "s", "t")},
		"REFRESH TABLE s.t":                                   {written("Main", "s", "t")},
		"REFRESH FOREIGN TABLE c.s.t":                         {written("c", "s", "t")},
		"REFRESH FOREIGN SCHEMA c.s":                          {in("c")},
		"REFRESH MATERIALIZED VIEW other.s.v FULL":            {in("other")},
		"REFRESH '/Volumes/a/b/c'; REFRESH FUNCTION c.s.f":    nil,
		"USE IDENTIFIER(:s); DROP TABLE t; DROP TABLE a.b.t":  {affected("a", "b", "t")},
		"BEGIN USE s; IF TRUE THEN DROP TABLE t; END IF; END": {affected("Main", "s", "t")},
		"BEGIN IF a THEN USE CATALOG c; END IF; DROP TABLE t; DROP TABLE s.t; DROP TABLE a.b.t; USE CATALOG d; DROP TABLE t; END": {
			affected("a", "b", "t"), affected("d", "default", "t"),
		},
		"BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION USE s; DROP TABLE t; END": nil,
		"BEGIN BEGIN USE s; END; DROP TABLE t; END; DROP TABLE u":              {affected("Main", "s", "t"), affected("Main", "s", "u")},

		// A new name is looked up like any other.
		"ALTER TABLE a.s.t RENAME TO a.s.`U v`":                       {affected("a", "s", "t"), written("a", "s", "u v")},
		"USE x; ALTER TABLE s.t RENAME TO u":                          {affected("Main", "s", "t"), written("Main", "x", "u")},
		"ALTER TABLE t RENAME COLUMN a TO b":                          {affected("Main", "default", "t")},
		"ALTER TABLE t PARTITION (a = 1) RENAME TO PARTITION (a = 2)": {affected("Main", "default", "t")},

		// A temporary table hides one of the catalog.
		"CREATE TEMP TABLE f (a INT); CREATE TEMPORARY FUNCTION f() RETURN 1; DROP TABLE f": nil,
		"CREATE TEMPORARY TABLE t (a INT); INSERT INTO t VALUES (1); INSERT INTO s.t VALUES (1); DROP TEMPORARY TABLE t; DROP TABLE t": {
			written("Main", "s", "t"), affected("Main", "default", "t"),
		},
		"USE CATALOG c; CREATE TEMP VIEW v AS SELECT 1; CREATE TEMPORARY FUNCTION f() RETURN 1; CREATE TEMP VIEW w USING csv; DROP TABLE f": {
			affected("c", "default", "f"),
		},
	} {
		changes := extractChanges(t, analysis.ChangeRequest{DefaultDatabase: "Main", Script: script})
		assert.Equal(t, want, changes.Resources, script)
	}
}

func TestChangedRows(t *testing.T) {
	type rows struct {
		dml, inserted int
		statements    []string
	}
	for script, want := range map[string]rows{
		"SELECT 1; DROP TABLE t; TRUNCATE TABLE t":                {},
		"INSERT INTO t VALUES (1), (2); INSERT INTO t VALUES (3)": {inserted: 3},
		"INSERT INTO t (a) (VALUES (1), (2))":                     {dml: 1, statements: []string{"INSERT INTO t (a) (VALUES (1), (2))"}},
		"INSERT INTO t VALUES (1), (2) LIMIT 1":                   {dml: 1, statements: []string{"INSERT INTO t VALUES (1), (2) LIMIT 1"}},
		"INSERT OVERWRITE t VALUES (1)":                           {dml: 1, statements: []string{"INSERT OVERWRITE t VALUES (1)"}},
		"INSERT OVERWRITE t PARTITION (a = 1) VALUES (1)":         {inserted: 1},
		"/* c */ DELETE FROM t; -- d":                             {dml: 1, statements: []string{"DELETE FROM t"}},
		"USE s; UPDATE t SET a = 1; USE CATALOG `a``b`; DELETE FROM t; USE workspace.default; DELETE FROM u": {dml: 3, statements: []string{
			"USE `main`.`s`;\nUPDATE t SET a = 1", "USE `a``b`.`default`;\nDELETE FROM t", "USE `workspace`.`default`;\nDELETE FROM u",
		}},
		"USE s; USE main.default; DELETE FROM t":                                                           {dml: 1, statements: []string{"DELETE FROM t"}},
		"USE IDENTIFIER(:s); DELETE FROM t":                                                                {dml: 1},
		"FROM u INSERT INTO t SELECT a INSERT INTO v SELECT b":                                             {dml: 2},
		"FROM u INSERT OVERWRITE DIRECTORY '/Volumes/a/b/c' USING parquet SELECT a INSERT INTO v SELECT b": {dml: 1},
		"FROM u INSERT OVERWRITE t SELECT 1 INSERT INTO v SELECT 1":                                        {dml: 2},
		"COPY INTO t FROM '/Volumes/a/b/c' FILEFORMAT = CSV":                                               {dml: 1},
		"BEGIN INSERT INTO t VALUES (1); DELETE FROM t WHERE a = 1; END":                                   {dml: 1, inserted: 1, statements: []string{"DELETE FROM t WHERE a = 1"}},
		"BEGIN DECLARE c INT DEFAULT 5; DELETE FROM t WHERE a < c; END; DELETE FROM t":                     {dml: 2, statements: []string{"DELETE FROM t"}},
		"BEGIN BEGIN DECLARE c INT; DELETE FROM t WHERE a < c; END; DELETE FROM t; END":                    {dml: 2, statements: []string{"DELETE FROM t"}},
		"BEGIN FOR x AS SELECT 1 AS a DO DELETE FROM t WHERE b = x.a; END FOR; DELETE FROM t; END":         {dml: 2, statements: []string{"DELETE FROM t"}},
		"DELETE FROM t; DECLARE c INT DEFAULT 5; DELETE FROM t WHERE a < c":                                {dml: 2, statements: []string{"DELETE FROM t"}},
		"CREATE TEMPORARY TABLE Tmp AS SELECT 1 AS id; INSERT INTO t SELECT * FROM tmp; DELETE FROM tmp; DELETE FROM u; DROP TEMPORARY TABLE tmp; INSERT INTO t SELECT * FROM tmp": {
			dml: 4, statements: []string{"DELETE FROM u", "INSERT INTO t SELECT * FROM tmp"},
		},
		"CREATE TEMP VIEW `a b``` AS SELECT 1 AS id; DELETE FROM t WHERE id IN (TABLE `A b```); DELETE FROM u":                                 {dml: 2, statements: []string{"DELETE FROM u"}},
		"CREATE TEMPORARY FUNCTION f() RETURN 1; UPDATE t SET a = 1 WHERE b = F(); DELETE FROM u":                                              {dml: 2, statements: []string{"DELETE FROM u"}},
		"CREATE TEMPORARY TABLE tmp AS SELECT 1 AS id; BEGIN IF a THEN DROP TEMPORARY TABLE tmp; END IF; INSERT INTO t SELECT * FROM tmp; END": {dml: 1},
		"CREATE TEMPORARY TABLE tmp AS SELECT 1 AS id; BEGIN DROP TEMPORARY TABLE tmp; INSERT INTO t SELECT * FROM tmp; END":                   {dml: 1, statements: []string{"INSERT INTO t SELECT * FROM tmp"}},
		"CREATE TEMPORARY FUNCTION f() RETURN 1; DROP TEMPORARY TABLE IF EXISTS f; DELETE FROM t WHERE a = f()":                                {dml: 1},
		"INSERT INTO t VALUES (1), (2), (3) |> TABLESAMPLE (0 PERCENT)":                                                                        {dml: 1, statements: []string{"INSERT INTO t VALUES (1), (2), (3) |> TABLESAMPLE (0 PERCENT)"}},
		"INSERT INTO t VALUES (1), (2) |> WHERE col1 > 1":                                                                                      {dml: 1, statements: []string{"INSERT INTO t VALUES (1), (2) |> WHERE col1 > 1"}},
		"INSERT INTO t VALUES (1), (2) AS x (a)":                                                                                               {inserted: 2},
		"BEGIN CREATE TEMP VIEW v AS SELECT 1 AS id; MERGE INTO t USING v ON t.id = v.id WHEN MATCHED THEN DELETE; END":                        {dml: 1},
		"WITH c AS (SELECT 1) DELETE FROM t WHERE a IN (SELECT * FROM c)":                                                                      {dml: 1, statements: []string{"WITH c AS (SELECT 1) DELETE FROM t WHERE a IN (SELECT * FROM c)"}},
	} {
		changes := extractChanges(t, analysis.ChangeRequest{DefaultDatabase: "main", Script: script})
		got := rows{dml: changes.DMLCount, inserted: changes.InsertCount}
		for _, statement := range changes.DMLStatements {
			got.statements = append(got.statements, statement.Text)
		}
		assert.Equal(t, want, got, script)
	}

	changes := extractChanges(t, analysis.ChangeRequest{DefaultDatabase: "main", DefaultSchema: "s", Script: "DELETE FROM t WHERE a = 'x''y' AND b > 1.5; DELETE  FROM t WHERE a = \"z\" AND b > 2 -- c"})
	require.Len(t, changes.DMLStatements, 2)
	require.Equal(t, "USE `main` . `s` ; DELETE FROM t WHERE a = ? AND b > ?", changes.DMLStatements[1].Shape)
	require.Equal(t, "USE `main`.`s`;\nDELETE  FROM t WHERE a = \"z\" AND b > 2", changes.DMLStatements[1].Text)
}

func TestAffectedRowsQuery(t *testing.T) {
	for statement, want := range map[string]AffectedRows{
		"DELETE FROM t":                                                     {Query: "SELECT 1 FROM t"},
		"DELETE FROM a.t AS x WHERE x.b = 1;":                               {Query: "SELECT 1 FROM a.t AS x WHERE x.b = 1"},
		"USE `a``b`.`s`;\nUPDATE t x SET a = 1, b = 2 WHERE c":              {Catalog: "a`b", Schema: "s", Query: "SELECT 1 FROM t x WHERE c"},
		"INSERT INTO t (a) SELECT 1 LIMIT 5":                                {Query: "SELECT 1 FROM (SELECT 1 LIMIT 5)"},
		"INSERT INTO t TABLE u":                                             {Query: "SELECT 1 FROM (TABLE u)"},
		"INSERT INTO t WITH c AS (SELECT 1) SELECT * FROM c":                {Query: "SELECT 1 FROM (WITH c AS (SELECT 1) SELECT * FROM c)"},
		"WITH c AS (SELECT 1) INSERT INTO t SELECT * FROM c":                {Query: "WITH c AS (SELECT 1) SELECT 1 FROM (SELECT * FROM c)"},
		"INSERT OVERWRITE TABLE t SELECT 1":                                 {Query: "SELECT 1 FROM (SELECT 1) UNION ALL SELECT 1 FROM t"},
		"INSERT OVERWRITE t PARTITION (a) SELECT 1":                         {Query: "SELECT 1 FROM (SELECT 1)"},
		"INSERT INTO t REPLACE WHERE a > 1 SELECT 1":                        {Query: "SELECT 1 FROM (SELECT 1) UNION ALL SELECT 1 FROM t WHERE a > 1"},
		"INSERT INTO t REPLACE USING (a) SELECT 1 AS a":                     {Query: "SELECT 1 FROM (SELECT 1 AS a)"},
		"INSERT INTO t x REPLACE ON x.a = s.a (SELECT 1 AS a) s":            {Query: "SELECT 1 FROM ((SELECT 1 AS a))"},
		"MERGE INTO t USING s.u AS u ON t.a = u.a WHEN MATCHED THEN DELETE": {Query: "SELECT 1 FROM t LEFT SEMI JOIN s.u AS u ON t.a = u.a"},
		"WITH c AS (SELECT 1 AS a) MERGE INTO t x USING (TABLE c) AS s ON x.a = s.a WHEN MATCHED AND b THEN UPDATE SET * WHEN NOT MATCHED THEN INSERT *": {Query: "WITH c AS (SELECT 1 AS a) SELECT 1 FROM (TABLE c) UNION ALL SELECT 1 FROM t x LEFT SEMI JOIN (TABLE c) AS s ON x.a = s.a"},
		"MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT *":                                                                               {Query: "SELECT 1 FROM u"},
		"MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE WHEN NOT MATCHED BY SOURCE THEN DELETE":                                              {Query: "SELECT 1 FROM t"},
		"MERGE INTO t x USING (SELECT 1 AS a) ON true WHEN NOT MATCHED BY SOURCE THEN DELETE":                                                            {Query: "SELECT 1 FROM t x"},
	} {
		got, err := AffectedRowsQuery(statement)
		require.NoError(t, err, statement)
		assert.Equal(t, want, got, statement)
	}
	for _, statement := range []string{"", "SELECT 1", "DELETE FROM", "DELETE FROM t; DELETE FROM t", "USE s; DELETE FROM t", "COPY INTO t FROM '/a' FILEFORMAT = CSV"} {
		_, err := AffectedRowsQuery(statement)
		require.Error(t, err, statement)
	}
}
