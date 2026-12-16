package catalog

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// transformSortClause returns a sort clause for each ORDER BY item of clause:
// the query's, or a window's, where a number is a constant and a name never
// an output column's.
//
// pg: src/backend/parser/parse_clause.c — transformSortClause, addTargetToSortList
func (ac *analyzeCtx) transformSortClause(list *nodes.List, clause *queryClause) ([]*SortGroupClause, error) {
	if list == nil {
		return nil, nil
	}
	var out []*SortGroupClause
	for _, item := range list.Items {
		sb, ok := item.(*nodes.SortBy)
		if !ok {
			continue
		}
		tle, err := ac.findTargetEntry(sb.Node, clause)
		if err != nil {
			return nil, err
		}
		if err := ac.textIfUnknown(tle); err != nil {
			return nil, err
		}
		typ := tle.Expr.exprType()
		if sb.SortbyDir != nodes.SORTBY_USING && ac.strict() && !ac.catalog.hasOrderingOp(typ, "<") {
			return nil, errNoOrderingOp(ac.catalog.typeName(typ))
		}
		order, err := ac.catalog.sortOrder(sb, typ)
		if err != nil {
			return nil, err
		}
		if c := ac.groupRef(tle); !containsRef(out, c.TLESortGroupRef) {
			c.SortOrder = order
			out = append(out, c)
		}
	}
	return out, nil
}

// textIfUnknown makes a literal of no type that a query sorts or groups by
// text.
func (ac *analyzeCtx) textIfUnknown(tle *TargetEntry) (err error) {
	if tle.Expr.exprType() == UNKNOWNOID {
		tle.Expr, err = ac.catalog.coerceToTargetTypeWithFormat(tle.Expr, UNKNOWNOID, TEXTOID, 'i', 'i')
	}
	return err
}

// groupRef returns a clause referring to tle.
//
// pg: src/backend/parser/parse_clause.c — assignSortGroupRef
func (ac *analyzeCtx) groupRef(tle *TargetEntry) *SortGroupClause {
	if tle.ResSortGroupRef == 0 {
		var last uint32
		for _, te := range ac.query.TargetList {
			last = max(last, te.ResSortGroupRef)
		}
		tle.ResSortGroupRef = last + 1
	}
	return &SortGroupClause{TLESortGroupRef: tle.ResSortGroupRef}
}

func containsRef(list []*SortGroupClause, ref uint32) bool {
	return slices.ContainsFunc(list, func(c *SortGroupClause) bool { return c.TLESortGroupRef == ref })
}

// sortOrder reads a sort item's direction, or its USING operator, and its
// NULLS option for a value of type typ.
//
// pg: src/backend/parser/parse_clause.c — addTargetToSortList
func (c *Catalog) sortOrder(sb *nodes.SortBy, typ uint32) (SortOrder, error) {
	var o SortOrder
	switch sb.SortbyDir {
	case nodes.SORTBY_DESC:
		o.Descending = true
	case nodes.SORTBY_USING:
		ref := opRefOf(sb.UseOp)
		op, _, _, err := c.resolveOperator(ref, typ, typ, false)
		if err != nil {
			return o, err
		}
		switch ref.name {
		case ">", "~>~", "*>":
			o.Descending = true
		case "<", "~<~", "*<":
		default:
			if op.OID < FirstNormalObjectId && !c.snapshot {
				return o, &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("operator %s is not a valid ordering operator", ref.name)}
			}
		}
		if op.OID >= FirstNormalObjectId || ref.name != "<" && ref.name != ">" {
			o.UsingOp = op.OID
		}
	}
	switch sb.SortbyNulls {
	case nodes.SORTBY_NULLS_FIRST:
		o.NullsFirst = true
	case nodes.SORTBY_NULLS_LAST:
	default:
		o.NullsFirst = o.Descending
	}
	return o, nil
}

// findTargetEntry finds the target entry an item of GROUP BY, ORDER BY,
// DISTINCT ON or a window refers to, adding a junk one for an expression that
// is in none. In a window an item is an expression alone.
//
// pg: src/backend/parser/parse_clause.c — findTargetlistEntrySQL92, findTargetlistEntrySQL99
func (ac *analyzeCtx) findTargetEntry(n nodes.Node, clause *queryClause) (*TargetEntry, error) {
	sql92 := clause != clauseWindow
	if lit, ok := n.(*nodes.A_Const); ok && sql92 {
		if pos, ok := lit.Val.(*nodes.Integer); ok && !lit.Isnull {
			if te := nonJunkTargetEntry(ac.query.TargetList, int(pos.Ival)); te != nil {
				return te, ac.checkGroupedCalls(te, clause)
			}
			return nil, &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("%s position %d is not in select list", clause.name, pos.Ival)}
		}
		if ac.strict() {
			return nil, &Error{Code: CodeSyntaxError, Message: "non-integer constant in " + clause.name}
		}
	}
	if cr, ok := n.(*nodes.ColumnRef); ok && sql92 && cr.Fields != nil && len(cr.Fields.Items) == 1 {
		name := stringVal(cr.Fields.Items[0])
		if clause == clauseGroupBy {
			// A column of FROM comes before an output column of the name.
			v, err := ac.fromColumn(name)
			if err != nil {
				return nil, err
			}
			if v != nil {
				name = ""
			}
		}
		var found *TargetEntry
		for _, te := range ac.query.TargetList {
			if name == "" || te.ResJunk || te.ResName != name {
				continue
			}
			if found != nil && ac.strict() && !exprEqual(found.Expr, te.Expr) {
				return nil, &Error{Code: CodeAmbiguousColumn, Message: fmt.Sprintf("%s %q is ambiguous", clause.name, name)}
			}
			if found == nil {
				found = te
			}
		}
		if found != nil {
			return found, ac.checkGroupedCalls(found, clause)
		}
	}
	expr, err := ac.transformClause(n, clause)
	if err != nil {
		return nil, err
	}
	for _, te := range ac.query.TargetList {
		if exprEqual(stripImplicitCoercions(te.Expr), expr) {
			return te, nil
		}
	}
	te := &TargetEntry{
		Expr:    expr,
		ResNo:   int16(len(ac.query.TargetList) + 1),
		ResName: figureColName(n),
		ResJunk: true,
	}
	ac.query.TargetList = append(ac.query.TargetList, te)
	return te, nil
}

// fromColumn returns the column of the query's own FROM items called name, or
// nil.
//
// pg: src/backend/parser/parse_relation.c — colNameToVar (localonly)
func (ac *analyzeCtx) fromColumn(name string) (*VarExpr, error) {
	if ac.query.JoinTree == nil {
		return nil, nil
	}
	var cands []*VarExpr
	for _, jn := range ac.query.JoinTree.FromList {
		cands = append(cands, ac.findVarsInRTE(joinNodeRTIndex(jn), name)...)
	}
	if len(cands) == 0 {
		return nil, nil
	}
	return ac.pickColumn(cands, name, nil)
}

// transformGroupClause analyzes GROUP BY into the query's GroupClause, the
// distinct expressions grouped by, and GroupingSets when it has any.
//
// pg: src/backend/parser/parse_clause.c — transformGroupClause
func (ac *analyzeCtx) transformGroupClause(list *nodes.List, distinct bool) error {
	if list == nil {
		return nil
	}
	q := ac.query
	q.GroupDistinct = distinct
	items, hasSets := flattenGroupItems(list.Items, true)
	for _, item := range items {
		gs, err := ac.transformGroupingSet(item)
		if err != nil {
			return err
		}
		if gs.Kind == GroupingSetSimple {
			gs.Content = slices.DeleteFunc(gs.Content, func(c *SortGroupClause) bool {
				return slices.ContainsFunc(q.GroupingSets, func(prev *GroupingSetQ) bool {
					return prev.Kind == GroupingSetSimple && containsRef(prev.Content, c.TLESortGroupRef)
				})
			})
			if len(gs.Content) == 0 {
				continue // a column grouped by already
			}
		}
		q.GroupingSets = append(q.GroupingSets, gs)
	}
	switch {
	case !hasSets:
		q.GroupingSets = nil
	case len(q.GroupingSets) == 0:
		q.GroupingSets = []*GroupingSetQ{{Kind: GroupingSetSimple}} // GROUP BY ()
	}
	return nil
}

// flattenGroupItems expands the parenthesized lists of a GROUP BY list and the
// GROUPING SETS directly inside GROUPING SETS, and at the top level drops the
// empty grouping sets, which add nothing to the items beside them. It also
// reports whether the list has a grouping set.
//
// pg: src/backend/parser/parse_clause.c — flatten_grouping_sets
func flattenGroupItems(items []nodes.Node, top bool) (out []nodes.Node, hasSets bool) {
	for _, item := range items {
		switch v := item.(type) {
		case *nodes.RowExpr:
			if v.RowFormat == nodes.COERCE_IMPLICIT_CAST && top {
				if v.Args != nil {
					flat, _ := flattenGroupItems(v.Args.Items, true)
					out = append(out, flat...)
				}
				continue
			}
		case *nodes.GroupingSet:
			hasSets = true
			if top && v.Kind == nodes.GROUPING_SET_EMPTY {
				continue
			}
			if !top && v.Kind == nodes.GROUPING_SET_SETS {
				if v.Content != nil {
					flat, _ := flattenGroupItems(v.Content.Items, false)
					out = append(out, flat...)
				}
				continue
			}
		}
		out = append(out, item)
	}
	return out, hasSets
}

// transformGroupingSet analyzes one item of GROUP BY or of a grouping set,
// adding what it groups by to the query's GroupClause.
//
// pg: src/backend/parser/parse_clause.c — transformGroupingSet, transformGroupClauseList
func (ac *analyzeCtx) transformGroupingSet(n nodes.Node) (*GroupingSetQ, error) {
	if gs, ok := n.(*nodes.GroupingSet); ok {
		out := &GroupingSetQ{}
		switch gs.Kind {
		case nodes.GROUPING_SET_ROLLUP:
			out.Kind = GroupingSetRollup
		case nodes.GROUPING_SET_CUBE:
			out.Kind = GroupingSetCube
		case nodes.GROUPING_SET_SETS:
			out.Kind = GroupingSetSets
		default:
			return out, nil // ()
		}
		if gs.Content == nil {
			return out, nil
		}
		items := gs.Content.Items
		if gs.Kind == nodes.GROUPING_SET_SETS {
			items, _ = flattenGroupItems(items, false)
		}
		if gs.Kind == nodes.GROUPING_SET_CUBE && len(items) > 12 {
			return nil, &Error{Code: "54011", Message: "CUBE is limited to 12 elements"}
		}
		for _, item := range items {
			sub, err := ac.transformGroupingSet(item)
			if err != nil {
				return nil, err
			}
			out.Sets = append(out.Sets, sub)
		}
		return out, nil
	}

	items := []nodes.Node{n}
	if row, ok := n.(*nodes.RowExpr); ok && row.RowFormat == nodes.COERCE_IMPLICIT_CAST && row.Args != nil {
		items, _ = flattenGroupItems(row.Args.Items, true)
	}
	out := &GroupingSetQ{Kind: GroupingSetSimple}
	for _, item := range items {
		tle, err := ac.findTargetEntry(item, clauseGroupBy)
		if err != nil {
			return nil, err
		}
		if err := ac.textIfUnknown(tle); err != nil {
			return nil, err
		}
		if err := ac.catalog.checkEqualityOp(tle.Expr.exprType()); err != nil {
			return nil, err
		}
		c := ac.groupRef(tle)
		if !containsRef(ac.query.GroupClause, c.TLESortGroupRef) {
			ac.query.GroupClause = append(ac.query.GroupClause, c)
		}
		if !containsRef(out.Content, c.TLESortGroupRef) {
			out.Content = append(out.Content, c)
		}
	}
	return out, nil
}

// nameWindows enters the windows of a WINDOW clause, for the OVER clauses to
// refer to; defineWindows analyzes them once the query's other clauses are.
//
// pg: src/backend/parser/analyze.c — transformSelectStmt (p_windowdefs)
func (ac *analyzeCtx) nameWindows(list *nodes.List) {
	if list == nil {
		return
	}
	for _, item := range list.Items {
		if wd, ok := item.(*nodes.WindowDef); ok {
			ac.addWindow(wd)
		}
	}
}

func (ac *analyzeCtx) addWindow(wd *nodes.WindowDef) uint32 {
	ac.windowDefs = append(ac.windowDefs, wd)
	ac.query.WindowClause = append(ac.query.WindowClause, &WindowClauseQ{Name: wd.Name})
	return uint32(len(ac.query.WindowClause) - 1)
}

// resolveWindowDef returns the index in WindowClause of an OVER clause's
// window: the one OVER w names, or one of its own.
//
// pg: src/backend/parser/parse_agg.c — transformWindowFuncCall
func (ac *analyzeCtx) resolveWindowDef(over nodes.Node) (uint32, error) {
	wd, ok := over.(*nodes.WindowDef)
	if !ok {
		return 0, fmt.Errorf("unsupported OVER clause type: %T", over)
	}
	if wd.Name == "" {
		return ac.addWindow(wd), nil
	}
	for i, wc := range ac.query.WindowClause {
		if wc.Name == wd.Name {
			return uint32(i), nil
		}
	}
	return 0, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("window %q does not exist", wd.Name)}
}

// defineWindows analyzes the query's windows, in the order they were entered.
// One that refers to a window before it copies that one's partitioning, and
// its ordering unless it gives its own.
//
// pg: src/backend/parser/parse_clause.c — transformWindowDefinitions
func (ac *analyzeCtx) defineWindows() error {
	windows := ac.query.WindowClause
	earlier := func(n int, name string) *WindowClauseQ {
		for _, wc := range windows[:n] {
			if wc.Name == name {
				return wc
			}
		}
		return nil
	}
	for i, wd := range ac.windowDefs {
		wc := windows[i]
		if wd.Name != "" && earlier(i, wd.Name) != nil {
			return &Error{Code: CodeWindowingError, Message: fmt.Sprintf("window %q is already defined", wd.Name)}
		}
		var ref *WindowClauseQ
		if wd.Refname != "" {
			if ref = earlier(i, wd.Refname); ref == nil {
				return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("window %q does not exist", wd.Refname)}
			}
		}
		var err error
		if wc.OrderBy, err = ac.transformSortClause(wd.OrderClause, clauseWindow); err != nil {
			return err
		}
		if wd.PartitionClause != nil {
			for _, item := range wd.PartitionClause.Items {
				tle, err := ac.findTargetEntry(item, clauseWindow)
				if err != nil {
					return err
				}
				if err := ac.catalog.checkEqualityOp(tle.Expr.exprType()); err != nil {
					return err
				}
				if c := ac.groupRef(tle); !containsRef(wc.PartitionBy, c.TLESortGroupRef) {
					wc.PartitionBy = append(wc.PartitionBy, c)
				}
			}
		}
		if ref != nil {
			refuse := func(what string) error {
				return &Error{Code: CodeWindowingError, Message: fmt.Sprintf(what, wd.Refname)}
			}
			switch {
			case len(wc.PartitionBy) > 0:
				return refuse("cannot override PARTITION BY clause of window %q")
			case len(wc.OrderBy) > 0 && len(ref.OrderBy) > 0:
				return refuse("cannot override ORDER BY clause of window %q")
			case ref.FrameOptions != nodes.FRAMEOPTION_DEFAULTS:
				return refuse("cannot copy window %q because it has a frame clause")
			}
			wc.RefName, wc.PartitionBy = wd.Refname, ref.PartitionBy
			if len(wc.OrderBy) == 0 {
				wc.OrderBy, wc.CopiedOrder = ref.OrderBy, true
			}
		}
		wc.FrameOptions = wd.FrameOptions
		if err := ac.transformFrameOffsets(wc, wd); err != nil {
			return err
		}
	}
	return nil
}

// transformFrameOffsets analyzes a window's frame bounds. A ROWS or GROUPS
// bound is a bigint; a RANGE one is of the ordering column's type, or an
// interval for a date or time.
//
// pg: src/backend/parser/parse_clause.c — transformWindowDefinitions, transformFrameOffset
func (ac *analyzeCtx) transformFrameOffsets(wc *WindowClauseQ, wd *nodes.WindowDef) error {
	mode, target := "ROWS", uint32(INT8OID)
	switch {
	case wc.FrameOptions&nodes.FRAMEOPTION_GROUPS != 0:
		mode = "GROUPS"
		if len(wc.OrderBy) == 0 {
			return &Error{Code: CodeWindowingError, Message: "GROUPS mode requires an ORDER BY clause"}
		}
	case wc.FrameOptions&nodes.FRAMEOPTION_RANGE != 0:
		mode, target = "RANGE", 0
		if wc.FrameOptions&(nodes.FRAMEOPTION_START_OFFSET|nodes.FRAMEOPTION_END_OFFSET) == 0 {
			return nil
		}
		if len(wc.OrderBy) != 1 {
			return &Error{Code: CodeWindowingError, Message: "RANGE with offset PRECEDING/FOLLOWING requires exactly one ORDER BY column"}
		}
		for _, te := range ac.query.TargetList {
			if te.ResSortGroupRef == wc.OrderBy[0].TLESortGroupRef {
				target = te.Expr.exprType()
			}
		}
		switch target {
		case DATEOID, TIMEOID, TIMETZOID, TIMESTAMPOID, TIMESTAMPTZOID:
			target = INTERVALOID
		}
	}
	bound := func(n nodes.Node) (AnalyzedExpr, error) {
		if n == nil {
			return nil, nil
		}
		expr, err := ac.transformClause(n, clauseWindowFrame)
		if err != nil {
			return nil, err
		}
		if err := checkVarFree(expr, mode); err != nil {
			return nil, err
		}
		typ := expr.exprType()
		if mode == "RANGE" && typ != UNKNOWNOID {
			return expr, nil
		}
		out, err := ac.catalog.coerceToTargetTypeWithFormat(expr, typ, target, 'a', 'i')
		if err != nil && typ != UNKNOWNOID {
			return nil, errDatatypeMismatch(fmt.Sprintf("argument of %s must be type %s, not type %s", mode, ac.catalog.typeName(target), ac.catalog.typeName(typ)))
		}
		return out, err
	}
	var err error
	if wc.StartOffset, err = bound(wd.StartOffset); err != nil {
		return err
	}
	wc.EndOffset, err = bound(wd.EndOffset)
	return err
}

// transformSetOpTail analyzes the ORDER BY and LIMIT of a set operation, whose
// ORDER BY sees the output columns alone.
//
// pg: src/backend/parser/analyze.c — transformSetOperationStmt
func (ac *analyzeCtx) transformSetOpTail(stmt *nodes.SelectStmt) error {
	q := ac.query
	if stmt.SortClause != nil {
		columns := len(q.TargetList)
		for _, item := range stmt.SortClause.Items {
			sb, ok := item.(*nodes.SortBy)
			if !ok {
				continue
			}
			if cr, ok := sb.Node.(*nodes.ColumnRef); ok && cr.Fields != nil && len(cr.Fields.Items) > 1 {
				var parts []string
				for _, f := range cr.Fields.Items[:len(cr.Fields.Items)-1] {
					parts = append(parts, stringVal(f))
				}
				return errUndefinedTable(strings.Join(parts, "."))
			}
		}
		var err error
		q.SortClause, err = ac.transformSortClause(stmt.SortClause, clauseOrderBy)
		var refusal *Error
		if errors.As(err, &refusal) && refusal.Code == CodeUndefinedColumn && !soleColumnRef(stmt.SortClause) || err == nil && len(q.TargetList) > columns {
			return &Error{Code: CodeFeatureNotSupported, Message: "invalid UNION/INTERSECT/EXCEPT ORDER BY clause"}
		}
		if err != nil {
			return err
		}
	}
	return ac.transformLimits(stmt)
}

// soleColumnRef reports whether every item of an ORDER BY list is a bare name.
func soleColumnRef(list *nodes.List) bool {
	for _, item := range list.Items {
		if sb, ok := item.(*nodes.SortBy); ok {
			if _, ok := sb.Node.(*nodes.ColumnRef); !ok {
				return false
			}
		}
	}
	return true
}

// transformLimits analyzes LIMIT, OFFSET and FETCH.
func (ac *analyzeCtx) transformLimits(stmt *nodes.SelectStmt) error {
	q := ac.query
	var err error
	if q.LimitCount, err = ac.transformLimit(stmt.LimitCount, clauseLimit); err != nil {
		return err
	}
	if q.LimitOffset, err = ac.transformLimit(stmt.LimitOffset, clauseOffset); err != nil {
		return err
	}
	if stmt.LimitOption == nodes.LIMIT_OPTION_WITH_TIES {
		if len(q.SortClause) == 0 {
			return &Error{Code: CodeSyntaxError, Message: "WITH TIES cannot be specified without ORDER BY clause"}
		}
		if slices.ContainsFunc(q.LockingClauses, func(lc *LockingClauseQ) bool { return lc.WaitPolicy == LockWaitSkip }) {
			return &Error{Code: CodeFeatureNotSupported, Message: "SKIP LOCKED and WITH TIES options cannot be used together"}
		}
		q.LimitWithTies = true
	}
	return nil
}

// transformAggOrder analyzes the ORDER BY of an aggregate call.
//
// pg: src/backend/parser/parse_agg.c — transformAggregateCall
func (ac *analyzeCtx) transformAggOrder(list *nodes.List) ([]*AggSortBy, error) {
	if list == nil {
		return nil, nil
	}
	out := make([]*AggSortBy, 0, len(list.Items))
	for _, item := range list.Items {
		sb, ok := item.(*nodes.SortBy)
		if !ok {
			return nil, fmt.Errorf("unexpected aggregate ORDER BY item %T", item)
		}
		expr, err := ac.transformExpr(sb.Node)
		if err != nil {
			return nil, err
		}
		order, err := ac.catalog.sortOrder(sb, expr.exprType())
		if err != nil {
			return nil, err
		}
		out = append(out, &AggSortBy{Expr: expr, SortOrder: order})
	}
	return out, nil
}

// transformSearchCycle analyzes the SEARCH and CYCLE clauses of a CTE.
//
// pg: src/backend/parser/parse_cte.c — analyzeCTE
func (ac *analyzeCtx) transformSearchCycle(out *CommonTableExprQ, cte *nodes.CommonTableExpr) error {
	search, _ := cte.SearchClause.(*nodes.CTESearchClause)
	cycle, _ := cte.CycleClause.(*nodes.CTECycleClause)
	if search == nil && cycle == nil {
		return nil
	}
	strict := ac.strict()
	if strict && !out.Recursive {
		return &Error{Code: CodeSyntaxError, Message: "WITH query is not recursive"}
	}
	var names []string
	for i, te := range nonJunkTargetEntries(out.Query.TargetList) {
		if i < len(out.Aliases) {
			names = append(names, out.Aliases[i])
		} else {
			names = append(names, te.ResName)
		}
	}
	columns := func(list *nodes.List, clause string) ([]string, error) {
		var cols []string
		for _, n := range list.Items {
			col := stringVal(n)
			if strict && !slices.Contains(names, col) {
				return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s column %q not in WITH query column list", clause, col)}
			}
			if strict && slices.Contains(cols, col) {
				return nil, &Error{Code: CodeDuplicateColumn, Message: fmt.Sprintf("%s column %q specified more than once", clause, col)}
			}
			cols = append(cols, col)
		}
		return cols, nil
	}
	added := func(kind, name string) error {
		if strict && slices.Contains(names, name) {
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s column name %q already used in WITH query column list", kind, name)}
		}
		return nil
	}
	var err error
	if search != nil {
		q := &CTESearchQ{BreadthFirst: search.SearchBreadthFirst, SeqColumn: search.SearchSeqColumn}
		if q.Columns, err = columns(search.SearchColList, "search"); err != nil {
			return err
		}
		if err := added("search sequence", q.SeqColumn); err != nil {
			return err
		}
		out.Search = q
	}
	if cycle == nil {
		return nil
	}
	q := &CTECycleQ{MarkColumn: cycle.CycleMarkColumn, PathColumn: cycle.CyclePathColumn}
	if q.Columns, err = columns(cycle.CycleColList, "cycle"); err != nil {
		return err
	}
	q.MarkValue, q.MarkDefault = &ConstExpr{TypeOID: BOOLOID, TypeMod: -1, Value: "true"}, &ConstExpr{TypeOID: BOOLOID, TypeMod: -1, Value: "false"}
	if cycle.CycleMarkValue != nil && cycle.CycleMarkDefault != nil {
		if q.MarkValue, err = ac.transformExpr(cycle.CycleMarkValue); err != nil {
			return err
		}
		if q.MarkDefault, err = ac.transformExpr(cycle.CycleMarkDefault); err != nil {
			return err
		}
		common, err := ac.catalog.selectCommonType([]AnalyzedExpr{q.MarkValue, q.MarkDefault}, "CYCLE")
		if err != nil {
			return err
		}
		for _, e := range []*AnalyzedExpr{&q.MarkValue, &q.MarkDefault} {
			if *e, err = ac.catalog.coerceToTargetTypeWithFormat(*e, (*e).exprType(), common, 'i', 'i'); err != nil {
				return err
			}
		}
	}
	if err := added("cycle mark", q.MarkColumn); err != nil {
		return err
	}
	if err := added("cycle path", q.PathColumn); err != nil {
		return err
	}
	if strict && q.MarkColumn == q.PathColumn {
		return &Error{Code: CodeSyntaxError, Message: "cycle mark column name and cycle path column name are the same"}
	}
	if s := out.Search; strict && s != nil {
		if s.SeqColumn == q.MarkColumn {
			return &Error{Code: CodeSyntaxError, Message: "search sequence column name and cycle mark column name are the same"}
		}
		if s.SeqColumn == q.PathColumn {
			return &Error{Code: CodeSyntaxError, Message: "search sequence column name and cycle path column name are the same"}
		}
	}
	out.Cycle = q
	return nil
}
