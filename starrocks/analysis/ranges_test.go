package analysis

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
)

// rangesCorpus mirrors Bytebase's statement-range fixture, which records
// 0-based line and UTF-16 character positions.
type rangesCorpus struct {
	Statement string              `yaml:"statement"`
	Ranges    []analysis.LSPRange `yaml:"ranges"`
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
				if ranges := Engine.StatementRanges(tc.Statement); !slices.Equal(ranges, tc.Ranges) {
					t.Errorf("StatementRanges = %+v, want %+v", ranges, tc.Ranges)
				}
			})
		}
	}
}

func firstLine(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			return s[:i]
		}
	}
	return s
}

// onLine is the range of characters [start, end) on one line.
func onLine(line, start, end uint32) analysis.LSPRange {
	return analysis.LSPRange{
		Start: analysis.LSPPosition{Line: line, Character: start},
		End:   analysis.LSPPosition{Line: line, Character: end},
	}
}

func TestStatementRangesCommentOnlyBuffers(t *testing.T) {
	// A buffer that holds no statement still gets a range: an editor that
	// counts statement positions must not lose ground to it. For a comment-only
	// buffer the comment-only path supplies it; for '//' and '#' it is an
	// ordinary chunk the splitter keeps, because neither engine has those
	// comments (see containsCommentMarker).
	for _, tc := range []struct {
		script string
		want   []analysis.LSPRange
	}{
		{"-- note", []analysis.LSPRange{onLine(0, 0, 7)}},
		{"// note", []analysis.LSPRange{onLine(0, 0, 7)}},
		{"# note", []analysis.LSPRange{onLine(0, 0, 6)}},
		{"/* note */", []analysis.LSPRange{onLine(0, 0, 10)}},
		{"  -- note\n", []analysis.LSPRange{onLine(0, 2, 9)}},
		{"", nil},
		{";;", nil},
		{"  ", nil},
	} {
		if got := Engine.StatementRanges(tc.script); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("StatementRanges(%q) = %+v, want %+v", tc.script, got, tc.want)
		}
	}
}

func TestStatementRangesRedundantDelimiters(t *testing.T) {
	// A run of delimiters after a statement separates nothing, so it invents
	// no range of its own; a comment after them still gets one.
	for _, tc := range []struct {
		script string
		want   []analysis.LSPRange
	}{
		{"SELECT 1;;", []analysis.LSPRange{onLine(0, 0, 9)}},
		{"SELECT 1; ; ;", []analysis.LSPRange{onLine(0, 0, 9)}},
		{"SELECT 1;; ;\n-- note", []analysis.LSPRange{onLine(0, 0, 9), onLine(1, 0, 7)}},
	} {
		if got := Engine.StatementRanges(tc.script); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("StatementRanges(%q) = %+v, want %+v", tc.script, got, tc.want)
		}
	}
}
