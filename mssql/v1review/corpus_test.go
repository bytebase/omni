package v1review_test

import (
	"testing"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/analysis"
	"github.com/bytebase/omni/mssql/ast"
	mssqlv1review "github.com/bytebase/omni/mssql/v1review"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

// TestCorpus pins the advice Bytebase renders for each rule's corpus under
// testdata, reviewed against corpusDatabase.
func TestCorpus(t *testing.T) {
	v1reviewtest.Corpus[ast.Node]{
		Engine: engine.MSSQL,
		Rules:  mssqlv1review.Engine,
		Parser: analysis.Engine,
		Node: func(n any) (ast.Node, bool) {
			node, ok := n.(ast.Node)
			return node, ok && node != nil
		},
		Database:        corpusDatabase,
		CurrentDatabase: "master",
	}.Run(t, []v1reviewtest.Rule{
		{Type: "STATEMENT_SELECT_NO_SELECT_ALL"},
		{Type: "NAMING_TABLE", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^[A-Z]([_A-Za-z])*$", MaxLength: 64}}},
		{Type: "NAMING_TABLE_NO_KEYWORD"},
		{Type: "NAMING_IDENTIFIER_NO_KEYWORD"},
		{Type: "STATEMENT_WHERE_REQUIRE_SELECT"},
		{Type: "STATEMENT_WHERE_REQUIRE_UPDATE_DELETE"},
		{Type: "COLUMN_MAXIMUM_VARCHAR_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 2560}}},
		{Type: "TABLE_DROP_NAMING_CONVENTION", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "_delete$"}}},
		{Type: "TABLE_REQUIRE_PK"},
		{Type: "COLUMN_NO_NULL"},
		{Type: "TABLE_NO_FOREIGN_KEY"},
		{Type: "TABLE_DISALLOW_DDL", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"MySchema.Identifier"}}}},
		{Type: "TABLE_DISALLOW_DML", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"MySchema.Identifier"}}}},
		{Type: "SCHEMA_BACKWARD_COMPATIBILITY"},
		{Type: "COLUMN_REQUIRED", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"id", "created_ts", "updated_ts", "creator_id", "updater_id"}}}},
		{Type: "COLUMN_TYPE_DISALLOW_LIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"JSON", "BINARY_FLOAT"}}}},
		{Type: "SYSTEM_FUNCTION_DISALLOW_CREATE"},
		{Type: "SYSTEM_PROCEDURE_DISALLOW_CREATE"},
		{Type: "STATEMENT_DISALLOW_CROSS_DB_QUERIES"},
		{Type: "STATEMENT_DISALLOW_TRUNCATE"},
		{Type: "STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS"},
		{Type: "INDEX_NOT_REDUNDANT"},
	})
}

func corpusDatabase() *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{
		Name: "master",
		Schemas: []*metadata.SchemaMetadata{
			{
				Name: "dbo",
				Tables: []*metadata.TableMetadata{
					{
						Name: "pokes",
						Columns: []*metadata.ColumnMetadata{
							{Name: "c1", Type: "int"},
							{Name: "c2", Type: "int"},
							{Name: "c3", Type: "int"},
							{Name: "c10", Type: "int"},
							{Name: "c20", Type: "int"},
							{Name: "foo", Type: "int"},
							{Name: "bar", Type: "int"},
						},
						Indexes: []*metadata.IndexMetadata{
							{Name: "idx_0", Expressions: []string{"c1", "c2", "c3"}},
							{Name: "idx_1", Expressions: []string{"c10", "c20"}},
						},
					},
					{
						Name: "pokes2",
						Columns: []*metadata.ColumnMetadata{
							{Name: "foo", Type: "int"},
							{Name: "bar", Type: "int"},
							{Name: "c1", Type: "int"},
						},
					},
					{Name: "pokes3"},
				},
			},
			{
				Name: "sales",
				Tables: []*metadata.TableMetadata{
					{
						Name: "orders",
						Columns: []*metadata.ColumnMetadata{
							{Name: "order_id", Type: "int"},
							{Name: "customer_id", Type: "int"},
							{Name: "note", Type: "varchar"},
						},
						Indexes: []*metadata.IndexMetadata{
							{Name: "PRIMARY", Expressions: []string{"order_id"}, Unique: true, Primary: true},
							{Name: "idx_customer", Expressions: []string{"customer_id"}},
						},
					},
				},
			},
		},
	}
}
