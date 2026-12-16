package catalog

import (
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// DMLQ is what an INSERT, UPDATE, DELETE or MERGE adds to a Query, whose
// FROM items are its FROM or USING ones and whose WHERE is its own.
//
// pg: src/include/nodes/parsenodes.h — Query
type DMLQ struct {
	Command nodes.CmdType // CMD_INSERT, CMD_UPDATE, CMD_DELETE or CMD_MERGE
	// Target is the range table index of the relation changed, which is not
	// among the FROM items.
	Target      int
	Assignments []*AssignmentQ // the columns an INSERT or UPDATE sets
	// Rows is an INSERT's VALUES rows and Source its query; DEFAULT VALUES
	// has neither. Source is a query on its own, with no outer level.
	Rows          [][]AnalyzedExpr
	Source        *Query
	Override      nodes.OverridingKind
	OnConflict    *OnConflictQ
	MergeJoin     AnalyzedExpr // a MERGE's ON condition
	MergeActions  []*MergeActionQ
	ReturningList []*TargetEntry
	// ReturningOld and ReturningNew are the aliases RETURNING WITH (...)
	// gives the row before and after the change.
	ReturningOld, ReturningNew string
}

// AssignmentQ is one column an INSERT, UPDATE or MERGE gives a value.
//
// pg: src/include/nodes/primnodes.h — TargetEntry of a DML statement's
// targetList, whose resno is the column, with FieldStore and
// SubscriptingRef around the value for a part of one
type AssignmentQ struct {
	AttNum int16 // the target's column
	// Path is the part of the column assigned, outermost step first; nil for
	// all of it.
	Path []AssignStepQ
	// Value is what the column is set to. It is nil for a column of an
	// INSERT, whose values are in its rows or its query, and where
	// MultiSource gives it.
	Value AnalyzedExpr
	// MultiSource is the subquery of SET (a, b) = (SELECT ...), shared by the
	// assignments of one such item, whose output column MultiCol (1-based) is
	// this column's value.
	MultiSource *SubLinkExpr
	MultiCol    int
}

// AssignStepQ is one step from a column to the part of it assigned: a field,
// or the subscripts that follow each other.
type AssignStepQ struct {
	Field      string
	Subscripts []SubscriptQ
}

// OnConflictQ is an INSERT's ON CONFLICT clause.
//
// pg: src/include/nodes/primnodes.h — OnConflictExpr
type OnConflictQ struct {
	Elems         []*InferenceElemQ
	Where         AnalyzedExpr // the arbiter index's predicate
	ConstraintOID uint32       // ON CONSTRAINT
	DoUpdate      bool
	Set           []*AssignmentQ
	UpdateWhere   AnalyzedExpr
}

// InferenceElemQ is one column or expression ON CONFLICT infers its arbiter
// index from.
//
// pg: src/include/nodes/primnodes.h — InferenceElem
type InferenceElemQ struct {
	Expr       AnalyzedExpr
	Collation  *CollateExprQ // the COLLATE clause's, over Expr; nil without one
	OpClass    string        // the operator class as written, "" for the default
	OpClassOID uint32        // a user's
}

// MergeActionQ is one WHEN clause of a MERGE.
//
// pg: src/include/nodes/primnodes.h — MergeAction
type MergeActionQ struct {
	Match       nodes.MergeMatchKind
	Command     nodes.CmdType // CMD_INSERT, CMD_UPDATE, CMD_DELETE or CMD_NOTHING
	Qual        AnalyzedExpr
	Override    nodes.OverridingKind
	Assignments []*AssignmentQ
	Row         []AnalyzedExpr // an INSERT's values, nil for DEFAULT VALUES
}

// SetToDefaultExpr is DEFAULT standing for a value.
//
// pg: src/include/nodes/primnodes.h — SetToDefault
type SetToDefaultExpr struct {
	TypeOID   uint32
	TypeMod   int32
	Collation uint32
}

func (s *SetToDefaultExpr) exprType() uint32      { return s.TypeOID }
func (s *SetToDefaultExpr) exprTypMod() int32     { return s.TypeMod }
func (s *SetToDefaultExpr) exprCollation() uint32 { return s.Collation }

// CurrentOfExprQ is WHERE CURRENT OF cursor.
//
// pg: src/include/nodes/primnodes.h — CurrentOfExpr
type CurrentOfExprQ struct{ Cursor string }

func (*CurrentOfExprQ) exprType() uint32      { return BOOLOID }
func (*CurrentOfExprQ) exprTypMod() int32     { return -1 }
func (*CurrentOfExprQ) exprCollation() uint32 { return 0 }

// MergeActionExprQ is MERGE_ACTION() in a MERGE's RETURNING list.
//
// pg: src/include/nodes/primnodes.h — MergeSupportFunc
type MergeActionExprQ struct{}

func (*MergeActionExprQ) exprType() uint32      { return TEXTOID }
func (*MergeActionExprQ) exprTypMod() int32     { return -1 }
func (*MergeActionExprQ) exprCollation() uint32 { return DEFAULT_COLLATION_OID }

// output returns the columns a query gives the query around it: the
// RETURNING list of one that changes data, otherwise the target list.
func (q *Query) output() []*TargetEntry {
	if q.DML != nil {
		return q.DML.ReturningList
	}
	return nonJunkTargetEntries(q.TargetList)
}

// hasModifyingCTE reports whether an item of the query's WITH changes data.
func (q *Query) hasModifyingCTE() bool {
	return slices.ContainsFunc(q.CTEList, func(cte *CommonTableExprQ) bool { return cte.Query.DML != nil })
}

// parts calls expr for each expression the statement holds, and sub for its
// source query.
func (d *DMLQ) parts(expr func(AnalyzedExpr), sub func(*Query)) {
	row := func(exprs []AnalyzedExpr) {
		for _, e := range exprs {
			expr(e)
		}
	}
	assignments := func(list []*AssignmentQ) {
		for _, a := range list {
			for _, step := range a.Path {
				for _, s := range step.Subscripts {
					expr(s.Lower)
					expr(s.Upper)
				}
			}
			expr(a.Value)
			if a.MultiSource != nil && a.MultiCol == 1 {
				expr(a.MultiSource)
			}
		}
	}
	assignments(d.Assignments)
	for _, r := range d.Rows {
		row(r)
	}
	sub(d.Source)
	if oc := d.OnConflict; oc != nil {
		for _, el := range oc.Elems {
			if el.Collation != nil {
				expr(el.Collation)
			} else {
				expr(el.Expr)
			}
		}
		expr(oc.Where)
		assignments(oc.Set)
		expr(oc.UpdateWhere)
	}
	expr(d.MergeJoin)
	for _, m := range d.MergeActions {
		expr(m.Qual)
		assignments(m.Assignments)
		row(m.Row)
	}
	for _, te := range d.ReturningList {
		expr(te.Expr)
	}
}
