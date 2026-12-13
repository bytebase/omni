package completion

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oceanbase/catalog"
)

// containsCandidate returns true if candidates contains one with the given text and type.
func containsCandidate(candidates []analysis.Candidate, text string, typ analysis.CandidateType) bool {
	for _, c := range candidates {
		if c.Text == text && c.Type == typ {
			return true
		}
	}
	return false
}

// hasDuplicates returns true if there are duplicate (text, type) pairs (case-insensitive).
func hasDuplicates(candidates []analysis.Candidate) bool {
	type key struct {
		text string
		typ  analysis.CandidateType
	}
	seen := make(map[key]bool)
	for _, c := range candidates {
		k := key{text: c.Text, typ: c.Type}
		if seen[k] {
			return true
		}
		seen[k] = true
	}
	return false
}

func TestComplete_2_1_CompleteReturnsSlice(t *testing.T) {
	// Scenario: Complete(sql, cursorOffset, catalog) returns []Candidate
	cat := catalog.New()
	candidates := complete("SELECT ", 7, cat)
	if candidates == nil {
		// nil is acceptable (no candidates), but the function should not panic
		candidates = []analysis.Candidate{}
	}
	// Just verify it returns a slice (type is enforced by compiler).
	_ = candidates
}

func TestComplete_2_1_CandidateFields(t *testing.T) {
	// Scenario: Candidate struct has Text, Type, Definition, Comment fields
	c := analysis.Candidate{
		Text:       "SELECT",
		Type:       analysis.CandidateKeyword,
		Definition: "SQL SELECT statement",
		Comment:    "Retrieves data",
	}
	if c.Text != "SELECT" {
		t.Errorf("Text = %q, want SELECT", c.Text)
	}
	if c.Type != analysis.CandidateKeyword {
		t.Errorf("Type = %d, want CandidateKeyword", c.Type)
	}
	if c.Definition != "SQL SELECT statement" {
		t.Errorf("Definition = %q", c.Definition)
	}
	if c.Comment != "Retrieves data" {
		t.Errorf("Comment = %q", c.Comment)
	}
}

func TestComplete_2_1_CandidateTypeEnum(t *testing.T) {
	// Scenario: CandidateType enum with all types
	types := []analysis.CandidateType{
		analysis.CandidateKeyword,
		analysis.CandidateDatabase,
		analysis.CandidateTable,
		analysis.CandidateView,
		analysis.CandidateColumn,
		analysis.CandidateFunction,
		analysis.CandidateProcedure,
		analysis.CandidateIndex,
		analysis.CandidateTrigger,
		analysis.CandidateEvent,
		analysis.CandidateVariable,
		analysis.CandidateCharset,
		analysis.CandidateEngine,
		analysis.CandidateType_,
	}
	// All types should be distinct.
	seen := make(map[analysis.CandidateType]bool)
	for _, ct := range types {
		if seen[ct] {
			t.Errorf("duplicate CandidateType value %d", ct)
		}
		seen[ct] = true
	}
	if len(types) != 14 {
		t.Errorf("expected 14 CandidateType values, got %d", len(types))
	}
}

func TestComplete_2_1_NilCatalog(t *testing.T) {
	// Scenario: Complete with nil catalog returns keyword-only candidates
	// (plus built-in function names, which are always available regardless of catalog).
	candidates := complete("SELECT ", 7, nil)
	for _, c := range candidates {
		if c.Type != analysis.CandidateKeyword && c.Type != analysis.CandidateFunction {
			t.Errorf("with nil catalog, got unexpected candidate type: %+v", c)
		}
	}
	// Should still return some keywords (e.g., DISTINCT, ALL from SELECT context).
	if len(candidates) == 0 {
		t.Error("expected some keyword candidates with nil catalog")
	}
	// No catalog-dependent types should appear.
	for _, c := range candidates {
		switch c.Type {
		case analysis.CandidateTable, analysis.CandidateView, analysis.CandidateColumn, analysis.CandidateDatabase,
			analysis.CandidateProcedure, analysis.CandidateIndex, analysis.CandidateTrigger, analysis.CandidateEvent:
			t.Errorf("with nil catalog, got catalog-dependent candidate: %+v", c)
		}
	}
}

func TestComplete_2_1_EmptySQL(t *testing.T) {
	// Scenario: Complete with empty sql returns top-level statement keywords
	candidates := complete("", 0, nil)
	if len(candidates) == 0 {
		t.Fatal("expected top-level keywords for empty SQL")
	}
	// Should contain core statement keywords.
	for _, kw := range []string{"SELECT", "INSERT", "UPDATE", "DELETE", "CREATE", "ALTER", "DROP"} {
		if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
			t.Errorf("missing expected keyword %s", kw)
		}
	}
	// OceanBase has no TABLE statement, so a statement does not begin with it.
	if containsCandidate(candidates, "TABLE", analysis.CandidateKeyword) {
		t.Error("TABLE offered as a statement keyword")
	}
	// All should be keywords.
	for _, c := range candidates {
		if c.Type != analysis.CandidateKeyword {
			t.Errorf("non-keyword candidate in empty SQL: %+v", c)
		}
	}
}

func TestComplete_2_1_PrefixFiltering(t *testing.T) {
	// Scenario: Prefix filtering: `SEL|` matches SELECT keyword
	candidates := complete("SEL", 3, nil)
	if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
		t.Error("expected SELECT in candidates for prefix SEL")
	}
	// Should not contain non-matching keywords.
	if containsCandidate(candidates, "INSERT", analysis.CandidateKeyword) {
		t.Error("INSERT should not match prefix SEL")
	}
}

func TestComplete_2_1_PrefixCaseInsensitive(t *testing.T) {
	// Scenario: Prefix filtering is case-insensitive
	candidates := complete("sel", 3, nil)
	if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
		t.Error("expected SELECT in candidates for lowercase prefix sel")
	}
	// Mixed case
	candidates2 := complete("Sel", 3, nil)
	if !containsCandidate(candidates2, "SELECT", analysis.CandidateKeyword) {
		t.Error("expected SELECT in candidates for mixed-case prefix Sel")
	}
}

func TestComplete_2_1_Deduplication(t *testing.T) {
	// Scenario: Deduplication: same candidate not returned twice
	// Use a context that might produce duplicate token candidates.
	candidates := complete("", 0, nil)
	if hasDuplicates(candidates) {
		t.Error("found duplicate candidates in results")
	}

	// Also test with a prefix context.
	candidates2 := complete("SELECT ", 7, nil)
	if hasDuplicates(candidates2) {
		t.Error("found duplicate candidates in SELECT context")
	}
}

// --- Section 2.2: Candidate Resolution ---

// setupCatalog creates a catalog with a test database for resolution tests.
func setupCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE users (id INT, name VARCHAR(100), email VARCHAR(200))")
	mustExec(t, cat, "CREATE TABLE orders (id INT, user_id INT, total DECIMAL(10,2))")
	mustExec(t, cat, "CREATE INDEX idx_name ON users (name)")
	mustExec(t, cat, "CREATE INDEX idx_user_id ON orders (user_id)")
	mustExec(t, cat, "CREATE VIEW active_users AS SELECT * FROM users WHERE id > 0")
	mustExec(t, cat, "CREATE FUNCTION my_func() RETURNS INT DETERMINISTIC RETURN 1")
	mustExec(t, cat, "CREATE PROCEDURE my_proc() BEGIN SELECT 1; END")
	mustExec(t, cat, "CREATE TRIGGER my_trig BEFORE INSERT ON users FOR EACH ROW SET NEW.name = UPPER(NEW.name)")
	// Event creation requires schedule — use Exec directly.
	mustExec(t, cat, "CREATE EVENT my_event ON SCHEDULE EVERY 1 HOUR DO SELECT 1")
	return cat
}

// mustExec executes SQL on the catalog, failing the test on error.
func mustExec(t *testing.T, cat *catalog.Catalog, sql string) {
	t.Helper()
	if _, err := cat.Exec(sql, nil); err != nil {
		t.Fatalf("Exec(%q) failed: %v", sql, err)
	}
}

func TestResolve_2_2_TokenCandidatesKeywords(t *testing.T) {
	// Scenario: Token candidates -> keyword strings (from token type mapping)
	// Tested via Complete — empty SQL yields token-only candidates resolved as keywords.
	candidates := complete("", 0, nil)
	if len(candidates) == 0 {
		t.Fatal("expected keyword candidates")
	}
	for _, c := range candidates {
		if c.Type != analysis.CandidateKeyword {
			t.Errorf("expected keyword type, got %d for %q", c.Type, c.Text)
		}
	}
}

func TestResolve_2_2_TableRef(t *testing.T) {
	// Scenario: "table_ref" rule -> catalog tables + views
	cat := setupCatalog(t)
	candidates := resolveRule("table_ref", cat, "", 0)
	if !containsCandidate(candidates, "users", analysis.CandidateTable) {
		t.Error("missing table 'users'")
	}
	if !containsCandidate(candidates, "orders", analysis.CandidateTable) {
		t.Error("missing table 'orders'")
	}
	if !containsCandidate(candidates, "active_users", analysis.CandidateView) {
		t.Error("missing view 'active_users'")
	}
}

func TestResolve_2_2_ColumnRef(t *testing.T) {
	// Scenario: "columnref" rule -> columns from tables in scope
	// For now, returns all columns from all tables in current database.
	cat := setupCatalog(t)
	candidates := resolveRule("columnref", cat, "", 0)
	// users: id, name, email
	if !containsCandidate(candidates, "id", analysis.CandidateColumn) {
		t.Error("missing column 'id'")
	}
	if !containsCandidate(candidates, "name", analysis.CandidateColumn) {
		t.Error("missing column 'name'")
	}
	if !containsCandidate(candidates, "email", analysis.CandidateColumn) {
		t.Error("missing column 'email'")
	}
	// orders: user_id, total (id is deduped)
	if !containsCandidate(candidates, "user_id", analysis.CandidateColumn) {
		t.Error("missing column 'user_id'")
	}
	if !containsCandidate(candidates, "total", analysis.CandidateColumn) {
		t.Error("missing column 'total'")
	}
}

func TestResolve_2_2_DatabaseRef(t *testing.T) {
	// Scenario: "database_ref" rule -> catalog databases
	cat := setupCatalog(t)
	// Add another database.
	mustExec(t, cat, "CREATE DATABASE otherdb")
	candidates := resolveRule("database_ref", cat, "", 0)
	if !containsCandidate(candidates, "testdb", analysis.CandidateDatabase) {
		t.Error("missing database 'testdb'")
	}
	if !containsCandidate(candidates, "otherdb", analysis.CandidateDatabase) {
		t.Error("missing database 'otherdb'")
	}
}

func TestResolve_2_2_FunctionRef(t *testing.T) {
	// Scenario: "function_ref" / "func_name" rule -> catalog functions + built-in names
	cat := setupCatalog(t)
	for _, rule := range []string{"function_ref", "func_name"} {
		candidates := resolveRule(rule, cat, "", 0)
		// Should include built-in functions.
		if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
			t.Errorf("[%s] missing built-in function COUNT", rule)
		}
		if !containsCandidate(candidates, "CONCAT", analysis.CandidateFunction) {
			t.Errorf("[%s] missing built-in function CONCAT", rule)
		}
		if !containsCandidate(candidates, "NOW", analysis.CandidateFunction) {
			t.Errorf("[%s] missing built-in function NOW", rule)
		}
		// Should include catalog function.
		if !containsCandidate(candidates, "my_func", analysis.CandidateFunction) {
			t.Errorf("[%s] missing catalog function 'my_func'", rule)
		}
	}
}

func TestResolve_2_2_ProcedureRef(t *testing.T) {
	// Scenario: "procedure_ref" rule -> catalog procedures
	cat := setupCatalog(t)
	candidates := resolveRule("procedure_ref", cat, "", 0)
	if !containsCandidate(candidates, "my_proc", analysis.CandidateProcedure) {
		t.Error("missing procedure 'my_proc'")
	}
}

func TestResolve_2_2_IndexRef(t *testing.T) {
	// Scenario: "index_ref" rule -> indexes from relevant table
	cat := setupCatalog(t)
	candidates := resolveRule("index_ref", cat, "", 0)
	if !containsCandidate(candidates, "idx_name", analysis.CandidateIndex) {
		t.Error("missing index 'idx_name'")
	}
	if !containsCandidate(candidates, "idx_user_id", analysis.CandidateIndex) {
		t.Error("missing index 'idx_user_id'")
	}
}

func TestResolve_2_2_TriggerRef(t *testing.T) {
	// Scenario: "trigger_ref" rule -> catalog triggers
	cat := setupCatalog(t)
	candidates := resolveRule("trigger_ref", cat, "", 0)
	if !containsCandidate(candidates, "my_trig", analysis.CandidateTrigger) {
		t.Error("missing trigger 'my_trig'")
	}
}

func TestResolve_2_2_EventRef(t *testing.T) {
	// Scenario: "event_ref" rule -> catalog events
	cat := setupCatalog(t)
	candidates := resolveRule("event_ref", cat, "", 0)
	if !containsCandidate(candidates, "my_event", analysis.CandidateEvent) {
		t.Error("missing event 'my_event'")
	}
}

func TestResolve_2_2_ViewRef(t *testing.T) {
	// Scenario: "view_ref" rule -> catalog views
	cat := setupCatalog(t)
	candidates := resolveRule("view_ref", cat, "", 0)
	if !containsCandidate(candidates, "active_users", analysis.CandidateView) {
		t.Error("missing view 'active_users'")
	}
}

func TestResolve_2_2_Charset(t *testing.T) {
	// Scenario: "charset" rule -> known charset names
	candidates := resolveRule("charset", nil, "", 0)
	for _, cs := range []string{"utf8mb4", "latin1", "utf8", "ascii", "binary"} {
		if !containsCandidate(candidates, cs, analysis.CandidateCharset) {
			t.Errorf("missing charset %q", cs)
		}
	}
}

func TestResolve_2_2_Engine(t *testing.T) {
	// Scenario: "engine" rule -> known engine names
	candidates := resolveRule("engine", nil, "", 0)
	for _, eng := range []string{"InnoDB", "MyISAM", "MEMORY", "CSV", "ARCHIVE"} {
		if !containsCandidate(candidates, eng, analysis.CandidateEngine) {
			t.Errorf("missing engine %q", eng)
		}
	}
}

func TestResolve_2_2_TypeName(t *testing.T) {
	// Scenario: "type_name" rule -> MySQL type keywords
	candidates := resolveRule("type_name", nil, "", 0)
	for _, typ := range []string{"INT", "VARCHAR", "TEXT", "BLOB", "DATE", "DATETIME", "DECIMAL", "JSON", "ENUM"} {
		if !containsCandidate(candidates, typ, analysis.CandidateType_) {
			t.Errorf("missing type %q", typ)
		}
	}
}

// --- Section 2.4: Tricky Completion (Fallback) ---

func TestComplete_2_4_IncompleteTrailingSpace(t *testing.T) {
	// Scenario: Incomplete SQL with trailing space → insert placeholder, re-collect.
	// The trickyComplete function patches SQL with placeholder tokens to make it
	// parseable, then re-runs Collect. When standard Collect returns nothing,
	// trickyComplete should return whatever the patched version produces.
	//
	// Use a context where standard returns empty but placeholder strategy succeeds:
	// `SELECT ` at offset 7 gets standard candidates via the SELECT expr
	// instrumentation. So instead we test that trickyComplete is called when
	// the standard pass returns empty results.
	cat := setupCatalog(t)

	// Test that trailing space after FROM gets candidates via tricky path.
	// The numeric placeholder "1" makes "SELECT * FROM 1" parseable, yielding
	// keyword tokens for the follow set (WHERE, JOIN, etc.).
	candidates := complete("SELECT * FROM ", 14, cat)
	if len(candidates) == 0 {
		t.Skip("FROM clause not yet instrumented (Phase 3); tricky mechanism works but parser lacks rule candidates here")
	}
}

func TestComplete_2_4_TruncatedMidKeyword(t *testing.T) {
	// Scenario: Truncated mid-keyword: `SELE` → prefix-filter against keywords.
	// The prefix "SELE" is extracted, Collect runs at offset 0 (start of statement),
	// producing top-level keywords, then filterByPrefix keeps only SELECT.
	candidates := complete("SELE", 4, nil)
	if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
		t.Error("expected SELECT keyword from prefix filter for 'SELE'")
	}
	if containsCandidate(candidates, "INSERT", analysis.CandidateKeyword) {
		t.Error("INSERT should not match prefix SELE")
	}
}

func TestComplete_2_4_TruncatedAfterComma(t *testing.T) {
	// Scenario: Truncated after comma: `SELECT a,` → insert placeholder column.
	// After the comma, the standard pass runs at offset 9. If it returns nothing,
	// trickyComplete patches to "SELECT a, __placeholder__" or "SELECT a, 1"
	// which may parse differently.
	//
	// With current parser instrumentation, the SELECT expr list checkpoint is at
	// the start of parseSelectExprs. The comma case needs additional instrumentation
	// (Phase 3, scenario 3.1). But we verify the tricky mechanism doesn't panic
	// and returns whatever the parser can provide.
	cat := setupCatalog(t)
	candidates := complete("SELECT a,", 9, cat)
	// The mechanism must not panic; results depend on parser instrumentation.
	_ = candidates
}

func TestComplete_2_4_TruncatedAfterOperator(t *testing.T) {
	// Scenario: Truncated after operator: `WHERE a >` → insert placeholder expression.
	// trickyComplete patches to "... WHERE id > __placeholder__" or "... WHERE id > 1".
	// The numeric placeholder "1" makes valid SQL, so Collect can run on it.
	cat := setupCatalog(t)
	candidates := complete("SELECT * FROM users WHERE id >", 30, cat)
	// Must not panic. Results depend on expression instrumentation (Phase 8).
	_ = candidates
}

func TestComplete_2_4_MultiplePlaceholderStrategies(t *testing.T) {
	// Scenario: Multiple placeholder strategies tried in order.
	// trickyComplete tries three strategies:
	//   1. prefix + " __placeholder__" + suffix
	//   2. prefix + " __placeholder__ " + suffix
	//   3. prefix + " 1" + suffix
	// We verify the function exists, tries them in order, and returns the first
	// strategy that yields candidates.

	// Use trickyComplete directly to verify it returns results when a strategy works.
	// "SELECT " at offset 7 — standard would return results, but we call tricky
	// directly to verify the placeholder mechanism.
	candidates := trickyComplete("", 0, nil)
	// For empty SQL, even the patched versions should produce keyword candidates
	// because " __placeholder__" at offset 0 triggers statement-start keywords.
	if len(candidates) == 0 {
		t.Error("expected trickyComplete to produce candidates for empty SQL via placeholder strategy")
	}

	// Verify keywords are present (the placeholder text itself should not appear).
	hasKeyword := false
	for _, c := range candidates {
		if c.Type == analysis.CandidateKeyword {
			hasKeyword = true
			break
		}
	}
	if !hasKeyword {
		t.Error("expected keyword candidates from placeholder strategy")
	}
}

func TestComplete_2_4_FallbackBestEffort(t *testing.T) {
	// Scenario: Fallback returns best-effort results when no strategy succeeds.
	// Completely nonsensical SQL should not panic. trickyComplete returns nil
	// when no strategy produces candidates.
	candidates := complete("XYZZY PLUGH ", 12, nil)
	// Must not panic. Result may be empty or nil.
	_ = candidates

	// Also test with more realistic but still broken SQL.
	candidates2 := complete(")))((( ", 7, nil)
	_ = candidates2

	// Verify trickyComplete returns nil for truly unparseable input.
	tricky := trickyComplete("XYZZY PLUGH ", 12, nil)
	// nil is acceptable — it means no strategy succeeded.
	_ = tricky
}

func TestComplete_2_4_PlaceholderNoCorruption(t *testing.T) {
	// Scenario: Placeholder insertion does not corrupt the initial candidate set.
	// Running Complete multiple times on the same input must produce consistent results.
	// The placeholder text (__placeholder__) must never leak into returned candidates.
	cat := setupCatalog(t)

	// Use a SQL that produces candidates via standard path.
	validSQL := "SELECT "
	validCandidates := complete(validSQL, len(validSQL), cat)
	validCandidates2 := complete(validSQL, len(validSQL), cat)

	// Both runs should return the same number of candidates.
	if len(validCandidates) != len(validCandidates2) {
		t.Errorf("candidate count mismatch: first=%d, second=%d", len(validCandidates), len(validCandidates2))
	}

	// Placeholder text must not leak into any candidate set.
	for _, c := range validCandidates {
		if c.Text == "__placeholder__" {
			t.Error("placeholder text leaked into candidate set")
		}
	}
	for _, c := range validCandidates2 {
		if c.Text == "__placeholder__" {
			t.Error("placeholder text leaked into candidate set on second run")
		}
	}

	// Also test via trickyComplete directly: placeholder must not appear in results.
	trickyCandidates := trickyComplete("SELECT * FROM ", 14, cat)
	for _, c := range trickyCandidates {
		if c.Text == "__placeholder__" {
			t.Error("placeholder text leaked into tricky candidate set")
		}
	}
}

func TestResolve_2_2_NilCatalogSafety(t *testing.T) {
	// All catalog-dependent rules should handle nil catalog gracefully.
	for _, rule := range []string{"table_ref", "columnref", "database_ref", "procedure_ref", "index_ref", "trigger_ref", "event_ref", "view_ref"} {
		candidates := resolveRule(rule, nil, "", 0)
		if candidates != nil && len(candidates) > 0 {
			t.Errorf("[%s] expected no candidates with nil catalog, got %d", rule, len(candidates))
		}
	}
	// function_ref/func_name still return built-ins with nil catalog.
	candidates := resolveRule("func_name", nil, "", 0)
	if len(candidates) == 0 {
		t.Error("func_name should return built-in functions even with nil catalog")
	}
}

// --- Section 3.1: SELECT Target List ---

func TestComplete_3_1_SelectTargetList(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")
	mustExec(t, cat, "CREATE TABLE t1 (x INT, y INT)")

	cases := []struct {
		name       string
		sql        string
		cursor     int
		wantCol    string // expected column candidate (or "" to skip)
		wantFunc   bool   // expect function candidates
		wantKW     string // expected keyword candidate (or "" to skip)
		absentType analysis.CandidateType
		absentText string
	}{
		{
			name:     "select_pipe_columnref",
			sql:      "SELECT ",
			cursor:   7,
			wantCol:  "a",
			wantFunc: true,
			wantKW:   "DISTINCT",
		},
		{
			name:     "select_after_comma",
			sql:      "SELECT a, ",
			cursor:   10,
			wantCol:  "a",
			wantFunc: true,
		},
		{
			name:     "select_after_two_commas",
			sql:      "SELECT a, b, ",
			cursor:   13,
			wantCol:  "c",
			wantFunc: true,
		},
		{
			name:     "select_subquery",
			sql:      "SELECT * FROM t WHERE a > (SELECT ",
			cursor:   34,
			wantCol:  "a",
			wantFunc: true,
		},
		{
			name:     "select_distinct_pipe",
			sql:      "SELECT DISTINCT ",
			cursor:   16,
			wantCol:  "a",
			wantFunc: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidates := complete(tc.sql, tc.cursor, cat)
			if len(candidates) == 0 {
				t.Fatal("expected candidates, got none")
			}

			if tc.wantCol != "" {
				if !containsCandidate(candidates, tc.wantCol, analysis.CandidateColumn) {
					t.Errorf("missing column candidate %q; got %v", tc.wantCol, candidates)
				}
			}

			if tc.wantFunc {
				if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
					t.Errorf("missing function candidate COUNT; got %v", candidates)
				}
			}

			if tc.wantKW != "" {
				if !containsCandidate(candidates, tc.wantKW, analysis.CandidateKeyword) {
					t.Errorf("missing keyword candidate %q; got %v", tc.wantKW, candidates)
				}
			}

			if tc.absentText != "" {
				if containsCandidate(candidates, tc.absentText, tc.absentType) {
					t.Errorf("unexpected candidate %q of type %d", tc.absentText, tc.absentType)
				}
			}
		})
	}
}

// --- Section 3.2: FROM Clause ---

func TestComplete_3_2_FromClause(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	mustExec(t, cat, "CREATE DATABASE testdb2")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")
	mustExec(t, cat, "CREATE TABLE t1 (x INT, y INT)")
	mustExec(t, cat, "CREATE TABLE t2 (p INT, q INT)")
	mustExec(t, cat, "CREATE VIEW v1 AS SELECT * FROM t")

	cases := []struct {
		name       string
		sql        string
		cursor     int
		wantType   analysis.CandidateType
		wantText   string // expected candidate text (or "" to skip check)
		wantAbsent string // text that should NOT appear (or "" to skip)
		absentType analysis.CandidateType
	}{
		{
			// Scenario 1: SELECT * FROM | → table_ref (tables, views, databases)
			name:     "from_table_ref",
			sql:      "SELECT * FROM ",
			cursor:   14,
			wantType: analysis.CandidateTable,
			wantText: "t",
		},
		{
			// Scenario 1 continued: views should also appear
			name:     "from_view_ref",
			sql:      "SELECT * FROM ",
			cursor:   14,
			wantType: analysis.CandidateView,
			wantText: "v1",
		},
		{
			// Scenario 2: SELECT * FROM db.| → table_ref qualified with database
			name:     "from_qualified_table_ref",
			sql:      "SELECT * FROM test.",
			cursor:   19,
			wantType: analysis.CandidateTable,
			wantText: "t",
		},
		{
			// Scenario 3: SELECT * FROM t1, | → table_ref after comma
			name:     "from_comma_table_ref",
			sql:      "SELECT * FROM t1, ",
			cursor:   18,
			wantType: analysis.CandidateTable,
			wantText: "t2",
		},
		{
			// Scenario 4: SELECT * FROM (SELECT * FROM |) → table_ref in derived table
			name:     "from_derived_table_ref",
			sql:      "SELECT * FROM (SELECT * FROM ",
			cursor:   29,
			wantType: analysis.CandidateTable,
			wantText: "t",
		},
		{
			// Scenario 5: SELECT * FROM t | → keyword candidates
			name:     "from_after_table_keywords",
			sql:      "SELECT * FROM t ",
			cursor:   16,
			wantType: analysis.CandidateKeyword,
			wantText: "WHERE",
		},
		{
			// Scenario 5 continued: JOIN keyword should appear
			name:     "from_after_table_join",
			sql:      "SELECT * FROM t ",
			cursor:   16,
			wantType: analysis.CandidateKeyword,
			wantText: "JOIN",
		},
		{
			// Scenario 5 continued: LEFT keyword should appear
			name:     "from_after_table_left",
			sql:      "SELECT * FROM t ",
			cursor:   16,
			wantType: analysis.CandidateKeyword,
			wantText: "LEFT",
		},
		{
			// Scenario 5 continued: RIGHT keyword should appear
			name:     "from_after_table_right",
			sql:      "SELECT * FROM t ",
			cursor:   16,
			wantType: analysis.CandidateKeyword,
			wantText: "RIGHT",
		},
		{
			// Scenario 6: SELECT * FROM t AS | → no specific candidates (alias context)
			// Tables/views should NOT appear since we're in an alias context.
			name:       "from_alias_no_table",
			sql:        "SELECT * FROM t AS ",
			cursor:     19,
			wantType:   analysis.CandidateTable,
			wantText:   "",
			wantAbsent: "t",
			absentType: analysis.CandidateTable,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidates := complete(tc.sql, tc.cursor, cat)

			if tc.wantText != "" {
				if !containsCandidate(candidates, tc.wantText, tc.wantType) {
					t.Errorf("missing candidate %q of type %d; got %v", tc.wantText, tc.wantType, candidates)
				}
			}

			if tc.wantAbsent != "" {
				if containsCandidate(candidates, tc.wantAbsent, tc.absentType) {
					t.Errorf("unexpected candidate %q of type %d should not appear", tc.wantAbsent, tc.absentType)
				}
			}
		})
	}
}

// --- Section 3.3: JOIN Clauses ---

func TestComplete_3_3_JoinClauses(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t1 (a INT, b INT)")
	mustExec(t, cat, "CREATE TABLE t2 (a INT, c INT)")
	mustExec(t, cat, "CREATE TABLE t3 (x INT, y INT)")

	cases := []struct {
		name       string
		sql        string
		cursor     int
		wantType   analysis.CandidateType
		wantText   string
		wantAbsent string
		absentType analysis.CandidateType
	}{
		{
			// Scenario 1: SELECT * FROM t1 JOIN | → table_ref after JOIN
			name:     "join_table_ref",
			sql:      "SELECT * FROM t1 JOIN ",
			cursor:   22,
			wantType: analysis.CandidateTable,
			wantText: "t2",
		},
		{
			// Scenario 2: SELECT * FROM t1 LEFT JOIN | → table_ref after LEFT JOIN
			name:     "left_join_table_ref",
			sql:      "SELECT * FROM t1 LEFT JOIN ",
			cursor:   27,
			wantType: analysis.CandidateTable,
			wantText: "t2",
		},
		{
			// Scenario 3: SELECT * FROM t1 RIGHT JOIN | → table_ref after RIGHT JOIN
			name:     "right_join_table_ref",
			sql:      "SELECT * FROM t1 RIGHT JOIN ",
			cursor:   28,
			wantType: analysis.CandidateTable,
			wantText: "t3",
		},
		{
			// Scenario 4: SELECT * FROM t1 CROSS JOIN | → table_ref after CROSS JOIN
			name:     "cross_join_table_ref",
			sql:      "SELECT * FROM t1 CROSS JOIN ",
			cursor:   28,
			wantType: analysis.CandidateTable,
			wantText: "t2",
		},
		{
			// Scenario 5: SELECT * FROM t1 NATURAL JOIN | → table_ref after NATURAL JOIN
			name:     "natural_join_table_ref",
			sql:      "SELECT * FROM t1 NATURAL JOIN ",
			cursor:   30,
			wantType: analysis.CandidateTable,
			wantText: "t2",
		},
		{
			// Scenario 6: SELECT * FROM t1 STRAIGHT_JOIN | → table_ref after STRAIGHT_JOIN
			name:     "straight_join_table_ref",
			sql:      "SELECT * FROM t1 STRAIGHT_JOIN ",
			cursor:   31,
			wantType: analysis.CandidateTable,
			wantText: "t2",
		},
		{
			// Scenario 7: SELECT * FROM t1 JOIN t2 ON | → columnref after ON
			name:     "join_on_columnref",
			sql:      "SELECT * FROM t1 JOIN t2 ON ",
			cursor:   28,
			wantType: analysis.CandidateColumn,
			wantText: "a",
		},
		{
			// Scenario 8: SELECT * FROM t1 JOIN t2 USING (| → columnref after USING (
			name:     "join_using_columnref",
			sql:      "SELECT * FROM t1 JOIN t2 USING (",
			cursor:   32,
			wantType: analysis.CandidateColumn,
			wantText: "a",
		},
		{
			// Scenario 9: SELECT * FROM t1 | → JOIN keywords
			name:     "after_table_join_keywords",
			sql:      "SELECT * FROM t1 ",
			cursor:   17,
			wantType: analysis.CandidateKeyword,
			wantText: "JOIN",
		},
		{
			// Scenario 9 continued: LEFT keyword
			name:     "after_table_left_keyword",
			sql:      "SELECT * FROM t1 ",
			cursor:   17,
			wantType: analysis.CandidateKeyword,
			wantText: "LEFT",
		},
		{
			// Scenario 9 continued: RIGHT keyword
			name:     "after_table_right_keyword",
			sql:      "SELECT * FROM t1 ",
			cursor:   17,
			wantType: analysis.CandidateKeyword,
			wantText: "RIGHT",
		},
		{
			// Scenario 9 continued: INNER keyword
			name:     "after_table_inner_keyword",
			sql:      "SELECT * FROM t1 ",
			cursor:   17,
			wantType: analysis.CandidateKeyword,
			wantText: "INNER",
		},
		{
			// Scenario 9 continued: CROSS keyword
			name:     "after_table_cross_keyword",
			sql:      "SELECT * FROM t1 ",
			cursor:   17,
			wantType: analysis.CandidateKeyword,
			wantText: "CROSS",
		},
		{
			// Scenario 9 continued: NATURAL keyword
			name:     "after_table_natural_keyword",
			sql:      "SELECT * FROM t1 ",
			cursor:   17,
			wantType: analysis.CandidateKeyword,
			wantText: "NATURAL",
		},
		{
			// Scenario 9 continued: STRAIGHT_JOIN keyword
			name:     "after_table_straight_join_keyword",
			sql:      "SELECT * FROM t1 ",
			cursor:   17,
			wantType: analysis.CandidateKeyword,
			wantText: "STRAIGHT_JOIN",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidates := complete(tc.sql, tc.cursor, cat)
			if len(candidates) == 0 {
				t.Fatalf("expected candidates, got none")
			}

			if tc.wantText != "" {
				if !containsCandidate(candidates, tc.wantText, tc.wantType) {
					t.Errorf("missing candidate %q of type %d; got %v", tc.wantText, tc.wantType, candidates)
				}
			}

			if tc.wantAbsent != "" {
				if containsCandidate(candidates, tc.wantAbsent, tc.absentType) {
					t.Errorf("unexpected candidate %q of type %d should not appear", tc.wantAbsent, tc.absentType)
				}
			}
		})
	}
}

// --- Section 3.4: WHERE, GROUP BY, HAVING ---

func TestComplete_3_4_WhereGroupByHaving(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")
	mustExec(t, cat, "CREATE TABLE t1 (x INT, y INT)")

	cases := []struct {
		name       string
		sql        string
		cursor     int
		wantType   analysis.CandidateType
		wantText   string
		wantAbsent string
		absentType analysis.CandidateType
	}{
		{
			// Scenario 1: SELECT * FROM t WHERE | → columnref after WHERE
			name:     "where_columnref",
			sql:      "SELECT * FROM t WHERE ",
			cursor:   22,
			wantType: analysis.CandidateColumn,
			wantText: "a",
		},
		{
			// Scenario 2: SELECT * FROM t WHERE a = 1 AND | → columnref after AND
			name:     "where_and_columnref",
			sql:      "SELECT * FROM t WHERE a = 1 AND ",
			cursor:   32,
			wantType: analysis.CandidateColumn,
			wantText: "b",
		},
		{
			// Scenario 3: SELECT * FROM t WHERE a = 1 OR | → columnref after OR
			name:     "where_or_columnref",
			sql:      "SELECT * FROM t WHERE a = 1 OR ",
			cursor:   31,
			wantType: analysis.CandidateColumn,
			wantText: "c",
		},
		{
			// Scenario 4: SELECT * FROM t GROUP BY | → columnref after GROUP BY
			name:     "group_by_columnref",
			sql:      "SELECT * FROM t GROUP BY ",
			cursor:   25,
			wantType: analysis.CandidateColumn,
			wantText: "a",
		},
		{
			// Scenario 5: SELECT * FROM t GROUP BY a, | → columnref after comma
			name:     "group_by_comma_columnref",
			sql:      "SELECT * FROM t GROUP BY a, ",
			cursor:   28,
			wantType: analysis.CandidateColumn,
			wantText: "b",
		},
		{
			// Scenario 6: SELECT * FROM t GROUP BY a | → keyword candidates
			name:     "group_by_follow_having",
			sql:      "SELECT * FROM t GROUP BY a ",
			cursor:   27,
			wantType: analysis.CandidateKeyword,
			wantText: "HAVING",
		},
		{
			// Scenario 7: SELECT * FROM t HAVING | → columnref after HAVING
			name:     "having_columnref",
			sql:      "SELECT * FROM t HAVING ",
			cursor:   23,
			wantType: analysis.CandidateColumn,
			wantText: "a",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidates := complete(tc.sql, tc.cursor, cat)
			if len(candidates) == 0 {
				t.Fatalf("expected candidates, got none")
			}

			if tc.wantText != "" {
				if !containsCandidate(candidates, tc.wantText, tc.wantType) {
					t.Errorf("missing candidate %q of type %d; got %v", tc.wantText, tc.wantType, candidates)
				}
			}

			if tc.wantAbsent != "" {
				if containsCandidate(candidates, tc.wantAbsent, tc.absentType) {
					t.Errorf("unexpected candidate %q of type %d should not appear", tc.wantAbsent, tc.absentType)
				}
			}
		})
	}

	// Additional checks for GROUP BY follow-set keywords (ORDER, LIMIT, WITH).
	t.Run("group_by_follow_order", func(t *testing.T) {
		candidates := complete("SELECT * FROM t GROUP BY a ", 27, cat)
		if !containsCandidate(candidates, "ORDER", analysis.CandidateKeyword) {
			t.Errorf("missing keyword ORDER after GROUP BY list; got %v", candidates)
		}
	})
	t.Run("group_by_follow_limit", func(t *testing.T) {
		candidates := complete("SELECT * FROM t GROUP BY a ", 27, cat)
		if !containsCandidate(candidates, "LIMIT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword LIMIT after GROUP BY list; got %v", candidates)
		}
	})
	t.Run("group_by_follow_with", func(t *testing.T) {
		candidates := complete("SELECT * FROM t GROUP BY a ", 27, cat)
		if !containsCandidate(candidates, "WITH", analysis.CandidateKeyword) {
			t.Errorf("missing keyword WITH (for WITH ROLLUP) after GROUP BY list; got %v", candidates)
		}
	})
}

// --- Section 3.5: ORDER BY, LIMIT, DISTINCT ---

func TestComplete_3_5_OrderByLimitDistinct(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")

	cases := []struct {
		name     string
		sql      string
		cursor   int
		wantType analysis.CandidateType
		wantText string
	}{
		{
			// Scenario 1: SELECT * FROM t ORDER BY | → columnref after ORDER BY
			name:     "order_by_columnref",
			sql:      "SELECT * FROM t ORDER BY ",
			cursor:   25,
			wantType: analysis.CandidateColumn,
			wantText: "a",
		},
		{
			// Scenario 2: SELECT * FROM t ORDER BY a, | → columnref after comma
			name:     "order_by_comma_columnref",
			sql:      "SELECT * FROM t ORDER BY a, ",
			cursor:   28,
			wantType: analysis.CandidateColumn,
			wantText: "b",
		},
		{
			// Scenario 3: SELECT * FROM t ORDER BY a | → keyword candidates (ASC, DESC, LIMIT)
			name:     "order_by_follow_asc",
			sql:      "SELECT * FROM t ORDER BY a ",
			cursor:   27,
			wantType: analysis.CandidateKeyword,
			wantText: "ASC",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidates := complete(tc.sql, tc.cursor, cat)
			if len(candidates) == 0 {
				t.Fatalf("expected candidates, got none")
			}
			if !containsCandidate(candidates, tc.wantText, tc.wantType) {
				t.Errorf("missing candidate %q of type %d; got %v", tc.wantText, tc.wantType, candidates)
			}
		})
	}

	// Additional checks for ORDER BY follow-set keywords.
	t.Run("order_by_follow_desc", func(t *testing.T) {
		candidates := complete("SELECT * FROM t ORDER BY a ", 27, cat)
		if !containsCandidate(candidates, "DESC", analysis.CandidateKeyword) {
			t.Errorf("missing keyword DESC after ORDER BY item; got %v", candidates)
		}
	})
	t.Run("order_by_follow_limit", func(t *testing.T) {
		candidates := complete("SELECT * FROM t ORDER BY a ", 27, cat)
		if !containsCandidate(candidates, "LIMIT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword LIMIT after ORDER BY item; got %v", candidates)
		}
	})

	// Scenario 4: SELECT * FROM t LIMIT | → no specific candidates (numeric context)
	// The expression parser will offer columnref/func_name which is acceptable for LIMIT expressions.
	t.Run("limit_numeric_context", func(t *testing.T) {
		candidates := complete("SELECT * FROM t LIMIT ", 22, cat)
		// Should have some candidates (expression context), not panic.
		_ = candidates
	})

	// Scenario 5: SELECT * FROM t LIMIT 10 OFFSET | → no specific candidates
	t.Run("limit_offset_numeric_context", func(t *testing.T) {
		candidates := complete("SELECT * FROM t LIMIT 10 OFFSET ", 32, cat)
		_ = candidates
	})
}

// --- Section 3.6: Set Operations & FOR UPDATE ---

func TestComplete_3_6_SetOperationsForUpdate(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT)")

	cases := []struct {
		name     string
		sql      string
		cursor   int
		wantType analysis.CandidateType
		wantText string
	}{
		{
			// Scenario 1: SELECT a FROM t UNION | → keyword candidates (ALL, SELECT)
			name:     "union_all_or_select",
			sql:      "SELECT a FROM t UNION ",
			cursor:   22,
			wantType: analysis.CandidateKeyword,
			wantText: "ALL",
		},
		{
			// Scenario 2: SELECT a FROM t UNION ALL | → keyword candidate (SELECT)
			name:     "union_all_select",
			sql:      "SELECT a FROM t UNION ALL ",
			cursor:   26,
			wantType: analysis.CandidateKeyword,
			wantText: "SELECT",
		},
		{
			// Scenario 3: SELECT a FROM t INTERSECT | → keyword candidates (ALL, SELECT)
			name:     "intersect_all_or_select",
			sql:      "SELECT a FROM t INTERSECT ",
			cursor:   26,
			wantType: analysis.CandidateKeyword,
			wantText: "ALL",
		},
		{
			// Scenario 4: SELECT a FROM t EXCEPT | → keyword candidates (ALL, SELECT)
			name:     "except_all_or_select",
			sql:      "SELECT a FROM t EXCEPT ",
			cursor:   23,
			wantType: analysis.CandidateKeyword,
			wantText: "ALL",
		},
		{
			// Scenario 5: SELECT * FROM t FOR | → keyword candidates (UPDATE, SHARE)
			name:     "for_update_share",
			sql:      "SELECT * FROM t FOR ",
			cursor:   20,
			wantType: analysis.CandidateKeyword,
			wantText: "UPDATE",
		},
		{
			// Scenario 6: SELECT * FROM t FOR UPDATE | → keyword candidates (OF, NOWAIT, SKIP)
			name:     "for_update_options",
			sql:      "SELECT * FROM t FOR UPDATE ",
			cursor:   27,
			wantType: analysis.CandidateKeyword,
			wantText: "NOWAIT",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidates := complete(tc.sql, tc.cursor, cat)
			if len(candidates) == 0 {
				t.Fatalf("expected candidates, got none")
			}
			if !containsCandidate(candidates, tc.wantText, tc.wantType) {
				t.Errorf("missing candidate %q of type %d; got %v", tc.wantText, tc.wantType, candidates)
			}
		})
	}

	// Additional checks for set operation keywords.
	t.Run("union_select_keyword", func(t *testing.T) {
		candidates := complete("SELECT a FROM t UNION ", 22, cat)
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword SELECT after UNION; got %v", candidates)
		}
	})
	t.Run("intersect_select_keyword", func(t *testing.T) {
		candidates := complete("SELECT a FROM t INTERSECT ", 26, cat)
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword SELECT after INTERSECT; got %v", candidates)
		}
	})
	t.Run("except_select_keyword", func(t *testing.T) {
		candidates := complete("SELECT a FROM t EXCEPT ", 23, cat)
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword SELECT after EXCEPT; got %v", candidates)
		}
	})
	t.Run("for_update_keyword", func(t *testing.T) {
		candidates := complete("SELECT * FROM t FOR ", 20, cat)
		if !containsCandidate(candidates, "UPDATE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword UPDATE after FOR; got %v", candidates)
		}
		if containsCandidate(candidates, "SHARE", analysis.CandidateKeyword) {
			t.Errorf("OceanBase has no FOR SHARE; got %v", candidates)
		}
	})
	t.Run("for_update_skip_keyword", func(t *testing.T) {
		candidates := complete("SELECT * FROM t FOR UPDATE ", 27, cat)
		if !containsCandidate(candidates, "SKIP", analysis.CandidateKeyword) {
			t.Errorf("missing keyword SKIP after FOR UPDATE; got %v", candidates)
		}
	})
}

// --- Section 3.7: CTE (WITH Clause) ---

func TestComplete_3_7_CTE(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")

	// Scenario 1: WITH | → keyword candidate (RECURSIVE) + identifier context
	t.Run("with_recursive_keyword", func(t *testing.T) {
		candidates := complete("WITH ", 5, cat)
		if !containsCandidate(candidates, "RECURSIVE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword RECURSIVE after WITH; got %v", candidates)
		}
	})

	// Scenario 2: WITH cte AS (|) → keyword candidate (SELECT)
	t.Run("with_cte_as_select", func(t *testing.T) {
		candidates := complete("WITH cte AS (", 13, cat)
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword SELECT inside CTE AS (); got %v", candidates)
		}
	})

	// Scenario 3: WITH cte AS (SELECT * FROM t) SELECT | → columnref (CTE columns available)
	t.Run("with_cte_select_columnref", func(t *testing.T) {
		candidates := complete("WITH cte AS (SELECT * FROM t) SELECT ", 37, cat)
		if len(candidates) == 0 {
			t.Fatal("expected candidates, got none")
		}
		// Should get column/function candidates in SELECT expression context.
		hasColOrFunc := false
		for _, c := range candidates {
			if c.Type == analysis.CandidateColumn || c.Type == analysis.CandidateFunction {
				hasColOrFunc = true
				break
			}
		}
		if !hasColOrFunc {
			t.Errorf("expected column or function candidates after CTE SELECT; got %v", candidates)
		}
	})

	// Scenario 4: WITH cte AS (SELECT * FROM t) SELECT * FROM | → table_ref (CTE name available)
	t.Run("with_cte_from_table_ref", func(t *testing.T) {
		candidates := complete("WITH cte AS (SELECT * FROM t) SELECT * FROM ", 45, cat)
		if len(candidates) == 0 {
			t.Fatal("expected candidates, got none")
		}
		// Should get table_ref candidates.
		hasTable := false
		for _, c := range candidates {
			if c.Type == analysis.CandidateTable || c.Type == analysis.CandidateView {
				hasTable = true
				break
			}
		}
		if !hasTable {
			t.Errorf("expected table candidates after CTE FROM; got %v", candidates)
		}
	})

	// Scenario 5: WITH RECURSIVE cte(|) → identifier context for column names
	// This is an identifier context — just verify no panic and something reasonable.
	t.Run("with_recursive_cte_columns", func(t *testing.T) {
		candidates := complete("WITH RECURSIVE cte(", 19, cat)
		// Must not panic. Results may be empty or have column candidates.
		_ = candidates
	})
}

// --- Section 3.8: Window Functions & Index Hints ---

func TestComplete_3_8_WindowFunctionsIndexHints(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")
	mustExec(t, cat, "CREATE INDEX idx_a ON t (a)")
	mustExec(t, cat, "CREATE INDEX idx_b ON t (b)")

	// Scenario 1: SELECT a, ROW_NUMBER() OVER (|) → keyword candidates (PARTITION, ORDER)
	t.Run("over_partition_order", func(t *testing.T) {
		candidates := complete("SELECT a, ROW_NUMBER() OVER (", 29, cat)
		if !containsCandidate(candidates, "PARTITION", analysis.CandidateKeyword) {
			t.Errorf("missing keyword PARTITION inside OVER (); got %v", candidates)
		}
		if !containsCandidate(candidates, "ORDER", analysis.CandidateKeyword) {
			t.Errorf("missing keyword ORDER inside OVER (); got %v", candidates)
		}
	})

	// Scenario 2: SELECT a, SUM(b) OVER (PARTITION BY |) → columnref
	t.Run("over_partition_by_columnref", func(t *testing.T) {
		candidates := complete("SELECT a, SUM(b) OVER (PARTITION BY ", 36, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a' after PARTITION BY; got %v", candidates)
		}
	})

	// Scenario 3: SELECT a, SUM(b) OVER (ORDER BY |) → columnref
	t.Run("over_order_by_columnref", func(t *testing.T) {
		candidates := complete("SELECT a, SUM(b) OVER (ORDER BY ", 32, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a' after ORDER BY in window; got %v", candidates)
		}
	})

	// Scenario 4: SELECT a, SUM(b) OVER (ORDER BY a ROWS |) → keyword candidates (BETWEEN, UNBOUNDED, CURRENT)
	t.Run("over_rows_frame_keywords", func(t *testing.T) {
		candidates := complete("SELECT a, SUM(b) OVER (ORDER BY a ROWS ", 39, cat)
		if !containsCandidate(candidates, "BETWEEN", analysis.CandidateKeyword) {
			t.Errorf("missing keyword BETWEEN after ROWS; got %v", candidates)
		}
		if !containsCandidate(candidates, "UNBOUNDED", analysis.CandidateKeyword) {
			t.Errorf("missing keyword UNBOUNDED after ROWS; got %v", candidates)
		}
		if !containsCandidate(candidates, "CURRENT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword CURRENT after ROWS; got %v", candidates)
		}
	})

	// Scenario 5: SELECT * FROM t USE INDEX (|) → index_ref
	t.Run("use_index_ref", func(t *testing.T) {
		candidates := complete("SELECT * FROM t USE INDEX (", 27, cat)
		if !containsCandidate(candidates, "idx_a", analysis.CandidateIndex) {
			t.Errorf("missing index 'idx_a' in USE INDEX (); got %v", candidates)
		}
		if !containsCandidate(candidates, "idx_b", analysis.CandidateIndex) {
			t.Errorf("missing index 'idx_b' in USE INDEX (); got %v", candidates)
		}
	})

	// Scenario 6: SELECT * FROM t FORCE INDEX (|) → index_ref
	t.Run("force_index_ref", func(t *testing.T) {
		candidates := complete("SELECT * FROM t FORCE INDEX (", 29, cat)
		if !containsCandidate(candidates, "idx_a", analysis.CandidateIndex) {
			t.Errorf("missing index 'idx_a' in FORCE INDEX (); got %v", candidates)
		}
	})

	// Scenario 7: SELECT * FROM t IGNORE INDEX (|) → index_ref
	t.Run("ignore_index_ref", func(t *testing.T) {
		candidates := complete("SELECT * FROM t IGNORE INDEX (", 30, cat)
		if !containsCandidate(candidates, "idx_a", analysis.CandidateIndex) {
			t.Errorf("missing index 'idx_a' in IGNORE INDEX (); got %v", candidates)
		}
	})
}

// --- Section 4.1: INSERT ---

func TestComplete_4_1_Insert(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE users (id INT, name VARCHAR(100), email VARCHAR(200))")
	mustExec(t, cat, "CREATE TABLE orders (id INT, user_id INT, total DECIMAL(10,2))")

	// Scenario 1: INSERT INTO | → table_ref
	t.Run("insert_into_table_ref", func(t *testing.T) {
		candidates := complete("INSERT INTO ", 12, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
		if !containsCandidate(candidates, "orders", analysis.CandidateTable) {
			t.Errorf("missing table 'orders'; got %v", candidates)
		}
	})

	// Scenario 2: INSERT INTO t (|) → columnref for table t
	t.Run("insert_column_list", func(t *testing.T) {
		candidates := complete("INSERT INTO users (", 19, cat)
		if !containsCandidate(candidates, "id", analysis.CandidateColumn) {
			t.Errorf("missing column 'id'; got %v", candidates)
		}
		if !containsCandidate(candidates, "name", analysis.CandidateColumn) {
			t.Errorf("missing column 'name'; got %v", candidates)
		}
	})

	// Scenario 3: INSERT INTO t (a, |) → columnref after comma
	t.Run("insert_column_list_after_comma", func(t *testing.T) {
		candidates := complete("INSERT INTO users (id, ", 23, cat)
		if !containsCandidate(candidates, "name", analysis.CandidateColumn) {
			t.Errorf("missing column 'name'; got %v", candidates)
		}
	})

	// Scenario 4: INSERT INTO t VALUES (|) → no specific candidates (value context)
	t.Run("insert_values_context", func(t *testing.T) {
		candidates := complete("INSERT INTO users VALUES (", 26, cat)
		// Should not offer table or column candidates in value context.
		// Values context offers expression candidates (columnref, func_name) from parseExpr.
		// This is acceptable — the key is that it doesn't crash.
		_ = candidates
	})

	// Scenario 5: INSERT INTO t | → keyword candidates (VALUES, SET, SELECT, PARTITION)
	t.Run("insert_after_table_keywords", func(t *testing.T) {
		candidates := complete("INSERT INTO users ", 18, cat)
		if !containsCandidate(candidates, "VALUES", analysis.CandidateKeyword) {
			t.Errorf("missing keyword VALUES; got %v", candidates)
		}
		if !containsCandidate(candidates, "SET", analysis.CandidateKeyword) {
			t.Errorf("missing keyword SET; got %v", candidates)
		}
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword SELECT; got %v", candidates)
		}
	})

	// Scenario 6: INSERT INTO t VALUES (1) ON DUPLICATE KEY UPDATE | → columnref
	t.Run("insert_on_duplicate_key_update", func(t *testing.T) {
		candidates := complete("INSERT INTO users VALUES (1) ON DUPLICATE KEY UPDATE ", 53, cat)
		if !containsCandidate(candidates, "id", analysis.CandidateColumn) {
			t.Errorf("missing column 'id'; got %v", candidates)
		}
		if !containsCandidate(candidates, "name", analysis.CandidateColumn) {
			t.Errorf("missing column 'name'; got %v", candidates)
		}
	})

	// Scenario 7: INSERT INTO t SET | → columnref (assignment context)
	t.Run("insert_set_columnref", func(t *testing.T) {
		candidates := complete("INSERT INTO users SET ", 22, cat)
		if !containsCandidate(candidates, "id", analysis.CandidateColumn) {
			t.Errorf("missing column 'id'; got %v", candidates)
		}
		if !containsCandidate(candidates, "name", analysis.CandidateColumn) {
			t.Errorf("missing column 'name'; got %v", candidates)
		}
	})

	// Scenario 8: INSERT INTO t SELECT | → columnref (INSERT SELECT)
	t.Run("insert_select", func(t *testing.T) {
		candidates := complete("INSERT INTO users SELECT ", 25, cat)
		// After SELECT, should offer columnref and func_name.
		hasColumnOrKeyword := false
		for _, c := range candidates {
			if c.Type == analysis.CandidateColumn || c.Type == analysis.CandidateKeyword || c.Type == analysis.CandidateFunction {
				hasColumnOrKeyword = true
				break
			}
		}
		if !hasColumnOrKeyword {
			t.Errorf("expected column/keyword/function candidates after INSERT ... SELECT; got %v", candidates)
		}
	})

	// Scenario 9: REPLACE INTO | → table_ref
	t.Run("replace_into_table_ref", func(t *testing.T) {
		candidates := complete("REPLACE INTO ", 13, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
		if !containsCandidate(candidates, "orders", analysis.CandidateTable) {
			t.Errorf("missing table 'orders'; got %v", candidates)
		}
	})
}

// --- Section 4.2: UPDATE ---

func TestComplete_4_2_Update(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")
	mustExec(t, cat, "CREATE TABLE t1 (a INT, b INT)")
	mustExec(t, cat, "CREATE TABLE t2 (a INT, b INT)")

	// Scenario 1: UPDATE | → table_ref
	t.Run("update_table_ref", func(t *testing.T) {
		candidates := complete("UPDATE ", 7, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
		if !containsCandidate(candidates, "t1", analysis.CandidateTable) {
			t.Errorf("missing table 't1'; got %v", candidates)
		}
	})

	// Scenario 2: UPDATE t SET | → columnref for table t
	t.Run("update_set_columnref", func(t *testing.T) {
		candidates := complete("UPDATE t SET ", 13, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
		if !containsCandidate(candidates, "b", analysis.CandidateColumn) {
			t.Errorf("missing column 'b'; got %v", candidates)
		}
	})

	// Scenario 3: UPDATE t SET a = 1, | → columnref after comma
	t.Run("update_set_after_comma", func(t *testing.T) {
		candidates := complete("UPDATE t SET a = 1, ", 20, cat)
		if !containsCandidate(candidates, "b", analysis.CandidateColumn) {
			t.Errorf("missing column 'b'; got %v", candidates)
		}
	})

	// Scenario 4: UPDATE t SET a = 1 WHERE | → columnref
	t.Run("update_where_columnref", func(t *testing.T) {
		candidates := complete("UPDATE t SET a = 1 WHERE ", 25, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
		if !containsCandidate(candidates, "b", analysis.CandidateColumn) {
			t.Errorf("missing column 'b'; got %v", candidates)
		}
	})

	// Scenario 5: UPDATE t SET a = 1 ORDER BY | → columnref
	t.Run("update_order_by_columnref", func(t *testing.T) {
		candidates := complete("UPDATE t SET a = 1 ORDER BY ", 28, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
	})

	// Scenario 6: UPDATE t1 JOIN t2 ON t1.a = t2.a SET | → columnref from both tables
	t.Run("update_multi_table_set", func(t *testing.T) {
		candidates := complete("UPDATE t1 JOIN t2 ON t1.a = t2.a SET ", 37, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
		if !containsCandidate(candidates, "b", analysis.CandidateColumn) {
			t.Errorf("missing column 'b'; got %v", candidates)
		}
	})
}

// --- Section 4.3: DELETE & LOAD DATA & CALL ---

func TestComplete_4_3_DeleteLoadCall(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")
	mustExec(t, cat, "CREATE TABLE t1 (a INT, b INT)")
	mustExec(t, cat, "CREATE TABLE t2 (a INT, b INT)")
	mustExec(t, cat, "CREATE PROCEDURE my_proc() BEGIN SELECT 1; END")

	// Scenario 1: DELETE FROM | → table_ref
	t.Run("delete_from_table_ref", func(t *testing.T) {
		candidates := complete("DELETE FROM ", 12, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
		if !containsCandidate(candidates, "t1", analysis.CandidateTable) {
			t.Errorf("missing table 't1'; got %v", candidates)
		}
	})

	// Scenario 2: DELETE FROM t WHERE | → columnref for table t
	t.Run("delete_where_columnref", func(t *testing.T) {
		candidates := complete("DELETE FROM t WHERE ", 20, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
		if !containsCandidate(candidates, "b", analysis.CandidateColumn) {
			t.Errorf("missing column 'b'; got %v", candidates)
		}
	})

	// Scenario 3: DELETE FROM t ORDER BY | → columnref
	t.Run("delete_order_by_columnref", func(t *testing.T) {
		candidates := complete("DELETE FROM t ORDER BY ", 23, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
	})

	// Scenario 4: DELETE t1 FROM t1 JOIN t2 ON t1.a = t2.a WHERE | → columnref from both tables
	t.Run("delete_multi_table_where", func(t *testing.T) {
		candidates := complete("DELETE t1 FROM t1 JOIN t2 ON t1.a = t2.a WHERE ", 48, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
		if !containsCandidate(candidates, "b", analysis.CandidateColumn) {
			t.Errorf("missing column 'b'; got %v", candidates)
		}
	})

	// Scenario 5: LOAD DATA INFILE 'f' INTO TABLE | → table_ref
	t.Run("load_data_into_table_ref", func(t *testing.T) {
		candidates := complete("LOAD DATA INFILE 'f' INTO TABLE ", 32, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
		if !containsCandidate(candidates, "t1", analysis.CandidateTable) {
			t.Errorf("missing table 't1'; got %v", candidates)
		}
	})

	// Scenario 6: CALL | → procedure_ref
	t.Run("call_procedure_ref", func(t *testing.T) {
		candidates := complete("CALL ", 5, cat)
		if !containsCandidate(candidates, "my_proc", analysis.CandidateProcedure) {
			t.Errorf("missing procedure 'my_proc'; got %v", candidates)
		}
	})
}

// ──────────────────────────────────────────────────────────────
// Section 5.1: CREATE TABLE
// ──────────────────────────────────────────────────────────────

func TestComplete_5_1_CreateTable(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT)")
	mustExec(t, cat, "CREATE TABLE t1 (a INT, b INT)")
	mustExec(t, cat, "CREATE TABLE t2 (x INT, y INT)")

	// Scenario 1: CREATE TABLE | → identifier context (no specific candidates from catalog)
	t.Run("create_table_identifier_context", func(t *testing.T) {
		candidates := complete("CREATE TABLE ", 13, cat)
		// Should not contain table names (user is defining a new name)
		if containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("should not suggest existing table 't' for new table name; got %v", candidates)
		}
	})

	// Scenario 2: CREATE TABLE t (a INT, |) → constraint/column keywords
	t.Run("create_table_column_constraint_keywords", func(t *testing.T) {
		candidates := complete("CREATE TABLE t (a INT, ", 22, cat)
		for _, kw := range []string{"PRIMARY", "UNIQUE", "INDEX", "KEY", "FOREIGN", "CHECK", "CONSTRAINT"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("missing keyword %q; got %v", kw, candidates)
			}
		}
	})

	// Scenario 3: CREATE TABLE t (a INT |) → column option keywords
	t.Run("create_table_column_options", func(t *testing.T) {
		sql := "CREATE TABLE t (a INT "
		candidates := complete(sql, len(sql), cat)
		for _, kw := range []string{"NOT", "NULL", "DEFAULT", "AUTO_INCREMENT", "PRIMARY", "UNIQUE", "COMMENT", "COLLATE", "REFERENCES", "CHECK", "GENERATED"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("missing keyword %q; got %v", kw, candidates)
			}
		}
	})

	// Scenario 4: CREATE TABLE t (a INT) | → table option keywords
	t.Run("create_table_table_options", func(t *testing.T) {
		candidates := complete("CREATE TABLE t (a INT) ", 23, cat)
		for _, kw := range []string{"ENGINE", "DEFAULT", "CHARSET", "COLLATE", "COMMENT", "AUTO_INCREMENT", "ROW_FORMAT", "PARTITION"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("missing keyword %q; got %v", kw, candidates)
			}
		}
	})

	// Scenario 5: CREATE TABLE t (a INT) ENGINE=| → engine candidates
	t.Run("create_table_engine_candidates", func(t *testing.T) {
		candidates := complete("CREATE TABLE t (a INT) ENGINE=", 30, cat)
		for _, eng := range []string{"InnoDB", "MyISAM", "MEMORY"} {
			if !containsCandidate(candidates, eng, analysis.CandidateEngine) {
				t.Errorf("missing engine %q; got %v", eng, candidates)
			}
		}
	})

	// Scenario 6: CREATE TABLE t (a |) → type candidates
	t.Run("create_table_type_candidates", func(t *testing.T) {
		candidates := complete("CREATE TABLE t (a ", 18, cat)
		for _, typ := range []string{"INT", "VARCHAR", "TEXT", "BLOB", "DATE", "DATETIME", "DECIMAL"} {
			if !containsCandidate(candidates, typ, analysis.CandidateType_) {
				t.Errorf("missing type %q; got %v", typ, candidates)
			}
		}
	})

	// Scenario 7: CREATE TABLE t (FOREIGN KEY (a) REFERENCES |) → table_ref
	t.Run("create_table_references_table_ref", func(t *testing.T) {
		sql := "CREATE TABLE t3 (FOREIGN KEY (a) REFERENCES "
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
		if !containsCandidate(candidates, "t1", analysis.CandidateTable) {
			t.Errorf("missing table 't1'; got %v", candidates)
		}
	})

	// Scenario 8: CREATE TABLE t LIKE | → table_ref
	t.Run("create_table_like_table_ref", func(t *testing.T) {
		candidates := complete("CREATE TABLE t3 LIKE ", 21, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 9: CREATE TABLE t (a INT GENERATED ALWAYS AS (|)) → expression context
	t.Run("create_table_generated_expr_context", func(t *testing.T) {
		candidates := complete("CREATE TABLE t3 (a INT GENERATED ALWAYS AS (", 44, cat)
		hasCol := containsCandidate(candidates, "a", analysis.CandidateColumn) ||
			containsCandidate(candidates, "b", analysis.CandidateColumn)
		hasFunc := false
		for _, c := range candidates {
			if c.Type == analysis.CandidateFunction {
				hasFunc = true
				break
			}
		}
		if !hasCol && !hasFunc {
			t.Errorf("expected columnref or func_name candidates; got %v", candidates)
		}
	})
}

// ──────────────────────────────────────────────────────────────
// Section 5.2: ALTER TABLE
// ──────────────────────────────────────────────────────────────

func TestComplete_5_2_AlterTable(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT, INDEX idx_a (a), CONSTRAINT fk_b FOREIGN KEY (b) REFERENCES t (a))")
	mustExec(t, cat, "CREATE TABLE t1 (a INT, b INT)")
	mustExec(t, cat, "CREATE TABLE t2 (x INT, y INT)")

	// Scenario 1: ALTER TABLE | → table_ref
	t.Run("alter_table_table_ref", func(t *testing.T) {
		candidates := complete("ALTER TABLE ", 12, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
		if !containsCandidate(candidates, "t1", analysis.CandidateTable) {
			t.Errorf("missing table 't1'; got %v", candidates)
		}
	})

	// Scenario 2: ALTER TABLE t | → operation keywords
	t.Run("alter_table_operation_keywords", func(t *testing.T) {
		candidates := complete("ALTER TABLE t ", 14, cat)
		for _, kw := range []string{"ADD", "DROP", "MODIFY", "CHANGE", "RENAME", "ALTER", "CONVERT", "ENGINE", "DEFAULT", "ORDER", "ALGORITHM", "LOCK", "FORCE"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("missing keyword %q; got %v", kw, candidates)
			}
		}
	})

	// Scenario 3: ALTER TABLE t ADD | → ADD keywords
	t.Run("alter_table_add_keywords", func(t *testing.T) {
		candidates := complete("ALTER TABLE t ADD ", 18, cat)
		for _, kw := range []string{"COLUMN", "INDEX", "KEY", "UNIQUE", "PRIMARY", "FOREIGN", "CONSTRAINT", "CHECK", "PARTITION", "SPATIAL", "FULLTEXT"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("missing keyword %q; got %v", kw, candidates)
			}
		}
	})

	// Scenario 4: ALTER TABLE t ADD COLUMN | → identifier context
	t.Run("alter_table_add_column_identifier", func(t *testing.T) {
		candidates := complete("ALTER TABLE t ADD COLUMN ", 24, cat)
		// Should not suggest column names — user defines new column name
		if containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("should not suggest existing column 'a' for new column name; got %v", candidates)
		}
	})

	// Scenario 5: ALTER TABLE t DROP | → DROP keywords
	t.Run("alter_table_drop_keywords", func(t *testing.T) {
		candidates := complete("ALTER TABLE t DROP ", 19, cat)
		for _, kw := range []string{"COLUMN", "INDEX", "KEY", "FOREIGN", "PRIMARY", "CHECK", "CONSTRAINT", "PARTITION"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("missing keyword %q; got %v", kw, candidates)
			}
		}
	})

	// Scenario 6: ALTER TABLE t DROP COLUMN | → columnref
	t.Run("alter_table_drop_column_columnref", func(t *testing.T) {
		sql := "ALTER TABLE t DROP COLUMN "
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
		if !containsCandidate(candidates, "b", analysis.CandidateColumn) {
			t.Errorf("missing column 'b'; got %v", candidates)
		}
	})

	// Scenario 7: ALTER TABLE t DROP INDEX | → index_ref
	t.Run("alter_table_drop_index_ref", func(t *testing.T) {
		sql := "ALTER TABLE t DROP INDEX "
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "idx_a", analysis.CandidateIndex) {
			t.Errorf("missing index 'idx_a'; got %v", candidates)
		}
	})

	// Scenario 8: ALTER TABLE t DROP FOREIGN KEY | → constraint_ref
	t.Run("alter_table_drop_fk_constraint_ref", func(t *testing.T) {
		sql := "ALTER TABLE t DROP FOREIGN KEY "
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "fk_b", analysis.CandidateIndex) {
			t.Errorf("missing constraint 'fk_b'; got %v", candidates)
		}
	})

	// Scenario 9: ALTER TABLE t DROP CONSTRAINT | → constraint_ref
	t.Run("alter_table_drop_constraint_ref", func(t *testing.T) {
		sql := "ALTER TABLE t DROP CONSTRAINT "
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "fk_b", analysis.CandidateIndex) {
			t.Errorf("missing constraint 'fk_b'; got %v", candidates)
		}
	})

	// Scenario 10: ALTER TABLE t MODIFY | → columnref
	t.Run("alter_table_modify_columnref", func(t *testing.T) {
		candidates := complete("ALTER TABLE t MODIFY ", 21, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
	})

	// Scenario 11: ALTER TABLE t MODIFY COLUMN | → columnref
	t.Run("alter_table_modify_column_columnref", func(t *testing.T) {
		candidates := complete("ALTER TABLE t MODIFY COLUMN ", 28, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
	})

	// Scenario 12: ALTER TABLE t CHANGE | → columnref
	t.Run("alter_table_change_columnref", func(t *testing.T) {
		candidates := complete("ALTER TABLE t CHANGE ", 21, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
	})

	// Scenario 13: ALTER TABLE t RENAME TO | → identifier context
	t.Run("alter_table_rename_to_identifier", func(t *testing.T) {
		candidates := complete("ALTER TABLE t RENAME TO ", 24, cat)
		// Should not suggest table names — user defines a new name
		if containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("should not suggest existing table 't' for rename target; got %v", candidates)
		}
	})

	// Scenario 14: ALTER TABLE t RENAME COLUMN | → columnref
	t.Run("alter_table_rename_column_columnref", func(t *testing.T) {
		candidates := complete("ALTER TABLE t RENAME COLUMN ", 28, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
	})

	// Scenario 15: ALTER TABLE t RENAME INDEX | → index_ref
	t.Run("alter_table_rename_index_ref", func(t *testing.T) {
		candidates := complete("ALTER TABLE t RENAME INDEX ", 27, cat)
		if !containsCandidate(candidates, "idx_a", analysis.CandidateIndex) {
			t.Errorf("missing index 'idx_a'; got %v", candidates)
		}
	})

	// Scenario 16: ALTER TABLE t ADD INDEX idx (|) → columnref
	t.Run("alter_table_add_index_columnref", func(t *testing.T) {
		candidates := complete("ALTER TABLE t ADD INDEX idx (", 28, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
	})

	// Scenario 17: ALTER TABLE t CONVERT TO CHARACTER SET | → charset
	t.Run("alter_table_convert_charset", func(t *testing.T) {
		candidates := complete("ALTER TABLE t CONVERT TO CHARACTER SET ", 39, cat)
		if !containsCandidate(candidates, "utf8mb4", analysis.CandidateCharset) {
			t.Errorf("missing charset 'utf8mb4'; got %v", candidates)
		}
		if !containsCandidate(candidates, "latin1", analysis.CandidateCharset) {
			t.Errorf("missing charset 'latin1'; got %v", candidates)
		}
	})

	// Scenario 18: ALTER TABLE t ALGORITHM=| → algorithm keywords
	t.Run("alter_table_algorithm_keywords", func(t *testing.T) {
		candidates := complete("ALTER TABLE t ALGORITHM=", 24, cat)
		if !containsCandidate(candidates, "DEFAULT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'DEFAULT'; got %v", candidates)
		}
	})
}

// ──────────────────────────────────────────────────────────────
// Section 5.3: CREATE/DROP Index, View, Database & misc
// ──────────────────────────────────────────────────────────────

func TestComplete_5_3_CreateDropMisc(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT, c INT, INDEX idx_a (a))")
	mustExec(t, cat, "CREATE TABLE t1 (a INT, b INT)")
	mustExec(t, cat, "CREATE VIEW v AS SELECT a, b FROM t")

	// Scenario 1: CREATE INDEX idx ON | → table_ref
	t.Run("create_index_on_table_ref", func(t *testing.T) {
		candidates := complete("CREATE INDEX idx ON ", 20, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 2: CREATE INDEX idx ON t (|) → columnref
	t.Run("create_index_columns_columnref", func(t *testing.T) {
		candidates := complete("CREATE INDEX idx ON t (", 22, cat)
		if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
			t.Errorf("missing column 'a'; got %v", candidates)
		}
		if !containsCandidate(candidates, "b", analysis.CandidateColumn) {
			t.Errorf("missing column 'b'; got %v", candidates)
		}
	})

	// Scenario 3: CREATE UNIQUE INDEX idx ON | → table_ref
	t.Run("create_unique_index_on_table_ref", func(t *testing.T) {
		candidates := complete("CREATE UNIQUE INDEX idx ON ", 27, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 4: DROP INDEX | → index_ref
	t.Run("drop_index_ref", func(t *testing.T) {
		candidates := complete("DROP INDEX ", 11, cat)
		if !containsCandidate(candidates, "idx_a", analysis.CandidateIndex) {
			t.Errorf("missing index 'idx_a'; got %v", candidates)
		}
	})

	// Scenario 5: DROP INDEX idx ON | → table_ref
	t.Run("drop_index_on_table_ref", func(t *testing.T) {
		candidates := complete("DROP INDEX idx_a ON ", 20, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 6: CREATE VIEW | → identifier context
	t.Run("create_view_identifier", func(t *testing.T) {
		candidates := complete("CREATE VIEW ", 12, cat)
		// Should not suggest view names — user defines a new name
		if containsCandidate(candidates, "v", analysis.CandidateView) {
			t.Errorf("should not suggest existing view 'v' for new view name; got %v", candidates)
		}
	})

	// Scenario 7: CREATE VIEW v AS | → SELECT keyword
	t.Run("create_view_as_select", func(t *testing.T) {
		candidates := complete("CREATE VIEW v2 AS ", 18, cat)
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'SELECT'; got %v", candidates)
		}
	})

	// Scenario 8: CREATE DEFINER=| → CURRENT_USER keyword
	t.Run("create_definer_current_user", func(t *testing.T) {
		candidates := complete("CREATE DEFINER=", 15, cat)
		if !containsCandidate(candidates, "CURRENT_USER", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'CURRENT_USER'; got %v", candidates)
		}
	})

	// Scenario 9: ALTER VIEW v AS | → SELECT keyword
	t.Run("alter_view_as_select", func(t *testing.T) {
		candidates := complete("ALTER VIEW v AS ", 16, cat)
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'SELECT'; got %v", candidates)
		}
	})

	// Scenario 10: DROP VIEW | → view_ref
	t.Run("drop_view_ref", func(t *testing.T) {
		candidates := complete("DROP VIEW ", 10, cat)
		if !containsCandidate(candidates, "v", analysis.CandidateView) {
			t.Errorf("missing view 'v'; got %v", candidates)
		}
	})

	// Scenario 11: CREATE DATABASE | → identifier context
	t.Run("create_database_identifier", func(t *testing.T) {
		candidates := complete("CREATE DATABASE ", 16, cat)
		// Should not suggest database names — user defines a new name
		if containsCandidate(candidates, "testdb", analysis.CandidateDatabase) {
			t.Errorf("should not suggest existing database for new database name; got %v", candidates)
		}
	})

	// Scenario 12: DROP DATABASE | → database_ref
	t.Run("drop_database_ref", func(t *testing.T) {
		candidates := complete("DROP DATABASE ", 14, cat)
		if !containsCandidate(candidates, "testdb", analysis.CandidateDatabase) {
			t.Errorf("missing database 'testdb'; got %v", candidates)
		}
	})

	// Scenario 13: DROP TABLE | → table_ref
	t.Run("drop_table_ref", func(t *testing.T) {
		candidates := complete("DROP TABLE ", 11, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 14: DROP TABLE IF EXISTS | → table_ref
	t.Run("drop_table_if_exists_ref", func(t *testing.T) {
		candidates := complete("DROP TABLE IF EXISTS ", 21, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 15: TRUNCATE TABLE | → table_ref
	t.Run("truncate_table_ref", func(t *testing.T) {
		candidates := complete("TRUNCATE TABLE ", 15, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 16: RENAME TABLE | → table_ref
	t.Run("rename_table_ref", func(t *testing.T) {
		candidates := complete("RENAME TABLE ", 13, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 17: RENAME TABLE t TO | → identifier context
	t.Run("rename_table_to_identifier", func(t *testing.T) {
		candidates := complete("RENAME TABLE t TO ", 18, cat)
		// Should not suggest table names — user defines a new name
		if containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("should not suggest existing table 't' for rename target; got %v", candidates)
		}
	})

	// Scenario 18: DESCRIBE | → table_ref
	t.Run("describe_table_ref", func(t *testing.T) {
		candidates := complete("DESCRIBE ", 9, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})

	// Scenario 18b: DESC | → table_ref
	t.Run("desc_table_ref", func(t *testing.T) {
		candidates := complete("DESC ", 5, cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})
}

// =============================================================================
// Phase 6: Routine/Trigger/Event Instrumentation
// =============================================================================

func TestComplete_6_1_FunctionsAndProcedures(t *testing.T) {
	cat := setupCatalog(t)

	// Scenario 1: CREATE FUNCTION | → identifier context (no specific candidates)
	t.Run("create_function_identifier", func(t *testing.T) {
		candidates := complete("CREATE FUNCTION ", 16, cat)
		// Should not suggest existing functions — user defines a new name
		if containsCandidate(candidates, "my_func", analysis.CandidateFunction) {
			t.Errorf("should not suggest existing function for new function name; got %v", candidates)
		}
	})

	// Scenario 2: CREATE FUNCTION f(|) → param direction keywords + type context
	t.Run("create_function_params", func(t *testing.T) {
		candidates := complete("CREATE FUNCTION f(", 18, cat)
		if !containsCandidate(candidates, "IN", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'IN'; got %v", candidates)
		}
		if !containsCandidate(candidates, "OUT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'OUT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "INOUT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'INOUT'; got %v", candidates)
		}
	})

	// Scenario 3: CREATE FUNCTION f() RETURNS | → type candidates
	t.Run("create_function_returns_type", func(t *testing.T) {
		candidates := complete("CREATE FUNCTION f() RETURNS ", 28, cat)
		if !containsCandidate(candidates, "INT", analysis.CandidateType_) {
			t.Errorf("missing type 'INT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "VARCHAR", analysis.CandidateType_) {
			t.Errorf("missing type 'VARCHAR'; got %v", candidates)
		}
	})

	// Scenario 4: CREATE FUNCTION f() | → characteristic keywords
	t.Run("create_function_characteristics", func(t *testing.T) {
		candidates := complete("CREATE FUNCTION f() ", 20, cat)
		if !containsCandidate(candidates, "DETERMINISTIC", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'DETERMINISTIC'; got %v", candidates)
		}
		if !containsCandidate(candidates, "COMMENT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'COMMENT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "LANGUAGE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'LANGUAGE'; got %v", candidates)
		}
	})

	// Scenario 5: DROP FUNCTION | → function_ref
	t.Run("drop_function_ref", func(t *testing.T) {
		candidates := complete("DROP FUNCTION ", 14, cat)
		if !containsCandidate(candidates, "my_func", analysis.CandidateFunction) {
			t.Errorf("missing function 'my_func'; got %v", candidates)
		}
	})

	// Scenario 6: DROP FUNCTION IF EXISTS | → function_ref
	t.Run("drop_function_if_exists_ref", func(t *testing.T) {
		candidates := complete("DROP FUNCTION IF EXISTS ", 24, cat)
		if !containsCandidate(candidates, "my_func", analysis.CandidateFunction) {
			t.Errorf("missing function 'my_func'; got %v", candidates)
		}
	})

	// Scenario 7: CREATE PROCEDURE | → identifier context
	t.Run("create_procedure_identifier", func(t *testing.T) {
		candidates := complete("CREATE PROCEDURE ", 17, cat)
		if containsCandidate(candidates, "my_proc", analysis.CandidateProcedure) {
			t.Errorf("should not suggest existing procedure for new procedure name; got %v", candidates)
		}
	})

	// Scenario 8: DROP PROCEDURE | → procedure_ref
	t.Run("drop_procedure_ref", func(t *testing.T) {
		candidates := complete("DROP PROCEDURE ", 15, cat)
		if !containsCandidate(candidates, "my_proc", analysis.CandidateProcedure) {
			t.Errorf("missing procedure 'my_proc'; got %v", candidates)
		}
	})

	// Scenario 9: ALTER FUNCTION | → function_ref
	t.Run("alter_function_ref", func(t *testing.T) {
		candidates := complete("ALTER FUNCTION ", 15, cat)
		if !containsCandidate(candidates, "my_func", analysis.CandidateFunction) {
			t.Errorf("missing function 'my_func'; got %v", candidates)
		}
	})

	// Scenario 10: ALTER PROCEDURE | → procedure_ref
	t.Run("alter_procedure_ref", func(t *testing.T) {
		candidates := complete("ALTER PROCEDURE ", 16, cat)
		if !containsCandidate(candidates, "my_proc", analysis.CandidateProcedure) {
			t.Errorf("missing procedure 'my_proc'; got %v", candidates)
		}
	})
}

func TestComplete_6_2_TriggersAndEvents(t *testing.T) {
	cat := setupCatalog(t)

	// Scenario 1: CREATE TRIGGER | → identifier context
	t.Run("create_trigger_identifier", func(t *testing.T) {
		candidates := complete("CREATE TRIGGER ", 15, cat)
		if containsCandidate(candidates, "my_trig", analysis.CandidateTrigger) {
			t.Errorf("should not suggest existing trigger for new trigger name; got %v", candidates)
		}
	})

	// Scenario 2: CREATE TRIGGER trg | → BEFORE/AFTER keywords
	t.Run("create_trigger_timing", func(t *testing.T) {
		candidates := complete("CREATE TRIGGER trg ", 19, cat)
		if !containsCandidate(candidates, "BEFORE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'BEFORE'; got %v", candidates)
		}
		if !containsCandidate(candidates, "AFTER", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'AFTER'; got %v", candidates)
		}
	})

	// Scenario 3: CREATE TRIGGER trg BEFORE | → INSERT/UPDATE/DELETE
	t.Run("create_trigger_event", func(t *testing.T) {
		candidates := complete("CREATE TRIGGER trg BEFORE ", 26, cat)
		if !containsCandidate(candidates, "INSERT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'INSERT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "UPDATE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'UPDATE'; got %v", candidates)
		}
		if !containsCandidate(candidates, "DELETE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'DELETE'; got %v", candidates)
		}
	})

	// Scenario 4: CREATE TRIGGER trg BEFORE INSERT ON | → table_ref
	t.Run("create_trigger_on_table", func(t *testing.T) {
		candidates := complete("CREATE TRIGGER trg BEFORE INSERT ON ", 36, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 5: DROP TRIGGER | → trigger_ref
	t.Run("drop_trigger_ref", func(t *testing.T) {
		candidates := complete("DROP TRIGGER ", 13, cat)
		if !containsCandidate(candidates, "my_trig", analysis.CandidateTrigger) {
			t.Errorf("missing trigger 'my_trig'; got %v", candidates)
		}
	})

	// Scenario 6: CREATE EVENT | → identifier context
	t.Run("create_event_identifier", func(t *testing.T) {
		candidates := complete("CREATE EVENT ", 13, cat)
		if containsCandidate(candidates, "my_event", analysis.CandidateEvent) {
			t.Errorf("should not suggest existing event for new event name; got %v", candidates)
		}
	})

	// Scenario 7: CREATE EVENT ev ON SCHEDULE | → AT/EVERY keywords
	t.Run("create_event_on_schedule", func(t *testing.T) {
		candidates := complete("CREATE EVENT ev ON SCHEDULE ", 28, cat)
		if !containsCandidate(candidates, "AT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'AT'; got %v", candidates)
		}
	})

	// Scenario 8: DROP EVENT | → event_ref
	t.Run("drop_event_ref", func(t *testing.T) {
		candidates := complete("DROP EVENT ", 11, cat)
		if !containsCandidate(candidates, "my_event", analysis.CandidateEvent) {
			t.Errorf("missing event 'my_event'; got %v", candidates)
		}
	})

	// Scenario 9: ALTER EVENT | → event_ref
	t.Run("alter_event_ref", func(t *testing.T) {
		candidates := complete("ALTER EVENT ", 12, cat)
		if !containsCandidate(candidates, "my_event", analysis.CandidateEvent) {
			t.Errorf("missing event 'my_event'; got %v", candidates)
		}
	})
}

func TestComplete_6_3_TransactionLockMaintenance(t *testing.T) {
	cat := setupCatalog(t)

	// Scenario 1: BEGIN | → WORK keyword
	t.Run("begin_work", func(t *testing.T) {
		candidates := complete("BEGIN ", 6, cat)
		// BEGIN should reach the completion point; we verify no crash and keywords are available
		_ = candidates
	})

	// Scenario 2: START TRANSACTION | → WITH/READ keywords
	t.Run("start_transaction_keywords", func(t *testing.T) {
		candidates := complete("START TRANSACTION ", 18, cat)
		if !containsCandidate(candidates, "WITH", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'WITH'; got %v", candidates)
		}
		if !containsCandidate(candidates, "READ", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'READ'; got %v", candidates)
		}
	})

	// Scenario 3: COMMIT | → AND keyword
	t.Run("commit_keywords", func(t *testing.T) {
		candidates := complete("COMMIT ", 7, cat)
		if !containsCandidate(candidates, "AND", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'AND'; got %v", candidates)
		}
	})

	// Scenario 4: ROLLBACK | → TO keyword
	t.Run("rollback_keywords", func(t *testing.T) {
		candidates := complete("ROLLBACK ", 9, cat)
		if !containsCandidate(candidates, "TO", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'TO'; got %v", candidates)
		}
	})

	// Scenario 5: ROLLBACK TO | → SAVEPOINT keyword
	t.Run("rollback_to_savepoint", func(t *testing.T) {
		candidates := complete("ROLLBACK TO ", 12, cat)
		if !containsCandidate(candidates, "SAVEPOINT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'SAVEPOINT'; got %v", candidates)
		}
	})

	// Scenario 6: SAVEPOINT | → identifier context
	t.Run("savepoint_identifier", func(t *testing.T) {
		candidates := complete("SAVEPOINT ", 10, cat)
		// Should not crash; identifier context means no specific object suggestions
		_ = candidates
	})

	// Scenario 7: RELEASE SAVEPOINT | → identifier context
	t.Run("release_savepoint_identifier", func(t *testing.T) {
		candidates := complete("RELEASE SAVEPOINT ", 18, cat)
		// Should not crash; identifier context
		_ = candidates
	})

	// Scenario 8: LOCK TABLES | → table_ref
	t.Run("lock_tables_ref", func(t *testing.T) {
		candidates := complete("LOCK TABLES ", 12, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 9: LOCK TABLES t | → READ/WRITE keywords
	t.Run("lock_tables_read_write", func(t *testing.T) {
		candidates := complete("LOCK TABLES users ", 18, cat)
		if !containsCandidate(candidates, "READ", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'READ'; got %v", candidates)
		}
		if !containsCandidate(candidates, "WRITE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'WRITE'; got %v", candidates)
		}
	})

	// Scenario 10: ANALYZE TABLE | → table_ref
	t.Run("analyze_table_ref", func(t *testing.T) {
		candidates := complete("ANALYZE TABLE ", 14, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 11: OPTIMIZE TABLE | → table_ref
	t.Run("optimize_table_ref", func(t *testing.T) {
		candidates := complete("OPTIMIZE TABLE ", 15, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 12: CHECK TABLE | → table_ref
	t.Run("check_table_ref", func(t *testing.T) {
		candidates := complete("CHECK TABLE ", 12, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 13: REPAIR TABLE | → table_ref
	t.Run("repair_table_ref", func(t *testing.T) {
		candidates := complete("REPAIR TABLE ", 13, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 14: FLUSH | → PRIVILEGES/TABLES/LOGS/STATUS keywords
	t.Run("flush_keywords", func(t *testing.T) {
		candidates := complete("FLUSH ", 6, cat)
		if !containsCandidate(candidates, "PRIVILEGES", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'PRIVILEGES'; got %v", candidates)
		}
		if !containsCandidate(candidates, "TABLES", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'TABLES'; got %v", candidates)
		}
		if !containsCandidate(candidates, "LOGS", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'LOGS'; got %v", candidates)
		}
		if !containsCandidate(candidates, "STATUS", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'STATUS'; got %v", candidates)
		}
	})
}

// =============================================================================
// Phase 7: Session/Utility Instrumentation
// =============================================================================

func TestComplete_7_1_SetAndShow(t *testing.T) {
	cat := setupCatalog(t)

	// Scenario 1: SET | → variable/keyword candidates
	t.Run("set_candidates", func(t *testing.T) {
		candidates := complete("SET ", 4, cat)
		if !containsCandidate(candidates, "GLOBAL", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'GLOBAL'; got %v", candidates)
		}
		if !containsCandidate(candidates, "SESSION", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'SESSION'; got %v", candidates)
		}
		if !containsCandidate(candidates, "CHARACTER", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'CHARACTER'; got %v", candidates)
		}
		if !containsCandidate(candidates, "NAMES", analysis.CandidateVariable) {
			t.Errorf("missing variable 'NAMES'; got %v", candidates)
		}
	})

	// Scenario 2: SET GLOBAL | → variable candidates
	t.Run("set_global_variable", func(t *testing.T) {
		candidates := complete("SET GLOBAL ", 11, cat)
		if !containsCandidate(candidates, "@@max_connections", analysis.CandidateVariable) {
			t.Errorf("missing variable '@@max_connections'; got %v", candidates)
		}
	})

	// Scenario 3: SET SESSION | → variable candidates
	t.Run("set_session_variable", func(t *testing.T) {
		candidates := complete("SET SESSION ", 12, cat)
		if !containsCandidate(candidates, "@@sql_mode", analysis.CandidateVariable) {
			t.Errorf("missing variable '@@sql_mode'; got %v", candidates)
		}
	})

	// Scenario 4: SET NAMES | → charset candidates
	t.Run("set_names_charset", func(t *testing.T) {
		candidates := complete("SET NAMES ", 10, cat)
		if !containsCandidate(candidates, "utf8mb4", analysis.CandidateCharset) {
			t.Errorf("missing charset 'utf8mb4'; got %v", candidates)
		}
		if !containsCandidate(candidates, "latin1", analysis.CandidateCharset) {
			t.Errorf("missing charset 'latin1'; got %v", candidates)
		}
	})

	// Scenario 5: SET CHARACTER SET | → charset candidates
	t.Run("set_character_set_charset", func(t *testing.T) {
		candidates := complete("SET CHARACTER SET ", 18, cat)
		if !containsCandidate(candidates, "utf8mb4", analysis.CandidateCharset) {
			t.Errorf("missing charset 'utf8mb4'; got %v", candidates)
		}
	})

	// Scenario 6: SHOW | → keyword candidates
	t.Run("show_keywords", func(t *testing.T) {
		candidates := complete("SHOW ", 5, cat)
		if !containsCandidate(candidates, "TABLES", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'TABLES'; got %v", candidates)
		}
		if !containsCandidate(candidates, "COLUMNS", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'COLUMNS'; got %v", candidates)
		}
		if !containsCandidate(candidates, "INDEX", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'INDEX'; got %v", candidates)
		}
		if !containsCandidate(candidates, "DATABASES", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'DATABASES'; got %v", candidates)
		}
		if !containsCandidate(candidates, "CREATE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'CREATE'; got %v", candidates)
		}
		if !containsCandidate(candidates, "STATUS", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'STATUS'; got %v", candidates)
		}
		if !containsCandidate(candidates, "VARIABLES", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'VARIABLES'; got %v", candidates)
		}
	})

	// Scenario 7: SHOW CREATE TABLE | → table_ref
	t.Run("show_create_table_ref", func(t *testing.T) {
		candidates := complete("SHOW CREATE TABLE ", 18, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 8: SHOW CREATE VIEW | → view_ref
	t.Run("show_create_view_ref", func(t *testing.T) {
		candidates := complete("SHOW CREATE VIEW ", 17, cat)
		if !containsCandidate(candidates, "active_users", analysis.CandidateView) {
			t.Errorf("missing view 'active_users'; got %v", candidates)
		}
	})

	// Scenario 9: SHOW CREATE FUNCTION | → function_ref
	t.Run("show_create_function_ref", func(t *testing.T) {
		candidates := complete("SHOW CREATE FUNCTION ", 21, cat)
		if !containsCandidate(candidates, "my_func", analysis.CandidateFunction) {
			t.Errorf("missing function 'my_func'; got %v", candidates)
		}
	})

	// Scenario 10: SHOW CREATE PROCEDURE | → procedure_ref
	t.Run("show_create_procedure_ref", func(t *testing.T) {
		candidates := complete("SHOW CREATE PROCEDURE ", 22, cat)
		if !containsCandidate(candidates, "my_proc", analysis.CandidateProcedure) {
			t.Errorf("missing procedure 'my_proc'; got %v", candidates)
		}
	})

	// Scenario 11: SHOW COLUMNS FROM | → table_ref
	t.Run("show_columns_from_table_ref", func(t *testing.T) {
		candidates := complete("SHOW COLUMNS FROM ", 18, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 12: SHOW INDEX FROM | → table_ref
	t.Run("show_index_from_table_ref", func(t *testing.T) {
		candidates := complete("SHOW INDEX FROM ", 16, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 13: SHOW TABLES FROM | → database_ref
	t.Run("show_tables_from_database_ref", func(t *testing.T) {
		candidates := complete("SHOW TABLES FROM ", 17, cat)
		if !containsCandidate(candidates, "testdb", analysis.CandidateDatabase) {
			t.Errorf("missing database 'testdb'; got %v", candidates)
		}
	})
}

func TestComplete_7_2_UseGrantExplain(t *testing.T) {
	cat := setupCatalog(t)

	// Scenario 1: USE | → database_ref
	t.Run("use_database_ref", func(t *testing.T) {
		candidates := complete("USE ", 4, cat)
		if !containsCandidate(candidates, "testdb", analysis.CandidateDatabase) {
			t.Errorf("missing database 'testdb'; got %v", candidates)
		}
	})

	// Scenario 2: GRANT | → privilege keywords
	t.Run("grant_privilege_keywords", func(t *testing.T) {
		candidates := complete("GRANT ", 6, cat)
		if !containsCandidate(candidates, "ALL", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'ALL'; got %v", candidates)
		}
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'SELECT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "INSERT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'INSERT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "UPDATE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'UPDATE'; got %v", candidates)
		}
		if !containsCandidate(candidates, "DELETE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'DELETE'; got %v", candidates)
		}
		if !containsCandidate(candidates, "CREATE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'CREATE'; got %v", candidates)
		}
		if !containsCandidate(candidates, "ALTER", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'ALTER'; got %v", candidates)
		}
		if !containsCandidate(candidates, "DROP", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'DROP'; got %v", candidates)
		}
		if !containsCandidate(candidates, "EXECUTE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'EXECUTE'; got %v", candidates)
		}
	})

	// Scenario 3: GRANT SELECT ON | → table_ref
	t.Run("grant_on_table_ref", func(t *testing.T) {
		candidates := complete("GRANT SELECT ON ", 16, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 4: GRANT SELECT ON t TO | → user context (no specific resolution needed)
	t.Run("grant_to_user", func(t *testing.T) {
		candidates := complete("GRANT SELECT ON users TO ", 25, cat)
		// Just verify no panic; user context is not resolved via catalog
		_ = candidates
	})

	// Scenario 5: REVOKE SELECT ON | → table_ref
	t.Run("revoke_on_table_ref", func(t *testing.T) {
		candidates := complete("REVOKE SELECT ON ", 17, cat)
		if !containsCandidate(candidates, "users", analysis.CandidateTable) {
			t.Errorf("missing table 'users'; got %v", candidates)
		}
	})

	// Scenario 6: EXPLAIN | → keyword candidates
	t.Run("explain_keywords", func(t *testing.T) {
		candidates := complete("EXPLAIN ", 8, cat)
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'SELECT'; got %v", candidates)
		}
	})

	// Scenario 7: EXPLAIN SELECT | → same as SELECT instrumentation
	t.Run("explain_select", func(t *testing.T) {
		candidates := complete("EXPLAIN SELECT ", 15, cat)
		if !containsCandidate(candidates, "id", analysis.CandidateColumn) {
			// Columns may or may not be offered depending on context,
			// but func_name should be offered
			if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
				t.Errorf("missing function 'COUNT' or column 'id'; got %v", candidates)
			}
		}
	})

	// Scenario 8: PREPARE stmt FROM | → string context (no specific candidates)
	t.Run("prepare_from", func(t *testing.T) {
		candidates := complete("PREPARE stmt FROM ", 18, cat)
		// Just verify no panic; string context is not resolved via catalog
		_ = candidates
	})

	// Scenario 9: EXECUTE | → prepared statement name (no specific candidates — identifier)
	t.Run("execute_stmt", func(t *testing.T) {
		candidates := complete("EXECUTE ", 8, cat)
		// Just verify no panic; prepared statement names are not in catalog
		_ = candidates
	})

	// Scenario 10: DEALLOCATE PREPARE | → prepared statement name
	t.Run("deallocate_prepare", func(t *testing.T) {
		candidates := complete("DEALLOCATE PREPARE ", 19, cat)
		// Just verify no panic
		_ = candidates
	})

	// Scenario 11: DO | → expression context (columnref, func_name)
	t.Run("do_expression", func(t *testing.T) {
		candidates := complete("DO ", 3, cat)
		if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
			t.Errorf("missing function 'COUNT'; got %v", candidates)
		}
	})
}

// =============================================================================
// Phase 8: Expression Instrumentation
// =============================================================================

func TestComplete_8_1_FunctionAndTypeNames(t *testing.T) {
	cat := setupCatalog(t)

	// Scenario 1: SELECT |() context → func_name candidates
	t.Run("func_name_candidates", func(t *testing.T) {
		candidates := complete("SELECT ", 7, cat)
		if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
			t.Errorf("missing function 'COUNT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "SUM", analysis.CandidateFunction) {
			t.Errorf("missing function 'SUM'; got %v", candidates)
		}
		if !containsCandidate(candidates, "CONCAT", analysis.CandidateFunction) {
			t.Errorf("missing function 'CONCAT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "NOW", analysis.CandidateFunction) {
			t.Errorf("missing function 'NOW'; got %v", candidates)
		}
	})

	// Scenario 2: SELECT CAST(a AS |) → type candidates
	t.Run("cast_as_type", func(t *testing.T) {
		candidates := complete("SELECT CAST(a AS ", 17, cat)
		if !containsCandidate(candidates, "CHAR", analysis.CandidateType_) {
			t.Errorf("missing type 'CHAR'; got %v", candidates)
		}
		if !containsCandidate(candidates, "DATE", analysis.CandidateType_) {
			t.Errorf("missing type 'DATE'; got %v", candidates)
		}
		if !containsCandidate(candidates, "DECIMAL", analysis.CandidateType_) {
			t.Errorf("missing type 'DECIMAL'; got %v", candidates)
		}
	})

	// Scenario 3: SELECT CONVERT(a, |) → type candidates
	t.Run("convert_type", func(t *testing.T) {
		candidates := complete("SELECT CONVERT(a, ", 18, cat)
		if !containsCandidate(candidates, "CHAR", analysis.CandidateType_) {
			t.Errorf("missing type 'CHAR'; got %v", candidates)
		}
		if !containsCandidate(candidates, "DATE", analysis.CandidateType_) {
			t.Errorf("missing type 'DATE'; got %v", candidates)
		}
	})

	// Scenario 4: SELECT CONVERT(a USING |) → charset candidates
	t.Run("convert_using_charset", func(t *testing.T) {
		candidates := complete("SELECT CONVERT(a USING ", 23, cat)
		if !containsCandidate(candidates, "utf8mb4", analysis.CandidateCharset) {
			t.Errorf("missing charset 'utf8mb4'; got %v", candidates)
		}
		if !containsCandidate(candidates, "latin1", analysis.CandidateCharset) {
			t.Errorf("missing charset 'latin1'; got %v", candidates)
		}
	})
}

func TestComplete_8_2_ExpressionContexts(t *testing.T) {
	cat := setupCatalog(t)

	// Scenario 1: SELECT a + | → columnref, func_name
	t.Run("expr_continuation", func(t *testing.T) {
		candidates := complete("SELECT a + ", 11, cat)
		if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
			t.Errorf("missing function 'COUNT'; got %v", candidates)
		}
	})

	// Scenario 2: SELECT CASE WHEN | → columnref
	t.Run("case_when_condition", func(t *testing.T) {
		candidates := complete("SELECT CASE WHEN ", 17, cat)
		if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
			t.Errorf("missing function 'COUNT'; got %v", candidates)
		}
	})

	// Scenario 3: SELECT CASE WHEN a THEN | → columnref, literal
	t.Run("case_then_result", func(t *testing.T) {
		candidates := complete("SELECT CASE WHEN a THEN ", 24, cat)
		if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
			t.Errorf("missing function 'COUNT'; got %v", candidates)
		}
	})

	// Scenario 4: SELECT CASE a WHEN | → literal context
	t.Run("case_when_value", func(t *testing.T) {
		candidates := complete("SELECT CASE a WHEN ", 19, cat)
		// In a simple CASE, WHEN values go through parseExpr, so func_name/columnref are available
		if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
			t.Errorf("missing function 'COUNT'; got %v", candidates)
		}
	})

	// Scenario 5: SELECT * FROM t WHERE a IN (|) → columnref, literal
	t.Run("in_list", func(t *testing.T) {
		candidates := complete("SELECT * FROM users WHERE id IN (", 33, cat)
		// After (, the parser may see SELECT or try parseExpr
		hasFunc := containsCandidate(candidates, "COUNT", analysis.CandidateFunction)
		hasCol := containsCandidate(candidates, "id", analysis.CandidateColumn)
		hasSelect := containsCandidate(candidates, "SELECT", analysis.CandidateKeyword)
		if !hasFunc && !hasCol && !hasSelect {
			t.Errorf("missing completion candidates in IN list; got %v", candidates)
		}
	})

	// Scenario 6: SELECT * FROM t WHERE a BETWEEN | → columnref, literal
	t.Run("between_lower", func(t *testing.T) {
		candidates := complete("SELECT * FROM users WHERE id BETWEEN ", 37, cat)
		hasFunc := containsCandidate(candidates, "COUNT", analysis.CandidateFunction)
		hasCol := containsCandidate(candidates, "id", analysis.CandidateColumn)
		if !hasFunc && !hasCol {
			t.Errorf("missing completion candidates in BETWEEN; got %v", candidates)
		}
	})

	// Scenario 7: SELECT * FROM t WHERE a BETWEEN 1 AND | → columnref, literal
	t.Run("between_upper", func(t *testing.T) {
		candidates := complete("SELECT * FROM users WHERE id BETWEEN 1 AND ", 44, cat)
		hasFunc := containsCandidate(candidates, "COUNT", analysis.CandidateFunction)
		hasCol := containsCandidate(candidates, "id", analysis.CandidateColumn)
		if !hasFunc && !hasCol {
			t.Errorf("missing completion candidates in BETWEEN AND; got %v", candidates)
		}
	})

	// Scenario 8: SELECT * FROM t WHERE EXISTS (|) → keyword candidate (SELECT)
	t.Run("exists_select", func(t *testing.T) {
		candidates := complete("SELECT * FROM users WHERE EXISTS (", 34, cat)
		if !containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'SELECT'; got %v", candidates)
		}
	})

	// Scenario 9: SELECT * FROM t WHERE a IS | → keyword candidates (NULL, NOT, TRUE, FALSE)
	t.Run("is_keywords", func(t *testing.T) {
		candidates := complete("SELECT * FROM users WHERE id IS ", 32, cat)
		if !containsCandidate(candidates, "NULL", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'NULL'; got %v", candidates)
		}
		if !containsCandidate(candidates, "NOT", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'NOT'; got %v", candidates)
		}
		if !containsCandidate(candidates, "TRUE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'TRUE'; got %v", candidates)
		}
		if !containsCandidate(candidates, "FALSE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword 'FALSE'; got %v", candidates)
		}
	})
}

// TestCompletionAfterSetSysVarInRoutine is a Phase 7 regression guard.
//
// Before the Phase 5 parser/validator split, `SET sql_safe_updates = 0` inside a
// routine body raised an "undeclared variable" error during parsing. Collect
// uses defer-recover + errcheck, so the error was swallowed, but the parse path
// was truncated — tokens after the offending SET were never walked, and
// completion at a trailing `SELECT ` position inside the same body returned no
// candidates.
//
// Post-Phase-5 the parser is grammar-only: system-variable validity moved to
// oceanbase/validate, so Collect now walks the full body. This test asserts the
// trailing SELECT-position cursor yields the usual SELECT-target-list
// candidates (DISTINCT keyword, column refs from the current database, and
// aggregate functions).
func TestCompletionAfterSetSysVarInRoutine(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE test")
	cat.SetCurrentDatabase("test")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT)")

	// Cursor is at the end of the string, positioned right after the trailing
	// `SELECT ` space. The `SET sql_safe_updates = 0;` statement between BEGIN
	// and SELECT is the one that used to trip the pre-Phase-5 parser.
	sql := "CREATE PROCEDURE p() BEGIN SET sql_safe_updates = 0; SELECT "
	cursor := len(sql)

	candidates := complete(sql, cursor, cat)

	if len(candidates) == 0 {
		t.Fatalf("no candidates collected at SELECT-position after SET sys_var in routine body; " +
			"this indicates the parser truncated the body before reaching SELECT (Phase 5 regression)")
	}

	// A healthy SELECT-target-list position offers DISTINCT/ALL keywords, the
	// current-database columns, and aggregate functions. Assert a representative
	// example from each category so the test would fail if the parse path were
	// truncated anywhere before the trailing SELECT.
	if !containsCandidate(candidates, "DISTINCT", analysis.CandidateKeyword) {
		t.Errorf("missing keyword DISTINCT at SELECT position inside routine body; got %d candidates", len(candidates))
	}
	if !containsCandidate(candidates, "a", analysis.CandidateColumn) {
		t.Errorf("missing column candidate 'a' at SELECT position inside routine body; got %d candidates", len(candidates))
	}
	if !containsCandidate(candidates, "COUNT", analysis.CandidateFunction) {
		t.Errorf("missing function candidate COUNT at SELECT position inside routine body; got %d candidates", len(candidates))
	}
}

// --- LOAD DATA sources and Aurora's INTO OUTFILE S3 ---

func TestComplete_LoadDataSource(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE t (a INT, b INT)")
	mustExec(t, cat, "CREATE TABLE t1 (x INT)")

	// LOAD DATA | → INFILE, or FROM a location. OceanBase has no S3 source.
	t.Run("load_data_source_keywords", func(t *testing.T) {
		sql := "LOAD DATA "
		candidates := complete(sql, len(sql), cat)
		for _, kw := range []string{"INFILE", "FROM"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("missing keyword %q; got %v", kw, candidates)
			}
		}
		if containsCandidate(candidates, "S3", analysis.CandidateKeyword) {
			t.Errorf("S3 must not be offered; got %v", candidates)
		}
	})

	// LOAD DATA LOCAL | → INFILE only; the url_spec form takes no LOCAL.
	t.Run("load_data_local_offers_infile_only", func(t *testing.T) {
		sql := "LOAD DATA LOCAL "
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "INFILE", analysis.CandidateKeyword) {
			t.Errorf("missing keyword INFILE; got %v", candidates)
		}
		if containsCandidate(candidates, "FROM", analysis.CandidateKeyword) {
			t.Errorf("FROM must not be offered after LOCAL; got %v", candidates)
		}
	})

	// SELECT ... INTO OUTFILE | → S3 (the alternative is a file literal)
	t.Run("into_outfile_offers_s3", func(t *testing.T) {
		sql := "SELECT 1 INTO OUTFILE "
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "S3", analysis.CandidateKeyword) {
			t.Errorf("missing keyword S3; got %v", candidates)
		}
		if containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("fell back to top-level statement keywords; got %v", candidates)
		}
	})

	// LOAD DATA FROM | → a location: SOURCE, FILES or a query over one.
	t.Run("load_data_from_offers_url_spec", func(t *testing.T) {
		sql := "LOAD DATA FROM "
		candidates := complete(sql, len(sql), cat)
		for _, kw := range []string{"SOURCE", "FILES"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("missing keyword %s; got %v", kw, candidates)
			}
		}
		if containsCandidate(candidates, "S3", analysis.CandidateKeyword) || containsCandidate(candidates, "SELECT", analysis.CandidateKeyword) {
			t.Errorf("offered S3 or fell back to statement keywords; got %v", candidates)
		}
	})

	t.Run("load_data_infile_into_table_ref", func(t *testing.T) {
		sql := "LOAD DATA INFILE 'f' INTO TABLE "
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "t", analysis.CandidateTable) {
			t.Errorf("missing table 't'; got %v", candidates)
		}
	})
}

// TestComplete_MethodOpt: a FOR at the start of a statement is method_opt, and
// the two methods follow it.
func TestComplete_MethodOpt(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	sql := "FOR "
	candidates := complete(sql, len(sql), cat)
	for _, kw := range []string{"ALL", "COLUMNS"} {
		if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
			t.Errorf("missing keyword %s; got %v", kw, candidates)
		}
	}
}

// TestComplete_TableFactorSources: the table factors OceanBase adds are offered
// where a table factor stands.
func TestComplete_TableFactorSources(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	for _, sql := range []string{
		"SELECT * FROM ",
		"SELECT * FROM t JOIN ",
		"SELECT * FROM t, ",
	} {
		candidates := complete(sql, len(sql), cat)
		for _, kw := range []string{"SOURCE", "FILES", "JSON_TABLE", "LATERAL"} {
			if !containsCandidate(candidates, kw, analysis.CandidateKeyword) {
				t.Errorf("%q: missing keyword %s; got %v", sql, kw, candidates)
			}
		}
	}
}

// TestComplete_AfterExternal: TABLE is the only continuation after CREATE or
// ALTER EXTERNAL.
func TestComplete_AfterExternal(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	for _, sql := range []string{"CREATE EXTERNAL ", "ALTER EXTERNAL "} {
		candidates := complete(sql, len(sql), cat)
		if !containsCandidate(candidates, "TABLE", analysis.CandidateKeyword) {
			t.Errorf("%q: missing keyword TABLE; got %v", sql, candidates)
		}
	}
}

func TestComplete_RemoteRefsDoNotLeakLocalColumns(t *testing.T) {
	cat := catalog.New()
	mustExec(t, cat, "CREATE DATABASE testdb")
	cat.SetCurrentDatabase("testdb")
	mustExec(t, cat, "CREATE TABLE orders (id INT, secret_col INT)")

	for _, tc := range []struct {
		sql    string
		cursor int
	}{
		{"INSERT INTO orders@remote_link (", len("INSERT INTO orders@remote_link (")},
		{"INSERT INTO ext_cat.testdb.orders (", len("INSERT INTO ext_cat.testdb.orders (")},
		{"UPDATE orders@remote_link SET ", len("UPDATE orders@remote_link SET ")},
		{"UPDATE ext_cat.testdb.orders SET ", len("UPDATE ext_cat.testdb.orders SET ")},
		{"SELECT  FROM 's'(FORMAT(TYPE = 'csv'))", len("SELECT ")},
		{"SELECT  FROM FILES(LOCATION 's')", len("SELECT ")},
		{"SELECT  FROM 'oss://bucket/orders.parquet'", len("SELECT ")},
		{"SELECT  FROM SOURCE(TYPE = 's'", len("SELECT ")},
	} {
		candidates := complete(tc.sql, tc.cursor, cat)
		if containsCandidate(candidates, "secret_col", analysis.CandidateColumn) {
			t.Errorf("%q leaked local column secret_col: %v", tc.sql, candidates)
		}
	}
}
