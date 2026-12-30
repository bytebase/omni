package deparse

import "testing"

// TestNameText pins how an item's source text becomes its name: MySQL 8.0
// keeps comments as written and drops only the markers of an executable
// comment (see the oracle cases in catalog's view_names_test.go).
func TestNameText(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"a + 1", "a + 1"},
		{"a /* c */ + 1", "a /* c */ + 1"},
		{"b /*+ hint */ + 4", "b /*+ hint */ + 4"},
		{"a -- note\n + 1", "a -- note\n + 1"},
		{"a # note\n + 1", "a # note\n + 1"},
		{"a --\x7f /*! note\n + 1", "a --\x7f /*! note\n + 1"},
		// An item's text ends at its last token, before the comment's "*/".
		{"a/*!50000 +2", "a +2"},
		// MariaDB skips a comment versioned for MySQL 5.7 or 8.0 unread: it
		// names "1 /*!80023 +3*/ + 1" as "1  + 1".
		{"1 /*!80023 +3*/ + 1", "1  + 1"},
		// The comments in a skipped one do not nest in turn.
		{"1 /*!80000 /* c */ +3*/ + 1", "1  + 1"},
		{"1 /*!80000 /* /* */ */ + 1", "1  + 1"},
		{"1 /*!80000 /* /* */ */ + 1 /* c */", "1  + 1 /* c */"},
		{"1 /*!50699 +3*/ + 1", "1  +3 + 1"},
		{"a /*!+3*/ + 1", "a +3 + 1"},
		// MariaDB's own /*M! is executable too, and does not nest with /*!:
		// MariaDB 11.8.8 names "1 /*M!+3*/" as "1 +3".
		{"a /*M!+3*/ + 1", "a +3 + 1"},
		{"a /*M!100100 +3*/ + 1", "a  +3 + 1"},
		{"a /*! /*M! +3 */ + 1", "a   +3  + 1"},
		// A version no server reaches, mariadb-dump's sandbox marker among them,
		// is skipped unread: MariaDB 11.8.8 names "1 /*M!999999 x */ + 1" and
		// "1 /*!999999 x */ + 1" as "1  + 1".
		{"a /*M!999999 x */ + 1", "a  + 1"},
		{"a /*!999999 x */ + 1", "a  + 1"},
		// An executable comment opened before the item closes inside it.
		{"a */ + 1", "a  + 1"},
		{"a*/*c*/b", "a*/*c*/b"},
		// Executable comments do not nest: the first "*/" closes both, and the
		// "*/*" after it is a multiplication and a comment.
		{"a /*! + 1 /*! + 2 */ */*c*/3", "a  + 1  + 2  */*c*/3"},
		{"'*/' + `/*!`", "'*/' + `/*!`"},
		{`'a\'*/' + 1`, `'a\'*/' + 1`},
	} {
		if got := nameText(tc.text); got != tc.want {
			t.Errorf("nameText(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

// TestItemText: MariaDB names an item that follows a comma from just past the
// comma, so a comment before it is part of its name; it names the first item
// from its first token.
func TestItemText(t *testing.T) {
	const sql = "SELECT /* a */ a+1, /* b */  b+1 /* c */ ,c+1 FROM t"
	stmt := parseSelectOrFatal(t, sql, sql)
	var got []string
	for _, target := range stmt.TargetList {
		text, ok := itemText(sql, target)
		if !ok {
			t.Fatalf("no text for %T", target)
		}
		got = append(got, text)
	}
	want := []string{"a+1", "/* b */  b+1", "c+1"}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatalf("item texts %q, want %q", got, want)
		}
	}
}

// TestAutoAliasWithoutSource: with no source text, DeparseSelect rebuilds an
// unaliased subquery's name from the AST. It used to keep only the select
// list, FROM and WHERE of a plain query, so a WITH, a set operation or a
// trailing clause vanished from the name; and writing a set operation cleared
// its WITH from the AST, which dropped it from the definition too.
func TestAutoAliasWithoutSource(t *testing.T) {
	for _, tc := range []struct{ sql, want string }{
		{
			"SELECT (WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2)",
			"select (with c as (select 1 AS `x`)select `x` from `c` union select 2) AS `(WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2)`",
		},
		{
			"SELECT (SELECT a FROM t GROUP BY a HAVING a > 0 LIMIT 1), (SELECT a FROM t ORDER BY a DESC LIMIT 2, 1)",
			"select (select `a` from `t` group by `a` having `a` > 0 limit 1) AS `(SELECT a FROM t GROUP BY a HAVING a > 0 LIMIT 1)`,(select `a` from `t` order by `a` desc limit 2,1) AS `(SELECT a FROM t ORDER BY a DESC LIMIT 2, 1)`",
		},
		{
			"SELECT EXISTS (SELECT DISTINCT a FROM t UNION ALL SELECT 1)",
			"select exists(select distinct `a` from `t` union all select 1 limit 1) AS `EXISTS(SELECT DISTINCT a FROM t UNION ALL SELECT 1)`",
		},
		{
			"SELECT (VALUES (1) ORDER BY 1 LIMIT 1)",
			"select (values (1) order by 1 limit 1) AS `(VALUES (1) ORDER BY 1 LIMIT 1)`",
		},
	} {
		stmt := parseSelectOrFatal(t, tc.sql, tc.sql)
		if got := DeparseSelect(stmt); got != tc.want {
			t.Errorf("DeparseSelect(%s)\n got: %s\nwant: %s", tc.sql, got, tc.want)
		}
		if got := DeparseSelect(stmt); got != tc.want {
			t.Errorf("DeparseSelect(%s) again\n got: %s\nwant: %s", tc.sql, got, tc.want)
		}
	}
}
