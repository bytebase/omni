package completion

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mongo/parser"
)

func testRequest(collections ...string) analysis.CompletionRequest {
	tables := make([]*metadatapb.TableMetadata, 0, len(collections))
	for _, name := range collections {
		tables = append(tables, &metadatapb.TableMetadata{Name: name})
	}
	return analysis.CompletionRequest{DefaultDatabase: "test", Catalog: analysis.Catalog{
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if name != "test" {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: &metadatapb.DatabaseSchemaMetadata{
				Name: name,
				Schemas: []*metadatapb.SchemaMetadata{
					{Tables: tables},
				},
			}}, nil
		},
	}}
}

func TestCompleteDotAccess(t *testing.T) {
	request := testRequest("users", "orders", "my-collection", `a"b\c`, "$valid_1")
	results := Engine.Complete(context.Background(), request, "db.", 1, 3)

	if !hasCandidateWithType(results, "users", analysis.CandidateCollection) {
		t.Error("expected bare collection 'users'")
	}
	if !hasCandidateWithType(results, "orders", analysis.CandidateCollection) {
		t.Error("expected bare collection 'orders'")
	}
	if !hasCandidateWithType(results, "$valid_1", analysis.CandidateCollection) {
		t.Error("expected bare collection '$valid_1'")
	}
	if !hasCandidateWithType(results, `getCollection("my-collection")`, analysis.CandidateCollection) {
		t.Errorf("expected getCollection(...) for 'my-collection', got %v", candidateTexts(results))
	}
	if !hasCandidateWithType(results, `getCollection("a\"b\\c")`, analysis.CandidateCollection) {
		t.Errorf("expected escaped getCollection(...) collection, got %v", candidateTexts(results))
	}
	for _, c := range results {
		if c.Type != analysis.CandidateCollection {
			continue
		}
		if _, err := parser.Parse("db." + c.Text + ".find()"); err != nil {
			t.Errorf("inserting dot-access candidate %q produced unparseable statement: %v", c.Text, err)
		}
	}
	if !hasCandidateWithType(results, "getName", analysis.CandidateDbMethod) {
		t.Error("expected db method 'getName'")
	}
	if !slices.IsSortedFunc(results, compareSessionCandidates) {
		t.Error("expected deterministically sorted candidates")
	}
}

func TestCompleteBracketAccess(t *testing.T) {
	request := testRequest("users", "orders", "my-collection", `a"b\c`, `a'b\c`)

	t.Run("after open bracket without quote", func(t *testing.T) {
		results := Engine.Complete(context.Background(), request, "db[", 1, 3)
		for _, want := range []string{`"users"]`, `"orders"]`, `"my-collection"]`, `"a\"b\\c"]`, `"a'b\\c"]`} {
			if !hasCandidateWithType(results, want, analysis.CandidateCollection) {
				t.Errorf("expected %q in results, got %v", want, candidateTexts(results))
			}
		}
	})

	t.Run("inside double-quoted bracket", func(t *testing.T) {
		results := Engine.Complete(context.Background(), request, `db["`, 1, 4)
		for _, want := range []string{"users", "orders", "my-collection", `a\"b\\c`} {
			if !hasCandidateWithType(results, want, analysis.CandidateCollection) {
				t.Errorf("expected %q in results, got %v", want, candidateTexts(results))
			}
		}
	})

	t.Run("inside double-quoted bracket with prefix", func(t *testing.T) {
		results := Engine.Complete(context.Background(), request, `db["us`, 1, 6)
		if len(results) != 1 || results[0].Text != "users" || results[0].Type != analysis.CandidateCollection {
			t.Errorf("got %+v, want single 'users' collection candidate", results)
		}
	})

	t.Run("inside single-quoted bracket", func(t *testing.T) {
		results := Engine.Complete(context.Background(), request, `db['`, 1, 4)
		if !hasCandidateWithType(results, `a\'b\\c`, analysis.CandidateCollection) {
			t.Errorf("expected single-quote-escaped collection, got %v", candidateTexts(results))
		}
	})

	t.Run("dot access inside array literal is not treated as bracket access", func(t *testing.T) {
		stmt := "db.users.aggregate([{$match: {x: db."
		results := Engine.Complete(context.Background(), request, stmt, 1, len(stmt))
		if !hasCandidateWithType(results, "users", analysis.CandidateCollection) {
			t.Errorf("expected bare 'users', got %v", candidateTexts(results))
		}
		if !hasCandidateWithType(results, `getCollection("my-collection")`, analysis.CandidateCollection) {
			t.Errorf("expected getCollection(...) for 'my-collection', got %v", candidateTexts(results))
		}
	})
}

func TestCompleteMultiline(t *testing.T) {
	request := testRequest("users", "orders", "my-collection")

	t.Run("db dot on second line", func(t *testing.T) {
		stmt := "db.users.find().limit(20)\ndb."
		results := Engine.Complete(context.Background(), request, stmt, 2, 3)

		if !hasCandidateWithType(results, "users", analysis.CandidateCollection) {
			t.Error("expected collection 'users' on second line")
		}
		if !hasCandidateWithType(results, `getCollection("my-collection")`, analysis.CandidateCollection) {
			t.Error("expected getCollection(...) for 'my-collection' on second line")
		}
		if !hasCandidateWithType(results, "runCommand", analysis.CandidateDbMethod) {
			t.Error("expected db method 'runCommand' on second line")
		}
	})

	t.Run("collection dot on second line", func(t *testing.T) {
		stmt := "db.users.find().limit(20)\ndb.users."
		results := Engine.Complete(context.Background(), request, stmt, 2, len("db.users."))
		for _, want := range []string{"aggregate", "bulkWrite", "find", "findOne"} {
			if !hasCandidateWithType(results, want, analysis.CandidateMethod) {
				t.Errorf("expected collection method %q on second line", want)
			}
		}
	})

	t.Run("cursor chain on second line", func(t *testing.T) {
		stmt := "db.users.find().limit(20)\ndb.users.find()."
		results := Engine.Complete(context.Background(), request, stmt, 2, len("db.users.find()."))
		for _, want := range []string{"allowDiskUse", "batchSize", "limit", "sort"} {
			if !hasCandidateWithType(results, want, analysis.CandidateCursorMethod) {
				t.Errorf("expected cursor method %q on second line", want)
			}
		}
	})
}

func TestCompleteContexts(t *testing.T) {
	request := testRequest("users", "orders", "my-collection")

	t.Run("db dot with prefix filters collections and db methods", func(t *testing.T) {
		results := Engine.Complete(context.Background(), request, "db.u", 1, 4)
		if !hasCandidateWithType(results, "users", analysis.CandidateCollection) {
			t.Errorf("expected collection 'users', got %v", candidateTexts(results))
		}
		if hasCandidate(results, "orders") {
			t.Error("did not expect 'orders' for prefix 'u'")
		}
		for _, want := range []string{"updateRole", "updateUser"} {
			if !hasCandidateWithType(results, want, analysis.CandidateDbMethod) {
				t.Errorf("expected db method %q", want)
			}
		}
	})

	t.Run("collection methods via dot and bracket access", func(t *testing.T) {
		for _, stmt := range []string{"db.users.", `db["users"].`} {
			results := Engine.Complete(context.Background(), request, stmt, 1, len(stmt))
			for _, want := range []string{"aggregate", "bulkWrite", "count", "find", "findOne"} {
				if !hasCandidateWithType(results, want, analysis.CandidateMethod) {
					t.Errorf("%q: expected collection method %q", stmt, want)
				}
			}
		}
	})

	t.Run("cursor methods after find, chained sort, and bracket find", func(t *testing.T) {
		for _, stmt := range []string{
			"db.users.find().",
			"db.users.find().sort().",
			`db["users"].find().`,
		} {
			results := Engine.Complete(context.Background(), request, stmt, 1, len(stmt))
			for _, want := range []string{"allowDiskUse", "batchSize", "limit", "sort"} {
				if !hasCandidateWithType(results, want, analysis.CandidateCursorMethod) {
					t.Errorf("%q: expected cursor method %q", stmt, want)
				}
			}
		}
	})
}

func TestCompleteNoMetadata(t *testing.T) {
	requests := []struct {
		name    string
		request analysis.CompletionRequest
	}{
		{"nil loader", analysis.CompletionRequest{DefaultDatabase: "test"}},
		{"empty default db", analysis.CompletionRequest{Catalog: testRequest("users").Catalog}},
		{"loader error", analysis.CompletionRequest{DefaultDatabase: "test", Catalog: analysis.Catalog{
			GetDatabase: func(context.Context, string) (*analysis.Database, error) {
				return nil, errors.New("boom")
			},
		}}},
		{"nil metadata", analysis.CompletionRequest{DefaultDatabase: "other", Catalog: testRequest("users").Catalog}},
	}
	for _, tc := range requests {
		t.Run(tc.name, func(t *testing.T) {
			results := Engine.Complete(context.Background(), tc.request, "db.", 1, 3)
			if !hasCandidateWithType(results, "getName", analysis.CandidateDbMethod) {
				t.Error("expected db methods even without metadata")
			}
			for _, c := range results {
				if c.Type == analysis.CandidateCollection {
					t.Errorf("unexpected collection candidate %q without metadata", c.Text)
				}
			}
		})
	}
}
