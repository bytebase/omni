package catalog

import "testing"

// Section 1.3: Column + FK Interactions (multi-command ALTER TABLE)

// Scenario 3: DROP FOREIGN KEY fk, DROP COLUMN parent_id
func TestMultiAlterForeignKeys_DropFKThenDropColumn(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE parent (id INT NOT NULL, PRIMARY KEY (id))")
	wtExec(t, c, "CREATE TABLE child (id INT NOT NULL, parent_id INT, CONSTRAINT fk FOREIGN KEY (parent_id) REFERENCES parent(id))")

	mustExec(t, c, "ALTER TABLE child DROP FOREIGN KEY fk, DROP COLUMN parent_id")

	tbl := c.GetDatabase("testdb").GetTable("child")
	if tbl == nil {
		t.Fatal("table child not found")
	}

	// Verify FK constraint is gone.
	for _, con := range tbl.Constraints {
		if con.Type == ConForeignKey {
			t.Errorf("FK constraint should have been dropped, found: %s", con.Name)
		}
	}

	// Verify column is gone.
	if tbl.GetColumn("parent_id") != nil {
		t.Error("column parent_id should have been dropped")
	}

	// Verify no index was left behind.
	if len(tbl.Indexes) != 0 {
		t.Errorf("table child declares no index and has %v", indexNames(tbl))
	}
}

// Scenario 4: DROP FOREIGN KEY fk, DROP INDEX fk. There is no index fk to drop: OceanBase
// makes none for the foreign key and answers 1091 (measured on 4.3.5.6), and the table
// keeps its foreign key.
func TestMultiAlterForeignKeys_DropFKThenDropIndexNeverMade(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE parent (id INT NOT NULL, PRIMARY KEY (id))")
	wtExec(t, c, "CREATE TABLE child (id INT NOT NULL, parent_id INT, CONSTRAINT fk FOREIGN KEY (parent_id) REFERENCES parent(id))")

	assertError(t, execError(t, c, "ALTER TABLE child DROP FOREIGN KEY fk, DROP INDEX fk"), 1091)

	tbl := c.GetDatabase("testdb").GetTable("child")
	if tbl == nil {
		t.Fatal("table child not found")
	}
	kept := false
	for _, con := range tbl.Constraints {
		kept = kept || con.Type == ConForeignKey && con.Name == "fk"
	}
	if !kept {
		t.Error("the refused statement dropped the foreign key")
	}
	if tbl.GetColumn("parent_id") == nil {
		t.Error("column parent_id should still exist")
	}
}

// indexNames returns a list of index names for debugging.
func indexNames(tbl *Table) []string {
	names := make([]string, len(tbl.Indexes))
	for i, idx := range tbl.Indexes {
		names[i] = idx.Name
	}
	return names
}
