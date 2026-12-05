package analysis

import "github.com/bytebase/omni/analysis"

var _ analysis.SessionSchemaResolver = Engine

// SessionSchema returns "": a table's name has no schema, only a database.
func (engine) SessionSchema(_, _ string) (string, bool) {
	return "", true
}
