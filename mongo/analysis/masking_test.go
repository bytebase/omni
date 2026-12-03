package analysis_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mongo/analysis"
)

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

// testMasking is the Masking of an instance where users has usersSchema in
// shop, the current database, and in hr; shop also holds orders, which has no
// schema, and a view of users.
func testMasking() *analysis.Masking {
	return analysis.NewMasking("shop", func(database string) (*document.Database, error) {
		users := document.Table{Name: "users", Schema: usersSchema}
		switch database {
		case "shop":
			view := &metadata.ViewMetadata{Name: "usersView", Definition: `{"viewOn": "users", "pipeline": []}`}
			broken := &metadata.ViewMetadata{Name: "broken", Definition: `{}`}
			return &document.Database{
				Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Views: []*metadata.ViewMetadata{view, broken}}}},
				Tables:   []document.Table{users, {Name: "orders"}},
			}, nil
		case "hr":
			return &document.Database{Tables: []document.Table{users}}, nil
		case "down":
			return nil, errDown
		default:
			return &document.Database{}, nil
		}
	})
}

var errDown = errors.New("down")

func TestMaskingCheckReads(t *testing.T) {
	users := &analysis.Namespace{Database: "shop", Collection: "users"}
	unplaced := &analysis.MaskingRefusal{}
	tests := []struct {
		statement string
		want      *analysis.MaskingRefusal
	}{
		{statement: `db.users.find({name: "a"}, {name: 1})`},
		{statement: `db.users.findOne()`},
		{statement: `db.orders.find()`},
		{statement: `db.orders.countDocuments({})`},
		{statement: `db.users.aggregate([{$match: {name: "a"}}, {$set: {tier: 1}}])`},
		{statement: `db.users.aggregate([{$group: {_id: "$email"}}])`, want: unplaced},
		{statement: `db.users.aggregate([{$set: {leak: "$email"}}])`, want: unplaced},
		{statement: `db.users.find({}, {leak: "$email"})`, want: unplaced},
		{statement: `db.users.countDocuments({})`, want: unplaced},
		{statement: `db.users.distinct("email")`, want: unplaced},
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}])`},
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}, {$graphLookup: {from: "users", startWith: "$s", connectFromField: "s", connectToField: "_id", as: "s"}}])`},
		{statement: `db.orders.aggregate([{$unionWith: "orders"}])`},
		{statement: `db.orders.aggregate([{$unionWith: "users"}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.orders.aggregate([{$unionWith: {coll: "users", pipeline: [{$match: {}}]}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.orders.aggregate([{$facet: {a: [{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}]}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.orders.aggregate([{$lookup: {from: "users", pipeline: [{$match: {}}], as: "u"}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "a.b"}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}, {$set: {leak: "$u.email"}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.orders.aggregate([{$lookup: {from: {db: "shop", coll: "users"}, localField: "u", foreignField: "_id", as: "u"}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.orders.aggregate([{$lookup: {from: {db: "hr", coll: "users"}, localField: "u", foreignField: "_id", as: "u"}}])`, want: &analysis.MaskingRefusal{Read: &analysis.Namespace{Database: "hr", Collection: "users"}}},
		// Masking places the first join's documents but not the second's.
		{statement: `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}, {$lookup: {from: {db: "shop", coll: "users"}, localField: "v", foreignField: "_id", as: "v"}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.usersView.find()`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.orders.aggregate([{$lookup: {from: "usersView", localField: "u", foreignField: "_id", as: "u"}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.users.aggregate([{$lookup: {from: "usersView", localField: "u", foreignField: "_id", as: "u"}}])`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.broken.find()`, want: &analysis.MaskingRefusal{Read: &analysis.Namespace{Database: "shop", Collection: "broken"}}},
		{statement: `db.runCommand({aggregate: "orders", pipeline: [{$unionWith: "users"}], cursor: {}})`, want: &analysis.MaskingRefusal{Read: users}},
		{statement: `db.getSiblingDB("other").users.find()`},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			got, err := testMasking().Check(mustAnalyze(t, tc.statement))
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Check = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}

	array := analysis.NewMasking("shop", func(string) (*document.Database, error) {
		return &document.Database{Tables: []document.Table{{Name: "users", Schema: &document.Schema{Type: document.Array, Items: usersSchema}}}}, nil
	})
	got, err := array.Check(mustAnalyze(t, `db.users.aggregate([{$lookup: {from: "users", localField: "a", foreignField: "b", as: "u"}}, {$match: {email: "g"}}])`))
	if want := (&analysis.MaskingRefusal{Condition: &analysis.MaskedCondition{Path: "email", Field: "email", Tag: "PII"}}); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Check of a collection whose schema is an array = %+v, %v; want %+v", got, err, want)
	}

	if got, err := testMasking().Check(nil); got != nil || err != nil {
		t.Errorf("Check(nil) = %+v, %v", got, err)
	}
	_, err = testMasking().Check(mustAnalyze(t, `db.orders.aggregate([{$lookup: {from: {db: "down", coll: "c"}, localField: "u", foreignField: "_id", as: "u"}}])`))
	if !errors.Is(err, errDown) {
		t.Errorf("Check of a database that does not load: %v", err)
	}
}

func TestResultSchema(t *testing.T) {
	join := mustAnalyze(t, `db.orders.aggregate([{$lookup: {from: "users", localField: "u", foreignField: "_id", as: "u"}}, {$lookup: {from: "items", localField: "i", foreignField: "_id", as: "i"}}])`)
	mask := func(tag string, value any) (any, bool, error) {
		if tag == "none" {
			return value, false, nil
		}
		return "***", true, nil
	}
	const doc = `{"email":"o","i":[{"email":"i"}],"n":9007199254740993,"u":[{"email":"e","name":"n"}]}`
	tests := []struct {
		name   string
		source *document.Schema
		joined []*document.Schema
		want   string
	}{
		{name: "source with no schema", joined: []*document.Schema{usersSchema, nil}, want: `{"email":"o","i":[{"email":"i"}],"n":9007199254740993,"u":[{"email":"***","name":"n"}]}`},
		{name: "source with an empty schema", source: &document.Schema{Type: document.Object}, joined: []*document.Schema{usersSchema, nil}, want: `{"email":"o","i":[{"email":"i"}],"n":9007199254740993,"u":[{"email":"***","name":"n"}]}`},
		{name: "source with a schema", source: usersSchema, joined: []*document.Schema{nil, usersSchema}, want: `{"email":"***","i":[{"email":"***"}],"n":9007199254740993,"u":[{"email":"e","name":"n"}]}`},
		{name: "source tagged whole", source: taggedField, joined: []*document.Schema{usersSchema, nil}, want: `"***"`},
		{name: "source with a tag that names no masking", source: &document.Schema{Type: document.Object, Tag: "none", Properties: usersSchema.Properties}, joined: []*document.Schema{{Tag: "none", Properties: usersSchema.Properties}, nil}, want: `{"email":"***","i":[{"email":"i"}],"n":9007199254740993,"u":[{"email":"***","name":"n"}]}`},
		{name: "source an array", source: &document.Schema{Type: document.Array, Items: usersSchema}, joined: []*document.Schema{usersSchema, nil}, want: `{"email":"***","i":[{"email":"i"}],"n":9007199254740993,"u":[{"email":"***","name":"n"}]}`},
		{name: "source an array with a tag that names no masking", source: &document.Schema{Type: document.Array, Tag: "none", Items: usersSchema}, joined: []*document.Schema{usersSchema, nil}, want: `{"email":"***","i":[{"email":"i"}],"n":9007199254740993,"u":[{"email":"***","name":"n"}]}`},
		{name: "no schemas", joined: []*document.Schema{nil, nil}, want: doc},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := &document.Database{Tables: []document.Table{{Name: "orders", Schema: tc.source}, {Name: "users", Schema: tc.joined[0]}, {Name: "items", Schema: tc.joined[1]}}}
			masking := analysis.NewMasking("shop", func(string) (*document.Database, error) { return db, nil })
			schema, err := masking.ResultSchema(join)
			if err != nil {
				t.Fatal(err)
			}
			got, err := document.MaskJSON(doc, schema, mask)
			if err != nil || got != tc.want {
				t.Errorf("masked by ResultSchema = %s, %v; want %s", got, err, tc.want)
			}
		})
	}
	if _, ok := usersSchema.Properties["u"]; ok {
		t.Error("ResultSchema changed the source schema")
	}

	for _, a := range []*analysis.StatementAnalysis{nil, mustAnalyze(t, `db.users.countDocuments({})`), mustAnalyze(t, `db.orders.find()`)} {
		if schema, err := testMasking().ResultSchema(a); schema != nil || err != nil {
			t.Errorf("ResultSchema of %+v = %v, %v", a, schema, err)
		}
	}
}

func TestMaskingCheckConditions(t *testing.T) {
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
			var want *analysis.MaskingRefusal
			if tc.want != nil {
				want = &analysis.MaskingRefusal{Condition: tc.want}
			}
			got, err := testMasking().Check(mustAnalyze(t, tc.statement))
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("Check = %+v, %v; want %+v", got, err, want)
			}
		})
	}
}
