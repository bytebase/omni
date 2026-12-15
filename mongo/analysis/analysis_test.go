package analysis_test

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mongo/analysis"
	"github.com/bytebase/omni/mongo/parser"
)

func mustAnalyze(t *testing.T, input string) *analysis.StatementAnalysis {
	t.Helper()
	nodes, err := parser.Parse(input)
	if err != nil {
		t.Fatalf("Parse(%q): %v", input, err)
	}
	if len(nodes) != 1 {
		t.Fatalf("Parse(%q): got %d statements, want 1", input, len(nodes))
	}
	return analysis.Analyze(nodes[0])
}

// assertPredicateFields checks the paths of a statement's predicates, none of
// which follows a join.
func assertPredicateFields(t *testing.T, sa *analysis.StatementAnalysis, want []string) {
	t.Helper()
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if got := unjoinedPredicates(want); !slices.Equal(sa.Predicates, got) {
		t.Errorf("Predicates = %v, want %v", sa.Predicates, got)
	}
}

func unjoinedPredicates(paths []string) []analysis.Predicate {
	var predicates []analysis.Predicate
	for _, path := range slices.Sorted(slices.Values(paths)) {
		predicates = append(predicates, analysis.Predicate{Path: path})
	}
	return predicates
}

func TestOperationIsRead(t *testing.T) {
	tests := []struct {
		op   analysis.Operation
		want bool
	}{
		{analysis.OpFind, true},
		{analysis.OpFindOne, true},
		{analysis.OpAggregate, true},
		{analysis.OpCount, true},
		{analysis.OpDistinct, true},
		{analysis.OpRead, true},
		{analysis.OpWrite, false},
		{analysis.OpAdmin, false},
		{analysis.OpInfo, false},
		{analysis.OpExplain, false},
		{analysis.OpUnknown, false},
	}
	for _, tc := range tests {
		if got := tc.op.IsRead(); got != tc.want {
			t.Errorf("%v.IsRead() = %v, want %v", tc.op, got, tc.want)
		}
	}
}

func TestOperationString(t *testing.T) {
	tests := []struct {
		op   analysis.Operation
		want string
	}{
		{analysis.OpFind, "find"},
		{analysis.OpFindOne, "findOne"},
		{analysis.OpAggregate, "aggregate"},
		{analysis.OpCount, "count"},
		{analysis.OpDistinct, "distinct"},
		{analysis.OpRead, "read"},
		{analysis.OpWrite, "write"},
		{analysis.OpAdmin, "admin"},
		{analysis.OpInfo, "info"},
		{analysis.OpExplain, "explain"},
		{analysis.OpUnknown, "unknown"},
	}
	for _, tc := range tests {
		if got := tc.op.String(); got != tc.want {
			t.Errorf("%v.String() = %q, want %q", tc.op, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// Collection statement tests
// ---------------------------------------------------------------------------

func TestAnalyzeCollectionFind(t *testing.T) {
	sa := mustAnalyze(t, `db.users.find()`)
	if sa.Operation != analysis.OpFind {
		t.Errorf("Operation = %v, want OpFind", sa.Operation)
	}
	if sa.Collection != "users" {
		t.Errorf("Collection = %q, want %q", sa.Collection, "users")
	}
	if sa.MethodName != "find" {
		t.Errorf("MethodName = %q, want %q", sa.MethodName, "find")
	}
}

func TestAnalyzeCollectionFindOne(t *testing.T) {
	sa := mustAnalyze(t, `db.users.findOne()`)
	if sa.Operation != analysis.OpFindOne {
		t.Errorf("Operation = %v, want OpFindOne", sa.Operation)
	}
}

func TestAnalyzeCollectionAggregate(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate()`)
	if sa.Operation != analysis.OpAggregate {
		t.Errorf("Operation = %v, want OpAggregate", sa.Operation)
	}
}

func TestAnalyzeCollectionWrite(t *testing.T) {
	methods := []string{
		"insertOne", "insertMany", "updateOne", "updateMany",
		"deleteOne", "deleteMany", "replaceOne",
		"findOneAndUpdate", "findOneAndReplace", "findOneAndDelete",
	}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			sa := mustAnalyze(t, "db.users."+method+"({})")
			if sa.Operation != analysis.OpWrite {
				t.Errorf("%s: Operation = %v, want OpWrite", method, sa.Operation)
			}
			if sa.Collection != "users" {
				t.Errorf("%s: Collection = %q, want %q", method, sa.Collection, "users")
			}
		})
	}
}

func TestAnalyzeCollectionAdmin(t *testing.T) {
	methods := []string{
		"createIndex", "createIndexes", "dropIndex", "dropIndexes",
		"drop", "renameCollection",
	}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			sa := mustAnalyze(t, "db.users."+method+"({})")
			if sa.Operation != analysis.OpAdmin {
				t.Errorf("%s: Operation = %v, want OpAdmin", method, sa.Operation)
			}
		})
	}
}

func TestAnalyzeCollectionRead(t *testing.T) {
	methods := []string{
		"getIndexes", "stats", "storageSize",
		"dataSize", "totalIndexSize", "totalSize", "validate", "latencyStats",
		"isCapped", "getIndexKeys", "getIndexSpecs", "getIndices", "getSearchIndexes",
		"exists", "getName", "getFullName",
	}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			sa := mustAnalyze(t, "db.users."+method+"()")
			if sa.Operation != analysis.OpRead {
				t.Errorf("%s: Operation = %v, want OpRead", method, sa.Operation)
			}
		})
	}
}

func TestAnalyzeCollectionUnknown(t *testing.T) {
	for _, method := range []string{"someUnknownMethod"} {
		t.Run(method, func(t *testing.T) {
			sa := mustAnalyze(t, "db.users."+method+"()")
			if sa.Operation != analysis.OpUnknown {
				t.Errorf("%s: Operation = %v, want OpUnknown", method, sa.Operation)
			}
		})
	}
}

func TestAnalyzeCollectionCount(t *testing.T) {
	methods := []string{"countDocuments", "estimatedDocumentCount", "count"}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			sa := mustAnalyze(t, "db.users."+method+"()")
			if sa.Operation != analysis.OpCount {
				t.Errorf("%s: Operation = %v, want OpCount", method, sa.Operation)
			}
		})
	}
}

func TestAnalyzeCollectionDistinct(t *testing.T) {
	sa := mustAnalyze(t, `db.users.distinct("name")`)
	if sa.Operation != analysis.OpDistinct {
		t.Errorf("Operation = %v, want OpDistinct", sa.Operation)
	}
	if sa.MethodName != "distinct" {
		t.Errorf("MethodName = %q, want %q", sa.MethodName, "distinct")
	}
}

func TestAnalyzeCollectionExplain(t *testing.T) {
	for _, input := range []string{
		`db.users.explain().find()`,
		`db.users.find({}).explain()`,
		`db.users.find({}).sort({a: 1}).explain()`,
	} {
		t.Run(input, func(t *testing.T) {
			sa := mustAnalyze(t, input)
			if sa.Operation != analysis.OpExplain {
				t.Errorf("Operation = %v, want OpExplain", sa.Operation)
			}
			if sa.Collection != "users" {
				t.Errorf("Collection = %q, want %q", sa.Collection, "users")
			}
		})
	}
}

func TestAnalyzeCollectionGetCollection(t *testing.T) {
	sa := mustAnalyze(t, `db.getCollection("users").find()`)
	if sa.Operation != analysis.OpFind {
		t.Errorf("Operation = %v, want OpFind", sa.Operation)
	}
	if sa.Collection != "users" {
		t.Errorf("Collection = %q, want %q", sa.Collection, "users")
	}
}

// ---------------------------------------------------------------------------
// Predicate field extraction tests
// ---------------------------------------------------------------------------

func TestPredicateSimpleField(t *testing.T) {
	sa := mustAnalyze(t, `db.users.find({email: "alice@example.com"})`)
	assertPredicateFields(t, sa, []string{"email"})
}

func TestPredicateNestedDocument(t *testing.T) {
	sa := mustAnalyze(t, `db.users.find({contact: {phone: "123"}})`)
	assertPredicateFields(t, sa, []string{"contact", "contact.phone"})
}

func TestPredicateDotPathKey(t *testing.T) {
	sa := mustAnalyze(t, `db.users.findOne({"contact.phone": "123"})`)
	assertPredicateFields(t, sa, []string{"contact.phone"})
}

func TestPredicateLogicalOperators(t *testing.T) {
	sa := mustAnalyze(t, `db.users.find({
		$or: [{name: "alice"}, {email: "alice@example.com"}],
		$and: [{status: "active"}, {$nor: [{contact: {phone: "123"}}, {"profile.ssn": "456"}]}]
	})`)
	assertPredicateFields(t, sa, []string{"contact", "contact.phone", "email", "name", "profile.ssn", "status"})
}

func TestPredicateComparisonOperatorsSkipped(t *testing.T) {
	sa := mustAnalyze(t, `db.users.find({age: {$gt: 18, $lt: 65}})`)
	assertPredicateFields(t, sa, []string{"age"})
}

func TestPredicateNoArgs(t *testing.T) {
	sa := mustAnalyze(t, `db.users.find()`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if sa.Predicates != nil {
		t.Errorf("Predicates = %v, want nil", sa.Predicates)
	}
}

func TestPredicateFindOneFields(t *testing.T) {
	sa := mustAnalyze(t, `db.users.findOne({name: "alice", age: 30})`)
	assertPredicateFields(t, sa, []string{"age", "name"})
}

// ---------------------------------------------------------------------------
// Pipeline analysis tests
// ---------------------------------------------------------------------------

func TestPipelineShapePreserving(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([
		{$match: {name: "alice"}},
		{$sort: {name: 1}},
		{$limit: 10}
	])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if !sa.ShapePreserving {
		t.Error("ShapePreserving = false, want true")
	}
	want := []string{"$match", "$sort", "$limit"}
	if !slices.Equal(sa.PipelineStages, want) {
		t.Errorf("PipelineStages = %v, want %v", sa.PipelineStages, want)
	}
	assertPredicateFields(t, sa, []string{"name"})
}

func TestPipelineUnsupportedGroup(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([{$group: {_id: "$name"}}])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if sa.ShapePreserving {
		t.Error("ShapePreserving = true, want false")
	}
	if sa.UnsupportedStage != "$group" {
		t.Errorf("UnsupportedStage = %q, want %q", sa.UnsupportedStage, "$group")
	}
}

func TestPipelineUnsupportedProject(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([{$match: {status: "active"}}, {$project: {name: 1}}])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if sa.UnsupportedStage != "$project" {
		t.Errorf("UnsupportedStage = %q, want %q", sa.UnsupportedStage, "$project")
	}
}

func TestPipelineEmpty(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if !sa.ShapePreserving {
		t.Error("ShapePreserving = false, want true")
	}
	if sa.UnsupportedStage != "" {
		t.Errorf("UnsupportedStage = %q, want empty", sa.UnsupportedStage)
	}
}

func TestPipelineNoArgs(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate()`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if sa.Operation != analysis.OpAggregate {
		t.Errorf("Operation = %v, want OpAggregate", sa.Operation)
	}
}

func TestPipelineLookupSimple(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([
		{$lookup: {from: "orders", localField: "id", foreignField: "userId", as: "orders"}}
	])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if sa.UnsupportedStage != "" {
		t.Errorf("UnsupportedStage = %q, want empty", sa.UnsupportedStage)
	}
	if len(sa.Joins) != 1 {
		t.Fatalf("len(Joins) = %d, want 1", len(sa.Joins))
	}
	if sa.Joins[0].Collection != "orders" {
		t.Errorf("Joins[0].Collection = %q, want %q", sa.Joins[0].Collection, "orders")
	}
	if sa.Joins[0].AsField != "orders" {
		t.Errorf("Joins[0].AsField = %q, want %q", sa.Joins[0].AsField, "orders")
	}
}

func TestPipelineLookupPipelineForm(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([
		{$lookup: {from: "orders", let: {uid: "$id"}, pipeline: [{$match: {}}], as: "orders"}}
	])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if sa.UnsupportedStage != "$lookup" {
		t.Errorf("UnsupportedStage = %q, want %q", sa.UnsupportedStage, "$lookup")
	}
}

func TestPipelineGraphLookup(t *testing.T) {
	sa := mustAnalyze(t, `db.employees.aggregate([
		{$graphLookup: {from: "employees", startWith: "$managerId", connectFromField: "managerId", connectToField: "_id", as: "hierarchy"}}
	])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if len(sa.Joins) != 1 {
		t.Fatalf("len(Joins) = %d, want 1", len(sa.Joins))
	}
	if sa.Joins[0].Collection != "employees" {
		t.Errorf("Joins[0].Collection = %q, want %q", sa.Joins[0].Collection, "employees")
	}
	if sa.Joins[0].AsField != "hierarchy" {
		t.Errorf("Joins[0].AsField = %q, want %q", sa.Joins[0].AsField, "hierarchy")
	}
}

func TestPipelineUnwind(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([{$unwind: "$tags"}])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if !sa.ShapePreserving {
		t.Error("ShapePreserving = false, want true")
	}
}

func TestPipelineMatchWithUnwind(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([{$match: {status: "active"}}, {$unwind: "$tags"}])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	if !sa.ShapePreserving {
		t.Error("ShapePreserving = false, want true")
	}
	assertPredicateFields(t, sa, []string{"status"})
}

func TestPipelineMatchLogicalOps(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([
		{$match: {$or: [{name: "alice"}, {age: 30}]}}
	])`)
	if sa == nil {
		t.Fatal("Analyze returned nil")
	}
	assertPredicateFields(t, sa, []string{"age", "name"})
}

// ---------------------------------------------------------------------------
// Non-collection statement tests
// ---------------------------------------------------------------------------

func TestAnalyzeShowDbs(t *testing.T) {
	sa := mustAnalyze(t, `show dbs`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpInfo {
		t.Errorf("got %v, want OpInfo", sa.Operation)
	}
}

func TestAnalyzeShowCollections(t *testing.T) {
	sa := mustAnalyze(t, `show collections`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpInfo {
		t.Errorf("got %v, want OpInfo", sa.Operation)
	}
}

func TestAnalyzeDatabaseDropDatabase(t *testing.T) {
	sa := mustAnalyze(t, `db.dropDatabase()`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpAdmin {
		t.Errorf("got %v, want OpAdmin", sa.Operation)
	}
}

func TestAnalyzeDatabaseCreateCollection(t *testing.T) {
	sa := mustAnalyze(t, `db.createCollection("test")`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpAdmin {
		t.Errorf("got %v, want OpAdmin", sa.Operation)
	}
}

func TestAnalyzeDatabaseGetCollectionNames(t *testing.T) {
	sa := mustAnalyze(t, `db.getCollectionNames()`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpInfo {
		t.Errorf("got %v, want OpInfo", sa.Operation)
	}
}

func TestAnalyzeDatabaseServerStatus(t *testing.T) {
	for _, method := range []string{
		"getCollectionInfos", "stats", "serverStatus",
		"serverBuildInfo", "version", "hostInfo", "listCommands",
	} {
		t.Run(method, func(t *testing.T) {
			sa := mustAnalyze(t, "db."+method+"()")
			if sa == nil {
				t.Fatal("nil")
			}
			if sa.Operation != analysis.OpInfo {
				t.Errorf("%s: got %v, want OpInfo", method, sa.Operation)
			}
			if sa.MethodName != method {
				t.Errorf("%s: MethodName = %q, want %q", method, sa.MethodName, method)
			}
		})
	}
}

func TestAnalyzeDatabaseUnknownMethod(t *testing.T) {
	if sa := mustAnalyze(t, "db.someUnknownDbMethod()"); sa.Operation != analysis.OpWrite || sa.MethodName != "someUnknownDbMethod" {
		t.Errorf("got %v %q, want OpWrite", sa.Operation, sa.MethodName)
	}
}

func TestAnalyzeAggregateOutAndMerge(t *testing.T) {
	for _, tc := range []struct {
		name      string
		input     string
		wantStage string
	}{
		{
			name:      "aggregate with $out",
			input:     `db.users.aggregate([{$match: {}}, {$out: "output"}])`,
			wantStage: "$out",
		},
		{
			name:      "aggregate with $merge",
			input:     `db.users.aggregate([{$match: {}}, {$merge: {into: "output"}}])`,
			wantStage: "$merge",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sa := mustAnalyze(t, tc.input)
			if sa.Operation != analysis.OpAggregate {
				t.Errorf("Operation = %v, want OpAggregate", sa.Operation)
			}
			if !slices.Contains(sa.PipelineStages, tc.wantStage) {
				t.Errorf("PipelineStages = %v, want %q", sa.PipelineStages, tc.wantStage)
			}
			if sa.UnsupportedStage != tc.wantStage {
				t.Errorf("UnsupportedStage = %q, want %q", sa.UnsupportedStage, tc.wantStage)
			}
		})
	}
}

func TestAnalyzeRsAndShHelp(t *testing.T) {
	for _, input := range []string{`rs.help()`, `sh.help()`} {
		t.Run(input, func(t *testing.T) {
			sa := mustAnalyze(t, input)
			if sa.Operation != analysis.OpWrite {
				t.Errorf("%s: Operation = %v, want OpWrite", input, sa.Operation)
			}
		})
	}
}

func TestAnalyzeRsStatus(t *testing.T) {
	sa := mustAnalyze(t, `rs.status()`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpInfo {
		t.Errorf("got %v, want OpInfo", sa.Operation)
	}
}

func TestAnalyzeRsInitiate(t *testing.T) {
	sa := mustAnalyze(t, `rs.initiate()`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpWrite {
		t.Errorf("got %v, want OpWrite", sa.Operation)
	}
}

func TestAnalyzeShStatus(t *testing.T) {
	sa := mustAnalyze(t, `sh.status()`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpInfo {
		t.Errorf("got %v, want OpInfo", sa.Operation)
	}
}

func TestAnalyzeShAddShard(t *testing.T) {
	sa := mustAnalyze(t, `sh.addShard("shard1/host:port")`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpWrite {
		t.Errorf("got %v, want OpWrite", sa.Operation)
	}
}

func TestAnalyzeBulkStatement(t *testing.T) {
	sa := mustAnalyze(t, `db.users.initializeOrderedBulkOp().insert({name: "alice"}).execute()`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpWrite {
		t.Errorf("got %v, want OpWrite", sa.Operation)
	}
	if sa.Collection != "users" {
		t.Errorf("Collection = %q, want %q", sa.Collection, "users")
	}
}

func TestAnalyzeNativeFunction(t *testing.T) {
	sa := mustAnalyze(t, `sleep(1000)`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpWrite {
		t.Errorf("got %v, want OpWrite", sa.Operation)
	}
}

func TestAnalyzeNil(t *testing.T) {
	sa := analysis.Analyze(nil)
	if sa != nil {
		t.Errorf("got %v, want nil", sa)
	}
}

func TestAnalyzeRunCommandFind(t *testing.T) {
	sa := mustAnalyze(t, `db.runCommand({find: "users", filter: {status: "active"}})`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpRead {
		t.Errorf("got %v, want OpRead", sa.Operation)
	}
}

func TestAnalyzeRunCommandCreate(t *testing.T) {
	sa := mustAnalyze(t, `db.runCommand({create: "newCollection"})`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpAdmin {
		t.Errorf("got %v, want OpAdmin", sa.Operation)
	}
}

func TestAnalyzeRunCommandInsert(t *testing.T) {
	sa := mustAnalyze(t, `db.runCommand({insert: "users", documents: [{name: "alice"}]})`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpWrite {
		t.Errorf("got %v, want OpWrite", sa.Operation)
	}
}

func TestAnalyzeRunCommandServerStatus(t *testing.T) {
	sa := mustAnalyze(t, `db.runCommand({serverStatus: 1})`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpInfo {
		t.Errorf("got %v, want OpInfo", sa.Operation)
	}
}

func TestAnalyzeAdminCommand(t *testing.T) {
	sa := mustAnalyze(t, `db.adminCommand({listDatabases: 1})`)
	if sa == nil {
		t.Fatal("nil")
	}
	if sa.Operation != analysis.OpInfo {
		t.Errorf("got %v, want OpInfo", sa.Operation)
	}
}

func TestAnalyzePipelineCollectsStagesAfterUnsupported(t *testing.T) {
	sa := mustAnalyze(t, `db.users.aggregate([{$match: {a: 1}}, {$project: {a: 1}}, {$match: {b: 2}}, {$out: "output"}])`)
	if sa.ShapePreserving {
		t.Errorf("ShapePreserving = true, want false")
	}
	if sa.UnsupportedStage != "$project" {
		t.Errorf("UnsupportedStage = %q, want %q", sa.UnsupportedStage, "$project")
	}
	wantStages := []string{"$match", "$project", "$match", "$out"}
	if !slices.Equal(sa.PipelineStages, wantStages) {
		t.Errorf("PipelineStages = %v, want %v", sa.PipelineStages, wantStages)
	}
	// Predicates are still collected only before the first shape-changing stage.
	assertPredicateFields(t, sa, []string{"a"})
}

func TestAnalyzeRunCommandAggregate(t *testing.T) {
	readSA := mustAnalyze(t, `db.runCommand({aggregate: "users", pipeline: [{$match: {a: 1}}], cursor: {}})`)
	if readSA.Operation != analysis.OpRead {
		t.Errorf("read aggregate Operation = %v, want OpRead", readSA.Operation)
	}
	if readSA.Collection != "users" {
		t.Errorf("read aggregate Collection = %q, want %q", readSA.Collection, "users")
	}
	if !slices.Equal(readSA.PipelineStages, []string{"$match"}) {
		t.Errorf("read aggregate PipelineStages = %v, want [$match]", readSA.PipelineStages)
	}

	writeSA := mustAnalyze(t, `db.runCommand({aggregate: "users", pipeline: [{$project: {a: 1}}, {$out: "out"}], cursor: {}})`)
	if writeSA.Operation != analysis.OpWrite {
		t.Errorf("write aggregate Operation = %v, want OpWrite", writeSA.Operation)
	}
	if !slices.Equal(writeSA.PipelineStages, []string{"$project", "$out"}) {
		t.Errorf("write aggregate PipelineStages = %v, want [$project $out]", writeSA.PipelineStages)
	}
}

func TestAnalyzeValidateRepairAndUnsafeArgCalls(t *testing.T) {
	if sa := mustAnalyze(t, `db.logs.validate({repair: true})`); sa.Operation != analysis.OpWrite {
		t.Errorf("validate({repair: true}) Operation = %v, want OpWrite", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.logs.validate({full: true})`); sa.Operation != analysis.OpRead {
		t.Errorf("validate({full: true}) Operation = %v, want OpRead", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.users.find({deleted: db.getCollection("audit").deleteMany({})})`); sa.Operation != analysis.OpWrite {
		t.Errorf("find with nested deleteMany Operation = %v, want OpWrite", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.users.find({_id: ObjectId("507f1f77bcf86cd799439011")})`); sa.Operation != analysis.OpFind {
		t.Errorf("find with ObjectId Operation = %v, want OpFind", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.users.insertOne({name: "x"}).explain()`); sa.Operation != analysis.OpWrite {
		t.Errorf("insertOne().explain() Operation = %v, want OpWrite", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.users.drop().explain()`); sa.Operation != analysis.OpAdmin {
		t.Errorf("drop().explain() Operation = %v, want OpAdmin", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.users.find({}).forEach(mutatingCallback)`); sa.Operation != analysis.OpWrite {
		t.Errorf("find().forEach(...) Operation = %v, want OpWrite", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.users.distinct("script").forEach(eval)`); sa.Operation != analysis.OpWrite {
		t.Errorf("distinct().forEach(...) Operation = %v, want OpWrite", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.users.find({}).sort({a: 1}).limit(5).toArray()`); sa.Operation != analysis.OpFind {
		t.Errorf("find().sort().limit().toArray() Operation = %v, want OpFind", sa.Operation)
	}
	if sa := mustAnalyze(t, `db.users.find({_id: ObjectId(db.dropDatabase()).createFromHexString("507f1f77bcf86cd799439011")})`); sa.Operation != analysis.OpWrite || sa.QueryType() != omnianalysis.DML {
		t.Errorf("find with chained call on ObjectId() = (%v, %v), want (OpWrite, DML)", sa.Operation, sa.QueryType())
	}
	if sa := mustAnalyze(t, `db.users.find({x: EJSON.stringify({a: 1}, mutatingCallback)})`); sa.Operation != analysis.OpWrite || sa.QueryType() != omnianalysis.DML {
		t.Errorf("find with EJSON.stringify replacer callback = (%v, %v), want (OpWrite, DML)", sa.Operation, sa.QueryType())
	}
	if sa := mustAnalyze(t, `db.users.find({x: Date.parse({toString: mutatingCallback})})`); sa.Operation != analysis.OpWrite || sa.QueryType() != omnianalysis.DML {
		t.Errorf("find with Date.parse toString callback = (%v, %v), want (OpWrite, DML)", sa.Operation, sa.QueryType())
	}
	if sa := mustAnalyze(t, `db.users.aggregate([{"$\out": "output"}])`); sa.QueryType() != omnianalysis.DML {
		t.Errorf("aggregate with escaped $out QueryType = %v, want DML", sa.QueryType())
	}
	if sa := mustAnalyze(t, `db.logs.validate({"rep\air": true})`); sa.Operation != analysis.OpWrite || sa.QueryType() != omnianalysis.DML {
		t.Errorf("validate with escaped repair = (%v, %v), want (OpWrite, DML)", sa.Operation, sa.QueryType())
	}
}

// ---------------------------------------------------------------------------
// Masking parity integration tests
// ---------------------------------------------------------------------------

func TestAnalyzeMaskingParity(t *testing.T) {
	tests := []struct {
		name            string
		input           string
		wantOp          analysis.Operation
		wantMethod      string
		wantCollection  string
		wantPredicates  []string
		wantShapePres   bool
		wantUnsupported string
		wantJoins       []analysis.JoinInfo
		wantNil         bool
	}{
		{
			name:           "find with predicate",
			input:          `db.users.find({email: "alice@example.com"})`,
			wantOp:         analysis.OpFind,
			wantMethod:     "find",
			wantCollection: "users",
			wantPredicates: []string{"email"},
		},
		{
			name:           "findOne with dot path key",
			input:          `db.users.findOne({"contact.phone": "123"})`,
			wantOp:         analysis.OpFindOne,
			wantMethod:     "findOne",
			wantCollection: "users",
			wantPredicates: []string{"contact.phone"},
		},
		{
			name:           "findOne with bracket collection access and dot path key",
			input:          `db["users"].findOne({"contact.phone": "123"})`,
			wantOp:         analysis.OpFindOne,
			wantMethod:     "findOne",
			wantCollection: "users",
			wantPredicates: []string{"contact.phone"},
		},
		{
			name:           "getCollection access",
			input:          `db.getCollection("users").find({email: "x"})`,
			wantOp:         analysis.OpFind,
			wantMethod:     "find",
			wantCollection: "users",
			wantPredicates: []string{"email"},
		},
		{
			name: "find with logical operators",
			input: `db.getCollection("users").find({
				$or: [
					{email: "a@example.com"},
					{contact: {phone: "123"}}
				],
				$and: [
					{"profile.ssn": "111"},
					{name: "alice"}
				],
				$nor: [{status: "inactive"}]
			})`,
			wantOp:         analysis.OpFind,
			wantMethod:     "find",
			wantCollection: "users",
			wantPredicates: []string{"contact", "contact.phone", "email", "name", "profile.ssn", "status"},
		},
		{
			name:           "aggregate shape-preserving",
			input:          `db.users.aggregate([{$match: {name: "alice"}}])`,
			wantOp:         analysis.OpAggregate,
			wantMethod:     "aggregate",
			wantCollection: "users",
			wantPredicates: []string{"name"},
			wantShapePres:  true,
		},
		{
			name:           "aggregate multiple shape-preserving stages",
			input:          `db.users.aggregate([{$match: {status: "active"}}, {$sort: {name: 1}}, {$limit: 10}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantPredicates: []string{"status"},
			wantShapePres:  true,
		},
		{
			name:           "aggregate match with logical operators",
			input:          `db.users.aggregate([{$match: {$or: [{age: {$gt: 18}}, {name: "alice"}]}}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantPredicates: []string{"age", "name"},
			wantShapePres:  true,
		},
		{
			name:           "aggregate addFields and unset",
			input:          `db.users.aggregate([{$addFields: {fullName: "test"}}, {$unset: "ssn"}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
		},
		{
			name:           "aggregate set from a literal",
			input:          `db.users.aggregate([{$set: {tier: {$literal: "$public"}, c: {$const: "$x"}, tags: ["a"], at: ISODate("2020-01-01")}}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
		},
		{
			name:            "aggregate set from a field",
			input:           `db.users.aggregate([{$match: {name: "a"}}, {$set: {leak: "$email"}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$set",
		},
		{
			name:            "aggregate addFields from an escaped field path",
			input:           `db.users.aggregate([{$addFields: {name: {$concat: ["\u0024email", ""]}}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$addFields",
		},
		{
			name:            "aggregate set from the whole document",
			input:           `db.users.aggregate([{$set: {whole: "$$ROOT"}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$set",
		},
		{
			name:            "aggregate set by getField",
			input:           `db.users.aggregate([{$set: {g: {$getField: "email"}}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$set",
		},
		{
			name:            "aggregate set from parsed text",
			input:           `db.users.aggregate([{$set: {g: EJSON.parse('"$email"')}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$set",
		},
		{
			name:           "aggregate setWindowFields ranking",
			input:          `db.users.aggregate([{$setWindowFields: {sortBy: {age: 1}, output: {rank: {$rank: {}}}}}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
		},
		{
			name:            "aggregate addFields index key",
			input:           `db.users.aggregate([{$addFields: {leak: {$meta: "indexKey"}}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$addFields",
		},
		{
			name:            "aggregate setWindowFields from a field",
			input:           `db.users.aggregate([{$setWindowFields: {sortBy: {_id: 1}, output: {leak: {$first: "$email"}}}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$setWindowFields",
		},
		{
			name:           "aggregate fill by method",
			input:          `db.users.aggregate([{$fill: {sortBy: {_id: 1}, output: {age: {method: "locf"}}}}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
		},
		{
			name:            "aggregate fill from a field",
			input:           `db.users.aggregate([{$fill: {output: {nick: {value: "$contact.phone"}}}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$fill",
		},
		{
			name:            "aggregate geoNear writes the distance",
			input:           `db.users.aggregate([{$geoNear: {near: {type: "Point", coordinates: [0, 0]}, distanceField: "d"}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$geoNear",
		},
		{
			name:           "find projection includes fields",
			input:          `db.users.find({}, {name: 1, email: 0, tags: {$slice: 2}, contact: {city: true}, s: {$meta: "textScore"}, friends: {$elemMatch: {name: "$public"}}})`,
			wantOp:         analysis.OpFind,
			wantCollection: "users",
		},
		{
			name:            "find projection computes a field",
			input:           `db.users.find({}, {leak: "$email", name: 1})`,
			wantOp:          analysis.OpFind,
			wantCollection:  "users",
			wantUnsupported: "projection",
		},
		{
			name:            "find projection of index keys",
			input:           `db.users.find({}, {leak: {$meta: "indexKey"}}).hint({email: 1})`,
			wantOp:          analysis.OpFind,
			wantCollection:  "users",
			wantUnsupported: "projection",
		},
		{
			name:            "find projection cursor method computes a field",
			input:           `db.users.find({}).projection({leak: {$toUpper: "$contact.phone"}})`,
			wantOp:          analysis.OpFind,
			wantCollection:  "users",
			wantUnsupported: "projection",
		},
		{
			name:            "findOne projection computes a field",
			input:           `db.users.findOne({}, {leak: {$concat: ["$email"]}})`,
			wantOp:          analysis.OpFindOne,
			wantCollection:  "users",
			wantUnsupported: "projection",
		},
		{
			name:           "aggregate empty pipeline",
			input:          `db.users.aggregate([])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
		},
		{
			name:           "aggregate no arguments",
			input:          `db.users.aggregate()`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
		},
		{
			name:            "aggregate $group unsupported",
			input:           `db.users.aggregate([{$group: {_id: "$status"}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$group",
		},
		{
			name:            "aggregate $project unsupported",
			input:           `db.users.aggregate([{$match: {name: "alice"}}, {$project: {name: 1}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$project",
		},
		{
			name:           "aggregate $lookup simple",
			input:          `db.users.aggregate([{$lookup: {from: "orders", localField: "_id", foreignField: "userId", as: "orders"}}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
			wantJoins:      []analysis.JoinInfo{{Collection: "orders", AsField: "orders"}},
		},
		{
			name:            "aggregate $lookup pipeline form unsupported",
			input:           `db.users.aggregate([{$lookup: {from: "orders", pipeline: [{$match: {status: "active"}}], as: "orders"}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$lookup",
		},
		{
			name:           "aggregate $graphLookup",
			input:          `db.users.aggregate([{$graphLookup: {from: "employees", startWith: "$reportsTo", connectFromField: "reportsTo", connectToField: "name", as: "reportingHierarchy"}}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
			wantJoins:      []analysis.JoinInfo{{Collection: "employees", AsField: "reportingHierarchy"}},
		},
		{
			name:            "aggregate $out unsupported",
			input:           `db.users.aggregate([{$match: {status: "active"}}, {$out: "activeUsers"}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$out",
		},
		{
			name:           "aggregate $unwind shape-preserving",
			input:          `db.users.aggregate([{$unwind: "$tags"}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantShapePres:  true,
		},
		{
			name:           "aggregate $match and $unwind",
			input:          `db.users.aggregate([{$match: {status: "active"}}, {$unwind: "$tags"}])`,
			wantOp:         analysis.OpAggregate,
			wantCollection: "users",
			wantPredicates: []string{"status"},
			wantShapePres:  true,
		},
		{
			name:            "aggregate $replaceRoot unsupported",
			input:           `db.users.aggregate([{$replaceRoot: {newRoot: "$contact"}}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$replaceRoot",
		},
		{
			name:            "aggregate $count unsupported",
			input:           `db.users.aggregate([{$count: "total"}])`,
			wantOp:          analysis.OpAggregate,
			wantCollection:  "users",
			wantUnsupported: "$count",
		},
		{
			name:           "countDocuments unsupported read",
			input:          `db.users.countDocuments({})`,
			wantOp:         analysis.OpCount,
			wantMethod:     "countDocuments",
			wantCollection: "users",
		},
		{
			name:           "distinct unsupported read",
			input:          `db.users.distinct("name")`,
			wantOp:         analysis.OpDistinct,
			wantMethod:     "distinct",
			wantCollection: "users",
		},
		{
			name:           "write method returns non-nil",
			input:          `db.users.insertOne({name: "alice"})`,
			wantOp:         analysis.OpWrite,
			wantCollection: "users",
		},
		{
			name:   "show dbs",
			input:  `show dbs`,
			wantOp: analysis.OpInfo,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sa := mustAnalyze(t, tc.input)
			if tc.wantNil {
				if sa != nil {
					t.Fatalf("got %+v, want nil", sa)
				}
				return
			}
			if sa == nil {
				t.Fatal("Analyze returned nil")
			}
			if sa.Operation != tc.wantOp {
				t.Errorf("Operation = %v, want %v", sa.Operation, tc.wantOp)
			}
			if tc.wantMethod != "" && sa.MethodName != tc.wantMethod {
				t.Errorf("MethodName = %q, want %q", sa.MethodName, tc.wantMethod)
			}
			if tc.wantCollection != "" && sa.Collection != tc.wantCollection {
				t.Errorf("Collection = %q, want %q", sa.Collection, tc.wantCollection)
			}
			if tc.wantPredicates != nil {
				if want := unjoinedPredicates(tc.wantPredicates); !slices.Equal(sa.Predicates, want) {
					t.Errorf("Predicates = %v, want %v", sa.Predicates, want)
				}
			}
			if sa.ShapePreserving != tc.wantShapePres {
				t.Errorf("ShapePreserving = %v, want %v", sa.ShapePreserving, tc.wantShapePres)
			}
			if sa.UnsupportedStage != tc.wantUnsupported {
				t.Errorf("UnsupportedStage = %q, want %q", sa.UnsupportedStage, tc.wantUnsupported)
			}
			if tc.wantJoins != nil {
				if !slices.Equal(sa.Joins, tc.wantJoins) {
					t.Errorf("Joins = %v, want %v", sa.Joins, tc.wantJoins)
				}
			}
		})
	}
}

// TestAnalyzeHandlesEveryStatementNode fails when mongo/ast gains a node that
// Analyze does not type: every node is either a statement Analyze names or a
// value that only appears inside one.
func TestAnalyzeHandlesEveryStatementNode(t *testing.T) {
	values := []string{
		"Array", "BoolLiteral", "Document", "HelperCall", "Identifier",
		"MethodCall", "NullLiteral", "NumberLiteral", "RegexLiteral", "StringLiteral",
	}
	var statements []string
	for _, node := range astNodeTypes(t) {
		if !slices.Contains(values, node) {
			statements = append(statements, node)
		}
	}
	handled := switchCaseTypes(t, findFunc(t, "analysis.go", "Analyze"))
	slices.Sort(handled)
	if !slices.Equal(statements, handled) {
		t.Fatalf("statement nodes = %v, Analyze handles %v", statements, handled)
	}
}

// TestAnalyzeDatabaseNamesEveryKnownMethod fails when the parser learns a
// database method that analyzeDatabase leaves to its default.
func TestAnalyzeDatabaseNamesEveryKnownMethod(t *testing.T) {
	file := parseGoFile(t, filepath.Join("..", "parser", "database.go"))
	var known []string
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "dbMethodNames" {
			return true
		}
		for _, elt := range spec.Values[0].(*ast.CompositeLit).Elts {
			known = append(known, stringLiteral(t, elt.(*ast.KeyValueExpr).Value))
		}
		return false
	})
	if len(known) == 0 {
		t.Fatal("no dbMethodNames in mongo/parser/database.go")
	}
	named := switchCaseStrings(t, findFunc(t, "analysis.go", "analyzeDatabase"))
	for _, method := range known {
		if !slices.Contains(named, method) {
			t.Errorf("db.%s() is not typed by name in analyzeDatabase", method)
		}
	}
}

func astNodeTypes(t *testing.T) []string {
	t.Helper()
	file := parseGoFile(t, filepath.Join("..", "ast", "nodes.go"))
	var nodes []string
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if st, ok := spec.Type.(*ast.StructType); ok {
			for _, field := range st.Fields.List {
				if id, ok := field.Type.(*ast.Ident); ok && id.Name == "Loc" && len(field.Names) == 0 {
					nodes = append(nodes, spec.Name.Name)
				}
			}
		}
		return true
	})
	slices.Sort(nodes)
	return nodes
}

func parseGoFile(t *testing.T, path string) *ast.File {
	t.Helper()
	file, err := goparser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func findFunc(t *testing.T, path, name string) *ast.FuncDecl {
	t.Helper()
	for _, decl := range parseGoFile(t, path).Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
			return fn
		}
	}
	t.Fatalf("no func %s in %s", name, path)
	return nil
}

// switchCaseTypes returns the ast.X types the first type switch in fn cases on.
func switchCaseTypes(t *testing.T, fn *ast.FuncDecl) []string {
	t.Helper()
	var types []string
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		sw, ok := n.(*ast.TypeSwitchStmt)
		if !ok || types != nil {
			return types == nil
		}
		for _, stmt := range sw.Body.List {
			for _, expr := range stmt.(*ast.CaseClause).List {
				types = append(types, expr.(*ast.StarExpr).X.(*ast.SelectorExpr).Sel.Name)
			}
		}
		return false
	})
	return types
}

// switchCaseStrings returns the string literals the first switch in fn cases on.
func switchCaseStrings(t *testing.T, fn *ast.FuncDecl) []string {
	t.Helper()
	var values []string
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		sw, ok := n.(*ast.SwitchStmt)
		if !ok || values != nil {
			return values == nil
		}
		for _, stmt := range sw.Body.List {
			for _, expr := range stmt.(*ast.CaseClause).List {
				values = append(values, stringLiteral(t, expr))
			}
		}
		return false
	})
	return values
}

func stringLiteral(t *testing.T, expr ast.Expr) string {
	t.Helper()
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		t.Fatalf("not a string literal: %#v", expr)
	}
	value, err := strconv.Unquote(lit.Value)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
