package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase names the database alone.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	return request.Name, fmt.Sprintf("CREATE DATABASE `%s`;", strings.ReplaceAll(request.Name, "`", "``")), nil
}
