package analysis_test

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/mongo/analysis"
)

func TestMaskedReads(t *testing.T) {
	tests := []struct {
		statement string
		maskable  bool
		want      []analysis.Namespace
	}{
		{statement: `db.users.find({name: "a"})`, maskable: true, want: []analysis.Namespace{{Collection: "users"}}},
		{statement: `db.users.findOne()`, maskable: true, want: []analysis.Namespace{{Collection: "users"}}},
		{
			statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}, {$graphLookup: {from: "staff", startWith: "$s", connectFromField: "s", connectToField: "_id", as: "s"}}])`,
			maskable:  true,
			want:      []analysis.Namespace{{Collection: "orders"}, {Collection: "users"}, {Collection: "staff"}},
		},
		{
			statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "a.b"}}])`,
			maskable:  true,
			want:      []analysis.Namespace{{Collection: "orders"}},
		},
		{statement: `db.users.aggregate([{$group: {_id: "$email"}}])`},
		{statement: `db.users.find({}, {leak: "$email"})`},
		{statement: `db.users.countDocuments({})`},
		{statement: `db.runCommand({aggregate: "users", pipeline: [], cursor: {}})`},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			a := mustAnalyze(t, tc.statement)
			if got := a.Maskable(); got != tc.maskable {
				t.Errorf("Maskable() = %v, want %v", got, tc.maskable)
			}
			if got := a.MaskedReads(); !slices.Equal(got, tc.want) {
				t.Errorf("MaskedReads() = %v, want %v", got, tc.want)
			}
		})
	}
}
