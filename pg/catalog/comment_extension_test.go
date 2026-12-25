package catalog

import "testing"

// TestCommentOnMissingExtension holds get_extension_oid's refusal (42704) of
// COMMENT ON a missing extension. Every code here is what postgres:12.22
// and postgres:18.7 answered.
func TestCommentOnMissingExtension(t *testing.T) {
	tests := []dependencyCase{
		{name: "missing", sql: "COMMENT ON EXTENSION missing IS 'x'", pg12: "42704", pg18: "42704"},
		{name: "plpgsql", sql: "COMMENT ON EXTENSION plpgsql IS 'x'", pg12: "", pg18: ""},
		{name: "created", setup: "CREATE EXTENSION seg;", sql: "COMMENT ON EXTENSION seg IS 'x'", pg12: "", pg18: ""},
		{name: "dropped", setup: "CREATE EXTENSION seg; DROP EXTENSION seg;", sql: "COMMENT ON EXTENSION seg IS 'x'", pg12: "42704", pg18: "42704"},
	}
	runDependencyCases(t, "", tests)
}
