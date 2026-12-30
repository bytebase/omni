package compat

import (
	"errors"
	"strings"
	"testing"
)

const databricksSentinelRefused = "\n[INVALID_TYPED_LITERAL] The value of the typed literal \"DATE\" is invalid: 'omni sentinel'. SQLSTATE: 42604"

// warehouse answers the three probes in the words of SQL release 4.2.0. An
// answer of "" is a success; a probe left nil must not be sent.
type warehouse struct{ script, tail, explain *string }

func said(message string) *string { return &message }

func (w warehouse) ask(t *testing.T) func(string) (DatabricksAnswer, error) {
	return func(sql string) (DatabricksAnswer, error) {
		answer, probe := w.tail, "tail"
		switch {
		case strings.Contains(sql, "DATE'omni sentinel'"):
			answer, probe = w.script, "script"
		case strings.HasSuffix(sql, "\n\n)"):
		case databricksWord(sql) == "EXPLAIN":
			answer, probe = w.explain, "EXPLAIN"
		default:
			t.Errorf("a statement was sent as it is: %q", sql)
		}
		if answer == nil {
			t.Errorf("the %s probe was sent: %q", probe, sql)
			return DatabricksAnswer{}, errors.New("not expected")
		}
		return DatabricksAnswer{Failed: *answer != "", Message: *answer}, nil
	}
}

func TestDatabricksVerdictReadsTheProbes(t *testing.T) {
	atParen := func(line string) *string {
		return said("\n[PARSE_SYNTAX_ERROR] Syntax error at or near ')': extra input ')'. SQLSTATE: 42601 (line " + line + ", pos 0)")
	}
	earlier := said("\n[PARSE_SYNTAX_ERROR] Syntax error at or near 'USING': missing 'REPLACE'. SQLSTATE: 42601 (line 1, pos 22)")
	planned := said("")
	for name, c := range map[string]struct {
		sql  string
		w    warehouse
		want string
	}{
		"both probes take it":   {"DROP TABLE a", warehouse{script: said(databricksSentinelRefused), tail: atParen("3")}, Accept},
		"a statement of lines":  {"SELECT\n1", warehouse{script: said(databricksSentinelRefused), tail: atParen("4")}, Accept},
		"a syntax error":        {"DROP a", warehouse{script: said("\n[PARSE_SYNTAX_ERROR] Syntax error at or near 'a'. SQLSTATE: 42601 (line 2, pos 5)")}, Reject},
		"a check of the tree":   {"DECLARE a", warehouse{script: said("\n[INVALID_SQL_SYNTAX.VARIABLE_TYPE_OR_DEFAULT_REQUIRED] Invalid SQL syntax")}, Reject},
		"a check with no name":  {"CREATE FUNCTION a() AS 's'", warehouse{script: said(" Operation not allowed: Missing language specification")}, Reject},
		"an unbound marker":     {"SELECT :p", warehouse{script: said("\n[UNBOUND_SQL_PARAMETER] Found the unbound parameter: p."), tail: atParen("3")}, Accept},
		"ANTLR gave up early":   {"INSERT INTO a REPLACE USING(a) SELECT a", warehouse{script: said(databricksSentinelRefused), tail: earlier, explain: planned}, Accept},
		"a script's statement":  {"LEAVE a", warehouse{script: said(databricksSentinelRefused), tail: earlier, explain: earlier}, Reject},
		"a Hive command's rule": {"COMMIT", warehouse{script: said(databricksSentinelRefused), tail: said("\n[INVALID_STATEMENT_OR_CLAUSE] The statement or clause: COMMIT is not valid."), explain: planned}, Accept},
		"two scripts":           {"BEGIN END; SELECT 1", warehouse{script: said(databricksSentinelRefused), tail: earlier}, Reject},
		"BEGIN ATOMIC":          {"BEGIN ATOMIC END", warehouse{script: said("\n[UNSUPPORTED_FEATURE.SQL_SCRIPTING_WITH_NESTED_ATOMIC_BODY] The feature is not supported"), tail: atParen("3")}, Accept},
		"SET takes the rest":    {"SET a = 1", warehouse{explain: planned}, Accept},
		"SET behind a comment":  {"/* a */ -- b\nset a = 1", warehouse{explain: planned}, Accept},
		"EXPLAIN SET":           {"EXPLAIN FORMATTED SET a", warehouse{explain: planned}, Accept},
		"SET with a marker":     {"SET QUERY_TAGS['a'] = ?", warehouse{explain: said("\n[UNBOUND_SQL_PARAMETER] Found the unbound parameter: _30.")}, Accept},
		"a feature turned off":  {"SET TAG ON SECRET a b", warehouse{explain: said("\n[UC_SECRETS_NOT_ENABLED] Support for Unity Catalog Secrets is not enabled.")}, Accept},
		"EXPLAIN in comments":   {"/* a */ EXPLAIN -- b\n/* c */ FORMATTED/* d */SET a = 1", warehouse{explain: planned}, Accept},
		"a bad SET":             {"SET a b", warehouse{explain: said("\n[INVALID_SET_SYNTAX] Expected format is 'SET'")}, Reject},
	} {
		got, err := DatabricksVerdict(c.sql, c.w.ask(t))
		if err != nil || got != c.want {
			t.Errorf("%s: %q: got %q, %v, want %q", name, c.sql, got, err, c.want)
		}
	}
}

func TestDatabricksVerdictIsNoVerdictWithoutAnAnswer(t *testing.T) {
	refused := said(databricksSentinelRefused)
	for name, c := range map[string]struct {
		sql string
		w   warehouse
	}{
		"the script ran":          {"SELECT 1", warehouse{script: said("")}},
		"the tail ran":            {"SELECT 1", warehouse{script: refused, tail: said("")}},
		"the tail's other error":  {"SELECT 1", warehouse{script: refused, tail: said("\n[TABLE_OR_VIEW_NOT_FOUND] a")}},
		"EXPLAIN's other error":   {"SHOW GRANTS ON a", warehouse{script: refused, tail: said("\n[PARSE_SYNTAX_ERROR] (line 1, pos 1)"), explain: said("\n[TABLE_OR_VIEW_NOT_FOUND] a")}},
		"an internal error":       {"SELECT 1", warehouse{script: said("\n[INTERNAL_ERROR] The Spark SQL phase parsing failed")}},
		"a failure with no words": {"SET a", warehouse{explain: said(" ")}},
	} {
		if got, err := DatabricksVerdict(c.sql, c.w.ask(t)); err == nil {
			t.Errorf("%s: got %q, want no verdict", name, got)
		}
	}
	if got, err := DatabricksVerdict("SELECT DATE'omni sentinel'", nil); err == nil {
		t.Errorf("a statement with the probe's literal: got %q, want no verdict", got)
	}
	lost := func(string) (DatabricksAnswer, error) { return DatabricksAnswer{}, errors.New("timeout") }
	for _, sql := range []string{"SELECT 1", "SET a"} {
		if got, err := DatabricksVerdict(sql, lost); err == nil {
			t.Errorf("%q with no answer: got %q, want no verdict", sql, got)
		}
	}
}

func TestDatabricksBody(t *testing.T) {
	for statement, want := range map[string]string{
		"":                               "",
		"SELECT 1":                       "SELECT 1",
		"SELECT 1 ; ;\n":                 "SELECT 1",
		"SELECT 1; -- a":                 "SELECT 1",
		"SELECT 1; -- a; b\n; /* c; */ ": "SELECT 1",
		"SELECT 1; /* a /* b */ ; */":    "SELECT 1",
		"SELECT 1; -- a \\\n b":          "SELECT 1",
		"SELECT /* a; */ 1 -- b":         "SELECT /* a; */ 1",
		"SELECT 1; SELECT 2;":            "SELECT 1; SELECT 2",
		"SELECT 1; /* a":                 "SELECT 1; /* a",
		"SELECT '; -- a'":                "SELECT '; -- a'",
		"SELECT 'a\\'; -- b'; -- c":      "SELECT 'a\\'; -- b'",
		"SELECT r'\\'; -- b":             "SELECT r'\\'",
		"SELECT `a; --`; --":             "SELECT `a; --`",
		"SELECT \"a; --\";":              "SELECT \"a; --\"",
		"AS $$a; -- d$$ ; -- e":          "AS $$a; -- d$$",
		"AS $b$ a; $$ -- $b$;":           "AS $b$ a; $$ -- $b$",
	} {
		if got := databricksBody(statement); got != want {
			t.Errorf("databricksBody(%q) = %q, want %q", statement, got, want)
		}
	}
	if got := databricksWord("/* a /* b */ */ -- c\nset a"); got != "SET" {
		t.Errorf("databricksWord read %q", got)
	}
}

// TestDatabricksProbesCannotRun holds what a probe adds after a statement
// outside any comment the statement ends in.
func TestDatabricksProbesCannotRun(t *testing.T) {
	for _, statement := range []string{
		"DROP TABLE a -- \\",
		"DROP TABLE a; -- b \\",
		"DROP TABLE a -- \\\n \\",
		"DROP TABLE a -- b\n-- \\",
		"DROP TABLE a /* b */ -- \\",
	} {
		sent := 0
		ask := func(sql string) (DatabricksAnswer, error) {
			sent++
			if strings.Contains(sql, "--") || strings.Contains(sql, "/*") {
				t.Errorf("a trailing comment was sent: %q", sql)
			}
			if sent == 1 {
				return DatabricksAnswer{Failed: true, Message: databricksSentinelRefused}, nil
			}
			if sql != "DROP TABLE a\n\n)" {
				t.Errorf("the tail probe was %q", sql)
			}
			return DatabricksAnswer{Failed: true, Message: "[PARSE_SYNTAX_ERROR] Syntax error at or near ')'. (line 3, pos 0)"}, nil
		}
		if got, err := DatabricksVerdict(statement, ask); got != Accept || err != nil {
			t.Errorf("DatabricksVerdict(%q) = %q, %v", statement, got, err)
		}
	}
	// Even an uncut comment ends before the addition.
	uncut := "DROP TABLE a -- \\" + databricksApart + ")"
	if rest := uncut[strings.Index(uncut, "--"):]; strings.Contains(rest[:databricksComment(rest)], ")") {
		t.Errorf("a comment hides the stray ) in %q", uncut)
	}
}
