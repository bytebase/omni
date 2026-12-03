package v1review_test

import (
	"testing"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/redshift/analysis"
	"github.com/bytebase/omni/redshift/ast"
	redshiftv1review "github.com/bytebase/omni/redshift/v1review"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

// TestCorpus pins the advice Bytebase renders for each rule's corpus under
// testdata, reviewed against the MySQL-family fixture.
func TestCorpus(t *testing.T) {
	v1reviewtest.Corpus[ast.Node]{
		Engine:          engine.Redshift,
		Rules:           redshiftv1review.Engine,
		Parser:          analysis.Engine,
		Database:        v1reviewtest.MySQLDatabase,
		CurrentDatabase: "TEST_DB",
	}.Run(t, []v1reviewtest.Rule{
		{Type: "TABLE_DROP_NAMING_CONVENTION", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "_delete$"}}},
	})
}
