package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CheckCreateDatabase rejects a character set and a collation.
func (engine) CheckCreateDatabase(request analysis.CreateDatabaseRequest) error {
	return analysis.RejectCharacterSetAndCollation("ClickHouse", request)
}

// CreateDatabase creates the database on request.Cluster when one is named.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string) {
	cluster := ""
	if request.Cluster != "" {
		cluster = " ON CLUSTER " + quoteIdentifier(request.Cluster)
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s%s;", quoteIdentifier(request.Name), cluster)
}

// quoteIdentifier writes name as a ClickHouse backquoted identifier, in which a
// backslash escapes the character after it.
func quoteIdentifier(name string) string {
	return "`" + strings.NewReplacer(`\`, `\\`, "`", "\\`").Replace(name) + "`"
}
