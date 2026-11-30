package analysis

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestBuildGoCommands(t *testing.T) {
	testCases := []struct {
		input     string
		wantNil   bool
		wantCount uint
	}{
		{
			input:   "",
			wantNil: true,
		},
		{
			input:     "GO 123",
			wantNil:   false,
			wantCount: 123,
		},
		{
			input:   "GO [123]",
			wantNil: true,
		},
		{
			input:   "GO -1",
			wantNil: true,
		},
		{input: "  go\t", wantCount: 1},
		{input: "GO 2 -- repeat", wantCount: 2},
		{input: "GO--(*", wantCount: 1},
		{input: "GO +2", wantNil: true},
		{input: "GO 0", wantNil: true},
		{input: "GO /* c */", wantNil: true},
		{input: "/* c */ GO", wantNil: true},
	}

	a := require.New(t)

	for _, tc := range testCases {
		got := buildGoCommand(tc.input)
		if tc.wantNil {
			a.Nil(got)
		} else {
			goCmd, ok := got.(*GoCommand)
			a.True(ok)
			a.Equalf(tc.wantCount, goCmd.Count, "Input: %s", tc.input)
		}
	}
}

type batchResult struct {
	Statements Batch  `yaml:"statements"`
	Command    string `yaml:"command"`
}

func TestBatch(t *testing.T) {
	type TestCase struct {
		// input is the input string.
		// The input string can be a single SQL statement or a batch of SQL statements.
		Input       string        `yaml:"input"`
		Description string        `yaml:"description"`
		Batches     []batchResult `yaml:"batches"`
	}

	a := require.New(t)

	filePath := "testdata/batch.yaml"
	f, err := os.Open(filePath)
	a.NoError(err)
	defer f.Close()

	bytes, err := io.ReadAll(f)
	a.NoError(err)

	var testCases []TestCase
	a.NoError(yaml.Unmarshal(bytes, &testCases))

	for _, tc := range testCases {
		a.Equalf(tc.Batches, getBatchResults(a, tc.Input), "Input: %s", tc.Input)
	}
}

func getBatchResults(a *require.Assertions, input string) []batchResult {
	batch := NewBatcher(input)
	var batchResults []batchResult
	for {
		command, err := batch.Next()
		if err != nil {
			if err == io.EOF {
				if v := batch.Batch(); v != nil && len(v.Text) > 0 {
					// If meet the end of file, get the last batch.
					batchResults = append(batchResults, batchResult{
						Statements: *v,
					})
				}
				batch.Reset(nil)
				return batchResults
			}
			a.NoError(err)
		}
		if command != nil {
			batchResults = append(batchResults, batchResult{
				Statements: *batch.Batch(),
				Command:    command.String(),
			})
			batch.Reset(nil)
		}
	}
}

// A GO line is a separator only when nothing but a comment follows GO and its
// count, as the parser reads it.
func TestBatcherCutsAtLinesHoldingOnlyGo(t *testing.T) {
	for script, want := range map[string]int{
		"SELECT 1\nGO\r\nSELECT 2":      2,
		"SELECT 1\nGO 2 -- c\nSELECT 2": 2,
		"SELECT 1\nGO\f\nSELECT 2":      1,
		"SELECT 1\nGO;\nSELECT 2":       1,
	} {
		batcher := NewBatcher(script)
		batches := 0
		for {
			command, err := batcher.Next()
			if err == nil && command == nil {
				continue
			}
			batches++
			if err != nil {
				break
			}
			batcher.Reset(nil)
		}
		if batches != want {
			t.Fatalf("NewBatcher(%q) gave %d batches", script, batches)
		}
	}
}
