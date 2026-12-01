-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestContainerMigrationReachesTarget default#1
> exec
| CREATE FOREIGN DATA WRAPPER reaches_fdw; CREATE SERVER reaches_srv FOREIGN DATA WRAPPER reaches_fdw;
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_1" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_1"
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_2" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_2"
< ok 0 -
> exec
| SET search_path TO "test_1", public;
| CREATE TABLE p (id int, k int) PARTITION BY RANGE (k);
| CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10);
| CREATE INDEX p_k_idx ON p (k);
|
< ok 0 -
> exec
| SET search_path TO "test_1", public;
| CREATE TABLE "q" (
|     "id" integer,
|     "k" integer,
|     CONSTRAINT "q_k_id_key" UNIQUE ("k", "id")
| ) PARTITION BY LIST ("k");
| CREATE TABLE "p2" PARTITION OF "p" FOR VALUES FROM ('10') TO ('20');
| CREATE TABLE "q1" PARTITION OF "q" FOR VALUES IN ('1') PARTITION BY RANGE ("id");
| CREATE TABLE "q1a" PARTITION OF "q1" FOR VALUES FROM ('0') TO ('10');
| CREATE INDEX q1a_expr_id_idx ON q1a ((k + 1)) INCLUDE (id);
| CREATE INDEX q1a_k_idx ON q1a (k);
| CREATE INDEX p1_id_idx ON p1 (id);
| CREATE INDEX p2_id_idx ON p2 (id);
| CREATE INDEX q1_expr_id_idx ON q1 ((k + 1)) INCLUDE (id);
| CREATE INDEX q1_k_idx ON q1 (k);
| CREATE INDEX p_id_idx ON p (id);
| CREATE INDEX q_k_idx ON q (k);
| CREATE INDEX q_lower_idx ON q ((k + 1)) INCLUDE (id);
| ALTER INDEX p_id_idx ATTACH PARTITION p1_id_idx;
| ALTER INDEX p_id_idx ATTACH PARTITION p2_id_idx;
| ALTER INDEX q_k_idx ATTACH PARTITION q1_k_idx;
| ALTER INDEX q_lower_idx ATTACH PARTITION q1_expr_id_idx;
| ALTER INDEX q1_k_idx ATTACH PARTITION q1a_k_idx;
| ALTER INDEX q1_expr_id_idx ATTACH PARTITION q1a_expr_id_idx
< ok 0 -
> exec
| SET search_path TO "test_2", public;
| CREATE TABLE p (id int, k int) PARTITION BY RANGE (k);
| CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10);
| CREATE INDEX p_k_idx ON p (k);
| CREATE INDEX p_id_idx ON p (id);
| CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20);
| CREATE TABLE q (id int, k int, UNIQUE (k, id)) PARTITION BY LIST (k);
| CREATE TABLE q1 PARTITION OF q FOR VALUES IN (1) PARTITION BY RANGE (id);
| CREATE TABLE q1a PARTITION OF q1 FOR VALUES FROM (0) TO (10);
| CREATE INDEX q_k_idx ON q (k);
| CREATE INDEX q_lower_idx ON q ((k + 1)) INCLUDE (id);
< ok 0 -
> query
|
| 		SELECT c.relname, c.relkind::text
| 		FROM pg_class c
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND c.relkind IN ('r', 'v', 'm', 'f', 'p')
| 		ORDER BY c.relname
: string
| test_1
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| p
: string
| p
< row
: string
| p1
: string
| r
< row
: string
| p2
: string
| r
< row
: string
| q
: string
| p
< row
: string
| q1
: string
| p
< row
: string
| q1a
: string
| r
> query ^
: string
| test_2
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| p
: string
| p
< row
: string
| p1
: string
| r
< row
: string
| p2
: string
| r
< row
: string
| q
: string
| p
< row
: string
| q1
: string
| p
< row
: string
| q1a
: string
| r
> query
|
| 		SELECT table_name, column_name, data_type, is_nullable,
| 		       column_default, identity_generation, generation_expression,
| 		       ordinal_position
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| test_1
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| p
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| p
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| p1
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| p1
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| p2
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| p2
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| q
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| q
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| q1
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| q1
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| q1a
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| q1a
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query ^
: string
| test_2
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| p
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| p
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| p1
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| p1
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| p2
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| p2
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| q
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| q
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| q1
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| q1
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| q1a
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| q1a
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query
|
| 		SELECT indexname, indexdef
| 		FROM pg_indexes
| 		WHERE schemaname = $1
| 		ORDER BY indexname
: string
| test_1
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< row
: string
| p1_id_idx
: string
| CREATE INDEX p1_id_idx ON test_1.p1 USING btree (id)
< row
: string
| p1_k_idx
: string
| CREATE INDEX p1_k_idx ON test_1.p1 USING btree (k)
< row
: string
| p2_id_idx
: string
| CREATE INDEX p2_id_idx ON test_1.p2 USING btree (id)
< row
: string
| p2_k_idx
: string
| CREATE INDEX p2_k_idx ON test_1.p2 USING btree (k)
< row
: string
| p_id_idx
: string
| CREATE INDEX p_id_idx ON ONLY test_1.p USING btree (id)
< row
: string
| p_k_idx
: string
| CREATE INDEX p_k_idx ON ONLY test_1.p USING btree (k)
< row
: string
| q1_expr_id_idx
: string
| CREATE INDEX q1_expr_id_idx ON ONLY test_1.q1 USING btree (((k + 1))) INCLUDE (id)
< row
: string
| q1_k_id_key
: string
| CREATE UNIQUE INDEX q1_k_id_key ON ONLY test_1.q1 USING btree (k, id)
< row
: string
| q1_k_idx
: string
| CREATE INDEX q1_k_idx ON ONLY test_1.q1 USING btree (k)
< row
: string
| q1a_expr_id_idx
: string
| CREATE INDEX q1a_expr_id_idx ON test_1.q1a USING btree (((k + 1))) INCLUDE (id)
< row
: string
| q1a_k_id_key
: string
| CREATE UNIQUE INDEX q1a_k_id_key ON test_1.q1a USING btree (k, id)
< row
: string
| q1a_k_idx
: string
| CREATE INDEX q1a_k_idx ON test_1.q1a USING btree (k)
< row
: string
| q_k_id_key
: string
| CREATE UNIQUE INDEX q_k_id_key ON ONLY test_1.q USING btree (k, id)
< row
: string
| q_k_idx
: string
| CREATE INDEX q_k_idx ON ONLY test_1.q USING btree (k)
< row
: string
| q_lower_idx
: string
| CREATE INDEX q_lower_idx ON ONLY test_1.q USING btree (((k + 1))) INCLUDE (id)
> query ^
: string
| test_2
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< row
: string
| p1_id_idx
: string
| CREATE INDEX p1_id_idx ON test_2.p1 USING btree (id)
< row
: string
| p1_k_idx
: string
| CREATE INDEX p1_k_idx ON test_2.p1 USING btree (k)
< row
: string
| p2_id_idx
: string
| CREATE INDEX p2_id_idx ON test_2.p2 USING btree (id)
< row
: string
| p2_k_idx
: string
| CREATE INDEX p2_k_idx ON test_2.p2 USING btree (k)
< row
: string
| p_id_idx
: string
| CREATE INDEX p_id_idx ON ONLY test_2.p USING btree (id)
< row
: string
| p_k_idx
: string
| CREATE INDEX p_k_idx ON ONLY test_2.p USING btree (k)
< row
: string
| q1_expr_id_idx
: string
| CREATE INDEX q1_expr_id_idx ON ONLY test_2.q1 USING btree (((k + 1))) INCLUDE (id)
< row
: string
| q1_k_id_key
: string
| CREATE UNIQUE INDEX q1_k_id_key ON ONLY test_2.q1 USING btree (k, id)
< row
: string
| q1_k_idx
: string
| CREATE INDEX q1_k_idx ON ONLY test_2.q1 USING btree (k)
< row
: string
| q1a_expr_id_idx
: string
| CREATE INDEX q1a_expr_id_idx ON test_2.q1a USING btree (((k + 1))) INCLUDE (id)
< row
: string
| q1a_k_id_key
: string
| CREATE UNIQUE INDEX q1a_k_id_key ON test_2.q1a USING btree (k, id)
< row
: string
| q1a_k_idx
: string
| CREATE INDEX q1a_k_idx ON test_2.q1a USING btree (k)
< row
: string
| q_k_id_key
: string
| CREATE UNIQUE INDEX q_k_id_key ON ONLY test_2.q USING btree (k, id)
< row
: string
| q_k_idx
: string
| CREATE INDEX q_k_idx ON ONLY test_2.q USING btree (k)
< row
: string
| q_lower_idx
: string
| CREATE INDEX q_lower_idx ON ONLY test_2.q USING btree (((k + 1))) INCLUDE (id)
> query
|
| 		SELECT con.conname, con.contype::text,
| 		       c.relname,
| 		       pg_get_constraintdef(con.oid)
| 		FROM pg_constraint con
| 		JOIN pg_class c ON c.oid = con.conrelid
| 		JOIN pg_namespace n ON n.oid = con.connamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, con.conname
: string
| test_1
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< row
: string
| q_k_id_key
: string
| u
: string
| q
: string
| UNIQUE (k, id)
< row
: string
| q1_k_id_key
: string
| u
: string
| q1
: string
| UNIQUE (k, id)
< row
: string
| q1a_k_id_key
: string
| u
: string
| q1a
: string
| UNIQUE (k, id)
> query ^
: string
| test_2
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< row
: string
| q_k_id_key
: string
| u
: string
| q
: string
| UNIQUE (k, id)
< row
: string
| q1_k_id_key
: string
| u
: string
| q1
: string
| UNIQUE (k, id)
< row
: string
| q1a_k_id_key
: string
| u
: string
| q1a
: string
| UNIQUE (k, id)
> query
|
| 		SELECT p.proname,
| 		       pg_get_function_result(p.oid),
| 		       pg_get_function_arguments(p.oid),
| 		       p.prosrc,
| 		       l.lanname,
| 		       p.provolatile::text,
| 		       p.proisstrict,
| 		       CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END,
| 		       p.proleakproof,
| 		       p.proparallel::text
| 		FROM pg_proc p
| 		JOIN pg_namespace n ON n.oid = p.pronamespace
| 		JOIN pg_language l ON l.oid = p.prolang
| 		WHERE n.nspname = $1
| 		ORDER BY p.proname, pg_get_function_arguments(p.oid)
: string
| test_1
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query ^
: string
| test_2
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query
|
| 		SELECT tg.tgname, c.relname,
| 		       pg_get_triggerdef(tg.oid)
| 		FROM pg_trigger tg
| 		JOIN pg_class c ON c.oid = tg.tgrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND NOT tg.tgisinternal
| 		ORDER BY c.relname, tg.tgname
: string
| test_1
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query ^
: string
| test_2
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query
|
| 		SELECT s.sequencename, s.data_type,
| 		       s.start_value, s.increment_by,
| 		       s.min_value, s.max_value, s.cycle
| 		FROM pg_sequences s
| 		WHERE s.schemaname = $1
| 		ORDER BY s.sequencename
: string
| test_1
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query ^
: string
| test_2
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query
|
| 		SELECT t.typname,
| 		       string_agg(e.enumlabel, ',' ORDER BY e.enumsortorder)
| 		FROM pg_type t
| 		JOIN pg_namespace n ON n.oid = t.typnamespace
| 		JOIN pg_enum e ON e.enumtypid = t.oid
| 		WHERE n.nspname = $1
| 		GROUP BY t.typname
| 		ORDER BY t.typname
: string
| test_1
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query ^
: string
| test_2
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query
|
| 		SELECT viewname, definition, NULL::text
| 		FROM pg_views
| 		WHERE schemaname = $1
| 		ORDER BY viewname
: string
| test_1
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
> query ^
: string
| test_2
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
> query
|
| 		SELECT
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN
| 					CASE rel.relkind
| 						WHEN 'r' THEN 'TABLE'
| 						WHEN 'v' THEN 'VIEW'
| 						WHEN 'm' THEN 'MATERIALIZED VIEW'
| 						WHEN 'S' THEN 'SEQUENCE'
| 						WHEN 'i' THEN 'INDEX'
| 						ELSE 'RELATION'
| 					END
| 				WHEN 'pg_type'::regclass THEN 'TYPE'
| 				WHEN 'pg_proc'::regclass THEN 'FUNCTION'
| 				WHEN 'pg_namespace'::regclass THEN 'SCHEMA'
| 				ELSE c.classoid::regclass::text
| 			END AS object_type,
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN rel.relname
| 				WHEN 'pg_type'::regclass THEN typ.typname
| 				WHEN 'pg_proc'::regclass THEN pro.proname
| 				WHEN 'pg_namespace'::regclass THEN nsp.nspname
| 				ELSE c.objoid::text
| 			END AS object_name,
| 			d.description
| 		FROM pg_description d
| 		JOIN (
| 			SELECT objoid, classoid,
| 			       CASE WHEN classoid = 'pg_class'::regclass THEN (SELECT relnamespace FROM pg_class WHERE oid = objoid)
| 			            WHEN classoid = 'pg_type'::regclass THEN (SELECT typnamespace FROM pg_type WHERE oid = objoid)
| 			            WHEN classoid = 'pg_proc'::regclass THEN (SELECT pronamespace FROM pg_proc WHERE oid = objoid)
| 			            WHEN classoid = 'pg_namespace'::regclass THEN objoid
| 			            ELSE 0
| 			       END AS nsoid
| 			FROM pg_description
| 			WHERE objsubid = 0
| 		) c ON c.objoid = d.objoid AND c.classoid = d.classoid
| 		LEFT JOIN pg_class rel ON d.classoid = 'pg_class'::regclass AND d.objoid = rel.oid
| 		LEFT JOIN pg_type typ ON d.classoid = 'pg_type'::regclass AND d.objoid = typ.oid
| 		LEFT JOIN pg_proc pro ON d.classoid = 'pg_proc'::regclass AND d.objoid = pro.oid
| 		LEFT JOIN pg_namespace nsp ON d.classoid = 'pg_namespace'::regclass AND d.objoid = nsp.oid
| 		JOIN pg_namespace fns ON fns.oid = c.nsoid
| 		WHERE fns.nspname = $1
| 		  AND d.objsubid = 0
| 		ORDER BY object_type, object_name
: string
| test_1
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_2
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT 'COLUMN' AS object_type,
| 		       c.relname || '.' || a.attname AS object_name,
| 		       d.description
| 		FROM pg_description d
| 		JOIN pg_class c ON d.objoid = c.oid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = d.objsubid
| 		WHERE n.nspname = $1
| 		  AND d.classoid = 'pg_class'::regclass
| 		  AND d.objsubid > 0
| 		ORDER BY c.relname, a.attnum
: string
| test_1
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_2
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT pol.polname, c.relname,
| 		       pol.polcmd::text,
| 		       CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
| 		       array_to_string(
| 		           ARRAY(SELECT rolname FROM pg_roles WHERE oid = ANY(pol.polroles)), ','
| 		       ),
| 		       pg_get_expr(pol.polqual, pol.polrelid),
| 		       pg_get_expr(pol.polwithcheck, pol.polrelid)
| 		FROM pg_policy pol
| 		JOIN pg_class c ON c.oid = pol.polrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, pol.polname
: string
| test_1
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query ^
: string
| test_2
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query
|
| SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
| FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
| UNION ALL
| SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
| FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
| UNION ALL
| SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
| FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
| UNION ALL
| SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
| ORDER BY 1
: string
| test_1
< result
< column "?column?" "TEXT"
< row
: string
| p RANGE (k) 
< row
: string
| p1  FOR VALUES FROM (0) TO (10)
< row
: string
| p1_id_idx valid=true parent=p_id_idx
< row
: string
| p1_k_idx valid=true parent=p_k_idx
< row
: string
| p2  FOR VALUES FROM (10) TO (20)
< row
: string
| p2_id_idx valid=true parent=p_id_idx
< row
: string
| p2_k_idx valid=true parent=p_k_idx
< row
: string
| p_id_idx valid=true parent=
< row
: string
| p_k_idx valid=true parent=
< row
: string
| q LIST (k) 
< row
: string
| q1 RANGE (id) FOR VALUES IN (1)
< row
: string
| q1_expr_id_idx valid=true parent=q_lower_idx
< row
: string
| q1_k_id_key valid=true parent=q_k_id_key
< row
: string
| q1_k_idx valid=true parent=q_k_idx
< row
: string
| q1a  FOR VALUES FROM (0) TO (10)
< row
: string
| q1a_expr_id_idx valid=true parent=q1_expr_id_idx
< row
: string
| q1a_k_id_key valid=true parent=q1_k_id_key
< row
: string
| q1a_k_idx valid=true parent=q1_k_idx
< row
: string
| q_k_id_key valid=true parent=
< row
: string
| q_k_idx valid=true parent=
< row
: string
| q_lower_idx valid=true parent=
> query ^
: string
| test_2
< result
< column "?column?" "TEXT"
< row
: string
| p RANGE (k) 
< row
: string
| p1  FOR VALUES FROM (0) TO (10)
< row
: string
| p1_id_idx valid=true parent=p_id_idx
< row
: string
| p1_k_idx valid=true parent=p_k_idx
< row
: string
| p2  FOR VALUES FROM (10) TO (20)
< row
: string
| p2_id_idx valid=true parent=p_id_idx
< row
: string
| p2_k_idx valid=true parent=p_k_idx
< row
: string
| p_id_idx valid=true parent=
< row
: string
| p_k_idx valid=true parent=
< row
: string
| q LIST (k) 
< row
: string
| q1 RANGE (id) FOR VALUES IN (1)
< row
: string
| q1_expr_id_idx valid=true parent=q_lower_idx
< row
: string
| q1_k_id_key valid=true parent=q_k_id_key
< row
: string
| q1_k_idx valid=true parent=q_k_idx
< row
: string
| q1a  FOR VALUES FROM (0) TO (10)
< row
: string
| q1a_expr_id_idx valid=true parent=q1_expr_id_idx
< row
: string
| q1a_k_id_key valid=true parent=q1_k_id_key
< row
: string
| q1a_k_idx valid=true parent=q1_k_idx
< row
: string
| q_k_id_key valid=true parent=
< row
: string
| q_k_idx valid=true parent=
< row
: string
| q_lower_idx valid=true parent=
> exec
| DROP SCHEMA IF EXISTS "test_2" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_1" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_3" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_3"
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_4" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_4"
< ok 0 -
> exec
| SET search_path TO "test_3", public;
| CREATE TABLE ia (id int GENERATED ALWAYS AS IDENTITY); CREATE TABLE ib (id int GENERATED BY DEFAULT AS IDENTITY);
|
< ok 0 -
> exec
| SET search_path TO "test_3", public;
| ALTER TABLE ia ALTER COLUMN id SET GENERATED BY DEFAULT;
| ALTER TABLE ib ALTER COLUMN id SET GENERATED ALWAYS
< ok 0 -
> exec
| SET search_path TO "test_4", public;
| CREATE TABLE ia (id int GENERATED BY DEFAULT AS IDENTITY); CREATE TABLE ib (id int GENERATED ALWAYS AS IDENTITY);
< ok 0 -
> query
|
| 		SELECT c.relname, c.relkind::text
| 		FROM pg_class c
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND c.relkind IN ('r', 'v', 'm', 'f', 'p')
| 		ORDER BY c.relname
: string
| test_3
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| ia
: string
| r
< row
: string
| ib
: string
| r
> query ^
: string
| test_4
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| ia
: string
| r
< row
: string
| ib
: string
| r
> query
|
| 		SELECT table_name, column_name, data_type, is_nullable,
| 		       column_default, identity_generation, generation_expression,
| 		       ordinal_position
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| test_3
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| ia
: string
| id
: string
| integer
: string
| NO
: null
: string
| BY DEFAULT
: null
: int64 1
< row
: string
| ib
: string
| id
: string
| integer
: string
| NO
: null
: string
| ALWAYS
: null
: int64 1
> query ^
: string
| test_4
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| ia
: string
| id
: string
| integer
: string
| NO
: null
: string
| BY DEFAULT
: null
: int64 1
< row
: string
| ib
: string
| id
: string
| integer
: string
| NO
: null
: string
| ALWAYS
: null
: int64 1
> query
|
| 		SELECT indexname, indexdef
| 		FROM pg_indexes
| 		WHERE schemaname = $1
| 		ORDER BY indexname
: string
| test_3
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
> query ^
: string
| test_4
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
> query
|
| 		SELECT con.conname, con.contype::text,
| 		       c.relname,
| 		       pg_get_constraintdef(con.oid)
| 		FROM pg_constraint con
| 		JOIN pg_class c ON c.oid = con.conrelid
| 		JOIN pg_namespace n ON n.oid = con.connamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, con.conname
: string
| test_3
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
> query ^
: string
| test_4
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
> query
|
| 		SELECT p.proname,
| 		       pg_get_function_result(p.oid),
| 		       pg_get_function_arguments(p.oid),
| 		       p.prosrc,
| 		       l.lanname,
| 		       p.provolatile::text,
| 		       p.proisstrict,
| 		       CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END,
| 		       p.proleakproof,
| 		       p.proparallel::text
| 		FROM pg_proc p
| 		JOIN pg_namespace n ON n.oid = p.pronamespace
| 		JOIN pg_language l ON l.oid = p.prolang
| 		WHERE n.nspname = $1
| 		ORDER BY p.proname, pg_get_function_arguments(p.oid)
: string
| test_3
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query ^
: string
| test_4
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query
|
| 		SELECT tg.tgname, c.relname,
| 		       pg_get_triggerdef(tg.oid)
| 		FROM pg_trigger tg
| 		JOIN pg_class c ON c.oid = tg.tgrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND NOT tg.tgisinternal
| 		ORDER BY c.relname, tg.tgname
: string
| test_3
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query ^
: string
| test_4
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query
|
| 		SELECT s.sequencename, s.data_type,
| 		       s.start_value, s.increment_by,
| 		       s.min_value, s.max_value, s.cycle
| 		FROM pg_sequences s
| 		WHERE s.schemaname = $1
| 		ORDER BY s.sequencename
: string
| test_3
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
< row
: string
| ia_id_seq
: string
| integer
: int64 1
: int64 1
: int64 1
: int64 2147483647
: bool false
< row
: string
| ib_id_seq
: string
| integer
: int64 1
: int64 1
: int64 1
: int64 2147483647
: bool false
> query ^
: string
| test_4
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
< row
: string
| ia_id_seq
: string
| integer
: int64 1
: int64 1
: int64 1
: int64 2147483647
: bool false
< row
: string
| ib_id_seq
: string
| integer
: int64 1
: int64 1
: int64 1
: int64 2147483647
: bool false
> query
|
| 		SELECT t.typname,
| 		       string_agg(e.enumlabel, ',' ORDER BY e.enumsortorder)
| 		FROM pg_type t
| 		JOIN pg_namespace n ON n.oid = t.typnamespace
| 		JOIN pg_enum e ON e.enumtypid = t.oid
| 		WHERE n.nspname = $1
| 		GROUP BY t.typname
| 		ORDER BY t.typname
: string
| test_3
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query ^
: string
| test_4
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query
|
| 		SELECT viewname, definition, NULL::text
| 		FROM pg_views
| 		WHERE schemaname = $1
| 		ORDER BY viewname
: string
| test_3
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
> query ^
: string
| test_4
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
> query
|
| 		SELECT
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN
| 					CASE rel.relkind
| 						WHEN 'r' THEN 'TABLE'
| 						WHEN 'v' THEN 'VIEW'
| 						WHEN 'm' THEN 'MATERIALIZED VIEW'
| 						WHEN 'S' THEN 'SEQUENCE'
| 						WHEN 'i' THEN 'INDEX'
| 						ELSE 'RELATION'
| 					END
| 				WHEN 'pg_type'::regclass THEN 'TYPE'
| 				WHEN 'pg_proc'::regclass THEN 'FUNCTION'
| 				WHEN 'pg_namespace'::regclass THEN 'SCHEMA'
| 				ELSE c.classoid::regclass::text
| 			END AS object_type,
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN rel.relname
| 				WHEN 'pg_type'::regclass THEN typ.typname
| 				WHEN 'pg_proc'::regclass THEN pro.proname
| 				WHEN 'pg_namespace'::regclass THEN nsp.nspname
| 				ELSE c.objoid::text
| 			END AS object_name,
| 			d.description
| 		FROM pg_description d
| 		JOIN (
| 			SELECT objoid, classoid,
| 			       CASE WHEN classoid = 'pg_class'::regclass THEN (SELECT relnamespace FROM pg_class WHERE oid = objoid)
| 			            WHEN classoid = 'pg_type'::regclass THEN (SELECT typnamespace FROM pg_type WHERE oid = objoid)
| 			            WHEN classoid = 'pg_proc'::regclass THEN (SELECT pronamespace FROM pg_proc WHERE oid = objoid)
| 			            WHEN classoid = 'pg_namespace'::regclass THEN objoid
| 			            ELSE 0
| 			       END AS nsoid
| 			FROM pg_description
| 			WHERE objsubid = 0
| 		) c ON c.objoid = d.objoid AND c.classoid = d.classoid
| 		LEFT JOIN pg_class rel ON d.classoid = 'pg_class'::regclass AND d.objoid = rel.oid
| 		LEFT JOIN pg_type typ ON d.classoid = 'pg_type'::regclass AND d.objoid = typ.oid
| 		LEFT JOIN pg_proc pro ON d.classoid = 'pg_proc'::regclass AND d.objoid = pro.oid
| 		LEFT JOIN pg_namespace nsp ON d.classoid = 'pg_namespace'::regclass AND d.objoid = nsp.oid
| 		JOIN pg_namespace fns ON fns.oid = c.nsoid
| 		WHERE fns.nspname = $1
| 		  AND d.objsubid = 0
| 		ORDER BY object_type, object_name
: string
| test_3
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_4
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT 'COLUMN' AS object_type,
| 		       c.relname || '.' || a.attname AS object_name,
| 		       d.description
| 		FROM pg_description d
| 		JOIN pg_class c ON d.objoid = c.oid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = d.objsubid
| 		WHERE n.nspname = $1
| 		  AND d.classoid = 'pg_class'::regclass
| 		  AND d.objsubid > 0
| 		ORDER BY c.relname, a.attnum
: string
| test_3
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_4
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT pol.polname, c.relname,
| 		       pol.polcmd::text,
| 		       CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
| 		       array_to_string(
| 		           ARRAY(SELECT rolname FROM pg_roles WHERE oid = ANY(pol.polroles)), ','
| 		       ),
| 		       pg_get_expr(pol.polqual, pol.polrelid),
| 		       pg_get_expr(pol.polwithcheck, pol.polrelid)
| 		FROM pg_policy pol
| 		JOIN pg_class c ON c.oid = pol.polrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, pol.polname
: string
| test_3
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query ^
: string
| test_4
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query
|
| SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
| FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
| UNION ALL
| SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
| FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
| UNION ALL
| SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
| FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
| UNION ALL
| SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
| ORDER BY 1
: string
| test_3
< result
< column "?column?" "TEXT"
< row
: string
| ia  
< row
: string
| ia.id identity=d
< row
: string
| ia_id_seq cache=1
< row
: string
| ib  
< row
: string
| ib.id identity=a
< row
: string
| ib_id_seq cache=1
> query ^
: string
| test_4
< result
< column "?column?" "TEXT"
< row
: string
| ia  
< row
: string
| ia.id identity=d
< row
: string
| ia_id_seq cache=1
< row
: string
| ib  
< row
: string
| ib.id identity=a
< row
: string
| ib_id_seq cache=1
> exec
| DROP SCHEMA IF EXISTS "test_4" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_3" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_5" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_5"
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_6" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_6"
< ok 0 -
> exec
| SET search_path TO "test_5", public;
| CREATE TABLE pi (id int GENERATED ALWAYS AS IDENTITY, k int) PARTITION BY RANGE (k);
| CREATE TABLE pi1 PARTITION OF pi FOR VALUES FROM (0) TO (10);
|
< ok 0 -
> exec
| SET search_path TO "test_5", public;
| ALTER TABLE pi ALTER COLUMN id SET GENERATED BY DEFAULT
< ok 0 -
> exec
| SET search_path TO "test_6", public;
| CREATE TABLE pi (id int GENERATED BY DEFAULT AS IDENTITY, k int) PARTITION BY RANGE (k);
| CREATE TABLE pi1 PARTITION OF pi FOR VALUES FROM (0) TO (10);
< ok 0 -
> query
|
| 		SELECT c.relname, c.relkind::text
| 		FROM pg_class c
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND c.relkind IN ('r', 'v', 'm', 'f', 'p')
| 		ORDER BY c.relname
: string
| test_5
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| pi
: string
| p
< row
: string
| pi1
: string
| r
> query ^
: string
| test_6
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| pi
: string
| p
< row
: string
| pi1
: string
| r
> query
|
| 		SELECT table_name, column_name, data_type, is_nullable,
| 		       column_default, identity_generation, generation_expression,
| 		       ordinal_position
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| test_5
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| pi
: string
| id
: string
| integer
: string
| NO
: null
: string
| BY DEFAULT
: null
: int64 1
< row
: string
| pi
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| pi1
: string
| id
: string
| integer
: string
| NO
: null
: string
| BY DEFAULT
: null
: int64 1
< row
: string
| pi1
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query ^
: string
| test_6
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| pi
: string
| id
: string
| integer
: string
| NO
: null
: string
| BY DEFAULT
: null
: int64 1
< row
: string
| pi
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| pi1
: string
| id
: string
| integer
: string
| NO
: null
: string
| BY DEFAULT
: null
: int64 1
< row
: string
| pi1
: string
| k
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query
|
| 		SELECT indexname, indexdef
| 		FROM pg_indexes
| 		WHERE schemaname = $1
| 		ORDER BY indexname
: string
| test_5
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
> query ^
: string
| test_6
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
> query
|
| 		SELECT con.conname, con.contype::text,
| 		       c.relname,
| 		       pg_get_constraintdef(con.oid)
| 		FROM pg_constraint con
| 		JOIN pg_class c ON c.oid = con.conrelid
| 		JOIN pg_namespace n ON n.oid = con.connamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, con.conname
: string
| test_5
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
> query ^
: string
| test_6
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
> query
|
| 		SELECT p.proname,
| 		       pg_get_function_result(p.oid),
| 		       pg_get_function_arguments(p.oid),
| 		       p.prosrc,
| 		       l.lanname,
| 		       p.provolatile::text,
| 		       p.proisstrict,
| 		       CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END,
| 		       p.proleakproof,
| 		       p.proparallel::text
| 		FROM pg_proc p
| 		JOIN pg_namespace n ON n.oid = p.pronamespace
| 		JOIN pg_language l ON l.oid = p.prolang
| 		WHERE n.nspname = $1
| 		ORDER BY p.proname, pg_get_function_arguments(p.oid)
: string
| test_5
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query ^
: string
| test_6
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query
|
| 		SELECT tg.tgname, c.relname,
| 		       pg_get_triggerdef(tg.oid)
| 		FROM pg_trigger tg
| 		JOIN pg_class c ON c.oid = tg.tgrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND NOT tg.tgisinternal
| 		ORDER BY c.relname, tg.tgname
: string
| test_5
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query ^
: string
| test_6
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query
|
| 		SELECT s.sequencename, s.data_type,
| 		       s.start_value, s.increment_by,
| 		       s.min_value, s.max_value, s.cycle
| 		FROM pg_sequences s
| 		WHERE s.schemaname = $1
| 		ORDER BY s.sequencename
: string
| test_5
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
< row
: string
| pi_id_seq
: string
| integer
: int64 1
: int64 1
: int64 1
: int64 2147483647
: bool false
> query ^
: string
| test_6
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
< row
: string
| pi_id_seq
: string
| integer
: int64 1
: int64 1
: int64 1
: int64 2147483647
: bool false
> query
|
| 		SELECT t.typname,
| 		       string_agg(e.enumlabel, ',' ORDER BY e.enumsortorder)
| 		FROM pg_type t
| 		JOIN pg_namespace n ON n.oid = t.typnamespace
| 		JOIN pg_enum e ON e.enumtypid = t.oid
| 		WHERE n.nspname = $1
| 		GROUP BY t.typname
| 		ORDER BY t.typname
: string
| test_5
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query ^
: string
| test_6
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query
|
| 		SELECT viewname, definition, NULL::text
| 		FROM pg_views
| 		WHERE schemaname = $1
| 		ORDER BY viewname
: string
| test_5
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
> query ^
: string
| test_6
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
> query
|
| 		SELECT
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN
| 					CASE rel.relkind
| 						WHEN 'r' THEN 'TABLE'
| 						WHEN 'v' THEN 'VIEW'
| 						WHEN 'm' THEN 'MATERIALIZED VIEW'
| 						WHEN 'S' THEN 'SEQUENCE'
| 						WHEN 'i' THEN 'INDEX'
| 						ELSE 'RELATION'
| 					END
| 				WHEN 'pg_type'::regclass THEN 'TYPE'
| 				WHEN 'pg_proc'::regclass THEN 'FUNCTION'
| 				WHEN 'pg_namespace'::regclass THEN 'SCHEMA'
| 				ELSE c.classoid::regclass::text
| 			END AS object_type,
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN rel.relname
| 				WHEN 'pg_type'::regclass THEN typ.typname
| 				WHEN 'pg_proc'::regclass THEN pro.proname
| 				WHEN 'pg_namespace'::regclass THEN nsp.nspname
| 				ELSE c.objoid::text
| 			END AS object_name,
| 			d.description
| 		FROM pg_description d
| 		JOIN (
| 			SELECT objoid, classoid,
| 			       CASE WHEN classoid = 'pg_class'::regclass THEN (SELECT relnamespace FROM pg_class WHERE oid = objoid)
| 			            WHEN classoid = 'pg_type'::regclass THEN (SELECT typnamespace FROM pg_type WHERE oid = objoid)
| 			            WHEN classoid = 'pg_proc'::regclass THEN (SELECT pronamespace FROM pg_proc WHERE oid = objoid)
| 			            WHEN classoid = 'pg_namespace'::regclass THEN objoid
| 			            ELSE 0
| 			       END AS nsoid
| 			FROM pg_description
| 			WHERE objsubid = 0
| 		) c ON c.objoid = d.objoid AND c.classoid = d.classoid
| 		LEFT JOIN pg_class rel ON d.classoid = 'pg_class'::regclass AND d.objoid = rel.oid
| 		LEFT JOIN pg_type typ ON d.classoid = 'pg_type'::regclass AND d.objoid = typ.oid
| 		LEFT JOIN pg_proc pro ON d.classoid = 'pg_proc'::regclass AND d.objoid = pro.oid
| 		LEFT JOIN pg_namespace nsp ON d.classoid = 'pg_namespace'::regclass AND d.objoid = nsp.oid
| 		JOIN pg_namespace fns ON fns.oid = c.nsoid
| 		WHERE fns.nspname = $1
| 		  AND d.objsubid = 0
| 		ORDER BY object_type, object_name
: string
| test_5
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_6
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT 'COLUMN' AS object_type,
| 		       c.relname || '.' || a.attname AS object_name,
| 		       d.description
| 		FROM pg_description d
| 		JOIN pg_class c ON d.objoid = c.oid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = d.objsubid
| 		WHERE n.nspname = $1
| 		  AND d.classoid = 'pg_class'::regclass
| 		  AND d.objsubid > 0
| 		ORDER BY c.relname, a.attnum
: string
| test_5
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_6
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT pol.polname, c.relname,
| 		       pol.polcmd::text,
| 		       CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
| 		       array_to_string(
| 		           ARRAY(SELECT rolname FROM pg_roles WHERE oid = ANY(pol.polroles)), ','
| 		       ),
| 		       pg_get_expr(pol.polqual, pol.polrelid),
| 		       pg_get_expr(pol.polwithcheck, pol.polrelid)
| 		FROM pg_policy pol
| 		JOIN pg_class c ON c.oid = pol.polrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, pol.polname
: string
| test_5
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query ^
: string
| test_6
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query
|
| SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
| FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
| UNION ALL
| SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
| FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
| UNION ALL
| SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
| FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
| UNION ALL
| SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
| ORDER BY 1
: string
| test_5
< result
< column "?column?" "TEXT"
< row
: string
| pi RANGE (k) 
< row
: string
| pi.id identity=d
< row
: string
| pi1  FOR VALUES FROM (0) TO (10)
< row
: string
| pi1.id identity=d
< row
: string
| pi_id_seq cache=1
> query ^
: string
| test_6
< result
< column "?column?" "TEXT"
< row
: string
| pi RANGE (k) 
< row
: string
| pi.id identity=d
< row
: string
| pi1  FOR VALUES FROM (0) TO (10)
< row
: string
| pi1.id identity=d
< row
: string
| pi_id_seq cache=1
> exec
| DROP SCHEMA IF EXISTS "test_6" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_5" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_7" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_7"
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_8" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_8"
< ok 0 -
> exec
| SET search_path TO "test_7", public;
| CREATE TABLE pk (id int NOT NULL, v int NOT NULL, PRIMARY KEY (id, v)) PARTITION BY RANGE (id);
| CREATE TABLE pk1 PARTITION OF pk FOR VALUES FROM (0) TO (10);
| CREATE TABLE pk2 PARTITION OF pk FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (id);
| CREATE TABLE pk2a PARTITION OF pk2 FOR VALUES FROM (10) TO (20);
| CREATE INDEX pk_v_idx ON pk (v);
| CREATE TABLE ref (id int, v int, FOREIGN KEY (id, v) REFERENCES pk);
| CREATE VIEW pkv AS SELECT id, v FROM pk;
| INSERT INTO pk VALUES (1, 1), (11, 2);
< ok 2 -
> exec
| SET search_path TO "test_7", public;
| ALTER TABLE "pk" DETACH PARTITION "pk1";
| ALTER TABLE "pk" DETACH PARTITION "pk2";
| DROP VIEW IF EXISTS "pkv";
| DROP TABLE "pk" CASCADE;
| CREATE TABLE "pk" (
|     "id" integer NOT NULL,
|     "v" integer NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY ("id", "v")
| ) PARTITION BY LIST ("v");
| CREATE TABLE "pk3" PARTITION OF "pk" FOR VALUES IN ('3');
| CREATE VIEW "pkv" AS  SELECT id,
|     v
|    FROM pk;
| CREATE INDEX pk3_v_idx ON pk3 (v);
| CREATE INDEX pk_v_idx ON pk (v);
| ALTER INDEX pk_v_idx ATTACH PARTITION pk3_v_idx;
| ALTER TABLE "pk" ATTACH PARTITION "pk1" FOR VALUES IN ('1');
| ALTER TABLE "pk" ATTACH PARTITION "pk2" FOR VALUES IN ('2');
| ALTER TABLE ref ADD CONSTRAINT ref_id_v_fkey FOREIGN KEY (id, v) REFERENCES pk (id, v)
< ok 0 -
> exec
| SET search_path TO "test_8", public;
| CREATE TABLE pk (id int NOT NULL, v int NOT NULL, PRIMARY KEY (id, v)) PARTITION BY LIST (v);
| CREATE TABLE pk1 PARTITION OF pk FOR VALUES IN (1);
| CREATE TABLE pk2 PARTITION OF pk FOR VALUES IN (2) PARTITION BY RANGE (id);
| CREATE TABLE pk2a PARTITION OF pk2 FOR VALUES FROM (10) TO (20);
| CREATE TABLE pk3 PARTITION OF pk FOR VALUES IN (3);
| CREATE INDEX pk_v_idx ON pk (v);
| CREATE TABLE ref (id int, v int, FOREIGN KEY (id, v) REFERENCES pk);
| CREATE VIEW pkv AS SELECT id, v FROM pk;
< ok 0 -
> query
|
| 		SELECT c.relname, c.relkind::text
| 		FROM pg_class c
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND c.relkind IN ('r', 'v', 'm', 'f', 'p')
| 		ORDER BY c.relname
: string
| test_7
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| pk
: string
| p
< row
: string
| pk1
: string
| r
< row
: string
| pk2
: string
| p
< row
: string
| pk2a
: string
| r
< row
: string
| pk3
: string
| r
< row
: string
| pkv
: string
| v
< row
: string
| ref
: string
| r
> query ^
: string
| test_8
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| pk
: string
| p
< row
: string
| pk1
: string
| r
< row
: string
| pk2
: string
| p
< row
: string
| pk2a
: string
| r
< row
: string
| pk3
: string
| r
< row
: string
| pkv
: string
| v
< row
: string
| ref
: string
| r
> query
|
| 		SELECT table_name, column_name, data_type, is_nullable,
| 		       column_default, identity_generation, generation_expression,
| 		       ordinal_position
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| test_7
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| pk
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk1
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk1
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2a
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2a
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk3
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk3
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pkv
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| pkv
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| ref
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| ref
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query ^
: string
| test_8
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| pk
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk1
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk1
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2a
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2a
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk3
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk3
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pkv
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| pkv
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| ref
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| ref
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query
|
| 		SELECT indexname, indexdef
| 		FROM pg_indexes
| 		WHERE schemaname = $1
| 		ORDER BY indexname
: string
| test_7
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< row
: string
| pk1_pkey
: string
| CREATE UNIQUE INDEX pk1_pkey ON test_7.pk1 USING btree (id, v)
< row
: string
| pk1_v_idx
: string
| CREATE INDEX pk1_v_idx ON test_7.pk1 USING btree (v)
< row
: string
| pk2_pkey
: string
| CREATE UNIQUE INDEX pk2_pkey ON ONLY test_7.pk2 USING btree (id, v)
< row
: string
| pk2_v_idx
: string
| CREATE INDEX pk2_v_idx ON ONLY test_7.pk2 USING btree (v)
< row
: string
| pk2a_pkey
: string
| CREATE UNIQUE INDEX pk2a_pkey ON test_7.pk2a USING btree (id, v)
< row
: string
| pk2a_v_idx
: string
| CREATE INDEX pk2a_v_idx ON test_7.pk2a USING btree (v)
< row
: string
| pk3_pkey
: string
| CREATE UNIQUE INDEX pk3_pkey ON test_7.pk3 USING btree (id, v)
< row
: string
| pk3_v_idx
: string
| CREATE INDEX pk3_v_idx ON test_7.pk3 USING btree (v)
< row
: string
| pk_pkey
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY test_7.pk USING btree (id, v)
< row
: string
| pk_v_idx
: string
| CREATE INDEX pk_v_idx ON ONLY test_7.pk USING btree (v)
> query ^
: string
| test_8
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< row
: string
| pk1_pkey
: string
| CREATE UNIQUE INDEX pk1_pkey ON test_8.pk1 USING btree (id, v)
< row
: string
| pk1_v_idx
: string
| CREATE INDEX pk1_v_idx ON test_8.pk1 USING btree (v)
< row
: string
| pk2_pkey
: string
| CREATE UNIQUE INDEX pk2_pkey ON ONLY test_8.pk2 USING btree (id, v)
< row
: string
| pk2_v_idx
: string
| CREATE INDEX pk2_v_idx ON ONLY test_8.pk2 USING btree (v)
< row
: string
| pk2a_pkey
: string
| CREATE UNIQUE INDEX pk2a_pkey ON test_8.pk2a USING btree (id, v)
< row
: string
| pk2a_v_idx
: string
| CREATE INDEX pk2a_v_idx ON test_8.pk2a USING btree (v)
< row
: string
| pk3_pkey
: string
| CREATE UNIQUE INDEX pk3_pkey ON test_8.pk3 USING btree (id, v)
< row
: string
| pk3_v_idx
: string
| CREATE INDEX pk3_v_idx ON test_8.pk3 USING btree (v)
< row
: string
| pk_pkey
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY test_8.pk USING btree (id, v)
< row
: string
| pk_v_idx
: string
| CREATE INDEX pk_v_idx ON ONLY test_8.pk USING btree (v)
> query
|
| 		SELECT con.conname, con.contype::text,
| 		       c.relname,
| 		       pg_get_constraintdef(con.oid)
| 		FROM pg_constraint con
| 		JOIN pg_class c ON c.oid = con.conrelid
| 		JOIN pg_namespace n ON n.oid = con.connamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, con.conname
: string
| test_7
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< row
: string
| pk_pkey
: string
| p
: string
| pk
: string
| PRIMARY KEY (id, v)
< row
: string
| pk1_pkey
: string
| p
: string
| pk1
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2_pkey
: string
| p
: string
| pk2
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2a_pkey
: string
| p
: string
| pk2a
: string
| PRIMARY KEY (id, v)
< row
: string
| pk3_pkey
: string
| p
: string
| pk3
: string
| PRIMARY KEY (id, v)
< row
: string
| ref_id_v_fkey
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_7.pk(id, v)
< row
: string
| ref_id_v_fkey1
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_7.pk1(id, v)
< row
: string
| ref_id_v_fkey2
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_7.pk2(id, v)
< row
: string
| ref_id_v_fkey3
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_7.pk2a(id, v)
< row
: string
| ref_id_v_fkey4
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_7.pk3(id, v)
> query ^
: string
| test_8
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< row
: string
| pk_pkey
: string
| p
: string
| pk
: string
| PRIMARY KEY (id, v)
< row
: string
| pk1_pkey
: string
| p
: string
| pk1
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2_pkey
: string
| p
: string
| pk2
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2a_pkey
: string
| p
: string
| pk2a
: string
| PRIMARY KEY (id, v)
< row
: string
| pk3_pkey
: string
| p
: string
| pk3
: string
| PRIMARY KEY (id, v)
< row
: string
| ref_id_v_fkey
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk(id, v)
< row
: string
| ref_id_v_fkey1
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk1(id, v)
< row
: string
| ref_id_v_fkey2
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk2(id, v)
< row
: string
| ref_id_v_fkey3
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk2a(id, v)
< row
: string
| ref_id_v_fkey4
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk3(id, v)
> query
|
| 		SELECT p.proname,
| 		       pg_get_function_result(p.oid),
| 		       pg_get_function_arguments(p.oid),
| 		       p.prosrc,
| 		       l.lanname,
| 		       p.provolatile::text,
| 		       p.proisstrict,
| 		       CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END,
| 		       p.proleakproof,
| 		       p.proparallel::text
| 		FROM pg_proc p
| 		JOIN pg_namespace n ON n.oid = p.pronamespace
| 		JOIN pg_language l ON l.oid = p.prolang
| 		WHERE n.nspname = $1
| 		ORDER BY p.proname, pg_get_function_arguments(p.oid)
: string
| test_7
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query ^
: string
| test_8
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query
|
| 		SELECT tg.tgname, c.relname,
| 		       pg_get_triggerdef(tg.oid)
| 		FROM pg_trigger tg
| 		JOIN pg_class c ON c.oid = tg.tgrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND NOT tg.tgisinternal
| 		ORDER BY c.relname, tg.tgname
: string
| test_7
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query ^
: string
| test_8
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query
|
| 		SELECT s.sequencename, s.data_type,
| 		       s.start_value, s.increment_by,
| 		       s.min_value, s.max_value, s.cycle
| 		FROM pg_sequences s
| 		WHERE s.schemaname = $1
| 		ORDER BY s.sequencename
: string
| test_7
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query ^
: string
| test_8
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query
|
| 		SELECT t.typname,
| 		       string_agg(e.enumlabel, ',' ORDER BY e.enumsortorder)
| 		FROM pg_type t
| 		JOIN pg_namespace n ON n.oid = t.typnamespace
| 		JOIN pg_enum e ON e.enumtypid = t.oid
| 		WHERE n.nspname = $1
| 		GROUP BY t.typname
| 		ORDER BY t.typname
: string
| test_7
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query ^
: string
| test_8
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query
|
| 		SELECT viewname, definition, NULL::text
| 		FROM pg_views
| 		WHERE schemaname = $1
| 		ORDER BY viewname
: string
| test_7
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
< row
: string
| pkv
: string
|  SELECT id,
|     v
|    FROM test_7.pk;
: null
> query ^
: string
| test_8
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
< row
: string
| pkv
: string
|  SELECT id,
|     v
|    FROM pk;
: null
> query
|
| 		SELECT
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN
| 					CASE rel.relkind
| 						WHEN 'r' THEN 'TABLE'
| 						WHEN 'v' THEN 'VIEW'
| 						WHEN 'm' THEN 'MATERIALIZED VIEW'
| 						WHEN 'S' THEN 'SEQUENCE'
| 						WHEN 'i' THEN 'INDEX'
| 						ELSE 'RELATION'
| 					END
| 				WHEN 'pg_type'::regclass THEN 'TYPE'
| 				WHEN 'pg_proc'::regclass THEN 'FUNCTION'
| 				WHEN 'pg_namespace'::regclass THEN 'SCHEMA'
| 				ELSE c.classoid::regclass::text
| 			END AS object_type,
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN rel.relname
| 				WHEN 'pg_type'::regclass THEN typ.typname
| 				WHEN 'pg_proc'::regclass THEN pro.proname
| 				WHEN 'pg_namespace'::regclass THEN nsp.nspname
| 				ELSE c.objoid::text
| 			END AS object_name,
| 			d.description
| 		FROM pg_description d
| 		JOIN (
| 			SELECT objoid, classoid,
| 			       CASE WHEN classoid = 'pg_class'::regclass THEN (SELECT relnamespace FROM pg_class WHERE oid = objoid)
| 			            WHEN classoid = 'pg_type'::regclass THEN (SELECT typnamespace FROM pg_type WHERE oid = objoid)
| 			            WHEN classoid = 'pg_proc'::regclass THEN (SELECT pronamespace FROM pg_proc WHERE oid = objoid)
| 			            WHEN classoid = 'pg_namespace'::regclass THEN objoid
| 			            ELSE 0
| 			       END AS nsoid
| 			FROM pg_description
| 			WHERE objsubid = 0
| 		) c ON c.objoid = d.objoid AND c.classoid = d.classoid
| 		LEFT JOIN pg_class rel ON d.classoid = 'pg_class'::regclass AND d.objoid = rel.oid
| 		LEFT JOIN pg_type typ ON d.classoid = 'pg_type'::regclass AND d.objoid = typ.oid
| 		LEFT JOIN pg_proc pro ON d.classoid = 'pg_proc'::regclass AND d.objoid = pro.oid
| 		LEFT JOIN pg_namespace nsp ON d.classoid = 'pg_namespace'::regclass AND d.objoid = nsp.oid
| 		JOIN pg_namespace fns ON fns.oid = c.nsoid
| 		WHERE fns.nspname = $1
| 		  AND d.objsubid = 0
| 		ORDER BY object_type, object_name
: string
| test_7
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_8
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT 'COLUMN' AS object_type,
| 		       c.relname || '.' || a.attname AS object_name,
| 		       d.description
| 		FROM pg_description d
| 		JOIN pg_class c ON d.objoid = c.oid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = d.objsubid
| 		WHERE n.nspname = $1
| 		  AND d.classoid = 'pg_class'::regclass
| 		  AND d.objsubid > 0
| 		ORDER BY c.relname, a.attnum
: string
| test_7
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_8
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT pol.polname, c.relname,
| 		       pol.polcmd::text,
| 		       CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
| 		       array_to_string(
| 		           ARRAY(SELECT rolname FROM pg_roles WHERE oid = ANY(pol.polroles)), ','
| 		       ),
| 		       pg_get_expr(pol.polqual, pol.polrelid),
| 		       pg_get_expr(pol.polwithcheck, pol.polrelid)
| 		FROM pg_policy pol
| 		JOIN pg_class c ON c.oid = pol.polrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, pol.polname
: string
| test_7
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query ^
: string
| test_8
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query
|
| SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
| FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
| UNION ALL
| SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
| FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
| UNION ALL
| SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
| FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
| UNION ALL
| SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
| ORDER BY 1
: string
| test_7
< result
< column "?column?" "TEXT"
< row
: string
| pk LIST (v) 
< row
: string
| pk1  FOR VALUES IN (1)
< row
: string
| pk1_pkey valid=true parent=pk_pkey
< row
: string
| pk1_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2 RANGE (id) FOR VALUES IN (2)
< row
: string
| pk2_pkey valid=true parent=pk_pkey
< row
: string
| pk2_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2a  FOR VALUES FROM (10) TO (20)
< row
: string
| pk2a_pkey valid=true parent=pk2_pkey
< row
: string
| pk2a_v_idx valid=true parent=pk2_v_idx
< row
: string
| pk3  FOR VALUES IN (3)
< row
: string
| pk3_pkey valid=true parent=pk_pkey
< row
: string
| pk3_v_idx valid=true parent=pk_v_idx
< row
: string
| pk_pkey valid=true parent=
< row
: string
| pk_v_idx valid=true parent=
< row
: string
| ref  
> query ^
: string
| test_8
< result
< column "?column?" "TEXT"
< row
: string
| pk LIST (v) 
< row
: string
| pk1  FOR VALUES IN (1)
< row
: string
| pk1_pkey valid=true parent=pk_pkey
< row
: string
| pk1_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2 RANGE (id) FOR VALUES IN (2)
< row
: string
| pk2_pkey valid=true parent=pk_pkey
< row
: string
| pk2_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2a  FOR VALUES FROM (10) TO (20)
< row
: string
| pk2a_pkey valid=true parent=pk2_pkey
< row
: string
| pk2a_v_idx valid=true parent=pk2_v_idx
< row
: string
| pk3  FOR VALUES IN (3)
< row
: string
| pk3_pkey valid=true parent=pk_pkey
< row
: string
| pk3_v_idx valid=true parent=pk_v_idx
< row
: string
| pk_pkey valid=true parent=
< row
: string
| pk_v_idx valid=true parent=
< row
: string
| ref  
> query
| SELECT count(*) FROM "test_7".pk
< result
< column "count" "INT8"
< row
: int64 2
> exec
| DROP SCHEMA IF EXISTS "test_8" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_7" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_9" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_9"
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_10" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_10"
< ok 0 -
> exec
| SET search_path TO "test_9", public;
| CREATE TABLE pk (id int NOT NULL, v int NOT NULL, PRIMARY KEY (id, v)) PARTITION BY RANGE (id);
| CREATE TABLE pk1 PARTITION OF pk FOR VALUES FROM (0) TO (10);
| CREATE TABLE pk2 PARTITION OF pk FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (id);
| CREATE TABLE pk2a PARTITION OF pk2 FOR VALUES FROM (10) TO (20);
| CREATE INDEX pk_v_idx ON pk (v);
| CREATE TABLE ref (id int, v int, FOREIGN KEY (id, v) REFERENCES pk);
| CREATE VIEW pkv AS SELECT id, v FROM pk;
| INSERT INTO pk VALUES (1, 1), (11, 2);
< ok 2 -
> exec
| SET search_path TO "test_9", public;
| ALTER TABLE "pk2" DETACH PARTITION "pk2a";
| ALTER TABLE "pk" DETACH PARTITION "pk2";
| DROP TABLE "pk2" CASCADE;
| CREATE TABLE "pk2" (
|     "id" integer NOT NULL,
|     "v" integer NOT NULL,
|     CONSTRAINT "pk2_pkey" PRIMARY KEY ("id", "v")
| ) PARTITION BY LIST ("id");
| CREATE INDEX pk2_v_idx ON pk2 (v);
| ALTER TABLE "pk2" ATTACH PARTITION "pk2a" FOR VALUES IN ('11');
| ALTER TABLE "pk" ATTACH PARTITION "pk2" FOR VALUES FROM ('10') TO ('20')
< ok 0 -
> exec
| SET search_path TO "test_10", public;
| CREATE TABLE pk (id int NOT NULL, v int NOT NULL, PRIMARY KEY (id, v)) PARTITION BY RANGE (id);
| CREATE TABLE pk1 PARTITION OF pk FOR VALUES FROM (0) TO (10);
| CREATE TABLE pk2 PARTITION OF pk FOR VALUES FROM (10) TO (20) PARTITION BY LIST (id);
| CREATE TABLE pk2a PARTITION OF pk2 FOR VALUES IN (11);
| CREATE INDEX pk_v_idx ON pk (v);
| CREATE TABLE ref (id int, v int, FOREIGN KEY (id, v) REFERENCES pk);
| CREATE VIEW pkv AS SELECT id, v FROM pk;
< ok 0 -
> query
|
| 		SELECT c.relname, c.relkind::text
| 		FROM pg_class c
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND c.relkind IN ('r', 'v', 'm', 'f', 'p')
| 		ORDER BY c.relname
: string
| test_9
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| pk
: string
| p
< row
: string
| pk1
: string
| r
< row
: string
| pk2
: string
| p
< row
: string
| pk2a
: string
| r
< row
: string
| pkv
: string
| v
< row
: string
| ref
: string
| r
> query ^
: string
| test_10
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| pk
: string
| p
< row
: string
| pk1
: string
| r
< row
: string
| pk2
: string
| p
< row
: string
| pk2a
: string
| r
< row
: string
| pkv
: string
| v
< row
: string
| ref
: string
| r
> query
|
| 		SELECT table_name, column_name, data_type, is_nullable,
| 		       column_default, identity_generation, generation_expression,
| 		       ordinal_position
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| test_9
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| pk
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk1
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk1
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2a
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2a
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pkv
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| pkv
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| ref
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| ref
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query ^
: string
| test_10
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| pk
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk1
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk1
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2a
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2a
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pkv
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| pkv
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| ref
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| ref
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query
|
| 		SELECT indexname, indexdef
| 		FROM pg_indexes
| 		WHERE schemaname = $1
| 		ORDER BY indexname
: string
| test_9
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< row
: string
| pk1_pkey
: string
| CREATE UNIQUE INDEX pk1_pkey ON test_9.pk1 USING btree (id, v)
< row
: string
| pk1_v_idx
: string
| CREATE INDEX pk1_v_idx ON test_9.pk1 USING btree (v)
< row
: string
| pk2_pkey
: string
| CREATE UNIQUE INDEX pk2_pkey ON ONLY test_9.pk2 USING btree (id, v)
< row
: string
| pk2_v_idx
: string
| CREATE INDEX pk2_v_idx ON ONLY test_9.pk2 USING btree (v)
< row
: string
| pk2a_pkey
: string
| CREATE UNIQUE INDEX pk2a_pkey ON test_9.pk2a USING btree (id, v)
< row
: string
| pk2a_v_idx
: string
| CREATE INDEX pk2a_v_idx ON test_9.pk2a USING btree (v)
< row
: string
| pk_pkey
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY test_9.pk USING btree (id, v)
< row
: string
| pk_v_idx
: string
| CREATE INDEX pk_v_idx ON ONLY test_9.pk USING btree (v)
> query ^
: string
| test_10
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< row
: string
| pk1_pkey
: string
| CREATE UNIQUE INDEX pk1_pkey ON test_10.pk1 USING btree (id, v)
< row
: string
| pk1_v_idx
: string
| CREATE INDEX pk1_v_idx ON test_10.pk1 USING btree (v)
< row
: string
| pk2_pkey
: string
| CREATE UNIQUE INDEX pk2_pkey ON ONLY test_10.pk2 USING btree (id, v)
< row
: string
| pk2_v_idx
: string
| CREATE INDEX pk2_v_idx ON ONLY test_10.pk2 USING btree (v)
< row
: string
| pk2a_pkey
: string
| CREATE UNIQUE INDEX pk2a_pkey ON test_10.pk2a USING btree (id, v)
< row
: string
| pk2a_v_idx
: string
| CREATE INDEX pk2a_v_idx ON test_10.pk2a USING btree (v)
< row
: string
| pk_pkey
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY test_10.pk USING btree (id, v)
< row
: string
| pk_v_idx
: string
| CREATE INDEX pk_v_idx ON ONLY test_10.pk USING btree (v)
> query
|
| 		SELECT con.conname, con.contype::text,
| 		       c.relname,
| 		       pg_get_constraintdef(con.oid)
| 		FROM pg_constraint con
| 		JOIN pg_class c ON c.oid = con.conrelid
| 		JOIN pg_namespace n ON n.oid = con.connamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, con.conname
: string
| test_9
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< row
: string
| pk_pkey
: string
| p
: string
| pk
: string
| PRIMARY KEY (id, v)
< row
: string
| pk1_pkey
: string
| p
: string
| pk1
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2_pkey
: string
| p
: string
| pk2
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2a_pkey
: string
| p
: string
| pk2a
: string
| PRIMARY KEY (id, v)
< row
: string
| ref_id_v_fkey
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_9.pk(id, v)
< row
: string
| ref_id_v_fkey1
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_9.pk1(id, v)
< row
: string
| ref_id_v_fkey2
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_9.pk2(id, v)
< row
: string
| ref_id_v_fkey3
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_9.pk2a(id, v)
> query ^
: string
| test_10
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< row
: string
| pk_pkey
: string
| p
: string
| pk
: string
| PRIMARY KEY (id, v)
< row
: string
| pk1_pkey
: string
| p
: string
| pk1
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2_pkey
: string
| p
: string
| pk2
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2a_pkey
: string
| p
: string
| pk2a
: string
| PRIMARY KEY (id, v)
< row
: string
| ref_id_v_fkey
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk(id, v)
< row
: string
| ref_id_v_fkey1
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk1(id, v)
< row
: string
| ref_id_v_fkey2
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk2(id, v)
< row
: string
| ref_id_v_fkey3
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk2a(id, v)
> query
|
| 		SELECT p.proname,
| 		       pg_get_function_result(p.oid),
| 		       pg_get_function_arguments(p.oid),
| 		       p.prosrc,
| 		       l.lanname,
| 		       p.provolatile::text,
| 		       p.proisstrict,
| 		       CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END,
| 		       p.proleakproof,
| 		       p.proparallel::text
| 		FROM pg_proc p
| 		JOIN pg_namespace n ON n.oid = p.pronamespace
| 		JOIN pg_language l ON l.oid = p.prolang
| 		WHERE n.nspname = $1
| 		ORDER BY p.proname, pg_get_function_arguments(p.oid)
: string
| test_9
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query ^
: string
| test_10
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query
|
| 		SELECT tg.tgname, c.relname,
| 		       pg_get_triggerdef(tg.oid)
| 		FROM pg_trigger tg
| 		JOIN pg_class c ON c.oid = tg.tgrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND NOT tg.tgisinternal
| 		ORDER BY c.relname, tg.tgname
: string
| test_9
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query ^
: string
| test_10
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query
|
| 		SELECT s.sequencename, s.data_type,
| 		       s.start_value, s.increment_by,
| 		       s.min_value, s.max_value, s.cycle
| 		FROM pg_sequences s
| 		WHERE s.schemaname = $1
| 		ORDER BY s.sequencename
: string
| test_9
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query ^
: string
| test_10
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query
|
| 		SELECT t.typname,
| 		       string_agg(e.enumlabel, ',' ORDER BY e.enumsortorder)
| 		FROM pg_type t
| 		JOIN pg_namespace n ON n.oid = t.typnamespace
| 		JOIN pg_enum e ON e.enumtypid = t.oid
| 		WHERE n.nspname = $1
| 		GROUP BY t.typname
| 		ORDER BY t.typname
: string
| test_9
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query ^
: string
| test_10
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query
|
| 		SELECT viewname, definition, NULL::text
| 		FROM pg_views
| 		WHERE schemaname = $1
| 		ORDER BY viewname
: string
| test_9
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
< row
: string
| pkv
: string
|  SELECT id,
|     v
|    FROM test_9.pk;
: null
> query ^
: string
| test_10
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
< row
: string
| pkv
: string
|  SELECT id,
|     v
|    FROM pk;
: null
> query
|
| 		SELECT
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN
| 					CASE rel.relkind
| 						WHEN 'r' THEN 'TABLE'
| 						WHEN 'v' THEN 'VIEW'
| 						WHEN 'm' THEN 'MATERIALIZED VIEW'
| 						WHEN 'S' THEN 'SEQUENCE'
| 						WHEN 'i' THEN 'INDEX'
| 						ELSE 'RELATION'
| 					END
| 				WHEN 'pg_type'::regclass THEN 'TYPE'
| 				WHEN 'pg_proc'::regclass THEN 'FUNCTION'
| 				WHEN 'pg_namespace'::regclass THEN 'SCHEMA'
| 				ELSE c.classoid::regclass::text
| 			END AS object_type,
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN rel.relname
| 				WHEN 'pg_type'::regclass THEN typ.typname
| 				WHEN 'pg_proc'::regclass THEN pro.proname
| 				WHEN 'pg_namespace'::regclass THEN nsp.nspname
| 				ELSE c.objoid::text
| 			END AS object_name,
| 			d.description
| 		FROM pg_description d
| 		JOIN (
| 			SELECT objoid, classoid,
| 			       CASE WHEN classoid = 'pg_class'::regclass THEN (SELECT relnamespace FROM pg_class WHERE oid = objoid)
| 			            WHEN classoid = 'pg_type'::regclass THEN (SELECT typnamespace FROM pg_type WHERE oid = objoid)
| 			            WHEN classoid = 'pg_proc'::regclass THEN (SELECT pronamespace FROM pg_proc WHERE oid = objoid)
| 			            WHEN classoid = 'pg_namespace'::regclass THEN objoid
| 			            ELSE 0
| 			       END AS nsoid
| 			FROM pg_description
| 			WHERE objsubid = 0
| 		) c ON c.objoid = d.objoid AND c.classoid = d.classoid
| 		LEFT JOIN pg_class rel ON d.classoid = 'pg_class'::regclass AND d.objoid = rel.oid
| 		LEFT JOIN pg_type typ ON d.classoid = 'pg_type'::regclass AND d.objoid = typ.oid
| 		LEFT JOIN pg_proc pro ON d.classoid = 'pg_proc'::regclass AND d.objoid = pro.oid
| 		LEFT JOIN pg_namespace nsp ON d.classoid = 'pg_namespace'::regclass AND d.objoid = nsp.oid
| 		JOIN pg_namespace fns ON fns.oid = c.nsoid
| 		WHERE fns.nspname = $1
| 		  AND d.objsubid = 0
| 		ORDER BY object_type, object_name
: string
| test_9
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_10
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT 'COLUMN' AS object_type,
| 		       c.relname || '.' || a.attname AS object_name,
| 		       d.description
| 		FROM pg_description d
| 		JOIN pg_class c ON d.objoid = c.oid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = d.objsubid
| 		WHERE n.nspname = $1
| 		  AND d.classoid = 'pg_class'::regclass
| 		  AND d.objsubid > 0
| 		ORDER BY c.relname, a.attnum
: string
| test_9
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_10
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT pol.polname, c.relname,
| 		       pol.polcmd::text,
| 		       CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
| 		       array_to_string(
| 		           ARRAY(SELECT rolname FROM pg_roles WHERE oid = ANY(pol.polroles)), ','
| 		       ),
| 		       pg_get_expr(pol.polqual, pol.polrelid),
| 		       pg_get_expr(pol.polwithcheck, pol.polrelid)
| 		FROM pg_policy pol
| 		JOIN pg_class c ON c.oid = pol.polrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, pol.polname
: string
| test_9
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query ^
: string
| test_10
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query
|
| SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
| FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
| UNION ALL
| SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
| FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
| UNION ALL
| SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
| FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
| UNION ALL
| SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
| ORDER BY 1
: string
| test_9
< result
< column "?column?" "TEXT"
< row
: string
| pk RANGE (id) 
< row
: string
| pk1  FOR VALUES FROM (0) TO (10)
< row
: string
| pk1_pkey valid=true parent=pk_pkey
< row
: string
| pk1_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2 LIST (id) FOR VALUES FROM (10) TO (20)
< row
: string
| pk2_pkey valid=true parent=pk_pkey
< row
: string
| pk2_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2a  FOR VALUES IN (11)
< row
: string
| pk2a_pkey valid=true parent=pk2_pkey
< row
: string
| pk2a_v_idx valid=true parent=pk2_v_idx
< row
: string
| pk_pkey valid=true parent=
< row
: string
| pk_v_idx valid=true parent=
< row
: string
| ref  
> query ^
: string
| test_10
< result
< column "?column?" "TEXT"
< row
: string
| pk RANGE (id) 
< row
: string
| pk1  FOR VALUES FROM (0) TO (10)
< row
: string
| pk1_pkey valid=true parent=pk_pkey
< row
: string
| pk1_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2 LIST (id) FOR VALUES FROM (10) TO (20)
< row
: string
| pk2_pkey valid=true parent=pk_pkey
< row
: string
| pk2_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2a  FOR VALUES IN (11)
< row
: string
| pk2a_pkey valid=true parent=pk2_pkey
< row
: string
| pk2a_v_idx valid=true parent=pk2_v_idx
< row
: string
| pk_pkey valid=true parent=
< row
: string
| pk_v_idx valid=true parent=
< row
: string
| ref  
> query
| SELECT count(*) FROM "test_9".pk
< result
< column "count" "INT8"
< row
: int64 2
> exec
| DROP SCHEMA IF EXISTS "test_10" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_9" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_11" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_11"
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_12" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_12"
< ok 0 -
> exec
| SET search_path TO "test_11", public;
| CREATE TABLE fp (a int, b int) PARTITION BY RANGE (a);
| CREATE TABLE fp1 PARTITION OF fp FOR VALUES FROM (0) TO (10);
| CREATE FOREIGN TABLE fp2 PARTITION OF fp FOR VALUES FROM (10) TO (20) SERVER reaches_srv;
|
< ok 0 -
> exec
| SET search_path TO "test_11", public;
| ALTER TABLE "fp" DETACH PARTITION "fp1";
| ALTER TABLE "fp" DETACH PARTITION "fp2";
| DROP TABLE "fp" CASCADE;
| CREATE TABLE "fp" (
|     "a" integer,
|     "b" integer
| ) PARTITION BY RANGE ("b");
| ALTER TABLE "fp" ATTACH PARTITION "fp1" FOR VALUES FROM ('0') TO ('10');
| ALTER TABLE "fp" ATTACH PARTITION "fp2" FOR VALUES FROM ('10') TO ('20')
< ok 0 -
> exec
| SET search_path TO "test_12", public;
| CREATE TABLE fp (a int, b int) PARTITION BY RANGE (b);
| CREATE TABLE fp1 PARTITION OF fp FOR VALUES FROM (0) TO (10);
| CREATE FOREIGN TABLE fp2 PARTITION OF fp FOR VALUES FROM (10) TO (20) SERVER reaches_srv;
< ok 0 -
> query
|
| 		SELECT c.relname, c.relkind::text
| 		FROM pg_class c
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND c.relkind IN ('r', 'v', 'm', 'f', 'p')
| 		ORDER BY c.relname
: string
| test_11
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| fp
: string
| p
< row
: string
| fp1
: string
| r
< row
: string
| fp2
: string
| f
> query ^
: string
| test_12
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| fp
: string
| p
< row
: string
| fp1
: string
| r
< row
: string
| fp2
: string
| f
> query
|
| 		SELECT table_name, column_name, data_type, is_nullable,
| 		       column_default, identity_generation, generation_expression,
| 		       ordinal_position
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| test_11
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| fp
: string
| a
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| fp
: string
| b
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| fp1
: string
| a
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| fp1
: string
| b
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| fp2
: string
| a
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| fp2
: string
| b
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query ^
: string
| test_12
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| fp
: string
| a
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| fp
: string
| b
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| fp1
: string
| a
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| fp1
: string
| b
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| fp2
: string
| a
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| fp2
: string
| b
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query
|
| 		SELECT indexname, indexdef
| 		FROM pg_indexes
| 		WHERE schemaname = $1
| 		ORDER BY indexname
: string
| test_11
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
> query ^
: string
| test_12
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
> query
|
| 		SELECT con.conname, con.contype::text,
| 		       c.relname,
| 		       pg_get_constraintdef(con.oid)
| 		FROM pg_constraint con
| 		JOIN pg_class c ON c.oid = con.conrelid
| 		JOIN pg_namespace n ON n.oid = con.connamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, con.conname
: string
| test_11
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
> query ^
: string
| test_12
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
> query
|
| 		SELECT p.proname,
| 		       pg_get_function_result(p.oid),
| 		       pg_get_function_arguments(p.oid),
| 		       p.prosrc,
| 		       l.lanname,
| 		       p.provolatile::text,
| 		       p.proisstrict,
| 		       CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END,
| 		       p.proleakproof,
| 		       p.proparallel::text
| 		FROM pg_proc p
| 		JOIN pg_namespace n ON n.oid = p.pronamespace
| 		JOIN pg_language l ON l.oid = p.prolang
| 		WHERE n.nspname = $1
| 		ORDER BY p.proname, pg_get_function_arguments(p.oid)
: string
| test_11
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query ^
: string
| test_12
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query
|
| 		SELECT tg.tgname, c.relname,
| 		       pg_get_triggerdef(tg.oid)
| 		FROM pg_trigger tg
| 		JOIN pg_class c ON c.oid = tg.tgrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND NOT tg.tgisinternal
| 		ORDER BY c.relname, tg.tgname
: string
| test_11
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query ^
: string
| test_12
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query
|
| 		SELECT s.sequencename, s.data_type,
| 		       s.start_value, s.increment_by,
| 		       s.min_value, s.max_value, s.cycle
| 		FROM pg_sequences s
| 		WHERE s.schemaname = $1
| 		ORDER BY s.sequencename
: string
| test_11
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query ^
: string
| test_12
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query
|
| 		SELECT t.typname,
| 		       string_agg(e.enumlabel, ',' ORDER BY e.enumsortorder)
| 		FROM pg_type t
| 		JOIN pg_namespace n ON n.oid = t.typnamespace
| 		JOIN pg_enum e ON e.enumtypid = t.oid
| 		WHERE n.nspname = $1
| 		GROUP BY t.typname
| 		ORDER BY t.typname
: string
| test_11
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query ^
: string
| test_12
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query
|
| 		SELECT viewname, definition, NULL::text
| 		FROM pg_views
| 		WHERE schemaname = $1
| 		ORDER BY viewname
: string
| test_11
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
> query ^
: string
| test_12
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
> query
|
| 		SELECT
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN
| 					CASE rel.relkind
| 						WHEN 'r' THEN 'TABLE'
| 						WHEN 'v' THEN 'VIEW'
| 						WHEN 'm' THEN 'MATERIALIZED VIEW'
| 						WHEN 'S' THEN 'SEQUENCE'
| 						WHEN 'i' THEN 'INDEX'
| 						ELSE 'RELATION'
| 					END
| 				WHEN 'pg_type'::regclass THEN 'TYPE'
| 				WHEN 'pg_proc'::regclass THEN 'FUNCTION'
| 				WHEN 'pg_namespace'::regclass THEN 'SCHEMA'
| 				ELSE c.classoid::regclass::text
| 			END AS object_type,
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN rel.relname
| 				WHEN 'pg_type'::regclass THEN typ.typname
| 				WHEN 'pg_proc'::regclass THEN pro.proname
| 				WHEN 'pg_namespace'::regclass THEN nsp.nspname
| 				ELSE c.objoid::text
| 			END AS object_name,
| 			d.description
| 		FROM pg_description d
| 		JOIN (
| 			SELECT objoid, classoid,
| 			       CASE WHEN classoid = 'pg_class'::regclass THEN (SELECT relnamespace FROM pg_class WHERE oid = objoid)
| 			            WHEN classoid = 'pg_type'::regclass THEN (SELECT typnamespace FROM pg_type WHERE oid = objoid)
| 			            WHEN classoid = 'pg_proc'::regclass THEN (SELECT pronamespace FROM pg_proc WHERE oid = objoid)
| 			            WHEN classoid = 'pg_namespace'::regclass THEN objoid
| 			            ELSE 0
| 			       END AS nsoid
| 			FROM pg_description
| 			WHERE objsubid = 0
| 		) c ON c.objoid = d.objoid AND c.classoid = d.classoid
| 		LEFT JOIN pg_class rel ON d.classoid = 'pg_class'::regclass AND d.objoid = rel.oid
| 		LEFT JOIN pg_type typ ON d.classoid = 'pg_type'::regclass AND d.objoid = typ.oid
| 		LEFT JOIN pg_proc pro ON d.classoid = 'pg_proc'::regclass AND d.objoid = pro.oid
| 		LEFT JOIN pg_namespace nsp ON d.classoid = 'pg_namespace'::regclass AND d.objoid = nsp.oid
| 		JOIN pg_namespace fns ON fns.oid = c.nsoid
| 		WHERE fns.nspname = $1
| 		  AND d.objsubid = 0
| 		ORDER BY object_type, object_name
: string
| test_11
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_12
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT 'COLUMN' AS object_type,
| 		       c.relname || '.' || a.attname AS object_name,
| 		       d.description
| 		FROM pg_description d
| 		JOIN pg_class c ON d.objoid = c.oid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = d.objsubid
| 		WHERE n.nspname = $1
| 		  AND d.classoid = 'pg_class'::regclass
| 		  AND d.objsubid > 0
| 		ORDER BY c.relname, a.attnum
: string
| test_11
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_12
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT pol.polname, c.relname,
| 		       pol.polcmd::text,
| 		       CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
| 		       array_to_string(
| 		           ARRAY(SELECT rolname FROM pg_roles WHERE oid = ANY(pol.polroles)), ','
| 		       ),
| 		       pg_get_expr(pol.polqual, pol.polrelid),
| 		       pg_get_expr(pol.polwithcheck, pol.polrelid)
| 		FROM pg_policy pol
| 		JOIN pg_class c ON c.oid = pol.polrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, pol.polname
: string
| test_11
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query ^
: string
| test_12
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query
|
| SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
| FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
| UNION ALL
| SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
| FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
| UNION ALL
| SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
| FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
| UNION ALL
| SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
| ORDER BY 1
: string
| test_11
< result
< column "?column?" "TEXT"
< row
: string
| fp RANGE (b) 
< row
: string
| fp1  FOR VALUES FROM (0) TO (10)
> query ^
: string
| test_12
< result
< column "?column?" "TEXT"
< row
: string
| fp RANGE (b) 
< row
: string
| fp1  FOR VALUES FROM (0) TO (10)
> exec
| DROP SCHEMA IF EXISTS "test_12" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_11" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_13" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_13"
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_14" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_14"
< ok 0 -
> exec
| SET search_path TO "test_13", public;
| CREATE TABLE pk (id int NOT NULL, v int NOT NULL, PRIMARY KEY (id, v)) PARTITION BY LIST (v);
| CREATE TABLE pk1 PARTITION OF pk FOR VALUES IN (1);
| CREATE TABLE pk2 PARTITION OF pk FOR VALUES IN (2) PARTITION BY RANGE (id);
| CREATE TABLE pk2a PARTITION OF pk2 FOR VALUES FROM (10) TO (20);
| CREATE TABLE pk3 PARTITION OF pk FOR VALUES IN (3);
| CREATE INDEX pk_v_idx ON pk (v);
| CREATE TABLE ref (id int, v int, FOREIGN KEY (id, v) REFERENCES pk);
| CREATE VIEW pkv AS SELECT id, v FROM pk;
| INSERT INTO pk VALUES (1, 1), (11, 2);
< ok 2 -
> exec
| SET search_path TO "test_13", public;
| ALTER TABLE "pk" DETACH PARTITION "pk1";
| ALTER TABLE "pk" DETACH PARTITION "pk2";
| DROP VIEW IF EXISTS "pkv";
| DROP TABLE "pk3" CASCADE;
| DROP TABLE "pk" CASCADE;
| CREATE TABLE "pk" (
|     "id" integer NOT NULL,
|     "v" integer NOT NULL,
|     CONSTRAINT "pk_pkey" PRIMARY KEY ("id", "v")
| ) PARTITION BY RANGE ("id");
| CREATE VIEW "pkv" AS  SELECT id,
|     v
|    FROM pk;
| CREATE INDEX pk_v_idx ON pk (v);
| ALTER TABLE "pk" ATTACH PARTITION "pk1" FOR VALUES FROM ('0') TO ('10');
| ALTER TABLE "pk" ATTACH PARTITION "pk2" FOR VALUES FROM ('10') TO ('20');
| ALTER TABLE ref ADD CONSTRAINT ref_id_v_fkey FOREIGN KEY (id, v) REFERENCES pk (id, v)
< ok 0 -
> exec
| SET search_path TO "test_14", public;
| CREATE TABLE pk (id int NOT NULL, v int NOT NULL, PRIMARY KEY (id, v)) PARTITION BY RANGE (id);
| CREATE TABLE pk1 PARTITION OF pk FOR VALUES FROM (0) TO (10);
| CREATE TABLE pk2 PARTITION OF pk FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (id);
| CREATE TABLE pk2a PARTITION OF pk2 FOR VALUES FROM (10) TO (20);
| CREATE INDEX pk_v_idx ON pk (v);
| CREATE TABLE ref (id int, v int, FOREIGN KEY (id, v) REFERENCES pk);
| CREATE VIEW pkv AS SELECT id, v FROM pk;
< ok 0 -
> query
|
| 		SELECT c.relname, c.relkind::text
| 		FROM pg_class c
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND c.relkind IN ('r', 'v', 'm', 'f', 'p')
| 		ORDER BY c.relname
: string
| test_13
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| pk
: string
| p
< row
: string
| pk1
: string
| r
< row
: string
| pk2
: string
| p
< row
: string
| pk2a
: string
| r
< row
: string
| pkv
: string
| v
< row
: string
| ref
: string
| r
> query ^
: string
| test_14
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| pk
: string
| p
< row
: string
| pk1
: string
| r
< row
: string
| pk2
: string
| p
< row
: string
| pk2a
: string
| r
< row
: string
| pkv
: string
| v
< row
: string
| ref
: string
| r
> query
|
| 		SELECT table_name, column_name, data_type, is_nullable,
| 		       column_default, identity_generation, generation_expression,
| 		       ordinal_position
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| test_13
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| pk
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk1
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk1
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2a
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2a
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pkv
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| pkv
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| ref
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| ref
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query ^
: string
| test_14
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| pk
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk1
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk1
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pk2a
: string
| id
: string
| integer
: string
| NO
: null
: null
: null
: int64 1
< row
: string
| pk2a
: string
| v
: string
| integer
: string
| NO
: null
: null
: null
: int64 2
< row
: string
| pkv
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| pkv
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| ref
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| ref
: string
| v
: string
| integer
: string
| YES
: null
: null
: null
: int64 2
> query
|
| 		SELECT indexname, indexdef
| 		FROM pg_indexes
| 		WHERE schemaname = $1
| 		ORDER BY indexname
: string
| test_13
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< row
: string
| pk1_pkey
: string
| CREATE UNIQUE INDEX pk1_pkey ON test_13.pk1 USING btree (id, v)
< row
: string
| pk1_v_idx
: string
| CREATE INDEX pk1_v_idx ON test_13.pk1 USING btree (v)
< row
: string
| pk2_pkey
: string
| CREATE UNIQUE INDEX pk2_pkey ON ONLY test_13.pk2 USING btree (id, v)
< row
: string
| pk2_v_idx
: string
| CREATE INDEX pk2_v_idx ON ONLY test_13.pk2 USING btree (v)
< row
: string
| pk2a_pkey
: string
| CREATE UNIQUE INDEX pk2a_pkey ON test_13.pk2a USING btree (id, v)
< row
: string
| pk2a_v_idx
: string
| CREATE INDEX pk2a_v_idx ON test_13.pk2a USING btree (v)
< row
: string
| pk_pkey
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY test_13.pk USING btree (id, v)
< row
: string
| pk_v_idx
: string
| CREATE INDEX pk_v_idx ON ONLY test_13.pk USING btree (v)
> query ^
: string
| test_14
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< row
: string
| pk1_pkey
: string
| CREATE UNIQUE INDEX pk1_pkey ON test_14.pk1 USING btree (id, v)
< row
: string
| pk1_v_idx
: string
| CREATE INDEX pk1_v_idx ON test_14.pk1 USING btree (v)
< row
: string
| pk2_pkey
: string
| CREATE UNIQUE INDEX pk2_pkey ON ONLY test_14.pk2 USING btree (id, v)
< row
: string
| pk2_v_idx
: string
| CREATE INDEX pk2_v_idx ON ONLY test_14.pk2 USING btree (v)
< row
: string
| pk2a_pkey
: string
| CREATE UNIQUE INDEX pk2a_pkey ON test_14.pk2a USING btree (id, v)
< row
: string
| pk2a_v_idx
: string
| CREATE INDEX pk2a_v_idx ON test_14.pk2a USING btree (v)
< row
: string
| pk_pkey
: string
| CREATE UNIQUE INDEX pk_pkey ON ONLY test_14.pk USING btree (id, v)
< row
: string
| pk_v_idx
: string
| CREATE INDEX pk_v_idx ON ONLY test_14.pk USING btree (v)
> query
|
| 		SELECT con.conname, con.contype::text,
| 		       c.relname,
| 		       pg_get_constraintdef(con.oid)
| 		FROM pg_constraint con
| 		JOIN pg_class c ON c.oid = con.conrelid
| 		JOIN pg_namespace n ON n.oid = con.connamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, con.conname
: string
| test_13
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< row
: string
| pk_pkey
: string
| p
: string
| pk
: string
| PRIMARY KEY (id, v)
< row
: string
| pk1_pkey
: string
| p
: string
| pk1
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2_pkey
: string
| p
: string
| pk2
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2a_pkey
: string
| p
: string
| pk2a
: string
| PRIMARY KEY (id, v)
< row
: string
| ref_id_v_fkey
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_13.pk(id, v)
< row
: string
| ref_id_v_fkey1
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_13.pk1(id, v)
< row
: string
| ref_id_v_fkey2
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_13.pk2(id, v)
< row
: string
| ref_id_v_fkey3
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES test_13.pk2a(id, v)
> query ^
: string
| test_14
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< row
: string
| pk_pkey
: string
| p
: string
| pk
: string
| PRIMARY KEY (id, v)
< row
: string
| pk1_pkey
: string
| p
: string
| pk1
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2_pkey
: string
| p
: string
| pk2
: string
| PRIMARY KEY (id, v)
< row
: string
| pk2a_pkey
: string
| p
: string
| pk2a
: string
| PRIMARY KEY (id, v)
< row
: string
| ref_id_v_fkey
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk(id, v)
< row
: string
| ref_id_v_fkey1
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk1(id, v)
< row
: string
| ref_id_v_fkey2
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk2(id, v)
< row
: string
| ref_id_v_fkey3
: string
| f
: string
| ref
: string
| FOREIGN KEY (id, v) REFERENCES pk2a(id, v)
> query
|
| 		SELECT p.proname,
| 		       pg_get_function_result(p.oid),
| 		       pg_get_function_arguments(p.oid),
| 		       p.prosrc,
| 		       l.lanname,
| 		       p.provolatile::text,
| 		       p.proisstrict,
| 		       CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END,
| 		       p.proleakproof,
| 		       p.proparallel::text
| 		FROM pg_proc p
| 		JOIN pg_namespace n ON n.oid = p.pronamespace
| 		JOIN pg_language l ON l.oid = p.prolang
| 		WHERE n.nspname = $1
| 		ORDER BY p.proname, pg_get_function_arguments(p.oid)
: string
| test_13
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query ^
: string
| test_14
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query
|
| 		SELECT tg.tgname, c.relname,
| 		       pg_get_triggerdef(tg.oid)
| 		FROM pg_trigger tg
| 		JOIN pg_class c ON c.oid = tg.tgrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND NOT tg.tgisinternal
| 		ORDER BY c.relname, tg.tgname
: string
| test_13
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query ^
: string
| test_14
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query
|
| 		SELECT s.sequencename, s.data_type,
| 		       s.start_value, s.increment_by,
| 		       s.min_value, s.max_value, s.cycle
| 		FROM pg_sequences s
| 		WHERE s.schemaname = $1
| 		ORDER BY s.sequencename
: string
| test_13
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query ^
: string
| test_14
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query
|
| 		SELECT t.typname,
| 		       string_agg(e.enumlabel, ',' ORDER BY e.enumsortorder)
| 		FROM pg_type t
| 		JOIN pg_namespace n ON n.oid = t.typnamespace
| 		JOIN pg_enum e ON e.enumtypid = t.oid
| 		WHERE n.nspname = $1
| 		GROUP BY t.typname
| 		ORDER BY t.typname
: string
| test_13
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query ^
: string
| test_14
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query
|
| 		SELECT viewname, definition, NULL::text
| 		FROM pg_views
| 		WHERE schemaname = $1
| 		ORDER BY viewname
: string
| test_13
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
< row
: string
| pkv
: string
|  SELECT id,
|     v
|    FROM test_13.pk;
: null
> query ^
: string
| test_14
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
< row
: string
| pkv
: string
|  SELECT id,
|     v
|    FROM pk;
: null
> query
|
| 		SELECT
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN
| 					CASE rel.relkind
| 						WHEN 'r' THEN 'TABLE'
| 						WHEN 'v' THEN 'VIEW'
| 						WHEN 'm' THEN 'MATERIALIZED VIEW'
| 						WHEN 'S' THEN 'SEQUENCE'
| 						WHEN 'i' THEN 'INDEX'
| 						ELSE 'RELATION'
| 					END
| 				WHEN 'pg_type'::regclass THEN 'TYPE'
| 				WHEN 'pg_proc'::regclass THEN 'FUNCTION'
| 				WHEN 'pg_namespace'::regclass THEN 'SCHEMA'
| 				ELSE c.classoid::regclass::text
| 			END AS object_type,
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN rel.relname
| 				WHEN 'pg_type'::regclass THEN typ.typname
| 				WHEN 'pg_proc'::regclass THEN pro.proname
| 				WHEN 'pg_namespace'::regclass THEN nsp.nspname
| 				ELSE c.objoid::text
| 			END AS object_name,
| 			d.description
| 		FROM pg_description d
| 		JOIN (
| 			SELECT objoid, classoid,
| 			       CASE WHEN classoid = 'pg_class'::regclass THEN (SELECT relnamespace FROM pg_class WHERE oid = objoid)
| 			            WHEN classoid = 'pg_type'::regclass THEN (SELECT typnamespace FROM pg_type WHERE oid = objoid)
| 			            WHEN classoid = 'pg_proc'::regclass THEN (SELECT pronamespace FROM pg_proc WHERE oid = objoid)
| 			            WHEN classoid = 'pg_namespace'::regclass THEN objoid
| 			            ELSE 0
| 			       END AS nsoid
| 			FROM pg_description
| 			WHERE objsubid = 0
| 		) c ON c.objoid = d.objoid AND c.classoid = d.classoid
| 		LEFT JOIN pg_class rel ON d.classoid = 'pg_class'::regclass AND d.objoid = rel.oid
| 		LEFT JOIN pg_type typ ON d.classoid = 'pg_type'::regclass AND d.objoid = typ.oid
| 		LEFT JOIN pg_proc pro ON d.classoid = 'pg_proc'::regclass AND d.objoid = pro.oid
| 		LEFT JOIN pg_namespace nsp ON d.classoid = 'pg_namespace'::regclass AND d.objoid = nsp.oid
| 		JOIN pg_namespace fns ON fns.oid = c.nsoid
| 		WHERE fns.nspname = $1
| 		  AND d.objsubid = 0
| 		ORDER BY object_type, object_name
: string
| test_13
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_14
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT 'COLUMN' AS object_type,
| 		       c.relname || '.' || a.attname AS object_name,
| 		       d.description
| 		FROM pg_description d
| 		JOIN pg_class c ON d.objoid = c.oid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = d.objsubid
| 		WHERE n.nspname = $1
| 		  AND d.classoid = 'pg_class'::regclass
| 		  AND d.objsubid > 0
| 		ORDER BY c.relname, a.attnum
: string
| test_13
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_14
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT pol.polname, c.relname,
| 		       pol.polcmd::text,
| 		       CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
| 		       array_to_string(
| 		           ARRAY(SELECT rolname FROM pg_roles WHERE oid = ANY(pol.polroles)), ','
| 		       ),
| 		       pg_get_expr(pol.polqual, pol.polrelid),
| 		       pg_get_expr(pol.polwithcheck, pol.polrelid)
| 		FROM pg_policy pol
| 		JOIN pg_class c ON c.oid = pol.polrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, pol.polname
: string
| test_13
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query ^
: string
| test_14
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query
|
| SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
| FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
| UNION ALL
| SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
| FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
| UNION ALL
| SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
| FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
| UNION ALL
| SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
| ORDER BY 1
: string
| test_13
< result
< column "?column?" "TEXT"
< row
: string
| pk RANGE (id) 
< row
: string
| pk1  FOR VALUES FROM (0) TO (10)
< row
: string
| pk1_pkey valid=true parent=pk_pkey
< row
: string
| pk1_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2 RANGE (id) FOR VALUES FROM (10) TO (20)
< row
: string
| pk2_pkey valid=true parent=pk_pkey
< row
: string
| pk2_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2a  FOR VALUES FROM (10) TO (20)
< row
: string
| pk2a_pkey valid=true parent=pk2_pkey
< row
: string
| pk2a_v_idx valid=true parent=pk2_v_idx
< row
: string
| pk_pkey valid=true parent=
< row
: string
| pk_v_idx valid=true parent=
< row
: string
| ref  
> query ^
: string
| test_14
< result
< column "?column?" "TEXT"
< row
: string
| pk RANGE (id) 
< row
: string
| pk1  FOR VALUES FROM (0) TO (10)
< row
: string
| pk1_pkey valid=true parent=pk_pkey
< row
: string
| pk1_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2 RANGE (id) FOR VALUES FROM (10) TO (20)
< row
: string
| pk2_pkey valid=true parent=pk_pkey
< row
: string
| pk2_v_idx valid=true parent=pk_v_idx
< row
: string
| pk2a  FOR VALUES FROM (10) TO (20)
< row
: string
| pk2a_pkey valid=true parent=pk2_pkey
< row
: string
| pk2a_v_idx valid=true parent=pk2_v_idx
< row
: string
| pk_pkey valid=true parent=
< row
: string
| pk_v_idx valid=true parent=
< row
: string
| ref  
> query
| SELECT count(*) FROM "test_13".pk
< result
< column "count" "INT8"
< row
: int64 2
> exec
| DROP SCHEMA IF EXISTS "test_14" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_13" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_15" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_15"
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_16" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_16"
< ok 0 -
> exec
| SET search_path TO "test_15", public;
| CREATE TABLE t (id int);
|
< ok 0 -
> exec
| SET search_path TO "test_15", public;
| CREATE MATERIALIZED VIEW "mv" AS  SELECT a
|    FROM ( VALUES (1), (2)) x(a);
| CREATE VIEW "v1" AS  SELECT id,
|     name
|    FROM ( VALUES (1,'a'::text), (2,'b'::text)) x(id, name);
| CREATE VIEW "v2" AS  WITH c(n) AS (
|          VALUES (1), (2.5)
|         )
|  SELECT n
|    FROM c;
| CREATE VIEW "v3" AS  SELECT id
|    FROM t
|   WHERE (id IN ( SELECT s.i
|            FROM ( VALUES (1), (2)) s(i)));
| CREATE VIEW "v4" AS  VALUES (1,'x'::character varying(3)), (2,NULL::character varying)
|   ORDER BY column1
|  LIMIT 1;
| CREATE VIEW "v5" AS  SELECT t.id,
|     x.l
|    FROM (t
|      JOIN ( VALUES (1,'one'::text)) x(i, l) ON ((x.i = t.id)));
| CREATE VIEW "v6" AS  SELECT n
|    FROM ( VALUES (2), (1)
|           ORDER BY "*VALUES*".column1
|          LIMIT 1) x(n)
< ok 0 -
> exec
| SET search_path TO "test_16", public;
| CREATE TABLE t (id int);
| CREATE VIEW v1 AS SELECT * FROM (VALUES (1, 'a'), (2, 'b')) AS x(id, name);
| CREATE VIEW v2 AS WITH c(n) AS (VALUES (1), (2.5)) SELECT n FROM c;
| CREATE VIEW v6 AS SELECT * FROM (VALUES (2), (1) ORDER BY 1 LIMIT 1) AS x(n);
| CREATE VIEW v3 AS SELECT t.id FROM t WHERE t.id IN (SELECT * FROM (VALUES (1), (2)) s(i));
| CREATE VIEW v4 AS VALUES (1, 'x'::varchar(3)), (2, NULL) ORDER BY 1 LIMIT 1;
| CREATE VIEW v5 AS SELECT t.id, x.l FROM t JOIN (VALUES (1, 'one')) x(i, l) ON x.i = t.id;
| CREATE MATERIALIZED VIEW mv AS SELECT * FROM (VALUES (1), (2)) AS x(a);
< ok 2 -
> query
|
| 		SELECT c.relname, c.relkind::text
| 		FROM pg_class c
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND c.relkind IN ('r', 'v', 'm', 'f', 'p')
| 		ORDER BY c.relname
: string
| test_15
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| mv
: string
| m
< row
: string
| t
: string
| r
< row
: string
| v1
: string
| v
< row
: string
| v2
: string
| v
< row
: string
| v3
: string
| v
< row
: string
| v4
: string
| v
< row
: string
| v5
: string
| v
< row
: string
| v6
: string
| v
> query ^
: string
| test_16
< result
< column "relname" "NAME"
< column "relkind" "TEXT"
< row
: string
| mv
: string
| m
< row
: string
| t
: string
| r
< row
: string
| v1
: string
| v
< row
: string
| v2
: string
| v
< row
: string
| v3
: string
| v
< row
: string
| v4
: string
| v
< row
: string
| v5
: string
| v
< row
: string
| v6
: string
| v
> query
|
| 		SELECT table_name, column_name, data_type, is_nullable,
| 		       column_default, identity_generation, generation_expression,
| 		       ordinal_position
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| test_15
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| t
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v1
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v1
: string
| name
: string
| text
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| v2
: string
| n
: string
| numeric
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v3
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v4
: string
| column1
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v4
: string
| column2
: string
| character varying
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| v5
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v5
: string
| l
: string
| text
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| v6
: string
| n
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
> query ^
: string
| test_16
< result
< column "table_name" "NAME"
< column "column_name" "NAME"
< column "data_type" "VARCHAR"
< column "is_nullable" "VARCHAR"
< column "column_default" "VARCHAR"
< column "identity_generation" "VARCHAR"
< column "generation_expression" "VARCHAR"
< column "ordinal_position" "INT4"
< row
: string
| t
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v1
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v1
: string
| name
: string
| text
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| v2
: string
| n
: string
| numeric
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v3
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v4
: string
| column1
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v4
: string
| column2
: string
| character varying
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| v5
: string
| id
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
< row
: string
| v5
: string
| l
: string
| text
: string
| YES
: null
: null
: null
: int64 2
< row
: string
| v6
: string
| n
: string
| integer
: string
| YES
: null
: null
: null
: int64 1
> query
|
| 		SELECT indexname, indexdef
| 		FROM pg_indexes
| 		WHERE schemaname = $1
| 		ORDER BY indexname
: string
| test_15
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
> query ^
: string
| test_16
< result
< column "indexname" "NAME"
< column "indexdef" "TEXT"
> query
|
| 		SELECT con.conname, con.contype::text,
| 		       c.relname,
| 		       pg_get_constraintdef(con.oid)
| 		FROM pg_constraint con
| 		JOIN pg_class c ON c.oid = con.conrelid
| 		JOIN pg_namespace n ON n.oid = con.connamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, con.conname
: string
| test_15
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
> query ^
: string
| test_16
< result
< column "conname" "NAME"
< column "contype" "TEXT"
< column "relname" "NAME"
< column "pg_get_constraintdef" "TEXT"
> query
|
| 		SELECT p.proname,
| 		       pg_get_function_result(p.oid),
| 		       pg_get_function_arguments(p.oid),
| 		       p.prosrc,
| 		       l.lanname,
| 		       p.provolatile::text,
| 		       p.proisstrict,
| 		       CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END,
| 		       p.proleakproof,
| 		       p.proparallel::text
| 		FROM pg_proc p
| 		JOIN pg_namespace n ON n.oid = p.pronamespace
| 		JOIN pg_language l ON l.oid = p.prolang
| 		WHERE n.nspname = $1
| 		ORDER BY p.proname, pg_get_function_arguments(p.oid)
: string
| test_15
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query ^
: string
| test_16
< result
< column "proname" "NAME"
< column "pg_get_function_result" "TEXT"
< column "pg_get_function_arguments" "TEXT"
< column "prosrc" "TEXT"
< column "lanname" "NAME"
< column "provolatile" "TEXT"
< column "proisstrict" "BOOL"
< column "case" "TEXT"
< column "proleakproof" "BOOL"
< column "proparallel" "TEXT"
> query
|
| 		SELECT tg.tgname, c.relname,
| 		       pg_get_triggerdef(tg.oid)
| 		FROM pg_trigger tg
| 		JOIN pg_class c ON c.oid = tg.tgrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		  AND NOT tg.tgisinternal
| 		ORDER BY c.relname, tg.tgname
: string
| test_15
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query ^
: string
| test_16
< result
< column "tgname" "NAME"
< column "relname" "NAME"
< column "pg_get_triggerdef" "TEXT"
> query
|
| 		SELECT s.sequencename, s.data_type,
| 		       s.start_value, s.increment_by,
| 		       s.min_value, s.max_value, s.cycle
| 		FROM pg_sequences s
| 		WHERE s.schemaname = $1
| 		ORDER BY s.sequencename
: string
| test_15
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query ^
: string
| test_16
< result
< column "sequencename" "NAME"
< column "data_type" "-"
< column "start_value" "INT8"
< column "increment_by" "INT8"
< column "min_value" "INT8"
< column "max_value" "INT8"
< column "cycle" "BOOL"
> query
|
| 		SELECT t.typname,
| 		       string_agg(e.enumlabel, ',' ORDER BY e.enumsortorder)
| 		FROM pg_type t
| 		JOIN pg_namespace n ON n.oid = t.typnamespace
| 		JOIN pg_enum e ON e.enumtypid = t.oid
| 		WHERE n.nspname = $1
| 		GROUP BY t.typname
| 		ORDER BY t.typname
: string
| test_15
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query ^
: string
| test_16
< result
< column "typname" "NAME"
< column "string_agg" "TEXT"
> query
|
| 		SELECT viewname, definition, NULL::text
| 		FROM pg_views
| 		WHERE schemaname = $1
| 		ORDER BY viewname
: string
| test_15
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
< row
: string
| v1
: string
|  SELECT id,
|     name
|    FROM ( VALUES (1,'a'::text), (2,'b'::text)) x(id, name);
: null
< row
: string
| v2
: string
|  WITH c(n) AS (
|          VALUES (1), (2.5)
|         )
|  SELECT n
|    FROM c;
: null
< row
: string
| v3
: string
|  SELECT id
|    FROM test_15.t
|   WHERE (id IN ( SELECT s.i
|            FROM ( VALUES (1), (2)) s(i)));
: null
< row
: string
| v4
: string
|  VALUES (1,'x'::character varying(3)), (2,NULL::character varying)
|   ORDER BY column1
|  LIMIT 1;
: null
< row
: string
| v5
: string
|  SELECT t.id,
|     x.l
|    FROM (test_15.t
|      JOIN ( VALUES (1,'one'::text)) x(i, l) ON ((x.i = t.id)));
: null
< row
: string
| v6
: string
|  SELECT n
|    FROM ( VALUES (2), (1)
|           ORDER BY "*VALUES*".column1
|          LIMIT 1) x(n);
: null
> query ^
: string
| test_16
< result
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "text" "TEXT"
< row
: string
| v1
: string
|  SELECT id,
|     name
|    FROM ( VALUES (1,'a'::text), (2,'b'::text)) x(id, name);
: null
< row
: string
| v2
: string
|  WITH c(n) AS (
|          VALUES (1), (2.5)
|         )
|  SELECT n
|    FROM c;
: null
< row
: string
| v3
: string
|  SELECT id
|    FROM t
|   WHERE (id IN ( SELECT s.i
|            FROM ( VALUES (1), (2)) s(i)));
: null
< row
: string
| v4
: string
|  VALUES (1,'x'::character varying(3)), (2,NULL::character varying)
|   ORDER BY column1
|  LIMIT 1;
: null
< row
: string
| v5
: string
|  SELECT t.id,
|     x.l
|    FROM (t
|      JOIN ( VALUES (1,'one'::text)) x(i, l) ON ((x.i = t.id)));
: null
< row
: string
| v6
: string
|  SELECT n
|    FROM ( VALUES (2), (1)
|           ORDER BY "*VALUES*".column1
|          LIMIT 1) x(n);
: null
> query
|
| 		SELECT
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN
| 					CASE rel.relkind
| 						WHEN 'r' THEN 'TABLE'
| 						WHEN 'v' THEN 'VIEW'
| 						WHEN 'm' THEN 'MATERIALIZED VIEW'
| 						WHEN 'S' THEN 'SEQUENCE'
| 						WHEN 'i' THEN 'INDEX'
| 						ELSE 'RELATION'
| 					END
| 				WHEN 'pg_type'::regclass THEN 'TYPE'
| 				WHEN 'pg_proc'::regclass THEN 'FUNCTION'
| 				WHEN 'pg_namespace'::regclass THEN 'SCHEMA'
| 				ELSE c.classoid::regclass::text
| 			END AS object_type,
| 			CASE c.classoid
| 				WHEN 'pg_class'::regclass THEN rel.relname
| 				WHEN 'pg_type'::regclass THEN typ.typname
| 				WHEN 'pg_proc'::regclass THEN pro.proname
| 				WHEN 'pg_namespace'::regclass THEN nsp.nspname
| 				ELSE c.objoid::text
| 			END AS object_name,
| 			d.description
| 		FROM pg_description d
| 		JOIN (
| 			SELECT objoid, classoid,
| 			       CASE WHEN classoid = 'pg_class'::regclass THEN (SELECT relnamespace FROM pg_class WHERE oid = objoid)
| 			            WHEN classoid = 'pg_type'::regclass THEN (SELECT typnamespace FROM pg_type WHERE oid = objoid)
| 			            WHEN classoid = 'pg_proc'::regclass THEN (SELECT pronamespace FROM pg_proc WHERE oid = objoid)
| 			            WHEN classoid = 'pg_namespace'::regclass THEN objoid
| 			            ELSE 0
| 			       END AS nsoid
| 			FROM pg_description
| 			WHERE objsubid = 0
| 		) c ON c.objoid = d.objoid AND c.classoid = d.classoid
| 		LEFT JOIN pg_class rel ON d.classoid = 'pg_class'::regclass AND d.objoid = rel.oid
| 		LEFT JOIN pg_type typ ON d.classoid = 'pg_type'::regclass AND d.objoid = typ.oid
| 		LEFT JOIN pg_proc pro ON d.classoid = 'pg_proc'::regclass AND d.objoid = pro.oid
| 		LEFT JOIN pg_namespace nsp ON d.classoid = 'pg_namespace'::regclass AND d.objoid = nsp.oid
| 		JOIN pg_namespace fns ON fns.oid = c.nsoid
| 		WHERE fns.nspname = $1
| 		  AND d.objsubid = 0
| 		ORDER BY object_type, object_name
: string
| test_15
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_16
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT 'COLUMN' AS object_type,
| 		       c.relname || '.' || a.attname AS object_name,
| 		       d.description
| 		FROM pg_description d
| 		JOIN pg_class c ON d.objoid = c.oid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = d.objsubid
| 		WHERE n.nspname = $1
| 		  AND d.classoid = 'pg_class'::regclass
| 		  AND d.objsubid > 0
| 		ORDER BY c.relname, a.attnum
: string
| test_15
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query ^
: string
| test_16
< result
< column "object_type" "TEXT"
< column "object_name" "TEXT"
< column "description" "TEXT"
> query
|
| 		SELECT pol.polname, c.relname,
| 		       pol.polcmd::text,
| 		       CASE WHEN pol.polpermissive THEN 'PERMISSIVE' ELSE 'RESTRICTIVE' END,
| 		       array_to_string(
| 		           ARRAY(SELECT rolname FROM pg_roles WHERE oid = ANY(pol.polroles)), ','
| 		       ),
| 		       pg_get_expr(pol.polqual, pol.polrelid),
| 		       pg_get_expr(pol.polwithcheck, pol.polrelid)
| 		FROM pg_policy pol
| 		JOIN pg_class c ON c.oid = pol.polrelid
| 		JOIN pg_namespace n ON n.oid = c.relnamespace
| 		WHERE n.nspname = $1
| 		ORDER BY c.relname, pol.polname
: string
| test_15
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query ^
: string
| test_16
< result
< column "polname" "NAME"
< column "relname" "NAME"
< column "polcmd" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "pg_get_expr" "TEXT"
< column "pg_get_expr" "TEXT"
> query
|
| SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
| FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
| UNION ALL
| SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
| FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
| UNION ALL
| SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
| FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
| UNION ALL
| SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
| ORDER BY 1
: string
| test_15
< result
< column "?column?" "TEXT"
< row
: string
| t  
> query ^
: string
| test_16
< result
< column "?column?" "TEXT"
< row
: string
| t  
> exec
| DROP SCHEMA IF EXISTS "test_16" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_15" CASCADE
< ok 0 -
