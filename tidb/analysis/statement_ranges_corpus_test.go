package analysis

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
)

// The corpus in testdata/statement-ranges is Bytebase's TiDB statement-range
// fixture, which the editor fixture was recorded from. It is reproduced here,
// never re-recorded against this implementation.
//
// A range is asserted at the position the editor sees it: 0-based lines and
// UTF-16 code-unit columns.

type rangesCorpus struct {
	Statement string `yaml:"statement"`
	Ranges    []struct {
		Start yamlLineCharacter `yaml:"start"`
		End   yamlLineCharacter `yaml:"end"`
	} `yaml:"ranges"`
}

type yamlLineCharacter struct {
	Line      uint32 `yaml:"line"`
	Character uint32 `yaml:"character"`
}

func TestStatementRangesCorpus(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "statement-ranges", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("statement-range corpus is empty")
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var corpus []rangesCorpus
		if err := yaml.Unmarshal(data, &corpus); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, tc := range corpus {
			if tc.Statement == "" {
				continue
			}
			t.Run(path+"/"+firstLine(tc.Statement), func(t *testing.T) {
				var want []analysis.LSPRange
				for _, r := range tc.Ranges {
					want = append(want, analysis.LSPRange{Start: analysis.LSPPosition(r.Start), End: analysis.LSPPosition(r.End)})
				}
				if got := Engine.StatementRanges(tc.Statement); !slices.Equal(got, want) {
					t.Errorf("StatementRanges = %+v, want %+v", got, want)
				}
			})
		}
	}
}
