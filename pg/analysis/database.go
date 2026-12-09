package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase requires an owner.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RequireOwner("PostgreSQL", request)
}

// CreateDatabase creates the database and then sets its owner with ALTER
// DATABASE, which works where CREATE DATABASE ... OWNER fails because the
// connected role is not a member of the owner role, as on Amazon RDS.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	name := quoteIdentifier(request.Name)
	collation := ""
	if request.Collation != "" {
		collation = " LC_COLLATE " + quoteIdentifier(request.Collation)
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s ENCODING %s%s;\nALTER DATABASE %s OWNER TO %s;", name, quoteIdentifier(request.CharacterSet), collation, name, quoteIdentifier(request.Owner))
}
