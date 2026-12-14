package shell

import "go.mongodb.org/mongo-driver/v2/bson"

// OperationType represents the type of MongoDB operation.
type OperationType int

const (
	OpUnknown OperationType = iota
	// OpNoOp represents an input that contains no executable statements
	// (e.g., the entire input is a JS comment or whitespace). Executors
	// return an empty Result for OpNoOp without contacting the server.
	OpNoOp
	OpFind
	OpFindOne
	OpAggregate
	OpShowDatabases
	OpShowCollections
	OpGetCollectionNames
	OpGetCollectionInfos
	OpGetIndexes
	OpCountDocuments
	OpEstimatedDocumentCount
	OpDistinct
	// Write Operations
	OpInsertOne
	OpInsertMany
	OpUpdateOne
	OpUpdateMany
	OpReplaceOne
	OpDeleteOne
	OpDeleteMany
	OpFindOneAndUpdate
	OpFindOneAndReplace
	OpFindOneAndDelete
	// Administrative Operations
	OpCreateIndex
	OpCreateIndexes
	OpDropIndex
	OpDropIndexes
	OpDrop
	OpCreateCollection
	OpDropDatabase
	OpRenameCollection
	// Database Information
	OpDbStats
	OpCollectionStats
	OpServerStatus
	OpServerBuildInfo
	OpDbVersion
	OpHostInfo
	OpListCommands
	OpRunCommand
	// Collection Information
	OpDataSize
	OpStorageSize
	OpTotalIndexSize
	OpTotalSize
	OpIsCapped
	OpValidate
	OpLatencyStats
)

// operation represents a parsed MongoDB operation.
type operation struct {
	OpType     OperationType
	Collection string
	Filter     bson.D
	// Read operation options (find, findOne)
	Sort       bson.D
	Limit      *int64
	Skip       *int64
	Projection bson.D
	// Index scan bounds and query options
	Hint      any    // string (index name) or document (index spec)
	Max       bson.D // upper bound for index scan
	Min       bson.D // lower bound for index scan
	MaxTimeMS *int64 // max execution time in milliseconds
	// Aggregation pipeline
	Pipeline bson.A
	// distinct field name
	DistinctField string
	// getCollectionInfos options
	NameOnly              *bool
	AuthorizedCollections *bool

	// Write operation fields
	Document       bson.D   // insertOne document
	Documents      []bson.D // insertMany documents
	Update         any      // update document or pipeline (bson.D or bson.A)
	Replacement    bson.D   // replaceOne replacement document
	Upsert         *bool    // upsert option for update/replace operations
	ReturnDocument *string  // "before" or "after" for findOneAnd* operations

	// Additional write operation options
	Ordered                  *bool  // insertMany ordered option
	Collation                bson.D // collation settings for string comparison
	ArrayFilters             bson.A // array element filters for update operations
	Let                      bson.D // variables for aggregation expressions
	BypassDocumentValidation *bool  // bypass schema validation
	Comment                  any    // comment for server logs/profiling
	WriteConcern             bson.D // write concern settings (w, j, wtimeout)

	// Administrative operation fields
	IndexKeys   bson.D   // createIndex key specification
	IndexName   string   // dropIndex index name (or createIndex name option)
	IndexNames  []string // dropIndexes array of index names
	NewName     string   // renameCollection new collection name
	DropTarget  *bool    // renameCollection dropTarget option
	IndexUnique *bool    // createIndex unique option
	IndexSparse *bool    // createIndex sparse option
	IndexTTL    *int32   // createIndex expireAfterSeconds option
	IndexSpecs  []bson.D // createIndexes array of index specifications

	// createCollection options
	Capped           *bool  // createCollection capped option
	CollectionSize   *int64 // createCollection size option (for capped)
	CollectionMax    *int64 // createCollection max option (for capped)
	ValidationLevel  string // createCollection validationLevel option
	ValidationAction string // createCollection validationAction option
	Validator        bson.D // createCollection validator option

	// runCommand
	Command bson.D // runCommand body

	// explain — when non-nil, the operation runs as a server "explain" wrapper
	// at this verbosity instead of executing for real. Set either by an
	// explicit .explain([verbosity]) cursor terminator or by aggregate's
	// {explain: true} option. Resolved into an OpRunCommand after parsing.
	Explain *string
}
