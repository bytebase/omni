package catalog

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/metadata"
	nodes "github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/internal/testcontainer"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// TestSimulationCausesOracle holds the relation-namespace refusals
// testdata/simulate.tsv records to postgres:17.12-alpine cause by cause.
// PostgreSQL keeps tables, views, materialized views, sequences and indexes
// in one namespace (pg_class): a name a statement resolves to another kind is
// 42809, not a missing relation, and a name no relation holds is 42P01 for a
// sequence as for a table. IF EXISTS skips a missing name only; it still
// refuses one that holds another kind. Each case is answered by the pinned
// server and by the catalog, and both must give the code the case states.
func TestSimulationCausesOracle(t *testing.T) {
	conn := testcontainer.Open(t)
	ctx := context.Background()

	fixtures := map[string]string{
		// an index named a on a table t, as one_table@index.
		"index": "CREATE TABLE t (b int PRIMARY KEY, a int, d int); CREATE INDEX a ON t (d)",
		// a table named a, with an index of another name, as one_table@table.
		"table": "CREATE TABLE a (b int PRIMARY KEY, c int, d int); CREATE INDEX a_d_idx ON a (d)",
		// neither, as one_table@missing.
		"missing": "CREATE TABLE t (b int PRIMARY KEY, c int, d int); CREATE INDEX t_d_idx ON t (d)",
	}
	cases := []struct {
		name    string
		fixture string
		stmt    string
		code    string
	}{
		{"ALTER TABLE on an index", "index", "ALTER TABLE a DROP a", CodeWrongObjectType},
		{"DROP TABLE on an index", "index", "DROP TABLE a", CodeWrongObjectType},
		{"TRUNCATE on an index", "index", "TRUNCATE a", CodeWrongObjectType},
		{"COMMENT ON TABLE on an index", "index", "COMMENT ON TABLE a IS 's'", CodeWrongObjectType},
		{"CREATE INDEX on an index", "index", "CREATE INDEX ON a(b)", CodeWrongObjectType},
		{"REFRESH MATERIALIZED VIEW on an index", "index", "REFRESH MATERIALIZED VIEW a", CodeWrongObjectType},
		{"ALTER VIEW on an index", "index", "ALTER VIEW a DROP a", CodeWrongObjectType},
		{"DROP VIEW on an index", "index", "DROP VIEW a", CodeWrongObjectType},
		{"DROP MATERIALIZED VIEW on an index", "index", "DROP MATERIALIZED VIEW a", CodeWrongObjectType},
		{"DROP TABLE IF EXISTS on an index", "index", "DROP TABLE IF EXISTS a", CodeWrongObjectType},
		{"ALTER TABLE SET SCHEMA on an index", "index", "ALTER TABLE a SET SCHEMA a", CodeWrongObjectType},

		{"ALTER SEQUENCE on a table", "table", "ALTER SEQUENCE a CYCLE", CodeWrongObjectType},
		{"ALTER SEQUENCE on an index", "index", "ALTER SEQUENCE a CYCLE", CodeWrongObjectType},
		{"ALTER SEQUENCE on nothing", "missing", "ALTER SEQUENCE a CYCLE", CodeUndefinedTable},
		{"ALTER SEQUENCE IF EXISTS on a table", "table", "ALTER SEQUENCE IF EXISTS a CYCLE", CodeWrongObjectType},
		{"ALTER SEQUENCE IF EXISTS on nothing", "missing", "ALTER SEQUENCE IF EXISTS a CYCLE", "0"},
		{"DROP SEQUENCE on a table", "table", "DROP SEQUENCE a", CodeWrongObjectType},
		{"DROP SEQUENCE on an index", "index", "DROP SEQUENCE a", CodeWrongObjectType},
		{"DROP SEQUENCE on nothing", "missing", "DROP SEQUENCE a", CodeUndefinedTable},
		{"ALTER SEQUENCE SET SCHEMA on a table", "table", "ALTER SEQUENCE a SET SCHEMA a", CodeWrongObjectType},

		{"ALTER INDEX on a table", "table", "ALTER INDEX a DROP a", CodeWrongObjectType},
		{"ALTER INDEX IF EXISTS on a table", "table", "ALTER INDEX IF EXISTS a DROP a", CodeWrongObjectType},
		{"ALTER INDEX IF EXISTS on nothing", "missing", "ALTER INDEX IF EXISTS a DROP a", "0"},
		{"DROP INDEX on a table", "table", "DROP INDEX a", CodeWrongObjectType},
		{"DROP INDEX IF EXISTS on a table", "table", "DROP INDEX IF EXISTS a", CodeWrongObjectType},
		{"DROP INDEX IF EXISTS on nothing", "missing", "DROP INDEX IF EXISTS a", "0"},

		{"ALTER TABLE CLUSTER ON a name a table holds", "table", "ALTER TABLE a CLUSTER ON a", CodeWrongObjectType},
		{"ALTER TABLE REPLICA IDENTITY USING INDEX a name a table holds", "table", "ALTER TABLE a REPLICA IDENTITY USING INDEX a", CodeWrongObjectType},
		{"ALTER TABLE ADD UNIQUE USING INDEX a name a table holds", "table", "ALTER TABLE a ADD UNIQUE USING INDEX a", CodeWrongObjectType},
		{"ALTER TABLE ADD PRIMARY KEY USING INDEX a name a table holds", "table", "ALTER TABLE a ADD PRIMARY KEY USING INDEX a", CodeWrongObjectType},

		{"ALTER TABLE IF EXISTS SET SCHEMA on nothing", "missing", "ALTER TABLE IF EXISTS a SET SCHEMA a", "0"},
		{"ALTER VIEW SET SCHEMA on a table", "table", "ALTER VIEW a SET SCHEMA a", CodeWrongObjectType},
		{"DROP VIEW on a table", "table", "DROP VIEW a", CodeWrongObjectType},
		{"DROP MATERIALIZED VIEW on a table", "table", "DROP MATERIALIZED VIEW a", CodeWrongObjectType},

		// A creation reads the body and the column types before it checks the
		// target name, and a name an index holds is not free.
		{"CREATE TABLE with a column of a missing type on an index", "index", "CREATE TABLE a(a a)", CodeUndefinedObject},
		{"CREATE TABLE with no columns on an index", "index", "CREATE TABLE a()", CodeDuplicateTable},
		{"CREATE TABLE with a check on an index", "index", "CREATE TABLE a(CHECK(a))", CodeDuplicateTable},
		{"CREATE TABLE PARTITION OF an index", "index", "CREATE TABLE a PARTITION OF a DEFAULT", CodeWrongObjectType},
		{"CREATE TABLE INHERITS an index", "index", "CREATE TABLE a() INHERITS(a)", CodeWrongObjectType},
		{"CREATE TABLE AS SELECT on an index", "index", "CREATE TABLE a AS SELECT", CodeDuplicateTable},
		{"CREATE MATERIALIZED VIEW AS SELECT on an index", "index", "CREATE MATERIALIZED VIEW a AS SELECT", CodeDuplicateTable},
		{"CREATE TABLE AS SELECT over a missing column on a table", "table", "CREATE TABLE a AS SELECT zzz", CodeUndefinedColumn},
		{"CREATE TABLE IF NOT EXISTS AS SELECT over a missing column on a table", "table", "CREATE TABLE IF NOT EXISTS a AS SELECT zzz", CodeUndefinedColumn},
		{"CREATE VIEW on an index", "index", "CREATE VIEW a AS SELECT", CodeDuplicateTable},
		{"CREATE OR REPLACE VIEW on an index", "index", "CREATE OR REPLACE VIEW a AS SELECT", CodeWrongObjectType},
		{"CREATE TABLE OF a table's name", "table", "CREATE TABLE a OF a", CodeWrongObjectType},
		{"CREATE TABLE IF NOT EXISTS OF a table's name", "table", "CREATE TABLE IF NOT EXISTS a OF a", "0"},
		{"ALTER TABLE INHERIT itself", "table", "ALTER TABLE a INHERIT a", CodeDuplicateTable},

		// A tablespace or table access method PostgreSQL does not hold is
		// 42704, and CREATE TABLESPACE makes one the next statement may name.
		{"ALTER TABLE ALL IN TABLESPACE with a missing target", "missing", "ALTER TABLE ALL IN TABLESPACE pg_default SET TABLESPACE a", CodeUndefinedObject},
		{"ALTER TABLE ALL IN TABLESPACE with a missing source", "missing", "ALTER TABLE ALL IN TABLESPACE a SET TABLESPACE pg_default", CodeUndefinedObject},
		{"ALTER TABLE ALL IN TABLESPACE between the built-in tablespaces", "missing", "ALTER TABLE ALL IN TABLESPACE pg_default SET TABLESPACE pg_default", "0"},
		{"ALTER TABLE SET TABLESPACE to a missing tablespace", "table", "ALTER TABLE a SET TABLESPACE a", CodeUndefinedObject},
		{"CREATE TABLE AS SELECT into a missing tablespace", "missing", "CREATE TABLE s TABLESPACE a AS SELECT 1", CodeUndefinedObject},
		{"CREATE TABLE AS SELECT using a missing access method", "missing", "CREATE TABLE s USING a AS SELECT 1", CodeUndefinedObject},
		{"CREATE TABLE AS SELECT into the default tablespace", "missing", "CREATE TABLE s TABLESPACE pg_default AS SELECT 1", "0"},
		{"CREATE TABLE AS SELECT using an index access method", "missing", "CREATE TABLE s USING btree AS SELECT 1", CodeObjectNotInPrerequisiteState},
		{"CREATE INDEX using a table access method", "table", "CREATE INDEX ON a USING heap(b)", CodeInternalError},
		{"DROP the default tablespace", "missing", "DROP TABLESPACE pg_default", CodeInsufficientPrivilege},
		{"DROP the global tablespace", "missing", "DROP TABLESPACE pg_global", CodeInsufficientPrivilege},
		{"CREATE TABLE into a missing tablespace", "missing", "CREATE TABLE s (b int) TABLESPACE a", CodeUndefinedObject},
		{"CREATE TABLE using a missing access method", "missing", "CREATE TABLE s (b int) USING a", CodeUndefinedObject},
		{"CREATE TABLE using an index access method", "missing", "CREATE TABLE s (b int) USING btree", CodeObjectNotInPrerequisiteState},
		{"CREATE INDEX into a missing tablespace", "table", "CREATE INDEX i ON a(b) TABLESPACE a", CodeUndefinedObject},
		{"ALTER INDEX IF EXISTS in a missing schema", "missing", "ALTER INDEX IF EXISTS no_such.i SET (fillfactor = 80)", "0"},
		{"ALTER INDEX IF EXISTS RENAME in a missing schema", "missing", "ALTER INDEX IF EXISTS no_such.i RENAME TO j", "0"},
		{"ALTER INDEX SET TABLESPACE to a missing tablespace", "table", "ALTER INDEX a_d_idx SET TABLESPACE a", CodeUndefinedObject},
		{"DROP TABLE IF EXISTS a valid table and an index", "index", "DROP TABLE IF EXISTS t, a", CodeWrongObjectType},
		{"CREATE TABLE IF NOT EXISTS on an index", "index", "CREATE TABLE IF NOT EXISTS a()", "0"},
		{"CREATE TABLE IF NOT EXISTS PARTITION OF an index", "index", "CREATE TABLE IF NOT EXISTS a PARTITION OF a DEFAULT", "0"},
		{"CREATE TABLE in pg_global", "missing", "CREATE TABLE s (b int) TABLESPACE pg_global", CodeInvalidParameterValue},
		{"CREATE INDEX in pg_global", "table", "CREATE INDEX i ON a(b) TABLESPACE pg_global", CodeInvalidParameterValue},
		{"ALTER TABLE ALL IN TABLESPACE to pg_global", "missing", "ALTER TABLE ALL IN TABLESPACE pg_default SET TABLESPACE pg_global", CodeInvalidParameterValue},
		{"CREATE OPERATOR FAMILY using a table access method", "missing", "CREATE OPERATOR FAMILY f USING heap", CodeObjectNotInPrerequisiteState},
		{"CREATE OPERATOR CLASS using a table access method", "missing", "CREATE OPERATOR CLASS c FOR TYPE int USING heap AS STORAGE int", CodeObjectNotInPrerequisiteState},
		{"ALTER OPERATOR FAMILY using a table access method", "missing", "ALTER OPERATOR FAMILY f USING heap ADD OPERATOR 1 < (int, int)", CodeObjectNotInPrerequisiteState},
		{"CREATE TABLESPACE with a reserved name", "missing", "CREATE TABLESPACE pg_fast LOCATION '/tmp'", CodeReservedName},
		{"CREATE INDEX with a missing tablespace and a table access method", "table", "CREATE INDEX i ON a USING heap(b) TABLESPACE a", CodeUndefinedObject},
		{"ALTER TABLE ALL IN TABLESPACE OWNED BY a missing role", "missing", "ALTER TABLE ALL IN TABLESPACE pg_default OWNED BY a SET TABLESPACE pg_default", CodeUndefinedObject},
		{"ALTER TABLE OWNER TO a missing role", "table", "ALTER TABLE a OWNER TO missing_role", CodeUndefinedObject},
		{"ALTER INDEX RENAME to the table's own name", "table", "ALTER INDEX a RENAME TO a", CodeDuplicateTable},
		{"ALTER TABLESPACE missing RENAME TO a reserved name", "missing", "ALTER TABLESPACE missing RENAME TO pg_bad", CodeUndefinedObject},
		{"ALTER ROLE missing RENAME TO a reserved name", "missing", "ALTER ROLE missing RENAME TO pg_alice", CodeUndefinedObject},
		{"ALTER ROLE current user RENAME TO another name", "missing", "ALTER ROLE postgres RENAME TO alice", CodeFeatureNotSupported},
		{"SET default_tablespace to a missing tablespace", "missing", "SET default_tablespace = missing", CodeInvalidParameterValue},
		{"CREATE partitioned table under SET default_tablespace = pg_default", "missing", "SET default_tablespace = pg_default;\nCREATE TABLE p (b int) PARTITION BY RANGE (b)", CodeFeatureNotSupported},
		{"ALTER SEQUENCE OWNER TO another role on a serial sequence", "missing", "DROP ROLE IF EXISTS alice;\nCREATE ROLE alice;\nCREATE TABLE s_tbl (id serial);\nALTER SEQUENCE s_tbl_id_seq OWNER TO alice", CodeFeatureNotSupported},
		{"ALTER partitioned table and index SET TABLESPACE pg_default", "missing", "CREATE TABLE p (b int) PARTITION BY RANGE (b);\nCREATE INDEX p_idx ON p (b);\nALTER TABLE p SET TABLESPACE pg_default;\nALTER INDEX p_idx SET TABLESPACE pg_default", "0"},

		// Reloptions, storage, compression, collations, and composite self-references.
		{"CREATE TABLE with unknown reloption", "missing", "CREATE TABLE s (b int) WITH (a)", CodeInvalidParameterValue},
		{"CREATE TABLE AS SELECT with unknown reloption", "missing", "CREATE TABLE s WITH (a) AS SELECT 1", CodeInvalidParameterValue},
		{"ALTER TABLE SET unknown reloption", "table", "ALTER TABLE a SET (a)", CodeInvalidParameterValue},
		{"ALTER TABLE SET duplicate reloption", "table", "ALTER TABLE a SET (fillfactor = 80, fillfactor = 90)", CodeInvalidParameterValue},
		{"ALTER TABLE SET toast reloption ignored without toast table", "table", "ALTER TABLE a SET (toast.a = 1)", "0"},
		{"CREATE TABLE with toastable column and unknown toast reloption", "missing", "CREATE TABLE s (t text) WITH (toast.a = 1)", CodeInvalidParameterValue},
		{"ALTER TABLE SET unknown reloption namespace", "table", "ALTER TABLE a SET (a.a = 1)", CodeInvalidParameterValue},
		{"ALTER TABLE SET unknown reloption on index", "index", "ALTER TABLE a SET (a)", CodeInvalidParameterValue},
		{"ALTER TABLE RESET unknown reloption on index", "index", "ALTER TABLE a RESET (a)", "0"},
		{"ALTER TABLE ALTER missing column SET reloption", "table", "ALTER TABLE a ALTER a SET (a)", CodeUndefinedColumn},
		{"ALTER TABLE ALTER column SET unknown reloption", "table", "ALTER TABLE a ALTER b SET (a)", CodeInvalidParameterValue},
		{"ALTER TABLE ALTER missing column RESET reloption", "table", "ALTER TABLE a ALTER a RESET (a)", CodeUndefinedColumn},
		{"ALTER TABLE ALTER column SET valid n_distinct", "table", "ALTER TABLE a ALTER b SET (n_distinct = -0.5)", "0"},
		{"ALTER TABLE ADD column with invalid compression method", "table", "ALTER TABLE a ADD a a COMPRESSION a", CodeInvalidParameterValue},
		{"ALTER TABLE ADD self-typed column with DEFAULT compression", "table", "ALTER TABLE a ADD a a COMPRESSION DEFAULT", CodeInvalidTableDefinition},
		{"ALTER TABLE ADD column with invalid storage", "table", "ALTER TABLE a ADD a a STORAGE a", CodeInvalidParameterValue},
		{"ALTER TABLE ADD self-typed column with DEFAULT storage", "table", "ALTER TABLE a ADD a a STORAGE DEFAULT", CodeInvalidTableDefinition},
		{"ALTER TABLE ALTER missing column SET STORAGE", "table", "ALTER TABLE a ALTER a SET STORAGE a", CodeUndefinedColumn},
		{"ALTER TABLE ALTER column SET invalid storage", "table", "ALTER TABLE a ALTER b SET STORAGE a", CodeInvalidParameterValue},
		{"ALTER TABLE ALTER plain-storage column SET STORAGE extended", "table", "ALTER TABLE a ALTER b SET STORAGE extended", CodeFeatureNotSupported},
		{"ALTER TABLE ALTER integer column SET COMPRESSION", "table", "ALTER TABLE a ALTER b SET COMPRESSION a", CodeFeatureNotSupported},
		{"ALTER TABLE ADD self-typed array column", "table", "ALTER TABLE a ADD x a[]", CodeInvalidTableDefinition},
		{"ALTER TABLE ALTER column TYPE to own row type", "table", "ALTER TABLE a ALTER c TYPE a", CodeInvalidTableDefinition},
		{"ALTER TABLE ALTER column TYPE with missing collation", "table", "ALTER TABLE a ALTER c TYPE a COLLATE a", CodeUndefinedObject},
		{"ALTER TABLE ALTER column TYPE integer with C collation", "table", "ALTER TABLE a ALTER c TYPE int COLLATE \"C\"", CodeDatatypeMismatch},

		// CTAS ON COMMIT / EXECUTE, CREATE SEQUENCE on index, duplicate column, COMMENT ON COLUMN.
		{"CREATE TABLE ON COMMIT DROP AS SELECT on non-temp table", "missing", "CREATE TABLE s ON COMMIT DROP AS SELECT 1", CodeInvalidTableDefinition},
		{"CREATE TABLE AS EXECUTE missing prepared statement", "missing", "CREATE TABLE s AS EXECUTE a", CodeInvalidSQLStatementName},
		{"CREATE TABLE IF NOT EXISTS AS EXECUTE missing prepared statement", "missing", "CREATE TABLE IF NOT EXISTS s AS EXECUTE a", CodeInvalidSQLStatementName},
		{"CREATE SEQUENCE colliding with an index", "index", "CREATE SEQUENCE a", CodeDuplicateTable},
		{"CREATE TABLE with duplicate column names on existing table name", "table", "CREATE TABLE a (a a, a a)", CodeDuplicateColumn},
		{"COMMENT ON unqualified COLUMN", "table", "COMMENT ON COLUMN a IS 's'", CodeSyntaxError},

		// Views and materialized views.
		{"CREATE VIEW AS SELECT WITH CHECK OPTION without base table", "missing", "CREATE VIEW a AS SELECT 1 WITH CHECK OPTION", CodeFeatureNotSupported},
		{"CREATE VIEW AS SELECT WITH CASCADED CHECK OPTION colliding with table", "table", "CREATE VIEW a AS SELECT 1 WITH CASCADED CHECK OPTION", CodeFeatureNotSupported},
		{"CREATE VIEW over single table WITH LOCAL CHECK OPTION", "table", "CREATE VIEW v AS SELECT b FROM a WITH LOCAL CHECK OPTION", "0"},
		{"CREATE VIEW with DISTINCT and WITH CHECK OPTION", "table", "CREATE VIEW v AS SELECT DISTINCT b FROM a WITH CHECK OPTION", CodeFeatureNotSupported},
		{"ALTER VIEW SET check_option on non-updatable view", "missing", "CREATE VIEW v AS SELECT 1;\nALTER VIEW v SET (check_option = local)", CodeFeatureNotSupported},
		{"REFRESH MATERIALIZED VIEW on a regular table", "table", "REFRESH MATERIALIZED VIEW a", CodeFeatureNotSupported},
		{"CREATE RECURSIVE VIEW with more column aliases than target list", "missing", "CREATE RECURSIVE VIEW a (a) AS SELECT", CodeInvalidColumnReference},
		{"CREATE VIEW with more column names than query columns", "missing", "CREATE VIEW v (x, y) AS SELECT 1", CodeSyntaxError},

		// ALTER / RENAME / IF EXISTS / subcommand kinds and prerequisites.
		{"ALTER TABLE IF EXISTS on missing relation", "missing", "ALTER TABLE IF EXISTS a DROP a", "0"},
		{"ALTER VIEW IF EXISTS on missing relation", "missing", "ALTER VIEW IF EXISTS a DROP a", "0"},
		{"ALTER MATERIALIZED VIEW IF EXISTS on missing relation", "missing", "ALTER MATERIALIZED VIEW IF EXISTS a DROP a", "0"},
		{"ALTER INDEX DROP on missing relation", "missing", "ALTER INDEX a DROP a", CodeUndefinedTable},
		{"ALTER INDEX ATTACH PARTITION on missing relation", "missing", "ALTER INDEX a ATTACH PARTITION a", CodeUndefinedTable},
		{"ALTER INDEX RENAME on missing relation", "missing", "ALTER INDEX a RENAME TO a", CodeUndefinedTable},
		{"ALTER INDEX DROP column on an index", "index", "ALTER INDEX a DROP a", CodeWrongObjectType},
		{"ALTER INDEX IF EXISTS DROP column on an index", "index", "ALTER INDEX IF EXISTS a DROP a", CodeWrongObjectType},
		{"ALTER INDEX ATTACH PARTITION on a non-partitioned index", "index", "ALTER INDEX a ATTACH PARTITION a", CodeWrongObjectType},
		{"ALTER TABLE RENAME TO same name on an index", "index", "ALTER TABLE a RENAME TO a", CodeDuplicateTable},
		{"ALTER TABLE RENAME missing column on an index", "index", "ALTER TABLE a RENAME a TO b", CodeUndefinedColumn},
		{"ALTER VIEW RENAME missing column on an index", "index", "ALTER VIEW a RENAME a TO b", CodeUndefinedColumn},
		{"ALTER MATERIALIZED VIEW RENAME missing column on an index", "index", "ALTER MATERIALIZED VIEW a RENAME a TO b", CodeUndefinedColumn},
		{"ALTER TABLE RENAME existing column on an index", "index", "ALTER TABLE a RENAME d TO d2", "0"},
		{"ALTER TABLE RENAME CONSTRAINT on an index", "index", "ALTER TABLE a RENAME CONSTRAINT a TO b", CodeUndefinedObject},
		{"ALTER TABLE IF EXISTS RENAME CONSTRAINT on missing relation", "missing", "ALTER TABLE IF EXISTS a RENAME CONSTRAINT a TO b", "0"},
		{"ALTER TABLE ALTER column number SET STATISTICS on a table", "table", "ALTER TABLE a ALTER 1 SET STATISTICS 1", CodeFeatureNotSupported},
		{"ALTER TABLE ALTER non-expression column number SET STATISTICS on an index", "index", "ALTER TABLE a ALTER 1 SET STATISTICS 1", CodeFeatureNotSupported},
		{"ALTER TABLE ALTER missing column SET STATISTICS on a table", "table", "ALTER TABLE a ALTER a SET STATISTICS 1", CodeUndefinedColumn},
		{"ALTER TABLE ALTER missing column SET STATISTICS on an index", "index", "ALTER TABLE a ALTER a SET STATISTICS 1", CodeUndefinedColumn},
		{"ALTER TABLE ALTER missing CONSTRAINT", "table", "ALTER TABLE a ALTER CONSTRAINT a", CodeUndefinedObject},
		{"ALTER TABLE ENABLE missing RULE", "table", "ALTER TABLE a ENABLE RULE a", CodeUndefinedObject},
		{"ALTER TABLE DISABLE missing RULE", "table", "ALTER TABLE a DISABLE RULE a", CodeUndefinedObject},
		{"ALTER TABLE SET WITHOUT OIDS", "table", "ALTER TABLE a SET WITHOUT OIDS", "0"},
		{"ALTER TABLE SET ACCESS METHOD DEFAULT", "table", "ALTER TABLE a SET ACCESS METHOD DEFAULT", "0"},
		{"ALTER TABLE SET ACCESS METHOD missing", "table", "ALTER TABLE a SET ACCESS METHOD a", CodeUndefinedObject},
		{"ALTER TABLE SET ACCESS METHOD index AM", "table", "ALTER TABLE a SET ACCESS METHOD btree", CodeObjectNotInPrerequisiteState},
		{"ALTER TABLE ALTER non-generated column SET EXPRESSION", "table", "ALTER TABLE a ALTER c SET EXPRESSION AS (b + 1)", CodeObjectNotInPrerequisiteState},
		{"ALTER TABLE ALTER non-generated column DROP EXPRESSION", "table", "ALTER TABLE a ALTER c DROP EXPRESSION", CodeObjectNotInPrerequisiteState},
		{"ALTER TABLE NO INHERIT non-parent", "table", "ALTER TABLE a NO INHERIT a", CodeUndefinedTable},
		{"ALTER TABLE DETACH PARTITION FINALIZE non-partition", "table", "ALTER TABLE a DETACH PARTITION a FINALIZE", CodeUndefinedTable},
		{"ALTER TABLE OF a table row type", "table", "ALTER TABLE a OF a", CodeWrongObjectType},
		{"ALTER TABLE NOT OF untyped table", "table", "ALTER TABLE a NOT OF", CodeWrongObjectType},
		{"ALTER TABLE OPTIONS on non-foreign table", "table", "ALTER TABLE a OPTIONS (a 's')", CodeWrongObjectType},
		{"ALTER TABLE ALTER column OPTIONS on non-foreign table", "table", "ALTER TABLE a ALTER c OPTIONS (a 's')", CodeWrongObjectType},

		// Whole-row CHECK, EXCLUDE operators, and CREATE INDEX checks/naming.
		{"CREATE TABLE with whole-row CHECK", "missing", "CREATE TABLE a (CHECK (a))", CodeDatatypeMismatch},
		{"ALTER TABLE ADD whole-row CHECK", "table", "ALTER TABLE a ADD CHECK (a)", CodeDatatypeMismatch},
		{"ALTER TABLE ADD integer column CHECK", "table", "ALTER TABLE a ADD CHECK (b)", CodeDatatypeMismatch},
		{"ALTER TABLE ADD EXCLUDE with undefined operator for integer", "table", "ALTER TABLE a ADD EXCLUDE (b WITH ~)", CodeUndefinedFunction},
		{"ALTER TABLE ADD EXCLUDE with qualified undefined operator for integer", "table", "ALTER TABLE a ADD EXCLUDE (b WITH OPERATOR(pg_catalog.~))", CodeUndefinedFunction},
		{"CREATE INDEX on parenthesized whole-row var", "table", "CREATE INDEX ON a ((a))", "0"},
		{"CREATE INDEX on parenthesized whole-row var with missing opclass", "table", "CREATE INDEX ON a ((a) zzz)", CodeUndefinedObject},
		{"CREATE INDEX on function call over whole-row var", "table", "CREATE INDEX ON a (a(a))", CodeUndefinedFunction},
		{"CREATE INDEX on CURRENT_DATE", "table", "CREATE INDEX ON a (CURRENT_DATE)", CodeInvalidObjectDefinition},
		{"CREATE INDEX on CURRENT_DATE with missing opclass", "table", "CREATE INDEX ON a (CURRENT_DATE zzz)", CodeInvalidObjectDefinition},
		{"CREATE INDEX on CURRENT_ROLE", "table", "CREATE INDEX ON a (CURRENT_ROLE)", CodeInvalidObjectDefinition},
		{"CREATE INDEX with missing collation", "table", "CREATE INDEX ON a (b COLLATE a)", CodeUndefinedObject},
		{"CREATE INDEX with collation on non-collatable column", "table", "CREATE INDEX ON a (b COLLATE \"C\")", CodeDatatypeMismatch},
		{"CREATE INDEX with missing opclass", "table", "CREATE INDEX ON a (b zzz)", CodeUndefinedObject},
		{"CREATE INDEX with incompatible opclass", "table", "CREATE INDEX ON a (b text_ops)", CodeDatatypeMismatch},
		{"CREATE INDEX with valid builtin pattern opclass", "missing", "CREATE TABLE s (t varchar(20));\nCREATE INDEX ON s (t varchar_pattern_ops)", "0"},
		{"CREATE INDEX INCLUDE with opclass", "table", "CREATE INDEX ON a (b) INCLUDE (c zzz)", CodeInvalidObjectDefinition},
		{"CREATE INDEX with duplicate key columns", "table", "CREATE INDEX ON a (b, b)", "0"},
		{"CREATE INDEX with duplicate INCLUDE columns", "table", "CREATE INDEX ON a (b) INCLUDE (b, b)", "0"},
		{"ALTER TABLE ADD UNIQUE with duplicate INCLUDE column", "table", "ALTER TABLE a ADD UNIQUE (b) INCLUDE (b)", "0"},

		// Sequence vs standalone data type collisions, concurrent matview refresh, and collation drops.
		{"CREATE SEQUENCE colliding with enum type", "missing", "CREATE TYPE s_enum AS ENUM ('a');\nCREATE SEQUENCE s_enum", CodeDuplicateObject},
		{"CREATE SEQUENCE IF NOT EXISTS colliding with enum type", "missing", "CREATE TYPE s_enum AS ENUM ('a');\nCREATE SEQUENCE IF NOT EXISTS s_enum", CodeDuplicateObject},
		{"CREATE SEQUENCE colliding with domain type", "missing", "CREATE DOMAIN s_dom AS int;\nCREATE SEQUENCE s_dom", CodeDuplicateObject},
		{"CREATE SEQUENCE colliding with composite type", "missing", "CREATE TYPE s_comp AS (a int);\nCREATE SEQUENCE s_comp", CodeDuplicateTable},
		{"CREATE SEQUENCE IF NOT EXISTS colliding with composite type", "missing", "CREATE TYPE s_comp AS (a int);\nCREATE SEQUENCE IF NOT EXISTS s_comp", "0"},
		{"REFRESH MATERIALIZED VIEW CONCURRENTLY when unpopulated", "missing", "CREATE MATERIALIZED VIEW mv_u AS SELECT 1 AS id WITH NO DATA;\nREFRESH MATERIALIZED VIEW CONCURRENTLY mv_u", CodeFeatureNotSupported},
		{"REFRESH MATERIALIZED VIEW CONCURRENTLY without unique index", "missing", "CREATE MATERIALIZED VIEW mv_p AS SELECT 1 AS id;\nREFRESH MATERIALIZED VIEW CONCURRENTLY mv_p", CodeObjectNotInPrerequisiteState},
		{"REFRESH MATERIALIZED VIEW CONCURRENTLY with qualifying unique index", "missing", "CREATE MATERIALIZED VIEW mv_ok AS SELECT 1 AS id;\nCREATE UNIQUE INDEX mv_ok_idx ON mv_ok (id);\nREFRESH MATERIALIZED VIEW CONCURRENTLY mv_ok", "0"},
		{"DROP COLLATION restricted by table column", "missing", "CREATE COLLATION c_dep (LOCALE = 'C');\nCREATE TABLE t_dep (a text COLLATE c_dep);\nDROP COLLATION c_dep", CodeDependentObjects},
		{"DROP COLLATION CASCADE drops dependent column", "missing", "CREATE COLLATION c_dep (LOCALE = 'C');\nCREATE TABLE t_dep (a int, b text COLLATE c_dep);\nDROP COLLATION c_dep CASCADE", "0"},
		{"CTAS EXECUTE zero-parameter prepared statement with ignored argument", "missing", "PREPARE q0 AS SELECT 1 AS x;\nCREATE TABLE t0 AS EXECUTE q0(1)", "0"},
		{"CTAS EXECUTE inferred-parameter prepared statement with wrong arity", "missing", "PREPARE q_inf AS SELECT $1::int AS x, $2::text AS y;\nCREATE TABLE t_inf AS EXECUTE q_inf(1)", CodeSyntaxError},
		{"duplicate PREPARE rejected with 42P05", "missing", "PREPARE q_dup AS SELECT 1 AS a;\nPREPARE q_dup AS SELECT 2 AS b", CodeDuplicatePstatement},
		{"ALTER COLUMN TYPE without COLLATE resets collation to type default", "missing", "CREATE COLLATION c_ret (LOCALE = 'C');\nCREATE TABLE t_ret (a text COLLATE c_ret);\nALTER TABLE t_ret ALTER a TYPE varchar;\nDROP COLLATION c_ret", "0"},
		{"DROP COLLATION restricted by column default expression", "missing", "CREATE COLLATION c_def (LOCALE = 'C');\nCREATE TABLE t_def (a text DEFAULT ('x' COLLATE c_def));\nDROP COLLATION c_def", CodeDependentObjects},
		{"DROP COLLATION CASCADE drops column default expression", "missing", "CREATE COLLATION c_def (LOCALE = 'C');\nCREATE TABLE t_def (a text DEFAULT ('x' COLLATE c_def));\nDROP COLLATION c_def CASCADE", "0"},
		{"DEALLOCATE missing prepared statement rejected with 26000", "missing", "DEALLOCATE missing_dealloc_stmt", CodeInvalidSQLStatementName},
		{"DEALLOCATE ALL succeeds when no prepared statements exist", "missing", "DEALLOCATE ALL;\nDEALLOCATE ALL", "0"},
		{"CTAS EXECUTE assignment-coerces bigint into inferred integer parameter", "missing", "PREPARE q_r4_inf_add AS SELECT $1 + 1 AS x;\nCREATE TABLE t_r4_inf_add AS EXECUTE q_r4_inf_add(1::bigint)", "0"},
		{"UNIQUE constraint index reuses standalone enum type name", "missing", "CREATE TYPE t_u_enum_a_key AS ENUM ('x');\nCREATE TABLE t_u_enum (a int UNIQUE)", "0"},
		{"ALTER TABLE on an index RENAME COLUMN renames expression attribute", "missing", "CREATE TABLE t_ir (a int);\nCREATE INDEX idx_ir ON t_ir ((a + 1));\nALTER TABLE idx_ir RENAME COLUMN expr TO plus_one", "0"},
		{"ALTER COLUMN SET STORAGE DEFAULT and SET COMPRESSION DEFAULT", "missing", "CREATE TABLE t_scd (a text STORAGE EXTERNAL COMPRESSION lz4);\nALTER TABLE t_scd ALTER COLUMN a SET STORAGE DEFAULT;\nALTER TABLE t_scd ALTER COLUMN a SET COMPRESSION DEFAULT", "0"},
		{"DROP DEFAULT sharing column explicit collation keeps single dependency", "missing", "CREATE COLLATION c_same (LOCALE = 'C');\nCREATE TABLE t_same (a text COLLATE c_same DEFAULT ('x' COLLATE c_same));\nALTER TABLE t_same ALTER COLUMN a DROP DEFAULT;\nALTER TABLE t_same ALTER COLUMN a TYPE varchar;\nDROP COLLATION c_same", "0"},
		{"CREATE COLLATION FROM missing source rejected with 42704", "missing", "CREATE COLLATION c_bad FROM missing_coll", CodeUndefinedObject},
		{"CREATE COLLATION FROM default rejected with 42P16", "missing", "CREATE COLLATION c_bad_dfl FROM \"default\"", CodeInvalidObjectDefinition},
		{"CREATE COLLATION without locale rejected with 42P16", "missing", "CREATE COLLATION c_no_loc (PROVIDER = icu)", CodeInvalidObjectDefinition},

		// AlterObjectDependsStmt: target object resolution before extension lookup.
		{"ALTER MATERIALIZED VIEW missing DEPENDS ON missing extension", "missing", "ALTER MATERIALIZED VIEW a DEPENDS ON EXTENSION a", CodeUndefinedTable},
		{"ALTER MATERIALIZED VIEW missing schema DEPENDS ON missing extension", "missing", "ALTER MATERIALIZED VIEW missing_sch.mv DEPENDS ON EXTENSION a", CodeUndefinedSchema},
		{"ALTER MATERIALIZED VIEW on table DEPENDS ON missing extension", "table", "ALTER MATERIALIZED VIEW a DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER MATERIALIZED VIEW on index DEPENDS ON missing extension", "index", "ALTER MATERIALIZED VIEW a DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER MATERIALIZED VIEW on view DEPENDS ON missing extension", "missing", "CREATE VIEW v_dep AS SELECT 1;\nALTER MATERIALIZED VIEW v_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER MATERIALIZED VIEW on sequence DEPENDS ON missing extension", "missing", "CREATE SEQUENCE s_dep;\nALTER MATERIALIZED VIEW s_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER MATERIALIZED VIEW on foreign table DEPENDS ON missing extension", "missing", "CREATE FOREIGN DATA WRAPPER fdw_dep;\nCREATE SERVER srv_dep FOREIGN DATA WRAPPER fdw_dep;\nCREATE FOREIGN TABLE ft_dep (id int) SERVER srv_dep;\nALTER MATERIALIZED VIEW ft_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER MATERIALIZED VIEW on partitioned table DEPENDS ON missing extension", "missing", "CREATE TABLE pt_dep (id int) PARTITION BY RANGE (id);\nALTER MATERIALIZED VIEW pt_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER MATERIALIZED VIEW on composite type DEPENDS ON missing extension", "missing", "CREATE TYPE ct_dep AS (id int);\nALTER MATERIALIZED VIEW ct_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER MATERIALIZED VIEW valid DEPENDS ON missing extension", "missing", "CREATE MATERIALIZED VIEW mv_dep AS SELECT 1 AS id;\nALTER MATERIALIZED VIEW mv_dep DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER MATERIALIZED VIEW valid NO DEPENDS ON missing extension", "missing", "CREATE MATERIALIZED VIEW mv_dep AS SELECT 1 AS id;\nALTER MATERIALIZED VIEW mv_dep NO DEPENDS ON EXTENSION a", CodeUndefinedObject},

		{"ALTER INDEX missing DEPENDS ON missing extension", "missing", "ALTER INDEX a DEPENDS ON EXTENSION a", CodeUndefinedTable},
		{"ALTER INDEX missing schema DEPENDS ON missing extension", "missing", "ALTER INDEX missing_sch.idx DEPENDS ON EXTENSION a", CodeUndefinedSchema},
		{"ALTER INDEX on table DEPENDS ON missing extension", "table", "ALTER INDEX a DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER INDEX on matview DEPENDS ON missing extension", "missing", "CREATE MATERIALIZED VIEW mv_dep AS SELECT 1 AS id;\nALTER INDEX mv_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER INDEX on sequence DEPENDS ON missing extension", "missing", "CREATE SEQUENCE s_dep;\nALTER INDEX s_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER INDEX on composite type DEPENDS ON missing extension", "missing", "CREATE TYPE ct_dep AS (id int);\nALTER INDEX ct_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER INDEX valid DEPENDS ON missing extension", "index", "ALTER INDEX a DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER INDEX partitioned DEPENDS ON missing extension", "missing", "CREATE TABLE pt_dep (id int) PARTITION BY RANGE (id);\nCREATE INDEX pt_dep_idx ON pt_dep (id);\nALTER INDEX pt_dep_idx DEPENDS ON EXTENSION a", CodeUndefinedObject},

		{"ALTER TRIGGER on missing relation DEPENDS ON missing extension", "missing", "ALTER TRIGGER tr ON missing_rel DEPENDS ON EXTENSION a", CodeUndefinedTable},
		{"ALTER TRIGGER on missing schema DEPENDS ON missing extension", "missing", "ALTER TRIGGER tr ON missing_sch.t DEPENDS ON EXTENSION a", CodeUndefinedSchema},
		{"ALTER TRIGGER on index DEPENDS ON missing extension", "index", "ALTER TRIGGER tr ON a DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER TRIGGER on partitioned index DEPENDS ON missing extension", "missing", "CREATE TABLE pt_dep (id int) PARTITION BY RANGE (id);\nCREATE INDEX pt_dep_idx ON pt_dep (id);\nALTER TRIGGER tr ON pt_dep_idx DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER TRIGGER on composite type DEPENDS ON missing extension", "missing", "CREATE TYPE ct_dep AS (id int);\nALTER TRIGGER tr ON ct_dep DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER TRIGGER missing on sequence DEPENDS ON missing extension", "missing", "CREATE SEQUENCE s_dep;\nALTER TRIGGER tr ON s_dep DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER TRIGGER missing on matview DEPENDS ON missing extension", "missing", "CREATE MATERIALIZED VIEW mv_dep AS SELECT 1 AS id;\nALTER TRIGGER tr ON mv_dep DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER TRIGGER missing on table DEPENDS ON missing extension", "table", "ALTER TRIGGER tr ON a DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER TRIGGER valid DEPENDS ON missing extension", "table", "CREATE FUNCTION tr_fn_dep() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;\nCREATE TRIGGER tr_dep BEFORE INSERT ON a FOR EACH ROW EXECUTE FUNCTION tr_fn_dep();\nALTER TRIGGER tr_dep ON a DEPENDS ON EXTENSION missing_ext", CodeUndefinedObject},

		{"ALTER FUNCTION missing with parens DEPENDS ON missing extension", "missing", "ALTER FUNCTION missing_fn() DEPENDS ON EXTENSION a", CodeUndefinedFunction},
		{"ALTER FUNCTION missing without parens DEPENDS ON missing extension", "missing", "ALTER FUNCTION missing_fn DEPENDS ON EXTENSION a", CodeUndefinedFunction},
		{"ALTER FUNCTION missing schema DEPENDS ON missing extension", "missing", "ALTER FUNCTION missing_sch.fn() DEPENDS ON EXTENSION a", CodeUndefinedSchema},
		{"ALTER FUNCTION missing parameter type DEPENDS ON missing extension", "missing", "ALTER FUNCTION fn(missing_type) DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER FUNCTION overloaded without args rejected with 42725", "missing", "CREATE FUNCTION ovl_dep(int) RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE FUNCTION ovl_dep(text) RETURNS int LANGUAGE sql AS 'SELECT 1';\nALTER FUNCTION ovl_dep DEPENDS ON EXTENSION a", CodeAmbiguousFunction},
		{"ALTER FUNCTION disambiguates function vs procedure without args", "missing", "CREATE FUNCTION mix_dep(int) RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE PROCEDURE mix_dep(text) LANGUAGE sql AS 'SELECT 1';\nALTER FUNCTION mix_dep DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER PROCEDURE disambiguates procedure vs function without args", "missing", "CREATE FUNCTION mix_dep(int) RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE PROCEDURE mix_dep(text) LANGUAGE sql AS 'SELECT 1';\nALTER PROCEDURE mix_dep DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER ROUTINE ambiguous across function and procedure without args", "missing", "CREATE FUNCTION mix_dep(int) RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE PROCEDURE mix_dep(text) LANGUAGE sql AS 'SELECT 1';\nALTER ROUTINE mix_dep DEPENDS ON EXTENSION a", CodeAmbiguousFunction},
		{"ALTER FUNCTION without args across schemas with distinct signatures rejected with 42725", "missing", "CREATE SCHEMA s1_dep;\nCREATE SCHEMA s2_dep;\nCREATE FUNCTION s1_dep.sp_dep(int) RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE FUNCTION s2_dep.sp_dep(text) RETURNS int LANGUAGE sql AS 'SELECT 1';\nSET search_path = s1_dep, s2_dep, public;\nALTER FUNCTION sp_dep DEPENDS ON EXTENSION a", CodeAmbiguousFunction},
		{"ALTER FUNCTION without args masks identical signature in later schema", "missing", "CREATE SCHEMA s1_dep;\nCREATE SCHEMA s2_dep;\nCREATE FUNCTION s1_dep.sp_dep(int) RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE FUNCTION s2_dep.sp_dep(int) RETURNS int LANGUAGE sql AS 'SELECT 2';\nSET search_path = s1_dep, s2_dep, public;\nALTER FUNCTION sp_dep DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER FUNCTION on procedure with parens rejected with 42809", "missing", "CREATE PROCEDURE pr_dep() LANGUAGE sql AS 'SELECT 1';\nALTER FUNCTION pr_dep() DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER FUNCTION on procedure without parens rejected with 42883", "missing", "CREATE PROCEDURE pr_dep() LANGUAGE sql AS 'SELECT 1';\nALTER FUNCTION pr_dep DEPENDS ON EXTENSION a", CodeUndefinedFunction},
		{"ALTER PROCEDURE on function with parens rejected with 42809", "missing", "CREATE FUNCTION fn_dep() RETURNS int LANGUAGE sql AS 'SELECT 1';\nALTER PROCEDURE fn_dep() DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER PROCEDURE on function without parens rejected with 42883", "missing", "CREATE FUNCTION fn_dep() RETURNS int LANGUAGE sql AS 'SELECT 1';\nALTER PROCEDURE fn_dep DEPENDS ON EXTENSION a", CodeUndefinedFunction},
		{"ALTER PROCEDURE on aggregate rejected with 42809", "missing", "CREATE AGGREGATE agg_dep(int) (SFUNC = int4pl, STYPE = int);\nALTER PROCEDURE agg_dep(int) DEPENDS ON EXTENSION a", CodeWrongObjectType},
		{"ALTER FUNCTION on aggregate resolves before missing extension", "missing", "CREATE AGGREGATE agg_dep(int) (SFUNC = int4pl, STYPE = int);\nALTER FUNCTION agg_dep(int) DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER ROUTINE on aggregate resolves before missing extension", "missing", "CREATE AGGREGATE agg_dep(int) (SFUNC = int4pl, STYPE = int);\nALTER ROUTINE agg_dep(int) DEPENDS ON EXTENSION a", CodeUndefinedObject},
		{"ALTER FUNCTION on builtin resolves before missing extension", "missing", "ALTER FUNCTION pg_catalog.now() DEPENDS ON EXTENSION a", CodeUndefinedObject},

		// What PostgreSQL takes of a rule's OLD and NEW and of a range type's
		// subtype, which simulationFeatureRows cannot hold: the forms state
		// no rule, and write a range type's constructor functions.
		{"rule ON CONFLICT DO UPDATE reads EXCLUDED", "missing", "CREATE TABLE log (b int PRIMARY KEY, c int);\nCREATE RULE r AS ON UPDATE TO t DO ALSO INSERT INTO log VALUES (new.b, old.c) ON CONFLICT (b) DO UPDATE SET c = excluded.c", "0"},
		{"rule WHERE reads its event's row by column name", "missing", "CREATE TABLE log (b int PRIMARY KEY, c int);\nCREATE RULE r AS ON INSERT TO t WHERE c > 0 DO ALSO DELETE FROM log WHERE b = new.b", "0"},
		{"rule WHERE reads OLD by column name on DELETE", "missing", "CREATE TABLE log (b int PRIMARY KEY, c int);\nCREATE RULE r AS ON DELETE TO t WHERE c > 0 AND old.d IS NULL DO ALSO DELETE FROM log WHERE b = old.b", "0"},
		{"rule subquery alias named NEW is found before the rule's NEW", "missing", "CREATE TABLE log (b int PRIMARY KEY, c int);\nCREATE RULE r AS ON DELETE TO t DO ALSO SELECT (SELECT new.c FROM log AS new LIMIT 1)", "0"},
		{"rule derived table alias named OLD is found before the rule's OLD", "missing", "CREATE TABLE log (b int PRIMARY KEY, c int);\nCREATE RULE r AS ON INSERT TO t DO ALSO SELECT * FROM (SELECT old.c FROM log old) s", "0"},
		{"rule UPDATE target may take NEW's name", "missing", "CREATE TABLE log (b int PRIMARY KEY, c int);\nCREATE RULE r AS ON INSERT TO t DO ALSO UPDATE log AS new SET c = 1", "0"},
		{"variadic polymorphic call without VARIADIC returns the element type", "missing", "CREATE FUNCTION first_elem(VARIADIC anyarray) RETURNS anyelement LANGUAGE sql AS 'SELECT $1[1]';\nCREATE VIEW fv AS SELECT first_elem(1, 2) + 1 AS a, first_elem(VARIADIC ARRAY[1, 2]) + 1 AS b", "0"},
		{"lower and upper of a user-defined range return its subtype", "missing", "CREATE TYPE fr AS RANGE (subtype = float8);\nCREATE VIEW rv AS SELECT lower('[1,2)'::fr) + 1 AS a, upper('{[1,2)}'::fr_multirange) * 2 AS b, range_merge('{[1,2)}'::fr_multirange) AS c", "0"},

		// AlterObjectDependsStmt: idempotency, lifecycle, DROP EXTENSION, direct DROP, and DROP OWNED.
		{"ALTER DEPENDS and NO DEPENDS are idempotent on PG17", "missing", "CREATE EXTENSION hstore;\nCREATE FUNCTION fn_idem() RETURNS int LANGUAGE sql AS 'SELECT 1';\nALTER FUNCTION fn_idem() DEPENDS ON EXTENSION hstore;\nALTER FUNCTION fn_idem() DEPENDS ON EXTENSION hstore;\nALTER FUNCTION fn_idem() NO DEPENDS ON EXTENSION hstore;\nALTER FUNCTION fn_idem() NO DEPENDS ON EXTENSION hstore", "0"},
		{"ALTER DEPENDS and NO DEPENDS on direct extension member keeps extension membership", "missing", "CREATE EXTENSION citext;\nALTER FUNCTION citext_eq(citext, citext) DEPENDS ON EXTENSION citext;\nALTER FUNCTION citext_eq(citext, citext) NO DEPENDS ON EXTENSION citext;\nDROP FUNCTION citext_eq(citext, citext)", CodeDependentObjects},
		{"ALTER DEPENDS on builtin blocks DROP EXTENSION CASCADE until NO DEPENDS", "missing", "CREATE EXTENSION hstore;\nALTER FUNCTION pg_catalog.now() DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore CASCADE", CodeDependentObjects},
		{"ALTER NO DEPENDS on builtin unblocks DROP EXTENSION", "missing", "CREATE EXTENSION hstore;\nALTER FUNCTION pg_catalog.now() DEPENDS ON EXTENSION hstore;\nALTER FUNCTION pg_catalog.now() NO DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore", "0"},
		{"DROP EXTENSION auto-drops matview index function procedure trigger without CASCADE", "table", "CREATE EXTENSION hstore;\nCREATE INDEX idx_dep ON a (c);\nCREATE MATERIALIZED VIEW mv_dep AS SELECT b FROM a;\nCREATE FUNCTION fn_dep() RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE PROCEDURE pr_dep() LANGUAGE sql AS 'SELECT 1';\nCREATE FUNCTION tr_fn_dep() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;\nCREATE TRIGGER tr_dep BEFORE INSERT ON a FOR EACH ROW EXECUTE FUNCTION tr_fn_dep();\nCREATE CONSTRAINT TRIGGER ctr_dep AFTER INSERT ON a DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION tr_fn_dep();\nALTER INDEX idx_dep DEPENDS ON EXTENSION hstore;\nALTER MATERIALIZED VIEW mv_dep DEPENDS ON EXTENSION hstore;\nALTER FUNCTION fn_dep() DEPENDS ON EXTENSION hstore;\nALTER PROCEDURE pr_dep() DEPENDS ON EXTENSION hstore;\nALTER TRIGGER tr_dep ON a DEPENDS ON EXTENSION hstore;\nALTER TRIGGER ctr_dep ON a DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore", "0"},
		{"DROP EXTENSION RESTRICT blocked by view on auto-extension matview", "table", "CREATE EXTENSION hstore;\nCREATE MATERIALIZED VIEW mv_dep AS SELECT b FROM a;\nALTER MATERIALIZED VIEW mv_dep DEPENDS ON EXTENSION hstore;\nCREATE VIEW v_ext AS SELECT b FROM mv_dep;\nDROP EXTENSION hstore", CodeDependentObjects},
		{"DROP EXTENSION CASCADE drops view on auto-extension matview and function", "table", "CREATE EXTENSION hstore;\nCREATE MATERIALIZED VIEW mv_dep AS SELECT b FROM a;\nCREATE FUNCTION fn_dep() RETURNS int LANGUAGE sql AS 'SELECT 1';\nALTER MATERIALIZED VIEW mv_dep DEPENDS ON EXTENSION hstore;\nALTER FUNCTION fn_dep() DEPENDS ON EXTENSION hstore;\nCREATE VIEW v_ext AS SELECT b, fn_dep() AS x FROM mv_dep;\nDROP EXTENSION hstore CASCADE", "0"},
		{"DROP EXTENSION RESTRICT blocked by constraint-backed index", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE pk_dep (id int PRIMARY KEY);\nALTER INDEX pk_dep_pkey DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore", CodeDependentObjects},
		{"DROP EXTENSION CASCADE drops constraint on constraint-backed index", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE pk_dep (id int PRIMARY KEY);\nALTER INDEX pk_dep_pkey DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore CASCADE", "0"},
		{"DROP EXTENSION RESTRICT blocked by FK on auto-extension unique index", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE p_dep (id int);\nCREATE UNIQUE INDEX p_dep_uidx ON p_dep (id);\nCREATE TABLE c_dep (pid int REFERENCES p_dep(id));\nALTER INDEX p_dep_uidx DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore", CodeDependentObjects},
		{"DROP EXTENSION CASCADE drops FK on auto-extension unique index", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE p_dep (id int);\nCREATE UNIQUE INDEX p_dep_uidx ON p_dep (id);\nCREATE TABLE c_dep (pid int REFERENCES p_dep(id));\nALTER INDEX p_dep_uidx DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore CASCADE", "0"},
		{"DROP EXTENSION CASCADE blocked on partition child index", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE pt_dep (id int) PARTITION BY RANGE (id);\nCREATE TABLE pt_dep_1 PARTITION OF pt_dep FOR VALUES FROM (0) TO (10);\nCREATE INDEX pt_dep_idx ON ONLY pt_dep (id);\nCREATE INDEX pt_dep_1_idx ON pt_dep_1 (id);\nALTER INDEX pt_dep_idx ATTACH PARTITION pt_dep_1_idx;\nALTER INDEX pt_dep_1_idx DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore CASCADE", CodeDependentObjects},
		{"DROP EXTENSION RESTRICT drops parent partitioned index and child index", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE pt_dep (id int) PARTITION BY RANGE (id);\nCREATE TABLE pt_dep_1 PARTITION OF pt_dep FOR VALUES FROM (0) TO (10);\nCREATE INDEX pt_dep_idx ON ONLY pt_dep (id);\nCREATE INDEX pt_dep_1_idx ON pt_dep_1 (id);\nALTER INDEX pt_dep_idx ATTACH PARTITION pt_dep_1_idx;\nALTER INDEX pt_dep_idx DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore;\nCREATE INDEX pt_dep_1_idx ON pt_dep_1 (id)", "0"},
		{"DROP EXTENSION RESTRICT blocked by FK on partition child index of auto-extension parent index", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE pt_dep (id int) PARTITION BY RANGE (id);\nCREATE TABLE pt_dep_1 PARTITION OF pt_dep FOR VALUES FROM (0) TO (10);\nCREATE UNIQUE INDEX pt_dep_uidx ON ONLY pt_dep (id);\nCREATE UNIQUE INDEX pt_dep_1_uidx ON pt_dep_1 (id);\nALTER INDEX pt_dep_uidx ATTACH PARTITION pt_dep_1_uidx;\nCREATE TABLE fk_child (pid int REFERENCES pt_dep_1(id));\nALTER INDEX pt_dep_uidx DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore", CodeDependentObjects},
		{"DROP EXTENSION CASCADE drops FK on partition child index of auto-extension parent index", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE pt_dep (id int) PARTITION BY RANGE (id);\nCREATE TABLE pt_dep_1 PARTITION OF pt_dep FOR VALUES FROM (0) TO (10);\nCREATE UNIQUE INDEX pt_dep_uidx ON ONLY pt_dep (id);\nCREATE UNIQUE INDEX pt_dep_1_uidx ON pt_dep_1 (id);\nALTER INDEX pt_dep_uidx ATTACH PARTITION pt_dep_1_uidx;\nCREATE TABLE fk_child (pid int REFERENCES pt_dep_1(id));\nALTER INDEX pt_dep_uidx DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore CASCADE", "0"},
		{"DROP EXTENSION CASCADE blocked on partition child trigger", "missing", "CREATE EXTENSION hstore;\nCREATE TABLE pt_dep (id int) PARTITION BY RANGE (id);\nCREATE TABLE pt_dep_1 PARTITION OF pt_dep FOR VALUES FROM (0) TO (10);\nCREATE FUNCTION tr_fn_dep() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;\nCREATE TRIGGER pt_tr BEFORE INSERT ON pt_dep FOR EACH ROW EXECUTE FUNCTION tr_fn_dep();\nALTER TRIGGER pt_tr ON pt_dep_1 DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore CASCADE", CodeDependentObjects},
		{"DROP EXTENSION RESTRICT blocked when member of another extension depends on it", "missing", "CREATE EXTENSION citext;\nCREATE EXTENSION hstore;\nALTER FUNCTION citext_eq(citext, citext) DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore", CodeDependentObjects},
		{"DROP EXTENSION CASCADE cascades to extension whose member depends on it", "missing", "CREATE EXTENSION citext;\nCREATE EXTENSION hstore;\nALTER FUNCTION citext_eq(citext, citext) DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore CASCADE", "0"},
		{"direct DROP of auto-extension objects succeeds and cleans up before DROP EXTENSION", "table", "CREATE EXTENSION hstore;\nCREATE INDEX idx_dep ON a (c);\nCREATE MATERIALIZED VIEW mv_dep AS SELECT b FROM a;\nCREATE FUNCTION fn_dep() RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE PROCEDURE pr_dep() LANGUAGE sql AS 'SELECT 1';\nCREATE FUNCTION rt_dep() RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE FUNCTION tr_fn_dep() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;\nCREATE TRIGGER tr_dep BEFORE INSERT ON a FOR EACH ROW EXECUTE FUNCTION tr_fn_dep();\nALTER INDEX idx_dep DEPENDS ON EXTENSION hstore;\nALTER MATERIALIZED VIEW mv_dep DEPENDS ON EXTENSION hstore;\nALTER FUNCTION fn_dep() DEPENDS ON EXTENSION hstore;\nALTER PROCEDURE pr_dep() DEPENDS ON EXTENSION hstore;\nALTER ROUTINE rt_dep() DEPENDS ON EXTENSION hstore;\nALTER TRIGGER tr_dep ON a DEPENDS ON EXTENSION hstore;\nDROP INDEX idx_dep;\nDROP MATERIALIZED VIEW mv_dep;\nDROP FUNCTION fn_dep();\nDROP PROCEDURE pr_dep();\nDROP ROUTINE rt_dep();\nDROP TRIGGER tr_dep ON a;\nDROP EXTENSION hstore", "0"},
		{"CREATE OR REPLACE FUNCTION and TRIGGER clear auto-extension dependency", "table", "CREATE EXTENSION hstore;\nCREATE FUNCTION fn_rep() RETURNS int LANGUAGE sql AS 'SELECT 1';\nCREATE FUNCTION tr_fn_dep() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;\nCREATE TRIGGER tr_rep BEFORE INSERT ON a FOR EACH ROW EXECUTE FUNCTION tr_fn_dep();\nALTER FUNCTION fn_rep() DEPENDS ON EXTENSION hstore;\nALTER TRIGGER tr_rep ON a DEPENDS ON EXTENSION hstore;\nCREATE OR REPLACE FUNCTION fn_rep() RETURNS int LANGUAGE sql AS 'SELECT 2';\nCREATE OR REPLACE TRIGGER tr_rep AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION tr_fn_dep();\nDROP EXTENSION hstore;\nDROP FUNCTION fn_rep();\nDROP TRIGGER tr_rep ON a", "0"},
		{"DROP OWNED auto-drops dependents of owned extension and drops owned auto-extension objects", "missing", "CREATE ROLE dep_role SUPERUSER;\nSET ROLE dep_role;\nCREATE EXTENSION btree_gist;\nRESET ROLE;\nCREATE FUNCTION fn_on_role_ext() RETURNS int LANGUAGE sql AS 'SELECT 1';\nALTER FUNCTION fn_on_role_ext() DEPENDS ON EXTENSION btree_gist;\nDROP OWNED BY dep_role RESTRICT;\nCREATE EXTENSION hstore;\nSET ROLE dep_role;\nCREATE FUNCTION role_fn() RETURNS int LANGUAGE sql AS 'SELECT 1';\nALTER FUNCTION role_fn() DEPENDS ON EXTENSION hstore;\nRESET ROLE;\nDROP OWNED BY dep_role RESTRICT;\nDROP ROLE dep_role;\nDROP EXTENSION hstore", "0"},
	}

	// A failed CREATE TABLE must not leave the implicit sequence a SERIAL or
	// identity column made behind.
	t.Run("a failed CREATE TABLE leaves no implicit sequence", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, fixtures["index"]); code != "0" {
			t.Fatalf("catalog refused fixture index with %s", code)
		}
		if code := simulationCatalogCode(t, c, "CREATE TABLE a (id serial)"); code != CodeDuplicateTable {
			t.Fatalf("catalog answered %s, want %s", code, CodeDuplicateTable)
		}
		if c.schemaByName["public"].Sequences["a_id_seq"] != nil {
			t.Fatal("a failed CREATE TABLE left a_id_seq behind")
		}
	})

	// A failed CREATE TABLE must not leave inheritance rows for a child that
	// does not exist.
	t.Run("a failed CREATE TABLE leaves no inheritance row", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, fixtures["index"]); code != "0" {
			t.Fatalf("catalog refused fixture index with %s", code)
		}
		if code := simulationCatalogCode(t, c, "CREATE TABLE a (id int) INHERITS (t)"); code != CodeDuplicateTable {
			t.Fatalf("catalog answered %s, want %s", code, CodeDuplicateTable)
		}
		if len(c.inhEntries) != 0 {
			t.Fatalf("a failed CREATE TABLE left %d inheritance rows", len(c.inhEntries))
		}
	})

	// A DROP whose second target is not a table leaves the first target in
	// place.
	t.Run("a failed DROP leaves the relation before the failure", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, fixtures["index"]); code != "0" {
			t.Fatalf("catalog refused fixture index with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP TABLE IF EXISTS t, a"); code != CodeWrongObjectType {
			t.Fatalf("catalog answered %s, want %s", code, CodeWrongObjectType)
		}
		if c.schemaByName["public"].Relations["t"] == nil {
			t.Fatal("a failed DROP removed t")
		}
	})

	// A table owner transfer reaches the table's indexes, and a new index
	// takes the table's owner.
	t.Run("indexes follow the table owner", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE TABLE a (b int)",
			"CREATE INDEX a_b_idx ON a(b)",
			"ALTER TABLE a OWNER TO alice",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if idx := c.schemaByName["public"].Indexes["a_b_idx"]; idx == nil || idx.OwnerName != "alice" {
			t.Fatal("the table owner transfer did not reach the index")
		}
		if code := simulationCatalogCode(t, c, "CREATE INDEX a_b_idx2 ON a(b)"); code != "0" {
			t.Fatalf("catalog refused the second index with %s", code)
		}
		if idx := c.schemaByName["public"].Indexes["a_b_idx2"]; idx == nil || idx.OwnerName != "alice" {
			t.Fatal("a new index did not take the table's owner")
		}
	})

	// CURRENT_USER in OWNER TO is the effective role, not the marker.
	t.Run("OWNER TO CURRENT_USER records the effective role", func(t *testing.T) {
		c := NewWithVersion(PG17)
		c.SetSessionUser("alice")
		for _, stmt := range []string{
			"CREATE TABLE a (b int)",
			"ALTER TABLE a OWNER TO CURRENT_USER",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.OwnerName != "alice" {
			t.Fatalf("OWNER TO CURRENT_USER recorded %q", rel.OwnerName)
		}
	})

	// default_tablespace reaches indexes cloned by LIKE ... INCLUDING INDEXES.
	t.Run("default_tablespace reaches cloned indexes", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"SET default_tablespace = ts",
			"CREATE TABLE src (b int)",
			"CREATE INDEX src_b_idx ON src(b)",
			"CREATE TABLE dst (LIKE src INCLUDING INDEXES)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		dst := c.schemaByName["public"].Relations["dst"]
		if dst == nil {
			t.Fatal("dst was not created")
		}
		for _, idx := range c.indexesByRel[dst.OID] {
			if idx.Tablespace != "ts" {
				t.Fatalf("cloned index %s has tablespace %q, want ts", idx.Name, idx.Tablespace)
			}
		}
	})

	// default_tablespace places a relation with no TABLESPACE clause.
	t.Run("default_tablespace places new relations", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"SET default_tablespace = ts",
			"CREATE TABLE a (b int)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.Tablespace != "ts" {
			t.Fatal("the table did not take default_tablespace")
		}
		if code := simulationCatalogCode(t, c, "DROP TABLESPACE ts"); code != CodeObjectNotInPrerequisiteState {
			t.Fatalf("catalog answered %s, want %s", code, CodeObjectNotInPrerequisiteState)
		}
	})

	// A catalog loaded from a snapshot does not know the server's custom
	// tablespaces, so it does not reject them.
	t.Run("a snapshot catalog allows an unobserved tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		c.snapshot = true
		if code := simulationCatalogCode(t, c, "CREATE TABLE a (b int) TABLESPACE fast"); code != "0" {
			t.Fatalf("snapshot catalog refused an unobserved tablespace with %s", code)
		}
	})

	// OWNED BY limits a bulk move to the named owners.
	t.Run("a bulk move honors OWNED BY", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLESPACE ts2 LOCATION '/tmp/ts2'",
			"CREATE TABLE a (b int) TABLESPACE ts",
			"CREATE TABLE b (b int) TABLESPACE ts",
			"ALTER TABLE a OWNER TO alice",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "ALTER TABLE ALL IN TABLESPACE ts OWNED BY alice SET TABLESPACE ts2"); code != "0" {
			t.Fatalf("catalog refused the owned move with %s", code)
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.Tablespace != "ts2" {
			t.Fatal("the owned move missed the owner's table")
		}
		if rel := c.schemaByName["public"].Relations["b"]; rel == nil || rel.Tablespace != "ts" {
			t.Fatal("the owned move moved another owner's table")
		}
	})

	// A partition with no tablespace of its own takes its parent's.
	t.Run("a partition inherits its parent's tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLE p (b int) PARTITION BY RANGE (b) TABLESPACE ts",
			"CREATE TABLE c PARTITION OF p FOR VALUES FROM (0) TO (10)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if rel := c.schemaByName["public"].Relations["c"]; rel == nil || rel.Tablespace != "ts" {
			t.Fatal("the partition did not inherit the parent's tablespace")
		}
	})

	// A constraint's tablespace is checked before a SERIAL sequence is made.
	t.Run("a constraint tablespace error leaves no implicit sequence", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, "CREATE TABLESPACE ts LOCATION '/tmp/ts'"); code != "0" {
			t.Fatalf("catalog refused CREATE TABLESPACE with %s", code)
		}
		if code := simulationCatalogCode(t, c, "CREATE TABLE a (id serial, UNIQUE(id) USING INDEX TABLESPACE missing)"); code != CodeUndefinedObject {
			t.Fatalf("catalog answered %s, want %s", code, CodeUndefinedObject)
		}
		if c.schemaByName["public"].Sequences["a_id_seq"] != nil {
			t.Fatal("a failed CREATE TABLE left a_id_seq behind")
		}
	})

	// User-defined type ownership reaches DROP ROLE, DROP OWNED and REASSIGN.
	t.Run("type ownership follows the role lifecycle", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"SET ROLE alice",
			"CREATE TYPE mood AS ENUM ('sad')",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE alice"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c, "DROP OWNED BY alice"); code != "0" {
			t.Fatalf("catalog refused DROP OWNED with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE alice"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE after DROP OWNED with %s", code)
		}
	})

	// REASSIGN OWNED and ALTER ROLE RENAME move a type's owner too.
	t.Run("type ownership follows REASSIGN and RENAME", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"SET ROLE alice",
			"CREATE TYPE mood AS ENUM ('sad')",
			"RESET ROLE",
			"REASSIGN OWNED BY alice TO bob",
			"ALTER ROLE bob RENAME TO carol",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP OWNED BY carol"); code != "0" {
			t.Fatalf("catalog refused DROP OWNED BY carol with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE carol"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE carol with %s", code)
		}
	})

	// REASSIGN OWNED and ALTER ROLE RENAME move a function's owner too.
	t.Run("function ownership follows REASSIGN and RENAME", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"SET ROLE alice",
			"CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT 1'",
			"RESET ROLE",
			"REASSIGN OWNED BY alice TO bob",
			"ALTER ROLE bob RENAME TO carol",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP OWNED BY carol"); code != "0" {
			t.Fatalf("catalog refused DROP OWNED BY carol with %s", code)
		}
		if len(c.userProcs) != 0 {
			t.Fatal("DROP OWNED kept the function after REASSIGN and RENAME")
		}
	})

	// DROP OWNED drops a function the role owns.
	t.Run("DROP OWNED drops an owned function", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"SET ROLE alice",
			"CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT 1'",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP OWNED BY alice"); code != "0" {
			t.Fatalf("catalog refused DROP OWNED with %s", code)
		}
		if len(c.userProcs) != 0 {
			t.Fatal("DROP OWNED kept the owned function")
		}
	})

	// A composite type does not occupy a tablespace.
	t.Run("a composite type does not occupy a tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"SET default_tablespace = ts",
			"CREATE TYPE ct AS (a int)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP TABLESPACE ts"); code != "0" {
			t.Fatalf("catalog refused DROP TABLESPACE ts with %s", code)
		}
	})

	// An invalid tablespace is refused before an earlier subcommand runs.
	t.Run("an invalid tablespace leaves no earlier ALTER mutation", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, "CREATE TABLE a (b int)"); code != "0" {
			t.Fatalf("catalog refused CREATE TABLE with %s", code)
		}
		if code := simulationCatalogCode(t, c, "ALTER TABLE a ADD COLUMN c int, SET TABLESPACE missing"); code != CodeUndefinedObject {
			t.Fatalf("catalog answered %s, want %s", code, CodeUndefinedObject)
		}
		rel := c.schemaByName["public"].Relations["a"]
		if rel == nil {
			t.Fatal("the table is gone")
		}
		if _, exists := rel.colByName["c"]; exists {
			t.Fatal("a failed ALTER TABLE left column c behind")
		}
	})

	// A failed ALTER TABLE restores the owner as well as the tablespace.
	t.Run("a failed ALTER TABLE restores the owner", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLE a (b int)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		before := c.schemaByName["public"].Relations["a"].OwnerName
		if code := simulationCatalogCode(t, c, "ALTER TABLE a OWNER TO alice, CLUSTER ON missing_idx"); code != CodeUndefinedObject {
			t.Fatalf("catalog answered %s, want %s", code, CodeUndefinedObject)
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.OwnerName != before {
			t.Fatalf("a failed ALTER TABLE kept owner %q, want %q", rel.OwnerName, before)
		}
	})

	// A view records its owner, so DROP OWNED can find it.
	t.Run("a view records its owner", func(t *testing.T) {
		c := NewWithVersion(PG17)
		c.SetSessionUser("alice")
		for _, stmt := range []string{
			"CREATE TABLE a (b int)",
			"CREATE VIEW v AS SELECT b FROM a",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if rel := c.schemaByName["public"].Relations["v"]; rel == nil || rel.OwnerName != "alice" {
			t.Fatal("the view did not record its owner")
		}
	})

	// A snapshot catalog accepts lifecycle statements for tablespaces it
	// cannot see.
	t.Run("a snapshot catalog allows an unobserved tablespace lifecycle", func(t *testing.T) {
		c := NewWithVersion(PG17)
		c.snapshot = true
		for _, stmt := range []string{
			"ALTER TABLESPACE fast RENAME TO slow",
			"DROP TABLESPACE slow",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("snapshot catalog refused %s with %s", stmt, code)
			}
		}
	})

	// A later failing subcommand restores the tablespace of the relation.
	t.Run("a failed ALTER TABLE restores the tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLE a (b int)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "ALTER TABLE a SET TABLESPACE ts, CLUSTER ON missing_idx"); code != CodeUndefinedObject {
			t.Fatalf("catalog answered %s, want %s", code, CodeUndefinedObject)
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.Tablespace != "" {
			t.Fatal("a failed ALTER TABLE kept the new tablespace")
		}
	})

	// A cloned LIKE index keeps the source's custom tablespace.
	t.Run("LIKE INCLUDING INDEXES keeps the source tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE old LOCATION '/tmp/old'",
			"CREATE TABLESPACE new LOCATION '/tmp/new'",
			"SET default_tablespace = old",
			"CREATE TABLE src (b int)",
			"CREATE INDEX src_b_idx ON src(b)",
			"SET default_tablespace = new",
			"CREATE TABLE dst (LIKE src INCLUDING INDEXES)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		dst := c.schemaByName["public"].Relations["dst"]
		if dst == nil {
			t.Fatal("dst was not created")
		}
		for _, idx := range c.indexesByRel[dst.OID] {
			if idx.Tablespace != "old" {
				t.Fatalf("cloned index %s has tablespace %q, want old", idx.Name, idx.Tablespace)
			}
		}
	})

	// RESET ALL clears default_tablespace.
	t.Run("RESET ALL clears default_tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"SET default_tablespace = ts",
			"RESET ALL",
			"CREATE TABLE a (b int)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.Tablespace != "" {
			t.Fatal("RESET ALL left default_tablespace in place")
		}
	})

	// Bulk moves leave temporary relations alone.
	t.Run("a bulk move leaves temporary relations alone", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLESPACE ts2 LOCATION '/tmp/ts2'",
			"CREATE TEMP TABLE a (b int) TABLESPACE ts",
			"ALTER TABLE ALL IN TABLESPACE ts SET TABLESPACE ts2",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		rel := c.GetRelation("pg_temp", "a")
		if rel == nil {
			rel = c.GetRelation("", "a")
		}
		if rel == nil || rel.Tablespace != "ts" {
			t.Fatal("a bulk move changed a temporary relation's tablespace")
		}
	})

	// A temporary CTAS relation is left out of a bulk move too.
	t.Run("a bulk move leaves a temporary CTAS relation alone", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLESPACE ts2 LOCATION '/tmp/ts2'",
			"CREATE TEMP TABLE a TABLESPACE ts AS SELECT 1",
			"ALTER TABLE ALL IN TABLESPACE ts SET TABLESPACE ts2",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		rel := c.GetRelation("pg_temp", "a")
		if rel == nil {
			rel = c.GetRelation("", "a")
		}
		if rel == nil || rel.Persistence != 't' || rel.Tablespace != "ts" {
			t.Fatal("a bulk move changed a temporary CTAS relation")
		}
	})

	// An index with no tablespace uses the database default, not its table's.
	t.Run("an index uses the database default tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLE a (b int) TABLESPACE ts",
			"CREATE INDEX a_b_idx ON a(b)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if idx := c.schemaByName["public"].Indexes["a_b_idx"]; idx == nil || idx.Tablespace != "" {
			t.Fatal("the index did not use the database default tablespace")
		}
	})

	// A partition's cloned index keeps the parent index's tablespace.
	t.Run("a partition index keeps the parent index's tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLE p (b int) PARTITION BY RANGE (b) TABLESPACE ts",
			"CREATE INDEX p_b_idx ON p(b) TABLESPACE ts",
			"CREATE TABLE c PARTITION OF p FOR VALUES FROM (0) TO (10)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		part := c.schemaByName["public"].Relations["c"]
		if part == nil {
			t.Fatal("partition c was not created")
		}
		for _, idx := range c.indexesByRel[part.OID] {
			if idx.Tablespace != "ts" {
				t.Fatalf("partition index %s has tablespace %q, want ts", idx.Name, idx.Tablespace)
			}
		}
	})

	// A role that still owns a relation cannot be dropped.
	t.Run("a role that owns a relation cannot be dropped", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE TABLE a (b int)",
			"ALTER TABLE a OWNER TO alice",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE alice"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s", code, CodeDependentObjects)
		}
		if !c.roles["alice"] {
			t.Fatal("a failed DROP ROLE removed alice")
		}
	})

	// DROP OWNED drops the owned relation, REASSIGN moves it, and a role
	// rename follows both the registry and the objects it owns.
	t.Run("role ownership changes follow DROP OWNED, REASSIGN and RENAME", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"CREATE TABLE a (b int)",
			"ALTER TABLE a OWNER TO alice",
			"REASSIGN OWNED BY alice TO bob",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.OwnerName != "bob" {
			t.Fatal("REASSIGN OWNED did not move the table")
		}
		if code := simulationCatalogCode(t, c, "ALTER ROLE bob RENAME TO carol"); code != "0" {
			t.Fatalf("catalog refused ALTER ROLE RENAME with %s", code)
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.OwnerName != "carol" {
			t.Fatal("ALTER ROLE RENAME did not move the table")
		}
		if code := simulationCatalogCode(t, c, "DROP OWNED BY carol"); code != "0" {
			t.Fatalf("catalog refused DROP OWNED with %s", code)
		}
		if c.schemaByName["public"].Relations["a"] != nil {
			t.Fatal("DROP OWNED kept the owned table")
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE carol"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE after DROP OWNED with %s", code)
		}
	})

	t.Run("a reserved role name is refused", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, "CREATE ROLE pg_app"); code != CodeReservedName {
			t.Fatalf("catalog answered %s, want %s", code, CodeReservedName)
		}
	})

	t.Run("the current role cannot be dropped", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, "DROP ROLE postgres"); code != CodeObjectNotInPrerequisiteState {
			t.Fatalf("catalog answered %s, want %s", code, CodeObjectNotInPrerequisiteState)
		}
	})

	// A multi-role DROP resolves every role before removing any.
	t.Run("a failed DROP ROLE leaves the earlier roles", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, "CREATE ROLE alice"); code != "0" {
			t.Fatalf("catalog refused CREATE ROLE with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE alice, missing"); code != CodeUndefinedObject {
			t.Fatalf("catalog answered %s, want %s", code, CodeUndefinedObject)
		}
		if !c.roles["alice"] {
			t.Fatal("a failed DROP ROLE removed alice")
		}
	})

	// A failed constraint tablespace check leaves the column as it was.
	t.Run("a failed primary key tablespace check keeps the column nullable", func(t *testing.T) {
		c := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c, "CREATE TABLE a (b int)"); code != "0" {
			t.Fatalf("catalog refused CREATE TABLE with %s", code)
		}
		if code := simulationCatalogCode(t, c, "ALTER TABLE a ADD PRIMARY KEY (b) USING INDEX TABLESPACE missing"); code != CodeUndefinedObject {
			t.Fatalf("catalog answered %s, want %s", code, CodeUndefinedObject)
		}
		rel := c.schemaByName["public"].Relations["a"]
		if rel == nil || rel.Columns[rel.colByName["b"]].NotNull {
			t.Fatal("a failed ALTER TABLE left b NOT NULL")
		}
	})

	// SET TABLESPACE is only for tables, materialized views and indexes.
	t.Run("SET TABLESPACE on a view", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE a (b int)",
			"CREATE VIEW v AS SELECT b FROM a",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "ALTER VIEW v SET TABLESPACE pg_default"); code != CodeWrongObjectType {
			t.Fatalf("catalog answered %s, want %s", code, CodeWrongObjectType)
		}
	})

	// A bulk move touches only the object class it names, and treats the
	// empty tablespace as pg_default.
	t.Run("bulk moves touch only their object class", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLESPACE ts2 LOCATION '/tmp/ts2'",
			"CREATE TABLE a (b int) TABLESPACE ts",
			"CREATE INDEX a_b_idx ON a(b) TABLESPACE ts",
			"CREATE TABLE d (b int)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "ALTER INDEX ALL IN TABLESPACE ts SET TABLESPACE pg_default"); code != "0" {
			t.Fatalf("catalog refused the index move with %s", code)
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.Tablespace != "ts" {
			t.Fatalf("the index move changed the table's tablespace")
		}
		if idx := c.schemaByName["public"].Indexes["a_b_idx"]; idx == nil || idx.Tablespace != "" {
			t.Fatalf("the index move did not set the default tablespace")
		}
		if code := simulationCatalogCode(t, c, "ALTER TABLE ALL IN TABLESPACE pg_default SET TABLESPACE ts2"); code != "0" {
			t.Fatalf("catalog refused the table move with %s", code)
		}
		if rel := c.schemaByName["public"].Relations["d"]; rel == nil || rel.Tablespace != "ts2" {
			t.Fatalf("the table move missed a table in the default tablespace")
		}
	})

	// A constraint's backing index keeps the tablespace the constraint named.
	t.Run("a constraint index keeps its tablespace", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLE a (b int, UNIQUE (b) USING INDEX TABLESPACE ts)",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		found := false
		for _, idx := range c.schemaByName["public"].Indexes {
			if idx.Tablespace == "ts" {
				found = true
			}
		}
		if !found {
			t.Fatal("the constraint index did not keep its tablespace")
		}
		if code := simulationCatalogCode(t, c, "DROP TABLESPACE ts"); code != CodeObjectNotInPrerequisiteState {
			t.Fatalf("catalog answered %s, want %s", code, CodeObjectNotInPrerequisiteState)
		}
	})

	// Renaming a tablespace updates the objects stored in it.
	t.Run("renaming a tablespace updates its objects", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE old LOCATION '/tmp/old'",
			"CREATE TABLE a (b int) TABLESPACE old",
			"ALTER TABLESPACE old RENAME TO new",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if rel := c.schemaByName["public"].Relations["a"]; rel == nil || rel.Tablespace != "new" {
			t.Fatal("the tablespace rename did not move the table with it")
		}
		if code := simulationCatalogCode(t, c, "DROP TABLESPACE new"); code != CodeObjectNotInPrerequisiteState {
			t.Fatalf("catalog answered %s, want %s", code, CodeObjectNotInPrerequisiteState)
		}
	})

	// A tablespace that still holds a table cannot be dropped.
	t.Run("a non-empty tablespace cannot be dropped", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"CREATE TABLE a (b int) TABLESPACE ts",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP TABLESPACE ts"); code != CodeObjectNotInPrerequisiteState {
			t.Fatalf("catalog answered %s, want %s", code, CodeObjectNotInPrerequisiteState)
		}
		if code := simulationCatalogCode(t, c, "DROP TABLE a"); code != "0" {
			t.Fatalf("catalog refused DROP TABLE a with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP TABLESPACE ts"); code != "0" {
			t.Fatalf("catalog refused the now-empty DROP TABLESPACE ts with %s", code)
		}
	})

	// DROP OWNED preflights the entire deletion set before mutating: internal
	// dependencies among owned tables, views, FK constraints, functions, and
	// types succeed regardless of order, while an external dependency aborts
	// without deleting unrelated owned objects.
	t.Run("DROP OWNED preflights the complete owned set", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"SET ROLE alice",
			"CREATE TYPE mood AS ENUM ('ok')",
			"CREATE FUNCTION check_ok(mood) RETURNS bool LANGUAGE sql AS 'SELECT true'",
			"CREATE DOMAIN valid_mood AS mood CHECK (check_ok(VALUE))",
			"CREATE TABLE parent_t (id int PRIMARY KEY, m valid_mood)",
			"CREATE TABLE child_t (id int REFERENCES parent_t(id))",
			"CREATE VIEW v_owned AS SELECT id FROM parent_t",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP OWNED BY alice RESTRICT"); code != "0" {
			t.Fatalf("catalog refused intra-set DROP OWNED with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE alice"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE alice with %s", code)
		}

		c2 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"SET ROLE alice",
			"CREATE TABLE unrelated_t (id int)",
			"CREATE FUNCTION f_ext() RETURNS int LANGUAGE sql AS 'SELECT 1'",
			"SET ROLE bob",
			"CREATE VIEW v_ext AS SELECT f_ext()",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c2, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c2, "DROP OWNED BY alice RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s", code, CodeDependentObjects)
		}
		if c2.schemaByName["public"].Relations["unrelated_t"] == nil {
			t.Fatal("failed DROP OWNED deleted unrelated_t")
		}
	})

	// Ordinary DROP TYPE clears ownership for enums, domains, and ranges.
	t.Run("DROP TYPE clears enum, domain and range ownership", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"SET ROLE alice",
			"CREATE TYPE e AS ENUM ('a')",
			"CREATE DOMAIN d AS int",
			"CREATE TYPE r AS RANGE (subtype = int4)",
			"RESET ROLE",
			"DROP TYPE e",
			"DROP DOMAIN d",
			"DROP TYPE r",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE alice"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE alice after DROP TYPE with %s", code)
		}
	})

	// Grants, policies, schemas, sequences, types, functions, and tablespaces
	// participate in DROP ROLE, ALTER ... OWNER TO, REASSIGN OWNED, DROP OWNED,
	// and ALTER ROLE RENAME.
	t.Run("role dependencies cover grants, policies, sequences, owners and tablespaces", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"CREATE TABLE t (a int)",
			"GRANT SELECT ON t TO alice",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		// #103 & #112: grant blocks DROP ROLE, and REASSIGN OWNED leaves ACLs on alice.
		if code := simulationCatalogCode(t, c, "REASSIGN OWNED BY alice TO bob"); code != "0" {
			t.Fatalf("catalog refused REASSIGN OWNED with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE alice"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s while grant remains", code, CodeDependentObjects)
		}
		// #104: renaming alice rewrites ACL grantees so carol retains the grant.
		if code := simulationCatalogCode(t, c, "ALTER ROLE alice RENAME TO carol"); code != "0" {
			t.Fatalf("catalog refused ALTER ROLE RENAME with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE carol"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s after rename", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c, "DROP OWNED BY carol"); code != "0" {
			t.Fatalf("catalog refused DROP OWNED BY carol with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE carol"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE carol after DROP OWNED with %s", code)
		}

		// #108, #113, #114: tablespace ownership is preserved on DROP OWNED,
		// updated by ALTER TABLESPACE OWNER TO, and moved by REASSIGN OWNED.
		for _, stmt := range []string{
			"CREATE ROLE ts_owner",
			"CREATE TABLESPACE ts LOCATION '/tmp/ts'",
			"ALTER TABLESPACE ts OWNER TO ts_owner",
			"DROP OWNED BY ts_owner",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if !c.tablespaces["ts"] {
			t.Fatal("DROP OWNED removed tablespace ts")
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE ts_owner"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s while owning tablespace", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c, "REASSIGN OWNED BY ts_owner TO bob"); code != "0" {
			t.Fatalf("catalog refused REASSIGN OWNED for tablespace with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE ts_owner"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE ts_owner after REASSIGN with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE bob"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s for reassigned tablespace owner", code, CodeDependentObjects)
		}

		// #105 & #110: ALTER SEQUENCE OWNER TO updates sequence owner, and
		// renaming to a reserved role name is rejected with 42939.
		for _, stmt := range []string{
			"CREATE ROLE seq_role",
			"CREATE SEQUENCE s",
			"ALTER SEQUENCE s OWNER TO seq_role",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "ALTER ROLE seq_role RENAME TO pg_bad"); code != CodeReservedName {
			t.Fatalf("catalog answered %s, want %s", code, CodeReservedName)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE seq_role"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s while owning sequence", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c, "DROP OWNED BY seq_role"); code != "0" {
			t.Fatalf("catalog refused DROP OWNED BY seq_role with %s", code)
		}
		if code := simulationCatalogCode(t, c, "DROP ROLE seq_role"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE seq_role with %s", code)
		}
	})

	// #106, #107, #109, #116: partition tablespace precedence, storage-free
	// composite types, dropped default_tablespace fallback, and temp indexes.
	t.Run("tablespace fallbacks for partitions, composite types and temp indexes", func(t *testing.T) {
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE parent_ts LOCATION '/tmp/parent_ts'",
			"CREATE TABLESPACE child_ts LOCATION '/tmp/child_ts'",
			"CREATE TABLESPACE temp_ts LOCATION '/tmp/temp_ts'",
			"CREATE TABLE p_with_ts (a int) PARTITION BY RANGE (a) TABLESPACE parent_ts",
			"CREATE TABLE p_no_ts (a int) PARTITION BY RANGE (a)",
			"SET default_tablespace = child_ts",
			"CREATE TABLE c_from_parent PARTITION OF p_with_ts FOR VALUES FROM (0) TO (10)",
			"CREATE TABLE c_from_default PARTITION OF p_no_ts FOR VALUES FROM (0) TO (10)",
			"SET default_tablespace = pg_global",
			"CREATE TABLE c_parent_beats_global PARTITION OF p_with_ts FOR VALUES FROM (10) TO (20)",
			// A composite type is placed in the default tablespace too,
			// and refused pg_global (22023 on postgres:17.12).
			"CREATE TYPE ct AS (a int)",
			"SET default_tablespace = temp_ts",
			"DROP TABLESPACE temp_ts",
			"CREATE TABLE after_drop (a int)",
			"CREATE TEMP TABLE tt (a int) TABLESPACE child_ts",
			"CREATE INDEX tt_a_idx ON tt (a)",
		} {
			want := "0"
			if stmt == "CREATE TYPE ct AS (a int)" {
				want = CodeInvalidParameterValue
			}
			if code := simulationCatalogCode(t, c, stmt); code != want {
				t.Fatalf("%s answered %s, want %s", stmt, code, want)
			}
		}
		if got := c.schemaByName["public"].Relations["c_from_parent"].Tablespace; got != "parent_ts" {
			t.Fatalf("c_from_parent tablespace = %q, want parent_ts", got)
		}
		if got := c.schemaByName["public"].Relations["c_from_default"].Tablespace; got != "child_ts" {
			t.Fatalf("c_from_default tablespace = %q, want child_ts", got)
		}
		if got := c.schemaByName["public"].Relations["c_parent_beats_global"].Tablespace; got != "parent_ts" {
			t.Fatalf("c_parent_beats_global tablespace = %q, want parent_ts", got)
		}
		if got := c.schemaByName["public"].Relations["after_drop"].Tablespace; got != "" {
			t.Fatalf("after_drop tablespace = %q, want empty default", got)
		}
		tt := c.GetRelation("pg_temp", "tt")
		if tt == nil {
			tt = c.GetRelation("", "tt")
		}
		if tt == nil {
			t.Fatal("temp table tt not found")
		}
		for _, idx := range c.indexesByRel[tt.OID] {
			if idx.Tablespace != "" {
				t.Fatalf("temp index %s tablespace = %q, want empty default", idx.Name, idx.Tablespace)
			}
		}
	})

	// #117, #118, #119, #120, #121: table-owned sequence owners, public and
	// implicit-owner schemas in DROP OWNED, owned table row-type dependents,
	// and snapshot-discovered owner roles.
	t.Run("table-owned sequences, schema ownership, row-type deps and snapshot owners", func(t *testing.T) {
		// #117: table-owned sequences reject independent owner changes (0A000)
		// while allowing a no-op owner change to the existing owner.
		c := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE TABLE t (id serial)",
			"ALTER SEQUENCE t_id_seq OWNER TO CURRENT_USER",
		} {
			if code := simulationCatalogCode(t, c, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c, "ALTER SEQUENCE t_id_seq OWNER TO alice"); code != CodeFeatureNotSupported {
			t.Fatalf("catalog answered %s, want %s", code, CodeFeatureNotSupported)
		}
		if code := simulationCatalogCode(t, c, "ALTER TABLE t_id_seq OWNER TO alice"); code != CodeFeatureNotSupported {
			t.Fatalf("catalog answered %s, want %s", code, CodeFeatureNotSupported)
		}

		// #118 & #119: schemas created without AUTHORIZATION record the current
		// role, and DROP OWNED drops owned schemas including public.
		c2 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"SET ROLE alice",
			"CREATE SCHEMA s_implicit",
			"RESET ROLE",
			"ALTER SCHEMA public OWNER TO alice",
		} {
			if code := simulationCatalogCode(t, c2, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c2, "DROP ROLE alice"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s while owning schemas", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c2, "DROP OWNED BY alice"); code != "0" {
			t.Fatalf("catalog refused DROP OWNED BY alice with %s", code)
		}
		if c2.schemaByName["s_implicit"] != nil || c2.schemaByName["public"] != nil {
			t.Fatal("DROP OWNED BY alice kept owned schema")
		}
		if code := simulationCatalogCode(t, c2, "DROP ROLE alice"); code != "0" {
			t.Fatalf("catalog refused DROP ROLE alice after dropping owned schemas with %s", code)
		}

		// #120: external tables using an owned ordinary table's composite row
		// type block DROP OWNED RESTRICT without partial deletion.
		c3 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"SET ROLE alice",
			"CREATE TABLE keep_me (id int)",
			"CREATE TABLE a_row (id int)",
			"SET ROLE bob",
			"CREATE TABLE b_uses_a (x a_row)",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c3, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c3, "DROP OWNED BY alice RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("catalog answered %s, want %s when external table uses row type", code, CodeDependentObjects)
		}
		if c3.schemaByName["public"].Relations["a_row"] == nil || c3.schemaByName["public"].Relations["keep_me"] == nil {
			t.Fatal("failed DROP OWNED deleted owned tables despite external row-type dependency")
		}

		// #121: snapshot-loaded owners register in c.roles so CREATE ROLE sees
		// duplicates and DROP ROLE checks dependencies.
		c4 := NewWithVersion(PG17)
		_, err := c4.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{
			Schemas: []*metadata.SchemaMetadata{{
				Name: "public",
				Tables: []*metadata.TableMetadata{{
					Name:    "snap_t",
					Owner:   "alice",
					Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer"}},
				}},
			}},
		}, LoadMetadataOptions{Full: true})
		if err != nil {
			t.Fatalf("LoadMetadata: %v", err)
		}
		if code := simulationCatalogCode(t, c4, "CREATE ROLE alice"); code != CodeDuplicateObject {
			t.Fatalf("snapshot CREATE ROLE alice answered %s, want %s", code, CodeDuplicateObject)
		}
		if code := simulationCatalogCode(t, c4, "DROP ROLE alice"); code != CodeDependentObjects {
			t.Fatalf("snapshot DROP ROLE alice answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c4, "DROP OWNED BY alice"); code != "0" {
			t.Fatalf("snapshot DROP OWNED BY alice answered %s, want 0", code)
		}
		if code := simulationCatalogCode(t, c4, "DROP ROLE alice"); code != "0" {
			t.Fatalf("snapshot DROP ROLE alice after DROP OWNED answered %s, want 0", code)
		}

		// #122: snapshot database owner blocks DROP ROLE, survives DROP OWNED,
		// and follows RENAME and REASSIGN OWNED.
		c5 := NewWithVersion(PG17)
		_, err = c5.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{
			Name:    "appdb",
			Owner:   "db_alice",
			Schemas: []*metadata.SchemaMetadata{{Name: "public"}},
		}, LoadMetadataOptions{Full: true})
		if err != nil {
			t.Fatalf("LoadMetadata db owner: %v", err)
		}
		if code := simulationCatalogCode(t, c5, "CREATE ROLE bob"); code != "0" {
			t.Fatalf("CREATE ROLE bob: %s", code)
		}
		if code := simulationCatalogCode(t, c5, "DROP OWNED BY db_alice"); code != "0" {
			t.Fatalf("DROP OWNED BY db_alice: %s", code)
		}
		if code := simulationCatalogCode(t, c5, "DROP ROLE db_alice"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE db_alice answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c5, "ALTER ROLE db_alice RENAME TO db_carol"); code != "0" {
			t.Fatalf("RENAME db_alice: %s", code)
		}
		if code := simulationCatalogCode(t, c5, "DROP ROLE db_carol"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE db_carol answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c5, "REASSIGN OWNED BY db_carol TO bob"); code != "0" {
			t.Fatalf("REASSIGN db_carol: %s", code)
		}
		if code := simulationCatalogCode(t, c5, "DROP ROLE db_carol"); code != "0" {
			t.Fatalf("DROP ROLE db_carol after REASSIGN answered %s, want 0", code)
		}
		if code := simulationCatalogCode(t, c5, "DROP ROLE bob"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE bob answered %s, want %s", code, CodeDependentObjects)
		}

		// #125: non-index CHECK constraints on storage-free foreign tables do
		// not validate default_tablespace as an index would. The foreign
		// table itself is placed in it, and refused pg_global as every
		// relation DefineRelation creates is (22023 on postgres:17.12).
		c6 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE ft_ts LOCATION '/tmp/ft_ts'",
			"SET default_tablespace = ft_ts",
			"CREATE FOREIGN DATA WRAPPER dummy",
			"CREATE SERVER srv FOREIGN DATA WRAPPER dummy",
			"CREATE FOREIGN TABLE ft_chk (a int CHECK (a > 0)) SERVER srv",
		} {
			if code := simulationCatalogCode(t, c6, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c6, "SET default_tablespace = pg_global"); code != "0" {
			t.Fatalf("SET default_tablespace = pg_global answered %s", code)
		}
		if code := simulationCatalogCode(t, c6, "CREATE FOREIGN TABLE ft_global (a int CHECK (a > 0)) SERVER srv"); code != CodeInvalidParameterValue {
			t.Fatalf("CREATE FOREIGN TABLE under pg_global answered %s, want %s", code, CodeInvalidParameterValue)
		}

		// #126: DROP TABLE ... CASCADE takes the columns of its row type,
		// not their tables.
		c7 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE hop_a (x int)",
			"CREATE TABLE hop_b (x hop_a)",
			"CREATE TABLE hop_c (x hop_b)",
			"DROP TABLE hop_a CASCADE",
		} {
			if code := simulationCatalogCode(t, c7, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		hopB, hopC := c7.schemaByName["public"].Relations["hop_b"], c7.schemaByName["public"].Relations["hop_c"]
		if hopB == nil || len(hopB.Columns) != 0 || hopC == nil || len(hopC.Columns) != 1 {
			t.Fatal("DROP TABLE hop_a CASCADE should drop column x of hop_b alone")
		}

		// #127: CREATE SCHEMA ... AUTHORIZATION looks the role up first, so
		// a role the catalog does not hold is refused (42704 on
		// postgres:12.22 and postgres:18.7), and one CREATE ROLE made is taken.
		c8 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c8, "CREATE SCHEMA auth_s AUTHORIZATION auth_role"); code != CodeUndefinedObject {
			t.Fatalf("CREATE SCHEMA AUTHORIZATION of a missing role answered %s, want %s", code, CodeUndefinedObject)
		}
		if code := simulationCatalogCode(t, c8, "CREATE ROLE auth_role"); code != "0" {
			t.Fatalf("CREATE ROLE auth_role answered %s", code)
		}
		if code := simulationCatalogCode(t, c8, "CREATE SCHEMA auth_s AUTHORIZATION auth_role"); code != "0" {
			t.Fatalf("CREATE SCHEMA AUTHORIZATION: %s", code)
		}
		if code := simulationCatalogCode(t, c8, "DROP OWNED BY auth_role"); code != "0" {
			t.Fatalf("DROP OWNED BY auth_role: %s", code)
		}
		if code := simulationCatalogCode(t, c8, "DROP ROLE auth_role"); code != "0" {
			t.Fatalf("DROP ROLE auth_role: %s", code)
		}

		// #128: LoadMetadata after SetSessionUser does not invent session-user
		// ownership for snapshot objects whose Owner field is empty.
		c9 := NewWithVersion(PG17)
		c9.SetSessionUser("alice")
		_, err = c9.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{
			Schemas: []*metadata.SchemaMetadata{{
				Name: "public",
				Tables: []*metadata.TableMetadata{{
					Name:    "unowned_snap_t",
					Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer"}},
				}},
			}},
		}, LoadMetadataOptions{Full: true})
		if err != nil {
			t.Fatalf("LoadMetadata unowned: %v", err)
		}
		if code := simulationCatalogCode(t, c9, "DROP OWNED BY alice"); code != "0" {
			t.Fatalf("DROP OWNED BY alice on unowned snapshot: %s", code)
		}
		if c9.schemaByName["public"].Relations["unowned_snap_t"] == nil {
			t.Fatal("DROP OWNED BY alice deleted snapshot table with empty Owner")
		}

		// #129: extensions track ownership and drop with their members as one
		// unit during DROP OWNED.
		c10 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE ext_role",
			"SET ROLE ext_role",
			"CREATE EXTENSION citext",
			"RESET ROLE",
			"CREATE TABLE ext_dep_t (c citext)",
		} {
			if code := simulationCatalogCode(t, c10, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c10, "DROP OWNED BY ext_role RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED on in-use extension answered %s, want %s", code, CodeDependentObjects)
		}
		if c10.extByName["citext"] == nil {
			t.Fatal("failed DROP OWNED unregistered citext")
		}
		if code := simulationCatalogCode(t, c10, "DROP TABLE ext_dep_t"); code != "0" {
			t.Fatalf("DROP TABLE ext_dep_t: %s", code)
		}
		if code := simulationCatalogCode(t, c10, "DROP OWNED BY ext_role RESTRICT"); code != "0" {
			t.Fatalf("DROP OWNED BY ext_role: %s", code)
		}
		if c10.extByName["citext"] != nil {
			t.Fatal("DROP OWNED left citext registered in extByName")
		}
		if code := simulationCatalogCode(t, c10, "DROP ROLE ext_role"); code != "0" {
			t.Fatalf("DROP ROLE ext_role: %s", code)
		}

		// #132: an external index on an extension operator class is a RESTRICT
		// dependent, and CASCADE drops it.
		c13 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION pg_trgm",
			"CREATE TABLE trgm_t (t text)",
			"CREATE INDEX trgm_idx ON trgm_t USING gin (t gin_trgm_ops)",
		} {
			if code := simulationCatalogCode(t, c13, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c13, "DROP EXTENSION pg_trgm"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION on an index-using opclass answered %s, want %s", code, CodeDependentObjects)
		}
		if c13.extByName["pg_trgm"] == nil || c13.schemaByName["public"].Indexes["trgm_idx"] == nil {
			t.Fatal("failed DROP EXTENSION pg_trgm changed the catalog")
		}
		if code := simulationCatalogCode(t, c13, "DROP EXTENSION pg_trgm CASCADE"); code != "0" {
			t.Fatalf("DROP EXTENSION pg_trgm CASCADE: %s", code)
		}
		if c13.extByName["pg_trgm"] != nil || c13.schemaByName["public"].Indexes["trgm_idx"] != nil {
			t.Fatal("DROP EXTENSION pg_trgm CASCADE left the extension or its opclass index")
		}

		// #133: extension-owned operators leave the catalog with the extension.
		c14 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c14, "CREATE EXTENSION pg_trgm"); code != "0" {
			t.Fatalf("CREATE EXTENSION pg_trgm: %s", code)
		}
		pctBefore := len(c14.operByKey[operKey{name: "%", left: TEXTOID, right: TEXTOID}])
		if pctBefore == 0 {
			t.Fatal("pg_trgm did not register its % operator")
		}
		if code := simulationCatalogCode(t, c14, "DROP EXTENSION pg_trgm"); code != "0" {
			t.Fatalf("DROP EXTENSION pg_trgm: %s", code)
		}
		if ops := c14.operByKey[operKey{name: "%", left: TEXTOID, right: TEXTOID}]; len(ops) != 0 {
			t.Fatalf("DROP EXTENSION left %d %% operators in operByKey", len(ops))
		}
		if code := simulationCatalogCode(t, c14, "CREATE EXTENSION pg_trgm"); code != "0" {
			t.Fatalf("recreating pg_trgm: %s", code)
		}
		if ops := c14.operByKey[operKey{name: "%", left: TEXTOID, right: TEXTOID}]; len(ops) != pctBefore {
			t.Fatalf("recreated pg_trgm registered %d %% operators, want %d", len(ops), pctBefore)
		}

		// #134: DROP OWNED of an extension owner preflights indexes that use
		// the extension's operator class, and CASCADE drops them.
		c15 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE ext_role",
			"SET ROLE ext_role",
			"CREATE EXTENSION pg_trgm",
			"RESET ROLE",
			"CREATE TABLE owned_trgm_t (t text)",
			"CREATE INDEX owned_trgm_idx ON owned_trgm_t USING gin (t gin_trgm_ops)",
		} {
			if code := simulationCatalogCode(t, c15, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c15, "DROP OWNED BY ext_role RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED on an extension with an opclass index answered %s, want %s", code, CodeDependentObjects)
		}
		if c15.extByName["pg_trgm"] == nil || c15.schemaByName["public"].Indexes["owned_trgm_idx"] == nil {
			t.Fatal("failed DROP OWNED changed the extension or its index")
		}
		if code := simulationCatalogCode(t, c15, "DROP OWNED BY ext_role CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED BY ext_role CASCADE: %s", code)
		}
		if c15.extByName["pg_trgm"] != nil || c15.schemaByName["public"].Indexes["owned_trgm_idx"] != nil {
			t.Fatal("DROP OWNED CASCADE left the extension or its opclass index")
		}

		// #143 & #139: an index that names no opclass depends on the default one
		// its access method resolves for the column type, and an unqualified
		// name resolves through the search path.
		c16 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION btree_gin",
			"CREATE TABLE opc_t (t text)",
			"CREATE INDEX opc_idx ON opc_t USING gin (t)",
		} {
			if code := simulationCatalogCode(t, c16, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c16, "DROP EXTENSION btree_gin"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION btree_gin over a default opclass answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c16, "DROP EXTENSION btree_gin CASCADE"); code != "0" {
			t.Fatalf("DROP EXTENSION btree_gin CASCADE: %s", code)
		}
		if c16.schemaByName["public"].Indexes["opc_idx"] != nil {
			t.Fatal("CASCADE left the index that used the extension's default opclass")
		}

		// #136: ALTER DATABASE naming a database a snapshot does not hold is
		// 3D000, not a silent reuse of the loaded database's owner.
		c17 := NewWithVersion(PG17)
		_, err = c17.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{
			Owner:   "db_alice",
			Schemas: []*metadata.SchemaMetadata{{Name: "public"}},
		}, LoadMetadataOptions{Full: true})
		if err != nil {
			t.Fatalf("LoadMetadata: %v", err)
		}
		if code := simulationCatalogCode(t, c17, "CREATE ROLE bob"); code != "0" {
			t.Fatalf("CREATE ROLE bob: %s", code)
		}
		if code := simulationCatalogCode(t, c17, "ALTER DATABASE missing OWNER TO bob"); code != CodeInvalidCatalogName {
			t.Fatalf("ALTER DATABASE missing answered %s, want %s", code, CodeInvalidCatalogName)
		}
		if c17.databaseOwners["\x00current"] != "db_alice" {
			t.Fatalf("failed ALTER DATABASE changed the loaded owner to %q", c17.databaseOwners["\x00current"])
		}

		// #137: dropping an extension from a clone leaves the source intact.
		c18 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c18, "CREATE EXTENSION pg_trgm"); code != "0" {
			t.Fatalf("CREATE EXTENSION pg_trgm: %s", code)
		}
		clone := c18.Clone()
		if code := simulationCatalogCode(t, clone, "DROP EXTENSION pg_trgm"); code != "0" {
			t.Fatalf("clone DROP EXTENSION pg_trgm: %s", code)
		}
		if ops := c18.operByKey[operKey{name: "%", left: TEXTOID, right: TEXTOID}]; len(ops) == 0 {
			t.Fatal("clone DROP EXTENSION removed the source catalog's operators")
		}

		// #138: event-trigger ownership participates in the role lifecycle.
		c19 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"CREATE FUNCTION evt_fn() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END'",
			"SET ROLE alice",
			"CREATE EVENT TRIGGER evt_owned ON ddl_command_start EXECUTE FUNCTION evt_fn()",
			"RESET ROLE",
			"ALTER FUNCTION evt_fn() OWNER TO bob",
		} {
			if code := simulationCatalogCode(t, c19, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c19, "DROP ROLE alice"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE alice with an event trigger answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c19, "DROP OWNED BY alice"); code != "0" {
			t.Fatalf("DROP OWNED BY alice: %s", code)
		}
		if c19.eventTriggerByName["evt_owned"] != nil {
			t.Fatal("DROP OWNED left the owned event trigger")
		}
		if code := simulationCatalogCode(t, c19, "DROP ROLE alice"); code != "0" {
			t.Fatalf("DROP ROLE alice after DROP OWNED answered %s, want 0", code)
		}

		// #140: a user-defined operator records its owner and participates in
		// the role lifecycle.
		c20 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE FUNCTION op_cmp(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"SET ROLE alice",
			"CREATE OPERATOR === (LEFTARG = int, RIGHTARG = int, PROCEDURE = op_cmp)",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c20, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c20, "DROP ROLE alice"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE alice with an operator answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c20, "DROP OWNED BY alice"); code != "0" {
			t.Fatalf("DROP OWNED BY alice: %s", code)
		}
		if ops := c20.operByKey[operKey{name: "===", left: INT4OID, right: INT4OID}]; len(ops) != 0 {
			t.Fatalf("DROP OWNED left %d owned operators", len(ops))
		}
		if code := simulationCatalogCode(t, c20, "DROP ROLE alice"); code != "0" {
			t.Fatalf("DROP ROLE alice after DROP OWNED answered %s, want 0", code)
		}

		// #141: DROP SCHEMA ... CASCADE routes a contained extension through the
		// extension's CASCADE path, so an external index on its opclass goes too.
		c21 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA ext_s",
			"CREATE EXTENSION pg_trgm SCHEMA ext_s",
			"CREATE TABLE schema_cascade_t (t text)",
			"CREATE INDEX schema_cascade_idx ON schema_cascade_t USING gist (t ext_s.gist_trgm_ops)",
			"DROP SCHEMA ext_s CASCADE",
		} {
			if code := simulationCatalogCode(t, c21, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if c21.extByName["pg_trgm"] != nil {
			t.Fatal("DROP SCHEMA CASCADE left the extension registered")
		}
		if c21.schemaByName["public"].Indexes["schema_cascade_idx"] != nil {
			t.Fatal("DROP SCHEMA CASCADE left the index that used the extension's opclass")
		}

		// #142: casts an extension created leave castIndex with the extension.
		c22 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION citext",
			"CREATE TABLE cast_t (c citext)",
		} {
			if code := simulationCatalogCode(t, c22, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		castsBefore := len(c22.castIndex)
		if castsBefore == 0 {
			t.Fatal("citext registered no casts")
		}
		if code := simulationCatalogCode(t, c22, "DROP TABLE cast_t"); code != "0" {
			t.Fatalf("DROP TABLE cast_t: %s", code)
		}
		if code := simulationCatalogCode(t, c22, "DROP EXTENSION citext"); code != "0" {
			t.Fatalf("DROP EXTENSION citext: %s", code)
		}
		if len(c22.castIndex) != len(BuiltinCasts) {
			t.Fatalf("DROP EXTENSION left %d casts, want %d built-in", len(c22.castIndex), len(BuiltinCasts))
		}
		if code := simulationCatalogCode(t, c22, "CREATE EXTENSION citext"); code != "0" {
			t.Fatalf("recreating citext: %s", code)
		}

		// #144: ALTER OPERATOR / ALTER EVENT TRIGGER OWNER TO move tracked
		// ownership, so the old owner can be dropped and the new one cannot.
		// An event trigger's owner must be a superuser.
		c23 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice SUPERUSER",
			"CREATE ROLE bob SUPERUSER",
			"CREATE FUNCTION own_cmp(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"CREATE FUNCTION own_evt() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END'",
			"SET ROLE alice",
			"CREATE OPERATOR ==>> (LEFTARG = int, RIGHTARG = int, PROCEDURE = own_cmp)",
			"CREATE EVENT TRIGGER own_evt_trig ON ddl_command_start EXECUTE FUNCTION own_evt()",
			"RESET ROLE",
			"ALTER OPERATOR ==>> (int, int) OWNER TO bob",
			"ALTER EVENT TRIGGER own_evt_trig OWNER TO bob",
		} {
			if code := simulationCatalogCode(t, c23, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c23, "DROP ROLE alice"); code != "0" {
			t.Fatalf("DROP ROLE alice after ownership transfer answered %s, want 0", code)
		}
		if code := simulationCatalogCode(t, c23, "DROP ROLE bob"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE bob after ownership transfer answered %s, want %s", code, CodeDependentObjects)
		}

		// #145: an unqualified type or routine owner target resolves through the
		// search path, not to the first schema.
		c24 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"CREATE SCHEMA s1",
			"CREATE SCHEMA s2",
			"SET search_path = s1, s2",
			"CREATE TYPE s2.mood2 AS ENUM ('ok')",
			"CREATE FUNCTION s2.sp_fn() RETURNS int LANGUAGE sql AS 'SELECT 1'",
			"SET ROLE alice",
		} {
			if code := simulationCatalogCode(t, c24, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		// Give alice ownership through ALTER ... OWNER TO in the later schema.
		if code := simulationCatalogCode(t, c24, "ALTER TYPE mood2 OWNER TO alice"); code != "0" {
			t.Fatalf("ALTER TYPE through the search path answered %s", code)
		}
		if code := simulationCatalogCode(t, c24, "ALTER FUNCTION sp_fn() OWNER TO alice"); code != "0" {
			t.Fatalf("ALTER FUNCTION through the search path answered %s", code)
		}

		// #146: SET ROLE refuses a role the catalog does not hold.
		c25 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c25, "SET ROLE ghost"); code != CodeUndefinedObject {
			t.Fatalf("SET ROLE ghost answered %s, want %s", code, CodeUndefinedObject)
		}
		if c25.currentUser != "" {
			t.Fatalf("failed SET ROLE changed the current user to %q", c25.currentUser)
		}

		// #147: DROP OWNED removes an owned event trigger together with the
		// function it calls under RESTRICT.
		c26 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE evt_role",
			"SET ROLE evt_role",
			"CREATE FUNCTION evt_role_fn() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END'",
			"CREATE EVENT TRIGGER evt_role_trig ON ddl_command_start EXECUTE FUNCTION evt_role_fn()",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c26, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c26, "DROP OWNED BY evt_role RESTRICT"); code != "0" {
			t.Fatalf("DROP OWNED on an owned event trigger answered %s, want 0", code)
		}
		if c26.eventTriggerByName["evt_role_trig"] != nil || len(c26.userProcs) != 0 {
			t.Fatal("DROP OWNED left the owned event trigger or its function")
		}

		// #148: a grant's grantor is a role dependency and DROP OWNED revokes it.
		c27 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"CREATE ROLE carol",
			"CREATE TABLE acl_t (id int)",
			"SET ROLE alice",
			"GRANT SELECT ON acl_t TO carol",
			"RESET ROLE",
			"ALTER TABLE acl_t OWNER TO bob",
		} {
			if code := simulationCatalogCode(t, c27, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c27, "DROP ROLE alice"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE alice as grantor answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c27, "DROP OWNED BY alice"); code != "0" {
			t.Fatalf("DROP OWNED BY alice: %s", code)
		}
		if len(c27.grants) != 0 {
			t.Fatalf("DROP OWNED left %d grants issued by alice", len(c27.grants))
		}
		if code := simulationCatalogCode(t, c27, "DROP ROLE alice"); code != "0" {
			t.Fatalf("DROP ROLE alice after DROP OWNED answered %s, want 0", code)
		}

		// #149: an exclusion constraint's backing index depends on the operator
		// class its elements name.
		c28 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION pg_trgm",
			"CREATE TABLE excl_t (txt text)",
			"ALTER TABLE excl_t ADD CONSTRAINT excl_trgm EXCLUDE USING gist (txt gist_trgm_ops WITH %)",
		} {
			if code := simulationCatalogCode(t, c28, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c28, "DROP EXTENSION pg_trgm"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION over an exclusion index answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c28, "DROP EXTENSION pg_trgm CASCADE"); code != "0" {
			t.Fatalf("DROP EXTENSION pg_trgm CASCADE over an exclusion index answered %s", code)
		}
		if len(c28.schemaByName["public"].Indexes) != 0 {
			t.Fatal("CASCADE left the exclusion constraint's backing index")
		}

		// #152: a failed ALTER INDEX subcommand rolls back an earlier SET
		// TABLESPACE in the same statement.
		c31 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLESPACE alt_ts LOCATION '/tmp/alt_ts'",
			"CREATE TABLE alt_p (a int) PARTITION BY RANGE (a)",
			"CREATE INDEX alt_p_idx ON alt_p (a)",
		} {
			if code := simulationCatalogCode(t, c31, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		// The parser accepts ATTACH PARTITION only as a whole statement, so the
		// two-subcommand form is built here to exercise the catalog's rollback.
		stmt := &nodes.AlterTableStmt{
			Relation: &nodes.RangeVar{Relname: "alt_p_idx"},
			ObjType:  int(nodes.OBJECT_INDEX),
			Cmds: &nodes.List{Items: []nodes.Node{
				&nodes.AlterTableCmd{Subtype: int(nodes.AT_SetTableSpace), Name: "alt_ts"},
				&nodes.AlterTableCmd{Subtype: int(nodes.AT_AttachPartition), Def: &nodes.PartitionCmd{
					Name: &nodes.RangeVar{Relname: "missing_idx"},
				}},
			}},
		}
		if err := c31.ProcessUtility(stmt); err == nil {
			t.Fatal("ALTER INDEX with a missing partition index was accepted")
		}
		if idx := c31.schemaByName["public"].Indexes["alt_p_idx"]; idx == nil || idx.Tablespace != "" {
			t.Fatal("a failed ALTER INDEX kept the new tablespace")
		}

		// #154 & #158: GRANTED BY records the named grantor, and REVOKE removes
		// only that grantor's grant.
		c33 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE grantor_a",
			"CREATE ROLE grantor_b",
			"CREATE ROLE grantee_c",
			"CREATE TABLE g_t (id int)",
		} {
			if code := simulationCatalogCode(t, c33, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c33, "GRANT SELECT ON g_t TO grantee_c GRANTED BY grantor_a"); code != "0" {
			t.Fatalf("GRANT ... GRANTED BY answered %s", code)
		}
		if code := simulationCatalogCode(t, c33, "DROP ROLE grantor_a"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE grantor_a answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c33, "REVOKE SELECT ON g_t FROM grantee_c GRANTED BY grantor_b"); code != "0" {
			t.Fatalf("REVOKE by another grantor answered %s", code)
		}
		if len(c33.grants) != 1 {
			t.Fatalf("REVOKE by another grantor left %d grants, want 1", len(c33.grants))
		}
		if code := simulationCatalogCode(t, c33, "REVOKE SELECT ON g_t FROM grantee_c GRANTED BY grantor_a"); code != "0" {
			t.Fatalf("REVOKE by the grantor answered %s", code)
		}
		if len(c33.grants) != 0 {
			t.Fatal("REVOKE by the grantor left its grant")
		}

		// #157: a loaded catalog still checks sequence/table owner agreement
		// when both owners are known.
		c34 := NewWithVersion(PG17)
		_, err = c34.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{
			Schemas: []*metadata.SchemaMetadata{{
				Name: "public",
				Tables: []*metadata.TableMetadata{{
					Name:    "loaded_t",
					Owner:   "loaded_alice",
					Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer"}},
				}},
			}},
		}, LoadMetadataOptions{Full: true})
		if err != nil {
			t.Fatalf("LoadMetadata: %v", err)
		}
		for _, stmt := range []string{"CREATE ROLE loaded_bob", "CREATE SEQUENCE loaded_seq"} {
			if code := simulationCatalogCode(t, c34, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c34, "ALTER SEQUENCE loaded_seq OWNER TO loaded_bob"); code != "0" {
			t.Fatalf("ALTER SEQUENCE OWNER TO loaded_bob answered %s", code)
		}
		if code := simulationCatalogCode(t, c34, "ALTER SEQUENCE loaded_seq OWNED BY loaded_t.id"); code != CodeObjectNotInPrerequisiteState {
			t.Fatalf("OWNED BY across owners answered %s, want %s", code, CodeObjectNotInPrerequisiteState)
		}

		// #160: an external operator implemented by an extension function keeps
		// the extension in use.
		c35 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION pg_trgm",
			"CREATE OPERATOR ==== (LEFTARG = text, RIGHTARG = text, PROCEDURE = similarity_op)",
		} {
			if code := simulationCatalogCode(t, c35, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c35, "DROP EXTENSION pg_trgm"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION over an operator dependent answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c35, "DROP EXTENSION pg_trgm CASCADE"); code != "0" {
			t.Fatalf("DROP EXTENSION pg_trgm CASCADE answered %s", code)
		}

		// #163: CREATE OPERATOR in a schema that does not exist is refused
		// before the operator is registered.
		c36 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c36, "CREATE OPERATOR missing.@@ (LEFTARG = int, RIGHTARG = int, PROCEDURE = int4eq)"); code != CodeUndefinedSchema {
			t.Fatalf("CREATE OPERATOR in a missing schema answered %s, want %s", code, CodeUndefinedSchema)
		}
		if len(c36.operByOID) != len(BuiltinOperators) {
			t.Fatalf("failed CREATE OPERATOR registered %d user operators", len(c36.operByOID)-len(BuiltinOperators))
		}

		// #164 & #166: DROP OWNED removes an operator's dependency edges, and
		// DROP FUNCTION ... CASCADE removes a dependent operator.
		c37 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE op_role",
			"CREATE FUNCTION op_impl(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"SET ROLE op_role",
			"CREATE OPERATOR <<>> (LEFTARG = int, RIGHTARG = int, PROCEDURE = op_impl)",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c37, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c37, "DROP OWNED BY op_role"); code != "0" {
			t.Fatalf("DROP OWNED BY op_role: %s", code)
		}
		if len(c37.operByKey[operKey{name: "<<>>", left: INT4OID, right: INT4OID}]) != 0 {
			t.Fatal("DROP OWNED left the owned operator")
		}
		for _, d := range c37.deps {
			if d.ObjType == 'O' || d.RefType == 'O' {
				t.Fatalf("DROP OWNED left an operator dependency row: %+v", d)
			}
		}
		if code := simulationCatalogCode(t, c37, "CREATE OPERATOR <<>> (LEFTARG = int, RIGHTARG = int, PROCEDURE = op_impl)"); code != "0" {
			t.Fatalf("recreating the operator answered %s", code)
		}
		if code := simulationCatalogCode(t, c37, "DROP FUNCTION op_impl(int, int) CASCADE"); code != "0" {
			t.Fatalf("DROP FUNCTION ... CASCADE answered %s", code)
		}
		if len(c37.operByKey[operKey{name: "<<>>", left: INT4OID, right: INT4OID}]) != 0 {
			t.Fatal("DROP FUNCTION ... CASCADE left the dependent operator")
		}

		// #165: an unqualified ALTER OPERATOR picks the first search-path schema.
		c38 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"CREATE SCHEMA s1",
			"CREATE SCHEMA s2",
			"CREATE FUNCTION s1.cmp_a(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"CREATE FUNCTION s2.cmp_b(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"CREATE OPERATOR s2.%% (LEFTARG = int, RIGHTARG = int, PROCEDURE = s2.cmp_b)",
			"CREATE OPERATOR s1.%% (LEFTARG = int, RIGHTARG = int, PROCEDURE = s1.cmp_a)",
			"SET search_path = s1, s2",
			"ALTER OPERATOR %% (int, int) OWNER TO bob",
		} {
			if code := simulationCatalogCode(t, c38, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c38, "DROP ROLE bob"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE bob answered %s, want %s", code, CodeDependentObjects)
		}

		// #167: DROP OWNED over an extension that defines an access method keeps
		// external users of it (an index built ON the method) and takes them
		// with a CASCADE.
		RegisterExtensionSQL("test_am_ext", "CREATE ACCESS METHOD test_am TYPE INDEX HANDLER bthandler;")
		defer delete(extensionScripts, "test_am_ext")
		c39 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE am_role",
			"SET ROLE am_role",
			"CREATE EXTENSION test_am_ext",
			"RESET ROLE",
			"CREATE TABLE am_t (a int)",
			"CREATE INDEX am_idx ON am_t USING test_am (a)",
		} {
			if code := simulationCatalogCode(t, c39, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c39, "DROP OWNED BY am_role RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED over an AM-dependent index answered %s, want %s", code, CodeDependentObjects)
		}
		if c39.schemaByName["public"].Indexes["am_idx"] == nil {
			t.Fatal("failed DROP OWNED removed the AM-dependent index")
		}
		if code := simulationCatalogCode(t, c39, "DROP OWNED BY am_role CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED BY am_role CASCADE: %s", code)
		}
		if c39.schemaByName["public"].Indexes["am_idx"] != nil || c39.accessMethodByName["test_am"] != nil {
			t.Fatal("DROP OWNED CASCADE left the index or the extension access method")
		}

		// #170: ALTER EXTENSION ... SET SCHEMA moves the extension's schema.
		c40 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA ext_move",
			"CREATE EXTENSION citext",
			"ALTER EXTENSION citext SET SCHEMA ext_move",
		} {
			if code := simulationCatalogCode(t, c40, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if ext := c40.extByName["citext"]; ext == nil || c40.schemas[ext.SchemaOID] == nil || c40.schemas[ext.SchemaOID].Name != "ext_move" {
			t.Fatal("ALTER EXTENSION SET SCHEMA did not move the extension")
		}
		if code := simulationCatalogCode(t, c40, "DROP SCHEMA ext_move CASCADE"); code != "0" {
			t.Fatalf("DROP SCHEMA ext_move CASCADE: %s", code)
		}
		if c40.extByName["citext"] != nil {
			t.Fatal("DROP SCHEMA CASCADE left the relocated extension")
		}

		// #171/#172/#173: ALTER EXTENSION SET SCHEMA moves only that
		// extension's members, keeps their namespaces in step, and refuses a
		// target that already holds a member's name.
		RegisterExtensionSQL("test_move_ext", "CREATE TABLE move_member (a int);")
		defer delete(extensionScripts, "test_move_ext")
		c41 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA move_a",
			"CREATE SCHEMA move_b",
			"CREATE EXTENSION test_move_ext SCHEMA move_a",
			"CREATE SCHEMA blocker",
			"CREATE TABLE blocker.move_member (a int)",
		} {
			if code := simulationCatalogCode(t, c41, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c41, "ALTER EXTENSION test_move_ext SET SCHEMA blocker"); code != CodeDuplicateTable {
			t.Fatalf("SET SCHEMA onto a taken name answered %s, want %s", code, CodeDuplicateTable)
		}
		if c41.schemaByName["move_a"].Relations["move_member"] == nil {
			t.Fatal("a refused SET SCHEMA moved the member out of its schema")
		}
		if code := simulationCatalogCode(t, c41, "ALTER EXTENSION test_move_ext SET SCHEMA move_b"); code != "0" {
			t.Fatalf("SET SCHEMA into a free schema answered %s", code)
		}
		if c41.schemaByName["move_a"].Relations["move_member"] != nil || c41.schemaByName["move_b"].Relations["move_member"] == nil {
			t.Fatal("SET SCHEMA did not move the member relation")
		}

		// #174: DROP EXTENSION removes an event trigger its script created.
		RegisterExtensionSQL("test_evt_ext", "CREATE FUNCTION evt_ext_fn() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END'; CREATE EVENT TRIGGER evt_ext_trig ON ddl_command_start EXECUTE FUNCTION evt_ext_fn();")
		defer delete(extensionScripts, "test_evt_ext")
		c42 := NewWithVersion(PG17)
		for _, stmt := range []string{"CREATE EXTENSION test_evt_ext", "DROP EXTENSION test_evt_ext"} {
			if code := simulationCatalogCode(t, c42, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if len(c42.eventTriggers) != 0 {
			t.Fatalf("DROP EXTENSION left %d event triggers", len(c42.eventTriggers))
		}

		// #175 & #176: CREATE TABLE AS and LIKE-cloned indexes record their
		// access-method dependencies.
		RegisterExtensionSQL("test_am_ext2", "CREATE ACCESS METHOD test_am2 TYPE INDEX HANDLER bthandler;")
		defer delete(extensionScripts, "test_am_ext2")
		c43 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_am_ext2",
			"CREATE TABLE am_src (a int)",
			"CREATE INDEX am_src_idx ON am_src USING test_am2 (a)",
			"CREATE TABLE am_dst (LIKE am_src INCLUDING INDEXES)",
			"DROP TABLE am_src",
		} {
			if code := simulationCatalogCode(t, c43, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c43, "DROP EXTENSION test_am_ext2"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION with a LIKE-cloned AM index answered %s, want %s", code, CodeDependentObjects)
		}

		// #177: a failed GRANT does not leave its grantee recorded.
		c44 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c44, "GRANT SELECT ON missing_table TO ghost"); code == "0" {
			t.Fatal("GRANT on a missing table was accepted")
		}
		if c44.roles["ghost"] {
			t.Fatal("a failed GRANT recorded its grantee")
		}

		// #178: a schema holding only a user operator is not empty.
		c45 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA op_s",
			"CREATE FUNCTION op_s.cmp(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"CREATE OPERATOR op_s.=== (LEFTARG = int, RIGHTARG = int, PROCEDURE = op_s.cmp)",
		} {
			if code := simulationCatalogCode(t, c45, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c45, "DROP SCHEMA op_s"); code != CodeSchemaNotEmpty {
			t.Fatalf("DROP SCHEMA over an operator answered %s, want %s", code, CodeSchemaNotEmpty)
		}
		if code := simulationCatalogCode(t, c45, "DROP SCHEMA op_s CASCADE"); code != "0" {
			t.Fatalf("DROP SCHEMA op_s CASCADE answered %s", code)
		}
		if c45.operatorSchemas != nil {
			for oid, ns := range c45.operatorSchemas {
				if ns == c45.schemaByName["op_s"].OID {
					t.Fatalf("CASCADE left operator %d in the dropped schema", oid)
				}
			}
		}

		// #179: a routine signature collision blocks ALTER EXTENSION SET SCHEMA.
		RegisterExtensionSQL("test_routine_ext", "CREATE FUNCTION shared_fn(int) RETURNS int LANGUAGE sql AS 'SELECT 1';")
		defer delete(extensionScripts, "test_routine_ext")
		c46 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA rsrc",
			"CREATE SCHEMA rdst",
			"CREATE EXTENSION test_routine_ext SCHEMA rsrc",
			"CREATE FUNCTION rdst.shared_fn(int) RETURNS int LANGUAGE sql AS 'SELECT 2'",
		} {
			if code := simulationCatalogCode(t, c46, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c46, "ALTER EXTENSION test_routine_ext SET SCHEMA rdst"); code != CodeDuplicateFunction {
			t.Fatalf("SET SCHEMA onto a taken signature answered %s, want %s", code, CodeDuplicateFunction)
		}
		if ext := c46.extByName["test_routine_ext"]; ext == nil || c46.schemas[ext.SchemaOID].Name != "rsrc" {
			t.Fatal("a refused SET SCHEMA moved the extension")
		}

		// #180: DROP OWNED of a schema owner takes operators inside it, and
		// RESTRICT reports one owned by another role.
		c47 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE schema_owner",
			"CREATE ROLE op_owner",
			"CREATE SCHEMA own_s",
			"ALTER SCHEMA own_s OWNER TO schema_owner",
			"CREATE FUNCTION own_s.f(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"SET ROLE op_owner",
			"CREATE OPERATOR own_s.!! (LEFTARG = int, RIGHTARG = int, PROCEDURE = own_s.f)",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c47, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c47, "DROP OWNED BY schema_owner RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED over a foreign-owned operator answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c47, "DROP OWNED BY schema_owner CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED BY schema_owner CASCADE: %s", code)
		}
		for oid := range c47.operByOID {
			if ns, ok := c47.operatorSchemas[oid]; ok && c47.schemas[ns] == nil {
				t.Fatalf("DROP OWNED CASCADE left operator %d in a dropped schema", oid)
			}
		}

		// #181: an access method whose handler comes from an extension keeps it
		// in use.
		RegisterExtensionSQL("test_handler_ext", "CREATE FUNCTION handler_fn(internal) RETURNS table_am_handler LANGUAGE internal AS 'bthandler';")
		defer delete(extensionScripts, "test_handler_ext")
		c48 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_handler_ext",
			"CREATE ACCESS METHOD ext_am TYPE TABLE HANDLER handler_fn",
		} {
			if code := simulationCatalogCode(t, c48, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c48, "DROP EXTENSION test_handler_ext"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION with a dependent AM answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c48, "DROP EXTENSION test_handler_ext CASCADE"); code != "0" {
			t.Fatalf("DROP EXTENSION CASCADE with a dependent AM answered %s", code)
		}
		if c48.accessMethodByName["ext_am"] != nil {
			t.Fatal("CASCADE left the AM that used the extension handler")
		}

		// #182: an operator class on an extension access method keeps it in use.
		c49 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION btree_gist",
			"CREATE OPERATOR FAMILY fam1 USING gist",
		} {
			if code := simulationCatalogCode(t, c49, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}

		// #183: default_table_access_method reaches CREATE TABLE and CTAS.
		RegisterExtensionSQL("test_tam_ext", "CREATE ACCESS METHOD test_tam TYPE TABLE HANDLER heap_tableam_handler;")
		defer delete(extensionScripts, "test_tam_ext")
		c50 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_tam_ext",
			"SET default_table_access_method = test_tam",
			"CREATE TABLE tam_t (a int)",
			"CREATE TABLE tam_ctas AS SELECT 1",
		} {
			if code := simulationCatalogCode(t, c50, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c50, "DROP EXTENSION test_tam_ext"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION with default-AM relations answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c50, "SET default_table_access_method = missing_am"); code != CodeInvalidParameterValue {
			t.Fatalf("SET default_table_access_method = missing_am answered %s, want %s", code, CodeInvalidParameterValue)
		}

		// #184: a failed START crosscheck leaves the previous OWNED BY in place.
		c51 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE own_a (id int)",
			"CREATE TABLE own_b (id int)",
			"CREATE SEQUENCE own_seq OWNED BY own_a.id",
		} {
			if code := simulationCatalogCode(t, c51, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c51, "ALTER SEQUENCE own_seq OWNED BY own_b.id START 1 MINVALUE 100"); code != CodeInvalidParameterValue {
			t.Fatalf("ALTER SEQUENCE with a bad START answered %s, want %s", code, CodeInvalidParameterValue)
		}
		if code := simulationCatalogCode(t, c51, "DROP TABLE own_a"); code != "0" {
			t.Fatalf("DROP TABLE own_a: %s", code)
		}
		if c51.schemaByName["public"].Sequences["own_seq"] != nil {
			t.Fatal("a failed ALTER SEQUENCE moved the OWNED BY link")
		}

		// #185: a failed CREATE SCHEMA does not record its AUTHORIZATION role.
		c52 := NewWithVersion(PG17)
		// The second element repeats the first table's name, so the whole
		// CREATE SCHEMA fails.
		if code := simulationCatalogCode(t, c52, "CREATE SCHEMA failed_s AUTHORIZATION ghost_role CREATE TABLE t1 (a int) CREATE TABLE t1 (a int)"); code == "0" {
			t.Fatal("CREATE SCHEMA with a bad element was accepted")
		}
		if c52.roles["ghost_role"] {
			t.Fatal("a failed CREATE SCHEMA recorded its AUTHORIZATION role")
		}

		// #186: a foreign-owned operator inside an owned schema blocks RESTRICT
		// and only goes with CASCADE.
		c53 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE schema_owner",
			"CREATE ROLE other_role",
			"CREATE SCHEMA gate_s",
			"ALTER SCHEMA gate_s OWNER TO schema_owner",
			"CREATE FUNCTION gate_s.g(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"SET ROLE other_role",
			"CREATE OPERATOR gate_s.!! (LEFTARG = int, RIGHTARG = int, PROCEDURE = gate_s.g)",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c53, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c53, "DROP OWNED BY schema_owner RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED over a foreign operator answered %s, want %s", code, CodeDependentObjects)
		}
		if len(c53.operByKey[operKey{name: "!!", left: INT4OID, right: INT4OID}]) == 0 {
			t.Fatal("failed DROP OWNED removed the foreign operator")
		}
		if code := simulationCatalogCode(t, c53, "DROP OWNED BY schema_owner CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED CASCADE: %s", code)
		}

		// #187 & #189: opclasses and families in an owned schema, and users of
		// an owned extension's access method, follow DROP OWNED.
		c54 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE fam_owner",
			"CREATE SCHEMA fam_s",
			"ALTER SCHEMA fam_s OWNER TO fam_owner",
			"CREATE OPERATOR FAMILY fam_s.fam1 USING gist",
		} {
			if code := simulationCatalogCode(t, c54, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c54, "DROP OWNED BY fam_owner RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED over an owned-schema operator family answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c54, "DROP OWNED BY fam_owner CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED CASCADE: %s", code)
		}

		// #190: DROP FUNCTION ... CASCADE removes an access method using it.
		c55 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE FUNCTION am_handler(internal) RETURNS table_am_handler LANGUAGE internal AS 'bthandler'",
			"CREATE ACCESS METHOD cascade_am TYPE TABLE HANDLER am_handler",
			"DROP FUNCTION am_handler(internal) CASCADE",
		} {
			if code := simulationCatalogCode(t, c55, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if c55.accessMethodByName["cascade_am"] != nil {
			t.Fatal("DROP FUNCTION ... CASCADE left the access method")
		}

		// #192: a procedure and a function with the same signature collide.
		RegisterExtensionSQL("test_proc_ext", "CREATE PROCEDURE shared_sig(int) LANGUAGE sql AS 'SELECT 1';")
		defer delete(extensionScripts, "test_proc_ext")
		c56 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA psrc",
			"CREATE SCHEMA pdst",
			"CREATE EXTENSION test_proc_ext SCHEMA psrc",
			"CREATE FUNCTION pdst.shared_sig(int) RETURNS int LANGUAGE sql AS 'SELECT 2'",
		} {
			if code := simulationCatalogCode(t, c56, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c56, "ALTER EXTENSION test_proc_ext SET SCHEMA pdst"); code != CodeDuplicateFunction {
			t.Fatalf("cross-kind SET SCHEMA collision answered %s, want %s", code, CodeDuplicateFunction)
		}

		// #193: a schema holding only an operator class or family is not empty.
		c57 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA only_opc",
			"CREATE OPERATOR FAMILY only_opc.only_fam USING gist",
		} {
			if code := simulationCatalogCode(t, c57, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c57, "DROP SCHEMA only_opc"); code != CodeSchemaNotEmpty {
			t.Fatalf("DROP SCHEMA over an operator family answered %s, want %s", code, CodeSchemaNotEmpty)
		}
		if code := simulationCatalogCode(t, c57, "DROP SCHEMA only_opc CASCADE"); code != "0" {
			t.Fatalf("DROP SCHEMA only_opc CASCADE: %s", code)
		}
		for _, fam := range c57.opFamilies {
			if fam.Schema == c57.schemaByName["only_opc"].OID {
				t.Fatal("CASCADE left an operator family in the dropped schema")
			}
		}

		// #194: an extension's own opclass of its own access method does not
		// block DROP OWNED of the extension owner.
		RegisterExtensionSQL("test_self_am", "CREATE ACCESS METHOD self_am TYPE INDEX HANDLER bthandler; CREATE OPERATOR FAMILY self_fam USING self_am;")
		defer delete(extensionScripts, "test_self_am")
		c58 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE self_owner",
			"SET ROLE self_owner",
			"CREATE EXTENSION test_self_am",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c58, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c58, "DROP OWNED BY self_owner RESTRICT"); code != "0" {
			t.Fatalf("DROP OWNED over a self-contained extension answered %s, want 0", code)
		}

		// #195: an operator class/family name collision blocks SET SCHEMA.
		RegisterExtensionSQL("test_opc_ext", "CREATE OPERATOR FAMILY shared_fam USING gist;")
		defer delete(extensionScripts, "test_opc_ext")
		c59 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA osrc",
			"CREATE SCHEMA odst",
			"CREATE EXTENSION test_opc_ext SCHEMA osrc",
			"CREATE OPERATOR FAMILY odst.shared_fam USING gist",
		} {
			if code := simulationCatalogCode(t, c59, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c59, "ALTER EXTENSION test_opc_ext SET SCHEMA odst"); code != CodeDuplicateObject {
			t.Fatalf("SET SCHEMA with an opfamily collision answered %s, want %s", code, CodeDuplicateObject)
		}

		// #198: a qualified ALTER OPERATOR in a missing schema finds no
		// operator (42883): the operator lookup takes a missing schema as
		// no match (17.12, and own.operator.missing_schema on 12-18).
		// pg: src/backend/catalog/namespace.c — OpernameGetOprid
		c60 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c60, "ALTER OPERATOR missing.@@ (int, int) OWNER TO postgres"); code != CodeUndefinedFunction {
			t.Fatalf("qualified ALTER OPERATOR on a missing schema answered %s, want %s", code, CodeUndefinedFunction)
		}

		// #199: an operator on an extension type keeps the extension in use.
		c61 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION citext",
			"CREATE FUNCTION ct_cmp(citext, citext) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'",
			"CREATE OPERATOR &&&& (LEFTARG = citext, RIGHTARG = citext, PROCEDURE = ct_cmp)",
		} {
			if code := simulationCatalogCode(t, c61, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c61, "DROP EXTENSION citext"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION over an operator on its type answered %s, want %s", code, CodeDependentObjects)
		}

		// #200: dropping a relation clears its array type's comments and deps.
		c62 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE arr_t (a int)",
			"COMMENT ON TYPE _arr_t IS 'array'",
			"DROP TABLE arr_t",
		} {
			if code := simulationCatalogCode(t, c62, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		for key := range c62.comments {
			if key.ObjType == 't' {
				t.Fatalf("DROP TABLE left a type comment: %+v", key)
			}
		}
		for _, d := range c62.deps {
			if d.ObjType == 't' || d.RefType == 't' {
				t.Fatalf("DROP TABLE left a type dependency: %+v", d)
			}
		}

		// #201: an operator class on an extension type keeps the extension in
		// use, and #202 an external index on a schema's opclass goes with the
		// schema's CASCADE.
		c63 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION citext",
			"CREATE OPERATOR CLASS ct_ops FOR TYPE citext USING btree AS OPERATOR 1 <, FUNCTION 1 bttextcmp(text, text)",
		} {
			if code := simulationCatalogCode(t, c63, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c63, "DROP EXTENSION citext"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION over an opclass on its type answered %s, want %s", code, CodeDependentObjects)
		}

		c64 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA opc_s",
			"CREATE OPERATOR CLASS opc_s.sops FOR TYPE int USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int, int)",
			"CREATE TABLE opc_t (a int)",
			"CREATE INDEX opc_idx ON opc_t USING btree (a opc_s.sops)",
		} {
			if code := simulationCatalogCode(t, c64, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c64, "DROP SCHEMA opc_s CASCADE"); code != "0" {
			t.Fatalf("DROP SCHEMA opc_s CASCADE answered %s", code)
		}
		if c64.schemaByName["public"].Indexes["opc_idx"] != nil {
			t.Fatal("DROP SCHEMA CASCADE left the index that used the schema's opclass")
		}

		// #204: an extension member opclass inside an owned schema does not
		// block DROP OWNED of the schema owner.
		RegisterExtensionSQL("test_schema_ext", "CREATE OPERATOR FAMILY schema_fam USING gist;")
		defer delete(extensionScripts, "test_schema_ext")
		c65 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE schema_ext_owner",
			"CREATE SCHEMA ext_own_s",
			"ALTER SCHEMA ext_own_s OWNER TO schema_ext_owner",
			"SET ROLE schema_ext_owner",
			"CREATE EXTENSION test_schema_ext SCHEMA ext_own_s",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c65, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c65, "DROP OWNED BY schema_ext_owner RESTRICT"); code != "0" {
			t.Fatalf("DROP OWNED over an owned schema's extension answered %s, want 0", code)
		}

		// #205: RESTRICT refuses revoking a grant the owner had passed on.
		c66 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE g_alice",
			"CREATE ROLE g_bob",
			"CREATE TABLE g_chain (id int)",
			"GRANT SELECT ON g_chain TO g_alice WITH GRANT OPTION",
			"SET ROLE g_alice",
			"GRANT SELECT ON g_chain TO g_bob",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c66, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c66, "DROP OWNED BY g_alice RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED over a passed-on grant answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c66, "DROP OWNED BY g_alice CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED CASCADE over a passed-on grant answered %s", code)
		}

		// #206: ALTER TABLE OWNER TO moves the grants with the object.
		c67 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE acl_old",
			"CREATE ROLE acl_new",
			"CREATE ROLE acl_user",
			"CREATE TABLE acl_move (id int)",
			"SET ROLE acl_old",
			"ALTER TABLE acl_move OWNER TO acl_old",
			"GRANT SELECT ON acl_move TO acl_user",
			"ALTER TABLE acl_move OWNER TO acl_new",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c67, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c67, "DROP ROLE acl_old"); code != "0" {
			t.Fatalf("DROP ROLE acl_old after the owner transfer answered %s, want 0", code)
		}

		// #207: the default table access method does not reach composite types.
		RegisterExtensionSQL("test_tam_ext2", "CREATE ACCESS METHOD test_tam2 TYPE TABLE HANDLER heap_tableam_handler;")
		defer delete(extensionScripts, "test_tam_ext2")
		c68 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_tam_ext2",
			"SET default_table_access_method = test_tam2",
			"CREATE TYPE ct_no_am AS (a int)",
		} {
			if code := simulationCatalogCode(t, c68, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c68, "DROP EXTENSION test_tam_ext2"); code != "0" {
			t.Fatalf("DROP EXTENSION after a composite type answered %s, want 0", code)
		}

		// #208: an operator class that joins an extension family keeps it in use.
		RegisterExtensionSQL("test_family_ext", "CREATE OPERATOR FAMILY ext_fam USING btree;")
		defer delete(extensionScripts, "test_family_ext")
		c69 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_family_ext",
			"CREATE OPERATOR CLASS own_ops FOR TYPE int USING btree FAMILY ext_fam AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int, int)",
		} {
			if code := simulationCatalogCode(t, c69, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c69, "DROP EXTENSION test_family_ext"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION over an opclass in its family answered %s, want %s", code, CodeDependentObjects)
		}

		// #209: DROP OWNED CASCADE of a schema's opclass drops the external index
		// that uses it.
		c70 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE opc_schema_owner",
			"CREATE SCHEMA owned_opc_s",
			"ALTER SCHEMA owned_opc_s OWNER TO opc_schema_owner",
			"CREATE OPERATOR CLASS owned_opc_s.owned_ops FOR TYPE int USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int, int)",
			"CREATE TABLE owned_opc_t (a int)",
			"CREATE INDEX owned_opc_idx ON owned_opc_t USING btree (a owned_opc_s.owned_ops)",
		} {
			if code := simulationCatalogCode(t, c70, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c70, "DROP OWNED BY opc_schema_owner RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED with an external opclass index answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c70, "DROP OWNED BY opc_schema_owner CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED CASCADE: %s", code)
		}
		if c70.schemaByName["public"].Indexes["owned_opc_idx"] != nil {
			t.Fatal("DROP OWNED CASCADE left the external index")
		}

		// #210: a failed grant-chain preflight does not delete owned objects.
		c71 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE chain_alice",
			"CREATE ROLE chain_bob",
			"SET ROLE chain_alice",
			"CREATE TABLE chain_owned (id int)",
			"RESET ROLE",
			"CREATE TABLE chain_obj (id int)",
			"GRANT SELECT ON chain_obj TO chain_alice WITH GRANT OPTION",
			"SET ROLE chain_alice",
			"GRANT SELECT ON chain_obj TO chain_bob",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c71, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c71, "DROP OWNED BY chain_alice RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED over a grant chain answered %s, want %s", code, CodeDependentObjects)
		}
		if c71.schemaByName["public"].Relations["chain_owned"] == nil {
			t.Fatal("a failed DROP OWNED deleted the owned table")
		}

		// #211: REASSIGN OWNED moves the ACL identities too.
		c72 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE ra_alice",
			"CREATE ROLE ra_bob",
			"CREATE ROLE ra_user",
			"CREATE TABLE ra_t (id int)",
			"ALTER TABLE ra_t OWNER TO ra_alice",
			"SET ROLE ra_alice",
			"GRANT SELECT ON ra_t TO ra_user",
			"RESET ROLE",
			"REASSIGN OWNED BY ra_alice TO ra_bob",
		} {
			if code := simulationCatalogCode(t, c72, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c72, "DROP ROLE ra_alice"); code != "0" {
			t.Fatalf("DROP ROLE ra_alice after REASSIGN answered %s, want 0", code)
		}

		// #212: removing an AM user clears its dependency rows.
		c73 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA tmp_fam_s",
			"CREATE OPERATOR FAMILY tmp_fam_s.tmp_fam USING gist",
			"DROP SCHEMA tmp_fam_s CASCADE",
		} {
			if code := simulationCatalogCode(t, c73, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		for _, d := range c73.deps {
			if d.ObjType == 'Q' || d.RefType == 'Q' {
				t.Fatalf("dropped family left a dependency row: %+v", d)
			}
		}

		// #213: DROP SCHEMA CASCADE of an opclass removes the constraint that
		// backed its index.
		c74 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA excl_opc_s",
			// PostgreSQL has no &&(integer, integer); = is a commutative member.
			"CREATE OPERATOR CLASS excl_opc_s.excl_ops FOR TYPE int USING gist AS OPERATOR 3 =, FUNCTION 1 btint4cmp(int, int)",
			"CREATE TABLE excl_opc_t (a int)",
			"ALTER TABLE excl_opc_t ADD CONSTRAINT excl_opc_con EXCLUDE USING gist (a excl_opc_s.excl_ops WITH =)",
			"DROP SCHEMA excl_opc_s CASCADE",
		} {
			if code := simulationCatalogCode(t, c74, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if rel := c74.schemaByName["public"].Relations["excl_opc_t"]; rel != nil && len(c74.consByRel[rel.OID]) != 0 {
			t.Fatal("DROP SCHEMA CASCADE left the exclusion constraint behind")
		}

		// #214: DROP EXTENSION removes member triggers and policies.
		RegisterExtensionSQL("test_member_ext", "CREATE FUNCTION member_fn() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'; CREATE TABLE pre_made (a int); CREATE TRIGGER member_trig AFTER INSERT ON pre_made FOR EACH ROW EXECUTE FUNCTION member_fn();")
		defer delete(extensionScripts, "test_member_ext")
		c75 := NewWithVersion(PG17)
		for _, stmt := range []string{"CREATE EXTENSION test_member_ext", "DROP EXTENSION test_member_ext"} {
			if code := simulationCatalogCode(t, c75, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if len(c75.triggers) != 0 {
			t.Fatalf("DROP EXTENSION left %d triggers", len(c75.triggers))
		}

		// #215: DROP SCHEMA CASCADE of a family takes external classes and their
		// indexes with it.
		c76 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA fam_casc_s",
			"CREATE OPERATOR FAMILY fam_casc_s.fam2 USING btree",
			"CREATE OPERATOR CLASS ext_cls FOR TYPE int USING btree FAMILY fam_casc_s.fam2 AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int, int)",
			"CREATE TABLE fam_casc_t (a int)",
			"CREATE INDEX fam_casc_idx ON fam_casc_t USING btree (a ext_cls)",
			"DROP SCHEMA fam_casc_s CASCADE",
		} {
			if code := simulationCatalogCode(t, c76, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if c76.schemaByName["public"].Indexes["fam_casc_idx"] != nil || len(c76.opClasses) != 0 {
			t.Fatal("DROP SCHEMA CASCADE left the external class or its index")
		}

		// #216: snapshot dump policy roles are observed, so CREATE ROLE reports the duplicate.
		c77 := NewWithVersion(PG17)
		c77.snapshot = true
		for _, stmt := range []string{
			"CREATE TABLE pol_t (a int, owner text)",
			"CREATE POLICY pol_ghost ON pol_t TO ghost_role USING (true)",
		} {
			if code := simulationCatalogCode(t, c77, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c77, "CREATE ROLE ghost_role"); code != CodeDuplicateObject {
			t.Fatalf("CREATE ROLE ghost_role answered %s, want %s", code, CodeDuplicateObject)
		}

		// #130: failed ALTER SEQUENCE ... OWNED BY preserves the previous
		// automatic column dependency.
		c11 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"SET ROLE alice",
			"CREATE TABLE old_t (id int)",
			"CREATE SEQUENCE s_owned OWNED BY old_t.id",
			"SET ROLE bob",
			"CREATE TABLE new_t (id int)",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c11, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c11, "ALTER SEQUENCE s_owned OWNED BY new_t.id"); code != CodeObjectNotInPrerequisiteState {
			t.Fatalf("ALTER SEQUENCE OWNED BY mismatch answered %s, want %s", code, CodeObjectNotInPrerequisiteState)
		}
		if code := simulationCatalogCode(t, c11, "DROP TABLE old_t"); code != "0" {
			t.Fatalf("DROP TABLE old_t: %s", code)
		}
		if c11.schemaByName["public"].Sequences["s_owned"] != nil {
			t.Fatal("failed ALTER SEQUENCE OWNED BY lost previous DepAuto link to old_t")
		}

		// #131: completing a shell type under another role fails with 42501.
		c12 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice",
			"CREATE ROLE bob",
			"SET ROLE alice",
			"CREATE TYPE sh_t",
			"CREATE FUNCTION sh_t_in(cstring) RETURNS sh_t LANGUAGE internal IMMUTABLE STRICT AS 'int4in'",
			"CREATE FUNCTION sh_t_out(sh_t) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out'",
			"SET ROLE bob",
		} {
			if code := simulationCatalogCode(t, c12, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c12, "CREATE TYPE sh_t (INPUT = sh_t_in, OUTPUT = sh_t_out)"); code != CodeInsufficientPrivilege {
			t.Fatalf("shell completion by non-owner answered %s, want %s", code, CodeInsufficientPrivilege)
		}

		// #218: operator class and family ownership is tracked across DROP ROLE,
		// ALTER ... OWNER TO, RENAME ROLE, REASSIGN OWNED, and DROP OWNED.
		c78 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE opc_owner",
			"CREATE ROLE opc_new",
			"SET ROLE opc_owner",
			"CREATE OPERATOR FAMILY own_fam USING btree",
			"CREATE OPERATOR CLASS own_cls FOR TYPE int USING btree FAMILY own_fam AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int, int)",
			"RESET ROLE",
		} {
			if code := simulationCatalogCode(t, c78, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c78, "DROP ROLE opc_owner"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE owning opclass/opfamily answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c78, "ALTER OPERATOR CLASS own_cls USING btree OWNER TO opc_new"); code != "0" {
			t.Fatalf("ALTER OPERATOR CLASS OWNER TO: %s", code)
		}
		if code := simulationCatalogCode(t, c78, "DROP ROLE opc_owner"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE still owning opfamily answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c78, "ALTER OPERATOR FAMILY own_fam USING btree OWNER TO opc_new"); code != "0" {
			t.Fatalf("ALTER OPERATOR FAMILY OWNER TO: %s", code)
		}
		if code := simulationCatalogCode(t, c78, "DROP ROLE opc_owner"); code != "0" {
			t.Fatalf("DROP ROLE after transferring opclass/opfamily answered %s, want 0", code)
		}
		for _, stmt := range []string{
			"ALTER ROLE opc_new RENAME TO opc_renamed",
			"REASSIGN OWNED BY opc_renamed TO postgres",
			"DROP ROLE opc_renamed",
		} {
			if code := simulationCatalogCode(t, c78, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}

		c78b := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE fam_drop_role",
			"SET ROLE fam_drop_role",
			"CREATE SCHEMA fam_drop_s",
			"CREATE OPERATOR FAMILY fam_drop_s.f1 USING btree",
			"RESET ROLE",
			"DROP OWNED BY fam_drop_role RESTRICT",
			"DROP ROLE fam_drop_role",
		} {
			if code := simulationCatalogCode(t, c78b, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}

		// #219: DROP OWNED CASCADE on an owned schema's operator family cascades
		// external Q -> q operator classes and their o -> i indexes + constraints,
		// and clears dependency rows.
		c79 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE fam_schema_owner",
			"CREATE SCHEMA owned_fam_s AUTHORIZATION fam_schema_owner",
			"CREATE OPERATOR FAMILY owned_fam_s.fam USING gist",
			"CREATE OPERATOR CLASS public.ext_gist_ops FOR TYPE int USING gist FAMILY owned_fam_s.fam AS OPERATOR 3 =, FUNCTION 1 btint4cmp(int, int)",
			"CREATE TABLE public.fam_idx_t (a int, CONSTRAINT fam_excl EXCLUDE USING gist (a public.ext_gist_ops WITH =))",
		} {
			if code := simulationCatalogCode(t, c79, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c79, "DROP OWNED BY fam_schema_owner RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED RESTRICT with external opclass in schema family answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c79, "DROP OWNED BY fam_schema_owner CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED CASCADE: %s", code)
		}
		if len(c79.opFamilies) != 0 || len(c79.opClasses) != 0 {
			t.Fatalf("DROP OWNED CASCADE left opfamilies=%d opclasses=%d", len(c79.opFamilies), len(c79.opClasses))
		}
		if rel := c79.schemaByName["public"].Relations["fam_idx_t"]; rel != nil && (len(c79.indexesByRel[rel.OID]) != 0 || len(c79.consByRel[rel.OID]) != 0) {
			t.Fatal("DROP OWNED CASCADE left index or backing exclusion constraint")
		}
		for _, d := range c79.deps {
			if d.ObjType == 'Q' || d.RefType == 'Q' || d.ObjType == 'q' || d.RefType == 'q' || d.RefType == 'o' {
				t.Fatalf("DROP OWNED CASCADE left stale opclass/opfamily dependency: %+v", d)
			}
		}

		// #220: DROP EXTENSION clears dependency rows for member opclasses,
		// opfamilies, and access methods.
		RegisterExtensionSQL("test_ext_dep_clean", `
			CREATE FUNCTION test_iam_h(internal) RETURNS index_am_handler LANGUAGE internal AS 'bthandler';
			CREATE ACCESS METHOD ext_iam TYPE INDEX HANDLER test_iam_h;
			CREATE OPERATOR FAMILY ext_iam_fam USING ext_iam;
			CREATE OPERATOR CLASS ext_iam_ops DEFAULT FOR TYPE int4 USING ext_iam FAMILY ext_iam_fam AS STORAGE int4;
		`)
		defer delete(extensionScripts, "test_ext_dep_clean")
		c80 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_ext_dep_clean",
			"DROP EXTENSION test_ext_dep_clean",
		} {
			if code := simulationCatalogCode(t, c80, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		for _, d := range c80.deps {
			if d.ObjType == 'q' || d.RefType == 'q' || d.ObjType == 'Q' || d.RefType == 'Q' || d.ObjType == 'm' || d.RefType == 'm' || d.RefType == 'o' {
				t.Fatalf("DROP EXTENSION left stale AM/opclass/opfamily dependency row: %+v", d)
			}
		}

		// #221: LIKE ... INCLUDING INDEXES records default (column-type-resolved)
		// operator class dependencies on cloned indexes when idx.OpClasses is nil.
		RegisterExtensionSQL("test_like_def_opc_ext", `
			CREATE TYPE like_dom AS (v int4);
			CREATE OPERATOR CLASS like_dom_ops DEFAULT FOR TYPE int4 USING gist AS OPERATOR 1 =, FUNCTION 1 btint4cmp(int4, int4);
		`)
		defer delete(extensionScripts, "test_like_def_opc_ext")
		c81 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_like_def_opc_ext",
			"CREATE TABLE like_src (a int4)",
			"CREATE INDEX like_src_gist ON like_src USING gist (a)",
			"CREATE TABLE like_dst (LIKE like_src INCLUDING INDEXES)",
			"DROP TABLE like_src",
		} {
			if code := simulationCatalogCode(t, c81, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c81, "DROP EXTENSION test_like_def_opc_ext RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION RESTRICT over LIKE-cloned default-opclass index answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c81, "DROP EXTENSION test_like_def_opc_ext CASCADE"); code != "0" {
			t.Fatalf("DROP EXTENSION CASCADE: %s", code)
		}
		if dst := c81.schemaByName["public"].Relations["like_dst"]; dst != nil && len(c81.indexesByRel[dst.OID]) != 0 {
			t.Fatal("DROP EXTENSION CASCADE left LIKE-cloned index")
		}

		// Extension OpFamily external class dependent in DropOwned + 3-hop grant
		// chain + snapshot role/tablespace tombstones + SET SCHEMA preflights.
		RegisterExtensionSQL("test_owned_fam_ext", "CREATE OPERATOR FAMILY owned_ext_fam USING btree;")
		defer delete(extensionScripts, "test_owned_fam_ext")
		c82 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE ext_fam_r",
			"SET ROLE ext_fam_r",
			"CREATE EXTENSION test_owned_fam_ext",
			"RESET ROLE",
			"CREATE OPERATOR CLASS ext_fam_user_opc FOR TYPE int4 USING btree FAMILY owned_ext_fam AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int4, int4)",
		} {
			if code := simulationCatalogCode(t, c82, stmt); code != "0" {
				t.Fatalf("catalog refused %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c82, "DROP OWNED BY ext_fam_r RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED RESTRICT with external opclass in owned ext family answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c82, "DROP OWNED BY ext_fam_r CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED CASCADE: %s", code)
		}
		if len(c82.opClasses) != 0 {
			t.Fatal("DROP OWNED CASCADE left external opclass in owned ext family")
		}

		c83 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE hop1",
			"CREATE ROLE hop2",
			"CREATE ROLE hop3",
			"CREATE TABLE hop_t (a int)",
			"GRANT SELECT ON hop_t TO hop1 WITH GRANT OPTION",
			"SET ROLE hop1",
			"GRANT SELECT ON hop_t TO hop2 WITH GRANT OPTION",
			"SET ROLE hop2",
			"GRANT SELECT ON hop_t TO hop3",
			"RESET ROLE",
			"DROP OWNED BY hop1 CASCADE",
			"DROP ROLE hop2",
		} {
			if code := simulationCatalogCode(t, c83, stmt); code != "0" {
				t.Fatalf("3-hop grant revocation failed on %s with %s", stmt, code)
			}
		}

		c84 := NewWithVersion(PG17)
		c84.snapshot = true
		for _, stmt := range []string{
			"CREATE ROLE snap_r",
			"DROP ROLE snap_r",
		} {
			if code := simulationCatalogCode(t, c84, stmt); code != "0" {
				t.Fatalf("snapshot role setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c84, "DROP ROLE snap_r"); code != CodeUndefinedObject {
			t.Fatalf("second DROP ROLE on snapshot answered %s, want %s", code, CodeUndefinedObject)
		}
		if code := simulationCatalogCode(t, c84, "ALTER ROLE unobs_r RENAME TO unobs_r"); code != CodeDuplicateObject {
			t.Fatalf("self RENAME ROLE on snapshot answered %s, want %s", code, CodeDuplicateObject)
		}

		c85 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA mv_s1",
			"CREATE SCHEMA mv_s2",
			"CREATE TYPE mv_s1.rng AS RANGE (SUBTYPE = int4)",
			"ALTER TYPE mv_s1.rng SET SCHEMA mv_s2",
		} {
			if code := simulationCatalogCode(t, c85, stmt); code != "0" {
				t.Fatalf("range SET SCHEMA setup failed on %s with %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c85, "DROP SCHEMA mv_s1 RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP SCHEMA mv_s1 while multirange remains answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c85, "ALTER TYPE mv_s1.rng_multirange SET SCHEMA mv_s2"); code != "0" {
			t.Fatalf("multirange SET SCHEMA answered %s", code)
		}
		// The range's and the multirange's constructors stay where the
		// range was made, and a drop of them takes the range along.
		if code := simulationCatalogCode(t, c85, "DROP SCHEMA mv_s1 RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP SCHEMA mv_s1 while the constructors remain answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c85, "DROP SCHEMA mv_s1 CASCADE"); code != "0" {
			t.Fatalf("DROP SCHEMA mv_s1 CASCADE answered %s", code)
		}
		if c85.GetSchema("mv_s2") == nil || c85.typeByName[typeKey{ns: c85.GetSchema("mv_s2").OID, name: "rng"}] != nil {
			t.Fatalf("DROP SCHEMA mv_s1 CASCADE left the range mv_s2.rng")
		}

		// Access method handler signature/return-type validation.
		c86 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE FUNCTION bad_am_h0() RETURNS void LANGUAGE sql AS 'SELECT 1'",
			"CREATE FUNCTION bad_am_h1(internal) RETURNS int4 LANGUAGE internal AS 'bthandler'",
		} {
			if code := simulationCatalogCode(t, c86, stmt); code != "0" {
				t.Fatalf("AM handler test setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c86, "CREATE ACCESS METHOD bad_am0 TYPE TABLE HANDLER bad_am_h0"); code != CodeUndefinedFunction {
			t.Fatalf("AM handler wrong-arg answered %s, want %s", code, CodeUndefinedFunction)
		}
		if code := simulationCatalogCode(t, c86, "CREATE ACCESS METHOD bad_am1 TYPE TABLE HANDLER bad_am_h1"); code != CodeWrongObjectType {
			t.Fatalf("AM handler wrong-rettype answered %s, want %s", code, CodeWrongObjectType)
		}
		if code := simulationCatalogCode(t, c86, "DROP FUNCTION bad_am_h0()"); code != "0" {
			t.Fatalf("DROP FUNCTION bad_am_h0() answered %s, want 0", code)
		}

		// Partitioned FK clones record dependencies on all equality operator groups
		// (PFEqOp, PPEqOp, FFEqOp).
		RegisterExtensionSQL("test_fk_ffeq_ext", `
			CREATE FUNCTION fk_ff_eq(fk_ext_u, fk_ext_u) RETURNS bool LANGUAGE sql IMMUTABLE AS 'SELECT true';
			CREATE OPERATOR = (LEFTARG = fk_ext_u, RIGHTARG = fk_ext_u, FUNCTION = fk_ff_eq, COMMUTATOR = =, HASHES, MERGES);
		`)
		defer delete(extensionScripts, "test_fk_ffeq_ext")
		c87 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TYPE fk_ext_u AS (v int4)",
			"CREATE FUNCTION fk_pf_eq(int4, fk_ext_u) RETURNS bool LANGUAGE sql IMMUTABLE AS 'SELECT true'",
			"CREATE OPERATOR = (LEFTARG = int4, RIGHTARG = fk_ext_u, FUNCTION = fk_pf_eq)",
			"CREATE EXTENSION test_fk_ffeq_ext",
			"CREATE TABLE fk_ref (id int4 PRIMARY KEY)",
			"CREATE TABLE fk_par (p int4, r fk_ext_u, CONSTRAINT fk_par_c FOREIGN KEY (r) REFERENCES fk_ref(id)) PARTITION BY LIST (p)",
			"CREATE TABLE fk_ch PARTITION OF fk_par FOR VALUES IN (1)",
			"ALTER TABLE fk_par DETACH PARTITION fk_ch",
			"DROP TABLE fk_par",
		} {
			if code := simulationCatalogCode(t, c87, stmt); code != "0" {
				t.Fatalf("partition FK op setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c87, "DROP EXTENSION test_fk_ffeq_ext RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION RESTRICT over detached partition FFEqOp answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c87, "DROP EXTENSION test_fk_ffeq_ext CASCADE"); code != "0" {
			t.Fatalf("DROP EXTENSION CASCADE: %s", code)
		}

		// Partitioned trigger creation preflights existing child trigger collisions.
		c88 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE FUNCTION pt_trig_fn() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'",
			"CREATE TABLE pt_par (a int) PARTITION BY LIST (a)",
			"CREATE TABLE pt_ch1 PARTITION OF pt_par FOR VALUES IN (1)",
			"CREATE TABLE pt_ch2 PARTITION OF pt_par FOR VALUES IN (2)",
			"CREATE TRIGGER dup_tr BEFORE INSERT ON pt_ch2 FOR EACH ROW EXECUTE FUNCTION pt_trig_fn()",
		} {
			if code := simulationCatalogCode(t, c88, stmt); code != "0" {
				t.Fatalf("partition trigger setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c88, "CREATE TRIGGER dup_tr BEFORE INSERT ON pt_par FOR EACH ROW EXECUTE FUNCTION pt_trig_fn()"); code != CodeDuplicateObject {
			t.Fatalf("CREATE TRIGGER colliding with child partition trigger answered %s, want %s", code, CodeDuplicateObject)
		}
		if par := c88.schemaByName["public"].Relations["pt_par"]; par != nil && len(c88.triggersByRel[par.OID]) != 0 {
			t.Fatal("failed parent CREATE TRIGGER registered trigger on parent")
		}
		if ch1 := c88.schemaByName["public"].Relations["pt_ch1"]; ch1 != nil && len(c88.triggersByRel[ch1.OID]) != 0 {
			t.Fatal("failed parent CREATE TRIGGER cloned trigger onto earlier sibling partition")
		}

		// CREATE OR REPLACE TRIGGER on a partitioned parent updates an existing
		// child trigger in place (preserving OID and comment), and DETACH PARTITION
		// removes cloned triggers so a subsequent reattach succeeds.
		c89 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE FUNCTION pt_rep_fn() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'",
			"CREATE TABLE pt_rep (a int) PARTITION BY LIST (a)",
			"CREATE TABLE pt_rep_c PARTITION OF pt_rep FOR VALUES IN (1)",
			"CREATE TRIGGER rep_tr BEFORE INSERT ON pt_rep_c FOR EACH ROW EXECUTE FUNCTION pt_rep_fn()",
			"COMMENT ON TRIGGER rep_tr ON pt_rep_c IS 'keep me'",
		} {
			if code := simulationCatalogCode(t, c89, stmt); code != "0" {
				t.Fatalf("trigger replace setup %s: %s", stmt, code)
			}
		}
		repChild := c89.schemaByName["public"].Relations["pt_rep_c"]
		origChildTrigOID := c89.triggersByRel[repChild.OID][0].OID
		if code := simulationCatalogCode(t, c89, "CREATE OR REPLACE TRIGGER rep_tr AFTER INSERT ON pt_rep FOR EACH ROW EXECUTE FUNCTION pt_rep_fn()"); code != "0" {
			t.Fatalf("CREATE OR REPLACE TRIGGER on parent: %s", code)
		}
		if len(c89.triggersByRel[repChild.OID]) != 1 || c89.triggersByRel[repChild.OID][0].OID != origChildTrigOID {
			t.Fatal("recursive OR REPLACE TRIGGER did not preserve child trigger OID")
		}
		if cmt, ok := c89.GetComment('g', origChildTrigOID, 0); !ok || cmt != "keep me" {
			t.Fatalf("recursive OR REPLACE TRIGGER lost child trigger comment: %q (%v)", cmt, ok)
		}
		if code := simulationCatalogCode(t, c89, "CREATE OR REPLACE TRIGGER rep_tr BEFORE INSERT ON pt_rep_c FOR EACH ROW EXECUTE FUNCTION pt_rep_fn()"); code != CodeDuplicateObject {
			t.Fatalf("direct OR REPLACE TRIGGER on child partition answered %s, want %s", code, CodeDuplicateObject)
		}
		for _, stmt := range []string{
			"ALTER TABLE pt_rep DETACH PARTITION pt_rep_c",
			"ALTER TABLE pt_rep ATTACH PARTITION pt_rep_c FOR VALUES IN (1)",
		} {
			if code := simulationCatalogCode(t, c89, stmt); code != "0" {
				t.Fatalf("DETACH + re-ATTACH with cloned trigger failed on %s: %s", stmt, code)
			}
		}

		// DROP SCHEMA CASCADE removes stranded multirange companions and their
		// owning range type in another schema.
		c90 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA mr_old",
			"CREATE SCHEMA mr_new",
			"CREATE TYPE mr_old.r AS RANGE (SUBTYPE = int4)",
			"ALTER TYPE mr_old.r SET SCHEMA mr_new",
			"DROP SCHEMA mr_old CASCADE",
		} {
			if code := simulationCatalogCode(t, c90, stmt); code != "0" {
				t.Fatalf("stranded multirange DROP SCHEMA CASCADE %s: %s", stmt, code)
			}
		}
		if c90.typeByName[typeKey{ns: c90.schemaByName["mr_new"].OID, name: "r"}] != nil {
			t.Fatal("DROP SCHEMA CASCADE of stranded multirange left owning range type alive")
		}
		for _, bt := range c90.typeByOID {
			if bt.OID >= FirstNormalObjectId {
				t.Fatalf("DROP SCHEMA CASCADE left user type %s (OID %d)", bt.TypeName, bt.OID)
			}
		}

		// DROP TABLE RESTRICT honors user casts referencing the table's row type.
		c91 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE cast_rel (a int)",
			"CREATE CAST (cast_rel AS text) WITH INOUT",
		} {
			if code := simulationCatalogCode(t, c91, stmt); code != "0" {
				t.Fatalf("table rowtype cast setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c91, "DROP TABLE cast_rel RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP TABLE RESTRICT with row-type cast answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c91, "DROP TABLE cast_rel CASCADE"); code != "0" {
			t.Fatalf("DROP TABLE CASCADE with row-type cast: %s", code)
		}

		// Failed ALTER POLICY preserves existing predicate and expression dependencies.
		c92 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE FUNCTION pol_guard_fn(int) RETURNS bool LANGUAGE sql AS 'SELECT true'",
			"CREATE TABLE pol_guard_t (a int)",
			"CREATE POLICY pol_g ON pol_guard_t AS RESTRICTIVE USING (pol_guard_fn(a))",
		} {
			if code := simulationCatalogCode(t, c92, stmt); code != "0" {
				t.Fatalf("policy guard setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c92, "ALTER POLICY pol_g ON pol_guard_t USING (missing_col > 0)"); code != CodeUndefinedColumn {
			t.Fatalf("ALTER POLICY with missing column answered %s, want %s", code, CodeUndefinedColumn)
		}
		if code := simulationCatalogCode(t, c92, "DROP FUNCTION pol_guard_fn(int) RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("failed ALTER POLICY erased existing function dependency (got %s)", code)
		}

		// Identity sequences added via ALTER TABLE inherit the table owner rather
		// than the executing role, so DROP OWNED BY the executing role leaves them intact.
		c93 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE id_owner",
			"CREATE ROLE id_admin",
			"SET ROLE id_owner",
			"CREATE TABLE id_tbl (x int NOT NULL)",
			"SET ROLE id_admin",
			"ALTER TABLE id_tbl ADD COLUMN id1 int GENERATED ALWAYS AS IDENTITY",
			"ALTER TABLE id_tbl ALTER COLUMN x ADD GENERATED BY DEFAULT AS IDENTITY",
			"DROP OWNED BY id_admin",
		} {
			if code := simulationCatalogCode(t, c93, stmt); code != "0" {
				t.Fatalf("identity sequence owner %s: %s", stmt, code)
			}
		}
		for _, seqName := range []string{"id_tbl_id1_seq", "id_tbl_x_seq"} {
			seq := c93.schemaByName["public"].Sequences[seqName]
			if seq == nil || seq.OwnerName != "id_owner" {
				t.Fatalf("sequence %s missing or wrong owner after DROP OWNED BY id_admin: %+v", seqName, seq)
			}
		}

		// ALTER OPERATOR (type, NONE) OWNER TO preserves the postfix unary signature
		// rather than mutating a same-named prefix unary operator. From 14
		// no postfix operator exists, and the lookup says so with 42601
		// (cmt/ssch/dr.*.postfix on 14-18).
		// pg: src/backend/parser/parse_oper.c — LookupOperName
		c94 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE op_alice",
			"CREATE ROLE op_bob",
			"SET ROLE op_alice",
			"CREATE FUNCTION ufn(int) RETURNS int LANGUAGE sql AS 'SELECT $1'",
			"CREATE OPERATOR #@ (RIGHTARG = int, FUNCTION = ufn)",
		} {
			if code := simulationCatalogCode(t, c94, stmt); code != "0" {
				t.Fatalf("unary operator owner setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c94, "ALTER OPERATOR #@ (int, NONE) OWNER TO op_bob"); code != CodeSyntaxError {
			t.Fatalf("ALTER OPERATOR postfix signature answered %s, want %s", code, CodeSyntaxError)
		}
		prefOp := c94.operByKey[operKey{name: "#@", left: 0, right: INT4OID}][0]
		if c94.operatorOwners[prefOp.OID] != "op_alice" {
			t.Fatalf("postfix ALTER OPERATOR mutated prefix operator owner to %q", c94.operatorOwners[prefOp.OID])
		}
		if code := simulationCatalogCode(t, c94, "ALTER OPERATOR #@ (NONE, int) OWNER TO op_bob"); code != "0" {
			t.Fatalf("ALTER OPERATOR prefix signature: %s", code)
		}
		if c94.operatorOwners[prefOp.OID] != "op_bob" {
			t.Fatalf("prefix ALTER OPERATOR did not update owner: %q", c94.operatorOwners[prefOp.OID])
		}

		// GRANT enforces routine/domain object kinds on built-in and user objects.
		c95 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c95, "GRANT EXECUTE ON PROCEDURE pg_catalog.abs(integer) TO PUBLIC"); code != CodeWrongObjectType {
			t.Fatalf("GRANT EXECUTE ON PROCEDURE pg_catalog.abs(integer) answered %s, want %s", code, CodeWrongObjectType)
		}
		if code := simulationCatalogCode(t, c95, "GRANT EXECUTE ON PROCEDURE pg_catalog.clock_timestamp TO PUBLIC"); code != CodeUndefinedFunction {
			t.Fatalf("GRANT EXECUTE ON PROCEDURE pg_catalog.clock_timestamp answered %s, want %s", code, CodeUndefinedFunction)
		}
		if code := simulationCatalogCode(t, c95, "GRANT EXECUTE ON FUNCTION pg_catalog.abs TO PUBLIC"); code != CodeAmbiguousFunction {
			t.Fatalf("GRANT EXECUTE ON FUNCTION pg_catalog.abs answered %s, want %s", code, CodeAmbiguousFunction)
		}
		if code := simulationCatalogCode(t, c95, "GRANT USAGE ON DOMAIN int4 TO PUBLIC"); code != CodeWrongObjectType {
			t.Fatalf("GRANT USAGE ON DOMAIN int4 answered %s, want %s", code, CodeWrongObjectType)
		}
		if code := simulationCatalogCode(t, c95, "GRANT EXECUTE ON FUNCTION pg_catalog.abs(integer) TO PUBLIC"); code != "0" {
			t.Fatalf("GRANT EXECUTE ON FUNCTION pg_catalog.abs(integer): %s", code)
		}

		// Extension-created schemas are pinned while the extension exists, honor
		// RESTRICT when non-member objects reside in them, and are removed on DROP EXTENSION.
		RegisterExtensionSQL("test_schema_ext", "CREATE SCHEMA ext_aux_ns; CREATE TABLE ext_aux_ns.ext_t (a int);")
		defer delete(extensionScripts, "test_schema_ext")
		c96 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c96, "CREATE EXTENSION test_schema_ext"); code != "0" {
			t.Fatalf("CREATE EXTENSION test_schema_ext: %s", code)
		}
		if code := simulationCatalogCode(t, c96, "DROP SCHEMA ext_aux_ns CASCADE"); code != CodeDependentObjects {
			t.Fatalf("DROP SCHEMA on extension-owned schema answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c96, "CREATE TABLE ext_aux_ns.usr_t (a int)"); code != "0" {
			t.Fatalf("CREATE TABLE ext_aux_ns.usr_t: %s", code)
		}
		if code := simulationCatalogCode(t, c96, "DROP EXTENSION test_schema_ext RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION RESTRICT with user table in ext schema answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c96, "DROP EXTENSION test_schema_ext CASCADE"); code != "0" {
			t.Fatalf("DROP EXTENSION CASCADE with user table in ext schema: %s", code)
		}
		if c96.schemaByName["ext_aux_ns"] != nil {
			t.Fatal("DROP EXTENSION CASCADE left extension-created schema alive")
		}
		for _, stmt := range []string{
			"CREATE EXTENSION test_schema_ext",
			"DROP EXTENSION test_schema_ext",
		} {
			if code := simulationCatalogCode(t, c96, stmt); code != "0" {
				t.Fatalf("reinstall/drop test_schema_ext %s: %s", stmt, code)
			}
		}
		if c96.schemaByName["ext_aux_ns"] != nil {
			t.Fatal("DROP EXTENSION left extension-created schema alive")
		}

		// CREATE OPERATOR only resolves unqualified implementation functions on search_path.
		c97 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA hidden_op_ns",
			"CREATE FUNCTION hidden_op_ns.hid_add(int, int) RETURNS int LANGUAGE sql AS 'SELECT $1 + $2'",
		} {
			if code := simulationCatalogCode(t, c97, stmt); code != "0" {
				t.Fatalf("hidden operator fn setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c97, "CREATE OPERATOR public.## (LEFTARG = int, RIGHTARG = int, FUNCTION = hid_add)"); code != CodeUndefinedFunction {
			t.Fatalf("CREATE OPERATOR with hidden function answered %s, want %s", code, CodeUndefinedFunction)
		}

		// Partitions inherit their parent's explicit table access method when USING is omitted.
		RegisterExtensionSQL("test_part_tam_ext", "CREATE ACCESS METHOD part_tam TYPE TABLE HANDLER heap_tableam_handler;")
		defer delete(extensionScripts, "test_part_tam_ext")
		c98 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_part_tam_ext",
			"CREATE TABLE p_tam (a int) PARTITION BY LIST (a) USING part_tam",
			"RESET default_table_access_method",
			"CREATE TABLE c_tam PARTITION OF p_tam FOR VALUES IN (1)",
			"ALTER TABLE p_tam DETACH PARTITION c_tam",
			"DROP TABLE p_tam",
		} {
			if code := simulationCatalogCode(t, c98, stmt); code != "0" {
				t.Fatalf("partition table AM setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c98, "DROP EXTENSION test_part_tam_ext RESTRICT"); code != CodeDependentObjects {
			t.Fatalf("DROP EXTENSION RESTRICT with detached partition using inherited AM answered %s, want %s", code, CodeDependentObjects)
		}

		// Failed CREATE TABLE PARTITION BY with an extension table access method
		// leaves neither a relation nor a dependency on the access method behind.
		RegisterExtensionSQL("test_bad_part_tam_ext", "CREATE ACCESS METHOD bad_part_tam TYPE TABLE HANDLER heap_tableam_handler;")
		defer delete(extensionScripts, "test_bad_part_tam_ext")
		c99 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c99, "CREATE EXTENSION test_bad_part_tam_ext"); code != "0" {
			t.Fatalf("CREATE EXTENSION test_bad_part_tam_ext: %s", code)
		}
		if code := simulationCatalogCode(t, c99, "CREATE TABLE bad_p (id serial, a int, b int) PARTITION BY LIST (a, b) USING bad_part_tam"); code != CodeInvalidObjectDefinition {
			t.Fatalf("invalid multi-column LIST partition answered %s, want %s", code, CodeInvalidObjectDefinition)
		}
		if c99.schemaByName["public"].Relations["bad_p"] != nil || len(c99.schemaByName["public"].Sequences) != 0 {
			t.Fatal("failed CREATE TABLE PARTITION BY leaked relation or serial sequence")
		}
		if code := simulationCatalogCode(t, c99, "DROP EXTENSION test_bad_part_tam_ext RESTRICT"); code != "0" {
			t.Fatalf("DROP EXTENSION RESTRICT after rolled-back CREATE TABLE answered %s, want 0", code)
		}

		// Failed ALTER TABLE ADD COLUMN with an invalid inline CHECK rolls back
		// both the added column and any identity sequence it created.
		c100 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c100, "CREATE TABLE add_rb (id int)"); code != "0" {
			t.Fatalf("CREATE TABLE add_rb: %s", code)
		}
		if code := simulationCatalogCode(t, c100, "ALTER TABLE add_rb ADD COLUMN bad int GENERATED ALWAYS AS IDENTITY CHECK (bad)"); code != CodeDatatypeMismatch {
			t.Fatalf("ALTER TABLE ADD COLUMN with non-boolean CHECK answered %s, want %s", code, CodeDatatypeMismatch)
		}
		if rel := c100.schemaByName["public"].Relations["add_rb"]; rel == nil || len(rel.Columns) != 1 {
			t.Fatalf("failed ADD COLUMN left extra column on add_rb: %+v", rel)
		}
		if len(c100.schemaByName["public"].Sequences) != 0 {
			t.Fatalf("failed ADD COLUMN leaked identity sequence: %+v", c100.schemaByName["public"].Sequences)
		}

		// Index and UNIQUE INCLUDE naming deduplicates repeated column names
		// across key and INCLUDE lists, and REPLICA IDENTITY FULL/NOTHING/DEFAULT
		// round-trips through Diff.
		c101 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE inc_t (a int, b int)",
			"CREATE INDEX ON inc_t (a, a)",
			"CREATE INDEX ON inc_t (a) INCLUDE (a, a)",
			"ALTER TABLE inc_t ADD UNIQUE (a) INCLUDE (a)",
		} {
			if code := simulationCatalogCode(t, c101, stmt); code != "0" {
				t.Fatalf("inc_t setup %s: %s", stmt, code)
			}
		}
		for _, wantIdx := range []string{"inc_t_a_a1_idx", "inc_t_a_a1_a2_idx", "inc_t_a_a1_key"} {
			if c101.schemaByName["public"].Indexes[wantIdx] == nil {
				t.Fatalf("expected auto-named index %q in schema, got %v", wantIdx, c101.schemaByName["public"].Indexes)
			}
		}

		// CREATE TABLE ... AS EXECUTE creates a relation from the prepared SELECT
		// query, and failed multi-subcommand ALTER TABLE restores REPLICA IDENTITY.
		c102 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"PREPARE p_ctas AS SELECT 1 AS id, 'ok'::text AS label",
			"CREATE TABLE t_exec AS EXECUTE p_ctas",
		} {
			if code := simulationCatalogCode(t, c102, stmt); code != "0" {
				t.Fatalf("CTAS EXECUTE %s: %s", stmt, code)
			}
		}
		tExec := c102.schemaByName["public"].Relations["t_exec"]
		if tExec == nil || len(tExec.Columns) != 2 || tExec.Columns[0].Name != "id" || tExec.Columns[1].Name != "label" {
			t.Fatalf("unexpected columns on t_exec: %+v", tExec)
		}
		if code := simulationCatalogCode(t, c102, "ALTER TABLE t_exec REPLICA IDENTITY FULL, DROP COLUMN missing_col"); code != CodeUndefinedColumn {
			t.Fatalf("ALTER TABLE REPLICA IDENTITY + bad DROP answered %s, want %s", code, CodeUndefinedColumn)
		}
		if tExec.ReplicaIdentity == 'f' {
			t.Fatal("failed ALTER TABLE left ReplicaIdentity='f' mutated")
		}

		// Review round 1 regressions:
		// 1. EXCLUDE ... INCLUDE (...) migration rendering and round-trip.
		// 2. DISCARD PLANS retains prepared statements; DISCARD ALL drops them.
		// 3. Top-level whole-row Var deparses with ::typename cast so reparsing
		//    preserves the single composite column.
		// 4. Failed multi-action ALTER TABLE restores both ReplicaIdentity and
		//    index IsReplicaIdent flags.
		// 5. WITH CHECK OPTION over a non-updatable view checks only the outer
		//    query locally at definition time.
		c103Base := NewWithVersion(PG17)
		c103To := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c103Base, "CREATE TABLE ex_inc (a int4range, b text)"); code != "0" {
			t.Fatalf("c103Base setup: %s", code)
		}
		if code := simulationCatalogCode(t, c103To, "CREATE TABLE ex_inc (a int4range, b text, CONSTRAINT ex_inc_c EXCLUDE USING gist (a WITH &&) INCLUDE (b))"); code != "0" {
			t.Fatalf("c103To setup: %s", code)
		}
		migPlan := GenerateMigration(c103Base, c103To, Diff(c103Base, c103To))
		if !strings.Contains(migPlan.SQL(), "INCLUDE (b)") {
			t.Fatalf("expected EXCLUDE migration to emit INCLUDE (b), got:\n%s", migPlan.SQL())
		}
		if code := simulationCatalogCode(t, c103Base, migPlan.SQL()); code != "0" {
			t.Fatalf("applying EXCLUDE INCLUDE migration failed with %s:\n%s", code, migPlan.SQL())
		}
		if rem := GenerateMigration(c103Base, c103To, Diff(c103Base, c103To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining migration ops after applying EXCLUDE INCLUDE, got:\n%s", rem.SQL())
		}

		c103 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"PREPARE p_keep AS SELECT 42 AS v",
			"DISCARD PLANS",
			"CREATE TABLE t_after_discard_plans AS EXECUTE p_keep",
			"DISCARD ALL",
		} {
			if code := simulationCatalogCode(t, c103, stmt); code != "0" {
				t.Fatalf("DISCARD PLANS / ALL %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c103, "CREATE TABLE t_after_discard_all AS EXECUTE p_keep"); code != CodeInvalidSQLStatementName {
			t.Fatalf("CTAS EXECUTE after DISCARD ALL answered %s, want %s", code, CodeInvalidSQLStatementName)
		}

		for _, stmt := range []string{
			"CREATE TABLE wr_t (a int NOT NULL, b text)",
			"CREATE UNIQUE INDEX wr_t_idx ON wr_t (a)",
			"ALTER TABLE wr_t REPLICA IDENTITY USING INDEX wr_t_idx",
			"CREATE VIEW wr_v AS SELECT wr_t, (wr_t IS NOT NULL) AS j FROM wr_t",
			"CREATE VIEW v_agg AS SELECT count(*) AS c FROM wr_t",
			"CREATE VIEW v_outer_casc AS SELECT c FROM v_agg WITH CHECK OPTION",
			"CREATE VIEW v_outer_loc AS SELECT c FROM v_agg WITH LOCAL CHECK OPTION",
		} {
			if code := simulationCatalogCode(t, c103, stmt); code != "0" {
				t.Fatalf("c103 view/replica setup %s: %s", stmt, code)
			}
		}
		wrDef, err := c103.GetViewDefinition("", "wr_v")
		if err != nil {
			t.Fatalf("GetViewDefinition(wr_v): %v", err)
		}
		if !strings.Contains(wrDef, "wr_t.*::wr_t AS wr_t") || !strings.Contains(wrDef, "wr_t.* IS NOT NULL") {
			t.Fatalf("unexpected whole-row view definition:\n%s", wrDef)
		}
		if code := simulationCatalogCode(t, c103, "CREATE VIEW wr_v_reparse AS "+wrDef); code != "0" {
			t.Fatalf("reparsing whole-row viewdef failed with %s:\n%s", code, wrDef)
		}
		if reparsed := c103.schemaByName["public"].Relations["wr_v_reparse"]; reparsed == nil || len(reparsed.Columns) != 2 {
			t.Fatalf("reparsed whole-row view should keep 2 columns, got %+v", reparsed)
		}
		if code := simulationCatalogCode(t, c103, "ALTER TABLE wr_t REPLICA IDENTITY FULL, ALTER COLUMN missing SET STATISTICS 10"); code != CodeUndefinedColumn {
			t.Fatalf("ALTER TABLE REPLICA IDENTITY + bad SET STATISTICS answered %s, want %s", code, CodeUndefinedColumn)
		}
		wrRel := c103.schemaByName["public"].Relations["wr_t"]
		wrIdx := c103.schemaByName["public"].Indexes["wr_t_idx"]
		if wrRel.ReplicaIdentity != 'i' || !wrIdx.IsReplicaIdent {
			t.Fatalf("failed ALTER TABLE did not restore index replica identity: rel=%q idx=%v", wrRel.ReplicaIdentity, wrIdx.IsReplicaIdent)
		}

		// Review round 2 regressions:
		// 1. PREPARE parameter types and EXECUTE argument types propagate to CTAS columns.
		// 2. Multi-action ALTER TABLE rolls back AT_SetStorage (and other column fields).
		// 3. Failed REFRESH MATERIALIZED VIEW CONCURRENTLY leaves IsPopulated=false.
		// 4. DROP COLLATION RESTRICT / CASCADE tracks column and index dependencies.
		c104 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"PREPARE q_typed(int4) AS SELECT $1 AS x",
			"CREATE TABLE t_q_typed AS EXECUTE q_typed(1)",
			"PREPARE q_inferred AS SELECT $1 AS y",
			"CREATE TABLE t_q_inferred AS EXECUTE q_inferred('hello'::text)",
		} {
			if code := simulationCatalogCode(t, c104, stmt); code != "0" {
				t.Fatalf("CTAS prepared param %s: %s", stmt, code)
			}
		}
		if r := c104.schemaByName["public"].Relations["t_q_typed"]; r == nil || len(r.Columns) != 1 || r.Columns[0].TypeOID != INT4OID {
			t.Fatalf("expected t_q_typed.x to have INT4OID, got %+v", r)
		}
		if r := c104.schemaByName["public"].Relations["t_q_inferred"]; r == nil || len(r.Columns) != 1 || r.Columns[0].TypeOID != TEXTOID {
			t.Fatalf("expected t_q_inferred.y to have TEXTOID, got %+v", r)
		}

		if code := simulationCatalogCode(t, c104, "CREATE TABLE stor_t (a text)"); code != "0" {
			t.Fatalf("CREATE TABLE stor_t: %s", code)
		}
		if code := simulationCatalogCode(t, c104, "ALTER TABLE stor_t ALTER COLUMN a SET STORAGE PLAIN, ALTER COLUMN missing SET STATISTICS 10"); code != CodeUndefinedColumn {
			t.Fatalf("ALTER TABLE SET STORAGE + bad SET STATISTICS answered %s, want %s", code, CodeUndefinedColumn)
		}
		if storCol := c104.schemaByName["public"].Relations["stor_t"].Columns[0]; storCol.Storage != 'x' {
			t.Fatalf("failed ALTER TABLE left column storage=%q, want 'x'", storCol.Storage)
		}

		if code := simulationCatalogCode(t, c104, "CREATE MATERIALIZED VIEW mv_unpop_chk AS SELECT 1 AS id WITH NO DATA"); code != "0" {
			t.Fatalf("CREATE MATERIALIZED VIEW WITH NO DATA: %s", code)
		}
		if code := simulationCatalogCode(t, c104, "REFRESH MATERIALIZED VIEW CONCURRENTLY mv_unpop_chk"); code != CodeFeatureNotSupported {
			t.Fatalf("REFRESH CONCURRENTLY unpopulated answered %s, want %s", code, CodeFeatureNotSupported)
		}
		if c104.schemaByName["public"].Relations["mv_unpop_chk"].IsPopulated {
			t.Fatal("failed REFRESH CONCURRENTLY marked unpopulated matview as populated")
		}

		for _, stmt := range []string{
			"CREATE COLLATION c_use (LOCALE = 'C')",
			"CREATE TABLE t_c_use (id int, val text COLLATE c_use, plain text)",
			"CREATE INDEX idx_c_use ON t_c_use (plain COLLATE c_use)",
		} {
			if code := simulationCatalogCode(t, c104, stmt); code != "0" {
				t.Fatalf("collation dep setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c104, "DROP COLLATION c_use"); code != CodeDependentObjects {
			t.Fatalf("DROP COLLATION RESTRICT answered %s, want %s", code, CodeDependentObjects)
		}
		if c104.schemaByName["public"].Collations["c_use"] == nil {
			t.Fatal("failed DROP COLLATION removed c_use")
		}
		if code := simulationCatalogCode(t, c104, "DROP COLLATION c_use CASCADE"); code != "0" {
			t.Fatalf("DROP COLLATION CASCADE: %s", code)
		}
		if len(c104.schemaByName["public"].Relations["t_c_use"].Columns) != 2 || c104.schemaByName["public"].Indexes["idx_c_use"] != nil {
			t.Fatal("DROP COLLATION CASCADE did not drop dependent column and index")
		}

		// Review round 3 regressions:
		// 1. Duplicate PREPARE fails with 42P05 and preserves the original plan.
		// 2. Inferred-param PREPARE enforces parameter count on EXECUTE.
		// 3. Multi-action ALTER TABLE restores OfTypeOID on failure.
		// 4. ALTER COLUMN ... TYPE omitting COLLATE clears CollationName while
		//    retaining any DEFAULT-expression collation dependency.
		// 5. DROP COLLATION CASCADE on a DEFAULT expression drops only the default.
		// 6. Auto-named index does not skip names held by standalone enum/domain types.
		c105 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c105, "PREPARE q_keep AS SELECT 1 AS a"); code != "0" {
			t.Fatalf("PREPARE q_keep: %s", code)
		}
		if code := simulationCatalogCode(t, c105, "PREPARE q_keep AS SELECT 2 AS b"); code != CodeDuplicatePstatement {
			t.Fatalf("duplicate PREPARE answered %s, want %s", code, CodeDuplicatePstatement)
		}
		if code := simulationCatalogCode(t, c105, "CREATE TABLE t_keep AS EXECUTE q_keep"); code != "0" {
			t.Fatalf("CTAS EXECUTE q_keep: %s", code)
		}
		if r := c105.schemaByName["public"].Relations["t_keep"]; r == nil || len(r.Columns) != 1 || r.Columns[0].Name != "a" {
			t.Fatalf("expected original prepared query column 'a', got %+v", r)
		}

		for _, stmt := range []string{
			"CREATE TYPE ty_of AS (a int)",
			"CREATE TABLE t_of (a int)",
		} {
			if code := simulationCatalogCode(t, c105, stmt); code != "0" {
				t.Fatalf("t_of setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c105, "ALTER TABLE t_of OF ty_of, ALTER COLUMN missing SET STATISTICS 1"); code != CodeUndefinedColumn {
			t.Fatalf("ALTER TABLE OF + bad SET STATISTICS answered %s, want %s", code, CodeUndefinedColumn)
		}
		if c105.schemaByName["public"].Relations["t_of"].OfTypeOID != 0 {
			t.Fatal("failed ALTER TABLE left OfTypeOID non-zero")
		}

		for _, stmt := range []string{
			"CREATE COLLATION c_col (LOCALE = 'C')",
			"CREATE COLLATION c_dfl (LOCALE = 'C')",
			"CREATE TABLE t_col_dfl (a text COLLATE c_col DEFAULT ('x' COLLATE c_dfl))",
			"ALTER TABLE t_col_dfl ALTER COLUMN a TYPE varchar",
			"DROP COLLATION c_col",
		} {
			if code := simulationCatalogCode(t, c105, stmt); code != "0" {
				t.Fatalf("c105 collation/default %s: %s", stmt, code)
			}
		}
		colA := c105.schemaByName["public"].Relations["t_col_dfl"].Columns[0]
		if colA.CollationName != "" {
			t.Fatalf("expected ALTER COLUMN TYPE without COLLATE to reset CollationName, got %q", colA.CollationName)
		}
		if code := simulationCatalogCode(t, c105, "DROP COLLATION c_dfl"); code != CodeDependentObjects {
			t.Fatalf("DROP COLLATION c_dfl restricted by default answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c105, "DROP COLLATION c_dfl CASCADE"); code != "0" {
			t.Fatalf("DROP COLLATION c_dfl CASCADE: %s", code)
		}
		if len(c105.schemaByName["public"].Relations["t_col_dfl"].Columns) != 1 || colA.HasDefault {
			t.Fatalf("expected DROP COLLATION CASCADE to drop only default while keeping column a: cols=%d hasDefault=%v",
				len(c105.schemaByName["public"].Relations["t_col_dfl"].Columns), colA.HasDefault)
		}

		for _, stmt := range []string{
			"CREATE TYPE t_enum_idx_a_idx AS ENUM ('x')",
			"CREATE TABLE t_enum_idx (a int)",
			"CREATE INDEX ON t_enum_idx (a)",
		} {
			if code := simulationCatalogCode(t, c105, stmt); code != "0" {
				t.Fatalf("auto-named index vs enum setup %s: %s", stmt, code)
			}
		}
		if c105.schemaByName["public"].Indexes["t_enum_idx_a_idx"] == nil {
			t.Fatalf("expected auto-named index t_enum_idx_a_idx, got %v", c105.schemaByName["public"].Indexes)
		}

		// Review round 4 regressions:
		// 1. Structural multi-action ALTER TABLE rollback (ADD COLUMN, DROP COLUMN,
		//    ADD CONSTRAINT) restores columns, colByName, and constraints on failure.
		// 2. PREPARE infers parameter types at PREPARE time and defaults unconstrained
		//    parameters to text; EXECUTE assignment-coerces arguments to inferred types.
		// 3. Constraint-backed index naming ignores standalone enum/domain types.
		// 4. Explicit column STORAGE and COMPRESSION diff and emit in migrations.
		// 5. User collations diff and emit in GenerateMigration in dependency order.
		// 6. Renamed index columns (ALTER INDEX ... RENAME COLUMN) diff and migrate.
		// 7. DEALLOCATE on a missing prepared statement fails with 26000.
		c106 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c106, "CREATE TABLE t_rb_struct (a int, b int)"); code != "0" {
			t.Fatalf("CREATE TABLE t_rb_struct: %s", code)
		}
		if code := simulationCatalogCode(t, c106, "ALTER TABLE t_rb_struct ADD COLUMN c int, ALTER COLUMN missing SET STATISTICS 10"); code != CodeUndefinedColumn {
			t.Fatalf("ALTER TABLE ADD COLUMN + bad SET STATISTICS answered %s, want %s", code, CodeUndefinedColumn)
		}
		rbRel := c106.schemaByName["public"].Relations["t_rb_struct"]
		if _, hasC := rbRel.colByName["c"]; len(rbRel.Columns) != 2 || hasC {
			t.Fatalf("failed ALTER TABLE ADD COLUMN leaked column c: cols=%d hasC=%v", len(rbRel.Columns), hasC)
		}
		if code := simulationCatalogCode(t, c106, "ALTER TABLE t_rb_struct DROP COLUMN b, ADD UNIQUE (a), ALTER COLUMN missing SET STATISTICS 10"); code != CodeUndefinedColumn {
			t.Fatalf("ALTER TABLE DROP COLUMN + ADD UNIQUE + bad SET STATISTICS answered %s, want %s", code, CodeUndefinedColumn)
		}
		if bIdx, hasB := rbRel.colByName["b"]; len(rbRel.Columns) != 2 || !hasB || bIdx != 1 || len(c106.consByRel[rbRel.OID]) != 0 || len(c106.indexesByRel[rbRel.OID]) != 0 {
			t.Fatalf("failed ALTER TABLE DROP COLUMN/ADD UNIQUE did not restore structural state: cols=%d hasB=%v bIdx=%d cons=%d idxs=%d",
				len(rbRel.Columns), hasB, bIdx, len(c106.consByRel[rbRel.OID]), len(c106.indexesByRel[rbRel.OID]))
		}

		for _, stmt := range []string{
			"PREPARE q_r4_add AS SELECT $1 + 1 AS x",
			"CREATE TABLE t_r4_add AS EXECUTE q_r4_add(1::bigint)",
			"PREPARE q_r4_bare AS SELECT $1 AS x",
			"CREATE TABLE t_r4_bare AS EXECUTE q_r4_bare(1)",
		} {
			if code := simulationCatalogCode(t, c106, stmt); code != "0" {
				t.Fatalf("c106 PREPARE/EXECUTE %s: %s", stmt, code)
			}
		}
		if r := c106.schemaByName["public"].Relations["t_r4_add"]; r == nil || r.Columns[0].TypeOID != INT4OID {
			t.Fatalf("expected t_r4_add.x to have INT4OID (inferred $1 + 1), got %+v", r)
		}
		if r := c106.schemaByName["public"].Relations["t_r4_bare"]; r == nil || r.Columns[0].TypeOID != TEXTOID {
			t.Fatalf("expected t_r4_bare.x to have TEXTOID (unconstrained $1 defaults to text), got %+v", r)
		}
		if code := simulationCatalogCode(t, c106, "DEALLOCATE missing_r4_stmt"); code != CodeInvalidSQLStatementName {
			t.Fatalf("DEALLOCATE missing_r4_stmt answered %s, want %s", code, CodeInvalidSQLStatementName)
		}

		for _, stmt := range []string{
			"CREATE TYPE t_u_r4_a_key AS ENUM ('x')",
			"CREATE TABLE t_u_r4 (a int UNIQUE)",
		} {
			if code := simulationCatalogCode(t, c106, stmt); code != "0" {
				t.Fatalf("c106 constraint vs enum %s: %s", stmt, code)
			}
		}
		if c106.schemaByName["public"].Indexes["t_u_r4_a_key"] == nil {
			t.Fatalf("expected UNIQUE constraint index t_u_r4_a_key, got %v", c106.schemaByName["public"].Indexes)
		}

		c106From := NewWithVersion(PG17)
		c106To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t_sc_mod (a text, b text STORAGE EXTERNAL COMPRESSION lz4)",
			"CREATE TABLE t_idx_ren (a int)",
			"CREATE INDEX idx_ren ON t_idx_ren ((a + 1))",
		} {
			if code := simulationCatalogCode(t, c106From, stmt); code != "0" {
				t.Fatalf("c106From setup %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE COLLATION coll_r4 (LOCALE = 'C')",
			"CREATE TABLE t_sc_new (a text COLLATE coll_r4 STORAGE EXTERNAL COMPRESSION lz4 NOT NULL)",
			"CREATE TABLE t_sc_mod (a text STORAGE MAIN COMPRESSION pglz, b text)",
			"CREATE TABLE t_idx_ren (a int)",
			"CREATE INDEX idx_ren ON t_idx_ren ((a + 1))",
			"ALTER TABLE idx_ren RENAME COLUMN expr TO plus_one",
		} {
			if code := simulationCatalogCode(t, c106To, stmt); code != "0" {
				t.Fatalf("c106To setup %s: %s", stmt, code)
			}
		}
		mig106 := GenerateMigration(c106From, c106To, Diff(c106From, c106To))
		migSQL := mig106.SQL()
		for _, wantFrag := range []string{
			"CREATE COLLATION",
			"STORAGE EXTERNAL",
			"COMPRESSION lz4",
			"SET STORAGE MAIN",
			"SET COMPRESSION pglz",
			"SET STORAGE DEFAULT",
			"SET COMPRESSION DEFAULT",
			"RENAME COLUMN",
		} {
			if !strings.Contains(migSQL, wantFrag) {
				t.Fatalf("expected migration SQL to contain %q, got:\n%s", wantFrag, migSQL)
			}
		}
		if code := simulationCatalogCode(t, c106From, migSQL); code != "0" {
			t.Fatalf("applying c106 migration failed with %s:\n%s", code, migSQL)
		}
		if rem := GenerateMigration(c106From, c106To, Diff(c106From, c106To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining migration ops after c106 round-trip, got:\n%s", rem.SQL())
		}

		// Review round 5 regressions:
		// 1. Dropping a DEFAULT that references the same user collation as the
		//    column's explicit COLLATE leaves exactly one collation dependency so
		//    subsequent ALTER COLUMN TYPE (without COLLATE) allows DROP COLLATION.
		// 2. Replacing a collation whose definition changed while retained columns,
		//    defaults, indexes, constraints, domains, and views reference it
		//    detaches/rebuilds dependents before DROP COLLATION and restores them
		//    after CREATE COLLATION.
		c107 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE COLLATION c_same_r5 (LOCALE = 'C')",
			"CREATE DOMAIN d_keep_r5 AS text",
			"CREATE TABLE t_same_r5 (a text COLLATE c_same_r5 DEFAULT ('x' COLLATE c_same_r5), b d_keep_r5 DEFAULT ('y'::d_keep_r5))",
			"ALTER TABLE t_same_r5 ALTER COLUMN a DROP DEFAULT",
			"ALTER TABLE t_same_r5 ALTER COLUMN b DROP DEFAULT",
			"ALTER TABLE t_same_r5 ALTER COLUMN a TYPE varchar",
			"DROP COLLATION c_same_r5",
		} {
			if code := simulationCatalogCode(t, c107, stmt); code != "0" {
				t.Fatalf("c107 %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c107, "DROP DOMAIN d_keep_r5"); code != CodeDependentObjects {
			t.Fatalf("DROP DOMAIN d_keep_r5 after DROP DEFAULT answered %s, want %s", code, CodeDependentObjects)
		}

		c107From := NewWithVersion(PG17)
		c107To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE COLLATION coll_repl (LOCALE = 'C')",
			"CREATE DOMAIN dom_repl AS text COLLATE coll_repl",
			"CREATE TABLE t_repl (a text COLLATE coll_repl STORAGE EXTERNAL DEFAULT ('d' COLLATE coll_repl), b text, d dom_repl, CONSTRAINT t_repl_chk CHECK (b COLLATE coll_repl <> ''))",
			"CREATE INDEX idx_repl ON t_repl (b COLLATE coll_repl)",
			"CREATE VIEW v_repl AS SELECT a, b FROM t_repl",
		} {
			if code := simulationCatalogCode(t, c107From, stmt); code != "0" {
				t.Fatalf("c107From setup %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE COLLATION coll_repl (LOCALE = 'POSIX')",
			"CREATE DOMAIN dom_repl AS text COLLATE coll_repl",
			"CREATE TABLE t_repl (a text COLLATE coll_repl STORAGE EXTERNAL DEFAULT ('d' COLLATE coll_repl), b text, d dom_repl, CONSTRAINT t_repl_chk CHECK (b COLLATE coll_repl <> ''))",
			"CREATE INDEX idx_repl ON t_repl (b COLLATE coll_repl)",
			"CREATE VIEW v_repl AS SELECT a, b FROM t_repl",
		} {
			if code := simulationCatalogCode(t, c107To, stmt); code != "0" {
				t.Fatalf("c107To setup %s: %s", stmt, code)
			}
		}
		mig107 := GenerateMigration(c107From, c107To, Diff(c107From, c107To))
		if code := simulationCatalogCode(t, c107From, mig107.SQL()); code != "0" {
			t.Fatalf("applying c107 collation replacement migration failed with %s:\n%s", code, mig107.SQL())
		}
		if rem := GenerateMigration(c107From, c107To, Diff(c107From, c107To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining migration ops after c107 collation replacement, got:\n%s", rem.SQL())
		}

		// Review round 6 regressions:
		// 1. Index attribute rename cycles ((a, b) -> (b, a)) unwind without
		//    duplicate-column errors.
		// 2. CREATE COLLATION FROM missing fails with 42704 and leaves no
		//    registered collation; valid CREATE COLLATION FROM copies cleanly.
		// 3. ALTER TABLE ... SET ACCESS METHOD diffs and round-trips through
		//    GenerateMigration.
		c108 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c108, "CREATE COLLATION c_bad_r6 FROM missing_r6"); code != CodeUndefinedObject {
			t.Fatalf("CREATE COLLATION FROM missing_r6 answered %s, want %s", code, CodeUndefinedObject)
		}
		if code := simulationCatalogCode(t, c108, "CREATE TABLE t_bad_r6 (a text COLLATE c_bad_r6)"); code != CodeUndefinedObject {
			t.Fatalf("column referencing uncreated collation answered %s, want %s", code, CodeUndefinedObject)
		}
		for _, stmt := range []string{
			"CREATE COLLATION c_src_r6 (LOCALE = 'C')",
			"CREATE COLLATION c_copy_r6 FROM c_src_r6",
			"DROP COLLATION c_src_r6",
			"CREATE TABLE t_copy_r6 (a text COLLATE c_copy_r6)",
		} {
			if code := simulationCatalogCode(t, c108, stmt); code != "0" {
				t.Fatalf("c108 valid collation copy %s: %s", stmt, code)
			}
		}

		c108From := NewWithVersion(PG17)
		c108To := NewWithVersion(PG17)
		tamSetup := []string{
			"CREATE FUNCTION tam_handler_r6(internal) RETURNS table_am_handler LANGUAGE internal AS 'heap_tableam_handler'",
			"CREATE ACCESS METHOD custom_tam_r6 TYPE TABLE HANDLER tam_handler_r6",
		}
		for _, stmt := range tamSetup {
			if code := simulationCatalogCode(t, c108From, stmt); code != "0" {
				t.Fatalf("c108From tam setup %s: %s", stmt, code)
			}
			if code := simulationCatalogCode(t, c108To, stmt); code != "0" {
				t.Fatalf("c108To tam setup %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE TABLE t_cyc_r6 (x int, y int)",
			"CREATE INDEX idx_cyc_r6 ON t_cyc_r6 ((x + 1), (y + 1))",
			"ALTER TABLE idx_cyc_r6 RENAME COLUMN expr TO a",
			"ALTER TABLE idx_cyc_r6 RENAME COLUMN expr1 TO b",
			"CREATE TABLE t_am_r6 (id int)",
		} {
			if code := simulationCatalogCode(t, c108From, stmt); code != "0" {
				t.Fatalf("c108From setup %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE TABLE t_cyc_r6 (x int, y int)",
			"CREATE INDEX idx_cyc_r6 ON t_cyc_r6 ((x + 1), (y + 1))",
			"ALTER TABLE idx_cyc_r6 RENAME COLUMN expr TO b",
			"ALTER TABLE idx_cyc_r6 RENAME COLUMN expr1 TO a",
			"CREATE TABLE t_am_r6 (id int)",
			"ALTER TABLE t_am_r6 SET ACCESS METHOD custom_tam_r6",
		} {
			if code := simulationCatalogCode(t, c108To, stmt); code != "0" {
				t.Fatalf("c108To setup %s: %s", stmt, code)
			}
		}
		mig108 := GenerateMigration(c108From, c108To, Diff(c108From, c108To))
		if !strings.Contains(mig108.SQL(), "SET ACCESS METHOD") {
			t.Fatalf("expected migration SQL to contain SET ACCESS METHOD, got:\n%s", mig108.SQL())
		}
		if code := simulationCatalogCode(t, c108From, mig108.SQL()); code != "0" {
			t.Fatalf("applying c108 migration failed with %s:\n%s", code, mig108.SQL())
		}
		if rem := GenerateMigration(c108From, c108To, Diff(c108From, c108To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining migration ops after c108 round-trip, got:\n%s", rem.SQL())
		}

		// Review round 7 regressions:
		// 1. Unique index on partitioned table putting partition key only in INCLUDE is rejected (0A000).
		// 2. Index COLLATE with quoted dots in schema/name round-trips without splitting on literal dots.
		// 3. Domain collation change replaces the domain safely around dependent columns, constraints, and views.
		// 4. Range type COLLATION is retained in RangeType, diffed, and emitted in GenerateMigration.
		// 5. Stored generated column rebuilt for a modified collation preserves unchanged indexes, constraints, inbound FKs, triggers, policies, and views.
		c109Part := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c109Part, "CREATE TABLE p_inc_r7 (k int, v int) PARTITION BY LIST (k)"); code != "0" {
			t.Fatalf("c109Part CREATE TABLE failed: %s", code)
		}
		if code := simulationCatalogCode(t, c109Part, "CREATE UNIQUE INDEX p_inc_r7_bad ON p_inc_r7 (v) INCLUDE (k)"); code != CodeFeatureNotSupported {
			t.Fatalf("unique index with partition key only in INCLUDE answered %s, want %s", code, CodeFeatureNotSupported)
		}
		if code := simulationCatalogCode(t, c109Part, "CREATE UNIQUE INDEX p_inc_r7_ok ON p_inc_r7 (k) INCLUDE (v)"); code != "0" {
			t.Fatalf("unique index with partition key in key columns answered %s, want 0", code)
		}

		c109From := NewWithVersion(PG17)
		c109To := NewWithVersion(PG17)
		for _, stmt := range []string{
			`CREATE COLLATION "a.b" (LOCALE = 'C')`,
			`CREATE COLLATION coll_gen_r7 (LOCALE = 'C')`,
			`CREATE COLLATION coll_dom_a_r7 (LOCALE = 'C')`,
			`CREATE COLLATION coll_dom_b_r7 (LOCALE = 'POSIX')`,
			`CREATE DOMAIN dom_chg_r7 AS text COLLATE coll_dom_a_r7`,
			`CREATE TABLE t_gen_r7 (id int PRIMARY KEY, src text, g text COLLATE coll_gen_r7 GENERATED ALWAYS AS (lower(src)) STORED, d dom_chg_r7 DEFAULT 'x'::dom_chg_r7, CONSTRAINT t_gen_r7_uk UNIQUE (g), CONSTRAINT t_gen_r7_chk CHECK (g <> '' AND d <> ''))`,
			`CREATE INDEX idx_gen_r7 ON t_gen_r7 (g)`,
			`CREATE INDEX idx_dot_r7 ON t_gen_r7 (src COLLATE public."a.b")`,
			`CREATE TABLE t_fk_r7 (id int PRIMARY KEY, g_ref text REFERENCES t_gen_r7(g))`,
			`CREATE VIEW v_gen_r7 AS SELECT id, g, d FROM t_gen_r7`,
		} {
			if code := simulationCatalogCode(t, c109From, stmt); code != "0" {
				t.Fatalf("c109From setup %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			`CREATE COLLATION "a.b" (LOCALE = 'C')`,
			`CREATE COLLATION coll_gen_r7 (LOCALE = 'POSIX')`,
			`CREATE COLLATION coll_dom_a_r7 (LOCALE = 'C')`,
			`CREATE COLLATION coll_dom_b_r7 (LOCALE = 'POSIX')`,
			`CREATE DOMAIN dom_chg_r7 AS text COLLATE coll_dom_b_r7`,
			`CREATE TYPE rng_r7 AS RANGE (SUBTYPE = text, COLLATION = public."a.b")`,
			`CREATE TABLE t_gen_r7 (id int PRIMARY KEY, src text, g text COLLATE coll_gen_r7 GENERATED ALWAYS AS (lower(src)) STORED, d dom_chg_r7 DEFAULT 'x'::dom_chg_r7, CONSTRAINT t_gen_r7_uk UNIQUE (g), CONSTRAINT t_gen_r7_chk CHECK (g <> '' AND d <> ''))`,
			`CREATE INDEX idx_gen_r7 ON t_gen_r7 (g)`,
			`CREATE INDEX idx_dot_r7 ON t_gen_r7 (src COLLATE public."a.b")`,
			`CREATE TABLE t_fk_r7 (id int PRIMARY KEY, g_ref text REFERENCES t_gen_r7(g))`,
			`CREATE VIEW v_gen_r7 AS SELECT id, g, d FROM t_gen_r7`,
		} {
			if code := simulationCatalogCode(t, c109To, stmt); code != "0" {
				t.Fatalf("c109To setup %s: %s", stmt, code)
			}
		}
		migEmptyDot := GenerateMigration(NewWithVersion(PG17), c109To, Diff(NewWithVersion(PG17), c109To))
		if !strings.Contains(migEmptyDot.SQL(), `COLLATE public."a.b"`) {
			t.Fatalf("expected index DDL to preserve quoted dot in collation name, got:\n%s", migEmptyDot.SQL())
		}
		if !strings.Contains(migEmptyDot.SQL(), `CREATE TYPE "public"."rng_r7" AS RANGE (SUBTYPE = text, COLLATION = "public"."a.b")`) {
			t.Fatalf("expected range DDL to retain COLLATION, got:\n%s", migEmptyDot.SQL())
		}
		c109Empty := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c109Empty, migEmptyDot.SQL()); code != "0" {
			t.Fatalf("applying empty->c109To migration failed with %s:\n%s", code, migEmptyDot.SQL())
		}
		if rem := GenerateMigration(c109Empty, c109To, Diff(c109Empty, c109To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after empty->c109To, got:\n%s", rem.SQL())
		}

		mig109 := GenerateMigration(c109From, c109To, Diff(c109From, c109To))
		if code := simulationCatalogCode(t, c109From, mig109.SQL()); code != "0" {
			t.Fatalf("applying c109From->c109To migration failed with %s:\n%s", code, mig109.SQL())
		}
		if rem := GenerateMigration(c109From, c109To, Diff(c109From, c109To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c109From->c109To (generated column dependents, domain collation, range collation), got:\n%s", rem.SQL())
		}

		// Review round 8 regressions:
		// 1. Schema-qualified column collations outside search_path round-trip and diff across schemas.
		// 2. DISCARD ALL resets search_path, default_tablespace, default_table_access_method, and current role.
		// 3. CREATE RULE propagates missing-relation (42P01), wrong-relkind (42809/0A000), and duplicate-rule (42710) errors.
		// 4. CREATE COLLATION rejects RULES when provider != icu (42P17).
		// 5. ALTER COLUMN ... TYPE resets Column.Compression to 0.
		c110 := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c110, "CREATE RULE r_missing AS ON INSERT TO missing_r8 DO NOTHING"); code != CodeUndefinedTable {
			t.Fatalf("CREATE RULE on missing table answered %s, want %s", code, CodeUndefinedTable)
		}
		if code := simulationCatalogCode(t, c110, "CREATE SEQUENCE seq_r8; CREATE RULE r_seq AS ON INSERT TO seq_r8 DO NOTHING"); code != CodeWrongObjectType {
			t.Fatalf("CREATE RULE on sequence answered %s, want %s", code, CodeWrongObjectType)
		}
		if code := simulationCatalogCode(t, c110, "CREATE MATERIALIZED VIEW mv_r8 AS SELECT 1 AS a; CREATE RULE r_mv AS ON INSERT TO mv_r8 DO NOTHING"); code != CodeFeatureNotSupported {
			t.Fatalf("CREATE RULE on matview answered %s, want %s", code, CodeFeatureNotSupported)
		}
		if code := simulationCatalogCode(t, c110, "CREATE COLLATION c_bad_rules_r8 (PROVIDER = libc, LOCALE = 'C', RULES = '&a < b')"); code != CodeInvalidObjectDefinition {
			t.Fatalf("CREATE COLLATION with RULES and libc answered %s, want %s", code, CodeInvalidObjectDefinition)
		}
		if code := simulationCatalogCode(t, c110, "CREATE COLLATION c_icu_rules_r8 (PROVIDER = icu, LOCALE = 'en-x-icu', RULES = '&a < b')"); code != "0" {
			t.Fatalf("CREATE COLLATION with RULES and icu answered %s, want 0", code)
		}
		for _, stmt := range []string{
			"CREATE SCHEMA s_disc_r8",
			"CREATE ROLE role_disc_r8",
			"CREATE TABLESPACE ts_disc_r8 LOCATION '/tmp/ts_disc_r8'",
			"CREATE FUNCTION tam_disc_r8(internal) RETURNS table_am_handler LANGUAGE internal AS 'heap_tableam_handler'",
			"CREATE ACCESS METHOD am_disc_r8 TYPE TABLE HANDLER tam_disc_r8",
			"SET search_path = s_disc_r8",
			"SET ROLE role_disc_r8",
			"SET default_tablespace = ts_disc_r8",
			"SET default_table_access_method = am_disc_r8",
			"PREPARE p_disc_r8 AS SELECT 1",
			"DISCARD ALL",
			"CREATE TABLE t_after_disc_r8 (a text COMPRESSION pglz)",
		} {
			if code := simulationCatalogCode(t, c110, stmt); code != "0" {
				t.Fatalf("c110 %s: %s", stmt, code)
			}
		}
		relAfter := c110.GetRelation("public", "t_after_disc_r8")
		if relAfter == nil || relAfter.Tablespace != "" || relAfter.AccessMethod != "" || relAfter.OwnerName != "postgres" {
			t.Fatalf("expected DISCARD ALL to reset schema/tablespace/am/role, got rel=%+v", relAfter)
		}
		if relAfter.Columns[0].Compression != 'p' {
			t.Fatalf("expected initial Compression 'p', got %q", relAfter.Columns[0].Compression)
		}
		if code := simulationCatalogCode(t, c110, "ALTER TABLE t_after_disc_r8 ALTER COLUMN a TYPE varchar"); code != "0" {
			t.Fatalf("ALTER COLUMN TYPE answered %s, want 0", code)
		}
		if relAfter.Columns[0].Compression != 0 {
			t.Fatalf("expected ALTER COLUMN TYPE to reset Compression to 0, got %q", relAfter.Columns[0].Compression)
		}

		c110From := NewWithVersion(PG17)
		c110To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA s1_r8",
			"CREATE SCHEMA s2_r8",
			"CREATE COLLATION s1_r8.c_shared (LOCALE = 'C')",
			"CREATE COLLATION s2_r8.c_shared (LOCALE = 'POSIX')",
			"CREATE TABLE public.t_qcoll_r8 (a text COLLATE s1_r8.c_shared)",
		} {
			if code := simulationCatalogCode(t, c110From, stmt); code != "0" {
				t.Fatalf("c110From %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE SCHEMA s1_r8",
			"CREATE SCHEMA s2_r8",
			"CREATE COLLATION s1_r8.c_shared (LOCALE = 'C')",
			"CREATE COLLATION s2_r8.c_shared (LOCALE = 'POSIX')",
			"CREATE TABLE public.t_qcoll_r8 (a text COLLATE s2_r8.c_shared)",
		} {
			if code := simulationCatalogCode(t, c110To, stmt); code != "0" {
				t.Fatalf("c110To %s: %s", stmt, code)
			}
		}
		migEmpty110 := GenerateMigration(NewWithVersion(PG17), c110To, Diff(NewWithVersion(PG17), c110To))
		c110Empty := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c110Empty, migEmpty110.SQL()); code != "0" {
			t.Fatalf("applying empty->c110To failed with %s:\n%s", code, migEmpty110.SQL())
		}
		if rem := GenerateMigration(c110Empty, c110To, Diff(c110Empty, c110To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after empty->c110To, got:\n%s", rem.SQL())
		}
		mig110 := GenerateMigration(c110From, c110To, Diff(c110From, c110To))
		if len(mig110.Ops) == 0 {
			t.Fatal("expected migration ops when changing column collation from s1_r8.c_shared to s2_r8.c_shared")
		}
		if code := simulationCatalogCode(t, c110From, mig110.SQL()); code != "0" {
			t.Fatalf("applying c110From->c110To failed with %s:\n%s", code, mig110.SQL())
		}
		if rem := GenerateMigration(c110From, c110To, Diff(c110From, c110To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c110From->c110To, got:\n%s", rem.SQL())
		}

		// Review round 9 regressions:
		// 1. Explicit column collations populate Column.Collation so conflicting
		//    implicit collations in views fail with 42P22.
		// 2. RESET ALL preserves the active SET ROLE (unlike DISCARD ALL).
		// 3. Dropped collations referenced only by a retained column's default
		//    expression defer DROP COLLATION to PhaseLateDrop after DROP DEFAULT.
		c111 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE COLLATION c1_r9 (LOCALE = 'C')",
			"CREATE COLLATION c2_r9 (LOCALE = 'POSIX')",
			"CREATE TABLE t_coll_r9 (a text COLLATE c1_r9, b text COLLATE c2_r9)",
		} {
			if code := simulationCatalogCode(t, c111, stmt); code != "0" {
				t.Fatalf("c111 %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c111, "CREATE VIEW v_coll_u_r9 AS SELECT a FROM t_coll_r9 UNION SELECT b FROM t_coll_r9"); code != CodeCollationMismatch {
			t.Fatalf("UNION view over conflicting explicit column collations answered %s, want %s", code, CodeCollationMismatch)
		}
		if code := simulationCatalogCode(t, c111, "CREATE VIEW v_coll_ua_r9 AS SELECT a FROM t_coll_r9 UNION ALL SELECT b FROM t_coll_r9"); code != CodeIndeterminateCollation {
			t.Fatalf("UNION ALL view over conflicting explicit column collations answered %s, want %s", code, CodeIndeterminateCollation)
		}
		if code := simulationCatalogCode(t, c111, "CREATE VIEW v_coll_rep_r9 AS SELECT a AS x FROM t_coll_r9; CREATE OR REPLACE VIEW v_coll_rep_r9 AS SELECT b AS x FROM t_coll_r9"); code != CodeInvalidTableDefinition {
			t.Fatalf("CREATE OR REPLACE VIEW changing column collation answered %s, want %s", code, CodeInvalidTableDefinition)
		}
		for _, stmt := range []string{
			"CREATE ROLE app_role_r9",
			"SET ROLE app_role_r9",
			"RESET ALL",
			"CREATE TABLE t_role_r9 (id int)",
		} {
			if code := simulationCatalogCode(t, c111, stmt); code != "0" {
				t.Fatalf("c111 role %s: %s", stmt, code)
			}
		}
		if rel := c111.GetRelation("public", "t_role_r9"); rel == nil || rel.OwnerName != "app_role_r9" {
			t.Fatalf("expected RESET ALL to preserve active SET ROLE app_role_r9, got %+v", rel)
		}

		c111From := NewWithVersion(PG17)
		c111To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE COLLATION c_dfl_r9 (LOCALE = 'C')",
			"CREATE TABLE t_dfl_r9 (a text DEFAULT ('x' COLLATE c_dfl_r9))",
		} {
			if code := simulationCatalogCode(t, c111From, stmt); code != "0" {
				t.Fatalf("c111From %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c111To, "CREATE TABLE t_dfl_r9 (a text)"); code != "0" {
			t.Fatalf("c111To CREATE TABLE: %s", code)
		}
		mig111 := GenerateMigration(c111From, c111To, Diff(c111From, c111To))
		if code := simulationCatalogCode(t, c111From, mig111.SQL()); code != "0" {
			t.Fatalf("applying c111From->c111To (dropping default + collation) failed with %s:\n%s", code, mig111.SQL())
		}
		if rem := GenerateMigration(c111From, c111To, Diff(c111From, c111To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c111From->c111To, got:\n%s", rem.SQL())
		}

		// Review round 10 regressions:
		// 1. Bounded varlena columns below TOAST_TUPLE_THRESHOLD (2032) do not
		//    need a TOAST table (so ALTER TABLE ... SET (toast.*) ignores
		//    toast.* on varchar(1)/varchar(501) and rejects unknown toast.* on
		//    varchar(502)/text/domains), while CREATE TABLE validates toast.*
		//    unconditionally like PostgreSQL's DefineRelation.
		// 2. REPLICA IDENTITY carries ReplicaIdentityStmt in the AST so AST-only
		//    ProcessUtility callers apply FULL, NOTHING, DEFAULT, and USING INDEX.
		// 3. DROP COLLATION ... CASCADE drops inherited and partitioned column
		//    dependents recursively, and rolls back cleanly when a dependent
		//    column (such as a partition key) cannot be dropped.
		// 4. CREATE RULE definitions and firing modes are stored on Relation,
		//    compared in compareRelation and compareView, and emitted in
		//    GenerateMigration (including rule renames, mode changes, and view
		//    rebuilds).
		c112 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t_vc1_r10 (v varchar(1))",
			"CREATE TABLE t_vc501_r10 (v varchar(501))",
			"CREATE TABLE t_vc502_r10 (v varchar(502))",
			"CREATE DOMAIN dom_vc1_r10 AS varchar(1)",
			"CREATE TABLE t_dom_vc1_r10 (v dom_vc1_r10)",
		} {
			if code := simulationCatalogCode(t, c112, stmt); code != "0" {
				t.Fatalf("c112 toast setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c112, "ALTER TABLE t_vc1_r10 SET (toast.a = 1)"); code != "0" {
			t.Fatalf("ALTER TABLE varchar(1) SET (toast.a = 1) answered %s, want 0", code)
		}
		if code := simulationCatalogCode(t, c112, "ALTER TABLE t_vc501_r10 SET (toast.a = 1)"); code != "0" {
			t.Fatalf("ALTER TABLE varchar(501) SET (toast.a = 1) answered %s, want 0", code)
		}
		if code := simulationCatalogCode(t, c112, "ALTER TABLE t_vc502_r10 SET (toast.a = 1)"); code != CodeInvalidParameterValue {
			t.Fatalf("ALTER TABLE varchar(502) SET (toast.a = 1) answered %s, want %s", code, CodeInvalidParameterValue)
		}
		if code := simulationCatalogCode(t, c112, "ALTER TABLE t_dom_vc1_r10 SET (toast.a = 1)"); code != CodeInvalidParameterValue {
			t.Fatalf("ALTER TABLE domain(varchar(1)) SET (toast.a = 1) answered %s, want %s", code, CodeInvalidParameterValue)
		}
		if code := simulationCatalogCode(t, c112, "CREATE TABLE t_ct_vc1_r10 (v varchar(1)) WITH (toast.a = 1)"); code != CodeInvalidParameterValue {
			t.Fatalf("CREATE TABLE varchar(1) WITH (toast.a = 1) answered %s, want %s", code, CodeInvalidParameterValue)
		}

		// 2. AST-only ProcessUtility for REPLICA IDENTITY (no Exec / raw SQL).
		if code := simulationCatalogCode(t, c112, "CREATE TABLE t_ri_ast_r10 (id int NOT NULL); CREATE UNIQUE INDEX t_ri_ast_r10_uk ON t_ri_ast_r10 (id)"); code != "0" {
			t.Fatalf("c112 ri setup: %s", code)
		}
		for _, tcRI := range []struct {
			sql  string
			want byte
		}{
			{"ALTER TABLE t_ri_ast_r10 REPLICA IDENTITY FULL", 'f'},
			{"ALTER TABLE t_ri_ast_r10 REPLICA IDENTITY NOTHING", 'n'},
			{"ALTER TABLE t_ri_ast_r10 REPLICA IDENTITY USING INDEX t_ri_ast_r10_uk", 'i'},
			{"ALTER TABLE t_ri_ast_r10 REPLICA IDENTITY DEFAULT", 'd'},
		} {
			parsed, err := pgparser.Parse(tcRI.sql)
			if err != nil || parsed == nil || len(parsed.Items) != 1 {
				t.Fatalf("Parse(%q): %v", tcRI.sql, err)
			}
			stmt := parsed.Items[0]
			if raw, ok := stmt.(*nodes.RawStmt); ok {
				stmt = raw.Stmt
			}
			if err := c112.ProcessUtility(stmt); err != nil {
				t.Fatalf("ProcessUtility(%q): %v", tcRI.sql, err)
			}
			if got := c112.GetRelation("public", "t_ri_ast_r10").ReplicaIdentity; got != tcRI.want {
				t.Fatalf("ProcessUtility(%q): ReplicaIdentity = %q, want %q", tcRI.sql, got, tcRI.want)
			}
		}

		// 3. DROP COLLATION ... CASCADE on inherited, merged, partitioned, and partition-key columns.
		for _, stmt := range []string{
			"CREATE COLLATION c_inh_r10 (LOCALE = 'C')",
			"CREATE TABLE p_inh_r10 (id int, a text COLLATE c_inh_r10, b text COLLATE c_inh_r10)",
			"CREATE TABLE ch_inh_r10 () INHERITS (p_inh_r10)",
			"CREATE TABLE ch_merge_r10 (a text COLLATE c_inh_r10) INHERITS (p_inh_r10)",
			"CREATE TABLE gch_inh_r10 () INHERITS (ch_merge_r10)",
			"CREATE TABLE p_part_r10 (k int, a text COLLATE c_inh_r10) PARTITION BY LIST (k)",
			"CREATE TABLE ch_part_r10 PARTITION OF p_part_r10 FOR VALUES IN (1)",
			"DROP COLLATION c_inh_r10 CASCADE",
		} {
			if code := simulationCatalogCode(t, c112, stmt); code != "0" {
				t.Fatalf("c112 inh cascade %s: %s", stmt, code)
			}
		}
		for _, tbl := range []string{"p_inh_r10", "ch_inh_r10", "ch_merge_r10", "gch_inh_r10", "p_part_r10", "ch_part_r10"} {
			r := c112.GetRelation("public", tbl)
			if r == nil {
				t.Fatalf("expected %s to remain after DROP COLLATION CASCADE", tbl)
			}
			for _, col := range r.Columns {
				if col.Name == "a" || col.Name == "b" {
					t.Fatalf("expected column %s.%s to be dropped by DROP COLLATION CASCADE", tbl, col.Name)
				}
			}
		}
		for _, stmt := range []string{
			"CREATE COLLATION c_pkey_r10 (LOCALE = 'C')",
			"CREATE TABLE p_pkey_r10 (a text COLLATE c_pkey_r10) PARTITION BY LIST (a)",
			"CREATE TABLE ch_pkey_r10 PARTITION OF p_pkey_r10 FOR VALUES IN ('x')",
		} {
			if code := simulationCatalogCode(t, c112, stmt); code != "0" {
				t.Fatalf("c112 pkey setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c112, "DROP COLLATION c_pkey_r10 CASCADE"); code != CodeInvalidTableDefinition {
			t.Fatalf("DROP COLLATION CASCADE on partition-key column answered %s, want %s", code, CodeInvalidTableDefinition)
		}
		if c112.schemaByName["public"].Collations["c_pkey_r10"] == nil {
			t.Fatal("failed DROP COLLATION CASCADE deleted c_pkey_r10 despite partition-key error")
		}
		if len(c112.GetRelation("public", "ch_pkey_r10").Columns) != 1 {
			t.Fatal("failed DROP COLLATION CASCADE mutated child partition columns")
		}

		// 4. Rules diff and migration on tables and views (create, modify, rename, firing mode, drop, view rebuild).
		c112From := NewWithVersion(PG17)
		c112To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t_rule_r10 (id int, val varchar(10))",
			"CREATE TABLE t_rule_log_r10 (id int, val text)",
			"CREATE RULE r_keep_mode_r10 AS ON INSERT TO t_rule_r10 WHERE NEW.id > 0 DO ALSO INSERT INTO t_rule_log_r10 (id, val) VALUES (NEW.id, NEW.val)",
			"CREATE RULE r_mod_r10 AS ON DELETE TO t_rule_r10 DO NOTHING",
			"CREATE RULE r_drop_r10 AS ON UPDATE TO t_rule_r10 DO NOTHING",
			"CREATE VIEW v_rule_r10 AS SELECT id, val FROM t_rule_r10",
			"CREATE RULE r_v_ins_r10 AS ON INSERT TO v_rule_r10 DO INSTEAD INSERT INTO t_rule_r10 (id, val) VALUES (NEW.id, NEW.val)",
		} {
			if code := simulationCatalogCode(t, c112From, stmt); code != "0" {
				t.Fatalf("c112From %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE TABLE t_rule_r10 (id int, val varchar(50))",
			"CREATE TABLE t_rule_log_r10 (id int, val text)",
			"CREATE RULE r_keep_mode_r10 AS ON INSERT TO t_rule_r10 WHERE NEW.id > 0 DO ALSO INSERT INTO t_rule_log_r10 (id, val) VALUES (NEW.id, NEW.val)",
			"ALTER TABLE t_rule_r10 DISABLE RULE r_keep_mode_r10",
			"CREATE RULE r_mod_r10 AS ON DELETE TO t_rule_r10 WHERE OLD.id > 10 DO ALSO (DELETE FROM t_rule_log_r10 WHERE id = OLD.id; INSERT INTO t_rule_log_r10 (id, val) VALUES (OLD.id, 'del'))",
			"ALTER TABLE t_rule_r10 ENABLE ALWAYS RULE r_mod_r10",
			"CREATE RULE r_oldname_r10 AS ON UPDATE TO t_rule_r10 DO ALSO NOTIFY rule_ch_r10, 'upd'",
			"ALTER RULE r_oldname_r10 ON t_rule_r10 RENAME TO r_added_r10",
			"CREATE VIEW v_rule_r10 AS SELECT id, val FROM t_rule_r10",
			"CREATE RULE r_v_ins_r10 AS ON INSERT TO v_rule_r10 DO INSTEAD INSERT INTO t_rule_r10 (id, val) VALUES (NEW.id, NEW.val)",
			"CREATE RULE r_v_del_r10 AS ON DELETE TO v_rule_r10 DO INSTEAD DELETE FROM t_rule_r10 WHERE id = OLD.id",
		} {
			if code := simulationCatalogCode(t, c112To, stmt); code != "0" {
				t.Fatalf("c112To %s: %s", stmt, code)
			}
		}
		migEmpty112 := GenerateMigration(NewWithVersion(PG17), c112To, Diff(NewWithVersion(PG17), c112To))
		c112Empty := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c112Empty, migEmpty112.SQL()); code != "0" {
			t.Fatalf("applying empty->c112To failed with %s:\n%s", code, migEmpty112.SQL())
		}
		if rem := GenerateMigration(c112Empty, c112To, Diff(c112Empty, c112To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after empty->c112To, got:\n%s", rem.SQL())
		}
		mig112 := GenerateMigration(c112From, c112To, Diff(c112From, c112To))
		if !strings.Contains(mig112.SQL(), `DISABLE RULE "r_keep_mode_r10"`) || !strings.Contains(mig112.SQL(), `ENABLE ALWAYS RULE "r_mod_r10"`) {
			t.Fatalf("expected rule firing mode DDL in migration, got:\n%s", mig112.SQL())
		}
		if code := simulationCatalogCode(t, c112From, mig112.SQL()); code != "0" {
			t.Fatalf("applying c112From->c112To failed with %s:\n%s", code, mig112.SQL())
		}
		if rem := GenerateMigration(c112From, c112To, Diff(c112From, c112To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c112From->c112To, got:\n%s", rem.SQL())
		}

		// Review round 11 regressions:
		// 1. Rule actions refresh referenced table and column names after renames.
		// 2. Window function OVER clauses (inline frame specs and WINDOW clauses)
		//    are preserved when deparsing rule actions.
		// 3. Unpopulated materialized views (WITH NO DATA) emit WITH NO DATA in
		//    migration DDL and diff against populated materialized views.
		// 4. User collations record OwnerName and participate in DROP ROLE,
		//    RENAME ROLE, REASSIGN OWNED, DROP OWNED, and ALTER COLLATION OWNER/RENAME.
		c113To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE src_r11 (a int)",
			"CREATE TABLE dst_r11 (x int, rn bigint)",
			"CREATE RULE r_ren_r11 AS ON INSERT TO src_r11 WHERE NEW.a > 0 DO ALSO INSERT INTO dst_r11 (x, rn) SELECT NEW.a, row_number() OVER (PARTITION BY NEW.a ORDER BY NEW.a DESC ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW)",
			"CREATE RULE r_win_r11 AS ON DELETE TO src_r11 DO ALSO INSERT INTO dst_r11 (x, rn) SELECT OLD.a, count(*) OVER w FROM src_r11 WINDOW w AS (ORDER BY a)",
			"ALTER TABLE dst_r11 RENAME TO dst2_r11",
			"ALTER TABLE dst2_r11 RENAME COLUMN x TO x2",
			"ALTER TABLE src_r11 RENAME COLUMN a TO a2",
			"CREATE MATERIALIZED VIEW mv_nodata_r11 AS SELECT a2 FROM src_r11 WITH NO DATA",
		} {
			if code := simulationCatalogCode(t, c113To, stmt); code != "0" {
				t.Fatalf("c113To %s: %s", stmt, code)
			}
		}
		migEmpty113 := GenerateMigration(NewWithVersion(PG17), c113To, Diff(NewWithVersion(PG17), c113To))
		if !strings.Contains(migEmpty113.SQL(), "OVER (PARTITION BY") || !strings.Contains(migEmpty113.SQL(), "OVER w") {
			t.Fatalf("expected OVER clauses in rule migration DDL, got:\n%s", migEmpty113.SQL())
		}
		if !strings.Contains(migEmpty113.SQL(), `CREATE MATERIALIZED VIEW "public"."mv_nodata_r11" AS`) || !strings.Contains(migEmpty113.SQL(), "WITH NO DATA") {
			t.Fatalf("expected WITH NO DATA in unpopulated matview DDL, got:\n%s", migEmpty113.SQL())
		}
		c113Applied := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c113Applied, migEmpty113.SQL()); code != "0" {
			t.Fatalf("applying empty->c113To failed with %s:\n%s", code, migEmpty113.SQL())
		}
		if mv := c113Applied.GetRelation("public", "mv_nodata_r11"); mv == nil || mv.IsPopulated {
			t.Fatalf("expected migrated mv_nodata_r11 to remain unpopulated, got %+v", mv)
		}
		if rem := GenerateMigration(c113Applied, c113To, Diff(c113Applied, c113To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after empty->c113To, got:\n%s", rem.SQL())
		}

		// Collation role lifecycle checks.
		c113Role := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE alice_r11",
			"CREATE ROLE bob_r11",
			"SET ROLE alice_r11",
			"CREATE COLLATION c_owned_r11 (LOCALE = 'C')",
			"RESET ROLE",
			"CREATE TABLE t_uses_c_r11 (v text COLLATE c_owned_r11)",
		} {
			if code := simulationCatalogCode(t, c113Role, stmt); code != "0" {
				t.Fatalf("c113Role setup %s: %s", stmt, code)
			}
		}
		if code := simulationCatalogCode(t, c113Role, "DROP ROLE alice_r11"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE owning collation answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c113Role, "ALTER ROLE alice_r11 RENAME TO alice2_r11"); code != "0" {
			t.Fatalf("ALTER ROLE RENAME answered %s, want 0", code)
		}
		if code := simulationCatalogCode(t, c113Role, "DROP ROLE alice2_r11"); code != CodeDependentObjects {
			t.Fatalf("DROP ROLE after rename answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c113Role, "REASSIGN OWNED BY alice2_r11 TO bob_r11; DROP ROLE alice2_r11"); code != "0" {
			t.Fatalf("REASSIGN OWNED + DROP ROLE answered %s, want 0", code)
		}
		if code := simulationCatalogCode(t, c113Role, "DROP OWNED BY bob_r11"); code != CodeDependentObjects {
			t.Fatalf("DROP OWNED RESTRICT with external dependent column answered %s, want %s", code, CodeDependentObjects)
		}
		if code := simulationCatalogCode(t, c113Role, "DROP OWNED BY bob_r11 CASCADE"); code != "0" {
			t.Fatalf("DROP OWNED CASCADE answered %s, want 0", code)
		}
		if c113Role.schemaByName["public"].Collations["c_owned_r11"] != nil {
			t.Fatal("expected c_owned_r11 to be dropped by DROP OWNED BY bob_r11 CASCADE")
		}

		// Review round 12 regressions:
		// 1. CREATE RULE rejects unresolved relations, columns, OLD in ON INSERT,
		//    NEW in ON DELETE, and NOTIFY with WHERE.
		// 2. Rules record dependencies on referenced relations, columns, types,
		//    collations, and functions (blocking RESTRICT drops and cascading on CASCADE).
		// 3. DROP RULE validates target relation and rule existence (42P01 / 42704 /
		//    2BP01 on view _RETURN) and supports IF EXISTS.
		// 4. Materialized view population changes emit REFRESH MATERIALIZED VIEW
		//    [WITH NO DATA] without dropping indexes, while recreated matviews
		//    regenerate their retained standalone indexes.
		// 5. Explicit or recreated heap tables/matviews emit USING "heap" when
		//    custom table access methods or recreated tables are involved.
		c114Rule := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t_r12 (a int, b int)",
			"CREATE TABLE ref_r12 (x int, y int)",
			"CREATE VIEW v_r12 AS SELECT a FROM t_r12",
			"CREATE SEQUENCE seq_r12",
		} {
			if code := simulationCatalogCode(t, c114Rule, stmt); code != "0" {
				t.Fatalf("c114Rule setup %s: %s", stmt, code)
			}
		}
		for _, bad := range []struct {
			sql  string
			want string
		}{
			{"CREATE RULE r_no_tbl AS ON INSERT TO t_r12 DO ALSO INSERT INTO no_such_tbl VALUES (1)", CodeUndefinedTable},
			{"CREATE RULE r_no_col AS ON INSERT TO t_r12 WHERE NEW.no_col > 0 DO NOTHING", CodeUndefinedColumn},
			{"CREATE RULE r_old_ins AS ON INSERT TO t_r12 WHERE OLD.a > 0 DO NOTHING", CodeUndefinedTable},
			{"CREATE RULE r_new_del AS ON DELETE TO t_r12 WHERE NEW.a > 0 DO NOTHING", CodeUndefinedTable},
			{"CREATE RULE r_where_notify AS ON INSERT TO t_r12 WHERE NEW.a > 0 DO ALSO NOTIFY ch_r12", CodeInvalidObjectDefinition},
			{"DROP RULE no_such_rule ON t_r12", CodeUndefinedObject},
			{"DROP RULE no_such_rule ON no_such_tbl", CodeUndefinedTable},
			{"DROP RULE no_such_rule ON seq_r12", CodeUndefinedObject},
			{`DROP RULE "_RETURN" ON v_r12`, CodeDependentObjects},
		} {
			if got := simulationCatalogCode(t, c114Rule, bad.sql); got != bad.want {
				t.Fatalf("%s answered %s, want %s", bad.sql, got, bad.want)
			}
		}
		for _, okStmt := range []string{
			"DROP RULE IF EXISTS no_such_rule ON t_r12",
			"DROP RULE IF EXISTS no_such_rule ON no_such_tbl",
			"DROP RULE IF EXISTS no_such_rule ON seq_r12",
			"CREATE RULE r_dep_r12 AS ON INSERT TO t_r12 WHERE NEW.b > 0 DO ALSO INSERT INTO ref_r12 (x) VALUES (NEW.a)",
		} {
			if got := simulationCatalogCode(t, c114Rule, okStmt); got != "0" {
				t.Fatalf("%s answered %s, want 0", okStmt, got)
			}
		}
		if got := simulationCatalogCode(t, c114Rule, "DROP TABLE ref_r12"); got != CodeDependentObjects {
			t.Fatalf("DROP TABLE ref_r12 RESTRICT with dependent rule answered %s, want %s", got, CodeDependentObjects)
		}
		if got := simulationCatalogCode(t, c114Rule, "ALTER TABLE ref_r12 DROP COLUMN x"); got != CodeDependentObjects {
			t.Fatalf("ALTER TABLE ref_r12 DROP COLUMN x RESTRICT with dependent rule answered %s, want %s", got, CodeDependentObjects)
		}
		if got := simulationCatalogCode(t, c114Rule, "ALTER TABLE t_r12 DROP COLUMN b"); got != CodeDependentObjects {
			t.Fatalf("ALTER TABLE t_r12 DROP COLUMN b RESTRICT with dependent rule answered %s, want %s", got, CodeDependentObjects)
		}
		if got := simulationCatalogCode(t, c114Rule, "DROP TABLE ref_r12 CASCADE"); got != "0" {
			t.Fatalf("DROP TABLE ref_r12 CASCADE answered %s, want 0", got)
		}
		if rel := c114Rule.GetRelation("public", "t_r12"); rel == nil || len(rel.Rules) != 0 {
			t.Fatalf("expected r_dep_r12 to be dropped by DROP TABLE ref_r12 CASCADE, got %+v", rel)
		}

		// Matview population flip preserves indexes via REFRESH MATERIALIZED VIEW;
		// matview query change recreates retained indexes.
		c114MvFrom := NewWithVersion(PG17)
		c114MvTo := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE base_mv_r12 (id int, val text)",
			"CREATE MATERIALIZED VIEW mv_pop_r12 AS SELECT id FROM base_mv_r12 WITH NO DATA",
			"CREATE INDEX idx_mv_pop_r12 ON mv_pop_r12 (id)",
			"CREATE MATERIALIZED VIEW mv_q_r12 AS SELECT id FROM base_mv_r12",
			"CREATE INDEX idx_mv_q_r12 ON mv_q_r12 (id)",
		} {
			if code := simulationCatalogCode(t, c114MvFrom, stmt); code != "0" {
				t.Fatalf("c114MvFrom %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE TABLE base_mv_r12 (id int, val text)",
			"CREATE MATERIALIZED VIEW mv_pop_r12 AS SELECT id FROM base_mv_r12",
			"CREATE INDEX idx_mv_pop_r12 ON mv_pop_r12 (id)",
			"CREATE MATERIALIZED VIEW mv_q_r12 AS SELECT id FROM base_mv_r12 WHERE id > 0",
			"CREATE INDEX idx_mv_q_r12 ON mv_q_r12 (id)",
		} {
			if code := simulationCatalogCode(t, c114MvTo, stmt); code != "0" {
				t.Fatalf("c114MvTo %s: %s", stmt, code)
			}
		}
		mig114Mv := GenerateMigration(c114MvFrom, c114MvTo, Diff(c114MvFrom, c114MvTo))
		if !strings.Contains(mig114Mv.SQL(), "REFRESH MATERIALIZED VIEW \"public\".\"mv_pop_r12\" WITH DATA") {
			t.Fatalf("expected REFRESH MATERIALIZED VIEW on mv_pop_r12, got:\n%s", mig114Mv.SQL())
		}
		if !strings.Contains(mig114Mv.SQL(), "CREATE INDEX idx_mv_q_r12") {
			t.Fatalf("expected recreated index idx_mv_q_r12 on rebuilt mv_q_r12, got:\n%s", mig114Mv.SQL())
		}
		if code := simulationCatalogCode(t, c114MvFrom, mig114Mv.SQL()); code != "0" {
			t.Fatalf("applying mig114Mv failed with %s:\n%s", code, mig114Mv.SQL())
		}
		if c114MvFrom.GetSchema("public").Indexes["idx_mv_pop_r12"] == nil {
			t.Fatalf("expected preserved index idx_mv_pop_r12 on mv_pop_r12")
		}
		if rem := GenerateMigration(c114MvFrom, c114MvTo, Diff(c114MvFrom, c114MvTo)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after mig114Mv, got:\n%s", rem.SQL())
		}

		// Explicit USING heap emitted when non-heap table AM is active or table is recreated.
		RegisterExtensionSQL("test_tam_r12", "CREATE ACCESS METHOD tam_r12 TYPE TABLE HANDLER heap_tableam_handler;")
		defer delete(extensionScripts, "test_tam_r12")
		c114AmFrom := NewWithVersion(PG17)
		c114AmTo := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION test_tam_r12",
			"SET default_table_access_method = tam_r12",
			"CREATE TABLE p_r12 (a int)",
			"CREATE TABLE t_heap_r12 (a int) USING heap",
		} {
			if code := simulationCatalogCode(t, c114AmFrom, stmt); code != "0" {
				t.Fatalf("c114AmFrom %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE EXTENSION test_tam_r12",
			"SET default_table_access_method = tam_r12",
			"CREATE TABLE p_r12 (a int)",
			"CREATE TABLE t_heap_r12 (a int) INHERITS (p_r12) USING heap",
			"CREATE MATERIALIZED VIEW mv_heap_r12 USING heap AS SELECT a FROM p_r12",
		} {
			if code := simulationCatalogCode(t, c114AmTo, stmt); code != "0" {
				t.Fatalf("c114AmTo %s: %s", stmt, code)
			}
		}
		mig114Am := GenerateMigration(c114AmFrom, c114AmTo, Diff(c114AmFrom, c114AmTo))
		if !strings.Contains(mig114Am.SQL(), "USING heap") {
			t.Fatalf("expected USING heap in migration DDL under non-heap default AM, got:\n%s", mig114Am.SQL())
		}
		if code := simulationCatalogCode(t, c114AmFrom, mig114Am.SQL()); code != "0" {
			t.Fatalf("applying mig114Am failed with %s:\n%s", code, mig114Am.SQL())
		}
		if rem := GenerateMigration(c114AmFrom, c114AmTo, Diff(c114AmFrom, c114AmTo)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after mig114Am, got:\n%s", rem.SQL())
		}

		// Review round 13 regressions:
		// 1. XML expressions (XMLPARSE, XMLELEMENT, XMLFOREST, XMLCONCAT, XMLPI,
		//    XMLROOT, XMLSERIALIZE, IS DOCUMENT) in rule actions are preserved
		//    and diffed when deparsing rules.
		// 2. Index COLLATE references update when a user collation is renamed
		//    or moved to another schema.
		c115XmlFrom := NewWithVersion(PG17)
		c115XmlTo := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t_xml_r13 (id int, payload text)",
			"CREATE TABLE audit_xml_r13 (doc xml, txt text)",
			"CREATE RULE r_xml_r13 AS ON INSERT TO t_xml_r13 WHERE XMLPARSE(DOCUMENT NEW.payload) IS DOCUMENT DO ALSO INSERT INTO audit_xml_r13 (doc, txt) VALUES (XMLELEMENT(NAME item, XMLATTRIBUTES(NEW.id AS id), XMLPARSE(DOCUMENT '<a/>')), XMLSERIALIZE(DOCUMENT XMLPARSE(DOCUMENT '<a/>') AS text))",
		} {
			if code := simulationCatalogCode(t, c115XmlFrom, stmt); code != "0" {
				t.Fatalf("c115XmlFrom %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE TABLE t_xml_r13 (id int, payload text)",
			"CREATE TABLE audit_xml_r13 (doc xml, txt text)",
			"CREATE RULE r_xml_r13 AS ON INSERT TO t_xml_r13 WHERE XMLPARSE(DOCUMENT NEW.payload) IS DOCUMENT DO ALSO INSERT INTO audit_xml_r13 (doc, txt) VALUES (XMLELEMENT(NAME item, XMLATTRIBUTES(NEW.id AS id), XMLPARSE(DOCUMENT '<b/>')), XMLSERIALIZE(DOCUMENT XMLPARSE(DOCUMENT '<b/>') AS text))",
		} {
			if code := simulationCatalogCode(t, c115XmlTo, stmt); code != "0" {
				t.Fatalf("c115XmlTo %s: %s", stmt, code)
			}
		}
		migEmpty115Xml := GenerateMigration(NewWithVersion(PG17), c115XmlTo, Diff(NewWithVersion(PG17), c115XmlTo))
		if !strings.Contains(migEmpty115Xml.SQL(), "XMLPARSE(DOCUMENT '<b/>'::text STRIP WHITESPACE)") || !strings.Contains(migEmpty115Xml.SQL(), "XMLSERIALIZE(DOCUMENT") {
			t.Fatalf("expected XML expressions in rule migration DDL, got:\n%s", migEmpty115Xml.SQL())
		}
		c115XmlApplied := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c115XmlApplied, migEmpty115Xml.SQL()); code != "0" {
			t.Fatalf("applying empty->c115XmlTo failed with %s:\n%s", code, migEmpty115Xml.SQL())
		}
		if rem := GenerateMigration(c115XmlApplied, c115XmlTo, Diff(c115XmlApplied, c115XmlTo)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after empty->c115XmlTo, got:\n%s", rem.SQL())
		}
		mig115XmlDiff := GenerateMigration(c115XmlFrom, c115XmlTo, Diff(c115XmlFrom, c115XmlTo))
		if !strings.Contains(mig115XmlDiff.SQL(), "XMLPARSE(DOCUMENT '<b/>'::text STRIP WHITESPACE)") {
			t.Fatalf("expected XML diff in rule migration, got:\n%s", mig115XmlDiff.SQL())
		}

		c115IdxColl := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SCHEMA s_coll_r13",
			"CREATE COLLATION c_idx_r13 (LOCALE = 'C')",
			"CREATE TABLE t_idx_r13 (a text)",
			"CREATE INDEX idx_coll_r13 ON t_idx_r13 (a COLLATE c_idx_r13)",
			"ALTER COLLATION c_idx_r13 RENAME TO d_idx_r13",
			"ALTER COLLATION d_idx_r13 SET SCHEMA s_coll_r13",
		} {
			if code := simulationCatalogCode(t, c115IdxColl, stmt); code != "0" {
				t.Fatalf("c115IdxColl %s: %s", stmt, code)
			}
		}
		migEmpty115Idx := GenerateMigration(NewWithVersion(PG17), c115IdxColl, Diff(NewWithVersion(PG17), c115IdxColl))
		if !strings.Contains(migEmpty115Idx.SQL(), "COLLATE s_coll_r13.d_idx_r13") {
			t.Fatalf("expected updated index collation in migration DDL, got:\n%s", migEmpty115Idx.SQL())
		}
		c115IdxApplied := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c115IdxApplied, migEmpty115Idx.SQL()); code != "0" {
			t.Fatalf("applying empty->c115IdxColl failed with %s:\n%s", code, migEmpty115Idx.SQL())
		}
		if rem := GenerateMigration(c115IdxApplied, c115IdxColl, Diff(c115IdxApplied, c115IdxColl)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after empty->c115IdxColl, got:\n%s", rem.SQL())
		}

		// Review round 14 regressions:
		// 1. Table functions (RangeFunction, ROWS FROM, WITH ORDINALITY, aliases,
		//    and column definitions) in rule actions are rendered by deparseTableRef.
		// 2. Constraint-backed index attribute renames (ALTER INDEX ... RENAME COLUMN)
		//    are diffed and emitted in migrations.
		// 3. Views with duplicated base columns (SELECT a, a FROM t) exclude both
		//    occurrences from auto-updatability under WITH CHECK OPTION.
		// 4. Retained rules referencing a modified collation are dropped in PhasePre
		//    and recreated in PhaseMain around the collation replacement.
		// 5. DROP COLLATION refuses direct drops of extension-owned collations (2BP01).
		c116From := NewWithVersion(PG17)
		c116To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE COLLATION c_mod_r14 (LOCALE = 'C')",
			"CREATE TABLE t_r14 (id int CONSTRAINT t_r14_pkey PRIMARY KEY, v text)",
			"CREATE TABLE audit_r14 (n int, ord bigint, v text)",
			"CREATE RULE r_tf_r14 AS ON INSERT TO t_r14 WHERE (NEW.v COLLATE c_mod_r14) > 'a' DO ALSO INSERT INTO audit_r14 (n, ord, v) SELECT g.x, g.ord, NEW.v FROM generate_series(1, 2) WITH ORDINALITY AS g(x, ord)",
		} {
			if code := simulationCatalogCode(t, c116From, stmt); code != "0" {
				t.Fatalf("c116From %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE COLLATION c_mod_r14 (LOCALE = 'POSIX')",
			"CREATE TABLE t_r14 (id int CONSTRAINT t_r14_pkey PRIMARY KEY, v text)",
			"ALTER TABLE t_r14_pkey RENAME COLUMN id TO pk_id",
			"CREATE TABLE audit_r14 (n int, ord bigint, v text)",
			"CREATE RULE r_tf_r14 AS ON INSERT TO t_r14 WHERE (NEW.v COLLATE c_mod_r14) > 'a' DO ALSO INSERT INTO audit_r14 (n, ord, v) SELECT g.x, g.ord, NEW.v FROM generate_series(1, 2) WITH ORDINALITY AS g(x, ord)",
		} {
			if code := simulationCatalogCode(t, c116To, stmt); code != "0" {
				t.Fatalf("c116To %s: %s", stmt, code)
			}
		}
		migEmpty116 := GenerateMigration(NewWithVersion(PG17), c116To, Diff(NewWithVersion(PG17), c116To))
		if !strings.Contains(migEmpty116.SQL(), "generate_series(1, 2) WITH ORDINALITY g(x, ord)") {
			t.Fatalf("expected RangeFunction in rule migration DDL, got:\n%s", migEmpty116.SQL())
		}
		if !strings.Contains(migEmpty116.SQL(), "RENAME COLUMN id TO pk_id") {
			t.Fatalf("expected constraint-backed index column rename in empty->c116To DDL, got:\n%s", migEmpty116.SQL())
		}
		c116Applied := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c116Applied, migEmpty116.SQL()); code != "0" {
			t.Fatalf("applying empty->c116To failed with %s:\n%s", code, migEmpty116.SQL())
		}
		if rem := GenerateMigration(c116Applied, c116To, Diff(c116Applied, c116To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after empty->c116To, got:\n%s", rem.SQL())
		}
		mig116 := GenerateMigration(c116From, c116To, Diff(c116From, c116To))
		if !strings.Contains(mig116.SQL(), `DROP RULE "r_tf_r14"`) || !strings.Contains(mig116.SQL(), `CREATE RULE "r_tf_r14"`) {
			t.Fatalf("expected rule rebuild around collation modification, got:\n%s", mig116.SQL())
		}
		if !strings.Contains(mig116.SQL(), "RENAME COLUMN id TO pk_id") {
			t.Fatalf("expected constraint-backed index column rename in c116From->c116To, got:\n%s", mig116.SQL())
		}
		if code := simulationCatalogCode(t, c116From, mig116.SQL()); code != "0" {
			t.Fatalf("applying c116From->c116To failed with %s:\n%s", code, mig116.SQL())
		}
		if rem := GenerateMigration(c116From, c116To, Diff(c116From, c116To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c116From->c116To, got:\n%s", rem.SQL())
		}

		// Duplicate base column projections in a WITH CHECK OPTION view are accepted by PostgreSQL.
		if code := simulationCatalogCode(t, c116To, "CREATE VIEW v_dup_r14(x, y) AS SELECT id, id FROM t_r14 WITH CHECK OPTION"); code != "0" {
			t.Fatalf("CREATE VIEW with duplicate base column and WITH CHECK OPTION answered %s, want 0", code)
		}

		// Extension-owned collation cannot be dropped directly.
		RegisterExtensionSQL("test_coll_ext_r14", "CREATE COLLATION ext_coll_r14 (LOCALE = 'C');")
		defer delete(extensionScripts, "test_coll_ext_r14")
		c116Ext := NewWithVersion(PG17)
		if code := simulationCatalogCode(t, c116Ext, "CREATE EXTENSION test_coll_ext_r14"); code != "0" {
			t.Fatalf("CREATE EXTENSION test_coll_ext_r14: %s", code)
		}
		if code := simulationCatalogCode(t, c116Ext, "DROP COLLATION ext_coll_r14 CASCADE"); code != CodeDependentObjects {
			t.Fatalf("DROP COLLATION on extension member answered %s, want %s", code, CodeDependentObjects)
		}

		// Review round 15 regressions:
		// 1. PREPARE validates INSERT, UPDATE, DELETE, and MERGE statements before
		//    registering them in preparedStmts.
		// 2. Collation ownership changes (ALTER COLLATION ... OWNER TO) are diffed
		//    and emitted in migrations without dropping dependent objects.
		// 3. ON SELECT rules enforce PostgreSQL 17 view-rule restrictions (_RETURN
		//    name, view target, OR REPLACE, unconditional INSTEAD single SELECT).
		// 4. Recursive CTE SEARCH and CYCLE clauses are preserved when deparsing rules.
		// 5. Rule actions with RETURNING require an unconditional INSTEAD rule and
		//    matching target relation column count.
		// 6. Three-component whole-row star references (otherdb.public.t.*) reject
		//    cross-database catalog names (0A000).
		c117 := NewWithVersion(PG17)
		c117.databaseName = "app"
		for _, stmt := range []string{
			"CREATE TABLE t_r15 (id int, parent_id int, val text)",
			"CREATE TABLE dst_r15 (id int, val text)",
			"CREATE VIEW v_r15 AS SELECT id, val FROM t_r15",
		} {
			if code := simulationCatalogCode(t, c117, stmt); code != "0" {
				t.Fatalf("c117 setup %s: %s", stmt, code)
			}
		}
		for _, bad := range []struct {
			sql  string
			want string
		}{
			{"PREPARE p_bad_ins AS INSERT INTO no_such_tbl VALUES (1)", CodeUndefinedTable},
			{"PREPARE p_bad_upd AS UPDATE t_r15 SET no_such_col = 1", CodeUndefinedColumn},
			{"PREPARE p_bad_del AS DELETE FROM t_r15 WHERE no_such_col = $1", CodeUndefinedColumn},
			{"PREPARE p_bad_mrg AS MERGE INTO no_such_tbl USING t_r15 ON true WHEN MATCHED THEN DELETE", CodeUndefinedTable},
			{"CREATE RULE r_sel_tbl AS ON SELECT TO t_r15 DO INSTEAD SELECT * FROM t_r15", CodeWrongObjectType},
			{"CREATE RULE r_sel_v AS ON SELECT TO v_r15 DO INSTEAD SELECT id, val FROM t_r15", CodeObjectNotInPrerequisiteState},
			{"CREATE OR REPLACE RULE r_sel_v AS ON SELECT TO v_r15 DO INSTEAD SELECT id, val FROM t_r15", CodeInvalidObjectDefinition},
			{`CREATE OR REPLACE RULE "_RETURN" AS ON SELECT TO v_r15 WHERE true DO INSTEAD SELECT id, val FROM t_r15`, CodeFeatureNotSupported},
			{`CREATE OR REPLACE RULE "_RETURN" AS ON SELECT TO v_r15 DO ALSO SELECT id, val FROM t_r15`, CodeFeatureNotSupported},
			{`CREATE OR REPLACE RULE "_RETURN" AS ON SELECT TO v_r15 DO INSTEAD SELECT id FROM t_r15`, CodeInvalidObjectDefinition},
			{"CREATE RULE r_ret_also AS ON INSERT TO t_r15 DO ALSO INSERT INTO dst_r15 (id, val) VALUES (NEW.id, NEW.val) RETURNING *", CodeFeatureNotSupported},
			{"CREATE RULE r_ret_where AS ON INSERT TO t_r15 WHERE NEW.id > 0 DO INSTEAD INSERT INTO dst_r15 (id, val) VALUES (NEW.id, NEW.val) RETURNING *", CodeFeatureNotSupported},
			{"CREATE RULE r_ret_cols AS ON INSERT TO t_r15 DO INSTEAD INSERT INTO dst_r15 (id, val) VALUES (NEW.id, NEW.val) RETURNING id, val", CodeInvalidObjectDefinition},
			{"CREATE VIEW v_cross_db_r15 AS SELECT row(otherdb.public.t_r15.*) FROM t_r15", CodeFeatureNotSupported},
			{"CREATE VIEW v_cross_db_star_r15 AS SELECT otherdb.public.t_r15.* FROM t_r15", CodeFeatureNotSupported},
		} {
			if got := simulationCatalogCode(t, c117, bad.sql); got != bad.want {
				t.Fatalf("%s answered %s, want %s", bad.sql, got, bad.want)
			}
		}
		// Failed PREPARE must not occupy the prepared statement name.
		if got := simulationCatalogCode(t, c117, "PREPARE p_bad_ins AS INSERT INTO dst_r15 (id, val) VALUES ($1, $2)"); got != "0" {
			t.Fatalf("valid PREPARE after failed PREPARE answered %s, want 0", got)
		}

		// Recursive CTE SEARCH and CYCLE in rule action + collation owner diff.
		c117From := NewWithVersion(PG17)
		c117To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE ROLE owner_r15",
			"CREATE COLLATION c_own_r15 (LOCALE = 'C')",
			"CREATE TABLE tree_r15 (id int, parent_id int)",
			"CREATE TABLE log_r15 (id int, is_cycle boolean)",
		} {
			if code := simulationCatalogCode(t, c117From, stmt); code != "0" {
				t.Fatalf("c117From %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE ROLE owner_r15",
			"CREATE COLLATION c_own_r15 (LOCALE = 'C')",
			"ALTER COLLATION c_own_r15 OWNER TO owner_r15",
			"CREATE TABLE tree_r15 (id int, parent_id int)",
			"CREATE TABLE log_r15 (id int, is_cycle boolean)",
			// NEW is read outside the WITH, which may not refer to it
			// (transformRuleStmt).
			"CREATE RULE r_cte_r15 AS ON INSERT TO tree_r15 DO ALSO WITH RECURSIVE w(id, parent_id) AS (SELECT t.id, t.parent_id FROM tree_r15 t UNION ALL SELECT t.id, t.parent_id FROM tree_r15 t JOIN w ON t.parent_id = w.id) SEARCH DEPTH FIRST BY id SET seq_col CYCLE id SET is_cycle USING path_col INSERT INTO log_r15 (id, is_cycle) SELECT id, is_cycle FROM w WHERE id = NEW.id ORDER BY seq_col",
		} {
			if code := simulationCatalogCode(t, c117To, stmt); code != "0" {
				t.Fatalf("c117To %s: %s", stmt, code)
			}
		}
		mig117 := GenerateMigration(c117From, c117To, Diff(c117From, c117To))
		if !strings.Contains(mig117.SQL(), "ALTER COLLATION \"public\".\"c_own_r15\" OWNER TO owner_r15") {
			t.Fatalf("expected ALTER COLLATION OWNER TO in migration DDL, got:\n%s", mig117.SQL())
		}
		if !strings.Contains(mig117.SQL(), "SEARCH DEPTH FIRST BY id SET seq_col") || !strings.Contains(mig117.SQL(), "CYCLE id SET is_cycle") {
			t.Fatalf("expected SEARCH and CYCLE clauses in rule migration DDL, got:\n%s", mig117.SQL())
		}
		if code := simulationCatalogCode(t, c117From, mig117.SQL()); code != "0" {
			t.Fatalf("applying c117From->c117To failed with %s:\n%s", code, mig117.SQL())
		}
		if rem := GenerateMigration(c117From, c117To, Diff(c117From, c117To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c117From->c117To, got:\n%s", rem.SQL())
		}

		// Round 16 regressions:
		// 1. Aliased joins in rule FROM clauses are bound in scope and deparsed with
		//    parentheses and alias.
		// 2. GroupingSet (ROLLUP, CUBE, GROUPING SETS) is bound and deparsed in rule queries.
		// 3. FETCH FIRST ... ROWS WITH TIES is preserved when deparsing rules.
		// 4. LockingClause (FOR UPDATE, FOR SHARE, OF ..., NOWAIT, SKIP LOCKED) is
		//    bound and deparsed in rule queries.
		// 5. Columns exposed by virtual range sources (subqueries, CTEs, table
		//    functions, XMLTABLE, JSON_TABLE, sequences, aliased joins) are validated.
		// 6. SQLValueFunction precision (CURRENT_TIMESTAMP(3), LOCALTIME(2), etc.)
		//    is preserved when deparsing rules.
		// 7. RangeTableFunc (XMLTABLE) and JsonTable (JSON_TABLE) sources are bound
		//    and deparsed in rule queries.
		// 8. Domains depending on rebuilt range types are dropped in PhasePre before
		//    the range and recreated in PhaseMain after the range.
		c118 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t1_r16 (a int, b text)",
			"CREATE TABLE t2_r16 (a int, c text)",
			"CREATE TABLE dst_r16 (a int, b text)",
		} {
			if code := simulationCatalogCode(t, c118, stmt); code != "0" {
				t.Fatalf("c118 setup %s: %s", stmt, code)
			}
		}
		for _, bad := range []struct {
			sql  string
			want string
		}{
			{"CREATE RULE r_bad_subq AS ON INSERT TO t1_r16 DO ALSO INSERT INTO dst_r16 (a) SELECT s.missing FROM (SELECT 1 AS present) AS s", CodeUndefinedColumn},
			{"CREATE RULE r_bad_subq_unqual AS ON INSERT TO t1_r16 DO ALSO INSERT INTO dst_r16 (a) SELECT missing FROM (SELECT 1 AS present) AS s", CodeUndefinedColumn},
			{"CREATE RULE r_bad_cte AS ON INSERT TO t1_r16 DO ALSO WITH w AS (SELECT 1 AS present) INSERT INTO dst_r16 (a) SELECT w.missing FROM w", CodeUndefinedColumn},
			{"CREATE RULE r_bad_join_alias AS ON INSERT TO t1_r16 DO ALSO INSERT INTO dst_r16 (a) SELECT j.missing FROM (t1_r16 JOIN t2_r16 USING (a)) AS j", CodeUndefinedColumn},
			{"CREATE RULE r_bad_xmltable AS ON INSERT TO t1_r16 DO ALSO INSERT INTO dst_r16 (a) SELECT xt.missing FROM XMLTABLE('/rows/row' PASSING '<rows/>'::xml COLUMNS id int PATH 'id') AS xt", CodeUndefinedColumn},
			{"CREATE RULE r_bad_jsontable AS ON INSERT TO t1_r16 DO ALSO INSERT INTO dst_r16 (a) SELECT jt.missing FROM JSON_TABLE('[]'::jsonb, '$[*]' COLUMNS (id int PATH '$.id')) AS jt", CodeUndefinedColumn},
			{"CREATE RULE r_bad_grouping AS ON INSERT TO t1_r16 DO ALSO INSERT INTO dst_r16 (a) SELECT a FROM t1_r16 GROUP BY ROLLUP (no_such_col)", CodeUndefinedColumn},
			{"CREATE RULE r_bad_lock_rel AS ON INSERT TO t1_r16 DO ALSO INSERT INTO dst_r16 (a) SELECT a FROM t1_r16 FOR UPDATE OF no_such_rel", CodeUndefinedTable},
		} {
			if got := simulationCatalogCode(t, c118, bad.sql); got != bad.want {
				t.Fatalf("%s answered %s, want %s", bad.sql, got, bad.want)
			}
		}

		c118From := NewWithVersion(PG17)
		c118To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE COLLATION coll_r16 (LOCALE = 'C')",
			"CREATE TYPE rng_r16 AS RANGE (SUBTYPE = text, COLLATION = coll_r16)",
			"CREATE DOMAIN dom_rng_r16 AS rng_r16",
			"CREATE TABLE t1_r16 (a int, b text)",
			"CREATE TABLE t2_r16 (a int, c text)",
			"CREATE TABLE dst_r16 (a int, b text)",
		} {
			if code := simulationCatalogCode(t, c118From, stmt); code != "0" {
				t.Fatalf("c118From %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE COLLATION coll_r16 (LOCALE = 'POSIX')",
			"CREATE TYPE rng_r16 AS RANGE (SUBTYPE = text, COLLATION = coll_r16)",
			"CREATE DOMAIN dom_rng_r16 AS rng_r16",
			"CREATE TABLE t1_r16 (a int, b text)",
			"CREATE TABLE t2_r16 (a int, c text)",
			"CREATE TABLE dst_r16 (a int, b text)",
			"CREATE RULE r_join_r16 AS ON INSERT TO t1_r16 DO ALSO INSERT INTO dst_r16 (a, b) SELECT j.a, CURRENT_TIMESTAMP(3)::text FROM (t1_r16 JOIN t2_r16 USING (a)) AS j ORDER BY j.a FETCH FIRST 1 ROWS WITH TIES FOR UPDATE OF t1_r16 NOWAIT",
			"CREATE RULE r_grp_r16 AS ON UPDATE TO t1_r16 DO ALSO INSERT INTO dst_r16 (a, b) SELECT a, LOCALTIME(2)::text FROM t1_r16 GROUP BY ROLLUP (a, b)",
			"CREATE RULE r_xml_json_r16 AS ON DELETE TO t1_r16 DO ALSO INSERT INTO dst_r16 (a, b) SELECT xt.id, jt.name FROM XMLTABLE('/rows/row' PASSING '<rows/>'::xml COLUMNS id int PATH 'id') AS xt, JSON_TABLE('[]'::jsonb, '$[*]' COLUMNS (name text PATH '$.name')) AS jt",
		} {
			if code := simulationCatalogCode(t, c118To, stmt); code != "0" {
				t.Fatalf("c118To %s: %s", stmt, code)
			}
		}
		mig118 := GenerateMigration(c118From, c118To, Diff(c118From, c118To))
		sql118 := mig118.SQL()
		for _, wantSubstr := range []string{
			"DROP DOMAIN \"public\".\"dom_rng_r16\"",
			"CREATE DOMAIN \"public\".\"dom_rng_r16\" AS rng_r16",
			"(t1_r16 JOIN t2_r16 USING (a)) j",
			"CURRENT_TIMESTAMP(3)",
			"FETCH FIRST (1) ROWS WITH TIES",
			"FOR UPDATE OF t1_r16 NOWAIT",
			"LOCALTIME(2)",
			"GROUP BY ROLLUP(t1_r16.a, t1_r16.b)",
			"XMLTABLE(('/rows/row'::text) PASSING ('<rows/>'::xml) COLUMNS id integer PATH ('id'::text)) xt",
			"JSON_TABLE('[]'::jsonb, '$[*]' AS json_table_path_0 COLUMNS (name text PATH '$.name')) jt",
		} {
			if !strings.Contains(sql118, wantSubstr) {
				t.Fatalf("expected %q in migration DDL, got:\n%s", wantSubstr, sql118)
			}
		}
		if code := simulationCatalogCode(t, c118From, sql118); code != "0" {
			t.Fatalf("applying c118From->c118To failed with %s:\n%s", code, sql118)
		}
		if rem := GenerateMigration(c118From, c118To, Diff(c118From, c118To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c118From->c118To, got:\n%s", rem.SQL())
		}

		// Round 17 regressions:
		// 1. ON CONFLICT ON CONSTRAINT binds the constraint by OID and tracks renames.
		// 2. ON CONFLICT (col COLLATE ... opclass ...) preserves arbiter modifiers.
		// 3. PREPARE rejects unresolved parameter types with 42P18.
		// 4. NATURAL JOIN keys in stored rules are frozen at rule creation time.
		// 5. USING and NATURAL join columns record column dependencies on both inputs.
		// 6. Functional casts typename(expr) bind to the type OID and track renames/schema moves.
		// 7. ORDER BY ... USING op binds the operator and records dependencies.
		c119 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t1_r17 (id int, s text, CONSTRAINT uq_r17 UNIQUE (s))",
			"CREATE TABLE t2_r17 (id int, s text)",
			"CREATE TABLE dst_r17 (id int, s text)",
			"CREATE DOMAIN dom_r17 AS text",
			"CREATE FUNCTION cmp_lt_r17(int, int) RETURNS boolean LANGUAGE sql AS 'SELECT $1 < $2'",
			"CREATE OPERATOR <<< (LEFTARG = int, RIGHTARG = int, FUNCTION = cmp_lt_r17)",
			"CREATE RULE r_using_dep_r17 AS ON INSERT TO t1_r17 DO ALSO INSERT INTO dst_r17 (id, s) SELECT 1, 'x' FROM t1_r17 JOIN t2_r17 USING (id) ORDER BY t1_r17.id USING <<<",
		} {
			if code := simulationCatalogCode(t, c119, stmt); code != "0" {
				t.Fatalf("c119 setup %s: %s", stmt, code)
			}
		}
		for _, bad := range []struct {
			sql  string
			want string
		}{
			{"PREPARE q_untyped_r17 AS SELECT ($1 IS NULL)", CodeIndeterminateDatatype},
			{"PREPARE q_untyped_where_r17 AS SELECT 1 WHERE $1 IS NULL", CodeIndeterminateDatatype},
			{"PREPARE q_untyped_gap_r17 AS SELECT $2", CodeIndeterminateDatatype},
			{"PREPARE q_untyped_del_r17 AS DELETE FROM t1_r17 WHERE $1 IS NULL", CodeIndeterminateDatatype},
			{"ALTER TABLE t2_r17 DROP COLUMN id RESTRICT", CodeDependentObjects},
			{"DROP OPERATOR <<< (int, int) RESTRICT", CodeDependentObjects},
			{"CREATE RULE r_bad_sort_op_r17 AS ON INSERT TO t1_r17 DO ALSO INSERT INTO dst_r17 (id, s) SELECT id, s FROM t1_r17 ORDER BY id USING >>>", CodeUndefinedFunction},
			{"CREATE RULE r_bad_con_r17 AS ON INSERT TO t1_r17 DO ALSO INSERT INTO t1_r17 (id, s) VALUES (NEW.id, NEW.s) ON CONFLICT ON CONSTRAINT no_such_con DO NOTHING", CodeUndefinedObject},
		} {
			if got := simulationCatalogCode(t, c119, bad.sql); got != bad.want {
				t.Fatalf("%s answered %s, want %s", bad.sql, got, bad.want)
			}
		}

		c119From := NewWithVersion(PG17)
		c119To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE DOMAIN dom_r17_old AS text",
			"CREATE TABLE t1_r17 (id int, s text, CONSTRAINT uq_r17_old UNIQUE (s))",
			"CREATE TABLE t2_r17 (id int)",
			"CREATE TABLE dst_r17 (id int, s text)",
			`CREATE RULE r_r17 AS ON INSERT TO t1_r17 DO ALSO INSERT INTO t1_r17 (id, s) SELECT id, dom_r17_old('v') FROM t1_r17 NATURAL JOIN t2_r17 ON CONFLICT ON CONSTRAINT uq_r17_old DO NOTHING`,
			`CREATE RULE r_arb_r17 AS ON UPDATE TO t1_r17 DO ALSO INSERT INTO t1_r17 (id, s) VALUES (NEW.id, NEW.s) ON CONFLICT (s COLLATE "C" text_pattern_ops) DO NOTHING`,
			"ALTER DOMAIN dom_r17_old RENAME TO dom_r17_new",
			"ALTER TABLE t1_r17 RENAME CONSTRAINT uq_r17_old TO uq_r17_new",
			"ALTER TABLE t1_r17 ADD COLUMN extra int",
			"ALTER TABLE t2_r17 ADD COLUMN extra int",
		} {
			if code := simulationCatalogCode(t, c119To, stmt); code != "0" {
				t.Fatalf("c119To %s: %s", stmt, code)
			}
		}
		mig119 := GenerateMigration(c119From, c119To, Diff(c119From, c119To))
		sql119 := mig119.SQL()
		for _, wantSubstr := range []string{
			"'v'::text::dom_r17_new",
			"FROM t1_r17 t1_r17_1 JOIN t2_r17 USING (id)",
			"ON CONFLICT ON CONSTRAINT uq_r17_new DO NOTHING",
			`ON CONFLICT(s COLLATE "C" text_pattern_ops) DO NOTHING`,
		} {
			if !strings.Contains(sql119, wantSubstr) {
				t.Fatalf("expected %q in migration DDL, got:\n%s", wantSubstr, sql119)
			}
		}
		if strings.Contains(sql119, "NATURAL") {
			t.Fatalf("expected frozen USING instead of NATURAL in migration DDL, got:\n%s", sql119)
		}
		if code := simulationCatalogCode(t, c119From, sql119); code != "0" {
			t.Fatalf("applying c119From->c119To failed with %s:\n%s", code, sql119)
		}
		if rem := GenerateMigration(c119From, c119To, Diff(c119From, c119To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c119From->c119To, got:\n%s", rem.SQL())
		}

		// Round 18 regressions:
		// 1. Function calls in rules require a matching overload arity.
		// 2. regclass literals in function calls (e.g. nextval('s')) record sequence/relation
		//    dependencies and track renames when deparsed.
		// 3. WHERE CURRENT OF cursor_name is deparsed in rule actions.
		// 4. Implicit subquery output column names in rules are preserved with AS when
		//    the underlying table column is renamed.
		// 5. JOIN ... USING (...) AS join_using_alias is bound in scope and deparsed.
		// 6. Cross-database RangeVar catalog names in rules are rejected with 0A000.
		c120 := NewWithVersion(PG17)
		c120.databaseName = "app"
		for _, stmt := range []string{
			"CREATE SEQUENCE seq_r18",
			"CREATE TABLE t1_r18 (id int, val text)",
			"CREATE TABLE t2_r18 (id int, val text)",
			"CREATE TABLE dst_r18 (id bigint, val text)",
			"CREATE FUNCTION fn_two_args_r18(int, int) RETURNS int LANGUAGE sql AS 'SELECT $1 + $2'",
			"CREATE RULE r_seq_r18 AS ON INSERT TO t1_r18 DO ALSO INSERT INTO dst_r18 (id, val) VALUES (nextval('seq_r18'), NEW.val)",
		} {
			if code := simulationCatalogCode(t, c120, stmt); code != "0" {
				t.Fatalf("c120 setup %s: %s", stmt, code)
			}
		}
		for _, bad := range []struct {
			sql  string
			want string
		}{
			{"CREATE RULE r_bad_arity_r18 AS ON INSERT TO t1_r18 DO ALSO INSERT INTO dst_r18 (id, val) SELECT fn_two_args_r18(1), 'x'", CodeUndefinedFunction},
			{"DROP SEQUENCE seq_r18 RESTRICT", CodeDependentObjects},
			{"CREATE RULE r_bad_seq_r18 AS ON INSERT TO t1_r18 DO ALSO INSERT INTO dst_r18 (id, val) VALUES (nextval('no_such_seq_r18'), NEW.val)", CodeUndefinedTable},
			{"CREATE RULE r_bad_db_src_r18 AS ON INSERT TO t1_r18 DO ALSO INSERT INTO dst_r18 (id, val) SELECT id, val FROM otherdb.public.t1_r18", CodeFeatureNotSupported},
			{"CREATE RULE r_bad_db_dst_r18 AS ON INSERT TO t1_r18 DO ALSO INSERT INTO otherdb.public.dst_r18 (id, val) VALUES (1, 'x')", CodeFeatureNotSupported},
			{"CREATE RULE r_bad_ju_col_r18 AS ON INSERT TO t1_r18 DO ALSO INSERT INTO dst_r18 (id, val) SELECT ju.val, 'x' FROM t1_r18 JOIN t2_r18 USING (id) AS ju", CodeUndefinedColumn},
		} {
			if got := simulationCatalogCode(t, c120, bad.sql); got != bad.want {
				t.Fatalf("%s answered %s, want %s", bad.sql, got, bad.want)
			}
		}

		c120From := NewWithVersion(PG17)
		c120To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SEQUENCE seq_r18_old",
			"CREATE TABLE t1_r18 (id int, a int, val text)",
			"CREATE TABLE t2_r18 (id int, val text)",
			"CREATE TABLE dst_r18 (id bigint, val text)",
			"CREATE RULE r_all_r18 AS ON INSERT TO t1_r18 DO ALSO INSERT INTO dst_r18 (id, val) SELECT s.a + ju.id + nextval('seq_r18_old'), 'ok' FROM (SELECT t1_r18.a FROM t1_r18) AS s, (t1_r18 t1x JOIN t2_r18 USING (id) AS ju)",
			"CREATE RULE r_cur_r18 AS ON DELETE TO t1_r18 DO ALSO DELETE FROM t2_r18 WHERE CURRENT OF cur_r18",
			"ALTER SEQUENCE seq_r18_old RENAME TO seq_r18_new",
			"ALTER TABLE t1_r18 RENAME COLUMN a TO b",
		} {
			if code := simulationCatalogCode(t, c120To, stmt); code != "0" {
				t.Fatalf("c120To %s: %s", stmt, code)
			}
		}
		mig120 := GenerateMigration(c120From, c120To, Diff(c120From, c120To))
		sql120 := mig120.SQL()
		for _, wantSubstr := range []string{
			"nextval('seq_r18_new'::regclass)",
			"SELECT t1_r18.b AS a FROM t1_r18",
			"USING (id) AS ju",
			"WHERE CURRENT OF cur_r18",
		} {
			if !strings.Contains(sql120, wantSubstr) {
				t.Fatalf("expected %q in migration DDL, got:\n%s", wantSubstr, sql120)
			}
		}
		if code := simulationCatalogCode(t, c120From, sql120); code != "0" {
			t.Fatalf("applying c120From->c120To failed with %s:\n%s", code, sql120)
		}
		if rem := GenerateMigration(c120From, c120To, Diff(c120From, c120To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c120From->c120To, got:\n%s", rem.SQL())
		}

		// Round 19 regressions:
		// 1. Reject INSERT (and MERGE ... INSERT) rows or SELECT lists shorter than their target list (42601).
		// 2. Resolve bare range names (SELECT src FROM src, bare OLD/NEW) as whole-row references.
		// 3. Resolve function overloads in rules by argument types and record dependency only on the winning overload.
		// 4. Resolve operator overloads in rules by operand types and record dependency only on the winning overload.
		// 5. Freeze expanded * and qual.* target-list entries in stored rule actions at rule creation time.
		// 6. Require boolean rule qualifications (WHERE, HAVING, JOIN ON, WHEN) (42804).
		// 7. Validate set-operation (UNION/INTERSECT/EXCEPT) column counts (42601) and type compatibility (42804).
		// 8. Drop temporary tables, views, and sequences on DISCARD TEMP and DISCARD ALL.
		c121 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t_r19 (id int, val text)",
			"CREATE TABLE dst_r19 (id int, val text)",
			"CREATE TABLE row_dst_r19 (r t_r19)",
			"CREATE FUNCTION fn_ov_r19(int) RETURNS int LANGUAGE sql AS 'SELECT $1'",
			"CREATE FUNCTION fn_ov_r19(text) RETURNS text LANGUAGE sql AS 'SELECT $1'",
			"CREATE FUNCTION op_int_r19(int, int) RETURNS boolean LANGUAGE sql AS 'SELECT $1 < $2'",
			"CREATE FUNCTION op_txt_r19(text, text) RETURNS boolean LANGUAGE sql AS 'SELECT $1 < $2'",
			"CREATE OPERATOR <<< (LEFTARG = int, RIGHTARG = int, FUNCTION = op_int_r19)",
			"CREATE OPERATOR <<< (LEFTARG = text, RIGHTARG = text, FUNCTION = op_txt_r19)",
			"CREATE RULE r_ov_r19 AS ON INSERT TO t_r19 WHERE NEW.id <<< 10 DO ALSO INSERT INTO dst_r19 (id, val) VALUES (fn_ov_r19(NEW.id), NEW.val)",
			"CREATE RULE r_wholerow_r19 AS ON INSERT TO t_r19 DO ALSO INSERT INTO row_dst_r19 (r) SELECT t_r19 FROM t_r19",
			// Unreferenced overloads fn_ov_r19(text) and <<< (text, text) can be dropped under RESTRICT.
			"DROP FUNCTION fn_ov_r19(text) RESTRICT",
			"DROP OPERATOR <<< (text, text) RESTRICT",
			// DISCARD TEMP drops temporary tables, views, and sequences.
			"CREATE TEMP TABLE tmp_t_r19 (id serial, v text)",
			"CREATE TEMP VIEW tmp_v_r19 AS SELECT id, v FROM tmp_t_r19",
			"CREATE TEMP SEQUENCE tmp_s_r19",
			"DISCARD TEMP",
			"CREATE TABLE tmp_t_r19 (id int)",
			"CREATE VIEW tmp_v_r19 AS SELECT id FROM tmp_t_r19",
			"CREATE SEQUENCE tmp_s_r19",
		} {
			if code := simulationCatalogCode(t, c121, stmt); code != "0" {
				t.Fatalf("c121 setup %s: %s", stmt, code)
			}
		}
		for _, bad := range []struct {
			sql  string
			want string
		}{
			{"DROP FUNCTION fn_ov_r19(int) RESTRICT", CodeDependentObjects},
			{"DROP OPERATOR <<< (int, int) RESTRICT", CodeDependentObjects},
			{"CREATE RULE r_bad_fn_type_r19 AS ON INSERT TO t_r19 DO ALSO INSERT INTO dst_r19 (id, val) VALUES (fn_ov_r19(NEW.val), NEW.val)", CodeUndefinedFunction},
			{"CREATE RULE r_short_vals_r19 AS ON INSERT TO t_r19 DO ALSO INSERT INTO dst_r19 (id, val) VALUES (1)", CodeSyntaxError},
			{"CREATE RULE r_short_sel_r19 AS ON INSERT TO t_r19 DO ALSO INSERT INTO dst_r19 (id, val) SELECT id FROM t_r19", CodeSyntaxError},
			{"CREATE RULE r_bad_where_r19 AS ON INSERT TO t_r19 WHERE NEW.id DO ALSO NOTHING", CodeDatatypeMismatch},
			{"CREATE RULE r_bad_act_where_r19 AS ON INSERT TO t_r19 DO ALSO DELETE FROM dst_r19 WHERE 1", CodeDatatypeMismatch},
			{"CREATE RULE r_bad_union_cnt_r19 AS ON INSERT TO t_r19 DO ALSO INSERT INTO dst_r19 (id, val) SELECT id, val FROM t_r19 UNION SELECT id FROM t_r19", CodeSyntaxError},
			{"CREATE RULE r_bad_union_typ_r19 AS ON INSERT TO t_r19 DO ALSO INSERT INTO dst_r19 (id, val) SELECT id, val FROM t_r19 UNION SELECT val, val FROM t_r19", CodeDatatypeMismatch},
		} {
			if got := simulationCatalogCode(t, c121, bad.sql); got != bad.want {
				t.Fatalf("%s answered %s, want %s", bad.sql, got, bad.want)
			}
		}

		c121From := NewWithVersion(PG17)
		c121To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE src_r19 (id int, val text)",
			"CREATE TABLE dst_r19 (id int, val text)",
			"CREATE TABLE row_dst_r19 (r text)",
			"CREATE RULE r_star_r19 AS ON INSERT TO src_r19 DO ALSO INSERT INTO dst_r19 (id, val) SELECT * FROM src_r19",
			"CREATE RULE r_row_r19 AS ON INSERT TO src_r19 DO ALSO INSERT INTO row_dst_r19 (r) SELECT (src_r19)::text FROM src_r19",
			"ALTER TABLE src_r19 ADD COLUMN extra int",
			"ALTER TABLE src_r19 RENAME COLUMN id TO id_new",
			"ALTER TABLE src_r19 RENAME TO src_r19_new",
		} {
			if code := simulationCatalogCode(t, c121To, stmt); code != "0" {
				t.Fatalf("c121To %s: %s", stmt, code)
			}
		}
		mig121 := GenerateMigration(c121From, c121To, Diff(c121From, c121To))
		sql121 := mig121.SQL()
		for _, wantSubstr := range []string{
			"SELECT src_r19_new.id_new AS id, src_r19_new.val FROM src_r19_new",
			"SELECT src_r19_new.*::text AS src_r19 FROM src_r19_new",
		} {
			if !strings.Contains(sql121, wantSubstr) {
				t.Fatalf("expected %q in migration DDL, got:\n%s", wantSubstr, sql121)
			}
		}
		if code := simulationCatalogCode(t, c121From, sql121); code != "0" {
			t.Fatalf("applying c121From->c121To failed with %s:\n%s", code, sql121)
		}
		if rem := GenerateMigration(c121From, c121To, Diff(c121From, c121To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c121From->c121To, got:\n%s", rem.SQL())
		}

		// Round 20 regressions:
		// 1. Reject parameter references ($1) in stored rules (42P02).
		// 2. Reject a second unconditional INSTEAD rule with a RETURNING clause on the same relation/event (0A000),
		//    while allowing CREATE OR REPLACE RULE of the existing rule, and validate RETURNING column types (42804).
		// 3. Validate recursive CTE SEARCH and CYCLE source/output column names in rule actions (42703 / 42701).
		// 4. Reject CREATE/RENAME/SET SCHEMA of a collation colliding with a built-in collation name in pg_catalog (42710).
		c122 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE t_r20 (id int, val text)",
			"CREATE TABLE dst_r20 (id int, val text)",
			"CREATE RULE r_ret1_r20 AS ON INSERT TO t_r20 DO INSTEAD INSERT INTO dst_r20 (id, val) VALUES (NEW.id, NEW.val) RETURNING id, val",
			"CREATE OR REPLACE RULE r_ret1_r20 AS ON INSERT TO t_r20 DO INSTEAD INSERT INTO dst_r20 (id, val) VALUES (NEW.id, NEW.val) RETURNING id, val",
			"CREATE RULE r_cte_ok_r20 AS ON UPDATE TO t_r20 DO ALSO WITH RECURSIVE cte(id) AS (SELECT id FROM t_r20 UNION ALL SELECT id + 1 FROM cte WHERE id < 5) SEARCH DEPTH FIRST BY id SET ord CYCLE id SET is_cycle USING path INSERT INTO dst_r20 (id, val) SELECT id, 'x' FROM cte",
			"CREATE COLLATION public.user_c_r20 (LOCALE = 'C')",
			"CREATE COLLATION IF NOT EXISTS pg_catalog.\"C\" (LOCALE = 'C')",
		} {
			if code := simulationCatalogCode(t, c122, stmt); code != "0" {
				t.Fatalf("c122 setup %s: %s", stmt, code)
			}
		}
		for _, bad := range []struct {
			sql  string
			want string
		}{
			{"CREATE RULE r_param_r20 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id, val) VALUES ($1, NEW.val)", CodeUndefinedParameter},
			{"CREATE RULE r_param_where_r20 AS ON INSERT TO t_r20 WHERE NEW.id = $1 DO ALSO NOTHING", CodeUndefinedParameter},
			{"CREATE RULE r_ret2_r20 AS ON INSERT TO t_r20 DO INSTEAD INSERT INTO dst_r20 (id, val) VALUES (NEW.id, NEW.val) RETURNING id, val", CodeFeatureNotSupported},
			{"CREATE RULE r_ret_type_r20 AS ON DELETE TO t_r20 DO INSTEAD DELETE FROM dst_r20 RETURNING val, id", CodeInvalidObjectDefinition}, // 42P17 on 17.12 and 18.7 (checkRuleResultList)
			{"CREATE RULE r_search_missing_r20 AS ON UPDATE TO t_r20 DO ALSO WITH RECURSIVE cte(id) AS (SELECT id FROM t_r20 UNION ALL SELECT id FROM cte) SEARCH DEPTH FIRST BY missing SET ord INSERT INTO dst_r20 (id, val) SELECT id, 'x' FROM cte", CodeSyntaxError},
			{"CREATE RULE r_cycle_missing_r20 AS ON UPDATE TO t_r20 DO ALSO WITH RECURSIVE cte(id) AS (SELECT id FROM t_r20 UNION ALL SELECT id FROM cte) CYCLE missing SET is_cycle USING path INSERT INTO dst_r20 (id, val) SELECT id, 'x' FROM cte", CodeSyntaxError},
			{"CREATE RULE r_search_dup_r20 AS ON UPDATE TO t_r20 DO ALSO WITH RECURSIVE cte(id) AS (SELECT id FROM t_r20 UNION ALL SELECT id FROM cte) SEARCH DEPTH FIRST BY id SET id INSERT INTO dst_r20 (id, val) SELECT id, 'x' FROM cte", CodeSyntaxError},
			{"CREATE COLLATION pg_catalog.\"C\" (LOCALE = 'C')", CodeDuplicateObject},
			{"ALTER COLLATION public.user_c_r20 SET SCHEMA pg_catalog", "0"},
			{"ALTER COLLATION pg_catalog.user_c_r20 RENAME TO \"C\"", CodeDuplicateObject},
			{"ALTER TABLE t_r20 ALTER COLUMN id TYPE bigint", CodeFeatureNotSupported},
			{"CREATE RULE r_dup_col_r20 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id, id) VALUES (1, 2)", CodeDuplicateColumn},
			{"CREATE RULE r_type_col_r20 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id, val) VALUES ('not_int'::text, 'ok')", CodeDatatypeMismatch},
			{"CREATE RULE r_coll_int_r20 AS ON INSERT TO t_r20 WHERE (NEW.id COLLATE \"C\") = 1 DO ALSO NOTHING", CodeDatatypeMismatch},
			{"CREATE RULE r_sublink_cols_r20 AS ON INSERT TO t_r20 WHERE NEW.id = (SELECT id, val FROM dst_r20) DO ALSO NOTHING", CodeSyntaxError},
			{"CREATE RULE r_limit_type_r20 AS ON INSERT TO t_r20 DO ALSO SELECT id FROM dst_r20 LIMIT 'abc'::text", CodeDatatypeMismatch},
			{"CREATE RULE r_ord_oob_r20 AS ON INSERT TO t_r20 DO ALSO SELECT id FROM dst_r20 ORDER BY 2", CodeInvalidColumnReference},
			{"PREPARE q_oob_r21(int) AS SELECT $2::int", CodeUndefinedParameter},
			{"PREPARE q_oob_null_r26(int) AS SELECT 1 WHERE $2 IS NULL", CodeUndefinedParameter},
			{"PREPARE q_huge_param_r25 AS SELECT $1000000000::int", CodeUndefinedParameter},
			{"PREPARE p_upd_from_r26 AS UPDATE t_r20 SET val = s.v FROM (SELECT $1::int AS id, 'x'::text AS v) s WHERE t_r20.id = s.id; CREATE TABLE t_exec_upd_from_r26 AS EXECUTE p_upd_from_r26('2024-01-01'::date)", CodeDatatypeMismatch},
			{"CREATE RULE r_setop_ord_missing_r26 AS ON INSERT TO t_r20 DO ALSO SELECT id FROM t_r20 UNION SELECT id FROM dst_r20 ORDER BY no_such_col", CodeUndefinedColumn},
			{"CREATE RULE r_setop_ord_ok_r26 AS ON INSERT TO t_r20 DO ALSO SELECT id FROM t_r20 UNION SELECT id FROM dst_r20 ORDER BY id", "0"},
			{"CREATE RULE r_ungrouped_agg_r26 AS ON INSERT TO t_r20 DO ALSO SELECT id, count(*) FROM t_r20", CodeGroupingError},
			{"CREATE RULE r_ungrouped_gb_r26 AS ON INSERT TO t_r20 DO ALSO SELECT id, val FROM t_r20 GROUP BY id", CodeGroupingError},
			{"CREATE RULE r_grouped_new_ok_r26 AS ON INSERT TO t_r20 DO ALSO SELECT NEW.id, count(*) FROM t_r20", CodeGroupingError},
			{"DROP ACCESS METHOD heap", CodeDependentObjects},
			{"PREPARE p_oid_neg_r27(oid) AS SELECT $1; CREATE TABLE t_oid_neg_r27 AS EXECUTE p_oid_neg_r27('-1')", "0"},
			{"PREPARE p_oid_neg_over_r27(oid) AS SELECT $1; CREATE TABLE t_oid_neg_over_r27 AS EXECUTE p_oid_neg_over_r27('-2147483649')", CodeNumericValueOutOfRange},
			{"PREPARE p_oid_over_r27(oid) AS SELECT $1; CREATE TABLE t_oid_over_r27 AS EXECUTE p_oid_over_r27('4294967296')", CodeNumericValueOutOfRange},
			{"PREPARE p_num_big_r27(numeric) AS SELECT $1 AS n; CREATE TABLE t_num_big_r27 AS EXECUTE p_num_big_r27('1e1000')", "0"},
			{"CREATE VIEW v_shadow_r27 AS SELECT 1 AS a; CREATE OR REPLACE TEMP VIEW v_shadow_r27 AS SELECT 2 AS a; CREATE FUNCTION pg_temp.fn_temp_only_r27() RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE VIEW v_call_temp_fn_r27 AS SELECT fn_temp_only_r27()", CodeUndefinedFunction},
			{"CREATE COLLATION c_nondet_libc_r25 (PROVIDER = libc, LOCALE = 'C', DETERMINISTIC = false)", CodeFeatureNotSupported},
			{"PREPARE p_int_r25(int) AS SELECT $1 AS id; CREATE TABLE t_bad_lit_r25 AS EXECUTE p_int_r25('abc')", CodeInvalidTextRepresentation},
			{"CREATE TABLE t_star_r25 (a int); PREPARE p_star_r25 AS SELECT * FROM t_star_r25; ALTER TABLE t_star_r25 ADD COLUMN b int; CREATE TABLE out_star_r25 AS EXECUTE p_star_r25", CodeFeatureNotSupported},
			{"CREATE ROLE rep_r25; CREATE INDEX ix_own_r25 ON t_r20 (id); ALTER INDEX ix_own_r25 OWNER TO rep_r25", "0"},
			// PostgreSQL 12.22, 17.12 and 18.7 refuse the name before they find it
			// taken: non-view rule for "v_ret_dup_r25" must not be named "_RETURN".
			{"CREATE VIEW v_ret_dup_r25 AS SELECT id, val::varchar AS v FROM t_r20; CREATE RULE \"_RETURN\" AS ON UPDATE TO v_ret_dup_r25 DO INSTEAD NOTHING", CodeInvalidObjectDefinition},
			{"CREATE OR REPLACE RULE \"_RETURN\" AS ON SELECT TO v_ret_dup_r25 DO INSTEAD SELECT id, val::varchar(5) AS v FROM t_r20", "0"},
			{"DROP RULE \"_RETURN\" ON v_ret_dup_r25 CASCADE", CodeDependentObjects},
			{"PREPARE p_ambig_param_r28 AS SELECT $1 + 1, NOT $1", CodeAmbiguousParameter},
			{"CREATE TABLE t_excl_bad_op_r28 (txt text, EXCLUDE USING btree (txt WITH ||))", CodeWrongObjectType},                                                                                                               // 42809 on 12-18: ||(text,text) is not commutative
			{"CREATE TABLE t_ri_null_r28 (a int); CREATE UNIQUE INDEX ux_ri_null_r28 ON t_ri_null_r28(a); ALTER TABLE t_ri_null_r28 REPLICA IDENTITY USING INDEX ux_ri_null_r28", CodeWrongObjectType},                          // 42809 on 12-18 (at.replica_identity.nullable)
			{"CREATE TABLE t_ri_part_r28 (a int NOT NULL); CREATE UNIQUE INDEX ux_ri_part_r28 ON t_ri_part_r28(a) WHERE a > 0; ALTER TABLE t_ri_part_r28 REPLICA IDENTITY USING INDEX ux_ri_part_r28", CodeFeatureNotSupported}, // 0A000 on 12-18 (at.replica_identity.partial)
			{"CREATE TABLE t_ri_expr_r28 (a int NOT NULL); CREATE UNIQUE INDEX ux_ri_expr_r28 ON t_ri_expr_r28((a + 1)); ALTER TABLE t_ri_expr_r28 REPLICA IDENTITY USING INDEX ux_ri_expr_r28", CodeFeatureNotSupported},       // 0A000 on 12-18 (at.replica_identity.expression)
			{"CREATE TABLE t_ri_def_r28 (a int NOT NULL, CONSTRAINT uk_ri_def_r28 UNIQUE (a) DEFERRABLE); ALTER TABLE t_ri_def_r28 REPLICA IDENTITY USING INDEX uk_ri_def_r28", CodeFeatureNotSupported},
			{"CREATE TABLE t_ret_typmod_r28 (v varchar(3)); CREATE TABLE dst_ret_typmod_r28 (v varchar(10)); CREATE RULE r_ret_typmod_r28 AS ON INSERT TO t_ret_typmod_r28 DO INSTEAD INSERT INTO dst_ret_typmod_r28 VALUES (NEW.v) RETURNING v", CodeInvalidObjectDefinition}, // 42P17 on 17.12 (checkRuleResultList)
			{"CREATE COLLATION c_bad_builtin_r28 (PROVIDER = builtin, LOCALE = 'en_US')", CodeInvalidParameterValue},
			{"CREATE COLLATION c_ok_builtin_r28 (PROVIDER = builtin, LOCALE = 'C.UTF-8')", "0"},
			{"CREATE VIEW v_rep_col_chk_r25(x, y) AS SELECT id, id FROM t_r20 WITH LOCAL CHECK OPTION", "0"},
			{"CREATE OR REPLACE VIEW v_rep_col_chk_r25 AS SELECT id AS renamed_x, id AS y FROM t_r20", CodeInvalidTableDefinition},
			{"CREATE RULE r_where_sublink_r21 AS ON INSERT TO t_r20 WHERE EXISTS (SELECT 1 FROM dst_r20) DO ALSO NOTHING", "0"},
			{"CREATE RULE r_select_into_r21 AS ON INSERT TO t_r20 DO ALSO SELECT 1 INTO created_table_r21", CodeSyntaxError},
			{"CREATE RULE r_bad_tsm_r21 AS ON INSERT TO t_r20 DO ALSO SELECT id FROM dst_r20 TABLESAMPLE no_such_method(10)", CodeUndefinedObject},
			{"CREATE RULE r_where_agg_r22 AS ON INSERT TO t_r20 WHERE count(*) > 0 DO ALSO NOTHING", CodeGroupingError},
			{"CREATE RULE r_where_win_r22 AS ON INSERT TO t_r20 WHERE row_number() OVER () > 0 DO ALSO NOTHING", CodeWindowingError},
			{"CREATE INDEX idx_io_cast_r22 ON t_r20 ((val::date))", CodeInvalidObjectDefinition},
			{"ALTER TABLE t_r20 ADD CONSTRAINT u_dup_inc_r22 UNIQUE (id) INCLUDE (val, val)", CodeDuplicateColumn},
			{"CREATE INDEX idx_bad_opc_opt_r23 ON t_r20 (id int4_ops (foo = 1))", CodeInvalidParameterValue},
			{"CREATE RULE r_dup_alias_r23 AS ON INSERT TO t_r20 DO ALSO SELECT 1 FROM dst_r20 AS x, dst_r20 AS x", CodeDuplicateAlias},
			{"CREATE RULE r_hidden_col_alias_r23 AS ON INSERT TO t_r20 DO ALSO SELECT x.id FROM dst_r20 AS x(renamed_id)", CodeUndefinedColumn},
			{"PREPARE p_ret_param_r24 AS UPDATE t_r20 SET val = 'x' RETURNING $1::int; CREATE TABLE t_exec_r24 AS EXECUTE p_ret_param_r24('2024-01-01'::date)", CodeDatatypeMismatch},
			{"CREATE RULE r_dist_on_order_r24 AS ON INSERT TO t_r20 DO ALSO SELECT DISTINCT ON (id) id, val FROM t_r20 ORDER BY val", CodeInvalidColumnReference},
			{"CREATE RULE r_dist_on_order_ok_r24 AS ON INSERT TO t_r20 DO ALSO SELECT DISTINCT ON (id) id, val FROM t_r20 ORDER BY 1, val", "0"},
			{"CREATE RULE r_lock_dist_r24 AS ON INSERT TO t_r20 DO ALSO SELECT DISTINCT id FROM t_r20 FOR UPDATE", CodeFeatureNotSupported},
			{"CREATE RULE r_lock_group_r24 AS ON INSERT TO t_r20 DO ALSO SELECT id FROM t_r20 GROUP BY id FOR UPDATE", CodeFeatureNotSupported},
			{"CREATE RULE r_lock_agg_r24 AS ON INSERT TO t_r20 DO ALSO SELECT count(*) FROM t_r20 FOR UPDATE", CodeFeatureNotSupported},
			{"CREATE RULE r_lock_setop_r24 AS ON INSERT TO t_r20 DO ALSO SELECT id FROM t_r20 UNION SELECT id FROM dst_r20 FOR UPDATE", CodeFeatureNotSupported},
			{"CREATE RULE r_oc_upd_no_infer_r24 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id, val) VALUES (NEW.id, NEW.val) ON CONFLICT DO UPDATE SET val = EXCLUDED.val", CodeSyntaxError},
			{"CREATE RULE r_win_missing_r25 AS ON INSERT TO t_r20 DO ALSO SELECT row_number() OVER missing_win FROM t_r20", CodeUndefinedObject},
			{"CREATE RULE r_grouping_no_gb_r25 AS ON INSERT TO t_r20 DO ALSO SELECT GROUPING(id) FROM t_r20", CodeGroupingError},
			{"CREATE RULE r_grouping_non_key_r25 AS ON INSERT TO t_r20 DO ALSO SELECT GROUPING(val) FROM t_r20 GROUP BY id", CodeGroupingError},
			{"CREATE TEMP TABLE tmp_ident_r25 (a int); ALTER TABLE tmp_ident_r25 ADD COLUMN id int GENERATED ALWAYS AS IDENTITY; ALTER SEQUENCE tmp_ident_r25_id_seq SET LOGGED", CodeWrongObjectType},
			// Round 31: rule queries refused as PostgreSQL 17 refuses them, beside forms it accepts.
			{"CREATE RULE r_rec_shape_r31 AS ON INSERT TO t_r20 DO ALSO WITH RECURSIVE x AS (SELECT * FROM x) INSERT INTO dst_r20 SELECT * FROM x", CodeInvalidRecursion},
			{"CREATE RULE r_rec_left_r31 AS ON INSERT TO t_r20 DO ALSO WITH RECURSIVE x(id) AS (SELECT id FROM x UNION ALL SELECT 1) INSERT INTO dst_r20 (id) SELECT id FROM x", CodeInvalidRecursion},
			{"CREATE RULE r_rec_mutual_r31 AS ON INSERT TO t_r20 DO ALSO WITH RECURSIVE x(id) AS (SELECT 1 UNION ALL SELECT id FROM y), y(id) AS (SELECT 1 UNION ALL SELECT id FROM x) INSERT INTO dst_r20 (id) SELECT id FROM x", CodeFeatureNotSupported},
			{"CREATE RULE r_rec_ok_r31 AS ON INSERT TO t_r20 DO ALSO WITH RECURSIVE x(id) AS (SELECT 1 UNION ALL SELECT id + 1 FROM x WHERE id < 3), y(id) AS (SELECT id FROM x UNION ALL SELECT id FROM y WHERE false) INSERT INTO dst_r20 (id) SELECT id FROM y", "0"},
			{"CREATE RULE r_win_fwd_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER w1 FROM t_r20 WINDOW w1 AS (w2), w2 AS ()", CodeUndefinedObject},
			{"CREATE RULE r_win_back_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER w2 FROM t_r20 WINDOW w1 AS (), w2 AS (w1 ORDER BY id)", "0"},
			{"CREATE RULE r_gb_agg_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT 1 FROM t_r20 GROUP BY count(*)", CodeGroupingError},
			{"CREATE RULE r_gb_win_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT 1 FROM t_r20 GROUP BY row_number() OVER ()", CodeWindowingError},
			{"CREATE RULE r_gb_sub_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT 1 FROM t_r20 GROUP BY (SELECT count(*) FROM dst_r20)", "0"},
			{"CREATE RULE r_agg_nest_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(count(*)) FROM t_r20", CodeGroupingError},
			{"CREATE RULE r_agg_win_arg_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(row_number() OVER ()) FROM t_r20", CodeGroupingError},
			{"CREATE RULE r_win_nest_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(row_number() OVER ()) OVER () FROM t_r20", CodeWindowingError},
			{"CREATE RULE r_agg_over_agg_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(count(*)) OVER () FROM t_r20", "0"},
			{"CREATE RULE r_agg_sub_arg_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum((SELECT count(*) FROM dst_r20)) FROM t_r20", "0"},
			{"CREATE RULE r_dist_ord_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT DISTINCT id FROM t_r20 ORDER BY val", CodeInvalidColumnReference},
			{"CREATE RULE r_dist_ord_ok_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT DISTINCT t_r20.id + 1 FROM t_r20 ORDER BY id + 1", "0"},
			{"CREATE RULE r_dist_alias_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (val) SELECT DISTINCT val AS id FROM t_r20 ORDER BY id", "0"},
			{"CREATE RULE r_limit_var_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT id FROM t_r20 LIMIT id", CodeInvalidColumnReference},
			{"CREATE RULE r_offset_var_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT id FROM t_r20 s OFFSET (SELECT s.id)", CodeInvalidColumnReference},
			{"CREATE RULE r_limit_outer_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT (SELECT 1 FROM dst_r20 LIMIT t_r20.id) FROM t_r20", "0"},
			{"CREATE RULE r_limit_sub_r31 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT id FROM t_r20 LIMIT (SELECT max(id) FROM dst_r20)", "0"},
			// Round 32.
			{"CREATE RULE r_rec_shadow_r32 AS ON INSERT TO t_r20 DO ALSO WITH RECURSIVE x AS (WITH x AS (SELECT 1 AS id) SELECT id FROM x) INSERT INTO dst_r20 (id) SELECT id FROM x", "0"},
			{"CREATE RULE r_rec_shadow_union_r32 AS ON INSERT TO t_r20 DO ALSO WITH RECURSIVE x(id) AS (SELECT 1 UNION ALL (WITH x AS (SELECT 2 AS id) SELECT id FROM x)) INSERT INTO dst_r20 (id) SELECT id FROM x", "0"},
			{"CREATE RULE r_rec_inner_ref_r32 AS ON INSERT TO t_r20 DO ALSO WITH RECURSIVE x AS (WITH y AS (SELECT * FROM x) SELECT 1 AS id FROM y) INSERT INTO dst_r20 (id) SELECT id FROM x", CodeInvalidRecursion},
			{"CREATE RULE r_dist_expr_r32 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT DISTINCT id + 1 FROM t_r20 ORDER BY id + 2", CodeInvalidColumnReference},
			{"CREATE RULE r_frame_rows_r32 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (ROWS id PRECEDING) FROM t_r20", CodeInvalidColumnReference},
			{"CREATE RULE r_frame_range_r32 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (ORDER BY id RANGE BETWEEN CURRENT ROW AND id FOLLOWING) FROM t_r20", CodeInvalidColumnReference},
			{"CREATE RULE r_frame_groups_r32 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER w FROM t_r20 WINDOW w AS (ORDER BY id GROUPS id PRECEDING)", CodeInvalidColumnReference},
			{"CREATE RULE r_frame_sub_r32 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (ROWS (SELECT 1) PRECEDING) FROM t_r20", "0"},
			{"CREATE FUNCTION f_big_r32(integer) RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE FUNCTION f_big_r32(bigint) RETURNS text LANGUAGE sql AS 'SELECT 2::text'; CREATE RULE r_big_r32 AS ON INSERT TO t_r20 DO ALSO SELECT f_big_r32(2147483648)", "0"},
			{"DROP FUNCTION f_big_r32(bigint)", CodeDependentObjects},
			{"DROP FUNCTION f_big_r32(integer)", "0"},
			// Round 33.
			{"CREATE ACCESS METHOD am_noopc_r33 TYPE INDEX HANDLER bthandler", "0"},
			{"CREATE INDEX ON t_r20 USING am_noopc_r33 (id missing_ops)", CodeUndefinedObject},
			{"CREATE INDEX ON t_r20 USING am_noopc_r33 (id)", CodeUndefinedObject},
			{"CREATE OPERATOR FAMILY f_r33 USING am_noopc_r33; CREATE OPERATOR CLASS c_r33 FOR TYPE int USING am_noopc_r33 FAMILY f_r33 AS OPERATOR 1 <", "0"},
			{"DROP ACCESS METHOD am_noopc_r33", "0"},
			{"CREATE ACCESS METHOD am_noopc_r33 TYPE INDEX HANDLER bthandler; CREATE OPERATOR FAMILY f_r33 USING am_noopc_r33", "0"},
			{"EXECUTE missing_r33", CodeInvalidSQLStatementName},
			{"PREPARE q_exec_r33(int) AS SELECT $1", "0"},
			{"EXECUTE q_exec_r33", CodeSyntaxError},
			{"EXECUTE q_exec_r33(1, 2)", CodeSyntaxError},
			{"EXECUTE q_exec_r33(true)", CodeDatatypeMismatch},
			{"EXECUTE q_exec_r33('x')", CodeInvalidTextRepresentation},
			{"EXECUTE q_exec_r33(1)", "0"},
			// Round 35.
			{"CREATE RULE r_srf_where_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT 1 WHERE generate_series(1, 2) > 0", CodeFeatureNotSupported},
			{"CREATE RULE r_srf_having_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT 1 FROM t_r20 HAVING generate_series(1, 2) > 0", CodeFeatureNotSupported},
			{"CREATE RULE r_srf_limit_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT id FROM t_r20 LIMIT generate_series(1, 2)", CodeFeatureNotSupported},
			{"CREATE RULE r_srf_case_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT CASE WHEN true THEN generate_series(1, 2) END", CodeFeatureNotSupported},
			{"CREATE RULE r_srf_coalesce_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT coalesce(generate_series(1, 2), 0)", CodeFeatureNotSupported},
			{"CREATE RULE r_srf_join_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT 1 FROM t_r20 a JOIN dst_r20 b ON generate_series(1, 2) > 0", CodeFeatureNotSupported},
			{"CREATE RULE r_srf_agg_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(generate_series(1, 2)) FROM t_r20", CodeFeatureNotSupported},
			{"CREATE RULE r_srf_ok_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT abs(generate_series(1, 2)) FROM t_r20 GROUP BY generate_series(1, 2) ORDER BY generate_series(1, 2)", "0"},
			{"CREATE RULE r_osa_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT mode() WITHIN GROUP (ORDER BY t_r20.id) FROM t_r20", "0"},
			{"CREATE RULE r_osa_pct_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (val) SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY t_r20.id)::text FROM t_r20", "0"},
			{"CREATE RULE r_poly_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT array_length(array_agg(DISTINCT id ORDER BY id DESC), 1) FROM t_r20", "0"},
			{"CREATE RULE r_dist_agg_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (val) SELECT string_agg(DISTINCT val, ',' ORDER BY id::text) FROM t_r20", CodeInvalidColumnReference},
			{"CREATE RULE r_dist_agg_ok_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (val) SELECT string_agg(DISTINCT val, ',' ORDER BY val) FROM t_r20", "0"},
			{"CREATE RULE r_fn_lateral_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT g FROM t_r20, generate_series(1, t_r20.id) AS g", "0"},
			{"CREATE RULE r_sub_nolateral_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT s.id FROM t_r20, (SELECT t_r20.id) s", CodeUndefinedTable},
			{"CREATE RULE r_join_on_scope_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT 1 FROM t_r20 a, t_r20 b JOIN dst_r20 d ON a.id = d.id", CodeUndefinedTable},
			{"CREATE RULE r_join_on_ok_r35 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT 1 FROM t_r20 a, t_r20 b JOIN dst_r20 d ON b.id = d.id", "0"},
			// Round 36.
			{"CREATE RULE r_win_part_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER w2 FROM t_r20 WINDOW w AS (PARTITION BY id), w2 AS (w PARTITION BY val)", CodeWindowingError},
			{"CREATE RULE r_win_order_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (w ORDER BY val) FROM t_r20 WINDOW w AS (ORDER BY id)", CodeWindowingError},
			{"CREATE RULE r_win_frame_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (w) FROM t_r20 WINDOW w AS (ORDER BY id ROWS 1 PRECEDING)", CodeWindowingError},
			{"CREATE RULE r_win_copy_ok_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER w2 FROM t_r20 WINDOW w AS (PARTITION BY id), w2 AS (w ORDER BY val ROWS 1 PRECEDING)", "0"},
			{"CREATE RULE r_win_name_ok_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER w FROM t_r20 WINDOW w AS (ORDER BY id ROWS 1 PRECEDING)", "0"},
			{"CREATE RULE r_frame_agg_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (ROWS sum(id) PRECEDING) FROM t_r20", CodeGroupingError},
			{"CREATE RULE r_frame_win_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (ROWS row_number() OVER () PRECEDING) FROM t_r20", CodeWindowingError},
			{"CREATE RULE r_frame_srf_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (ROWS generate_series(1, 2) PRECEDING) FROM t_r20", CodeFeatureNotSupported},
			{"CREATE RULE r_part_win_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (PARTITION BY row_number() OVER ()) FROM t_r20", CodeWindowingError},
			{"CREATE RULE r_part_agg_ok_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) OVER (PARTITION BY count(*)) FROM t_r20 GROUP BY id", "0"},
			{"CREATE RULE r_filter_srf_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT sum(id) FILTER (WHERE generate_series(1, 2) > 0) FROM t_r20", CodeFeatureNotSupported},
			{"CREATE RULE r_upd_agg_r36 AS ON INSERT TO t_r20 DO ALSO UPDATE dst_r20 SET id = count(*)", CodeGroupingError},
			{"CREATE RULE r_upd_win_r36 AS ON INSERT TO t_r20 DO ALSO UPDATE dst_r20 SET id = row_number() OVER ()", CodeWindowingError},
			{"CREATE RULE r_upd_srf_r36 AS ON INSERT TO t_r20 DO ALSO UPDATE dst_r20 SET id = generate_series(1, 2)", CodeFeatureNotSupported},
			{"CREATE RULE r_upd_sub_ok_r36 AS ON INSERT TO t_r20 DO ALSO UPDATE dst_r20 SET id = (SELECT count(*) FROM t_r20)", "0"},
			{"CREATE RULE r_values_agg_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) VALUES (count(*))", CodeGroupingError},
			{"CREATE RULE r_values_win_r36 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) VALUES (row_number() OVER ())", CodeWindowingError},
			{"CREATE INDEX i_vacuum_scale_r36 ON t_r20 (id) WITH (vacuum_cleanup_index_scale_factor = 0.1)", "0"},
			// Round 38.
			{"CREATE FUNCTION eq_r38(int, int) RETURNS bool LANGUAGE sql IMMUTABLE AS 'SELECT $1 = $2'", "0"},
			{"CREATE OPERATOR ==== (LEFTARG = int, RIGHTARG = int, FUNCTION = eq_r38)", "0"},
			{"CREATE OPERATOR FAMILY fam_nc_r38 USING btree; CREATE OPERATOR CLASS opc_nc_r38 FOR TYPE int USING btree FAMILY fam_nc_r38 AS OPERATOR 3 ====, FUNCTION 1 btint4cmp(int, int)", "0"},
			{"ALTER TABLE t_r20 ADD EXCLUDE USING btree (id opc_nc_r38 WITH ====)", CodeWrongObjectType},
			{"ALTER TABLE t_r20 ADD EXCLUDE USING btree (id WITH <)", CodeWrongObjectType},
			{"DROP OPERATOR ==== (int, int)", CodeDependentObjects},
			{"CREATE SCHEMA hid_r38; CREATE OPERATOR hid_r38.<<< (LEFTARG = int, RIGHTARG = int, FUNCTION = eq_r38, COMMUTATOR = OPERATOR(hid_r38.<<<))", "0"},
			{"CREATE OPERATOR FAMILY fam_hid_r38 USING btree; CREATE OPERATOR CLASS opc_hid_r38 FOR TYPE int USING btree FAMILY fam_hid_r38 AS OPERATOR 3 hid_r38.<<<, FUNCTION 1 btint4cmp(int, int)", "0"},
			{"ALTER TABLE t_r20 ADD EXCLUDE USING btree (id opc_hid_r38 WITH <<<)", CodeUndefinedFunction},
			{"ALTER TABLE t_r20 ADD EXCLUDE USING btree (id opc_hid_r38 WITH OPERATOR(hid_r38.<<<))", "0"},
			{"CREATE OPERATOR ===== (LEFTARG = int, RIGHTARG = int, FUNCTION = eq_r38); CREATE OPERATOR FAMILY fam_loose_r38 USING btree; ALTER OPERATOR FAMILY fam_loose_r38 USING btree ADD OPERATOR 3 ===== (int, int)", "0"},
			{"DROP OPERATOR ===== (int, int)", "0"},
			{"DROP OPERATOR ==== (int, int) CASCADE; CREATE OPERATOR CLASS opc_nc_r38 FOR TYPE int USING btree FAMILY fam_nc_r38 AS FUNCTION 1 btint4cmp(int, int)", "0"},
			{"CREATE VIEW v_tmp_r38 AS SELECT 1 AS x; CREATE TEMP VIEW v_tmp_r38 AS SELECT 2 AS y", "0"},
			{"CREATE TEMP VIEW v_tmp_r38 AS SELECT 3 AS z", CodeDuplicateTable},
			// Round 39.
			{"CREATE TEMP VIEW v_tmp2_r39 AS SELECT 1 AS x; CREATE TABLE public.v_tmp2_r39 (a int)", "0"},
			{"CREATE RULE r_values1_srf_r39 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) VALUES (generate_series(1, 2))", "0"},
			{"CREATE RULE r_values2_srf_r39 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) VALUES (generate_series(1, 2)), (3)", CodeFeatureNotSupported},
			{"CREATE RULE r_values_from_srf_r39 AS ON INSERT TO t_r20 DO ALSO INSERT INTO dst_r20 (id) SELECT * FROM (VALUES (generate_series(1, 2))) v", CodeFeatureNotSupported},
			{"CREATE RULE r_ret_agg_r39 AS ON UPDATE TO t_r20 DO INSTEAD UPDATE dst_r20 SET id = new.id RETURNING count(*)::int, 'x'::text", CodeGroupingError},
			{"CREATE RULE r_ret_win_r39 AS ON DELETE TO t_r20 DO INSTEAD DELETE FROM dst_r20 WHERE id = old.id RETURNING row_number() OVER ()::int, 'x'::text", CodeWindowingError},
			{"PREPARE q_ret_srf_r39 AS DELETE FROM dst_r20 RETURNING generate_series(1, 2)", CodeFeatureNotSupported},
			{"PREPARE q_values_srf_r39 AS INSERT INTO dst_r20 (id) VALUES (generate_series(1, 2)), (3)", CodeFeatureNotSupported},
			{"CREATE OPERATOR ##> (LEFTARG = int, RIGHTARG = int, FUNCTION = eq_r38); CREATE OPERATOR ##> (LEFTARG = int, RIGHTARG = bigint, FUNCTION = int48eq); CREATE OPERATOR FAMILY fam_ovl_r39 USING btree; ALTER OPERATOR FAMILY fam_ovl_r39 USING btree ADD OPERATOR 3 ##> (int, int), OPERATOR 3 ##> (int, bigint)", "0"},
			{"DROP OPERATOR ##> (int, bigint)", "0"},
			// Round 40.
			{"PREPARE q_ctas_dml_r40 AS INSERT INTO dst_r20 (id) VALUES (1) RETURNING id; CREATE TABLE t_ctas_dml_r40 AS EXECUTE q_ctas_dml_r40", CodeWrongObjectType},
			// Round 43.
			{"PREPARE q_limit_agg_r43 AS SELECT id FROM t_r20 LIMIT count(*)", CodeGroupingError},
			{"PREPARE q_offset_win_r43 AS SELECT id FROM t_r20 OFFSET row_number() OVER ()", CodeWindowingError},
			{"PREPARE q_merge_upd_agg_r43 AS MERGE INTO dst_r20 USING t_r20 ON dst_r20.id = t_r20.id WHEN MATCHED THEN UPDATE SET id = count(*)", CodeGroupingError},
			{"PREPARE q_merge_upd_srf_r43 AS MERGE INTO dst_r20 USING t_r20 ON dst_r20.id = t_r20.id WHEN MATCHED THEN UPDATE SET id = generate_series(1, 2)", CodeFeatureNotSupported},
			{"PREPARE q_merge_ins_agg_r43 AS MERGE INTO dst_r20 USING t_r20 ON dst_r20.id = t_r20.id WHEN NOT MATCHED THEN INSERT (id) VALUES (count(*))", CodeGroupingError},
			{"PREPARE q_merge_ins_srf_r43 AS MERGE INTO dst_r20 USING t_r20 ON dst_r20.id = t_r20.id WHEN NOT MATCHED THEN INSERT (id) VALUES (generate_series(1, 2))", "0"},
		} {
			if got := simulationCatalogCode(t, c122, bad.sql); got != bad.want {
				t.Fatalf("%s answered %s, want %s", bad.sql, got, bad.want)
			}
		}

		for _, fam := range c122.opFamilies {
			if fam.Name == "fam_ovl_r39" && !fam.Operators["##>"] {
				t.Fatalf("dropping one overload removed its same-name sibling from the family: %v", fam.Operators)
			}
		}

		// A cloned operator family owns its member set.
		cOpf := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE OPERATOR FAMILY f_clone_r33 USING btree",
			"ALTER OPERATOR FAMILY f_clone_r33 USING btree ADD OPERATOR 1 < (int4, int4)",
		} {
			if code := simulationCatalogCode(t, cOpf, stmt); code != "0" {
				t.Fatalf("cOpf %s: %s", stmt, code)
			}
		}
		cOpfClone := cOpf.Clone()
		if code := simulationCatalogCode(t, cOpfClone, "ALTER OPERATOR FAMILY f_clone_r33 USING btree ADD OPERATOR 2 <= (int4, int4)"); code != "0" {
			t.Fatalf("cOpfClone ALTER OPERATOR FAMILY: %s", code)
		}
		for _, fam := range cOpf.opFamilies {
			if fam.Name == "f_clone_r33" && fam.Operators["<="] {
				t.Fatalf("ALTER OPERATOR FAMILY on a clone changed the source family: %v", fam.Operators)
			}
		}

		// Round 34: a cloned primary key forces NOT NULL on its key columns
		// only; a rolled-back ALTER TABLE leaves functions on the live schema;
		// a materialized view changes access method in place.
		c134 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE TABLE pk_inc_r34 (a int, b int, PRIMARY KEY (a) INCLUDE (b)) PARTITION BY RANGE (a)",
			"CREATE TABLE pk_inc_p1_r34 PARTITION OF pk_inc_r34 FOR VALUES FROM (0) TO (10)",
			"CREATE TABLE pk_inc_src_r34 (a int, b int, PRIMARY KEY (a) INCLUDE (b))",
			"CREATE TABLE pk_inc_like_r34 (LIKE pk_inc_src_r34 INCLUDING INDEXES)",
			"CREATE SCHEMA s_rb_r34",
			"CREATE FUNCTION s_rb_r34.f_rb_r34() RETURNS int LANGUAGE sql AS 'SELECT 1'",
			"CREATE TABLE t_rb_r34 (a int)",
		} {
			if code := simulationCatalogCode(t, c134, stmt); code != "0" {
				t.Fatalf("c134 %s: %s", stmt, code)
			}
		}
		for _, name := range []string{"pk_inc_p1_r34", "pk_inc_like_r34"} {
			for _, col := range c134.GetRelation("public", name).Columns {
				if want := col.Name == "a"; col.NotNull != want {
					t.Fatalf("%s.%s NOT NULL = %v, want %v", name, col.Name, col.NotNull, want)
				}
			}
		}
		if code := simulationCatalogCode(t, c134, "ALTER TABLE t_rb_r34 ADD COLUMN x int, ALTER COLUMN missing SET STATISTICS 1"); code != CodeUndefinedColumn {
			t.Fatalf("failing multi-command ALTER TABLE answered %s, want %s", code, CodeUndefinedColumn)
		}
		if code := simulationCatalogCode(t, c134, "ALTER SCHEMA s_rb_r34 RENAME TO s_rb2_r34"); code != "0" {
			t.Fatalf("ALTER SCHEMA RENAME: %s", code)
		}
		for _, up := range c134.userProcs {
			if up.Name == "f_rb_r34" && (up.Schema == nil || up.Schema != c134.GetSchema("s_rb2_r34")) {
				t.Fatalf("f_rb_r34 is bound to a schema copy after the rollback: %+v", up.Schema)
			}
		}

		c134From, c134To := NewWithVersion(PG17), NewWithVersion(PG17)
		for i, cat := range []*Catalog{c134From, c134To} {
			mvAM := ""
			if i == 1 {
				mvAM = " USING heap2_r34"
			}
			for _, stmt := range []string{
				"CREATE ACCESS METHOD heap2_r34 TYPE TABLE HANDLER heap_tableam_handler",
				"CREATE TABLE mv_src_r34 (a int)",
				"CREATE MATERIALIZED VIEW mv_am_r34" + mvAM + " AS SELECT a FROM mv_src_r34",
				"CREATE VIEW v_on_mv_r34 AS SELECT a FROM mv_am_r34",
			} {
				if code := simulationCatalogCode(t, cat, stmt); code != "0" {
					t.Fatalf("c134 migration setup %d %s: %s", i, stmt, code)
				}
			}
		}
		sql134 := GenerateMigration(c134From, c134To, Diff(c134From, c134To)).SQL()
		if !strings.Contains(sql134, `ALTER MATERIALIZED VIEW "public"."mv_am_r34" SET ACCESS METHOD heap2_r34`) || strings.Contains(sql134, "DROP MATERIALIZED VIEW") {
			t.Fatalf("expected an in-place access method change, got:\n%s", sql134)
		}
		if code := simulationCatalogCode(t, c134From, sql134); code != "0" {
			t.Fatalf("applying c134From->c134To failed with %s:\n%s", code, sql134)
		}
		if rem := GenerateMigration(c134From, c134To, Diff(c134From, c134To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c134From->c134To, got:\n%s", rem.SQL())
		}

		// Round 37: rebuilt views keep their grants, replica identity follows
		// its index, views keep security options, and indexes keep operator
		// class parameters.
		roundTrip137 := func(name string, fromStmts, toStmts, wantFrags []string) {
			t.Helper()
			cFrom, cTo := NewWithVersion(PG17), NewWithVersion(PG17)
			for _, stmt := range fromStmts {
				if code := simulationCatalogCode(t, cFrom, stmt); code != "0" {
					t.Fatalf("%s from %s: %s", name, stmt, code)
				}
			}
			for _, stmt := range toStmts {
				if code := simulationCatalogCode(t, cTo, stmt); code != "0" {
					t.Fatalf("%s to %s: %s", name, stmt, code)
				}
			}
			sql := GenerateMigration(cFrom, cTo, Diff(cFrom, cTo)).SQL()
			for _, frag := range wantFrags {
				if !strings.Contains(sql, frag) {
					t.Fatalf("%s: expected %q in migration DDL, got:\n%s", name, frag, sql)
				}
			}
			if code := simulationCatalogCode(t, cFrom, sql); code != "0" {
				t.Fatalf("%s: applying the migration failed with %s:\n%s", name, code, sql)
			}
			if rem := GenerateMigration(cFrom, cTo, Diff(cFrom, cTo)); len(rem.Ops) != 0 {
				t.Fatalf("%s: expected zero remaining ops, got:\n%s", name, rem.SQL())
			}
		}
		roundTrip137("view column change keeps grants",
			[]string{"CREATE ROLE reader_r37", "CREATE VIEW v_grant_r37 AS SELECT 1 AS a", "GRANT SELECT ON v_grant_r37 TO reader_r37"},
			[]string{"CREATE ROLE reader_r37", "CREATE VIEW v_grant_r37 AS SELECT 1 AS b", "GRANT SELECT ON v_grant_r37 TO reader_r37"},
			[]string{"DROP VIEW", "GRANT SELECT ON TABLE"})
		roundTrip137("collation rebuild keeps view grants",
			[]string{"CREATE ROLE reader2_r37", "CREATE COLLATION c_grant_r37 (LOCALE = 'C')", "CREATE TABLE t_cg_r37 (v text COLLATE c_grant_r37)", "CREATE VIEW v_cg_r37 AS SELECT v FROM t_cg_r37", "GRANT SELECT ON v_cg_r37 TO reader2_r37"},
			[]string{"CREATE ROLE reader2_r37", "CREATE COLLATION c_grant_r37 (PROVIDER = builtin, LOCALE = 'C')", "CREATE TABLE t_cg_r37 (v text COLLATE c_grant_r37)", "CREATE VIEW v_cg_r37 AS SELECT v FROM t_cg_r37", "GRANT SELECT ON v_cg_r37 TO reader2_r37"},
			[]string{"DROP VIEW", "GRANT SELECT ON TABLE"})
		roundTrip137("replica identity switches index",
			[]string{"CREATE TABLE t_ri_r37 (a int NOT NULL, b int NOT NULL)", "CREATE UNIQUE INDEX ri_a_r37 ON t_ri_r37 (a)", "CREATE UNIQUE INDEX ri_b_r37 ON t_ri_r37 (b)", "ALTER TABLE t_ri_r37 REPLICA IDENTITY USING INDEX ri_a_r37"},
			[]string{"CREATE TABLE t_ri_r37 (a int NOT NULL, b int NOT NULL)", "CREATE UNIQUE INDEX ri_a_r37 ON t_ri_r37 (a)", "CREATE UNIQUE INDEX ri_b_r37 ON t_ri_r37 (b)", "ALTER TABLE t_ri_r37 REPLICA IDENTITY USING INDEX ri_b_r37"},
			[]string{`REPLICA IDENTITY USING INDEX "ri_b_r37"`})
		roundTrip137("replica identity follows its rebuilt index",
			[]string{"CREATE TABLE t_rr_r37 (a int NOT NULL, b int NOT NULL)", "CREATE UNIQUE INDEX rr_r37 ON t_rr_r37 (a)", "ALTER TABLE t_rr_r37 REPLICA IDENTITY USING INDEX rr_r37"},
			[]string{"CREATE TABLE t_rr_r37 (a int NOT NULL, b int NOT NULL)", "CREATE UNIQUE INDEX rr_r37 ON t_rr_r37 (a, b)", "ALTER TABLE t_rr_r37 REPLICA IDENTITY USING INDEX rr_r37"},
			[]string{"DROP INDEX", `REPLICA IDENTITY USING INDEX "rr_r37"`})
		roundTrip137("view security options",
			[]string{"CREATE VIEW v_sec_r37 AS SELECT 1 AS x", "CREATE VIEW v_sec2_r37 WITH (security_barrier) AS SELECT 1 AS x"},
			[]string{"CREATE VIEW v_sec_r37 WITH (security_barrier, security_invoker = on) AS SELECT 1 AS x", "CREATE VIEW v_sec2_r37 AS SELECT 1 AS x"},
			[]string{"WITH (security_barrier=true, security_invoker=true)"})
		roundTrip137("matview index-only change keeps the view",
			[]string{"CREATE TABLE mv_ix_src_r39 (a int)", "CREATE MATERIALIZED VIEW mv_ix_r39 AS SELECT a FROM mv_ix_src_r39", "CREATE VIEW v_on_mv_ix_r39 AS SELECT a FROM mv_ix_r39"},
			[]string{"CREATE TABLE mv_ix_src_r39 (a int)", "CREATE MATERIALIZED VIEW mv_ix_r39 AS SELECT a FROM mv_ix_src_r39", "CREATE VIEW v_on_mv_ix_r39 AS SELECT a FROM mv_ix_r39", "CREATE INDEX mv_ix_a_r39 ON mv_ix_r39 (a)"},
			[]string{"CREATE INDEX mv_ix_a_r39"})
		roundTrip137("view created in pg_temp is temporary",
			nil,
			[]string{"CREATE VIEW pg_temp.v_pgtemp_r40 AS SELECT 1 AS x"},
			[]string{`CREATE TEMP VIEW "v_pgtemp_r40"`})
		roundTrip137("inheritance change preserves rule and its comment",
			[]string{"CREATE TABLE p_rc_r40 (a int)", "CREATE TABLE c_rc_r40 (a int)", "CREATE RULE r_rc_r40 AS ON INSERT TO c_rc_r40 DO ALSO NOTHING", "COMMENT ON RULE r_rc_r40 ON c_rc_r40 IS 'keep rule comment'"},
			[]string{"CREATE TABLE p_rc_r40 (a int)", "CREATE TABLE c_rc_r40 (a int) INHERITS (p_rc_r40)", "CREATE RULE r_rc_r40 AS ON INSERT TO c_rc_r40 WHERE NEW.a > 0 DO ALSO NOTHING", "COMMENT ON RULE r_rc_r40 ON c_rc_r40 IS 'keep rule comment'"},
			[]string{`ALTER TABLE "public"."c_rc_r40" INHERIT`, `CREATE OR REPLACE RULE "r_rc_r40"`})
		roundTrip137("matview rebuild keeps index comments",
			[]string{"CREATE TABLE mvc_src_r41 (a int)", "CREATE MATERIALIZED VIEW mvc_r41 AS SELECT a FROM mvc_src_r41", "CREATE INDEX mvc_a_r41 ON mvc_r41 (a)", "COMMENT ON INDEX mvc_a_r41 IS 'keep index comment'"},
			[]string{"CREATE TABLE mvc_src_r41 (a int)", "CREATE MATERIALIZED VIEW mvc_r41 AS SELECT a FROM mvc_src_r41 WHERE a > 0", "CREATE INDEX mvc_a_r41 ON mvc_r41 (a)", "COMMENT ON INDEX mvc_a_r41 IS 'keep index comment'"},
			[]string{"DROP MATERIALIZED VIEW", "COMMENT ON INDEX", "keep index comment"})
		excSetup141 := []string{
			"CREATE SCHEMA ext_r41",
			"CREATE FUNCTION ext_r41.eq_r41(int, int) RETURNS bool LANGUAGE sql IMMUTABLE AS 'SELECT $1 = $2'",
			"CREATE OPERATOR ext_r41.<<< (LEFTARG = int, RIGHTARG = int, FUNCTION = ext_r41.eq_r41, COMMUTATOR = OPERATOR(ext_r41.<<<))",
			"CREATE OPERATOR CLASS opc_r41 FOR TYPE int USING btree AS OPERATOR 3 ext_r41.<<<, FUNCTION 1 btint4cmp(int, int)",
			"CREATE TABLE t_exq_r41 (a int)",
		}
		roundTrip137("schema-qualified exclusion operator",
			excSetup141,
			append(slices.Clone(excSetup141), "ALTER TABLE t_exq_r41 ADD CONSTRAINT exq_r41 EXCLUDE USING btree (a opc_r41 WITH OPERATOR(ext_r41.<<<))"),
			[]string{"WITH OPERATOR(ext_r41.<<<)"})
		trigSetup141 := []string{
			"CREATE TABLE t_tm_r41 (a int)",
			"CREATE FUNCTION f_tm_r41() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$",
			"CREATE TRIGGER tg_tm_r41 BEFORE INSERT ON t_tm_r41 FOR EACH ROW EXECUTE FUNCTION f_tm_r41()",
		}
		roundTrip137("trigger firing mode",
			trigSetup141,
			append(slices.Clone(trigSetup141), "ALTER TABLE t_tm_r41 DISABLE TRIGGER tg_tm_r41"),
			[]string{`DISABLE TRIGGER "tg_tm_r41"`})
		// Round 42: Boolean options read as parse_bool does, and a snapshot
		// catalog that knows its database refuses other databases.
		c142 := NewWithVersion(PG17)
		for _, tc := range []struct{ sql, want string }{
			{"CREATE TABLE bool_t_r42 (x int) WITH (autovacuum_enabled = 't')", "0"},
			{"CREATE TABLE bool_tr_r42 (x int) WITH (autovacuum_enabled = 'tr')", "0"},
			{"CREATE TABLE bool_n_r42 (x int) WITH (autovacuum_enabled = 'n')", "0"},
			{"CREATE TABLE bool_o_r42 (x int) WITH (autovacuum_enabled = 'o')", CodeInvalidParameterValue},
			{"CREATE TABLE bool_sp_r42 (x int) WITH (autovacuum_enabled = ' true')", CodeInvalidParameterValue},
			{"CREATE VIEW bool_v_r42 WITH (security_invoker = 'of', security_barrier = 'ye') AS SELECT 1 AS x", "0"},
		} {
			if got := simulationCatalogCode(t, c142, tc.sql); got != tc.want {
				t.Fatalf("%s answered %s, want %s", tc.sql, got, tc.want)
			}
		}
		if v := c142.GetRelation("public", "bool_v_r42"); v == nil || v.SecurityInvoker || !v.SecurityBarrier {
			t.Fatalf("expected security_invoker off and security_barrier on, got %+v", v)
		}
		cSnap142 := NewWithVersion(PG17)
		cSnap142.SetSearchPath([]string{"public"})
		if _, err := cSnap142.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{
			Name: "appdb_r42",
			Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: []*metadata.TableMetadata{{
				Name:    "t_snap_r42",
				Columns: []*metadata.ColumnMetadata{{Name: "a", Type: "integer"}},
			}}}},
		}, LoadMetadataOptions{Full: true}); err != nil {
			t.Fatalf("LoadMetadata: %v", err)
		}
		for _, tc := range []struct{ sql, want string }{
			{"CREATE VIEW v_other_db_r42 AS SELECT other_db.public.t_snap_r42.* FROM public.t_snap_r42", CodeFeatureNotSupported},
			{"CREATE VIEW v_same_db_r42 AS SELECT appdb_r42.public.t_snap_r42.* FROM public.t_snap_r42", "0"},
		} {
			if got := simulationCatalogCode(t, cSnap142, tc.sql); got != tc.want {
				t.Fatalf("%s answered %s, want %s", tc.sql, got, tc.want)
			}
		}
		roundTrip137("rebuilt index keeps its comment",
			[]string{"CREATE TABLE t_ixc_r43 (a int, b int)", "CREATE INDEX ixc_r43 ON t_ixc_r43 (a)", "COMMENT ON INDEX ixc_r43 IS 'keep this index comment'"},
			[]string{"CREATE TABLE t_ixc_r43 (a int, b int)", "CREATE INDEX ixc_r43 ON t_ixc_r43 (a, b)", "COMMENT ON INDEX ixc_r43 IS 'keep this index comment'"},
			[]string{"DROP INDEX", "keep this index comment"})
		// A temporary sequence is another sequence, in pg_temp; a sequence
		// changes persistence only between logged and unlogged.
		roundTrip137("sequence persistence change keeps grants",
			[]string{"CREATE ROLE seq_reader_r43", "CREATE SEQUENCE seq_pg_r43", "GRANT USAGE ON SEQUENCE seq_pg_r43 TO seq_reader_r43"},
			[]string{"CREATE ROLE seq_reader_r43", "CREATE UNLOGGED SEQUENCE seq_pg_r43", "GRANT USAGE ON SEQUENCE seq_pg_r43 TO seq_reader_r43"},
			[]string{`ALTER SEQUENCE "public"."seq_pg_r43" SET UNLOGGED`})
		roundTrip137("range rebuild recreates a function that uses it",
			[]string{"CREATE COLLATION c_rg_r43 (LOCALE = 'C')", "CREATE TYPE rg_r43 AS RANGE (SUBTYPE = text, COLLATION = c_rg_r43)", "CREATE FUNCTION f_rg_r43(rg_r43) RETURNS int LANGUAGE sql AS 'SELECT 1'"},
			[]string{"CREATE COLLATION c_rg_r43 (LOCALE = 'C')", "CREATE TYPE rg_r43 AS RANGE (SUBTYPE = text)", "CREATE FUNCTION f_rg_r43(rg_r43) RETURNS int LANGUAGE sql AS 'SELECT 1'"},
			[]string{"DROP FUNCTION", "DROP TYPE", "CREATE FUNCTION"})
		roundTrip137("operator class parameters",
			[]string{"CREATE TABLE ts_r37 (d tsvector)", "CREATE INDEX tsi_r37 ON ts_r37 USING gist (d tsvector_ops (siglen = 32))"},
			[]string{"CREATE TABLE ts_r37 (d tsvector)", "CREATE INDEX tsi_r37 ON ts_r37 USING gist (d tsvector_ops (siglen = 40))"},
			[]string{"tsvector_ops (siglen='40')"})
		cView137 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE VIEW v_alter_sec_r37 WITH (security_invoker = true) AS SELECT 1 AS x",
			"ALTER VIEW v_alter_sec_r37 SET (security_barrier = yes)",
			"ALTER VIEW v_alter_sec_r37 RESET (security_invoker)",
		} {
			if code := simulationCatalogCode(t, cView137, stmt); code != "0" {
				t.Fatalf("cView137 %s: %s", stmt, code)
			}
		}
		if v := cView137.GetRelation("public", "v_alter_sec_r37"); v == nil || !v.SecurityBarrier || v.SecurityInvoker {
			t.Fatalf("expected security_barrier only after ALTER VIEW, got %+v", v)
		}

		// Round 21-24 migration regressions:
		// 1. Sequence range variables in rules track sequence renames.
		// 2. Temporary views and sequences preserve CREATE TEMP / DROP without non-temp schema qualifier in GenerateMigration.
		// 3. Sequence persistence changes emit ALTER SEQUENCE ... SET UNLOGGED / SET LOGGED.
		// 4. Schema-qualified column references in rules track relation and column renames.
		c123From := NewWithVersion(PG17)
		c123To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE SEQUENCE seq_r23_persist",
			"CREATE TEMP VIEW tv_r24_drop AS SELECT 1 AS id",
		} {
			if code := simulationCatalogCode(t, c123From, stmt); code != "0" {
				t.Fatalf("c123From %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE UNLOGGED SEQUENCE seq_r23_persist",
			"CREATE TEMP SEQUENCE seq_r23_tmp",
			"CREATE SEQUENCE seq_r21_old",
			"CREATE TABLE t_r21 (id bigint)",
			"CREATE RULE r_seq_r21 AS ON INSERT TO t_r21 DO ALSO INSERT INTO t_r21 (id) SELECT last_value FROM seq_r21_old",
			"CREATE RULE r_sch_col_r23 AS ON UPDATE TO t_r21 DO ALSO SELECT public.t_r21.id FROM public.t_r21",
			"ALTER SEQUENCE seq_r21_old RENAME TO seq_r21_new",
			"ALTER TABLE t_r21 RENAME COLUMN id TO id_renamed",
			"CREATE TEMP TABLE tmp_r21 (id int)",
			"CREATE VIEW tv_r21 AS SELECT id FROM tmp_r21",
		} {
			if code := simulationCatalogCode(t, c123To, stmt); code != "0" {
				t.Fatalf("c123To %s: %s", stmt, code)
			}
		}
		mig123 := GenerateMigration(c123From, c123To, Diff(c123From, c123To))
		sql123 := mig123.SQL()
		for _, wantFrag := range []string{
			"DROP VIEW \"tv_r24_drop\"",
			"CREATE TEMP VIEW \"tv_r21\"",
			"CREATE TEMP SEQUENCE \"pg_temp\".\"seq_r23_tmp\"",
			"ALTER SEQUENCE \"public\".\"seq_r23_persist\" SET UNLOGGED",
			"SELECT t_r21.id_renamed AS id FROM t_r21",
		} {
			if !strings.Contains(sql123, wantFrag) {
				t.Fatalf("expected %q in migration SQL, got:\n%s", wantFrag, sql123)
			}
		}
		if code := simulationCatalogCode(t, c123From, sql123); code != "0" {
			t.Fatalf("applying c123From->c123To failed with %s:\n%s", code, sql123)
		}
		if rem := GenerateMigration(c123From, c123To, Diff(c123From, c123To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c123From->c123To, got:\n%s", rem.SQL())
		}

		// Verify view CheckOption preserved after failed replacement, temp view replacement shadowing,
		// subquery temp detection, matview refresh on IsPopulated change, replica identity on DiffAdd,
		// target access method creation, rule comment preservation, and collation option order independence.
		if v := c122.GetRelation("public", "v_rep_col_chk_r25"); v == nil || v.CheckOption != 'l' {
			t.Fatalf("expected failed CREATE OR REPLACE VIEW to preserve CheckOption='l', got %+v", v)
		}
		c125 := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE VIEW v_shadow AS SELECT 1 AS a",
			"CREATE OR REPLACE TEMP VIEW v_shadow AS SELECT 2 AS a",
			"CREATE TEMP TABLE tmp_sub_r25 (id int)",
			"CREATE VIEW v_sub_temp_r25 AS SELECT EXISTS (SELECT 1 FROM tmp_sub_r25) AS present",
		} {
			if code := simulationCatalogCode(t, c125, stmt); code != "0" {
				t.Fatalf("c125 %s: %s", stmt, code)
			}
		}
		if vSub := c125.GetRelation("", "v_sub_temp_r25"); vSub == nil || vSub.Persistence != 't' {
			t.Fatalf("expected v_sub_temp_r25 to be temporary, got %+v", vSub)
		}
		if code := simulationCatalogCode(t, c125, "DISCARD TEMP"); code != "0" {
			t.Fatalf("c125 DISCARD TEMP: %s", code)
		}
		if vPerm := c125.GetRelation("public", "v_shadow"); vPerm == nil || vPerm.Persistence == 't' {
			t.Fatalf("expected permanent public.v_shadow to survive DISCARD TEMP, got %+v", vPerm)
		}

		c125From := NewWithVersion(PG17)
		c125To := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE COLLATION c_ord_r25 (PROVIDER = libc, LOCALE = 'C')",
			"CREATE COLLATION c_mod_r30 (LOCALE = 'C')",
			"CREATE FUNCTION fn_trig_r29() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$",
			"CREATE TEMP TABLE tmp_coll_r30 (v text COLLATE c_mod_r30)",
			"CREATE TRIGGER tr_coll_r30 BEFORE INSERT ON tmp_coll_r30 FOR EACH ROW WHEN (NEW.v COLLATE c_mod_r30 > 'a') EXECUTE FUNCTION fn_trig_r29()",
			"COMMENT ON TRIGGER tr_coll_r30 ON tmp_coll_r30 IS 'keep trigger comment'",
			"CREATE ACCESS METHOD mod_am_r27 TYPE TABLE HANDLER heap_tableam_handler",
			"CREATE TABLE t_mod_am_r27 (id int) USING mod_am_r27",
			"CREATE TABLE t_mv_r25 (id int)",
			"CREATE TEMP TABLE tmp_am_r26 (id int)",
			"CREATE RULE r_tmp_drop_r26 AS ON INSERT TO tmp_am_r26 DO ALSO NOTHING",
			"CREATE TRIGGER tr_tmp_drop_r29 BEFORE INSERT ON tmp_am_r26 FOR EACH ROW EXECUTE FUNCTION fn_trig_r29()",
			"CREATE POLICY pol_tmp_drop_r29 ON tmp_am_r26 USING (id > 0)",
			"CREATE TABLE \"t.dot_r26\" (id int)",
			"CREATE MATERIALIZED VIEW mv_pop_r25 AS SELECT id FROM t_mv_r25 WITH NO DATA",
			"CREATE RULE r_comm_r25 AS ON INSERT TO t_mv_r25 DO ALSO NOTHING",
			"COMMENT ON RULE r_comm_r25 ON t_mv_r25 IS 'keep rule comment'",
		} {
			if code := simulationCatalogCode(t, c125From, stmt); code != "0" {
				t.Fatalf("c125From %s: %s", stmt, code)
			}
		}
		for _, stmt := range []string{
			"CREATE COLLATION c_ord_r25 (LOCALE = 'C', PROVIDER = libc)",
			"CREATE COLLATION c_mod_r30 (PROVIDER = builtin, LOCALE = 'C')",
			"CREATE FUNCTION fn_trig_r29() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$",
			"CREATE TEMP TABLE tmp_coll_r30 (v text COLLATE c_mod_r30)",
			"CREATE TRIGGER tr_coll_r30 BEFORE INSERT ON tmp_coll_r30 FOR EACH ROW WHEN (NEW.v COLLATE c_mod_r30 > 'a') EXECUTE FUNCTION fn_trig_r29()",
			"COMMENT ON TRIGGER tr_coll_r30 ON tmp_coll_r30 IS 'keep trigger comment'",
			"CREATE FUNCTION mod_am_handler_r27(internal) RETURNS table_am_handler LANGUAGE internal AS 'heap_tableam_handler'",
			"CREATE ACCESS METHOD mod_am_r27 TYPE TABLE HANDLER mod_am_handler_r27",
			"CREATE TABLE t_mod_am_r27 (id int) USING mod_am_r27",
			"CREATE ACCESS METHOD alt_heap_r25 TYPE TABLE HANDLER heap_tableam_handler",
			"CREATE TABLE t_mv_r25 (id int) USING alt_heap_r25",
			"CREATE TEMP TABLE tmp_am_r26 (id int) USING alt_heap_r25",
			"CREATE POLICY pol_tmp_add_r29 ON tmp_am_r26 USING (id > 1)",
			"CREATE TEMP TABLE tmp_part_r29 (id int) PARTITION BY LIST (id)",
			"CREATE TEMP TABLE tmp_part_c1_r29 PARTITION OF tmp_part_r29 FOR VALUES IN (1)",
			"CREATE TABLE t_seq_pers_r29 (id int GENERATED ALWAYS AS IDENTITY)",
			"CREATE TEMP TABLE tmp_seq_own_r32 (c int)",
			"CREATE TEMP SEQUENCE tmp_seq_r32 OWNED BY tmp_seq_own_r32.c",
			"ALTER TABLE t_seq_pers_r29 SET UNLOGGED",
			"CREATE TABLE \"t.dot_r26\" (id int)",
			"CREATE RULE \"r.dot_r26\" AS ON INSERT TO \"t.dot_r26\" DO ALSO NOTHING",
			"COMMENT ON RULE \"r.dot_r26\" ON \"t.dot_r26\" IS 'dotted rule comment'",
			"CREATE TABLE t_repl_r25 (id int)",
			"ALTER TABLE t_repl_r25 REPLICA IDENTITY FULL",
			"CREATE MATERIALIZED VIEW mv_pop_r25 AS SELECT id FROM t_mv_r25",
			"CREATE RULE r_comm_r25 AS ON INSERT TO t_mv_r25 WHERE NEW.id > 0 DO ALSO NOTHING",
			"COMMENT ON RULE r_comm_r25 ON t_mv_r25 IS 'keep rule comment'",
		} {
			if code := simulationCatalogCode(t, c125To, stmt); code != "0" {
				t.Fatalf("c125To %s: %s", stmt, code)
			}
		}
		mig125 := GenerateMigration(c125From, c125To, Diff(c125From, c125To))
		sql125 := mig125.SQL()
		for _, wantFrag := range []string{
			"CREATE ACCESS METHOD alt_heap_r25 TYPE TABLE HANDLER heap_tableam_handler",
			"ALTER TABLE \"tmp_am_r26\" SET ACCESS METHOD alt_heap_r25",
			"DROP RULE \"r_tmp_drop_r26\" ON \"tmp_am_r26\"",
			"DROP TRIGGER \"tr_tmp_drop_r29\" ON \"tmp_am_r26\"",
			"DROP POLICY \"pol_tmp_drop_r29\" ON \"tmp_am_r26\"",
			"CREATE POLICY \"pol_tmp_add_r29\" ON \"tmp_am_r26\"",
			"CREATE TEMP TABLE \"tmp_part_c1_r29\" PARTITION OF \"tmp_part_r29\" FOR VALUES IN ('1')",
			"ALTER TABLE \"tmp_coll_r30\" ALTER COLUMN v TYPE text",
			"COMMENT ON TRIGGER \"tr_coll_r30\" ON \"tmp_coll_r30\" IS 'keep trigger comment'",
			"ALTER SEQUENCE \"pg_temp\".\"tmp_seq_r32\" OWNED BY \"tmp_seq_own_r32\".\"c\"",
			"COMMENT ON RULE \"r.dot_r26\" ON \"public\".\"t.dot_r26\" IS 'dotted rule comment'",
			"REFRESH MATERIALIZED VIEW \"public\".\"mv_pop_r25\" WITH DATA",
			"ALTER TABLE \"public\".\"t_repl_r25\" REPLICA IDENTITY FULL",
			"CREATE OR REPLACE RULE \"r_comm_r25\"",
		} {
			if !strings.Contains(sql125, wantFrag) {
				t.Fatalf("expected %q in c125 migration SQL, got:\n%s", wantFrag, sql125)
			}
		}
		if strings.Contains(sql125, "c_ord_r25") {
			t.Fatalf("expected reordered collation options to produce no collation diff, got:\n%s", sql125)
		}
		if code := simulationCatalogCode(t, c125From, sql125); code != "0" {
			t.Fatalf("applying c125From->c125To failed with %s:\n%s", code, sql125)
		}
		if rem := GenerateMigration(c125From, c125To, Diff(c125From, c125To)); len(rem.Ops) != 0 {
			t.Fatalf("expected zero remaining ops after c125From->c125To, got:\n%s", rem.SQL())
		}

		// AlterObjectDependsStmt: Clone() isolates DepAutoExtension state and
		// ALTER EXTENSION SET SCHEMA leaves auto-extension objects in place.
		cDep := NewWithVersion(PG17)
		for _, stmt := range []string{
			"CREATE EXTENSION hstore",
			"CREATE SCHEMA s_ext_target",
			"CREATE TABLE t_dep (id int)",
			"CREATE INDEX idx_dep ON t_dep (id)",
			"CREATE MATERIALIZED VIEW mv_dep AS SELECT id FROM t_dep",
			"CREATE FUNCTION fn_dep() RETURNS int LANGUAGE sql AS 'SELECT 1'",
			"ALTER INDEX idx_dep DEPENDS ON EXTENSION hstore",
			"ALTER MATERIALIZED VIEW mv_dep DEPENDS ON EXTENSION hstore",
			"ALTER FUNCTION fn_dep() DEPENDS ON EXTENSION hstore",
		} {
			if code := simulationCatalogCode(t, cDep, stmt); code != "0" {
				t.Fatalf("cDep %s: %s", stmt, code)
			}
		}
		cloned := cDep.Clone()
		if code := simulationCatalogCode(t, cloned, "ALTER FUNCTION fn_dep() NO DEPENDS ON EXTENSION hstore;\nDROP EXTENSION hstore"); code != "0" {
			t.Fatalf("cloned DROP EXTENSION: %s", code)
		}
		if len(cloned.userProcs) == 0 || cloned.GetRelation("public", "mv_dep") != nil || cloned.GetSchema("public").Indexes["idx_dep"] != nil {
			t.Fatalf("cloned DROP EXTENSION did not drop only remaining auto-extension objects")
		}
		if code := simulationCatalogCode(t, cDep, "ALTER EXTENSION hstore SET SCHEMA s_ext_target"); code != "0" {
			t.Fatalf("cDep ALTER EXTENSION SET SCHEMA: %s", code)
		}
		if cDep.GetRelation("public", "mv_dep") == nil || cDep.GetSchema("public").Indexes["idx_dep"] == nil {
			t.Fatalf("expected ALTER EXTENSION SET SCHEMA not to relocate auto-extension objects")
		}
		if code := simulationCatalogCode(t, cDep, "DROP EXTENSION hstore"); code != "0" {
			t.Fatalf("cDep DROP EXTENSION: %s", code)
		}
		if cDep.GetRelation("public", "mv_dep") != nil || cDep.GetSchema("public").Indexes["idx_dep"] != nil {
			t.Fatalf("expected original cDep to retain DepAutoExtension across Clone mutation")
		}
	})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := conn.ExecContext(ctx, "DROP SCHEMA IF EXISTS public CASCADE;\nCREATE SCHEMA public;\nRESET default_tablespace;\n"+fixtures[tc.fixture]); err != nil {
				t.Fatalf("build fixture %s: %v", tc.fixture, err)
			}
			_, err := conn.ExecContext(ctx, tc.stmt)
			engineCode := simulationServerCode(t, tc.stmt, err)
			if engineCode != tc.code {
				t.Fatalf("postgres: %s answered %s, want %s", tc.stmt, engineCode, tc.code)
			}

			c := NewWithVersion(PG17)
			if code := simulationCatalogCode(t, c, fixtures[tc.fixture]); code != "0" {
				t.Fatalf("catalog refused fixture %s with %s", tc.fixture, code)
			}
			if code := simulationCatalogCode(t, c, tc.stmt); code != tc.code {
				t.Fatalf("catalog: %s answered %s, want %s", tc.stmt, code, tc.code)
			}
		})
	}
}

// simulationServerCode reads PostgreSQL's answer as a SQLSTATE, "0" when it
// took the statement.
func simulationServerCode(t *testing.T, stmt string, err error) string {
	t.Helper()
	if err == nil {
		return "0"
	}
	var refusal *pgconn.PgError
	if !errors.As(err, &refusal) {
		t.Fatalf("%s: not a PostgreSQL error: %v", stmt, err)
	}
	return refusal.Code
}

// simulationCatalogCode reads the catalog's answer as a SQLSTATE, "0" when it
// took every statement.
func simulationCatalogCode(t *testing.T, c *Catalog, sql string) string {
	t.Helper()
	results, err := c.Exec(sql, nil)
	if err != nil {
		t.Fatalf("Exec(%q): %v", sql, err)
	}
	code := "0"
	for _, result := range results {
		if result.Error == nil {
			continue
		}
		var refusal *Error
		if !errors.As(result.Error, &refusal) {
			t.Fatalf("%s: not a catalog error: %v", sql, result.Error)
		}
		code = refusal.Code
	}
	return code
}
