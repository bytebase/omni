package parser

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestExpectedAt(t *testing.T) {
	for _, tc := range []struct {
		prefix, has, not string
		noName           bool
	}{
		{"", "SELECT CREATE", "WHERE", true},
		{"SELECT ", "DISTINCT CASE", "FROM", false},
		{"SELECT a ", "FROM AS", "SELECT", false}, // an alias
		{"SELECT a FROM ", "VALUES", "WHERE GROUP", false},
		{"SELECT a FROM t ", "WHERE JOIN QUALIFY", "SELECT", false},
		{"SELECT a FROM t GROUP ", "BY", "WHERE", true},
		{"SELECT a AS ", "", "ORDER FROM", false},
		{"SELECT f(a, ", "CASE", "FROM", false},
		{"DROP ", "TABLE VIEW", "SELECT", true},
		{"GRANT SELECT ON TABLE ", "", "SELECT", false},
		{"INSERT INTO t (", "SELECT", "WHERE", false},
		{"SELECT 'a", "", "FROM", false}, // in a string
	} {
		got := ExpectedAt(tc.prefix)
		if got.NoName != tc.noName {
			t.Errorf("%q: NoName = %t", tc.prefix, got.NoName)
		}
		for _, word := range strings.Fields(tc.has) {
			if !slices.Contains(got.Keywords, word) {
				t.Errorf("%q: no %s in %v", tc.prefix, word, got.Keywords)
			}
		}
		for _, word := range strings.Fields(tc.not) {
			if slices.Contains(got.Keywords, word) {
				t.Errorf("%q: %s in %v", tc.prefix, word, got.Keywords)
			}
		}
	}
}

// TestExpectedAtFindsTheCorpusKeywords cuts statements the engine accepts before
// each word the parser reads as a keyword and asks for that word.
func TestExpectedAtFindsTheCorpusKeywords(t *testing.T) {
	data, err := os.ReadFile("testdata/compat.tsv")
	if err != nil {
		t.Fatal(err)
	}
	asked, missed := 0, []string{}
	for n, line := range strings.Split(string(data), "\n") {
		cells := strings.Split(line, "\t")
		if n%67 != 0 || len(cells) != 5 || cells[0] != "accept" || strings.Contains(cells[4], `\`) || strings.Contains(cells[3], "!") {
			continue
		}
		sql := cells[4]
		toks, err := lex(sql)
		if err != nil {
			continue
		}
		for i, tok := range toks {
			if !tok.Kind.isKeyword() {
				continue
			}
			w := &probe{at: i}
			p := &Parser{src: sql, toks: toks, probe: w}
			if _, err := p.parseTopLevelStatement(); err != nil || w.word != takenAsKeyword {
				continue
			}
			asked++
			if word := strings.ToUpper(tok.Text); !slices.Contains(ExpectedAt(sql[:tok.Start]).Keywords, word) {
				missed = append(missed, sql[:tok.Start]+"‸"+sql[tok.Start:])
			}
		}
	}
	if asked < 200 || len(missed)*100 > asked*4 {
		t.Errorf("%d of %d keywords missed:\n%s", len(missed), asked, strings.Join(missed, "\n"))
	}
}
