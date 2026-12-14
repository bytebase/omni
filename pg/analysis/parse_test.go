package analysis

import (
	"os"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/ast"
)

func TestParseStatements(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantCount int
		checks    func(t *testing.T, stmts []analysis.ParsedStatement)
	}{
		{
			name:      "single SELECT",
			sql:       "SELECT 1",
			wantCount: 1,
			checks: func(t *testing.T, stmts []analysis.ParsedStatement) {
				s := stmts[0]
				if s.Text != "SELECT 1" {
					t.Errorf("text = %q, want %q", s.Text, "SELECT 1")
				}
				if _, ok := s.Node.(*ast.SelectStmt); !ok {
					t.Errorf("node type = %T, want *ast.SelectStmt", s.Node)
				}
				if s.Start != 0 || s.End != 8 {
					t.Errorf("byte range = [%d,%d), want [0,8)", s.Start, s.End)
				}
			},
		},
		{
			name:      "two statements with semicolons",
			sql:       "SELECT 1; SELECT 2;",
			wantCount: 2,
			checks: func(t *testing.T, stmts []analysis.ParsedStatement) {
				if stmts[0].Text != "SELECT 1;" {
					t.Errorf("stmt[0].text = %q, want %q", stmts[0].Text, "SELECT 1;")
				}
				if stmts[1].Text != " SELECT 2;" {
					t.Errorf("stmt[1].text = %q, want %q", stmts[1].Text, " SELECT 2;")
				}
				if stmts[1].Start != 9 {
					t.Errorf("stmt[1].Start = %d, want 9", stmts[1].Start)
				}
			},
		},
		{
			name:      "multiline",
			sql:       "SELECT\n  1;\nSELECT\n  2;",
			wantCount: 2,
			checks: func(t *testing.T, stmts []analysis.ParsedStatement) {
				if stmts[1].Text != "\nSELECT\n  2;" {
					t.Errorf("stmt[1].text = %q, want %q", stmts[1].Text, "\nSELECT\n  2;")
				}
			},
		},
		{
			name:      "CREATE TABLE",
			sql:       "CREATE TABLE t (id int);",
			wantCount: 1,
			checks: func(t *testing.T, stmts []analysis.ParsedStatement) {
				if _, ok := stmts[0].Node.(*ast.CreateStmt); !ok {
					t.Errorf("node type = %T, want *ast.CreateStmt", stmts[0].Node)
				}
			},
		},
		{
			name:      "empty input",
			sql:       "",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmts, err := parseStatements(tt.sql)
			if err != nil {
				t.Fatalf("parseStatements(%q) error: %v", tt.sql, err)
			}
			if len(stmts) != tt.wantCount {
				t.Fatalf("parseStatements(%q) got %d statements, want %d", tt.sql, len(stmts), tt.wantCount)
			}
			if tt.checks != nil {
				tt.checks(t, stmts)
			}
		})
	}
}

func TestParseStatementsError(t *testing.T) {
	// A lexer failure that begins a statement is an error too.
	for _, sql := range []string{"SELECTT FROM", "'unterminated", "SELECT 1; /* unterminated", `SELECT 1; "abc`, "SELECT 1; $$abc"} {
		if stmts, err := parseStatements(sql); err == nil {
			t.Errorf("parseStatements(%q) returned %d statements and no error", sql, len(stmts))
		}
	}
}

// TestParseCopyInlineDataPipeline verifies the whole-script parse on the
// pg_dump plain-format shape: statement texts reconstruct the input
// losslessly and the COPY statement's text includes its inline data block.
func TestParseCopyInlineDataPipeline(t *testing.T) {
	sql := "COPY t (a, b) FROM stdin;\nx;y\t1\n\\N\t2\n\\.\nSELECT 1;"
	stmts, err := parseStatements(sql)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(stmts))
	}
	var rebuilt string
	for _, s := range stmts {
		rebuilt += s.Text
	}
	if rebuilt != sql {
		t.Fatalf("statement texts do not reconstruct input:\ngot  %q\nwant %q", rebuilt, sql)
	}
	if !strings.HasSuffix(stmts[0].Text, "\\.\n") {
		t.Fatalf("COPY statement text %q does not include its data block", stmts[0].Text)
	}
	if stmts[1].Text != "SELECT 1;" {
		t.Fatalf("second statement text = %q, want %q", stmts[1].Text, "SELECT 1;")
	}
}

// TestParseRealPgDumpPipeline runs the committed real pg_dump 17.7 output
// (verbatim, including \restrict/\unrestrict bracket lines — corpus rule
// C19) through the whole-script parse: zero errors and all statements
// recovered.
func TestParseRealPgDumpPipeline(t *testing.T) {
	data, err := os.ReadFile("../testdata/pg_dump_17_restrict.sql")
	if err != nil {
		t.Fatalf("read dump: %v", err)
	}
	stmts, err := parseStatements(string(data))
	if err != nil {
		t.Fatalf("pipeline failed on real pg_dump output: %v", err)
	}
	if len(stmts) != 18 {
		t.Fatalf("expected 18 statements, got %d", len(stmts))
	}
	// COPY inline data must ride along inside its statement.
	foundCopy := false
	for _, s := range stmts {
		if cs, ok := s.Node.(*ast.CopyStmt); ok && cs.InlineData != "" {
			foundCopy = true
		}
	}
	if !foundCopy {
		t.Fatal("no COPY statement with inline data found in dump")
	}
}

// TestParseCommentSweepFollowups pins the parse-layer halves of the review
// sweep fixes: BOM'd scripts parse (psql strips the BOM), and same-line SQL
// after a COPY statement stays a real statement instead of being swallowed
// into InlineData.
func TestParseCommentSweepFollowups(t *testing.T) {
	t.Run("BOM script parses", func(t *testing.T) {
		stmts, err := parseStatements("\xEF\xBB\xBFSELECT 1;")
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}
		if len(stmts) != 1 {
			t.Fatalf("expected 1 statement, got %d", len(stmts))
		}
	})

	t.Run("BOM copy pipeline", func(t *testing.T) {
		stmts, err := parseStatements("\xEF\xBB\xBFCOPY t FROM stdin;\na\t1\n\\.\nSELECT 2;")
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}
		if len(stmts) != 2 {
			t.Fatalf("expected 2 statements, got %d", len(stmts))
		}
	})

	t.Run("same-line SQL after copy is not swallowed", func(t *testing.T) {
		stmts, err := parseStatements("COPY t FROM stdin; SELECT 42;")
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}
		if len(stmts) != 2 {
			t.Fatalf("expected 2 statements, got %d: the trailing SELECT must stay a statement", len(stmts))
		}
	})
}

// TestParseMetacommandAnywhere pins parse-layer metacommand handling under
// the D7 anywhere rule: the lexer consumes backslash+letter through end of
// line like a comment, so metacommands work at statement boundaries, at
// byte zero, and mid-statement (engine-verified: psql executes \echo
// mid-buffer and the SQL continues around it).
func TestParseMetacommandAnywhere(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  int
	}{
		{"byte-zero header", "\\restrict abc\nSELECT 1;", 1},
		{"mid-statement metacommand", "SELECT\n\\echo hi\n1;", 1},
		{"mid-line after semicolon", "SELECT 1; \\echo mid\nSELECT 2;", 2},
		{"metacommand only", "\\restrict abc\n", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stmts, err := parseStatements(tc.input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			if len(stmts) != tc.want {
				t.Fatalf("got %d statements, want %d", len(stmts), tc.want)
			}
		})
	}
}
