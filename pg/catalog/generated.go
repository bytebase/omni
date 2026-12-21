package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// SQLlanguageId is the OID of the sql language, the language a function the
// planner may inline is written in.
//
// pg: src/include/catalog/pg_language.dat — sql
const SQLlanguageId uint32 = 14

// tableOidAttNum is the attribute number of tableoid, the one system column
// a generation expression may read.
//
// pg: src/include/access/sysattr.h — TableOidAttributeNumber
const tableOidAttNum int16 = -6

// analyzeGenerationExpr analyzes a generation expression against rel under
// EXPR_KIND_GENERATED_COLUMN: of the system columns it reads only tableoid,
// and it holds no parameter, aggregate, grouping operation, window function
// or set-returning function, and no subquery, which CREATE TABLE and ADD
// COLUMN refuse before analysis too (rawExprContainsSubLink).
//
// pg: src/backend/parser/parse_expr.c:1870 (REL_18_7) — transformSubLink
// pg: src/backend/parser/parse_relation.c:752 (REL_18_7) — scanNSItemForColumn
// pg: src/backend/parser/parse_agg.c:561 (REL_18_7) — check_agglevels_and_constraints
// pg: src/backend/parser/parse_func.c:2709 (REL_18_7) — check_srf_call_placement
func (c *Catalog) analyzeGenerationExpr(expr nodes.Node, rel *Relation) (AnalyzedExpr, error) {
	ac := &analyzeCtx{
		catalog:       c,
		query:         &Query{RangeTable: []*RangeTableEntry{c.buildRelationRTE(rel)}},
		opts:          AnalyzeOptions{DisallowParams: true},
		systemColumns: true,
	}
	analyzed, err := ac.transformExpr(expr)
	if err != nil {
		return nil, err
	}
	var refusal error
	WalkAnalyzedExpr(analyzed, func(e AnalyzedExpr) bool {
		switch v := e.(type) {
		case *SubLinkExpr:
			refusal = &Error{Code: CodeFeatureNotSupported, Message: "cannot use subquery in column generation expression"}
		case *VarExpr:
			if v.LevelsUp == 0 && v.AttNum < 0 && v.AttNum != tableOidAttNum {
				refusal = &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("cannot use system column %q in column generation expression", SystemColumnName(v.AttNum))}
			}
		case *AggExpr:
			refusal = &Error{Code: CodeGroupingError, Message: "aggregate functions are not allowed in column generation expressions"}
		case *GroupingFuncExpr:
			refusal = &Error{Code: CodeGroupingError, Message: "grouping operations are not allowed in column generation expressions"}
		case *WindowFuncExpr:
			refusal = &Error{Code: CodeWindowingError, Message: "window functions are not allowed in column generation expressions"}
		case *FuncCallExpr:
			if proc := c.procByOID[v.FuncOID]; proc != nil && proc.RetSet {
				refusal = &Error{Code: CodeFeatureNotSupported, Message: "set-returning functions are not allowed in column generation expressions"}
			}
		case *JsonConstructorExprQ:
			// JSON_ARRAYAGG and JSON_OBJECTAGG are aggregates, or window
			// functions with OVER.
			if v.ConstructorType == JsonConstructorArrayAgg || v.ConstructorType == JsonConstructorObjectAgg {
				refusal = &Error{Code: CodeGroupingError, Message: "aggregate functions are not allowed in column generation expressions"}
				if v.HasOver {
					refusal = &Error{Code: CodeWindowingError, Message: "window functions are not allowed in column generation expressions"}
				}
			}
		}
		return refusal == nil
	})
	if refusal != nil {
		return nil, refusal
	}
	return analyzed, nil
}

// checkGenerationExpr runs the checks cookDefault makes on a generation
// expression of rel, STORED or VIRTUAL, before it coerces the expression to
// the column's type: the expression reads no generated column and no whole
// row, and is immutable once planned. expr is the analyzed expression before
// that coercion, so a cast to the column's type is not checked, as
// PostgreSQL does not check it.
//
// pg: src/backend/catalog/heap.c:3736 (REL_18_7) — cookDefault
func (c *Catalog) checkGenerationExpr(rel *Relation, expr AnalyzedExpr) error {
	if err := checkNestedGenerated(rel, expr); err != nil {
		return err
	}
	if c.plannedMutable(expr) {
		return errInvalidObjectDefinition("generation expression is not immutable")
	}
	return nil
}

// checkNestedGenerated refuses a generation expression that reads a
// generated column of rel, the column itself among them, or the whole row.
//
// pg: src/backend/catalog/heap.c:3577 (REL_18_7) — check_nested_generated_walker
func checkNestedGenerated(rel *Relation, expr AnalyzedExpr) error {
	var err error
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if err != nil {
			return false
		}
		v, ok := e.(*VarExpr)
		if !ok || v.LevelsUp != 0 {
			return true
		}
		if v.AttNum == 0 {
			err = errInvalidObjectDefinition("cannot use whole-row variable in column generation expression\nDetail: This would cause the generated column to depend on its own value.")
			return false
		}
		if ci := indexOfAttNum(rel, v.AttNum); ci >= 0 && rel.Columns[ci].Generated != 0 {
			err = errInvalidObjectDefinition(fmt.Sprintf("cannot use generated column %q in column generation expression\nDetail: A generated column cannot reference another generated column.", rel.Columns[ci].Name))
			return false
		}
		return true
	})
	return err
}

// plannedMutable reports whether expr calls a mutable function once the
// planner has simplified it, as contain_mutable_functions_after_planning
// asks. Planning inlines a SQL function and folds constants, either of which
// can remove a mutable call, so an expression whose answer depends on them
// counts as immutable: a SQL function the planner may inline, a strict call
// with an argument that may fold to NULL, which folds to NULL, a CASE arm,
// COALESCE argument or AND/OR argument beside one that may fold to a
// constant, and a field taken from a ROW(...). What is left is checked as
// contain_mutable_functions does.
//
// pg: src/backend/optimizer/util/clauses.c — contain_mutable_functions_after_planning
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator
func (c *Catalog) plannedMutable(expr AnalyzedExpr) bool {
	m := &mutability{c: c, mutable: map[AnalyzedExpr]bool{}, variable: map[AnalyzedExpr]bool{}}
	return m.mutable1(expr)
}

// mutability answers plannedMutable for each node of one expression once,
// so a node is read in time linear in the expression however deeply the
// questions nest.
type mutability struct {
	c        *Catalog
	mutable  map[AnalyzedExpr]bool
	variable map[AnalyzedExpr]bool
}

func (m *mutability) mutable1(e AnalyzedExpr) bool {
	if e == nil {
		return false
	}
	if got, ok := m.mutable[e]; ok {
		return got
	}
	got := m.compute(e)
	m.mutable[e] = got
	return got
}

func (m *mutability) compute(e AnalyzedExpr) bool {
	c := m.c
	switch v := e.(type) {
	case *FuncCallExpr:
		if c.mayInlineFunction(v.FuncOID) || m.foldsToNull(v.FuncOID, v.Args...) {
			return false
		}
		if c.isProcMutable(v.FuncOID) {
			return true
		}
	case *OpExpr:
		fn := c.operatorFunction(v.OpOID)
		if c.mayInlineFunction(fn) || m.foldsToNull(fn, v.Left, v.Right) {
			return false
		}
		if c.isProcMutable(fn) {
			return true
		}
	case *DistinctExprQ:
		if c.isProcMutable(c.operatorFunction(v.OpOID)) {
			return true
		}
	case *NullIfExprQ:
		if c.isProcMutable(c.operatorFunction(v.OpOID)) {
			return true
		}
	case *ScalarArrayOpExpr:
		if c.isProcMutable(c.operatorFunction(v.OpOID)) {
			return true
		}
	case *RowCompareExprQ:
		for _, op := range v.OpNos {
			if c.isProcMutable(c.operatorFunction(op)) {
				return true
			}
		}
	case *CoerceViaIOExpr:
		if m.mayFoldToNull(v.Arg) {
			return false
		}
		var inType uint32
		if v.Arg != nil {
			inType = v.Arg.exprType()
		}
		if c.typeIOMutable(inType, false) || c.typeIOMutable(v.ResultType, true) {
			return true
		}
	case *SQLValueFuncExpr:
		return true
	case *CaseExprQ:
		if v.Arg != nil {
			if m.mayFold(v.Arg) {
				return false
			}
		} else {
			for _, w := range v.When {
				if w != nil && m.mayFold(w.Condition) {
					return false
				}
			}
		}
	case *CoalesceExprQ:
		for _, arg := range v.Args {
			if !isNullConst(arg) && m.mayFold(arg) {
				return false
			}
		}
	case *BoolExprQ:
		if v.Op != BoolNot {
			for _, arg := range v.Args {
				if !isNeutralBoolConst(v.Op, arg) && m.mayFold(arg) {
					return false
				}
			}
		}
	case *FieldSelectExprQ:
		if _, ok := v.Arg.(*RowExprQ); ok {
			return false
		}
	}
	for _, child := range AnalyzedExprChildren(e) {
		if m.mutable1(child) {
			return true
		}
	}
	return false
}

// mayFold reports whether planning may reduce e to a constant: it reads no
// column and calls nothing mutable.
func (m *mutability) mayFold(e AnalyzedExpr) bool {
	return !m.readsVariable(e) && !m.mutable1(e)
}

// readsVariable reports whether e reads a column, or the CASE operand a
// WHEN compares, which is no constant once its CASE's operand is none.
func (m *mutability) readsVariable(e AnalyzedExpr) bool {
	if got, ok := m.variable[e]; ok {
		return got
	}
	got := false
	switch e.(type) {
	case *VarExpr:
		got = true
	default:
		for _, child := range AnalyzedExprChildren(e) {
			if m.readsVariable(child) {
				got = true
				break
			}
		}
	}
	m.variable[e] = got
	return got
}

// mayInlineFunction reports whether the planner may replace a call of fn by
// its body: a SQL function that is no procedure, security definer,
// set-returning or record-returning function and sets no configuration
// parameter. Whether its body is a single expression is not checked, so a
// SQL function the planner keeps counts as one it may inline.
//
// pg: src/backend/optimizer/util/clauses.c — inline_function
func (c *Catalog) mayInlineFunction(fn uint32) bool {
	if up := c.userProcs[fn]; up != nil {
		return strings.EqualFold(up.Language, "sql") && up.Kind != 'p' && !up.SecDef && !up.RetSet &&
			up.RetType != RECORDOID && len(up.SetConfig) == 0
	}
	bp := c.procByOID[fn]
	return bp != nil && bp.Lang == SQLlanguageId && bp.Kind == 'f' && !bp.SecDef && !bp.RetSet && bp.RetType != RECORDOID
}

// foldsToNull reports whether a call of the strict function fn with args
// may be replaced by NULL, as the planner does, whatever the function's
// volatility, once an argument has folded to a NULL constant: abs(NULL) in
// random() + abs(NULL::float8) folds first. An argument that may fold to a
// constant other than a written one may fold to NULL.
//
// pg: src/backend/optimizer/util/clauses.c — evaluate_function
func (m *mutability) foldsToNull(fn uint32, args ...AnalyzedExpr) bool {
	bp := m.c.procByOID[fn]
	if bp == nil || !bp.IsStrict || bp.RetSet || bp.RetType == RECORDOID {
		return false
	}
	for _, arg := range args {
		if m.mayFoldToNull(arg) {
			return true
		}
	}
	return false
}

// mayFoldToNull reports whether planning may reduce e to a NULL constant: it
// may fold to a constant, and is no non-NULL constant written as one.
func (m *mutability) mayFoldToNull(e AnalyzedExpr) bool {
	return e != nil && !isNonNullConst(e) && m.mayFold(e)
}

// isNonNullConst reports whether e is a constant other than NULL, cast or
// not.
func isNonNullConst(e AnalyzedExpr) bool {
	switch v := e.(type) {
	case *ConstExpr:
		return !v.IsNull
	case *RelabelExpr:
		return isNonNullConst(v.Arg)
	case *CoerceViaIOExpr:
		return isNonNullConst(v.Arg)
	case *FuncCallExpr:
		return v.CoerceFormat != 0 && len(v.Args) > 0 && isNonNullConst(v.Args[0])
	}
	return false
}

// typeIOMutable reports whether the output function of typeOID, or its
// input function, is mutable, as an I/O coercion calls them; a domain reads
// and writes through its base type. A type the catalog records no I/O
// function for is an enum, a composite, a range, a multirange or an array,
// read and written by enum_in and enum_out, record_in and record_out,
// range_in and range_out, multirange_in and multirange_out, or array_in and
// array_out, all stable.
//
// pg: src/backend/nodes/nodeFuncs.c — check_functions_in_node (CoerceViaIO)
func (c *Catalog) typeIOMutable(typeOID uint32, input bool) bool {
	for dt := c.domainTypes[typeOID]; dt != nil; dt = c.domainTypes[typeOID] {
		typeOID = dt.BaseTypeOID
	}
	bt := c.typeByOID[typeOID]
	if bt == nil {
		return false
	}
	fn := bt.Output
	if input {
		fn = bt.Input
	}
	if fn != 0 {
		return c.isProcMutable(fn)
	}
	return bt.Category == 'A' || bt.Type == 'e' || bt.Type == 'c' || bt.Type == 'r' || bt.Type == 'm'
}

// operatorFunction is the function an operator calls, or 0.
func (c *Catalog) operatorFunction(op uint32) uint32 {
	if o := c.operByOID[op]; o != nil {
		return o.Code
	}
	return 0
}

// isNullConst reports whether e is a NULL constant, cast or not.
func isNullConst(e AnalyzedExpr) bool {
	switch v := e.(type) {
	case *ConstExpr:
		return v.IsNull
	case *RelabelExpr:
		return isNullConst(v.Arg)
	case *CoerceViaIOExpr:
		return isNullConst(v.Arg)
	case *FuncCallExpr:
		return v.CoerceFormat != 0 && len(v.Args) > 0 && isNullConst(v.Args[0])
	}
	return false
}

// isNeutralBoolConst reports whether arg is a constant the planner drops
// from an AND or OR without deciding it: TRUE in an AND, FALSE in an OR, or
// NULL in either.
//
// pg: src/backend/optimizer/util/clauses.c — simplify_and_arguments, simplify_or_arguments
func isNeutralBoolConst(op BoolOpType, arg AnalyzedExpr) bool {
	k, ok := arg.(*ConstExpr)
	if !ok || k.TypeOID != BOOLOID {
		return false
	}
	if k.IsNull {
		return true
	}
	value := strings.ToLower(k.Value)
	if op == BoolAnd {
		return value == "true" || value == "t"
	}
	return value == "false" || value == "f"
}

// checkPartitionKeyColumn refuses a generated column named as a partition
// key: one a partition's key names may be its parent's.
//
// pg: src/backend/commands/tablecmds.c:20580 (REL_18_7) — ComputePartitionAttrs
func checkPartitionKeyColumn(cd ColumnDef) error {
	if cd.Generated != 0 {
		return errGeneratedPartitionKey(cd.Name)
	}
	return nil
}

// checkPartitionKeyExpr refuses a partition key expression that reads a
// generated column of rel, the whole row reading every column.
//
// pg: src/backend/commands/tablecmds.c:20662 (REL_18_7) — ComputePartitionAttrs
func checkPartitionKeyExpr(rel *Relation, expr AnalyzedExpr) error {
	read := make(map[int16]bool)
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if v, ok := e.(*VarExpr); ok && v.LevelsUp == 0 {
			read[v.AttNum] = true
		}
		return true
	})
	for _, col := range rel.Columns {
		if col.Generated != 0 && (read[col.AttNum] || read[0]) {
			return errGeneratedPartitionKey(col.Name)
		}
	}
	return nil
}

func errGeneratedPartitionKey(colName string) error {
	return errInvalidObjectDefinition(fmt.Sprintf("cannot use generated column in partition key\nDetail: Column %q is a generated column.", colName))
}

// mergeChildGeneration merges what a child's own definition of a column says
// of generation into cd, against the generated kind and expression it
// inherits: a generated parent column takes no default or identity in the
// child, and a generation expression only of its own kind, which replaces
// the parent's; a child column that gives none becomes generated as its
// parent's is. A column whose parent is not generated cannot be, from
// PostgreSQL 16; before, it may.
//
// Before 16 a generated parent column takes no generation expression in the
// child either (42611), which is left unjudged here: the SDL restates an
// inherited generated column's expression in the child (pg/driver's
// childGeneration gap), and refusing it would refuse the catalog's own SDL.
//
// pg: src/backend/commands/tablecmds.c:3359 (REL_18_7) — MergeChildAttribute
// pg: src/backend/commands/tablecmds.c:3072 (REL_18_7) — MergeAttributes
// pg: src/backend/commands/tablecmds.c:2972 (REL_15_20) — MergeAttributes
func (c *Catalog) mergeChildGeneration(cd *ColumnDef, inhKind byte, inhExpr string, ownDefault bool) error {
	if inhKind == 0 {
		if cd.Generated != 0 && c.release.childGeneratedIffParent {
			return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf(
				"child column %q specifies generation expression\nHint: A child table column cannot be generated unless its parent column is.", cd.Name)}
		}
		return nil
	}
	switch {
	case cd.Generated == 0 && ownDefault:
		return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf("column %q inherits from generated column but specifies default", cd.Name)}
	case cd.Identity != 0:
		return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf("column %q inherits from generated column but specifies identity", cd.Name)}
	case cd.Generated != 0 && cd.Generated != inhKind:
		return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf(
			"column %q inherits from generated column of different kind\nDetail: Parent column is %s, child column is %s.",
			cd.Name, generatedKindName(inhKind), generatedKindName(cd.Generated))}
	case cd.Generated == 0:
		cd.Generated, cd.GenerationExpr = inhKind, inhExpr
	}
	return nil
}

// mergeLikeExprIntoGenerated merges cd, a column whose default or generation
// expression LIKE copied, with the generated column a parent gives. LIKE
// marks the column generated as it expands, and stores its expression only
// once the table exists, by dropping the column's: the parent's generation
// expression, which from PostgreSQL 15 is internal to the column and cannot
// be dropped alone (2BP01). Before, LIKE's expression replaces it, and the
// column stays generated. Before 16 a generated mark under a generated
// parent column is refused first (42611).
//
// pg: src/backend/parser/parse_utilcmd.c — transformTableLikeClause, expandTableLikeClause
// pg: src/backend/commands/tablecmds.c:2972 (REL_15_20) — MergeAttributes
// pg: src/backend/commands/tablecmds.c — ATExecCookedColumnDefault
// pg: src/backend/catalog/pg_attrdef.c — StoreAttrDefault (15: DEPENDENCY_INTERNAL)
func (c *Catalog) mergeLikeExprIntoGenerated(cd *ColumnDef, schema *Schema, relName string, inhKind byte, inhExpr string) error {
	likeExpr := cd.Default
	if cd.Generated != 0 {
		likeExpr = cd.GenerationExpr
		if !c.release.childGeneratedIffParent {
			return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf(
				"child column %q specifies generation expression\nHint: Omit the generation expression in the definition of the child table column to inherit the generation expression from the parent table.", cd.Name)}
		}
		if err := c.mergeChildGeneration(cd, inhKind, inhExpr, false); err != nil {
			return err
		}
	}
	if c.release.generationExpressionsInternal {
		table := c.qualifiedIfHidden(schema.OID, relName)
		col := quoteIdentifier(cd.Name)
		return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
			"cannot drop default value for column %s of table %s because column %s of table %s requires it\nHint: You can drop column %s of table %s instead.",
			col, table, col, table, col, table)}
	}
	cd.Generated, cd.GenerationExpr, cd.Default = inhKind, likeExpr, ""
	return nil
}
