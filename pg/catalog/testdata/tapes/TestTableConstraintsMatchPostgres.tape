-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestTableConstraintsMatchPostgres pg18#1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int, c text)
< ok 0 -
> exec
| CREATE TABLE c () INHERITS (p)
< ok 0 -
> exec
| CREATE TABLE g (d int) INHERITS (c)
< ok 0 -
> exec
| ALTER TABLE p RENAME COLUMN b TO bb
< ok 0 -
> exec
| ALTER TABLE p DROP COLUMN bb
< ok 0 -
> exec
| ALTER TABLE ONLY p RENAME COLUMN a TO aa
< error
| 42P16 inherited column "a" must be renamed in child tables too
> exec
| ALTER TABLE c RENAME COLUMN a TO aa
< error
| 42P16 cannot rename inherited column "a"
> exec
| ALTER TABLE ONLY p RENAME COLUMN nosuch TO z
< error
| 42P16 inherited column "nosuch" must be renamed in child tables too
> exec
| ALTER TABLE p RENAME COLUMN nosuch TO z
< error
| 42703 column "nosuch" does not exist
> exec
| ALTER TABLE p RENAME COLUMN a TO d
< error
| 42701 column "d" of relation "g" already exists
> exec
| ALTER TABLE p RENAME COLUMN c TO cc
< ok 0 -
> exec
| CREATE TABLE p2 (a int)
< ok 0 -
> exec
| CREATE TABLE p3 (a int)
< ok 0 -
> exec
| CREATE TABLE m (a int) INHERITS (p2, p3)
< ok 0 -
> exec
| ALTER TABLE p2 RENAME COLUMN a TO x
< error
| 42P16 cannot rename inherited column "a"
> exec
| CREATE TABLE r (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE r1 PARTITION OF r FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| ALTER TABLE r RENAME COLUMN b TO bb
< ok 0 -
> exec
| ALTER TABLE r1 RENAME COLUMN bb TO x
< error
| 42P16 cannot rename inherited column "bb"
> exec
| ALTER TABLE ONLY r RENAME COLUMN bb TO x
< error
| 42P16 inherited column "bb" must be renamed in child tables too
> exec
| CREATE TYPE ty AS (a int, b int)
< ok 0 -
> exec
| CREATE TABLE typed OF ty
< ok 0 -
> exec
| ALTER TABLE typed RENAME COLUMN a TO z
< error
| 42809 cannot rename column of typed table
> exec
| DROP TABLE typed
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
| 				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
| 				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column c.a integer notnull=false local=false inh=1
< row
: string
| column c.cc text notnull=false local=false inh=1
< row
: string
| column g.a integer notnull=false local=false inh=1
< row
: string
| column g.cc text notnull=false local=false inh=1
< row
: string
| column g.d integer notnull=false local=true inh=0
< row
: string
| column m.a integer notnull=false local=true inh=2
< row
: string
| column p.a integer notnull=false local=true inh=0
< row
: string
| column p.cc text notnull=false local=true inh=0
< row
: string
| column p2.a integer notnull=false local=true inh=0
< row
: string
| column p3.a integer notnull=false local=true inh=0
< row
: string
| column r.a integer notnull=false local=true inh=0
< row
: string
| column r.bb integer notnull=false local=true inh=0
< row
: string
| column r1.a integer notnull=false local=false inh=1
< row
: string
| column r1.bb integer notnull=false local=false inh=1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b text)
< ok 0 -
> exec
| CREATE TABLE c (d int) INHERITS (p)
< ok 0 -
> exec
| CREATE TABLE g () INHERITS (c)
< ok 0 -
> exec
| ALTER TABLE p ALTER COLUMN a TYPE bigint
< ok 0 -
> exec
| ALTER TABLE ONLY p ALTER COLUMN a TYPE int
< error
| 42P16 type of inherited column "a" must be changed in child tables too
> exec
| ALTER TABLE c ALTER COLUMN a TYPE int
< error
| 42P16 cannot alter inherited column "a"
| position: 28
> exec
| ALTER TABLE p ALTER COLUMN b TYPE int USING length(b)
< ok 0 -
> exec
| ALTER TABLE p ALTER COLUMN a TYPE text USING a::text || 'x', ALTER COLUMN b TYPE text
< ok 0 -
> exec
| CREATE VIEW gv AS SELECT a FROM g
< ok 0 -
> exec
| ALTER TABLE p ALTER COLUMN a TYPE varchar(10)
< error
| 0A000 cannot alter type of a column used by a view or rule
| detail: rule _RETURN on view gv depends on column "a"
> exec
| DROP VIEW gv
< ok 0 -
> exec
| ALTER TABLE p ALTER COLUMN a TYPE varchar(10)
< ok 0 -
> exec
| CREATE TABLE p2 (a int)
< ok 0 -
> exec
| CREATE TABLE p3 (a int)
< ok 0 -
> exec
| CREATE TABLE m () INHERITS (p2, p3)
< ok 0 -
> exec
| ALTER TABLE p2 ALTER COLUMN a TYPE bigint
< error
| 42P16 cannot alter inherited column "a" of relation "m"
> exec
| CREATE TABLE r (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE r1 PARTITION OF r FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (b)
< ok 0 -
> exec
| CREATE TABLE r21 PARTITION OF r2 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| ALTER TABLE r ALTER COLUMN b TYPE bigint
< error
| 42P16 cannot alter column "b" because it is part of the partition key of relation "r2"
| position: 28
> exec
| CREATE TABLE s (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE s1 PARTITION OF s FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| ALTER TABLE s ALTER COLUMN b TYPE bigint
< ok 0 -
> exec
| ALTER TABLE s1 ALTER COLUMN b TYPE int
< error
| 42P16 cannot alter inherited column "b"
| position: 29
> exec
| ALTER TABLE ONLY s ALTER COLUMN b TYPE int
< error
| 42P16 type of inherited column "b" must be changed in child tables too
> exec
| CREATE TYPE ty AS (a int, b int)
< ok 0 -
> exec
| CREATE TABLE typed OF ty
< ok 0 -
> exec
| ALTER TABLE typed ALTER COLUMN a TYPE bigint
< error
| 42809 cannot alter column type of typed table
| position: 32
> exec
| DROP TABLE typed
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
| 				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
| 				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column c.a character varying(10) notnull=false local=false inh=1
< row
: string
| column c.b text notnull=false local=false inh=1
< row
: string
| column c.d integer notnull=false local=true inh=0
< row
: string
| column g.a character varying(10) notnull=false local=false inh=1
< row
: string
| column g.b text notnull=false local=false inh=1
< row
: string
| column g.d integer notnull=false local=false inh=1
< row
: string
| column m.a integer notnull=false local=false inh=2
< row
: string
| column p.a character varying(10) notnull=false local=true inh=0
< row
: string
| column p.b text notnull=false local=true inh=0
< row
: string
| column p2.a integer notnull=false local=true inh=0
< row
: string
| column p3.a integer notnull=false local=true inh=0
< row
: string
| column r.a integer notnull=false local=true inh=0
< row
: string
| column r.b integer notnull=false local=true inh=0
< row
: string
| column r1.a integer notnull=false local=false inh=1
< row
: string
| column r1.b integer notnull=false local=false inh=1
< row
: string
| column r2.a integer notnull=false local=false inh=1
< row
: string
| column r2.b integer notnull=false local=false inh=1
< row
: string
| column r21.a integer notnull=false local=false inh=1
< row
: string
| column r21.b integer notnull=false local=false inh=1
< row
: string
| column s.a integer notnull=false local=true inh=0
< row
: string
| column s.b bigint notnull=false local=true inh=0
< row
: string
| column s1.a integer notnull=false local=false inh=1
< row
: string
| column s1.b bigint notnull=false local=false inh=1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int NOT NULL, b int)
< ok 0 -
> exec
| CREATE TABLE c (a int NOT NULL, b int, x int)
< ok 0 -
> exec
| ALTER TABLE c INHERIT p
< ok 0 -
> exec ^
< error
| 42P07 relation "p" would be inherited from more than once
> exec
| CREATE TABLE c2 () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE c2 INHERIT p
< error
| 42P07 relation "p" would be inherited from more than once
> exec
| ALTER TABLE p INHERIT c
< error
| 42P07 circular inheritance not allowed
| detail: "c" is already a child of "p".
> exec
| ALTER TABLE p INHERIT p
< error
| 42P07 circular inheritance not allowed
| detail: "p" is already a child of "p".
> exec
| CREATE TABLE c3 (b int)
< ok 0 -
> exec
| ALTER TABLE c3 INHERIT p
< error
| 42804 child table is missing column "a"
> exec
| CREATE TABLE c4 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE c4 INHERIT p
< error
| 42804 column "a" in child table "c4" must be marked NOT NULL
> exec
| CREATE TABLE q (a int, b int)
< ok 0 -
> exec
| ALTER TABLE c NO INHERIT q
< error
| 42P01 relation "q" is not a parent of relation "c"
> exec
| ALTER TABLE c INHERIT q
< ok 0 -
> exec
| ALTER TABLE c NO INHERIT q
< ok 0 -
> exec
| CREATE TABLE pt (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE x (a int, b int)
< ok 0 -
> exec
| ALTER TABLE x INHERIT pt
< error
| 42809 cannot inherit from partitioned table "pt"
> exec
| ALTER TABLE x INHERIT pt1
< error
| 42809 cannot inherit from a partition
> exec
| ALTER TABLE pt INHERIT q
< error
| 42809 cannot change inheritance of partitioned table
> exec
| ALTER TABLE pt1 INHERIT q
< error
| 42809 cannot change inheritance of a partition
> exec
| ALTER TABLE pt1 NO INHERIT pt
< error
| 42809 cannot change inheritance of a partition
> exec
| CREATE TYPE ty AS (a int, b int)
< ok 0 -
> exec
| CREATE TABLE typed OF ty
< ok 0 -
> exec
| ALTER TABLE typed INHERIT q
< error
| 42809 cannot change inheritance of typed table
> exec
| CREATE FOREIGN DATA WRAPPER w
< ok 0 -
> exec
| CREATE SERVER sv FOREIGN DATA WRAPPER w
< ok 0 -
> exec
| CREATE FOREIGN TABLE ft (a int, b int) SERVER sv
< ok 0 -
> exec
| CREATE TABLE fc (a int, b int)
< ok 0 -
> exec
| ALTER TABLE fc INHERIT ft
< ok 0 -
> exec
| DROP TABLE typed
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
| 				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
| 				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column c.a integer notnull=true local=true inh=1
< row
: string
| column c.b integer notnull=false local=true inh=1
< row
: string
| column c.x integer notnull=false local=true inh=0
< row
: string
| column c2.a integer notnull=true local=false inh=1
< row
: string
| column c2.b integer notnull=false local=false inh=1
< row
: string
| column c3.b integer notnull=false local=true inh=0
< row
: string
| column c4.a integer notnull=false local=true inh=0
< row
: string
| column c4.b integer notnull=false local=true inh=0
< row
: string
| column fc.a integer notnull=false local=true inh=1
< row
: string
| column fc.b integer notnull=false local=true inh=1
< row
: string
| column ft.a integer notnull=false local=true inh=0
< row
: string
| column ft.b integer notnull=false local=true inh=0
< row
: string
| column p.a integer notnull=true local=true inh=0
< row
: string
| column p.b integer notnull=false local=true inh=0
< row
: string
| column pt.a integer notnull=false local=true inh=0
< row
: string
| column pt.b integer notnull=false local=true inh=0
< row
: string
| column pt1.a integer notnull=false local=false inh=1
< row
: string
| column pt1.b integer notnull=false local=false inh=1
< row
: string
| column q.a integer notnull=false local=true inh=0
< row
: string
| column q.b integer notnull=false local=true inh=0
< row
: string
| column x.a integer notnull=false local=true inh=0
< row
: string
| column x.b integer notnull=false local=true inh=0
< row
: string
| constraint c.c_a_not_null n local=true inh=1 noinherit=false columns=a
< row
: string
| constraint c2.p_a_not_null n local=false inh=1 noinherit=false columns=a
< row
: string
| constraint p.p_a_not_null n local=true inh=0 noinherit=false columns=a
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 -
> exec
| CREATE TABLE p (a int, b int, c int)
< ok 0 -
> exec
| CREATE TABLE ch () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE p ADD PRIMARY KEY (a)
< ok 0 -
> exec
| ALTER TABLE p ADD UNIQUE (b)
< ok 0 -
> exec
| ALTER TABLE p ADD CONSTRAINT p_fk FOREIGN KEY (c) REFERENCES r
< ok 0 -
> exec
| ALTER TABLE p ADD EXCLUDE USING btree (c WITH =)
< ok 0 -
> exec
| ALTER TABLE p ADD CONSTRAINT p_chk CHECK (a > 0)
< ok 0 -
> exec
| ALTER TABLE ch ADD PRIMARY KEY (a)
< ok 0 -
> exec
| ALTER TABLE ch ADD CONSTRAINT p_fk FOREIGN KEY (c) REFERENCES r
< ok 0 -
> exec
| CREATE TABLE p2 (a int PRIMARY KEY, b int UNIQUE, c int REFERENCES r, CHECK (b > 0))
< ok 0 -
> exec
| CREATE TABLE ch2 () INHERITS (p2)
< ok 0 -
> exec
| CREATE TABLE q (a int, b int)
< ok 0 -
> exec
| CREATE TABLE qc () INHERITS (q)
< ok 0 -
> exec
| ALTER TABLE ONLY q ADD PRIMARY KEY (a)
< error
| XX000 column "a" of table "qc" is not marked NOT NULL
> exec
| ALTER TABLE qc ALTER COLUMN a SET NOT NULL
< ok 0 -
> exec
| ALTER TABLE ONLY q ADD PRIMARY KEY (a)
< ok 0 -
> exec
| CREATE TABLE u (a int, b int)
< ok 0 -
> exec
| CREATE TABLE uc () INHERITS (u)
< ok 0 -
> exec
| CREATE UNIQUE INDEX u_a ON u (a)
< ok 0 -
> exec
| ALTER TABLE ONLY u ADD PRIMARY KEY USING INDEX u_a
< error
| 42P16 constraint must be added to child tables too
> exec
| ALTER TABLE u ADD PRIMARY KEY USING INDEX u_a
< ok 0 -
> exec
| CREATE TABLE pt (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| ALTER TABLE ONLY pt ADD PRIMARY KEY (a)
< error
| XX000 column "a" of table "pt1" is not marked NOT NULL
> exec
| ALTER TABLE ONLY pt ALTER COLUMN b SET NOT NULL
< error
| 42P16 constraint must be added to child tables too
| hint: Do not specify the ONLY keyword.
> exec
| ALTER TABLE ONLY pt ADD FOREIGN KEY (b) REFERENCES r
< error
| 42809 cannot use ONLY for foreign key on partitioned table "pt" referencing relation "r"
> exec
| ALTER TABLE ONLY pt ADD FOREIGN KEY (b) REFERENCES nosuch
< error
| 42P01 relation "nosuch" does not exist
> exec
| ALTER TABLE ONLY pt ADD CONSTRAINT r_pkey FOREIGN KEY (b) REFERENCES r
< error
| 42809 cannot use ONLY for foreign key on partitioned table "pt" referencing relation "r"
> exec
| ALTER TABLE pt ADD FOREIGN KEY (b) REFERENCES r NOT VALID
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
| 				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
| 				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column ch.a integer notnull=true local=false inh=1
< row
: string
| column ch.b integer notnull=false local=false inh=1
< row
: string
| column ch.c integer notnull=false local=false inh=1
< row
: string
| column ch2.a integer notnull=true local=false inh=1
< row
: string
| column ch2.b integer notnull=false local=false inh=1
< row
: string
| column ch2.c integer notnull=false local=false inh=1
< row
: string
| column p.a integer notnull=true local=true inh=0
< row
: string
| column p.b integer notnull=false local=true inh=0
< row
: string
| column p.c integer notnull=false local=true inh=0
< row
: string
| column p2.a integer notnull=true local=true inh=0
< row
: string
| column p2.b integer notnull=false local=true inh=0
< row
: string
| column p2.c integer notnull=false local=true inh=0
< row
: string
| column pt.a integer notnull=false local=true inh=0
< row
: string
| column pt.b integer notnull=false local=true inh=0
< row
: string
| column pt1.a integer notnull=false local=false inh=1
< row
: string
| column pt1.b integer notnull=false local=false inh=1
< row
: string
| column q.a integer notnull=true local=true inh=0
< row
: string
| column q.b integer notnull=false local=true inh=0
< row
: string
| column qc.a integer notnull=true local=false inh=1
< row
: string
| column qc.b integer notnull=false local=false inh=1
< row
: string
| column r.id integer notnull=true local=true inh=0
< row
: string
| column u.a integer notnull=true local=true inh=0
< row
: string
| column u.b integer notnull=false local=true inh=0
< row
: string
| column uc.a integer notnull=true local=false inh=1
< row
: string
| column uc.b integer notnull=false local=false inh=1
< row
: string
| constraint ch.ch_pkey p local=true inh=0 columns=a
< row
: string
| constraint ch.p_a_not_null n local=false inh=1 noinherit=false columns=a
< row
: string
| constraint ch.p_chk c local=false inh=1 noinherit=false
< row
: string
| constraint ch.p_fk f local=true inh=0 columns=c references=r
< row
: string
| constraint ch2.p2_a_not_null n local=false inh=1 noinherit=false columns=a
< row
: string
| constraint ch2.p2_b_check c local=false inh=1 noinherit=false
< row
: string
| constraint p.p_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint p.p_b_key u local=true inh=0 columns=b
< row
: string
| constraint p.p_c_excl x local=true inh=0 columns=c
< row
: string
| constraint p.p_chk c local=true inh=0 noinherit=false
< row
: string
| constraint p.p_fk f local=true inh=0 columns=c references=r
< row
: string
| constraint p.p_pkey p local=true inh=0 columns=a
< row
: string
| constraint p2.p2_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint p2.p2_b_check c local=true inh=0 noinherit=false
< row
: string
| constraint p2.p2_b_key u local=true inh=0 columns=b
< row
: string
| constraint p2.p2_c_fkey f local=true inh=0 columns=c references=r
< row
: string
| constraint p2.p2_pkey p local=true inh=0 columns=a
< row
: string
| constraint pt.pt_b_fkey f local=true inh=0 columns=b references=r
< row
: string
| constraint pt1.pt_b_fkey f local=false inh=1 parent=pt.pt_b_fkey columns=b references=r
< row
: string
| constraint q.q_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint q.q_pkey p local=true inh=0 columns=a
< row
: string
| constraint qc.qc_a_not_null n local=true inh=1 noinherit=false columns=a
< row
: string
| constraint r.r_id_not_null n local=true inh=0 noinherit=false columns=id
< row
: string
| constraint r.r_pkey p local=true inh=0 columns=id
< row
: string
| constraint u.u_a p local=true inh=0 columns=a
< row
: string
| constraint u.u_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint uc.u_a_not_null n local=false inh=1 noinherit=false columns=a
< row
: string
| index ch.ch_pkey primary=true unique=true columns=a
< row
: string
| index p.p_b_key primary=false unique=true columns=b
< row
: string
| index p.p_c_excl primary=false unique=false columns=c
< row
: string
| index p.p_pkey primary=true unique=true columns=a
< row
: string
| index p2.p2_b_key primary=false unique=true columns=b
< row
: string
| index p2.p2_pkey primary=true unique=true columns=a
< row
: string
| index q.q_pkey primary=true unique=true columns=a
< row
: string
| index r.r_pkey primary=true unique=true columns=id
< row
: string
| index u.u_a primary=true unique=true columns=a
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t1 (a int, CONSTRAINT x1 CHECK (a > 0), CONSTRAINT x1 NOT NULL a)
< error
| 23505 duplicate key value violates unique constraint "pg_constraint_conrelid_contypid_conname_index"
| detail: Key (conrelid, contypid, conname)=(…, 0, x1) already exists.
| schema: pg_catalog
| table: pg_constraint
| constraint: pg_constraint_conrelid_contypid_conname_index
> exec
| CREATE TABLE t2 (a int CONSTRAINT x2 NOT NULL CONSTRAINT x2 CHECK (a > 0))
< error
| 23505 duplicate key value violates unique constraint "pg_constraint_conrelid_contypid_conname_index"
| detail: Key (conrelid, contypid, conname)=(…, 0, x2) already exists.
| schema: pg_catalog
| table: pg_constraint
| constraint: pg_constraint_conrelid_contypid_conname_index
> exec
| CREATE TABLE t3 (a int CONSTRAINT x3 NOT NULL, b int CONSTRAINT x3 NOT NULL)
< error
| 42710 constraint "x3" for relation "t3" already exists
> exec
| CREATE TABLE t4 (a int CONSTRAINT x4 CHECK (a > 0), b int CONSTRAINT x4 CHECK (b > 0))
< error
| 42710 check constraint "x4" already exists
> exec
| CREATE TABLE t5 (a int CONSTRAINT x5 CHECK (a > 0), CONSTRAINT x5 UNIQUE (a))
< error
| 42710 constraint "x5" for relation "t5" already exists
> exec
| CREATE TABLE t6 (a int CONSTRAINT x6 PRIMARY KEY, CONSTRAINT x6 CHECK (a > 0))
< error
| 42710 constraint "x6" for relation "t6" already exists
> exec
| CREATE TABLE t7 (a int NOT NULL, b int CONSTRAINT t7_a_not_null NOT NULL)
< error
| 23505 duplicate key value violates unique constraint "pg_constraint_conrelid_contypid_conname_index"
| detail: Key (conrelid, contypid, conname)=(…, 0, t7_a_not_null) already exists.
| schema: pg_catalog
| table: pg_constraint
| constraint: pg_constraint_conrelid_contypid_conname_index
> exec
| CREATE TABLE t8 (a int PRIMARY KEY, b int, CONSTRAINT t8_a_not_null UNIQUE (b))
< error
| 42710 constraint "t8_a_not_null" for relation "t8" already exists
> exec
| CREATE TABLE t9 (a int CONSTRAINT t9_a_not_null PRIMARY KEY)
< error
| 42710 constraint "t9_a_not_null" for relation "t9" already exists
> exec
| CREATE TABLE t10 (a int NOT NULL, CONSTRAINT t10_a_not_null CHECK (a > 0))
< ok 0 -
> exec
| CREATE TABLE t11 (a int UNIQUE, CONSTRAINT t11_a_key CHECK (a > 0))
< ok 0 -
> exec
| CREATE TABLE t12 (a int CONSTRAINT t12_a_check UNIQUE, CHECK (a > 0))
< error
| 42710 constraint "t12_a_check" for relation "t12" already exists
> exec
| CREATE TABLE t13 (a int UNIQUE, b int, CONSTRAINT t13_a_key PRIMARY KEY (b))
< ok 0 -
> exec
| CREATE TABLE t14 (a int, b int, UNIQUE (b), CONSTRAINT t14_b_key UNIQUE (a))
< error
| 42P07 relation "t14_b_key" already exists
> exec
| CREATE TABLE t15 (a int, CONSTRAINT t15 UNIQUE (a))
< error
| 42P07 relation "t15" already exists
> exec
| CREATE TABLE t16 (a int CONSTRAINT t16_a_not_null CHECK (a > 0) NOT NULL)
< ok 0 -
> exec
| CREATE TABLE t17 (a int CONSTRAINT x17 CHECK (a > 0), CONSTRAINT x17 CHECK (a > 0))
< error
| 42710 check constraint "x17" already exists
> exec
| CREATE TABLE ip (a int CONSTRAINT ipx CHECK (a > 0))
< ok 0 -
> exec
| CREATE TABLE ic (a int CONSTRAINT ipx NOT NULL) INHERITS (ip)
< error
| 23505 duplicate key value violates unique constraint "pg_constraint_conrelid_contypid_conname_index"
| detail: Key (conrelid, contypid, conname)=(…, 0, ipx) already exists.
| schema: pg_catalog
| table: pg_constraint
| constraint: pg_constraint_conrelid_contypid_conname_index
> exec
| CREATE TABLE ic2 (a int CONSTRAINT ipx CHECK (a > 0)) INHERITS (ip)
< ok 0 -
> exec
| CREATE TABLE u (a int UNIQUE, b int)
< ok 0 -
> exec
| ALTER TABLE u ADD CONSTRAINT w CHECK (a > 0)
< ok 0 -
> exec ^
< error
| 42710 constraint "w" for relation "u" already exists
> exec
| ALTER TABLE u ADD CONSTRAINT w UNIQUE (b)
< error
| 42710 constraint "w" for relation "u" already exists
> exec
| ALTER TABLE u ADD CONSTRAINT w PRIMARY KEY (b)
< error
| 42710 constraint "w" for relation "u" already exists
> exec
| ALTER TABLE u ADD CONSTRAINT w EXCLUDE USING btree (b WITH =)
< error
| 42710 constraint "w" for relation "u" already exists
> exec
| ALTER TABLE u ADD CONSTRAINT w FOREIGN KEY (b) REFERENCES u (a)
< error
| 42710 constraint "w" for relation "u" already exists
> exec
| ALTER TABLE u ADD CONSTRAINT u_a_key UNIQUE (b)
< error
| 42P07 relation "u_a_key" already exists
> exec
| ALTER TABLE u ADD CONSTRAINT s CHECK (a > 0), ADD CONSTRAINT s CHECK (a < 9)
< error
| 42710 constraint "s" for relation "u" already exists
> exec
| ALTER TABLE u ADD CONSTRAINT v NOT NULL b
< ok 0 -
> exec
| ALTER TABLE u ADD CONSTRAINT v CHECK (a > 0)
< error
| 42710 constraint "v" for relation "u" already exists
> exec
| CREATE UNIQUE INDEX u_b ON u (b)
< ok 0 -
> exec
| ALTER TABLE u ADD CONSTRAINT w UNIQUE USING INDEX u_b
< error
| 23505 duplicate key value violates unique constraint "pg_constraint_conrelid_contypid_conname_index"
| detail: Key (conrelid, contypid, conname)=(…, 0, w) already exists.
| schema: pg_catalog
| table: pg_constraint
| constraint: pg_constraint_conrelid_contypid_conname_index
> exec
| CREATE TABLE ch () INHERITS (u)
< ok 0 -
> exec
| ALTER TABLE ch ADD CONSTRAINT w CHECK (a > 0)
< ok 0 -
> exec ^
< error
| 42710 constraint "w" for relation "ch" already exists
> exec
| CREATE TABLE f (a int NOT NULL, b int, CONSTRAINT f_a_not_null FOREIGN KEY (b) REFERENCES u (a))
< error
| 42710 constraint "f_a_not_null" for relation "f" already exists
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
| 				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
| 				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column ch.a integer notnull=false local=false inh=1
< row
: string
| column ch.b integer notnull=true local=false inh=1
< row
: string
| column ic2.a integer notnull=false local=true inh=1
< row
: string
| column ip.a integer notnull=false local=true inh=0
< row
: string
| column t10.a integer notnull=true local=true inh=0
< row
: string
| column t11.a integer notnull=false local=true inh=0
< row
: string
| column t13.a integer notnull=false local=true inh=0
< row
: string
| column t13.b integer notnull=true local=true inh=0
< row
: string
| column t16.a integer notnull=true local=true inh=0
< row
: string
| column u.a integer notnull=false local=true inh=0
< row
: string
| column u.b integer notnull=true local=true inh=0
< row
: string
| constraint ch.v n local=false inh=1 noinherit=false columns=b
< row
: string
| constraint ch.w c local=true inh=1 noinherit=false
< row
: string
| constraint ic2.ipx c local=true inh=1 noinherit=false
< row
: string
| constraint ip.ipx c local=true inh=0 noinherit=false
< row
: string
| constraint t10.t10_a_not_null c local=true inh=0 noinherit=false
< row
: string
| constraint t10.t10_a_not_null1 n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t11.t11_a_key c local=true inh=0 noinherit=false
< row
: string
| constraint t11.t11_a_key1 u local=true inh=0 columns=a
< row
: string
| constraint t13.t13_a_key p local=true inh=0 columns=b
< row
: string
| constraint t13.t13_a_key1 u local=true inh=0 columns=a
< row
: string
| constraint t13.t13_b_not_null n local=true inh=0 noinherit=false columns=b
< row
: string
| constraint t16.t16_a_not_null c local=true inh=0 noinherit=false
< row
: string
| constraint t16.t16_a_not_null1 n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint u.u_a_key u local=true inh=0 columns=a
< row
: string
| constraint u.v n local=true inh=0 noinherit=false columns=b
< row
: string
| constraint u.w c local=true inh=0 noinherit=false
< row
: string
| index t11.t11_a_key1 primary=false unique=true columns=a
< row
: string
| index t13.t13_a_key primary=true unique=true columns=b
< row
: string
| index t13.t13_a_key1 primary=false unique=true columns=a
< row
: string
| index u.u_a_key primary=false unique=true columns=a
< row
: string
| index u.u_b primary=false unique=true columns=b
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b int, c text)
< ok 0 -
> exec
| CREATE TABLE o (a int)
< ok 0 -
> exec
| CREATE INDEX t_a ON t (a)
< ok 0 -
> exec
| CREATE UNIQUE INDEX o_a ON o (a)
< ok 0 -
> exec
| ALTER TABLE t ADD PRIMARY KEY USING INDEX t_a
< error
| 42809 "t_a" is not a unique index
| position: 19
| detail: Cannot create a primary key or unique constraint using such an index.
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX t_a
< error
| 42809 "t_a" is not a unique index
| position: 19
| detail: Cannot create a primary key or unique constraint using such an index.
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX o_a
< error
| 55000 index "o_a" does not belong to table "t"
| position: 19
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX nosuch
< error
| 42704 index "nosuch" does not exist
| position: 19
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX o
< error
| 42809 "o" is not an index
> exec
| CREATE UNIQUE INDEX t_p ON t (a) WHERE a > 0
< ok 0 -
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX t_p
< error
| 42809 "t_p" is a partial index
| position: 19
| detail: Cannot create a primary key or unique constraint using such an index.
> exec
| CREATE UNIQUE INDEX t_e ON t ((a + 1))
< ok 0 -
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX t_e
< error
| 42809 index "t_e" contains expressions
| position: 19
| detail: Cannot create a primary key or unique constraint using such an index.
> exec
| CREATE UNIQUE INDEX t_d ON t (a DESC)
< ok 0 -
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX t_d
< error
| 42809 index "t_d" column number 1 does not have default sorting behavior
| position: 19
| detail: Cannot create a primary key or unique constraint using such an index.
> exec
| CREATE UNIQUE INDEX t_cc ON t (c COLLATE "C")
< ok 0 -
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX t_cc
< error
| 42809 index "t_cc" column number 1 does not have default sorting behavior
| position: 19
| detail: Cannot create a primary key or unique constraint using such an index.
> exec
| CREATE UNIQUE INDEX t_co ON t (c text_pattern_ops)
< ok 0 -
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX t_co
< error
| 42809 index "t_co" column number 1 does not have default sorting behavior
| position: 19
| detail: Cannot create a primary key or unique constraint using such an index.
> exec
| CREATE UNIQUE INDEX t_ci ON t (c COLLATE "default")
< ok 0 -
> exec
| ALTER TABLE t ADD UNIQUE USING INDEX t_ci
< ok 0 -
> exec
| CREATE UNIQUE INDEX t_oi ON t (a int4_ops)
< ok 0 -
> exec
| ALTER TABLE t ADD CONSTRAINT t_oi_c UNIQUE USING INDEX t_oi
< ok 0 -
> exec
| CREATE UNIQUE INDEX t_bi ON t (b) INCLUDE (a)
< ok 0 -
> exec
| ALTER TABLE t ADD PRIMARY KEY USING INDEX t_bi
< ok 0 -
> exec
| CREATE TABLE ex (a int, EXCLUDE USING btree (a WITH =))
< ok 0 -
> exec
| ALTER TABLE ex ADD UNIQUE USING INDEX ex_a_excl
< error
| 55000 index "ex_a_excl" is already associated with a constraint
| position: 20
> exec
| CREATE TABLE r (a int, b int)
< ok 0 -
> exec
| CREATE UNIQUE INDEX r_a ON r (a)
< ok 0 -
> exec
| ALTER TABLE r ADD CONSTRAINT r_a_not_null CHECK (a > 0), ADD PRIMARY KEY USING INDEX r_a
< error
| 42710 constraint "r_a_not_null" for relation "r" already exists
> exec
| CREATE TABLE r2 (a int)
< ok 0 -
> exec
| CREATE UNIQUE INDEX r2_a ON r2 (a)
< ok 0 -
> exec
| ALTER TABLE r2 ADD CONSTRAINT nn2 NOT NULL a, ADD PRIMARY KEY USING INDEX r2_a
< ok 0 -
> exec
| CREATE TABLE r3 (a int)
< ok 0 -
> exec
| CREATE UNIQUE INDEX r3_a ON r3 (a)
< ok 0 -
> exec
| ALTER TABLE r3 ADD PRIMARY KEY USING INDEX r3_a, ADD CONSTRAINT nn3 NOT NULL a
< error
| 55000 cannot create not-null constraint "nn3" on column "a" of table "r3"
| detail: A not-null constraint named "r3_a_not_null" already exists for this column.
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
| 				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
| 				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column ex.a integer notnull=false local=true inh=0
< row
: string
| column o.a integer notnull=false local=true inh=0
< row
: string
| column r.a integer notnull=false local=true inh=0
< row
: string
| column r.b integer notnull=false local=true inh=0
< row
: string
| column r2.a integer notnull=true local=true inh=0
< row
: string
| column r3.a integer notnull=false local=true inh=0
< row
: string
| column t.a integer notnull=false local=true inh=0
< row
: string
| column t.b integer notnull=true local=true inh=0
< row
: string
| column t.c text notnull=false local=true inh=0
< row
: string
| constraint ex.ex_a_excl x local=true inh=0 columns=a
< row
: string
| constraint r2.nn2 n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint r2.r2_a p local=true inh=0 columns=a
< row
: string
| constraint t.t_b_not_null n local=true inh=0 noinherit=false columns=b
< row
: string
| constraint t.t_bi p local=true inh=0 columns=b
< row
: string
| constraint t.t_ci u local=true inh=0 columns=c
< row
: string
| constraint t.t_oi_c u local=true inh=0 columns=a
< row
: string
| index ex.ex_a_excl primary=false unique=false columns=a
< row
: string
| index o.o_a primary=false unique=true columns=a
< row
: string
| index r.r_a primary=false unique=true columns=a
< row
: string
| index r2.r2_a primary=true unique=true columns=a
< row
: string
| index r3.r3_a primary=false unique=true columns=a
< row
: string
| index t.t_a primary=false unique=false columns=a
< row
: string
| index t.t_bi primary=true unique=true columns=b,a
< row
: string
| index t.t_cc primary=false unique=true columns=c
< row
: string
| index t.t_ci primary=false unique=true columns=c
< row
: string
| index t.t_co primary=false unique=true columns=c
< row
: string
| index t.t_d primary=false unique=true columns=a
< row
: string
| index t.t_e primary=false unique=true columns=expr
< row
: string
| index t.t_oi_c primary=false unique=true columns=a
< row
: string
| index t.t_p primary=false unique=true columns=a
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE e1 (id int, r int4range, EXCLUDE USING gist ((r) WITH &&))
< ok 0 -
> exec
| CREATE TABLE e2 (id int, EXCLUDE ((id) WITH =))
< ok 0 -
> exec
| CREATE TABLE e3 (id int, EXCLUDE (((id)) WITH =))
< ok 0 -
> exec
| CREATE TABLE e4 (id int, EXCLUDE ((id) DESC WITH =))
< ok 0 -
> exec
| CREATE TABLE e5 (id int, r int4range)
< ok 0 -
> exec
| ALTER TABLE e5 ADD EXCLUDE ((id) WITH =)
< ok 0 -
> exec
| ALTER TABLE e5 ADD CONSTRAINT e5x EXCLUDE USING gist ((r) WITH &&) WHERE (id > 0)
< ok 0 -
> exec
| CREATE TABLE e6 (id int, EXCLUDE ((nosuch) WITH =))
< error
| 42703 column "nosuch" does not exist
| position: 36
> exec
| CREATE TABLE e7 (id int, n int, EXCLUDE USING btree ((id) WITH =) INCLUDE (n))
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
| 				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
| 				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column e1.id integer notnull=false local=true inh=0
< row
: string
| column e1.r int4range notnull=false local=true inh=0
< row
: string
| column e2.id integer notnull=false local=true inh=0
< row
: string
| column e3.id integer notnull=false local=true inh=0
< row
: string
| column e4.id integer notnull=false local=true inh=0
< row
: string
| column e5.id integer notnull=false local=true inh=0
< row
: string
| column e5.r int4range notnull=false local=true inh=0
< row
: string
| column e7.id integer notnull=false local=true inh=0
< row
: string
| column e7.n integer notnull=false local=true inh=0
< row
: string
| constraint e1.e1_r_excl x local=true inh=0 columns=r
< row
: string
| constraint e2.e2_id_excl x local=true inh=0 columns=id
< row
: string
| constraint e3.e3_id_excl x local=true inh=0 columns=id
< row
: string
| constraint e4.e4_id_excl x local=true inh=0 columns=id
< row
: string
| constraint e5.e5_id_excl x local=true inh=0 columns=id
< row
: string
| constraint e5.e5x x local=true inh=0 columns=r
< row
: string
| constraint e7.e7_id_n_excl x local=true inh=0 columns=id
< row
: string
| index e1.e1_r_excl primary=false unique=false columns=r
< row
: string
| index e2.e2_id_excl primary=false unique=false columns=id
< row
: string
| index e3.e3_id_excl primary=false unique=false columns=id
< row
: string
| index e4.e4_id_excl primary=false unique=false columns=id
< row
: string
| index e5.e5_id_excl primary=false unique=false columns=id
< row
: string
| index e5.e5x primary=false unique=false columns=r
< row
: string
| index e7.e7_id_n_excl primary=false unique=false columns=id,n
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t1 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t1 ADD PRIMARY KEY (a), ADD CONSTRAINT nn1 NOT NULL a
< ok 0 -
> exec
| CREATE TABLE t2 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t2 ADD CONSTRAINT nn2 NOT NULL a, ADD PRIMARY KEY (a)
< ok 0 -
> exec
| CREATE TABLE t3 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t3 ADD CONSTRAINT t3_a_not_null CHECK (a > 0), ADD PRIMARY KEY (a)
< error
| 42710 constraint "t3_a_not_null" for relation "t3" already exists
> exec
| CREATE TABLE t4 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t4 ADD UNIQUE (a), ADD CONSTRAINT t4_a_key NOT NULL a
< ok 0 -
> exec
| CREATE TABLE t5 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t5 ADD CONSTRAINT t5_a_not_null UNIQUE (b), ADD PRIMARY KEY (a)
< error
| 42710 constraint "t5_a_not_null" for relation "t5" already exists
> exec
| CREATE TABLE t6 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t6 ADD CONSTRAINT t6_pkey NOT NULL b, ADD PRIMARY KEY (a)
< ok 0 -
> exec
| CREATE TABLE t7 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t7 ADD PRIMARY KEY (a), ADD CONSTRAINT nn7 NOT NULL a NO INHERIT
< error
| 55000 cannot change NO INHERIT status of NOT NULL constraint "nn7" on relation "t7"
| hint: You might need to make the existing constraint inheritable using ALTER TABLE ... ALTER CONSTRAINT ... INHERIT.
> exec
| CREATE TABLE t8 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t8 ADD CONSTRAINT t8_a_key CHECK (a > 0), ADD UNIQUE (a)
< error
| 42710 constraint "t8_a_key" for relation "t8" already exists
> exec
| CREATE TABLE t9 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t9 ADD FOREIGN KEY (b) REFERENCES t9 (a), ADD UNIQUE (a)
< ok 0 -
> exec
| CREATE TABLE t10 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t10 ADD CHECK (a > 0), ADD CONSTRAINT t10_a_check UNIQUE (a)
< ok 0 -
> exec
| CREATE TABLE t11 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t11 ADD PRIMARY KEY (a), ALTER COLUMN a DROP NOT NULL
< ok 0 -
> exec
| CREATE TABLE t12 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t12 ALTER COLUMN a SET NOT NULL, ALTER COLUMN a DROP NOT NULL
< ok 0 -
> exec
| CREATE TABLE t13 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t13 ADD UNIQUE (c), ADD COLUMN c int
< ok 0 -
> exec
| CREATE TABLE t14 (a int NOT NULL)
< ok 0 -
> exec
| ALTER TABLE t14 ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY, ALTER COLUMN a DROP IDENTITY
< error
| 55000 column "a" of relation "t14" is not an identity column
> exec
| CREATE TABLE t15 (a int GENERATED ALWAYS AS IDENTITY)
< ok 0 -
> exec
| ALTER TABLE t15 ALTER COLUMN a DROP IDENTITY, ALTER COLUMN a ADD GENERATED BY DEFAULT AS IDENTITY
< ok 0 -
> exec
| CREATE TABLE t16 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t16 ADD CONSTRAINT t16_pkey CHECK (a > 0), ADD PRIMARY KEY (a)
< error
| 42710 constraint "t16_pkey" for relation "t16" already exists
> exec
| CREATE TABLE t17 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE t17 ADD PRIMARY KEY (a), ADD PRIMARY KEY (b)
< error
| 42P16 multiple primary keys for table "t17" are not allowed
> exec
| CREATE TABLE p (a int, b int)
< ok 0 -
> exec
| CREATE TABLE pc () INHERITS (p)
< ok 0 -
> exec
| ALTER TABLE p ADD PRIMARY KEY (a), ADD CONSTRAINT p_nn NOT NULL b
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
| 				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
| 				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column p.a integer notnull=true local=true inh=0
< row
: string
| column p.b integer notnull=true local=true inh=0
< row
: string
| column pc.a integer notnull=true local=false inh=1
< row
: string
| column pc.b integer notnull=true local=false inh=1
< row
: string
| column t1.a integer notnull=true local=true inh=0
< row
: string
| column t1.b integer notnull=false local=true inh=0
< row
: string
| column t10.a integer notnull=false local=true inh=0
< row
: string
| column t10.b integer notnull=false local=true inh=0
< row
: string
| column t11.a integer notnull=true local=true inh=0
< row
: string
| column t11.b integer notnull=false local=true inh=0
< row
: string
| column t12.a integer notnull=true local=true inh=0
< row
: string
| column t12.b integer notnull=false local=true inh=0
< row
: string
| column t13.a integer notnull=false local=true inh=0
< row
: string
| column t13.b integer notnull=false local=true inh=0
< row
: string
| column t13.c integer notnull=false local=true inh=0
< row
: string
| column t14.a integer notnull=true local=true inh=0
< row
: string
| column t15.a integer notnull=true local=true inh=0
< row
: string
| column t16.a integer notnull=false local=true inh=0
< row
: string
| column t16.b integer notnull=false local=true inh=0
< row
: string
| column t17.a integer notnull=false local=true inh=0
< row
: string
| column t17.b integer notnull=false local=true inh=0
< row
: string
| column t2.a integer notnull=true local=true inh=0
< row
: string
| column t2.b integer notnull=false local=true inh=0
< row
: string
| column t3.a integer notnull=false local=true inh=0
< row
: string
| column t3.b integer notnull=false local=true inh=0
< row
: string
| column t4.a integer notnull=true local=true inh=0
< row
: string
| column t4.b integer notnull=false local=true inh=0
< row
: string
| column t5.a integer notnull=false local=true inh=0
< row
: string
| column t5.b integer notnull=false local=true inh=0
< row
: string
| column t6.a integer notnull=true local=true inh=0
< row
: string
| column t6.b integer notnull=true local=true inh=0
< row
: string
| column t7.a integer notnull=false local=true inh=0
< row
: string
| column t7.b integer notnull=false local=true inh=0
< row
: string
| column t8.a integer notnull=false local=true inh=0
< row
: string
| column t8.b integer notnull=false local=true inh=0
< row
: string
| column t9.a integer notnull=false local=true inh=0
< row
: string
| column t9.b integer notnull=false local=true inh=0
< row
: string
| constraint p.p_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint p.p_nn n local=true inh=0 noinherit=false columns=b
< row
: string
| constraint p.p_pkey p local=true inh=0 columns=a
< row
: string
| constraint pc.p_a_not_null n local=false inh=1 noinherit=false columns=a
< row
: string
| constraint pc.p_nn n local=false inh=1 noinherit=false columns=b
< row
: string
| constraint t1.nn1 n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t1.t1_pkey p local=true inh=0 columns=a
< row
: string
| constraint t10.t10_a_check u local=true inh=0 columns=a
< row
: string
| constraint t10.t10_a_check1 c local=true inh=0 noinherit=false
< row
: string
| constraint t11.t11_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t11.t11_pkey p local=true inh=0 columns=a
< row
: string
| constraint t12.t12_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t13.t13_c_key u local=true inh=0 columns=c
< row
: string
| constraint t14.t14_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t15.t15_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t2.nn2 n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t2.t2_pkey p local=true inh=0 columns=a
< row
: string
| constraint t4.t4_a_key n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t4.t4_a_key1 u local=true inh=0 columns=a
< row
: string
| constraint t6.t6_a_not_null n local=true inh=0 noinherit=false columns=a
< row
: string
| constraint t6.t6_pkey n local=true inh=0 noinherit=false columns=b
< row
: string
| constraint t6.t6_pkey1 p local=true inh=0 columns=a
< row
: string
| constraint t9.t9_a_key u local=true inh=0 columns=a
< row
: string
| constraint t9.t9_b_fkey f local=true inh=0 columns=b references=t9
< row
: string
| index p.p_pkey primary=true unique=true columns=a
< row
: string
| index t1.t1_pkey primary=true unique=true columns=a
< row
: string
| index t10.t10_a_check primary=false unique=true columns=a
< row
: string
| index t11.t11_pkey primary=true unique=true columns=a
< row
: string
| index t13.t13_c_key primary=false unique=true columns=c
< row
: string
| index t2.t2_pkey primary=true unique=true columns=a
< row
: string
| index t4.t4_a_key1 primary=false unique=true columns=a
< row
: string
| index t6.t6_pkey1 primary=true unique=true columns=a
< row
: string
| index t9.t9_a_key primary=false unique=true columns=a
