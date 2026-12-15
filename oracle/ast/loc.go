package ast

// NodeLoc returns n's source range, NoLoc() for a nil n.
func NodeLoc(n Node) Loc {
	if n == nil {
		return NoLoc()
	}
	return n.GetLoc()
}
