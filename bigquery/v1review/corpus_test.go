package v1review_test

import (
	"testing"

	"github.com/bytebase/omni/bigquery/analysis"
	"github.com/bytebase/omni/bigquery/ast"
	bigqueryv1review "github.com/bytebase/omni/bigquery/v1review"
	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

// TestCorpus pins the advice Bytebase renders for each rule's corpus under
// testdata, reviewed against the MySQL-family fixture.
func TestCorpus(t *testing.T) {
	v1reviewtest.Corpus[ast.Node]{
		Engine: engine.BigQuery,
		Rules:  bigqueryv1review.Engine,
		Parser: analysis.Engine,
		Node: func(n any) (ast.Node, bool) {
			node, ok := n.(ast.Node)
			return node, ok && node != nil
		},
		Database:        v1reviewtest.MySQLDatabase,
		CurrentDatabase: "TEST_DB",
	}.Run(t, []v1reviewtest.Rule{
		{Type: "STATEMENT_WHERE_REQUIRE_UPDATE_DELETE"},
	})
}
