package catalog

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// conversionLong is a name of NAMEDATALEN-1 bytes, which a longer name is
// truncated to.
var conversionLong = strings.Repeat("c", 63)

// conversionFixture is what each conversion case runs on: in schema cvs,
// conversions c1 and c2 from UTF8 to LATIN1, neither the default; f5 and
// f6, PostgreSQL's UTF8 to LATIN1 conversion function under other names,
// with the arguments a conversion function takes before 14 and from 14;
// an empty schema cvs2; and role cvr_r.
var conversionFixture = []string{
	`CREATE ROLE cvr_r`,
	`CREATE SCHEMA cvs`,
	`CREATE SCHEMA cvs2`,
	`CREATE FUNCTION cvs.f5(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'`,
	`CREATE FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'`,
	`CREATE CONVERSION cvs.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`,
	`CREATE CONVERSION cvs.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`,
}

// conversionOfF5 and conversionOfF6 make conversion cvs.cf of f5, which
// takes on 12 and 13, or of f6, which takes from 14.
const (
	conversionOfF5 = `CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5`
	conversionOfF6 = `CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6`
)

// TestConversions holds the statements that create, alter and drop a
// conversion, on a catalog that is not a snapshot, to what each release's
// pinned server does: each case runs in a transaction it rolls back, after
// setup, on conversionFixture.
func TestConversions(t *testing.T) {
	runRolledBackCases(t, conversionFixture, []tsearchCase{
		// CREATE [DEFAULT] CONVERSION.
		{name: "create", sql: `CREATE CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.exists", sql: `CREATE CONVERSION cvs.c1 FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8`},
		{name: "create.builtin", sql: `CREATE CONVERSION pg_catalog.utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.builtin_name", sql: `CREATE CONVERSION utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.builtin_12", sql: `CREATE CONVERSION pg_catalog.ascii_to_mic FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.long", setup: []string{`CREATE CONVERSION cvs.` + conversionLong + ` FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
			sql: `CREATE CONVERSION cvs.` + conversionLong + `x FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.default", sql: `CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.default_exists", setup: []string{`CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
			sql: `CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.default_alias", setup: []string{`CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
			sql: `CREATE DEFAULT CONVERSION cvs.cn FOR 'unicode' TO 'iso_8859_1' FROM utf8_to_iso8859_1`},
		{name: "create.default_other_pair", setup: []string{`CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
			sql: `CREATE DEFAULT CONVERSION cvs.cn FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8`},
		{name: "create.default_other_schema", setup: []string{`CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
			sql: `CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.default_catalog", sql: `CREATE DEFAULT CONVERSION pg_catalog.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.default_dropped", setup: []string{`CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, `DROP CONVERSION cvs.cd`},
			sql: `CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.default_moved", setup: []string{`CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, `ALTER CONVERSION cvs.cd SET SCHEMA cvs2`},
			sql: `CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "create.function_14", sql: conversionOfF6},
		{name: "create.function_12", sql: conversionOfF5},

		// DROP.
		{name: "drop", sql: `DROP CONVERSION cvs.c1`},
		{name: "drop.both", sql: `DROP CONVERSION cvs.c1, cvs.c2 CASCADE`},
		{name: "drop.missing", sql: `DROP CONVERSION cvs.no_such_conversion`},
		{name: "drop.missing_if_exists", sql: `DROP CONVERSION IF EXISTS cvs.no_such_conversion`},
		{name: "drop.schema_missing", sql: `DROP CONVERSION no_such_schema.c1`},
		{name: "drop.schema_missing_if_exists", sql: `DROP CONVERSION IF EXISTS no_such_schema.c1`},
		{name: "drop.pinned", sql: `DROP CONVERSION utf8_to_koi8_r`},
		{name: "drop.pinned_cascade", sql: `DROP CONVERSION pg_catalog.utf8_to_koi8_r CASCADE`},
		{name: "drop.pinned_12", sql: `DROP CONVERSION ascii_to_mic`},
		{name: "drop.pinned_renamed", setup: []string{`ALTER CONVERSION utf8_to_koi8_r RENAME TO cn`}, sql: `DROP CONVERSION cn`},
		{name: "drop.pinned_and_other", sql: `DROP CONVERSION cvs.c1, utf8_to_koi8_r`},
		{name: "drop.search_path", setup: []string{`SET search_path = cvs`}, sql: `DROP CONVERSION c1`},
		{name: "drop.temp_schema", setup: []string{`CREATE CONVERSION pg_temp.ct FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, `SET search_path = pg_temp, cvs`}, sql: `DROP CONVERSION ct`},
		{name: "drop.function_14", setup: []string{conversionOfF6}, sql: `DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean)`},
		{name: "drop.function_12", setup: []string{conversionOfF5}, sql: `DROP FUNCTION cvs.f5(integer, integer, cstring, internal, integer)`},
		{name: "drop.function_cascade_14", setup: []string{conversionOfF6, `DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) CASCADE`}, sql: `COMMENT ON CONVERSION cvs.cf IS 'x'`},
		{name: "drop.function_cascade_12", setup: []string{conversionOfF5, `DROP FUNCTION cvs.f5(integer, integer, cstring, internal, integer) CASCADE`}, sql: `COMMENT ON CONVERSION cvs.cf IS 'x'`},

		// RENAME, SET SCHEMA, OWNER TO and COMMENT.
		{name: "rename", sql: `ALTER CONVERSION cvs.c1 RENAME TO cn`},
		{name: "rename.collision", sql: `ALTER CONVERSION cvs.c1 RENAME TO c2`},
		{name: "rename.self", sql: `ALTER CONVERSION cvs.c1 RENAME TO c1`},
		{name: "rename.missing", sql: `ALTER CONVERSION cvs.no_such_conversion RENAME TO cn`},
		{name: "rename.long", setup: []string{`CREATE CONVERSION cvs.` + conversionLong + ` FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
			sql: `ALTER CONVERSION cvs.c1 RENAME TO ` + conversionLong + `x`},
		{name: "rename.builtin", sql: `ALTER CONVERSION utf8_to_koi8_r RENAME TO cn`},
		{name: "rename.builtin_collision", sql: `ALTER CONVERSION utf8_to_koi8_r RENAME TO koi8_r_to_utf8`},
		{name: "rename.old_name", setup: []string{`ALTER CONVERSION cvs.c1 RENAME TO cn`}, sql: `DROP CONVERSION cvs.c1`},
		{name: "schema", sql: `ALTER CONVERSION cvs.c1 SET SCHEMA cvs2`},
		{name: "schema.collision", setup: []string{`CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`}, sql: `ALTER CONVERSION cvs.c1 SET SCHEMA cvs2`},
		{name: "schema.same", sql: `ALTER CONVERSION cvs.c1 SET SCHEMA cvs`},
		{name: "schema.missing", sql: `ALTER CONVERSION cvs.no_such_conversion SET SCHEMA cvs2`},
		{name: "schema.missing_schema", sql: `ALTER CONVERSION cvs.c1 SET SCHEMA no_such_schema`},
		{name: "schema.temp", sql: `ALTER CONVERSION cvs.c1 SET SCHEMA pg_temp`},
		{name: "schema.default_collision", setup: []string{`CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, `CREATE DEFAULT CONVERSION cvs2.cd2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
			sql: `ALTER CONVERSION cvs.cd SET SCHEMA cvs2`},
		{name: "owner", sql: `ALTER CONVERSION cvs.c1 OWNER TO cvr_r`},
		{name: "owner.role_missing", sql: `ALTER CONVERSION cvs.c1 OWNER TO no_such_role`},
		{name: "owner.missing", sql: `ALTER CONVERSION cvs.no_such_conversion OWNER TO cvr_r`},
		{name: "owner.drop_owned", setup: []string{`ALTER CONVERSION cvs.c1 OWNER TO cvr_r`, `DROP OWNED BY cvr_r`}, sql: `COMMENT ON CONVERSION cvs.c1 IS 'x'`},
		{name: "owner.drop_owned_pinned", setup: []string{`ALTER CONVERSION utf8_to_koi8_r OWNER TO cvr_r`}, sql: `DROP OWNED BY cvr_r`},
		{name: "owner.drop_role", setup: []string{`ALTER CONVERSION cvs.c1 OWNER TO cvr_r`}, sql: `DROP ROLE cvr_r`},
		{name: "owner.reassign", setup: []string{`ALTER CONVERSION cvs.c1 OWNER TO cvr_r`, `REASSIGN OWNED BY cvr_r TO CURRENT_USER`}, sql: `DROP ROLE cvr_r`},
		{name: "comment", sql: `COMMENT ON CONVERSION cvs.c1 IS 'x'`},
		{name: "comment.missing", sql: `COMMENT ON CONVERSION cvs.no_such_conversion IS 'x'`},
		{name: "comment.builtin", sql: `COMMENT ON CONVERSION utf8_to_koi8_r IS 'x'`},
		{name: "comment.builtin_12", sql: `COMMENT ON CONVERSION utf8_to_ascii IS 'x'`},

		// DROP SCHEMA.
		{name: "drop_schema", setup: []string{`CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`}, sql: `DROP SCHEMA cvs2`},
		{name: "drop_schema.pinned", setup: []string{`ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2`}, sql: `DROP SCHEMA cvs2 CASCADE`},
		{name: "drop_schema.pinned_restrict", setup: []string{`ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2`}, sql: `DROP SCHEMA cvs2`},
		{name: "drop_schema.cascade", setup: []string{`DROP SCHEMA cvs CASCADE`}, sql: `CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`},
		{name: "drop_schema.function", setup: []string{`CREATE CONVERSION cvs2.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6`, `DROP SCHEMA cvs CASCADE`}, sql: `COMMENT ON CONVERSION cvs2.cf IS 'x'`},

		// ALTER EXTENSION.
		{name: "extension.add", setup: []string{`CREATE EXTENSION hstore`}, sql: `ALTER EXTENSION hstore ADD CONVERSION cvs.c1`},
		{name: "extension.add_missing", setup: []string{`CREATE EXTENSION hstore`}, sql: `ALTER EXTENSION hstore ADD CONVERSION cvs.no_such_conversion`},
		{name: "extension.drop_not_member", setup: []string{`CREATE EXTENSION hstore`}, sql: `ALTER EXTENSION hstore DROP CONVERSION cvs.c1`},
		{name: "extension.member", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD CONVERSION cvs.c1`}, sql: `DROP CONVERSION cvs.c1`},
		{name: "extension.dropped_with", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD CONVERSION cvs.c1`, `DROP EXTENSION hstore`}, sql: `COMMENT ON CONVERSION cvs.c1 IS 'x'`},
		{name: "extension.pinned_member", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD CONVERSION utf8_to_koi8_r`}, sql: `DROP EXTENSION hstore`},
		{name: "extension.set_schema_collision", setup: []string{`CREATE EXTENSION hstore SCHEMA cvs2`, `CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, `ALTER EXTENSION hstore ADD CONVERSION cvs2.c1`},
			sql: `ALTER EXTENSION hstore SET SCHEMA cvs`},
		{name: "extension.set_schema", setup: []string{`CREATE EXTENSION hstore SCHEMA cvs2`, `CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, `ALTER EXTENSION hstore ADD CONVERSION cvs2.cn`, `ALTER EXTENSION hstore SET SCHEMA cvs`},
			sql: `DROP CONVERSION cvs.cn`},
	})
}

// TestConversionsUnknown holds what the catalog takes of conversions on a
// snapshot, which carries none: a name it does not hold is accepted. The
// conversions initdb makes, all pinned, and those the same catalog made
// are judged as anywhere else.
func TestConversionsUnknown(t *testing.T) {
	cases := []struct {
		setup []string
		sql   string
		want  string
	}{
		{sql: `DROP CONVERSION no_such_conversion`, want: "ok"},
		{sql: `ALTER CONVERSION no_such_conversion RENAME TO c2`, want: "ok"},
		{sql: `ALTER CONVERSION no_such_conversion SET SCHEMA public`, want: "ok"},
		{sql: `ALTER CONVERSION no_such_conversion OWNER TO CURRENT_USER`, want: "ok"},
		{sql: `COMMENT ON CONVERSION no_such_conversion IS 'x'`, want: "ok"},
		{sql: `ALTER EXTENSION plpgsql ADD CONVERSION no_such_conversion`, want: "ok"},
		{sql: `CREATE DEFAULT CONVERSION public.c FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, want: "ok"},
		{sql: `DROP CONVERSION utf8_to_koi8_r`, want: "2BP01"},
		{sql: `CREATE CONVERSION pg_catalog.utf8_to_koi8_r FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, want: "42710"},
		{sql: `CREATE DEFAULT CONVERSION pg_catalog.c FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, want: "42710"},
		{setup: []string{`CREATE CONVERSION public.c FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`}, sql: `CREATE CONVERSION public.c FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, want: "42710"},
		{setup: []string{`CREATE DEFAULT CONVERSION public.c FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`}, sql: `CREATE DEFAULT CONVERSION public.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1`, want: "42710"},
		{sql: `DROP CONVERSION no_such_schema.c`, want: "3F000"},
	}
	for _, tc := range cases {
		c, _ := loadSnapshot(t, true, &metadata.SchemaMetadata{Name: "public"})
		for _, stmt := range tc.setup {
			if err := execSQLErr(c, stmt); err != nil {
				t.Fatalf("snapshot: %s: %v", stmt, err)
			}
		}
		got := "ok"
		if err := execSQLErr(c, tc.sql); err != nil {
			got = errorVerdict(err)
		}
		if got != tc.want {
			t.Errorf("snapshot: %s: got %s, want %s", tc.sql, got, tc.want)
		}
	}
}
