package catalog

import "testing"

// TestUserCatalogTableRewrite holds ALTER TABLE on a table with
// user_catalog_table on to what PostgreSQL 12.22, 15.20 and 18.7 answered: a
// subcommand that rewrites the table's rows into new storage is refused
// (0A000), and one that keeps them is not.
func TestUserCatalogTableRewrite(t *testing.T) {
	// unchecked marks a release a case's syntax does not exist on.
	const unchecked = "-"
	const fixture = `CREATE ACCESS METHOD heap2 TYPE TABLE HANDLER heap_tableam_handler;
CREATE TABLE t (a int, b text) WITH (user_catalog_table = true);
CREATE TABLE tg (a int, g int GENERATED ALWAYS AS (a * 2) STORED) WITH (user_catalog_table = true);
CREATE TABLE f (a int, b text) WITH (user_catalog_table = false);`
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"add_volatile_default", `ALTER TABLE t ADD COLUMN c timestamptz DEFAULT clock_timestamp()`, answers{{PG12, "0A000"}}},
		{"add_constant_default", `ALTER TABLE t ADD COLUMN c int DEFAULT 1`, answers{{PG12, "ok"}}},
		{"add_stable_default", `ALTER TABLE t ADD COLUMN c timestamptz DEFAULT now()`, answers{{PG12, "ok"}}},
		{"add_identity", `ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS IDENTITY`, answers{{PG12, "0A000"}}},
		{"add_stored", `ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS (a * 2) STORED`, answers{{PG12, "0A000"}}},
		{"alter_type_function", `ALTER TABLE t ALTER COLUMN a TYPE bigint`, answers{{PG12, "0A000"}}},
		{"alter_type_relabel", `ALTER TABLE t ALTER COLUMN b TYPE varchar`, answers{{PG12, "ok"}}},
		{"set_unlogged", `ALTER TABLE t SET UNLOGGED`, answers{{PG12, "0A000"}}},
		{"set_logged_same", `ALTER TABLE t SET LOGGED`, answers{{PG12, "ok"}}},
		{"not_catalog_alter_type", `ALTER TABLE f ALTER COLUMN a TYPE bigint`, answers{{PG12, "ok"}}},
		{"set_access_method_other", `ALTER TABLE t SET ACCESS METHOD heap2`, answers{{PG12, unchecked}, {PG15, "0A000"}}},
		{"set_access_method_same", `ALTER TABLE t SET ACCESS METHOD heap`, answers{{PG12, unchecked}, {PG15, "ok"}}},
		{"set_expression_stored", `ALTER TABLE tg ALTER COLUMN g SET EXPRESSION AS (a * 3)`, answers{{PG12, unchecked}, {PG18, "0A000"}}},
	}
	for _, tc := range cases {
		for v := PG12; v <= PG18; v++ {
			want := tc.want.at(v)
			if want == unchecked {
				continue
			}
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
			if got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}
}
