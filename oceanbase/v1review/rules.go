package v1review

import (
	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/v1review"
)

// Engine holds OceanBase's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{
		Mode: v1review.PosContentStart,
	})
	e.AddMySQLFamily(v1review.MySQLFamilyRules[ast.Node]{
		DefinesColumn:                       DefinesColumn,
		ReadsColumnType:                     ReadsColumnType,
		DropsColumn:                         DropsColumn,
		ColumnAutoIncrementInitialValue:     ColumnAutoIncrementInitialValue,
		ColumnAutoIncrementMustInteger:      ColumnAutoIncrementMustInteger,
		ColumnAutoIncrementMustUnsigned:     ColumnAutoIncrementMustUnsigned,
		ColumnComment:                       ColumnComment,
		ColumnCurrentTimeCountLimit:         ColumnCurrentTimeCountLimit,
		ColumnDisallowChange:                ColumnDisallowChange,
		ColumnDisallowChangeType:            ColumnDisallowChangeType,
		ColumnDisallowChangingOrder:         ColumnDisallowChangingOrder,
		ColumnDisallowDrop:                  ColumnDisallowDrop,
		ColumnDisallowDropInIndex:           ColumnDisallowDropInIndex,
		ColumnDisallowSetCharset:            ColumnDisallowSetCharset,
		ColumnMaximumCharacterLength:        ColumnMaximumCharacterLength,
		ColumnMaximumVarcharLength:          ColumnMaximumVarcharLength,
		ColumnNoNull:                        ColumnNoNull,
		ColumnRequireDefault:                ColumnRequireDefault,
		ColumnRequired:                      ColumnRequired,
		ColumnSetDefaultForNotNull:          ColumnSetDefaultForNotNull,
		ColumnTypeDisallowList:              ColumnTypeDisallowList,
		DatabaseDropEmptyDatabase:           DatabaseDropEmptyDatabase,
		IndexKeyNumberLimit:                 IndexKeyNumberLimit,
		IndexNoDuplicateColumn:              IndexNoDuplicateColumn,
		IndexPKTypeLimit:                    IndexPKTypeLimit,
		IndexPrimaryKeyTypeAllowlist:        IndexPrimaryKeyTypeAllowlist,
		IndexTotalNumberLimit:               IndexTotalNumberLimit,
		IndexTypeNoBlob:                     IndexTypeNoBlob,
		NamingAutoIncrementColumn:           NamingAutoIncrementColumn,
		NamingColumn:                        NamingColumn,
		NamingForeignKey:                    NamingForeignKey,
		NamingIndex:                         NamingIndex,
		NamingTable:                         NamingTable,
		NamingUniqueKey:                     NamingUniqueKey,
		SchemaBackwardCompatibility:         SchemaBackwardCompatibility,
		StatementAddColumnWithoutPosition:   StatementAddColumnWithoutPosition,
		StatementDisallowCommit:             StatementDisallowCommit,
		StatementDisallowLimit:              StatementDisallowLimit,
		StatementDisallowOrderBy:            StatementDisallowOrderBy,
		StatementDisallowTruncate:           StatementDisallowTruncate,
		StatementInsertDisallowOrderByRand:  StatementInsertDisallowOrderByRand,
		StatementInsertMustSpecifyColumn:    StatementInsertMustSpecifyColumn,
		StatementMergeAlterTable:            StatementMergeAlterTable,
		StatementSelectNoSelectAll:          StatementSelectNoSelectAll,
		StatementWhereNoLeadingWildcardLike: StatementWhereNoLeadingWildcardLike,
		StatementWhereRequireSelect:         StatementWhereRequireSelect,
		StatementWhereRequireUpdateDelete:   StatementWhereRequireUpdateDelete,
		SystemCharsetAllowlist:              SystemCharsetAllowlist,
		SystemCollationAllowlist:            SystemCollationAllowlist,
		TableComment:                        TableComment,
		TableDisallowPartition:              TableDisallowPartition,
		TableDropNaming:                     TableDropNaming,
		TableNoForeignKey:                   TableNoForeignKey,
		TableRequirePK:                      TableRequirePK,
	})
	addLive(e)
	return e
}
