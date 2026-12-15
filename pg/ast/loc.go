package ast

// NodeLoc returns n's source range, NoLoc() for a nil n.
func NodeLoc(n Node) Loc {
	if n == nil {
		return NoLoc()
	}
	return n.GetLoc()
}

// ListSpan returns the byte range spanning all items in a List.
// It uses NodeLoc on the first and last items to compute the range.
// Returns NoLoc() if the list is nil, empty, or items have no Loc.
func ListSpan(list *List) Loc {
	if list == nil || len(list.Items) == 0 {
		return NoLoc()
	}
	first := NodeLoc(list.Items[0])
	last := NodeLoc(list.Items[len(list.Items)-1])
	if first.Start == -1 || last.End == -1 {
		return NoLoc()
	}
	return Loc{Start: first.Start, End: last.End}
}
