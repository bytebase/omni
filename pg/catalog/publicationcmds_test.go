package catalog

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/pg/parser"
)

// TestPublicationChecks holds CREATE and ALTER PUBLICATION to what
// PostgreSQL 12 and 18.7 answered for each statement on the same setup. An
// empty pg12 is a statement written in syntax 15 added (a row filter, a
// column list, TABLES IN SCHEMA), which 12's grammar refuses (42601) and the
// catalog does not: it refuses only the syntax 18 added (pg18_syntax.go).
//
// A check that needs to know which publications exist or what they hold
// is not made, so no statement here depends on one: ALTER PUBLICATION p ADD
// TABLE s.pt WHERE (a > 0) is refused by 18 (22023) because p does not
// publish through the partition root, which the catalog does not keep.
func TestPublicationChecks(t *testing.T) {
	const setup = `
CREATE SCHEMA s;
CREATE TYPE s.mood AS ENUM ('a', 'b');
CREATE TABLE s.t (a integer, b text, m s.mood);
CREATE TABLE s.parent (a integer);
CREATE TABLE s.child () INHERITS (s.parent);
CREATE TABLE s.fparent (a integer);
CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER srv FOREIGN DATA WRAPPER w;
CREATE FOREIGN TABLE s.fchild () INHERITS (s.fparent) SERVER srv;
CREATE UNLOGGED TABLE s.u (a integer);
CREATE VIEW s.v AS SELECT a FROM s.t;
CREATE INDEX t_a ON s.t (a);
CREATE TYPE s.comp AS (x integer);
CREATE SEQUENCE s.seq;
CREATE TABLE s.pt (a integer, k integer) PARTITION BY RANGE (k);
CREATE TABLE s.pt1 PARTITION OF s.pt FOR VALUES FROM (0) TO (10);
CREATE TABLE s.g (a integer, b integer GENERATED ALWAYS AS (a) STORED);
CREATE FUNCTION s.f(integer) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT $1';
CREATE PUBLICATION p;
`
	cases := []struct {
		sql        string
		pg12, pg18 string
	}{
		{"CREATE PUBLICATION p2 FOR TABLE s.t", "ok", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.pt", "0A000", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.pt1", "ok", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.v", "22023", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLE s.seq", "22023", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t_a", "42809", "42809"},
		{"CREATE PUBLICATION p2 FOR TABLE s.comp", "42809", "42809"},
		{"CREATE PUBLICATION p2 FOR TABLE s.u", "22023", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLE pg_catalog.pg_class", "22023", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLE information_schema.sql_features", "ok", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.fparent", "22023", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLE ONLY s.fparent", "ok", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.parent, s.child, s.parent", "ok", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.missing", "42P01", "42P01"},
		{"CREATE PUBLICATION p2 FOR TABLE missing.t", "3F000", "3F000"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WITH (publish = 'insert, merge')", "42601", "42601"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WITH (publish = 'insert,')", "42601", "42601"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WITH (publish = 'insert', publish = 'update')", "42601", "42601"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WITH (publish)", "42601", "42601"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WITH (publish = '')", "ok", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WITH (no_such = 1)", "42601", "42601"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WITH (publish_via_partition_root = true)", "42601", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WITH (publish_generated_columns = stored)", "42601", "ok"},
		{"CREATE PUBLICATION p2 FOR ALL TABLES WITH (publish = 'merge')", "42601", "42601"},
		{"ALTER PUBLICATION p SET (publish = 'insert, merge')", "42601", "42601"},
		{"ALTER PUBLICATION p ADD TABLE s.v", "22023", "22023"},
		{"ALTER PUBLICATION p SET TABLE s.u", "22023", "22023"},
		{"ALTER PUBLICATION p ADD TABLE s.missing", "42P01", "42P01"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (a > random())", "", "0A000"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (s.f(a) > 0)", "", "0A000"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (m = 'a')", "", "0A000"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (a)", "", "42804"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (count(*) > 0)", "", "42803"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (ctid IS NOT NULL)", "", "0A000"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (a > 0 AND b <> '' AND a IN (1, 2))", "", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.pt WHERE (a > 0)", "", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLE s.pt WHERE (a > 0) WITH (publish_via_partition_root = true)", "", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.pt (a)", "", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t (a, a)", "", "42710"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t (missing)", "", "42703"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t (ctid)", "", "42P10"},
		{"CREATE PUBLICATION p2 FOR TABLE s.g (a, b)", "", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t (a), TABLES IN SCHEMA s", "", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (a > 0), TABLES IN SCHEMA s", "", "ok"},
		{"CREATE PUBLICATION p2 FOR TABLE s.t WHERE (a > 0), s.t", "", "42710"},
		{"CREATE PUBLICATION p2 FOR TABLE s.child (a), s.parent", "", "42710"},
		{"CREATE PUBLICATION p2 FOR TABLES IN SCHEMA pg_catalog", "", "22023"},
		{"CREATE PUBLICATION p2 FOR TABLES IN SCHEMA missing", "", "3F000"},
		{"CREATE PUBLICATION p2 FOR TABLES IN SCHEMA information_schema", "", "ok"},
		{"SET search_path = no_such; CREATE PUBLICATION p2 FOR TABLES IN SCHEMA CURRENT_SCHEMA", "", "3F000"},
		{"ALTER PUBLICATION p ADD TABLE s.t WHERE (s.f(a) > 0)", "", "0A000"},
		{"ALTER PUBLICATION p ADD TABLE s.t (a), TABLES IN SCHEMA s", "", "22023"},
		{"ALTER PUBLICATION p ADD TABLES IN SCHEMA pg_catalog", "", "22023"},
		{"ALTER PUBLICATION p SET TABLE s.t (a, a)", "", "42710"},
		{"ALTER PUBLICATION p DROP TABLES IN SCHEMA pg_catalog", "", "42704"},
		{"ALTER PUBLICATION p ADD TABLE s.t; ALTER PUBLICATION p DROP TABLE s.t WHERE (a > 0)", "", "42601"},
		{"ALTER PUBLICATION p ADD TABLE s.t; ALTER PUBLICATION p DROP TABLE s.t (a)", "", "42601"},
		{"ALTER PUBLICATION p ADD TABLE s.t (a); ALTER PUBLICATION p SET TABLE s.t (a, a)", "", "42710"},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range cases {
			want := tc.pg18
			if v == PG12 {
				want = tc.pg12
			}
			if want == "" {
				continue
			}
			c := NewWithVersion(v)
			if _, err := c.Exec(setup, nil); err != nil {
				t.Fatalf("PG %d setup: %v", v, err)
			}
			if got := publicationOutcome(c, tc.sql); got != want {
				t.Errorf("PG %d %s: got %s, want %s", v, tc.sql, got, want)
			}
		}
	}
}

// TestPublicationSetKeepsMember holds PostgreSQL 15 to 17 letting ALTER
// PUBLICATION ... SET TABLE repeat a column of a table the publication
// already holds with the same columns, which it does not validate again; 18
// validates every list. The catalog keeps no publication, so it accepts a
// list whose only fault is a repeat there.
func TestPublicationSetKeepsMember(t *testing.T) {
	const setup = "CREATE TABLE t (a integer); CREATE PUBLICATION p FOR TABLE t (a)"
	for _, tc := range []struct {
		v    Version
		sql  string
		want string
	}{
		{PG15, "ALTER PUBLICATION p SET TABLE t (a, a)", "ok"},
		{PG15, "ALTER PUBLICATION p SET TABLE t (a, a, missing)", "42710"},
		{PG15, "ALTER PUBLICATION p SET TABLE t (missing)", "42703"},
		{PG18, "ALTER PUBLICATION p SET TABLE t (a, a)", "42710"},
	} {
		c := NewWithVersion(tc.v)
		if _, err := c.Exec(setup, nil); err != nil {
			t.Fatalf("PG %d setup: %v", tc.v, err)
		}
		if got := publicationOutcome(c, tc.sql); got != tc.want {
			t.Errorf("PG %d %s: got %s, want %s", tc.v, tc.sql, got, tc.want)
		}
	}
}

// publicationOutcome runs sql and returns "ok" or the SQLSTATE of its first
// error; a syntax error the release's parser reports is 42601.
func publicationOutcome(c *Catalog, sql string) string {
	res, err := c.Exec(sql, nil)
	for _, r := range res {
		if err == nil {
			err = r.Error
		}
	}
	var catErr *Error
	var parseErr *parser.ParseError
	switch {
	case err == nil:
		return "ok"
	case errors.As(err, &catErr):
		return catErr.Code
	case errors.As(err, &parseErr):
		return "42601"
	}
	return err.Error()
}
