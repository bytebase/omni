package catalog

import "testing"

// legacy_test.go contains legacy types that are only needed by tests.
// Production code uses the new single-pipeline (analyzeSelectStmt → Query → exprType/exprTypMod/exprCollation).
// These types exist here to support existing test helpers (reverseConvertSelectStmt, makeViewStmt, etc.)
// that construct legacy SelectStmt objects and convert them to pgparser AST for ProcessUtility.

// --- Test helpers ---

// newTestCatalogWithTable creates a catalog with a single test table "t" (id int4, name text, val int8).
func newTestCatalogWithTable() *Catalog {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
		{Name: "val", Type: TypeName{Name: "int8", TypeMod: -1}},
	}, false))
	return c
}

// --- Legacy types (were in select.go and expr.go) ---

// CTEDef represents a CTE (WITH clause) definition for the legacy inference path.
type CTEDef struct {
	Name    string
	Query   *SelectStmt
	Aliases []string // column aliases (if specified)
}

// SelectStmt represents a SELECT statement or a set operation.
type SelectStmt struct {
	// Simple SELECT
	TargetList []*ResTarget
	From       []*FromItem
	CTEs       []*CTEDef // WITH clause CTEs

	// Set operation (UNION/INTERSECT/EXCEPT)
	Op    SetOpType // SetOpNone for simple SELECT
	Left  *SelectStmt
	Right *SelectStmt
}

// ResTarget represents a single entry in the SELECT target list.
type ResTarget struct {
	Name string // alias; empty = infer from expression
	Val  *Expr
}

// FromKind identifies the kind of FROM clause item.
type FromKind int

const (
	FromTable    FromKind = iota // plain table reference
	FromJoin                     // joined tables
	FromSubquery                 // subquery in FROM
	// common table expression reference
)

// FromItem represents an item in the FROM clause.
type FromItem struct {
	Kind FromKind

	// FromTable
	Schema string
	Table  string
	Alias  string

	// FromJoin
	JoinType  JoinType
	JoinLeft  *FromItem
	JoinRight *FromItem

	// FromSubquery
	Subquery *SelectStmt
	SubAlias string

	// FromCTE
	CTEIndex int // index into SelectStmt.CTEs
}

// ExprKind identifies the kind of expression node.
type ExprKind int

const (
	ExprColumnRef    ExprKind = iota // table.column or column
	ExprStar                         // * or table.*
	ExprLiteral                      // typed literal
	ExprFuncCall                     // function(args...) including aggregates
	ExprOpExpr                       // binary/unary operator
	ExprTypeCast                     // expr::type or CAST(expr AS type)
	ExprNullConst                    // NULL
	ExprCaseExpr                     // CASE WHEN ... THEN ... ELSE ... END
	ExprCoalesceExpr                 // COALESCE(a, b, ...)
	ExprSubquery                     // scalar (SELECT ...)
	ExprBoolExpr                     // AND/OR/NOT
)

// Expr represents an expression node in the AST.
// It uses a flat struct with a Kind discriminator.
type Expr struct {
	Kind ExprKind

	// ExprColumnRef
	TableName  string // optional qualifier
	ColumnName string

	// ExprStar
	StarTable string // empty = all tables

	// ExprLiteral
	LiteralType uint32 // UNKNOWNOID for untyped string, INT4OID for int, etc.

	// ExprFuncCall
	FuncName string
	FuncArgs []*Expr
	FuncStar bool // for count(*)

	// ExprOpExpr
	OpName string
	Left   *Expr // nil for prefix operator
	Right  *Expr

	// ExprTypeCast
	CastArg  *Expr
	CastType TypeName

	// ExprCaseExpr
	CaseResults []*Expr // THEN result expressions
	CaseElse    *Expr   // may be nil (→ NULL)

	// ExprCoalesceExpr
	CoalesceArgs []*Expr

	// ExprSubquery
	Subquery *SelectStmt

	// ExprBoolExpr
	BoolOp   BoolOpType
	BoolArgs []*Expr
}

func createTestTable(t *testing.T, c *Catalog) {
	t.Helper()
	err := c.DefineRelation(makeCreateTableStmt("", "t",
		[]ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}},
		false))
	if err != nil {
		t.Fatal(err)
	}
}
