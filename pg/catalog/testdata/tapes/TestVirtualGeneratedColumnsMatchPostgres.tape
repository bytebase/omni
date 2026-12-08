-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestVirtualGeneratedColumnsMatchPostgres pg18#1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) STORED
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1), c int GENERATED ALWAYS AS (a * 2) STORED)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| t
: string
| c
: string
| s
: string
| (a * 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL,
|     "c" integer GENERATED ALWAYS AS ((a * 2)) STORED
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| t
: string
| c
: string
| s
: string
| (a * 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL NOT NULL)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer NOT NULL GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL,
|     CONSTRAINT "t_b_check" CHECK ((b > 0))
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (f(a)) STORED)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| f(a)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION "public"."f"(integer)
| RETURNS integer
| LANGUAGE sql
| IMMUTABLE
| AS $$select $1$$;
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS (f(a)) STORED
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| f(a)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b int GENERATED ALWAYS AS (a * 2)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a * 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a * 2)) VIRTUAL
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a * 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (a + 2)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 2)) VIRTUAL
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b TYPE bigint
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" bigint GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE t2 (LIKE t INCLUDING GENERATED)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| t2
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| CREATE TABLE "public"."t2" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| t2
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE t2 (LIKE t)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| CREATE TABLE "public"."t2" (
|     "a" integer,
|     "b" integer
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (1) TO (10)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p1
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."p" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| ) PARTITION BY RANGE ("a");
| CREATE TABLE "public"."p1" PARTITION OF "public"."p" FOR VALUES FROM ('1') TO ('10')
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p1
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c () INHERITS (p)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| c
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."p" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| );
| CREATE TABLE "public"."c" (
|
| ) INHERITS ("public"."p")
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| c
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int GENERATED ALWAYS AS (a + 1)) SERVER s
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| ft
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w;
| CREATE SERVER s FOREIGN DATA WRAPPER w;
| CREATE FOREIGN TABLE "public"."ft" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
| ) SERVER s;
| ALTER FOREIGN DATA WRAPPER w OWNER TO postgres;
| ALTER SERVER s OWNER TO postgres
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| ft
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b dm GENERATED ALWAYS AS (a::dm))
< error
| 0A000 virtual generated column "b" cannot have a domain type
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b dm[] GENERATED ALWAYS AS (ARRAY[a]::dm[]))
< error
| 0A000 virtual generated column "b" cannot have a domain type
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TYPE en AS ENUM ('x'); CREATE TABLE t (a int, b en GENERATED ALWAYS AS ('x'::en))
< error
| 0A000 virtual generated column "b" cannot have a user-defined type
| detail: Virtual generated columns that make use of user-defined types are not yet supported.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TYPE ty AS (x int); CREATE TABLE t (a ty, b int GENERATED ALWAYS AS ((a).x))
< error
| 0A000 generation expression uses user-defined type
| position: 78
| detail: Virtual generated columns that make use of user-defined types are not yet supported.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (f(a)))
< error
| 0A000 generation expression uses user-defined function
| position: 125
| detail: Virtual generated columns that make use of user-defined functions are not yet supported.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f2(int, int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE OPERATOR ## (leftarg = int, rightarg = int, function = f2); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a ## 1))
< error
| 0A000 generation expression uses user-defined function
| position: 198
| detail: Virtual generated columns that make use of user-defined functions are not yet supported.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN dm AS int; CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b dm GENERATED ALWAYS AS (a::dm) VIRTUAL
< error
| 0A000 virtual generated column "b" cannot have a domain type
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b int GENERATED ALWAYS AS (f(a))
< error
| 0A000 generation expression uses user-defined function
| detail: Virtual generated columns that make use of user-defined functions are not yet supported.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b TYPE dm
< error
| 0A000 virtual generated column "b" cannot have a domain type
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (b)
< error
| 0A000 indexes on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t ((b * 2))
< error
| 0A000 indexes on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (a) WHERE b > 0
< error
| 0A000 indexes on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (a) INCLUDE (b)
< error
| 0A000 indexes on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE UNIQUE INDEX ON t (b)
< error
| 0A000 indexes on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) PRIMARY KEY)
< error
| 0A000 primary keys on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) UNIQUE)
< error
| 0A000 unique constraints on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD PRIMARY KEY (b)
< error
| 0A000 primary keys on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD UNIQUE (a) INCLUDE (b)
< error
| 0A000 unique constraints on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD EXCLUDE USING btree (b WITH =)
< error
| 0A000 unique constraints on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id)
< error
| 0A000 foreign key constraints on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) REFERENCES p)
< error
| 0A000 foreign key constraints on virtual generated columns are not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id) ON DELETE SET NULL
< error
| 42601 invalid ON DELETE action for foreign key constraint containing generated column
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id) ON DELETE SET NULL
< error
| 42601 invalid ON DELETE action for foreign key constraint containing generated column
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id) ON UPDATE CASCADE
< error
| 42601 invalid ON UPDATE action for foreign key constraint containing generated column
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."p" (
|     "id" integer NOT NULL,
|     CONSTRAINT "p_pkey" PRIMARY KEY ("id")
| );
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" integer GENERATED ALWAYS AS ((a + 1)) STORED
| );
| ALTER TABLE public.t ADD CONSTRAINT t_b_fkey FOREIGN KEY (b) REFERENCES public.p (id)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b DROP EXPRESSION
< error
| 0A000 ALTER TABLE / DROP EXPRESSION is not supported for virtual generated columns
| detail: Column "b" of relation "t" is a virtual generated column.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b DROP EXPRESSION IF EXISTS
< error
| 0A000 ALTER TABLE / DROP EXPRESSION is not supported for virtual generated columns
| detail: Column "b" of relation "t" is a virtual generated column.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (a + 2)
< error
| 0A000 ALTER TABLE / SET EXPRESSION is not supported for virtual generated columns in tables with check constraints
| detail: Column "b" of relation "t" is a virtual generated column.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (f(a))
< error
| 0A000 generation expression uses user-defined function
| detail: Virtual generated columns that make use of user-defined functions are not yet supported.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET STATISTICS 100
< error
| 0A000 cannot alter statistics on virtual generated column "b"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET DEFAULT 1
< error
| 42601 column "b" of relation "t" is a generated column
| hint: Use ALTER TABLE ... ALTER COLUMN ... SET EXPRESSION instead.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN d AS int GENERATED ALWAYS AS (1) VIRTUAL
< error
| 0A000 specifying GENERATED not supported for domains
| position: 24
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN d AS int GENERATED ALWAYS AS (1)
< error
| 0A000 specifying GENERATED not supported for domains
| position: 24
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED BY DEFAULT AS (a + 1))
< error
| 42601 for a generated column, GENERATED ALWAYS must be specified
| position: 40
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL STORED)
< error
| 42601 syntax error at or near "STORED"
| position: 66
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE virtual (virtual int)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."virtual" (
|     "virtual" integer
| )
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (b)
< error
| 42P17 cannot use generated column in partition key
| position: 79
| detail: Column "b" is a generated column.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1), c int GENERATED ALWAYS AS (b + 1))
< error
| 42P17 cannot use generated column "b" in column generation expression
| position: 86
| detail: A generated column cannot reference another generated column.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TYPE ty AS (x int, y int); CREATE TABLE t OF ty (y WITH OPTIONS GENERATED ALWAYS AS (x + 1))
< error
| 0A000 generated columns are not supported on typed tables
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE STATISTICS s ON a, b FROM t
< error
| 0A000 statistics creation on virtual generated columns is not supported
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int)
< ok 0 -
> exec
| ALTER TABLE public.t ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 2))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> exec
| ALTER TABLE public.t ALTER COLUMN b SET EXPRESSION AS ((a + 2))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 2) STORED)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> exec
| ALTER TABLE public.t ALTER COLUMN b SET EXPRESSION AS ((a + 2))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)
< ok 0 -
> exec
| ALTER TABLE public.t ALTER COLUMN b DROP EXPRESSION
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b serial)
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_b_check CHECK ((b > 0))
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED CHECK (b > 0))
< ok 0 -
> exec
| ALTER TABLE public.t DROP CONSTRAINT t_b_check;
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE public.t ADD CONSTRAINT t_b_check CHECK ((b > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_b_check CHECK ((b > 0))
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE VIEW v AS SELECT b FROM t
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| view v  SELECT b
|    FROM t;
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE VIEW v AS SELECT b FROM t
< ok 0 -
> exec
| DROP VIEW IF EXISTS "public"."v";
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) STORED;
| CREATE VIEW "public"."v" AS  SELECT b
|    FROM t
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| s
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| view v  SELECT b
|    FROM t;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 2))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_a_check CHECK ((a > 0))
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> exec
| ALTER TABLE public.t DROP CONSTRAINT t_a_check;
| ALTER TABLE public.t ALTER COLUMN b SET EXPRESSION AS ((a + 2));
| ALTER TABLE public.t ADD CONSTRAINT t_a_check CHECK ((a > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_a_check CHECK ((a > 0))
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b bigint GENERATED ALWAYS AS (a + 1) CHECK (b > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_b_check CHECK ((b > 0))
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))
< ok 0 -
> exec
| ALTER TABLE public.t DROP CONSTRAINT t_b_check;
| ALTER TABLE public.t ALTER COLUMN b TYPE bigint;
| ALTER TABLE public.t ADD CONSTRAINT t_b_check CHECK ((b > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_b_check CHECK ((b > 0))
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b bigint GENERATED ALWAYS AS (a + 2) CHECK (b > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_b_check CHECK ((b > 0))
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))
< ok 0 -
> exec
| ALTER TABLE public.t DROP CONSTRAINT t_b_check;
| ALTER TABLE public.t ALTER COLUMN b TYPE bigint;
| ALTER TABLE public.t ALTER COLUMN b SET EXPRESSION AS ((a + 2));
| ALTER TABLE public.t ADD CONSTRAINT t_b_check CHECK ((b > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_b_check CHECK ((b > 0))
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int); CREATE INDEX t_b ON t (b)
< ok 0 -
> exec
| DROP INDEX public.t_b;
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); COMMENT ON COLUMN t.b IS 'kept'
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| comment t.b kept
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); COMMENT ON COLUMN t.b IS 'kept'
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| COMMENT ON COLUMN "public"."t"."b" IS 'kept'
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| comment t.b kept
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); GRANT SELECT (a, b) ON t TO PUBLIC
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| privilege t.a =r/postgres
< row
: string
| privilege t.b =r/postgres
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); GRANT SELECT (a, b) ON t TO PUBLIC
< ok 0 -
> exec
| ALTER TABLE "public"."t" DROP COLUMN b;
| ALTER TABLE "public"."t" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| GRANT SELECT ("b") ON TABLE "public"."t" TO PUBLIC
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| privilege t.a =r/postgres
< row
: string
| privilege t.b =r/postgres
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c () INHERITS (p)
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| c
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| c
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| c
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT c_b CHECK (b < 100); COMMENT ON COLUMN c.b IS 'kept'; GRANT SELECT (b) ON c TO PUBLIC; CREATE VIEW v AS SELECT b FROM c
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| c
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| comment c.b kept
< row
: string
| constraint c.c_b CHECK ((b < 100))
< row
: string
| constraint c.p_b_check CHECK ((b > 0))
< row
: string
| constraint p.p_b_check CHECK ((b > 0))
< row
: string
| privilege c.b =r/postgres
< row
: string
| view v  SELECT b
|    FROM c;
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| c
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED CHECK (b > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT c_b CHECK (b < 100); COMMENT ON COLUMN c.b IS 'kept'; GRANT SELECT (b) ON c TO PUBLIC; CREATE VIEW v AS SELECT b FROM c
< ok 0 -
> exec
| DROP VIEW IF EXISTS "public"."v";
| ALTER TABLE public.p DROP CONSTRAINT p_b_check;
| ALTER TABLE public.c DROP CONSTRAINT c_b;
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| ALTER TABLE public.p ADD CONSTRAINT p_b_check CHECK ((b > 0));
| COMMENT ON COLUMN "public"."c"."b" IS 'kept';
| GRANT SELECT ("b") ON TABLE "public"."c" TO PUBLIC;
| ALTER TABLE public.c ADD CONSTRAINT c_b CHECK ((b < 100));
| CREATE VIEW "public"."v" AS  SELECT b
|    FROM c
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| c
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| comment c.b kept
< row
: string
| constraint c.c_b CHECK ((b < 100))
< row
: string
| constraint c.p_b_check CHECK ((b > 0))
< row
: string
| constraint p.p_b_check CHECK ((b > 0))
< row
: string
| privilege c.b =r/postgres
< row
: string
| view v  SELECT b
|    FROM c;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); COMMENT ON COLUMN p1.b IS 'kept'
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p1
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| comment p1.b kept
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p1
: string
| b
: string
| v
: string
| (a + 1)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); COMMENT ON COLUMN p1.b IS 'kept'
< ok 0 -
> exec
| ALTER TABLE "public"."p" DROP COLUMN b;
| ALTER TABLE "public"."p" ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL;
| COMMENT ON COLUMN "public"."p1"."b" IS 'kept'
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| p
: string
| b
: string
| v
: string
| (a + 1)
< row
: string
| p1
: string
| b
: string
| v
: string
| (a + 1)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| comment p1.b kept
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, c bigint CHECK (c > 0), b int GENERATED ALWAYS AS (a + 2))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_c_check CHECK ((c > 0))
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, c int CHECK (c > 0), b int GENERATED ALWAYS AS (a + 1))
< ok 0 -
> exec
| ALTER TABLE public.t DROP CONSTRAINT t_c_check;
| ALTER TABLE public.t ALTER COLUMN b SET EXPRESSION AS ((a + 2));
| ALTER TABLE public.t ALTER COLUMN c TYPE bigint;
| ALTER TABLE public.t ADD CONSTRAINT t_c_check CHECK ((c > 0))
< ok 0 -
> query
| SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
| 		FROM pg_catalog.pg_attribute a
| 		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
| 		ORDER BY 1, 2
< result
< column "relname" "NAME"
< column "attname" "NAME"
< column "attgenerated" "CHAR"
< column "pg_get_expr" "TEXT"
< row
: string
| t
: string
| b
: string
| v
: string
| (a + 2)
> query
| SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
| 		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
| 		UNION ALL
| 		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
| 		UNION ALL
| 		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
| 		UNION ALL
| 		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
| 		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< row
: string
| constraint t.t_c_check CHECK ((c > 0))
