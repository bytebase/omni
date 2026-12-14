package driver

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"

	omnianalysis "github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	pganalysis "github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// notNullSchema holds PostgreSQL 18's not-null constraints of every kind the
// sync reads: a default name and one of the table's own, NO INHERIT, NOT
// VALID, a copy a child inherits (NOT VALID where the parent's was added
// after the child, valid where the child came after), a child's own
// constraint on a column it inherits, and a foreign table's.
const notNullSchema = `
CREATE SCHEMA nn;
CREATE TABLE nn.base (
    a int NOT NULL,
    b int CONSTRAINT b_nn NOT NULL,
    c int CONSTRAINT c_nn NOT NULL NO INHERIT,
    d int,
    e int
);
CREATE TABLE nn.child () INHERITS (nn.base);
ALTER TABLE nn.base ADD CONSTRAINT d_nn NOT NULL d NOT VALID;
ALTER TABLE nn.child ADD CONSTRAINT e_own NOT NULL e;
CREATE TABLE nn.child2 (f int CONSTRAINT f_nn NOT NULL NO INHERIT) INHERITS (nn.base);
CREATE TABLE nn.k (id int CONSTRAINT id_nn NOT NULL PRIMARY KEY);
CREATE FOREIGN DATA WRAPPER nn_w;
CREATE SERVER nn_s FOREIGN DATA WRAPPER nn_w;
CREATE FOREIGN TABLE nn.ft (x int CONSTRAINT x_nn NOT NULL NO INHERIT, y int, z int NOT NULL) SERVER nn_s;
ALTER FOREIGN TABLE nn.ft ADD CONSTRAINT y_nn NOT NULL y NOT VALID;
`

// notNullColumns lists each column of a table with its NOT NULL constraint
// as the sync read it.
func notNullColumns(columns []*metadatapb.ColumnMetadata) []string {
	var out []string
	for _, c := range columns {
		out = append(out, fmt.Sprintf("%s: nullable=%t name=%q no_inherit=%t not_valid=%t inherited=%t",
			c.GetName(), c.GetNullable(), c.GetNotNullConstraintName(), c.GetNotNullNoInherit(), c.GetNotNullNotValidated(), c.GetNotNullInherited()))
	}
	return out
}

// TestSyncNotNullConstraints syncs PostgreSQL 18's not-null constraints into
// the columns that hold them: the name, NO INHERIT, NOT VALID (the column
// stays NOT NULL, as attnotnull says), and whether the table only inherits
// the constraint. PostgreSQL 17 catalogs none, and its sync records none.
func TestSyncNotNullConstraints(t *testing.T) {
	d := openDriver(t, testcontainer.PG18)
	mustExec(t, d.db, notNullSchema)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{
		"base":   notNullColumns(findTable(t, m, "nn", "base").GetColumns()),
		"child":  notNullColumns(findTable(t, m, "nn", "child").GetColumns()),
		"child2": notNullColumns(findTable(t, m, "nn", "child2").GetColumns()),
		"k":      notNullColumns(findTable(t, m, "nn", "k").GetColumns()),
	}
	for _, s := range m.GetSchemas() {
		for _, ft := range s.GetExternalTables() {
			if s.GetName() == "nn" && ft.GetName() == "ft" {
				got["ft"] = notNullColumns(ft.GetColumns())
			}
		}
	}
	want := map[string][]string{
		"base": {
			`a: nullable=false name="base_a_not_null" no_inherit=false not_valid=false inherited=false`,
			`b: nullable=false name="b_nn" no_inherit=false not_valid=false inherited=false`,
			`c: nullable=false name="c_nn" no_inherit=true not_valid=false inherited=false`,
			`d: nullable=false name="d_nn" no_inherit=false not_valid=true inherited=false`,
			`e: nullable=true name="" no_inherit=false not_valid=false inherited=false`,
		},
		// A child added before the NOT VALID constraint takes a NOT VALID
		// copy; its own constraint on an inherited column is local.
		"child": {
			`a: nullable=false name="base_a_not_null" no_inherit=false not_valid=false inherited=true`,
			`b: nullable=false name="b_nn" no_inherit=false not_valid=false inherited=true`,
			`c: nullable=true name="" no_inherit=false not_valid=false inherited=false`,
			`d: nullable=false name="d_nn" no_inherit=false not_valid=true inherited=true`,
			`e: nullable=false name="e_own" no_inherit=false not_valid=false inherited=false`,
		},
		// A child added after it takes a valid copy.
		"child2": {
			`a: nullable=false name="base_a_not_null" no_inherit=false not_valid=false inherited=true`,
			`b: nullable=false name="b_nn" no_inherit=false not_valid=false inherited=true`,
			`c: nullable=true name="" no_inherit=false not_valid=false inherited=false`,
			`d: nullable=false name="d_nn" no_inherit=false not_valid=false inherited=true`,
			`e: nullable=true name="" no_inherit=false not_valid=false inherited=false`,
			`f: nullable=false name="f_nn" no_inherit=true not_valid=false inherited=false`,
		},
		"k": {
			`id: nullable=false name="id_nn" no_inherit=false not_valid=false inherited=false`,
		},
		"ft": {
			`x: nullable=false name="x_nn" no_inherit=true not_valid=false inherited=false`,
			`y: nullable=false name="y_nn" no_inherit=false not_valid=true inherited=false`,
			`z: nullable=false name="ft_z_not_null" no_inherit=false not_valid=false inherited=false`,
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("not-null constraints (-want +got):\n%s", diff)
	}

	// A target that carries none of the four fields, as a client that
	// drops them sends, is the synced schema: no migration renames,
	// validates or rewrites a constraint for their absence, either way.
	version := testcontainer.ServerVersion(t, testcontainer.PG18)
	stripped := proto.CloneOf(m)
	for _, s := range stripped.GetSchemas() {
		for _, table := range s.GetTables() {
			clearNotNullConstraints(table.GetColumns())
		}
		for _, ft := range s.GetExternalTables() {
			clearNotNullConstraints(ft.GetColumns())
		}
	}
	for _, dir := range []struct {
		name     string
		from, to *metadatapb.DatabaseSchemaMetadata
	}{{"to_stripped", m, stripped}, {"from_stripped", stripped, m}} {
		migration, err := engineMigrations(context.Background(), dir.to, version)["metadata"](dir.from)
		if err != nil {
			t.Fatal(err)
		}
		if migration != "" {
			t.Errorf("%s: the metadata migration is not empty:\n%s", dir.name, migration)
		}
	}
}

// validNotNulls returns m with its NOT VALID not-null constraints valid.
func validNotNulls(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	m = proto.CloneOf(m)
	for _, s := range m.GetSchemas() {
		for _, table := range s.GetTables() {
			for _, c := range table.GetColumns() {
				c.NotNullNotValidated = false
			}
		}
		for _, ft := range s.GetExternalTables() {
			for _, c := range ft.GetColumns() {
				c.NotNullNotValidated = false
			}
		}
	}
	return m
}

func clearNotNullConstraints(columns []*metadatapb.ColumnMetadata) {
	for _, c := range columns {
		c.NotNullConstraintName, c.NotNullNoInherit, c.NotNullNotValidated, c.NotNullInherited = "", false, false, false
	}
}

// TestSyncNotNullConstraintsBefore18 syncs a named NOT NULL on PostgreSQL
// 17, which catalogs no not-null constraint: the column records none.
func TestSyncNotNullConstraintsBefore18(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, `CREATE TABLE t (a int NOT NULL, b int)`)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{
		`a: nullable=false name="" no_inherit=false not_valid=false inherited=false`,
		`b: nullable=true name="" no_inherit=false not_valid=false inherited=false`,
	}, notNullColumns(findTable(t, m, "public", "t").GetColumns())); diff != "" {
		t.Errorf("columns (-want +got):\n%s", diff)
	}
}

// TestNotNullConstraintsRestore restores notNullSchema from its dump, from
// its SDL definition and through the SDL migration from an empty database on
// PostgreSQL 18, and syncs the restored database: each constraint comes back
// with its name and NO INHERIT, and from the dump with its validity. The SDL
// writes a NOT VALID one inside CREATE TABLE, which PostgreSQL makes valid
// there, as it does a CHECK (validChecks); LoadSDL keeps it NOT VALID, with
// every copy the parent's children inherit, as ALTER TABLE ... ADD
// CONSTRAINT ... NOT VALID makes them. A copy that is valid while the
// parent's constraint is NOT VALID, as child2's (made after the constraint),
// is a fact no CREATE TABLE states: declaring the constraint in the child
// makes it the child's own. The SDL migration restores child2's copy NOT
// VALID.
func TestNotNullConstraintsRestore(t *testing.T) {
	version := testcontainer.ServerVersion(t, testcontainer.PG18)
	sdlMigration := func(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
		target, err := sdlDefinition(m)
		if err != nil {
			return "", err
		}
		return pganalysis.Engine.SDLMigration(context.Background(), omnianalysis.SDLMigrationRequest{
			Target:        target,
			Current:       &omnianalysis.Database{Metadata: &metadatapb.DatabaseSchemaMetadata{}},
			EngineVersion: version,
		})
	}
	for _, r := range []struct {
		name   string
		render renderer
		want   func(*metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata
	}{
		{"dump", dumpDefinition, func(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata { return m }},
		{"sdl", sdlDefinition, validNotNulls},
		{"sdl_migration", sdlMigration, func(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
			m = proto.CloneOf(m)
			for _, c := range findTable(t, m, "nn", "child2").GetColumns() {
				if c.GetName() == "d" {
					c.NotNullNotValidated = true
				}
			}
			return m
		}},
	} {
		t.Run(r.name, func(t *testing.T) {
			source, restored := restoreDefinition(t, testcontainer.PG18, "omni_notnull_"+r.name, notNullSchema, r.render)
			if diff := restoreDiff(r.want(source), restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// notNullChange renames, validates and changes the NO INHERIT of
// notNullMigrationSchema's constraints, a serial column's among them, which
// SDL writes as its sequence and default once it is NO INHERIT;
// notNullDefaultNameChange renames a constraint to and from its default name.
const (
	notNullMigrationSchema = `
CREATE SCHEMA nn;
CREATE TABLE nn.p (a int CONSTRAINT a_nn NOT NULL, e int);
CREATE TABLE nn.ch (f int CONSTRAINT f_nn NOT NULL) INHERITS (nn.p);
ALTER TABLE nn.p ADD CONSTRAINT e_nn NOT NULL e NOT VALID;
CREATE TABLE nn.t (
    b int CONSTRAINT b_nn NOT NULL,
    c int CONSTRAINT c_nn NOT NULL,
    d int CONSTRAINT d_nn NOT NULL NO INHERIT,
    e serial
);
`
	notNullChange = `
ALTER TABLE nn.p RENAME CONSTRAINT a_nn TO a_renamed;
ALTER TABLE nn.p VALIDATE CONSTRAINT e_nn;
ALTER TABLE nn.ch RENAME CONSTRAINT f_nn TO f_renamed;
ALTER TABLE nn.t ALTER CONSTRAINT b_nn NO INHERIT;
ALTER TABLE nn.t RENAME CONSTRAINT c_nn TO c_renamed;
ALTER TABLE nn.t ALTER CONSTRAINT c_renamed NO INHERIT;
ALTER TABLE nn.t ALTER CONSTRAINT d_nn INHERIT;
ALTER TABLE nn.t ALTER CONSTRAINT t_e_not_null NO INHERIT;
`
	notNullDefaultNameChange = `
ALTER TABLE nn.p RENAME CONSTRAINT a_nn TO p_a_not_null;
ALTER TABLE nn.t RENAME CONSTRAINT b_nn TO t_b_not_null;
`
	notNullSwapChange = `
ALTER TABLE nn.t RENAME CONSTRAINT b_nn TO swapped;
ALTER TABLE nn.t RENAME CONSTRAINT c_nn TO b_nn;
ALTER TABLE nn.t RENAME CONSTRAINT swapped TO c_nn;
ALTER TABLE nn.p RENAME CONSTRAINT a_nn TO swapped;
ALTER TABLE nn.p RENAME CONSTRAINT e_nn TO a_nn;
ALTER TABLE nn.p RENAME CONSTRAINT swapped TO e_nn;
`
	notNullLocalChange = `
ALTER TABLE nn.ch ALTER COLUMN a SET NOT NULL;
`
)

// TestSyncedNotNullConstraintsMigrate migrates on PostgreSQL 18 between
// schemas whose not-null constraints differ in name, NO INHERIT and validity,
// both ways, through the metadata migration and the synced SDL, as Bytebase
// asks pg/analysis's Engine for them with the server's version, and syncs the
// target again; a second migration finds nothing to do. A rename to or from
// a default name is the metadata migration's: the SDL writes no default
// name, and a NOT NULL that names none keeps the constraint's name. Names
// swapped within a table, and the copies its children inherit, go through a
// temporary name. A child taking its inherited constraint
// as its own goes forward only: no ALTER makes a table's own constraint one
// it only inherits. The metadata migration writes no foreign table; the
// planner's oracle (pg/catalog TestMigrationPlannerMatchesPostgres) renames
// one.
func TestSyncedNotNullConstraintsMigrate(t *testing.T) {
	ctx := context.Background()
	version := testcontainer.ServerVersion(t, testcontainer.PG18)
	for _, change := range []struct {
		name, change string
		kinds        []string
		forwardOnly  bool
	}{
		{"change", notNullChange, []string{"metadata", "sdl"}, false},
		{"default", notNullDefaultNameChange, []string{"metadata"}, false},
		{"swap", notNullSwapChange, []string{"metadata", "sdl"}, false},
		{"local", notNullLocalChange, []string{"metadata", "sdl"}, true},
	} {
		for _, dir := range []struct{ name, from, to string }{
			{"forward", notNullMigrationSchema, notNullMigrationSchema + change.change},
			{"reverse", notNullMigrationSchema + change.change, notNullMigrationSchema},
		} {
			if change.forwardOnly && dir.name == "reverse" {
				continue
			}
			prefix := "omni_nn_" + change.name + "_" + dir.name
			target := syncSetup(t, testcontainer.PG18, prefix+"_target", dir.to)
			migrations := engineMigrations(ctx, target.meta, version)
			for _, kind := range change.kinds {
				source := syncSetup(t, testcontainer.PG18, prefix+"_"+kind, dir.from)
				migration, err := migrations[kind](source.meta)
				if err != nil {
					t.Fatalf("%s %s %s: %v", change.name, dir.name, kind, err)
				}
				if _, err := source.db.ExecContext(ctx, migration); err != nil {
					t.Fatalf("%s %s %s migration failed: %v\n%s", change.name, dir.name, kind, err, migration)
				}
				migrated, err := source.SyncDatabase(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if diff := restoreDiff(target.meta, migrated); diff != "" {
					t.Errorf("%s %s %s migration leaves the database different from its target (-target +migrated):\n%s\n%s", change.name, dir.name, kind, diff, migration)
				}
				if again, err := migrations[kind](migrated); err != nil || again != "" {
					t.Errorf("%s %s %s: a second migration is not empty (%v):\n%s", change.name, dir.name, kind, err, again)
				}
			}
		}
	}
}
