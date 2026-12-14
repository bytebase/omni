package catalog

import (
	"slices"
	"strings"
	"testing"
)

// TestAnalyzeOutputColumns holds each query form to its output columns: each
// column's name and type, and the table columns it reads directly.
func TestAnalyzeOutputColumns(t *testing.T) {
	c, err := LoadSQL(`
		CREATE TABLE t (id int, parent_id int, name text, v varchar(20), amount numeric(10, 2), flag bool, tags text[], data jsonb, created_at timestamptz);
		CREATE TABLE u (id int, label text, "level" int, "LEVEL" int);`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		sql     string
		want    []string
		wantErr string
	}{
		{`SELECT ARRAY[id, 2] AS a, ROW(id, name) AS r, tags[1] AS first_tag FROM t`, []string{`a integer[] <- t.id`, `r record <- t.id, t.name`, `first_tag text <- t.tags`}, ""},
		{`SELECT name COLLATE "C" AS c, v COLLATE "C" FROM t`, []string{`c text <- t.name`, `v character varying(20) <- t.v`}, ""},
		{`SELECT current_user, current_date, current_timestamp, localtime`, []string{`current_user name`, `current_date date`, `current_timestamp timestamp with time zone`, `localtime time without time zone`}, ""},
		{`SELECT NOT flag AS n, flag IS TRUE AS b, id IS DISTINCT FROM 1 AS d, name IS NOT NULL AS h FROM t`, []string{`n boolean <- t.flag`, `b boolean <- t.flag`, `d boolean <- t.id`, `h boolean <- t.name`}, ""},
		{`SELECT v = name AS eq, id::text, NULL::bool, id::float8, id::numeric(10, 2), NULL::date, NULL::timestamp, NULL::timestamptz, NULL::tsvector FROM t`, []string{`eq boolean <- t.name, t.v`, `id text <- t.id`, `bool boolean`, `id double precision <- t.id`, `id numeric(10,2) <- t.id`, `date date`, `timestamp timestamp without time zone`, `timestamptz timestamp with time zone`, `tsvector tsvector`}, ""},
		{`SELECT COALESCE(name, 'unknown') AS c, CASE WHEN amount > 100 THEN 'high' ELSE name END AS tier, amount * 1.1 AS m, NULLIF(name, '') AS n, GREATEST(amount, 0) AS g FROM t`, []string{`c text <- t.name`, `tier text <- t.amount, t.name`, `m numeric <- t.amount`, `n text <- t.name`, `g numeric <- t.amount`}, ""},
		{`SELECT DISTINCT ON (name) name, id FROM t ORDER BY name, id`, []string{`name text <- t.name`, `id integer <- t.id`}, ""},
		{`SELECT DISTINCT id FROM t`, []string{`id integer <- t.id`}, ""},
		{`SELECT t.id, s.label FROM t, LATERAL (SELECT u.label FROM u WHERE u.id = t.id) s`, []string{`id integer <- t.id`, `label text`}, ""},
		{`WITH c(a, b) AS (SELECT id, name FROM t), d AS (SELECT id, label FROM u) SELECT c.a, c.b, d.label FROM c JOIN d ON c.a = d.id`, []string{`a integer`, `b text`, `label text`}, ""},
		{`SELECT id, row_number() OVER (PARTITION BY name ORDER BY id DESC) AS rn, sum(amount) OVER w AS s FROM t WINDOW w AS (PARTITION BY name)`, []string{`id integer <- t.id`, `rn bigint`, `s numeric <- t.amount`}, ""},
		{`SELECT name, sum(amount) AS s FROM t GROUP BY ROLLUP(name)`, []string{`name text <- t.name`, `s numeric <- t.amount`}, ""},
		{`SELECT name, v, sum(id) AS s FROM t GROUP BY CUBE(name, v)`, []string{`name text <- t.name`, `v character varying(20) <- t.v`, `s bigint <- t.id`}, ""},
		{`SELECT name, v, sum(id) AS s FROM t GROUP BY GROUPING SETS((name), (v), ())`, []string{`name text <- t.name`, `v character varying(20) <- t.v`, `s bigint <- t.id`}, ""},
		{`SELECT name, GROUPING(name) AS g, CASE WHEN GROUPING(name) = 1 THEN 'all' ELSE name END AS l FROM t GROUP BY ROLLUP(name)`, []string{`name text <- t.name`, `g integer <- t.name`, `l text <- t.name`}, ""},
		{`SELECT name, count(*) AS n FROM t GROUP BY ALL`, []string{`name text <- t.name`, `n bigint`}, ""},
		{`SELECT xmlelement(name "row", name) AS e, xmlforest(name AS "n", v) AS f, xmlconcat(xmlelement(name "a", name), xmlelement(name "b", v)) AS c FROM t`, []string{`e xml <- t.name`, `f xml <- t.name, t.v`, `c xml <- t.name, t.v`}, ""},
		{`SELECT xmlparse(document '<doc/>') AS p, xmlpi(name "php") AS i, xmlserialize(content xmlelement(name "r", name) AS text) AS s FROM t`, []string{`p xml`, `i xml`, `s text <- t.name`}, ""},
		{`SELECT t.id FROM t TABLESAMPLE BERNOULLI(10)`, []string{`id integer <- t.id`}, ""},
		{`SELECT t.id FROM t TABLESAMPLE SYSTEM(50) REPEATABLE (42)`, []string{`id integer <- t.id`}, ""},
		{`SELECT data IS JSON AS j, data IS JSON OBJECT AS o, data IS JSON ARRAY AS a, data IS JSON SCALAR AS s FROM t`, []string{`j boolean <- t.data`, `o boolean <- t.data`, `a boolean <- t.data`, `s boolean <- t.data`}, ""},
		{`SELECT JSON_VALUE(data, '$.key') AS v, JSON_QUERY(data, '$.arr') AS q, JSON_EXISTS(data, '$.key') AS e, JSON_OBJECT('key': name) AS o FROM t`, []string{`v text <- t.data`, `q jsonb <- t.data`, `e boolean <- t.data`, `o json <- t.name`}, ""},
		{`SELECT id FROM t FOR UPDATE OF t SKIP LOCKED`, []string{`id integer <- t.id`}, ""},
		{`SELECT id, level FROM t WHERE level < 4 START WITH parent_id IS NULL CONNECT BY PRIOR id = parent_id`, []string{`id integer <- t.id`, `level integer`}, ""},
		{`SELECT "LEVEL" FROM u CONNECT BY PRIOR id = id`, []string{`LEVEL integer <- u.LEVEL`}, ""},
		{`SELECT "level" FROM u CONNECT BY PRIOR id = id`, []string{`level integer <- u.level`}, ""},
		{`SELECT "level" FROM t CONNECT BY id > 0`, nil, `ERROR: column "level" does not exist (SQLSTATE 42703)`},
		{`SELECT (u).label FROM u`, nil, `ERROR: column "u" does not exist (SQLSTATE 42703)`},
		{`SELECT id FROM t, u`, nil, `ERROR: column reference "id" is ambiguous (SQLSTATE 42702)`},
		{`SELECT id FROM t UNION SELECT name FROM t`, nil, `UNION types int4 and text cannot be matched`},
		{`SELECT nope FROM t`, nil, `ERROR: column "nope" does not exist (SQLSTATE 42703)`},
		{`SELECT id FROM missing.t`, nil, `ERROR: schema "missing" does not exist (SQLSTATE 3F000)`},
	} {
		q, err := analyzeWithOptions(t, c, tc.sql, AnalyzeOptions{})
		if tc.wantErr != "" {
			if err == nil || err.Error() != tc.wantErr {
				t.Errorf("%s: error %v, want %s", tc.sql, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", tc.sql, err)
			continue
		}
		var got []string
		for _, te := range nonJunkTargetEntries(q.TargetList) {
			col := te.ResName + " " + c.FormatType(te.Expr.exprType(), te.Expr.exprTypMod())
			if reads := readColumns(q, te.Expr); len(reads) > 0 {
				col += " <- " + strings.Join(reads, ", ")
			}
			got = append(got, col)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s:\n got %q\nwant %q", tc.sql, got, tc.want)
		}
	}
}
