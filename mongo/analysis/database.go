package analysis

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var (
	_ analysis.DatabaseCreator   = Engine
	_ analysis.InCreatedDatabase = Engine
)

// RunsInCreatedDatabase marks that CreateDatabase's script runs in the
// database it creates.
func (engine) RunsInCreatedDatabase() {}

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
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	name := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`).Replace(request.Collection)
	return fmt.Sprintf(`db.createCollection("%s");`, name)
}
