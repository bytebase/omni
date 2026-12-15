package ast

// NodeLoc returns n's source range, NoLoc() for a nil n.
func NodeLoc(n Node) Loc {
	if n == nil {
		return NoLoc()
	}
	return n.GetLoc()
}

// SpanNodes returns the smallest Loc that covers every node in nodes.
// Nil entries and nodes whose Loc is invalid are skipped. Returns NoLoc()
// when no node has a valid Loc (including the empty-args case).
func SpanNodes(nodes ...Node) Loc {
	out := NoLoc()
	for _, n := range nodes {
		if n == nil {
			continue
		}
		out = out.Merge(NodeLoc(n))
	}
	return out
}
