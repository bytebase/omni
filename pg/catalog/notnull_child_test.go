package catalog

import "testing"

// TestNotNullReachesChild holds a not-null constraint that reaches an
// inheritance child to what PostgreSQL 18.7 answered: SET NOT NULL names
// the parent's constraint free in the parent's schema and the child's takes
// that name, refused where another of the child's constraints holds it
// (42710); ALTER CONSTRAINT ... INHERIT gives the child the same name; and
// ADD COLUMN ... NOT NULL merging into a child's column refuses the child's
// NO INHERIT or NOT VALID constraint (55000) and keeps its name otherwise.
// 17.12 has no not-null constraints and takes the SET NOT NULL forms.
func TestNotNullReachesChild(t *testing.T) {
	const fixture = `CREATE SCHEMA shadow; CREATE TABLE p (a int, b text);`
	cases := []struct {
		name, sql string
		want17    string // "" where 17 cannot run the statement
		want18    string
		names     map[string]string // the constraint name each table holds on 18
		column    string
	}{
		{"set_not_null_child_other_schema", `CREATE TABLE shadow.c (CONSTRAINT p_a_not_null CHECK (b IS NOT NULL)) INHERITS (p); ALTER TABLE p ALTER COLUMN a SET NOT NULL`, "ok", "42710", nil, ""},
		{"set_not_null_child_same_schema", `CREATE TABLE c (CONSTRAINT p_a_not_null CHECK (b IS NOT NULL)) INHERITS (p); ALTER TABLE p ALTER COLUMN a SET NOT NULL`, "ok", "ok", map[string]string{"p": "p_a_not_null1", "c": "p_a_not_null1"}, "a"},
		{"alter_constraint_inherit_child_taken", `CREATE TABLE t (a int, b text, CONSTRAINT nn_a NOT NULL a NO INHERIT); CREATE TABLE shadow.c (CONSTRAINT nn_a CHECK (b IS NOT NULL)) INHERITS (t); ALTER TABLE t ALTER CONSTRAINT nn_a INHERIT`, "", "42710", nil, ""},
		{"add_column_merge_no_inherit", `CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD COLUMN x integer NOT NULL NO INHERIT; ALTER TABLE p ADD COLUMN x integer NOT NULL`, "", "55000", nil, ""},
		{"add_column_merge_not_valid", `CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD COLUMN x integer; ALTER TABLE c ADD CONSTRAINT nn NOT NULL x NOT VALID; ALTER TABLE p ADD COLUMN x integer NOT NULL`, "", "55000", nil, ""},
		{"add_column_merge_named", `CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD COLUMN x integer CONSTRAINT cnn NOT NULL; ALTER TABLE p ADD COLUMN x integer NOT NULL`, "ok", "ok", map[string]string{"p": "p_x_not_null", "c": "cnn"}, "x"},
		{"add_column_merge_plain", `CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD COLUMN x integer; ALTER TABLE p ADD COLUMN x integer NOT NULL`, "ok", "ok", map[string]string{"p": "p_x_not_null", "c": "p_x_not_null"}, "x"},
	}
	for _, tc := range cases {
		for _, run := range []struct {
			v    Version
			want string
		}{{PG17, tc.want17}, {PG18, tc.want18}} {
			if run.want == "" {
				continue
			}
			c := NewWithVersion(run.v)
			execSQL(t, c, fixture)
			got := "ok"
			res, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%s on %d: %v", tc.name, run.v, err)
			}
			for _, r := range res {
				if r.Error != nil {
					got = errorVerdict(r.Error)
					break
				}
			}
			if got != run.want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, run.v, got, run.want)
				continue
			}
			if run.v != PG18 {
				continue
			}
			for table, want := range tc.names {
				rel := c.GetRelation("public", table)
				if rel == nil {
					t.Fatalf("%s: no table %s", tc.name, table)
				}
				nn := c.findNotNullConstraint(rel, rel.Columns[rel.colByName[tc.column]].AttNum)
				if nn == nil || nn.Name != want {
					t.Errorf("%s: %s's not-null constraint %v, want %s", tc.name, table, nn, want)
				}
			}
		}
	}
}
