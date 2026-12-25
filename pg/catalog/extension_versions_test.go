package catalog

import "testing"

// TestExtensionVersions holds CREATE and ALTER EXTENSION to the control
// files and scripts of each release's source tree: a version to install
// must have an installation script or be reached from one by update scripts
// (22023), before the schema named is looked up; an update must find update
// scripts from the installed version (22023); and an extension whose control
// file fixes its schema refuses another (0A000) once the schema named is
// found, but with CASCADE. Every code here is what postgres:12.22 and
// postgres:18.7 answered.
func TestExtensionVersions(t *testing.T) {
	const base = "CREATE SCHEMA ext;\n"
	tests := []dependencyCase{
		{name: "version reached by update", sql: "CREATE EXTENSION hstore VERSION '1.5'", pg12: "", pg18: ""},
		{name: "version installed", sql: "CREATE EXTENSION pg_trgm VERSION '1.3'", pg12: "", pg18: ""},
		{name: "version missing", sql: "CREATE EXTENSION pg_trgm SCHEMA ext VERSION '9.9'", pg12: "22023", pg18: "22023"},
		{name: "version missing before the schema", sql: "CREATE EXTENSION pg_trgm SCHEMA nosch VERSION '9.9'", pg12: "22023", pg18: "22023"},
		{name: "update to the default", sql: "CREATE EXTENSION hstore VERSION '1.4'; ALTER EXTENSION hstore UPDATE", pg12: "", pg18: ""},
		{name: "update along scripts", sql: "CREATE EXTENSION hstore VERSION '1.4'; ALTER EXTENSION hstore UPDATE TO '1.6'", pg12: "", pg18: ""},
		{name: "update backwards", sql: "CREATE EXTENSION hstore VERSION '1.5'; ALTER EXTENSION hstore UPDATE TO '1.4'", pg12: "22023", pg18: "22023"},
		{name: "update to a missing version", sql: "CREATE EXTENSION hstore; ALTER EXTENSION hstore UPDATE TO '9.9'", pg12: "22023", pg18: "22023"},
		{name: "update from the default backwards", sql: "CREATE EXTENSION hstore; ALTER EXTENSION hstore UPDATE TO '1.3'", pg12: "22023", pg18: "22023"},
		{name: "fixed schema", sql: "CREATE EXTENSION plperl SCHEMA ext", pg12: "0A000", pg18: "0A000"},
		{name: "fixed schema, missing schema", sql: "CREATE EXTENSION plperl SCHEMA nosch", pg12: "3F000", pg18: "3F000"},
	}
	runDependencyCases(t, base, tests)
}
