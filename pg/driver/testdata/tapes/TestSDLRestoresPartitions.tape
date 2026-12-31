-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg13 postgres:13.23-alpine sha256:fb9065b6e3e213bdc07edd372a5b2a26245840b7fb65d1fd8b6700106d51805c REL_13_23
-- pin: pg14 postgres:14.25-alpine sha256:14078c4aa0db8e2e8492866138cafd796fc39afd5ecb5b1c6f26a912b07529f5 REL_14_25
-- pin: pg15 postgres:15.20-alpine sha256:5cb339462bde5e6b617acedf6c2a3008f3aadc44a3c0507dd22226ee1279aee8 REL_15_20
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestSDLRestoresPartitions/default default#1
> exec
|
| CREATE SCHEMA app;
| CREATE TABLE app."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT measure_city_check CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
| CREATE TABLE app."Measure 2025" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
| CREATE TABLE app."Measure 2025 EU" PARTITION OF app."Measure 2025" FOR VALUES IN ('eu');
| CREATE TABLE app."Measure 2025 Other" PARTITION OF app."Measure 2025" DEFAULT;
| CREATE TABLE app."Measure 2026" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
| CREATE INDEX measure_city ON app."Measure" ("City", "Day");
| CREATE UNIQUE INDEX measure_key ON app."Measure" ("City", "Day", "Region");
| CREATE TABLE app.bounds (a integer NOT NULL, b integer NOT NULL) PARTITION BY RANGE (a, b);
| CREATE TABLE app.bounds_low PARTITION OF app.bounds FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
| CREATE TABLE app.bounds_high PARTITION OF app.bounds FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
| CREATE TABLE app.sharded (id integer) PARTITION BY HASH (id);
| CREATE TABLE app.sharded_0 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 0);
| CREATE TABLE app.sharded_1 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 1);
| CREATE TABLE app.pk (id integer NOT NULL, d date NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d);
| CREATE TABLE app.pk_1 PARTITION OF app.pk FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
| CREATE TABLE app.pk_2 PARTITION OF app.pk DEFAULT;
| CREATE TABLE app.late (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE TABLE app.late_x (id integer NOT NULL, v text NOT NULL, CONSTRAINT late_x_positive CHECK (id > 0));
| ALTER TABLE app.late ATTACH PARTITION app.late_x FOR VALUES IN ('x');
| CREATE INDEX late_x_id ON app.late_x (id);
| ALTER TABLE app.late_x ADD CONSTRAINT late_x_pkey PRIMARY KEY (id);
| CREATE TABLE app.cross_schema (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE SCHEMA other;
| CREATE TABLE other.cross_schema_a PARTITION OF app.cross_schema FOR VALUES IN ('a');
| COMMENT ON TABLE other.cross_schema_a IS 'remote';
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
| omni_sdl_partition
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
: int64 4294967297
: string
| app
: string
| postgres
: null
< row
: int64 4294967298
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| NO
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
: int64 4294967299
: string
| app
: string
| Measure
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
: int64 4294967300
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967302
: string
| app
: string
| late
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
| app
: string
| pk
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
: int64 4294967304
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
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
> commit
< ok

== TestSDLRestoresPartitions/default default#2
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
|
| CREATE SCHEMA IF NOT EXISTS "other";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE TABLE "app"."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT "measure_city_check" CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
|
| CREATE TABLE "app"."Measure 2025" PARTITION OF "app"."Measure" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
|
| CREATE TABLE "app"."Measure 2025 EU" PARTITION OF "app"."Measure 2025" FOR VALUES IN ('eu');
|
| CREATE TABLE "app"."Measure 2025 Other" PARTITION OF "app"."Measure 2025" DEFAULT;
|
| CREATE TABLE "app"."Measure 2026" PARTITION OF "app"."Measure" FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
|
| CREATE INDEX "measure_city" ON ONLY "app"."Measure" ("City", "Day");
|
| CREATE UNIQUE INDEX "measure_key" ON ONLY "app"."Measure" ("City", "Day", "Region");
|
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY "app"."Measure 2025" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2025_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY "app"."Measure 2025" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2025_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON "app"."Measure 2025 EU" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON "app"."Measure 2025 EU" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON "app"."Measure 2025 Other" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON "app"."Measure 2025 Other" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON "app"."Measure 2026" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2026_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2026_City_Day_idx" ON "app"."Measure 2026" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2026_City_Day_idx";
|
| CREATE TABLE "app"."bounds" (
|     "a" integer NOT NULL,
|     "b" integer NOT NULL
| ) PARTITION BY RANGE (a, b);
|
| CREATE TABLE "app"."bounds_low" PARTITION OF "app"."bounds" FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
|
| CREATE TABLE "app"."bounds_high" PARTITION OF "app"."bounds" FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
|
| CREATE TABLE "app"."cross_schema" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "other"."cross_schema_a" PARTITION OF "app"."cross_schema" FOR VALUES IN ('a');
|
| COMMENT ON TABLE "other"."cross_schema_a" IS 'remote';
|
| CREATE TABLE "app"."late" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "app"."late_x" PARTITION OF "app"."late" (
|     CONSTRAINT "late_x_pkey" PRIMARY KEY (id),
|     CONSTRAINT "late_x_positive" CHECK (id > 0)
| ) FOR VALUES IN ('x');
|
| CREATE INDEX "late_x_id" ON "app"."late_x" (id);
|
| CREATE TABLE "app"."pk" (
|     "id" integer NOT NULL,
|     "d" date NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY (id, d)
| ) PARTITION BY RANGE (d);
|
| CREATE TABLE "app"."pk_1" PARTITION OF "app"."pk" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| CREATE TABLE "app"."pk_2" PARTITION OF "app"."pk" DEFAULT;
|
| CREATE TABLE "app"."sharded" (
|     "id" integer
| ) PARTITION BY HASH (id);
|
| CREATE TABLE "app"."sharded_0" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 0);
|
| CREATE TABLE "app"."sharded_1" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 1);
|
|
< ok 0 -

== TestSDLRestoresPartitions/default default#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_sdl_partition_restored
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
: int64 4294967305
: string
| app
: string
| postgres
: null
< row
: int64 4294967306
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
: int64 4294967307
: string
| app
: string
| Measure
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
: int64 4294967308
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967310
: string
| app
: string
| late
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
: int64 4294967311
: string
| app
: string
| pk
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
: int64 4294967312
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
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
> commit
< ok

== TestSDLRestoresPartitions/pg12 pg12#1
> exec
|
| CREATE SCHEMA app;
| CREATE TABLE app."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT measure_city_check CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
| CREATE TABLE app."Measure 2025" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
| CREATE TABLE app."Measure 2025 EU" PARTITION OF app."Measure 2025" FOR VALUES IN ('eu');
| CREATE TABLE app."Measure 2025 Other" PARTITION OF app."Measure 2025" DEFAULT;
| CREATE TABLE app."Measure 2026" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
| CREATE INDEX measure_city ON app."Measure" ("City", "Day");
| CREATE UNIQUE INDEX measure_key ON app."Measure" ("City", "Day", "Region");
| CREATE TABLE app.bounds (a integer NOT NULL, b integer NOT NULL) PARTITION BY RANGE (a, b);
| CREATE TABLE app.bounds_low PARTITION OF app.bounds FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
| CREATE TABLE app.bounds_high PARTITION OF app.bounds FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
| CREATE TABLE app.sharded (id integer) PARTITION BY HASH (id);
| CREATE TABLE app.sharded_0 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 0);
| CREATE TABLE app.sharded_1 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 1);
| CREATE TABLE app.pk (id integer NOT NULL, d date NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d);
| CREATE TABLE app.pk_1 PARTITION OF app.pk FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
| CREATE TABLE app.pk_2 PARTITION OF app.pk DEFAULT;
| CREATE TABLE app.late (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE TABLE app.late_x (id integer NOT NULL, v text NOT NULL, CONSTRAINT late_x_positive CHECK (id > 0));
| ALTER TABLE app.late ATTACH PARTITION app.late_x FOR VALUES IN ('x');
| CREATE INDEX late_x_id ON app.late_x (id);
| ALTER TABLE app.late_x ADD CONSTRAINT late_x_pkey PRIMARY KEY (id);
| CREATE TABLE app.cross_schema (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE SCHEMA other;
| CREATE TABLE other.cross_schema_a PARTITION OF app.cross_schema FOR VALUES IN ('a');
| COMMENT ON TABLE other.cross_schema_a IS 'remote';
|
< ok 0 -
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "NAME"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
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
| 120022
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
: int64 13511
< row
: int64 13512
< row
: int64 13513
< row
: int64 13514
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
: int64 4294967297
: string
| app
: string
| postgres
: null
< row
: int64 4294967298
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| postgres
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| NO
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| 	WHERE pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information') AND pt.tgisinternal = false
| 	ORDER BY pn.nspname, pc.relname, pt.tgname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "trigger_name" "NAME"
< column "trigger_def" "TEXT"
< column "enabled" "CHAR"
< column "trigger_comment" "TEXT"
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
| 	COALESCE('', '') AS delete_columns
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
: int64 4294967299
: string
| app
: string
| Measure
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
: int64 4294967300
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967302
: string
| app
: string
| late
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
| app
: string
| pk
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
: int64 4294967304
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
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
| 		WHERE c.relispartition AND pg_catalog.pg_get_expr(d.adbin, d.adrelid) IS DISTINCT FROM pg_catalog.pg_get_expr(rd.adbin, rd.adrelid)) AS x(relid, kind, attnum, alter)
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	CASE WHEN c.collprovider = 'i' THEN c.collcollate END AS locale,
| 	c.collisdeterministic AS deterministic,
| 	NULL AS rules,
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
< column "lc_collate" "NAME"
< column "lc_ctype" "NAME"
< column "locale" "NAME"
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
| 	NULL AS multirange_name,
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
> commit
< ok

== TestSDLRestoresPartitions/pg12 pg12#2
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
|
| CREATE SCHEMA IF NOT EXISTS "other";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE TABLE "app"."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT "measure_city_check" CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
|
| CREATE TABLE "app"."Measure 2025" PARTITION OF "app"."Measure" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
|
| CREATE TABLE "app"."Measure 2025 EU" PARTITION OF "app"."Measure 2025" FOR VALUES IN ('eu');
|
| CREATE TABLE "app"."Measure 2025 Other" PARTITION OF "app"."Measure 2025" DEFAULT;
|
| CREATE TABLE "app"."Measure 2026" PARTITION OF "app"."Measure" FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
|
| CREATE INDEX "measure_city" ON ONLY "app"."Measure" ("City", "Day");
|
| CREATE UNIQUE INDEX "measure_key" ON ONLY "app"."Measure" ("City", "Day", "Region");
|
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY "app"."Measure 2025" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2025_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY "app"."Measure 2025" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2025_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON "app"."Measure 2025 EU" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON "app"."Measure 2025 EU" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON "app"."Measure 2025 Other" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON "app"."Measure 2025 Other" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON "app"."Measure 2026" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2026_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2026_City_Day_idx" ON "app"."Measure 2026" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2026_City_Day_idx";
|
| CREATE TABLE "app"."bounds" (
|     "a" integer NOT NULL,
|     "b" integer NOT NULL
| ) PARTITION BY RANGE (a, b);
|
| CREATE TABLE "app"."bounds_low" PARTITION OF "app"."bounds" FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
|
| CREATE TABLE "app"."bounds_high" PARTITION OF "app"."bounds" FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
|
| CREATE TABLE "app"."cross_schema" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "other"."cross_schema_a" PARTITION OF "app"."cross_schema" FOR VALUES IN ('a');
|
| COMMENT ON TABLE "other"."cross_schema_a" IS 'remote';
|
| CREATE TABLE "app"."late" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "app"."late_x" PARTITION OF "app"."late" (
|     CONSTRAINT "late_x_pkey" PRIMARY KEY (id),
|     CONSTRAINT "late_x_positive" CHECK (id > 0)
| ) FOR VALUES IN ('x');
|
| CREATE INDEX "late_x_id" ON "app"."late_x" (id);
|
| CREATE TABLE "app"."pk" (
|     "id" integer NOT NULL,
|     "d" date NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY (id, d)
| ) PARTITION BY RANGE (d);
|
| CREATE TABLE "app"."pk_1" PARTITION OF "app"."pk" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| CREATE TABLE "app"."pk_2" PARTITION OF "app"."pk" DEFAULT;
|
| CREATE TABLE "app"."sharded" (
|     "id" integer
| ) PARTITION BY HASH (id);
|
| CREATE TABLE "app"."sharded_0" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 0);
|
| CREATE TABLE "app"."sharded_1" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 1);
|
|
< ok 0 -

== TestSDLRestoresPartitions/pg12 pg12#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "NAME"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_sdl_partition_restored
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
| 120022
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
: int64 13511
< row
: int64 13512
< row
: int64 13513
< row
: int64 13514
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
: int64 4294967305
: string
| app
: string
| postgres
: null
< row
: int64 4294967306
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| postgres
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| 	WHERE pn.nspname NOT IN ('_timescaledb_cache','_timescaledb_catalog','_timescaledb_config','_timescaledb_internal','citus','citus_internal','columnar','columnar_internal','cron','information_schema','partman','pg_bitmapindex','pg_catalog','pg_toast','rw_catalog','squeeze','timescaledb_experimental','timescaledb_information') AND pt.tgisinternal = false
| 	ORDER BY pn.nspname, pc.relname, pt.tgname;
< result
< column "oid" "OID"
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "trigger_name" "NAME"
< column "trigger_def" "TEXT"
< column "enabled" "CHAR"
< column "trigger_comment" "TEXT"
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
| 	COALESCE('', '') AS delete_columns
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
: int64 4294967307
: string
| app
: string
| Measure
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
: int64 4294967308
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967310
: string
| app
: string
| late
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
: int64 4294967311
: string
| app
: string
| pk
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
: int64 4294967312
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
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
| 		WHERE c.relispartition AND pg_catalog.pg_get_expr(d.adbin, d.adrelid) IS DISTINCT FROM pg_catalog.pg_get_expr(rd.adbin, rd.adrelid)) AS x(relid, kind, attnum, alter)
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	CASE WHEN c.collprovider = 'i' THEN c.collcollate END AS locale,
| 	c.collisdeterministic AS deterministic,
| 	NULL AS rules,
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
< column "lc_collate" "NAME"
< column "lc_ctype" "NAME"
< column "locale" "NAME"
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
| 	NULL AS multirange_name,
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
> commit
< ok

== TestSDLRestoresPartitions/pg13 pg13#1
> exec
|
| CREATE SCHEMA app;
| CREATE TABLE app."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT measure_city_check CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
| CREATE TABLE app."Measure 2025" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
| CREATE TABLE app."Measure 2025 EU" PARTITION OF app."Measure 2025" FOR VALUES IN ('eu');
| CREATE TABLE app."Measure 2025 Other" PARTITION OF app."Measure 2025" DEFAULT;
| CREATE TABLE app."Measure 2026" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
| CREATE INDEX measure_city ON app."Measure" ("City", "Day");
| CREATE UNIQUE INDEX measure_key ON app."Measure" ("City", "Day", "Region");
| CREATE TABLE app.bounds (a integer NOT NULL, b integer NOT NULL) PARTITION BY RANGE (a, b);
| CREATE TABLE app.bounds_low PARTITION OF app.bounds FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
| CREATE TABLE app.bounds_high PARTITION OF app.bounds FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
| CREATE TABLE app.sharded (id integer) PARTITION BY HASH (id);
| CREATE TABLE app.sharded_0 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 0);
| CREATE TABLE app.sharded_1 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 1);
| CREATE TABLE app.pk (id integer NOT NULL, d date NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d);
| CREATE TABLE app.pk_1 PARTITION OF app.pk FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
| CREATE TABLE app.pk_2 PARTITION OF app.pk DEFAULT;
| CREATE TABLE app.late (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE TABLE app.late_x (id integer NOT NULL, v text NOT NULL, CONSTRAINT late_x_positive CHECK (id > 0));
| ALTER TABLE app.late ATTACH PARTITION app.late_x FOR VALUES IN ('x');
| CREATE INDEX late_x_id ON app.late_x (id);
| ALTER TABLE app.late_x ADD CONSTRAINT late_x_pkey PRIMARY KEY (id);
| CREATE TABLE app.cross_schema (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE SCHEMA other;
| CREATE TABLE other.cross_schema_a PARTITION OF app.cross_schema FOR VALUES IN ('a');
| COMMENT ON TABLE other.cross_schema_a IS 'remote';
|
< ok 0 -
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "NAME"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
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
| 130023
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
: int64 13516
< row
: int64 13517
< row
: int64 13518
< row
: int64 13519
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
: int64 4294967297
: string
| app
: string
| postgres
: null
< row
: int64 4294967298
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| postgres
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| NO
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
| 	COALESCE('', '') AS delete_columns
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
: int64 4294967299
: string
| app
: string
| Measure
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
: int64 4294967300
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967302
: string
| app
: string
| late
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
| app
: string
| pk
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
: int64 4294967304
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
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
| 		WHERE t.tgparentid <> 0 AND NOT t.tgisinternal AND t.tgenabled <> o.tgenabled) AS x(relid, kind, attnum, alter)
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	CASE WHEN c.collprovider = 'i' THEN c.collcollate END AS locale,
| 	c.collisdeterministic AS deterministic,
| 	NULL AS rules,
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
< column "lc_collate" "NAME"
< column "lc_ctype" "NAME"
< column "locale" "NAME"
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
| 	NULL AS multirange_name,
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
> commit
< ok

== TestSDLRestoresPartitions/pg13 pg13#2
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
|
| CREATE SCHEMA IF NOT EXISTS "other";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE TABLE "app"."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT "measure_city_check" CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
|
| CREATE TABLE "app"."Measure 2025" PARTITION OF "app"."Measure" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
|
| CREATE TABLE "app"."Measure 2025 EU" PARTITION OF "app"."Measure 2025" FOR VALUES IN ('eu');
|
| CREATE TABLE "app"."Measure 2025 Other" PARTITION OF "app"."Measure 2025" DEFAULT;
|
| CREATE TABLE "app"."Measure 2026" PARTITION OF "app"."Measure" FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
|
| CREATE INDEX "measure_city" ON ONLY "app"."Measure" ("City", "Day");
|
| CREATE UNIQUE INDEX "measure_key" ON ONLY "app"."Measure" ("City", "Day", "Region");
|
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY "app"."Measure 2025" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2025_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY "app"."Measure 2025" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2025_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON "app"."Measure 2025 EU" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON "app"."Measure 2025 EU" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON "app"."Measure 2025 Other" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON "app"."Measure 2025 Other" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON "app"."Measure 2026" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2026_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2026_City_Day_idx" ON "app"."Measure 2026" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2026_City_Day_idx";
|
| CREATE TABLE "app"."bounds" (
|     "a" integer NOT NULL,
|     "b" integer NOT NULL
| ) PARTITION BY RANGE (a, b);
|
| CREATE TABLE "app"."bounds_low" PARTITION OF "app"."bounds" FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
|
| CREATE TABLE "app"."bounds_high" PARTITION OF "app"."bounds" FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
|
| CREATE TABLE "app"."cross_schema" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "other"."cross_schema_a" PARTITION OF "app"."cross_schema" FOR VALUES IN ('a');
|
| COMMENT ON TABLE "other"."cross_schema_a" IS 'remote';
|
| CREATE TABLE "app"."late" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "app"."late_x" PARTITION OF "app"."late" (
|     CONSTRAINT "late_x_pkey" PRIMARY KEY (id),
|     CONSTRAINT "late_x_positive" CHECK (id > 0)
| ) FOR VALUES IN ('x');
|
| CREATE INDEX "late_x_id" ON "app"."late_x" (id);
|
| CREATE TABLE "app"."pk" (
|     "id" integer NOT NULL,
|     "d" date NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY (id, d)
| ) PARTITION BY RANGE (d);
|
| CREATE TABLE "app"."pk_1" PARTITION OF "app"."pk" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| CREATE TABLE "app"."pk_2" PARTITION OF "app"."pk" DEFAULT;
|
| CREATE TABLE "app"."sharded" (
|     "id" integer
| ) PARTITION BY HASH (id);
|
| CREATE TABLE "app"."sharded_0" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 0);
|
| CREATE TABLE "app"."sharded_1" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 1);
|
|
< ok 0 -

== TestSDLRestoresPartitions/pg13 pg13#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "NAME"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_sdl_partition_restored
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
| 130023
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
: int64 13516
< row
: int64 13517
< row
: int64 13518
< row
: int64 13519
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
: int64 4294967305
: string
| app
: string
| postgres
: null
< row
: int64 4294967306
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| postgres
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
| 	COALESCE('', '') AS delete_columns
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
: int64 4294967307
: string
| app
: string
| Measure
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
: int64 4294967308
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967310
: string
| app
: string
| late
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
: int64 4294967311
: string
| app
: string
| pk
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
: int64 4294967312
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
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
| 		WHERE t.tgparentid <> 0 AND NOT t.tgisinternal AND t.tgenabled <> o.tgenabled) AS x(relid, kind, attnum, alter)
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	CASE WHEN c.collprovider = 'i' THEN c.collcollate END AS locale,
| 	c.collisdeterministic AS deterministic,
| 	NULL AS rules,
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
< column "lc_collate" "NAME"
< column "lc_ctype" "NAME"
< column "locale" "NAME"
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
| 	NULL AS multirange_name,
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
> commit
< ok

== TestSDLRestoresPartitions/pg14 pg14#1
> exec
|
| CREATE SCHEMA app;
| CREATE TABLE app."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT measure_city_check CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
| CREATE TABLE app."Measure 2025" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
| CREATE TABLE app."Measure 2025 EU" PARTITION OF app."Measure 2025" FOR VALUES IN ('eu');
| CREATE TABLE app."Measure 2025 Other" PARTITION OF app."Measure 2025" DEFAULT;
| CREATE TABLE app."Measure 2026" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
| CREATE INDEX measure_city ON app."Measure" ("City", "Day");
| CREATE UNIQUE INDEX measure_key ON app."Measure" ("City", "Day", "Region");
| CREATE TABLE app.bounds (a integer NOT NULL, b integer NOT NULL) PARTITION BY RANGE (a, b);
| CREATE TABLE app.bounds_low PARTITION OF app.bounds FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
| CREATE TABLE app.bounds_high PARTITION OF app.bounds FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
| CREATE TABLE app.sharded (id integer) PARTITION BY HASH (id);
| CREATE TABLE app.sharded_0 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 0);
| CREATE TABLE app.sharded_1 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 1);
| CREATE TABLE app.pk (id integer NOT NULL, d date NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d);
| CREATE TABLE app.pk_1 PARTITION OF app.pk FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
| CREATE TABLE app.pk_2 PARTITION OF app.pk DEFAULT;
| CREATE TABLE app.late (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE TABLE app.late_x (id integer NOT NULL, v text NOT NULL, CONSTRAINT late_x_positive CHECK (id > 0));
| ALTER TABLE app.late ATTACH PARTITION app.late_x FOR VALUES IN ('x');
| CREATE INDEX late_x_id ON app.late_x (id);
| ALTER TABLE app.late_x ADD CONSTRAINT late_x_pkey PRIMARY KEY (id);
| CREATE TABLE app.cross_schema (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE SCHEMA other;
| CREATE TABLE other.cross_schema_a PARTITION OF app.cross_schema FOR VALUES IN ('a');
| COMMENT ON TABLE other.cross_schema_a IS 'remote';
|
< ok 0 -
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "NAME"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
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
| 140025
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
: int64 13865
< row
: int64 13866
< row
: int64 13867
< row
: int64 13868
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
: int64 4294967297
: string
| app
: string
| postgres
: null
< row
: int64 4294967298
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| postgres
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| NO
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
| 	COALESCE('', '') AS delete_columns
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
: int64 4294967299
: string
| app
: string
| Measure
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
: int64 4294967300
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967302
: string
| app
: string
| late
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
| app
: string
| pk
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
: int64 4294967304
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	CASE WHEN c.collprovider = 'i' THEN c.collcollate END AS locale,
| 	c.collisdeterministic AS deterministic,
| 	NULL AS rules,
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
< column "lc_collate" "NAME"
< column "lc_ctype" "NAME"
< column "locale" "NAME"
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
> commit
< ok

== TestSDLRestoresPartitions/pg14 pg14#2
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
|
| CREATE SCHEMA IF NOT EXISTS "other";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE TABLE "app"."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT "measure_city_check" CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
|
| CREATE TABLE "app"."Measure 2025" PARTITION OF "app"."Measure" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
|
| CREATE TABLE "app"."Measure 2025 EU" PARTITION OF "app"."Measure 2025" FOR VALUES IN ('eu');
|
| CREATE TABLE "app"."Measure 2025 Other" PARTITION OF "app"."Measure 2025" DEFAULT;
|
| CREATE TABLE "app"."Measure 2026" PARTITION OF "app"."Measure" FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
|
| CREATE INDEX "measure_city" ON ONLY "app"."Measure" ("City", "Day");
|
| CREATE UNIQUE INDEX "measure_key" ON ONLY "app"."Measure" ("City", "Day", "Region");
|
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY "app"."Measure 2025" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2025_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY "app"."Measure 2025" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2025_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON "app"."Measure 2025 EU" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON "app"."Measure 2025 EU" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON "app"."Measure 2025 Other" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON "app"."Measure 2025 Other" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON "app"."Measure 2026" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2026_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2026_City_Day_idx" ON "app"."Measure 2026" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2026_City_Day_idx";
|
| CREATE TABLE "app"."bounds" (
|     "a" integer NOT NULL,
|     "b" integer NOT NULL
| ) PARTITION BY RANGE (a, b);
|
| CREATE TABLE "app"."bounds_low" PARTITION OF "app"."bounds" FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
|
| CREATE TABLE "app"."bounds_high" PARTITION OF "app"."bounds" FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
|
| CREATE TABLE "app"."cross_schema" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "other"."cross_schema_a" PARTITION OF "app"."cross_schema" FOR VALUES IN ('a');
|
| COMMENT ON TABLE "other"."cross_schema_a" IS 'remote';
|
| CREATE TABLE "app"."late" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "app"."late_x" PARTITION OF "app"."late" (
|     CONSTRAINT "late_x_pkey" PRIMARY KEY (id),
|     CONSTRAINT "late_x_positive" CHECK (id > 0)
| ) FOR VALUES IN ('x');
|
| CREATE INDEX "late_x_id" ON "app"."late_x" (id);
|
| CREATE TABLE "app"."pk" (
|     "id" integer NOT NULL,
|     "d" date NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY (id, d)
| ) PARTITION BY RANGE (d);
|
| CREATE TABLE "app"."pk_1" PARTITION OF "app"."pk" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| CREATE TABLE "app"."pk_2" PARTITION OF "app"."pk" DEFAULT;
|
| CREATE TABLE "app"."sharded" (
|     "id" integer
| ) PARTITION BY HASH (id);
|
| CREATE TABLE "app"."sharded_0" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 0);
|
| CREATE TABLE "app"."sharded_1" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 1);
|
|
< ok 0 -

== TestSDLRestoresPartitions/pg14 pg14#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "NAME"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_sdl_partition_restored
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
| 140025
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
: int64 13865
< row
: int64 13866
< row
: int64 13867
< row
: int64 13868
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
: int64 4294967305
: string
| app
: string
| postgres
: null
< row
: int64 4294967306
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| postgres
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
| 	COALESCE('', '') AS delete_columns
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
: int64 4294967307
: string
| app
: string
| Measure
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
: int64 4294967308
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967310
: string
| app
: string
| late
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
: int64 4294967311
: string
| app
: string
| pk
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
: int64 4294967312
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	CASE WHEN c.collprovider = 'i' THEN c.collcollate END AS locale,
| 	c.collisdeterministic AS deterministic,
| 	NULL AS rules,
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
< column "lc_collate" "NAME"
< column "lc_ctype" "NAME"
< column "locale" "NAME"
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
> commit
< ok

== TestSDLRestoresPartitions/pg15 pg15#1
> exec
|
| CREATE SCHEMA app;
| CREATE TABLE app."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT measure_city_check CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
| CREATE TABLE app."Measure 2025" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
| CREATE TABLE app."Measure 2025 EU" PARTITION OF app."Measure 2025" FOR VALUES IN ('eu');
| CREATE TABLE app."Measure 2025 Other" PARTITION OF app."Measure 2025" DEFAULT;
| CREATE TABLE app."Measure 2026" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
| CREATE INDEX measure_city ON app."Measure" ("City", "Day");
| CREATE UNIQUE INDEX measure_key ON app."Measure" ("City", "Day", "Region");
| CREATE TABLE app.bounds (a integer NOT NULL, b integer NOT NULL) PARTITION BY RANGE (a, b);
| CREATE TABLE app.bounds_low PARTITION OF app.bounds FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
| CREATE TABLE app.bounds_high PARTITION OF app.bounds FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
| CREATE TABLE app.sharded (id integer) PARTITION BY HASH (id);
| CREATE TABLE app.sharded_0 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 0);
| CREATE TABLE app.sharded_1 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 1);
| CREATE TABLE app.pk (id integer NOT NULL, d date NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d);
| CREATE TABLE app.pk_1 PARTITION OF app.pk FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
| CREATE TABLE app.pk_2 PARTITION OF app.pk DEFAULT;
| CREATE TABLE app.late (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE TABLE app.late_x (id integer NOT NULL, v text NOT NULL, CONSTRAINT late_x_positive CHECK (id > 0));
| ALTER TABLE app.late ATTACH PARTITION app.late_x FOR VALUES IN ('x');
| CREATE INDEX late_x_id ON app.late_x (id);
| ALTER TABLE app.late_x ADD CONSTRAINT late_x_pkey PRIMARY KEY (id);
| CREATE TABLE app.cross_schema (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE SCHEMA other;
| CREATE TABLE other.cross_schema_a PARTITION OF app.cross_schema FOR VALUES IN ('a');
| COMMENT ON TABLE other.cross_schema_a IS 'remote';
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
| omni_sdl_partition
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
| 150020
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
: int64 13660
< row
: int64 13661
< row
: int64 13662
< row
: int64 13663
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
: int64 4294967297
: string
| app
: string
| postgres
: null
< row
: int64 4294967298
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| NO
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
: int64 4294967299
: string
| app
: string
| Measure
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
: int64 4294967300
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967302
: string
| app
: string
| late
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
| app
: string
| pk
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
: int64 4294967304
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	c.colliculocale AS locale,
| 	c.collisdeterministic AS deterministic,
| 	NULL AS rules,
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
> commit
< ok

== TestSDLRestoresPartitions/pg15 pg15#2
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
|
| CREATE SCHEMA IF NOT EXISTS "other";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE TABLE "app"."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT "measure_city_check" CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
|
| CREATE TABLE "app"."Measure 2025" PARTITION OF "app"."Measure" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
|
| CREATE TABLE "app"."Measure 2025 EU" PARTITION OF "app"."Measure 2025" FOR VALUES IN ('eu');
|
| CREATE TABLE "app"."Measure 2025 Other" PARTITION OF "app"."Measure 2025" DEFAULT;
|
| CREATE TABLE "app"."Measure 2026" PARTITION OF "app"."Measure" FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
|
| CREATE INDEX "measure_city" ON ONLY "app"."Measure" ("City", "Day");
|
| CREATE UNIQUE INDEX "measure_key" ON ONLY "app"."Measure" ("City", "Day", "Region");
|
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY "app"."Measure 2025" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2025_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY "app"."Measure 2025" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2025_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON "app"."Measure 2025 EU" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON "app"."Measure 2025 EU" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON "app"."Measure 2025 Other" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON "app"."Measure 2025 Other" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON "app"."Measure 2026" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2026_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2026_City_Day_idx" ON "app"."Measure 2026" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2026_City_Day_idx";
|
| CREATE TABLE "app"."bounds" (
|     "a" integer NOT NULL,
|     "b" integer NOT NULL
| ) PARTITION BY RANGE (a, b);
|
| CREATE TABLE "app"."bounds_low" PARTITION OF "app"."bounds" FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
|
| CREATE TABLE "app"."bounds_high" PARTITION OF "app"."bounds" FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
|
| CREATE TABLE "app"."cross_schema" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "other"."cross_schema_a" PARTITION OF "app"."cross_schema" FOR VALUES IN ('a');
|
| COMMENT ON TABLE "other"."cross_schema_a" IS 'remote';
|
| CREATE TABLE "app"."late" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "app"."late_x" PARTITION OF "app"."late" (
|     CONSTRAINT "late_x_pkey" PRIMARY KEY (id),
|     CONSTRAINT "late_x_positive" CHECK (id > 0)
| ) FOR VALUES IN ('x');
|
| CREATE INDEX "late_x_id" ON "app"."late_x" (id);
|
| CREATE TABLE "app"."pk" (
|     "id" integer NOT NULL,
|     "d" date NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY (id, d)
| ) PARTITION BY RANGE (d);
|
| CREATE TABLE "app"."pk_1" PARTITION OF "app"."pk" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| CREATE TABLE "app"."pk_2" PARTITION OF "app"."pk" DEFAULT;
|
| CREATE TABLE "app"."sharded" (
|     "id" integer
| ) PARTITION BY HASH (id);
|
| CREATE TABLE "app"."sharded_0" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 0);
|
| CREATE TABLE "app"."sharded_1" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 1);
|
|
< ok 0 -

== TestSDLRestoresPartitions/pg15 pg15#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_sdl_partition_restored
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
| 150020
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
: int64 13660
< row
: int64 13661
< row
: int64 13662
< row
: int64 13663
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
: int64 4294967305
: string
| app
: string
| postgres
: null
< row
: int64 4294967306
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
: int64 4294967307
: string
| app
: string
| Measure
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
: int64 4294967308
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967310
: string
| app
: string
| late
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
: int64 4294967311
: string
| app
: string
| pk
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
: int64 4294967312
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	c.colliculocale AS locale,
| 	c.collisdeterministic AS deterministic,
| 	NULL AS rules,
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
> commit
< ok

== TestSDLRestoresPartitions/pg16 pg16#1
> exec
|
| CREATE SCHEMA app;
| CREATE TABLE app."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT measure_city_check CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
| CREATE TABLE app."Measure 2025" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
| CREATE TABLE app."Measure 2025 EU" PARTITION OF app."Measure 2025" FOR VALUES IN ('eu');
| CREATE TABLE app."Measure 2025 Other" PARTITION OF app."Measure 2025" DEFAULT;
| CREATE TABLE app."Measure 2026" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
| CREATE INDEX measure_city ON app."Measure" ("City", "Day");
| CREATE UNIQUE INDEX measure_key ON app."Measure" ("City", "Day", "Region");
| CREATE TABLE app.bounds (a integer NOT NULL, b integer NOT NULL) PARTITION BY RANGE (a, b);
| CREATE TABLE app.bounds_low PARTITION OF app.bounds FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
| CREATE TABLE app.bounds_high PARTITION OF app.bounds FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
| CREATE TABLE app.sharded (id integer) PARTITION BY HASH (id);
| CREATE TABLE app.sharded_0 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 0);
| CREATE TABLE app.sharded_1 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 1);
| CREATE TABLE app.pk (id integer NOT NULL, d date NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d);
| CREATE TABLE app.pk_1 PARTITION OF app.pk FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
| CREATE TABLE app.pk_2 PARTITION OF app.pk DEFAULT;
| CREATE TABLE app.late (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE TABLE app.late_x (id integer NOT NULL, v text NOT NULL, CONSTRAINT late_x_positive CHECK (id > 0));
| ALTER TABLE app.late ATTACH PARTITION app.late_x FOR VALUES IN ('x');
| CREATE INDEX late_x_id ON app.late_x (id);
| ALTER TABLE app.late_x ADD CONSTRAINT late_x_pkey PRIMARY KEY (id);
| CREATE TABLE app.cross_schema (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE SCHEMA other;
| CREATE TABLE other.cross_schema_a PARTITION OF app.cross_schema FOR VALUES IN ('a');
| COMMENT ON TABLE other.cross_schema_a IS 'remote';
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
| omni_sdl_partition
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
| 160016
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
: int64 13663
< row
: int64 13664
< row
: int64 13665
< row
: int64 13666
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
: int64 4294967297
: string
| app
: string
| postgres
: null
< row
: int64 4294967298
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| NO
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
: int64 4294967299
: string
| app
: string
| Measure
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
: int64 4294967300
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967302
: string
| app
: string
| late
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
| app
: string
| pk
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
: int64 4294967304
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	c.colliculocale AS locale,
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
> commit
< ok

== TestSDLRestoresPartitions/pg16 pg16#2
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
|
| CREATE SCHEMA IF NOT EXISTS "other";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE TABLE "app"."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT "measure_city_check" CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
|
| CREATE TABLE "app"."Measure 2025" PARTITION OF "app"."Measure" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
|
| CREATE TABLE "app"."Measure 2025 EU" PARTITION OF "app"."Measure 2025" FOR VALUES IN ('eu');
|
| CREATE TABLE "app"."Measure 2025 Other" PARTITION OF "app"."Measure 2025" DEFAULT;
|
| CREATE TABLE "app"."Measure 2026" PARTITION OF "app"."Measure" FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
|
| CREATE INDEX "measure_city" ON ONLY "app"."Measure" ("City", "Day");
|
| CREATE UNIQUE INDEX "measure_key" ON ONLY "app"."Measure" ("City", "Day", "Region");
|
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY "app"."Measure 2025" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2025_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY "app"."Measure 2025" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2025_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON "app"."Measure 2025 EU" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON "app"."Measure 2025 EU" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON "app"."Measure 2025 Other" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON "app"."Measure 2025 Other" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON "app"."Measure 2026" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2026_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2026_City_Day_idx" ON "app"."Measure 2026" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2026_City_Day_idx";
|
| CREATE TABLE "app"."bounds" (
|     "a" integer NOT NULL,
|     "b" integer NOT NULL
| ) PARTITION BY RANGE (a, b);
|
| CREATE TABLE "app"."bounds_low" PARTITION OF "app"."bounds" FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
|
| CREATE TABLE "app"."bounds_high" PARTITION OF "app"."bounds" FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
|
| CREATE TABLE "app"."cross_schema" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "other"."cross_schema_a" PARTITION OF "app"."cross_schema" FOR VALUES IN ('a');
|
| COMMENT ON TABLE "other"."cross_schema_a" IS 'remote';
|
| CREATE TABLE "app"."late" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "app"."late_x" PARTITION OF "app"."late" (
|     CONSTRAINT "late_x_pkey" PRIMARY KEY (id),
|     CONSTRAINT "late_x_positive" CHECK (id > 0)
| ) FOR VALUES IN ('x');
|
| CREATE INDEX "late_x_id" ON "app"."late_x" (id);
|
| CREATE TABLE "app"."pk" (
|     "id" integer NOT NULL,
|     "d" date NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY (id, d)
| ) PARTITION BY RANGE (d);
|
| CREATE TABLE "app"."pk_1" PARTITION OF "app"."pk" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| CREATE TABLE "app"."pk_2" PARTITION OF "app"."pk" DEFAULT;
|
| CREATE TABLE "app"."sharded" (
|     "id" integer
| ) PARTITION BY HASH (id);
|
| CREATE TABLE "app"."sharded_0" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 0);
|
| CREATE TABLE "app"."sharded_1" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 1);
|
|
< ok 0 -

== TestSDLRestoresPartitions/pg16 pg16#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_sdl_partition_restored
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
| 160016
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
: int64 13663
< row
: int64 13664
< row
: int64 13665
< row
: int64 13666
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
: int64 4294967305
: string
| app
: string
| postgres
: null
< row
: int64 4294967306
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
: int64 4294967307
: string
| app
: string
| Measure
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
: int64 4294967308
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967310
: string
| app
: string
| late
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
: int64 4294967311
: string
| app
: string
| pk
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
: int64 4294967312
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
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
> query
|
| SELECT
| 	c.oid,
| 	n.nspname AS collation_schema,
| 	c.collname AS collation_name,
| 	c.collprovider AS provider,
| 	c.collcollate AS lc_collate,
| 	c.collctype AS lc_ctype,
| 	c.colliculocale AS locale,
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
> commit
< ok

== TestSDLRestoresPartitions/pg18 pg18#1
> exec
|
| CREATE SCHEMA app;
| CREATE TABLE app."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT measure_city_check CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
| CREATE TABLE app."Measure 2025" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
| CREATE TABLE app."Measure 2025 EU" PARTITION OF app."Measure 2025" FOR VALUES IN ('eu');
| CREATE TABLE app."Measure 2025 Other" PARTITION OF app."Measure 2025" DEFAULT;
| CREATE TABLE app."Measure 2026" PARTITION OF app."Measure"
|     FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
| CREATE INDEX measure_city ON app."Measure" ("City", "Day");
| CREATE UNIQUE INDEX measure_key ON app."Measure" ("City", "Day", "Region");
| CREATE TABLE app.bounds (a integer NOT NULL, b integer NOT NULL) PARTITION BY RANGE (a, b);
| CREATE TABLE app.bounds_low PARTITION OF app.bounds FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
| CREATE TABLE app.bounds_high PARTITION OF app.bounds FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
| CREATE TABLE app.sharded (id integer) PARTITION BY HASH (id);
| CREATE TABLE app.sharded_0 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 0);
| CREATE TABLE app.sharded_1 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 1);
| CREATE TABLE app.pk (id integer NOT NULL, d date NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d);
| CREATE TABLE app.pk_1 PARTITION OF app.pk FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
| CREATE TABLE app.pk_2 PARTITION OF app.pk DEFAULT;
| CREATE TABLE app.late (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE TABLE app.late_x (id integer NOT NULL, v text NOT NULL, CONSTRAINT late_x_positive CHECK (id > 0));
| ALTER TABLE app.late ATTACH PARTITION app.late_x FOR VALUES IN ('x');
| CREATE INDEX late_x_id ON app.late_x (id);
| ALTER TABLE app.late_x ADD CONSTRAINT late_x_pkey PRIMARY KEY (id);
| CREATE TABLE app.cross_schema (id integer NOT NULL, v text) PARTITION BY LIST (v);
| CREATE SCHEMA other;
| CREATE TABLE other.cross_schema_a PARTITION OF app.cross_schema FOR VALUES IN ('a');
| COMMENT ON TABLE other.cross_schema_a IS 'remote';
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
| omni_sdl_partition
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
: int64 4294967297
: string
| app
: string
| postgres
: null
< row
: int64 4294967298
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| NO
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
| app
: string
| Measure
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| Measure
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| Measure
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| Measure 2025
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 EU
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 EU
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 Other
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 Other
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2026
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2026
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2026
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| bounds
: string
| a
: string
| bounds_a_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| bounds
: string
| b
: string
| bounds_b_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| bounds_high
: string
| a
: string
| bounds_a_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| bounds_high
: string
| b
: string
| bounds_b_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| bounds_low
: string
| a
: string
| bounds_a_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| bounds_low
: string
| b
: string
| bounds_b_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| cross_schema
: string
| id
: string
| cross_schema_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| late
: string
| id
: string
| late_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| late_x
: string
| id
: string
| late_x_id_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| late_x
: string
| v
: string
| late_x_v_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| pk
: string
| id
: string
| pk_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| pk
: string
| d
: string
| pk_d_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| pk_1
: string
| id
: string
| pk_id_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| pk_1
: string
| d
: string
| pk_d_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| pk_2
: string
| id
: string
| pk_id_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| pk_2
: string
| d
: string
| pk_d_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| other
: string
| cross_schema_a
: string
| id
: string
| cross_schema_id_not_null
: bool false
: bool false
: bool false
: bool true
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
: int64 4294967299
: string
| app
: string
| Measure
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
: int64 4294967300
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967302
: string
| app
: string
| late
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
| app
: string
| pk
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
: int64 4294967304
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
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
> commit
< ok

== TestSDLRestoresPartitions/pg18 pg18#2
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
|
| CREATE SCHEMA IF NOT EXISTS "other";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE TABLE "app"."Measure" (
|     "City" integer NOT NULL,
|     "Day" date NOT NULL,
|     "Region" text NOT NULL,
|     CONSTRAINT "measure_city_check" CHECK ("City" > 0)
| ) PARTITION BY RANGE ("Day");
|
| CREATE TABLE "app"."Measure 2025" PARTITION OF "app"."Measure" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
|
| CREATE TABLE "app"."Measure 2025 EU" PARTITION OF "app"."Measure 2025" FOR VALUES IN ('eu');
|
| CREATE TABLE "app"."Measure 2025 Other" PARTITION OF "app"."Measure 2025" DEFAULT;
|
| CREATE TABLE "app"."Measure 2026" PARTITION OF "app"."Measure" FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
|
| CREATE INDEX "measure_city" ON ONLY "app"."Measure" ("City", "Day");
|
| CREATE UNIQUE INDEX "measure_key" ON ONLY "app"."Measure" ("City", "Day", "Region");
|
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY "app"."Measure 2025" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2025_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY "app"."Measure 2025" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2025_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON "app"."Measure 2025 EU" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON "app"."Measure 2025 EU" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 EU_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON "app"."Measure 2025 Other" ("City", "Day", "Region");
|
| ALTER INDEX "app"."Measure 2025_City_Day_Region_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON "app"."Measure 2025 Other" ("City", "Day");
|
| ALTER INDEX "app"."Measure 2025_City_Day_idx" ATTACH PARTITION "app"."Measure 2025 Other_City_Day_idx";
|
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON "app"."Measure 2026" ("City", "Day", "Region");
|
| ALTER INDEX "app"."measure_key" ATTACH PARTITION "app"."Measure 2026_City_Day_Region_idx";
|
| CREATE INDEX "Measure 2026_City_Day_idx" ON "app"."Measure 2026" ("City", "Day");
|
| ALTER INDEX "app"."measure_city" ATTACH PARTITION "app"."Measure 2026_City_Day_idx";
|
| CREATE TABLE "app"."bounds" (
|     "a" integer NOT NULL,
|     "b" integer NOT NULL
| ) PARTITION BY RANGE (a, b);
|
| CREATE TABLE "app"."bounds_low" PARTITION OF "app"."bounds" FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
|
| CREATE TABLE "app"."bounds_high" PARTITION OF "app"."bounds" FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
|
| CREATE TABLE "app"."cross_schema" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "other"."cross_schema_a" PARTITION OF "app"."cross_schema" FOR VALUES IN ('a');
|
| COMMENT ON TABLE "other"."cross_schema_a" IS 'remote';
|
| CREATE TABLE "app"."late" (
|     "id" integer NOT NULL,
|     "v" text
| ) PARTITION BY LIST (v);
|
| CREATE TABLE "app"."late_x" PARTITION OF "app"."late" (
|     CONSTRAINT "late_x_pkey" PRIMARY KEY (id),
|     CONSTRAINT "late_x_positive" CHECK (id > 0),
|     "id" NOT NULL,
|     "v" NOT NULL
| ) FOR VALUES IN ('x');
|
| CREATE INDEX "late_x_id" ON "app"."late_x" (id);
|
| CREATE TABLE "app"."pk" (
|     "id" integer NOT NULL,
|     "d" date NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY (id, d)
| ) PARTITION BY RANGE (d);
|
| CREATE TABLE "app"."pk_1" PARTITION OF "app"."pk" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| CREATE TABLE "app"."pk_2" PARTITION OF "app"."pk" DEFAULT;
|
| CREATE TABLE "app"."sharded" (
|     "id" integer
| ) PARTITION BY HASH (id);
|
| CREATE TABLE "app"."sharded_0" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 0);
|
| CREATE TABLE "app"."sharded_1" PARTITION OF "app"."sharded" FOR VALUES WITH (modulus 2, remainder 1);
|
|
< ok 0 -

== TestSDLRestoresPartitions/pg18 pg18#3
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_sdl_partition
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_sdl_partition_restored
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
: int64 4294967305
: string
| app
: string
| postgres
: null
< row
: int64 4294967306
: string
| other
: string
| postgres
: null
< row
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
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
| app
: string
| Measure
: string
| City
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
| app
: string
| Measure
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure
: string
| Region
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
| NO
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
| app
: string
| Measure 2025
: string
| City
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
| app
: string
| Measure 2025
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 EU
: string
| City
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
| app
: string
| Measure 2025 EU
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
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
| NO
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
| app
: string
| Measure 2025 Other
: string
| City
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
| app
: string
| Measure 2025 Other
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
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
| NO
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
| app
: string
| Measure 2026
: string
| City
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
| app
: string
| Measure 2026
: string
| Day
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Region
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
| NO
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
| app
: string
| bounds
: string
| a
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
| app
: string
| bounds
: string
| b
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
| app
: string
| bounds_high
: string
| a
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
| app
: string
| bounds_high
: string
| b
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
| app
: string
| bounds_low
: string
| a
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
| app
: string
| bounds_low
: string
| b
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
| app
: string
| cross_schema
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
| app
: string
| cross_schema
: string
| v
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
| app
: string
| late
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
| app
: string
| late
: string
| v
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
| app
: string
| late_x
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
| app
: string
| late_x
: string
| v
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
| NO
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
| app
: string
| pk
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
| app
: string
| pk
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_1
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
| app
: string
| pk_1
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| pk_2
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
| app
: string
| pk_2
: string
| d
: string
| date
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
| NO
: null
: null
: string
| pg_catalog
: string
| date
: null
: null
: string
| []
: bool false
< row
: string
| app
: string
| sharded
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
| app
: string
| sharded_0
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
| app
: string
| sharded_1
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
| other
: string
| cross_schema_a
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
| other
: string
| cross_schema_a
: string
| v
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
| app
: string
| Measure
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| Measure
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| Measure
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| Measure 2025
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 EU
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 EU
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 EU
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 Other
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 Other
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2025 Other
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2026
: string
| City
: string
| Measure_City_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2026
: string
| Day
: string
| Measure_Day_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| Measure 2026
: string
| Region
: string
| Measure_Region_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| bounds
: string
| a
: string
| bounds_a_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| bounds
: string
| b
: string
| bounds_b_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| bounds_high
: string
| a
: string
| bounds_a_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| bounds_high
: string
| b
: string
| bounds_b_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| bounds_low
: string
| a
: string
| bounds_a_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| bounds_low
: string
| b
: string
| bounds_b_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| cross_schema
: string
| id
: string
| cross_schema_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| late
: string
| id
: string
| late_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| late_x
: string
| id
: string
| late_x_id_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| late_x
: string
| v
: string
| late_x_v_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| pk
: string
| id
: string
| pk_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| pk
: string
| d
: string
| pk_d_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| pk_1
: string
| id
: string
| pk_id_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| pk_1
: string
| d
: string
| pk_d_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| pk_2
: string
| id
: string
| pk_id_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| app
: string
| pk_2
: string
| d
: string
| pk_d_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| other
: string
| cross_schema_a
: string
| id
: string
| cross_schema_id_not_null
: bool false
: bool false
: bool false
: bool true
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
< row
: string
| app
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 EU_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| app
: string
| Measure 2025_City_Day_Region_idx
< row
: string
| app
: string
| Measure 2025 Other_City_Day_idx
: string
| app
: string
| Measure 2025_City_Day_idx
< row
: string
| app
: string
| Measure 2025_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2025_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| Measure 2026_City_Day_Region_idx
: string
| app
: string
| measure_key
< row
: string
| app
: string
| Measure 2026_City_Day_idx
: string
| app
: string
| measure_city
< row
: string
| app
: string
| pk_1_pkey
: string
| app
: string
| pk_pkey
< row
: string
| app
: string
| pk_2_pkey
: string
| app
: string
| pk_pkey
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
| app
: string
| Measure
: string
| measure_city
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX measure_city ON ONLY app."Measure" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure
: string
| measure_key
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX measure_key ON ONLY app."Measure" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025_City_Day_Region_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| Measure 2025_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025_City_Day_idx" ON ONLY app."Measure 2025" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 EU_City_Day_Region_idx" ON app."Measure 2025 EU" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| Measure 2025 EU_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 EU_City_Day_idx" ON app."Measure 2025 EU" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2025 Other_City_Day_Region_idx" ON app."Measure 2025 Other" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| Measure 2025 Other_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2025 Other_City_Day_idx" ON app."Measure 2025 Other" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_Region_idx
: string
| btree
: bool true
: bool false
: string
| CREATE UNIQUE INDEX "Measure 2026_City_Day_Region_idx" ON app."Measure 2026" USING btree ("City", "Day", "Region")
: string
| {"\"City\"","\"Day\"","\"Region\""}
: string
| {int4_ops,date_ops,text_ops}
: string
| {t,t,t}
: bool false
: null
: string
| 0 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| Measure 2026_City_Day_idx
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX "Measure 2026_City_Day_idx" ON app."Measure 2026" USING btree ("City", "Day")
: string
| {"\"City\"","\"Day\""}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool false
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_id
: string
| btree
: bool false
: bool false
: string
| CREATE INDEX late_x_id ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| late_x
: string
| late_x_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX late_x_pkey ON app.late_x USING btree (id)
: string
| {id}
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
| app
: string
| pk
: string
| pk_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY app.pk USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| pk_1
: string
| pk_1_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_1_pkey ON app.pk_1 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool false
< row
: string
| app
: string
| pk_2
: string
| pk_2_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX pk_2_pkey ON app.pk_2 USING btree (id, d)
: string
| {id,d}
: string
| {int4_ops,date_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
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
| app
: string
| Measure
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 EU
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| Measure 2025 Other
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| Measure 2026
: string
| measure_city_check
: string
| CHECK ("City" > 0)
: null
: bool false
: bool false
< row
: string
| app
: string
| late_x
: string
| late_x_positive
: string
| CHECK (id > 0)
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
: int64 4294967307
: string
| app
: string
| Measure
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
: int64 4294967308
: string
| app
: string
| bounds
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
| app
: string
| cross_schema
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
: int64 4294967310
: string
| app
: string
| late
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
: int64 4294967311
: string
| app
: string
| pk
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
: int64 4294967312
: string
| app
: string
| sharded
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
| app
: string
| Measure 2025
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 EU
: string
| app
: string
| Measure 2025
: string
| l
: string
| FOR VALUES IN ('eu')
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2025 Other
: string
| app
: string
| Measure 2025
: string
| l
: string
| DEFAULT
: string
| LIST ("Region")
: null
: string
| []
< row
: string
| app
: string
| Measure 2026
: string
| app
: string
| Measure
: string
| r
: string
| FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')
: string
| RANGE ("Day")
: null
: string
| []
< row
: string
| app
: string
| bounds_low
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| app
: string
| bounds_high
: string
| app
: string
| bounds
: string
| r
: string
| FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE)
: string
| RANGE (a, b)
: null
: string
| []
< row
: string
| other
: string
| cross_schema_a
: string
| app
: string
| cross_schema
: string
| l
: string
| FOR VALUES IN ('a')
: string
| LIST (v)
: string
| remote
: string
| []
< row
: string
| app
: string
| late_x
: string
| app
: string
| late
: string
| l
: string
| FOR VALUES IN ('x')
: string
| LIST (v)
: null
: string
| []
< row
: string
| app
: string
| pk_1
: string
| app
: string
| pk
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| pk_2
: string
| app
: string
| pk
: string
| r
: string
| DEFAULT
: string
| RANGE (d)
: null
: string
| []
< row
: string
| app
: string
| sharded_0
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 0)
: string
| HASH (id)
: null
: string
| []
< row
: string
| app
: string
| sharded_1
: string
| app
: string
| sharded
: string
| h
: string
| FOR VALUES WITH (modulus 2, remainder 1)
: string
| HASH (id)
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
> commit
< ok
