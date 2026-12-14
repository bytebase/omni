package validate

import (
	"strings"
	"unicode/utf8"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// unlistedSystemVariables holds the prefixes of system variables that belong to
// servers with no public image to list them from: MySQL Enterprise Edition's
// plugins, NDB Cluster, and Aurora MySQL.
var unlistedSystemVariables = []string{
	"audit_log_", "authentication_", "keyring_", "mysql_firewall_", "thread_pool_",
	"ndb_", "ndbinfo_",
	"aurora_", "aws_", "innodb_aurora_", "server_audit_",
}

// UnknownSystemVariable returns the first assignment under n that sets, inside a
// stored program, a system variable no MySQL server is known to have, or nil.
// MySQL refuses the program with 1193, ER_UNKNOWN_SYSTEM_VARIABLE.
//
// What the server may hold and omni cannot tell is let through: a dotted name,
// which belongs to an installed component or a key cache, and a name past ASCII,
// which the server compares without its accents (SET autocommít = 1 is valid).
func UnknownSystemVariable(n nodes.Node) *nodes.Assignment {
	var found *nodes.Assignment
	nodes.Inspect(n, func(n nodes.Node) bool {
		if a, ok := n.(*nodes.Assignment); ok && found == nil && unknownSystemVariable(a.SystemVariable) {
			found = a
		}
		return found == nil
	})
	return found
}

func unknownSystemVariable(name string) bool {
	if name == "" || IsKnownSystemVariable(name) || strings.Contains(name, ".") {
		return false
	}
	for i := 0; i < len(name); i++ {
		if name[i] >= utf8.RuneSelf {
			return false
		}
	}
	name = strings.ToLower(name)
	for _, prefix := range unlistedSystemVariables {
		if strings.HasPrefix(name, prefix) {
			return false
		}
	}
	return true
}
