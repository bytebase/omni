package catalog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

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
// checkWrittenGenerationExpr checks the columns a generation expression kept
// as written reads (writtenColumns), as checkGenerationExpr checks them. A
// virtual column's expression is kept as written by none: what a snapshot
// lacks is no built-in object, which PostgreSQL refuses there
// (checkVirtualGeneratedSecurity) if it exists at all.
func (c *Catalog) checkWrittenGenerationExpr(expr nodes.Node, rel *Relation) ([]AnalyzedExpr, error) {
	read, err := c.writtenReads(expr, func(n nodes.Node) (AnalyzedExpr, error) {
		return c.analyzeGenerationExpr(n, rel)
	})
	for _, v := range read {
		if err == nil {
			err = checkNestedGenerated(rel, v)
		}
	}
	return read, err
}

// recordWrittenColumnDeps records that column attNum of rel, whose default or
// generation expression is kept as written, depends on what the parts of it
// that analyze read and call, as recordDependencyOnSingleRelExpr records
// them of an analyzed one.
func (c *Catalog) recordWrittenColumnDeps(rel *Relation, attNum int16, read []AnalyzedExpr) {
	for _, v := range read {
		c.recordDependencyOnSingleRelExprForObject('r', rel.OID, int32(attNum), v, rel.OID, DepNormal, DepNormal)
	}
}

// recordGenerationDeps records what generated column attNum of rel depends
// on through its expression, analyzed or, kept as written, read in parts:
// the columns of rel it reads and the objects it uses (functions,
// operators, types, collations, text search configurations). From 15 the
// expression is internal to the column and depends normally on those, so
// dropping one needs CASCADE (2BP01). Before, the column itself depends
// automatically on them, so dropping one takes the generated column along
// (dropAutoDependentColumns), unless something depends normally on that.
//
// PostgreSQL 12 to 14 take a relation, sequence or index a regclass
// constant names the same way. The catalog records those normally: their
// drops with a table (an index with its constraint or column, a sequence
// with its column or identity) check nothing a column they would take has,
// so it refuses such a drop without CASCADE rather than take what depends
// on the column.
//
// pg: src/backend/catalog/heap.c:2756 (REL_14_25) — StoreAttrDefault
// pg: src/backend/catalog/pg_attrdef.c:194 (REL_15_20) — StoreAttrDefault
func (c *Catalog) recordGenerationDeps(rel *Relation, attNum int16, exprs ...AnalyzedExpr) {
	for _, e := range exprs {
		if e == nil {
			continue
		}
		var refs []depRef
		c.walkExprRefsWithRel(e, rel.OID, &refs, make(map[depRef]bool))
		for _, ref := range refs {
			c.recordDependency('r', rel.OID, int32(attNum), ref.refType, ref.refOID, ref.refSubID, c.generationDepOn(rel, ref.refType, ref.refOID))
		}
	}
}

// generationDepOn is the kind of a generated column's dependency on what
// its expression reads or uses (recordGenerationDeps): the object refType
// refOID, or a column of rel.
func (c *Catalog) generationDepOn(rel *Relation, refType byte, refOID uint32) DepType {
	if c.release.generationExpressionsInternal || isRelationRef(refType) && refOID != rel.OID {
		return DepNormal
	}
	return DepAuto
}

// isRelationRef reports whether refType names a relation, sequence or
// index (relationRefType).
func isRelationRef(refType byte) bool {
	return refType == 'r' || refType == 's' || refType == 'i'
}

// generationSource names column col of rel as the source of a generation
// expression CREATE TABLE copies, or nothing when col is not generated.
func generationSource(rel *Relation, col *Column) columnRef {
	if rel == nil || col == nil || col.Generated == 0 {
		return columnRef{}
	}
	return columnRef{relOID: rel.OID, name: col.Name}
}

// recordCopiedGenerationDeps records the dependencies of generated column
// col of rel, whose expression CREATE TABLE copied from column from of a
// parent, a partitioned table or a LIKE source: PostgreSQL stores the copy,
// with the source's objects, as the new table's own. The copy's text is
// read again on the new table, whose column numbers may differ, for the
// columns it reads. What else it names may resolve otherwise on the search
// path now, so the objects are the source column's: its dependencies of
// the kind a generation expression records on each. A copy the analyzer
// cannot read records no columns.
//
// pg: src/backend/commands/tablecmds.c — MergeAttributes (cooked defaults), StoreAttrDefault
func (c *Catalog) recordCopiedGenerationDeps(rel *Relation, col *Column, from columnRef) {
	if src := c.relationByOID[from.relOID]; src != nil {
		if idx, ok := src.colByName[from.name]; ok && src.Columns[idx].Generated != 0 {
			srcAtt := int32(src.Columns[idx].AttNum)
			have := map[DepEntry]bool{}
			for _, d := range c.deps {
				if d.ObjType == 'r' && d.ObjOID == rel.OID && d.ObjSubID == int32(col.AttNum) {
					have[d] = true
				}
			}
			var copied []DepEntry
			for _, d := range c.deps {
				if d.ObjType != 'r' || d.ObjOID != src.OID || d.ObjSubID != srcAtt || d.DepType != c.generationDepOn(src, d.RefType, d.RefOID) ||
					d.RefType == 'r' && d.RefOID == src.OID {
					continue
				}
				d.ObjOID, d.ObjSubID = rel.OID, int32(col.AttNum)
				if !have[d] {
					have[d] = true
					copied = append(copied, d)
				}
			}
			c.deps = append(c.deps, copied...)
		}
	}
	raw, err := parseScalar("SELECT " + col.GenerationExpr)
	if err != nil {
		return
	}
	analyzed, err := c.analyzeGenerationExpr(raw, rel)
	if err != nil || analyzed == nil {
		return
	}
	for _, attNum := range c.exprColumns(analyzed, rel.OID) {
		c.recordDependency('r', rel.OID, int32(col.AttNum), 'r', rel.OID, int32(attNum), c.generationDepOn(rel, 'r', rel.OID))
	}
}

func (c *Catalog) checkGenerationExpr(rel *Relation, expr AnalyzedExpr) error {
	if err := checkNestedGenerated(rel, expr); err != nil {
		return err
	}
	if mutable, err := c.plannedMutable(expr); err != nil {
		return err
	} else if mutable {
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
// can remove a mutable call. A SQL function whose body the planner puts in
// place of its call is read as that body with the call's arguments, and a
// strict call with an argument that folds to NULL folds to NULL. A field
// of a ROW(...) is the expression written for it. A CASE arm whose
// condition is written FALSE or NULL or follows one written TRUE is
// dropped, as is a COALESCE argument after one that is a constant other
// than NULL. What depends on a constant this check cannot evaluate counts
// as dropped: a CASE arm from a condition that may fold to a constant, a
// COALESCE argument after one that may, and an AND/OR argument beside one
// that may fold to a constant other than TRUE in an AND or FALSE in an OR.
// What is left is checked as contain_mutable_functions does.
//
// pg: src/backend/optimizer/util/clauses.c — contain_mutable_functions_after_planning
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator
func (c *Catalog) plannedMutable(expr AnalyzedExpr) (bool, error) {
	m := newMutability(c)
	mutable := m.mutable1(expr)
	return mutable, m.err
}

// mutability answers plannedMutable for each node of one expression once,
// so a node is read in time linear in the expression however deeply the
// questions nest.
type mutability struct {
	c        *Catalog
	mutable  map[AnalyzedExpr]bool
	variable map[AnalyzedExpr]bool
	null     map[AnalyzedExpr]bool
	bools    map[AnalyzedExpr]foldedBoolean
	values   map[AnalyzedExpr]bool
	calls    map[AnalyzedExpr]keptCalls
	// In the body of a SQL function the planner inlines, fn is the
	// function, args the arguments its parameters stand for, and outer
	// answers for them.
	fn    uint32
	args  []AnalyzedExpr
	outer *mutability
	// restricted analyzes an inlined body on the search path CREATE INDEX
	// sets; err is the first failure of that analysis, which the outermost
	// mutability keeps.
	restricted bool
	err        error
	// inlinedBodies counts, in the outermost mutability, the bodies the
	// check has put in place of calls, and defaults records for each
	// parameter default it has followed whether its expansion ends.
	inlinedBodies int
	defaults      map[defaultParam]defaultExpansion
	// inlines holds what the planner puts in place of each call of a SQL
	// function in m's expression.
	inlines map[AnalyzedExpr]inlining
}

// defaultParam names the default of parameter i of the function fn.
type defaultParam struct {
	fn uint32
	i  int
}

// defaultExpansion is how far the check has followed the expansion of a
// default, and whether that expansion ends.
type defaultExpansion int8

const (
	defaultExpanding defaultExpansion = iota + 1
	defaultEnds
	defaultEndless
)

// maxInlinedBodies bounds the SQL function bodies one check puts in place
// of calls. The planner inlines each call on its own, so a body that calls
// a function twice whose body does the same doubles the work at every level
// (PostgreSQL 18.7 takes 7 seconds on 18 levels, 2^19 bodies); past the
// bound a call keeps its function's own volatility, as a call the planner
// does not inline does.
const maxInlinedBodies = 10000

func (m *mutability) root() *mutability {
	for m.outer != nil {
		m = m.outer
	}
	return m
}

// fail keeps err as the failure of the whole check, unless one came first.
func (m *mutability) fail(err error) {
	if m = m.root(); m.err == nil {
		m.err = err
	}
}

func newMutability(c *Catalog) *mutability {
	return &mutability{
		c:        c,
		mutable:  map[AnalyzedExpr]bool{},
		variable: map[AnalyzedExpr]bool{},
		null:     map[AnalyzedExpr]bool{},
		bools:    map[AnalyzedExpr]foldedBoolean{},
		values:   map[AnalyzedExpr]bool{},
		calls:    map[AnalyzedExpr]keptCalls{},
	}
}

// arg is the argument the parameter p of an inlined body stands for, or nil.
func (m *mutability) arg(p *ParamExpr) AnalyzedExpr {
	if m.outer == nil || p.ParamNum < 1 || p.ParamNum > len(m.args) {
		return nil
	}
	return m.args[p.ParamNum-1]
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
		if m.expandsEndlessly(v) || m.foldsToNull(e) {
			return false
		}
		if mutable, ok := m.inlined(e, v.FuncOID, v.Args, v.exprType()); ok {
			return mutable
		}
		if c.isProcMutable(v.FuncOID) || slices.ContainsFunc(m.omittedDefaults(v), m.mutable1) {
			return true
		}
	case *OpExpr:
		if m.foldsToNull(e) {
			return false
		}
		fn := c.operatorFunction(v.OpOID)
		if mutable, ok := m.inlined(e, fn, operands(v), v.exprType()); ok {
			return mutable
		}
		if c.isProcMutable(fn) {
			return true
		}
	case *ParamExpr:
		if arg := m.arg(v); arg != nil {
			return m.outer.mutable1(arg)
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
		if m.foldsToNull(e) {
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
				return m.simpleCaseMutable(v)
			}
			// An arm whose comparison folds to NULL is dropped with its
			// result. Each other comparison stays and is not inlined: the
			// operand it reads stands for the CASE's. Its = and the casts
			// it puts on the operand and the value count as declared.
			if m.mutable1(v.Arg) {
				return true
			}
			for _, w := range v.When {
				if w == nil || m.whenFoldsToNull(w, false) {
					continue
				}
				if w.eq != nil && (c.isProcMutable(c.operatorFunction(w.eq.OpOID)) || c.castsCall(w.eq.Left, v.Arg, 's') || c.castsCall(w.eq.Right, w.Condition, 's')) {
					return true
				}
				if m.mutable1(w.Condition) || m.mutable1(w.Result) {
					return true
				}
			}
			return m.mutable1(v.Default)
		}
		// A WHEN whose condition folds to FALSE or NULL is dropped with its
		// result, and one folding to TRUE makes its result the CASE's,
		// dropping what follows. A condition whose value is not known here
		// may do either, so its result and what follows are read.
		for _, w := range v.When {
			if w == nil {
				continue
			}
			if m.foldsToNull(w.Condition) {
				continue
			}
			if value, ok := m.foldedBool(w.Condition); ok {
				if value {
					return m.mutable1(w.Result)
				}
				continue
			}
			if m.mutable1(w.Condition) || m.mutable1(w.Result) {
				return true
			}
		}
		return m.mutable1(v.Default)
	case *CoalesceExprQ:
		// A NULL is dropped, and a constant other than NULL ends the list:
		// what follows it is never read.
		for _, arg := range v.Args {
			if m.foldsToNull(arg) {
				continue
			}
			if m.mutable1(arg) {
				return true
			}
			if m.foldsToValue(arg) {
				return false
			}
		}
		return false
	case *BoolExprQ:
		// An argument folding to FALSE in an AND, or TRUE in an OR, is
		// the whole expression's value.
		if v.Op != BoolNot {
			for _, arg := range v.Args {
				if value, ok := m.foldedBool(arg); ok && value == (v.Op == BoolOr) {
					return false
				}
			}
		}
	case *FieldSelectExprQ:
		// A field of a ROW(...) is the expression written for it.
		if field, in := m.rowField(v); field != nil {
			return in.mutable1(field)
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
	switch v := e.(type) {
	case *VarExpr:
		got = true
	case *ParamExpr:
		got = true
		if arg := m.arg(v); arg != nil {
			got = m.outer.readsVariable(arg)
		}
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

// inlined reports whether what the planner puts in place of call, of the
// function fn with args returning retType, calls a mutable function: the
// one expression a SQL function's body selects, coerced to retType, with
// the arguments for its parameters. ok is false when the planner keeps the
// call, or the catalog cannot tell what its body selects (a built-in
// function's), so the function's own volatility stands.
//
// pg: src/backend/optimizer/util/clauses.c — inline_function
func (m *mutability) inlined(call AnalyzedExpr, fn uint32, args []AnalyzedExpr, retType uint32) (mutable, ok bool) {
	c := m.c
	if up := c.userProcs[fn]; up != nil && (c.volatilityUnknown(fn) || up.sqlStandIn && mayInline(up)) {
		// The server's body, which the planner may put in place of the
		// call, is unknown, and so is the volatility of a stand-in built
		// from a signature: the call is taken as mutable as its arguments,
		// the defaults of those it leaves out among them.
		if fc, ok := call.(*FuncCallExpr); ok {
			args = append(slices.Clip(args), m.omittedDefaults(fc)...)
		}
		return slices.ContainsFunc(args, m.mutable1), true
	}
	if c.userProcs[fn] == nil {
		if i, ok := builtinTextCasts[fn]; ok && i < len(args) && !slices.ContainsFunc(args, isNamedArg) {
			// The cast of an argument that folds to NULL folds to NULL
			// before its type's output function is called.
			return !m.foldsToNull(args[i]) && c.typeIOMutable(args[i].exprType(), false) || slices.ContainsFunc(args, m.mutable1), true
		}
		return false, false
	}
	r := m.inline(call, fn, args, retType)
	switch {
	case r.failed:
		return false, true
	case r.body == nil:
		return false, false
	}
	return r.inner.mutable1(r.body), true
}

// inlinedFoldsToNull reports whether the body the planner puts in place of
// call, a call of the SQL function fn, folds to NULL.
func (m *mutability) inlinedFoldsToNull(call AnalyzedExpr, fn uint32, args []AnalyzedExpr, retType uint32) bool {
	if m.c.userProcs[fn] == nil {
		return false
	}
	r := m.inline(call, fn, args, retType)
	return r.body != nil && r.inner.foldsToNull(r.body)
}

// inlinedIn returns the body the planner puts in place of e, a call of a
// SQL function or of an operator calling one, with the context the body is
// read in, or nil when e is no call the planner inlines.
func (m *mutability) inlinedIn(e AnalyzedExpr) (AnalyzedExpr, *mutability) {
	var fn uint32
	var args []AnalyzedExpr
	switch v := e.(type) {
	case *FuncCallExpr:
		fn, args = v.FuncOID, v.Args
	case *OpExpr:
		fn, args = m.c.operatorFunction(v.OpOID), operands(v)
	default:
		return nil, nil
	}
	if m.c.userProcs[fn] == nil {
		return nil, nil
	}
	r := m.inline(e, fn, args, e.exprType())
	if r.body == nil {
		return nil, nil
	}
	return r.body, r.inner
}

// inlining is what the planner puts in place of one call of a SQL function:
// the body, read in inner, or none when it keeps the call. failed is set
// when analyzing the body failed the check.
type inlining struct {
	inner  *mutability
	body   AnalyzedExpr
	failed bool
}

// inline finds what the planner puts in place of call, once per call.
func (m *mutability) inline(call AnalyzedExpr, fn uint32, args []AnalyzedExpr, retType uint32) inlining {
	if r, ok := m.inlines[call]; ok {
		return r
	}
	var r inlining
	if fc, ok := call.(*FuncCallExpr); !ok || !m.expandsEndlessly(fc) {
		r = m.inlineBody(fn, args, retType)
	}
	if m.inlines == nil {
		m.inlines = map[AnalyzedExpr]inlining{}
	}
	m.inlines[call] = r
	return r
}

// mayInline reports whether the planner may inline a call of the SQL
// function up, as far as its attributes tell: a plain function, not
// SECURITY DEFINER, returning neither a set nor a record, with no SET.
//
// pg: src/backend/optimizer/util/clauses.c — inline_function
func mayInline(up *UserProc) bool {
	return up.Kind == 'f' && !up.SecDef && !up.RetSet && up.RetType != RECORDOID && len(up.SetConfig) == 0
}

// inlineBody is inline's answer for a call of the SQL function fn with args,
// returning retType: the one expression its body selects, coerced to
// retType, unless the body is more volatile than the function, a strict
// function's body is not strict or leaves a parameter unread, a parameter
// read twice is given a costly or volatile argument, or the body is more
// than one plain expression.
//
// pg: src/backend/optimizer/util/clauses.c — inline_function
func (m *mutability) inlineBody(fn uint32, args []AnalyzedExpr, retType uint32) inlining {
	c := m.c
	up := c.userProcs[fn]
	if !c.writtenInSQL(up) || !mayInline(up) {
		return inlining{}
	}
	params, ok := c.expandedArgs(up, args)
	if !ok {
		return inlining{}
	}
	for o := m; o != nil; o = o.outer {
		if o.fn == fn {
			return inlining{}
		}
	}
	if root := m.root(); root.inlinedBodies < maxInlinedBodies {
		root.inlinedBodies++
	} else {
		return inlining{}
	}
	body, err := c.inlinableBody(up, params, retType, m.restricted)
	if err != nil {
		m.fail(err)
		return inlining{failed: true}
	}
	if body == nil {
		return inlining{}
	}
	// The body may be no more volatile than the function, and the body of
	// a strict function must be strict and read every parameter.
	switch up.Volatile {
	case 'i':
		if c.callsMutable(body, 's') {
			return inlining{}
		}
	case 's':
		if c.callsMutable(body, 'v') {
			return inlining{}
		}
	}
	if up.IsStrict && !c.strictExpr(body) {
		return inlining{}
	}
	uses := make([]int, len(params))
	WalkAnalyzedExpr(body, func(n AnalyzedExpr) bool {
		if p, ok := n.(*ParamExpr); ok && p.ParamNum >= 1 && p.ParamNum <= len(uses) {
			uses[p.ParamNum-1]++
		}
		return true
	})
	for i, arg := range params {
		switch {
		case uses[i] == 0 && up.IsStrict:
			return inlining{}
		case arg == nil && uses[i] > 0:
			// A default the catalog cannot read stands for nothing known.
			return inlining{}
		case uses[i] > 1 && m.kept(arg).costly():
			return inlining{}
		}
	}
	inner := newMutability(c)
	inner.fn, inner.args, inner.outer, inner.restricted = fn, params, m, m.restricted
	return inlining{inner: inner, body: body}
}

// paramDefault returns the default of the i-th parameter of up as a call
// that leaves the parameter out is given it, coerced to the parameter's
// type, or nil when the function has none or the catalog cannot read it:
// as analyzed when the function was created, or else read again from its
// text.
//
// pg: src/backend/optimizer/util/clauses.c — add_function_defaults
func (c *Catalog) paramDefault(up *UserProc, i int) AnalyzedExpr {
	if i >= len(up.ArgTypes) {
		return nil
	}
	if i < len(up.argDefaultExprs) && up.argDefaultExprs[i] != nil {
		return c.coerceDefault(up.argDefaultExprs[i], up.ArgTypes[i])
	}
	if i >= len(up.ArgDefaults) || up.ArgDefaults[i] == "" {
		return nil
	}
	list, err := c.parseSQL("SELECT " + up.ArgDefaults[i])
	if err != nil || list == nil || len(list.Items) != 1 {
		return nil
	}
	sel, ok := unwrapRawStmt(list.Items[0]).(*nodes.SelectStmt)
	if !ok || sel.TargetList == nil || len(sel.TargetList.Items) != 1 {
		return nil
	}
	target, ok := sel.TargetList.Items[0].(*nodes.ResTarget)
	if !ok {
		return nil
	}
	def, err := c.AnalyzeExprNoContext(target.Val)
	if err != nil || def == nil {
		return nil
	}
	return c.coerceDefault(def, up.ArgTypes[i])
}

// coerceDefault coerces a parameter's default to the parameter's type t, or
// returns nil when it cannot be.
func (c *Catalog) coerceDefault(def AnalyzedExpr, t uint32) AnalyzedExpr {
	if isPolymorphic(t) || def.exprType() == t {
		return def
	}
	coerced, err := c.coerceToTargetType(def, def.exprType(), t, 'a')
	if err != nil {
		return nil
	}
	return coerced
}

// callParams returns the arguments of a call of a function of n parameters
// in the order of the parameters, a named argument where it names, and nil
// for a parameter left to its default. ok is false when they do not fit,
// as variadic arguments do not.
//
// pg: src/backend/optimizer/util/clauses.c — reorder_function_arguments
// expandedArgs are the arguments a call of up with args passes, as the
// planner expands them before it folds or inlines the call: a named one in
// its parameter's place, and a parameter the call leaves out given its
// default, or nil where the catalog cannot read it.
//
// pg: src/backend/optimizer/util/clauses.c — expand_function_arguments
func (c *Catalog) expandedArgs(up *UserProc, args []AnalyzedExpr) ([]AnalyzedExpr, bool) {
	params, ok := callParams(args, len(up.ArgTypes))
	if !ok {
		return nil, false
	}
	for i, arg := range params {
		if arg == nil {
			params[i] = c.paramDefault(up, i)
		}
	}
	return params, true
}

func callParams(args []AnalyzedExpr, n int) (params []AnalyzedExpr, ok bool) {
	if len(args) > n {
		return nil, false
	}
	params = make([]AnalyzedExpr, n)
	for i, arg := range args {
		pos := i
		if na, ok := arg.(*NamedArgExprQ); ok {
			pos, arg = na.ArgNum, na.Arg
		}
		if pos < 0 || pos >= n || params[pos] != nil {
			return nil, false
		}
		params[pos] = arg
	}
	return params, true
}

func isNamedArg(e AnalyzedExpr) bool {
	_, ok := e.(*NamedArgExprQ)
	return ok
}

// builtinTextCasts are the built-in SQL functions whose body casts one
// polymorphic argument, at the index given, to text and calls an immutable
// function: textanycat and anytextcat (||), quote_literal and
// quote_nullable. Inlined, a call is as mutable as its arguments and that
// argument's type's output function. The catalog holds no other built-in
// function's body.
//
// pg: src/include/catalog/pg_proc.dat — textanycat, anytextcat, quote_literal, quote_nullable
var builtinTextCasts = map[uint32]int{2003: 1, 2004: 0, 1285: 0, 1290: 0}

// inlinableBody returns the expression the body of the SQL function up
// selects, coerced to retType as the call returns it, when the planner may
// put it in place of a call with params: a body of one SELECT of one
// expression, reading no table, that aggregates, groups, sorts, limits and
// returns sets of nothing, and runs no subquery. A polymorphic parameter
// given an argument takes the argument's type. It is nil otherwise, or
// when the body no longer analyzes.
//
// pg: src/backend/optimizer/util/clauses.c — inline_function
// pg: src/backend/executor/functions.c — check_sql_fn_retval
func (c *Catalog) inlinableBody(up *UserProc, params []AnalyzedExpr, retType uint32, restricted bool) (AnalyzedExpr, error) {
	fn := sqlFnInputs(up)
	polymorphic := false
	for i, t := range fn.types {
		// A polymorphic parameter takes its argument's type, or its
		// default's when the call leaves it out; one with neither keeps
		// its declared type, and a body reading it is not inlined.
		if isPolymorphic(t) && i < len(params) && params[i] != nil {
			fn.types[i], polymorphic = params[i].exprType(), true
		}
	}
	var q *Query
	if up.sqlBody != nil {
		if len(up.sqlBody.stmts) != 1 || polymorphic {
			return nil, nil
		}
		q = up.sqlBody.stmts[0].query
	} else {
		list, err := c.parseSQL(up.Body)
		if err != nil || list == nil || len(list.Items) != 1 {
			return nil, nil
		}
		sel, ok := unwrapRawStmt(list.Items[0]).(*nodes.SelectStmt)
		if !ok || sel.IntoClause != nil {
			return nil, nil
		}
		if restricted {
			saved := c.searchPath
			c.searchPath = []string{"pg_catalog", "pg_temp"}
			q, err = c.analyzeBodyStmt(sel, fn)
			c.searchPath = saved
			if err != nil {
				return nil, err
			}
		} else if q, err = c.analyzeBodyStmt(sel, fn); err != nil {
			return nil, nil
		}
	}
	if q == nil || q.DML != nil || q.Notify != nil || len(q.RangeTable) > 0 ||
		q.JoinTree != nil && (len(q.JoinTree.FromList) > 0 || q.JoinTree.Quals != nil) ||
		len(q.GroupClause) > 0 || len(q.GroupingSets) > 0 || q.HavingQual != nil || len(q.SortClause) > 0 ||
		q.LimitCount != nil || q.LimitOffset != nil || q.SetOp != SetOpNone || q.Distinct || len(q.DistinctOn) > 0 ||
		q.HasAggs || len(q.CTEList) > 0 || len(q.WindowClause) > 0 || len(q.LockingClauses) > 0 || len(q.TargetList) != 1 {
		return nil, nil
	}
	body := q.TargetList[0].Expr
	inlinable := true
	WalkAnalyzedExpr(body, func(n AnalyzedExpr) bool {
		if !inlinable {
			return false
		}
		switch v := n.(type) {
		case *SubLinkExpr, *AggExpr, *WindowFuncExpr, *GroupingFuncExpr:
			inlinable = false
		case *FuncCallExpr:
			if bp := c.procByOID[v.FuncOID]; bp != nil && bp.RetSet {
				inlinable = false
			}
		}
		return inlinable
	})
	if !inlinable {
		return nil, nil
	}
	if t := body.exprType(); t != retType {
		coerced, err := c.coerceToTargetType(body, t, retType, 'a')
		if err != nil {
			return nil, nil
		}
		body = coerced
	}
	return body, nil
}

// sqlFnInputs returns the parameters the string body of the SQL function
// up can name: its IN, INOUT and VARIADIC ones.
func sqlFnInputs(up *UserProc) *sqlFnParams {
	fn := &sqlFnParams{name: up.Name, types: slices.Clone(up.ArgTypes)}
	for i, name := range up.ArgNames {
		if up.ArgModes == nil || i < len(up.ArgModes) && up.ArgModes[i] != 'o' && up.ArgModes[i] != 't' {
			fn.names = append(fn.names, name)
		}
	}
	for len(fn.names) < len(fn.types) {
		fn.names = append(fn.names, "")
	}
	return fn
}

// callsMutable reports whether e calls a function whose volatility is at
// least least ('s' for a stable or volatile one, 'v' for a volatile one),
// as contain_mutable_functions and contain_volatile_functions ask before
// planning.
//
// pg: src/backend/optimizer/util/clauses.c — contain_mutable_functions, contain_volatile_functions
func (c *Catalog) callsMutable(e AnalyzedExpr, least byte) bool {
	found := false
	WalkAnalyzedExpr(e, func(n AnalyzedExpr) bool {
		found = found || c.nodeCalls(n, least)
		return !found
	})
	return found
}

// castsCall reports whether the casts coerced puts on operand, to reach
// the type an operator takes, call a function whose volatility is at least
// least; operand itself is not read.
func (c *Catalog) castsCall(coerced, operand AnalyzedExpr, least byte) bool {
	found := false
	WalkAnalyzedExpr(coerced, func(n AnalyzedExpr) bool {
		if n == operand || found {
			return false
		}
		found = c.nodeCalls(n, least)
		return !found
	})
	return found
}

// nodeCalls reports whether n itself, its arguments aside, calls a function
// whose volatility is at least least, as callsMutable asks of each node.
func (c *Catalog) nodeCalls(n AnalyzedExpr, least byte) bool {
	reaches := func(fn uint32) bool {
		bp := c.procByOID[fn]
		return bp != nil && !c.volatilityUnknown(fn) && (bp.Volatile == 'v' || least == 's' && bp.Volatile == 's')
	}
	switch v := n.(type) {
	case *FuncCallExpr:
		return reaches(v.FuncOID)
	case *OpExpr:
		return reaches(c.operatorFunction(v.OpOID))
	case *DistinctExprQ:
		return reaches(c.operatorFunction(v.OpOID))
	case *NullIfExprQ:
		return reaches(c.operatorFunction(v.OpOID))
	case *ScalarArrayOpExpr:
		return reaches(c.operatorFunction(v.OpOID))
	case *RowCompareExprQ:
		return slices.ContainsFunc(v.OpNos, func(op uint32) bool { return reaches(c.operatorFunction(op)) })
	case *CaseExprQ:
		// A simple CASE compares its operand by the = of each WHEN.
		return slices.ContainsFunc(v.When, func(w *CaseWhenQ) bool {
			return w != nil && w.eq != nil && (reaches(c.operatorFunction(w.eq.OpOID)) ||
				c.castsCall(w.eq.Left, v.Arg, least) || c.castsCall(w.eq.Right, w.Condition, least))
		})
	case *CoerceViaIOExpr:
		if least == 's' {
			var inType uint32
			if v.Arg != nil {
				inType = v.Arg.exprType()
			}
			return c.typeIOMutable(inType, false) || c.typeIOMutable(v.ResultType, true)
		}
	case *SQLValueFuncExpr:
		return least == 's'
	}
	return false
}

// strictExpr reports whether e is built only of what yields NULL when an
// input does: parameters, columns, constants, strict calls, coercions,
// COLLATE, a field of a composite, and NOT. Anything else counts as not
// strict.
//
// pg: src/backend/optimizer/util/clauses.c — contain_nonstrict_functions
func (c *Catalog) strictExpr(e AnalyzedExpr) bool {
	strict := true
	WalkAnalyzedExpr(e, func(n AnalyzedExpr) bool {
		if !strict {
			return false
		}
		switch v := n.(type) {
		case *ParamExpr, *VarExpr, *ConstExpr, *RelabelExpr, *CoerceViaIOExpr, *CollateExprQ, *FieldSelectExprQ:
		case *FuncCallExpr:
			strict = c.mayBeStrict(v.FuncOID)
		case *OpExpr:
			strict = c.mayBeStrict(c.operatorFunction(v.OpOID))
		case *BoolExprQ:
			strict = v.Op == BoolNot
		default:
			strict = false
		}
		return strict
	})
	return strict
}

// mayBeStrict reports whether the function fn is strict, or may be: a
// stand-in built from a signature may not know (strictnessUnknown).
func (c *Catalog) mayBeStrict(fn uint32) bool {
	bp := c.procByOID[fn]
	return bp != nil && (bp.IsStrict || c.strictnessUnknown(fn))
}

// procCost is the cost declared for the function fn, none for a stand-in
// built from a signature, which does not know it.
func (c *Catalog) procCost(fn uint32) float64 {
	if bp := c.procByOID[fn]; bp != nil && !c.isSignatureStandIn(fn) {
		return float64(bp.Cost)
	}
	return 0
}

// operands returns the operands an operator is called with.
func operands(op *OpExpr) []AnalyzedExpr {
	var args []AnalyzedExpr
	for _, arg := range []AnalyzedExpr{op.Left, op.Right} {
		if arg != nil {
			args = append(args, arg)
		}
	}
	return args
}

// foldsToNull reports whether the planner folds e to a NULL constant: a
// NULL, cast or not, a coercion or COLLATE of one, a call of a strict
// function one of whose arguments folds to one, whatever the function's
// volatility, as abs(NULL) in random() + abs(NULL::float8) does, a COALESCE
// of nothing else, and from 14 a NULLIF of one or of a constant and itself
// under a built-in immutable equality.
//
// pg: src/backend/optimizer/util/clauses.c — evaluate_function
func (m *mutability) foldsToNull(e AnalyzedExpr) bool {
	if e == nil {
		return false
	}
	if got, ok := m.null[e]; ok {
		return got
	}
	got := isNullConst(e)
	if !got {
		switch v := e.(type) {
		case *RelabelExpr:
			got = m.foldsToNull(v.Arg)
		case *CollateExprQ:
			got = m.foldsToNull(v.Arg)
		case *CoerceViaIOExpr:
			got = m.foldsToNull(v.Arg)
		case *FuncCallExpr:
			got = m.strictCall(v.FuncOID) && m.callArgsFoldToNull(v) ||
				m.inlinedFoldsToNull(e, v.FuncOID, v.Args, v.exprType())
		case *OpExpr:
			fn := m.c.operatorFunction(v.OpOID)
			got = m.strictCall(fn) && slices.ContainsFunc(operands(v), m.foldsToNull) ||
				m.inlinedFoldsToNull(e, fn, operands(v), v.exprType())
		case *ParamExpr:
			if arg := m.arg(v); arg != nil {
				got = m.outer.foldsToNull(arg)
			}
		case *CoalesceExprQ:
			got = !slices.ContainsFunc(v.Args, func(arg AnalyzedExpr) bool { return !m.foldsToNull(arg) })
		case *CaseExprQ:
			got = m.caseFoldsToNull(v)
		case *FieldSelectExprQ:
			// A field of a ROW(...) is the expression written for it.
			if field, in := m.rowField(v); field != nil {
				got = in.foldsToNull(field)
			}
		case *NullIfExprQ:
			got = m.c.release.foldsNullIf && len(v.Args) == 2 &&
				(m.foldsToNull(v.Args[0]) || m.builtinImmutable(v.OpOID) && sameConst(m.actual(v.Args[0]), m.actual(v.Args[1])))
		case *BoolExprQ:
			got = m.boolFoldsToNull(v)
		}
	}
	m.null[e] = got
	return got
}

// boolFoldsToNull reports whether NOT, AND or OR folds to NULL: NOT of what
// does, and AND or OR of arguments that fold to NULL or to the value that
// does not decide it, at least one to NULL.
//
// pg: src/backend/optimizer/util/clauses.c — simplify_and_arguments, simplify_or_arguments, negate_clause
func (m *mutability) boolFoldsToNull(v *BoolExprQ) bool {
	if v.Op == BoolNot {
		return len(v.Args) == 1 && m.foldsToNull(v.Args[0])
	}
	null := false
	for _, arg := range v.Args {
		if m.foldsToNull(arg) {
			null = true
			continue
		}
		if value, ok := m.foldedBool(arg); !ok || value == (v.Op == BoolOr) {
			return false
		}
	}
	return null
}

// omittedDefaults returns the defaults of the parameters call leaves out,
// which a call the planner keeps is given and evaluates; nil for one the
// catalog cannot read.
//
// pg: src/backend/optimizer/util/clauses.c — expand_function_arguments
func (m *mutability) omittedDefaults(call *FuncCallExpr) []AnalyzedExpr {
	up := m.c.userProcs[call.FuncOID]
	if up == nil || len(call.Args) >= len(up.ArgTypes) {
		return nil
	}
	params, ok := callParams(call.Args, len(up.ArgTypes))
	if !ok {
		return nil
	}
	var defaults []AnalyzedExpr
	for i, p := range params {
		if p == nil {
			if d := m.c.paramDefault(up, i); d != nil {
				defaults = append(defaults, d)
			}
		}
	}
	return defaults
}

// callArgsFoldToNull reports whether an argument of call folds to NULL, a
// parameter it leaves out read as its default.
//
// pg: src/backend/optimizer/util/clauses.c — simplify_function (expand_function_arguments)
func (m *mutability) callArgsFoldToNull(call *FuncCallExpr) bool {
	args := call.Args
	if up := m.c.userProcs[call.FuncOID]; up != nil && !m.expandsEndlessly(call) {
		if expanded, ok := m.c.expandedArgs(up, args); ok {
			args = expanded
		}
	}
	return slices.ContainsFunc(args, m.foldsToNull)
}

// expandsEndlessly reports whether the planner, expanding the defaults call
// leaves to its parameters, expands defaults without end: one calls a
// function, leaving out a parameter whose default leads back to one being
// expanded. PostgreSQL expands every default before it folds or inlines a
// call, read or not, and stops at its stack depth limit, which the check
// then fails with.
//
// pg: src/backend/optimizer/util/clauses.c — simplify_function (expand_function_arguments)
// pg: src/backend/tcop/postgres.c — check_stack_depth
func (m *mutability) expandsEndlessly(call *FuncCallExpr) bool {
	if !m.callDefaultsEndless(call) {
		return false
	}
	m.fail(&Error{Code: CodeStatementTooComplex, Message: "stack depth limit exceeded"})
	return true
}

// defaultEndless reports whether expanding the default of parameter i of fn
// leads back to a default being expanded. Each default is followed once.
func (m *mutability) defaultEndless(fn uint32, i int) bool {
	root := m.root()
	if root.defaults == nil {
		root.defaults = map[defaultParam]defaultExpansion{}
	}
	key := defaultParam{fn, i}
	switch root.defaults[key] {
	case defaultExpanding, defaultEndless:
		return true
	case defaultEnds:
		return false
	}
	root.defaults[key] = defaultExpanding
	endless := false
	WalkAnalyzedExpr(m.c.paramDefault(m.c.userProcs[fn], i), func(n AnalyzedExpr) bool {
		if call, ok := n.(*FuncCallExpr); ok && !endless {
			endless = m.callDefaultsEndless(call)
		}
		return !endless
	})
	root.defaults[key] = defaultEnds
	if endless {
		root.defaults[key] = defaultEndless
	}
	return endless
}

// callDefaultsEndless reports whether a default of a parameter call leaves
// out expands without end.
func (m *mutability) callDefaultsEndless(call *FuncCallExpr) bool {
	up := m.c.userProcs[call.FuncOID]
	if up == nil || len(call.Args) >= len(up.ArgTypes) {
		return false
	}
	params, ok := callParams(call.Args, len(up.ArgTypes))
	if !ok {
		return false
	}
	for i, arg := range params {
		if arg == nil && m.defaultEndless(call.FuncOID, i) {
			return true
		}
	}
	return false
}

// simpleCaseMutable is mutable1 of a simple CASE whose operand may fold to
// a constant, which the planner compares with each WHEN value in turn. An
// arm is dropped when its comparison folds to NULL. By a built-in immutable
// =, it is dropped when the operand and the value, cast to the types the =
// takes, are constants that are not equal, and ends the CASE when they are
// equal ones; an arm whose comparison is not known here is read with what
// follows, as a searched CASE's is. Any other = is called on the operand's
// constant, and its answer is not known here: the comparison is checked as
// the planner leaves it, and its arm and what follows are taken as reached.
//
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator (T_CaseExpr)
func (m *mutability) simpleCaseMutable(v *CaseExprQ) bool {
	for _, w := range v.When {
		if w == nil || m.whenFoldsToNull(w, true) {
			continue
		}
		if !m.settles(w) {
			cmp := w.eq
			if cmp == nil {
				cmp = &OpExpr{ResultType: BOOLOID, Left: v.Arg, Right: w.Condition}
			}
			if m.mutable1(cmp) || m.mutable1(w.Result) {
				return true
			}
			continue
		}
		if equal, known := constsEqual(m.actual(w.eq.Left), m.actual(w.eq.Right)); known {
			if equal {
				return m.mutable1(w.Result)
			}
			continue
		}
		if m.mutable1(w.Condition) || m.mutable1(w.Result) {
			return true
		}
	}
	return m.mutable1(v.Default)
}

// actual returns e, or, when e is a parameter of an inlined body, the
// argument it stands for, followed out through each inlining.
func (m *mutability) actual(e AnalyzedExpr) AnalyzedExpr {
	e, _ = m.actualIn(e)
	return e
}

// actualIn is actual, with the context of the expression it returns.
func (m *mutability) actualIn(e AnalyzedExpr) (AnalyzedExpr, *mutability) {
	for {
		p, ok := e.(*ParamExpr)
		if !ok {
			return e, m
		}
		arg := m.arg(p)
		if arg == nil {
			return e, m
		}
		e, m = arg, m.outer
	}
}

// rowField returns the expression written for the field v selects of a
// ROW(...), read through the parameters of inlined bodies, with its
// context, or nil when v selects no field of one.
//
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator (T_FieldSelect)
func (m *mutability) rowField(v *FieldSelectExprQ) (AnalyzedExpr, *mutability) {
	arg, in := m.actualIn(v.Arg)
	if row, ok := arg.(*RowExprQ); ok && v.FieldNum >= 1 && int(v.FieldNum) <= len(row.Args) {
		return row.Args[v.FieldNum-1], in
	}
	return nil, nil
}

// settles reports whether w's comparison of a simple CASE's operand is a
// built-in immutable =, with no cast calling a mutable function, which
// the constants it compares decide.
func (m *mutability) settles(w *CaseWhenQ) bool {
	return w.eq != nil && m.builtinImmutable(w.eq.OpOID) && !m.mutable1(w.eq.Left) && !m.mutable1(w.eq.Right)
}

// whenFoldsToNull reports whether the comparison w makes of a simple CASE's
// operand folds to NULL, which drops its arm. It compares the operand and
// the value cast to the types its = takes, and a cast called on NULL need
// not answer NULL. With an operand that may fold to a constant, foldable,
// the comparison is simplified as any call is; with another, the value and
// its casts are, and a strict = given a NULL folds to one.
//
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator (T_CaseExpr, T_CaseTestExpr)
func (m *mutability) whenFoldsToNull(w *CaseWhenQ, foldable bool) bool {
	switch {
	case w.eq == nil:
		return false
	case foldable:
		return m.foldsToNull(w.eq)
	}
	return m.strictCall(m.c.operatorFunction(w.eq.OpOID)) && m.foldsToNull(w.eq.Right)
}

// intConsts reads a and b as integer constants other than NULL.
func intConsts(a, b AnalyzedExpr) (i, j int64, ok bool) {
	x, ok1 := a.(*ConstExpr)
	y, ok2 := b.(*ConstExpr)
	if !ok1 || !ok2 || x.IsNull || y.IsNull || !isIntegerType(x.TypeOID) || !isIntegerType(y.TypeOID) {
		return 0, 0, false
	}
	i, err1 := strconv.ParseInt(strings.TrimSpace(x.Value), 10, 64)
	j, err2 := strconv.ParseInt(strings.TrimSpace(y.Value), 10, 64)
	return i, j, err1 == nil && err2 == nil
}

// constsEqual reports whether the constants a and b are equal, known when
// both are constants of one type whose equality the check can decide: an
// integer, a boolean, or text compared byte for byte. A literal of unknown
// type is read as the other's type, as resolving = coerces it, and two are
// read as text.
//
// pg: src/backend/parser/parse_oper.c — oper_select_candidate (unknown literals)
func constsEqual(a, b AnalyzedExpr) (equal, known bool) {
	x, ok1 := a.(*ConstExpr)
	y, ok2 := b.(*ConstExpr)
	if !ok1 || !ok2 || x.IsNull || y.IsNull {
		return false, false
	}
	typ := x.TypeOID
	switch {
	case x.TypeOID == y.TypeOID && typ == UNKNOWNOID:
		typ = TEXTOID
	case x.TypeOID == UNKNOWNOID:
		typ = y.TypeOID
	case y.TypeOID != UNKNOWNOID && y.TypeOID != typ:
		return false, false
	}
	switch typ {
	case INT2OID, INT4OID, INT8OID:
		i, err1 := strconv.ParseInt(strings.TrimSpace(x.Value), 10, 64)
		j, err2 := strconv.ParseInt(strings.TrimSpace(y.Value), 10, 64)
		return i == j, err1 == nil && err2 == nil
	case BOOLOID:
		i, ok1 := parseBoolConst(x.Value)
		j, ok2 := parseBoolConst(y.Value)
		return i == j, ok1 && ok2
	case TEXTOID, VARCHAROID:
		return x.Value == y.Value, true
	}
	return false, false
}

// parseBoolConst reads a boolean's text as boolin does.
//
// pg: src/backend/utils/adt/bool.c — parse_bool_with_len
func parseBoolConst(s string) (value, ok bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "t", "tr", "tru", "true", "y", "ye", "yes", "on", "1":
		return true, true
	case "f", "fa", "fal", "fals", "false", "n", "no", "of", "off", "0":
		return false, true
	}
	return false, false
}

// caseFoldsToNull reports whether a CASE folds to NULL: its arms whose
// condition folds to FALSE or NULL dropped, it is left with one folding to
// TRUE whose result does, or with none and an ELSE that does or is missing.
// A simple CASE's arm is settled only by a built-in immutable =, dropped
// when its comparison folds to NULL or compares constants that are not
// equal, and taken when they are equal.
//
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator (T_CaseExpr)
func (m *mutability) caseFoldsToNull(v *CaseExprQ) bool {
	foldable := v.Arg != nil && m.mayFold(v.Arg)
	for _, w := range v.When {
		if w == nil {
			continue
		}
		if v.Arg != nil {
			if !m.settles(w) {
				return false
			}
			if m.whenFoldsToNull(w, foldable) {
				continue
			}
			equal, known := constsEqual(m.actual(w.eq.Left), m.actual(w.eq.Right))
			if !known {
				return false
			}
			if equal {
				return m.foldsToNull(w.Result)
			}
			continue
		}
		if m.foldsToNull(w.Condition) {
			continue
		}
		value, ok := m.foldedBool(w.Condition)
		if !ok {
			return false
		}
		if value {
			return m.foldsToNull(w.Result)
		}
	}
	return v.Default == nil || m.foldsToNull(v.Default)
}

// builtinImmutable reports whether op is a built-in operator calling an
// immutable function, whose equality a constant has with itself.
func (m *mutability) builtinImmutable(op uint32) bool {
	fn := m.c.operatorFunction(op)
	return op != 0 && op < FirstNormalObjectId && fn != 0 && !m.c.isProcMutable(fn)
}

// keptCalls is what the functions planning leaves of an expression calls
// cost, in units of cpu_operator_cost, and whether one is volatile.
type keptCalls struct {
	cost     float64
	volatile bool
}

func (k *keptCalls) add(o keptCalls) {
	k.cost += o.cost
	k.volatile = k.volatile || o.volatile
}

// costly reports whether the planner declines to inline a body reading
// twice an argument that calls k: one costing more than ten operators, or
// calling a volatile function.
//
// pg: src/backend/optimizer/util/clauses.c — inline_function (substitute_actual_parameters)
func (k keptCalls) costly() bool {
	return k.cost > 10 || k.volatile
}

// kept returns what the functions planning leaves of e call, e an argument
// of a call in m's expression or a part of one, as the planner asks of an
// argument a body reads twice once it has simplified it: what folds to a
// constant is gone, a parameter of an inlined body is the argument it
// stands for, a call the planner inlines is its body, one it keeps is given
// the defaults of what it leaves out, a field of a ROW(...) is the
// expression written for it, and a CASE or COALESCE keeps the parts its
// folding does not drop. Each node is read once in its context, so a body
// reading a parameter twice counts its argument twice without reading it
// again.
//
// pg: src/backend/optimizer/util/clauses.c — inline_function (cost_qual_eval_node, contain_volatile_functions)
func (m *mutability) kept(e AnalyzedExpr) keptCalls {
	if e == nil || m.foldsToNull(e) || m.mayFold(e) {
		return keptCalls{}
	}
	if got, ok := m.calls[e]; ok {
		return got
	}
	got := m.computeKept(e)
	m.calls[e] = got
	return got
}

func (m *mutability) computeKept(e AnalyzedExpr) keptCalls {
	switch v := e.(type) {
	case *ParamExpr:
		if arg := m.arg(v); arg != nil {
			return m.outer.kept(arg)
		}
		return keptCalls{}
	case *FieldSelectExprQ:
		if field, in := m.rowField(v); field != nil {
			return in.kept(field)
		}
	case *FuncCallExpr, *OpExpr:
		if body, in := m.inlinedIn(e); body != nil {
			return in.kept(body)
		}
	case *BoolExprQ:
		if _, ok := m.foldedBool(v); ok {
			return keptCalls{}
		}
	}
	var k keptCalls
	parts := AnalyzedExprChildren(e)
	switch v := e.(type) {
	case *FuncCallExpr:
		parts = append(parts, m.omittedDefaults(v)...)
	case *CoalesceExprQ:
		parts = nil
		for _, arg := range v.Args {
			if m.foldsToNull(arg) {
				continue
			}
			parts = append(parts, arg)
			if m.foldsToValue(arg) {
				break
			}
		}
	case *CaseExprQ:
		// The CASE calls only the comparisons folding keeps. One of a
		// constant operand is simplified as any call is; one of another
		// operand is not inlined, its = and the casts on the operand
		// counting as declared, while the value and its casts are
		// simplified.
		var compared []*CaseWhenQ
		parts, compared = m.keptCase(v)
		foldable := v.Arg != nil && m.mayFold(v.Arg)
		for _, w := range compared {
			if foldable {
				k.add(m.kept(w.eq))
				continue
			}
			k.add(m.ownCalls(w.eq))
			WalkAnalyzedExpr(w.eq.Left, func(n AnalyzedExpr) bool {
				if n == v.Arg {
					return false
				}
				k.add(m.ownCalls(n))
				return true
			})
			k.add(m.kept(w.eq.Right))
		}
	}
	if _, ok := e.(*CaseExprQ); !ok {
		k.add(m.ownCalls(e))
	}
	for _, part := range parts {
		k.add(m.kept(part))
	}
	return k
}

// ownCalls is what n itself calls, its arguments aside: its cost, as the
// planner charges it in units of cpu_operator_cost, and whether it calls a
// volatile function. A CASE's comparisons are left to the caller.
//
// pg: src/backend/optimizer/path/costsize.c — cost_qual_eval_walker
func (m *mutability) ownCalls(n AnalyzedExpr) keptCalls {
	c := m.c
	if _, ok := n.(*CaseExprQ); ok {
		return keptCalls{}
	}
	k := keptCalls{volatile: c.nodeCalls(n, 'v')}
	switch v := n.(type) {
	case *FuncCallExpr:
		k.cost = c.procCost(v.FuncOID)
	case *OpExpr:
		k.cost = c.procCost(c.operatorFunction(v.OpOID))
	case *DistinctExprQ:
		k.cost = c.procCost(c.operatorFunction(v.OpOID))
	case *NullIfExprQ:
		k.cost = c.procCost(c.operatorFunction(v.OpOID))
	case *ScalarArrayOpExpr:
		// The operator is taken to decide after half the elements.
		k.cost = c.procCost(c.operatorFunction(v.OpOID)) * m.arrayLength(v.Right) * 0.5
	case *RowCompareExprQ:
		for _, op := range v.OpNos {
			k.cost += c.procCost(c.operatorFunction(op))
		}
	case *CoerceViaIOExpr:
		var inType uint32
		if v.Arg != nil {
			inType = v.Arg.exprType()
		}
		k.cost = c.ioCost(v.ResultType, true) + c.ioCost(inType, false)
	case *MinMaxExprQ, *SQLValueFuncExpr, *XmlExprQ, *JsonExprQ:
		k.cost = 1
	}
	return k
}

// ioCost is the cost of the input function of typeOID, or of its output
// function, as an I/O coercion calls them. A domain is read by domain_in
// and written by its base type's output function; a type the catalog
// records no I/O function for is read and written by enum_in, record_in,
// range_in, multirange_in or array_in and their output functions, which
// cost one operator.
//
// pg: src/backend/optimizer/path/costsize.c — cost_qual_eval_walker (CoerceViaIO)
func (c *Catalog) ioCost(typeOID uint32, input bool) float64 {
	if c.domainTypes[typeOID] != nil {
		if input {
			return 1
		}
		for dt := c.domainTypes[typeOID]; dt != nil; dt = c.domainTypes[typeOID] {
			typeOID = dt.BaseTypeOID
		}
	}
	bt := c.typeByOID[typeOID]
	if bt == nil {
		return 1
	}
	fn := bt.Output
	if input {
		fn = bt.Input
	}
	if fn == 0 {
		return 1
	}
	return c.procCost(fn)
}

// arrayLength is the number of elements the planner, with no statistics to
// read, takes the array e to hold once planning has simplified it, a
// relabeling or COLLATE, which it makes one, looked through: none for NULL,
// a constant's, folded or written, the elements of a one-dimensional
// ARRAY[...], and ten otherwise.
//
// pg: src/backend/utils/adt/selfuncs.c — estimate_array_length
func (m *mutability) arrayLength(e AnalyzedExpr) float64 {
	in := m
	for {
		e, in = in.actualIn(e)
		if r, ok := e.(*RelabelExpr); ok {
			e = r.Arg
		} else if col, ok := e.(*CollateExprQ); ok {
			e = col.Arg
		} else {
			break
		}
	}
	if in.foldsToNull(e) {
		return 0
	}
	switch v := e.(type) {
	case *ConstExpr:
		if n, ok := arrayLiteralItems(v.Value); ok {
			return n
		}
	case *ArrayExprQ:
		if !arrayOfArrays(v) {
			return float64(len(v.Elements))
		}
		if in.mayFold(v) {
			if n, ok := arrayItems(v); ok {
				return n
			}
		}
	}
	return 10
}

// arrayOfArrays reports whether v is an ARRAY[...] of arrays, written in
// more than one dimension.
func arrayOfArrays(v *ArrayExprQ) bool {
	return len(v.Elements) > 0 && v.Elements[0].exprType() == v.ArrayType
}

// arrayItems counts the elements of every dimension of v, an ARRAY[...]
// whose arrays are written in it, as folding it to a constant holds them.
func arrayItems(v *ArrayExprQ) (float64, bool) {
	if !arrayOfArrays(v) {
		return float64(len(v.Elements)), true
	}
	n := 0.0
	for _, el := range v.Elements {
		sub, ok := el.(*ArrayExprQ)
		if !ok {
			return 0, false
		}
		k, ok := arrayItems(sub)
		if !ok {
			return 0, false
		}
		n += k
	}
	return n, true
}

// arrayLiteralItems counts the elements of every dimension of an array
// constant's text, as array_in reads it: items separated by commas within
// braces, an item quoted or escaped with a backslash, behind dimensions
// given as [lower:upper]=. ok is false for text it does not read.
//
// pg: src/backend/utils/adt/arrayfuncs.c — array_in (ReadArrayStr)
func arrayLiteralItems(s string) (n float64, ok bool) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") {
		i := strings.IndexByte(s, '=')
		if i < 0 {
			return 0, false
		}
		s = strings.TrimSpace(s[i+1:])
	}
	if !strings.HasPrefix(s, "{") {
		return 0, false
	}
	depth, quoted, inItem := 0, false, false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == '\\':
			i++
			if !inItem {
				inItem = true
				n++
			}
		case quoted:
			quoted = ch != '"'
		case ch == '"':
			quoted = true
			if !inItem {
				inItem = true
				n++
			}
		case ch == '{':
			depth++
			inItem = false
		case ch == '}':
			depth--
			inItem = false
			if depth == 0 && strings.TrimSpace(s[i+1:]) != "" {
				return 0, false
			}
		case ch == ',':
			inItem = false
		case ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\v' || ch == '\f':
		default:
			if !inItem {
				inItem = true
				n++
			}
		}
	}
	return n, depth == 0 && !quoted
}

// keptCase returns the parts of a CASE that folding keeps, and the WHENs
// of a simple CASE whose comparison it keeps, their values left to the
// comparison: an arm whose condition folds to FALSE or NULL is dropped, and
// one folding to TRUE ends the CASE with its result, as mutable1 reads
// them.
func (m *mutability) keptCase(v *CaseExprQ) (parts []AnalyzedExpr, compared []*CaseWhenQ) {
	if v.Arg != nil {
		parts = append(parts, v.Arg)
	}
	foldable := v.Arg != nil && m.mayFold(v.Arg)
	for _, w := range v.When {
		if w == nil {
			continue
		}
		switch {
		case v.Arg == nil:
			if m.foldsToNull(w.Condition) {
				continue
			}
			if value, ok := m.foldedBool(w.Condition); ok {
				if value {
					return append(parts, w.Result), compared
				}
				continue
			}
		case m.whenFoldsToNull(w, foldable):
			continue
		case foldable && m.settles(w):
			if equal, known := constsEqual(m.actual(w.eq.Left), m.actual(w.eq.Right)); known {
				if equal {
					return append(parts, w.Result), compared
				}
				continue
			}
		}
		if v.Arg != nil && w.eq != nil {
			compared = append(compared, w)
			parts = append(parts, w.Result)
			continue
		}
		parts = append(parts, w.Condition, w.Result)
	}
	return append(parts, v.Default), compared
}

// sameConst reports whether a and b are the same constant other than NULL,
// written the same way.
func sameConst(a, b AnalyzedExpr) bool {
	x, ok1 := a.(*ConstExpr)
	y, ok2 := b.(*ConstExpr)
	return ok1 && ok2 && !x.IsNull && !y.IsNull && x.TypeOID == y.TypeOID && x.Value == y.Value
}

func (m *mutability) strictCall(fn uint32) bool {
	bp := m.c.procByOID[fn]
	return bp != nil && bp.IsStrict && !bp.RetSet && bp.RetType != RECORDOID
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
	}
	return false
}

// foldsToValue reports whether planning folds e to a constant other than
// NULL: one written so, with a COLLATE or not, or one coerced by a built-in
// immutable strict cast between scalar types, which answers a value for a
// value. A parameter of an
// inlined body is read as the argument it stands for, and a call the
// planner inlines as its body.
func (m *mutability) foldsToValue(e AnalyzedExpr) bool {
	if got, ok := m.values[e]; ok {
		return got
	}
	got := m.computeFoldsToValue(e)
	m.values[e] = got
	return got
}

func (m *mutability) computeFoldsToValue(e AnalyzedExpr) bool {
	switch v := e.(type) {
	case *ConstExpr:
		return !v.IsNull
	case *ParamExpr:
		if arg := m.arg(v); arg != nil {
			return m.outer.foldsToValue(arg)
		}
	case *RelabelExpr:
		return m.foldsToValue(v.Arg)
	case *CollateExprQ:
		return m.foldsToValue(v.Arg)
	case *FuncCallExpr:
		if body, in := m.inlinedIn(v); body != nil {
			return in.foldsToValue(body)
		}
		return v.CoerceFormat != 0 && v.FuncOID < FirstNormalObjectId && m.c.scalarCast(v) && m.strictCall(v.FuncOID) &&
			!m.c.isProcMutable(v.FuncOID) && len(v.Args) > 0 && !slices.ContainsFunc(v.Args, func(arg AnalyzedExpr) bool { return !m.foldsToValue(arg) })
	}
	return false
}

// scalarCast reports whether call casts a type of the numeric, string,
// boolean, date and time or timespan category to another: such a cast
// answers a value for a value, where one from jsonb answers NULL for a JSON
// null.
//
// pg: src/backend/utils/adt/jsonb.c — jsonb_float8 (cannotCastJsonbValue)
func (c *Catalog) scalarCast(call *FuncCallExpr) bool {
	scalar := func(oid uint32) bool {
		t := c.typeByOID[oid]
		return t != nil && strings.IndexByte("NSBDT", t.Category) >= 0
	}
	return len(call.Args) > 0 && scalar(call.Args[0].exprType()) && scalar(call.ResultType)
}

// foldedBool reads the boolean other than NULL that planning folds e to,
// known when e is such a constant, a built-in immutable = or <> of two
// constants constsEqual decides, an ordering of two integer constants, or
// NOT, AND or OR of what is known. A parameter of an inlined body is read
// as the argument it stands for, and a call the planner inlines as its
// body.
//
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator
func (m *mutability) foldedBool(e AnalyzedExpr) (value, ok bool) {
	if got, found := m.bools[e]; found {
		return got.value, got.known
	}
	value, ok = m.computeFoldedBool(e)
	m.bools[e] = foldedBoolean{value, ok}
	return value, ok
}

// foldedBoolean is foldedBool's answer for one node: the value, and whether
// it is known.
type foldedBoolean struct {
	value, known bool
}

func (m *mutability) computeFoldedBool(e AnalyzedExpr) (value, ok bool) {
	switch v := e.(type) {
	case *ConstExpr:
		if v.TypeOID == BOOLOID && !v.IsNull {
			return parseBoolConst(v.Value)
		}
	case *ParamExpr:
		if arg := m.arg(v); arg != nil {
			return m.outer.foldedBool(arg)
		}
	case *FuncCallExpr:
		if body, in := m.inlinedIn(v); body != nil {
			return in.foldedBool(body)
		}
	case *OpExpr:
		if body, in := m.inlinedIn(v); body != nil {
			return in.foldedBool(body)
		}
		o := m.c.operByOID[v.OpOID]
		if o == nil || v.Left == nil || !m.builtinImmutable(v.OpOID) {
			return false, false
		}
		switch o.Name {
		case "=", "<>":
			equal, known := constsEqual(m.actual(v.Left), m.actual(v.Right))
			return equal == (o.Name == "="), known
		case "<", "<=", ">", ">=":
			i, j, ok := intConsts(m.actual(v.Left), m.actual(v.Right))
			if !ok {
				return false, false
			}
			switch o.Name {
			case "<":
				return i < j, true
			case "<=":
				return i <= j, true
			case ">":
				return i > j, true
			}
			return i >= j, true
		}
	case *BoolExprQ:
		if v.Op == BoolNot {
			if len(v.Args) != 1 {
				return false, false
			}
			value, ok := m.foldedBool(v.Args[0])
			return !value, ok
		}
		// AND is FALSE once an argument is, and TRUE when every one is; OR
		// the other way round.
		absorbing := v.Op == BoolOr
		known := len(v.Args) > 0
		for _, arg := range v.Args {
			value, ok := m.foldedBool(arg)
			if ok && value == absorbing {
				return absorbing, true
			}
			known = known && ok
		}
		return !absorbing, known
	}
	return false, false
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
// system column, or a generated column of rel, the whole row reading every
// column, and one other than a column that calls a mutable function.
//
// pg: src/backend/commands/tablecmds.c:20645 (REL_18_7) — ComputePartitionAttrs
func (c *Catalog) checkPartitionKeyExpr(rel *Relation, expr AnalyzedExpr) error {
	read := make(map[int16]bool)
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if v, ok := e.(*VarExpr); ok && v.LevelsUp == 0 {
			read[v.AttNum] = true
		}
		return true
	})
	// 12 refuses the whole row first, which 13 reads as every column.
	// pg: src/backend/commands/tablecmds.c:16034 (REL_12_22) — ComputePartitionAttrs
	if read[0] && !c.release.partitionKeyWholeRow {
		return errInvalidObjectDefinition("partition key expressions cannot contain whole-row references")
	}
	for attNum := range read {
		if attNum < 0 {
			return errInvalidObjectDefinition("partition key expressions cannot contain system column references")
		}
	}
	for _, col := range rel.Columns {
		if col.Generated != 0 && (read[col.AttNum] || read[0]) {
			return errGeneratedPartitionKey(col.Name)
		}
	}
	if v, ok := expr.(*VarExpr); ok && v.AttNum > 0 {
		return nil
	}
	if c.installingSnapshot {
		// A synced key was accepted by the server that holds it.
		return nil
	}
	if mutable, err := c.plannedMutable(expr); err != nil {
		return err
	} else if mutable {
		return errInvalidObjectDefinition("functions in partition key expression must be marked IMMUTABLE")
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
// parent's is, from, the parent column whose expression it copies. A column
// whose parent is not generated cannot be, from PostgreSQL 16; before, it
// may.
//
// Before 16 a generated parent column takes no generation expression in the
// child either (42611), which is left unjudged here: the SDL restates an
// inherited generated column's expression in the child (pg/driver's
// childGeneration gap), and refusing it would refuse the catalog's own SDL.
//
// pg: src/backend/commands/tablecmds.c:3359 (REL_18_7) — MergeChildAttribute
// pg: src/backend/commands/tablecmds.c:3072 (REL_18_7) — MergeAttributes
// pg: src/backend/commands/tablecmds.c:2972 (REL_15_20) — MergeAttributes
func (c *Catalog) mergeChildGeneration(cd *ColumnDef, inhKind byte, inhExpr string, from columnRef, ownDefault bool) error {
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
		cd.Generated, cd.GenerationExpr, cd.generationFrom = inhKind, inhExpr, from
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
func (c *Catalog) mergeLikeExprIntoGenerated(cd *ColumnDef, schema *Schema, relName string, inhKind byte, inhExpr string, inhFrom columnRef) error {
	likeExpr := cd.Default
	if cd.Generated != 0 {
		likeExpr = cd.GenerationExpr
		if !c.release.childGeneratedIffParent {
			return &Error{Code: CodeInvalidColumnDefinition, Message: fmt.Sprintf(
				"child column %q specifies generation expression\nHint: Omit the generation expression in the definition of the child table column to inherit the generation expression from the parent table.", cd.Name)}
		}
		if err := c.mergeChildGeneration(cd, inhKind, inhExpr, inhFrom, false); err != nil {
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
