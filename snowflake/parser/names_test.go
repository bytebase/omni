package parser

import (
	"strings"
	"testing"
)

// wordsAsNames are the reserved words a live account takes as names, with
// whether an expression can also read a column of that name.
var wordsAsNames = map[string]bool{
	"account": true, "case": false, "cast": false, "connection": true, "constraint": true,
	"cross": true, "current_date": false, "current_time": false, "current_timestamp": false,
	"database": true, "false": false, "full": true, "inner": true, "join": true, "lateral": true,
	"left": true, "natural": true, "organization": true, "right": true, "schema": true,
	"true": false, "try_cast": false, "using": true, "view": true, "when": false,
}

func TestReservedWordsAsNames(t *testing.T) {
	for word, column := range wordsAsNames {
		for _, sql := range []string{
			"SELECT 1 AS %",
			"SELECT 1 %, 2",
			"SELECT t.% FROM t",
			"SELECT a:%.b FROM t",
			"SELECT f(% => 1)",
			"WITH % AS (SELECT 1) SELECT 1",
			"UPDATE t SET % = 1",
			"ALTER TABLE t ADD COLUMN % INT",
			"BEGIN LET % INT := 1; END",
			"BEGIN % := 1; END",
			"DECLARE % INT; BEGIN RETURN 1; END",
			"BEGIN FOR % IN c DO SELECT 1; END FOR; END",
			"BEGIN SELECT 1; END %",
		} {
			if word == "constraint" && strings.HasPrefix(sql, "ALTER") {
				continue
			}
			sql = strings.ReplaceAll(sql, "%", word)
			if _, err := Parse(sql); err != nil {
				t.Errorf("%s: %v", sql, err)
			}
		}
		if column {
			sql := "SELECT " + word + " + 1 FROM t"
			if _, err := Parse(sql); err != nil {
				t.Errorf("%s: %v", sql, err)
			}
		}
	}
}

// Words that start a clause stay out of names, and the words of a join stay
// out of the alias of a table before one.
func TestReservedWordsNotNames(t *testing.T) {
	for _, sql := range []string{
		"SELECT 1 AS select",
		"SELECT 1 AS from",
		"SELECT 1 AS",
		"SELECT * FROM t AS",
		"SELECT when FROM t",
		"SELECT case FROM t",
		"SELECT * FROM t left",
		"BEGIN select := 1; END",
		"CREATE TABLE t (a left)",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("%s: parsed", sql)
		}
	}
}

func TestAnyWordInJSONPath(t *testing.T) {
	for word := range keywordMap {
		sql := "SELECT a:" + word + "." + word + " FROM t"
		if _, err := Parse(sql); err != nil {
			t.Errorf("%s: %v", sql, err)
		}
	}
}

func TestTargetAliases(t *testing.T) {
	for _, sql := range []string{
		"UPDATE t left SET a = 1",
		"DELETE FROM t left USING u WHERE left.a = u.a",
		"MERGE INTO t left USING u ON left.a = u.a WHEN MATCHED THEN DELETE",
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("%s: %v", sql, err)
		}
	}
}
