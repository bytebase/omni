package catalog

import (
	"maps"
	"testing"
)

func TestRenameTable(t *testing.T) {
	c := New()
	c.Exec("CREATE DATABASE test", nil)
	c.SetCurrentDatabase("test")
	c.Exec("CREATE TABLE t1 (id INT)", nil)
	_, err := c.Exec("RENAME TABLE t1 TO t2", nil)
	if err != nil {
		t.Fatal(err)
	}
	db := c.GetDatabase("test")
	if db.GetTable("t1") != nil {
		t.Fatal("old table should not exist")
	}
	if db.GetTable("t2") == nil {
		t.Fatal("new table should exist")
	}
}

func TestRenameTableCrossDatabase(t *testing.T) {
	c := New()
	c.Exec("CREATE DATABASE db1", nil)
	c.Exec("CREATE DATABASE db2", nil)
	c.SetCurrentDatabase("db1")
	c.Exec("CREATE TABLE t1 (id INT)", nil)
	_, err := c.Exec("RENAME TABLE db1.t1 TO db2.t2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.GetDatabase("db1").GetTable("t1") != nil {
		t.Fatal("old table should not exist in db1")
	}
	if c.GetDatabase("db2").GetTable("t2") == nil {
		t.Fatal("new table should exist in db2")
	}
}

func TestAlterTableRenameTableCrossDatabase(t *testing.T) {
	c := New()
	c.Exec("CREATE DATABASE db1", nil)
	c.Exec("CREATE DATABASE db2", nil)
	c.SetCurrentDatabase("db1")
	c.Exec("CREATE TABLE t1 (id INT)", nil)
	_, err := c.Exec("ALTER TABLE db1.t1 RENAME TO db2.t2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.GetDatabase("db1").GetTable("t1") != nil {
		t.Fatal("old table should not exist in db1")
	}
	if c.GetDatabase("db2").GetTable("t2") == nil {
		t.Fatal("new table should exist in db2")
	}
}

func TestAlterTableRenameTableUnknownTargetDatabase(t *testing.T) {
	c := New()
	c.Exec("CREATE DATABASE db1", nil)
	c.SetCurrentDatabase("db1")
	c.Exec("CREATE TABLE t1 (id INT)", nil)
	results, err := c.Exec("ALTER TABLE db1.t1 RENAME TO missing.t2", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrUnknownDatabase)
}

func TestAlterTableRenameTableDuplicateTarget(t *testing.T) {
	c := New()
	c.Exec("CREATE DATABASE db1", nil)
	c.Exec("CREATE DATABASE db2", nil)
	c.SetCurrentDatabase("db1")
	c.Exec("CREATE TABLE t1 (id INT)", nil)
	c.SetCurrentDatabase("db2")
	c.Exec("CREATE TABLE t2 (id INT)", nil)
	results, err := c.Exec("ALTER TABLE db1.t1 RENAME TO db2.t2", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrDupTable)
}

func TestRenameTableNotFound(t *testing.T) {
	c := New()
	c.Exec("CREATE DATABASE test", nil)
	c.SetCurrentDatabase("test")
	results, _ := c.Exec("RENAME TABLE noexist TO t2", &ExecOptions{ContinueOnError: true})
	if results[0].Error == nil {
		t.Fatal("expected error for missing table")
	}
}

// TestRenameTableMovesTriggers pins what mysql:8.0.46 does to a table's
// triggers when RENAME TABLE or ALTER TABLE RENAME renames it
// (EVENT_OBJECT_TABLE, ACTION_ORDER and SHOW CREATE TRIGGER, read on
// 2026-12-25): they follow the table, through a swap and a case change, keep
// their order, and stay on it when the statement fails; a table with a
// trigger cannot move to another database (1435), which ALTER TABLE answers
// for its last RENAME before a table of the new name (1050) and RENAME TABLE
// after it, and a RENAME TABLE refused there leaves every pair it names as it
// was.
func TestRenameTableMovesTriggers(t *testing.T) {
	c := New()
	run := func(sql string) error {
		t.Helper()
		results, err := c.Exec(sql, nil)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return results[0].Error
	}
	triggers := func() map[string]string {
		got := map[string]string{}
		for _, tr := range c.GetDatabase("rel").Triggers {
			got[tr.Name] = tr.Table
		}
		return got
	}
	for _, sql := range []string{
		"CREATE DATABASE rel",
		"CREATE DATABASE other",
		"USE rel",
		"CREATE TABLE t (a INT, b INT)",
		"CREATE TRIGGER trg BEFORE INSERT ON t FOR EACH ROW SET NEW.b = NEW.b + 1",
		"CREATE TRIGGER trg_b BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1",
		"CREATE TABLE u (a INT)",
		"CREATE TRIGGER trg2 AFTER INSERT ON u FOR EACH ROW SET @x = 1",
		"RENAME TABLE t TO t2",
	} {
		if err := run(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	if got, want := triggers(), map[string]string{"trg": "t2", "trg_b": "t2", "trg2": "u"}; !maps.Equal(got, want) {
		t.Fatalf("after RENAME TABLE: triggers on %v, want %v", got, want)
	}
	if got, want := c.ShowCreateTrigger("rel", "trg"), "CREATE DEFINER=`root`@`%` TRIGGER `trg` BEFORE INSERT ON `t2` FOR EACH ROW SET NEW.b = NEW.b + 1"; got != want {
		t.Fatalf("SHOW CREATE TRIGGER:\n got %s\nwant %s", got, want)
	}
	for _, sql := range []string{
		"ALTER TABLE t2 RENAME TO t3",
		"RENAME TABLE t3 TO tmp, u TO t3, tmp TO u",
	} {
		if err := run(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	if got, want := triggers(), map[string]string{"trg": "u", "trg_b": "u", "trg2": "t3"}; !maps.Equal(got, want) {
		t.Fatalf("after the swap: triggers on %v, want %v", got, want)
	}
	db := c.GetDatabase("rel")
	if a, b := db.Triggers["trg"].ActionOrder, db.Triggers["trg_b"].ActionOrder; a != 1 || b != 2 {
		t.Fatalf("ACTION_ORDER trg %d, trg_b %d, want 1 and 2", a, b)
	}

	for _, tc := range []struct {
		sql  string
		code int
	}{
		{"RENAME TABLE u TO other.u", ErrTriggerInWrongSchema},
		{"ALTER TABLE u RENAME TO other.u", ErrTriggerInWrongSchema},
		{"CREATE TABLE other.x (a INT)", 0},
		{"RENAME TABLE u TO other.x", ErrDupTable},
		{"ALTER TABLE u RENAME TO other.x", ErrTriggerInWrongSchema},
		{"CREATE TABLE rel.nt (a INT)", 0},
		{"RENAME TABLE nt TO other.nt", 0},
		{"RENAME TABLE u TO u9, other.nt TO rel.nt2, t3 TO other.t3", ErrTriggerInWrongSchema},
		{"ALTER TABLE u RENAME TO u8, ADD COLUMN a INT", ErrDupColumn},
	} {
		err := run(tc.sql)
		if tc.code == 0 {
			if err != nil {
				t.Fatalf("%s: %v", tc.sql, err)
			}
			continue
		}
		assertError(t, err, tc.code)
	}
	if db.GetTable("u") == nil || db.GetTable("t3") == nil || c.GetDatabase("other").GetTable("nt") == nil {
		t.Fatal("a refused rename moved a table")
	}
	if got, want := triggers(), map[string]string{"trg": "u", "trg_b": "u", "trg2": "t3"}; !maps.Equal(got, want) {
		t.Fatalf("after the refused renames: triggers on %v, want %v", got, want)
	}

	// ALTER TABLE carries out its last RENAME alone, and judges 1435 by it.
	if err := run("ALTER TABLE rel.u RENAME TO other.tmp, RENAME TO rel.u2"); err != nil {
		t.Fatal(err)
	}
	assertError(t, run("ALTER TABLE rel.u2 RENAME TO rel.w, RENAME TO other.w"), ErrTriggerInWrongSchema)
	if err := run("ALTER TABLE rel.u2 RENAME TO rel.u"); err != nil {
		t.Fatal(err)
	}
	if got, want := triggers(), map[string]string{"trg": "u", "trg_b": "u", "trg2": "t3"}; !maps.Equal(got, want) {
		t.Fatalf("after the RENAME lists: triggers on %v, want %v", got, want)
	}

	if err := run("ALTER TABLE u RENAME TO U"); err != nil {
		t.Fatal(err)
	}
	if got, want := triggers(), map[string]string{"trg": "U", "trg_b": "U", "trg2": "t3"}; !maps.Equal(got, want) {
		t.Fatalf("after the case change: triggers on %v, want %v", got, want)
	}
}
