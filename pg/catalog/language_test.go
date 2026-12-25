package catalog

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// languageLong is a language name of NAMEDATALEN-1 bytes, which a longer
// name is truncated to.
var languageLong = strings.Repeat("l", 63)

// languageFixture is what each language case runs on: in schema lp, a call
// handler, an inline handler and a validator, which are plpgsql's; lang_a,
// an untrusted language with the handler only; lang_t, a trusted one with
// all three, which validates and runs a body as PL/pgSQL; a language with
// the longest name; and role lang_r.
var languageFixture = []string{
	`CREATE ROLE lang_r`,
	`CREATE SCHEMA lp`,
	`CREATE FUNCTION lp.h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'`,
	`CREATE FUNCTION lp.i(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler'`,
	`CREATE FUNCTION lp.v(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator'`,
	`CREATE LANGUAGE lang_a HANDLER lp.h`,
	`CREATE TRUSTED LANGUAGE lang_t HANDLER lp.h INLINE lp.i VALIDATOR lp.v`,
	`CREATE LANGUAGE ` + languageLong + ` HANDLER lp.h`,
}

// languagePLpgSQLOwnedBy has superuser lang_s make plpgsql again, which it
// then owns.
var languagePLpgSQLOwnedBy = []string{
	`CREATE ROLE lang_s SUPERUSER`,
	`SET ROLE lang_s`,
	`DROP EXTENSION plpgsql`,
	`CREATE EXTENSION plpgsql`,
	`RESET ROLE`,
}

// TestLanguages holds the statements that create, use, alter and drop a
// procedural language, on a catalog that is not a snapshot, to what each
// release's pinned server does: each case runs in a transaction it rolls
// back, after setup, on languageFixture. gap, where set, is what the catalog
// answers instead, and why, on the releases from gapFrom to gapUntil (0 for
// no bound).
func TestLanguages(t *testing.T) {
	cases := []struct {
		name              string
		setup             []string
		sql               string
		gap               string
		gapFrom, gapUntil Version
	}{
		// CREATE LANGUAGE.
		{name: "create", sql: `CREATE LANGUAGE lang_n HANDLER lp.h`},
		{name: "create.exists", sql: `CREATE LANGUAGE lang_a HANDLER lp.h`},
		{name: "create.replace", sql: `CREATE OR REPLACE LANGUAGE lang_a HANDLER lp.h VALIDATOR lp.v`},
		{name: "create.replace_new", sql: `CREATE OR REPLACE LANGUAGE lang_n HANDLER lp.h`},
		{name: "create.plpgsql", sql: `CREATE LANGUAGE plpgsql HANDLER lp.h`},
		{name: "create.replace_plpgsql", sql: `CREATE OR REPLACE LANGUAGE plpgsql HANDLER lp.h`},
		{name: "create.sql", sql: `CREATE LANGUAGE sql HANDLER lp.h`},
		{name: "create.internal", sql: `CREATE LANGUAGE internal HANDLER lp.h`},
		{name: "create.quoted", sql: `CREATE LANGUAGE "Lang_A" HANDLER lp.h`},
		{name: "create.long", sql: `CREATE LANGUAGE ` + languageLong + `x HANDLER lp.h`},
		{name: "create.full", sql: `CREATE TRUSTED PROCEDURAL LANGUAGE lang_n HANDLER lp.h INLINE lp.i VALIDATOR lp.v`},
		{name: "create.no_validator", sql: `CREATE LANGUAGE lang_n HANDLER lp.h NO VALIDATOR`},
		{name: "create.handler_type", sql: `CREATE LANGUAGE lang_n HANDLER now`},
		{name: "create.handler_missing", sql: `CREATE LANGUAGE lang_n HANDLER lp.missing`},
		{name: "create.handler_schema", sql: `CREATE LANGUAGE lang_n HANDLER no_such_schema.h`},
		{name: "create.handler_unqualified", sql: `CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler`},
		{name: "create.inline_missing", sql: `CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.missing`},
		{name: "create.inline_type", sql: `CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.v`},
		{name: "create.validator_missing", sql: `CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.missing`},
		{name: "create.validator_type", sql: `CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.i`},
		{name: "create.handler_shadowed", setup: []string{`CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'`}, sql: `CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler`},
		{name: "create.handler_search_path", setup: []string{`CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'`, `SET search_path = public, pg_catalog`}, sql: `CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler`},
		{name: "create.no_handler", sql: `CREATE LANGUAGE lang_n`, gapFrom: PG13,
			gap: "ok: from 13 this is CREATE EXTENSION, and the catalog takes an extension it does not bundle"},
		{name: "create.no_handler_plpgsql", sql: `CREATE LANGUAGE plpgsql`},
		{name: "create.no_handler_replace_plpgsql", sql: `CREATE OR REPLACE LANGUAGE plpgsql`},
		{name: "create.no_handler_lang_a", sql: `CREATE LANGUAGE lang_a`, gapFrom: PG13,
			gap: "ok: from 13 this is CREATE EXTENSION, and the catalog takes an extension it does not bundle"},
		{name: "create.no_handler_plperl", sql: `CREATE LANGUAGE plperl`,
			gap: "ok: the server lacks PL/Perl's library, which one that installs it has"},
		{name: "create.template_plperl", sql: `CREATE LANGUAGE plperl HANDLER lp.h`, gapUntil: PG12,
			gap: "ok: 12's template makes PL/Perl's routines from its library, which the server lacks"},
		{name: "create.template_plpython3u", sql: `CREATE LANGUAGE plpython3u HANDLER lp.h`, gapUntil: PG12,
			gap: "ok: 12's template makes PL/Python's routines from its library, which the server lacks"},

		// CREATE FUNCTION and DO in a language.
		{name: "function.lang_a", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'anything'`},
		{name: "function.lang_t", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_t AS 'BEGIN RETURN 1; END'`},
		{name: "function.missing", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'`},
		{name: "function.plperl", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperl AS 'return 1;'`},
		{name: "function.plperlu", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperlu AS 'return 1;'`},
		{name: "function.pltcl", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE pltcl AS 'return 1'`},
		{name: "function.plpython3u", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpython3u AS 'return 1'`},
		{name: "function.string_sql", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'sql' AS 'SELECT 1'`},
		{name: "function.string_upper", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'SQL' AS 'SELECT 1'`},
		{name: "function.quoted_upper", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE "SQL" AS 'SELECT 1'`},
		{name: "function.quoted_mixed", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE "Lang_A" AS 'x'`, setup: []string{`CREATE LANGUAGE "Lang_A" HANDLER lp.h`}},
		{name: "function.long", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE ` + languageLong + `x AS 'x'`},
		{name: "function.renamed", setup: []string{`ALTER LANGUAGE lang_a RENAME TO lang_b`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_b AS 'x'`},
		{name: "function.renamed_old", setup: []string{`ALTER LANGUAGE lang_a RENAME TO lang_b`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'`},
		{name: "function.dropped", setup: []string{`DROP LANGUAGE lang_a`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'`},
		{name: "function.no_plpgsql", setup: []string{`DROP EXTENSION plpgsql`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'`},
		{name: "function.plpgsql_again", setup: []string{`DROP EXTENSION plpgsql`, `CREATE EXTENSION plpgsql`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'`},
		{name: "function.handler_dropped", setup: []string{`DROP FUNCTION lp.h() CASCADE`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'`},
		{name: "function.plpgsql_invalid", sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'not valid'`},
		{name: "function.handler_only", setup: []string{`CREATE LANGUAGE lang_h HANDLER plpgsql_call_handler`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_h AS 'not valid'`},
		{name: "function.validator_only", setup: []string{`CREATE LANGUAGE lang_v HANDLER lp.h VALIDATOR plpgsql_validator`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_v AS 'not valid'`},
		{name: "function.renamed_sql", setup: []string{`ALTER LANGUAGE sql RENAME TO sql2`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 AS 'SELECT ''x''::text'`},
		{name: "function.renamed_sql_return", setup: []string{`ALTER LANGUAGE sql RENAME TO sql2`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 RETURN 1`, gapUntil: PG13,
			gap: "ok: the catalog takes a SQL-standard body before 14, whose grammar added it"},
		{name: "function.renamed_internal", setup: []string{`ALTER LANGUAGE internal RENAME TO internal2`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE internal2 AS 'no_such_symbol'`},
		{name: "function.unbundled_extension", setup: []string{`CREATE EXTENSION lo`}, sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'`,
			gap: "ok: an extension whose script the catalog does not bundle may create any language"},
		{name: "do.no_plpgsql", setup: []string{`DROP EXTENSION plpgsql`}, sql: `DO $$ BEGIN END $$`},
		{name: "do.lang_t", sql: `DO LANGUAGE lang_t $$ BEGIN END $$`},
		{name: "do.lang_a", sql: `DO LANGUAGE lang_a $$ BEGIN END $$`},
		{name: "do.missing", sql: `DO LANGUAGE no_such_language $$ BEGIN END $$`},

		// DROP LANGUAGE.
		{name: "drop", sql: `DROP LANGUAGE lang_a`},
		{name: "drop.procedural", sql: `DROP PROCEDURAL LANGUAGE lang_t`},
		{name: "drop.missing", sql: `DROP LANGUAGE no_such_language`},
		{name: "drop.missing_if_exists", sql: `DROP LANGUAGE IF EXISTS no_such_language`},
		{name: "drop.sql", sql: `DROP LANGUAGE sql`},
		{name: "drop.plpgsql", sql: `DROP LANGUAGE plpgsql`},
		{name: "drop.dependent", setup: []string{`CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'`}, sql: `DROP LANGUAGE lang_a`},
		{name: "drop.dependent_cascade", setup: []string{`CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'`}, sql: `DROP LANGUAGE lang_a CASCADE`},
		{name: "drop.cascade_drops_function", setup: []string{`CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'`, `DROP LANGUAGE lang_a CASCADE`}, sql: `DROP FUNCTION lp.fa()`},
		{name: "drop.extension_member", setup: []string{`ALTER EXTENSION plpgsql ADD LANGUAGE lang_a`}, sql: `DROP LANGUAGE lang_a`},
		{name: "drop.handler", sql: `DROP FUNCTION lp.h()`},
		{name: "drop.validator", sql: `DROP FUNCTION lp.v(oid)`},
		{name: "drop.recreate", setup: []string{`DROP LANGUAGE lang_a`}, sql: `CREATE LANGUAGE lang_a HANDLER lp.h`},

		// ALTER LANGUAGE.
		{name: "rename", sql: `ALTER LANGUAGE lang_a RENAME TO lang_b`},
		{name: "rename.procedural", sql: `ALTER PROCEDURAL LANGUAGE lang_a RENAME TO lang_b`},
		{name: "rename.collision", sql: `ALTER LANGUAGE lang_a RENAME TO lang_t`},
		{name: "rename.long", sql: `ALTER LANGUAGE lang_a RENAME TO ` + languageLong + `x`},
		{name: "rename.missing", sql: `ALTER LANGUAGE no_such_language RENAME TO lang_b`},
		{name: "rename.plpgsql", sql: `ALTER LANGUAGE plpgsql RENAME TO lang_b`},
		{name: "rename.sql", sql: `ALTER LANGUAGE sql RENAME TO lang_b`},
		{name: "rename.to_sql", sql: `ALTER LANGUAGE lang_a RENAME TO sql`},
		{name: "owner", sql: `ALTER LANGUAGE lang_a OWNER TO lang_r`},
		{name: "owner.missing", sql: `ALTER LANGUAGE no_such_language OWNER TO lang_r`},
		{name: "owner.role_missing", sql: `ALTER LANGUAGE lang_a OWNER TO no_such_role`},
		{name: "owner.sql", sql: `ALTER LANGUAGE sql OWNER TO lang_r`},
		{name: "owner.drop_owned", setup: []string{`ALTER LANGUAGE lang_a OWNER TO lang_r`, `DROP OWNED BY lang_r`}, sql: `CREATE LANGUAGE lang_a HANDLER lp.h`},
		{name: "owner.drop_owned_plpgsql", setup: append(slices.Clone(languagePLpgSQLOwnedBy), `CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler`), sql: `DROP OWNED BY lang_s`},
		{name: "owner.drop_owned_plpgsql_cascade", setup: append(slices.Clone(languagePLpgSQLOwnedBy), `CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler`, `DROP OWNED BY lang_s CASCADE`), sql: `CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_c AS 'x'`},
		{name: "owner.drop_owned_with_pinned", setup: append(slices.Clone(languagePLpgSQLOwnedBy), `ALTER EXTENSION plpgsql ADD LANGUAGE sql`), sql: `DROP OWNED BY lang_s`},
		{name: "owner.drop_owned_with_pinned_cascade", setup: append(slices.Clone(languagePLpgSQLOwnedBy), `ALTER EXTENSION plpgsql ADD LANGUAGE sql`), sql: `DROP OWNED BY lang_s CASCADE`},
		{name: "owner.reassign_owned", setup: []string{`ALTER LANGUAGE lang_a OWNER TO lang_r`, `REASSIGN OWNED BY lang_r TO CURRENT_USER`}, sql: `CREATE LANGUAGE lang_a HANDLER lp.h`},

		// COMMENT, GRANT and ALTER EXTENSION.
		{name: "comment", sql: `COMMENT ON LANGUAGE lang_a IS 'a language'`},
		{name: "comment.missing", sql: `COMMENT ON LANGUAGE no_such_language IS 'a language'`},
		{name: "grant.trusted", sql: `GRANT USAGE ON LANGUAGE lang_t TO lang_r`},
		{name: "grant.untrusted", sql: `GRANT USAGE ON LANGUAGE lang_a TO lang_r`},
		{name: "grant.missing", sql: `GRANT USAGE ON LANGUAGE no_such_language TO lang_r`},
		{name: "grant.sql", sql: `GRANT USAGE ON LANGUAGE sql TO lang_r`},
		{name: "grant.plpgsql", sql: `GRANT USAGE ON LANGUAGE plpgsql TO lang_r`},
		{name: "grant.c", sql: `GRANT USAGE ON LANGUAGE c TO lang_r`},
		{name: "revoke.untrusted", sql: `REVOKE USAGE ON LANGUAGE lang_a FROM lang_r`},
		{name: "revoke.missing", sql: `REVOKE USAGE ON LANGUAGE no_such_language FROM lang_r`},
		{name: "extension.add", sql: `ALTER EXTENSION plpgsql ADD LANGUAGE lang_a`},
		{name: "extension.add_missing", sql: `ALTER EXTENSION plpgsql ADD LANGUAGE no_such_language`},
		{name: "extension.add_member", sql: `ALTER EXTENSION plpgsql ADD LANGUAGE plpgsql`},
		{name: "extension.drop", setup: []string{`ALTER EXTENSION plpgsql ADD LANGUAGE lang_a`}, sql: `ALTER EXTENSION plpgsql DROP LANGUAGE lang_a`},
		{name: "extension.drop_not_member", sql: `ALTER EXTENSION plpgsql DROP LANGUAGE lang_a`},
		{name: "extension.drop_missing", sql: `ALTER EXTENSION plpgsql DROP LANGUAGE no_such_language`},
		{name: "extension.add_pinned", sql: `ALTER EXTENSION plpgsql ADD LANGUAGE sql`},
		{name: "extension.drop_with_pinned", setup: []string{`ALTER EXTENSION plpgsql ADD LANGUAGE sql`}, sql: `DROP EXTENSION plpgsql CASCADE`},
		{name: "extension.dropped_with", setup: []string{`ALTER EXTENSION plpgsql ADD LANGUAGE lang_a`, `DROP EXTENSION plpgsql CASCADE`}, sql: `CREATE LANGUAGE lang_a HANDLER lp.h`},
		// What a drop takes that belongs to another extension takes that
		// extension: CREATE EXTENSION hstore after succeeds.
		{name: "extension.cascade_caller_member", setup: []string{`CREATE EXTENSION hstore`, `CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler`, `ALTER EXTENSION hstore ADD LANGUAGE lang_c`, `DROP EXTENSION plpgsql CASCADE`}, sql: `CREATE EXTENSION hstore`},
		{name: "extension.cascade_caller_routine_member", setup: []string{`CREATE EXTENSION hstore`, `CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler`, `CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_c AS 'x'`, `ALTER EXTENSION hstore ADD FUNCTION lp.g()`, `DROP EXTENSION plpgsql CASCADE`}, sql: `CREATE EXTENSION hstore`},
		{name: "extension.cascade_member_language_routine_member", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION plpgsql ADD LANGUAGE lang_a`, `CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'`, `ALTER EXTENSION hstore ADD FUNCTION lp.g()`, `DROP EXTENSION plpgsql CASCADE`}, sql: `CREATE EXTENSION hstore`},
		{name: "drop.cascade_routine_member", setup: []string{`CREATE EXTENSION hstore`, `CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'`, `ALTER EXTENSION hstore ADD FUNCTION lp.g()`, `DROP LANGUAGE lang_a CASCADE`}, sql: `CREATE EXTENSION hstore`},
		{name: "drop.cascade_routine_member_in_do", setup: []string{`CREATE EXTENSION hstore`, `CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'`, `ALTER EXTENSION hstore ADD FUNCTION lp.g()`, `DO $$BEGIN DROP LANGUAGE lang_a CASCADE; END$$`}, sql: `CREATE EXTENSION hstore`},
		{name: "drop.routine_member", setup: []string{`CREATE EXTENSION hstore`, `CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'`, `ALTER EXTENSION hstore ADD FUNCTION lp.g()`}, sql: `DROP LANGUAGE lang_a`},
		{name: "owner.drop_owned_caller_member", setup: append(slices.Clone(languagePLpgSQLOwnedBy), `CREATE EXTENSION hstore`, `CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler`, `ALTER EXTENSION hstore ADD LANGUAGE lang_c`, `DROP OWNED BY lang_s CASCADE`), sql: `CREATE EXTENSION hstore`},
		{name: "owner.drop_owned_language_routine_member", setup: []string{`CREATE EXTENSION hstore`, `ALTER LANGUAGE lang_a OWNER TO lang_r`, `CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'`, `ALTER EXTENSION hstore ADD FUNCTION lp.g()`, `DROP OWNED BY lang_r CASCADE`}, sql: `CREATE EXTENSION hstore`},
		// A renamed plpgsql still runs a procedure CALL runs.
		{name: "rename.plpgsql_call", setup: []string{`ALTER LANGUAGE plpgsql RENAME TO lang_pl`, `CREATE PROCEDURE lp.p() LANGUAGE lang_pl AS 'BEGIN CREATE TABLE lp.made (a int); END'`, `CALL lp.p()`}, sql: `CREATE TABLE lp.made (a int)`},

		// One script drops a language and makes it again before a function
		// in it: the function does not exist when the drop runs.
		{name: "script.drop_extension_then_function", sql: `DROP EXTENSION plpgsql; CREATE EXTENSION plpgsql; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'`},
		{name: "script.drop_language_then_function", sql: `DROP LANGUAGE lang_a; CREATE LANGUAGE lang_a HANDLER lp.h; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'`},

		// A transform names a language.
		{name: "transform.create_missing", sql: `CREATE TRANSFORM FOR integer LANGUAGE no_such_language (FROM SQL WITH FUNCTION lp.i(internal))`},
		{name: "transform.drop_missing", sql: `DROP TRANSFORM FOR integer LANGUAGE no_such_language`},
		{name: "transform.drop_missing_if_exists", sql: `DROP TRANSFORM IF EXISTS FOR integer LANGUAGE no_such_language`},
		{name: "transform.comment_missing", sql: `COMMENT ON TRANSFORM FOR integer LANGUAGE no_such_language IS 'x'`},
		{name: "transform.extension_missing", sql: `ALTER EXTENSION plpgsql ADD TRANSFORM FOR integer LANGUAGE no_such_language`},
	}
	ctx := context.Background()
	for _, r := range gucReleases {
		v := Version(r.release)
		// One connection holds each case's transaction: the pool would
		// drop one it got back inside a transaction.
		conn, err := testcontainer.OpenRole(t, r.role).Conn(ctx)
		if err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
		for _, stmt := range languageFixture {
			if _, err := conn.ExecContext(ctx, stmt); err != nil && !(strings.HasPrefix(stmt, "CREATE ROLE") && sqlState(t, err) == "42710") {
				t.Fatalf("%s: %s: %v", r.role, stmt, err)
			}
		}
		for _, tc := range cases {
			want := ""
			if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
			for _, stmt := range tc.setup {
				if _, err := conn.ExecContext(ctx, stmt); err != nil {
					want = "setup:" + sqlState(t, err)
					break
				}
			}
			if want == "" {
				if _, err := conn.ExecContext(ctx, tc.sql); err != nil {
					want = sqlState(t, err)
				} else {
					want = "ok"
				}
			}
			if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
			got := omniLanguageCase(v, tc.setup, tc.sql)
			if tc.gap != "" && (tc.gapFrom == 0 || v >= tc.gapFrom) && (tc.gapUntil == 0 || v <= tc.gapUntil) {
				gap, _, _ := strings.Cut(tc.gap, ": ")
				if got != gap || want == gap {
					t.Errorf("%d %s: PostgreSQL answers %s, the catalog %s; the gap says it answers %s", r.release, tc.name, want, got, gap)
				}
				continue
			}
			if got != want {
				t.Errorf("%d %s: PostgreSQL answers %s, the catalog %s", r.release, tc.name, want, got)
			}
		}
		if err := conn.Close(); err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
	}
}

// omniLanguageCase runs a language case on a catalog of release v, as
// TestLanguages runs it on a server: the fixture, then setup, then sql,
// and returns "ok", the SQLSTATE sql failed with, or "setup:" and the one
// setup failed with.
func omniLanguageCase(v Version, setup []string, sql string) string {
	c := NewWithVersion(v)
	run := func(stmt string) string {
		res, err := c.Exec(stmt, nil)
		if err != nil {
			return errorVerdict(err)
		}
		for _, r := range res {
			if r.Error != nil {
				return errorVerdict(r.Error)
			}
		}
		return ""
	}
	for _, stmt := range languageFixture {
		if code := run(stmt); code != "" {
			return "fixture:" + code
		}
	}
	for _, stmt := range setup {
		if code := run(stmt); code != "" {
			return "setup:" + code
		}
	}
	if code := run(sql); code != "" {
		return code
	}
	return "ok"
}

// TestLanguagesUnknown holds what the catalog takes of a language it does
// not hold where one may exist all the same: on a snapshot, which carries
// no language, and in an SDL, which cannot declare one. A language it holds
// is judged as anywhere else.
func TestLanguagesUnknown(t *testing.T) {
	cases := []struct {
		sql  string
		want string
	}{
		{`CREATE FUNCTION public.f() RETURNS int LANGUAGE plv8 AS 'return 1'`, "ok"},
		{`DO LANGUAGE plv8 $$ x $$`, "ok"},
		{`CREATE LANGUAGE plv9 HANDLER plv8_call_handler`, "ok"},
		{`DROP LANGUAGE plv8`, "ok"},
		{`ALTER LANGUAGE plv8 RENAME TO plv9`, "ok"},
		{`ALTER LANGUAGE plv8 OWNER TO someone`, "ok"},
		{`COMMENT ON LANGUAGE plv8 IS 'x'`, "ok"},
		{`GRANT USAGE ON LANGUAGE plv8 TO PUBLIC`, "ok"},
		{`ALTER EXTENSION plpgsql ADD LANGUAGE plv8`, "ok"},
		{`COMMENT ON TRANSFORM FOR integer LANGUAGE plv8 IS 'x'`, "ok"},
		{`DROP LANGUAGE sql`, "2BP01"},
		{`DROP LANGUAGE plpgsql`, "2BP01"},
		{`GRANT USAGE ON LANGUAGE c TO PUBLIC`, "42809"},
		{`CREATE LANGUAGE plpgsql HANDLER plpgsql_call_handler`, "42710"},
		{`ALTER LANGUAGE sql RENAME TO plpgsql`, "42710"},
	}
	for _, tc := range cases {
		c, _ := loadSnapshot(t, true, &metadata.SchemaMetadata{Name: "public"})
		got := "ok"
		if err := execSQLErr(c, tc.sql); err != nil {
			got = errorVerdict(err)
		}
		if got != tc.want {
			t.Errorf("snapshot: %s: got %s, want %s", tc.sql, got, tc.want)
		}
	}
	if _, err := LoadSDL(`CREATE FUNCTION public.f() RETURNS int LANGUAGE plperl AS 'return 1;';`); err != nil {
		t.Errorf("SDL: a function in a language it does not declare: %v", err)
	}
}
