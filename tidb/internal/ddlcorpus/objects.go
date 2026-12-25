package ddlcorpus

import (
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// objectsOf reads the fixture's objects from a readout: the databases and
// placement policies; the tables, views and sequences of each database; and
// the columns, indexes, foreign keys and partitions of a table.
func objectsOf(s *ddlcorpus.Snapshot) []ddlcorpus.FixtureObject {
	var list []ddlcorpus.FixtureObject
	add := func(kind, path, detail string) {
		list = append(list, ddlcorpus.FixtureObject{Kind: kind, Path: path, Detail: detail})
	}
	for _, r := range s.Rows["schemata"] {
		add("database", r.Name, r.Cols["DEFAULT_CHARACTER_SET_NAME"])
	}
	for _, r := range s.Rows["placement_policies"] {
		add("policy", r.Name, "")
	}
	for _, r := range s.Rows["tables"] {
		if r.Cols["TABLE_TYPE"] == "SEQUENCE" {
			add("sequence", r.Name, "")
			continue
		}
		detail := r.Cols["TABLE_TYPE"]
		if o := r.Cols["CREATE_OPTIONS"]; o != ddlcorpus.Null && o != "" {
			detail += " " + o
		}
		add("table", r.Name, detail)
	}
	for _, rel := range []string{"columns", viewColumns} {
		for _, r := range s.Rows[rel] {
			add("column", r.Name, r.Cols["COLUMN_TYPE"])
		}
	}
	for _, r := range s.Rows["statistics"] {
		// db.table.index.seq: one row a key part
		if p := strings.Split(r.Name, "."); len(p) == 4 && p[3] == "1" {
			detail := "UNIQUE"
			if r.Cols["NON_UNIQUE"] == "1" {
				detail = "INDEX"
			}
			add("index", strings.Join(p[:3], "."), detail)
		}
	}
	for _, r := range s.Rows["table_constraints"] {
		// db.table.type.name
		if p := strings.SplitN(r.Name, ".", 4); len(p) == 4 {
			add("constraint", p[0]+"."+p[1]+"."+p[3], p[2])
		}
	}
	for _, r := range s.Rows["partitions"] {
		add("partition", r.Name, r.Cols["PARTITION_METHOD"])
	}
	return list
}
