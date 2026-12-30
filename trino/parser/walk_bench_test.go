package parser

import (
	"strings"
	"testing"
)

func BenchmarkInspect(b *testing.B) {
	for _, tc := range []struct{ name, sql string }{
		{"Select", "SELECT id, name FROM catalog.schema.orders WHERE id = 42"},
		{"CTE", "WITH t AS (SELECT id FROM orders) SELECT t.id FROM t JOIN items i ON i.id = t.id"},
		{"Wide", "SELECT " + strings.Repeat("a + b, ", 499) + "a FROM orders"},
		{"Deep", "SELECT " + strings.Repeat("1 + ", 1000) + "1"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			file, err := Parse(tc.sql)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				Inspect(file, func(any) bool { return true })
			}
		})
	}
}
