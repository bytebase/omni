package catalog

import (
	"fmt"
	"testing"
)

// TestPartitionIndexKeyMatch holds a unique index, key or exclusion
// constraint on a partitioned table to PostgreSQL 12.22's and 18.7's
// answers: each partition key column must be a key column under the same
// collation, compared with equality. Before 18 a unique index other than
// btree's is refused, and an operator class whose family has no equality
// operator leaves its column unmatched; 18 refuses that class itself. LIKE
// copies each column's collation, and LIKE ... INCLUDING INDEXES copies an
// index onto a partitioned table under the same checks, and before 17 refuses an exclusion constraint there. Before
// 17, CREATE INDEX copying a whole-row index onto a partition fails with an
// internal error.
func TestPartitionIndexKeyMatch(t *testing.T) {
	const setup = `CREATE TABLE tp (a integer, b text, k integer) PARTITION BY RANGE (k);
CREATE TABLE tp1 PARTITION OF tp FOR VALUES FROM (0) TO (100);
CREATE TABLE tc (a integer, b text COLLATE "C") PARTITION BY LIST (b);
CREATE TABLE tcp (a integer, b text COLLATE "C") PARTITION BY LIST (b COLLATE "POSIX");
CREATE TABLE t_exclude (a integer, b text, CONSTRAINT ex_a EXCLUDE (a WITH =));
CREATE TABLE t_range_excl (r int4range, b text, CONSTRAINT ex_r EXCLUDE USING gist (r WITH &&));
CREATE TABLE t_uniq_src (a integer, b integer, UNIQUE (a));`
	const noEq = "CREATE OPERATOR CLASS opc_noeq FOR TYPE integer USING btree AS OPERATOR 1 <, OPERATOR 5 >, FUNCTION 1 btint4cmp(integer, integer); "
	const am2 = "CREATE ACCESS METHOD am2 TYPE INDEX HANDLER bthandler; "
	const opc4 = "CREATE OPERATOR CLASS opc4 DEFAULT FOR TYPE integer USING am2 AS OPERATOR 1 <, OPERATOR 2 <=, OPERATOR 3 =, OPERATOR 4 >=, OPERATOR 5 >, FUNCTION 1 btint4cmp(integer, integer); "
	type want struct{ code, message string }
	ok := want{}
	lacks := func(kind, table, col string) want {
		return want{CodeFeatureNotSupported, fmt.Sprintf("unique constraint on partitioned table must include all partitioning columns\nDetail: %s constraint on table %q lacks column %q which is part of the partition key.", kind, table, col)}
	}
	otherAM := want{CodeFeatureNotSupported, `cannot match partition key to an index using access method "am2"`}
	exclusionRefused := want{CodeFeatureNotSupported, `cannot create exclusion constraints on partitioned table "lp"`}
	wholeRow12 := want{CodeInternalError, "cannot convert whole-row table reference"}
	wholeRow18 := want{CodeFeatureNotSupported, "cannot convert whole-row table reference\nDetail: Index \"ix\" contains a whole-row table reference."}
	tests := []struct {
		name, sql  string
		pg12, pg18 want
	}{
		{"unique collation", `CREATE UNIQUE INDEX ix ON tc (b COLLATE "POSIX")`, lacks("UNIQUE", "tc", "b"), lacks("UNIQUE", "tc", "b")},
		{"unique collation same", `CREATE UNIQUE INDEX ix ON tc (b COLLATE "C")`, ok, ok},
		{"unique collation default", `CREATE UNIQUE INDEX ix ON tc (b COLLATE "default")`, lacks("UNIQUE", "tc", "b"), lacks("UNIQUE", "tc", "b")},
		{"unique user collation", `CREATE COLLATION c2 FROM "C"; CREATE UNIQUE INDEX ix ON tc (b COLLATE c2)`, lacks("UNIQUE", "tc", "b"), lacks("UNIQUE", "tc", "b")},
		{"partition key collation", `CREATE UNIQUE INDEX ix ON tcp (b)`, lacks("UNIQUE", "tcp", "b"), lacks("UNIQUE", "tcp", "b")},
		{"partition key collation matched", `CREATE UNIQUE INDEX ix ON tcp (b COLLATE "POSIX")`, ok, ok},
		{"primary key under the partition key collation", `ALTER TABLE tcp ADD PRIMARY KEY (b)`, lacks("PRIMARY KEY", "tcp", "b"), lacks("PRIMARY KEY", "tcp", "b")},
		{"unique constraint under the partition key collation", `ALTER TABLE tcp ADD UNIQUE (b)`, lacks("UNIQUE", "tcp", "b"), lacks("UNIQUE", "tcp", "b")},
		{"unique constraint in CREATE TABLE", `CREATE TABLE x (b text COLLATE "C", UNIQUE (b)) PARTITION BY LIST (b COLLATE "POSIX")`, lacks("UNIQUE", "x", "b"), lacks("UNIQUE", "x", "b")},
		{"no equality operator", noEq + "CREATE UNIQUE INDEX ix ON tp (k opc_noeq)", lacks("UNIQUE", "tp", "k"),
			want{CodeUndefinedObject, "could not identify an equality operator for type integer\nDetail: There is no suitable operator in operator family \"opc_noeq\" for access method \"btree\"."}},
		{"no equality operator off the key", noEq + "CREATE UNIQUE INDEX ix ON tp (k, a opc_noeq)", ok, ok},
		{"equality operator in another family", "CREATE OPERATOR FAMILY fam2 USING btree; CREATE OPERATOR CLASS opc_eq2 FOR TYPE integer USING btree FAMILY fam2 AS OPERATOR 1 <, OPERATOR 3 =, OPERATOR 5 >, FUNCTION 1 btint4cmp(integer, integer); CREATE UNIQUE INDEX ix ON tp (k opc_eq2)", ok, ok},
		{"other access method", am2 + opc4 + "CREATE UNIQUE INDEX ix ON tp USING am2 (k)", otherAM, ok},
		{"other access method missing the key", am2 + opc4 + "CREATE UNIQUE INDEX ix ON tp USING am2 (a)", otherAM, lacks("UNIQUE", "tp", "k")},
		{"other access method on an expression key", am2 + opc4 + "CREATE TABLE te (a integer) PARTITION BY RANGE ((a + 0)); CREATE UNIQUE INDEX ix ON te USING am2 (a)", otherAM,
			want{CodeFeatureNotSupported, "unsupported UNIQUE constraint with partition key definition\nDetail: UNIQUE constraints cannot be used when partition keys include expressions."}},
		{"other access method without equality", am2 + "CREATE OPERATOR CLASS opc4 DEFAULT FOR TYPE integer USING am2 AS OPERATOR 1 <, OPERATOR 5 >, FUNCTION 1 btint4cmp(integer, integer); CREATE UNIQUE INDEX ix ON tp USING am2 (k)", otherAM,
			want{CodeUndefinedObject, "could not identify an equality operator for type integer\nDetail: There is no suitable operator in operator family \"opc4\" for access method \"am2\"."}},
		{"LIKE exclusion", "CREATE TABLE lp (LIKE t_exclude INCLUDING INDEXES) PARTITION BY RANGE (a)", exclusionRefused, ok},
		{"LIKE exclusion non-equal", "CREATE TABLE lp (LIKE t_range_excl INCLUDING INDEXES) PARTITION BY RANGE (r)", exclusionRefused,
			want{CodeFeatureNotSupported, `cannot match partition key to index on column "r" using non-equal operator "&&"`}},
		{"LIKE exclusion missing the key", "CREATE TABLE lp (LIKE t_exclude INCLUDING INDEXES) PARTITION BY RANGE (b)", exclusionRefused, lacks("EXCLUDE", "lp", "b")},
		{"LIKE unique missing the key", "CREATE TABLE lp (LIKE t_uniq_src INCLUDING INDEXES) PARTITION BY RANGE (b)", lacks("UNIQUE", "lp", "b"), lacks("UNIQUE", "lp", "b")},
		{"LIKE unique", "CREATE TABLE lp (LIKE t_uniq_src INCLUDING INDEXES) PARTITION BY RANGE (a)", ok, ok},
		{"LIKE unique on an expression key", "CREATE TABLE lp (LIKE t_uniq_src INCLUDING INDEXES) PARTITION BY RANGE ((a + 0))",
			want{CodeFeatureNotSupported, "unsupported UNIQUE constraint with partition key definition\nDetail: UNIQUE constraints cannot be used when partition keys include expressions."},
			want{CodeFeatureNotSupported, "unsupported UNIQUE constraint with partition key definition\nDetail: UNIQUE constraints cannot be used when partition keys include expressions."}},
		{"LIKE exclusion after a bad column type", "CREATE TABLE lp (LIKE t_exclude INCLUDING INDEXES, c nosuchtype) PARTITION BY RANGE (a)",
			want{CodeUndefinedObject, `type "nosuchtype" does not exist`}, want{CodeUndefinedObject, `type "nosuchtype" does not exist`}},
		{"exclusion under the partition key's collation", `ALTER TABLE tcp ADD EXCLUDE USING btree (b COLLATE "POSIX" WITH =)`,
			want{CodeFeatureNotSupported, "exclusion constraints are not supported on partitioned tables"}, ok},
		{"LIKE exclusion under the partition key's collation", `CREATE TABLE src (b text COLLATE "C", EXCLUDE USING btree (b COLLATE "POSIX" WITH =)); CREATE TABLE lp (LIKE src INCLUDING INDEXES) PARTITION BY LIST (b COLLATE "POSIX")`,
			exclusionRefused, ok},
		{"LIKE unique index under the partition key's collation", `CREATE TABLE src (b text COLLATE "C"); CREATE UNIQUE INDEX ON src (b COLLATE "POSIX"); CREATE TABLE lp (LIKE src INCLUDING INDEXES) PARTITION BY LIST (b COLLATE "POSIX")`, ok, ok},
		{"LIKE unique index under another collation", `CREATE TABLE src (b text COLLATE "C"); CREATE UNIQUE INDEX ON src (b COLLATE "POSIX"); CREATE TABLE lp (LIKE src INCLUDING INDEXES) PARTITION BY LIST (b)`,
			lacks("UNIQUE", "lp", "b"), lacks("UNIQUE", "lp", "b")},
		{"LIKE copies the column's collation to a primary key", `CREATE TABLE src (code text COLLATE "C" PRIMARY KEY, n int); CREATE TABLE lp (LIKE src INCLUDING ALL) PARTITION BY LIST (code COLLATE "C")`, ok, ok},
		{"LIKE copies the column's collation to the partition key", `CREATE TABLE src (code text COLLATE "C" PRIMARY KEY, n int); CREATE TABLE lp (LIKE src) PARTITION BY LIST (code); CREATE UNIQUE INDEX ON lp (code COLLATE "C")`, ok, ok},
		{"LIKE column's collation under another partition key collation", `CREATE TABLE src (code text COLLATE "C" PRIMARY KEY, n int); CREATE TABLE lp (LIKE src) PARTITION BY LIST (code COLLATE "POSIX"); CREATE UNIQUE INDEX ON lp (code)`,
			lacks("UNIQUE", "lp", "code"), lacks("UNIQUE", "lp", "code")},
		{"partitioned partition under the index's collation", `CREATE TABLE p (b text COLLATE "C", k int) PARTITION BY LIST (k); CREATE UNIQUE INDEX ON p (k, b COLLATE "POSIX"); CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b COLLATE "POSIX")`, ok, ok},
		{"partitioned partition under another collation", `CREATE TABLE p (b text COLLATE "C", k int) PARTITION BY LIST (k); CREATE UNIQUE INDEX ON p (k, b COLLATE "POSIX"); CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b)`,
			lacks("UNIQUE", "q", "b"), lacks("UNIQUE", "q", "b")},
		{"index on a tree under the partition key's collation", `CREATE TABLE p (b text COLLATE "C", k int) PARTITION BY LIST (k); CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b COLLATE "POSIX"); CREATE UNIQUE INDEX ON p (k, b COLLATE "POSIX")`, ok, ok},
		{"index on a tree under another collation", `CREATE TABLE p (b text COLLATE "C", k int) PARTITION BY LIST (k); CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b COLLATE "POSIX"); CREATE UNIQUE INDEX ON p (k, b)`,
			lacks("UNIQUE", "q", "b"), lacks("UNIQUE", "q", "b")},
		{"whole row", "CREATE INDEX ix ON tp ((tp))", wholeRow12, wholeRow18},
		{"whole row predicate", "CREATE INDEX ix ON tp (a) WHERE tp IS NOT NULL", wholeRow12, wholeRow18},
		{"whole row without partitions", "CREATE TABLE tq (a int) PARTITION BY RANGE (a); CREATE INDEX ix ON tq ((tq))", ok, ok},
		{"whole row attached", "CREATE TABLE tq (a int) PARTITION BY RANGE (a); CREATE INDEX ix ON tq ((tq)); CREATE TABLE tq1 (a int); ALTER TABLE tq ATTACH PARTITION tq1 FOR VALUES FROM (0) TO (1)", wholeRow18, wholeRow18},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				w := tt.pg18
				if v == PG12 {
					w = tt.pg12
				}
				err := execSQLErr(c, tt.sql)
				if w.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, w.code)
				if e, ok := err.(*Error); ok && e.Message != w.message {
					t.Fatalf("message: got %q, want %q", e.Message, w.message)
				}
			})
		}
	}
}

// TestLikePartitionIndexRefusalChangesNothing: a CREATE TABLE ... LIKE
// refused for the index it copies onto the partitioned table leaves no
// table behind, as PostgreSQL rolls the statement back.
func TestLikePartitionIndexRefusalChangesNothing(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, "CREATE TABLE src (a integer, b integer, UNIQUE (a))")
			assertCode(t, execSQLErr(c, "CREATE TABLE lp (LIKE src INCLUDING INDEXES) PARTITION BY RANGE (b)"), CodeFeatureNotSupported)
			if c.GetRelation("public", "lp") != nil {
				t.Fatal("the refused table was kept")
			}
			execSQL(t, c, "CREATE TABLE lp (LIKE src INCLUDING INDEXES) PARTITION BY RANGE (a)")
		})
	}
}
