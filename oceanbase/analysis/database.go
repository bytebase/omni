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

// databaseName lower-cases the name unless lower_case_table_names is 0.
func databaseName(request analysis.CreateDatabaseRequest) string {
	if request.LowerCaseTableNames != 0 {
		return strings.ToLower(request.Name)
	}
	return request.Name
}

// CreateDatabase creates the database with its character set and collation.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	database = databaseName(request)
	name := strings.ReplaceAll(database, "`", "``")
	return database, fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET %s COLLATE %s;", name, request.CharacterSet, request.Collation)
}
