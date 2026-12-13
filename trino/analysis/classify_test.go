package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want analysis.QueryType
	}{
		// ---- SELECT family ----
		{"plain select", "SELECT 1", analysis.Select},
		{"select from table", "SELECT a FROM t", analysis.Select},
		{"with cte select", "WITH c AS (SELECT 1) SELECT * FROM c", analysis.Select},
		{"table query", "TABLE orders", analysis.Select},
		{"values query", "VALUES (1), (2)", analysis.Select},
		{"parenthesized select", "(SELECT 1)", analysis.Select},
		{"lowercase select", "select 1", analysis.Select},
		{"leading whitespace and comment", "  -- hi\n SELECT 1", analysis.Select},

		// ---- SelectInfoSchema: SELECT touching a system/info schema ----
		{"select information_schema", "SELECT * FROM information_schema.tables", analysis.SelectInfoSchema},
		{"select system schema", "SELECT * FROM system.runtime.nodes", analysis.SelectInfoSchema},
		{"select metadata schema", "SELECT * FROM metadata.foo", analysis.SelectInfoSchema},
		{"with cte over information_schema", "WITH c AS (SELECT * FROM information_schema.columns) SELECT * FROM c", analysis.SelectInfoSchema},

		// ---- SHOW / DESCRIBE family → SelectInfoSchema ----
		{"show tables", "SHOW TABLES", analysis.SelectInfoSchema},
		{"show schemas", "SHOW SCHEMAS", analysis.SelectInfoSchema},
		{"show columns", "SHOW COLUMNS FROM t", analysis.SelectInfoSchema},
		{"show catalogs", "SHOW CATALOGS", analysis.SelectInfoSchema},
		{"describe", "DESCRIBE t", analysis.SelectInfoSchema},
		{"desc", "DESC t", analysis.SelectInfoSchema},

		// ---- EXPLAIN family ----
		{"explain select", "EXPLAIN SELECT 1", analysis.Explain},
		{"explain analyze select", "EXPLAIN ANALYZE SELECT a FROM t", analysis.Explain},

		// ---- DML ----
		{"insert", "INSERT INTO t VALUES (1)", analysis.DML},
		{"insert select", "INSERT INTO t SELECT * FROM s", analysis.DML},
		{"update", "UPDATE t SET a = 1", analysis.DML},
		{"delete", "DELETE FROM t WHERE a = 1", analysis.DML},
		{"merge", "MERGE INTO t USING s ON t.id = s.id WHEN MATCHED THEN DELETE", analysis.DML},
		{"truncate", "TRUNCATE TABLE t", analysis.DML},
		{"call", "CALL system.runtime.kill_query('x')", analysis.DML},

		// ---- DDL ----
		{"create table", "CREATE TABLE t (id INT)", analysis.DDL},
		{"create table as", "CREATE TABLE t AS SELECT 1", analysis.DDL},
		{"create view", "CREATE VIEW v AS SELECT 1", analysis.DDL},
		{"create schema", "CREATE SCHEMA s", analysis.DDL},
		{"alter table", "ALTER TABLE t ADD COLUMN c INT", analysis.DDL},
		{"drop table", "DROP TABLE t", analysis.DDL},
		{"drop view", "DROP VIEW v", analysis.DDL},
		{"drop schema", "DROP SCHEMA s", analysis.DDL},
		{"comment on", "COMMENT ON TABLE t IS 'x'", analysis.DDL},
		{"analyze", "ANALYZE t", analysis.DDL},
		{"grant", "GRANT SELECT ON t TO u", analysis.DDL},
		{"revoke", "REVOKE SELECT ON t FROM u", analysis.DDL},
		{"deny", "DENY SELECT ON t TO u", analysis.DDL},
		{"create role", "CREATE ROLE r", analysis.DDL},
		{"drop role", "DROP ROLE r", analysis.DDL},
		{"refresh materialized view", "REFRESH MATERIALIZED VIEW mv", analysis.DDL},

		// ---- Session / admin: read-only-ish, classified Select per legacy ----
		{"set session", "SET SESSION x = 1", analysis.Select},
		{"reset session", "RESET SESSION x", analysis.Select},

		// ---- Unknown / empty ----
		{"empty", "", analysis.QueryTypeUnknown},
		{"whitespace only", "   \n  ", analysis.QueryTypeUnknown},
		{"comment only", "-- just a comment", analysis.QueryTypeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classify(tt.sql)
			if got != tt.want {
				t.Errorf("Classify(%q) = %v, want %v", tt.sql, got, tt.want)
			}
		})
	}
}

func TestQueryType_String(t *testing.T) {
	tests := []struct {
		qt   analysis.QueryType
		want string
	}{
		{analysis.Select, "SELECT"},
		{analysis.SelectInfoSchema, "SELECT_INFO_SCHEMA"},
		{analysis.Explain, "EXPLAIN"},
		{analysis.DML, "DML"},
		{analysis.DDL, "DDL"},
		{analysis.QueryTypeUnknown, "UNKNOWN"},
	}
	for _, tt := range tests {
		if got := tt.qt.String(); got != tt.want {
			t.Errorf("QueryType(%d).String() = %q, want %q", tt.qt, got, tt.want)
		}
	}
}
