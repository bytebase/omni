package catalog

import (
	"strings"
	"testing"

	pgparser "github.com/bytebase/omni/pg/parser"
)

// TestQuoteIdentifierMatchesPostgres holds quoteIdentifier, which every
// definition, view text and synced form the catalog writes quotes names with,
// to PostgreSQL's quote_ident (quote_identifier) for every keyword
// pg_get_keywords lists and for names of each shape quote_identifier decides
// on. A keyword is quoted unless it is unreserved: SYSTEM_USER, reserved
// since 16, as much as SELECT.
func TestQuoteIdentifierMatchesPostgres(t *testing.T) {
	o := startAnalyzeOracle(t)
	names := []string{"a", "_", "_x1", "z9_", "x1", "a$b", "A", "aB", "1a", "a b", "a-b", `a"b`, "ü", "über", "pg_class"}
	var values []string
	for _, n := range names {
		values = append(values, "('"+strings.ReplaceAll(n, "'", "''")+"')")
	}
	rows, err := o.db.QueryContext(o.ctx, `
		SELECT word, quote_ident(word) FROM pg_get_keywords()
		UNION ALL
		SELECT n, quote_ident(n) FROM (VALUES `+strings.Join(values, ", ")+`) AS v(n)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	keywords := 0
	for rows.Next() {
		var name, want string
		if err := rows.Scan(&name, &want); err != nil {
			t.Fatal(err)
		}
		if pgparser.LookupKeyword(name) != nil {
			keywords++
		}
		if got := quoteIdentifier(name); got != want {
			t.Errorf("quoteIdentifier(%q) = %s, quote_ident gives %s", name, got, want)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if keywords != len(pgparser.Keywords) {
		t.Errorf("pg_get_keywords lists %d of the parser's %d keywords", keywords, len(pgparser.Keywords))
	}
}
