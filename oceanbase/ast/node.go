// Package ast defines MySQL parse tree node types.
package ast

// Node is the interface implemented by all MySQL parse tree nodes.
type Node interface {
	// GetLoc returns the node's source range. A node type implements it by
	// embedding Loc.
	GetLoc() Loc
}

// ExprNode is the interface for expression nodes.
type ExprNode interface {
	Node
	exprNode()
}

// TableExpr is the interface for table reference nodes in FROM clauses.
type TableExpr interface {
	Node
	tableExpr()
}

// StmtNode is the interface for statement nodes.
type StmtNode interface {
	Node
	stmtNode()
}

// Loc is a node's source range as byte offsets into the text given to the
// parser. Start is the offset of the node's first token; End is exclusive
// and is the end of its last token, so it never covers the whitespace or
// comments that follow. A location that is not known is NoLoc(), never the
// zero value.
type Loc struct {
	Start int // inclusive start byte offset (-1 if unknown)
	End   int // exclusive end byte offset (-1 if unknown)
}

// GetLoc makes every type that embeds Loc a Node.
func (l Loc) GetLoc() Loc { return l }

// NoLoc returns a Loc with both Start and End set to -1 (unknown).
func NoLoc() Loc {
	return Loc{Start: -1, End: -1}
}

// List is a generic list of nodes.
type List struct {
	Items []Node
}

func (*List) GetLoc() Loc { return NoLoc() }

// Len returns the number of items in the list.
func (l *List) Len() int {
	if l == nil {
		return 0
	}
	return len(l.Items)
}

// String represents a string value node.
type String struct {
	Str string
}

func (*String) GetLoc() Loc { return NoLoc() }
