package pgregress

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestExtract_SimpleStatements(t *testing.T) {
	stmts := ExtractStatements("test.sql", []byte("SELECT 1;\nSELECT 2;"))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(stmts))
	}
	if stmts[0].SQL != "SELECT 1" {
		t.Errorf("stmt[0] = %q, want %q", stmts[0].SQL, "SELECT 1")
	}
	if stmts[1].SQL != "SELECT 2" {
		t.Errorf("stmt[1] = %q, want %q", stmts[1].SQL, "SELECT 2")
	}
}

func TestExtract_MultiLineStatement(t *testing.T) {
	input := "SELECT *\n  FROM users\n  WHERE id = 1;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
	if stmts[0].StartLine != 1 {
		t.Errorf("StartLine = %d, want 1", stmts[0].StartLine)
	}
}

func TestExtract_LineComment(t *testing.T) {
	input := "-- this is a comment\nSELECT 1;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_BlockComment(t *testing.T) {
	input := "SELECT /* comment */ 1;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_NestedBlockComment(t *testing.T) {
	input := "SELECT /* outer /* inner */ still comment */ 1;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_SingleQuotedString(t *testing.T) {
	input := "SELECT 'hello; world';"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d: %v", len(stmts), stmts)
	}
}

func TestExtract_EscapedQuote(t *testing.T) {
	input := "SELECT 'it''s';"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_EString(t *testing.T) {
	input := `SELECT E'hello\nworld';`
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_EStringWithSemicolon(t *testing.T) {
	input := `SELECT E'semi\;colon';`
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_DoubleQuotedIdentifier(t *testing.T) {
	input := `SELECT "col;name" FROM t;`
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_DollarQuote(t *testing.T) {
	input := "CREATE FUNCTION f() RETURNS void AS $$ SELECT 1; $$ LANGUAGE sql;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d: %v", len(stmts), stmts)
	}
}

func TestExtract_DollarQuoteWithTag(t *testing.T) {
	input := "CREATE FUNCTION f() AS $body$ SELECT 1; $body$ LANGUAGE sql;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_BeginAtomicWithCaseExpression(t *testing.T) {
	input := `CREATE FUNCTION f(x int) RETURNS boolean
LANGUAGE SQL
BEGIN ATOMIC
    select case when x % 2 = 0 then true else false end;
END;
SELECT 1;`
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %v", len(stmts), stmtsSQL(stmts))
	}
	if !strings.Contains(stmts[0].SQL, "case when") || !strings.Contains(stmts[0].SQL, "END") {
		t.Fatalf("first statement was split incorrectly: %q", stmts[0].SQL)
	}
	if stmts[1].SQL != "SELECT 1" {
		t.Fatalf("stmt[1] = %q, want SELECT 1", stmts[1].SQL)
	}
}

// TestExtract_BeginAtomicWithParenthesizedCase pins that a CASE's END closes
// the CASE inside parentheses too, so the body's own END closes the block.
func TestExtract_BeginAtomicWithParenthesizedCase(t *testing.T) {
	input := "CREATE FUNCTION f() RETURNS int LANGUAGE SQL BEGIN ATOMIC SELECT (CASE WHEN true THEN 1 ELSE 2 END); END; SELECT 42; SELECT 43;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 3 {
		t.Fatalf("expected 3 statements, got %d: %v", len(stmts), stmtsSQL(stmts))
	}
	if stmts[1].SQL != "SELECT 42" || stmts[2].SQL != "SELECT 43" {
		t.Fatalf("statements after the function = %q, %q", stmts[1].SQL, stmts[2].SQL)
	}
}

func TestExtract_NestedDollarQuote(t *testing.T) {
	input := "DO $$ BEGIN EXECUTE $q$ SELECT 1; $q$; END $$;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_MultiLineDollarQuote(t *testing.T) {
	input := `CREATE FUNCTION f() RETURNS trigger AS $$
begin
    if count(*) = 0 then
        raise exception 'error';
    end if;
    return new;
end;
$$ LANGUAGE plpgsql;`
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

func TestExtract_PsqlMetacommand(t *testing.T) {
	input := "\\set foo bar\nSELECT 1;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
	if stmts[0].SQL != "SELECT 1" {
		t.Errorf("stmt = %q, want %q", stmts[0].SQL, "SELECT 1")
	}
}

func TestExtract_PsqlGsetMidLine(t *testing.T) {
	input := "SELECT 1 AS x \\gset\nSELECT 2;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %v", len(stmts), stmtsSQL(stmts))
	}
}

func TestExtract_PsqlGsetOwnLine(t *testing.T) {
	input := "SELECT 1 AS x\n\\gset\nSELECT 2;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %v", len(stmts), stmtsSQL(stmts))
	}
}

func TestExtract_CopyFromStdin(t *testing.T) {
	input := "COPY t FROM STDIN;\n1\t2\n3\t4\n\\.\nSELECT 1;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %v", len(stmts), stmtsSQL(stmts))
	}
	if stmts[0].SQL != "COPY t FROM STDIN" {
		t.Errorf("stmt[0] = %q", stmts[0].SQL)
	}
	if stmts[1].SQL != "SELECT 1" {
		t.Errorf("stmt[1] = %q", stmts[1].SQL)
	}
}

func TestExtract_CopyFromStdinWithOptions(t *testing.T) {
	input := "COPY t FROM STDIN WITH (FORMAT csv);\na,b\nc,d\n\\.\nSELECT 2;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %v", len(stmts), stmtsSQL(stmts))
	}
}

func TestExtract_CopyFromStdoutSkipsInlineData(t *testing.T) {
	input := "COPY t FROM STDOUT;\n1\tbaz\n2\tqux\n\\.\nSELECT * FROM t;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %v", len(stmts), stmtsSQL(stmts))
	}
	if stmts[0].SQL != "COPY t FROM STDOUT" {
		t.Errorf("stmt[0] = %q", stmts[0].SQL)
	}
	if stmts[1].SQL != "SELECT * FROM t" {
		t.Errorf("stmt[1] = %q", stmts[1].SQL)
	}
}

func TestExtract_MidLineCopyFromStdinSkipsMultipleDataBlocks(t *testing.T) {
	input := "SELECT 0\\; COPY test3 FROM STDIN\\; COPY test3 FROM STDIN\\; SELECT 1;\n1\n\\.\n2\n\\.\nSELECT * FROM test3;"
	stmts := ExtractStatements("test.sql", []byte(input))
	want := []string{
		"SELECT 0",
		"COPY test3 FROM STDIN",
		"COPY test3 FROM STDIN",
		"SELECT 1",
		"SELECT * FROM test3",
	}
	if len(stmts) != len(want) {
		t.Fatalf("expected %d statements, got %d: %v", len(want), len(stmts), stmtsSQL(stmts))
	}
	for i := range want {
		if stmts[i].SQL != want[i] {
			t.Errorf("stmt[%d] = %q, want %q", i, stmts[i].SQL, want[i])
		}
	}
}

func TestCountCopyDataBlocksInPsqlMultiCommandLine(t *testing.T) {
	line := "select 0\\; copy test3 from stdin\\; copy test3 from stdin\\; select 1; -- 0 1"
	if got := countCopyDataBlocks(line); got != 2 {
		t.Fatalf("countCopyDataBlocks() = %d, want 2", got)
	}
}

func TestCountCopyDataBlocksIgnoresCopyQueryFromStdin(t *testing.T) {
	line := "copy (select * from test1) from stdin;"
	if got := countCopyDataBlocks(line); got != 0 {
		t.Fatalf("countCopyDataBlocks() = %d, want 0", got)
	}
}

func TestExtract_CopySelectMultiCommandRegressionSnippet(t *testing.T) {
	input := `copy (select 1) to stdout\; select 1/0;
select 1/0\; copy (select 1) to stdout;
copy (select 1) to stdout\; copy (select 2) to stdout\; select 3\; select 4;
create table test3 (c int);
select 0\; copy test3 from stdin\; copy test3 from stdin\; select 1;
1
\.
2
\.
select * from test3;
drop table test3;`
	stmts := ExtractStatements("copyselect.sql", []byte(input))
	for i, stmt := range stmts {
		if stmt.SQL == "2\nselect * from test3" || stmt.SQL == "1\nselect * from test3" {
			t.Fatalf("stmt[%d] leaked COPY data: %q", i, stmt.SQL)
		}
	}
}

func TestExtract_RealCopySelectFileSkipsInlineCopyData(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "sql", "copyselect.sql"))
	if err != nil {
		t.Fatal(err)
	}
	stmts := ExtractStatements("copyselect.sql", content)
	for i, stmt := range stmts {
		if strings.HasPrefix(stmt.SQL, "1\n") || strings.HasPrefix(stmt.SQL, "2\n") {
			t.Fatalf("stmt[%d] line %d leaked COPY data: %q", i, stmt.StartLine, stmt.SQL)
		}
	}
}

func TestExtract_EmptyStatements(t *testing.T) {
	input := "SELECT 1;;\nSELECT 2;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(stmts))
	}
}

func TestExtract_StartLineTracking(t *testing.T) {
	input := "-- comment\n\nSELECT 1;\n\nSELECT\n  2;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(stmts))
	}
	// psql drops the comment before the statement, which starts on line 3.
	if stmts[0].StartLine != 3 {
		t.Errorf("stmt[0].StartLine = %d, want 3", stmts[0].StartLine)
	}
	if stmts[0].SQL != "SELECT 1" {
		t.Errorf("stmt[0] = %q, want %q", stmts[0].SQL, "SELECT 1")
	}
	if stmts[1].StartLine != 5 {
		t.Errorf("stmt[1].StartLine = %d, want 5", stmts[1].StartLine)
	}
}

func TestExtract_OnlyComments(t *testing.T) {
	input := "-- just a comment\n-- another comment"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 0 {
		t.Fatalf("expected 0 statements, got %d: %v", len(stmts), stmtsSQL(stmts))
	}
}

func TestExtract_DollarSignParam(t *testing.T) {
	// $1 is a parameter, not a dollar-quote
	input := "PREPARE p AS SELECT $1;"
	stmts := ExtractStatements("test.sql", []byte(input))
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
}

// Smoke tests on real PG regression files
func TestExtract_RealSelectFile(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "sql", "select.sql"))
	if err != nil {
		t.Fatal(err)
	}
	stmts := ExtractStatements("select.sql", content)
	if len(stmts) == 0 {
		t.Fatal("extracted 0 statements from select.sql")
	}
	t.Logf("select.sql: %d statements extracted", len(stmts))
}

func TestExtract_RealCopyFile(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "sql", "copy.sql"))
	if err != nil {
		t.Fatal(err)
	}
	stmts := ExtractStatements("copy.sql", content)
	if len(stmts) == 0 {
		t.Fatal("extracted 0 statements from copy.sql")
	}
	// Verify no COPY data lines leaked through as statements
	for i, s := range stmts {
		upper := stmtUpper(s.SQL)
		// Data lines would be like "1\t2" which is not valid SQL keyword start
		if len(upper) > 0 && upper[0] >= '0' && upper[0] <= '9' {
			// Could be a legitimate expression, but flag for review
			t.Logf("  stmt[%d] line %d starts with digit: %.80s", i, s.StartLine, s.SQL)
		}
	}
	t.Logf("copy.sql: %d statements extracted", len(stmts))
}

func TestExtract_RealPlpgsqlFile(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "sql", "plpgsql.sql"))
	if err != nil {
		t.Fatal(err)
	}
	stmts := ExtractStatements("plpgsql.sql", content)
	if len(stmts) == 0 {
		t.Fatal("extracted 0 statements from plpgsql.sql")
	}
	// Verify dollar-quoted function bodies are not split
	for i, s := range stmts {
		if containsDollarQuoteStart(s.SQL) && !containsDollarQuoteEnd(s.SQL) {
			t.Errorf("stmt[%d] line %d has unmatched dollar quote: %.200s", i, s.StartLine, s.SQL)
		}
	}
	t.Logf("plpgsql.sql: %d statements extracted", len(stmts))
}

// Helper functions

func stmtsSQL(stmts []ExtractedStmt) []string {
	result := make([]string, len(stmts))
	for i, s := range stmts {
		if len(s.SQL) > 80 {
			result[i] = s.SQL[:80] + "..."
		} else {
			result[i] = s.SQL
		}
	}
	return result
}

func stmtUpper(s string) string {
	if len(s) > 100 {
		s = s[:100]
	}
	r := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			r[i] = c - 32
		} else {
			r[i] = c
		}
	}
	return string(r)
}

func containsDollarQuoteStart(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '$' {
			tag := tryParseDollarTagStr(s, i)
			if tag != "" {
				return true
			}
		}
	}
	return false
}

// TestContainsPsqlVariable tests detection of psql variable interpolation.
func TestContainsPsqlVariable(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want bool
	}{
		// Negative cases: no psql variables
		{"plain SELECT", "SELECT 1", false},
		{"type cast", "SELECT 1::int", false},
		{"double type cast", "SELECT '2024-01-01'::date::text", false},
		{"plpgsql assignment", "SELECT x := 5", false},
		{"JSON string", `SELECT '{"key": "value"}'`, false},
		{"no colon", "SELECT * FROM t WHERE id = 1", false},
		{"colon in single-quoted string", "SELECT 'a:b'", false},
		{"colon in dollar-quoted string", "SELECT $$ :varname $$", false},
		{"colon in double-quoted identifier", `SELECT ":col" FROM t`, false},
		{"colon in line comment", "SELECT 1 -- :varname", false},
		{"colon in block comment", "SELECT /* :varname */ 1", false},
		{"colon before digit", "SELECT $1::int", false},

		// Positive cases: psql variables
		{"simple variable", "SELECT :varname", true},
		{"quoted variable", "SELECT :'filename'", true},
		{"double-quoted variable", `SELECT :"tablename"`, true},
		{"variable in VALUES", "INSERT INTO t VALUES (:x, :y)", true},
		{"variable after cast", "SELECT 1::int + :offset", true},
		{"underscore variable", "SELECT :_myvar", true},
		{"variable at start", ":varname", true},
		{"mixed variable", "SELECT :var FROM t WHERE x = 1::int", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ContainsPsqlVariable(tt.sql)
			if got != tt.want {
				t.Errorf("ContainsPsqlVariable(%q) = %v, want %v", tt.sql, got, tt.want)
			}
		})
	}
}

func TestBackslashCommandHandling(t *testing.T) {
	content := []byte("\\set varname value\nSELECT 1;\n\\getenv envvar PG_LIBDIR\nSELECT 2;\n\\lo_import 'file.txt'\nSELECT 3;\n")
	stmts := ExtractStatements("test.sql", content)
	var sqlStmts []string
	for _, s := range stmts {
		if s.SQL != "" {
			sqlStmts = append(sqlStmts, s.SQL)
		}
	}
	if len(sqlStmts) != 3 {
		t.Fatalf("expected 3 statements, got %d: %v", len(sqlStmts), sqlStmts)
	}
}

func TestBackslashCommandEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantSQL []string
	}{
		{
			name:    "gset terminates statement",
			input:   "SELECT 1 AS x \\gset\nSELECT 2;\n",
			wantSQL: []string{"SELECT 1 AS x", "SELECT 2"},
		},
		{
			name:    "gset on own line terminates statement",
			input:   "SELECT 1 AS x\n\\gset\nSELECT 2;\n",
			wantSQL: []string{"SELECT 1 AS x", "SELECT 2"},
		},
		{
			name:    "gdesc terminates statement",
			input:   "SELECT 1 \\gdesc\nSELECT 2;\n",
			wantSQL: []string{"SELECT 1", "SELECT 2"},
		},
		{
			name:    "gexec terminates statement",
			input:   "SELECT 'SELECT 1' \\gexec\nSELECT 2;\n",
			wantSQL: []string{"SELECT 'SELECT 1'", "SELECT 2"},
		},
		{
			name:    "gx terminates statement",
			input:   "SELECT 1 \\gx\nSELECT 2;\n",
			wantSQL: []string{"SELECT 1", "SELECT 2"},
		},
		{
			name:    "crosstabview terminates statement",
			input:   "SELECT 1, 2 \\crosstabview\nSELECT 3;\n",
			wantSQL: []string{"SELECT 1, 2", "SELECT 3"},
		},
		{
			name:    "copy metacommand skipped",
			input:   "\\copy t FROM 'file.csv'\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "echo metacommand skipped",
			input:   "\\echo 'hello world'\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "dt metacommand skipped",
			input:   "\\dt\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "d metacommand skipped",
			input:   "\\d mytable\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "pset metacommand skipped",
			input:   "\\pset format unaligned\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "if metacommand skipped",
			input:   "\\if false\n\\endif\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "multiple consecutive backslash commands",
			input:   "\\set a 1\n\\set b 2\n\\set c 3\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "backslash command with leading whitespace",
			input:   "  \\set varname value\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "backslash command with tab indent",
			input:   "\t\\set varname value\nSELECT 1;\n",
			wantSQL: []string{"SELECT 1"},
		},
		{
			name:    "backslash in string literal not treated as metacommand",
			input:   "SELECT E'\\n';\n",
			wantSQL: []string{"SELECT E'\\n'"},
		},
		{
			name:    "g terminates statement",
			input:   "SELECT 1 \\g\nSELECT 2;\n",
			wantSQL: []string{"SELECT 1", "SELECT 2"},
		},
		{
			name:    "only backslash commands produce no statements",
			input:   "\\set a 1\n\\set b 2\n",
			wantSQL: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmts := ExtractStatements("test.sql", []byte(tt.input))
			var gotSQL []string
			for _, s := range stmts {
				if s.SQL != "" {
					gotSQL = append(gotSQL, s.SQL)
				}
			}
			if len(gotSQL) != len(tt.wantSQL) {
				t.Fatalf("expected %d statements, got %d: %v", len(tt.wantSQL), len(gotSQL), gotSQL)
			}
			for i, want := range tt.wantSQL {
				if gotSQL[i] != want {
					t.Errorf("stmt[%d] = %q, want %q", i, gotSQL[i], want)
				}
			}
		})
	}
}

func containsDollarQuoteEnd(s string) bool {
	// Simple check: count dollar tags - they should be even
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '$' {
			tag := tryParseDollarTagStr(s, i)
			if tag != "" {
				count++
				i += len(tag) - 1
			}
		}
	}
	return count%2 == 0
}

func TestReplacePsqlVariables(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		want     string
		replaced bool
	}{
		{"no var", "SELECT 1", "SELECT 1", false},
		{"simple var", "SELECT :var", "SELECT psql_var", true},
		{"quoted var", "SELECT :'var'", "SELECT 'psql_var'", true},
		{"double-quoted var", `SELECT :"var"`, `SELECT "psql_var"`, true},
		{"mixed vars", `SELECT :a, :'b', :"c"`, `SELECT psql_var, 'psql_var', "psql_var"`, true},
		{"assignment skip", "SELECT x := 1", "SELECT x := 1", false},
		{"cast skip", "SELECT x::int", "SELECT x::int", false},
		{"string skip", "SELECT ':var'", "SELECT ':var'", false},
		{"comment skip", "SELECT 1 -- :var", "SELECT 1 -- :var", false},
		{"var with suffix", "SELECT :my_var", "SELECT psql_var", true},
		{"var mid-statement", "SELECT * FROM :tablename WHERE x = :val", "SELECT * FROM psql_var WHERE x = psql_var", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, replaced := ReplacePsqlVariables(tt.sql)
			if replaced != tt.replaced {
				t.Errorf("ReplacePsqlVariables(%q) replaced = %v, want %v", tt.sql, replaced, tt.replaced)
			}
			if got != tt.want {
				t.Errorf("ReplacePsqlVariables(%q) = %q, want %q", tt.sql, got, tt.want)
			}
		})
	}
}

// TestExtract_PsqlSends holds the splitter to what psql sends the server for
// scripts of the regression suite that use psql's metacommands. Each input
// is taken from testdata/sql, with the file named.
func TestExtract_PsqlSends(t *testing.T) {
	for _, c := range []struct {
		name  string
		input string
		want  []string
	}{
		{
			// psql_pipeline.sql: \bind sets parameters, \sendpipeline and
			// \parse send the query buffer.
			name:  "pipeline",
			input: "\\startpipeline\nSELECT $1 \\bind 'val1' \\sendpipeline\nSELECT $1, $2 \\parse stmt3\n\\bind_named stmt3 1 2 \\sendpipeline\n\\endpipeline\nSELECT 2;",
			want:  []string{"SELECT $1", "SELECT $1, $2", "SELECT 2"},
		},
		{
			// rules.sql: \r empties the query buffer, so the text before it
			// is never sent.
			name:  "reset",
			input: "** Remember the delete rule on rtest_v1\n\\p\n\\r\ndelete from rtest_v1 where b = 12;",
			want:  []string{"delete from rtest_v1 where b = 12"},
		},
		{
			// psql.sql: a branch that does not run sends nothing.
			name:  "branches",
			input: "\\if true\n  select 'okay';\n\\else\n  not okay;\n\\endif\n\\if false\n  select 'no';\n\\elif yes\n  select 'yes';\n\\else\n  select 'else';\n\\endif",
			want:  []string{"select 'okay'", "select 'yes'"},
		},
		{
			// psql.sql: the text a branch that does not run adds to a query
			// is dropped, and so are its parentheses.
			name:  "branches inside a query",
			input: "select\n  \\if true\n    42\n  \\else\n    (bogus\n  \\endif\n  forty_two;",
			want:  []string{"select\n  \n    42\n    forty_two"},
		},
		{
			// psql.sql: \\ ends the metacommands, and psql reads SQL again.
			name:  "branches on one line",
			input: "select \\if false \\\\ (bogus \\else \\\\ 42 \\endif \\\\ forty_two;",
			want:  []string{"select  42  forty_two"},
		},
		{
			// psql.sql: the END in a branch that does not run does not
			// close BEGIN ATOMIC.
			name:  "BEGIN ATOMIC across a branch",
			input: "create function silly_function(int) returns int\nbegin atomic select $1;\n\\if false\nend\n\\endif\n;\nend;\nselect 1;",
			want:  []string{"create function silly_function(int) returns int\nbegin atomic select $1;\n;\nend", "select 1"},
		},
		{
			// psql.sql: a command whose argument is the rest of the line
			// eats a backslash in it, \endif included.
			name:  "whole-line argument",
			input: "\\if false\n\t\\! whole_line \\endif\n\t\\w |/no/such/file \\else\n\tselect 'no';\n\\else\n\tselect 'yes';\n\\endif",
			want:  []string{"select 'yes'"},
		},
		{
			// tsearch.sql: \copy FROM stdin is followed by its data.
			name:  "\\copy data",
			input: "\\copy test_tsquery from stdin\n'New York'\tnew <-> york\n\\.\nALTER TABLE test_tsquery ADD COLUMN keyword tsquery;",
			want:  []string{"ALTER TABLE test_tsquery ADD COLUMN keyword tsquery"},
		},
		{
			// strings.sql: with standard_conforming_strings off, a
			// backslash escapes a quote in a plain string, and not in U&''.
			name:  "standard_conforming_strings off",
			input: "set standard_conforming_strings = off;\nselect 'a\\\\b\\'cd' as f2;\nSELECT U&' \\' UESCAPE '!' AS \"tricky\";\nreset standard_conforming_strings;\nselect 'abcd\\'   as f4;",
			want:  []string{"set standard_conforming_strings = off", "select 'a\\\\b\\'cd' as f2", "SELECT U&' \\' UESCAPE '!' AS \"tricky\"", "reset standard_conforming_strings", "select 'abcd\\'   as f4"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, s := range ExtractStatements("test.sql", []byte(c.input)) {
				got = append(got, s.SQL)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

// TestReplacePsqlVariablesDefinedTest holds :{?name}, psql's test of whether
// a variable is set (psql.sql), to a placeholder.
func TestReplacePsqlVariablesDefinedTest(t *testing.T) {
	got, replaced := ReplacePsqlVariables("SELECT NOT :{?no_such_var} AS no_such_var_is_not_defined")
	if want := "SELECT NOT psql_var AS no_such_var_is_not_defined"; got != want || !replaced {
		t.Errorf("got %q, %v; want %q, true", got, replaced, want)
	}
}
