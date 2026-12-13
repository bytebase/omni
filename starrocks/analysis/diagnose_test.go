package analysis

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestDiagnose(t *testing.T) {
	for _, statement := range []string{
		"SELECT * FROM person",
		"SELECT a FROM t WHERE b = 1",
		"CREATE TABLE t (id INT)",
		"INSERT INTO t VALUES (1)",
		"",
	} {
		if got := Engine.Diagnose(statement); len(got) != 0 {
			t.Errorf("Diagnose(%q) = %+v, want no diagnostics", statement, got)
		}
	}
}

func TestDiagnoseReportsSyntaxError(t *testing.T) {
	const statement = "SELECT a > (select max(a) from t1) FROM"
	diagnostics := Engine.Diagnose(statement)
	if len(diagnostics) == 0 {
		t.Fatalf("Diagnose(%q) returned no diagnostics", statement)
	}
	if !strings.Contains(diagnostics[0].Message, "syntax error") {
		t.Errorf("message = %q, want a syntax error", diagnostics[0].Message)
	}
	if want := (analysis.Position{Line: 1, Column: len(statement) + 1}); diagnostics[0].Start != want {
		t.Errorf("start = %+v, want %+v", diagnostics[0].Start, want)
	}
}

func TestDiagnoseFiltersUnsupportedStub(t *testing.T) {
	// The parser reports a statement-dispatch gap as a diagnostic; it is not
	// an error in the SQL, so Diagnose drops it.
	if got := Engine.Diagnose("REFRESH DATABASE db"); len(got) != 0 {
		t.Errorf("Diagnose(REFRESH DATABASE db) = %+v, want no diagnostics", got)
	}
}

func TestDiagnoseForkForms(t *testing.T) {
	for _, statement := range []string{
		"CREATE TABLE t (a INT, b INT AS (a + 1)) DUPLICATE KEY(a) DISTRIBUTED BY HASH(a)",
		"SELECT * FROM schema1.t1 JOIN schema2.t2 ON t1.c1 = t2.c1",
		"INSERT OVERWRITE t SELECT a FROM src",
		"WITH c AS (SELECT id FROM s) DELETE FROM t WHERE id IN (SELECT id FROM c)",
		"CREATE MATERIALIZED VIEW mv REFRESH ASYNC EVERY (INTERVAL 1 DAY) AS SELECT a FROM t",
	} {
		if got := Engine.Diagnose(statement); len(got) != 0 {
			t.Errorf("Diagnose(%q) = %+v, want no diagnostics", statement, got)
		}
	}
	for _, statement := range []string{
		"INSERT OVERWRITE t BY NAME (a) SELECT a FROM s",
		"SELECT * FROM person LATERAL VIEW EXPLODE(ARRAY(30, 60)) tableName AS c_age;",
	} {
		if got := Engine.Diagnose(statement); len(got) == 0 {
			t.Errorf("Diagnose accepted invalid StarRocks form %q", statement)
		}
	}
}

// classify has no error channel: it answers Unknown for text whose first
// token never arrives, which a permission check denies.
func TestDiagnoseReportsAnUnterminatedComment(t *testing.T) {
	const script = "/*"
	diagnostics := Engine.Diagnose(script)
	if len(diagnostics) == 0 {
		t.Fatalf("Diagnose(%q) returned no diagnostics", script)
	}
	if !strings.Contains(diagnostics[0].Message, "unterminated block comment") {
		t.Errorf("message = %q, want the unterminated comment", diagnostics[0].Message)
	}
	if want := (analysis.Position{Line: 1, Column: 1}); diagnostics[0].Start != want {
		t.Errorf("start = %+v, want %+v", diagnostics[0].Start, want)
	}
	if got := classifyStatement(script); got != analysis.QueryTypeUnknown {
		t.Errorf("ClassifyStatement(%q) = %s, want %s", script, got, analysis.QueryTypeUnknown)
	}
	if statements := splitScript(script); len(statements) != 1 || statements[0].Empty {
		t.Errorf("splitScript(%q) = %+v, want one non-empty statement", script, statements)
	}
}
