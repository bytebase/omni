package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase rejects a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RejectCharacterSetAndCollation("Snowflake", request)
}

// CreateDatabase names the database unquoted.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	return fmt.Sprintf("CREATE DATABASE %s;", request.Name)
}
