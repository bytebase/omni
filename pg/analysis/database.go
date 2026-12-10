package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase creates the database and then sets its owner with ALTER
// DATABASE, which works where CREATE DATABASE ... OWNER fails because the
// connected role is not a member of the owner role, as on Amazon RDS. It
// requires an owner.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	if err = analysis.RequireOwner("PostgreSQL", request); err != nil {
		return "", "", err
	}
	name := quoteIdentifier(request.Name)
	collation := ""
	if request.Collation != "" {
		collation = " LC_COLLATE " + quoteIdentifier(request.Collation)
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s ENCODING %s%s;\nALTER DATABASE %s OWNER TO %s;", name, quoteIdentifier(request.CharacterSet), collation, name, quoteIdentifier(request.Owner)), nil
}
