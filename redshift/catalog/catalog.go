package catalog

import (
	"sort"
)

// typeKey identifies a type by namespace and name.
type typeKey struct {
	ns   uint32
	name string
}

// castKey identifies a cast by source and target type.
type castKey struct {
	source, target uint32
}

// operKey identifies an operator by name and operand types.
type operKey struct {
	name  string
	left  uint32
	right uint32
}

// Catalog is the in-memory PostgreSQL catalog.
type Catalog struct {
	oidGen *OIDGenerator

	// Schema indexes.
	schemas      map[uint32]*Schema
	schemaByName map[string]*Schema

	// Type indexes (built-in + user-created row types).
	typeByOID  map[uint32]*BuiltinType
	typeByName map[typeKey]*BuiltinType

	// Cast index.
	castIndex map[castKey]*BuiltinCast

	// Operator indexes.
	operByOID map[uint32]*BuiltinOperator
	operByKey map[operKey][]*BuiltinOperator

	// Proc indexes.
	procByOID  map[uint32]*BuiltinProc
	procByName map[string][]*BuiltinProc

	// Relation index.
	relationByOID map[uint32]*Relation

	// User-defined functions/procedures.
	userProcs map[uint32]*userProc

	// Search path (schema names). pg_catalog is always searched implicitly.
	// Names are stored without validation — non-existent schemas are skipped
	// at lookup time, matching PostgreSQL's behavior.
	searchPath []string

	// Temporary CTE list for recursive CTE analysis. Set during analysis of
	// the recursive term so that nested analyzeSelectStmt calls can see the
	// partially-defined CTE.
	// pg: src/backend/parser/analyze.c — determineRecursiveColTypes
	visibleCTEs []*CommonTableExprQ

	relationResolver        RelationResolver
	relationResolutionStack map[string]bool
}

// New creates a fully initialized Catalog with all built-in data indexed.
func New() *Catalog {
	c := &Catalog{
		oidGen:                  NewOIDGenerator(),
		schemas:                 make(map[uint32]*Schema),
		schemaByName:            make(map[string]*Schema),
		typeByOID:               make(map[uint32]*BuiltinType, len(BuiltinTypes)),
		typeByName:              make(map[typeKey]*BuiltinType, len(BuiltinTypes)),
		castIndex:               make(map[castKey]*BuiltinCast, len(BuiltinCasts)),
		operByOID:               make(map[uint32]*BuiltinOperator, len(BuiltinOperators)),
		operByKey:               make(map[operKey][]*BuiltinOperator, len(BuiltinOperators)),
		procByOID:               make(map[uint32]*BuiltinProc, len(BuiltinProcs)),
		procByName:              make(map[string][]*BuiltinProc),
		relationByOID:           make(map[uint32]*Relation),
		userProcs:               make(map[uint32]*userProc),
		relationResolutionStack: make(map[string]bool),
	}

	// Index types.
	for i := range BuiltinTypes {
		t := &BuiltinTypes[i]
		c.typeByOID[t.OID] = t
		c.typeByName[typeKey{ns: t.Namespace, name: t.TypeName}] = t
	}

	// Index casts.
	for i := range BuiltinCasts {
		cast := &BuiltinCasts[i]
		c.castIndex[castKey{source: cast.Source, target: cast.Target}] = cast
	}

	// Index operators.
	for i := range BuiltinOperators {
		op := &BuiltinOperators[i]
		c.operByOID[op.OID] = op
		key := operKey{name: op.Name, left: op.Left, right: op.Right}
		c.operByKey[key] = append(c.operByKey[key], op)
	}

	// Index procs.
	for i := range BuiltinProcs {
		p := &BuiltinProcs[i]
		c.procByOID[p.OID] = p
		c.procByName[p.Name] = append(c.procByName[p.Name], p)
	}

	// Create built-in schemas.
	c.addSchema(PGCatalogNamespace, "pg_catalog")
	c.addSchema(PGToastNamespace, "pg_toast")
	c.addSchema(PublicNamespace, "public")

	// Default search path: public, pg_catalog (implicit).
	c.searchPath = []string{"public"}

	return c
}

// SetRelationResolver installs a lazy relation resolver used when relation
// lookup misses the in-memory catalog.
func (c *Catalog) SetRelationResolver(resolver RelationResolver) {
	c.relationResolver = resolver
}

func (c *Catalog) addSchema(oid uint32, name string) {
	s := &Schema{
		OID:       oid,
		Name:      name,
		Relations: make(map[string]*Relation),
		Sequences: make(map[string]bool),
	}
	c.schemas[oid] = s
	c.schemaByName[name] = s
}

// TypeByOID returns the type with the given OID, or nil.
func (c *Catalog) TypeByOID(oid uint32) *BuiltinType {
	return c.typeByOID[oid]
}

// LookupCast returns the cast from source to target, or nil.
func (c *Catalog) LookupCast(source, target uint32) *BuiltinCast {
	return c.castIndex[castKey{source: source, target: target}]
}

// LookupProcByOID returns the proc with the given OID, or nil.
func (c *Catalog) LookupProcByOID(oid uint32) *BuiltinProc {
	return c.procByOID[oid]
}

// GetSchema returns the schema with the given name, or nil.
func (c *Catalog) GetSchema(name string) *Schema {
	return c.schemaByName[name]
}

// GetRelationByOID returns the relation with the given OID, or nil.
func (c *Catalog) GetRelationByOID(oid uint32) *Relation {
	return c.relationByOID[oid]
}

// GetRelation returns the relation in the given schema, or nil.
// If schema is empty, the search path is used.
func (c *Catalog) GetRelation(schema, name string) *Relation {
	if schema != "" {
		s := c.schemaByName[schema]
		if s == nil {
			return nil
		}
		return s.Relations[name]
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		s := c.schemas[nsOID]
		if s == nil {
			continue
		}
		if r := s.Relations[name]; r != nil {
			return r
		}
	}
	return nil
}

// SetSearchPath sets the schema search path by name.
// Non-existent schemas are accepted and silently skipped at lookup time,
// matching PostgreSQL's behavior.
//
// pg: src/backend/utils/init/postinit.c — InitializeSearchPath
func (c *Catalog) SetSearchPath(schemas []string) {
	c.searchPath = schemas
}

// searchPathWithCatalog resolves the search path to namespace OIDs,
// appending pg_catalog if not explicitly listed. Non-existent schemas are silently skipped.
//
// pg: src/backend/catalog/namespace.c — preprocessNamespacePath, finalNamespacePath
func (c *Catalog) searchPathWithCatalog() []uint32 {
	hasPGCatalog := false

	// The catalog has no session user, so $user names no schema.
	expanded := make([]string, 0, len(c.searchPath)+1)
	for _, name := range c.searchPath {
		if name == "$user" {
			continue
		}
		if name == "pg_catalog" {
			hasPGCatalog = true
		}
		expanded = append(expanded, name)
	}

	if !hasPGCatalog {
		expanded = append(expanded, "pg_catalog")
	}

	// Resolve to OIDs, skipping non-existent schemas and duplicates.
	seen := make(map[uint32]bool, len(expanded))
	oids := make([]uint32, 0, len(expanded))
	for _, name := range expanded {
		s := c.schemaByName[name]
		if s == nil {
			continue
		}
		if seen[s.OID] {
			continue
		}
		seen[s.OID] = true
		oids = append(oids, s.OID)
	}
	return oids
}

// resolveTargetSchema determines the schema for a DDL operation.
// If schemaName is given, it must exist. Otherwise, the first existing schema in the search path is used.
func (c *Catalog) resolveTargetSchema(schemaName string) (*Schema, error) {
	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil, errUndefinedSchema(schemaName)
		}
		return s, nil
	}
	for _, name := range c.searchPath {
		if s := c.schemaByName[name]; s != nil {
			return s, nil
		}
	}
	return nil, errUndefinedSchema("(none)")
}

// UserSchemas returns all user-created schemas (excludes pg_catalog, pg_toast).
// Schemas are returned sorted by OID.
func (c *Catalog) UserSchemas() []*Schema {
	result := make([]*Schema, 0, len(c.schemas))
	for _, s := range c.schemas {
		if s.OID == PGCatalogNamespace || s.OID == PGToastNamespace {
			continue
		}
		result = append(result, s)
	}
	// Sort by OID for deterministic output.
	sort.Slice(result, func(i, j int) bool {
		return result[i].OID < result[j].OID
	})
	return result
}

// AllProcNames returns all unique procedure/function names, sorted.
func (c *Catalog) AllProcNames() []string {
	names := make([]string, 0, len(c.procByName))
	for name := range c.procByName {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// FormatType formats a type OID and typmod into a human-readable type name.
func (c *Catalog) FormatType(typeOID uint32, typmod int32) string {
	return c.formatType(typeOID, typmod)
}

// TypeIsVisible checks whether a type is visible in the current search path.
// A type is visible if its namespace is in the search path and no type with
// the same name appears in an earlier search path entry.
//
// pg: src/backend/catalog/namespace.c — TypeIsVisibleExt
func (c *Catalog) TypeIsVisible(typOID uint32) bool {
	t := c.typeByOID[typOID]
	if t == nil {
		return false
	}

	typNamespace := t.Namespace

	// Quick check: pg_catalog types are always visible.
	if typNamespace == PGCatalogNamespace {
		return true
	}

	// Check if the type's namespace is in the active search path at all.
	searchOIDs := c.searchPathWithCatalog()
	inPath := false
	for _, nsOID := range searchOIDs {
		if nsOID == typNamespace {
			inPath = true
			break
		}
	}
	if !inPath {
		return false
	}

	// It's in the path, but might be hidden by a same-named type earlier.
	// pg: TypeIsVisibleExt — slow check for conflicting types
	typName := t.TypeName
	for _, nsOID := range searchOIDs {
		if nsOID == typNamespace {
			// Found it first in path.
			return true
		}
		// Check if a different type with the same name exists in this namespace.
		if other := c.typeByName[typeKey{ns: nsOID, name: typName}]; other != nil {
			// Found something else first in path — hidden.
			return false
		}
	}

	return false
}

// LoadSQL runs sql on a new catalog. On an error it also returns the catalog,
// holding what the statements before the failing one created.
func LoadSQL(sql string) (*Catalog, error) {
	c := New()
	return c, c.Exec(sql)
}
