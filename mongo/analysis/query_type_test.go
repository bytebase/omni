package analysis

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mongo/parser"
)

func TestClassifyStatement(t *testing.T) {
	tests := []struct {
		name      string
		statement string
		want      analysis.QueryType
	}{
		// Select commands.
		{name: "find", statement: `db.users.find({})`, want: analysis.Select},
		{name: "findOne", statement: `db.users.findOne({name: "John"})`, want: analysis.Select},
		{name: "count", statement: `db.users.count({})`, want: analysis.Select},
		{name: "countDocuments", statement: `db.users.countDocuments({})`, want: analysis.Select},
		{name: "estimatedDocumentCount", statement: `db.users.estimatedDocumentCount()`, want: analysis.Select},
		{name: "distinct", statement: `db.users.distinct("name")`, want: analysis.Select},
		{name: "aggregate without $out/$merge", statement: `db.users.aggregate([{$match: {}}])`, want: analysis.Select},
		{name: "aggregate with $project read-only", statement: `db.users.aggregate([{$project: {name: 1}}])`, want: analysis.Select},
		{name: "find with trailing semicolon", statement: `db.users.find({});`, want: analysis.Select},

		// DML commands.
		{name: "insertOne", statement: `db.users.insertOne({name: "John"})`, want: analysis.DML},
		{name: "insertMany", statement: `db.users.insertMany([{a: 1}, {a: 2}])`, want: analysis.DML},
		{name: "updateOne", statement: `db.users.updateOne({}, {$set: {a: 1}})`, want: analysis.DML},
		{name: "updateMany", statement: `db.users.updateMany({}, {$set: {a: 1}})`, want: analysis.DML},
		{name: "deleteOne", statement: `db.users.deleteOne({})`, want: analysis.DML},
		{name: "deleteMany", statement: `db.users.deleteMany({})`, want: analysis.DML},
		{name: "replaceOne", statement: `db.users.replaceOne({a: 1}, {a: 2})`, want: analysis.DML},
		{name: "findOneAndUpdate", statement: `db.users.findOneAndUpdate({}, {$set: {a: 1}})`, want: analysis.DML},
		{name: "findOneAndReplace", statement: `db.users.findOneAndReplace({a: 1}, {a: 2})`, want: analysis.DML},
		{name: "findOneAndDelete", statement: `db.users.findOneAndDelete({a: 1})`, want: analysis.DML},
		{name: "bulkWrite", statement: `db.users.bulkWrite([{insertOne: {document: {a: 1}}}])`, want: analysis.DML},

		// Aggregate with $out / $merge (including after non-shape-preserving stages) and dynamic pipelines.
		{name: "aggregate with $out", statement: `db.users.aggregate([{$match: {}}, {$out: "output"}])`, want: analysis.DML},
		{name: "aggregate with $merge", statement: `db.users.aggregate([{$match: {}}, {$merge: {into: "output"}}])`, want: analysis.DML},
		{name: "aggregate with $project then $out", statement: `db.users.aggregate([{$project: {name: 1}}, {$out: "output"}])`, want: analysis.DML},
		{name: "aggregate with $group then $merge", statement: `db.users.aggregate([{$group: {_id: "$k"}}, {$merge: {into: "output"}}])`, want: analysis.DML},
		{name: "aggregate with pipeline $lookup then $out", statement: `db.users.aggregate([{$lookup: {from: "orders", pipeline: [{$match: {}}], as: "o"}}, {$out: "output"}])`, want: analysis.DML},
		{name: "aggregate with dynamic pipeline variable", statement: `db.users.aggregate(pipelineVar)`, want: analysis.DML},
		{name: "aggregate with dynamic stage after $project", statement: `db.users.aggregate([{$project: {name: 1}}, dynamicStage])`, want: analysis.DML},
		{name: "aggregate with multi-key stage doc", statement: `db.users.aggregate([{$match: {}, $out: "output"}])`, want: analysis.DML},
		{name: "aggregate with identity-escaped $out", statement: `db.users.aggregate([{"$\out": "output"}])`, want: analysis.DML},
		{name: "aggregate with braced unicode $out", statement: `db.users.aggregate([{"$\u{6f}ut": "output"}])`, want: analysis.DML},
		{name: "aggregate with octal-escaped $out", statement: `db.users.aggregate([{"$\157ut": "output"}])`, want: analysis.DML},
		{name: "aggregate with line-continuation $out", statement: "db.users.aggregate([{\"$\\\nout\": \"output\"}])", want: analysis.DML},
		{name: "aggregate with identity-escaped $merge", statement: `db.users.aggregate([{"$\merge": {into: "output"}}])`, want: analysis.DML},

		// DDL commands.
		{name: "createCollection", statement: `db.createCollection("test")`, want: analysis.DDL},
		{name: "createView", statement: `db.createView("v", "users", [])`, want: analysis.DDL},
		{name: "dropDatabase", statement: `db.dropDatabase()`, want: analysis.DDL},
		{name: "drop collection", statement: `db.users.drop()`, want: analysis.DDL},
		{name: "createIndex", statement: `db.users.createIndex({name: 1})`, want: analysis.DDL},
		{name: "createIndexes", statement: `db.users.createIndexes([{key: {name: 1}}])`, want: analysis.DDL},
		{name: "dropIndex", statement: `db.users.dropIndex("name_1")`, want: analysis.DDL},
		{name: "dropIndexes", statement: `db.users.dropIndexes()`, want: analysis.DDL},
		{name: "renameCollection", statement: `db.users.renameCollection("newName")`, want: analysis.DDL},
		{name: "reIndex", statement: `db.users.reIndex()`, want: analysis.DDL},

		// Info commands (SelectInfoSchema).
		{name: "show dbs", statement: `show dbs`, want: analysis.SelectInfoSchema},
		{name: "show collections", statement: `show collections`, want: analysis.SelectInfoSchema},
		{name: "getCollectionNames", statement: `db.getCollectionNames()`, want: analysis.SelectInfoSchema},
		{name: "getCollectionInfos", statement: `db.getCollectionInfos()`, want: analysis.SelectInfoSchema},
		{name: "db.stats()", statement: `db.stats()`, want: analysis.SelectInfoSchema},
		{name: "db.getName()", statement: `db.getName()`, want: analysis.SelectInfoSchema},
		{name: "collection stats", statement: `db.users.stats()`, want: analysis.SelectInfoSchema},
		{name: "serverStatus", statement: `db.serverStatus()`, want: analysis.SelectInfoSchema},
		{name: "serverBuildInfo", statement: `db.serverBuildInfo()`, want: analysis.SelectInfoSchema},
		{name: "db.version()", statement: `db.version()`, want: analysis.SelectInfoSchema},
		{name: "hostInfo", statement: `db.hostInfo()`, want: analysis.SelectInfoSchema},
		{name: "listCommands", statement: `db.listCommands()`, want: analysis.SelectInfoSchema},
		{name: "getIndexes", statement: `db.users.getIndexes()`, want: analysis.SelectInfoSchema},
		{name: "dataSize", statement: `db.users.dataSize()`, want: analysis.SelectInfoSchema},
		{name: "storageSize", statement: `db.users.storageSize()`, want: analysis.SelectInfoSchema},
		{name: "totalIndexSize", statement: `db.users.totalIndexSize()`, want: analysis.SelectInfoSchema},
		{name: "totalSize", statement: `db.users.totalSize()`, want: analysis.SelectInfoSchema},
		{name: "isCapped", statement: `db.users.isCapped()`, want: analysis.SelectInfoSchema},
		{name: "getIndexKeys", statement: `db.users.getIndexKeys()`, want: analysis.SelectInfoSchema},
		{name: "getIndexSpecs", statement: `db.users.getIndexSpecs()`, want: analysis.SelectInfoSchema},
		{name: "getIndices", statement: `db.users.getIndices()`, want: analysis.SelectInfoSchema},
		{name: "getSearchIndexes", statement: `db.users.getSearchIndexes("idx")`, want: analysis.SelectInfoSchema},
		{name: "exists", statement: `db.users.exists()`, want: analysis.SelectInfoSchema},
		{name: "getName", statement: `db.users.getName()`, want: analysis.SelectInfoSchema},
		{name: "getFullName", statement: `db.users.getFullName()`, want: analysis.SelectInfoSchema},
		{name: "isCapped with unsafe argument", statement: `db.users.isCapped({x: db.dropDatabase()})`, want: analysis.DML},
		{name: "validate", statement: `db.users.validate()`, want: analysis.SelectInfoSchema},
		{name: "validate full true", statement: `db.users.validate({full: true})`, want: analysis.SelectInfoSchema},
		{name: "validate legacy bool", statement: `db.users.validate(true)`, want: analysis.SelectInfoSchema},
		{name: "validate repair false", statement: `db.logs.validate({repair: false})`, want: analysis.SelectInfoSchema},
		{name: "validate repair true", statement: `db.logs.validate({repair: true})`, want: analysis.DML},
		{name: "validate identity-escaped repair true", statement: `db.logs.validate({"rep\air": true})`, want: analysis.DML},
		{name: "validate octal-escaped repair true", statement: `db.logs.validate({"rep\141ir": true})`, want: analysis.DML},
		{name: "validate repair truthy number", statement: `db.logs.validate({repair: 1})`, want: analysis.DML},
		{name: "validate repair variable", statement: `db.logs.validate({repair: doRepair})`, want: analysis.DML},
		{name: "validate options variable", statement: `db.logs.validate(opts)`, want: analysis.DML},
		{name: "validate extra argument", statement: `db.logs.validate({full: true}, extra)`, want: analysis.DML},
		{name: "latencyStats", statement: `db.users.latencyStats()`, want: analysis.SelectInfoSchema},
		{name: "getShardDistribution", statement: `db.users.getShardDistribution()`, want: analysis.SelectInfoSchema},

		// Safe BSON constructors vs mutating/unrecognized calls inside arguments.
		{name: "find with ObjectId and ISODate", statement: `db.users.find({_id: ObjectId("507f1f77bcf86cd799439011"), ts: ISODate("2024-01-01")})`, want: analysis.Select},
		{name: "find with static BSON factory", statement: `db.users.find({bin: Binary.createFromBase64("AA=="), oid: ObjectId.createFromHexString("507f1f77bcf86cd799439011")})`, want: analysis.Select},
		{name: "find with EJSON.stringify safe forms", statement: `db.users.find({a: EJSON.stringify({k: 1}), b: EJSON.stringify({k: 1}, null, 2), c: EJSON.stringify({k: 1}, ["k"]), d: EJSON.stringify({k: 1}, {relaxed: true})})`, want: analysis.Select},
		{name: "find with safe JS primitive constants", statement: `db.users.find({a: undefined, b: NaN, c: Infinity})`, want: analysis.Select},
		{name: "find with EJSON.stringify replacer callback", statement: `db.users.find({x: EJSON.stringify({a: 1}, mutatingCallback)})`, want: analysis.DML},
		{name: "find with EJSON.stringify toJSON callback", statement: `db.users.find({x: EJSON.stringify({toJSON: mutatingCallback})})`, want: analysis.DML},
		{name: "find with Date.parse toString callback", statement: `db.users.find({x: Date.parse({toString: mutatingCallback})})`, want: analysis.DML},
		{name: "find with RegExp toString callback", statement: `db.users.find({x: RegExp({toString: mutatingCallback})})`, want: analysis.DML},
		{name: "find with toBSON callback", statement: `db.users.find({x: {toBSON: mutatingCallback}})`, want: analysis.DML},
		{name: "runCommand with escaped aggregate and $out", statement: `db.runCommand({"agg\regate": "users", "pip\eline": [{"$\out": "output"}], cursor: {}})`, want: analysis.DML},
		{name: "find with nested deleteMany in filter", statement: `db.users.find({deleted: db.getCollection("audit").deleteMany({})})`, want: analysis.DML},
		{name: "find with nested mutation inside ObjectId arg", statement: `db.users.find({_id: ObjectId(db.dropDatabase())})`, want: analysis.DML},
		{name: "find with mutation hidden before static factory", statement: `db.users.find({_id: ObjectId(db.dropDatabase()).createFromHexString("507f1f77bcf86cd799439011")})`, want: analysis.DML},
		{name: "find with unrecognized helper call", statement: `db.users.find({x: customHelper()})`, want: analysis.DML},
		{name: "find with mutation in cursor modifier", statement: `db.users.find({}).sort({a: db.getCollection("users").drop()})`, want: analysis.DML},
		{name: "explain with mutation in filter", statement: `db.users.explain().find({x: db.getCollection("audit").deleteMany({})})`, want: analysis.DML},
		{name: "explain suffix with mutation in filter", statement: `db.users.find({x: db.getCollection("audit").deleteMany({})}).explain()`, want: analysis.DML},
		{name: "aggregate with mutation in stage", statement: `db.users.aggregate([{$match: {x: db.getCollection("audit").deleteMany({})}}])`, want: analysis.DML},
		{name: "runCommand find with mutation in filter", statement: `db.runCommand({find: "users", filter: {x: db.getCollection("audit").deleteMany({})}})`, want: analysis.DML},
		{name: "db.stats with mutation in arg", statement: `db.stats({scale: db.dropDatabase()})`, want: analysis.DML},
		{name: "db.stats with chained call", statement: `db.stats().drop()`, want: analysis.DML},
		{name: "rs.status with mutation in arg", statement: `rs.status(db.dropDatabase())`, want: analysis.DML},
		{name: "sh.status with mutation in arg", statement: `sh.status(db.dropDatabase())`, want: analysis.DML},

		// Safe cursor chains vs callback-taking or post-terminal chained methods.
		{name: "find with safe cursor chain and toArray", statement: `db.users.find({}).sort({a: 1}).limit(10).toArray()`, want: analysis.Select},
		{name: "aggregate with safe toArray terminal", statement: `db.users.aggregate([{$match: {}}]).toArray()`, want: analysis.Select},
		{name: "distinct with explain suffix", statement: `db.users.distinct("name").explain()`, want: analysis.Explain},
		{name: "find with forEach callback", statement: `db.users.find({}).forEach(mutatingCallback)`, want: analysis.DML},
		{name: "find with map callback", statement: `db.users.find({}).map(mutatingCallback)`, want: analysis.DML},
		{name: "find with toArray then array sort callback", statement: `db.users.find({}).toArray().sort(eval)`, want: analysis.DML},
		{name: "find with toArray then forEach", statement: `db.users.find({}).toArray().forEach(eval)`, want: analysis.DML},
		{name: "distinct with forEach eval", statement: `db.users.distinct("script").forEach(eval)`, want: analysis.DML},
		{name: "distinct with array sort callback", statement: `db.users.distinct("script").sort(eval)`, want: analysis.DML},
		{name: "aggregate with forEach callback", statement: `db.users.aggregate([{$match: {}}]).forEach(eval)`, want: analysis.DML},
		{name: "explain prefix find with forEach callback", statement: `db.users.explain().find({}).forEach(eval)`, want: analysis.DML},
		{name: "find with explain then chained call", statement: `db.users.find({}).explain().forEach(eval)`, want: analysis.DML},
		{name: "findOne with chained method", statement: `db.users.findOne({}).forEach(eval)`, want: analysis.DML},

		// Explain.
		{name: "find with explain suffix", statement: `db.users.find({}).explain()`, want: analysis.Explain},
		{name: "find with sort and explain suffix", statement: `db.users.find({}).sort({a: 1}).explain()`, want: analysis.Explain},
		{name: "explain prefix with find", statement: `db.users.explain().find({})`, want: analysis.Explain},
		{name: "aggregate read-only with explain suffix", statement: `db.users.aggregate([{$match: {}}]).explain()`, want: analysis.Explain},
		{name: "explain prefix with read-only aggregate", statement: `db.users.explain().aggregate([{$match: {}}])`, want: analysis.Explain},
		{name: "insertOne with explain suffix retains DML", statement: `db.users.insertOne({name: "x"}).explain()`, want: analysis.DML},
		{name: "drop with explain suffix retains DDL", statement: `db.users.drop().explain()`, want: analysis.DDL},
		{name: "aggregate $out with explain suffix retains DML", statement: `db.users.aggregate([{$out: "output"}]).explain()`, want: analysis.DML},
		{name: "explain prefix with deleteOne retains DML", statement: `db.users.explain().deleteOne({})`, want: analysis.DML},
		{name: "explain prefix with drop retains DDL", statement: `db.users.explain().drop()`, want: analysis.DDL},
		{name: "explain prefix with aggregate $merge retains DML", statement: `db.users.explain().aggregate([{$merge: {into: "output"}}])`, want: analysis.DML},
		{name: "unknown method with explain suffix retains DML", statement: `db.users.someUnknownMethod().explain()`, want: analysis.DML},

		// Bulk operations.
		{name: "initializeOrderedBulkOp", statement: `db.users.initializeOrderedBulkOp().insert({a: 1}).execute()`, want: analysis.DML},

		// RS statements.
		{name: "rs.status()", statement: `rs.status()`, want: analysis.SelectInfoSchema},
		{name: "rs.conf()", statement: `rs.conf()`, want: analysis.SelectInfoSchema},
		{name: "rs.config()", statement: `rs.config()`, want: analysis.SelectInfoSchema},
		{name: "rs.printReplicationInfo()", statement: `rs.printReplicationInfo()`, want: analysis.SelectInfoSchema},
		{name: "rs.printSecondaryReplicationInfo()", statement: `rs.printSecondaryReplicationInfo()`, want: analysis.SelectInfoSchema},
		{name: "rs.initiate()", statement: `rs.initiate()`, want: analysis.DML},
		{name: "rs.help()", statement: `rs.help()`, want: analysis.DML},

		// SH statements.
		{name: "sh.status()", statement: `sh.status()`, want: analysis.SelectInfoSchema},
		{name: "sh.getBalancerState()", statement: `sh.getBalancerState()`, want: analysis.SelectInfoSchema},
		{name: "sh.isBalancerRunning()", statement: `sh.isBalancerRunning()`, want: analysis.SelectInfoSchema},
		{name: "sh.addShard()", statement: `sh.addShard("host:27017")`, want: analysis.DML},
		{name: "sh.help()", statement: `sh.help()`, want: analysis.DML},

		// runCommand and adminCommand.
		{name: "runCommand find", statement: `db.runCommand({find: "users"})`, want: analysis.Select},
		{name: "runCommand aggregate read-only", statement: `db.runCommand({aggregate: "users", pipeline: [{$match: {}}, {$project: {name: 1}}], cursor: {}})`, want: analysis.Select},
		{name: "runCommand aggregate $out", statement: `db.runCommand({aggregate: "users", pipeline: [{$out: "output"}], cursor: {}})`, want: analysis.DML},
		{name: "runCommand aggregate $project then $merge", statement: `db.runCommand({aggregate: "users", pipeline: [{$project: {name: 1}}, {$merge: {into: "output"}}], cursor: {}})`, want: analysis.DML},
		{name: "runCommand aggregate dynamic pipeline", statement: `db.runCommand({aggregate: "users", pipeline: myPipeline, cursor: {}})`, want: analysis.DML},
		{name: "runCommand aggregate missing pipeline", statement: `db.runCommand({aggregate: "users", cursor: {}})`, want: analysis.DML},
		{name: "runCommand insert", statement: `db.runCommand({insert: "users", documents: [{a: 1}]})`, want: analysis.DML},
		{name: "runCommand create", statement: `db.runCommand({create: "newColl"})`, want: analysis.DDL},
		{name: "runCommand serverStatus", statement: `db.runCommand({serverStatus: 1})`, want: analysis.SelectInfoSchema},
		{name: "runCommand ping", statement: `db.runCommand({ping: 1})`, want: analysis.SelectInfoSchema},
		{name: "runCommand hello", statement: `db.runCommand({hello: 1})`, want: analysis.SelectInfoSchema},
		{name: "adminCommand isMaster", statement: `db.adminCommand({isMaster: 1})`, want: analysis.SelectInfoSchema},
		{name: "adminCommand find", statement: `db.adminCommand({find: "users"})`, want: analysis.Select},
		{name: "adminCommand aggregate read-only", statement: `db.adminCommand({aggregate: 1, pipeline: [{$currentOp: {}}], cursor: {}})`, want: analysis.Select},
		{name: "adminCommand aggregate $out", statement: `db.adminCommand({aggregate: "users", pipeline: [{$out: "output"}], cursor: {}})`, want: analysis.DML},
		{name: "adminCommand aggregate $merge", statement: `db.adminCommand({aggregate: "users", pipeline: [{$merge: {into: "output"}}], cursor: {}})`, want: analysis.DML},
		{name: "adminCommand insert", statement: `db.adminCommand({insert: "users", documents: [{a: 1}]})`, want: analysis.DML},
		{name: "adminCommand create", statement: `db.adminCommand({create: "newColl"})`, want: analysis.DDL},
		{name: "adminCommand serverStatus", statement: `db.adminCommand({serverStatus: 1})`, want: analysis.SelectInfoSchema},

		// Database methods the parser knows by name.
		{name: "createUser", statement: `db.createUser({user: "u", pwd: "p", roles: []})`, want: analysis.DDL},
		{name: "updateUser", statement: `db.updateUser("u", {roles: []})`, want: analysis.DDL},
		{name: "dropUser", statement: `db.dropUser("u")`, want: analysis.DDL},
		{name: "dropAllUsers", statement: `db.dropAllUsers()`, want: analysis.DDL},
		{name: "grantRolesToUser", statement: `db.grantRolesToUser("u", ["read"])`, want: analysis.DDL},
		{name: "revokeRolesFromUser", statement: `db.revokeRolesFromUser("u", ["read"])`, want: analysis.DDL},
		{name: "createRole", statement: `db.createRole({role: "r", privileges: [], roles: []})`, want: analysis.DDL},
		{name: "updateRole", statement: `db.updateRole("r", {roles: []})`, want: analysis.DDL},
		{name: "dropRole", statement: `db.dropRole("r")`, want: analysis.DDL},
		{name: "dropAllRoles", statement: `db.dropAllRoles()`, want: analysis.DDL},
		{name: "grantPrivilegesToRole", statement: `db.grantPrivilegesToRole("r", [])`, want: analysis.DDL},
		{name: "revokePrivilegesFromRole", statement: `db.revokePrivilegesFromRole("r", [])`, want: analysis.DDL},
		{name: "grantRolesToRole", statement: `db.grantRolesToRole("r", ["read"])`, want: analysis.DDL},
		{name: "revokeRolesFromRole", statement: `db.revokeRolesFromRole("r", ["read"])`, want: analysis.DDL},
		{name: "setProfilingLevel", statement: `db.setProfilingLevel(1)`, want: analysis.DDL},
		{name: "setLogLevel", statement: `db.setLogLevel(1, "query")`, want: analysis.DDL},
		{name: "getProfilingStatus", statement: `db.getProfilingStatus()`, want: analysis.SelectInfoSchema},
		{name: "getLogComponents", statement: `db.getLogComponents()`, want: analysis.SelectInfoSchema},
		{name: "currentOp", statement: `db.currentOp()`, want: analysis.SelectInfoSchema},
		{name: "getUser", statement: `db.getUser("u")`, want: analysis.SelectInfoSchema},
		{name: "getUsers", statement: `db.getUsers()`, want: analysis.SelectInfoSchema},
		{name: "getRole", statement: `db.getRole("r")`, want: analysis.SelectInfoSchema},
		{name: "getRoles", statement: `db.getRoles()`, want: analysis.SelectInfoSchema},
		{name: "isMaster", statement: `db.isMaster()`, want: analysis.SelectInfoSchema},
		{name: "hello", statement: `db.hello()`, want: analysis.SelectInfoSchema},
		{name: "db.printReplicationInfo()", statement: `db.printReplicationInfo()`, want: analysis.SelectInfoSchema},
		{name: "db.printSecondaryReplicationInfo()", statement: `db.printSecondaryReplicationInfo()`, want: analysis.SelectInfoSchema},
		{name: "currentOp with chained call", statement: `db.currentOp().forEach(eval)`, want: analysis.DML},
		{name: "db.aggregate", statement: `db.aggregate([{$currentOp: {}}])`, want: analysis.DML},
		{name: "db.watch", statement: `db.watch()`, want: analysis.DML},
		{name: "fsyncLock", statement: `db.fsyncLock()`, want: analysis.DML},
		{name: "fsyncUnlock", statement: `db.fsyncUnlock()`, want: analysis.DML},
		{name: "killOp", statement: `db.killOp(1)`, want: analysis.DML},
		{name: "standalone getCollection", statement: `db.getCollection("users")`, want: analysis.DML},
		{name: "getSiblingDB", statement: `db.getSiblingDB("other")`, want: analysis.DML},

		// Unknown methods default to DML.
		{name: "unknown collection method", statement: `db.users.someUnknownMethod()`, want: analysis.DML},
		{name: "unknown db method", statement: `db.someUnknownDbMethod()`, want: analysis.DML},
		{name: "unknown db method named like an rs info method", statement: `db.status()`, want: analysis.DML},

		// Empty input defaults to DML with no error.
		{name: "empty input", statement: ``, want: analysis.DML},
		{name: "whitespace only", statement: "   \n\t  ", want: analysis.DML},
		{name: "semicolon only", statement: `;`, want: analysis.DML},
		{name: "comment only", statement: `// just a comment`, want: analysis.DML},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ClassifyStatement(tc.statement)
			if err != nil {
				t.Fatalf("ClassifyStatement(%q) unexpected error: %v", tc.statement, err)
			}
			if got != tc.want {
				t.Fatalf("ClassifyStatement(%q) = %v, want %v", tc.statement, got, tc.want)
			}
		})
	}
}

func TestClassifyStatementErrors(t *testing.T) {
	t.Run("incomplete find preserves parse error", func(t *testing.T) {
		got, err := ClassifyStatement(`db.users.find({`)
		if got != analysis.DML {
			t.Fatalf("ClassifyStatement = %v, want %v", got, analysis.DML)
		}
		var parseErr *parser.ParseError
		if !errors.As(err, &parseErr) {
			t.Fatalf("expected *parser.ParseError, got %T (%v)", err, err)
		}
		if parseErr.Position < 0 {
			t.Fatalf("expected non-negative ParseError.Position, got %d", parseErr.Position)
		}
	})

	t.Run("unparseable input preserves parse error", func(t *testing.T) {
		got, err := ClassifyStatement(`@@@###`)
		if got != analysis.DML {
			t.Fatalf("ClassifyStatement = %v, want %v", got, analysis.DML)
		}
		var parseErr *parser.ParseError
		if !errors.As(err, &parseErr) {
			t.Fatalf("expected *parser.ParseError, got %T (%v)", err, err)
		}
	})

	t.Run("multi-statement script returns error", func(t *testing.T) {
		got, err := ClassifyStatement(`db.users.find({}); db.users.drop()`)
		if got != analysis.DML {
			t.Fatalf("ClassifyStatement = %v, want %v", got, analysis.DML)
		}
		if err == nil {
			t.Fatalf("expected error for multi-statement input")
		}
	})
}

func TestQueryTypeOf(t *testing.T) {
	// Ensure QueryType is an alias for omni/analysis.QueryType.
	checkShared := func(qt analysis.QueryType) {
		if qt != analysis.Select {
			t.Fatalf("expected alias equality with analysis.Select, got %v", qt)
		}
	}
	checkShared(analysis.Select)

	tests := []struct {
		name string
		in   *StatementAnalysis
		want analysis.QueryType
	}{
		{name: "nil analysis", in: nil, want: analysis.DML},
		{name: "OpUnknown", in: &StatementAnalysis{Operation: OpUnknown}, want: analysis.DML},
		{name: "OpFind", in: &StatementAnalysis{Operation: OpFind, MethodName: "find"}, want: analysis.Select},
		{name: "OpFindOne", in: &StatementAnalysis{Operation: OpFindOne, MethodName: "findOne"}, want: analysis.Select},
		{name: "OpCount", in: &StatementAnalysis{Operation: OpCount, MethodName: "countDocuments"}, want: analysis.Select},
		{name: "OpDistinct", in: &StatementAnalysis{Operation: OpDistinct, MethodName: "distinct"}, want: analysis.Select},
		{name: "OpAggregate read", in: &StatementAnalysis{Operation: OpAggregate, PipelineStages: []string{"$match", "$project"}}, want: analysis.Select},
		{name: "OpAggregate $out", in: &StatementAnalysis{Operation: OpAggregate, PipelineStages: []string{"$match", "$out"}}, want: analysis.DML},
		{name: "OpAggregate $project then $out", in: &StatementAnalysis{Operation: OpAggregate, UnsupportedStage: "$project", PipelineStages: []string{"$project", "$out"}}, want: analysis.DML},
		{name: "OpAggregate $merge", in: &StatementAnalysis{Operation: OpAggregate, PipelineStages: []string{"$merge"}}, want: analysis.DML},
		{name: "OpAggregate unknown pipeline", in: &StatementAnalysis{Operation: OpAggregate, UnsupportedStage: "unknown"}, want: analysis.DML},
		{name: "OpAggregate unknown stage", in: &StatementAnalysis{Operation: OpAggregate, PipelineStages: []string{"$project", "unknown"}}, want: analysis.DML},
		{name: "OpRead collection metadata", in: &StatementAnalysis{Operation: OpRead, MethodName: "getIndexes"}, want: analysis.SelectInfoSchema},
		{name: "OpRead runCommand", in: &StatementAnalysis{Operation: OpRead, MethodName: "runCommand"}, want: analysis.Select},
		{name: "OpRead runCommand with $out stage", in: &StatementAnalysis{Operation: OpRead, MethodName: "runCommand", PipelineStages: []string{"$out"}}, want: analysis.DML},
		{name: "OpRead adminCommand", in: &StatementAnalysis{Operation: OpRead, MethodName: "adminCommand"}, want: analysis.Select},
		{name: "OpRead adminCommand with $merge stage", in: &StatementAnalysis{Operation: OpRead, MethodName: "adminCommand", PipelineStages: []string{"$merge"}}, want: analysis.DML},
		{name: "OpInfo show", in: &StatementAnalysis{Operation: OpInfo, MethodName: "show"}, want: analysis.SelectInfoSchema},
		{name: "OpInfo runCommand", in: &StatementAnalysis{Operation: OpInfo, MethodName: "runCommand"}, want: analysis.SelectInfoSchema},
		{name: "OpInfo adminCommand", in: &StatementAnalysis{Operation: OpInfo, MethodName: "adminCommand"}, want: analysis.SelectInfoSchema},
		{name: "OpInfo unknown method", in: &StatementAnalysis{Operation: OpInfo, MethodName: "customDbMethod"}, want: analysis.DML},
		{name: "OpWrite", in: &StatementAnalysis{Operation: OpWrite, MethodName: "insertOne"}, want: analysis.DML},
		{name: "OpAdmin", in: &StatementAnalysis{Operation: OpAdmin, MethodName: "createIndex"}, want: analysis.DDL},
		{name: "OpExplain", in: &StatementAnalysis{Operation: OpExplain, MethodName: "find"}, want: analysis.Explain},
		{name: "out of range operation", in: &StatementAnalysis{Operation: Operation(999)}, want: analysis.DML},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := QueryTypeOf(tc.in); got != tc.want {
				t.Fatalf("QueryTypeOf(%+v) = %v, want %v", tc.in, got, tc.want)
			}
			if got := tc.in.QueryType(); got != tc.want {
				t.Fatalf("(%+v).QueryType() = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
