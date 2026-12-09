package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase rejects a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RejectCharacterSetAndCollation("Snowflake", request)
}

// CreateDatabase names the database unquoted, so Snowflake stores the name
// upper-cased.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	database = strings.ToUpper(request.Name)
	return database, fmt.Sprintf("CREATE DATABASE %s;", database)
}
