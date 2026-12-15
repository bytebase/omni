package ast

import "testing"

func TestLocMethods(t *testing.T) {
	if !(Loc{Start: 1, End: 3}).IsValid() {
		t.Fatal("expected loc with non-negative start/end to be valid")
	}
	if (Loc{Start: 1, End: -1}).IsValid() {
		t.Fatal("expected loc with negative end to be invalid")
	}
	if got := (Loc{Start: 4, End: 8}).Merge(Loc{Start: 1, End: 5}); got != (Loc{Start: 1, End: 8}) {
		t.Fatalf("Merge = %+v, want {Start:1 End:8}", got)
	}
}

func TestNodeLocExpressions(t *testing.T) {
	tests := []struct {
		name string
		node Node
		want Loc
	}{
		{"BinaryExpr", &BinaryExpr{Loc: Loc{Start: 1, End: 2}}, Loc{Start: 1, End: 2}},
		{"FuncCallExpr", &FuncCallExpr{Loc: Loc{Start: 2, End: 5}}, Loc{Start: 2, End: 5}},
		{"DatePart", &DatePart{Loc: Loc{Start: 2, End: 6}}, Loc{Start: 2, End: 6}},
		{"NextValueForExpr", &NextValueForExpr{Loc: Loc{Start: 2, End: 7}}, Loc{Start: 2, End: 7}},
		{"ParseExpr", &ParseExpr{Loc: Loc{Start: 2, End: 8}}, Loc{Start: 2, End: 8}},
		{"JsonKeyValueExpr", &JsonKeyValueExpr{Loc: Loc{Start: 2, End: 9}}, Loc{Start: 2, End: 9}},
		{"ColumnRef", &ColumnRef{Loc: Loc{Start: 3, End: 4}}, Loc{Start: 3, End: 4}},
		{"LikeExpr", &LikeExpr{Loc: Loc{Start: 4, End: 9}}, Loc{Start: 4, End: 9}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NodeLoc(tt.node); got != tt.want {
				t.Fatalf("NodeLoc = %+v, want %+v", got, tt.want)
			}
		})
	}
}
