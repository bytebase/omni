package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift/ast"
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
