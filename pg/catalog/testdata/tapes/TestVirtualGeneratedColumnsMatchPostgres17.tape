-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestVirtualGeneratedColumnsMatchPostgres17 default#1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 58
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
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1), c int GENERATED ALWAYS AS (a * 2) STORED)
< error
| 42601 syntax error at or near ","
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL NOT NULL)
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 58
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))
< error
| 42601 syntax error at or near "CHECK"
| position: 58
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
| CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b int GENERATED ALWAYS AS (a * 2)
< error
| 42601 syntax error at end of input
| position: 83
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (a + 2)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b TYPE bigint
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE t2 (LIKE t INCLUDING GENERATED)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE t2 (LIKE t)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (1) TO (10)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c () INHERITS (p)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int GENERATED ALWAYS AS (a + 1)) SERVER s
< error
| 42601 syntax error at or near ")"
| position: 137
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b dm GENERATED ALWAYS AS (a::dm))
< error
| 42601 syntax error at or near ")"
| position: 81
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b dm[] GENERATED ALWAYS AS (ARRAY[a]::dm[]))
< error
| 42601 syntax error at or near ")"
| position: 92
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TYPE en AS ENUM ('x'); CREATE TABLE t (a int, b en GENERATED ALWAYS AS ('x'::en))
< error
| 42601 syntax error at or near ")"
| position: 88
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TYPE ty AS (x int); CREATE TABLE t (a ty, b int GENERATED ALWAYS AS ((a).x))
< error
| 42601 syntax error at or near ")"
| position: 83
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (f(a)))
< error
| 42601 syntax error at or near ")"
| position: 130
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f2(int, int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE OPERATOR ## (leftarg = int, rightarg = int, function = f2); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a ## 1))
< error
| 42601 syntax error at or near ")"
| position: 205
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN dm AS int; CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b dm GENERATED ALWAYS AS (a::dm) VIRTUAL
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 108
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b int GENERATED ALWAYS AS (f(a))
< error
| 42601 syntax error at end of input
| position: 156
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b TYPE dm
< error
| 42601 syntax error at or near ")"
| position: 82
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (b)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t ((b * 2))
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (a) WHERE b > 0
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (a) INCLUDE (b)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE UNIQUE INDEX ON t (b)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) PRIMARY KEY)
< error
| 42601 syntax error at or near "PRIMARY"
| position: 58
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) UNIQUE)
< error
| 42601 syntax error at or near "UNIQUE"
| position: 58
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD PRIMARY KEY (b)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD UNIQUE (a) INCLUDE (b)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD EXCLUDE USING btree (b WITH =)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id)
< error
| 42601 syntax error at or near ")"
| position: 94
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) REFERENCES p)
< error
| 42601 syntax error at or near "REFERENCES"
| position: 95
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id) ON DELETE SET NULL
< error
| 42601 syntax error at or near ")"
| position: 94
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
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b DROP EXPRESSION
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b DROP EXPRESSION IF EXISTS
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (a + 2)
< error
| 42601 syntax error at or near ")"
| position: 71
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (f(a))
< error
| 42601 syntax error at or near ")"
| position: 131
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET STATISTICS 100
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET DEFAULT 1
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN d AS int GENERATED ALWAYS AS (1) VIRTUAL
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 48
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE DOMAIN d AS int GENERATED ALWAYS AS (1)
< error
| 42601 syntax error at end of input
| position: 47
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED BY DEFAULT AS (a + 1))
< error
| 42601 syntax error at or near ")"
| position: 61
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL STORED)
< error
| 42601 syntax error at or near "VIRTUAL"
| position: 58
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
| CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (b)
< error
| 42601 syntax error at or near ")"
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1), c int GENERATED ALWAYS AS (b + 1))
< error
| 42601 syntax error at or near ","
| position: 57
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TYPE ty AS (x int, y int); CREATE TABLE t OF ty (y WITH OPTIONS GENERATED ALWAYS AS (x + 1))
< error
| 42601 syntax error at or near ")"
| position: 99
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE STATISTICS s ON a, b FROM t
< error
| 42601 syntax error at or near ")"
| position: 57
