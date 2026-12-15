package ast

// NodeLoc returns n's source range, NoLoc() for a nil n.
func NodeLoc(n Node) Loc {
	if n == nil {
		return NoLoc()
	}
	return n.GetLoc()
}

// SpanNodes returns the smallest Loc that covers every node in nodes.
// Nil entries and nodes whose Loc is invalid (per Loc.IsValid) are skipped.
// Returns NoLoc() when no node has a valid Loc (including the empty-args
// case). Skipping invalid locs explicitly keeps a half-set Loc (e.g. a
// node with End == -1 from an upstream parser slip) from leaking into the
// result, since Loc.Merge returns the other side verbatim when one side is
// invalid.
func SpanNodes(nodes ...Node) Loc {
	out := NoLoc()
	for _, n := range nodes {
		if n == nil {
			continue
		}
		loc := NodeLoc(n)
		if !loc.IsValid() {
			continue
		}
		out = out.Merge(loc)
	}
	return out
}
