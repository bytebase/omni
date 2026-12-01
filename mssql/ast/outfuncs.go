package ast

import (
	"fmt"
	"strings"
)

// NodeToString converts a Node to its string representation for deterministic AST comparison.
func NodeToString(node Node) string {
	if node == nil {
		return "<>"
	}
	var sb strings.Builder
	writeNode(&sb, node)
	return sb.String()
}

func writeNode(sb *strings.Builder, node Node) {
	if node == nil {
		sb.WriteString("<>")
		return
	}

	switch n := node.(type) {
	case *List:
		writeList(sb, n)
	case *Integer:
		sb.WriteString(fmt.Sprintf("%d", n.Ival))
	case *Float:
		sb.WriteString(n.Fval)
	case *Boolean:
		if n.Boolval {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
	case *String:
		sb.WriteString("\"")
		sb.WriteString(escapeString(n.Str))
		sb.WriteString("\"")
	case *SelectStmt:
		writeSelectStmt(sb, n)
	case *InsertStmt:
		writeInsertStmt(sb, n)
	case *UpdateStmt:
		writeUpdateStmt(sb, n)
	case *DeleteStmt:
		writeDeleteStmt(sb, n)
	case *MergeStmt:
		writeMergeStmt(sb, n)
	case *CreateTableStmt:
		writeCreateTableStmt(sb, n)
	case *InlineIndexDef:
		writeInlineIndexDef(sb, n)
	case *AlterTableStmt:
		writeAlterTableStmt(sb, n)
	case *DropStmt:
		writeDropStmt(sb, n)
	case *CreateIndexStmt:
		writeCreateIndexStmt(sb, n)
	case *CreateViewStmt:
		writeCreateViewStmt(sb, n)
	case *CreateTriggerStmt:
		writeCreateTriggerStmt(sb, n)
	case *TriggerEvent:
		writeTriggerEvent(sb, n)
	case *TriggerOption:
		writeTriggerOption(sb, n)
	case *AtomicBlockOption:
		writeAtomicBlockOption(sb, n)
	case *EnableDisableTriggerStmt:
		writeEnableDisableTriggerStmt(sb, n)
	case *CreateFunctionStmt:
		writeCreateFunctionStmt(sb, n)
	case *CreateProcedureStmt:
		writeCreateProcedureStmt(sb, n)
	case *CreateDatabaseStmt:
		writeCreateDatabaseStmt(sb, n)
	case *DatabaseOption:
		writeDatabaseOption(sb, n)
	case *SizeValue:
		writeSizeValue(sb, n)
	case *DatabaseFileSpec:
		writeDatabaseFileSpec(sb, n)
	case *DatabaseFilegroup:
		writeDatabaseFilegroup(sb, n)
	case *AlterDatabaseStmt:
		writeAlterDatabaseStmt(sb, n)
	case *AlterIndexStmt:
		writeAlterIndexStmt(sb, n)
	case *TruncateStmt:
		writeTruncateStmt(sb, n)
	case *DeclareStmt:
		writeDeclareStmt(sb, n)
	case *SetStmt:
		writeSetStmt(sb, n)
	case *IfStmt:
		writeIfStmt(sb, n)
	case *WhileStmt:
		writeWhileStmt(sb, n)
	case *BeginEndStmt:
		writeBeginEndStmt(sb, n)
	case *TryCatchStmt:
		writeTryCatchStmt(sb, n)
	case *ExecStmt:
		writeExecStmt(sb, n)
	case *PrintStmt:
		writePrintStmt(sb, n)
	case *RaiseErrorStmt:
		writeRaiseErrorStmt(sb, n)
	case *ThrowStmt:
		writeThrowStmt(sb, n)
	case *UseStmt:
		writeUseStmt(sb, n)
	case *GoStmt:
		writeGoStmt(sb, n)
	case *ReturnStmt:
		writeReturnStmt(sb, n)
	case *BreakStmt:
		sb.WriteString(fmt.Sprintf("{BREAK :loc %d %d}", n.Loc.Start, n.Loc.End))
	case *ContinueStmt:
		sb.WriteString(fmt.Sprintf("{CONTINUE :loc %d %d}", n.Loc.Start, n.Loc.End))
	case *GotoStmt:
		sb.WriteString(fmt.Sprintf("{GOTO :label \"%s\" :loc %d %d}", escapeString(n.Label), n.Loc.Start, n.Loc.End))
	case *LabelStmt:
		sb.WriteString(fmt.Sprintf("{LABEL :label \"%s\" :loc %d %d}", escapeString(n.Label), n.Loc.Start, n.Loc.End))
	case *WaitForStmt:
		writeWaitForStmt(sb, n)
	case *BeginTransStmt:
		writeBeginTransStmt(sb, n)
	case *CommitTransStmt:
		writeCommitTransStmt(sb, n)
	case *RollbackTransStmt:
		writeRollbackTransStmt(sb, n)
	case *SaveTransStmt:
		sb.WriteString(fmt.Sprintf("{SAVETRANS :name \"%s\" :loc %d %d}", escapeString(n.Name), n.Loc.Start, n.Loc.End))
	case *SecurityStmt:
		writeSecurityStmt(sb, n)
	case *EndpointOption:
		writeEndpointOption(sb, n)
	case *AvailabilityGroupOption:
		writeAvailabilityGroupOption(sb, n)
	case *AuditSpecAction:
		writeAuditSpecAction(sb, n)
	case *EventNotificationOption:
		writeEventNotificationOption(sb, n)
	case *ResourceGovernorOption:
		writeResourceGovernorOption(sb, n)
	case *ExternalOption:
		writeExternalOption(sb, n)
	case *SecurityPrincipalOption:
		writeSecurityPrincipalOption(sb, n)
	case *CreateSchemaStmt:
		writeCreateSchemaStmt(sb, n)
	case *AlterSchemaStmt:
		writeAlterSchemaStmt(sb, n)
	case *CreateTypeStmt:
		writeCreateTypeStmt(sb, n)
	case *TableTypeIndex:
		writeTableTypeIndex(sb, n)
	case *CreateSequenceStmt:
		writeCreateSequenceStmt(sb, n)
	case *AlterSequenceStmt:
		writeAlterSequenceStmt(sb, n)
	case *CreateSynonymStmt:
		writeCreateSynonymStmt(sb, n)
	case *GrantStmt:
		writeGrantStmt(sb, n)
	case *BinaryExpr:
		writeBinaryExpr(sb, n)
	case *UnaryExpr:
		writeUnaryExpr(sb, n)
	case *FuncCallExpr:
		writeFuncCallExpr(sb, n)
	case *DatePart:
		writeDatePart(sb, n)
	case *NextValueForExpr:
		writeNextValueForExpr(sb, n)
	case *ParseExpr:
		writeParseExpr(sb, n)
	case *JsonKeyValueExpr:
		writeJsonKeyValueExpr(sb, n)
	case *CaseExpr:
		writeCaseExpr(sb, n)
	case *CaseWhen:
		writeCaseWhen(sb, n)
	case *BetweenExpr:
		writeBetweenExpr(sb, n)
	case *InExpr:
		writeInExpr(sb, n)
	case *LikeExpr:
		writeLikeExpr(sb, n)
	case *IsExpr:
		writeIsExpr(sb, n)
	case *OdbcFunctionCallExpr:
		writeOdbcFunctionCallExpr(sb, n)
	case *OdbcLiteralExpr:
		writeOdbcLiteralExpr(sb, n)
	case *GraphMatchPredicate:
		writeGraphMatchPredicate(sb, n)
	case *GraphMatchNodeExpr:
		writeGraphMatchNodeExpr(sb, n)
	case *GraphMatchCompositeExpr:
		writeGraphMatchCompositeExpr(sb, n)
	case *GraphMatchLastNodePredicate:
		writeGraphMatchLastNodePredicate(sb, n)
	case *GraphMatchRecursivePredicate:
		writeGraphMatchRecursivePredicate(sb, n)
	case *ExistsExpr:
		writeExistsExpr(sb, n)
	case *FullTextPredicate:
		writeFullTextPredicate(sb, n)
	case *FullTextTableRef:
		writeFullTextTableRef(sb, n)
	case *SemanticTableRef:
		writeSemanticTableRef(sb, n)
	case *PredictTableRef:
		writePredictTableRef(sb, n)
	case *CastExpr:
		writeCastExpr(sb, n)
	case *ConvertExpr:
		writeConvertExpr(sb, n)
	case *TryCastExpr:
		writeTryCastExpr(sb, n)
	case *TryConvertExpr:
		writeTryConvertExpr(sb, n)
	case *CoalesceExpr:
		writeCoalesceExpr(sb, n)
	case *NullifExpr:
		writeNullifExpr(sb, n)
	case *IifExpr:
		writeIifExpr(sb, n)
	case *ColumnRef:
		writeColumnRef(sb, n)
	case *VariableRef:
		sb.WriteString(fmt.Sprintf("{VARREF :name \"%s\" :loc %d %d}", escapeString(n.Name), n.Loc.Start, n.Loc.End))
	case *StarExpr:
		writeStarExpr(sb, n)
	case *Literal:
		writeLiteral(sb, n)
	case *SubqueryExpr:
		writeSubqueryExpr(sb, n)
	case *SubqueryComparisonExpr:
		writeSubqueryComparisonExpr(sb, n)
	case *CollateExpr:
		writeCollateExpr(sb, n)
	case *AtTimeZoneExpr:
		writeAtTimeZoneExpr(sb, n)
	case *ParenExpr:
		writeParenExpr(sb, n)
	case *TableRef:
		writeTableRef(sb, n)
	case *DataType:
		writeDataType(sb, n)
	case *JoinClause:
		writeJoinClause(sb, n)
	case *AliasedTableRef:
		writeAliasedTableRef(sb, n)
	case *AdHocTableRef:
		writeAdHocTableRef(sb, n)
	case *TableHint:
		writeTableHint(sb, n)
	case *OverClause:
		writeOverClause(sb, n)
	case *WindowDef:
		writeWindowDef(sb, n)
	case *XmlNamespaceDecl:
		writeXmlNamespaceDecl(sb, n)
	case *OrderByItem:
		writeOrderByItem(sb, n)
	case *ResTarget:
		writeResTarget(sb, n)
	case *SetExpr:
		writeSetExpr(sb, n)
	case *ValuesClause:
		writeValuesClause(sb, n)
	case *TopClause:
		writeTopClause(sb, n)
	case *WithClause:
		writeWithClause(sb, n)
	case *CommonTableExpr:
		writeCommonTableExpr(sb, n)
	case *CurrentOfExpr:
		writeCurrentOfExpr(sb, n)
	case *OutputClause:
		writeOutputClause(sb, n)
	case *ColumnDef:
		writeColumnDef(sb, n)
	case *RowsetColumnDef:
		writeRowsetColumnDef(sb, n)
	case *EncryptedWithSpec:
		writeEncryptedWithSpec(sb, n)
	case *GeneratedAlwaysSpec:
		writeGeneratedAlwaysSpec(sb, n)
	case *TableOption:
		writeTableOption(sb, n)
	case *ConstraintDef:
		writeConstraintDef(sb, n)
	case *EdgeConnectionDef:
		writeEdgeConnectionDef(sb, n)
	case *MergeWhenClause:
		writeMergeWhenClause(sb, n)
	case *IndexColumn:
		writeIndexColumn(sb, n)
	case *ParamDef:
		writeParamDef(sb, n)
	case *VariableDecl:
		writeVariableDecl(sb, n)
	case *SelectAssign:
		writeSelectAssign(sb, n)
	case *MethodCallExpr:
		writeMethodCallExpr(sb, n)
	case *FetchClause:
		writeFetchClause(sb, n)
	case *ForClause:
		writeForClause(sb, n)
	case *NullableSpec:
		writeNullableSpec(sb, n)
	case *IdentitySpec:
		writeIdentitySpec(sb, n)
	case *ComputedColumnDef:
		writeComputedColumnDef(sb, n)
	case *AlterTableAction:
		writeAlterTableAction(sb, n)
	case *AlterColumnOption:
		writeAlterColumnOption(sb, n)
	case *ReturnsTableDef:
		writeReturnsTableDef(sb, n)
	case *ExecArg:
		writeExecArg(sb, n)
	case *MergeUpdateAction:
		writeMergeUpdateAction(sb, n)
	case *MergeDeleteAction:
		writeMergeDeleteAction(sb, n)
	case *MergeInsertAction:
		writeMergeInsertAction(sb, n)
	case *WindowFrame:
		writeWindowFrame(sb, n)
	case *WindowBound:
		writeWindowBound(sb, n)
	case *DeclareCursorStmt:
		writeDeclareCursorStmt(sb, n)
	case *OpenCursorStmt:
		writeOpenCursorStmt(sb, n)
	case *FetchCursorStmt:
		writeFetchCursorStmt(sb, n)
	case *CloseCursorStmt:
		writeCloseCursorStmt(sb, n)
	case *DeallocateCursorStmt:
		writeDeallocateCursorStmt(sb, n)
	case *BulkInsertStmt:
		writeBulkInsertStmt(sb, n)
	case *DbccStmt:
		writeDbccStmt(sb, n)
	case *DbccOption:
		writeDbccOption(sb, n)
	case *BackupStmt:
		writeBackupStmt(sb, n)
	case *RestoreStmt:
		writeRestoreStmt(sb, n)
	case *BackupRestoreOption:
		writeBackupRestoreOption(sb, n)
	case *SecurityKeyStmt:
		writeSecurityKeyStmt(sb, n)
	case *BeginDistributedTransStmt:
		fmt.Fprintf(sb, "{BEGINDISTRIBUTEDTRANS :name \"%s\" :loc %d %d}", escapeString(n.Name), n.Loc.Start, n.Loc.End)
	case *CreateStatisticsStmt:
		writeCreateStatisticsStmt(sb, n)
	case *UpdateStatisticsStmt:
		writeUpdateStatisticsStmt(sb, n)
	case *DropStatisticsStmt:
		writeDropStatisticsStmt(sb, n)
	case *SetOptionStmt:
		writeSetOptionStmt(sb, n)
	case *CreatePartitionFunctionStmt:
		writeCreatePartitionFunctionStmt(sb, n)
	case *AlterPartitionFunctionStmt:
		writeAlterPartitionFunctionStmt(sb, n)
	case *CreatePartitionSchemeStmt:
		writeCreatePartitionSchemeStmt(sb, n)
	case *AlterPartitionSchemeStmt:
		fmt.Fprintf(sb, "{ALTERPARTITIONSCHEME :name \"%s\" :filegroup \"%s\" :loc %d %d}", escapeString(n.Name), escapeString(n.FileGroup), n.Loc.Start, n.Loc.End)
	case *CreateFulltextIndexStmt:
		writeCreateFulltextIndexStmt(sb, n)
	case *AlterFulltextIndexStmt:
		writeAlterFulltextIndexStmt(sb, n)
	case *CreateFulltextCatalogStmt:
		writeCreateFulltextCatalogStmt(sb, n)
	case *AlterFulltextCatalogStmt:
		writeAlterFulltextCatalogStmt(sb, n)
	case *CreateXmlSchemaCollectionStmt:
		writeCreateXmlSchemaCollectionStmt(sb, n)
	case *AlterXmlSchemaCollectionStmt:
		writeAlterXmlSchemaCollectionStmt(sb, n)
	case *CreateAssemblyStmt:
		writeCreateAssemblyStmt(sb, n)
	case *AlterAssemblyStmt:
		writeAlterAssemblyStmt(sb, n)
	case *AssemblyAction:
		writeAssemblyAction(sb, n)
	case *AssemblyFile:
		writeAssemblyFile(sb, n)
	case *ServiceBrokerStmt:
		writeServiceBrokerStmt(sb, n)
	case *ServiceBrokerOption:
		writeServiceBrokerOption(sb, n)
	case *ReceiveStmt:
		writeReceiveStmt(sb, n)
	case *ReceiveColumn:
		writeReceiveColumn(sb, n)
	case *CheckpointStmt:
		writeCheckpointStmt(sb, n)
	case *ReconfigureStmt:
		fmt.Fprintf(sb, "{RECONFIGURE :withOverride %v :loc %d %d}", n.WithOverride, n.Loc.Start, n.Loc.End)
	case *ShutdownStmt:
		fmt.Fprintf(sb, "{SHUTDOWN :withNoWait %v :loc %d %d}", n.WithNoWait, n.Loc.Start, n.Loc.End)
	case *KillStmt:
		writeKillStmt(sb, n)
	case *KillStatsJobStmt:
		writeKillStatsJobStmt(sb, n)
	case *KillQueryNotificationStmt:
		writeKillQueryNotificationStmt(sb, n)
	case *ReadtextStmt:
		writeReadtextStmt(sb, n)
	case *WritetextStmt:
		writeWritetextStmt(sb, n)
	case *UpdatetextStmt:
		writeUpdatetextStmt(sb, n)
	case *PivotExpr:
		writePivotExpr(sb, n)
	case *UnpivotExpr:
		writeUnpivotExpr(sb, n)
	case *TemporalClause:
		writeTemporalClause(sb, n)
	case *TableSampleClause:
		writeTableSampleClause(sb, n)
	case *GroupingSetsExpr:
		writeGroupingSetsExpr(sb, n)
	case *RollupExpr:
		writeRollupExpr(sb, n)
	case *CubeExpr:
		writeCubeExpr(sb, n)
	case *AlterServerConfigurationStmt:
		writeAlterServerConfigurationStmt(sb, n)
	case *ServerConfigOption:
		writeServerConfigOption(sb, n)
	case *CreateFulltextStoplistStmt:
		writeCreateFulltextStoplistStmt(sb, n)
	case *AlterFulltextStoplistStmt:
		writeAlterFulltextStoplistStmt(sb, n)
	case *DropFulltextStoplistStmt:
		fmt.Fprintf(sb, "{DROPFULLTEXTSTOPLIST :name \"%s\" :loc %d %d}", escapeString(n.Name), n.Loc.Start, n.Loc.End)
	case *CreateSearchPropertyListStmt:
		writeCreateSearchPropertyListStmt(sb, n)
	case *AlterSearchPropertyListStmt:
		writeAlterSearchPropertyListStmt(sb, n)
	case *DropSearchPropertyListStmt:
		fmt.Fprintf(sb, "{DROPSEARCHPROPERTYLIST :name \"%s\" :loc %d %d}", escapeString(n.Name), n.Loc.Start, n.Loc.End)
	case *SecurityPolicyStmt:
		writeSecurityPolicyStmt(sb, n)
	case *SecurityPredicate:
		writeSecurityPredicate(sb, n)
	case *SensitivityClassificationStmt:
		writeSensitivityClassificationStmt(sb, n)
	case *SignatureStmt:
		writeSignatureStmt(sb, n)
	case *CryptoItem:
		writeCryptoItem(sb, n)
	case *SensitivityOption:
		writeSensitivityOption(sb, n)
	case *CreateXmlIndexStmt:
		writeCreateXmlIndexStmt(sb, n)
	case *CreateSelectiveXmlIndexStmt:
		writeCreateSelectiveXmlIndexStmt(sb, n)
	case *CreateSpatialIndexStmt:
		writeCreateSpatialIndexStmt(sb, n)
	case *CreateAggregateStmt:
		writeCreateAggregateStmt(sb, n)
	case *DropAggregateStmt:
		writeDropAggregateStmt(sb, n)
	case *CreateJsonIndexStmt:
		writeCreateJsonIndexStmt(sb, n)
	case *CreateVectorIndexStmt:
		writeCreateVectorIndexStmt(sb, n)
	case *CreateMaterializedViewStmt:
		writeCreateMaterializedViewStmt(sb, n)
	case *AlterMaterializedViewStmt:
		writeAlterMaterializedViewStmt(sb, n)
	case *CopyIntoStmt:
		writeCopyIntoStmt(sb, n)
	case *CopyIntoColumn:
		writeCopyIntoColumn(sb, n)
	case *RenameStmt:
		writeRenameStmt(sb, n)
	case *CreateTableCloneStmt:
		writeCreateTableCloneStmt(sb, n)
	case *CreateTableAsSelectStmt:
		writeCreateTableAsSelectStmt(sb, n)
	case *CreateRemoteTableAsSelectStmt:
		writeCreateRemoteTableAsSelectStmt(sb, n)
	case *QueryHint:
		writeQueryHint(sb, n)
	case *OptimizeForParam:
		writeOptimizeForParam(sb, n)
	case *CreateFederationStmt:
		writeCreateFederationStmt(sb, n)
	case *AlterFederationStmt:
		writeAlterFederationStmt(sb, n)
	case *DropFederationStmt:
		fmt.Fprintf(sb, "{DROPFEDERATION :name \"%s\" :loc %d %d}", escapeString(n.Name), n.Loc.Start, n.Loc.End)
	case *UseFederationStmt:
		writeUseFederationStmt(sb, n)
	case *InsertBulkStmt:
		writeInsertBulkStmt(sb, n)
	case *InsertBulkColumnDef:
		writeInsertBulkColumnDef(sb, n)
	case *LinenoStmt:
		fmt.Fprintf(sb, "{LINENO :lineNo %d :loc %d %d}", n.LineNo, n.Loc.Start, n.Loc.End)
	default:
		sb.WriteString("{UNKNOWN}")
	}
}

func writeList(sb *strings.Builder, n *List) {
	sb.WriteString("(")
	for i, item := range n.Items {
		if i > 0 {
			sb.WriteString(" ")
		}
		writeNode(sb, item)
	}
	sb.WriteString(")")
}

func writeSelectStmt(sb *strings.Builder, n *SelectStmt) {
	sb.WriteString("{SELECTSTMT")
	if n.WithClause != nil {
		sb.WriteString(" :with ")
		writeNode(sb, n.WithClause)
	}
	if n.Distinct {
		sb.WriteString(" :distinct true")
	}
	if n.All {
		sb.WriteString(" :all true")
	}
	if n.Top != nil {
		sb.WriteString(" :top ")
		writeNode(sb, n.Top)
	}
	if n.TargetList != nil {
		sb.WriteString(" :targetList ")
		writeNode(sb, n.TargetList)
	}
	if n.IntoTable != nil {
		sb.WriteString(" :into ")
		writeNode(sb, n.IntoTable)
	}
	if n.FromClause != nil {
		sb.WriteString(" :from ")
		writeNode(sb, n.FromClause)
	}
	if n.WhereClause != nil {
		sb.WriteString(" :where ")
		writeNode(sb, n.WhereClause)
	}
	if n.GroupByClause != nil {
		sb.WriteString(" :groupBy ")
		writeNode(sb, n.GroupByClause)
	}
	if n.GroupByAll {
		sb.WriteString(" :groupByAll true")
	}
	if n.GroupByDistributedAgg {
		sb.WriteString(" :groupByDistributedAgg true")
	}
	if n.GroupByOption != "" {
		sb.WriteString(" :groupByOption " + n.GroupByOption)
	}
	if n.HavingClause != nil {
		sb.WriteString(" :having ")
		writeNode(sb, n.HavingClause)
	}
	if n.WindowClause != nil {
		sb.WriteString(" :window ")
		writeNode(sb, n.WindowClause)
	}
	if n.OrderByClause != nil {
		sb.WriteString(" :orderBy ")
		writeNode(sb, n.OrderByClause)
	}
	if n.OffsetClause != nil {
		sb.WriteString(" :offset ")
		writeNode(sb, n.OffsetClause)
	}
	if n.FetchClause != nil {
		sb.WriteString(" :fetch ")
		writeNode(sb, n.FetchClause)
	}
	if n.ForClause != nil {
		sb.WriteString(" :for ")
		writeNode(sb, n.ForClause)
	}
	if n.OptionClause != nil {
		sb.WriteString(" :option ")
		writeNode(sb, n.OptionClause)
	}
	if n.Op != SetOpNone {
		sb.WriteString(fmt.Sprintf(" :op %d", n.Op))
	}
	if n.Larg != nil {
		sb.WriteString(" :larg ")
		writeNode(sb, n.Larg)
	}
	if n.Rarg != nil {
		sb.WriteString(" :rarg ")
		writeNode(sb, n.Rarg)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeInsertStmt(sb *strings.Builder, n *InsertStmt) {
	sb.WriteString("{INSERTSTMT")
	if n.WithClause != nil {
		sb.WriteString(" :with ")
		writeNode(sb, n.WithClause)
	}
	if n.Top != nil {
		sb.WriteString(" :top ")
		writeNode(sb, n.Top)
	}
	if n.Relation != nil {
		sb.WriteString(" :relation ")
		writeNode(sb, n.Relation)
	}
	if n.Cols != nil {
		sb.WriteString(" :cols ")
		writeNode(sb, n.Cols)
	}
	if n.Source != nil {
		sb.WriteString(" :source ")
		writeNode(sb, n.Source)
	}
	if n.DefaultValues {
		sb.WriteString(" :defaultValues true")
	}
	if n.OutputClause != nil {
		sb.WriteString(" :output ")
		writeNode(sb, n.OutputClause)
	}
	if n.OptionClause != nil {
		sb.WriteString(" :option ")
		writeNode(sb, n.OptionClause)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeUpdateStmt(sb *strings.Builder, n *UpdateStmt) {
	sb.WriteString("{UPDATESTMT")
	if n.WithClause != nil {
		sb.WriteString(" :with ")
		writeNode(sb, n.WithClause)
	}
	if n.Top != nil {
		sb.WriteString(" :top ")
		writeNode(sb, n.Top)
	}
	if n.Relation != nil {
		sb.WriteString(" :relation ")
		writeNode(sb, n.Relation)
	}
	if n.SetClause != nil {
		sb.WriteString(" :set ")
		writeNode(sb, n.SetClause)
	}
	if n.FromClause != nil {
		sb.WriteString(" :from ")
		writeNode(sb, n.FromClause)
	}
	if n.WhereClause != nil {
		sb.WriteString(" :where ")
		writeNode(sb, n.WhereClause)
	}
	if n.OutputClause != nil {
		sb.WriteString(" :output ")
		writeNode(sb, n.OutputClause)
	}
	if n.OptionClause != nil {
		sb.WriteString(" :option ")
		writeNode(sb, n.OptionClause)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeDeleteStmt(sb *strings.Builder, n *DeleteStmt) {
	sb.WriteString("{DELETESTMT")
	if n.WithClause != nil {
		sb.WriteString(" :with ")
		writeNode(sb, n.WithClause)
	}
	if n.Top != nil {
		sb.WriteString(" :top ")
		writeNode(sb, n.Top)
	}
	if n.Relation != nil {
		sb.WriteString(" :relation ")
		writeNode(sb, n.Relation)
	}
	if n.FromClause != nil {
		sb.WriteString(" :from ")
		writeNode(sb, n.FromClause)
	}
	if n.WhereClause != nil {
		sb.WriteString(" :where ")
		writeNode(sb, n.WhereClause)
	}
	if n.OutputClause != nil {
		sb.WriteString(" :output ")
		writeNode(sb, n.OutputClause)
	}
	if n.OptionClause != nil {
		sb.WriteString(" :option ")
		writeNode(sb, n.OptionClause)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeMergeStmt(sb *strings.Builder, n *MergeStmt) {
	sb.WriteString("{MERGESTMT")
	if n.WithClause != nil {
		sb.WriteString(" :with ")
		writeNode(sb, n.WithClause)
	}
	if n.Top != nil {
		sb.WriteString(" :top ")
		writeNode(sb, n.Top)
	}
	if n.Target != nil {
		sb.WriteString(" :target ")
		writeNode(sb, n.Target)
	}
	if n.Source != nil {
		sb.WriteString(" :source ")
		writeNode(sb, n.Source)
	}
	if n.OnCondition != nil {
		sb.WriteString(" :on ")
		writeNode(sb, n.OnCondition)
	}
	if n.WhenClauses != nil {
		sb.WriteString(" :whenClauses ")
		writeNode(sb, n.WhenClauses)
	}
	if n.OutputClause != nil {
		sb.WriteString(" :output ")
		writeNode(sb, n.OutputClause)
	}
	if n.OptionClause != nil {
		sb.WriteString(" :option ")
		writeNode(sb, n.OptionClause)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCreateTableStmt(sb *strings.Builder, n *CreateTableStmt) {
	sb.WriteString("{CREATETABLE")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Constraints != nil {
		sb.WriteString(" :constraints ")
		writeNode(sb, n.Constraints)
	}
	sb.WriteString(fmt.Sprintf(" :ifNotExists %t", n.IfNotExists))
	if n.IsNode {
		sb.WriteString(" :isNode true")
	}
	if n.IsEdge {
		sb.WriteString(" :isEdge true")
	}
	if n.IsFileTable {
		sb.WriteString(" :isFileTable true")
	}
	if n.PeriodStartCol != "" {
		sb.WriteString(fmt.Sprintf(" :periodStart \"%s\"", escapeString(n.PeriodStartCol)))
		sb.WriteString(fmt.Sprintf(" :periodEnd \"%s\"", escapeString(n.PeriodEndCol)))
	}
	if n.OnFilegroup != "" {
		sb.WriteString(fmt.Sprintf(" :onFilegroup \"%s\"", escapeString(n.OnFilegroup)))
	}
	if n.TextImageOn != "" {
		sb.WriteString(fmt.Sprintf(" :textImageOn \"%s\"", escapeString(n.TextImageOn)))
	}
	if n.FilestreamOn != "" {
		sb.WriteString(fmt.Sprintf(" :filestreamOn \"%s\"", escapeString(n.FilestreamOn)))
	}
	if n.Indexes != nil {
		sb.WriteString(" :indexes ")
		writeNode(sb, n.Indexes)
	}
	if n.TableOptions != nil {
		sb.WriteString(" :tableOptions ")
		writeNode(sb, n.TableOptions)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeInlineIndexDef(sb *strings.Builder, n *InlineIndexDef) {
	sb.WriteString("{INLINE_INDEX")
	if n.Name != "" {
		sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	}
	if n.Unique {
		sb.WriteString(" :unique true")
	}
	if n.Clustered != nil {
		sb.WriteString(fmt.Sprintf(" :clustered %t", *n.Clustered))
	}
	if n.Columnstore {
		sb.WriteString(" :columnstore true")
	}
	if n.Hash {
		sb.WriteString(" :hash true")
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.IncludeCols != nil {
		sb.WriteString(" :include ")
		writeNode(sb, n.IncludeCols)
	}
	if n.WhereClause != nil {
		sb.WriteString(" :where ")
		writeNode(sb, n.WhereClause)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.OnFilegroup != "" {
		sb.WriteString(fmt.Sprintf(" :onFilegroup \"%s\"", escapeString(n.OnFilegroup)))
	}
	if n.FilestreamOn != "" {
		sb.WriteString(fmt.Sprintf(" :filestreamOn \"%s\"", escapeString(n.FilestreamOn)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeAlterTableStmt(sb *strings.Builder, n *AlterTableStmt) {
	sb.WriteString("{ALTERTABLE")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Actions != nil {
		sb.WriteString(" :actions ")
		writeNode(sb, n.Actions)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeDropStmt(sb *strings.Builder, n *DropStmt) {
	sb.WriteString("{DROPSTMT")
	sb.WriteString(fmt.Sprintf(" :objectType %d", n.ObjectType))
	if n.Names != nil {
		sb.WriteString(" :names ")
		writeNode(sb, n.Names)
	}
	if n.OnTables != nil {
		sb.WriteString(" :onTables ")
		writeNode(sb, n.OnTables)
	}
	sb.WriteString(fmt.Sprintf(" :ifExists %t", n.IfExists))
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.OnDatabase {
		sb.WriteString(" :onDatabase true")
	}
	if n.OnAllServer {
		sb.WriteString(" :onAllServer true")
	}
	if n.NoDependents {
		sb.WriteString(" :noDependents true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCreateIndexStmt(sb *strings.Builder, n *CreateIndexStmt) {
	sb.WriteString("{CREATEINDEX")
	sb.WriteString(fmt.Sprintf(" :unique %t", n.Unique))
	if n.Clustered != nil {
		sb.WriteString(fmt.Sprintf(" :clustered %t", *n.Clustered))
	}
	if n.Columnstore {
		sb.WriteString(" :columnstore true")
	}
	if n.Name != "" {
		sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	}
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.IncludeCols != nil {
		sb.WriteString(" :include ")
		writeNode(sb, n.IncludeCols)
	}
	if n.OrderCols != nil {
		sb.WriteString(" :order ")
		writeNode(sb, n.OrderCols)
	}
	if n.WhereClause != nil {
		sb.WriteString(" :where ")
		writeNode(sb, n.WhereClause)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.OnFileGroup != "" {
		sb.WriteString(fmt.Sprintf(" :onFileGroup \"%s\"", escapeString(n.OnFileGroup)))
	}
	if n.FilestreamOn != "" {
		sb.WriteString(fmt.Sprintf(" :filestreamOn \"%s\"", escapeString(n.FilestreamOn)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCreateViewStmt(sb *strings.Builder, n *CreateViewStmt) {
	sb.WriteString("{CREATEVIEW")
	sb.WriteString(fmt.Sprintf(" :orAlter %t", n.OrAlter))
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Query != nil {
		sb.WriteString(" :query ")
		writeNode(sb, n.Query)
	}
	if n.WithCheck {
		sb.WriteString(" :withCheck true")
	}
	if n.SchemaBinding {
		sb.WriteString(" :schemaBinding true")
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCreateTriggerStmt(sb *strings.Builder, n *CreateTriggerStmt) {
	sb.WriteString("{CREATETRIGGER")
	sb.WriteString(fmt.Sprintf(" :orAlter %t", n.OrAlter))
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.OnDatabase {
		sb.WriteString(" :onDatabase true")
	}
	if n.OnAllServer {
		sb.WriteString(" :onAllServer true")
	}
	if n.TriggerOptions != nil {
		sb.WriteString(" :triggerOptions ")
		writeNode(sb, n.TriggerOptions)
	}
	if n.TriggerType != "" {
		sb.WriteString(fmt.Sprintf(" :triggerType \"%s\"", n.TriggerType))
	}
	if n.Events != nil {
		sb.WriteString(" :events ")
		writeNode(sb, n.Events)
	}
	if n.NotForReplication {
		sb.WriteString(" :notForReplication true")
	}
	if n.ExternalName != "" {
		fmt.Fprintf(sb, " :externalName \"%s\"", escapeString(n.ExternalName))
	}
	if n.Body != nil {
		sb.WriteString(" :body ")
		writeNode(sb, n.Body)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTriggerEvent(sb *strings.Builder, n *TriggerEvent) {
	fmt.Fprintf(sb, "{TRGEVT :name \"%s\" :loc %d %d}", escapeString(n.Name), n.Loc.Start, n.Loc.End)
}

func writeTriggerOption(sb *strings.Builder, n *TriggerOption) {
	sb.WriteString("{TRGOPT")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAtomicBlockOption(sb *strings.Builder, n *AtomicBlockOption) {
	sb.WriteString("{ATOMICOPT")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeEnableDisableTriggerStmt(sb *strings.Builder, n *EnableDisableTriggerStmt) {
	if n.Enable {
		sb.WriteString("{ENABLETRIGGER")
	} else {
		sb.WriteString("{DISABLETRIGGER")
	}
	if n.TriggerAll {
		sb.WriteString(" :all true")
	}
	if n.Triggers != nil {
		sb.WriteString(" :triggers ")
		writeNode(sb, n.Triggers)
	}
	if n.OnObject != nil {
		sb.WriteString(" :onObject ")
		writeNode(sb, n.OnObject)
	}
	if n.OnDatabase {
		sb.WriteString(" :onDatabase true")
	}
	if n.OnAllServer {
		sb.WriteString(" :onAllServer true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d}", n.Loc.Start, n.Loc.End))
}

func writeCreateFunctionStmt(sb *strings.Builder, n *CreateFunctionStmt) {
	sb.WriteString("{CREATEFUNCTION")
	sb.WriteString(fmt.Sprintf(" :orAlter %t", n.OrAlter))
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Params != nil {
		sb.WriteString(" :params ")
		writeNode(sb, n.Params)
	}
	if n.ReturnType != nil {
		sb.WriteString(" :returnType ")
		writeNode(sb, n.ReturnType)
	}
	if n.ReturnsTable != nil {
		sb.WriteString(" :returnsTable ")
		writeNode(sb, n.ReturnsTable)
	}
	if n.Body != nil {
		sb.WriteString(" :body ")
		writeNode(sb, n.Body)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.ExternalName != "" {
		sb.WriteString(fmt.Sprintf(" :externalName \"%s\"", escapeString(n.ExternalName)))
	}
	if n.OrderClause != nil {
		sb.WriteString(" :orderClause ")
		writeNode(sb, n.OrderClause)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCreateProcedureStmt(sb *strings.Builder, n *CreateProcedureStmt) {
	sb.WriteString("{CREATEPROCEDURE")
	sb.WriteString(fmt.Sprintf(" :orAlter %t", n.OrAlter))
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Number > 0 {
		sb.WriteString(fmt.Sprintf(" :number %d", n.Number))
	}
	if n.Params != nil {
		sb.WriteString(" :params ")
		writeNode(sb, n.Params)
	}
	if n.Body != nil {
		sb.WriteString(" :body ")
		writeNode(sb, n.Body)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.ForReplication {
		sb.WriteString(" :forReplication true")
	}
	if n.ExternalName != "" {
		sb.WriteString(fmt.Sprintf(" :externalName \"%s\"", escapeString(n.ExternalName)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCreateDatabaseStmt(sb *strings.Builder, n *CreateDatabaseStmt) {
	sb.WriteString("{CREATEDATABASE")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Containment != "" {
		sb.WriteString(fmt.Sprintf(" :containment \"%s\"", escapeString(n.Containment)))
	}
	if n.OnPrimary != nil {
		sb.WriteString(" :on_primary ")
		writeNode(sb, n.OnPrimary)
	}
	if n.Filegroups != nil {
		sb.WriteString(" :filegroups ")
		writeNode(sb, n.Filegroups)
	}
	if n.LogOn != nil {
		sb.WriteString(" :log_on ")
		writeNode(sb, n.LogOn)
	}
	if n.Collation != "" {
		sb.WriteString(fmt.Sprintf(" :collation \"%s\"", escapeString(n.Collation)))
	}
	if n.WithOptions != nil {
		sb.WriteString(" :with_options ")
		writeNode(sb, n.WithOptions)
	}
	if n.ForAttach {
		sb.WriteString(" :for_attach true")
	}
	if n.AttachOptions != nil {
		sb.WriteString(" :attach_options ")
		writeNode(sb, n.AttachOptions)
	}
	if n.ForAttachRebuildLog {
		sb.WriteString(" :for_attach_rebuild_log true")
	}
	if n.SnapshotOf != "" {
		sb.WriteString(fmt.Sprintf(" :snapshot_of \"%s\"", escapeString(n.SnapshotOf)))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeDatabaseOption(sb *strings.Builder, n *DatabaseOption) {
	sb.WriteString("{DBOPTION")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	if n.FilestreamAccess != "" {
		fmt.Fprintf(sb, " :filestreamAccess \"%s\"", escapeString(n.FilestreamAccess))
	}
	if n.FilestreamDirName != "" {
		fmt.Fprintf(sb, " :filestreamDirName \"%s\"", escapeString(n.FilestreamDirName))
	}
	if n.PersistentLogDir != "" {
		fmt.Fprintf(sb, " :persistentLogDir \"%s\"", escapeString(n.PersistentLogDir))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeSizeValue(sb *strings.Builder, n *SizeValue) {
	sb.WriteString("{SIZEVALUE")
	fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	if n.Unit != "" {
		fmt.Fprintf(sb, " :unit \"%s\"", escapeString(n.Unit))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeDatabaseFileSpec(sb *strings.Builder, n *DatabaseFileSpec) {
	sb.WriteString("{DBFILESPEC")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.NewName != "" {
		sb.WriteString(fmt.Sprintf(" :newName \"%s\"", escapeString(n.NewName)))
	}
	sb.WriteString(fmt.Sprintf(" :filename \"%s\"", escapeString(n.Filename)))
	if n.Size != nil {
		sb.WriteString(" :size ")
		writeSizeValue(sb, n.Size)
	}
	if n.MaxSizeUnlimited {
		sb.WriteString(" :maxsize \"UNLIMITED\"")
	} else if n.MaxSize != nil {
		sb.WriteString(" :maxsize ")
		writeSizeValue(sb, n.MaxSize)
	}
	if n.FileGrowth != nil {
		sb.WriteString(" :filegrowth ")
		writeSizeValue(sb, n.FileGrowth)
	}
	if n.Offline {
		sb.WriteString(" :offline true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeDatabaseFilegroup(sb *strings.Builder, n *DatabaseFilegroup) {
	sb.WriteString("{DBFILEGROUP")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.ContainsFilestream {
		sb.WriteString(" :contains_filestream true")
	}
	if n.ContainsMemoryOptimized {
		sb.WriteString(" :contains_memory_optimized true")
	}
	if n.IsDefault {
		sb.WriteString(" :default true")
	}
	if n.Files != nil {
		sb.WriteString(" :files ")
		writeNode(sb, n.Files)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTruncateStmt(sb *strings.Builder, n *TruncateStmt) {
	sb.WriteString("{TRUNCATE")
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Partitions != nil {
		sb.WriteString(" :partitions ")
		writeNode(sb, n.Partitions)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeDeclareStmt(sb *strings.Builder, n *DeclareStmt) {
	sb.WriteString("{DECLARE")
	if n.Variables != nil {
		sb.WriteString(" :variables ")
		writeNode(sb, n.Variables)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeSetStmt(sb *strings.Builder, n *SetStmt) {
	sb.WriteString("{SET")
	sb.WriteString(fmt.Sprintf(" :variable \"%s\"", escapeString(n.Variable)))
	if n.Property != "" {
		sb.WriteString(fmt.Sprintf(" :property \"%s\"", escapeString(n.Property)))
	}
	if n.Cursor != nil {
		sb.WriteString(" :cursor ")
		writeNode(sb, n.Cursor)
	}
	if n.Operator != "" && n.Operator != "=" {
		sb.WriteString(fmt.Sprintf(" :operator \"%s\"", n.Operator))
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeIfStmt(sb *strings.Builder, n *IfStmt) {
	sb.WriteString("{IF")
	if n.Condition != nil {
		sb.WriteString(" :condition ")
		writeNode(sb, n.Condition)
	}
	if n.Then != nil {
		sb.WriteString(" :then ")
		writeNode(sb, n.Then)
	}
	if n.Else != nil {
		sb.WriteString(" :else ")
		writeNode(sb, n.Else)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeWhileStmt(sb *strings.Builder, n *WhileStmt) {
	sb.WriteString("{WHILE")
	if n.Condition != nil {
		sb.WriteString(" :condition ")
		writeNode(sb, n.Condition)
	}
	if n.Body != nil {
		sb.WriteString(" :body ")
		writeNode(sb, n.Body)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeBeginEndStmt(sb *strings.Builder, n *BeginEndStmt) {
	sb.WriteString("{BEGINEND")
	if n.AtomicOptions != nil {
		sb.WriteString(" :atomicOptions ")
		writeNode(sb, n.AtomicOptions)
	}
	if n.Stmts != nil {
		sb.WriteString(" :stmts ")
		writeNode(sb, n.Stmts)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTryCatchStmt(sb *strings.Builder, n *TryCatchStmt) {
	sb.WriteString("{TRYCATCH")
	if n.TryBlock != nil {
		sb.WriteString(" :try ")
		writeNode(sb, n.TryBlock)
	}
	if n.CatchBlock != nil {
		sb.WriteString(" :catch ")
		writeNode(sb, n.CatchBlock)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeExecStmt(sb *strings.Builder, n *ExecStmt) {
	sb.WriteString("{EXEC")
	if n.Implied {
		// A procedure called by name without EXEC as the batch's first
		// statement (optSimpleExecute, TSql160.g:567).
		sb.WriteString(" :implied true")
	}
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.ModuleVar != "" {
		sb.WriteString(fmt.Sprintf(" :moduleVar \"%s\"", escapeString(n.ModuleVar)))
	}
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	if n.ReturnVar != "" {
		sb.WriteString(fmt.Sprintf(" :returnVar \"%s\"", escapeString(n.ReturnVar)))
	}
	if n.ExecString != nil {
		sb.WriteString(" :execString ")
		writeNode(sb, n.ExecString)
	}
	if n.AsLogin != "" {
		sb.WriteString(fmt.Sprintf(" :asLogin \"%s\"", escapeString(n.AsLogin)))
	}
	if n.AsUser != "" {
		sb.WriteString(fmt.Sprintf(" :asUser \"%s\"", escapeString(n.AsUser)))
	}
	if n.AtServer != "" {
		sb.WriteString(fmt.Sprintf(" :atServer \"%s\"", escapeString(n.AtServer)))
	}
	if n.AtDataSource != "" {
		sb.WriteString(fmt.Sprintf(" :atDataSource \"%s\"", escapeString(n.AtDataSource)))
	}
	if n.WithOptions != nil {
		sb.WriteString(" :withOptions ")
		writeNode(sb, n.WithOptions)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writePrintStmt(sb *strings.Builder, n *PrintStmt) {
	sb.WriteString("{PRINT")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeRaiseErrorStmt(sb *strings.Builder, n *RaiseErrorStmt) {
	sb.WriteString("{RAISERROR")
	if n.Message != nil {
		sb.WriteString(" :message ")
		writeNode(sb, n.Message)
	}
	if n.Severity != nil {
		sb.WriteString(" :severity ")
		writeNode(sb, n.Severity)
	}
	if n.State != nil {
		sb.WriteString(" :state ")
		writeNode(sb, n.State)
	}
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeThrowStmt(sb *strings.Builder, n *ThrowStmt) {
	sb.WriteString("{THROW")
	if n.ErrorNumber != nil {
		sb.WriteString(" :errorNumber ")
		writeNode(sb, n.ErrorNumber)
	}
	if n.Message != nil {
		sb.WriteString(" :message ")
		writeNode(sb, n.Message)
	}
	if n.State != nil {
		sb.WriteString(" :state ")
		writeNode(sb, n.State)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeUseStmt(sb *strings.Builder, n *UseStmt) {
	sb.WriteString(fmt.Sprintf("{USE :database \"%s\" :loc %d %d}", escapeString(n.Database), n.Loc.Start, n.Loc.End))
}

func writeGoStmt(sb *strings.Builder, n *GoStmt) {
	sb.WriteString(fmt.Sprintf("{GO :count %d :loc %d %d}", n.Count, n.Loc.Start, n.Loc.End))
}

func writeReturnStmt(sb *strings.Builder, n *ReturnStmt) {
	sb.WriteString("{RETURN")
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeWaitForStmt(sb *strings.Builder, n *WaitForStmt) {
	sb.WriteString("{WAITFOR")
	if n.WaitType != "" {
		sb.WriteString(fmt.Sprintf(" :waitType \"%s\"", escapeString(n.WaitType)))
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	if n.InnerStmt != nil {
		sb.WriteString(" :innerStmt ")
		writeNode(sb, n.InnerStmt)
	}
	if n.Timeout != nil {
		sb.WriteString(" :timeout ")
		writeNode(sb, n.Timeout)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeBeginTransStmt(sb *strings.Builder, n *BeginTransStmt) {
	sb.WriteString("{BEGINTRANS")
	if n.Name != "" {
		fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	}
	if n.WithMark {
		sb.WriteString(" :withMark true")
		if n.MarkDescription != "" {
			fmt.Fprintf(sb, " :markDescription \"%s\"", escapeString(n.MarkDescription))
		}
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCommitTransStmt(sb *strings.Builder, n *CommitTransStmt) {
	sb.WriteString("{COMMITTRANS")
	if n.Name != "" {
		fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	}
	if n.DelayedDurability != "" {
		fmt.Fprintf(sb, " :delayedDurability \"%s\"", escapeString(n.DelayedDurability))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeRollbackTransStmt(sb *strings.Builder, n *RollbackTransStmt) {
	sb.WriteString("{ROLLBACKTRANS")
	if n.Name != "" {
		sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	}
	if n.Savepoint != "" {
		sb.WriteString(fmt.Sprintf(" :savepoint \"%s\"", escapeString(n.Savepoint)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeSecurityStmt(sb *strings.Builder, n *SecurityStmt) {
	sb.WriteString("{SECURITY")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	fmt.Fprintf(sb, " :objectType \"%s\"", escapeString(n.ObjectType))
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Options != nil && len(n.Options.Items) > 0 {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.WhereClause != nil {
		sb.WriteString(" :where ")
		writeNode(sb, n.WhereClause)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeEndpointOption(sb *strings.Builder, n *EndpointOption) {
	sb.WriteString("{EPOPT")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAvailabilityGroupOption(sb *strings.Builder, n *AvailabilityGroupOption) {
	sb.WriteString("{AGOPT")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAuditSpecAction(sb *strings.Builder, n *AuditSpecAction) {
	sb.WriteString("{AUDITACTION")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.GroupName != "" {
		fmt.Fprintf(sb, " :groupName \"%s\"", escapeString(n.GroupName))
	}
	if len(n.Actions) > 0 {
		sb.WriteString(" :actions (")
		for i, a := range n.Actions {
			if i > 0 {
				sb.WriteString(" ")
			}
			fmt.Fprintf(sb, "\"%s\"", escapeString(a))
		}
		sb.WriteString(")")
	}
	if n.ClassName != "" {
		fmt.Fprintf(sb, " :className \"%s\"", escapeString(n.ClassName))
	}
	if n.Securable != "" {
		fmt.Fprintf(sb, " :securable \"%s\"", escapeString(n.Securable))
	}
	if len(n.Principals) > 0 {
		sb.WriteString(" :principals (")
		for i, p := range n.Principals {
			if i > 0 {
				sb.WriteString(" ")
			}
			fmt.Fprintf(sb, "\"%s\"", escapeString(p))
		}
		sb.WriteString(")")
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeEventNotificationOption(sb *strings.Builder, n *EventNotificationOption) {
	sb.WriteString("{EVENTNOTIFYOPT")
	if n.Scope != "" {
		fmt.Fprintf(sb, " :scope \"%s\"", escapeString(n.Scope))
	}
	if n.QueueName != "" {
		fmt.Fprintf(sb, " :queueName \"%s\"", escapeString(n.QueueName))
	}
	if n.FanIn {
		sb.WriteString(" :fanIn true")
	}
	if len(n.Events) > 0 {
		sb.WriteString(" :events (")
		for i, e := range n.Events {
			if i > 0 {
				sb.WriteString(" ")
			}
			fmt.Fprintf(sb, "\"%s\"", escapeString(e))
		}
		sb.WriteString(")")
	}
	if n.ServiceName != "" {
		fmt.Fprintf(sb, " :serviceName \"%s\"", escapeString(n.ServiceName))
	}
	if n.BrokerInstance != "" {
		fmt.Fprintf(sb, " :brokerInstance \"%s\"", escapeString(n.BrokerInstance))
	}
	if len(n.ExtraNames) > 0 {
		sb.WriteString(" :extraNames (")
		for i, name := range n.ExtraNames {
			if i > 0 {
				sb.WriteString(" ")
			}
			fmt.Fprintf(sb, "\"%s\"", escapeString(name))
		}
		sb.WriteString(")")
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeExternalOption(sb *strings.Builder, n *ExternalOption) {
	sb.WriteString("{EXTOPT")
	fmt.Fprintf(sb, " :key \"%s\"", escapeString(n.Key))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeResourceGovernorOption(sb *strings.Builder, n *ResourceGovernorOption) {
	sb.WriteString("{RGOPT")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeSecurityPrincipalOption(sb *strings.Builder, n *SecurityPrincipalOption) {
	sb.WriteString("{SECURITYOPTION")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	if n.MustChange {
		sb.WriteString(" :mustChange true")
	}
	if n.Hashed {
		sb.WriteString(" :hashed true")
	}
	if n.Unlock {
		sb.WriteString(" :unlock true")
	}
	if n.OldPassword != "" {
		fmt.Fprintf(sb, " :oldPassword \"%s\"", escapeString(n.OldPassword))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCreateSchemaStmt(sb *strings.Builder, n *CreateSchemaStmt) {
	sb.WriteString("{CREATESCHEMA")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Authorization != "" {
		fmt.Fprintf(sb, " :authorization \"%s\"", escapeString(n.Authorization))
	}
	if n.Elements != nil && len(n.Elements.Items) > 0 {
		sb.WriteString(" :elements ")
		writeNode(sb, n.Elements)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeAlterSchemaStmt(sb *strings.Builder, n *AlterSchemaStmt) {
	sb.WriteString("{ALTERSCHEMA")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.TransferType != "" {
		fmt.Fprintf(sb, " :transferType \"%s\"", escapeString(n.TransferType))
	}
	if n.TransferEntity != "" {
		fmt.Fprintf(sb, " :transferEntity \"%s\"", escapeString(n.TransferEntity))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCreateTypeStmt(sb *strings.Builder, n *CreateTypeStmt) {
	sb.WriteString("{CREATETYPE")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.BaseType != nil {
		sb.WriteString(" :baseType ")
		writeNode(sb, n.BaseType)
	}
	if n.Nullable != nil {
		fmt.Fprintf(sb, " :nullable %v", *n.Nullable)
	}
	if n.ExternalName != "" {
		fmt.Fprintf(sb, " :externalName \"%s\"", escapeString(n.ExternalName))
	}
	if n.TableDef != nil && len(n.TableDef.Items) > 0 {
		sb.WriteString(" :tableDef ")
		writeNode(sb, n.TableDef)
	}
	if n.MemoryOptimized {
		sb.WriteString(" :memoryOptimized true")
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeTableTypeIndex(sb *strings.Builder, n *TableTypeIndex) {
	sb.WriteString("{TABLETYPEINDEX")
	if n.Name != "" {
		fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	}
	if n.Unique {
		sb.WriteString(" :unique true")
	}
	if n.Clustered != nil {
		if *n.Clustered {
			sb.WriteString(" :clustered true")
		} else {
			sb.WriteString(" :clustered false")
		}
	}
	if n.Hash {
		sb.WriteString(" :hash true")
	}
	if n.BucketCount != nil {
		sb.WriteString(" :bucketCount ")
		writeNode(sb, n.BucketCount)
	}
	if n.Columns != nil && len(n.Columns.Items) > 0 {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.IncludeCols != nil && len(n.IncludeCols.Items) > 0 {
		sb.WriteString(" :includeCols ")
		writeNode(sb, n.IncludeCols)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCreateSequenceStmt(sb *strings.Builder, n *CreateSequenceStmt) {
	sb.WriteString("{CREATESEQUENCE")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Start != nil {
		sb.WriteString(" :start ")
		writeNode(sb, n.Start)
	}
	if n.Increment != nil {
		sb.WriteString(" :increment ")
		writeNode(sb, n.Increment)
	}
	if n.MinValue != nil {
		sb.WriteString(" :minValue ")
		writeNode(sb, n.MinValue)
	}
	if n.NoMinVal {
		sb.WriteString(" :noMinVal true")
	}
	if n.MaxValue != nil {
		sb.WriteString(" :maxValue ")
		writeNode(sb, n.MaxValue)
	}
	if n.NoMaxVal {
		sb.WriteString(" :noMaxVal true")
	}
	if n.Cycle != nil {
		fmt.Fprintf(sb, " :cycle %t", *n.Cycle)
	}
	if n.Cache != nil {
		sb.WriteString(" :cache ")
		writeNode(sb, n.Cache)
	}
	if n.NoCache {
		sb.WriteString(" :noCache true")
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeAlterSequenceStmt(sb *strings.Builder, n *AlterSequenceStmt) {
	sb.WriteString("{ALTERSEQUENCE")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Restart {
		sb.WriteString(" :restart true")
	}
	if n.RestartWith != nil {
		sb.WriteString(" :restartWith ")
		writeNode(sb, n.RestartWith)
	}
	if n.Increment != nil {
		sb.WriteString(" :increment ")
		writeNode(sb, n.Increment)
	}
	if n.MinValue != nil {
		sb.WriteString(" :minValue ")
		writeNode(sb, n.MinValue)
	}
	if n.NoMinVal {
		sb.WriteString(" :noMinVal true")
	}
	if n.MaxValue != nil {
		sb.WriteString(" :maxValue ")
		writeNode(sb, n.MaxValue)
	}
	if n.NoMaxVal {
		sb.WriteString(" :noMaxVal true")
	}
	if n.Cycle != nil {
		fmt.Fprintf(sb, " :cycle %t", *n.Cycle)
	}
	if n.Cache != nil {
		sb.WriteString(" :cache ")
		writeNode(sb, n.Cache)
	}
	if n.NoCache {
		sb.WriteString(" :noCache true")
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCreateSynonymStmt(sb *strings.Builder, n *CreateSynonymStmt) {
	sb.WriteString("{CREATESYNONYM")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Target != nil {
		sb.WriteString(" :target ")
		writeNode(sb, n.Target)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeGrantStmt(sb *strings.Builder, n *GrantStmt) {
	sb.WriteString("{GRANT")
	sb.WriteString(fmt.Sprintf(" :stmtType %d", n.StmtType))
	if n.GrantOptionFor {
		sb.WriteString(" :grantOptionFor true")
	}
	if n.Privileges != nil {
		sb.WriteString(" :privileges ")
		writeNode(sb, n.Privileges)
	}
	if n.OnType != "" {
		sb.WriteString(fmt.Sprintf(" :onType \"%s\"", escapeString(n.OnType)))
	}
	if n.OnName != nil {
		sb.WriteString(" :onName ")
		writeNode(sb, n.OnName)
	}
	if n.Principals != nil {
		sb.WriteString(" :principals ")
		writeNode(sb, n.Principals)
	}
	if n.WithGrant {
		sb.WriteString(" :withGrant true")
	}
	if n.AsPrincipal != "" {
		fmt.Fprintf(sb, " :asPrincipal \"%s\"", escapeString(n.AsPrincipal))
	}
	if n.CascadeOpt {
		sb.WriteString(" :cascade true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeBinaryExpr(sb *strings.Builder, n *BinaryExpr) {
	sb.WriteString("{BINEXPR")
	sb.WriteString(fmt.Sprintf(" :op %d", n.Op))
	if n.Left != nil {
		sb.WriteString(" :left ")
		writeNode(sb, n.Left)
	}
	if n.Right != nil {
		sb.WriteString(" :right ")
		writeNode(sb, n.Right)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeUnaryExpr(sb *strings.Builder, n *UnaryExpr) {
	sb.WriteString("{UNARYEXPR")
	sb.WriteString(fmt.Sprintf(" :op %d", n.Op))
	if n.Operand != nil {
		sb.WriteString(" :operand ")
		writeNode(sb, n.Operand)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeFuncCallExpr(sb *strings.Builder, n *FuncCallExpr) {
	sb.WriteString("{FUNCCALL")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	if n.Star {
		sb.WriteString(" :star true")
	}
	if n.Distinct {
		sb.WriteString(" :distinct true")
	}
	if n.TrimOption != "" {
		sb.WriteString(fmt.Sprintf(" :trimOption \"%s\"", escapeString(n.TrimOption)))
	}
	if n.NullTreatment != "" {
		sb.WriteString(fmt.Sprintf(" :nullTreatment \"%s\"", escapeString(n.NullTreatment)))
	}
	if n.JsonNullClause != "" {
		sb.WriteString(fmt.Sprintf(" :jsonNullClause \"%s\"", escapeString(n.JsonNullClause)))
	}
	if n.ReturnType != nil {
		sb.WriteString(" :returnType ")
		writeNode(sb, n.ReturnType)
	}
	if n.WithArrayWrapper {
		sb.WriteString(" :withArrayWrapper true")
	}
	if n.Over != nil {
		sb.WriteString(" :over ")
		writeNode(sb, n.Over)
	}
	if n.Within != nil {
		sb.WriteString(" :within ")
		writeNode(sb, n.Within)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCaseExpr(sb *strings.Builder, n *CaseExpr) {
	sb.WriteString("{CASE")
	if n.Arg != nil {
		sb.WriteString(" :arg ")
		writeNode(sb, n.Arg)
	}
	if n.WhenList != nil {
		sb.WriteString(" :whenList ")
		writeNode(sb, n.WhenList)
	}
	if n.ElseExpr != nil {
		sb.WriteString(" :else ")
		writeNode(sb, n.ElseExpr)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCaseWhen(sb *strings.Builder, n *CaseWhen) {
	sb.WriteString("{WHEN")
	if n.Condition != nil {
		sb.WriteString(" :condition ")
		writeNode(sb, n.Condition)
	}
	if n.Result != nil {
		sb.WriteString(" :result ")
		writeNode(sb, n.Result)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeBetweenExpr(sb *strings.Builder, n *BetweenExpr) {
	sb.WriteString("{BETWEEN")
	sb.WriteString(fmt.Sprintf(" :not %t", n.Not))
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.Low != nil {
		sb.WriteString(" :low ")
		writeNode(sb, n.Low)
	}
	if n.High != nil {
		sb.WriteString(" :high ")
		writeNode(sb, n.High)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeInExpr(sb *strings.Builder, n *InExpr) {
	sb.WriteString("{IN")
	sb.WriteString(fmt.Sprintf(" :not %t", n.Not))
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.List != nil {
		sb.WriteString(" :list ")
		writeNode(sb, n.List)
	}
	if n.Subquery != nil {
		sb.WriteString(" :subquery ")
		writeNode(sb, n.Subquery)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeLikeExpr(sb *strings.Builder, n *LikeExpr) {
	sb.WriteString("{LIKE")
	sb.WriteString(fmt.Sprintf(" :not %t", n.Not))
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.Pattern != nil {
		sb.WriteString(" :pattern ")
		writeNode(sb, n.Pattern)
	}
	if n.Escape != nil {
		sb.WriteString(" :escape ")
		writeNode(sb, n.Escape)
	}
	if n.EscapeBraced {
		sb.WriteString(" :escapeBraced true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeOdbcFunctionCallExpr(sb *strings.Builder, n *OdbcFunctionCallExpr) {
	sb.WriteString("{ODBCFN")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	if n.Convert != "" {
		sb.WriteString(fmt.Sprintf(" :convert \"%s\"", escapeString(n.Convert)))
	}
	if n.Extract != "" {
		sb.WriteString(fmt.Sprintf(" :extract \"%s\"", escapeString(n.Extract)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeOdbcLiteralExpr(sb *strings.Builder, n *OdbcLiteralExpr) {
	sb.WriteString("{ODBCLIT")
	sb.WriteString(fmt.Sprintf(" :kind \"%s\"", escapeString(n.Kind)))
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeGraphMatchPredicate(sb *strings.Builder, n *GraphMatchPredicate) {
	sb.WriteString("{GRAPHMATCH")
	if n.Expression != nil {
		sb.WriteString(" :expression ")
		writeNode(sb, n.Expression)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeGraphMatchNodeExpr(sb *strings.Builder, n *GraphMatchNodeExpr) {
	sb.WriteString("{GRAPHNODE")
	sb.WriteString(fmt.Sprintf(" :node \"%s\"", escapeString(n.Node)))
	sb.WriteString(fmt.Sprintf(" :lastNode %t", n.UsesLastNode))
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeGraphMatchCompositeExpr(sb *strings.Builder, n *GraphMatchCompositeExpr) {
	sb.WriteString("{GRAPHSTEP")
	if n.Left != nil {
		sb.WriteString(" :left ")
		writeNode(sb, n.Left)
	}
	sb.WriteString(fmt.Sprintf(" :edge \"%s\"", escapeString(n.Edge)))
	if n.Right != nil {
		sb.WriteString(" :right ")
		writeNode(sb, n.Right)
	}
	sb.WriteString(fmt.Sprintf(" :arrowOnRight %t", n.ArrowOnRight))
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeGraphMatchLastNodePredicate(sb *strings.Builder, n *GraphMatchLastNodePredicate) {
	sb.WriteString("{GRAPHLASTNODE")
	if n.Left != nil {
		sb.WriteString(" :left ")
		writeNode(sb, n.Left)
	}
	if n.Right != nil {
		sb.WriteString(" :right ")
		writeNode(sb, n.Right)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeGraphMatchRecursivePredicate(sb *strings.Builder, n *GraphMatchRecursivePredicate) {
	sb.WriteString("{GRAPHSHORTESTPATH")
	if n.Expression != nil {
		sb.WriteString(" :expression ")
		writeNode(sb, n.Expression)
	}
	if n.Outer != nil {
		sb.WriteString(" :outer ")
		writeNode(sb, n.Outer)
	}
	sb.WriteString(fmt.Sprintf(" :anchorOnLeft %t", n.AnchorOnLeft))
	sb.WriteString(fmt.Sprintf(" :plus %t", n.IsPlusSign))
	if n.Lower != nil {
		sb.WriteString(" :lower ")
		writeNode(sb, n.Lower)
	}
	if n.Upper != nil {
		sb.WriteString(" :upper ")
		writeNode(sb, n.Upper)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeIsExpr(sb *strings.Builder, n *IsExpr) {
	sb.WriteString("{IS")
	sb.WriteString(fmt.Sprintf(" :testType %d", n.TestType))
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeExistsExpr(sb *strings.Builder, n *ExistsExpr) {
	sb.WriteString("{EXISTS")
	if n.Subquery != nil {
		sb.WriteString(" :subquery ")
		writeNode(sb, n.Subquery)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCastExpr(sb *strings.Builder, n *CastExpr) {
	sb.WriteString("{CAST")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeConvertExpr(sb *strings.Builder, n *ConvertExpr) {
	sb.WriteString("{CONVERT")
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.Style != nil {
		sb.WriteString(" :style ")
		writeNode(sb, n.Style)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTryCastExpr(sb *strings.Builder, n *TryCastExpr) {
	sb.WriteString("{TRY_CAST")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTryConvertExpr(sb *strings.Builder, n *TryConvertExpr) {
	sb.WriteString("{TRY_CONVERT")
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.Style != nil {
		sb.WriteString(" :style ")
		writeNode(sb, n.Style)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCoalesceExpr(sb *strings.Builder, n *CoalesceExpr) {
	sb.WriteString("{COALESCE")
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeNullifExpr(sb *strings.Builder, n *NullifExpr) {
	sb.WriteString("{NULLIF")
	if n.Left != nil {
		sb.WriteString(" :left ")
		writeNode(sb, n.Left)
	}
	if n.Right != nil {
		sb.WriteString(" :right ")
		writeNode(sb, n.Right)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeIifExpr(sb *strings.Builder, n *IifExpr) {
	sb.WriteString("{IIF")
	if n.Condition != nil {
		sb.WriteString(" :condition ")
		writeNode(sb, n.Condition)
	}
	if n.TrueVal != nil {
		sb.WriteString(" :trueVal ")
		writeNode(sb, n.TrueVal)
	}
	if n.FalseVal != nil {
		sb.WriteString(" :falseVal ")
		writeNode(sb, n.FalseVal)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeDatePart(sb *strings.Builder, n *DatePart) {
	sb.WriteString("{DATEPART")
	if n.Name != "" {
		sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeNextValueForExpr(sb *strings.Builder, n *NextValueForExpr) {
	sb.WriteString("{NEXTVALUEFOR")
	if n.Sequence != nil {
		sb.WriteString(" :sequence ")
		writeNode(sb, n.Sequence)
	}
	if n.Over != nil {
		sb.WriteString(" :over ")
		writeNode(sb, n.Over)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeParseExpr(sb *strings.Builder, n *ParseExpr) {
	sb.WriteString("{PARSE")
	if n.Try {
		sb.WriteString(" :try true")
	}
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Culture != nil {
		sb.WriteString(" :culture ")
		writeNode(sb, n.Culture)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeJsonKeyValueExpr(sb *strings.Builder, n *JsonKeyValueExpr) {
	sb.WriteString("{JSONKEYVALUE")
	if n.Key != nil {
		sb.WriteString(" :key ")
		writeNode(sb, n.Key)
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeColumnRef(sb *strings.Builder, n *ColumnRef) {
	sb.WriteString("{COLREF")
	if n.Server != "" {
		sb.WriteString(fmt.Sprintf(" :server \"%s\"", escapeString(n.Server)))
	}
	if n.Database != "" {
		sb.WriteString(fmt.Sprintf(" :database \"%s\"", escapeString(n.Database)))
	}
	if n.Schema != "" {
		sb.WriteString(fmt.Sprintf(" :schema \"%s\"", escapeString(n.Schema)))
	}
	if n.Table != "" {
		sb.WriteString(fmt.Sprintf(" :table \"%s\"", escapeString(n.Table)))
	}
	if n.Column != "" {
		sb.WriteString(fmt.Sprintf(" :column \"%s\"", escapeString(n.Column)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeStarExpr(sb *strings.Builder, n *StarExpr) {
	sb.WriteString("{STAR")
	if n.Qualifier != "" {
		sb.WriteString(fmt.Sprintf(" :qualifier \"%s\"", escapeString(n.Qualifier)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeLiteral(sb *strings.Builder, n *Literal) {
	sb.WriteString("{LITERAL")
	sb.WriteString(fmt.Sprintf(" :type %d", n.Type))
	switch n.Type {
	case LitString:
		sb.WriteString(fmt.Sprintf(" :str \"%s\"", escapeString(n.Str)))
		if n.IsNChar {
			sb.WriteString(" :nchar true")
		}
	case LitInteger:
		sb.WriteString(fmt.Sprintf(" :ival %d", n.Ival))
	case LitFloat:
		sb.WriteString(fmt.Sprintf(" :str \"%s\"", n.Str))
	case LitNull:
		sb.WriteString(" :null true")
	case LitDefault:
		sb.WriteString(" :default true")
	case LitMoney:
		sb.WriteString(fmt.Sprintf(" :str \"%s\"", n.Str))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeSubqueryExpr(sb *strings.Builder, n *SubqueryExpr) {
	sb.WriteString("{SUBQUERY")
	if n.Query != nil {
		sb.WriteString(" :query ")
		writeNode(sb, n.Query)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeSubqueryComparisonExpr(sb *strings.Builder, n *SubqueryComparisonExpr) {
	sb.WriteString("{SUBQUERY_COMPARISON")
	if n.Left != nil {
		sb.WriteString(" :left ")
		writeNode(sb, n.Left)
	}
	fmt.Fprintf(sb, " :op %d", n.Op)
	fmt.Fprintf(sb, " :quantifier \"%s\"", escapeString(n.Quantifier))
	if n.Distinct != DistinctNone {
		fmt.Fprintf(sb, " :distinct %d", n.Distinct)
	}
	if n.Subquery != nil {
		sb.WriteString(" :subquery ")
		writeNode(sb, n.Subquery)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCollateExpr(sb *strings.Builder, n *CollateExpr) {
	sb.WriteString("{COLLATE_EXPR")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.Collation != "" {
		sb.WriteString(fmt.Sprintf(" :collation \"%s\"", escapeString(n.Collation)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeAtTimeZoneExpr(sb *strings.Builder, n *AtTimeZoneExpr) {
	sb.WriteString("{AT_TIME_ZONE")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.TimeZone != nil {
		sb.WriteString(" :timezone ")
		writeNode(sb, n.TimeZone)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeParenExpr(sb *strings.Builder, n *ParenExpr) {
	sb.WriteString("{PAREN")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTableRef(sb *strings.Builder, n *TableRef) {
	sb.WriteString("{TABLEREF")
	if n.Server != "" {
		sb.WriteString(fmt.Sprintf(" :server \"%s\"", escapeString(n.Server)))
	}
	if n.Database != "" {
		sb.WriteString(fmt.Sprintf(" :database \"%s\"", escapeString(n.Database)))
	}
	if n.Schema != "" {
		sb.WriteString(fmt.Sprintf(" :schema \"%s\"", escapeString(n.Schema)))
	}
	if n.Object != "" {
		sb.WriteString(fmt.Sprintf(" :object \"%s\"", escapeString(n.Object)))
	}
	if n.Alias != "" {
		sb.WriteString(fmt.Sprintf(" :alias \"%s\"", escapeString(n.Alias)))
	}
	if n.Hints != nil {
		sb.WriteString(" :hints ")
		writeNode(sb, n.Hints)
	}
	if n.Temporal != nil {
		sb.WriteString(" :temporal ")
		writeNode(sb, n.Temporal)
	}
	if n.ForPath {
		sb.WriteString(" :forPath true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTemporalClause(sb *strings.Builder, n *TemporalClause) {
	sb.WriteString("{FORSYSTEMTIME")
	fmt.Fprintf(sb, " :kind \"%s\"", escapeString(n.Kind))
	if n.Start != nil {
		sb.WriteString(" :start ")
		writeNode(sb, n.Start)
	}
	if n.End != nil {
		sb.WriteString(" :end ")
		writeNode(sb, n.End)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeDataType(sb *strings.Builder, n *DataType) {
	sb.WriteString("{DATATYPE")
	if n.Schema != "" {
		sb.WriteString(fmt.Sprintf(" :schema \"%s\"", escapeString(n.Schema)))
	}
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Length != nil {
		sb.WriteString(" :length ")
		writeNode(sb, n.Length)
	}
	if n.MaxLength {
		sb.WriteString(" :max true")
	}
	if n.Precision != nil {
		sb.WriteString(" :precision ")
		writeNode(sb, n.Precision)
	}
	if n.Scale != nil {
		sb.WriteString(" :scale ")
		writeNode(sb, n.Scale)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeJoinClause(sb *strings.Builder, n *JoinClause) {
	sb.WriteString("{JOIN")
	sb.WriteString(fmt.Sprintf(" :type %d", n.Type))
	if n.Hint != "" {
		sb.WriteString(" :hint ")
		sb.WriteString(n.Hint)
	}
	if n.Left != nil {
		sb.WriteString(" :left ")
		writeNode(sb, n.Left)
	}
	if n.Right != nil {
		sb.WriteString(" :right ")
		writeNode(sb, n.Right)
	}
	if n.Condition != nil {
		sb.WriteString(" :on ")
		writeNode(sb, n.Condition)
	}
	if n.Using != nil {
		sb.WriteString(" :using ")
		writeNode(sb, n.Using)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeAliasedTableRef(sb *strings.Builder, n *AliasedTableRef) {
	sb.WriteString("{ALIASEDTABLE")
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Alias != "" {
		sb.WriteString(fmt.Sprintf(" :alias \"%s\"", escapeString(n.Alias)))
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.WithTable != nil {
		sb.WriteString(" :withTable ")
		writeNode(sb, n.WithTable)
	}
	if n.TableSample != nil {
		sb.WriteString(" :tablesample ")
		writeNode(sb, n.TableSample)
	}
	if n.Hints != nil {
		sb.WriteString(" :hints ")
		writeNode(sb, n.Hints)
	}
	if n.ForPath {
		sb.WriteString(" :forPath true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeAdHocTableRef(sb *strings.Builder, n *AdHocTableRef) {
	sb.WriteString("{ADHOCTABLE")
	if n.DataSource != nil {
		sb.WriteString(" :dataSource ")
		writeNode(sb, n.DataSource)
	}
	if n.Object != nil {
		sb.WriteString(" :object ")
		writeNode(sb, n.Object)
	}
	if n.Alias != "" {
		fmt.Fprintf(sb, " :alias \"%s\"", escapeString(n.Alias))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeTableHint(sb *strings.Builder, n *TableHint) {
	sb.WriteString("{TABLEHINT")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.IndexValues != nil {
		sb.WriteString(" :indexValues ")
		writeNode(sb, n.IndexValues)
	}
	if n.ForceSeekColumns != nil {
		sb.WriteString(" :forceSeekColumns ")
		writeNode(sb, n.ForceSeekColumns)
	}
	if n.IntValue != nil {
		sb.WriteString(" :intValue ")
		writeNode(sb, n.IntValue)
	}
	if n.OldForceIndex {
		sb.WriteString(" :oldForceIndex true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeOverClause(sb *strings.Builder, n *OverClause) {
	sb.WriteString("{OVER")
	if n.PartitionBy != nil {
		sb.WriteString(" :partitionBy ")
		writeNode(sb, n.PartitionBy)
	}
	if n.OrderBy != nil {
		sb.WriteString(" :orderBy ")
		writeNode(sb, n.OrderBy)
	}
	if n.WindowFrame != nil {
		sb.WriteString(" :windowFrame ")
		writeNode(sb, n.WindowFrame)
	}
	if n.WindowName != "" {
		sb.WriteString(fmt.Sprintf(" :windowName \"%s\"", escapeString(n.WindowName)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeWindowDef(sb *strings.Builder, n *WindowDef) {
	sb.WriteString("{WINDOWDEF")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.RefName != "" {
		sb.WriteString(fmt.Sprintf(" :refName \"%s\"", escapeString(n.RefName)))
	}
	if n.PartitionBy != nil {
		sb.WriteString(" :partitionBy ")
		writeNode(sb, n.PartitionBy)
	}
	if n.OrderBy != nil {
		sb.WriteString(" :orderBy ")
		writeNode(sb, n.OrderBy)
	}
	if n.Frame != nil {
		sb.WriteString(" :frame ")
		writeNode(sb, n.Frame)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeXmlNamespaceDecl(sb *strings.Builder, n *XmlNamespaceDecl) {
	sb.WriteString("{XMLNS")
	if n.IsDefault {
		sb.WriteString(" :default true")
	}
	sb.WriteString(fmt.Sprintf(" :uri \"%s\"", escapeString(n.URI)))
	if n.Prefix != "" {
		sb.WriteString(fmt.Sprintf(" :prefix \"%s\"", escapeString(n.Prefix)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeOrderByItem(sb *strings.Builder, n *OrderByItem) {
	sb.WriteString("{ORDERBY")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.SortDir != SortDefault {
		sb.WriteString(fmt.Sprintf(" :dir %d", n.SortDir))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeResTarget(sb *strings.Builder, n *ResTarget) {
	sb.WriteString("{RESTARGET")
	if n.Name != "" {
		sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	}
	if n.Val != nil {
		sb.WriteString(" :val ")
		writeNode(sb, n.Val)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeSetExpr(sb *strings.Builder, n *SetExpr) {
	sb.WriteString("{SETEXPR")
	if n.Column != nil {
		sb.WriteString(" :column ")
		writeNode(sb, n.Column)
	}
	if n.Variable != "" {
		sb.WriteString(fmt.Sprintf(" :variable \"%s\"", escapeString(n.Variable)))
	}
	if n.VarColumn != nil {
		sb.WriteString(" :varColumn ")
		writeNode(sb, n.VarColumn)
	}
	if n.Operator != "" && n.Operator != "=" {
		sb.WriteString(fmt.Sprintf(" :operator \"%s\"", n.Operator))
	}
	if n.WriteMethod {
		sb.WriteString(" :writeMethod true")
	}
	if n.Mutator {
		sb.WriteString(" :mutator true")
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeValuesClause(sb *strings.Builder, n *ValuesClause) {
	sb.WriteString("{VALUES")
	if n.Rows != nil {
		sb.WriteString(" :rows ")
		writeNode(sb, n.Rows)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTopClause(sb *strings.Builder, n *TopClause) {
	sb.WriteString("{TOP")
	if n.Count != nil {
		sb.WriteString(" :count ")
		writeNode(sb, n.Count)
	}
	if n.Percent {
		sb.WriteString(" :percent true")
	}
	if n.WithTies {
		sb.WriteString(" :withTies true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeWithClause(sb *strings.Builder, n *WithClause) {
	sb.WriteString("{WITH")
	if n.XmlNamespaces != nil {
		sb.WriteString(" :xmlNamespaces ")
		writeNode(sb, n.XmlNamespaces)
	}
	if n.CTContext != nil {
		sb.WriteString(" :ctContext ")
		writeNode(sb, n.CTContext)
	}
	if n.CTEs != nil {
		sb.WriteString(" :ctes ")
		writeNode(sb, n.CTEs)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCommonTableExpr(sb *strings.Builder, n *CommonTableExpr) {
	sb.WriteString("{CTE")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Query != nil {
		sb.WriteString(" :query ")
		writeNode(sb, n.Query)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCurrentOfExpr(sb *strings.Builder, n *CurrentOfExpr) {
	sb.WriteString("{CURRENTOF")
	sb.WriteString(fmt.Sprintf(" :cursor \"%s\"", escapeString(n.CursorName)))
	if n.Global {
		sb.WriteString(" :global true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d}", n.Loc.Start, n.Loc.End))
}

func writeOutputClause(sb *strings.Builder, n *OutputClause) {
	sb.WriteString("{OUTPUT")
	if n.Targets != nil {
		sb.WriteString(" :targets ")
		writeNode(sb, n.Targets)
	}
	if n.IntoTable != nil {
		sb.WriteString(" :intoTable ")
		writeNode(sb, n.IntoTable)
	}
	if n.IntoCols != nil {
		sb.WriteString(" :intoCols ")
		writeNode(sb, n.IntoCols)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeRowsetColumnDef(sb *strings.Builder, n *RowsetColumnDef) {
	sb.WriteString("{ROWSETCOLUMNDEF")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Collation != "" {
		sb.WriteString(fmt.Sprintf(" :collation \"%s\"", escapeString(n.Collation)))
	}
	if n.Path != nil {
		sb.WriteString(" :path ")
		writeNode(sb, n.Path)
	}
	if n.PathVar != nil {
		sb.WriteString(" :pathVar ")
		writeNode(sb, n.PathVar)
	}
	if n.AsJSON {
		sb.WriteString(" :asJSON true")
	}
	if n.Nullable != nil {
		sb.WriteString(" :nullable ")
		writeNode(sb, n.Nullable)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeColumnDef(sb *strings.Builder, n *ColumnDef) {
	sb.WriteString("{COLUMNDEF")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Identity != nil {
		sb.WriteString(" :identity ")
		writeNode(sb, n.Identity)
	}
	if n.Computed != nil {
		sb.WriteString(" :computed ")
		writeNode(sb, n.Computed)
	}
	if n.DefaultExpr != nil {
		sb.WriteString(" :default ")
		writeNode(sb, n.DefaultExpr)
	}
	if n.Collation != "" {
		sb.WriteString(fmt.Sprintf(" :collation \"%s\"", escapeString(n.Collation)))
	}
	if n.Constraints != nil {
		sb.WriteString(" :constraints ")
		writeNode(sb, n.Constraints)
	}
	if n.Nullable != nil {
		sb.WriteString(" :nullable ")
		writeNode(sb, n.Nullable)
	}
	if n.Indexes != nil {
		sb.WriteString(" :indexes ")
		writeNode(sb, n.Indexes)
	}
	if n.Sparse {
		sb.WriteString(" :sparse true")
	}
	if n.Filestream {
		sb.WriteString(" :filestream true")
	}
	if n.Rowguidcol {
		sb.WriteString(" :rowguidcol true")
	}
	if n.Hidden {
		sb.WriteString(" :hidden true")
	}
	if n.IsColumnSet {
		sb.WriteString(" :isColumnSet true")
	}
	if n.MaskFunction != "" {
		sb.WriteString(fmt.Sprintf(" :maskFunction \"%s\"", escapeString(n.MaskFunction)))
	}
	if n.EncryptedWith != nil {
		sb.WriteString(" :encryptedWith ")
		writeNode(sb, n.EncryptedWith)
	}
	if n.GeneratedAlways != nil {
		sb.WriteString(" :generatedAlways ")
		writeNode(sb, n.GeneratedAlways)
	}
	if n.NotForReplication {
		sb.WriteString(" :notForReplication true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeEncryptedWithSpec(sb *strings.Builder, n *EncryptedWithSpec) {
	sb.WriteString("{ENCRYPTEDWITH")
	sb.WriteString(fmt.Sprintf(" :key \"%s\"", escapeString(n.ColumnEncryptionKey)))
	sb.WriteString(fmt.Sprintf(" :type \"%s\"", escapeString(n.EncryptionType)))
	sb.WriteString(fmt.Sprintf(" :algorithm \"%s\"", escapeString(n.Algorithm)))
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeGeneratedAlwaysSpec(sb *strings.Builder, n *GeneratedAlwaysSpec) {
	sb.WriteString("{GENERATEDALWAYS")
	sb.WriteString(fmt.Sprintf(" :kind \"%s\"", escapeString(n.Kind)))
	sb.WriteString(fmt.Sprintf(" :startEnd \"%s\"", escapeString(n.StartEnd)))
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeTableOption(sb *strings.Builder, n *TableOption) {
	sb.WriteString("{TABLEOPTION")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Value != "" {
		sb.WriteString(fmt.Sprintf(" :value \"%s\"", escapeString(n.Value)))
	}
	if n.HistorySchema != "" {
		sb.WriteString(fmt.Sprintf(" :historySchema \"%s\"", escapeString(n.HistorySchema)))
	}
	if n.HistoryTable != "" {
		sb.WriteString(fmt.Sprintf(" :historyTable \"%s\"", escapeString(n.HistoryTable)))
	}
	if n.DataConsistencyCheck != "" {
		sb.WriteString(fmt.Sprintf(" :dataConsistencyCheck \"%s\"", escapeString(n.DataConsistencyCheck)))
	}
	if n.HistoryRetentionPeriod != "" {
		sb.WriteString(fmt.Sprintf(" :historyRetention \"%s\"", escapeString(n.HistoryRetentionPeriod)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeConstraintDef(sb *strings.Builder, n *ConstraintDef) {
	sb.WriteString("{CONSTRAINT")
	sb.WriteString(fmt.Sprintf(" :type %d", n.Type))
	if n.Name != "" {
		sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.RefTable != nil {
		sb.WriteString(" :refTable ")
		writeNode(sb, n.RefTable)
	}
	if n.RefColumns != nil {
		sb.WriteString(" :refColumns ")
		writeNode(sb, n.RefColumns)
	}
	if n.OnDelete != RefActNone {
		sb.WriteString(fmt.Sprintf(" :onDelete %d", n.OnDelete))
	}
	if n.OnUpdate != RefActNone {
		sb.WriteString(fmt.Sprintf(" :onUpdate %d", n.OnUpdate))
	}
	if n.Clustered != nil {
		sb.WriteString(fmt.Sprintf(" :clustered %t", *n.Clustered))
	}
	if n.NotForReplication {
		sb.WriteString(" :notForReplication true")
	}
	if n.IndexOptions != nil {
		sb.WriteString(" :indexOptions ")
		writeNode(sb, n.IndexOptions)
	}
	if n.Fillfactor != 0 {
		sb.WriteString(fmt.Sprintf(" :fillfactor %d", n.Fillfactor))
	}
	if n.OnFilegroup != "" {
		sb.WriteString(fmt.Sprintf(" :onFilegroup \"%s\"", escapeString(n.OnFilegroup)))
	}
	if n.EdgeConnections != nil {
		sb.WriteString(" :edgeConnections ")
		writeNode(sb, n.EdgeConnections)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeEdgeConnectionDef(sb *strings.Builder, n *EdgeConnectionDef) {
	sb.WriteString("{EDGECONN")
	if n.FromTable != nil {
		sb.WriteString(" :from ")
		writeNode(sb, n.FromTable)
	}
	if n.ToTable != nil {
		sb.WriteString(" :to ")
		writeNode(sb, n.ToTable)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeMergeWhenClause(sb *strings.Builder, n *MergeWhenClause) {
	sb.WriteString("{MERGEWHEN")
	sb.WriteString(fmt.Sprintf(" :matched %t", n.Matched))
	sb.WriteString(fmt.Sprintf(" :byTarget %t", n.ByTarget))
	if n.Condition != nil {
		sb.WriteString(" :condition ")
		writeNode(sb, n.Condition)
	}
	if n.Action != nil {
		sb.WriteString(" :action ")
		writeNode(sb, n.Action)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeIndexColumn(sb *strings.Builder, n *IndexColumn) {
	sb.WriteString("{INDEXCOL")
	if n.Name != "" {
		sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	}
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.SortDir != SortDefault {
		sb.WriteString(fmt.Sprintf(" :dir %d", n.SortDir))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeParamDef(sb *strings.Builder, n *ParamDef) {
	sb.WriteString("{PARAM")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Varying {
		sb.WriteString(" :varying true")
	}
	if n.Null {
		sb.WriteString(" :null true")
	}
	if n.NotNull {
		sb.WriteString(" :notNull true")
	}
	if n.Default != nil {
		sb.WriteString(" :default ")
		writeNode(sb, n.Default)
	}
	if n.Output {
		sb.WriteString(" :output true")
	}
	if n.ReadOnly {
		sb.WriteString(" :readOnly true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeVariableDecl(sb *strings.Builder, n *VariableDecl) {
	sb.WriteString("{VARDECL")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Default != nil {
		sb.WriteString(" :default ")
		writeNode(sb, n.Default)
	}
	if n.IsTable {
		sb.WriteString(" :isTable true")
	}
	if n.TableDef != nil {
		sb.WriteString(" :tableDef ")
		writeNode(sb, n.TableDef)
	}
	if n.IsCursor {
		sb.WriteString(" :isCursor true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeSelectAssign(sb *strings.Builder, n *SelectAssign) {
	sb.WriteString("{SELECTASSIGN")
	sb.WriteString(fmt.Sprintf(" :variable \"%s\"", escapeString(n.Variable)))
	if n.Operator != "" {
		sb.WriteString(fmt.Sprintf(" :operator \"%s\"", n.Operator))
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeMethodCallExpr(sb *strings.Builder, n *MethodCallExpr) {
	sb.WriteString("{METHODCALL")
	if n.Type != nil {
		sb.WriteString(" :type ")
		writeNode(sb, n.Type)
	}
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	sb.WriteString(fmt.Sprintf(" :method \"%s\"", escapeString(n.Method)))
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeFetchClause(sb *strings.Builder, n *FetchClause) {
	sb.WriteString("{FETCH")
	if n.Count != nil {
		sb.WriteString(" :count ")
		writeNode(sb, n.Count)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeForClause(sb *strings.Builder, n *ForClause) {
	sb.WriteString("{FOR")
	sb.WriteString(fmt.Sprintf(" :mode %d", n.Mode))
	if n.SubMode != "" {
		sb.WriteString(fmt.Sprintf(" :subMode \"%s\"", escapeString(n.SubMode)))
	}
	if n.ElementName != "" {
		sb.WriteString(fmt.Sprintf(" :elementName \"%s\"", escapeString(n.ElementName)))
	}
	if n.BinaryBase64 {
		sb.WriteString(" :binaryBase64 true")
	}
	if n.Type {
		sb.WriteString(" :type true")
	}
	if n.Root {
		sb.WriteString(" :root true")
		if n.RootName != "" {
			sb.WriteString(fmt.Sprintf(" :rootName \"%s\"", escapeString(n.RootName)))
		}
	}
	if n.Elements {
		sb.WriteString(" :elements true")
		if n.ElementsMode != "" {
			sb.WriteString(fmt.Sprintf(" :elementsMode \"%s\"", escapeString(n.ElementsMode)))
		}
	}
	if n.XmlData {
		sb.WriteString(" :xmlData true")
	}
	if n.XmlSchema {
		sb.WriteString(" :xmlSchema true")
		if n.XmlSchemaURI != "" {
			sb.WriteString(fmt.Sprintf(" :xmlSchemaURI \"%s\"", escapeString(n.XmlSchemaURI)))
		}
	}
	if n.IncludeNullValues {
		sb.WriteString(" :includeNullValues true")
	}
	if n.WithoutArrayWrapper {
		sb.WriteString(" :withoutArrayWrapper true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeNullableSpec(sb *strings.Builder, n *NullableSpec) {
	sb.WriteString("{NULLABLE")
	sb.WriteString(fmt.Sprintf(" :notNull %t", n.NotNull))
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeIdentitySpec(sb *strings.Builder, n *IdentitySpec) {
	sb.WriteString("{IDENTITY")
	sb.WriteString(fmt.Sprintf(" :seed %d", n.Seed))
	sb.WriteString(fmt.Sprintf(" :increment %d", n.Increment))
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeComputedColumnDef(sb *strings.Builder, n *ComputedColumnDef) {
	sb.WriteString("{COMPUTED")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.Persisted {
		sb.WriteString(" :persisted true")
	}
	if n.NotNull {
		sb.WriteString(" :notNull true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeAlterTableAction(sb *strings.Builder, n *AlterTableAction) {
	sb.WriteString("{ALTERACTION")
	sb.WriteString(fmt.Sprintf(" :type %d", n.Type))
	if n.Column != nil {
		sb.WriteString(" :column ")
		writeNode(sb, n.Column)
	}
	if n.ColName != "" {
		sb.WriteString(fmt.Sprintf(" :colName \"%s\"", escapeString(n.ColName)))
	}
	if n.Constraint != nil {
		sb.WriteString(" :constraint ")
		writeNode(sb, n.Constraint)
	}
	if n.Index != nil {
		sb.WriteString(" :index ")
		writeNode(sb, n.Index)
	}
	if n.IndexName != "" {
		sb.WriteString(fmt.Sprintf(" :indexName \"%s\"", escapeString(n.IndexName)))
	}
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Collation != "" {
		sb.WriteString(fmt.Sprintf(" :collation \"%s\"", escapeString(n.Collation)))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.TargetName != nil {
		sb.WriteString(" :targetName ")
		writeNode(sb, n.TargetName)
	}
	if n.Names != nil {
		sb.WriteString(" :names ")
		writeNode(sb, n.Names)
	}
	if n.Partition != nil {
		sb.WriteString(" :partition ")
		writeNode(sb, n.Partition)
	}
	if n.TargetPart != nil {
		sb.WriteString(" :targetPart ")
		writeNode(sb, n.TargetPart)
	}
	if n.WithCheck != "" {
		sb.WriteString(fmt.Sprintf(" :withCheck \"%s\"", escapeString(n.WithCheck)))
	}
	if n.IfExists {
		sb.WriteString(" :ifExists true")
	}
	if n.All {
		sb.WriteString(" :all true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeAlterColumnOption(sb *strings.Builder, n *AlterColumnOption) {
	sb.WriteString("{ALTCOLOPT")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	fmt.Fprintf(sb, " :option \"%s\"", escapeString(n.Option))
	if n.MaskFunction != "" {
		fmt.Fprintf(sb, " :maskFunction \"%s\"", escapeString(n.MaskFunction))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeReturnsTableDef(sb *strings.Builder, n *ReturnsTableDef) {
	sb.WriteString("{RETURNSTABLE")
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Variable != "" {
		sb.WriteString(fmt.Sprintf(" :variable \"%s\"", escapeString(n.Variable)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeExecArg(sb *strings.Builder, n *ExecArg) {
	sb.WriteString("{EXECARG")
	if n.Name != "" {
		sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	if n.Output {
		sb.WriteString(" :output true")
	}
	if n.IsDefault {
		sb.WriteString(" :isDefault true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeMergeUpdateAction(sb *strings.Builder, n *MergeUpdateAction) {
	sb.WriteString("{MERGEUPDATE")
	if n.SetClause != nil {
		sb.WriteString(" :set ")
		writeNode(sb, n.SetClause)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeMergeDeleteAction(sb *strings.Builder, n *MergeDeleteAction) {
	sb.WriteString(fmt.Sprintf("{MERGEDELETE :loc %d %d}", n.Loc.Start, n.Loc.End))
}

func writeMergeInsertAction(sb *strings.Builder, n *MergeInsertAction) {
	sb.WriteString("{MERGEINSERT")
	if n.Cols != nil {
		sb.WriteString(" :cols ")
		writeNode(sb, n.Cols)
	}
	if n.Values != nil {
		sb.WriteString(" :values ")
		writeNode(sb, n.Values)
	}
	if n.DefaultValues {
		sb.WriteString(" :defaultValues true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeWindowFrame(sb *strings.Builder, n *WindowFrame) {
	sb.WriteString("{WINDOWFRAME")
	sb.WriteString(fmt.Sprintf(" :type %d", n.Type))
	if n.Start != nil {
		sb.WriteString(" :start ")
		writeNode(sb, n.Start)
	}
	if n.End != nil {
		sb.WriteString(" :end ")
		writeNode(sb, n.End)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeWindowBound(sb *strings.Builder, n *WindowBound) {
	sb.WriteString("{WINDOWBOUND")
	sb.WriteString(fmt.Sprintf(" :type %d", n.Type))
	if n.Offset != nil {
		sb.WriteString(" :offset ")
		writeNode(sb, n.Offset)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeDeclareCursorStmt(sb *strings.Builder, n *DeclareCursorStmt) {
	sb.WriteString("{DECLARECURSOR")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Insensitive {
		sb.WriteString(" :insensitive true")
	}
	if n.Scroll {
		sb.WriteString(" :scroll true")
	}
	if n.Scope != "" {
		sb.WriteString(fmt.Sprintf(" :scope \"%s\"", n.Scope))
	}
	if n.ForwardOnly {
		sb.WriteString(" :forwardOnly true")
	}
	if n.CursorType != "" {
		sb.WriteString(fmt.Sprintf(" :cursorType \"%s\"", n.CursorType))
	}
	if n.Concurrency != "" {
		sb.WriteString(fmt.Sprintf(" :concurrency \"%s\"", n.Concurrency))
	}
	if n.TypeWarning {
		sb.WriteString(" :typeWarning true")
	}
	if n.Query != nil {
		sb.WriteString(" :query ")
		writeNode(sb, n.Query)
	}
	if n.ForUpdate {
		sb.WriteString(" :forUpdate true")
	}
	if n.UpdateCols != nil {
		sb.WriteString(" :updateCols ")
		writeNode(sb, n.UpdateCols)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeOpenCursorStmt(sb *strings.Builder, n *OpenCursorStmt) {
	sb.WriteString("{OPENCURSOR")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Global {
		sb.WriteString(" :global true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeFetchCursorStmt(sb *strings.Builder, n *FetchCursorStmt) {
	sb.WriteString("{FETCHCURSOR")
	if n.Orientation != "" {
		sb.WriteString(fmt.Sprintf(" :orientation \"%s\"", n.Orientation))
	}
	if n.FetchOffset != nil {
		sb.WriteString(" :fetchOffset ")
		writeNode(sb, n.FetchOffset)
	}
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Global {
		sb.WriteString(" :global true")
	}
	if n.IntoVars != nil {
		sb.WriteString(" :into ")
		writeNode(sb, n.IntoVars)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCloseCursorStmt(sb *strings.Builder, n *CloseCursorStmt) {
	sb.WriteString("{CLOSECURSOR")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Global {
		sb.WriteString(" :global true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeDeallocateCursorStmt(sb *strings.Builder, n *DeallocateCursorStmt) {
	sb.WriteString("{DEALLOCATECURSOR")
	sb.WriteString(fmt.Sprintf(" :name \"%s\"", escapeString(n.Name)))
	if n.Global {
		sb.WriteString(" :global true")
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeAlterDatabaseStmt(sb *strings.Builder, n *AlterDatabaseStmt) {
	sb.WriteString("{ALTERDATABASE")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.SubAction != "" {
		fmt.Fprintf(sb, " :subAction \"%s\"", escapeString(n.SubAction))
	}
	if n.Options != nil && n.Options.Len() > 0 {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.FileSpecs != nil && n.FileSpecs.Len() > 0 {
		sb.WriteString(" :fileSpecs ")
		writeNode(sb, n.FileSpecs)
	}
	if n.TargetName != "" {
		fmt.Fprintf(sb, " :targetName \"%s\"", escapeString(n.TargetName))
	}
	if n.NewName != "" {
		fmt.Fprintf(sb, " :newName \"%s\"", escapeString(n.NewName))
	}
	if n.Termination != "" {
		fmt.Fprintf(sb, " :termination \"%s\"", escapeString(n.Termination))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeAlterIndexStmt(sb *strings.Builder, n *AlterIndexStmt) {
	sb.WriteString("{ALTERINDEX")
	fmt.Fprintf(sb, " :indexName \"%s\"", escapeString(n.IndexName))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.Partition != "" {
		fmt.Fprintf(sb, " :partition \"%s\"", escapeString(n.Partition))
	}
	if n.Options != nil && len(n.Options.Items) > 0 {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeBulkInsertStmt(sb *strings.Builder, n *BulkInsertStmt) {
	sb.WriteString("{BULKINSERT")
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	fmt.Fprintf(sb, " :dataFile \"%s\"", escapeString(n.DataFile))
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeDbccStmt(sb *strings.Builder, n *DbccStmt) {
	sb.WriteString("{DBCC")
	fmt.Fprintf(sb, " :command \"%s\"", escapeString(n.Command))
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeDbccOption(sb *strings.Builder, n *DbccOption) {
	sb.WriteString("{DBCCOPTION")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeBackupStmt(sb *strings.Builder, n *BackupStmt) {
	sb.WriteString("{BACKUP")
	fmt.Fprintf(sb, " :type \"%s\"", escapeString(n.Type))
	fmt.Fprintf(sb, " :database \"%s\"", escapeString(n.Database))
	fmt.Fprintf(sb, " :target \"%s\"", escapeString(n.Target))
	if n.FileSpecs != nil {
		sb.WriteString(" :fileSpecs ")
		writeNode(sb, n.FileSpecs)
	}
	if n.Devices != nil {
		sb.WriteString(" :devices ")
		writeNode(sb, n.Devices)
	}
	if n.MirrorTo {
		sb.WriteString(" :mirrorTo true")
		if n.MirrorDevice != "" {
			fmt.Fprintf(sb, " :mirrorDevice \"%s\"", escapeString(n.MirrorDevice))
		}
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeRestoreStmt(sb *strings.Builder, n *RestoreStmt) {
	sb.WriteString("{RESTORE")
	fmt.Fprintf(sb, " :type \"%s\"", escapeString(n.Type))
	fmt.Fprintf(sb, " :database \"%s\"", escapeString(n.Database))
	fmt.Fprintf(sb, " :source \"%s\"", escapeString(n.Source))
	if n.FileSpecs != nil {
		sb.WriteString(" :fileSpecs ")
		writeNode(sb, n.FileSpecs)
	}
	if n.Devices != nil {
		sb.WriteString(" :devices ")
		writeNode(sb, n.Devices)
	}
	if n.SnapshotName != "" {
		fmt.Fprintf(sb, " :snapshotName \"%s\"", escapeString(n.SnapshotName))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeBackupRestoreOption(sb *strings.Builder, n *BackupRestoreOption) {
	sb.WriteString("{BACKUPRESTOREOPTION")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	if n.Algorithm != "" {
		fmt.Fprintf(sb, " :algorithm \"%s\"", escapeString(n.Algorithm))
	}
	if n.EncryptorType != "" {
		fmt.Fprintf(sb, " :encryptorType \"%s\"", escapeString(n.EncryptorType))
	}
	if n.EncryptorName != "" {
		fmt.Fprintf(sb, " :encryptorName \"%s\"", escapeString(n.EncryptorName))
	}
	if n.MoveFrom != "" {
		fmt.Fprintf(sb, " :moveFrom \"%s\"", escapeString(n.MoveFrom))
	}
	if n.MoveTo != "" {
		fmt.Fprintf(sb, " :moveTo \"%s\"", escapeString(n.MoveTo))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeSecurityKeyStmt(sb *strings.Builder, n *SecurityKeyStmt) {
	sb.WriteString("{SECURITYKEY")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	fmt.Fprintf(sb, " :objectType \"%s\"", escapeString(n.ObjectType))
	if n.Name != "" {
		fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

// ---------- Batch 39-48 write functions ----------

func writeCreateStatisticsStmt(sb *strings.Builder, n *CreateStatisticsStmt) {
	sb.WriteString("{CREATESTATISTICS")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Where != nil {
		sb.WriteString(" :where ")
		writeNode(sb, n.Where)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeUpdateStatisticsStmt(sb *strings.Builder, n *UpdateStatisticsStmt) {
	sb.WriteString("{UPDATESTATISTICS")
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Name != "" {
		fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	}
	if n.Names != nil {
		sb.WriteString(" :names ")
		writeNode(sb, n.Names)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeDropStatisticsStmt(sb *strings.Builder, n *DropStatisticsStmt) {
	sb.WriteString("{DROPSTATISTICS")
	if n.Names != nil {
		sb.WriteString(" :names ")
		writeNode(sb, n.Names)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeSetOptionStmt(sb *strings.Builder, n *SetOptionStmt) {
	sb.WriteString("{SETOPTION")
	fmt.Fprintf(sb, " :option \"%s\"", escapeString(n.Option))
	if len(n.Options) > 1 {
		sb.WriteString(" :options (")
		for i, name := range n.Options {
			if i > 0 {
				sb.WriteString(" ")
			}
			fmt.Fprintf(sb, "\"%s\"", escapeString(name))
		}
		sb.WriteString(")")
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	if n.Values != nil {
		sb.WriteString(" :values ")
		writeNode(sb, n.Values)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreatePartitionFunctionStmt(sb *strings.Builder, n *CreatePartitionFunctionStmt) {
	sb.WriteString("{CREATEPARTITIONFUNCTION")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.InputType != nil {
		sb.WriteString(" :inputType ")
		writeNode(sb, n.InputType)
	}
	if n.Collation != "" {
		fmt.Fprintf(sb, " :collation \"%s\"", escapeString(n.Collation))
	}
	fmt.Fprintf(sb, " :range \"%s\"", escapeString(n.Range))
	if n.Values != nil {
		sb.WriteString(" :values ")
		writeNode(sb, n.Values)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterPartitionFunctionStmt(sb *strings.Builder, n *AlterPartitionFunctionStmt) {
	sb.WriteString("{ALTERPARTITIONFUNCTION")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.BoundaryValue != nil {
		sb.WriteString(" :boundaryValue ")
		writeNode(sb, n.BoundaryValue)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreatePartitionSchemeStmt(sb *strings.Builder, n *CreatePartitionSchemeStmt) {
	sb.WriteString("{CREATEPARTITIONSCHEME")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :functionName \"%s\"", escapeString(n.FunctionName))
	if n.AllToFileGroup != "" {
		fmt.Fprintf(sb, " :allTo \"%s\"", escapeString(n.AllToFileGroup))
	}
	if n.FileGroups != nil {
		sb.WriteString(" :fileGroups ")
		writeNode(sb, n.FileGroups)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateFulltextIndexStmt(sb *strings.Builder, n *CreateFulltextIndexStmt) {
	sb.WriteString("{CREATEFULLTEXTINDEX")
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	fmt.Fprintf(sb, " :keyIndex \"%s\"", escapeString(n.KeyIndex))
	if n.CatalogName != "" {
		fmt.Fprintf(sb, " :catalog \"%s\"", escapeString(n.CatalogName))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterFulltextIndexStmt(sb *strings.Builder, n *AlterFulltextIndexStmt) {
	sb.WriteString("{ALTERFULLTEXTINDEX")
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.ChangeTracking != "" {
		fmt.Fprintf(sb, " :changeTracking \"%s\"", escapeString(n.ChangeTracking))
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.ColumnName != "" {
		fmt.Fprintf(sb, " :columnName \"%s\"", escapeString(n.ColumnName))
	}
	if n.ColumnAction != "" {
		fmt.Fprintf(sb, " :columnAction \"%s\"", escapeString(n.ColumnAction))
	}
	if n.PopulationType != "" {
		fmt.Fprintf(sb, " :populationType \"%s\"", escapeString(n.PopulationType))
	}
	if n.WithNoPopulation {
		sb.WriteString(" :withNoPopulation true")
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateFulltextCatalogStmt(sb *strings.Builder, n *CreateFulltextCatalogStmt) {
	sb.WriteString("{CREATEFULLTEXTCATALOG")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterFulltextCatalogStmt(sb *strings.Builder, n *AlterFulltextCatalogStmt) {
	sb.WriteString("{ALTERFULLTEXTCATALOG")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateXmlSchemaCollectionStmt(sb *strings.Builder, n *CreateXmlSchemaCollectionStmt) {
	sb.WriteString("{CREATEXMLSCHEMACOLLECTION")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.XmlSchemaNamespaces != nil {
		sb.WriteString(" :schema ")
		writeNode(sb, n.XmlSchemaNamespaces)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterXmlSchemaCollectionStmt(sb *strings.Builder, n *AlterXmlSchemaCollectionStmt) {
	sb.WriteString("{ALTERXMLSCHEMACOLLECTION")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.XmlSchemaNamespaces != nil {
		sb.WriteString(" :schema ")
		writeNode(sb, n.XmlSchemaNamespaces)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateAssemblyStmt(sb *strings.Builder, n *CreateAssemblyStmt) {
	sb.WriteString("{CREATEASSEMBLY")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Authorization != "" {
		fmt.Fprintf(sb, " :authorization \"%s\"", escapeString(n.Authorization))
	}
	if n.FromFiles != nil {
		sb.WriteString(" :fromFiles ")
		writeNode(sb, n.FromFiles)
	}
	if n.PermissionSet != "" {
		fmt.Fprintf(sb, " :permissionSet \"%s\"", escapeString(n.PermissionSet))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterAssemblyStmt(sb *strings.Builder, n *AlterAssemblyStmt) {
	sb.WriteString("{ALTERASSEMBLY")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Actions != nil {
		sb.WriteString(" :actions ")
		writeNode(sb, n.Actions)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAssemblyAction(sb *strings.Builder, n *AssemblyAction) {
	sb.WriteString("{ASSEMBLYACTION")
	if n.Name != "" {
		fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	}
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAssemblyFile(sb *strings.Builder, n *AssemblyFile) {
	sb.WriteString("{ASSEMBLYFILE")
	if n.Path != "" {
		fmt.Fprintf(sb, " :path \"%s\"", escapeString(n.Path))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeServiceBrokerStmt(sb *strings.Builder, n *ServiceBrokerStmt) {
	sb.WriteString("{SERVICEBROKER")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	fmt.Fprintf(sb, " :objectType \"%s\"", escapeString(n.ObjectType))
	if n.Name != "" {
		fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeServiceBrokerOption(sb *strings.Builder, n *ServiceBrokerOption) {
	sb.WriteString("{SBOPT")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeReceiveStmt(sb *strings.Builder, n *ReceiveStmt) {
	sb.WriteString("{RECEIVE")
	if n.Top != nil {
		sb.WriteString(" :top ")
		writeNode(sb, n.Top)
	}
	if n.AllColumns {
		sb.WriteString(" :allColumns true")
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Queue != nil {
		sb.WriteString(" :queue ")
		writeNode(sb, n.Queue)
	}
	if n.IntoVar != "" {
		fmt.Fprintf(sb, " :intoVar \"%s\"", escapeString(n.IntoVar))
	}
	if n.WhereClause != nil {
		sb.WriteString(" :where ")
		writeNode(sb, n.WhereClause)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeReceiveColumn(sb *strings.Builder, n *ReceiveColumn) {
	sb.WriteString("{RECEIVE_COLUMN")
	if n.Expr != nil {
		sb.WriteString(" :expr ")
		writeNode(sb, n.Expr)
	}
	if n.Alias != "" {
		fmt.Fprintf(sb, " :alias \"%s\"", escapeString(n.Alias))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCheckpointStmt(sb *strings.Builder, n *CheckpointStmt) {
	sb.WriteString("{CHECKPOINT")
	if n.Duration != nil {
		sb.WriteString(" :duration ")
		writeNode(sb, n.Duration)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeKillStmt(sb *strings.Builder, n *KillStmt) {
	sb.WriteString("{KILL")
	if n.SessionID != nil {
		sb.WriteString(" :sessionId ")
		writeNode(sb, n.SessionID)
	}
	fmt.Fprintf(sb, " :statusOnly %v", n.StatusOnly)
	if n.WithAction != "" {
		fmt.Fprintf(sb, " :withAction %s", n.WithAction)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeKillStatsJobStmt(sb *strings.Builder, n *KillStatsJobStmt) {
	sb.WriteString("{KILL_STATS_JOB")
	if n.JobID != nil {
		sb.WriteString(" :jobId ")
		writeNode(sb, n.JobID)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeKillQueryNotificationStmt(sb *strings.Builder, n *KillQueryNotificationStmt) {
	sb.WriteString("{KILL_QUERY_NOTIFICATION_SUBSCRIPTION")
	fmt.Fprintf(sb, " :all %v", n.All)
	if n.SubscriptionID != nil {
		sb.WriteString(" :subscriptionId ")
		writeNode(sb, n.SubscriptionID)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeReadtextStmt(sb *strings.Builder, n *ReadtextStmt) {
	sb.WriteString("{READTEXT")
	if n.Column != nil {
		sb.WriteString(" :column ")
		writeNode(sb, n.Column)
	}
	if n.TextPtr != nil {
		sb.WriteString(" :textPtr ")
		writeNode(sb, n.TextPtr)
	}
	if n.Offset != nil {
		sb.WriteString(" :offset ")
		writeNode(sb, n.Offset)
	}
	if n.Size != nil {
		sb.WriteString(" :size ")
		writeNode(sb, n.Size)
	}
	fmt.Fprintf(sb, " :holdLock %v :loc %d %d}", n.HoldLock, n.Loc.Start, n.Loc.End)
}

func writeWritetextStmt(sb *strings.Builder, n *WritetextStmt) {
	sb.WriteString("{WRITETEXT")
	if n.Column != nil {
		sb.WriteString(" :column ")
		writeNode(sb, n.Column)
	}
	if n.TextPtr != nil {
		sb.WriteString(" :textPtr ")
		writeNode(sb, n.TextPtr)
	}
	if n.Timestamp != nil {
		sb.WriteString(" :timestamp ")
		writeNode(sb, n.Timestamp)
	}
	if n.Data != nil {
		sb.WriteString(" :data ")
		writeNode(sb, n.Data)
	}
	fmt.Fprintf(sb, " :bulk %v :withLog %v :loc %d %d}", n.Bulk, n.WithLog, n.Loc.Start, n.Loc.End)
}

func writeUpdatetextStmt(sb *strings.Builder, n *UpdatetextStmt) {
	sb.WriteString("{UPDATETEXT")
	if n.DestColumn != nil {
		sb.WriteString(" :destColumn ")
		writeNode(sb, n.DestColumn)
	}
	if n.DestTextPtr != nil {
		sb.WriteString(" :destTextPtr ")
		writeNode(sb, n.DestTextPtr)
	}
	if n.Timestamp != nil {
		sb.WriteString(" :timestamp ")
		writeNode(sb, n.Timestamp)
	}
	if n.InsertOffset != nil {
		sb.WriteString(" :insertOffset ")
		writeNode(sb, n.InsertOffset)
	}
	if n.DeleteLength != nil {
		sb.WriteString(" :deleteLength ")
		writeNode(sb, n.DeleteLength)
	}
	if n.InsertedData != nil {
		sb.WriteString(" :insertedData ")
		writeNode(sb, n.InsertedData)
	}
	if n.InsertedTextPtr != nil {
		sb.WriteString(" :insertedTextPtr ")
		writeNode(sb, n.InsertedTextPtr)
	}
	fmt.Fprintf(sb, " :bulk %v :withLog %v :loc %d %d}", n.Bulk, n.WithLog, n.Loc.Start, n.Loc.End)
}

func writePivotExpr(sb *strings.Builder, n *PivotExpr) {
	sb.WriteString("{PIVOT")
	if n.Source != nil {
		sb.WriteString(" :source ")
		writeNode(sb, n.Source)
	}
	if n.AggFunc != nil {
		sb.WriteString(" :aggFunc ")
		writeNode(sb, n.AggFunc)
	}
	if n.ForCol != nil {
		sb.WriteString(" :forCol ")
		writeNode(sb, n.ForCol)
	}
	if n.InValues != nil {
		sb.WriteString(" :inValues ")
		writeNode(sb, n.InValues)
	}
	if n.Alias != "" {
		fmt.Fprintf(sb, " :alias \"%s\"", escapeString(n.Alias))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeUnpivotExpr(sb *strings.Builder, n *UnpivotExpr) {
	sb.WriteString("{UNPIVOT")
	if n.Source != nil {
		sb.WriteString(" :source ")
		writeNode(sb, n.Source)
	}
	if n.ValueCol != nil {
		sb.WriteString(" :valueCol ")
		writeNode(sb, n.ValueCol)
	}
	if n.ForCol != nil {
		sb.WriteString(" :forCol ")
		writeNode(sb, n.ForCol)
	}
	if n.InCols != nil {
		sb.WriteString(" :inCols ")
		writeNode(sb, n.InCols)
	}
	if n.Alias != "" {
		fmt.Fprintf(sb, " :alias \"%s\"", escapeString(n.Alias))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeTableSampleClause(sb *strings.Builder, n *TableSampleClause) {
	sb.WriteString("{TABLESAMPLE")
	if n.System {
		sb.WriteString(" :system true")
	}
	if n.Size != nil {
		sb.WriteString(" :size ")
		writeNode(sb, n.Size)
	}
	if n.Unit != "" {
		fmt.Fprintf(sb, " :unit \"%s\"", escapeString(n.Unit))
	}
	if n.Repeatable != nil {
		sb.WriteString(" :repeatable ")
		writeNode(sb, n.Repeatable)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeGroupingSetsExpr(sb *strings.Builder, n *GroupingSetsExpr) {
	sb.WriteString("{GROUPINGSETS")
	if n.Sets != nil {
		sb.WriteString(" :sets ")
		writeNode(sb, n.Sets)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeRollupExpr(sb *strings.Builder, n *RollupExpr) {
	sb.WriteString("{ROLLUP")
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCubeExpr(sb *strings.Builder, n *CubeExpr) {
	sb.WriteString("{CUBE")
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterServerConfigurationStmt(sb *strings.Builder, n *AlterServerConfigurationStmt) {
	sb.WriteString("{ALTERSERVERCONFIGURATION")
	fmt.Fprintf(sb, " :optionType \"%s\"", escapeString(n.OptionType))
	if n.Options != nil && len(n.Options.Items) > 0 {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeServerConfigOption(sb *strings.Builder, n *ServerConfigOption) {
	sb.WriteString("{SRVOPT")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Value != "" {
		fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeSecurityPolicyStmt(sb *strings.Builder, n *SecurityPolicyStmt) {
	sb.WriteString("{SECURITYPOLICY")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.IfExists {
		sb.WriteString(" :ifExists true")
	}
	if n.Predicates != nil {
		sb.WriteString(" :predicates ")
		writeNode(sb, n.Predicates)
	}
	if n.StateOn != nil {
		if *n.StateOn {
			sb.WriteString(" :state \"ON\"")
		} else {
			sb.WriteString(" :state \"OFF\"")
		}
	}
	if n.SchemaBinding != nil {
		if *n.SchemaBinding {
			sb.WriteString(" :schemaBinding \"ON\"")
		} else {
			sb.WriteString(" :schemaBinding \"OFF\"")
		}
	}
	if n.NotForReplication {
		sb.WriteString(" :notForReplication true")
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeSecurityPredicate(sb *strings.Builder, n *SecurityPredicate) {
	sb.WriteString("{SECPREDICATE")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	fmt.Fprintf(sb, " :type \"%s\"", escapeString(n.PredicateType))
	if n.Function != nil {
		sb.WriteString(" :func ")
		writeNode(sb, n.Function)
	}
	if n.Args != nil {
		sb.WriteString(" :args ")
		writeNode(sb, n.Args)
	}
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.BlockDMLOp != "" {
		fmt.Fprintf(sb, " :blockOp \"%s\"", escapeString(n.BlockDMLOp))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeSensitivityClassificationStmt(sb *strings.Builder, n *SensitivityClassificationStmt) {
	sb.WriteString("{SENSITIVITYCLASSIFICATION")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeSignatureStmt(sb *strings.Builder, n *SignatureStmt) {
	sb.WriteString("{SIGNATURE")
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.IsCounter {
		sb.WriteString(" :counter true")
	}
	if n.ModuleClass != "" {
		fmt.Fprintf(sb, " :moduleClass \"%s\"", escapeString(n.ModuleClass))
	}
	if n.ModuleName != nil {
		sb.WriteString(" :moduleName ")
		writeNode(sb, n.ModuleName)
	}
	if n.CryptoList != nil {
		sb.WriteString(" :crypto ")
		writeNode(sb, n.CryptoList)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateFulltextStoplistStmt(sb *strings.Builder, n *CreateFulltextStoplistStmt) {
	sb.WriteString("{CREATEFULLTEXTSTOPLIST")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.SourceDB != "" {
		fmt.Fprintf(sb, " :sourceDb \"%s\"", escapeString(n.SourceDB))
	}
	if n.SourceList != "" {
		fmt.Fprintf(sb, " :sourceList \"%s\"", escapeString(n.SourceList))
	}
	if n.SystemStoplist {
		sb.WriteString(" :systemStoplist true")
	}
	if n.Authorization != "" {
		fmt.Fprintf(sb, " :authorization \"%s\"", escapeString(n.Authorization))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterFulltextStoplistStmt(sb *strings.Builder, n *AlterFulltextStoplistStmt) {
	sb.WriteString("{ALTERFULLTEXTSTOPLIST")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.Stopword != "" {
		fmt.Fprintf(sb, " :stopword \"%s\"", escapeString(n.Stopword))
	}
	if n.IsNStr {
		sb.WriteString(" :nstr true")
	}
	if n.Language != "" {
		fmt.Fprintf(sb, " :language \"%s\"", escapeString(n.Language))
	}
	if n.DropAll {
		sb.WriteString(" :dropAll true")
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateSearchPropertyListStmt(sb *strings.Builder, n *CreateSearchPropertyListStmt) {
	sb.WriteString("{CREATESEARCHPROPERTYLIST")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.SourceDB != "" {
		fmt.Fprintf(sb, " :sourceDb \"%s\"", escapeString(n.SourceDB))
	}
	if n.SourceList != "" {
		fmt.Fprintf(sb, " :sourceList \"%s\"", escapeString(n.SourceList))
	}
	if n.Authorization != "" {
		fmt.Fprintf(sb, " :authorization \"%s\"", escapeString(n.Authorization))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterSearchPropertyListStmt(sb *strings.Builder, n *AlterSearchPropertyListStmt) {
	sb.WriteString("{ALTERSEARCHPROPERTYLIST")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :action \"%s\"", escapeString(n.Action))
	if n.PropertyName != "" {
		fmt.Fprintf(sb, " :propertyName \"%s\"", escapeString(n.PropertyName))
	}
	if n.PropertySetGUID != "" {
		fmt.Fprintf(sb, " :propertySetGuid \"%s\"", escapeString(n.PropertySetGUID))
	}
	if n.PropertyIntID != "" {
		fmt.Fprintf(sb, " :propertyIntId \"%s\"", escapeString(n.PropertyIntID))
	}
	if n.PropertyDesc != "" {
		fmt.Fprintf(sb, " :propertyDesc \"%s\"", escapeString(n.PropertyDesc))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateXmlIndexStmt(sb *strings.Builder, n *CreateXmlIndexStmt) {
	sb.WriteString("{CREATEXMLINDEX")
	if n.Primary {
		sb.WriteString(" :primary true")
	}
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.XmlColumn != "" {
		fmt.Fprintf(sb, " :xmlColumn \"%s\"", escapeString(n.XmlColumn))
	}
	if n.UsingIndex != "" {
		fmt.Fprintf(sb, " :usingIndex \"%s\"", escapeString(n.UsingIndex))
	}
	if n.SecondaryFor != "" {
		fmt.Fprintf(sb, " :secondaryFor \"%s\"", escapeString(n.SecondaryFor))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateSelectiveXmlIndexStmt(sb *strings.Builder, n *CreateSelectiveXmlIndexStmt) {
	sb.WriteString("{CREATESELECTIVEXMLINDEX")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.XmlColumn != "" {
		fmt.Fprintf(sb, " :xmlColumn \"%s\"", escapeString(n.XmlColumn))
	}
	if n.Namespaces != nil {
		sb.WriteString(" :namespaces ")
		writeNode(sb, n.Namespaces)
	}
	if n.Paths != nil {
		sb.WriteString(" :paths ")
		writeNode(sb, n.Paths)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateSpatialIndexStmt(sb *strings.Builder, n *CreateSpatialIndexStmt) {
	sb.WriteString("{CREATESPATIALINDEX")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.SpatialColumn != "" {
		fmt.Fprintf(sb, " :spatialColumn \"%s\"", escapeString(n.SpatialColumn))
	}
	if n.SpatialColumnRef != nil {
		sb.WriteString(" :spatialColumnRef ")
		writeNode(sb, n.SpatialColumnRef)
	}
	if n.Using != "" {
		fmt.Fprintf(sb, " :using \"%s\"", escapeString(n.Using))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.OnFileGroup != "" {
		fmt.Fprintf(sb, " :onFileGroup \"%s\"", escapeString(n.OnFileGroup))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateAggregateStmt(sb *strings.Builder, n *CreateAggregateStmt) {
	sb.WriteString("{CREATEAGGREGATE")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Params != nil {
		sb.WriteString(" :params ")
		writeNode(sb, n.Params)
	}
	if n.ReturnType != nil {
		sb.WriteString(" :returnType ")
		writeNode(sb, n.ReturnType)
	}
	if n.ExternalName != "" {
		fmt.Fprintf(sb, " :externalName \"%s\"", escapeString(n.ExternalName))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeDropAggregateStmt(sb *strings.Builder, n *DropAggregateStmt) {
	sb.WriteString("{DROPAGGREGATE")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.IfExists {
		sb.WriteString(" :ifExists true")
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateJsonIndexStmt(sb *strings.Builder, n *CreateJsonIndexStmt) {
	sb.WriteString("{CREATEJSONINDEX")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.JsonColumn != "" {
		fmt.Fprintf(sb, " :jsonColumn \"%s\"", escapeString(n.JsonColumn))
	}
	if n.ForPaths != nil {
		sb.WriteString(" :forPaths ")
		writeNode(sb, n.ForPaths)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.OnFileGroup != "" {
		fmt.Fprintf(sb, " :onFileGroup \"%s\"", escapeString(n.OnFileGroup))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeCreateVectorIndexStmt(sb *strings.Builder, n *CreateVectorIndexStmt) {
	sb.WriteString("{CREATEVECTORINDEX")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.VectorCol != "" {
		fmt.Fprintf(sb, " :vectorCol \"%s\"", escapeString(n.VectorCol))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.OnFileGroup != "" {
		fmt.Fprintf(sb, " :onFileGroup \"%s\"", escapeString(n.OnFileGroup))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func escapeString(s string) string {
	var sb strings.Builder
	for _, c := range s {
		switch c {
		case '\\':
			sb.WriteString("\\\\")
		case '"':
			sb.WriteString("\\\"")
		case '\n':
			sb.WriteString("\\n")
		case '\r':
			sb.WriteString("\\r")
		case '\t':
			sb.WriteString("\\t")
		default:
			sb.WriteRune(c)
		}
	}
	return sb.String()
}

func writeCreateMaterializedViewStmt(sb *strings.Builder, n *CreateMaterializedViewStmt) {
	sb.WriteString("{CREATEMATERIALIZEDVIEW")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Distribution != "" {
		sb.WriteString(fmt.Sprintf(" :distribution \"%s\"", escapeString(n.Distribution)))
	}
	if n.HashColumns != nil {
		sb.WriteString(" :hashColumns ")
		writeNode(sb, n.HashColumns)
	}
	if n.ForAppend {
		sb.WriteString(" :forAppend true")
	}
	if n.Query != nil {
		sb.WriteString(" :query ")
		writeNode(sb, n.Query)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeAlterMaterializedViewStmt(sb *strings.Builder, n *AlterMaterializedViewStmt) {
	sb.WriteString("{ALTERMATERIALIZEDVIEW")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Action != "" {
		sb.WriteString(fmt.Sprintf(" :action \"%s\"", escapeString(n.Action)))
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCopyIntoStmt(sb *strings.Builder, n *CopyIntoStmt) {
	sb.WriteString("{COPYINTO")
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.ColumnList != nil {
		sb.WriteString(" :columnList ")
		writeNode(sb, n.ColumnList)
	}
	if n.Sources != nil {
		sb.WriteString(" :sources ")
		writeNode(sb, n.Sources)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeCopyIntoColumn(sb *strings.Builder, n *CopyIntoColumn) {
	sb.WriteString("{COPY_INTO_COLUMN")
	if n.Name != "" {
		fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	}
	if n.DefaultValue != nil {
		sb.WriteString(" :defaultValue ")
		writeNode(sb, n.DefaultValue)
	}
	if n.FieldNumber != 0 {
		fmt.Fprintf(sb, " :fieldNumber %d", n.FieldNumber)
	}
	sb.WriteString(fmt.Sprintf(" :loc %d %d", n.Loc.Start, n.Loc.End))
	sb.WriteString("}")
}

func writeRenameStmt(sb *strings.Builder, n *RenameStmt) {
	sb.WriteString("{RENAME")
	if n.ObjectType != "" {
		fmt.Fprintf(sb, " :objectType \"%s\"", escapeString(n.ObjectType))
	}
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.NewName != "" {
		fmt.Fprintf(sb, " :newName \"%s\"", escapeString(n.NewName))
	}
	if n.ColumnName != "" {
		fmt.Fprintf(sb, " :columnName \"%s\"", escapeString(n.ColumnName))
	}
	if n.NewColumnName != "" {
		fmt.Fprintf(sb, " :newColumnName \"%s\"", escapeString(n.NewColumnName))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCreateTableCloneStmt(sb *strings.Builder, n *CreateTableCloneStmt) {
	sb.WriteString("{CREATETABLECLONE")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.SourceName != nil {
		sb.WriteString(" :sourceName ")
		writeNode(sb, n.SourceName)
	}
	if n.AtTime != "" {
		fmt.Fprintf(sb, " :atTime \"%s\"", escapeString(n.AtTime))
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCreateTableAsSelectStmt(sb *strings.Builder, n *CreateTableAsSelectStmt) {
	sb.WriteString("{CREATETABLEASSELECT")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.Query != nil {
		sb.WriteString(" :query ")
		writeNode(sb, n.Query)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCreateRemoteTableAsSelectStmt(sb *strings.Builder, n *CreateRemoteTableAsSelectStmt) {
	sb.WriteString("{CRTAS")
	if n.Name != nil {
		sb.WriteString(" :name ")
		writeNode(sb, n.Name)
	}
	if n.ConnectionString != "" {
		fmt.Fprintf(sb, " :connectionString \"%s\"", escapeString(n.ConnectionString))
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	if n.Query != nil {
		sb.WriteString(" :query ")
		writeNode(sb, n.Query)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writePredictTableRef(sb *strings.Builder, n *PredictTableRef) {
	sb.WriteString("{PREDICT-TABLE")
	if n.Model != nil {
		sb.WriteString(" :model ")
		writeNode(sb, n.Model)
	}
	if n.Data != nil {
		sb.WriteString(" :data ")
		writeNode(sb, n.Data)
	}
	if n.Runtime != "" {
		fmt.Fprintf(sb, " :runtime \"%s\"", escapeString(n.Runtime))
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Alias != "" {
		fmt.Fprintf(sb, " :alias \"%s\"", escapeString(n.Alias))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeQueryHint(sb *strings.Builder, n *QueryHint) {
	sb.WriteString("{QUERYHINT")
	fmt.Fprintf(sb, " :kind \"%s\"", escapeString(n.Kind))
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	if n.StrValue != "" {
		fmt.Fprintf(sb, " :strValue \"%s\"", escapeString(n.StrValue))
	}
	if n.Params != nil {
		sb.WriteString(" :params ")
		writeNode(sb, n.Params)
	}
	if n.TableName != nil {
		sb.WriteString(" :tableName ")
		writeNode(sb, n.TableName)
	}
	if n.TableHints != nil {
		sb.WriteString(" :tableHints ")
		writeNode(sb, n.TableHints)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeOptimizeForParam(sb *strings.Builder, n *OptimizeForParam) {
	sb.WriteString("{OPTIMIZEFORPARAM")
	fmt.Fprintf(sb, " :variable \"%s\"", escapeString(n.Variable))
	if n.Unknown {
		sb.WriteString(" :unknown true")
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	fmt.Fprintf(sb, " :loc %d %d", n.Loc.Start, n.Loc.End)
	sb.WriteString("}")
}

func writeCryptoItem(sb *strings.Builder, n *CryptoItem) {
	sb.WriteString("{CRYPTOITEM")
	fmt.Fprintf(sb, " :mechanism \"%s\"", escapeString(n.Mechanism))
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.WithType != "" {
		fmt.Fprintf(sb, " :withType \"%s\"", escapeString(n.WithType))
	}
	if n.WithValue != "" {
		fmt.Fprintf(sb, " :withValue \"%s\"", escapeString(n.WithValue))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeSensitivityOption(sb *strings.Builder, n *SensitivityOption) {
	sb.WriteString("{SENSITIVITYOPTION")
	fmt.Fprintf(sb, " :key \"%s\"", escapeString(n.Key))
	fmt.Fprintf(sb, " :value \"%s\"", escapeString(n.Value))
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

// ---------- Batch 174: Federation Statements ----------

func writeCreateFederationStmt(sb *strings.Builder, n *CreateFederationStmt) {
	sb.WriteString("{CREATEFEDERATION")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :distributionName \"%s\"", escapeString(n.DistributionName))
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeAlterFederationStmt(sb *strings.Builder, n *AlterFederationStmt) {
	sb.WriteString("{ALTERFEDERATION")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	fmt.Fprintf(sb, " :kind \"%s\"", escapeString(n.Kind))
	fmt.Fprintf(sb, " :distributionName \"%s\"", escapeString(n.DistributionName))
	if n.Boundary != nil {
		sb.WriteString(" :boundary ")
		writeNode(sb, n.Boundary)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeUseFederationStmt(sb *strings.Builder, n *UseFederationStmt) {
	sb.WriteString("{USEFEDERATION")
	if n.IsRoot {
		sb.WriteString(" :isRoot true")
	}
	if n.FederationName != "" {
		fmt.Fprintf(sb, " :federationName \"%s\"", escapeString(n.FederationName))
	}
	if n.DistributionName != "" {
		fmt.Fprintf(sb, " :distributionName \"%s\"", escapeString(n.DistributionName))
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	if n.Filtering {
		sb.WriteString(" :filtering true")
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

// ---------- Batch 175: INSERT BULK and LINENO ----------

func writeInsertBulkStmt(sb *strings.Builder, n *InsertBulkStmt) {
	sb.WriteString("{INSERTBULK")
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.Options != nil {
		sb.WriteString(" :options ")
		writeNode(sb, n.Options)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeInsertBulkColumnDef(sb *strings.Builder, n *InsertBulkColumnDef) {
	sb.WriteString("{INSERTBULKCOLDEF")
	fmt.Fprintf(sb, " :name \"%s\"", escapeString(n.Name))
	if n.DataType != nil {
		sb.WriteString(" :dataType ")
		writeNode(sb, n.DataType)
	}
	if n.Nullable != nil {
		if *n.Nullable {
			sb.WriteString(" :nullable true")
		} else {
			sb.WriteString(" :nullable false")
		}
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func fullTextFuncName(f FullTextFunc) string {
	switch f {
	case FullTextContains:
		return "CONTAINS"
	case FullTextFreeText:
		return "FREETEXT"
	}
	return fmt.Sprintf("FullTextFunc(%d)", int(f))
}

func semanticFuncName(f SemanticFunc) string {
	switch f {
	case SemanticKeyPhraseTable:
		return "SEMANTICKEYPHRASETABLE"
	case SemanticSimilarityTable:
		return "SEMANTICSIMILARITYTABLE"
	case SemanticSimilarityDetailsTable:
		return "SEMANTICSIMILARITYDETAILSTABLE"
	}
	return fmt.Sprintf("SemanticFunc(%d)", int(f))
}

func writeFullTextPredicate(sb *strings.Builder, n *FullTextPredicate) {
	sb.WriteString("{FULLTEXT-PREDICATE")
	fmt.Fprintf(sb, " :func %s", fullTextFuncName(n.Func))
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.PropertyName != nil {
		sb.WriteString(" :property ")
		writeNode(sb, n.PropertyName)
	}
	if n.Value != nil {
		sb.WriteString(" :value ")
		writeNode(sb, n.Value)
	}
	if n.LanguageTerm != nil {
		sb.WriteString(" :language ")
		writeNode(sb, n.LanguageTerm)
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeFullTextTableRef(sb *strings.Builder, n *FullTextTableRef) {
	sb.WriteString("{FULLTEXT-TABLE")
	fmt.Fprintf(sb, " :func %s", fullTextFuncName(n.Func))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.PropertyName != nil {
		sb.WriteString(" :property ")
		writeNode(sb, n.PropertyName)
	}
	if n.SearchCondition != nil {
		sb.WriteString(" :searchCondition ")
		writeNode(sb, n.SearchCondition)
	}
	if n.Language != nil {
		sb.WriteString(" :language ")
		writeNode(sb, n.Language)
	}
	if n.TopN != nil {
		sb.WriteString(" :topN ")
		writeNode(sb, n.TopN)
	}
	if n.Alias != "" {
		fmt.Fprintf(sb, " :alias \"%s\"", escapeString(n.Alias))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}

func writeSemanticTableRef(sb *strings.Builder, n *SemanticTableRef) {
	sb.WriteString("{SEMANTIC-TABLE")
	fmt.Fprintf(sb, " :func %s", semanticFuncName(n.Func))
	if n.Table != nil {
		sb.WriteString(" :table ")
		writeNode(sb, n.Table)
	}
	if n.Columns != nil {
		sb.WriteString(" :columns ")
		writeNode(sb, n.Columns)
	}
	if n.SourceKey != nil {
		sb.WriteString(" :sourceKey ")
		writeNode(sb, n.SourceKey)
	}
	if n.MatchedColumn != nil {
		sb.WriteString(" :matchedColumn ")
		writeNode(sb, n.MatchedColumn)
	}
	if n.MatchedKey != nil {
		sb.WriteString(" :matchedKey ")
		writeNode(sb, n.MatchedKey)
	}
	if n.Alias != "" {
		fmt.Fprintf(sb, " :alias \"%s\"", escapeString(n.Alias))
	}
	fmt.Fprintf(sb, " :loc %d %d}", n.Loc.Start, n.Loc.End)
}
