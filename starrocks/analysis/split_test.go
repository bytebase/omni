package analysis

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
)

type yamlLineCol struct {
	Line   int `yaml:"line"`
	Column int `yaml:"column"`
}

// splitCorpus mirrors Bytebase's split fixture, which records the 1-based
// line/column positions and the byte range its adapter reports.
type splitCorpus struct {
	Description string `yaml:"description"`
	Input       string `yaml:"input"`
	Result      []struct {
		Text     string      `yaml:"text"`
		Baseline int         `yaml:"baseline"`
		Start    yamlLineCol `yaml:"start"`
		End      yamlLineCol `yaml:"end"`
		Range    struct {
			Start int `yaml:"start"`
			End   int `yaml:"end"`
		} `yaml:"range"`
		Empty bool `yaml:"empty"`
	} `yaml:"result"`
}

func TestSplitCorpus(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "split.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var corpus []splitCorpus
	if err := yaml.Unmarshal(data, &corpus); err != nil {
		t.Fatal(err)
	}
	if len(corpus) == 0 {
		t.Fatal("split corpus is empty")
	}
	for _, tc := range corpus {
		t.Run(tc.Description, func(t *testing.T) {
			statements, err := Engine.Split(tc.Input)
			if err != nil {
				t.Fatal(err)
			}
			if len(statements) != len(tc.Result) {
				t.Fatalf("Split(%q) returned %d statements, want %d", tc.Input, len(statements), len(tc.Result))
			}
			for i, want := range tc.Result {
				got := statements[i]
				if got.Text != want.Text {
					t.Errorf("statement %d Text = %q, want %q", i, got.Text, want.Text)
				}
				if got.Empty != want.Empty {
					t.Errorf("statement %d Empty = %v, want %v", i, got.Empty, want.Empty)
				}
				if got.Start != want.Range.Start || got.End != want.Range.End {
					t.Errorf("statement %d range = [%d,%d), want [%d,%d)", i, got.Start, got.End, want.Range.Start, want.Range.End)
				}
				if line, column := lineColumn1(tc.Input, got.Start); line != want.Start.Line || column != want.Start.Column {
					t.Errorf("statement %d start = %d:%d, want %d:%d", i, line, column, want.Start.Line, want.Start.Column)
				}
				if line, column := lineColumn1(tc.Input, got.End); line != want.End.Line || column != want.End.Column {
					t.Errorf("statement %d end = %d:%d, want %d:%d", i, line, column, want.End.Line, want.End.Column)
				}
			}
		})
	}
}

func TestSplitEdges(t *testing.T) {
	for _, tc := range []struct {
		script string
		want   []analysis.Statement
	}{
		{"", nil},
		// A delimiter with no statement keeps its entry, marked Empty, so a
		// caller that accounts for every ';' sees each one.
		{";", []analysis.Statement{{Text: ";", Empty: true, Start: 0, End: 1}}},
		{";;;", []analysis.Statement{
			{Text: ";", Empty: true, Start: 0, End: 1},
			{Text: ";", Empty: true, Start: 1, End: 2},
			{Text: ";", Empty: true, Start: 2, End: 3},
		}},
		{"-- just a comment", []analysis.Statement{{Text: "-- just a comment", Empty: true, Start: 0, End: 17}}},
		{"SELECT 1", []analysis.Statement{{Text: "SELECT 1", Start: 0, End: 8}}},
		{"SELECT 1;", []analysis.Statement{{Text: "SELECT 1;", Start: 0, End: 9}}},
		{"SELECT 1; SELECT 2;", []analysis.Statement{
			{Text: "SELECT 1;", Start: 0, End: 9},
			{Text: " SELECT 2;", Start: 9, End: 19},
		}},
		// The run of delimiters after a statement is one empty chunk per ';'.
		{"SELECT 1;;", []analysis.Statement{
			{Text: "SELECT 1;", Start: 0, End: 9},
			{Text: ";", Empty: true, Start: 9, End: 10},
		}},
		{" SELECT 1 ; ", []analysis.Statement{
			{Text: " SELECT 1 ;", Start: 0, End: 11},
			{Text: " ", Empty: true, Start: 11, End: 12},
		}},
		{"BEGIN SELECT 1; END; SELECT 2;", []analysis.Statement{
			{Text: "BEGIN SELECT 1; END;", Start: 0, End: 20},
			{Text: " SELECT 2;", Start: 20, End: 30},
		}},
	} {
		got, err := Engine.Split(tc.script)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(tc.want) {
			t.Errorf("Split(%q) = %+v, want %+v", tc.script, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("Split(%q)[%d] = %+v, want %+v", tc.script, i, got[i], tc.want[i])
			}
		}
	}
}

// lineColumn1 converts a byte offset to a 1-based line and 1-based rune
// column, the position convention Bytebase's adapter reports.
func lineColumn1(script string, offset int) (int, int) {
	line, column := 1, 1
	for i := 0; i < offset && i < len(script); {
		r, size := utf8.DecodeRuneInString(script[i:])
		if r == '\n' {
			line++
			column = 1
		} else {
			column++
		}
		i += size
	}
	return line, column
}
