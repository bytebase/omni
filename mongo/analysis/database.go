package analysis

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var (
	_ analysis.DatabaseCreator    = Engine
	_ analysis.ExecutionDescriber = Engine
)

// Execution runs CreateDatabase's script in the database it creates.
func (engine) Execution() analysis.Execution {
	return analysis.Execution{CreateDatabaseInDatabase: true}
}

// CheckCreateDatabase requires the collection CreateDatabase creates, and
// accepts any character set, collation and owner.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	if request.Collection == "" {
		return errors.New("collection name is required for MongoDB")
	}
	return nil
}

// CreateDatabase creates request.Collection: MongoDB has no CREATE
// DATABASE, and creating a database's first collection creates the database.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	name := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`).Replace(request.Collection)
	return request.Name, fmt.Sprintf(`db.createCollection("%s");`, name)
}
