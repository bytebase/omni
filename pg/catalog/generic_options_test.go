package catalog

import (
	"slices"
	"testing"
)

// TestGenericOptionNames holds the OPTIONS of foreign-data wrappers, servers,
// user mappings and foreign tables to what PostgreSQL 12.22, 13.23 and 18.7
// answered: from 13 a name holding "=" is refused (22023) once every change
// is applied, and a held option's name is its text up to the first "=".
func TestGenericOptionNames(t *testing.T) {
	const fixture = `CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER s0 FOREIGN DATA WRAPPER w;
CREATE FOREIGN TABLE ft (a int) SERVER s0;`
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"server.create", `CREATE SERVER s FOREIGN DATA WRAPPER w OPTIONS ("a=b" '1')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"server.add", `ALTER SERVER s0 OPTIONS (ADD "x=y" '1')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"server.add_then_drop_missing", `ALTER SERVER s0 OPTIONS (ADD "x=y" '1', DROP nosuch)`, answers{{PG12, "42704"}}},
		{"server.add_twice", `ALTER SERVER s0 OPTIONS (ADD "x=y" '1', ADD "x=y" '2')`, answers{{PG12, "42710"}}},
		{"server.set_held_prefix", `CREATE SERVER s FOREIGN DATA WRAPPER w OPTIONS ("a=b" '1'); ALTER SERVER s OPTIONS (SET "a=b" '2')`, answers{{PG12, "42704"}, {PG13, "22023"}}},
		{"server.add_beside_held_prefix", `CREATE SERVER s FOREIGN DATA WRAPPER w OPTIONS ("a=b" '1'); ALTER SERVER s OPTIONS (ADD "a=b" '2'); ALTER SERVER s OPTIONS (SET a 'x')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"wrapper.create", `CREATE FOREIGN DATA WRAPPER w2 OPTIONS ("a=b" '1')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"wrapper.add", `ALTER FOREIGN DATA WRAPPER w OPTIONS (ADD "b=c" '1')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"mapping.create", `CREATE USER MAPPING FOR CURRENT_USER SERVER s0 OPTIONS ("a=b" '1')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"mapping.create_if_not_exists", `CREATE USER MAPPING IF NOT EXISTS FOR CURRENT_USER SERVER s0 OPTIONS ("a=b" '1')`, answers{{PG12, "ok"}}},
		{"mapping.add", `ALTER USER MAPPING FOR CURRENT_USER SERVER s0 OPTIONS (ADD "a=b" '1')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"mapping.set", `ALTER USER MAPPING FOR CURRENT_USER SERVER s0 OPTIONS (SET "a=b" '1')`, answers{{PG12, "42704"}}},
		{"mapping.drop", `ALTER USER MAPPING FOR CURRENT_USER SERVER s0 OPTIONS (DROP "a=b")`, answers{{PG12, "42704"}}},
		{"table.create", `CREATE FOREIGN TABLE ft2 (a int) SERVER s0 OPTIONS ("a=b" 'y')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"table.create_column", `CREATE FOREIGN TABLE ft2 (a int OPTIONS ("a=b" 'y')) SERVER s0`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"table.add_column", `ALTER FOREIGN TABLE ft ADD COLUMN c int OPTIONS ("x=y" '1')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"table.add", `ALTER FOREIGN TABLE ft OPTIONS (ADD "a=b" 'c')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
		{"table.column_add", `ALTER FOREIGN TABLE ft ALTER COLUMN a OPTIONS (ADD "a=b" 'c')`, answers{{PG12, "ok"}, {PG13, "22023"}}},
	}
	for _, tc := range cases {
		for v := PG12; v <= PG18; v++ {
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
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}

	// PostgreSQL 12.22 stores {a=x,a=b=2}: the first option is named "a",
	// so ADD "a=b" adds a second, and SET a changes the first.
	c := NewWithVersion(PG12)
	execSQL(t, c, fixture+`
CREATE SERVER s FOREIGN DATA WRAPPER w OPTIONS ("a=b" '1');
ALTER SERVER s OPTIONS (ADD "a=b" '2');
ALTER SERVER s OPTIONS (SET a 'x');`)
	if got, want := c.foreignServers["s"].Options, []string{"a=x", "a=b=2"}; !slices.Equal(got, want) {
		t.Errorf("server options on 12: got %v, want %v", got, want)
	}
}
