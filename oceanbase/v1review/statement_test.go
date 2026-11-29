package v1review

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/parser"
	"github.com/bytebase/omni/v1review"
)

// stmtFinding is a statement rule's finding as the tests compare it: the
// finding with its range replaced by the text the range anchors.
type stmtFinding struct {
	Code      v1review.Code
	Name      string
	Table     string
	Value     string
	Statement int
	Text      string
}

// runStatement parses sql and runs a statement rule over its statements.
func runStatement(t *testing.T, sql string, rule func([]ast.Node) []v1review.Finding) []stmtFinding {
	t.Helper()
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var got []stmtFinding
	for _, f := range rule(list.Items) {
		got = append(got, stmtFinding{f.Code, f.Name, f.Table, f.Value, f.Statement, sql[f.Start:f.End]})
	}
	return got
}

func TestAnchor(t *testing.T) {
	for _, tt := range []struct {
		loc        ast.Loc
		start, end int
	}{
		{ast.Loc{Start: 3, End: 9}, 3, 9},
		{ast.Loc{Start: 3, End: -1}, 3, 3},
		{ast.Loc{Start: 0, End: 0}, 0, 0},
		{ast.Loc{Start: -1, End: 5}, 0, 0},
	} {
		if start, end := anchor(tt.loc); start != tt.start || end != tt.end {
			t.Errorf("anchor(%+v) = %d,%d, want %d,%d", tt.loc, start, end, tt.start, tt.end)
		}
	}
}

func TestDMLStart(t *testing.T) {
	list, err := parser.Parse("SELECT 1;  INSERT INTO t VALUES (1); UPDATE t SET a = 1;  DELETE FROM t")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := make([]int, 0, len(list.Items))
	for _, node := range list.Items {
		got = append(got, DMLStart(node))
	}
	if want := []int{0, 11, 37, 58}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := DMLStart(&ast.DeleteStmt{Loc: ast.Loc{Start: -1, End: -1}}); got != 0 {
		t.Errorf("unknown start: got %d, want 0", got)
	}
}
