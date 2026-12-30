package catalog

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest/cputime"
	"github.com/bytebase/omni/metadata"
)

// constraintNamesFound fails for a constraint that a lookup of its name in its
// schema does not find.
func constraintNamesFound(t *testing.T, c *Catalog) {
	t.Helper()
	for _, con := range c.constraints {
		ns := con.Namespace
		if ns == 0 {
			ns = c.relationByOID[con.RelOID].Schema.OID
		}
		if !c.constraintNameInNamespace(ns, con.Name) {
			t.Errorf("constraint %q of schema %d is not found", con.Name, ns)
		}
	}
}

func TestConstraintNameInNamespaceFollowsEveryChange(t *testing.T) {
	c := New()
	execStatements(t, c, `CREATE SCHEMA other;
		CREATE TABLE t (id int, a int NOT NULL, CONSTRAINT t_pk PRIMARY KEY (id), CONSTRAINT positive CHECK (a > 0));
		CREATE TABLE child (z int) INHERITS (t);
		CREATE UNIQUE INDEX t_a ON t (a)`)
	for _, tc := range []struct {
		sql        string
		wantErr    bool
		held, free []string
		schema     string
	}{
		{sql: "SELECT 1", held: []string{"t_pk", "positive", "t_a_not_null"}, free: []string{"t_a", "nosuch"}},
		{sql: "ALTER TABLE t RENAME CONSTRAINT positive TO above", held: []string{"above"}, free: []string{"positive"}},
		{sql: "ALTER TABLE t RENAME CONSTRAINT t_a_not_null TO a_set", held: []string{"a_set"}, free: []string{"t_a_not_null"}},
		{sql: "ALTER INDEX t_pk RENAME TO t_key", held: []string{"t_key"}, free: []string{"t_pk"}},
		{sql: "ALTER TABLE t ADD CONSTRAINT a_once UNIQUE USING INDEX t_a", held: []string{"a_once"}},
		// A rename back, and the name given to another constraint.
		{sql: "ALTER TABLE t RENAME CONSTRAINT a_once TO positive", held: []string{"positive"}, free: []string{"a_once"}},
		{sql: "ALTER TABLE t RENAME CONSTRAINT positive TO a_once", held: []string{"a_once"}, free: []string{"positive"}},
		// A failed command takes back the constraints of the ones before it.
		{sql: "ALTER TABLE t ADD CONSTRAINT late CHECK (a < 9), DROP CONSTRAINT above, ADD COLUMN a int", wantErr: true, held: []string{"above", "a_once", "a_set", "t_key"}, free: []string{"late"}},
		{sql: "ALTER TABLE t DROP CONSTRAINT above", held: []string{"a_once"}, free: []string{"above"}},
		{sql: "ALTER TABLE t SET SCHEMA other", held: []string{"a_once", "t_key"}, schema: "other"},
		// The child stays, with the constraint it inherits.
		{sql: "SELECT 1", held: []string{"a_set"}, free: []string{"a_once", "t_key"}},
		{sql: "DROP TABLE other.t CASCADE", free: []string{"a_once", "t_key", "a_set"}, schema: "other"},
	} {
		results, err := c.Exec(tc.sql, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := results[0].Error; (got != nil) != tc.wantErr {
			t.Fatalf("%s: error %v, want one: %v", tc.sql, got, tc.wantErr)
		}
		schema := "public"
		if tc.schema != "" {
			schema = tc.schema
		}
		ns := c.schemaByName[schema].OID
		for _, name := range tc.held {
			if !c.constraintNameInNamespace(ns, name) {
				t.Errorf("after %s: %s does not hold constraint %q", tc.sql, schema, name)
			}
		}
		for _, name := range tc.free {
			if c.constraintNameInNamespace(ns, name) {
				t.Errorf("after %s: %s holds constraint %q", tc.sql, schema, name)
			}
		}
		constraintNamesFound(t, c)
	}
}

// TestConstraintNamesOfAClone changes a clone and its original each on its own.
func TestConstraintNamesOfAClone(t *testing.T) {
	c := New()
	execStatements(t, c, "CREATE TABLE t (a int, CONSTRAINT zero CHECK (a > 0), CONSTRAINT one CHECK (a > 1))")
	clone := c.Clone()
	execStatements(t, clone, "ALTER TABLE t RENAME CONSTRAINT one TO two")
	execStatements(t, c, "ALTER TABLE t ADD CONSTRAINT three CHECK (a > 3)")
	for name, want := range map[string][2]bool{"zero": {true, true}, "one": {true, false}, "two": {false, true}, "three": {true, false}} {
		if got := [2]bool{c.constraintNameInNamespace(c.schemaByName["public"].OID, name), clone.constraintNameInNamespace(clone.schemaByName["public"].OID, name)}; got != want {
			t.Errorf("%s is held by the original and the clone: %v, want %v", name, got, want)
		}
	}
	constraintNamesFound(t, c)
	constraintNamesFound(t, clone)
}

// TestLoadedConstraintNamesAreFound loads names the sync read, for a table and
// for a partition, and names it did not, which the catalog guesses and gives up
// to a statement that uses them.
func TestLoadedConstraintNamesAreFound(t *testing.T) {
	c := New()
	key := func(name string) []*metadata.IndexMetadata {
		return []*metadata.IndexMetadata{{Name: name, Expressions: []string{"k"}, Type: "btree", Unique: true, Primary: true, IsConstraint: true}}
	}
	_, err := c.LoadMetadata(t.Context(), &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: []*metadata.TableMetadata{
		{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer", NotNullConstraintName: "id_set"}, {Name: "x", Type: "integer"}}},
		{Name: "b", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer"}, {Name: "y", Type: "integer"}}},
		{
			Name: "p", Columns: []*metadata.ColumnMetadata{{Name: "k", Type: "integer"}, {Name: "v", Type: "integer", Nullable: true}}, Indexes: key("p_key"),
			Partitions: []*metadata.TablePartitionMetadata{{
				Name: "p1", Type: metadata.TablePartitionMetadata_LIST, Expression: "LIST (k)", Value: "FOR VALUES IN (1)", Indexes: key("p1_key"),
				NotNullConstraints: []*metadata.NotNullConstraintMetadata{{Column: "k", Name: "k_set"}, {Column: "v", Name: "v_set"}},
			}},
		},
	}}}}, LoadMetadataOptions{Full: true})
	if err != nil {
		t.Fatal(err)
	}
	constraintNamesFound(t, c)
	execStatements(t, c, "ALTER TABLE a ADD CONSTRAINT x_set NOT NULL x; ALTER TABLE b ADD CONSTRAINT b_y_not_null CHECK (y > 0)")
	constraintNamesFound(t, c)
	ns := c.schemaByName["public"].OID
	for name, want := range map[string]bool{
		"id_set": true, "a_id_not_null": false, "b_id_not_null": true, "p_key": true, "p1_key": true, "k_set": true, "v_set": true,
		"x_set": true, "a_x_not_null": false, "b_y_not_null": true, "b_y_not_null1": true,
	} {
		if got := c.constraintNameInNamespace(ns, name); got != want {
			t.Errorf("%s is held: %v, want %v", name, got, want)
		}
	}
}

// TestLoadOfNotNullColumnsStaysLinear loads 20,000 NOT NULL columns, each with
// a constraint whose name is chosen free in the schema. It took 22 seconds
// while each choice read every constraint.
func TestLoadOfNotNullColumnsStaysLinear(t *testing.T) {
	var columns []*metadata.ColumnMetadata
	for i := range 20 {
		columns = append(columns, &metadata.ColumnMetadata{Name: fmt.Sprintf("c%d", i), Type: "integer"})
	}
	var tables []*metadata.TableMetadata
	for i := range 1000 {
		tables = append(tables, &metadata.TableMetadata{Name: fmt.Sprintf("t%d", i), Columns: columns})
	}
	database := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: tables}}}
	cputime.Within(t, 5*time.Second, "loading 20,000 NOT NULL columns", func() {
		if _, err := New().LoadMetadata(context.Background(), database, LoadMetadataOptions{}); err != nil {
			t.Error(err)
		}
	})
}
