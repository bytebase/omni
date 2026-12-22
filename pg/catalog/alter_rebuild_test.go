package catalog

import (
	"fmt"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// TestAlterTypeRebuild holds ALTER COLUMN TYPE to PostgreSQL 12.22's and
// 18.7's answers (and the DDL corpus's at.alter_column_type rows): the
// indexes and constraints that depend on a changed column are built again,
// as CREATE INDEX and ADD CONSTRAINT build them, on the new type, so a
// definition the new type no longer satisfies refuses the statement, and
// one it still satisfies is taken, whatever clauses it carries.
func TestAlterTypeRebuild(t *testing.T) {
	tests := []struct {
		name, setup, sql, code string
	}{
		{"check calls an aggregate",
			"CREATE FUNCTION f(integer) RETURNS boolean LANGUAGE sql IMMUTABLE AS 'SELECT true'; CREATE AGGREGATE f(text) (sfunc = textcat, stype = text); CREATE TABLE t (a integer, CHECK (f(a)))",
			"ALTER TABLE t ALTER COLUMN a TYPE text", CodeGroupingError},
		{"check calls a set-returning function",
			"CREATE FUNCTION f(integer) RETURNS boolean LANGUAGE sql IMMUTABLE AS 'SELECT true'; CREATE FUNCTION f(text) RETURNS SETOF boolean LANGUAGE sql IMMUTABLE AS 'SELECT true'; CREATE TABLE t (a integer, CHECK (f(a)))",
			"ALTER TABLE t ALTER COLUMN a TYPE text", CodeFeatureNotSupported},
		{"check no longer boolean",
			"CREATE TABLE t (f boolean CHECK (f))",
			"ALTER TABLE t ALTER COLUMN f TYPE integer USING f::integer", CodeDatatypeMismatch},
		{"check operator gone",
			"CREATE TABLE t (a int CHECK (a > 0))",
			"ALTER TABLE t ALTER COLUMN a TYPE text", CodeUndefinedFunction},
		{"check operator gone for an enum constant",
			"CREATE TYPE e AS ENUM ('x', 'y'); CREATE TABLE t (a e CHECK (a <> 'x'))",
			"ALTER TABLE t ALTER COLUMN a TYPE text", CodeUndefinedFunction},
		{"index expression calls a volatile overload",
			"CREATE FUNCTION f(text) RETURNS boolean LANGUAGE sql IMMUTABLE AS 'SELECT true'; CREATE FUNCTION f(character) RETURNS boolean LANGUAGE sql VOLATILE AS 'SELECT random() > 0'; CREATE TABLE t (b text); CREATE INDEX ON t ((f(b)))",
			"ALTER TABLE t ALTER COLUMN b TYPE bpchar", CodeInvalidObjectDefinition},
		{"index expression calls a volatile overload it inlines to a constant",
			"CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT $1'; CREATE FUNCTION f(text) RETURNS int VOLATILE LANGUAGE sql AS 'SELECT 1'; CREATE TABLE t (a int); CREATE INDEX ON t (f(a))",
			"ALTER TABLE t ALTER COLUMN a TYPE text", ""},
		{"index predicate calls an aggregate",
			"CREATE FUNCTION f(integer) RETURNS boolean LANGUAGE sql IMMUTABLE AS 'SELECT true'; CREATE AGGREGATE f(text) (sfunc = textcat, stype = text); CREATE TABLE t (a integer, b text); CREATE INDEX ON t (b) WHERE f(a)",
			"ALTER TABLE t ALTER COLUMN a TYPE text", CodeGroupingError},
		{"index column type without a default operator class",
			"CREATE TABLE t (a integer); CREATE INDEX ON t (a)",
			"ALTER TABLE t ALTER COLUMN a TYPE point USING point(a, a)", CodeUndefinedObject},
		{"index operator class refuses the type",
			"CREATE TABLE t (b text); CREATE INDEX ON t (b text_pattern_ops)",
			"ALTER TABLE t ALTER COLUMN b TYPE bpchar", CodeDatatypeMismatch},
		{"exclusion operator not commutative",
			"CREATE TABLE t (a integer, EXCLUDE USING btree (a WITH =)); CREATE FUNCTION f_eq(regclass, regclass) RETURNS boolean LANGUAGE sql IMMUTABLE AS 'SELECT $1::oid = $2::oid'; CREATE OPERATOR public.= (LEFTARG = regclass, RIGHTARG = regclass, FUNCTION = f_eq)",
			"ALTER TABLE t ALTER COLUMN a TYPE regclass", CodeWrongObjectType},
		{"foreign key columns no longer compare",
			"CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE t (x int REFERENCES r)",
			"ALTER TABLE t ALTER COLUMN x TYPE numeric", CodeDatatypeMismatch},
		{"referenced key no longer compares",
			"CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE t (a int REFERENCES r (a))",
			"ALTER TABLE r ALTER COLUMN a TYPE text", CodeDatatypeMismatch},
		{"inherited NOT VALID check meets the child's valid one",
			"CREATE TABLE p (a int); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY c ADD CONSTRAINT k CHECK (a > 0); ALTER TABLE p ADD CONSTRAINT k CHECK (a > 0) NOT VALID",
			"ALTER TABLE p ALTER COLUMN a TYPE bigint", CodeInvalidObjectDefinition},
		{"typed table's check",
			"CREATE TYPE comp AS (a int); CREATE TABLE tt OF comp (CHECK (a > 0))",
			"ALTER TYPE comp ALTER ATTRIBUTE a TYPE text CASCADE", CodeUndefinedFunction},
		{"check of a table below a typed table",
			"CREATE TYPE comp AS (a int); CREATE TABLE tt OF comp; CREATE TABLE tc (CHECK (a > 0)) INHERITS (tt)",
			"ALTER TYPE comp ALTER ATTRIBUTE a TYPE text CASCADE", CodeUndefinedFunction},
		{"policy reads the column",
			"CREATE TABLE t (a int); CREATE POLICY p ON t USING (a IS NOT NULL)",
			"ALTER TABLE t ALTER COLUMN a TYPE bigint", CodeFeatureNotSupported},

		{"key referenced by a foreign key",
			"CREATE TABLE r (a int PRIMARY KEY, b text); CREATE TABLE t (a int REFERENCES r (a))",
			"ALTER TABLE r ALTER COLUMN a TYPE bigint", ""},
		{"self-referencing foreign key",
			"CREATE TABLE t (a int PRIMARY KEY, b int REFERENCES t (a))",
			"ALTER TABLE t ALTER COLUMN a TYPE bigint, ALTER COLUMN b TYPE bigint", ""},
		{"partitioned table",
			"CREATE TABLE p (k int, a int, b text, PRIMARY KEY (k, a), CHECK (a > 0), UNIQUE (k, b)) PARTITION BY RANGE (k); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20) PARTITION BY LIST (k); CREATE TABLE p21 PARTITION OF p2 FOR VALUES IN (11); CREATE INDEX ON p (b, a) WHERE a > 1; CREATE INDEX p1_local ON p1 (a); CREATE TABLE fkt (x int PRIMARY KEY); ALTER TABLE p ADD COLUMN x int REFERENCES fkt (x)",
			"ALTER TABLE p ALTER COLUMN a TYPE bigint, ALTER COLUMN b TYPE varchar(20), ALTER COLUMN x TYPE bigint", ""},
		{"partitioned table referenced by a foreign key",
			"CREATE TABLE p (k int, a int, PRIMARY KEY (k, a)) PARTITION BY RANGE (k); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE TABLE r (k int, a int, FOREIGN KEY (k, a) REFERENCES p (k, a))",
			"ALTER TABLE p ALTER COLUMN a TYPE bigint", ""},
		{"partition attached with its own index and check",
			"CREATE TABLE p (k int, a int, CHECK (a > 0)) PARTITION BY RANGE (k); CREATE INDEX pa ON p (a); CREATE TABLE p1 (k int, a int, CONSTRAINT p_a_check CHECK (a > 0)); CREATE INDEX p1a ON p1 (a); ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (0) TO (10)",
			"ALTER TABLE p ALTER COLUMN a TYPE bigint", ""},
		{"index on only the partitioned table",
			"CREATE TABLE p (a int, b int) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE INDEX pi ON ONLY p (b)",
			"ALTER TABLE p ALTER COLUMN b TYPE bigint", ""},
		{"inherited and merged checks",
			"CREATE TABLE p (a int CHECK (a > 0), b int); CREATE TABLE c () INHERITS (p); CREATE TABLE c2 (a int CONSTRAINT p_a_check CHECK (a > 0), b int); ALTER TABLE c2 INHERIT p; CREATE TABLE g () INHERITS (c, c2)",
			"ALTER TABLE p ALTER COLUMN a TYPE bigint", ""},
		{"NO INHERIT and NOT VALID checks",
			"CREATE TABLE p (a int, b int); ALTER TABLE p ADD CONSTRAINT c1 CHECK (a > 0) NO INHERIT; ALTER TABLE p ADD CONSTRAINT c2 CHECK (a > 1) NOT VALID; CREATE TABLE c () INHERITS (p)",
			"ALTER TABLE p ALTER COLUMN a TYPE bigint", ""},
		{"key on a parent with children",
			"CREATE TABLE t (a int PRIMARY KEY, b int UNIQUE); CREATE TABLE c () INHERITS (t); CREATE TABLE c2 (a int) INHERITS (t)",
			"ALTER TABLE t ALTER COLUMN a TYPE bigint, ALTER COLUMN b TYPE bigint", ""},
		{"index clauses",
			"CREATE TABLE t (a varchar(10), b text COLLATE \"C\", c int, d int4range); CREATE UNIQUE INDEX i1 ON t (a DESC NULLS LAST, c) INCLUDE (b) WITH (fillfactor = 70) WHERE c > 0; CREATE INDEX i2 ON t (a varchar_pattern_ops); CREATE INDEX i3 ON t (lower(a), (a || b)); CREATE INDEX i4 ON t (b COLLATE \"POSIX\" text_pattern_ops); CREATE INDEX i5 ON t USING gist (d); CREATE INDEX i6 ON t USING hash (a); CREATE INDEX i7 ON t USING brin (c)",
			"ALTER TABLE t ALTER COLUMN a TYPE varchar(20), ALTER COLUMN b TYPE text, ALTER COLUMN c TYPE bigint, ALTER COLUMN d TYPE int4range", ""},
		{"operator classes of a binary-coercible type",
			"CREATE TABLE t (a varchar(10)); CREATE INDEX ON t (a varchar_pattern_ops); CREATE INDEX ON t (a text_pattern_ops)",
			"ALTER TABLE t ALTER COLUMN a TYPE text", ""},
		{"exclusion constraints",
			"CREATE TABLE t (r int4range, a int, b int, EXCLUDE USING gist (r WITH &&), EXCLUDE USING btree (a WITH =) WHERE (b > 0) DEFERRABLE INITIALLY DEFERRED)",
			"ALTER TABLE t ALTER COLUMN r TYPE int8range USING r::text::int8range, ALTER COLUMN a TYPE bigint, ALTER COLUMN b TYPE bigint", ""},
		{"foreign key clauses",
			"CREATE TABLE r (a int, b int, UNIQUE (a, b)); CREATE TABLE t (x int, y int, FOREIGN KEY (x, y) REFERENCES r (a, b) MATCH FULL ON DELETE CASCADE ON UPDATE SET NULL DEFERRABLE INITIALLY DEFERRED NOT VALID)",
			"ALTER TABLE t ALTER COLUMN x TYPE bigint", ""},
		{"checks of a cast type",
			"CREATE TABLE t (a varchar(10) CHECK (a <> ''), b int CHECK (length(a) > b), c smallint CHECK (c > 0::smallint), d numeric(5,2) CHECK (d > 1.5))",
			"ALTER TABLE t ALTER COLUMN a TYPE text, ALTER COLUMN b TYPE bigint, ALTER COLUMN c TYPE int, ALTER COLUMN d TYPE numeric(10,2)", ""},
		{"schema off the search path",
			"CREATE SCHEMA s; CREATE FUNCTION s.f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT $1'; CREATE FUNCTION s.f(bigint) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT 1'; CREATE TABLE s.t (a int CHECK (s.f(a) > 0)); CREATE INDEX ON s.t (s.f(a))",
			"ALTER TABLE s.t ALTER COLUMN a TYPE bigint", ""},
		{"routine the search path no longer finds first",
			"CREATE SCHEMA s; CREATE FUNCTION s.f(integer) RETURNS boolean IMMUTABLE LANGUAGE sql AS 'SELECT true'; CREATE FUNCTION s.f(text) RETURNS boolean IMMUTABLE LANGUAGE sql AS 'SELECT true'; CREATE FUNCTION public.f(integer) RETURNS boolean IMMUTABLE LANGUAGE sql AS 'SELECT true'; CREATE FUNCTION public.f(text) RETURNS integer IMMUTABLE LANGUAGE sql AS 'SELECT 1'; SET search_path = s, public; CREATE TABLE s.t (a integer CHECK (f(a))); CREATE INDEX ON s.t ((f(a))) WHERE f(a); SET search_path = public",
			"ALTER TABLE s.t ALTER COLUMN a TYPE text", ""},
		{"operator class a user class of its name shadows",
			"SET search_path = pg_catalog, public; CREATE OPERATOR CLASS public.array_ops FOR TYPE integer[] USING btree AS OPERATOR 1 < (anyarray, anyarray), OPERATOR 2 <= (anyarray, anyarray), OPERATOR 3 = (anyarray, anyarray), OPERATOR 4 >= (anyarray, anyarray), OPERATOR 5 > (anyarray, anyarray), FUNCTION 1 btarraycmp(anyarray, anyarray); CREATE TABLE public.t (a integer[]); CREATE INDEX ON public.t (a array_ops); SET search_path = public, pg_catalog",
			"ALTER TABLE t ALTER COLUMN a TYPE bigint[]", ""},
		{"quoted names",
			"CREATE SCHEMA \"My S\"; CREATE TABLE \"My S\".\"T t\" (\"A\" int CONSTRAINT \"Ck x\" CHECK (\"A\" > 0), CONSTRAINT \"PK!\" PRIMARY KEY (\"A\")); CREATE INDEX \"Ix Y\" ON \"My S\".\"T t\" ((\"A\" + 1))",
			"ALTER TABLE \"My S\".\"T t\" ALTER COLUMN \"A\" TYPE bigint", ""},
		{"temporary table",
			"CREATE TEMP TABLE tt (a int PRIMARY KEY CHECK (a > 0)); CREATE INDEX ON tt ((a * 2))",
			"ALTER TABLE tt ALTER COLUMN a TYPE bigint", ""},
		{"replica identity and cluster index",
			"CREATE TABLE t (a int NOT NULL, b int); CREATE UNIQUE INDEX ui ON t (a); ALTER TABLE t REPLICA IDENTITY USING INDEX ui; ALTER TABLE t CLUSTER ON ui",
			"ALTER TABLE t ALTER COLUMN a TYPE bigint", ""},
		{"key made from an index",
			"CREATE TABLE t (a int NOT NULL); CREATE UNIQUE INDEX ui ON t (a); ALTER TABLE t ADD CONSTRAINT pk PRIMARY KEY USING INDEX ui",
			"ALTER TABLE t ALTER COLUMN a TYPE bigint", ""},
		{"default tablespace unset for the rebuild",
			"CREATE TABLE t (a int PRIMARY KEY); CREATE INDEX ON t (a); SET default_tablespace = pg_global",
			"ALTER TABLE t ALTER COLUMN a TYPE bigint", ""},
		{"constraint dropped in the same statement",
			"CREATE TABLE t (a int, b int CONSTRAINT c CHECK (a > b))",
			"ALTER TABLE t DROP CONSTRAINT c, ALTER COLUMN a TYPE text", ""},
		{"columns and constraints added in the same statement",
			"CREATE TABLE t (a int CHECK (a > 0))",
			"ALTER TABLE t ADD COLUMN b int, ALTER COLUMN a TYPE bigint, ADD CONSTRAINT c2 CHECK (b > a)", ""},
		{"typed tables",
			"CREATE TYPE comp AS (a int); CREATE TABLE tt OF comp (PRIMARY KEY (a)); CREATE INDEX ON tt ((a + 1)); CREATE TABLE tc () INHERITS (tt); CREATE INDEX ON tc (a)",
			"ALTER TYPE comp ALTER ATTRIBUTE a TYPE bigint CASCADE", ""},
		{"index of an array type",
			"CREATE TABLE t (a int[], j json); CREATE INDEX ON t USING gin (a); CREATE INDEX ON t USING gin ((j::jsonb) jsonb_path_ops)",
			"ALTER TABLE t ALTER COLUMN a TYPE bigint[], ALTER COLUMN j TYPE jsonb", ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, tt.setup)
				err := execSQLErr(c, tt.sql)
				if tt.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, tt.code)
			})
		}
	}
}

// TestAlterTypeRebuildKeepsObjects holds that judging the rebuild leaves
// the catalog's own indexes and constraints as they were, and that a
// refused statement changes nothing.
func TestAlterTypeRebuildKeepsObjects(t *testing.T) {
	c := New()
	execSQL(t, c, "CREATE TABLE t (a int PRIMARY KEY CHECK (a > 0), b int); CREATE INDEX ti ON t ((a + b))")
	rel := c.GetRelation("public", "t")
	consBefore := c.consByRel[rel.OID]
	idxBefore := c.indexesByRel[rel.OID]
	execSQL(t, c, "ALTER TABLE t ALTER COLUMN a TYPE bigint")
	if got := c.consByRel[rel.OID]; len(got) != len(consBefore) || got[0] != consBefore[0] {
		t.Fatalf("constraints changed: %v", got)
	}
	if got := c.indexesByRel[rel.OID]; len(got) != len(idxBefore) || got[0] != idxBefore[0] {
		t.Fatalf("indexes changed: %v", got)
	}
	assertCode(t, execSQLErr(c, "ALTER TABLE t ALTER COLUMN a TYPE text"), CodeUndefinedFunction)
	if col := rel.Columns[rel.colByName["a"]]; col.TypeOID != INT8OID {
		t.Fatalf("refused statement changed the column type to %d", col.TypeOID)
	}
}

// TestAlterTypeRebuildSnapshotObject holds that an object loaded from
// synced metadata that the catalog would not build again even on the table
// as it stands, here an index over a cast the catalog takes for stable,
// refuses no ALTER COLUMN TYPE: the refusal would tell of the catalog's
// reading of the object, not of the statement.
func TestAlterTypeRebuildSnapshotObject(t *testing.T) {
	c, report := loadSnapshot(t, true, &metadata.SchemaMetadata{
		Name: "public",
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "a", Type: "timestamp with time zone", Nullable: true},
				{Name: "b", Type: "integer", Nullable: true},
			},
			Indexes: []*metadata.IndexMetadata{{
				Name:        "t_ab",
				Expressions: []string{"((a)::text)", "b"},
				Definition:  "CREATE INDEX t_ab ON public.t USING btree (((a)::text), b)",
			}},
		}},
	})
	requireCleanReport(t, report)
	if err := execSQLErr(c, "CREATE INDEX t_ab2 ON t ((a::text), b)"); err == nil {
		t.Fatal("CREATE INDEX over a stable cast was taken")
	}
	if err := execSQLErr(c, "ALTER TABLE t ALTER COLUMN b TYPE bigint"); err != nil {
		t.Fatal(err)
	}
}
