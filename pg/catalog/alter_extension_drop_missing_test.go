package catalog

import "testing"

// TestAlterExtensionDropMissing holds get_object_address's refusal of an
// object ALTER EXTENSION ... DROP names that does not exist, once the
// catalog holds every object the installed extensions made. Every code
// here is what postgres:12.22 and postgres:18.7 answered.
func TestAlterExtensionDropMissing(t *testing.T) {
	const base = "CREATE EXTENSION seg;\n"
	tests := []dependencyCase{
		{name: "function", sql: "ALTER EXTENSION seg DROP FUNCTION missing(seg)", pg12: "42883", pg18: "42883"},
		{name: "function in a missing schema", sql: "ALTER EXTENSION seg DROP FUNCTION nosch.f()", pg12: "3F000", pg18: "3F000"},
		{name: "table", sql: "ALTER EXTENSION seg DROP TABLE nosuch", pg12: "42P01", pg18: "42P01"},
		{name: "type", sql: "ALTER EXTENSION seg DROP TYPE nosuch", pg12: "42704", pg18: "42704"},
		{name: "operator", sql: "ALTER EXTENSION seg DROP OPERATOR ### (seg, seg)", pg12: "42883", pg18: "42883"},
		{name: "member", sql: "ALTER EXTENSION seg DROP FUNCTION seg_size(seg)", pg12: "", pg18: ""},
		{name: "another extension at another version", setup: "CREATE EXTENSION hstore VERSION '1.4';", sql: "ALTER EXTENSION seg DROP FUNCTION missing(seg)", pg12: "42883", pg18: "42883"},
	}
	runDependencyCases(t, base, tests)
}

// TestAlterExtensionDropMissingUnknownMembers holds that the catalog takes
// a DROP of an object it does not hold from an extension that may have a
// member the catalog does not hold: one installed at another version than
// the default, which the catalog runs the default's script for, or updated,
// or any while an extension with no bundled script is installed. Another
// extension installed at another version leaves the members of this one
// known.
func TestAlterExtensionDropMissingUnknownMembers(t *testing.T) {
	for _, setup := range []string{
		"CREATE EXTENSION seg VERSION '1.1';",
		"CREATE EXTENSION seg VERSION '1.1'; ALTER EXTENSION seg UPDATE;",
		"CREATE EXTENSION seg; CREATE EXTENSION nosuch_unbundled;",
	} {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execStatements(t, c, setup)
			if err := firstExecError(c, "ALTER EXTENSION seg DROP FUNCTION missing(seg)"); err != nil {
				t.Errorf("%d %s: got %v, want success", v, setup, err)
			}
		}
	}
}
