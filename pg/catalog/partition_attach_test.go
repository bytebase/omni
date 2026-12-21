package catalog

import (
	"fmt"
	"testing"
)

// TestPartitionAttach holds ATTACH and DETACH PARTITION, and a foreign table
// made a partition, to PostgreSQL 12.22's and 18.7's answers (and the DDL
// corpus's at.attach_partition, at.detach_partition and
// ctp.foreign_partition_of rows): the table attached must be one that can be
// a partition, with its parent's columns and CHECK constraints, and the
// indexes, row triggers and foreign keys its parent passes on must be ones
// it can take; DETACH CONCURRENTLY refuses a default partition beside, and a
// partition constraint that would hold a regrole constant.
func TestPartitionAttach(t *testing.T) {
	const setup = `CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER s FOREIGN DATA WRAPPER w;
CREATE FUNCTION f() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NULL; END$$;
CREATE TYPE ty AS (a int, k int);
CREATE TABLE ref (a int PRIMARY KEY);
CREATE TABLE p (a int, k int) PARTITION BY RANGE (k);
CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10);
CREATE TABLE c (a int, k int, CHECK (a > 0)) PARTITION BY RANGE (k);
CREATE TABLE g (a int, k int, d int GENERATED ALWAYS AS (k * 2) STORED) PARTITION BY RANGE (k);
CREATE TABLE rp (a int, k regrole) PARTITION BY LIST (k);
CREATE TABLE x (a int, k int);`
	const ok = "ok"
	const attach = "ALTER TABLE p ATTACH PARTITION x FOR VALUES FROM (10) TO (20)"
	tests := []struct {
		name, sql string
		// pg18 and pg12 are each release's SQLSTATE, or ok. A case of
		// DETACH CONCURRENTLY, which 14 added, runs on 14 and 18 and wants
		// pg18 of both.
		pg18, pg12 string
	}{
		{name: "plain table", sql: attach, pg18: ok, pg12: ok},
		{name: "already a partition", sql: "ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (10) TO (20)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "typed table", sql: "CREATE TABLE y OF ty; ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "inheritance child", sql: "CREATE TABLE y () INHERITS (x); ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "inheritance parent", sql: "CREATE TABLE y () INHERITS (x); " + attach, pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "composite type", sql: "ALTER TABLE p ATTACH PARTITION ty FOR VALUES FROM (10) TO (20)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "identity column", sql: "CREATE TABLE y (a int GENERATED ALWAYS AS IDENTITY, k int); ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: CodeObjectNotInPrerequisiteState, pg12: ok},
		{name: "generated column under a plain one", sql: "CREATE TABLE y (a int GENERATED ALWAYS AS (k * 2) STORED, k int); ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: CodeDatatypeMismatch, pg12: ok},
		{name: "other generation expression", sql: "CREATE TABLE y (a int, k int, d int GENERATED ALWAYS AS (k * 3) STORED); ALTER TABLE g ATTACH PARTITION y FOR VALUES FROM (0) TO (10)", pg18: ok, pg12: CodeDatatypeMismatch},
		{name: "same generation expression", sql: "CREATE TABLE y (a int, k int, d int GENERATED ALWAYS AS (k * 2) STORED); ALTER TABLE g ATTACH PARTITION y FOR VALUES FROM (0) TO (10)", pg18: ok, pg12: ok},
		{name: "transition table trigger", sql: "CREATE TRIGGER t AFTER INSERT ON x REFERENCING NEW TABLE AS n FOR EACH ROW EXECUTE FUNCTION f(); " + attach, pg18: CodeFeatureNotSupported, pg12: CodeFeatureNotSupported},
		{name: "CHECK missing", sql: "ALTER TABLE c ATTACH PARTITION x FOR VALUES FROM (0) TO (10)", pg18: CodeDatatypeMismatch, pg12: CodeDatatypeMismatch},
		{name: "CHECK differing", sql: "ALTER TABLE x ADD CONSTRAINT c_a_check CHECK (a > 1); ALTER TABLE c ATTACH PARTITION x FOR VALUES FROM (0) TO (10)", pg18: CodeDatatypeMismatch, pg12: CodeDatatypeMismatch},
		{name: "CHECK matching", sql: "ALTER TABLE x ADD CONSTRAINT c_a_check CHECK (a > 0); ALTER TABLE c ATTACH PARTITION x FOR VALUES FROM (0) TO (10); ALTER TABLE c DETACH PARTITION x; ALTER TABLE x DROP CONSTRAINT c_a_check", pg18: ok, pg12: ok},
		{name: "CHECK NO INHERIT", sql: "ALTER TABLE x ADD CONSTRAINT c_a_check CHECK (a > 0) NO INHERIT; ALTER TABLE c ATTACH PARTITION x FOR VALUES FROM (0) TO (10)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "CHECK NOT VALID", sql: "ALTER TABLE x ADD CONSTRAINT c_a_check CHECK (a > 0) NOT VALID; ALTER TABLE c ATTACH PARTITION x FOR VALUES FROM (0) TO (10)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "CHECK matching after a rename", sql: "ALTER TABLE c RENAME COLUMN a TO b; CREATE TABLE y (b int, k int, CONSTRAINT c_a_check CHECK (b > 0)); ALTER TABLE c ATTACH PARTITION y FOR VALUES FROM (0) TO (10)", pg18: ok, pg12: ok},
		{name: "CHECK differing after a swap", sql: "CREATE TABLE y (a int, k int, b int, CONSTRAINT c_a_check CHECK (a > 0)); ALTER TABLE y RENAME COLUMN a TO t; ALTER TABLE y RENAME COLUMN b TO a; ALTER TABLE y RENAME COLUMN t TO b; ALTER TABLE c ADD COLUMN b int; ALTER TABLE c ATTACH PARTITION y FOR VALUES FROM (0) TO (10)", pg18: CodeDatatypeMismatch, pg12: CodeDatatypeMismatch},
		{name: "same generation expression after a rename", sql: "ALTER TABLE g RENAME COLUMN k TO kk; CREATE TABLE y (a int, kk int, d int GENERATED ALWAYS AS (kk * 2) STORED); ALTER TABLE g ATTACH PARTITION y FOR VALUES FROM (0) TO (10)", pg18: ok, pg12: ok},
		{name: "whole-row index", sql: "CREATE TABLE q (a int, k int) PARTITION BY RANGE (k); CREATE INDEX qw ON q (((q.*) IS NOT NULL)); ALTER TABLE q ATTACH PARTITION x FOR VALUES FROM (0) TO (10)", pg18: CodeFeatureNotSupported, pg12: CodeFeatureNotSupported},
		{name: "whole-row index predicate", sql: "CREATE TABLE q (a int, k int) PARTITION BY RANGE (k); CREATE INDEX qw ON q (a) WHERE (q.*) IS NOT NULL; ALTER TABLE q ATTACH PARTITION x FOR VALUES FROM (0) TO (10)", pg18: CodeFeatureNotSupported, pg12: CodeFeatureNotSupported},
		{name: "foreign table under a unique index", sql: "CREATE UNIQUE INDEX pu ON p (a, k); CREATE FOREIGN TABLE y (a int, k int) SERVER s; ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "foreign table under an index", sql: "CREATE INDEX pa ON p (a); CREATE FOREIGN TABLE y (a int, k int) SERVER s; ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: ok, pg12: ok},
		{name: "foreign partition of a table with a unique index", sql: "CREATE UNIQUE INDEX pu ON p (a, k); CREATE FOREIGN TABLE y PARTITION OF p FOR VALUES FROM (10) TO (20) SERVER s", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "unique index over a foreign partition", sql: "CREATE FOREIGN TABLE y PARTITION OF p FOR VALUES FROM (10) TO (20) SERVER s; CREATE UNIQUE INDEX pu ON p (a, k)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "unique index passed to a foreign subpartition", sql: "CREATE UNIQUE INDEX pu ON p (a, k); CREATE TABLE y (a int, k int) PARTITION BY LIST (a); CREATE FOREIGN TABLE y1 PARTITION OF y FOR VALUES IN (1) SERVER s; ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "foreign key on a foreign table", sql: "ALTER TABLE p ADD FOREIGN KEY (a) REFERENCES ref; CREATE FOREIGN TABLE y (a int, k int) SERVER s; ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "constraint trigger on a foreign table", sql: "CREATE CONSTRAINT TRIGGER ct AFTER INSERT ON p FOR EACH ROW EXECUTE FUNCTION f(); CREATE FOREIGN TABLE y (a int, k int) SERVER s; ALTER TABLE p ATTACH PARTITION y FOR VALUES FROM (10) TO (20)", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "detach a composite type", sql: "ALTER TABLE p DETACH PARTITION ty", pg18: CodeWrongObjectType, pg12: CodeWrongObjectType},
		{name: "detach concurrently beside a default", sql: "CREATE TABLE pd PARTITION OF p DEFAULT; ALTER TABLE p DETACH PARTITION p1 CONCURRENTLY", pg18: CodeObjectNotInPrerequisiteState},
		{name: "detach concurrently a regrole value", sql: "CREATE TABLE rp1 PARTITION OF rp FOR VALUES IN ('postgres'); ALTER TABLE rp DETACH PARTITION rp1 CONCURRENTLY", pg18: CodeFeatureNotSupported},
		{name: "detach concurrently NULL and a regrole value", sql: "CREATE TABLE rp1 PARTITION OF rp FOR VALUES IN (NULL, 'postgres'); ALTER TABLE rp DETACH PARTITION rp1 CONCURRENTLY", pg18: CodeFeatureNotSupported},
		{name: "detach concurrently two regrole values", sql: "CREATE TABLE rp1 PARTITION OF rp FOR VALUES IN ('postgres', 'pg_monitor'); ALTER TABLE rp DETACH PARTITION rp1 CONCURRENTLY", pg18: ok},
		{name: "detach a regrole value", sql: "CREATE TABLE rp1 PARTITION OF rp FOR VALUES IN ('postgres'); ALTER TABLE rp DETACH PARTITION rp1", pg18: ok, pg12: ok},
	}
	// A refused CREATE INDEX leaves nothing behind: the name it took is
	// free again.
	for _, tt := range []struct{ name, refused, after, code string }{
		{"unique index over a foreign partition", "CREATE FOREIGN TABLE y PARTITION OF p FOR VALUES FROM (10) TO (20) SERVER s; CREATE UNIQUE INDEX pu ON p (a, k)", "DROP FOREIGN TABLE y; CREATE UNIQUE INDEX pu ON p (a, k)", CodeWrongObjectType},
		{"whole-row index over a partition", "CREATE INDEX pw ON p (((p.*) IS NOT NULL))", "CREATE INDEX pw ON p (a)", CodeFeatureNotSupported},
	} {
		t.Run(tt.name+" leaves nothing", func(t *testing.T) {
			c := NewWithVersion(PG18)
			execSQL(t, c, setup)
			if got := sqlstate(execSQLErr(c, tt.refused)); got != tt.code {
				t.Fatalf("got %s, want %s", got, tt.code)
			}
			execSQL(t, c, tt.after)
		})
	}

	for _, tt := range tests {
		versions := []Version{PG12, PG18}
		if tt.pg12 == "" {
			versions = []Version{PG14, PG18}
		}
		for _, v := range versions {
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
