package catalog

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// TestDomainNotNullConstraints holds a domain's NOT NULL, a constraint of
// its own from 17, and the names of its constraints, to what PostgreSQL
// 12.22, 16.16, 17.12 and 18.7 do. From 17 the NOT NULL is found by name by
// DROP, RENAME and VALIDATE CONSTRAINT and COMMENT ON CONSTRAINT, holds its
// name against another of the domain's constraints, and is named, without
// one, <domain>_not_null past every constraint of the schema. On every
// release a CHECK of a name the domain holds is refused, and one without a
// name is named <domain>_check, <domain>_check1, ... past every constraint
// of the schema.
func TestDomainNotNullConstraints(t *testing.T) {
	names := func(c *Catalog) []string {
		bt := c.typeByName[typeKey{ns: c.schemaByName["public"].OID, name: "d"}]
		if bt == nil || c.domainTypes[bt.OID] == nil {
			return nil
		}
		var out []string
		for _, dc := range c.domainTypes[bt.OID].allConstraints() {
			out = append(out, dc.Name)
		}
		slices.Sort(out)
		return out
	}
	for _, tc := range []struct {
		name, setup, sql string
		from             Version // the first release the case runs on
		want             answers
		names, names17   []string // the domain's constraints where the statement is taken, before 17 and from 17
	}{
		{"create_not_null_then_check_of_its_name", "", `CREATE DOMAIN d AS int CONSTRAINT x NOT NULL CONSTRAINT x CHECK (VALUE > 0)`,
			PG12, answers{{PG12, "ok"}, {PG17, "42710"}}, []string{"x"}, nil},
		{"create_checks_of_one_name", "", `CREATE DOMAIN d AS int CONSTRAINT x CHECK (VALUE > 0) CONSTRAINT x CHECK (VALUE < 9)`,
			PG12, answers{{PG12, "42710"}}, nil, nil},
		{"create_unnamed_checks", "", `CREATE DOMAIN d AS int CHECK (VALUE > 0) CHECK (VALUE < 9) CONSTRAINT d_check2 CHECK (VALUE <> 5)`,
			PG12, answers{{PG12, "ok"}}, []string{"d_check", "d_check1", "d_check2"}, []string{"d_check", "d_check1", "d_check2"}},
		{"create_not_null_named_past_table_constraint", `CREATE TABLE t (a int CONSTRAINT d_not_null CHECK (a > 0));`, `CREATE DOMAIN d AS int NOT NULL`,
			PG12, answers{{PG12, "ok"}}, nil, []string{"d_not_null1"}},
		{"create_check_named_past_not_null", "", `CREATE DOMAIN d AS int CONSTRAINT d_check NOT NULL CHECK (VALUE > 0)`,
			PG12, answers{{PG12, "ok"}}, []string{"d_check"}, []string{"d_check", "d_check1"}},
		{"drop_constraint_set_not_null", `CREATE DOMAIN d AS int; ALTER DOMAIN d SET NOT NULL;`, `ALTER DOMAIN d DROP CONSTRAINT d_not_null`,
			PG12, answers{{PG12, "42704"}, {PG17, "ok"}}, nil, nil},
		{"rename_not_null", `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL;`, `ALTER DOMAIN d RENAME CONSTRAINT nn TO nn2`,
			PG12, answers{{PG12, "42704"}, {PG17, "ok"}}, nil, []string{"nn2"}},
		{"drop_not_null_renamed", `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL; ALTER DOMAIN d RENAME CONSTRAINT nn TO nn2;`, `ALTER DOMAIN d DROP NOT NULL`,
			PG17, answers{{PG17, "ok"}}, nil, nil},
		{"comment_not_null", `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL;`, `COMMENT ON CONSTRAINT nn ON DOMAIN d IS 'x'`,
			PG12, answers{{PG12, "42704"}, {PG17, "ok"}}, nil, []string{"nn"}},
		{"comment_dropped_not_null", `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL; ALTER DOMAIN d DROP NOT NULL;`, `COMMENT ON CONSTRAINT nn ON DOMAIN d IS 'y'`,
			PG12, answers{{PG12, "42704"}}, nil, nil},
		{"add_not_null_already_any_name", `CREATE DOMAIN d AS int CONSTRAINT ck CHECK (VALUE > 0) NOT NULL;`, `ALTER DOMAIN d ADD CONSTRAINT ck NOT NULL`,
			PG17, answers{{PG17, "ok"}}, nil, []string{"ck", "d_not_null"}},
		{"add_unnamed_check_twice", `CREATE DOMAIN d AS int; ALTER DOMAIN d ADD CHECK (VALUE > 0);`, `ALTER DOMAIN d ADD CHECK (VALUE < 9)`,
			PG12, answers{{PG12, "ok"}}, []string{"d_check", "d_check1"}, []string{"d_check", "d_check1"}},
		{"add_check_of_not_null_name", `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL;`, `ALTER DOMAIN d ADD CONSTRAINT nn CHECK (VALUE > 0)`,
			PG12, answers{{PG12, "ok"}, {PG17, "42710"}}, []string{"nn"}, nil},
		{"rename_check_to_not_null_name", `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL CONSTRAINT ck CHECK (VALUE > 0);`, `ALTER DOMAIN d RENAME CONSTRAINT ck TO nn`,
			PG12, answers{{PG12, "ok"}, {PG17, "42710"}}, []string{"nn"}, nil},
		{"validate_not_null", `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL;`, `ALTER DOMAIN d VALIDATE CONSTRAINT nn`,
			PG12, answers{{PG12, "42704"}, {PG17, "42809"}}, nil, nil},
		{"drop_not_null_written_twice", `CREATE DOMAIN d AS int NOT NULL NOT NULL;`, `ALTER DOMAIN d DROP NOT NULL`,
			PG12, answers{{PG12, "ok"}}, nil, []string{"d_not_null1"}},
	} {
		for v := tc.from; v <= PG18; v++ {
			if tc.name == "drop_not_null_written_twice" && v == PG18 {
				continue // 18 refuses the second NOT NULL
			}
			c := NewWithVersion(v)
			if tc.setup != "" {
				execSQL(t, c, tc.setup)
			}
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if got != "ok" {
				continue
			}
			want := tc.names
			if v >= PG17 {
				want = tc.names17
			}
			if got := names(c); !slices.Equal(got, want) {
				t.Errorf("%s on %d: constraints %v, want %v", tc.name, v, got, want)
			}
		}
	}
}

// TestDomainNotNullConstraintFromSync holds a synced domain whose CHECK
// holds the name its NOT NULL would be given by default: the sync records
// no not-null constraint's name, so the catalog guesses one past the
// CHECKs' names, and moves it out of the way of a name a statement gives
// another constraint, which the server's own name for it may well allow.
func TestDomainNotNullConstraintFromSync(t *testing.T) {
	m := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "public",
		Domains: []*metadata.DomainMetadata{{
			Name: "d", BaseType: "integer", NotNull: true,
			CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "d_not_null", Expression: "(VALUE > 0)"}},
		}},
	}}}
	for v := PG12; v <= PG18; v++ {
		c := NewWithVersion(v)
		if _, err := c.LoadMetadata(context.Background(), m, LoadMetadataOptions{Full: true}); err != nil {
			t.Fatal(err)
		}
		bt := c.typeByName[typeKey{ns: c.schemaByName["public"].OID, name: "d"}]
		if bt == nil || bt.BaseType != INT4OID || !bt.NotNull {
			t.Fatalf("on %d: the domain did not load as written: %+v", v, bt)
		}
		want := []string{"d_not_null"}
		if v >= PG17 {
			want = []string{"d_not_null", "d_not_null1"}
		}
		if got := domainConstraintNames(c, "d"); !slices.Equal(got, want) {
			t.Errorf("on %d: constraints %v, want %v", v, got, want)
		}
		if err := execSQLErr(c, `ALTER DOMAIN d ADD CONSTRAINT d_not_null1 CHECK (VALUE < 9)`); err != nil {
			t.Errorf("on %d: a name the guessed one holds: %v", v, err)
		}
		if v < PG17 {
			continue
		}
		// A name a statement gives it is the server's, and holds.
		nn := c.domainTypes[bt.OID].notNullConstraints[0].Name
		execSQL(t, c, `ALTER DOMAIN d RENAME CONSTRAINT `+nn+` TO nn`)
		if err := execSQLErr(c, `ALTER DOMAIN d ADD CONSTRAINT nn CHECK (VALUE > 1)`); errorVerdict(err) != "42710" {
			t.Errorf("on %d: a CHECK of the renamed NOT NULL's name: %v, want 42710", v, err)
		}
	}
}

func domainConstraintNames(c *Catalog, name string) []string {
	bt := c.typeByName[typeKey{ns: c.schemaByName["public"].OID, name: name}]
	if bt == nil || c.domainTypes[bt.OID] == nil {
		return nil
	}
	var out []string
	for _, dc := range c.domainTypes[bt.OID].allConstraints() {
		out = append(out, dc.Name)
	}
	slices.Sort(out)
	return out
}

// TestDomainNotNullConstraintMigration holds what a migration writes for a
// domain's NOT NULL on 17 and 18, where it is a named constraint: CREATE
// DOMAIN and ADD CONSTRAINT give it a name other than <domain>_not_null,
// which a NOT NULL without one takes, and a comment on it is migrated. Each
// migration, run on its source, leaves no difference. (A schema a sync
// gives states no such name, so names alone make no difference.)
func TestDomainNotNullConstraintMigration(t *testing.T) {
	// A table's SET NOT NULL names its constraint past a domain's.
	{
		const both = `CREATE DOMAIN d AS int CONSTRAINT t_a_not_null NOT NULL; CREATE TABLE t (a int);`
		from, to := NewWithVersion(PG18), NewWithVersion(PG18)
		execSQL(t, from, both)
		execSQL(t, to, both+` ALTER TABLE t ALTER COLUMN a SET NOT NULL`)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		if want := `ALTER TABLE public.t ALTER COLUMN a SET NOT NULL`; sql != want {
			t.Errorf("on 18, a table's NOT NULL beside a domain's: migration\n%s\nwant\n%s", sql, want)
		}
		execSQL(t, from, sql)
		if again := GenerateMigration(from, to, Diff(from, to)).SQL(); again != "" {
			t.Errorf("on 18, a table's NOT NULL beside a domain's: after the migration:\n%s", again)
		}
	}
	// Dropping one domain's constraint leaves another's of its name.
	{
		from, to := NewWithVersion(PG18), NewWithVersion(PG18)
		execSQL(t, from, `CREATE DOMAIN d1 AS int CONSTRAINT t_a_not_null NOT NULL; CREATE DOMAIN d2 AS int CONSTRAINT t_a_not_null CHECK (VALUE > 0); CREATE TABLE t (a int);`)
		execSQL(t, to, `CREATE DOMAIN d2 AS int CONSTRAINT t_a_not_null CHECK (VALUE > 0); CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN a SET NOT NULL`)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		if strings.Contains(sql, "RENAME") {
			t.Errorf("on 18, a dropped domain's NOT NULL: migration renames:\n%s", sql)
		}
		execSQL(t, from, sql)
		if again := GenerateMigration(from, to, Diff(from, to)).SQL(); again != "" {
			t.Errorf("on 18, a dropped domain's NOT NULL: after the migration:\n%s", again)
		}
	}
	// A domain's NOT NULL the migration does not rename keeps its name.
	{
		from, to := NewWithVersion(PG18), NewWithVersion(PG18)
		execSQL(t, from, `CREATE DOMAIN d AS int CONSTRAINT t_a_not_null NOT NULL; CREATE TABLE t (a int);`)
		execSQL(t, to, `CREATE DOMAIN d AS int DEFAULT 1 CONSTRAINT nn2 NOT NULL; CREATE TABLE t (a int CONSTRAINT x NOT NULL);`)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		if strings.Contains(sql, "RENAME CONSTRAINT t_a_not_null TO") {
			t.Errorf("on 18, a domain's NOT NULL kept: migration renames a name SET NOT NULL does not give:\n%s", sql)
		}
	}
	// A target's NOT NULL name the migration does not give holds nothing.
	{
		from, to := NewWithVersion(PG18), NewWithVersion(PG18)
		execSQL(t, from, `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL; CREATE TABLE t (a int);`)
		execSQL(t, to, `CREATE DOMAIN d AS int DEFAULT 1 CONSTRAINT t_a_not_null NOT NULL; CREATE TABLE t (a int CONSTRAINT x NOT NULL);`)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		if strings.Contains(sql, "RENAME CONSTRAINT t_a_not_null1") {
			t.Errorf("on 18, a target's NOT NULL name: migration renames a name SET NOT NULL does not give:\n%s", sql)
		}
	}
	// A NOT NULL that takes the name of a CHECK the migration drops holds it.
	{
		from, to := NewWithVersion(PG18), NewWithVersion(PG18)
		execSQL(t, from, `CREATE DOMAIN d AS int CONSTRAINT t_a_not_null CHECK (VALUE > 0); CREATE TABLE t (a int);`)
		execSQL(t, to, `CREATE DOMAIN d AS int CONSTRAINT t_a_not_null NOT NULL; CREATE TABLE t (a int CONSTRAINT x NOT NULL);`)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		if !strings.Contains(sql, "RENAME CONSTRAINT t_a_not_null1 TO x") {
			t.Errorf("on 18, a NOT NULL in a dropped CHECK's name: migration\n%s", sql)
		}
		execSQL(t, from, sql)
	}
	// A domain made again for its collation gets its NOT NULL's comment back.
	{
		from, to := NewWithVersion(PG18), NewWithVersion(PG18)
		execSQL(t, from, `CREATE DOMAIN d AS text COLLATE "C" CONSTRAINT nn NOT NULL; COMMENT ON CONSTRAINT nn ON DOMAIN d IS 'required'`)
		execSQL(t, to, `CREATE DOMAIN d AS text COLLATE "POSIX" CONSTRAINT nn NOT NULL; COMMENT ON CONSTRAINT nn ON DOMAIN d IS 'required'`)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		if !strings.Contains(sql, `COMMENT ON CONSTRAINT "nn" ON DOMAIN`) {
			t.Errorf("on 18, a domain made again: migration loses the NOT NULL's comment:\n%s", sql)
		}
		execSQL(t, from, sql)
		if again := GenerateMigration(from, to, Diff(from, to)).SQL(); again != "" {
			t.Errorf("on 18, a domain made again: after the migration:\n%s", again)
		}
	}
	// 17 makes both NOT NULLs, and a migration does too.
	{
		from, to := NewWithVersion(PG17), NewWithVersion(PG17)
		execSQL(t, to, `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL CONSTRAINT nn2 NOT NULL; COMMENT ON CONSTRAINT nn2 ON DOMAIN d IS 'r'`)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		if want := "CREATE DOMAIN \"public\".\"d\" AS integer CONSTRAINT \"nn\" NOT NULL CONSTRAINT \"nn2\" NOT NULL;\nCOMMENT ON CONSTRAINT \"nn2\" ON DOMAIN \"public\".\"d\" IS 'r'"; sql != want {
			t.Errorf("on 17, two NOT NULLs: migration\n%s\nwant\n%s", sql, want)
		}
		execSQL(t, from, sql)
	}
	for _, v := range []Version{PG17, PG18} {
		for _, tc := range []struct{ from, to, want string }{
			{"", `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL; COMMENT ON CONSTRAINT nn ON DOMAIN d IS 'required'`,
				"CREATE DOMAIN \"public\".\"d\" AS integer CONSTRAINT \"nn\" NOT NULL;\nCOMMENT ON CONSTRAINT \"nn\" ON DOMAIN \"public\".\"d\" IS 'required'"},
			{`CREATE DOMAIN d AS int`, `CREATE DOMAIN d AS int; ALTER DOMAIN d ADD CONSTRAINT nn NOT NULL`,
				`ALTER DOMAIN "public"."d" ADD CONSTRAINT "nn" NOT NULL`},
			{`CREATE DOMAIN d AS int`, `CREATE DOMAIN d AS int NOT NULL`, `ALTER DOMAIN "public"."d" SET NOT NULL`},
			// The CHECK that holds the name goes first.
			{`CREATE DOMAIN d AS int CONSTRAINT nn CHECK (VALUE > 0)`, `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL`,
				"ALTER DOMAIN \"public\".\"d\" DROP CONSTRAINT \"nn\";\nALTER DOMAIN \"public\".\"d\" ADD CONSTRAINT \"nn\" NOT NULL"},
			// The NOT NULL gives up the name a CHECK it takes first.
			{`CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL`, `CREATE DOMAIN d AS int CONSTRAINT nn2 NOT NULL CONSTRAINT nn CHECK (VALUE > 0)`,
				"ALTER DOMAIN \"public\".\"d\" RENAME CONSTRAINT \"nn\" TO \"nn2\";\nALTER DOMAIN \"public\".\"d\" ADD CONSTRAINT \"nn\" CHECK (VALUE > 0)"},
			// A default name another constraint of the schema holds is
			// written, as a NOT NULL without one would take another.
			{`CREATE TABLE t (a int CONSTRAINT d_not_null CHECK (a > 0))`,
				`CREATE TABLE t (a int CONSTRAINT d_not_null CHECK (a > 0)); CREATE DOMAIN d AS int CONSTRAINT d_not_null NOT NULL; COMMENT ON CONSTRAINT d_not_null ON DOMAIN d IS 'required'`,
				"CREATE DOMAIN \"public\".\"d\" AS integer CONSTRAINT \"d_not_null\" NOT NULL;\nCOMMENT ON CONSTRAINT \"d_not_null\" ON DOMAIN \"public\".\"d\" IS 'required'"},
			// A CHECK the migration drops does not keep the name from it.
			{`CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL CONSTRAINT nn2 CHECK (VALUE > 0)`, `CREATE DOMAIN d AS int CONSTRAINT nn2 NOT NULL; COMMENT ON CONSTRAINT nn2 ON DOMAIN d IS 'r'`,
				"ALTER DOMAIN \"public\".\"d\" DROP CONSTRAINT \"nn2\";\nALTER DOMAIN \"public\".\"d\" RENAME CONSTRAINT \"nn\" TO \"nn2\";\nCOMMENT ON CONSTRAINT \"nn2\" ON DOMAIN \"public\".\"d\" IS 'r'"},
			// A domain made again takes its names from the target.
			{`CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL`, `CREATE DOMAIN d AS text CONSTRAINT nn2 NOT NULL; COMMENT ON CONSTRAINT nn2 ON DOMAIN d IS 'r'`,
				"-- cannot ALTER DOMAIN base type; must DROP and recreate\nDROP DOMAIN \"public\".\"d\";\nCREATE DOMAIN \"public\".\"d\" AS text CONSTRAINT \"nn2\" NOT NULL;\nCOMMENT ON CONSTRAINT \"nn2\" ON DOMAIN \"public\".\"d\" IS 'r'"},
			// A comment under another name renames the constraint first.
			{`CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL`, `CREATE DOMAIN d AS int CONSTRAINT nn2 NOT NULL; COMMENT ON CONSTRAINT nn2 ON DOMAIN d IS 'z'`,
				"ALTER DOMAIN \"public\".\"d\" RENAME CONSTRAINT \"nn\" TO \"nn2\";\nCOMMENT ON CONSTRAINT \"nn2\" ON DOMAIN \"public\".\"d\" IS 'z'"},
			{"", `CREATE DOMAIN d AS int NOT NULL`, `CREATE DOMAIN "public"."d" AS integer NOT NULL`},
			{`CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL`, `CREATE DOMAIN d AS int CONSTRAINT nn NOT NULL; COMMENT ON CONSTRAINT nn ON DOMAIN d IS 'y'`,
				`COMMENT ON CONSTRAINT "nn" ON DOMAIN "public"."d" IS 'y'`},
		} {
			from, to := NewWithVersion(v), NewWithVersion(v)
			if tc.from != "" {
				execSQL(t, from, tc.from)
			}
			execSQL(t, to, tc.to)
			sql := GenerateMigration(from, to, Diff(from, to)).SQL()
			if sql != tc.want {
				t.Errorf("on %d, to %s: migration\n%s\nwant\n%s", v, tc.to, sql, tc.want)
			}
			execSQL(t, from, sql)
			if again := GenerateMigration(from, to, Diff(from, to)).SQL(); again != "" {
				t.Errorf("on %d, to %s: after the migration:\n%s", v, tc.to, again)
			}
		}
	}
}
