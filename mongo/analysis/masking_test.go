package analysis_test

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/document"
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

var (
	plainField  = &document.Schema{}
	taggedField = &document.Schema{Tag: "PII"}
	// usersSchema tags email, contact.phone and contacts' phone.
	usersSchema = &document.Schema{Type: document.Object, Properties: map[string]*document.Schema{
		"name":     plainField,
		"email":    taggedField,
		"contact":  {Type: document.Object, Properties: map[string]*document.Schema{"phone": taggedField, "city": plainField}},
		"contacts": {Type: document.Array, Items: &document.Schema{Type: document.Object, Properties: map[string]*document.Schema{"phone": taggedField, "city": plainField}}},
		"matrix":   {Type: document.Array, Items: &document.Schema{Type: document.Array, Items: taggedField}},
	}}
)

// schemasOf returns the schemas a statement reads, where only users has one.
func schemasOf(a *analysis.StatementAnalysis) (*document.Schema, []*document.Schema) {
	schemaOf := func(collection string) *document.Schema {
		if collection == "users" {
			return usersSchema
		}
		return nil
	}
	var joined []*document.Schema
	for _, join := range a.Joins {
		joined = append(joined, schemaOf(join.Collection))
	}
	return schemaOf(a.Collection), joined
}

func TestResultSchema(t *testing.T) {
	join := mustAnalyze(t, `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}, {$lookup: {from: "items", localField: "i", foreignField: "_id", as: "i"}}])`)
	mask := func(_ string, value any) (any, bool, error) { return "***", true, nil }
	const doc = `{"email":"o","i":[{"email":"i"}],"u":[{"email":"e","name":"n"}]}`
	tests := []struct {
		name   string
		source *document.Schema
		joined []*document.Schema
		want   string
	}{
		{name: "source with no schema", joined: []*document.Schema{usersSchema, nil}, want: `{"email":"o","i":[{"email":"i"}],"u":[{"email":"***","name":"n"}]}`},
		{name: "source with an empty schema", source: &document.Schema{Type: document.Object}, joined: []*document.Schema{usersSchema, nil}, want: `{"email":"o","i":[{"email":"i"}],"u":[{"email":"***","name":"n"}]}`},
		{name: "source with a schema", source: usersSchema, joined: []*document.Schema{nil, usersSchema}, want: `{"email":"***","i":[{"email":"***"}],"u":[{"email":"e","name":"n"}]}`},
		{name: "source tagged whole", source: taggedField, joined: []*document.Schema{usersSchema, nil}, want: `"***"`},
		{name: "no schemas", joined: []*document.Schema{nil, nil}, want: doc},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := document.MaskJSON(doc, join.ResultSchema(tc.source, tc.joined), mask)
			if err != nil || got != tc.want {
				t.Errorf("masked by ResultSchema = %s, %v; want %s", got, err, tc.want)
			}
		})
	}
	if _, ok := usersSchema.Properties["u"]; ok {
		t.Error("ResultSchema changed the source schema")
	}
}

func TestMaskedCondition(t *testing.T) {
	field := func(path string) *analysis.MaskedCondition {
		return &analysis.MaskedCondition{Path: path, Field: path, Tag: "PII"}
	}
	holds := func(path, field string) *analysis.MaskedCondition {
		return &analysis.MaskedCondition{Path: path, Field: field, Tag: "PII"}
	}
	opaque := func(operator string) *analysis.MaskedCondition {
		return &analysis.MaskedCondition{Path: operator, Opaque: true}
	}
	tests := []struct {
		statement string
		want      *analysis.MaskedCondition
	}{
		// The join overwrites email, but the $match before it reads the source field.
		{statement: `db.users.aggregate([{$match: {email: "g"}}, {$lookup: {from: "orders", localField: "_id", foreignField: "userId", as: "email"}}])`, want: field("email")},
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}, {$match: {"u.email": "g"}}])`, want: field("u.email")},
		// No join precedes the condition, so u is the source's own field.
		{statement: `db.orders.aggregate([{$match: {"u.email": "g"}}, {$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}])`},
		{statement: `db.users.find({$expr: {$eq: ["$email", "g"]}})`, want: field("email")},
		{statement: `db.users.find({$where: "this.email == 'g'"})`, want: opaque("$where")},
		{statement: `db.users.find({$expr: {$in: ["g", {$map: {input: {$objectToArray: "$$ROOT"}, in: "$$this.v"}}]}})`, want: opaque("$$ROOT")},
		{statement: `db.users.find({contact: {$in: [{phone: "555", city: "c"}]}})`, want: holds("contact", "contact.phone")},
		{statement: `db.users.find({contacts: {$elemMatch: {phone: "555"}}})`, want: holds("contacts", "contacts.phone")},
		{statement: `db.users.find({"contacts.0.phone": "555"})`, want: field("contacts.0.phone")},
		{statement: `db.users.find({"matrix.0.1": "555"})`, want: field("matrix.0.1")},
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}, {$match: {u: {$elemMatch: {name: "n"}}}}])`, want: holds("u", "u.contact.phone")},
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "guess", foreignField: "email", as: "u"}}])`, want: field("u.email")},
		{statement: `db.users.find({name: "n", "contact.city": "c", "contacts.city": "c", "name.0": "n"})`},
		{statement: `db.orders.find({$where: "this.guess == 'g'"})`},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			a := mustAnalyze(t, tc.statement)
			source, joined := schemasOf(a)
			got := a.MaskedCondition(source, joined)
			if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
				t.Errorf("MaskedCondition = %+v, want %+v", got, tc.want)
			}
		})
	}
}
