package analysis

import (
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestBatcherReadsGoLines(t *testing.T) {
	testCases := []struct {
		line      string
		wantCount uint // 0 when the line separates nothing
	}{
		{line: ""},
		{line: "GO 123", wantCount: 123},
		{line: "GO [123]"},
		{line: "GO -1"},
		{line: "  go\t", wantCount: 1},
		{line: "GO 2 -- repeat", wantCount: 2},
		{line: "GO--(*", wantCount: 1},
		{line: "GO +2"},
		{line: "GO 0"},
		{line: "GO /* c */"},
		{line: "/* c */ GO"},
	}

	a := require.New(t)

	for _, tc := range testCases {
		got := getBatchResults(a, "SELECT 1\n"+tc.line+"\nSELECT 2")
		if tc.wantCount == 0 {
			a.Lenf(got, 1, "Line: %s", tc.line)
		} else {
			a.Lenf(got, 2, "Line: %s", tc.line)
			a.Equalf(fmt.Sprintf("GO %d", tc.wantCount), got[0].Command, "Line: %s", tc.line)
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
				batch.Reset()
				return batchResults
			}
			a.NoError(err)
		}
		if command != nil {
			batchResults = append(batchResults, batchResult{
				Statements: *batch.Batch(),
				Command:    command.String(),
			})
			batch.Reset()
		}
	}
}

// A GO line is a separator only where the parser reads one: nothing but a
// comment follows GO and its count, and no comment or string holds the line.
func TestBatcherCutsAtLinesHoldingOnlyGo(t *testing.T) {
	for script, want := range map[string]int{
		"SELECT 1\nGO\r\nSELECT 2":                 2,
		"SELECT 1\nGO 2 -- c\nSELECT 2":            2,
		"SELECT 1\nGO\f\nSELECT 2":                 1,
		"SELECT 1\nGO;\nSELECT 2":                  1,
		"SELECT 1\n/* a /* b */\nGO\n*/\nSELECT 2": 1,
		"SELECT 1 --c\r/* a\nGO\n*/\nSELECT 2":     1,
		"SELECT 'a\nGO\n'":                         1,
		"SELECT \"\"\nGO\nSELECT 2":                2,
		"SELECT 1\nGO\r\r\nSELECT 2":               2,
		"SELECT 1\nGO\rSELECT 2":                   1,
		"SELECT 1\nGO -- c\rSELECT 2":              1,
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
			batcher.Reset()
		}
		if batches != want {
			t.Fatalf("NewBatcher(%q) gave %d batches", script, batches)
		}
	}
}

func TestBatcherRangesAreByteOffsets(t *testing.T) {
	got := getBatchResults(require.New(t), "SELECT N'é€'\nGO\nSELECT N'😀' AS a\nGO 2\nSELECT 3\nGO\rSELECT 4")
	want := []batchResult{
		{Statements: Batch{Text: "SELECT N'é€'", Start: 0, End: 15}, Command: "GO 1"},
		{Statements: Batch{Text: "SELECT N'😀' AS a", Start: 19, End: 38}, Command: "GO 2"},
		{Statements: Batch{Text: "SELECT 3\nGO\rSELECT 4", Start: 44, End: 64}},
	}
	require.Equal(t, want, got)
}
