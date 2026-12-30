package analysis

import (
	"slices"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

var _ analysis.StatementClassifier = Engine

// StatementTypes returns what a statement does, or nothing for one that reads or
// changes only its session. A script does what the statements in it do.
//
// A catalog is a database here, as in the synced metadata, and CREATE DATABASE
// creates a schema. What the types have no name for is
// StatementTypeUnspecified: grants, tags, volumes, shares, LOAD DATA, and
// maintenance such as VACUUM.
func (engine) StatementTypes(statement analysis.ParsedStatement) []analysis.StatementType {
	node, ok := statement.Node.(*parser.ParsedStmt)
	if !ok {
		return nil
	}
	return addTypes(nil, node)
}

// addTypes adds the types of node that types lacks.
func addTypes(types []analysis.StatementType, node *parser.ParsedStmt) []analysis.StatementType {
	add := func(t analysis.StatementType) {
		if !slices.Contains(types, t) {
			types = append(types, t)
		}
	}
	switch node.Kind {
	case parser.StmtCompound:
		for _, inner := range node.Body {
			types = addTypes(types, inner)
		}
	case parser.StmtQuery, parser.StmtShow, parser.StmtDescribe, parser.StmtList, parser.StmtExplain,
		parser.StmtUse, parser.StmtSetCatalog, parser.StmtSet, parser.StmtReset, parser.StmtDeclare,
		parser.StmtDropVariable, parser.StmtCursor, parser.StmtTransaction:
	case parser.StmtInsert, parser.StmtMultiInsert:
		add(analysis.Insert)
	case parser.StmtCreateObject, parser.StmtAlterObject, parser.StmtDropObject:
		add(objectTypes[object{node.Kind, node.ObjectType}])
	default:
		add(statementTypes[node.Kind])
	}
	if node.SchemaEvolution {
		add(analysis.AlterTable)
	}
	return types
}

type object struct {
	kind parser.StmtKind
	name string
}

var objectTypes = map[object]analysis.StatementType{
	{parser.StmtCreateObject, "CATALOG"}: analysis.CreateDatabase,
	{parser.StmtAlterObject, "CATALOG"}:  analysis.AlterDatabase,
	{parser.StmtDropObject, "CATALOG"}:   analysis.DropDatabase,
}

var statementTypes = map[parser.StmtKind]analysis.StatementType{
	parser.StmtUpdate:           analysis.Update,
	parser.StmtDelete:           analysis.Delete,
	parser.StmtMerge:            analysis.Merge,
	parser.StmtTruncate:         analysis.Truncate,
	parser.StmtCreateNamespace:  analysis.CreateSchema,
	parser.StmtDropNamespace:    analysis.DropSchema,
	parser.StmtCreateTable:      analysis.CreateTable,
	parser.StmtCreateTableLike:  analysis.CreateTable,
	parser.StmtReplaceTable:     analysis.CreateTable,
	parser.StmtAlterTable:       analysis.AlterTable,
	parser.StmtDropTable:        analysis.DropTable,
	parser.StmtCreateView:       analysis.CreateView,
	parser.StmtAlterView:        analysis.AlterView,
	parser.StmtDropView:         analysis.DropView,
	parser.StmtCreateFunction:   analysis.CreateFunction,
	parser.StmtDropFunction:     analysis.DropFunction,
	parser.StmtCreateProcedure:  analysis.CreateProcedure,
	parser.StmtDropProcedure:    analysis.DropProcedure,
	parser.StmtCreateIndex:      analysis.CreateIndex,
	parser.StmtDropIndex:        analysis.DropIndex,
	parser.StmtComment:          analysis.Comment,
	parser.StmtCall:             analysis.Execute,
	parser.StmtExecuteImmediate: analysis.Execute,
}
