package analysis

import (
	"fmt"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"

	"github.com/bytebase/omni/analysis"
)

// ErrExplainAnalyzeExecutes is Explain's error for EXPLAIN ANALYZE,
// matching pg/analysis and the other analysis packages.
var ErrExplainAnalyzeExecutes = analysis.ErrExplainAnalyzeExecutes

// Explain plans with EXPLAIN, or EXPLAIN (DISTSQL) for JSON, whose diagram link
// is the one machine-readable plan CockroachDB returns. It unwraps an existing
// EXPLAIN so a plan never plans another plan. A statement that does not parse
// returns the parser's error.
func (engine) Explain(statement string, format analysis.ExplainFormat) (string, error) {
	parsed, err := Parse(statement)
	if err != nil {
		return "", err
	}
	if len(parsed) != 1 {
		return "", fmt.Errorf("EXPLAIN plans a single statement")
	}
	planned := statement
	switch node := parsed[0].AST.(type) {
	case *tree.ExplainAnalyze:
		return "", ErrExplainAnalyzeExecutes
	case *tree.Explain:
		planned = node.Statement.String()
	}
	if format == analysis.ExplainFormatJSON {
		return "EXPLAIN (DISTSQL) " + planned, nil
	}
	return "EXPLAIN " + planned, nil
}

// DescribeExplain reports a directly submitted EXPLAIN statement's format
// ("JSON" or "TEXT") and whether it executes the statement it plans
// (EXPLAIN ANALYZE). ok is false when statement is not a single EXPLAIN.
func DescribeExplain(statement string) (format string, executed bool, ok bool) {
	parsed, err := Parse(statement)
	if err != nil || len(parsed) != 1 {
		return "", false, false
	}
	switch node := parsed[0].AST.(type) {
	case *tree.Explain:
		return explainFormat(node.ExplainOptions), false, true
	case *tree.ExplainAnalyze:
		return explainFormat(node.ExplainOptions), true, true
	}
	return "", false, false
}

func explainFormat(opts tree.ExplainOptions) string {
	if opts.Flags[tree.ExplainFlagJSON] {
		return "JSON"
	}
	return "TEXT"
}
