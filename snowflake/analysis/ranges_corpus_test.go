package analysis

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
)

func TestStatementRangesCorpus(t *testing.T) {
	type rangeCase struct {
		Statement string              `yaml:"statement"`
		Ranges    []analysis.LSPRange `yaml:"ranges"`
	}

	paths, err := filepath.Glob(filepath.Join("testdata", "statement-ranges", "*.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		raw, err := os.ReadFile(path)
		require.NoError(t, err)
		var cases []rangeCase
		require.NoError(t, yaml.Unmarshal(raw, &cases))
		require.NotEmpty(t, cases)

		for i, tc := range cases {
			if tc.Statement == "" {
				continue
			}
			got := Engine.StatementRanges(tc.Statement)
			require.Truef(t, slices.Equal(tc.Ranges, got), "%s case %d: got %+v, want %+v", path, i+1, got, tc.Ranges)
		}
	}
}
