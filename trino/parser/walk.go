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
// struct or a pointer to it. Run go generate ./trino/ast after changing either
// package's tree types.
//
// PrepareStmt.Statement is not visited, nor is a body the tree keeps as text
// alone: ShowStmt.QueryText, and SubqueryExpr.RawText where Query is nil.
//
// The walk keeps its own stack, so the tree's height does not matter to the Go
// stack.
func Inspect(root any, visit func(node any) bool) {
	var buf [16]any
	stack := pushNode(buf[:0], root)
	slices.Reverse(stack)
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visit(node) {
			first := len(stack)
			stack = appendChildren(stack, node)
			slices.Reverse(stack[first:])
		}
	}
}

// Only the root and interface fields have an unknown representation.
// Keep pointers to addressable nodes, including elements of value slices.
func pushNode(stack []any, root any) []any {
	eachTreeNode(reflect.ValueOf(root), func(node reflect.Value) {
		if !node.CanAddr() {
			copied := reflect.New(node.Type()).Elem()
			copied.Set(node)
			node = copied
		}
		stack = append(stack, node.Addr().Interface())
	})
	return stack
}
