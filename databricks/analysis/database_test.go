package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

func TestCreateDatabase(t *testing.T) {
	for _, tc := range []struct {
		request          analysis.CreateDatabaseRequest
		database, script string
	}{
		{analysis.CreateDatabaseRequest{Name: "Sales"}, "sales", "CREATE CATALOG `sales`;"},
		{analysis.CreateDatabaseRequest{Name: "a`b-c", Collation: "UTF8_LCASE"}, "a`b-c", "CREATE CATALOG `a``b-c` DEFAULT COLLATION UTF8_LCASE;"},
	} {
		database, script, err := Engine.CreateDatabase(tc.request)
		require.NoError(t, err)
		require.Equal(t, tc.database, database)
		require.Equal(t, tc.script, script)
		_, err = parser.Parse(script)
		require.NoError(t, err)
	}
	_, _, err := Engine.CreateDatabase(analysis.CreateDatabaseRequest{Name: "a", CharacterSet: "utf8"})
	require.Error(t, err)
}
