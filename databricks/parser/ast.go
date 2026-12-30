package parser

import (
	"fmt"

	"github.com/bytebase/omni/databricks/ast"
)

// ParseError reports a syntax or lexical error with its byte offset.
type ParseError struct {
	Message  string
	Position int
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("syntax error at position %d: %s", e.Position, e.Message)
}

// ParseResult holds the parsed statements from a Databricks SQL input.
type ParseResult struct {
	Statements []Statement
	// Names are the tables, views and routines the statements name: the ones a
	// query reads or calls, a DML statement writes, or CALL runs, those inside a
	// script included. The names a statement creates or drops are not here, nor
	// are CTEs or a name an IDENTIFIER clause computes.
	Names []NameRef
}

// NameRef is one name a statement uses.
//
// Parts is nil for a table, a view or a function in FROM whose name an
// IDENTIFIER clause computes from more than string literals, and for a path
// that has a parameter marker.
type NameRef struct {
	TableRef
	Kind NameKind
	// Rows says that a FROM clause or a LATERAL VIEW reads the rows of a function.
	Rows bool
}

// NameKind is what a name is used as. The names resolve by rules of their own.
type NameKind int

const (
	// NameTable is a table or view.
	NameTable NameKind = iota
	// NameFunction is a function an expression or a FROM clause calls.
	NameFunction
	// NameProcedure is a procedure CALL runs.
	NameProcedure
	// NamePath is the path of a table or of files, in a string that is the only
	// one of Parts.
	NamePath
)

// Statement is implemented by every top-level Databricks SQL statement node.
type Statement interface {
	statementNode()
	Span() ast.Loc
}

// StmtKind categorizes a parsed statement.
type StmtKind string

const (
	StmtQuery            StmtKind = "QUERY"
	StmtInsert           StmtKind = "INSERT"
	StmtMultiInsert      StmtKind = "MULTI_INSERT"
	StmtUpdate           StmtKind = "UPDATE"
	StmtDelete           StmtKind = "DELETE"
	StmtMerge            StmtKind = "MERGE"
	StmtCreateNamespace  StmtKind = "CREATE_NAMESPACE"
	StmtAlterNamespace   StmtKind = "ALTER_NAMESPACE"
	StmtDropNamespace    StmtKind = "DROP_NAMESPACE"
	StmtCreateTable      StmtKind = "CREATE_TABLE"
	StmtCreateTableLike  StmtKind = "CREATE_TABLE_LIKE"
	StmtReplaceTable     StmtKind = "REPLACE_TABLE"
	StmtAlterTable       StmtKind = "ALTER_TABLE"
	StmtDropTable        StmtKind = "DROP_TABLE"
	StmtCreateView       StmtKind = "CREATE_VIEW"
	StmtAlterView        StmtKind = "ALTER_VIEW"
	StmtDropView         StmtKind = "DROP_VIEW"
	StmtCreateFunction   StmtKind = "CREATE_FUNCTION"
	StmtDropFunction     StmtKind = "DROP_FUNCTION"
	StmtCreateIndex      StmtKind = "CREATE_INDEX"
	StmtDropIndex        StmtKind = "DROP_INDEX"
	StmtDeclare          StmtKind = "DECLARE"
	StmtDropVariable     StmtKind = "DROP_VARIABLE"
	StmtUse              StmtKind = "USE"
	StmtSetCatalog       StmtKind = "SET_CATALOG"
	StmtSet              StmtKind = "SET"
	StmtReset            StmtKind = "RESET"
	StmtShow             StmtKind = "SHOW"
	StmtDescribe         StmtKind = "DESCRIBE"
	StmtExplain          StmtKind = "EXPLAIN"
	StmtAnalyze          StmtKind = "ANALYZE"
	StmtComment          StmtKind = "COMMENT"
	StmtRefresh          StmtKind = "REFRESH"
	StmtCache            StmtKind = "CACHE"
	StmtUncache          StmtKind = "UNCACHE"
	StmtClearCache       StmtKind = "CLEAR_CACHE"
	StmtLoadData         StmtKind = "LOAD_DATA"
	StmtTruncate         StmtKind = "TRUNCATE"
	StmtRepair           StmtKind = "REPAIR"
	StmtManageResource   StmtKind = "MANAGE_RESOURCE"
	StmtCall             StmtKind = "CALL"
	StmtExecuteImmediate StmtKind = "EXECUTE_IMMEDIATE"
	StmtCompound         StmtKind = "COMPOUND"
	StmtHiveNative       StmtKind = "HIVE_NATIVE"

	// StmtCreateObject, StmtAlterObject, StmtDropObject and StmtUndrop are the
	// DDL of the objects ParsedStmt.ObjectType names: catalogs, connections,
	// credentials, external locations, flows, groups, policies, providers,
	// recipients, shares, volumes.
	StmtCreateObject    StmtKind = "CREATE_OBJECT"
	StmtAlterObject     StmtKind = "ALTER_OBJECT"
	StmtDropObject      StmtKind = "DROP_OBJECT"
	StmtUndrop          StmtKind = "UNDROP"
	StmtTag             StmtKind = "TAG"
	StmtSync            StmtKind = "SYNC"
	StmtList            StmtKind = "LIST"
	StmtFileTransfer    StmtKind = "FILE_TRANSFER"
	StmtTransaction     StmtKind = "TRANSACTION"
	StmtCursor          StmtKind = "CURSOR"
	StmtCreateProcedure StmtKind = "CREATE_PROCEDURE"
	StmtDropProcedure   StmtKind = "DROP_PROCEDURE"
)

// TableRef identifies a table or view referenced by a parsed statement.
// Parts holds the unquoted identifier components in source order
// ([table], [schema, table], or [catalog, schema, table]).
type TableRef struct {
	Parts []string
	Loc   ast.Loc
}

// ParsedStmt is a concrete parsed Databricks SQL statement node carrying its
// statement kind, optional target name/text metadata, and source span.
type ParsedStmt struct {
	Kind StmtKind
	// ObjectType is the kind of object the statement is on, in the words of the
	// statement (CATALOG, EXTERNAL LOCATION, STREAMING TABLE), where Kind does
	// not say it. It is TEMPORARY TABLE, TEMPORARY VIEW or TEMPORARY FUNCTION for
	// one that is created for the session, and CATALOG for USE CATALOG.
	ObjectType string
	Target     string
	// TargetLoc records the source byte span of Target when applicable (e.g.
	// CREATE VIEW / ALTER VIEW target name).
	TargetLoc ast.Loc
	Loc       ast.Loc

	// Materialized is true for CREATE [OR REPLACE] MATERIALIZED VIEW.
	Materialized bool
	// ExplainMode records the EXPLAIN modifier ("FORMATTED", "EXTENDED",
	// "CODEGEN", "COST") when Kind == StmtExplain.
	ExplainMode string
	// Query is the tree of the query when Kind == StmtQuery.
	Query *ast.Query
	// Inner holds the explained statement when Kind == StmtExplain.
	Inner Statement
	// Body holds, in order, the statements inside a compound statement, those of
	// its blocks, branches, loops and handlers too. It leaves out the ones that
	// only a script has, and declarations and assignments. For a multi-insert it
	// holds each INSERT.
	Body []*ParsedStmt
	// Conditional is true for a statement of a compound statement that a branch,
	// a loop or a handler holds.
	Conditional bool
	// SeesLocals is true for a statement of a compound statement where a variable
	// it declares, or the row of a FOR, is in scope.
	SeesLocals bool
	// RenamedTo is the new name of a table that ALTER renames.
	RenamedTo string
	// Source is what an INSERT, or a MERGE that inserts, takes its rows from: a
	// query, or a table or a query in parentheses. It is empty for a multi-insert
	// and for COPY INTO.
	Source ast.Loc
	// ValueRows counts the rows of INSERT ... VALUES.
	ValueRows int
	// Replaced is the target, with its alias, of a statement that changes or
	// removes rows the table has: UPDATE, DELETE, MERGE but for its inserts,
	// INSERT OVERWRITE of a whole table, and INSERT ... REPLACE WHERE.
	Replaced ast.Loc
	// Where is the condition of the rows of Replaced, from its WHERE on. It is
	// empty when the statement takes them all, or names them in clauses of MERGE.
	Where ast.Loc
	// Matching is the source of a MERGE with its alias and the condition after
	// it, when the rows of Replaced are only those that match the source.
	Matching ast.Loc
	// With is the WITH clause before a DML statement.
	With ast.Loc
	// SchemaEvolution is true for INSERT and MERGE WITH SCHEMA EVOLUTION and for
	// COPY INTO with the option mergeSchema, which may add columns to the table.
	SchemaEvolution bool
	// HasTransform is true when a query contains a Hive/Spark script transform
	// (MAP, REDUCE, or SELECT TRANSFORM(...) USING ...).
	HasTransform bool
	// HasEmptyPipe is true when a query ends with an empty `|>` pipe stage.
	HasEmptyPipe bool
	// HasConditions is true when a query has a clause that keeps some rows and
	// drops others by more than constants: WHERE, HAVING, QUALIFY, the condition
	// of a JOIN, LIMIT, OFFSET, INTERSECT, EXCEPT, UNPIVOT without its NULLs,
	// MATCH_RECOGNIZE, or the arguments of a function that returns rows.
	HasConditions bool
	// HasPipe is true when the outermost query uses one or more pipe stages
	// (`|>` or Databricks single-bar `|`).
	HasPipe bool
	// LimitLoc records the byte span of the outermost query's LIMIT expression
	// (or ALL keyword when LimitAll is true). Zero when no top-level LIMIT is
	// present.
	LimitLoc ast.Loc
	LimitAll bool
	// OffsetLoc records the byte span of the outermost query's OFFSET keyword
	// when present.
	OffsetLoc ast.Loc
	// TableRefs holds table and view references encountered in the statement's
	// query/view body (excluding CTE names in scope and dynamic IDENTIFIER(...)).
	TableRefs []TableRef
}

func (s *ParsedStmt) statementNode() {}
func (s *ParsedStmt) Span() ast.Loc  { return s.Loc }
