package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase names the database unquoted. It rejects a character set and a
// collation.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	if err = analysis.RejectCharacterSetAndCollation("Spanner", request); err != nil {
		return "", "", err
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s;", request.Name), nil
}
