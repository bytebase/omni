-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16

== TestSyncedRowSecurityMigrates/default default#1
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| ALTER TABLE rls.only_enabled DISABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets NO FORCE ROW LEVEL SECURITY;
| ALTER TABLE rls.lookup ENABLE ROW LEVEL SECURITY;
| DROP POLICY "p upd" ON rls.secrets;
| ALTER POLICY p_read ON rls.secrets TO pg_monitor USING (owner_name = session_user);
| DROP POLICY p_write ON rls.secrets;
| CREATE POLICY p_write ON rls.secrets FOR INSERT TO pg_monitor WITH CHECK (rls.allowed(body));
| CREATE POLICY lookup_p ON rls.lookup AS RESTRICTIVE USING (rls.allowed(k));
| COMMENT ON POLICY p_read ON rls.secrets IS 'mine';
| ALTER TABLE rls.cache SET LOGGED;
| ALTER TABLE rls.lookup_ref SET UNLOGGED;
| ALTER TABLE rls.lookup SET UNLOGGED;
| CREATE UNLOGGED TABLE rls.fresh (id serial PRIMARY KEY, note text);
| ALTER TABLE rls.fresh ENABLE ROW LEVEL SECURITY;
| CREATE POLICY fresh_p ON rls.fresh FOR SELECT USING (rls.allowed(note));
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
| omni_rls_forward_target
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
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967298
: string
| rls
: string
| cache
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
: int64 4294967299
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967300
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967301
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967302
: string
| rls
: string
| only_enabled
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
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967304
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967305
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967306
: int64 4294967298
: int64 2
< row
: int64 4294967307
: int64 4294967299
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
: int64 4294967306
: string
| rls
: string
| cache_n_seq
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
: int64 4294967307
: string
| rls
: string
| fresh_id_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/default default#2
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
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
: int64 4294967308
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967309
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967310
: string
| rls
: string
| lookup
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
: int64 4294967311
: string
| rls
: string
| lookup_ref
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
: int64 4294967312
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967313
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967314
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967315
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967316
: int64 4294967309
: int64 2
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
: int64 4294967316
: string
| rls
: string
| cache_n_seq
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
: bool true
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
> exec
| DROP POLICY "p upd" ON "rls"."secrets";
| DROP POLICY "p_write" ON "rls"."secrets";
| ALTER SEQUENCE "rls"."cache_n_seq" SET LOGGED;
| CREATE UNLOGGED TABLE "rls"."fresh" (
|     "id" serial NOT NULL,
|     "note" text,
|     CONSTRAINT "fresh_pkey" PRIMARY KEY ("id")
| );
| ALTER TABLE "rls"."cache" SET LOGGED;
| ALTER TABLE "rls"."lookup_ref" SET UNLOGGED;
| ALTER TABLE "rls"."lookup" SET UNLOGGED;
| ALTER TABLE "rls"."fresh" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."lookup" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."only_enabled" DISABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."secrets" NO FORCE ROW LEVEL SECURITY;
| CREATE POLICY "lookup_p" ON "rls"."lookup" AS RESTRICTIVE TO PUBLIC USING (rls.allowed(k));
| ALTER POLICY "p_read" ON "rls"."secrets" TO "pg_monitor" USING ((owner_name = SESSION_USER));
| CREATE POLICY "p_write" ON "rls"."secrets" FOR INSERT TO "pg_monitor" WITH CHECK (rls.allowed(body));
| ALTER TABLE "rls"."fresh" OWNER TO postgres;
| CREATE POLICY "fresh_p" ON "rls"."fresh" FOR SELECT TO PUBLIC USING (rls.allowed(note));
| COMMENT ON POLICY "p_read" ON "rls"."secrets" IS 'mine'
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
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
: int64 4294967308
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967309
: string
| rls
: string
| cache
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
: int64 4294967317
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967310
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967311
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967312
: string
| rls
: string
| only_enabled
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
: int64 4294967313
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967314
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967315
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967316
: int64 4294967309
: int64 2
< row
: int64 4294967318
: int64 4294967317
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
: int64 4294967316
: string
| rls
: string
| cache_n_seq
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
: int64 4294967318
: string
| rls
: string
| fresh_id_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/default default#3
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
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
: int64 4294967319
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967320
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967321
: string
| rls
: string
| lookup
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
: int64 4294967322
: string
| rls
: string
| lookup_ref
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
: int64 4294967323
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967324
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967325
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967326
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967327
: int64 4294967320
: int64 2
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
: int64 4294967327
: string
| rls
: string
| cache_n_seq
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
: bool true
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
> exec
| DROP POLICY "p upd" ON "rls"."secrets";
| DROP POLICY "p_write" ON "rls"."secrets";
| ALTER SEQUENCE "rls"."cache_n_seq" SET LOGGED;
| CREATE UNLOGGED TABLE "rls"."fresh" (
|     "id" serial NOT NULL,
|     "note" text,
|     CONSTRAINT "fresh_pkey" PRIMARY KEY ("id")
| );
| ALTER TABLE "rls"."cache" SET LOGGED;
| ALTER TABLE "rls"."lookup_ref" SET UNLOGGED;
| ALTER TABLE "rls"."lookup" SET UNLOGGED;
| ALTER TABLE "rls"."fresh" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."lookup" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."only_enabled" DISABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."secrets" NO FORCE ROW LEVEL SECURITY;
| CREATE POLICY "fresh_p" ON "rls"."fresh" FOR SELECT TO PUBLIC USING (rls.allowed(note));
| CREATE POLICY "lookup_p" ON "rls"."lookup" AS RESTRICTIVE TO PUBLIC USING (rls.allowed(k));
| ALTER POLICY "p_read" ON "rls"."secrets" TO "pg_monitor" USING ((owner_name = SESSION_USER));
| CREATE POLICY "p_write" ON "rls"."secrets" FOR INSERT TO "pg_monitor" WITH CHECK (rls.allowed(body));
| COMMENT ON POLICY "p_read" ON "rls"."secrets" IS 'mine'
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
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
: int64 4294967319
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967320
: string
| rls
: string
| cache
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
: int64 4294967328
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967321
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967322
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967323
: string
| rls
: string
| only_enabled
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
: int64 4294967324
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967325
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967326
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967327
: int64 4294967320
: int64 2
< row
: int64 4294967329
: int64 4294967328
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
: int64 4294967327
: string
| rls
: string
| cache_n_seq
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
| rls
: string
| fresh_id_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/default default#4
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 4294967330
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967331
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967332
: string
| rls
: string
| lookup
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
: int64 4294967333
: string
| rls
: string
| lookup_ref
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
: int64 4294967334
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967335
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967336
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967337
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967338
: int64 4294967331
: int64 2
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
: int64 4294967338
: string
| rls
: string
| cache_n_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/default default#5
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| ALTER TABLE rls.only_enabled DISABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets NO FORCE ROW LEVEL SECURITY;
| ALTER TABLE rls.lookup ENABLE ROW LEVEL SECURITY;
| DROP POLICY "p upd" ON rls.secrets;
| ALTER POLICY p_read ON rls.secrets TO pg_monitor USING (owner_name = session_user);
| DROP POLICY p_write ON rls.secrets;
| CREATE POLICY p_write ON rls.secrets FOR INSERT TO pg_monitor WITH CHECK (rls.allowed(body));
| CREATE POLICY lookup_p ON rls.lookup AS RESTRICTIVE USING (rls.allowed(k));
| COMMENT ON POLICY p_read ON rls.secrets IS 'mine';
| ALTER TABLE rls.cache SET LOGGED;
| ALTER TABLE rls.lookup_ref SET UNLOGGED;
| ALTER TABLE rls.lookup SET UNLOGGED;
| CREATE UNLOGGED TABLE rls.fresh (id serial PRIMARY KEY, note text);
| ALTER TABLE rls.fresh ENABLE ROW LEVEL SECURITY;
| CREATE POLICY fresh_p ON rls.fresh FOR SELECT USING (rls.allowed(note));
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 4294967339
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967340
: string
| rls
: string
| cache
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
: int64 4294967341
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967342
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967343
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967344
: string
| rls
: string
| only_enabled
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
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967346
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967347
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967348
: int64 4294967340
: int64 2
< row
: int64 4294967349
: int64 4294967341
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
: int64 4294967348
: string
| rls
: string
| cache_n_seq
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
: int64 4294967349
: string
| rls
: string
| fresh_id_seq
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
: bool true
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
> exec
| DROP POLICY "lookup_p" ON "rls"."lookup";
| DROP POLICY "p_write" ON "rls"."secrets";
| DROP TABLE "rls"."fresh" CASCADE;
| ALTER SEQUENCE "rls"."cache_n_seq" SET UNLOGGED;
| ALTER TABLE "rls"."cache" SET UNLOGGED;
| ALTER TABLE "rls"."lookup" SET LOGGED;
| ALTER TABLE "rls"."lookup_ref" SET LOGGED;
| ALTER TABLE "rls"."lookup" DISABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."only_enabled" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."secrets" FORCE ROW LEVEL SECURITY;
| CREATE POLICY "p upd" ON "rls"."secrets" FOR UPDATE TO PUBLIC USING ((id > 0)) WITH CHECK ((id > 1));
| ALTER POLICY "p_read" ON "rls"."secrets" TO PUBLIC USING ((owner_name = CURRENT_USER));
| CREATE POLICY "p_write" ON "rls"."secrets" AS RESTRICTIVE FOR INSERT TO PUBLIC WITH CHECK (rls.allowed(body));
| COMMENT ON POLICY "p_read" ON "rls"."secrets" IS 'owner''s rows'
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 4294967339
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967340
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967342
: string
| rls
: string
| lookup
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
| rls
: string
| lookup_ref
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
: int64 4294967344
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967345
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967346
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967347
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967348
: int64 4294967340
: int64 2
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
: int64 4294967348
: string
| rls
: string
| cache_n_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/default default#6
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| ALTER TABLE rls.only_enabled DISABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets NO FORCE ROW LEVEL SECURITY;
| ALTER TABLE rls.lookup ENABLE ROW LEVEL SECURITY;
| DROP POLICY "p upd" ON rls.secrets;
| ALTER POLICY p_read ON rls.secrets TO pg_monitor USING (owner_name = session_user);
| DROP POLICY p_write ON rls.secrets;
| CREATE POLICY p_write ON rls.secrets FOR INSERT TO pg_monitor WITH CHECK (rls.allowed(body));
| CREATE POLICY lookup_p ON rls.lookup AS RESTRICTIVE USING (rls.allowed(k));
| COMMENT ON POLICY p_read ON rls.secrets IS 'mine';
| ALTER TABLE rls.cache SET LOGGED;
| ALTER TABLE rls.lookup_ref SET UNLOGGED;
| ALTER TABLE rls.lookup SET UNLOGGED;
| CREATE UNLOGGED TABLE rls.fresh (id serial PRIMARY KEY, note text);
| ALTER TABLE rls.fresh ENABLE ROW LEVEL SECURITY;
| CREATE POLICY fresh_p ON rls.fresh FOR SELECT USING (rls.allowed(note));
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 4294967350
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967351
: string
| rls
: string
| cache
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
: int64 4294967352
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967353
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967354
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967355
: string
| rls
: string
| only_enabled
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
: int64 4294967356
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967357
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967358
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967359
: int64 4294967351
: int64 2
< row
: int64 4294967360
: int64 4294967352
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
: int64 4294967359
: string
| rls
: string
| cache_n_seq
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
: int64 4294967360
: string
| rls
: string
| fresh_id_seq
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
: bool true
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
> exec
| DROP POLICY "lookup_p" ON "rls"."lookup";
| DROP POLICY "p_write" ON "rls"."secrets";
| DROP TABLE "rls"."fresh" CASCADE;
| ALTER SEQUENCE "rls"."cache_n_seq" SET UNLOGGED;
| ALTER TABLE "rls"."cache" SET UNLOGGED;
| ALTER TABLE "rls"."lookup" SET LOGGED;
| ALTER TABLE "rls"."lookup_ref" SET LOGGED;
| ALTER TABLE "rls"."lookup" DISABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."only_enabled" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."secrets" FORCE ROW LEVEL SECURITY;
| CREATE POLICY "p upd" ON "rls"."secrets" FOR UPDATE TO PUBLIC USING ((id > 0)) WITH CHECK ((id > 1));
| ALTER POLICY "p_read" ON "rls"."secrets" TO PUBLIC USING ((owner_name = CURRENT_USER));
| CREATE POLICY "p_write" ON "rls"."secrets" AS RESTRICTIVE FOR INSERT TO PUBLIC WITH CHECK (rls.allowed(body));
| COMMENT ON POLICY "p_read" ON "rls"."secrets" IS 'owner''s rows'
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 4294967350
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967351
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967353
: string
| rls
: string
| lookup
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
: int64 4294967354
: string
| rls
: string
| lookup_ref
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
: int64 4294967355
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967356
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967357
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967358
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967359
: int64 4294967351
: int64 2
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
: int64 4294967359
: string
| rls
: string
| cache_n_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/pg16 pg16#1
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| ALTER TABLE rls.only_enabled DISABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets NO FORCE ROW LEVEL SECURITY;
| ALTER TABLE rls.lookup ENABLE ROW LEVEL SECURITY;
| DROP POLICY "p upd" ON rls.secrets;
| ALTER POLICY p_read ON rls.secrets TO pg_monitor USING (owner_name = session_user);
| DROP POLICY p_write ON rls.secrets;
| CREATE POLICY p_write ON rls.secrets FOR INSERT TO pg_monitor WITH CHECK (rls.allowed(body));
| CREATE POLICY lookup_p ON rls.lookup AS RESTRICTIVE USING (rls.allowed(k));
| COMMENT ON POLICY p_read ON rls.secrets IS 'mine';
| ALTER TABLE rls.cache SET LOGGED;
| ALTER TABLE rls.lookup_ref SET UNLOGGED;
| ALTER TABLE rls.lookup SET UNLOGGED;
| CREATE UNLOGGED TABLE rls.fresh (id serial PRIMARY KEY, note text);
| ALTER TABLE rls.fresh ENABLE ROW LEVEL SECURITY;
| CREATE POLICY fresh_p ON rls.fresh FOR SELECT USING (rls.allowed(note));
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
| omni_rls_forward_target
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
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967298
: string
| rls
: string
| cache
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
: int64 4294967299
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967300
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967301
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967302
: string
| rls
: string
| only_enabled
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
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967304
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967305
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967306
: int64 4294967298
: int64 2
< row
: int64 4294967307
: int64 4294967299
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
: int64 4294967306
: string
| rls
: string
| cache_n_seq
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
: int64 4294967307
: string
| rls
: string
| fresh_id_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/pg16 pg16#2
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967308
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967309
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967310
: string
| rls
: string
| lookup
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
: int64 4294967311
: string
| rls
: string
| lookup_ref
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
: int64 4294967312
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967313
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967314
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967315
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967316
: int64 4294967309
: int64 2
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
: int64 4294967316
: string
| rls
: string
| cache_n_seq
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
: bool true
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
> exec
| DROP POLICY "p upd" ON "rls"."secrets";
| DROP POLICY "p_write" ON "rls"."secrets";
| ALTER SEQUENCE "rls"."cache_n_seq" SET LOGGED;
| CREATE UNLOGGED TABLE "rls"."fresh" (
|     "id" serial NOT NULL,
|     "note" text,
|     CONSTRAINT "fresh_pkey" PRIMARY KEY ("id")
| );
| ALTER TABLE "rls"."cache" SET LOGGED;
| ALTER TABLE "rls"."lookup_ref" SET UNLOGGED;
| ALTER TABLE "rls"."lookup" SET UNLOGGED;
| ALTER TABLE "rls"."fresh" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."lookup" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."only_enabled" DISABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."secrets" NO FORCE ROW LEVEL SECURITY;
| CREATE POLICY "lookup_p" ON "rls"."lookup" AS RESTRICTIVE TO PUBLIC USING (rls.allowed(k));
| ALTER POLICY "p_read" ON "rls"."secrets" TO "pg_monitor" USING ((owner_name = SESSION_USER));
| CREATE POLICY "p_write" ON "rls"."secrets" FOR INSERT TO "pg_monitor" WITH CHECK (rls.allowed(body));
| ALTER TABLE "rls"."fresh" OWNER TO postgres;
| CREATE POLICY "fresh_p" ON "rls"."fresh" FOR SELECT TO PUBLIC USING (rls.allowed(note));
| COMMENT ON POLICY "p_read" ON "rls"."secrets" IS 'mine'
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967308
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967309
: string
| rls
: string
| cache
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
: int64 4294967317
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967310
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967311
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967312
: string
| rls
: string
| only_enabled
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
: int64 4294967313
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967314
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967315
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967316
: int64 4294967309
: int64 2
< row
: int64 4294967318
: int64 4294967317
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
: int64 4294967316
: string
| rls
: string
| cache_n_seq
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
: int64 4294967318
: string
| rls
: string
| fresh_id_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/pg16 pg16#3
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967319
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967320
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967321
: string
| rls
: string
| lookup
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
: int64 4294967322
: string
| rls
: string
| lookup_ref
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
: int64 4294967323
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967324
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967325
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967326
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967327
: int64 4294967320
: int64 2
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
: int64 4294967327
: string
| rls
: string
| cache_n_seq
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
: bool true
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
> exec
| DROP POLICY "p upd" ON "rls"."secrets";
| DROP POLICY "p_write" ON "rls"."secrets";
| ALTER SEQUENCE "rls"."cache_n_seq" SET LOGGED;
| CREATE UNLOGGED TABLE "rls"."fresh" (
|     "id" serial NOT NULL,
|     "note" text,
|     CONSTRAINT "fresh_pkey" PRIMARY KEY ("id")
| );
| ALTER TABLE "rls"."cache" SET LOGGED;
| ALTER TABLE "rls"."lookup_ref" SET UNLOGGED;
| ALTER TABLE "rls"."lookup" SET UNLOGGED;
| ALTER TABLE "rls"."fresh" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."lookup" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."only_enabled" DISABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."secrets" NO FORCE ROW LEVEL SECURITY;
| CREATE POLICY "fresh_p" ON "rls"."fresh" FOR SELECT TO PUBLIC USING (rls.allowed(note));
| CREATE POLICY "lookup_p" ON "rls"."lookup" AS RESTRICTIVE TO PUBLIC USING (rls.allowed(k));
| ALTER POLICY "p_read" ON "rls"."secrets" TO "pg_monitor" USING ((owner_name = SESSION_USER));
| CREATE POLICY "p_write" ON "rls"."secrets" FOR INSERT TO "pg_monitor" WITH CHECK (rls.allowed(body));
| COMMENT ON POLICY "p_read" ON "rls"."secrets" IS 'mine'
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967319
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967320
: string
| rls
: string
| cache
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
: int64 4294967328
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967321
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967322
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967323
: string
| rls
: string
| only_enabled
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
: int64 4294967324
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967325
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967326
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967327
: int64 4294967320
: int64 2
< row
: int64 4294967329
: int64 4294967328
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
: int64 4294967327
: string
| rls
: string
| cache_n_seq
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
| rls
: string
| fresh_id_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/pg16 pg16#4
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967330
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967331
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967332
: string
| rls
: string
| lookup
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
: int64 4294967333
: string
| rls
: string
| lookup_ref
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
: int64 4294967334
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967335
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967336
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967337
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967338
: int64 4294967331
: int64 2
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
: int64 4294967338
: string
| rls
: string
| cache_n_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/pg16 pg16#5
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| ALTER TABLE rls.only_enabled DISABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets NO FORCE ROW LEVEL SECURITY;
| ALTER TABLE rls.lookup ENABLE ROW LEVEL SECURITY;
| DROP POLICY "p upd" ON rls.secrets;
| ALTER POLICY p_read ON rls.secrets TO pg_monitor USING (owner_name = session_user);
| DROP POLICY p_write ON rls.secrets;
| CREATE POLICY p_write ON rls.secrets FOR INSERT TO pg_monitor WITH CHECK (rls.allowed(body));
| CREATE POLICY lookup_p ON rls.lookup AS RESTRICTIVE USING (rls.allowed(k));
| COMMENT ON POLICY p_read ON rls.secrets IS 'mine';
| ALTER TABLE rls.cache SET LOGGED;
| ALTER TABLE rls.lookup_ref SET UNLOGGED;
| ALTER TABLE rls.lookup SET UNLOGGED;
| CREATE UNLOGGED TABLE rls.fresh (id serial PRIMARY KEY, note text);
| ALTER TABLE rls.fresh ENABLE ROW LEVEL SECURITY;
| CREATE POLICY fresh_p ON rls.fresh FOR SELECT USING (rls.allowed(note));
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967339
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967340
: string
| rls
: string
| cache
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
: int64 4294967341
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967342
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967343
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967344
: string
| rls
: string
| only_enabled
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
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967346
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967347
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967348
: int64 4294967340
: int64 2
< row
: int64 4294967349
: int64 4294967341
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
: int64 4294967348
: string
| rls
: string
| cache_n_seq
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
: int64 4294967349
: string
| rls
: string
| fresh_id_seq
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
: bool true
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
> exec
| DROP POLICY "lookup_p" ON "rls"."lookup";
| DROP POLICY "p_write" ON "rls"."secrets";
| DROP TABLE "rls"."fresh" CASCADE;
| ALTER SEQUENCE "rls"."cache_n_seq" SET UNLOGGED;
| ALTER TABLE "rls"."cache" SET UNLOGGED;
| ALTER TABLE "rls"."lookup" SET LOGGED;
| ALTER TABLE "rls"."lookup_ref" SET LOGGED;
| ALTER TABLE "rls"."lookup" DISABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."only_enabled" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."secrets" FORCE ROW LEVEL SECURITY;
| CREATE POLICY "p upd" ON "rls"."secrets" FOR UPDATE TO PUBLIC USING ((id > 0)) WITH CHECK ((id > 1));
| ALTER POLICY "p_read" ON "rls"."secrets" TO PUBLIC USING ((owner_name = CURRENT_USER));
| CREATE POLICY "p_write" ON "rls"."secrets" AS RESTRICTIVE FOR INSERT TO PUBLIC WITH CHECK (rls.allowed(body));
| COMMENT ON POLICY "p_read" ON "rls"."secrets" IS 'owner''s rows'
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967339
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967340
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967342
: string
| rls
: string
| lookup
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
| rls
: string
| lookup_ref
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
: int64 4294967344
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967345
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967346
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967347
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967348
: int64 4294967340
: int64 2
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
: int64 4294967348
: string
| rls
: string
| cache_n_seq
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
: bool true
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

== TestSyncedRowSecurityMigrates/pg16 pg16#6
> exec
|
| CREATE SCHEMA rls;
| CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
| CREATE TABLE rls.lookup (k text PRIMARY KEY);
| CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
| CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
| ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
| CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
| CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
| CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
| COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
| CREATE TABLE rls.only_enabled (id int);
| ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
| CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
| CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
| ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
| CREATE POLICY parted_p ON rls.parted USING (id > 0);
| CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
|
| ALTER TABLE rls.only_enabled DISABLE ROW LEVEL SECURITY;
| ALTER TABLE rls.secrets NO FORCE ROW LEVEL SECURITY;
| ALTER TABLE rls.lookup ENABLE ROW LEVEL SECURITY;
| DROP POLICY "p upd" ON rls.secrets;
| ALTER POLICY p_read ON rls.secrets TO pg_monitor USING (owner_name = session_user);
| DROP POLICY p_write ON rls.secrets;
| CREATE POLICY p_write ON rls.secrets FOR INSERT TO pg_monitor WITH CHECK (rls.allowed(body));
| CREATE POLICY lookup_p ON rls.lookup AS RESTRICTIVE USING (rls.allowed(k));
| COMMENT ON POLICY p_read ON rls.secrets IS 'mine';
| ALTER TABLE rls.cache SET LOGGED;
| ALTER TABLE rls.lookup_ref SET UNLOGGED;
| ALTER TABLE rls.lookup SET UNLOGGED;
| CREATE UNLOGGED TABLE rls.fresh (id serial PRIMARY KEY, note text);
| ALTER TABLE rls.fresh ENABLE ROW LEVEL SECURITY;
| CREATE POLICY fresh_p ON rls.fresh FOR SELECT USING (rls.allowed(note));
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967350
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: string
| nextval('rls.fresh_id_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| fresh
: string
| note
: string
| text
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
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| fresh
: string
| fresh_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX fresh_pkey ON rls.fresh USING btree (id)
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| fresh
: string
| fresh_p
: bool false
: string
| SELECT
: string
| ["public"]
: string
| rls.allowed(note)
: string
|
: string
|
< row
: string
| rls
: string
| lookup
: string
| lookup_p
: bool true
: string
| ALL
: string
| ["public"]
: string
| rls.allowed(k)
: string
|
: string
|
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["pg_monitor"]
: string
| (owner_name = SESSION_USER)
: string
|
: string
| mine
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool false
: string
| INSERT
: string
| ["pg_monitor"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967351
: string
| rls
: string
| cache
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
: int64 4294967352
: string
| rls
: string
| fresh
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967353
: string
| rls
: string
| lookup
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool true
: bool false
: string
| []
< row
: int64 4294967354
: string
| rls
: string
| lookup_ref
: int64 16384
: int64 0
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967355
: string
| rls
: string
| only_enabled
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
: int64 4294967356
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967357
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967358
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967359
: int64 4294967351
: int64 2
< row
: int64 4294967360
: int64 4294967352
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
: int64 4294967359
: string
| rls
: string
| cache_n_seq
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
: int64 4294967360
: string
| rls
: string
| fresh_id_seq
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
: bool true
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
> exec
| DROP POLICY "lookup_p" ON "rls"."lookup";
| DROP POLICY "p_write" ON "rls"."secrets";
| DROP TABLE "rls"."fresh" CASCADE;
| ALTER SEQUENCE "rls"."cache_n_seq" SET UNLOGGED;
| ALTER TABLE "rls"."cache" SET UNLOGGED;
| ALTER TABLE "rls"."lookup" SET LOGGED;
| ALTER TABLE "rls"."lookup_ref" SET LOGGED;
| ALTER TABLE "rls"."lookup" DISABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."only_enabled" ENABLE ROW LEVEL SECURITY;
| ALTER TABLE "rls"."secrets" FORCE ROW LEVEL SECURITY;
| CREATE POLICY "p upd" ON "rls"."secrets" FOR UPDATE TO PUBLIC USING ((id > 0)) WITH CHECK ((id > 1));
| ALTER POLICY "p_read" ON "rls"."secrets" TO PUBLIC USING ((owner_name = CURRENT_USER));
| CREATE POLICY "p_write" ON "rls"."secrets" AS RESTRICTIVE FOR INSERT TO PUBLIC WITH CHECK (rls.allowed(body));
| COMMENT ON POLICY "p_read" ON "rls"."secrets" IS 'owner''s rows'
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
| omni_rls_forward_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_forward_target
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_metadata
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_sdl
: string
| UTF8
: string
| en_US.utf8
: string
| postgres
< row
: string
| omni_rls_reverse_target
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
: int64 2200
: string
| public
: string
| pg_database_owner
: string
| standard public schema
< row
: int64 4294967350
: string
| rls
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
| 	information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_scale,
| 	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
| 			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
| 		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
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
| rls
: string
| cache
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| cache
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 2
: string
| nextval('rls.cache_n_seq'::regclass)
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| lookup_ref
: string
| k
: string
| text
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
| text
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| only_enabled
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| parted_2025
: string
| id
: string
| integer
: null
: int64 32
: int64 0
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
| rls
: string
| parted_2025
: string
| d
: string
| date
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
| date
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: null
: int64 1
: null
: string
|
: null
: string
| NO
: null
: null
: string
| pg_catalog
: string
| int4
: null
: null
: string
| []
: bool false
< row
: string
| rls
: string
| secrets
: string
| owner_name
: string
| text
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
| rls
: string
| secrets
: string
| body
: string
| text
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
| rls
: string
| cache
: string
| cache_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX cache_pkey ON rls.cache USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| lookup
: string
| lookup_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX lookup_pkey ON rls.lookup USING btree (k)
: string
| {k}
: string
| {text_ops}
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
| rls
: string
| secrets
: string
| secrets_pkey
: string
| btree
: bool true
: bool true
: string
| CREATE UNIQUE INDEX secrets_pkey ON rls.secrets USING btree (id)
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
> query
|
| 	SELECT
| 		pt.oid,
| 		pn.nspname as schema_name,
| 		pc.relname as table_name,
| 		pt.tgname as trigger_name,
| 		pg_get_triggerdef(pt.oid) as trigger_def,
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
| 	c.condeferred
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
< row
: string
| rls
: string
| lookup_ref
: string
| lookup_ref_k_fkey
: string
| rls
: string
| lookup
: string
| a
: string
| a
: string
| s
: string
| ["k"]
: string
| ["k"]
: null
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
< row
: string
| rls
: string
| parted
: string
| parted_p
: bool false
: string
| ALL
: string
| ["public"]
: string
| (id > 0)
: string
|
: string
|
< row
: string
| rls
: string
| secrets
: string
| p upd
: bool false
: string
| UPDATE
: string
| ["public"]
: string
| (id > 0)
: string
| (id > 1)
: string
|
< row
: string
| rls
: string
| secrets
: string
| p_read
: bool false
: string
| SELECT
: string
| ["public"]
: string
| (owner_name = CURRENT_USER)
: string
|
: string
| owner's rows
< row
: string
| rls
: string
| secrets
: string
| p_write
: bool true
: string
| INSERT
: string
| ["public"]
: string
|
: string
| rls.allowed(body)
: string
|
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
: int64 4294967351
: string
| rls
: string
| cache
: int64 16384
: int64 16384
: int64 0
: null
: string
| postgres
: bool true
: bool false
: bool false
: string
| []
< row
: int64 4294967353
: string
| rls
: string
| lookup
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
: int64 4294967354
: string
| rls
: string
| lookup_ref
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
: int64 4294967355
: string
| rls
: string
| only_enabled
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967356
: string
| rls
: string
| parted
: int64 0
: int64 0
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool false
: string
| []
< row
: int64 4294967357
: string
| rls
: string
| secrets
: int64 8192
: int64 8192
: int64 0
: null
: string
| postgres
: bool false
: bool true
: bool true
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
| rls
: string
| parted_2025
: string
| rls
: string
| parted
: string
| r
: string
| FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
: string
| RANGE (d)
: null
: string
| []
> query
|
| SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
| 	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option')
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
> query
|
| 		WITH rule_data AS (
| 			SELECT
| 				n.nspname AS schema_name,
| 				c.relname AS table_name,
| 				r.rulename AS rule_name,
| 				r.ev_type,
| 				r.is_instead,
| 				r.ev_enabled,
| 				pg_get_ruledef(r.oid, true) AS definition
| 			FROM pg_rewrite r
| 			JOIN pg_class c ON c.oid = r.ev_class
| 			JOIN pg_namespace n ON n.oid = c.relnamespace
| 			WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
| 				AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
| 		)
| 		SELECT
| 			schema_name,
| 			table_name,
| 			rule_name,
| 			CASE ev_type
| 				WHEN '1' THEN 'SELECT'
| 				WHEN '2' THEN 'UPDATE'
| 				WHEN '3' THEN 'INSERT'
| 				WHEN '4' THEN 'DELETE'
| 			END AS event,
| 			is_instead,
| 			ev_enabled != 'D' AS is_enabled,
| 			CASE
| 				WHEN position(' WHERE ' IN definition) > 0
| 					AND position(' WHERE ' IN definition) < position(' DO ' IN definition) THEN
| 					trim(substring(
| 						definition
| 						FROM position(' WHERE ' IN definition) + 7
| 						FOR position(' DO ' IN definition) - position(' WHERE ' IN definition) - 7
| 					))
| 				ELSE NULL
| 			END AS condition,
| 			definition
| 		FROM rule_data
| 		ORDER BY schema_name, table_name, rule_name;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "rule_name" "NAME"
< column "event" "TEXT"
< column "is_instead" "BOOL"
< column "is_enabled" "BOOL"
< column "condition" "TEXT"
< column "definition" "TEXT"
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
< row
: int64 4294967358
: string
| rls
: string
| allowed
: string
| n text
: string
| CREATE OR REPLACE FUNCTION rls.allowed(n text)
|  RETURNS boolean
|  LANGUAGE sql
|  STABLE
| AS $function$ SELECT n <> 'x' $function$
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
< row
: int64 4294967359
: int64 4294967351
: int64 2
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
: int64 4294967359
: string
| rls
: string
| cache_n_seq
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
: bool true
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
