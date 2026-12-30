package engines

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/bytebase/omni/metadata"
)

// TestSyncsStoreNoTableStatement holds every engine's sync to parts: no table
// carries the CREATE statement its server states, and no view's definition is
// one. A clause with no field gets a field, which a reader can compare and a
// dump can write.
func TestSyncsStoreNoTableStatement(t *testing.T) {
	t.Parallel()

	create := regexp.MustCompile(`(?i)^\s*create\s`)
	goldens, err := filepath.Glob(filepath.Join("..", "*", "driver", "testdata", "sync", "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, goldens)
	for _, golden := range goldens {
		if filepath.Base(golden) == "instance.json" {
			continue
		}
		b, err := os.ReadFile(golden)
		require.NoError(t, err)
		database := &metadata.DatabaseSchemaMetadata{}
		require.NoError(t, protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(b, database), golden)
		check := func(kind, name, text string) {
			if create.MatchString(text) {
				t.Errorf("%s: %s %s stores a CREATE statement: %.80s", golden, kind, name, text)
			}
		}
		// SQL Server states a view only as the text it was created with.
		viewIsText := strings.Contains(golden, string(filepath.Separator)+"mssql"+string(filepath.Separator))
		for _, schema := range database.GetSchemas() {
			for _, table := range schema.GetTables() {
				check("table", table.GetName(), table.GetCreateOptions())
			}
			for _, table := range schema.GetExternalTables() {
				check("external table", table.GetName(), table.GetCreateOptions())
			}
			for _, view := range schema.GetViews() {
				if !viewIsText {
					check("view", view.GetName(), view.GetDefinition())
				}
			}
			for _, view := range schema.GetMaterializedViews() {
				check("materialized view", view.GetName(), view.GetDefinition())
			}
		}
	}
}
