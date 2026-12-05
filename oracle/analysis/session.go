package analysis

import "github.com/bytebase/omni/analysis"

var _ analysis.SessionSchemaResolver = Engine

// SessionSchema returns the selected schema, or else the database: the driver
// sets CURRENT_SCHEMA to it. Without either the session keeps the login's.
func (engine) SessionSchema(database, selected string) (string, bool) {
	if selected != "" {
		return selected, true
	}
	return database, database != ""
}
