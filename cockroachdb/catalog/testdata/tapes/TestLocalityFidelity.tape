-- pin: regions cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestLocalityFidelity regions#1
> exec
| ALTER DATABASE "omni_testlocalityfidelity" SET PRIMARY REGION "us-east1";
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, "R a" crdb_internal_region NOT NULL, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS "R a";
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days') LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.computed (id INT8 PRIMARY KEY, x INT8, crdb_region crdb_internal_region NOT NULL AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| R a
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
| CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END
: string
| s
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 4
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| computed
: string
| computed_pkey
: string
| CREATE UNIQUE INDEX computed_pkey ON omni_testlocalityfidelity.fid_r.computed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX computed_pkey ON fid_r.computed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| fid_r
: string
| computed
: string
| table
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| computed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> query
| SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
| 		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name
< result
< column "descriptor_name" "TEXT"
< column "create_statement" "TEXT"
< row
: string
| child
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT child_t_fkey FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| column_changes
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| computed
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| expiring
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| keyless
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| regions
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| row_kept
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| row_to_default
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| stated_default
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_default
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| to_global
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_row
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_r";
< ok 0 -
> exec
| CREATE TABLE "fid_r"."child" (
|     "id" bigint NOT NULL,
|     "t" bigint,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "child_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."column_changes" (
|     "id" bigint NOT NULL,
|     "R a" public.crdb_internal_region NOT NULL,
|     "b" public.crdb_internal_region NOT NULL,
|     CONSTRAINT "column_changes_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a";
< ok 0 -
> exec
| CREATE TABLE "fid_r"."computed" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     "crdb_region" public.crdb_internal_region AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED NOT NULL,
|     CONSTRAINT "computed_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."expiring" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "expiring_pkey" PRIMARY KEY (id ASC)
| ) WITH (ttl='on', ttl_expire_after='3 days':::INTERVAL) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."keyless" (
|     "x" bigint,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."regions" (
|     "id" bigint NOT NULL,
|     "r" public.crdb_internal_region DEFAULT 'us-east1',
|     CONSTRAINT "regions_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_r"."row_kept" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "row_kept_pkey" PRIMARY KEY (id ASC) USING HASH WITH ('bucket_count' = 16)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."row_to_default" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "row_to_default_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE (x > 1);
< ok 0 -
> exec
| CREATE TABLE "fid_r"."stated_default" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "stated_default_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_r"."to_default" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "to_default_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."to_global" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "to_global_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_r"."to_row" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     CONSTRAINT "to_row_pkey" PRIMARY KEY (id ASC),
|     FAMILY "f1" ("id"),
|     FAMILY "f2" ("x")
| );
< ok 0 -
> exec
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC);
< ok 0 -
> exec
| CREATE TABLE "fid_r"."to_table" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "to_table_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_r"."child"
|     ADD CONSTRAINT "child_t_fkey" FOREIGN KEY ("t")
|     REFERENCES "fid_r"."to_table" ("id");
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| R a
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
| CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END
: string
| s
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| computed
: string
| computed_pkey
: string
| CREATE UNIQUE INDEX computed_pkey ON omni_testlocalityfidelity.fid_r.computed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX computed_pkey ON fid_r.computed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| fid_r
: string
| computed
: string
| table
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| computed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> query
| SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
| 		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name
< result
< column "descriptor_name" "TEXT"
< column "create_statement" "TEXT"
< row
: string
| child
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT child_t_fkey FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| column_changes
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| computed
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| expiring
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| keyless
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| regions
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| row_kept
: string
| CREATE TABLE fid_r.row_kept (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| row_to_default
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| stated_default
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_default
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| to_global
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_row
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY TABLE IN "us-east1";
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| ALTER TABLE fid_r.to_row SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1);
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8, y INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS b;
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days');
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.created (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| y
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testlocalityfidelity.fid_r.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_r.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| fid_r
: string
| created
: string
| table
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> query
| SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
| 		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name
< result
< column "descriptor_name" "TEXT"
< column "create_statement" "TEXT"
< row
: string
| child
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT child_t_fkey FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| column_changes
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| created
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| expiring
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| keyless
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| regions
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| row_kept
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| row_to_default
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| stated_default
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_default
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_global
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| to_row
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| to_table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_r";
< ok 0 -
> exec
| CREATE TABLE "fid_r"."child" (
|     "id" bigint NOT NULL,
|     "t" bigint,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "child_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."column_changes" (
|     "id" bigint NOT NULL,
|     "b" public.crdb_internal_region NOT NULL,
|     CONSTRAINT "column_changes_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."created" (
|     "id" bigint NOT NULL,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "created_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."expiring" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "expiring_pkey" PRIMARY KEY (id ASC)
| ) WITH (ttl='on', ttl_expire_after='3 days':::INTERVAL);
< ok 0 -
> exec
| CREATE TABLE "fid_r"."keyless" (
|     "x" bigint
| ) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."regions" (
|     "id" bigint NOT NULL,
|     "r" public.crdb_internal_region DEFAULT 'us-east1',
|     CONSTRAINT "regions_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_r"."row_kept" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     "y" bigint,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "row_kept_pkey" PRIMARY KEY (id ASC) USING HASH WITH ('bucket_count' = 16)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."row_to_default" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     CONSTRAINT "row_to_default_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE (x > 1);
< ok 0 -
> exec
| CREATE TABLE "fid_r"."stated_default" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "stated_default_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_r"."to_default" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "to_default_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_r"."to_global" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "to_global_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."to_row" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "to_row_pkey" PRIMARY KEY (id ASC),
|     FAMILY "f1" ("id", "crdb_region"),
|     FAMILY "f2" ("x")
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC);
< ok 0 -
> exec
| CREATE TABLE "fid_r"."to_table" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     CONSTRAINT "to_table_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1";
< ok 0 -
> exec
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_r"."child"
|     ADD CONSTRAINT "child_t_fkey" FOREIGN KEY ("t")
|     REFERENCES "fid_r"."to_table" ("id");
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| y
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 4
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testlocalityfidelity.fid_r.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_r.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| fid_r
: string
| created
: string
| table
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> query
| SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
| 		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name
< result
< column "descriptor_name" "TEXT"
< column "create_statement" "TEXT"
< row
: string
| child
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT child_t_fkey FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| column_changes
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| created
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| expiring
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| keyless
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| regions
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| row_kept
: string
| CREATE TABLE fid_r.row_kept (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| row_to_default
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| stated_default
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_default
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_global
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| to_row
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| to_table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY TABLE IN "us-east1";
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| ALTER TABLE fid_r.to_row SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1);
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8, y INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS b;
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days');
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.created (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| y
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testlocalityfidelity.fid_r.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_r.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| fid_r
: string
| created
: string
| table
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> query
| SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
| 		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name
< result
< column "descriptor_name" "TEXT"
< column "create_statement" "TEXT"
< row
: string
| child
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT child_t_fkey FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| column_changes
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| created
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| expiring
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| keyless
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| regions
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| row_kept
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| row_to_default
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| stated_default
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_default
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_global
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| to_row
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| to_table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, "R a" crdb_internal_region NOT NULL, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS "R a";
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days') LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.computed (id INT8 PRIMARY KEY, x INT8, crdb_region crdb_internal_region NOT NULL AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| R a
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
| CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END
: string
| s
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 4
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| computed
: string
| computed_pkey
: string
| CREATE UNIQUE INDEX computed_pkey ON omni_testlocalityfidelity.fid_r.computed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX computed_pkey ON fid_r.computed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| fid_r
: string
| computed
: string
| table
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| computed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> exec
| ALTER TABLE "fid_r"."column_changes" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_to_default" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| DROP TABLE "fid_r"."computed";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" DROP COLUMN "R a";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" DROP COLUMN "crdb_region";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_to_default" DROP COLUMN "crdb_region";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" DROP COLUMN "crdb_region";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" SET LOCALITY REGIONAL BY ROW AS b;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."expiring" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" SET LOCALITY GLOBAL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_kept" ADD COLUMN "y" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_default" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_global" SET LOCALITY GLOBAL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_row" ADD COLUMN "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_row" SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" SET LOCALITY REGIONAL BY TABLE IN "us-east1";
< ok 0 -
> exec
| CREATE TABLE "fid_r"."created" (
|     "id" bigint NOT NULL,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "created_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 4
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| y
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testlocalityfidelity.fid_r.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_r.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| fid_r
: string
| created
: string
| table
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	y INT8 NULL,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY TABLE IN "us-east1";
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| ALTER TABLE fid_r.to_row SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1);
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8, y INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS b;
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days');
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.created (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| y
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testlocalityfidelity.fid_r.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_r.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| fid_r
: string
| created
: string
| table
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> query
| SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
| 		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name
< result
< column "descriptor_name" "TEXT"
< column "create_statement" "TEXT"
< row
: string
| child
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT child_t_fkey FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| column_changes
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| created
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| expiring
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| keyless
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| regions
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| row_kept
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| row_to_default
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| stated_default
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_default
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_global
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| to_row
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| to_table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, "R a" crdb_internal_region NOT NULL, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS "R a";
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days') LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.computed (id INT8 PRIMARY KEY, x INT8, crdb_region crdb_internal_region NOT NULL AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| R a
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
| CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END
: string
| s
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 4
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| computed
: string
| computed_pkey
: string
| CREATE UNIQUE INDEX computed_pkey ON omni_testlocalityfidelity.fid_r.computed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX computed_pkey ON fid_r.computed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| fid_r
: string
| computed
: string
| table
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| computed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> exec
| ALTER TABLE "fid_r"."to_table" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_to_default" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| DROP TABLE "fid_r"."computed";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" DROP COLUMN "crdb_region";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_to_default" DROP COLUMN "crdb_region";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" DROP COLUMN "R a";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" DROP COLUMN "crdb_region";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_global" SET LOCALITY GLOBAL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_default" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" SET LOCALITY REGIONAL BY TABLE IN "us-east1";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_row" ADD COLUMN "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_row" SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_kept" ADD COLUMN "y" INT8;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" SET LOCALITY REGIONAL BY ROW AS b;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" SET LOCALITY GLOBAL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."expiring" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."created" (
|     "id" INT8 NOT NULL,
|     "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL,
|     CONSTRAINT "created_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 4
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| y
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testlocalityfidelity.fid_r.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_r.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| fid_r
: string
| created
: string
| table
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	y INT8 NULL,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, "R a" crdb_internal_region NOT NULL, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS "R a";
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days') LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.computed (id INT8 PRIMARY KEY, x INT8, crdb_region crdb_internal_region NOT NULL AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| R a
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
| CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END
: string
| s
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 4
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| computed
: string
| computed_pkey
: string
| CREATE UNIQUE INDEX computed_pkey ON omni_testlocalityfidelity.fid_r.computed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX computed_pkey ON fid_r.computed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| fid_r
: string
| computed
: string
| table
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| computed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> query
| SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
| 		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name
< result
< column "descriptor_name" "TEXT"
< column "create_statement" "TEXT"
< row
: string
| child
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT child_t_fkey FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| column_changes
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| computed
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| expiring
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| keyless
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| regions
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| row_kept
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| row_to_default
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| stated_default
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_default
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| to_global
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_row
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY TABLE IN "us-east1";
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| ALTER TABLE fid_r.to_row SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1);
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8, y INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS b;
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days');
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.created (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| y
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testlocalityfidelity.fid_r.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_r.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| fid_r
: string
| created
: string
| table
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> exec
| ALTER TABLE "fid_r"."to_row" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| DROP TABLE "fid_r"."created";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_kept" DROP COLUMN "y";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_row" DROP COLUMN "crdb_region";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" ADD COLUMN "R a" public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" SET LOCALITY REGIONAL BY ROW AS "R a";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."expiring" SET LOCALITY GLOBAL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" ADD COLUMN "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_to_default" ADD COLUMN "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_to_default" SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_default" SET LOCALITY GLOBAL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_global" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" ADD COLUMN "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."computed" (
|     "id" bigint NOT NULL,
|     "x" bigint,
|     "crdb_region" public.crdb_internal_region AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED NOT NULL,
|     CONSTRAINT "computed_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| R a
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
| CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END
: string
| s
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| computed
: string
| computed_pkey
: string
| CREATE UNIQUE INDEX computed_pkey ON omni_testlocalityfidelity.fid_r.computed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX computed_pkey ON fid_r.computed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| fid_r
: string
| computed
: string
| table
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| computed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, "R a" crdb_internal_region NOT NULL, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS "R a";
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days') LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.computed (id INT8 PRIMARY KEY, x INT8, crdb_region crdb_internal_region NOT NULL AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| R a
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
| CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END
: string
| s
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 4
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| computed
: string
| computed_pkey
: string
| CREATE UNIQUE INDEX computed_pkey ON omni_testlocalityfidelity.fid_r.computed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX computed_pkey ON fid_r.computed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| fid_r
: string
| computed
: string
| table
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| computed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> query
| SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
| 		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name
< result
< column "descriptor_name" "TEXT"
< column "create_statement" "TEXT"
< row
: string
| child
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT child_t_fkey FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| column_changes
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| computed
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| expiring
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| keyless
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| regions
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| row_kept
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| row_to_default
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| stated_default
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_default
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| to_global
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_row
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| to_table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_r;
< ok 0 -
> exec
| CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY TABLE IN "us-east1";
< ok 0 -
> exec
| CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
< ok 0 -
> exec
| ALTER TABLE fid_r.to_row SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1);
< ok 0 -
> exec
| CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8, y INT8) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS b;
< ok 0 -
> exec
| CREATE TABLE fid_r.keyless (x INT8) LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days');
< ok 0 -
> exec
| CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
< ok 0 -
> exec
| CREATE TABLE fid_r.created (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| created
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| y
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testlocalityfidelity.fid_r.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_r.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS b
< row
: string
| fid_r
: string
| created
: string
| table
: string
| CREATE TABLE fid_r.created (
| 	id INT8 NOT NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	y INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id, crdb_region),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY TABLE IN "us-east1"
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> exec
| ALTER TABLE "fid_r"."to_row" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| DROP TABLE "fid_r"."created";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_row" DROP COLUMN "crdb_region";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_kept" DROP COLUMN "y";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_global" SET LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_default" SET LOCALITY GLOBAL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" ADD COLUMN "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."to_table" SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_to_default" ADD COLUMN "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."row_to_default" SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" ADD COLUMN "R a" public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."column_changes" SET LOCALITY REGIONAL BY ROW AS "R a";
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" ADD COLUMN "crdb_region" public.crdb_internal_region NOT VISIBLE DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."keyless" SET LOCALITY REGIONAL BY ROW;
< ok 0 -
> exec
| ALTER TABLE "fid_r"."expiring" SET LOCALITY GLOBAL;
< ok 0 -
> exec
| CREATE TABLE "fid_r"."computed" (
|     "id" INT8 NOT NULL,
|     "x" INT8,
|     "crdb_region" public.crdb_internal_region AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED NOT NULL,
|     CONSTRAINT "computed_pkey" PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testlocalityfidelity
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| fid_r
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| t
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| child
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| b
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| column_changes
: string
| R a
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| computed
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
| CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END
: string
| s
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| expiring
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| keyless
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| regions
: string
| r
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'us-east1'
: string
| YES
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_internal_id_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16)
: string
| v
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_kept
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| row_to_default
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| stated_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_default
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_global
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_row
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_r
: string
| to_table
: string
| crdb_region
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| default_to_database_primary_region(gateway_region())::public.crdb_internal_region
: string
| NO
: null
: string
| public
: string
| crdb_internal_region
: null
: string
| YES
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testlocalityfidelity.fid_r.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_r.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| column_changes
: string
| column_changes_pkey
: string
| CREATE UNIQUE INDEX column_changes_pkey ON omni_testlocalityfidelity.fid_r.column_changes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX column_changes_pkey ON fid_r.column_changes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| computed
: string
| computed_pkey
: string
| CREATE UNIQUE INDEX computed_pkey ON omni_testlocalityfidelity.fid_r.computed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX computed_pkey ON fid_r.computed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testlocalityfidelity.fid_r.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_r.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testlocalityfidelity.fid_r.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_r.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| regions
: string
| regions_pkey
: string
| CREATE UNIQUE INDEX regions_pkey ON omni_testlocalityfidelity.fid_r.regions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX regions_pkey ON fid_r.regions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_kept
: string
| row_kept_pkey
: string
| CREATE UNIQUE INDEX row_kept_pkey ON omni_testlocalityfidelity.fid_r.row_kept USING btree (id ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE UNIQUE INDEX row_kept_pkey ON fid_r.row_kept (id ASC) USING HASH WITH (bucket_count=16)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_pkey
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX row_to_default_pkey ON fid_r.row_to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| row_to_default
: string
| row_to_default_x_idx
: string
| CREATE INDEX row_to_default_x_idx ON omni_testlocalityfidelity.fid_r.row_to_default USING btree (x ASC) WHERE (x > 1)
: string
| CREATE INDEX row_to_default_x_idx ON fid_r.row_to_default (x ASC) WHERE x > 1:::INT8
: null
: null
< row
: string
| fid_r
: string
| stated_default
: string
| stated_default_pkey
: string
| CREATE UNIQUE INDEX stated_default_pkey ON omni_testlocalityfidelity.fid_r.stated_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stated_default_pkey ON fid_r.stated_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_default
: string
| to_default_pkey
: string
| CREATE UNIQUE INDEX to_default_pkey ON omni_testlocalityfidelity.fid_r.to_default USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_default_pkey ON fid_r.to_default (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_global
: string
| to_global_pkey
: string
| CREATE UNIQUE INDEX to_global_pkey ON omni_testlocalityfidelity.fid_r.to_global USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_global_pkey ON fid_r.to_global (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_pkey
: string
| CREATE UNIQUE INDEX to_row_pkey ON omni_testlocalityfidelity.fid_r.to_row USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_row_pkey ON fid_r.to_row (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_row
: string
| to_row_x_key
: string
| CREATE UNIQUE INDEX to_row_x_key ON omni_testlocalityfidelity.fid_r.to_row USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_row_x_key ON fid_r.to_row (x ASC)
: null
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_pkey
: string
| CREATE UNIQUE INDEX to_table_pkey ON omni_testlocalityfidelity.fid_r.to_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX to_table_pkey ON fid_r.to_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_r
: string
| to_table
: string
| to_table_x_key
: string
| CREATE UNIQUE INDEX to_table_x_key ON omni_testlocalityfidelity.fid_r.to_table USING btree (x ASC)
: string
| CREATE UNIQUE INDEX to_table_x_key ON fid_r.to_table (x ASC)
: null
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| table
: string
| CREATE TABLE fid_r.child (
| 	id INT8 NOT NULL,
| 	t INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| column_changes
: string
| table
: string
| CREATE TABLE fid_r.column_changes (
| 	id INT8 NOT NULL,
| 	b public.crdb_internal_region NOT NULL,
| 	"R a" public.crdb_internal_region NOT NULL,
| 	CONSTRAINT column_changes_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW AS "R a"
< row
: string
| fid_r
: string
| computed
: string
| table
: string
| CREATE TABLE fid_r.computed (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT NULL AS (CASE WHEN x > 0:::INT8 THEN 'us-east1':::public.crdb_internal_region ELSE 'us-east1':::public.crdb_internal_region END) STORED,
| 	CONSTRAINT computed_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_r.expiring (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_r.keyless (
| 	x INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| regions
: string
| table
: string
| CREATE TABLE fid_r.regions (
| 	id INT8 NOT NULL,
| 	r public.crdb_internal_region NULL DEFAULT 'us-east1':::public.crdb_internal_region,
| 	CONSTRAINT regions_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| row_kept
: string
| table
: string
| CREATE TABLE fid_r.row_kept (
| 	crdb_internal_id_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 16:::INT8)) VIRTUAL,
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_kept_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=16)
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| row_to_default
: string
| table
: string
| CREATE TABLE fid_r.row_to_default (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT row_to_default_pkey PRIMARY KEY (id ASC),
| 	INDEX row_to_default_x_idx (x ASC) WHERE x > 1:::INT8
| ) LOCALITY REGIONAL BY ROW
< row
: string
| fid_r
: string
| stated_default
: string
| table
: string
| CREATE TABLE fid_r.stated_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT stated_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_default
: string
| table
: string
| CREATE TABLE fid_r.to_default (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_default_pkey PRIMARY KEY (id ASC)
| ) LOCALITY GLOBAL
< row
: string
| fid_r
: string
| to_global
: string
| table
: string
| CREATE TABLE fid_r.to_global (
| 	id INT8 NOT NULL,
| 	CONSTRAINT to_global_pkey PRIMARY KEY (id ASC)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_row
: string
| table
: string
| CREATE TABLE fid_r.to_row (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	CONSTRAINT to_row_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_row_x_key (x ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (x)
| ) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION
< row
: string
| fid_r
: string
| to_table
: string
| table
: string
| CREATE TABLE fid_r.to_table (
| 	id INT8 NOT NULL,
| 	x INT8 NULL,
| 	crdb_region public.crdb_internal_region NOT VISIBLE NOT NULL DEFAULT default_to_database_primary_region(gateway_region())::public.crdb_internal_region,
| 	CONSTRAINT to_table_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX to_table_x_key (x ASC)
| ) LOCALITY REGIONAL BY ROW
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| fid_r
: string
| row_kept
: string
| check_crdb_internal_id_shard_16
: string
| CHECK ((crdb_internal_id_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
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
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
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
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| fid_r
: string
| child
: string
| child_t_fkey
: string
| fid_r
: string
| to_table
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (t) REFERENCES fid_r.to_table(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| fid_r
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| column_changes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| computed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_r
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| regions
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_kept
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| row_to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| stated_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_default
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_global
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_row
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_r
: string
| to_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| public
: string
| crdb_internal_region
: string
| us-east1
: null
: bool true
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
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
> commit
< ok
> exec
| DROP SCHEMA fid_r CASCADE;
< ok 0 -
