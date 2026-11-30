package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase requires an owner.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RequireOwner("Redshift", request)
}

// CreateDatabase names an owner only when it is not the connected user,
// who owns the database by default.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	if request.ConnectedUser != "" && request.Owner != request.ConnectedUser {
		return fmt.Sprintf("CREATE DATABASE \"%s\" WITH\n\tOWNER=%q;", request.Name, request.Owner)
	}
	return fmt.Sprintf("CREATE DATABASE \"%s\";", request.Name)
}
