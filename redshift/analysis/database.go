package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase names an owner only when it is not the connected user, who
// owns the database by default. It requires an owner.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	if err = analysis.RequireOwner("Redshift", request); err != nil {
		return "", "", err
	}
	name := quoteDatabaseIdentifier(request.Name)
	if request.ConnectedUser != "" && request.Owner != request.ConnectedUser {
		return request.Name, fmt.Sprintf("CREATE DATABASE %s WITH\n\tOWNER=%s;", name, quoteDatabaseIdentifier(request.Owner)), nil
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s;", name), nil
}

// quoteDatabaseIdentifier quotes name in double quotes, doubling any '"' in it.
func quoteDatabaseIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
