package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase requires a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RequireCharacterSetAndCollation("OCEANBASE", request)
}

// CreateDatabase creates the database with its character set and collation.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	name := strings.ReplaceAll(request.Name, "`", "``")
	return fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET %s COLLATE %s;", name, request.CharacterSet, request.Collation)
}
