package ast

// Relation is an item of a FROM clause: *Table, *TableFunction, *Subquery,
// *Values, *Join, *Alias, *LateralView, *Pivot, *Unpivot, *BinBy,
// *GapFill or *MatchRecognize.
//
// The Input of the last six, and the Left of a Join, is nil where the clause
// follows a FROM clause or a pipe it is no part of.
type Relation interface {
	Node
	relation()
}

func (*Table) relation()          {}
func (*TableFunction) relation()  {}
func (*Subquery) relation()       {}
func (*Values) relation()         {}
func (*Join) relation()           {}
func (*Alias) relation()          {}
func (*LateralView) relation()    {}
func (*Pivot) relation()          {}
func (*Unpivot) relation()        {}
func (*BinBy) relation()          {}
func (*GapFill) relation()        {}
func (*MatchRecognize) relation() {}

// TableAlias names a relation, its columns, or both.
type TableAlias struct {
	Loc
	Name    string // empty in AS (a, b)
	Columns []string
}

// Table is a table, view, CTE or stream by name.
type Table struct {
	Loc
	Name  []string
	Alias *TableAlias
}

// TableFunction is a function that returns rows.
type TableFunction struct {
	Loc
	Name []string
	Args []Expr
	// Columns are those that COLUMNS of JSON_TABLE makes.
	Columns    []TypedName
	Ordinality bool // WITH ORDINALITY
	Alias      *TableAlias
}

// TypedName is a name with its type as written.
type TypedName struct {
	Name, Type string
}

// Subquery is a query in parentheses: a relation, or an expression that is its
// value, or its rows after EXISTS and IN.
type Subquery struct {
	Loc
	Query *Query
	Alias *TableAlias // of a relation
}

// Alias is (relation) AS alias.
type Alias struct {
	Loc
	Input Relation
	Alias *TableAlias
}

// JoinKind is a kind of join.
type JoinKind string

const (
	JoinInner JoinKind = "INNER"
	JoinCross JoinKind = "CROSS" // a comma, too
	JoinLeft  JoinKind = "LEFT"
	JoinRight JoinKind = "RIGHT"
	JoinFull  JoinKind = "FULL"
	JoinSemi  JoinKind = "SEMI"
	JoinAnti  JoinKind = "ANTI"
)

// Join is two relations side by side.
type Join struct {
	Loc
	Kind    JoinKind
	Natural bool
	Lateral bool // the right side sees the columns of the left
	Left    Relation
	Right   Relation
	On      Expr
	Using   []string
	Nearest Expr // the distance or similarity of NEAREST BY
}

// LateralView is LATERAL VIEW f(args) alias AS columns.
type LateralView struct {
	Loc
	Input    Relation
	Function []string
	Args     []Expr
	Alias    string
	Columns  []string // nil when the function names them
}

// Pivot is PIVOT(aggregates FOR columns IN (values)).
type Pivot struct {
	Loc
	Input      Relation
	Aggregates []*NamedExpr
	For        []*ColumnRef
	In         []*NamedExpr
}

// Unpivot is UNPIVOT(values FOR name IN (columns)).
type Unpivot struct {
	Loc
	Input  Relation
	Values []string // the columns that take the values
	Name   string   // the column that says where they come from
	In     []*UnpivotColumns
	Alias  *TableAlias
}

// UnpivotColumns are the columns that make one row of an Unpivot.
type UnpivotColumns struct {
	Loc
	Columns []*ColumnRef
	Alias   string
}

// BinBy is BIN BY, which splits each row into bins of a range.
type BinBy struct {
	Loc
	Input      Relation
	Start      *ColumnRef
	End        *ColumnRef
	Width      Expr
	Origin     Expr // nil without ALIGN TO
	Distribute []*ColumnRef
	// The names given to the columns it adds, empty for the defaults.
	BinStart, BinEnd, BinRatio string
	Alias                      *TableAlias
}

// GapFill is GAP FILL, which adds the rows that a series of bins lacks.
type GapFill struct {
	Loc
	Input       Relation
	PartitionBy []*ColumnRef
	OrderBy     *ColumnRef
	// Bins are the values that lay out the bins: their width, and those of ALIGN
	// TO, RANGE BETWEEN and MAX GAP.
	Bins []Expr
	Fill []*GapFillColumn
	// The columns it adds, empty without the clause.
	BinStart, IsGenerated string
	Alias                 *TableAlias
}

// GapFillColumn is a column of FILL in GAP FILL.
type GapFillColumn struct {
	Loc
	Column   *ColumnRef
	Constant Expr // that fills it, or nil
}

// MatchRecognize is MATCH_RECOGNIZE.
type MatchRecognize struct {
	Loc
	Input       Relation
	PartitionBy []*ColumnRef
	OrderBy     []*SortItem
	Measures    []*NamedExpr
	AllRows     bool // ALL ROWS PER MATCH
	Define      []*NamedExpr
	Alias       *TableAlias
}
