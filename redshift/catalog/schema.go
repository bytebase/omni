package catalog

// Schema represents a PostgreSQL namespace.
type Schema struct {
	OID       uint32
	Name      string
	Relations map[string]*Relation
	Sequences map[string]bool
}
