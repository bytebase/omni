package ddlcorpus

import (
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// objectKinds are the kinds of the objects of a schema, by the type
// sys.objects gives them. A constraint is a part of its table, and a trigger
// is both.
var objectKinds = map[string]string{
	"USER_TABLE":                       "table",
	"VIEW":                             "view",
	"SQL_STORED_PROCEDURE":             "procedure",
	"SQL_SCALAR_FUNCTION":              "function",
	"SQL_INLINE_TABLE_VALUED_FUNCTION": "function",
	"SQL_TABLE_VALUED_FUNCTION":        "function",
	"SQL_TRIGGER":                      "trigger",
	"SEQUENCE_OBJECT":                  "sequence",
	"SYNONYM":                          "synonym",
	"RULE":                             "rule",
}

// constraintTypes are the types of a table's constraints.
var constraintTypes = map[string]bool{
	"PRIMARY_KEY_CONSTRAINT": true, "UNIQUE_CONSTRAINT": true, "FOREIGN_KEY_CONSTRAINT": true,
	"CHECK_CONSTRAINT": true, "DEFAULT_CONSTRAINT": true,
}

// objectsOf reads the fixture's objects from a readout: the schemas, the
// partition functions and schemes, the objects of each schema and its types,
// and the columns, constraints, indexes, statistics and triggers of a table or
// view. What the server named has no name a case could write, and is left out.
func objectsOf(s *ddlcorpus.Snapshot) []ddlcorpus.FixtureObject {
	var list []ddlcorpus.FixtureObject
	add := func(kind, path, detail string) {
		if !strings.Contains(path, generated) && !strings.ContainsAny(path, "<> :") {
			list = append(list, ddlcorpus.FixtureObject{Kind: kind, Path: path, Detail: detail})
		}
	}
	for _, r := range s.Rows["schemas"] {
		add("schema", r.Name, "")
	}
	for _, r := range s.Rows["partition_functions"] {
		add("partition_function", r.Name, r.Cols["type_desc"])
	}
	for _, r := range s.Rows["partition_schemes"] {
		add("partition_scheme", r.Name, r.Cols["function"])
	}
	for _, r := range s.Rows["objects"] {
		t, parent := r.Cols["type_desc"], r.Cols["parent_object"]
		switch {
		case constraintTypes[t] && parent != ddlcorpus.Null:
			add("constraint", parent+"."+ddlcorpus.LastPart(r.Name), t)
		case constraintTypes[t]:
			add("default", r.Name, "") // CREATE DEFAULT's, which no table holds
		case objectKinds[t] != "":
			add(objectKinds[t], r.Name, t)
			if t == "SQL_TRIGGER" {
				add("table_trigger", parent+"."+ddlcorpus.LastPart(r.Name), t)
			}
		}
	}
	for _, r := range s.Rows["types"] {
		detail := r.Cols["system_type"]
		if r.Cols["is_table_type"] == "true" {
			detail = "TABLE"
		}
		add("type", r.Name, detail)
	}
	for _, r := range s.Rows["xml_schema_collections"] {
		add("xml_schema_collection", r.Name, "")
	}
	for _, r := range s.Rows["columns"] {
		add("column", r.Name, r.Cols["type"])
	}
	for _, r := range s.Rows["indexes"] {
		if r.Cols["is_primary_key"] == "true" || r.Cols["is_unique_constraint"] == "true" || r.Cols["type_desc"] == "HEAP" {
			continue
		}
		add("index", r.Name, r.Cols["type_desc"])
	}
	for _, r := range s.Rows["stats"] {
		if r.Cols["user_created"] == "true" {
			add("statistics", r.Name, "")
		}
	}
	return list
}
