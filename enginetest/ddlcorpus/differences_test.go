package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// pgLikeRendering is a Rendering as PostgreSQL's corpus writes one: a
// column named _text, of rows whose " refs" columns agree.
func pgLikeRendering(_, col string, a, b map[string]string) bool {
	if !strings.HasSuffix(col, "_text") {
		return false
	}
	for _, c := range unionKeys(a, b) {
		if strings.HasSuffix(c, " refs") && a[c] != b[c] {
			return false
		}
	}
	return true
}

func differenceLines(ds []Difference) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Kind+": "+d.Line)
	}
	slices.Sort(out)
	return out
}

// TestAnswerDifferences holds the classification of a case's differing
// lines between two targets to its kinds.
func TestAnswerDifferences(t *testing.T) {
	cl := &classifier{
		Classification: &Classification{
			Eq: &Equivalences{
				values:  map[string]map[[2]string]bool{"pg_attribute.attstattarget": {{"-1", "∅"}: true}},
				renamed: map[string]string{"pg_collation.colliculocale": "pg_collation.colllocale"},
				newer:   map[string]string{"pg_collation.colllocale": "pg_collation.colliculocale"},
				since:   map[string]Version{"pg_collation.colliculocale": MustVersion("15")},
				aliases: map[[2]string]Version{{"ATWrongRelkindError", "ATSimplePermissions"}: MustVersion("15")},
			},
			Notices:   []string{"notice: ", "warning: "},
			Rendering: pgLikeRendering,
		},
		baselines: map[string]map[string]*shownRow{
			"14": {},
			"15": {"pg_constraint  only on 15": {cols: map[string]string{}}},
		},
		columns: map[string]map[string]map[string]bool{
			"14": {"pg_attribute": {"attname": true}},
			"15": {"pg_attribute": {"attname": true, "attcompression": true}},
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
		name:  "a target that names no site",
		older: "result: ERROR 1800\nsite: parse_sql (sql_parse.cc)\nmessage: Unknown ALGORITHM 'INSTANT'\nchanges: none\n",
		newer: "result: ERROR 1800\nmessage: Unknown ALGORITHM 'INSTANT'\nchanges: none\n",
	}, {
		name:  "an outcome",
		older: "result: ok\nchanges: 1 rows\n- pg_attribute  table t column b\n",
		newer: "result: ERROR 2BP01\nsite: reportDependentObjects (dependency.c)\nmessage: m\nchanges: none\n",
		want:  []string{`real: result: ok → ERROR 2BP01 at reportDependentObjects`},
	}, {
		name:  "an outcome with no site",
		older: "result: ERROR 1845\nmessage: m\nchanges: none\n",
		newer: "result: ok\nchanges: none\n",
		want:  []string{`real: result: ERROR 1845 → ok`},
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
			got := differenceLines(cl.answerDifferences(cl.parseAnswer("   STMT\n"+c.older), cl.parseAnswer("   STMT\n"+c.newer), "14", "15", [2]map[string]*shownRow{}))
			want := slices.Sorted(slices.Values(c.want))
			if !slices.Equal(got, want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// TestRewrites holds a rewrite to the pairs of targets that cross its
// release, where it accounts for a release change, and Stale to the
// rewrites no difference used.
func TestRewrites(t *testing.T) {
	eq := &Equivalences{rewrites: map[string][]Rewrite{
		"columns.COLUMN_TYPE": {{From: MustVersion("8.0.19"), Column: "columns.COLUMN_TYPE", Pattern: regexp.MustCompile(`^(tiny|small|medium|big)?int\([0-9]+\)`), Replace: "${1}int", Line: 2}},
		"columns.DATA_TYPE":   {{From: MustVersion("8.0.19"), Column: "columns.DATA_TYPE", Pattern: regexp.MustCompile(`^integer$`), Replace: "int", Line: 3}},
	}}
	cl := &classifier{Classification: &Classification{Eq: eq}, baselines: map[string]map[string]*shownRow{}}
	older := "result: ok\nchanges: 1 rows\n+ columns  rel.t.c\n      COLUMN_TYPE = int(11) unsigned\n"
	newer := "result: ok\nchanges: 1 rows\n+ columns  rel.t.c\n      COLUMN_TYPE = int unsigned\n"
	var all []Difference
	for _, c := range []struct {
		from, to string
		want     string
	}{
		{"8.0.18/lctn0", "8.0.19/lctn0", "release change: columns  rel.t.c: COLUMN_TYPE: int(11) unsigned → int unsigned"},
		{"5.7.44/lctn0", "9.7.4/lctn0", "release change: columns  rel.t.c: COLUMN_TYPE: int(11) unsigned → int unsigned"},
		{"8.0.19/lctn0", "8.0.20/lctn0", "real: columns  rel.t.c: COLUMN_TYPE: int(11) unsigned → int unsigned"},
	} {
		ds := cl.answerDifferences(cl.parseAnswer(older), cl.parseAnswer(newer), c.from, c.to, [2]map[string]*shownRow{})
		if got := differenceLines(ds); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s → %s: got %q, want %q", c.from, c.to, got, c.want)
		}
		if ds[0].Kind == KindRelease && ds[0].Rule != (Rule{"rewrites.tsv", 2}) {
			t.Errorf("%s → %s: rule %s, want rewrites.tsv:2", c.from, c.to, ds[0].Rule)
		}
		all = append(all, ds...)
	}
	if got, want := eq.Stale(all), []string{"rewrites.tsv:3 accounts for no line of the answers or baselines"}; !slices.Equal(got, want) {
		t.Errorf("Stale = %q, want %q", got, want)
	}
}

// TestRewritesTogether: where several rewrites turn one value or one row's
// name into the newer's, the line is counted under the first, and none of
// them is stale; one that changed a value that still differs is.
func TestRewritesTogether(t *testing.T) {
	cl := tablesClassifier(t, map[string]string{"rewrites.tsv": "" +
		"8.5\tshow create table.text\t\\bint\\([0-9]+\\)\tint\tno display width\n" +
		"8.5\tshow create table.text\t\\btinyint\\([0-9]+\\)\ttinyint\tthe same\n" +
		"8.5\tpartitions\t#SP#\t#sp#\tlower case\n" +
		"8.5\tpartitions\t#P#\t#p#\tthe same\n" +
		"8.5\ttables.COMMENT\ta\tb\tnever enough alone\n"}, nil)
	from, to := "8.1/x", "8.5/x"
	var all []Difference
	for _, tc := range []struct{ older, newer, want string }{
		{"~ show create table  t\n      text: a int(11), b tinyint(4) → a int(11), b tinyint(4), c int(11)\n",
			"~ show create table  t\n      text: a int, b tinyint → a int, b tinyint, c int\n",
			"release change: show create table  t: text: a int(11), b tinyint(4) → a int(11), b tinyint(4), c int(11) → a int, b tinyint → a int, b tinyint, c int (rewrites.tsv:1 rewrites.tsv:2)"},
		{"+ partitions  t#P#p0#SP#s0\n", "+ partitions  t#p#p0#sp#s0\n",
			"release change: partitions  t#P#p0#SP#s0 → partitions  t#p#p0#sp#s0 (rewrites.tsv:3 rewrites.tsv:4)"},
		{"+ tables  t\n      COMMENT = a\n", "+ tables  t\n      COMMENT = c\n", "real: tables  t: COMMENT: a → c"},
	} {
		ds := cl.answerDifferences(cl.parseAnswer("   STMT\nresult: ok\nchanges: 1 rows\n"+tc.older), cl.parseAnswer("   STMT\nresult: ok\nchanges: 1 rows\n"+tc.newer), from, to, [2]map[string]*shownRow{})
		all = append(all, ds...)
		var got []string
		for _, d := range ds {
			l := d.Kind + ": " + d.Line
			if d.Kind == KindRelease {
				l += " (" + strings.Trim(fmt.Sprint(append([]Rule{d.Rule}, d.more...)), "[]") + ")"
			}
			got = append(got, l)
		}
		if want := []string{tc.want}; !slices.Equal(got, want) {
			t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), tc.want)
		}
	}
	if got, want := cl.Eq.Stale(all), []string{"rewrites.tsv:5 accounts for no line of the answers or baselines"}; !slices.Equal(got, want) {
		t.Errorf("Stale = %q, want %q", got, want)
	}
}

// TestSetupDifferences holds a case's line about a row its setup left on
// one target only to the setup, and names a setup by its statements.
func TestSetupDifferences(t *testing.T) {
	cl := &classifier{Classification: &Classification{Eq: &Equivalences{}}, baselines: map[string]map[string]*shownRow{"17": {}, "18": {}}}
	setup17 := parseSetup("changes: 1 rows\n~ pg_attribute  table t column a\n      attnotnull: f → t\n")
	setup18 := parseSetup("changes: 2 rows\n~ pg_attribute  table t column a\n      attnotnull: f → t\n+ pg_constraint  constraint t_a_not_null on table t\n      contype = n\n")
	older := cl.parseAnswer("   STMT\nresult: ok\nchanges: 1 rows\n- pg_attribute  table t column a\n")
	newer := cl.parseAnswer("   STMT\nresult: ok\nchanges: 2 rows\n- pg_attribute  table t column a\n- pg_constraint  constraint t_a_not_null on table t\n- pg_type  type s\n")
	got := differenceLines(cl.answerDifferences(older, newer, "17", "18", [2]map[string]*shownRow{setup17.rows, setup18.rows}))
	want := []string{
		`real: - pg_type  type s (only on 18)`,
		`setup: - pg_constraint  constraint t_a_not_null on table t (only on 18)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	key := SetupKey([]string{"ALTER TABLE t ALTER COLUMN a SET NOT NULL", "CREATE TABLE u (a int,\n  b int)"})
	if got, want := setupName(key), "(setup) ALTER TABLE t ALTER COLUMN a SET NOT NULL; CREATE TABLE u (a int, b int)"; got != want {
		t.Errorf("setupName = %q, want %q", got, want)
	}
}

// TestDifferencesTextOrder holds the difference file's totals to the
// chain's order, which is not the targets' names' order.
func TestDifferencesTextOrder(t *testing.T) {
	ds := []Difference{
		{Case: "c", From: "8.0.11", To: "9.7.4", Kind: KindReal, Line: "result: ok → ERROR 1064"},
		{Case: "c", From: "5.7.44", To: "8.0.11", Kind: KindWording, Line: "message: a → b"},
	}
	got := DifferencesText("# header\n", []string{"5.7.44", "8.0.11", "9.7.4"}, ds)
	want := "# header\n#\n# releases  real | rendering | baseline | wording | representation | new column | renamed column | release change | setup\n" +
		"# 5.7.44 → 8.0.11  0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0\n" +
		"# 8.0.11 → 9.7.4  1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0\n" +
		"\n== c  8.0.11 → 9.7.4\nreal: result: ok → ERROR 1064\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// tablesClassifier is a classifier of answers as MySQL's corpus writes them,
// on equivalence tables of the given text, with the columns each target's
// readout shows.
func tablesClassifier(t *testing.T, tables map[string]string, columns map[string]map[string]map[string]bool) *classifier {
	t.Helper()
	dir := t.TempDir()
	for name, text := range tables {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	eq, err := ReadEquivalences(dir)
	if err != nil {
		t.Fatal(err)
	}
	return &classifier{
		Classification: &Classification{
			Eq:      eq,
			Notices: []string{"warning: ", "note: ", "error: "},
			NoticeKey: func(n string) string {
				level, rest, _ := strings.Cut(n, ": ")
				code, _, _ := strings.Cut(rest, " ")
				return level + ": " + code
			},
			Reported: []string{"rows affected"},
		},
		baselines: map[string]map[string]*shownRow{},
		columns:   columns,
	}
}

// classified is the kinds and lines, with the rule of each release change,
// of the differences between two answers.
func classified(cl *classifier, older, newer, from, to string) []string {
	var out []string
	for _, d := range cl.answerDifferences(cl.parseAnswer("   STMT\n"+older), cl.parseAnswer("   STMT\n"+newer), from, to, [2]map[string]*shownRow{}) {
		l := d.Kind + ": " + d.Line
		if d.Kind == KindRelease {
			l += " (" + d.Rule.String() + ")"
		}
		out = append(out, l)
	}
	slices.Sort(out)
	return out
}

// TestReleaseChangeLines holds an answer's own lines, its result, notices
// and the lines Reported names, to the rows of changes.tsv that name them.
func TestReleaseChangeLines(t *testing.T) {
	cl := tablesClassifier(t, map[string]string{"changes.tsv": "" +
		"8.0.12\tresult\t^ERROR 1215 → ERROR 1822$\t\t\tanother code\n" +
		"8.0.17\tnotices\t^∅ → warning: 1681 Integer display width\t\t\ta deprecation\n" +
		"8.0.17\tnotices\t^∅ → warning: 3856 \t\t\tanother\n" +
		"8.0.28\tnotices\t^∅ → warning: 1287 'ASCII'\t\t\tanother\n" +
		"8.0.16\trows affected\t^0 → 3$\t\t\ta check\n",
	}, nil)
	const width = "warning: 1681 Integer display width is deprecated."
	cases := []struct {
		name, from, to, older, newer string
		want                         []string
	}{{
		name: "a result, and the notices beside it",
		from: "8.0.11/lctn0", to: "8.0.12/lctn0",
		older: "result: ERROR 1215\nwarning: 150 Create table 't' with foreign key constraint failed.\nchanges: none\n",
		newer: "result: ERROR 1822\nchanges: none\n",
		want: []string{
			"release change: notices: warning: 150 Create table 't' with foreign key constraint failed. → ∅ (changes.tsv:1)",
			"release change: result: ERROR 1215 → ERROR 1822 (changes.tsv:1)",
		},
	}, {
		name: "a result on a pair that does not cross the row's release",
		from: "8.0.12/lctn0", to: "8.0.13/lctn0",
		older: "result: ERROR 1215\nchanges: none\n",
		newer: "result: ERROR 1822\nchanges: none\n",
		want:  []string{"real: result: ERROR 1215 → ERROR 1822"},
	}, {
		name: "notices that rows account for one at a time",
		from: "8.0.16/lctn0", to: "8.0.17/lctn0",
		older: "result: ok\nrows affected: 0\nchanges: none\n",
		newer: "result: ok\nrows affected: 0\n" + width + "\nwarning: 3856 AUTO_INCREMENT support for FLOAT/DOUBLE columns is deprecated.\nchanges: none\n",
		want:  []string{"release change: notices: ∅ → " + width + "; warning: 3856 AUTO_INCREMENT support for FLOAT/DOUBLE columns is deprecated. (changes.tsv:2)"},
	}, {
		name: "a notice no row accounts for",
		from: "8.0.16/lctn0", to: "8.0.17/lctn0",
		older: "result: ok\nrows affected: 0\nchanges: none\n",
		newer: "result: ok\nrows affected: 0\n" + width + "\nwarning: 1287 'BINARY as attribute of a type' is deprecated.\nchanges: none\n",
		want:  []string{"real: notices: ∅ → " + width + "; warning: 1287 'BINARY as attribute of a type' is deprecated."},
	}, {
		name: "a notice matched by its text before its key",
		from: "8.0.27/lctn0", to: "8.0.28/lctn0",
		older: "result: ok\nrows affected: 0\nwarning: 1287 'BINARY' is deprecated.\nchanges: none\n",
		newer: "result: ok\nrows affected: 0\nwarning: 1287 'ASCII' is deprecated.\nwarning: 1287 'BINARY' is deprecated.\nchanges: none\n",
		want:  []string{"release change: notices: warning: 1287 'BINARY' is deprecated. → warning: 1287 'ASCII' is deprecated.; warning: 1287 'BINARY' is deprecated. (changes.tsv:4)"},
	}, {
		name: "a notice's text alone",
		from: "8.0.16/lctn0", to: "8.0.17/lctn0",
		older: "result: ok\nrows affected: 0\nwarning: 1287 'a' is deprecated.\nchanges: none\n",
		newer: "result: ok\nrows affected: 0\nwarning: 1287 'a' is deprecated and will be removed.\nchanges: none\n",
		want:  []string{"wording: notices: warning: 1287 'a' is deprecated. → warning: 1287 'a' is deprecated and will be removed."},
	}, {
		name: "a line Reported names",
		from: "8.0.14/lctn0", to: "8.0.16/lctn0",
		older: "result: ok\nrows affected: 0\nchanges: none\n",
		newer: "result: ok\nrows affected: 3\nchanges: none\n",
		want:  []string{"release change: rows affected: 0 → 3 (changes.tsv:5)"},
	}, {
		name: "a line Reported names on a pair that does not cross the row's release",
		from: "8.0.16/lctn0", to: "8.0.17/lctn0",
		older: "result: ok\nrows affected: 0\nchanges: none\n",
		newer: "result: ok\nrows affected: 3\nchanges: none\n",
		want:  []string{"real: rows affected: 0 → 3"},
	}}
	var all []Difference
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := classified(cl, c.older, c.newer, c.from, c.to)
			if want := slices.Sorted(slices.Values(c.want)); !slices.Equal(got, want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
		all = append(all, cl.answerDifferences(cl.parseAnswer("   STMT\n"+c.older), cl.parseAnswer("   STMT\n"+c.newer), c.from, c.to, [2]map[string]*shownRow{})...)
	}
	// a line two rows account for, one notice each, uses both
	if stale := cl.Eq.Stale(all); len(stale) > 0 {
		t.Errorf("Stale = %q, want none", stale)
	}
}

// TestChangedOnOne holds a column one target's row shows changed and the
// other's does not to the row of changes.tsv that names it, where
// Classification.ChangedOnOne asks for it, and to a condition on the row.
func TestChangedOnOne(t *testing.T) {
	columns := map[string]map[string]map[string]bool{
		"8.0.28/lctn0": {"innodb_tables": {"INSTANT_COLS": true, "N_COLS": true}},
		"5.7.44/lctn0": {"tables": {"AUTO_INCREMENT": true, "ENGINE": true}},
	}
	cl := tablesClassifier(t, map[string]string{"changes.tsv": "" +
		"8.0.29\tinnodb_tables\t.\t\tINSTANT_COLS\trow versions\n" +
		"8.0.11\ttables\t.\tENGINE ~ (^|→ )MEMORY$\tAUTO_INCREMENT\ta counter\n",
	}, columns)
	instant := func(on bool) []string {
		cl.ChangedOnOne = on
		return classified(cl,
			"result: ok\nchanges: 1 rows\n~ innodb_tables  rel/t\n      INSTANT_COLS: 0 → 4\n      N_COLS: 7 → 8\n",
			"result: ok\nchanges: 1 rows\n~ innodb_tables  rel/t\n      N_COLS: 7 → 8\n      TOTAL_ROW_VERSIONS: 0 → 1\n",
			"8.0.28/lctn0", "8.0.29/lctn0")
	}
	if got, want := instant(true), []string{
		"new column: innodb_tables  rel/t: TOTAL_ROW_VERSIONS",
		"release change: innodb_tables  rel/t: INSTANT_COLS: shown only on 8.0.28/lctn0: 0 → 4 (changes.tsv:1)",
	}; !slices.Equal(got, want) {
		t.Errorf("on: got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got, want := instant(false), []string{
		"new column: innodb_tables  rel/t: TOTAL_ROW_VERSIONS",
		"real: innodb_tables  rel/t: INSTANT_COLS: shown only on 8.0.28/lctn0: 0 → 4",
	}; !slices.Equal(got, want) {
		t.Errorf("off: got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	cl.ChangedOnOne = true
	for _, c := range []struct{ engine, want string }{
		{"InnoDB → MEMORY", "release change: tables  rel.t: AUTO_INCREMENT: shown only on 8.0.11/lctn0: ∅ → 1 (changes.tsv:2)"},
		{"InnoDB → ARCHIVE", "real: tables  rel.t: AUTO_INCREMENT: shown only on 8.0.11/lctn0: ∅ → 1"},
	} {
		got := classified(cl,
			"result: ok\nchanges: 1 rows\n~ tables  rel.t\n      ENGINE: "+c.engine+"\n",
			"result: ok\nchanges: 1 rows\n~ tables  rel.t\n      AUTO_INCREMENT: ∅ → 1\n      ENGINE: "+c.engine+"\n",
			"5.7.44/lctn0", "8.0.11/lctn0")
		if !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: got %q, want %q", c.engine, got, c.want)
		}
	}
}

// TestRenameRows holds the row rewrites of rewrites.tsv to the rows the
// newer target shows: rows rename together, in the file's order, to a name
// the newer shows, and two rows that would share a name keep theirs.
func TestRenameRows(t *testing.T) {
	cl := tablesClassifier(t, map[string]string{"rewrites.tsv": "" +
		"8.0.11\tinnodb_foreign_cols\t\\.1$\t.2\tfrom 1\n" +
		"8.0.11\tinnodb_foreign_cols\t\\.0$\t.1\tthe same\n" +
		"8.0.11\tinnodb_fields\t\\.[01]$\t.1\ttwo into one\n",
	}, nil)
	cases := []struct {
		name, older, newer string
		want               []string
	}{{
		name:  "a shift",
		older: "+ innodb_foreign_cols  other/fk.0\n+ innodb_foreign_cols  other/fk.1\n",
		newer: "+ innodb_foreign_cols  other/fk.1\n+ innodb_foreign_cols  other/fk.2\n",
		want: []string{
			"release change: innodb_foreign_cols  other/fk.0 → innodb_foreign_cols  other/fk.1 (rewrites.tsv:2)",
			"release change: innodb_foreign_cols  other/fk.1 → innodb_foreign_cols  other/fk.2 (rewrites.tsv:1)",
		},
	}, {
		name:  "a name the newer does not show",
		older: "+ innodb_foreign_cols  other/fk.0\n",
		newer: "+ innodb_foreign_cols  other/fk.2\n",
		want: []string{
			"real: + innodb_foreign_cols  other/fk.0 (only on 5.7.44/lctn0)",
			"real: + innodb_foreign_cols  other/fk.2 (only on 8.0.11/lctn0)",
		},
	}, {
		name:  "a collision",
		older: "+ innodb_fields  rel/t.k.0\n+ innodb_fields  rel/t.k.1\n",
		newer: "+ innodb_fields  rel/t.k.1\n",
		want:  []string{"real: + innodb_fields  rel/t.k.0 (only on 5.7.44/lctn0)"},
	}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := classified(cl, "result: ok\nchanges: rows\n"+c.older, "result: ok\nchanges: rows\n"+c.newer, "5.7.44/lctn0", "8.0.11/lctn0")
			if want := slices.Sorted(slices.Values(c.want)); !slices.Equal(got, want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// TestRenamedSince holds a removed column of renamed.tsv to the pairs that
// cross its release.
func TestRenamedSince(t *testing.T) {
	cl := tablesClassifier(t, map[string]string{"renamed.tsv": "innodb_tables.FILE_FORMAT\t\t8.0.11\tremoved\n"}, nil)
	older := "result: ok\nchanges: 1 rows\n+ innodb_tables  rel/t\n      FILE_FORMAT = Barracuda\n      FLAG = 33\n"
	newer := "result: ok\nchanges: 1 rows\n+ innodb_tables  rel/t\n      FLAG = 33\n"
	for _, c := range []struct{ from, to, want string }{
		{"5.7.44/lctn0", "8.0.11/lctn0", "renamed column: innodb_tables  rel/t: FILE_FORMAT → ∅"},
		{"8.0.11/lctn0", "8.0.12/lctn0", "real: innodb_tables  rel/t: FILE_FORMAT: shown only on 8.0.11/lctn0: Barracuda"},
	} {
		if got := classified(cl, older, newer, c.from, c.to); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s → %s: got %q, want %q", c.from, c.to, got, c.want)
		}
	}
}

// TestDifferencesTextReleaseChanges holds the count of release changes to
// the chain's order of each pair, the older target first and then the
// newer, which pairs from one target to two others need.
func TestDifferencesTextReleaseChanges(t *testing.T) {
	ds := []Difference{
		{Case: "a", From: "5.7.44", To: "8.0.12", Kind: KindRelease, Line: "l", Rule: Rule{"changes.tsv", 1}},
		{Case: "b", From: "5.7.44", To: "8.0.11", Kind: KindRelease, Line: "l", Rule: Rule{"changes.tsv", 2}},
		{Case: "c", From: "5.7.44", To: "8.0.11", Kind: KindRelease, Line: "l", Rule: Rule{"changes.tsv", 2}},
	}
	got := DifferencesText("# header\n", []string{"5.7.44", "8.0.11", "8.0.12"}, ds)
	want := "# release changes\n" +
		"# 5.7.44 → 8.0.11  changes.tsv:2  2 lines\n" +
		"# 5.7.44 → 8.0.12  changes.tsv:1  1 lines\n"
	if !strings.Contains(got, want) {
		t.Errorf("got\n%s\nwant it to hold\n%s", got, want)
	}
}

// TestClassifySeveralErrors: the codes of every error of an answer, and
// whether it ended the transaction, are what it did; the text of the errors
// after the first is wording.
func TestClassifySeveralErrors(t *testing.T) {
	answer := func(more []Error, ended bool) *Answer {
		return &Answer{Statement: "ALTER TABLE t ADD CONSTRAINT c CHECK (a > 0)", Code: "2714", Message: "c exists", Lines: []string{"state: 5"}, More: more, Ended: ended}
	}
	see := Error{Code: "1750", Site: "f", File: "a.cc", Message: "Could not create it.\nSee before.", Lines: []string{"state: 0"}}
	reworded := see
	reworded.Message = "Could not create the constraint."
	for _, tc := range []struct {
		name     string
		from, to *Answer
		want     string // kind: line, "" for none
	}{
		{"alike", answer([]Error{see}, true), answer([]Error{see}, true), ""},
		{"an error fewer", answer([]Error{see}, false), answer(nil, false), KindReal + ": result: ERROR 2714, 1750 → ERROR 2714"},
		{"the transaction goes on", answer(nil, true), answer(nil, false), KindReal + ": result: ERROR 2714, transaction ended → ERROR 2714"},
		{"worded otherwise", answer([]Error{see}, true), answer([]Error{reworded}, true),
			KindWording + ": then 1: site: f (a.cc)\nmessage: Could not create it.\nSee before.\nstate: 0 → site: f (a.cc)\nmessage: Could not create the constraint.\nstate: 0"},
	} {
		ans := NewAnswers([]string{"15", "16"}, "a test")
		for tg, a := range map[string]*Answer{"15": tc.from, "16": tc.to} {
			if err := ans.Merge(tg, []Recorded{{ID: "x", Family: "f", Answer: a}}); err != nil {
				t.Fatal(err)
			}
		}
		ds, err := Classify(&Classification{Answers: ans, Chain: []string{"15", "16"}, Eq: &Equivalences{}})
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, d := range ds {
			got += d.Kind + ": " + d.Line
		}
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
	text := answer([]Error{see}, true).Text()
	if got := WithoutSite(text); strings.Contains(got, "site") || len(strings.Split(text, "\n"))-len(strings.Split(got, "\n")) != 1 {
		t.Errorf("without its sites:\n%s", got)
	}
	if got := ResultOf(text); got != "2714" {
		t.Errorf("result %q, want the first error's", got)
	}
}
