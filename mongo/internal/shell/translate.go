package shell

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/mongo/ast"
)

func translateNode(node ast.Node) (*operation, error) {
	op := &operation{OpType: OpUnknown}
	switch n := node.(type) {
	case *ast.CollectionStatement:
		return translateCollectionStatement(op, n)
	case *ast.DatabaseStatement:
		return translateDatabaseStatement(op, n)
	case *ast.ShowCommand:
		return translateShowCommand(op, n)
	default:
		return nil, &UnsupportedOperationError{Operation: fmt.Sprintf("%T", node)}
	}
}

func translateShowCommand(op *operation, cmd *ast.ShowCommand) (*operation, error) {
	switch cmd.Target {
	case "dbs", "databases":
		op.OpType = OpShowDatabases
	case "collections", "tables":
		op.OpType = OpShowCollections
	default:
		return nil, &UnsupportedOperationError{Operation: "show " + cmd.Target}
	}
	return op, nil
}

func translateDatabaseStatement(op *operation, stmt *ast.DatabaseStatement) (*operation, error) {
	switch stmt.Method {
	case "getCollectionNames":
		op.OpType = OpGetCollectionNames
	case "getCollectionInfos":
		op.OpType = OpGetCollectionInfos
		return extractGetCollectionInfosArgs(op, stmt.Args)
	case "createCollection":
		op.OpType = OpCreateCollection
		return extractCreateCollectionArgs(op, stmt.Args)
	case "dropDatabase":
		op.OpType = OpDropDatabase
	case "stats":
		op.OpType = OpDbStats
	case "serverStatus":
		op.OpType = OpServerStatus
	case "serverBuildInfo":
		op.OpType = OpServerBuildInfo
	case "version":
		op.OpType = OpDbVersion
	case "hostInfo":
		op.OpType = OpHostInfo
	case "listCommands":
		op.OpType = OpListCommands
	case "runCommand":
		op.OpType = OpRunCommand
		return extractRunCommandArgs(op, stmt.Args)
	default:
		return nil, &UnsupportedOperationError{Operation: stmt.Method + "()"}
	}
	return op, nil
}

func translateCollectionStatement(op *operation, stmt *ast.CollectionStatement) (*operation, error) {
	op.Collection = stmt.Collection

	switch stmt.Method {
	// Read operations
	case "find":
		op.OpType = OpFind
		if err := extractFindArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "findOne":
		op.OpType = OpFindOne
		if err := extractFindOneArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "countDocuments":
		op.OpType = OpCountDocuments
		if err := extractCountDocumentsArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "estimatedDocumentCount":
		op.OpType = OpEstimatedDocumentCount
		if err := extractEstimatedDocumentCountArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "count":
		// db.coll.count() is deprecated in mongosh in favor of countDocuments /
		// estimatedDocumentCount. We honor both halves of that recommendation:
		// zero-arg count() routes to estimatedDocumentCount (preserves the fast
		// metadata path), and any-arg count() routes to countDocuments.
		if len(stmt.Args) == 0 {
			op.OpType = OpEstimatedDocumentCount
		} else {
			op.OpType = OpCountDocuments
			if err := extractCountDocumentsArgs(op, stmt.Args); err != nil {
				return nil, err
			}
		}
	case "distinct":
		op.OpType = OpDistinct
		if err := extractDistinctArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "aggregate":
		op.OpType = OpAggregate
		if err := extractAggregateArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "getIndexes":
		op.OpType = OpGetIndexes

	// Write operations
	case "insertOne":
		op.OpType = OpInsertOne
		if err := extractInsertOneArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "insertMany":
		op.OpType = OpInsertMany
		if err := extractInsertManyArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "updateOne":
		op.OpType = OpUpdateOne
		if err := extractUpdateArgs(op, "updateOne", stmt.Args); err != nil {
			return nil, err
		}
	case "updateMany":
		op.OpType = OpUpdateMany
		if err := extractUpdateArgs(op, "updateMany", stmt.Args); err != nil {
			return nil, err
		}
	case "deleteOne":
		op.OpType = OpDeleteOne
		if err := extractDeleteArgs(op, "deleteOne", stmt.Args); err != nil {
			return nil, err
		}
	case "deleteMany":
		op.OpType = OpDeleteMany
		if err := extractDeleteArgs(op, "deleteMany", stmt.Args); err != nil {
			return nil, err
		}
	case "replaceOne":
		op.OpType = OpReplaceOne
		if err := extractReplaceOneArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "findOneAndUpdate":
		op.OpType = OpFindOneAndUpdate
		if err := extractFindOneAndModifyArgs(op, "findOneAndUpdate", stmt.Args, true); err != nil {
			return nil, err
		}
	case "findOneAndReplace":
		op.OpType = OpFindOneAndReplace
		if err := extractFindOneAndModifyArgs(op, "findOneAndReplace", stmt.Args, true); err != nil {
			return nil, err
		}
	case "findOneAndDelete":
		op.OpType = OpFindOneAndDelete
		if err := extractFindOneAndModifyArgs(op, "findOneAndDelete", stmt.Args, false); err != nil {
			return nil, err
		}

	// Index operations
	case "createIndex":
		op.OpType = OpCreateIndex
		if err := extractCreateIndexArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "createIndexes":
		op.OpType = OpCreateIndexes
		if err := extractCreateIndexesArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "dropIndex":
		op.OpType = OpDropIndex
		if err := extractDropIndexArgs(op, stmt.Args); err != nil {
			return nil, err
		}
	case "dropIndexes":
		op.OpType = OpDropIndexes
		if err := extractDropIndexesArgs(op, stmt.Args); err != nil {
			return nil, err
		}

	// Collection management
	case "drop":
		op.OpType = OpDrop
	case "renameCollection":
		op.OpType = OpRenameCollection
		if err := extractRenameCollectionArgs(op, stmt.Args); err != nil {
			return nil, err
		}

	// Collection information
	case "stats":
		op.OpType = OpCollectionStats
	case "storageSize":
		op.OpType = OpStorageSize
	case "totalIndexSize":
		op.OpType = OpTotalIndexSize
	case "totalSize":
		op.OpType = OpTotalSize
	case "dataSize":
		op.OpType = OpDataSize
	case "isCapped":
		op.OpType = OpIsCapped
	case "validate":
		op.OpType = OpValidate
	case "latencyStats":
		op.OpType = OpLatencyStats

	default:
		methodName := extractMethodName(stmt.Method)
		if methodName != "" {
			return nil, &UnsupportedOperationError{Operation: methodName + "()"}
		}
		return nil, &UnsupportedOperationError{Operation: stmt.Method}
	}

	// Process cursor methods.
	for _, cm := range stmt.CursorMethods {
		if err := translateCursorMethod(op, cm); err != nil {
			return nil, err
		}
	}

	// If the operation was tagged for explain (via a trailing .explain() or an
	// aggregate {explain: true} option), rewrite it into an explain runCommand.
	if err := applyExplainIfRequested(op); err != nil {
		return nil, err
	}

	return op, nil
}

func translateCursorMethod(op *operation, cm ast.CursorMethod) error {
	switch cm.Method {
	case "sort":
		return extractSort(op, cm.Args)
	case "limit":
		return extractLimit(op, cm.Args)
	case "skip":
		return extractSkip(op, cm.Args)
	case "projection":
		return extractProjection(op, cm.Args)
	case "hint":
		return extractCursorHint(op, cm.Args)
	case "max":
		return extractMax(op, cm.Args)
	case "min":
		return extractMin(op, cm.Args)
	case "pretty", "toArray":
		// pretty(): formatting hint, no-op (results are returned structured).
		// toArray(): cursor terminator, no-op (Execute materializes the
		// cursor's results into Result.Value already).
		return nil
	case "explain":
		return applyExplainCursor(op, cm.Args)
	case "count", "itcount", "size":
		// mongosh's cursor.count() never iterates the cursor; it issues a
		// separate count command server-side. We mirror that by retargeting
		// the operation to CountDocuments with the accumulated
		// filter+skip+limit+hint. Aggregate cursors also expose itcount() but
		// require pipeline rewriting ($count stage); not yet supported.
		if len(cm.Args) > 0 {
			// mongosh historically accepted cursor.count(applySkipLimit), but
			// the boolean is a no-op in modern drivers (skip/limit always
			// apply). Reject rather than silently drop, since "no-op" is
			// hard to debug.
			return fmt.Errorf("%s() takes no arguments", cm.Method)
		}
		if op.OpType != OpFind {
			return &UnsupportedOperationError{Operation: cm.Method + "()"}
		}
		op.OpType = OpCountDocuments
		return nil
	default:
		return &UnsupportedOperationError{Operation: cm.Method + "()"}
	}
}

// extractMethodName extracts the method name before any parenthesis.
func extractMethodName(text string) string {
	if idx := strings.Index(text, "("); idx > 0 {
		return text[:idx]
	}
	return text
}
