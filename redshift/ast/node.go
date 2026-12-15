// Package nodes defines PostgreSQL parse tree node types.
// These types are designed to be 100% compatible with PostgreSQL's internal representation.
package ast

// Node is the interface implemented by all parse tree nodes.
type Node interface {
	// GetLoc returns the node's source range. A node type implements it by
	// embedding Loc.
	GetLoc() Loc
}

// ParseLoc represents a location in the source text (byte offset).
// -1 means "unknown".
// Deprecated: Use Loc instead for range-based location tracking.
type ParseLoc int

// Loc represents a source location range (byte offsets).
// -1 means "unknown" for either field.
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

// Oid represents a PostgreSQL object identifier.
type Oid uint32

// Constants for special OID values.
const (
	InvalidOid Oid = 0
)

// List represents a PostgreSQL List.
// In PostgreSQL, List is a generic linked list that can hold any node type.
type List struct {
	// In Go, we use a slice instead of a linked list.
	// The element type depends on context.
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

// String represents a PostgreSQL String value node.
type String struct {
	Str string
}

func (*String) GetLoc() Loc { return NoLoc() }

// Integer represents a PostgreSQL Integer value node.
type Integer struct {
	Ival int64
}

func (*Integer) GetLoc() Loc { return NoLoc() }

// Float represents a PostgreSQL Float value node.
// Note: PostgreSQL stores floats as strings to preserve precision.
type Float struct {
	Fval string
}

func (*Float) GetLoc() Loc { return NoLoc() }

// Boolean represents a PostgreSQL Boolean value node.
type Boolean struct {
	Boolval bool
}

func (*Boolean) GetLoc() Loc { return NoLoc() }

// BitString represents a PostgreSQL bit string value node.
type BitString struct {
	Bsval string
}

func (*BitString) GetLoc() Loc { return NoLoc() }
