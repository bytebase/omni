package completion

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/catalog"
	"github.com/bytebase/omni/pg/parser"
)

func TestCompleteCandidateTypes(t *testing.T) {
	// Verify all candidate types are distinct.
	types := []analysis.CandidateType{
		analysis.CandidateKeyword, analysis.CandidateSchema, analysis.CandidateTable, analysis.CandidateView,
		analysis.CandidateMaterializedView, analysis.CandidateColumn, analysis.CandidateFunction,
		analysis.CandidateSequence, analysis.CandidateIndex, analysis.CandidateType_, analysis.CandidateTrigger,
		analysis.CandidatePolicy, analysis.CandidateExtension,
	}
	seen := make(map[analysis.CandidateType]bool)
	for _, ct := range types {
		if seen[ct] {
			t.Errorf("duplicate CandidateType value: %d", ct)
		}
		seen[ct] = true
	}
	if len(seen) != 13 {
		t.Errorf("expected 13 distinct types, got %d", len(seen))
	}
}

func TestCompleteEmpty(t *testing.T) {
	// Complete with empty input and no catalog should not panic.
	result := Complete("", 0, nil)
	// Result may be nil or empty for now; just verify no panic.
	_ = result
}

func TestCompleteTableFromCatalog(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE users (id int, name text);", nil)

	candidates := Complete("SELECT * FROM ", 14, cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateTable && c.Text == "users" {
			found = true
		}
	}
	if !found {
		t.Error("expected 'users' table candidate")
	}
}

func TestCompleteKeywords(t *testing.T) {
	candidates := Complete("", 0, nil)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateKeyword && c.Text == "SELECT" {
			found = true
		}
	}
	if !found {
		t.Error("expected SELECT keyword candidate")
	}
}

func TestCompletePrefixFilter(t *testing.T) {
	candidates := Complete("SEL", 3, nil)
	for _, c := range candidates {
		if c.Type == analysis.CandidateKeyword && c.Text == "INSERT" {
			t.Error("INSERT should be filtered out by prefix 'SEL'")
		}
	}
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateKeyword && c.Text == "SELECT" {
			found = true
		}
	}
	if !found {
		t.Error("expected SELECT to match prefix 'SEL'")
	}
}

func TestCompleteCTE(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE users (id int, name text);", nil)

	sql := "WITH active AS (SELECT * FROM users) SELECT * FROM "
	offset := len(sql)
	candidates := Complete(sql, offset, cat)

	// Should include CTE name "active" as a table ref
	found := false
	for _, c := range candidates {
		if c.Text == "active" {
			found = true
		}
	}
	if !found {
		t.Error("expected CTE 'active' in table candidates")
	}
}

func TestTrickyCompletePartialSQL(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE orders (id int, amount numeric);", nil)

	// "SELECT * FROM " — ends abruptly, standard may or may not work
	// but tricky should handle it
	candidates := Complete("SELECT * FROM ", 14, cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateTable && c.Text == "orders" {
			found = true
		}
	}
	if !found {
		t.Error("expected 'orders' table in tricky completion")
	}
}

// ---------------------------------------------------------------------------
// Batch 1: Parenthesized column-list completion
// ---------------------------------------------------------------------------

func TestCompleteJoinUsing(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE t1 (id int, name text); CREATE TABLE t2 (id int, age int);", nil)

	sql := "SELECT * FROM t1 JOIN t2 USING ("
	candidates := Complete(sql, len(sql), cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateColumn {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected column candidates inside JOIN USING ()")
	}
}

func TestCollectJoinUsingEmitsColumnref(t *testing.T) {
	sql := "SELECT * FROM t1 JOIN t2 USING ("
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule inside JOIN USING ()")
	}
}

func TestCollectForeignKeyColumnList(t *testing.T) {
	sql := "CREATE TABLE t (a int, FOREIGN KEY ("
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule inside FOREIGN KEY ()")
	}
}

func TestCollectUniqueColumnList(t *testing.T) {
	sql := "CREATE TABLE t (a int, UNIQUE ("
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule inside UNIQUE ()")
	}
}

func TestCollectPrimaryKeyColumnList(t *testing.T) {
	sql := "CREATE TABLE t (a int, PRIMARY KEY ("
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule inside PRIMARY KEY ()")
	}
}

func TestCollectReferencesColumnList(t *testing.T) {
	// Column-level constraint: col REFERENCES other_table (
	sql := "CREATE TABLE t (a int REFERENCES other ("
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule inside REFERENCES table ()")
	}
}

func TestCollectReferencesInTableConstraint(t *testing.T) {
	// Table-level constraint: FOREIGN KEY (a) REFERENCES other (
	sql := "CREATE TABLE t (a int, FOREIGN KEY (a) REFERENCES other ("
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule inside table constraint REFERENCES ()")
	}
}

func TestCollectCreateIndexColumnList(t *testing.T) {
	sql := "CREATE INDEX idx ON t ("
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule inside CREATE INDEX ()")
	}
}

func TestCompleteCreateIndexColumn(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE orders (id int, amount numeric);", nil)

	sql := "CREATE INDEX idx ON orders ("
	candidates := Complete(sql, len(sql), cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateColumn {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected column candidates inside CREATE INDEX ()")
	}
}

// ---------------------------------------------------------------------------
// Batch 2: DDL/Utility statement completion
// ---------------------------------------------------------------------------

func TestCollectAlterTableRename(t *testing.T) {
	// After RENAME, should suggest COLUMN, CONSTRAINT, TO, and columnref
	sql := "ALTER TABLE t RENAME "
	cs := parser.Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("expected non-nil candidate set")
	}
	if !cs.HasRule("columnref") {
		t.Error("expected columnref rule after ALTER TABLE RENAME")
	}
	if !cs.HasToken(parser.COLUMN) {
		t.Error("expected COLUMN token after ALTER TABLE RENAME")
	}
	if !cs.HasToken(parser.TO) {
		t.Error("expected TO token after ALTER TABLE RENAME")
	}
	if !cs.HasToken(parser.CONSTRAINT) {
		t.Error("expected CONSTRAINT token after ALTER TABLE RENAME")
	}
}

func TestCollectAlterTableRenameColumn(t *testing.T) {
	// After RENAME COLUMN, should suggest columnref
	sql := "ALTER TABLE t RENAME COLUMN "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule after ALTER TABLE RENAME COLUMN")
	}
}

func TestCompleteAlterTableRenameColumn(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE users (id int, name text);", nil)

	sql := "ALTER TABLE users RENAME COLUMN "
	candidates := Complete(sql, len(sql), cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateColumn {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected column candidates after ALTER TABLE RENAME COLUMN")
	}
}

func TestCollectCommentOnColumn(t *testing.T) {
	// After COMMENT ON COLUMN, should suggest columnref/qualified_name
	sql := "COMMENT ON COLUMN "
	cs := parser.Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("expected non-nil candidate set")
	}
	if !cs.HasRule("columnref") && !cs.HasRule("qualified_name") {
		t.Error("expected columnref or qualified_name rule after COMMENT ON COLUMN")
	}
}

func TestCollectCommentOn(t *testing.T) {
	// After COMMENT ON, should suggest object type keywords
	sql := "COMMENT ON "
	cs := parser.Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("expected non-nil candidate set")
	}
	if !cs.HasToken(parser.COLUMN) {
		t.Error("expected COLUMN token after COMMENT ON")
	}
	if !cs.HasToken(parser.TABLE) {
		t.Error("expected TABLE token after COMMENT ON")
	}
}

func TestCompleteCommentOnColumn(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE users (id int, name text);", nil)

	sql := "COMMENT ON COLUMN users."
	candidates := Complete(sql, len(sql), cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateColumn {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected column candidates after COMMENT ON COLUMN users.")
	}
}

func TestCollectGrantInSchema(t *testing.T) {
	// After GRANT ALL TABLES IN SCHEMA, should suggest schema name
	sql := "GRANT SELECT ON ALL TABLES IN SCHEMA "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("qualified_name") {
		t.Error("expected qualified_name rule after GRANT ... IN SCHEMA")
	}
}

// ---------------------------------------------------------------------------
// Batch 3: Parenthesized subquery completion
// ---------------------------------------------------------------------------

func TestCollectParenthesizedSubquery(t *testing.T) {
	sql := "SELECT * FROM ("
	cs := parser.Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("expected non-nil candidate set")
	}
	if !cs.HasToken(parser.SELECT) {
		t.Error("expected SELECT token inside parenthesized subquery")
	}
}

func TestCompleteParenthesizedSubquery(t *testing.T) {
	candidates := Complete("SELECT * FROM (", 15, nil)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateKeyword && c.Text == "SELECT" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected SELECT keyword inside parenthesized subquery")
	}
}

// ---------------------------------------------------------------------------
// Batch 4: Bytebase-reported remaining issues + systematic audit fixes
// ---------------------------------------------------------------------------

func TestCollectDropColumn(t *testing.T) {
	sql := "ALTER TABLE t1 DROP COLUMN "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule after ALTER TABLE DROP COLUMN")
	}
}

func TestCompleteDropColumn(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE t1 (c1 int, c2 text);", nil)

	sql := "ALTER TABLE t1 DROP COLUMN "
	candidates := Complete(sql, len(sql), cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateColumn {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected column candidates after ALTER TABLE DROP COLUMN")
	}
}

func TestCollectAlterColumn(t *testing.T) {
	sql := "ALTER TABLE t1 ALTER COLUMN "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule after ALTER TABLE ALTER COLUMN")
	}
}

func TestCompleteAlterColumn(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE t1 (c1 int, c2 text);", nil)

	sql := "ALTER TABLE t1 ALTER COLUMN "
	candidates := Complete(sql, len(sql), cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateColumn {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected column candidates after ALTER TABLE ALTER COLUMN")
	}
}

func TestCollectParenthesizedUnion(t *testing.T) {
	sql := "(SELECT c1 FROM t1) UNION (SELECT  FROM t2)"
	cs := parser.Collect(sql, 34) // cursor after "(SELECT "
	if cs == nil || !cs.HasRule("columnref") {
		t.Error("expected columnref rule in parenthesized UNION branch")
	}
}

func TestCompleteParenthesizedUnion(t *testing.T) {
	cat := catalog.New()
	cat.Exec("CREATE TABLE t1 (c1 int); CREATE TABLE t2 (c1 int, c2 int);", nil)

	sql := "(SELECT c1 FROM t1) UNION (SELECT  FROM t2)"
	candidates := Complete(sql, 34, cat)
	found := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateColumn {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected column candidates in parenthesized UNION branch")
	}
}

func TestCollectDropConstraint(t *testing.T) {
	sql := "ALTER TABLE t1 DROP CONSTRAINT "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("qualified_name") {
		t.Error("expected qualified_name rule after ALTER TABLE DROP CONSTRAINT")
	}
}

func TestCollectRenameConstraint(t *testing.T) {
	sql := "ALTER TABLE t1 RENAME CONSTRAINT "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("qualified_name") {
		t.Error("expected qualified_name rule after ALTER TABLE RENAME CONSTRAINT")
	}
}

func TestCollectAlterConstraint(t *testing.T) {
	sql := "ALTER TABLE t1 ALTER CONSTRAINT "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("qualified_name") {
		t.Error("expected qualified_name rule after ALTER TABLE ALTER CONSTRAINT")
	}
}

func TestCollectSecurityLabelOnColumn(t *testing.T) {
	sql := "SECURITY LABEL ON COLUMN "
	cs := parser.Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("expected non-nil candidate set")
	}
	if !cs.HasRule("columnref") && !cs.HasRule("qualified_name") {
		t.Error("expected columnref or qualified_name rule after SECURITY LABEL ON COLUMN")
	}
}

func TestCollectUniqueUsingIndex(t *testing.T) {
	sql := "CREATE TABLE t (a int, UNIQUE USING INDEX "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("qualified_name") {
		t.Error("expected qualified_name rule after UNIQUE USING INDEX")
	}
}

func TestCollectPrimaryKeyUsingIndex(t *testing.T) {
	sql := "CREATE TABLE t (a int, PRIMARY KEY USING INDEX "
	cs := parser.Collect(sql, len(sql))
	if cs == nil || !cs.HasRule("qualified_name") {
		t.Error("expected qualified_name rule after PRIMARY KEY USING INDEX")
	}
}

func TestCollectAlterViewRename(t *testing.T) {
	// After RENAME on a view or materialized view, suggest TO, COLUMN, and columnref
	// (COLUMN is optional, so a bare column name is valid too).
	for _, sql := range []string{"ALTER VIEW v RENAME ", "ALTER MATERIALIZED VIEW v RENAME "} {
		cs := parser.Collect(sql, len(sql))
		if cs == nil {
			t.Fatalf("expected non-nil candidate set for %q", sql)
		}
		if !cs.HasToken(parser.TO) {
			t.Errorf("expected TO token after %q", sql)
		}
		if !cs.HasToken(parser.COLUMN) {
			t.Errorf("expected COLUMN token after %q", sql)
		}
		if !cs.HasRule("columnref") {
			t.Errorf("expected columnref rule after %q", sql)
		}
	}
}

func TestCollectAlterViewRenameColumn(t *testing.T) {
	// After RENAME COLUMN, suggest columnref
	for _, sql := range []string{"ALTER VIEW v RENAME COLUMN ", "ALTER MATERIALIZED VIEW v RENAME COLUMN "} {
		cs := parser.Collect(sql, len(sql))
		if cs == nil {
			t.Fatalf("expected non-nil candidate set for %q", sql)
		}
		if !cs.HasRule("columnref") {
			t.Errorf("expected columnref rule after %q", sql)
		}
	}
}

func TestCompleteAlterViewRenameColumn(t *testing.T) {
	// With a catalog, column candidates must come from the view or
	// materialized view being altered, with or without the COLUMN keyword.
	cat := catalog.New()
	cat.Exec("CREATE TABLE users (id int, name text);", nil)
	cat.Exec("CREATE VIEW v AS SELECT id, name FROM users;", nil)
	cat.Exec("CREATE MATERIALIZED VIEW mv AS SELECT id, name FROM users;", nil)

	for _, sql := range []string{
		"ALTER VIEW v RENAME COLUMN ",
		"ALTER VIEW v RENAME ",
		"ALTER MATERIALIZED VIEW mv RENAME COLUMN ",
		"ALTER MATERIALIZED VIEW mv RENAME ",
	} {
		found := false
		for _, c := range Complete(sql, len(sql), cat) {
			if c.Type == analysis.CandidateColumn {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected column candidates after %q", sql)
		}
	}
}

func TestCompleteOperatorsAfterOffsetValue(t *testing.T) {
	// An OFFSET value may go on as an a_expr, so the operators that
	// continue it are offered after it as after a LIMIT value.
	for _, sql := range []string{
		"SELECT 1 OFFSET 1 ",
		"SELECT 1 OFFSET a ",
		"SELECT 1 LIMIT 1 OFFSET 1 ",
		"SELECT 1 LIMIT 1 ",
	} {
		got := map[string]bool{}
		for _, c := range Complete(sql, len(sql), nil) {
			got[c.Text] = true
		}
		for _, want := range []string{"+", "*", "AND", "IS"} {
			if !got[want] {
				t.Errorf("Complete(%q) lacks %q", sql, want)
			}
		}
	}
}

func TestCompleteSchemaQualifiedAndVirtualColumns(t *testing.T) {
	cat := catalog.New()
	if _, err := cat.Exec(`
		CREATE TABLE users (id int, name text);
		CREATE SCHEMA analytics;
		CREATE TABLE analytics.events (event_id int, payload text);
		CREATE TYPE user_pair AS (left_id int, right_id int);
	`, nil); err != nil {
		t.Fatal(err)
	}

	// Schema-qualified FROM offers only that schema's relations and excludes composite types.
	relCandidates := Complete("SELECT * FROM analytics.", len("SELECT * FROM analytics."), cat)
	hasCandidate := func(cs []analysis.Candidate, text string, typ analysis.CandidateType) bool {
		for _, c := range cs {
			if c.Text == text && c.Type == typ {
				return true
			}
		}
		return false
	}
	if !hasCandidate(relCandidates, "events", analysis.CandidateTable) {
		t.Fatalf("missing analytics.events in %#v", relCandidates)
	}
	if hasCandidate(relCandidates, "users", analysis.CandidateTable) {
		t.Fatalf("unexpected public.users after analytics. in %#v", relCandidates)
	}

	unqualifiedRels := Complete("SELECT * FROM ", len("SELECT * FROM "), cat)
	if hasCandidate(unqualifiedRels, "user_pair", analysis.CandidateTable) {
		t.Fatalf("composite type user_pair should not be offered as a table in %#v", unqualifiedRels)
	}

	// Alias-qualified column completion scopes to the matching alias.
	aliasCols := Complete("SELECT e. FROM users u JOIN analytics.events e ON u.id = e.event_id", len("SELECT e."), cat)
	if !hasCandidate(aliasCols, "event_id", analysis.CandidateColumn) {
		t.Fatalf("missing event_id for alias e in %#v", aliasCols)
	}
	if hasCandidate(aliasCols, "name", analysis.CandidateColumn) {
		t.Fatalf("unexpected users.name for alias e in %#v", aliasCols)
	}

	// Unknown qualifier does not return columns from unrelated FROM tables.
	unknownQualCols := Complete("SELECT missing. FROM users", len("SELECT missing."), cat)
	if hasCandidate(unknownQualCols, "id", analysis.CandidateColumn) || hasCandidate(unknownQualCols, "name", analysis.CandidateColumn) {
		t.Fatalf("unexpected columns for unknown qualifier in %#v", unknownQualCols)
	}

	// Virtual columns from CTE and subquery.
	cteCols := Complete("WITH active(x, y) AS (SELECT id, name FROM users) SELECT  FROM active", len("WITH active(x, y) AS (SELECT id, name FROM users) SELECT "), cat)
	for _, col := range []string{"x", "y"} {
		if !hasCandidate(cteCols, col, analysis.CandidateColumn) {
			t.Fatalf("missing CTE alias column %q in %#v", col, cteCols)
		}
	}

	subqueryCols := Complete("SELECT  FROM (SELECT id AS user_id, name FROM users) u", len("SELECT "), cat)
	for _, col := range []string{"user_id", "name"} {
		if !hasCandidate(subqueryCols, col, analysis.CandidateColumn) {
			t.Fatalf("missing subquery output column %q in %#v", col, subqueryCols)
		}
	}

	// Dollar-signed qualifier identifier in alias-qualified column completion.
	dollarAlias := Complete("SELECT t$1. FROM users AS t$1", len("SELECT t$1."), cat)
	if !hasCandidate(dollarAlias, "id", analysis.CandidateColumn) || !hasCandidate(dollarAlias, "name", analysis.CandidateColumn) {
		t.Fatalf("missing columns for t$1 qualifier in %#v", dollarAlias)
	}

	// Set-operation CTE infers output columns from its left branch.
	unionCTE := Complete("WITH u AS (SELECT id FROM users UNION SELECT id FROM users) SELECT u. FROM u", len("WITH u AS (SELECT id FROM users UNION SELECT id FROM users) SELECT u."), cat)
	if !hasCandidate(unionCTE, "id", analysis.CandidateColumn) {
		t.Fatalf("missing id column from UNION CTE left branch in %#v", unionCTE)
	}

	// Prefix containing $ and non-ASCII continuation bytes backs up cleanly to '.'.
	cat2 := catalog.New()
	if _, err := cat2.Exec(`CREATE TABLE users (id int, col$1 text, café$1 text); CREATE TABLE orders (order_id int);`, nil); err != nil {
		t.Fatal(err)
	}
	prefDollar := "SELECT t$1.col$ FROM users AS t$1 JOIN orders AS o ON true"
	prefDollarCands := Complete(prefDollar, strings.Index(prefDollar, " FROM"), cat2)
	if !hasCandidate(prefDollarCands, "col$1", analysis.CandidateColumn) {
		t.Fatalf("missing col$1 for t$1.col$ prefix in %#v", prefDollarCands)
	}
	prefUTF8 := "SELECT café$1.caf FROM users AS café$1 JOIN orders AS o ON true"
	prefUTF8Cands := Complete(prefUTF8, strings.Index(prefUTF8, " FROM"), cat2)
	if !hasCandidate(prefUTF8Cands, "café$1", analysis.CandidateColumn) {
		t.Fatalf("missing café$1 for café$1.caf prefix in %#v", prefUTF8Cands)
	}
	if hasCandidate(prefUTF8Cands, "order_id", analysis.CandidateColumn) {
		t.Fatalf("unexpected orders.order_id for café$1 qualifier in %#v", prefUTF8Cands)
	}
}

// TestCompleteConstraintEnforcement pins that ENFORCED (PostgreSQL 18) is
// offered where the grammar takes a constraint attribute: after a table
// constraint or ALTER CONSTRAINT, where NOT ENFORCED and the other attributes
// may follow too, and after NOT there and in a column's constraint list.
// TestCompleteNotNullConstraints pins the keywords PostgreSQL 18's NOT NULL
// constraints and [NO] INHERIT add: NOT where a table constraint may start,
// NULL after it, NO after a column's or a domain's NOT NULL, and INHERIT
// after ALTER CONSTRAINT's name.
func TestCompleteNotNullConstraints(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want []string
	}{
		{"ALTER TABLE t ADD ", []string{"NOT", "CHECK", "CONSTRAINT", "COLUMN"}},
		{"ALTER TABLE t ADD CONSTRAINT c ", []string{"NOT", "CHECK", "UNIQUE"}},
		{"CREATE TABLE t (a int, ", []string{"NOT", "CHECK", "LIKE"}},
		{"CREATE TABLE t OF ty (", []string{"NOT", "CHECK"}},
		{"CREATE TABLE t (a int, CONSTRAINT c ", []string{"NOT", "PRIMARY"}},
		{"ALTER TABLE t ADD NOT ", []string{"NULL"}},
		{"ALTER TABLE t ADD NOT NULL a ", []string{"NO", "NOT", "DEFERRABLE"}},
		{"ALTER TABLE t ADD NOT NULL a NO ", []string{"INHERIT"}},
		{"CREATE TABLE t (a int NOT NULL ", []string{"NO"}},
		{"ALTER TABLE t ADD COLUMN b int NOT NULL ", []string{"NO"}},
		{"CREATE DOMAIN d AS int NOT NULL ", []string{"NO"}},
		{"CREATE TABLE t (a int NOT NULL NO ", []string{"INHERIT"}},
		{"ALTER TABLE t ALTER CONSTRAINT c ", []string{"INHERIT", "NO", "DEFERRABLE"}},
		{"ALTER TABLE t ALTER CONSTRAINT c NO ", []string{"INHERIT"}},
	} {
		candidates := Complete(tc.sql, len(tc.sql), nil)
		for _, want := range tc.want {
			if !hasCandidate(candidates, want, analysis.CandidateKeyword) {
				t.Errorf("Complete(%q) offers no %s; it offers %v", tc.sql, want, candidates)
			}
		}
	}
}

func TestCompleteConstraintEnforcement(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want []string
	}{
		{"ALTER TABLE t ADD CHECK (a > 0) ", []string{"ENFORCED", "NOT", "NO"}},
		{"ALTER TABLE t ADD CONSTRAINT c FOREIGN KEY (a) REFERENCES p ", []string{"ENFORCED", "NOT", "DEFERRABLE", "INITIALLY"}},
		{"CREATE TABLE t (a int, CHECK (a > 0) ", []string{"ENFORCED", "NOT"}},
		{"ALTER TABLE t ADD CHECK (a > 0) NOT ", []string{"ENFORCED", "VALID", "DEFERRABLE"}},
		{"ALTER TABLE t ADD CHECK (a > 0) NOT ENFORCED ", []string{"ENFORCED", "NOT"}},
		{"ALTER TABLE t ALTER CONSTRAINT c ", []string{"ENFORCED", "NOT", "DEFERRABLE"}},
		{"ALTER TABLE t ALTER CONSTRAINT c NOT ", []string{"ENFORCED", "DEFERRABLE"}},
		{"CREATE TABLE t (a int CHECK (a > 0) NOT ", []string{"ENFORCED", "NULL", "DEFERRABLE"}},
		{"ALTER TABLE t ADD COLUMN b int REFERENCES p NOT ", []string{"ENFORCED", "NULL", "DEFERRABLE"}},
		{"CREATE TABLE t (a int, CHECK (a > 0) EN", []string{"ENFORCED"}},
	} {
		candidates := Complete(tc.sql, len(tc.sql), nil)
		for _, want := range tc.want {
			if !hasCandidate(candidates, want, analysis.CandidateKeyword) {
				t.Errorf("Complete(%q) offers no %s; it offers %v", tc.sql, want, candidates)
			}
		}
	}
}

// TestCompleteGeneratedColumnKind offers STORED and VIRTUAL after a generated
// column's expression, where PostgreSQL 18's opt_virtual_or_stored reads
// either or neither (gram.y:4081), and still offers the ) that ends the
// table's column list.
func TestCompleteGeneratedColumnKind(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want []string
	}{
		{"CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) ", []string{"STORED", "VIRTUAL", ")"}},
		{"ALTER TABLE t ADD COLUMN b int GENERATED ALWAYS AS (a + 1) ", []string{"STORED", "VIRTUAL"}},
	} {
		candidates := Complete(tc.sql, len(tc.sql), nil)
		for _, want := range tc.want {
			if !hasCandidateText(candidates, want) {
				t.Errorf("%q: no %s candidate", tc.sql, want)
			}
		}
		for _, kw := range []string{"STORED", "VIRTUAL"} {
			if !hasCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("%q: %s is not a keyword candidate", tc.sql, kw)
			}
		}
	}
}

// TestCompleteVacuumRelation offers ONLY and the tables where PostgreSQL 18's
// vacuum_relation reads a relation_expr (gram.y:12021 at REL_18_7): after
// VACUUM or ANALYZE and their options, and after a comma in the list; and the
// tables after ONLY.
func TestCompleteVacuumRelation(t *testing.T) {
	cat := catalog.New()
	if _, err := cat.Exec("CREATE TABLE users (id int);", nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		sql      string
		wantOnly bool
	}{
		{"ANALYZE ", true},
		{"ANALYZE VERBOSE ", true},
		{"ANALYZE (VERBOSE) ", true},
		{"ANALYZE users, ", true},
		{"VACUUM ", true},
		{"VACUUM FULL FREEZE ", true},
		{"VACUUM (ANALYZE) ", true},
		{"ANALYZE ONLY ", false},
		{"VACUUM ONLY (", false},
	} {
		candidates := Complete(tc.sql, len(tc.sql), cat)
		if got := hasCandidate(candidates, "ONLY", analysis.CandidateKeyword); got != tc.wantOnly {
			t.Errorf("Complete(%q) offers ONLY = %v, want %v", tc.sql, got, tc.wantOnly)
		}
		if !hasCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("Complete(%q) offers no table users; it offers %v", tc.sql, candidates)
		}
	}
}

// TestCompleteDefaultPrivilegesLargeObjects offers LARGE where PostgreSQL
// 18's defacl_privilege_target is read (gram.y:8176 at REL_18_7), in both
// actions, and OBJECTS after it.
func TestCompleteDefaultPrivilegesLargeObjects(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want []string
	}{
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON ", []string{"LARGE", "TABLES", "SCHEMAS"}},
		{"ALTER DEFAULT PRIVILEGES FOR ROLE r REVOKE SELECT ON ", []string{"LARGE", "TABLES"}},
		{"ALTER DEFAULT PRIVILEGES REVOKE GRANT OPTION FOR SELECT ON LA", []string{"LARGE"}},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE ", []string{"OBJECTS"}},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS ", []string{"TO"}},
	} {
		candidates := Complete(tc.sql, len(tc.sql), nil)
		for _, want := range tc.want {
			if !hasCandidate(candidates, want, analysis.CandidateKeyword) {
				t.Errorf("Complete(%q) offers no %s; it offers %v", tc.sql, want, candidates)
			}
		}
	}
	// DefACLAction has no GRANTED BY.
	sql := "ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO r "
	if hasCandidate(Complete(sql, len(sql), nil), "GRANTED", analysis.CandidateKeyword) {
		t.Errorf("Complete(%q) offers GRANTED", sql)
	}
}

// TestCompleteReturningWith offers WITH after RETURNING, OLD and NEW where
// PostgreSQL 18's returning_options reads an option (gram.y:12397), and AS
// after one's kind, in each statement that takes a RETURNING clause.
func TestCompleteReturningWith(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want []string
	}{
		{"DELETE FROM t RETURNING ", []string{"WITH"}},
		{"DELETE FROM t RETURNING WITH (", []string{"OLD", "NEW"}},
		{"UPDATE t SET a = 1 RETURNING WITH (OLD AS o, ", []string{"OLD", "NEW"}},
		{"INSERT INTO t VALUES (1) RETURNING WITH (", []string{"OLD", "NEW"}},
		{"MERGE INTO t USING s ON t.a = s.a WHEN MATCHED THEN DELETE RETURNING WITH (", []string{"OLD", "NEW"}},
		{"DELETE FROM t RETURNING WITH (OLD ", []string{"AS"}},
		{"DELETE FROM t RETURNING WITH (N", []string{"NEW"}},
	} {
		candidates := Complete(tc.sql, len(tc.sql), nil)
		for _, want := range tc.want {
			if !hasCandidate(candidates, want, analysis.CandidateKeyword) {
				t.Errorf("Complete(%q) offers no %s; it offers %v", tc.sql, want, candidates)
			}
		}
	}
}

// TestCompleteReturningOldNewColumns offers the target's columns after the
// names a RETURNING list reads its row before and after the change by:
// PostgreSQL 18's old and new, or the aliases RETURNING WITH (...) gives
// them, and none after old where the statement names a relation old.
func TestCompleteReturningOldNewColumns(t *testing.T) {
	cat := catalog.New()
	if _, err := cat.Exec("CREATE TABLE t (ca int, cb text); CREATE TABLE u (cu int);", nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		sql      string
		want     []string
		unwanted []string
	}{
		{sql: "DELETE FROM t RETURNING old.", want: []string{"ca", "cb"}},
		{sql: "UPDATE t SET ca = 1 RETURNING new.", want: []string{"ca", "cb"}},
		{sql: "INSERT INTO t VALUES (1) RETURNING WITH (OLD AS o, NEW AS n) n.", want: []string{"ca", "cb"}},
		{sql: "MERGE INTO t USING u ON t.ca = u.cu WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS o) o.", want: []string{"ca", "cb"}},
		{sql: "UPDATE t SET ca = 1 FROM u AS old RETURNING old.", want: []string{"cu"}, unwanted: []string{"ca", "cb"}},
	} {
		candidates := Complete(tc.sql, len(tc.sql), cat)
		for _, want := range tc.want {
			if !hasCandidate(candidates, want, analysis.CandidateColumn) {
				t.Errorf("Complete(%q) offers no column %s; it offers %v", tc.sql, want, candidates)
			}
		}
		for _, unwanted := range tc.unwanted {
			if hasCandidate(candidates, unwanted, analysis.CandidateColumn) {
				t.Errorf("Complete(%q) offers column %s", tc.sql, unwanted)
			}
		}
	}
}

func TestCompleteTemporalConstraints(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want []string
	}{
		{"ALTER TABLE t ADD UNIQUE (a ", []string{"WITHOUT"}},
		{"ALTER TABLE t ADD PRIMARY KEY (a, b ", []string{"WITHOUT"}},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b ", []string{"WITHOUT"}},
		{"ALTER TABLE t ADD UNIQUE (a, b WITHOUT ", []string{"OVERLAPS"}},
		{"ALTER TABLE t ADD FOREIGN KEY (a, ", []string{"PERIOD"}},
		{"ALTER TABLE t ADD CONSTRAINT c FOREIGN KEY (a, PERIOD b) REFERENCES p (a, ", []string{"PERIOD"}},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, ", []string{"PERIOD"}},
	} {
		candidates := Complete(tc.sql, len(tc.sql), nil)
		for _, want := range tc.want {
			if !hasCandidate(candidates, want, analysis.CandidateKeyword) {
				t.Errorf("Complete(%q) offers no %s; it offers %v", tc.sql, want, candidates)
			}
		}
	}
	// WITHOUT ends a key's columns; it starts none.
	for _, sql := range []string{"ALTER TABLE t ADD UNIQUE (", "ALTER TABLE t ADD FOREIGN KEY ("} {
		for _, unwanted := range []string{"WITHOUT", "PERIOD"} {
			if hasCandidate(Complete(sql, len(sql), nil), unwanted, analysis.CandidateKeyword) {
				t.Errorf("Complete(%q) offers %s", sql, unwanted)
			}
		}
	}
}
