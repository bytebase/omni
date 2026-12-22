package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// partitionScripts are the scripts the partitioned-table oracles run, each on
// an empty schema public (with no schemas s1 and s2, and the default
// search path) and one statement at a time: keys that must hold the
// partition key, what ATTACH PARTITION reuses, refuses and copies, how a
// partition's copy of a foreign key is named, what TRUNCATE empties, and a
// partition's column options.
var partitionScripts = []struct {
	name  string
	steps []string
}{
	{"partition_key", []string{
		// DefineIndex: a unique index, key or exclusion constraint on a
		// partitioned table holds each partition key column, compared with
		// equality, and none takes a partition key expression.
		"CREATE TABLE p (a int, b int, c int) PARTITION BY RANGE (a)",
		"ALTER TABLE p ADD PRIMARY KEY (b)",
		"ALTER TABLE p ADD UNIQUE (b, c)",
		"ALTER TABLE p ADD UNIQUE (b) INCLUDE (a)",
		"ALTER TABLE p ADD UNIQUE (a, b)",
		"CREATE UNIQUE INDEX ON p (c)",
		"CREATE UNIQUE INDEX ON p (c, a)",
		"CREATE TABLE q (a int, b int, PRIMARY KEY (b)) PARTITION BY LIST (a)",
		"CREATE TABLE q2 (a int PRIMARY KEY, b int) PARTITION BY LIST (b)",
		"CREATE TABLE r (a int, b int, UNIQUE (b)) PARTITION BY HASH (a)",
		"CREATE TABLE e (a int, b int) PARTITION BY RANGE ((a + 1))",
		"ALTER TABLE e ADD PRIMARY KEY (a)",
		"CREATE UNIQUE INDEX ON e (a)",
		"CREATE TABLE ee (a int, b int) PARTITION BY RANGE (a, (b + 1))",
		"ALTER TABLE ee ADD UNIQUE (a, b)",
		// A parenthesized column is a column key; (a + 0) is an expression.
		"CREATE TABLE k (a int PRIMARY KEY, b text) PARTITION BY RANGE ((a))",
		"CREATE TABLE k2 (a int, b text, UNIQUE (a)) PARTITION BY RANGE ((a))",
		"CREATE TABLE k4 (a int, b text, PRIMARY KEY (a)) PARTITION BY RANGE ((a + 0))",
		"CREATE TABLE ex (a int, b int4range) PARTITION BY RANGE (a)",
		"ALTER TABLE ex ADD EXCLUDE USING gist (b WITH &&)",
		"ALTER TABLE ex ADD EXCLUDE USING btree (a WITH =)",
		// A copy on a partitioned partition holds that one's key too.
		"CREATE TABLE ml (a int, b int, PRIMARY KEY (a)) PARTITION BY RANGE (a)",
		"CREATE TABLE ml1 PARTITION OF ml FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (b)",
		"CREATE TABLE ml2 PARTITION OF ml FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (a)",
		"CREATE TABLE mu (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE mu1 PARTITION OF mu FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (b)",
		"CREATE UNIQUE INDEX ON mu (a)",
		"ALTER TABLE mu ADD UNIQUE (a)",
		"CREATE UNIQUE INDEX ON mu (a, b)",
		"CREATE TABLE mx (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE mx1 (a int, b int) PARTITION BY RANGE (b)",
		"ALTER TABLE mx ADD PRIMARY KEY (a)",
		"ALTER TABLE mx ATTACH PARTITION mx1 FOR VALUES FROM (0) TO (10)",
	}},
	{"partition_primary_key", []string{
		// A partition that took its parent's primary key takes no other.
		"CREATE TABLE pp (id integer NOT NULL, bucket integer NOT NULL, PRIMARY KEY (id, bucket)) PARTITION BY RANGE (bucket)",
		"CREATE TABLE pc PARTITION OF pp FOR VALUES FROM (0) TO (10)",
		"ALTER TABLE ONLY pc ADD CONSTRAINT pc_pkey PRIMARY KEY (id, bucket)",
		"ALTER TABLE pc ADD CONSTRAINT pc_other PRIMARY KEY (id, bucket)",
		"ALTER TABLE pc ADD UNIQUE (id, bucket)",
		"CREATE TABLE pd PARTITION OF pp (CONSTRAINT pd_pk PRIMARY KEY (id)) FOR VALUES FROM (10) TO (20)",
		"CREATE TABLE pe PARTITION OF pp (CONSTRAINT pe_u UNIQUE (id, bucket)) FOR VALUES FROM (20) TO (30)",
		"ALTER TABLE ONLY pc ADD CONSTRAINT pc_pkey2 PRIMARY KEY USING INDEX pc_pkey",
		"CREATE UNIQUE INDEX pc_id ON pc (id)",
		"ALTER TABLE ONLY pc ADD CONSTRAINT pc_id_pkey PRIMARY KEY USING INDEX pc_id",
		"ALTER TABLE ONLY pc ADD CONSTRAINT pc_id_key UNIQUE USING INDEX pc_id",
		"ALTER TABLE pc DROP CONSTRAINT pc_pkey",
	}},
	{"attach_indexes", []string{
		// AttachPartitionEnsureIndexes attaches the first unattached index
		// that matches each of the parent's, one backing a constraint of the
		// same type for a constraint's, and copies the rest.
		"CREATE TABLE p (a int, b int, c int, PRIMARY KEY (a, b), UNIQUE (a, c)) PARTITION BY RANGE (a)",
		"CREATE INDEX p_c_idx ON p (c)",
		"CREATE TABLE c1 (a int, b int, c int, CONSTRAINT c1_own_pk PRIMARY KEY (a, b))",
		"CREATE UNIQUE INDEX c1_ac ON c1 (a, c)",
		"CREATE INDEX c1_c ON c1 (c)",
		"ALTER TABLE p ATTACH PARTITION c1 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE c2 (a int, b int NOT NULL, c int, PRIMARY KEY (a))",
		"ALTER TABLE p ATTACH PARTITION c2 FOR VALUES FROM (10) TO (20)",
		"CREATE TABLE c4 (a int, b int, c int, CONSTRAINT c4_pk PRIMARY KEY (b, a))",
		"ALTER TABLE p ATTACH PARTITION c4 FOR VALUES FROM (30) TO (40)",
		"CREATE TABLE c5 (a int NOT NULL, b int NOT NULL, c int, CONSTRAINT c5_u UNIQUE (a, b), CONSTRAINT c5_pkey UNIQUE (a, c))",
		"ALTER TABLE p ATTACH PARTITION c5 FOR VALUES FROM (40) TO (50)",
		"CREATE TABLE c6 (a int, b int, c int, CONSTRAINT c6_pk PRIMARY KEY (a, b) DEFERRABLE)",
		"ALTER TABLE p ATTACH PARTITION c6 FOR VALUES FROM (50) TO (60)",
		"CREATE TABLE c7 (a int, b int, c int, CONSTRAINT c7_pk PRIMARY KEY (a, b) INCLUDE (c))",
		"ALTER TABLE p ATTACH PARTITION c7 FOR VALUES FROM (60) TO (70)",
		"CREATE TABLE c8 (a int, b int, c int, PRIMARY KEY (a, b), EXCLUDE USING btree (a WITH =))",
		"ALTER TABLE p ADD EXCLUDE USING btree (a WITH =)",
		"ALTER TABLE p ATTACH PARTITION c8 FOR VALUES FROM (70) TO (80)",
		"ALTER TABLE c1 DROP CONSTRAINT c1_own_pk",
		"ALTER TABLE p DETACH PARTITION c1",
		"ALTER TABLE c1 DROP CONSTRAINT c1_own_pk",
	}},
	{"index_matching", []string{
		// DefineIndex attaches a partition's matching index, ordering and all,
		// and for a constraint one that backs any constraint.
		"CREATE TABLE p (a int, b int, c int) PARTITION BY RANGE (a)",
		"CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20)",
		"CREATE TABLE p3 PARTITION OF p FOR VALUES FROM (20) TO (30)",
		"CREATE INDEX p1_b ON p1 (b DESC)",
		"CREATE INDEX p2_b ON p2 (b) WHERE b > 0",
		"CREATE INDEX ON p (b)",
		"ALTER TABLE p1 ADD CONSTRAINT p1_u UNIQUE (a, c)",
		"CREATE UNIQUE INDEX p2_u ON p2 (a, c)",
		"ALTER TABLE p ADD UNIQUE (a, c)",
		"ALTER TABLE p1 ADD CONSTRAINT p1_pk PRIMARY KEY (a)",
		"ALTER TABLE p2 ADD CONSTRAINT p2_uq UNIQUE (a)",
		"ALTER TABLE p ADD PRIMARY KEY (a)",
		"CREATE INDEX p3_c ON p3 (c)",
		"CREATE INDEX p3_c2 ON p3 (c)",
		"CREATE INDEX pc ON p (c)",
		"CREATE INDEX p3_ac ON p3 (a, c)",
		"CREATE INDEX pac ON ONLY p (a, c)",
		"CREATE TABLE p4 PARTITION OF p FOR VALUES FROM (30) TO (40)",
	}},
	{"attach_constants", []string{
		// An index's expressions and predicate match as equal() finds them
		// once eval_const_expressions folds what reads no column, so a
		// constant is its value however it was written; a CHECK's match as
		// they print, a constant through its type's output function.
		"CREATE TABLE m (id int, d date, ts timestamp, s text, v varchar(10)) PARTITION BY RANGE (d)",
		"CREATE TABLE m1 PARTITION OF m FOR VALUES FROM ('2024-01-01') TO ('2025-01-01')",
		"CREATE INDEX m_d ON ONLY m (id) WHERE d >= '2024-01-01'",
		"CREATE INDEX m1_d ON m1 (id) WHERE d >= '2024-1-1'",
		"ALTER INDEX m_d ATTACH PARTITION m1_d",
		"CREATE INDEX m_ts ON ONLY m (id) WHERE ts >= '2024-01-01 00:00:00'::timestamp without time zone",
		"CREATE INDEX m1_ts ON m1 (id) WHERE ts >= '2024-01-01'",
		"ALTER INDEX m_ts ATTACH PARTITION m1_ts",
		"CREATE INDEX m_v ON ONLY m (d) WHERE v IN ('a', 'b')",
		"CREATE INDEX m1_v ON m1 (d) WHERE ((v)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[]))",
		"ALTER INDEX m_v ATTACH PARTITION m1_v",
		"CREATE INDEX m_sum ON ONLY m (d) WHERE id > 1 + 1",
		"CREATE INDEX m1_sum ON m1 (d) WHERE id > 2",
		"ALTER INDEX m_sum ATTACH PARTITION m1_sum",
		"CREATE INDEX m_i ON ONLY m (d) WHERE id > 1",
		"CREATE INDEX m1_i ON m1 (d) WHERE id > 3",
		"ALTER INDEX m_i ATTACH PARTITION m1_i",
		"CREATE INDEX m_v2 ON ONLY m (d) WHERE v IN ('a', 'c')",
		"CREATE INDEX m1_v2 ON m1 (d) WHERE v IN ('a', 'b')",
		"ALTER INDEX m_v2 ATTACH PARTITION m1_v2",
		"CREATE INDEX m_null ON ONLY m (d) WHERE d IS DISTINCT FROM NULL::date",
		"CREATE INDEX m1_null ON m1 (d) WHERE d IS DISTINCT FROM '2024-01-01'::date",
		"ALTER INDEX m_null ATTACH PARTITION m1_null",
		"CREATE INDEX m_c ON ONLY m (d) WHERE s > ('a'::text COLLATE \"C\")",
		"CREATE INDEX m1_c ON m1 (d) WHERE s > ('a'::text COLLATE \"POSIX\")",
		"ALTER INDEX m_c ATTACH PARTITION m1_c",
		"CREATE INDEX m1_c2 ON m1 (d) WHERE s > ('b'::text COLLATE \"C\")",
		"ALTER INDEX m_c ATTACH PARTITION m1_c2",
		"CREATE INDEX m1_c3 ON m1 (d) WHERE s > ('a' COLLATE \"C\")",
		"ALTER INDEX m_c ATTACH PARTITION m1_c3",
		// CREATE INDEX and ATTACH PARTITION take a partition's index
		// written otherwise as the parent index's.
		"CREATE INDEX m1_e ON m1 ((d - '2024-1-1'::date))",
		"CREATE INDEX m_e ON m ((d - '2024-01-01'::date))",
		"DROP INDEX m1_e",
		"CREATE TABLE m2 (id int, d date, ts timestamp, s text, v varchar(10))",
		"CREATE INDEX m2_v ON m2 (d) WHERE ((v)::text = ANY (ARRAY[('a'::character varying)::text, ('b'::character varying)::text]))",
		"CREATE INDEX m2_c ON m2 (d) WHERE s > ('a'::text COLLATE \"POSIX\")",
		"ALTER TABLE m ATTACH PARTITION m2 FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')",
		"DROP INDEX m2_v",
		"DROP INDEX m2_c",
		"CREATE TABLE p (k int, ts timestamp, a int, CONSTRAINT p_ts CHECK (ts >= '2024-01-01 00:00:00'::timestamp without time zone), CONSTRAINT p_a CHECK (a > 1)) PARTITION BY RANGE (k)",
		"CREATE TABLE p1 (k int, ts timestamp, a int, CONSTRAINT p_ts CHECK (ts >= '2024-01-01'), CONSTRAINT p_a CHECK (a > '+01'))",
		"ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (1) TO (10)",
		"CREATE TABLE p2 (k int, ts timestamp, a int, CONSTRAINT p_ts CHECK (ts >= '2024-01-01'), CONSTRAINT p_a CHECK (a > 2))",
		"ALTER TABLE p ATTACH PARTITION p2 FOR VALUES FROM (10) TO (20)",
		"CREATE TABLE p3 (k int, ts timestamp, a int, CONSTRAINT p_ts CHECK (ts >= '2024-01-01'), CONSTRAINT p_a CHECK (a > 1 + 0))",
		"ALTER TABLE p ATTACH PARTITION p3 FOR VALUES FROM (20) TO (30)",
		"CREATE TABLE q (k int, a int, CONSTRAINT q_a CHECK (int8(a) > 0)) PARTITION BY RANGE (k)",
		"CREATE TABLE q1 (k int, a int, CONSTRAINT q_a CHECK (a::bigint > 0))",
		"ALTER TABLE q ATTACH PARTITION q1 FOR VALUES FROM (1) TO (10)",
		"CREATE TABLE r (k int, status varchar(10), CONSTRAINT r_s CHECK (((status)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[])))) PARTITION BY RANGE (k)",
		"CREATE TABLE r1 (k int, status varchar(10), CONSTRAINT r_s CHECK (status IN ('a', 'b')))",
		"ALTER TABLE r ATTACH PARTITION r1 FOR VALUES FROM (1) TO (10)",
		"CREATE TABLE ip (ts timestamp, CONSTRAINT ip_ts CHECK (ts >= '2024-01-01 00:00:00'::timestamp without time zone))",
		"CREATE TABLE ic (ts timestamp, CONSTRAINT ip_ts CHECK (ts >= '2024-01-01'))",
		"ALTER TABLE ic INHERIT ip",
	}},
	{"primary_key_not_null", []string{
		// A primary key's columns are NOT NULL throughout the partition tree,
		// below an index it attached too.
		"CREATE TABLE p (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE q PARTITION OF p FOR VALUES FROM (0) TO (100) PARTITION BY RANGE (a)",
		"CREATE TABLE q1 PARTITION OF q FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE q2 PARTITION OF q FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (a)",
		"CREATE TABLE q21 PARTITION OF q2 FOR VALUES FROM (10) TO (15)",
		"ALTER TABLE q ADD UNIQUE (a)",
		"ALTER TABLE p ADD PRIMARY KEY (a)",
	}},
	{"index_routines", []string{
		// The functions an index's expressions and predicate call decide a
		// match, not how the search path lets them be written.
		"CREATE SCHEMA s1",
		"CREATE SCHEMA s2",
		"CREATE FUNCTION s1.f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT $1'",
		"CREATE FUNCTION s2.f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT $1 + 1'",
		"CREATE TABLE p (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE p1 (a int, b int)",
		"CREATE TABLE p2 (a int, b int)",
		"SET search_path = s2, public; CREATE INDEX p1_f ON public.p1 (f(b)); CREATE INDEX p2_w ON public.p2 (b) WHERE f(b) > 0",
		"SET search_path = s1, public; CREATE INDEX p1_g ON public.p1 (f(b)); CREATE INDEX p_f ON public.p (f(b)); CREATE INDEX p_w ON public.p (b) WHERE f(b) > 0",
		"RESET search_path",
		"ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (0) TO (10)",
		"ALTER TABLE p ATTACH PARTITION p2 FOR VALUES FROM (10) TO (20)",
	}},
	{"attach_partitioned", []string{
		// Attaching a partitioned table copies the parent's indexes and foreign
		// keys down to its partitions; detaching makes the copies its own.
		"CREATE TABLE r (id int PRIMARY KEY)",
		"CREATE TABLE p (a int, b int, c int, PRIMARY KEY (a), CONSTRAINT p_fk FOREIGN KEY (b) REFERENCES r) PARTITION BY RANGE (a)",
		"CREATE INDEX p_c ON p (c)",
		"CREATE TABLE q (a int NOT NULL, b int, c int) PARTITION BY RANGE (a)",
		"CREATE TABLE q1 PARTITION OF q FOR VALUES FROM (0) TO (5)",
		"CREATE TABLE q2 (a int NOT NULL, b int, c int, CONSTRAINT q2_fk FOREIGN KEY (b) REFERENCES r)",
		"CREATE INDEX q2_c ON q2 (c)",
		"ALTER TABLE q ATTACH PARTITION q2 FOR VALUES FROM (5) TO (10)",
		"ALTER TABLE p ATTACH PARTITION q FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20)",
		"ALTER TABLE p DETACH PARTITION p2",
		"ALTER TABLE p2 DROP CONSTRAINT p_fk",
		"ALTER TABLE p2 DROP CONSTRAINT p2_pkey",
		"ALTER TABLE q1 DROP CONSTRAINT p_fk",
		"ALTER TABLE p DETACH PARTITION q",
		"ALTER TABLE q1 DROP CONSTRAINT p_fk",
	}},
	{"foreign_key_clones", []string{
		// A partition's copy of a foreign key keeps its parent's name unless
		// the partition has a constraint of that name; an equivalent foreign
		// key of the partition's becomes the copy.
		"CREATE TABLE r (id int PRIMARY KEY, k int UNIQUE)",
		"CREATE TABLE f (a int, b int, CONSTRAINT f_fk FOREIGN KEY (b) REFERENCES r (id)) PARTITION BY RANGE (a)",
		"CREATE TABLE f1 PARTITION OF f FOR VALUES FROM (0) TO (10)",
		"ALTER TABLE f ADD CONSTRAINT f_fk2 FOREIGN KEY (b) REFERENCES r (k)",
		"ALTER TABLE f ADD FOREIGN KEY (a) REFERENCES r (id)",
		"CREATE TABLE f2 (a int, b int, CONSTRAINT f_fk FOREIGN KEY (a) REFERENCES r (id))",
		"ALTER TABLE f ATTACH PARTITION f2 FOR VALUES FROM (10) TO (20)",
		"CREATE TABLE f3 (a int, b int, CONSTRAINT own_fk FOREIGN KEY (b) REFERENCES r (id))",
		"ALTER TABLE f ATTACH PARTITION f3 FOR VALUES FROM (20) TO (30)",
		"CREATE TABLE f4 PARTITION OF f FOR VALUES FROM (30) TO (40) PARTITION BY RANGE (b)",
		"CREATE TABLE f41 PARTITION OF f4 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE f5 PARTITION OF f (CONSTRAINT f_fk FOREIGN KEY (b) REFERENCES r (id)) FOR VALUES FROM (40) TO (50)",
		"ALTER TABLE f1 DROP CONSTRAINT f_fk",
		"ALTER TABLE f1 RENAME CONSTRAINT f_fk TO zz",
		"CREATE TABLE h (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE h1 PARTITION OF h FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE h2 PARTITION OF h FOR VALUES FROM (10) TO (20)",
		"ALTER TABLE h1 ADD CONSTRAINT h_fk CHECK (a > 0)",
		"ALTER TABLE h2 ADD CONSTRAINT h2_fk FOREIGN KEY (b) REFERENCES r (id)",
		"ALTER TABLE h ADD CONSTRAINT h_fk FOREIGN KEY (b) REFERENCES r (id)",
		"ALTER TABLE h1 RENAME CONSTRAINT h_fk_1 TO h1_fk",
	}},
	{"foreign_key_attach", []string{
		// tryAttachPartitionForeignKey: PostgreSQL 17 attaches only a valid
		// foreign key; 18 validates a NOT VALID one and refuses one whose
		// enforceability differs. A foreign key with other actions or
		// deferrability is not attached.
		"CREATE TABLE r (id int PRIMARY KEY, k int UNIQUE)",
		"CREATE TABLE f (a int, b int, CONSTRAINT f_fk FOREIGN KEY (b) REFERENCES r (id)) PARTITION BY RANGE (a)",
		"CREATE TABLE f1 (a int, b int)",
		"ALTER TABLE f1 ADD CONSTRAINT f1_fk FOREIGN KEY (b) REFERENCES r (id) NOT VALID",
		"ALTER TABLE f ATTACH PARTITION f1 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE f2 (a int, b int, CONSTRAINT f2_fk FOREIGN KEY (b) REFERENCES r (id) NOT ENFORCED)",
		"ALTER TABLE f ATTACH PARTITION f2 FOR VALUES FROM (10) TO (20)",
		"CREATE TABLE f3 (a int, b int, CONSTRAINT f3_fk FOREIGN KEY (b) REFERENCES r (id) ON DELETE CASCADE)",
		"ALTER TABLE f ATTACH PARTITION f3 FOR VALUES FROM (20) TO (30)",
		"CREATE TABLE f4 (a int, b int, CONSTRAINT f4_fk FOREIGN KEY (b) REFERENCES r (id) DEFERRABLE)",
		"ALTER TABLE f ATTACH PARTITION f4 FOR VALUES FROM (30) TO (40)",
		"CREATE TABLE f5 (a int, b int, CONSTRAINT f_fk CHECK (b > 0))",
		"ALTER TABLE f ATTACH PARTITION f5 FOR VALUES FROM (40) TO (50)",
		"CREATE TABLE g (a int PRIMARY KEY, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE g1 (a int PRIMARY KEY, b int)",
		"ALTER TABLE g ADD CONSTRAINT g_self FOREIGN KEY (b) REFERENCES g1 (a)",
		"ALTER TABLE g ATTACH PARTITION g1 FOR VALUES FROM (0) TO (10)",
	}},
	{"truncate", []string{
		// TRUNCATE empties a named table's partitions and inheritance
		// children unless ONLY, and refuses a table a foreign key from outside
		// what it empties references.
		"CREATE TABLE r (id int PRIMARY KEY)",
		"CREATE TABLE f (a int, b int REFERENCES r) PARTITION BY RANGE (a)",
		"CREATE TABLE f1 PARTITION OF f FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE f2 PARTITION OF f FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (b)",
		"CREATE TABLE f21 PARTITION OF f2 FOR VALUES FROM (0) TO (10)",
		"TRUNCATE r, f",
		"TRUNCATE f, r",
		"TRUNCATE ONLY r, f",
		"TRUNCATE r",
		"TRUNCATE r, f1, f2",
		"TRUNCATE r, f1, f21",
		"TRUNCATE r CASCADE",
		"CREATE TABLE rp (id int PRIMARY KEY) PARTITION BY RANGE (id)",
		"CREATE TABLE rp1 PARTITION OF rp FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE rp2 PARTITION OF rp FOR VALUES FROM (10) TO (20)",
		"CREATE TABLE t (x int REFERENCES rp)",
		"TRUNCATE rp1",
		"TRUNCATE rp1, t",
		"TRUNCATE rp, t",
		"TRUNCATE rp",
		"CREATE TABLE tp (x int REFERENCES rp) PARTITION BY RANGE (x)",
		"CREATE TABLE tp1 PARTITION OF tp FOR VALUES FROM (0) TO (10)",
		"TRUNCATE rp2, tp1, t",
		"TRUNCATE rp2, tp, t",
		"CREATE TABLE ih (id int PRIMARY KEY)",
		"CREATE TABLE ihc (id int PRIMARY KEY) INHERITS (ih)",
		"CREATE TABLE ihr (x int REFERENCES ihc)",
		"TRUNCATE ONLY ih",
		"TRUNCATE ih",
		// A foreign key onto an inheritance parent references the parent's
		// rows alone.
		"CREATE TABLE ip (id int PRIMARY KEY)",
		"CREATE TABLE ipc (id int PRIMARY KEY) INHERITS (ip)",
		"CREATE TABLE ipr (x int REFERENCES ip)",
		"TRUNCATE ipc",
		"TRUNCATE ONLY ip",
		"TRUNCATE ip, ipr",
		"CREATE TABLE rq (id int PRIMARY KEY) PARTITION BY RANGE (id)",
		"CREATE TABLE rq1 PARTITION OF rq FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (id)",
		"CREATE TABLE rq11 PARTITION OF rq1 FOR VALUES FROM (0) TO (5)",
		"CREATE TABLE rqr (x int REFERENCES rq)",
		"TRUNCATE rq11",
	}},
	{"index_collations", []string{
		// CompareIndexInfo compares collations by identity: s1.c and s2.c
		// differ though both are named c.
		"CREATE SCHEMA s1",
		"CREATE SCHEMA s2",
		"CREATE COLLATION s1.c FROM \"C\"",
		"CREATE COLLATION s2.c FROM \"C\"",
		"CREATE TABLE p (a int, b text) PARTITION BY RANGE (a)",
		"CREATE INDEX p_b ON p (b COLLATE s1.c)",
		"CREATE TABLE p1 (a int, b text)",
		"CREATE INDEX p1_b ON p1 (b COLLATE s2.c)",
		"CREATE INDEX p1_b2 ON p1 (b COLLATE s1.c)",
		"ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE q (a int, b text COLLATE s1.c) PARTITION BY RANGE (a)",
		"CREATE TABLE q1 PARTITION OF q FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE q2 PARTITION OF q FOR VALUES FROM (10) TO (20)",
		"CREATE INDEX q1_b ON q1 (b COLLATE s2.c)",
		"CREATE INDEX q2_b ON q2 (b)",
		"CREATE INDEX q_b ON q (b COLLATE s1.c)",
		"CREATE INDEX q1_bc ON q1 (b COLLATE \"C\")",
		"CREATE INDEX q_bc ON q (b COLLATE \"C\")",
	}},
	{"attach_columns", []string{
		// MergeAttributesIntoExisting: a child of a table, by ATTACH PARTITION
		// or INHERIT, holds each of its columns, of its type, collation and
		// generation, NOT NULL where the parent's is; a partition holds no
		// other column and no identity column.
		"CREATE TABLE p (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE x1 (a int, b int, z int)",
		"ALTER TABLE p ATTACH PARTITION x1 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE x2 (a int, b bigint)",
		"ALTER TABLE p ATTACH PARTITION x2 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE x3 (a int)",
		"ALTER TABLE p ATTACH PARTITION x3 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE x4 (b int, a int)",
		"ALTER TABLE p ATTACH PARTITION x4 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE x5 (a int GENERATED ALWAYS AS IDENTITY, b int)",
		"ALTER TABLE p ATTACH PARTITION x5 FOR VALUES FROM (10) TO (20)",
		"CREATE TABLE nn (a int NOT NULL, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE nn1 (a int, b int)",
		"ALTER TABLE nn ATTACH PARTITION nn1 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE nn2 (a int NOT NULL, b int)",
		"ALTER TABLE nn ATTACH PARTITION nn2 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE pk (a int PRIMARY KEY, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE pk1 (a int, b int)",
		"ALTER TABLE pk ATTACH PARTITION pk1 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE co (a int, b text COLLATE \"C\") PARTITION BY RANGE (a)",
		"CREATE TABLE co1 (a int, b text)",
		"ALTER TABLE co ATTACH PARTITION co1 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE ge (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE (a)",
		"CREATE TABLE ge1 (a int, b int)",
		"ALTER TABLE ge ATTACH PARTITION ge1 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE ge2 (a int, b int GENERATED ALWAYS AS (a + 2) STORED)",
		"ALTER TABLE ge ATTACH PARTITION ge2 FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE ip (a int NOT NULL, b int)",
		"CREATE TABLE ic (a int, b int, c int)",
		"ALTER TABLE ic INHERIT ip",
		"CREATE TABLE ic2 (b int)",
		"ALTER TABLE ic2 INHERIT ip",
		"CREATE TABLE ic3 (a int NOT NULL, b bigint)",
		"ALTER TABLE ic3 INHERIT ip",
		"CREATE TABLE ic4 (a int NOT NULL, b int, c int)",
		"ALTER TABLE ic4 INHERIT ip",
	}},
	{"partition_column_options", []string{
		// A partition's column list gives its parent's columns options and
		// no type: they keep the parent's type and collation, and a partition
		// key, a default and a generation expression can use them.
		"CREATE TABLE p (a int NOT NULL, b text, c int) PARTITION BY RANGE (a)",
		"CREATE TABLE p1 PARTITION OF p (b WITH OPTIONS DEFAULT 'x') FOR VALUES FROM (0) TO (10) PARTITION BY LIST (b)",
		"CREATE TABLE p2 PARTITION OF p (c WITH OPTIONS NOT NULL) FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (c)",
		"CREATE TABLE p3 PARTITION OF p (c DEFAULT 1) FOR VALUES FROM (20) TO (30) PARTITION BY RANGE ((c + 1))",
		"CREATE TABLE p4 PARTITION OF p (b COLLATE \"C\") FOR VALUES FROM (30) TO (40) PARTITION BY LIST (b)",
		"CREATE TABLE p5 PARTITION OF p (zz WITH OPTIONS DEFAULT 1) FOR VALUES FROM (40) TO (50) PARTITION BY LIST (a)",
		"CREATE TABLE p6 PARTITION OF p (c DEFAULT 2) FOR VALUES FROM (50) TO (60)",
		"CREATE TABLE pc (a text COLLATE \"C\", b int, g int GENERATED ALWAYS AS (b + 1) STORED) PARTITION BY LIST (a)",
		"CREATE TABLE pc1 PARTITION OF pc (a COLLATE \"POSIX\") FOR VALUES IN ('x')",
		"CREATE TABLE pc2 PARTITION OF pc (g DEFAULT 5) FOR VALUES IN ('y')",
		"CREATE TABLE pc3 PARTITION OF pc (b GENERATED ALWAYS AS (1) STORED) FOR VALUES IN ('z')",
		"CREATE TABLE pc4 PARTITION OF pc (g GENERATED ALWAYS AS (b + 2) STORED) FOR VALUES IN ('w')",
		"CREATE TABLE pc5 PARTITION OF pc (b WITH OPTIONS NOT NULL, CHECK (b > 0)) FOR VALUES IN ('v') PARTITION BY RANGE (b)",
		"CREATE TABLE pc51 PARTITION OF pc5 (g WITH OPTIONS) FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE pc6 PARTITION OF pc (b PRIMARY KEY) FOR VALUES IN ('u')",
		"CREATE TABLE pc7 PARTITION OF pc (b UNIQUE) FOR VALUES IN ('t')",
	}},
}

// TestPartitionedTablesMatchPostgres holds the catalog at PG18 to the pg18
// pin: each statement of each partitionScripts script is refused with
// PostgreSQL's SQLSTATE or taken, and afterwards schema public holds the
// keys, unique, exclusion and foreign key constraints, indexes and columns
// PostgreSQL stores, partitions' copies with them (partitionState).
func TestPartitionedTablesMatchPostgres(t *testing.T) {
	testPartitionedTablesMatchPostgres(t, testcontainer.PG18, PG18)
}

// TestPartitionedTablesMatchPostgres17 holds the catalog at PG17 to the same
// scripts on the default pin, PostgreSQL 17.
func TestPartitionedTablesMatchPostgres17(t *testing.T) {
	testPartitionedTablesMatchPostgres(t, testcontainer.Default, PG17)
}

func testPartitionedTablesMatchPostgres(t *testing.T, role string, v Version) {
	o := newGeneratedOracle(t, role)
	for _, tc := range partitionScripts {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := o.conn.ExecContext(o.ctx, "RESET search_path; DROP SCHEMA IF EXISTS s1, s2 CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
				t.Fatal(err)
			}
			c := NewWithVersion(v)
			for _, step := range tc.steps {
				_, pgErr := o.conn.ExecContext(o.ctx, step)
				omniErr := execAll(c, step)
				if want, got := o.state(t, pgErr), omniState(t, omniErr); got != want {
					t.Errorf("%s\nomni: %s (%v)\npostgres: %s (%v)", step, got, omniErr, want, pgErr)
				}
			}
			want := partitionState(t, o.ctx, o.conn)
			if got := catalogPartitionState(c); !slices.Equal(got, want) {
				t.Errorf("schema public:\nomni:\n  %s\npostgres:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
			}
		})
	}
}

// partitionState reads, in byte order, each key, unique, exclusion and
// foreign key constraint of schema public (type, conislocal, coninhcount, the
// constraint it is a copy of, and a foreign key's referenced table and
// validity), each index (indisprimary, indisunique, the index it is
// attached to) and each table column (type, NOT NULL, attislocal,
// attinhcount, a collation other than its type's, and its default or
// generation expression). The rows PostgreSQL keeps for a foreign key's
// referenced partitions, which name the referencing table again, are left
// out: the catalog does not keep them.
func partitionState(t *testing.T, ctx context.Context, conn *sql.Conn) []string {
	t.Helper()
	rows, err := conn.QueryContext(ctx, `SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid)
				|| ' valid=' || k.convalidated ELSE '' END
		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND k.contype IN ('p', 'u', 'x', 'f')
			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
		UNION ALL
		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
			|| coalesce(' parent=' || (SELECT p.relname FROM pg_catalog.pg_inherits h JOIN pg_catalog.pg_class p ON p.oid = h.inhparent
				WHERE h.inhrelid = i.oid), '')
		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
		UNION ALL
		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
			|| CASE WHEN a.attcollation <> y.typcollation
				THEN ' collate=' || (SELECT l.collname FROM pg_catalog.pg_collation l WHERE l.oid = a.attcollation) ELSE '' END
			|| coalesce(CASE WHEN a.attgenerated <> '' THEN ' generated=' ELSE ' default=' END || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_type y ON y.oid = a.atttypid
		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
		) s(line) ORDER BY line COLLATE "C"`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// catalogPartitionState is partitionState's reading of the catalog's schema
// public.
func catalogPartitionState(c *Catalog) []string {
	var out []string
	for _, rel := range c.GetSchema("public").Relations {
		if rel.RelKind != 'r' && rel.RelKind != 'p' {
			continue
		}
		for _, con := range c.consByRel[rel.OID] {
			if con.Type != ConstraintPK && con.Type != ConstraintUnique && con.Type != ConstraintExclude && con.Type != ConstraintFK {
				continue
			}
			line := fmt.Sprintf("constraint %s.%s %c local=%t inh=%d", rel.Name, con.Name, con.Type, con.ConIsLocal, con.ConInhCount)
			if parent := c.constraints[con.ConParentID]; parent != nil {
				line += fmt.Sprintf(" parent=%s.%s", c.relationByOID[parent.RelOID].Name, parent.Name)
			}
			if con.Type == ConstraintFK {
				line += fmt.Sprintf(" references=%s valid=%t", c.relationByOID[con.FRelOID].Name, con.Validated)
			}
			out = append(out, line)
		}
		for _, idx := range c.indexesByRel[rel.OID] {
			line := fmt.Sprintf("index %s.%s primary=%t unique=%t", rel.Name, idx.Name, idx.IsPrimary, idx.IsUnique)
			if parent := c.indexes[idx.ParentIndexOID]; parent != nil {
				line += " parent=" + parent.Name
			}
			out = append(out, line)
		}
		for _, col := range rel.Columns {
			line := fmt.Sprintf("column %s.%s %s notnull=%t local=%t inh=%d", rel.Name, col.Name, c.formatType(col.TypeOID, col.TypeMod), col.NotNull, col.IsLocal, col.InhCount)
			if col.CollationName != "" && col.CollationName != "default" {
				line += " collate=" + col.CollationName
			}
			switch {
			case col.Generated != 0:
				line += " generated=" + col.GenerationExpr
			case col.HasDefault && col.Identity == 0:
				line += " default=" + col.Default
			}
			out = append(out, line)
		}
	}
	slices.Sort(out)
	return out
}
