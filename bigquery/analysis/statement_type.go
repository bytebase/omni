package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/bigquery/ast"
)

// StatementTypeOf returns the type of a statement.
//
// CALL and EXECUTE IMMEDIATE report Execute: what they change is decided by
// the procedure body or the run-time SQL string, which the statement does not
// show.
//
// Deferral: every GoogleSQL statement the enum has no value for reports
// StatementTypeUnspecified, so a rule selecting DML skips it. The gap includes
// statements that do write rows — LOAD DATA INTO, CLONE DATA INTO, scripting
// bodies (BEGIN…END, IF, FOR, WHILE, each of which parses as one statement, so a
// CALL or EXECUTE IMMEDIATE nested in one is not seen either). It also includes
// ALTER SCHEMA, row access policies, generic entities, and the Spanner-only DDL
// set (change streams, roles, GRANT / REVOKE, proto bundles), which do not write
// rows.
//
// A new row-writing statement needs its own enum value before it lands here.
func StatementTypeOf(node ast.Node) analysis.StatementType {
	switch n := node.(type) {
	case *ast.SubpipelineStmt:
		return pipeStatementType(n.Pipeline)
	case *ast.PipeStatement:
		t, conflict := pipeStatementResult(n.Pipeline)
		if conflict {
			return analysis.StatementTypeUnspecified
		}
		if t != analysis.StatementTypeUnspecified {
			return t
		}
		// A reading suffix keeps the head's type: a piped CALL still executes.
		return StatementTypeOf(n.Head)
	case *ast.QueryStmt:
		// A query only makes a change through a pipe operator that writes
		// (`SELECT … |> INSERT t`); everything else is a read.
		if n.Pipe != nil {
			return pipeStatementType(n.Pipe)
		}
		return analysis.StatementTypeUnspecified
	case *ast.InsertStmt:
		return analysis.Insert
	case *ast.UpdateStmt:
		return analysis.Update
	case *ast.DeleteStmt:
		return analysis.Delete
	case *ast.MergeStmt:
		return analysis.Merge
	case *ast.TruncateStmt:
		return analysis.Truncate

	case *ast.CreateTableStmt:
		return analysis.CreateTable
	case *ast.CreateViewStmt:
		return analysis.CreateView
	case *ast.CreateMaterializedViewStmt:
		return analysis.CreateView
	case *ast.CreateIndexStmt:
		return analysis.CreateIndex
	case *ast.SearchVectorIndexStmt:
		return analysis.CreateIndex
	case *ast.CreateSchemaStmt:
		return analysis.CreateSchema
	case *ast.CreateDatabaseStmt:
		return analysis.CreateDatabase
	case *ast.CreateFunctionStmt:
		return analysis.CreateFunction
	case *ast.CreateProcedureStmt:
		return analysis.CreateProcedure
	case *ast.CreateSequenceStmt:
		return analysis.CreateSequence
	case *ast.CreateSnapshotStmt:
		if n.Schema {
			return analysis.CreateSchema
		}
		return analysis.CreateTable

	case *ast.AlterStmt:
		return alterStatementType(n.Object)
	case *ast.DropStmt:
		return dropStatementType(n.Object)
	case *ast.AlterSequenceStmt:
		return analysis.AlterSequence
	case *ast.DropSequenceStmt:
		return analysis.DropSequence
	case *ast.BQAlterStmt:
		return bqAlterStatementType(n.Object)
	case *ast.BQDropStmt:
		return bqDropStatementType(n.Object)

	case *ast.RenameStmt:
		return analysis.Rename

	case *ast.CallStmt, *ast.ExecuteImmediateStmt:
		return analysis.Execute

	default:
		return analysis.StatementTypeUnspecified
	}
}

// pipeStatementType reports the change a pipe suffix makes. A pipe INSERT
// writes rows and a pipe CREATE TABLE creates one; a nested branch that does
// either makes the whole statement that kind. Every other operator only reads
// or transforms the pipeline, so it reports Unspecified like a query does.
type pipeStatementTypes struct {
	t        analysis.StatementType
	conflict bool
}

// add records one path's type.
func (a *pipeStatementTypes) add(t analysis.StatementType) {
	if t == analysis.StatementTypeUnspecified {
		return
	}
	switch {
	case a.t == analysis.StatementTypeUnspecified:
		a.t = t
	case a.t != t:
		a.conflict = true
	}
}

// addAll records the types of a nested pipeline; its own conflict carries over.
func (a *pipeStatementTypes) addAll(o pipeStatementTypes) {
	if o.conflict {
		a.conflict = true
	}
	a.add(o.t)
}

func (a pipeStatementTypes) result() analysis.StatementType {
	if a.conflict {
		return analysis.StatementTypeUnspecified
	}
	return a.t
}

// pipeStatementType reports the change a pipe suffix makes. A pipe INSERT
// writes rows and a pipe CREATE TABLE creates one; a nested branch that does
// either makes the whole statement that kind. Every other operator only reads
// or transforms the pipeline, so it reports Unspecified like a query does. Two
// different writes on different runtime paths conflict (no single type covers
// both) and report Unspecified.
func pipeStatementType(p *ast.Subpipeline) analysis.StatementType {
	t, _ := pipeStatementResult(p)
	return t
}

// pipeStatementResult reports the pipe suffix's type and whether two runtime
// paths make different changes, which no single type describes.
func pipeStatementResult(p *ast.Subpipeline) (analysis.StatementType, bool) {
	acc := pipeStatementTypesOf(p)
	return acc.result(), acc.conflict
}

func pipeStatementTypesOf(p *ast.Subpipeline) pipeStatementTypes {
	var acc pipeStatementTypes
	if p == nil {
		return acc
	}
	for _, op := range p.Ops {
		switch n := op.(type) {
		case *ast.PipeInsert:
			acc.add(analysis.Insert)
		case *ast.PipeCreateTable:
			acc.add(analysis.CreateTable)
		case *ast.PipeLog:
			acc.addAll(pipeStatementTypesOf(n.Pipeline))
		case *ast.PipeIf:
			for _, c := range n.Cases {
				acc.addAll(pipeStatementTypesOf(c.Then))
			}
			acc.addAll(pipeStatementTypesOf(n.Else))
		case *ast.PipeFork:
			for _, branch := range n.Pipelines {
				acc.addAll(pipeStatementTypesOf(branch))
			}
		case *ast.PipeTee:
			for _, branch := range n.Pipelines {
				acc.addAll(pipeStatementTypesOf(branch))
			}
		}
	}
	return acc
}

func alterStatementType(kind ast.AlterObjectKind) analysis.StatementType {
	switch kind {
	case ast.AlterTable:
		return analysis.AlterTable
	case ast.AlterView:
		return analysis.AlterView
	case ast.AlterIndex, ast.AlterSearchIndex:
		return analysis.AlterIndex
	case ast.AlterDatabase:
		return analysis.AlterDatabase
	default:
		// ALTER SCHEMA has no enum value; see the deferral on StatementTypeOf.
		return analysis.StatementTypeUnspecified
	}
}

func dropStatementType(kind ast.DropObjectKind) analysis.StatementType {
	switch kind {
	case ast.DropTable:
		return analysis.DropTable
	case ast.DropView:
		return analysis.DropView
	case ast.DropIndex:
		return analysis.DropIndex
	case ast.DropSchema:
		return analysis.DropSchema
	case ast.DropDatabase:
		return analysis.DropDatabase
	case ast.DropTableFunction:
		return analysis.DropFunction
	default:
		return analysis.StatementTypeUnspecified
	}
}

func bqAlterStatementType(kind ast.BQAlterObjectKind) analysis.StatementType {
	switch kind {
	case ast.BQAlterMaterializedView, ast.BQAlterApproxView:
		return analysis.AlterView
	case ast.BQAlterSearchIndex, ast.BQAlterVectorIndex:
		return analysis.AlterIndex
	default:
		return analysis.StatementTypeUnspecified
	}
}

func bqDropStatementType(kind ast.BQDropObjectKind) analysis.StatementType {
	switch kind {
	case ast.BQDropFunction, ast.BQDropTableFunction:
		return analysis.DropFunction
	case ast.BQDropProcedure:
		return analysis.DropProcedure
	case ast.BQDropMaterializedView, ast.BQDropApproxView:
		return analysis.DropView
	case ast.BQDropSnapshotTable:
		return analysis.DropTable
	case ast.BQDropSearchIndex, ast.BQDropVectorIndex:
		return analysis.DropIndex
	default:
		return analysis.StatementTypeUnspecified
	}
}

var _ analysis.StatementClassifier = Engine

// StatementTypes returns the statement's one type. A statement without a node,
// or one StatementTypeOf does not name, is StatementTypeUnspecified rather than
// nothing, so a caller cannot read the script as holding only what it named.
func (engine) StatementTypes(statement analysis.ParsedStatement) []analysis.StatementType {
	node, _ := statement.Node.(ast.Node)
	return []analysis.StatementType{StatementTypeOf(node)}
}
