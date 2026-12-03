package v1review_test

import (
	"testing"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oracle/analysis"
	"github.com/bytebase/omni/oracle/ast"
	oraclev1review "github.com/bytebase/omni/oracle/v1review"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

func newCorpus() v1reviewtest.Corpus[ast.Node] {
	return v1reviewtest.Corpus[ast.Node]{
		Engine:              engine.Oracle,
		Rules:               oraclev1review.Engine,
		Parser:              analysis.Engine,
		Database:            corpusDatabase,
		ObjectCaseSensitive: true,
		CurrentDatabase:     "TEST_DB",
	}
}

// TestCorpus pins the advice Bytebase renders for each rule's corpus under
// testdata, reviewed against corpusDatabase.
func TestCorpus(t *testing.T) {
	newCorpus().Run(t, []v1reviewtest.Rule{
		{Type: "TABLE_REQUIRE_PK"},
		{Type: "TABLE_NO_FOREIGN_KEY"},
		{Type: "NAMING_TABLE", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^[a-z]+(_[a-z]+)*$", MaxLength: 64}}},
		{Type: "COLUMN_REQUIRED", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"id", "created_ts", "updated_ts", "creator_id", "updater_id"}}}},
		{Type: "COLUMN_TYPE_DISALLOW_LIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"JSON", "BINARY_FLOAT"}}}},
		{Type: "COLUMN_MAXIMUM_CHARACTER_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 20}}},
		{Type: "STATEMENT_SELECT_NO_SELECT_ALL"},
		{Type: "STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE"},
		{Type: "STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS"},
		{Type: "STATEMENT_WHERE_REQUIRE_SELECT"},
		{Type: "STATEMENT_WHERE_REQUIRE_UPDATE_DELETE"},
		{Type: "STATEMENT_INSERT_MUST_SPECIFY_COLUMN"},
		{Type: "INDEX_KEY_NUMBER_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "COLUMN_NO_NULL"},
		{Type: "COLUMN_REQUIRE_DEFAULT"},
		{Type: "COLUMN_ADD_NOT_NULL_REQUIRE_DEFAULT"},
		{Type: "COLUMN_MAXIMUM_VARCHAR_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 2560}}},
		{Type: "NAMING_TABLE_NO_KEYWORD"},
		{Type: "NAMING_IDENTIFIER_NO_KEYWORD"},
		{Type: "NAMING_IDENTIFIER_CASE", Payload: v1review.Payload{NamingCase: &v1review.CaseConfig{Upper: true}}},
		{Type: "TABLE_COMMENT", Payload: v1review.Payload{Comment: &v1review.CommentPayload{Required: true, MaxLength: 10}}},
		{Type: "COLUMN_COMMENT", Payload: v1review.Payload{Comment: &v1review.CommentPayload{Required: true, MaxLength: 10}}},
		{Type: "STATEMENT_DISALLOW_TRUNCATE"},
	})
}

func corpusDatabase() *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{
		Name: "TEST_DB",
		Schemas: []*metadata.SchemaMetadata{
			{
				Tables: []*metadata.TableMetadata{
					{
						Name: "TECH_BOOK",
						Columns: []*metadata.ColumnMetadata{
							{Name: "ID", Type: "NUMBER"},
							{Name: "NAME", Type: "VARCHAR2(255)"},
							{Name: "CREATOR", Type: "VARCHAR2(255)"},
						},
						Indexes: []*metadata.IndexMetadata{
							{Name: "TECH_BOOK_PK", Expressions: []string{"ID", "NAME"}, Unique: true, Primary: true},
							{Name: "IDX_TECH_BOOK_NAME", Expressions: []string{"ID", "NAME"}},
						},
					},
					{
						Name: "ORDERS",
						Columns: []*metadata.ColumnMetadata{
							{Name: "ORDER_ID", Type: "NUMBER"},
							{Name: "CUSTOMER_NAME", Type: "VARCHAR2(255)"},
							{Name: "AMOUNT", Type: "NUMBER"},
							{Name: "NOTE", Type: "VARCHAR2(255)"},
							{Name: "NAME", Type: "VARCHAR2(255)"},
						},
						Indexes: []*metadata.IndexMetadata{
							{Name: "ORDERS_PK", Expressions: []string{"ORDER_ID"}, Unique: true, Primary: true},
							{Name: "IDX_ORDERS_CUSTOMER", Expressions: []string{"CUSTOMER_NAME"}},
							{Name: "IDX_ORDERS_AMOUNT", Expressions: []string{"AMOUNT"}},
						},
					},
					{
						Name: "PRODUCTS",
						Columns: []*metadata.ColumnMetadata{
							{Name: "PRODUCT_ID", Type: "NUMBER"},
							{Name: "TITLE", Type: "VARCHAR2(255)"},
							{Name: "PRICE", Type: "NUMBER"},
						},
						Indexes: []*metadata.IndexMetadata{
							{Name: "PRODUCTS_PK", Expressions: []string{"PRODUCT_ID"}, Unique: true, Primary: true},
							{Name: "IDX_PRODUCTS_PRICE", Expressions: []string{"PRICE"}},
						},
					},
					{
						Name: "NO_INDEX_TABLE",
						Columns: []*metadata.ColumnMetadata{
							{Name: "COL_A", Type: "NUMBER"},
							{Name: "COL_B", Type: "VARCHAR2(255)"},
						},
					},
					{
						Name: "INSERT_TARGET",
						Columns: []*metadata.ColumnMetadata{
							{Name: "ID", Type: "NUMBER"},
							{Name: "NAME", Type: "VARCHAR2(255)"},
						},
					},
				},
			},
		},
	}
}
