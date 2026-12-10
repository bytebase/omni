package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase names the database unquoted.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	return request.Name, fmt.Sprintf("CREATE DATABASE %s;", request.Name), nil
}
