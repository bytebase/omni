package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase requires an owner.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RequireOwner("CockroachDB", request)
}

// CreateDatabase creates the database and then sets its owner with ALTER
// DATABASE, which works where CREATE DATABASE ... OWNER fails because the
// connected role is not a member of the owner role, as on Amazon RDS.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	collation := ""
	if request.Collation != "" {
		collation = fmt.Sprintf(" LC_COLLATE %q", request.Collation)
	}
	return fmt.Sprintf("CREATE DATABASE \"%s\" ENCODING %q%s;\nALTER DATABASE \"%s\" OWNER TO \"%s\";", request.Name, request.CharacterSet, collation, request.Name, request.Owner)
}
