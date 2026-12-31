-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestDumpRestoresTableAttributes/default default#1
> exec
|
| CREATE FUNCTION public.time_diff(x time, y time) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT EXTRACT(EPOCH FROM (x - y))::float8';
| CREATE TYPE public.timerange AS RANGE (subtype = time, subtype_diff = public.time_diff);
| CREATE FUNCTION public.time_diff(x public.timerange, y public.timerange) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT 1::float8';
| CREATE DOMAIN public.busy AS public.timemultirange;
| CREATE FUNCTION public.a_free(x public.timemultirange) RETURNS public.busy LANGUAGE sql IMMUTABLE AS 'SELECT x::public.busy';
| CREATE TYPE public.floatrange AS RANGE (subtype = float8, subtype_diff = float8mi);
| CREATE TYPE public.pair AS (x int, y text);
| CREATE TABLE public.typed OF public.pair (x NOT NULL);
| CREATE UNIQUE INDEX typed_x ON public.typed (x);
| ALTER TABLE public.typed REPLICA IDENTITY USING INDEX typed_x;
| CREATE TABLE public.a_hours (id int, gone text COMPRESSION pglz, open public.timemultirange, shifts public.timerange[]);
| ALTER TABLE public.a_hours ALTER gone SET (n_distinct = 5);
| ALTER TABLE public.a_hours DROP gone;
| CREATE TABLE public.t (a numeric(20,-2) PRIMARY KEY, b numeric(10,2)[], c text, d varchar(5)[], e timestamptz(2)[], r public.timerange);
| CREATE INDEX t_c ON public.t (c);
| ALTER TABLE public.t ALTER c SET STORAGE EXTERNAL, ALTER c SET STATISTICS 500, ALTER c SET COMPRESSION pglz, ALTER a SET (n_distinct = -0.5), CLUSTER ON t_c;
| ALTER TABLE public.t REPLICA IDENTITY FULL;
| CREATE TABLE public.child (a numeric(20,-2), "B b" int,
| 	CONSTRAINT child_a FOREIGN KEY (a) REFERENCES public.t ON DELETE SET NULL (a));
| ALTER TABLE public.child ADD CONSTRAINT child_nv FOREIGN KEY (a) REFERENCES public.t NOT VALID;
| CREATE FUNCTION public.touched(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
| CREATE FUNCTION public.touch() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';
| CREATE TABLE public.part (k int NOT NULL, v int DEFAULT 1) PARTITION BY RANGE (k);
| CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch();
| CREATE TABLE public.part_1 PARTITION OF public.part (v DEFAULT 9) FOR VALUES FROM (1) TO (10) PARTITION BY LIST (v);
| CREATE TABLE public.part_1a PARTITION OF public.part_1 FOR VALUES IN (1);
| CREATE TABLE public.part_1b PARTITION OF public.part_1 FOR VALUES IN (2);
| CREATE TABLE public.part_2 PARTITION OF public.part DEFAULT;
| ALTER TABLE public.part_1b ALTER v DROP DEFAULT;
| ALTER TABLE public.part_2 REPLICA IDENTITY NOTHING;
| ALTER TABLE public.part_2 DISABLE TRIGGER part_touch;
| ALTER TABLE public.part_1 ENABLE ALWAYS TRIGGER part_touch;
| ALTER TABLE public.part_1b ENABLE TRIGGER part_touch;
| CREATE FUNCTION public.z_rows(x int) RETURNS SETOF int LANGUAGE sql AS 'SELECT x';
| CREATE VIEW public.a_calls AS SELECT z, public.z_rows(1) FROM public.z_rows(2) z;
| CREATE FUNCTION public.z_rows(x public.a_calls) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION public.z_first(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
| CREATE FUNCTION public.a_f(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
| CREATE VIEW public.b AS SELECT public.a_f(1) AS x;
| CREATE VIEW public.c AS SELECT x FROM public.b;
| CREATE FUNCTION public.a_f(x public.c) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION public.a_atomic(x int DEFAULT public.z_first(1)) RETURNS boolean LANGUAGE sql BEGIN ATOMIC SELECT NULL::public.timerange IS NULL AND public.z_first(2) = 2; END;
| CREATE FUNCTION public.a_return() RETURNS int LANGUAGE sql RETURN public.z_first(3);
| CREATE VIEW public.a_test AS SELECT x FROM json_to_record('{}') AS t(x public.timerange);
| CREATE TYPE public."A.r (x)" AS RANGE (subtype = time, subtype_diff = public.time_diff);
| CREATE FUNCTION public.a_dotted(x public."A.r (x)") RETURNS public."A.r (x)" LANGUAGE sql AS 'SELECT x';
| CREATE VIEW public.a_dotted_view AS SELECT NULL::public."A.r (x)"[] AS x, public."A.r (x)"('09:00', '17:00') AS y;
| CREATE SCHEMA "s.x";
| CREATE TABLE "s.x".z (id int);
| CREATE DOMAIN "s.x".d AS "s.x".z;
| CREATE FUNCTION "s.x".a(x "s.x".d) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE DOMAIN "s.x"._e AS "s.x".z;
| CREATE FUNCTION "s.x".f(x "s.x"._e) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE TABLE "s.x".a_row (id int DEFAULT "s.x".f(NULL::"s.x"._e));
| CREATE DOMAIN "s.x".e AS "s.x".a_row;
| CREATE FUNCTION public.b_calls() RETURNS int LANGUAGE sql RETURN abs(1);
| CREATE FUNCTION public.abs(x text) RETURNS int LANGUAGE sql RETURN public.b_calls();
| CREATE FUNCTION public.c_f(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
| CREATE FUNCTION public.c_f(x numeric) RETURNS int LANGUAGE sql RETURN public.c_f(x::int);
| CREATE FUNCTION public.c_f(x text) RETURNS int LANGUAGE sql RETURN public.c_f(x::numeric);
| CREATE VIEW public.a_typeid AS SELECT 'public.timerange'::regtype AS x;
| CREATE FUNCTION public.z_fixed(x int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT x';
| CREATE TABLE public.a_uses (x int, CHECK (public.z_fixed(x) > 0), EXCLUDE USING btree (public.z_fixed(x) WITH =));
| CREATE INDEX a_uses_x ON public.a_uses (public.z_fixed(x));
| CREATE TABLE public.a_parts (id int, x time) PARTITION BY RANGE (id);
| CREATE TABLE public.a_parts_1 PARTITION OF public.a_parts (CHECK (x <@ public.timerange('09:00', '17:00')), CHECK (public.z_fixed(id) > 0)) DEFAULT;
| CREATE FOREIGN DATA WRAPPER w;
| CREATE SERVER s FOREIGN DATA WRAPPER w;
| CREATE FOREIGN TABLE public.a_far (x time DEFAULT lower(public.timerange('09:00', '17:00'))) SERVER s;
| CREATE VIEW public.a_view AS SELECT NULL::public.timerange AS r, public.timerange('09:00', '17:00') AS s, public.touched(1) AS t;
| CREATE MATERIALIZED VIEW public.a_kept AS SELECT public.timerange('09:00', '17:00') AS s, z FROM public.z_rows(public.touched(2)) z;
| CREATE TABLE public.a_checked (x time DEFAULT lower(public.timerange('09:00', '17:00')), CHECK (public.timerange('09:00', '17:00') @> x));
| CREATE VIEW public.v AS SELECT a, c FROM public.t;
| ALTER VIEW public.v ALTER c SET DEFAULT 'x';
|
< ok 0 -
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_table_attributes
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| template0
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| template1
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
> query
| SHOW server_version_num
< result
< column "server_version_num" "TEXT"
< row
: string
| 170012
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> exec
| SELECT pg_catalog.set_config('search_path', $1, true);
: string
|
< ok 1 -
> query
|
| SELECT
| 	objid
| FROM
| 	pg_depend
| WHERE
| 	deptype = 'e'
| ORDER BY objid
|
< result
< column "objid" "OID"
< row
: int64 13668
< row
: int64 13669
< row
: int64 13670
< row
: int64 13671
> query
|
| SELECT oid, nspname, pg_catalog.pg_get_userbyid(nspowner) as schema_owner,
|        obj_description(oid, 'pg_namespace') as schema_comment
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND nspname NOT LIKE 'pg_temp%'
|   AND nspname NOT LIKE 'pg_toast%'
| ORDER BY nspname;
|
< result
< column "oid" "OID"
< column "nspname" "NAME"
< column "schema_owner" "NAME"
< column "schema_comment" "TEXT"
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967297
: string
| s.x
: string
| postgres
: null
> query
|
| SELECT
| 	nc.nspname AS table_schema,
| 	c.relname AS table_name,
| 	a.attname AS column_name,
| 	CASE
| 		WHEN t.typtype = 'd' THEN 'USER-DEFINED'
| 		WHEN t.typelem <> 0 AND t.typlen = -1 THEN 'ARRAY'
| 		WHEN nt.nspname = 'pg_catalog' THEN pg_catalog.format_type(a.atttypid, NULL)
| 		ELSE 'USER-DEFINED'
| 	END AS data_type,
| 	information_schema._pg_char_max_length(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS character_maximum_length,
| 	information_schema._pg_numeric_precision(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_precision,
| 	-- The view reads the scale's 11 bits as unsigned; a negative one (15) has the top bit set.
| 	(information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) + 1024) % 2048 - 1024 AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
| 	CASE WHEN a.atttypmod >= 0 THEN pg_catalog.format_type(a.atttypid, a.atttypmod) END AS modified_type,
| 	a.attnum AS ordinal_position,
| 	CASE WHEN a.attgenerated = '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END AS column_default,
| 	a.attgenerated AS generation_kind,
| 	CASE WHEN a.attgenerated <> '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END AS generation_expression,
| 	CASE WHEN a.attnotnull THEN 'NO' ELSE 'YES' END AS is_nullable,
| 	co.collname AS collation_name,
| 	NULLIF(nco.nspname, 'pg_catalog') AS collation_schema,
| 	quote_ident(nt.nspname) AS udt_schema,
| 	quote_ident(t.typname) AS udt_name,
| 	CASE a.attidentity WHEN 'a' THEN 'ALWAYS' WHEN 'd' THEN 'BY DEFAULT' END AS identity_generation,
| 	pg_catalog.col_description(c.oid, a.attnum) AS column_comment,
| 	COALESCE(array_to_json(a.attfdwoptions)::text, '[]') AS column_options,
| 	NOT a.attislocal AND c.relkind = 'r' AND NOT c.relispartition AS inherited
| FROM pg_catalog.pg_attribute a
| 	LEFT JOIN pg_catalog.pg_attrdef ad ON a.attrelid = ad.adrelid AND a.attnum = ad.adnum
| 	JOIN pg_catalog.pg_class c ON a.attrelid = c.oid
| 	JOIN pg_catalog.pg_namespace nc ON c.relnamespace = nc.oid
| 	JOIN pg_catalog.pg_type t ON a.atttypid = t.oid
| 	JOIN pg_catalog.pg_namespace nt ON t.typnamespace = nt.oid
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
| 		ON a.attcollation = co.oid
| 		AND CASE WHEN t.typtype = 'd' THEN a.attcollation <> t.typcollation
| 			ELSE nco.nspname <> 'pg_catalog' OR co.collname <> 'default' END
| WHERE a.attnum > 0
| 	AND NOT a.attisdropped
| 	AND c.relkind IN ('r', 'v', 'f', 'p', 'm')
| 	AND nc.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND nc.nspname NOT LIKE 'pg_temp%'
| 	AND nc.nspname NOT LIKE 'pg_toast%'
| ORDER BY nc.nspname, c.relname, a.attnum;
< result
< column "table_schema" "NAME"
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT4"
< column "numeric_precision" "INT4"
< column "numeric_scale" "INT4"
< column "datetime_type" "TEXT"
< column "modified_type" "TEXT"
< column "ordinal_position" "INT2"
< column "column_default" "TEXT"
< column "generation_kind" "CHAR"
< column "generation_expression" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "NAME"
< column "collation_schema" "NAME"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "identity_generation" "TEXT"
< column "column_comment" "TEXT"
< column "column_options" "TEXT"
< column "inherited" "BOOL"
< row
: string
| public
: string
| a_calls
: string
| z
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_calls
: string
| z_rows
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_checked
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 1
: string
| lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_dotted_view
: string
| x
: string
| ARRAY
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| "_A.r (x)"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_dotted_view
: string
| y
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| "A.r (x)"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_far
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 1
: string
| lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| open
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timemultirange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| shifts
: string
| ARRAY
: null
: null
: null
: null
: null
: int64 4
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| _timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_kept
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_kept
: string
| z
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_test
: string
| x
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_typeid
: string
| x
: string
| regtype
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| regtype
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_uses
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| t
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| c
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| child
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| child
: string
| B b
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 1
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 9
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1a
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1a
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 9
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1b
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1b
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_2
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_2
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 1
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| b
: string
| ARRAY
: null
: null
: null
: null
: string
| numeric(10,2)[]
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _numeric
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| c
: string
| text
: null
: null
: null
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| d
: string
| ARRAY
: null
: null
: null
: null
: string
| character varying(5)[]
: int64 4
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _varchar
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| e
: string
| ARRAY
: null
: null
: null
: null
: string
| timestamp(2) with time zone[]
: int64 5
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _timestamptz
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 6
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| typed
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| typed
: string
| y
: string
| text
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| v
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| v
: string
| c
: string
| text
: null
: null
: null
: null
: null
: int64 2
: string
| 'x'::text
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| s.x
: string
| a_row
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: string
| "s.x".f((NULL::"s.x".z)::"s.x"._e)
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| s.x
: string
| z
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
> query
|
| SELECT
|   sc.nspname,
|   cc.relname,
|   sp.nspname,
|   cp.relname
| FROM
|   pg_catalog.pg_inherits i
|   left JOIN pg_catalog.pg_class cp ON cp.oid = i.inhparent
|   left join pg_catalog.pg_class cc ON cc.oid = i.inhrelid
|   left join pg_catalog.pg_namespace sp on cp.relnamespace = sp.oid
|   left join pg_catalog.pg_namespace sc on cc.relnamespace = sc.oid
| WHERE (cp.relkind = 'i' or cp.relkind = 'I') and (cc.relkind = 'i' or cc.relkind = 'I')
| ORDER BY sc.nspname, cc.relname, sp.nspname, cp.relname
|
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "nspname" "NAME"
< column "relname" "NAME"
> query
|
| SELECT 
|     n.nspname as schema_name,
|     t.relname as table_name,
|     i.relname as index_name,
|     am.amname as index_method,
|     ix.indisunique as is_unique,
|     ix.indisprimary as is_primary,
|     pg_get_indexdef(i.oid) as index_definition,
|     -- Get array of key expressions
|     (SELECT array_agg(pg_get_indexdef(i.oid, k + 1, true) ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_expressions,
|     (SELECT array_agg(op.opcname ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      JOIN pg_opclass op ON ix.indclass[k] = op.oid
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_opclass_names,
|     (SELECT array_agg(op.opcdefault ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      JOIN pg_opclass op ON ix.indclass[k] = op.oid
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_opclass_defaults,
|     -- Check if it's a constraint (primary key, unique, or exclude constraint)
|     CASE
|         WHEN ix.indisprimary THEN true
|         WHEN EXISTS (
|             SELECT 1 FROM pg_constraint c
|             -- conrelid has an index and conindid has none.
|             WHERE c.conrelid = ix.indrelid AND c.conindid = i.oid AND c.contype IN ('u', 'p', 'x')
|         ) THEN true
|         ELSE false
|     END as is_constraint,
|     -- A primary key's or unique constraint's comment is the constraint's.
|     COALESCE(
|         (SELECT obj_description(c.oid, 'pg_constraint') FROM pg_constraint c
|          WHERE c.conindid = i.oid AND c.conrelid = t.oid AND c.contype IN ('u', 'p')),
|         obj_description(i.oid)) as comment,
|     -- Extract indoption array for sort order information (ASC/DESC, NULLS FIRST/LAST)
|     ix.indoption as index_options,
|     -- A primary key's or unique constraint's DEFERRABLE and INITIALLY DEFERRED.
|     COALESCE(kc.condeferrable, false),
|     COALESCE(kc.condeferred, false)
| FROM pg_class i
| JOIN pg_index ix ON i.oid = ix.indexrelid
| JOIN pg_class t ON ix.indrelid = t.oid
| JOIN pg_namespace n ON t.relnamespace = n.oid
| JOIN pg_am am ON i.relam = am.oid
| LEFT JOIN pg_constraint kc ON kc.conindid = i.oid AND kc.conrelid = t.oid AND kc.contype IN ('u', 'p')
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.relname, i.relname;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "index_name" "NAME"
< column "index_method" "NAME"
< column "is_unique" "BOOL"
< column "is_primary" "BOOL"
< column "index_definition" "TEXT"
< column "key_expressions" "_TEXT"
< column "key_opclass_names" "_NAME"
< column "key_opclass_defaults" "_BOOL"
< column "is_constraint" "BOOL"
< column "comment" "TEXT"
< column "index_options" "-"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< row
: string
| public
: string
| a_uses
: string
| a_uses_x
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX a_uses_x ON public.a_uses USING btree (public.z_fixed(x))
: string
| {public.z_fixed(x)}
: string
| {int4_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
< row
: string
| public
: string
| a_uses
: string
| a_uses_z_fixed_excl
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX a_uses_z_fixed_excl ON public.a_uses USING btree (public.z_fixed(x))
: string
| {public.z_fixed(x)}
: string
| {int4_ops}
: string
| {t}
: bool true
: null
: string
| 0
: bool false
: bool false
< row
: string
| public
: string
| t
: string
| t_c
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX t_c ON public.t USING btree (c)
: string
| {c}
: string
| {text_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
< row
: string
| public
: string
| t
: string
| t_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)
: string
| {a}
: string
| {numeric_ops}
: string
| {t}
: bool true
: null
: string
| 0
: bool false
: bool false
< row
: string
| public
: string
| typed
: string
| typed_x
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX typed_x ON public.typed USING btree (x)
: string
| {x}
: string
| {int4_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
| 		pt.tgenabled as enabled,
| 		obj_description(pt.oid) as trigger_comment
| 	FROM pg_trigger as pt
| 		LEFT JOIN pg_class as pc ON pc.oid = pt.tgrelid
| 		LEFT JOIN pg_namespace as pn ON pn.oid = pc.relnamespace
| 	WHERE pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information') AND pt.tgisinternal = false AND pt.tgparentid = 0
| 	ORDER BY pn.nspname, pc.relname, pt.tgname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "trigger_name" "NAME"
< column "trigger_def" "TEXT"
< column "enabled" "CHAR"
< column "trigger_comment" "TEXT"
< row
: int64 4294967298
: string
| public
: string
| part
: string
| part_touch
: string
| CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch()
: string
| O
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
|     pg_catalog.obj_description(con.oid, 'pg_constraint'),
|     NOT con.conislocal AND rel.relkind = 'r' AND NOT rel.relispartition
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
|         WHERE contype = 'c' and nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, con.conname
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "obj_description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| a_checked
: string
| a_checked_x_check
: string
| CHECK (public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) @> x)
: null
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| a_parts_1_id_check
: string
| CHECK (public.z_fixed(id) > 0)
: null
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| a_parts_1_x_check
: string
| CHECK (x <@ public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: null
: bool false
< row
: string
| public
: string
| a_uses
: string
| a_uses_x_check
: string
| CHECK (public.z_fixed(x) > 0)
: null
: bool false
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
| 	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
|         WHERE contype = 'x' and nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, con.conname
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "coalesce" "TEXT"
< row
: string
| public
: string
| a_uses
: string
| a_uses_z_fixed_excl
: string
| EXCLUDE USING btree (public.z_fixed(x) WITH =)
: string
|
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT a.attname FROM pg_catalog.unnest(c.conkey) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_columns,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT a.attname FROM pg_catalog.unnest(c.confkey) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.confrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_ref_columns,
| 	pg_catalog.obj_description(c.oid, 'pg_constraint') AS fk_comment,
| 	c.condeferrable,
| 	c.condeferred,
| 	NOT c.convalidated,
| 	COALESCE((SELECT ' (' || pg_catalog.string_agg(pg_catalog.quote_ident(a.attname), ', ' ORDER BY k.ord) || ')'
| 		FROM pg_catalog.unnest(c.confdelsetcols) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum), '') AS delete_columns
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| 	AND c.contype = 'f'
| 	AND c.conparentid = 0
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_columns" "TEXT"
< column "fk_ref_columns" "TEXT"
< column "fk_comment" "TEXT"
< column "condeferrable" "BOOL"
< column "condeferred" "BOOL"
< column "?column?" "BOOL"
< column "delete_columns" "TEXT"
< row
: string
| public
: string
| child
: string
| child_a
: string
| public
: string
| t
: string
| n
: string
| a
: string
| s
: string
| ["a"]
: string
| ["a"]
: null
: bool false
: bool false
: bool false
: string
|  (a)
< row
: string
| public
: string
| child
: string
| child_nv
: string
| public
: string
| t
: string
| a
: string
| a
: string
| s
: string
| ["a"]
: string
| ["a"]
: null
: bool false
: bool false
: bool true
: string
|
> query
| SELECT
| 		n.nspname AS foreign_table_schema,
| 		c.relname AS foreign_table_name,
| 		current_database() AS foreign_server_catalog,
| 		s.srvname AS foreign_server_name
| 	FROM pg_catalog.pg_foreign_table t
| 		JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
| 		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_catalog.pg_foreign_server s ON s.oid = t.ftserver
| 	WHERE c.relkind = 'f'
| 	ORDER BY n.nspname, c.relname;
< result
< column "foreign_table_schema" "NAME"
< column "foreign_table_name" "NAME"
< column "foreign_server_catalog" "NAME"
< column "foreign_server_name" "NAME"
< row
: string
| public
: string
| a_far
: string
| omni_table_attributes
: string
| s
> query
|
| SELECT n.nspname, c.relname, COALESCE(array_to_json(t.ftoptions)::text, '[]'), c.oid,
| 	COALESCE(pg_catalog.obj_description(c.oid, 'pg_class'), '')
| FROM pg_catalog.pg_foreign_table t
| 	JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'f'
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "coalesce" "TEXT"
< column "oid" "OID"
< column "coalesce" "TEXT"
< row
: string
| public
: string
| a_far
: string
| []
: int64 4294967299
: string
|
> query
|
| SELECT n.nspname, c.relname, pol.polname, NOT pol.polpermissive,
| 	CASE pol.polcmd WHEN 'r' THEN 'SELECT' WHEN 'a' THEN 'INSERT' WHEN 'w' THEN 'UPDATE' WHEN 'd' THEN 'DELETE' ELSE 'ALL' END,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT CASE WHEN r.oid = 0 THEN 'public' ELSE pg_catalog.pg_get_userbyid(r.oid)::text END
| 		FROM pg_catalog.unnest(pol.polroles) WITH ORDINALITY AS r(oid, ord) ORDER BY r.ord))::text,
| 	COALESCE(pg_catalog.pg_get_expr(pol.polqual, pol.polrelid), ''),
| 	COALESCE(pg_catalog.pg_get_expr(pol.polwithcheck, pol.polrelid), ''),
| 	COALESCE(pg_catalog.obj_description(pol.oid, 'pg_policy'), '')
| FROM pg_catalog.pg_policy pol
| 	JOIN pg_catalog.pg_class c ON c.oid = pol.polrelid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, c.relname, pol.polname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "polname" "NAME"
< column "?column?" "BOOL"
< column "case" "TEXT"
< column "array_to_json" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
> query
|
| SELECT cn.nspname, c.relname, pn.nspname, p.relname
| FROM pg_catalog.pg_inherits i
| 	JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid
| 	JOIN pg_catalog.pg_namespace cn ON cn.oid = c.relnamespace
| 	JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| 	JOIN pg_catalog.pg_namespace pn ON pn.oid = p.relnamespace
| WHERE c.relkind = 'r' AND NOT c.relispartition
| 	AND cn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND cn.nspname NOT LIKE 'pg_temp%'
| 	AND cn.nspname NOT LIKE 'pg_toast%'
| ORDER BY cn.nspname, c.relname, i.inhseqno;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "nspname" "NAME"
< column "relname" "NAME"
> query
|
| 	SELECT pc.oid, tbl.schemaname, tbl.tablename,
| 		pg_table_size(pc.oid),
| 		pg_indexes_size(pc.oid),
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid) AS comment,
| 		tbl.tableowner,
| 		pc.relpersistence = 'u',
| 		pc.relrowsecurity,
| 		pc.relforcerowsecurity,
| 		pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(pc.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = pc.reltoastrelid ORDER BY u.n)))::text
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND tbl.schemaname NOT LIKE 'pg_temp%'
| 	  AND tbl.schemaname NOT LIKE 'pg_toast%' AND pc.relispartition IS FALSE
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "pg_table_size" "INT8"
< column "pg_indexes_size" "INT8"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "tableowner" "NAME"
< column "?column?" "BOOL"
< column "relrowsecurity" "BOOL"
< column "relforcerowsecurity" "BOOL"
< column "array_to_json" "TEXT"
< row
: int64 4294967300
: string
| public
: string
| a_checked
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967301
: string
| public
: string
| a_hours
: int64 8192
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967302
: string
| public
: string
| a_parts
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967303
: string
| public
: string
| a_uses
: int64 0
: int64 16384
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967304
: string
| public
: string
| child
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967305
: string
| public
: string
| part
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967306
: string
| public
: string
| t
: int64 8192
: int64 16384
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967307
: string
| public
: string
| typed
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967308
: string
| s.x
: string
| a_row
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967309
: string
| s.x
: string
| z
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound,
| 	pg_get_partkeydef(i2.inhparent) AS part_key_def,
| 	pg_catalog.obj_description(c.oid, 'pg_class') AS partition_comment,
| 	pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(c.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = c.reltoastrelid ORDER BY u.n)))::text
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
< column "part_key_def" "TEXT"
< column "partition_comment" "TEXT"
< column "array_to_json" "TEXT"
< row
: string
| public
: string
| part_1
: string
| public
: string
| part
: string
| r
: string
| FOR VALUES FROM (1) TO (10)
: string
| RANGE (k)
: null
: string
| []
< row
: string
| public
: string
| part_1a
: string
| public
: string
| part_1
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (v)
: null
: string
| []
< row
: string
| public
: string
| part_1b
: string
| public
: string
| part_1
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (v)
: null
: string
| []
< row
: string
| public
: string
| part_2
: string
| public
: string
| part
: string
| r
: string
| DEFAULT
: string
| RANGE (k)
: null
: string
| []
< row
: string
| public
: string
| a_parts_1
: string
| public
: string
| a_parts
: string
| r
: string
| DEFAULT
: string
| RANGE (id)
: null
: string
| []
> query
|
| SELECT n.nspname, c.relname, x.alter
| FROM (SELECT c.oid, 0, 0, 'OF ' || c.reloftype::pg_catalog.regtype::text FROM pg_catalog.pg_class c WHERE c.reloftype <> 0
| UNION ALL
| SELECT a.attrelid, 2, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STORAGE '
| 			|| CASE a.attstorage WHEN 'p' THEN 'PLAIN' WHEN 'e' THEN 'EXTERNAL' WHEN 'm' THEN 'MAIN' ELSE 'EXTENDED' END
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid = a.atttypid
| 		WHERE a.attnum > 0 AND a.attstorage <> t.typstorage
| UNION ALL
| SELECT a.attrelid, 3, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STATISTICS ' || a.attstattarget
| 		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attstattarget >= 0
| UNION ALL
| SELECT a.attrelid, 4, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET (' || o || ')'
| 		FROM pg_catalog.pg_attribute a, pg_catalog.unnest(a.attoptions) o WHERE a.attnum > 0 AND NOT a.attisdropped AND o LIKE 'n_distinct%'
| UNION ALL
| SELECT i.indrelid, 6, 0, 'CLUSTER ON ' || pg_catalog.quote_ident(ic.relname)
| 		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisclustered
| UNION ALL
| SELECT c.oid, 7, 0, 'REPLICA IDENTITY ' || CASE c.relreplident WHEN 'f' THEN 'FULL' ELSE 'NOTHING' END
| 		FROM pg_catalog.pg_class c WHERE c.relreplident IN ('f', 'n')
| UNION ALL
| SELECT i.indrelid, 7, 0, 'REPLICA IDENTITY USING INDEX ' || pg_catalog.quote_ident(ic.relname)
| 		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisreplident
| UNION ALL
| SELECT a.attrelid, 1, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname)
| 			|| COALESCE(' SET DEFAULT ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), ' DROP DEFAULT')
| 		FROM pg_catalog.pg_class c
| 			JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped AND a.attidentity = '' AND a.attgenerated = ''
| 			JOIN pg_catalog.pg_attribute ra ON ra.attrelid = pg_catalog.pg_partition_root(c.oid) AND ra.attname = a.attname AND (a.atthasdef OR ra.atthasdef)
| 			LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 			LEFT JOIN pg_catalog.pg_attrdef rd ON rd.adrelid = ra.attrelid AND rd.adnum = ra.attnum
| 		WHERE c.relispartition AND pg_catalog.pg_get_expr(d.adbin, d.adrelid) IS DISTINCT FROM pg_catalog.pg_get_expr(rd.adbin, rd.adrelid)
| UNION ALL
| SELECT t.tgrelid, 8, 0, CASE t.tgenabled WHEN 'D' THEN 'DISABLE' WHEN 'R' THEN 'ENABLE REPLICA' WHEN 'A' THEN 'ENABLE ALWAYS' ELSE 'ENABLE' END
| 			|| ' TRIGGER ' || pg_catalog.quote_ident(t.tgname)
| 		FROM pg_catalog.pg_trigger t
| 			JOIN pg_catalog.pg_trigger o ON o.tgname = t.tgname AND o.tgparentid = 0
| 				AND o.tgrelid IN (SELECT pg_catalog.pg_partition_ancestors(t.tgrelid))
| 		WHERE t.tgparentid <> 0 AND NOT t.tgisinternal AND t.tgenabled <> o.tgenabled
| UNION ALL
| SELECT a.attrelid, 5, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET COMPRESSION '
| 			|| CASE a.attcompression WHEN 'p' THEN 'pglz' ELSE 'lz4' END
| 		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attcompression <> '') AS x(relid, kind, attnum, alter)
| 	JOIN pg_catalog.pg_class c ON c.oid = x.relid AND c.relkind IN ('r', 'p')
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, c.relname, x.kind, x.attnum, x.alter;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "alter" "TEXT"
< row
: string
| public
: string
| part_1
: string
| ALTER COLUMN v SET DEFAULT 9
< row
: string
| public
: string
| part_1
: string
| ENABLE ALWAYS TRIGGER part_touch
< row
: string
| public
: string
| part_1a
: string
| ALTER COLUMN v SET DEFAULT 9
< row
: string
| public
: string
| part_1a
: string
| ENABLE ALWAYS TRIGGER part_touch
< row
: string
| public
: string
| part_1b
: string
| ALTER COLUMN v DROP DEFAULT
< row
: string
| public
: string
| part_2
: string
| REPLICA IDENTITY NOTHING
< row
: string
| public
: string
| part_2
: string
| DISABLE TRIGGER part_touch
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET STORAGE EXTERNAL
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET STATISTICS 500
< row
: string
| public
: string
| t
: string
| ALTER COLUMN a SET (n_distinct=-0.5)
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET COMPRESSION pglz
< row
: string
| public
: string
| t
: string
| CLUSTER ON t_c
< row
: string
| public
: string
| t
: string
| REPLICA IDENTITY FULL
< row
: string
| public
: string
| typed
: string
| OF public.pair
< row
: string
| public
: string
| typed
: string
| REPLICA IDENTITY USING INDEX typed_x
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option'),
| 	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_invoker'), false),
| 	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_barrier'), false)
| FROM pg_catalog.pg_views v
| 	LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = v.viewname AND pc.relnamespace = n.oid AND pc.relkind = 'v'
| WHERE v.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND v.schemaname NOT LIKE 'pg_temp%'
|   AND v.schemaname NOT LIKE 'pg_toast%'
| ORDER BY v.schemaname, v.viewname;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< column "upper" "TEXT"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< row
: int64 4294967310
: string
| public
: string
| a_calls
: string
|  SELECT z,
|     public.z_rows(1) AS z_rows
|    FROM public.z_rows(2) z(z);
: null
: null
: bool false
: bool false
< row
: int64 4294967311
: string
| public
: string
| a_dotted_view
: string
|  SELECT NULL::public."A.r (x)"[] AS x,
|     public."A.r (x)"('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS y;
: null
: null
: bool false
: bool false
< row
: int64 4294967312
: string
| public
: string
| a_test
: string
|  SELECT x
|    FROM json_to_record('{}'::json) t(x public.timerange);
: null
: null
: bool false
: bool false
< row
: int64 4294967313
: string
| public
: string
| a_typeid
: string
|  SELECT 'public.timerange'::regtype AS x;
: null
: null
: bool false
: bool false
< row
: int64 4294967314
: string
| public
: string
| a_view
: string
|  SELECT NULL::public.timerange AS r,
|     public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     public.touched(1) AS t;
: null
: null
: bool false
: bool false
< row
: int64 4294967315
: string
| public
: string
| b
: string
|  SELECT public.a_f(1) AS x;
: null
: null
: bool false
: bool false
< row
: int64 4294967316
: string
| public
: string
| c
: string
|  SELECT x
|    FROM public.b;
: null
: null
: bool false
: bool false
< row
: int64 4294967317
: string
| public
: string
| v
: string
|  SELECT a,
|     c
|    FROM public.t;
: null
: null
: bool false
: bool false
> query
|
| 		SELECT
| 			n.nspname,
| 			c.relname,
| 			r.rulename,
| 			r.ev_enabled,
| 			pg_get_ruledef(r.oid, true)
| 		FROM pg_rewrite r
| 		JOIN pg_class c ON c.oid = r.ev_class
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 			AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		ORDER BY n.nspname, c.relname, r.rulename;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "rulename" "NAME"
< column "ev_enabled" "CHAR"
< column "pg_get_ruledef" "TEXT"
> query
|
| SELECT pc.oid, m.schemaname, m.matviewname, m.definition, obj_description(pc.oid),
| 	pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(pc.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = pc.reltoastrelid ORDER BY u.n)))::text
| FROM pg_catalog.pg_matviews m
| 	LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = m.matviewname AND pc.relnamespace = n.oid AND pc.relkind = 'm'
| WHERE m.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND m.schemaname NOT LIKE 'pg_temp%'
|   AND m.schemaname NOT LIKE 'pg_toast%'
| ORDER BY m.schemaname, m.matviewname;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< column "array_to_json" "TEXT"
< row
: int64 4294967318
: string
| public
: string
| a_kept
: string
|  SELECT public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     z
|    FROM public.z_rows(public.touched(2)) z(z);
: null
: string
| []
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	COALESCE(pg_attribute.attname, '') as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	LEFT JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 		AND pg_attribute.attnum > 0
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE (pg_depend.refobjsubid = 0 OR pg_attribute.attnum IS NOT NULL)
| 	AND source_table.oid <> dependency_view.oid
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND dependency_ns.nspname NOT LIKE 'pg_temp%'
| 	AND dependency_ns.nspname NOT LIKE 'pg_toast%'
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| public
: string
| c
: string
| public
: string
| b
: string
| x
< row
: string
| public
: string
| v
: string
| public
: string
| t
: string
| a
< row
: string
| public
: string
| v
: string
| public
: string
| t
: string
| c
> query
|
| select
| 	p.oid as function_oid,
| 	pt.typrelid as table_oid
| from pg_proc p
| 	left join pg_depend d on p.oid = d.objid
| 	left join pg_type pt on d.refobjid = pt.oid
| 	left join pg_namespace n on p.pronamespace = n.oid
| where n.nspname not in ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
|   AND p.prokind <> 'a'
|   AND pt.typrelid IS NOT NULL
| order by function_oid, table_oid
|
< result
< column "function_oid" "OID"
< column "table_oid" "OID"
< row
: int64 4294967319
: int64 0
< row
: int64 4294967319
: int64 0
< row
: int64 4294967320
: int64 0
< row
: int64 4294967320
: int64 0
< row
: int64 4294967321
: int64 0
< row
: int64 4294967321
: int64 0
< row
: int64 4294967322
: int64 0
< row
: int64 4294967322
: int64 0
< row
: int64 4294967322
: int64 0
< row
: int64 4294967323
: int64 0
< row
: int64 4294967323
: int64 0
< row
: int64 4294967323
: int64 0
< row
: int64 4294967324
: int64 0
< row
: int64 4294967325
: int64 0
< row
: int64 4294967325
: int64 0
< row
: int64 4294967326
: int64 0
< row
: int64 4294967326
: int64 0
< row
: int64 4294967327
: int64 0
< row
: int64 4294967327
: int64 0
< row
: int64 4294967328
: int64 0
< row
: int64 4294967328
: int64 0
< row
: int64 4294967329
: int64 0
< row
: int64 4294967329
: int64 0
< row
: int64 4294967329
: int64 0
< row
: int64 4294967330
: int64 0
< row
: int64 4294967330
: int64 0
< row
: int64 4294967330
: int64 0
< row
: int64 4294967331
: int64 4294967310
< row
: int64 4294967332
: int64 4294967316
< row
: int64 4294967333
: int64 0
< row
: int64 4294967334
: int64 0
< row
: int64 4294967334
: int64 0
< row
: int64 4294967335
: int64 0
< row
: int64 4294967335
: int64 0
< row
: int64 4294967336
: int64 0
< row
: int64 4294967336
: int64 0
< row
: int64 4294967337
: int64 0
< row
: int64 4294967337
: int64 0
< row
: int64 4294967337
: int64 0
< row
: int64 4294967338
: int64 0
< row
: int64 4294967338
: int64 0
< row
: int64 4294967338
: int64 0
< row
: int64 4294967339
: int64 0
< row
: int64 4294967340
: int64 0
< row
: int64 4294967341
: int64 0
> query
|
| select p.oid, n.nspname as function_schema,
| 	p.proname as function_name,
| 	pg_catalog.pg_get_function_identity_arguments(p.oid) as arguments,
| 	case when l.lanname = 'internal' then p.prosrc
| 			else pg_get_functiondef(p.oid)
| 			end as definition,
| 	pg_catalog.obj_description(p.oid) as comment
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype
| where n.nspname not in ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
|   AND p.prokind <> 'a'
|   AND p.oid NOT IN (
| 	SELECT d.objid
| 	FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_proc'::regclass
| 		AND d.refclassid = 'pg_type'::regclass
| 		AND d.deptype = 'i'
| 		AND d.refobjid IN (
| 			SELECT rngtypid FROM pg_catalog.pg_range
| 			UNION SELECT rngmultitypid FROM pg_catalog.pg_range WHERE rngmultitypid <> 0
| 		)
|   )
| order by function_schema, function_name, arguments;
< result
< column "oid" "OID"
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "arguments" "TEXT"
< column "definition" "TEXT"
< column "comment" "TEXT"
< row
: int64 4294967333
: string
| public
: string
| a_atomic
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.a_atomic(x integer DEFAULT public.z_first(1))
|  RETURNS boolean
|  LANGUAGE sql
| BEGIN ATOMIC
|  SELECT ((NULL::public.timerange IS NULL) AND (public.z_first(2) = 2));
| END
|
: null
< row
: int64 4294967339
: string
| public
: string
| a_dotted
: string
| x public."A.r (x)"
: string
| CREATE OR REPLACE FUNCTION public.a_dotted(x public."A.r (x)")
|  RETURNS public."A.r (x)"
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967342
: string
| public
: string
| a_f
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.a_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967332
: string
| public
: string
| a_f
: string
| x public.c
: string
| CREATE OR REPLACE FUNCTION public.a_f(x public.c)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967325
: string
| public
: string
| a_free
: string
| x public.timemultirange
: string
| CREATE OR REPLACE FUNCTION public.a_free(x public.timemultirange)
|  RETURNS public.busy
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x::public.busy$function$
|
: null
< row
: int64 4294967343
: string
| public
: string
| a_return
: string
|
: string
| CREATE OR REPLACE FUNCTION public.a_return()
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.z_first(3)
|
: null
< row
: int64 4294967344
: string
| public
: string
| abs
: string
| x text
: string
| CREATE OR REPLACE FUNCTION public.abs(x text)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.b_calls()
|
: null
< row
: int64 4294967345
: string
| public
: string
| b_calls
: string
|
: string
| CREATE OR REPLACE FUNCTION public.b_calls()
|  RETURNS integer
|  LANGUAGE sql
| RETURN abs(1)
|
: null
< row
: int64 4294967346
: string
| public
: string
| c_f
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.c_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967347
: string
| public
: string
| c_f
: string
| x numeric
: string
| CREATE OR REPLACE FUNCTION public.c_f(x numeric)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::integer)
|
: null
< row
: int64 4294967348
: string
| public
: string
| c_f
: string
| x text
: string
| CREATE OR REPLACE FUNCTION public.c_f(x text)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::numeric)
|
: null
< row
: int64 4294967324
: string
| public
: string
| time_diff
: string
| x public.timerange, y public.timerange
: string
| CREATE OR REPLACE FUNCTION public.time_diff(x public.timerange, y public.timerange)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT 1::float8$function$
|
: null
< row
: int64 4294967349
: string
| public
: string
| time_diff
: string
| x time without time zone, y time without time zone
: string
| CREATE OR REPLACE FUNCTION public.time_diff(x time without time zone, y time without time zone)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT EXTRACT(EPOCH FROM (x - y))::float8$function$
|
: null
< row
: int64 4294967350
: string
| public
: string
| touch
: string
|
: string
| CREATE OR REPLACE FUNCTION public.touch()
|  RETURNS trigger
|  LANGUAGE plpgsql
| AS $function$BEGIN RETURN NEW; END$function$
|
: null
< row
: int64 4294967351
: string
| public
: string
| touched
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.touched(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967352
: string
| public
: string
| z_first
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_first(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967353
: string
| public
: string
| z_fixed
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_fixed(x integer)
|  RETURNS integer
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967354
: string
| public
: string
| z_rows
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_rows(x integer)
|  RETURNS SETOF integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967331
: string
| public
: string
| z_rows
: string
| x public.a_calls
: string
| CREATE OR REPLACE FUNCTION public.z_rows(x public.a_calls)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967340
: string
| s.x
: string
| a
: string
| x "s.x".d
: string
| CREATE OR REPLACE FUNCTION "s.x".a(x "s.x".d)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967341
: string
| s.x
: string
| f
: string
| x "s.x"._e
: string
| CREATE OR REPLACE FUNCTION "s.x".f(x "s.x"._e)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
> query
|
| 	SELECT
| 		c.oid,
| 		refobjid AS owning_tab,
| 		refobjsubid AS owning_col
| 	FROM pg_class c
|   		LEFT JOIN pg_depend d ON
|   			(c.relkind =  'S' AND
|                 d.classid = 'pg_class'::regclass AND d.objid = c.oid AND
|                 d.objsubid = 0 AND
|                 d.refclassid = 'pg_class'::regclass AND d.deptype IN ('a', 'i'))
| 	WHERE refobjid is NOT NULL and refobjsubid is NOT NULL
| 	ORDER BY c.oid;
< result
< column "oid" "OID"
< column "owning_tab" "OID"
< column "owning_col" "INT4"
> query
|
| 	SELECT
| 		pc.oid,
| 		s.schemaname,
| 		s.sequencename,
| 		s.data_type,
| 		s.start_value,
| 		s.min_value,
| 		s.max_value,
| 		s.increment_by,
| 		s.cycle,
| 		s.cache_size,
| 		s.last_value,
| 		pg_catalog.obj_description(pc.oid) as sequence_comment,
| 		pc.relpersistence = 'u'
| 	FROM pg_sequences s
| 		LEFT JOIN pg_namespace n ON n.nspname = s.schemaname
| 		LEFT JOIN pg_class pc ON pc.relname = s.sequencename AND pc.relnamespace = n.oid AND pc.relkind = 'S'
| 	WHERE s.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND s.schemaname NOT LIKE 'pg_temp%%'
| 	  AND s.schemaname NOT LIKE 'pg_toast%%'
| 	ORDER BY s.schemaname, s.sequencename;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "increment_by" "INT8"
< column "cycle" "BOOL"
< column "cache_size" "INT8"
< column "last_value" "INT8"
< column "sequence_comment" "TEXT"
< column "?column?" "BOOL"
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pt.typname as enum_name,
| 		pe.enumlabel as enum_value,
| 		pg_catalog.obj_description(pt.oid) as enum_comment
| 	FROM pg_type as pt
| 		JOIN pg_namespace as pn ON pt.typnamespace = pn.oid
| 		LEFT JOIN pg_enum as pe ON pe.enumtypid = pt.oid
| 	WHERE pt.typtype = 'e'
| 	  AND pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND pn.nspname NOT LIKE 'pg_temp%'
| 	  AND pn.nspname NOT LIKE 'pg_toast%'
| 	ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "enum_name" "NAME"
< column "enum_value" "NAME"
< column "enum_comment" "TEXT"
> query
|
| 	SELECT
| 		pt.oid,
| 		pc.oid,
| 		pn.nspname AS schema_name,
| 		pt.typname AS type_name,
| 		pg_catalog.obj_description(pt.oid) AS type_comment,
| 		a.attname AS attribute_name,
| 		CASE
| 			WHEN en.nspname IS NOT NULL
| 				AND en.nspname NOT IN ('pg_catalog', 'information_schema')
| 				AND position(quote_ident(en.nspname) || '.' IN pg_catalog.format_type(a.atttypid, a.atttypmod)) <> 1
| 			THEN quote_ident(en.nspname) || '.' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			ELSE pg_catalog.format_type(a.atttypid, a.atttypmod)
| 		END AS attribute_type,
| 		CASE
| 			WHEN co.collname IS NULL THEN NULL
| 			WHEN nco.nspname <> 'pg_catalog' THEN quote_ident(nco.nspname) || '.' || quote_ident(co.collname)
| 			ELSE quote_ident(co.collname)
| 		END AS attribute_collation,
| 		pg_catalog.col_description(pc.oid, a.attnum) AS attribute_comment
| 	FROM pg_type pt
| 		JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| 		JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| 		LEFT JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| 		LEFT JOIN pg_type at ON at.oid = a.atttypid
| 		LEFT JOIN pg_type et ON et.oid = CASE WHEN at.typlen = -1 AND at.typelem <> 0 THEN at.typelem ELSE at.oid END
| 		LEFT JOIN pg_namespace en ON en.oid = et.typnamespace
| 		LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
| 			ON a.attcollation = co.oid AND (nco.nspname <> 'pg_catalog' OR co.collname <> 'default')
| 	WHERE pn.nspname NOT LIKE 'pg_temp%'
| 	  AND pn.nspname NOT LIKE 'pg_toast%'
| 	ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "oid" "OID"
< column "oid" "OID"
< column "schema_name" "NAME"
< column "type_name" "NAME"
< column "type_comment" "TEXT"
< column "attribute_name" "NAME"
< column "attribute_type" "TEXT"
< column "attribute_collation" "TEXT"
< column "attribute_comment" "TEXT"
< row
: int64 4294967355
: int64 4294967356
: string
| public
: string
| pair
: null
: string
| x
: string
| integer
: null
: null
< row
: int64 4294967355
: int64 4294967356
: string
| public
: string
| pair
: null
: string
| y
: string
| text
: null
: null
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	c.colllocale AS locale,
| 	c.collisdeterministic AS deterministic,
| 	c.collicurules AS rules,
| 	pg_catalog.obj_description(c.oid, 'pg_collation') AS comment
| FROM pg_catalog.pg_collation c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.collnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| 	AND (c.collencoding = -1
| 		OR c.collencoding = (SELECT d.encoding FROM pg_catalog.pg_database d WHERE d.datname = pg_catalog.current_database()))
| ORDER BY n.nspname, c.collname;
< result
< column "oid" "OID"
< column "collation_schema" "NAME"
< column "collation_name" "NAME"
< column "provider" "CHAR"
< column "lc_collate" "TEXT"
< column "lc_ctype" "TEXT"
< column "locale" "TEXT"
< column "deterministic" "BOOL"
< column "rules" "TEXT"
< column "comment" "TEXT"
> query
|
| SELECT
| 	r.rngtypid AS oid,
| 	n.nspname AS schema_name,
| 	t.typname AS type_name,
| 	pg_catalog.format_type(r.rngsubtype, NULL) AS subtype,
| 	CASE WHEN o.opcdefault THEN NULL ELSE quote_ident(opc_n.nspname) || '.' || quote_ident(o.opcname) END AS subtype_opclass,
| 	CASE WHEN r.rngcollation <> 0 AND r.rngcollation <> st.typcollation
| 		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END AS collation,
| 	NULLIF(r.rngcanonical, 0)::regproc::text AS canonical,
| 	NULLIF(r.rngsubdiff, 0)::regproc::text AS subtype_diff,
| 	CASE WHEN r.rngmultitypid <> 0 THEN pg_catalog.format_type(r.rngmultitypid, NULL) END AS multirange_name,
| 	pg_catalog.obj_description(r.rngtypid, 'pg_type') AS comment
| FROM pg_catalog.pg_range r
| 	JOIN pg_catalog.pg_type t ON t.oid = r.rngtypid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| 	JOIN pg_catalog.pg_type st ON st.oid = r.rngsubtype
| 	LEFT JOIN pg_catalog.pg_opclass o ON o.oid = r.rngsubopc
| 	LEFT JOIN pg_catalog.pg_namespace opc_n ON opc_n.oid = o.opcnamespace
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
| 		ON co.oid = r.rngcollation
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "type_name" "NAME"
< column "subtype" "TEXT"
< column "subtype_opclass" "TEXT"
< column "collation" "TEXT"
< column "canonical" "TEXT"
< column "subtype_diff" "TEXT"
< column "multirange_name" "TEXT"
< column "comment" "TEXT"
< row
: int64 4294967357
: string
| public
: string
| A.r (x)
: string
| time without time zone
: null
: null
: null
: string
| public.time_diff
: string
| public."A.r (x)_multirange"
: null
< row
: int64 4294967358
: string
| public
: string
| floatrange
: string
| double precision
: null
: null
: null
: string
| float8mi
: string
| public.floatmultirange
: null
< row
: int64 4294967359
: string
| public
: string
| timerange
: string
| time without time zone
: null
: null
: null
: string
| public.time_diff
: string
| public.timemultirange
: null
> query
|
| SELECT n.nspname, t.typname, con.conname, pg_catalog.pg_get_constraintdef(con.oid, true),
| 	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
| FROM pg_catalog.pg_constraint con
| 	JOIN pg_catalog.pg_type t ON t.oid = con.contypid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| WHERE con.contype = 'c'
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname, con.conname;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "coalesce" "TEXT"
> query
|
| SELECT
| 	t.oid,
| 	n.nspname,
| 	t.typname,
| 	pg_catalog.format_type(t.typbasetype, t.typtypmod),
| 	CASE WHEN t.typcollation <> 0 AND t.typcollation <> bt.typcollation
| 		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END,
| 	COALESCE(pg_catalog.pg_get_expr(t.typdefaultbin, 0), ''),
| 	t.typnotnull,
| 	COALESCE(pg_catalog.obj_description(t.oid, 'pg_type'), '')
| FROM pg_catalog.pg_type t
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| 	JOIN pg_catalog.pg_type bt ON bt.oid = t.typbasetype
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
| 		ON co.oid = t.typcollation
| WHERE t.typtype = 'd'
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname;
< result
< column "oid" "OID"
< column "nspname" "NAME"
< column "typname" "NAME"
< column "format_type" "TEXT"
< column "case" "TEXT"
< column "coalesce" "TEXT"
< column "typnotnull" "BOOL"
< column "coalesce" "TEXT"
< row
: int64 4294967360
: string
| public
: string
| busy
: string
| public.timemultirange
: null
: string
|
: bool false
: string
|
< row
: int64 4294967361
: string
| s.x
: string
| _e
: string
| "s.x".z
: null
: string
|
: bool false
: string
|
< row
: int64 4294967362
: string
| s.x
: string
| d
: string
| "s.x".z
: null
: string
|
: bool false
: string
|
< row
: int64 4294967363
: string
| s.x
: string
| e
: string
| "s.x".a_row
: null
: string
|
: bool false
: string
|
> query
|
| 	SELECT
| 		et.oid,
| 		et.evtname AS trigger_name,
| 		et.evtevent AS event_type,
| 		et.evttags AS tags,
| 		n.nspname AS function_schema,
| 		p.proname AS function_name,
| 		et.evtenabled AS enabled,
| 		obj_description(et.oid, 'pg_event_trigger') AS comment
| 	FROM pg_event_trigger et
| 	JOIN pg_proc p ON et.evtfoid = p.oid
| 	JOIN pg_namespace n ON p.pronamespace = n.oid
| 	ORDER BY et.evtname;
< result
< column "oid" "OID"
< column "trigger_name" "NAME"
< column "event_type" "NAME"
< column "tags" "_TEXT"
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "enabled" "CHAR"
< column "comment" "TEXT"
> query
|
| SELECT w.fdwname,
| 	COALESCE(CASE WHEN w.fdwhandler = 0 THEN '' ELSE w.fdwhandler::regproc::text END, ''),
| 	COALESCE(CASE WHEN w.fdwvalidator = 0 THEN '' ELSE w.fdwvalidator::regproc::text END, ''),
| 	COALESCE(array_to_json(w.fdwoptions)::text, '[]')
| FROM pg_catalog.pg_foreign_data_wrapper w
| WHERE NOT EXISTS (
| 	SELECT 1 FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_catalog.pg_foreign_data_wrapper'::regclass
| 		AND d.objid = w.oid AND d.deptype = 'e'
| )
| ORDER BY w.fdwname;
< result
< column "fdwname" "NAME"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< row
: string
| w
: string
|
: string
|
: string
| []
> query
|
| SELECT s.srvname, w.fdwname, COALESCE(array_to_json(s.srvoptions)::text, '[]'), s.srvtype, s.srvversion
| FROM pg_catalog.pg_foreign_server s
| 	JOIN pg_catalog.pg_foreign_data_wrapper w ON w.oid = s.srvfdw
| WHERE NOT EXISTS (
| 	SELECT 1 FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_catalog.pg_foreign_server'::regclass
| 		AND d.objid = s.oid AND d.deptype = 'e'
| )
| ORDER BY s.srvname;
< result
< column "srvname" "NAME"
< column "fdwname" "NAME"
< column "coalesce" "TEXT"
< column "srvtype" "TEXT"
< column "srvversion" "TEXT"
< row
: string
| s
: string
| w
: string
| []
: null
: null
> commit
< ok

== TestDumpRestoresTableAttributes/default default#2
> exec
|
| SET statement_timeout = 0;
| SET lock_timeout = 0;
| SET idle_in_transaction_session_timeout = 0;
| SET client_encoding = 'UTF8';
| SET standard_conforming_strings = on;
| SELECT pg_catalog.set_config('search_path', '', false);
| SET check_function_bodies = false;
| SET xmloption = content;
| SET client_min_messages = warning;
| SET row_security = off;
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE SCHEMA IF NOT EXISTS "s.x";
|
| ALTER SCHEMA "s.x" OWNER TO "postgres";
|
| CREATE TYPE "public"."pair" AS (
|     "x" integer,
|     "y" text
| );
|
| CREATE TYPE "public"."floatrange" AS RANGE (
|     subtype = double precision,
|     subtype_diff = float8mi,
|     multirange_type_name = public.floatmultirange
| );
|
| SET default_tablespace = '';
|
| CREATE FOREIGN DATA WRAPPER "w";
|
| CREATE OR REPLACE FUNCTION public.a_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.b_calls()
|  RETURNS integer
|  LANGUAGE sql
| RETURN abs(1)
| ;
|
| CREATE OR REPLACE FUNCTION public.c_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE TABLE "public"."child" (
|     "a" numeric(20,-2),
|     "B b" integer
| );
|
| ALTER TABLE "public"."child" OWNER TO "postgres";
|
| CREATE TABLE "public"."part" (
|     "k" integer NOT NULL,
|     "v" integer DEFAULT 1
| ) PARTITION BY RANGE (k);
|
| ALTER TABLE "public"."part" OWNER TO "postgres";
|
| CREATE TABLE "public"."part_1" (
|     "k" integer NOT NULL,
|     "v" integer DEFAULT 1
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "public"."part_1a" (
|     "k" integer NOT NULL,
|     "v" integer DEFAULT 1
| );
|
| CREATE TABLE "public"."part_1b" (
|     "k" integer NOT NULL,
|     "v" integer DEFAULT 1
| );
|
| ALTER TABLE ONLY "public"."part_1" ATTACH PARTITION "public"."part_1a" FOR VALUES IN (1);
|
| ALTER TABLE ONLY "public"."part_1" ATTACH PARTITION "public"."part_1b" FOR VALUES IN (2);
|
| CREATE TABLE "public"."part_2" (
|     "k" integer NOT NULL,
|     "v" integer DEFAULT 1
| );
|
| ALTER TABLE ONLY "public"."part" ATTACH PARTITION "public"."part_1" FOR VALUES FROM (1) TO (10);
|
| ALTER TABLE ONLY "public"."part" ATTACH PARTITION "public"."part_2" DEFAULT;
|
| CREATE OR REPLACE FUNCTION public.time_diff(x time without time zone, y time without time zone)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT EXTRACT(EPOCH FROM (x - y))::float8$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.touch()
|  RETURNS trigger
|  LANGUAGE plpgsql
| AS $function$BEGIN RETURN NEW; END$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.touched(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE TABLE "public"."typed" (
|     "x" integer NOT NULL,
|     "y" text
| );
|
| ALTER TABLE "public"."typed" OWNER TO "postgres";
|
| CREATE UNIQUE INDEX "typed_x" ON "public"."typed" (x);
|
| CREATE OR REPLACE FUNCTION public.z_first(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.z_fixed(x integer)
|  RETURNS integer
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.z_rows(x integer)
|  RETURNS SETOF integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE TABLE "s.x"."z" (
|     "id" integer
| );
|
| ALTER TABLE "s.x"."z" OWNER TO "postgres";
|
| CREATE SERVER "s" FOREIGN DATA WRAPPER "w";
|
| CREATE VIEW "public"."b" AS 
|  SELECT public.a_f(1) AS x;
|
| CREATE OR REPLACE FUNCTION public.c_f(x numeric)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::integer)
| ;
|
| CREATE TYPE "public"."A.r (x)" AS RANGE (
|     subtype = time without time zone,
|     subtype_diff = public.time_diff,
|     multirange_type_name = public."A.r (x)_multirange"
| );
|
| CREATE TYPE "public"."timerange" AS RANGE (
|     subtype = time without time zone,
|     subtype_diff = public.time_diff,
|     multirange_type_name = public.timemultirange
| );
|
| CREATE OR REPLACE FUNCTION public.a_return()
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.z_first(3)
| ;
|
| CREATE TABLE "public"."a_uses" (
|     "x" integer,
|     CONSTRAINT "a_uses_x_check" CHECK (public.z_fixed(x) > 0),
|     CONSTRAINT "a_uses_z_fixed_excl" EXCLUDE USING btree (public.z_fixed(x) WITH =)
| );
|
| ALTER TABLE "public"."a_uses" OWNER TO "postgres";
|
| CREATE INDEX "a_uses_x" ON "public"."a_uses" (public.z_fixed(x));
|
| CREATE VIEW "public"."a_calls" AS 
|  SELECT z,
|     public.z_rows(1) AS z_rows
|    FROM public.z_rows(2) z(z);
|
| CREATE DOMAIN "s.x"."_e" AS "s.x".z;
|
| CREATE DOMAIN "s.x"."d" AS "s.x".z;
|
| CREATE VIEW "public"."c" AS 
|  SELECT x
|    FROM public.b;
|
| CREATE OR REPLACE FUNCTION public.c_f(x text)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::numeric)
| ;
|
| CREATE OR REPLACE FUNCTION public.a_dotted(x public."A.r (x)")
|  RETURNS public."A.r (x)"
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE VIEW "public"."a_dotted_view" AS 
|  SELECT NULL::public."A.r (x)"[] AS x,
|     public."A.r (x)"('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS y;
|
| CREATE OR REPLACE FUNCTION public.a_atomic(x integer DEFAULT public.z_first(1))
|  RETURNS boolean
|  LANGUAGE sql
| BEGIN ATOMIC
|  SELECT ((NULL::public.timerange IS NULL) AND (public.z_first(2) = 2));
| END
| ;
|
| CREATE VIEW "public"."a_test" AS 
|  SELECT x
|    FROM json_to_record('{}'::json) t(x public.timerange);
|
| CREATE TABLE "public"."t" (
|     "a" numeric(20,-2) NOT NULL,
|     "b" numeric(10,2)[],
|     "c" text,
|     "d" character varying(5)[],
|     "e" timestamp(2) with time zone[],
|     "r" public.timerange
| );
|
| ALTER TABLE "public"."t" OWNER TO "postgres";
|
| ALTER TABLE ONLY "public"."t" ADD CONSTRAINT "t_pkey" PRIMARY KEY (a);
|
| CREATE INDEX "t_c" ON "public"."t" (c);
|
| CREATE OR REPLACE FUNCTION public.time_diff(x public.timerange, y public.timerange)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT 1::float8$function$
| ;
|
| CREATE TABLE "public"."a_checked" (
|     "x" time without time zone DEFAULT lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone)),
|     CONSTRAINT "a_checked_x_check" CHECK (public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) @> x)
| );
|
| ALTER TABLE "public"."a_checked" OWNER TO "postgres";
|
| CREATE FOREIGN TABLE "public"."a_far" (
|     "x" time without time zone DEFAULT lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
| ) SERVER "s";
|
| CREATE TABLE "public"."a_parts" (
|     "id" integer,
|     "x" time without time zone
| ) PARTITION BY RANGE (id);
|
| ALTER TABLE "public"."a_parts" OWNER TO "postgres";
|
| CREATE TABLE "public"."a_parts_1" (
|     "id" integer,
|     "x" time without time zone,
|     CONSTRAINT "a_parts_1_id_check" CHECK (public.z_fixed(id) > 0),
|     CONSTRAINT "a_parts_1_x_check" CHECK (x <@ public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
| );
|
| ALTER TABLE ONLY "public"."a_parts" ATTACH PARTITION "public"."a_parts_1" DEFAULT;
|
| CREATE VIEW "public"."a_typeid" AS 
|  SELECT 'public.timerange'::regtype AS x;
|
| CREATE VIEW "public"."a_view" AS 
|  SELECT NULL::public.timerange AS r,
|     public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     public.touched(1) AS t;
|
| CREATE OR REPLACE FUNCTION public.z_rows(x public.a_calls)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
| ;
|
| CREATE OR REPLACE FUNCTION "s.x".f(x "s.x"._e)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
| ;
|
| CREATE OR REPLACE FUNCTION "s.x".a(x "s.x".d)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.a_f(x public.c)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
| ;
|
| CREATE DOMAIN "public"."busy" AS public.timemultirange;
|
| CREATE TABLE "public"."a_hours" (
|     "id" integer,
|     "open" public.timemultirange,
|     "shifts" public._timerange
| );
|
| ALTER TABLE "public"."a_hours" OWNER TO "postgres";
|
| CREATE VIEW "public"."v" AS 
|  SELECT a,
|     c
|    FROM public.t;
|
| CREATE MATERIALIZED VIEW "public"."a_kept" AS 
|  SELECT public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     z
|    FROM public.z_rows(public.touched(2)) z(z)
|   WITH NO DATA;
|
| CREATE TABLE "s.x"."a_row" (
|     "id" integer DEFAULT "s.x".f((NULL::"s.x".z)::"s.x"._e)
| );
|
| ALTER TABLE "s.x"."a_row" OWNER TO "postgres";
|
| CREATE OR REPLACE FUNCTION public.a_free(x public.timemultirange)
|  RETURNS public.busy
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x::public.busy$function$
| ;
|
| CREATE DOMAIN "s.x"."e" AS "s.x".a_row;
|
| CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch();
|
| ALTER TABLE "public"."child"
|     ADD CONSTRAINT "child_a" FOREIGN KEY ("a")
|     REFERENCES "public"."t" ("a")
|     ON DELETE SET NULL (a);
|
| ALTER TABLE "public"."child"
|     ADD CONSTRAINT "child_nv" FOREIGN KEY ("a")
|     REFERENCES "public"."t" ("a") NOT VALID;
|
| ALTER TABLE ONLY "public"."part_1" ALTER COLUMN v SET DEFAULT 9;
|
| ALTER TABLE ONLY "public"."part_1" ENABLE ALWAYS TRIGGER part_touch;
|
| ALTER TABLE ONLY "public"."part_1a" ALTER COLUMN v SET DEFAULT 9;
|
| ALTER TABLE ONLY "public"."part_1a" ENABLE ALWAYS TRIGGER part_touch;
|
| ALTER TABLE ONLY "public"."part_1b" ALTER COLUMN v DROP DEFAULT;
|
| ALTER TABLE ONLY "public"."part_2" REPLICA IDENTITY NOTHING;
|
| ALTER TABLE ONLY "public"."part_2" DISABLE TRIGGER part_touch;
|
| ALTER TABLE ONLY "public"."t" ALTER COLUMN c SET STORAGE EXTERNAL;
|
| ALTER TABLE ONLY "public"."t" ALTER COLUMN c SET STATISTICS 500;
|
| ALTER TABLE ONLY "public"."t" ALTER COLUMN a SET (n_distinct=-0.5);
|
| ALTER TABLE ONLY "public"."t" ALTER COLUMN c SET COMPRESSION pglz;
|
| ALTER TABLE ONLY "public"."t" CLUSTER ON t_c;
|
| ALTER TABLE ONLY "public"."t" REPLICA IDENTITY FULL;
|
| ALTER TABLE ONLY "public"."typed" OF public.pair;
|
| ALTER TABLE ONLY "public"."typed" REPLICA IDENTITY USING INDEX typed_x;
|
| ALTER VIEW "public"."v" ALTER COLUMN "c" SET DEFAULT 'x'::text;
|
|
< ok 0 -

== TestDumpRestoresTableAttributes/default default#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_table_attributes
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_table_attributes_restored
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| template0
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| template1
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
> query
| SHOW server_version_num
< result
< column "server_version_num" "TEXT"
< row
: string
| 170012
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> exec
| SELECT pg_catalog.set_config('search_path', $1, true);
: string
|
< ok 1 -
> query
|
| SELECT
| 	objid
| FROM
| 	pg_depend
| WHERE
| 	deptype = 'e'
| ORDER BY objid
|
< result
< column "objid" "OID"
< row
: int64 13668
< row
: int64 13669
< row
: int64 13670
< row
: int64 13671
> query
|
| SELECT oid, nspname, pg_catalog.pg_get_userbyid(nspowner) as schema_owner,
|        obj_description(oid, 'pg_namespace') as schema_comment
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND nspname NOT LIKE 'pg_temp%'
|   AND nspname NOT LIKE 'pg_toast%'
| ORDER BY nspname;
|
< result
< column "oid" "OID"
< column "nspname" "NAME"
< column "schema_owner" "NAME"
< column "schema_comment" "TEXT"
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967364
: string
| s.x
: string
| postgres
: null
> query
|
| SELECT
| 	nc.nspname AS table_schema,
| 	c.relname AS table_name,
| 	a.attname AS column_name,
| 	CASE
| 		WHEN t.typtype = 'd' THEN 'USER-DEFINED'
| 		WHEN t.typelem <> 0 AND t.typlen = -1 THEN 'ARRAY'
| 		WHEN nt.nspname = 'pg_catalog' THEN pg_catalog.format_type(a.atttypid, NULL)
| 		ELSE 'USER-DEFINED'
| 	END AS data_type,
| 	information_schema._pg_char_max_length(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS character_maximum_length,
| 	information_schema._pg_numeric_precision(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_precision,
| 	-- The view reads the scale's 11 bits as unsigned; a negative one (15) has the top bit set.
| 	(information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) + 1024) % 2048 - 1024 AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
| 	CASE WHEN a.atttypmod >= 0 THEN pg_catalog.format_type(a.atttypid, a.atttypmod) END AS modified_type,
| 	a.attnum AS ordinal_position,
| 	CASE WHEN a.attgenerated = '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END AS column_default,
| 	a.attgenerated AS generation_kind,
| 	CASE WHEN a.attgenerated <> '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END AS generation_expression,
| 	CASE WHEN a.attnotnull THEN 'NO' ELSE 'YES' END AS is_nullable,
| 	co.collname AS collation_name,
| 	NULLIF(nco.nspname, 'pg_catalog') AS collation_schema,
| 	quote_ident(nt.nspname) AS udt_schema,
| 	quote_ident(t.typname) AS udt_name,
| 	CASE a.attidentity WHEN 'a' THEN 'ALWAYS' WHEN 'd' THEN 'BY DEFAULT' END AS identity_generation,
| 	pg_catalog.col_description(c.oid, a.attnum) AS column_comment,
| 	COALESCE(array_to_json(a.attfdwoptions)::text, '[]') AS column_options,
| 	NOT a.attislocal AND c.relkind = 'r' AND NOT c.relispartition AS inherited
| FROM pg_catalog.pg_attribute a
| 	LEFT JOIN pg_catalog.pg_attrdef ad ON a.attrelid = ad.adrelid AND a.attnum = ad.adnum
| 	JOIN pg_catalog.pg_class c ON a.attrelid = c.oid
| 	JOIN pg_catalog.pg_namespace nc ON c.relnamespace = nc.oid
| 	JOIN pg_catalog.pg_type t ON a.atttypid = t.oid
| 	JOIN pg_catalog.pg_namespace nt ON t.typnamespace = nt.oid
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
| 		ON a.attcollation = co.oid
| 		AND CASE WHEN t.typtype = 'd' THEN a.attcollation <> t.typcollation
| 			ELSE nco.nspname <> 'pg_catalog' OR co.collname <> 'default' END
| WHERE a.attnum > 0
| 	AND NOT a.attisdropped
| 	AND c.relkind IN ('r', 'v', 'f', 'p', 'm')
| 	AND nc.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND nc.nspname NOT LIKE 'pg_temp%'
| 	AND nc.nspname NOT LIKE 'pg_toast%'
| ORDER BY nc.nspname, c.relname, a.attnum;
< result
< column "table_schema" "NAME"
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT4"
< column "numeric_precision" "INT4"
< column "numeric_scale" "INT4"
< column "datetime_type" "TEXT"
< column "modified_type" "TEXT"
< column "ordinal_position" "INT2"
< column "column_default" "TEXT"
< column "generation_kind" "CHAR"
< column "generation_expression" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "NAME"
< column "collation_schema" "NAME"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "identity_generation" "TEXT"
< column "column_comment" "TEXT"
< column "column_options" "TEXT"
< column "inherited" "BOOL"
< row
: string
| public
: string
| a_calls
: string
| z
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_calls
: string
| z_rows
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_checked
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 1
: string
| lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_dotted_view
: string
| x
: string
| ARRAY
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| "_A.r (x)"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_dotted_view
: string
| y
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| "A.r (x)"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_far
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 1
: string
| lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| open
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timemultirange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| shifts
: string
| ARRAY
: null
: null
: null
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| _timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_kept
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_kept
: string
| z
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_test
: string
| x
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_typeid
: string
| x
: string
| regtype
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| regtype
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_uses
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| t
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| c
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| child
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| child
: string
| B b
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 1
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 9
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1a
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1a
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 9
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1b
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1b
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_2
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_2
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 1
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| b
: string
| ARRAY
: null
: null
: null
: null
: string
| numeric(10,2)[]
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _numeric
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| c
: string
| text
: null
: null
: null
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| d
: string
| ARRAY
: null
: null
: null
: null
: string
| character varying(5)[]
: int64 4
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _varchar
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| e
: string
| ARRAY
: null
: null
: null
: null
: string
| timestamp(2) with time zone[]
: int64 5
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _timestamptz
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 6
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| typed
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| typed
: string
| y
: string
| text
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| v
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| v
: string
| c
: string
| text
: null
: null
: null
: null
: null
: int64 2
: string
| 'x'::text
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| s.x
: string
| a_row
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: string
| "s.x".f((NULL::"s.x".z)::"s.x"._e)
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| s.x
: string
| z
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
> query
|
| SELECT
|   sc.nspname,
|   cc.relname,
|   sp.nspname,
|   cp.relname
| FROM
|   pg_catalog.pg_inherits i
|   left JOIN pg_catalog.pg_class cp ON cp.oid = i.inhparent
|   left join pg_catalog.pg_class cc ON cc.oid = i.inhrelid
|   left join pg_catalog.pg_namespace sp on cp.relnamespace = sp.oid
|   left join pg_catalog.pg_namespace sc on cc.relnamespace = sc.oid
| WHERE (cp.relkind = 'i' or cp.relkind = 'I') and (cc.relkind = 'i' or cc.relkind = 'I')
| ORDER BY sc.nspname, cc.relname, sp.nspname, cp.relname
|
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "nspname" "NAME"
< column "relname" "NAME"
> query
|
| SELECT 
|     n.nspname as schema_name,
|     t.relname as table_name,
|     i.relname as index_name,
|     am.amname as index_method,
|     ix.indisunique as is_unique,
|     ix.indisprimary as is_primary,
|     pg_get_indexdef(i.oid) as index_definition,
|     -- Get array of key expressions
|     (SELECT array_agg(pg_get_indexdef(i.oid, k + 1, true) ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_expressions,
|     (SELECT array_agg(op.opcname ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      JOIN pg_opclass op ON ix.indclass[k] = op.oid
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_opclass_names,
|     (SELECT array_agg(op.opcdefault ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      JOIN pg_opclass op ON ix.indclass[k] = op.oid
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_opclass_defaults,
|     -- Check if it's a constraint (primary key, unique, or exclude constraint)
|     CASE
|         WHEN ix.indisprimary THEN true
|         WHEN EXISTS (
|             SELECT 1 FROM pg_constraint c
|             -- conrelid has an index and conindid has none.
|             WHERE c.conrelid = ix.indrelid AND c.conindid = i.oid AND c.contype IN ('u', 'p', 'x')
|         ) THEN true
|         ELSE false
|     END as is_constraint,
|     -- A primary key's or unique constraint's comment is the constraint's.
|     COALESCE(
|         (SELECT obj_description(c.oid, 'pg_constraint') FROM pg_constraint c
|          WHERE c.conindid = i.oid AND c.conrelid = t.oid AND c.contype IN ('u', 'p')),
|         obj_description(i.oid)) as comment,
|     -- Extract indoption array for sort order information (ASC/DESC, NULLS FIRST/LAST)
|     ix.indoption as index_options,
|     -- A primary key's or unique constraint's DEFERRABLE and INITIALLY DEFERRED.
|     COALESCE(kc.condeferrable, false),
|     COALESCE(kc.condeferred, false)
| FROM pg_class i
| JOIN pg_index ix ON i.oid = ix.indexrelid
| JOIN pg_class t ON ix.indrelid = t.oid
| JOIN pg_namespace n ON t.relnamespace = n.oid
| JOIN pg_am am ON i.relam = am.oid
| LEFT JOIN pg_constraint kc ON kc.conindid = i.oid AND kc.conrelid = t.oid AND kc.contype IN ('u', 'p')
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.relname, i.relname;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "index_name" "NAME"
< column "index_method" "NAME"
< column "is_unique" "BOOL"
< column "is_primary" "BOOL"
< column "index_definition" "TEXT"
< column "key_expressions" "_TEXT"
< column "key_opclass_names" "_NAME"
< column "key_opclass_defaults" "_BOOL"
< column "is_constraint" "BOOL"
< column "comment" "TEXT"
< column "index_options" "-"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< row
: string
| public
: string
| a_uses
: string
| a_uses_x
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX a_uses_x ON public.a_uses USING btree (public.z_fixed(x))
: string
| {public.z_fixed(x)}
: string
| {int4_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
< row
: string
| public
: string
| a_uses
: string
| a_uses_z_fixed_excl
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX a_uses_z_fixed_excl ON public.a_uses USING btree (public.z_fixed(x))
: string
| {public.z_fixed(x)}
: string
| {int4_ops}
: string
| {t}
: bool true
: null
: string
| 0
: bool false
: bool false
< row
: string
| public
: string
| t
: string
| t_c
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX t_c ON public.t USING btree (c)
: string
| {c}
: string
| {text_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
< row
: string
| public
: string
| t
: string
| t_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)
: string
| {a}
: string
| {numeric_ops}
: string
| {t}
: bool true
: null
: string
| 0
: bool false
: bool false
< row
: string
| public
: string
| typed
: string
| typed_x
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX typed_x ON public.typed USING btree (x)
: string
| {x}
: string
| {int4_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
| 		pt.tgenabled as enabled,
| 		obj_description(pt.oid) as trigger_comment
| 	FROM pg_trigger as pt
| 		LEFT JOIN pg_class as pc ON pc.oid = pt.tgrelid
| 		LEFT JOIN pg_namespace as pn ON pn.oid = pc.relnamespace
| 	WHERE pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information') AND pt.tgisinternal = false AND pt.tgparentid = 0
| 	ORDER BY pn.nspname, pc.relname, pt.tgname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "trigger_name" "NAME"
< column "trigger_def" "TEXT"
< column "enabled" "CHAR"
< column "trigger_comment" "TEXT"
< row
: int64 4294967365
: string
| public
: string
| part
: string
| part_touch
: string
| CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch()
: string
| O
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
|     pg_catalog.obj_description(con.oid, 'pg_constraint'),
|     NOT con.conislocal AND rel.relkind = 'r' AND NOT rel.relispartition
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
|         WHERE contype = 'c' and nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, con.conname
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "obj_description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| a_checked
: string
| a_checked_x_check
: string
| CHECK (public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) @> x)
: null
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| a_parts_1_id_check
: string
| CHECK (public.z_fixed(id) > 0)
: null
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| a_parts_1_x_check
: string
| CHECK (x <@ public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: null
: bool false
< row
: string
| public
: string
| a_uses
: string
| a_uses_x_check
: string
| CHECK (public.z_fixed(x) > 0)
: null
: bool false
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
| 	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
|         WHERE contype = 'x' and nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, con.conname
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "coalesce" "TEXT"
< row
: string
| public
: string
| a_uses
: string
| a_uses_z_fixed_excl
: string
| EXCLUDE USING btree (public.z_fixed(x) WITH =)
: string
|
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT a.attname FROM pg_catalog.unnest(c.conkey) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_columns,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT a.attname FROM pg_catalog.unnest(c.confkey) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.confrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_ref_columns,
| 	pg_catalog.obj_description(c.oid, 'pg_constraint') AS fk_comment,
| 	c.condeferrable,
| 	c.condeferred,
| 	NOT c.convalidated,
| 	COALESCE((SELECT ' (' || pg_catalog.string_agg(pg_catalog.quote_ident(a.attname), ', ' ORDER BY k.ord) || ')'
| 		FROM pg_catalog.unnest(c.confdelsetcols) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum), '') AS delete_columns
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| 	AND c.contype = 'f'
| 	AND c.conparentid = 0
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_columns" "TEXT"
< column "fk_ref_columns" "TEXT"
< column "fk_comment" "TEXT"
< column "condeferrable" "BOOL"
< column "condeferred" "BOOL"
< column "?column?" "BOOL"
< column "delete_columns" "TEXT"
< row
: string
| public
: string
| child
: string
| child_a
: string
| public
: string
| t
: string
| n
: string
| a
: string
| s
: string
| ["a"]
: string
| ["a"]
: null
: bool false
: bool false
: bool false
: string
|  (a)
< row
: string
| public
: string
| child
: string
| child_nv
: string
| public
: string
| t
: string
| a
: string
| a
: string
| s
: string
| ["a"]
: string
| ["a"]
: null
: bool false
: bool false
: bool true
: string
|
> query
| SELECT
| 		n.nspname AS foreign_table_schema,
| 		c.relname AS foreign_table_name,
| 		current_database() AS foreign_server_catalog,
| 		s.srvname AS foreign_server_name
| 	FROM pg_catalog.pg_foreign_table t
| 		JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
| 		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_catalog.pg_foreign_server s ON s.oid = t.ftserver
| 	WHERE c.relkind = 'f'
| 	ORDER BY n.nspname, c.relname;
< result
< column "foreign_table_schema" "NAME"
< column "foreign_table_name" "NAME"
< column "foreign_server_catalog" "NAME"
< column "foreign_server_name" "NAME"
< row
: string
| public
: string
| a_far
: string
| omni_table_attributes_restored
: string
| s
> query
|
| SELECT n.nspname, c.relname, COALESCE(array_to_json(t.ftoptions)::text, '[]'), c.oid,
| 	COALESCE(pg_catalog.obj_description(c.oid, 'pg_class'), '')
| FROM pg_catalog.pg_foreign_table t
| 	JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'f'
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "coalesce" "TEXT"
< column "oid" "OID"
< column "coalesce" "TEXT"
< row
: string
| public
: string
| a_far
: string
| []
: int64 4294967366
: string
|
> query
|
| SELECT n.nspname, c.relname, pol.polname, NOT pol.polpermissive,
| 	CASE pol.polcmd WHEN 'r' THEN 'SELECT' WHEN 'a' THEN 'INSERT' WHEN 'w' THEN 'UPDATE' WHEN 'd' THEN 'DELETE' ELSE 'ALL' END,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT CASE WHEN r.oid = 0 THEN 'public' ELSE pg_catalog.pg_get_userbyid(r.oid)::text END
| 		FROM pg_catalog.unnest(pol.polroles) WITH ORDINALITY AS r(oid, ord) ORDER BY r.ord))::text,
| 	COALESCE(pg_catalog.pg_get_expr(pol.polqual, pol.polrelid), ''),
| 	COALESCE(pg_catalog.pg_get_expr(pol.polwithcheck, pol.polrelid), ''),
| 	COALESCE(pg_catalog.obj_description(pol.oid, 'pg_policy'), '')
| FROM pg_catalog.pg_policy pol
| 	JOIN pg_catalog.pg_class c ON c.oid = pol.polrelid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, c.relname, pol.polname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "polname" "NAME"
< column "?column?" "BOOL"
< column "case" "TEXT"
< column "array_to_json" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
> query
|
| SELECT cn.nspname, c.relname, pn.nspname, p.relname
| FROM pg_catalog.pg_inherits i
| 	JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid
| 	JOIN pg_catalog.pg_namespace cn ON cn.oid = c.relnamespace
| 	JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| 	JOIN pg_catalog.pg_namespace pn ON pn.oid = p.relnamespace
| WHERE c.relkind = 'r' AND NOT c.relispartition
| 	AND cn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND cn.nspname NOT LIKE 'pg_temp%'
| 	AND cn.nspname NOT LIKE 'pg_toast%'
| ORDER BY cn.nspname, c.relname, i.inhseqno;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "nspname" "NAME"
< column "relname" "NAME"
> query
|
| 	SELECT pc.oid, tbl.schemaname, tbl.tablename,
| 		pg_table_size(pc.oid),
| 		pg_indexes_size(pc.oid),
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid) AS comment,
| 		tbl.tableowner,
| 		pc.relpersistence = 'u',
| 		pc.relrowsecurity,
| 		pc.relforcerowsecurity,
| 		pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(pc.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = pc.reltoastrelid ORDER BY u.n)))::text
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND tbl.schemaname NOT LIKE 'pg_temp%'
| 	  AND tbl.schemaname NOT LIKE 'pg_toast%' AND pc.relispartition IS FALSE
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "pg_table_size" "INT8"
< column "pg_indexes_size" "INT8"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "tableowner" "NAME"
< column "?column?" "BOOL"
< column "relrowsecurity" "BOOL"
< column "relforcerowsecurity" "BOOL"
< column "array_to_json" "TEXT"
< row
: int64 4294967367
: string
| public
: string
| a_checked
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967368
: string
| public
: string
| a_hours
: int64 8192
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967369
: string
| public
: string
| a_parts
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967370
: string
| public
: string
| a_uses
: int64 0
: int64 16384
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967371
: string
| public
: string
| child
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967372
: string
| public
: string
| part
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967373
: string
| public
: string
| t
: int64 8192
: int64 16384
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967374
: string
| public
: string
| typed
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967375
: string
| s.x
: string
| a_row
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967376
: string
| s.x
: string
| z
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound,
| 	pg_get_partkeydef(i2.inhparent) AS part_key_def,
| 	pg_catalog.obj_description(c.oid, 'pg_class') AS partition_comment,
| 	pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(c.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = c.reltoastrelid ORDER BY u.n)))::text
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
< column "part_key_def" "TEXT"
< column "partition_comment" "TEXT"
< column "array_to_json" "TEXT"
< row
: string
| public
: string
| part_1
: string
| public
: string
| part
: string
| r
: string
| FOR VALUES FROM (1) TO (10)
: string
| RANGE (k)
: null
: string
| []
< row
: string
| public
: string
| part_1a
: string
| public
: string
| part_1
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (v)
: null
: string
| []
< row
: string
| public
: string
| part_1b
: string
| public
: string
| part_1
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (v)
: null
: string
| []
< row
: string
| public
: string
| part_2
: string
| public
: string
| part
: string
| r
: string
| DEFAULT
: string
| RANGE (k)
: null
: string
| []
< row
: string
| public
: string
| a_parts_1
: string
| public
: string
| a_parts
: string
| r
: string
| DEFAULT
: string
| RANGE (id)
: null
: string
| []
> query
|
| SELECT n.nspname, c.relname, x.alter
| FROM (SELECT c.oid, 0, 0, 'OF ' || c.reloftype::pg_catalog.regtype::text FROM pg_catalog.pg_class c WHERE c.reloftype <> 0
| UNION ALL
| SELECT a.attrelid, 2, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STORAGE '
| 			|| CASE a.attstorage WHEN 'p' THEN 'PLAIN' WHEN 'e' THEN 'EXTERNAL' WHEN 'm' THEN 'MAIN' ELSE 'EXTENDED' END
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid = a.atttypid
| 		WHERE a.attnum > 0 AND a.attstorage <> t.typstorage
| UNION ALL
| SELECT a.attrelid, 3, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STATISTICS ' || a.attstattarget
| 		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attstattarget >= 0
| UNION ALL
| SELECT a.attrelid, 4, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET (' || o || ')'
| 		FROM pg_catalog.pg_attribute a, pg_catalog.unnest(a.attoptions) o WHERE a.attnum > 0 AND NOT a.attisdropped AND o LIKE 'n_distinct%'
| UNION ALL
| SELECT i.indrelid, 6, 0, 'CLUSTER ON ' || pg_catalog.quote_ident(ic.relname)
| 		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisclustered
| UNION ALL
| SELECT c.oid, 7, 0, 'REPLICA IDENTITY ' || CASE c.relreplident WHEN 'f' THEN 'FULL' ELSE 'NOTHING' END
| 		FROM pg_catalog.pg_class c WHERE c.relreplident IN ('f', 'n')
| UNION ALL
| SELECT i.indrelid, 7, 0, 'REPLICA IDENTITY USING INDEX ' || pg_catalog.quote_ident(ic.relname)
| 		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisreplident
| UNION ALL
| SELECT a.attrelid, 1, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname)
| 			|| COALESCE(' SET DEFAULT ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), ' DROP DEFAULT')
| 		FROM pg_catalog.pg_class c
| 			JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped AND a.attidentity = '' AND a.attgenerated = ''
| 			JOIN pg_catalog.pg_attribute ra ON ra.attrelid = pg_catalog.pg_partition_root(c.oid) AND ra.attname = a.attname AND (a.atthasdef OR ra.atthasdef)
| 			LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 			LEFT JOIN pg_catalog.pg_attrdef rd ON rd.adrelid = ra.attrelid AND rd.adnum = ra.attnum
| 		WHERE c.relispartition AND pg_catalog.pg_get_expr(d.adbin, d.adrelid) IS DISTINCT FROM pg_catalog.pg_get_expr(rd.adbin, rd.adrelid)
| UNION ALL
| SELECT t.tgrelid, 8, 0, CASE t.tgenabled WHEN 'D' THEN 'DISABLE' WHEN 'R' THEN 'ENABLE REPLICA' WHEN 'A' THEN 'ENABLE ALWAYS' ELSE 'ENABLE' END
| 			|| ' TRIGGER ' || pg_catalog.quote_ident(t.tgname)
| 		FROM pg_catalog.pg_trigger t
| 			JOIN pg_catalog.pg_trigger o ON o.tgname = t.tgname AND o.tgparentid = 0
| 				AND o.tgrelid IN (SELECT pg_catalog.pg_partition_ancestors(t.tgrelid))
| 		WHERE t.tgparentid <> 0 AND NOT t.tgisinternal AND t.tgenabled <> o.tgenabled
| UNION ALL
| SELECT a.attrelid, 5, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET COMPRESSION '
| 			|| CASE a.attcompression WHEN 'p' THEN 'pglz' ELSE 'lz4' END
| 		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attcompression <> '') AS x(relid, kind, attnum, alter)
| 	JOIN pg_catalog.pg_class c ON c.oid = x.relid AND c.relkind IN ('r', 'p')
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, c.relname, x.kind, x.attnum, x.alter;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "alter" "TEXT"
< row
: string
| public
: string
| part_1
: string
| ALTER COLUMN v SET DEFAULT 9
< row
: string
| public
: string
| part_1
: string
| ENABLE ALWAYS TRIGGER part_touch
< row
: string
| public
: string
| part_1a
: string
| ALTER COLUMN v SET DEFAULT 9
< row
: string
| public
: string
| part_1a
: string
| ENABLE ALWAYS TRIGGER part_touch
< row
: string
| public
: string
| part_1b
: string
| ALTER COLUMN v DROP DEFAULT
< row
: string
| public
: string
| part_2
: string
| REPLICA IDENTITY NOTHING
< row
: string
| public
: string
| part_2
: string
| DISABLE TRIGGER part_touch
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET STORAGE EXTERNAL
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET STATISTICS 500
< row
: string
| public
: string
| t
: string
| ALTER COLUMN a SET (n_distinct=-0.5)
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET COMPRESSION pglz
< row
: string
| public
: string
| t
: string
| CLUSTER ON t_c
< row
: string
| public
: string
| t
: string
| REPLICA IDENTITY FULL
< row
: string
| public
: string
| typed
: string
| OF public.pair
< row
: string
| public
: string
| typed
: string
| REPLICA IDENTITY USING INDEX typed_x
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option'),
| 	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_invoker'), false),
| 	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_barrier'), false)
| FROM pg_catalog.pg_views v
| 	LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = v.viewname AND pc.relnamespace = n.oid AND pc.relkind = 'v'
| WHERE v.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND v.schemaname NOT LIKE 'pg_temp%'
|   AND v.schemaname NOT LIKE 'pg_toast%'
| ORDER BY v.schemaname, v.viewname;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< column "upper" "TEXT"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< row
: int64 4294967377
: string
| public
: string
| a_calls
: string
|  SELECT z,
|     public.z_rows(1) AS z_rows
|    FROM public.z_rows(2) z(z);
: null
: null
: bool false
: bool false
< row
: int64 4294967378
: string
| public
: string
| a_dotted_view
: string
|  SELECT NULL::public."A.r (x)"[] AS x,
|     public."A.r (x)"('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS y;
: null
: null
: bool false
: bool false
< row
: int64 4294967379
: string
| public
: string
| a_test
: string
|  SELECT x
|    FROM json_to_record('{}'::json) t(x public.timerange);
: null
: null
: bool false
: bool false
< row
: int64 4294967380
: string
| public
: string
| a_typeid
: string
|  SELECT 'public.timerange'::regtype AS x;
: null
: null
: bool false
: bool false
< row
: int64 4294967381
: string
| public
: string
| a_view
: string
|  SELECT NULL::public.timerange AS r,
|     public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     public.touched(1) AS t;
: null
: null
: bool false
: bool false
< row
: int64 4294967382
: string
| public
: string
| b
: string
|  SELECT public.a_f(1) AS x;
: null
: null
: bool false
: bool false
< row
: int64 4294967383
: string
| public
: string
| c
: string
|  SELECT x
|    FROM public.b;
: null
: null
: bool false
: bool false
< row
: int64 4294967384
: string
| public
: string
| v
: string
|  SELECT a,
|     c
|    FROM public.t;
: null
: null
: bool false
: bool false
> query
|
| 		SELECT
| 			n.nspname,
| 			c.relname,
| 			r.rulename,
| 			r.ev_enabled,
| 			pg_get_ruledef(r.oid, true)
| 		FROM pg_rewrite r
| 		JOIN pg_class c ON c.oid = r.ev_class
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 			AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		ORDER BY n.nspname, c.relname, r.rulename;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "rulename" "NAME"
< column "ev_enabled" "CHAR"
< column "pg_get_ruledef" "TEXT"
> query
|
| SELECT pc.oid, m.schemaname, m.matviewname, m.definition, obj_description(pc.oid),
| 	pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(pc.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = pc.reltoastrelid ORDER BY u.n)))::text
| FROM pg_catalog.pg_matviews m
| 	LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = m.matviewname AND pc.relnamespace = n.oid AND pc.relkind = 'm'
| WHERE m.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND m.schemaname NOT LIKE 'pg_temp%'
|   AND m.schemaname NOT LIKE 'pg_toast%'
| ORDER BY m.schemaname, m.matviewname;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< column "array_to_json" "TEXT"
< row
: int64 4294967385
: string
| public
: string
| a_kept
: string
|  SELECT public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     z
|    FROM public.z_rows(public.touched(2)) z(z);
: null
: string
| []
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	COALESCE(pg_attribute.attname, '') as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	LEFT JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 		AND pg_attribute.attnum > 0
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE (pg_depend.refobjsubid = 0 OR pg_attribute.attnum IS NOT NULL)
| 	AND source_table.oid <> dependency_view.oid
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND dependency_ns.nspname NOT LIKE 'pg_temp%'
| 	AND dependency_ns.nspname NOT LIKE 'pg_toast%'
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| public
: string
| c
: string
| public
: string
| b
: string
| x
< row
: string
| public
: string
| v
: string
| public
: string
| t
: string
| a
< row
: string
| public
: string
| v
: string
| public
: string
| t
: string
| c
> query
|
| select
| 	p.oid as function_oid,
| 	pt.typrelid as table_oid
| from pg_proc p
| 	left join pg_depend d on p.oid = d.objid
| 	left join pg_type pt on d.refobjid = pt.oid
| 	left join pg_namespace n on p.pronamespace = n.oid
| where n.nspname not in ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
|   AND p.prokind <> 'a'
|   AND pt.typrelid IS NOT NULL
| order by function_oid, table_oid
|
< result
< column "function_oid" "OID"
< column "table_oid" "OID"
< row
: int64 4294967386
: int64 0
< row
: int64 4294967386
: int64 0
< row
: int64 4294967387
: int64 0
< row
: int64 4294967387
: int64 0
< row
: int64 4294967388
: int64 0
< row
: int64 4294967388
: int64 0
< row
: int64 4294967389
: int64 0
< row
: int64 4294967389
: int64 0
< row
: int64 4294967389
: int64 0
< row
: int64 4294967390
: int64 0
< row
: int64 4294967390
: int64 0
< row
: int64 4294967390
: int64 0
< row
: int64 4294967391
: int64 0
< row
: int64 4294967391
: int64 0
< row
: int64 4294967392
: int64 0
< row
: int64 4294967392
: int64 0
< row
: int64 4294967393
: int64 0
< row
: int64 4294967393
: int64 0
< row
: int64 4294967394
: int64 0
< row
: int64 4294967394
: int64 0
< row
: int64 4294967394
: int64 0
< row
: int64 4294967395
: int64 0
< row
: int64 4294967395
: int64 0
< row
: int64 4294967395
: int64 0
< row
: int64 4294967396
: int64 0
< row
: int64 4294967396
: int64 0
< row
: int64 4294967397
: int64 0
< row
: int64 4294967397
: int64 0
< row
: int64 4294967398
: int64 0
< row
: int64 4294967398
: int64 0
< row
: int64 4294967399
: int64 0
< row
: int64 4294967399
: int64 0
< row
: int64 4294967399
: int64 0
< row
: int64 4294967400
: int64 0
< row
: int64 4294967400
: int64 0
< row
: int64 4294967400
: int64 0
< row
: int64 4294967401
: int64 0
< row
: int64 4294967402
: int64 0
< row
: int64 4294967403
: int64 0
< row
: int64 4294967404
: int64 4294967377
< row
: int64 4294967405
: int64 0
< row
: int64 4294967406
: int64 0
< row
: int64 4294967407
: int64 4294967383
< row
: int64 4294967408
: int64 0
< row
: int64 4294967408
: int64 0
> query
|
| select p.oid, n.nspname as function_schema,
| 	p.proname as function_name,
| 	pg_catalog.pg_get_function_identity_arguments(p.oid) as arguments,
| 	case when l.lanname = 'internal' then p.prosrc
| 			else pg_get_functiondef(p.oid)
| 			end as definition,
| 	pg_catalog.obj_description(p.oid) as comment
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype
| where n.nspname not in ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
|   AND p.prokind <> 'a'
|   AND p.oid NOT IN (
| 	SELECT d.objid
| 	FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_proc'::regclass
| 		AND d.refclassid = 'pg_type'::regclass
| 		AND d.deptype = 'i'
| 		AND d.refobjid IN (
| 			SELECT rngtypid FROM pg_catalog.pg_range
| 			UNION SELECT rngmultitypid FROM pg_catalog.pg_range WHERE rngmultitypid <> 0
| 		)
|   )
| order by function_schema, function_name, arguments;
< result
< column "oid" "OID"
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "arguments" "TEXT"
< column "definition" "TEXT"
< column "comment" "TEXT"
< row
: int64 4294967402
: string
| public
: string
| a_atomic
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.a_atomic(x integer DEFAULT public.z_first(1))
|  RETURNS boolean
|  LANGUAGE sql
| BEGIN ATOMIC
|  SELECT ((NULL::public.timerange IS NULL) AND (public.z_first(2) = 2));
| END
|
: null
< row
: int64 4294967401
: string
| public
: string
| a_dotted
: string
| x public."A.r (x)"
: string
| CREATE OR REPLACE FUNCTION public.a_dotted(x public."A.r (x)")
|  RETURNS public."A.r (x)"
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967409
: string
| public
: string
| a_f
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.a_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967407
: string
| public
: string
| a_f
: string
| x public.c
: string
| CREATE OR REPLACE FUNCTION public.a_f(x public.c)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967408
: string
| public
: string
| a_free
: string
| x public.timemultirange
: string
| CREATE OR REPLACE FUNCTION public.a_free(x public.timemultirange)
|  RETURNS public.busy
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x::public.busy$function$
|
: null
< row
: int64 4294967410
: string
| public
: string
| a_return
: string
|
: string
| CREATE OR REPLACE FUNCTION public.a_return()
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.z_first(3)
|
: null
< row
: int64 4294967411
: string
| public
: string
| b_calls
: string
|
: string
| CREATE OR REPLACE FUNCTION public.b_calls()
|  RETURNS integer
|  LANGUAGE sql
| RETURN abs(1)
|
: null
< row
: int64 4294967412
: string
| public
: string
| c_f
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.c_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967413
: string
| public
: string
| c_f
: string
| x numeric
: string
| CREATE OR REPLACE FUNCTION public.c_f(x numeric)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::integer)
|
: null
< row
: int64 4294967414
: string
| public
: string
| c_f
: string
| x text
: string
| CREATE OR REPLACE FUNCTION public.c_f(x text)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::numeric)
|
: null
< row
: int64 4294967403
: string
| public
: string
| time_diff
: string
| x public.timerange, y public.timerange
: string
| CREATE OR REPLACE FUNCTION public.time_diff(x public.timerange, y public.timerange)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT 1::float8$function$
|
: null
< row
: int64 4294967415
: string
| public
: string
| time_diff
: string
| x time without time zone, y time without time zone
: string
| CREATE OR REPLACE FUNCTION public.time_diff(x time without time zone, y time without time zone)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT EXTRACT(EPOCH FROM (x - y))::float8$function$
|
: null
< row
: int64 4294967416
: string
| public
: string
| touch
: string
|
: string
| CREATE OR REPLACE FUNCTION public.touch()
|  RETURNS trigger
|  LANGUAGE plpgsql
| AS $function$BEGIN RETURN NEW; END$function$
|
: null
< row
: int64 4294967417
: string
| public
: string
| touched
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.touched(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967418
: string
| public
: string
| z_first
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_first(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967419
: string
| public
: string
| z_fixed
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_fixed(x integer)
|  RETURNS integer
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967420
: string
| public
: string
| z_rows
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_rows(x integer)
|  RETURNS SETOF integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967404
: string
| public
: string
| z_rows
: string
| x public.a_calls
: string
| CREATE OR REPLACE FUNCTION public.z_rows(x public.a_calls)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967406
: string
| s.x
: string
| a
: string
| x "s.x".d
: string
| CREATE OR REPLACE FUNCTION "s.x".a(x "s.x".d)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967405
: string
| s.x
: string
| f
: string
| x "s.x"._e
: string
| CREATE OR REPLACE FUNCTION "s.x".f(x "s.x"._e)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
> query
|
| 	SELECT
| 		c.oid,
| 		refobjid AS owning_tab,
| 		refobjsubid AS owning_col
| 	FROM pg_class c
|   		LEFT JOIN pg_depend d ON
|   			(c.relkind =  'S' AND
|                 d.classid = 'pg_class'::regclass AND d.objid = c.oid AND
|                 d.objsubid = 0 AND
|                 d.refclassid = 'pg_class'::regclass AND d.deptype IN ('a', 'i'))
| 	WHERE refobjid is NOT NULL and refobjsubid is NOT NULL
| 	ORDER BY c.oid;
< result
< column "oid" "OID"
< column "owning_tab" "OID"
< column "owning_col" "INT4"
> query
|
| 	SELECT
| 		pc.oid,
| 		s.schemaname,
| 		s.sequencename,
| 		s.data_type,
| 		s.start_value,
| 		s.min_value,
| 		s.max_value,
| 		s.increment_by,
| 		s.cycle,
| 		s.cache_size,
| 		s.last_value,
| 		pg_catalog.obj_description(pc.oid) as sequence_comment,
| 		pc.relpersistence = 'u'
| 	FROM pg_sequences s
| 		LEFT JOIN pg_namespace n ON n.nspname = s.schemaname
| 		LEFT JOIN pg_class pc ON pc.relname = s.sequencename AND pc.relnamespace = n.oid AND pc.relkind = 'S'
| 	WHERE s.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND s.schemaname NOT LIKE 'pg_temp%%'
| 	  AND s.schemaname NOT LIKE 'pg_toast%%'
| 	ORDER BY s.schemaname, s.sequencename;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "increment_by" "INT8"
< column "cycle" "BOOL"
< column "cache_size" "INT8"
< column "last_value" "INT8"
< column "sequence_comment" "TEXT"
< column "?column?" "BOOL"
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pt.typname as enum_name,
| 		pe.enumlabel as enum_value,
| 		pg_catalog.obj_description(pt.oid) as enum_comment
| 	FROM pg_type as pt
| 		JOIN pg_namespace as pn ON pt.typnamespace = pn.oid
| 		LEFT JOIN pg_enum as pe ON pe.enumtypid = pt.oid
| 	WHERE pt.typtype = 'e'
| 	  AND pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND pn.nspname NOT LIKE 'pg_temp%'
| 	  AND pn.nspname NOT LIKE 'pg_toast%'
| 	ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "enum_name" "NAME"
< column "enum_value" "NAME"
< column "enum_comment" "TEXT"
> query
|
| 	SELECT
| 		pt.oid,
| 		pc.oid,
| 		pn.nspname AS schema_name,
| 		pt.typname AS type_name,
| 		pg_catalog.obj_description(pt.oid) AS type_comment,
| 		a.attname AS attribute_name,
| 		CASE
| 			WHEN en.nspname IS NOT NULL
| 				AND en.nspname NOT IN ('pg_catalog', 'information_schema')
| 				AND position(quote_ident(en.nspname) || '.' IN pg_catalog.format_type(a.atttypid, a.atttypmod)) <> 1
| 			THEN quote_ident(en.nspname) || '.' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			ELSE pg_catalog.format_type(a.atttypid, a.atttypmod)
| 		END AS attribute_type,
| 		CASE
| 			WHEN co.collname IS NULL THEN NULL
| 			WHEN nco.nspname <> 'pg_catalog' THEN quote_ident(nco.nspname) || '.' || quote_ident(co.collname)
| 			ELSE quote_ident(co.collname)
| 		END AS attribute_collation,
| 		pg_catalog.col_description(pc.oid, a.attnum) AS attribute_comment
| 	FROM pg_type pt
| 		JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| 		JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| 		LEFT JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| 		LEFT JOIN pg_type at ON at.oid = a.atttypid
| 		LEFT JOIN pg_type et ON et.oid = CASE WHEN at.typlen = -1 AND at.typelem <> 0 THEN at.typelem ELSE at.oid END
| 		LEFT JOIN pg_namespace en ON en.oid = et.typnamespace
| 		LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
| 			ON a.attcollation = co.oid AND (nco.nspname <> 'pg_catalog' OR co.collname <> 'default')
| 	WHERE pn.nspname NOT LIKE 'pg_temp%'
| 	  AND pn.nspname NOT LIKE 'pg_toast%'
| 	ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "oid" "OID"
< column "oid" "OID"
< column "schema_name" "NAME"
< column "type_name" "NAME"
< column "type_comment" "TEXT"
< column "attribute_name" "NAME"
< column "attribute_type" "TEXT"
< column "attribute_collation" "TEXT"
< column "attribute_comment" "TEXT"
< row
: int64 4294967421
: int64 4294967422
: string
| public
: string
| pair
: null
: string
| x
: string
| integer
: null
: null
< row
: int64 4294967421
: int64 4294967422
: string
| public
: string
| pair
: null
: string
| y
: string
| text
: null
: null
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	c.colllocale AS locale,
| 	c.collisdeterministic AS deterministic,
| 	c.collicurules AS rules,
| 	pg_catalog.obj_description(c.oid, 'pg_collation') AS comment
| FROM pg_catalog.pg_collation c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.collnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| 	AND (c.collencoding = -1
| 		OR c.collencoding = (SELECT d.encoding FROM pg_catalog.pg_database d WHERE d.datname = pg_catalog.current_database()))
| ORDER BY n.nspname, c.collname;
< result
< column "oid" "OID"
< column "collation_schema" "NAME"
< column "collation_name" "NAME"
< column "provider" "CHAR"
< column "lc_collate" "TEXT"
< column "lc_ctype" "TEXT"
< column "locale" "TEXT"
< column "deterministic" "BOOL"
< column "rules" "TEXT"
< column "comment" "TEXT"
> query
|
| SELECT
| 	r.rngtypid AS oid,
| 	n.nspname AS schema_name,
| 	t.typname AS type_name,
| 	pg_catalog.format_type(r.rngsubtype, NULL) AS subtype,
| 	CASE WHEN o.opcdefault THEN NULL ELSE quote_ident(opc_n.nspname) || '.' || quote_ident(o.opcname) END AS subtype_opclass,
| 	CASE WHEN r.rngcollation <> 0 AND r.rngcollation <> st.typcollation
| 		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END AS collation,
| 	NULLIF(r.rngcanonical, 0)::regproc::text AS canonical,
| 	NULLIF(r.rngsubdiff, 0)::regproc::text AS subtype_diff,
| 	CASE WHEN r.rngmultitypid <> 0 THEN pg_catalog.format_type(r.rngmultitypid, NULL) END AS multirange_name,
| 	pg_catalog.obj_description(r.rngtypid, 'pg_type') AS comment
| FROM pg_catalog.pg_range r
| 	JOIN pg_catalog.pg_type t ON t.oid = r.rngtypid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| 	JOIN pg_catalog.pg_type st ON st.oid = r.rngsubtype
| 	LEFT JOIN pg_catalog.pg_opclass o ON o.oid = r.rngsubopc
| 	LEFT JOIN pg_catalog.pg_namespace opc_n ON opc_n.oid = o.opcnamespace
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
| 		ON co.oid = r.rngcollation
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "type_name" "NAME"
< column "subtype" "TEXT"
< column "subtype_opclass" "TEXT"
< column "collation" "TEXT"
< column "canonical" "TEXT"
< column "subtype_diff" "TEXT"
< column "multirange_name" "TEXT"
< column "comment" "TEXT"
< row
: int64 4294967423
: string
| public
: string
| A.r (x)
: string
| time without time zone
: null
: null
: null
: string
| public.time_diff
: string
| public."A.r (x)_multirange"
: null
< row
: int64 4294967424
: string
| public
: string
| floatrange
: string
| double precision
: null
: null
: null
: string
| float8mi
: string
| public.floatmultirange
: null
< row
: int64 4294967425
: string
| public
: string
| timerange
: string
| time without time zone
: null
: null
: null
: string
| public.time_diff
: string
| public.timemultirange
: null
> query
|
| SELECT n.nspname, t.typname, con.conname, pg_catalog.pg_get_constraintdef(con.oid, true),
| 	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
| FROM pg_catalog.pg_constraint con
| 	JOIN pg_catalog.pg_type t ON t.oid = con.contypid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| WHERE con.contype = 'c'
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname, con.conname;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "coalesce" "TEXT"
> query
|
| SELECT
| 	t.oid,
| 	n.nspname,
| 	t.typname,
| 	pg_catalog.format_type(t.typbasetype, t.typtypmod),
| 	CASE WHEN t.typcollation <> 0 AND t.typcollation <> bt.typcollation
| 		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END,
| 	COALESCE(pg_catalog.pg_get_expr(t.typdefaultbin, 0), ''),
| 	t.typnotnull,
| 	COALESCE(pg_catalog.obj_description(t.oid, 'pg_type'), '')
| FROM pg_catalog.pg_type t
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| 	JOIN pg_catalog.pg_type bt ON bt.oid = t.typbasetype
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
| 		ON co.oid = t.typcollation
| WHERE t.typtype = 'd'
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname;
< result
< column "oid" "OID"
< column "nspname" "NAME"
< column "typname" "NAME"
< column "format_type" "TEXT"
< column "case" "TEXT"
< column "coalesce" "TEXT"
< column "typnotnull" "BOOL"
< column "coalesce" "TEXT"
< row
: int64 4294967426
: string
| public
: string
| busy
: string
| public.timemultirange
: null
: string
|
: bool false
: string
|
< row
: int64 4294967427
: string
| s.x
: string
| _e
: string
| "s.x".z
: null
: string
|
: bool false
: string
|
< row
: int64 4294967428
: string
| s.x
: string
| d
: string
| "s.x".z
: null
: string
|
: bool false
: string
|
< row
: int64 4294967429
: string
| s.x
: string
| e
: string
| "s.x".a_row
: null
: string
|
: bool false
: string
|
> query
|
| 	SELECT
| 		et.oid,
| 		et.evtname AS trigger_name,
| 		et.evtevent AS event_type,
| 		et.evttags AS tags,
| 		n.nspname AS function_schema,
| 		p.proname AS function_name,
| 		et.evtenabled AS enabled,
| 		obj_description(et.oid, 'pg_event_trigger') AS comment
| 	FROM pg_event_trigger et
| 	JOIN pg_proc p ON et.evtfoid = p.oid
| 	JOIN pg_namespace n ON p.pronamespace = n.oid
| 	ORDER BY et.evtname;
< result
< column "oid" "OID"
< column "trigger_name" "NAME"
< column "event_type" "NAME"
< column "tags" "_TEXT"
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "enabled" "CHAR"
< column "comment" "TEXT"
> query
|
| SELECT w.fdwname,
| 	COALESCE(CASE WHEN w.fdwhandler = 0 THEN '' ELSE w.fdwhandler::regproc::text END, ''),
| 	COALESCE(CASE WHEN w.fdwvalidator = 0 THEN '' ELSE w.fdwvalidator::regproc::text END, ''),
| 	COALESCE(array_to_json(w.fdwoptions)::text, '[]')
| FROM pg_catalog.pg_foreign_data_wrapper w
| WHERE NOT EXISTS (
| 	SELECT 1 FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_catalog.pg_foreign_data_wrapper'::regclass
| 		AND d.objid = w.oid AND d.deptype = 'e'
| )
| ORDER BY w.fdwname;
< result
< column "fdwname" "NAME"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< row
: string
| w
: string
|
: string
|
: string
| []
> query
|
| SELECT s.srvname, w.fdwname, COALESCE(array_to_json(s.srvoptions)::text, '[]'), s.srvtype, s.srvversion
| FROM pg_catalog.pg_foreign_server s
| 	JOIN pg_catalog.pg_foreign_data_wrapper w ON w.oid = s.srvfdw
| WHERE NOT EXISTS (
| 	SELECT 1 FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_catalog.pg_foreign_server'::regclass
| 		AND d.objid = s.oid AND d.deptype = 'e'
| )
| ORDER BY s.srvname;
< result
< column "srvname" "NAME"
< column "fdwname" "NAME"
< column "coalesce" "TEXT"
< column "srvtype" "TEXT"
< column "srvversion" "TEXT"
< row
: string
| s
: string
| w
: string
| []
: null
: null
> commit
< ok

== TestDumpRestoresTableAttributes/pg18 pg18#1
> exec
|
| CREATE FUNCTION public.time_diff(x time, y time) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT EXTRACT(EPOCH FROM (x - y))::float8';
| CREATE TYPE public.timerange AS RANGE (subtype = time, subtype_diff = public.time_diff);
| CREATE FUNCTION public.time_diff(x public.timerange, y public.timerange) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT 1::float8';
| CREATE DOMAIN public.busy AS public.timemultirange;
| CREATE FUNCTION public.a_free(x public.timemultirange) RETURNS public.busy LANGUAGE sql IMMUTABLE AS 'SELECT x::public.busy';
| CREATE TYPE public.floatrange AS RANGE (subtype = float8, subtype_diff = float8mi);
| CREATE TYPE public.pair AS (x int, y text);
| CREATE TABLE public.typed OF public.pair (x NOT NULL);
| CREATE UNIQUE INDEX typed_x ON public.typed (x);
| ALTER TABLE public.typed REPLICA IDENTITY USING INDEX typed_x;
| CREATE TABLE public.a_hours (id int, gone text COMPRESSION pglz, open public.timemultirange, shifts public.timerange[]);
| ALTER TABLE public.a_hours ALTER gone SET (n_distinct = 5);
| ALTER TABLE public.a_hours DROP gone;
| CREATE TABLE public.t (a numeric(20,-2) PRIMARY KEY, b numeric(10,2)[], c text, d varchar(5)[], e timestamptz(2)[], r public.timerange);
| CREATE INDEX t_c ON public.t (c);
| ALTER TABLE public.t ALTER c SET STORAGE EXTERNAL, ALTER c SET STATISTICS 500, ALTER c SET COMPRESSION pglz, ALTER a SET (n_distinct = -0.5), CLUSTER ON t_c;
| ALTER TABLE public.t REPLICA IDENTITY FULL;
| CREATE TABLE public.child (a numeric(20,-2), "B b" int,
| 	CONSTRAINT child_a FOREIGN KEY (a) REFERENCES public.t ON DELETE SET NULL (a));
| ALTER TABLE public.child ADD CONSTRAINT child_nv FOREIGN KEY (a) REFERENCES public.t NOT VALID;
| CREATE FUNCTION public.touched(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
| CREATE FUNCTION public.touch() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';
| CREATE TABLE public.part (k int NOT NULL, v int DEFAULT 1) PARTITION BY RANGE (k);
| CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch();
| CREATE TABLE public.part_1 PARTITION OF public.part (v DEFAULT 9) FOR VALUES FROM (1) TO (10) PARTITION BY LIST (v);
| CREATE TABLE public.part_1a PARTITION OF public.part_1 FOR VALUES IN (1);
| CREATE TABLE public.part_1b PARTITION OF public.part_1 FOR VALUES IN (2);
| CREATE TABLE public.part_2 PARTITION OF public.part DEFAULT;
| ALTER TABLE public.part_1b ALTER v DROP DEFAULT;
| ALTER TABLE public.part_2 REPLICA IDENTITY NOTHING;
| ALTER TABLE public.part_2 DISABLE TRIGGER part_touch;
| ALTER TABLE public.part_1 ENABLE ALWAYS TRIGGER part_touch;
| ALTER TABLE public.part_1b ENABLE TRIGGER part_touch;
| CREATE FUNCTION public.z_rows(x int) RETURNS SETOF int LANGUAGE sql AS 'SELECT x';
| CREATE VIEW public.a_calls AS SELECT z, public.z_rows(1) FROM public.z_rows(2) z;
| CREATE FUNCTION public.z_rows(x public.a_calls) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION public.z_first(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
| CREATE FUNCTION public.a_f(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
| CREATE VIEW public.b AS SELECT public.a_f(1) AS x;
| CREATE VIEW public.c AS SELECT x FROM public.b;
| CREATE FUNCTION public.a_f(x public.c) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION public.a_atomic(x int DEFAULT public.z_first(1)) RETURNS boolean LANGUAGE sql BEGIN ATOMIC SELECT NULL::public.timerange IS NULL AND public.z_first(2) = 2; END;
| CREATE FUNCTION public.a_return() RETURNS int LANGUAGE sql RETURN public.z_first(3);
| CREATE VIEW public.a_test AS SELECT x FROM json_to_record('{}') AS t(x public.timerange);
| CREATE TYPE public."A.r (x)" AS RANGE (subtype = time, subtype_diff = public.time_diff);
| CREATE FUNCTION public.a_dotted(x public."A.r (x)") RETURNS public."A.r (x)" LANGUAGE sql AS 'SELECT x';
| CREATE VIEW public.a_dotted_view AS SELECT NULL::public."A.r (x)"[] AS x, public."A.r (x)"('09:00', '17:00') AS y;
| CREATE SCHEMA "s.x";
| CREATE TABLE "s.x".z (id int);
| CREATE DOMAIN "s.x".d AS "s.x".z;
| CREATE FUNCTION "s.x".a(x "s.x".d) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE DOMAIN "s.x"._e AS "s.x".z;
| CREATE FUNCTION "s.x".f(x "s.x"._e) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE TABLE "s.x".a_row (id int DEFAULT "s.x".f(NULL::"s.x"._e));
| CREATE DOMAIN "s.x".e AS "s.x".a_row;
| CREATE FUNCTION public.b_calls() RETURNS int LANGUAGE sql RETURN abs(1);
| CREATE FUNCTION public.abs(x text) RETURNS int LANGUAGE sql RETURN public.b_calls();
| CREATE FUNCTION public.c_f(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
| CREATE FUNCTION public.c_f(x numeric) RETURNS int LANGUAGE sql RETURN public.c_f(x::int);
| CREATE FUNCTION public.c_f(x text) RETURNS int LANGUAGE sql RETURN public.c_f(x::numeric);
| CREATE VIEW public.a_typeid AS SELECT 'public.timerange'::regtype AS x;
| CREATE FUNCTION public.z_fixed(x int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT x';
| CREATE TABLE public.a_uses (x int, CHECK (public.z_fixed(x) > 0), EXCLUDE USING btree (public.z_fixed(x) WITH =));
| CREATE INDEX a_uses_x ON public.a_uses (public.z_fixed(x));
| CREATE TABLE public.a_parts (id int, x time) PARTITION BY RANGE (id);
| CREATE TABLE public.a_parts_1 PARTITION OF public.a_parts (CHECK (x <@ public.timerange('09:00', '17:00')), CHECK (public.z_fixed(id) > 0)) DEFAULT;
| CREATE FOREIGN DATA WRAPPER w;
| CREATE SERVER s FOREIGN DATA WRAPPER w;
| CREATE FOREIGN TABLE public.a_far (x time DEFAULT lower(public.timerange('09:00', '17:00'))) SERVER s;
| CREATE VIEW public.a_view AS SELECT NULL::public.timerange AS r, public.timerange('09:00', '17:00') AS s, public.touched(1) AS t;
| CREATE MATERIALIZED VIEW public.a_kept AS SELECT public.timerange('09:00', '17:00') AS s, z FROM public.z_rows(public.touched(2)) z;
| CREATE TABLE public.a_checked (x time DEFAULT lower(public.timerange('09:00', '17:00')), CHECK (public.timerange('09:00', '17:00') @> x));
| CREATE VIEW public.v AS SELECT a, c FROM public.t;
| ALTER VIEW public.v ALTER c SET DEFAULT 'x';
|
< ok 0 -
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_table_attributes
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| template0
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| template1
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
> query
| SHOW server_version_num
< result
< column "server_version_num" "TEXT"
< row
: string
| 180007
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> exec
| SELECT pg_catalog.set_config('search_path', $1, true);
: string
|
< ok 1 -
> query
|
| SELECT
| 	objid
| FROM
| 	pg_depend
| WHERE
| 	deptype = 'e'
| ORDER BY objid
|
< result
< column "objid" "OID"
< row
: int64 13678
< row
: int64 13679
< row
: int64 13680
< row
: int64 13681
> query
|
| SELECT oid, nspname, pg_catalog.pg_get_userbyid(nspowner) as schema_owner,
|        obj_description(oid, 'pg_namespace') as schema_comment
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND nspname NOT LIKE 'pg_temp%'
|   AND nspname NOT LIKE 'pg_toast%'
| ORDER BY nspname;
|
< result
< column "oid" "OID"
< column "nspname" "NAME"
< column "schema_owner" "NAME"
< column "schema_comment" "TEXT"
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967297
: string
| s.x
: string
| postgres
: null
> query
|
| SELECT
| 	nc.nspname AS table_schema,
| 	c.relname AS table_name,
| 	a.attname AS column_name,
| 	CASE
| 		WHEN t.typtype = 'd' THEN 'USER-DEFINED'
| 		WHEN t.typelem <> 0 AND t.typlen = -1 THEN 'ARRAY'
| 		WHEN nt.nspname = 'pg_catalog' THEN pg_catalog.format_type(a.atttypid, NULL)
| 		ELSE 'USER-DEFINED'
| 	END AS data_type,
| 	information_schema._pg_char_max_length(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS character_maximum_length,
| 	information_schema._pg_numeric_precision(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_precision,
| 	-- The view reads the scale's 11 bits as unsigned; a negative one (15) has the top bit set.
| 	(information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) + 1024) % 2048 - 1024 AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
| 	CASE WHEN a.atttypmod >= 0 THEN pg_catalog.format_type(a.atttypid, a.atttypmod) END AS modified_type,
| 	a.attnum AS ordinal_position,
| 	CASE WHEN a.attgenerated = '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END AS column_default,
| 	a.attgenerated AS generation_kind,
| 	CASE WHEN a.attgenerated <> '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END AS generation_expression,
| 	CASE WHEN a.attnotnull THEN 'NO' ELSE 'YES' END AS is_nullable,
| 	co.collname AS collation_name,
| 	NULLIF(nco.nspname, 'pg_catalog') AS collation_schema,
| 	quote_ident(nt.nspname) AS udt_schema,
| 	quote_ident(t.typname) AS udt_name,
| 	CASE a.attidentity WHEN 'a' THEN 'ALWAYS' WHEN 'd' THEN 'BY DEFAULT' END AS identity_generation,
| 	pg_catalog.col_description(c.oid, a.attnum) AS column_comment,
| 	COALESCE(array_to_json(a.attfdwoptions)::text, '[]') AS column_options,
| 	NOT a.attislocal AND c.relkind = 'r' AND NOT c.relispartition AS inherited
| FROM pg_catalog.pg_attribute a
| 	LEFT JOIN pg_catalog.pg_attrdef ad ON a.attrelid = ad.adrelid AND a.attnum = ad.adnum
| 	JOIN pg_catalog.pg_class c ON a.attrelid = c.oid
| 	JOIN pg_catalog.pg_namespace nc ON c.relnamespace = nc.oid
| 	JOIN pg_catalog.pg_type t ON a.atttypid = t.oid
| 	JOIN pg_catalog.pg_namespace nt ON t.typnamespace = nt.oid
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
| 		ON a.attcollation = co.oid
| 		AND CASE WHEN t.typtype = 'd' THEN a.attcollation <> t.typcollation
| 			ELSE nco.nspname <> 'pg_catalog' OR co.collname <> 'default' END
| WHERE a.attnum > 0
| 	AND NOT a.attisdropped
| 	AND c.relkind IN ('r', 'v', 'f', 'p', 'm')
| 	AND nc.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND nc.nspname NOT LIKE 'pg_temp%'
| 	AND nc.nspname NOT LIKE 'pg_toast%'
| ORDER BY nc.nspname, c.relname, a.attnum;
< result
< column "table_schema" "NAME"
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT4"
< column "numeric_precision" "INT4"
< column "numeric_scale" "INT4"
< column "datetime_type" "TEXT"
< column "modified_type" "TEXT"
< column "ordinal_position" "INT2"
< column "column_default" "TEXT"
< column "generation_kind" "CHAR"
< column "generation_expression" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "NAME"
< column "collation_schema" "NAME"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "identity_generation" "TEXT"
< column "column_comment" "TEXT"
< column "column_options" "TEXT"
< column "inherited" "BOOL"
< row
: string
| public
: string
| a_calls
: string
| z
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_calls
: string
| z_rows
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_checked
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 1
: string
| lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_dotted_view
: string
| x
: string
| ARRAY
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| "_A.r (x)"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_dotted_view
: string
| y
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| "A.r (x)"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_far
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 1
: string
| lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| open
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timemultirange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| shifts
: string
| ARRAY
: null
: null
: null
: null
: null
: int64 4
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| _timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_kept
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_kept
: string
| z
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_test
: string
| x
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_typeid
: string
| x
: string
| regtype
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| regtype
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_uses
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| t
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| c
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| child
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| child
: string
| B b
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 1
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 9
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1a
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1a
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 9
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1b
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1b
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_2
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_2
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 1
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| b
: string
| ARRAY
: null
: null
: null
: null
: string
| numeric(10,2)[]
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _numeric
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| c
: string
| text
: null
: null
: null
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| d
: string
| ARRAY
: null
: null
: null
: null
: string
| character varying(5)[]
: int64 4
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _varchar
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| e
: string
| ARRAY
: null
: null
: null
: null
: string
| timestamp(2) with time zone[]
: int64 5
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _timestamptz
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 6
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| typed
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| typed
: string
| y
: string
| text
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| v
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| v
: string
| c
: string
| text
: null
: null
: null
: null
: null
: int64 2
: string
| 'x'::text
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| s.x
: string
| a_row
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: string
| "s.x".f((NULL::"s.x".z)::"s.x"._e)
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| s.x
: string
| z
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
> query
|
| SELECT nsp.nspname, rel.relname, att.attname, con.conname, con.connoinherit, NOT con.convalidated,
|     NOT con.conislocal AND rel.relkind = 'r' AND NOT rel.relispartition,
|     rel.relispartition AND rel.relkind IN ('r', 'p'),
|     pg_catalog.obj_description(con.oid, 'pg_constraint')
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = rel.relnamespace
|         INNER JOIN pg_catalog.pg_attribute att ON att.attrelid = con.conrelid AND att.attnum = con.conkey[1]
|         WHERE con.contype = 'n' AND nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, att.attnum
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "attname" "NAME"
< column "conname" "NAME"
< column "connoinherit" "BOOL"
< column "?column?" "BOOL"
< column "?column?" "BOOL"
< column "?column?" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| public
: string
| part
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| public
: string
| part_1
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| public
: string
| part_1a
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| public
: string
| part_1b
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| public
: string
| part_2
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| public
: string
| t
: string
| a
: string
| t_a_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| public
: string
| typed
: string
| x
: string
| typed_x_not_null
: bool false
: bool false
: bool false
: bool false
: null
> query
|
| SELECT
|   sc.nspname,
|   cc.relname,
|   sp.nspname,
|   cp.relname
| FROM
|   pg_catalog.pg_inherits i
|   left JOIN pg_catalog.pg_class cp ON cp.oid = i.inhparent
|   left join pg_catalog.pg_class cc ON cc.oid = i.inhrelid
|   left join pg_catalog.pg_namespace sp on cp.relnamespace = sp.oid
|   left join pg_catalog.pg_namespace sc on cc.relnamespace = sc.oid
| WHERE (cp.relkind = 'i' or cp.relkind = 'I') and (cc.relkind = 'i' or cc.relkind = 'I')
| ORDER BY sc.nspname, cc.relname, sp.nspname, cp.relname
|
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "nspname" "NAME"
< column "relname" "NAME"
> query
|
| SELECT 
|     n.nspname as schema_name,
|     t.relname as table_name,
|     i.relname as index_name,
|     am.amname as index_method,
|     ix.indisunique as is_unique,
|     ix.indisprimary as is_primary,
|     pg_get_indexdef(i.oid) as index_definition,
|     -- Get array of key expressions
|     (SELECT array_agg(pg_get_indexdef(i.oid, k + 1, true) ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_expressions,
|     (SELECT array_agg(op.opcname ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      JOIN pg_opclass op ON ix.indclass[k] = op.oid
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_opclass_names,
|     (SELECT array_agg(op.opcdefault ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      JOIN pg_opclass op ON ix.indclass[k] = op.oid
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_opclass_defaults,
|     -- Check if it's a constraint (primary key, unique, or exclude constraint)
|     CASE
|         WHEN ix.indisprimary THEN true
|         WHEN EXISTS (
|             SELECT 1 FROM pg_constraint c
|             -- conrelid has an index and conindid has none.
|             WHERE c.conrelid = ix.indrelid AND c.conindid = i.oid AND c.contype IN ('u', 'p', 'x')
|         ) THEN true
|         ELSE false
|     END as is_constraint,
|     -- A primary key's or unique constraint's comment is the constraint's.
|     COALESCE(
|         (SELECT obj_description(c.oid, 'pg_constraint') FROM pg_constraint c
|          WHERE c.conindid = i.oid AND c.conrelid = t.oid AND c.contype IN ('u', 'p')),
|         obj_description(i.oid)) as comment,
|     -- Extract indoption array for sort order information (ASC/DESC, NULLS FIRST/LAST)
|     ix.indoption as index_options,
|     -- A primary key's or unique constraint's DEFERRABLE and INITIALLY DEFERRED.
|     COALESCE(kc.condeferrable, false),
|     COALESCE(kc.condeferred, false),
|     COALESCE(kc.conperiod, false)
| FROM pg_class i
| JOIN pg_index ix ON i.oid = ix.indexrelid
| JOIN pg_class t ON ix.indrelid = t.oid
| JOIN pg_namespace n ON t.relnamespace = n.oid
| JOIN pg_am am ON i.relam = am.oid
| LEFT JOIN pg_constraint kc ON kc.conindid = i.oid AND kc.conrelid = t.oid AND kc.contype IN ('u', 'p')
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.relname, i.relname;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "index_name" "NAME"
< column "index_method" "NAME"
< column "is_unique" "BOOL"
< column "is_primary" "BOOL"
< column "index_definition" "TEXT"
< column "key_expressions" "_TEXT"
< column "key_opclass_names" "_NAME"
< column "key_opclass_defaults" "_BOOL"
< column "is_constraint" "BOOL"
< column "comment" "TEXT"
< column "index_options" "-"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< row
: string
| public
: string
| a_uses
: string
| a_uses_x
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX a_uses_x ON public.a_uses USING btree (public.z_fixed(x))
: string
| {public.z_fixed(x)}
: string
| {int4_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
: bool false
< row
: string
| public
: string
| a_uses
: string
| a_uses_z_fixed_excl
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX a_uses_z_fixed_excl ON public.a_uses USING btree (public.z_fixed(x))
: string
| {public.z_fixed(x)}
: string
| {int4_ops}
: string
| {t}
: bool true
: null
: string
| 0
: bool false
: bool false
: bool false
< row
: string
| public
: string
| t
: string
| t_c
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX t_c ON public.t USING btree (c)
: string
| {c}
: string
| {text_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
: bool false
< row
: string
| public
: string
| t
: string
| t_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)
: string
| {a}
: string
| {numeric_ops}
: string
| {t}
: bool true
: null
: string
| 0
: bool false
: bool false
: bool false
< row
: string
| public
: string
| typed
: string
| typed_x
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX typed_x ON public.typed USING btree (x)
: string
| {x}
: string
| {int4_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
| 		pt.tgenabled as enabled,
| 		obj_description(pt.oid) as trigger_comment
| 	FROM pg_trigger as pt
| 		LEFT JOIN pg_class as pc ON pc.oid = pt.tgrelid
| 		LEFT JOIN pg_namespace as pn ON pn.oid = pc.relnamespace
| 	WHERE pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information') AND pt.tgisinternal = false AND pt.tgparentid = 0
| 	ORDER BY pn.nspname, pc.relname, pt.tgname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "trigger_name" "NAME"
< column "trigger_def" "TEXT"
< column "enabled" "CHAR"
< column "trigger_comment" "TEXT"
< row
: int64 4294967298
: string
| public
: string
| part
: string
| part_touch
: string
| CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch()
: string
| O
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
|     pg_catalog.obj_description(con.oid, 'pg_constraint'),
|     NOT con.conislocal AND rel.relkind = 'r' AND NOT rel.relispartition, NOT con.conenforced
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
|         WHERE contype = 'c' and nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, con.conname
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "obj_description" "TEXT"
< column "?column?" "BOOL"
< column "?column?" "BOOL"
< row
: string
| public
: string
| a_checked
: string
| a_checked_x_check
: string
| CHECK (public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) @> x)
: null
: bool false
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| a_parts_1_id_check
: string
| CHECK (public.z_fixed(id) > 0)
: null
: bool false
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| a_parts_1_x_check
: string
| CHECK (x <@ public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: null
: bool false
: bool false
< row
: string
| public
: string
| a_uses
: string
| a_uses_x_check
: string
| CHECK (public.z_fixed(x) > 0)
: null
: bool false
: bool false
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
| 	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
|         WHERE contype = 'x' and nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, con.conname
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "coalesce" "TEXT"
< row
: string
| public
: string
| a_uses
: string
| a_uses_z_fixed_excl
: string
| EXCLUDE USING btree (public.z_fixed(x) WITH =)
: string
|
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT a.attname FROM pg_catalog.unnest(c.conkey) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_columns,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT a.attname FROM pg_catalog.unnest(c.confkey) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.confrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_ref_columns,
| 	pg_catalog.obj_description(c.oid, 'pg_constraint') AS fk_comment,
| 	c.condeferrable,
| 	c.condeferred,
| 	NOT c.convalidated,
| 	COALESCE((SELECT ' (' || pg_catalog.string_agg(pg_catalog.quote_ident(a.attname), ', ' ORDER BY k.ord) || ')'
| 		FROM pg_catalog.unnest(c.confdelsetcols) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum), '') AS delete_columns,
| 	NOT c.conenforced,
| 	c.conperiod
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| 	AND c.contype = 'f'
| 	AND c.conparentid = 0
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_columns" "TEXT"
< column "fk_ref_columns" "TEXT"
< column "fk_comment" "TEXT"
< column "condeferrable" "BOOL"
< column "condeferred" "BOOL"
< column "?column?" "BOOL"
< column "delete_columns" "TEXT"
< column "?column?" "BOOL"
< column "conperiod" "BOOL"
< row
: string
| public
: string
| child
: string
| child_a
: string
| public
: string
| t
: string
| n
: string
| a
: string
| s
: string
| ["a"]
: string
| ["a"]
: null
: bool false
: bool false
: bool false
: string
|  (a)
: bool false
: bool false
< row
: string
| public
: string
| child
: string
| child_nv
: string
| public
: string
| t
: string
| a
: string
| a
: string
| s
: string
| ["a"]
: string
| ["a"]
: null
: bool false
: bool false
: bool true
: string
|
: bool false
: bool false
> query
| SELECT
| 		n.nspname AS foreign_table_schema,
| 		c.relname AS foreign_table_name,
| 		current_database() AS foreign_server_catalog,
| 		s.srvname AS foreign_server_name
| 	FROM pg_catalog.pg_foreign_table t
| 		JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
| 		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_catalog.pg_foreign_server s ON s.oid = t.ftserver
| 	WHERE c.relkind = 'f'
| 	ORDER BY n.nspname, c.relname;
< result
< column "foreign_table_schema" "NAME"
< column "foreign_table_name" "NAME"
< column "foreign_server_catalog" "NAME"
< column "foreign_server_name" "NAME"
< row
: string
| public
: string
| a_far
: string
| omni_table_attributes
: string
| s
> query
|
| SELECT n.nspname, c.relname, COALESCE(array_to_json(t.ftoptions)::text, '[]'), c.oid,
| 	COALESCE(pg_catalog.obj_description(c.oid, 'pg_class'), '')
| FROM pg_catalog.pg_foreign_table t
| 	JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'f'
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "coalesce" "TEXT"
< column "oid" "OID"
< column "coalesce" "TEXT"
< row
: string
| public
: string
| a_far
: string
| []
: int64 4294967299
: string
|
> query
|
| SELECT n.nspname, c.relname, pol.polname, NOT pol.polpermissive,
| 	CASE pol.polcmd WHEN 'r' THEN 'SELECT' WHEN 'a' THEN 'INSERT' WHEN 'w' THEN 'UPDATE' WHEN 'd' THEN 'DELETE' ELSE 'ALL' END,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT CASE WHEN r.oid = 0 THEN 'public' ELSE pg_catalog.pg_get_userbyid(r.oid)::text END
| 		FROM pg_catalog.unnest(pol.polroles) WITH ORDINALITY AS r(oid, ord) ORDER BY r.ord))::text,
| 	COALESCE(pg_catalog.pg_get_expr(pol.polqual, pol.polrelid), ''),
| 	COALESCE(pg_catalog.pg_get_expr(pol.polwithcheck, pol.polrelid), ''),
| 	COALESCE(pg_catalog.obj_description(pol.oid, 'pg_policy'), '')
| FROM pg_catalog.pg_policy pol
| 	JOIN pg_catalog.pg_class c ON c.oid = pol.polrelid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, c.relname, pol.polname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "polname" "NAME"
< column "?column?" "BOOL"
< column "case" "TEXT"
< column "array_to_json" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
> query
|
| SELECT cn.nspname, c.relname, pn.nspname, p.relname
| FROM pg_catalog.pg_inherits i
| 	JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid
| 	JOIN pg_catalog.pg_namespace cn ON cn.oid = c.relnamespace
| 	JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| 	JOIN pg_catalog.pg_namespace pn ON pn.oid = p.relnamespace
| WHERE c.relkind = 'r' AND NOT c.relispartition
| 	AND cn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND cn.nspname NOT LIKE 'pg_temp%'
| 	AND cn.nspname NOT LIKE 'pg_toast%'
| ORDER BY cn.nspname, c.relname, i.inhseqno;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "nspname" "NAME"
< column "relname" "NAME"
> query
|
| 	SELECT pc.oid, tbl.schemaname, tbl.tablename,
| 		pg_table_size(pc.oid),
| 		pg_indexes_size(pc.oid),
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid) AS comment,
| 		tbl.tableowner,
| 		pc.relpersistence = 'u',
| 		pc.relrowsecurity,
| 		pc.relforcerowsecurity,
| 		pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(pc.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = pc.reltoastrelid ORDER BY u.n)))::text
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND tbl.schemaname NOT LIKE 'pg_temp%'
| 	  AND tbl.schemaname NOT LIKE 'pg_toast%' AND pc.relispartition IS FALSE
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "pg_table_size" "INT8"
< column "pg_indexes_size" "INT8"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "tableowner" "NAME"
< column "?column?" "BOOL"
< column "relrowsecurity" "BOOL"
< column "relforcerowsecurity" "BOOL"
< column "array_to_json" "TEXT"
< row
: int64 4294967300
: string
| public
: string
| a_checked
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967301
: string
| public
: string
| a_hours
: int64 8192
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967302
: string
| public
: string
| a_parts
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967303
: string
| public
: string
| a_uses
: int64 0
: int64 16384
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967304
: string
| public
: string
| child
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967305
: string
| public
: string
| part
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967306
: string
| public
: string
| t
: int64 8192
: int64 16384
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967307
: string
| public
: string
| typed
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967308
: string
| s.x
: string
| a_row
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967309
: string
| s.x
: string
| z
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound,
| 	pg_get_partkeydef(i2.inhparent) AS part_key_def,
| 	pg_catalog.obj_description(c.oid, 'pg_class') AS partition_comment,
| 	pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(c.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = c.reltoastrelid ORDER BY u.n)))::text
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
< column "part_key_def" "TEXT"
< column "partition_comment" "TEXT"
< column "array_to_json" "TEXT"
< row
: string
| public
: string
| part_1
: string
| public
: string
| part
: string
| r
: string
| FOR VALUES FROM (1) TO (10)
: string
| RANGE (k)
: null
: string
| []
< row
: string
| public
: string
| part_1a
: string
| public
: string
| part_1
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (v)
: null
: string
| []
< row
: string
| public
: string
| part_1b
: string
| public
: string
| part_1
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (v)
: null
: string
| []
< row
: string
| public
: string
| part_2
: string
| public
: string
| part
: string
| r
: string
| DEFAULT
: string
| RANGE (k)
: null
: string
| []
< row
: string
| public
: string
| a_parts_1
: string
| public
: string
| a_parts
: string
| r
: string
| DEFAULT
: string
| RANGE (id)
: null
: string
| []
> query
|
| SELECT n.nspname, c.relname, x.alter
| FROM (SELECT c.oid, 0, 0, 'OF ' || c.reloftype::pg_catalog.regtype::text FROM pg_catalog.pg_class c WHERE c.reloftype <> 0
| UNION ALL
| SELECT a.attrelid, 2, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STORAGE '
| 			|| CASE a.attstorage WHEN 'p' THEN 'PLAIN' WHEN 'e' THEN 'EXTERNAL' WHEN 'm' THEN 'MAIN' ELSE 'EXTENDED' END
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid = a.atttypid
| 		WHERE a.attnum > 0 AND a.attstorage <> t.typstorage
| UNION ALL
| SELECT a.attrelid, 3, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STATISTICS ' || a.attstattarget
| 		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attstattarget >= 0
| UNION ALL
| SELECT a.attrelid, 4, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET (' || o || ')'
| 		FROM pg_catalog.pg_attribute a, pg_catalog.unnest(a.attoptions) o WHERE a.attnum > 0 AND NOT a.attisdropped AND o LIKE 'n_distinct%'
| UNION ALL
| SELECT i.indrelid, 6, 0, 'CLUSTER ON ' || pg_catalog.quote_ident(ic.relname)
| 		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisclustered
| UNION ALL
| SELECT c.oid, 7, 0, 'REPLICA IDENTITY ' || CASE c.relreplident WHEN 'f' THEN 'FULL' ELSE 'NOTHING' END
| 		FROM pg_catalog.pg_class c WHERE c.relreplident IN ('f', 'n')
| UNION ALL
| SELECT i.indrelid, 7, 0, 'REPLICA IDENTITY USING INDEX ' || pg_catalog.quote_ident(ic.relname)
| 		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisreplident
| UNION ALL
| SELECT a.attrelid, 1, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname)
| 			|| COALESCE(' SET DEFAULT ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), ' DROP DEFAULT')
| 		FROM pg_catalog.pg_class c
| 			JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped AND a.attidentity = '' AND a.attgenerated = ''
| 			JOIN pg_catalog.pg_attribute ra ON ra.attrelid = pg_catalog.pg_partition_root(c.oid) AND ra.attname = a.attname AND (a.atthasdef OR ra.atthasdef)
| 			LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 			LEFT JOIN pg_catalog.pg_attrdef rd ON rd.adrelid = ra.attrelid AND rd.adnum = ra.attnum
| 		WHERE c.relispartition AND pg_catalog.pg_get_expr(d.adbin, d.adrelid) IS DISTINCT FROM pg_catalog.pg_get_expr(rd.adbin, rd.adrelid)
| UNION ALL
| SELECT t.tgrelid, 8, 0, CASE t.tgenabled WHEN 'D' THEN 'DISABLE' WHEN 'R' THEN 'ENABLE REPLICA' WHEN 'A' THEN 'ENABLE ALWAYS' ELSE 'ENABLE' END
| 			|| ' TRIGGER ' || pg_catalog.quote_ident(t.tgname)
| 		FROM pg_catalog.pg_trigger t
| 			JOIN pg_catalog.pg_trigger o ON o.tgname = t.tgname AND o.tgparentid = 0
| 				AND o.tgrelid IN (SELECT pg_catalog.pg_partition_ancestors(t.tgrelid))
| 		WHERE t.tgparentid <> 0 AND NOT t.tgisinternal AND t.tgenabled <> o.tgenabled
| UNION ALL
| SELECT a.attrelid, 5, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET COMPRESSION '
| 			|| CASE a.attcompression WHEN 'p' THEN 'pglz' ELSE 'lz4' END
| 		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attcompression <> '') AS x(relid, kind, attnum, alter)
| 	JOIN pg_catalog.pg_class c ON c.oid = x.relid AND c.relkind IN ('r', 'p')
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, c.relname, x.kind, x.attnum, x.alter;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "alter" "TEXT"
< row
: string
| public
: string
| part_1
: string
| ALTER COLUMN v SET DEFAULT 9
< row
: string
| public
: string
| part_1
: string
| ENABLE ALWAYS TRIGGER part_touch
< row
: string
| public
: string
| part_1a
: string
| ALTER COLUMN v SET DEFAULT 9
< row
: string
| public
: string
| part_1a
: string
| ENABLE ALWAYS TRIGGER part_touch
< row
: string
| public
: string
| part_1b
: string
| ALTER COLUMN v DROP DEFAULT
< row
: string
| public
: string
| part_2
: string
| REPLICA IDENTITY NOTHING
< row
: string
| public
: string
| part_2
: string
| DISABLE TRIGGER part_touch
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET STORAGE EXTERNAL
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET STATISTICS 500
< row
: string
| public
: string
| t
: string
| ALTER COLUMN a SET (n_distinct=-0.5)
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET COMPRESSION pglz
< row
: string
| public
: string
| t
: string
| CLUSTER ON t_c
< row
: string
| public
: string
| t
: string
| REPLICA IDENTITY FULL
< row
: string
| public
: string
| typed
: string
| OF public.pair
< row
: string
| public
: string
| typed
: string
| REPLICA IDENTITY USING INDEX typed_x
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option'),
| 	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_invoker'), false),
| 	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_barrier'), false)
| FROM pg_catalog.pg_views v
| 	LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = v.viewname AND pc.relnamespace = n.oid AND pc.relkind = 'v'
| WHERE v.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND v.schemaname NOT LIKE 'pg_temp%'
|   AND v.schemaname NOT LIKE 'pg_toast%'
| ORDER BY v.schemaname, v.viewname;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< column "upper" "TEXT"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< row
: int64 4294967310
: string
| public
: string
| a_calls
: string
|  SELECT z,
|     public.z_rows(1) AS z_rows
|    FROM public.z_rows(2) z(z);
: null
: null
: bool false
: bool false
< row
: int64 4294967311
: string
| public
: string
| a_dotted_view
: string
|  SELECT NULL::public."A.r (x)"[] AS x,
|     public."A.r (x)"('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS y;
: null
: null
: bool false
: bool false
< row
: int64 4294967312
: string
| public
: string
| a_test
: string
|  SELECT x
|    FROM json_to_record('{}'::json) t(x public.timerange);
: null
: null
: bool false
: bool false
< row
: int64 4294967313
: string
| public
: string
| a_typeid
: string
|  SELECT 'public.timerange'::regtype AS x;
: null
: null
: bool false
: bool false
< row
: int64 4294967314
: string
| public
: string
| a_view
: string
|  SELECT NULL::public.timerange AS r,
|     public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     public.touched(1) AS t;
: null
: null
: bool false
: bool false
< row
: int64 4294967315
: string
| public
: string
| b
: string
|  SELECT public.a_f(1) AS x;
: null
: null
: bool false
: bool false
< row
: int64 4294967316
: string
| public
: string
| c
: string
|  SELECT x
|    FROM public.b;
: null
: null
: bool false
: bool false
< row
: int64 4294967317
: string
| public
: string
| v
: string
|  SELECT a,
|     c
|    FROM public.t;
: null
: null
: bool false
: bool false
> query
|
| 		SELECT
| 			n.nspname,
| 			c.relname,
| 			r.rulename,
| 			r.ev_enabled,
| 			pg_get_ruledef(r.oid, true)
| 		FROM pg_rewrite r
| 		JOIN pg_class c ON c.oid = r.ev_class
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 			AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		ORDER BY n.nspname, c.relname, r.rulename;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "rulename" "NAME"
< column "ev_enabled" "CHAR"
< column "pg_get_ruledef" "TEXT"
> query
|
| SELECT pc.oid, m.schemaname, m.matviewname, m.definition, obj_description(pc.oid),
| 	pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(pc.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = pc.reltoastrelid ORDER BY u.n)))::text
| FROM pg_catalog.pg_matviews m
| 	LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = m.matviewname AND pc.relnamespace = n.oid AND pc.relkind = 'm'
| WHERE m.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND m.schemaname NOT LIKE 'pg_temp%'
|   AND m.schemaname NOT LIKE 'pg_toast%'
| ORDER BY m.schemaname, m.matviewname;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< column "array_to_json" "TEXT"
< row
: int64 4294967318
: string
| public
: string
| a_kept
: string
|  SELECT public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     z
|    FROM public.z_rows(public.touched(2)) z(z);
: null
: string
| []
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	COALESCE(pg_attribute.attname, '') as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	LEFT JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 		AND pg_attribute.attnum > 0
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE (pg_depend.refobjsubid = 0 OR pg_attribute.attnum IS NOT NULL)
| 	AND source_table.oid <> dependency_view.oid
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND dependency_ns.nspname NOT LIKE 'pg_temp%'
| 	AND dependency_ns.nspname NOT LIKE 'pg_toast%'
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| public
: string
| c
: string
| public
: string
| b
: string
| x
< row
: string
| public
: string
| v
: string
| public
: string
| t
: string
| a
< row
: string
| public
: string
| v
: string
| public
: string
| t
: string
| c
> query
|
| select
| 	p.oid as function_oid,
| 	pt.typrelid as table_oid
| from pg_proc p
| 	left join pg_depend d on p.oid = d.objid
| 	left join pg_type pt on d.refobjid = pt.oid
| 	left join pg_namespace n on p.pronamespace = n.oid
| where n.nspname not in ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
|   AND p.prokind <> 'a'
|   AND pt.typrelid IS NOT NULL
| order by function_oid, table_oid
|
< result
< column "function_oid" "OID"
< column "table_oid" "OID"
< row
: int64 4294967319
: int64 0
< row
: int64 4294967319
: int64 0
< row
: int64 4294967320
: int64 0
< row
: int64 4294967320
: int64 0
< row
: int64 4294967321
: int64 0
< row
: int64 4294967321
: int64 0
< row
: int64 4294967322
: int64 0
< row
: int64 4294967322
: int64 0
< row
: int64 4294967322
: int64 0
< row
: int64 4294967323
: int64 0
< row
: int64 4294967323
: int64 0
< row
: int64 4294967323
: int64 0
< row
: int64 4294967324
: int64 0
< row
: int64 4294967325
: int64 0
< row
: int64 4294967325
: int64 0
< row
: int64 4294967326
: int64 0
< row
: int64 4294967326
: int64 0
< row
: int64 4294967327
: int64 0
< row
: int64 4294967327
: int64 0
< row
: int64 4294967328
: int64 0
< row
: int64 4294967328
: int64 0
< row
: int64 4294967329
: int64 0
< row
: int64 4294967329
: int64 0
< row
: int64 4294967329
: int64 0
< row
: int64 4294967330
: int64 0
< row
: int64 4294967330
: int64 0
< row
: int64 4294967330
: int64 0
< row
: int64 4294967331
: int64 4294967310
< row
: int64 4294967332
: int64 4294967316
< row
: int64 4294967333
: int64 0
< row
: int64 4294967334
: int64 0
< row
: int64 4294967334
: int64 0
< row
: int64 4294967335
: int64 0
< row
: int64 4294967335
: int64 0
< row
: int64 4294967336
: int64 0
< row
: int64 4294967336
: int64 0
< row
: int64 4294967337
: int64 0
< row
: int64 4294967337
: int64 0
< row
: int64 4294967337
: int64 0
< row
: int64 4294967338
: int64 0
< row
: int64 4294967338
: int64 0
< row
: int64 4294967338
: int64 0
< row
: int64 4294967339
: int64 0
< row
: int64 4294967340
: int64 0
< row
: int64 4294967341
: int64 0
> query
|
| select p.oid, n.nspname as function_schema,
| 	p.proname as function_name,
| 	pg_catalog.pg_get_function_identity_arguments(p.oid) as arguments,
| 	case when l.lanname = 'internal' then p.prosrc
| 			else pg_get_functiondef(p.oid)
| 			end as definition,
| 	pg_catalog.obj_description(p.oid) as comment
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype
| where n.nspname not in ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
|   AND p.prokind <> 'a'
|   AND p.oid NOT IN (
| 	SELECT d.objid
| 	FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_proc'::regclass
| 		AND d.refclassid = 'pg_type'::regclass
| 		AND d.deptype = 'i'
| 		AND d.refobjid IN (
| 			SELECT rngtypid FROM pg_catalog.pg_range
| 			UNION SELECT rngmultitypid FROM pg_catalog.pg_range WHERE rngmultitypid <> 0
| 		)
|   )
| order by function_schema, function_name, arguments;
< result
< column "oid" "OID"
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "arguments" "TEXT"
< column "definition" "TEXT"
< column "comment" "TEXT"
< row
: int64 4294967333
: string
| public
: string
| a_atomic
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.a_atomic(x integer DEFAULT public.z_first(1))
|  RETURNS boolean
|  LANGUAGE sql
| BEGIN ATOMIC
|  SELECT ((NULL::public.timerange IS NULL) AND (public.z_first(2) = 2));
| END
|
: null
< row
: int64 4294967339
: string
| public
: string
| a_dotted
: string
| x public."A.r (x)"
: string
| CREATE OR REPLACE FUNCTION public.a_dotted(x public."A.r (x)")
|  RETURNS public."A.r (x)"
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967342
: string
| public
: string
| a_f
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.a_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967332
: string
| public
: string
| a_f
: string
| x public.c
: string
| CREATE OR REPLACE FUNCTION public.a_f(x public.c)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967325
: string
| public
: string
| a_free
: string
| x public.timemultirange
: string
| CREATE OR REPLACE FUNCTION public.a_free(x public.timemultirange)
|  RETURNS public.busy
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x::public.busy$function$
|
: null
< row
: int64 4294967343
: string
| public
: string
| a_return
: string
|
: string
| CREATE OR REPLACE FUNCTION public.a_return()
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.z_first(3)
|
: null
< row
: int64 4294967344
: string
| public
: string
| abs
: string
| x text
: string
| CREATE OR REPLACE FUNCTION public.abs(x text)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.b_calls()
|
: null
< row
: int64 4294967345
: string
| public
: string
| b_calls
: string
|
: string
| CREATE OR REPLACE FUNCTION public.b_calls()
|  RETURNS integer
|  LANGUAGE sql
| RETURN abs(1)
|
: null
< row
: int64 4294967346
: string
| public
: string
| c_f
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.c_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967347
: string
| public
: string
| c_f
: string
| x numeric
: string
| CREATE OR REPLACE FUNCTION public.c_f(x numeric)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::integer)
|
: null
< row
: int64 4294967348
: string
| public
: string
| c_f
: string
| x text
: string
| CREATE OR REPLACE FUNCTION public.c_f(x text)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::numeric)
|
: null
< row
: int64 4294967324
: string
| public
: string
| time_diff
: string
| x public.timerange, y public.timerange
: string
| CREATE OR REPLACE FUNCTION public.time_diff(x public.timerange, y public.timerange)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT 1::float8$function$
|
: null
< row
: int64 4294967349
: string
| public
: string
| time_diff
: string
| x time without time zone, y time without time zone
: string
| CREATE OR REPLACE FUNCTION public.time_diff(x time without time zone, y time without time zone)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT EXTRACT(EPOCH FROM (x - y))::float8$function$
|
: null
< row
: int64 4294967350
: string
| public
: string
| touch
: string
|
: string
| CREATE OR REPLACE FUNCTION public.touch()
|  RETURNS trigger
|  LANGUAGE plpgsql
| AS $function$BEGIN RETURN NEW; END$function$
|
: null
< row
: int64 4294967351
: string
| public
: string
| touched
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.touched(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967352
: string
| public
: string
| z_first
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_first(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967353
: string
| public
: string
| z_fixed
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_fixed(x integer)
|  RETURNS integer
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967354
: string
| public
: string
| z_rows
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_rows(x integer)
|  RETURNS SETOF integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967331
: string
| public
: string
| z_rows
: string
| x public.a_calls
: string
| CREATE OR REPLACE FUNCTION public.z_rows(x public.a_calls)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967340
: string
| s.x
: string
| a
: string
| x "s.x".d
: string
| CREATE OR REPLACE FUNCTION "s.x".a(x "s.x".d)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967341
: string
| s.x
: string
| f
: string
| x "s.x"._e
: string
| CREATE OR REPLACE FUNCTION "s.x".f(x "s.x"._e)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
> query
|
| 	SELECT
| 		c.oid,
| 		refobjid AS owning_tab,
| 		refobjsubid AS owning_col
| 	FROM pg_class c
|   		LEFT JOIN pg_depend d ON
|   			(c.relkind =  'S' AND
|                 d.classid = 'pg_class'::regclass AND d.objid = c.oid AND
|                 d.objsubid = 0 AND
|                 d.refclassid = 'pg_class'::regclass AND d.deptype IN ('a', 'i'))
| 	WHERE refobjid is NOT NULL and refobjsubid is NOT NULL
| 	ORDER BY c.oid;
< result
< column "oid" "OID"
< column "owning_tab" "OID"
< column "owning_col" "INT4"
> query
|
| 	SELECT
| 		pc.oid,
| 		s.schemaname,
| 		s.sequencename,
| 		s.data_type,
| 		s.start_value,
| 		s.min_value,
| 		s.max_value,
| 		s.increment_by,
| 		s.cycle,
| 		s.cache_size,
| 		s.last_value,
| 		pg_catalog.obj_description(pc.oid) as sequence_comment,
| 		pc.relpersistence = 'u'
| 	FROM pg_sequences s
| 		LEFT JOIN pg_namespace n ON n.nspname = s.schemaname
| 		LEFT JOIN pg_class pc ON pc.relname = s.sequencename AND pc.relnamespace = n.oid AND pc.relkind = 'S'
| 	WHERE s.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND s.schemaname NOT LIKE 'pg_temp%%'
| 	  AND s.schemaname NOT LIKE 'pg_toast%%'
| 	ORDER BY s.schemaname, s.sequencename;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "increment_by" "INT8"
< column "cycle" "BOOL"
< column "cache_size" "INT8"
< column "last_value" "INT8"
< column "sequence_comment" "TEXT"
< column "?column?" "BOOL"
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pt.typname as enum_name,
| 		pe.enumlabel as enum_value,
| 		pg_catalog.obj_description(pt.oid) as enum_comment
| 	FROM pg_type as pt
| 		JOIN pg_namespace as pn ON pt.typnamespace = pn.oid
| 		LEFT JOIN pg_enum as pe ON pe.enumtypid = pt.oid
| 	WHERE pt.typtype = 'e'
| 	  AND pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND pn.nspname NOT LIKE 'pg_temp%'
| 	  AND pn.nspname NOT LIKE 'pg_toast%'
| 	ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "enum_name" "NAME"
< column "enum_value" "NAME"
< column "enum_comment" "TEXT"
> query
|
| 	SELECT
| 		pt.oid,
| 		pc.oid,
| 		pn.nspname AS schema_name,
| 		pt.typname AS type_name,
| 		pg_catalog.obj_description(pt.oid) AS type_comment,
| 		a.attname AS attribute_name,
| 		CASE
| 			WHEN en.nspname IS NOT NULL
| 				AND en.nspname NOT IN ('pg_catalog', 'information_schema')
| 				AND position(quote_ident(en.nspname) || '.' IN pg_catalog.format_type(a.atttypid, a.atttypmod)) <> 1
| 			THEN quote_ident(en.nspname) || '.' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			ELSE pg_catalog.format_type(a.atttypid, a.atttypmod)
| 		END AS attribute_type,
| 		CASE
| 			WHEN co.collname IS NULL THEN NULL
| 			WHEN nco.nspname <> 'pg_catalog' THEN quote_ident(nco.nspname) || '.' || quote_ident(co.collname)
| 			ELSE quote_ident(co.collname)
| 		END AS attribute_collation,
| 		pg_catalog.col_description(pc.oid, a.attnum) AS attribute_comment
| 	FROM pg_type pt
| 		JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| 		JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| 		LEFT JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| 		LEFT JOIN pg_type at ON at.oid = a.atttypid
| 		LEFT JOIN pg_type et ON et.oid = CASE WHEN at.typlen = -1 AND at.typelem <> 0 THEN at.typelem ELSE at.oid END
| 		LEFT JOIN pg_namespace en ON en.oid = et.typnamespace
| 		LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
| 			ON a.attcollation = co.oid AND (nco.nspname <> 'pg_catalog' OR co.collname <> 'default')
| 	WHERE pn.nspname NOT LIKE 'pg_temp%'
| 	  AND pn.nspname NOT LIKE 'pg_toast%'
| 	ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "oid" "OID"
< column "oid" "OID"
< column "schema_name" "NAME"
< column "type_name" "NAME"
< column "type_comment" "TEXT"
< column "attribute_name" "NAME"
< column "attribute_type" "TEXT"
< column "attribute_collation" "TEXT"
< column "attribute_comment" "TEXT"
< row
: int64 4294967355
: int64 4294967356
: string
| public
: string
| pair
: null
: string
| x
: string
| integer
: null
: null
< row
: int64 4294967355
: int64 4294967356
: string
| public
: string
| pair
: null
: string
| y
: string
| text
: null
: null
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	c.colllocale AS locale,
| 	c.collisdeterministic AS deterministic,
| 	c.collicurules AS rules,
| 	pg_catalog.obj_description(c.oid, 'pg_collation') AS comment
| FROM pg_catalog.pg_collation c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.collnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| 	AND (c.collencoding = -1
| 		OR c.collencoding = (SELECT d.encoding FROM pg_catalog.pg_database d WHERE d.datname = pg_catalog.current_database()))
| ORDER BY n.nspname, c.collname;
< result
< column "oid" "OID"
< column "collation_schema" "NAME"
< column "collation_name" "NAME"
< column "provider" "CHAR"
< column "lc_collate" "TEXT"
< column "lc_ctype" "TEXT"
< column "locale" "TEXT"
< column "deterministic" "BOOL"
< column "rules" "TEXT"
< column "comment" "TEXT"
> query
|
| SELECT
| 	r.rngtypid AS oid,
| 	n.nspname AS schema_name,
| 	t.typname AS type_name,
| 	pg_catalog.format_type(r.rngsubtype, NULL) AS subtype,
| 	CASE WHEN o.opcdefault THEN NULL ELSE quote_ident(opc_n.nspname) || '.' || quote_ident(o.opcname) END AS subtype_opclass,
| 	CASE WHEN r.rngcollation <> 0 AND r.rngcollation <> st.typcollation
| 		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END AS collation,
| 	NULLIF(r.rngcanonical, 0)::regproc::text AS canonical,
| 	NULLIF(r.rngsubdiff, 0)::regproc::text AS subtype_diff,
| 	CASE WHEN r.rngmultitypid <> 0 THEN pg_catalog.format_type(r.rngmultitypid, NULL) END AS multirange_name,
| 	pg_catalog.obj_description(r.rngtypid, 'pg_type') AS comment
| FROM pg_catalog.pg_range r
| 	JOIN pg_catalog.pg_type t ON t.oid = r.rngtypid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| 	JOIN pg_catalog.pg_type st ON st.oid = r.rngsubtype
| 	LEFT JOIN pg_catalog.pg_opclass o ON o.oid = r.rngsubopc
| 	LEFT JOIN pg_catalog.pg_namespace opc_n ON opc_n.oid = o.opcnamespace
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
| 		ON co.oid = r.rngcollation
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "type_name" "NAME"
< column "subtype" "TEXT"
< column "subtype_opclass" "TEXT"
< column "collation" "TEXT"
< column "canonical" "TEXT"
< column "subtype_diff" "TEXT"
< column "multirange_name" "TEXT"
< column "comment" "TEXT"
< row
: int64 4294967357
: string
| public
: string
| A.r (x)
: string
| time without time zone
: null
: null
: null
: string
| public.time_diff
: string
| public."A.r (x)_multirange"
: null
< row
: int64 4294967358
: string
| public
: string
| floatrange
: string
| double precision
: null
: null
: null
: string
| float8mi
: string
| public.floatmultirange
: null
< row
: int64 4294967359
: string
| public
: string
| timerange
: string
| time without time zone
: null
: null
: null
: string
| public.time_diff
: string
| public.timemultirange
: null
> query
|
| SELECT n.nspname, t.typname, con.conname, pg_catalog.pg_get_constraintdef(con.oid, true),
| 	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
| FROM pg_catalog.pg_constraint con
| 	JOIN pg_catalog.pg_type t ON t.oid = con.contypid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| WHERE con.contype = 'c'
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname, con.conname;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "coalesce" "TEXT"
> query
|
| SELECT
| 	t.oid,
| 	n.nspname,
| 	t.typname,
| 	pg_catalog.format_type(t.typbasetype, t.typtypmod),
| 	CASE WHEN t.typcollation <> 0 AND t.typcollation <> bt.typcollation
| 		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END,
| 	COALESCE(pg_catalog.pg_get_expr(t.typdefaultbin, 0), ''),
| 	t.typnotnull,
| 	COALESCE(pg_catalog.obj_description(t.oid, 'pg_type'), '')
| FROM pg_catalog.pg_type t
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| 	JOIN pg_catalog.pg_type bt ON bt.oid = t.typbasetype
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
| 		ON co.oid = t.typcollation
| WHERE t.typtype = 'd'
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname;
< result
< column "oid" "OID"
< column "nspname" "NAME"
< column "typname" "NAME"
< column "format_type" "TEXT"
< column "case" "TEXT"
< column "coalesce" "TEXT"
< column "typnotnull" "BOOL"
< column "coalesce" "TEXT"
< row
: int64 4294967360
: string
| public
: string
| busy
: string
| public.timemultirange
: null
: string
|
: bool false
: string
|
< row
: int64 4294967361
: string
| s.x
: string
| _e
: string
| "s.x".z
: null
: string
|
: bool false
: string
|
< row
: int64 4294967362
: string
| s.x
: string
| d
: string
| "s.x".z
: null
: string
|
: bool false
: string
|
< row
: int64 4294967363
: string
| s.x
: string
| e
: string
| "s.x".a_row
: null
: string
|
: bool false
: string
|
> query
|
| 	SELECT
| 		et.oid,
| 		et.evtname AS trigger_name,
| 		et.evtevent AS event_type,
| 		et.evttags AS tags,
| 		n.nspname AS function_schema,
| 		p.proname AS function_name,
| 		et.evtenabled AS enabled,
| 		obj_description(et.oid, 'pg_event_trigger') AS comment
| 	FROM pg_event_trigger et
| 	JOIN pg_proc p ON et.evtfoid = p.oid
| 	JOIN pg_namespace n ON p.pronamespace = n.oid
| 	ORDER BY et.evtname;
< result
< column "oid" "OID"
< column "trigger_name" "NAME"
< column "event_type" "NAME"
< column "tags" "_TEXT"
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "enabled" "CHAR"
< column "comment" "TEXT"
> query
|
| SELECT w.fdwname,
| 	COALESCE(CASE WHEN w.fdwhandler = 0 THEN '' ELSE w.fdwhandler::regproc::text END, ''),
| 	COALESCE(CASE WHEN w.fdwvalidator = 0 THEN '' ELSE w.fdwvalidator::regproc::text END, ''),
| 	COALESCE(array_to_json(w.fdwoptions)::text, '[]')
| FROM pg_catalog.pg_foreign_data_wrapper w
| WHERE NOT EXISTS (
| 	SELECT 1 FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_catalog.pg_foreign_data_wrapper'::regclass
| 		AND d.objid = w.oid AND d.deptype = 'e'
| )
| ORDER BY w.fdwname;
< result
< column "fdwname" "NAME"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< row
: string
| w
: string
|
: string
|
: string
| []
> query
|
| SELECT s.srvname, w.fdwname, COALESCE(array_to_json(s.srvoptions)::text, '[]'), s.srvtype, s.srvversion
| FROM pg_catalog.pg_foreign_server s
| 	JOIN pg_catalog.pg_foreign_data_wrapper w ON w.oid = s.srvfdw
| WHERE NOT EXISTS (
| 	SELECT 1 FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_catalog.pg_foreign_server'::regclass
| 		AND d.objid = s.oid AND d.deptype = 'e'
| )
| ORDER BY s.srvname;
< result
< column "srvname" "NAME"
< column "fdwname" "NAME"
< column "coalesce" "TEXT"
< column "srvtype" "TEXT"
< column "srvversion" "TEXT"
< row
: string
| s
: string
| w
: string
| []
: null
: null
> commit
< ok

== TestDumpRestoresTableAttributes/pg18 pg18#2
> exec
|
| SET statement_timeout = 0;
| SET lock_timeout = 0;
| SET idle_in_transaction_session_timeout = 0;
| SET client_encoding = 'UTF8';
| SET standard_conforming_strings = on;
| SELECT pg_catalog.set_config('search_path', '', false);
| SET check_function_bodies = false;
| SET xmloption = content;
| SET client_min_messages = warning;
| SET row_security = off;
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE SCHEMA IF NOT EXISTS "s.x";
|
| ALTER SCHEMA "s.x" OWNER TO "postgres";
|
| CREATE TYPE "public"."pair" AS (
|     "x" integer,
|     "y" text
| );
|
| CREATE TYPE "public"."floatrange" AS RANGE (
|     subtype = double precision,
|     subtype_diff = float8mi,
|     multirange_type_name = public.floatmultirange
| );
|
| SET default_tablespace = '';
|
| CREATE FOREIGN DATA WRAPPER "w";
|
| CREATE OR REPLACE FUNCTION public.a_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.b_calls()
|  RETURNS integer
|  LANGUAGE sql
| RETURN abs(1)
| ;
|
| CREATE OR REPLACE FUNCTION public.c_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE TABLE "public"."child" (
|     "a" numeric(20,-2),
|     "B b" integer
| );
|
| ALTER TABLE "public"."child" OWNER TO "postgres";
|
| CREATE TABLE "public"."part" (
|     "k" integer NOT NULL,
|     "v" integer DEFAULT 1
| ) PARTITION BY RANGE (k);
|
| ALTER TABLE "public"."part" OWNER TO "postgres";
|
| CREATE TABLE "public"."part_1" (
|     "k" integer CONSTRAINT "part_k_not_null" NOT NULL,
|     "v" integer DEFAULT 1
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "public"."part_1a" (
|     "k" integer CONSTRAINT "part_k_not_null" NOT NULL,
|     "v" integer DEFAULT 1
| );
|
| CREATE TABLE "public"."part_1b" (
|     "k" integer CONSTRAINT "part_k_not_null" NOT NULL,
|     "v" integer DEFAULT 1
| );
|
| ALTER TABLE ONLY "public"."part_1" ATTACH PARTITION "public"."part_1a" FOR VALUES IN (1);
|
| ALTER TABLE ONLY "public"."part_1" ATTACH PARTITION "public"."part_1b" FOR VALUES IN (2);
|
| CREATE TABLE "public"."part_2" (
|     "k" integer CONSTRAINT "part_k_not_null" NOT NULL,
|     "v" integer DEFAULT 1
| );
|
| ALTER TABLE ONLY "public"."part" ATTACH PARTITION "public"."part_1" FOR VALUES FROM (1) TO (10);
|
| ALTER TABLE ONLY "public"."part" ATTACH PARTITION "public"."part_2" DEFAULT;
|
| CREATE OR REPLACE FUNCTION public.time_diff(x time without time zone, y time without time zone)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT EXTRACT(EPOCH FROM (x - y))::float8$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.touch()
|  RETURNS trigger
|  LANGUAGE plpgsql
| AS $function$BEGIN RETURN NEW; END$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.touched(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE TABLE "public"."typed" (
|     "x" integer NOT NULL,
|     "y" text
| );
|
| ALTER TABLE "public"."typed" OWNER TO "postgres";
|
| CREATE UNIQUE INDEX "typed_x" ON "public"."typed" (x);
|
| CREATE OR REPLACE FUNCTION public.z_first(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.z_fixed(x integer)
|  RETURNS integer
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.z_rows(x integer)
|  RETURNS SETOF integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE TABLE "s.x"."z" (
|     "id" integer
| );
|
| ALTER TABLE "s.x"."z" OWNER TO "postgres";
|
| CREATE SERVER "s" FOREIGN DATA WRAPPER "w";
|
| CREATE VIEW "public"."b" AS 
|  SELECT public.a_f(1) AS x;
|
| CREATE OR REPLACE FUNCTION public.c_f(x numeric)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::integer)
| ;
|
| CREATE TYPE "public"."A.r (x)" AS RANGE (
|     subtype = time without time zone,
|     subtype_diff = public.time_diff,
|     multirange_type_name = public."A.r (x)_multirange"
| );
|
| CREATE TYPE "public"."timerange" AS RANGE (
|     subtype = time without time zone,
|     subtype_diff = public.time_diff,
|     multirange_type_name = public.timemultirange
| );
|
| CREATE OR REPLACE FUNCTION public.a_return()
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.z_first(3)
| ;
|
| CREATE TABLE "public"."a_uses" (
|     "x" integer,
|     CONSTRAINT "a_uses_x_check" CHECK (public.z_fixed(x) > 0),
|     CONSTRAINT "a_uses_z_fixed_excl" EXCLUDE USING btree (public.z_fixed(x) WITH =)
| );
|
| ALTER TABLE "public"."a_uses" OWNER TO "postgres";
|
| CREATE INDEX "a_uses_x" ON "public"."a_uses" (public.z_fixed(x));
|
| CREATE VIEW "public"."a_calls" AS 
|  SELECT z,
|     public.z_rows(1) AS z_rows
|    FROM public.z_rows(2) z(z);
|
| CREATE DOMAIN "s.x"."_e" AS "s.x".z;
|
| CREATE DOMAIN "s.x"."d" AS "s.x".z;
|
| CREATE VIEW "public"."c" AS 
|  SELECT x
|    FROM public.b;
|
| CREATE OR REPLACE FUNCTION public.c_f(x text)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::numeric)
| ;
|
| CREATE OR REPLACE FUNCTION public.a_dotted(x public."A.r (x)")
|  RETURNS public."A.r (x)"
|  LANGUAGE sql
| AS $function$SELECT x$function$
| ;
|
| CREATE VIEW "public"."a_dotted_view" AS 
|  SELECT NULL::public."A.r (x)"[] AS x,
|     public."A.r (x)"('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS y;
|
| CREATE OR REPLACE FUNCTION public.a_atomic(x integer DEFAULT public.z_first(1))
|  RETURNS boolean
|  LANGUAGE sql
| BEGIN ATOMIC
|  SELECT ((NULL::public.timerange IS NULL) AND (public.z_first(2) = 2));
| END
| ;
|
| CREATE VIEW "public"."a_test" AS 
|  SELECT x
|    FROM json_to_record('{}'::json) t(x public.timerange);
|
| CREATE TABLE "public"."t" (
|     "a" numeric(20,-2) NOT NULL,
|     "b" numeric(10,2)[],
|     "c" text,
|     "d" character varying(5)[],
|     "e" timestamp(2) with time zone[],
|     "r" public.timerange
| );
|
| ALTER TABLE "public"."t" OWNER TO "postgres";
|
| ALTER TABLE ONLY "public"."t" ADD CONSTRAINT "t_pkey" PRIMARY KEY (a);
|
| CREATE INDEX "t_c" ON "public"."t" (c);
|
| CREATE OR REPLACE FUNCTION public.time_diff(x public.timerange, y public.timerange)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT 1::float8$function$
| ;
|
| CREATE TABLE "public"."a_checked" (
|     "x" time without time zone DEFAULT lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone)),
|     CONSTRAINT "a_checked_x_check" CHECK (public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) @> x)
| );
|
| ALTER TABLE "public"."a_checked" OWNER TO "postgres";
|
| CREATE FOREIGN TABLE "public"."a_far" (
|     "x" time without time zone DEFAULT lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
| ) SERVER "s";
|
| CREATE TABLE "public"."a_parts" (
|     "id" integer,
|     "x" time without time zone
| ) PARTITION BY RANGE (id);
|
| ALTER TABLE "public"."a_parts" OWNER TO "postgres";
|
| CREATE TABLE "public"."a_parts_1" (
|     "id" integer,
|     "x" time without time zone,
|     CONSTRAINT "a_parts_1_id_check" CHECK (public.z_fixed(id) > 0),
|     CONSTRAINT "a_parts_1_x_check" CHECK (x <@ public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
| );
|
| ALTER TABLE ONLY "public"."a_parts" ATTACH PARTITION "public"."a_parts_1" DEFAULT;
|
| CREATE VIEW "public"."a_typeid" AS 
|  SELECT 'public.timerange'::regtype AS x;
|
| CREATE VIEW "public"."a_view" AS 
|  SELECT NULL::public.timerange AS r,
|     public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     public.touched(1) AS t;
|
| CREATE OR REPLACE FUNCTION public.z_rows(x public.a_calls)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
| ;
|
| CREATE OR REPLACE FUNCTION "s.x".f(x "s.x"._e)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
| ;
|
| CREATE OR REPLACE FUNCTION "s.x".a(x "s.x".d)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
| ;
|
| CREATE OR REPLACE FUNCTION public.a_f(x public.c)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
| ;
|
| CREATE DOMAIN "public"."busy" AS public.timemultirange;
|
| CREATE TABLE "public"."a_hours" (
|     "id" integer,
|     "open" public.timemultirange,
|     "shifts" public._timerange
| );
|
| ALTER TABLE "public"."a_hours" OWNER TO "postgres";
|
| CREATE VIEW "public"."v" AS 
|  SELECT a,
|     c
|    FROM public.t;
|
| CREATE MATERIALIZED VIEW "public"."a_kept" AS 
|  SELECT public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     z
|    FROM public.z_rows(public.touched(2)) z(z)
|   WITH NO DATA;
|
| CREATE TABLE "s.x"."a_row" (
|     "id" integer DEFAULT "s.x".f((NULL::"s.x".z)::"s.x"._e)
| );
|
| ALTER TABLE "s.x"."a_row" OWNER TO "postgres";
|
| CREATE OR REPLACE FUNCTION public.a_free(x public.timemultirange)
|  RETURNS public.busy
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x::public.busy$function$
| ;
|
| CREATE DOMAIN "s.x"."e" AS "s.x".a_row;
|
| CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch();
|
| ALTER TABLE "public"."child"
|     ADD CONSTRAINT "child_a" FOREIGN KEY ("a")
|     REFERENCES "public"."t" ("a")
|     ON DELETE SET NULL (a);
|
| ALTER TABLE "public"."child"
|     ADD CONSTRAINT "child_nv" FOREIGN KEY ("a")
|     REFERENCES "public"."t" ("a") NOT VALID;
|
| ALTER TABLE ONLY "public"."part_1" ALTER COLUMN v SET DEFAULT 9;
|
| ALTER TABLE ONLY "public"."part_1" ENABLE ALWAYS TRIGGER part_touch;
|
| ALTER TABLE ONLY "public"."part_1a" ALTER COLUMN v SET DEFAULT 9;
|
| ALTER TABLE ONLY "public"."part_1a" ENABLE ALWAYS TRIGGER part_touch;
|
| ALTER TABLE ONLY "public"."part_1b" ALTER COLUMN v DROP DEFAULT;
|
| ALTER TABLE ONLY "public"."part_2" REPLICA IDENTITY NOTHING;
|
| ALTER TABLE ONLY "public"."part_2" DISABLE TRIGGER part_touch;
|
| ALTER TABLE ONLY "public"."t" ALTER COLUMN c SET STORAGE EXTERNAL;
|
| ALTER TABLE ONLY "public"."t" ALTER COLUMN c SET STATISTICS 500;
|
| ALTER TABLE ONLY "public"."t" ALTER COLUMN a SET (n_distinct=-0.5);
|
| ALTER TABLE ONLY "public"."t" ALTER COLUMN c SET COMPRESSION pglz;
|
| ALTER TABLE ONLY "public"."t" CLUSTER ON t_c;
|
| ALTER TABLE ONLY "public"."t" REPLICA IDENTITY FULL;
|
| ALTER TABLE ONLY "public"."typed" OF public.pair;
|
| ALTER TABLE ONLY "public"."typed" REPLICA IDENTITY USING INDEX typed_x;
|
| ALTER VIEW "public"."v" ALTER COLUMN "c" SET DEFAULT 'x'::text;
|
|
< ok 0 -

== TestDumpRestoresTableAttributes/pg18 pg18#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_table_attributes
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_table_attributes_restored
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| template0
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| template1
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
> query
| SHOW server_version_num
< result
< column "server_version_num" "TEXT"
< row
: string
| 180007
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> exec
| SELECT pg_catalog.set_config('search_path', $1, true);
: string
|
< ok 1 -
> query
|
| SELECT
| 	objid
| FROM
| 	pg_depend
| WHERE
| 	deptype = 'e'
| ORDER BY objid
|
< result
< column "objid" "OID"
< row
: int64 13678
< row
: int64 13679
< row
: int64 13680
< row
: int64 13681
> query
|
| SELECT oid, nspname, pg_catalog.pg_get_userbyid(nspowner) as schema_owner,
|        obj_description(oid, 'pg_namespace') as schema_comment
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND nspname NOT LIKE 'pg_temp%'
|   AND nspname NOT LIKE 'pg_toast%'
| ORDER BY nspname;
|
< result
< column "oid" "OID"
< column "nspname" "NAME"
< column "schema_owner" "NAME"
< column "schema_comment" "TEXT"
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967364
: string
| s.x
: string
| postgres
: null
> query
|
| SELECT
| 	nc.nspname AS table_schema,
| 	c.relname AS table_name,
| 	a.attname AS column_name,
| 	CASE
| 		WHEN t.typtype = 'd' THEN 'USER-DEFINED'
| 		WHEN t.typelem <> 0 AND t.typlen = -1 THEN 'ARRAY'
| 		WHEN nt.nspname = 'pg_catalog' THEN pg_catalog.format_type(a.atttypid, NULL)
| 		ELSE 'USER-DEFINED'
| 	END AS data_type,
| 	information_schema._pg_char_max_length(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS character_maximum_length,
| 	information_schema._pg_numeric_precision(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_precision,
| 	-- The view reads the scale's 11 bits as unsigned; a negative one (15) has the top bit set.
| 	(information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) + 1024) % 2048 - 1024 AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
| 	CASE WHEN a.atttypmod >= 0 THEN pg_catalog.format_type(a.atttypid, a.atttypmod) END AS modified_type,
| 	a.attnum AS ordinal_position,
| 	CASE WHEN a.attgenerated = '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END AS column_default,
| 	a.attgenerated AS generation_kind,
| 	CASE WHEN a.attgenerated <> '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END AS generation_expression,
| 	CASE WHEN a.attnotnull THEN 'NO' ELSE 'YES' END AS is_nullable,
| 	co.collname AS collation_name,
| 	NULLIF(nco.nspname, 'pg_catalog') AS collation_schema,
| 	quote_ident(nt.nspname) AS udt_schema,
| 	quote_ident(t.typname) AS udt_name,
| 	CASE a.attidentity WHEN 'a' THEN 'ALWAYS' WHEN 'd' THEN 'BY DEFAULT' END AS identity_generation,
| 	pg_catalog.col_description(c.oid, a.attnum) AS column_comment,
| 	COALESCE(array_to_json(a.attfdwoptions)::text, '[]') AS column_options,
| 	NOT a.attislocal AND c.relkind = 'r' AND NOT c.relispartition AS inherited
| FROM pg_catalog.pg_attribute a
| 	LEFT JOIN pg_catalog.pg_attrdef ad ON a.attrelid = ad.adrelid AND a.attnum = ad.adnum
| 	JOIN pg_catalog.pg_class c ON a.attrelid = c.oid
| 	JOIN pg_catalog.pg_namespace nc ON c.relnamespace = nc.oid
| 	JOIN pg_catalog.pg_type t ON a.atttypid = t.oid
| 	JOIN pg_catalog.pg_namespace nt ON t.typnamespace = nt.oid
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
| 		ON a.attcollation = co.oid
| 		AND CASE WHEN t.typtype = 'd' THEN a.attcollation <> t.typcollation
| 			ELSE nco.nspname <> 'pg_catalog' OR co.collname <> 'default' END
| WHERE a.attnum > 0
| 	AND NOT a.attisdropped
| 	AND c.relkind IN ('r', 'v', 'f', 'p', 'm')
| 	AND nc.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND nc.nspname NOT LIKE 'pg_temp%'
| 	AND nc.nspname NOT LIKE 'pg_toast%'
| ORDER BY nc.nspname, c.relname, a.attnum;
< result
< column "table_schema" "NAME"
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT4"
< column "numeric_precision" "INT4"
< column "numeric_scale" "INT4"
< column "datetime_type" "TEXT"
< column "modified_type" "TEXT"
< column "ordinal_position" "INT2"
< column "column_default" "TEXT"
< column "generation_kind" "CHAR"
< column "generation_expression" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "NAME"
< column "collation_schema" "NAME"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "identity_generation" "TEXT"
< column "column_comment" "TEXT"
< column "column_options" "TEXT"
< column "inherited" "BOOL"
< row
: string
| public
: string
| a_calls
: string
| z
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_calls
: string
| z_rows
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_checked
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 1
: string
| lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_dotted_view
: string
| x
: string
| ARRAY
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| "_A.r (x)"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_dotted_view
: string
| y
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| "A.r (x)"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_far
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 1
: string
| lower(public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| open
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timemultirange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_hours
: string
| shifts
: string
| ARRAY
: null
: null
: null
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| _timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_kept
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_kept
: string
| z
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| x
: string
| time without time zone
: null
: null
: null
: string
| time without time zone
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "time"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_test
: string
| x
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_typeid
: string
| x
: string
| regtype
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| regtype
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_uses
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| a_view
: string
| t
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| c
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| child
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| child
: string
| B b
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 1
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 9
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1a
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1a
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 9
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1b
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_1b
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_2
: string
| k
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| part_2
: string
| v
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 2
: string
| 1
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| b
: string
| ARRAY
: null
: null
: null
: null
: string
| numeric(10,2)[]
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _numeric
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| c
: string
| text
: null
: null
: null
: null
: null
: int64 3
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| d
: string
| ARRAY
: null
: null
: null
: null
: string
| character varying(5)[]
: int64 4
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _varchar
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| e
: string
| ARRAY
: null
: null
: null
: null
: string
| timestamp(2) with time zone[]
: int64 5
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| _timestamptz
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| t
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: null
: null
: int64 6
: null
: string
|
: null
: string
| YES
: null
: null
: string
| public
: string
| timerange
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| typed
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| typed
: string
| y
: string
| text
: null
: null
: null
: null
: null
: int64 2
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| v
: string
| a
: string
| numeric
: null
: int64 20
: int64 -2
: null
: string
| numeric(20,-2)
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| "numeric"
: null
: null
: string
| []
: bool false
< row
: string
| public
: string
| v
: string
| c
: string
| text
: null
: null
: null
: null
: null
: int64 2
: string
| 'x'::text
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| text
: null
: null
: string
| []
: bool false
< row
: string
| s.x
: string
| a_row
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: string
| "s.x".f((NULL::"s.x".z)::"s.x"._e)
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| s.x
: string
| z
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 1
: null
: string
|
: null
: string
| YES
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
> query
|
| SELECT nsp.nspname, rel.relname, att.attname, con.conname, con.connoinherit, NOT con.convalidated,
|     NOT con.conislocal AND rel.relkind = 'r' AND NOT rel.relispartition,
|     rel.relispartition AND rel.relkind IN ('r', 'p'),
|     pg_catalog.obj_description(con.oid, 'pg_constraint')
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = rel.relnamespace
|         INNER JOIN pg_catalog.pg_attribute att ON att.attrelid = con.conrelid AND att.attnum = con.conkey[1]
|         WHERE con.contype = 'n' AND nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, att.attnum
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "attname" "NAME"
< column "conname" "NAME"
< column "connoinherit" "BOOL"
< column "?column?" "BOOL"
< column "?column?" "BOOL"
< column "?column?" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| public
: string
| part
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| public
: string
| part_1
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| public
: string
| part_1a
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| public
: string
| part_1b
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| public
: string
| part_2
: string
| k
: string
| part_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| public
: string
| t
: string
| a
: string
| t_a_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| public
: string
| typed
: string
| x
: string
| typed_x_not_null
: bool false
: bool false
: bool false
: bool false
: null
> query
|
| SELECT
|   sc.nspname,
|   cc.relname,
|   sp.nspname,
|   cp.relname
| FROM
|   pg_catalog.pg_inherits i
|   left JOIN pg_catalog.pg_class cp ON cp.oid = i.inhparent
|   left join pg_catalog.pg_class cc ON cc.oid = i.inhrelid
|   left join pg_catalog.pg_namespace sp on cp.relnamespace = sp.oid
|   left join pg_catalog.pg_namespace sc on cc.relnamespace = sc.oid
| WHERE (cp.relkind = 'i' or cp.relkind = 'I') and (cc.relkind = 'i' or cc.relkind = 'I')
| ORDER BY sc.nspname, cc.relname, sp.nspname, cp.relname
|
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "nspname" "NAME"
< column "relname" "NAME"
> query
|
| SELECT 
|     n.nspname as schema_name,
|     t.relname as table_name,
|     i.relname as index_name,
|     am.amname as index_method,
|     ix.indisunique as is_unique,
|     ix.indisprimary as is_primary,
|     pg_get_indexdef(i.oid) as index_definition,
|     -- Get array of key expressions
|     (SELECT array_agg(pg_get_indexdef(i.oid, k + 1, true) ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_expressions,
|     (SELECT array_agg(op.opcname ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      JOIN pg_opclass op ON ix.indclass[k] = op.oid
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_opclass_names,
|     (SELECT array_agg(op.opcdefault ORDER BY k)
|      FROM generate_subscripts(ix.indkey, 1) as k
|      JOIN pg_opclass op ON ix.indclass[k] = op.oid
|      WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
|     ) as key_opclass_defaults,
|     -- Check if it's a constraint (primary key, unique, or exclude constraint)
|     CASE
|         WHEN ix.indisprimary THEN true
|         WHEN EXISTS (
|             SELECT 1 FROM pg_constraint c
|             -- conrelid has an index and conindid has none.
|             WHERE c.conrelid = ix.indrelid AND c.conindid = i.oid AND c.contype IN ('u', 'p', 'x')
|         ) THEN true
|         ELSE false
|     END as is_constraint,
|     -- A primary key's or unique constraint's comment is the constraint's.
|     COALESCE(
|         (SELECT obj_description(c.oid, 'pg_constraint') FROM pg_constraint c
|          WHERE c.conindid = i.oid AND c.conrelid = t.oid AND c.contype IN ('u', 'p')),
|         obj_description(i.oid)) as comment,
|     -- Extract indoption array for sort order information (ASC/DESC, NULLS FIRST/LAST)
|     ix.indoption as index_options,
|     -- A primary key's or unique constraint's DEFERRABLE and INITIALLY DEFERRED.
|     COALESCE(kc.condeferrable, false),
|     COALESCE(kc.condeferred, false),
|     COALESCE(kc.conperiod, false)
| FROM pg_class i
| JOIN pg_index ix ON i.oid = ix.indexrelid
| JOIN pg_class t ON ix.indrelid = t.oid
| JOIN pg_namespace n ON t.relnamespace = n.oid
| JOIN pg_am am ON i.relam = am.oid
| LEFT JOIN pg_constraint kc ON kc.conindid = i.oid AND kc.conrelid = t.oid AND kc.contype IN ('u', 'p')
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.relname, i.relname;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "index_name" "NAME"
< column "index_method" "NAME"
< column "is_unique" "BOOL"
< column "is_primary" "BOOL"
< column "index_definition" "TEXT"
< column "key_expressions" "_TEXT"
< column "key_opclass_names" "_NAME"
< column "key_opclass_defaults" "_BOOL"
< column "is_constraint" "BOOL"
< column "comment" "TEXT"
< column "index_options" "-"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< row
: string
| public
: string
| a_uses
: string
| a_uses_x
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX a_uses_x ON public.a_uses USING btree (public.z_fixed(x))
: string
| {public.z_fixed(x)}
: string
| {int4_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
: bool false
< row
: string
| public
: string
| a_uses
: string
| a_uses_z_fixed_excl
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX a_uses_z_fixed_excl ON public.a_uses USING btree (public.z_fixed(x))
: string
| {public.z_fixed(x)}
: string
| {int4_ops}
: string
| {t}
: bool true
: null
: string
| 0
: bool false
: bool false
: bool false
< row
: string
| public
: string
| t
: string
| t_c
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX t_c ON public.t USING btree (c)
: string
| {c}
: string
| {text_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
: bool false
< row
: string
| public
: string
| t
: string
| t_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)
: string
| {a}
: string
| {numeric_ops}
: string
| {t}
: bool true
: null
: string
| 0
: bool false
: bool false
: bool false
< row
: string
| public
: string
| typed
: string
| typed_x
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX typed_x ON public.typed USING btree (x)
: string
| {x}
: string
| {int4_ops}
: string
| {t}
: bool false
: null
: string
| 0
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
| 		pt.tgenabled as enabled,
| 		obj_description(pt.oid) as trigger_comment
| 	FROM pg_trigger as pt
| 		LEFT JOIN pg_class as pc ON pc.oid = pt.tgrelid
| 		LEFT JOIN pg_namespace as pn ON pn.oid = pc.relnamespace
| 	WHERE pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information') AND pt.tgisinternal = false AND pt.tgparentid = 0
| 	ORDER BY pn.nspname, pc.relname, pt.tgname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "trigger_name" "NAME"
< column "trigger_def" "TEXT"
< column "enabled" "CHAR"
< column "trigger_comment" "TEXT"
< row
: int64 4294967365
: string
| public
: string
| part
: string
| part_touch
: string
| CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch()
: string
| O
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
|     pg_catalog.obj_description(con.oid, 'pg_constraint'),
|     NOT con.conislocal AND rel.relkind = 'r' AND NOT rel.relispartition, NOT con.conenforced
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
|         WHERE contype = 'c' and nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, con.conname
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "obj_description" "TEXT"
< column "?column?" "BOOL"
< column "?column?" "BOOL"
< row
: string
| public
: string
| a_checked
: string
| a_checked_x_check
: string
| CHECK (public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) @> x)
: null
: bool false
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| a_parts_1_id_check
: string
| CHECK (public.z_fixed(id) > 0)
: null
: bool false
: bool false
< row
: string
| public
: string
| a_parts_1
: string
| a_parts_1_x_check
: string
| CHECK (x <@ public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone))
: null
: bool false
: bool false
< row
: string
| public
: string
| a_uses
: string
| a_uses_x_check
: string
| CHECK (public.z_fixed(x) > 0)
: null
: bool false
: bool false
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
| 	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
|     FROM pg_catalog.pg_constraint con
|         INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
|         INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
|         WHERE contype = 'x' and nsp.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|         AND nsp.nspname NOT LIKE 'pg_temp%'
|         AND nsp.nspname NOT LIKE 'pg_toast%'
|         ORDER BY nsp.nspname, rel.relname, con.conname
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "coalesce" "TEXT"
< row
: string
| public
: string
| a_uses
: string
| a_uses_z_fixed_excl
: string
| EXCLUDE USING btree (public.z_fixed(x) WITH =)
: string
|
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT a.attname FROM pg_catalog.unnest(c.conkey) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_columns,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT a.attname FROM pg_catalog.unnest(c.confkey) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.confrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_ref_columns,
| 	pg_catalog.obj_description(c.oid, 'pg_constraint') AS fk_comment,
| 	c.condeferrable,
| 	c.condeferred,
| 	NOT c.convalidated,
| 	COALESCE((SELECT ' (' || pg_catalog.string_agg(pg_catalog.quote_ident(a.attname), ', ' ORDER BY k.ord) || ')'
| 		FROM pg_catalog.unnest(c.confdelsetcols) WITH ORDINALITY AS k(attnum, ord)
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum), '') AS delete_columns,
| 	NOT c.conenforced,
| 	c.conperiod
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| 	AND c.contype = 'f'
| 	AND c.conparentid = 0
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_columns" "TEXT"
< column "fk_ref_columns" "TEXT"
< column "fk_comment" "TEXT"
< column "condeferrable" "BOOL"
< column "condeferred" "BOOL"
< column "?column?" "BOOL"
< column "delete_columns" "TEXT"
< column "?column?" "BOOL"
< column "conperiod" "BOOL"
< row
: string
| public
: string
| child
: string
| child_a
: string
| public
: string
| t
: string
| n
: string
| a
: string
| s
: string
| ["a"]
: string
| ["a"]
: null
: bool false
: bool false
: bool false
: string
|  (a)
: bool false
: bool false
< row
: string
| public
: string
| child
: string
| child_nv
: string
| public
: string
| t
: string
| a
: string
| a
: string
| s
: string
| ["a"]
: string
| ["a"]
: null
: bool false
: bool false
: bool true
: string
|
: bool false
: bool false
> query
| SELECT
| 		n.nspname AS foreign_table_schema,
| 		c.relname AS foreign_table_name,
| 		current_database() AS foreign_server_catalog,
| 		s.srvname AS foreign_server_name
| 	FROM pg_catalog.pg_foreign_table t
| 		JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
| 		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_catalog.pg_foreign_server s ON s.oid = t.ftserver
| 	WHERE c.relkind = 'f'
| 	ORDER BY n.nspname, c.relname;
< result
< column "foreign_table_schema" "NAME"
< column "foreign_table_name" "NAME"
< column "foreign_server_catalog" "NAME"
< column "foreign_server_name" "NAME"
< row
: string
| public
: string
| a_far
: string
| omni_table_attributes_restored
: string
| s
> query
|
| SELECT n.nspname, c.relname, COALESCE(array_to_json(t.ftoptions)::text, '[]'), c.oid,
| 	COALESCE(pg_catalog.obj_description(c.oid, 'pg_class'), '')
| FROM pg_catalog.pg_foreign_table t
| 	JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'f'
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "coalesce" "TEXT"
< column "oid" "OID"
< column "coalesce" "TEXT"
< row
: string
| public
: string
| a_far
: string
| []
: int64 4294967366
: string
|
> query
|
| SELECT n.nspname, c.relname, pol.polname, NOT pol.polpermissive,
| 	CASE pol.polcmd WHEN 'r' THEN 'SELECT' WHEN 'a' THEN 'INSERT' WHEN 'w' THEN 'UPDATE' WHEN 'd' THEN 'DELETE' ELSE 'ALL' END,
| 	pg_catalog.array_to_json(ARRAY(
| 		SELECT CASE WHEN r.oid = 0 THEN 'public' ELSE pg_catalog.pg_get_userbyid(r.oid)::text END
| 		FROM pg_catalog.unnest(pol.polroles) WITH ORDINALITY AS r(oid, ord) ORDER BY r.ord))::text,
| 	COALESCE(pg_catalog.pg_get_expr(pol.polqual, pol.polrelid), ''),
| 	COALESCE(pg_catalog.pg_get_expr(pol.polwithcheck, pol.polrelid), ''),
| 	COALESCE(pg_catalog.obj_description(pol.oid, 'pg_policy'), '')
| FROM pg_catalog.pg_policy pol
| 	JOIN pg_catalog.pg_class c ON c.oid = pol.polrelid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, c.relname, pol.polname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "polname" "NAME"
< column "?column?" "BOOL"
< column "case" "TEXT"
< column "array_to_json" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
> query
|
| SELECT cn.nspname, c.relname, pn.nspname, p.relname
| FROM pg_catalog.pg_inherits i
| 	JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid
| 	JOIN pg_catalog.pg_namespace cn ON cn.oid = c.relnamespace
| 	JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| 	JOIN pg_catalog.pg_namespace pn ON pn.oid = p.relnamespace
| WHERE c.relkind = 'r' AND NOT c.relispartition
| 	AND cn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND cn.nspname NOT LIKE 'pg_temp%'
| 	AND cn.nspname NOT LIKE 'pg_toast%'
| ORDER BY cn.nspname, c.relname, i.inhseqno;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "nspname" "NAME"
< column "relname" "NAME"
> query
|
| 	SELECT pc.oid, tbl.schemaname, tbl.tablename,
| 		pg_table_size(pc.oid),
| 		pg_indexes_size(pc.oid),
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid) AS comment,
| 		tbl.tableowner,
| 		pc.relpersistence = 'u',
| 		pc.relrowsecurity,
| 		pc.relforcerowsecurity,
| 		pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(pc.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = pc.reltoastrelid ORDER BY u.n)))::text
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND tbl.schemaname NOT LIKE 'pg_temp%'
| 	  AND tbl.schemaname NOT LIKE 'pg_toast%' AND pc.relispartition IS FALSE
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "pg_table_size" "INT8"
< column "pg_indexes_size" "INT8"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "tableowner" "NAME"
< column "?column?" "BOOL"
< column "relrowsecurity" "BOOL"
< column "relforcerowsecurity" "BOOL"
< column "array_to_json" "TEXT"
< row
: int64 4294967367
: string
| public
: string
| a_checked
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967368
: string
| public
: string
| a_hours
: int64 8192
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967369
: string
| public
: string
| a_parts
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967370
: string
| public
: string
| a_uses
: int64 0
: int64 16384
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967371
: string
| public
: string
| child
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967372
: string
| public
: string
| part
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967373
: string
| public
: string
| t
: int64 8192
: int64 16384
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967374
: string
| public
: string
| typed
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967375
: string
| s.x
: string
| a_row
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
< row
: int64 4294967376
: string
| s.x
: string
| z
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool false
: bool false
: string
| []
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound,
| 	pg_get_partkeydef(i2.inhparent) AS part_key_def,
| 	pg_catalog.obj_description(c.oid, 'pg_class') AS partition_comment,
| 	pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(c.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = c.reltoastrelid ORDER BY u.n)))::text
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
< column "part_key_def" "TEXT"
< column "partition_comment" "TEXT"
< column "array_to_json" "TEXT"
< row
: string
| public
: string
| part_1
: string
| public
: string
| part
: string
| r
: string
| FOR VALUES FROM (1) TO (10)
: string
| RANGE (k)
: null
: string
| []
< row
: string
| public
: string
| part_1a
: string
| public
: string
| part_1
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (v)
: null
: string
| []
< row
: string
| public
: string
| part_1b
: string
| public
: string
| part_1
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (v)
: null
: string
| []
< row
: string
| public
: string
| part_2
: string
| public
: string
| part
: string
| r
: string
| DEFAULT
: string
| RANGE (k)
: null
: string
| []
< row
: string
| public
: string
| a_parts_1
: string
| public
: string
| a_parts
: string
| r
: string
| DEFAULT
: string
| RANGE (id)
: null
: string
| []
> query
|
| SELECT n.nspname, c.relname, x.alter
| FROM (SELECT c.oid, 0, 0, 'OF ' || c.reloftype::pg_catalog.regtype::text FROM pg_catalog.pg_class c WHERE c.reloftype <> 0
| UNION ALL
| SELECT a.attrelid, 2, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STORAGE '
| 			|| CASE a.attstorage WHEN 'p' THEN 'PLAIN' WHEN 'e' THEN 'EXTERNAL' WHEN 'm' THEN 'MAIN' ELSE 'EXTENDED' END
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid = a.atttypid
| 		WHERE a.attnum > 0 AND a.attstorage <> t.typstorage
| UNION ALL
| SELECT a.attrelid, 3, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STATISTICS ' || a.attstattarget
| 		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attstattarget >= 0
| UNION ALL
| SELECT a.attrelid, 4, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET (' || o || ')'
| 		FROM pg_catalog.pg_attribute a, pg_catalog.unnest(a.attoptions) o WHERE a.attnum > 0 AND NOT a.attisdropped AND o LIKE 'n_distinct%'
| UNION ALL
| SELECT i.indrelid, 6, 0, 'CLUSTER ON ' || pg_catalog.quote_ident(ic.relname)
| 		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisclustered
| UNION ALL
| SELECT c.oid, 7, 0, 'REPLICA IDENTITY ' || CASE c.relreplident WHEN 'f' THEN 'FULL' ELSE 'NOTHING' END
| 		FROM pg_catalog.pg_class c WHERE c.relreplident IN ('f', 'n')
| UNION ALL
| SELECT i.indrelid, 7, 0, 'REPLICA IDENTITY USING INDEX ' || pg_catalog.quote_ident(ic.relname)
| 		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisreplident
| UNION ALL
| SELECT a.attrelid, 1, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname)
| 			|| COALESCE(' SET DEFAULT ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), ' DROP DEFAULT')
| 		FROM pg_catalog.pg_class c
| 			JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped AND a.attidentity = '' AND a.attgenerated = ''
| 			JOIN pg_catalog.pg_attribute ra ON ra.attrelid = pg_catalog.pg_partition_root(c.oid) AND ra.attname = a.attname AND (a.atthasdef OR ra.atthasdef)
| 			LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 			LEFT JOIN pg_catalog.pg_attrdef rd ON rd.adrelid = ra.attrelid AND rd.adnum = ra.attnum
| 		WHERE c.relispartition AND pg_catalog.pg_get_expr(d.adbin, d.adrelid) IS DISTINCT FROM pg_catalog.pg_get_expr(rd.adbin, rd.adrelid)
| UNION ALL
| SELECT t.tgrelid, 8, 0, CASE t.tgenabled WHEN 'D' THEN 'DISABLE' WHEN 'R' THEN 'ENABLE REPLICA' WHEN 'A' THEN 'ENABLE ALWAYS' ELSE 'ENABLE' END
| 			|| ' TRIGGER ' || pg_catalog.quote_ident(t.tgname)
| 		FROM pg_catalog.pg_trigger t
| 			JOIN pg_catalog.pg_trigger o ON o.tgname = t.tgname AND o.tgparentid = 0
| 				AND o.tgrelid IN (SELECT pg_catalog.pg_partition_ancestors(t.tgrelid))
| 		WHERE t.tgparentid <> 0 AND NOT t.tgisinternal AND t.tgenabled <> o.tgenabled
| UNION ALL
| SELECT a.attrelid, 5, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET COMPRESSION '
| 			|| CASE a.attcompression WHEN 'p' THEN 'pglz' ELSE 'lz4' END
| 		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attcompression <> '') AS x(relid, kind, attnum, alter)
| 	JOIN pg_catalog.pg_class c ON c.oid = x.relid AND c.relkind IN ('r', 'p')
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, c.relname, x.kind, x.attnum, x.alter;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "alter" "TEXT"
< row
: string
| public
: string
| part_1
: string
| ALTER COLUMN v SET DEFAULT 9
< row
: string
| public
: string
| part_1
: string
| ENABLE ALWAYS TRIGGER part_touch
< row
: string
| public
: string
| part_1a
: string
| ALTER COLUMN v SET DEFAULT 9
< row
: string
| public
: string
| part_1a
: string
| ENABLE ALWAYS TRIGGER part_touch
< row
: string
| public
: string
| part_1b
: string
| ALTER COLUMN v DROP DEFAULT
< row
: string
| public
: string
| part_2
: string
| REPLICA IDENTITY NOTHING
< row
: string
| public
: string
| part_2
: string
| DISABLE TRIGGER part_touch
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET STORAGE EXTERNAL
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET STATISTICS 500
< row
: string
| public
: string
| t
: string
| ALTER COLUMN a SET (n_distinct=-0.5)
< row
: string
| public
: string
| t
: string
| ALTER COLUMN c SET COMPRESSION pglz
< row
: string
| public
: string
| t
: string
| CLUSTER ON t_c
< row
: string
| public
: string
| t
: string
| REPLICA IDENTITY FULL
< row
: string
| public
: string
| typed
: string
| OF public.pair
< row
: string
| public
: string
| typed
: string
| REPLICA IDENTITY USING INDEX typed_x
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option'),
| 	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_invoker'), false),
| 	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_barrier'), false)
| FROM pg_catalog.pg_views v
| 	LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = v.viewname AND pc.relnamespace = n.oid AND pc.relkind = 'v'
| WHERE v.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND v.schemaname NOT LIKE 'pg_temp%'
|   AND v.schemaname NOT LIKE 'pg_toast%'
| ORDER BY v.schemaname, v.viewname;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< column "upper" "TEXT"
< column "coalesce" "BOOL"
< column "coalesce" "BOOL"
< row
: int64 4294967377
: string
| public
: string
| a_calls
: string
|  SELECT z,
|     public.z_rows(1) AS z_rows
|    FROM public.z_rows(2) z(z);
: null
: null
: bool false
: bool false
< row
: int64 4294967378
: string
| public
: string
| a_dotted_view
: string
|  SELECT NULL::public."A.r (x)"[] AS x,
|     public."A.r (x)"('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS y;
: null
: null
: bool false
: bool false
< row
: int64 4294967379
: string
| public
: string
| a_test
: string
|  SELECT x
|    FROM json_to_record('{}'::json) t(x public.timerange);
: null
: null
: bool false
: bool false
< row
: int64 4294967380
: string
| public
: string
| a_typeid
: string
|  SELECT 'public.timerange'::regtype AS x;
: null
: null
: bool false
: bool false
< row
: int64 4294967381
: string
| public
: string
| a_view
: string
|  SELECT NULL::public.timerange AS r,
|     public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     public.touched(1) AS t;
: null
: null
: bool false
: bool false
< row
: int64 4294967382
: string
| public
: string
| b
: string
|  SELECT public.a_f(1) AS x;
: null
: null
: bool false
: bool false
< row
: int64 4294967383
: string
| public
: string
| c
: string
|  SELECT x
|    FROM public.b;
: null
: null
: bool false
: bool false
< row
: int64 4294967384
: string
| public
: string
| v
: string
|  SELECT a,
|     c
|    FROM public.t;
: null
: null
: bool false
: bool false
> query
|
| 		SELECT
| 			n.nspname,
| 			c.relname,
| 			r.rulename,
| 			r.ev_enabled,
| 			pg_get_ruledef(r.oid, true)
| 		FROM pg_rewrite r
| 		JOIN pg_class c ON c.oid = r.ev_class
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 			AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		ORDER BY n.nspname, c.relname, r.rulename;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "rulename" "NAME"
< column "ev_enabled" "CHAR"
< column "pg_get_ruledef" "TEXT"
> query
|
| SELECT pc.oid, m.schemaname, m.matviewname, m.definition, obj_description(pc.oid),
| 	pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(pc.reloptions, '{}'),
| 		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
| 			WHERE toast.oid = pc.reltoastrelid ORDER BY u.n)))::text
| FROM pg_catalog.pg_matviews m
| 	LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = m.matviewname AND pc.relnamespace = n.oid AND pc.relkind = 'm'
| WHERE m.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND m.schemaname NOT LIKE 'pg_temp%'
|   AND m.schemaname NOT LIKE 'pg_toast%'
| ORDER BY m.schemaname, m.matviewname;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< column "array_to_json" "TEXT"
< row
: int64 4294967385
: string
| public
: string
| a_kept
: string
|  SELECT public.timerange('09:00:00'::time without time zone, '17:00:00'::time without time zone) AS s,
|     z
|    FROM public.z_rows(public.touched(2)) z(z);
: null
: string
| []
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	COALESCE(pg_attribute.attname, '') as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	LEFT JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 		AND pg_attribute.attnum > 0
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE (pg_depend.refobjsubid = 0 OR pg_attribute.attnum IS NOT NULL)
| 	AND source_table.oid <> dependency_view.oid
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND dependency_ns.nspname NOT LIKE 'pg_temp%'
| 	AND dependency_ns.nspname NOT LIKE 'pg_toast%'
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| public
: string
| c
: string
| public
: string
| b
: string
| x
< row
: string
| public
: string
| v
: string
| public
: string
| t
: string
| a
< row
: string
| public
: string
| v
: string
| public
: string
| t
: string
| c
> query
|
| select
| 	p.oid as function_oid,
| 	pt.typrelid as table_oid
| from pg_proc p
| 	left join pg_depend d on p.oid = d.objid
| 	left join pg_type pt on d.refobjid = pt.oid
| 	left join pg_namespace n on p.pronamespace = n.oid
| where n.nspname not in ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
|   AND p.prokind <> 'a'
|   AND pt.typrelid IS NOT NULL
| order by function_oid, table_oid
|
< result
< column "function_oid" "OID"
< column "table_oid" "OID"
< row
: int64 4294967386
: int64 0
< row
: int64 4294967386
: int64 0
< row
: int64 4294967387
: int64 0
< row
: int64 4294967387
: int64 0
< row
: int64 4294967388
: int64 0
< row
: int64 4294967388
: int64 0
< row
: int64 4294967389
: int64 0
< row
: int64 4294967389
: int64 0
< row
: int64 4294967389
: int64 0
< row
: int64 4294967390
: int64 0
< row
: int64 4294967390
: int64 0
< row
: int64 4294967390
: int64 0
< row
: int64 4294967391
: int64 0
< row
: int64 4294967391
: int64 0
< row
: int64 4294967392
: int64 0
< row
: int64 4294967392
: int64 0
< row
: int64 4294967393
: int64 0
< row
: int64 4294967393
: int64 0
< row
: int64 4294967394
: int64 0
< row
: int64 4294967394
: int64 0
< row
: int64 4294967394
: int64 0
< row
: int64 4294967395
: int64 0
< row
: int64 4294967395
: int64 0
< row
: int64 4294967395
: int64 0
< row
: int64 4294967396
: int64 0
< row
: int64 4294967396
: int64 0
< row
: int64 4294967397
: int64 0
< row
: int64 4294967397
: int64 0
< row
: int64 4294967398
: int64 0
< row
: int64 4294967398
: int64 0
< row
: int64 4294967399
: int64 0
< row
: int64 4294967399
: int64 0
< row
: int64 4294967399
: int64 0
< row
: int64 4294967400
: int64 0
< row
: int64 4294967400
: int64 0
< row
: int64 4294967400
: int64 0
< row
: int64 4294967401
: int64 0
< row
: int64 4294967402
: int64 0
< row
: int64 4294967403
: int64 0
< row
: int64 4294967404
: int64 4294967377
< row
: int64 4294967405
: int64 0
< row
: int64 4294967406
: int64 0
< row
: int64 4294967407
: int64 4294967383
< row
: int64 4294967408
: int64 0
< row
: int64 4294967408
: int64 0
> query
|
| select p.oid, n.nspname as function_schema,
| 	p.proname as function_name,
| 	pg_catalog.pg_get_function_identity_arguments(p.oid) as arguments,
| 	case when l.lanname = 'internal' then p.prosrc
| 			else pg_get_functiondef(p.oid)
| 			end as definition,
| 	pg_catalog.obj_description(p.oid) as comment
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype
| where n.nspname not in ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
|   AND n.nspname NOT LIKE 'pg_temp%'
|   AND n.nspname NOT LIKE 'pg_toast%'
|   AND p.prokind <> 'a'
|   AND p.oid NOT IN (
| 	SELECT d.objid
| 	FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_proc'::regclass
| 		AND d.refclassid = 'pg_type'::regclass
| 		AND d.deptype = 'i'
| 		AND d.refobjid IN (
| 			SELECT rngtypid FROM pg_catalog.pg_range
| 			UNION SELECT rngmultitypid FROM pg_catalog.pg_range WHERE rngmultitypid <> 0
| 		)
|   )
| order by function_schema, function_name, arguments;
< result
< column "oid" "OID"
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "arguments" "TEXT"
< column "definition" "TEXT"
< column "comment" "TEXT"
< row
: int64 4294967402
: string
| public
: string
| a_atomic
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.a_atomic(x integer DEFAULT public.z_first(1))
|  RETURNS boolean
|  LANGUAGE sql
| BEGIN ATOMIC
|  SELECT ((NULL::public.timerange IS NULL) AND (public.z_first(2) = 2));
| END
|
: null
< row
: int64 4294967401
: string
| public
: string
| a_dotted
: string
| x public."A.r (x)"
: string
| CREATE OR REPLACE FUNCTION public.a_dotted(x public."A.r (x)")
|  RETURNS public."A.r (x)"
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967409
: string
| public
: string
| a_f
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.a_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967407
: string
| public
: string
| a_f
: string
| x public.c
: string
| CREATE OR REPLACE FUNCTION public.a_f(x public.c)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967408
: string
| public
: string
| a_free
: string
| x public.timemultirange
: string
| CREATE OR REPLACE FUNCTION public.a_free(x public.timemultirange)
|  RETURNS public.busy
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x::public.busy$function$
|
: null
< row
: int64 4294967410
: string
| public
: string
| a_return
: string
|
: string
| CREATE OR REPLACE FUNCTION public.a_return()
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.z_first(3)
|
: null
< row
: int64 4294967411
: string
| public
: string
| b_calls
: string
|
: string
| CREATE OR REPLACE FUNCTION public.b_calls()
|  RETURNS integer
|  LANGUAGE sql
| RETURN abs(1)
|
: null
< row
: int64 4294967412
: string
| public
: string
| c_f
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.c_f(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967413
: string
| public
: string
| c_f
: string
| x numeric
: string
| CREATE OR REPLACE FUNCTION public.c_f(x numeric)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::integer)
|
: null
< row
: int64 4294967414
: string
| public
: string
| c_f
: string
| x text
: string
| CREATE OR REPLACE FUNCTION public.c_f(x text)
|  RETURNS integer
|  LANGUAGE sql
| RETURN public.c_f((x)::numeric)
|
: null
< row
: int64 4294967403
: string
| public
: string
| time_diff
: string
| x public.timerange, y public.timerange
: string
| CREATE OR REPLACE FUNCTION public.time_diff(x public.timerange, y public.timerange)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT 1::float8$function$
|
: null
< row
: int64 4294967415
: string
| public
: string
| time_diff
: string
| x time without time zone, y time without time zone
: string
| CREATE OR REPLACE FUNCTION public.time_diff(x time without time zone, y time without time zone)
|  RETURNS double precision
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT EXTRACT(EPOCH FROM (x - y))::float8$function$
|
: null
< row
: int64 4294967416
: string
| public
: string
| touch
: string
|
: string
| CREATE OR REPLACE FUNCTION public.touch()
|  RETURNS trigger
|  LANGUAGE plpgsql
| AS $function$BEGIN RETURN NEW; END$function$
|
: null
< row
: int64 4294967417
: string
| public
: string
| touched
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.touched(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967418
: string
| public
: string
| z_first
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_first(x integer)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967419
: string
| public
: string
| z_fixed
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_fixed(x integer)
|  RETURNS integer
|  LANGUAGE sql
|  IMMUTABLE
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967420
: string
| public
: string
| z_rows
: string
| x integer
: string
| CREATE OR REPLACE FUNCTION public.z_rows(x integer)
|  RETURNS SETOF integer
|  LANGUAGE sql
| AS $function$SELECT x$function$
|
: null
< row
: int64 4294967404
: string
| public
: string
| z_rows
: string
| x public.a_calls
: string
| CREATE OR REPLACE FUNCTION public.z_rows(x public.a_calls)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967406
: string
| s.x
: string
| a
: string
| x "s.x".d
: string
| CREATE OR REPLACE FUNCTION "s.x".a(x "s.x".d)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
< row
: int64 4294967405
: string
| s.x
: string
| f
: string
| x "s.x"._e
: string
| CREATE OR REPLACE FUNCTION "s.x".f(x "s.x"._e)
|  RETURNS integer
|  LANGUAGE sql
| AS $function$SELECT 1$function$
|
: null
> query
|
| 	SELECT
| 		c.oid,
| 		refobjid AS owning_tab,
| 		refobjsubid AS owning_col
| 	FROM pg_class c
|   		LEFT JOIN pg_depend d ON
|   			(c.relkind =  'S' AND
|                 d.classid = 'pg_class'::regclass AND d.objid = c.oid AND
|                 d.objsubid = 0 AND
|                 d.refclassid = 'pg_class'::regclass AND d.deptype IN ('a', 'i'))
| 	WHERE refobjid is NOT NULL and refobjsubid is NOT NULL
| 	ORDER BY c.oid;
< result
< column "oid" "OID"
< column "owning_tab" "OID"
< column "owning_col" "INT4"
> query
|
| 	SELECT
| 		pc.oid,
| 		s.schemaname,
| 		s.sequencename,
| 		s.data_type,
| 		s.start_value,
| 		s.min_value,
| 		s.max_value,
| 		s.increment_by,
| 		s.cycle,
| 		s.cache_size,
| 		s.last_value,
| 		pg_catalog.obj_description(pc.oid) as sequence_comment,
| 		pc.relpersistence = 'u'
| 	FROM pg_sequences s
| 		LEFT JOIN pg_namespace n ON n.nspname = s.schemaname
| 		LEFT JOIN pg_class pc ON pc.relname = s.sequencename AND pc.relnamespace = n.oid AND pc.relkind = 'S'
| 	WHERE s.schemaname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND s.schemaname NOT LIKE 'pg_temp%%'
| 	  AND s.schemaname NOT LIKE 'pg_toast%%'
| 	ORDER BY s.schemaname, s.sequencename;
< result
< column "oid" "OID"
< column "schemaname" "NAME"
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "increment_by" "INT8"
< column "cycle" "BOOL"
< column "cache_size" "INT8"
< column "last_value" "INT8"
< column "sequence_comment" "TEXT"
< column "?column?" "BOOL"
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pt.typname as enum_name,
| 		pe.enumlabel as enum_value,
| 		pg_catalog.obj_description(pt.oid) as enum_comment
| 	FROM pg_type as pt
| 		JOIN pg_namespace as pn ON pt.typnamespace = pn.oid
| 		LEFT JOIN pg_enum as pe ON pe.enumtypid = pt.oid
| 	WHERE pt.typtype = 'e'
| 	  AND pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	  AND pn.nspname NOT LIKE 'pg_temp%'
| 	  AND pn.nspname NOT LIKE 'pg_toast%'
| 	ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "enum_name" "NAME"
< column "enum_value" "NAME"
< column "enum_comment" "TEXT"
> query
|
| 	SELECT
| 		pt.oid,
| 		pc.oid,
| 		pn.nspname AS schema_name,
| 		pt.typname AS type_name,
| 		pg_catalog.obj_description(pt.oid) AS type_comment,
| 		a.attname AS attribute_name,
| 		CASE
| 			WHEN en.nspname IS NOT NULL
| 				AND en.nspname NOT IN ('pg_catalog', 'information_schema')
| 				AND position(quote_ident(en.nspname) || '.' IN pg_catalog.format_type(a.atttypid, a.atttypmod)) <> 1
| 			THEN quote_ident(en.nspname) || '.' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			ELSE pg_catalog.format_type(a.atttypid, a.atttypmod)
| 		END AS attribute_type,
| 		CASE
| 			WHEN co.collname IS NULL THEN NULL
| 			WHEN nco.nspname <> 'pg_catalog' THEN quote_ident(nco.nspname) || '.' || quote_ident(co.collname)
| 			ELSE quote_ident(co.collname)
| 		END AS attribute_collation,
| 		pg_catalog.col_description(pc.oid, a.attnum) AS attribute_comment
| 	FROM pg_type pt
| 		JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| 		JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| 		LEFT JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| 		LEFT JOIN pg_type at ON at.oid = a.atttypid
| 		LEFT JOIN pg_type et ON et.oid = CASE WHEN at.typlen = -1 AND at.typelem <> 0 THEN at.typelem ELSE at.oid END
| 		LEFT JOIN pg_namespace en ON en.oid = et.typnamespace
| 		LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
| 			ON a.attcollation = co.oid AND (nco.nspname <> 'pg_catalog' OR co.collname <> 'default')
| 	WHERE pn.nspname NOT LIKE 'pg_temp%'
| 	  AND pn.nspname NOT LIKE 'pg_toast%'
| 	ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "oid" "OID"
< column "oid" "OID"
< column "schema_name" "NAME"
< column "type_name" "NAME"
< column "type_comment" "TEXT"
< column "attribute_name" "NAME"
< column "attribute_type" "TEXT"
< column "attribute_collation" "TEXT"
< column "attribute_comment" "TEXT"
< row
: int64 4294967421
: int64 4294967422
: string
| public
: string
| pair
: null
: string
| x
: string
| integer
: null
: null
< row
: int64 4294967421
: int64 4294967422
: string
| public
: string
| pair
: null
: string
| y
: string
| text
: null
: null
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	c.colllocale AS locale,
| 	c.collisdeterministic AS deterministic,
| 	c.collicurules AS rules,
| 	pg_catalog.obj_description(c.oid, 'pg_collation') AS comment
| FROM pg_catalog.pg_collation c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.collnamespace
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| 	AND (c.collencoding = -1
| 		OR c.collencoding = (SELECT d.encoding FROM pg_catalog.pg_database d WHERE d.datname = pg_catalog.current_database()))
| ORDER BY n.nspname, c.collname;
< result
< column "oid" "OID"
< column "collation_schema" "NAME"
< column "collation_name" "NAME"
< column "provider" "CHAR"
< column "lc_collate" "TEXT"
< column "lc_ctype" "TEXT"
< column "locale" "TEXT"
< column "deterministic" "BOOL"
< column "rules" "TEXT"
< column "comment" "TEXT"
> query
|
| SELECT
| 	r.rngtypid AS oid,
| 	n.nspname AS schema_name,
| 	t.typname AS type_name,
| 	pg_catalog.format_type(r.rngsubtype, NULL) AS subtype,
| 	CASE WHEN o.opcdefault THEN NULL ELSE quote_ident(opc_n.nspname) || '.' || quote_ident(o.opcname) END AS subtype_opclass,
| 	CASE WHEN r.rngcollation <> 0 AND r.rngcollation <> st.typcollation
| 		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END AS collation,
| 	NULLIF(r.rngcanonical, 0)::regproc::text AS canonical,
| 	NULLIF(r.rngsubdiff, 0)::regproc::text AS subtype_diff,
| 	CASE WHEN r.rngmultitypid <> 0 THEN pg_catalog.format_type(r.rngmultitypid, NULL) END AS multirange_name,
| 	pg_catalog.obj_description(r.rngtypid, 'pg_type') AS comment
| FROM pg_catalog.pg_range r
| 	JOIN pg_catalog.pg_type t ON t.oid = r.rngtypid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| 	JOIN pg_catalog.pg_type st ON st.oid = r.rngsubtype
| 	LEFT JOIN pg_catalog.pg_opclass o ON o.oid = r.rngsubopc
| 	LEFT JOIN pg_catalog.pg_namespace opc_n ON opc_n.oid = o.opcnamespace
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
| 		ON co.oid = r.rngcollation
| WHERE n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "type_name" "NAME"
< column "subtype" "TEXT"
< column "subtype_opclass" "TEXT"
< column "collation" "TEXT"
< column "canonical" "TEXT"
< column "subtype_diff" "TEXT"
< column "multirange_name" "TEXT"
< column "comment" "TEXT"
< row
: int64 4294967423
: string
| public
: string
| A.r (x)
: string
| time without time zone
: null
: null
: null
: string
| public.time_diff
: string
| public."A.r (x)_multirange"
: null
< row
: int64 4294967424
: string
| public
: string
| floatrange
: string
| double precision
: null
: null
: null
: string
| float8mi
: string
| public.floatmultirange
: null
< row
: int64 4294967425
: string
| public
: string
| timerange
: string
| time without time zone
: null
: null
: null
: string
| public.time_diff
: string
| public.timemultirange
: null
> query
|
| SELECT n.nspname, t.typname, con.conname, pg_catalog.pg_get_constraintdef(con.oid, true),
| 	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
| FROM pg_catalog.pg_constraint con
| 	JOIN pg_catalog.pg_type t ON t.oid = con.contypid
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| WHERE con.contype = 'c'
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname, con.conname;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "coalesce" "TEXT"
> query
|
| SELECT
| 	t.oid,
| 	n.nspname,
| 	t.typname,
| 	pg_catalog.format_type(t.typbasetype, t.typtypmod),
| 	CASE WHEN t.typcollation <> 0 AND t.typcollation <> bt.typcollation
| 		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END,
| 	COALESCE(pg_catalog.pg_get_expr(t.typdefaultbin, 0), ''),
| 	t.typnotnull,
| 	COALESCE(pg_catalog.obj_description(t.oid, 'pg_type'), '')
| FROM pg_catalog.pg_type t
| 	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
| 	JOIN pg_catalog.pg_type bt ON bt.oid = t.typbasetype
| 	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
| 		ON co.oid = t.typcollation
| WHERE t.typtype = 'd'
| 	AND n.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information')
| 	AND n.nspname NOT LIKE 'pg_temp%'
| 	AND n.nspname NOT LIKE 'pg_toast%'
| ORDER BY n.nspname, t.typname;
< result
< column "oid" "OID"
< column "nspname" "NAME"
< column "typname" "NAME"
< column "format_type" "TEXT"
< column "case" "TEXT"
< column "coalesce" "TEXT"
< column "typnotnull" "BOOL"
< column "coalesce" "TEXT"
< row
: int64 4294967426
: string
| public
: string
| busy
: string
| public.timemultirange
: null
: string
|
: bool false
: string
|
< row
: int64 4294967427
: string
| s.x
: string
| _e
: string
| "s.x".z
: null
: string
|
: bool false
: string
|
< row
: int64 4294967428
: string
| s.x
: string
| d
: string
| "s.x".z
: null
: string
|
: bool false
: string
|
< row
: int64 4294967429
: string
| s.x
: string
| e
: string
| "s.x".a_row
: null
: string
|
: bool false
: string
|
> query
|
| 	SELECT
| 		et.oid,
| 		et.evtname AS trigger_name,
| 		et.evtevent AS event_type,
| 		et.evttags AS tags,
| 		n.nspname AS function_schema,
| 		p.proname AS function_name,
| 		et.evtenabled AS enabled,
| 		obj_description(et.oid, 'pg_event_trigger') AS comment
| 	FROM pg_event_trigger et
| 	JOIN pg_proc p ON et.evtfoid = p.oid
| 	JOIN pg_namespace n ON p.pronamespace = n.oid
| 	ORDER BY et.evtname;
< result
< column "oid" "OID"
< column "trigger_name" "NAME"
< column "event_type" "NAME"
< column "tags" "_TEXT"
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "enabled" "CHAR"
< column "comment" "TEXT"
> query
|
| SELECT w.fdwname,
| 	COALESCE(CASE WHEN w.fdwhandler = 0 THEN '' ELSE w.fdwhandler::regproc::text END, ''),
| 	COALESCE(CASE WHEN w.fdwvalidator = 0 THEN '' ELSE w.fdwvalidator::regproc::text END, ''),
| 	COALESCE(array_to_json(w.fdwoptions)::text, '[]')
| FROM pg_catalog.pg_foreign_data_wrapper w
| WHERE NOT EXISTS (
| 	SELECT 1 FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_catalog.pg_foreign_data_wrapper'::regclass
| 		AND d.objid = w.oid AND d.deptype = 'e'
| )
| ORDER BY w.fdwname;
< result
< column "fdwname" "NAME"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< column "coalesce" "TEXT"
< row
: string
| w
: string
|
: string
|
: string
| []
> query
|
| SELECT s.srvname, w.fdwname, COALESCE(array_to_json(s.srvoptions)::text, '[]'), s.srvtype, s.srvversion
| FROM pg_catalog.pg_foreign_server s
| 	JOIN pg_catalog.pg_foreign_data_wrapper w ON w.oid = s.srvfdw
| WHERE NOT EXISTS (
| 	SELECT 1 FROM pg_catalog.pg_depend d
| 	WHERE d.classid = 'pg_catalog.pg_foreign_server'::regclass
| 		AND d.objid = s.oid AND d.deptype = 'e'
| )
| ORDER BY s.srvname;
< result
< column "srvname" "NAME"
< column "fdwname" "NAME"
< column "coalesce" "TEXT"
< column "srvtype" "TEXT"
< column "srvversion" "TEXT"
< row
: string
| s
: string
| w
: string
| []
: null
: null
> commit
< ok
