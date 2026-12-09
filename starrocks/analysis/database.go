package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase accepts any character set, collation and owner.
func (engine) CheckCreateDatabase(_ analysis.CreateDatabaseRequest) error {
	return nil
}

// CreateDatabase names the database alone.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	return request.Name, fmt.Sprintf("CREATE DATABASE `%s`;", strings.ReplaceAll(request.Name, "`", "``"))
}
