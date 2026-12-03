package v1review_test

import (
	"testing"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/snowflake/analysis"
	"github.com/bytebase/omni/snowflake/ast"
	snowflakev1review "github.com/bytebase/omni/snowflake/v1review"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

// TestCorpus pins the advice Bytebase renders for each rule's corpus under
// testdata, reviewed against the MySQL-family fixture.
func TestCorpus(t *testing.T) {
	v1reviewtest.Corpus[ast.Node]{
		Engine:          engine.Snowflake,
		Rules:           snowflakev1review.Engine,
		Parser:          analysis.Engine,
		Database:        v1reviewtest.MySQLDatabase,
		CurrentDatabase: "TEST_DB",
	}.Run(t, []v1reviewtest.Rule{
		{Type: "NAMING_TABLE", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^[A-Z]+(_[A-Z]+)*$", MaxLength: 64}}},
		{Type: "TABLE_REQUIRE_PK"},
		{Type: "TABLE_NO_FOREIGN_KEY"},
		{Type: "COLUMN_MAXIMUM_VARCHAR_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 2560}}},
		{Type: "NAMING_TABLE_NO_KEYWORD"},
		{Type: "STATEMENT_WHERE_REQUIRE_SELECT"},
		{Type: "STATEMENT_WHERE_REQUIRE_UPDATE_DELETE"},
		{Type: "NAMING_IDENTIFIER_NO_KEYWORD"},
		{Type: "COLUMN_REQUIRED", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"id", "created_ts", "updated_ts", "creator_id", "updater_id"}}}},
		{Type: "NAMING_IDENTIFIER_CASE", Payload: v1review.Payload{NamingCase: &v1review.CaseConfig{Upper: true}}},
		{Type: "COLUMN_NO_NULL"},
		{Type: "STATEMENT_SELECT_NO_SELECT_ALL"},
		{Type: "TABLE_DROP_NAMING_CONVENTION", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "_delete$"}}},
		{Type: "SCHEMA_BACKWARD_COMPATIBILITY"},
	})
}
