package parser

import (
	"path/filepath"
	"testing"

	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/snowflake/internal/testcontainer"
)

// TestCompatibility holds omni to testdata/compat.tsv: a statement for each
// alternative of ../testdata/SnowflakeDocs.g4, the Syntax sections of
// Snowflake's command reference converted by cmd/docsgrammar, and its
// near-misses, with omni's verdict and the pinned account's. The test replays
// the committed file with no credentials or network. A recording
// (OMNI_RECORD=1) asks the account about the rows not judged yet, and
// OMNI_RECORD=verify about every row; both read SNOWFLAKE_DSN, and neither runs
// a statement (compat.SnowflakeVerdict).
func TestCompatibility(t *testing.T) {
	compat.Check(t, compat.Suite{
		Path:     filepath.Join("testdata", "compat.tsv"),
		Pins:     testcontainer.Pins,
		PinRole:  testcontainer.Parser,
		Grammar:  filepath.Join("..", "testdata", "SnowflakeDocs.g4"),
		Tokens:   filepath.Join("..", "testdata", "tokens.tsv"),
		Omni:     omniVerdict,
		Source:   compat.SourceEngine,
		Judge:    testcontainer.Judge,
		Parallel: testcontainer.JudgeParallel,
	})
}

// omniVerdict accepts a row that parses as exactly one statement.
func omniVerdict(sql string) string {
	f, err := Parse(sql)
	if err != nil || f == nil || len(f.Stmts) != 1 {
		return compat.Reject
	}
	return compat.Accept
}
