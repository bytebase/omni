package parser

import (
	"reflect"
	"slices"
)

// Inspect calls visit for root and every node under it, a node before those
// its fields hold, in the order the fields declare them. It does not go under
// a node visit returns false for. root is a node or a slice of nodes.
//
// The nodes are treeHeight's: every struct of this package and trino/ast that
// an exported field reaches, among them the ones that are no ast.Node, such as
// SelectItem. visit gets a pointer to the struct, whether the tree holds the
// struct or a pointer to it. A new node type or field is visited with no
// change here.
//
// PrepareStmt.Statement is not visited, nor is a body the tree keeps as text
// alone: ShowStmt.QueryText, and SubqueryExpr.RawText where Query is nil.
//
// The walk keeps its own stack, so the tree's height does not matter to the Go
// stack.
func Inspect(root any, visit func(node any) bool) {
	var stack []reflect.Value
	push := func(v reflect.Value) {
		eachTreeNode(v, func(node reflect.Value) { stack = append(stack, node) })
	}
	push(reflect.ValueOf(root))
	slices.Reverse(stack)
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if !node.CanAddr() {
			// An interface that holds the struct itself.
			copied := reflect.New(node.Type()).Elem()
			copied.Set(node)
			node = copied
		}
		if !visit(node.Addr().Interface()) {
			continue
		}
		first := len(stack)
		for _, i := range treeChildFields(node.Type()) {
			push(node.Field(i))
		}
		slices.Reverse(stack[first:])
	}
}
