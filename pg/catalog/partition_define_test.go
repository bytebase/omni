package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestPartitionDefine holds a partitioned table's definition to PostgreSQL
// 12.22's and 18.7's answers (and the DDL corpus's ctp.partition_by and
// ctp.partition_of rows): each key column or expression must be one a
// partition key can read, with a collation its type takes and an operator
// class of the strategy's access method; and what a partitioned table
// cannot have, each release refuses.
func TestPartitionDefine(t *testing.T) {
	const setup = `CREATE TYPE mood AS ENUM ('a', 'b');
CREATE TYPE pair AS (x int, y int);
CREATE DOMAIN dint AS int;
CREATE DOMAIN dpoint AS point;
CREATE TABLE ih (a int);
CREATE TABLE p (a int, k int) PARTITION BY RANGE (k);
CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER s FOREIGN DATA WRAPPER w;`
	const cols = "(a int, b text COLLATE \"C\", c text COLLATE \"POSIX\", pt point, j json, jb jsonb, m mood, pr pair, ar int[], rg int4range, di dint, dp dpoint, u uuid)"
	key := func(by string) string { return "CREATE TABLE t " + cols + " PARTITION BY " + by }
	const ok = "ok"
	tests := []struct {
		name, sql string
		// pg18 and pg12 are each release's SQLSTATE, or ok.
		pg18, pg12 string
	}{
		{name: "system column", sql: key("RANGE (xmin)"), pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "missing column", sql: key("RANGE (z)"), pg18: CodeUndefinedColumn, pg12: CodeUndefinedColumn},
		{name: "too many columns", sql: key("RANGE (" + strings.Repeat("a, ", 32) + "a)"), pg18: CodeTooManyColumns, pg12: CodeTooManyColumns},
		{name: "collation of an integer", sql: key(`RANGE (a COLLATE "C")`), pg18: CodeDatatypeMismatch, pg12: CodeDatatypeMismatch},
		{name: "collation missing", sql: key("RANGE (b COLLATE no_such_collation)"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "collation of text", sql: key(`RANGE (b COLLATE "POSIX")`), pg18: ok, pg12: ok},
		{name: "point without a btree class", sql: key("RANGE (pt)"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "point without a hash class", sql: key("HASH (pt)"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "json without a btree class", sql: key("LIST (j)"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "domain over point", sql: key("LIST (dp)"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "jsonb", sql: key("LIST (jb)"), pg18: ok, pg12: ok},
		{name: "enum", sql: key("RANGE (m)"), pg18: ok, pg12: ok},
		{name: "enum by hash", sql: key("HASH (m)"), pg18: ok, pg12: ok},
		{name: "composite", sql: key("RANGE (pr)"), pg18: ok, pg12: ok},
		{name: "array", sql: key("RANGE (ar)"), pg18: ok, pg12: ok},
		{name: "array by hash", sql: key("HASH (ar)"), pg18: ok, pg12: ok},
		{name: "range", sql: key("LIST (rg)"), pg18: ok, pg12: ok},
		{name: "domain over integer", sql: key("RANGE (di)"), pg18: ok, pg12: ok},
		{name: "uuid by hash", sql: key("HASH (u)"), pg18: ok, pg12: ok},
		{name: "hash class for a range", sql: key("RANGE (a int4_hash_ops)"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "class missing", sql: key("RANGE (a no_such_ops)"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "class missing in pg_catalog", sql: key("RANGE (a pg_catalog.no_such_ops)"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "class schema missing", sql: key("RANGE (a no_such_schema.int4_ops)"), pg18: CodeUndefinedSchema, pg12: CodeUndefinedSchema},
		{name: "class of another type", sql: key("RANGE (a text_ops)"), pg18: CodeDatatypeMismatch, pg12: CodeDatatypeMismatch},
		{name: "hash class", sql: key("HASH (a int4_ops)"), pg18: ok, pg12: ok},
		{name: "pattern class", sql: key("RANGE (b text_pattern_ops)"), pg18: ok, pg12: ok},
		{name: "record expression", sql: key("LIST ((ROW(a, b)))"), pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "constant expression", sql: key("RANGE ((1))"), pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "expression without a collation", sql: key("RANGE ((b || c))"), pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "expression without a collation under COLLATE", sql: key(`RANGE ((b || c) COLLATE "C")`), pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "expression of one collation", sql: key("RANGE ((b || 'x'))"), pg18: ok, pg12: ok},
		{name: "function of a column", sql: key("RANGE ((lower(c)))"), pg18: ok, pg12: ok},
		{name: "cast to text", sql: key("RANGE ((a::text))"), pg18: ok, pg12: ok},
		{name: "same collation twice", sql: key("LIST ((c || c))"), pg18: ok, pg12: ok},
		// assign_collations_walker derives a CASE's collation from its
		// results alone, and passes a conflict up through every collatable
		// node above it until a COLLATE or a type with no collation stops it.
		{name: "CASE argument of another collation", sql: key("RANGE ((CASE b WHEN 'x' THEN c ELSE c END))"), pg18: ok, pg12: ok},
		{name: "CASE argument without a collation", sql: key("RANGE ((CASE b || c WHEN 'x' THEN c ELSE c END))"), pg18: ok, pg12: ok},
		{name: "CASE results without a collation", sql: key("RANGE ((CASE WHEN true THEN b ELSE c END))"), pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "conflict under an operator", sql: key("RANGE (((b || c) || 'x'))"), pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "conflict under a function", sql: key("RANGE ((upper(b || c)))"), pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "conflict in coalesce", sql: key("RANGE ((coalesce(b, c)))"), pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "conflict beside an explicit collation", sql: key(`RANGE (((b || c) || ('x' COLLATE "C")))`), pg18: ok, pg12: ok},
		{name: "conflict under COLLATE", sql: key(`RANGE (((b || c) COLLATE "C"))`), pg18: ok, pg12: ok},
		{name: "conflict through an integer", sql: key("RANGE (((b || c)::int::text))"), pg18: ok, pg12: ok},
		{name: "collated column in parentheses", sql: key(`RANGE ((b COLLATE "POSIX"))`), pg18: ok, pg12: ok},
		{name: "collation of an integer expression", sql: key(`RANGE ((a + 1) COLLATE "C")`), pg18: CodeDatatypeMismatch, pg12: CodeDatatypeMismatch},
		{name: "point in parentheses", sql: key("RANGE ((pt))"), pg18: CodeUndefinedObject, pg12: CodeUndefinedObject},
		{name: "integer expression by hash", sql: key("HASH ((a + 1))"), pg18: ok, pg12: ok},
		{name: "inheritance child", sql: "CREATE TABLE t (a int) INHERITS (ih) PARTITION BY RANGE (a)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "CHECK NO INHERIT", sql: "CREATE TABLE t (a int CHECK (a > 0) NO INHERIT) PARTITION BY RANGE (a)", pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "CHECK NO INHERIT added", sql: "ALTER TABLE p ADD CONSTRAINT pc CHECK (a > 0) NO INHERIT", pg18: CodeInvalidTableDefinition, pg12: CodeInvalidTableDefinition},
		{name: "exclusion constraint", sql: "CREATE TABLE t (a int, EXCLUDE USING btree (a WITH =)) PARTITION BY RANGE (a)", pg18: ok, pg12: CodeFeatureNotSupported},
		{name: "unlogged", sql: "CREATE UNLOGGED TABLE t (a int) PARTITION BY RANGE (a)", pg18: CodeFeatureNotSupported, pg12: ok},
		{name: "access method", sql: "CREATE TABLE t (a int) PARTITION BY RANGE (a) USING heap", pg18: ok, pg12: CodeFeatureNotSupported},
		{name: "storage parameter", sql: "CREATE TABLE t (a int) PARTITION BY RANGE (a) WITH (fillfactor = 70)", pg18: CodeWrongObjectType, pg12: CodeInvalidParameterValue},
		{name: "toast storage parameter", sql: "CREATE TABLE t (a int) PARTITION BY RANGE (a) WITH (toast.autovacuum_enabled = false)", pg18: ok, pg12: ok},
		{name: "unknown toast storage parameter", sql: "CREATE TABLE t (a int) PARTITION BY RANGE (a) WITH (toast.no_such = 1)", pg18: CodeInvalidParameterValue, pg12: CodeInvalidParameterValue},
		{name: "oids off", sql: "CREATE TABLE t (a int) PARTITION BY RANGE (a) WITH (oids = false)", pg18: ok, pg12: ok},
		{name: "oids on", sql: "CREATE TABLE t (a int) WITH (oids = true)", pg18: CodeFeatureNotSupported, pg12: CodeFeatureNotSupported},
		{name: "partition with oids", sql: "CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10) WITH (oids = true)", pg18: CodeFeatureNotSupported, pg12: CodeFeatureNotSupported},
		{name: "foreign table LIKE", sql: "CREATE FOREIGN TABLE ft (LIKE ih) SERVER s", pg18: ok, pg12: CodeFeatureNotSupported},
		{name: "partition column given twice", sql: "CREATE TABLE p1 PARTITION OF p (a NOT NULL, a DEFAULT 1) FOR VALUES FROM (0) TO (10)", pg18: CodeDuplicateColumn, pg12: CodeDuplicateColumn},
		{name: "column given twice", sql: "CREATE TABLE t (a int, a text)", pg18: CodeDuplicateColumn, pg12: CodeDuplicateColumn},
	}
	// Before 16 a partition's default for a generated column becomes its
	// generation expression; 16 refuses it.
	t.Run("partition default of a generated column", func(t *testing.T) {
		const sql = `CREATE TABLE g (a int, b int GENERATED ALWAYS AS (a * 2) STORED, k int) PARTITION BY RANGE (k);
CREATE TABLE g1 PARTITION OF g (b DEFAULT 1) FOR VALUES FROM (0) TO (100);`
		c := NewWithVersion(PG12)
		execSQL(t, c, sql)
		col := c.schemaByName["public"].Relations["g1"].Columns[1]
		if col.Generated != 's' || col.GenerationExpr != "1" {
			t.Errorf("g1.b: generated %q expression %q, want s 1", col.Generated, col.GenerationExpr)
		}
		if got := sqlstate(execSQLErr(NewWithVersion(PG18), sql)); got != CodeInvalidColumnDefinition {
			t.Errorf("18: got %s, want %s", got, CodeInvalidColumnDefinition)
		}
	})

	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				want := tt.pg18
				if v == PG12 {
					want = tt.pg12
				}
				err := execSQLErr(c, tt.sql)
				if want == ok {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				if got := sqlstate(err); got != want {
					t.Fatalf("got %s (%v), want %s", got, err, want)
				}
			})
		}
	}
}

// TestIndexDefaultOpClass holds an index column without an operator class
// to PostgreSQL 12.22's and 18.7's answers: its type must have a default
// class of the index's access method.
func TestIndexDefaultOpClass(t *testing.T) {
	const setup = `CREATE TYPE mood AS ENUM ('a', 'b');
CREATE TABLE x (a int, pt point, j json, jb jsonb, ar int[], rg int4range, tv tsvector, b text, m mood, ip inet, by bytea);`
	for _, tt := range []struct {
		sql, want string
	}{
		{"CREATE INDEX ON x (pt)", CodeUndefinedObject},
		{"CREATE INDEX ON x USING hash (pt)", CodeUndefinedObject},
		{"CREATE INDEX ON x (j)", CodeUndefinedObject},
		{"ALTER TABLE x ADD UNIQUE (a, pt)", CodeUndefinedObject},
		{"ALTER TABLE x ADD PRIMARY KEY (j)", CodeUndefinedObject},
		{"CREATE TABLE y (a int, pt point, UNIQUE (a, pt))", CodeUndefinedObject},
		{"CREATE INDEX ON x USING gist (pt)", ""},
		{"CREATE INDEX ON x USING spgist (pt)", ""},
		{"CREATE INDEX ON x USING gin (jb)", ""},
		{"CREATE INDEX ON x USING gin (ar)", ""},
		{"CREATE INDEX ON x USING gist (rg)", ""},
		{"CREATE INDEX ON x USING gin (tv)", ""},
		{"CREATE INDEX ON x USING gist (tv)", ""},
		{"CREATE INDEX ON x USING brin (a)", ""},
		{"CREATE INDEX ON x USING spgist (b)", ""},
		{"CREATE INDEX ON x USING hash (m)", ""},
		{"CREATE INDEX ON x USING gist (ip inet_ops)", ""},
		{"CREATE INDEX ON x (jb, ar, rg, tv, m, ip, by)", ""},
		{"ALTER TABLE x ADD UNIQUE (jb, ar, rg, m, ip, by)", ""},
	} {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, setup)
			err := execSQLErr(c, tt.sql)
			if got := sqlstate(err); got != tt.want {
				t.Errorf("%d %s: got %q (%v), want %q", v, tt.sql, got, err, tt.want)
			}
		}
	}
}

// TestLikeNoInheritNotNull holds LIKE's copy of a NO INHERIT not-null
// constraint to PostgreSQL 18.7: a partitioned table refuses it, and a
// plain table keeps it NO INHERIT.
func TestLikeNoInheritNotNull(t *testing.T) {
	const setup = "CREATE TABLE src (a int NOT NULL NO INHERIT, k int);"
	c := NewWithVersion(PG18)
	execSQL(t, c, setup)
	if got := sqlstate(execSQLErr(c, "CREATE TABLE t (LIKE src) PARTITION BY RANGE (k)")); got != CodeFeatureNotSupported {
		t.Fatalf("partitioned: got %s, want %s", got, CodeFeatureNotSupported)
	}
	execSQL(t, c, "CREATE TABLE t (LIKE src)")
	rel := c.schemaByName["public"].Relations["t"]
	if !c.isNotNullNoInherit(rel, 1) {
		t.Error("t.a: not-null constraint is not NO INHERIT")
	}
}
