package catalog

import "testing"

// TestOpenTable holds a FROM item and a statement's target to what
// PostgreSQL 12.22 and 18.7 answered: parserOpenTable reports a relation in
// a schema that does not exist as not found (42P01), and a composite type
// as no relation to open (42809).
func TestOpenTable(t *testing.T) {
	const fixture = `CREATE TABLE t (a int); CREATE TYPE comp AS (a int);`
	cases := []struct {
		name, sql, want string
	}{
		{"from_missing_schema", `CREATE VIEW v AS SELECT * FROM nosuch.t`, "42P01"},
		{"from_composite", `CREATE VIEW v AS SELECT * FROM comp`, "42809"},
		{"target_missing_schema", `CREATE RULE r AS ON INSERT TO t DO INSTEAD INSERT INTO nosuch.t2 VALUES (1)`, "42P01"},
		{"target_composite", `CREATE RULE r AS ON INSERT TO t DO INSTEAD INSERT INTO comp VALUES (1)`, "42809"},
		{"from_missing", `CREATE VIEW v AS SELECT * FROM nosuch_t`, "42P01"},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, fixture)
			got := "ok"
			res, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%s on %d: %v", tc.name, v, err)
			}
			for _, r := range res {
				if r.Error != nil {
					got = errorVerdict(r.Error)
					break
				}
			}
			if got != tc.want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, tc.want)
			}
		}
	}
}
