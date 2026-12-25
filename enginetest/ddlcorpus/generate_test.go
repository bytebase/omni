package ddlcorpus

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// testDialect is an engine whose databases hold tables and sequences, and
// whose policies stand alone.
func testDialect() *Dialect {
	return &Dialect{
		Kinds: []Kind{
			{Name: "database", Missing: "db_missing"},
			{Name: "policy", Missing: "pol_missing", MaxName: 8},
			{Name: "table", Holder: InContainer, HasParts: true, Missing: "t_missing", CaseFolded: true},
			{Name: "sequence", Holder: InContainer, Missing: "seq_missing"},
			{Name: "column", Holder: InObject, Missing: "zz_missing"},
		},
		Container: "database", ContainerID: "db", Home: "rel",
		IfMissing: []string{"IF EXISTS"}, IfTaken: []string{"IF NOT EXISTS", "OR REPLACE"},
		MaxName: 10,
		Taken: func(objs *Objects, kind, container, table string) []string {
			switch kind {
			case "column":
				return objs.Parts(table, kind)[:1]
			case "database":
				return []string{"rel"}
			}
			return objs.Named(container, kind)[:1]
		},
	}
}

var testObjects = []FixtureObject{
	{Kind: "column", Path: "rel.t.b"}, {Kind: "column", Path: "rel.t.a"}, {Kind: "column", Path: "rel.other.a"},
	{Kind: "table", Path: "rel.t"}, {Kind: "table", Path: "rel.other"}, {Kind: "database", Path: "rel"},
	{Kind: "sequence", Path: "rel.s"}, {Kind: "policy", Path: "pol"},
}

// generate writes the cases of a corpus of one case, as "id: statement".
func generate(t *testing.T, d *Dialect, cs Case) []string {
	t.Helper()
	target := Target{Release: MustVersion("8.5")}
	c := &Corpus{Dialect: func(Target) *Dialect { return d }, Families: []*Family{{Name: "f", Cases: []Case{cs}}},
		Kinds: []Representative{{Object: "rel.other", Label: "other"}}}
	objs, err := NewObjects(d, slices.Clone(testObjects))
	if err != nil {
		t.Fatal(err)
	}
	cases, err := c.Generate(target, objs)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, g := range cases {
		s := g.ID + ": " + g.Statement
		if g.Mode != "" {
			s += " (" + g.Mode + ")"
		}
		out = append(out, s)
	}
	return out
}

func success(t *testing.T, statement string) Case {
	t.Helper()
	in, err := ParseIntent("success")
	if err != nil {
		t.Fatal(err)
	}
	return Case{ID: "x", Intent: in, Statement: statement}
}

func TestGenerate(t *testing.T) {
	for _, tc := range []struct {
		name, statement string
		want            []string
	}{
		{"a part", "ALTER TABLE {rel.t} DROP COLUMN {rel.t.a}", []string{
			"x: ALTER TABLE rel.t DROP COLUMN a",
			"x/case:rel.t: ALTER TABLE rel.T DROP COLUMN a",
			"x/case-db:rel.t: ALTER TABLE REL.t DROP COLUMN a",
			"x/missing:rel.t: ALTER TABLE rel.t_missing DROP COLUMN a",
			"x/missing-db:rel.t: ALTER TABLE db_missing.t DROP COLUMN a",
			"x/kind:rel.t=other: ALTER TABLE rel.other DROP COLUMN a",
			"x/case:rel.t.a: ALTER TABLE rel.t DROP COLUMN A",
			"x/missing:rel.t.a: ALTER TABLE rel.t DROP COLUMN zz_missing",
		}},
		// rel.other has no column b, so it does not stand in for rel.t.
		{"a part the other table lacks", "ALTER TABLE {rel.t} DROP COLUMN {rel.t.b}", []string{
			"x: ALTER TABLE rel.t DROP COLUMN b",
			"x/case:rel.t: ALTER TABLE rel.T DROP COLUMN b",
			"x/case-db:rel.t: ALTER TABLE REL.t DROP COLUMN b",
			"x/missing:rel.t: ALTER TABLE rel.t_missing DROP COLUMN b",
			"x/missing-db:rel.t: ALTER TABLE db_missing.t DROP COLUMN b",
			"x/case:rel.t.b: ALTER TABLE rel.t DROP COLUMN B",
			"x/missing:rel.t.b: ALTER TABLE rel.t DROP COLUMN zz_missing",
		}},
		{"an object that stands alone", "DROP PLACEMENT POLICY [IF EXISTS] {pol}", []string{
			"x: DROP PLACEMENT POLICY pol",
			"x/case:pol: DROP PLACEMENT POLICY POL",
			"x/missing:pol: DROP PLACEMENT POLICY pol_missing",
			"x/missing:pol+if-exists: DROP PLACEMENT POLICY IF EXISTS pol_missing",
			"x/clauses-on: DROP PLACEMENT POLICY IF EXISTS pol",
		}},
		{"a new name that stands alone", "CREATE PLACEMENT POLICY [IF NOT EXISTS] {new.policy:p2} FOLLOWERS=4", []string{
			"x: CREATE PLACEMENT POLICY p2 FOLLOWERS=4",
			"x/clauses-on: CREATE PLACEMENT POLICY IF NOT EXISTS p2 FOLLOWERS=4",
			"x/collision:p2=pol: CREATE PLACEMENT POLICY pol FOLLOWERS=4",
			"x/collision:p2=pol+if-not-exists: CREATE PLACEMENT POLICY IF NOT EXISTS pol FOLLOWERS=4",
			"x/long8:p2: CREATE PLACEMENT POLICY p2xxxxxx FOLLOWERS=4",
			"x/long9:p2: CREATE PLACEMENT POLICY p2xxxxxxx FOLLOWERS=4",
		}},
		{"a new name", "CREATE [OR REPLACE] TABLE {rel}.{new.table:n} (a INT)", []string{
			"x: CREATE TABLE rel.n (a INT)",
			"x/case:rel: CREATE TABLE REL.n (a INT)",
			"x/missing:rel: CREATE TABLE db_missing.n (a INT)",
			"x/clauses-on: CREATE OR REPLACE TABLE rel.n (a INT)",
			"x/collision:n=other: CREATE TABLE rel.other (a INT)",
			"x/collision:n=other+or-replace: CREATE OR REPLACE TABLE rel.other (a INT)",
			"x/case:n: CREATE TABLE rel.N (a INT)",
			"x/long10:n: CREATE TABLE rel.nxxxxxxxxx (a INT)",
			"x/long11:n: CREATE TABLE rel.nxxxxxxxxxx (a INT)",
		}},
		// Each name turns on the clause of its own item, not the others'.
		{"clauses at an ALTER's items", "ALTER TABLE {rel.t} DROP COLUMN [IF EXISTS] {rel.t.b}, ADD COLUMN [IF NOT EXISTS] {new.column:n} INT, DROP COLUMN [IF EXISTS] {rel.t.a}", []string{
			"x: ALTER TABLE rel.t DROP COLUMN b, ADD COLUMN n INT, DROP COLUMN a",
			"x/case:rel.t: ALTER TABLE rel.T DROP COLUMN b, ADD COLUMN n INT, DROP COLUMN a",
			"x/case-db:rel.t: ALTER TABLE REL.t DROP COLUMN b, ADD COLUMN n INT, DROP COLUMN a",
			"x/missing:rel.t: ALTER TABLE rel.t_missing DROP COLUMN b, ADD COLUMN n INT, DROP COLUMN a",
			"x/missing-db:rel.t: ALTER TABLE db_missing.t DROP COLUMN b, ADD COLUMN n INT, DROP COLUMN a",
			"x/case:rel.t.b: ALTER TABLE rel.t DROP COLUMN B, ADD COLUMN n INT, DROP COLUMN a",
			"x/missing:rel.t.b: ALTER TABLE rel.t DROP COLUMN zz_missing, ADD COLUMN n INT, DROP COLUMN a",
			"x/missing:rel.t.b+if-exists: ALTER TABLE rel.t DROP COLUMN IF EXISTS zz_missing, ADD COLUMN n INT, DROP COLUMN a",
			"x/case:rel.t.a: ALTER TABLE rel.t DROP COLUMN b, ADD COLUMN n INT, DROP COLUMN A",
			"x/missing:rel.t.a: ALTER TABLE rel.t DROP COLUMN b, ADD COLUMN n INT, DROP COLUMN zz_missing",
			"x/missing:rel.t.a+if-exists: ALTER TABLE rel.t DROP COLUMN b, ADD COLUMN n INT, DROP COLUMN IF EXISTS zz_missing",
			"x/clauses-on: ALTER TABLE rel.t DROP COLUMN IF EXISTS b, ADD COLUMN IF NOT EXISTS n INT, DROP COLUMN IF EXISTS a",
			"x/collision:n=a: ALTER TABLE rel.t DROP COLUMN b, ADD COLUMN a INT, DROP COLUMN a",
			"x/collision:n=a+if-not-exists: ALTER TABLE rel.t DROP COLUMN b, ADD COLUMN IF NOT EXISTS a INT, DROP COLUMN a",
			"x/long10:n: ALTER TABLE rel.t DROP COLUMN b, ADD COLUMN nxxxxxxxxx INT, DROP COLUMN a",
			"x/long11:n: ALTER TABLE rel.t DROP COLUMN b, ADD COLUMN nxxxxxxxxxx INT, DROP COLUMN a",
		}},
		{"no marker", "DROP TABLE rel.t", []string{"x: DROP TABLE rel.t"}},
	} {
		if diff := cmp.Diff(tc.want, generate(t, testDialect(), success(t, tc.statement))); diff != "" {
			t.Errorf("%s (-want +got):\n%s", tc.name, diff)
		}
	}
}

// TestGenerateOwnMutations: an engine's own mutations come of every case as
// written, and one that runs the same statement in another mode is a case of
// its own, where one that runs it in the same is dropped.
func TestGenerateOwnMutations(t *testing.T) {
	d := testDialect()
	d.Mutate = func(s *Subject) ([]Generated, error) {
		same := s.Mutation("same", s.Written.Statement)
		twin := s.Mutation("autocommit", s.Written.Statement)
		twin.Mode = "autocommit"
		return []Generated{same, twin}, nil
	}
	want := []string{"x: DROP TABLE rel.t", "x/autocommit: DROP TABLE rel.t (autocommit)"}
	if diff := cmp.Diff(want, generate(t, d, Case{ID: "x", Statement: "DROP TABLE rel.t"})); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}

	d.Mutate = func(s *Subject) ([]Generated, error) { return AlgorithmMutations(s, []string{"LOCK=NONE"}) }
	for statement, want := range map[string]string{
		"ALTER TABLE {rel.t} DROP COLUMN a":           "ALTER TABLE rel.t LOCK=NONE, DROP COLUMN a",
		"ALTER TABLE {rel.t}":                         "ALTER TABLE rel.t LOCK=NONE",
		"ALTER TABLE {rel.t} PARTITION BY HASH (a)":   "ALTER TABLE rel.t LOCK=NONE PARTITION BY HASH (a)",
		"CREATE INDEX i ON {rel.t} (a)":               "CREATE INDEX i ON rel.t (a) LOCK=NONE",
		"CREATE TABLE {rel}.x (a INT)":                "",
		"ALTER TABLE rel.t DROP COLUMN a -- unmarked": "",
	} {
		got := ""
		for _, l := range generate(t, d, success(t, statement)) {
			if s, ok := strings.CutPrefix(l, "x/lock=none: "); ok {
				got = s
			}
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", statement, got, want)
		}
	}
}

// TestGenerateValues: a dialect names the kinds of value a template marks,
// which its own mutations write otherwise; a value of another kind fails,
// naming the case, in its statement and in its setup.
func TestGenerateValues(t *testing.T) {
	d := testDialect()
	d.Values = []string{"column", "type"}
	d.Mutate = func(s *Subject) ([]Generated, error) {
		if want := []string{"CREATE TABLE u (a INT)"}; !slices.Equal(s.Written.Setup, want) {
			t.Errorf("the setup is %q, want %q", s.Written.Setup, want)
		}
		var out []Generated
		for i, tok := range s.Template.Toks {
			if tok.Kind != Value {
				continue
			}
			stmt, err := s.Template.Write(s.Objects, Rendering{}.With(fmt.Sprintf("value:%d", i), "<"+tok.Text+">"))
			if err != nil {
				return nil, err
			}
			out = append(out, s.Mutation(tok.Path, stmt))
		}
		return out, nil
	}
	const column = `z DECIMAL(10, 2) DEFAULT ('a,"b')`
	got := generate(t, d, Case{ID: "x", Setup: "CREATE TABLE u (a {type:INT})", Statement: "ALTER TABLE rel.t ADD {column:" + column + "}, w {type:NCHAR (3)}"})
	want := []string{
		"x: ALTER TABLE rel.t ADD " + column + ", w NCHAR (3)",
		"x/column: ALTER TABLE rel.t ADD <" + column + ">, w NCHAR (3)",
		"x/type: ALTER TABLE rel.t ADD " + column + ", w <NCHAR (3)>",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}

	for _, tc := range []struct {
		values []string
		cs     Case
		want   string
	}{
		{nil, Case{Statement: "ALTER TABLE {rel.t} ADD {column:z INT}"}, "x: {column:...} is a value of a kind the dialect does not list"},
		{d.Values, Case{Statement: "ALTER TABLE {rel.t} ADD CHECK ({expr:a > 0})"}, "x: {expr:...} is a value of a kind the dialect does not list"},
		{d.Values, Case{Setup: "CREATE TABLE u ({name:a} INT)", Statement: "DROP TABLE {rel.t}"}, "x: setup: {name:...} is a value of a kind the dialect does not list"},
		{nil, Case{Statement: "ALTER TABLE rel.t ADD z {type:INT} CHECK ({expr:z > 0}) {opts:a=1} COLLATE {coll:c}, COMMENT '{1: 2}'"}, ""},
	} {
		d := testDialect()
		d.Values = tc.values
		tc.cs.ID = "x"
		objs, err := NewObjects(d, slices.Clone(testObjects))
		if err != nil {
			t.Fatal(err)
		}
		c := &Corpus{Dialect: func(Target) *Dialect { return d }, Families: []*Family{{Name: "f", Cases: []Case{tc.cs}}}}
		msg := ""
		if _, err := c.Generate(Target{Release: MustVersion("8.5")}, objs); err != nil {
			msg = err.Error()
		}
		if msg != tc.want {
			t.Errorf("%q after %q: got %q, want %q", tc.cs.Statement, tc.cs.Setup, msg, tc.want)
		}
	}
}

func TestObjectsMarkers(t *testing.T) {
	objs, err := NewObjects(testDialect(), slices.Clone(testObjects))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ statement, want string }{
		{"DROP TABLE {rel.gone}", "the fixture has no object rel.gone (database, policy, table, sequence)"},
		{"ALTER TABLE {rel.t} DROP COLUMN {rel.t.gone}", "the fixture has no part rel.t.gone of an object (column)"},
		{"DROP FUNCTION {rel.t:sig}", "a routine is an object marker, {rel.t}, not a signature"},
	} {
		if _, err := ParseTemplate(tc.statement, nil, nil).Write(objs, Rendering{}); err == nil || err.Error() != tc.want {
			t.Errorf("%s: got %v, want %s", tc.statement, err, tc.want)
		}
	}
	back, err := ParseObjects(testDialect(), objs.Text())
	if err != nil {
		t.Fatal(err)
	}
	if back.Text() != objs.Text() || !strings.HasPrefix(objs.Text(), "database\trel\t\npolicy\tpol\t\ntable\trel.other\t\n") {
		t.Errorf("objects read back as\n%s\nnot\n%s", back.Text(), objs.Text())
	}
}

// TestObjectsCase: two paths a marker cannot tell apart fail, whatever
// their kinds, and one path twice does not.
func TestObjectsCase(t *testing.T) {
	_, err := NewObjects(testDialect(), []FixtureObject{{Kind: "table", Path: "rel.T"}, {Kind: "sequence", Path: "rel.t"}})
	if err == nil || !strings.Contains(err.Error(), "table rel.T and sequence rel.t, which differ in letter case alone") {
		t.Errorf("two paths of one name in two cases: %v", err)
	}
	if _, err := NewObjects(testDialect(), []FixtureObject{{Kind: "table", Path: "rel.t"}, {Kind: "sequence", Path: "rel.t"}}); err != nil {
		t.Error(err)
	}
}

// TestSplitSetup: a dialect that splits a setup gives the case each part,
// with its markers written.
func TestSplitSetup(t *testing.T) {
	d := testDialect()
	d.SplitSetup = func(s string) []string { return strings.Split(s, " GO ") }
	objs, err := NewObjects(d, slices.Clone(testObjects))
	if err != nil {
		t.Fatal(err)
	}
	c := &Corpus{Dialect: func(Target) *Dialect { return d }, Families: []*Family{{Cases: []Case{
		{ID: "x", Setup: "CREATE TABLE {rel}.u (a INT) GO CREATE VIEW rel.v AS SELECT * FROM {rel.t}", Statement: "DROP TABLE rel.u"}}}}}
	cases, err := c.Generate(fakeTarget, objs)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"CREATE TABLE rel.u (a INT)", "CREATE VIEW rel.v AS SELECT * FROM rel.t"}, cases[0].Setup); diff != "" {
		t.Errorf("setup (-want +got):\n%s", diff)
	}
}
