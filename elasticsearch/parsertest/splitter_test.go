package parsertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	esanalysis "github.com/bytebase/omni/elasticsearch/analysis"
)

func TestSplit(t *testing.T) {
	type statementCase struct {
		Text  string             `yaml:"text,omitempty"`
		Start analysis.Position  `yaml:"start,omitempty"`
		End   analysis.Position  `yaml:"end,omitempty"`
		Range analysis.ByteRange `yaml:"range,omitempty"`
	}
	type testCase struct {
		Description   string          `yaml:"description,omitempty"`
		Statement     string          `yaml:"statement,omitempty"`
		ExpectedCount int             `yaml:"expectedCount"`
		Statements    []statementCase `yaml:"statements,omitempty"`
	}

	cases := loadYAML[testCase](t, "splitter.yaml")

	for _, tc := range cases {
		t.Run(tc.Description, func(t *testing.T) {
			got, err := esanalysis.Engine.Split(tc.Statement)
			require.NoErrorf(t, err, "description: %s", tc.Description)
			require.Lenf(t, got, tc.ExpectedCount, "description: %s", tc.Description)

			for i, want := range tc.Statements {
				if i >= len(got) {
					break
				}
				stmt := got[i]
				if want.Text != "" {
					require.Equalf(t, want.Text, stmt.Text, "description: %s, statement[%d].text", tc.Description, i)
				}
				if want.Start != (analysis.Position{}) {
					require.Equalf(t, want.Start, analysis.PositionAt(tc.Statement, stmt.Start), "description: %s, statement[%d].start", tc.Description, i)
				}
				if want.End != (analysis.Position{}) {
					require.Equalf(t, want.End, analysis.PositionAt(tc.Statement, stmt.End), "description: %s, statement[%d].end", tc.Description, i)
				}
				if want.Range != (analysis.ByteRange{}) {
					require.Equalf(t, want.Range, analysis.ByteRange{Start: stmt.Start, End: stmt.End}, "description: %s, statement[%d].range", tc.Description, i)
				}
			}
		})
	}
}
