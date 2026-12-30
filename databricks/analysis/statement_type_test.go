package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

func TestStatementTypes(t *testing.T) {
	const unnamed = analysis.StatementTypeUnspecified
	for statement, want := range map[string][]analysis.StatementType{
		// Reads, and what changes only the session.
		"SELECT 1":                             nil,
		"WITH c AS (SELECT 1) SELECT * FROM c": nil,
		"SHOW TABLES":                          nil,
		"DESCRIBE t":                           nil,
		"LIST '/Volumes/a/b/c'":                nil,
		"EXPLAIN DELETE FROM t":                nil,
		"USE SCHEMA s":                         nil,
		"SET x = 1":                            nil,
		"DECLARE v INT":                        nil,
		"COMMIT":                               nil,

		"INSERT INTO t SELECT 1":                                     {analysis.Insert},
		"INSERT OVERWRITE t SELECT 1":                                {analysis.Insert},
		"WITH c AS (SELECT 1) INSERT INTO t SELECT * FROM c":         {analysis.Insert},
		"FROM s INSERT INTO t SELECT * INSERT INTO u SELECT *":       {analysis.Insert},
		"UPDATE t SET a = 1":                                         {analysis.Update},
		"DELETE FROM t":                                              {analysis.Delete},
		"MERGE INTO t USING s ON t.a = s.a WHEN MATCHED THEN DELETE": {analysis.Merge},
		"TRUNCATE TABLE t":                                           {analysis.Truncate},
		"COPY INTO t FROM '/Volumes/a/b/c' FILEFORMAT = CSV":         {analysis.Insert},

		// A write that may add columns.
		"COPY INTO t FROM '/Volumes/a/b/c' FILEFORMAT = CSV COPY_OPTIONS ('force' = 'true', 'mergeSchema' = 'true')":                        {analysis.Insert, analysis.AlterTable},
		"COPY INTO t FROM 'x' FILEFORMAT = CSV COPY_OPTIONS ('a' = 'b' 'c', 'merge' \"Schema\" = 'tr' 'UE')":                                {analysis.Insert, analysis.AlterTable},
		"COPY INTO t FROM 'x' FILEFORMAT = CSV COPY_OPTIONS ('mergeSchema' = :m)":                                                           {analysis.Insert, analysis.AlterTable},
		"COPY INTO t FROM 'x' FILEFORMAT = CSV COPY_OPTIONS ('force' = :m, 'mergeSchema' = 'false')":                                        {analysis.Insert},
		"COPY INTO t FROM '/Volumes/a/b/c' FILEFORMAT = CSV FORMAT_OPTIONS ('mergeSchema' = 'true') COPY_OPTIONS ('mergeSchema' = 'false')": {analysis.Insert},
		"INSERT WITH SCHEMA EVOLUTION INTO t SELECT 1":                                                                                      {analysis.Insert, analysis.AlterTable},
		"MERGE WITH SCHEMA EVOLUTION INTO t USING s ON t.a = s.a WHEN MATCHED THEN DELETE":                                                  {analysis.Merge, analysis.AlterTable},

		"CREATE CATALOG c":                           {analysis.CreateDatabase},
		"ALTER CATALOG c OWNER TO a":                 {analysis.AlterDatabase},
		"DROP CATALOG c CASCADE":                     {analysis.DropDatabase},
		"CREATE DATABASE s":                          {analysis.CreateSchema},
		"DROP SCHEMA s":                              {analysis.DropSchema},
		"ALTER SCHEMA s OWNER TO a":                  {unnamed},
		"CREATE TABLE t (a INT)":                     {analysis.CreateTable},
		"CREATE TABLE t LIKE u":                      {analysis.CreateTable},
		"CREATE OR REPLACE TABLE t AS SELECT 1 AS a": {analysis.CreateTable},
		"ALTER TABLE t RENAME TO u":                  {analysis.AlterTable},
		"DROP TABLE t":                               {analysis.DropTable},
		"CREATE VIEW v AS SELECT 1 AS a":             {analysis.CreateView},
		"ALTER VIEW v RENAME TO w":                   {analysis.AlterView},
		"DROP VIEW v":                                {analysis.DropView},
		"CREATE FUNCTION f() RETURNS INT RETURN 1":   {analysis.CreateFunction},
		"DROP FUNCTION f":                            {analysis.DropFunction},
		"DROP PROCEDURE p":                           {analysis.DropProcedure},
		"COMMENT ON TABLE t IS 'x'":                  {analysis.Comment},
		"CREATE VOLUME v":                            {unnamed},
		"GRANT SELECT ON TABLE t TO a":               {unnamed},
		"OPTIMIZE t":                                 {unnamed},
		"RESTORE TABLE t TO VERSION AS OF 1":         {analysis.AlterTable},

		"CALL p()":                         {analysis.Execute},
		"EXECUTE IMMEDIATE 'DROP TABLE t'": {analysis.Execute},

		// A script does what the statements in it do.
		"BEGIN END":                      nil,
		"BEGIN SELECT 1; SET x = 1; END": nil,
		"BEGIN INSERT INTO t SELECT 1; INSERT INTO u SELECT 1; DELETE FROM t; END": {analysis.Insert, analysis.Delete},
		"BEGIN INSERT INTO t SELECT 1; OPTIMIZE t; END":                            {analysis.Insert, unnamed},
		`BEGIN
			DECLARE EXIT HANDLER FOR SQLEXCEPTION BEGIN TRUNCATE TABLE log; END;
			IF a > 1 THEN DROP TABLE t; ELSEIF a > 2 THEN DROP VIEW v; ELSE CALL p(); END IF;
			CASE WHEN true THEN UPDATE t SET a = 1; ELSE DELETE FROM t; END CASE;
			l: WHILE true DO INSERT INTO t SELECT 1; END WHILE l;
			REPEAT CREATE TABLE a (b INT); UNTIL true END REPEAT;
			LOOP ALTER TABLE t ADD COLUMN c INT; END LOOP;
			FOR r AS SELECT 1 DO DROP SCHEMA s; END FOR;
			n: BEGIN EXECUTE IMMEDIATE 'x'; DROP FUNCTION f; END n;
		END`: {
			analysis.Truncate, analysis.DropTable, analysis.DropView, analysis.Execute, analysis.Update, analysis.Delete,
			analysis.Insert, analysis.CreateTable, analysis.AlterTable, analysis.DropSchema, analysis.DropFunction,
		},
		"BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION DROP TABLE t; SELECT 1; END": {analysis.DropTable},
		// The body of a procedure runs when it is called.
		"CREATE PROCEDURE p() SQL SECURITY INVOKER AS BEGIN DROP TABLE t; END":                                               {analysis.CreateProcedure},
		"BEGIN DELETE FROM t; CREATE PROCEDURE p() SQL SECURITY INVOKER AS BEGIN DROP TABLE t; END; UPDATE t SET a = 1; END": {analysis.Delete, analysis.CreateProcedure, analysis.Update},
	} {
		parsed, err := Engine.Parse(statement)
		require.NoError(t, err, statement)
		require.Len(t, parsed, 1, statement)
		require.Equal(t, want, Engine.StatementTypes(parsed[0]), statement)
	}
}

func TestParse(t *testing.T) {
	const script = "-- first\nSELECT 1;\n;\nBEGIN\n  DROP TABLE t;\nEND;\n"
	parsed, err := Engine.Parse(script)
	require.NoError(t, err)
	require.Len(t, parsed, 2)
	for _, statement := range parsed {
		require.Equal(t, script[statement.Start:statement.End], statement.Text)
	}
	loc := parsed[1].Node.(*parser.ParsedStmt).Body[0].Loc
	require.Equal(t, "DROP TABLE t", parsed[1].Text[loc.Start:loc.End])

	parsed, err = Engine.Parse(" ; -- nothing\n")
	require.NoError(t, err)
	require.Empty(t, parsed)

	for script, want := range map[string]analysis.Position{
		"SELECT 1;\nSELECT 'é' FROM t)": {Line: 2, Column: 18},
		"SELECT 1;\nSELECT 'open":       {Line: 2, Column: 8},
	} {
		_, err = Engine.Parse(script)
		var syntaxErr *analysis.SyntaxError
		require.ErrorAs(t, err, &syntaxErr, script)
		require.Equal(t, want, syntaxErr.Position, "%s: %s", script, syntaxErr.Message)
	}
}
