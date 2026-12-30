-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestSyncViewDependencies default#1
> exec
|
| CREATE SCHEMA app;
| CREATE SCHEMA sales;
| CREATE TABLE app.t (b INT, a INT PRIMARY KEY);
| CREATE TABLE app.s (id INT PRIMARY KEY);
| CREATE TABLE sales.t (id INT PRIMARY KEY);
| CREATE VIEW app.v AS SELECT t.b, t.a, s.id, st.id AS sales_id FROM sales.t st, app.t t, app.s s;
| CREATE VIEW sales.v AS SELECT id FROM sales.t;
| CREATE VIEW app.on_view AS SELECT sales_id FROM app.v;
| CREATE VIEW app.constant AS SELECT 1 AS one;
| CREATE MATERIALIZED VIEW app.mv AS SELECT a FROM app.t;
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
| omni_testsyncviewdependencies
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
| app
: null
< row
: string
| public
: null
< row
: string
| sales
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
| app
: string
| constant
: string
| one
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
| app
: string
| mv
: string
| a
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
| app
: string
| mv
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
| app
: string
| on_view
: string
| sales_id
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
| app
: string
| s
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
| app
: string
| t
: string
| b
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
| app
: string
| t
: string
| a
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
| app
: string
| v
: string
| b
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
| app
: string
| v
: string
| a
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
| app
: string
| v
: string
| id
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
| app
: string
| v
: string
| sales_id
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
| sales
: string
| t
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
| sales
: string
| v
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
| app
: string
| mv
: string
| mv_pkey
: string
| CREATE UNIQUE INDEX mv_pkey ON omni_testsyncviewdependencies.app.mv USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX mv_pkey ON app.mv (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| s
: string
| s_pkey
: string
| CREATE UNIQUE INDEX s_pkey ON omni_testsyncviewdependencies.app.s USING btree (id ASC)
: string
| CREATE UNIQUE INDEX s_pkey ON app.s (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| t
: string
| t_pkey
: string
| CREATE UNIQUE INDEX t_pkey ON omni_testsyncviewdependencies.app.t USING btree (a ASC)
: string
| CREATE UNIQUE INDEX t_pkey ON app.t (a ASC)
: string
| PRIMARY KEY
: null
< row
: string
| sales
: string
| t
: string
| t_pkey
: string
| CREATE UNIQUE INDEX t_pkey ON omni_testsyncviewdependencies.sales.t USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_pkey ON sales.t (id ASC)
: string
| PRIMARY KEY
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
| app
: string
| s
: string
| table
: string
| CREATE TABLE app.s (
| 	id INT8 NOT NULL,
| 	CONSTRAINT s_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| t
: string
| table
: string
| CREATE TABLE app.t (
| 	b INT8 NULL,
| 	a INT8 NOT NULL,
| 	CONSTRAINT t_pkey PRIMARY KEY (a ASC)
| )
< row
: string
| sales
: string
| t
: string
| table
: string
| CREATE TABLE sales.t (
| 	id INT8 NOT NULL,
| 	CONSTRAINT t_pkey PRIMARY KEY (id ASC)
| )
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
| app
: string
| s
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| t
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| sales
: string
| t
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
< row
: string
| app
: string
| constant
: string
| SELECT 1 AS one
: null
< row
: string
| app
: string
| on_view
: string
| SELECT sales_id FROM omni_testsyncviewdependencies.app.v
: null
< row
: string
| app
: string
| v
: string
| SELECT t.b, t.a, s.id, st.id AS sales_id FROM omni_testsyncviewdependencies.sales.t AS st, omni_testsyncviewdependencies.app.t AS t, omni_testsyncviewdependencies.app.s AS s
: null
< row
: string
| sales
: string
| v
: string
| SELECT id FROM omni_testsyncviewdependencies.sales.t
: null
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
< row
: string
| app
: string
| mv
: string
| SELECT a FROM omni_testsyncviewdependencies.app.t
: null
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	pg_attribute.attname as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE pg_attribute.attnum > 0
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| app
: string
| mv
: string
| app
: string
| t
: string
| a
< row
: string
| app
: string
| on_view
: string
| app
: string
| v
: string
| a
< row
: string
| app
: string
| on_view
: string
| app
: string
| v
: string
| b
< row
: string
| app
: string
| on_view
: string
| app
: string
| v
: string
| id
< row
: string
| app
: string
| on_view
: string
| app
: string
| v
: string
| sales_id
< row
: string
| app
: string
| v
: string
| app
: string
| s
: string
| id
< row
: string
| app
: string
| v
: string
| app
: string
| t
: string
| a
< row
: string
| app
: string
| v
: string
| app
: string
| t
: string
| b
< row
: string
| app
: string
| v
: string
| sales
: string
| t
: string
| id
< row
: string
| sales
: string
| v
: string
| sales
: string
| t
: string
| id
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
