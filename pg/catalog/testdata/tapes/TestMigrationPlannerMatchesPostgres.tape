-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestMigrationPlannerMatchesPostgres pg18#1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a bigint, b bigint GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b bigint generated s expr (a + 1) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."t" ADD COLUMN b bigint GENERATED ALWAYS AS ((a + 1)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b bigint generated s expr (a + 1) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated v expr (a + 1) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated v expr (a + 1) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 2) VIRTUAL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated v expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 2)) VIRTUAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated v expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE INDEX t_b ON t (b); CREATE TABLE c () INHERITS (t); COMMENT ON COLUMN c.b IS 'cb'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a bigint storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 1) storage p local false inherited 1
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| comment c.b cb
< row
: string
| index CREATE INDEX t_b ON public.t USING btree (b)
< row
: string
| inherits c t 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE INDEX t_b ON t (b); CREATE TABLE c () INHERITS (t); COMMENT ON COLUMN c.b IS 'cb'
< ok 0 -
> exec
| DROP INDEX public.t_b;
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| CREATE INDEX t_b ON public.t (b);
| COMMENT ON COLUMN "public"."c"."b" IS 'cb'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a bigint storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 1) storage p local false inherited 1
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| comment c.b cb
< row
: string
| index CREATE INDEX t_b ON public.t USING btree (b)
< row
: string
| inherits c t 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a text COLLATE "C", b text GENERATED ALWAYS AS (a || 'x') STORED)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a text storage x collate "C" local true inherited 0
< row
: string
| column t.b text generated s expr (a || 'x'::text) storage x collate "default" local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a text, b text GENERATED ALWAYS AS (a || 'x') STORED)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t ALTER COLUMN a TYPE text COLLATE "C";
| ALTER TABLE "public"."t" ADD COLUMN b text GENERATED ALWAYS AS ((a || 'x'::text)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a text storage x collate "C" local true inherited 0
< row
: string
| column t.b text generated s expr (a || 'x'::text) storage x collate "default" local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a bigint); CREATE TABLE c (g int GENERATED ALWAYS AS (a * 2) STORED) INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a bigint storage p local false inherited 1
< row
: string
| column c.g integer generated s expr (a * 2) storage p local true inherited 0
< row
: string
| column p.a bigint storage p local true inherited 0
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE c (g int GENERATED ALWAYS AS (a * 2) STORED) INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE "public"."c" DROP COLUMN g;
| ALTER TABLE public.p ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."c" ADD COLUMN g integer GENERATED ALWAYS AS ((a * 2)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a bigint storage p local false inherited 1
< row
: string
| column c.g integer generated s expr (a * 2) storage p local true inherited 0
< row
: string
| column p.a bigint storage p local true inherited 0
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (c int, b int GENERATED ALWAYS AS (c + 1) STORED)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.b integer generated s expr (c + 1) storage p local true inherited 0
< row
: string
| column t.c integer storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, c int, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t DROP COLUMN a;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((c + 1)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.b integer generated s expr (c + 1) storage p local true inherited 0
< row
: string
| column t.c integer storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (z int)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.z integer storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED, z int)
< ok 0 -
> exec
| ALTER TABLE public.t DROP COLUMN b;
| ALTER TABLE public.t DROP COLUMN a
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.z integer storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED, c int GENERATED ALWAYS AS (a + 2) STORED)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| column t.c integer generated s expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int, c int GENERATED ALWAYS AS (b + 1) STORED)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN c;
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER TABLE "public"."t" ADD COLUMN c integer GENERATED ALWAYS AS ((a + 2)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| column t.c integer generated s expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, c int GENERATED ALWAYS AS (a + 2) VIRTUAL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| column t.c integer generated v expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int, c int GENERATED ALWAYS AS (b + 1) VIRTUAL)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN c;
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE "public"."t" ADD COLUMN c integer GENERATED ALWAYS AS ((a + 2)) VIRTUAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| column t.c integer generated v expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED, c int GENERATED ALWAYS AS (d + 2) STORED, d int)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| column t.c integer generated s expr (d + 2) storage p local true inherited 0
< row
: string
| column t.d integer storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int, c int GENERATED ALWAYS AS (b + 1) STORED)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN c;
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t ADD COLUMN d integer;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER TABLE "public"."t" ADD COLUMN c integer GENERATED ALWAYS AS ((d + 2)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| column t.c integer generated s expr (d + 2) storage p local true inherited 0
< row
: string
| column t.d integer storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE SEQUENCE s OWNED BY t.b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| sequence s bigint 1 1 1 9223372036854775807 owned by t.b
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE SEQUENCE s OWNED BY t.b
< ok 0 -
> exec
| ALTER SEQUENCE "public"."s" OWNED BY NONE;
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE public.t ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER SEQUENCE "public"."s" OWNED BY "public"."t"."b"
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| sequence s bigint 1 1 1 9223372036854775807 owned by t.b
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE SEQUENCE s OWNED BY c.b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a bigint storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a bigint storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| sequence s bigint 1 1 1 9223372036854775807 owned by c.b
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE SEQUENCE s OWNED BY c.b
< ok 0 -
> exec
| ALTER SEQUENCE "public"."s" OWNED BY NONE;
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE public.p ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER SEQUENCE "public"."s" OWNED BY "public"."c"."b"
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a bigint storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a bigint storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| sequence s bigint 1 1 1 9223372036854775807 owned by c.b
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); CREATE SEQUENCE s OWNED BY c.b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| sequence s bigint 1 1 1 9223372036854775807 owned by c.b
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE SEQUENCE s OWNED BY c.b
< ok 0 -
> exec
| ALTER SEQUENCE "public"."s" OWNED BY NONE;
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER SEQUENCE "public"."s" OWNED BY "public"."c"."b"
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| sequence s bigint 1 1 1 9223372036854775807 owned by c.b
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a bigint, b int GENERATED ALWAYS AS (a + 2) VIRTUAL) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a bigint storage p local true inherited 0
< row
: string
| column ft.b integer generated v expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL) SERVER s
< ok 0 -
> exec
| ALTER TABLE "public"."ft" DROP COLUMN b;
| ALTER FOREIGN TABLE "public"."ft" ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."ft" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 2)) VIRTUAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a bigint storage p local true inherited 0
< row
: string
| column ft.b integer generated v expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a bigint, b int GENERATED ALWAYS AS (a + 2) STORED) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a bigint storage p local true inherited 0
< row
: string
| column ft.b integer generated s expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int GENERATED ALWAYS AS (a + 1) STORED) SERVER s
< ok 0 -
> exec
| ALTER TABLE "public"."ft" DROP COLUMN b;
| ALTER FOREIGN TABLE "public"."ft" ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."ft" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 2)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a bigint storage p local true inherited 0
< row
: string
| column ft.b integer generated s expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a bigint, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) STORED) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a bigint storage p local true inherited 0
< row
: string
| column ft.b integer generated s expr (a + 1) storage p options column_name=remote_b local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) STORED) SERVER s
< ok 0 -
> exec
| ALTER TABLE "public"."ft" DROP COLUMN b;
| ALTER FOREIGN TABLE "public"."ft" ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."ft" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER FOREIGN TABLE "public"."ft" ALTER COLUMN b OPTIONS (ADD column_name 'remote_b')
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a bigint storage p local true inherited 0
< row
: string
| column ft.b integer generated s expr (a + 1) storage p options column_name=remote_b local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a bigint, b int OPTIONS (column_name 'rb2') GENERATED ALWAYS AS (a + 1) STORED) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a bigint storage p local true inherited 0
< row
: string
| column ft.b integer generated s expr (a + 1) storage p options column_name=rb2 local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) STORED) SERVER s
< ok 0 -
> exec
| ALTER TABLE "public"."ft" DROP COLUMN b;
| ALTER FOREIGN TABLE "public"."ft" ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."ft" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER FOREIGN TABLE "public"."ft" ALTER COLUMN b OPTIONS (ADD column_name 'rb2')
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a bigint storage p local true inherited 0
< row
: string
| column ft.b integer generated s expr (a + 1) storage p options column_name=rb2 local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) VIRTUAL) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer storage p local true inherited 0
< row
: string
| column ft.b integer generated v expr (a + 1) storage p options column_name=remote_b local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) STORED) SERVER s
< ok 0 -
> exec
| ALTER TABLE "public"."ft" DROP COLUMN b;
| ALTER TABLE "public"."ft" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER FOREIGN TABLE "public"."ft" ALTER COLUMN b OPTIONS (ADD column_name 'remote_b')
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer storage p local true inherited 0
< row
: string
| column ft.b integer generated v expr (a + 1) storage p options column_name=remote_b local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c (b int GENERATED ALWAYS AS (a + 1) STORED) INHERITS (p); CREATE TABLE gc (b int GENERATED ALWAYS AS (a + 1) STORED) INHERITS (c)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 1) storage p local true inherited 1
< row
: string
| column gc.a integer storage p local false inherited 1
< row
: string
| column gc.b integer generated s expr (a + 1) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| inherits gc c 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int); CREATE TABLE c (b int) INHERITS (p); CREATE TABLE gc (b int) INHERITS (c)
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."c" DROP COLUMN b;
| ALTER TABLE "public"."gc" DROP COLUMN b;
| ALTER TABLE "public"."gc" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER TABLE "public"."c" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 1) storage p local true inherited 1
< row
: string
| column gc.a integer storage p local false inherited 1
< row
: string
| column gc.b integer generated s expr (a + 1) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| inherits gc c 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a bigint, b int); INSERT INTO t VALUES (1, 2)
< ok 1 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer storage p local true inherited 0
> query
| SELECT row_to_json(q)::text FROM (SELECT a, b FROM t) q
< result
< column "row_to_json" "TEXT"
< row
: string
| {"a":1,"b":2}
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); INSERT INTO t (a) VALUES (1)
< ok 1 -
> exec
| ALTER TABLE public.t ALTER COLUMN b DROP EXPRESSION;
| ALTER TABLE public.t ALTER COLUMN a TYPE bigint
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a bigint storage p local true inherited 0
< row
: string
| column t.b integer storage p local true inherited 0
> query
| SELECT row_to_json(q)::text FROM (SELECT a, b FROM t) q
< result
< column "row_to_json" "TEXT"
< row
: string
| {"a":1,"b":2}
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (c int, b int); INSERT INTO t VALUES (5, 2)
< ok 1 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.b integer storage p local true inherited 0
< row
: string
| column t.c integer storage p local true inherited 0
> query
| SELECT row_to_json(q)::text FROM (SELECT c, b FROM t) q
< result
< column "row_to_json" "TEXT"
< row
: string
| {"c":5,"b":2}
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, c int, b int GENERATED ALWAYS AS (a + 1) STORED); INSERT INTO t (a, c) VALUES (1, 5)
< ok 1 -
> exec
| ALTER TABLE public.t ALTER COLUMN b DROP EXPRESSION;
| ALTER TABLE public.t DROP COLUMN a
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.b integer storage p local true inherited 0
< row
: string
| column t.c integer storage p local true inherited 0
> query
| SELECT row_to_json(q)::text FROM (SELECT c, b FROM t) q
< result
< column "row_to_json" "TEXT"
< row
: string
| {"c":5,"b":2}
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE SEQUENCE t_b_seq
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| sequence t_b_seq bigint 1 1 1 9223372036854775807
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b serial)
< ok 0 -
> exec
| ALTER SEQUENCE "public"."t_b_seq" OWNED BY NONE;
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER SEQUENCE "public"."t_b_seq"
|     AS bigint
|     MAXVALUE 9223372036854775807;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| sequence t_b_seq bigint 1 1 1 9223372036854775807
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.c_b_not_null NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE public.c ADD CONSTRAINT c_b_not_null NOT NULL b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.c_b_not_null NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT cn NOT NULL b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.cn NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT cn NOT NULL b
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE public.c ADD CONSTRAINT cn NOT NULL b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.cn NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL NOT NULL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer not null generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.p_b_not_null NOT NULL b local true inherited 1 no inherit false valid true
< row
: string
| constraint p.p_b_not_null NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED NOT NULL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer NOT NULL GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE public.c ALTER COLUMN b SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer not null generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.p_b_not_null NOT NULL b local true inherited 1 no inherit false valid true
< row
: string
| constraint p.p_b_not_null NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT cn NOT NULL b; ALTER TABLE p ADD CONSTRAINT pn NOT NULL b; COMMENT ON CONSTRAINT cn ON c IS 'k'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer not null generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.cn NOT NULL b local true inherited 1 no inherit false valid true
< row
: string
| constraint comment c.cn k
< row
: string
| constraint p.pn NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT cn NOT NULL b; ALTER TABLE p ADD CONSTRAINT pn NOT NULL b; COMMENT ON CONSTRAINT cn ON c IS 'k'
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE public.c ADD CONSTRAINT cn NOT NULL b;
| ALTER TABLE "public"."p" ADD CONSTRAINT pn NOT NULL b;
| COMMENT ON CONSTRAINT "cn" ON "public"."c" IS 'k'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer not null generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.cn NOT NULL b local true inherited 1 no inherit false valid true
< row
: string
| constraint comment c.cn k
< row
: string
| constraint p.pn NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); CREATE TABLE gc () INHERITS (c); ALTER TABLE gc ADD CONSTRAINT gn NOT NULL b; ALTER TABLE c ADD CONSTRAINT cn NOT NULL b; ALTER TABLE p ADD CONSTRAINT pn NOT NULL b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column gc.a integer storage p local false inherited 1
< row
: string
| column gc.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer not null generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.cn NOT NULL b local true inherited 1 no inherit false valid true
< row
: string
| constraint gc.gn NOT NULL b local true inherited 1 no inherit false valid true
< row
: string
| constraint p.pn NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
< row
: string
| inherits gc c 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE TABLE gc () INHERITS (c); ALTER TABLE gc ADD CONSTRAINT gn NOT NULL b; ALTER TABLE c ADD CONSTRAINT cn NOT NULL b; ALTER TABLE p ADD CONSTRAINT pn NOT NULL b
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE public.gc ADD CONSTRAINT gn NOT NULL b;
| ALTER TABLE public.c ADD CONSTRAINT cn NOT NULL b;
| ALTER TABLE "public"."p" ADD CONSTRAINT pn NOT NULL b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column gc.a integer storage p local false inherited 1
< row
: string
| column gc.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer not null generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.cn NOT NULL b local true inherited 1 no inherit false valid true
< row
: string
| constraint gc.gn NOT NULL b local true inherited 1 no inherit false valid true
< row
: string
| constraint p.pn NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
< row
: string
| inherits gc c 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL b NOT VALID; ALTER TABLE c VALIDATE CONSTRAINT nn
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer not null generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.nn NOT NULL b local false inherited 1 no inherit false valid true
< row
: string
| constraint p.nn NOT NULL b NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL b NOT VALID; ALTER TABLE c VALIDATE CONSTRAINT nn
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE "public"."p" ADD CONSTRAINT nn NOT NULL b NOT VALID;
| ALTER TABLE public.c VALIDATE CONSTRAINT nn
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer not null generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.nn NOT NULL b local false inherited 1 no inherit false valid true
< row
: string
| constraint p.nn NOT NULL b NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b text GENERATED ALWAYS AS (a::text) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET STORAGE EXTERNAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b text generated v expr (a)::text storage e collate "default" local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b text generated v expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET STORAGE EXTERNAL
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b text GENERATED ALWAYS AS ((a)::text) VIRTUAL;
| ALTER TABLE ONLY public.c ALTER COLUMN b SET STORAGE EXTERNAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b text generated v expr (a)::text storage e collate "default" local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b text generated v expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated s expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.c_b_not_null NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER TABLE public.c ADD CONSTRAINT c_b_not_null NOT NULL b
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer not null generated s expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.c_b_not_null NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE c () INHERITS (p); CREATE TABLE gc () INHERITS (c); ALTER TABLE ONLY gc ALTER b SET STORAGE MAIN
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b text generated s expr (a)::text storage x collate "default" local false inherited 1
< row
: string
| column gc.a integer storage p local false inherited 1
< row
: string
| column gc.b text generated s expr (a)::text storage m collate "default" local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| inherits gc c 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b text); CREATE TABLE c () INHERITS (p); CREATE TABLE gc () INHERITS (c); ALTER TABLE ONLY gc ALTER b SET STORAGE MAIN
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b text GENERATED ALWAYS AS ((a)::text) STORED;
| ALTER TABLE ONLY public.gc ALTER COLUMN b SET STORAGE MAIN
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b text generated s expr (a)::text storage x collate "default" local false inherited 1
< row
: string
| column gc.a integer storage p local false inherited 1
< row
: string
| column gc.b text generated s expr (a)::text storage m collate "default" local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| inherits gc c 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL) INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 2) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."c" DROP COLUMN b;
| ALTER TABLE "public"."c" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 2)) VIRTUAL;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 2) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE p2 (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE ch (b int GENERATED ALWAYS AS (a + 1) STORED) INHERITS (p1, p2)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 2
< row
: string
| column ch.b integer generated s expr (a + 1) storage p local true inherited 2
< row
: string
| column p1.a integer storage p local true inherited 0
< row
: string
| column p1.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| column p2.a integer storage p local true inherited 0
< row
: string
| column p2.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int, b int); CREATE TABLE p2 (a int, b int); CREATE TABLE ch (b int) INHERITS (p1, p2)
< ok 0 -
> exec
| ALTER TABLE "public"."p1" DROP COLUMN b;
| ALTER TABLE "public"."p2" DROP COLUMN b;
| ALTER TABLE "public"."ch" DROP COLUMN b;
| ALTER TABLE "public"."ch" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER TABLE "public"."p1" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER TABLE "public"."p2" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 2
< row
: string
| column ch.b integer generated s expr (a + 1) storage p local true inherited 2
< row
: string
| column p1.a integer storage p local true inherited 0
< row
: string
| column p1.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| column p2.a integer storage p local true inherited 0
< row
: string
| column p2.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE p2 (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ONLY ch ALTER b SET STORAGE EXTERNAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 2
< row
: string
| column ch.b text generated s expr (a)::text storage e collate "default" local false inherited 2
< row
: string
| column p1.a integer storage p local true inherited 0
< row
: string
| column p1.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| column p2.a integer storage p local true inherited 0
< row
: string
| column p2.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int, b text); CREATE TABLE p2 (a int, b text); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ONLY ch ALTER b SET STORAGE EXTERNAL
< ok 0 -
> exec
| ALTER TABLE "public"."p1" DROP COLUMN b;
| ALTER TABLE "public"."p2" DROP COLUMN b;
| ALTER TABLE "public"."p1" ADD COLUMN b text GENERATED ALWAYS AS ((a)::text) STORED;
| ALTER TABLE "public"."p2" ADD COLUMN b text GENERATED ALWAYS AS ((a)::text) STORED;
| ALTER TABLE ONLY public.ch ALTER COLUMN b SET STORAGE EXTERNAL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 2
< row
: string
| column ch.b text generated s expr (a)::text storage e collate "default" local false inherited 2
< row
: string
| column p1.a integer storage p local true inherited 0
< row
: string
| column p1.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| column p2.a integer storage p local true inherited 0
< row
: string
| column p2.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE p2 (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE ch (b text GENERATED ALWAYS AS (a::text) STORED) INHERITS (p1, p2); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ONLY gc ALTER b SET STORAGE MAIN
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 2
< row
: string
| column ch.b text generated s expr (a)::text storage x collate "default" local true inherited 2
< row
: string
| column gc.a integer storage p local false inherited 1
< row
: string
| column gc.b text generated s expr (a)::text storage m collate "default" local false inherited 1
< row
: string
| column p1.a integer storage p local true inherited 0
< row
: string
| column p1.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| column p2.a integer storage p local true inherited 0
< row
: string
| column p2.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int, b text); CREATE TABLE p2 (a int, b text); CREATE TABLE ch (b text) INHERITS (p1, p2); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ONLY gc ALTER b SET STORAGE MAIN
< ok 0 -
> exec
| ALTER TABLE "public"."p1" DROP COLUMN b;
| ALTER TABLE "public"."p2" DROP COLUMN b;
| ALTER TABLE "public"."ch" DROP COLUMN b;
| ALTER TABLE "public"."ch" ADD COLUMN b text GENERATED ALWAYS AS ((a)::text) STORED;
| ALTER TABLE "public"."p1" ADD COLUMN b text GENERATED ALWAYS AS ((a)::text) STORED;
| ALTER TABLE ONLY public.gc ALTER COLUMN b SET STORAGE MAIN;
| ALTER TABLE "public"."p2" ADD COLUMN b text GENERATED ALWAYS AS ((a)::text) STORED
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 2
< row
: string
| column ch.b text generated s expr (a)::text storage x collate "default" local true inherited 2
< row
: string
| column gc.a integer storage p local false inherited 1
< row
: string
| column gc.b text generated s expr (a)::text storage m collate "default" local false inherited 1
< row
: string
| column p1.a integer storage p local true inherited 0
< row
: string
| column p1.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| column p2.a integer storage p local true inherited 0
< row
: string
| column p2.b text generated s expr (a)::text storage x collate "default" local true inherited 0
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 3) STORED); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated s expr (a + 2) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 3) storage p local true inherited 0
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ALTER COLUMN b SET EXPRESSION AS ((a + 3));
| ALTER TABLE ONLY public.c ALTER COLUMN b SET EXPRESSION AS ((a + 2))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated s expr (a + 2) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 3) storage p local true inherited 0
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 3) STORED); CREATE TABLE c () INHERITS (p); CREATE TABLE gc (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (c)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 3) storage p local false inherited 1
< row
: string
| column gc.a integer storage p local true inherited 1
< row
: string
| column gc.b integer generated s expr (a + 2) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 3) storage p local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| inherits gc c 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE TABLE gc (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (c)
< ok 0 -
> exec
| ALTER TABLE public.p ALTER COLUMN b SET EXPRESSION AS ((a + 3));
| ALTER TABLE public.c ALTER COLUMN b SET EXPRESSION AS ((a + 3));
| ALTER TABLE ONLY public.gc ALTER COLUMN b SET EXPRESSION AS ((a + 2))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 3) storage p local false inherited 1
< row
: string
| column gc.a integer storage p local true inherited 1
< row
: string
| column gc.b integer generated s expr (a + 2) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 3) storage p local true inherited 0
< row
: string
| inherits c p 1
< row
: string
| inherits gc c 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 3)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2), CHECK (a > 0)) INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 2) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 3) storage p local true inherited 0
< row
: string
| constraint c.c_a_check CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2), CHECK (a > 0)) INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.c DROP CONSTRAINT c_a_check;
| ALTER TABLE public.p ALTER COLUMN b SET EXPRESSION AS ((a + 3));
| ALTER TABLE ONLY public.c ALTER COLUMN b SET EXPRESSION AS ((a + 2));
| ALTER TABLE public.c ADD CONSTRAINT c_a_check CHECK ((a > 0))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 2) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 3) storage p local true inherited 0
< row
: string
| constraint c.c_a_check CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL CHECK (b > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 3) VIRTUAL) INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 3) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.p_b_check CHECK ((b > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint p.p_b_check CHECK ((b > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL CHECK (b > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL) INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p DROP CONSTRAINT p_b_check;
| ALTER TABLE public.c ALTER COLUMN b SET EXPRESSION AS ((a + 3));
| ALTER TABLE public.p ADD CONSTRAINT p_b_check CHECK ((b > 0))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 3) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.p_b_check CHECK ((b > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint p.p_b_check CHECK ((b > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 3) VIRTUAL, CONSTRAINT k CHECK (a > 0)) INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 3) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.k CHECK ((a > 0)) local true inherited 1 no inherit false valid true
< row
: string
| constraint p.k CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL, CONSTRAINT k CHECK (a > 0)) INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p DROP CONSTRAINT k;
| ALTER TABLE public.c DROP CONSTRAINT k;
| ALTER TABLE public.c ALTER COLUMN b SET EXPRESSION AS ((a + 3));
| ALTER TABLE public.p ADD CONSTRAINT k CHECK ((a > 0));
| ALTER TABLE public.c ADD CONSTRAINT k CHECK ((a > 0))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 3) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.k CHECK ((a > 0)) local true inherited 1 no inherit false valid true
< row
: string
| constraint p.k CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 3)) INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 3) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.p_a_check CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint p.p_a_check CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2)) INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p DROP CONSTRAINT p_a_check;
| ALTER TABLE public.c ALTER COLUMN b SET EXPRESSION AS ((a + 3));
| ALTER TABLE public.p ADD CONSTRAINT p_a_check CHECK ((a > 0))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 3) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.p_a_check CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint p.p_a_check CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 3) VIRTUAL) INHERITS (p); CREATE TABLE s () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'; COMMENT ON CONSTRAINT k ON s IS 'sk'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 3) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| column s.a integer storage p local false inherited 1
< row
: string
| column s.b integer generated v expr (a + 1) storage p local false inherited 1
< row
: string
| constraint c.k CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint comment c.k ck
< row
: string
| constraint comment s.k sk
< row
: string
| constraint p.k CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| constraint s.k CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| inherits c p 1
< row
: string
| inherits s p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL) INHERITS (p); CREATE TABLE s () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'; COMMENT ON CONSTRAINT k ON s IS 'sk'
< ok 0 -
> exec
| ALTER TABLE public.p DROP CONSTRAINT k;
| ALTER TABLE public.c ALTER COLUMN b SET EXPRESSION AS ((a + 3));
| ALTER TABLE public.p ADD CONSTRAINT k CHECK ((a > 0));
| COMMENT ON CONSTRAINT "k" ON "public"."c" IS 'ck';
| COMMENT ON CONSTRAINT "k" ON "public"."s" IS 'sk'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local true inherited 1
< row
: string
| column c.b integer generated v expr (a + 3) storage p local true inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| column s.a integer storage p local false inherited 1
< row
: string
| column s.b integer generated v expr (a + 1) storage p local false inherited 1
< row
: string
| constraint c.k CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint comment c.k ck
< row
: string
| constraint comment s.k sk
< row
: string
| constraint p.k CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| constraint s.k CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| inherits c p 1
< row
: string
| inherits s p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated v expr (a + 2) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 2) storage p local true inherited 0
< row
: string
| constraint c.k CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint comment c.k ck
< row
: string
| constraint p.k CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'
< ok 0 -
> exec
| ALTER TABLE public.p DROP CONSTRAINT k;
| ALTER TABLE public.p ALTER COLUMN b SET EXPRESSION AS ((a + 2));
| ALTER TABLE public.c ALTER COLUMN b SET EXPRESSION AS ((a + 2));
| ALTER TABLE public.p ADD CONSTRAINT k CHECK ((a > 0));
| COMMENT ON CONSTRAINT "k" ON "public"."c" IS 'ck'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated v expr (a + 2) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 2) storage p local true inherited 0
< row
: string
| constraint c.k CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint comment c.k ck
< row
: string
| constraint p.k CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (b > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.k CHECK ((b > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint comment c.k ck
< row
: string
| constraint p.k CHECK ((b > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED, CONSTRAINT k CHECK (b > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'
< ok 0 -
> exec
| ALTER TABLE public.p DROP CONSTRAINT k;
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE public.p ADD CONSTRAINT k CHECK ((b > 0));
| COMMENT ON CONSTRAINT "k" ON "public"."c" IS 'ck'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a integer storage p local false inherited 1
< row
: string
| column c.b integer generated v expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.k CHECK ((b > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint comment c.k ck
< row
: string
| constraint p.k CHECK ((b > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED, CONSTRAINT k CHECK (b > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a bigint storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a bigint storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.k CHECK ((b > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint comment c.k ck
< row
: string
| constraint p.k CHECK ((b > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED, CONSTRAINT k CHECK (b > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'
< ok 0 -
> exec
| ALTER TABLE public.p DROP CONSTRAINT k;
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE public.p ALTER COLUMN a TYPE bigint;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| ALTER TABLE public.p ADD CONSTRAINT k CHECK ((b > 0));
| COMMENT ON CONSTRAINT "k" ON "public"."c" IS 'ck'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column c.a bigint storage p local false inherited 1
< row
: string
| column c.b integer generated s expr (a + 1) storage p local false inherited 1
< row
: string
| column p.a bigint storage p local true inherited 0
< row
: string
| column p.b integer generated s expr (a + 1) storage p local true inherited 0
< row
: string
| constraint c.k CHECK ((b > 0)) local false inherited 1 no inherit false valid true
< row
: string
| constraint comment c.k ck
< row
: string
| constraint p.k CHECK ((b > 0)) local true inherited 0 no inherit false valid true
< row
: string
| inherits c p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 2)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 2) storage p local true inherited 0
< row
: string
| column p1.a integer storage p local false inherited 1
< row
: string
| column p1.b integer generated v expr (a + 2) storage p local false inherited 1
< row
: string
| constraint p.p_a_check CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| constraint p1.p_a_check CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| inherits p1 p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| ALTER TABLE public.p DROP CONSTRAINT p_a_check;
| ALTER TABLE public.p ALTER COLUMN b SET EXPRESSION AS ((a + 2));
| ALTER TABLE public.p1 ALTER COLUMN b SET EXPRESSION AS ((a + 2));
| ALTER TABLE public.p ADD CONSTRAINT p_a_check CHECK ((a > 0))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.b integer generated v expr (a + 2) storage p local true inherited 0
< row
: string
| column p1.a integer storage p local false inherited 1
< row
: string
| column p1.b integer generated v expr (a + 2) storage p local false inherited 1
< row
: string
| constraint p.p_a_check CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| constraint p1.p_a_check CHECK ((a > 0)) local false inherited 1 no inherit false valid true
< row
: string
| inherits p1 p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE p1 ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 2 no inherit false valid false
< row
: string
| constraint p1.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int CONSTRAINT nn NOT NULL); CREATE TABLE p2 (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p1, p2)
< ok 0 -
> exec
| ALTER TABLE public.p1 DROP CONSTRAINT nn;
| ALTER TABLE public.p2 DROP CONSTRAINT nn;
| ALTER TABLE public.p1 ADD CONSTRAINT nn NOT NULL a NOT VALID;
| ALTER TABLE public.p2 ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 2 no inherit false valid false
< row
: string
| constraint p1.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch (a int) INHERITS (p1, p2); ALTER TABLE ch ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p1 ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local true inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local true inherited 2 no inherit false valid false
< row
: string
| constraint p1.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int CONSTRAINT nn NOT NULL); CREATE TABLE p2 (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch (a int CONSTRAINT nn NOT NULL) INHERITS (p1, p2)
< ok 0 -
> exec
| ALTER TABLE public.p1 DROP CONSTRAINT nn;
| ALTER TABLE public.p2 DROP CONSTRAINT nn;
| ALTER TABLE public.ch DROP CONSTRAINT nn;
| ALTER TABLE public.ch ADD CONSTRAINT nn NOT NULL a NOT VALID;
| ALTER TABLE public.p1 ADD CONSTRAINT nn NOT NULL a NOT VALID;
| ALTER TABLE public.p2 ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local true inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local true inherited 2 no inherit false valid false
< row
: string
| constraint p1.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p1 ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 2 no inherit false valid false
< row
: string
| constraint gc.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p1.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int CONSTRAINT nn NOT NULL); CREATE TABLE p2 (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p1, p2); CREATE TABLE gc () INHERITS (ch)
< ok 0 -
> exec
| ALTER TABLE public.p1 DROP CONSTRAINT nn;
| ALTER TABLE public.p2 DROP CONSTRAINT nn;
| ALTER TABLE public.p1 ADD CONSTRAINT nn NOT NULL a NOT VALID;
| ALTER TABLE public.p2 ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 2 no inherit false valid false
< row
: string
| constraint gc.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p1.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int NOT NULL NO INHERIT) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.ft_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int NOT NULL) SERVER s
< ok 0 -
> exec
| ALTER FOREIGN TABLE "public"."ft" DROP CONSTRAINT ft_a_not_null;
| ALTER FOREIGN TABLE "public"."ft" ADD CONSTRAINT ft_a_not_null NOT NULL a NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.ft_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int NOT NULL) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.ft_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int NOT NULL NO INHERIT) SERVER s
< ok 0 -
> exec
| ALTER FOREIGN TABLE "public"."ft" DROP CONSTRAINT ft_a_not_null;
| ALTER FOREIGN TABLE "public"."ft" ADD CONSTRAINT ft_a_not_null NOT NULL a
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.ft_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int CONSTRAINT nn NOT NULL) SERVER s
< ok 0 -
> exec
| ALTER FOREIGN TABLE "public"."ft" DROP CONSTRAINT nn;
| ALTER FOREIGN TABLE "public"."ft" ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int CONSTRAINT nn NOT NULL) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.nn NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> exec
| ALTER FOREIGN TABLE "public"."ft" VALIDATE CONSTRAINT nn
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.nn NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int CONSTRAINT nn NOT NULL NO INHERIT) SERVER s; COMMENT ON CONSTRAINT nn ON ft IS 'k'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint comment ft.nn k
< row
: string
| constraint ft.nn NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int CONSTRAINT nn NOT NULL) SERVER s; COMMENT ON CONSTRAINT nn ON ft IS 'k'
< ok 0 -
> exec
| ALTER FOREIGN TABLE "public"."ft" DROP CONSTRAINT nn;
| ALTER FOREIGN TABLE "public"."ft" ADD CONSTRAINT nn NOT NULL a NO INHERIT;
| COMMENT ON CONSTRAINT nn ON public.ft IS 'k'
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint comment ft.nn k
< row
: string
| constraint ft.nn NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int) SERVER s
< ok 0 -
> exec
| ALTER FOREIGN TABLE "public"."ft" ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int NOT NULL NO INHERIT) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.ft_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int) SERVER s
< ok 0 -
> exec
| ALTER FOREIGN TABLE "public"."ft" ADD CONSTRAINT ft_a_not_null NOT NULL a NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.ft_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int NOT NULL NO INHERIT, b int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT bn NOT NULL b NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| column ft.b integer not null storage p local true inherited 0
< row
: string
| constraint ft.bn NOT NULL b NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint ft.ft_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; 
< ok 0 -
> exec
| CREATE FOREIGN TABLE "public"."ft" (
|     "a" integer NOT NULL NO INHERIT,
|     "b" integer
| ) SERVER s;
| ALTER FOREIGN TABLE "public"."ft" ADD CONSTRAINT bn NOT NULL b NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| column ft.b integer not null storage p local true inherited 0
< row
: string
| constraint ft.bn NOT NULL b NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint ft.ft_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a NOT VALID; ALTER TABLE p ADD CONSTRAINT pn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a NOT VALID local true inherited 1 no inherit false valid false
< row
: string
| constraint p.pn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.ch ADD CONSTRAINT chn NOT NULL a NOT VALID;
| ALTER TABLE public.p ADD CONSTRAINT pn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a NOT VALID local true inherited 1 no inherit false valid false
< row
: string
| constraint p.pn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE a (x int); CREATE TABLE b () INHERITS (a); ALTER TABLE b ADD CONSTRAINT bn NOT NULL x NOT VALID; ALTER TABLE a ADD CONSTRAINT an NOT NULL x NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column a.x integer not null storage p local true inherited 0
< row
: string
| column b.x integer not null storage p local false inherited 1
< row
: string
| constraint a.an NOT NULL x NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint b.bn NOT NULL x NOT VALID local true inherited 1 no inherit false valid false
< row
: string
| inherits b a 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE a (x int); CREATE TABLE b () INHERITS (a)
< ok 0 -
> exec
| ALTER TABLE public.b ADD CONSTRAINT bn NOT NULL x NOT VALID;
| ALTER TABLE public.a ADD CONSTRAINT an NOT NULL x NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column a.x integer not null storage p local true inherited 0
< row
: string
| column b.x integer not null storage p local false inherited 1
< row
: string
| constraint a.an NOT NULL x NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint b.bn NOT NULL x NOT VALID local true inherited 1 no inherit false valid false
< row
: string
| inherits b a 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a; ALTER TABLE p ADD CONSTRAINT pn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a local true inherited 1 no inherit false valid true
< row
: string
| constraint p.pn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.ch ADD CONSTRAINT chn NOT NULL a;
| ALTER TABLE public.p ADD CONSTRAINT pn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a local true inherited 1 no inherit false valid true
< row
: string
| constraint p.pn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ch ADD CONSTRAINT cn NOT NULL a NOT VALID; ALTER TABLE p1 ADD CONSTRAINT n1 NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT n2 NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.cn NOT NULL a NOT VALID local true inherited 2 no inherit false valid false
< row
: string
| constraint p1.n1 NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.n2 NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2)
< ok 0 -
> exec
| ALTER TABLE public.ch ADD CONSTRAINT cn NOT NULL a NOT VALID;
| ALTER TABLE public.p1 ADD CONSTRAINT n1 NOT NULL a NOT VALID;
| ALTER TABLE public.p2 ADD CONSTRAINT n2 NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.cn NOT NULL a NOT VALID local true inherited 2 no inherit false valid false
< row
: string
| constraint p1.n1 NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.n2 NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ch ADD CONSTRAINT cn NOT NULL a; ALTER TABLE p1 ALTER a SET NOT NULL; ALTER TABLE p2 ALTER a SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.cn NOT NULL a local true inherited 2 no inherit false valid true
< row
: string
| constraint p1.p1_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint p2.p2_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2)
< ok 0 -
> exec
| ALTER TABLE public.ch ADD CONSTRAINT cn NOT NULL a;
| ALTER TABLE public.p1 ALTER COLUMN a SET NOT NULL;
| ALTER TABLE public.p2 ALTER COLUMN a SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.cn NOT NULL a local true inherited 2 no inherit false valid true
< row
: string
| constraint p1.p1_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint p2.p2_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a; ALTER TABLE p ALTER a SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a local true inherited 1 no inherit false valid true
< row
: string
| constraint p.p_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.ch ADD CONSTRAINT chn NOT NULL a;
| ALTER TABLE public.p ALTER COLUMN a SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a local true inherited 1 no inherit false valid true
< row
: string
| constraint p.p_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ALTER a SET NOT NULL; ALTER TABLE p ALTER a SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.ch_a_not_null NOT NULL a local true inherited 1 no inherit false valid true
< row
: string
| constraint p.p_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.ch ADD CONSTRAINT ch_a_not_null NOT NULL a;
| ALTER TABLE public.p ALTER COLUMN a SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.ch_a_not_null NOT NULL a local true inherited 1 no inherit false valid true
< row
: string
| constraint p.p_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (x int, a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch.x integer storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.x integer storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (x int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ADD COLUMN a integer;
| ALTER TABLE "public"."ch" ADD CONSTRAINT chn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch.x integer storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.x integer storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (x int, a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch.x integer storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.x integer storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (x int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ADD COLUMN a integer;
| ALTER TABLE "public"."ch" ADD CONSTRAINT chn NOT NULL a NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch.x integer storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.x integer storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (x int, a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch.x integer storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.x integer storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (x int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ADD COLUMN a integer;
| ALTER TABLE "public"."ch" ADD CONSTRAINT chn NOT NULL a
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch.x integer storage p local false inherited 1
< row
: string
| column p.a integer storage p local true inherited 0
< row
: string
| column p.x integer storage p local true inherited 0
< row
: string
| constraint ch.chn NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID; ALTER TABLE ch ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NO INHERIT NOT VALID local true inherited 0 no inherit true valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ALTER CONSTRAINT nn NO INHERIT;
| ALTER TABLE public.p DROP CONSTRAINT nn;
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID;
| ALTER TABLE public.ch DROP CONSTRAINT nn;
| ALTER TABLE public.ch ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NO INHERIT NOT VALID local true inherited 0 no inherit true valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID; ALTER TABLE ch ADD CONSTRAINT cn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.cn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NO INHERIT NOT VALID local true inherited 0 no inherit true valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ALTER CONSTRAINT nn NO INHERIT;
| ALTER TABLE public.p DROP CONSTRAINT nn;
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID;
| ALTER TABLE public.ch DROP CONSTRAINT nn;
| ALTER TABLE public.ch ADD CONSTRAINT cn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.cn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NO INHERIT NOT VALID local true inherited 0 no inherit true valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID; ALTER TABLE ch ADD CONSTRAINT cn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.cn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint gc.cn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NO INHERIT NOT VALID local true inherited 0 no inherit true valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)
< ok 0 -
> exec
| ALTER TABLE public.p ALTER CONSTRAINT nn NO INHERIT;
| ALTER TABLE public.p DROP CONSTRAINT nn;
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID;
| ALTER TABLE public.ch DROP CONSTRAINT nn;
| ALTER TABLE public.ch ADD CONSTRAINT cn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.cn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint gc.cn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NO INHERIT NOT VALID local true inherited 0 no inherit true valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ALTER a ADD GENERATED ALWAYS AS IDENTITY
< ok 0 -
> exec
| ALTER TABLE public.ch ALTER COLUMN a DROP IDENTITY;
| ALTER TABLE public.p DROP CONSTRAINT nn;
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE p1 ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 2 no inherit false valid false
< row
: string
| constraint p1.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p1 (a int CONSTRAINT nn NOT NULL); CREATE TABLE p2 (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ch ALTER a ADD GENERATED ALWAYS AS IDENTITY
< ok 0 -
> exec
| ALTER TABLE public.ch ALTER COLUMN a DROP IDENTITY;
| ALTER TABLE public.p1 DROP CONSTRAINT nn;
| ALTER TABLE public.p2 DROP CONSTRAINT nn;
| ALTER TABLE public.p1 ADD CONSTRAINT nn NOT NULL a NOT VALID;
| ALTER TABLE public.p2 ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 2
< row
: string
| column p1.a integer not null storage p local true inherited 0
< row
: string
| column p2.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 2 no inherit false valid false
< row
: string
| constraint p1.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| constraint p2.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p1 1
< row
: string
| inherits ch p2 2
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint gc.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ALTER a ADD GENERATED ALWAYS AS IDENTITY
< ok 0 -
> exec
| ALTER TABLE public.gc ALTER COLUMN a DROP IDENTITY;
| ALTER TABLE public.p DROP CONSTRAINT nn;
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint gc.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE ch ALTER a SET NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local true inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ALTER a ADD GENERATED ALWAYS AS IDENTITY
< ok 0 -
> exec
| ALTER TABLE public.ch ALTER COLUMN a DROP IDENTITY;
| ALTER TABLE public.p DROP CONSTRAINT nn;
| ALTER TABLE public.ch ADD CONSTRAINT nn NOT NULL a NOT VALID;
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local true inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int)
< ok 0 -
> exec
| CREATE TABLE "public"."ch" (
|
| ) INHERITS ("public"."p");
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE ch2 () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch2.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint ch2.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits ch2 ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int)
< ok 0 -
> exec
| CREATE TABLE "public"."ch" (
|
| ) INHERITS ("public"."p");
| CREATE TABLE "public"."ch2" (
|
| ) INHERITS ("public"."ch");
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch2.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint ch2.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits ch2 ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; CREATE TABLE ch2 () INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch2.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint ch2.nn NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits ch2 p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int)
< ok 0 -
> exec
| CREATE TABLE "public"."ch" (
|
| ) INHERITS ("public"."p");
| CREATE TABLE "public"."ch2" (
|
| ) INHERITS ("public"."p");
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID;
| ALTER TABLE public.ch2 VALIDATE CONSTRAINT nn
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column ch2.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint ch2.nn NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits ch2 p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE gc VALIDATE CONSTRAINT nn
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint gc.nn NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)
< ok 0 -
> exec
| ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID;
| ALTER TABLE public.gc VALIDATE CONSTRAINT nn
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.nn NOT NULL a NOT VALID local false inherited 1 no inherit false valid false
< row
: string
| constraint gc.nn NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint p.nn NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
< row
: string
| inherits ch p 1
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ADD CONSTRAINT p_a_not_null NOT NULL a;
| ALTER TABLE public.p ADD CONSTRAINT p_pkey PRIMARY KEY (a);
| ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null NO INHERIT;
| ALTER TABLE public.ch ALTER COLUMN a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int)
< ok 0 -
> exec
| ALTER TABLE public.p ADD CONSTRAINT p_a_not_null NOT NULL a;
| CREATE TABLE "public"."ch" (
|
| ) INHERITS ("public"."p");
| ALTER TABLE public.p ADD CONSTRAINT p_pkey PRIMARY KEY (a);
| ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null NO INHERIT;
| ALTER TABLE public.ch ALTER COLUMN a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (x int, a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column ch.x integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| column p.x integer storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (x int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ADD COLUMN a integer NOT NULL;
| ALTER TABLE public.p ADD CONSTRAINT p_pkey PRIMARY KEY (a);
| ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null NO INHERIT;
| ALTER TABLE public.ch ALTER COLUMN a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column ch.x integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| column p.x integer storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int NOT NULL NO INHERIT); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null INHERIT;
| ALTER TABLE public.p ADD CONSTRAINT p_pkey PRIMARY KEY (a);
| ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null NO INHERIT;
| ALTER TABLE public.ch ALTER COLUMN a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int NOT NULL); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p ADD CONSTRAINT p_pkey PRIMARY KEY (a);
| ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null NO INHERIT;
| ALTER TABLE public.ch ALTER COLUMN a DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.p_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.ch ADD CONSTRAINT p_a_not_null NOT NULL a;
| ALTER TABLE public.p ADD CONSTRAINT p_a_not_null NOT NULL a;
| ALTER TABLE public.p ADD CONSTRAINT p_pkey PRIMARY KEY (a);
| ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.p_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint p.p_a_not_null NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| constraint p.p_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX p_pkey ON public.p USING btree (a)
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL)
< ok 0 -
> exec
| ALTER TABLE public.t RENAME CONSTRAINT x TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int NOT NULL)
< ok 0 -
> exec
| ALTER TABLE public.t RENAME CONSTRAINT t_a_not_null TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.y NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint gc.y NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint p.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)
< ok 0 -
> exec
| ALTER TABLE public.p RENAME CONSTRAINT x TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column gc.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.y NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint gc.y NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint p.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
< row
: string
| inherits gc ch 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE pt (a int CONSTRAINT y NOT NULL) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column pt.a integer not null storage p local true inherited 0
< row
: string
| column pt1.a integer not null storage p local false inherited 1
< row
: string
| constraint pt.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint pt1.y NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| inherits pt1 pt 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE pt (a int CONSTRAINT x NOT NULL) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1)
< ok 0 -
> exec
| ALTER TABLE public.pt RENAME CONSTRAINT x TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column pt.a integer not null storage p local true inherited 0
< row
: string
| column pt1.a integer not null storage p local false inherited 1
< row
: string
| constraint pt.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint pt1.y NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| inherits pt1 pt 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT y NOT NULL NO INHERIT); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.y NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT x NOT NULL NO INHERIT); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p RENAME CONSTRAINT x TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint p.y NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE p RENAME CONSTRAINT x TO y; ALTER TABLE p ALTER CONSTRAINT y NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint p.y NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE public.p RENAME CONSTRAINT x TO y;
| ALTER TABLE public.p ALTER CONSTRAINT y NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint p.y NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL NO INHERIT)
< ok 0 -
> exec
| ALTER TABLE public.t RENAME CONSTRAINT x TO y;
| ALTER TABLE public.t ALTER CONSTRAINT y INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.y NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint p.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT x NOT NULL a NOT VALID
< ok 0 -
> exec
| ALTER TABLE public.p RENAME CONSTRAINT x TO y;
| ALTER TABLE public.p VALIDATE CONSTRAINT y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local false inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.y NOT NULL a local false inherited 1 no inherit false valid true
< row
: string
| constraint p.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT y NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL)
< ok 0 -
> exec
| ALTER TABLE public.t DROP CONSTRAINT x;
| ALTER TABLE public.t ADD CONSTRAINT y NOT NULL a NOT VALID
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a NOT VALID local true inherited 0 no inherit false valid false
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL PRIMARY KEY)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.t_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| index CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL PRIMARY KEY)
< ok 0 -
> exec
| ALTER TABLE public.t RENAME CONSTRAINT x TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.t_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| index CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT y NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.t_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| constraint t.y NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL)
< ok 0 -
> exec
| ALTER TABLE public.t RENAME CONSTRAINT x TO y;
| ALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a);
| ALTER TABLE public.t ALTER CONSTRAINT y NO INHERIT
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.t_pkey PRIMARY KEY (a) local true inherited 0 no inherit true valid true
< row
: string
| constraint t.y NOT NULL a NO INHERIT local true inherited 0 no inherit true valid true
< row
: string
| index CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL, CONSTRAINT y CHECK (a > 0))
< ok 0 -
> exec
| ALTER TABLE public.t DROP CONSTRAINT y;
| ALTER TABLE public.t RENAME CONSTRAINT x TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)
< ok 0 -
> exec
| ALTER TABLE public.t DROP COLUMN b;
| ALTER TABLE public.t RENAME CONSTRAINT x TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL, CONSTRAINT x CHECK (a > 0))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.x CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL)
< ok 0 -
> exec
| ALTER TABLE public.t RENAME CONSTRAINT x TO y;
| ALTER TABLE public.t ADD CONSTRAINT x CHECK ((a > 0))
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.x CHECK ((a > 0)) local true inherited 0 no inherit false valid true
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int CONSTRAINT y NOT NULL) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int CONSTRAINT x NOT NULL) SERVER s
< ok 0 -
> exec
| ALTER TABLE "public"."ft" RENAME CONSTRAINT x TO y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int CONSTRAINT y NOT NULL) SERVER s
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT x NOT NULL a NOT VALID
< ok 0 -
> exec
| ALTER TABLE "public"."ft" RENAME CONSTRAINT x TO y;
| ALTER FOREIGN TABLE "public"."ft" VALIDATE CONSTRAINT y
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ft.a integer not null storage p local true inherited 0
< row
: string
| constraint ft.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 2)); DROP PUBLICATION IF EXISTS pub; CREATE PUBLICATION pub FOR TABLE t
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer storage p local true inherited 0
< row
: string
| column t.b integer generated v expr (a + 2) storage p local true inherited 0
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); DROP PUBLICATION IF EXISTS pub; CREATE PUBLICATION pub FOR TABLE t
< ok 0 -
> exec
| ALTER TABLE public.t ALTER COLUMN b SET EXPRESSION AS ((a + 2))
< error
| 0A000 ALTER TABLE / SET EXPRESSION is not supported for virtual generated columns in tables that are part of a publication
| detail: Column "b" of relation "t" is a virtual generated column.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int NOT NULL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.t_a_not_null NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL)
< ok 0 -
> exec
|
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| constraint t.x NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| column t.b integer not null storage p local true inherited 0
< row
: string
| constraint t.x NOT NULL b local true inherited 0 no inherit false valid true
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)
< ok 0 -
> exec
|
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| column t.b integer not null storage p local true inherited 0
< row
: string
| constraint t.x NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| constraint t.y NOT NULL b local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| column t.b integer storage p local true inherited 0
< row
: string
| constraint t.y NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)
< ok 0 -
> exec
| ALTER TABLE public.t ALTER COLUMN b DROP NOT NULL
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column t.a integer not null storage p local true inherited 0
< row
: string
| column t.b integer storage p local true inherited 0
< row
: string
| constraint t.x NOT NULL a local true inherited 0 no inherit false valid true
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT y NOT NULL); CREATE TABLE ch (a int CONSTRAINT c NOT NULL) INHERITS (p)
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local true inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.c NOT NULL a local true inherited 1 no inherit false valid true
< row
: string
| constraint p.y NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch (a int CONSTRAINT c NOT NULL) INHERITS (p)
< ok 0 -
> exec
|
< ok 0 -
> query
|
| SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
|   || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
|   || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
|   || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
|   || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
|   || ' storage ' || a.attstorage::text
|   || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
|   || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
|   || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
|   || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
| FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
| UNION ALL
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
|   || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
| WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
| UNION ALL
| SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
|   || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
|      JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
|      JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
|      WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
| WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
| UNION ALL
| SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
| JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
| WHERE c.relnamespace = 'public'::regnamespace
| UNION ALL
| SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| UNION ALL
| SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
| ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| column ch.a integer not null storage p local true inherited 1
< row
: string
| column p.a integer not null storage p local true inherited 0
< row
: string
| constraint ch.c NOT NULL a local true inherited 1 no inherit false valid true
< row
: string
| constraint p.x NOT NULL a local true inherited 0 no inherit false valid true
< row
: string
| inherits ch p 1
> exec
| DROP PUBLICATION IF EXISTS pub
< ok 0 -
