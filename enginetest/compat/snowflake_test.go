package compat

import (
	"errors"
	"strings"
	"testing"
)

func TestSnowflakeVerdictReadsTheAnswer(t *testing.T) {
	for name, c := range map[string]struct {
		sql     string
		number  int
		message string
		want    string // "" for no verdict
	}{
		"only the probe's error": {"DROP TABLE a", 1003, "SQL compilation error:\nsyntax error line 2 at position 1 unexpected ')'.", Accept},
		"a statement of lines":   {"SELECT\n1;\n", 1003, "SQL compilation error:\nsyntax error line 3 at position 1 unexpected ')'.", Accept},
		"an unfinished one":      {"DROP TABLE", 1003, "SQL compilation error:\nsyntax error line 2 at position 0 unexpected ';'.", Reject},
		"its error, then ours":   {"DROP a b", 1003, "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'a'.\nsyntax error line 2 at position 1 unexpected ')'.", Reject},
		"its own parenthesis":    {"SELECT 1\n )", 1003, "SQL compilation error:\nsyntax error line 2 at position 1 unexpected ')'.", Reject},
		"the end of the text":    {"ALTER MATERIALIZED VIEW SUSPEND", 921, "parse error line 2 at position 2 unexpected end of SQL statement.", Reject},
		"an open comment":        {"SELECT 1 /* b", 1003, "SQL compilation error:\nparse error line 2 at position 2 near '<EOF>'.", Reject},
		"a quoted /*":            {"SELECT '/*'", 1003, "SQL compilation error:\nsyntax error line 2 at position 1 unexpected ')'.", Accept},
		"another error":          {"SELECT 1", 390114, "Authentication token has expired.", ""},
		"it ran":                 {"SELECT 1", 0, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := SnowflakeVerdict(c.sql, func(sql string) (int, string, error) {
				if !strings.HasSuffix(sql, "\n;)") {
					t.Errorf("a statement was sent as it is: %q", sql)
				}
				return c.number, c.message, nil
			})
			if got != c.want || (err != nil) != (c.want == "") {
				t.Errorf("verdict %q, error %v, want %q", got, err, c.want)
			}
		})
	}
}

// A statement whose comment moves the probe is never sent.
func TestSnowflakeVerdictRefusesToSend(t *testing.T) {
	for _, sql := range []string{"-- a\nDROP TABLE a", "/* a */ DROP TABLE a", "// a\nDROP TABLE a"} {
		if _, err := SnowflakeVerdict(sql, func(string) (int, string, error) {
			t.Errorf("%q was sent", sql)
			return 0, "", nil
		}); err == nil {
			t.Errorf("%q: a verdict", sql)
		}
	}
	lost := errors.New("lost")
	if _, err := SnowflakeVerdict("SELECT 1", func(string) (int, string, error) { return 0, "", lost }); !errors.Is(err, lost) {
		t.Errorf("an account that does not answer: %v", err)
	}
}
