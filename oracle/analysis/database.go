package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase refuses every request: Oracle's CREATE DATABASE runs
// only on an instance started NOMOUNT, never over an open connection.
func (engine) CreateDatabase(analysis.CreateDatabaseRequest) (database, script string, err error) {
	return "", "", errors.New("creating Oracle database is not supported")
}
