package catalog

import (
	"context"
	"strings"
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestEnforcedVersionSemantics holds [NOT] ENFORCED to each release: a
// PostgreSQL 17 catalog refuses the clause with a syntax error, as 17's
// grammar does, before it looks at anything the statement names; a
// PostgreSQL 18 catalog does what 18 does. Each code was read from
// postgres:17.12-alpine and postgres:18.7-alpine.
func TestEnforcedVersionSemantics(t *testing.T) {
	keyed := `CREATE TABLE p (b int PRIMARY KEY);
CREATE TABLE t (a int, c int CONSTRAINT c_pos CHECK (c > 0), CONSTRAINT f FOREIGN KEY (a) REFERENCES p DEFERRABLE INITIALLY DEFERRED);`
	parted := `CREATE TABLE p (b int PRIMARY KEY);
CREATE TABLE a (b int, a int, d int, PRIMARY KEY (b, a)) PARTITION BY RANGE (a);
CREATE TABLE a_p1 PARTITION OF a FOR VALUES FROM (0) TO (100);
ALTER TABLE a ADD CONSTRAINT a_fk FOREIGN KEY (d) REFERENCES p;`
	for _, tc := range []struct {
		name, setup, stmt string
		want17, want18    string
	}{
		{"add_check_enforced", keyed, "ALTER TABLE t ADD CHECK (a > 0) ENFORCED", CodeSyntaxError, ""},
		{"add_check_not_enforced", keyed, "ALTER TABLE t ADD CONSTRAINT k CHECK (a > 0) NOT ENFORCED", CodeSyntaxError, ""},
		{"add_check_missing_table", "", "ALTER TABLE t ADD CHECK (a > 0) NOT ENFORCED", CodeSyntaxError, CodeUndefinedTable},
		{"add_fk_not_enforced", keyed, "ALTER TABLE t ADD FOREIGN KEY (c) REFERENCES p NOT ENFORCED", CodeSyntaxError, ""},
		{"column_check_not_enforced", "", "CREATE TABLE n (a int CHECK (a > 0) NOT ENFORCED)", CodeSyntaxError, ""},
		{"column_misplaced", "", "CREATE TABLE n (a int ENFORCED)", CodeSyntaxError, CodeSyntaxError},
		{"create_domain", "", "CREATE DOMAIN d AS int CHECK (VALUE > 0) NOT ENFORCED", CodeSyntaxError, CodeInvalidObjectDefinition},
		{"create_domain_missing_type", "", "CREATE DOMAIN d AS nope ENFORCED", CodeSyntaxError, CodeUndefinedObject},
		{"alter_constraint_fk", keyed, "ALTER TABLE t ALTER CONSTRAINT f NOT ENFORCED", CodeSyntaxError, ""},
		{"alter_constraint_check", keyed, "ALTER TABLE t ALTER CONSTRAINT c_pos ENFORCED", CodeSyntaxError, CodeWrongObjectType},
		{"alter_constraint_missing", keyed, "ALTER TABLE t ALTER CONSTRAINT nope ENFORCED", CodeSyntaxError, CodeUndefinedObject},
		// Without ENFORCED: 17 alters nothing but a foreign key, and 18 only
		// refuses what the statement names.
		{"alter_constraint_bare_check", keyed, "ALTER TABLE t ALTER CONSTRAINT c_pos", CodeWrongObjectType, ""},
		{"alter_constraint_deferrable_check", keyed, "ALTER TABLE t ALTER CONSTRAINT c_pos DEFERRABLE", CodeWrongObjectType, CodeWrongObjectType},
		{"validate_not_enforced", keyed + "ALTER TABLE t ALTER CONSTRAINT f NOT ENFORCED;", "ALTER TABLE t VALIDATE CONSTRAINT f", "", CodeObjectNotInPrerequisiteState},
		// A partition's copy of its parent's key is altered through the
		// parent; 17 refused it with no SQLSTATE of its own.
		{"alter_constraint_derived", parted, "ALTER TABLE a_p1 ALTER CONSTRAINT a_fk DEFERRABLE", CodeInternalError, CodeObjectNotInPrerequisiteState},
		{"alter_constraint_only_partitioned", parted, "ALTER TABLE ONLY a ALTER CONSTRAINT a_fk DEFERRABLE", "", CodeInvalidTableDefinition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, _ := execCodeVersion(t, PG17, onlyPG18Setup(tc.setup, PG17), tc.stmt); got != tc.want17 {
				t.Errorf("PG17 %s: got code %q, want %q", tc.stmt, got, tc.want17)
			}
			if got, _ := execCodeVersion(t, PG18, tc.setup, tc.stmt); got != tc.want18 {
				t.Errorf("PG18 %s: got code %q, want %q", tc.stmt, got, tc.want18)
			}
		})
	}
}

// onlyPG18Setup drops from setup the statements a PostgreSQL 17 catalog
// refuses, so a case can share a setup that uses PostgreSQL 18's syntax.
func onlyPG18Setup(setup string, v Version) string {
	if v >= PG18 {
		return setup
	}
	var kept []string
	for _, stmt := range strings.SplitAfter(setup, ";") {
		if !strings.Contains(stmt, "ENFORCED") {
			kept = append(kept, stmt)
		}
	}
	return strings.Join(kept, "")
}

// TestAlterConstraintDeferrability holds ALTER CONSTRAINT on a foreign key
// with no attribute to each release: PostgreSQL 17 resets its deferrability,
// PostgreSQL 18 leaves it.
func TestAlterConstraintDeferrability(t *testing.T) {
	setup := `CREATE TABLE p (b int PRIMARY KEY);
CREATE TABLE t (a int, CONSTRAINT f FOREIGN KEY (a) REFERENCES p DEFERRABLE INITIALLY DEFERRED);`
	for _, tc := range []struct {
		v                    Version
		stmt                 string
		deferrable, deferred bool
	}{
		{PG17, "ALTER TABLE t ALTER CONSTRAINT f", false, false},
		{PG18, "ALTER TABLE t ALTER CONSTRAINT f", true, true},
		{PG17, "ALTER TABLE t ALTER CONSTRAINT f INITIALLY IMMEDIATE", false, false},
		{PG18, "ALTER TABLE t ALTER CONSTRAINT f INITIALLY IMMEDIATE", false, false},
		{PG18, "ALTER TABLE t ALTER CONSTRAINT f NOT ENFORCED", true, true},
	} {
		code, c := execCodeVersion(t, tc.v, setup, tc.stmt)
		if code != "" {
			t.Fatalf("PG%d %s: %s", tc.v, tc.stmt, code)
		}
		con := c.constraintNamedOn(t, "t", "f")
		if con.Deferrable != tc.deferrable || con.Deferred != tc.deferred {
			t.Errorf("PG%d %s: DEFERRABLE %t INITIALLY DEFERRED %t, want %t %t", tc.v, tc.stmt, con.Deferrable, con.Deferred, tc.deferrable, tc.deferred)
		}
	}
}

// constraintNamedOn returns the constraint name of public.table.
func (c *Catalog) constraintNamedOn(t *testing.T, table, name string) *Constraint {
	t.Helper()
	rel := c.GetRelation("public", table)
	if rel == nil {
		t.Fatalf("no table %s", table)
	}
	for _, con := range c.ConstraintsOf(rel.OID) {
		if con.Name == name {
			return con
		}
	}
	t.Fatalf("no constraint %s on %s", name, table)
	return nil
}

// TestEnforcedStorage holds what a PostgreSQL 18 catalog stores for NOT
// ENFORCED, as pg_constraint does on postgres:18.7-alpine: conenforced off
// and convalidated with it, for a column's and a table's check and foreign
// key; ALTER CONSTRAINT ... ENFORCED validates a key again; a table that
// inherits or copies a check takes its enforceability; a local enforced
// check makes an inherited NOT ENFORCED one enforced.
func TestEnforcedStorage(t *testing.T) {
	type state struct{ notEnforced, validated bool }
	for _, tc := range []struct {
		name, sql string
		want      map[string]map[string]state
	}{
		{"create_table", `CREATE TABLE p (b int PRIMARY KEY);
CREATE TABLE t (a int CHECK (a > 0) NOT ENFORCED REFERENCES p NOT ENFORCED, c int,
  CONSTRAINT c_pos CHECK (c > 0) ENFORCED, CONSTRAINT c_fk FOREIGN KEY (c) REFERENCES p NOT ENFORCED);`,
			map[string]map[string]state{"t": {"t_a_check": {true, false}, "t_a_fkey": {true, false}, "c_pos": {false, true}, "c_fk": {true, false}}}},
		{"alter_constraint", `CREATE TABLE p (b int PRIMARY KEY);
CREATE TABLE t (a int, CONSTRAINT f FOREIGN KEY (a) REFERENCES p NOT ENFORCED);
ALTER TABLE t ALTER CONSTRAINT f ENFORCED;`,
			map[string]map[string]state{"t": {"f": {false, true}}}},
		{"inherit_and_like", `CREATE TABLE p (a int, CONSTRAINT k CHECK (a > 0) NOT ENFORCED);
CREATE TABLE ch () INHERITS (p);
CREATE TABLE l (LIKE p INCLUDING CONSTRAINTS);`,
			map[string]map[string]state{"ch": {"k": {true, false}}, "l": {"k": {true, false}}}},
		{"local_enforced_merge", `CREATE TABLE p (a int, CONSTRAINT k CHECK (a > 0) NOT ENFORCED);
CREATE TABLE ch (CONSTRAINT k CHECK (a > 0)) INHERITS (p);`,
			map[string]map[string]state{"ch": {"k": {false, true}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, c := execCodeVersion(t, PG18, "", tc.sql)
			if code != "" {
				t.Fatalf("Exec: %s", code)
			}
			for table, cons := range tc.want {
				for name, want := range cons {
					con := c.constraintNamedOn(t, table, name)
					if got := (state{con.NotEnforced, con.Validated}); got != want {
						t.Errorf("%s.%s: NotEnforced %t Validated %t, want %t %t", table, name, got.notEnforced, got.validated, want.notEnforced, want.validated)
					}
				}
			}
		})
	}
}

// TestEnforcedMigration holds the DDL a PostgreSQL 18 catalog writes for
// enforceability: NOT ENFORCED where pg_get_constraintdef writes it, in place
// of NOT VALID; a foreign key's enforceability changed in place by ALTER
// CONSTRAINT, unless the key is to be enforced and NOT VALID, which ALTER
// CONSTRAINT ... ENFORCED would validate; and a check's by dropping and adding
// it, which is all PostgreSQL alters a check by. Each migration was run on
// postgres:18.7-alpine and leaves the target's pg_get_constraintdef.
func TestEnforcedMigration(t *testing.T) {
	base := `CREATE TABLE p (b int PRIMARY KEY);
CREATE TABLE t (a int, c int);
`
	for _, tc := range []struct {
		name, from, to string
		want, notWant  []string
	}{
		{
			name: "add",
			from: base,
			to:   base + "ALTER TABLE t ADD CONSTRAINT k CHECK (a > 0) NOT ENFORCED; ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES p NOT ENFORCED;",
			want: []string{"ADD CONSTRAINT k CHECK ((a > 0)) NOT ENFORCED", "ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES public.p (b) NOT ENFORCED"},
		},
		{
			name:    "fk_not_enforced",
			from:    base + "ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES p;",
			to:      base + "ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES p NOT ENFORCED;",
			want:    []string{"ALTER CONSTRAINT f NOT ENFORCED NOT DEFERRABLE INITIALLY IMMEDIATE"},
			notWant: []string{"DROP CONSTRAINT"},
		},
		{
			name:    "fk_enforced",
			from:    base + "ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES p NOT ENFORCED;",
			to:      base + "ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES p DEFERRABLE;",
			want:    []string{"ALTER CONSTRAINT f ENFORCED DEFERRABLE INITIALLY IMMEDIATE"},
			notWant: []string{"DROP CONSTRAINT"},
		},
		{
			name: "fk_enforced_not_valid",
			from: base + "ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES p NOT ENFORCED;",
			to:   base + "ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES p NOT VALID;",
			want: []string{"DROP CONSTRAINT f", "ADD CONSTRAINT f FOREIGN KEY (c) REFERENCES public.p (b) NOT VALID"},
		},
		{
			name: "check_not_enforced",
			from: base + "ALTER TABLE t ADD CONSTRAINT k CHECK (a > 0);",
			to:   base + "ALTER TABLE t ADD CONSTRAINT k CHECK (a > 0) NOT ENFORCED;",
			want: []string{"DROP CONSTRAINT k", "ADD CONSTRAINT k CHECK ((a > 0)) NOT ENFORCED"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, err := LoadSQLWithVersion(tc.from, PG18)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQLWithVersion(tc.to, PG18)
			if err != nil {
				t.Fatal(err)
			}
			sql := GenerateMigration(from, to, Diff(from, to)).SQL()
			for _, want := range tc.want {
				if !strings.Contains(sql, want) {
					t.Errorf("the migration has no %q:\n%s", want, sql)
				}
			}
			for _, notWant := range tc.notWant {
				if strings.Contains(sql, notWant) {
					t.Errorf("the migration has %q:\n%s", notWant, sql)
				}
			}
			if again := Diff(to, to); !again.IsEmpty() {
				t.Errorf("a catalog differs from itself")
			}
		})
	}
}

// TestEnforcedConstraintMetadata holds a synced NOT ENFORCED check, whose
// expression ends as pg_get_constraintdef writes it, and foreign key, which
// sync records in its NotEnforced: the definition declares the check in
// CREATE TABLE, which keeps NOT ENFORCED on PostgreSQL 18, while a NOT VALID
// check is added after the table, and writes the key NOT ENFORCED; and a
// catalog installs both NOT ENFORCED, whatever release it simulates, as the
// snapshot's server took them.
func TestEnforcedConstraintMetadata(t *testing.T) {
	m := &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{{
		Name: "public",
		Tables: []*metadatapb.TableMetadata{{
			Name:    "t",
			Columns: []*metadatapb.ColumnMetadata{{Name: "a", Type: "integer", Nullable: true}},
			Indexes: []*metadatapb.IndexMetadata{{Name: "t_pkey", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"a"}, Definition: "CREATE UNIQUE INDEX t_pkey ON public.t USING btree (a)"}},
			CheckConstraints: []*metadatapb.CheckConstraintMetadata{
				{Name: "k", Expression: "(a > 0) NOT ENFORCED", NotEnforced: true},
				{Name: "k2", Expression: "(a < 10) NOT VALID"},
			},
			ForeignKeys: []*metadatapb.ForeignKeyMetadata{
				{Name: "f", Columns: []string{"a"}, ReferencedSchema: "public", ReferencedTable: "t", ReferencedColumns: []string{"a"}, OnDelete: "NO ACTION", OnUpdate: "NO ACTION", MatchType: "SIMPLE", NotEnforced: true},
			},
		}},
	}}}
	for _, sdl := range []bool{false, true} {
		out, err := DatabaseDefinition(m, DefinitionOptions{SDLFormat: sdl})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, `CONSTRAINT "k" CHECK (a > 0) NOT ENFORCED`) || !strings.Contains(out, `NOT VALID`) {
			t.Errorf("the definition (SDL %t) writes the checks otherwise:\n%s", sdl, out)
		}
		if !strings.Contains(out, `("a") NOT ENFORCED`) {
			t.Errorf("the definition (SDL %t) writes the key enforced:\n%s", sdl, out)
		}
	}
	for _, v := range []Version{PG17, PG18} {
		c := NewWithVersion(v)
		if _, err := c.LoadMetadata(context.Background(), m, LoadMetadataOptions{Full: true}); err != nil {
			t.Fatal(err)
		}
		k := c.constraintNamedOn(t, "t", "k")
		if !k.NotEnforced || k.Validated {
			t.Errorf("PG%d: k NotEnforced %t Validated %t, want true false", v, k.NotEnforced, k.Validated)
		}
		if k2 := c.constraintNamedOn(t, "t", "k2"); k2.NotEnforced || k2.Validated {
			t.Errorf("PG%d: k2 NotEnforced %t Validated %t, want false false", v, k2.NotEnforced, k2.Validated)
		}
		if f := c.constraintNamedOn(t, "t", "f"); !f.NotEnforced || f.Validated {
			t.Errorf("PG%d: f NotEnforced %t Validated %t, want true false", v, f.NotEnforced, f.Validated)
		}
	}
}

// TestEnforcedInheritRefusalLeavesChild holds that ALTER TABLE ... INHERIT
// refuses an enforced parent CHECK over a NOT ENFORCED child one before it
// merges any column: the child keeps its columns as they were and gains no
// parent.
func TestEnforcedInheritRefusalLeavesChild(t *testing.T) {
	setup := `CREATE TABLE p (a int, CONSTRAINT k CHECK (a > 0));
CREATE TABLE ch (a int, CONSTRAINT k CHECK (a > 0) NOT ENFORCED);`
	code, c := execCodeVersion(t, PG18, setup, "ALTER TABLE ch INHERIT p")
	if code != CodeInvalidObjectDefinition {
		t.Fatalf("got code %q, want %q", code, CodeInvalidObjectDefinition)
	}
	ch := c.GetRelation("public", "ch")
	if ch.Columns[0].InhCount != 0 || len(ch.InhParents) != 0 {
		t.Errorf("the refused INHERIT changed ch: a's InhCount %d, parents %v", ch.Columns[0].InhCount, ch.InhParents)
	}
}
