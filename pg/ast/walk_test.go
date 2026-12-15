package ast

import (
	"reflect"
	"slices"
	"testing"
)

func TestWalkSelectStmt(t *testing.T) {
	// SELECT a, b FROM t WHERE x > 0
	tree := &SelectStmt{
		TargetList: &List{Items: []Node{
			&ResTarget{Val: &ColumnRef{Fields: &List{Items: []Node{&String{Str: "a"}}}}},
			&ResTarget{Val: &ColumnRef{Fields: &List{Items: []Node{&String{Str: "b"}}}}},
		}},
		FromClause: &List{Items: []Node{
			&RangeVar{Relname: "t"},
		}},
		WhereClause: &A_Expr{
			Kind:  AEXPR_OP,
			Name:  &List{Items: []Node{&String{Str: ">"}}},
			Lexpr: &ColumnRef{Fields: &List{Items: []Node{&String{Str: "x"}}}},
			Rexpr: &A_Const{Val: &Integer{Ival: 0}},
		},
	}

	var tags []reflect.Type
	Inspect(tree, func(n Node) bool {
		if n != nil {
			tags = append(tags, reflect.TypeOf(n))
		}
		return true
	})

	// Should have visited: SelectStmt, List(target), ResTarget, ColumnRef, List, String("a"),
	//   ResTarget, ColumnRef, List, String("b"), List(from), RangeVar,
	//   A_Expr, List(name), String(">"), ColumnRef, List, String("x"), A_Const, Integer
	if len(tags) < 15 {
		t.Errorf("expected at least 15 nodes visited, got %d", len(tags))
	}

	// Check first node is SelectStmt
	if tags[0] != reflect.TypeFor[*SelectStmt]() {
		t.Errorf("first node should be SelectStmt, got %v", tags[0])
	}

	// Verify specific types are present
	tagSet := map[reflect.Type]bool{}
	for _, tag := range tags {
		tagSet[tag] = true
	}
	for _, want := range []reflect.Type{reflect.TypeFor[*SelectStmt](), reflect.TypeFor[*List](), reflect.TypeFor[*ResTarget](), reflect.TypeFor[*ColumnRef](), reflect.TypeFor[*String](), reflect.TypeFor[*RangeVar](), reflect.TypeFor[*A_Expr](), reflect.TypeFor[*A_Const](), reflect.TypeFor[*Integer]()} {
		if !tagSet[want] {
			t.Errorf("expected %v to be visited", want)
		}
	}
}

func TestWalkNestedLists(t *testing.T) {
	// FROM f() holds each function in a list inside RangeFunction.Functions.
	tree := &RangeFunction{Functions: &List{Items: []Node{
		&List{Items: []Node{&FuncCall{Funcname: &List{Items: []Node{&String{Str: "f"}}}}}},
	}}}
	found := false
	Inspect(tree, func(n Node) bool {
		if _, ok := n.(*FuncCall); ok {
			found = true
		}
		return true
	})
	if !found {
		t.Error("the function in a nested list was not visited")
	}
}

func TestWalkBareList(t *testing.T) {
	// A walk started on a List visits the List, then each of its items.
	list := &List{Items: []Node{&String{Str: "a"}, nil, &Integer{Ival: 1}}}
	var visited []reflect.Type
	Inspect(list, func(n Node) bool {
		visited = append(visited, reflect.TypeOf(n))
		return true
	})
	want := []reflect.Type{reflect.TypeFor[*List](), reflect.TypeFor[*String](), reflect.TypeFor[*Integer]()}
	if !slices.Equal(visited, want) {
		t.Errorf("visited %v, want %v", visited, want)
	}
}

func TestWalkNil(t *testing.T) {
	// Should not panic on nil.
	Walk(inspector(func(Node) bool { return true }), nil)
}

func TestInspectPruning(t *testing.T) {
	tree := &SelectStmt{
		TargetList: &List{Items: []Node{
			&ResTarget{Val: &ColumnRef{Fields: &List{Items: []Node{&String{Str: "a"}}}}},
		}},
		WhereClause: &A_Expr{
			Lexpr: &A_Const{Val: &Integer{Ival: 1}},
		},
	}

	// Stop at A_Expr — should not visit its children.
	var visited []reflect.Type
	Inspect(tree, func(n Node) bool {
		if n == nil {
			return false
		}
		visited = append(visited, reflect.TypeOf(n))
		if reflect.TypeOf(n) == reflect.TypeFor[*A_Expr]() {
			return false // prune
		}
		return true
	})

	// A_Const and Integer should NOT be visited (pruned under A_Expr)
	for _, tag := range visited {
		if tag == reflect.TypeFor[*A_Const]() || tag == reflect.TypeFor[*Integer]() {
			t.Errorf("should not have visited %v (pruned)", tag)
		}
	}
	// But A_Expr itself should be visited
	found := false
	for _, tag := range visited {
		if tag == reflect.TypeFor[*A_Expr]() {
			found = true
		}
	}
	if !found {
		t.Error("A_Expr should have been visited")
	}
}

func TestVisitorPostOrder(t *testing.T) {
	tree := &RangeVar{Relname: "t"}

	type event struct {
		typ  reflect.Type
		post bool
	}
	var events []event

	v := &postOrderVisitor{onVisit: func(n Node) {
		if n == nil {
			events = append(events, event{post: true})
		} else {
			events = append(events, event{typ: reflect.TypeOf(n)})
		}
	}}
	Walk(v, tree)

	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].typ != reflect.TypeFor[*RangeVar]() || events[0].post {
		t.Error("first event should be pre-order RangeVar")
	}
	if !events[1].post {
		t.Error("second event should be post-order nil")
	}
}

type postOrderVisitor struct {
	onVisit func(Node)
}

func (v *postOrderVisitor) Visit(node Node) Visitor {
	v.onVisit(node)
	if node != nil {
		return v
	}
	return nil
}

func TestWalkTypedNilListItem(t *testing.T) {
	// A malformed tree may hold a typed nil, such as (*TypeName)(nil), as a
	// List item or in a Node field. Walk must skip it instead of panicking
	// when the generated walker dereferences its fields.
	var nilType *TypeName
	tree := &ObjectWithArgs{
		Objname: &List{Items: []Node{&String{Str: "agg"}}},
		Objargs: &List{Items: []Node{nilType, &TypeName{Names: &List{Items: []Node{&String{Str: "text"}}}}}},
	}
	var visited []reflect.Type
	Inspect(tree, func(n Node) bool {
		if n != nil {
			visited = append(visited, reflect.TypeOf(n))
		}
		return true
	})
	typeNames := 0
	for _, tag := range visited {
		if tag == reflect.TypeFor[*TypeName]() {
			typeNames++
		}
	}
	if typeNames != 1 {
		t.Errorf("expected the one real TypeName to be visited, got %d TypeName visits", typeNames)
	}

	// A typed nil at the root, and in a Node-typed field, must be skipped too.
	Walk(inspector(func(Node) bool { return true }), nilType)
	Inspect(&ResTarget{Val: nilType}, func(Node) bool { return true })
}
