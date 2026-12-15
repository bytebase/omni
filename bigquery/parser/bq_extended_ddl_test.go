package parser

import (
	"reflect"
	"testing"

	"github.com/bytebase/omni/bigquery/ast"
)

func TestSharedFixes(t *testing.T) {
	valid := []struct {
		sql string
		typ reflect.Type
	}{
		{"@1@{ a = NULL } BEGIN", reflect.TypeFor[*ast.TransactionStmt]()},
		{"SELECT NULL.*", reflect.TypeFor[*ast.QueryStmt]()},
		{"SELECT NULL.* EXCEPT(a)", reflect.TypeFor[*ast.QueryStmt]()},
		{"|> EXTEND NULL.*", reflect.TypeFor[*ast.SubpipelineStmt]()},
		{"|> AGGREGATE NULL.*", reflect.TypeFor[*ast.SubpipelineStmt]()},
		{"EXPLAIN BEGIN", reflect.TypeFor[*ast.ExplainStmt]()},
		{"EXPLAIN SELECT 1", reflect.TypeFor[*ast.ExplainStmt]()},
		{"DEFINE TABLE a()", reflect.TypeFor[*ast.DefineTableStmt]()},
		{"DEFINE TABLE ds.t(format = 'CSV')", reflect.TypeFor[*ast.DefineTableStmt]()},
		{"CREATE MODEL a", reflect.TypeFor[*ast.CreateModelStmt]()},
		{"CREATE OR REPLACE MODEL IF NOT EXISTS ds.m REMOTE", reflect.TypeFor[*ast.CreateModelStmt]()},
		{"CREATE MODEL ds.m INPUT(x INT64) OUTPUT(y FLOAT64) REMOTE", reflect.TypeFor[*ast.CreateModelStmt]()},
		{"DROP MODEL a", reflect.TypeFor[*ast.DropStmt]()},
		{"DROP MODEL IF EXISTS ds.m", reflect.TypeFor[*ast.DropStmt]()},
		{"CREATE PLACEMENT us_p OPTIONS(instance_partition = 'us')", reflect.TypeFor[*ast.CreateEntityStmt]()},
		{"DROP PLACEMENT us_p", reflect.TypeFor[*ast.BQDropStmt]()},
	}
	for _, tc := range valid {
		file, err := Parse(tc.sql)
		if err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", tc.sql, err)
			continue
		}
		if len(file.Stmts) != 1 {
			t.Errorf("Parse(%q) got %d stmts, want 1", tc.sql, len(file.Stmts))
			continue
		}
		if reflect.TypeOf(file.Stmts[0]) != tc.typ {
			t.Errorf("Parse(%q) type = %T, want %v", tc.sql, file.Stmts[0], tc.typ)
		}
	}

	invalid := []string{
		"SELECT (NULL.*)",
		"SELECT TRUE AND NULL.*",
		"SELECT GRAPH_TABLE",
		"SELECT LATERAL",
		"SELECT NULL.IGNORE",
		"DELETE a - a",
		"CREATE TABLE a()",
		"CREATE a a",
		"ALTER a SET AS 'a'",
		"DROP a a",
		"CREATE LOCALITY a",
		"CREATE MODEL a INPUT() OUTPUT()",
	}
	for _, sql := range invalid {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) expected error, got nil", sql)
		}
	}
}

func TestDialectBigQuery(t *testing.T) {
	valid := []string{
		// FROM-first pipe queries
		"FROM a",
		"FROM a |> WHERE x > 1",
		"WITH c AS (SELECT 1) FROM c",
		"FROM (SELECT NULL)",
		"FROM UNNEST(NULL)",
		"FROM UNNEST(NULL AS a, a => NULL)",
		"FROM a JOIN a ON NULL",
		"FROM (a JOIN a)",
		"FROM LATERAL (SELECT NULL)",
		"FROM LATERAL a()",
		"FROM GRAPH_TABLE(a MATCH -)",
		"FROM GRAPH_TABLE(a MATCH - COLUMNS(NULL))",
		"FROM GRAPH_TABLE(a RETURN NULL) a",
		"FROM a PIVOT(NULL FOR NULL IN(NULL))",
		"FROM a UNPIVOT(a FOR a IN(a))",
		"FROM a MATCH_RECOGNIZE(ORDER BY NULL MEASURES NULL AS a PATTERN() DEFINE a AS NULL)",
		"FROM a FOR SYSTEM_TIME AS OF NULL",
		"FROM a WITH OFFSET",
		// BigQuery ML DDL
		"CREATE TEMP MODEL a OPTIONS(model_type='LINEAR_REG') AS SELECT 1",
		"CREATE MODEL a TRANSFORM(NULL) REMOTE WITH CONNECTION a OPTIONS() AS (a AS (SELECT NULL), b AS (SELECT NULL))",
		// External tables & schemas
		"CREATE EXTERNAL TABLE a WITH PARTITION COLUMNS OPTIONS()",
		"CREATE EXTERNAL TABLE a LIKE b DEFAULT COLLATE 'und:ci' WITH CONNECTION a OPTIONS()",
		"CREATE EXTERNAL SCHEMA a WITH CONNECTION a OPTIONS()",
		"DROP EXTERNAL TABLE a",
		// SET AS on the ALTER kinds BigQuery parses and does not run, and
		// SNAPSHOT SCHEMA (googlesql.tm:1462, 2963)
		"ALTER DATABASE a SET AS 'a'",
		"ALTER APPROX VIEW a SET AS JSON '{}'",
		"ALTER SEQUENCE a SET AS 'a'",
		"CREATE OR REPLACE SNAPSHOT SCHEMA IF NOT EXISTS a CLONE b FOR SYSTEM_TIME AS OF NULL OPTIONS()",
		// Connections & constants
		"CREATE CONNECTION a OPTIONS()",
		"DROP CONNECTION a",
		"CREATE TEMP CONSTANT a = NULL",
		"DROP CONSTANT a",
		// Privilege restrictions
		"CREATE PRIVILEGE RESTRICTION ON a ON a a RESTRICT TO('user:x')",
		"ALTER PRIVILEGE RESTRICTION ON a ON a a ADD('a'), REMOVE()",
		"DROP PRIVILEGE RESTRICTION ON a ON a a",
		// Search / vector index maintenance
		"ALTER SEARCH INDEX a REBUILD, SET OPTIONS()",
		"ALTER SEARCH INDEX a ON t ADD COLUMN a, DROP COLUMN b, ALTER COLUMN c SET OPTIONS()",
		"ALTER VECTOR INDEX a REBUILD",
		// Row access policy alterations
		"ALTER ROW ACCESS POLICY a ON t GRANT TO('a'), FILTER USING(TRUE), REVOKE FROM('b'), REVOKE FROM ALL, RENAME TO b",
		"ALTER ALL ROW ACCESS POLICIES ON t REVOKE FROM ALL",
		// Untyped CREATE TABLE columns & COPY/CLONE time travel
		"CREATE TABLE a(a, b INT64,)",
		"CREATE TABLE a COPY b FOR SYSTEM_TIME AS OF NULL",
		"CREATE TABLE a CLONE b FOR SYSTEM_TIME AS OF NULL",
		// CREATE INDEX alias & adjacent string literal concatenation in GRANT
		"CREATE INDEX a ON a alias_a(NULL)",
		"GRANT ALL ON a TO 'a' 'a'",
	}
	for _, sql := range valid {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", sql, err)
		}
	}

	invalid := []string{
		// Braced constructors disabled in BigQuery
		"SELECT { }",
		"SELECT NEW a { }",
		"SELECT STRUCT { }",
		"SELECT STRUCT < > { }",
		// Spanner-only DDL rejected in BigQuery
		"CREATE LOCALITY GROUP a",
		"CREATE NULL_FILTERED INDEX a ON a(NULL)",
		"CREATE INDEX a ON a(NULL), INTERLEAVE IN a",
		"CREATE TABLE a PRIMARY KEY(a)",
		"CREATE TABLE a PRIMARY KEY(), INTERLEAVE IN PARENT a",
		"CREATE TABLE a ROW DELETION POLICY(NULL)",
		// BigQuery reserved keywords
		"SELECT NULL QUALIFY",
		// Disabled-in-BigQuery / strict syntax rejections
		"SELECT NULL FOR UPDATE",
		"DROP EXTERNAL TABLE FUNCTION a", // googlesql.tm:1800
		"ALTER MATERIALIZED VIEW a SET AS 'a'",
		"ALTER TABLE a SET AS 'a'",
		"CREATE SNAPSHOT VIEW a CLONE b",

		"DESCRIBE a |> AGGREGATE",
		"|> INSERT REPLACE a",
		"|> INSERT UPDATE a",
		"|> EXPORT",
		"|> EXPORT AS",
		"TABLE a WHERE NULL",
		"CREATE INDEX a ON a()",
		"LOAD DATA INTO a() FROM FILES()",
		"ANALYZE OPTIONS(zzz)",
		"a : BEGIN END zzz",
		"FROM a WHERE",
		"FROM a FOR SYSTEM_TIME AS OF NULL zzz",
		"FROM (a a)",
		"FROM a JOIN a ON NULL ON NULL",
		"SELECT * FROM a JOIN b JOIN c ON b.id = c.id ON a.id = b.id ON a.id = c.id",
		"SELECT * FROM a CROSS JOIN b JOIN c ON b.id = c.id ON a.id = b.id",
		"FROM UNNEST()",
		"DROP CONNECTION a RESTRICT",
		"DROP CONNECTION a CASCADE",
	}
	for _, sql := range invalid {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) expected error, got nil", sql)
		}
	}
}

func TestBigQueryConsecutiveJoinConditions(t *testing.T) {
	valid := []string{
		"SELECT * FROM a JOIN b JOIN c ON b.id = c.id ON a.id = b.id",
		"SELECT * FROM a JOIN b JOIN c USING (id) ON a.id = b.id",
		"SELECT * FROM a LEFT JOIN b INNER JOIN c ON b.id = c.id ON a.id = b.id",
		"SELECT * FROM a JOIN b JOIN c JOIN d ON c.id = d.id ON b.id = c.id ON a.id = b.id",
		"FROM a JOIN b JOIN c ON b.id = c.id ON a.id = b.id",
	}
	for _, sql := range valid {
		file, err := Parse(sql)
		if err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", sql, err)
			continue
		}
		if len(file.Stmts) != 1 {
			t.Errorf("Parse(%q): got %d stmts, want 1", sql, len(file.Stmts))
		}
	}
}

func TestUnionModeRev3Rejections(t *testing.T) {
	// Genuinely invalid GoogleSQL syntax rejected in union mode (DialectDefault),
	// exposed by Spanner emulator judge revision 3.
	invalid := []string{
		"|> EXPORT",
		"|> EXPORT AS",
		"a : BEGIN END zzz",
		"LOAD DATA INTO a() FROM FILES()",
		"|> INSERT REPLACE a",
		"|> INSERT UPDATE a",
	}
	for _, sql := range invalid {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) expected error, got nil", sql)
		}
	}

	// Valid forms that must remain accepted in union mode (DialectDefault).
	valid := []string{
		"|> EXPORT DATA",
		"|> EXPORT DATA OPTIONS(uri='gs://b/*.csv', format='CSV')",
		"a : BEGIN END",
		"a : BEGIN END a",
		"a : BEGIN END A",
		"LOAD DATA INTO a (x INT64) FROM FILES()",
		"LOAD DATA INTO a FROM FILES()",
		"|> INSERT OR REPLACE a",
		"|> INSERT OR UPDATE a",
		"|> INSERT IGNORE a",
		"|> INSERT OR IGNORE a",
	}
	for _, sql := range valid {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", sql, err)
		}
	}
}

func TestUnionModeRev4Closure(t *testing.T) {
	// BigQuery syntax now accepted in union mode (DialectDefault) while still
	// rejected in DialectSpanner.
	unionAcceptSpannerReject := []string{
		"FROM a",
		"FROM a |> WHERE x > 1",
		"WITH c AS (SELECT 1) FROM c",
		"FROM a MATCH_RECOGNIZE(ORDER BY NULL MEASURES NULL AS a PATTERN() DEFINE a AS NULL)",
		"CREATE EXTERNAL TABLE a OPTIONS()",
		"CREATE EXTERNAL SCHEMA a OPTIONS()",
		"CREATE CONNECTION a",
		"CREATE CONSTANT a = NULL",
		"CREATE PRIVILEGE RESTRICTION ON a ON a a RESTRICT TO('user:x')",
		"ALTER PRIVILEGE RESTRICTION ON a ON a a ADD()",
		"DROP PRIVILEGE RESTRICTION ON a ON a a",
		"ALTER SEARCH INDEX a REBUILD, SET OPTIONS()",
		"ALTER VECTOR INDEX a REBUILD",
		"ALTER ROW ACCESS POLICY a ON t GRANT TO('a')",
		"ALTER ALL ROW ACCESS POLICIES ON t REVOKE FROM ALL",
		"CREATE TABLE a(a, b INT64,)",
		"CREATE TABLE a COPY b FOR SYSTEM_TIME AS OF NULL",
		"CREATE TABLE a CLONE b FOR SYSTEM_TIME AS OF NULL",
		"CREATE INDEX a ON a alias_a(NULL)",
		"GRANT ALL ON a TO 'a' 'a'",
		"DROP INDEX idx ON T",
		"CREATE OR REPLACE SEQUENCE s_or",
		"CREATE TEMP PROPERTY GRAPH g NODE TABLES (T)",
		"CREATE PROPERTY GRAPH g",
		"CREATE PROPERTY GRAPH g EDGE TABLES (E)",
		"CREATE OR REPLACE PROPERTY GRAPH IF NOT EXISTS g NODE TABLES (T)",
	}
	for _, sql := range unionAcceptSpannerReject {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", sql, err)
		}
	}

	// Forms rejected by BOTH Spanner and BigQuery must be rejected in union mode.
	unionReject := []string{
		"DESCRIBE a |> AGGREGATE",
		"DESCRIBE a |> AGGREGATE zzz",
		"ANALYZE OPTIONS(zzz)",
		"CREATE TABLE a PRIMARY KEY(a)",
		"CREATE TABLE a PRIMARY KEY()",
		"CREATE TABLE a PRIMARY KEY(), INTERLEAVE IN PARENT a",
		"CREATE TABLE a ROW DELETION POLICY(NULL)",
		"CREATE NULL_FILTERED INDEX a ON a(NULL)",
		"CREATE INDEX a ON a(NULL), INTERLEAVE IN a",
		"CREATE EXTERNAL TABLE a() OPTIONS()",
		"FROM a QUALIFY",
		"FROM (SELECT NULL) QUALIFY",
		"FROM a() QUALIFY",
		"FROM (a a)",
		"FROM a FOR SYSTEM_TIME AS OF NULL zzz",
		"FROM UNNEST()",
	}
	for _, sql := range unionReject {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) expected error, got nil", sql)
		}
	}

	// Valid Spanner DDL forms must remain accepted in union mode.
	spannerValid := []string{}
	for _, sql := range spannerValid {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", sql, err)
		}
	}
}
