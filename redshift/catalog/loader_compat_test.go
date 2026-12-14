package catalog

import "testing"

type loaderCompatCase struct {
	name string
	sql  string
}

func loaderCompatRejectCases() []loaderCompatCase {
	return []loaderCompatCase{
		{
			name: "partitioned_zero_column_table_expression_key_rejected",
			sql:  `CREATE TABLE zc () PARTITION BY LIST (());`,
		},
		{
			name: "explicit_variadic_rejects_non_array_argument",
			sql: `
				CREATE FUNCTION count_variadic(VARIADIC nums integer[])
				RETURNS integer
				LANGUAGE sql
				AS 'SELECT cardinality(nums)';
				CREATE VIEW v_bad_variadic AS
					SELECT count_variadic(VARIADIC 1) AS value;
			`,
		},
		{
			name: "user_variadic_function_zero_args_rejected",
			sql: `
				CREATE FUNCTION count_variadic(VARIADIC nums integer[])
				RETURNS integer
				LANGUAGE sql
				AS 'SELECT cardinality(nums)';
				CREATE VIEW v_variadic_zero AS
					SELECT count_variadic() AS value;
			`,
		},
		{
			name: "recursive_cte_self_reference_without_union_rejected",
			sql: `
				CREATE VIEW v_bad_recursive AS
					WITH RECURSIVE r(n) AS (SELECT n + 1 FROM r)
					SELECT n FROM r;
			`,
		},
		{
			name: "cte_column_aliases_more_than_output_rejected",
			sql: `
				CREATE VIEW v_bad_cte_alias AS
					WITH c(a, b) AS (SELECT 1)
					SELECT a FROM c;
			`,
		},
		{
			name: "non_lateral_subquery_references_prior_from_item_rejected",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_bad_non_lateral AS
					SELECT s.id
					FROM base_items b,
					     (SELECT b.id AS id) s;
			`,
		},
		{
			name: "view_column_aliases_more_than_output_rejected",
			sql:  `CREATE VIEW v_bad_alias(a, b) AS SELECT 1;`,
		},
		{
			name: "view_duplicate_output_column_names_rejected",
			sql:  `CREATE VIEW v_dupe_cols AS SELECT 1 AS id, 2 AS id;`,
		},
	}
}

func loaderCompatAcceptCases() []loaderCompatCase {
	return []loaderCompatCase{
		{
			name: "zero_column_table",
			sql:  `CREATE TABLE zc ();`,
		},
		{
			name: "zero_column_table_in_schema",
			sql: `
				CREATE SCHEMA loader_s1;
				CREATE TABLE loader_s1.zc ();
			`,
		},
		{
			name: "zero_column_table_view_star",
			sql: `
				CREATE TABLE zc ();
				CREATE VIEW v_zc AS SELECT * FROM zc;
			`,
		},
		{
			name: "returns_table_plpgsql",
			sql: `
				CREATE FUNCTION f()
				RETURNS TABLE(id integer, name text)
				LANGUAGE plpgsql
				AS $$
				BEGIN
					RETURN QUERY SELECT 1, 'one'::text;
				END
				$$;
			`,
		},
		{
			name: "returns_table_single_column_plpgsql",
			sql: `
				CREATE FUNCTION f()
				RETURNS TABLE(id integer)
				LANGUAGE plpgsql
				AS $$
				BEGIN
					RETURN QUERY SELECT 1;
				END
				$$;
			`,
		},
		{
			name: "returns_table_qualified_column_types",
			sql: `
				CREATE FUNCTION f()
				RETURNS TABLE(id pg_catalog.int4, name pg_catalog.text)
				LANGUAGE plpgsql
				AS $$
				BEGIN
					RETURN QUERY SELECT 1, 'one'::text;
				END
				$$;
			`,
		},
		{
			name: "temporary_zero_column_table",
			sql:  `CREATE TEMPORARY TABLE zc ();`,
		},
		{
			name: "unlogged_zero_column_table",
			sql:  `CREATE UNLOGGED TABLE zc ();`,
		},
		{
			name: "create_table_as_zero_output_columns",
			sql:  `CREATE TABLE zc AS SELECT;`,
		},
		{
			name: "create_view_zero_output_columns",
			sql:  `CREATE VIEW v_zc AS SELECT;`,
		},
		{
			name: "column_default_function_dependency",
			sql: `
				CREATE FUNCTION next_code() RETURNS integer LANGUAGE sql AS 'SELECT 1';
				CREATE TABLE t (
					code integer DEFAULT next_code()
				);
			`,
		},
		{
			name: "check_constraint_function_dependency",
			sql: `
				CREATE FUNCTION is_positive(x integer) RETURNS boolean LANGUAGE sql AS 'SELECT $1 > 0';
				CREATE TABLE t (
					x integer CHECK (is_positive(x))
				);
			`,
		},
		{
			name: "view_concat_ws_variadic_builtin",
			sql: `
				CREATE TABLE items (a text, b integer);
				CREATE VIEW v_items AS
					SELECT concat_ws('-', a, b) AS label
					FROM items;
			`,
		},
		{
			name: "view_concat_ws_unknown_literals",
			sql: `
				CREATE VIEW v_items AS
					SELECT concat_ws('-', 'a', 'b', 'c') AS label;
			`,
		},
		{
			name: "view_concat_ws_mixed_types",
			sql: `
				CREATE TABLE items (a text, b integer, c uuid, d timestamp);
				CREATE VIEW v_items AS
					SELECT concat_ws('-', a, b, c, d) AS label
					FROM items;
			`,
		},
		{
			name: "view_jsonb_build_object_variadic_builtin",
			sql: `
				CREATE TABLE items (id integer, name text);
				CREATE VIEW v_items AS
					SELECT jsonb_build_object('id', id, 'name', name) AS payload
					FROM items;
			`,
		},
		{
			name: "view_concat_variadic_builtin",
			sql: `
				CREATE TABLE items (a text, b integer, c timestamp);
				CREATE VIEW v_items AS
					SELECT concat(a, b, c) AS label
					FROM items;
			`,
		},
		{
			name: "view_format_variadic_builtin",
			sql: `
				CREATE TABLE items (a text, b integer);
				CREATE VIEW v_items AS
					SELECT format('%s %s', a, b) AS label
					FROM items;
			`,
		},
		{
			name: "view_json_build_object_variadic_builtin",
			sql: `
				CREATE TABLE items (id integer, name text);
				CREATE VIEW v_items AS
					SELECT json_build_object('id', id, 'name', name) AS payload
					FROM items;
			`,
		},
		{
			name: "view_json_build_array_variadic_builtin",
			sql: `
				CREATE TABLE items (id integer, name text);
				CREATE VIEW v_items AS
					SELECT json_build_array(id, name) AS payload
					FROM items;
			`,
		},
		{
			name: "view_jsonb_build_array_variadic_builtin",
			sql: `
				CREATE TABLE items (id integer, name text);
				CREATE VIEW v_items AS
					SELECT jsonb_build_array(id, name) AS payload
					FROM items;
			`,
		},
		{
			name: "view_user_function_default_argument",
			sql: `
				CREATE FUNCTION add_default(a integer, b integer DEFAULT 1)
				RETURNS integer
				LANGUAGE sql
				AS 'SELECT a + b';
				CREATE VIEW v_default_arg AS
					SELECT add_default(2) AS value;
			`,
		},
		{
			name: "view_user_variadic_function_expanded_arguments",
			sql: `
				CREATE FUNCTION count_variadic(VARIADIC nums integer[])
				RETURNS integer
				LANGUAGE sql
				AS 'SELECT cardinality(nums)';
				CREATE VIEW v_variadic_arg AS
					SELECT count_variadic(1, 2, 3) AS value;
			`,
		},
		{
			name: "view_user_variadic_function_explicit_array",
			sql: `
				CREATE FUNCTION count_variadic(VARIADIC nums integer[])
				RETURNS integer
				LANGUAGE sql
				AS 'SELECT cardinality(nums)';
				CREATE VIEW v_variadic_arg AS
					SELECT count_variadic(VARIADIC ARRAY[1, 2, 3]::integer[]) AS value;
			`,
		},
		{
			name: "view_user_variadic_function_one_arg",
			sql: `
				CREATE FUNCTION count_variadic(VARIADIC nums integer[])
				RETURNS integer
				LANGUAGE sql
				AS 'SELECT cardinality(nums)';
				CREATE VIEW v_variadic_one AS
					SELECT count_variadic(1) AS value;
			`,
		},
		{
			name: "view_user_variadic_function_mixed_coercible_args",
			sql: `
				CREATE FUNCTION count_variadic(VARIADIC nums bigint[])
				RETURNS integer
				LANGUAGE sql
				AS 'SELECT cardinality(nums)';
				CREATE VIEW v_variadic_mixed AS
					SELECT count_variadic(1::smallint, 2::integer, 3::bigint) AS value;
			`,
		},
		{
			name: "view_user_variadic_function_explicit_null_array",
			sql: `
				CREATE FUNCTION count_variadic(VARIADIC nums integer[])
				RETURNS integer
				LANGUAGE sql
				AS 'SELECT cardinality(nums)';
				CREATE VIEW v_variadic_null AS
					SELECT count_variadic(VARIADIC NULL::integer[]) AS value;
			`,
		},
		{
			name: "view_jsonb_extract_with_unnest_text_alias_column",
			sql: `
				CREATE TABLE docs (data jsonb);
				CREATE VIEW v_docs AS
					SELECT d.data ->> c.col_name AS value
					FROM docs d,
					     unnest(ARRAY['name', 'status']::text[]) AS c(col_name);
			`,
		},
		{
			name: "view_jsonb_extract_with_unnest_varchar_alias_column",
			sql: `
				CREATE TABLE docs (data jsonb);
				CREATE VIEW v_docs AS
					SELECT d.data ->> c.col_name AS value
					FROM docs d,
					     unnest(ARRAY['name', 'status']::varchar[]) AS c(col_name);
			`,
		},
		{
			name: "view_jsonb_extract_with_cte_alias_column",
			sql: `
				CREATE TABLE docs (data jsonb);
				CREATE VIEW v_docs AS
					WITH c(col_name) AS (SELECT 'name'::text)
					SELECT d.data ->> c.col_name AS value
					FROM docs d, c;
			`,
		},
		{
			name: "view_unnest_integer_alias_column",
			sql: `
				CREATE VIEW v_nums AS
					SELECT n.value + 1 AS next_value
					FROM unnest(ARRAY[1, 2, 3]::integer[]) AS n(value);
			`,
		},
		{
			name: "view_unnest_bigint_alias_column",
			sql: `
				CREATE VIEW v_nums AS
					SELECT n.value + 1 AS next_value
					FROM unnest(ARRAY[1, 2, 3]::bigint[]) AS n(value);
			`,
		},
		{
			name: "view_unnest_uuid_alias_column",
			sql: `
				CREATE VIEW v_ids AS
					SELECT n.value::text AS id_text
					FROM unnest(ARRAY['00000000-0000-0000-0000-000000000001']::uuid[]) AS n(value);
			`,
		},
		{
			name: "view_unnest_jsonb_alias_column",
			sql: `
				CREATE VIEW v_payloads AS
					SELECT n.value ->> 'name' AS name
					FROM unnest(ARRAY['{"name":"one"}'::jsonb]::jsonb[]) AS n(value);
			`,
		},
		{
			name: "view_array_polymorphic_builtins",
			sql: `
				CREATE VIEW v_arrays AS
					SELECT
						array_length(ARRAY[1, 2, 3]::integer[], 1) AS len,
						array_position(ARRAY['a', 'b']::text[], 'b') AS text_pos,
						array_position(ARRAY[1, 2, 3]::integer[], 2) AS int_pos,
						array_append(ARRAY[1, 2]::integer[], 3) AS appended,
						array_prepend(0, ARRAY[1, 2]::integer[]) AS prepended;
			`,
		},
		{
			name: "view_anycompatible_common_type_builtins",
			sql: `
				CREATE VIEW v_common AS
					SELECT
						coalesce(NULL, 1, 2::bigint) AS c,
						greatest(1, 2::bigint) AS g,
						least(1, 2::bigint) AS l;
			`,
		},
		{
			name: "view_record_returning_builtin_alias_columns",
			sql: `
				CREATE VIEW v_each AS
					SELECT e.key, e.value
					FROM jsonb_each_text('{"a":"b"}'::jsonb) AS e(key, value);
			`,
		},
		{
			name: "view_record_returning_user_function_alias_columns",
			sql: `
				CREATE FUNCTION loader_pair(OUT id integer, OUT name text)
				RETURNS record
				LANGUAGE sql
				AS 'SELECT 1, ''one''';
				CREATE VIEW v_pair AS
					SELECT p.id, p.name
					FROM loader_pair() AS p(id, name);
			`,
		},
		{
			name: "view_returns_table_function_alias_columns",
			sql: `
				CREATE FUNCTION loader_table()
				RETURNS TABLE(id integer, name text)
				LANGUAGE sql
				AS 'SELECT 1, ''one''';
				CREATE VIEW v_table AS
					SELECT t.id, t.name
					FROM loader_table() AS t(id, name);
			`,
		},
		{
			name: "view_srf_alias_column_list",
			sql: `
				CREATE VIEW v_srf AS
					SELECT x.value + 1 AS next_value
					FROM generate_series(1, 3) AS x(value);
			`,
		},
		{
			name: "view_unknown_literal_and_default_resolution",
			sql: `
				CREATE FUNCTION loader_default_one(a integer, b integer DEFAULT 1)
				RETURNS integer LANGUAGE sql AS 'SELECT a + b';
				CREATE FUNCTION loader_default_two(a integer, b integer DEFAULT 1, c integer DEFAULT 2)
				RETURNS integer LANGUAGE sql AS 'SELECT a + b + c';
				CREATE FUNCTION loader_text_arg(a text) RETURNS text LANGUAGE sql AS 'SELECT a';
				CREATE FUNCTION loader_int_arg(a integer) RETURNS integer LANGUAGE sql AS 'SELECT a';
				CREATE FUNCTION loader_null_arg(a text, b integer DEFAULT 1) RETURNS text LANGUAGE sql AS 'SELECT a';
				CREATE VIEW v_resolve AS
					SELECT
						loader_default_one(1) AS d1,
						loader_default_two(1) AS d2,
						loader_text_arg('x') AS text_value,
						loader_int_arg(1) AS int_value,
						loader_null_arg(NULL) AS null_value;
			`,
		},
		{
			name: "view_operator_resolution_matrix",
			sql: `
				CREATE TABLE op_items (
					j json,
					jb jsonb,
					t text,
					i integer,
					b bigint,
					n numeric,
					d date,
					ts timestamp,
					ia integer[],
					r int4range
				);
				CREATE VIEW v_ops AS
					SELECT
						jb -> 'name' AS jb_obj_text,
						jb -> 0 AS jb_obj_int,
						jb ->> 'name' AS jb_text_text,
						jb ->> 0 AS jb_text_int,
						j -> 'name' AS j_obj_text,
						j ->> 'name' AS j_text_text,
						t || 'x' AS text_unknown_right,
						'x' || t AS text_unknown_left,
						i + b AS int_bigint,
						b + i AS bigint_int,
						n + i AS numeric_int,
						d + 1 AS date_plus_int,
						ts + interval '1 day' AS ts_plus_interval,
						t LIKE 'a%' AS text_like,
						t ILIKE 'a%' AS text_ilike,
						ia @> ARRAY[1]::integer[] AS array_contains,
						jb @> '{"a":1}'::jsonb AS jsonb_contains,
						r && int4range(1, 3) AS range_overlaps
					FROM op_items;
			`,
		},
		{
			name: "view_cte_range_resolution",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_base_items AS
					WITH cte1 AS (SELECT id FROM base_items)
					SELECT id FROM cte1;
			`,
		},
		{
			name: "view_cte_column_alias_resolution",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_base_items AS
					WITH cte1(item_id) AS (SELECT id FROM base_items)
					SELECT item_id FROM cte1;
			`,
		},
		{
			name: "view_cte_shadows_base_table",
			sql: `
				CREATE TABLE cte1 (id integer);
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_base_items AS
					WITH cte1 AS (SELECT id FROM base_items)
					SELECT id FROM cte1;
			`,
		},
		{
			name: "view_multiple_ctes_reference_prior_cte",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_multi_cte AS
					WITH c1 AS (SELECT id FROM base_items),
					     c2 AS (SELECT id + 1 AS next_id FROM c1)
					SELECT next_id FROM c2;
			`,
		},
		{
			name: "view_cte_same_column_names_as_base_table",
			sql: `
				CREATE TABLE base_items (id integer, value text);
				CREATE VIEW v_cte_same_cols AS
					WITH c AS (SELECT id, value FROM base_items)
					SELECT id, value FROM c;
			`,
		},
		{
			name: "view_nested_subquery_references_outer_cte",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_nested_outer_cte AS
					WITH c AS (SELECT id FROM base_items)
					SELECT (SELECT max(id) FROM c) AS max_id;
			`,
		},
		{
			name: "view_nested_with_shadows_outer_cte",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_nested_shadow_cte AS
					WITH c AS (SELECT id FROM base_items)
					SELECT id
					FROM (
						WITH c AS (SELECT 2 AS id)
						SELECT id FROM c
					) s;
			`,
		},
		{
			name: "view_nested_with_references_outer_cte",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_nested_outer_ref AS
					WITH c AS (SELECT id FROM base_items)
					SELECT id
					FROM (
						WITH d AS (SELECT id + 1 AS id FROM c)
						SELECT id FROM d
					) s;
			`,
		},
		{
			name: "view_recursive_cte",
			sql: `
				CREATE VIEW v_recursive AS
					WITH RECURSIVE r(n) AS (
						SELECT 1
						UNION ALL
						SELECT n + 1 FROM r WHERE n < 3
					)
					SELECT n FROM r;
			`,
		},
		{
			name: "view_cte_materialized",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_cte_mat AS
					WITH c AS MATERIALIZED (SELECT id FROM base_items)
					SELECT id FROM c;
			`,
		},
		{
			name: "view_cte_not_materialized",
			sql: `
				CREATE TABLE base_items (id integer);
				CREATE VIEW v_cte_not_mat AS
					WITH c AS NOT MATERIALIZED (SELECT id FROM base_items)
					SELECT id FROM c;
			`,
		},
		{
			name: "view_cte_column_aliases_fewer_than_output",
			sql: `
				CREATE VIEW v_cte_fewer_aliases AS
					WITH c(a) AS (SELECT 1 AS x, 2 AS y)
					SELECT a, y FROM c;
			`,
		},
		{
			name: "view_later_lateral_references_previous_lateral_alias",
			sql: `
				CREATE TABLE lateral_base (id integer);
				CREATE VIEW v_lateral_base AS
					SELECT s2.next_id
					FROM lateral_base b,
					     LATERAL (SELECT b.id AS id) s1,
				     LATERAL (SELECT s1.id + 1 AS next_id) s2;
			`,
		},
		{
			name: "view_cross_join_lateral_references_left",
			sql: `
				CREATE TABLE lateral_base (id integer);
				CREATE VIEW v_cross_lateral AS
					SELECT s.id
					FROM lateral_base b
					CROSS JOIN LATERAL (SELECT b.id AS id) s;
			`,
		},
		{
			name: "view_inner_join_lateral_references_left",
			sql: `
				CREATE TABLE lateral_base (id integer);
				CREATE VIEW v_inner_lateral AS
					SELECT s.id
					FROM lateral_base b
					INNER JOIN LATERAL (SELECT b.id AS id) s ON true;
			`,
		},
		{
			name: "view_lateral_references_multiple_prior_items",
			sql: `
				CREATE TABLE a (id integer);
				CREATE TABLE b (id integer);
				CREATE VIEW v_multi_lateral AS
					SELECT s.sum_id
					FROM a, b,
					     LATERAL (SELECT a.id + b.id AS sum_id) s;
			`,
		},
		{
			name: "view_third_lateral_references_two_prior_lateral_aliases",
			sql: `
				CREATE TABLE lateral_base (id integer);
				CREATE VIEW v_chain_lateral AS
					SELECT s3.total
					FROM lateral_base b,
					     LATERAL (SELECT b.id AS id1) s1,
					     LATERAL (SELECT s1.id1 + 1 AS id2) s2,
					     LATERAL (SELECT s1.id1 + s2.id2 AS total) s3;
			`,
		},
		{
			name: "view_lateral_unnest_references_left",
			sql: `
				CREATE TABLE array_items (id integer, vals integer[]);
				CREATE VIEW v_lateral_unnest AS
					SELECT u.val + array_items.id AS value
					FROM array_items,
					     LATERAL unnest(array_items.vals) AS u(val);
			`,
		},
		{
			name: "view_lateral_generate_series_references_left",
			sql: `
				CREATE TABLE series_items (n integer);
				CREATE VIEW v_lateral_series AS
					SELECT g.x
					FROM series_items,
					     LATERAL generate_series(1, series_items.n) AS g(x);
			`,
		},
		{
			name: "view_rows_from_with_ordinality",
			sql: `
				CREATE VIEW v_rows_from AS
					SELECT x.val, x.ord
					FROM ROWS FROM (unnest(ARRAY['a', 'b']::text[])) WITH ORDINALITY AS x(val, ord);
			`,
		},
		{
			name: "view_lateral_record_coldeflist",
			sql: `
				CREATE TABLE json_items (payload jsonb);
				CREATE VIEW v_lateral_record AS
					SELECT r.id, r.name
					FROM json_items,
					     LATERAL jsonb_to_record(json_items.payload) AS r(id integer, name text);
			`,
		},
		{
			name: "view_lateral_join_scope_nested",
			sql: `
				CREATE TABLE a (id integer);
				CREATE TABLE b (id integer);
				CREATE VIEW v_lateral_join_scope AS
					SELECT s.sum_id
					FROM a
					JOIN b ON true
					JOIN LATERAL (SELECT a.id + b.id AS sum_id) s ON true;
			`,
		},
		{
			name: "view_correlated_subquery_matrix",
			sql: `
				CREATE TABLE parents (id integer);
				CREATE TABLE children (parent_id integer, value integer);
				CREATE VIEW v_correlated AS
					SELECT
						p.id,
						(SELECT max(c.value) FROM children c WHERE c.parent_id = p.id) AS max_value
					FROM parents p
					WHERE EXISTS (SELECT 1 FROM children c WHERE c.parent_id = p.id)
					  AND p.id IN (SELECT c.parent_id FROM children c WHERE c.value > p.id)
					  AND (SELECT count(*) FROM children c WHERE c.parent_id = p.id) > 0;
			`,
		},
		{
			name: "view_nested_correlated_subquery_levels_up_two",
			sql: `
				CREATE TABLE parents (id integer);
				CREATE TABLE children (parent_id integer, value integer);
				CREATE VIEW v_nested_correlated AS
					SELECT p.id
					FROM parents p
					WHERE EXISTS (
						SELECT 1
						FROM children c
						WHERE EXISTS (
							SELECT 1
							WHERE c.parent_id = p.id
						)
					);
			`,
		},
		{
			name: "view_star_from_unnest_alias",
			sql: `
				CREATE VIEW v_star_unnest AS
					SELECT *
					FROM unnest(ARRAY['a', 'b']::text[]) AS u(val);
			`,
		},
		{
			name: "view_star_from_multi_unnest_alias",
			sql: `
				CREATE VIEW v_star_multi_unnest AS
					SELECT *
					FROM unnest(ARRAY[1, 2]::integer[], ARRAY['a', 'b']::text[]) AS u(id, name);
			`,
		},
		{
			name: "view_jsonb_to_record_coldeflist",
			sql: `
				CREATE VIEW v_jsonb_record AS
					SELECT r.id, r.name
					FROM jsonb_to_record('{"id":1,"name":"one"}'::jsonb) AS r(id integer, name text);
			`,
		},
		{
			name: "view_jsonb_to_recordset_coldeflist",
			sql: `
				CREATE VIEW v_jsonb_recordset AS
					SELECT r.id, r.name
					FROM jsonb_to_recordset('[{"id":1,"name":"one"}]'::jsonb) AS r(id integer, name text);
			`,
		},
		{
			name: "view_srf_in_select_target",
			sql: `
				CREATE VIEW v_srf_target AS
					SELECT generate_series(1, 3) AS value;
			`,
		},
		{
			name: "view_star_expansion_through_cte",
			sql: `
				CREATE TABLE star_items (id integer, name text);
				CREATE VIEW v_star_cte AS
					WITH c AS (SELECT id, name FROM star_items)
					SELECT * FROM c;
			`,
		},
		{
			name: "view_star_expansion_through_lateral",
			sql: `
				CREATE TABLE star_items (id integer, vals integer[]);
				CREATE VIEW v_star_lateral AS
					SELECT *
					FROM star_items,
					     LATERAL unnest(star_items.vals) AS u(val);
			`,
		},
		{
			name: "view_column_alias_list_overrides_target_names",
			sql:  `CREATE VIEW v_alias_override(a, b) AS SELECT 1 AS x, 2 AS y;`,
		},
		{
			name: "view_column_aliases_fewer_than_output",
			sql:  `CREATE VIEW v_alias_fewer(a) AS SELECT 1 AS x, 2 AS y;`,
		},
		{
			name: "view_left_join_lateral_references_left_relation",
			sql: `
				CREATE TABLE lateral_base (id integer);
				CREATE VIEW v_lateral_left AS
					SELECT b.id, s.next_id
					FROM lateral_base b
					LEFT JOIN LATERAL (SELECT b.id + 1 AS next_id) s ON true;
			`,
		},
		{
			name: "view_chained_lateral_references_base_and_prior_alias",
			sql: `
				CREATE TABLE lateral_base (id integer);
				CREATE VIEW v_lateral_base AS
					SELECT s3.value
					FROM lateral_base b,
					     LATERAL (SELECT b.id AS id) s1,
					     LATERAL (SELECT s1.id + b.id AS id2) s2,
					     LATERAL (SELECT s2.id2 + s1.id AS value) s3;
			`,
		},
		{
			name: "view_cross_join_lateral_references_left_relation",
			sql: `
				CREATE TABLE lateral_base (id integer);
				CREATE VIEW v_lateral_cross AS
					SELECT b.id, s.next_id
					FROM lateral_base b
					CROSS JOIN LATERAL (SELECT b.id + 1 AS next_id) s;
			`,
		},
	}
}

func TestLoaderCompatZeroColumnTable(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE zc ();`)
	if err != nil {
		t.Fatalf("LoadSQL failed: %v", err)
	}

	_, rel, err := c.findRelation("", "zc")
	if err != nil {
		t.Fatalf("findRelation failed: %v", err)
	}
	if got := len(rel.Columns); got != 0 {
		t.Fatalf("columns: got %d, want 0", got)
	}
}

func TestLoaderCompatReturnsTablePlpgsql(t *testing.T) {
	_, err := LoadSQL(`
		CREATE FUNCTION f()
		RETURNS TABLE(id integer, name text)
		LANGUAGE plpgsql
		AS $$
		BEGIN
			RETURN QUERY SELECT 1, 'one'::text;
		END
		$$;
	`)
	if err != nil {
		t.Fatalf("LoadSQL failed: %v", err)
	}
}

func TestLoaderCompatViewConcatWSVariadicBuiltin(t *testing.T) {
	_, err := LoadSQL(`
		CREATE TABLE items (a text, b integer);
		CREATE VIEW v_items AS
			SELECT concat_ws('-', a, b) AS label
			FROM items;
	`)
	if err != nil {
		t.Fatalf("LoadSQL failed: %v", err)
	}
}

func TestLoaderCompatViewJsonbExtractWithUnnestAliasColumn(t *testing.T) {
	_, err := LoadSQL(`
		CREATE TABLE docs (data jsonb);
		CREATE VIEW v_docs AS
			SELECT d.data ->> c.col_name AS value
			FROM docs d,
			     unnest(ARRAY['name', 'status']::text[]) AS c(col_name);
	`)
	if err != nil {
		t.Fatalf("LoadSQL failed: %v", err)
	}
}

func TestLoaderCompatViewCTERangeResolution(t *testing.T) {
	_, err := LoadSQL(`
		CREATE TABLE base_items (id integer);
		CREATE VIEW v_base_items AS
			WITH cte1 AS (SELECT id FROM base_items)
			SELECT id FROM cte1;
	`)
	if err != nil {
		t.Fatalf("LoadSQL failed: %v", err)
	}
}

func TestLoaderCompatViewLaterLateralReferencesPreviousLateralAlias(t *testing.T) {
	_, err := LoadSQL(`
		CREATE TABLE lateral_base (id integer);
		CREATE VIEW v_lateral_base AS
			SELECT s2.next_id
			FROM lateral_base b,
			     LATERAL (SELECT b.id AS id) s1,
			     LATERAL (SELECT s1.id + 1 AS next_id) s2;
	`)
	if err != nil {
		t.Fatalf("LoadSQL failed: %v", err)
	}
}

func TestLoaderCompatAcceptCorpus(t *testing.T) {
	for _, tc := range loaderCompatAcceptCases() {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := LoadSQL(tc.sql); err != nil {
				t.Fatalf("LoadSQL failed: %v\nSQL:\n%s", err, tc.sql)
			}
		})
	}
}

func TestLoaderCompatRejectCorpus(t *testing.T) {
	for _, tc := range loaderCompatRejectCases() {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := LoadSQL(tc.sql); err == nil {
				t.Fatalf("LoadSQL unexpectedly succeeded\nSQL:\n%s", tc.sql)
			}
		})
	}
}
