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

// CheckCreateDatabase requires a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RequireCharacterSetAndCollation("OCEANBASE", request)
}

// DatabaseName lower-cases the name unless lower_case_table_names is 0.
func (engine) DatabaseName(request analysis.CreateDatabaseRequest) string {
	if request.LowerCaseTableNames != 0 {
		return strings.ToLower(request.Name)
	}
	return request.Name
}

// CreateDatabase creates the database with its character set and collation.
func (e engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	name := strings.ReplaceAll(e.DatabaseName(request), "`", "``")
	return fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET %s COLLATE %s;", name, request.CharacterSet, request.Collation)
}
