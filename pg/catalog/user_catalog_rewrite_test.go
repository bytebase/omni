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
		{"add_volatile_sql_default", `CREATE FUNCTION one() RETURNS int LANGUAGE sql VOLATILE AS 'SELECT 1'; ALTER TABLE t ADD COLUMN c int DEFAULT one()`, answers{{PG12, "ok"}}},
		{"add_strict_null_default", `ALTER TABLE t ADD COLUMN c bigint DEFAULT nextval(NULL::regclass)`, answers{{PG12, "ok"}}},
		{"add_volatile_in_expression", `ALTER TABLE t ADD COLUMN c double precision DEFAULT random() * 2`, answers{{PG12, "0A000"}}},
		{"add_identity", `ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS IDENTITY`, answers{{PG12, "0A000"}}},
		{"add_stored", `ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS (a * 2) STORED`, answers{{PG12, "0A000"}}},
		{"alter_type_function", `ALTER TABLE t ALTER COLUMN a TYPE bigint`, answers{{PG12, "0A000"}}},
		{"alter_type_relabel", `ALTER TABLE t ALTER COLUMN b TYPE varchar`, answers{{PG12, "ok"}}},
		{"alter_type_same_domain", `CREATE DOMAIN positive AS int CHECK (VALUE > 0); CREATE TABLE td (a positive) WITH (user_catalog_table = true); ALTER TABLE td ALTER COLUMN a TYPE positive`, answers{{PG12, "ok"}}},
		{"alter_type_into_domain", `CREATE DOMAIN positive AS int CHECK (VALUE > 0); ALTER TABLE t ALTER COLUMN a TYPE positive`, answers{{PG12, "0A000"}}},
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

	// A refused rewrite leaves the table as it was.
	c := NewWithVersion(PG18)
	execSQL(t, c, fixture)
	if err := execSQLErr(c, `ALTER TABLE t ALTER COLUMN a TYPE bigint`); err == nil {
		t.Fatal("ALTER TYPE of a user catalog table accepted")
	}
	if err := execSQLErr(c, `ALTER TABLE t SET UNLOGGED`); err == nil {
		t.Fatal("SET UNLOGGED of a user catalog table accepted")
	}
	rel := c.GetRelation("public", "t")
	if rel.Columns[0].TypeOID != INT4OID || rel.Persistence != 'p' {
		t.Errorf("after the refusals: a is %d, persistence %c; want int4, permanent", rel.Columns[0].TypeOID, rel.Persistence)
	}
}
