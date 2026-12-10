package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.DatabaseCreator = Engine

// CreateDatabase creates the database on request.Cluster when one is named. It
// rejects a character set and a collation.
func (engine) CreateDatabase(request analysis.CreateDatabaseRequest) (database, script string, err error) {
	if err = analysis.RejectCharacterSetAndCollation("ClickHouse", request); err != nil {
		return "", "", err
	}
	cluster := ""
	if request.Cluster != "" {
		cluster = " ON CLUSTER " + quoteIdentifier(request.Cluster)
	}
	return request.Name, fmt.Sprintf("CREATE DATABASE %s%s;", quoteIdentifier(request.Name), cluster), nil
}

// quoteIdentifier writes name as a ClickHouse backquoted identifier, in which a
// backslash escapes the character after it.
func quoteIdentifier(name string) string {
	return "`" + strings.NewReplacer(`\`, `\\`, "`", "\\`").Replace(name) + "`"
}
