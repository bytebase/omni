package ast

// This file contains parse tree node types from PostgreSQL's parsenodes.h.
// These are the "raw" parse tree nodes output by the parser.

// RawStmt wraps a raw (unparsed) statement.
type RawStmt struct {
	Stmt Node // raw statement
	Loc       // source location range (Start = start offset, End = start + length)
}

// SelectStmt represents a SELECT statement.
// This is output by the parser for SELECT, VALUES, and table references.
type SelectStmt struct {
	// Fields for "leaf" SelectStmts (simple SELECT or VALUES)
	DistinctClause *List       // NULL, list of DISTINCT ON exprs, or lcons(NIL,NIL) for all (SELECT DISTINCT)
	IntoClause     *IntoClause // target for SELECT INTO
	TargetList     *List       // the target list (of ResTarget)
	FromClause     *List       // the FROM clause
	WhereClause    Node        // WHERE qualification
	GroupClause    *List       // GROUP BY clauses
	GroupAll       bool        // Is this GROUP BY ALL?
	GroupDistinct  bool        // Is this GROUP BY DISTINCT?
	HavingClause   Node        // HAVING conditional-expression
	StartWith      Node        // Redshift START WITH condition of a hierarchical query
	ConnectBy      Node        // Redshift CONNECT BY condition of a hierarchical query
	QualifyClause  Node        // Redshift QUALIFY conditional-expression
	WindowClause   *List       // WINDOW window_name AS (...), ...
	ExcludeList    *List       // Redshift SELECT * EXCLUDE (...) result names

	// For VALUES lists
	ValuesLists *List // untransformed list of expression lists

	// Fields for both "leaf" and upper-level SelectStmts
	SortClause    *List       // sort clause (a list of SortBy's)
	LimitOffset   Node        // # of result tuples to skip
	LimitCount    Node        // # of result tuples to return
	LimitOption   LimitOption // limit type
	LockingClause *List       // FOR UPDATE (list of LockingClause's)
	WithClause    *WithClause // WITH clause

	// Fields for upper-level SelectStmts (set operations)
	Op   SetOperation // type of set op
	All  bool         // ALL specified?
	Larg *SelectStmt  // left child
	Rarg *SelectStmt  // right child

	Loc // source location range
}

// InsertStmt represents an INSERT statement.
type InsertStmt struct {
	Relation         *RangeVar         // relation to insert into
	Cols             *List             // optional: names of the target columns
	SelectStmt       Node              // the source SELECT/VALUES, or NULL
	OnConflictClause *OnConflictClause // ON CONFLICT clause
	ReturningList    *List             // list of expressions to return
	WithClause       *WithClause       // WITH clause
	Override         OverridingKind    // OVERRIDING clause

	Loc // source location range
}

// UpdateStmt represents an UPDATE statement.
type UpdateStmt struct {
	Relation      *RangeVar   // relation to update
	TargetList    *List       // the target list (of ResTarget)
	WhereClause   Node        // qualifications
	FromClause    *List       // optional from clause for more tables
	ReturningList *List       // list of expressions to return
	WithClause    *WithClause // WITH clause

	Loc // source location range
}

// DeleteStmt represents a DELETE statement.
type DeleteStmt struct {
	Relation      *RangeVar   // relation to delete from
	UsingClause   *List       // optional using clause for more tables
	WhereClause   Node        // qualifications
	ReturningList *List       // list of expressions to return
	WithClause    *WithClause // WITH clause

	Loc // source location range
}

// CreateStmt represents a CREATE TABLE statement.
type CreateStmt struct {
	Relation    *RangeVar      // relation to create
	TableElts   *List          // column definitions (ColumnDef)
	Options     *List          // table attributes (DefElem)
	OnCommit    OnCommitAction // what to do at commit time
	IfNotExists bool           // just do nothing if it already exists?
	Loc                        // token location
}

// ViewStmt represents a CREATE VIEW statement.
type ViewStmt struct {
	View            *RangeVar // the view to be created
	Aliases         *List     // target column names
	Query           Node      // the SELECT query (as a raw parse tree)
	Replace         bool      // replace an existing view?
	Options         *List     // options from WITH clause
	WithCheckOption int       // WITH CHECK OPTION
	Loc                       // token location
}

// DropStmt represents a DROP statement.
type DropStmt struct {
	Objects    *List // list of names
	RemoveType int   // object type (ObjectType)
	Behavior   int   // RESTRICT or CASCADE behavior (DropBehavior)
	Missing_ok bool  // skip error if object is missing?
	Concurrent bool  // drop index concurrently?
	Options    *List // Redshift options (list of DefElem)
	Loc              // token location
}

// AlterTableStmt represents an ALTER TABLE statement.
type AlterTableStmt struct {
	Relation   *RangeVar // table to work on
	Cmds       *List     // list of subcommands (AlterTableCmd)
	ObjType    int       // type of object (ObjectType)
	Missing_ok bool      // skip error if table missing
	Loc                  // token location
}

// AlterTableCmd represents a subcommand of ALTER TABLE.
type AlterTableCmd struct {
	Subtype    int    // Type of table alteration to apply
	Name       string // column, constraint, or trigger to act on
	Newowner   *RoleSpec
	Def        Node // definition of new column, index, constraint, etc.
	Behavior   int  // RESTRICT or CASCADE for DROP cases
	Missing_ok bool
	Loc        // token location
}

// CreateSchemaStmt represents a CREATE SCHEMA statement.
type CreateSchemaStmt struct {
	Schemaname  string    // the name of the schema to create
	Authrole    *RoleSpec // the owner of the created schema
	SchemaElts  *List     // schema components (list of parsetrees)
	Options     *List     // Redshift options (list of DefElem)
	IfNotExists bool      // just do nothing if schema already exists?
	Loc                   // token location
}

// RangeVar represents a range variable (table/view reference).
type RangeVar struct {
	Catalogname    string // the catalog (database) name, or NULL
	Schemaname     string // the schema name, or NULL
	Relname        string // the relation/sequence name
	Inh            bool   // expand rel by inheritance? recursively act on children?
	Relpersistence byte   // see RELPERSISTENCE_* in pg_class.h
	Alias          *Alias // table alias & optional column aliases
	Loc                   // token location, or -1 if unknown
}

// Alias represents an alias (AS clause).
type Alias struct {
	Aliasname string // aliased rel name
	Colnames  *List  // optional list of column aliases
	Loc              // token location covering the alias text (including column list if present)
}

// IntoClause represents SELECT INTO clause.
type IntoClause struct {
	Rel          *RangeVar      // target relation name
	ColNames     *List          // column names to assign, or NIL
	AccessMethod string         // "iceberg" for a materialized view USING ICEBERG
	Options      *List          // table attributes (DefElem)
	OnCommit     OnCommitAction // what to do at commit time
	ViewQuery    Node           // materialized view's SELECT query
	SkipData     bool           // true for WITH NO DATA
	Loc                         // token location
}

// ColumnRef represents a column reference (foo.bar.baz).
type ColumnRef struct {
	Fields *List // field names (String nodes) or A_Star
	// Quoted records that a one-name reference was written as a delimited
	// identifier, whose spelling the parser keeps as written.
	Quoted bool
	Loc    // token location, or -1 if unknown
}

// ResTarget represents a result target in SELECT's target list, or
// a column name in INSERT/UPDATE.
type ResTarget struct {
	Name        string // column name or NULL
	Indirection *List  // subscripts, field names, and '*'
	Val         Node   // the value expression to compute or assign
	Loc                // token location, or -1 if unknown
}

// MultiAssignRef is an element of a row source expression for UPDATE SET (a,b) = expr.
type MultiAssignRef struct {
	Source   Node // the row-valued expression
	Colno    int  // column number for this target (1..n)
	Ncolumns int  // number of targets in the construct
	Loc           // token location
}

// A_Expr represents an expression with an operator.
type A_Expr struct {
	Kind  A_Expr_Kind // see above
	Name  *List       // possibly-qualified name of operator
	Lexpr Node        // left argument, or NULL if none
	Rexpr Node        // right argument, or NULL if none
	Loc               // token location, or -1 if unknown
}

// A_Const represents a constant value.
type A_Const struct {
	Isnull bool // if true, value is NULL
	Val    Node // value (Integer, Float, Boolean, String, or BitString node; or NULL if isnull)
	Loc         // token location, or -1 if unknown
}

// TypeCast represents a CAST expression.
type TypeCast struct {
	Arg      Node      // the expression being casted
	TypeName *TypeName // the target type
	Loc                // token location, or -1 if unknown
}

// FuncCall represents a function call.
type FuncCall struct {
	Funcname       *List // qualified name of function
	Args           *List // the arguments (list of expressions)
	AggOrder       *List // ORDER BY (list of SortBy)
	AggFilter      Node  // FILTER clause, if any
	Over           Node  // OVER clause, if any (WindowDef)
	AggWithinGroup bool  // ORDER BY appeared in WITHIN GROUP
	AggStar        bool  // argument was really '*'
	AggDistinct    bool  // arguments were labeled DISTINCT
	FuncVariadic   bool  // last argument was labeled VARIADIC
	FuncFormat     int   // how to display function call (CoercionForm)
	Loc                  // token location, or -1 if unknown
}

// NamedArgExpr represents a named argument in a function call.
type NamedArgExpr struct {
	Arg       Node   // the argument expression
	Name      string // the name
	Argnumber int    // argument's number in positional notation
	Loc              // argument name location, or -1 if unknown
}

// TypeName represents a data type name.
type TypeName struct {
	Names       *List // qualified name (list of String nodes)
	TypeOid     Oid   // type identified by OID (InvalidOid if not known)
	Setof       bool  // is a set?
	PctType     bool  // %TYPE specified?
	Typmods     *List // type modifier expression(s)
	Typemod     int32 // prespecified type modifier
	ArrayBounds *List // array bounds
	Loc               // token location, or -1 if unknown
}

// ColumnDef represents a column definition in CREATE TABLE.
type ColumnDef struct {
	Colname          string         // name of column
	TypeName         *TypeName      // type of column
	Compression      string         // compression method for column
	Inhcount         int            // number of times column is inherited
	IsLocal          bool           // column has local (non-inherited) def'n
	IsNotNull        bool           // NOT NULL constraint
	IsFromType       bool           // column definition came from table type
	Storage          byte           // attstorage setting, or 0 for default
	RawDefault       Node           // default value (untransformed parse tree)
	CookedDefault    Node           // default value (transformed expr tree)
	Identity         byte           // attidentity setting
	IdentitySequence *RangeVar      // to store identity sequence name
	Generated        byte           // attgenerated setting
	CollClause       *CollateClause // column collation clause
	CollOid          Oid            // collation OID
	Constraints      *List          // other constraints on column
	Loc                             // parse location, or -1 if none/unknown
}

// Constraint represents a constraint definition in CREATE TABLE.
type Constraint struct {
	Contype       ConstrType // constraint type (see above)
	Conname       string     // constraint name, or NULL if unnamed
	Deferrable    bool       // DEFERRABLE?
	Initdeferred  bool       // INITIALLY DEFERRED?
	Loc                      // token location, or -1 if unknown
	RawExpr       Node       // DEFAULT expression (raw parse tree)
	GeneratedWhen byte       // ALWAYS or BY DEFAULT
	Keys          *List      // PRIMARY KEY/UNIQUE column names
	Options       *List      // IDENTITY seed and step
	Pktable       *RangeVar  // the table the constraint references
	FkAttrs       *List      // FOREIGN KEY column names
	PkAttrs       *List      // PRIMARY KEY column names
	FkMatchtype   byte       // FULL, PARTIAL, SIMPLE
	FkUpdaction   byte       // ON UPDATE action
	FkDelaction   byte       // ON DELETE action
}

// SortBy represents ORDER BY clause item.
type SortBy struct {
	Node        Node        // expression to sort on
	SortbyDir   SortByDir   // ASC/DESC/USING/default
	SortbyNulls SortByNulls // NULLS FIRST/LAST
	UseOp       *List       // name of op to use, if SORTBY_USING
	Loc                     // operator location, or -1 if none/unknown
}

// WithClause represents WITH clause (common table expressions).
type WithClause struct {
	Ctes      *List // list of CommonTableExprs
	Recursive bool  // true = WITH RECURSIVE
	Loc
}

// CommonTableExpr represents a single CTE in a WITH clause.
type CommonTableExpr struct {
	Ctename          string // CTE name
	Aliascolnames    *List  // optional column name list
	Ctematerialized  int    // CTEMaterialize enum
	Ctequery         Node   // the CTE's subquery
	SearchClause     Node   // SEARCH clause
	CycleClause      Node   // CYCLE clause
	Loc                     // token location, or -1 if unknown
	Cterecursive     bool   // is this CTE actually recursive?
	Cterefcount      int    // number of RTEs referencing this CTE
	Ctecolnames      *List  // list of output column names
	Ctecoltypes      *List  // OID list of output column type OIDs
	Ctecoltypmods    *List  // integer list of output column typmods
	Ctecolcollations *List  // OID list of column collation OIDs
}

// CTESearchClause represents the SEARCH clause in a recursive CTE.
type CTESearchClause struct {
	SearchColList      *List  // list of column names to search by
	SearchBreadthFirst bool   // true = BREADTH FIRST, false = DEPTH FIRST
	SearchSeqColumn    string // name of the output ordering column
	Loc
}

// CTECycleClause represents the CYCLE clause in a recursive CTE.
type CTECycleClause struct {
	CycleColList       *List  // list of column names to check for cycles
	CycleMarkColumn    string // name of the cycle mark column
	CycleMarkValue     Node   // value for cycle mark (default TRUE)
	CycleMarkDefault   Node   // default for cycle mark (default FALSE)
	CyclePathColumn    string // name of the cycle path column
	CycleMarkType      Oid    // type of the cycle mark column
	CycleMarkTypmod    int32
	CycleMarkCollation Oid
	CycleMarkNeop      Oid
	Loc
}

// RoleSpec represents a role specification.
type RoleSpec struct {
	Roletype int    // type of role (RoleSpecType)
	Rolename string // filled only for ROLESPEC_CSTRING
	// WithGrantOption is set where the grantee itself carries WITH GRANT
	// OPTION, as Redshift's r_GRANT writes it per grantee. A grant statement's
	// own GrantOption is the union of its grantees'.
	WithGrantOption bool
	Loc             // token location, or -1 if unknown
}

// CollateClause represents COLLATE clause.
type CollateClause struct {
	Arg      Node  // input expression
	Collname *List // possibly-qualified collation name
	Loc            // token location, or -1 if unknown
}

// OnConflictClause represents ON CONFLICT clause.
type OnConflictClause struct {
	Action      int // DO NOTHING or DO UPDATE
	Infer       *InferClause
	TargetList  *List // SET clause for DO UPDATE
	WhereClause Node  // WHERE clause for DO UPDATE
	Loc               // token location, or -1 if unknown
}

// InferClause represents ON CONFLICT index inference clause.
type InferClause struct {
	IndexElems  *List  // IndexElems to infer unique index
	WhereClause Node   // qualification (partial-index predicate)
	Conname     string // constraint name
	Loc                // token location, or -1 if unknown
}

// DefElem represents a generic definition element.
type DefElem struct {
	Defnamespace string // namespace (NULL if none)
	Defname      string // option name
	Arg          Node   // option value (can be integer, string, TypeName, etc)
	Loc                 // token location, or -1 if unknown
}

// LockingClause represents FOR UPDATE/SHARE clause.
type LockingClause struct {
	LockedRels *List // FOR UPDATE/SHARE relations
	Strength   int   // LockClauseStrength
	WaitPolicy int   // LockWaitPolicy
	Loc              // token location
}

// A_Star represents '*' appearing in expression.
type A_Star struct {
	Loc // token location
}

// A_Indices represents array subscript or slice.
type A_Indices struct {
	IsSlice bool // true if slice (i.e., [ : ])
	Lidx    Node // slice lower bound, if any
	Uidx    Node // subscript, or slice upper bound if any
	Loc          // token location
}

// A_Indirection represents field selection or array subscripting.
type A_Indirection struct {
	Arg         Node  // the thing being selected from
	Indirection *List // subscripts and/or field names and/or *
	Loc               // token location
}

// WindowDef represents WINDOW clause definition.
type WindowDef struct {
	Name            string // window name (NULL in OVER clause)
	Refname         string // referenced window name, if any
	PartitionClause *List  // PARTITION BY expressions
	OrderClause     *List  // ORDER BY (SortBy)
	FrameOptions    int    // frame_clause options, see WindowDef comments
	StartOffset     Node   // expression for starting bound, if any
	EndOffset       Node   // expression for ending bound, if any
	Loc                    // parse location, or -1 if none/unknown
}

// JoinExpr represents a JOIN expression.
type JoinExpr struct {
	Jointype    JoinType // type of join
	IsNatural   bool     // Natural join? Will need to shape table
	Larg        Node     // left subtree
	Rarg        Node     // right subtree
	UsingClause *List    // USING clause, if any
	JoinUsing   *Alias   // alias for USING join, if any
	Quals       Node     // qualifications on join, if any
	Alias       *Alias   // user-written alias clause, if any
	Rtindex     int      // RT index assigned for join, or 0
	Loc                  // token location
}

// IndexElem represents a column reference in an index definition.
type IndexElem struct {
	Name          string      // name of attribute to index, or NULL
	Expr          Node        // expression to index, or NULL
	Indexcolname  string      // name for index column; NULL = default
	Collation     *List       // collation for index
	Opclass       *List       // operator class, or NIL
	Opclassopts   *List       // operator class parameters
	Ordering      SortByDir   // ASC/DESC/default
	NullsOrdering SortByNulls // FIRST/LAST/default
	Loc                       // token location
}

// ParamRef represents $n parameter reference.
type ParamRef struct {
	Number int // number of the parameter
	Loc        // token location, or -1 if unknown
}

// CurrentOfExpr represents WHERE CURRENT OF cursor_name.
type CurrentOfExpr struct {
	CvarNo      int    // RT index of target relation
	CursorName  string // name of referenced cursor
	CursorParam int    // refcursor parameter number
	Loc                // token location
}

// SubLink represents a subquery appearing in an expression.
type SubLink struct {
	SubLinkType int   // see SubLinkType above
	SubLinkId   int   // ID (1..n); 0 if not MULTIEXPR
	Testexpr    Node  // outer-query test for ANY/ALL/ROWCOMPARE
	OperName    *List // originally specified operator name
	Subselect   Node  // subselect as Query* or raw parsetree
	Loc               // token location, or -1 if unknown
}

// BoolExpr represents AND/OR/NOT expression.
type BoolExpr struct {
	Boolop BoolExprType // AND/OR/NOT
	Args   *List        // arguments to this expression
	Loc                 // token location, or -1 if unknown
}

// NullTestType represents NULL test types.
type NullTestType int

const (
	IS_NULL NullTestType = iota
	IS_NOT_NULL
)

// NullTest represents IS [NOT] NULL test.
type NullTest struct {
	Arg          Node         // input expression
	Nulltesttype NullTestType // IS NULL, IS NOT NULL
	Argisrow     bool         // T to perform field-by-field null checks
	Loc                       // token location, or -1 if unknown
}

// BoolTestType represents boolean test types.
type BoolTestType int

const (
	IS_TRUE BoolTestType = iota
	IS_NOT_TRUE
	IS_FALSE
	IS_NOT_FALSE
	IS_UNKNOWN
	IS_NOT_UNKNOWN
)

// BooleanTest represents IS [NOT] TRUE/FALSE/UNKNOWN test.
type BooleanTest struct {
	Arg          Node         // input expression
	Booltesttype BoolTestType // test type
	Loc                       // token location, or -1 if unknown
}

// RangeSubselect represents a subquery appearing in a FROM clause.
type RangeSubselect struct {
	Lateral  bool   // does it have LATERAL prefix?
	Subquery Node   // the untransformed sub-select clause
	Alias    *Alias // table alias & optional column aliases
	Loc             // token location
}

// RangeFunction represents a function appearing in FROM clause.
type RangeFunction struct {
	Lateral    bool   // does it have LATERAL prefix?
	Ordinality bool   // does it have WITH ORDINALITY suffix?
	IsRowsfrom bool   // is this a ROWS FROM() clause?
	Functions  *List  // list of RangeFunction items
	Alias      *Alias // table alias & optional column aliases
	Coldeflist *List  // list of ColumnDef nodes for ROWS FROM()
	Loc               // token location
}

// RangeTableSample represents TABLESAMPLE appearing in FROM clause.
type RangeTableSample struct {
	Relation   Node  // relation to sample
	Method     *List // sampling method name (possibly schema qualified)
	Args       *List // argument(s) for sampling method
	Repeatable Node  // REPEATABLE expression, or NULL if none
	Loc              // method name location, or -1 if unknown
}

// TableLikeClause represents LIKE clause in CREATE TABLE.
type TableLikeClause struct {
	Relation          *RangeVar // relation to clone
	IncludingDefaults bool      // INCLUDING DEFAULTS
	Loc                         // token location
}

// CaseExpr represents a CASE expression.
type CaseExpr struct {
	Casetype   Oid   // type of expression result
	Casecollid Oid   // OID of collation, or InvalidOid if none
	Arg        Node  // implicit equality comparison argument
	Args       *List // the arguments (list of CaseWhen)
	Defresult  Node  // the default result (ELSE clause)
	Loc              // token location, or -1 if unknown
}

// CaseWhen represents a WHEN clause in a CASE expression.
type CaseWhen struct {
	Expr   Node // condition expression
	Result Node // substitution result
	Loc         // token location, or -1 if unknown
}

// CoalesceExpr represents a COALESCE expression.
type CoalesceExpr struct {
	Coalescetype   Oid   // type of expression result
	Coalescecollid Oid   // OID of collation, or InvalidOid if none
	Args           *List // the arguments
	Loc                  // token location, or -1 if unknown
}

// MinMaxExpr represents a GREATEST or LEAST expression.
type MinMaxExpr struct {
	Minmaxtype   Oid      // common type of arguments and result
	Minmaxcollid Oid      // OID of collation of result
	Op           MinMaxOp // GREATEST or LEAST
	Args         *List    // the arguments
	Loc                   // token location, or -1 if unknown
}

// MinMaxOp represents GREATEST vs LEAST.
type MinMaxOp int

const (
	IS_GREATEST MinMaxOp = iota
	IS_LEAST
)

// RowExpr represents a ROW() or (a, b, c) expression.
type RowExpr struct {
	Args      *List        // the fields
	RowTypeid Oid          // RECORDOID or a composite type's ID
	RowFormat CoercionForm // how to display this node
	Colnames  *List        // list of String, or NIL
	Loc                    // token location, or -1 if unknown
}

// A_ArrayExpr represents an ARRAY[] construct in raw parse tree.
type A_ArrayExpr struct {
	Elements *List // array element expressions
	Loc            // token location, or -1 if unknown
}

// GroupingFunc represents a GROUPING(...) expression.
type GroupingFunc struct {
	Args        *List  // arguments, not evaluated but kept for benefit of EXPLAIN etc.
	Refs        *List  // ressortgrouprefs of arguments
	Agglevelsup uint32 // same as Aggref.agglevelsup
	Loc                // token location, or -1 if unknown
}

// GroupingSet represents a CUBE, ROLLUP, or GROUPING SETS clause.
type GroupingSet struct {
	Kind    GroupingSetKind // GROUPING SETS, CUBE, ROLLUP
	Content *List           // content of the set
	Loc                     // token location, or -1 if unknown
}

// GroupingSetKind represents the kind of grouping set.
type GroupingSetKind int

const (
	GROUPING_SET_EMPTY GroupingSetKind = iota
	GROUPING_SET_SIMPLE
	GROUPING_SET_ROLLUP
	GROUPING_SET_CUBE
	GROUPING_SET_SETS
)

// MergeStmt represents a MERGE statement.
type MergeStmt struct {
	Relation         *RangeVar   // target relation to merge into
	SourceRelation   Node        // source relation
	JoinCondition    Node        // join condition between source and target
	MergeWhenClauses *List       // list of MergeWhenClause
	RemoveDuplicates bool        // Redshift REMOVE DUPLICATES shortcut
	ReturningList    *List       // list of expressions to return
	WithClause       *WithClause // WITH clause

	Loc // source location range
}

// MergeWhenClause represents a WHEN clause in MERGE statement.
type MergeWhenClause struct {
	Kind        MergeMatchKind // MATCHED, NOT MATCHED BY SOURCE, NOT MATCHED BY TARGET
	Condition   Node           // condition expression
	TargetList  *List          // target list for INSERT/UPDATE
	Values      *List          // VALUES for INSERT (NULL for UPDATE/DELETE)
	Override    OverridingKind // OVERRIDING clause for INSERT
	CommandType CmdType        // INSERT/UPDATE/DELETE
	Loc                        // token location
}

// MergeMatchKind represents the match kind for MERGE.
type MergeMatchKind int

const (
	MERGE_WHEN_MATCHED MergeMatchKind = iota
	MERGE_WHEN_NOT_MATCHED_BY_SOURCE
	MERGE_WHEN_NOT_MATCHED_BY_TARGET
)

// TruncateStmt represents a TRUNCATE statement.
type TruncateStmt struct {
	Relations   *List        // list of relation names to truncate
	RestartSeqs bool         // restart owned sequences?
	Behavior    DropBehavior // RESTRICT or CASCADE behavior
	Loc                      // token location
}

// CommentStmt represents a COMMENT statement.
type CommentStmt struct {
	Objtype ObjectType // object kind
	Object  Node       // qualified name of object
	Comment string     // comment to insert, or NULL to drop
	Loc                // token location
}

// CreateFunctionStmt represents a CREATE FUNCTION statement.
type CreateFunctionStmt struct {
	IsOrReplace bool      // T = replace if already exists
	Funcname    *List     // qualified name of function to create
	Parameters  *List     // list of FunctionParameter
	ReturnType  *TypeName // return type (NULL if void)
	Options     *List     // list of DefElem
	SqlBody     Node      // SQL body, or NULL

	Loc // source location range
}

// ReturnStmt represents a RETURN statement in SQL-standard function bodies.
type ReturnStmt struct {
	Returnval Node // return value expression

	Loc // source location range
}

// FunctionParameter represents a parameter in CREATE FUNCTION.
type FunctionParameter struct {
	Name    string                // parameter name, or NULL if not given
	ArgType *TypeName             // type name
	Mode    FunctionParameterMode // IN/OUT/etc
	Defexpr Node                  // default value, or NULL

	Loc // source location range
}

// FunctionParameterMode represents the mode of a function parameter.
type FunctionParameterMode byte

const (
	FUNC_PARAM_IN       FunctionParameterMode = 'i'
	FUNC_PARAM_OUT      FunctionParameterMode = 'o'
	FUNC_PARAM_INOUT    FunctionParameterMode = 'b'
	FUNC_PARAM_VARIADIC FunctionParameterMode = 'v'
	FUNC_PARAM_TABLE    FunctionParameterMode = 't'
	FUNC_PARAM_DEFAULT  FunctionParameterMode = 'd'
)

// CreateDomainStmt represents a CREATE DOMAIN statement.
type CreateDomainStmt struct {
	Domainname  *List          // qualified name
	Typname     *TypeName      // base type
	CollClause  *CollateClause // collation clause
	Constraints *List          // list of Constraint nodes

	Loc // source location range
}

// AlterDomainStmt represents an ALTER DOMAIN statement.
type AlterDomainStmt struct {
	Subtype byte  // 'T' = default, 'N' = drop NOT NULL, 'O' = set NOT NULL
	Typname *List // qualified name
	Def     Node  // definition of default, or NULL to drop it
	Loc           // token location
}

// GrantStmt represents GRANT and REVOKE statements.
type GrantStmt struct {
	IsGrant     bool            // true = GRANT, false = REVOKE
	Targtype    GrantTargetType // type of the grant target
	Objtype     ObjectType      // kind of object being operated on
	Objects     *List           // list of object names
	Privileges  *List           // list of AccessPriv nodes
	Grantees    *List           // list of RoleSpec nodes
	GrantOption bool            // grant or revoke grant option
	Grantor     *RoleSpec       // set grantor to other than current role
	Behavior    DropBehavior    // drop behavior (RESTRICT/CASCADE)
	Loc                         // token location
}

// GrantTargetType represents grant target type.
type GrantTargetType int

const (
	ACL_TARGET_OBJECT        GrantTargetType = iota // grant on specific objects
	ACL_TARGET_ALL_IN_SCHEMA                        // grant on all objects in given schemas
	ACL_TARGET_DEFAULTS                             // ALTER DEFAULT PRIVILEGES
	ACL_TARGET_SCOPED                               // Redshift scoped permissions for future objects
)

// AccessPriv represents a single privilege in GRANT/REVOKE.
type AccessPriv struct {
	PrivName string // privilege name, NULL for ALL PRIVILEGES
	Cols     *List  // list of String
	Loc             // token location
}

// CopyStmt represents a COPY statement.
type CopyStmt struct {
	Relation    *RangeVar // relation to copy to/from
	Query       Node      // the query (SELECT or DML statement)
	Attlist     *List     // list of column names, or NIL for all
	IsFrom      bool      // TO or FROM
	IsProgram   bool      // is 'filename' a program?
	Filename    string    // filename, or NULL for stdin/stdout
	Options     *List     // list of DefElem
	WhereClause Node      // WHERE condition (COPY FROM only)
	Loc                   // token location
}

// UnloadStmt represents a Redshift UNLOAD statement.
type UnloadStmt struct {
	Query   string // SELECT query text inside UNLOAD (...)
	Target  string // S3 target URI
	Options *List  // list of DefElem
	Loc            // token location
}

// RedshiftShowStmt represents a Redshift SHOW utility statement.
type RedshiftShowStmt struct {
	Command string // DATABASES, SCHEMAS, TABLES, COLUMNS, etc.
	Options *List  // raw option tokens as DefElem/String nodes
	Loc            // token location
}

// RedshiftDescStmt represents a Redshift DESC utility statement.
type RedshiftDescStmt struct {
	ObjectType string // datashare, identity provider, etc.
	Name       *List  // object name
	Options    *List  // raw option tokens as DefElem/String nodes
	Loc               // token location
}

// RedshiftObjectStmt represents Redshift-specific object DDL that is not part
// of PostgreSQL grammar.
type RedshiftObjectStmt struct {
	Command    string // create, alter, drop, attach, detach
	ObjectType string // datashare, external schema, masking policy, etc.
	Name       *List  // primary object name, when present
	Options    *List  // raw option tokens as String nodes
	Loc               // token location
}

// ExplainStmt represents an EXPLAIN statement.
type ExplainStmt struct {
	Query   Node  // the query
	Options *List // list of DefElem
	Loc           // token location
}

// CreateTableAsStmt represents a CREATE TABLE AS statement.
type CreateTableAsStmt struct {
	Query        Node        // the query
	Into         *IntoClause // destination table
	Objtype      ObjectType  // OBJECT_TABLE or OBJECT_MATVIEW
	IsSelectInto bool        // was SELECT INTO
	IfNotExists  bool        // just do nothing if table exists?
	Loc                      // token location
}

// RefreshMatViewStmt represents a REFRESH MATERIALIZED VIEW statement.
type RefreshMatViewStmt struct {
	Concurrent bool      // allow concurrent access?
	SkipData   bool      // don't run SELECT query
	Relation   *RangeVar // relation to refresh
	Behavior   int       // RESTRICT or CASCADE behavior
	Loc                  // token location
}

// VacuumStmt represents a VACUUM or ANALYZE statement.
type VacuumStmt struct {
	Options     *List // list of DefElem
	Rels        *List // list of VacuumRelation, or NIL for all
	IsVacuumCmd bool  // true for VACUUM, false for ANALYZE
	Loc               // token location
}

// VacuumRelation represents a single relation to vacuum/analyze.
type VacuumRelation struct {
	Relation *RangeVar // relation to process, or NULL for current database
	Oid      Oid       // OID of relation to process (filled in later)
	VaCols   *List     // list of column names, or NIL for all
	Loc                // token location
}

// TransactionStmt represents a transaction control statement.
type TransactionStmt struct {
	Kind      TransactionStmtKind // type of transaction statement
	Options   *List               // for BEGIN/START TRANSACTION
	Savepoint string              // for SAVEPOINT, ROLLBACK TO, RELEASE
	Gid       string              // for two-phase commit
	Chain     bool                // AND CHAIN option
	Loc                           // token location, or -1 if unknown
}

// TransactionStmtKind represents the kind of transaction statement.
type TransactionStmtKind int

const (
	TRANS_STMT_BEGIN TransactionStmtKind = iota
	TRANS_STMT_START
	TRANS_STMT_COMMIT
	TRANS_STMT_ROLLBACK
	TRANS_STMT_SAVEPOINT
	TRANS_STMT_RELEASE
)

// PrepareStmt represents a PREPARE statement.
type PrepareStmt struct {
	Name     string // name of plan
	Argtypes *List  // list of TypeName
	Query    Node   // the query itself
	Loc             // token location
}

// ExecuteStmt represents an EXECUTE statement.
type ExecuteStmt struct {
	Name   string // name of plan
	Params *List  // list of expressions for parameter values
	Loc           // token location
}

// DeallocateStmt represents a DEALLOCATE statement.
type DeallocateStmt struct {
	Name  string // name of plan to deallocate, or NULL for all
	IsAll bool   // true if DEALLOCATE ALL
	Loc          // token location
}

// LockStmt represents a LOCK TABLE statement.
type LockStmt struct {
	Relations *List // list of RangeVar
	Mode      int   // lock mode
	Nowait    bool  // no wait option
	Loc             // token location
}

// RenameStmt represents ALTER ... RENAME statement.
type RenameStmt struct {
	RenameType   ObjectType   // OBJECT_TABLE, OBJECT_COLUMN, etc
	RelationType ObjectType   // if column, what's the relation type?
	Relation     *RangeVar    // in case it's a table
	Object       Node         // qualified name of object
	Subname      string       // name of contained object (column, rule, etc)
	Newname      string       // new name
	Behavior     DropBehavior // RESTRICT or CASCADE
	MissingOk    bool         // skip error if missing?
	Loc                       // token location
}

// AlterObjectSchemaStmt represents ALTER ... SET SCHEMA statement.
type AlterObjectSchemaStmt struct {
	ObjectType ObjectType // OBJECT_DOMAIN, etc
	Object     Node       // qualified name of object
	Newschema  string     // new schema name
	MissingOk  bool       // skip error if missing?
	Loc                   // token location
}

// AlterOwnerStmt represents ALTER ... OWNER TO statement.
type AlterOwnerStmt struct {
	ObjectType ObjectType // OBJECT_TABLE, etc
	Relation   *RangeVar  // for relation types
	Object     Node       // qualified name of object
	Newowner   *RoleSpec  // new owner
	Loc                   // token location
}

// ClusterStmt represents a CLUSTER statement.
type ClusterStmt struct {
	Relation  *RangeVar // table to cluster
	Indexname string    // name of index to use, or NULL
	Params    *List     // list of DefElem nodes (PG17+)
	Loc                 // token location
}

// ReindexStmt represents a REINDEX statement.
type ReindexStmt struct {
	Kind     ReindexObjectType // REINDEX_OBJECT_INDEX, etc
	Relation *RangeVar         // table or index to reindex
	Name     string            // name of database/schema to reindex
	Params   *List             // list of DefElem
	Loc                        // token location
}

// ReindexObjectType represents the type of object to reindex.
type ReindexObjectType int

const (
	REINDEX_OBJECT_INDEX ReindexObjectType = iota
	REINDEX_OBJECT_TABLE
	REINDEX_OBJECT_SCHEMA
	REINDEX_OBJECT_SYSTEM
	REINDEX_OBJECT_DATABASE
)

// CheckPointStmt - CHECKPOINT
type CheckPointStmt struct {
	Loc // token location
}

// ListenStmt - LISTEN
type ListenStmt struct {
	Conditionname string
	Loc           // token location
}

// NotifyStmt - NOTIFY
type NotifyStmt struct {
	Conditionname string
	Payload       string
	Loc           // token location
}

// LoadStmt - LOAD
type LoadStmt struct {
	Filename string
	Loc      // token location
}

// ClosePortalStmt - CLOSE cursor
type ClosePortalStmt struct {
	Portalname string // empty string means CLOSE ALL
	Loc               // token location
}

// ConstraintsSetStmt - SET CONSTRAINTS
type ConstraintsSetStmt struct {
	Constraints *List
	Deferred    bool
	Loc         // token location
}

// VariableSetStmt - SET variable
type VariableSetStmt struct {
	Kind    VariableSetKind
	Name    string
	Args    *List
	IsLocal bool
	Loc     // token location
}

// VariableShowStmt - SHOW variable
type VariableShowStmt struct {
	Name string
	Loc  // token location
}

// DeclareCursorStmt represents a DECLARE cursor statement.
type DeclareCursorStmt struct {
	Portalname string // name of the portal (cursor)
	Options    int    // bitmask of CURSOR_OPT_*
	Query      Node   // the query (SelectStmt)
	Loc               // token location
}

// FetchStmt represents a FETCH or MOVE statement.
type FetchStmt struct {
	Direction  FetchDirection // see above
	HowMany    int64          // number of rows, or FETCH_ALL
	Portalname string         // name of portal (cursor)
	Ismove     bool           // true if MOVE
	Loc                       // token location
}

// CallStmt represents a CALL statement.
type CallStmt struct {
	Funccall *FuncCall // the function call
	Loc                // token location
}

// CreateRoleStmt represents CREATE ROLE/USER/GROUP statements.
type CreateRoleStmt struct {
	StmtType RoleStmtType // ROLESTMT_ROLE, ROLESTMT_USER, ROLESTMT_GROUP
	Role     string       // role name
	Options  *List        // list of DefElem
	Loc                   // token location
}

// AlterRoleStmt represents ALTER ROLE/USER/GROUP statements.
type AlterRoleStmt struct {
	Role    *RoleSpec // role specification
	Options *List     // list of DefElem
	Action  int       // +1 = add, -1 = drop
	Loc               // token location
}

// AlterRoleSetStmt represents ALTER ROLE SET/RESET statements.
type AlterRoleSetStmt struct {
	Role     *RoleSpec        // role, or NULL for ALL
	Database string           // database name, or empty
	Setstmt  *VariableSetStmt // SET/RESET statement
	Loc                       // token location
}

// DropRoleStmt represents DROP ROLE/USER/GROUP statements.
type DropRoleStmt struct {
	Roles     *List // list of RoleSpec nodes
	Options   *List // Redshift options (list of DefElem)
	MissingOk bool  // skip error if role is missing?
	Loc             // token location
}

// GrantRoleStmt represents GRANT role TO role / REVOKE role FROM role.
type GrantRoleStmt struct {
	GrantedRoles *List        // list of roles to grant/revoke (AccessPriv nodes)
	GranteeRoles *List        // list of member roles (RoleSpec nodes)
	IsGrant      bool         // true = GRANT, false = REVOKE
	Opt          *List        // grant options (list of DefElem), PG17+
	Grantor      *RoleSpec    // set grantor to other than current role
	Behavior     DropBehavior // drop behavior for REVOKE
	Loc                       // token location
}

// CreatedbStmt - CREATE DATABASE
type CreatedbStmt struct {
	Dbname  string
	Options *List // list of DefElem
	Loc           // token location
}

// AlterDatabaseStmt - ALTER DATABASE
type AlterDatabaseStmt struct {
	Dbname  string
	Options *List
	Loc     // token location
}

// AlterDatabaseSetStmt - ALTER DATABASE SET/RESET
type AlterDatabaseSetStmt struct {
	Dbname  string
	Setstmt *VariableSetStmt
	Loc     // token location
}

// AlterDatabaseRefreshCollStmt - ALTER DATABASE name REFRESH COLLATION VERSION
type AlterDatabaseRefreshCollStmt struct {
	Dbname string
	Loc    // token location
}

// DropdbStmt - DROP DATABASE
type DropdbStmt struct {
	Dbname    string
	MissingOk bool
	Options   *List
	Loc       // token location
}

// AlterSystemStmt - ALTER SYSTEM SET/RESET
type AlterSystemStmt struct {
	Setstmt *VariableSetStmt
	Loc     // token location
}

// DefineStmt represents CREATE AGGREGATE/OPERATOR/TYPE/TEXT SEARCH/COLLATION.
type DefineStmt struct {
	Kind        ObjectType // OBJECT_AGGREGATE, OBJECT_OPERATOR, etc.
	Oldstyle    bool       // old-style (pre-8.2) aggregate syntax
	Defnames    *List      // qualified name (list of String)
	Args        *List      // arguments (for aggregates)
	Definition  *List      // definition (list of DefElem)
	IfNotExists bool       // IF NOT EXISTS
	Replace     bool       // OR REPLACE
	Loc                    // token location
}

// ObjectWithArgs represents a function/operator name with argument types.
// Used in ALTER FUNCTION, DROP FUNCTION/PROCEDURE/AGGREGATE/OPERATOR etc.
type ObjectWithArgs struct {
	Objname         *List // qualified name (list of String)
	Objargs         *List // argument types (list of TypeName)
	ArgsUnspecified bool  // true if no argument list was given
}

func (*ObjectWithArgs) GetLoc() Loc { return NoLoc() }

// AlterFunctionStmt represents an ALTER FUNCTION/PROCEDURE/ROUTINE statement.
type AlterFunctionStmt struct {
	Objtype ObjectType      // OBJECT_FUNCTION, OBJECT_PROCEDURE, OBJECT_ROUTINE
	Func    *ObjectWithArgs // function with args
	Actions *List           // list of DefElem
	Loc                     // token location
}

// RuleStmt represents a CREATE RULE statement.
type RuleStmt struct {
	Relation    *RangeVar // relation the rule is for
	Rulename    string    // name of the rule
	WhereClause Node      // qualifications
	Event       CmdType   // SELECT, INSERT, etc
	Instead     bool      // is a DO INSTEAD rule?
	Actions     *List     // the action statements
	Replace     bool      // OR REPLACE
	Loc                   // token location
}

// CreatePLangStmt represents a CREATE LANGUAGE statement.
type CreatePLangStmt struct {
	Replace     bool   // OR REPLACE
	Plname      string // PL name
	Plhandler   *List  // PL call handler function (qual. name)
	Plinline    *List  // optional inline handler function (qual. name)
	Plvalidator *List  // optional validator function (qual. name)
	Pltrusted   bool   // PL is trusted
	Loc                // token location
}

// AlterOperatorStmt represents ALTER OPERATOR ... SET (...) statement.
type AlterOperatorStmt struct {
	Opername *ObjectWithArgs // operator name and argument types
	Options  *List           // list of DefElem
	Loc                      // token location
}

// AlterDefaultPrivilegesStmt represents ALTER DEFAULT PRIVILEGES statement.
type AlterDefaultPrivilegesStmt struct {
	Options *List      // list of DefElem
	Action  *GrantStmt // the GRANT/REVOKE action
	Loc                // token location
}

// CreateOpClassStmt represents CREATE OPERATOR CLASS statement.
type CreateOpClassStmt struct {
	Opclassname  *List     // qualified name
	Opfamilyname *List     // qualified opfamily name, or NIL
	Amname       string    // access method name
	Datatype     *TypeName // datatype of indexed column
	Items        *List     // list of CreateOpClassItem
	IsDefault    bool      // DEFAULT
	Loc                    // token location
}

// CreateOpClassItem represents an item in CREATE OPERATOR CLASS.
type CreateOpClassItem struct {
	Itemtype    int             // see OPCLASS_ITEM_* constants
	Name        *ObjectWithArgs // operator or function
	Number      int             // strategy number or support proc number
	OrderFamily *List           // opfamily for ordering
	ClassArgs   *List           // type arguments
	Storedtype  *TypeName       // storage type
	Loc                         // token location
}

// CreateCastStmt represents CREATE CAST statement.
type CreateCastStmt struct {
	Sourcetype *TypeName       // source type
	Targettype *TypeName       // target type
	Func       *ObjectWithArgs // cast function, or NULL
	Context    CoercionContext // cast context
	Inout      bool            // WITH INOUT
	Loc                        // token location
}

// CreateConversionStmt represents CREATE CONVERSION statement.
type CreateConversionStmt struct {
	ConversionName  *List  // conversion name
	ForEncodingName string // source encoding
	ToEncodingName  string // target encoding
	FuncName        *List  // function name
	Def             bool   // DEFAULT?
	Loc                    // token location
}

// SQLValueFunction represents SQL-standard functions that don't require
// a function call syntax, e.g. CURRENT_DATE, CURRENT_USER, etc.
type SQLValueFunction struct {
	Op     SVFOp // which function this is
	Typmod int32 // typmod to apply, or -1
	Loc          // token location, or -1
}

// MergeSupportFunc represents MERGE_ACTION() in a MERGE RETURNING list.
//
// pg: src/include/nodes/primnodes.h — MergeSupportFunc (PG17+)
type MergeSupportFunc struct {
	Loc // token location, or -1
}

// SetToDefault represents a DEFAULT marker in expressions.
type SetToDefault struct {
	TypeId    Oid   // type for substituted value
	Typmod    int32 // typemod for substituted value
	Collation Oid   // collation for the datatype
	Loc             // token location, or -1
}

// XmlExprOp represents the type of XML expression.
type XmlExprOp int

const (
	IS_XMLCONCAT    XmlExprOp = iota // XMLCONCAT(args)
	IS_XMLELEMENT                    // XMLELEMENT(name, xml_attributes, args)
	IS_XMLFOREST                     // XMLFOREST(xml_attributes)
	IS_XMLPARSE                      // XMLPARSE(text, is_doc, preserve_ws)
	IS_XMLPI                         // XMLPI(name [, args])
	IS_XMLROOT                       // XMLROOT(xml, version, standalone)
	IS_XMLSERIALIZE                  // XMLSERIALIZE(is_document, xmlval, indent)
	IS_DOCUMENT                      // xmlval IS DOCUMENT
)

// XmlOptionType for DOCUMENT or CONTENT
type XmlOptionType int

const (
	XMLOPTION_DOCUMENT XmlOptionType = iota
	XMLOPTION_CONTENT
)

// XML standalone constants
const (
	XML_STANDALONE_YES      = 0
	XML_STANDALONE_NO       = 1
	XML_STANDALONE_NO_VALUE = 2
	XML_STANDALONE_OMITTED  = 3
)

// XmlExpr represents various SQL/XML functions requiring special grammar.
type XmlExpr struct {
	Op        XmlExprOp     // xml function ID
	Name      string        // name in xml(NAME foo ...) syntaxes
	NamedArgs *List         // non-XML expressions for xml_attributes
	ArgNames  *List         // parallel list of String values
	Args      *List         // list of expressions
	Xmloption XmlOptionType // DOCUMENT or CONTENT
	Indent    bool          // INDENT option for XMLSERIALIZE
	Type      Oid           // target type for XMLSERIALIZE
	Typmod    int32         // target typmod for XMLSERIALIZE
	Loc                     // token location, or -1
}

// XmlSerialize represents XMLSERIALIZE(DOCUMENT|CONTENT expr AS typename).
type XmlSerialize struct {
	Xmloption XmlOptionType // DOCUMENT or CONTENT
	Expr      Node          // the XML expression
	TypeName  *TypeName     // target type name
	Indent    bool          // INDENT option
	Loc                     // token location, or -1
}

// RangeTableFunc represents raw form of table functions such as XMLTABLE.
type RangeTableFunc struct {
	Lateral    bool   // does it have LATERAL prefix?
	Docexpr    Node   // document expression
	Rowexpr    Node   // row generator expression
	Namespaces *List  // list of namespaces as ResTarget
	Columns    *List  // list of RangeTableFuncCol
	Alias      *Alias // table alias & optional column aliases
	Loc               // token location, or -1
}

// RangeTableFuncCol represents one column in a RangeTableFunc.
type RangeTableFuncCol struct {
	Colname       string    // name of generated column
	TypeName      *TypeName // type of generated column
	ForOrdinality bool      // does it have FOR ORDINALITY?
	IsNotNull     bool      // does it have NOT NULL?
	Colexpr       Node      // column filter expression (PATH)
	Coldefexpr    Node      // column default value expression
	Loc                     // token location, or -1
}

// ===== SQL/JSON node types =====

// JsonEncoding represents JSON encoding type.
type JsonEncoding int

const (
	JS_ENC_DEFAULT JsonEncoding = iota
	JS_ENC_UTF8
	JS_ENC_UTF16
	JS_ENC_UTF32
)

// JsonFormatType represents JSON format type.
type JsonFormatType int

const (
	JS_FORMAT_DEFAULT JsonFormatType = iota
	JS_FORMAT_JSON
	JS_FORMAT_JSONB
)

// JsonFormat represents a JSON format clause.
type JsonFormat struct {
	FormatType JsonFormatType
	Encoding   JsonEncoding
	Loc
}

// JsonValueExpr represents a JSON value expression.
type JsonValueExpr struct {
	RawExpr       Node
	FormattedExpr Node
	Format        *JsonFormat
	Loc
}

// JsonOutput represents the output clause of JSON constructors.
type JsonOutput struct {
	TypeName *TypeName
	Format   *JsonFormat // the FORMAT clause after the type, nil when none is written
	Loc
}

// JsonArgument represents an argument in PASSING clause.
type JsonArgument struct {
	Val  *JsonValueExpr
	Name string
	Loc
}

// JsonQuotes represents KEEP/OMIT QUOTES option.
type JsonQuotes int

const (
	JS_QUOTES_UNSPEC JsonQuotes = iota
	JS_QUOTES_KEEP
	JS_QUOTES_OMIT
)

// JsonWrapper represents wrapper behavior.
type JsonWrapper int

const (
	JSW_UNSPEC JsonWrapper = iota
	JSW_NONE
	JSW_CONDITIONAL
	JSW_UNCONDITIONAL
)

// JsonBehaviorType represents JSON behavior types.
type JsonBehaviorType int

const (
	JSON_BEHAVIOR_NULL JsonBehaviorType = iota
	JSON_BEHAVIOR_ERROR
	JSON_BEHAVIOR_EMPTY
	JSON_BEHAVIOR_TRUE
	JSON_BEHAVIOR_FALSE
	JSON_BEHAVIOR_UNKNOWN
	JSON_BEHAVIOR_EMPTY_ARRAY
	JSON_BEHAVIOR_EMPTY_OBJECT
	JSON_BEHAVIOR_DEFAULT
)

// JsonBehavior represents ON ERROR / ON EMPTY behavior.
type JsonBehavior struct {
	Btype  JsonBehaviorType
	Expr   Node
	Coerce Node
	Loc
}

// JsonExprOp represents JSON function operation type.
type JsonExprOp int

const (
	JSON_EXISTS_OP JsonExprOp = iota
	JSON_QUERY_OP
	JSON_VALUE_OP
	JSON_TABLE_OP
)

// JsonFuncExpr represents JSON_VALUE, JSON_QUERY, JSON_EXISTS function calls.
type JsonFuncExpr struct {
	Op          JsonExprOp
	ColumnName  string
	ContextItem *JsonValueExpr
	Pathspec    Node
	Passing     *List
	Output      *JsonOutput
	OnEmpty     *JsonBehavior
	OnError     *JsonBehavior
	Wrapper     JsonWrapper
	Quotes      JsonQuotes
	Loc
}

// JsonTablePathSpec represents a path specification in JSON_TABLE.
type JsonTablePathSpec struct {
	String  Node
	Name    string
	NameLoc Loc
	Loc
}

// JsonTableColumnType represents the type of a JSON_TABLE column.
type JsonTableColumnType int

const (
	JTC_FOR_ORDINALITY JsonTableColumnType = iota
	JTC_REGULAR
	JTC_EXISTS
	JTC_FORMATTED
	JTC_NESTED
)

// JsonTableColumn represents a column definition in JSON_TABLE.
type JsonTableColumn struct {
	Coltype  JsonTableColumnType
	Name     string
	TypeName *TypeName
	Pathspec *JsonTablePathSpec
	Format   *JsonFormat
	Wrapper  JsonWrapper
	Quotes   JsonQuotes
	Columns  *List
	OnEmpty  *JsonBehavior
	OnError  *JsonBehavior
	Loc
}

// JsonTable represents JSON_TABLE function.
type JsonTable struct {
	ContextItem *JsonValueExpr
	Pathspec    *JsonTablePathSpec
	Passing     *List
	Columns     *List
	OnError     *JsonBehavior
	Alias       *Alias
	Lateral     bool
	Loc
}

// JsonKeyValue represents a key-value pair in JSON_OBJECT.
type JsonKeyValue struct {
	Key   Node
	Value *JsonValueExpr
	Loc
}

// JsonParseExpr represents JSON() parse expression.
type JsonParseExpr struct {
	Expr       *JsonValueExpr
	Output     *JsonOutput
	UniqueKeys bool
	Loc
}

// JsonScalarExpr represents JSON_SCALAR() expression.
type JsonScalarExpr struct {
	Expr   Node
	Output *JsonOutput
	Loc
}

// JsonSerializeExpr represents JSON_SERIALIZE() expression.
type JsonSerializeExpr struct {
	Expr   *JsonValueExpr
	Output *JsonOutput
	Loc
}

// JsonObjectConstructor represents JSON_OBJECT() constructor.
type JsonObjectConstructor struct {
	Exprs        *List // list of JsonKeyValue
	Output       *JsonOutput
	AbsentOnNull bool
	UniqueKeys   bool
	Loc
}

// JsonArrayConstructor represents JSON_ARRAY() with value list.
type JsonArrayConstructor struct {
	Exprs        *List // list of JsonValueExpr
	Output       *JsonOutput
	AbsentOnNull bool
	Loc
}

// JsonArrayQueryConstructor represents JSON_ARRAY() with subquery.
type JsonArrayQueryConstructor struct {
	Query        Node
	Output       *JsonOutput
	Format       *JsonFormat
	AbsentOnNull bool
	Loc
}

// JsonAggConstructor represents common aggregate constructor fields.
type JsonAggConstructor struct {
	Output     *JsonOutput
	Agg_filter Node
	Agg_order  *List
	Over       *WindowDef
	Loc
}

// JsonObjectAgg represents JSON_OBJECTAGG() aggregate.
type JsonObjectAgg struct {
	Constructor  *JsonAggConstructor
	Arg          *JsonKeyValue
	AbsentOnNull bool
	UniqueKeys   bool
	Loc
}

// JsonArrayAgg represents JSON_ARRAYAGG() aggregate.
type JsonArrayAgg struct {
	Constructor  *JsonAggConstructor
	Arg          *JsonValueExpr
	AbsentOnNull bool
	Loc
}

// JsonValueType for IS JSON predicate.
type JsonValueType int

const (
	JS_TYPE_ANY JsonValueType = iota
	JS_TYPE_OBJECT
	JS_TYPE_ARRAY
	JS_TYPE_SCALAR
)

// JsonIsPredicate represents expr IS JSON predicate.
type JsonIsPredicate struct {
	Expr       Node
	Format     *JsonFormat
	ItemType   JsonValueType
	UniqueKeys bool
	Loc
}
