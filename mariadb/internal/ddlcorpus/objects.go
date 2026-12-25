package ddlcorpus

import (
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// objectsOf reads the fixture's objects from a readout: the databases; the
// tables, views, sequences, triggers, routines, packages and events of each;
// and the columns, indexes, constraints, partitions and subpartitions of a
// table.
func objectsOf(s *ddlcorpus.Snapshot) []ddlcorpus.FixtureObject {
	var list []ddlcorpus.FixtureObject
	add := func(kind, path, detail string) {
		list = append(list, ddlcorpus.FixtureObject{Kind: kind, Path: path, Detail: detail})
	}
	for _, r := range s.Rows["schemata"] {
		add("database", r.Name, r.Cols["DEFAULT_CHARACTER_SET_NAME"])
	}
	sequences := map[string]bool{}
	for _, r := range s.Rows["tables"] {
		kind, detail := "table", r.Cols["TABLE_TYPE"]
		if detail == "SEQUENCE" {
			kind, sequences[r.Name] = "sequence", true
		}
		if e := r.Cols["ENGINE"]; e != ddlcorpus.Null {
			detail += " " + e
		}
		add(kind, r.Name, detail)
	}
	for _, r := range s.Rows["columns"] {
		if !sequences[ddlcorpus.ParentOf(r.Name)] {
			add("column", r.Name, r.Cols["COLUMN_TYPE"])
		}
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
		// db.name.event: one row an event
		if p := strings.SplitN(r.Name, ".", 3); len(p) == 3 {
			add("trigger", p[0]+"."+p[1], r.Cols["ACTION_TIMING"]+" "+p[2]+" "+r.Cols["EVENT_OBJECT_TABLE"])
		}
	}
	for _, r := range s.Rows["routines"] {
		// db.type.name; a package's body shares its name
		if p := strings.SplitN(r.Name, ".", 3); len(p) == 3 && p[1] != "PACKAGE BODY" {
			add(strings.ToLower(p[1]), p[0]+"."+p[2], r.Cols["DATA_TYPE"])
		}
	}
	for _, r := range s.Rows["events"] {
		add("event", r.Name, r.Cols["EVENT_TYPE"]+" "+r.Cols["STATUS"])
	}
	return list
}
