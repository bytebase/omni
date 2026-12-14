package parsertest

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/mongo/ast"
	"github.com/bytebase/omni/mongo/parser"
)

func TestStatementEnd(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{`db.users.find({name: "alice"})`, []string{`db.users.find({name: "alice"})`}},
		{"show dbs\nshow collections", []string{"show dbs", "show collections"}},
		{"show dbs; show collections", []string{"show dbs;", "show collections"}},
		{"db.c.find() \n ; show dbs", []string{"db.c.find() \n ;", "show dbs"}},
	} {
		nodes, err := parser.Parse(tc.input)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tc.input, err)
		}
		var got []string
		for _, node := range nodes {
			got = append(got, tc.input[node.GetLoc().Start:parser.StatementEnd(tc.input, node)])
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("statements of %q = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestPositionDocumentNodes(t *testing.T) {
	input := `db.c.find({k: "v"})`
	cs := mustParse(t, input).(*ast.CollectionStatement)
	if len(cs.Args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(cs.Args))
	}

	doc, ok := cs.Args[0].(*ast.Document)
	if !ok {
		t.Fatalf("expected *ast.Document, got %T", cs.Args[0])
	}

	// Document starts at '{' which is at index 10: db.c.find(
	expectedStart := 10
	if doc.Loc.Start != expectedStart {
		t.Errorf("expected doc start=%d, got %d", expectedStart, doc.Loc.Start)
	}

	// {k: "v"} — '}' is at index 17, End is exclusive = 18
	expectedEnd := 18
	if doc.Loc.End != expectedEnd {
		t.Errorf("expected doc end=%d, got %d", expectedEnd, doc.Loc.End)
	}
}

func TestPositionArrayNodes(t *testing.T) {
	input := `db.c.insert([1, 2, 3])`
	cs := mustParse(t, input).(*ast.CollectionStatement)
	if len(cs.Args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(cs.Args))
	}

	arr, ok := cs.Args[0].(*ast.Array)
	if !ok {
		t.Fatalf("expected *ast.Array, got %T", cs.Args[0])
	}

	// Array starts at '[' at index 12
	if arr.Loc.Start != 12 {
		t.Errorf("expected array start=12, got %d", arr.Loc.Start)
	}
	// Array ends after ']' at index 21, so End=21
	if arr.Loc.End != 21 {
		t.Errorf("expected array end=21, got %d", arr.Loc.End)
	}
}

func TestPositionStatementLoc(t *testing.T) {
	// Verify the AST node's own Loc matches what we expect
	input := `db.users.find()`
	node := mustParse(t, input)
	loc := node.GetLoc()
	if loc.Start != 0 {
		t.Errorf("expected loc.Start=0, got %d", loc.Start)
	}
	if loc.End != len(input) {
		t.Errorf("expected loc.End=%d, got %d", len(input), loc.End)
	}
}
