package catalog

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestTemporalConstraints holds what PostgreSQL 18 does with temporal keys
// (PRIMARY KEY and UNIQUE ... WITHOUT OVERLAPS) and foreign keys that use
// PERIOD: every statement's answer, and each key and foreign key as
// pg_constraint holds it after the script (table|name|contype|conperiod).
// Each script was run on postgres:18.7-alpine, which gave the answers and
// rows below.
func TestTemporalConstraints(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps []notNullStep
		want  []string
	}{
		{
			name: "keys",
			steps: []notNullStep{
				{`CREATE TABLE t (id int4range, valid_at daterange, x int, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`CREATE TABLE u (id int4range, valid_at datemultirange, x int, CONSTRAINT u_k UNIQUE NULLS NOT DISTINCT (id, valid_at WITHOUT OVERLAPS) INCLUDE (x) DEFERRABLE INITIALLY DEFERRED)`, ""},
				{`CREATE DOMAIN dr AS daterange`, ""},
				{`CREATE TABLE d (id int4range, valid_at dr, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`CREATE TABLE t1 (id int, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, "42704"},
				{`CREATE TABLE t2 (id int4range, valid_at int, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, "42804"},
				{`CREATE TABLE t3 (valid_at daterange, PRIMARY KEY (valid_at WITHOUT OVERLAPS))`, "42601"},
				{`CREATE TABLE t4 (id int4range, valid_at daterange, PRIMARY KEY (id, nope WITHOUT OVERLAPS))`, "42703"},
				{`CREATE TABLE t5 (id int4range, valid_at daterange, PRIMARY KEY (nope, valid_at WITHOUT OVERLAPS))`, "42703"},
				{`CREATE TABLE t6 (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at, valid_at WITHOUT OVERLAPS))`, "42701"},
				{`CREATE TABLE t7 (id text, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, "42704"},
				{`CREATE TABLE t8 (id point, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, "42704"},
				{`CREATE TABLE t9 (id box, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, "42704"},
				{`CREATE TABLE t10 (id inet, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, "42704"},
				{`CREATE TABLE t11 (id int4range, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS) WITH (deduplicate_items=on))`, "22023"},
				{`CREATE TABLE t12 (id int4range, valid_at daterange GENERATED ALWAYS AS (daterange('2020-01-01','2021-01-01')) VIRTUAL, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, "0A000"},
			},
			want: []string{
				"d|d_id_valid_at_key|u|true",
				"t|t_pkey|p|true",
				"u|u_k|u|true",
			},
		},
		{
			name: "alter",
			steps: []notNullStep{
				{`CREATE TABLE a (b int PRIMARY KEY, c int, r daterange, s int4range)`, ""},
				{`ALTER TABLE a ADD PRIMARY KEY (s, r WITHOUT OVERLAPS)`, "42P16"},
				{`ALTER TABLE a ADD UNIQUE (s, r WITHOUT OVERLAPS)`, ""},
				{`ALTER TABLE a ADD CONSTRAINT k UNIQUE (r, s WITHOUT OVERLAPS)`, ""},
				{`ALTER TABLE a ADD UNIQUE (nope, r WITHOUT OVERLAPS)`, "42703"},
				{`ALTER TABLE a ADD UNIQUE (s, nope WITHOUT OVERLAPS)`, "42703"},
				{`ALTER TABLE a ADD UNIQUE (nope WITHOUT OVERLAPS)`, "42601"},
				{`ALTER TABLE a ADD UNIQUE (c, r WITHOUT OVERLAPS)`, "42704"},
				{`ALTER TABLE a ADD UNIQUE (s, c WITHOUT OVERLAPS)`, "42804"},
				{`ALTER TABLE a ALTER COLUMN r TYPE int USING 1`, "42804"},
				{`ALTER TABLE a ALTER COLUMN r TYPE tsrange`, "42804"},
			},
			want: []string{
				"a|a_pkey|p|false",
				"a|a_s_r_key|u|true",
				"a|k|u|true",
			},
		},
		{
			name: "references",
			steps: []notNullStep{
				{`CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`CREATE TABLE r (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t (id, PERIOD valid_at))`, ""},
				{`CREATE TABLE r2 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)`, ""},
				{`CREATE TABLE r3 (id int4range, valid_at daterange, FOREIGN KEY (id, valid_at) REFERENCES t)`, "42830"},
				{`CREATE TABLE r4 (id int4range, valid_at daterange, FOREIGN KEY (id, valid_at) REFERENCES t (id, valid_at))`, "42830"},
				{`CREATE TABLE r5 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t (id, valid_at))`, "42830"},
				{`CREATE TABLE r6 (id int4range, valid_at daterange, FOREIGN KEY (id, valid_at) REFERENCES t (id, PERIOD valid_at))`, "42830"},
				{`CREATE TABLE r7 (id int4range, valid_at daterange, FOREIGN KEY (valid_at, PERIOD id) REFERENCES t (valid_at, PERIOD id))`, "42830"},
				{`CREATE TABLE r8 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t (id, PERIOD id))`, "42830"},
				{`CREATE TABLE r9 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t ON DELETE CASCADE)`, "0A000"},
				{`CREATE TABLE r10 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t ON UPDATE RESTRICT)`, "0A000"},
				{`CREATE TABLE r11 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t ON DELETE SET NULL (id))`, "0A000"},
				{`CREATE TABLE r12 (id int8range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)`, "42804"},
				{`CREATE TABLE r13 (id int4range, valid_at datemultirange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)`, "42804"},
				{`CREATE TABLE r14 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t NOT VALID DEFERRABLE)`, ""},
				{`CREATE TABLE r15 (id int4range, valid_at daterange)`, ""},
				{`ALTER TABLE r15 ADD CONSTRAINT r15_ne FOREIGN KEY (id, PERIOD valid_at) REFERENCES t NOT ENFORCED`, ""},
				{`ALTER TABLE r15 ADD FOREIGN KEY (id, PERIOD nope) REFERENCES t`, "42703"},
				{`ALTER TABLE r15 ADD FOREIGN KEY (id, PERIOD valid_at) REFERENCES t (id, PERIOD nope)`, "42703"},
				{`CREATE TABLE s (id int4range, valid_at daterange, parent_id int4range, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS), FOREIGN KEY (parent_id, PERIOD valid_at) REFERENCES s (id, PERIOD valid_at))`, ""},
				{`CREATE TABLE b (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at))`, ""},
				{`CREATE TABLE r16 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES b)`, "42704"},
				{`CREATE TABLE r17 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES b (id, PERIOD valid_at))`, "42830"},
				{`CREATE TABLE e (id int4range, valid_at daterange, EXCLUDE USING gist (id WITH =, valid_at WITH &&))`, ""},
				{`CREATE TABLE r18 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES e (id, PERIOD valid_at))`, ""},
				{`CREATE TABLE dk (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS) DEFERRABLE)`, ""},
				{`CREATE TABLE r19 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES dk)`, "55000"},
				{`CREATE TABLE r20 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES dk (id, PERIOD valid_at))`, "55000"},
				{`CREATE TABLE g (id int4range, valid_at daterange GENERATED ALWAYS AS (daterange('2020-01-01','2021-01-01')) VIRTUAL, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)`, "0A000"},
				{`ALTER TABLE t DROP CONSTRAINT t_pkey`, "2BP01"},
				{`ALTER TABLE t DROP CONSTRAINT t_pkey CASCADE`, ""},
			},
			want: []string{
				"b|b_pkey|p|false",
				"dk|dk_pkey|p|true",
				"r18|r18_id_valid_at_fkey|f|true",
				"s|s_parent_id_valid_at_fkey|f|true",
				"s|s_pkey|p|true",
			},
		},
		{
			name: "btree_gist",
			steps: []notNullStep{
				{`CREATE EXTENSION btree_gist`, ""},
				{`CREATE TYPE e AS ENUM ('a')`, ""},
				{`CREATE DOMAIN di AS int`, ""},
				{`CREATE TABLE t (id int, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`CREATE TABLE u (a text, b varchar, c e, d di, f uuid, g inet, valid_at daterange, UNIQUE (a, b, c, d, f, g, valid_at WITHOUT OVERLAPS))`, ""},
				{`CREATE TABLE j (id jsonb, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, "42704"},
				{`CREATE TABLE r (id int, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)`, ""},
				{`CREATE TABLE r2 (id smallint, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)`, ""},
				{`CREATE TABLE r3 (id bigint, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)`, "42804"},
				{`CREATE TABLE r4 (id int, valid_at tsrange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)`, "42804"},
				{`CREATE TABLE te (id e, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`CREATE TABLE re (id e, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES te)`, ""},
				{`CREATE DOMAIN de AS e`, ""},
				{`CREATE TABLE re2 (id de, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES te)`, "42804"},
			},
			want: []string{
				"r2|r2_id_valid_at_fkey|f|true",
				"re|re_id_valid_at_fkey|f|true",
				"r|r_id_valid_at_fkey|f|true",
				"te|te_pkey|p|true",
				"t|t_pkey|p|true",
				"u|u_a_b_c_d_f_g_valid_at_key|u|true",
			},
		},
		{
			name: "period classes",
			// A foreign key's period compares with its class's overlaps
			// operator, which btree_gist's and point's classes lack (42704),
			// and must be a range or multirange, which a box, circle,
			// polygon or inet_ops period is not (0A000).
			steps: []notNullStep{
				{`CREATE EXTENSION btree_gist`, ""},
				{`CREATE TABLE e (a int, b int, EXCLUDE USING gist (a WITH =, b WITH =))`, ""},
				{`CREATE TABLE r (a int, b int, FOREIGN KEY (a, PERIOD b) REFERENCES e (a, PERIOD b))`, "42704"},
				{`CREATE TABLE ep (a int4range, b point, EXCLUDE USING gist (a WITH =, b WITH ~=))`, ""},
				{`CREATE TABLE rp (a int4range, b point, FOREIGN KEY (a, PERIOD b) REFERENCES ep (a, PERIOD b))`, "42704"},
				{`CREATE TABLE eg (a int4range, b polygon, EXCLUDE USING gist (a WITH =, b WITH &&))`, ""},
				{`CREATE TABLE rg (a int4range, b polygon, FOREIGN KEY (a, PERIOD b) REFERENCES eg (a, PERIOD b))`, "0A000"},
				{`CREATE TABLE rg2 (a int4range, b box, FOREIGN KEY (a, PERIOD b) REFERENCES eg (a, PERIOD b))`, "42804"},
				{`CREATE TABLE eb (a int4range, b box, EXCLUDE USING gist (a WITH =, b WITH &&))`, ""},
				{`CREATE TABLE rb (a int4range, b box, FOREIGN KEY (a, PERIOD b) REFERENCES eb (a, PERIOD b))`, "0A000"},
				{`CREATE TABLE ei (a int4range, b inet, EXCLUDE USING gist (a WITH =, b inet_ops WITH &&))`, ""},
				{`CREATE TABLE ri (a int4range, b inet, FOREIGN KEY (a, PERIOD b) REFERENCES ei (a, PERIOD b))`, "0A000"},
				{`CREATE TABLE ei2 (a int4range, b inet, EXCLUDE USING gist (a WITH =, b WITH =))`, ""},
				{`CREATE TABLE ri2 (a int4range, b inet, FOREIGN KEY (a, PERIOD b) REFERENCES ei2 (a, PERIOD b))`, "42704"},
			},
		},
		{
			name: "btree_gist dependencies",
			// A temporal key depends on the class its columns take, through
			// binary coercion, an enum's anyenum or a domain's base type too.
			steps: []notNullStep{
				{`CREATE EXTENSION btree_gist`, ""},
				{`CREATE TABLE t (id varchar, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`DROP EXTENSION btree_gist`, "2BP01"},
				{`CREATE TABLE p (id varchar, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)) PARTITION BY LIST (id)`, ""},
				{`CREATE TABLE p1 PARTITION OF p FOR VALUES IN ('a')`, ""},
				{`CREATE TABLE l (LIKE t INCLUDING ALL)`, ""},
				{`DROP EXTENSION btree_gist CASCADE`, ""},
				{`CREATE EXTENSION btree_gist`, ""},
				{`CREATE TYPE en AS ENUM ('a')`, ""},
				{`CREATE DOMAIN di AS int`, ""},
				{`CREATE TABLE te (id en, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`CREATE TABLE td (id di, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`DROP EXTENSION btree_gist`, "2BP01"},
				{`DROP TABLE te`, ""},
				{`DROP EXTENSION btree_gist`, "2BP01"},
				{`DROP EXTENSION btree_gist CASCADE`, ""},
			},
		},
		{
			name: "primary key target",
			// A foreign key that names no columns references the primary
			// key's index, whatever other key covers its columns
			// (transformFkeyGetPrimaryKey), and refuses a deferrable one.
			steps: []notNullStep{
				{`CREATE TABLE u (id int4range, valid_at daterange, UNIQUE (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`ALTER TABLE u ADD PRIMARY KEY (id, valid_at)`, ""},
				{`CREATE TABLE ru (id int4range, valid_at daterange, FOREIGN KEY (id, valid_at) REFERENCES u)`, ""},
				{`CREATE TABLE ru2 (id int4range, valid_at daterange, FOREIGN KEY (id, valid_at) REFERENCES u (id, valid_at))`, "42830"},
				{`ALTER TABLE u DROP CONSTRAINT u_id_valid_at_key`, ""},
				{`ALTER TABLE u DROP CONSTRAINT u_pkey`, "2BP01"},
				{`CREATE TABLE dp (id int PRIMARY KEY DEFERRABLE)`, ""},
				{`CREATE TABLE rdp (id int REFERENCES dp)`, "55000"},
			},
			want: []string{
				"dp|dp_pkey|p|false",
				"ru|ru_id_valid_at_fkey|f|false",
				"u|u_pkey|p|false",
			},
		},
		{
			name: "deferrable",
			// A DEFERRABLE key is no foreign key's target: one without
			// PERIOD passes over it to the temporal key, which it may not
			// reference, or finds nothing (transformFkeyCheckAttrs).
			steps: []notNullStep{
				{`CREATE TABLE t (id int4range, valid_at daterange, CONSTRAINT d UNIQUE (id, valid_at) DEFERRABLE, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))`, ""},
				{`CREATE TABLE r (id int4range, valid_at daterange, FOREIGN KEY (id, valid_at) REFERENCES t (id, valid_at))`, "42830"},
				{`CREATE TABLE r2 (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t (id, PERIOD valid_at))`, ""},
				{`CREATE TABLE t2 (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS), CONSTRAINT d2 UNIQUE (id, valid_at) DEFERRABLE)`, ""},
				{`CREATE TABLE r3 (id int4range, valid_at daterange, FOREIGN KEY (id, valid_at) REFERENCES t2 (id, valid_at))`, "42830"},
				{`CREATE TABLE p (a int, CONSTRAINT pd UNIQUE (a) DEFERRABLE)`, ""},
				{`CREATE TABLE r4 (a int REFERENCES p (a))`, "55000"},
			},
			want: []string{
				"p|pd|u|false",
				"r2|r2_id_valid_at_fkey|f|true",
				"t2|d2|u|false",
				"t2|t2_pkey|p|true",
				"t|d|u|false",
				"t|t_pkey|p|true",
			},
		},
		{
			name: "partitions and copies",
			steps: []notNullStep{
				{`CREATE TABLE p (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)) PARTITION BY LIST (id)`, ""},
				{`CREATE TABLE p1 PARTITION OF p FOR VALUES IN ('[1,2)')`, ""},
				{`CREATE TABLE q (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)) PARTITION BY RANGE (valid_at)`, "0A000"},
				{`CREATE TABLE q2 (id int4range, valid_at daterange) PARTITION BY RANGE (valid_at)`, ""},
				{`ALTER TABLE q2 ADD UNIQUE (id, valid_at WITHOUT OVERLAPS)`, "0A000"},
				{`ALTER TABLE q2 ADD UNIQUE (valid_at, id WITHOUT OVERLAPS)`, ""},
				{`CREATE TABLE l (LIKE p INCLUDING ALL)`, ""},
				{`CREATE TABLE fr (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES l) PARTITION BY LIST (id)`, ""},
				{`CREATE TABLE l2 (LIKE p INCLUDING INDEXES)`, ""},
				{`CREATE TABLE l3 (LIKE p INCLUDING CONSTRAINTS)`, ""},
				{`CREATE TABLE c (x int, valid_at daterange, PRIMARY KEY (x, valid_at))`, ""},
				{`CREATE TABLE ci () INHERITS (c)`, ""},
			},
			want: []string{
				"c|c_pkey|p|false",
				"fr|fr_id_valid_at_fkey|f|true",
				"l2|l2_pkey|p|true",
				"l|l_pkey|p|true",
				"p1|p1_pkey|p|true",
				"p|p_pkey|p|true",
				"q2|q2_valid_at_id_key|u|true",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewWithVersion(PG18)
			for _, step := range tc.steps {
				if got := notNullStepCode(t, c, step.sql); got != step.code {
					t.Errorf("%s: got %q, want %q", step.sql, got, step.code)
				}
			}
			if got := temporalConstraintRows(c); !slices.Equal(got, tc.want) {
				t.Errorf("constraints:\n got %q\nwant %q", got, tc.want)
			}
		})
	}
}

// TestTemporalConstraintVersions holds that a PostgreSQL 17 catalog refuses
// WITHOUT OVERLAPS and PERIOD as 17's grammar does, and takes a column named
// period, as both releases do. Each answer is postgres:17.12-alpine's and
// postgres:18.7-alpine's.
func TestTemporalConstraintVersions(t *testing.T) {
	steps := []struct{ sql, want17, want18 string }{
		{"CREATE TABLE p (a int4range, period daterange, PRIMARY KEY (a, period))", "", ""},
		{"CREATE TABLE r (a int4range, period daterange, FOREIGN KEY (a, period) REFERENCES p (a, period))", "", ""},
		{"CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS))", CodeSyntaxError, ""},
		{"ALTER TABLE p ADD CONSTRAINT k2 UNIQUE (a, period WITHOUT OVERLAPS)", CodeSyntaxError, ""},
		{"CREATE TABLE f (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t)", CodeSyntaxError, ""},
		{"ALTER TABLE r ADD FOREIGN KEY (a, PERIOD period) REFERENCES p (a, PERIOD period) NOT ENFORCED", CodeSyntaxError, ""},
		{"ALTER TABLE r ADD FOREIGN KEY (a, period) REFERENCES t (id, PERIOD valid_at)", CodeSyntaxError, CodeInvalidFK},
	}
	for _, v := range []Version{PG17, PG18} {
		c := NewWithVersion(v)
		for _, step := range steps {
			want := step.want18
			if v == PG17 {
				want = step.want17
			}
			if got := notNullStepCode(t, c, step.sql); got != want {
				t.Errorf("PG%d %s: got %q, want %q", v, step.sql, got, want)
			}
		}
	}
}

// TestForeignKeyPolymorphicEquality holds that a foreign key between two
// columns of an enum, array, range or multirange type, whose B-tree classes
// take a polymorphic input, is taken, and one between two range or array
// types that differ is not. A domain over an array, range or multirange
// counts as its base type; a domain over an enum never coerces to anyenum.
// Each answer is postgres:18.7-alpine's; a range key is what a temporal
// table's foreign keys reference.
func TestForeignKeyPolymorphicEquality(t *testing.T) {
	c := NewWithVersion(PG18)
	for _, step := range []notNullStep{
		{"CREATE TYPE e AS ENUM ('a')", ""},
		{"CREATE TABLE t (a e UNIQUE, b int[] UNIQUE, c int4range UNIQUE, d datemultirange UNIQUE, f daterange UNIQUE)", ""},
		{"CREATE TABLE r1 (a e REFERENCES t (a))", ""},
		{"CREATE TABLE r2 (b int[] REFERENCES t (b))", ""},
		{"CREATE TABLE r3 (c int4range REFERENCES t (c))", ""},
		{"CREATE TABLE r4 (d datemultirange REFERENCES t (d))", ""},
		{"CREATE TABLE r5 (c int8range REFERENCES t (c))", CodeDatatypeMismatch},
		{"CREATE TABLE r6 (b bigint[] REFERENCES t (b))", CodeDatatypeMismatch},
		{"CREATE DOMAIN dr AS daterange", ""},
		{"CREATE TABLE r7 (f dr REFERENCES t (f))", ""},
		{"CREATE DOMAIN de AS e", ""},
		{"CREATE DOMAIN dia AS int[]", ""},
		{"CREATE DOMAIN dmr AS datemultirange", ""},
		{"CREATE TABLE r8 (a de REFERENCES t (a))", CodeDatatypeMismatch},
		{"CREATE TABLE r9 (b dia REFERENCES t (b))", ""},
		{"CREATE TABLE r10 (d dmr REFERENCES t (d))", ""},
		{"CREATE TABLE t2 (a de UNIQUE, b dia UNIQUE)", ""},
		{"CREATE TABLE r11 (a e REFERENCES t2 (a))", CodeDatatypeMismatch},
		{"CREATE TABLE r12 (a de REFERENCES t2 (a))", CodeDatatypeMismatch},
		{"CREATE TABLE r13 (b int[] REFERENCES t2 (b))", ""},
	} {
		if got := notNullStepCode(t, c, step.sql); got != step.code {
			t.Errorf("%s: got %q, want %q", step.sql, got, step.code)
		}
	}
}

// TestTemporalMigration holds the migrations between schemas that differ in
// temporal keys and foreign keys. Each migration was run on
// postgres:18.7-alpine after its source schema and left the server with the
// target's schema.
func TestTemporalMigration(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
		want           []string
	}{
		{
			name: "add_key",
			from: "CREATE TABLE t (id int4range, valid_at daterange);",
			to:   "CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS));",
			want: []string{"ALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)"},
		},
		{
			name: "create_tables",
			to:   "CREATE TABLE t (id int4range, valid_at daterange, x int, CONSTRAINT t_k UNIQUE NULLS NOT DISTINCT (id, valid_at WITHOUT OVERLAPS) INCLUDE (x) DEFERRABLE, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)); CREATE TABLE r (id int4range, valid_at daterange, CONSTRAINT r_fk FOREIGN KEY (id, PERIOD valid_at) REFERENCES t);",
			want: []string{
				`CONSTRAINT "t_k" UNIQUE NULLS NOT DISTINCT ("id", "valid_at" WITHOUT OVERLAPS) INCLUDE ("x") DEFERRABLE`,
				`CONSTRAINT "t_pkey" PRIMARY KEY ("id", "valid_at" WITHOUT OVERLAPS)`,
				"ALTER TABLE public.r ADD CONSTRAINT r_fk FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.t (id, PERIOD valid_at)",
			},
		},
		{
			name: "to_temporal",
			from: "CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at)); CREATE TABLE r (id int4range, valid_at daterange, CONSTRAINT r_fk FOREIGN KEY (id, valid_at) REFERENCES t);",
			to:   "CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)); CREATE TABLE r (id int4range, valid_at daterange, CONSTRAINT r_fk FOREIGN KEY (id, PERIOD valid_at) REFERENCES t);",
			want: []string{"ALTER TABLE public.r DROP CONSTRAINT r_fk;\nALTER TABLE public.t DROP CONSTRAINT t_pkey;\nALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (id, valid_at WITHOUT OVERLAPS);\nALTER TABLE public.r ADD CONSTRAINT r_fk FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.t (id, PERIOD valid_at)"},
		},
		{
			name: "from_temporal",
			from: "CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)); CREATE TABLE r (id int4range, valid_at daterange, CONSTRAINT r_fk FOREIGN KEY (id, PERIOD valid_at) REFERENCES t);",
			to:   "CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at)); CREATE TABLE r (id int4range, valid_at daterange, CONSTRAINT r_fk FOREIGN KEY (id, valid_at) REFERENCES t);",
			want: []string{"ALTER TABLE public.r DROP CONSTRAINT r_fk;\nALTER TABLE public.t DROP CONSTRAINT t_pkey;\nALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (id, valid_at);\nALTER TABLE public.r ADD CONSTRAINT r_fk FOREIGN KEY (id, valid_at) REFERENCES public.t (id, valid_at)"},
		},
		{
			name: "unique_becomes_temporal",
			from: "CREATE TABLE t (id int4range, valid_at daterange, CONSTRAINT k UNIQUE (id, valid_at));",
			to:   "CREATE TABLE t (id int4range, valid_at daterange, CONSTRAINT k UNIQUE (id, valid_at WITHOUT OVERLAPS));",
			want: []string{"ALTER TABLE public.t DROP CONSTRAINT k;\nALTER TABLE public.t ADD CONSTRAINT k UNIQUE (id, valid_at WITHOUT OVERLAPS)"},
		},
		{
			name: "partitions",
			from: "CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)) PARTITION BY LIST (id); CREATE TABLE t1 PARTITION OF t FOR VALUES IN ('[1,2)');",
			to:   "CREATE TABLE t (id int4range, valid_at daterange, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)) PARTITION BY LIST (id); CREATE TABLE t1 PARTITION OF t FOR VALUES IN ('[1,2)'); CREATE TABLE t2 PARTITION OF t FOR VALUES IN ('[2,3)'); CREATE TABLE r (id int4range, valid_at daterange, FOREIGN KEY (id, PERIOD valid_at) REFERENCES t) PARTITION BY LIST (id); CREATE TABLE r1 PARTITION OF r FOR VALUES IN ('[1,2)');",
			want: []string{"ALTER TABLE public.r ADD CONSTRAINT r_id_valid_at_fkey FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.t (id, PERIOD valid_at)"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, err := LoadSQLWithVersion(tc.from, PG18)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQLWithVersion(tc.to, PG18)
			if err != nil {
				t.Fatal(err)
			}
			sql := GenerateMigration(from, to, Diff(from, to)).SQL()
			for _, want := range tc.want {
				if !strings.Contains(sql, want) {
					t.Errorf("the migration has no %q:\n%s", want, sql)
				}
			}
			if !Diff(to, to).IsEmpty() {
				t.Errorf("the target differs from itself")
			}
		})
	}
}

// TestTemporalMetadata holds what the metadata path makes of temporal keys.
// The metadata states a key's index as sync reads it, a unique GiST index,
// which only a WITHOUT OVERLAPS key has; it has no field for a foreign key's
// PERIOD, which a key that references a temporal one, and no other unique
// key on its columns, must use. Both definitions write them as
// pg_get_constraintdef does, and a catalog loaded from it holds them.
func TestTemporalMetadata(t *testing.T) {
	key := func(name string, primary bool, exprs ...string) *metadatapb.IndexMetadata {
		kind := "UNIQUE INDEX"
		return &metadatapb.IndexMetadata{Name: name, Type: "gist", Primary: primary, Unique: true, IsConstraint: true, Expressions: exprs,
			Definition: fmt.Sprintf("CREATE %s %s ON public.t USING gist (%s)", kind, name, strings.Join(exprs, ", "))}
	}
	cols := []*metadatapb.ColumnMetadata{{Name: "id", Type: "int4range"}, {Name: "valid_at", Type: "daterange"}}
	m := &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{{
		Name: "public",
		Tables: []*metadatapb.TableMetadata{
			{Name: "t", Columns: cols, Indexes: []*metadatapb.IndexMetadata{key("t_pkey", true, "id", "valid_at"), key("t_k", false, "valid_at", "id")}},
			{Name: "r", Columns: cols, ForeignKeys: []*metadatapb.ForeignKeyMetadata{
				{Name: "r_fk", Columns: []string{"id", "valid_at"}, ReferencedSchema: "public", ReferencedTable: "t", ReferencedColumns: []string{"id", "valid_at"}, OnDelete: "NO ACTION", OnUpdate: "NO ACTION", MatchType: "SIMPLE"},
				{Name: "r_fk2", Columns: []string{"valid_at", "id"}, ReferencedSchema: "public", ReferencedTable: "t", ReferencedColumns: []string{"valid_at", "id"}, OnDelete: "NO ACTION", OnUpdate: "NO ACTION", MatchType: "SIMPLE"},
			}},
		},
	}}}
	for _, sdl := range []bool{false, true} {
		out, err := DatabaseDefinition(m, DefinitionOptions{SDLFormat: sdl})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			`PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)`,
			`UNIQUE (valid_at, id WITHOUT OVERLAPS)`,
			`FOREIGN KEY ("id", PERIOD "valid_at")`,
			`("id", PERIOD "valid_at")`,
			`FOREIGN KEY ("valid_at", PERIOD "id")`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("the definition (SDL %t) has no %q:\n%s", sdl, want, out)
			}
		}
	}
	for _, v := range []Version{PG17, PG18} {
		c := NewWithVersion(v)
		if _, err := c.LoadMetadata(context.Background(), m, LoadMetadataOptions{Full: true}); err != nil {
			t.Fatal(err)
		}
		want := []string{"r|r_fk2|f|true", "r|r_fk|f|true", "t|t_k|u|true", "t|t_pkey|p|true"}
		if got := temporalConstraintRows(c); !slices.Equal(got, want) {
			t.Errorf("PG%d: constraints %q, want %q", v, got, want)
		}
	}
	// A partial unique index and a DEFERRABLE key are no foreign key's
	// target, so PERIOD stays. An exclusion constraint is one only for a
	// foreign key that uses PERIOD. PostgreSQL 18 refuses a foreign key
	// without PERIOD on any of them.
	m.Schemas[0].Tables[0].Indexes = append(m.Schemas[0].Tables[0].Indexes, &metadatapb.IndexMetadata{
		Name: "t_partial", Type: "btree", Unique: true, Expressions: []string{"id", "valid_at"},
		Definition: "CREATE UNIQUE INDEX t_partial ON public.t USING btree (id, valid_at) WHERE (id IS NOT NULL)",
	}, &metadatapb.IndexMetadata{
		Name: "t_deferrable", Type: "btree", Unique: true, IsConstraint: true, Deferrable: true, Expressions: []string{"id", "valid_at"},
		Definition: "CREATE UNIQUE INDEX t_deferrable ON public.t USING btree (id, valid_at)",
	})
	m.Schemas[0].Tables = append(m.Schemas[0].Tables,
		&metadatapb.TableMetadata{Name: "e", Columns: cols, ExcludeConstraints: []*metadatapb.ExcludeConstraintMetadata{
			{Name: "e_excl", Expression: "EXCLUDE USING gist (id WITH =, valid_at WITH &&)"},
		}},
		&metadatapb.TableMetadata{Name: "re", Columns: cols, ForeignKeys: []*metadatapb.ForeignKeyMetadata{
			{Name: "re_fk", Columns: []string{"id", "valid_at"}, ReferencedSchema: "public", ReferencedTable: "e", ReferencedColumns: []string{"id", "valid_at"}, OnDelete: "NO ACTION", OnUpdate: "NO ACTION", MatchType: "SIMPLE"},
		}},
	)
	for _, sdl := range []bool{false, true} {
		out, err := DatabaseDefinition(m, DefinitionOptions{SDLFormat: sdl})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`"r_fk" FOREIGN KEY ("id", PERIOD "valid_at")`, `"re_fk" FOREIGN KEY ("id", PERIOD "valid_at")`} {
			if !strings.Contains(out, want) {
				t.Errorf("the definition (SDL %t) has no %q:\n%s", sdl, want, out)
			}
		}
	}
	c := NewWithVersion(PG18)
	if _, err := c.LoadMetadata(context.Background(), m, LoadMetadataOptions{Full: true}); err != nil {
		t.Fatal(err)
	}
	if got := temporalConstraintRows(c); !slices.Contains(got, "r|r_fk|f|true") || !slices.Contains(got, "re|re_fk|f|true") {
		t.Errorf("constraints %q, want r_fk and re_fk to use PERIOD", got)
	}
	m.Schemas[0].Tables = m.Schemas[0].Tables[:2]

	// A plain unique key on the same columns leaves the foreign key's PERIOD
	// undecided, so neither path writes one.
	m.Schemas[0].Tables[0].Indexes = append(m.Schemas[0].Tables[0].Indexes, &metadatapb.IndexMetadata{
		Name: "t_plain", Type: "btree", Unique: true, IsConstraint: true, Expressions: []string{"id", "valid_at"},
		Definition: "CREATE UNIQUE INDEX t_plain ON public.t USING btree (id, valid_at)",
	})
	out, err := DatabaseDefinition(m, DefinitionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, `PERIOD`) {
		t.Errorf("the definition writes PERIOD beside a plain key:\n%s", out)
	}

	// The sync states PERIOD on PostgreSQL 18 (period), and then it decides:
	// beside the plain key, and in TableDefinition, which sees only the
	// referencing table. The key without it stays as inferred.
	m.Schemas[0].Tables[1].ForeignKeys[0].Period = true
	for _, sdl := range []bool{false, true} {
		out, err := DatabaseDefinition(m, DefinitionOptions{SDLFormat: sdl})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, `"r_fk" FOREIGN KEY ("id", PERIOD "valid_at")`) || strings.Count(out, "PERIOD") != 2 {
			t.Errorf("the definition (SDL %t) does not write PERIOD for r_fk alone:\n%s", sdl, out)
		}
	}
	out, err = TableDefinition("public", m.Schemas[0].Tables[1], nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"r_fk" FOREIGN KEY ("id", PERIOD "valid_at")`) || strings.Count(out, "PERIOD") != 2 {
		t.Errorf("TableDefinition does not write PERIOD for r_fk alone:\n%s", out)
	}
	for _, v := range []Version{PG17, PG18} {
		c := NewWithVersion(v)
		if _, err := c.LoadMetadata(context.Background(), m, LoadMetadataOptions{Full: true}); err != nil {
			t.Fatal(err)
		}
		want := []string{"r|r_fk2|f|false", "r|r_fk|f|true", "t|t_deferrable|u|false", "t|t_k|u|true", "t|t_pkey|p|true", "t|t_plain|u|false"}
		if got := temporalConstraintRows(c); !slices.Equal(got, want) {
			t.Errorf("PG%d: constraints %q, want %q", v, got, want)
		}
	}
}

// TestTemporalMetadataWriteBack holds the metadata the catalog writes back
// to the sync's fields: without_overlaps on a temporal key's index and period
// on a foreign key that uses PERIOD.
func TestTemporalMetadataWriteBack(t *testing.T) {
	before := NewWithVersion(PG18)
	after := before.Clone()
	if _, err := after.Exec(`
CREATE TABLE t (id int4range, valid_at daterange, k integer UNIQUE, PRIMARY KEY (id, valid_at WITHOUT OVERLAPS));
CREATE TABLE r (id int4range, valid_at daterange, k integer,
    CONSTRAINT r_fk FOREIGN KEY (id, PERIOD valid_at) REFERENCES t (id, PERIOD valid_at),
    CONSTRAINT r_k FOREIGN KEY (k) REFERENCES t (k));
`, nil); err != nil {
		t.Fatal(err)
	}
	m := ApplyDiffToMetadata(&metadatapb.DatabaseSchemaMetadata{}, before, after, Diff(before, after))
	var got []string
	for _, schema := range m.GetSchemas() {
		for _, table := range schema.GetTables() {
			for _, idx := range table.GetIndexes() {
				got = append(got, fmt.Sprintf("%s.%s without_overlaps=%t", table.GetName(), idx.GetName(), idx.GetWithoutOverlaps()))
			}
			for _, fk := range table.GetForeignKeys() {
				got = append(got, fmt.Sprintf("%s.%s period=%t", table.GetName(), fk.GetName(), fk.GetPeriod()))
			}
		}
	}
	sort.Strings(got)
	want := []string{"r.r_fk period=true", "r.r_k period=false", "t.t_k_key without_overlaps=false", "t.t_pkey without_overlaps=true"}
	if !slices.Equal(got, want) {
		t.Errorf("written back %q, want %q", got, want)
	}
}

// temporalConstraintRows lists a catalog's keys and foreign keys in the public
// schema as pg_constraint holds them, table|name|contype|conperiod, sorted.
func temporalConstraintRows(c *Catalog) []string {
	var rows []string
	for _, con := range c.constraints {
		if con == nil || (con.Type != ConstraintPK && con.Type != ConstraintUnique && con.Type != ConstraintFK) {
			continue
		}
		rel := c.GetRelationByOID(con.RelOID)
		if rel == nil || rel.Schema == nil || rel.Schema.Name != "public" {
			continue
		}
		rows = append(rows, fmt.Sprintf("%s|%s|%c|%t", rel.Name, con.Name, byte(con.Type), con.Period))
	}
	sort.Strings(rows)
	return rows
}

// TestTemporalMigrationVersions runs the metadata and SDL migrations that add
// a temporal key and a foreign key using PERIOD at each release they take: an
// explicit PostgreSQL 17 refuses both, as its grammar refuses the syntax, and
// PostgreSQL 18 writes the clauses. At an unknown release the metadata
// migration writes them, refusing no syntax, and the SDL, read into a
// PostgreSQL 17 catalog, is refused.
func TestTemporalMigrationVersions(t *testing.T) {
	cols := []*metadatapb.ColumnMetadata{{Name: "id", Type: "int4range"}, {Name: "valid_at", Type: "daterange"}}
	plain := &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{{
		Name:   "public",
		Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: cols}, {Name: "r", Columns: cols}},
	}}}
	temporal := &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{{
		Name: "public",
		Tables: []*metadatapb.TableMetadata{
			{Name: "t", Columns: cols, Indexes: []*metadatapb.IndexMetadata{{
				Name: "t_pkey", Type: "gist", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id", "valid_at"},
				Definition: "CREATE UNIQUE INDEX t_pkey ON public.t USING gist (id, valid_at)",
			}}},
			{Name: "r", Columns: cols, ForeignKeys: []*metadatapb.ForeignKeyMetadata{{
				Name: "r_fk", Columns: []string{"id", "valid_at"}, ReferencedSchema: "public", ReferencedTable: "t",
				ReferencedColumns: []string{"id", "valid_at"}, OnDelete: "NO ACTION", OnUpdate: "NO ACTION", MatchType: "SIMPLE",
			}}},
		},
	}}}
	plainSDL := "CREATE TABLE public.t (id int4range, valid_at daterange);\nCREATE TABLE public.r (id int4range, valid_at daterange);\n"
	temporalSDL := "CREATE TABLE public.t (id int4range, valid_at daterange, CONSTRAINT t_pkey PRIMARY KEY (id, valid_at WITHOUT OVERLAPS));\n" +
		"CREATE TABLE public.r (id int4range, valid_at daterange, CONSTRAINT r_fk FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.t (id, PERIOD valid_at));\n"
	wants := []string{"PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)", "FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.t (id, PERIOD valid_at)"}
	for _, v := range []Version{PG17, PG18, 0} {
		meta, metaErr := MetadataMigration(context.Background(), plain, temporal, MetadataMigrationOptions{Version: v})
		var sdl string
		plan, sdlErr := BuildSDLMigrationPlan(plainSDL, temporalSDL, SDLMigrationOptions{Version: v})
		if plan != nil {
			sdl = plan.SQL()
		}
		if v == PG17 && (metaErr == nil || !strings.Contains(metaErr.Error(), "PostgreSQL 17 cannot run")) {
			t.Errorf("PG17: the metadata migration writes 18's syntax (%v):\n%s", metaErr, meta)
		}
		if v != PG18 && (sdlErr == nil || !strings.Contains(sdlErr.Error(), "42601")) {
			t.Errorf("version %d: the SDL migration takes 18's syntax (%v):\n%s", v, sdlErr, sdl)
		}
		for _, want := range wants {
			if v != PG17 && (metaErr != nil || !strings.Contains(meta, want)) {
				t.Errorf("version %d: the metadata migration has no %q (%v):\n%s", v, want, metaErr, meta)
			}
			if v == PG18 && (sdlErr != nil || !strings.Contains(sdl, want)) {
				t.Errorf("version %d: the SDL migration has no %q (%v):\n%s", v, want, sdlErr, sdl)
			}
		}
	}
}
