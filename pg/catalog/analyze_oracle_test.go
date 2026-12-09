package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// analyzeOracle is a test's connection to PostgreSQL 18, the release
// pg_proc_generated.go is generated from, that the analyzer's results are
// compared with: a replay of its tape, or the pinned pg18 server in a
// recording (pg/internal/testcontainer).
type analyzeOracle struct {
	db      *sql.DB
	ctx     context.Context
	schemas int // the schemas session has made
}

func startAnalyzeOracle(t *testing.T) *analyzeOracle {
	t.Helper()
	return &analyzeOracle{db: testcontainer.OpenRole(t, testcontainer.PG18), ctx: context.Background()}
}

// session opens a connection with its own schema holding setup, first on the
// search path, and drops the schema when the test ends.
func (o *analyzeOracle) session(t *testing.T, setup string) *sql.Conn {
	t.Helper()
	conn, err := o.db.Conn(o.ctx)
	if err != nil {
		t.Fatal(err)
	}
	o.schemas++
	schema := fmt.Sprintf("analyze_%d", o.schemas)
	t.Cleanup(func() {
		_, _ = conn.ExecContext(o.ctx, fmt.Sprintf("DROP SCHEMA %s CASCADE", schema))
		conn.Close()
	})
	if _, err := conn.ExecContext(o.ctx, fmt.Sprintf("CREATE SCHEMA %s; SET search_path TO %s", schema, schema)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(o.ctx, setup); err != nil {
		t.Fatalf("PostgreSQL rejected setup: %v\n%s", err, setup)
	}
	return conn
}

// sqlState returns the SQLSTATE of an error from PostgreSQL or omni, or ""
// for no error.
func sqlState(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	var catErr *Error
	if errors.As(err, &catErr) {
		return catErr.Code
	}
	t.Fatalf("error without SQLSTATE: %v", err)
	return ""
}

const analyzeOracleSchema = `
	CREATE TABLE t (id int, masked text, x text);
	CREATE TABLE u (id int, y text);
	CREATE TABLE w (id int, x text, z int);
	CREATE TABLE p (a int, b text, c int);
	CREATE TABLE q (c int, b text, d int);
	CREATE VIEW cc AS SELECT x COLLATE "C" AS c, y AS d FROM t, u;
	CREATE VIEW cp AS SELECT y COLLATE "POSIX" AS p FROM u;
	CREATE FUNCTION os_sfunc(int, int) RETURNS int LANGUAGE sql AS 'select 1';
	CREATE AGGREGATE my_os(float8 ORDER BY int) (sfunc = os_sfunc, stype = int);
	CREATE FUNCTION two_sfunc(int, int, int) RETURNS int LANGUAGE sql AS 'select 1';
	CREATE AGGREGATE two_arg(int, int) (sfunc = two_sfunc, stype = int);
	CREATE FUNCTION poly_def(a int, b anyelement DEFAULT NULL::int) RETURNS anyelement LANGUAGE sql AS 'select $2';
	CREATE FUNCTION f2(a int, b int DEFAULT 1) RETURNS int LANGUAGE sql AS 'select $1';
	CREATE FUNCTION f3(a int, b int) RETURNS int LANGUAGE sql AS 'select $1';
	CREATE TABLE tt (id text);
	CREATE TABLE b8 (id bigint, q text);
	CREATE TABLE js1 (j json);
	CREATE TABLE js2 (j json);
	CREATE TABLE vc (v varchar);
	CREATE TABLE bx (b box);
	CREATE TABLE v1 (k varchar(10), a int);
	CREATE TABLE v2 (k varchar(10), b int);
	CREATE TABLE v3 (k varchar(20), c int);
`

// variadicOracleSchema holds variadic functions of each kind the parser
// treats apart: an array of a type, anyarray, anycompatiblearray, one after a
// fixed parameter, and a set-returning one; and a table whose columns are
// named by keywords quote_identifier quotes and a name it quotes for its "$".
const variadicOracleSchema = `
	CREATE FUNCTION vf(VARIADIC a int[]) RETURNS int LANGUAGE sql AS 'select 1';
	CREATE FUNCTION fe(VARIADIC anyarray) RETURNS anyelement LANGUAGE sql AS 'select $1[1]';
	CREATE FUNCTION fcv(VARIADIC anycompatiblearray) RETURNS anycompatible LANGUAGE sql AS 'select $1[1]';
	CREATE FUNCTION tv(a int, VARIADIC b text[]) RETURNS int LANGUAGE sql AS 'select 1';
	CREATE FUNCTION srfv(VARIADIC int[]) RETURNS SETOF int LANGUAGE sql AS 'select unnest($1)';
	CREATE TABLE kw ("system_user" int, "a$b" int, "between" int, "left" int, name int);
`

// TestAnalyzeViewsMatchPostgres creates each view in PostgreSQL and in omni
// and compares pg_get_viewdef(v, true) and the view's columns. A case's setup
// runs after analyzeOracleSchema.
func TestAnalyzeViewsMatchPostgres(t *testing.T) {
	o := startAnalyzeOracle(t)
	for _, tc := range []struct{ name, query, setup string }{
		{"agg_filter", `SELECT sum(id) FILTER (WHERE masked = 'a') AS s, count(*) FILTER (WHERE x IS NULL) AS c FROM t`, ""},
		{"agg_order", `SELECT string_agg(x, ',' ORDER BY masked DESC NULLS LAST) AS s, array_agg(DISTINCT x ORDER BY x) AS a FROM t`, ""},
		{"agg_order_nulls_first", `SELECT array_agg(id ORDER BY x NULLS FIRST, masked DESC NULLS FIRST) AS a FROM t`, ""},
		{"agg_order_using", `SELECT array_agg(x ORDER BY masked USING >, id USING <) AS a FROM t`, ""},
		{"agg_order_qualified_op", `SELECT array_agg(x ORDER BY masked USING OPERATOR(pg_catalog.>)) AS a FROM t`, ""},
		{"agg_order_expr", `SELECT string_agg(x, ',' ORDER BY lower(masked), id + 1) AS s FROM t`, ""},
		{"agg_order_filter", `SELECT string_agg(x, ',' ORDER BY masked) FILTER (WHERE id > 0) AS s FROM t`, ""},
		{"within_group", `SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY id) AS p, mode() WITHIN GROUP (ORDER BY x) AS m FROM t`, ""},
		{"within_group_filter", `SELECT percentile_disc(0.5) WITHIN GROUP (ORDER BY x DESC) FILTER (WHERE id > 0) AS p FROM t`, ""},
		{"hypothetical", `SELECT rank(3) WITHIN GROUP (ORDER BY id) AS r FROM t`, ""},
		{"natural", `SELECT * FROM t NATURAL JOIN u`, ""},
		{"natural_two_columns", `SELECT * FROM p NATURAL JOIN q`, ""},
		{"natural_left", `SELECT * FROM t NATURAL LEFT JOIN w`, ""},
		{"natural_right", `SELECT * FROM t NATURAL RIGHT JOIN w`, ""},
		{"natural_full", `SELECT * FROM t NATURAL FULL JOIN w`, ""},
		{"natural_no_common", `SELECT * FROM u NATURAL JOIN (SELECT 1 AS k) s`, ""},
		{"natural_left_no_common", `SELECT * FROM u NATURAL LEFT JOIN (SELECT 1 AS k) s`, ""},
		{"natural_chain", `SELECT * FROM t NATURAL JOIN u NATURAL JOIN w`, ""},
		{"natural_nested", `SELECT * FROM (p NATURAL JOIN q) NATURAL JOIN u`, ""},
		{"natural_columns", `SELECT id, masked, y FROM t NATURAL JOIN u WHERE id > 1`, ""},
		{"natural_then_on", `SELECT masked, y, z FROM t NATURAL JOIN u JOIN w ON y = w.x`, ""},
		{"using_order", `SELECT * FROM p JOIN (SELECT b, d FROM q) s USING (b)`, ""},
		{"using_full", `SELECT * FROM p FULL JOIN q USING (b, c)`, ""},
		{"using_right", `SELECT c, a, d FROM p RIGHT JOIN q USING (c)`, ""},
		{"join_unqualified", `SELECT y, masked FROM t JOIN u ON t.id = u.id`, ""},
		{"using_unqualified", `SELECT y, id FROM t JOIN u USING (id)`, ""},
		{"setop", `SELECT id, x FROM t UNION SELECT id, y FROM u`, ""},
		{"builtin_defaults", `SELECT jsonb_path_exists('{}'::jsonb, '$."a"') AS e, jsonb_set('{}'::jsonb, '{a}', '1') AS s, random_normal() AS r`, ""},
		{"named_args", `SELECT make_interval(days => 1) AS a, jsonb_path_exists('{}'::jsonb, '$."a"', silent => true) AS b, make_interval(1, mins => id) AS c FROM t`, ""},
		{"named_args_reordered", `SELECT jsonb_path_exists(path => '$."a"', target => '{}'::jsonb) AS e`, ""},
		{"user_ordered_set", `SELECT my_os(0.5) WITHIN GROUP (ORDER BY id) AS m FROM t`, ""},
		{"setop_collation_nondefault", `SELECT c FROM cc UNION SELECT d FROM cc`, ""},
		{"setop_collation_default_first", `SELECT d FROM cc UNION SELECT c FROM cc`, ""},
		{"setop_collation_explicit", `SELECT c COLLATE "POSIX" AS c FROM cc UNION SELECT p FROM cp`, ""},
		{"setop_collation_nested", `(SELECT c FROM cc UNION ALL SELECT p FROM cp) UNION ALL SELECT d FROM cc`, ""},
		{"setop_collation_explicit_expr", `SELECT (d COLLATE "C") || '' AS d FROM cc UNION SELECT p FROM cp`, ""},
		{"setop_collation_implicit_expr", `SELECT d || '' AS d FROM cc UNION SELECT p FROM cp`, ""},
		{"natural_coerced", `SELECT * FROM t NATURAL JOIN b8`, ""},
		{"using_coerced_left", `SELECT * FROM t LEFT JOIN b8 USING (id)`, ""},
		{"using_coerced_right", `SELECT * FROM b8 RIGHT JOIN t USING (id)`, ""},
		{"using_coerced_full", `SELECT * FROM t FULL JOIN b8 USING (id)`, ""},
		{"distinct_agg_order", `SELECT array_agg(DISTINCT x ORDER BY x DESC) AS a, array_agg(DISTINCT lower(x) ORDER BY lower(x)) AS l, array_agg(DISTINCT id::text ORDER BY id::text) AS i FROM t`, ""},
		{"distinct_agg_order_coerced", `SELECT string_agg(DISTINCT v, ',' ORDER BY v) AS s FROM vc`, ""},
		{"hypothetical_two_columns", `SELECT rank(1, 'a') WITHIN GROUP (ORDER BY id, x) AS r FROM t`, ""},
		{"hypothetical_coerced", `SELECT rank(1.5) WITHIN GROUP (ORDER BY id) AS r, percent_rank('5') WITHIN GROUP (ORDER BY x) AS p FROM t`, ""},
		{"coldeflist", `SELECT * FROM json_to_record('{"a":1}') AS x(a int, b text)`, ""},
		{"coldeflist_typmod", `SELECT x.a, x.b, x.c FROM json_to_recordset('[]') AS x(a int, b varchar(5), c numeric(10, 2))`, ""},
		{"coldeflist_rows_from", `SELECT * FROM ROWS FROM (json_to_record('{}') AS (a int), generate_series(1, 2)) AS z(a, g)`, ""},
		{"coldeflist_collate", `SELECT * FROM json_to_record('{}') AS x(a text COLLATE "C", b text COLLATE "default", c text COLLATE "POSIX", d int)`, ""},
		{"coldeflist_no_alias", `SELECT a FROM json_to_record('{"a":1}') AS (a int)`, ""},
		{"polymorphic_default", `SELECT poly_def(1) AS r, poly_def(1, 'x'::text) AS s, poly_def(a => 2) AS n`, ""},
		{"full_using_same_typmod", `SELECT * FROM v1 FULL JOIN v2 USING (k)`, ""},
		{"full_using_typmod_differs", `SELECT * FROM v1 FULL JOIN v3 USING (k)`, ""},
		{"inner_using_typmod_differs", `SELECT * FROM v1 JOIN v3 USING (k)`, ""},
		{"coalesce_typmod", `SELECT coalesce(v1.k, v2.k) AS k FROM v1, v2`, ""},
		{"filter_unknown_literal", `SELECT sum(id) FILTER (WHERE 'true') AS s, count(*) FILTER (WHERE NULL) AS c FROM t`, ""},
		{"agg_order_unknown_literal", `SELECT array_agg(1 ORDER BY 'a') AS a FROM t`, ""},
		{"agg_order_matches_arg", `SELECT string_agg(v, ',' ORDER BY v) AS s, string_agg(v, ',' ORDER BY v || '') AS s2, array_agg(id ORDER BY id + 1) AS a FROM vc, t`, ""},
		{"subquery_column_alias", `SELECT s.a, masked FROM (SELECT id, masked FROM t) s(a)`, ""},
		{"subquery_column_alias_star", `SELECT * FROM (SELECT id, masked FROM t) s(a)`, ""},
		{"subquery_column_alias_unchanged", `SELECT id FROM (SELECT id FROM t) s(id)`, ""},
		{"subquery_column_alias_lateral", `SELECT t.id, s.n FROM t, LATERAL (SELECT t.id + 1) s(n)`, ""},
		{"subquery_column_alias_where", `SELECT s.a FROM (SELECT masked FROM t) s(a) WHERE s.a = 'x'`, ""},
		{"table_column_alias", `SELECT a, masked FROM t AS s(a)`, ""},
		{"table_column_alias_star", `SELECT * FROM t AS s(a, b)`, ""},
		{"table_column_alias_unchanged", `SELECT id FROM t AS s(id)`, ""},
		{"table_column_alias_join", `SELECT s.a, u.y FROM t AS s(a) JOIN u ON s.a = u.id`, ""},
		{"table_column_alias_quoted", `SELECT "A b" FROM t AS s("A b")`, ""},
		{"cte_column_alias", `WITH c AS (SELECT id, masked FROM t) SELECT a FROM c AS s(a)`, ""},
		{"cte_column_alias_star", `WITH c AS (SELECT id, masked FROM t) SELECT * FROM c AS s(a)`, ""},
		{"cte_column_alias_own_name", `WITH c AS (SELECT id, masked FROM t) SELECT a FROM c AS c(a)`, ""},
		{"table_column_alias_own_name", `SELECT a FROM t AS t(a)`, ""},
		// A variadic call written without VARIADIC has its trailing
		// arguments gathered into the array and is written as a VARIADIC
		// call (ParseFuncOrColumn, generate_function_name).
		{"variadic_expanded", `SELECT vf(1, 2) AS a, vf(id) AS b, vf(1, id::smallint) AS c, jsonb_extract_path('{}'::jsonb, 'a', x) AS d, tv(1, 'x', x) AS e FROM t`, variadicOracleSchema},
		{"variadic_explicit", `SELECT vf(VARIADIC ARRAY[1, 2]) AS a, jsonb_extract_path('{}'::jsonb, VARIADIC ARRAY['a']) AS b, tv(1, VARIADIC b => ARRAY['x']) AS c, format('%s', VARIADIC ARRAY[id]) AS d FROM t`, variadicOracleSchema},
		{"variadic_any", `SELECT format('%s %s', id, x) AS a, concat(id, x) AS b FROM t`, variadicOracleSchema},
		{"variadic_polymorphic", `SELECT fe(1, 2) AS a, fe(id, id) AS b, fcv(1, 2.5) AS c FROM t`, variadicOracleSchema},
		{"variadic_from", `SELECT * FROM srfv(1, 2)`, variadicOracleSchema},
		{"keyword_column_names", `SELECT "system_user", "a$b", "between", "left", name, kw."system_user" AS su FROM kw`, variadicOracleSchema},
		// A type's name is quoted as quote_identifier quotes it, unless
		// format_type writes it as SQL syntax (json, character varying). The
		// columns are of built-in types, whose OIDs the two share.
		{"quoted_type_names", `SELECT 'a'::"user"::text AS a, 'a'::"MyType"::text AS b, 'a'::"left"::text AS c, 'a'::"system_user"::text AS d, 'x'::"char" AS e, '{}'::json AS f`, `
	CREATE TYPE "user" AS ENUM ('a');
	CREATE TYPE "MyType" AS ENUM ('a');
	CREATE TYPE "left" AS ENUM ('a');
	CREATE TYPE "system_user" AS ENUM ('a');
`},
		// An ORDER BY expression matches the DISTINCT ON one it repeats when
		// the two are equal() whatever their coercions and arrays, the
		// array a variadic call's arguments are gathered into included.
		{"distinct_on_variadic", `SELECT DISTINCT ON (vf(id)) vf(id) AS a FROM t ORDER BY vf(id)`, variadicOracleSchema},
		{"distinct_on_variadic_coerced", `SELECT DISTINCT ON (vf(1, id::smallint), jsonb_extract_path('{}'::jsonb, 'a', x::varchar)) id FROM t ORDER BY vf(1, id::smallint), jsonb_extract_path('{}'::jsonb, 'a', x::varchar)`, variadicOracleSchema},
		{"distinct_on_array_and_coercions", `SELECT DISTINCT ON (ARRAY[t.id], v::text, t.id::text) t.id FROM t, vc ORDER BY ARRAY[t.id], v::text, t.id::text`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ddl := analyzeOracleSchema + tc.setup + "CREATE VIEW v AS " + tc.query + ";"
			conn := o.session(t, ddl)
			var pgDef string
			if err := conn.QueryRowContext(o.ctx, "SELECT pg_get_viewdef('v'::regclass, true)").Scan(&pgDef); err != nil {
				t.Fatal(err)
			}
			rows, err := conn.QueryContext(o.ctx, `SELECT attname, atttypid, atttypmod, attcollation FROM pg_attribute
				WHERE attrelid = 'v'::regclass AND attnum > 0 ORDER BY attnum`)
			if err != nil {
				t.Fatal(err)
			}
			var pgCols []string
			for rows.Next() {
				var name string
				var typ, coll uint32
				var typmod int32
				if err := rows.Scan(&name, &typ, &typmod, &coll); err != nil {
					t.Fatal(err)
				}
				pgCols = append(pgCols, fmt.Sprintf("%s %d(%d) %d", name, typ, typmod, coll))
			}
			rows.Close()

			c := New()
			if _, err := c.Exec(ddl, nil); err != nil {
				t.Fatalf("omni rejected what PostgreSQL accepts: %v", err)
			}
			def, err := c.GetViewDefinition("public", "v", true)
			if err != nil {
				t.Fatal(err)
			}
			if def != pgDef {
				t.Errorf("view definition differs\nomni:\n%s\npostgres:\n%s", def, pgDef)
			}
			_, rel, err := c.findRelation("public", "v")
			if err != nil {
				t.Fatal(err)
			}
			var cols []string
			for _, col := range rel.Columns {
				cols = append(cols, fmt.Sprintf("%s %d(%d) %d", col.Name, col.TypeOID, col.TypeMod, col.Collation))
			}
			if strings.Join(cols, ", ") != strings.Join(pgCols, ", ") {
				t.Errorf("view columns differ\nomni:     %v\npostgres: %v", cols, pgCols)
			}
		})
	}
}

// TestAnalyzeErrorsMatchPostgres checks that omni accepts or rejects each
// query as PostgreSQL does, with the same SQLSTATE.
func TestAnalyzeErrorsMatchPostgres(t *testing.T) {
	o := startAnalyzeOracle(t)
	conn := o.session(t, analyzeOracleSchema)
	c := New()
	if _, err := c.Exec(analyzeOracleSchema, nil); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		`SELECT lower(x) FILTER (WHERE true) FROM t`,
		`SELECT lower(x ORDER BY x) FROM t`,
		`SELECT lower(DISTINCT x) FROM t`,
		`SELECT lower(x) OVER () FROM t`,
		`SELECT lower(x) WITHIN GROUP (ORDER BY x) FROM t`,
		`SELECT ntile() WITHIN GROUP (ORDER BY 3) OVER () FROM t`,
		`SELECT row_number() FROM t`,
		`SELECT row_number() FILTER (WHERE true) OVER () FROM t`,
		`SELECT sum(id ORDER BY id) OVER () FROM t`,
		`SELECT sum(id) FILTER (WHERE id > 0) OVER () FROM t`,
		`SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY id) OVER () FROM t`,
		`SELECT percentile_cont(0.5, 1.0) FROM t`,
		`SELECT string_agg(x) WITHIN GROUP (ORDER BY ',') FROM t`,
		`SELECT count(*) WITHIN GROUP (ORDER BY id) FROM t`,
		`SELECT jsonb_path_exists('{}'::jsonb, '$.a', '{}', false, 1)`,
		`SELECT * FROM t JOIN u USING (id, id)`,
		`SELECT * FROM t JOIN u USING (nope)`,
		`SELECT * FROM t JOIN u USING (masked)`,
		`SELECT * FROM (t JOIN u ON true) NATURAL JOIN u AS u2`,
		`SELECT * FROM u AS u2 NATURAL JOIN (t JOIN u ON true)`,
		`SELECT * FROM (t JOIN u ON true) JOIN u AS u2 USING (y)`,
		`SELECT id FROM t JOIN u ON t.id = u.id`,
		`SELECT id FROM t NATURAL JOIN u`,
		`SELECT masked FROM (t JOIN u USING (id)) JOIN w USING (id)`,
		`SELECT 1 FROM t JOIN u ON t.id = u.id JOIN w ON y = w.x`,
		`SELECT 1 FROM (t JOIN u USING (id)) JOIN w ON masked = w.x`,
		`SELECT 1 FROM (t JOIN u USING (id)) JOIN w ON id = w.z`,
		`SELECT 1 FROM t NATURAL JOIN u JOIN w ON y = w.x AND z > 0`,
		`SELECT 1 FROM t, u JOIN w ON y = w.x`,
		`SELECT 1 FROM t JOIN u ON y = (SELECT max(x) FROM w WHERE w.id = u.id)`,
		`SELECT 1 FROM w f, t JOIN u ON f.z = t.id`,
		`SELECT 1 FROM w, t JOIN u ON z = t.id`,
		`SELECT 1 FROM w f, t JOIN u ON t.id = u.id WHERE f.z = 1`,
		`SELECT 1 FROM t JOIN u ON (SELECT w.z FROM w WHERE w.id = t.id) = u.id`,
		`SELECT (SELECT f.masked FROM u f) FROM t f`,
		`SELECT (SELECT f.y FROM u f) FROM t f`,
		`SELECT (SELECT f.masked FROM u) FROM t f`,
		`SELECT s.a FROM (SELECT 1 AS a, 2 AS a) s`,
		`SELECT s.b FROM (SELECT 1 AS a, 2 AS a, 3 AS b) s`,
		`SELECT f.a FROM json_to_record('{}') AS f(a int, a int)`,
		`SELECT pg_logical_slot_get_changes('slot', NULL, NULL)`,
		`SELECT pg_logical_slot_get_changes('slot', NULL)`,
		`SELECT poly_def(1)`,
		`SELECT poly_def(1, 'x'::text)`,
		`SELECT jsonb_path_exists('{}'::jsonb, '$.a', silent => true)`,
		`SELECT jsonb_path_exists(target => '{}'::jsonb, path => '$.a')`,
		`SELECT jsonb_path_exists('{}'::jsonb, silent => true)`,
		`SELECT jsonb_path_exists('{}'::jsonb, '$.a', target => '{}')`,
		`SELECT make_interval(days => 1, days => 2)`,
		`SELECT make_interval(days => 1, 2)`,
		`SELECT make_interval(nope => 1)`,
		`SELECT format(formatstr => 'x')`,
		`SELECT percentile_cont(fraction => 0.5) WITHIN GROUP (ORDER BY id) FROM t`,
		`SELECT my_os(0.5, id) FROM t`,
		`SELECT two_arg(id) WITHIN GROUP (ORDER BY id) FROM t`,
		`SELECT two_arg(id, id) FROM t`,
		`SELECT c FROM cc UNION SELECT p FROM cp`,
		`SELECT c FROM cc EXCEPT ALL SELECT p FROM cp`,
		`SELECT c FROM cc INTERSECT SELECT d FROM cc`,
		`SELECT c FROM cc UNION ALL SELECT p FROM cp`,
		`SELECT c COLLATE "POSIX" FROM cc UNION ALL SELECT d COLLATE "C" FROM cc`,
		`SELECT c COLLATE "C" FROM cc UNION SELECT p FROM cp`,
		`SELECT (d COLLATE "C") || '' FROM cc UNION SELECT p FROM cp`,
		`SELECT (d COLLATE "C") || '' FROM cc UNION ALL SELECT (p COLLATE "POSIX") || '' FROM cp`,
		`SELECT upper(c) FROM cc UNION SELECT p FROM cp`,
		`SELECT * FROM t NATURAL JOIN tt`,
		`SELECT * FROM t JOIN tt USING (id)`,
		`SELECT * FROM js1 NATURAL JOIN js2`,
		`SELECT * FROM t NATURAL JOIN b8`,
		`SELECT my_os() WITHIN GROUP (ORDER BY 0.5::float8, id) FROM t`,
		`SELECT percentile_cont() WITHIN GROUP (ORDER BY 0.5::float8, 1.0::float8)`,
		`SELECT mode(1) WITHIN GROUP (ORDER BY id) FROM t`,
		`SELECT rank(1, 2) WITHIN GROUP (ORDER BY id) FROM t`,
		`SELECT rank(1) WITHIN GROUP (ORDER BY id, id) FROM t`,
		`SELECT rank(1, 2) WITHIN GROUP (ORDER BY id, id) FROM t`,
		`SELECT array_agg(DISTINCT x ORDER BY masked) FROM t`,
		`SELECT string_agg(DISTINCT x, ',' ORDER BY ',') FROM t`,
		`SELECT array_agg(DISTINCT x ORDER BY x DESC) FROM t`,
		`SELECT string_agg(DISTINCT v, ',' ORDER BY v) FROM vc`,
		`SELECT array_agg(DISTINCT id::text ORDER BY id::text) FROM t`,
		`SELECT array_agg(id ORDER BY id USING OPERATOR(pg_catalog.>)) FROM t`,
		`SELECT sum(id) FILTER (WHERE id) FROM t`,
		`SELECT sum(id) FILTER (WHERE x) FROM t`,
		`SELECT sum(id) FILTER (WHERE 'true') FROM t`,
		`SELECT count(*) FILTER (WHERE id) OVER () FROM t`,
		`SELECT count(*) FILTER (WHERE id) FROM t`,
		`SELECT array_agg(1 ORDER BY j) FROM js1`,
		`SELECT array_agg(1 ORDER BY j DESC) FROM js1`,
		`SELECT array_agg(1 ORDER BY j USING <) FROM js1`,
		`SELECT array_agg(1 ORDER BY ARRAY[j]) FROM js1`,
		`SELECT array_agg(1 ORDER BY ARRAY[x]) FROM t`,
		`SELECT array_agg(1 ORDER BY x::varchar) FROM t`,
		`SELECT array_agg(1 ORDER BY 'a') FROM t`,
		`SELECT mode() WITHIN GROUP (ORDER BY j) FROM js1`,
		`SELECT num_nulls()`,
		`SELECT concat()`,
		`SELECT json_build_array()`,
		`SELECT json_build_object()`,
		`SELECT json_object_agg(key => x, value => id) FROM t`,
		`SELECT string_agg(x, delimiter => ',') FROM t`,
		`SELECT ntile(num_buckets => 2) OVER () FROM t`,
		`SELECT array_agg(b ORDER BY b) FROM bx`,
		`SELECT array_agg(1 ORDER BY ARRAY[b]) FROM bx`,
		`SELECT a FROM (SELECT id FROM t) s(a)`,
		`SELECT * FROM (SELECT id FROM t) s(a, b)`,
		`SELECT id FROM (SELECT id FROM t) s(a)`,
		`SELECT a FROM t AS s(a)`,
		`SELECT * FROM t AS s(a, b, c, d)`,
		`SELECT s.id FROM t AS s(a)`,
		`SELECT t.id FROM t AS s(a)`,
		`WITH c AS (SELECT id FROM t) SELECT a FROM c AS s(a)`,
		`WITH c AS (SELECT id FROM t) SELECT * FROM c AS s(a, b)`,
	} {
		t.Run(query, func(t *testing.T) {
			// EXPLAIN analyzes and plans the query without running it.
			rows, pgErr := conn.QueryContext(o.ctx, "EXPLAIN "+query)
			if pgErr == nil {
				rows.Close()
			}
			_, err := analyzeWithOptions(t, c, query, AnalyzeOptions{})
			if got, want := sqlState(t, err), sqlState(t, pgErr); got != want {
				t.Errorf("omni: %q (%v), postgres: %q (%v)", got, err, want, pgErr)
			}
		})
	}
}

// TestAnalyzeDDLMatchesPostgres checks that omni accepts or rejects each DDL
// statement as PostgreSQL does: a view column with no collation, which a
// UNION ALL of conflicting collations yields, and a hypothetical-set
// aggregate that is not ordered-set.
func TestAnalyzeDDLMatchesPostgres(t *testing.T) {
	o := startAnalyzeOracle(t)
	for _, ddl := range []string{
		`CREATE VIEW v AS SELECT c FROM cc UNION ALL SELECT p FROM cp`,
		`CREATE VIEW v AS SELECT c AS renamed FROM cc UNION ALL SELECT p FROM cp`,
		`CREATE VIEW v (renamed) AS SELECT c FROM cc UNION ALL SELECT p FROM cp`,
		`CREATE VIEW v AS SELECT c FROM cc UNION ALL SELECT d FROM cc`,
		`CREATE VIEW v AS SELECT c FROM (SELECT c FROM cc UNION ALL SELECT p FROM cp) s`,
		`CREATE VIEW v AS WITH s AS (SELECT c FROM cc UNION ALL SELECT p FROM cp) SELECT c FROM s`,
		`CREATE VIEW v AS WITH s AS (SELECT c FROM cc UNION ALL SELECT p FROM cp) SELECT c FROM (SELECT c FROM s) x`,
		`CREATE VIEW v AS WITH s AS (SELECT c FROM cc UNION ALL SELECT p FROM cp) SELECT c FROM (WITH s AS (SELECT d AS c FROM cc) SELECT c FROM s) x`,
		`CREATE VIEW v AS SELECT s.c FROM (SELECT c FROM cc UNION ALL SELECT p FROM cp) s JOIN t ON true`,
		`CREATE VIEW v AS SELECT upper(c) AS u FROM (SELECT c FROM cc UNION ALL SELECT p FROM cp) s`,
		`CREATE VIEW v AS SELECT c || '' AS w FROM (SELECT c FROM cc UNION ALL SELECT p FROM cp) s`,
		`CREATE VIEW v AS SELECT (SELECT c FROM cc UNION ALL SELECT p FROM cp LIMIT 1) AS x`,
		`CREATE VIEW v AS SELECT upper((SELECT c FROM cc UNION ALL SELECT p FROM cp LIMIT 1)) AS x`,
		`CREATE VIEW v AS SELECT (SELECT c FROM cc UNION ALL SELECT p FROM cp LIMIT 1) || 'a' AS x`,
		`CREATE VIEW v AS SELECT (SELECT c FROM cc UNION ALL SELECT p FROM cp LIMIT 1) COLLATE "C" AS x`,
		`CREATE VIEW v AS SELECT (SELECT c FROM cc UNION ALL SELECT p FROM cp LIMIT 1) = 'a' AS x`,
		`CREATE VIEW v AS SELECT (SELECT c FROM cc UNION SELECT d FROM cc LIMIT 1) AS x`,
		`CREATE VIEW v AS SELECT (SELECT s.c) AS x FROM (SELECT c FROM cc UNION ALL SELECT p FROM cp) s`,
		`CREATE VIEW v AS SELECT (SELECT upper(s.c)) AS x FROM (SELECT c FROM cc UNION ALL SELECT p FROM cp) s`,
		`CREATE OR REPLACE FUNCTION poly_def(a int, b anyelement DEFAULT NULL::text) RETURNS anyelement LANGUAGE sql AS 'select $2'`,
		`CREATE OR REPLACE FUNCTION f2(a int, b int) RETURNS int LANGUAGE sql AS 'select $1'`,
		`CREATE OR REPLACE FUNCTION f2(a int, b int DEFAULT 2) RETURNS int LANGUAGE sql AS 'select $1'`,
		`CREATE OR REPLACE FUNCTION f2(a int DEFAULT 0, b int DEFAULT 2) RETURNS int LANGUAGE sql AS 'select $1'; CREATE VIEW v AS SELECT f2() AS r`,
		`CREATE OR REPLACE FUNCTION f3(a int, b int DEFAULT 5) RETURNS int LANGUAGE sql AS 'select $1'; CREATE VIEW v AS SELECT f3(1) AS r`,
		`CREATE AGGREGATE my_bad(int) (sfunc = two_sfunc, stype = int, hypothetical)`,
		`CREATE AGGREGATE my_hyp(int ORDER BY int) (sfunc = os_sfunc, stype = int, hypothetical)`,
	} {
		t.Run(ddl, func(t *testing.T) {
			conn := o.session(t, analyzeOracleSchema)
			_, pgErr := conn.ExecContext(o.ctx, ddl)

			c := New()
			if _, err := c.Exec(analyzeOracleSchema, nil); err != nil {
				t.Fatal(err)
			}
			results, err := c.Exec(ddl, &ExecOptions{ContinueOnError: true})
			for _, r := range results {
				if err == nil {
					err = r.Error
				}
			}
			if got, want := sqlState(t, err), sqlState(t, pgErr); got != want {
				t.Errorf("omni: %q (%v), postgres: %q (%v)", got, err, want, pgErr)
			}
		})
	}
}

// TestAnalyzeViewDependenciesMatchPostgres checks that a view blocks DROP
// COLUMN of each column it reads only through the new clauses.
func TestAnalyzeViewDependenciesMatchPostgres(t *testing.T) {
	o := startAnalyzeOracle(t)
	for _, tc := range []struct{ name, query, drop string }{
		{"agg_filter", `SELECT sum(id) FILTER (WHERE masked = 'a') FROM t`, `ALTER TABLE t DROP COLUMN masked`},
		{"agg_order", `SELECT string_agg(x, ',' ORDER BY masked) FROM t`, `ALTER TABLE t DROP COLUMN masked`},
		{"within_group", `SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY id) FROM t`, `ALTER TABLE t DROP COLUMN id`},
		{"natural_left_input", `SELECT y FROM t NATURAL JOIN u`, `ALTER TABLE t DROP COLUMN id`},
		{"natural_right_input", `SELECT y FROM t NATURAL JOIN u`, `ALTER TABLE u DROP COLUMN id`},
		{"full_using_right", `SELECT id FROM t FULL JOIN u USING (id)`, `ALTER TABLE u DROP COLUMN id`},
		{"unrelated_column", `SELECT sum(id) FILTER (WHERE masked = 'a') FROM t`, `ALTER TABLE t DROP COLUMN x`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ddl := analyzeOracleSchema + "CREATE VIEW v AS " + tc.query + ";"
			conn := o.session(t, ddl)
			_, pgErr := conn.ExecContext(o.ctx, tc.drop)

			c := New()
			if _, err := c.Exec(ddl, nil); err != nil {
				t.Fatal(err)
			}
			results, err := c.Exec(tc.drop, &ExecOptions{ContinueOnError: true})
			if err == nil && len(results) > 0 {
				err = results[0].Error
			}
			if got, want := sqlState(t, err), sqlState(t, pgErr); got != want {
				t.Errorf("omni: %q (%v), postgres: %q (%v)", got, err, want, pgErr)
			}
		})
	}
}

// TestBuiltinProcExtrasMatchPostgres checks the default counts and parameter
// names of every built-in function, and the kind and direct-argument count
// of every built-in aggregate, against pg_proc and pg_aggregate.
func TestBuiltinProcExtrasMatchPostgres(t *testing.T) {
	o := startAnalyzeOracle(t)
	byOID := make(map[uint32]*BuiltinProc, len(BuiltinProcs))
	for i := range BuiltinProcs {
		byOID[BuiltinProcs[i].OID] = &BuiltinProcs[i]
	}

	rows, err := o.db.QueryContext(o.ctx, `SELECT oid, pronargdefaults, array_to_string(proargnames, ',') FROM pg_proc WHERE oid < 16384 ORDER BY oid`)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for rows.Next() {
		var oid uint32
		var n int16
		var names sql.NullString
		if err := rows.Scan(&oid, &n, &names); err != nil {
			t.Fatal(err)
		}
		p := byOID[oid]
		if p == nil {
			continue
		}
		seen++
		if p.NArgDefaults != n {
			t.Errorf("%s (OID %d): NArgDefaults %d, pg_proc.pronargdefaults %d", p.Name, oid, p.NArgDefaults, n)
		}
		if (p.ArgNames != nil) != names.Valid || strings.Join(p.ArgNames, ",") != names.String {
			t.Errorf("%s (OID %d): ArgNames %q, pg_proc.proargnames %q", p.Name, oid, p.ArgNames, names.String)
		}
	}
	rows.Close()
	if seen == 0 {
		t.Fatal("no built-in function matched pg_proc")
	}

	rows, err = o.db.QueryContext(o.ctx, `SELECT t.oid FROM pg_type t
		WHERE EXISTS (SELECT 1 FROM pg_operator o WHERE o.oprname IN ('<', '>') AND o.oprleft = t.oid AND o.oprright = t.oid)
		AND NOT EXISTS (SELECT 1 FROM pg_opclass c JOIN pg_am a ON a.oid = c.opcmethod
			WHERE a.amname = 'btree' AND c.opcdefault AND c.opcintype = t.oid)
		ORDER BY t.oid`)
	if err != nil {
		t.Fatal(err)
	}
	unordered := map[uint32]bool{}
	for rows.Next() {
		var oid uint32
		if err := rows.Scan(&oid); err != nil {
			t.Fatal(err)
		}
		unordered[oid] = true
	}
	rows.Close()
	if !maps.Equal(unordered, builtinTypesWithoutBtreeOrder) {
		t.Errorf("types with < or > but no default btree class: postgres %v, builtinTypesWithoutBtreeOrder %v", unordered, builtinTypesWithoutBtreeOrder)
	}

	rows, err = o.db.QueryContext(o.ctx, `SELECT oid, prosrc FROM pg_proc WHERE oid < 16384 AND prolang = 12 AND prosrc <> proname ORDER BY oid`)
	if err != nil {
		t.Fatal(err)
	}
	src := map[uint32]string{}
	for rows.Next() {
		var oid uint32
		var s string
		if err := rows.Scan(&oid, &s); err != nil {
			t.Fatal(err)
		}
		if byOID[oid] != nil {
			src[oid] = s
		}
	}
	rows.Close()
	if !maps.Equal(src, builtinProcSrc) {
		for oid, s := range src {
			if builtinProcSrc[oid] != s {
				t.Errorf("OID %d: builtinProcSrc %q, pg_proc.prosrc %q", oid, builtinProcSrc[oid], s)
			}
		}
		for oid, s := range builtinProcSrc {
			if _, ok := src[oid]; !ok {
				t.Errorf("OID %d: builtinProcSrc %q, pg_proc.prosrc is its name", oid, s)
			}
		}
	}

	rows, err = o.db.QueryContext(o.ctx, `SELECT aggfnoid::oid, aggkind, aggnumdirectargs FROM pg_aggregate WHERE aggfnoid::oid < 16384 ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	c := New()
	for rows.Next() {
		var oid uint32
		var kind string
		var numDirect int
		if err := rows.Scan(&oid, &kind, &numDirect); err != nil {
			t.Fatal(err)
		}
		p := byOID[oid]
		if p == nil {
			continue
		}
		if got := builtinAggKind(p); string(got) != kind {
			t.Errorf("%s (OID %d): aggregate kind %q, pg_aggregate.aggkind %q", p.Name, oid, got, kind)
		}
		if kind != "n" {
			if got := c.aggNumDirectArgs(p); got != numDirect {
				t.Errorf("%s (OID %d): %d direct arguments, pg_aggregate.aggnumdirectargs %d", p.Name, oid, got, numDirect)
			}
		}
	}
}
