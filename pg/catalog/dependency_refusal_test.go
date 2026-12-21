package catalog

import (
	"errors"
	"fmt"
	"testing"
)

// dependencyCase is a statement run after setup, with the code PostgreSQL 12
// and 18 answer it with, "" when they take it. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
type dependencyCase struct {
	name, setup, sql string
	pg12, pg18       string
}

func runDependencyCases(t *testing.T, base string, tests []dependencyCase) {
	t.Helper()
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			code string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, r.v), func(t *testing.T) {
				c := NewWithVersion(r.v)
				execStatements(t, c, base+tt.setup)
				err := firstExecError(c, tt.sql)
				if r.code == "" {
					if err != nil {
						t.Fatalf("got %v, want success", err)
					}
					return
				}
				var catErr *Error
				if !errors.As(err, &catErr) {
					t.Fatalf("got %v, want %s", err, r.code)
				}
				if catErr.Code != r.code {
					t.Errorf("got %s (%s), want %s", catErr.Code, catErr.Message, r.code)
				}
			})
		}
	}
}

func execStatements(t *testing.T, c *Catalog, sql string) {
	t.Helper()
	if sql == "" {
		return
	}
	if err := firstExecError(c, sql); err != nil {
		t.Fatalf("setup: %v", err)
	}
}

func firstExecError(c *Catalog, sql string) error {
	results, err := c.Exec(sql, nil)
	if err != nil {
		return err
	}
	for _, r := range results {
		if r.Error != nil {
			return r.Error
		}
	}
	return nil
}

// TestRoleConstantRefused holds the stored expressions that refuse a regrole
// constant, which names a role of the cluster no object of a database may
// depend on, and those that take one: a NULL, an array, an I/O conversion,
// a CREATE TABLE AS query, an ALTER TYPE USING expression and a string body.
// A literal a default coerces to regrole is one too.
func TestRoleConstantRefused(t *testing.T) {
	const base = "CREATE TABLE t (a int, r regrole);\n"
	tests := []dependencyCase{
		{name: "generated column", sql: "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (('postgres'::regrole)::oid::int) STORED)", pg12: "0A000", pg18: "0A000"},
		{name: "added generated column", sql: "ALTER TABLE t ADD COLUMN g int GENERATED ALWAYS AS (('postgres'::regrole)::oid::int) STORED", pg12: "0A000", pg18: "0A000"},
		{name: "literal default", sql: "CREATE TABLE u (r regrole DEFAULT 'postgres')", pg12: "0A000", pg18: "0A000"},
		{name: "added literal default", sql: "ALTER TABLE t ADD COLUMN r2 regrole DEFAULT 'postgres'", pg12: "0A000", pg18: "0A000"},
		{name: "NULL default", sql: "CREATE TABLE n (r regrole DEFAULT NULL::regrole)"},
		{name: "NULL column default", sql: "ALTER TABLE t ALTER r SET DEFAULT NULL"},
		{name: "default in a call", sql: "CREATE TABLE dc (r regrole DEFAULT coalesce(NULL, 'postgres'::regrole))", pg12: "0A000", pg18: "0A000"},
		{name: "relabeled CHECK", sql: "CREATE TABLE cr (a int CHECK ('postgres'::regrole::oid <> 0))", pg12: "0A000", pg18: "0A000"},
		{name: "partition key", sql: "CREATE TABLE pk (r regrole) PARTITION BY LIST ((r = 'postgres'::regrole))", pg12: "0A000", pg18: "0A000"},
		{name: "partition bound", setup: "CREATE TABLE pb (r regrole) PARTITION BY LIST (r);", sql: "CREATE TABLE pb1 PARTITION OF pb FOR VALUES IN ('postgres')"},
		{name: "index expression", sql: "CREATE INDEX ON t ((r = 'postgres'::regrole))", pg12: "0A000", pg18: "0A000"},
		{name: "index predicate", sql: "CREATE INDEX ON t (a) WHERE r = 'postgres'::regrole", pg12: "0A000", pg18: "0A000"},
		{name: "exclusion predicate", sql: "ALTER TABLE t ADD EXCLUDE USING btree (a WITH =) WHERE (r = 'postgres'::regrole)", pg12: "0A000", pg18: "0A000"},
		{name: "domain literal default", sql: "CREATE DOMAIN du AS regrole DEFAULT 'postgres'", pg12: "0A000", pg18: "0A000"},
		{name: "domain NULL default", sql: "CREATE DOMAIN dn AS regrole DEFAULT NULL"},
		{name: "domain set literal default", setup: "CREATE DOMAIN du2 AS regrole;", sql: "ALTER DOMAIN du2 SET DEFAULT 'postgres'", pg12: "0A000", pg18: "0A000"},
		{name: "domain CHECK", sql: "CREATE DOMAIN dd AS regrole CHECK (VALUE <> 'postgres'::regrole)", pg12: "0A000", pg18: "0A000"},
		{name: "rule action", sql: "CREATE RULE ra AS ON INSERT TO t DO ALSO SELECT 'postgres'::regrole", pg12: "0A000", pg18: "0A000"},
		{name: "replaced view", setup: "CREATE VIEW v AS SELECT 1::oid AS r;", sql: "CREATE OR REPLACE VIEW v AS SELECT 'postgres'::regrole::oid AS r", pg12: "0A000", pg18: "0A000"},
		{name: "view subquery", sql: "CREATE VIEW v2 AS SELECT (SELECT 'postgres'::regrole) AS r", pg12: "0A000", pg18: "0A000"},
		{name: "view CTE", sql: "CREATE VIEW vc AS WITH x AS (SELECT 'postgres'::regrole AS r) SELECT * FROM x", pg12: "0A000", pg18: "0A000"},
		{name: "view array constant", sql: "CREATE VIEW va AS SELECT '{postgres}'::regrole[] AS r"},
		{name: "view I/O conversion", sql: "CREATE VIEW vt AS SELECT 'postgres'::text::regrole AS r"},
		{name: "matview WITH NO DATA", sql: "CREATE MATERIALIZED VIEW mv AS SELECT 'postgres'::regrole AS r WITH NO DATA", pg12: "0A000", pg18: "0A000"},
		{name: "CREATE TABLE AS", sql: "CREATE TABLE c1 AS SELECT 'postgres'::regrole AS r"},
		{name: "string body", sql: "CREATE FUNCTION fs() RETURNS regrole LANGUAGE sql AS $$SELECT 'postgres'::regrole$$"},
		{name: "replaced literal parameter default", setup: "CREATE FUNCTION fr(x regrole) RETURNS int LANGUAGE sql AS 'SELECT 1';",
			sql: "CREATE OR REPLACE FUNCTION fr(x regrole DEFAULT 'postgres') RETURNS int LANGUAGE sql AS 'SELECT 1'", pg12: "0A000", pg18: "0A000"},
		{name: "procedure literal parameter default", sql: "CREATE PROCEDURE pp(x regrole DEFAULT 'postgres') LANGUAGE sql AS ''", pg12: "0A000", pg18: "0A000"},
		{name: "domain parameter default", setup: "CREATE DOMAIN dr AS regrole;",
			sql: "CREATE FUNCTION fd(x dr DEFAULT 'postgres') RETURNS int LANGUAGE sql AS 'SELECT 1'", pg12: "0A000", pg18: "0A000"},
		{name: "ALTER TYPE USING", sql: "ALTER TABLE t ALTER a TYPE oid USING 'postgres'::regrole::oid"},
	}
	runDependencyCases(t, base, tests)
}

// TestPinnedObjectDrop holds the DROPs of objects initdb made that refuse as
// required by the database system, with or without CASCADE or IF EXISTS,
// and those that name another object: a user's conversion or routine the
// search path reaches first. A DROP of several routines looks each up before
// it refuses one, so a missing one is reported first.
func TestPinnedObjectDrop(t *testing.T) {
	const base = "CREATE FUNCTION f_user() RETURNS int LANGUAGE sql AS 'SELECT 1';\n"
	const userConversion = "CREATE CONVERSION public.koi8_r_to_mic FOR 'KOI8R' TO 'MULE_INTERNAL' FROM koi8r_to_mic;"
	tests := []dependencyCase{
		{name: "conversion", sql: "DROP CONVERSION koi8_r_to_mic", pg12: "2BP01", pg18: "2BP01"},
		{name: "conversion IF EXISTS CASCADE", sql: "DROP CONVERSION IF EXISTS pg_catalog.koi8_r_to_mic CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "conversion behind pg_catalog", setup: userConversion, sql: "DROP CONVERSION koi8_r_to_mic", pg12: "2BP01", pg18: "2BP01"},
		{name: "user conversion first", setup: "SET search_path = public, pg_catalog;" + userConversion, sql: "DROP CONVERSION koi8_r_to_mic"},
		{name: "text search parser", sql: `DROP TEXT SEARCH PARSER "default"`, pg12: "2BP01", pg18: "2BP01"},
		{name: "text search template", sql: "DROP TEXT SEARCH TEMPLATE IF EXISTS simple", pg12: "2BP01", pg18: "2BP01"},
		{name: "text search template CASCADE", sql: "DROP TEXT SEARCH TEMPLATE synonym CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "text search dictionary", sql: "DROP TEXT SEARCH DICTIONARY simple", pg12: "2BP01", pg18: "2BP01"},
		{name: "text search configuration", sql: "DROP TEXT SEARCH CONFIGURATION simple CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "language c", sql: "DROP LANGUAGE c", pg12: "2BP01", pg18: "2BP01"},
		{name: "language internal", sql: "DROP LANGUAGE internal CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "language sql", sql: "DROP LANGUAGE IF EXISTS sql", pg12: "2BP01", pg18: "2BP01"},
		{name: "language plpgsql", sql: "DROP PROCEDURAL LANGUAGE plpgsql CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "cast", sql: "DROP CAST IF EXISTS (int AS bigint)", pg12: "2BP01", pg18: "2BP01"},
		{name: "cast CASCADE", sql: "DROP CAST (int4 AS int8) CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "function without arguments", sql: "DROP FUNCTION now", pg12: "2BP01", pg18: "2BP01"},
		{name: "function IF EXISTS", sql: "DROP FUNCTION IF EXISTS pg_catalog.now()", pg12: "2BP01", pg18: "2BP01"},
		{name: "routine", sql: "DROP ROUTINE now()", pg12: "2BP01", pg18: "2BP01"},
		{name: "function CASCADE", sql: "DROP FUNCTION now() CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "aggregate", sql: "DROP AGGREGATE count(*)", pg12: "2BP01", pg18: "2BP01"},
		{name: "aggregate with an argument", sql: "DROP AGGREGATE sum(int)", pg12: "2BP01", pg18: "2BP01"},
		{name: "qualified function", sql: "DROP FUNCTION pg_catalog.lower(text)", pg12: "2BP01", pg18: "2BP01"},
		{name: "function and user function", sql: "DROP FUNCTION now(), f_user()", pg12: "2BP01", pg18: "2BP01"},
		{name: "function and missing function", sql: "DROP FUNCTION now(), f_missing()", pg12: "42883", pg18: "42883"},
		{name: "missing function IF EXISTS and function", sql: "DROP FUNCTION IF EXISTS f_missing(), now()", pg12: "2BP01", pg18: "2BP01"},
		{name: "function behind pg_catalog", setup: "CREATE FUNCTION public.now() RETURNS int LANGUAGE sql AS 'SELECT 1';",
			sql: "DROP FUNCTION now()", pg12: "2BP01", pg18: "2BP01"},
		{name: "user function first", setup: "CREATE FUNCTION public.now() RETURNS int LANGUAGE sql AS 'SELECT 1'; SET search_path = public, pg_catalog;",
			sql: "DROP FUNCTION now()"},
		{name: "schema pg_catalog", sql: "DROP SCHEMA pg_catalog CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "schema pg_toast", sql: "DROP SCHEMA pg_toast", pg12: "2BP01", pg18: "2BP01"},
		{name: "schema IF EXISTS", sql: "DROP SCHEMA IF EXISTS pg_catalog", pg12: "2BP01", pg18: "2BP01"},
	}
	runDependencyCases(t, base, tests)

	// A refused DROP drops none of the routines it names.
	c := NewWithVersion(PG18)
	execStatements(t, c, base)
	if err := firstExecError(c, "DROP FUNCTION now(), f_user()"); err == nil {
		t.Fatal("DROP FUNCTION now(), f_user() succeeded")
	}
	if err := firstExecError(c, "DROP FUNCTION f_user()"); err != nil {
		t.Errorf("f_user is gone after the refused DROP: %v", err)
	}
}

// TestDependentObjectsBlockDrop holds DROPs and ALTERs that what depends on
// the object refuses: an identity column's sequence, an array or multirange
// type its element or range owns, a composite type a typed table is of, a
// partition a foreign key references through its parent, and an index or
// constraint ALTER COLUMN TYPE would rebuild that a foreign key needs. A
// table CREATE TABLE AS made depends on nothing it read.
func TestDependentObjectsBlockDrop(t *testing.T) {
	const partitions = "CREATE TABLE p (a int PRIMARY KEY) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10);"
	const included = "CREATE TABLE t_ref (a integer, b integer, UNIQUE (a) INCLUDE (b)); CREATE TABLE t_refing (a integer REFERENCES t_ref (a));"
	tests := []dependencyCase{
		{name: "identity sequence CASCADE", setup: "CREATE TABLE ti (a int GENERATED ALWAYS AS IDENTITY);", sql: "DROP SEQUENCE ti_a_seq CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "array type CASCADE", setup: "CREATE TYPE e AS ENUM ('x');", sql: "DROP TYPE _e CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "array type by element", setup: "CREATE TYPE e AS ENUM ('x');", sql: "DROP TYPE e[] CASCADE", pg12: "2BP01", pg18: "2BP01"},
		{name: "typed table", setup: "CREATE TYPE comp AS (x int); CREATE TABLE tt OF comp;", sql: "DROP TYPE comp", pg12: "2BP01", pg18: "2BP01"},
		{name: "typed table CASCADE", setup: "CREATE TYPE comp AS (x int); CREATE TABLE tt OF comp;", sql: "DROP TYPE comp CASCADE"},
		{name: "table no longer typed", setup: "CREATE TYPE comp AS (x int); CREATE TABLE tt OF comp; ALTER TABLE tt NOT OF;", sql: "DROP TYPE comp"},
		{name: "referenced partition", setup: partitions + "CREATE TABLE fk (a int REFERENCES p);", sql: "DROP TABLE p1", pg12: "2BP01", pg18: "2BP01"},
		{name: "referenced partition CASCADE", setup: partitions + "CREATE TABLE fk (a int REFERENCES p);", sql: "DROP TABLE p1 CASCADE"},
		{name: "referenced partition and referencing table", setup: partitions + "CREATE TABLE fk (a int REFERENCES p);", sql: "DROP TABLE p1, fk"},
		{name: "referenced subpartition",
			setup: "CREATE TABLE p (a int PRIMARY KEY) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (a); CREATE TABLE p11 PARTITION OF p1 FOR VALUES FROM (0) TO (5); CREATE TABLE fk (a int REFERENCES p);",
			sql:   "DROP TABLE p11", pg12: "2BP01", pg18: "2BP01"},
		{name: "partition attached after the key",
			setup: "CREATE TABLE p (a int PRIMARY KEY) PARTITION BY RANGE (a); CREATE TABLE fk (a int REFERENCES p); CREATE TABLE p1 (a int PRIMARY KEY); ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (0) TO (10);",
			sql:   "DROP TABLE p1", pg12: "2BP01", pg18: "2BP01"},
		{name: "partition referenced by a partitioned table",
			setup: partitions + "CREATE TABLE fk (a int REFERENCES p) PARTITION BY RANGE (a); CREATE TABLE fk1 PARTITION OF fk FOR VALUES FROM (0) TO (10); DROP TABLE fk1;",
			sql:   "DROP TABLE p1", pg12: "2BP01", pg18: "2BP01"},
		// 12 gives a partition made after a key of its own tree no row of it.
		{name: "partition of a self-referencing table",
			setup: "CREATE TABLE p (a int PRIMARY KEY, b int REFERENCES p) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20);",
			sql:   "DROP TABLE p1", pg18: "2BP01"},
		{name: "rebuilt key with its foreign key", setup: included, sql: "ALTER TABLE t_ref ALTER b TYPE bigint, ALTER a TYPE bigint"},
		{name: "rebuilt key of a self-referencing table",
			setup: "CREATE TABLE s (a int, b int, UNIQUE (a) INCLUDE (b), fa int REFERENCES s (a));",
			sql:   "ALTER TABLE s ALTER b TYPE bigint", pg12: "2BP01", pg18: "2BP01"},
		{name: "rebuilt unique index",
			setup: "CREATE TABLE t_ref (a integer, b integer); CREATE UNIQUE INDEX ui ON t_ref (a) INCLUDE (b); CREATE TABLE t_refing (a integer REFERENCES t_ref (a));",
			sql:   "ALTER TABLE t_ref ALTER b TYPE bigint", pg12: "2BP01", pg18: "2BP01"},
		{name: "rebuilt partitioned key",
			setup: "CREATE TABLE t_ref (a integer, b integer, UNIQUE (a) INCLUDE (b)) PARTITION BY RANGE (a); CREATE TABLE t_ref1 PARTITION OF t_ref FOR VALUES FROM (0) TO (10); CREATE TABLE t_refing (a integer REFERENCES t_ref (a));",
			sql:   "ALTER TABLE t_ref ALTER b TYPE bigint", pg12: "2BP01", pg18: "2BP01"},
		{name: "rebuilt key without its foreign key", setup: included + "ALTER TABLE t_refing DROP CONSTRAINT t_refing_a_fkey;", sql: "ALTER TABLE t_ref ALTER b TYPE bigint"},
		{name: "rebuilt key after dropping its foreign key",
			setup: "CREATE TABLE s (a int, b int, UNIQUE (a) INCLUDE (b), fa int CONSTRAINT fk REFERENCES s (a));",
			sql:   "ALTER TABLE s DROP CONSTRAINT fk, ALTER b TYPE bigint"},
		{name: "rebuilt key after dropping its foreign key's column",
			setup: "CREATE TABLE s (a int, b int, UNIQUE (a) INCLUDE (b), fa int CONSTRAINT fk REFERENCES s (a));",
			sql:   "ALTER TABLE s DROP COLUMN fa, ALTER b TYPE bigint"},
		{name: "rebuilt key dropped with its foreign key", setup: included,
			sql: "ALTER TABLE t_ref ALTER b TYPE bigint, DROP CONSTRAINT t_ref_a_b_key CASCADE"},
		{name: "identity sequence a default uses",
			setup: "CREATE TABLE ti (a int GENERATED ALWAYS AS IDENTITY, b int); ALTER TABLE ti ALTER b SET DEFAULT nextval('ti_a_seq');",
			sql:   "ALTER TABLE ti ALTER a DROP IDENTITY IF EXISTS", pg12: "2BP01", pg18: "2BP01"},
		{name: "identity sequence no default uses",
			setup: "CREATE TABLE ti (a int GENERATED ALWAYS AS IDENTITY, b int); ALTER TABLE ti ALTER b SET DEFAULT nextval('ti_a_seq'); ALTER TABLE ti ALTER b DROP DEFAULT;",
			sql:   "ALTER TABLE ti ALTER a DROP IDENTITY"},
		{name: "CREATE TABLE AS source", setup: "CREATE TABLE base (a int); CREATE TABLE c2 AS SELECT a, 'postgres'::regrole AS r FROM base;", sql: "DROP TABLE base"},
		{name: "CREATE TABLE AS collation", setup: `CREATE COLLATION coll FROM "C"; CREATE TABLE c3 AS SELECT 'x'::text COLLATE coll AS a;`, sql: "DROP COLLATION coll", pg12: "2BP01", pg18: "2BP01"},
		{name: "CREATE TABLE AS collation of a dropped source",
			setup: `CREATE COLLATION coll FROM "C"; CREATE TABLE base (a text COLLATE coll); CREATE TABLE c3 AS SELECT a FROM base; DROP TABLE base;`,
			sql:   "DROP COLLATION coll", pg12: "2BP01", pg18: "2BP01"},
		{name: "sequence owned by an identity column", setup: "CREATE TABLE ti (a int GENERATED ALWAYS AS IDENTITY); CREATE SEQUENCE extra OWNED BY ti.a;", sql: "DROP SEQUENCE extra"},
		{name: "table typed again", setup: "CREATE TYPE comp AS (x int); CREATE TYPE comp2 AS (x int); CREATE TABLE tt OF comp; ALTER TABLE tt OF comp2;", sql: "DROP TYPE comp"},
		{name: "table typed again by its new type", setup: "CREATE TYPE comp AS (x int); CREATE TYPE comp2 AS (x int); CREATE TABLE tt OF comp; ALTER TABLE tt OF comp2;", sql: "DROP TYPE comp2", pg12: "2BP01", pg18: "2BP01"},
		{name: "table typed again by the same type", setup: "CREATE TYPE comp AS (x int); CREATE TABLE tt OF comp; ALTER TABLE tt OF comp;", sql: "DROP TYPE comp", pg12: "2BP01", pg18: "2BP01"},
	}
	runDependencyCases(t, "", tests)

	for _, v := range []Version{PG12, PG18} {
		// CASCADE takes the foreign key a partition holds a row of whole.
		c := NewWithVersion(v)
		execStatements(t, c, partitions+"CREATE TABLE fk (a int REFERENCES p); DROP TABLE p1 CASCADE;")
		for _, con := range c.ConstraintsOf(c.GetRelation("", "fk").OID) {
			if con.Type == ConstraintFK {
				t.Errorf("%d: foreign key %s left after DROP TABLE p1 CASCADE", v, con.Name)
			}
		}
		// CASCADE takes a typed table with its type.
		c = NewWithVersion(v)
		execStatements(t, c, "CREATE TYPE comp AS (x int); CREATE TABLE tt OF comp; DROP TYPE comp CASCADE;")
		if c.GetRelation("", "tt") != nil {
			t.Errorf("%d: typed table left after DROP TYPE comp CASCADE", v)
		}
		// CASCADE takes the column of a CREATE TABLE AS table its collation
		// gives the column, and leaves the others.
		c = NewWithVersion(v)
		execStatements(t, c, `CREATE COLLATION coll FROM "C"; CREATE TABLE c3 AS SELECT 'x'::text COLLATE coll AS a, 1 AS b; DROP COLLATION coll CASCADE;`)
		if rel := c.GetRelation("", "c3"); rel == nil || len(rel.Columns) != 1 || rel.Columns[0].Name != "b" {
			t.Errorf("%d: c3 after DROP COLLATION coll CASCADE is %v, want only column b", v, rel)
		}
	}
}

// TestLikeOverGeneratedColumn holds CREATE TABLE ... LIKE ... INHERITS where
// LIKE copies a default or generation expression for a column a parent makes
// generated. LIKE stores it once the table exists, over the inherited
// generation expression, which is internal to its column from PostgreSQL 15:
// 12 to 14 keep the column generated with LIKE's expression. Before 16 LIKE
// may not mark a child column of a generated parent column generated, and a
// child column of a plain parent column may be generated. The DDL corpus's
// ct.create.like_*_inherits_generated and
// ct.create.inherits_generated_plain_parent are these on every release.
func TestLikeOverGeneratedColumn(t *testing.T) {
	const base = "CREATE TABLE gp (a int, c int GENERATED ALWAYS AS (a * 2) STORED); CREATE TABLE src (a int, c int DEFAULT 5); CREATE TABLE gsrc (a int, c int GENERATED ALWAYS AS (a * 3) STORED); CREATE TABLE plain (a int);\n"
	tests := []dependencyCase{
		{name: "LIKE default", sql: "CREATE TABLE ch (LIKE src INCLUDING DEFAULTS) INHERITS (gp)", pg18: "2BP01"},
		{name: "LIKE generation expression", sql: "CREATE TABLE ch (LIKE gsrc INCLUDING GENERATED) INHERITS (gp)", pg12: "42611", pg18: "2BP01"},
		{name: "generated under a plain column", sql: "CREATE TABLE ch (a int GENERATED ALWAYS AS (1) STORED) INHERITS (plain)", pg18: "42611"},
	}
	runDependencyCases(t, base, tests)

	c := NewWithVersion(PG12)
	execStatements(t, c, base+"CREATE TABLE ch (LIKE src INCLUDING DEFAULTS) INHERITS (gp);")
	rel := c.GetRelation("", "ch")
	col := rel.Columns[rel.colByName["c"]]
	if col.Generated != 's' || col.GenerationExpr != "5" {
		t.Errorf("12: column c generated %q as %q, want 's' as \"5\"", col.Generated, col.GenerationExpr)
	}
}
