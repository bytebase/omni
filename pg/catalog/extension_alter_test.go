package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/stretchr/testify/require"
)

// TestAlterExtension checks ALTER EXTENSION UPDATE, ADD and DROP against
// what PostgreSQL 13.23, 16.16 and 18.7 answered for the same statements,
// each run on a fresh database after its setup.
func TestAlterExtension(t *testing.T) {
	const ext = "CREATE EXTENSION fuzzystrmatch; "
	const hstore14 = "CREATE EXTENSION hstore VERSION '1.4'"
	const trgmUser = "CREATE SCHEMA ext_user; CREATE EXTENSION pg_trgm SCHEMA ext_user"
	const toUser = `ALTER SCHEMA ext_user RENAME TO "$user"`
	tooManyArgs := "ALTER EXTENSION fuzzystrmatch ADD FUNCTION f(" + strings.TrimSuffix(strings.Repeat("int,", 101), ",") + ")"
	releases := [3]Version{PG13, PG16, PG18}
	for _, tc := range []struct {
		name, setup, sql string
		// want holds the SQLSTATE each of PG13, PG16 and PG18 answered, ""
		// for success, or "-" where the catalog is not held to it.
		want [3]string
	}{
		{name: "add_table", setup: ext + "CREATE TABLE t (a int)", sql: "ALTER EXTENSION fuzzystrmatch ADD TABLE t"},
		{name: "add_table_twice", setup: ext + "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TABLE t", sql: "ALTER EXTENSION fuzzystrmatch ADD TABLE t", want: [3]string{"55000", "55000", "55000"}},
		{name: "drop_not_member", setup: ext + "CREATE TABLE t (a int)", sql: "ALTER EXTENSION fuzzystrmatch DROP TABLE t", want: [3]string{"55000", "55000", "55000"}},
		{name: "drop_member", setup: ext + "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TABLE t", sql: "ALTER EXTENSION fuzzystrmatch DROP TABLE t"},
		{name: "add_view_as_table", setup: ext + "CREATE VIEW v AS SELECT 1 AS a", sql: "ALTER EXTENSION fuzzystrmatch ADD TABLE v", want: [3]string{"42809", "42809", "42809"}},
		{name: "add_sequence_as_table", setup: ext + "CREATE SEQUENCE s", sql: "ALTER EXTENSION fuzzystrmatch ADD TABLE s", want: [3]string{"42809", "42809", "42809"}},
		{name: "add_table_as_view", setup: ext + "CREATE TABLE t (a int)", sql: "ALTER EXTENSION fuzzystrmatch ADD VIEW t", want: [3]string{"42809", "42809", "42809"}},
		{name: "add_missing_table", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD TABLE missing", want: [3]string{"42P01", "42P01", "42P01"}},
		{name: "add_missing_schema", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD TABLE nosuch.t", want: [3]string{"3F000", "3F000", "3F000"}},
		{name: "add_other_member", setup: ext + "CREATE EXTENSION hstore", sql: "ALTER EXTENSION fuzzystrmatch ADD FUNCTION hstore_in(cstring)", want: [3]string{"55000", "55000", "55000"}},
		{name: "drop_other_member", setup: ext + "CREATE EXTENSION hstore", sql: "ALTER EXTENSION fuzzystrmatch DROP FUNCTION hstore_in(cstring)", want: [3]string{"55000", "55000", "55000"}},
		{name: "add_own_member", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD FUNCTION soundex(text)", want: [3]string{"55000", "55000", "55000"}},
		{name: "drop_own_member", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch DROP FUNCTION soundex(text)"},
		{name: "add_schema_contains", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD SCHEMA public", want: [3]string{"55000", "55000", "55000"}},
		{name: "add_missing_extension", setup: "CREATE TABLE t (a int)", sql: "ALTER EXTENSION nosuch ADD TABLE t", want: [3]string{"42704", "42704", "42704"}},
		{name: "too_many_args", setup: ext, sql: tooManyArgs, want: [3]string{"54023", "54023", "54023"}},
		{name: "missing_function", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD FUNCTION nosuch(int)", want: [3]string{"42883", "42883", "42883"}},
		{name: "domain_not_domain", setup: ext + "CREATE TYPE c AS (a int)", sql: "ALTER EXTENSION fuzzystrmatch ADD DOMAIN c", want: [3]string{"42809", "42809", "42809"}},

		// From 17, ADD and DROP take a type's array and a relation's row type
		// along with it.
		{name: "table_rowtype", setup: ext + "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TABLE t", sql: "ALTER EXTENSION fuzzystrmatch ADD TYPE t", want: [3]string{"", "", "55000"}},
		{name: "table_drop_rowtype", setup: ext + "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TABLE t", sql: "ALTER EXTENSION fuzzystrmatch DROP TYPE t", want: [3]string{"55000", "55000", ""}},
		{name: "composite_array", setup: ext + "CREATE TYPE c AS (a int); ALTER EXTENSION fuzzystrmatch ADD TYPE c", sql: "ALTER EXTENSION fuzzystrmatch ADD TYPE _c", want: [3]string{"", "", "55000"}},
		// PostgreSQL 13 makes no multirange, which the catalog makes on
		// every release.
		{name: "range_multirange", setup: ext + "CREATE TYPE r AS RANGE (subtype = int4); ALTER EXTENSION fuzzystrmatch ADD TYPE r", sql: "ALTER EXTENSION fuzzystrmatch ADD TYPE r_multirange", want: [3]string{"-", "", "55000"}},
		{name: "range_drop_multirange", setup: ext + "CREATE TYPE r AS RANGE (subtype = int4); ALTER EXTENSION fuzzystrmatch ADD TYPE r", sql: "ALTER EXTENSION fuzzystrmatch DROP TYPE r_multirange", want: [3]string{"-", "55000", ""}},
		{name: "array_add_twice", setup: ext + "CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", sql: "ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", want: [3]string{"55000", "55000", "55000"}},
		{name: "array_add_other", setup: ext + "CREATE EXTENSION hstore; CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", sql: "ALTER EXTENSION hstore ADD TYPE e[]", want: [3]string{"55000", "55000", "55000"}},
		{name: "array_add_after_base", setup: ext + "CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION fuzzystrmatch ADD TYPE e", sql: "ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", want: [3]string{"", "", "55000"}},
		{name: "rowtype_add_twice", setup: ext + "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TYPE t", sql: "ALTER EXTENSION fuzzystrmatch ADD TYPE t", want: [3]string{"55000", "55000", "55000"}},
		{name: "drop_script_array", setup: "CREATE EXTENSION hstore", sql: "ALTER EXTENSION hstore DROP TYPE hstore[]", want: [3]string{"55000", "55000", ""}},
		{name: "drop_added_array", setup: ext + "CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", sql: "ALTER EXTENSION fuzzystrmatch DROP TYPE e[]"},
		{name: "enum_array_drop", setup: ext + "CREATE TYPE e AS ENUM ('a'); ALTER EXTENSION fuzzystrmatch ADD TYPE e", sql: "ALTER EXTENSION fuzzystrmatch DROP TYPE e[]", want: [3]string{"55000", "55000", ""}},

		// Built-in objects may be added, and then hold the extension.
		{name: "pinned_type", setup: ext + "ALTER EXTENSION fuzzystrmatch ADD TYPE int4", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "pinned_cast", setup: ext + "ALTER EXTENSION fuzzystrmatch ADD CAST (int4 AS int8)", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "builtin_cast_not_member", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch DROP CAST (int4 AS int8)", want: [3]string{"55000", "55000", "55000"}},
		{name: "missing_cast", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD CAST (int4 AS point)", want: [3]string{"42704", "42704", "42704"}},
		{name: "builtin_operator", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR + (integer, integer)"},
		{name: "operator_missing_schema", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR nosuch.+ (integer, integer)", want: [3]string{"42883", "42883", "42883"}},
		{name: "operator_missing", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR ### (integer, integer)", want: [3]string{"42883", "42883", "42883"}},
		{name: "operator_postfix", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR ### (integer, NONE)", want: [3]string{"42883", "42601", "42601"}},
		{name: "builtin_opclass", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR CLASS int4_ops USING btree"},
		{name: "builtin_opfamily", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR FAMILY integer_ops USING btree"},
		{name: "opclass_missing_am", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR CLASS int4_ops USING nosuch", want: [3]string{"42704", "42704", "42704"}},
		{name: "opclass_missing", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR CLASS nosuch_ops USING btree", want: [3]string{"42704", "42704", "42704"}},
		{name: "opclass_missing_pg_catalog", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR CLASS pg_catalog.nosuch_ops USING btree", want: [3]string{"42704", "42704", "42704"}},
		{name: "opclass_user_am_missing", setup: ext + "CREATE ACCESS METHOD m TYPE INDEX HANDLER bthandler", sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR CLASS missing_ops USING m", want: [3]string{"42704", "42704", "42704"}},
		{name: "opfamily_user_am_missing", setup: ext + "CREATE ACCESS METHOD m TYPE INDEX HANDLER bthandler", sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR FAMILY missing_ops USING m", want: [3]string{"42704", "42704", "42704"}},
		{name: "opfamily_user_am_pg_catalog_missing", setup: ext + "CREATE ACCESS METHOD m TYPE INDEX HANDLER bthandler", sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR FAMILY pg_catalog.missing_ops USING m", want: [3]string{"42704", "42704", "42704"}},
		{name: "opfamily_user_am_existing", setup: ext + "CREATE ACCESS METHOD m TYPE INDEX HANDLER bthandler; CREATE OPERATOR FAMILY f USING m", sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR FAMILY f USING m"},
		{name: "opclass_table_am", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD OPERATOR CLASS int4_ops USING heap", want: [3]string{"55000", "55000", "55000"}},
		{name: "builtin_collation", setup: ext, sql: `ALTER EXTENSION fuzzystrmatch ADD COLLATION "C"`},
		{name: "information_schema", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch ADD SCHEMA information_schema"},
		{name: "pinned_type_cascaded_extension", setup: ext + "CREATE EXTENSION hstore; CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT 1'; ALTER EXTENSION hstore ADD FUNCTION f(); ALTER EXTENSION hstore ADD TYPE int4; ALTER FUNCTION f() DEPENDS ON EXTENSION fuzzystrmatch", sql: "DROP EXTENSION fuzzystrmatch CASCADE", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "drop_extension_drops_added_fdw", setup: ext + "CREATE FOREIGN DATA WRAPPER f; ALTER EXTENSION fuzzystrmatch ADD FOREIGN DATA WRAPPER f; DROP EXTENSION fuzzystrmatch", sql: "CREATE FOREIGN DATA WRAPPER f"},
		{name: "added_fdw_server_holds", setup: ext + "CREATE FOREIGN DATA WRAPPER f; CREATE SERVER s FOREIGN DATA WRAPPER f; ALTER EXTENSION fuzzystrmatch ADD FOREIGN DATA WRAPPER f", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "added_fdw_cascade_drops_server", setup: ext + "CREATE FOREIGN DATA WRAPPER f; CREATE SERVER s FOREIGN DATA WRAPPER f; ALTER EXTENSION fuzzystrmatch ADD FOREIGN DATA WRAPPER f; DROP EXTENSION fuzzystrmatch CASCADE; CREATE FOREIGN DATA WRAPPER f", sql: "CREATE SERVER s FOREIGN DATA WRAPPER f"},
		{name: "drop_extension_drops_added_server", setup: ext + "CREATE FOREIGN DATA WRAPPER f; CREATE SERVER s FOREIGN DATA WRAPPER f; ALTER EXTENSION fuzzystrmatch ADD SERVER s; DROP EXTENSION fuzzystrmatch", sql: "CREATE SERVER s FOREIGN DATA WRAPPER f"},
		{name: "added_server_foreign_table_holds", setup: ext + "CREATE FOREIGN DATA WRAPPER f; CREATE SERVER s FOREIGN DATA WRAPPER f; CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER EXTENSION fuzzystrmatch ADD SERVER s", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "drop_extension_drops_added_collation", setup: ext + "CREATE COLLATION coll (provider = icu, locale = 'und'); ALTER EXTENSION fuzzystrmatch ADD COLLATION coll; DROP EXTENSION fuzzystrmatch", sql: "CREATE COLLATION coll (provider = icu, locale = 'und')"},
		{name: "added_collation_column_holds", setup: ext + "CREATE COLLATION coll (provider = icu, locale = 'und'); CREATE TABLE t (a text COLLATE coll); ALTER EXTENSION fuzzystrmatch ADD COLLATION coll", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "added_array_holds", setup: ext + "CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "added_array_cascade_drops_type", setup: ext + "CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION fuzzystrmatch ADD TYPE e[]; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE TYPE e AS ENUM ('x')"},
		{name: "added_rowtype_holds", setup: ext + "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TYPE t", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "added_rowtype_cascade_drops_table", setup: ext + "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TYPE t; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE TABLE t (a int)"},
		{name: "set_schema_member_elsewhere", setup: ext + "CREATE SCHEMA other; CREATE TABLE other.t (a int); ALTER EXTENSION fuzzystrmatch ADD TABLE other.t; CREATE SCHEMA s", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s", want: [3]string{"0A000", "0A000", "0A000"}},
		{name: "set_schema_builtin_type", setup: ext + "ALTER EXTENSION fuzzystrmatch ADD TYPE int4; CREATE SCHEMA s", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s", want: [3]string{"0A000", "0A000", "0A000"}},
		{name: "set_schema_builtin_function", setup: ext + "ALTER EXTENSION fuzzystrmatch ADD FUNCTION now(); CREATE SCHEMA s", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s", want: [3]string{"0A000", "0A000", "0A000"}},
		{name: "set_schema_schema_member", setup: ext + "CREATE SCHEMA other; ALTER EXTENSION fuzzystrmatch ADD SCHEMA other; CREATE SCHEMA s", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s"},
		{name: "set_schema_into_member_schema", setup: ext + "CREATE SCHEMA s; ALTER EXTENSION fuzzystrmatch ADD SCHEMA s", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s", want: [3]string{"55000", "55000", "55000"}},
		// An array or row type ADD made a member alone is refused by the move
		// before 17, and passed over from 17. A row type moves with its table
		// when both are members.
		{name: "set_schema_added_array", setup: ext + "CREATE TYPE e AS ENUM ('x'); CREATE SCHEMA s; ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s", want: [3]string{"42809", "42809", ""}},
		{name: "set_schema_added_type_and_array", setup: ext + "CREATE TYPE e AS ENUM ('x'); CREATE SCHEMA s; ALTER EXTENSION fuzzystrmatch ADD TYPE e; ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s", want: [3]string{"42809", "42809", "-"}},
		{name: "set_schema_added_rowtype", setup: ext + "CREATE TABLE t (a int); CREATE SCHEMA s; ALTER EXTENSION fuzzystrmatch ADD TYPE t", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s", want: [3]string{"42809", "42809", ""}},
		{name: "set_schema_added_table_and_rowtype", setup: ext + "CREATE TABLE t (a int); CREATE SCHEMA s; ALTER EXTENSION fuzzystrmatch ADD TABLE t; ALTER EXTENSION fuzzystrmatch ADD TYPE t", sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA s", want: [3]string{"", "", "-"}},
		{name: "set_schema_pg_catalog", setup: ext, sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA pg_catalog"},
		{name: "set_schema_pg_catalog_builtin_collation", setup: ext + `CREATE COLLATION public."C" (provider = icu, locale = 'und'); ALTER EXTENSION fuzzystrmatch ADD COLLATION public."C"`, sql: "ALTER EXTENSION fuzzystrmatch SET SCHEMA pg_catalog", want: [3]string{"42710", "42710", "42710"}},
		{name: "drop_schema_pinned_member", setup: "CREATE SCHEMA s; CREATE EXTENSION fuzzystrmatch SCHEMA s; ALTER EXTENSION fuzzystrmatch ADD TYPE int4", sql: "DROP SCHEMA s CASCADE", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "member_schema_cycle", setup: "CREATE SCHEMA s1; CREATE SCHEMA s2; CREATE EXTENSION fuzzystrmatch SCHEMA s1; CREATE EXTENSION hstore SCHEMA s2; ALTER EXTENSION hstore ADD SCHEMA s1; ALTER EXTENSION fuzzystrmatch ADD SCHEMA s2; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE SCHEMA s1; CREATE SCHEMA s2; CREATE EXTENSION hstore"},
		{name: "member_schema_cycle_restrict", setup: "CREATE SCHEMA s1; CREATE SCHEMA s2; CREATE EXTENSION fuzzystrmatch SCHEMA s1; CREATE EXTENSION hstore SCHEMA s2; ALTER EXTENSION hstore ADD SCHEMA s1; ALTER EXTENSION fuzzystrmatch ADD SCHEMA s2", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		// CASCADE takes along an extension in a member schema, and one that
		// holds a server, foreign table or domain using a dropped member; a
		// column using a member collation goes alone.
		{name: "member_schema_pinned_extension", setup: ext + "CREATE SCHEMA s; CREATE EXTENSION hstore SCHEMA s; ALTER EXTENSION hstore ADD TYPE int4; CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD SCHEMA s; ALTER EXTENSION fuzzystrmatch ADD TABLE t", sql: "DROP EXTENSION fuzzystrmatch CASCADE", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "member_schema_cascade_drops_extension", setup: ext + "CREATE SCHEMA s; CREATE EXTENSION hstore SCHEMA s; ALTER EXTENSION fuzzystrmatch ADD SCHEMA s; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore"},
		{name: "added_fdw_server_extension_holds", setup: ext + "CREATE EXTENSION hstore; CREATE FOREIGN DATA WRAPPER w; CREATE SERVER srv FOREIGN DATA WRAPPER w; ALTER EXTENSION fuzzystrmatch ADD FOREIGN DATA WRAPPER w; ALTER EXTENSION hstore ADD SERVER srv", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "added_fdw_cascade_drops_server_extension", setup: ext + "CREATE EXTENSION hstore; CREATE FOREIGN DATA WRAPPER w; CREATE SERVER srv FOREIGN DATA WRAPPER w; ALTER EXTENSION fuzzystrmatch ADD FOREIGN DATA WRAPPER w; ALTER EXTENSION hstore ADD SERVER srv; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore"},
		{name: "added_server_cascade_drops_table_extension", setup: ext + "CREATE EXTENSION hstore; CREATE FOREIGN DATA WRAPPER w; CREATE SERVER srv FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int) SERVER srv; ALTER EXTENSION fuzzystrmatch ADD SERVER srv; ALTER EXTENSION hstore ADD FOREIGN TABLE ft; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore"},
		{name: "added_collation_cascade_drops_domain_extension", setup: ext + "CREATE EXTENSION hstore; CREATE COLLATION coll (provider = icu, locale = 'und'); CREATE DOMAIN d AS text COLLATE coll; ALTER EXTENSION fuzzystrmatch ADD COLLATION coll; ALTER EXTENSION hstore ADD DOMAIN d; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore"},
		{name: "added_collation_cascade_keeps_column_extension", setup: ext + "CREATE EXTENSION hstore; CREATE COLLATION coll (provider = icu, locale = 'und'); CREATE TABLE tc (a text COLLATE coll, b int); ALTER EXTENSION fuzzystrmatch ADD COLLATION coll; ALTER EXTENSION hstore ADD TABLE tc; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore", want: [3]string{"42710", "42710", "42710"}},
		// Before 17, an array or row type ADD made a member alone may belong
		// to another extension than its type or table, which CASCADE drops
		// too. From 17 the type's ADD has taken the array along, and the
		// setup is refused.
		{name: "added_array_owner_pinned_extension", setup: ext + "CREATE EXTENSION hstore; CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION hstore ADD TYPE e; ALTER EXTENSION fuzzystrmatch ADD TYPE e[]; ALTER EXTENSION hstore ADD TYPE int4", sql: "DROP EXTENSION fuzzystrmatch CASCADE", want: [3]string{"2BP01", "2BP01", "-"}},
		{name: "added_array_cascade_drops_owner_extension", setup: ext + "CREATE EXTENSION hstore; CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION hstore ADD TYPE e; ALTER EXTENSION fuzzystrmatch ADD TYPE e[]; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore", want: [3]string{"", "", "-"}},
		{name: "added_array_owner_extension_holds", setup: ext + "CREATE EXTENSION hstore; CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION hstore ADD TYPE e; ALTER EXTENSION fuzzystrmatch ADD TYPE e[]", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "-"}},
		{name: "added_rowtype_cascade_drops_table_extension", setup: ext + "CREATE EXTENSION hstore; CREATE TABLE t (a int); ALTER EXTENSION hstore ADD TABLE t; ALTER EXTENSION fuzzystrmatch ADD TYPE t; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore", want: [3]string{"", "", "-"}},
		{name: "member_schema_object_pinned_extension", setup: ext + "CREATE EXTENSION hstore; CREATE SCHEMA s; CREATE TABLE s.t (a int); ALTER EXTENSION fuzzystrmatch ADD SCHEMA s; ALTER EXTENSION hstore ADD TABLE s.t; ALTER EXTENSION hstore ADD TYPE int4", sql: "DROP EXTENSION fuzzystrmatch CASCADE", want: [3]string{"2BP01", "2BP01", "2BP01"}},
		{name: "member_schema_object_cascade_drops_extension", setup: ext + "CREATE EXTENSION hstore; CREATE SCHEMA s; CREATE TABLE s.t (a int); ALTER EXTENSION fuzzystrmatch ADD SCHEMA s; ALTER EXTENSION hstore ADD TABLE s.t; DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore"},
		{name: "member_schema_function_cascade_drops_extension", setup: ext + "CREATE EXTENSION hstore; CREATE SCHEMA s; CREATE FUNCTION s.f() RETURNS int LANGUAGE sql AS 'SELECT 1'; ALTER EXTENSION fuzzystrmatch ADD SCHEMA s; ALTER EXTENSION hstore ADD FUNCTION s.f(); DROP EXTENSION fuzzystrmatch CASCADE", sql: "CREATE EXTENSION hstore"},

		// A type the script made, once DROP releases it, takes its array
		// out of the extension: before 17 it was never a member, and from 17
		// DROP takes it along. An array ADD named stays.
		{name: "released_script_composite", setup: "CREATE EXTENSION tablefunc; ALTER EXTENSION tablefunc DROP TYPE tablefunc_crosstab_2", sql: "DROP EXTENSION tablefunc"},
		{name: "released_script_composite_keeps_type", setup: "CREATE EXTENSION tablefunc; ALTER EXTENSION tablefunc DROP TYPE tablefunc_crosstab_2; DROP EXTENSION tablefunc", sql: "CREATE TYPE tablefunc_crosstab_2 AS (a int)", want: [3]string{"42710", "42710", "42710"}},
		{name: "released_script_composite_array_not_member", setup: "CREATE EXTENSION tablefunc; ALTER EXTENSION tablefunc DROP TYPE tablefunc_crosstab_2", sql: "ALTER EXTENSION tablefunc DROP TYPE tablefunc_crosstab_2[]", want: [3]string{"55000", "55000", "55000"}},
		{name: "released_added_array_kept", setup: ext + "CREATE TYPE e AS ENUM ('x'); ALTER EXTENSION fuzzystrmatch ADD TYPE e[]; ALTER EXTENSION fuzzystrmatch ADD TYPE e; ALTER EXTENSION fuzzystrmatch DROP TYPE e", sql: "DROP EXTENSION fuzzystrmatch", want: [3]string{"2BP01", "2BP01", "-"}},
		{name: "drop_extension_drops_added", setup: ext + "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TABLE t; DROP EXTENSION fuzzystrmatch", sql: "CREATE TABLE t (a int)"},

		{name: "update_missing", sql: "ALTER EXTENSION nosuch UPDATE", want: [3]string{"42704", "42704", "42704"}},
		{name: "update_bad_version", setup: hstore14, sql: "ALTER EXTENSION hstore UPDATE TO 'a/b'", want: [3]string{"22023", "22023", "22023"}},
		{name: "update_dashes", setup: hstore14, sql: "ALTER EXTENSION hstore UPDATE TO '-1'", want: [3]string{"22023", "22023", "22023"}},
		{name: "update_same", setup: hstore14, sql: "ALTER EXTENSION hstore UPDATE TO '1.4'"},
		{name: "update_conflicting", setup: hstore14, sql: "ALTER EXTENSION hstore UPDATE TO '1.5' TO '1.6'", want: [3]string{"42601", "42601", "42601"}},
		// From 14 an update's script refuses an extension schema a search
		// path reads as another (13.23 fails in pg_trgm's script instead,
		// which the catalog does not run). The same version runs no script,
		// and neither may the version an extension made without VERSION is.
		{name: "update_user_schema", setup: trgmUser + " VERSION '1.3'; " + toUser, sql: "ALTER EXTENSION pg_trgm UPDATE TO '1.4'", want: [3]string{"-", "42939", "42939"}},
		{name: "update_user_schema_same", setup: trgmUser + " VERSION '1.3'; " + toUser, sql: "ALTER EXTENSION pg_trgm UPDATE TO '1.3'"},
		{name: "update_user_schema_default", setup: trgmUser + "; " + toUser, sql: "ALTER EXTENSION pg_trgm UPDATE TO '1.6'", want: [3]string{"-", "", ""}},
	} {
		for i, v := range releases {
			if tc.want[i] == "-" {
				continue
			}
			c := NewWithVersion(v)
			if tc.setup != "" {
				results, err := c.Exec(tc.setup, nil)
				if err != nil {
					t.Fatalf("%s/%d setup: %v", tc.name, v, err)
				}
				for _, r := range results {
					if r.Error != nil {
						t.Fatalf("%s/%d setup: %s: %v", tc.name, v, r.SQL, r.Error)
					}
				}
			}
			results, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%s/%d: %v", tc.name, v, err)
			}
			got := results[0].Error
			var e *Error
			want := tc.want[i]
			switch {
			case want == "" && got != nil:
				t.Errorf("%s/%d: %v, want success", tc.name, v, got)
			case want == "":
			case !errors.As(got, &e) || e.Code != want:
				t.Errorf("%s/%d: %v, want %s", tc.name, v, got, want)
			}
		}
	}
}

// TestAlterExtensionMembership checks that ADD and DROP change what the
// catalog records as the extension's members, and UPDATE its version.
func TestAlterExtensionMembership(t *testing.T) {
	c := New()
	execSQL(t, c, "CREATE EXTENSION fuzzystrmatch; CREATE TABLE t (a int); CREATE EXTENSION hstore VERSION '1.4'")
	rel := c.schemaByName["public"].Relations["t"]

	execSQL(t, c, "ALTER EXTENSION fuzzystrmatch ADD TABLE t")
	if got := c.extensionMembers[rel.OID]; got != "fuzzystrmatch" {
		t.Errorf("after ADD, table t belongs to %q, want fuzzystrmatch", got)
	}
	if got, ok := c.extensionMembers[rel.RowTypeOID]; !ok || got != "fuzzystrmatch" {
		t.Errorf("after ADD on 18, row type of t belongs to %q (%v), want fuzzystrmatch", got, ok)
	}
	execSQL(t, c, "ALTER EXTENSION fuzzystrmatch DROP TABLE t")
	if _, ok := c.extensionMembers[rel.OID]; ok {
		t.Error("after DROP, table t still belongs to an extension")
	}
	if _, ok := c.extensionMembers[rel.RowTypeOID]; ok {
		t.Error("after DROP on 18, row type of t still belongs to an extension")
	}

	execSQL(t, c, "ALTER EXTENSION hstore UPDATE TO '1.5'")
	if got := c.extByName["hstore"].Version; got != "1.5" {
		t.Errorf("after UPDATE TO '1.5', version %q", got)
	}
	results, err := c.Exec("ALTER EXTENSION hstore UPDATE TO '1.5'", nil)
	if err != nil || results[0].Error != nil {
		t.Fatalf("UPDATE to the installed version: %v %v", err, results[0].Error)
	}
	if len(results[0].Warnings) != 1 {
		t.Errorf("UPDATE to the installed version: warnings %v, want one notice", results[0].Warnings)
	}
}

// TestAlterExtensionAddTableMetadata checks that a table ADD makes a member
// is skipped in the metadata a change produces, and that its row type, a
// member from 17, does not appear as a composite type of its own.
func TestAlterExtensionAddTableMetadata(t *testing.T) {
	for _, v := range []Version{PG16, PG18} {
		meta := &metadatapb.DatabaseSchemaMetadata{
			Name:       "postgres",
			Extensions: []*metadatapb.ExtensionMetadata{{Name: "fuzzystrmatch", Schema: "public", Version: "1.2"}},
			Schemas: []*metadatapb.SchemaMetadata{{
				Name:   "public",
				Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "a", Type: "integer", Position: 1}}}},
			}},
		}
		before := NewWithVersion(v)
		_, err := before.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true})
		require.NoError(t, err)
		after := before.Clone()
		results, err := after.Exec("ALTER EXTENSION fuzzystrmatch ADD TABLE public.t; ALTER TABLE public.t ADD COLUMN b int;", &ExecOptions{ContinueOnError: true})
		require.NoError(t, err)
		for _, r := range results {
			require.NoError(t, r.Error, r.SQL)
		}
		schema := findSchema(ApplyDiffToMetadata(meta, before, after, Diff(before, after)), "public")
		require.NotNil(t, schema)
		require.Empty(t, schema.CompositeTypes, "PG%d: a table's row type is no composite type", v)
		require.Len(t, schema.Tables, 1)
		table := findTable(schema, "t")
		require.NotNil(t, table)
		require.True(t, table.SkipDump, "PG%d: a member table is skipped", v)
		require.Len(t, table.Columns, 2)
	}
}

// TestAlterExtensionSetSchemaMovesAddedMembers checks that SET SCHEMA moves
// an object ADD made a member with everything that moves with it, as
// PostgreSQL 13.23, 16.16 and 18.7 did: a table's row type, array type,
// index and owned sequence, an enum's array type, and a collation.
func TestAlterExtensionSetSchemaMovesAddedMembers(t *testing.T) {
	for _, v := range []Version{PG13, PG16, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, `CREATE EXTENSION fuzzystrmatch;
			CREATE TABLE t (a serial PRIMARY KEY);
			CREATE TYPE e AS ENUM ('x');
			CREATE COLLATION coll (provider = icu, locale = 'und');
			ALTER EXTENSION fuzzystrmatch ADD TABLE t;
			ALTER EXTENSION fuzzystrmatch ADD TYPE e;
			ALTER EXTENSION fuzzystrmatch ADD COLLATION coll;
			CREATE SCHEMA s;
			ALTER EXTENSION fuzzystrmatch SET SCHEMA s;`)
		s := c.schemaByName["s"]
		for _, name := range []string{"t", "_t", "e", "_e"} {
			if c.typeByName[typeKey{ns: s.OID, name: name}] == nil {
				t.Errorf("PG%d: type %s is not in schema s", v, name)
			}
		}
		if s.Relations["t"] == nil || s.Indexes["t_pkey"] == nil || s.Sequences["t_a_seq"] == nil || s.Collations["coll"] == nil {
			t.Errorf("PG%d: table t, index t_pkey, sequence t_a_seq and collation coll are not all in schema s", v)
		}
	}
}

// TestAlterExtensionMembershipMigration checks that a migration between a
// catalog and the one ALTER EXTENSION ADD or DROP changed creates and drops
// nothing: the object is the same on both sides, and only its membership,
// which no migration statement here changes, differs.
func TestAlterExtensionMembershipMigration(t *testing.T) {
	const setup = `CREATE EXTENSION fuzzystrmatch;
		CREATE TABLE t (a int);
		CREATE VIEW v AS SELECT 1 AS a;
		CREATE SEQUENCE s;
		CREATE TYPE e AS ENUM ('x');
		CREATE TYPE c AS (a int);
		CREATE DOMAIN d AS int;
		CREATE TYPE r AS RANGE (subtype = int4);
		CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT 1';
		CREATE COLLATION coll (provider = icu, locale = 'und');
		CREATE FOREIGN DATA WRAPPER w;
		CREATE SERVER srv FOREIGN DATA WRAPPER w;
		CREATE FUNCTION etf() RETURNS event_trigger LANGUAGE plpgsql AS $$BEGIN END$$;
		CREATE EVENT TRIGGER et ON ddl_command_start EXECUTE FUNCTION etf();`
	change := func(action string) string {
		var b strings.Builder
		for _, object := range []string{"TABLE t", "VIEW v", "SEQUENCE s", "TYPE e", "TYPE c", "DOMAIN d", "TYPE r", "FUNCTION f()", "COLLATION coll", "FOREIGN DATA WRAPPER w", "SERVER srv", "EVENT TRIGGER et"} {
			fmt.Fprintf(&b, "ALTER EXTENSION fuzzystrmatch %s %s;\n", action, object)
		}
		return b.String()
	}
	for _, tc := range []struct {
		name, before, after string
	}{
		{name: "add", before: setup, after: change("ADD")},
		{name: "drop", before: setup + change("ADD"), after: change("DROP")},
	} {
		before := New()
		execSQL(t, before, tc.before)
		after := before.Clone()
		execSQL(t, after, tc.after)
		if sql := GenerateMigration(before, after, Diff(before, after)).SQL(); strings.TrimSpace(sql) != "" {
			t.Errorf("%s: migration\n%s\nwant none", tc.name, sql)
		}

		// A catalog that ran the same statements from the start is the
		// same schema too.
		fresh := New()
		execSQL(t, fresh, tc.before+"\n"+tc.after)
		if sql := GenerateMigration(before, fresh, Diff(before, fresh)).SQL(); strings.TrimSpace(sql) != "" {
			t.Errorf("%s from a fresh catalog: migration\n%s\nwant none", tc.name, sql)
		}
	}

	// An object DROP took out of an extension is compared on both sides,
	// and an object ADD put in one on neither.
	before := New()
	execSQL(t, before, setup+"\nALTER EXTENSION fuzzystrmatch ADD TABLE t;")
	after := before.Clone()
	execSQL(t, after, "ALTER EXTENSION fuzzystrmatch DROP TABLE t; ALTER TABLE t ADD COLUMN b int;")
	if sql := GenerateMigration(before, after, Diff(before, after)).SQL(); !strings.Contains(sql, "ADD COLUMN b") || strings.Contains(sql, "CREATE TABLE") {
		t.Errorf("after DROP: migration\n%s\nwant the column added", sql)
	}
	before = New()
	execSQL(t, before, setup)
	after = before.Clone()
	execSQL(t, after, "ALTER EXTENSION fuzzystrmatch ADD TABLE t; ALTER TABLE t ADD COLUMN b int;")
	if sql := GenerateMigration(before, after, Diff(before, after)).SQL(); strings.TrimSpace(sql) != "" {
		t.Errorf("after ADD: migration\n%s\nwant none", sql)
	}

	// A routine CREATE EXTENSION makes in place of one of the same name
	// is another object, which the migration drops first.
	before = New()
	execSQL(t, before, "CREATE FUNCTION soundex(text) RETURNS text LANGUAGE sql AS 'SELECT $1';")
	after = before.Clone()
	execSQL(t, after, "DROP FUNCTION soundex(text); CREATE EXTENSION fuzzystrmatch;")
	if sql := GenerateMigration(before, after, Diff(before, after)).SQL(); !strings.Contains(sql, "DROP FUNCTION") {
		t.Errorf("CREATE EXTENSION in place of a routine: migration\n%s\nwant the routine dropped", sql)
	}
}

// TestAlterExtensionDropSnapshotMember checks that DROP takes a table out of
// an extension a synced schema marks it a member of, whose name the snapshot
// does not say, and that the metadata the change produces dumps it again.
func TestAlterExtensionDropSnapshotMember(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name:       "postgres",
		Extensions: []*metadatapb.ExtensionMetadata{{Name: "fuzzystrmatch", Schema: "public", Version: "1.2"}},
		Schemas: []*metadatapb.SchemaMetadata{{
			Name:   "public",
			Tables: []*metadatapb.TableMetadata{{Name: "t", SkipDump: true, Columns: []*metadatapb.ColumnMetadata{{Name: "a", Type: "integer", Position: 1}}}},
		}},
	}
	before := New()
	_, err := before.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true})
	require.NoError(t, err)
	after := before.Clone()
	results, err := after.Exec("ALTER EXTENSION fuzzystrmatch DROP TABLE public.t;", nil)
	require.NoError(t, err)
	require.NoError(t, results[0].Error)
	schema := findSchema(ApplyDiffToMetadata(meta, before, after, Diff(before, after)), "public")
	require.NotNil(t, schema)
	table := findTable(schema, "t")
	require.NotNil(t, table)
	require.False(t, table.SkipDump, "a table DROP took out of an extension is dumped")
}

// TestAlterExtensionAddDomainMetadata checks that a domain ADD makes a
// member is skipped in the metadata a change produces, with what the change
// did to it.
func TestAlterExtensionAddDomainMetadata(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name:       "postgres",
		Extensions: []*metadatapb.ExtensionMetadata{{Name: "fuzzystrmatch", Schema: "public", Version: "1.2"}},
		Schemas: []*metadatapb.SchemaMetadata{{
			Name:    "public",
			Domains: []*metadatapb.DomainMetadata{{Name: "d", BaseType: "integer"}},
		}},
	}
	before := New()
	_, err := before.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true})
	require.NoError(t, err)
	after := before.Clone()
	results, err := after.Exec("ALTER EXTENSION fuzzystrmatch ADD DOMAIN d; ALTER DOMAIN d SET NOT NULL;", &ExecOptions{ContinueOnError: true})
	require.NoError(t, err)
	for _, r := range results {
		require.NoError(t, r.Error, r.SQL)
	}
	schema := findSchema(ApplyDiffToMetadata(meta, before, after, Diff(before, after)), "public")
	require.NotNil(t, schema)
	require.Len(t, schema.Domains, 1)
	require.True(t, schema.Domains[0].SkipDump, "a member domain is skipped")
	require.True(t, schema.Domains[0].NotNull, "the change to the member domain is kept")
}

// TestAlterExtensionAddMemberChangesMetadata checks that an event trigger,
// wrapper or server ADD makes a member keeps in the metadata what the change
// then did to it, and that the event trigger is skipped.
// TestDropExtensionRefusesBeforeRemoving checks that a CASCADE drop refused
// for a pinned member of an extension it reaches through a member schema
// leaves every object in place, as PostgreSQL's rolled-back statement does.
func TestDropExtensionRefusesBeforeRemoving(t *testing.T) {
	c := New()
	execSQL(t, c, `CREATE EXTENSION fuzzystrmatch;
		CREATE SCHEMA s;
		CREATE EXTENSION hstore SCHEMA s;
		ALTER EXTENSION hstore ADD TYPE int4;
		CREATE TABLE t (a int);
		ALTER EXTENSION fuzzystrmatch ADD SCHEMA s;
		ALTER EXTENSION fuzzystrmatch ADD TABLE t;`)
	results, err := c.Exec("DROP EXTENSION fuzzystrmatch CASCADE", nil)
	require.NoError(t, err)
	var e *Error
	require.True(t, errors.As(results[0].Error, &e), "the drop is refused")
	require.Equal(t, CodeDependentObjects, e.Code)
	_, rel, err := c.findRelation("public", "t")
	require.NoError(t, err)
	require.NotNil(t, rel, "the member table stays")
	require.NotNil(t, c.extByName["fuzzystrmatch"])
	require.NotNil(t, c.extByName["hstore"])
	require.NotNil(t, c.schemaByName["s"])
	soundex := false
	for _, up := range c.userProcs {
		soundex = soundex || up.Name == "soundex"
	}
	require.True(t, soundex, "the extension's functions stay")
}

// TestDropExtensionRemovesMemberMetadata checks that the metadata of a
// change dropping an extension no longer holds the wrapper, server and
// collation ALTER EXTENSION ADD made its members.
func TestDropExtensionRemovesMemberMetadata(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name:       "postgres",
		Extensions: []*metadatapb.ExtensionMetadata{{Name: "fuzzystrmatch", Schema: "public", Version: "1.2"}},
		Schemas:    []*metadatapb.SchemaMetadata{{Name: "public"}},
	}
	before := New()
	_, err := before.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true})
	require.NoError(t, err)
	execSQL(t, before, `CREATE FOREIGN DATA WRAPPER w;
		CREATE SERVER srv FOREIGN DATA WRAPPER w;
		CREATE COLLATION coll (provider = icu, locale = 'und');
		ALTER EXTENSION fuzzystrmatch ADD FOREIGN DATA WRAPPER w;
		ALTER EXTENSION fuzzystrmatch ADD SERVER srv;
		ALTER EXTENSION fuzzystrmatch ADD COLLATION coll;`)
	base := ApplyDiffToMetadata(meta, New(), before, Diff(New(), before))
	require.Len(t, base.ForeignDataWrappers, 1)
	require.Len(t, base.ForeignServers, 1)
	require.NotNil(t, findCollationInSchema(findSchema(base, "public"), "coll"))
	after := before.Clone()
	execSQL(t, after, "DROP EXTENSION fuzzystrmatch")
	out := ApplyDiffToMetadata(base, before, after, Diff(before, after))
	require.Empty(t, out.ForeignDataWrappers, "the member wrapper is gone")
	require.Empty(t, out.ForeignServers, "the member server is gone")
	for _, sm := range out.Schemas {
		for _, coll := range sm.Collations {
			require.NotEqual(t, "coll", coll.Name, "the member collation is gone")
		}
	}
}

// TestDropExtensionKeepsReleasedMemberMetadata checks that a table ALTER
// EXTENSION DROP released stays in the metadata when its former extension
// is dropped afterwards, as it stays in the database.
func TestDropExtensionKeepsReleasedMemberMetadata(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name:       "postgres",
		Extensions: []*metadatapb.ExtensionMetadata{{Name: "fuzzystrmatch", Schema: "public", Version: "1.2"}},
		Schemas:    []*metadatapb.SchemaMetadata{{Name: "public"}},
	}
	before := New()
	_, err := before.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true})
	require.NoError(t, err)
	execSQL(t, before, "CREATE TABLE t (a int); ALTER EXTENSION fuzzystrmatch ADD TABLE t;")
	base := ApplyDiffToMetadata(meta, New(), before, Diff(New(), before))
	require.NotNil(t, findTable(findSchema(base, "public"), "t"))
	after := before.Clone()
	execSQL(t, after, "ALTER EXTENSION fuzzystrmatch DROP TABLE t; DROP EXTENSION fuzzystrmatch;")
	out := ApplyDiffToMetadata(base, before, after, Diff(before, after))
	require.Empty(t, out.Extensions)
	tbl := findTable(findSchema(out, "public"), "t")
	require.NotNil(t, tbl, "the released table stays")
	require.False(t, tbl.SkipDump, "the released table is dumped")
}

// TestAlterExtensionSetSchemaPassesOverAddedArray checks that from 17 SET
// SCHEMA leaves an array ADD made a member alone, with its type, where they
// are, as PostgreSQL 18.7 did.
func TestAlterExtensionSetSchemaPassesOverAddedArray(t *testing.T) {
	c := NewWithVersion(PG18)
	execSQL(t, c, `CREATE EXTENSION fuzzystrmatch;
		CREATE TYPE e AS ENUM ('x');
		CREATE SCHEMA s;
		ALTER EXTENSION fuzzystrmatch ADD TYPE e[];
		ALTER EXTENSION fuzzystrmatch SET SCHEMA s;`)
	public := c.schemaByName["public"].OID
	for _, name := range []string{"e", "_e"} {
		require.NotNil(t, c.typeByName[typeKey{ns: public, name: name}], "%s stays in public", name)
	}
	require.Equal(t, c.schemaByName["s"].OID, c.extByName["fuzzystrmatch"].SchemaOID)
}

func TestAlterExtensionAddMemberChangesMetadata(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name:       "postgres",
		Extensions: []*metadatapb.ExtensionMetadata{{Name: "fuzzystrmatch", Schema: "public", Version: "1.2"}},
		Schemas:    []*metadatapb.SchemaMetadata{{Name: "public"}},
	}
	before := New()
	_, err := before.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true})
	require.NoError(t, err)
	execSQL(t, before, `CREATE FUNCTION public.etf() RETURNS event_trigger LANGUAGE plpgsql AS $$BEGIN END$$;
		CREATE EVENT TRIGGER et ON ddl_command_start EXECUTE FUNCTION public.etf();
		CREATE FOREIGN DATA WRAPPER w;
		CREATE SERVER srv FOREIGN DATA WRAPPER w;`)
	base := ApplyDiffToMetadata(meta, New(), before, Diff(New(), before))
	after := before.Clone()
	execSQL(t, after, `ALTER EXTENSION fuzzystrmatch ADD EVENT TRIGGER et;
		ALTER EXTENSION fuzzystrmatch ADD FOREIGN DATA WRAPPER w;
		ALTER EXTENSION fuzzystrmatch ADD SERVER srv;
		ALTER EVENT TRIGGER et DISABLE;
		ALTER FOREIGN DATA WRAPPER w OPTIONS (ADD a '1');
		ALTER SERVER srv OPTIONS (ADD b '2');`)
	out := ApplyDiffToMetadata(base, before, after, Diff(before, after))
	require.Len(t, out.EventTriggers, 1)
	require.False(t, out.EventTriggers[0].Enabled, "the member event trigger is disabled")
	require.True(t, out.EventTriggers[0].SkipDump, "the member event trigger is skipped")
	require.Len(t, out.ForeignDataWrappers, 1)
	require.NotEmpty(t, out.ForeignDataWrappers[0].Options, "the member wrapper keeps its options")
	require.Len(t, out.ForeignServers, 1)
	require.NotEmpty(t, out.ForeignServers[0].Options, "the member server keeps its options")
}
