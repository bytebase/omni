package v1review

import (
	"fmt"

	"github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/v1review"
)

// Engine holds MariaDB's V1 rules by rule type and the positions their advice uses.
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
		EngineMySQLUseInnoDB:                EngineMySQLUseInnoDB,
		IndexKeyNumberLimit:                 IndexKeyNumberLimit,
		IndexNoDuplicateColumn:              IndexNoDuplicateColumn,
		IndexPKTypeLimit:                    IndexPKTypeLimit,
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
		StatementDisallowTruncate:           StatementDisallowTruncate,
		StatementInsertDisallowOrderByRand:  StatementInsertDisallowOrderByRand,
		StatementInsertMustSpecifyColumn:    StatementInsertMustSpecifyColumn,
		StatementMaxExecutionTime:           StatementMaxExecutionTime,
		StatementMergeAlterTable:            StatementMergeAlterTable,
		StatementRequireAlgorithmOption:     StatementRequireAlgorithmOption,
		StatementRequireLockOption:          StatementRequireLockOption,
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
		"BUILTIN_PRIOR_BACKUP_CHECK": mysqlPriorBackup(e),
	})
	addLive(e)
	return e
}

func mysqlPriorBackup(e *v1review.Engine[ast.Node]) v1review.Rule[ast.Node] {
	return e.PriorBackup(v1review.PriorBackupConfig[ast.Node]{
		Check: func(in *v1review.Input[ast.Node], facts v1review.PriorBackupFacts) ([]v1review.Finding, error) {
			stmts := make([]PriorBackupStatement, len(in.Statements))
			for i, s := range in.Statements {
				stmts[i] = PriorBackupStatement{Node: s.Node, Text: s.Text}
			}
			findings, err := PriorBackupCheck(stmts, in.DB(), facts)
			if err != nil {
				return nil, fmt.Errorf("failed to prepare transformation: %w", err)
			}
			return findings, nil
		},
		MixedLine: func(stmt v1review.Statement[ast.Node]) int { return stmt.BaseLine() },
	})
}
