package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/deparse"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase creates a catalog. Unity Catalog stores its name in lower case
// (https://docs.databricks.com/aws/en/sql/language-manual/sql-ref-names).
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	if request.CharacterSet != "" {
		return "", "", fmt.Errorf("Databricks does not support character set, but got %s", request.CharacterSet)
	}
	database = strings.ToLower(request.Name)
	script = "CREATE CATALOG " + deparse.QuoteIdentifier(database)
	if request.Collation != "" {
		script += " DEFAULT COLLATION " + request.Collation
	}
	return database, script + ";", nil
}
