package catalog

import (
	"strings"
	"testing"
)

// TestSnapshotKeepsTextItCannotAnalyze checks that a synced schema takes a
// body and a rule that name what it does not hold, prints them as written,
// and still knows the tables they read; and that it refuses a form the
// server refuses whatever the schema holds.
func TestSnapshotKeepsTextItCannotAnalyze(t *testing.T) {
	c, err := LoadSQL("CREATE TABLE t (a int); CREATE TABLE u (a int)")
	if err != nil {
		t.Fatal(err)
	}
	c.snapshot = true
	if err := execAll(c, `
CREATE FUNCTION f() RETURNS int BEGIN ATOMIC SELECT a  FROM missing; SELECT a FROM t; END;
CREATE RULE r AS ON INSERT TO t WHERE missing.x  > 1 DO ALSO (DELETE FROM u  WHERE u.zz = new.a; INSERT INTO u VALUES (new.a));`); err != nil {
		t.Fatal(err)
	}
	for _, up := range c.userProcs {
		if got, want := c.procBody(up), "BEGIN ATOMIC\n SELECT a  FROM missing;\n SELECT t.a\n    FROM t;\nEND"; got != want {
			t.Errorf("body:\n%s\nwant:\n%s", got, want)
		}
	}
	for _, r := range c.rules {
		got := c.deparseRuleWhere(r) + " | " + strings.Join(c.deparseRuleActions(r), " | ")
		if want := "missing.x  > 1 | DELETE FROM u  WHERE u.zz = new.a | INSERT INTO u (a) VALUES (new.a)"; got != want {
			t.Errorf("rule: %s\nwant: %s", got, want)
		}
	}
	for sql, code := range map[string]string{
		"DROP TABLE u": CodeDependentObjects,
		"DROP TABLE t": CodeDependentObjects,
		"CREATE FUNCTION g() RETURNS int BEGIN ATOMIC SELECT a FROM missing; ANALYZE t; END":       CodeFeatureNotSupported,
		"CREATE RULE s AS ON INSERT TO t WHERE missing.x > 1 DO ALSO NOTIFY ch":                    CodeInvalidObjectDefinition,
		"CREATE RULE s AS ON DELETE TO t DO ALSO INSERT INTO u DEFAULT VALUES RETURNING missing.a": CodeFeatureNotSupported,
		"CREATE FUNCTION g() RETURNS int BEGIN ATOMIC SELECT a INTO x FROM t; END":                 CodeSyntaxError,
	} {
		assertErrorCode(t, execAll(c.Clone(), sql), code)
	}
}
