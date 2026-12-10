package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase creates the database and then sets its owner with ALTER
// DATABASE, which works where CREATE DATABASE ... OWNER fails because the
// connected role is not a member of the owner role, as on Amazon RDS. It
// requires an owner.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	if err = analysis.RequireOwner("CockroachDB", request); err != nil {
		return "", "", err
	}
	name := quoteDatabaseIdentifier(request.Name)
	collation := ""
	if request.Collation != "" {
		collation = " LC_COLLATE " + quoteDatabaseIdentifier(request.Collation)
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s ENCODING %s%s;\nALTER DATABASE %s OWNER TO %s;", name, quoteDatabaseIdentifier(request.CharacterSet), collation, name, quoteDatabaseIdentifier(request.Owner)), nil
}

// quoteDatabaseIdentifier quotes name in double quotes, doubling any '"' in it.
func quoteDatabaseIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
