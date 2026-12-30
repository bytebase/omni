package parser

import (
	"path/filepath"
	"testing"

	"github.com/bytebase/omni/databricks/internal/testcontainer"
	"github.com/bytebase/omni/enginetest/compat"
)

// TestCompatibility holds omni to testdata/compat.tsv: a statement for each
// alternative of ../testdata/SqlBaseParser.g4 (Apache Spark's SQL grammar,
// which Databricks SQL extends) and of ../testdata/DatabricksSQL.g4 (the
// syntax of the Databricks SQL reference), their near-misses, and hand-curated
// suite rows, with omni's verdict and the pinned Databricks workspace's. The
// test replays the committed file with no credentials or network. A recording
// (OMNI_RECORD=1) asks the workspace about the rows not judged yet, and
// OMNI_RECORD=verify about every row; both read DATABRICKS_HOST and
// DATABRICKS_TOKEN, and neither runs a statement (compat.DatabricksVerdict).
func TestCompatibility(t *testing.T) {
	compat.Check(t, compat.Suite{
		Path:     filepath.Join("testdata", "compat.tsv"),
		Pins:     testcontainer.Pins,
		Grammar:  filepath.Join("..", "testdata", "SqlBaseParser.g4"),
		More:     []string{filepath.Join("..", "testdata", "DatabricksSQL.g4")},
		Lexer:    filepath.Join("..", "testdata", "SqlBaseLexer.g4"),
		Tokens:   filepath.Join("..", "testdata", "tokens.tsv"),
		Omni:     omniVerdict,
		Source:   compat.SourceEngine,
		Judge:    testcontainer.Judge,
		Parallel: testcontainer.JudgeParallel,
	})
}

// omniVerdict accepts a row that parses cleanly as one Databricks SQL statement.
func omniVerdict(sql string) string {
	res, err := Parse(sql)
	if err != nil || res == nil || len(res.Statements) != 1 {
		return compat.Reject
	}
	return compat.Accept
}
