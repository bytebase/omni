package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var (
	_ analysis.DatabaseCreator    = Engine
	_ analysis.DatabaseNameFolder = Engine
)

// CheckCreateDatabase rejects a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RejectCharacterSetAndCollation("Snowflake", request)
}

// DatabaseName upper-cases the name, as Snowflake stores an unquoted name.
func (engine) DatabaseName(request analysis.CreateDatabaseRequest) string {
	return strings.ToUpper(request.Name)
}

// CreateDatabase names the database unquoted.
func (e engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	return fmt.Sprintf("CREATE DATABASE %s;", e.DatabaseName(request))
}
