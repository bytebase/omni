// Package shell runs mongosh statements, such as db.users.find({age: 30}),
// against a MongoDB server. The server does not parse mongosh syntax, so each
// statement becomes the mongo-go-driver calls that do what it says.
package shell

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Client wraps a MongoDB client and provides query execution.
type Client struct {
	client *mongo.Client
}

// NewClient creates a client from an existing MongoDB client.
func NewClient(client *mongo.Client) *Client {
	return &Client{client: client}
}

// Result represents query execution results.
//
// The Value slice contains the operation's return data. The element type varies by operation:
//
//   - OpFind, OpAggregate, OpGetIndexes, OpGetCollectionInfos: each element is bson.D (document)
//   - OpFindOne, OpFindOneAndUpdate, OpFindOneAndReplace, OpFindOneAndDelete: 0 or 1 element of bson.D
//   - OpCountDocuments, OpEstimatedDocumentCount: single element of int64
//   - OpDistinct: elements are the distinct values (various types)
//   - OpShowDatabases, OpShowCollections, OpGetCollectionNames: each element is string
//   - OpInsertOne, OpInsertMany, OpUpdateOne, OpUpdateMany, OpReplaceOne, OpDeleteOne, OpDeleteMany: single bson.D with operation result
//   - OpCreateIndex: single element of string (index name)
//   - OpCreateIndexes: each element is string (index name)
//   - OpDropIndex, OpDropIndexes, OpCreateCollection, OpDropDatabase, OpRenameCollection: single bson.D with {ok: 1}
//   - OpDrop: single element of bool (true)
//   - OpDbStats, OpCollectionStats, OpServerStatus, OpServerBuildInfo, OpHostInfo, OpListCommands, OpValidate, OpRunCommand: single bson.D (command result)
//   - OpNoOp: empty Value (input was comment-only / whitespace-only)
//   - OpDbVersion: single element of string (version)
//   - OpDataSize, OpStorageSize, OpTotalIndexSize: single numeric value from collStats
//   - OpTotalSize: single int64 (storageSize + totalIndexSize)
//   - OpIsCapped: single element of bool
//   - OpLatencyStats: each element is bson.D (aggregation result)
type Result struct {
	Operation OperationType
	Value     []any
}

// executeConfig holds configuration for Execute.
type executeConfig struct {
	maxRows *int64
}

// ExecuteOption configures Execute behavior.
type ExecuteOption func(*executeConfig)

// WithMaxRows limits the maximum number of rows returned by find() and
// countDocuments() operations. If the query includes .limit(N), the effective
// limit is min(N, maxRows). Aggregate operations are not affected.
func WithMaxRows(n int64) ExecuteOption {
	return func(c *executeConfig) {
		c.maxRows = &n
	}
}

// Stream parses and executes a MongoDB shell statement and passes each value of
// its answer, as Result.Value describes them, to each. A find and an aggregate
// hold one batch of their cursor at a time; an error from each closes the
// cursor, ends the read and is returned as it is.
func (c *Client) Stream(ctx context.Context, database, statement string, each func(value any) error, opts ...ExecuteOption) error {
	cfg := &executeConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	op, err := parse(statement)
	if err != nil {
		return err
	}
	switch op.OpType {
	case OpFind:
		return streamFind(ctx, c.client, database, op, cfg.maxRows, each)
	case OpAggregate:
		return streamAggregate(ctx, c.client, database, op, each)
	}
	result, err := execute(ctx, c.client, database, op, statement, cfg.maxRows)
	if err != nil {
		return err
	}
	for _, value := range result.Value {
		if err := each(value); err != nil {
			return err
		}
	}
	return nil
}

// Execute parses and executes a MongoDB shell statement.
// Returns a Result containing the operation type and native Go values.
// Use Result.Operation to determine the expected type of elements in Result.Value.
func (c *Client) Execute(ctx context.Context, database, statement string, opts ...ExecuteOption) (*Result, error) {
	cfg := &executeConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	op, err := parse(statement)
	if err != nil {
		return nil, err
	}
	return execute(ctx, c.client, database, op, statement, cfg.maxRows)
}
