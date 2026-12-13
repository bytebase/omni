package analysis

import "github.com/bytebase/omni/analysis"

// errMixUserSystemTables reports a statement that reads user and system tables
// together.
var errMixUserSystemTables = analysis.ErrMixUserSystemTables
