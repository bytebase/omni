package catalog

import (
	"strings"
	"testing"
)

// TestMigrationCarriesFulltextParser adds, changes and drops a FULLTEXT key's
// WITH PARSER plugin, which changes how its text is split into words.
func TestMigrationCarriesFulltextParser(t *testing.T) {
	const base = "CREATE DATABASE d; USE d; "
	from, to := New(), New()
	execAlterClauses(t, from, base+"CREATE TABLE t (id INT PRIMARY KEY, a TEXT, b TEXT, FULLTEXT KEY fa (a), FULLTEXT KEY fb (b) WITH PARSER ngram);")
	execAlterClauses(t, to, base+"CREATE TABLE t (id INT PRIMARY KEY, a TEXT, b TEXT, FULLTEXT KEY fa (a) WITH PARSER NGRAM, FULLTEXT KEY fb (b)); CREATE TABLE n (id INT PRIMARY KEY, c TEXT, FULLTEXT KEY fc (c) WITH PARSER ngram COMMENT 'x');")
	if got := to.ShowCreateTable("d", "n"); !strings.Contains(got, "FULLTEXT KEY `fc` (`c`) COMMENT 'x' /*!50100 WITH PARSER `ngram` */ ") {
		t.Errorf("SHOW CREATE TABLE n:\n%s", got)
	}
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	for _, want := range []string{
		"ADD FULLTEXT KEY `fa` (`a`) WITH PARSER `ngram`",
		"ADD FULLTEXT KEY `fb` (`b`);",
		"FULLTEXT KEY `fc` (`c`) WITH PARSER `ngram` COMMENT 'x'",
	} {
		if !strings.Contains(sql+";", want) {
			t.Errorf("plan lacks %q:\n%s", want, sql)
		}
	}
	plan := GenerateMigration(from, to, Diff(from, to))
	for _, op := range plan.Ops {
		execAlterClauses(t, from, op.SQL+";")
	}
	if rest := GenerateMigration(from, to, Diff(from, to)); len(rest.Ops) != 0 {
		t.Fatalf("migration left a difference:\n%s", rest.SQL())
	}
}
