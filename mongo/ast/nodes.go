// Package ast defines MongoDB (mongosh) parse tree node types.
package ast

// Loc represents a source location range (byte offsets).
type Loc struct {
	Start int // inclusive start byte offset
	End   int // exclusive end byte offset
}

// GetLoc makes every type that embeds Loc a Node.
func (l Loc) GetLoc() Loc { return l }

// Node is the interface implemented by all mongosh parse tree nodes.
type Node interface {
	// GetLoc returns the node's source range. A node type implements it by
	// embedding Loc.
	GetLoc() Loc
}

// ---------------------------------------------------------------------------
// Statement nodes — one per mongosh command family
// ---------------------------------------------------------------------------

// ShowCommand represents show dbs, show collections, show profile, show log <name>, etc.
type ShowCommand struct {
	Target string // e.g. "databases", "collections", "profile", "log"
	Arg    string // optional argument (e.g. log name in "show log global")
	Loc
}

// CollectionStatement represents db.collection.method().cursor()...
// This is the most complex and common statement type.
type CollectionStatement struct {
	Collection    string         // collection name
	CollectionLoc Loc            // location of the collection name token
	AccessMethod  string         // how the collection was accessed: "dot" or "getCollection"
	Method        string         // primary method name (find, insert, etc.)
	Args          []Node         // arguments to the primary method
	CursorMethods []CursorMethod // chained cursor modifiers (.sort, .limit, etc.)
	Explain       bool           // whether .explain() wraps the statement
	ExplainArgs   []Node         // arguments to explain()
	Loc
}

// DatabaseStatement represents db.method() calls (e.g. db.getCollectionNames()),
// optionally followed by chained method calls (e.g. db.aggregate([...]).toArray(),
// db.getSiblingDB("other").users.find()).
type DatabaseStatement struct {
	Method         string       // method name
	Args           []Node       // arguments
	ChainedMethods []MethodCall // optional chained method/property calls
	Loc
}

// BulkStatement represents db.collection.initializeOrderedBulkOp()/initializeUnorderedBulkOp() chains.
type BulkStatement struct {
	Collection   string          // collection name
	AccessMethod string          // how the collection was accessed: "dot" or "getCollection"
	Ordered      bool            // true for initializeOrderedBulkOp
	Operations   []BulkOperation // chained operations
	Loc
}

// ConnectionStatement represents Mongo(), connect(), db.getMongo() chains.
type ConnectionStatement struct {
	Constructor    string       // "Mongo", "connect", or "db.getMongo"
	Args           []Node       // arguments to the constructor
	ChainedMethods []MethodCall // chained methods
	Loc
}

// RsStatement represents rs.method() calls (replica set).
type RsStatement struct {
	MethodName string // method name
	Args       []Node // arguments
	Loc
}

// ShStatement represents sh.method() calls (sharding).
type ShStatement struct {
	MethodName string // method name
	Args       []Node // arguments
	Loc
}

// EncryptionStatement represents db.getMongo().getKeyVault()/getClientEncryption() chains.
type EncryptionStatement struct {
	Target         string       // "keyVault" or "clientEncryption"
	ChainedMethods []MethodCall // method chain after getKeyVault()/getClientEncryption()
	Loc
}

// PlanCacheStatement represents db.collection.getPlanCache() chains.
type PlanCacheStatement struct {
	Collection     string       // collection name
	AccessMethod   string       // how the collection was accessed: "dot" or "getCollection"
	ChainedMethods []MethodCall // plan cache method chain (clear, list, etc.)
	Loc
}

// SpStatement represents sp.method() or sp.x.method() calls (query planner).
type SpStatement struct {
	MethodName string // method name
	SubMethod  string // sub-method (e.g. "x" in sp.x.method())
	Args       []Node // arguments
	Loc
}

// NativeFunctionCall represents top-level mongosh functions: sleep(), load(), etc.
type NativeFunctionCall struct {
	Name string // function name
	Args []Node // arguments
	Loc
}

// ---------------------------------------------------------------------------
// Supporting types
// ---------------------------------------------------------------------------

// CursorMethod represents a chained cursor modifier like .sort({x:1}).
type CursorMethod struct {
	Method string // method name (sort, limit, skip, etc.)
	Args   []Node // arguments
	Loc    Loc
}

// MethodCall represents a method call with name and arguments.
type MethodCall struct {
	Name string // method name
	Args []Node // arguments
	Loc
}

// BulkOperation represents a single operation in a bulk chain.
type BulkOperation struct {
	Method string // operation name (insert, find, update, etc.)
	Args   []Node // arguments
	Loc    Loc
}

// ---------------------------------------------------------------------------
// Value / Expression nodes
// ---------------------------------------------------------------------------

// Document represents a JSON/BSON document literal { key: value, ... }.
type Document struct {
	Pairs []KeyValue
	Loc
}

// KeyValue represents a single key-value pair in a document.
type KeyValue struct {
	Key    string // field name
	KeyLoc Loc    // location of the key
	Value  Node   // value expression
}

// Array represents a JSON/BSON array literal [ ... ].
type Array struct {
	Elements []Node
	Loc
}

// StringLiteral represents a quoted string value.
type StringLiteral struct {
	Value string // the unescaped string content
	Loc
}

// NumberLiteral represents a numeric value (integer or float).
type NumberLiteral struct {
	Value   string // raw text of the number
	IsFloat bool   // true if the number contains a decimal point or exponent
	Loc
}

// BoolLiteral represents true or false.
type BoolLiteral struct {
	Value bool
	Loc
}

// NullLiteral represents null.
type NullLiteral struct {
	Loc
}

// RegexLiteral represents a /pattern/flags regular expression.
type RegexLiteral struct {
	Pattern string
	Flags   string
	Loc
}

// HelperCall represents a BSON helper like ObjectId("..."), NumberLong(1), etc.
type HelperCall struct {
	Name        string // helper name (ObjectId, NumberLong, etc.)
	Args        []Node // arguments
	ChainedCall bool   // true when a postfix .method() chain followed an earlier call (e.g. f(x).g(y))
	Loc
}

// Identifier represents an unquoted identifier or variable reference.
type Identifier struct {
	Name string
	Loc
}
