package catalog

import "testing"

// TestExtensionControlPath holds extension_control_path to what PostgreSQL
// 18.7 answered: CREATE EXTENSION, ALTER EXTENSION UPDATE, and SET SCHEMA of
// an extension another requires read a control file, and refuse a path
// whose first directory is not absolute (42602); $system first finds a
// bundled extension, and a move no other extension requires reads none.
// 17 has no such parameter.
func TestExtensionControlPath(t *testing.T) {
	const fixture = `CREATE SCHEMA ext; CREATE SCHEMA ext_dest;`
	const relative = `SET extension_control_path = 'relative/path'; `
	cases := []struct {
		name, setup, sql, want string
	}{
		{"create_relative", relative, `CREATE EXTENSION pg_trgm SCHEMA ext`, "42602"},
		{"create_system_then_relative", `SET extension_control_path = '$system:relative/path'`, `CREATE EXTENSION pg_trgm SCHEMA ext`, "ok"},
		{"create_exists_relative", `CREATE EXTENSION pg_trgm SCHEMA ext; ` + relative, `CREATE EXTENSION pg_trgm SCHEMA ext`, "42710"},
		{"update_relative", `CREATE EXTENSION hstore SCHEMA ext; ` + relative, `ALTER EXTENSION hstore UPDATE TO '1.8'`, "42602"},
		{"set_schema_required_relative", `CREATE EXTENSION cube SCHEMA ext; CREATE EXTENSION earthdistance SCHEMA ext; ` + relative, `ALTER EXTENSION cube SET SCHEMA ext_dest`, "42602"},
		{"set_schema_alone_relative", `CREATE EXTENSION cube SCHEMA ext; ` + relative, `ALTER EXTENSION cube SET SCHEMA ext_dest`, "ok"},
	}
	for _, tc := range cases {
		c := NewWithVersion(PG18)
		execSQL(t, c, fixture)
		execSQL(t, c, tc.setup)
		got := "ok"
		res, err := c.Exec(tc.sql, nil)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		for _, r := range res {
			if r.Error != nil {
				got = errorVerdict(r.Error)
				break
			}
		}
		if got != tc.want {
			t.Errorf("%s: %s\n  got %s, want %s", tc.name, tc.sql, got, tc.want)
		}
	}
}
