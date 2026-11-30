package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase accepts any character set, collation and owner.
func (engine) CheckCreateDatabase(_ analysis.CreateDatabaseRequest) error {
	return nil
}

// CreateDatabase creates request.Collection: MongoDB has no CREATE
// DATABASE, and creating a database's first collection creates the database.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	name := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`).Replace(request.Collection)
	return fmt.Sprintf(`db.createCollection("%s");`, name)
}
