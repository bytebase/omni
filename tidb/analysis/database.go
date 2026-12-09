package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase requires a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RequireCharacterSetAndCollation("TIDB", request)
}

// CreateDatabase creates the database with its character set and collation.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	return request.Name, fmt.Sprintf("CREATE DATABASE %s CHARACTER SET %s COLLATE %s;", quoteIdentifier(request.Name), request.CharacterSet, request.Collation)
}
