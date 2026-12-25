package ddlcorpus

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// table is a SHOW CREATE TABLE text of the lines.
func table(lines ...string) string {
	return "CREATE TABLE `t` (\n  " + strings.Join(lines, ",\n  ") + "\n) ENGINE=InnoDB"
}

// rows is a snapshot of rows "relation  name", each with columns "col=value".
func rows(rs map[string][]string) *Snapshot {
	s := NewSnapshot()
	for h, cols := range rs {
		rel, name, _ := strings.Cut(h, "  ")
		m := map[string]string{}
		for _, c := range cols {
			col, v, _ := strings.Cut(c, "=")
			m[col] = v
		}
		if err := s.Add(rel, name, &Row{Name: name, Cols: m}); err != nil {
			panic(err)
		}
	}
	return s
}

// differ compares one statement: what it changed on the engine, read back
// from an answer, and in omni.
func differ(t *testing.T, p *Comparison, engine, omni [2]map[string][]string) []string {
	t.Helper()
	delta, err := Delta(rows(engine[0]), rows(engine[1]))
	if err != nil {
		t.Fatal(err)
	}
	return p.differences(Target{Release: MustVersion("8.5")}, "db", ReadChanges(changesText(delta)), ChangesBetween(rows(omni[0]), rows(omni[1])))
}

func TestComparison(t *testing.T) {
	type state = map[string][]string
	type change = [2]state
	compared := &Comparison{Relations: map[string][]string{"tables": {"ENGINE", "COMMENT"}, "create": {"text"}, "names": nil}}
	a, b, x := "`a` int", "`b` int", "`x` int"
	for _, tc := range []struct {
		name         string
		p            *Comparison
		engine, omni change
		want         []string
	}{
		{"the same", compared,
			change{{"tables  t": {"ENGINE=InnoDB"}}, {"tables  t": {"ENGINE=MEMORY"}, "names  n": nil}},
			change{{"tables  t": {"ENGINE=InnoDB"}}, {"tables  t": {"ENGINE=MEMORY"}, "names  n": nil}}, nil},
		{"rows that come and go", compared,
			change{{"names  gone": nil}, {"names  new": nil, "tables  new": {"ENGINE=InnoDB"}}},
			change{{"names  gone": nil}, {"names  gone": nil, "names  other": nil}},
			[]string{"db + names  new", "db + tables  new", "db - names  gone", "omni + names  other"}},
		{"values of a new row", compared,
			change{{}, {"tables  t": {"ENGINE=InnoDB", "COMMENT="}}},
			change{{}, {"tables  t": {"ENGINE=MEMORY", "COMMENT="}}},
			[]string{"db + tables  t  ENGINE = InnoDB", "omni + tables  t  ENGINE = MEMORY"}},
		{"a row changed in place, by its new values", compared,
			change{{"tables  t": {"ENGINE=InnoDB", "COMMENT=x"}}, {"tables  t": {"ENGINE=InnoDB", "COMMENT=a\tb"}}},
			change{{"tables  t": {"ENGINE=MEMORY", "COMMENT=x"}}, {"tables  t": {"ENGINE=Aria", "COMMENT=y"}}},
			[]string{`db ~ tables  t  COMMENT = a\tb`, "omni ~ tables  t  COMMENT = y", "omni ~ tables  t  ENGINE = Aria"}},
		{"a row changed in place, of a relation with no columns", compared,
			change{{"names  n": {"A=1"}}, {"names  n": {"A=2"}}}, change{{"names  n": {"A=1"}}, {"names  n": {"A=1"}}}, nil},
		{"a relation and a column left out", compared,
			change{{"tables  t": {"ROWS=1"}}, {"tables  t": {"ROWS=2"}, "stats  s": nil}}, change{{"tables  t": nil}, {"tables  t": nil}}, nil},
		{"a text, less the difference its fixture has", compared,
			change{{"create  t": {"text=" + table("`a` int(11)", b)}}, {"create  t": {"text=" + table("`a` int(11)", b, x)}}},
			change{{"create  t": {"text=" + table(a, b)}}, {"create  t": {"text=" + table(a, b, x)}}}, nil},
		{"the lines of a text", compared,
			change{{"create  t": {"text=" + table(a, b)}}, {"create  t": {"text=" + table(a, x)}}},
			change{{"create  t": {"text=" + table(a, b)}}, {"create  t": {"text=" + table(a, b, "`x` bigint")}}},
			[]string{"db ~ create  t  text +   `x` int", "db ~ create  t  text -   `b` int", "omni ~ create  t  text +   `x` bigint"}},
		{"a text only one side changed", compared,
			change{{"create  t": {"text=" + table(a, b)}}, {"create  t": {"text=" + table(a)}}},
			change{{"create  t": {"text=" + table(a, b)}}, {"create  t": {"text=" + table(a, b)}}},
			[]string{"db ~ create  t  text -   `b` int"}},
		{"a line at another place", compared,
			change{{"create  t": {"text=" + table(a, b)}}, {"create  t": {"text=" + table(x, a, b)}}},
			change{{"create  t": {"text=" + table(a, b)}}, {"create  t": {"text=" + table(a, b, x)}}},
			[]string{"db ~ create  t  text ~   `x` int,", "omni ~ create  t  text ~   `b` int,", "omni ~ create  t  text ~   `x` int", "db ~ create  t  text ~   `b` int"}},
		{"a line at another place, where the fixture differs too", compared,
			change{{"create  t": {"text=" + table("`a` int(11)", b)}}, {"create  t": {"text=" + table(x, "`a` int(11)", b)}}},
			change{{"create  t": {"text=" + table(a, b)}}, {"create  t": {"text=" + table(a, b, x)}}},
			[]string{"db ~ create  t  text ~   `x` int", "omni ~ create  t  text ~   `x` int"}},
		{"a line of a new text twice", compared,
			change{{}, {"create  p": {"text=BEGIN\nEND;\nEND;\nEND"}}}, change{{}, {"create  p": {"text=BEGIN\nEND"}}},
			[]string{"db + create  p  text + END; ×2"}},
		{"nothing omni states changed", &Comparison{Relations: compared.Relations, Unjudged: true},
			change{{}, {"stats  s": nil, "stats  r": nil, "locks  l": nil}}, change{{}, {}}, []string{"unjudged locks, stats"}},
		{"nothing omni states changed, but omni changed something", &Comparison{Relations: compared.Relations, Unjudged: true},
			change{{}, {"stats  s": nil}}, change{{}, {"names  n": nil}}, []string{"omni + names  n"}},
		{"nothing changed", &Comparison{Relations: compared.Relations, Unjudged: true}, change{{}, {}}, change{{}, {}}, nil},
		{"rows that come alone, values and all", &Comparison{Relations: compared.Relations, AddedOnly: true},
			change{{"tables  t": {"ENGINE=InnoDB"}}, {"tables  t": {"ENGINE=MEMORY"}, "tables  u": {"ENGINE=InnoDB"}}},
			change{{"tables  t": {"ENGINE=InnoDB"}}, {"tables  t": {"ENGINE=Aria"}, "tables  u": {"ENGINE=MEMORY"}}},
			[]string{"db + tables  u  ENGINE = InnoDB", "omni + tables  u  ENGINE = MEMORY"}},
	} {
		got := differ(t, tc.p, tc.engine, tc.omni)
		want := map[string]bool{}
		for _, l := range tc.want {
			want[l] = true
		}
		for _, l := range got {
			if !want[l] {
				t.Errorf("%s: unexpected %q", tc.name, l)
			}
			delete(want, l)
		}
		for l := range want {
			t.Errorf("%s: lacks %q; got %q", tc.name, l, got)
		}
	}
}

// TestComparisonRewrite: names and values are brought to one form before
// they are compared, a row made again under one name is one changed in
// place, and a snapshot's own rows stay as they were.
func TestComparisonRewrite(t *testing.T) {
	p := &Comparison{Relations: map[string][]string{"defaults": {"definition"}, "tables": {"options"}},
		Rewrite: func(_ Target, c *Change) bool {
			if i := strings.Index(c.Name, "__"); i >= 0 {
				c.Name = c.Name[:i] + "<generated>"
			}
			for _, m := range []map[string]string{c.Old, c.New} {
				if v, ok := m["definition"]; ok {
					m["definition"] = strings.Trim(v, "()")
				}
				if v, ok := m["options"]; ok {
					m["options"], _, _ = strings.Cut(v, " AUTO_INCREMENT")
				}
			}
			return c.Name != "t.internal"
		}}
	type state = map[string][]string
	engine := [2]state{
		{"defaults  t.a__1": {"definition=((1))"}, "tables  t": {"options=x AUTO_INCREMENT=1"}},
		{"defaults  t.a__2": {"definition=((2))"}, "tables  t": {"options=x AUTO_INCREMENT=9"}, "tables  t.internal": nil}}
	if got := differ(t, p, engine, [2]state{{"defaults  t.a__7": {"definition=1"}}, {"defaults  t.a__8": {"definition=2"}}}); got != nil {
		t.Errorf("one default for another, on both: %q", got)
	}
	want := []string{"db ~ defaults  t.a<generated>  definition = 2"}
	if diff := cmp.Diff(want, differ(t, p, engine, [2]state{})); diff != "" {
		t.Errorf("one default for another, on the engine (-want +got):\n%s", diff)
	}
	after := rows(state{"defaults  t.b": {"definition=(3)"}})
	p.differences(Target{}, "db", nil, ChangesBetween(NewSnapshot(), after))
	if v := after.Rows["defaults"]["t.b"].Cols["definition"]; v != "(3)" {
		t.Errorf("the snapshot now holds %q", v)
	}
}

// TestRewritten: an older release's text is written as the newest writes it,
// by the rows of rewrites.tsv of the releases after it.
func TestRewritten(t *testing.T) {
	dir := t.TempDir()
	text := "# first\tcolumn\tpattern\treplacement\tnote\n8.1\tcreate.text\tint\\(\\d+\\)\tint\twidth\n8.5\tcreate.text\t /\\* INVALID \\*/\t\tmark\n8.5\tcreate\t^old\\.\tnew.\tname\n"
	if err := os.WriteFile(filepath.Join(dir, "rewrites.tsv"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	eq, err := ReadEquivalences(dir)
	if err != nil {
		t.Fatal(err)
	}
	const older = "a int(11),\n  b int(4) /* INVALID */"
	for release, want := range map[string]string{"7.5.8": "a int,\n  b int", "8.1.2": "a int(11),\n  b int(4)", "8.5.8": older} {
		if got := eq.Rewritten(MustVersion(release), "create", "text", older); got != want {
			t.Errorf("%s: %q, want %q", release, got, want)
		}
	}
	if got := eq.Rewritten(MustVersion("7.5.8"), "create", "", "old.t"); got != "new.t" {
		t.Errorf("a row's name: %q", got)
	}
}

// TestComparisonSkipRebuilt holds a row one side made again under its name,
// a row that went and one that came, out of both sides.
func TestComparisonSkipRebuilt(t *testing.T) {
	p := &Comparison{Relations: map[string][]string{"tables": {"ENGINE"}, "names": nil}, SkipRebuilt: true}
	engine := []Change{
		{Mark: "-", Relation: "tables", Name: "t"},
		{Mark: "+", Relation: "tables", Name: "t", New: map[string]string{"ENGINE": "MEMORY"}},
		{Mark: "+", Relation: "names", Name: "m"},
	}
	omni := []Change{{Mark: "~", Relation: "tables", Name: "t", Old: map[string]string{"ENGINE": "InnoDB"}, New: map[string]string{"ENGINE": "Aria"}}}
	got := p.differences(Target{}, "db", engine, omni)
	if want := []string{"db + names  m"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
