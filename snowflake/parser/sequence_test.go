package parser

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func mustAlterSequence(t *testing.T, input string) *ast.AlterSequenceStmt {
	t.Helper()
	node := mustParseOne(t, input)
	stmt, ok := node.(*ast.AlterSequenceStmt)
	if !ok {
		t.Fatalf("parse %q: got %T, want *ast.AlterSequenceStmt", input, node)
	}
	return stmt
}

func TestParseSequence(t *testing.T) {
	num := func(n *int64) string {
		if n == nil {
			return "-"
		}
		return strconv.FormatInt(*n, 10)
	}
	clauses := func(c ast.SequenceClauses) string {
		order := "-"
		if c.Order != nil {
			order = map[bool]string{true: "ORDER", false: "NOORDER"}[*c.Order]
		}
		return strings.TrimSpace(num(c.Start) + " " + num(c.Increment) + " " + order + " " + optionsText(c.Options))
	}
	// Each statement's START, INCREMENT, order and properties.
	for in, want := range map[string]string{
		"CREATE SEQUENCE s": "- - -",
		"CREATE OR REPLACE SEQUENCE s START = 1 INCREMENT = 5":                                 "1 5 -",
		"CREATE SEQUENCE IF NOT EXISTS s WITH START 100 INCREMENT 2":                           "100 2 -",
		"CREATE SEQUENCE s START WITH 100 INCREMENT BY -5":                                     "100 -5 -",
		"CREATE SEQUENCE s START = -1 INCREMENT = 2":                                           "-1 2 -",
		"CREATE SEQUENCE s START 1 INCREMENT 1 ORDER COMMENT = 'c'":                            "1 1 ORDER COMMENT = 'c'",
		"CREATE SEQUENCE db.sch.s WITH START WITH = 5 INCREMENT BY = 10 NOORDER COMMENT = 'x'": "5 10 NOORDER COMMENT = 'x'",
		"ALTER SEQUENCE s INCREMENT BY 5":                                                      "- 5 -",
		"ALTER SEQUENCE s SET INCREMENT BY = 10":                                               "- 10 -",
		"ALTER SEQUENCE IF EXISTS s SET ORDER COMMENT = 'hi'":                                  "- - ORDER COMMENT = 'hi'",
		"ALTER SEQUENCE s SET NOORDER":                                                         "- - NOORDER",
	} {
		got := ""
		switch s := mustParseOne(t, in).(type) {
		case *ast.CreateSequenceStmt:
			got = clauses(s.SequenceClauses)
		case *ast.AlterSequenceStmt:
			if s.Action != ast.AlterSequenceSet {
				t.Errorf("%q: Action = %v", in, s.Action)
			}
			got = clauses(s.SequenceClauses)
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if s := mustAlterSequence(t, "ALTER SEQUENCE IF EXISTS s RENAME TO s2"); !s.IfExists || s.Action != ast.AlterSequenceRename || s.NewName.String() != "s2" {
		t.Errorf("rename: %+v", s)
	}
	if s := mustAlterSequence(t, "ALTER SEQUENCE s UNSET COMMENT"); s.Action != ast.AlterSequenceUnset || strings.Join(s.UnsetProps, ",") != "COMMENT" {
		t.Errorf("unset: %+v", s)
	}
	for _, in := range []string{
		"CREATE SEQUENCE",
		"CREATE SEQUENCE 123",
		"CREATE SEQUENCE s START",
		"CREATE SEQUENCE s INCREMENT",
		"CREATE SEQUENCE s START = 'abc'",
		"CREATE SEQUENCE s COMMENT 'x'",
		"ALTER SEQUENCE s SET",
		"ALTER SEQUENCE s RENAME s2",
		"ALTER SEQUENCE s FROBNICATE",
		"ALTER SEQUENCE s SET INCREMENT BY",
	} {
		mustNotParse(t, in)
	}
}

// ---------------------------------------------------------------------------
// Official docs corpus — every CREATE SEQUENCE statement in the create-sequence
// corpus directory must parse with zero errors to *ast.CreateSequenceStmt. The
// official docs are the authoritative oracle (truth1). Interleaved statements
// owned by other DAG nodes (SELECT / INSERT / CREATE TABLE) are skipped.
// ---------------------------------------------------------------------------

func TestSequence_OfficialCorpus(t *testing.T) {
	dir := "testdata/official/create-sequence"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read corpus dir %s: %v", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			assertOwnedCreateParses(t, string(data), "SEQUENCE", func(n ast.Node) bool {
				_, ok := n.(*ast.CreateSequenceStmt)
				return ok
			})
		})
	}
}

// ---------------------------------------------------------------------------
// Walker integration — the sequence nodes must be reachable by ast.Inspect and
// visit their name (+ rename target) children.
// ---------------------------------------------------------------------------

func TestSequence_WalkerVisitsChildren(t *testing.T) {
	cases := []string{
		"CREATE SEQUENCE s START 1 INCREMENT 1",
		"ALTER SEQUENCE s RENAME TO s2",
		"ALTER SEQUENCE s SET COMMENT = 'x'",
	}
	for _, input := range cases {
		t.Run(input, func(t *testing.T) {
			node := mustParseOne(t, input)
			count := 0
			ast.Inspect(node, func(n ast.Node) bool {
				if n != nil {
					count++
				}
				return true
			})
			if count < 2 {
				t.Errorf("Inspect visited %d nodes, want >= 2 (root + name)", count)
			}
		})
	}
}
