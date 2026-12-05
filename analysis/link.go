package analysis

import "github.com/bytebase/omni/metadata"

// DatabaseLinker resolves the database links an engine's statements read
// through to the database each one reaches.
type DatabaseLinker interface {
	// SelectDatabaseLink picks the link a statement names out of the synced
	// definitions. found reports whether any definition carries the name; link
	// is nil when the definitions carrying it do not agree on one target.
	SelectDatabaseLink(name string, links []*metadata.LinkedDatabaseMetadata) (link *metadata.LinkedDatabaseMetadata, found bool)
	// LinkTarget parses a link's connect string, false when it names no single
	// service at known addresses.
	LinkTarget(connectString string) (LinkTarget, bool)
}

// LinkTarget is the database a link's connect string names.
type LinkTarget interface {
	// Reaches reports whether a connection to host and port by sid or
	// serviceName reaches the target.
	Reaches(host, port, sid, serviceName string) bool
}
