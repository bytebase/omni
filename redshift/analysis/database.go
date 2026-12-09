package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase requires an owner.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RequireOwner("Redshift", request)
}

// CreateDatabase names an owner only when it is not the connected user,
// who owns the database by default.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	name := quoteDatabaseIdentifier(request.Name)
	if request.ConnectedUser != "" && request.Owner != request.ConnectedUser {
		return request.Name, fmt.Sprintf("CREATE DATABASE %s WITH\n\tOWNER=%s;", name, quoteDatabaseIdentifier(request.Owner))
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s;", name)
}

// quoteDatabaseIdentifier quotes name in double quotes, doubling any '"' in it.
func quoteDatabaseIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
