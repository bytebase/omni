package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestRelationColumnLimit holds the 1600-column limit (54011) of a view,
// a CREATE TABLE AS and a materialized view, which MergeAttributes checks
// before it looks for a name given twice, and of the columns CREATE OR
// REPLACE VIEW adds, which ATExecAddColumn checks. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestRelationColumnLimit(t *testing.T) {
	list := func(n int, f string) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = fmt.Sprintf(f, i+1)
		}
		return strings.Join(parts, ", ")
	}
	sel1600 := list(1600, "1 AS c%d")
	base := "CREATE TABLE wide (" + list(1600, "c%d int") + ");\n"
	tests := []dependencyCase{
		{name: "view, 1600", sql: "CREATE VIEW v AS SELECT " + sel1600, pg12: "", pg18: ""},
		{name: "view, 1601", sql: "CREATE VIEW v AS SELECT " + sel1600 + ", 1 AS c1601", pg12: "54011", pg18: "54011"},
		{name: "view, 1601 with a name twice", sql: "CREATE VIEW v AS SELECT " + sel1600 + ", 1 AS c1", pg12: "54011", pg18: "54011"},
		{name: "create table as, 1601", sql: "CREATE TABLE t2 AS SELECT " + sel1600 + ", 1 AS c1601", pg12: "54011", pg18: "54011"},
		{name: "create table as, 1601 with a name twice", sql: "CREATE TABLE t2 AS SELECT " + sel1600 + ", 1 AS c1", pg12: "54011", pg18: "54011"},
		{name: "materialized view, 1601", sql: "CREATE MATERIALIZED VIEW mv AS SELECT " + sel1600 + ", 1 AS c1601", pg12: "54011", pg18: "54011"},
		{name: "replaced view, 1600", sql: "CREATE VIEW v AS SELECT c1 FROM wide; CREATE OR REPLACE VIEW v AS SELECT * FROM wide", pg12: "", pg18: ""},
		{name: "replaced view, 1601", sql: "CREATE VIEW v AS SELECT c1 FROM wide; CREATE OR REPLACE VIEW v AS SELECT *, 1 AS c1601 FROM wide", pg12: "54011", pg18: "54011"},
	}
	runDependencyCases(t, base, tests)
}
