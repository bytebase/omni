package catalog

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/simulate"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// TestProgramSimulation holds the catalog to testdata/programs/simulate.tsv:
// SQL and PL/pgSQL functions and procedures, with real bodies, their ALTER
// and DROP, the dependencies a SQL-standard body records, triggers, event
// triggers, CALL and DO, in programFeatures, run on programs@objects, with
// what PostgreSQL did and what Exec does. testdata/simulate.tsv runs the
// grammar's program statements, whose bodies name nothing; these hold the
// catalog to what PostgreSQL checks when it creates a program
// (check_function_bodies) and to what it records the program depends on.
//
// PostgreSQL's side is on the test's tape, so the test starts no server.
// OMNI_RECORD=1 runs every row on the pinned PostgreSQL again; -update-compat
// commits the rows a catalog fix moved; and -simulate-show=<text> prints both
// schemas of the rows that hold the text.
func TestProgramSimulation(t *testing.T) {
	simulate.Check(t, simulate.Suite{
		Path:     filepath.Join("testdata", "programs", "simulate.tsv"),
		Pins:     testcontainer.Pins,
		PinRole:  simulateRole,
		Fixtures: filepath.Join("testdata", "fixtures"),
		Rows:     programRows(t),
		MadeUp:   nil,
		Omni:     simulationOmni,
		Engine:   simulationEngineWithRole(simulateRole, programFormsQuery),
	})
}

// TestProgramSimulationPG18 holds the catalog to the same rows on the
// pinned PostgreSQL 18, in testdata/pg18/programs/simulate.tsv.
func TestProgramSimulationPG18(t *testing.T) {
	simulate.Check(t, simulate.Suite{
		Path:     filepath.Join("testdata", "pg18", "programs", "simulate.tsv"),
		Pins:     testcontainer.Pins,
		PinRole:  simulate18Role,
		Fixtures: filepath.Join("testdata", "fixtures"),
		Rows:     programRows(t),
		MadeUp:   nil,
		Omni:     simulationOmniWithVersion(PG18),
		Engine:   simulationEngineWithRole(simulate18Role, programFormsQuery),
	})
}

func programRows(t *testing.T) []simulate.Generated {
	t.Helper()
	rows := make([]simulate.Generated, 0, len(programFeatures)+len(quotedTypeFeatures)+len(quotedAliasFeatures)+len(retypeFeatures)+len(generatedRetypeFeatures)+len(identityRetypeFeatures)+len(identityOptionFeatures)+len(cascadeFeatures))
	seen := map[string]bool{}
	add := func(fixture string, features []struct{ kind, statement string }) {
		for _, f := range features {
			if seen[f.statement] {
				t.Fatalf("the program rows hold %q twice", f.statement)
			}
			seen[f.statement] = true
			rows = append(rows, simulate.Generated{Fixture: fixture, Rule: "program:" + f.kind, Statement: f.statement})
		}
	}
	add("programs@objects", programFeatures)
	add("programs@quoted", quotedTypeFeatures)
	add("programs@quoted", quotedAliasFeatures)
	add("programs@retype", retypeFeatures)
	add("programs@generated", generatedRetypeFeatures)
	add("programs@identity", identityRetypeFeatures)
	add("programs@identity", identityOptionFeatures)
	add("programs@cascade", cascadeFeatures)
	return rows
}

// programFormsQuery is simulationFormsQuery with the database's event
// triggers, which live in no schema. Dropping public drops them with the
// functions they run, so a row starts with none but the fixture's.
var programFormsQuery = func() string {
	const end = "\n) o ORDER BY relname COLLATE \"C\", kind"
	if !strings.HasSuffix(simulationFormsQuery, end) {
		panic("simulationFormsQuery no longer ends with " + end)
	}
	return strings.TrimSuffix(simulationFormsQuery, end) + `
	UNION ALL
	SELECT 'EVENT TRIGGER', e.evtname,
		format(E'CREATE EVENT TRIGGER %I ON %I%s EXECUTE FUNCTION %s();\n', e.evtname, e.evtevent,
			coalesce((SELECT ' WHEN TAG IN (' || string_agg(format('%L', t.tag), ', ' ORDER BY t.n) || ')'
				FROM unnest(e.evttags) WITH ORDINALITY AS t(tag, n)), ''),
			e.evtfoid::pg_catalog.regproc)
		|| CASE e.evtenabled
			WHEN 'D' THEN format(E'ALTER EVENT TRIGGER %I DISABLE;\n', e.evtname)
			WHEN 'R' THEN format(E'ALTER EVENT TRIGGER %I ENABLE REPLICA;\n', e.evtname)
			WHEN 'A' THEN format(E'ALTER EVENT TRIGGER %I ENABLE ALWAYS;\n', e.evtname)
			ELSE '' END
		|| coalesce((SELECT format(E'COMMENT ON EVENT TRIGGER %I IS %L;\n', e.evtname, pg_catalog.obj_description(e.oid, 'pg_event_trigger'))
			WHERE pg_catalog.obj_description(e.oid, 'pg_event_trigger') IS NOT NULL), '')
		FROM pg_catalog.pg_event_trigger e` + end
}()

// programFeatures are the statements the suite runs on programs@objects,
// labelled program:<kind>. Many are refused by PostgreSQL on purpose.
var programFeatures = []struct{ kind, statement string }{
	// SQL functions with a string body: check_function_bodies parses and
	// analyzes every statement of the body at CREATE.
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS bigint LANGUAGE sql AS 'SELECT count(*) FROM orders WHERE customer_id = c'"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS bigint LANGUAGE sql AS 'SELECT count(*) FROM orders WHERE customer_id = $1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS bigint LANGUAGE sql AS 'SELECT count(*) FROM missing_t'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS text LANGUAGE sql AS 'SELECT nope FROM customers'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT name FROM customers'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELEC 1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS 'CREATE TABLE made_in_f (x int); INSERT INTO made_in_f VALUES (1)'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS 'CREATE TABLE made_in_f (x int)'"},
	{"function-sql", "CREATE FUNCTION f(x anyelement) RETURNS anyelement LANGUAGE sql AS 'SELECT nope FROM missing_t'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS SETOF orders LANGUAGE sql AS 'SELECT * FROM orders'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS TABLE (id int, name text) LANGUAGE sql AS 'SELECT id, name FROM customers'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS TABLE (id int, name text) LANGUAGE sql AS 'SELECT id FROM customers'"},
	{"function-sql", "CREATE FUNCTION f(INOUT a int, OUT b text) LANGUAGE sql AS 'SELECT a, ''x'''"},
	{"function-sql", "CREATE FUNCTION f(OUT a int, OUT b int) LANGUAGE sql AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION f(VARIADIC xs int[]) RETURNS int LANGUAGE sql AS 'SELECT array_length(xs, 1)'"},
	{"function-sql", "CREATE FUNCTION f(a int, b int DEFAULT 1) RETURNS int LANGUAGE sql AS 'SELECT a + b'"},
	{"function-sql", "CREATE FUNCTION f(a int DEFAULT 1, b int) RETURNS int LANGUAGE sql AS 'SELECT a + b'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql STABLE STRICT PARALLEL SAFE COST 10 SECURITY DEFINER SET search_path = public AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS trigger LANGUAGE sql AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS event_trigger LANGUAGE sql AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT 1; SELECT 2'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'INSERT INTO logs (msg) VALUES (''x'')'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'INSERT INTO logs (id) VALUES (1) RETURNING id'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS 'UPDATE orders SET nope = 1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS 'DELETE FROM missing_t'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS 'SELECT; SELECT nope FROM missing_t'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT f_double(1)'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT nope_fn(1)'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT f_double(1, 2)'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT $1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT id FROM customers WHERE region = nope'"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS SETOF orders LANGUAGE sql AS 'SELECT * FROM orders WHERE customer_id = c ORDER BY nope'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS SETOF text LANGUAGE sql AS 'SELECT name FROM v_customers'"},
	{"function-sql", "CREATE FUNCTION f(m mood) RETURNS boolean LANGUAGE sql AS 'SELECT m = ''nope'''"},
	{"function-sql", "CREATE FUNCTION f() RETURNS record LANGUAGE sql AS 'SELECT 1, 2'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS ''"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS ''"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS $$ SELECT 1 $$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE internal AS 'nope_symbol'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int LANGUAGE nope AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS nope LANGUAGE sql AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION f(x nope) RETURNS int LANGUAGE sql AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION f() RETURNS int AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION nope_schema.f() RETURNS int LANGUAGE sql AS 'SELECT 1'"},
	{"function-sql", "CREATE FUNCTION f_double(x int) RETURNS int LANGUAGE sql AS 'SELECT x'"},
	{"function-sql", "CREATE FUNCTION f_double(x bigint) RETURNS bigint LANGUAGE sql AS 'SELECT x * 2'"},
	{"function-sql", "CREATE OR REPLACE FUNCTION f_double(x int) RETURNS int LANGUAGE sql AS 'SELECT x * 3'"},
	{"function-sql", "CREATE OR REPLACE FUNCTION f_double(x int) RETURNS bigint LANGUAGE sql AS 'SELECT x::bigint'"},
	{"function-sql", "CREATE OR REPLACE FUNCTION f_double(y int) RETURNS int LANGUAGE sql AS 'SELECT y'"},
	{"function-sql", "CREATE OR REPLACE FUNCTION f_double(x int) RETURNS int LANGUAGE sql AS 'SELECT nope FROM missing_t'"},
	{"function-sql", "CREATE OR REPLACE FUNCTION p_log(m text) RETURNS void LANGUAGE sql AS 'SELECT'"},
	{"function-sql", "CREATE OR REPLACE FUNCTION f_log_count() RETURNS bigint LANGUAGE sql AS 'SELECT count(*) FROM audit'"},

	// The names, parameters, fields and literals a quoted body's queries
	// hold, which are analyzed as a view's query is.
	{"function-sql", "CREATE FUNCTION f(id int) RETURNS void LANGUAGE sql AS $b$SELECT name FROM customers WHERE customers.id = id$b$"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS void LANGUAGE sql AS $b$SELECT (SELECT c), name FROM customers ORDER BY c LIMIT c$b$"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS void LANGUAGE sql AS $b$WITH w AS (SELECT c) SELECT * FROM w JOIN customers ON customers.id = f.c$b$"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS void LANGUAGE sql AS $b$SELECT c FROM (SELECT 'x' AS c) s$b$"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS void LANGUAGE sql AS $b$SELECT other.c$b$"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS void LANGUAGE sql AS $b$SELECT c.x$b$"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS void LANGUAGE sql AS $b$SELECT c.*$b$"},
	{"function-sql", "CREATE FUNCTION f(c int) RETURNS void LANGUAGE sql AS $b$SELECT $2$b$"},
	{"function-sql", "CREATE FUNCTION f(r customers) RETURNS void LANGUAGE sql AS $b$SELECT r.name, f.r.id, (r).region$b$"},
	{"function-sql", "CREATE FUNCTION f(r customers) RETURNS void LANGUAGE sql AS $b$SELECT r.*$b$"},
	{"function-sql", "CREATE FUNCTION f(r customers) RETURNS void LANGUAGE sql AS $b$SELECT r.nope$b$"},
	{"function-sql", "CREATE FUNCTION f(r customers) RETURNS void LANGUAGE sql AS $b$SELECT (r).nope$b$"},
	{"function-sql", "CREATE FUNCTION f(r customers) RETURNS void LANGUAGE sql AS $b$SELECT row_to_json(r)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT name FROM customers LIMIT id$b$"},
	{"function-sql", "CREATE FUNCTION f(t text) RETURNS void LANGUAGE sql AS $b$SELECT name FROM customers LIMIT t$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT relname FROM pg_class$b$"},
	{"function-sql", "CREATE FUNCTION f(xs int[]) RETURNS void LANGUAGE sql AS $b$SELECT xs = '{1,2}', xs IN ('{1}', '{2}')$b$"},
	{"function-sql", "CREATE FUNCTION f(m mood) RETURNS void LANGUAGE sql AS $b$SELECT m IN ('happy', 'nope')$b$"},
	{"function-sql", "CREATE FUNCTION f(m mood) RETURNS void LANGUAGE sql AS $b$SELECT COALESCE(m, 'sad') = 'happy'$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT INT 'x'$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT ARRAY[]$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT id = 'x' FROM customers$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT id = ' 7 ' FROM customers$b$"},
	{"function-sql", "CREATE FUNCTION f(a int, b text) RETURNS items LANGUAGE sql AS $b$SELECT ROW(a, b, a, b)::items$b$"},
	{"view", "CREATE VIEW v AS SELECT id FROM customers WHERE id = 'x'"},
	{"view", "CREATE VIEW v AS SELECT id FROM orders WHERE amount > '1.5x'"},
	{"view", "CREATE VIEW v AS SELECT 'happy'::mood = 'nope' AS x"},
	{"view", "CREATE VIEW v AS SELECT 'happy'::mood = 'sad' AS x"},
	{"view", "CREATE VIEW v AS SELECT ARRAY[1] = '{1,2}' AS x"},
	{"view", "CREATE VIEW v AS SELECT (c).nope FROM customers c"},
	{"view", "CREATE VIEW v AS SELECT id FROM customers LIMIT id"},
	{"view", "CREATE VIEW v AS SELECT (id > 1) = 'on' AS x FROM customers"},

	// What a query refuses of its clauses, its groups and its WITH items.
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 WHERE 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 WHERE 't'$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT count(*) FROM items HAVING 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 FROM items JOIN logs ON items.id$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT count(*) FILTER (WHERE qty) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT CASE WHEN qty THEN 1 END FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT NOT qty FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT qty IS TRUE FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT qty, count(*) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sku FROM items GROUP BY id$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sku FROM items GROUP BY qty$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT i.sku, l.msg FROM items i JOIN logs l ON l.id = i.id GROUP BY i.id$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT qty + 1 FROM items GROUP BY qty + 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT qty + 2 FROM items GROUP BY qty + 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT (SELECT sku) FROM items GROUP BY qty$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT qty AS sku FROM items GROUP BY sku$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sku FROM items GROUP BY GROUPING SETS ((id), (id, qty))$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sku FROM items GROUP BY GROUPING SETS ((id), (qty))$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sku FROM items GROUP BY (id, qty)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT GROUPING(qty) FROM items GROUP BY sku$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT id FROM items FULL JOIN logs USING (id) GROUP BY items.id$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 FROM items WHERE count(*) > 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 FROM items GROUP BY count(*)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT count(*) FROM items GROUP BY 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sum(count(*)) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT count((SELECT count(*) FROM logs)) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 FROM items WHERE (SELECT count(items.id)) > 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 FROM items WHERE row_number() OVER () = 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sum(row_number() OVER ()) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sum(sum(qty) OVER ()) OVER () FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 FROM items WHERE generate_series(1, 2) = 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT COALESCE(generate_series(1, 2), 1)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT * FROM generate_series(1, generate_series(1, 2)) g$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sum(generate_series(1, 2))$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$VALUES (count(*))$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT DISTINCT qty FROM items ORDER BY sku$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT DISTINCT qty + 1 FROM items ORDER BY qty + 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT DISTINCT to_json(qty) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT DISTINCT ON (COALESCE(qty, 1)) sku FROM items ORDER BY COALESCE(qty, 1)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT qty FROM items ORDER BY 2$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT qty FROM items ORDER BY 'x'$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH w AS (SELECT 1), w AS (SELECT 2) SELECT * FROM w$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE a AS (SELECT * FROM b), b AS (SELECT * FROM a) SELECT * FROM a$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE a AS (SELECT * FROM b), b AS (SELECT 1) SELECT * FROM a$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE r AS (SELECT * FROM r) SELECT * FROM r$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r) SELECT * FROM r$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT r.n FROM r, r s) SELECT * FROM r$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT 1.5 FROM r) SELECT * FROM r$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT count(*)::int FROM r) SELECT * FROM r$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT 2 WHERE EXISTS (SELECT FROM r)) SELECT * FROM r$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT count(*) FROM items FOR UPDATE$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT * FROM (SELECT DISTINCT qty FROM items) s FOR UPDATE$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT * FROM generate_series(1, 2) g FOR UPDATE OF g$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$VALUES (1) FOR UPDATE$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 UNION SELECT 2 FOR UPDATE$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT * FROM (items CROSS JOIN (SELECT 1 AS one) s) j FOR UPDATE OF items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT (SELECT ROW(1))::items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT ROW(1, 'a')::logs, ROW(1)::logs$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT s::logs FROM (SELECT 1, 'a') s$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT s FROM (SELECT 1) s$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT (s).n FROM (SELECT 1 AS n) s$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT (ROW(1, 2)).f2, (ROW(1, 2)).f3$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT id IN (SELECT id, id FROM logs) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT (id, sku) IN (SELECT id, msg FROM logs) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT id = ANY (SELECT msg FROM logs) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT * FROM v_customers TABLESAMPLE system (1)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT id COLLATE \"C\" FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sum(qty) OVER (w ORDER BY sku) FROM items WINDOW w AS (PARTITION BY id)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sum(qty) OVER (w PARTITION BY sku) FROM items WINDOW w AS (PARTITION BY id)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r) SEARCH DEPTH FIRST BY n SET o CYCLE n SET c USING p SELECT n, o, c, p FROM r$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$WITH w AS (DELETE FROM items RETURNING *) SELECT * FROM w$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 UNION ALL SELECT 2 ORDER BY missing$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 UNION ALL SELECT 2 ORDER BY 1 LIMIT id$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 UNION ALL SELECT 2 ORDER BY 1 LIMIT 1$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 ORDER BY 1 USING +$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 ORDER BY 1 USING >$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 OPERATOR(missing.=) ANY (SELECT 1)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT 1 OPERATOR(pg_catalog.=) ANY (SELECT 1)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sum(qty) OVER (ROWS qty PRECEDING) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT sum(qty) OVER (ROWS 1 PRECEDING) FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT ARRAY[1, 'NaN']::float8[], array_length(ARRAY[[1, 2], [3, 4]], 2)$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT (point(1, 2))[0], ((box(point(0, 0), point(1, 1)))[0])[1]$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT xmlparse(DOCUMENT '<a/>') IS DOCUMENT, NOT xml '<a/>' IS NOT DOCUMENT$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT qty IS DOCUMENT FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT ARRAY[qty] || qty, ARRAY[qty] || ARRAY[qty], qty || ARRAY[qty], ARRAY[qty] || 2::bigint FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS void LANGUAGE sql AS $b$SELECT ARRAY[qty] || sku FROM items$b$"},
	{"function-sql", "CREATE FUNCTION f() RETURNS SETOF int[] LANGUAGE sql AS $b$WITH RECURSIVE r(n, path) AS (SELECT 1, ARRAY[1] UNION ALL SELECT n + 1, path || (n + 1) FROM r WHERE n < 3) SELECT path FROM r$b$"},
	{"function-sql", "CREATE TYPE pair AS (a int, b int); CREATE FUNCTION f() RETURNS pair LANGUAGE sql AS 'SELECT ROW(1)'"},
	{"function-sql", "CREATE TYPE pair AS (a int, b int); CREATE FUNCTION f() RETURNS pair LANGUAGE sql AS 'SELECT ROW(1, 2)'"},
	{"function-sql", "CREATE TYPE pair AS (a int, b int); CREATE FUNCTION f() RETURNS pair LANGUAGE sql AS 'SELECT ROW(1, now())'"},
	{"function-sql", "CREATE FUNCTION f(OUT a int, OUT b int) LANGUAGE sql AS 'SELECT ROW(1)'"},
	{"view", "CREATE VIEW v AS SELECT id FROM items WHERE qty"},
	{"view", "CREATE VIEW v AS SELECT qty, count(*) AS n FROM items"},
	{"view", "CREATE VIEW v AS SELECT sku FROM items GROUP BY id"},
	{"view", "CREATE VIEW v AS SELECT id FROM items WHERE count(*) > 1"},
	{"view", "CREATE VIEW v AS SELECT DISTINCT qty FROM items ORDER BY sku"},
	{"view", "CREATE VIEW v AS SELECT id < ANY (SELECT id FROM logs) AS x, id >= ALL (SELECT id FROM logs) AS y FROM items"},
	{"view", "CREATE VIEW v AS SELECT (SELECT ROW(1, 2))::logs AS x"},
	{"view", "CREATE VIEW v AS WITH RECURSIVE a AS (SELECT * FROM b), b AS (SELECT 1 AS n) SELECT * FROM a"},
	{"view", "CREATE VIEW v AS SELECT DISTINCT ON (s.qty) s.sku FROM (SELECT DISTINCT ON (id) qty, sku FROM items) s"},

	// SQL-standard bodies (RETURN, BEGIN ATOMIC) are parsed and analyzed at
	// CREATE, and record what they use.
	{"function-atomic", "CREATE FUNCTION f(i int) RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT qty FROM items WHERE id = i; END"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT qty FROM missing_t; END"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT nope FROM items; END"},
	{"function-atomic", "CREATE FUNCTION f(x int) RETURNS int RETURN x * 2"},
	{"function-atomic", "CREATE FUNCTION f(x int) RETURNS int RETURN nope_fn(x)"},
	{"function-atomic", "CREATE FUNCTION f(x int) RETURNS int RETURN nope"},
	{"function-atomic", "CREATE FUNCTION f(x int) RETURNS int LANGUAGE plpgsql RETURN x"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC END"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC END"},
	{"function-atomic", "CREATE FUNCTION f(x anyelement) RETURNS anyelement BEGIN ATOMIC SELECT x; END"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS bigint LANGUAGE sql BEGIN ATOMIC INSERT INTO logs (msg) VALUES ('a'); SELECT count(*) FROM logs; END"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS text RETURN (SELECT name FROM v_customers LIMIT 1)"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS text RETURN (SELECT name FROM v_customers WHERE nope)"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS int RETURN f_quad(1)"},
	{"function-atomic", "CREATE FUNCTION f(m mood) RETURNS boolean RETURN m = 'happy'"},
	{"function-atomic", "CREATE FUNCTION f(m mood) RETURNS boolean RETURN m = 'nope'"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS int RETURN 'a'"},
	{"function-atomic", "CREATE FUNCTION f() RETURNS SETOF int LANGUAGE sql BEGIN ATOMIC SELECT id FROM orders; END"},
	{"function-atomic", "CREATE OR REPLACE FUNCTION f_item_qty(i int) RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT qty * 2 FROM items WHERE id = i; END"},

	// A SQL-standard body takes no utility statement: interpret_AS_clause
	// analyzes each statement in turn and refuses a utility one (0A000),
	// after the query a CALL, EXPLAIN or DECLARE holds; SELECT INTO is not
	// allowed there. ANALYZE ONLY is PostgreSQL 18's syntax.
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC ANALYZE items; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC ANALYZE ONLY items; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC VACUUM items; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC NOTIFY ch; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC CREATE TABLE made_in_f (x int); END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC TRUNCATE logs; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC SET search_path = public; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT 1; LOCK logs; SELECT 2; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT nope FROM items; ANALYZE items; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC EXPLAIN SELECT * FROM items; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC EXPLAIN SELECT * FROM missing_t; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC DECLARE c CURSOR FOR SELECT * FROM missing_t; END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC CALL p_log('x'); END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC CALL nope_proc(); END"},
	{"function-atomic-utility", "CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC SELECT 1 INTO TEMP made_in_f; END"},
	{"function-atomic-utility", "CREATE PROCEDURE p() BEGIN ATOMIC COMMIT; END"},
	{"function-atomic-utility", "CREATE PROCEDURE p() BEGIN ATOMIC DISCARD ALL; END"},

	// Procedures.
	{"procedure", "CREATE PROCEDURE p(m text) LANGUAGE sql AS 'INSERT INTO logs (msg) VALUES (m)'"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE sql AS 'INSERT INTO missing_t VALUES (1)'"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE sql AS 'SELECT nope FROM logs'"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE plpgsql AS $$ BEGIN INSERT INTO missing_t VALUES (1); END $$"},
	{"procedure", "CREATE PROCEDURE p(m text) BEGIN ATOMIC INSERT INTO logs (msg) VALUES (m); END"},
	{"procedure", "CREATE PROCEDURE p() BEGIN ATOMIC INSERT INTO missing_t VALUES (1); END"},
	{"procedure", "CREATE PROCEDURE p(OUT n int) LANGUAGE plpgsql AS $$ BEGIN n := 1; END $$"},
	{"procedure", "CREATE PROCEDURE p() RETURNS int LANGUAGE sql AS 'SELECT 1'"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE plpgsql AS $$ BEGIN COMMIT; END $$"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE sql STRICT AS 'SELECT'"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE sql SECURITY DEFINER SET search_path = public AS 'SELECT'"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE sql AS 'CALL p_log(''x'')'"},
	{"procedure", "CREATE PROCEDURE p() LANGUAGE sql AS 'CALL nope()'"},
	{"procedure", "CREATE PROCEDURE p_log(m text) LANGUAGE sql AS 'SELECT'"},
	{"procedure", "CREATE OR REPLACE PROCEDURE p_log(m text) LANGUAGE plpgsql AS $$ BEGIN NULL; END $$"},
	{"procedure", "CREATE OR REPLACE PROCEDURE f_double(x int) LANGUAGE sql AS 'SELECT'"},

	// PL/pgSQL: the validator compiles the body, which checks its syntax,
	// variables and declared types, and leaves the tables it names to run
	// time.
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS bigint LANGUAGE plpgsql AS $$ BEGIN RETURN (SELECT count(*) FROM missing_t); END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x int; BEGIN SELECT id INTO x FROM missing_t; RETURN x; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1 END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN IF true THEN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN x := 1; RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN SELECT 1 INTO nope; RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1 + ; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN UPDATE orders SET WHERE; RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x nope_type; BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE r orders%ROWTYPE; BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE r missing_t%ROWTYPE; BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x orders.amount%TYPE; BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x orders.nope%TYPE; BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x orders.ctid%TYPE; BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE c CONSTANT int := 1; BEGIN c := 2; RETURN c; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS void LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN NEXT 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS SETOF int LANGUAGE plpgsql AS $$ BEGIN RETURN NEXT 1; RETURN; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS SETOF int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f(OUT a int) LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN PERFORM nope_fn(); RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN EXECUTE 'SELECT nope FROM missing_t'; RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE r record; BEGIN FOR r IN SELECT id FROM customers LOOP NULL; END LOOP; RETURN 1; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'boom'; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RAISE nope_condition; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; EXCEPTION WHEN unique_violation THEN RETURN 0; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; EXCEPTION WHEN nope_condition THEN RETURN 0; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$"},
	{"function-plpgsql", "CREATE FUNCTION f() RETURNS event_trigger LANGUAGE plpgsql AS $$ BEGIN RAISE NOTICE 'e'; END $$"},
	{"function-plpgsql", "CREATE OR REPLACE FUNCTION f_total(c int) RETURNS numeric LANGUAGE plpgsql AS $$ BEGIN RETURN 0; END $$"},
	{"function-plpgsql", "CREATE OR REPLACE FUNCTION f_total(c int) RETURNS numeric LANGUAGE plpgsql AS $$ BEGIN RETURN 0 END $$"},

	// PL/pgSQL parses each SQL statement of a body at CREATE, RETURN QUERY's
	// and a FOR loop's query among them, so PostgreSQL 17 refuses one in 18's
	// syntax (42601), which 18 takes.
	{"function-plpgsql-release", "CREATE FUNCTION f() RETURNS SETOF int LANGUAGE plpgsql AS $$ BEGIN RETURN QUERY UPDATE items SET qty = qty + 1 RETURNING WITH (OLD AS o) o.qty; END $$"},
	{"function-plpgsql-release", "CREATE FUNCTION f() RETURNS SETOF int LANGUAGE plpgsql AS $$ BEGIN RETURN QUERY SELECT qty FROM items; END $$"},
	{"function-plpgsql-release", "CREATE FUNCTION f() RETURNS SETOF int LANGUAGE plpgsql AS $$ BEGIN RETURN QUERY SELEC qty FROM items; END $$"},
	{"function-plpgsql-release", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE r record; BEGIN FOR r IN WITH d AS (DELETE FROM logs RETURNING WITH (OLD AS o) o.id) SELECT * FROM d LOOP NULL; END LOOP; RETURN 1; END $$"},
	{"function-plpgsql-release", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE n int; BEGIN UPDATE items SET qty = 1 RETURNING WITH (NEW AS n2) n2.qty INTO n; RETURN n; END $$"},
	{"function-plpgsql-release", "CREATE FUNCTION f() RETURNS void LANGUAGE plpgsql AS $$ BEGIN ALTER TABLE items ADD CONSTRAINT qty_pos CHECK (qty > 0) NOT ENFORCED; END $$"},
	{"function-plpgsql-release", "CREATE FUNCTION f() RETURNS void LANGUAGE plpgsql AS $$ BEGIN CREATE TABLE made_in_f (x int, y int GENERATED ALWAYS AS (x + 1) VIRTUAL); END $$"},

	// ALTER FUNCTION, PROCEDURE and ROUTINE.
	{"alter-routine", "ALTER FUNCTION f_double(int) RENAME TO f_twice"},
	{"alter-routine", "ALTER FUNCTION f_double(int) RENAME TO f_quad"},
	{"alter-routine", "ALTER FUNCTION nope(int) RENAME TO f_twice"},
	{"alter-routine", "ALTER FUNCTION f_double STABLE"},
	{"alter-routine", "ALTER FUNCTION f_double(int) STRICT"},
	{"alter-routine", "ALTER FUNCTION f_double(int) SET search_path = public"},
	{"alter-routine", "ALTER FUNCTION f_double(int) RESET ALL"},
	{"alter-routine", "ALTER FUNCTION f_double(int) SET SCHEMA nope_schema"},
	{"alter-routine", "ALTER FUNCTION f_double(int) OWNER TO nope_role"},
	{"alter-routine", "ALTER FUNCTION f_double(bigint) STABLE"},
	{"alter-routine", "ALTER FUNCTION f_over STABLE"},
	{"alter-routine", "ALTER FUNCTION f_over(text) STABLE"},
	{"alter-routine", "ALTER FUNCTION p_log(text) STABLE"},
	{"alter-routine", "ALTER FUNCTION f_item_qty(int) RENAME TO f_qty"},
	{"alter-routine", "ALTER PROCEDURE p_log(text) RENAME TO p_write"},
	{"alter-routine", "ALTER PROCEDURE f_double(int) RENAME TO p_write"},
	{"alter-routine", "ALTER PROCEDURE p_log(text) SECURITY DEFINER"},
	{"alter-routine", "ALTER PROCEDURE p_log(text) STRICT"},
	{"alter-routine", "ALTER ROUTINE f_double(int) COST 5"},
	{"alter-routine", "ALTER ROUTINE p_log RENAME TO p_write"},
	{"alter-routine", "COMMENT ON FUNCTION f_double(int) IS 'doubles'"},
	{"alter-routine", "COMMENT ON PROCEDURE p_log(text) IS 'logs'"},
	{"alter-routine", "COMMENT ON FUNCTION nope() IS 'x'"},

	// DROP FUNCTION, PROCEDURE and ROUTINE.
	{"drop-routine", "DROP FUNCTION f_double(int)"},
	{"drop-routine", "DROP FUNCTION f_double(int) CASCADE"},
	{"drop-routine", "DROP FUNCTION f_total(int)"},
	{"drop-routine", "DROP FUNCTION f_total"},
	{"drop-routine", "DROP FUNCTION f_total(text)"},
	{"drop-routine", "DROP FUNCTION f_over"},
	{"drop-routine", "DROP FUNCTION f_over(text)"},
	{"drop-routine", "DROP FUNCTION nope()"},
	{"drop-routine", "DROP FUNCTION IF EXISTS nope()"},
	{"drop-routine", "DROP FUNCTION f_total(int), nope()"},
	{"drop-routine", "DROP FUNCTION trg_status()"},
	{"drop-routine", "DROP FUNCTION trg_status() CASCADE"},
	{"drop-routine", "DROP FUNCTION evt_note()"},
	{"drop-routine", "DROP FUNCTION evt_note() CASCADE"},
	{"drop-routine", "DROP FUNCTION p_log(text)"},
	{"drop-routine", "DROP PROCEDURE p_log(text)"},
	{"drop-routine", "DROP PROCEDURE f_total(int)"},
	{"drop-routine", "DROP PROCEDURE IF EXISTS nope(int)"},
	{"drop-routine", "DROP ROUTINE p_log, f_total"},
	{"drop-routine", "DROP FUNCTION f_log_count()"},
	{"drop-routine", "DROP FUNCTION f_item_qty(int)"},
	{"drop-routine", "DROP FUNCTION f_quad(int)"},
	{"drop-routine", "DROP FUNCTION f_mood(mood)"},

	// What a body depends on: a SQL-standard body records the tables,
	// columns, views, types and routines it uses; a string body records
	// none of them.
	{"dependency", "DROP TABLE items"},
	{"dependency", "DROP TABLE items CASCADE"},
	{"dependency", "DROP TABLE logs"},
	{"dependency", "DROP TABLE audit"},
	{"dependency", "DROP TABLE orders"},
	{"dependency", "DROP TABLE customers"},
	{"dependency", "ALTER TABLE items DROP COLUMN qty"},
	{"dependency", "ALTER TABLE items DROP COLUMN note"},
	{"dependency", "ALTER TABLE items DROP COLUMN qty CASCADE"},
	{"dependency", "ALTER TABLE items RENAME COLUMN qty TO quantity"},
	{"dependency", "ALTER TABLE items RENAME TO goods"},
	{"dependency", "ALTER TABLE items ALTER COLUMN qty TYPE bigint"},
	{"dependency", "ALTER TABLE logs DROP COLUMN msg"},
	{"dependency", "ALTER TABLE audit DROP COLUMN msg"},
	{"dependency", "DROP VIEW v_customers"},
	{"dependency", "DROP VIEW v_customers CASCADE"},
	{"dependency", "DROP TYPE mood"},
	{"dependency", "DROP TYPE mood CASCADE"},

	// Triggers.
	{"trigger", "CREATE TRIGGER t BEFORE UPDATE ON orders FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t AFTER INSERT OR UPDATE OR DELETE ON orders FOR EACH STATEMENT EXECUTE PROCEDURE trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE UPDATE OF status ON orders FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status) EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON orders FOR EACH ROW WHEN (OLD.status IS NULL) EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE DELETE ON orders FOR EACH ROW WHEN (NEW.id > 0) EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON orders FOR EACH ROW WHEN (NEW.nope > 0) EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t AFTER INSERT ON orders FOR EACH STATEMENT WHEN (NEW.id > 0) EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE UPDATE OF nope ON orders FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON missing_t FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON orders FOR EACH ROW EXECUTE FUNCTION nope()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON orders FOR EACH ROW EXECUTE FUNCTION evt_note()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON orders FOR EACH ROW EXECUTE FUNCTION f_log_count()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON orders FOR EACH ROW EXECUTE FUNCTION trg_status('a', 'b')"},
	{"trigger", "CREATE TRIGGER orders_status BEFORE INSERT ON orders FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE OR REPLACE TRIGGER orders_status AFTER INSERT ON orders FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t INSTEAD OF INSERT ON orders FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t INSTEAD OF INSERT ON v_customers FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON v_customers FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t INSTEAD OF INSERT ON v_customers FOR EACH STATEMENT EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t AFTER INSERT ON orders REFERENCING NEW TABLE AS nt FOR EACH STATEMENT EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t BEFORE INSERT ON orders REFERENCING NEW TABLE AS nt FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t AFTER DELETE ON orders REFERENCING NEW TABLE AS nt FOR EACH STATEMENT EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE CONSTRAINT TRIGGER t AFTER INSERT ON orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t AFTER TRUNCATE ON orders FOR EACH STATEMENT EXECUTE FUNCTION trg_status()"},
	{"trigger", "CREATE TRIGGER t AFTER TRUNCATE ON orders FOR EACH ROW EXECUTE FUNCTION trg_status()"},
	{"trigger", "ALTER TRIGGER orders_status ON orders RENAME TO orders_status2"},
	{"trigger", "ALTER TRIGGER nope ON orders RENAME TO t"},
	{"trigger", "ALTER TRIGGER orders_status ON customers RENAME TO t"},
	{"trigger", "DROP TRIGGER orders_status ON orders"},
	{"trigger", "DROP TRIGGER nope ON orders"},
	{"trigger", "DROP TRIGGER IF EXISTS nope ON orders"},
	{"trigger", "DROP TRIGGER IF EXISTS nope ON missing_t"},
	{"trigger", "ALTER TABLE orders DISABLE TRIGGER orders_status"},
	{"trigger", "ALTER TABLE orders ENABLE ALWAYS TRIGGER orders_status"},
	{"trigger", "ALTER TABLE orders DISABLE TRIGGER nope"},
	{"trigger", "COMMENT ON TRIGGER orders_status ON orders IS 'status'"},

	// Event triggers.
	{"event-trigger", "CREATE EVENT TRIGGER e ON ddl_command_start EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON sql_drop EXECUTE PROCEDURE evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON table_rewrite EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON ddl_command_end WHEN TAG IN ('CREATE TABLE', 'ALTER TABLE') EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON sql_drop WHEN TAG IN ('DROP TABLE') EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON ddl_command_end WHEN TAG IN ('NOPE') EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON ddl_command_end WHEN TAG IN ('CREATE EVENT TRIGGER') EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON table_rewrite WHEN TAG IN ('CREATE TABLE') EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON ddl_command_end WHEN nope IN ('CREATE TABLE') EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON nope_event EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON ddl_command_start EXECUTE FUNCTION trg_status()"},
	{"event-trigger", "CREATE EVENT TRIGGER e ON ddl_command_start EXECUTE FUNCTION nope()"},
	{"event-trigger", "CREATE EVENT TRIGGER evt_existing ON ddl_command_start EXECUTE FUNCTION evt_note()"},
	{"event-trigger", "ALTER EVENT TRIGGER evt_existing DISABLE"},
	{"event-trigger", "ALTER EVENT TRIGGER evt_existing ENABLE REPLICA"},
	{"event-trigger", "ALTER EVENT TRIGGER evt_existing ENABLE ALWAYS"},
	{"event-trigger", "ALTER EVENT TRIGGER evt_existing RENAME TO evt_renamed"},
	{"event-trigger", "ALTER EVENT TRIGGER nope DISABLE"},
	{"event-trigger", "ALTER EVENT TRIGGER evt_existing OWNER TO nope_role"},
	{"event-trigger", "DROP EVENT TRIGGER evt_existing"},
	{"event-trigger", "DROP EVENT TRIGGER nope"},
	{"event-trigger", "DROP EVENT TRIGGER IF EXISTS nope"},
	{"event-trigger", "COMMENT ON EVENT TRIGGER evt_existing IS 'notes'"},

	// CALL resolves the procedure, then runs it.
	{"call", "CALL p_log('x')"},
	{"call", "CALL p_log(m => 'x')"},
	{"call", "CALL p_audit('x')"},
	{"call", "CALL p_bump(1)"},
	{"call", "CALL p_bump()"},
	{"call", "CALL nope()"},
	{"call", "CALL p_log()"},
	{"call", "CALL p_log('x', 'y')"},
	{"call", "CALL p_log(nope => 'x')"},
	{"call", "CALL f_double(1)"},
	{"call", "CALL p_broken()"},

	// DO compiles its block, then runs it.
	{"do", "DO $$ BEGIN NULL; END $$"},
	{"do", "DO $$ BEGIN RAISE NOTICE 'x'; END $$"},
	{"do", "DO $$ BEGIN NULL $$"},
	{"do", "DO $$ BEGIN x := 1; END $$"},
	{"do", "DO LANGUAGE sql $$ SELECT 1 $$"},
	{"do", "DO LANGUAGE nope $$ x $$"},
	{"do", "DO $$ BEGIN CALL p_log('x'); END $$"},
	{"do", "DO $$ DECLARE r record; BEGIN FOR r IN SELECT id FROM customers LOOP NULL; END LOOP; END $$"},
	{"do", "DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_class WHERE relname = 'customers') THEN CREATE TABLE customers (id int); END IF; END $$"},
	{"do", "DO $$ BEGIN RAISE EXCEPTION 'boom'; END $$"},
	{"do", "DO $$ BEGIN INSERT INTO missing_t VALUES (1); END $$"},
	{"do", "DO $$ BEGIN CREATE TABLE made_by_do (x int); END $$"},
}

// quotedTypeFeatures run on programs@quoted, whose enum "Mood" and table "Foo"
// have quoted mixed-case names. A quoted type name keeps its case wherever it
// names a column, argument, result or base type, and an unquoted one folds.
var quotedTypeFeatures = []struct{ kind, statement string }{
	{"quoted-type", `CREATE TABLE tq (m "Mood")`},
	{"quoted-type", `CREATE TABLE tq (m public."Mood")`},
	{"quoted-type", `CREATE TABLE tq (m "Mood"[])`},
	{"quoted-type", `CREATE TABLE tq (f "Foo")`},
	{"quoted-type", `CREATE TABLE tq (m mood)`},
	{"quoted-type", `CREATE TABLE tq (m "MOOD")`},
	{"quoted-type", `ALTER TABLE "Foo" ADD COLUMN m "Mood"`},
	{"quoted-type", `CREATE DOMAIN dq AS "Mood"`},
	{"quoted-type", `CREATE TYPE cq AS (m "Mood")`},
	{"quoted-type", `CREATE VIEW vq AS SELECT 'sad'::"Mood" AS m`},
	{"quoted-type", `CREATE FUNCTION fq(m "Mood") RETURNS text LANGUAGE sql RETURN m::text`},
	{"quoted-type", `CREATE FUNCTION fq() RETURNS "Mood" LANGUAGE sql AS $$SELECT 'sad'::"Mood"$$`},
	{"quoted-type", `CREATE FUNCTION fq(m "Mood") RETURNS int LANGUAGE plpgsql AS $$ DECLARE x "Mood"; BEGIN x := m; RETURN 1; END $$`},
}

// quotedAliasFeatures run on programs@quoted. The grammar maps an unquoted
// SQL-standard type name (integer, double precision) to its catalog name
// (int4, float8); a quoted one names a type of that exact name, which
// pg_catalog lacks.
var quotedAliasFeatures = []struct{ kind, statement string }{
	{"quoted-alias", `CREATE TABLE tq (a "integer")`},
	{"quoted-alias", `CREATE TABLE tq (a "int")`},
	{"quoted-alias", `CREATE TABLE tq (a "bigint")`},
	{"quoted-alias", `CREATE TABLE tq (a "boolean")`},
	{"quoted-alias", `CREATE TABLE tq (a "decimal"(5, 2))`},
	{"quoted-alias", `CREATE TABLE tq (a "double precision")`},
	{"quoted-alias", `CREATE TABLE tq (a "character varying"(5))`},
	{"quoted-alias", `CREATE TABLE tq (a "timestamp with time zone")`},
	{"quoted-alias", `CREATE TABLE tq (a pg_catalog."integer")`},
	{"quoted-alias", `CREATE TABLE tq (a "integer"[])`},
	{"quoted-alias", `CREATE TABLE tq (a "int4", b "varchar"(5), c "bool", d "char", e "float8")`},
	{"quoted-alias", `CREATE TABLE tq (a integer, b double precision, c character varying(5), d timestamp with time zone)`},
	{"quoted-alias", `ALTER TABLE "Foo" ADD COLUMN b "smallint"`},
	{"quoted-alias", `ALTER TABLE "Foo" ALTER COLUMN a TYPE "bigint"`},
	{"quoted-alias", `CREATE DOMAIN dq AS "integer"`},
	{"quoted-alias", `CREATE TYPE cq AS (a "real")`},
	{"quoted-alias", `CREATE TYPE rq AS RANGE (subtype = "integer")`},
	{"quoted-alias", `CREATE VIEW vq AS SELECT 1::"integer" AS a`},
	{"quoted-alias", `CREATE FUNCTION fq(a "integer") RETURNS int LANGUAGE sql RETURN a`},
	{"quoted-alias", `CREATE FUNCTION fq() RETURNS "integer" LANGUAGE sql RETURN 1`},
	{"quoted-alias", `CREATE FUNCTION fq() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x "integer"; BEGIN x := 1; RETURN x; END $$`},
}

// retypeFeatures run on programs@retype: ALTER COLUMN TYPE with and without
// USING. PostgreSQL analyzes the USING expression against the table and
// casts its result to the new type by assignment; without USING it casts the
// column itself.
var retypeFeatures = []struct{ kind, statement string }{
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE mood USING t::mood`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN v TYPE mood USING v::mood`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE mood USING notes.t::mood`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE mood USING 'happy'`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN n TYPE mood USING CASE WHEN n > 0 THEN 'happy' ELSE 'sad' END::mood`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE mood`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE mood USING t`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE mood USING n::mood`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE mood USING missing::mood`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE mood USING t::nope`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN m TYPE text`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN m TYPE int USING m::text::int`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING t::int`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING length(t)`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE varchar(3) USING t`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING (SELECT 1)`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING count(*)`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING row_number() OVER ()`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING generate_series(1, 2)`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING $1`},
	{"alter-using", `ALTER TABLE notes ALTER t TYPE mood USING t::mood, ALTER v TYPE mood USING v::mood`},
	{"alter-using", `ALTER TABLE notes ALTER t TYPE mood USING t::mood, ALTER v TYPE int USING length(t)`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING 'not-an-integer'`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING '12'`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN n TYPE json USING JSON_ARRAYAGG(n)`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN n TYPE json USING JSON_OBJECTAGG('k' VALUE n)`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN n TYPE json USING JSON_ARRAYAGG(n) OVER ()`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE text USING tableoid::text`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE varchar(40) USING ctid::text`},
	{"alter-using", `ALTER TABLE notes ALTER COLUMN t TYPE int USING xmin::text::int`},
}

// generatedRetypeFeatures run ALTER COLUMN TYPE on programs@generated, whose
// table has a generated column and columns with defaults. A generated column
// takes no USING, and a default must cast to the new type by assignment
// whatever USING does to the rows.
var generatedRetypeFeatures = []struct{ kind, statement string }{
	{"alter-using", `ALTER TABLE gen ALTER COLUMN b TYPE int USING b::int`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN b TYPE varchar(5)`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN b TYPE int`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN d TYPE int USING length(d)`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN d TYPE varchar(5) USING upper(d)`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN d TYPE varchar(5)`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN e TYPE text USING e::text`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN e TYPE bigint`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN d DROP DEFAULT, ALTER COLUMN d TYPE int USING length(d)`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN d TYPE int USING length(d), ALTER COLUMN d DROP DEFAULT`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN d SET DEFAULT 1, ALTER COLUMN d TYPE int USING length(d)`},
	{"alter-using", `ALTER TABLE gen ALTER COLUMN d DROP DEFAULT, ALTER COLUMN d SET DEFAULT 2`},
}

// identityRetypeFeatures run ALTER COLUMN TYPE on programs@identity's
// identity columns, whose sequences take the new type: an integer type,
// with a bound that was the old type's default moved to the new type's.
var identityRetypeFeatures = []struct{ kind, statement string }{
	{"alter-identity", `ALTER TABLE ident ALTER COLUMN id TYPE bigint`},
	{"alter-identity", `ALTER TABLE ident ALTER COLUMN id TYPE smallint`},
	{"alter-identity", `ALTER TABLE ident ALTER COLUMN b TYPE bigint`},
	{"alter-identity", `ALTER TABLE ident ALTER COLUMN c TYPE int`},
	{"alter-identity", `ALTER TABLE ident ALTER COLUMN id TYPE numeric`},
	{"alter-identity", `ALTER TABLE ident ALTER COLUMN id TYPE text`},
	{"alter-identity", `ALTER TABLE ident ALTER COLUMN id TYPE bigint USING id * 2`},
}

// identityOptionFeatures set the sequence options of programs@identity's
// identity columns, through the column and through the sequence, and create
// identity columns with options.
var identityOptionFeatures = []struct{ kind, statement string }{
	{"identity-options", `ALTER TABLE ident ALTER COLUMN id SET INCREMENT BY 5`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN id SET MINVALUE 0`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN b SET MAXVALUE 50`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN b SET MAXVALUE 0`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN id SET MAXVALUE 2147483648`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN id SET START WITH 7`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN id SET CACHE 10`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN c SET CYCLE`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN b SET INCREMENT BY -1`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN id SET GENERATED BY DEFAULT SET INCREMENT BY 2 SET NO CYCLE`},
	{"identity-options", `ALTER TABLE ident ALTER COLUMN id RESTART WITH 5`},
	{"identity-options", `ALTER SEQUENCE ident_id_seq INCREMENT BY 3`},
	{"identity-options", `ALTER SEQUENCE ident_b_seq MAXVALUE 10 CYCLE`},
	{"identity-options", `ALTER TABLE ident ADD COLUMN d bigint GENERATED ALWAYS AS IDENTITY (START WITH 100 INCREMENT BY -1 MINVALUE 10 MAXVALUE 100)`},
	{"identity-options", `CREATE TABLE ident2 (id smallint GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -2 CACHE 4 CYCLE))`},
}

// cascadeFeatures drop, on programs@cascade, the functions and types that
// columns, defaults, generated columns, checks and indexes use. CASCADE takes
// the default, the column or the constraint, not the table, except a table
// partitioned by such a column.
var cascadeFeatures = []struct{ kind, statement string }{
	{"cascade", `DROP FUNCTION f_one()`},
	{"cascade", `DROP FUNCTION f_one() CASCADE`},
	{"cascade", `DROP FUNCTION f_txt(int) CASCADE`},
	{"cascade", `DROP FUNCTION f_one(), f_txt(int) CASCADE`},
	{"cascade", `DROP TYPE feel`},
	{"cascade", `DROP TYPE feel CASCADE`},
	{"cascade", `DROP DOMAIN feel_d CASCADE`},
	{"cascade", `DROP TYPE feel_pair CASCADE`},
	{"cascade", `DROP TYPE feel, feel_pair CASCADE`},
	{"cascade", `DROP TABLE t_row CASCADE`},
	{"cascade", `DROP TABLE t_base CASCADE`},
}
