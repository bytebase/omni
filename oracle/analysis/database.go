package analysis

import (
	"errors"
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase refuses every request: Oracle's CREATE DATABASE runs
// only on an instance started NOMOUNT, never over an open connection.
func (engine) CheckCreateDatabase(analysis.CreateDatabaseRequest) error {
	return errors.New("creating Oracle database is not supported")
}

// CreateDatabase names the database unquoted.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	return request.Name, fmt.Sprintf("CREATE DATABASE %s;", request.Name)
}
