-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestPartitionedTablesMatchPostgres pg18#1
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int, c int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| ALTER TABLE p ADD PRIMARY KEY (b)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: PRIMARY KEY constraint on table "p" lacks column "a" which is part of the partition key.
> exec
| ALTER TABLE p ADD UNIQUE (b, c)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: UNIQUE constraint on table "p" lacks column "a" which is part of the partition key.
> exec
| ALTER TABLE p ADD UNIQUE (b) INCLUDE (a)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: UNIQUE constraint on table "p" lacks column "a" which is part of the partition key.
> exec
| ALTER TABLE p ADD UNIQUE (a, b)
< ok 0 -
> exec
| CREATE UNIQUE INDEX ON p (c)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: UNIQUE constraint on table "p" lacks column "a" which is part of the partition key.
> exec
| CREATE UNIQUE INDEX ON p (c, a)
< ok 0 -
> exec
| CREATE TABLE q (a int, b int, PRIMARY KEY (b)) PARTITION BY LIST (a)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: PRIMARY KEY constraint on table "q" lacks column "a" which is part of the partition key.
> exec
| CREATE TABLE q2 (a int PRIMARY KEY, b int) PARTITION BY LIST (b)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: PRIMARY KEY constraint on table "q2" lacks column "b" which is part of the partition key.
> exec
| CREATE TABLE r (a int, b int, UNIQUE (b)) PARTITION BY HASH (a)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: UNIQUE constraint on table "r" lacks column "a" which is part of the partition key.
> exec
| CREATE TABLE e (a int, b int) PARTITION BY RANGE ((a + 1))
< ok 0 -
> exec
| ALTER TABLE e ADD PRIMARY KEY (a)
< error
| 0A000 unsupported PRIMARY KEY constraint with partition key definition
| detail: PRIMARY KEY constraints cannot be used when partition keys include expressions.
> exec
| CREATE UNIQUE INDEX ON e (a)
< error
| 0A000 unsupported UNIQUE constraint with partition key definition
| detail: UNIQUE constraints cannot be used when partition keys include expressions.
> exec
| CREATE TABLE ee (a int, b int) PARTITION BY RANGE (a, (b + 1))
< ok 0 -
> exec
| ALTER TABLE ee ADD UNIQUE (a, b)
< error
| 0A000 unsupported UNIQUE constraint with partition key definition
| detail: UNIQUE constraints cannot be used when partition keys include expressions.
> exec
| CREATE TABLE k (a int PRIMARY KEY, b text) PARTITION BY RANGE ((a))
< ok 0 -
> exec
| CREATE TABLE k2 (a int, b text, UNIQUE (a)) PARTITION BY RANGE ((a))
< ok 0 -
> exec
| CREATE TABLE k4 (a int, b text, PRIMARY KEY (a)) PARTITION BY RANGE ((a + 0))
< error
| 0A000 unsupported PRIMARY KEY constraint with partition key definition
| detail: PRIMARY KEY constraints cannot be used when partition keys include expressions.
> exec
| CREATE TABLE ex (a int, b int4range) PARTITION BY RANGE (a)
< ok 0 -
> exec
| ALTER TABLE ex ADD EXCLUDE USING gist (b WITH &&)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: EXCLUDE constraint on table "ex" lacks column "a" which is part of the partition key.
> exec
| ALTER TABLE ex ADD EXCLUDE USING btree (a WITH =)
< ok 0 -
> exec
| CREATE TABLE ml (a int, b int, PRIMARY KEY (a)) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE ml1 PARTITION OF ml FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (b)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: PRIMARY KEY constraint on table "ml1" lacks column "b" which is part of the partition key.
> exec
| CREATE TABLE ml2 PARTITION OF ml FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE mu (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE mu1 PARTITION OF mu FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (b)
< ok 0 -
> exec
| CREATE UNIQUE INDEX ON mu (a)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: UNIQUE constraint on table "mu1" lacks column "b" which is part of the partition key.
> exec
| ALTER TABLE mu ADD UNIQUE (a)
< error
| 0A000 unique constraint on partitioned table must include all partitioning columns
| detail: UNIQUE constraint on table "mu1" lacks column "b" which is part of the partition key.
> exec
| CREATE UNIQUE INDEX ON mu (a, b)
< ok 0 -
> exec
| CREATE TABLE mx (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE mx1 (a int, b int) PARTITION BY RANGE (b)
< ok 0 -
> exec
| ALTER TABLE mx ADD PRIMARY KEY (a)
< ok 0 -
> exec
| ALTER TABLE mx ATTACH PARTITION mx1 FOR VALUES FROM (0) TO (10)
< error
| 42804 column "a" in child table "mx1" must be marked NOT NULL
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column e.a integer notnull=false local=true inh=0
< row
: string
| column e.b integer notnull=false local=true inh=0
< row
: string
| column ee.a integer notnull=false local=true inh=0
< row
: string
| column ee.b integer notnull=false local=true inh=0
< row
: string
| column ex.a integer notnull=false local=true inh=0
< row
: string
| column ex.b int4range notnull=false local=true inh=0
< row
: string
| column k.a integer notnull=true local=true inh=0
< row
: string
| column k.b text notnull=false local=true inh=0
< row
: string
| column k2.a integer notnull=false local=true inh=0
< row
: string
| column k2.b text notnull=false local=true inh=0
< row
: string
| column ml.a integer notnull=true local=true inh=0
< row
: string
| column ml.b integer notnull=false local=true inh=0
< row
: string
| column ml2.a integer notnull=true local=false inh=1
< row
: string
| column ml2.b integer notnull=false local=false inh=1
< row
: string
| column mu.a integer notnull=false local=true inh=0
< row
: string
| column mu.b integer notnull=false local=true inh=0
< row
: string
| column mu1.a integer notnull=false local=false inh=1
< row
: string
| column mu1.b integer notnull=false local=false inh=1
< row
: string
| column mx.a integer notnull=true local=true inh=0
< row
: string
| column mx.b integer notnull=false local=true inh=0
< row
: string
| column mx1.a integer notnull=false local=true inh=0
< row
: string
| column mx1.b integer notnull=false local=true inh=0
< row
: string
| column p.a integer notnull=false local=true inh=0
< row
: string
| column p.b integer notnull=false local=true inh=0
< row
: string
| column p.c integer notnull=false local=true inh=0
< row
: string
| constraint ex.ex_a_excl x local=true inh=0
< row
: string
| constraint k.k_pkey p local=true inh=0
< row
: string
| constraint k2.k2_a_key u local=true inh=0
< row
: string
| constraint ml.ml_pkey p local=true inh=0
< row
: string
| constraint ml2.ml2_pkey p local=false inh=1 parent=ml.ml_pkey
< row
: string
| constraint mx.mx_pkey p local=true inh=0
< row
: string
| constraint p.p_a_b_key u local=true inh=0
< row
: string
| index ex.ex_a_excl primary=false unique=false
< row
: string
| index k.k_pkey primary=true unique=true
< row
: string
| index k2.k2_a_key primary=false unique=true
< row
: string
| index ml.ml_pkey primary=true unique=true
< row
: string
| index ml2.ml2_pkey primary=true unique=true parent=ml_pkey
< row
: string
| index mu.mu_a_b_idx primary=false unique=true
< row
: string
| index mu1.mu1_a_b_idx primary=false unique=true parent=mu_a_b_idx
< row
: string
| index mx.mx_pkey primary=true unique=true
< row
: string
| index p.p_a_b_key primary=false unique=true
< row
: string
| index p.p_c_a_idx primary=false unique=true
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE pp (id integer NOT NULL, bucket integer NOT NULL, PRIMARY KEY (id, bucket)) PARTITION BY RANGE (bucket)
< ok 0 -
> exec
| CREATE TABLE pc PARTITION OF pp FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| ALTER TABLE ONLY pc ADD CONSTRAINT pc_pkey PRIMARY KEY (id, bucket)
< error
| 42P16 multiple primary keys for table "pc" are not allowed
> exec
| ALTER TABLE pc ADD CONSTRAINT pc_other PRIMARY KEY (id, bucket)
< error
| 42P16 multiple primary keys for table "pc" are not allowed
> exec
| ALTER TABLE pc ADD UNIQUE (id, bucket)
< ok 0 -
> exec
| CREATE TABLE pd PARTITION OF pp (CONSTRAINT pd_pk PRIMARY KEY (id)) FOR VALUES FROM (10) TO (20)
< error
| 42P16 multiple primary keys for table "pd" are not allowed
> exec
| CREATE TABLE pe PARTITION OF pp (CONSTRAINT pe_u UNIQUE (id, bucket)) FOR VALUES FROM (20) TO (30)
< ok 0 -
> exec
| ALTER TABLE ONLY pc ADD CONSTRAINT pc_pkey2 PRIMARY KEY USING INDEX pc_pkey
< error
| 55000 index "pc_pkey" is already associated with a constraint
| position: 25
> exec
| CREATE UNIQUE INDEX pc_id ON pc (id)
< ok 0 -
> exec
| ALTER TABLE ONLY pc ADD CONSTRAINT pc_id_pkey PRIMARY KEY USING INDEX pc_id
< error
| 42P16 multiple primary keys for table "pc" are not allowed
> exec
| ALTER TABLE ONLY pc ADD CONSTRAINT pc_id_key UNIQUE USING INDEX pc_id
< ok 0 -
> exec
| ALTER TABLE pc DROP CONSTRAINT pc_pkey
< error
| 42P16 cannot drop inherited constraint "pc_pkey" of relation "pc"
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column pc.bucket integer notnull=true local=false inh=1
< row
: string
| column pc.id integer notnull=true local=false inh=1
< row
: string
| column pe.bucket integer notnull=true local=false inh=1
< row
: string
| column pe.id integer notnull=true local=false inh=1
< row
: string
| column pp.bucket integer notnull=true local=true inh=0
< row
: string
| column pp.id integer notnull=true local=true inh=0
< row
: string
| constraint pc.pc_id_bucket_key u local=true inh=0
< row
: string
| constraint pc.pc_id_key u local=true inh=0
< row
: string
| constraint pc.pc_pkey p local=false inh=1 parent=pp.pp_pkey
< row
: string
| constraint pe.pe_pkey p local=false inh=1 parent=pp.pp_pkey
< row
: string
| constraint pe.pe_u u local=true inh=0
< row
: string
| constraint pp.pp_pkey p local=true inh=0
< row
: string
| index pc.pc_id_bucket_key primary=false unique=true
< row
: string
| index pc.pc_id_key primary=false unique=true
< row
: string
| index pc.pc_pkey primary=true unique=true parent=pp_pkey
< row
: string
| index pe.pe_pkey primary=true unique=true parent=pp_pkey
< row
: string
| index pe.pe_u primary=false unique=true
< row
: string
| index pp.pp_pkey primary=true unique=true
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int, c int, PRIMARY KEY (a, b), UNIQUE (a, c)) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE INDEX p_c_idx ON p (c)
< ok 0 -
> exec
| CREATE TABLE c1 (a int, b int, c int, CONSTRAINT c1_own_pk PRIMARY KEY (a, b))
< ok 0 -
> exec
| CREATE UNIQUE INDEX c1_ac ON c1 (a, c)
< ok 0 -
> exec
| CREATE INDEX c1_c ON c1 (c)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION c1 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE c2 (a int, b int NOT NULL, c int, PRIMARY KEY (a))
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION c2 FOR VALUES FROM (10) TO (20)
< error
| 42P16 multiple primary keys for table "c2" are not allowed
> exec
| CREATE TABLE c4 (a int, b int, c int, CONSTRAINT c4_pk PRIMARY KEY (b, a))
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION c4 FOR VALUES FROM (30) TO (40)
< error
| 42P16 multiple primary keys for table "c4" are not allowed
> exec
| CREATE TABLE c5 (a int NOT NULL, b int NOT NULL, c int, CONSTRAINT c5_u UNIQUE (a, b), CONSTRAINT c5_pkey UNIQUE (a, c))
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION c5 FOR VALUES FROM (40) TO (50)
< ok 0 -
> exec
| CREATE TABLE c6 (a int, b int, c int, CONSTRAINT c6_pk PRIMARY KEY (a, b) DEFERRABLE)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION c6 FOR VALUES FROM (50) TO (60)
< ok 0 -
> exec
| CREATE TABLE c7 (a int, b int, c int, CONSTRAINT c7_pk PRIMARY KEY (a, b) INCLUDE (c))
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION c7 FOR VALUES FROM (60) TO (70)
< error
| 42P16 multiple primary keys for table "c7" are not allowed
> exec
| CREATE TABLE c8 (a int, b int, c int, PRIMARY KEY (a, b), EXCLUDE USING btree (a WITH =))
< ok 0 -
> exec
| ALTER TABLE p ADD EXCLUDE USING btree (a WITH =)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION c8 FOR VALUES FROM (70) TO (80)
< ok 0 -
> exec
| ALTER TABLE c1 DROP CONSTRAINT c1_own_pk
< error
| 42P16 cannot drop inherited constraint "c1_own_pk" of relation "c1"
> exec
| ALTER TABLE p DETACH PARTITION c1
< ok 0 -
> exec
| ALTER TABLE c1 DROP CONSTRAINT c1_own_pk
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column c1.a integer notnull=true local=true inh=0
< row
: string
| column c1.b integer notnull=true local=true inh=0
< row
: string
| column c1.c integer notnull=false local=true inh=0
< row
: string
| column c2.a integer notnull=true local=true inh=0
< row
: string
| column c2.b integer notnull=true local=true inh=0
< row
: string
| column c2.c integer notnull=false local=true inh=0
< row
: string
| column c4.a integer notnull=true local=true inh=0
< row
: string
| column c4.b integer notnull=true local=true inh=0
< row
: string
| column c4.c integer notnull=false local=true inh=0
< row
: string
| column c5.a integer notnull=true local=false inh=1
< row
: string
| column c5.b integer notnull=true local=false inh=1
< row
: string
| column c5.c integer notnull=false local=false inh=1
< row
: string
| column c6.a integer notnull=true local=false inh=1
< row
: string
| column c6.b integer notnull=true local=false inh=1
< row
: string
| column c6.c integer notnull=false local=false inh=1
< row
: string
| column c7.a integer notnull=true local=true inh=0
< row
: string
| column c7.b integer notnull=true local=true inh=0
< row
: string
| column c7.c integer notnull=false local=true inh=0
< row
: string
| column c8.a integer notnull=true local=false inh=1
< row
: string
| column c8.b integer notnull=true local=false inh=1
< row
: string
| column c8.c integer notnull=false local=false inh=1
< row
: string
| column p.a integer notnull=true local=true inh=0
< row
: string
| column p.b integer notnull=true local=true inh=0
< row
: string
| column p.c integer notnull=false local=true inh=0
< row
: string
| constraint c1.c1_a_c_key u local=true inh=0
< row
: string
| constraint c1.c1_a_excl x local=true inh=0
< row
: string
| constraint c2.c2_pkey p local=true inh=0
< row
: string
| constraint c4.c4_pk p local=true inh=0
< row
: string
| constraint c5.c5_a_excl x local=false inh=1 parent=p.p_a_excl
< row
: string
| constraint c5.c5_pkey u local=false inh=1 parent=p.p_a_c_key
< row
: string
| constraint c5.c5_pkey1 p local=false inh=1 parent=p.p_pkey
< row
: string
| constraint c5.c5_u u local=true inh=0
< row
: string
| constraint c6.c6_a_c_key u local=false inh=1 parent=p.p_a_c_key
< row
: string
| constraint c6.c6_a_excl x local=false inh=1 parent=p.p_a_excl
< row
: string
| constraint c6.c6_pk p local=false inh=1 parent=p.p_pkey
< row
: string
| constraint c7.c7_pk p local=true inh=0
< row
: string
| constraint c8.c8_a_c_key u local=false inh=1 parent=p.p_a_c_key
< row
: string
| constraint c8.c8_a_excl x local=false inh=1 parent=p.p_a_excl
< row
: string
| constraint c8.c8_pkey p local=false inh=1 parent=p.p_pkey
< row
: string
| constraint p.p_a_c_key u local=true inh=0
< row
: string
| constraint p.p_a_excl x local=true inh=0
< row
: string
| constraint p.p_pkey p local=true inh=0
< row
: string
| index c1.c1_a_c_key primary=false unique=true
< row
: string
| index c1.c1_a_excl primary=false unique=false
< row
: string
| index c1.c1_ac primary=false unique=true
< row
: string
| index c1.c1_c primary=false unique=false
< row
: string
| index c2.c2_pkey primary=true unique=true
< row
: string
| index c4.c4_pk primary=true unique=true
< row
: string
| index c5.c5_a_excl primary=false unique=false parent=p_a_excl
< row
: string
| index c5.c5_c_idx primary=false unique=false parent=p_c_idx
< row
: string
| index c5.c5_pkey primary=false unique=true parent=p_a_c_key
< row
: string
| index c5.c5_pkey1 primary=true unique=true parent=p_pkey
< row
: string
| index c5.c5_u primary=false unique=true
< row
: string
| index c6.c6_a_c_key primary=false unique=true parent=p_a_c_key
< row
: string
| index c6.c6_a_excl primary=false unique=false parent=p_a_excl
< row
: string
| index c6.c6_c_idx primary=false unique=false parent=p_c_idx
< row
: string
| index c6.c6_pk primary=true unique=true parent=p_pkey
< row
: string
| index c7.c7_pk primary=true unique=true
< row
: string
| index c8.c8_a_c_key primary=false unique=true parent=p_a_c_key
< row
: string
| index c8.c8_a_excl primary=false unique=false parent=p_a_excl
< row
: string
| index c8.c8_c_idx primary=false unique=false parent=p_c_idx
< row
: string
| index c8.c8_pkey primary=true unique=true parent=p_pkey
< row
: string
| index p.p_a_c_key primary=false unique=true
< row
: string
| index p.p_a_excl primary=false unique=false
< row
: string
| index p.p_c_idx primary=false unique=false
< row
: string
| index p.p_pkey primary=true unique=true
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int, c int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20)
< ok 0 -
> exec
| CREATE TABLE p3 PARTITION OF p FOR VALUES FROM (20) TO (30)
< ok 0 -
> exec
| CREATE INDEX p1_b ON p1 (b DESC)
< ok 0 -
> exec
| CREATE INDEX p2_b ON p2 (b) WHERE b > 0
< ok 0 -
> exec
| CREATE INDEX ON p (b)
< ok 0 -
> exec
| ALTER TABLE p1 ADD CONSTRAINT p1_u UNIQUE (a, c)
< ok 0 -
> exec
| CREATE UNIQUE INDEX p2_u ON p2 (a, c)
< ok 0 -
> exec
| ALTER TABLE p ADD UNIQUE (a, c)
< ok 0 -
> exec
| ALTER TABLE p1 ADD CONSTRAINT p1_pk PRIMARY KEY (a)
< ok 0 -
> exec
| ALTER TABLE p2 ADD CONSTRAINT p2_uq UNIQUE (a)
< ok 0 -
> exec
| ALTER TABLE p ADD PRIMARY KEY (a)
< ok 0 -
> exec
| CREATE INDEX p3_c ON p3 (c)
< ok 0 -
> exec
| CREATE INDEX p3_c2 ON p3 (c)
< ok 0 -
> exec
| CREATE INDEX pc ON p (c)
< ok 0 -
> exec
| CREATE INDEX p3_ac ON p3 (a, c)
< ok 0 -
> exec
| CREATE INDEX pac ON ONLY p (a, c)
< ok 0 -
> exec
| CREATE TABLE p4 PARTITION OF p FOR VALUES FROM (30) TO (40)
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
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
| column p1.a integer notnull=true local=false inh=1
< row
: string
| column p1.b integer notnull=false local=false inh=1
< row
: string
| column p1.c integer notnull=false local=false inh=1
< row
: string
| column p2.a integer notnull=true local=false inh=1
< row
: string
| column p2.b integer notnull=false local=false inh=1
< row
: string
| column p2.c integer notnull=false local=false inh=1
< row
: string
| column p3.a integer notnull=true local=false inh=1
< row
: string
| column p3.b integer notnull=false local=false inh=1
< row
: string
| column p3.c integer notnull=false local=false inh=1
< row
: string
| column p4.a integer notnull=true local=false inh=1
< row
: string
| column p4.b integer notnull=false local=false inh=1
< row
: string
| column p4.c integer notnull=false local=false inh=1
< row
: string
| constraint p.p_a_c_key u local=true inh=0
< row
: string
| constraint p.p_pkey p local=true inh=0
< row
: string
| constraint p1.p1_pk p local=false inh=1 parent=p.p_pkey
< row
: string
| constraint p1.p1_u u local=false inh=1 parent=p.p_a_c_key
< row
: string
| constraint p2.p2_a_c_key u local=false inh=1 parent=p.p_a_c_key
< row
: string
| constraint p2.p2_uq u local=false inh=1 parent=p.p_pkey
< row
: string
| constraint p3.p3_a_c_key u local=false inh=1 parent=p.p_a_c_key
< row
: string
| constraint p3.p3_pkey p local=false inh=1 parent=p.p_pkey
< row
: string
| constraint p4.p4_a_c_key u local=false inh=1 parent=p.p_a_c_key
< row
: string
| constraint p4.p4_pkey p local=false inh=1 parent=p.p_pkey
< row
: string
| index p.p_a_c_key primary=false unique=true
< row
: string
| index p.p_b_idx primary=false unique=false
< row
: string
| index p.p_pkey primary=true unique=true
< row
: string
| index p.pac primary=false unique=false
< row
: string
| index p.pc primary=false unique=false
< row
: string
| index p1.p1_b primary=false unique=false parent=p_b_idx
< row
: string
| index p1.p1_c_idx primary=false unique=false parent=pc
< row
: string
| index p1.p1_pk primary=true unique=true parent=p_pkey
< row
: string
| index p1.p1_u primary=false unique=true parent=p_a_c_key
< row
: string
| index p2.p2_a_c_key primary=false unique=true parent=p_a_c_key
< row
: string
| index p2.p2_b primary=false unique=false
< row
: string
| index p2.p2_b_idx primary=false unique=false parent=p_b_idx
< row
: string
| index p2.p2_c_idx primary=false unique=false parent=pc
< row
: string
| index p2.p2_u primary=false unique=true
< row
: string
| index p2.p2_uq primary=false unique=true parent=p_pkey
< row
: string
| index p3.p3_a_c_key primary=false unique=true parent=p_a_c_key
< row
: string
| index p3.p3_ac primary=false unique=false
< row
: string
| index p3.p3_b_idx primary=false unique=false parent=p_b_idx
< row
: string
| index p3.p3_c primary=false unique=false parent=pc
< row
: string
| index p3.p3_c2 primary=false unique=false
< row
: string
| index p3.p3_pkey primary=true unique=true parent=p_pkey
< row
: string
| index p4.p4_a_c_idx primary=false unique=false parent=pac
< row
: string
| index p4.p4_a_c_key primary=false unique=true parent=p_a_c_key
< row
: string
| index p4.p4_b_idx primary=false unique=false parent=p_b_idx
< row
: string
| index p4.p4_c_idx primary=false unique=false parent=pc
< row
: string
| index p4.p4_pkey primary=true unique=true parent=p_pkey
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE m (id int, d date, ts timestamp, s text, v varchar(10)) PARTITION BY RANGE (d)
< ok 0 -
> exec
| CREATE TABLE m1 PARTITION OF m FOR VALUES FROM ('2024-01-01') TO ('2025-01-01')
< ok 0 -
> exec
| CREATE INDEX m_d ON ONLY m (id) WHERE d >= '2024-01-01'
< ok 0 -
> exec
| CREATE INDEX m1_d ON m1 (id) WHERE d >= '2024-1-1'
< ok 0 -
> exec
| ALTER INDEX m_d ATTACH PARTITION m1_d
< ok 0 -
> exec
| CREATE INDEX m_ts ON ONLY m (id) WHERE ts >= '2024-01-01 00:00:00'::timestamp without time zone
< ok 0 -
> exec
| CREATE INDEX m1_ts ON m1 (id) WHERE ts >= '2024-01-01'
< ok 0 -
> exec
| ALTER INDEX m_ts ATTACH PARTITION m1_ts
< ok 0 -
> exec
| CREATE INDEX m_v ON ONLY m (d) WHERE v IN ('a', 'b')
< ok 0 -
> exec
| CREATE INDEX m1_v ON m1 (d) WHERE ((v)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[]))
< ok 0 -
> exec
| ALTER INDEX m_v ATTACH PARTITION m1_v
< ok 0 -
> exec
| CREATE INDEX m_sum ON ONLY m (d) WHERE id > 1 + 1
< ok 0 -
> exec
| CREATE INDEX m1_sum ON m1 (d) WHERE id > 2
< ok 0 -
> exec
| ALTER INDEX m_sum ATTACH PARTITION m1_sum
< ok 0 -
> exec
| CREATE INDEX m_i ON ONLY m (d) WHERE id > 1
< ok 0 -
> exec
| CREATE INDEX m1_i ON m1 (d) WHERE id > 3
< ok 0 -
> exec
| ALTER INDEX m_i ATTACH PARTITION m1_i
< error
| 42P17 cannot attach index "m1_i" as a partition of index "m_i"
| detail: The index definitions do not match.
> exec
| CREATE INDEX m_v2 ON ONLY m (d) WHERE v IN ('a', 'c')
< ok 0 -
> exec
| CREATE INDEX m1_v2 ON m1 (d) WHERE v IN ('a', 'b')
< ok 0 -
> exec
| ALTER INDEX m_v2 ATTACH PARTITION m1_v2
< error
| 42P17 cannot attach index "m1_v2" as a partition of index "m_v2"
| detail: The index definitions do not match.
> exec
| CREATE INDEX m_null ON ONLY m (d) WHERE d IS DISTINCT FROM NULL::date
< ok 0 -
> exec
| CREATE INDEX m1_null ON m1 (d) WHERE d IS DISTINCT FROM '2024-01-01'::date
< ok 0 -
> exec
| ALTER INDEX m_null ATTACH PARTITION m1_null
< error
| 42P17 cannot attach index "m1_null" as a partition of index "m_null"
| detail: The index definitions do not match.
> exec
| CREATE INDEX m_c ON ONLY m (d) WHERE s > ('a'::text COLLATE "C")
< ok 0 -
> exec
| CREATE INDEX m1_c ON m1 (d) WHERE s > ('a'::text COLLATE "POSIX")
< ok 0 -
> exec
| ALTER INDEX m_c ATTACH PARTITION m1_c
< error
| 42P17 cannot attach index "m1_c" as a partition of index "m_c"
| detail: The index definitions do not match.
> exec
| CREATE INDEX m1_c2 ON m1 (d) WHERE s > ('b'::text COLLATE "C")
< ok 0 -
> exec
| ALTER INDEX m_c ATTACH PARTITION m1_c2
< error
| 42P17 cannot attach index "m1_c2" as a partition of index "m_c"
| detail: The index definitions do not match.
> exec
| CREATE INDEX m1_c3 ON m1 (d) WHERE s > ('a' COLLATE "C")
< ok 0 -
> exec
| ALTER INDEX m_c ATTACH PARTITION m1_c3
< ok 0 -
> exec
| CREATE INDEX m1_e ON m1 ((d - '2024-1-1'::date))
< ok 0 -
> exec
| CREATE INDEX m_e ON m ((d - '2024-01-01'::date))
< ok 0 -
> exec
| DROP INDEX m1_e
< error
| 2BP01 cannot drop index m1_e because index m_e requires it
| hint: You can drop index m_e instead.
> exec
| CREATE TABLE m2 (id int, d date, ts timestamp, s text, v varchar(10))
< ok 0 -
> exec
| CREATE INDEX m2_v ON m2 (d) WHERE ((v)::text = ANY (ARRAY[('a'::character varying)::text, ('b'::character varying)::text]))
< ok 0 -
> exec
| CREATE INDEX m2_c ON m2 (d) WHERE s > ('a'::text COLLATE "POSIX")
< ok 0 -
> exec
| ALTER TABLE m ATTACH PARTITION m2 FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')
< ok 0 -
> exec
| DROP INDEX m2_v
< error
| 2BP01 cannot drop index m2_v because index m_v requires it
| hint: You can drop index m_v instead.
> exec
| DROP INDEX m2_c
< ok 0 -
> exec
| CREATE TABLE p (k int, ts timestamp, a int, CONSTRAINT p_ts CHECK (ts >= '2024-01-01 00:00:00'::timestamp without time zone), CONSTRAINT p_a CHECK (a > 1)) PARTITION BY RANGE (k)
< ok 0 -
> exec
| CREATE TABLE p1 (k int, ts timestamp, a int, CONSTRAINT p_ts CHECK (ts >= '2024-01-01'), CONSTRAINT p_a CHECK (a > '+01'))
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (1) TO (10)
< ok 0 -
> exec
| CREATE TABLE p2 (k int, ts timestamp, a int, CONSTRAINT p_ts CHECK (ts >= '2024-01-01'), CONSTRAINT p_a CHECK (a > 2))
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION p2 FOR VALUES FROM (10) TO (20)
< error
| 42804 child table "p2" has different definition for check constraint "p_a"
> exec
| CREATE TABLE p3 (k int, ts timestamp, a int, CONSTRAINT p_ts CHECK (ts >= '2024-01-01'), CONSTRAINT p_a CHECK (a > 1 + 0))
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION p3 FOR VALUES FROM (20) TO (30)
< error
| 42804 child table "p3" has different definition for check constraint "p_a"
> exec
| CREATE TABLE q (k int, a int, CONSTRAINT q_a CHECK (int8(a) > 0)) PARTITION BY RANGE (k)
< ok 0 -
> exec
| CREATE TABLE q1 (k int, a int, CONSTRAINT q_a CHECK (a::bigint > 0))
< ok 0 -
> exec
| ALTER TABLE q ATTACH PARTITION q1 FOR VALUES FROM (1) TO (10)
< error
| 42804 child table "q1" has different definition for check constraint "q_a"
> exec
| CREATE TABLE r (k int, status varchar(10), CONSTRAINT r_s CHECK (((status)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[])))) PARTITION BY RANGE (k)
< ok 0 -
> exec
| CREATE TABLE r1 (k int, status varchar(10), CONSTRAINT r_s CHECK (status IN ('a', 'b')))
< ok 0 -
> exec
| ALTER TABLE r ATTACH PARTITION r1 FOR VALUES FROM (1) TO (10)
< error
| 42804 child table "r1" has different definition for check constraint "r_s"
> exec
| CREATE TABLE ip (ts timestamp, CONSTRAINT ip_ts CHECK (ts >= '2024-01-01 00:00:00'::timestamp without time zone))
< ok 0 -
> exec
| CREATE TABLE ic (ts timestamp, CONSTRAINT ip_ts CHECK (ts >= '2024-01-01'))
< ok 0 -
> exec
| ALTER TABLE ic INHERIT ip
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column ic.ts timestamp without time zone notnull=false local=true inh=1
< row
: string
| column ip.ts timestamp without time zone notnull=false local=true inh=0
< row
: string
| column m.d date notnull=false local=true inh=0
< row
: string
| column m.id integer notnull=false local=true inh=0
< row
: string
| column m.s text notnull=false local=true inh=0
< row
: string
| column m.ts timestamp without time zone notnull=false local=true inh=0
< row
: string
| column m.v character varying(10) notnull=false local=true inh=0
< row
: string
| column m1.d date notnull=false local=false inh=1
< row
: string
| column m1.id integer notnull=false local=false inh=1
< row
: string
| column m1.s text notnull=false local=false inh=1
< row
: string
| column m1.ts timestamp without time zone notnull=false local=false inh=1
< row
: string
| column m1.v character varying(10) notnull=false local=false inh=1
< row
: string
| column m2.d date notnull=false local=false inh=1
< row
: string
| column m2.id integer notnull=false local=false inh=1
< row
: string
| column m2.s text notnull=false local=false inh=1
< row
: string
| column m2.ts timestamp without time zone notnull=false local=false inh=1
< row
: string
| column m2.v character varying(10) notnull=false local=false inh=1
< row
: string
| column p.a integer notnull=false local=true inh=0
< row
: string
| column p.k integer notnull=false local=true inh=0
< row
: string
| column p.ts timestamp without time zone notnull=false local=true inh=0
< row
: string
| column p1.a integer notnull=false local=false inh=1
< row
: string
| column p1.k integer notnull=false local=false inh=1
< row
: string
| column p1.ts timestamp without time zone notnull=false local=false inh=1
< row
: string
| column p2.a integer notnull=false local=true inh=0
< row
: string
| column p2.k integer notnull=false local=true inh=0
< row
: string
| column p2.ts timestamp without time zone notnull=false local=true inh=0
< row
: string
| column p3.a integer notnull=false local=true inh=0
< row
: string
| column p3.k integer notnull=false local=true inh=0
< row
: string
| column p3.ts timestamp without time zone notnull=false local=true inh=0
< row
: string
| column q.a integer notnull=false local=true inh=0
< row
: string
| column q.k integer notnull=false local=true inh=0
< row
: string
| column q1.a integer notnull=false local=true inh=0
< row
: string
| column q1.k integer notnull=false local=true inh=0
< row
: string
| column r.k integer notnull=false local=true inh=0
< row
: string
| column r.status character varying(10) notnull=false local=true inh=0
< row
: string
| column r1.k integer notnull=false local=true inh=0
< row
: string
| column r1.status character varying(10) notnull=false local=true inh=0
< row
: string
| index m.m_c primary=false unique=false
< row
: string
| index m.m_d primary=false unique=false
< row
: string
| index m.m_e primary=false unique=false
< row
: string
| index m.m_i primary=false unique=false
< row
: string
| index m.m_null primary=false unique=false
< row
: string
| index m.m_sum primary=false unique=false
< row
: string
| index m.m_ts primary=false unique=false
< row
: string
| index m.m_v primary=false unique=false
< row
: string
| index m.m_v2 primary=false unique=false
< row
: string
| index m1.m1_c primary=false unique=false
< row
: string
| index m1.m1_c2 primary=false unique=false
< row
: string
| index m1.m1_c3 primary=false unique=false parent=m_c
< row
: string
| index m1.m1_d primary=false unique=false parent=m_d
< row
: string
| index m1.m1_e primary=false unique=false parent=m_e
< row
: string
| index m1.m1_i primary=false unique=false
< row
: string
| index m1.m1_null primary=false unique=false
< row
: string
| index m1.m1_sum primary=false unique=false parent=m_sum
< row
: string
| index m1.m1_ts primary=false unique=false parent=m_ts
< row
: string
| index m1.m1_v primary=false unique=false parent=m_v
< row
: string
| index m1.m1_v2 primary=false unique=false
< row
: string
| index m2.m2_d_idx primary=false unique=false parent=m_sum
< row
: string
| index m2.m2_d_idx1 primary=false unique=false parent=m_i
< row
: string
| index m2.m2_d_idx2 primary=false unique=false parent=m_v2
< row
: string
| index m2.m2_d_idx3 primary=false unique=false parent=m_null
< row
: string
| index m2.m2_d_idx4 primary=false unique=false parent=m_c
< row
: string
| index m2.m2_expr_idx primary=false unique=false parent=m_e
< row
: string
| index m2.m2_id_idx primary=false unique=false parent=m_d
< row
: string
| index m2.m2_id_idx1 primary=false unique=false parent=m_ts
< row
: string
| index m2.m2_v primary=false unique=false parent=m_v
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE q PARTITION OF p FOR VALUES FROM (0) TO (100) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE q1 PARTITION OF q FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE q2 PARTITION OF q FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE q21 PARTITION OF q2 FOR VALUES FROM (10) TO (15)
< ok 0 -
> exec
| ALTER TABLE q ADD UNIQUE (a)
< ok 0 -
> exec
| ALTER TABLE p ADD PRIMARY KEY (a)
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column p.a integer notnull=true local=true inh=0
< row
: string
| column p.b integer notnull=false local=true inh=0
< row
: string
| column q.a integer notnull=true local=false inh=1
< row
: string
| column q.b integer notnull=false local=false inh=1
< row
: string
| column q1.a integer notnull=true local=false inh=1
< row
: string
| column q1.b integer notnull=false local=false inh=1
< row
: string
| column q2.a integer notnull=true local=false inh=1
< row
: string
| column q2.b integer notnull=false local=false inh=1
< row
: string
| column q21.a integer notnull=true local=false inh=1
< row
: string
| column q21.b integer notnull=false local=false inh=1
< row
: string
| constraint p.p_pkey p local=true inh=0
< row
: string
| constraint q.q_a_key u local=false inh=1 parent=p.p_pkey
< row
: string
| constraint q1.q1_a_key u local=false inh=1 parent=q.q_a_key
< row
: string
| constraint q2.q2_a_key u local=false inh=1 parent=q.q_a_key
< row
: string
| constraint q21.q21_a_key u local=false inh=1 parent=q2.q2_a_key
< row
: string
| index p.p_pkey primary=true unique=true
< row
: string
| index q.q_a_key primary=false unique=true parent=p_pkey
< row
: string
| index q1.q1_a_key primary=false unique=true parent=q_a_key
< row
: string
| index q2.q2_a_key primary=false unique=true parent=q_a_key
< row
: string
| index q21.q21_a_key primary=false unique=true parent=q2_a_key
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE SCHEMA s1
< ok 0 -
> exec
| CREATE SCHEMA s2
< ok 0 -
> exec
| CREATE FUNCTION s1.f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT $1'
< ok 0 -
> exec
| CREATE FUNCTION s2.f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT $1 + 1'
< ok 0 -
> exec
| CREATE TABLE p (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE p1 (a int, b int)
< ok 0 -
> exec
| CREATE TABLE p2 (a int, b int)
< ok 0 -
> exec
| SET search_path = s2, public; CREATE INDEX p1_f ON public.p1 (f(b)); CREATE INDEX p2_w ON public.p2 (b) WHERE f(b) > 0
< ok 0 -
> exec
| SET search_path = s1, public; CREATE INDEX p1_g ON public.p1 (f(b)); CREATE INDEX p_f ON public.p (f(b)); CREATE INDEX p_w ON public.p (b) WHERE f(b) > 0
< ok 0 -
> exec
| RESET search_path
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION p2 FOR VALUES FROM (10) TO (20)
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column p.a integer notnull=false local=true inh=0
< row
: string
| column p.b integer notnull=false local=true inh=0
< row
: string
| column p1.a integer notnull=false local=false inh=1
< row
: string
| column p1.b integer notnull=false local=false inh=1
< row
: string
| column p2.a integer notnull=false local=false inh=1
< row
: string
| column p2.b integer notnull=false local=false inh=1
< row
: string
| index p.p_f primary=false unique=false
< row
: string
| index p.p_w primary=false unique=false
< row
: string
| index p1.p1_b_idx primary=false unique=false parent=p_w
< row
: string
| index p1.p1_f primary=false unique=false
< row
: string
| index p1.p1_g primary=false unique=false parent=p_f
< row
: string
| index p2.p2_b_idx primary=false unique=false parent=p_w
< row
: string
| index p2.p2_f_idx primary=false unique=false parent=p_f
< row
: string
| index p2.p2_w primary=false unique=false
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 -
> exec
| CREATE TABLE p (a int, b int, c int, PRIMARY KEY (a), CONSTRAINT p_fk FOREIGN KEY (b) REFERENCES r) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE INDEX p_c ON p (c)
< ok 0 -
> exec
| CREATE TABLE q (a int NOT NULL, b int, c int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE q1 PARTITION OF q FOR VALUES FROM (0) TO (5)
< ok 0 -
> exec
| CREATE TABLE q2 (a int NOT NULL, b int, c int, CONSTRAINT q2_fk FOREIGN KEY (b) REFERENCES r)
< ok 0 -
> exec
| CREATE INDEX q2_c ON q2 (c)
< ok 0 -
> exec
| ALTER TABLE q ATTACH PARTITION q2 FOR VALUES FROM (5) TO (10)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION q FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20)
< ok 0 -
> exec
| ALTER TABLE p DETACH PARTITION p2
< ok 0 -
> exec
| ALTER TABLE p2 DROP CONSTRAINT p_fk
< ok 0 -
> exec
| ALTER TABLE p2 DROP CONSTRAINT p2_pkey
< ok 0 -
> exec
| ALTER TABLE q1 DROP CONSTRAINT p_fk
< error
| 42P16 cannot drop inherited constraint "p_fk" of relation "q1"
> exec
| ALTER TABLE p DETACH PARTITION q
< ok 0 -
> exec
| ALTER TABLE q1 DROP CONSTRAINT p_fk
< error
| 42P16 cannot drop inherited constraint "p_fk" of relation "q1"
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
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
| column q.a integer notnull=true local=true inh=0
< row
: string
| column q.b integer notnull=false local=true inh=0
< row
: string
| column q.c integer notnull=false local=true inh=0
< row
: string
| column q1.a integer notnull=true local=false inh=1
< row
: string
| column q1.b integer notnull=false local=false inh=1
< row
: string
| column q1.c integer notnull=false local=false inh=1
< row
: string
| column q2.a integer notnull=true local=false inh=1
< row
: string
| column q2.b integer notnull=false local=false inh=1
< row
: string
| column q2.c integer notnull=false local=false inh=1
< row
: string
| column r.id integer notnull=true local=true inh=0
< row
: string
| constraint p.p_fk f local=true inh=0 references=r valid=true
< row
: string
| constraint p.p_pkey p local=true inh=0
< row
: string
| constraint q.p_fk f local=true inh=0 references=r valid=true
< row
: string
| constraint q.q_pkey p local=true inh=0
< row
: string
| constraint q1.p_fk f local=false inh=1 parent=q.p_fk references=r valid=true
< row
: string
| constraint q1.q1_pkey p local=false inh=1 parent=q.q_pkey
< row
: string
| constraint q2.q2_fk f local=false inh=1 parent=q.p_fk references=r valid=true
< row
: string
| constraint q2.q2_pkey p local=false inh=1 parent=q.q_pkey
< row
: string
| constraint r.r_pkey p local=true inh=0
< row
: string
| index p.p_c primary=false unique=false
< row
: string
| index p.p_pkey primary=true unique=true
< row
: string
| index p2.p2_c_idx primary=false unique=false
< row
: string
| index q.q_c_idx primary=false unique=false
< row
: string
| index q.q_pkey primary=true unique=true
< row
: string
| index q1.q1_c_idx primary=false unique=false parent=q_c_idx
< row
: string
| index q1.q1_pkey primary=true unique=true parent=q_pkey
< row
: string
| index q2.q2_c primary=false unique=false parent=q_c_idx
< row
: string
| index q2.q2_pkey primary=true unique=true parent=q_pkey
< row
: string
| index r.r_pkey primary=true unique=true
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE r (id int PRIMARY KEY, k int UNIQUE)
< ok 0 -
> exec
| CREATE TABLE f (a int, b int, CONSTRAINT f_fk FOREIGN KEY (b) REFERENCES r (id)) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE f1 PARTITION OF f FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| ALTER TABLE f ADD CONSTRAINT f_fk2 FOREIGN KEY (b) REFERENCES r (k)
< ok 0 -
> exec
| ALTER TABLE f ADD FOREIGN KEY (a) REFERENCES r (id)
< ok 0 -
> exec
| CREATE TABLE f2 (a int, b int, CONSTRAINT f_fk FOREIGN KEY (a) REFERENCES r (id))
< ok 0 -
> exec
| ALTER TABLE f ATTACH PARTITION f2 FOR VALUES FROM (10) TO (20)
< ok 0 -
> exec
| CREATE TABLE f3 (a int, b int, CONSTRAINT own_fk FOREIGN KEY (b) REFERENCES r (id))
< ok 0 -
> exec
| ALTER TABLE f ATTACH PARTITION f3 FOR VALUES FROM (20) TO (30)
< ok 0 -
> exec
| CREATE TABLE f4 PARTITION OF f FOR VALUES FROM (30) TO (40) PARTITION BY RANGE (b)
< ok 0 -
> exec
| CREATE TABLE f41 PARTITION OF f4 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE f5 PARTITION OF f (CONSTRAINT f_fk FOREIGN KEY (b) REFERENCES r (id)) FOR VALUES FROM (40) TO (50)
< error
| 42710 constraint "f_fk" for relation "f5" already exists
> exec
| ALTER TABLE f1 DROP CONSTRAINT f_fk
< error
| 42P16 cannot drop inherited constraint "f_fk" of relation "f1"
> exec
| ALTER TABLE f1 RENAME CONSTRAINT f_fk TO zz
< ok 0 -
> exec
| CREATE TABLE h (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE h1 PARTITION OF h FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE h2 PARTITION OF h FOR VALUES FROM (10) TO (20)
< ok 0 -
> exec
| ALTER TABLE h1 ADD CONSTRAINT h_fk CHECK (a > 0)
< ok 0 -
> exec
| ALTER TABLE h2 ADD CONSTRAINT h2_fk FOREIGN KEY (b) REFERENCES r (id)
< ok 0 -
> exec
| ALTER TABLE h ADD CONSTRAINT h_fk FOREIGN KEY (b) REFERENCES r (id)
< ok 0 -
> exec
| ALTER TABLE h1 RENAME CONSTRAINT h_fk_1 TO h1_fk
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column f.a integer notnull=false local=true inh=0
< row
: string
| column f.b integer notnull=false local=true inh=0
< row
: string
| column f1.a integer notnull=false local=false inh=1
< row
: string
| column f1.b integer notnull=false local=false inh=1
< row
: string
| column f2.a integer notnull=false local=false inh=1
< row
: string
| column f2.b integer notnull=false local=false inh=1
< row
: string
| column f3.a integer notnull=false local=false inh=1
< row
: string
| column f3.b integer notnull=false local=false inh=1
< row
: string
| column f4.a integer notnull=false local=false inh=1
< row
: string
| column f4.b integer notnull=false local=false inh=1
< row
: string
| column f41.a integer notnull=false local=false inh=1
< row
: string
| column f41.b integer notnull=false local=false inh=1
< row
: string
| column h.a integer notnull=false local=true inh=0
< row
: string
| column h.b integer notnull=false local=true inh=0
< row
: string
| column h1.a integer notnull=false local=false inh=1
< row
: string
| column h1.b integer notnull=false local=false inh=1
< row
: string
| column h2.a integer notnull=false local=false inh=1
< row
: string
| column h2.b integer notnull=false local=false inh=1
< row
: string
| column r.id integer notnull=true local=true inh=0
< row
: string
| column r.k integer notnull=false local=true inh=0
< row
: string
| constraint f.f_a_fkey f local=true inh=0 references=r valid=true
< row
: string
| constraint f.f_fk f local=true inh=0 references=r valid=true
< row
: string
| constraint f.f_fk2 f local=true inh=0 references=r valid=true
< row
: string
| constraint f1.f_a_fkey f local=false inh=1 parent=f.f_a_fkey references=r valid=true
< row
: string
| constraint f1.f_fk2 f local=false inh=1 parent=f.f_fk2 references=r valid=true
< row
: string
| constraint f1.zz f local=false inh=1 parent=f.f_fk references=r valid=true
< row
: string
| constraint f2.f_fk f local=false inh=1 parent=f.f_a_fkey references=r valid=true
< row
: string
| constraint f2.f_fk2 f local=false inh=1 parent=f.f_fk2 references=r valid=true
< row
: string
| constraint f2.f_fk_1 f local=false inh=1 parent=f.f_fk references=r valid=true
< row
: string
| constraint f3.f_a_fkey f local=false inh=1 parent=f.f_a_fkey references=r valid=true
< row
: string
| constraint f3.f_fk2 f local=false inh=1 parent=f.f_fk2 references=r valid=true
< row
: string
| constraint f3.own_fk f local=false inh=1 parent=f.f_fk references=r valid=true
< row
: string
| constraint f4.f_a_fkey f local=false inh=1 parent=f.f_a_fkey references=r valid=true
< row
: string
| constraint f4.f_fk f local=false inh=1 parent=f.f_fk references=r valid=true
< row
: string
| constraint f4.f_fk2 f local=false inh=1 parent=f.f_fk2 references=r valid=true
< row
: string
| constraint f41.f_a_fkey f local=false inh=1 parent=f4.f_a_fkey references=r valid=true
< row
: string
| constraint f41.f_fk f local=false inh=1 parent=f4.f_fk references=r valid=true
< row
: string
| constraint f41.f_fk2 f local=false inh=1 parent=f4.f_fk2 references=r valid=true
< row
: string
| constraint h.h_fk f local=true inh=0 references=r valid=true
< row
: string
| constraint h1.h1_fk f local=false inh=1 parent=h.h_fk references=r valid=true
< row
: string
| constraint h2.h2_fk f local=false inh=1 parent=h.h_fk references=r valid=true
< row
: string
| constraint r.r_k_key u local=true inh=0
< row
: string
| constraint r.r_pkey p local=true inh=0
< row
: string
| index r.r_k_key primary=false unique=true
< row
: string
| index r.r_pkey primary=true unique=true
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE r (id int PRIMARY KEY, k int UNIQUE)
< ok 0 -
> exec
| CREATE TABLE f (a int, b int, CONSTRAINT f_fk FOREIGN KEY (b) REFERENCES r (id)) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE f1 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE f1 ADD CONSTRAINT f1_fk FOREIGN KEY (b) REFERENCES r (id) NOT VALID
< ok 0 -
> exec
| ALTER TABLE f ATTACH PARTITION f1 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE f2 (a int, b int, CONSTRAINT f2_fk FOREIGN KEY (b) REFERENCES r (id) NOT ENFORCED)
< ok 0 -
> exec
| ALTER TABLE f ATTACH PARTITION f2 FOR VALUES FROM (10) TO (20)
< error
| 42P17 constraint "f_fk" enforceability conflicts with constraint "f2_fk" on relation "f2"
> exec
| CREATE TABLE f3 (a int, b int, CONSTRAINT f3_fk FOREIGN KEY (b) REFERENCES r (id) ON DELETE CASCADE)
< ok 0 -
> exec
| ALTER TABLE f ATTACH PARTITION f3 FOR VALUES FROM (20) TO (30)
< ok 0 -
> exec
| CREATE TABLE f4 (a int, b int, CONSTRAINT f4_fk FOREIGN KEY (b) REFERENCES r (id) DEFERRABLE)
< ok 0 -
> exec
| ALTER TABLE f ATTACH PARTITION f4 FOR VALUES FROM (30) TO (40)
< ok 0 -
> exec
| CREATE TABLE f5 (a int, b int, CONSTRAINT f_fk CHECK (b > 0))
< ok 0 -
> exec
| ALTER TABLE f ATTACH PARTITION f5 FOR VALUES FROM (40) TO (50)
< ok 0 -
> exec
| CREATE TABLE g (a int PRIMARY KEY, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE g1 (a int PRIMARY KEY, b int)
< ok 0 -
> exec
| ALTER TABLE g ADD CONSTRAINT g_self FOREIGN KEY (b) REFERENCES g1 (a)
< ok 0 -
> exec
| ALTER TABLE g ATTACH PARTITION g1 FOR VALUES FROM (0) TO (10)
< error
| 0A000 cannot attach table "g1" as a partition because it is referenced by foreign key "g_self"
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column f.a integer notnull=false local=true inh=0
< row
: string
| column f.b integer notnull=false local=true inh=0
< row
: string
| column f1.a integer notnull=false local=false inh=1
< row
: string
| column f1.b integer notnull=false local=false inh=1
< row
: string
| column f2.a integer notnull=false local=true inh=0
< row
: string
| column f2.b integer notnull=false local=true inh=0
< row
: string
| column f3.a integer notnull=false local=false inh=1
< row
: string
| column f3.b integer notnull=false local=false inh=1
< row
: string
| column f4.a integer notnull=false local=false inh=1
< row
: string
| column f4.b integer notnull=false local=false inh=1
< row
: string
| column f5.a integer notnull=false local=false inh=1
< row
: string
| column f5.b integer notnull=false local=false inh=1
< row
: string
| column g.a integer notnull=true local=true inh=0
< row
: string
| column g.b integer notnull=false local=true inh=0
< row
: string
| column g1.a integer notnull=true local=true inh=0
< row
: string
| column g1.b integer notnull=false local=true inh=0
< row
: string
| column r.id integer notnull=true local=true inh=0
< row
: string
| column r.k integer notnull=false local=true inh=0
< row
: string
| constraint f.f_fk f local=true inh=0 references=r valid=true
< row
: string
| constraint f1.f1_fk f local=false inh=1 parent=f.f_fk references=r valid=true
< row
: string
| constraint f2.f2_fk f local=true inh=0 references=r valid=false
< row
: string
| constraint f3.f3_fk f local=true inh=0 references=r valid=true
< row
: string
| constraint f3.f_fk f local=false inh=1 parent=f.f_fk references=r valid=true
< row
: string
| constraint f4.f4_fk f local=true inh=0 references=r valid=true
< row
: string
| constraint f4.f_fk f local=false inh=1 parent=f.f_fk references=r valid=true
< row
: string
| constraint f5.f_fk_1 f local=false inh=1 parent=f.f_fk references=r valid=true
< row
: string
| constraint g.g_pkey p local=true inh=0
< row
: string
| constraint g.g_self f local=true inh=0 references=g1 valid=true
< row
: string
| constraint g1.g1_pkey p local=true inh=0
< row
: string
| constraint r.r_k_key u local=true inh=0
< row
: string
| constraint r.r_pkey p local=true inh=0
< row
: string
| index g.g_pkey primary=true unique=true
< row
: string
| index g1.g1_pkey primary=true unique=true
< row
: string
| index r.r_k_key primary=false unique=true
< row
: string
| index r.r_pkey primary=true unique=true
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 -
> exec
| CREATE TABLE f (a int, b int REFERENCES r) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE f1 PARTITION OF f FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE f2 PARTITION OF f FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (b)
< ok 0 -
> exec
| CREATE TABLE f21 PARTITION OF f2 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| TRUNCATE r, f
< ok 0 -
> exec
| TRUNCATE f, r
< ok 0 -
> exec
| TRUNCATE ONLY r, f
< ok 0 -
> exec
| TRUNCATE r
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "f" references "r".
| hint: Truncate table "f" at the same time, or use TRUNCATE ... CASCADE.
> exec
| TRUNCATE r, f1, f2
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "f" references "r".
| hint: Truncate table "f" at the same time, or use TRUNCATE ... CASCADE.
> exec
| TRUNCATE r, f1, f21
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "f" references "r".
| hint: Truncate table "f" at the same time, or use TRUNCATE ... CASCADE.
> exec
| TRUNCATE r CASCADE
< ok 0 -
> exec
| CREATE TABLE rp (id int PRIMARY KEY) PARTITION BY RANGE (id)
< ok 0 -
> exec
| CREATE TABLE rp1 PARTITION OF rp FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE rp2 PARTITION OF rp FOR VALUES FROM (10) TO (20)
< ok 0 -
> exec
| CREATE TABLE t (x int REFERENCES rp)
< ok 0 -
> exec
| TRUNCATE rp1
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "t" references "rp1".
| hint: Truncate table "t" at the same time, or use TRUNCATE ... CASCADE.
> exec
| TRUNCATE rp1, t
< ok 0 -
> exec
| TRUNCATE rp, t
< ok 0 -
> exec
| TRUNCATE rp
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "t" references "rp".
| hint: Truncate table "t" at the same time, or use TRUNCATE ... CASCADE.
> exec
| CREATE TABLE tp (x int REFERENCES rp) PARTITION BY RANGE (x)
< ok 0 -
> exec
| CREATE TABLE tp1 PARTITION OF tp FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| TRUNCATE rp2, tp1, t
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "tp" references "rp2".
| hint: Truncate table "tp" at the same time, or use TRUNCATE ... CASCADE.
> exec
| TRUNCATE rp2, tp, t
< ok 0 -
> exec
| CREATE TABLE ih (id int PRIMARY KEY)
< ok 0 -
> exec
| CREATE TABLE ihc (id int PRIMARY KEY) INHERITS (ih)
< ok 0 -
> exec
| CREATE TABLE ihr (x int REFERENCES ihc)
< ok 0 -
> exec
| TRUNCATE ONLY ih
< ok 0 -
> exec
| TRUNCATE ih
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "ihr" references "ihc".
| hint: Truncate table "ihr" at the same time, or use TRUNCATE ... CASCADE.
> exec
| CREATE TABLE ip (id int PRIMARY KEY)
< ok 0 -
> exec
| CREATE TABLE ipc (id int PRIMARY KEY) INHERITS (ip)
< ok 0 -
> exec
| CREATE TABLE ipr (x int REFERENCES ip)
< ok 0 -
> exec
| TRUNCATE ipc
< ok 0 -
> exec
| TRUNCATE ONLY ip
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "ipr" references "ip".
| hint: Truncate table "ipr" at the same time, or use TRUNCATE ... CASCADE.
> exec
| TRUNCATE ip, ipr
< ok 0 -
> exec
| CREATE TABLE rq (id int PRIMARY KEY) PARTITION BY RANGE (id)
< ok 0 -
> exec
| CREATE TABLE rq1 PARTITION OF rq FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (id)
< ok 0 -
> exec
| CREATE TABLE rq11 PARTITION OF rq1 FOR VALUES FROM (0) TO (5)
< ok 0 -
> exec
| CREATE TABLE rqr (x int REFERENCES rq)
< ok 0 -
> exec
| TRUNCATE rq11
< error
| 0A000 cannot truncate a table referenced in a foreign key constraint
| detail: Table "rqr" references "rq11".
| hint: Truncate table "rqr" at the same time, or use TRUNCATE ... CASCADE.
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column f.a integer notnull=false local=true inh=0
< row
: string
| column f.b integer notnull=false local=true inh=0
< row
: string
| column f1.a integer notnull=false local=false inh=1
< row
: string
| column f1.b integer notnull=false local=false inh=1
< row
: string
| column f2.a integer notnull=false local=false inh=1
< row
: string
| column f2.b integer notnull=false local=false inh=1
< row
: string
| column f21.a integer notnull=false local=false inh=1
< row
: string
| column f21.b integer notnull=false local=false inh=1
< row
: string
| column ih.id integer notnull=true local=true inh=0
< row
: string
| column ihc.id integer notnull=true local=true inh=1
< row
: string
| column ihr.x integer notnull=false local=true inh=0
< row
: string
| column ip.id integer notnull=true local=true inh=0
< row
: string
| column ipc.id integer notnull=true local=true inh=1
< row
: string
| column ipr.x integer notnull=false local=true inh=0
< row
: string
| column r.id integer notnull=true local=true inh=0
< row
: string
| column rp.id integer notnull=true local=true inh=0
< row
: string
| column rp1.id integer notnull=true local=false inh=1
< row
: string
| column rp2.id integer notnull=true local=false inh=1
< row
: string
| column rq.id integer notnull=true local=true inh=0
< row
: string
| column rq1.id integer notnull=true local=false inh=1
< row
: string
| column rq11.id integer notnull=true local=false inh=1
< row
: string
| column rqr.x integer notnull=false local=true inh=0
< row
: string
| column t.x integer notnull=false local=true inh=0
< row
: string
| column tp.x integer notnull=false local=true inh=0
< row
: string
| column tp1.x integer notnull=false local=false inh=1
< row
: string
| constraint f.f_b_fkey f local=true inh=0 references=r valid=true
< row
: string
| constraint f1.f_b_fkey f local=false inh=1 parent=f.f_b_fkey references=r valid=true
< row
: string
| constraint f2.f_b_fkey f local=false inh=1 parent=f.f_b_fkey references=r valid=true
< row
: string
| constraint f21.f_b_fkey f local=false inh=1 parent=f2.f_b_fkey references=r valid=true
< row
: string
| constraint ih.ih_pkey p local=true inh=0
< row
: string
| constraint ihc.ihc_pkey p local=true inh=0
< row
: string
| constraint ihr.ihr_x_fkey f local=true inh=0 references=ihc valid=true
< row
: string
| constraint ip.ip_pkey p local=true inh=0
< row
: string
| constraint ipc.ipc_pkey p local=true inh=0
< row
: string
| constraint ipr.ipr_x_fkey f local=true inh=0 references=ip valid=true
< row
: string
| constraint r.r_pkey p local=true inh=0
< row
: string
| constraint rp.rp_pkey p local=true inh=0
< row
: string
| constraint rp1.rp1_pkey p local=false inh=1 parent=rp.rp_pkey
< row
: string
| constraint rp2.rp2_pkey p local=false inh=1 parent=rp.rp_pkey
< row
: string
| constraint rq.rq_pkey p local=true inh=0
< row
: string
| constraint rq1.rq1_pkey p local=false inh=1 parent=rq.rq_pkey
< row
: string
| constraint rq11.rq11_pkey p local=false inh=1 parent=rq1.rq1_pkey
< row
: string
| constraint rqr.rqr_x_fkey f local=true inh=0 references=rq valid=true
< row
: string
| constraint t.t_x_fkey f local=true inh=0 references=rp valid=true
< row
: string
| constraint tp.tp_x_fkey f local=true inh=0 references=rp valid=true
< row
: string
| constraint tp1.tp_x_fkey f local=false inh=1 parent=tp.tp_x_fkey references=rp valid=true
< row
: string
| index ih.ih_pkey primary=true unique=true
< row
: string
| index ihc.ihc_pkey primary=true unique=true
< row
: string
| index ip.ip_pkey primary=true unique=true
< row
: string
| index ipc.ipc_pkey primary=true unique=true
< row
: string
| index r.r_pkey primary=true unique=true
< row
: string
| index rp.rp_pkey primary=true unique=true
< row
: string
| index rp1.rp1_pkey primary=true unique=true parent=rp_pkey
< row
: string
| index rp2.rp2_pkey primary=true unique=true parent=rp_pkey
< row
: string
| index rq.rq_pkey primary=true unique=true
< row
: string
| index rq1.rq1_pkey primary=true unique=true parent=rq_pkey
< row
: string
| index rq11.rq11_pkey primary=true unique=true parent=rq1_pkey
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE SCHEMA s1
< ok 0 -
> exec
| CREATE SCHEMA s2
< ok 0 -
> exec
| CREATE COLLATION s1.c FROM "C"
< ok 0 -
> exec
| CREATE COLLATION s2.c FROM "C"
< ok 0 -
> exec
| CREATE TABLE p (a int, b text) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE INDEX p_b ON p (b COLLATE s1.c)
< ok 0 -
> exec
| CREATE TABLE p1 (a int, b text)
< ok 0 -
> exec
| CREATE INDEX p1_b ON p1 (b COLLATE s2.c)
< ok 0 -
> exec
| CREATE INDEX p1_b2 ON p1 (b COLLATE s1.c)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE q (a int, b text COLLATE s1.c) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE q1 PARTITION OF q FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE q2 PARTITION OF q FOR VALUES FROM (10) TO (20)
< ok 0 -
> exec
| CREATE INDEX q1_b ON q1 (b COLLATE s2.c)
< ok 0 -
> exec
| CREATE INDEX q2_b ON q2 (b)
< ok 0 -
> exec
| CREATE INDEX q_b ON q (b COLLATE s1.c)
< ok 0 -
> exec
| CREATE INDEX q1_bc ON q1 (b COLLATE "C")
< ok 0 -
> exec
| CREATE INDEX q_bc ON q (b COLLATE "C")
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column p.a integer notnull=false local=true inh=0
< row
: string
| column p.b text notnull=false local=true inh=0
< row
: string
| column p1.a integer notnull=false local=false inh=1
< row
: string
| column p1.b text notnull=false local=false inh=1
< row
: string
| column q.a integer notnull=false local=true inh=0
< row
: string
| column q.b text notnull=false local=true inh=0 collate=c
< row
: string
| column q1.a integer notnull=false local=false inh=1
< row
: string
| column q1.b text notnull=false local=false inh=1 collate=c
< row
: string
| column q2.a integer notnull=false local=false inh=1
< row
: string
| column q2.b text notnull=false local=false inh=1 collate=c
< row
: string
| index p.p_b primary=false unique=false
< row
: string
| index p1.p1_b primary=false unique=false
< row
: string
| index p1.p1_b2 primary=false unique=false parent=p_b
< row
: string
| index q.q_b primary=false unique=false
< row
: string
| index q.q_bc primary=false unique=false
< row
: string
| index q1.q1_b primary=false unique=false
< row
: string
| index q1.q1_b_idx primary=false unique=false parent=q_b
< row
: string
| index q1.q1_bc primary=false unique=false parent=q_bc
< row
: string
| index q2.q2_b primary=false unique=false parent=q_b
< row
: string
| index q2.q2_b_idx primary=false unique=false parent=q_bc
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE x1 (a int, b int, z int)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION x1 FOR VALUES FROM (0) TO (10)
< error
| 42804 table "x1" contains column "z" not found in parent "p"
| detail: The new partition may contain only the columns present in parent.
> exec
| CREATE TABLE x2 (a int, b bigint)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION x2 FOR VALUES FROM (0) TO (10)
< error
| 42804 child table "x2" has different type for column "b"
> exec
| CREATE TABLE x3 (a int)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION x3 FOR VALUES FROM (0) TO (10)
< error
| 42804 child table is missing column "b"
> exec
| CREATE TABLE x4 (b int, a int)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION x4 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE x5 (a int GENERATED ALWAYS AS IDENTITY, b int)
< ok 0 -
> exec
| ALTER TABLE p ATTACH PARTITION x5 FOR VALUES FROM (10) TO (20)
< error
| 55000 table "x5" being attached contains an identity column "a"
| detail: The new partition may not contain an identity column.
> exec
| CREATE TABLE nn (a int NOT NULL, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE nn1 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE nn ATTACH PARTITION nn1 FOR VALUES FROM (0) TO (10)
< error
| 42804 column "a" in child table "nn1" must be marked NOT NULL
> exec
| CREATE TABLE nn2 (a int NOT NULL, b int)
< ok 0 -
> exec
| ALTER TABLE nn ATTACH PARTITION nn2 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE pk (a int PRIMARY KEY, b int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE pk1 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE pk ATTACH PARTITION pk1 FOR VALUES FROM (0) TO (10)
< error
| 42804 column "a" in child table "pk1" must be marked NOT NULL
> exec
| CREATE TABLE co (a int, b text COLLATE "C") PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE co1 (a int, b text)
< ok 0 -
> exec
| ALTER TABLE co ATTACH PARTITION co1 FOR VALUES FROM (0) TO (10)
< error
| 42P21 child table "co1" has different collation for column "b"
> exec
| CREATE TABLE ge (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE ge1 (a int, b int)
< ok 0 -
> exec
| ALTER TABLE ge ATTACH PARTITION ge1 FOR VALUES FROM (0) TO (10)
< error
| 42804 column "b" in child table must be a generated column
> exec
| CREATE TABLE ge2 (a int, b int GENERATED ALWAYS AS (a + 2) STORED)
< ok 0 -
> exec
| ALTER TABLE ge ATTACH PARTITION ge2 FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE ip (a int NOT NULL, b int)
< ok 0 -
> exec
| CREATE TABLE ic (a int, b int, c int)
< ok 0 -
> exec
| ALTER TABLE ic INHERIT ip
< error
| 42804 column "a" in child table "ic" must be marked NOT NULL
> exec
| CREATE TABLE ic2 (b int)
< ok 0 -
> exec
| ALTER TABLE ic2 INHERIT ip
< error
| 42804 child table is missing column "a"
> exec
| CREATE TABLE ic3 (a int NOT NULL, b bigint)
< ok 0 -
> exec
| ALTER TABLE ic3 INHERIT ip
< error
| 42804 child table "ic3" has different type for column "b"
> exec
| CREATE TABLE ic4 (a int NOT NULL, b int, c int)
< ok 0 -
> exec
| ALTER TABLE ic4 INHERIT ip
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column co.a integer notnull=false local=true inh=0
< row
: string
| column co.b text notnull=false local=true inh=0 collate=C
< row
: string
| column co1.a integer notnull=false local=true inh=0
< row
: string
| column co1.b text notnull=false local=true inh=0
< row
: string
| column ge.a integer notnull=false local=true inh=0
< row
: string
| column ge.b integer notnull=false local=true inh=0 generated=(a + 1)
< row
: string
| column ge1.a integer notnull=false local=true inh=0
< row
: string
| column ge1.b integer notnull=false local=true inh=0
< row
: string
| column ge2.a integer notnull=false local=false inh=1
< row
: string
| column ge2.b integer notnull=false local=false inh=1 generated=(a + 2)
< row
: string
| column ic.a integer notnull=false local=true inh=0
< row
: string
| column ic.b integer notnull=false local=true inh=0
< row
: string
| column ic.c integer notnull=false local=true inh=0
< row
: string
| column ic2.b integer notnull=false local=true inh=0
< row
: string
| column ic3.a integer notnull=true local=true inh=0
< row
: string
| column ic3.b bigint notnull=false local=true inh=0
< row
: string
| column ic4.a integer notnull=true local=true inh=1
< row
: string
| column ic4.b integer notnull=false local=true inh=1
< row
: string
| column ic4.c integer notnull=false local=true inh=0
< row
: string
| column ip.a integer notnull=true local=true inh=0
< row
: string
| column ip.b integer notnull=false local=true inh=0
< row
: string
| column nn.a integer notnull=true local=true inh=0
< row
: string
| column nn.b integer notnull=false local=true inh=0
< row
: string
| column nn1.a integer notnull=false local=true inh=0
< row
: string
| column nn1.b integer notnull=false local=true inh=0
< row
: string
| column nn2.a integer notnull=true local=false inh=1
< row
: string
| column nn2.b integer notnull=false local=false inh=1
< row
: string
| column p.a integer notnull=false local=true inh=0
< row
: string
| column p.b integer notnull=false local=true inh=0
< row
: string
| column pk.a integer notnull=true local=true inh=0
< row
: string
| column pk.b integer notnull=false local=true inh=0
< row
: string
| column pk1.a integer notnull=false local=true inh=0
< row
: string
| column pk1.b integer notnull=false local=true inh=0
< row
: string
| column x1.a integer notnull=false local=true inh=0
< row
: string
| column x1.b integer notnull=false local=true inh=0
< row
: string
| column x1.z integer notnull=false local=true inh=0
< row
: string
| column x2.a integer notnull=false local=true inh=0
< row
: string
| column x2.b bigint notnull=false local=true inh=0
< row
: string
| column x3.a integer notnull=false local=true inh=0
< row
: string
| column x4.a integer notnull=false local=false inh=1
< row
: string
| column x4.b integer notnull=false local=false inh=1
< row
: string
| column x5.a integer notnull=true local=true inh=0
< row
: string
| column x5.b integer notnull=false local=true inh=0
< row
: string
| constraint pk.pk_pkey p local=true inh=0
< row
: string
| index pk.pk_pkey primary=true unique=true
> exec
| RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE p (a int NOT NULL, b text, c int) PARTITION BY RANGE (a)
< ok 0 -
> exec
| CREATE TABLE p1 PARTITION OF p (b WITH OPTIONS DEFAULT 'x') FOR VALUES FROM (0) TO (10) PARTITION BY LIST (b)
< ok 0 -
> exec
| CREATE TABLE p2 PARTITION OF p (c WITH OPTIONS NOT NULL) FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (c)
< ok 0 -
> exec
| CREATE TABLE p3 PARTITION OF p (c DEFAULT 1) FOR VALUES FROM (20) TO (30) PARTITION BY RANGE ((c + 1))
< ok 0 -
> exec
| CREATE TABLE p4 PARTITION OF p (b COLLATE "C") FOR VALUES FROM (30) TO (40) PARTITION BY LIST (b)
< ok 0 -
> exec
| CREATE TABLE p5 PARTITION OF p (zz WITH OPTIONS DEFAULT 1) FOR VALUES FROM (40) TO (50) PARTITION BY LIST (a)
< error
| 42703 column "zz" does not exist
> exec
| CREATE TABLE p6 PARTITION OF p (c DEFAULT 2) FOR VALUES FROM (50) TO (60)
< ok 0 -
> exec
| CREATE TABLE pc (a text COLLATE "C", b int, g int GENERATED ALWAYS AS (b + 1) STORED) PARTITION BY LIST (a)
< ok 0 -
> exec
| CREATE TABLE pc1 PARTITION OF pc (a COLLATE "POSIX") FOR VALUES IN ('x')
< ok 0 -
> exec
| CREATE TABLE pc2 PARTITION OF pc (g DEFAULT 5) FOR VALUES IN ('y')
< error
| 42611 column "g" inherits from generated column but specifies default
> exec
| CREATE TABLE pc3 PARTITION OF pc (b GENERATED ALWAYS AS (1) STORED) FOR VALUES IN ('z')
< error
| 42611 child column "b" specifies generation expression
| hint: A child table column cannot be generated unless its parent column is.
> exec
| CREATE TABLE pc4 PARTITION OF pc (g GENERATED ALWAYS AS (b + 2) STORED) FOR VALUES IN ('w')
< ok 0 -
> exec
| CREATE TABLE pc5 PARTITION OF pc (b WITH OPTIONS NOT NULL, CHECK (b > 0)) FOR VALUES IN ('v') PARTITION BY RANGE (b)
< ok 0 -
> exec
| CREATE TABLE pc51 PARTITION OF pc5 (g WITH OPTIONS) FOR VALUES FROM (0) TO (10)
< ok 0 -
> exec
| CREATE TABLE pc6 PARTITION OF pc (b PRIMARY KEY) FOR VALUES IN ('u')
< ok 0 -
> exec
| CREATE TABLE pc7 PARTITION OF pc (b UNIQUE) FOR VALUES IN ('t')
< ok 0 -
> query
| SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
| 			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
| 			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
| 				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
| 			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
| 				|| ' valid=' || k.convalidated ELSE '' END
| 		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
| 			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
| 		UNION ALL
| 		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
| 			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
| 				WHERE h.inhrelid = i.oid), '')
| 		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
| 		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
| 		UNION ALL
| 		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
| 			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
| 			|| CASE WHEN a.attcollation <> y.typcollation
| 				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
| 			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
| 		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
| 		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
| 		) s(line) ORDER BY line COLLATE "C"
< result
< column "line" "TEXT"
< row
: string
| column p.a integer notnull=true local=true inh=0
< row
: string
| column p.b text notnull=false local=true inh=0
< row
: string
| column p.c integer notnull=false local=true inh=0
< row
: string
| column p1.a integer notnull=true local=false inh=1
< row
: string
| column p1.b text notnull=false local=false inh=1 default='x'::text
< row
: string
| column p1.c integer notnull=false local=false inh=1
< row
: string
| column p2.a integer notnull=true local=false inh=1
< row
: string
| column p2.b text notnull=false local=false inh=1
< row
: string
| column p2.c integer notnull=true local=false inh=1
< row
: string
| column p3.a integer notnull=true local=false inh=1
< row
: string
| column p3.b text notnull=false local=false inh=1
< row
: string
| column p3.c integer notnull=false local=false inh=1 default=1
< row
: string
| column p4.a integer notnull=true local=false inh=1
< row
: string
| column p4.b text notnull=false local=false inh=1
< row
: string
| column p4.c integer notnull=false local=false inh=1
< row
: string
| column p6.a integer notnull=true local=false inh=1
< row
: string
| column p6.b text notnull=false local=false inh=1
< row
: string
| column p6.c integer notnull=false local=false inh=1 default=2
< row
: string
| column pc.a text notnull=false local=true inh=0 collate=C
< row
: string
| column pc.b integer notnull=false local=true inh=0
< row
: string
| column pc.g integer notnull=false local=true inh=0 generated=(b + 1)
< row
: string
| column pc1.a text notnull=false local=false inh=1 collate=C
< row
: string
| column pc1.b integer notnull=false local=false inh=1
< row
: string
| column pc1.g integer notnull=false local=false inh=1 generated=(b + 1)
< row
: string
| column pc4.a text notnull=false local=false inh=1 collate=C
< row
: string
| column pc4.b integer notnull=false local=false inh=1
< row
: string
| column pc4.g integer notnull=false local=false inh=1 generated=(b + 2)
< row
: string
| column pc5.a text notnull=false local=false inh=1 collate=C
< row
: string
| column pc5.b integer notnull=true local=false inh=1
< row
: string
| column pc5.g integer notnull=false local=false inh=1 generated=(b + 1)
< row
: string
| column pc51.a text notnull=false local=false inh=1 collate=C
< row
: string
| column pc51.b integer notnull=true local=false inh=1
< row
: string
| column pc51.g integer notnull=false local=false inh=1 generated=(b + 1)
< row
: string
| column pc6.a text notnull=false local=false inh=1 collate=C
< row
: string
| column pc6.b integer notnull=true local=false inh=1
< row
: string
| column pc6.g integer notnull=false local=false inh=1 generated=(b + 1)
< row
: string
| column pc7.a text notnull=false local=false inh=1 collate=C
< row
: string
| column pc7.b integer notnull=false local=false inh=1
< row
: string
| column pc7.g integer notnull=false local=false inh=1 generated=(b + 1)
< row
: string
| constraint pc6.pc6_pkey p local=true inh=0
< row
: string
| constraint pc7.pc7_b_key u local=true inh=0
< row
: string
| index pc6.pc6_pkey primary=true unique=true
< row
: string
| index pc7.pc7_b_key primary=false unique=true
