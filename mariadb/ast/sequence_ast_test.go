package ast

import (
	"reflect"
	"testing"
)

// TestSequenceNodesWalkChildren verifies genwalker wired each new node's Node-typed
// children so Walk/Inspect recurses into them (the silent-wrong-lineage guard: a
// missing walk case drops children without error).
func TestSequenceNodesWalkChildren(t *testing.T) {
	tests := []struct {
		name string
		node Node
		want []string
	}{
		{
			name: "create sequence walks name + option exprs",
			node: &CreateSequenceStmt{
				Name:      &TableRef{Name: "s"},
				Start:     &IntLit{Value: 1},
				Increment: &IntLit{Value: 5},
			},
			want: []string{"CreateSequenceStmt", "TableRef", "IntLit"},
		},
		{
			name: "alter sequence walks name + restart_with",
			node: &AlterSequenceStmt{
				Name:        &TableRef{Name: "s"},
				RestartWith: &IntLit{Value: 500},
			},
			want: []string{"AlterSequenceStmt", "TableRef", "IntLit"},
		},
		{
			name: "drop sequence walks each name",
			node: &DropSequenceStmt{
				Sequences: []*TableRef{{Name: "a"}, {Name: "b"}},
			},
			want: []string{"DropSequenceStmt", "TableRef"},
		},
		{
			name: "next value for walks sequence",
			node: &NextValueForExpr{Sequence: &TableRef{Name: "s"}},
			want: []string{"NextValueForExpr", "TableRef"},
		},
		{
			name: "previous value for walks sequence",
			node: &PreviousValueForExpr{Sequence: &TableRef{Name: "s"}},
			want: []string{"PreviousValueForExpr", "TableRef"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			visited := map[string]bool{}
			Inspect(tt.node, func(n Node) bool {
				if n == nil {
					return false
				}
				visited[reflect.TypeOf(n).Elem().Name()] = true
				return true
			})
			for _, w := range tt.want {
				if !visited[w] {
					t.Errorf("expected Walk to visit %s; visited: %v", w, visited)
				}
			}
		})
	}
}
