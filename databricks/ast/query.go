package ast

// Query is a query with its WITH clause and what orders and limits its rows.
type Query struct {
	Loc
	Recursive bool
	CTEs      []*CTE
	Body      Body
	Tail      *Tail // nil when nothing follows the body
}

// CTE is one query of a WITH clause.
type CTE struct {
	Loc
	Name    string
	Columns []string // nil when the query names them
	Query   *Query
}

// Body is what a query takes its rows from: *Select, *SetOperation, *Pipe,
// *FromQuery, *Values, *Table for TABLE t, or a *Query in parentheses.
type Body interface {
	Node
	body()
}

func (*Query) body()        {}
func (*Select) body()       {}
func (*SetOperation) body() {}
func (*Pipe) body()         {}
func (*FromQuery) body()    {}
func (*Values) body()       {}
func (*Table) body()        {}

// Tail is what follows the body of a query: ORDER BY, SORT BY, CLUSTER BY,
// DISTRIBUTE BY, WINDOW, LIMIT and OFFSET.
type Tail struct {
	Loc
	OrderBy      []*SortItem // ORDER BY and SORT BY
	DistributeBy []Expr      // CLUSTER BY and DISTRIBUTE BY
	Windows      []*NamedWindow
	Limit        Expr // nil for LIMIT ALL
	Offset       Expr
}

// Select is SELECT with the clauses after it. A clause that is not there is nil.
type Select struct {
	Loc
	Distinct bool
	Items    []*NamedExpr
	Script   *Script // in place of the items
	// From is nil without a FROM clause. In a FromQuery and a stage of a Pipe,
	// whose rows come from before the SELECT, it is nil or the LATERAL VIEWs on
	// those rows.
	From    Relation
	Where   Expr
	GroupBy []Expr
	Having  Expr
	Qualify Expr
	Windows []*NamedWindow
	Tail    *Tail // of a SELECT in a FromQuery
}

// FromQuery is FROM relation SELECT ..., whose rows are those of all its SELECTs,
// or of the relation without one.
type FromQuery struct {
	Loc
	From    Relation
	Selects []*Select
}

// Script is SELECT TRANSFORM(...) USING 'script', MAP or REDUCE.
type Script struct {
	Loc
	Args    []Expr
	Columns []string // nil for the default, key and value
}

// SetOperation is UNION, INTERSECT or EXCEPT. MINUS is an EXCEPT.
type SetOperation struct {
	Loc
	Op    string
	All   bool
	Left  Body
	Right Body
}

// Values is VALUES row, ..., as a query or a relation.
type Values struct {
	Loc
	Rows  []Expr
	Alias *TableAlias
}

// Pipe is one stage of a query of pipes: Input |> Stage. A set operation after a
// pipe is a SetOperation, and a sample, or nothing, after one is no stage.
type Pipe struct {
	Loc
	Input Body
	Stage Stage
}

// Stage is what a pipe does to its input: a *Select, *Extend, *Set, *Drop, *As,
// *Where, *Aggregate or *Tail, or a *Join, *Pivot, *Unpivot, *BinBy or *GapFill
// whose input is nil.
type Stage interface {
	Node
	stage()
}

func (*Select) stage()    {}
func (*Extend) stage()    {}
func (*Set) stage()       {}
func (*Drop) stage()      {}
func (*As) stage()        {}
func (*Where) stage()     {}
func (*Aggregate) stage() {}
func (*Tail) stage()      {}
func (*Join) stage()      {}
func (*Pivot) stage()     {}
func (*Unpivot) stage()   {}
func (*BinBy) stage()     {}
func (*GapFill) stage()   {}

// Extend is the stage that adds columns.
type Extend struct {
	Loc
	Items []*NamedExpr
}

// Set is the stage that replaces columns, each item's alias being the column.
type Set struct {
	Loc
	Items []*NamedExpr
}

// Drop is the stage that leaves columns out.
type Drop struct {
	Loc
	Columns []*ColumnRef // or fields of one
}

// As is the stage that names the rows.
type As struct {
	Loc
	Alias string
}

// Where is the stage that filters.
type Where struct {
	Loc
	Cond Expr
}

// Aggregate is the stage that groups. Its columns are the keys, then the items.
type Aggregate struct {
	Loc
	Items   []*NamedExpr
	GroupBy []Expr // a *NamedExpr each
}

// SortItem is one key of an ordering.
type SortItem struct {
	Loc
	Expr Expr
}

// NamedWindow is one window of a WINDOW clause.
type NamedWindow struct {
	Loc
	Name string
	Spec *WindowSpec
}

// WindowSpec is what follows OVER: the name of a window, or what a window is.
type WindowSpec struct {
	Loc
	Ref         string // the window it names
	PartitionBy []Expr
	OrderBy     []*SortItem
}
