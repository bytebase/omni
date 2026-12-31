package engines

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/bytebase/omni/metadata"
)

// sourceFields hold a whole CREATE statement in any engine: it is source code.
// An event trigger's tags name commands, such as CREATE TABLE.
var sourceFields = map[string]bool{
	"FunctionMetadata.definition":  true,
	"ProcedureMetadata.definition": true,
	"PackageMetadata.definition":   true,
	"EventTriggerMetadata.tags":    true,
}

// statementFields are the other fields in which an engine's sync stores a whole
// CREATE statement. Each but Snowflake's objects, whose parts its catalog does
// not state, is to be replaced by parts
// (docs/specs/2026-12-30-metadata-fields-mean-one-thing-design.md). An entry
// that no longer holds fails the test.
var statementFields = []string{
	"snowflake ObjectMetadata.definition",
}

// TestSyncsStoreNoStatement holds every engine's sync to parts: no string of
// the metadata is the CREATE statement its server states. A clause with no
// field gets a field, which a reader can compare and a dump can write. A
// deprecated field is for reading what an older sync stored.
func TestSyncsStoreNoStatement(t *testing.T) {
	t.Parallel()

	create := regexp.MustCompile(`(?i)^\s*create\s`)
	goldens, err := filepath.Glob(filepath.Join("..", "*", "driver", "testdata", "sync", "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, goldens)
	found := map[string]bool{}
	for _, golden := range goldens {
		if filepath.Base(golden) == "instance.json" {
			continue
		}
		b, err := os.ReadFile(golden)
		require.NoError(t, err)
		database := &metadata.DatabaseSchemaMetadata{}
		require.NoError(t, protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(b, database), golden)
		engine := strings.Split(filepath.ToSlash(golden), "/")[1]
		eachString(database.ProtoReflect(), func(field, text string, deprecated bool) {
			if deprecated {
				t.Errorf("%s: %s is deprecated and no sync writes it: %.80s", golden, field, text)
			}
			if !create.MatchString(text) || sourceFields[field] {
				return
			}
			key := engine + " " + field
			found[key] = true
			if !slices.Contains(statementFields, key) {
				t.Errorf("%s: %s stores a CREATE statement: %.80s", golden, field, text)
			}
		})
	}
	for _, key := range statementFields {
		if !found[key] {
			t.Errorf("no golden has a CREATE statement in %q: remove its entry", key)
		}
	}
}

// TestSettingFieldsHaveOneStructure holds a field's name to one meaning and one
// structure in every message
// (docs/specs/2026-12-30-metadata-fields-mean-one-thing-design.md): options are
// the entries of a list of settings whose names the engine defines, each
// "name=value" in the engine's order; clauses are any other SQL, each one entry,
// also a setting that is a clause of its own; properties are settings whose
// names a user may choose, so a name may hold a "=".
func TestSettingFieldsHaveOneStructure(t *testing.T) {
	t.Parallel()

	list := func(fd protoreflect.FieldDescriptor) bool {
		return fd.IsList() && fd.Kind() == protoreflect.StringKind
	}
	structures := map[protoreflect.Name]func(protoreflect.FieldDescriptor) bool{
		"options":    list,
		"clauses":    list,
		"properties": protoreflect.FieldDescriptor.IsMap,
	}
	messages := metadata.File_omni_metadata_database_proto.Messages()
	for i := range messages.Len() {
		message := messages.Get(i)
		switch message.Name() {
		case "GraphLabelMetadata":
			// A graph's properties are its columns.
			continue
		case "MongoDBViewMetadata":
			// Its options are one JSON document: buf refuses a new structure under
			// the same name.
			continue
		default:
		}
		for j := range message.Fields().Len() {
			field := message.Fields().Get(j)
			if ok := structures[field.Name()]; ok != nil && !ok(field) {
				t.Errorf("%s.%s has another structure than every other field of its name", message.Name(), field.Name())
			}
		}
	}
}

// eachString calls yield with each string m holds at any depth and the field it
// is in, as Message.field.
func eachString(m protoreflect.Message, yield func(field, text string, deprecated bool)) {
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		name := string(m.Descriptor().Name()) + "." + string(fd.Name())
		value := func(kind protoreflect.Kind, v protoreflect.Value) {
			switch kind {
			case protoreflect.StringKind:
				yield(name, v.String(), fd.Options().(*descriptorpb.FieldOptions).GetDeprecated())
			case protoreflect.MessageKind:
				eachString(v.Message(), yield)
			default:
			}
		}
		switch {
		case fd.IsList():
			for i := range v.List().Len() {
				value(fd.Kind(), v.List().Get(i))
			}
		case fd.IsMap():
			v.Map().Range(func(_ protoreflect.MapKey, v protoreflect.Value) bool {
				value(fd.MapValue().Kind(), v)
				return true
			})
		default:
			value(fd.Kind(), v)
		}
		return true
	})
}
