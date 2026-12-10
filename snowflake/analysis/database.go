package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase names the database unquoted, so Snowflake stores the name
// upper-cased. It rejects a character set and a collation.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	if err = analysis.RejectCharacterSetAndCollation("Snowflake", request); err != nil {
		return "", "", err
	}
	database = strings.ToUpper(request.Name)
	return database, fmt.Sprintf("CREATE DATABASE %s;", database), nil
}
