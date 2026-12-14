package ast

// NodeTag identifies the type of a node. The names are PostgreSQL's; the
// values are not.
type NodeTag int

const (
	T_Invalid NodeTag = 0

	// Value nodes (from value.h)
	T_Integer NodeTag = iota + 1
	T_Float
	T_Boolean
	T_String
	T_BitString

	// List nodes
	T_List

	// Primitive nodes (from primnodes.h)
	T_Alias
	T_RangeVar
	T_IntoClause
	T_GroupingFunc
	T_NamedArgExpr
	T_BoolExpr
	T_SubLink
	T_CaseExpr
	T_CaseWhen
	T_RowExpr
	T_CoalesceExpr
	T_MinMaxExpr
	T_SQLValueFunction
	T_MergeSupportFunc
	T_XmlExpr
	T_JsonFormat
	T_JsonValueExpr
	T_JsonIsPredicate
	T_JsonBehavior
	T_NullTest
	T_BooleanTest
	T_SetToDefault
	T_CurrentOfExpr
	T_JoinExpr

	// Parse nodes (from parsenodes.h) - Raw parse tree nodes
	T_TypeName
	T_ColumnRef
	T_ParamRef
	T_A_Expr
	T_A_Const
	T_TypeCast
	T_CollateClause
	T_RoleSpec
	T_FuncCall
	T_A_Star
	T_A_Indices
	T_A_Indirection
	T_A_ArrayExpr
	T_ResTarget
	T_MultiAssignRef
	T_SortBy
	T_WindowDef
	T_RangeSubselect
	T_RangeFunction
	T_RangeTableFunc
	T_RangeTableFuncCol
	T_RangeTableSample
	T_ColumnDef
	T_TableLikeClause
	T_IndexElem
	T_DefElem
	T_LockingClause
	T_XmlSerialize
	T_PartitionElem
	T_PartitionSpec
	T_PartitionBoundSpec
	T_PartitionCmd
	T_GroupingSet
	T_WithClause
	T_InferClause
	T_OnConflictClause
	T_CTESearchClause
	T_CTECycleClause
	T_CommonTableExpr
	T_MergeWhenClause
	T_JsonOutput
	T_JsonArgument
	T_JsonFuncExpr
	T_JsonTablePathSpec
	T_JsonTable
	T_JsonTableColumn
	T_JsonKeyValue
	T_JsonParseExpr
	T_JsonScalarExpr
	T_JsonSerializeExpr
	T_JsonObjectConstructor
	T_JsonArrayConstructor
	T_JsonArrayQueryConstructor
	T_JsonAggConstructor
	T_JsonObjectAgg
	T_JsonArrayAgg
	T_RawStmt
	T_InsertStmt
	T_DeleteStmt
	T_UpdateStmt
	T_MergeStmt
	T_SelectStmt
	T_ReturnStmt
	T_CreateSchemaStmt
	T_AlterTableStmt
	T_AlterTableCmd
	T_AlterDomainStmt
	T_GrantStmt
	T_ObjectWithArgs
	T_AccessPriv
	T_GrantRoleStmt
	T_AlterDefaultPrivilegesStmt
	T_CopyStmt
	T_UnloadStmt
	T_RedshiftShowStmt
	T_RedshiftDescStmt
	T_RedshiftObjectStmt
	T_VariableSetStmt
	T_VariableShowStmt
	T_CreateStmt
	T_Constraint
	T_CreatePLangStmt
	T_CreateRoleStmt
	T_AlterRoleStmt
	T_AlterRoleSetStmt
	T_DropRoleStmt
	T_DefineStmt
	T_CreateDomainStmt
	T_CreateOpClassStmt
	T_CreateOpClassItem
	T_DropStmt
	T_TruncateStmt
	T_CommentStmt
	T_DeclareCursorStmt
	T_ClosePortalStmt
	T_FetchStmt
	T_CreateFunctionStmt
	T_FunctionParameter
	T_AlterFunctionStmt
	T_CallStmt
	T_RenameStmt
	T_AlterObjectSchemaStmt
	T_AlterOwnerStmt
	T_AlterOperatorStmt
	T_RuleStmt
	T_NotifyStmt
	T_ListenStmt
	T_TransactionStmt
	T_ViewStmt
	T_LoadStmt
	T_CreatedbStmt
	T_AlterDatabaseStmt
	T_AlterDatabaseRefreshCollStmt
	T_AlterDatabaseSetStmt
	T_DropdbStmt
	T_AlterSystemStmt
	T_ClusterStmt
	T_VacuumStmt
	T_VacuumRelation
	T_ExplainStmt
	T_CreateTableAsStmt
	T_RefreshMatViewStmt
	T_CheckPointStmt
	T_LockStmt
	T_ConstraintsSetStmt
	T_ReindexStmt
	T_CreateConversionStmt
	T_CreateCastStmt
	T_PrepareStmt
	T_ExecuteStmt
	T_DeallocateStmt
)
