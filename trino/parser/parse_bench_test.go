package parser

import (
	"strings"
	"testing"
)

func BenchmarkParse(b *testing.B) {
	for _, tc := range []struct{ name, sql string }{
		{"Select", "SELECT id, name FROM catalog.schema.orders WHERE id = 42"},
		{"Terminated", "SELECT id, name FROM catalog.schema.orders WHERE id = 42;"},
		{"CTE", "WITH t AS (SELECT id FROM orders) SELECT t.id FROM t JOIN items i ON i.id = t.id"},
		{"Wide", "SELECT " + strings.Repeat("a + b, ", 499) + "a FROM orders"},
		{"Script", strings.Repeat("SELECT id FROM orders;\n", 100)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Parse(tc.sql); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
