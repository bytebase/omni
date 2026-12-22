package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestIndexAccessMethodFeatures holds what an index's access method can
// build to PostgreSQL 12.22's and 18.7's answers: DefineIndex asks the
// method's handler whether it takes a unique index, INCLUDE columns, more
// than one key column and an exclusion constraint, ComputeIndexAttrs
// whether a key column may be ordered, and rtree, which PostgreSQL no
// longer has, is gist. An access method made on a built-in handler answers
// as that handler does.
func TestIndexAccessMethodFeatures(t *testing.T) {
	const setup = `CREATE TABLE t (a integer, b text, r int4range, p point, v tsvector);
CREATE VIEW vw AS SELECT * FROM t;`
	cols := make([]string, 33)
	keys := make([]string, 33)
	excl := make([]string, 33)
	for i := range cols {
		cols[i] = fmt.Sprintf("c%d int", i)
		keys[i] = fmt.Sprintf("c%d", i)
		excl[i] = fmt.Sprintf("c%d WITH =", i)
	}
	wide := "CREATE TABLE w (" + strings.Join(cols, ", ") + ");"
	a33 := strings.TrimSuffix(strings.Repeat("a, ", 33), ", ")
	type want struct{ code, message string }
	ok := want{}
	tests := []struct {
		name, sql  string
		pg12, pg18 want
	}{
		{"rtree is gist", "CREATE INDEX ix ON t USING rtree (r)", ok, ok},
		{"rtree unique names gist", "CREATE UNIQUE INDEX ix ON t USING rtree (r)",
			want{CodeFeatureNotSupported, `access method "gist" does not support unique indexes`},
			want{CodeFeatureNotSupported, `access method "gist" does not support unique indexes`}},
		{"rtree exclusion is gist", "ALTER TABLE t ADD CONSTRAINT ex EXCLUDE USING rtree (r WITH &&)", ok, ok},
		{"rtree exclusion in CREATE TABLE", "CREATE TABLE t2 (r int4range, EXCLUDE USING rtree (r WITH &&))", ok, ok},
		{"an access method named rtree", "CREATE ACCESS METHOD rtree TYPE INDEX HANDLER bthandler; CREATE INDEX ix ON t USING rtree (r)",
			want{CodeUndefinedObject, `data type int4range has no default operator class for access method "rtree"`},
			want{CodeUndefinedObject, `data type int4range has no default operator class for access method "rtree"`}},
		{"unique hash", "CREATE UNIQUE INDEX ix ON t USING hash (a)",
			want{CodeFeatureNotSupported, `access method "hash" does not support unique indexes`},
			want{CodeFeatureNotSupported, `access method "hash" does not support unique indexes`}},
		{"unique spgist", "CREATE UNIQUE INDEX ix ON t USING spgist (r)",
			want{CodeFeatureNotSupported, `access method "spgist" does not support unique indexes`},
			want{CodeFeatureNotSupported, `access method "spgist" does not support unique indexes`}},
		{"unique brin", "CREATE UNIQUE INDEX ix ON t USING brin (a)",
			want{CodeFeatureNotSupported, `access method "brin" does not support unique indexes`},
			want{CodeFeatureNotSupported, `access method "brin" does not support unique indexes`}},
		{"unique before include", "CREATE UNIQUE INDEX ix ON t USING hash (a) INCLUDE (b)",
			want{CodeFeatureNotSupported, `access method "hash" does not support unique indexes`},
			want{CodeFeatureNotSupported, `access method "hash" does not support unique indexes`}},
		{"unique before a missing column", "CREATE UNIQUE INDEX ix ON t USING hash (nosuch)",
			want{CodeFeatureNotSupported, `access method "hash" does not support unique indexes`},
			want{CodeFeatureNotSupported, `access method "hash" does not support unique indexes`}},
		{"include spgist", "CREATE INDEX ix ON t USING spgist (r) INCLUDE (a)",
			want{CodeFeatureNotSupported, `access method "spgist" does not support included columns`}, ok},
		{"include gist", "CREATE INDEX ix ON t USING gist (r) INCLUDE (a)", ok, ok},
		{"include hash", "CREATE INDEX ix ON t USING hash (a) INCLUDE (b)",
			want{CodeFeatureNotSupported, `access method "hash" does not support included columns`},
			want{CodeFeatureNotSupported, `access method "hash" does not support included columns`}},
		{"include brin", "CREATE INDEX ix ON t USING brin (a) INCLUDE (b)",
			want{CodeFeatureNotSupported, `access method "brin" does not support included columns`},
			want{CodeFeatureNotSupported, `access method "brin" does not support included columns`}},
		{"multicolumn spgist", "CREATE INDEX ix ON t USING spgist (r, p)",
			want{CodeFeatureNotSupported, `access method "spgist" does not support multicolumn indexes`},
			want{CodeFeatureNotSupported, `access method "spgist" does not support multicolumn indexes`}},
		{"include before multicolumn", "CREATE INDEX ix ON t USING spgist (r, p) INCLUDE (a)",
			want{CodeFeatureNotSupported, `access method "spgist" does not support included columns`},
			want{CodeFeatureNotSupported, `access method "spgist" does not support multicolumn indexes`}},
		{"order hash", "CREATE INDEX ix ON t USING hash (a DESC)",
			want{CodeFeatureNotSupported, `access method "hash" does not support ASC/DESC options`},
			want{CodeFeatureNotSupported, `access method "hash" does not support ASC/DESC options`}},
		{"explicit ASC on hash", "CREATE INDEX ix ON t USING hash (a ASC)",
			want{CodeFeatureNotSupported, `access method "hash" does not support ASC/DESC options`},
			want{CodeFeatureNotSupported, `access method "hash" does not support ASC/DESC options`}},
		{"nulls order hash", "CREATE INDEX ix ON t USING hash (a NULLS FIRST)",
			want{CodeFeatureNotSupported, `access method "hash" does not support NULLS FIRST/LAST options`},
			want{CodeFeatureNotSupported, `access method "hash" does not support NULLS FIRST/LAST options`}},
		{"order on a second gist column", "CREATE INDEX ix ON t USING gist (r, p DESC)",
			want{CodeFeatureNotSupported, `access method "gist" does not support ASC/DESC options`},
			want{CodeFeatureNotSupported, `access method "gist" does not support ASC/DESC options`}},
		{"nulls order gin", "CREATE INDEX ix ON t USING gin (v NULLS LAST)",
			want{CodeFeatureNotSupported, `access method "gin" does not support NULLS FIRST/LAST options`},
			want{CodeFeatureNotSupported, `access method "gin" does not support NULLS FIRST/LAST options`}},
		{"order of an expression", "CREATE INDEX ix ON t USING hash ((a + 1) DESC)",
			want{CodeFeatureNotSupported, `access method "hash" does not support ASC/DESC options`},
			want{CodeFeatureNotSupported, `access method "hash" does not support ASC/DESC options`}},
		{"operator class before order", "CREATE INDEX ix ON t USING hash (p DESC)",
			want{CodeUndefinedObject, `data type point has no default operator class for access method "hash"`},
			want{CodeUndefinedObject, `data type point has no default operator class for access method "hash"`}},
		{"too many columns", "CREATE INDEX ix ON t (" + a33 + ")",
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"},
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"}},
		{"too many columns before the relation kind", "CREATE INDEX ix ON vw (" + a33 + ")",
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"},
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"}},
		{"too many columns with INCLUDE", "CREATE INDEX ix ON t (" + strings.TrimSuffix(strings.Repeat("a, ", 30), ", ") + ") INCLUDE (a, a, a)",
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"},
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"}},
		{"too many columns in a unique constraint", wide + "ALTER TABLE w ADD UNIQUE (" + strings.Join(keys, ", ") + ")",
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"},
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"}},
		{"too many columns in an exclusion constraint", wide + "ALTER TABLE w ADD EXCLUDE USING btree (" + strings.Join(excl, ", ") + ")",
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"},
			want{CodeTooManyColumns, "cannot use more than 32 columns in an index"}},
		{"hash handler unique", "CREATE ACCESS METHOD myhash TYPE INDEX HANDLER hashhandler; CREATE UNIQUE INDEX ix ON t USING myhash (a)",
			want{CodeFeatureNotSupported, `access method "myhash" does not support unique indexes`},
			want{CodeFeatureNotSupported, `access method "myhash" does not support unique indexes`}},
		{"hash handler order", "CREATE ACCESS METHOD myhash TYPE INDEX HANDLER hashhandler; " +
			"CREATE OPERATOR CLASS oc DEFAULT FOR TYPE integer USING myhash AS OPERATOR 1 =, FUNCTION 1 hashint4(integer); " +
			"CREATE INDEX ix ON t USING myhash (a DESC)",
			want{CodeFeatureNotSupported, `access method "myhash" does not support ASC/DESC options`},
			want{CodeFeatureNotSupported, `access method "myhash" does not support ASC/DESC options`}},
		{"spgist handler multicolumn", "CREATE ACCESS METHOD myspg TYPE INDEX HANDLER spghandler; CREATE INDEX ix ON t USING myspg (a, b)",
			want{CodeFeatureNotSupported, `access method "myspg" does not support multicolumn indexes`},
			want{CodeFeatureNotSupported, `access method "myspg" does not support multicolumn indexes`}},
		{"spgist handler include", "CREATE ACCESS METHOD myspg TYPE INDEX HANDLER spghandler; CREATE INDEX ix ON t USING myspg (a) INCLUDE (b)",
			want{CodeFeatureNotSupported, `access method "myspg" does not support included columns`},
			want{CodeUndefinedObject, `data type integer has no default operator class for access method "myspg"`}},
		{"gin handler exclusion", "CREATE ACCESS METHOD mygin TYPE INDEX HANDLER ginhandler; ALTER TABLE t ADD EXCLUDE USING mygin (a WITH =)",
			want{CodeFeatureNotSupported, `access method "mygin" does not support exclusion constraints`},
			want{CodeFeatureNotSupported, `access method "mygin" does not support exclusion constraints`}},
		{"exclusion include on hash", "ALTER TABLE t ADD EXCLUDE USING hash (a WITH =) INCLUDE (b)",
			want{CodeFeatureNotSupported, `access method "hash" does not support included columns`},
			want{CodeFeatureNotSupported, `access method "hash" does not support included columns`}},
		{"exclusion multicolumn on spgist", "ALTER TABLE t ADD EXCLUDE USING spgist (r WITH &&, p WITH ~=)",
			want{CodeFeatureNotSupported, `access method "spgist" does not support multicolumn indexes`},
			want{CodeFeatureNotSupported, `access method "spgist" does not support multicolumn indexes`}},
		{"exclusion include on gin", "ALTER TABLE t ADD EXCLUDE USING gin (v WITH =) INCLUDE (a)",
			want{CodeFeatureNotSupported, `access method "gin" does not support included columns`},
			want{CodeFeatureNotSupported, `access method "gin" does not support included columns`}},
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

// TestRtreeIndexIsGist holds the index CREATE INDEX ... USING rtree makes
// to PostgreSQL 12.22's and 18.7's: a gist index, with a notice.
func TestRtreeIndexIsGist(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, "CREATE TABLE t (r int4range)")
			results, err := c.Exec("CREATE INDEX ix ON t USING rtree (r)", nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(results) != 1 || results[0].Error != nil {
				t.Fatalf("results: %+v", results)
			}
			const notice = `substituting access method "gist" for obsolete method "rtree"`
			if ws := results[0].Warnings; len(ws) != 1 || ws[0].Message != notice {
				t.Fatalf("warnings: got %+v, want %q", ws, notice)
			}
			idx := c.GetSchema("public").Indexes["ix"]
			if idx == nil || idx.AccessMethod != "gist" {
				t.Fatalf("index: got %+v, want a gist index", idx)
			}
		})
	}
}
