package catalog

// Column is a relation's column.
type Column struct {
	AttNum    int16
	Name      string
	TypeOID   uint32
	TypeMod   int32
	Collation uint32
}

// Relation is a table, view, or materialized view.
type Relation struct {
	OID           uint32
	Name          string
	Schema        *Schema
	RelKind       byte // one of the RelationKind values
	Columns       []*Column
	RowTypeOID    uint32
	AnalyzedQuery *Query // nil for a table
}

// findRelation locates a relation by schema (or search path) and name.
func (c *Catalog) findRelation(schemaName, relName string) (*Schema, *Relation, error) {
	if schemaName == "" && c.relationResolver != nil {
		// Resolve schema by schema along the search path, so a relation the
		// catalog already has cannot hide one the resolver holds in an earlier
		// schema.
		for _, name := range c.resolverSearchPath() {
			if schema, rel := c.lookupRelation(name, relName); rel != nil {
				return schema, rel, nil
			}
			if err := c.resolveMissingRelation(name, relName); err != nil {
				return nil, nil, err
			}
			if schema, rel := c.lookupRelation(name, relName); rel != nil {
				return schema, rel, nil
			}
		}
	}
	if schema, rel := c.lookupRelation(schemaName, relName); rel != nil {
		return schema, rel, nil
	}
	if err := c.resolveMissingRelation(schemaName, relName); err != nil {
		return nil, nil, err
	}
	if schema, rel := c.lookupRelation(schemaName, relName); rel != nil {
		return schema, rel, nil
	}

	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil, nil, errUndefinedSchema(schemaName)
		}
		return nil, nil, errUndefinedTable(relName)
	}
	return nil, nil, errUndefinedTable(relName)
}

func (c *Catalog) lookupRelation(schemaName, relName string) (*Schema, *Relation) {
	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil, nil
		}
		return s, s.Relations[relName]
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		s := c.schemas[nsOID]
		if s == nil {
			continue
		}
		if r := s.Relations[relName]; r != nil {
			return s, r
		}
	}
	return nil, nil
}
