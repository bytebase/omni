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
// constraint on a column it inherits, a foreign table's, and comments on
// them. Its partitions hold their parent's under the parent's name, one a
// column element names (pt1_b_own), the names of a table attached with its
// own (pt2_a_own) and NO INHERIT on a column the parent leaves nullable, a
// NOT VALID copy in each partition that existed when the parent added it,
// at every level, but in the one that validated it (pt1), a valid copy in
// the partition made after it (pt4), and a NOT VALID constraint of a
// partition's own, with comments. A partition of a table that holds no NOT
// NULL holds one of its own (free1).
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
COMMENT ON CONSTRAINT base_a_not_null ON nn.base IS 'base a';
COMMENT ON CONSTRAINT base_a_not_null ON nn.child IS 'child copy';
COMMENT ON CONSTRAINT c_nn ON nn.base IS 'no inherit';
COMMENT ON CONSTRAINT d_nn ON nn.base IS 'not valid';
COMMENT ON CONSTRAINT x_nn ON nn.ft IS 'foreign';
CREATE TABLE nn.pt (a int NOT NULL, b int, c int, d int) PARTITION BY LIST (a);
CREATE TABLE nn.pt1 PARTITION OF nn.pt (b CONSTRAINT pt1_b_own NOT NULL) FOR VALUES IN (1);
CREATE TABLE nn.pt2 (a int CONSTRAINT pt2_a_own NOT NULL, b int, c int NOT NULL NO INHERIT, d int);
ALTER TABLE nn.pt ATTACH PARTITION nn.pt2 FOR VALUES IN (2);
CREATE TABLE nn.pt3 PARTITION OF nn.pt FOR VALUES IN (3) PARTITION BY LIST (b);
CREATE TABLE nn.pt31 PARTITION OF nn.pt3 FOR VALUES IN (31);
ALTER TABLE nn.pt ADD CONSTRAINT pt_d_nv NOT NULL d NOT VALID;
ALTER TABLE nn.pt1 VALIDATE CONSTRAINT pt_d_nv;
CREATE TABLE nn.pt4 PARTITION OF nn.pt FOR VALUES IN (4);
ALTER TABLE nn.pt4 ADD CONSTRAINT pt4_c_nv NOT NULL c NOT VALID;
COMMENT ON CONSTRAINT pt_a_not_null ON nn.pt IS 'parent';
COMMENT ON CONSTRAINT pt_a_not_null ON nn.pt1 IS 'pt1 copy';
COMMENT ON CONSTRAINT pt2_a_own ON nn.pt2 IS 'pt2 own';
COMMENT ON CONSTRAINT pt4_c_nv ON nn.pt4 IS 'pt4 not valid';
CREATE TABLE nn.free (a int, b int) PARTITION BY LIST (a);
CREATE TABLE nn.free1 PARTITION OF nn.free (b CONSTRAINT free1_b_own NOT NULL) FOR VALUES IN (1);
CREATE TABLE nn.free2 PARTITION OF nn.free FOR VALUES IN (2);
`

// notNullColumns lists each column of a table with its NOT NULL constraint
// as the sync read it.
func notNullColumns(columns []*metadatapb.ColumnMetadata) []string {
	var out []string
	for _, c := range columns {
		out = append(out, fmt.Sprintf("%s: nullable=%t name=%q no_inherit=%t not_valid=%t inherited=%t comment=%q",
			c.GetName(), c.GetNullable(), c.GetNotNullConstraintName(), c.GetNotNullNoInherit(), c.GetNotNullNotValidated(), c.GetNotNullInherited(), c.GetNotNullConstraintComment()))
	}
	return out
}

// partitionNotNullConstraints lists the NOT NULL constraints the sync read for
// each partition of a table, at every level, by partition.
func partitionNotNullConstraints(table *metadatapb.TableMetadata) map[string][]string {
	out := map[string][]string{}
	var walk func([]*metadatapb.TablePartitionMetadata)
	walk = func(partitions []*metadatapb.TablePartitionMetadata) {
		for _, p := range partitions {
			list := []string{}
			for _, nn := range p.GetNotNullConstraints() {
				list = append(list, fmt.Sprintf("%s: name=%q no_inherit=%t not_valid=%t comment=%q",
					nn.GetColumn(), nn.GetName(), nn.GetNoInherit(), nn.GetNotValidated(), nn.GetComment()))
			}
			out[p.GetName()] = list
			walk(p.GetSubpartitions())
		}
	}
	walk(table.GetPartitions())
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
		"pt":     notNullColumns(findTable(t, m, "nn", "pt").GetColumns()),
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
			`a: nullable=false name="base_a_not_null" no_inherit=false not_valid=false inherited=false comment="base a"`,
			`b: nullable=false name="b_nn" no_inherit=false not_valid=false inherited=false comment=""`,
			`c: nullable=false name="c_nn" no_inherit=true not_valid=false inherited=false comment="no inherit"`,
			`d: nullable=false name="d_nn" no_inherit=false not_valid=true inherited=false comment="not valid"`,
			`e: nullable=true name="" no_inherit=false not_valid=false inherited=false comment=""`,
		},
		// A child added before the NOT VALID constraint takes a NOT VALID
		// copy; its own constraint on an inherited column is local.
		"child": {
			`a: nullable=false name="base_a_not_null" no_inherit=false not_valid=false inherited=true comment="child copy"`,
			`b: nullable=false name="b_nn" no_inherit=false not_valid=false inherited=true comment=""`,
			`c: nullable=true name="" no_inherit=false not_valid=false inherited=false comment=""`,
			`d: nullable=false name="d_nn" no_inherit=false not_valid=true inherited=true comment=""`,
			`e: nullable=false name="e_own" no_inherit=false not_valid=false inherited=false comment=""`,
		},
		// A child added after it takes a valid copy.
		"child2": {
			`a: nullable=false name="base_a_not_null" no_inherit=false not_valid=false inherited=true comment=""`,
			`b: nullable=false name="b_nn" no_inherit=false not_valid=false inherited=true comment=""`,
			`c: nullable=true name="" no_inherit=false not_valid=false inherited=false comment=""`,
			`d: nullable=false name="d_nn" no_inherit=false not_valid=false inherited=true comment=""`,
			`e: nullable=true name="" no_inherit=false not_valid=false inherited=false comment=""`,
			`f: nullable=false name="f_nn" no_inherit=true not_valid=false inherited=false comment=""`,
		},
		"k": {
			`id: nullable=false name="id_nn" no_inherit=false not_valid=false inherited=false comment=""`,
		},
		"ft": {
			`x: nullable=false name="x_nn" no_inherit=true not_valid=false inherited=false comment="foreign"`,
			`y: nullable=false name="y_nn" no_inherit=false not_valid=true inherited=false comment=""`,
			`z: nullable=false name="ft_z_not_null" no_inherit=false not_valid=false inherited=false comment=""`,
		},
		// A partitioned table's columns hold its own constraints; its
		// partitions' are listed below.
		"pt": {
			`a: nullable=false name="pt_a_not_null" no_inherit=false not_valid=false inherited=false comment="parent"`,
			`b: nullable=true name="" no_inherit=false not_valid=false inherited=false comment=""`,
			`c: nullable=true name="" no_inherit=false not_valid=false inherited=false comment=""`,
			`d: nullable=false name="pt_d_nv" no_inherit=false not_valid=true inherited=false comment=""`,
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("not-null constraints (-want +got):\n%s", diff)
	}
	wantPartitions := map[string][]string{
		// A partition takes its parent's constraint under the parent's name;
		// pt1 validated its copy of pt_d_nv.
		"pt1": {
			`a: name="pt_a_not_null" no_inherit=false not_valid=false comment="pt1 copy"`,
			`b: name="pt1_b_own" no_inherit=false not_valid=false comment=""`,
			`d: name="pt_d_nv" no_inherit=false not_valid=false comment=""`,
		},
		// A table attached keeps the names it held, and NO INHERIT on a
		// column its parent leaves nullable.
		"pt2": {
			`a: name="pt2_a_own" no_inherit=false not_valid=false comment="pt2 own"`,
			`c: name="pt2_c_not_null" no_inherit=true not_valid=false comment=""`,
			`d: name="pt_d_nv" no_inherit=false not_valid=true comment=""`,
		},
		"pt3": {
			`a: name="pt_a_not_null" no_inherit=false not_valid=false comment=""`,
			`d: name="pt_d_nv" no_inherit=false not_valid=true comment=""`,
		},
		"pt31": {
			`a: name="pt_a_not_null" no_inherit=false not_valid=false comment=""`,
			`d: name="pt_d_nv" no_inherit=false not_valid=true comment=""`,
		},
		// Made after the parent's NOT VALID constraint, pt4 takes it valid.
		"pt4": {
			`a: name="pt_a_not_null" no_inherit=false not_valid=false comment=""`,
			`c: name="pt4_c_nv" no_inherit=false not_valid=true comment="pt4 not valid"`,
			`d: name="pt_d_nv" no_inherit=false not_valid=false comment=""`,
		},
	}
	if diff := cmp.Diff(wantPartitions, partitionNotNullConstraints(findTable(t, m, "nn", "pt"))); diff != "" {
		t.Errorf("partitions' not-null constraints (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(map[string][]string{
		"free1": {`b: name="free1_b_own" no_inherit=false not_valid=false comment=""`},
		"free2": {},
	}, partitionNotNullConstraints(findTable(t, m, "nn", "free"))); diff != "" {
		t.Errorf("free's partitions' not-null constraints (-want +got):\n%s", diff)
	}

	// A target that carries none of the fields, as a client that drops them
	// sends, is the synced schema: no migration renames, validates, comments
	// or rewrites a constraint for their absence. Nor is one that carries the
	// names and not the comments and partitions' lists, as Bytebase's API
	// sends until it carries them. A source is a sync, which records what the
	// database holds (TestSyncedNotNullConstraintsMigrate's "first").
	version := testcontainer.ServerVersion(t, testcontainer.PG18)
	for _, strip := range []struct {
		name  string
		clear func([]*metadatapb.ColumnMetadata)
	}{{"stripped", clearNotNullConstraints}, {"api", clearNotNullComments}} {
		stripped := proto.CloneOf(m)
		for _, s := range stripped.GetSchemas() {
			for _, table := range s.GetTables() {
				strip.clear(table.GetColumns())
				clearPartitionNotNullConstraints(table.GetPartitions())
			}
			for _, ft := range s.GetExternalTables() {
				strip.clear(ft.GetColumns())
			}
		}
		migration, err := engineMigrations(context.Background(), stripped, version)["metadata"](m)
		if err != nil {
			t.Fatal(err)
		}
		if migration != "" {
			t.Errorf("to_%s: the metadata migration is not empty:\n%s", strip.name, migration)
		}
	}
}

// validNotNulls returns m with its NOT VALID not-null constraints valid,
// its partitions' among them.
func validNotNulls(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	m = proto.CloneOf(m)
	for _, s := range m.GetSchemas() {
		for _, table := range s.GetTables() {
			for _, c := range table.GetColumns() {
				c.NotNullNotValidated = false
			}
			forEachPartitionNotNull(table.GetPartitions(), func(_ *metadatapb.TablePartitionMetadata, nn *metadatapb.NotNullConstraintMetadata) {
				nn.NotValidated = false
			})
		}
		for _, ft := range s.GetExternalTables() {
			for _, c := range ft.GetColumns() {
				c.NotNullNotValidated = false
			}
		}
	}
	return m
}

// forEachPartitionNotNull calls f with each NOT NULL constraint of each
// partition, at every level.
func forEachPartitionNotNull(partitions []*metadatapb.TablePartitionMetadata, f func(*metadatapb.TablePartitionMetadata, *metadatapb.NotNullConstraintMetadata)) {
	for _, p := range partitions {
		for _, nn := range p.GetNotNullConstraints() {
			f(p, nn)
		}
		forEachPartitionNotNull(p.GetSubpartitions(), f)
	}
}

func clearNotNullConstraints(columns []*metadatapb.ColumnMetadata) {
	for _, c := range columns {
		c.NotNullConstraintName, c.NotNullNoInherit, c.NotNullNotValidated, c.NotNullInherited, c.NotNullConstraintComment = "", false, false, false, ""
	}
}

func clearNotNullComments(columns []*metadatapb.ColumnMetadata) {
	for _, c := range columns {
		c.NotNullConstraintComment = ""
	}
}

func clearPartitionNotNullConstraints(partitions []*metadatapb.TablePartitionMetadata) {
	for _, p := range partitions {
		p.NotNullConstraints = nil
		clearPartitionNotNullConstraints(p.GetSubpartitions())
	}
}

// TestSyncNotNullConstraintsBefore18 syncs a named NOT NULL on PostgreSQL
// 17, which catalogs no not-null constraint: the column records none, and a
// partition holding a NOT NULL of its own records none either.
func TestSyncNotNullConstraintsBefore18(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, `CREATE TABLE t (a int NOT NULL, b int);
CREATE TABLE pt (a int NOT NULL, b int) PARTITION BY LIST (a);
CREATE TABLE pt1 PARTITION OF pt (b CONSTRAINT pt1_b_own NOT NULL) FOR VALUES IN (1)`)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{
		`a: nullable=false name="" no_inherit=false not_valid=false inherited=false comment=""`,
		`b: nullable=true name="" no_inherit=false not_valid=false inherited=false comment=""`,
	}, notNullColumns(findTable(t, m, "public", "t").GetColumns())); diff != "" {
		t.Errorf("columns (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(map[string][]string{"pt1": {}}, partitionNotNullConstraints(findTable(t, m, "public", "pt"))); diff != "" {
		t.Errorf("partitions (-want +got):\n%s", diff)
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

// TestPartitionNotNullDefinitionsRestore restores from its dump and its SDL
// on PostgreSQL 18 a leaf partition whose primary key's column holds a NO
// INHERIT NOT NULL constraint of its own, which ADD PRIMARY KEY refuses
// (55000), so the dump makes it NO INHERIT once the key exists; and, from the
// dump, the comments on the NOT NULL constraints of a foreign partition and
// a foreign subpartition. The SDL writes the key inside the partition and has
// no ALTER, so it leaves the constraint inheritable, as it does a table's key
// column's; it writes no foreign partition, so the foreign ones are the
// dump's alone.
func TestPartitionNotNullDefinitionsRestore(t *testing.T) {
	const key = `
CREATE SCHEMA nk;
CREATE TABLE nk.pt (a int NOT NULL, b int) PARTITION BY LIST (a);
CREATE TABLE nk.pt_key PARTITION OF nk.pt FOR VALUES IN (1);
ALTER TABLE nk.pt_key ADD CONSTRAINT pt_key_pkey PRIMARY KEY (b);
ALTER TABLE nk.pt_key ALTER CONSTRAINT pt_key_b_not_null NO INHERIT;
COMMENT ON CONSTRAINT pt_key_b_not_null ON nk.pt_key IS 'key';
`
	const foreign = `
CREATE EXTENSION postgres_fdw;
CREATE SERVER loopback FOREIGN DATA WRAPPER postgres_fdw OPTIONS (host 'localhost', dbname 'postgres');
CREATE TABLE nk.pt_sub PARTITION OF nk.pt FOR VALUES IN (2) PARTITION BY LIST (b);
CREATE FOREIGN TABLE nk.pt_remote PARTITION OF nk.pt_sub FOR VALUES IN (20) SERVER loopback OPTIONS (table_name 'x');
ALTER FOREIGN TABLE nk.pt_remote ADD CONSTRAINT pt_remote_b_own NOT NULL b;
COMMENT ON CONSTRAINT pt_a_not_null ON nk.pt_remote IS 'remote copy';
COMMENT ON CONSTRAINT pt_remote_b_own ON nk.pt_remote IS 'remote own';
CREATE FOREIGN TABLE nk.pt_direct PARTITION OF nk.pt FOR VALUES IN (3) SERVER loopback OPTIONS (table_name 'y');
COMMENT ON CONSTRAINT pt_a_not_null ON nk.pt_direct IS 'direct copy';
`
	for _, r := range []struct {
		name   string
		setup  string
		render renderer
		want   func(*metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata
	}{
		{"dump", key + foreign, dumpDefinition, func(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata { return m }},
		{"sdl", key, sdlDefinition, func(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
			m = proto.CloneOf(m)
			forEachPartitionNotNull(findTable(t, m, "nk", "pt").GetPartitions(), func(p *metadatapb.TablePartitionMetadata, nn *metadatapb.NotNullConstraintMetadata) {
				if p.GetName() == "pt_key" && nn.GetColumn() == "b" {
					nn.NoInherit = false
				}
			})
			return m
		}},
	} {
		t.Run(r.name, func(t *testing.T) {
			source, restored := restoreDefinition(t, testcontainer.PG18, "omni_partition_notnull_"+r.name, r.setup, r.render)
			if diff := restoreDiff(r.want(source), restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
			var held int
			forEachPartitionNotNull(findTable(t, source, "nk", "pt").GetPartitions(), func(p *metadatapb.TablePartitionMetadata, nn *metadatapb.NotNullConstraintMetadata) {
				if p.GetName() == "pt_key" && nn.GetColumn() == "b" && nn.GetNoInherit() && nn.GetComment() == "key" {
					held++
				}
			})
			if held != 1 {
				t.Errorf("the source records pt_key's NO INHERIT key constraint %d times, want 1", held)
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
CREATE TABLE nn.pt (a int NOT NULL, b int, c int, d int, e int) PARTITION BY LIST (a);
CREATE TABLE nn.pt1 PARTITION OF nn.pt (b CONSTRAINT pt1_b_own NOT NULL) FOR VALUES IN (1);
CREATE TABLE nn.pt2 PARTITION OF nn.pt FOR VALUES IN (2);
ALTER TABLE nn.pt ADD CONSTRAINT pt_d_nv NOT NULL d NOT VALID;
COMMENT ON CONSTRAINT a_nn ON nn.p IS 'a';
COMMENT ON CONSTRAINT pt_a_not_null ON nn.pt1 IS 'pt1 copy';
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
	notNullCommentChange = `
COMMENT ON CONSTRAINT a_nn ON nn.p IS 'a changed';
COMMENT ON CONSTRAINT a_nn ON nn.ch IS 'ch copy';
COMMENT ON CONSTRAINT f_nn ON nn.ch IS 'f';
COMMENT ON CONSTRAINT e_nn ON nn.p IS 'not valid';
COMMENT ON CONSTRAINT d_nn ON nn.t IS 'no inherit';
COMMENT ON CONSTRAINT pt_a_not_null ON nn.pt1 IS NULL;
COMMENT ON CONSTRAINT pt1_b_own ON nn.pt1 IS 'own';
COMMENT ON CONSTRAINT pt_d_nv ON nn.pt2 IS 'pt2 copy';
`
	notNullPartitionChange = `
ALTER TABLE nn.pt1 RENAME CONSTRAINT pt1_b_own TO pt1_b_renamed;
ALTER TABLE nn.pt2 ADD CONSTRAINT pt2_c_own NOT NULL c;
ALTER TABLE nn.pt2 ADD CONSTRAINT pt2_b_ni NOT NULL b NO INHERIT;
ALTER TABLE nn.pt2 ADD CONSTRAINT pt2_e_nv NOT NULL e NOT VALID;
COMMENT ON CONSTRAINT pt2_c_own ON nn.pt2 IS 'pt2 own';
`
	notNullPartitionValidateChange = `
ALTER TABLE nn.pt2 VALIDATE CONSTRAINT pt_d_nv;
`
	// notNullFirstSchema holds no comment on a NOT NULL constraint and no
	// partition holding one; notNullFirstChange adds the first of each.
	notNullFirstSchema = `
CREATE SCHEMA nn;
CREATE TABLE nn.t (c int NOT NULL);
CREATE TABLE nn.pt (a int, b int) PARTITION BY LIST (a);
CREATE TABLE nn.pt1 PARTITION OF nn.pt FOR VALUES IN (1);
`
	notNullFirstChange = `
ALTER TABLE nn.pt1 ADD CONSTRAINT pt1_b_own NOT NULL b;
COMMENT ON CONSTRAINT t_c_not_null ON nn.t IS 'first';
`
)

// TestSyncedNotNullConstraintsMigrate migrates on PostgreSQL 18 between
// schemas whose not-null constraints differ in name, NO INHERIT, validity and
// comment, a partition's among them, both ways, through the metadata
// migration and the synced SDL, as Bytebase
// asks pg/analysis's Engine for them with the server's version, and syncs the
// target again; a second migration finds nothing to do. A rename to or from
// a default name is the metadata migration's: the SDL writes no default
// name, and a NOT NULL that names none keeps the constraint's name. Names
// swapped within a table, and the copies its children inherit, go through a
// temporary name. A child taking its inherited constraint
// as its own goes forward only: no ALTER makes a table's own constraint one
// it only inherits, and a partition validating its copy of its parent's NOT
// VALID constraint goes forward only: no ALTER makes a copy NOT VALID again.
// The metadata migration writes no foreign table; the planner's oracle
// (pg/catalog TestMigrationPlannerMatchesPostgres) renames one. A source
// holding no NOT NULL constraint comment and no partition's NOT NULL
// constraint takes the first of each ("first"); a target that records none
// anywhere is taken as a client's that does not carry them, so only the SDL
// migration drops the last ones.
func TestSyncedNotNullConstraintsMigrate(t *testing.T) {
	ctx := context.Background()
	version := testcontainer.ServerVersion(t, testcontainer.PG18)
	for _, change := range []struct {
		name, change string
		kinds        []string
		forwardOnly  bool
		base         string
		reverseKinds []string
	}{
		{name: "change", change: notNullChange, kinds: []string{"metadata", "sdl"}},
		{name: "default", change: notNullDefaultNameChange, kinds: []string{"metadata"}},
		{name: "swap", change: notNullSwapChange, kinds: []string{"metadata", "sdl"}},
		{name: "local", change: notNullLocalChange, kinds: []string{"metadata", "sdl"}, forwardOnly: true},
		{name: "comment", change: notNullCommentChange, kinds: []string{"metadata", "sdl"}},
		{name: "partition", change: notNullPartitionChange, kinds: []string{"metadata", "sdl"}},
		{name: "partition_validate", change: notNullPartitionValidateChange, kinds: []string{"metadata", "sdl"}, forwardOnly: true},
		{name: "first", change: notNullFirstChange, kinds: []string{"metadata", "sdl"}, base: notNullFirstSchema, reverseKinds: []string{"sdl"}},
	} {
		base := notNullMigrationSchema
		if change.base != "" {
			base = change.base
		}
		for _, dir := range []struct{ name, from, to string }{
			{"forward", base, base + change.change},
			{"reverse", base + change.change, base},
		} {
			if change.forwardOnly && dir.name == "reverse" {
				continue
			}
			kinds := change.kinds
			if dir.name == "reverse" && change.reverseKinds != nil {
				kinds = change.reverseKinds
			}
			prefix := "omni_nn_" + change.name + "_" + dir.name
			target := syncSetup(t, testcontainer.PG18, prefix+"_target", dir.to)
			migrations := engineMigrations(ctx, target.meta, version)
			for _, kind := range kinds {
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
