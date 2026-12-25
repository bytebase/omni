package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Analyzed query types, translated from PG's parsenodes.h and primnodes.h.
// These represent the post-analysis (semantically resolved) form of a SELECT statement.
//
// pg: src/include/nodes/parsenodes.h — Query
// pg: src/include/nodes/primnodes.h — TargetEntry, Var, Const, FuncExpr, etc.

// --- Shared enumeration types (used by both query types and ruleutils) ---

// SetOpType identifies a set operation.
type SetOpType int

const (
	SetOpNone SetOpType = iota
	SetOpUnion
	SetOpUnionAll
	SetOpIntersect
	SetOpIntersectAll
	SetOpExcept
	SetOpExceptAll
)

// JoinType identifies the kind of JOIN.
type JoinType int

const (
	JoinInner JoinType = iota
	JoinLeft
	JoinRight
	JoinFull
	JoinCross // not produced by the analyzer: a CROSS JOIN is JoinInner with no Quals
)

// BoolOpType identifies a boolean operator.
type BoolOpType int

const (
	BoolAnd BoolOpType = iota
	BoolOr
	BoolNot
)

// ResultColumn is the output of SELECT type inference.
//
// pg: src/backend/commands/view.c — DefineVirtualRelation (column metadata)
type ResultColumn struct {
	Name      string
	TypeOID   uint32
	TypeMod   int32
	Collation uint32
}

// Query represents an analyzed SELECT statement.
//
// pg: src/include/nodes/parsenodes.h — Query
type Query struct {
	TargetList []*TargetEntry
	RangeTable []*RangeTableEntry
	JoinTree   *JoinTree
	// GroupClause is the distinct expressions GROUP BY names; GroupingSets
	// says how they combine when it is not plain.
	GroupClause    []*SortGroupClause
	GroupDistinct  bool // GROUP BY DISTINCT
	HavingQual     AnalyzedExpr
	SortClause     []*SortGroupClause
	LimitCount     AnalyzedExpr
	LimitOffset    AnalyzedExpr
	LimitWithTies  bool      // FETCH FIRST ... WITH TIES
	SetOp          SetOpType // SetOpNone for simple SELECT
	AllSetOp       bool      // true for ALL variants
	LArg           *Query    // left side of set op
	RArg           *Query    // right side of set op
	Distinct       bool      // SELECT DISTINCT
	DistinctOn     []*SortGroupClause
	HasAggs        bool
	CTEList        []*CommonTableExprQ // WITH clause CTEs
	WindowClause   []*WindowClauseQ    // WINDOW clause
	IsRecursive    bool                // WITH RECURSIVE
	GroupingSets   []*GroupingSetQ     // GROUPING SETS/ROLLUP/CUBE (nil for plain GROUP BY)
	LockingClauses []*LockingClauseQ   // FOR UPDATE/SHARE clauses
	IsReturn       bool                // a SQL routine's RETURN statement
	DML            *DMLQ               // set for a statement that changes data
	Notify         *nodes.NotifyStmt   // a rule action that is a NOTIFY
}

// TargetEntry represents a column in the SELECT list.
//
// pg: src/include/nodes/primnodes.h — TargetEntry
type TargetEntry struct {
	Expr            AnalyzedExpr
	ResNo           int16  // position (1-based)
	ResName         string // output column name
	ResJunk         bool   // hidden (ORDER BY helper)
	ResOrigTbl      uint32 // source table OID (for provenance)
	ResOrigCol      int16  // source column number
	ResSortGroupRef uint32 // nonzero if referenced by GROUP BY/ORDER BY
}

// SortGroupClause identifies an output column for ORDER BY / GROUP BY.
//
// pg: src/include/nodes/parsenodes.h — SortGroupClause
type SortGroupClause struct {
	TLESortGroupRef uint32 // the TargetEntry's ResSortGroupRef
	SortOrder              // for ORDER BY
}

// SortOrder is the order of one ORDER BY item.
type SortOrder struct {
	Descending bool
	NullsFirst bool
	// UsingOp is the operator of ORDER BY ... USING when it is not the type's
	// own < or >; Descending is then whether it sorts like >.
	UsingOp uint32
}

// AnalyzedExpr is the interface for post-analysis expression nodes.
//
// pg: src/include/nodes/primnodes.h — Expr (base node)
// pg: src/backend/nodes/nodeFuncs.c — exprType, exprTypmod, exprCollation
type AnalyzedExpr interface {
	exprType() uint32
	exprTypMod() int32
	exprCollation() uint32
}

// VarExpr represents a resolved column reference.
//
// pg: src/include/nodes/primnodes.h — Var
type VarExpr struct {
	RangeIdx  int    // index into Query.RangeTable (0-based)
	AttNum    int16  // column number (1-based)
	TypeOID   uint32 // result type
	TypeMod   int32  // type modifier
	Collation uint32 // collation OID
	LevelsUp  int    // 0 = current query, 1 = parent, etc. (for correlated subqueries)
}

func (v *VarExpr) exprType() uint32      { return v.TypeOID }
func (v *VarExpr) exprTypMod() int32     { return v.TypeMod }
func (v *VarExpr) exprCollation() uint32 { return v.Collation }

// ConstExpr represents a typed constant.
//
// pg: src/include/nodes/primnodes.h — Const
type ConstExpr struct {
	TypeOID   uint32
	TypeMod   int32
	Collation uint32 // collation OID
	IsNull    bool
	Value     string // textual representation
	// RelOID is the relation, sequence or index a regclass names, 0 when the
	// catalog holds none.
	RelOID uint32
	// SearchObjectOID is the text search configuration a regconfig names,
	// or the dictionary a regdictionary does, 0 when the catalog holds none.
	SearchObjectOID uint32
}

func (c *ConstExpr) exprType() uint32      { return c.TypeOID }
func (c *ConstExpr) exprTypMod() int32     { return c.TypeMod }
func (c *ConstExpr) exprCollation() uint32 { return c.Collation }

// FuncCallExpr represents a resolved function call.
//
// pg: src/include/nodes/primnodes.h — FuncExpr
type FuncCallExpr struct {
	FuncOID      uint32
	FuncName     string // for deparse
	ResultType   uint32
	ResultTypMod int32
	Collation    uint32 // result collation
	Args         []AnalyzedExpr
	CoerceFormat byte // 0=normal func, 'e'=explicit cast, 'i'=implicit cast
	SQLSyntax    bool // written in SQL's own syntax, as EXTRACT(year FROM x)
	// FuncVariadic is set when the last argument is the variadic array:
	// written with VARIADIC, or gathered from the trailing arguments of a
	// call written without it (funcvariadic).
	FuncVariadic bool
}

func (f *FuncCallExpr) exprType() uint32      { return f.ResultType }
func (f *FuncCallExpr) exprTypMod() int32     { return f.ResultTypMod }
func (f *FuncCallExpr) exprCollation() uint32 { return f.Collation }

// AggExpr represents an aggregate function call.
//
// pg: src/include/nodes/primnodes.h — Aggref
type AggExpr struct {
	AggFuncOID  uint32
	AggName     string // for deparse
	ResultType  uint32
	Collation   uint32         // result collation
	Args        []AnalyzedExpr // the arguments in parentheses; for WITHIN GROUP, the direct arguments
	AggStar     bool           // count(*)
	AggDistinct bool
	// AggOrder is the ORDER BY inside the call, or for an ordered-set
	// aggregate the WITHIN GROUP ordering, whose expressions are then the
	// aggregated arguments.
	AggOrder       []*AggSortBy
	AggWithinGroup bool         // AggOrder came from WITHIN GROUP
	AggFilter      AnalyzedExpr // FILTER (WHERE ...), may be nil
	LevelsUp       int          // how many queries up the one that aggregates is
}

func (a *AggExpr) exprType() uint32      { return a.ResultType }
func (a *AggExpr) exprTypMod() int32     { return -1 }
func (a *AggExpr) exprCollation() uint32 { return a.Collation }

// AggSortBy is one ORDER BY item of an aggregate call.
//
// pg: src/include/nodes/primnodes.h — Aggref.aggorder (SortGroupClause over Aggref.args)
type AggSortBy struct {
	Expr AnalyzedExpr
	SortOrder
}

// SetOpColumnExpr is an output column of a set operation: column ResNo of
// both LArg and RArg, coerced to their common type. PostgreSQL represents it
// as a Var of the leftmost leaf query; the analyzed Query of a set operation
// has no range table entry for its leaves, so it uses this node instead.
//
// pg: src/backend/parser/analyze.c — transformSetOperationStmt (targetlist)
type SetOpColumnExpr struct {
	ResNo     int16 // 1-based position in the output of LArg and RArg
	TypeOID   uint32
	TypeMod   int32
	Collation uint32
}

func (s *SetOpColumnExpr) exprType() uint32      { return s.TypeOID }
func (s *SetOpColumnExpr) exprTypMod() int32     { return s.TypeMod }
func (s *SetOpColumnExpr) exprCollation() uint32 { return s.Collation }

// OpExpr represents a resolved operator expression.
//
// pg: src/include/nodes/primnodes.h — OpExpr
type OpExpr struct {
	OpOID      uint32
	OpName     string // for deparse
	ResultType uint32
	Collation  uint32       // result collation
	Left       AnalyzedExpr // nil for prefix
	Right      AnalyzedExpr
}

func (o *OpExpr) exprType() uint32      { return o.ResultType }
func (o *OpExpr) exprTypMod() int32     { return -1 }
func (o *OpExpr) exprCollation() uint32 { return o.Collation }

// RelabelExpr represents a binary-compatible type cast (no-op).
//
// pg: src/include/nodes/primnodes.h — RelabelType
type RelabelExpr struct {
	Arg        AnalyzedExpr
	ResultType uint32
	TypeMod    int32
	Collation  uint32 // result collation
	Format     byte   // 'e'=explicit, 'i'=implicit
}

func (r *RelabelExpr) exprType() uint32      { return r.ResultType }
func (r *RelabelExpr) exprTypMod() int32     { return r.TypeMod }
func (r *RelabelExpr) exprCollation() uint32 { return r.Collation }

// CoerceViaIOExpr represents a type cast via I/O conversion.
//
// pg: src/include/nodes/primnodes.h — CoerceViaIO
type CoerceViaIOExpr struct {
	Arg        AnalyzedExpr
	ResultType uint32
	Format     byte // 'e'=explicit, 'i'=implicit
}

func (c *CoerceViaIOExpr) exprType() uint32    { return c.ResultType }
func (c *CoerceViaIOExpr) exprTypMod() int32   { return -1 }
func (*CoerceViaIOExpr) exprCollation() uint32 { return 0 }

// CaseExprQ represents an analyzed CASE expression.
// Named CaseExprQ to avoid collision with the raw CaseExpr in pgparser nodes.
//
// pg: src/include/nodes/primnodes.h — CaseExpr
type CaseExprQ struct {
	Arg        AnalyzedExpr // nil for searched CASE
	When       []*CaseWhenQ
	Default    AnalyzedExpr // nil if no ELSE
	ResultType uint32
	Collation  uint32 // result collation
}

func (c *CaseExprQ) exprType() uint32      { return c.ResultType }
func (c *CaseExprQ) exprTypMod() int32     { return -1 }
func (c *CaseExprQ) exprCollation() uint32 { return c.Collation }

// CaseWhenQ represents a WHEN clause in a CASE expression.
//
// pg: src/include/nodes/primnodes.h — CaseWhen
type CaseWhenQ struct {
	Condition AnalyzedExpr
	Result    AnalyzedExpr

	// eq is the comparison a simple CASE makes of its operand with
	// Condition, as transformCaseExpr resolves it: the = and the operands
	// coerced to the types it takes. It is nil when it was not resolved.
	eq *OpExpr
}

// CoalesceExprQ represents an analyzed COALESCE expression.
//
// pg: src/include/nodes/primnodes.h — CoalesceExpr
type CoalesceExprQ struct {
	Args       []AnalyzedExpr
	ResultType uint32
	Collation  uint32 // result collation
}

func (c *CoalesceExprQ) exprType() uint32 { return c.ResultType }

// exprTypMod is the typmod every input agrees on, or -1.
//
// pg: src/backend/nodes/nodeFuncs.c — exprTypmod (CoalesceExpr)
func (c *CoalesceExprQ) exprTypMod() int32 {
	if len(c.Args) == 0 || c.Args[0].exprType() != c.ResultType {
		return -1
	}
	typmod := c.Args[0].exprTypMod()
	if typmod < 0 {
		return -1
	}
	for _, arg := range c.Args[1:] {
		if arg.exprType() != c.ResultType || arg.exprTypMod() != typmod {
			return -1
		}
	}
	return typmod
}
func (c *CoalesceExprQ) exprCollation() uint32 { return c.Collation }

// BoolExprQ represents an analyzed boolean expression (AND/OR/NOT).
//
// pg: src/include/nodes/primnodes.h — BoolExpr
type BoolExprQ struct {
	Op   BoolOpType
	Args []AnalyzedExpr
}

func (b *BoolExprQ) exprType() uint32      { return BOOLOID }
func (b *BoolExprQ) exprTypMod() int32     { return -1 }
func (b *BoolExprQ) exprCollation() uint32 { return 0 }

// NullTestExpr represents IS [NOT] NULL.
//
// pg: src/include/nodes/primnodes.h — NullTest
type NullTestExpr struct {
	Arg    AnalyzedExpr
	IsNull bool // true=IS NULL, false=IS NOT NULL
	// FromDistinct marks IS [NOT] DISTINCT FROM NULL, which asks of a row
	// whether it is null and not whether its fields are.
	FromDistinct bool
}

func (n *NullTestExpr) exprType() uint32      { return BOOLOID }
func (n *NullTestExpr) exprTypMod() int32     { return -1 }
func (n *NullTestExpr) exprCollation() uint32 { return 0 }

// SubLinkExpr represents a subquery expression (scalar or EXISTS).
//
// pg: src/include/nodes/primnodes.h — SubLink
type SubLinkExpr struct {
	SubLinkType SubLinkType
	TestExpr    AnalyzedExpr // what the subquery's rows are compared with, a RowExprQ for a row; nil for EXISTS, scalar and ARRAY
	OpName      string       // the operator they are compared by
	OpOIDs      []uint32     // it, for each column
	SubQuery    *Query
	ResultType  uint32
}

func (s *SubLinkExpr) exprType() uint32 { return s.ResultType }
func (s *SubLinkExpr) exprTypMod() int32 {
	if (s.SubLinkType == SubLinkExprType || s.SubLinkType == SubLinkArrayType) && s.SubQuery != nil {
		if te := nonJunkTargetEntry(s.SubQuery.TargetList, 1); te != nil {
			return te.Expr.exprTypMod()
		}
	}
	return -1
}
func (s *SubLinkExpr) exprCollation() uint32 {
	if (s.SubLinkType == SubLinkExprType || s.SubLinkType == SubLinkArrayType) && s.SubQuery != nil {
		if te := nonJunkTargetEntry(s.SubQuery.TargetList, 1); te != nil {
			return te.Expr.exprCollation()
		}
	}
	return 0
}

// SubLinkType identifies the kind of subquery.
type SubLinkType int

const (
	SubLinkExprType       SubLinkType = iota // scalar subquery
	SubLinkExistsType                        // EXISTS subquery
	SubLinkAnyType                           // ANY/IN subquery
	SubLinkAllType                           // ALL subquery
	SubLinkArrayType                         // ARRAY(subquery)
	SubLinkRowCompareType                    // row op (subquery)
)

// NullIfExprQ represents an analyzed NULLIF expression.
// Named NullIfExprQ to avoid collision with pgparser's NullIfExpr.
//
// pg: src/include/nodes/primnodes.h — NullIfExpr (derived from OpExpr)
type NullIfExprQ struct {
	OpOID      uint32
	Args       []AnalyzedExpr // exactly 2 args
	ResultType uint32
}

func (n *NullIfExprQ) exprType() uint32  { return n.ResultType }
func (n *NullIfExprQ) exprTypMod() int32 { return -1 }
func (n *NullIfExprQ) exprCollation() uint32 {
	if len(n.Args) > 0 {
		return n.Args[0].exprCollation()
	}
	return 0
}

// MinMaxExprQ represents GREATEST/LEAST.
//
// pg: src/include/nodes/primnodes.h — MinMaxExpr
type MinMaxExprQ struct {
	Op         MinMaxOp // IS_GREATEST or IS_LEAST
	Args       []AnalyzedExpr
	ResultType uint32
	Collation  uint32 // result collation
}

func (m *MinMaxExprQ) exprType() uint32      { return m.ResultType }
func (m *MinMaxExprQ) exprTypMod() int32     { return -1 }
func (m *MinMaxExprQ) exprCollation() uint32 { return m.Collation }

// MinMaxOp identifies GREATEST vs LEAST.
type MinMaxOp int

const (
	MinMaxGreatest MinMaxOp = iota
	MinMaxLeast
)

// BooleanTestExpr represents IS [NOT] TRUE/FALSE/UNKNOWN.
//
// pg: src/include/nodes/primnodes.h — BooleanTest
type BooleanTestExpr struct {
	Arg      AnalyzedExpr
	TestType BoolTestType
}

func (b *BooleanTestExpr) exprType() uint32      { return BOOLOID }
func (b *BooleanTestExpr) exprTypMod() int32     { return -1 }
func (b *BooleanTestExpr) exprCollation() uint32 { return 0 }

// BoolTestType identifies the kind of boolean test.
type BoolTestType int

const (
	BoolIsTrue BoolTestType = iota
	BoolIsNotTrue
	BoolIsFalse
	BoolIsNotFalse
	BoolIsUnknown
	BoolIsNotUnknown
)

// SQLValueFuncExpr represents CURRENT_DATE, CURRENT_TIMESTAMP, etc.
//
// pg: src/include/nodes/primnodes.h — SQLValueFunction
type SQLValueFuncExpr struct {
	Op      SVFOp
	TypeOID uint32
	TypeMod int32
}

func (s *SQLValueFuncExpr) exprType() uint32  { return s.TypeOID }
func (s *SQLValueFuncExpr) exprTypMod() int32 { return s.TypeMod }
func (s *SQLValueFuncExpr) exprCollation() uint32 {
	// String-typed SVFs (CURRENT_USER etc.) have default collation.
	switch s.TypeOID {
	case NAMEOID, TEXTOID:
		return DEFAULT_COLLATION_OID
	}
	return 0
}

// SVFOp identifies which SQL-standard function this is.
type SVFOp int

const (
	SVFCurrentDate SVFOp = iota
	SVFCurrentTime
	SVFCurrentTimeN
	SVFCurrentTimestamp
	SVFCurrentTimestampN
	SVFLocaltime
	SVFLocaltimeN
	SVFLocaltimestamp
	SVFLocaltimestampN
	SVFCurrentRole
	SVFCurrentUser
	SVFUser
	SVFSessionUser
	SVFCurrentCatalog
	SVFCurrentSchema
)

// DistinctExprQ represents IS [NOT] DISTINCT FROM.
// In PG, DistinctExpr is derived from OpExpr; the deparser checks the node tag.
//
// pg: src/include/nodes/primnodes.h — DistinctExpr
type DistinctExprQ struct {
	OpOID      uint32
	OpName     string
	ResultType uint32
	Left       AnalyzedExpr
	Right      AnalyzedExpr
}

func (d *DistinctExprQ) exprType() uint32      { return d.ResultType }
func (d *DistinctExprQ) exprTypMod() int32     { return -1 }
func (d *DistinctExprQ) exprCollation() uint32 { return 0 }

// ScalarArrayOpExpr represents op ANY/ALL (array).
// Used for IN-list expansion: x IN (a,b,c) → x = ANY(ARRAY[a,b,c]).
//
// pg: src/include/nodes/primnodes.h — ScalarArrayOpExpr
type ScalarArrayOpExpr struct {
	OpOID  uint32
	OpName string
	UseOr  bool         // true for ANY (=IN), false for ALL
	Left   AnalyzedExpr // scalar argument
	Right  AnalyzedExpr // array expression (matches PG args[1])
}

func (s *ScalarArrayOpExpr) exprType() uint32      { return BOOLOID }
func (s *ScalarArrayOpExpr) exprTypMod() int32     { return -1 }
func (s *ScalarArrayOpExpr) exprCollation() uint32 { return 0 }

// ArrayExprQ represents an ARRAY[...] constructor.
//
// pg: src/include/nodes/primnodes.h — ArrayExpr
type ArrayExprQ struct {
	ElementType uint32 // element type OID
	ArrayType   uint32 // array type OID
	Elements    []AnalyzedExpr
}

func (a *ArrayExprQ) exprType() uint32 { return a.ArrayType }

// exprTypMod is the type modifier all the elements have, or -1.
//
// pg: src/backend/nodes/nodeFuncs.c — exprTypmod (T_ArrayExpr)
func (a *ArrayExprQ) exprTypMod() int32 {
	if len(a.Elements) == 0 {
		return -1
	}
	typmod := a.Elements[0].exprTypMod()
	if typmod < 0 {
		return -1
	}
	common := a.ElementType
	if a.Elements[0].exprType() == a.ArrayType {
		common = a.ArrayType // an array of arrays
	} else if a.Elements[0].exprType() != common {
		return -1
	}
	for _, e := range a.Elements[1:] {
		if e.exprType() != common || e.exprTypMod() != typmod {
			return -1
		}
	}
	return typmod
}
func (a *ArrayExprQ) exprCollation() uint32 {
	// Array collation is derived from element collation.
	if len(a.Elements) > 0 {
		return a.Elements[0].exprCollation()
	}
	return 0
}

// RowExprQ represents a ROW(...) or (...) expression.
//
// pg: src/include/nodes/primnodes.h — RowExpr
type RowExprQ struct {
	Args       []AnalyzedExpr
	ResultType uint32 // RECORDOID, or the composite type it is cast to
	CastFormat byte   // of a cast one: 'e' when the query writes the cast, 'i' when not
}

func (r *RowExprQ) exprType() uint32      { return r.ResultType }
func (r *RowExprQ) exprTypMod() int32     { return -1 }
func (r *RowExprQ) exprCollation() uint32 { return 0 }

// CollateExprQ represents an expr COLLATE "name" expression.
//
// pg: src/include/nodes/primnodes.h — CollateExpr
type CollateExprQ struct {
	Arg      AnalyzedExpr
	CollOID  uint32 // collation OID (0 if not resolved)
	CollName string // collation name for deparse
}

func (c *CollateExprQ) exprType() uint32      { return c.Arg.exprType() }
func (c *CollateExprQ) exprTypMod() int32     { return c.Arg.exprTypMod() }
func (c *CollateExprQ) exprCollation() uint32 { return c.CollOID }

// CoerceToDomainValueExpr represents a reference to the VALUE keyword in
// domain CHECK constraints. PG creates this node in domainAddCheckConstraint()
// via a parser hook that replaces "value" ColumnRef nodes.
//
// pg: src/include/nodes/primnodes.h — CoerceToDomainValue
type CoerceToDomainValueExpr struct {
	TypeOID   uint32
	TypeMod   int32
	Collation uint32
}

func (c *CoerceToDomainValueExpr) exprType() uint32      { return c.TypeOID }
func (c *CoerceToDomainValueExpr) exprTypMod() int32     { return c.TypeMod }
func (c *CoerceToDomainValueExpr) exprCollation() uint32 { return c.Collation }

// FieldSelectExprQ represents a composite.field selection.
//
// pg: src/include/nodes/primnodes.h — FieldSelect
type FieldSelectExprQ struct {
	Arg        AnalyzedExpr
	FieldNum   int16  // attribute number (1-based)
	FieldName  string // for deparse
	ResultType uint32
	TypeMod    int32
	Collation  uint32 // result collation
}

func (f *FieldSelectExprQ) exprType() uint32      { return f.ResultType }
func (f *FieldSelectExprQ) exprTypMod() int32     { return f.TypeMod }
func (f *FieldSelectExprQ) exprCollation() uint32 { return f.Collation }

// WindowFuncExpr represents a window function call.
//
// pg: src/include/nodes/primnodes.h — WindowFunc
type WindowFuncExpr struct {
	FuncOID    uint32
	FuncName   string
	ResultType uint32
	Collation  uint32 // result collation
	Args       []AnalyzedExpr
	AggStar    bool         // e.g. count(*)
	AggFilter  AnalyzedExpr // FILTER (WHERE ...), may be nil
	WinRef     uint32       // index into Query.WindowClause
}

func (w *WindowFuncExpr) exprType() uint32      { return w.ResultType }
func (w *WindowFuncExpr) exprTypMod() int32     { return -1 }
func (w *WindowFuncExpr) exprCollation() uint32 { return w.Collation }

// WindowClauseQ represents an analyzed WINDOW clause entry.
//
// pg: src/include/nodes/parsenodes.h — WindowClause
type WindowClauseQ struct {
	Name         string             // window name (empty if inline OVER)
	RefName      string             // the window it copies, whose partitioning is its own
	PartitionBy  []*SortGroupClause // PARTITION BY
	OrderBy      []*SortGroupClause // ORDER BY
	CopiedOrder  bool               // OrderBy is RefName's
	FrameOptions int                // bitmask
	StartOffset  AnalyzedExpr       // frame start expression
	EndOffset    AnalyzedExpr       // frame end expression
}

// CommonTableExprQ represents an analyzed CTE.
//
// pg: src/include/nodes/parsenodes.h — CommonTableExpr
type CommonTableExprQ struct {
	Name         string
	Aliases      []string // explicit column aliases
	Query        *Query
	Recursive    bool
	Materialized int // 0=default, 1=materialized, 2=not materialized
	Search       *CTESearchQ
	Cycle        *CTECycleQ

	// analyzing is set while a WITH RECURSIVE item is being analyzed. Query
	// is then its non-recursive term, or nil before that is analyzed.
	analyzing bool
}

// CTESearchQ is a recursive CTE's SEARCH clause.
//
// pg: src/include/nodes/parsenodes.h — CTESearchClause
type CTESearchQ struct {
	BreadthFirst bool
	Columns      []string
	SeqColumn    string
}

// CTECycleQ is a recursive CTE's CYCLE clause.
//
// pg: src/include/nodes/parsenodes.h — CTECycleClause
type CTECycleQ struct {
	Columns                []string
	MarkColumn, PathColumn string
	MarkValue, MarkDefault AnalyzedExpr
}

// addedColumns returns the columns SEARCH and CYCLE add after the query's own,
// each with an expression of its type.
//
// pg: src/backend/parser/parse_relation.c — addRangeTableEntryForCTE
func (cte *CommonTableExprQ) addedColumns() []*TargetEntry {
	var out []*TargetEntry
	add := func(name string, typ uint32) {
		out = append(out, &TargetEntry{ResName: name, Expr: &ConstExpr{TypeOID: typ, TypeMod: -1, IsNull: true}})
	}
	if s := cte.Search; s != nil {
		typ := uint32(RECORDARRAYOID)
		if s.BreadthFirst {
			typ = RECORDOID
		}
		add(s.SeqColumn, typ)
	}
	if c := cte.Cycle; c != nil {
		out = append(out, &TargetEntry{ResName: c.MarkColumn, Expr: c.MarkValue})
		add(c.PathColumn, RECORDARRAYOID)
	}
	return out
}

// AddedColumn returns, for a column of a reference to the CTE that its SEARCH
// or CYCLE clause adds after its query's own, the query's output columns
// (1-based) whose values it holds: the search columns for the sequence
// column, the cycle columns for the path, and none for the cycle mark. ok is
// false for a column of the query itself.
func (cte *CommonTableExprQ) AddedColumn(attNum int) (sources []int, ok bool) {
	output := nonJunkTargetEntries(cte.Query.TargetList)
	n := attNum - len(output)
	if n <= 0 {
		return nil, false
	}
	var names []string
	if cte.Search != nil {
		if n == 1 {
			names = cte.Search.Columns
		}
		n--
	}
	if cte.Cycle != nil && n == 2 {
		names = cte.Cycle.Columns
	}
	for i, te := range output {
		name := te.ResName
		if i < len(cte.Aliases) {
			name = cte.Aliases[i]
		}
		for _, want := range names {
			if name == want {
				sources = append(sources, i+1)
			}
		}
	}
	return sources, true
}

// GroupingSetQ represents GROUPING SETS / CUBE / ROLLUP.
//
// pg: src/include/nodes/parsenodes.h — GroupingSet
type GroupingSetQ struct {
	Kind    GroupingSetKind
	Content []*SortGroupClause // a plain item's expressions; none for ()
	Sets    []*GroupingSetQ    // the items of any other kind
}

// GroupingSetKind identifies the type of grouping set.
type GroupingSetKind int

const (
	GroupingSetSimple GroupingSetKind = iota // plain GROUP BY column
	GroupingSetRollup                        // ROLLUP(...)
	GroupingSetCube                          // CUBE(...)
	GroupingSetSets                          // GROUPING SETS((...), (...))
)

// --- Range Table and Join Tree types ---

// RTEKind identifies the kind of range table entry.
type RTEKind int

const (
	RTERelation  RTEKind = iota // plain table
	RTESubquery                 // subquery in FROM
	RTEJoin                     // join result
	RTECTE                      // CTE reference
	RTEFunction                 // function in FROM clause
	RTETableFunc                // table function in FROM clause (e.g. XMLTABLE)
	RTEValues                   // VALUES list
)

// RangeTableEntry represents an entry in the query's range table.
//
// pg: src/include/nodes/parsenodes.h — RangeTblEntry
type RangeTableEntry struct {
	Kind          RTEKind
	RelOID        uint32   // for RTERelation
	RelName       string   // original table name
	SchemaName    string   // schema name (for deparse)
	Only          bool     // for RTERelation: FROM ONLY
	Alias         string   // user-provided alias (empty = none)
	ERef          string   // effective reference name for deparse
	ColNames      []string // column names visible from this RTE
	ColTypes      []uint32 // column type OIDs
	ColTypMods    []int32  // column type modifiers
	ColCollations []uint32 // column collation OIDs
	Subquery      *Query   // for RTESubquery
	JoinType      JoinType // for RTEJoin
	// JoinAliasVars is, for RTEJoin, the expression each output column
	// stands for: a Var of an input when the column equals one, or
	// COALESCE(left, right) for a column a FULL JOIN USING merges. A
	// reference to a column that equals an input Var is analyzed as that
	// Var, so only those COALESCE columns are read through the join entry.
	JoinAliasVars []AnalyzedExpr
	// JoinUsingAlias is, for RTEJoin, the name JOIN ... USING (...) AS name
	// gives the merged columns, the first joinMergedCols of ColNames. A
	// reference qualified by it reaches those columns and no others.
	JoinUsingAlias string
	joinMergedCols int
	Lateral        bool                // LATERAL subquery or function
	CTEName        string              // for RTECTE: name of referenced CTE
	CTEIndex       int                 // for RTECTE: index into Query.CTEList
	cteLevelsUp    int                 // for RTECTE: how many query levels up the WITH holding it is, -1 when unknown
	selfReference  bool                // for RTECTE: a recursive query's reference to itself
	FuncExprs      []AnalyzedExpr      // for RTEFunction: function call expressions
	Ordinality     bool                // for RTEFunction: WITH ORDINALITY
	TableFunc      *TableFuncQ         // for RTETableFunc: XMLTABLE definition
	ValuesLists    [][]AnalyzedExpr    // for RTEValues: the rows
	Tablesample    *TablesampleClauseQ // for RTERelation: TABLESAMPLE clause
	// FuncColCounts holds, for RTEFunction, how many of ColNames each of
	// FuncExprs produces, in order; an ORDINALITY column follows them all.
	// It is nil when UnknownColumns is set.
	FuncColCounts []int
	// drops is how many columns the relation had lost when the query was
	// analyzed (Relation.droppedAttNums), whose column numbers are of then.
	drops int
	// qualifiedOnly marks a relation whose columns only a qualified name
	// reaches: a rule's OLD and NEW, and RETURNING's.
	qualifiedOnly bool
	// returningRow marks the changed row before or after the change in a
	// RETURNING list, which is no entry of PostgreSQL's range table.
	returningRow bool
	// hidden marks the relation a statement changes while its FROM or USING
	// items, which do not see it, are analyzed, and the left side of a FULL
	// or RIGHT join while its right side is.
	hidden bool
	// underHiddenJoin marks an entry below a join on the hidden left side of
	// a FULL or RIGHT join: an unqualified column reaches it only as the
	// join's column, so the join, not the entry, is what refuses it.
	underHiddenJoin bool
	// concealed marks an entry under a join with an alias, whose name the
	// alias hides once the join is complete.
	concealed bool
	// UnknownColumns marks an RTEFunction for a function the catalog does
	// not know, analyzed under AnalyzeOptions.OpaqueUnknownFunctions with
	// no column definition list. ColNames then holds only the columns the
	// query has named, its alias columns first, all of unknown type.
	UnknownColumns bool
	aliasColumns   int // how many of ColNames the FROM item's alias named
	// inferredCols marks, for UnknownColumns, the columns added only
	// because a reference named them, as opposed to an alias or USING.
	inferredCols []bool
	// funcColDefs holds, for RTEFunction, each function's column
	// definition list, or nil for a function without one.
	funcColDefs []*funcColDef
}

// refColumns reports whether name refers to the entry, and how many of its
// columns, from the first, a reference qualified by name reaches: every one
// by its reference name, or the merged columns by a join's USING alias.
//
// pg: src/backend/parser/parse_clause.c — transformFromClauseItem (join_using_alias)
func (rte *RangeTableEntry) refColumns(name string) (int, bool) {
	if rte.ERef == name {
		return len(rte.ColNames), true
	}
	if rte.Kind == RTEJoin && rte.JoinUsingAlias != "" && rte.JoinUsingAlias == name {
		return rte.joinMergedCols, true
	}
	return 0, false
}

// inferredColumn reports whether column attNum of an UnknownColumns entry
// exists only because a reference named it.
func (rte *RangeTableEntry) inferredColumn(attNum int16) bool {
	i := int(attNum) - 1
	return rte.UnknownColumns && i >= 0 && i < len(rte.inferredCols) && rte.inferredCols[i]
}

// funcColDef is the column definition list a function in FROM was given.
//
// pg: src/include/nodes/parsenodes.h — RangeTblFunction (funccolnames, funccoltypes, funccoltypmods)
type funcColDef struct {
	names      []string
	types      []uint32
	typmods    []int32
	collations []uint32
	collNames  [][]string // the COLLATE clause's name, schema first when qualified; nil without one
}

// TableFuncNamespaceQ represents a namespace entry in XMLTABLE XMLNAMESPACES.
type TableFuncNamespaceQ struct {
	Name string       // alias name (empty for DEFAULT)
	Expr AnalyzedExpr // namespace URI expression
}

// TableFuncColQ represents a column definition in XMLTABLE COLUMNS.
type TableFuncColQ struct {
	Name          string
	TypeOID       uint32
	TypeMod       int32
	ForOrdinality bool
	IsNotNull     bool
	ColExpr       AnalyzedExpr // PATH expression (nil if omitted)
	DefaultExpr   AnalyzedExpr // DEFAULT expression (nil if omitted)
}

// TableFuncQ represents an analyzed XMLTABLE(...) FROM clause item.
//
// pg: src/include/nodes/primnodes.h — TableFunc
type TableFuncQ struct {
	DocExpr    AnalyzedExpr // the document; for JSON_TABLE a JsonExprQ with its path and PASSING
	RowExpr    AnalyzedExpr // XMLTABLE's row path
	Namespaces []TableFuncNamespaceQ
	Columns    []TableFuncColQ
	Json       *JsonTableLevelQ // set for JSON_TABLE: how its columns nest
}

// JsonTableLevelQ is one COLUMNS list of a JSON_TABLE.
type JsonTableLevelQ struct {
	Path     string // a NESTED PATH's; the outermost is DocExpr's
	PathName string
	Columns  []int // indexes into TableFuncQ.Columns
	Nested   []*JsonTableLevelQ
}

// TablesampleClauseQ represents a TABLESAMPLE clause on a relation.
//
// pg: src/include/nodes/parsenodes.h — TableSampleClause
type TablesampleClauseQ struct {
	Method     string         // sampling method name (e.g. "bernoulli", "system")
	Args       []AnalyzedExpr // arguments for sampling method
	Repeatable AnalyzedExpr   // REPEATABLE expression (nil if none)
}

// JoinTree represents the FROM clause structure.
//
// pg: src/include/nodes/primnodes.h — FromExpr
type JoinTree struct {
	FromList []JoinNode   // top-level FROM items
	Quals    AnalyzedExpr // WHERE condition (may be nil)
}

// JoinNode is the interface for FROM clause items.
type JoinNode interface {
	joinNodeTag()
}

// RangeTableRef references a range table entry.
//
// pg: src/include/nodes/primnodes.h — RangeTblRef
type RangeTableRef struct {
	RTIndex int // index into RangeTable (0-based)
}

func (r *RangeTableRef) joinNodeTag() {}

// JoinExprNode represents a JOIN expression in the FROM clause.
//
// pg: src/include/nodes/primnodes.h — JoinExpr
type JoinExprNode struct {
	JoinType    JoinType
	Left        JoinNode
	Right       JoinNode
	Quals       AnalyzedExpr // ON condition, or the equalities of the USING columns
	UsingClause []string     // USING column names; for NATURAL, the names both inputs have
	RTIndex     int          // this join's RTE index
}

func (j *JoinExprNode) joinNodeTag() {}

// --- Utility functions moved from infer.go (used by production code) ---

// typeCollation returns the default collation OID for a type.
// (pgddl helper — PG uses typcollation from pg_type)
func (c *Catalog) typeCollation(oid uint32) uint32 {
	t := c.typeByOID[oid]
	if t == nil {
		return 0
	}
	if t.Collation != 0 {
		return t.Collation
	}
	// Array types inherit element type's collation.
	// pg: src/backend/catalog/pg_type.c — array types have typcollation=0
	//     but collation is derived from element type
	if t.Category == 'A' && t.Elem != 0 {
		if elem := c.typeByOID[t.Elem]; elem != nil {
			return elem.Collation
		}
	}
	return 0
}

// collationName returns a human-readable name for a collation OID,
// used in error messages for checkViewColumns.
// (pgddl helper — PG uses get_collation_name)
func (c *Catalog) collationName(oid uint32) string {
	switch oid {
	case 100:
		return "default"
	case 950:
		return "C"
	case 951:
		return "POSIX"
	case 0:
		return ""
	default:
		if c != nil {
			for _, sc := range c.schemas {
				if sc == nil {
					continue
				}
				for _, uc := range sc.Collations {
					if uc != nil && uc.OID == oid {
						return uc.Name
					}
				}
			}
		}
		return fmt.Sprintf("collation(%d)", oid)
	}
}

// builtinCollationOID returns the OID of a collation whose OID is fixed in
// every PostgreSQL database, or 0 for any other name, whose OID the catalog
// does not know.
//
// pg: src/include/catalog/pg_collation.dat
func builtinCollationOID(name string) uint32 {
	switch name {
	case "default":
		return DEFAULT_COLLATION_OID
	case "C":
		return C_COLLATION_OID
	case "POSIX":
		return 951
	}
	return 0
}

// typeName returns the human-readable name for a type OID.
func (c *Catalog) typeName(oid uint32) string {
	if t := c.typeByOID[oid]; t != nil {
		return t.TypeName
	}
	return fmt.Sprintf("oid(%d)", oid)
}

// resolveReturnType resolves a polymorphic return type from the actual
// argument types, as enforce_generic_type_consistency does once the call has
// matched: each family (anyelement, anyarray, anyrange, anymultirange, and
// their anycompatible counterparts) settles one type from whichever of its
// arguments are known, so lower(daterange) returns date and
// range_merge(datemultirange) daterange.
//
// A variadic call written without VARIADIC passes its trailing arguments
// one by one (expandedVariadic): each fills the variadic array's element
// type, anyelement for anyarray, as func_get_detail expands the declared
// types.
//
// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency
// pg: src/backend/parser/parse_func.c — func_get_detail
func (c *Catalog) resolveReturnType(proc *BuiltinProc, argTypes []uint32, expandedVariadic bool) uint32 {
	return c.resolvePolymorphicType(proc, argTypes, expandedVariadic, proc.RetType)
}

// resolvePolymorphicType is resolveReturnType for any type of proc's
// polymorphic families, such as the element type of its variadic array.
func (c *Catalog) resolvePolymorphicType(proc *BuiltinProc, argTypes []uint32, expandedVariadic bool, retType uint32) uint32 {
	if !isPolymorphic(retType) {
		return retType
	}

	declared := proc.ArgTypes
	if n := int(proc.NArgs); expandedVariadic && proc.Variadic != 0 && n > 0 && n <= len(proc.ArgTypes) && len(argTypes) >= n {
		var elemParam uint32
		switch vt := proc.ArgTypes[n-1]; vt {
		case ANYARRAYOID:
			elemParam = ANYELEMENTOID
		case ANYCOMPATIBLEARRAYOID:
			elemParam = ANYCOMPATIBLEOID
		case ANYOID:
			elemParam = ANYOID
		default:
			// A declared array type: its element is no polymorphic
			// parameter.
			if t := c.typeByOID[vt]; t != nil {
				elemParam = t.Elem
			}
		}
		declared = make([]uint32, len(argTypes))
		copy(declared, proc.ArgTypes[:n-1])
		for i := n - 1; i < len(argTypes); i++ {
			declared[i] = elemParam
		}
	}

	var elem, array, rng, mrng, anyType uint32
	var compat []uint32
	var compatArray, compatRange, compatMrng uint32
	for i, paramOID := range declared {
		if i >= len(argTypes) {
			// The remaining parameters take their defaults.
			break
		}
		actual := argTypes[i]
		if actual == UNKNOWNOID || actual == 0 {
			continue
		}
		switch paramOID {
		case ANYOID:
			if anyType == 0 {
				anyType = actual
			}
		case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID:
			if elem == 0 {
				elem = actual
			}
		case ANYARRAYOID:
			if array == 0 {
				array = c.getBaseType(actual)
			}
		case ANYRANGEOID:
			if rng == 0 {
				rng = c.getBaseType(actual)
			}
		case ANYMULTIRANGEOID:
			if mrng == 0 {
				mrng = c.getBaseType(actual)
			}
		case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID:
			compat = append(compat, actual)
		case ANYCOMPATIBLEARRAYOID:
			base := c.getBaseType(actual)
			if compatArray == 0 {
				compatArray = base
			}
			if c.typeIsArray(base) {
				compat = append(compat, c.typeByOID[base].Elem)
			}
		case ANYCOMPATIBLERANGEOID:
			base := c.getBaseType(actual)
			if compatRange == 0 {
				compatRange = base
			}
			if sub := c.rangeSubtype(base); sub != 0 {
				compat = append(compat, sub)
			}
		case ANYCOMPATIBLEMULTIRANGEOID:
			base := c.getBaseType(actual)
			if compatMrng == 0 {
				compatMrng = base
			}
			if sub := c.rangeSubtype(c.multirangeRange(base)); sub != 0 {
				compat = append(compat, sub)
			}
		}
	}

	// The element type follows from a known array, range or multirange.
	if mrng != 0 && rng == 0 {
		rng = c.multirangeRange(mrng)
	}
	if elem == 0 && array != 0 && c.typeIsArray(array) {
		elem = c.typeByOID[array].Elem
	}
	if elem == 0 && rng != 0 {
		elem = c.rangeSubtype(rng)
	}

	var resolved uint32
	switch retType {
	case ANYOID:
		resolved = anyType
	case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID:
		resolved = elem
	case ANYARRAYOID:
		resolved = array
		if resolved == 0 && elem != 0 {
			resolved = c.arrayTypeOf(elem)
		}
	case ANYRANGEOID:
		resolved = rng
	case ANYMULTIRANGEOID:
		resolved = mrng
		if resolved == 0 && rng != 0 {
			resolved = c.rangeMultirange(rng)
		}
	case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID, ANYCOMPATIBLEARRAYOID,
		ANYCOMPATIBLERANGEOID, ANYCOMPATIBLEMULTIRANGEOID:
		var common uint32
		switch {
		case compatRange != 0:
			// A range cannot be coerced, so its subtype is the common type.
			common = c.rangeSubtype(compatRange)
		case compatMrng != 0:
			common = c.rangeSubtype(c.multirangeRange(compatMrng))
		case len(compat) > 0:
			common, _ = c.selectCommonTypeCore(compat, "")
			if common == 0 {
				common = compat[0]
			}
		}
		switch retType {
		case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID:
			resolved = common
		case ANYCOMPATIBLEARRAYOID:
			if common != 0 {
				resolved = c.arrayTypeOf(common)
			}
			if resolved == 0 {
				resolved = compatArray
			}
		case ANYCOMPATIBLERANGEOID:
			resolved = compatRange
			if resolved == 0 && compatMrng != 0 {
				resolved = c.multirangeRange(compatMrng)
			}
		case ANYCOMPATIBLEMULTIRANGEOID:
			resolved = compatMrng
			if resolved == 0 && compatRange != 0 {
				resolved = c.rangeMultirange(compatRange)
			}
		}
	}
	if resolved != 0 {
		return resolved
	}
	// Fallback: no argument settled the type (all unknown literals).
	return TEXTOID
}

// arrayTypeOf returns the array type of a type, or 0.
//
// pg: src/backend/utils/cache/lsyscache.c — get_array_type
func (c *Catalog) arrayTypeOf(typeOID uint32) uint32 {
	if t := c.typeByOID[typeOID]; t != nil {
		return t.Array
	}
	return 0
}

// SubscriptingRefExpr is a container with the subscripts that follow it:
// arr[1], matrix[1][2], arr[1:3].
//
// pg: src/include/nodes/primnodes.h — SubscriptingRef
type SubscriptingRefExpr struct {
	ContainerExpr AnalyzedExpr
	Subscripts    []SubscriptQ
	ResultType    uint32
}

// SubscriptQ is a subscript, its Upper, or a slice, whose open bounds are nil.
// When one of a reference is a slice, all are.
type SubscriptQ struct {
	IsSlice      bool
	Lower, Upper AnalyzedExpr
}

func (s *SubscriptingRefExpr) exprType() uint32  { return s.ResultType }
func (s *SubscriptingRefExpr) exprTypMod() int32 { return -1 }
func (s *SubscriptingRefExpr) exprCollation() uint32 {
	if s.ContainerExpr != nil {
		return s.ContainerExpr.exprCollation()
	}
	return 0
}

// NamedArgExprQ represents a named argument in a function call (arg_name => value).
//
// pg: src/include/nodes/primnodes.h — NamedArgExpr
type NamedArgExprQ struct {
	Name   string       // argument name
	Arg    AnalyzedExpr // the argument expression
	ArgNum int          // argument number in positional notation
}

func (n *NamedArgExprQ) exprType() uint32      { return n.Arg.exprType() }
func (n *NamedArgExprQ) exprTypMod() int32     { return n.Arg.exprTypMod() }
func (n *NamedArgExprQ) exprCollation() uint32 { return n.Arg.exprCollation() }

// RowCompareExprQ represents a row comparison like (a,b) < (c,d).
//
// pg: src/include/nodes/primnodes.h — RowCompareExpr
type RowCompareExprQ struct {
	RCType int            // comparison type: 1=<, 2=<=, 3=>=, 4=>, 5==, 6=<>
	LArgs  []AnalyzedExpr // left-side expressions
	RArgs  []AnalyzedExpr // right-side expressions
	OpNos  []uint32       // operator OIDs per column
}

func (r *RowCompareExprQ) exprType() uint32      { return BOOLOID }
func (r *RowCompareExprQ) exprTypMod() int32     { return -1 }
func (r *RowCompareExprQ) exprCollation() uint32 { return 0 }

// RowCompare type constants matching PG's RowCompareType.
const (
	RowCompareLT int = 1 // <
	RowCompareLE int = 2 // <=
	RowCompareEQ int = 3 // =
	RowCompareGE int = 4 // >=
	RowCompareGT int = 5 // >
	RowCompareNE int = 6 // <>
)

// ParamExpr represents a $N parameter placeholder.
//
// pg: src/include/nodes/primnodes.h — Param
type ParamExpr struct {
	ParamNum  int
	ParamType uint32
}

func (p *ParamExpr) exprType() uint32      { return p.ParamType }
func (p *ParamExpr) exprTypMod() int32     { return -1 }
func (p *ParamExpr) exprCollation() uint32 { return 0 }

// GroupingFuncExpr represents a GROUPING(col1, col2, ...) expression.
//
// pg: src/include/nodes/primnodes.h — GroupingFunc
type GroupingFuncExpr struct {
	Args []AnalyzedExpr // arguments (column references)
	Refs []int          // ressortgrouprefs of arguments
	// LevelsUp is how many queries up the one that groups is.
	LevelsUp int
}

func (g *GroupingFuncExpr) exprType() uint32      { return INT4OID }
func (g *GroupingFuncExpr) exprTypMod() int32     { return -1 }
func (g *GroupingFuncExpr) exprCollation() uint32 { return 0 }

// XmlExprOp identifies the type of XML expression.
const (
	XmlOpConcat    = 0 // XMLCONCAT(args)
	XmlOpElement   = 1 // XMLELEMENT(name, args)
	XmlOpForest    = 2 // XMLFOREST(args)
	XmlOpParse     = 3 // XMLPARSE(DOCUMENT|CONTENT expr)
	XmlOpPI        = 4 // XMLPI(name [, args])
	XmlOpRoot      = 5 // XMLROOT(xml, version, standalone)
	XmlOpSerialize = 6 // XMLSERIALIZE(DOCUMENT|CONTENT expr AS type)
	XmlOpDocument  = 7 // expr IS DOCUMENT
)

// XmlOptionType identifies DOCUMENT vs CONTENT.
const (
	XmlOptionDocument = 1
	XmlOptionContent  = 2
)

// XmlExprQ represents various SQL/XML functions.
//
// pg: src/include/nodes/primnodes.h — XmlExpr
type XmlExprQ struct {
	Op        int            // XmlOp* constant
	Name      string         // name in xml(NAME foo ...) syntaxes
	NamedArgs []AnalyzedExpr // non-XML expressions for xml_attributes
	ArgNames  []string       // parallel list of attribute names
	Args      []AnalyzedExpr // list of expressions
	Xmloption int            // DOCUMENT or CONTENT
	TypeOID   uint32         // result type
	TypeMod   int32          // result type modifier
	Indent    bool           // XMLSERIALIZE ... INDENT
}

func (x *XmlExprQ) exprType() uint32      { return x.TypeOID }
func (x *XmlExprQ) exprTypMod() int32     { return x.TypeMod }
func (x *XmlExprQ) exprCollation() uint32 { return 0 }

// --- JSON Expression Types (PG16+) ---

// JsonConstructorType identifies the kind of JSON constructor.
type JsonConstructorType int

const (
	JsonConstructorObject JsonConstructorType = iota
	JsonConstructorArray
	JsonConstructorArrayAgg
	JsonConstructorObjectAgg
	JsonConstructorScalar
	JsonConstructorParse
	JsonConstructorSerialize
)

// JsonConstructorExprQ represents JSON_OBJECT(...), JSON_ARRAY(...),
// JSON_ARRAY(subquery), JSON_ARRAYAGG(...), JSON_OBJECTAGG(...), etc.
//
// pg: src/include/nodes/primnodes.h — JsonConstructorExpr (PG16+)
type JsonConstructorExprQ struct {
	ConstructorType JsonConstructorType
	Args            []AnalyzedExpr
	AggOrder        []*AggSortBy // ORDER BY for JSON_ARRAYAGG
	AggFilter       AnalyzedExpr // FILTER (WHERE ...) for JSON_ARRAYAGG / JSON_OBJECTAGG
	HasOver         bool         // true when OVER clause is present
	WinRef          uint32       // index into Query.WindowClause when HasOver
	AbsentOnNull    bool         // ABSENT ON NULL
	UniqueKeys      bool         // WITH UNIQUE [KEYS]
	HasReturning    bool         // explicit RETURNING type clause
	ResultType      uint32
	ResultTypeMod   int32
	LevelsUp        int // for an aggregate, how many queries up the one that aggregates is
}

// isAgg reports whether j calls an aggregate, which with HasOver is called
// as a window function.
func (j *JsonConstructorExprQ) isAgg() bool {
	return j.ConstructorType == JsonConstructorArrayAgg || j.ConstructorType == JsonConstructorObjectAgg
}

func (j *JsonConstructorExprQ) exprType() uint32    { return j.ResultType }
func (j *JsonConstructorExprQ) exprTypMod() int32   { return j.ResultTypeMod }
func (*JsonConstructorExprQ) exprCollation() uint32 { return 0 }

// JsonExprOp identifies the kind of JSON function expression.
type JsonExprOpQ int

const (
	JsonExprExists JsonExprOpQ = iota
	JsonExprQuery
	JsonExprValue
	JsonExprTable // the document JSON_TABLE reads
)

// JsonExprQ represents JSON_VALUE(...), JSON_QUERY(...), JSON_EXISTS(...).
//
// pg: src/include/nodes/primnodes.h — JsonExpr (PG16+)
type JsonExprQ struct {
	Op           JsonExprOpQ
	Expr         AnalyzedExpr // context item; nil for a JSON_TABLE column
	Path         AnalyzedExpr
	Passing      []AnalyzedExpr
	PassingNames []string
	ResultType   uint32
	ResultTypMod int32
	Wrapper      int // matches nodes.JsonWrapper (JSW_*)
	Quotes       int // matches nodes.JsonQuotes (JS_QUOTES_*)
	OnEmpty      *JsonBehaviorQ
	OnError      *JsonBehaviorQ
}

// JsonBehaviorQ is what a SQL/JSON query function gives ON EMPTY or ON ERROR.
type JsonBehaviorQ struct {
	Type nodes.JsonBehaviorType
	Expr AnalyzedExpr // for DEFAULT
}

func (j *JsonExprQ) exprType() uint32    { return j.ResultType }
func (j *JsonExprQ) exprTypMod() int32   { return j.ResultTypMod }
func (*JsonExprQ) exprCollation() uint32 { return 0 }

// JsonIsPredicateExpr represents expr IS [NOT] JSON [OBJECT|ARRAY|SCALAR].
//
// pg: src/include/nodes/primnodes.h — JsonIsPredicate (PG16+)
type JsonIsPredicateExpr struct {
	Expr       AnalyzedExpr
	ItemType   int // 0=ANY, 1=OBJECT, 2=ARRAY, 3=SCALAR
	UniqueKeys bool
	IsNot      bool
}

func (j *JsonIsPredicateExpr) exprType() uint32      { return BOOLOID }
func (j *JsonIsPredicateExpr) exprTypMod() int32     { return -1 }
func (j *JsonIsPredicateExpr) exprCollation() uint32 { return 0 }

// JsonValueExprQ represents a JSON value expression with optional FORMAT clause.
//
// pg: src/include/nodes/primnodes.h — JsonValueExpr (PG16+)
type JsonValueExprQ struct {
	Expr       AnalyzedExpr
	Format     int // 0=default, 1=FORMAT JSON, 2=FORMAT JSONB (matches nodes.JsonFormatType)
	ResultType uint32
}

func (j *JsonValueExprQ) exprType() uint32      { return j.ResultType }
func (j *JsonValueExprQ) exprTypMod() int32     { return -1 }
func (j *JsonValueExprQ) exprCollation() uint32 { return 0 }

// --- FOR UPDATE/SHARE Locking ---

// LockClauseStrength identifies the lock strength.
type LockClauseStrength int

const (
	LockNone LockClauseStrength = iota
	LockForKeyShare
	LockForShare
	LockForNoKeyUpdate
	LockForUpdate
)

// LockWaitPolicy identifies the wait policy.
type LockWaitPolicy int

const (
	LockWaitBlock LockWaitPolicy = iota // default: wait for lock
	LockWaitSkip                        // SKIP LOCKED
	LockWaitError                       // NOWAIT
)

// LockingClauseQ represents a FOR UPDATE/SHARE clause.
//
// pg: src/include/nodes/parsenodes.h — LockingClause
type LockingClauseQ struct {
	Strength   LockClauseStrength
	WaitPolicy LockWaitPolicy
	RTIndex    int // the range table entry locked
}

// isPolymorphic returns true if the given OID is a polymorphic pseudo-type.
func isPolymorphic(oid uint32) bool {
	switch oid {
	case ANYOID, ANYELEMENTOID, ANYARRAYOID, ANYNONARRAYOID, ANYENUMOID,
		ANYRANGEOID, ANYMULTIRANGEOID, ANYCOMPATIBLEOID, ANYCOMPATIBLEARRAYOID,
		ANYCOMPATIBLENONARRAYOID, ANYCOMPATIBLERANGEOID, ANYCOMPATIBLEMULTIRANGEOID:
		return true
	}
	return false
}
