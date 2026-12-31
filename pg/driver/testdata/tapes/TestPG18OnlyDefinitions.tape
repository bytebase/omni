-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestPG18OnlyDefinitions pg18#1
> exec
|
| CREATE SCHEMA nn;
| CREATE TABLE nn.noinh (a integer NOT NULL NO INHERIT, b integer CONSTRAINT b_own NOT NULL NO INHERIT);
| CREATE TABLE nn.notvalid (a integer, b integer);
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| CREATE TABLE nn.t1_parent (x integer, y integer NOT NULL);
| CREATE TABLE nn.t2_child (CONSTRAINT x_own NOT NULL x, NOT NULL y) INHERITS (nn.t1_parent);
| CREATE TABLE nn.keyed (id integer CONSTRAINT keyed_id_nn NOT NULL PRIMARY KEY);
| ALTER TABLE nn.keyed ALTER CONSTRAINT keyed_id_nn NO INHERIT;
| CREATE TABLE nn.idents (id integer GENERATED ALWAYS AS IDENTITY);
| ALTER TABLE nn.idents ALTER CONSTRAINT idents_id_not_null NO INHERIT;
| CREATE TABLE nn.serials (id serial, big bigserial CONSTRAINT serials_big_own NOT NULL, small smallserial);
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| CREATE TABLE nn.virt (a integer, b integer GENERATED ALWAYS AS (a * 2), c integer GENERATED ALWAYS AS (a + 1) VIRTUAL);
| CREATE TABLE nn.enf (id integer PRIMARY KEY, r integer, CONSTRAINT enf_r_check CHECK (r > 0) NOT ENFORCED);
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| CREATE TABLE nn.periods (id int4range, valid daterange, CONSTRAINT periods_pk PRIMARY KEY (id, valid WITHOUT OVERLAPS));
| CREATE TABLE nn.period_refs (id int4range, valid daterange, CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid));
| CREATE FOREIGN DATA WRAPPER nn_w;
| CREATE SERVER nn_s FOREIGN DATA WRAPPER nn_w;
| CREATE FOREIGN TABLE nn.ft (x integer CONSTRAINT x_nn NOT NULL NO INHERIT, y integer) SERVER nn_s;
| ALTER FOREIGN TABLE nn.ft ADD CONSTRAINT y_nn NOT NULL y NOT VALID;
| COMMENT ON CONSTRAINT b_own ON nn.noinh IS 'no inherit';
| COMMENT ON CONSTRAINT notvalid_a_nn ON nn.notvalid IS 'not valid';
| COMMENT ON CONSTRAINT t1_parent_y_not_null ON nn.t1_parent IS 'portable';
| COMMENT ON CONSTRAINT x_nn ON nn.ft IS 'foreign';
| CREATE TABLE nn.parted (k integer NOT NULL, v integer, w integer, x integer) PARTITION BY LIST (k);
| CREATE TABLE nn.parted_a PARTITION OF nn.parted FOR VALUES IN (1);
| CREATE TABLE nn.parted_b PARTITION OF nn.parted FOR VALUES IN (2);
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_v_ni NOT NULL v NO INHERIT;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE nn.parted_b VALIDATE CONSTRAINT parted_x_nv;
| COMMENT ON CONSTRAINT parted_k_not_null ON nn.parted_a IS 'copy';
| COMMENT ON CONSTRAINT parted_a_w_nv ON nn.parted_a IS 'partition not valid';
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
| omni_pg18only_source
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
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| ft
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
| nn
: string
| ft
: string
| y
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| ft
: string
| x
: string
| x_nn
: bool true
: bool false
: bool false
: bool false
: string
| foreign
< row
: string
| nn
: string
| ft
: string
| y
: string
| y_nn
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool true
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool true
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
| nn
: string
| ft
: string
| omni_pg18only_source
: string
| nn_s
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
| nn
: string
| ft
: string
| []
: int64 4294967298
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
| nn
: string
| enf
: int64 0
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
: int64 4294967300
: string
| nn
: string
| idents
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
| nn
: string
| keyed
: int64 0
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
: int64 4294967302
: string
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| period_refs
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
: int64 4294967306
: string
| nn
: string
| periods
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
: int64 4294967307
: string
| nn
: string
| serials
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
| nn
: string
| t1_parent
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
| nn
: string
| t2_child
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
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967311
: int64 4294967300
: int64 1
< row
: int64 4294967312
: int64 4294967307
: int64 1
< row
: int64 4294967313
: int64 4294967307
: int64 2
< row
: int64 4294967314
: int64 4294967307
: int64 3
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
< row
: int64 4294967311
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967313
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967312
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967314
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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
< row
: string
| nn_w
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
| nn_s
: string
| nn_w
: string
| []
: null
: null
> commit
< ok

== TestPG18OnlyDefinitions/default default#1
> exec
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
| omni_pg18only_empty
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

== TestPG18OnlyDefinitions/default/dump default#1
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
| CREATE SCHEMA IF NOT EXISTS "nn";
|
| ALTER SCHEMA "nn" OWNER TO "postgres";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE SEQUENCE "nn"."serials_big_seq"
|     AS bigint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	CACHE 1
| 	NO CYCLE;
|
| CREATE SEQUENCE "nn"."serials_id_seq"
|     AS integer
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 2147483647
| 	CACHE 1
| 	NO CYCLE;
|
| CREATE SEQUENCE "nn"."serials_small_seq"
|     AS smallint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 32767
| 	CACHE 1
| 	NO CYCLE;
|
| SET default_tablespace = '';
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED
| );
|
| ALTER TABLE "nn"."enf" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."enf" ADD CONSTRAINT "enf_pkey" PRIMARY KEY (id);
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL NO INHERIT
| );
|
| ALTER TABLE "nn"."idents" OWNER TO "postgres";
|
| ALTER TABLE "nn"."idents" ALTER COLUMN "id" ADD GENERATED ALWAYS AS IDENTITY (
|     SEQUENCE NAME "nn"."idents_id_seq"
|     START WITH 1
|     INCREMENT BY 1
|     MINVALUE 1
|     MAXVALUE 2147483647
|     CACHE 1
| );
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL
| );
|
| ALTER TABLE "nn"."keyed" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."keyed" ADD CONSTRAINT "keyed_pkey" PRIMARY KEY (id);
|
| ALTER TABLE "nn"."keyed" ALTER CONSTRAINT "keyed_id_nn" NO INHERIT;
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
|
| ALTER TABLE "nn"."noinh" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
|
| ALTER TABLE "nn"."notvalid" ADD CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID;
|
| ALTER TABLE "nn"."notvalid" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST (k);
|
| ALTER TABLE "nn"."parted" OWNER TO "postgres";
|
| CREATE TABLE "nn"."parted_a" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     "w" integer,
|     "x" integer
| );
|
| ALTER TABLE "nn"."parted_a" ADD CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID;
|
| CREATE TABLE "nn"."parted_b" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer CONSTRAINT "parted_x_nv" NOT NULL
| );
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_a" FOR VALUES IN (1);
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_b" FOR VALUES IN (2);
|
| ALTER TABLE "nn"."parted" ADD CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID;
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
|
| ALTER TABLE "nn"."period_refs" OWNER TO "postgres";
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL
| );
|
| ALTER TABLE "nn"."periods" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."periods" ADD CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS);
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallint DEFAULT nextval('nn.serials_small_seq'::regclass) NOT NULL
| );
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
|
| ALTER SEQUENCE "nn"."serials_small_seq" OWNED BY "nn"."serials"."small";
|
| ALTER TABLE "nn"."serials" OWNER TO "postgres";
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
|
| ALTER TABLE "nn"."t1_parent" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
|
| ALTER TABLE "nn"."virt" OWNER TO "postgres";
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
|
| ALTER TABLE "nn"."t2_child" OWNER TO "postgres";
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER "nn_s";
|
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT "y_nn" NOT NULL "y" NOT VALID;
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
|
| ALTER TABLE "nn"."enf"
|     ADD CONSTRAINT "enf_r_fk" FOREIGN KEY ("r")
|     REFERENCES "nn"."enf" ("id") NOT ENFORCED;
|
| ALTER TABLE "nn"."period_refs"
|     ADD CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid")
|     REFERENCES "nn"."periods" ("id", PERIOD "valid");
|
|
< error
| 42601 syntax error at or near "ENFORCED"
| position: 1075
> exec
|
| SET statement_timeout = 0;
< ok 0 -
> exec
|
| SET lock_timeout = 0;
< ok 0 -
> exec
|
| SET idle_in_transaction_session_timeout = 0;
< ok 0 -
> exec
|
| SET client_encoding = 'UTF8';
< ok 0 -
> exec
|
| SET standard_conforming_strings = on;
< ok 0 -
> exec
|
| SELECT pg_catalog.set_config('search_path', '', false);
< ok 1 -
> exec
|
| SET check_function_bodies = false;
< ok 0 -
> exec
|
| SET xmloption = content;
< ok 0 -
> exec
|
| SET client_min_messages = warning;
< ok 0 -
> exec
|
| SET row_security = off;
< ok 0 -
> exec
|
|
| CREATE SCHEMA IF NOT EXISTS "nn";
< ok 0 -
> exec
|
|
| ALTER SCHEMA "nn" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
< ok 0 -
> exec
|
|
| CREATE SEQUENCE "nn"."serials_big_seq"
|     AS bigint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	CACHE 1
| 	NO CYCLE;
< ok 0 -
> exec
|
|
| CREATE SEQUENCE "nn"."serials_id_seq"
|     AS integer
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 2147483647
| 	CACHE 1
| 	NO CYCLE;
< ok 0 -
> exec
|
|
| CREATE SEQUENCE "nn"."serials_small_seq"
|     AS smallint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 32767
| 	CACHE 1
| 	NO CYCLE;
< ok 0 -
> exec
|
|
| SET default_tablespace = '';
< ok 0 -
> exec
|
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED
| );
< error
| 42601 syntax error at or near "ENFORCED"
| position: 120
> exec
|
|
| ALTER TABLE "nn"."enf" OWNER TO "postgres";
< error
| 42P01 relation "nn.enf" does not exist
> exec
|
|
| ALTER TABLE ONLY "nn"."enf" ADD CONSTRAINT "enf_pkey" PRIMARY KEY (id);
< error
| 42P01 relation "nn.enf" does not exist
> exec
|
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 58
> exec
|
|
| ALTER TABLE "nn"."idents" OWNER TO "postgres";
< error
| 42P01 relation "nn.idents" does not exist
> exec
|
|
| ALTER TABLE "nn"."idents" ALTER COLUMN "id" ADD GENERATED ALWAYS AS IDENTITY (
|     SEQUENCE NAME "nn"."idents_id_seq"
|     START WITH 1
|     INCREMENT BY 1
|     MINVALUE 1
|     MAXVALUE 2147483647
|     CACHE 1
| );
< error
| 42P01 relation "nn.idents" does not exist
> exec
|
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."keyed" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| ALTER TABLE ONLY "nn"."keyed" ADD CONSTRAINT "keyed_pkey" PRIMARY KEY (id);
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."keyed" ALTER CONSTRAINT "keyed_id_nn" NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 56
> exec
|
|
| ALTER TABLE "nn"."noinh" OWNER TO "postgres";
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."notvalid" ADD CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 62
> exec
|
|
| ALTER TABLE "nn"."notvalid" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42704 constraint "notvalid_a_nn" for table "notvalid" does not exist
> exec
|
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST (k);
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."parted" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."parted_a" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     "w" integer,
|     "x" integer
| );
< error
| 42601 syntax error at or near "NO"
| position: 143
> exec
|
|
| ALTER TABLE "nn"."parted_a" ADD CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 62
> exec
|
|
| CREATE TABLE "nn"."parted_b" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer CONSTRAINT "parted_x_nv" NOT NULL
| );
< ok 0 -
> exec
|
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_a" FOR VALUES IN (1);
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_b" FOR VALUES IN (2);
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."parted" ADD CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 58
> exec
|
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."period_refs" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."periods" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| ALTER TABLE ONLY "nn"."periods" ADD CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS);
< error
| 42601 syntax error at or near "WITHOUT"
| position: 86
> exec
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallint DEFAULT nextval('nn.serials_small_seq'::regclass) NOT NULL
| );
< error
| 42601 syntax error at or near "NO"
| position: 106
> exec
|
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| ALTER SEQUENCE "nn"."serials_small_seq" OWNED BY "nn"."serials"."small";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| ALTER TABLE "nn"."serials" OWNER TO "postgres";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."t1_parent" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 93
> exec
|
|
| ALTER TABLE "nn"."virt" OWNER TO "postgres";
< error
| 42P01 relation "nn.virt" does not exist
> exec
|
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 57
> exec
|
|
| ALTER TABLE "nn"."t2_child" OWNER TO "postgres";
< error
| 42P01 relation "nn.t2_child" does not exist
> exec
|
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER "nn_s";
< error
| 42601 syntax error at or near "NO"
| position: 79
> exec
|
|
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT "y_nn" NOT NULL "y" NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
< error
| 42P01 relation "nn.ft" does not exist
> exec
|
|
| ALTER TABLE "nn"."enf"
|     ADD CONSTRAINT "enf_r_fk" FOREIGN KEY ("r")
|     REFERENCES "nn"."enf" ("id") NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 111
> exec
|
|
| ALTER TABLE "nn"."period_refs"
|     ADD CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid")
|     REFERENCES "nn"."periods" ("id", PERIOD "valid");
< error
| 42601 syntax error at or near ""valid""
| position: 96

== TestPG18OnlyDefinitions/default/metadata_migration_18 default#1
> exec
| CREATE SCHEMA nn;
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| ALTER TABLE nn.idents ALTER CONSTRAINT idents_id_not_null NO INHERIT;
| ALTER TABLE nn.keyed ALTER CONSTRAINT keyed_id_nn NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER TABLE "nn"."enf" OWNER TO postgres;
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
| ALTER TABLE "nn"."idents" OWNER TO postgres;
| ALTER TABLE "nn"."keyed" OWNER TO postgres;
| ALTER TABLE "nn"."noinh" OWNER TO postgres;
| ALTER TABLE "nn"."notvalid" OWNER TO postgres;
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| ALTER TABLE "nn"."parted" OWNER TO postgres;
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" FOR VALUES IN ('2');
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE "nn"."period_refs" OWNER TO postgres;
| ALTER TABLE "nn"."periods" OWNER TO postgres;
| ALTER TABLE "nn"."serials" OWNER TO postgres;
| ALTER TABLE "nn"."t1_parent" OWNER TO postgres;
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
| ALTER TABLE "nn"."t2_child" OWNER TO postgres;
| ALTER TABLE "nn"."virt" OWNER TO postgres;
| ALTER TABLE "nn"."parted_a" OWNER TO postgres;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE "nn"."parted_b" OWNER TO postgres;
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| ALTER TABLE nn.parted_b VALIDATE CONSTRAINT parted_x_nv;
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< error
| 42601 syntax error at or near "NO"
| position: 405
> exec
| CREATE SCHEMA nn;
< ok 0 -
> exec
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 55
> exec
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
< ok 0 -
> exec
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
< error
| 42601 syntax error at or near "WITHOUT"
| position: 148
> exec
|
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 92
> exec
|
| ALTER TABLE nn.idents ALTER CONSTRAINT idents_id_not_null NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE nn.keyed ALTER CONSTRAINT keyed_id_nn NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE "nn"."enf" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 68
> exec
|
| ALTER TABLE "nn"."idents" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE "nn"."keyed" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE "nn"."noinh" OWNER TO postgres;
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
| ALTER TABLE "nn"."notvalid" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
| ALTER TABLE "nn"."parted" OWNER TO postgres;
< ok 0 -
> exec
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
< error
| 42601 syntax error at or near "NO"
| position: 95
> exec
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" FOR VALUES IN ('2');
< ok 0 -
> exec
|
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 51
> exec
|
| ALTER TABLE "nn"."period_refs" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE "nn"."periods" OWNER TO postgres;
< error
| 42P01 relation "nn.periods" does not exist
> exec
|
| ALTER TABLE "nn"."serials" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE "nn"."t1_parent" OWNER TO postgres;
< ok 0 -
> exec
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 68
> exec
|
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
< error
| 42601 syntax error at or near "NOT"
| position: 51
> exec
|
| ALTER TABLE "nn"."t2_child" OWNER TO postgres;
< error
| 42P01 relation "nn.t2_child" does not exist
> exec
|
| ALTER TABLE "nn"."virt" OWNER TO postgres;
< error
| 42P01 relation "nn.virt" does not exist
> exec
|
| ALTER TABLE "nn"."parted_a" OWNER TO postgres;
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
| ALTER TABLE "nn"."parted_b" OWNER TO postgres;
< ok 0 -
> exec
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42704 constraint "notvalid_a_nn" for table "notvalid" does not exist
> exec
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 88
> exec
|
| ALTER TABLE nn.parted_b VALIDATE CONSTRAINT parted_x_nv;
< error
| 42704 constraint "parted_x_nv" of relation "parted_b" does not exist
> exec
|
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< error
| 42601 syntax error at or near "valid"
| position: 83

== TestPG18OnlyDefinitions/default/metadata_migration_unknown default#1
> exec
| CREATE SCHEMA nn;
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| ALTER TABLE nn.idents ALTER CONSTRAINT idents_id_not_null NO INHERIT;
| ALTER TABLE nn.keyed ALTER CONSTRAINT keyed_id_nn NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER TABLE "nn"."enf" OWNER TO postgres;
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
| ALTER TABLE "nn"."idents" OWNER TO postgres;
| ALTER TABLE "nn"."keyed" OWNER TO postgres;
| ALTER TABLE "nn"."noinh" OWNER TO postgres;
| ALTER TABLE "nn"."notvalid" OWNER TO postgres;
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| ALTER TABLE "nn"."parted" OWNER TO postgres;
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" FOR VALUES IN ('2');
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE "nn"."period_refs" OWNER TO postgres;
| ALTER TABLE "nn"."periods" OWNER TO postgres;
| ALTER TABLE "nn"."serials" OWNER TO postgres;
| ALTER TABLE "nn"."t1_parent" OWNER TO postgres;
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
| ALTER TABLE "nn"."t2_child" OWNER TO postgres;
| ALTER TABLE "nn"."virt" OWNER TO postgres;
| ALTER TABLE "nn"."parted_a" OWNER TO postgres;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE "nn"."parted_b" OWNER TO postgres;
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| ALTER TABLE nn.parted_b VALIDATE CONSTRAINT parted_x_nv;
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< error
| 42601 syntax error at or near "NO"
| position: 405
> exec
| CREATE SCHEMA nn;
< ok 0 -
> exec
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 55
> exec
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
< ok 0 -
> exec
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
< error
| 42601 syntax error at or near "WITHOUT"
| position: 148
> exec
|
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 92
> exec
|
| ALTER TABLE nn.idents ALTER CONSTRAINT idents_id_not_null NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE nn.keyed ALTER CONSTRAINT keyed_id_nn NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE "nn"."enf" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 68
> exec
|
| ALTER TABLE "nn"."idents" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE "nn"."keyed" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE "nn"."noinh" OWNER TO postgres;
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
| ALTER TABLE "nn"."notvalid" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
| ALTER TABLE "nn"."parted" OWNER TO postgres;
< ok 0 -
> exec
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
< error
| 42601 syntax error at or near "NO"
| position: 95
> exec
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" FOR VALUES IN ('2');
< ok 0 -
> exec
|
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 51
> exec
|
| ALTER TABLE "nn"."period_refs" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE "nn"."periods" OWNER TO postgres;
< error
| 42P01 relation "nn.periods" does not exist
> exec
|
| ALTER TABLE "nn"."serials" OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER TABLE "nn"."t1_parent" OWNER TO postgres;
< ok 0 -
> exec
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 68
> exec
|
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
< error
| 42601 syntax error at or near "NOT"
| position: 51
> exec
|
| ALTER TABLE "nn"."t2_child" OWNER TO postgres;
< error
| 42P01 relation "nn.t2_child" does not exist
> exec
|
| ALTER TABLE "nn"."virt" OWNER TO postgres;
< error
| 42P01 relation "nn.virt" does not exist
> exec
|
| ALTER TABLE "nn"."parted_a" OWNER TO postgres;
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
| ALTER TABLE "nn"."parted_b" OWNER TO postgres;
< ok 0 -
> exec
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42704 constraint "notvalid_a_nn" for table "notvalid" does not exist
> exec
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 88
> exec
|
| ALTER TABLE nn.parted_b VALIDATE CONSTRAINT parted_x_nv;
< error
| 42704 constraint "parted_x_nv" of relation "parted_b" does not exist
> exec
|
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< error
| 42601 syntax error at or near "valid"
| position: 83

== TestPG18OnlyDefinitions/default/multi_file default#1
> exec
| CREATE SCHEMA IF NOT EXISTS "nn";
|
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY (id),
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED,
|     CONSTRAINT "enf_r_fk" FOREIGN KEY ("r") REFERENCES "nn"."enf" ("id") NOT ENFORCED
| );
|
|
| CREATE TABLE "nn"."idents" (
|     "id" integer GENERATED ALWAYS AS IDENTITY
| );
|
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY (id)
| );
|
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
|
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer,
|     CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID
| );
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
|
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer,
|     CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID
| ) PARTITION BY LIST (k);
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (
|     "v" CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID
| ) FOR VALUES IN (1);
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (
|     "x" CONSTRAINT "parted_x_nv" NOT NULL
| ) FOR VALUES IN (2);
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
|
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS)
| );
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
|
|
| CREATE SEQUENCE "nn"."serials_big_seq" AS bigint START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 NO CYCLE CACHE 1;
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
|
|
| CREATE SEQUENCE "nn"."serials_id_seq" AS integer START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 NO CYCLE CACHE 1;
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
|
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
|
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     CONSTRAINT "t2_child_y_not_null" NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
|
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
|
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer,
|     CONSTRAINT "y_nn" NOT NULL "y" NOT VALID
| ) SERVER "nn_s";
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
|
|
|
< error
| 42601 syntax error at or near "ENFORCED"
| position: 345
> exec
| CREATE SCHEMA IF NOT EXISTS "nn";
< ok 0 -
> exec
|
|
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
< ok 0 -
> exec
|
|
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
< ok 0 -
> exec
|
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY (id),
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED,
|     CONSTRAINT "enf_r_fk" FOREIGN KEY ("r") REFERENCES "nn"."enf" ("id") NOT ENFORCED
| );
< error
| 42601 syntax error at or near "ENFORCED"
| position: 165
> exec
|
|
|
| CREATE TABLE "nn"."idents" (
|     "id" integer GENERATED ALWAYS AS IDENTITY
| );
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY (id)
| );
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 57
> exec
|
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer,
|     CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID
| );
< error
| 42601 syntax error at or near "NOT"
| position: 100
> exec
|
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42P01 relation "nn.notvalid" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer,
|     CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID
| ) PARTITION BY LIST (k);
< error
| 42601 syntax error at or near "NOT"
| position: 139
> exec
|
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (
|     "v" CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID
| ) FOR VALUES IN (1);
< error
| 42601 syntax error at or near "NO"
| position: 105
> exec
|
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (
|     "x" CONSTRAINT "parted_x_nv" NOT NULL
| ) FOR VALUES IN (2);
< error
| 42P01 relation "nn.parted" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
< error
| 42601 syntax error at or near ""valid""
| position: 139
> exec
|
|
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS)
| );
< error
| 42601 syntax error at or near "WITHOUT"
| position: 146
> exec
|
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
< error
| 42601 syntax error at or near "NO"
| position: 107
> exec
|
|
|
| CREATE SEQUENCE "nn"."serials_big_seq" AS bigint START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 NO CYCLE CACHE 1;
< ok 0 -
> exec
|
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
|
| CREATE SEQUENCE "nn"."serials_id_seq" AS integer START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 NO CYCLE CACHE 1;
< ok 0 -
> exec
|
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     CONSTRAINT "t2_child_y_not_null" NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 58
> exec
|
|
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 94
> exec
|
|
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer,
|     CONSTRAINT "y_nn" NOT NULL "y" NOT VALID
| ) SERVER "nn_s";
< error
| 42601 syntax error at or near "NO"
| position: 80
> exec
|
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
< error
| 42P01 relation "nn.ft" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY (id),
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED,
|     CONSTRAINT "enf_r_fk" FOREIGN KEY ("r") REFERENCES "nn"."enf" ("id") NOT ENFORCED
| );
< error
| 42601 syntax error at or near "ENFORCED"
| position: 165
> exec
|
|
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 57
> exec
|
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer,
|     CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID
| );
< error
| 42601 syntax error at or near "NOT"
| position: 100
> exec
|
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42P01 relation "nn.notvalid" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer,
|     CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID
| ) PARTITION BY LIST (k);
< error
| 42601 syntax error at or near "NOT"
| position: 139
> exec
|
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (
|     "v" CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID
| ) FOR VALUES IN (1);
< error
| 42601 syntax error at or near "NO"
| position: 105
> exec
|
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (
|     "x" CONSTRAINT "parted_x_nv" NOT NULL
| ) FOR VALUES IN (2);
< error
| 42P01 relation "nn.parted" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
< error
| 42601 syntax error at or near ""valid""
| position: 139
> exec
|
|
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS)
| );
< error
| 42601 syntax error at or near "WITHOUT"
| position: 146
> exec
|
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
< error
| 42601 syntax error at or near "NO"
| position: 107
> exec
|
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     CONSTRAINT "t2_child_y_not_null" NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 58
> exec
|
|
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 94
> exec
|
|
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer,
|     CONSTRAINT "y_nn" NOT NULL "y" NOT VALID
| ) SERVER "nn_s";
< error
| 42601 syntax error at or near "NO"
| position: 80
> exec
|
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
< error
| 42P01 relation "nn.ft" does not exist

== TestPG18OnlyDefinitions/default/sdl default#1
> exec
| CREATE SCHEMA IF NOT EXISTS "nn";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
|
| CREATE SEQUENCE "nn"."serials_big_seq" AS bigint START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 NO CYCLE CACHE 1;
|
| CREATE SEQUENCE "nn"."serials_id_seq" AS integer START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 NO CYCLE CACHE 1;
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY (id),
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED,
|     CONSTRAINT "enf_r_fk" FOREIGN KEY ("r") REFERENCES "nn"."enf" ("id") NOT ENFORCED
| );
|
| CREATE TABLE "nn"."idents" (
|     "id" integer GENERATED ALWAYS AS IDENTITY
| );
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY (id)
| );
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer,
|     CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID
| );
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer,
|     CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID
| ) PARTITION BY LIST (k);
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (
|     "v" CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID
| ) FOR VALUES IN (1);
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (
|     "x" CONSTRAINT "parted_x_nv" NOT NULL
| ) FOR VALUES IN (2);
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS)
| );
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     CONSTRAINT "t2_child_y_not_null" NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer,
|     CONSTRAINT "y_nn" NOT NULL "y" NOT VALID
| ) SERVER "nn_s";
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
|
|
< error
| 42601 syntax error at or near "ENFORCED"
| position: 605
> exec
| CREATE SCHEMA IF NOT EXISTS "nn";
< ok 0 -
> exec
|
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
< ok 0 -
> exec
|
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
< ok 0 -
> exec
|
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
< ok 0 -
> exec
|
|
| CREATE SEQUENCE "nn"."serials_big_seq" AS bigint START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 NO CYCLE CACHE 1;
< ok 0 -
> exec
|
|
| CREATE SEQUENCE "nn"."serials_id_seq" AS integer START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 NO CYCLE CACHE 1;
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY (id),
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED,
|     CONSTRAINT "enf_r_fk" FOREIGN KEY ("r") REFERENCES "nn"."enf" ("id") NOT ENFORCED
| );
< error
| 42601 syntax error at or near "ENFORCED"
| position: 164
> exec
|
|
| CREATE TABLE "nn"."idents" (
|     "id" integer GENERATED ALWAYS AS IDENTITY
| );
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY (id)
| );
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 56
> exec
|
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer,
|     CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID
| );
< error
| 42601 syntax error at or near "NOT"
| position: 99
> exec
|
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42P01 relation "nn.notvalid" does not exist
> exec
|
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer,
|     CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID
| ) PARTITION BY LIST (k);
< error
| 42601 syntax error at or near "NOT"
| position: 138
> exec
|
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (
|     "v" CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID
| ) FOR VALUES IN (1);
< error
| 42601 syntax error at or near "NO"
| position: 105
> exec
|
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (
|     "x" CONSTRAINT "parted_x_nv" NOT NULL
| ) FOR VALUES IN (2);
< error
| 42P01 relation "nn.parted" does not exist
> exec
|
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS)
| );
< error
| 42601 syntax error at or near "WITHOUT"
| position: 145
> exec
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
< error
| 42601 syntax error at or near ""valid""
| position: 138
> exec
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
< error
| 42601 syntax error at or near "NO"
| position: 106
> exec
|
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     CONSTRAINT "t2_child_y_not_null" NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 57
> exec
|
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 93
> exec
|
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer,
|     CONSTRAINT "y_nn" NOT NULL "y" NOT VALID
| ) SERVER "nn_s";
< error
| 42601 syntax error at or near "NO"
| position: 79
> exec
|
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
< error
| 42P01 relation "nn.ft" does not exist

== TestPG18OnlyDefinitions/default/sdl_migration_18 default#1
> exec
| CREATE SCHEMA nn;
| CREATE FOREIGN DATA WRAPPER nn_w;
| CREATE SERVER nn_s FOREIGN DATA WRAPPER nn_w;
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT x_nn NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER nn_s;
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (x CONSTRAINT parted_x_nv NOT NULL) FOR VALUES IN ('2');
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT y_nn NOT NULL y NOT VALID;
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER FOREIGN DATA WRAPPER nn_w OWNER TO postgres;
| ALTER SERVER nn_s OWNER TO postgres;
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< error
| 42601 syntax error at or near "NO"
| position: 485
> exec
| CREATE SCHEMA nn;
< ok 0 -
> exec
|
| CREATE FOREIGN DATA WRAPPER nn_w;
< ok 0 -
> exec
|
| CREATE SERVER nn_s FOREIGN DATA WRAPPER nn_w;
< ok 0 -
> exec
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 55
> exec
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
< ok 0 -
> exec
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
< error
| 42601 syntax error at or near "WITHOUT"
| position: 148
> exec
|
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 68
> exec
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 92
> exec
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT x_nn NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER nn_s;
< error
| 42601 syntax error at or near "NO"
| position: 76
> exec
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
< error
| 42601 syntax error at or near "NO"
| position: 95
> exec
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (x CONSTRAINT parted_x_nv NOT NULL) FOR VALUES IN ('2');
< ok 0 -
> exec
|
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
< error
| 42601 syntax error at or near "NOT"
| position: 51
> exec
|
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT y_nn NOT NULL y NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 52
> exec
|
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 68
> exec
|
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 51
> exec
|
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER FOREIGN DATA WRAPPER nn_w OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER SERVER nn_s OWNER TO postgres;
< ok 0 -
> exec
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
< error
| 42P01 relation "nn.ft" does not exist
> exec
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42704 constraint "notvalid_a_nn" for table "notvalid" does not exist
> exec
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 88
> exec
|
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< error
| 42601 syntax error at or near "valid"
| position: 83

== TestPG18OnlyDefinitions/default/sdl_migration_unknown default#1
> exec
| CREATE SCHEMA nn;
| CREATE FOREIGN DATA WRAPPER nn_w;
| CREATE SERVER nn_s FOREIGN DATA WRAPPER nn_w;
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT x_nn NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER nn_s;
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (x CONSTRAINT parted_x_nv NOT NULL) FOR VALUES IN ('2');
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT y_nn NOT NULL y NOT VALID;
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER FOREIGN DATA WRAPPER nn_w OWNER TO postgres;
| ALTER SERVER nn_s OWNER TO postgres;
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< error
| 42601 syntax error at or near "NO"
| position: 485
> exec
| CREATE SCHEMA nn;
< ok 0 -
> exec
|
| CREATE FOREIGN DATA WRAPPER nn_w;
< ok 0 -
> exec
|
| CREATE SERVER nn_s FOREIGN DATA WRAPPER nn_w;
< ok 0 -
> exec
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 55
> exec
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
< ok 0 -
> exec
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
< error
| 42601 syntax error at or near "WITHOUT"
| position: 148
> exec
|
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 68
> exec
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 92
> exec
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT x_nn NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER nn_s;
< error
| 42601 syntax error at or near "NO"
| position: 76
> exec
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
< error
| 42601 syntax error at or near "NO"
| position: 95
> exec
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (x CONSTRAINT parted_x_nv NOT NULL) FOR VALUES IN ('2');
< ok 0 -
> exec
|
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
< error
| 42601 syntax error at or near "NOT"
| position: 51
> exec
|
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT y_nn NOT NULL y NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 52
> exec
|
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 68
> exec
|
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 51
> exec
|
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 55
> exec
|
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
| ALTER FOREIGN DATA WRAPPER nn_w OWNER TO postgres;
< ok 0 -
> exec
|
| ALTER SERVER nn_s OWNER TO postgres;
< ok 0 -
> exec
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
< error
| 42P01 relation "nn.ft" does not exist
> exec
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42704 constraint "notvalid_a_nn" for table "notvalid" does not exist
> exec
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 88
> exec
|
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< error
| 42601 syntax error at or near "valid"
| position: 83

== TestPG18OnlyDefinitions/default/tables default#1
> exec
| CREATE SCHEMA "nn";
| CREATE SEQUENCE "nn"."serials_big_seq"
|     AS bigint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	CACHE 1
| 	NO CYCLE;
|
|
| CREATE SEQUENCE "nn"."serials_id_seq"
|     AS integer
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 2147483647
| 	CACHE 1
| 	NO CYCLE;
|
|
| CREATE SEQUENCE "nn"."serials_small_seq"
|     AS smallint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 32767
| 	CACHE 1
| 	NO CYCLE;
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED
| );
|
| ALTER TABLE "nn"."enf" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."enf" ADD CONSTRAINT "enf_pkey" PRIMARY KEY (id);
|
| ALTER TABLE "nn"."enf"
|     ADD CONSTRAINT "enf_r_fk" FOREIGN KEY ("r")
|     REFERENCES "nn"."enf" ("id") NOT ENFORCED;
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL NO INHERIT
| );
|
| ALTER TABLE "nn"."idents" OWNER TO "postgres";
|
| ALTER TABLE "nn"."idents" ALTER COLUMN "id" ADD GENERATED ALWAYS AS IDENTITY (
|     SEQUENCE NAME "nn"."idents_id_seq"
|     START WITH 1
|     INCREMENT BY 1
|     MINVALUE 1
|     MAXVALUE 2147483647
|     CACHE 1
| );
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL
| );
|
| ALTER TABLE "nn"."keyed" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."keyed" ADD CONSTRAINT "keyed_pkey" PRIMARY KEY (id);
|
| ALTER TABLE "nn"."keyed" ALTER CONSTRAINT "keyed_id_nn" NO INHERIT;
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
|
| ALTER TABLE "nn"."noinh" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
|
| ALTER TABLE "nn"."notvalid" ADD CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID;
|
| ALTER TABLE "nn"."notvalid" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST (k);
|
| ALTER TABLE "nn"."parted" OWNER TO "postgres";
|
| CREATE TABLE "nn"."parted_a" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     "w" integer,
|     "x" integer
| );
|
| ALTER TABLE "nn"."parted_a" ADD CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID;
|
| CREATE TABLE "nn"."parted_b" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer CONSTRAINT "parted_x_nv" NOT NULL
| );
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_a" FOR VALUES IN (1);
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_b" FOR VALUES IN (2);
|
| ALTER TABLE "nn"."parted" ADD CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID;
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL
| );
|
| ALTER TABLE "nn"."periods" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."periods" ADD CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS);
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
|
| ALTER TABLE "nn"."period_refs" OWNER TO "postgres";
|
| ALTER TABLE "nn"."period_refs"
|     ADD CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid")
|     REFERENCES "nn"."periods" ("id", PERIOD "valid");
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallint DEFAULT nextval('nn.serials_small_seq'::regclass) NOT NULL
| );
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
|
| ALTER SEQUENCE "nn"."serials_small_seq" OWNED BY "nn"."serials"."small";
|
| ALTER TABLE "nn"."serials" OWNER TO "postgres";
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
|
| ALTER TABLE "nn"."t1_parent" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
|
| ALTER TABLE ONLY "nn"."t2_child" ALTER COLUMN "x" DROP DEFAULT;
|
| ALTER TABLE ONLY "nn"."t2_child" ALTER COLUMN "y" DROP DEFAULT;
|
| ALTER TABLE "nn"."t2_child" OWNER TO "postgres";
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
|
| ALTER TABLE "nn"."virt" OWNER TO "postgres";
|
|
< error
| 42601 syntax error at or near "ENFORCED"
| position: 560
> exec
| CREATE SCHEMA "nn";
< ok 0 -
> exec
|
| CREATE SEQUENCE "nn"."serials_big_seq"
|     AS bigint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	CACHE 1
| 	NO CYCLE;
< ok 0 -
> exec
|
|
|
| CREATE SEQUENCE "nn"."serials_id_seq"
|     AS integer
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 2147483647
| 	CACHE 1
| 	NO CYCLE;
< ok 0 -
> exec
|
|
|
| CREATE SEQUENCE "nn"."serials_small_seq"
|     AS smallint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 32767
| 	CACHE 1
| 	NO CYCLE;
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED
| );
< error
| 42601 syntax error at or near "ENFORCED"
| position: 121
> exec
|
|
| ALTER TABLE "nn"."enf" OWNER TO "postgres";
< error
| 42P01 relation "nn.enf" does not exist
> exec
|
|
| ALTER TABLE ONLY "nn"."enf" ADD CONSTRAINT "enf_pkey" PRIMARY KEY (id);
< error
| 42P01 relation "nn.enf" does not exist
> exec
|
|
| ALTER TABLE "nn"."enf"
|     ADD CONSTRAINT "enf_r_fk" FOREIGN KEY ("r")
|     REFERENCES "nn"."enf" ("id") NOT ENFORCED;
< error
| 42601 syntax error at or near "ENFORCED"
| position: 111
> exec
|
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 58
> exec
|
|
| ALTER TABLE "nn"."idents" OWNER TO "postgres";
< error
| 42P01 relation "nn.idents" does not exist
> exec
|
|
| ALTER TABLE "nn"."idents" ALTER COLUMN "id" ADD GENERATED ALWAYS AS IDENTITY (
|     SEQUENCE NAME "nn"."idents_id_seq"
|     START WITH 1
|     INCREMENT BY 1
|     MINVALUE 1
|     MAXVALUE 2147483647
|     CACHE 1
| );
< error
| 42P01 relation "nn.idents" does not exist
> exec
|
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."keyed" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| ALTER TABLE ONLY "nn"."keyed" ADD CONSTRAINT "keyed_pkey" PRIMARY KEY (id);
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."keyed" ALTER CONSTRAINT "keyed_id_nn" NO INHERIT;
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
> exec
|
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
< error
| 42601 syntax error at or near "NO"
| position: 56
> exec
|
|
| ALTER TABLE "nn"."noinh" OWNER TO "postgres";
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< error
| 42P01 relation "nn.noinh" does not exist
> exec
|
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."notvalid" ADD CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 62
> exec
|
|
| ALTER TABLE "nn"."notvalid" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< error
| 42704 constraint "notvalid_a_nn" for table "notvalid" does not exist
> exec
|
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST (k);
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."parted" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."parted_a" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     "w" integer,
|     "x" integer
| );
< error
| 42601 syntax error at or near "NO"
| position: 143
> exec
|
|
| ALTER TABLE "nn"."parted_a" ADD CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 62
> exec
|
|
| CREATE TABLE "nn"."parted_b" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer CONSTRAINT "parted_x_nv" NOT NULL
| );
< ok 0 -
> exec
|
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_a" FOR VALUES IN (1);
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_b" FOR VALUES IN (2);
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."parted" ADD CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID;
< error
| 42601 syntax error at or near "NOT"
| position: 58
> exec
|
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< error
| 42P01 relation "nn.parted_a" does not exist
> exec
|
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."periods" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| ALTER TABLE ONLY "nn"."periods" ADD CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS);
< error
| 42601 syntax error at or near "WITHOUT"
| position: 86
> exec
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."period_refs" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."period_refs"
|     ADD CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid")
|     REFERENCES "nn"."periods" ("id", PERIOD "valid");
< error
| 42601 syntax error at or near ""valid""
| position: 96
> exec
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallint DEFAULT nextval('nn.serials_small_seq'::regclass) NOT NULL
| );
< error
| 42601 syntax error at or near "NO"
| position: 106
> exec
|
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| ALTER SEQUENCE "nn"."serials_small_seq" OWNED BY "nn"."serials"."small";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| ALTER TABLE "nn"."serials" OWNER TO "postgres";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
|
| ALTER TABLE "nn"."t1_parent" OWNER TO "postgres";
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< error
| 42704 constraint "t1_parent_y_not_null" for table "t1_parent" does not exist
> exec
|
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
< error
| 42601 syntax error at or near "NOT"
| position: 57
> exec
|
|
| ALTER TABLE ONLY "nn"."t2_child" ALTER COLUMN "x" DROP DEFAULT;
< error
| 42P01 relation "nn.t2_child" does not exist
> exec
|
|
| ALTER TABLE ONLY "nn"."t2_child" ALTER COLUMN "y" DROP DEFAULT;
< error
| 42P01 relation "nn.t2_child" does not exist
> exec
|
|
| ALTER TABLE "nn"."t2_child" OWNER TO "postgres";
< error
| 42P01 relation "nn.t2_child" does not exist
> exec
|
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 93
> exec
|
|
| ALTER TABLE "nn"."virt" OWNER TO "postgres";
< error
| 42P01 relation "nn.virt" does not exist

== TestPG18OnlyDefinitions/pg18 pg18#1
> exec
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
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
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

== TestPG18OnlyDefinitions/pg18/dump pg18#1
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
| CREATE SCHEMA IF NOT EXISTS "nn";
|
| ALTER SCHEMA "nn" OWNER TO "postgres";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE SEQUENCE "nn"."serials_big_seq"
|     AS bigint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	CACHE 1
| 	NO CYCLE;
|
| CREATE SEQUENCE "nn"."serials_id_seq"
|     AS integer
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 2147483647
| 	CACHE 1
| 	NO CYCLE;
|
| CREATE SEQUENCE "nn"."serials_small_seq"
|     AS smallint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 32767
| 	CACHE 1
| 	NO CYCLE;
|
| SET default_tablespace = '';
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED
| );
|
| ALTER TABLE "nn"."enf" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."enf" ADD CONSTRAINT "enf_pkey" PRIMARY KEY (id);
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL NO INHERIT
| );
|
| ALTER TABLE "nn"."idents" OWNER TO "postgres";
|
| ALTER TABLE "nn"."idents" ALTER COLUMN "id" ADD GENERATED ALWAYS AS IDENTITY (
|     SEQUENCE NAME "nn"."idents_id_seq"
|     START WITH 1
|     INCREMENT BY 1
|     MINVALUE 1
|     MAXVALUE 2147483647
|     CACHE 1
| );
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL
| );
|
| ALTER TABLE "nn"."keyed" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."keyed" ADD CONSTRAINT "keyed_pkey" PRIMARY KEY (id);
|
| ALTER TABLE "nn"."keyed" ALTER CONSTRAINT "keyed_id_nn" NO INHERIT;
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
|
| ALTER TABLE "nn"."noinh" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
|
| ALTER TABLE "nn"."notvalid" ADD CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID;
|
| ALTER TABLE "nn"."notvalid" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST (k);
|
| ALTER TABLE "nn"."parted" OWNER TO "postgres";
|
| CREATE TABLE "nn"."parted_a" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     "w" integer,
|     "x" integer
| );
|
| ALTER TABLE "nn"."parted_a" ADD CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID;
|
| CREATE TABLE "nn"."parted_b" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer CONSTRAINT "parted_x_nv" NOT NULL
| );
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_a" FOR VALUES IN (1);
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_b" FOR VALUES IN (2);
|
| ALTER TABLE "nn"."parted" ADD CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID;
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
|
| ALTER TABLE "nn"."period_refs" OWNER TO "postgres";
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL
| );
|
| ALTER TABLE "nn"."periods" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."periods" ADD CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS);
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallint DEFAULT nextval('nn.serials_small_seq'::regclass) NOT NULL
| );
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
|
| ALTER SEQUENCE "nn"."serials_small_seq" OWNED BY "nn"."serials"."small";
|
| ALTER TABLE "nn"."serials" OWNER TO "postgres";
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
|
| ALTER TABLE "nn"."t1_parent" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
|
| ALTER TABLE "nn"."virt" OWNER TO "postgres";
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
|
| ALTER TABLE "nn"."t2_child" OWNER TO "postgres";
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER "nn_s";
|
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT "y_nn" NOT NULL "y" NOT VALID;
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
|
| ALTER TABLE "nn"."enf"
|     ADD CONSTRAINT "enf_r_fk" FOREIGN KEY ("r")
|     REFERENCES "nn"."enf" ("id") NOT ENFORCED;
|
| ALTER TABLE "nn"."period_refs"
|     ADD CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid")
|     REFERENCES "nn"."periods" ("id", PERIOD "valid");
|
|
< ok 0 -

== TestPG18OnlyDefinitions/pg18/dump pg18#2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_pg18only_dump
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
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
: int64 4294967315
: string
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| ft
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
| nn
: string
| ft
: string
| y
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| ft
: string
| x
: string
| x_nn
: bool true
: bool false
: bool false
: bool false
: string
| foreign
< row
: string
| nn
: string
| ft
: string
| y
: string
| y_nn
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool true
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool true
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
| nn
: string
| ft
: string
| omni_pg18only_dump
: string
| nn_s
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
| nn
: string
| ft
: string
| []
: int64 4294967316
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
: int64 4294967317
: string
| nn
: string
| enf
: int64 0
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
: int64 4294967318
: string
| nn
: string
| idents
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
: int64 4294967319
: string
| nn
: string
| keyed
: int64 0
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
: int64 4294967320
: string
| nn
: string
| noinh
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
: int64 4294967321
: string
| nn
: string
| notvalid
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
: int64 4294967322
: string
| nn
: string
| parted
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
: int64 4294967323
: string
| nn
: string
| period_refs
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
: int64 4294967324
: string
| nn
: string
| periods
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
: int64 4294967325
: string
| nn
: string
| serials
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
: int64 4294967326
: string
| nn
: string
| t1_parent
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
: int64 4294967327
: string
| nn
: string
| t2_child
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
: int64 4294967328
: string
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967329
: int64 4294967325
: int64 2
< row
: int64 4294967330
: int64 4294967325
: int64 1
< row
: int64 4294967331
: int64 4294967325
: int64 3
< row
: int64 4294967332
: int64 4294967318
: int64 1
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
< row
: int64 4294967332
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967329
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967330
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967331
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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
< row
: string
| nn_w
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
| nn_s
: string
| nn_w
: string
| []
: null
: null
> commit
< ok

== TestPG18OnlyDefinitions/pg18/metadata_migration_18 pg18#1
> exec
| CREATE SCHEMA nn;
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| ALTER TABLE nn.idents ALTER CONSTRAINT idents_id_not_null NO INHERIT;
| ALTER TABLE nn.keyed ALTER CONSTRAINT keyed_id_nn NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER TABLE "nn"."enf" OWNER TO postgres;
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
| ALTER TABLE "nn"."idents" OWNER TO postgres;
| ALTER TABLE "nn"."keyed" OWNER TO postgres;
| ALTER TABLE "nn"."noinh" OWNER TO postgres;
| ALTER TABLE "nn"."notvalid" OWNER TO postgres;
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| ALTER TABLE "nn"."parted" OWNER TO postgres;
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" FOR VALUES IN ('2');
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE "nn"."period_refs" OWNER TO postgres;
| ALTER TABLE "nn"."periods" OWNER TO postgres;
| ALTER TABLE "nn"."serials" OWNER TO postgres;
| ALTER TABLE "nn"."t1_parent" OWNER TO postgres;
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
| ALTER TABLE "nn"."t2_child" OWNER TO postgres;
| ALTER TABLE "nn"."virt" OWNER TO postgres;
| ALTER TABLE "nn"."parted_a" OWNER TO postgres;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE "nn"."parted_b" OWNER TO postgres;
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| ALTER TABLE nn.parted_b VALIDATE CONSTRAINT parted_x_nv;
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< ok 0 -

== TestPG18OnlyDefinitions/pg18/metadata_migration_18 pg18#2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_pg18only_dump
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_metadata_migration_18
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_multi_file
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_tables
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
: int64 4294967386
: string
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool true
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool true
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
: int64 4294967387
: string
| nn
: string
| enf
: int64 0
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
: int64 4294967388
: string
| nn
: string
| idents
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
: int64 4294967389
: string
| nn
: string
| keyed
: int64 0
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
: int64 4294967390
: string
| nn
: string
| noinh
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
: int64 4294967391
: string
| nn
: string
| notvalid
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
: int64 4294967392
: string
| nn
: string
| parted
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
: int64 4294967393
: string
| nn
: string
| period_refs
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
: int64 4294967394
: string
| nn
: string
| periods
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
: int64 4294967395
: string
| nn
: string
| serials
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
: int64 4294967396
: string
| nn
: string
| t1_parent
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
: int64 4294967397
: string
| nn
: string
| t2_child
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
: int64 4294967398
: string
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967399
: int64 4294967388
: int64 1
< row
: int64 4294967400
: int64 4294967395
: int64 1
< row
: int64 4294967401
: int64 4294967395
: int64 2
< row
: int64 4294967402
: int64 4294967395
: int64 3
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
< row
: int64 4294967399
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967401
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967400
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967402
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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

== TestPG18OnlyDefinitions/pg18/metadata_migration_unknown pg18#1
> exec
| CREATE SCHEMA nn;
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| ALTER TABLE nn.idents ALTER CONSTRAINT idents_id_not_null NO INHERIT;
| ALTER TABLE nn.keyed ALTER CONSTRAINT keyed_id_nn NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER TABLE "nn"."enf" OWNER TO postgres;
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
| ALTER TABLE "nn"."idents" OWNER TO postgres;
| ALTER TABLE "nn"."keyed" OWNER TO postgres;
| ALTER TABLE "nn"."noinh" OWNER TO postgres;
| ALTER TABLE "nn"."notvalid" OWNER TO postgres;
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| ALTER TABLE "nn"."parted" OWNER TO postgres;
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" FOR VALUES IN ('2');
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE "nn"."period_refs" OWNER TO postgres;
| ALTER TABLE "nn"."periods" OWNER TO postgres;
| ALTER TABLE "nn"."serials" OWNER TO postgres;
| ALTER TABLE "nn"."t1_parent" OWNER TO postgres;
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
| ALTER TABLE "nn"."t2_child" OWNER TO postgres;
| ALTER TABLE "nn"."virt" OWNER TO postgres;
| ALTER TABLE "nn"."parted_a" OWNER TO postgres;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE "nn"."parted_b" OWNER TO postgres;
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| ALTER TABLE nn.parted_b VALIDATE CONSTRAINT parted_x_nv;
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< ok 0 -

== TestPG18OnlyDefinitions/pg18/metadata_migration_unknown pg18#2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_pg18only_dump
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_metadata_migration_18
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_metadata_migration_unknown
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_multi_file
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl_migration_18
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_tables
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
: int64 4294967421
: string
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool true
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool true
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
: int64 4294967422
: string
| nn
: string
| enf
: int64 0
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
: int64 4294967423
: string
| nn
: string
| idents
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
: int64 4294967424
: string
| nn
: string
| keyed
: int64 0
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
: int64 4294967425
: string
| nn
: string
| noinh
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
: int64 4294967426
: string
| nn
: string
| notvalid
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
: int64 4294967427
: string
| nn
: string
| parted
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
: int64 4294967428
: string
| nn
: string
| period_refs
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
: int64 4294967429
: string
| nn
: string
| periods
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
: int64 4294967430
: string
| nn
: string
| serials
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
: int64 4294967431
: string
| nn
: string
| t1_parent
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
: int64 4294967432
: string
| nn
: string
| t2_child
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
: int64 4294967433
: string
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967434
: int64 4294967423
: int64 1
< row
: int64 4294967435
: int64 4294967430
: int64 1
< row
: int64 4294967436
: int64 4294967430
: int64 2
< row
: int64 4294967437
: int64 4294967430
: int64 3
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
< row
: int64 4294967434
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967436
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967435
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967437
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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

== TestPG18OnlyDefinitions/pg18/multi_file pg18#1
> exec
| CREATE SCHEMA IF NOT EXISTS "nn";
|
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY (id),
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED,
|     CONSTRAINT "enf_r_fk" FOREIGN KEY ("r") REFERENCES "nn"."enf" ("id") NOT ENFORCED
| );
|
|
| CREATE TABLE "nn"."idents" (
|     "id" integer GENERATED ALWAYS AS IDENTITY
| );
|
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY (id)
| );
|
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
|
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer,
|     CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID
| );
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
|
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer,
|     CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID
| ) PARTITION BY LIST (k);
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (
|     "v" CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID
| ) FOR VALUES IN (1);
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (
|     "x" CONSTRAINT "parted_x_nv" NOT NULL
| ) FOR VALUES IN (2);
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
|
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS)
| );
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
|
|
| CREATE SEQUENCE "nn"."serials_big_seq" AS bigint START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 NO CYCLE CACHE 1;
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
|
|
| CREATE SEQUENCE "nn"."serials_id_seq" AS integer START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 NO CYCLE CACHE 1;
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
|
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
|
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     CONSTRAINT "t2_child_y_not_null" NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
|
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
|
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer,
|     CONSTRAINT "y_nn" NOT NULL "y" NOT VALID
| ) SERVER "nn_s";
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
|
|
|
< error
| 42P01 relation "nn.periods" does not exist
> exec
| CREATE SCHEMA IF NOT EXISTS "nn";
< ok 0 -
> exec
|
|
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
< ok 0 -
> exec
|
|
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
< ok 0 -
> exec
|
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY (id),
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED,
|     CONSTRAINT "enf_r_fk" FOREIGN KEY ("r") REFERENCES "nn"."enf" ("id") NOT ENFORCED
| );
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."idents" (
|     "id" integer GENERATED ALWAYS AS IDENTITY
| );
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY (id)
| );
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer,
|     CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID
| );
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer,
|     CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID
| ) PARTITION BY LIST (k);
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (
|     "v" CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID
| ) FOR VALUES IN (1);
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
< ok 0 -
> exec
|
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (
|     "x" CONSTRAINT "parted_x_nv" NOT NULL
| ) FOR VALUES IN (2);
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
< error
| 42P01 relation "nn.periods" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS)
| );
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
< error
| 42P01 relation "nn.serials_id_seq" does not exist
| position: 67
> exec
|
|
|
| CREATE SEQUENCE "nn"."serials_big_seq" AS bigint START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 NO CYCLE CACHE 1;
< ok 0 -
> exec
|
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
|
| CREATE SEQUENCE "nn"."serials_id_seq" AS integer START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 NO CYCLE CACHE 1;
< ok 0 -
> exec
|
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
< error
| 42P01 relation "nn.serials" does not exist
> exec
|
|
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     CONSTRAINT "t2_child_y_not_null" NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
< ok 0 -
> exec
|
|
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer,
|     CONSTRAINT "y_nn" NOT NULL "y" NOT VALID
| ) SERVER "nn_s";
< ok 0 -
> exec
|
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
< ok 0 -
> exec
|
|
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
< ok 0 -
> exec
|
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
< ok 0 -
> exec
|
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
< ok 0 -

== TestPG18OnlyDefinitions/pg18/multi_file pg18#2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_pg18only_dump
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_multi_file
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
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
: int64 4294967351
: string
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| ft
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
| nn
: string
| ft
: string
| y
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| ft
: string
| x
: string
| x_nn
: bool true
: bool false
: bool false
: bool false
: string
| foreign
< row
: string
| nn
: string
| ft
: string
| y
: string
| y_nn
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool false
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool false
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
| nn
: string
| ft
: string
| omni_pg18only_multi_file
: string
| nn_s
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
| nn
: string
| ft
: string
| []
: int64 4294967352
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
: int64 4294967353
: string
| nn
: string
| enf
: int64 0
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
: int64 4294967354
: string
| nn
: string
| idents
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
: int64 4294967355
: string
| nn
: string
| keyed
: int64 0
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
: int64 4294967356
: string
| nn
: string
| noinh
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
: int64 4294967357
: string
| nn
: string
| notvalid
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
: int64 4294967358
: string
| nn
: string
| parted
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
: int64 4294967359
: string
| nn
: string
| period_refs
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
: int64 4294967360
: string
| nn
: string
| periods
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
: int64 4294967361
: string
| nn
: string
| serials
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
: int64 4294967362
: string
| nn
: string
| t1_parent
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
: int64 4294967363
: string
| nn
: string
| t2_child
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
: int64 4294967364
: string
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967365
: int64 4294967354
: int64 1
< row
: int64 4294967366
: int64 4294967361
: int64 2
< row
: int64 4294967367
: int64 4294967361
: int64 1
< row
: int64 4294967368
: int64 4294967361
: int64 3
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
< row
: int64 4294967365
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967366
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967367
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967368
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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
< row
: string
| nn_w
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
| nn_s
: string
| nn_w
: string
| []
: null
: null
> commit
< ok

== TestPG18OnlyDefinitions/pg18/sdl pg18#1
> exec
| CREATE SCHEMA IF NOT EXISTS "nn";
|
| COMMENT ON SCHEMA "public" IS 'standard public schema';
|
| CREATE FOREIGN DATA WRAPPER "nn_w";
|
| CREATE SERVER "nn_s" FOREIGN DATA WRAPPER "nn_w";
|
| CREATE SEQUENCE "nn"."serials_big_seq" AS bigint START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 NO CYCLE CACHE 1;
|
| CREATE SEQUENCE "nn"."serials_id_seq" AS integer START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 NO CYCLE CACHE 1;
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY (id),
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED,
|     CONSTRAINT "enf_r_fk" FOREIGN KEY ("r") REFERENCES "nn"."enf" ("id") NOT ENFORCED
| );
|
| CREATE TABLE "nn"."idents" (
|     "id" integer GENERATED ALWAYS AS IDENTITY
| );
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY (id)
| );
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer,
|     CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID
| );
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer,
|     CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID
| ) PARTITION BY LIST (k);
|
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (
|     "v" CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID
| ) FOR VALUES IN (1);
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
|
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (
|     "x" CONSTRAINT "parted_x_nv" NOT NULL
| ) FOR VALUES IN (2);
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS)
| );
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange,
|     CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid") REFERENCES "nn"."periods" ("id", PERIOD "valid")
| );
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallserial
| );
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     CONSTRAINT "t2_child_y_not_null" NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
|
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT "x_nn" NOT NULL NO INHERIT,
|     "y" integer,
|     CONSTRAINT "y_nn" NOT NULL "y" NOT VALID
| ) SERVER "nn_s";
|
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
|
|
< ok 0 -

== TestPG18OnlyDefinitions/pg18/sdl pg18#2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_pg18only_dump
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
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
: int64 4294967333
: string
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| ft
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
| nn
: string
| ft
: string
| y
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| ft
: string
| x
: string
| x_nn
: bool true
: bool false
: bool false
: bool false
: string
| foreign
< row
: string
| nn
: string
| ft
: string
| y
: string
| y_nn
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool false
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool false
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
| nn
: string
| ft
: string
| omni_pg18only_sdl
: string
| nn_s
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
| nn
: string
| ft
: string
| []
: int64 4294967334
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
: int64 4294967335
: string
| nn
: string
| enf
: int64 0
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
: int64 4294967336
: string
| nn
: string
| idents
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
: int64 4294967337
: string
| nn
: string
| keyed
: int64 0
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
: int64 4294967338
: string
| nn
: string
| noinh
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
: int64 4294967339
: string
| nn
: string
| notvalid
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
: int64 4294967340
: string
| nn
: string
| parted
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
: int64 4294967341
: string
| nn
: string
| period_refs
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
: int64 4294967342
: string
| nn
: string
| periods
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
: int64 4294967343
: string
| nn
: string
| serials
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
: int64 4294967344
: string
| nn
: string
| t1_parent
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
: int64 4294967345
: string
| nn
: string
| t2_child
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
: int64 4294967346
: string
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967347
: int64 4294967343
: int64 2
< row
: int64 4294967348
: int64 4294967343
: int64 1
< row
: int64 4294967349
: int64 4294967336
: int64 1
< row
: int64 4294967350
: int64 4294967343
: int64 3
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
< row
: int64 4294967349
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967347
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967348
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967350
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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
< row
: string
| nn_w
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
| nn_s
: string
| nn_w
: string
| []
: null
: null
> commit
< ok

== TestPG18OnlyDefinitions/pg18/sdl_migration_18 pg18#1
> exec
| CREATE SCHEMA nn;
| CREATE FOREIGN DATA WRAPPER nn_w;
| CREATE SERVER nn_s FOREIGN DATA WRAPPER nn_w;
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT x_nn NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER nn_s;
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (x CONSTRAINT parted_x_nv NOT NULL) FOR VALUES IN ('2');
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT y_nn NOT NULL y NOT VALID;
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER FOREIGN DATA WRAPPER nn_w OWNER TO postgres;
| ALTER SERVER nn_s OWNER TO postgres;
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< ok 0 -

== TestPG18OnlyDefinitions/pg18/sdl_migration_18 pg18#2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_pg18only_dump
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_metadata_migration_18
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_multi_file
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl_migration_18
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_tables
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
: int64 4294967403
: string
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| ft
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
| nn
: string
| ft
: string
| y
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| ft
: string
| x
: string
| x_nn
: bool true
: bool false
: bool false
: bool false
: string
| foreign
< row
: string
| nn
: string
| ft
: string
| y
: string
| y_nn
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool true
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool true
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
| nn
: string
| ft
: string
| omni_pg18only_sdl_migration_18
: string
| nn_s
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
| nn
: string
| ft
: string
| []
: int64 4294967404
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
: int64 4294967405
: string
| nn
: string
| enf
: int64 0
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
: int64 4294967406
: string
| nn
: string
| idents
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
: int64 4294967407
: string
| nn
: string
| keyed
: int64 0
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
: int64 4294967408
: string
| nn
: string
| noinh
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
: int64 4294967409
: string
| nn
: string
| notvalid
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
: int64 4294967410
: string
| nn
: string
| parted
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
: int64 4294967411
: string
| nn
: string
| period_refs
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
: int64 4294967412
: string
| nn
: string
| periods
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
: int64 4294967413
: string
| nn
: string
| serials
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
: int64 4294967414
: string
| nn
: string
| t1_parent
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
: int64 4294967415
: string
| nn
: string
| t2_child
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
: int64 4294967416
: string
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967417
: int64 4294967406
: int64 1
< row
: int64 4294967418
: int64 4294967413
: int64 1
< row
: int64 4294967419
: int64 4294967413
: int64 2
< row
: int64 4294967420
: int64 4294967413
: int64 3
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
< row
: int64 4294967417
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967419
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967418
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967420
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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
< row
: string
| nn_w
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
| nn_s
: string
| nn_w
: string
| []
: null
: null
> commit
< ok

== TestPG18OnlyDefinitions/pg18/sdl_migration_unknown pg18#1
> exec
| CREATE SCHEMA nn;
| CREATE FOREIGN DATA WRAPPER nn_w;
| CREATE SERVER nn_s FOREIGN DATA WRAPPER nn_w;
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL GENERATED ALWAYS AS IDENTITY
| );
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT keyed_id_nn NOT NULL,
|     CONSTRAINT "keyed_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT b_own NOT NULL NO INHERIT
| );
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST ("k");
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL,
|     CONSTRAINT "periods_pk" PRIMARY KEY ("id", "valid" WITHOUT OVERLAPS)
| );
| CREATE TABLE "nn"."serials" (
|     "id" serial NOT NULL,
|     "big" bigserial CONSTRAINT serials_big_own NOT NULL,
|     "small" smallserial NOT NULL
| );
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT t2_child_y_not_null NOT NULL y
| ) INHERITS ("nn"."t1_parent");
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| CREATE FOREIGN TABLE "nn"."ft" (
|     "x" integer CONSTRAINT x_nn NOT NULL NO INHERIT,
|     "y" integer
| ) SERVER nn_s;
| CREATE TABLE "nn"."parted_a" PARTITION OF "nn"."parted" (v CONSTRAINT parted_a_v_ni NOT NULL NO INHERIT) FOR VALUES IN ('1');
| CREATE TABLE "nn"."parted_b" PARTITION OF "nn"."parted" (x CONSTRAINT parted_x_nv NOT NULL) FOR VALUES IN ('2');
| ALTER TABLE "nn"."t2_child" ADD CONSTRAINT x_own NOT NULL x;
| ALTER FOREIGN TABLE "nn"."ft" ADD CONSTRAINT y_nn NOT NULL y NOT VALID;
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_check CHECK ((r > 0)) NOT ENFORCED;
| ALTER TABLE nn.notvalid ADD CONSTRAINT notvalid_a_nn NOT NULL a NOT VALID;
| ALTER TABLE nn.parted ADD CONSTRAINT parted_x_nv NOT NULL x NOT VALID;
| ALTER TABLE nn.parted_a ADD CONSTRAINT parted_a_w_nv NOT NULL w NOT VALID;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_big_own NO INHERIT;
| ALTER TABLE nn.serials ALTER CONSTRAINT serials_id_not_null NO INHERIT;
| ALTER FOREIGN DATA WRAPPER nn_w OWNER TO postgres;
| ALTER SERVER nn_s OWNER TO postgres;
| COMMENT ON CONSTRAINT "x_nn" ON "nn"."ft" IS 'foreign';
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
| ALTER TABLE nn.enf ADD CONSTRAINT enf_r_fk FOREIGN KEY (r) REFERENCES nn.enf (id) NOT ENFORCED;
| ALTER TABLE nn.period_refs ADD CONSTRAINT period_refs_fk FOREIGN KEY (id, PERIOD valid) REFERENCES nn.periods (id, PERIOD valid)
< ok 0 -

== TestPG18OnlyDefinitions/pg18/sdl_migration_unknown pg18#2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_pg18only_dump
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_metadata_migration_18
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_metadata_migration_unknown
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_multi_file
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl_migration_18
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl_migration_unknown
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_tables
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
: int64 4294967438
: string
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| ft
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
| nn
: string
| ft
: string
| y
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| ft
: string
| x
: string
| x_nn
: bool true
: bool false
: bool false
: bool false
: string
| foreign
< row
: string
| nn
: string
| ft
: string
| y
: string
| y_nn
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool true
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool true
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
| nn
: string
| ft
: string
| omni_pg18only_sdl_migration_unknown
: string
| nn_s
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
| nn
: string
| ft
: string
| []
: int64 4294967439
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
: int64 4294967440
: string
| nn
: string
| enf
: int64 0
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
: int64 4294967441
: string
| nn
: string
| idents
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
: int64 4294967442
: string
| nn
: string
| keyed
: int64 0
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
: int64 4294967443
: string
| nn
: string
| noinh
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
: int64 4294967444
: string
| nn
: string
| notvalid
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
: int64 4294967445
: string
| nn
: string
| parted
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
: int64 4294967446
: string
| nn
: string
| period_refs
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
: int64 4294967447
: string
| nn
: string
| periods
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
: int64 4294967448
: string
| nn
: string
| serials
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
: int64 4294967449
: string
| nn
: string
| t1_parent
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
: int64 4294967450
: string
| nn
: string
| t2_child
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
: int64 4294967451
: string
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967452
: int64 4294967441
: int64 1
< row
: int64 4294967453
: int64 4294967448
: int64 1
< row
: int64 4294967454
: int64 4294967448
: int64 2
< row
: int64 4294967455
: int64 4294967448
: int64 3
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
< row
: int64 4294967452
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967454
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967453
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967455
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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
< row
: string
| nn_w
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
| nn_s
: string
| nn_w
: string
| []
: null
: null
> commit
< ok

== TestPG18OnlyDefinitions/pg18/tables pg18#1
> exec
| CREATE SCHEMA "nn";
| CREATE SEQUENCE "nn"."serials_big_seq"
|     AS bigint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	CACHE 1
| 	NO CYCLE;
|
|
| CREATE SEQUENCE "nn"."serials_id_seq"
|     AS integer
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 2147483647
| 	CACHE 1
| 	NO CYCLE;
|
|
| CREATE SEQUENCE "nn"."serials_small_seq"
|     AS smallint
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 32767
| 	CACHE 1
| 	NO CYCLE;
|
|
| CREATE TABLE "nn"."enf" (
|     "id" integer NOT NULL,
|     "r" integer,
|     CONSTRAINT "enf_r_check" CHECK (r > 0) NOT ENFORCED
| );
|
| ALTER TABLE "nn"."enf" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."enf" ADD CONSTRAINT "enf_pkey" PRIMARY KEY (id);
|
| ALTER TABLE "nn"."enf"
|     ADD CONSTRAINT "enf_r_fk" FOREIGN KEY ("r")
|     REFERENCES "nn"."enf" ("id") NOT ENFORCED;
|
| CREATE TABLE "nn"."idents" (
|     "id" integer NOT NULL NO INHERIT
| );
|
| ALTER TABLE "nn"."idents" OWNER TO "postgres";
|
| ALTER TABLE "nn"."idents" ALTER COLUMN "id" ADD GENERATED ALWAYS AS IDENTITY (
|     SEQUENCE NAME "nn"."idents_id_seq"
|     START WITH 1
|     INCREMENT BY 1
|     MINVALUE 1
|     MAXVALUE 2147483647
|     CACHE 1
| );
|
| CREATE TABLE "nn"."keyed" (
|     "id" integer CONSTRAINT "keyed_id_nn" NOT NULL
| );
|
| ALTER TABLE "nn"."keyed" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."keyed" ADD CONSTRAINT "keyed_pkey" PRIMARY KEY (id);
|
| ALTER TABLE "nn"."keyed" ALTER CONSTRAINT "keyed_id_nn" NO INHERIT;
|
| CREATE TABLE "nn"."noinh" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer CONSTRAINT "b_own" NOT NULL NO INHERIT
| );
|
| ALTER TABLE "nn"."noinh" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "b_own" ON "nn"."noinh" IS 'no inherit';
|
| CREATE TABLE "nn"."notvalid" (
|     "a" integer,
|     "b" integer
| );
|
| ALTER TABLE "nn"."notvalid" ADD CONSTRAINT "notvalid_a_nn" NOT NULL "a" NOT VALID;
|
| ALTER TABLE "nn"."notvalid" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "notvalid_a_nn" ON "nn"."notvalid" IS 'not valid';
|
| CREATE TABLE "nn"."parted" (
|     "k" integer NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer
| ) PARTITION BY LIST (k);
|
| ALTER TABLE "nn"."parted" OWNER TO "postgres";
|
| CREATE TABLE "nn"."parted_a" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer CONSTRAINT "parted_a_v_ni" NOT NULL NO INHERIT,
|     "w" integer,
|     "x" integer
| );
|
| ALTER TABLE "nn"."parted_a" ADD CONSTRAINT "parted_a_w_nv" NOT NULL "w" NOT VALID;
|
| CREATE TABLE "nn"."parted_b" (
|     "k" integer CONSTRAINT "parted_k_not_null" NOT NULL,
|     "v" integer,
|     "w" integer,
|     "x" integer CONSTRAINT "parted_x_nv" NOT NULL
| );
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_a" FOR VALUES IN (1);
|
| ALTER TABLE ONLY "nn"."parted" ATTACH PARTITION "nn"."parted_b" FOR VALUES IN (2);
|
| ALTER TABLE "nn"."parted" ADD CONSTRAINT "parted_x_nv" NOT NULL "x" NOT VALID;
|
| COMMENT ON CONSTRAINT "parted_k_not_null" ON "nn"."parted_a" IS 'copy';
|
| COMMENT ON CONSTRAINT "parted_a_w_nv" ON "nn"."parted_a" IS 'partition not valid';
|
| CREATE TABLE "nn"."periods" (
|     "id" int4range NOT NULL,
|     "valid" daterange NOT NULL
| );
|
| ALTER TABLE "nn"."periods" OWNER TO "postgres";
|
| ALTER TABLE ONLY "nn"."periods" ADD CONSTRAINT "periods_pk" PRIMARY KEY (id, valid WITHOUT OVERLAPS);
|
| CREATE TABLE "nn"."period_refs" (
|     "id" int4range,
|     "valid" daterange
| );
|
| ALTER TABLE "nn"."period_refs" OWNER TO "postgres";
|
| ALTER TABLE "nn"."period_refs"
|     ADD CONSTRAINT "period_refs_fk" FOREIGN KEY ("id", PERIOD "valid")
|     REFERENCES "nn"."periods" ("id", PERIOD "valid");
|
| CREATE TABLE "nn"."serials" (
|     "id" integer DEFAULT nextval('nn.serials_id_seq'::regclass) NOT NULL NO INHERIT,
|     "big" bigint DEFAULT nextval('nn.serials_big_seq'::regclass) CONSTRAINT "serials_big_own" NOT NULL NO INHERIT,
|     "small" smallint DEFAULT nextval('nn.serials_small_seq'::regclass) NOT NULL
| );
|
| ALTER SEQUENCE "nn"."serials_big_seq" OWNED BY "nn"."serials"."big";
|
| ALTER SEQUENCE "nn"."serials_id_seq" OWNED BY "nn"."serials"."id";
|
| ALTER SEQUENCE "nn"."serials_small_seq" OWNED BY "nn"."serials"."small";
|
| ALTER TABLE "nn"."serials" OWNER TO "postgres";
|
| CREATE TABLE "nn"."t1_parent" (
|     "x" integer,
|     "y" integer NOT NULL
| );
|
| ALTER TABLE "nn"."t1_parent" OWNER TO "postgres";
|
| COMMENT ON CONSTRAINT "t1_parent_y_not_null" ON "nn"."t1_parent" IS 'portable';
|
| CREATE TABLE "nn"."t2_child" (
|     CONSTRAINT "x_own" NOT NULL "x",
|     NOT NULL "y"
| ) INHERITS ("nn"."t1_parent");
|
| ALTER TABLE ONLY "nn"."t2_child" ALTER COLUMN "x" DROP DEFAULT;
|
| ALTER TABLE ONLY "nn"."t2_child" ALTER COLUMN "y" DROP DEFAULT;
|
| ALTER TABLE "nn"."t2_child" OWNER TO "postgres";
|
| CREATE TABLE "nn"."virt" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
|
| ALTER TABLE "nn"."virt" OWNER TO "postgres";
|
|
< ok 0 -

== TestPG18OnlyDefinitions/pg18/tables pg18#2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate, pg_catalog.pg_get_userbyid(datdba) as db_owner FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "db_owner" "NAME"
< row
: string
| omni_pg18only_dump
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_empty
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_multi_file
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_source
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_pg18only_tables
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
: int64 4294967369
: string
| nn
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
| nn
: string
| enf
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
| nn
: string
| enf
: string
| r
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
| nn
: string
| idents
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
: string
| ALWAYS
: null
: string
| []
: bool false
< row
: string
| nn
: string
| keyed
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
| nn
: string
| noinh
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
| nn
: string
| noinh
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
| nn
: string
| notvalid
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
| nn
: string
| notvalid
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
| nn
: string
| parted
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
| nn
: string
| parted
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
| nn
: string
| parted
: string
| w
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
| nn
: string
| parted
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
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
| nn
: string
| parted_a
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| w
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| parted_b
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
| nn
: string
| parted_b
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
| nn
: string
| parted_b
: string
| w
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
| nn
: string
| parted_b
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: null
: null
: int64 4
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| id
: string
| int4range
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
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| period_refs
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| id
: string
| int4range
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
| NO
: null
: null
: string
| pg_catalog
: string
| int4range
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| periods
: string
| valid
: string
| daterange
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
| daterange
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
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
| nextval('nn.serials_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| big
: string
| bigint
: null
: int64 64
: int64 0
: null
: null
: int64 2
: string
| nextval('nn.serials_big_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int8
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| serials
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: null
: null
: int64 3
: string
| nextval('nn.serials_small_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int2
: null
: null
: string
| []
: bool false
< row
: string
| nn
: string
| t1_parent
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
| nn
: string
| t1_parent
: string
| y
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
| nn
: string
| t2_child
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
: bool true
< row
: string
| nn
: string
| t2_child
: string
| y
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
: bool true
< row
: string
| nn
: string
| virt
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
| nn
: string
| virt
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
| v
: string
| (a * 2)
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
| nn
: string
| virt
: string
| c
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
| v
: string
| (a + 1)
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
| nn
: string
| enf
: string
| id
: string
| enf_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| idents
: string
| id
: string
| idents_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| keyed
: string
| id
: string
| keyed_id_nn
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| a
: string
| noinh_a_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| noinh
: string
| b
: string
| b_own
: bool true
: bool false
: bool false
: bool false
: string
| no inherit
< row
: string
| nn
: string
| notvalid
: string
| a
: string
| notvalid_a_nn
: bool false
: bool true
: bool false
: bool false
: string
| not valid
< row
: string
| nn
: string
| parted
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool false
: null
< row
: string
| nn
: string
| parted_a
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: string
| copy
< row
: string
| nn
: string
| parted_a
: string
| v
: string
| parted_a_v_ni
: bool true
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_a
: string
| w
: string
| parted_a_w_nv
: bool false
: bool true
: bool false
: bool true
: string
| partition not valid
< row
: string
| nn
: string
| parted_a
: string
| x
: string
| parted_x_nv
: bool false
: bool true
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| k
: string
| parted_k_not_null
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| parted_b
: string
| x
: string
| parted_x_nv
: bool false
: bool false
: bool false
: bool true
: null
< row
: string
| nn
: string
| periods
: string
| id
: string
| periods_id_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| periods
: string
| valid
: string
| periods_valid_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| id
: string
| serials_id_not_null
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| big
: string
| serials_big_own
: bool true
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| serials
: string
| small
: string
| serials_small_not_null
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t1_parent
: string
| y
: string
| t1_parent_y_not_null
: bool false
: bool false
: bool false
: bool false
: string
| portable
< row
: string
| nn
: string
| t2_child
: string
| x
: string
| x_own
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| nn
: string
| t2_child
: string
| y
: string
| t2_child_y_not_null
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
| nn
: string
| enf
: string
| enf_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX enf_pkey ON nn.enf USING btree (id)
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
| nn
: string
| keyed
: string
| keyed_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX keyed_pkey ON nn.keyed USING btree (id)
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
| nn
: string
| periods
: string
| periods_pk
: string
| gist
: bool true
: bool true
: string
| CREATE UNIQUE INDEX periods_pk ON nn.periods USING gist (id, valid)
: string
| {id,valid}
: string
| {range_ops,range_ops}
: string
| {t,t}
: bool true
: null
: string
| 0 0
: bool false
: bool false
: bool true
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
| nn
: string
| enf
: string
| enf_r_check
: string
| CHECK (r > 0) NOT ENFORCED
: null
: bool false
: bool true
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
< row
: string
| nn
: string
| enf
: string
| enf_r_fk
: string
| nn
: string
| enf
: string
| a
: string
| a
: string
| s
: string
| ["r"]
: string
| ["id"]
: null
: bool false
: bool false
: bool true
: string
|
: bool true
: bool false
< row
: string
| nn
: string
| period_refs
: string
| period_refs_fk
: string
| nn
: string
| periods
: string
| a
: string
| a
: string
| s
: string
| ["id","valid"]
: string
| ["id","valid"]
: null
: bool false
: bool false
: bool false
: string
|
: bool false
: bool true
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
< row
: string
| nn
: string
| t2_child
: string
| nn
: string
| t1_parent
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
: int64 4294967370
: string
| nn
: string
| enf
: int64 0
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
: int64 4294967371
: string
| nn
: string
| idents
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
| nn
: string
| keyed
: int64 0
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
: int64 4294967373
: string
| nn
: string
| noinh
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
: int64 4294967374
: string
| nn
: string
| notvalid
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
: int64 4294967375
: string
| nn
: string
| parted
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
| nn
: string
| period_refs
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
: int64 4294967377
: string
| nn
: string
| periods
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
: int64 4294967378
: string
| nn
: string
| serials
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
: int64 4294967379
: string
| nn
: string
| t1_parent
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
: int64 4294967380
: string
| nn
: string
| t2_child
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
: int64 4294967381
: string
| nn
: string
| virt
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
| nn
: string
| parted_a
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (1)
: string
| LIST (k)
: null
: string
| []
< row
: string
| nn
: string
| parted_b
: string
| nn
: string
| parted
: string
| l
: string
| FOR VALUES IN (2)
: string
| LIST (k)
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
< row
: int64 4294967382
: int64 4294967378
: int64 2
< row
: int64 4294967383
: int64 4294967378
: int64 1
< row
: int64 4294967384
: int64 4294967378
: int64 3
< row
: int64 4294967385
: int64 4294967371
: int64 1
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
< row
: int64 4294967385
: string
| nn
: string
| idents_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967382
: string
| nn
: string
| serials_big_seq
: string
| bigint
: int64 1
: int64 1
: int64 9223372036854775807
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967383
: string
| nn
: string
| serials_id_seq
: string
| integer
: int64 1
: int64 1
: int64 2147483647
: int64 1
: bool false
: int64 1
: null
: null
: bool false
< row
: int64 4294967384
: string
| nn
: string
| serials_small_seq
: string
| smallint
: int64 1
: int64 1
: int64 32767
: int64 1
: bool false
: int64 1
: null
: null
: bool false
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
