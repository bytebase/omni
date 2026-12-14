package shell

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

// execute runs a parsed operation against MongoDB.
func execute(ctx context.Context, client *mongo.Client, database string, op *operation, statement string, maxRows *int64) (*Result, error) {
	switch op.OpType {
	case OpNoOp:
		// Comment-only / whitespace-only input — return empty Result.
		return &Result{Operation: OpNoOp}, nil
	case OpFind:
		return executeFind(ctx, client, database, op, maxRows)
	case OpFindOne:
		return executeFindOne(ctx, client, database, op)
	case OpAggregate:
		return executeAggregate(ctx, client, database, op)
	case OpShowDatabases:
		return executeShowDatabases(ctx, client)
	case OpShowCollections:
		return executeShowCollections(ctx, client, database)
	case OpGetCollectionNames:
		return executeGetCollectionNames(ctx, client, database)
	case OpGetCollectionInfos:
		return executeGetCollectionInfos(ctx, client, database, op)
	case OpGetIndexes:
		return executeGetIndexes(ctx, client, database, op)
	case OpCountDocuments:
		return executeCountDocuments(ctx, client, database, op, maxRows)
	case OpEstimatedDocumentCount:
		return executeEstimatedDocumentCount(ctx, client, database, op)
	case OpDistinct:
		return executeDistinct(ctx, client, database, op)
	case OpInsertOne:
		return executeInsertOne(ctx, client, database, op)
	case OpInsertMany:
		return executeInsertMany(ctx, client, database, op)
	case OpUpdateOne:
		return executeUpdateOne(ctx, client, database, op)
	case OpUpdateMany:
		return executeUpdateMany(ctx, client, database, op)
	case OpReplaceOne:
		return executeReplaceOne(ctx, client, database, op)
	case OpDeleteOne:
		return executeDeleteOne(ctx, client, database, op)
	case OpDeleteMany:
		return executeDeleteMany(ctx, client, database, op)
	case OpFindOneAndUpdate:
		return executeFindOneAndUpdate(ctx, client, database, op)
	case OpFindOneAndReplace:
		return executeFindOneAndReplace(ctx, client, database, op)
	case OpFindOneAndDelete:
		return executeFindOneAndDelete(ctx, client, database, op)
	// Administrative Operations
	case OpCreateIndex:
		return executeCreateIndex(ctx, client, database, op)
	case OpDropIndex:
		return executeDropIndex(ctx, client, database, op)
	case OpDropIndexes:
		return executeDropIndexes(ctx, client, database, op)
	case OpDrop:
		return executeDrop(ctx, client, database, op)
	case OpCreateCollection:
		return executeCreateCollection(ctx, client, database, op)
	case OpDropDatabase:
		return executeDropDatabase(ctx, client, database)
	case OpRenameCollection:
		return executeRenameCollection(ctx, client, database, op)
	case OpCreateIndexes:
		return executeCreateIndexes(ctx, client, database, op)
	// Database Information
	case OpDbStats:
		return executeDbStats(ctx, client, database)
	case OpCollectionStats:
		return executeCollectionStats(ctx, client, database, op)
	case OpServerStatus:
		return executeServerStatus(ctx, client, database)
	case OpServerBuildInfo:
		return executeServerBuildInfo(ctx, client, database)
	case OpDbVersion:
		return executeDbVersion(ctx, client, database)
	case OpHostInfo:
		return executeHostInfo(ctx, client, database)
	case OpListCommands:
		return executeListCommands(ctx, client, database)
	case OpRunCommand:
		return executeRunCommand(ctx, client, database, op)
	// Collection Information
	case OpDataSize:
		return executeDataSize(ctx, client, database, op)
	case OpStorageSize:
		return executeStorageSize(ctx, client, database, op)
	case OpTotalIndexSize:
		return executeTotalIndexSize(ctx, client, database, op)
	case OpTotalSize:
		return executeTotalSize(ctx, client, database, op)
	case OpIsCapped:
		return executeIsCapped(ctx, client, database, op)
	case OpValidate:
		return executeValidate(ctx, client, database, op)
	case OpLatencyStats:
		return executeLatencyStats(ctx, client, database, op)
	default:
		return nil, fmt.Errorf("unsupported operation: %s", statement)
	}
}
