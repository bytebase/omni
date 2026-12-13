package catalog

import (
	"strings"
	"testing"
)

// TestViewGroupByAllDeparse pins Redshift's GROUP BY ALL through the catalog:
// the clause carries no list of its own, and a stored view keeps it rather than
// deparsing as a query with no grouping at all.
func TestViewGroupByAllDeparse(t *testing.T) {
	c := setupPhase4(t)
	def := viewDef(t, c, "CREATE VIEW v_group_all AS SELECT name, sum(val) FROM t1 GROUP BY ALL")
	if !strings.Contains(def, "GROUP BY ALL") {
		t.Fatalf("view definition = %q, want GROUP BY ALL in it", def)
	}

	// ALL beside a list keeps both: the word and the grouping it modifies.
	quantified := viewDef(t, c, "CREATE VIEW v_group_all_list AS SELECT name, sum(val) FROM t1 GROUP BY ALL name")
	if !strings.Contains(quantified, "GROUP BY ALL name") {
		t.Fatalf("view definition = %q, want GROUP BY ALL name", quantified)
	}

	// A grouped query that names its columns still deparses with the list.
	plain := viewDef(t, c, "CREATE VIEW v_group_list AS SELECT name, sum(val) FROM t1 GROUP BY name")
	if !strings.Contains(plain, "GROUP BY name") || strings.Contains(plain, "ALL") {
		t.Fatalf("view definition = %q, want GROUP BY name", plain)
	}
}

// TestViewConnectByDeparse pins Redshift's START WITH / CONNECT BY through the
// catalog, PRIOR included: the conditions are analyzed, deparsed back in their
// place, and their columns count as the view's dependencies.
func TestViewConnectByDeparse(t *testing.T) {
	c := setupPhase4(t)
	def := viewDef(t, c, "CREATE VIEW v_hier AS SELECT id, name FROM t1 START WITH name IS NULL CONNECT BY PRIOR id = id")
	if !strings.Contains(def, "START WITH") {
		t.Fatalf("view definition = %q, want START WITH in it", def)
	}
	// The deparser parenthesizes the prefix operator, so the condition reads
	// (PRIOR id) = id: the word and its operand are what matter.
	if !strings.Contains(def, "CONNECT BY") || !strings.Contains(def, "PRIOR id") {
		t.Fatalf("view definition = %q, want CONNECT BY PRIOR id in it", def)
	}

	// A CONNECT BY with no START WITH deparses with the one clause it has.
	only := viewDef(t, c, "CREATE VIEW v_hier_connect AS SELECT id FROM t1 CONNECT BY id > 0")
	if strings.Contains(only, "START WITH") || !strings.Contains(only, "CONNECT BY") || !strings.Contains(only, "id > 0") {
		t.Fatalf("view definition = %q, want CONNECT BY alone", only)
	}
}

// TestViewGroupByAllGroupingSets pins ALL beside grouping sets: the catalog
// records the sets, and the word that modified them has to come back too.
func TestViewGroupByAllGroupingSets(t *testing.T) {
	c := setupPhase4(t)
	def := viewDef(t, c, "CREATE VIEW v_group_sets AS SELECT name, sum(val) FROM t1 GROUP BY ALL ROLLUP(name)")
	if !strings.Contains(def, "GROUP BY ALL ROLLUP(name)") {
		t.Fatalf("view definition = %q, want GROUP BY ALL ROLLUP(name)", def)
	}
}

// TestViewDependenciesFromHierarchicalConditions pins the dependency a column
// carries when it appears only in START WITH or CONNECT BY: dropping it then
// reaches the view that reads it, as a column the SELECT list names would.
func TestViewDependenciesFromHierarchicalConditions(t *testing.T) {
	c := New()
	for _, stmt := range parseStmts(t, `CREATE TABLE t (id int, parent_id int);`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	for _, stmt := range parseStmts(t, `CREATE VIEW v_hier_dep AS SELECT id FROM t CONNECT BY PRIOR id = parent_id;`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}

	rel := c.GetRelation("", "t")
	if rel == nil {
		t.Fatal("table t is missing")
	}
	parentID := -1
	for i, col := range rel.Columns {
		if col.Name == "parent_id" {
			parentID = i
		}
	}
	if parentID < 0 {
		t.Fatal("column parent_id is missing")
	}
	// The dependency is the column's, not just the table's: dropping parent_id
	// reaches the view.
	if deps := c.relationDependents(rel.OID, int16(parentID+1)); len(deps) == 0 {
		t.Fatalf("view v_hier_dep is no dependent of t.parent_id, though CONNECT BY reads it")
	}
	if deps := c.relationDependents(rel.OID, 1); len(deps) == 0 {
		t.Fatalf("view v_hier_dep is no dependent of t.id, which CONNECT BY and the SELECT list read")
	}
}

// TestViewLevelPseudocolumn pins LEVEL, Redshift's integer pseudocolumn of a
// hierarchical query: a view may name it, its conditions included, and the
// stored definition keeps the word.
func TestViewLevelPseudocolumn(t *testing.T) {
	c := New()
	for _, stmt := range parseStmts(t, `CREATE TABLE t (id int, parent_id int);`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	for _, stmt := range parseStmts(t, `CREATE VIEW v_level AS SELECT id, level FROM t WHERE level < 4 START WITH parent_id IS NULL CONNECT BY PRIOR id = parent_id;`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}

	rel := c.GetRelation("", "v_level")
	if rel == nil {
		t.Fatal("view v_level is missing")
	}
	if len(rel.Columns) != 2 || rel.Columns[1].Name != "level" {
		t.Fatalf("columns = %#v, want id and level", rel.Columns)
	}
	def, err := c.GetViewDefinition("", "v_level")
	if err != nil {
		t.Fatalf("GetViewDefinition: %v", err)
	}
	if !strings.Contains(def, "LEVEL") {
		t.Fatalf("view definition = %q, want LEVEL in it", def)
	}
}

// TestViewQuotedLevelColumn pins LEVEL to the unquoted pseudocolumn: a quoted
// "LEVEL" is the column of that spelling.
func TestViewQuotedLevelColumn(t *testing.T) {
	c := New()
	for _, stmt := range parseStmts(t, `CREATE TABLE t (id int, parent_id int, "LEVEL" int);`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	for _, stmt := range parseStmts(t, `CREATE VIEW v_quoted_level AS SELECT "LEVEL" FROM t CONNECT BY PRIOR id = parent_id;`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}
	def, err := c.GetViewDefinition("", "v_quoted_level")
	if err != nil {
		t.Fatalf("GetViewDefinition: %v", err)
	}
	if !strings.Contains(def, `"LEVEL"`) {
		t.Fatalf("view definition = %q, want the quoted column", def)
	}
}

// TestFunctionDepsReachHierarchicalSubqueries pins a SQL function's dependency
// on a table its hierarchical condition reads through a wrapped subquery.
func TestFunctionDepsReachHierarchicalSubqueries(t *testing.T) {
	c := New()
	for _, stmt := range parseStmts(t, `CREATE TABLE t (id int);
CREATE FUNCTION f() RETURNS int AS $$ SELECT 1 FROM t CONNECT BY id > 0 AND EXISTS (SELECT 1 FROM sensitive) $$ LANGUAGE sql;`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("create function: %v", err)
		}
	}
	tbl := c.GetRelation("", "t")
	if tbl == nil {
		t.Fatal("table t is missing")
	}
	deps := c.findNormalDependents('r', tbl.OID)
	if len(deps) == 0 {
		t.Fatal("the function is no dependent of t")
	}
}

// TestViewQuotedLowercaseLevelColumn pins a quoted "level" column: the
// pseudocolumn is what an unresolved LEVEL becomes, so a table column of that
// name is read as the column.
func TestViewQuotedLowercaseLevelColumn(t *testing.T) {
	c := New()
	for _, stmt := range parseStmts(t, `CREATE TABLE t (id int, parent_id int, "level" int);`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	for _, stmt := range parseStmts(t, `CREATE VIEW v_lower_level AS SELECT "level" FROM t CONNECT BY PRIOR id = parent_id;`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}
	def, err := c.GetViewDefinition("", "v_lower_level")
	if err != nil {
		t.Fatalf("GetViewDefinition: %v", err)
	}
	// The column deparses as its own name; the pseudocolumn would be LEVEL.
	if strings.Contains(def, "LEVEL") {
		t.Fatalf("view definition = %q, want the column, not the pseudocolumn", def)
	}
}

// TestViewQuotedLevelWithoutAColumn pins a quoted "level" naming no column: it
// is a delimited identifier, so the analyzer refuses it rather than reading it
// as the hierarchy's pseudocolumn.
func TestViewQuotedLevelWithoutAColumn(t *testing.T) {
	c := New()
	for _, stmt := range parseStmts(t, `CREATE TABLE t (id int);`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	for _, stmt := range parseStmts(t, `CREATE VIEW v_bad_level AS SELECT "level" FROM t CONNECT BY id > 0;`) {
		if err := c.ProcessUtility(stmt); err == nil {
			t.Fatal(`SELECT "level" with no such column parsed, want an undefined-column error`)
		}
	}
	// The unquoted word is the pseudocolumn.
	for _, stmt := range parseStmts(t, `CREATE VIEW v_level_ok AS SELECT level FROM t CONNECT BY id > 0;`) {
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("create view: %v", err)
		}
	}
}
