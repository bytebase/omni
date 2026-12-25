package ddlcorpus

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Objects are the fixture's objects on a target, which the generator writes
// the cases from. A recording reads them from the server and commits them
// (objects/<target>.txt), so that a replay writes the cases the recording
// ran.
type Objects struct {
	dialect *Dialect
	list    []FixtureObject
	byPath  map[string]*FixtureObject // by the path folded to lower case
}

// A FixtureObject is a container, such as a database; an object a
// container holds, such as a table; or a part of a table, such as a column.
type FixtureObject struct {
	Kind   string // the name of one of Dialect.Kinds
	Path   string // db, db.name or db.table.name, as the server stores it
	Detail string // what kind of the kind: a table's type and engine, a column's type
}

// NewObjects is the objects of a list, in the order of the dialect's kinds
// and then of their paths. Of two objects one path names, the first holds the
// path: a unique key is an index and a constraint of one name, and is listed
// as the index. It fails on two paths that differ in letter case alone, which
// a marker, found in any case, could not tell apart.
func NewObjects(d *Dialect, list []FixtureObject) (*Objects, error) {
	rank := func(k string) int {
		if i := slices.IndexFunc(d.Kinds, func(x Kind) bool { return x.Name == k }); i >= 0 {
			return i
		}
		return len(d.Kinds)
	}
	sort.SliceStable(list, func(i, j int) bool {
		if a, b := rank(list[i].Kind), rank(list[j].Kind); a != b {
			return a < b
		}
		return list[i].Path < list[j].Path
	})
	o := &Objects{dialect: d, byPath: map[string]*FixtureObject{}}
	for _, x := range list {
		key := strings.ToLower(x.Path)
		if prev, ok := o.byPath[key]; ok {
			if prev.Path != x.Path {
				return nil, fmt.Errorf("the fixture holds %s %s and %s %s, which differ in letter case alone: a marker cannot tell them apart", prev.Kind, prev.Path, x.Kind, x.Path)
			}
			continue
		}
		o.list = append(o.list, x)
		o.byPath[key] = &o.list[len(o.list)-1]
	}
	// The map's pointers must point into the final slice.
	for i := range o.list {
		o.byPath[strings.ToLower(o.list[i].Path)] = &o.list[i]
	}
	return o, nil
}

// Text is the objects as objects/<target>.txt holds them, after a header
// line.
func (o *Objects) Text() string {
	var b strings.Builder
	for _, x := range o.list {
		fmt.Fprintf(&b, "%s\t%s\t%s\n", x.Kind, x.Path, x.Detail)
	}
	return b.String()
}

// ParseObjects reads Text back.
func ParseObjects(d *Dialect, text string) (*Objects, error) {
	var list []FixtureObject
	for i, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			return nil, fmt.Errorf("line %d: want 3 tab-separated cells", i+2)
		}
		list = append(list, FixtureObject{Kind: f[0], Path: f[1], Detail: f[2]})
	}
	return NewObjects(d, list)
}

// Get is the object at a path, in any letter case; nil for none.
func (o *Objects) Get(path string) *FixtureObject { return o.byPath[strings.ToLower(path)] }

// Object resolves an object marker: a container, an object one holds, or
// one that stands alone.
func (o *Objects) Object(path string) error {
	if x := o.Get(path); x == nil || o.isPart(x) {
		return fmt.Errorf("the fixture has no object %s (%s)", path, o.kinds(false))
	}
	return nil
}

// Child resolves a part marker: a table's column, index or other part.
func (o *Objects) Child(path string) error {
	if x := o.Get(path); x == nil || !o.isPart(x) {
		return fmt.Errorf("the fixture has no part %s of an object (%s)", path, o.kinds(true))
	}
	return nil
}

func (o *Objects) isPart(x *FixtureObject) bool {
	k, err := o.dialect.kind(x.Kind)
	return err != nil || k.Holder == InObject
}

// kinds lists the kinds an object marker names, or a part's.
func (o *Objects) kinds(parts bool) string {
	var out []string
	for _, k := range o.dialect.Kinds {
		if (k.Holder == InObject) == parts {
			out = append(out, k.Name)
		}
	}
	return strings.Join(out, ", ")
}

// Signature resolves a routine marker with a signature, which these
// engines' cases do not write: a routine is named by its name alone, with an
// object marker.
func (o *Objects) Signature(path string) (string, error) {
	return "", fmt.Errorf("a routine is an object marker, {%s}, not a signature", path)
}

// KindOf is the kind of the object at path, "" when there is none.
func (o *Objects) KindOf(path string) string {
	if x := o.Get(path); x != nil {
		return x.Kind
	}
	return ""
}

// Parts lists the names of an object's parts of a kind, in the objects'
// order.
func (o *Objects) Parts(object, kind string) []string {
	var out []string
	prefix := strings.ToLower(object) + "."
	for _, x := range o.list {
		if x.Kind == kind && strings.HasPrefix(strings.ToLower(x.Path), prefix) {
			out = append(out, LastPart(x.Path))
		}
	}
	return out
}

// Named lists the names of a container's objects of a kind, in the
// objects' order; those that stand alone for "".
func (o *Objects) Named(container, kind string) []string {
	var out []string
	for _, x := range o.list {
		if x.Kind == kind && strings.EqualFold(ParentOf(x.Path), container) {
			out = append(out, LastPart(x.Path))
		}
	}
	return out
}
