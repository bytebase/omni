package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase creates the database with its character set and collation. It
// requires a character set and a collation.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	if err = analysis.RequireCharacterSetAndCollation("TIDB", request); err != nil {
		return "", "", err
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s CHARACTER SET %s COLLATE %s;", quoteIdentifier(request.Name), request.CharacterSet, request.Collation), nil
}
