package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/enginetest/simulate"
	nodes "github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/internal/testcontainer"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// TestSimulation holds the catalog to testdata/simulate.tsv: every table,
// index, view and sequence statement PostgreSQL accepts in the parser's
// compat.tsv, run on each fixture, with what PostgreSQL did and what Exec
// does. An outcome is the SQLSTATE the statement is refused with, or ok: and
// a hash of the DDL that rebuilds what the schema holds afterwards
// (simulationForms).
//
// PostgreSQL's side is on the test's tape, so the test starts no server.
// OMNI_RECORD=1 runs every row on the pinned PostgreSQL again; -update-compat
// commits the rows a catalog fix moved; and -simulate-show=<text> prints both
// schemas of the rows that hold the text.
func TestSimulation(t *testing.T) {
	rows, err := simulate.FromCompat(filepath.Join("..", "parser", "testdata", "compat.tsv"), simulationFixtures, simulated)
	if err != nil {
		t.Fatal(err)
	}
	rows = append(rows, simulationFeatureRows...)
	simulate.Check(t, simulate.Suite{
		Path:     filepath.Join("testdata", "simulate.tsv"),
		Pins:     testcontainer.Pins,
		PinRole:  simulateRole,
		Fixtures: filepath.Join("testdata", "fixtures"),
		Rows:     rows,
		// PostgreSQL makes up names from the ones a statement holds (a_pkey,
		// a_a_seq, a_d_idx1), the same on every run.
		MadeUp: nil,
		Omni:   simulationOmni,
		Engine: simulationEngine,
	})
}

// simulationFixtures are the starting schemas, in testdata/fixtures: one
// table, with a key and an index, under four namings, plus views, materialized
// views, sequences, a partitioned table, foreign keys, enum/domain/composite
// types, functions, triggers, and row-level security policies. A compat.tsv
// statement writes a for every name it holds, so what a statement finds is set
// by what the fixture names a.
var simulationFixtures = []string{
	"one_table@missing", "one_table@table", "one_table@column", "one_table@index",
	"objects@view", "objects@matview", "objects@sequence", "objects@partitioned",
	"objects@fk", "objects@enum", "objects@domain", "objects@composite",
	"objects@function", "objects@trigger", "objects@policy",
}

// simulationFeatureRows are curated rows both DDL suites run, on PostgreSQL
// 17 here and on 18 in TestSimulationPG18: statements the grammar's rows do
// not reach, which hold the catalog to what PostgreSQL checks of them. They
// cover a polymorphic function's result type, settled from a range's
// subtype or a multirange's range; what a rule's WHERE and actions may read
// of its OLD and NEW, and the namespace of an INSERT action's ON CONFLICT
// and RETURNING; VACUUM's and ANALYZE's options, the relations they name
// and ANALYZE's column list; the privileges ALTER DEFAULT PRIVILEGES gives
// an object type; and what PostgreSQL checks of a generated column, STORED
// here and VIRTUAL in pg18FeatureRows: its expression's analysis, that it
// reads no generated column and is immutable once planned, that it is no
// partition key, a typed table's columns, CREATE STATISTICS, and an
// inheritance child's columns against its parents'. A form PostgreSQL 18
// added (ONLY, LARGE OBJECTS) is a syntax error on 17. The forms state no rule and write a range type's
// constructor functions, which the catalog does not make, so a rule or a
// range type either takes is held by TestSimulationCausesOracle instead, as
// is a view calling a variadic function, whose text the catalog writes
// without VARIADIC.
var simulationFeatureRows = []simulate.Generated{
	// lower(anyrange) and upper(anyrange) return the subtype,
	// range_merge(anymultirange) the range, multirange(anyrange) the
	// multirange; a range constructor takes them through implicit casts.
	// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency
	{Fixture: "one_table@missing", Rule: "catalog/polymorphic_range_result", Statement: "CREATE TABLE r (v daterange, m datemultirange); CREATE VIEW rv AS SELECT lower(v) + 1 AS lo, upper(v) - 1 AS hi, tstzrange(lower(v), upper(v)) AS tz, range_merge(m) AS mr, lower(m) AS ml FROM r"},
	{Fixture: "one_table@missing", Rule: "catalog/polymorphic_range_result", Statement: "CREATE TABLE r (v daterange); ALTER TABLE r ALTER COLUMN v TYPE daterange USING daterange(lower(v)::date, upper(v)::date)"},
	{Fixture: "one_table@missing", Rule: "catalog/polymorphic_range_result", Statement: "CREATE TABLE r (v daterange); ALTER TABLE r ALTER COLUMN v TYPE tstzrange USING tstzrange(lower(v), upper(v))"},
	{Fixture: "one_table@missing", Rule: "catalog/polymorphic_range_result", Statement: "CREATE VIEW rv AS SELECT lower(int4range(1, 2)) + 1 AS a, upper(numrange(1, 2)) * 2 AS b, multirange(int8range(1, 2)) AS c, tstzrange(current_date, current_date + 1) AS d"},

	// A rule's action has its OLD and NEW in the namespace whatever the
	// event, and then reads only what the event has (42P17); its WHERE has
	// only those, with their columns. An INSERT action's ON CONFLICT and
	// RETURNING see the target alone, and WITH may refer to neither.
	// pg: src/backend/parser/parse_utilcmd.c — transformRuleStmt
	// pg: src/backend/parser/analyze.c — transformInsertStmt
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON DELETE TO t DO ALSO INSERT INTO log VALUES (new.b, 1)"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO UPDATE log SET c = 1 WHERE b = old.b"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON DELETE TO t DO (DELETE FROM log WHERE b = old.b; INSERT INTO log SELECT * FROM (SELECT new.b, 1) s)"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO INSERT INTO log VALUES (new.b, new.c) ON CONFLICT (b) DO UPDATE SET c = new.c"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO INSERT INTO log VALUES (new.b, new.c) ON CONFLICT (b) DO UPDATE SET c = 1 WHERE new.c > 0"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO INSERT INTO log VALUES (new.b, new.c) ON CONFLICT (b) WHERE new.c > 0 DO NOTHING"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON DELETE TO t DO ALSO INSERT INTO log DEFAULT VALUES RETURNING new.b, new.c, new.d"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON DELETE TO t WHERE new.b > 0 DO ALSO NOTIFY ch"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON UPDATE TO t WHERE c > 0 DO ALSO NOTIFY ch"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO WITH w AS (SELECT new.b) INSERT INTO log SELECT b, 1 FROM w"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t WHERE new.b > 0 DO ALSO INSERT INTO log SELECT 1, 1 UNION SELECT 2, 2"},
	{Fixture: "objects@view", Rule: "catalog/rule_old_new", Statement: "CREATE OR REPLACE RULE \"_RETURN\" AS ON SELECT TO a DO INSTEAD SELECT new.b, new.a, new.d FROM t"},
	// An action's own query holds OLD and NEW, so a FROM item there may not
	// take their names (a DML target may); a nearer query's may.
	// pg: src/backend/parser/parse_relation.c — checkNameSpaceConflicts
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON DELETE TO t DO ALSO SELECT b FROM log AS new"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO INSERT INTO log SELECT b, c FROM log new"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO WITH new AS (SELECT 1 AS b) SELECT * FROM new"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO UPDATE log SET c = 1 FROM log AS old"},
	{Fixture: "one_table@missing", Rule: "catalog/rule_old_new", Statement: "CREATE TABLE log (b int PRIMARY KEY, c int); CREATE RULE r AS ON INSERT TO t DO ALSO SELECT * FROM log JOIN log AS new ON true"},

	// VACUUM and ANALYZE check their options, look up every relation they
	// name, and ANALYZE checks the column list of each it analyzes.
	// pg: src/backend/commands/vacuum.c — ExecVacuum, expand_vacuum_rel
	// pg: src/backend/commands/analyze.c — analyze_rel, do_analyze_rel
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE missing"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE ONLY missing"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE a, public.missing"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE nosuch.a"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE a (z)"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE a (a, A)"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE a (b, d)"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE a_d_idx (z)"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM missing"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM a (d)"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM (ANALYZE) a (z)"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM (ANALYZE, FULL) a (d)"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM (bogus) missing"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "ANALYZE (full) a"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM (analyze maybe) a"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM (FULL, PARALLEL 2) a"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM (FULL, DISABLE_PAGE_SKIPPING) a"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM (ONLY_DATABASE_STATS) a"},
	{Fixture: "one_table@column", Rule: "catalog/vacuum", Statement: "VACUUM (BUFFER_USAGE_LIMIT 10) a"},
	{Fixture: "objects@partitioned", Rule: "catalog/vacuum", Statement: "ANALYZE a (z)"},
	{Fixture: "objects@view", Rule: "catalog/vacuum", Statement: "ANALYZE a (z)"},

	// ALTER DEFAULT PRIVILEGES takes only the privileges an object type has,
	// no column list, no IN SCHEMA for SCHEMAS or LARGE OBJECTS, and no
	// grant option for PUBLIC.
	// pg: src/backend/catalog/aclchk.c — ExecAlterDefaultPrivilegesStmt, SetDefaultACL
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT EXECUTE ON TABLES TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES REVOKE USAGE ON TABLES FROM PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT SELECT ON FUNCTIONS TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT INSERT ON SEQUENCES TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT SELECT ON TYPES TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT SELECT ON SCHEMAS TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT TEMPORARY ON TABLES TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT bogus ON TABLES TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT SELECT (b) ON TABLES TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE ON SCHEMAS TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES IN SCHEMA nosuch GRANT SELECT ON TABLES TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO PUBLIC WITH GRANT OPTION"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT MAINTAIN, TRUNCATE ON TABLES TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES GRANT INSERT ON LARGE OBJECTS TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES REVOKE ALL (b) ON LARGE OBJECTS FROM PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON LARGE OBJECTS TO PUBLIC"},
	{Fixture: "one_table@missing", Rule: "catalog/default_privileges", Statement: "ALTER DEFAULT PRIVILEGES REVOKE SELECT, UPDATE ON LARGE OBJECTS FROM PUBLIC"},
	// A generation expression, STORED or VIRTUAL, reads no generated column
	// and no whole row, and is immutable once planned: inlining a SQL
	// function or folding a constant branch can remove a mutable call, and a
	// cast to the column's type is not checked. ADD COLUMN and SET EXPRESSION
	// check it as CREATE TABLE does.
	// pg: src/backend/catalog/heap.c:3736 (REL_18_7) — cookDefault
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b timestamptz GENERATED ALWAYS AS (now()) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE FUNCTION gf(int) RETURNS int STABLE LANGUAGE plpgsql AS 'begin return $1; end'; CREATE TABLE g (a int, b int GENERATED ALWAYS AS (gf(a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a date, b text GENERATED ALWAYS AS (a::text) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TYPE ge AS ENUM ('x'); CREATE TABLE g (a ge, b text GENERATED ALWAYS AS (a::text) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE FUNCTION gf(int) RETURNS int VOLATILE LANGUAGE sql AS 'select $1'; CREATE TABLE g (a int, b int GENERATED ALWAYS AS (gf(a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b text GENERATED ALWAYS AS (a || 'x') STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (CASE WHEN false THEN random() ELSE a END) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a timestamptz, b text GENERATED ALWAYS AS (a) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "ALTER TABLE t ADD COLUMN g float8 GENERATED ALWAYS AS (random()) STORED"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (a) STORED); ALTER TABLE g ALTER b SET EXPRESSION AS (random())"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (COALESCE(a, random())) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a text, b int GENERATED ALWAYS AS (a::int) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_nested", Statement: "CREATE TABLE g (a int, c int GENERATED ALWAYS AS (b + 1) STORED, b int GENERATED ALWAYS AS (a + 1) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_nested", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (b + 1) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_nested", Statement: "CREATE TABLE g (a int, b bool GENERATED ALWAYS AS (g IS NULL) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_nested", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE g ADD COLUMN c int GENERATED ALWAYS AS (b * 2) STORED"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_nested", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (a + 1) STORED, c int GENERATED ALWAYS AS (a + 2) STORED); ALTER TABLE g ALTER c SET EXPRESSION AS (b + 1)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_nested", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gc (d int GENERATED ALWAYS AS (b + 1) STORED) INHERITS (gp)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE FUNCTION gf(int) RETURNS int STABLE LANGUAGE sql AS 'select $1'; CREATE TABLE g (a int, b int GENERATED ALWAYS AS (gf(a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE FUNCTION gf(a int) RETURNS int VOLATILE LANGUAGE sql RETURN a; CREATE TABLE g (a int, b int GENERATED ALWAYS AS (gf(a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE FUNCTION gf(int) RETURNS int VOLATILE SECURITY DEFINER LANGUAGE sql AS 'select $1'; CREATE TABLE g (a int, b int GENERATED ALWAYS AS (gf(a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE FUNCTION gf(int) RETURNS int VOLATILE SET search_path = public LANGUAGE sql AS 'select $1'; CREATE TABLE g (a int, b int GENERATED ALWAYS AS (gf(a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (COALESCE(1, random())) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (COALESCE(NULL, random())) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b bool GENERATED ALWAYS AS (false AND random() > 0.5) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b bool GENERATED ALWAYS AS (random() > 0.5 AND true) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b bool GENERATED ALWAYS AS (random() > 0.5 OR 1 = 1) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (CASE WHEN a = 1 THEN 1 WHEN true THEN 2 ELSE random() END) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (CASE WHEN random() > 0.5 THEN 1 ELSE 1 END) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b timestamptz GENERATED ALWAYS AS (CASE WHEN a > 0 THEN now() ELSE now() END) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a timestamptz, b bool GENERATED ALWAYS AS (ROW(a, 1) < ROW(now(), 2)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a text, b regclass GENERATED ALWAYS AS (a::regclass) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TYPE gty AS (x int); CREATE TABLE g (a gty, b text GENERATED ALWAYS AS (a::text) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TYPE grg AS RANGE (subtype = int4); CREATE TABLE g (a grg, b text GENERATED ALWAYS AS (a::text) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE DOMAIN gdm AS int; CREATE TABLE g (a gdm, b text GENERATED ALWAYS AS (a::text) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE DOMAIN gdm AS int; CREATE TABLE g (a text, b gdm GENERATED ALWAYS AS (a::gdm) STORED)"},
	// A strict call whose argument folds to NULL folds to NULL first.
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + abs(NULL::float8)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + (NULL::float8 + 1)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + COALESCE(NULL::float8, NULL)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + NULLIF(1, 1)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b text GENERATED ALWAYS AS (now()::text || NULL::text) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_immutable", Statement: "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE WHEN a > 0 THEN NULL::float8 END) STORED)"},
	// cookDefault reads a generation expression as EXPR_KIND_GENERATED_COLUMN,
	// in CREATE TABLE as in ADD COLUMN and SET EXPRESSION: what it names must
	// exist, it reads tableoid but no other system column, holds no
	// aggregate, window function, set-returning function or subquery, and is
	// coerced to the column's type as an assignment.
	// pg: src/backend/catalog/heap.c:3717 (REL_18_7) — cookDefault
	// pg: src/backend/parser/parse_relation.c:752 (REL_18_7) — scanNSItemForColumn
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a timestamptz); ALTER TABLE g ADD COLUMN b text GENERATED ALWAYS AS (a) STORED"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a timestamptz, b text GENERATED ALWAYS AS ('x') STORED); ALTER TABLE g ALTER b SET EXPRESSION AS (a)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a text, b int GENERATED ALWAYS AS (a) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (nosuch(a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (zz + 1) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (sum(a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (generate_series(1, a)) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (row_number() OVER ()) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b oid GENERATED ALWAYS AS (tableoid) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b xid GENERATED ALWAYS AS (xmin) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE g ALTER b SET EXPRESSION AS ((SELECT 1))"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int); ALTER TABLE g ADD COLUMN b oid GENERATED ALWAYS AS (tableoid) STORED"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_expression", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE g ALTER b SET EXPRESSION AS (sum(a))"},
	// A generated column is no partition key, named or read by a key
	// expression or the whole row.
	// pg: src/backend/commands/tablecmds.c:20580 (REL_18_7) — ComputePartitionAttrs
	{Fixture: "one_table@missing", Rule: "catalog/generated_partition_key", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE (b)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_partition_key", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE ((b))"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_partition_key", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY HASH ((b * 2))"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_partition_key", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY LIST ((gp IS NULL))"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_partition_key", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE (a); CREATE TABLE gp1 PARTITION OF gp FOR VALUES FROM (1) TO (10) PARTITION BY RANGE (b)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_partition_key", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE (a, b)"},
	// A typed table takes no generated or identity column and no added
	// column, and a partition no identity column.
	// pg: src/backend/parser/parse_utilcmd.c:830 (REL_18_7) — transformColumnDefinition
	// pg: src/backend/commands/tablecmds.c:7773 (REL_18_7) — ATPrepAddColumn
	{Fixture: "one_table@missing", Rule: "catalog/typed_table_columns", Statement: "CREATE TYPE gt AS (x int, y int); CREATE TABLE g OF gt (y WITH OPTIONS GENERATED ALWAYS AS (x + 1) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/typed_table_columns", Statement: "CREATE TYPE gt AS (x int, y int); CREATE TABLE g OF gt (y WITH OPTIONS GENERATED ALWAYS AS IDENTITY)"},
	{Fixture: "one_table@missing", Rule: "catalog/typed_table_columns", Statement: "CREATE TYPE gt AS (x int, y int); CREATE TABLE g OF gt (z WITH OPTIONS GENERATED ALWAYS AS (x + 1) STORED)"},
	{Fixture: "one_table@missing", Rule: "catalog/typed_table_columns", Statement: "CREATE TYPE gt AS (x int, y int); CREATE TABLE g OF gt; ALTER TABLE g ADD COLUMN z int"},
	{Fixture: "one_table@missing", Rule: "catalog/typed_table_columns", Statement: "CREATE TABLE gp (a int, b int) PARTITION BY RANGE (a); CREATE TABLE gp1 PARTITION OF gp (b GENERATED ALWAYS AS IDENTITY) FOR VALUES FROM (1) TO (10)"},
	// CREATE STATISTICS reads one table, and the columns and expressions it
	// is defined on.
	// pg: src/backend/commands/statscmds.c:69 (REL_18_7) — CreateStatistics
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE STATISTICS gs ON a, b FROM g"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON b, zz FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON b, xmin FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON (t IS NULL), b FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON b, c FROM nope"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON b FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON b, b FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs (foo) ON b, c FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON b, c FROM t_d_idx"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON b, c FROM t, t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE TABLE g (a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int); CREATE STATISTICS gs ON a1, a2, a3, a4, a5, a6, a7, a8, a9 FROM g"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON (zz + 1), b FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs (ndistinct) ON (b + c) FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs ON (b + c) FROM t"},
	{Fixture: "one_table@missing", Rule: "catalog/create_statistics", Statement: "CREATE STATISTICS gs (dependencies) ON b, c FROM t"},
	// An inheritance child's column is generated as its parents' are: a
	// column it declares becomes generated, takes no default or identity, and
	// may give its own expression; parents agree on being generated, and two
	// different defaults or expressions need the child's own.
	// pg: src/backend/commands/tablecmds.c:3359 (REL_18_7) — MergeChildAttribute
	// pg: src/backend/commands/tablecmds.c:3438 (REL_18_7) — MergeInheritedAttribute
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gc (b int) INHERITS (gp)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gc (b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (gp)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gc (b int DEFAULT 5) INHERITS (gp)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gc (b int GENERATED ALWAYS AS IDENTITY) INHERITS (gp)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int); CREATE TABLE gc (b int GENERATED ALWAYS AS (a + 1) STORED) INHERITS (gp)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gq (a int, b int); CREATE TABLE gc () INHERITS (gp, gq)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gq (a int, b int DEFAULT 7); CREATE TABLE gc () INHERITS (gp, gq)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gq (a int, b int GENERATED ALWAYS AS (a + 2) STORED); CREATE TABLE gc (b int) INHERITS (gp, gq)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gq (a int, b int GENERATED ALWAYS AS (a + 2) STORED); CREATE TABLE gc (b int GENERATED ALWAYS AS (a + 3) STORED) INHERITS (gp, gq)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gc (b int NOT NULL) INHERITS (gp)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int DEFAULT 1); CREATE TABLE gq (a int DEFAULT 2); CREATE TABLE gc (a int) INHERITS (gp, gq)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int DEFAULT 1); CREATE TABLE gq (a int DEFAULT 2); CREATE TABLE gc (a int DEFAULT 3) INHERITS (gp, gq)"},
	{Fixture: "one_table@missing", Rule: "catalog/generated_inheritance", Statement: "CREATE TABLE gp (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gq (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE gc () INHERITS (gp, gq)"},
}

// simulatedStatement matches the statements the file holds: DDL on tables,
// indexes, views, materialized views, sequences, types, domains, functions,
// procedures, routines, triggers, policies, and their comments, whose whole
// effect is in the schema a row reads back. Temporary tables are in no schema
// a row reads, so CREATE TEMP and its like are left out; so are schemas, roles,
// and extension-only objects.
var simulatedStatement = regexp.MustCompile(`^(?:` +
	`CREATE (?:UNLOGGED )?TABLE |ALTER TABLE |DROP TABLE |TRUNCATE ` +
	`|CREATE (?:UNIQUE )?INDEX |ALTER INDEX |DROP INDEX ` +
	`|CREATE (?:OR REPLACE )?(?:RECURSIVE )?VIEW |ALTER VIEW |DROP VIEW ` +
	`|CREATE MATERIALIZED VIEW |ALTER MATERIALIZED VIEW |DROP MATERIALIZED VIEW |REFRESH MATERIALIZED VIEW ` +
	`|CREATE (?:UNLOGGED )?SEQUENCE |ALTER SEQUENCE |DROP SEQUENCE ` +
	`|CREATE TYPE |ALTER TYPE |DROP TYPE ` +
	`|CREATE DOMAIN |ALTER DOMAIN |DROP DOMAIN ` +
	`|CREATE (?:OR REPLACE )?(?:FUNCTION|PROCEDURE) |ALTER (?:FUNCTION|PROCEDURE|ROUTINE) |DROP (?:FUNCTION|PROCEDURE|ROUTINE) ` +
	`|CREATE (?:OR REPLACE )?(?:CONSTRAINT )?TRIGGER |ALTER TRIGGER |DROP TRIGGER ` +
	`|CREATE POLICY |ALTER POLICY |DROP POLICY ` +
	`|COMMENT ON (?:TABLE|COLUMN|INDEX|VIEW|MATERIALIZED VIEW|SEQUENCE|TYPE|DOMAIN|FUNCTION|PROCEDURE|ROUTINE|TRIGGER|POLICY|CONSTRAINT) ` +
	`)`)

func simulated(statement string) bool { return simulatedStatement.MatchString(statement) }

// simulationEngine asks PostgreSQL, or the tape. Each row is three requests,
// none of which reads omni: the schema public dropped and built again with
// the fixture, the statement, and after one PostgreSQL took, the schema's
// objects as DDL. The test's database holds nothing else.
func simulationEngine(t testing.TB) func(simulate.Fixture, string) (simulate.Answer, error) {
	return simulationEngineWithRole(simulateRole, simulationFormsQuery)(t)
}

// The pin roles of the suites that read simulationFormsQuery: the default and
// pg18 releases, at the judge revision that reads identity sequence options
// and each generated column's kind.
const (
	simulateRole   = "simulate"
	simulate18Role = "simulate18"
)

func simulationEngineWithQuery(formsQuery string) func(testing.TB) func(simulate.Fixture, string) (simulate.Answer, error) {
	return simulationEngineWithRole(testcontainer.Default, formsQuery)
}

func simulationEngineWithRole(role, formsQuery string) func(testing.TB) func(simulate.Fixture, string) (simulate.Answer, error) {
	return func(t testing.TB) func(simulate.Fixture, string) (simulate.Answer, error) {
		db := testcontainer.OpenRole(t, role)
		ctx := context.Background()
		return func(fx simulate.Fixture, statement string) (simulate.Answer, error) {
			if _, err := db.ExecContext(ctx, "DROP SCHEMA IF EXISTS public CASCADE;\nCREATE SCHEMA public;\n"+fx.SQL); err != nil {
				return simulate.Answer{}, fmt.Errorf("build fixture %s: %w", fx.Name, err)
			}
			if _, err := db.ExecContext(ctx, statement); err != nil {
				var refusal *pgconn.PgError
				if !errors.As(err, &refusal) {
					return simulate.Answer{}, err
				}
				return simulate.Answer{Code: refusal.Code}, nil
			}
			return simulationFormsWithQuery(ctx, db, formsQuery)
		}
	}
}

// querySimulationFormsQuery is the relation/sequence-only schema readout used
// by TestQuerySimulation (so its recorded tape stays unchanged).
const querySimulationFormsQuery = `WITH rel AS (
	SELECT c.oid, c.relname, c.relkind, c.relpersistence, c.relispartition, c.relispopulated, c.relpartbound,
		c.relreplident, c.relrowsecurity, c.relforcerowsecurity,
		coalesce(' WITH (' || array_to_string(c.reloptions, ', ') || ')', '') AS options
	FROM pg_catalog.pg_class c
	WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'v', 'm', 'S')
		AND NOT (c.relkind = 'S' AND EXISTS (SELECT 1 FROM pg_catalog.pg_depend d
			WHERE d.classid = 'pg_catalog.pg_class'::pg_catalog.regclass AND d.objid = c.oid AND d.deptype = 'i'))
), comments AS (
	SELECT r.oid, coalesce((SELECT format(E'COMMENT ON %s %I IS %L;\n',
				CASE r.relkind WHEN 'v' THEN 'VIEW' WHEN 'm' THEN 'MATERIALIZED VIEW' WHEN 'S' THEN 'SEQUENCE' ELSE 'TABLE' END,
				r.relname, pg_catalog.obj_description(r.oid, 'pg_class'))
			WHERE pg_catalog.obj_description(r.oid, 'pg_class') IS NOT NULL), '')
		|| coalesce((SELECT string_agg(format(E'COMMENT ON COLUMN %I.%I IS %L;\n', r.relname, a.attname, pg_catalog.col_description(r.oid, a.attnum)), '' ORDER BY a.attnum)
			FROM pg_catalog.pg_attribute a WHERE a.attrelid = r.oid AND a.attnum > 0 AND NOT a.attisdropped AND pg_catalog.col_description(r.oid, a.attnum) IS NOT NULL), '')
		|| coalesce((SELECT string_agg(format(E'COMMENT ON INDEX %I IS %L;\n', i.relname, pg_catalog.obj_description(i.oid, 'pg_class')), '' ORDER BY i.relname)
			FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid
			WHERE x.indrelid = r.oid AND pg_catalog.obj_description(i.oid, 'pg_class') IS NOT NULL), '') AS text
	FROM rel r
), indexes AS (
	SELECT r.oid, coalesce(string_agg(pg_catalog.pg_get_indexdef(x.indexrelid) || E';\n', '' ORDER BY i.relname), '') AS text
	FROM rel r JOIN pg_catalog.pg_index x ON x.indrelid = r.oid JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid
	WHERE NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint k WHERE k.conindid = x.indexrelid AND k.contype IN ('p', 'u', 'x') AND k.conrelid = r.oid)
		AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_inherits h WHERE h.inhrelid = x.indexrelid)
	GROUP BY r.oid
)
SELECT kind, relname, text FROM (
	SELECT 'SEQUENCE' AS kind, r.relname, format(E'CREATE %sSEQUENCE %I AS %s INCREMENT BY %s MINVALUE %s MAXVALUE %s START WITH %s CACHE %s%s;\n',
			CASE r.relpersistence WHEN 'u' THEN 'UNLOGGED ' ELSE '' END, r.relname, pg_catalog.format_type(q.seqtypid, NULL),
			q.seqincrement, q.seqmin, q.seqmax, q.seqstart, q.seqcache, CASE WHEN q.seqcycle THEN ' CYCLE' ELSE '' END) || m.text AS text
		FROM rel r JOIN pg_catalog.pg_sequence q ON q.seqrelid = r.oid JOIN comments m ON m.oid = r.oid
		WHERE r.relkind = 'S'
	UNION ALL
	SELECT 'TABLE', r.relname,
		CASE WHEN r.relispartition THEN format(E'CREATE TABLE %I PARTITION OF %I %s', r.relname,
				(SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = r.oid),
				pg_catalog.pg_get_expr(r.relpartbound, r.oid))
			ELSE format('CREATE %sTABLE %I (%s)', CASE r.relpersistence WHEN 'u' THEN 'UNLOGGED ' ELSE '' END, r.relname,
				coalesce((SELECT string_agg(format('%I %s', a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod))
						|| CASE WHEN a.attcollation <> 0 AND a.attcollation <> t.typcollation
							THEN ' COLLATE ' || (SELECT format('%I', l.collname) FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
						|| CASE WHEN a.attgenerated = 's' THEN ' GENERATED ALWAYS AS (' || pg_catalog.pg_get_expr(d.adbin, d.adrelid) || ') STORED'
							WHEN d.adbin IS NOT NULL THEN ' DEFAULT ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid) ELSE '' END
						|| CASE a.attidentity WHEN 'a' THEN ' GENERATED ALWAYS AS IDENTITY' WHEN 'd' THEN ' GENERATED BY DEFAULT AS IDENTITY' ELSE '' END
						|| CASE WHEN a.attnotnull THEN ' NOT NULL' ELSE '' END, ', ' ORDER BY a.attnum)
					FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid = a.atttypid
					LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
					WHERE a.attrelid = r.oid AND a.attnum > 0 AND NOT a.attisdropped AND a.attislocal), ''))
				|| coalesce((SELECT ' INHERITS (' || string_agg(format('%I', p.relname), ', ' ORDER BY h.inhseqno) || ')'
					FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = r.oid), '')
		END
		|| CASE WHEN r.relkind = 'p' THEN ' PARTITION BY ' || pg_catalog.pg_get_partkeydef(r.oid) ELSE '' END
		|| r.options || E';\n'
		|| coalesce((SELECT string_agg(format(E'ALTER TABLE %I ADD CONSTRAINT %I %s;\n', r.relname, k.conname, pg_catalog.pg_get_constraintdef(k.oid)), '' ORDER BY k.conname)
			FROM pg_catalog.pg_constraint k WHERE k.conrelid = r.oid AND k.conislocal AND k.contype IN ('c', 'f', 'p', 'u', 'x')), '')
		|| coalesce(x.text, '')
		|| CASE r.relreplident
			WHEN 'f' THEN format(E'ALTER TABLE %I REPLICA IDENTITY FULL;\n', r.relname)
			WHEN 'n' THEN format(E'ALTER TABLE %I REPLICA IDENTITY NOTHING;\n', r.relname)
			WHEN 'i' THEN coalesce((SELECT format(E'ALTER TABLE %I REPLICA IDENTITY USING INDEX %I;\n', r.relname, i.relname)
				FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid
				WHERE x.indrelid = r.oid AND x.indisreplident), '')
			ELSE '' END
		|| CASE WHEN r.relrowsecurity THEN format(E'ALTER TABLE %I ENABLE ROW LEVEL SECURITY;\n', r.relname) ELSE '' END
		|| CASE WHEN r.relforcerowsecurity THEN format(E'ALTER TABLE %I FORCE ROW LEVEL SECURITY;\n', r.relname) ELSE '' END
		|| m.text
		|| coalesce((SELECT string_agg(format(E'ALTER SEQUENCE %I OWNED BY %I.%I;\n', s.relname, r.relname, a.attname), '' ORDER BY s.relname)
			FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class s ON s.oid = d.objid
			JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
			WHERE d.classid = 'pg_catalog.pg_class'::pg_catalog.regclass AND d.refobjid = r.oid AND d.deptype = 'a' AND s.relkind = 'S'), '')
		FROM rel r JOIN comments m ON m.oid = r.oid LEFT JOIN indexes x ON x.oid = r.oid
		WHERE r.relkind IN ('r', 'p')
	UNION ALL
	SELECT CASE r.relkind WHEN 'v' THEN 'VIEW' ELSE 'MATERIALIZED VIEW' END, r.relname,
		format(E'CREATE %s %I%s AS %s%s;\n', CASE r.relkind WHEN 'v' THEN 'VIEW' ELSE 'MATERIALIZED VIEW' END, r.relname, r.options,
			rtrim(btrim(pg_catalog.pg_get_viewdef(r.oid)), ';'),
			CASE WHEN r.relkind = 'm' AND NOT r.relispopulated THEN ' WITH NO DATA' ELSE '' END)
		|| coalesce(x.text, '') || m.text
		FROM rel r JOIN comments m ON m.oid = r.oid LEFT JOIN indexes x ON x.oid = r.oid
		WHERE r.relkind IN ('v', 'm')
) o ORDER BY relname COLLATE "C", kind`

// simulationFormsQuery writes each object of the schema public as the DDL
// that builds it, statements ending in ";\n", in name order:
//
//   - a sequence, but one an identity column makes, with its options;
//   - a table, unlogged or partitioned, as CREATE TABLE with its local
//     columns (type, collation, default or generation expression and kind,
//     identity with its sequence's options, NOT NULL),
//     parents and partition key, or as a partition of its parent; then its
//     local constraints, the indexes no constraint and no parent index
//     makes, its replica identity and row security, its comments, the
//     sequences its columns own, its triggers, and its policies;
//   - a view or materialized view, with its options, query, indexes, triggers,
//     and comments;
//   - user-defined enum, domain, composite, range, and shell types with their
//     constraints and comments;
//   - user-defined functions and procedures with their comments.
//
// What Diff compares is written, so the catalog is held to all of it.
// Every name is the stored one, quoted as needed. A generated column is
// written with its kind, VIRTUAL (attgenerated 'v', PostgreSQL 18) as well
// as STORED, so it never reads as a column default; pg_dump leaves VIRTUAL
// out as 18's default kind, and the forms state it.
const simulationFormsQuery = `WITH rel AS (
	SELECT c.oid, c.relname, c.relkind, c.relpersistence, c.relispartition, c.relispopulated, c.relpartbound,
		c.relreplident, c.relrowsecurity, c.relforcerowsecurity, c.reltype,
		coalesce(' WITH (' || array_to_string(c.reloptions, ', ') || ')', '') AS options
	FROM pg_catalog.pg_class c
	WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'v', 'm', 'S')
		AND NOT (c.relkind = 'S' AND EXISTS (SELECT 1 FROM pg_catalog.pg_depend d
			WHERE d.classid = 'pg_catalog.pg_class'::pg_catalog.regclass AND d.objid = c.oid AND d.deptype = 'i'))
), comments AS (
	SELECT r.oid, coalesce((SELECT format(E'COMMENT ON %s %I IS %L;\n',
				CASE r.relkind WHEN 'v' THEN 'VIEW' WHEN 'm' THEN 'MATERIALIZED VIEW' WHEN 'S' THEN 'SEQUENCE' ELSE 'TABLE' END,
				r.relname, pg_catalog.obj_description(r.oid, 'pg_class'))
			WHERE pg_catalog.obj_description(r.oid, 'pg_class') IS NOT NULL), '')
		|| coalesce((SELECT string_agg(format(E'COMMENT ON COLUMN %I.%I IS %L;\n', r.relname, a.attname, pg_catalog.col_description(r.oid, a.attnum)), '' ORDER BY a.attnum)
			FROM pg_catalog.pg_attribute a WHERE a.attrelid = r.oid AND a.attnum > 0 AND NOT a.attisdropped AND pg_catalog.col_description(r.oid, a.attnum) IS NOT NULL), '')
		|| coalesce((SELECT string_agg(format(E'COMMENT ON INDEX %I IS %L;\n', i.relname, pg_catalog.obj_description(i.oid, 'pg_class')), '' ORDER BY i.relname)
			FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid
			WHERE x.indrelid = r.oid AND pg_catalog.obj_description(i.oid, 'pg_class') IS NOT NULL), '')
		|| coalesce((SELECT string_agg(format(E'COMMENT ON CONSTRAINT %I ON %I IS %L;\n', k.conname, r.relname, pg_catalog.obj_description(k.oid, 'pg_constraint')), '' ORDER BY k.conname COLLATE "C")
			FROM pg_catalog.pg_constraint k
			WHERE k.conrelid = r.oid AND k.conislocal AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL), '')
		|| coalesce((SELECT format(E'COMMENT ON TYPE %I IS %L;\n', r.relname, pg_catalog.obj_description(r.reltype, 'pg_type'))
			WHERE r.reltype <> 0 AND pg_catalog.obj_description(r.reltype, 'pg_type') IS NOT NULL), '') AS text
	FROM rel r
), indexes AS (
	SELECT r.oid, coalesce(string_agg(pg_catalog.pg_get_indexdef(x.indexrelid) || E';\n', '' ORDER BY i.relname), '') AS text
	FROM rel r JOIN pg_catalog.pg_index x ON x.indrelid = r.oid JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid
	WHERE NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint k WHERE k.conindid = x.indexrelid AND k.contype IN ('p', 'u', 'x') AND k.conrelid = r.oid)
		AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_inherits h WHERE h.inhrelid = x.indexrelid)
	GROUP BY r.oid
), triggers AS (
	SELECT r.oid, coalesce(string_agg(
			pg_catalog.pg_get_triggerdef(tg.oid) || E';\n'
			|| CASE tg.tgenabled
				WHEN 'D' THEN format(E'ALTER TABLE %I DISABLE TRIGGER %I;\n', r.relname, tg.tgname)
				WHEN 'A' THEN format(E'ALTER TABLE %I ENABLE ALWAYS TRIGGER %I;\n', r.relname, tg.tgname)
				WHEN 'R' THEN format(E'ALTER TABLE %I ENABLE REPLICA TRIGGER %I;\n', r.relname, tg.tgname)
				ELSE '' END
			|| coalesce((SELECT format(E'COMMENT ON TRIGGER %I ON %I IS %L;\n', tg.tgname, r.relname, pg_catalog.obj_description(tg.oid, 'pg_trigger'))
				WHERE pg_catalog.obj_description(tg.oid, 'pg_trigger') IS NOT NULL), ''),
			'' ORDER BY tg.tgname COLLATE "C"), '') AS text
	FROM rel r JOIN pg_catalog.pg_trigger tg ON tg.tgrelid = r.oid
	WHERE NOT tg.tgisinternal AND tg.tgparentid = 0
	GROUP BY r.oid
), policies AS (
	SELECT r.oid, coalesce(string_agg(
			format('CREATE POLICY %I ON %I AS %s FOR %s TO %s',
				pol.polname, r.relname,
				CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
				CASE pol.polcmd WHEN 'r' THEN 'SELECT' WHEN 'a' THEN 'INSERT' WHEN 'w' THEN 'UPDATE' WHEN 'd' THEN 'DELETE' ELSE 'ALL' END,
				(SELECT string_agg(CASE WHEN u = 0 THEN 'PUBLIC' ELSE format('%I', (SELECT rolname FROM pg_catalog.pg_roles WHERE oid = u)) END, ', ' ORDER BY ord)
					FROM unnest(pol.polroles) WITH ORDINALITY AS t(u, ord)))
			|| CASE WHEN pol.polqual IS NOT NULL THEN ' USING (' || pg_catalog.pg_get_expr(pol.polqual, pol.polrelid) || ')' ELSE '' END
			|| CASE WHEN pol.polwithcheck IS NOT NULL THEN ' WITH CHECK (' || pg_catalog.pg_get_expr(pol.polwithcheck, pol.polrelid) || ')' ELSE '' END
			|| E';\n'
			|| coalesce((SELECT format(E'COMMENT ON POLICY %I ON %I IS %L;\n', pol.polname, r.relname, pg_catalog.obj_description(pol.oid, 'pg_policy'))
				WHERE pg_catalog.obj_description(pol.oid, 'pg_policy') IS NOT NULL), ''),
			'' ORDER BY pol.polname COLLATE "C"), '') AS text
	FROM rel r JOIN pg_catalog.pg_policy pol ON pol.polrelid = r.oid
	GROUP BY r.oid
)
SELECT kind, relname, text FROM (
	SELECT 'SEQUENCE' AS kind, r.relname, format(E'CREATE %sSEQUENCE %I AS %s INCREMENT BY %s MINVALUE %s MAXVALUE %s START WITH %s CACHE %s%s;\n',
			CASE r.relpersistence WHEN 'u' THEN 'UNLOGGED ' ELSE '' END, r.relname, pg_catalog.format_type(q.seqtypid, NULL),
			q.seqincrement, q.seqmin, q.seqmax, q.seqstart, q.seqcache, CASE WHEN q.seqcycle THEN ' CYCLE' ELSE '' END) || m.text AS text
		FROM rel r JOIN pg_catalog.pg_sequence q ON q.seqrelid = r.oid JOIN comments m ON m.oid = r.oid
		WHERE r.relkind = 'S'
	UNION ALL
	SELECT 'TABLE', r.relname,
		CASE WHEN r.relispartition THEN format(E'CREATE TABLE %I PARTITION OF %I %s', r.relname,
				(SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = r.oid),
				pg_catalog.pg_get_expr(r.relpartbound, r.oid))
			ELSE format('CREATE %sTABLE %I (%s)', CASE r.relpersistence WHEN 'u' THEN 'UNLOGGED ' ELSE '' END, r.relname,
				coalesce((SELECT string_agg(format('%I %s', a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod))
						|| CASE WHEN a.attcollation <> 0 AND a.attcollation <> t.typcollation
							THEN ' COLLATE ' || (SELECT format('%I', l.collname) FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
						|| CASE WHEN a.attgenerated = 's' THEN ' GENERATED ALWAYS AS (' || pg_catalog.pg_get_expr(d.adbin, d.adrelid) || ') STORED'
							WHEN a.attgenerated = 'v' THEN ' GENERATED ALWAYS AS (' || pg_catalog.pg_get_expr(d.adbin, d.adrelid) || ') VIRTUAL'
							WHEN d.adbin IS NOT NULL THEN ' DEFAULT ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid) ELSE '' END
						|| CASE a.attidentity WHEN 'a' THEN ' GENERATED ALWAYS AS IDENTITY' WHEN 'd' THEN ' GENERATED BY DEFAULT AS IDENTITY' ELSE '' END
						|| coalesce((SELECT format(' (INCREMENT BY %s MINVALUE %s MAXVALUE %s START WITH %s CACHE %s%s)',
								q.seqincrement, q.seqmin, q.seqmax, q.seqstart, q.seqcache, CASE WHEN q.seqcycle THEN ' CYCLE' ELSE '' END)
							FROM pg_catalog.pg_depend dp JOIN pg_catalog.pg_sequence q ON q.seqrelid = dp.objid
							WHERE a.attidentity <> '' AND dp.classid = 'pg_catalog.pg_class'::pg_catalog.regclass
								AND dp.refclassid = 'pg_catalog.pg_class'::pg_catalog.regclass
								AND dp.refobjid = a.attrelid AND dp.refobjsubid = a.attnum AND dp.deptype = 'i'), '')
						|| CASE WHEN a.attnotnull THEN ' NOT NULL' ELSE '' END, ', ' ORDER BY a.attnum)
					FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid = a.atttypid
					LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
					WHERE a.attrelid = r.oid AND a.attnum > 0 AND NOT a.attisdropped AND a.attislocal), ''))
				|| coalesce((SELECT ' INHERITS (' || string_agg(format('%I', p.relname), ', ' ORDER BY h.inhseqno) || ')'
					FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = r.oid), '')
		END
		|| CASE WHEN r.relkind = 'p' THEN ' PARTITION BY ' || pg_catalog.pg_get_partkeydef(r.oid) ELSE '' END
		|| r.options || E';\n'
		|| coalesce((SELECT string_agg(format(E'ALTER TABLE %I ADD CONSTRAINT %I %s;\n', r.relname, k.conname, pg_catalog.pg_get_constraintdef(k.oid)), '' ORDER BY k.conname)
			FROM pg_catalog.pg_constraint k WHERE k.conrelid = r.oid AND k.conislocal AND k.contype IN ('c', 'f', 'p', 'u', 'x')), '')
		|| coalesce(x.text, '')
		|| CASE r.relreplident
			WHEN 'f' THEN format(E'ALTER TABLE %I REPLICA IDENTITY FULL;\n', r.relname)
			WHEN 'n' THEN format(E'ALTER TABLE %I REPLICA IDENTITY NOTHING;\n', r.relname)
			WHEN 'i' THEN coalesce((SELECT format(E'ALTER TABLE %I REPLICA IDENTITY USING INDEX %I;\n', r.relname, i.relname)
				FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid
				WHERE x.indrelid = r.oid AND x.indisreplident), '')
			ELSE '' END
		|| CASE WHEN r.relrowsecurity THEN format(E'ALTER TABLE %I ENABLE ROW LEVEL SECURITY;\n', r.relname) ELSE '' END
		|| CASE WHEN r.relforcerowsecurity THEN format(E'ALTER TABLE %I FORCE ROW LEVEL SECURITY;\n', r.relname) ELSE '' END
		|| m.text
		|| coalesce((SELECT string_agg(format(E'ALTER SEQUENCE %I OWNED BY %I.%I;\n', s.relname, r.relname, a.attname), '' ORDER BY s.relname)
			FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class s ON s.oid = d.objid
			JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
			WHERE d.classid = 'pg_catalog.pg_class'::pg_catalog.regclass AND d.refobjid = r.oid AND d.deptype = 'a' AND s.relkind = 'S'), '')
		|| coalesce(tr.text, '')
		|| coalesce(po.text, '')
		FROM rel r JOIN comments m ON m.oid = r.oid LEFT JOIN indexes x ON x.oid = r.oid
			LEFT JOIN triggers tr ON tr.oid = r.oid LEFT JOIN policies po ON po.oid = r.oid
		WHERE r.relkind IN ('r', 'p')
	UNION ALL
	SELECT CASE r.relkind WHEN 'v' THEN 'VIEW' ELSE 'MATERIALIZED VIEW' END, r.relname,
		format(E'CREATE %s %I%s AS %s%s;\n', CASE r.relkind WHEN 'v' THEN 'VIEW' ELSE 'MATERIALIZED VIEW' END, r.relname, r.options,
			rtrim(btrim(pg_catalog.pg_get_viewdef(r.oid)), ';'),
			CASE WHEN r.relkind = 'm' AND NOT r.relispopulated THEN ' WITH NO DATA' ELSE '' END)
		|| coalesce(x.text, '') || m.text || coalesce(tr.text, '')
		FROM rel r JOIN comments m ON m.oid = r.oid LEFT JOIN indexes x ON x.oid = r.oid
			LEFT JOIN triggers tr ON tr.oid = r.oid
		WHERE r.relkind IN ('v', 'm')
	UNION ALL
	SELECT 'TYPE', t.typname,
		format(E'CREATE TYPE %I AS ENUM (%s);\n', t.typname,
			coalesce((SELECT string_agg(format('%L', e.enumlabel), ', ' ORDER BY e.enumsortorder)
				FROM pg_catalog.pg_enum e WHERE e.enumtypid = t.oid), ''))
		|| coalesce((SELECT format(E'COMMENT ON TYPE %I IS %L;\n', t.typname, pg_catalog.obj_description(t.oid, 'pg_type'))
			WHERE pg_catalog.obj_description(t.oid, 'pg_type') IS NOT NULL), '')
		FROM pg_catalog.pg_type t
		WHERE t.typnamespace = 'public'::pg_catalog.regnamespace AND t.typtype = 'e'
	UNION ALL
	SELECT 'DOMAIN', t.typname,
		format('CREATE DOMAIN %I AS %s', t.typname, pg_catalog.format_type(t.typbasetype, t.typtypmod))
		|| CASE WHEN t.typcollation <> 0 AND t.typcollation <> bt.typcollation
			THEN ' COLLATE ' || (SELECT format('%I', l.collname) FROM pg_catalog.pg_collation l WHERE l.oid = t.typcollation) ELSE '' END
		|| CASE WHEN t.typdefaultbin IS NOT NULL THEN ' DEFAULT ' || pg_catalog.pg_get_expr(t.typdefaultbin, 0)
			WHEN t.typdefault IS NOT NULL THEN ' DEFAULT ' || t.typdefault ELSE '' END
		|| CASE WHEN t.typnotnull THEN ' NOT NULL' ELSE '' END
		|| E';\n'
		|| coalesce((SELECT string_agg(format(E'ALTER DOMAIN %I ADD CONSTRAINT %I %s;\n', t.typname, k.conname, pg_catalog.pg_get_constraintdef(k.oid)), '' ORDER BY k.conname COLLATE "C")
			FROM pg_catalog.pg_constraint k WHERE k.contypid = t.oid AND k.contype = 'c'), '')
		|| coalesce((SELECT format(E'COMMENT ON DOMAIN %I IS %L;\n', t.typname, pg_catalog.obj_description(t.oid, 'pg_type'))
			WHERE pg_catalog.obj_description(t.oid, 'pg_type') IS NOT NULL), '')
		|| coalesce((SELECT string_agg(format(E'COMMENT ON CONSTRAINT %I ON DOMAIN %I IS %L;\n', k.conname, t.typname, pg_catalog.obj_description(k.oid, 'pg_constraint')), '' ORDER BY k.conname COLLATE "C")
			FROM pg_catalog.pg_constraint k WHERE k.contypid = t.oid AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL), '')
		FROM pg_catalog.pg_type t JOIN pg_catalog.pg_type bt ON bt.oid = t.typbasetype
		WHERE t.typnamespace = 'public'::pg_catalog.regnamespace AND t.typtype = 'd'
	UNION ALL
	SELECT 'TYPE', c.relname,
		format(E'CREATE TYPE %I AS (%s);\n', c.relname,
			coalesce((SELECT string_agg(format('%I %s', a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod))
					|| CASE WHEN a.attcollation <> 0 AND a.attcollation <> t.typcollation
						THEN ' COLLATE ' || (SELECT format('%I', l.collname) FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END,
					', ' ORDER BY a.attnum)
				FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid = a.atttypid
				WHERE a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped), ''))
		|| coalesce((SELECT format(E'COMMENT ON TYPE %I IS %L;\n', c.relname, pg_catalog.obj_description(c.reltype, 'pg_type'))
			WHERE pg_catalog.obj_description(c.reltype, 'pg_type') IS NOT NULL), '')
		|| coalesce((SELECT string_agg(format(E'COMMENT ON COLUMN %I.%I IS %L;\n', c.relname, a.attname, pg_catalog.col_description(c.oid, a.attnum)), '' ORDER BY a.attnum)
			FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL), '')
		FROM pg_catalog.pg_class c
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'c'
	UNION ALL
	SELECT 'TYPE', t.typname,
		format(E'CREATE TYPE %I AS RANGE (subtype = %s);\n', t.typname, pg_catalog.format_type(rg.rngsubtype, NULL))
		|| coalesce((SELECT format(E'COMMENT ON TYPE %I IS %L;\n', t.typname, pg_catalog.obj_description(t.oid, 'pg_type'))
			WHERE pg_catalog.obj_description(t.oid, 'pg_type') IS NOT NULL), '')
		FROM pg_catalog.pg_type t JOIN pg_catalog.pg_range rg ON rg.rngtypid = t.oid
		WHERE t.typnamespace = 'public'::pg_catalog.regnamespace AND t.typtype = 'r'
	UNION ALL
	SELECT 'TYPE', t.typname,
		format(E'CREATE TYPE %I;\n', t.typname)
		|| coalesce((SELECT format(E'COMMENT ON TYPE %I IS %L;\n', t.typname, pg_catalog.obj_description(t.oid, 'pg_type'))
			WHERE pg_catalog.obj_description(t.oid, 'pg_type') IS NOT NULL), '')
		FROM pg_catalog.pg_type t
		WHERE t.typnamespace = 'public'::pg_catalog.regnamespace AND t.typtype = 'p' AND NOT t.typisdefined
	UNION ALL
	SELECT CASE p.prokind WHEN 'p' THEN 'PROCEDURE' ELSE 'FUNCTION' END,
		p.proname || '(' || pg_catalog.pg_get_function_identity_arguments(p.oid) || ')',
		rtrim(pg_catalog.pg_get_functiondef(p.oid), E' \t\r\n') || E';\n'
		|| coalesce((SELECT format(E'COMMENT ON %s %I(%s) IS %L;\n',
				CASE p.prokind WHEN 'p' THEN 'PROCEDURE' ELSE 'FUNCTION' END,
				p.proname, pg_catalog.pg_get_function_identity_arguments(p.oid),
				pg_catalog.obj_description(p.oid, 'pg_proc'))
			WHERE pg_catalog.obj_description(p.oid, 'pg_proc') IS NOT NULL), '')
		FROM pg_catalog.pg_proc p
		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prokind IN ('f', 'p')
) o ORDER BY relname COLLATE "C", kind`

// simulationFormsWithQuery reads the schema public's objects using formsQuery.
func simulationFormsWithQuery(ctx context.Context, db *sql.DB, formsQuery string) (simulate.Answer, error) {
	rows, err := db.QueryContext(ctx, formsQuery)
	if err != nil {
		return simulate.Answer{}, fmt.Errorf("read the stored schema: %w", err)
	}
	defer rows.Close()
	var forms []simulate.Form
	for rows.Next() {
		var f simulate.Form
		if err := rows.Scan(&f.Kind, &f.Name, &f.Text); err != nil {
			return simulate.Answer{}, err
		}
		forms = append(forms, f)
	}
	return simulate.Answer{Forms: forms}, rows.Err()
}

// simulationOmni runs the row in the catalog. The catalog stores what
// PostgreSQL stores when Diff finds nothing between it and a catalog loaded
// from PostgreSQL's forms: what the forms do not write, such as storage or
// ownership, does not count.
func simulationOmni(fx simulate.Fixture, statement string, engine simulate.Answer) simulate.Omni {
	return simulationOmniWithVersion(PG17)(fx, statement, engine)
}

func simulationOmniWithVersion(v Version) func(simulate.Fixture, string, simulate.Answer) simulate.Omni {
	return func(fx simulate.Fixture, statement string, engine simulate.Answer) simulate.Omni {
		c, err := LoadSQLWithVersion(fx.SQL, v)
		if err != nil {
			panic(fmt.Sprintf("the catalog does not load fixture %s: %v", fx.Name, err))
		}
		results, err := c.Exec(statement, nil)
		var syntax *pgparser.ParseError
		switch {
		case errors.As(err, &syntax):
			code := syntax.Code
			if code == "" {
				code = "42601"
			}
			return simulate.Omni{Code: code, Why: err.Error()}
		case err != nil:
			return simulate.Omni{Code: simulate.NoCode, Why: err.Error()}
		}
		for _, r := range results {
			var refusal *Error
			switch {
			case r.Error == nil:
			case errors.As(r.Error, &refusal) && refusal.Code != "":
				return simulate.Omni{Code: refusal.Code, Why: r.Error.Error()}
			default:
				return simulate.Omni{Code: simulate.NoCode, Why: r.Error.Error()}
			}
		}
		if engine.Refused() {
			return simulate.Omni{}
		}
		want, err := loadFormsWithVersion(engine.Forms, v)
		if err != nil {
			return simulate.Omni{Why: fmt.Sprintf("the catalog does not load what PostgreSQL stores: %v", err)}
		}
		forgetUnreadNotNullAttributes(c)
		diff := Diff(c, want)
		if diff.IsEmpty() {
			return simulate.Omni{Same: true}
		}
		return simulate.Omni{Why: "to store PostgreSQL's schema the catalog would run\n" + GenerateMigration(c, want, diff).SQL()}
	}
}

// forgetUnreadNotNullAttributes clears what the forms do not write of a
// PostgreSQL 18 not-null constraint, its NO INHERIT and its validity: they
// write a column NOT NULL from attnotnull alone.
func forgetUnreadNotNullAttributes(c *Catalog) {
	for _, con := range c.constraints {
		if con != nil && con.Type == ConstraintNotNull {
			con.ConNoInherit, con.Validated = false, true
		}
	}
}

// loadForms builds a catalog from PostgreSQL's forms. The forms are in name
// order, which is not the order they build in: sequences go first, then each
// parsed statement in turn, again and again while one that failed for want of
// another object now runs, as a partition does before its parent.
func loadForms(forms []simulate.Form) (*Catalog, error) {
	return loadFormsWithVersion(forms, PG17)
}

func loadFormsWithVersion(forms []simulate.Form, v Version) (*Catalog, error) {
	c := NewWithVersion(v)
	// A string body may name what is gone, as one PostgreSQL kept after a
	// DROP does; pg_dump restores such a schema with the check off too.
	c.sessionSettings = map[string]string{"check_function_bodies": "off"}
	type parsedStmt struct {
		node nodes.Node
		desc string
	}
	var first, rest []parsedStmt
	for _, f := range forms {
		list, err := pgparser.Parse(f.Text)
		if err != nil {
			return nil, fmt.Errorf("parse %s %s: %w\n%s", f.Kind, f.Name, err, f.Text)
		}
		if list == nil {
			continue
		}
		for _, item := range list.Items {
			stmt := unwrapRawStmt(item)
			if stmt == nil || isDML(stmt) {
				continue
			}
			ps := parsedStmt{node: stmt, desc: fmt.Sprintf("%s %s", f.Kind, f.Name)}
			if f.Kind == "SEQUENCE" {
				first = append(first, ps)
			} else {
				rest = append(rest, ps)
			}
		}
	}
	for _, ps := range first {
		if err := c.ProcessUtility(ps.node); err != nil {
			return nil, fmt.Errorf("%s: %w", ps.desc, err)
		}
	}
	for len(rest) > 0 {
		var failed []parsedStmt
		var last error
		for _, ps := range rest {
			if err := c.ProcessUtility(ps.node); err != nil {
				failed = append(failed, ps)
				last = fmt.Errorf("%s: %w", ps.desc, err)
			}
		}
		if len(failed) == len(rest) {
			return nil, last
		}
		rest = failed
	}
	return c, nil
}
