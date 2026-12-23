package ddlcorpus

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// Objects are the fixture's objects on a target, which the generator writes
// the cases from. A recording reads them from the server and commits them
// (objects/<target>.txt), so that a replay writes the cases the recording
// ran.
type Objects struct {
	list   []Object
	byPath map[string]*Object // by the path folded to lower case
}

// An Object is a database; a table or view, trigger, routine or event of a
// database; or a column, index, constraint, partition or subpartition of a
// table.
type Object struct {
	Kind   string
	Path   string // db, db.name or db.table.name, as the server stores it
	Detail string // what kind of the kind: a table's type and engine, a column's type
}

// kindOrder orders the objects file, and decides which of two objects one
// path names holds the path: a unique key is an index and a constraint of
// one name, and is listed as the index.
var kindOrder = []string{"database", "table", "trigger", "procedure", "function", "event",
	"column", "index", "constraint", "partition", "subpartition"}

// topKinds are the kinds a database holds, which an object marker names;
// the rest are a table's, which a part marker names.
var topKinds = map[string]bool{"database": true, "table": true, "trigger": true, "procedure": true, "function": true, "event": true}

func kindRank(k string) int {
	for i, x := range kindOrder {
		if x == k {
			return i
		}
	}
	return len(kindOrder)
}

func newObjects(list []Object) *Objects {
	sort.SliceStable(list, func(i, j int) bool {
		if a, b := kindRank(list[i].Kind), kindRank(list[j].Kind); a != b {
			return a < b
		}
		return list[i].Path < list[j].Path
	})
	o := &Objects{byPath: map[string]*Object{}}
	for _, x := range list {
		key := strings.ToLower(x.Path)
		if _, ok := o.byPath[key]; ok {
			continue
		}
		o.list = append(o.list, x)
		o.byPath[key] = &o.list[len(o.list)-1]
	}
	// The map's pointers must point into the final slice.
	for i := range o.list {
		o.byPath[strings.ToLower(o.list[i].Path)] = &o.list[i]
	}
	return o
}

// objectsOf reads the objects from a readout.
func objectsOf(s *ddlcorpus.Snapshot) *Objects {
	var list []Object
	add := func(kind, path, detail string) {
		list = append(list, Object{Kind: kind, Path: path, Detail: detail})
	}
	for _, r := range s.Rows["schemata"] {
		add("database", r.Name, r.Cols["DEFAULT_CHARACTER_SET_NAME"])
	}
	for _, r := range s.Rows["tables"] {
		detail := r.Cols["TABLE_TYPE"]
		if e := r.Cols["ENGINE"]; e != ddlcorpus.Null {
			detail += " " + e
		}
		add("table", r.Name, detail)
	}
	for _, r := range s.Rows["columns"] {
		add("column", r.Name, r.Cols["COLUMN_TYPE"])
	}
	for _, r := range s.Rows["statistics"] {
		// db.table.index.seq: one row a key part
		if p := strings.Split(r.Name, "."); len(p) == 4 && p[3] == "1" {
			add("index", strings.Join(p[:3], "."), r.Cols["INDEX_TYPE"])
		}
	}
	for _, r := range s.Rows["table_constraints"] {
		// db.table.type.name
		if p := strings.SplitN(r.Name, ".", 4); len(p) == 4 {
			add("constraint", p[0]+"."+p[1]+"."+p[3], p[2])
		}
	}
	for _, r := range s.Rows["partitions"] {
		p := strings.Split(r.Name, ".")
		switch len(p) {
		case 3:
			add("partition", r.Name, r.Cols["PARTITION_METHOD"])
		case 4:
			add("partition", strings.Join(p[:3], "."), r.Cols["PARTITION_METHOD"])
			add("subpartition", p[0]+"."+p[1]+"."+p[3], r.Cols["SUBPARTITION_METHOD"])
		}
	}
	for _, r := range s.Rows["triggers"] {
		add("trigger", r.Name, r.Cols["ACTION_TIMING"]+" "+r.Cols["EVENT_MANIPULATION"]+" "+r.Cols["EVENT_OBJECT_TABLE"])
	}
	for _, r := range s.Rows["routines"] {
		// db.type.name
		if p := strings.SplitN(r.Name, ".", 3); len(p) == 3 {
			add(strings.ToLower(p[1]), p[0]+"."+p[2], r.Cols["DATA_TYPE"])
		}
	}
	for _, r := range s.Rows["events"] {
		add("event", r.Name, r.Cols["EVENT_TYPE"]+" "+r.Cols["STATUS"])
	}
	return newObjects(list)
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

// parseObjects reads Text back.
func parseObjects(text string) (*Objects, error) {
	var list []Object
	for i, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			return nil, fmt.Errorf("line %d: want 3 tab-separated cells", i+2)
		}
		list = append(list, Object{Kind: f[0], Path: f[1], Detail: f[2]})
	}
	return newObjects(list), nil
}

func (o *Objects) get(path string) *Object { return o.byPath[strings.ToLower(path)] }

// Object resolves an object marker: a database, or an object a database
// holds.
func (o *Objects) Object(path string) error {
	if x := o.get(path); x == nil || !topKinds[x.Kind] {
		return fmt.Errorf("the fixture has no database, table, view, trigger, routine or event %s", path)
	}
	return nil
}

// Child resolves a part marker: a table's column, index, constraint or
// partition.
func (o *Objects) Child(path string) error {
	if x := o.get(path); x == nil || topKinds[x.Kind] {
		return fmt.Errorf("the fixture has no column, index, constraint or partition %s", path)
	}
	return nil
}

// Signature resolves a routine marker, which MySQL's cases do not write: a
// MySQL routine is named by its name alone, with an object marker.
func (o *Objects) Signature(path string) (string, error) {
	return "", fmt.Errorf("a MySQL routine is an object marker, {%s}, not a signature", path)
}

// kindOf is the kind of the object at path, "" when there is none.
func (o *Objects) kindOf(path string) string {
	if x := o.get(path); x != nil {
		return x.Kind
	}
	return ""
}

// parts lists the names of a table's parts of a kind, in the objects'
// order.
func (o *Objects) parts(table, kind string) []string {
	var out []string
	prefix := strings.ToLower(table) + "."
	for _, x := range o.list {
		if x.Kind == kind && strings.HasPrefix(strings.ToLower(x.Path), prefix) {
			out = append(out, ddlcorpus.LastPart(x.Path))
		}
	}
	return out
}

// named lists the names of a database's objects of a kind, in the objects'
// order.
func (o *Objects) named(db, kind string) []string {
	var out []string
	prefix := strings.ToLower(db) + "."
	for _, x := range o.list {
		if x.Kind == kind && strings.HasPrefix(strings.ToLower(x.Path), prefix) && strings.Count(x.Path, ".") == 1 {
			out = append(out, ddlcorpus.LastPart(x.Path))
		}
	}
	return out
}

// columns lists a table's columns.
func (o *Objects) columns(table string) []string { return o.parts(table, "column") }
