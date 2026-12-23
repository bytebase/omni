package catalog

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// TestExtensionRequires holds CREATE and DROP EXTENSION of an extension that
// requires another (earthdistance requires cube), and the scripts of seg,
// postgres_fdw and file_fdw, to what PostgreSQL 12.22, 13.23, 14.25,
// 15.20, 16.16, 17.12 and 18.7 do. Each case runs on schemas ext and
// ext_dest. holds, when given, checks what the catalog holds after a
// statement PostgreSQL takes, as the same releases' catalogs show it. known
// holds what the catalog answers where it knowingly differs.
func TestExtensionRequires(t *testing.T) {
	const fixture = `CREATE SCHEMA ext; CREATE SCHEMA ext_dest;`
	extSchema := func(c *Catalog, name string) string {
		ext := c.extByName[name]
		if ext == nil {
			return ""
		}
		return c.schemas[ext.SchemaOID].Name
	}
	earthBase := func(c *Catalog) string {
		earth, _, err := c.ResolveType(TypeName{Schema: "ext", Name: "earth", TypeMod: -1})
		if err != nil {
			return err.Error()
		}
		bt := c.typeByOID[c.typeByOID[earth].BaseType]
		return c.schemas[bt.Namespace].Name + "." + bt.TypeName
	}
	cases := []struct {
		name  string
		setup string
		sql   string
		want  answers
		holds func(c *Catalog) string
		wants string
	}{
		{"cascade.schema", "", `CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, answers{{PG12, "ok"}},
			func(c *Catalog) string { return extSchema(c, "cube") + " " + extSchema(c, "earthdistance") }, "ext ext"},
		{"cascade.no_schema", "", `CREATE EXTENSION earthdistance CASCADE`, answers{{PG12, "ok"}},
			func(c *Catalog) string { return extSchema(c, "cube") + " " + extSchema(c, "earthdistance") }, "public public"},
		{"cascade.missing_schema", "", `CREATE EXTENSION earthdistance SCHEMA nosuch CASCADE`, answers{{PG12, "3F000"}}, nil, ""},
		{"cascade.installed", `CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, `CREATE EXTENSION IF NOT EXISTS earthdistance CASCADE`, answers{{PG12, "ok"}}, nil, ""},
		{"required.missing", "", `CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "42704"}}, nil, ""},
		{"required.elsewhere", `CREATE EXTENSION cube SCHEMA ext_dest`, `CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "ok"}},
			earthBase, "ext_dest.cube"},
		{"required.off_path", `CREATE EXTENSION cube SCHEMA ext_dest; SET search_path = ext`, `CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "ok"}}, nil, ""},
		// The script's search path is the extension's schema and the
		// required extensions', not the session's.
		{"path.session_type", `CREATE SCHEMA s1; CREATE TYPE s1.cube AS (a int); CREATE EXTENSION cube SCHEMA ext_dest; SET search_path = s1, public`,
			`CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "ok"}}, earthBase, "ext_dest.cube"},
		{"path.public_type", `CREATE TYPE public.cube AS (a int)`, `CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, answers{{PG12, "ok"}},
			earthBase, "ext.cube"},
		// Before 14 the script's search path reads "$user" as the user's
		// schema, so its functions go to pg_temp and a later statement
		// misses them (42883); the catalog runs the script as if it found
		// them.
		{"path.user_target", `CREATE SCHEMA "$user"`, `CREATE EXTENSION seg SCHEMA "$user"`, answers{{PG12, "42883"}, {PG14, "42939"}}, nil, ""},
		{"drop.required", `CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, `DROP EXTENSION cube`, answers{{PG12, "2BP01"}}, nil, ""},
		{"drop.required_cascade", `CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, `DROP EXTENSION cube CASCADE`, answers{{PG12, "ok"}},
			func(c *Catalog) string {
				var left []string
				for _, p := range c.userProcs {
					if p.Name == "ll_to_earth" || p.Name == "cube_in" {
						left = append(left, p.Name)
					}
				}
				return extSchema(c, "earthdistance") + extSchema(c, "cube") + strings.Join(left, ",")
			}, ""},
		{"drop.both", `CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, `DROP EXTENSION cube, earthdistance`, answers{{PG12, "ok"}}, nil, ""},
		{"drop.both_reversed", `CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, `DROP EXTENSION earthdistance, cube`, answers{{PG12, "ok"}}, nil, ""},
		{"set_schema.required", `CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, `ALTER EXTENSION cube SET SCHEMA ext_dest`, answers{{PG12, "ok"}}, nil, ""},
		// From 16, earthdistance's script names cube's schema, which must
		// take no quote, comment delimiter or substitution token.
		{"subst.quote", `CREATE SCHEMA "ext$cube"; CREATE EXTENSION cube SCHEMA "ext$cube"`, `CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "ok"}, {PG16, "22P02"}}, nil, ""},
		{"subst.comment", `CREATE SCHEMA "a--b"; CREATE EXTENSION cube SCHEMA "a--b"`, `CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "ok"}, {PG16, "22P02"}}, nil, ""},
		{"subst.newline", "CREATE SCHEMA \"a\nb\"; CREATE EXTENSION cube SCHEMA \"a\nb\"", `CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "ok"}, {PG16, "22P02"}}, nil, ""},
		{"subst.token", `CREATE SCHEMA "xMODULE_PATHNAME"; CREATE EXTENSION cube SCHEMA "xMODULE_PATHNAME"`, `CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "ok"}, {PG16, "22P02"}}, nil, ""},
		{"subst.quote_and_comment", `CREATE SCHEMA "a'--"; CREATE EXTENSION cube SCHEMA "a'--"`, `CREATE EXTENSION earthdistance SCHEMA ext`, answers{{PG12, "ok"}, {PG16, "22P02"}}, nil, ""},
		{"subst.target_schema", `CREATE SCHEMA "ext$e"; CREATE EXTENSION cube SCHEMA ext`, `CREATE EXTENSION earthdistance SCHEMA "ext$e"`, answers{{PG12, "ok"}}, nil, ""},
		// A statement that fails keeps none of what it cascaded to.
		{"subst.cascade", `CREATE SCHEMA "ext$cube"`, `CREATE EXTENSION earthdistance SCHEMA "ext$cube" CASCADE`, answers{{PG12, "ok"}, {PG16, "22P02"}},
			func(c *Catalog) string { return extSchema(c, "cube") }, "ext$cube"},
		{"seg.containment", `CREATE EXTENSION seg SCHEMA ext`, `CREATE VIEW ext.v AS SELECT '1'::ext.seg OPERATOR(ext.@) '1'::ext.seg AS c`, answers{{PG12, "ok"}, {PG14, "42883"}}, nil, ""},
		{"seg.tilde", `CREATE EXTENSION seg SCHEMA ext`, `CREATE VIEW ext.v AS SELECT '1'::ext.seg OPERATOR(ext.~) '1'::ext.seg AS c`, answers{{PG12, "ok"}, {PG14, "42883"}}, nil, ""},
		{"postgres_fdw.disconnect_all", `CREATE EXTENSION postgres_fdw SCHEMA ext`, `CREATE VIEW ext.v AS SELECT ext.postgres_fdw_disconnect_all() AS c`, answers{{PG12, "42883"}, {PG14, "ok"}}, nil, ""},
		{"postgres_fdw.get_connections", `CREATE EXTENSION postgres_fdw SCHEMA ext`, `CREATE VIEW ext.v AS SELECT * FROM ext.postgres_fdw_get_connections()`, answers{{PG12, "42883"}, {PG14, "ok"}}, nil, ""},
		{"postgres_fdw.get_connections_check", `CREATE EXTENSION postgres_fdw SCHEMA ext`, `CREATE VIEW ext.v AS SELECT * FROM ext.postgres_fdw_get_connections(true)`, answers{{PG12, "42883"}, {PG18, "ok"}}, nil, ""},
		{"file_fdw.server", `CREATE EXTENSION file_fdw SCHEMA ext`, `CREATE SERVER srv FOREIGN DATA WRAPPER file_fdw`, answers{{PG12, "ok"}}, nil, ""},
		{"file_fdw.drop_member", `CREATE EXTENSION file_fdw SCHEMA ext`, `DROP FOREIGN DATA WRAPPER file_fdw`, answers{{PG12, "2BP01"}}, nil, ""},
	}
	known := map[string]answers{
		"path.user_target": {{PG12, "ok"}, {PG14, ""}},
	}
	for _, tc := range cases {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, fixture)
			if tc.setup != "" {
				execSQL(t, c, tc.setup)
			}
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
			want := tc.want.at(v)
			if k := known[tc.name].at(v); k != "" {
				want = k
			}
			if got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
				continue
			}
			if tc.holds == nil {
				continue
			}
			wants := tc.wants
			if want != "ok" {
				wants = ""
			}
			if h := tc.holds(c); h != wants {
				t.Errorf("%s on %d: holds %q, want %q", tc.name, v, h, wants)
			}
		}
	}
}

// TestExtensionCascadeNotice holds the notice CREATE EXTENSION ... CASCADE
// gives for each extension it installs first, as PostgreSQL 12.22 to 18.7
// give it. (PostgreSQL also keeps the notices of the scripts from the
// client, which the catalog does not.)
func TestExtensionCascadeNotice(t *testing.T) {
	c := New()
	execSQL(t, c, `CREATE SCHEMA ext`)
	res, err := c.Exec(`CREATE EXTENSION earthdistance SCHEMA ext CASCADE`, nil)
	if err != nil || res[0].Error != nil {
		t.Fatalf("CREATE EXTENSION: %v %v", err, res[0].Error)
	}
	var got []string
	for _, w := range res[0].Warnings {
		got = append(got, w.Code+" "+w.Message)
	}
	if want := `00000 installing required extension "cube"`; !slices.Contains(got, want) {
		t.Errorf("got %q, want %q among them", got, want)
	}
}

// TestExtensionRequiresMigration holds the order a migration creates and
// drops extensions in to the extensions they require: cube before
// earthdistance, and earthdistance dropped before cube. PostgreSQL 12.22
// to 18.7 run both orders, and refuse dropping cube first (2BP01).
func TestExtensionRequiresMigration(t *testing.T) {
	const base = `CREATE SCHEMA ext;`
	const both = base + ` CREATE EXTENSION earthdistance WITH SCHEMA ext CASCADE;`
	for _, tc := range []struct {
		name, from, to string
		want           []string
	}{
		{"create", base, both, []string{
			`CREATE EXTENSION "cube" WITH SCHEMA "ext"`,
			`CREATE EXTENSION "earthdistance" WITH SCHEMA "ext"`,
		}},
		{"drop", both, base, []string{
			`DROP EXTENSION "earthdistance"`,
			`DROP EXTENSION "cube"`,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, err := LoadSQL(tc.from)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQL(tc.to)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, op := range GenerateMigration(from, to, Diff(from, to)).Ops {
				if op.Type == OpCreateExtension || op.Type == OpDropExtension {
					got = append(got, op.SQL)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// TestExtensionRequiresSDL holds an SDL that declares earthdistance before
// cube, which it requires: the SDL installs cube first, the order
// PostgreSQL 12.22 to 18.7 take.
func TestExtensionRequiresSDL(t *testing.T) {
	c, err := LoadSDL(`CREATE SCHEMA ext; CREATE EXTENSION earthdistance WITH SCHEMA ext; CREATE EXTENSION cube WITH SCHEMA ext;`)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cube", "earthdistance"} {
		if c.extByName[name] == nil {
			t.Errorf("extension %s not installed", name)
		}
	}
}

// TestExtensionRequiresSnapshot holds a synced database whose earthdistance
// lives in another schema than the cube it requires, as PostgreSQL 12.22 to
// 18.7 make it (CREATE EXTENSION cube SCHEMA ext_dest, then earthdistance
// SCHEMA ext): the snapshot installs cube first, and earth is a domain over
// ext_dest.cube.
func TestExtensionRequiresSnapshot(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		meta := &metadata.DatabaseSchemaMetadata{
			Name:    "postgres",
			Schemas: []*metadata.SchemaMetadata{{Name: "public"}, {Name: "ext"}, {Name: "ext_dest"}},
			Extensions: []*metadata.ExtensionMetadata{
				{Name: "earthdistance", Schema: "ext"},
				{Name: "cube", Schema: "ext_dest"},
			},
		}
		c := NewWithVersion(v)
		report, err := c.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Missing) > 0 || len(report.Degraded) > 0 {
			t.Fatalf("on %d: missing %v, degraded %v", v, report.Missing, report.Degraded)
		}
		earth, _, err := c.ResolveType(TypeName{Schema: "ext", Name: "earth", TypeMod: -1})
		if err != nil {
			t.Fatalf("on %d: %v", v, err)
		}
		bt := c.typeByOID[c.typeByOID[earth].BaseType]
		if got := c.schemas[bt.Namespace].Name + "." + bt.TypeName; got != "ext_dest.cube" {
			t.Errorf("on %d: earth is a domain over %s, want ext_dest.cube", v, got)
		}
	}
}

// TestRegisteredScriptOverridesRelease holds that a script registered for
// a bundled extension runs on every release, in place of the release's
// own version of the bundled one.
func TestRegisteredScriptOverridesRelease(t *testing.T) {
	RegisterExtensionSQL("seg", `CREATE FUNCTION seg_marker() RETURNS int LANGUAGE sql AS 'SELECT 1';`)
	t.Cleanup(func() { delete(registeredExtensionScripts, "seg") })
	for _, v := range []Version{PG12, PG14, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, `CREATE EXTENSION seg`)
		var names []string
		for _, p := range c.userProcs {
			names = append(names, p.Name)
		}
		if !slices.Equal(names, []string{"seg_marker"}) {
			t.Errorf("on %d: functions %q, want only seg_marker", v, names)
		}
	}
}
