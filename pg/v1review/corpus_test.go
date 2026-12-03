package v1review_test

import (
	"testing"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/ast"
	pgv1review "github.com/bytebase/omni/pg/v1review"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

func newCorpus() v1reviewtest.Corpus[ast.Node] {
	return v1reviewtest.Corpus[ast.Node]{
		Engine:              engine.Postgres,
		Rules:               pgv1review.Engine,
		Parser:              analysis.Engine,
		WalkThrough:         analysis.Engine,
		Database:            corpusDatabase,
		ObjectCaseSensitive: true,
		CurrentDatabase:     "TEST_DB",
		Live:                &v1review.Live{MaxProbes: 10, TenantMode: true},
		PriorBackup:         &v1review.PriorBackupFacts{MaxSize: 2 * 1024 * 1024, Database: "bbdataarchive", DatabaseExists: true},
	}
}

// TestCorpus pins the advice Bytebase renders for each rule's corpus under
// testdata, reviewed against corpusDatabase.
func TestCorpus(t *testing.T) {
	newCorpus().Run(t, []v1reviewtest.Rule{
		{Type: "BUILTIN_PRIOR_BACKUP_CHECK"},
		{Type: "SYSTEM_CHARSET_ALLOWLIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"utf8mb4", "UTF8"}}}},
		{Type: "SYSTEM_COLLATION_ALLOWLIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"utf8mb4_0900_ai_ci"}}}},
		{Type: "COLUMN_COMMENT", Payload: v1review.Payload{Comment: &v1review.CommentPayload{Required: true, MaxLength: 10}}},
		{Type: "COLUMN_DEFAULT_DISALLOW_VOLATILE"},
		{Type: "COLUMN_DISALLOW_CHANGE_TYPE"},
		{Type: "COLUMN_MAXIMUM_CHARACTER_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 20}}},
		{Type: "COLUMN_NO_NULL"},
		{Type: "COLUMN_REQUIRE_DEFAULT"},
		{Type: "COLUMN_TYPE_DISALLOW_LIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"JSON", "BINARY_FLOAT"}}}},
		{Type: "SYSTEM_COMMENT_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 20}}},
		{Type: "INDEX_CREATE_CONCURRENTLY"},
		{Type: "NAMING_INDEX_FK", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^$|^fk_{{referencing_table}}_{{referencing_column}}_{{referenced_table}}_{{referenced_column}}$", MaxLength: 64}}},
		{Type: "NAMING_FULLY_QUALIFIED"},
		{Type: "NAMING_INDEX_IDX", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^$|^idx_{{table}}_{{column_list}}$", MaxLength: 64}}},
		{Type: "INDEX_KEY_NUMBER_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "INDEX_NO_DUPLICATE_COLUMN"},
		{Type: "INDEX_PRIMARY_KEY_TYPE_ALLOWLIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"serial", "bigserial", "int", "bigint"}}}},
		{Type: "INDEX_TOTAL_NUMBER_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "NAMING_INDEX_PK", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^$|^pk_{{table}}_{{column_list}}$", MaxLength: 64}}},
		{Type: "COLUMN_REQUIRED", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"id", "created_ts", "updated_ts", "creator_id", "updater_id"}}}},
		{Type: "STATEMENT_INSERT_DISALLOW_ORDER_BY_RAND"},
		{Type: "STATEMENT_INSERT_MUST_SPECIFY_COLUMN"},
		{Type: "STATEMENT_MERGE_ALTER_TABLE"},
		{Type: "STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE"},
		{Type: "STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS"},
		{Type: "STATEMENT_SELECT_NO_SELECT_ALL"},
		{Type: "STATEMENT_WHERE_REQUIRE_SELECT"},
		{Type: "STATEMENT_WHERE_REQUIRE_UPDATE_DELETE"},
		{Type: "NAMING_COLUMN", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^[a-z]+(_[a-z]+)*$", MaxLength: 64}}},
		{Type: "SCHEMA_BACKWARD_COMPATIBILITY"},
		{Type: "STATEMENT_ADD_CHECK_NOT_VALID"},
		{Type: "STATEMENT_ADD_FOREIGN_KEY_NOT_VALID"},
		{Type: "STATEMENT_CHECK_SET_ROLE_VARIABLE"},
		{Type: "STATEMENT_CREATE_SPECIFY_SCHEMA"},
		{Type: "STATEMENT_DISALLOW_ADD_COLUMN_WITH_DEFAULT"},
		{Type: "STATEMENT_DISALLOW_ADD_NOT_NULL"},
		{Type: "STATEMENT_DISALLOW_COMMIT"},
		{Type: "STATEMENT_DISALLOW_ON_DEL_CASCADE"},
		{Type: "STATEMENT_DISALLOW_RM_TBL_CASCADE"},
		{Type: "STATEMENT_DISALLOW_TRUNCATE"},
		{Type: "STATEMENT_NON_TRANSACTIONAL"},
		{Type: "TABLE_COMMENT", Payload: v1review.Payload{Comment: &v1review.CommentPayload{Required: true, MaxLength: 10}}},
		{Type: "TABLE_DISALLOW_PARTITION"},
		{Type: "TABLE_DROP_NAMING_CONVENTION", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "_delete$"}}},
		{Type: "NAMING_TABLE", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^[a-z]+(_[a-z]+)*$", MaxLength: 64}}},
		{Type: "TABLE_NO_FOREIGN_KEY"},
		{Type: "TABLE_REQUIRE_PK"},
		{Type: "NAMING_INDEX_UK", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^$|^uk_{{table}}_{{column_list}}$", MaxLength: 64}}},
		{Type: "STATEMENT_INSERT_ROW_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "STATEMENT_AFFECTED_ROW_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "STATEMENT_DML_DRY_RUN"},
		{Type: "STATEMENT_OBJECT_OWNER_CHECK"},
	})
}

func corpusDatabase() *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{
		Name: "test",
		Schemas: []*metadata.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadata.TableMetadata{
					{
						Name: "tech_book",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "integer", Position: 1},
							{Name: "name", Type: "text", Position: 2},
							{Name: "creator", Type: "text", Position: 3},
						},
						Indexes: []*metadata.IndexMetadata{
							{Name: "old_pk", Expressions: []string{"id", "name"}, Unique: true, Primary: true},
							{Name: "old_uk", Expressions: []string{"id", "name"}, Unique: true},
							{Name: "old_index", Expressions: []string{"id", "name"}},
						},
					},
					{
						Name: "orders",
						Columns: []*metadata.ColumnMetadata{
							{Name: "order_id", Type: "integer", Position: 1},
							{Name: "customer_name", Type: "text", Position: 2},
							{Name: "amount", Type: "numeric", Position: 3},
							{Name: "note", Type: "text", Position: 4},
							{Name: "name", Type: "text", Position: 5},
						},
						Indexes: []*metadata.IndexMetadata{
							{Name: "orders_pkey", Expressions: []string{"order_id"}, Unique: true, Primary: true},
							{Name: "idx_orders_customer", Expressions: []string{"customer_name"}},
							{Name: "idx_orders_amount", Expressions: []string{"amount"}},
						},
					},
					{
						Name: "products",
						Columns: []*metadata.ColumnMetadata{
							{Name: "product_id", Type: "integer", Position: 1},
							{Name: "title", Type: "text", Position: 2},
							{Name: "price", Type: "numeric", Position: 3},
						},
						Indexes: []*metadata.IndexMetadata{
							{Name: "products_pkey", Expressions: []string{"product_id"}, Unique: true, Primary: true},
							{Name: "idx_products_price", Expressions: []string{"price"}},
						},
					},
					{
						Name: "no_index_table",
						Columns: []*metadata.ColumnMetadata{
							{Name: "col_a", Type: "integer", Position: 1},
							{Name: "col_b", Type: "text", Position: 2},
						},
					},
					{
						Name: "insert_target",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "integer", Position: 1},
							{Name: "name", Type: "text", Position: 2},
						},
					},
				},
			},
			{Name: "bbdataarchive"},
		},
	}
}
