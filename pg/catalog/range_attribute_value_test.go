package catalog

import "testing"

// TestRangeAttributeValues holds CREATE TYPE ... AS RANGE to define.c's
// reading of each attribute's value as it is met: the subtype as a type
// name, a quoted one being one name as written, and the others as qualified
// names; a missing value or one of another kind is refused (42601). Every
// code here is what postgres:12.22 and postgres:18.7 answered.
func TestRangeAttributeValues(t *testing.T) {
	tests := []dependencyCase{
		{name: "subtype quoted", sql: "CREATE TYPE r AS RANGE (SUBTYPE = 'int4')", pg12: "", pg18: ""},
		{name: "subtype quoted alias", sql: "CREATE TYPE r AS RANGE (SUBTYPE = 'integer')", pg12: "42704", pg18: "42704"},
		{name: "subtype without a value", sql: "CREATE TYPE r AS RANGE (SUBTYPE)", pg12: "42601", pg18: "42601"},
		{name: "subtype a number", sql: "CREATE TYPE r AS RANGE (SUBTYPE = 4)", pg12: "42601", pg18: "42601"},
		{name: "subtype twice", sql: "CREATE TYPE r AS RANGE (SUBTYPE = int4, SUBTYPE)", pg12: "42601", pg18: "42601"},
		{name: "opclass quoted", sql: "CREATE TYPE r AS RANGE (SUBTYPE = int4, SUBTYPE_OPCLASS = 'int4_ops')", pg12: "", pg18: ""},
		{name: "opclass without a value", sql: "CREATE TYPE r AS RANGE (SUBTYPE = int4, SUBTYPE_OPCLASS)", pg12: "42601", pg18: "42601"},
		{name: "opclass without a value before the subtype", sql: "CREATE TYPE r AS RANGE (SUBTYPE_OPCLASS, SUBTYPE = int4)", pg12: "42601", pg18: "42601"},
		{name: "opclass a number", sql: "CREATE TYPE r AS RANGE (SUBTYPE = int4, SUBTYPE_OPCLASS = 4)", pg12: "42601", pg18: "42601"},
		{name: "collation a number", sql: "CREATE TYPE r AS RANGE (SUBTYPE = text, COLLATION = 4)", pg12: "42601", pg18: "42601"},
		{name: "canonical without a value", sql: "CREATE TYPE r AS RANGE (SUBTYPE = int4, CANONICAL)", pg12: "42601", pg18: "42601"},
		{name: "subtype_diff a number", sql: "CREATE TYPE r AS RANGE (SUBTYPE = float8, SUBTYPE_DIFF = 4)", pg12: "42601", pg18: "42601"},
		{name: "multirange_type_name a number", sql: "CREATE TYPE r AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = 4)", pg12: "42601", pg18: "42601"},
	}
	runDependencyCases(t, "", tests)
}
