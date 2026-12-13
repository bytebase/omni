package analysis

import "github.com/bytebase/omni/analysis"

// ErrMixUserSystemTables reports a statement that reads user and system tables
// together.
var ErrMixUserSystemTables = analysis.ErrMixUserSystemTables
