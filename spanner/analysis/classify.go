// Package analysis provides Bytebase-facing query analysis for GoogleSQL — the
// SQL dialect shared by Google BigQuery and Google Cloud Spanner. It ships the
// concerns the legacy plugin/parser/{bigquery,spanner} packages provide today:
//
//   - statement classification (the legacy queryTypeListener: Select / DML /
//     DDL / Explain / SelectInfoSchema),
//   - fine-grained statement types (the legacy AST-to-storepb switch approval
//     rules and risk levels read),
//   - result-limit rewriting (BigQuery's CTE wrap, Spanner's in-place LIMIT),
//     and
//   - query-span extraction (table/column lineage for masking and SQL-editor
//     access tracking — the legacy querySpanExtractor + accessTableListener).
//
// It is built on the hand-written spanner/parser AST (one parser serves both
// engines) and is parameterized by Dialect for the three genuine bigquery vs
// spanner seams the contract identifies (contract.md §4): the metadata model
// (BigQuery project.dataset.table vs Spanner db.schema.table), the system-schema
// set (BigQuery INFORMATION_SCHEMA vs Spanner INFORMATION_SCHEMA + SPANNER_SYS),
// and the default unqualified-join semantics. Everything else is shared.
//
// Scope (matching the merged omni peers trino/analysis, doris/analysis,
// snowflake/analysis): the extraction is parser-driven and best-effort. It does
// NOT resolve names against live catalog metadata (the legacy
// GetDatabaseMetadataFunc path) nor expand `SELECT *` against a schema — that
// metadata-aware resolution belongs to the bytebase-switch layer, which maps
// these local types onto base.QuerySpan. This package produces the structural
// lineage the parser alone can determine.
package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/spanner/ast"
	"github.com/bytebase/omni/spanner/parser"
)

// QueryType classifies a GoogleSQL statement.
type QueryType = analysis.QueryType

const (
	// Unknown is returned for empty input, a parse failure, or a nil node.
	Unknown = analysis.QueryTypeUnknown
	// Select is a statement that reads user data and has no side effect.
	Select = analysis.Select
	// Explain is an EXPLAIN statement, which plans its statement without
	// running it.
	Explain = analysis.Explain
	// SelectInfoSchema is a read of metadata only: a query reading only system
	// schemas, SHOW, or DESCRIBE.
	SelectInfoSchema = analysis.SelectInfoSchema
	// DDL changes schema objects, privileges, or database configuration.
	DDL = analysis.DDL
	// DML changes data or has another side effect: transaction and batch
	// control, CALL, EXECUTE IMMEDIATE, export and load, and procedural code.
	DML = analysis.DML
)

// Classify returns the QueryType of a single parsed statement node. Every
// statement node the parser builds has a case; only a nil node, or a node
// that is not a statement, is Unknown.
//
// A query is Select, promoted to SelectInfoSchema when it reads exclusively
// from a system schema (the legacy queryTypeListener's allSystems rule over the
// parsed AST's table paths).
func Classify(node ast.Node) QueryType {
	if node == nil {
		return Unknown
	}
	switch n := node.(type) {
	// A query with a pipe suffix is Select unless one of its operators writes
	// (a pipe INSERT or EXPORT DATA is DML, a pipe CREATE TABLE is DDL).
	case *ast.QueryStmt:
		if n.Pipe != nil {
			if t := classifyPipe(n.Pipe); t != Select {
				return t
			}
		}
		if isAllSystemQuery(node) {
			return SelectInfoSchema
		}
		return Select
	case *ast.SelectStmt, *ast.SetOperation:
		if isAllSystemQuery(node) {
			return SelectInfoSchema
		}
		return Select

	// A statement that is only a pipe suffix, and a table-returning statement
	// followed by one (sql_statement_body): the head and the operators decide.
	case *ast.SubpipelineStmt:
		return classifyPipe(n.Pipeline)
	case *ast.PipeStatement:
		head := Select
		if n.Head != nil {
			head = Classify(n.Head)
		}
		return mergeQueryTypes(head, classifyPipe(n.Pipeline))

	// A GQL graph query reads the graph's tables and writes nothing.
	case *ast.GQLStmt:
		return Select

	// SET assigns a variable or the transaction's mode, DECLARE declares a
	// variable, and ASSERT raises an error when its condition is false: none
	// changes data. Their expressions may read tables, which the span records.
	case *ast.SetStmt, *ast.DeclareStmt, *ast.AssertStmt:
		return Select

	case *ast.ShowStmt, *ast.DescribeStmt:
		return SelectInfoSchema

	case *ast.ExplainStmt:
		return Explain

	case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt,
		*ast.MergeStmt, *ast.TruncateStmt:
		return DML

	// EXPORT writes rows or a model outside the database; LOAD DATA and CLONE
	// DATA write rows into a table.
	case *ast.ExportDataStmt, *ast.ExportModelStmt, *ast.ExportMetadataStmt,
		*ast.LoadDataStmt, *ast.CloneDataStmt:
		return DML

	// Transaction and batch control, and code whose effect the statement does
	// not show: a procedure body or a run-time SQL string.
	case *ast.TransactionStmt, *ast.BatchStmt,
		*ast.CallStmt, *ast.ExecuteImmediateStmt:
		return DML

	// Procedural control flow runs the statements in its body; on its own a
	// BREAK, CONTINUE, RETURN or RAISE is script code.
	case *ast.BeginEndBlock, *ast.IfStmt, *ast.CaseStmt, *ast.WhileStmt,
		*ast.LoopStmt, *ast.RepeatStmt, *ast.ForInStmt, *ast.LabeledStmt:
		return classifyScript(n)
	case *ast.BreakStmt, *ast.ContinueStmt, *ast.ReturnStmt, *ast.RaiseStmt:
		return DML

	case *ast.CreateTableStmt, *ast.CreateViewStmt, *ast.CreateIndexStmt,
		*ast.CreateSchemaStmt, *ast.CreateDatabaseStmt,
		*ast.AlterStmt, *ast.DropStmt, *ast.RenameStmt, *ast.UndropStmt,
		*ast.CreateFunctionStmt, *ast.CreateProcedureStmt,
		*ast.CreateMaterializedViewStmt, *ast.CreateSnapshotStmt,
		*ast.SearchVectorIndexStmt, *ast.CreateRowAccessPolicyStmt,
		*ast.CreateEntityStmt, *ast.BQAlterStmt, *ast.BQDropStmt,
		*ast.DropAllRowAccessPoliciesStmt,
		*ast.CreateChangeStreamStmt, *ast.AlterChangeStreamStmt, *ast.DropChangeStreamStmt,
		*ast.CreateSequenceStmt, *ast.AlterSequenceStmt, *ast.DropSequenceStmt,
		*ast.CreateRoleStmt, *ast.DropRoleStmt,
		*ast.CreateLocalityGroupStmt, *ast.AlterLocalityGroupStmt, *ast.DropLocalityGroupStmt,
		*ast.CreateProtoBundleStmt, *ast.AlterProtoBundleStmt,
		*ast.CreatePlacementStmt, *ast.AlterPlacementStmt, *ast.DropPlacementStmt,
		*ast.CreatePropertyGraphStmt,
		*ast.DefineTableStmt, *ast.CreateModelStmt, *ast.AlterModelStmt, *ast.CreateConnectionStmt,
		*ast.CreateConstantStmt, *ast.PrivilegeRestrictionStmt, *ast.AlterRowAccessPolicyStmt,
		*ast.GrantStmt, *ast.RevokeStmt:
		return DDL

	// ANALYZE builds a new optimizer statistics package, which Spanner's DDL
	// reference lists among its DDL statements. IMPORT and MODULE bring
	// definitions into the script.
	case *ast.AnalyzeStmt, *ast.ImportStmt, *ast.ModuleStmt:
		return DDL

	default:
		return Unknown
	}
}

// classifyScript classifies a procedural statement by the statements its
// bodies run: DDL when one of them is DDL, otherwise DML, since running a
// block is code whatever it holds. A nested statement this package cannot
// classify makes the block Unknown.
func classifyScript(node ast.Node) QueryType {
	t := DML
	for _, stmt := range scriptBody(node) {
		switch nested := Classify(stmt); nested {
		case Unknown:
			return Unknown
		case DDL:
			t = DDL
		}
	}
	return t
}

// scriptBody returns the statements a procedural statement runs, in every
// branch.
func scriptBody(node ast.Node) []ast.Node {
	var body []ast.Node
	switch n := node.(type) {
	case *ast.BeginEndBlock:
		body = append(body, n.Body...)
		body = append(body, n.Exception...)
	case *ast.IfStmt:
		body = append(body, n.Then...)
		for _, c := range n.ElseIf {
			if c != nil {
				body = append(body, c.Then...)
			}
		}
		body = append(body, n.Else...)
	case *ast.CaseStmt:
		for _, c := range n.Whens {
			if c != nil {
				body = append(body, c.Then...)
			}
		}
		body = append(body, n.Else...)
	case *ast.WhileStmt:
		body = n.Body
	case *ast.LoopStmt:
		body = n.Body
	case *ast.RepeatStmt:
		body = n.Body
	case *ast.ForInStmt:
		body = n.Body
	case *ast.LabeledStmt:
		if n.Stmt != nil {
			body = []ast.Node{n.Stmt}
		}
	}
	return body
}

// classifyPipe classifies a pipe suffix by what its operators do. It is Select
// unless an operator writes rows (pipe INSERT, or EXPORT DATA, which writes
// outside the database) or schema (pipe CREATE TABLE).
func classifyPipe(p *ast.Subpipeline) QueryType {
	if p == nil {
		return Select
	}
	t := Select
	for _, op := range p.Ops {
		t = mergeQueryTypes(t, classifyPipeOp(op))
	}
	return t
}

// classifyPipeOp classifies one pipe operator, including the subpipelines a
// branching operator holds.
func classifyPipeOp(op ast.Node) QueryType {
	switch n := op.(type) {
	case *ast.PipeInsert, *ast.PipeExportData:
		return DML
	case *ast.PipeCreateTable:
		return DDL
	case *ast.PipeLog:
		return classifyPipe(n.Pipeline)
	case *ast.PipeIf:
		t := Select
		for _, c := range n.Cases {
			t = mergeQueryTypes(t, classifyPipe(c.Then))
		}
		return mergeQueryTypes(t, classifyPipe(n.Else))
	case *ast.PipeFork:
		t := Select
		for _, branch := range n.Pipelines {
			t = mergeQueryTypes(t, classifyPipe(branch))
		}
		return t
	case *ast.PipeTee:
		t := Select
		for _, branch := range n.Pipelines {
			t = mergeQueryTypes(t, classifyPipe(branch))
		}
		return t
	}
	return Select
}

// mergeQueryTypes combines two classifications of paths a statement can take.
// Reading one path and writing another still writes; a path that changes
// schema makes the statement DDL even when another path writes rows, as CREATE
// TABLE AS SELECT is DDL. A path this package cannot classify makes the whole
// statement Unknown.
func mergeQueryTypes(a, b QueryType) QueryType {
	switch {
	case a == Unknown || b == Unknown:
		return Unknown
	case a == DDL || b == DDL:
		return DDL
	case a == DML || b == DML:
		return DML
	case a == b:
		return a
	}
	// Two different reads: a query is Select unless all of it reads metadata.
	return Select
}

// ClassifySQL parses sql and returns the QueryType of its first statement in
// the given dialect. Input that does not parse completely yields Unknown: a
// truncated statement could classify as a read when the engine would execute
// something else, and Unknown is the verdict that grants nothing. Empty,
// whitespace, or comment-only input is Unknown as well.
func ClassifySQL(sql string) QueryType {
	file, err := parseFile(sql)
	if err != nil {
		return Unknown
	}
	return ClassifyFromFile(file)
}

// ClassifyFromFile classifies the first statement of an already-parsed file.
// Returns Unknown for a nil/empty file.
func ClassifyFromFile(file *ast.File) QueryType {
	if file == nil || len(file.Stmts) == 0 {
		return Unknown
	}
	return Classify(file.Stmts[0])
}

// parseFile runs the strict parser. It is the single parse entry point
// classification, query-span, and limit rewriting share, so they never disagree
// about which statement is "first" or whether the input parsed at all.
func parseFile(sql string) (*ast.File, error) {
	return parser.Parse(sql)
}

// isAllSystemQuery reports whether a query node reads EXCLUSIVELY from system
// (INFORMATION_SCHEMA / — Spanner — SPANNER_SYS) tables. It is the AST analogue
// of the legacy isMixedQuery()'s allSystems result, evaluated over the access
// tables the query references. A query with no table references at all (e.g.
// `SELECT 1`) is NOT all-system (it has no user tables, but the legacy code only
// returns allSystems when at least one system table is present:
// `!hasUser && hasSystem`).
func isAllSystemQuery(node ast.Node) bool {
	tables := collectAccessTables(node)
	hasSystem, hasUser := false, false
	for _, ta := range tables {
		if ta.IsSystem {
			hasSystem = true
		} else {
			hasUser = true
		}
	}
	return hasSystem && !hasUser
}

// systemSchemas returns the schema names that mark a system/information-schema
// reference for the given dialect. BigQuery: INFORMATION_SCHEMA only. Spanner:
// INFORMATION_SCHEMA and SPANNER_SYS (contract.md §4; oracle.md).
func systemSchemas() []string {
	return []string{"INFORMATION_SCHEMA", "SPANNER_SYS"}
}

// isSystemSchemaName reports whether name equals (case-insensitively) one of the
// dialect's system schema names. Matches the legacy isSystemResource (BigQuery:
// EqualFold INFORMATION_SCHEMA; Spanner: INFORMATION_SCHEMA OR SPANNER_SYS).
func isSystemSchemaName(name string) bool {
	for _, s := range systemSchemas() {
		if strings.EqualFold(name, s) {
			return true
		}
	}
	return false
}
