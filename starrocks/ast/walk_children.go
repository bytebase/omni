package ast

// walkChildren walks the child nodes of node, calling Walk(v, child)
// for each child. It is written by hand, not by cmd/genwalker, because
// SubqueryExpr.Query must stay unvisited.
func walkChildren(v Visitor, node Node) {
	switch n := node.(type) {
	case *File:
		walkNodes(v, n.Stmts)
	case *ObjectName:
		// leaf node, no children
	case *TypeName:
		if n.ElementType != nil {
			Walk(v, n.ElementType)
		}
		if n.ValueType != nil {
			Walk(v, n.ValueType)
		}
		for _, f := range n.Fields {
			if f.Type != nil {
				Walk(v, f.Type)
			}
		}
	case *CreateIndexStmt:
		Walk(v, n.Name)
		Walk(v, n.Table)
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropIndexStmt:
		Walk(v, n.Name)
		Walk(v, n.Table)
	case *BuildIndexStmt:
		Walk(v, n.Name)
		Walk(v, n.Table)
	case *CreateDatabaseStmt:
		Walk(v, n.Name)
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterDatabaseStmt:
		Walk(v, n.Name)
		if n.NewName != nil {
			Walk(v, n.NewName)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropDatabaseStmt:
		Walk(v, n.Name)
	case *DropTableStmt:
		Walk(v, n.Name)
	case *CreateFunctionStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, a := range n.Args {
			Walk(v, a)
		}
		if n.Returns != nil {
			Walk(v, n.Returns)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropFunctionStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, a := range n.Args {
			Walk(v, a)
		}
	case *Property:
		if n.Expr != nil {
			Walk(v, n.Expr)
		}

	// Expression nodes (T1.3).
	case *BinaryExpr:
		Walk(v, n.Left)
		Walk(v, n.Right)
	case *UnaryExpr:
		Walk(v, n.Expr)
	case *CollateExpr:
		Walk(v, n.Expr)
	case *MatchExpr:
		Walk(v, n.Expr)
		Walk(v, n.Pattern)
	case *DereferenceExpr:
		Walk(v, n.Expr)
	case *RowExpr:
		walkNodes(v, n.Items)
	case *IsExpr:
		Walk(v, n.Expr)
	case *BetweenExpr:
		Walk(v, n.Expr)
		Walk(v, n.Low)
		Walk(v, n.High)
	case *InExpr:
		Walk(v, n.Expr)
		walkNodes(v, n.Values)
	case *LikeExpr:
		Walk(v, n.Expr)
		Walk(v, n.Pattern)
		if n.Escape != nil {
			Walk(v, n.Escape)
		}
	case *RegexpExpr:
		Walk(v, n.Expr)
		Walk(v, n.Pattern)
	case *FuncCallExpr:
		Walk(v, n.Name)
		walkNodes(v, n.Args)
		if n.SeparatorExpr != nil {
			Walk(v, n.SeparatorExpr)
		}
		for _, item := range n.OrderBy {
			Walk(v, item)
		}
		if n.Over != nil {
			walkNodes(v, n.Over.PartitionBy)
			for _, item := range n.Over.OrderBy {
				Walk(v, item)
			}
			if n.Over.Frame != nil {
				if n.Over.Frame.StartExpr != nil {
					Walk(v, n.Over.Frame.StartExpr)
				}
				if n.Over.Frame.EndExpr != nil {
					Walk(v, n.Over.Frame.EndExpr)
				}
			}
		}
	case *CastExpr:
		Walk(v, n.Expr)
		Walk(v, n.TypeName)
	case *ExtractExpr:
		Walk(v, n.Expr)
	case *VariableRef:
		// leaf
	case *LambdaExpr:
		Walk(v, n.Body)
	case *CaseExpr:
		if n.Operand != nil {
			Walk(v, n.Operand)
		}
		for _, w := range n.Whens {
			Walk(v, w)
		}
		if n.Else != nil {
			Walk(v, n.Else)
		}
	case *WhenClause:
		Walk(v, n.Cond)
		Walk(v, n.Result)
	case *SubqueryExpr:
		// placeholder leaf — no parsed children yet
	case *ColumnRef:
		Walk(v, n.Name)
	case *Literal:
		// leaf node, no children
	case *MapLiteral:
		if n.MapType != nil {
			Walk(v, n.MapType)
		}
		for _, e := range n.Entries {
			Walk(v, e)
		}
	case *MapEntry:
		Walk(v, n.Key)
		Walk(v, n.Value)
	case *ElementAtExpr:
		Walk(v, n.Value)
		Walk(v, n.Index)
	case *GroupingSetsExpr:
		for _, set := range n.Sets {
			for _, e := range set {
				Walk(v, e)
			}
		}
	case *ArrayLiteral:
		if n.ElemType != nil {
			Walk(v, n.ElemType)
		}
		walkNodes(v, n.Elements)
	case *ParenExpr:
		Walk(v, n.Expr)
	case *ExistsExpr:
		Walk(v, n.Subquery)
	case *IntervalExpr:
		Walk(v, n.Value)
	case *OrderByItem:
		Walk(v, n.Expr)

	// CTE / WITH clause nodes (T1.6).
	case *WithClause:
		for _, cte := range n.CTEs {
			Walk(v, cte)
		}
	case *CTE:
		if n.Query != nil {
			Walk(v, n.Query)
		}

	// SELECT statement nodes (T1.4).
	case *SelectStmt:
		if n.With != nil {
			Walk(v, n.With)
		}
		for _, item := range n.Items {
			Walk(v, item)
		}
		walkNodes(v, n.From)
		if n.Pivot != nil {
			Walk(v, n.Pivot)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
		walkNodes(v, n.GroupBy)
		if n.Having != nil {
			Walk(v, n.Having)
		}
		if n.Qualify != nil {
			Walk(v, n.Qualify)
		}
		for _, item := range n.OrderBy {
			Walk(v, item)
		}
		if n.Limit != nil {
			Walk(v, n.Limit)
		}
		if n.Offset != nil {
			Walk(v, n.Offset)
		}
		if n.Into != nil {
			Walk(v, n.Into)
		}
	case *PivotClause:
		for _, agg := range n.Aggregations {
			Walk(v, agg)
		}
		for _, val := range n.Values {
			Walk(v, val)
		}
	case *PivotAggregation:
		if n.Func != nil {
			Walk(v, n.Func)
		}
	case *PivotValue:
		walkNodes(v, n.Exprs)
	case *SelectItem:
		if n.Expr != nil {
			Walk(v, n.Expr)
		}
		if n.TableName != nil {
			Walk(v, n.TableName)
		}
	case *TableRef:
		// A FROM-subquery packs its raw text into Name.Parts[0]; walking the
		// Subquery node instead keeps generic visitors from mistaking that
		// text for an identifier.
		if n.Subquery != nil {
			Walk(v, n.Subquery)
		} else if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.Period != nil {
			if n.Period.Start != nil {
				Walk(v, n.Period.Start)
			}
			if n.Period.End != nil {
				Walk(v, n.Period.End)
			}
		}
	case *InlineTable:
		for _, row := range n.Rows {
			walkNodes(v, row)
		}
	case *TableFunctionRef:
		if n.Call != nil {
			Walk(v, n.Call)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *JoinClause:
		Walk(v, n.Left)
		Walk(v, n.Right)
		if n.On != nil {
			Walk(v, n.On)
		}
	case *SetOpStmt:
		if n.With != nil {
			Walk(v, n.With)
		}
		Walk(v, n.Left)
		Walk(v, n.Right)
		for _, item := range n.OrderBy {
			Walk(v, item)
		}
		if n.Limit != nil {
			Walk(v, n.Limit)
		}
		if n.Offset != nil {
			Walk(v, n.Offset)
		}
		if n.Into != nil {
			Walk(v, n.Into)
		}
	case *ParenSelect:
		if n.With != nil {
			Walk(v, n.With)
		}
		if n.Sel != nil {
			Walk(v, n.Sel)
		}
		for _, item := range n.OrderBy {
			Walk(v, item)
		}
		if n.Limit != nil {
			Walk(v, n.Limit)
		}
		if n.Offset != nil {
			Walk(v, n.Offset)
		}
		if n.Into != nil {
			Walk(v, n.Into)
		}
	case *IntoOutfileClause:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}

	// DDL — CREATE TABLE nodes (T2.1).
	case *CreateTableStmt:
		Walk(v, n.Name)
		for _, col := range n.Columns {
			Walk(v, col)
		}
		for _, idx := range n.Indexes {
			Walk(v, idx)
		}
		for _, c := range n.Constraints {
			Walk(v, c)
		}
		if n.KeyDesc != nil {
			Walk(v, n.KeyDesc)
		}
		if n.PartitionBy != nil {
			Walk(v, n.PartitionBy)
		}
		if n.DistributedBy != nil {
			Walk(v, n.DistributedBy)
		}
		for _, r := range n.Rollup {
			Walk(v, r)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		for _, prop := range n.BrokerProperties {
			Walk(v, prop)
		}
		if n.Like != nil {
			Walk(v, n.Like)
		}
		if n.AsSelect != nil {
			Walk(v, n.AsSelect)
		}
	case *ColumnDef:
		if n.Type != nil {
			Walk(v, n.Type)
		}
		if n.Default != nil {
			Walk(v, n.Default)
		}
		if n.Generated != nil {
			Walk(v, n.Generated)
		}
	case *IndexDef:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *TableConstraint:
		// leaf-ish node, no Node children
	case *KeyDesc:
		// leaf-ish node, no Node children
	case *PartitionDesc:
		for _, p := range n.Partitions {
			Walk(v, p)
		}
	case *PartitionItem:
		// Values are stored as strings; the inline property list is walked.
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DistributionDesc:
		// leaf-ish node, no Node children
	case *RollupDef:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *RawQuery:
		// leaf node, no parsed children

	// DDL — ALTER TABLE nodes (T2.2).
	case *AlterTableStmt:
		Walk(v, n.Name)
		for _, action := range n.Actions {
			Walk(v, action)
		}
	case *AlterTableAction:
		if n.Column != nil {
			Walk(v, n.Column)
		}
		if n.FieldType != nil {
			Walk(v, n.FieldType)
		}
		if n.NewTableName != nil {
			Walk(v, n.NewTableName)
		}
		if n.Partition != nil {
			Walk(v, n.Partition)
		}
		if n.PartitionDist != nil {
			Walk(v, n.PartitionDist)
		}
		for _, prop := range n.PartitionProps {
			Walk(v, prop)
		}
		if n.Rollup != nil {
			Walk(v, n.Rollup)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		if n.Distribution != nil {
			Walk(v, n.Distribution)
		}
		for _, col := range n.Columns {
			if col != n.Column {
				Walk(v, col)
			}
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
		if n.Index != nil {
			Walk(v, n.Index)
		}
		if n.KeyDesc != nil {
			Walk(v, n.KeyDesc)
		}
		if n.Call != nil {
			Walk(v, n.Call)
		}

	// DDL — VIEW nodes (T2.4).
	case *ViewColumn:
		// leaf-ish node, no Node children
	case *CreateViewStmt:
		Walk(v, n.Name)
		for _, col := range n.Columns {
			Walk(v, col)
		}
		if n.Query != nil {
			Walk(v, n.Query)
		}
	case *AlterViewStmt:
		Walk(v, n.Name)
		for _, col := range n.Columns {
			Walk(v, col)
		}
		if n.Query != nil {
			Walk(v, n.Query)
		}
	case *DropViewStmt:
		Walk(v, n.Name)

	// DML — INSERT statement (T4.1).
	case *InsertStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
		for _, prop := range n.FileTarget {
			Walk(v, prop)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		for _, prop := range n.KeyPartitions {
			Walk(v, prop)
		}
		for _, row := range n.Values {
			walkNodes(v, row)
		}
		if n.Query != nil {
			Walk(v, n.Query)
		}

	// DML — UPDATE / DELETE nodes (T4.2).
	case *Assignment:
		Walk(v, n.Column)
		Walk(v, n.Value)
	case *UpdateStmt:
		if n.With != nil {
			Walk(v, n.With)
		}
		Walk(v, n.Target)
		for _, a := range n.Assignments {
			Walk(v, a)
		}
		walkNodes(v, n.From)
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *DeleteStmt:
		if n.With != nil {
			Walk(v, n.With)
		}
		Walk(v, n.Target)
		walkNodes(v, n.Using)
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *DataCacheSelectStmt:
		for _, item := range n.Items {
			Walk(v, item)
		}
		if n.From != nil {
			Walk(v, n.From)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}

	// DML — TRUNCATE TABLE / LOAD / EXPORT nodes (T6.1).
	case *TruncateTableStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
	case *LoadDataDesc:
		if n.SourceTable != nil {
			Walk(v, n.SourceTable)
		}
		if n.Target != nil {
			Walk(v, n.Target)
		}
		for _, prop := range n.FormatProps {
			Walk(v, prop)
		}
		for _, e := range n.ColumnMappings {
			Walk(v, e)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *LoadDataStmt:
		for _, desc := range n.DataDescs {
			Walk(v, desc)
		}
		for _, prop := range n.BrokerProperties {
			Walk(v, prop)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterLoadStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *ExportStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
		for _, prop := range n.KeyPartitions {
			Walk(v, prop)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		for _, prop := range n.BrokerProperties {
			Walk(v, prop)
		}

	// Streaming load management nodes (T6.2).
	case *CreateRoutineLoadStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.OnTable != nil {
			Walk(v, n.OnTable)
		}
		for _, prop := range n.JobProperties {
			Walk(v, prop)
		}
		for _, prop := range n.DataSourceProperties {
			Walk(v, prop)
		}
	case *AlterRoutineLoadStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		for _, prop := range n.DataSourceProperties {
			Walk(v, prop)
		}
	case *PauseRoutineLoadStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
	case *ResumeRoutineLoadStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
	case *StopRoutineLoadStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
	case *ShowRoutineLoadStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
		for _, item := range n.OrderBy {
			Walk(v, item)
		}
		if n.Limit != nil {
			Walk(v, n.Limit)
		}
		if n.Offset != nil {
			Walk(v, n.Offset)
		}
	case *ShowRoutineLoadTaskStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *SyncStmt:
		// leaf node, no children

	// DML — MERGE INTO nodes (T4.3).

	// DDL — Materialized View nodes (T5.1).
	case *MTMVRefreshTrigger:
		// leaf-ish node, no Node children

	case *CreateMTMVStmt:
		Walk(v, n.Name)
		for _, col := range n.Columns {
			Walk(v, col)
		}
		if n.RefreshTrigger != nil {
			Walk(v, n.RefreshTrigger)
		}
		if n.PartitionBy != nil {
			Walk(v, n.PartitionBy)
		}
		if n.DistributedBy != nil {
			Walk(v, n.DistributedBy)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		if n.Query != nil {
			Walk(v, n.Query)
		}

	case *AlterMTMVStmt:
		Walk(v, n.Name)
		if n.NewName != nil {
			Walk(v, n.NewName)
		}
		if n.ReplaceTarget != nil {
			Walk(v, n.ReplaceTarget)
		}
		if n.SwapWith != nil {
			Walk(v, n.SwapWith)
		}
		if n.RefreshTrigger != nil {
			Walk(v, n.RefreshTrigger)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}

	case *DropMTMVStmt:
		Walk(v, n.Name)
		if n.OnBase != nil {
			Walk(v, n.OnBase)
		}

	case *RefreshMTMVStmt:
		Walk(v, n.Name)

	case *PauseMTMVJobStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}

	case *ResumeMTMVJobStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}

	case *CancelMTMVTaskStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}

	// DDL — CATALOG nodes (T5.2).
	case *CreateCatalogStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterCatalogStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropCatalogStmt:
		// leaf-ish node, name stored as string
	case *RefreshCatalogStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	// DDL — STORAGE VAULT nodes (T5.3).

	// DDL — STORAGE VOLUME nodes (StarRocks.g4:782-822).
	case *CreateStorageVolumeStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterStorageVolumeStmt:
		for _, clause := range n.Clauses {
			Walk(v, clause)
		}
	case *AlterStorageVolumeClause:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropStorageVolumeStmt:
		// leaf-ish node, name stored as string
	case *DescStorageVolumeStmt:
		// leaf-ish node, name stored as string

	// DDL — WAREHOUSE nodes (StarRocks.g4:2038-2053).
	case *CreateWarehouseStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropWarehouseStmt:
		// leaf-ish node, no Node children
	case *SuspendWarehouseStmt:
		// leaf-ish node, no Node children
	case *ResumeWarehouseStmt:
		// leaf-ish node, no Node children

	// DDL — STORAGE POLICY nodes (T5.3).
	case *CreateStoragePolicyStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterStoragePolicyStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropStoragePolicyStmt:
		// leaf-ish node, no Node children

	// DDL — REPOSITORY nodes (T5.3).
	case *CreateRepositoryStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterRepositoryStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropRepositoryStmt:
		// leaf-ish node, no Node children

	// DDL — STAGE nodes (T5.3).

	// DDL — FILE nodes (T5.3).
	case *CreateFileStmt:
		if n.Catalog != nil {
			Walk(v, n.Catalog)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropFileStmt:
		if n.Catalog != nil {
			Walk(v, n.Catalog)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}

	// Workload management DDL nodes (T5.4).
	case *CreateResourceStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterResourceStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropResourceStmt:
		// leaf-ish node, no Node children
	// Security DDL nodes (T5.5).
	case *CreateRowPolicyStmt:
		if n.On != nil {
			Walk(v, n.On)
		}
	case *DropRowPolicyStmt:
		if n.On != nil {
			Walk(v, n.On)
		}
	case *CreateEncryptKeyStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
	case *DropEncryptKeyStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
	case *DictionaryColumn:
		// leaf-ish node, no Node children
	case *CreateDictionaryStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.UsingTable != nil {
			Walk(v, n.UsingTable)
		}
		for _, col := range n.Columns {
			Walk(v, col)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterDictionaryStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropDictionaryStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
	case *RefreshDictionaryStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
	case *CreateRoleStmt:
		// leaf-ish node, no Node children
	case *AlterRoleStmt:
		// leaf-ish node, no Node children
	case *DropRoleStmt:
		// leaf-ish node, no Node children
	case *UserIdentity:
		// leaf node, no Node children
	case *CreateUserStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *AlterUserStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropUserStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
	case *SetPasswordStmt:
		if n.For != nil {
			Walk(v, n.For)
		}
	// DCL nodes (T7.1).
	case *GrantStmt:
		for _, o := range n.Objects {
			Walk(v, o)
		}
		for _, args := range n.FunctionArgs {
			for _, a := range args {
				Walk(v, a)
			}
		}
	case *RevokeStmt:
		for _, o := range n.Objects {
			Walk(v, o)
		}
		for _, args := range n.FunctionArgs {
			for _, a := range args {
				Walk(v, a)
			}
		}

	// TCL — Transaction Control Language nodes (T7.2).
	case *BeginStmt:
		// leaf node, no Node children
	case *CommitStmt:
		// leaf node, no Node children
	case *RollbackStmt:
		// leaf node, no Node children

	// Utility statement nodes (T7.3).
	case *ShowStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}

	// Job DDL nodes (T8.1).
	case *JobSchedule:
		// leaf-ish node, no Node children

	case *CreateJobStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.Schedule != nil {
			Walk(v, n.Schedule)
		}
		if n.DoStmt != nil {
			Walk(v, n.DoStmt)
		}

	case *AlterJobStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		if n.NewStmt != nil {
			Walk(v, n.NewStmt)
		}

	case *DropJobStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *DescribeStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *ExplainStmt:
		if n.Query != nil {
			Walk(v, n.Query)
		}
	case *OptimizerTraceStmt:
		if n.Query != nil {
			Walk(v, n.Query)
		}
	case *UseStmt:
		// leaf-ish node, names stored as strings
	case *SetStmt:
		for _, item := range n.Items {
			Walk(v, item)
		}
	case *SetItem:
		if n.Value != nil {
			Walk(v, n.Value)
		}
	case *UnsetStmt:
		// leaf-ish node, names stored as strings
	case *HelpStmt:
		// leaf node
	// Admin / System cluster-management nodes (T7.4).
	case *AdminStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *SystemAlterStmt:
		if n.Clause != nil {
			Walk(v, n.Clause)
		}
		for _, prop := range n.SetClause {
			Walk(v, prop)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *CancelDecommissionStmt:
		// leaf-ish node, hosts stored as strings

	// Utility / admin command nodes (T7.5).
	case *BackupStmt:
		for _, catalog := range n.ExternalCatalogs {
			Walk(v, catalog)
		}
		for _, tbl := range n.Tables {
			Walk(v, tbl)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *RestoreStmt:
		for _, catalog := range n.ExternalCatalogs {
			Walk(v, catalog)
		}
		for _, tbl := range n.Tables {
			Walk(v, tbl)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *KillStmt:
		// leaf-ish node, no Node children
	case *LockTablesStmt:
		for _, item := range n.Items {
			Walk(v, item)
		}
	case *LockItem:
		if n.Table != nil {
			Walk(v, n.Table)
		}
	case *UnlockTablesStmt:
		// leaf node, no children
	case *InstallPluginStmt:
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *UninstallPluginStmt:
		// leaf node, no children
	case *WarmUpStmt:
		// leaf-ish node, target stored as raw text
	case *CleanStmt:
		// leaf-ish node, target stored as raw text
	case *CancelStmt:
		// leaf-ish node, target stored as raw text
	case *RecoverStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.FromTable != nil {
			Walk(v, n.FromTable)
		}

	case *PauseJobStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}

	case *ResumeJobStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}

	case *CancelTaskStmt:
		if n.For != nil {
			Walk(v, n.For)
		}

	case *ShowJobStmt:
		if n.Where != nil {
			Walk(v, n.Where)
		}

	case *ShowJobTaskStmt:
		if n.For != nil {
			Walk(v, n.For)
		}

	case *TaskSchedule:
		// leaf node: START, interval and unit are stored as strings

	case *SubmitTaskStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		if n.Schedule != nil {
			Walk(v, n.Schedule)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		if n.Statement != nil {
			Walk(v, n.Statement)
		}

	case *DropTaskStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}

	// Statistics / Analyze / Constraint management nodes (T8.3).
	case *ShowConstraintsStmt:
		if n.Table != nil {
			Walk(v, n.Table)
		}
	case *AnalyzeStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *ShowAnalyzeStmt:
		if n.For != nil {
			Walk(v, n.For)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *ShowStatsStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
		if n.Where != nil {
			Walk(v, n.Where)
		}
	case *DropStatsStmt:
		if n.Target != nil {
			Walk(v, n.Target)
		}
	case *KillAnalyzeStmt:
		// leaf node, no children

	// DDL/DML — Stored Procedure nodes (T8.2).
	case *ProcedureParam:
		if n.Type != nil {
			Walk(v, n.Type)
		}
	case *CreateProcedureStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}
		for _, param := range n.Parameters {
			Walk(v, param)
		}
	case *DropProcedureStmt:
		if n.Name != nil {
			Walk(v, n.Name)
		}

	// Statement families the fork's tail added.
	case *RefreshExternalTableStmt:
		Walk(v, n.Name)
	case *ExternalCatalogRef:
		// leaf node, no children
	case *CreateResourceGroupStmt:
		Walk(v, n.Name)
		walkNodeLists(v, n.Classifiers)
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropResourceGroupStmt:
		Walk(v, n.Name)
	case *AlterResourceGroupStmt:
		Walk(v, n.Name)
		walkNodeLists(v, n.Classifiers)
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *CreateDataCacheRuleStmt:
		if n.Where != nil {
			Walk(v, n.Where)
		}
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DropDataCacheRuleStmt, *ClearDataCacheRulesStmt, *TruncatePlanAdvisorStmt:
		// leaf nodes, no children
	case *CreatePipeStmt:
		Walk(v, n.Name)
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
		if n.Insert != nil {
			Walk(v, n.Insert)
		}
	case *DropPipeStmt:
		Walk(v, n.Name)
	case *AlterPipeStmt:
		Walk(v, n.Name)
		for _, prop := range n.Properties {
			Walk(v, prop)
		}
	case *DescPipeStmt:
		Walk(v, n.Name)
	case *AlterPlanAdvisorStmt:
		if n.Query != nil {
			Walk(v, n.Query)
		}
	case *TranslateStmt:
		// leaf node, no children
	case *PrepareStmt:
		Walk(v, n.Name)
		if n.Query != nil {
			Walk(v, n.Query)
		}
	case *ExecuteStmt:
		Walk(v, n.Name)
	case *DeallocateStmt:
		Walk(v, n.Name)
	case *ExecuteAsStmt:
		if n.User != nil {
			Walk(v, n.User)
		}
	case *BlacklistStmt:
		// leaf node, no children
	}
}

// walkNodeLists walks a list of expression lists, as a resource group's
// classifiers are.
func walkNodeLists(v Visitor, lists [][]Node) {
	for _, list := range lists {
		for _, n := range list {
			Walk(v, n)
		}
	}
}
