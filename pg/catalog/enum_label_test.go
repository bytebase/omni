package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestEnumLabelLength holds the refusal of an enum label longer than 63
// bytes (42602), which CREATE TYPE ... AS ENUM, ADD VALUE (even IF NOT
// EXISTS) and RENAME VALUE make before they look at the labels the type
// has. From 16 CREATE TYPE checks a batch of 862 labels before it inserts
// them, so a long label is refused ahead of a duplicate in its batch; before,
// each label is checked and inserted in turn. Every code here is what
// postgres:12.22, 15.20, 16.16 and 18.7 answered.
func TestEnumLabelLength(t *testing.T) {
	long := strings.Repeat("l", 64)
	labels := make([]string, 861)
	for i := range labels {
		labels[i] = fmt.Sprintf("'l%d'", i)
	}
	// A duplicate last in the first batch, then a long label opening the
	// second; and a duplicate in the second batch ahead of a long label.
	dupInFirst := strings.Join(append(append([]string{}, labels...), "'l0'", "'"+long+"'"), ", ")
	dupInSecond := strings.Join(append(append([]string{}, labels...), "'l861'", "'l0'", "'"+long+"'"), ", ")

	const base = "CREATE TYPE e AS ENUM ('a', 'b');\n"
	tests := []dependencyCase{
		{name: "create", sql: "CREATE TYPE e2 AS ENUM ('x', '" + long + "')", pg12: "42602", pg18: "42602"},
		{name: "create multibyte", sql: "CREATE TYPE e2 AS ENUM ('" + strings.Repeat("é", 33) + "')", pg12: "42602", pg18: "42602"},
		{name: "create long after duplicate", sql: "CREATE TYPE e2 AS ENUM ('x', 'x', '" + long + "')", pg12: "23505", pg18: "42602"},
		{name: "create long before duplicate", sql: "CREATE TYPE e2 AS ENUM ('" + long + "', 'x', 'x')", pg12: "42602", pg18: "42602"},
		{name: "create duplicate in first batch", sql: "CREATE TYPE e2 AS ENUM (" + dupInFirst + ")", pg12: "23505", pg18: "23505"},
		{name: "create duplicate in second batch", sql: "CREATE TYPE e2 AS ENUM (" + dupInSecond + ")", pg12: "23505", pg18: "42602"},
		{name: "add 63 bytes", sql: "ALTER TYPE e ADD VALUE '" + long[:63] + "'", pg12: "", pg18: ""},
		{name: "add", sql: "ALTER TYPE e ADD VALUE '" + long + "'", pg12: "42602", pg18: "42602"},
		{name: "add if not exists", sql: "ALTER TYPE e ADD VALUE IF NOT EXISTS '" + long + "'", pg12: "42602", pg18: "42602"},
		{name: "rename", sql: "ALTER TYPE e RENAME VALUE 'a' TO '" + long + "'", pg12: "42602", pg18: "42602"},
		{name: "rename missing label", sql: "ALTER TYPE e RENAME VALUE 'zz' TO '" + long + "'", pg12: "42602", pg18: "42602"},
	}
	runDependencyCases(t, base, tests)
}
