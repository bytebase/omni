package catalog

import (
	"errors"
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// analyzeStmt analyzes a SELECT, INSERT, UPDATE, DELETE or MERGE, or a
// routine's RETURN, as PostgreSQL does when it validates a routine or
// prepares a statement.
//
// pg: src/backend/tcop/postgres.c — pg_analyze_and_rewrite_varparams
func (c *Catalog) analyzeStmt(n nodes.Node, opts AnalyzeOptions) (*Query, error) {
	ac := &analyzeCtx{catalog: c, query: &Query{}, opts: opts, systemColumns: true}
	q, err := ac.analyzeStmt(n)
	if err == nil && !c.snapshot {
		err = c.checkRewrite(q)
	}
	return q, err
}

// pg: src/backend/parser/analyze.c — transformStmt
func (ac *analyzeCtx) analyzeStmt(n nodes.Node) (*Query, error) {
	switch s := n.(type) {
	case *nodes.SelectStmt:
		return ac.analyzeSelect(s)
	case *nodes.InsertStmt:
		return ac.analyzeInsert(s)
	case *nodes.UpdateStmt:
		return ac.analyzeUpdate(s)
	case *nodes.DeleteStmt:
		return ac.analyzeDelete(s)
	case *nodes.MergeStmt:
		return ac.analyzeMerge(s)
	case *nodes.ReturnStmt:
		expr, err := ac.transformClause(s.Returnval, clauseSelect)
		if err != nil {
			return nil, err
		}
		ac.query.IsReturn = true
		ac.query.TargetList = []*TargetEntry{{Expr: expr, ResNo: 1}}
		resolveUnknownTargets(ac.query.TargetList)
		return ac.query, nil
	}
	return nil, fmt.Errorf("cannot analyze %T as a query", n)
}

// ruleRows returns the rule's OLD and NEW that this query holds.
func (ac *analyzeCtx) ruleRows() []JoinNode {
	var rows []JoinNode
	for i, rte := range ac.query.RangeTable {
		if rte.qualifiedOnly {
			rows = append(rows, &RangeTableRef{RTIndex: i})
		}
	}
	return rows
}

// startDML analyzes a statement's WITH clause and enters its target. With
// moveRule a rule's OLD and NEW leave the statement after its WITH.
//
// pg: src/backend/parser/parse_clause.c — setTargetTable
func (ac *analyzeCtx) startDML(command nodes.CmdType, with *nodes.WithClause, rv *nodes.RangeVar, moveRule bool) (*Relation, *RangeTableRef, error) {
	ac.query.DML = &DMLQ{Command: command}
	if with != nil {
		if err := ac.analyzeCTEs(with); err != nil {
			return nil, nil, err
		}
	}
	if moveRule {
		ac.query.RangeTable = nil
	}
	rel, err := ac.catalog.readRangeVar(rv)
	if err != nil {
		return nil, nil, err
	}
	if rel.RelKind == 'c' && ac.strict() {
		return nil, nil, errWrongObjectType(rel.Name, "a table")
	}
	target, err := ac.addTable(rel, rv)
	if err != nil {
		return nil, nil, err
	}
	ac.query.DML.Target = target.RTIndex
	return rel, target, nil
}

// addRow enters a row of a relation in the range table under name: the one an
// INSERT proposes, or a changed row before or after the change.
func (ac *analyzeCtx) addRow(rel *Relation, name string) (*RangeTableEntry, *RangeTableRef) {
	rte := ac.catalog.buildRelationRTE(rel)
	rte.Alias, rte.ERef = name, name
	ac.query.RangeTable = append(ac.query.RangeTable, rte)
	return rte, &RangeTableRef{RTIndex: len(ac.query.RangeTable) - 1}
}

// pg: src/backend/parser/analyze.c — transformInsertStmt
func (ac *analyzeCtx) analyzeInsert(s *nodes.InsertStmt) (*Query, error) {
	// The source is a query on its own, which a rule's OLD and NEW move down
	// to, unless it is a plain VALUES list.
	sel, _ := s.SelectStmt.(*nodes.SelectStmt)
	general := sel != nil && (sel.ValuesLists == nil || sel.SortClause != nil || sel.LimitOffset != nil || sel.LimitCount != nil || sel.LockingClause != nil || sel.WithClause != nil)
	rule := ac.ruleRows()
	rel, target, err := ac.startDML(nodes.CMD_INSERT, s.WithClause, s.Relation, general)
	if err != nil {
		return nil, err
	}
	dml := ac.query.DML
	dml.Override = s.Override
	columns, err := ac.insertColumns(rel, s.Cols)
	if err != nil {
		return nil, err
	}
	named := s.Cols != nil && len(s.Cols.Items) > 0

	switch {
	case sel == nil: // DEFAULT VALUES
		columns = nil
	case general:
		// It sees the statement's WITH items, but no column of it.
		sub := ac.subContext(false)
		sub.outerCols, sub.disallowParentCols, sub.insertSource = nil, true, true
		if len(rule) > 0 {
			sub.addRuleRows()
		}
		if dml.Source, err = sub.analyzeSelect(sel); err != nil {
			return nil, err
		}
		output := nonJunkTargetEntries(dml.Source.TargetList)
		if columns, err = ac.fitColumns(columns, len(output), named); err != nil {
			return nil, err
		}
		for i, te := range output {
			if _, err := ac.assign(rel, columns[i], sourceColumn(te, i+1)); err != nil {
				return nil, err
			}
		}
	default:
		clause := clauseValuesSingle
		if len(sel.ValuesLists.Items) > 1 {
			clause = clauseValues
		}
		ac.see(rule...)
		width := -1
		for _, item := range sel.ValuesLists.Items {
			list, _ := item.(*nodes.List)
			if list == nil {
				continue
			}
			var row []AnalyzedExpr
			err := ac.in(clause, func() (err error) {
				row, err = ac.transformValues(list.Items)
				return err
			})
			if err != nil {
				return nil, err
			}
			if width >= 0 && len(row) != width {
				return nil, &Error{Code: CodeSyntaxError, Message: "VALUES lists must all be the same length"}
			}
			width = len(row)
			if columns, err = ac.fitColumns(columns, len(row), named); err != nil {
				return nil, err
			}
			for i := range row {
				if row[i], err = ac.assign(rel, columns[i], row[i]); err != nil {
					return nil, err
				}
			}
			dml.Rows = append(dml.Rows, row)
		}
	}
	dml.Assignments = columns

	if s.OnConflictClause != nil {
		ac.see(target)
		if err := ac.analyzeOnConflict(s.OnConflictClause, rel, target); err != nil {
			return nil, err
		}
	}
	ac.see(target)
	return ac.query, ac.analyzeReturning(s.ReturningClause, rel)
}

// transformValues analyzes the values of a row, where DEFAULT stands for the
// column's default.
func (ac *analyzeCtx) transformValues(items []nodes.Node) ([]AnalyzedExpr, error) {
	var out []AnalyzedExpr
	for _, item := range items {
		if _, ok := item.(*nodes.SetToDefault); ok {
			out = append(out, &SetToDefaultExpr{})
			continue
		}
		exprs, err := ac.transformExprList([]nodes.Node{item})
		if err != nil {
			return nil, err
		}
		out = append(out, exprs...)
	}
	return out, nil
}

// insertColumns returns the columns an INSERT names, or all of them.
//
// pg: src/backend/parser/parse_target.c — checkInsertTargets
func (ac *analyzeCtx) insertColumns(rel *Relation, cols *nodes.List) ([]*AssignmentQ, error) {
	var out []*AssignmentQ
	if cols == nil || len(cols.Items) == 0 {
		for _, col := range rel.Columns[:visibleColumns(rel)] {
			out = append(out, &AssignmentQ{AttNum: col.AttNum})
		}
		return out, nil
	}
	for _, item := range cols.Items {
		rt, ok := item.(*nodes.ResTarget)
		if !ok {
			continue
		}
		a, err := ac.assignmentTarget(rel, rt)
		if err != nil {
			return nil, err
		}
		for _, prev := range out {
			if prev.AttNum == a.AttNum && (len(prev.Path) == 0 || len(a.Path) == 0) && ac.strict() {
				return nil, errDuplicateColumn(rt.Name)
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// assignmentTarget resolves the column, and the part of it, a SET item or an
// INSERT column names.
func (ac *analyzeCtx) assignmentTarget(rel *Relation, rt *nodes.ResTarget) (*AssignmentQ, error) {
	idx := slices.IndexFunc(rel.Columns, func(col *Column) bool { return col.Name == rt.Name })
	if idx < 0 {
		if ac.clause == clauseUpdate && hasSystemColumn(rel, rt.Name) {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot assign to system column %q", rt.Name)}
		}
		return nil, &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q of relation %q does not exist", rt.Name, rel.Name)}
	}
	a := &AssignmentQ{AttNum: rel.Columns[idx].AttNum}
	if rt.Indirection == nil {
		return a, nil
	}
	typ := rel.Columns[idx].TypeOID
	for i, item := range rt.Indirection.Items {
		switch v := item.(type) {
		case *nodes.String:
			a.Path = append(a.Path, AssignStepQ{Field: v.Str})
			typ, _, _, _ = ac.catalog.resolveCompositeField(typ, v.Str)
		case *nodes.A_Indices:
			run := subscriptRun(rt.Indirection.Items, i)
			if run == nil {
				continue
			}
			subscripts, elem, err := ac.transformSubscripts(run, typ)
			if err != nil {
				return nil, err
			}
			a.Path = append(a.Path, AssignStepQ{Subscripts: subscripts})
			typ = elem
		case *nodes.A_Star:
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "row expansion via \"*\" is not supported here"}
		}
	}
	return a, nil
}

// fitColumns returns the columns n values go to. A list the statement names
// takes exactly as many; without one the last columns may be left out.
//
// pg: src/backend/parser/analyze.c — transformInsertRow
func (ac *analyzeCtx) fitColumns(columns []*AssignmentQ, n int, named bool) ([]*AssignmentQ, error) {
	if n > len(columns) {
		return nil, &Error{Code: CodeSyntaxError, Message: "INSERT has more expressions than target columns"}
	}
	if named && n < len(columns) {
		return nil, &Error{Code: CodeSyntaxError, Message: "INSERT has more target columns than expressions"}
	}
	return columns[:n], nil
}

// assign coerces a value to the type of the column, or the part of one, it is
// assigned to.
//
// pg: src/backend/parser/parse_target.c — transformAssignedExpr, transformAssignmentIndirection
func (ac *analyzeCtx) assign(rel *Relation, a *AssignmentQ, value AnalyzedExpr) (AnalyzedExpr, error) {
	c := ac.catalog
	i := slices.IndexFunc(rel.Columns, func(col *Column) bool { return col.AttNum == a.AttNum })
	col := rel.Columns[i]
	typ, typmod, coll, what := col.TypeOID, col.TypeMod, col.Collation, fmt.Sprintf("column %q", col.Name)
	_, isDefault := value.(*SetToDefaultExpr)
	if isDefault && len(a.Path) > 0 {
		if a.Path[0].Field != "" {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "cannot set a subfield to DEFAULT"}
		}
		return nil, &Error{Code: CodeFeatureNotSupported, Message: "cannot set an array element to DEFAULT"}
	}
	for _, step := range a.Path {
		typmod = -1
		if step.Field == "" {
			if elem := c.getBaseElementType(typ); elem != 0 && !step.Subscripts[0].IsSlice {
				typ = elem
			}
			continue
		}
		ft, fm, fc, num := c.resolveCompositeField(typ, step.Field)
		if num == 0 {
			if !ac.strict() {
				return value, nil
			}
			if c.typeRelation(c.getBaseType(typ)) == nil {
				return nil, errDatatypeMismatch(fmt.Sprintf("cannot assign to field %q of column %q because its type %s is not a composite type", step.Field, col.Name, c.typeName(typ)))
			}
			return nil, &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("cannot assign to field %q of column %q because there is no such column in data type %s", step.Field, col.Name, c.typeName(typ))}
		}
		typ, typmod, coll, what = ft, fm, fc, fmt.Sprintf("subfield %q", step.Field)
	}
	if isDefault {
		return &SetToDefaultExpr{TypeOID: typ, TypeMod: typmod, Collation: coll}, nil
	}
	from := value.exprType()
	out, err := ac.coerceAssigned(value, typ)
	if err == nil || from == UNKNOWNOID {
		return out, err
	}
	if !ac.strict() {
		return value, nil
	}
	// Only a value that cannot be coerced at all is refused for its column;
	// a coercion that is attempted, as a record's to a composite type is,
	// refuses it for its own reason.
	var refusal *Error
	if errors.As(err, &refusal) && (refusal.Code != CodeDatatypeMismatch && refusal.Code != CodeCannotCoerce || c.CanCoerce(from, typ, 'a')) {
		return nil, err
	}
	return nil, errDatatypeMismatch(fmt.Sprintf("%s is of type %s but expression is of type %s", what, c.typeName(typ), c.typeName(from)))
}

// sourceColumn is what a column assigned from output column n of a subquery
// reads: a reference to the column rather than its expression, so a record
// there has no fields a composite type could take.
//
// pg: src/backend/parser/analyze.c — transformInsertStmt (the Vars of the
// source), transformUpdateTargetList (a MULTIEXPR Param)
func sourceColumn(te *TargetEntry, n int) AnalyzedExpr {
	if te.Expr.exprType() == RECORDOID {
		return &VarExpr{RangeIdx: -1, AttNum: int16(n), TypeOID: RECORDOID, TypeMod: -1}
	}
	return te.Expr
}

// coerceAssigned casts a value as an assignment does, a row to the composite
// type of its column field by field.
func (ac *analyzeCtx) coerceAssigned(value AnalyzedExpr, typ uint32) (AnalyzedExpr, error) {
	return ac.coerceToTargetType(value, value.exprType(), typ, 'a', 'i')
}

// pg: src/backend/parser/analyze.c — transformUpdateStmt
func (ac *analyzeCtx) analyzeUpdate(s *nodes.UpdateStmt) (*Query, error) {
	rel, where, err := ac.startSearch(nodes.CMD_UPDATE, s.WithClause, s.Relation, s.FromClause, s.WhereClause)
	if err != nil {
		return nil, err
	}
	if ac.query.DML.Assignments, err = ac.analyzeSet(rel, s.TargetList); err != nil {
		return nil, err
	}
	ac.setWhere(where)
	return ac.query, ac.analyzeReturning(s.ReturningClause, rel)
}

// pg: src/backend/parser/analyze.c — transformDeleteStmt
func (ac *analyzeCtx) analyzeDelete(s *nodes.DeleteStmt) (*Query, error) {
	rel, where, err := ac.startSearch(nodes.CMD_DELETE, s.WithClause, s.Relation, s.UsingClause, s.WhereClause)
	if err != nil {
		return nil, err
	}
	ac.setWhere(where)
	return ac.query, ac.analyzeReturning(s.ReturningClause, rel)
}

// startSearch analyzes what an UPDATE and a DELETE share: the target, the
// FROM or USING items, which do not see it, and WHERE, which sees them all.
func (ac *analyzeCtx) startSearch(command nodes.CmdType, with *nodes.WithClause, rv *nodes.RangeVar, from *nodes.List, where nodes.Node) (*Relation, AnalyzedExpr, error) {
	rule := ac.ruleRows()
	rel, target, err := ac.startDML(command, with, rv, false)
	if err != nil {
		return nil, nil, err
	}
	if from != nil {
		hidden := &ac.query.RangeTable[target.RTIndex].hidden
		*hidden = true
		for _, item := range from.Items {
			if err := ac.addFromItem(item); err != nil {
				return nil, nil, err
			}
		}
		*hidden = false
		if err := ac.checkFromConflicts([]JoinNode{target}, ac.fromList()); err != nil && ac.strict() {
			return nil, nil, err
		}
	}
	ac.see(append(append(slices.Clone(rule), target), ac.fromList()...)...)
	qual, err := ac.transformWhere(where)
	return rel, qual, err
}

func (ac *analyzeCtx) fromList() []JoinNode {
	if ac.query.JoinTree == nil {
		return nil
	}
	return ac.query.JoinTree.FromList
}

// transformWhere analyzes the WHERE of a statement that may name a cursor.
func (ac *analyzeCtx) transformWhere(where nodes.Node) (AnalyzedExpr, error) {
	if cur, ok := where.(*nodes.CurrentOfExpr); ok {
		return &CurrentOfExprQ{Cursor: cur.CursorName}, nil
	}
	return ac.transformCondition(where, clauseWhere, "WHERE")
}

func (ac *analyzeCtx) setWhere(qual AnalyzedExpr) {
	if qual == nil {
		return
	}
	if ac.query.JoinTree == nil {
		ac.query.JoinTree = &JoinTree{}
	}
	ac.query.JoinTree.Quals = qual
}

// analyzeSet analyzes a SET list.
//
// pg: src/backend/parser/analyze.c — transformUpdateTargetList
// pg: src/backend/parser/parse_expr.c — transformMultiAssignRef
func (ac *analyzeCtx) analyzeSet(rel *Relation, list *nodes.List) ([]*AssignmentQ, error) {
	if list == nil {
		return nil, nil
	}
	var out []*AssignmentQ
	var row []AnalyzedExpr // the values of the ROW the items being read share
	var sublink *SubLinkExpr
	err := ac.in(clauseUpdate, func() error {
		for _, item := range list.Items {
			rt, ok := item.(*nodes.ResTarget)
			if !ok {
				continue
			}
			multi, isMulti := rt.Val.(*nodes.MultiAssignRef)
			if isMulti && multi.Colno == 1 {
				var err error
				if row, sublink, err = ac.multiSource(multi); err != nil {
					return err
				}
			}
			a, err := ac.assignmentTarget(rel, rt)
			if err != nil {
				return err
			}
			var value AnalyzedExpr
			switch {
			case isMulti && sublink != nil:
				a.MultiSource, a.MultiCol = sublink, multi.Colno
				te := nonJunkTargetEntry(sublink.SubQuery.TargetList, multi.Colno)
				if _, err := ac.assign(rel, a, sourceColumn(te, multi.Colno)); err != nil {
					return err
				}
				out = append(out, a)
				continue
			case isMulti:
				value = row[multi.Colno-1]
			default:
				values, err := ac.transformValues([]nodes.Node{rt.Val})
				if err != nil {
					return err
				}
				if len(values) != 1 {
					return &Error{Code: CodeSyntaxError, Message: "SET takes one value for a column"}
				}
				value = values[0]
			}
			if a.Value, err = ac.assign(rel, a, value); err != nil {
				return err
			}
			out = append(out, a)
		}
		return nil
	})
	return out, err
}

// multiSource analyzes the source of SET (a, b) = source: a row's values, or
// a subquery.
func (ac *analyzeCtx) multiSource(multi *nodes.MultiAssignRef) ([]AnalyzedExpr, *SubLinkExpr, error) {
	mismatch := &Error{Code: CodeSyntaxError, Message: "number of columns does not match number of values"}
	switch src := multi.Source.(type) {
	case *nodes.RowExpr:
		if src.Args == nil || len(src.Args.Items) != multi.Ncolumns {
			return nil, nil, mismatch
		}
		row, err := ac.transformValues(src.Args.Items)
		if err == nil && len(row) != multi.Ncolumns {
			err = mismatch
		}
		return row, nil, err
	case *nodes.SubLink:
		sel, ok := src.Subselect.(*nodes.SelectStmt)
		if !ok || nodes.SubLinkType(src.SubLinkType) != nodes.EXPR_SUBLINK {
			break
		}
		query, err := ac.analyzeSubSelect(sel)
		if err != nil {
			return nil, nil, err
		}
		if len(nonJunkTargetEntries(query.TargetList)) != multi.Ncolumns {
			return nil, nil, mismatch
		}
		return nil, &SubLinkExpr{SubLinkType: SubLinkExprType, SubQuery: query, ResultType: RECORDOID}, nil
	}
	return nil, nil, &Error{Code: CodeFeatureNotSupported, Message: "source for a multiple-column UPDATE item must be a sub-SELECT or ROW() expression"}
}

// analyzeOnConflict analyzes ON CONFLICT: the arbiter, over the target alone,
// then DO UPDATE, which also reads the row proposed as EXCLUDED.
//
// pg: src/backend/parser/analyze.c — transformOnConflictClause
// pg: src/backend/parser/parse_clause.c — transformOnConflictArbiter
func (ac *analyzeCtx) analyzeOnConflict(oc *nodes.OnConflictClause, rel *Relation, target *RangeTableRef) error {
	out := &OnConflictQ{DoUpdate: oc.TargetList != nil && len(oc.TargetList.Items) > 0}
	ac.query.DML.OnConflict = out
	if out.DoUpdate && oc.Infer == nil {
		return &Error{Code: CodeSyntaxError, Message: "ON CONFLICT DO UPDATE requires inference specification or constraint name"}
	}
	if oc.Infer != nil {
		if err := ac.analyzeArbiter(out, oc.Infer, rel); err != nil {
			return err
		}
	}
	if !out.DoUpdate {
		return nil
	}
	_, excluded := ac.addRow(rel, "excluded")
	ac.see(target, excluded)
	var err error
	if out.Set, err = ac.analyzeSet(rel, oc.TargetList); err != nil {
		return err
	}
	out.UpdateWhere, err = ac.transformCondition(oc.WhereClause, clauseWhere, "WHERE")
	return err
}

// pg: src/backend/parser/parse_clause.c — resolve_unique_index_expr
func (ac *analyzeCtx) analyzeArbiter(out *OnConflictQ, infer *nodes.InferClause, rel *Relation) error {
	c := ac.catalog
	if infer.IndexElems != nil {
		for _, item := range infer.IndexElems.Items {
			elem, ok := item.(*nodes.IndexElem)
			if !ok {
				continue
			}
			if elem.Ordering != nodes.SORTBY_DEFAULT {
				return &Error{Code: CodeInvalidColumnReference, Message: "ASC/DESC is not allowed in ON CONFLICT clause"}
			}
			if elem.NullsOrdering != nodes.SORTBY_NULLS_DEFAULT {
				return &Error{Code: CodeInvalidColumnReference, Message: "NULLS FIRST/LAST is not allowed in ON CONFLICT clause"}
			}
			n := elem.Expr
			if n == nil {
				n = &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.String{Str: elem.Name}}}}
			}
			expr, err := ac.transformClause(n, clauseIndex)
			if err != nil {
				return err
			}
			typ := expr.exprType()
			q := &InferenceElemQ{Expr: expr}
			if elem.Collation != nil && len(elem.Collation.Items) > 0 {
				coll, err := ac.transformCollateClause(&nodes.CollateClause{Arg: n, Collname: elem.Collation})
				if err != nil {
					return err
				}
				q.Collation = coll.(*CollateExprQ)
				q.Collation.Arg = expr
			}
			if elem.Opclass != nil && len(elem.Opclass.Items) > 0 {
				schema, name := qualifiedName(elem.Opclass)
				ref := opClassRef{schema: schema, name: name, typeOID: typ}
				btree := c.accessMethodByName["btree"]
				// Inference reads no operator class parameters.
				// pg: src/backend/parser/parse_clause.c — resolve_unique_index_expr
				if err := c.validateIndexOpClass(ref, btree); err != nil {
					return err
				}
				if c.isDefaultBtreeOpClass(ref, opClassRef{typeOID: typ}, btree) {
					// not printed
				} else if q.OpClass = quoteIdentifier(name); schema != "" && schema != "pg_catalog" {
					q.OpClass = quoteIdentifier(schema) + "." + q.OpClass
				}
				if btree != nil {
					q.OpClassOID = c.resolveOpClassOID(ref, btree.OID)
				}
			}
			out.Elems = append(out.Elems, q)
		}
	}
	var err error
	if out.Where, err = ac.transformCondition(infer.WhereClause, clauseIndexWhere, "WHERE"); err != nil || infer.Conname == "" {
		return err
	}
	i := slices.IndexFunc(c.consByRel[rel.OID], func(con *Constraint) bool { return con != nil && con.Name == infer.Conname })
	if i < 0 {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("constraint %q for table %q does not exist", infer.Conname, rel.Name)}
	}
	out.ConstraintOID = c.consByRel[rel.OID][i].OID
	return nil
}

// analyzeMerge analyzes a MERGE. Each WHEN clause sees the rows its kind has:
// the target's, the source's, or both.
//
// pg: src/backend/parser/parse_merge.c — transformMergeStmt
func (ac *analyzeCtx) analyzeMerge(s *nodes.MergeStmt) (*Query, error) {
	if s.WithClause != nil && s.WithClause.Recursive && ac.strict() {
		return nil, &Error{Code: CodeSyntaxError, Message: "WITH RECURSIVE is not supported for MERGE statement"}
	}
	var whens []*nodes.MergeWhenClause
	if s.MergeWhenClauses != nil {
		terminal := map[nodes.MergeMatchKind]bool{}
		for _, item := range s.MergeWhenClauses.Items {
			when, ok := item.(*nodes.MergeWhenClause)
			if !ok {
				continue
			}
			if terminal[when.Kind] && ac.strict() {
				return nil, &Error{Code: CodeSyntaxError, Message: "unreachable WHEN clause specified after unconditional WHEN clause"}
			}
			terminal[when.Kind] = when.Condition == nil
			whens = append(whens, when)
		}
	}
	rel, target, err := ac.startDML(nodes.CMD_MERGE, s.WithClause, s.Relation, false)
	if err != nil {
		return nil, err
	}
	if ac.strict() && rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'v' {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot execute MERGE on relation %q", rel.Name)}
	}
	if ac.strict() && len(rel.Rules) > 0 && rel.RelKind != 'v' {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot execute MERGE on relation %q", rel.Name)}
	}
	hidden := &ac.query.RangeTable[target.RTIndex].hidden
	*hidden = true
	if err := ac.addFromItem(s.SourceRelation); err != nil {
		return nil, err
	}
	*hidden = false
	source := ac.fromList()[0]
	if err := ac.checkFromConflicts([]JoinNode{target}, []JoinNode{source}); err != nil && ac.strict() {
		return nil, err
	}
	ac.see(source, target)
	dml := ac.query.DML
	if dml.MergeJoin, err = ac.transformCondition(s.JoinCondition, clauseJoin, "JOIN/ON"); err != nil {
		return nil, err
	}
	for _, when := range whens {
		switch when.Kind {
		case nodes.MERGE_WHEN_MATCHED:
			ac.see(target, source)
		case nodes.MERGE_WHEN_NOT_MATCHED_BY_SOURCE:
			ac.see(target)
		default:
			ac.see(source)
		}
		m := &MergeActionQ{Match: when.Kind, Command: when.CommandType, Override: when.Override}
		if m.Qual, err = ac.transformCondition(when.Condition, clauseMergeWhen, "WHEN"); err != nil {
			return nil, err
		}
		switch when.CommandType {
		case nodes.CMD_INSERT:
			columns, err := ac.insertColumns(rel, when.TargetList)
			if err != nil {
				return nil, err
			}
			if when.Values == nil {
				break // DEFAULT VALUES
			}
			err = ac.in(clauseValuesSingle, func() (err error) {
				m.Row, err = ac.transformValues(when.Values.Items)
				return err
			})
			if err != nil {
				return nil, err
			}
			if m.Assignments, err = ac.fitColumns(columns, len(m.Row), when.TargetList != nil && len(when.TargetList.Items) > 0); err != nil {
				return nil, err
			}
			for i := range m.Row {
				if m.Row[i], err = ac.assign(rel, m.Assignments[i], m.Row[i]); err != nil {
					return nil, err
				}
			}
		case nodes.CMD_UPDATE:
			if m.Assignments, err = ac.analyzeSet(rel, when.TargetList); err != nil {
				return nil, err
			}
		}
		dml.MergeActions = append(dml.MergeActions, m)
	}
	ac.see(source, target)
	return ac.query, ac.analyzeReturning(s.ReturningClause, rel)
}

// analyzeReturning analyzes a RETURNING clause over what the statement's
// expressions see. From PostgreSQL 18 it also sees the target's row before
// and after the change, as OLD and NEW or the names its options give them,
// unless the statement uses those names itself.
//
// pg: src/backend/parser/analyze.c — transformReturningClause
func (ac *analyzeCtx) analyzeReturning(rc *nodes.ReturningClause, rel *Relation) error {
	if rc == nil || rc.Exprs == nil {
		return nil
	}
	dml := ac.query.DML
	if ac.catalog.returningOldNew() {
		if err := ac.addReturningRows(rc, rel); err != nil {
			return err
		}
	}
	return ac.in(clauseReturning, func() error {
		for _, item := range rc.Exprs.Items {
			rt, ok := item.(*nodes.ResTarget)
			if !ok {
				continue
			}
			entries, err := ac.transformTargetEntry(rt, len(dml.ReturningList))
			if err != nil {
				return err
			}
			dml.ReturningList = append(dml.ReturningList, entries...)
		}
		resolveUnknownTargets(dml.ReturningList)
		return nil
	})
}

func (ac *analyzeCtx) addReturningRows(rc *nodes.ReturningClause, rel *Relation) error {
	dml := ac.query.DML
	taken := func(name string) bool {
		return slices.ContainsFunc(ac.scope, func(jn JoinNode) bool {
			return slices.ContainsFunc(ac.collectExposedNames(jn, nil), func(e exposedFromEntry) bool { return e.name == name })
		})
	}
	add := func(name string) {
		rte, row := ac.addRow(rel, name)
		rte.qualifiedOnly, rte.returningRow = true, true
		ac.see(append(slices.Clone(ac.scope), row)...)
	}
	if rc.Options != nil {
		for _, item := range rc.Options.Items {
			opt, ok := item.(*nodes.ReturningOption)
			if !ok {
				continue
			}
			alias, kind := &dml.ReturningNew, "NEW"
			if opt.Option == nodes.RETURNING_OPTION_OLD {
				alias, kind = &dml.ReturningOld, "OLD"
			}
			if *alias != "" && ac.strict() {
				return &Error{Code: CodeSyntaxError, Message: kind + " cannot be specified multiple times"}
			}
			if taken(opt.Value) && ac.strict() {
				return &Error{Code: CodeDuplicateAlias, Message: fmt.Sprintf("table name %q specified more than once", opt.Value)}
			}
			*alias = opt.Value
			add(opt.Value)
		}
	}
	for _, row := range [][2]string{{"old", dml.ReturningOld}, {"new", dml.ReturningNew}} {
		if row[1] == "" && !taken(row[0]) {
			add(row[0])
		}
	}
	return nil
}

// addRuleRows enters the OLD and NEW of the rule being analyzed, its
// relation's row before and after the change, as the first two of the range
// table.
//
// pg: src/backend/parser/parse_utilcmd.c — transformRuleStmt
func (ac *analyzeCtx) addRuleRows() {
	for _, name := range []string{"old", "new"} {
		rte, _ := ac.addRow(ac.opts.rule, name)
		rte.qualifiedOnly = true
	}
}
