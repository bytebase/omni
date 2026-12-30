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
	"cockroachdb IndexMetadata.definition",
	"mssql TriggerMetadata.body",
	"mssql ViewMetadata.definition",
	"oracle TriggerMetadata.body",
	"pg EventTriggerMetadata.definition",
	"pg IndexMetadata.definition",
	"pg RuleMetadata.action",
	"pg RuleMetadata.definition",
	"pg TriggerMetadata.body",
	"redshift IndexMetadata.definition",
	"snowflake ObjectMetadata.definition",
	"snowflake TaskMetadata.definition",
}

// TestSyncsStoreNoStatement holds every engine's sync to parts: no string of
// the metadata is the CREATE statement its server states. A clause with no
// field gets a field, which a reader can compare and a dump can write.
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
		eachString(database.ProtoReflect(), func(field, text string) {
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

// eachString calls yield with each string m holds at any depth and the field it
// is in, as Message.field.
func eachString(m protoreflect.Message, yield func(field, text string)) {
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		name := string(m.Descriptor().Name()) + "." + string(fd.Name())
		value := func(kind protoreflect.Kind, v protoreflect.Value) {
			switch kind {
			case protoreflect.StringKind:
				yield(name, v.String())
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
