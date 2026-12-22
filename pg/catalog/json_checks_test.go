package catalog

import "testing"

// TestSQLJSONChecks pins what the SQL/JSON constructors, IS JSON and the
// SQL/JSON query functions refuse at parse analysis, each code what
// PostgreSQL 16.16, 17.12 and 18.7 answered (17 and 18 alike). The query
// functions, JSON() and JSON_SERIALIZE() are 17 and later.
func TestSQLJSONChecks(t *testing.T) {
	setup := `CREATE TABLE t (a int, b text, j jsonb, by bytea);`
	view := func(expr string) string { return "CREATE VIEW v AS SELECT " + expr + " AS x FROM t" }
	all := []Version{PG16, PG17, PG18}
	from17 := []Version{PG17, PG18}
	for _, tc := range []struct {
		stmt     string
		want     string
		releases []Version
	}{
		// JSON_ARRAY, JSON_OBJECT and JSON_ARRAYAGG arguments.
		{view("JSON_ARRAY(1 FORMAT JSON)"), CodeDatatypeMismatch, all},
		{view("JSON_OBJECT('k' : 1 FORMAT JSON)"), CodeDatatypeMismatch, all},
		{view("JSON_ARRAYAGG(a FORMAT JSON)"), CodeDatatypeMismatch, all},
		{view(`JSON_ARRAY('[1]'::json FORMAT JSON ENCODING UTF8)`), CodeDatatypeMismatch, all},
		{view(`JSON_ARRAY('[1]'::jsonb FORMAT JSON)`), "", all},
		{view(`JSON_ARRAY(by FORMAT JSON ENCODING UTF16)`), "", all},
		{view(`JSON_ARRAY('x'::name FORMAT JSON)`), "", all},
		{view(`JSON_ARRAY('[1]' FORMAT JSON)`), "", all},
		{view(`JSON_ARRAY(point(1, 1))`), "", all},
		// Their RETURNING clause, read after the arguments.
		{view("JSON_OBJECT(RETURNING SETOF text)"), CodeFeatureNotSupported, all},
		{view("JSON_ARRAY(1 RETURNING record)"), CodeFeatureNotSupported, from17},
		{view("JSON_ARRAY(1 RETURNING record)"), CodeCannotCoerce, []Version{PG16}},
		{view("JSON_ARRAY(1 RETURNING integer FORMAT JSON)"), CodeCannotCoerce, all},
		{view("JSON_ARRAY(1 RETURNING text FORMAT JSON ENCODING UTF8)"), CodeFeatureNotSupported, all},
		{view("JSON_ARRAY(1 RETURNING json FORMAT JSON ENCODING UTF8)"), CodeFeatureNotSupported, all},
		{view("JSON_ARRAY(1 RETURNING bytea FORMAT JSON ENCODING UTF8)"), "", all},
		{view("JSON_ARRAY(1 RETURNING bytea FORMAT JSON ENCODING UTF32)"), CodeFeatureNotSupported, all},
		{view("JSON_ARRAY(1 RETURNING jsonb FORMAT JSON)"), "", all},
		{view("JSON_ARRAY(1 FORMAT JSON RETURNING text FORMAT JSON ENCODING UTF16)"), CodeDatatypeMismatch, all},
		{view("JSON_ARRAY(1 RETURNING SETOF no_such_type)"), CodeUndefinedObject, all},
		// JSON_ARRAY(query) counts the query's columns before it is a subquery.
		{"CREATE TABLE t2 (c json DEFAULT JSON_ARRAY(SELECT 1, 2))", CodeSyntaxError, all},
		{"CREATE TABLE t2 (c json DEFAULT JSON_ARRAY(SELECT 1))", CodeFeatureNotSupported, all},
		{view("JSON_ARRAY(SELECT nosuch, 2)"), CodeUndefinedColumn, all},
		// IS JSON.
		{view("1 IS JSON"), CodeDatatypeMismatch, all},
		{view("'1' IS JSON"), "", all},
		{view("'x'::name IS JSON"), "", all},
		{view("by IS JSON"), "", all},
		// JSON_QUERY, JSON_VALUE and JSON_EXISTS read their document as jsonb.
		{view("JSON_QUERY(point(1, 1), '$')"), CodeCannotCoerce, from17},
		{view("JSON_VALUE(1, '$')"), CodeCannotCoerce, from17},
		{view("JSON_QUERY(by, '$')"), CodeCannotCoerce, from17},
		{view("JSON_QUERY(1 FORMAT JSON, '$')"), CodeCannotCoerce, from17},
		{view("JSON_QUERY('x'::name, '$')"), "", from17},
		{view("JSON_EXISTS(b, '$')"), "", from17},
		{view("JSON_QUERY(j, '$' PASSING point(1, 1) AS p)"), "", from17},
		{view("JSON_QUERY(j, '$' RETURNING integer FORMAT JSON)"), CodeFeatureNotSupported, from17},
		{view("JSON_QUERY(j, '$' RETURNING text FORMAT JSON)"), "", from17},
		{view("JSON_QUERY(j, '$' RETURNING text FORMAT JSON ENCODING UTF8)"), CodeFeatureNotSupported, from17},
		{view("JSON_QUERY(j, '$' RETURNING SETOF text)"), CodeFeatureNotSupported, from17},
		{view("JSON_QUERY(j, '$' RETURNING record)"), CodeFeatureNotSupported, from17},
		{view("JSON_VALUE(j, '$' RETURNING text FORMAT JSON)"), CodeSyntaxError, from17},
		{view("JSON_VALUE(point(1, 1), '$' RETURNING text FORMAT JSON)"), CodeSyntaxError, from17},
		{"CREATE VIEW v AS SELECT * FROM JSON_TABLE(point(1, 1), '$' COLUMNS (c int PATH '$')) jt", CodeCannotCoerce, from17},
		// A DEFAULT behavior.
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT CASE WHEN true THEN 1 END ON ERROR)"), CodeDatatypeMismatch, from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT NULLIF(1, 2) ON ERROR)"), CodeDatatypeMismatch, from17},
		{view("JSON_VALUE(j, '$' RETURNING date DEFAULT current_date ON ERROR)"), CodeDatatypeMismatch, from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT (SELECT 1) ON ERROR)"), CodeDatatypeMismatch, from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT count(*) ON ERROR)"), CodeDatatypeMismatch, from17},
		{view("JSON_VALUE(j, '$' RETURNING text DEFAULT (CASE WHEN true THEN 'a'::varchar END)::text ON ERROR)"), CodeDatatypeMismatch, from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT CASE WHEN a > 0 THEN 1 END ON ERROR)"), CodeDatatypeMismatch, from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT 1 + 1 ON ERROR)"), "", from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT 1::int8 ON ERROR)"), "", from17},
		{view("JSON_VALUE(j, '$' RETURNING text DEFAULT now()::text ON ERROR)"), "", from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT generate_series(1, 2) ON ERROR)"), CodeDatatypeMismatch, from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT generate_series(1, a) ON ERROR)"), CodeDatatypeMismatch, from17},
		{view(`JSON_VALUE(j, '$' RETURNING text DEFAULT 'b' COLLATE "C" ON ERROR)`), CodeCollationMismatch, from17},
		{view(`JSON_VALUE(j, '$' RETURNING text DEFAULT 'b' COLLATE "default" ON ERROR)`), "", from17},
		{view(`JSON_VALUE(j, '$' RETURNING text DEFAULT lower('B' COLLATE "C") ON ERROR)`), "", from17},
		{view("JSON_VALUE(j, '$' RETURNING name DEFAULT 'x'::text ON ERROR)"), CodeCollationMismatch, from17},
		{view(`JSON_VALUE(j, '$' RETURNING int DEFAULT '1' COLLATE "C" ON ERROR)`), "", from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT point(1, 1) ON ERROR)"), CodeCannotCoerce, from17},
		{view("JSON_VALUE(j, '$' RETURNING bit(3) DEFAULT 5 ON ERROR)"), CodeCannotCoerce, from17},
		{view("JSON_VALUE(j, '$' RETURNING varchar(3) DEFAULT 12345 ON ERROR)"), "", from17},
		{view("JSON_VALUE(j, '$' RETURNING int DEFAULT '1'::jsonb ON ERROR)"), "", from17},
		{view("JSON_VALUE(j, '$' RETURNING date DEFAULT true ON ERROR)"), "", from17},
		{view("JSON_VALUE(j, '$' RETURNING point DEFAULT NULL ON ERROR)"), "", from17},
		{view("JSON_QUERY(j, '$' DEFAULT point(1, 1) ON EMPTY)"), CodeCannotCoerce, from17},
		// JSON() and JSON_SERIALIZE().
		{view("JSON('{}'::jsonb WITH UNIQUE KEYS)"), CodeDatatypeMismatch, from17},
		{view("JSON(1 WITH UNIQUE KEYS)"), CodeDatatypeMismatch, from17},
		{view("JSON('{}'::name WITH UNIQUE KEYS)"), "", from17},
		{view("JSON(by WITH UNIQUE KEYS)"), "", from17},
		{view("JSON('{}'::text FORMAT JSON ENCODING UTF8 WITH UNIQUE KEYS)"), CodeFeatureNotSupported, from17},
		{view("JSON('{}'::text FORMAT JSON ENCODING UTF8)"), CodeDatatypeMismatch, from17},
		{view("JSON(1)"), CodeCannotCoerce, from17},
		{view("JSON('{}'::jsonb)"), "", from17},
		{view("JSON_SERIALIZE(1)"), CodeDatatypeMismatch, from17},
		{view("JSON_SERIALIZE('{}'::json RETURNING SETOF text)"), CodeFeatureNotSupported, from17},
		{view("JSON_SERIALIZE('{}'::json RETURNING varchar FORMAT JSON)"), "", from17},
		{view("JSON_SERIALIZE('{}'::json RETURNING text FORMAT JSON ENCODING UTF8)"), CodeFeatureNotSupported, from17},
		{view("JSON_SERIALIZE('{}'::json RETURNING record)"), CodeFeatureNotSupported, from17},
	} {
		for _, v := range tc.releases {
			if got, _ := execCodeVersion(t, v, setup, tc.stmt); got != tc.want {
				t.Errorf("PG%d %s: code %q, want %q", v, tc.stmt, got, tc.want)
			}
		}
	}
}

// TestSQLJSONConstructorResultType pins that a SQL/JSON constructor without
// RETURNING returns jsonb when an argument, a key included, is jsonb, and
// json otherwise, as PostgreSQL 16.16 and 18.7 typed these views' columns.
//
// pg: src/backend/parser/parse_expr.c — transformJsonConstructorOutput
func TestSQLJSONConstructorResultType(t *testing.T) {
	want := map[string]uint32{
		"arr_b": JSONBOID, "arr": JSONOID, "obj_b": JSONBOID, "obj_kb": JSONBOID,
		"agg_b": JSONBOID, "agg": JSONOID, "oagg_b": JSONBOID,
	}
	for _, v := range []Version{PG16, PG18} {
		code, c := execCodeVersion(t, v, `CREATE TABLE t (a int, j jsonb);`, `
			CREATE VIEW v1 AS SELECT JSON_ARRAY(j) AS arr_b, JSON_ARRAY(a) AS arr, JSON_OBJECT('k' : j) AS obj_b, JSON_OBJECT(j : 1) AS obj_kb FROM t;
			CREATE VIEW v2 AS SELECT JSON_ARRAYAGG(j) AS agg_b, JSON_ARRAYAGG(a) AS agg, JSON_OBJECTAGG('k' : j) AS oagg_b FROM t`)
		if code != "" {
			t.Fatalf("PG%d: code %s", v, code)
		}
		for _, name := range []string{"v1", "v2"} {
			for _, col := range c.GetRelation("public", name).Columns {
				if col.TypeOID != want[col.Name] {
					t.Errorf("PG%d %s.%s: type %d, want %d", v, name, col.Name, col.TypeOID, want[col.Name])
				}
			}
		}
	}
}
