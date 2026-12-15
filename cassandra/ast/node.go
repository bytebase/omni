// Package ast defines parse-tree node types for the omni Cassandra CQL parser.
package ast

// Loc represents a source location range (byte offsets).
type Loc struct {
	Start int // inclusive byte offset, -1 = unknown
	End   int // exclusive byte offset, -1 = unknown
}

// GetLoc makes every type that embeds Loc a Node.
func (l Loc) GetLoc() Loc { return l }

// Node is the interface implemented by all parse-tree nodes.
type Node interface {
	// GetLoc returns the node's source range. A node type implements it by
	// embedding Loc.
	GetLoc() Loc
}

// StmtNode marks top-level statement nodes.
type StmtNode interface {
	Node
	stmtNode()
}

// ExprNode marks expression nodes.
type ExprNode interface {
	Node
	exprNode()
}

// List is a generic ordered collection of nodes.
type List struct {
	Items []Node
	Loc
}

func (l *List) Len() int {
	if l == nil {
		return 0
	}
	return len(l.Items)
}

// RawStmt wraps a top-level statement with its location in the input.
type RawStmt struct {
	Stmt Node
	Loc
}

// ---------------------------------------------------------------------------
// Identifier / Name nodes
// ---------------------------------------------------------------------------

// Identifier represents a simple name (column, table, keyspace, etc.).
type Identifier struct {
	Name   string
	Quoted bool
	Loc
}

func (*Identifier) exprNode() {}

// QualifiedName represents a dotted name like keyspace.table.
type QualifiedName struct {
	Parts []*Identifier
	Loc
}

func (*QualifiedName) exprNode() {}

// ---------------------------------------------------------------------------
// Literal nodes
// ---------------------------------------------------------------------------

type StringLit struct {
	Val string
	Loc
}

func (*StringLit) exprNode() {}

type IntegerLit struct {
	Val string
	Loc
}

func (*IntegerLit) exprNode() {}

type FloatLit struct {
	Val string
	Loc
}

func (*FloatLit) exprNode() {}

type BoolLit struct {
	Val bool
	Loc
}

func (*BoolLit) exprNode() {}

type NullLit struct {
	Loc
}

func (*NullLit) exprNode() {}

type UUIDLit struct {
	Val string
	Loc
}

func (*UUIDLit) exprNode() {}

type HexLit struct {
	Val string
	Loc
}

func (*HexLit) exprNode() {}

type CodeBlock struct {
	Val string
	Loc
}

func (*CodeBlock) exprNode() {}

// DurationLit is a duration constant such as 1h30m, or -1d after a minus.
type DurationLit struct {
	Val string
	Loc
}

func (*DurationLit) exprNode() {}

// ---------------------------------------------------------------------------
// Collection literals
// ---------------------------------------------------------------------------

type MapLit struct {
	Keys   []ExprNode
	Values []ExprNode
	Loc
}

func (*MapLit) exprNode() {}

type SetLit struct {
	Elements []ExprNode
	Loc
}

func (*SetLit) exprNode() {}

type ListLit struct {
	Elements []ExprNode
	Loc
}

func (*ListLit) exprNode() {}

type TupleLit struct {
	Elements []ExprNode
	Loc
}

func (*TupleLit) exprNode() {}

type VectorLit struct {
	Elements []ExprNode
	Loc
}

func (*VectorLit) exprNode() {}

// ---------------------------------------------------------------------------
// Expression nodes
// ---------------------------------------------------------------------------

// FunctionCall represents a function invocation like token(col) or now().
type FunctionCall struct {
	Name *Identifier
	Args []ExprNode
	Star bool // e.g. count(*)
	Loc
}

func (*FunctionCall) exprNode() {}

// BinaryExpr represents a binary operation (used in WHERE conditions).
type BinaryExpr struct {
	Left  ExprNode
	Op    string // =, <, >, <=, >=, +, -
	Right ExprNode
	Loc
}

func (*BinaryExpr) exprNode() {}

// InExpr represents col IN (val1, val2, ...), or col IN ? with Marker set.
type InExpr struct {
	Column ExprNode
	Values []ExprNode
	Marker *BindMarker // IN ? or IN :name; Values is then empty
	Loc
}

func (*InExpr) exprNode() {}

// ContainsExpr represents col CONTAINS value or col CONTAINS KEY value.
type ContainsExpr struct {
	Column ExprNode
	Value  ExprNode
	IsKey  bool
	Loc
}

func (*ContainsExpr) exprNode() {}

// TupleCompareExpr represents (col1, col2) op (val1, val2), or
// (col1, col2) op ? with Marker set.
type TupleCompareExpr struct {
	Columns []ExprNode
	Op      string
	Values  []ExprNode
	Marker  *BindMarker // a marker for the whole tuple; Values is then empty
	Loc
}

func (*TupleCompareExpr) exprNode() {}

// TupleInExpr represents (col1, col2) IN ((v1, v2), (v3, v4)), or
// (col1, col2) IN (?, ?) with Markers set, or (col1, col2) IN ? with Marker
// set. (col1, col2) IN () sets none of them.
type TupleInExpr struct {
	Columns []ExprNode
	Tuples  []*TupleLit
	Marker  *BindMarker   // IN ? or IN :name
	Markers []*BindMarker // IN (?, :name, ...): one marker per tuple
	Loc
}

func (*TupleInExpr) exprNode() {}

// IndexAccess represents col[index] (map/list element access).
type IndexAccess struct {
	Collection ExprNode
	Index      ExprNode
	Loc
}

func (*IndexAccess) exprNode() {}

// SliceAccess represents a slice of a collection in a selector:
// col[from..to], col[from..] or col[..to]. From or To is nil when omitted.
type SliceAccess struct {
	Collection ExprNode
	From       ExprNode
	To         ExprNode
	Loc
}

func (*SliceAccess) exprNode() {}

// UnaryExpr represents a negation, - expr, of something other than a number
// literal: a minus before a number is folded into the literal.
type UnaryExpr struct {
	Op      string // "-"
	Operand ExprNode
	Loc
}

func (*UnaryExpr) exprNode() {}

// TypeHintExpr represents (type) expr, which tells Cassandra the type of a
// term or selector, as in (int) ? or (text) 'a'.
type TypeHintExpr struct {
	Type *DataType
	Expr ExprNode
	Loc
}

func (*TypeHintExpr) exprNode() {}

// IsNotNullExpr represents the relation col IS NOT NULL.
type IsNotNullExpr struct {
	Column ExprNode
	Loc
}

func (*IsNotNullExpr) exprNode() {}

// CustomIndexExpr represents expr(index_name, term) in WHERE, a query on a
// custom index.
type CustomIndexExpr struct {
	Index *Identifier
	Value ExprNode
	Loc
}

func (*CustomIndexExpr) exprNode() {}

// DotAccess represents keyspace.table or similar dotted access in FROM.
type DotAccess struct {
	Object ExprNode
	Field  *Identifier
	Loc
}

func (*DotAccess) exprNode() {}

// StarExpr represents * in SELECT *.
type StarExpr struct {
	Loc
}

func (*StarExpr) exprNode() {}

// CastExpr represents CAST(expr AS type).
type CastExpr struct {
	Expr ExprNode
	Type *DataType
	Loc
}

func (*CastExpr) exprNode() {}

// BindMarker represents ? (positional) or :name (named) bind markers.
type BindMarker struct {
	Name string // empty for positional ?
	Loc
}

func (*BindMarker) exprNode() {}

// ---------------------------------------------------------------------------
// Type nodes
// ---------------------------------------------------------------------------

// DataType represents a CQL data type like MAP<text, int>, FROZEN<udt>, VECTOR<float, 3>.
type DataType struct {
	Name       *Identifier
	TypeParams []*DataType
	Dimension  *IntegerLit // for VECTOR<type, dimension>
	Keyspace   *Identifier // the keyspace of a qualified user-defined type, ks.name
	Loc
}

// ---------------------------------------------------------------------------
// Clause / helper nodes
// ---------------------------------------------------------------------------

// ColumnDef represents a column definition in CREATE TABLE.
type ColumnDef struct {
	Name       *Identifier
	Type       *DataType
	PrimaryKey bool
	Static     bool
	Mask       *ColumnMask // MASKED WITH ..., nil when the column has none
	Loc
}

// ColumnMask is a column's MASKED WITH DEFAULT or MASKED WITH fn(args).
type ColumnMask struct {
	Default  bool           // MASKED WITH DEFAULT
	Function *QualifiedName // the masking function, nil for DEFAULT
	Args     []ExprNode
	Loc
}

// PrimaryKeyDef represents a PRIMARY KEY definition.
type PrimaryKeyDef struct {
	PartitionKeys  []*Identifier
	ClusteringKeys []*Identifier
	Loc
}

// ClusteringOrder represents CLUSTERING ORDER BY (col ASC/DESC).
type ClusteringOrder struct {
	Column    *Identifier
	Direction string // "ASC" or "DESC"
	Loc
}

// TableOption represents a table option like key = value.
type TableOption struct {
	Name  *Identifier
	Value ExprNode // StringLit, FloatLit, or OptionHash
	Loc
}

// OptionHash represents { 'key': 'value', ... }.
type OptionHash struct {
	Items []*OptionHashItem
	Loc
}

func (*OptionHash) exprNode() {}

type OptionHashItem struct {
	Key   ExprNode
	Value ExprNode
	Loc
}

// SelectElement represents a single item in a SELECT clause.
type SelectElement struct {
	Expr  ExprNode
	Alias *Identifier
	Loc
}

// AssignmentElement represents col = expr in UPDATE SET.
type AssignmentElement struct {
	Target   ExprNode
	Value    ExprNode
	Operator string // "=", or "+" / "-" for col = col + val, col = val + col, col += val and col -= val
	Loc
}

// IfCondition represents a LWT condition: col op value, col IN (...), col CONTAINS [KEY] value,
// on a column, an element of one (col[elem]) or a field of one (col.field).
type IfCondition struct {
	Column   *Identifier
	Op       string // comparison operator, "IN", "CONTAINS", "CONTAINS KEY"
	Value    ExprNode
	InValues []ExprNode  // for IN conditions
	InMarker *BindMarker // for IN ? and IN :name
	Element  ExprNode    // the element of col[elem] op value
	Field    *Identifier // the field of col.field op value
	Loc
}

// UsingClause represents USING TTL n AND TIMESTAMP m.
type UsingClause struct {
	TTL       ExprNode
	Timestamp ExprNode
	Loc
}

// OrderByElement represents a single ORDER BY column direction.
type OrderByElement struct {
	Column    ExprNode
	Direction string // "ASC", "DESC", or ""
	// ANN OF support
	IsANN     bool
	AnnVector ExprNode // the term after ANN OF; a list literal is a VectorLit
	// AnnLimit is never set: a LIMIT after ANN OF is the statement's LIMIT
	// (Parser.g:466).
	AnnLimit ExprNode
	Loc
}

// ---------------------------------------------------------------------------
// DML statement nodes
// ---------------------------------------------------------------------------

type SelectStmt struct {
	Distinct          bool
	JSON              bool
	Elements          []*SelectElement
	From              *QualifiedName
	Where             []ExprNode // relation elements connected by AND
	GroupBy           []*Identifier
	OrderBy           []*OrderByElement
	PerPartitionLimit ExprNode
	Limit             ExprNode
	AllowFiltering    bool
	Loc
}

func (*SelectStmt) stmtNode() {}

type InsertStmt struct {
	Table        *QualifiedName
	Columns      []*Identifier
	Values       []ExprNode
	IsJSON       bool
	JSONValue    ExprNode
	DefaultUnset bool
	DefaultNull  bool
	IfNotExists  bool
	Using        *UsingClause
	Loc
}

func (*InsertStmt) stmtNode() {}

type UpdateStmt struct {
	Table        *QualifiedName
	Using        *UsingClause
	Assignments  []*AssignmentElement
	Where        []ExprNode
	IfExists     bool
	IfConditions []*IfCondition
	Loc
}

func (*UpdateStmt) stmtNode() {}

type DeleteStmt struct {
	Columns      []ExprNode
	From         *QualifiedName
	Using        *UsingClause
	Where        []ExprNode
	IfExists     bool
	IfConditions []*IfCondition
	Loc
}

func (*DeleteStmt) stmtNode() {}

// BatchType enumerates BATCH types.
type BatchType int

const (
	BatchDefault BatchType = iota
	BatchLogged
	BatchUnlogged
	BatchCounter
)

type BatchStmt struct {
	Type       BatchType
	Using      *UsingClause
	Statements []StmtNode
	Loc
}

func (*BatchStmt) stmtNode() {}

type TruncateStmt struct {
	Table *QualifiedName
	Loc
}

func (*TruncateStmt) stmtNode() {}

type UseStmt struct {
	Keyspace *Identifier
	Loc
}

func (*UseStmt) stmtNode() {}

// ---------------------------------------------------------------------------
// DDL statement nodes
// ---------------------------------------------------------------------------

type CreateKeyspaceStmt struct {
	IfNotExists   bool
	Name          *Identifier
	Replication   *OptionHash // the value of the replication property, when it is a map
	DurableWrites *BoolLit    // the value of the durable_writes property, when it is a boolean
	Options       []*TableOption
	Loc
}

func (*CreateKeyspaceStmt) stmtNode() {}

type AlterKeyspaceStmt struct {
	IfExists      bool
	Name          *Identifier
	Replication   *OptionHash // the value of the replication property, when it is a map
	DurableWrites *BoolLit    // the value of the durable_writes property, when it is a boolean
	Options       []*TableOption
	Loc
}

func (*AlterKeyspaceStmt) stmtNode() {}

type DropKeyspaceStmt struct {
	IfExists bool
	Name     *Identifier
	Loc
}

func (*DropKeyspaceStmt) stmtNode() {}

type CreateTableStmt struct {
	IfNotExists      bool
	Name             *QualifiedName
	Columns          []*ColumnDef
	PrimaryKey       *PrimaryKeyDef
	Options          []*TableOption
	ClusteringOrders []*ClusteringOrder
	CompactStorage   bool
	Loc
}

func (*CreateTableStmt) stmtNode() {}

// AlterTableOp enumerates ALTER TABLE operations.
type AlterTableOp int

const (
	AlterTableAdd AlterTableOp = iota
	AlterTableDrop
	AlterTableRename
	AlterTableWith
	AlterTableDropCompactStorage
	AlterTableAlterType // ALTER col TYPE type
	AlterTableMask      // ALTER [IF EXISTS] col MASKED WITH ... | DROP MASKED
)

type AlterTableStmt struct {
	IfExists       bool
	Name           *QualifiedName
	Op             AlterTableOp
	AddIfNotExists bool
	AddColumns     []*ColumnDef
	DropIfExists   bool
	DropColumns    []*Identifier
	RenameIfExists bool
	RenameItems    []*AlterTableRenameItem
	Options        []*TableOption
	AlterColumn    *Identifier // ALTER col TYPE and ALTER col MASKED
	AlterType      *DataType
	MaskIfExists   bool
	Mask           *ColumnMask // nil for DROP MASKED
	DropMask       bool
	DropTimestamp  ExprNode // DROP ... USING TIMESTAMP n
	Loc
}

func (*AlterTableStmt) stmtNode() {}

type AlterTableRenameItem struct {
	From *Identifier
	To   *Identifier
	Loc
}

type DropTableStmt struct {
	IfExists bool
	Name     *QualifiedName
	Loc
}

func (*DropTableStmt) stmtNode() {}

type CreateIndexStmt struct {
	IsCustom    bool
	IfNotExists bool
	IndexName   *Identifier
	Table       *QualifiedName
	Column      ExprNode   // the first target: Identifier or FunctionCall (e.g., FULL(col)); nil for ON t()
	Columns     []ExprNode // every target, in order
	UsingClass  ExprNode
	Options     *OptionHash // the value of the options property, when it is a map
	Properties  []*TableOption
	Loc
}

func (*CreateIndexStmt) stmtNode() {}

type DropIndexStmt struct {
	IfExists bool
	Name     *QualifiedName
	Loc
}

func (*DropIndexStmt) stmtNode() {}

type CreateTypeStmt struct {
	IfNotExists bool
	Name        *QualifiedName
	Fields      []*ColumnDef
	Loc
}

func (*CreateTypeStmt) stmtNode() {}

// AlterTypeOp enumerates ALTER TYPE operations.
type AlterTypeOp int

const (
	AlterTypeAlter AlterTypeOp = iota
	AlterTypeAdd
	AlterTypeRename
)

type AlterTypeStmt struct {
	IfExists       bool
	Name           *QualifiedName
	Op             AlterTypeOp
	AlterColumn    *Identifier
	AlterType      *DataType
	AddIfNotExists bool
	AddFields      []*ColumnDef
	RenameIfExists bool
	Renames        []*AlterTypeRenameItem
	Loc
}

func (*AlterTypeStmt) stmtNode() {}

type AlterTypeRenameItem struct {
	From *Identifier
	To   *Identifier
	Loc
}

type DropTypeStmt struct {
	IfExists bool
	Name     *QualifiedName
	Loc
}

func (*DropTypeStmt) stmtNode() {}

type CreateMVStmt struct {
	IfNotExists      bool
	Name             *QualifiedName
	SelectAll        bool
	SelectColumns    []*Identifier
	FromTable        *QualifiedName
	WhereNotNull     []*Identifier
	WhereRelations   []ExprNode
	PrimaryKey       *PrimaryKeyDef
	Options          []*TableOption
	ClusteringOrders []*ClusteringOrder
	Loc
}

func (*CreateMVStmt) stmtNode() {}

type AlterMVStmt struct {
	IfExists bool
	Name     *QualifiedName
	Options  []*TableOption
	Loc
}

func (*AlterMVStmt) stmtNode() {}

type DropMVStmt struct {
	IfExists bool
	Name     *QualifiedName
	Loc
}

func (*DropMVStmt) stmtNode() {}

// ReturnMode for CREATE FUNCTION.
type ReturnMode int

const (
	ReturnCalledOnNull ReturnMode = iota
	ReturnNullOnNull
)

type CreateFunctionStmt struct {
	OrReplace   bool
	IfNotExists bool
	Name        *QualifiedName
	Params      []*FunctionParam
	ReturnMode  ReturnMode
	ReturnType  *DataType
	Language    *Identifier
	Body        ExprNode // CodeBlock or StringLit
	Loc
}

func (*CreateFunctionStmt) stmtNode() {}

type FunctionParam struct {
	Name *Identifier
	Type *DataType
	Loc
}

type DropFunctionStmt struct {
	IfExists bool
	Name     *QualifiedName
	ArgTypes []*DataType
	Loc
}

func (*DropFunctionStmt) stmtNode() {}

type CreateAggregateStmt struct {
	OrReplace   bool
	IfNotExists bool
	Name        *QualifiedName
	ParamType   *DataType   // the first argument type, nil for a()
	ParamTypes  []*DataType // every argument type
	SFunc       *Identifier
	SType       *DataType
	FinalFunc   *Identifier
	InitCond    ExprNode
	Loc
}

func (*CreateAggregateStmt) stmtNode() {}

type DropAggregateStmt struct {
	IfExists bool
	Name     *QualifiedName
	ArgTypes []*DataType
	Loc
}

func (*DropAggregateStmt) stmtNode() {}

type CreateTriggerStmt struct {
	IfNotExists bool
	Name        *Identifier
	Table       *QualifiedName
	UsingClass  ExprNode
	Loc
}

func (*CreateTriggerStmt) stmtNode() {}

type DropTriggerStmt struct {
	IfExists bool
	Name     *Identifier
	Table    *QualifiedName
	Loc
}

func (*DropTriggerStmt) stmtNode() {}

// ---------------------------------------------------------------------------
// Auth / Role / User statement nodes
// ---------------------------------------------------------------------------

type CreateRoleStmt struct {
	IfNotExists bool
	Name        *Identifier
	Options     []*RoleOption
	Loc
}

func (*CreateRoleStmt) stmtNode() {}

type RoleOption struct {
	Key   string // "PASSWORD", "HASHED PASSWORD", "LOGIN", "SUPERUSER", "OPTIONS", "ACCESS"
	Value ExprNode
	Loc
}

type AlterRoleStmt struct {
	IfExists bool
	Name     *Identifier
	Options  []*RoleOption
	Loc
}

func (*AlterRoleStmt) stmtNode() {}

type DropRoleStmt struct {
	IfExists bool
	Name     *Identifier
	Loc
}

func (*DropRoleStmt) stmtNode() {}

type CreateUserStmt struct {
	IfNotExists bool
	Name        *Identifier
	Password    ExprNode
	Hashed      bool
	Superuser   *bool
	Loc
}

func (*CreateUserStmt) stmtNode() {}

type AlterUserStmt struct {
	IfExists  bool
	Name      *Identifier
	Password  ExprNode
	Hashed    bool
	Superuser *bool
	Loc
}

func (*AlterUserStmt) stmtNode() {}

type DropUserStmt struct {
	IfExists bool
	Name     *Identifier
	Loc
}

func (*DropUserStmt) stmtNode() {}

type GrantStmt struct {
	Privilege  string   // the permissions as written, joined by ", "
	Privileges []string // each permission, or "ALL"
	Resource   *Resource
	Role       *Identifier
	Loc
}

func (*GrantStmt) stmtNode() {}

type RevokeStmt struct {
	Privilege  string   // the permissions as written, joined by ", "
	Privileges []string // each permission, or "ALL"
	Resource   *Resource
	Role       *Identifier
	Loc
}

func (*RevokeStmt) stmtNode() {}

type GrantRoleStmt struct {
	RoleName *Identifier
	Grantee  *Identifier
	Loc
}

func (*GrantRoleStmt) stmtNode() {}

type RevokeRoleStmt struct {
	RoleName *Identifier
	Revokee  *Identifier
	Loc
}

func (*RevokeRoleStmt) stmtNode() {}

// Resource represents a CQL resource (ALL KEYSPACES, KEYSPACE ks, TABLE ks.t, etc.)
type Resource struct {
	Type     string // "ALL KEYSPACES", "KEYSPACE", "TABLE", "ALL TABLES IN KEYSPACE", "ALL FUNCTIONS", "ALL FUNCTIONS IN KEYSPACE", "FUNCTION", "ALL ROLES", "ROLE", "ALL MBEANS", "MBEAN", "MBEANS"
	Name     *QualifiedName
	ArgTypes []*DataType // for FUNCTION resource with type signature
	Loc
}

type ListPermissionsStmt struct {
	Privilege   string   // the permissions as written, joined by ", "
	Privileges  []string // each permission, or "ALL"
	Resource    *Resource
	Role        *Identifier
	NoRecursive bool
	Loc
}

func (*ListPermissionsStmt) stmtNode() {}

type ListRolesStmt struct {
	Of          *Identifier
	NoRecursive bool
	Loc
}

func (*ListRolesStmt) stmtNode() {}

// ListUsersStmt is LIST USERS.
type ListUsersStmt struct {
	Loc
}

func (*ListUsersStmt) stmtNode() {}

// AddIdentityStmt is ADD IDENTITY [IF NOT EXISTS] identity TO ROLE role.
type AddIdentityStmt struct {
	IfNotExists bool
	Identity    *Identifier // an identifier or a string literal (Quoted)
	Role        *Identifier
	Loc
}

func (*AddIdentityStmt) stmtNode() {}

// DropIdentityStmt is DROP IDENTITY [IF EXISTS] identity.
type DropIdentityStmt struct {
	IfExists bool
	Identity *Identifier
	Loc
}

func (*DropIdentityStmt) stmtNode() {}

// DescribeKind says what a DESCRIBE statement describes.
type DescribeKind int

const (
	DescribeName             DescribeKind = iota // DESCRIBE [ks.]name: whatever the name names
	DescribeCluster                              // DESCRIBE CLUSTER
	DescribeSchema                               // DESCRIBE [FULL] SCHEMA
	DescribeKeyspaces                            // DESCRIBE KEYSPACES
	DescribeKeyspace                             // DESCRIBE [ONLY] KEYSPACE [ks]
	DescribeTables                               // DESCRIBE TABLES
	DescribeTable                                // DESCRIBE TABLE [ks.]t
	DescribeIndex                                // DESCRIBE INDEX [ks.]i
	DescribeMaterializedView                     // DESCRIBE MATERIALIZED VIEW [ks.]v
	DescribeTypes                                // DESCRIBE TYPES
	DescribeType                                 // DESCRIBE TYPE [ks.]t
	DescribeFunctions                            // DESCRIBE FUNCTIONS
	DescribeFunction                             // DESCRIBE FUNCTION [ks.]f
	DescribeAggregates                           // DESCRIBE AGGREGATES
	DescribeAggregate                            // DESCRIBE AGGREGATE [ks.]a
)

// DescribeStmt is DESCRIBE (or DESC) in any of its forms.
type DescribeStmt struct {
	Kind          DescribeKind
	Full          bool           // DESCRIBE FULL SCHEMA
	Only          bool           // DESCRIBE ONLY KEYSPACE
	Name          *QualifiedName // nil where the form takes no name, or DESCRIBE KEYSPACE has none
	WithInternals bool
	Loc
}

func (*DescribeStmt) stmtNode() {}
