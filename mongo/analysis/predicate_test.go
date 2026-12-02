package analysis_test

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/mongo/analysis"
)

func TestPredicates(t *testing.T) {
	tests := []struct {
		statement string
		fields    []string
		joined    []analysis.Predicate
		opaque    string
	}{
		{statement: `db.users.find({name: "a", $comment: "c"})`, fields: []string{"name"}},
		{statement: `db.users.find({$expr: {$eq: ["$email", "a"]}})`, fields: []string{"email"}},
		{statement: `db.users.aggregate([{$match: {$expr: {$eq: ["$contact.phone", "1"]}}}])`, fields: []string{"contact.phone"}},
		{statement: `db.users.find({$expr: {$eq: ["$$CURRENT.email", "$$ROOT.name"]}})`, fields: []string{"email", "name"}},
		{statement: `db.users.find({$expr: {$in: ["a", {$map: {input: {$objectToArray: "$$ROOT"}, in: "$$this.v"}}]}})`, opaque: "$$ROOT"},
		{statement: `db.users.find({$expr: {$let: {vars: {e: "$email"}, in: {$eq: ["$$e", {$literal: "$name"}]}}}})`, fields: []string{"email"}},
		{statement: `db.users.find({$where: "this.email == 'a'"})`, opaque: "$where"},
		{statement: `db.users.find({$expr: {$function: {body: "function(e) { return e }", args: ["$email"], lang: "js"}}})`, opaque: "$function"},
		{statement: `db.users.find({$expr: {$eq: [{$getField: "email"}, "a"]}})`, opaque: "$getField"},
		{statement: `db.users.find({$text: {$search: "a"}})`, opaque: "$text"},
		{statement: `db.users.find({$jsonSchema: {properties: {email: {enum: ["a"]}}}})`, opaque: "$jsonSchema"},
		{statement: `db.users.find({$or: [{name: "a"}, {$where: "true"}]})`, fields: []string{"name"}, opaque: "$where"},
		{statement: `db.users.find(EJSON.parse('{"email": "a"}'))`, opaque: "filter"},
		{statement: `db.users.find({contact: {$in: [{phone: "1", city: "c"}]}})`, fields: []string{"contact"}},
		{statement: `db.users.find({contact: {$eq: {phone: "1"}}, tags: {$elemMatch: {v: 1}}})`, fields: []string{"contact", "tags"}},
		{statement: `db.users.find({contact: [{phone: "1"}]})`, fields: []string{"contact", "contact.phone"}},
		{statement: `db.users.find().min({email: "b"}).max({email: "c"}).hint({email: 1})`, fields: []string{"email"}},
		{statement: `db.users.find({}, {}, {min: {email: "b"}, hint: {email: 1}})`, fields: []string{"email"}},
		{statement: `db.users.aggregate([{$redact: {$cond: [{$eq: ["$email", "a"]}, "$$KEEP", "$$PRUNE"]}}])`, opaque: "$redact"},
		{
			statement: `db.users.aggregate([{$setWindowFields: {partitionBy: {$eq: ["$email", "a"]}, sortBy: {salary: 1}, output: {n: {$count: {}}}}}])`,
			fields:    []string{"email", "salary"},
		},
		{statement: `db.users.aggregate([{$fill: {partitionByFields: ["team"], sortBy: {at: 1}, output: {n: {value: 0}}}}])`, fields: []string{"at", "team"}},
		{
			statement: `db.orders.aggregate([{$match: {u: 1}}, {$lookup: {from: "users", localField: "u", foreignField: "email", as: "u"}}, {$match: {"u.name": "n", item: 1}}])`,
			joined:    []analysis.Predicate{{Path: "item", Joins: 1}, {Path: "u", Joins: 0}, {Path: "u.email", Joins: 1}, {Path: "u.name", Joins: 1}},
		},
		{
			statement: `db.orders.aggregate([{$graphLookup: {from: "users", startWith: "$guess", connectFromField: "email", connectToField: "name", as: "u", restrictSearchWithMatch: {phone: "1"}}}])`,
			joined:    []analysis.Predicate{{Path: "guess"}, {Path: "u.email", Joins: 1}, {Path: "u.name", Joins: 1}, {Path: "u.phone", Joins: 1}},
		},
		// A join whose "as" is missing records no join.
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "email"}}])`, fields: []string{"email", "u"}},
		// A condition after the first unsupported stage is not collected.
		{statement: `db.users.aggregate([{$group: {_id: "$email"}}, {$match: {$where: "true"}}])`},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			sa := mustAnalyze(t, tc.statement)
			want := tc.joined
			if want == nil {
				want = unjoinedPredicates(tc.fields)
			}
			if !slices.Equal(sa.Predicates, want) {
				t.Errorf("Predicates = %v, want %v", sa.Predicates, want)
			}
			if sa.OpaquePredicate != tc.opaque {
				t.Errorf("OpaquePredicate = %q, want %q", sa.OpaquePredicate, tc.opaque)
			}
		})
	}
}
