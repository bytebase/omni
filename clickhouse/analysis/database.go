package analysis

import (
	"fmt"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase rejects a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RejectCharacterSetAndCollation("ClickHouse", request)
}

// CreateDatabase creates the database on request.Cluster when one is named.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) string {
	cluster := ""
	if request.Cluster != "" {
		cluster = fmt.Sprintf(" ON CLUSTER `%s`", request.Cluster)
	}
	return fmt.Sprintf("CREATE DATABASE `%s`%s;", request.Name, cluster)
}
