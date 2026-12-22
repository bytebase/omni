package catalog

import (
	"context"
	"fmt"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// TestAttachComparesConstantsByValue holds the expressions ATTACH PARTITION,
// ALTER INDEX ... ATTACH PARTITION and INHERIT compare to PostgreSQL 12.22's
// and 18.7's answers. An index's are compared as trees once their constants
// are folded, a CHECK constraint's, and before 16 a generated column's, as
// the text each table prints; either way a constant is its value, however
// it was written. Two constants are told apart only where their values can
// be read: an integer, a boolean, a string.
func TestAttachComparesConstantsByValue(t *testing.T) {
	const indexSetup = `CREATE TABLE m (id int, d date, ts timestamp, s text, v varchar(10), flag bool) PARTITION BY RANGE (d);
CREATE TABLE m_1 PARTITION OF m FOR VALUES FROM ('2024-01-01') TO ('2025-01-01');
CREATE TABLE m_2 (id int, d date, ts timestamp, s text, v varchar(10), flag bool);`
	attachIndex := func(parent, child string) string {
		return "CREATE INDEX p_idx ON ONLY m " + parent + "; CREATE INDEX c_idx ON m_1 " + child + "; ALTER INDEX p_idx ATTACH PARTITION c_idx"
	}
	attachTable := func(parent, child, check string) string {
		return fmt.Sprintf("CREATE TABLE p (k int, %[1]s, CONSTRAINT c1 CHECK (%[2]s)) PARTITION BY RANGE (k); CREATE TABLE c (k int, %[1]s, CONSTRAINT c1 CHECK (%[3]s)); ALTER TABLE p ATTACH PARTITION c FOR VALUES FROM (1) TO (10)", check, parent, child)
	}
	const notMatched = CodeInvalidObjectDefinition // The index definitions do not match.
	const different = CodeDatatypeMismatch         // child table "c" has different definition for check constraint "c1"
	tests := []struct {
		name, setup, sql string
		code12, code18   string
	}{
		{"index predicate date spelled differently", indexSetup, attachIndex("(id) WHERE d >= '2024-01-01'", "(id) WHERE d >= '2024-1-1'"), "", ""},
		{"index predicate date cast and spelled differently", indexSetup, attachIndex("(id) WHERE d >= '2024-01-01'::date", "(id) WHERE d >= '2024-1-1'"), "", ""},
		{"index predicate timestamp spelled differently", indexSetup, attachIndex("(id) WHERE ts >= '2024-01-01 00:00:00'::timestamp without time zone", "(id) WHERE ts >= '2024-01-01'"), "", ""},
		{"index predicate integer spelled differently", indexSetup, attachIndex("(d) WHERE id > 1", "(d) WHERE id > '+01'"), "", ""},
		{"index predicate integer of another value", indexSetup, attachIndex("(d) WHERE id > 1", "(d) WHERE id > 2"), notMatched, notMatched},
		{"index predicate boolean spelled differently", indexSetup, attachIndex("(d) WHERE flag IS DISTINCT FROM 't'", "(d) WHERE flag IS DISTINCT FROM true"), "", ""},
		{"index predicate boolean of another value", indexSetup, attachIndex("(d) WHERE flag IS DISTINCT FROM 't'", "(d) WHERE flag IS DISTINCT FROM false"), notMatched, notMatched},
		{"index predicate text cast", indexSetup, attachIndex("(d) WHERE s = 'a'", "(d) WHERE s = 'a'::text"), "", ""},
		{"index predicate text of another value", indexSetup, attachIndex("(d) WHERE s = 'a'", "(d) WHERE s = 'b'"), notMatched, notMatched},
		{"index predicate varchar IN list printed", indexSetup, attachIndex("(d) WHERE v IN ('a', 'b')", "(d) WHERE ((v)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[]))"), "", ""},
		{"index predicate varchar IN list of other values", indexSetup, attachIndex("(d) WHERE v IN ('a', 'b')", "(d) WHERE v IN ('a', 'c')"), notMatched, notMatched},
		{"index predicate folded sum", indexSetup, attachIndex("(d) WHERE id > 1 + 1", "(d) WHERE id > 2"), "", ""},
		{"index predicate NULL and a value", indexSetup, attachIndex("(d) WHERE d IS DISTINCT FROM NULL::date", "(d) WHERE d IS DISTINCT FROM '2024-01-01'::date"), notMatched, notMatched},
		{"index predicate another operator", indexSetup, attachIndex("(d) WHERE id > 1", "(d) WHERE id >= 1"), notMatched, notMatched},
		{"index predicate another column", indexSetup, attachIndex("(d) WHERE id > 1", "(d) WHERE length(s) > 1"), notMatched, notMatched},
		{"index predicate constants of other collations", indexSetup, attachIndex(`(d) WHERE s > ('a'::text COLLATE "C")`, `(d) WHERE s > ('a'::text COLLATE "POSIX")`), notMatched, notMatched},
		{"index predicate constants of other values under one collation", indexSetup, attachIndex(`(d) WHERE s > ('a'::text COLLATE "C")`, `(d) WHERE s > ('b'::text COLLATE "C")`), notMatched, notMatched},
		{"index predicate constant under one collation", indexSetup, attachIndex(`(d) WHERE s > ('a'::text COLLATE "C")`, `(d) WHERE s > ('a' COLLATE "C")`), "", ""},
		{"index predicate constant of the default collation", indexSetup, attachIndex(`(d) WHERE s > ('a' COLLATE "default")`, "(d) WHERE s > 'a'"), "", ""},
		{"index predicate cast written as a call", indexSetup, attachIndex("(d) WHERE int8(id) > 0", "(d) WHERE id::bigint > 0"), "", ""},
		{"index expression date spelled differently", indexSetup, attachIndex("((d - '2024-01-01'::date))", "((d - '2024-1-1'::date))"), "", ""},
		{"index predicate columns in another order", `CREATE TABLE q (a int, b int, d date) PARTITION BY RANGE (d);
CREATE TABLE q_1 (d date, b int, a int);
ALTER TABLE q ATTACH PARTITION q_1 FOR VALUES FROM ('2024-01-01') TO ('2025-01-01');`,
			"CREATE INDEX p_idx ON ONLY q (b) WHERE a > 1 AND d >= '2024-01-01'; CREATE INDEX c_idx ON q_1 (b) WHERE a > 1 AND d >= '2024-1-1'; ALTER INDEX p_idx ATTACH PARTITION c_idx", "", ""},
		{"index predicate the other column of an order", `CREATE TABLE q (a int, b int, d date) PARTITION BY RANGE (d);
CREATE TABLE q_1 (d date, b int, a int);
ALTER TABLE q ATTACH PARTITION q_1 FOR VALUES FROM ('2024-01-01') TO ('2025-01-01');`,
			"CREATE INDEX p_idx ON ONLY q (b) WHERE a > 1; CREATE INDEX c_idx ON q_1 (b) WHERE b > 1; ALTER INDEX p_idx ATTACH PARTITION c_idx", notMatched, notMatched},
		// An index made on the parent takes the partition's matching index
		// as its own, which can no longer be dropped by itself.
		{"partition index matched by CREATE INDEX", indexSetup, "CREATE INDEX c_idx ON m_1 (id) WHERE d >= '2024-1-1'; CREATE INDEX p_idx ON m (id) WHERE d >= '2024-01-01'; DROP INDEX c_idx", CodeDependentObjects, CodeDependentObjects},
		{"partition index matched by ATTACH PARTITION", indexSetup, "CREATE INDEX p_idx ON m (d) WHERE v IN ('a','b'); CREATE INDEX c_idx ON m_2 (d) WHERE ((v)::text = ANY (ARRAY[('a'::character varying)::text, ('b'::character varying)::text])); ALTER TABLE m ATTACH PARTITION m_2 FOR VALUES FROM ('2025-01-01') TO ('2026-01-01'); DROP INDEX c_idx", CodeDependentObjects, CodeDependentObjects},

		{"check timestamp spelled differently", "", attachTable("ts >= '2024-01-01 00:00:00'::timestamp without time zone", "ts >= '2024-01-01'", "ts timestamp"), "", ""},
		{"check integer spelled differently", "", attachTable("a > 1", "a > '+01'", "a int"), "", ""},
		{"check negative integer", "", attachTable("a > -1", "a > '-1'", "a int"), "", ""},
		{"check integer of another value", "", attachTable("a > 1", "a > 2", "a int"), different, different},
		{"check bigint cast of an integer", "", attachTable("a > '01'::bigint", "a > 1::bigint", "a bigint"), different, different},
		{"check boolean spelled differently", "", attachTable("f IS DISTINCT FROM 't'", "f IS DISTINCT FROM true", "f bool"), "", ""},
		{"check text cast", "", attachTable("s <> 'a'::text", "s <> 'a'", "s text"), "", ""},
		{"check date IN list spelled differently", "", attachTable("d IN ('2024-01-01', '2024-06-01')", "d = ANY (ARRAY['2024-1-1'::date, '2024-6-1'::date])", "d date"), "", ""},
		{"check sum not folded", "", attachTable("a > 1 + 1", "a > 2", "a int"), different, different},
		{"check varchar cast to text", "", attachTable("v <> 'a'::varchar::text", "v <> 'a'", "v varchar(5)"), different, different},
		{"check cast written as a call", "", attachTable("int8(a) > 0", "a::bigint > 0", "a int"), different, different},
		{"check cast written with CAST", "", attachTable("a::bigint > 0", "CAST(a AS bigint) > 0", "a int"), "", ""},
		{"check collation qualified", "", attachTable(`s > ('a' COLLATE "C")`, `s > ('a' COLLATE pg_catalog."C")`, "s text"), "", ""},
		{"check other collations", "", attachTable(`s > ('a' COLLATE "C")`, `s > ('a' COLLATE "POSIX")`, "s text"), different, different},
		// PostgreSQL prints the IN list of a varchar column as a cast of an
		// array, and reads that text back as an array of casts.
		{"check varchar IN list against its printed form", "", attachTable("((status)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[]))", "status IN ('a','b')", "status varchar(10)"), different, different},
		{"check columns in another order", "", "CREATE TABLE p (k int, a int, b int, CONSTRAINT c1 CHECK (a > b)) PARTITION BY RANGE (k); CREATE TABLE c (b int, a int, k int, CONSTRAINT c1 CHECK (a > b)); ALTER TABLE p ATTACH PARTITION c FOR VALUES FROM (1) TO (10)", "", ""},
		{"inherited check timestamp spelled differently", "", "CREATE TABLE p (ts timestamp, CONSTRAINT c1 CHECK (ts >= '2024-01-01 00:00:00'::timestamp without time zone)); CREATE TABLE c (ts timestamp, CONSTRAINT c1 CHECK (ts >= '2024-01-01')); ALTER TABLE c INHERIT p", "", ""},
		// A CHECK constraint a table has merges with the one it inherits
		// when the trees are equal (MergeWithExistingConstraint).
		{"merged check timestamp spelled differently", "", "CREATE TABLE p (ts timestamp, CONSTRAINT c1 CHECK (ts >= '2024-01-01 00:00:00')); CREATE TABLE c (ts timestamp, CONSTRAINT c1 CHECK (ts >= '2024-01-01')) INHERITS (p)", "", ""},
		{"merged check reached by ADD CONSTRAINT", "", "CREATE TABLE p (ts timestamp); CREATE TABLE c (ts timestamp, CONSTRAINT c1 CHECK (ts >= '2024-01-01')) INHERITS (p); ALTER TABLE p ADD CONSTRAINT c1 CHECK (ts >= '2024-01-01 00:00:00')", "", ""},
		{"merged check of a partition's own", "", "CREATE TABLE p (ts timestamp, CONSTRAINT c1 CHECK (ts >= '2024-01-01 00:00:00')) PARTITION BY RANGE (ts); CREATE TABLE c PARTITION OF p (CONSTRAINT c1 CHECK (ts >= '2024-01-01')) FOR VALUES FROM ('2024-01-01') TO ('2025-01-01')", "", ""},
		{"merged check integer spelled differently", "", "CREATE TABLE p (a int, CONSTRAINT c1 CHECK (a > 1)); CREATE TABLE c (a int, CONSTRAINT c1 CHECK (a > 01)) INHERITS (p)", "", ""},
		{"merged check integer of another value", "", "CREATE TABLE p (a int, CONSTRAINT c1 CHECK (a > 1)); CREATE TABLE c (a int, CONSTRAINT c1 CHECK (a > 2)) INHERITS (p)", CodeDuplicateObject, CodeDuplicateObject},
		{"merged check text of another value", "", "CREATE TABLE p (s text, CONSTRAINT c1 CHECK (s <> 'a')); CREATE TABLE c (s text, CONSTRAINT c1 CHECK (s <> 'b')) INHERITS (p)", CodeDuplicateObject, CodeDuplicateObject},

		{"generation expression timestamp spelled differently", "", "CREATE TABLE p (k int, ts timestamp, g timestamp GENERATED ALWAYS AS (coalesce(ts, '2024-01-01 00:00:00'::timestamp without time zone)) STORED) PARTITION BY RANGE (k); CREATE TABLE c (k int, ts timestamp, g timestamp GENERATED ALWAYS AS (coalesce(ts, '2024-01-01')) STORED); ALTER TABLE p ATTACH PARTITION c FOR VALUES FROM (1) TO (10)", "", ""},
		{"generation expression integer of another value", "", "CREATE TABLE p (k int, a int, g int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE (k); CREATE TABLE c (k int, a int, g int GENERATED ALWAYS AS (a + 2) STORED); ALTER TABLE p ATTACH PARTITION c FOR VALUES FROM (1) TO (10)", different, ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				if tt.setup != "" {
					execSQL(t, c, tt.setup)
				}
				err := execSQLErr(c, tt.sql)
				code := tt.code18
				if v == PG12 {
					code = tt.code12
				}
				if code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, code)
			})
		}
	}
}

// TestAttachSnapshotExpressionsMatch holds expressions read back from a
// synced snapshot, as PostgreSQL printed them, against the same written as
// a user writes them, to the answers of PostgreSQL 12.22 and 18.7, where
// both were written as the user writes them. A synced CHECK of a varchar IN
// list is printed as the cast of an array, which the catalog reads back as
// an array of casts; a constant is printed as its type's output function
// writes its value.
func TestAttachSnapshotExpressionsMatch(t *testing.T) {
	schema := func() *metadata.SchemaMetadata {
		return &metadata.SchemaMetadata{
			Name: "public",
			Tables: []*metadata.TableMetadata{{
				Name: "p",
				Columns: []*metadata.ColumnMetadata{
					{Name: "k", Type: "integer", Nullable: true},
					{Name: "ts", Type: "timestamp without time zone", Nullable: true},
					{Name: "status", Type: "character varying(10)", Nullable: true},
				},
				CheckConstraints: []*metadata.CheckConstraintMetadata{
					{Name: "p_ts_check", Expression: "((ts >= '2024-01-01 00:00:00'::timestamp without time zone))"},
					{Name: "p_status_check", Expression: "(((status)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[])))"},
				},
				Partitions: []*metadata.TablePartitionMetadata{{
					Name:       "p_1",
					Type:       metadata.TablePartitionMetadata_RANGE,
					Expression: "RANGE (k)",
					Value:      "FOR VALUES FROM (1) TO (10)",
					CheckConstraints: []*metadata.CheckConstraintMetadata{
						{Name: "p_ts_check", Expression: "((ts >= '2024-01-01 00:00:00'::timestamp without time zone))"},
						{Name: "p_status_check", Expression: "(((status)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[])))"},
					},
					Indexes: []*metadata.IndexMetadata{
						{
							Name: "p_1_status_idx", Expressions: []string{"k"}, Type: "btree",
							Definition: "CREATE INDEX p_1_status_idx ON public.p_1 USING btree (k) WHERE ((status)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[]));",
						},
						{
							Name: "p_1_ts_idx", Expressions: []string{"k"}, Type: "btree",
							Definition: "CREATE INDEX p_1_ts_idx ON public.p_1 USING btree (k) WHERE (ts >= '2024-01-01 00:00:00'::timestamp without time zone);",
						},
					},
				}},
			}},
		}
	}
	const child = "CREATE TABLE c (k int, ts timestamp, status varchar(10), CONSTRAINT p_ts_check CHECK (ts >= '%s'), CONSTRAINT p_status_check CHECK (status IN (%s))); ALTER TABLE p ATTACH PARTITION c FOR VALUES FROM (10) TO (20)"
	tests := []struct {
		name, sql, code string
	}{
		{"check", fmt.Sprintf(child, "2024-01-01", "'a', 'b'"), ""},
		{"check IN list of other values", fmt.Sprintf(child, "2024-01-01", "'a', 'c'"), CodeDatatypeMismatch},
		{"index IN list", "CREATE INDEX p_idx ON ONLY p (k) WHERE status IN ('a', 'b'); ALTER INDEX p_idx ATTACH PARTITION p_1_status_idx", ""},
		{"index IN list of other values", "CREATE INDEX p_idx ON ONLY p (k) WHERE status IN ('a', 'c'); ALTER INDEX p_idx ATTACH PARTITION p_1_status_idx", CodeInvalidObjectDefinition},
		{"index timestamp", "CREATE INDEX p_idx ON ONLY p (k) WHERE ts >= '2024-01-01'; ALTER INDEX p_idx ATTACH PARTITION p_1_ts_idx", ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				c.SetSearchPath([]string{"public"})
				report, err := c.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{schema()}}, LoadMetadataOptions{Full: true})
				if err != nil {
					t.Fatalf("LoadMetadata: %v", err)
				}
				requireCleanReport(t, report)
				err = execSQLErr(c, tt.sql)
				if tt.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, tt.code)
			})
		}
	}
}
