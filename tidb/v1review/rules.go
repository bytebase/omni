package v1review

import (
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/v1review"
)

// Engine holds TiDB's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{
		Mode:                v1review.PosContentStart,
		TiDBQuirks:          true,
		IsAlterTable:        IsAlterTable,
		CreateTableLocStart: CreateTableLocStart,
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
		ColumnDisallowDropInIndex:           ColumnDisallowDropInIndex,
		ColumnDisallowSetCharset:            ColumnDisallowSetCharset,
		ColumnMaximumCharacterLength:        ColumnMaximumCharacterLength,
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
		StatementDisallowCommit:             StatementDisallowCommit,
		StatementDisallowLimit:              StatementDisallowLimit,
		StatementDisallowOrderBy:            StatementDisallowOrderBy,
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
	e.AddRules(map[string]v1review.Rule[ast.Node]{
		"BUILTIN_PRIOR_BACKUP_CHECK": e.PriorBackup(v1review.PriorBackupConfig[ast.Node]{
			Check: func(in *v1review.Input[ast.Node], facts v1review.PriorBackupFacts) ([]v1review.Finding, error) {
				defaultDB := in.DBSchema.GetName()
				if defaultDB == "" {
					defaultDB = in.CurrentDatabase
				}
				return PriorBackupCheck(in.Nodes, defaultDB, in.DB(), facts), nil
			},
			MixedLine: e.FirstTokenLine,
		}),
	})
	addLive(e)
	return e
}
