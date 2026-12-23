package ddlcorpus

import (
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// TestAnswerDifferences holds the classification of a case's differing
// lines between two releases to the kinds of design §8.2.
func TestAnswerDifferences(t *testing.T) {
	cl := &classifier{
		eq: &Equivalences{
			values:  map[string]map[[2]string]bool{"pg_attribute.attstattarget": {{"-1", "∅"}: true}},
			renamed: map[string]string{"pg_collation.colliculocale": "pg_collation.colllocale"},
			newer:   map[string]string{"pg_collation.colllocale": "pg_collation.colliculocale"},
			aliases: map[[2]string]int{{"ATWrongRelkindError", "ATSimplePermissions"}: 15},
		},
		baselines: map[int]map[string]*shownRow{
			14: {},
			15: {"pg_constraint  only on 15": {cols: map[string]string{}}},
		},
		columns: map[int]map[string]map[string]bool{
			14: {"pg_attribute": {"attname": true}},
			15: {"pg_attribute": {"attname": true, "attcompression": true}},
		},
	}
	cases := []struct {
		name  string
		older string
		newer string
		want  []string // kind: line
	}{{
		name:  "wording",
		older: "result: ERROR 42809\nsite: renameatt_check (tablecmds.c)\nmessage: \"s\" is not a table\nchanges: none\n",
		newer: "result: ERROR 42809\nsite: renameatt_check (tablecmds.c)\nmessage: cannot rename columns of relation \"s\"\ndetail: This operation is not supported for sequences.\nchanges: none\n",
		want: []string{
			`wording: detail: ∅ → This operation is not supported for sequences.`,
			`wording: message: "s" is not a table → cannot rename columns of relation "s"`,
		},
	}, {
		name:  "an alias",
		older: "result: ERROR 42809\nsite: ATWrongRelkindError (tablecmds.c)\nmessage: \"i\" is not a table\nchanges: none\n",
		newer: "result: ERROR 42809\nsite: ATSimplePermissions (tablecmds.c)\nmessage: ALTER action ADD COLUMN cannot be performed on relation \"i\"\nchanges: none\n",
		want: []string{
			`wording: message: "i" is not a table → ALTER action ADD COLUMN cannot be performed on relation "i"`,
			`wording: site: ATWrongRelkindError → ATSimplePermissions`,
		},
	}, {
		name:  "another check",
		older: "result: ERROR 42809\nsite: addFkRecurseReferencing (tablecmds.c)\nmessage: m\nchanges: none\n",
		newer: "result: ERROR 42809\nsite: transformColumnDefinition (parse_utilcmd.c)\nmessage: m2\nchanges: none\n",
		want:  []string{`real: site: addFkRecurseReferencing → transformColumnDefinition`},
	}, {
		name:  "an outcome",
		older: "result: ok\nchanges: 1 rows\n- pg_attribute  table t column b\n",
		newer: "result: ERROR 2BP01\nsite: reportDependentObjects (dependency.c)\nmessage: m\nchanges: none\n",
		want:  []string{`real: result: ok → ERROR 2BP01 at reportDependentObjects`},
	}, {
		name:  "columns",
		older: "result: ok\nchanges: 2 rows\n+ pg_attribute  table t column c\n      attname = c\n      attstattarget = -1\n+ pg_collation  collation c\n      colliculocale = und\n",
		newer: "result: ok\nchanges: 2 rows\n+ pg_attribute  table t column c\n      attcompression = \n      attname = c\n      attstattarget = ∅\n+ pg_collation  collation c\n      colllocale = und\n",
		want: []string{
			`new column: pg_attribute  table t column c: attcompression`,
			`renamed column: pg_collation  collation c: colliculocale → colllocale`,
			`representation: pg_attribute  table t column c: attstattarget: -1 ↔ ∅`,
		},
	}, {
		name:  "a rendering and a reference",
		older: "result: ok\nchanges: 2 rows\n~ pg_rewrite  rule r on v\n      ev_action_text: SELECT t.a → SELECT t.a2\n≈ pg_rewrite  rule r on w\n      ev_action refs: f(int) → g(int)\n      ev_action_text: f(a) → g(a)\n",
		newer: "result: ok\nchanges: 2 rows\n~ pg_rewrite  rule r on v\n      ev_action_text: SELECT a → SELECT a2\n≈ pg_rewrite  rule r on w\n      ev_action refs: f(int) → h(int)\n      ev_action_text: f(a) → h(a)\n",
		want: []string{
			`real: pg_rewrite  rule r on w: ev_action refs: f(int) → g(int) → f(int) → h(int)`,
			`real: pg_rewrite  rule r on w: ev_action_text: f(a) → g(a) → f(a) → h(a)`,
			`rendering: pg_rewrite  rule r on v: ev_action_text: SELECT t.a → SELECT t.a2 → SELECT a → SELECT a2`,
		},
	}, {
		name:  "rows",
		older: "result: ok\nchanges: 1 rows\n- pg_type  type s\n",
		newer: "result: ok\nchanges: 1 rows\n≈ pg_constraint  only on 15\n      conbin_text: a → a2\n",
		want: []string{
			`baseline: ≈ pg_constraint  only on 15 (only on 15)`,
			`real: - pg_type  type s (only on 14)`,
		},
	}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, d := range cl.answerDifferences(parseAnswer("   STMT\n"+c.older), parseAnswer("   STMT\n"+c.newer), 14, 15, [2]map[string]*shownRow{}) {
				got = append(got, d.Kind+": "+d.Line)
			}
			if !slices.Equal(sorted(got), sorted(c.want)) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(sorted(got), "\n"), strings.Join(sorted(c.want), "\n"))
			}
		})
	}
}

func sorted(xs []string) []string {
	out := slices.Clone(xs)
	slices.Sort(out)
	return out
}

// TestSetupDifferences holds a case's line about a row its setup left on
// one release only to the setup (design §8.2), and holds the setup files'
// format to what Write writes.
func TestSetupDifferences(t *testing.T) {
	cl := &classifier{eq: &Equivalences{}, baselines: map[int]map[string]*shownRow{17: {}, 18: {}}}
	setup17 := parseSetup("changes: 1 rows\n~ pg_attribute  table t column a\n      attnotnull: f → t\n")
	setup18 := parseSetup("changes: 2 rows\n~ pg_attribute  table t column a\n      attnotnull: f → t\n+ pg_constraint  constraint t_a_not_null on table t\n      contype = n\n")
	older := parseAnswer("   STMT\nresult: ok\nchanges: 1 rows\n- pg_attribute  table t column a\n")
	newer := parseAnswer("   STMT\nresult: ok\nchanges: 2 rows\n- pg_attribute  table t column a\n- pg_constraint  constraint t_a_not_null on table t\n- pg_type  type s\n")
	var got []string
	for _, d := range cl.answerDifferences(older, newer, 17, 18, [2]map[string]*shownRow{setup17.rows, setup18.rows}) {
		got = append(got, d.Kind+": "+d.Line)
	}
	want := []string{
		`real: - pg_type  type s (only on 18)`,
		`setup: - pg_constraint  constraint t_a_not_null on table t (only on 18)`,
	}
	if !slices.Equal(sorted(got), sorted(want)) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(sorted(got), "\n"), strings.Join(sorted(want), "\n"))
	}

	a := newAnswers()
	key := ddlcorpus.SetupKey([]string{"ALTER TABLE t ALTER COLUMN a SET NOT NULL", "CREATE TABLE u (a int,\n  b int)"})
	a.Setups["f"] = map[string]map[string]string{key: {"17": "changes: none\n", "18": "changes: none\n", "12": "changes: 1 rows\n+ pg_class  table u\n      relkind = r\n"}}
	dir := t.TempDir()
	if err := a.Write(dir); err != nil {
		t.Fatal(err)
	}
	b, err := ReadAnswers(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := b.Setups["f"][key], a.Setups["f"][key]; len(got) != len(want) || got["12"] != want["12"] || got["18"] != want["18"] {
		t.Errorf("setups read back as %v, want %v", got, want)
	}
	if got := ddlcorpus.SetupKeyOf(key + "   ALTER TABLE t DROP COLUMN a\n"); got != key {
		t.Errorf("SetupKeyOf = %q, want %q", got, key)
	}
	if got, want := setupName(key), "(setup) ALTER TABLE t ALTER COLUMN a SET NOT NULL; CREATE TABLE u (a int, b int)"; got != want {
		t.Errorf("setupName = %q, want %q", got, want)
	}
}
