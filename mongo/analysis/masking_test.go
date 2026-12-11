package analysis_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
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

func TestStatementsMaskingCheck(t *testing.T) {
	tests := []struct {
		statement string
		want      *document.Refusal
	}{
		{statement: `db.users.find({name: "a"}, {name: 1})`},
		{statement: `db.users.aggregate([{$group: {_id: "$email"}}])`, want: &document.Refusal{Message: `MongoDB aggregate() with stage "$group" on collection "users" is not supported for dynamic masking. Supported operations are find(), findOne(), and aggregate() with shape-preserving stages only`}},
		{statement: `db.users.find({}, {leak: "$email"})`, want: &document.Refusal{Message: `MongoDB find() with a projection that computes a field on collection "users" is not supported for dynamic masking. A projection may only include or exclude fields`}},
		{statement: `db.users.countDocuments({})`, want: &document.Refusal{Message: `MongoDB operation "countDocuments()" on collection "users" is not supported for dynamic masking in this release. Supported operations are find() and findOne()`}},
		{statement: `db.usersView.find()`, want: &document.Refusal{Message: `the query reads collection "users" of database "shop", which has data masking, through a view, another database, $unionWith, $facet, a $lookup pipeline or a $lookup whose "as" is a dotted path; MongoDB dynamic masking supports reading it directly or joining it by localField and foreignField`}},
		{statement: `db.users.find({email: "g"})`, want: &document.Refusal{Message: `using masked field "email" in query predicate is not allowed`, Condition: true}},
		{statement: `db.users.find({contact: {phone: "5"}})`, want: &document.Refusal{Message: `using field "contact", which holds masked field "contact.phone", in query predicate is not allowed`, Condition: true}},
		{statement: `db.users.find({$where: "this.email == 'g'"})`, want: &document.Refusal{Message: `using "$where" in query predicate is not allowed on a collection with data masking`, Condition: true}},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			err := testMasking().Statements([]*analysis.StatementAnalysis{nil, mustAnalyze(t, `db.orders.find()`), mustAnalyze(t, tc.statement)}).Check(context.Background())
			var got *document.Refusal
			if tc.want == nil && err != nil || tc.want != nil && (!errors.As(err, &got) || *got != *tc.want) {
				t.Errorf("Check = %v, want %+v", err, tc.want)
			}
		})
	}
	err := testMasking().Statements([]*analysis.StatementAnalysis{mustAnalyze(t, `db.orders.aggregate([{$lookup: {from: {db: "down", coll: "c"}, localField: "u", foreignField: "_id", as: "u"}}])`)}).Check(context.Background())
	if !errors.Is(err, errDown) {
		t.Errorf("Check of a database that does not load: %v", err)
	}
}

func TestStatementsMaskingMaskResult(t *testing.T) {
	mask := func(tag string, value any) (any, bool, error) { return "***", true, nil }
	masking := testMasking().Statements([]*analysis.StatementAnalysis{mustAnalyze(t, `db.users.find()`), mustAnalyze(t, `db.orders.find()`)})
	rows := [][]string{{`{"name":"n","email":"e"}`, `{"email":"e"}`}, {""}, {}}
	if err := masking.MaskResult(0, nil, rows, mask); err != nil {
		t.Fatal(err)
	}
	if want := [][]string{{`{"email":"***","name":"n"}`, `{"email":"e"}`}, {""}, {}}; !reflect.DeepEqual(rows, want) {
		t.Errorf("MaskResult = %q, want %q", rows, want)
	}
	for i := range 3 {
		rows := [][]string{{`{"email":"e"}`}}
		if err := masking.MaskResult(i+1, nil, rows, mask); err != nil || rows[0][0] != `{"email":"e"}` {
			t.Errorf("MaskResult of statement %d = %q, %v", i+1, rows, err)
		}
	}
	err := masking.MaskResult(0, nil, [][]string{{"{"}}, mask)
	if err == nil || !strings.HasPrefix(err.Error(), "failed to mask MongoDB response: ") {
		t.Errorf("MaskResult of a document that does not decode: %v", err)
	}
}

func TestMaskingDefaultTag(t *testing.T) {
	byTag := func(tag string, _ any) (any, bool, error) {
		return "[" + tag + "]", true, nil
	}
	sourceSchema := &document.Schema{
		Type:       document.Object,
		DefaultTag: "__bb_coll_users#1",
		Properties: map[string]*document.Schema{
			"public": {Exempt: true},
			"secret": {Tag: "bb.secret#1"},
			"nested": {
				Type:       document.Object,
				DefaultTag: "__bb_nested#1",
				Properties: map[string]*document.Schema{"ok": {Exempt: true}},
			},
		},
	}
	joinedStrong := &document.Schema{
		Type: document.Object,
		Properties: map[string]*document.Schema{
			"ssn": {Tag: "bb.ssn#1"},
		},
	}
	joinedDefault := &document.Schema{
		Type:       document.Object,
		DefaultTag: "__bb_coll_audit#1",
	}
	db := &document.Database{
		Tables: []document.Table{
			{Name: "users", Schema: sourceSchema},
			{Name: "orders", Schema: nil},
			{Name: "profiles", Schema: joinedStrong},
			{Name: "audit", Schema: joinedDefault},
		},
	}
	masking := analysis.NewMasking("shop", func(string) (*document.Database, error) { return db, nil })

	// Result masking with DefaultTag + Exempt: exempt unmasked, known strong tag wins, unknown gets DefaultTag.
	findStmt := mustAnalyze(t, `db.users.find()`)
	schema, err := masking.ResultSchema(findStmt)
	if err != nil {
		t.Fatal(err)
	}
	got, err := document.MaskJSON(`{"public":{"a":"ok"},"secret":"s","extra":{"k":"e"},"nested":{"ok":"1","other":"2"}}`, schema, byTag)
	want := `{"extra":{"k":"[__bb_coll_users#1]"},"nested":{"ok":"1","other":"[__bb_nested#1]"},"public":{"a":"ok"},"secret":"[bb.secret#1]"}`
	if err != nil || got != want {
		t.Errorf("find MaskJSON = %s, %v; want %s", got, err, want)
	}

	// Predicates: exempt fields (and their descendants) allowed; unknown and strong fields refused without leaking raw tag names.
	for _, allowed := range []string{
		`db.users.find({public: "ok"})`,
		`db.users.find({"public.a": "ok"})`,
		`db.users.find({"nested.ok": "1"})`,
	} {
		if refusal, err := masking.Check(mustAnalyze(t, allowed)); err != nil || refusal != nil {
			t.Errorf("Check(%s) = %+v, %v; want nil", allowed, refusal, err)
		}
	}
	for _, tc := range []struct {
		stmt string
		want string
	}{
		{stmt: `db.users.find({extra: "e"})`, want: `using masked field "extra" in query predicate is not allowed`},
		{stmt: `db.users.find({secret: "s"})`, want: `using masked field "secret" in query predicate is not allowed`},
		{stmt: `db.users.find({nested: {ok: "1"}})`, want: `using masked field "nested" in query predicate is not allowed`},
		{stmt: `db.users.find({$where: "1"})`, want: `using "$where" in query predicate is not allowed on a collection with data masking`},
	} {
		err := masking.Statements([]*analysis.StatementAnalysis{mustAnalyze(t, tc.stmt)}).Check(context.Background())
		var refusal *document.Refusal
		if !errors.As(err, &refusal) || refusal.Message != tc.want || !refusal.Condition {
			t.Errorf("Statements.Check(%s) = %v; want refusal %q", tc.stmt, err, tc.want)
		}
		if strings.Contains(refusal.Message, "__bb_") || strings.Contains(refusal.Message, "bb.secret") {
			t.Errorf("refusal leaked raw tag: %q", refusal.Message)
		}
	}

	// $lookup join from source with DefaultTag into:
	// (a) unmasked (nil) collection: joined docs stay unmasked.
	joinUnmasked := mustAnalyze(t, `db.users.aggregate([{$lookup: {from: "orders", localField: "public", foreignField: "userId", as: "ord"}}])`)
	joinUnmaskedSchema, err := masking.ResultSchema(joinUnmasked)
	if err != nil {
		t.Fatal(err)
	}
	got, err = document.MaskJSON(`{"public":"ok","extra":"e","ord":[{"total":100,"note":"plain"}]}`, joinUnmaskedSchema, byTag)
	want = `{"extra":"[__bb_coll_users#1]","ord":[{"note":"plain","total":100}],"public":"ok"}`
	if err != nil || got != want {
		t.Errorf("join unmasked MaskJSON = %s, %v; want %s", got, err, want)
	}
	if refusal, err := masking.Check(mustAnalyze(t, `db.users.aggregate([{$lookup: {from: "orders", localField: "public", foreignField: "userId", as: "ord"}}, {$match: {"ord.total": 100}}])`)); err != nil || refusal != nil {
		t.Errorf("Check predicate on unmasked join = %+v, %v; want nil", refusal, err)
	}
	if refusal, err := masking.Check(mustAnalyze(t, `db.users.aggregate([{$lookup: {from: "orders", localField: "public", foreignField: "userId", as: "ord"}}, {$match: {extra: "e"}}])`)); err != nil || refusal == nil || refusal.Condition == nil {
		t.Errorf("Check predicate on source unknown field after join = %+v, %v; want condition refusal", refusal, err)
	}

	// (b) collection with field tags only (no DefaultTag): field tags mask, untagged joined fields stay unmasked.
	joinStrong := mustAnalyze(t, `db.users.aggregate([{$lookup: {from: "profiles", localField: "public", foreignField: "userId", as: "prof"}}])`)
	joinStrongSchema, err := masking.ResultSchema(joinStrong)
	if err != nil {
		t.Fatal(err)
	}
	got, err = document.MaskJSON(`{"public":"ok","extra":"e","prof":[{"ssn":"123","bio":"hi"}]}`, joinStrongSchema, byTag)
	want = `{"extra":"[__bb_coll_users#1]","prof":[{"bio":"hi","ssn":"[bb.ssn#1]"}],"public":"ok"}`
	if err != nil || got != want {
		t.Errorf("join strong MaskJSON = %s, %v; want %s", got, err, want)
	}
	if refusal, err := masking.Check(mustAnalyze(t, `db.users.aggregate([{$lookup: {from: "profiles", localField: "public", foreignField: "userId", as: "prof"}}, {$match: {"prof.bio": "hi"}}])`)); err != nil || refusal != nil {
		t.Errorf("Check predicate on unmasked joined field = %+v, %v; want nil", refusal, err)
	}

	// (c) collection with its own DefaultTag: joined DefaultTag overrides source DefaultTag.
	joinAudit := mustAnalyze(t, `db.users.aggregate([{$lookup: {from: "audit", localField: "public", foreignField: "userId", as: "aud"}}])`)
	joinAuditSchema, err := masking.ResultSchema(joinAudit)
	if err != nil {
		t.Fatal(err)
	}
	got, err = document.MaskJSON(`{"public":"ok","extra":"e","aud":[{"msg":"secret"}]}`, joinAuditSchema, byTag)
	want = `{"aud":[{"msg":"[__bb_coll_audit#1]"}],"extra":"[__bb_coll_users#1]","public":"ok"}`
	if err != nil || got != want {
		t.Errorf("join audit MaskJSON = %s, %v; want %s", got, err, want)
	}
}

func TestMaskingDatabaseDefault(t *testing.T) {
	byTag := func(tag string, _ any) (any, bool, error) {
		return "[" + tag + "]", true, nil
	}
	defaultSchema := &document.Schema{DefaultTag: "__bb_default#1"}
	errFail := errors.New("default lookup failed")

	db := &document.Database{
		Tables: []document.Table{
			{Name: "exempt", Schema: nil},
		},
		Default: func(table string) (*document.Schema, error) {
			if table == "broken" {
				return nil, errFail
			}
			return defaultSchema, nil
		},
	}
	masking := analysis.NewMasking("shop", func(string) (*document.Database, error) { return db, nil })

	// Unsynced collection gets Database.Default for ResultSchema, Check, and uncoveredRead.
	stmt := mustAnalyze(t, `db.unsynced.find()`)
	schema, err := masking.ResultSchema(stmt)
	if err != nil {
		t.Fatal(err)
	}
	got, err := document.MaskJSON(`{"any":"val"}`, schema, byTag)
	if err != nil || got != `{"any":"[__bb_default#1]"}` {
		t.Errorf("unsynced MaskJSON = %s, %v", got, err)
	}
	if refusal, err := masking.Check(mustAnalyze(t, `db.unsynced.find({any: "val"})`)); err != nil || refusal == nil || refusal.Condition == nil {
		t.Errorf("Check unsynced predicate = %+v, %v; want refusal", refusal, err)
	}
	if refusal, err := masking.Check(mustAnalyze(t, `db.exempt.aggregate([{$unionWith: "unsynced"}])`)); err != nil || refusal == nil || refusal.Read == nil {
		t.Errorf("Check uncoveredRead on unsynced = %+v, %v; want Read refusal", refusal, err)
	}
	// Listed table with nil schema stays unmasked.
	if refusal, err := masking.Check(mustAnalyze(t, `db.exempt.find({any: "val"})`)); err != nil || refusal != nil {
		t.Errorf("Check exempt = %+v, %v; want nil", refusal, err)
	}
	// Error from Database.Default propagates.
	if _, err := masking.Check(mustAnalyze(t, `db.broken.find()`)); !errors.Is(err, errFail) {
		t.Errorf("Check broken error = %v, want %v", err, errFail)
	}
	if _, err := masking.Check(mustAnalyze(t, `db.exempt.aggregate([{$unionWith: "broken"}])`)); !errors.Is(err, errFail) {
		t.Errorf("Check unionWith broken error = %v, want %v", err, errFail)
	}
}
