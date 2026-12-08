// Package analysis extracts structural information from parsed MongoDB
// statements and decides the statement an EXPLAIN request runs.
package analysis

import "github.com/bytebase/omni/mongo/ast"

// Operation classifies a MongoDB statement by its analytical behavior.
type Operation int

const (
	OpUnknown   Operation = iota
	OpFind                // find
	OpFindOne             // findOne
	OpAggregate           // aggregate
	OpCount               // countDocuments, estimatedDocumentCount, count
	OpDistinct            // distinct
	OpRead                // getIndexes, stats, storageSize, etc.
	OpWrite               // insertOne, updateMany, deleteOne, etc.
	OpAdmin               // createIndex, drop, renameCollection, etc.
	OpInfo                // show dbs, getCollectionNames, serverStatus, etc.
	OpExplain             // .explain() wrapped
)

// IsRead returns true for read operations (find, findOne, aggregate, count, distinct, read).
func (op Operation) IsRead() bool {
	switch op {
	case OpFind, OpFindOne, OpAggregate, OpCount, OpDistinct, OpRead:
		return true
	}
	return false
}

// IsWrite returns true for write operations.
func (op Operation) IsWrite() bool { return op == OpWrite }

// IsAdmin returns true for administrative operations.
func (op Operation) IsAdmin() bool { return op == OpAdmin }

// IsInfo returns true for informational/metadata operations.
func (op Operation) IsInfo() bool { return op == OpInfo }

// String returns a human-readable name for the operation.
func (op Operation) String() string {
	switch op {
	case OpFind:
		return "find"
	case OpFindOne:
		return "findOne"
	case OpAggregate:
		return "aggregate"
	case OpCount:
		return "count"
	case OpDistinct:
		return "distinct"
	case OpRead:
		return "read"
	case OpWrite:
		return "write"
	case OpAdmin:
		return "admin"
	case OpInfo:
		return "info"
	case OpExplain:
		return "explain"
	default:
		return "unknown"
	}
}

// StatementAnalysis is the result of analyzing a parsed MongoDB statement.
type StatementAnalysis struct {
	Operation  Operation
	MethodName string // original method name (e.g. "countDocuments" when Operation is OpCount)
	Collection string // target collection; empty for db-level/show commands
	// Predicates are the fields a read's conditions test: its filter, the
	// index bounds of a find, and before an aggregate's first unsupported
	// stage, each $match, window or fill partition and order, and join key.
	// They are sorted by Path, then Joins.
	Predicates []Predicate
	// OpaquePredicate is the operator, stage or variable through which a
	// condition may test a field Predicates do not name, such as
	// $where, $text, $jsonSchema, $redact, $function or $$ROOT; "" when there
	// is none.
	OpaquePredicate string
	PipelineStages  []string // aggregate only: stage names in order
	ShapePreserving bool     // true when all pipeline stages preserve document structure
	// UnsupportedStage is an aggregate's first stage that is neither
	// shape-preserving nor a join, and "projection" for a find or findOne
	// whose projection computes a field from the document.
	UnsupportedStage string
	Joins            []JoinInfo
	// Reads is every collection or view a read names: its target, the
	// collections its pipeline joins, unions or looks up, and those of
	// nested pipelines. A view stays a view; ExpandViews adds what it reads.
	// It is filled for a read method whatever Operation is, so a $out
	// aggregate or getSiblingDB chain, classified as a write, still names
	// what it reads. A write's target is not among them.
	Reads []Namespace
}

// Predicate is a field a condition tests.
type Predicate struct {
	// Path is the field's dotted path in the document the condition tests.
	Path string
	// Joins is how many of the statement's Joins precede the condition; the
	// document holds the "as" field of each, where a joined collection's
	// field is, such as the foreignField a $lookup matches.
	Joins int
}

// JoinInfo records a join extracted from a $lookup or $graphLookup pipeline stage.
type JoinInfo struct {
	Collection string // the "from" field
	AsField    string // the "as" field
}

// Analyze extracts structural information from a single parsed MongoDB AST node.
// Returns nil for unrecognizable nodes.
func Analyze(node ast.Node) *StatementAnalysis {
	if node == nil {
		return nil
	}
	switch n := node.(type) {
	case *ast.CollectionStatement:
		return analyzeCollection(n)
	case *ast.DatabaseStatement:
		return analyzeDatabase(n)
	case *ast.ShowCommand:
		return &StatementAnalysis{Operation: OpInfo, MethodName: "show"}
	case *ast.BulkStatement:
		return &StatementAnalysis{Operation: OpWrite, MethodName: "bulkOp", Collection: n.Collection}
	case *ast.RsStatement:
		return analyzeRs(n)
	case *ast.ShStatement:
		return analyzeSh(n)
	case *ast.EncryptionStatement:
		return analyzeEncryption(n)
	case *ast.PlanCacheStatement:
		return analyzePlanCache(n)
	case *ast.SpStatement:
		return analyzeSp(n)
	case *ast.ConnectionStatement:
		// Connection constructors (e.g. connect, Mongo) are not read/info/admin;
		// default to OpWrite to match existing Bytebase behavior for unclassified statements.
		return &StatementAnalysis{Operation: OpWrite, MethodName: n.Constructor}
	case *ast.NativeFunctionCall:
		// Native shell functions (e.g. load, sleep) are not read/info/admin;
		// default to OpWrite to match existing Bytebase behavior for unclassified statements.
		return &StatementAnalysis{Operation: OpWrite, MethodName: n.Name}
	}
	return nil
}

func analyzeDatabase(s *ast.DatabaseStatement) *StatementAnalysis {
	a := &StatementAnalysis{MethodName: s.Method}
	switch s.Method {
	case "dropDatabase", "createCollection", "createView",
		"createUser", "updateUser", "dropUser", "dropAllUsers",
		"grantRolesToUser", "revokeRolesFromUser",
		"createRole", "updateRole", "dropRole", "dropAllRoles",
		"grantPrivilegesToRole", "revokePrivilegesFromRole",
		"grantRolesToRole", "revokeRolesFromRole",
		"setProfilingLevel", "setLogLevel":
		a.Operation = OpAdmin
	case "getCollectionNames", "getCollectionInfos", "serverStatus",
		"serverBuildInfo", "version", "hostInfo", "getName",
		"listCommands", "stats",
		"printReplicationInfo", "printSecondaryReplicationInfo",
		"getProfilingStatus", "getLogComponents", "currentOp",
		"getUser", "getUsers", "getRole", "getRoles", "isMaster", "hello":
		a.Operation = OpInfo
	case "runCommand", "adminCommand":
		analyzeCommandInto(s.Args, a)
	case "getSiblingDB", "getMongo", "getCollection", "aggregate", "watch",
		"fsyncLock", "fsyncUnlock", "killOp":
		// A handle getter has no effect of its own but may be chained into
		// one, a database-level pipeline or change stream is not judged, and
		// the rest lock the server or kill an operation.
		a.Operation = OpWrite
	default:
		a.Operation = OpWrite
	}
	if a.Operation != OpAdmin && hasUnsafeStatementArgs(s) {
		a.Operation = OpWrite
	}
	switch s.Method {
	case "getSiblingDB":
		a.Reads = siblingReads(s)
	case "runCommand", "adminCommand":
		a.Reads = commandReads(s.Method, s.Args, "")
	case "aggregate":
		// A database-level pipeline reads no target, only what its
		// stages name.
		a.Reads = pipelineReads(aggregatePipeline(s.Args), "")
	}
	return a
}

func analyzeCommandInto(args []ast.Node, a *StatementAnalysis) {
	if len(args) == 0 {
		a.Operation = OpWrite
		return
	}
	doc, ok := args[0].(*ast.Document)
	if !ok || len(doc.Pairs) == 0 {
		a.Operation = OpWrite
		return
	}
	switch doc.Pairs[0].Key {
	case "find", "count", "distinct":
		a.Operation = OpRead
	case "aggregate":
		analyzeCommandAggregate(doc, a)
	case "serverStatus", "listCollections", "listIndexes", "listDatabases",
		"collStats", "dbStats", "hostInfo", "buildInfo", "connectionStatus",
		"ping", "hello", "isMaster":
		a.Operation = OpInfo
	case "create", "drop", "createIndexes", "dropIndexes", "renameCollection", "collMod":
		a.Operation = OpAdmin
	default:
		a.Operation = OpWrite
	}
}

func analyzeCommandAggregate(doc *ast.Document, a *StatementAnalysis) {
	if coll, ok := doc.Pairs[0].Value.(*ast.StringLiteral); ok {
		a.Collection = coll.Value
	}
	var pipelineNode ast.Node
	pipelineCount := 0
	for _, pair := range doc.Pairs[1:] {
		if pair.Key == "pipeline" {
			pipelineNode = pair.Value
			pipelineCount++
		}
	}
	if pipelineCount != 1 {
		a.Operation = OpWrite
		a.UnsupportedStage = "unknown"
		return
	}
	analyzePipelineInto([]ast.Node{pipelineNode}, a)
	if hasWriteOrUnknownStage(a) {
		a.Operation = OpWrite
		return
	}
	a.Operation = OpRead
}

func analyzeRs(s *ast.RsStatement) *StatementAnalysis {
	a := &StatementAnalysis{MethodName: s.MethodName}
	switch s.MethodName {
	case "status", "conf", "config", "printReplicationInfo", "printSecondaryReplicationInfo":
		a.Operation = OpInfo
	default:
		a.Operation = OpWrite
	}
	if hasUnsafeStatementArgs(s) {
		a.Operation = OpWrite
	}
	return a
}

func analyzeSh(s *ast.ShStatement) *StatementAnalysis {
	a := &StatementAnalysis{MethodName: s.MethodName}
	switch s.MethodName {
	case "status", "getBalancerState", "isBalancerRunning":
		a.Operation = OpInfo
	default:
		a.Operation = OpWrite
	}
	if hasUnsafeStatementArgs(s) {
		a.Operation = OpWrite
	}
	return a
}

func analyzeEncryption(s *ast.EncryptionStatement) *StatementAnalysis {
	a := &StatementAnalysis{MethodName: s.Target}
	if len(s.ChainedMethods) > 0 {
		last := s.ChainedMethods[len(s.ChainedMethods)-1]
		a.MethodName = last.Name
		switch last.Name {
		case "getKey", "getKeyByAltName", "getKeys", "decrypt", "encrypt", "encryptExpression":
			a.Operation = OpInfo
		default:
			a.Operation = OpWrite
		}
	} else {
		a.Operation = OpWrite
	}
	return a
}

func analyzePlanCache(s *ast.PlanCacheStatement) *StatementAnalysis {
	a := &StatementAnalysis{
		MethodName: "getPlanCache",
		Collection: s.Collection,
	}
	if len(s.ChainedMethods) > 0 {
		last := s.ChainedMethods[len(s.ChainedMethods)-1]
		a.MethodName = last.Name
		switch last.Name {
		case "list", "help":
			a.Operation = OpInfo
		default:
			a.Operation = OpWrite
		}
	} else {
		a.Operation = OpWrite
	}
	return a
}

func analyzeSp(s *ast.SpStatement) *StatementAnalysis {
	a := &StatementAnalysis{MethodName: s.MethodName}
	if s.SubMethod != "" {
		switch s.SubMethod {
		case "stats", "sample":
			a.Operation = OpInfo
		default:
			a.Operation = OpWrite
		}
	} else {
		switch s.MethodName {
		case "listConnections", "listStreamProcessors":
			a.Operation = OpInfo
		default:
			a.Operation = OpWrite
		}
	}
	return a
}

// hasExplainCursor checks if any cursor method in the chain is "explain".
func hasExplainCursor(s *ast.CollectionStatement) bool {
	for _, cm := range s.CursorMethods {
		if cm.Method == "explain" {
			return true
		}
	}
	return false
}

func analyzeCollection(s *ast.CollectionStatement) *StatementAnalysis {
	a := &StatementAnalysis{
		MethodName: s.Method,
		Collection: s.Collection,
		Reads:      collectionReads("", s.Collection, s.Method, s.Args),
	}

	switch s.Method {
	case "find", "findOne":
		a.Operation = OpFind
		if s.Method == "findOne" {
			a.Operation = OpFindOne
		}
		p := newPredicates()
		p.addFind(s)
		p.store(a)
		if computesProjection(s) {
			a.UnsupportedStage = "projection"
		}
	case "aggregate":
		a.Operation = OpAggregate
		analyzePipelineInto(s.Args, a)
	case "countDocuments", "estimatedDocumentCount", "count":
		a.Operation = OpCount
	case "distinct":
		a.Operation = OpDistinct
	case "insertOne", "insertMany", "updateOne", "updateMany", "deleteOne", "deleteMany",
		"replaceOne", "findOneAndUpdate", "findOneAndReplace", "findOneAndDelete",
		"bulkWrite", "mapReduce":
		a.Operation = OpWrite
	case "createIndex", "createIndexes", "dropIndex", "dropIndexes", "drop",
		"renameCollection", "reIndex":
		a.Operation = OpAdmin
	case "validate":
		if validateMutates(s.Args) {
			a.Operation = OpWrite
		} else {
			a.Operation = OpRead
		}
	case "getIndexes", "getIndexKeys", "getIndexSpecs", "getIndices", "getSearchIndexes",
		"stats", "storageSize", "totalIndexSize", "totalSize", "dataSize",
		"latencyStats", "getShardDistribution", "isCapped", "exists",
		"getName", "getFullName":
		a.Operation = OpRead
	default:
		a.Operation = OpUnknown
	}

	if a.Operation != OpAdmin && hasUnsafeStatementArgs(s) {
		a.Operation = OpWrite
		a.Predicates = nil
		a.OpaquePredicate = ""
		a.ShapePreserving = false
	}

	// Only classify as OpExplain when the primary operation is read-only and
	// explainable; mutating methods (e.g. insertOne().explain(), drop().explain(),
	// or aggregate with $out/$merge) retain their mutating operation class.
	if (s.Explain || hasExplainCursor(s)) &&
		explainableMethods[s.Method] &&
		a.Operation != OpWrite &&
		(a.Operation != OpAggregate || !hasWriteOrUnknownStage(a)) {
		return &StatementAnalysis{
			Operation:  OpExplain,
			MethodName: s.Method,
			Collection: s.Collection,
			Reads:      a.Reads,
		}
	}

	return a
}

// computesProjection reports whether a find or findOne projection, its second
// argument or a projection() cursor method, may compute a field from the
// document rather than only include or exclude one.
func computesProjection(s *ast.CollectionStatement) bool {
	if len(s.Args) > 1 && readsDocument(s.Args[1]) {
		return true
	}
	for _, cm := range s.CursorMethods {
		if cm.Method == "projection" && readsDocument(&ast.Array{Elements: cm.Args}) {
			return true
		}
	}
	return false
}

// validateMutates reports whether db.coll.validate(args...) enables repair
// (which can modify indexes and remove corrupt documents) or passes options
// that cannot be verified as read-only.
func validateMutates(args []ast.Node) bool {
	if len(args) == 0 {
		return false
	}
	if len(args) > 1 {
		return true
	}
	switch arg := args[0].(type) {
	case *ast.BoolLiteral:
		// Legacy db.coll.validate(full) boolean shorthand does not enable repair.
		return false
	case *ast.Document:
		for _, pair := range arg.Pairs {
			if pair.Key == "repair" {
				b, ok := pair.Value.(*ast.BoolLiteral)
				if !ok || b.Value {
					return true
				}
			}
		}
		return false
	default:
		return true
	}
}
