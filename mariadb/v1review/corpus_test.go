package v1review

import (
	"testing"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

func newCorpus() v1reviewtest.Corpus[ast.Node] {
	return v1reviewtest.Corpus[ast.Node]{
		Engine:          engine.MariaDB,
		Rules:           Engine,
		Parser:          analysis.Engine,
		WalkThrough:     analysis.Engine,
		Database:        v1reviewtest.MySQLDatabase,
		CurrentDatabase: "TEST_DB",
	}
}

// TestCorpus runs each rule over testdata/<rule>.yaml with the payload
// Bytebase configures, rendering advice as a Bytebase review reports it.
func TestCorpus(t *testing.T) {
	newCorpus().Run(t, []v1reviewtest.Rule{
		{Type: "ENGINE_MYSQL_USE_INNODB"},
		{Type: "NAMING_TABLE", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^[a-z]+(_[a-z]+)*$", MaxLength: 64}}},
		{Type: "NAMING_COLUMN", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^[a-z]+(_[a-z]+)*$", MaxLength: 64}}},
		{Type: "NAMING_INDEX_UK", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^$|^uk_{{table}}_{{column_list}}$", MaxLength: 64}}},
		{Type: "NAMING_INDEX_FK", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^$|^fk_{{referencing_table}}_{{referencing_column}}_{{referenced_table}}_{{referenced_column}}$", MaxLength: 64}}},
		{Type: "NAMING_INDEX_IDX", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^$|^idx_{{table}}_{{column_list}}$", MaxLength: 64}}},
		{Type: "NAMING_COLUMN_AUTO_INCREMENT", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "^id$", MaxLength: 64}}},
		{Type: "STATEMENT_SELECT_NO_SELECT_ALL"},
		{Type: "STATEMENT_WHERE_REQUIRE_SELECT"},
		{Type: "STATEMENT_WHERE_REQUIRE_UPDATE_DELETE"},
		{Type: "STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE"},
		{Type: "STATEMENT_DISALLOW_COMMIT"},
		{Type: "STATEMENT_DISALLOW_TRUNCATE"},
		{Type: "STATEMENT_DISALLOW_LIMIT"},
		{Type: "STATEMENT_DISALLOW_ORDER_BY"},
		{Type: "STATEMENT_MERGE_ALTER_TABLE"},
		{Type: "STATEMENT_INSERT_MUST_SPECIFY_COLUMN"},
		{Type: "STATEMENT_INSERT_DISALLOW_ORDER_BY_RAND"},
		{Type: "STATEMENT_MAX_EXECUTION_TIME"},
		{Type: "STATEMENT_REQUIRE_ALGORITHM_OPTION"},
		{Type: "STATEMENT_REQUIRE_LOCK_OPTION"},
		{Type: "DATABASE_DROP_EMPTY_DATABASE"},
		{Type: "TABLE_REQUIRE_PK"},
		{Type: "TABLE_NO_FOREIGN_KEY"},
		{Type: "TABLE_DROP_NAMING_CONVENTION", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "_delete$"}}},
		{Type: "TABLE_COMMENT", Payload: v1review.Payload{Comment: &v1review.CommentPayload{Required: true, MaxLength: 10}}},
		{Type: "TABLE_DISALLOW_PARTITION"},
		{Type: "COLUMN_REQUIRED", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"id", "created_ts", "updated_ts", "creator_id", "updater_id"}}}},
		// The same columns listed with duplicates must report the same advice.
		{Type: "COLUMN_REQUIRED", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"id", "created_ts", "id", "updated_ts", "creator_id", "updater_id", "updater_id"}}}},
		{Type: "COLUMN_NO_NULL"},
		{Type: "COLUMN_DISALLOW_CHANGE_TYPE"},
		{Type: "COLUMN_SET_DEFAULT_FOR_NOT_NULL"},
		{Type: "COLUMN_DISALLOW_CHANGE"},
		{Type: "COLUMN_DISALLOW_CHANGING_ORDER"},
		{Type: "COLUMN_DISALLOW_DROP_IN_INDEX"},
		{Type: "COLUMN_COMMENT", Payload: v1review.Payload{Comment: &v1review.CommentPayload{Required: true, MaxLength: 10}}},
		{Type: "COLUMN_AUTO_INCREMENT_MUST_INTEGER"},
		{Type: "COLUMN_TYPE_DISALLOW_LIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"JSON", "BINARY_FLOAT"}}}},
		{Type: "COLUMN_DISALLOW_SET_CHARSET"},
		{Type: "COLUMN_MAXIMUM_CHARACTER_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 20}}},
		{Type: "COLUMN_MAXIMUM_VARCHAR_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 2560}}},
		{Type: "COLUMN_AUTO_INCREMENT_INITIAL_VALUE", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 20}}},
		{Type: "COLUMN_AUTO_INCREMENT_MUST_UNSIGNED"},
		{Type: "COLUMN_REQUIRE_DEFAULT"},
		{Type: "INDEX_NO_DUPLICATE_COLUMN"},
		{Type: "INDEX_KEY_NUMBER_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "INDEX_PK_TYPE_LIMIT"},
		{Type: "INDEX_TYPE_NO_BLOB"},
		{Type: "INDEX_TOTAL_NUMBER_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "SCHEMA_BACKWARD_COMPATIBILITY"},
		{Type: "COLUMN_CURRENT_TIME_COUNT_LIMIT"},
		{Type: "SYSTEM_CHARSET_ALLOWLIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"utf8mb4", "UTF8"}}}},
		{Type: "SYSTEM_COLLATION_ALLOWLIST", Payload: v1review.Payload{StringArray: &v1review.StringArrayPayload{List: []string{"utf8mb4_0900_ai_ci"}}}},
		{Type: "STATEMENT_INSERT_ROW_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "STATEMENT_AFFECTED_ROW_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}},
		{Type: "STATEMENT_DML_DRY_RUN"},
	})
}
