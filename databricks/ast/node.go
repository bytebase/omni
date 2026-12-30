// Package ast is the syntax tree of a Databricks SQL query.
//
// It holds what decides a query's rows and columns: its queries, relations and
// expressions. What names no column is parsed and left out: hints, samples, table
// versions, options, watermarks and window frames. So are the parentheses
// around an expression, a query and a relation without an alias: the shape of
// the tree says how the text groups.
//
// Names are unquoted and keep their case. A name is nil, or an empty string,
// where an IDENTIFIER clause computes it from more than string literals.
package ast

// Node is a node of the tree. A type implements it by embedding Loc.
type Node interface {
	GetLoc() Loc
}

// Loc is a range of bytes in the text given to the parser: Start is inclusive,
// and End, exclusive, is where the node's last token ends. Unknown is -1.
type Loc struct {
	Start int
	End   int
}

// GetLoc makes every type that embeds Loc a Node.
func (l Loc) GetLoc() Loc { return l }

// NodeLoc returns the range of n, unknown for a nil n.
func NodeLoc(n Node) Loc {
	if n == nil {
		return Loc{Start: -1, End: -1}
	}
	return n.GetLoc()
}
