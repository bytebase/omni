package ast

// Expr is an expression.
type Expr interface {
	Node
	expr()
}

func (*ColumnRef) expr()   {}
func (*Star) expr()        {}
func (*Literal) expr()     {}
func (*Keyword) expr()     {}
func (*Operation) expr()   {}
func (*Cast) expr()        {}
func (*Case) expr()        {}
func (*Call) expr()        {}
func (*NamedArg) expr()    {}
func (*Lambda) expr()      {}
func (*Row) expr()         {}
func (*NamedExpr) expr()   {}
func (*Field) expr()       {}
func (*Path) expr()        {}
func (*Subquery) expr()    {}
func (*TableArg) expr()    {}
func (*GroupingSet) expr() {}

// ColumnRef is a name with its qualifiers: a column, a field of one, a
// variable, a parameter, or a function that is called without parentheses, such
// as current_date.
type ColumnRef struct {
	Loc
	Parts []string
}

// Star is * or t.*.
type Star struct {
	Loc
	Qualifier []string
	Except    []*ColumnRef
}

// Literal is a constant or a parameter marker.
type Literal struct {
	Loc
}

// Keyword is a word an expression takes as an argument, such as DAY in
// dateadd(DAY, 1, d).
type Keyword struct {
	Loc
	Word string
}

// Operation is an operator on its operands, or a predicate. Op is in upper
// case, with NOT before a predicate it negates and ANY, SOME or ALL after LIKE.
// EXISTS and IN take a *Subquery.
type Operation struct {
	Loc
	Op   string
	Args []Expr
}

// Cast is CAST, TRY_CAST, :: or ?::.
type Cast struct {
	Loc
	Expr Expr
	Type string // as written
	Try  bool
}

// Case is a CASE expression.
type Case struct {
	Loc
	Operand Expr // nil for CASE WHEN
	Whens   []*When
	Else    Expr
}

// When is one branch of a Case.
type When struct {
	Loc
	Cond   Expr
	Result Expr
}

// Call is the call of a function. A form with words between its arguments, such
// as trim(BOTH a FROM b), has them in the order written.
type Call struct {
	Loc
	Name []string
	// Computed is what an IDENTIFIER clause computes the name from, where Name
	// is nil.
	Computed    Expr
	Distinct    bool
	Args        []Expr
	WithinGroup []*SortItem
	Filter      Expr
	Over        *WindowSpec
}

// NamedArg is name => value.
type NamedArg struct {
	Loc
	Name  string
	Value Expr
}

// Lambda is parameters -> body.
type Lambda struct {
	Loc
	Params []string
	Body   Expr
}

// Row is (a, b), or the empty () of a grouping set.
type Row struct {
	Loc
	Items []Expr // a *NamedExpr where one has a name
}

// NamedExpr is an expression that can have a name: an item of a select list, or
// a field of a Row or a struct.
type NamedExpr struct {
	Loc
	Expr    Expr
	Alias   string
	Aliases []string // the names of AS (a, b)
}

// Field is a part of a value: value.name or value[index].
type Field struct {
	Loc
	Expr  Expr
	Name  string
	Index Expr // nil for value.name
}

// Path is value:path, a part of a JSON string or a VARIANT.
type Path struct {
	Loc
	Expr Expr
	// Name is the last name in the path, empty when it ends in an index.
	Name string
}

// TableArg is TABLE(...) as an argument of a table function.
type TableArg struct {
	Loc
	Input       Relation
	PartitionBy []Expr
	OrderBy     []*SortItem
}

// GroupingSet is ROLLUP, CUBE or GROUPING SETS in a GROUP BY clause.
type GroupingSet struct {
	Loc
	Kind string
	Sets []Expr
}
