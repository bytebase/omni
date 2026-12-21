package catalog

import (
	"fmt"
	"strings"
	"testing"
)

func TestMigrationSequence(t *testing.T) {
	tests := []struct {
		name    string
		fromSQL string
		toSQL   string
		check   func(t *testing.T, plan *MigrationPlan)
	}{
		{
			name:    "CREATE SEQUENCE with all options",
			fromSQL: "",
			toSQL: `CREATE SEQUENCE my_seq
				INCREMENT BY 5
				MINVALUE 10
				MAXVALUE 1000
				START WITH 10
				CACHE 20
				CYCLE;`,
			check: func(t *testing.T, plan *MigrationPlan) {
				seqOps := plan.Filter(func(op MigrationOp) bool {
					return op.Type == OpCreateSequence
				})
				if len(seqOps.Ops) != 1 {
					t.Fatalf("expected 1 CreateSequence op, got %d", len(seqOps.Ops))
				}
				op := seqOps.Ops[0]
				if op.SchemaName != "public" {
					t.Errorf("expected schema public, got %s", op.SchemaName)
				}
				if op.ObjectName != "my_seq" {
					t.Errorf("expected object name my_seq, got %s", op.ObjectName)
				}
				if !strings.Contains(op.SQL, "CREATE SEQUENCE") {
					t.Errorf("SQL missing CREATE SEQUENCE: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "INCREMENT BY 5") {
					t.Errorf("SQL missing INCREMENT BY 5: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "MINVALUE 10") {
					t.Errorf("SQL missing MINVALUE 10: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "MAXVALUE 1000") {
					t.Errorf("SQL missing MAXVALUE 1000: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "START WITH 10") {
					t.Errorf("SQL missing START WITH 10: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "CACHE 20") {
					t.Errorf("SQL missing CACHE 20: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "CYCLE") {
					t.Errorf("SQL missing CYCLE: %s", op.SQL)
				}
			},
		},
		{
			name: "DROP SEQUENCE for removed sequence",
			fromSQL: `CREATE SEQUENCE old_seq
				INCREMENT BY 1
				MINVALUE 1
				MAXVALUE 9223372036854775807
				START WITH 1
				CACHE 1
				NO CYCLE;`,
			toSQL: "",
			check: func(t *testing.T, plan *MigrationPlan) {
				seqOps := plan.Filter(func(op MigrationOp) bool {
					return op.Type == OpDropSequence
				})
				if len(seqOps.Ops) != 1 {
					t.Fatalf("expected 1 DropSequence op, got %d", len(seqOps.Ops))
				}
				op := seqOps.Ops[0]
				if !strings.Contains(op.SQL, "DROP SEQUENCE") {
					t.Errorf("SQL missing DROP SEQUENCE: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "\"old_seq\"") {
					t.Errorf("SQL missing quoted sequence name: %s", op.SQL)
				}
			},
		},
		{
			name: "ALTER SEQUENCE for modified properties",
			fromSQL: `CREATE SEQUENCE counter_seq
				INCREMENT BY 1
				MINVALUE 1
				MAXVALUE 9223372036854775807
				START WITH 1
				CACHE 1
				NO CYCLE;`,
			toSQL: `CREATE SEQUENCE counter_seq
				INCREMENT BY 10
				MINVALUE 100
				MAXVALUE 9223372036854775807
				START WITH 100
				CACHE 5
				CYCLE;`,
			check: func(t *testing.T, plan *MigrationPlan) {
				seqOps := plan.Filter(func(op MigrationOp) bool {
					return op.Type == OpAlterSequence
				})
				if len(seqOps.Ops) != 1 {
					t.Fatalf("expected 1 AlterSequence op, got %d", len(seqOps.Ops))
				}
				op := seqOps.Ops[0]
				if !strings.Contains(op.SQL, "ALTER SEQUENCE") {
					t.Errorf("SQL missing ALTER SEQUENCE: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "INCREMENT BY 10") {
					t.Errorf("SQL missing INCREMENT BY 10: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "MINVALUE 100") {
					t.Errorf("SQL missing MINVALUE 100: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "START WITH 100") {
					t.Errorf("SQL missing START WITH 100: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "CACHE 5") {
					t.Errorf("SQL missing CACHE 5: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "CYCLE") {
					t.Errorf("SQL missing CYCLE: %s", op.SQL)
				}
				// Should NOT contain MAXVALUE since it didn't change
				if strings.Contains(op.SQL, "MAXVALUE") {
					t.Errorf("SQL should not contain MAXVALUE (unchanged): %s", op.SQL)
				}
			},
		},
		{
			name:    "SERIAL-owned sequences not generated",
			fromSQL: "",
			toSQL: `CREATE TABLE orders (
				id SERIAL PRIMARY KEY,
				name text
			);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				seqOps := plan.Filter(func(op MigrationOp) bool {
					return op.Type == OpCreateSequence || op.Type == OpDropSequence || op.Type == OpAlterSequence
				})
				if len(seqOps.Ops) != 0 {
					t.Errorf("expected 0 sequence ops for SERIAL column, got %d", len(seqOps.Ops))
					for _, op := range seqOps.Ops {
						t.Logf("  unexpected op: %s %s", op.Type, op.SQL)
					}
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, err := LoadSQL(tt.fromSQL)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQL(tt.toSQL)
			if err != nil {
				t.Fatal(err)
			}
			diff := Diff(from, to)
			plan := GenerateMigration(from, to, diff)
			tt.check(t, plan)
		})
	}
}

func TestMigrationOwnedSequence(t *testing.T) {
	tests := []struct {
		name, from, to, want string
	}{
		{
			// s1 gains a type and an owner; s3 is owned under a name serial
			// would not choose, so u.id is not serial; v.id is.
			name: "owned sequences other than serial ones are their own objects",
			from: `CREATE SEQUENCE s1; CREATE TABLE t (id bigint);`,
			to: `CREATE SEQUENCE s1 AS integer; CREATE TABLE t (id bigint); ALTER SEQUENCE s1 OWNED BY t.id;
CREATE SEQUENCE s3; CREATE TABLE u (id int DEFAULT nextval('s3')); ALTER SEQUENCE s3 OWNED BY u.id;
CREATE TABLE v (id serial);`,
			want: `CREATE SEQUENCE "public"."s3"
    INCREMENT BY 1
    MINVALUE 1
    MAXVALUE 9223372036854775807
    START WITH 1
    CACHE 1
    NO CYCLE;
ALTER SEQUENCE "public"."s1"
    AS integer
    MAXVALUE 2147483647;
CREATE TABLE "public"."u" (
    "id" integer DEFAULT nextval('s3'::regclass)
);
CREATE TABLE "public"."v" (
    "id" serial NOT NULL
);
ALTER SEQUENCE "public"."s1" OWNED BY "public"."t"."id";
ALTER SEQUENCE "public"."s3" OWNED BY "public"."u"."id"`,
		},
		{
			name: "a sequence outliving its owner is released first",
			from: `CREATE TABLE t (id bigint); CREATE SEQUENCE s1 OWNED BY t.id;`,
			to:   `CREATE SEQUENCE s1;`,
			want: `ALTER SEQUENCE "public"."s1" OWNED BY NONE;
DROP TABLE "public"."t" CASCADE`,
		},
		{
			name: "a sequence a kept column stops drawing on drops after the change",
			from: `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')); ALTER SEQUENCE s OWNED BY t.id;`,
			to:   `CREATE TABLE t (id int);`,
			want: `ALTER TABLE public.t ALTER COLUMN id DROP DEFAULT;
DROP SEQUENCE "public"."s"`,
		},
		{
			name: "a sequence moving off a dropped owner is released first",
			from: `CREATE TABLE old (id int); CREATE TABLE kept (id int); CREATE SEQUENCE s OWNED BY old.id;`,
			to:   `CREATE TABLE kept (id int); CREATE SEQUENCE s OWNED BY kept.id;`,
			want: `ALTER SEQUENCE "public"."s" OWNED BY NONE;
DROP TABLE "public"."old" CASCADE;
ALTER SEQUENCE "public"."s" OWNED BY "public"."kept"."id"`,
		},
		{
			name: "a rebuilt owner takes a dropped sequence along",
			from: `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')); ALTER SEQUENCE s OWNED BY t.id;`,
			to:   `CREATE TABLE t (id int) PARTITION BY RANGE (id);`,
			want: `DROP TABLE "public"."t" CASCADE;
CREATE TABLE "public"."t" (
    "id" integer
) PARTITION BY RANGE ("id");
ALTER TABLE public.t ALTER COLUMN id DROP DEFAULT`,
		},
		{
			name: "a kept sequence is released across its owner's rebuild",
			from: `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')); ALTER SEQUENCE s OWNED BY t.id;`,
			to:   `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')) PARTITION BY RANGE (id); ALTER SEQUENCE s OWNED BY t.id;`,
			want: `ALTER SEQUENCE "public"."s" OWNED BY NONE;
DROP TABLE "public"."t" CASCADE;
CREATE TABLE "public"."t" (
    "id" integer DEFAULT nextval('s'::regclass)
) PARTITION BY RANGE ("id");
ALTER SEQUENCE "public"."s" OWNED BY "public"."t"."id"`,
		},
		{
			name: "a sequence owned by a system column",
			from: `CREATE TABLE t (a int);`,
			to:   `CREATE TABLE t (a int); CREATE SEQUENCE s OWNED BY t.ctid;`,
			want: `CREATE SEQUENCE "public"."s"
    INCREMENT BY 1
    MINVALUE 1
    MAXVALUE 9223372036854775807
    START WITH 1
    CACHE 1
    NO CYCLE;
ALTER SEQUENCE "public"."s" OWNED BY "public"."t"."ctid"`,
		},
		{
			name: "a sequence owned by a system column of a kept table is dropped",
			from: `CREATE TABLE t (a int); CREATE SEQUENCE s OWNED BY t.ctid;`,
			to:   `CREATE TABLE t (a int);`,
			want: `DROP SEQUENCE "public"."s"`,
		},
		{
			name: "a sequence moves between system columns",
			from: `CREATE TABLE t (a int); CREATE SEQUENCE s OWNED BY t.ctid;`,
			to:   `CREATE TABLE t (a int); CREATE SEQUENCE s OWNED BY t.xmin;`,
			want: `ALTER SEQUENCE "public"."s" OWNED BY NONE;
ALTER SEQUENCE "public"."s" OWNED BY "public"."t"."xmin"`,
		},
		{
			// The owner's default still draws from s1, so only the owner's drop can take it.
			name: "an owned sequence goes with its owner",
			from: `CREATE SEQUENCE s1; CREATE TABLE t (id int DEFAULT nextval('s1')); ALTER SEQUENCE s1 OWNED BY t.id;`,
			to:   ``,
			want: `DROP TABLE "public"."t" CASCADE`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := generateMigrationSQL(t, tt.from, tt.to); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

// TestContainerSequenceRangeMigration applies plans that move a used sequence's range on
// PostgreSQL 17: a sequence moves forward to a raised near bound, and a current value past a
// lowered far bound is the server's to refuse.
func TestContainerSequenceRangeMigration(t *testing.T) {
	o := startPGContainer(t)
	for _, tc := range []struct {
		name, before, use, after, next string
		refused                        string
	}{
		{name: "unused raised MINVALUE", before: "CREATE SEQUENCE s;", after: "CREATE SEQUENCE s MINVALUE 10;", next: "s:10"},
		{name: "used raised MINVALUE", before: "CREATE SEQUENCE s;", use: "SELECT nextval('s') FROM generate_series(1, 3);", after: "CREATE SEQUENCE s MINVALUE 10;", next: "s:10"},
		{name: "used past raised MINVALUE", before: "CREATE SEQUENCE s;", use: "SELECT nextval('s') FROM generate_series(1, 20);", after: "CREATE SEQUENCE s MINVALUE 10;", next: "s:21"},
		{name: "descending lowered MAXVALUE", before: "CREATE SEQUENCE s INCREMENT -1;", use: "SELECT nextval('s') FROM generate_series(1, 3);", after: "CREATE SEQUENCE s INCREMENT -1 MAXVALUE -10;", next: "s:-10"},
		{name: "disjoint range", before: "CREATE SEQUENCE s MAXVALUE 5;", use: "SELECT nextval('s') FROM generate_series(1, 2);", after: "CREATE SEQUENCE s MINVALUE 10 MAXVALUE 20;", next: "s:10"},
		{name: "ascending to descending", before: "CREATE SEQUENCE s;", use: "SELECT nextval('s') FROM generate_series(1, 3);", after: "CREATE SEQUENCE s INCREMENT -1;", next: "s:-1"},
		{name: "identity raised MINVALUE", before: "CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY, v int);", use: "INSERT INTO t (v) VALUES (1), (2);", after: "CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY (MINVALUE 10), v int);", next: "t_id_seq:10"},
		{name: "identity disjoint range", before: "CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY (MAXVALUE 5), v int);", use: "INSERT INTO t (v) VALUES (1);", after: "CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY (MINVALUE 10 MAXVALUE 20), v int);", next: "t_id_seq:10"},
		{name: "used past lowered MAXVALUE", before: "CREATE SEQUENCE s MAXVALUE 100;", use: "SELECT setval('s', 50);", after: "CREATE SEQUENCE s MAXVALUE 20;", refused: "RESTART value (50) cannot be greater than MAXVALUE (20)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schema := o.freshSchema(t)
			o.execInSchema(t, schema, tc.before+tc.use)
			from, err := LoadSQL(tc.before)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQL(tc.after)
			if err != nil {
				t.Fatal(err)
			}
			migration := strings.ReplaceAll(GenerateMigration(from, to, Diff(from, to)).SQL(), `"public".`, "")
			migration = strings.ReplaceAll(migration, "public.", "")
			_, err = o.db.ExecContext(o.ctx, fmt.Sprintf("SET search_path TO %q;\n%s", schema, migration))
			if tc.refused != "" {
				if err == nil || !strings.Contains(err.Error(), tc.refused) {
					t.Fatalf("got %v, want the server to refuse with %q\n%s", err, tc.refused, migration)
				}
				return
			}
			if err != nil {
				t.Fatalf("%v\n%s", err, migration)
			}
			seq, want, _ := strings.Cut(tc.next, ":")
			var got string
			if err := o.db.QueryRowContext(o.ctx, fmt.Sprintf("SELECT nextval('%s.%s')::text", schema, seq)).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("next value %s, want %s\n%s", got, want, migration)
			}
		})
	}

	// Between the check and setval, nextval waits for the migration's transaction.
	t.Run("advance holds nextval", func(t *testing.T) {
		schema := o.freshSchema(t)
		o.execInSchema(t, schema, "CREATE SEQUENCE s;")
		from, err := LoadSQL("CREATE SEQUENCE s;")
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL("CREATE SEQUENCE s MINVALUE 10;")
		if err != nil {
			t.Fatal(err)
		}
		migration := strings.ReplaceAll(GenerateMigration(from, to, Diff(from, to)).SQL(), `"public".`, "")
		check, _, ok := strings.Cut(migration, "\nALTER SEQUENCE \"s\"\n")
		if !ok {
			t.Fatalf("no ALTER after the advance:\n%s", migration)
		}
		// Each connection of a test's tape is a pool of one session.
		migrating, other := startPGContainer(t).db, startPGContainer(t).db
		if _, err := migrating.ExecContext(o.ctx, fmt.Sprintf("BEGIN;\nSET LOCAL search_path TO %q;\n%s", schema, check)); err != nil {
			t.Fatalf("%v\n%s", err, check)
		}
		_, err = other.ExecContext(o.ctx, fmt.Sprintf("SET lock_timeout = '100ms';\nSELECT nextval('%s.s')", schema))
		if _, rollbackErr := migrating.ExecContext(o.ctx, "ROLLBACK"); rollbackErr != nil {
			t.Fatal(rollbackErr)
		}
		if err == nil || !strings.Contains(err.Error(), "lock timeout") {
			t.Fatalf("nextval during the advance: got %v, want a lock timeout\n%s", err, check)
		}
	})
}

func TestMigrationSerialSequenceOptions(t *testing.T) {
	tests := []struct {
		name, from, to string
		// want holds statements the migration runs, in this order.
		want, forbid []string
	}{
		{
			name:   "a kept serial's sequence takes its new options",
			from:   `CREATE TABLE t (id serial);`,
			to:     `CREATE TABLE t (id serial); ALTER SEQUENCE t_id_seq INCREMENT 5 CACHE 10;`,
			want:   []string{"ALTER SEQUENCE \"public\".\"t_id_seq\"\n    INCREMENT BY 5\n    CACHE 10"},
			forbid: []string{"CREATE SEQUENCE", "OWNED BY", "ALTER TABLE"},
		},
		{
			name:   "a new table's serial is created, then given its options",
			to:     `CREATE TABLE t (id serial); ALTER SEQUENCE t_id_seq INCREMENT 5;`,
			want:   []string{`"id" serial NOT NULL`, "ALTER SEQUENCE \"public\".\"t_id_seq\"\n    INCREMENT BY 5"},
			forbid: []string{"CREATE SEQUENCE", "OWNED BY"},
		},
		{
			name:   "a new table's quoted serial outside the search path is created by its column",
			to:     `CREATE SCHEMA s; CREATE TABLE s."T" (id serial); ALTER SEQUENCE s."T_id_seq" INCREMENT 5;`,
			want:   []string{`"id" serial NOT NULL`, "ALTER SEQUENCE \"s\".\"T_id_seq\"\n    INCREMENT BY 5"},
			forbid: []string{"CREATE SEQUENCE", "OWNED BY"},
		},
		{
			name: "an added serial column's sequence exists before the column",
			from: `CREATE TABLE t (a int);`,
			to:   `CREATE TABLE t (a int, id serial); ALTER SEQUENCE t_id_seq START 100;`,
			want: []string{"CREATE SEQUENCE \"public\".\"t_id_seq\"", "START WITH 100", "ADD COLUMN id integer NOT NULL DEFAULT nextval('t_id_seq'::regclass)", `OWNED BY "public"."t"."id"`},
		},
		{
			name: "an added serial column outside the search path names its sequence's schema",
			from: `CREATE SCHEMA gs; CREATE TABLE gs.t (a int);`,
			to:   `CREATE SCHEMA gs; CREATE TABLE gs.t (a int, id serial);`,
			want: []string{"CREATE SEQUENCE \"gs\".\"t_id_seq\"", "ADD COLUMN id integer NOT NULL DEFAULT nextval('gs.t_id_seq'::regclass)"},
		},
		{
			name: "a column that becomes serial gets its sequence first",
			from: `CREATE TABLE t (id int);`,
			to:   `CREATE TABLE t (id serial);`,
			want: []string{"CREATE SEQUENCE \"public\".\"t_id_seq\"", "ALTER COLUMN id SET DEFAULT nextval('t_id_seq'::regclass)", `OWNED BY "public"."t"."id"`},
		},
		{
			name: "a column that stops being serial loses its default, then its sequence",
			from: `CREATE TABLE t (id serial);`,
			to:   `CREATE TABLE t (id int NOT NULL);`,
			want: []string{"ALTER COLUMN id DROP DEFAULT", `DROP SEQUENCE "public"."t_id_seq"`},
		},
		{
			name:   "a dropped serial column takes its sequence",
			from:   `CREATE TABLE t (id serial, a int);`,
			to:     `CREATE TABLE t (a int);`,
			want:   []string{"DROP COLUMN id"},
			forbid: []string{"SEQUENCE"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, err := LoadSQL(tt.from)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQL(tt.to)
			if err != nil {
				t.Fatal(err)
			}
			sql := GenerateMigration(from, to, Diff(from, to)).SQL()
			rest := sql
			for _, w := range tt.want {
				i := strings.Index(rest, w)
				if i < 0 {
					t.Fatalf("migration lacks %q after the statements before it:\n%s", w, sql)
				}
				rest = rest[i+len(w):]
			}
			for _, f := range tt.forbid {
				if strings.Contains(sql, f) {
					t.Errorf("migration has %q:\n%s", f, sql)
				}
			}
		})
	}
}
