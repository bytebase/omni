package analysis

import "github.com/bytebase/omni/analysis"

var _ analysis.SessionSchemaResolver = Engine

// SessionSchema returns the selected schema, which the driver puts first on
// the search path. Without one the path is the login's, such as "$user", public.
func (engine) SessionSchema(_, selected string) (string, bool) {
	return selected, selected != ""
}
