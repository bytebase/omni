package v1review

import (
	"fmt"

	"github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/v1review"
)

// Engine holds MySQL's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{
		Mode: v1review.PosContentStart,
	})
	e.AddMySQLFamily(v1review.MySQLFamilyRules[ast.Node]{
		DefinesColumn:                             DefinesColumn,
		ReadsColumnType:                           ReadsColumnType,
		DropsColumn:                               DropsColumn,
		IsCreateTable:                             IsCreateTable,
		MaxStatementsInTransaction:                true,
		ColumnAutoIncrementInitialValue:           ColumnAutoIncrementInitialValue,
		ColumnAutoIncrementMustInteger:            ColumnAutoIncrementMustInteger,
		ColumnAutoIncrementMustUnsigned:           ColumnAutoIncrementMustUnsigned,
		ColumnComment:                             ColumnComment,
		ColumnCurrentTimeCountLimit:               ColumnCurrentTimeCountLimit,
		ColumnDisallowChange:                      ColumnDisallowChange,
		ColumnDisallowChangeType:                  ColumnDisallowChangeType,
		ColumnDisallowChangingOrder:               ColumnDisallowChangingOrder,
		ColumnDisallowDropInIndex:                 ColumnDisallowDropInIndex,
		ColumnDisallowSetCharset:                  ColumnDisallowSetCharset,
		ColumnMaximumCharacterLength:              ColumnMaximumCharacterLength,
		ColumnMaximumVarcharLength:                ColumnMaximumVarcharLength,
		ColumnNoNull:                              ColumnNoNull,
		ColumnRequireCharset:                      ColumnRequireCharset,
		ColumnRequireCollation:                    ColumnRequireCollation,
		ColumnRequireDefault:                      ColumnRequireDefault,
		ColumnRequired:                            ColumnRequired,
		ColumnSetDefaultForNotNull:                ColumnSetDefaultForNotNull,
		ColumnTypeDisallowList:                    ColumnTypeDisallowList,
		DatabaseDropEmptyDatabase:                 DatabaseDropEmptyDatabase,
		EngineMySQLUseInnoDB:                      EngineMySQLUseInnoDB,
		IndexKeyNumberLimit:                       IndexKeyNumberLimit,
		IndexNoDuplicateColumn:                    IndexNoDuplicateColumn,
		IndexPKTypeLimit:                          IndexPKTypeLimit,
		IndexPrimaryKeyTypeAllowlist:              IndexPrimaryKeyTypeAllowlist,
		IndexTotalNumberLimit:                     IndexTotalNumberLimit,
		IndexTypeAllowList:                        IndexTypeAllowList,
		IndexTypeNoBlob:                           IndexTypeNoBlob,
		NamingAutoIncrementColumn:                 NamingAutoIncrementColumn,
		NamingColumn:                              NamingColumn,
		NamingForeignKey:                          NamingForeignKey,
		NamingIdentifierNoKeyword:                 NamingIdentifierNoKeyword,
		NamingIndex:                               NamingIndex,
		NamingTable:                               NamingTable,
		NamingUniqueKey:                           NamingUniqueKey,
		SchemaBackwardCompatibility:               SchemaBackwardCompatibility,
		StatementDisallowCommit:                   StatementDisallowCommit,
		StatementDisallowLimit:                    StatementDisallowLimit,
		StatementDisallowOrderBy:                  StatementDisallowOrderBy,
		StatementDisallowTruncate:                 StatementDisallowTruncate,
		StatementInsertDisallowOrderByRand:        StatementInsertDisallowOrderByRand,
		StatementInsertMustSpecifyColumn:          StatementInsertMustSpecifyColumn,
		StatementMaxExecutionTime:                 StatementMaxExecutionTime,
		StatementMergeAlterTable:                  StatementMergeAlterTable,
		StatementRequireAlgorithmOption:           StatementRequireAlgorithmOption,
		StatementRequireLockOption:                StatementRequireLockOption,
		StatementSelectNoSelectAll:                StatementSelectNoSelectAll,
		StatementWhereDisallowFunctionsAndCalc:    StatementWhereDisallowFunctionsAndCalculations,
		StatementWhereMaximumLogicalOperatorCount: StatementWhereMaximumLogicalOperatorCount,
		StatementWhereNoEqualNull:                 StatementWhereNoEqualNull,
		StatementWhereNoLeadingWildcardLike:       StatementWhereNoLeadingWildcardLike,
		StatementWhereRequireSelect:               StatementWhereRequireSelect,
		StatementWhereRequireUpdateDelete:         StatementWhereRequireUpdateDelete,
		SystemCharsetAllowlist:                    SystemCharsetAllowlist,
		SystemCollationAllowlist:                  SystemCollationAllowlist,
		SystemEventDisallowCreate:                 SystemEventDisallowCreate,
		SystemFunctionDisallowCreate:              SystemFunctionDisallowCreate,
		SystemFunctionDisallowedList:              SystemFunctionDisallowedList,
		SystemProcedureDisallowCreate:             SystemProcedureDisallowCreate,
		SystemViewDisallowCreate:                  SystemViewDisallowCreate,
		TableComment:                              TableComment,
		TableDisallowDDL:                          TableDisallowDDL,
		TableDisallowDML:                          TableDisallowDML,
		TableDisallowPartition:                    TableDisallowPartition,
		TableDisallowSetCharset:                   TableDisallowSetCharset,
		TableDisallowTrigger:                      TableDisallowTrigger,
		TableDropNaming:                           TableDropNaming,
		TableLimitSize:                            TableLimitSize,
		TableNoDuplicateIndex:                     TableNoDuplicateIndex,
		TableNoForeignKey:                         TableNoForeignKey,
		TableRequireCharset:                       TableRequireCharset,
		TableRequireCollation:                     TableRequireCollation,
		TableRequirePK:                            TableRequirePK,
		TableTextFieldsTotalLength:                TableTextFieldsTotalLength,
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
