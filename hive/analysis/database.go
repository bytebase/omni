package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase requires a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RequireCharacterSetAndCollation("HIVE", request)
}

// CreateDatabase names the database unquoted.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	return request.Name, fmt.Sprintf("CREATE DATABASE %s;", request.Name)
}
