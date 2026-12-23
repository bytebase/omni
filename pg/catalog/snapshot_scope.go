package catalog

import nodes "github.com/bytebase/omni/pg/ast"

// What a catalog loaded from a Bytebase snapshot holds (LoadMetadata, with
// Full) is what the sync (pg/driver/sync.go) reads and LoadMetadata installs:
//
//   - every schema but those the sync leaves out by name (syncOmitsSchema);
//   - in them, the tables, foreign tables, views, materialized views,
//     sequences, enums, composite types, domains, and routines other than
//     aggregates, with their indexes, constraints, triggers, policies and
//     comments, an extension's among them;
//   - the extensions, and the objects of each one whose script the catalog
//     bundles (extensionScripts);
//   - the wrappers and servers no extension owns.
//
// It holds no aggregate, operator, operator class or family, access method,
// cast, collation, event trigger or rule but those a bundled extension
// makes: the sync reads none of the first six, and LoadMetadata installs
// none of the collations, event triggers and rules it reads. A statement
// naming an object of one of those kinds that the catalog does not hold is
// not refused for it on a snapshot, as the database may hold it; where the
// snapshot holds every object of a kind, as of tables, a missing one is
// refused as on any catalog.

// syncOmitsSchema reports whether Bytebase's sync leaves a schema of this
// name out of a snapshot, though the database holds it: the extension and
// product schemas it skips by name. PostgreSQL's own schemas, which it skips
// too, the catalog holds or knows.
//
// pg/analysis: system_objects.go — systemSchemas, which pg/driver/sync.go
// reads through IsSystemSchema
func syncOmitsSchema(name string) bool {
	switch name {
	case "rw_catalog",
		"timescaledb_information", "timescaledb_experimental",
		"_timescaledb_cache", "_timescaledb_catalog", "_timescaledb_internal", "_timescaledb_config",
		"squeeze", "citus", "citus_internal", "columnar", "columnar_internal", "cron", "partman":
		return true
	}
	return false
}

// snapshotMayHoldSchema reports whether a schema the catalog does not hold
// may exist all the same: on a snapshot, one the sync leaves out.
func (c *Catalog) snapshotMayHoldSchema(name string) bool {
	return c.snapshot && syncOmitsSchema(name)
}

// snapshotMayHoldExtensionMember reports whether an object of a kind the
// sync reads only when no extension owns it, a wrapper, may exist though the
// catalog does not hold it: on a snapshot holding an extension whose script
// the catalog does not bundle, whose objects it does not know.
func (c *Catalog) snapshotMayHoldExtensionMember() bool {
	if !c.snapshot {
		return false
	}
	for _, ext := range c.extensions {
		if _, bundled := c.extensionScript(ext.Name); !bundled && ext.OID >= FirstNormalObjectId {
			return true
		}
	}
	return false
}

// snapshotLacks reports whether err, the refusal of a lookup of an object of
// a kind a snapshot does not hold, named in schema ("" when the name gives
// none), refuses it as missing on a snapshot: the object, its access method
// or an argument type it names. A snapshot holds neither every type (no range
// type, nor a type of an extension whose script the catalog does not bundle)
// nor every schema; but one the sync reads that the catalog lacks is missing,
// and so is anything named in it.
func (c *Catalog) snapshotLacks(err error, schema string) bool {
	if !c.snapshot || !missingObject(err) {
		return false
	}
	return schema == "" || c.schemaByName[schema] != nil || syncOmitsSchema(schema)
}

// snapshotLacksAggregate is snapshotLacks for a routine a statement names as
// an aggregate, of which a snapshot holds none.
func (c *Catalog) snapshotLacksAggregate(objType nodes.ObjectType, owa *nodes.ObjectWithArgs, err error) bool {
	if objType != nodes.OBJECT_AGGREGATE {
		return false
	}
	schema, _ := qualifiedName(owa.Objname)
	return c.snapshotLacks(err, schema)
}

// checkLackedRoutineFree refuses name for a routine a snapshot does not hold,
// with the argument types owa names, when the catalog holds a routine of that
// name and those types in schema: a rename onto one, or a move into its
// schema. A schema unknown, as of a name given without one, or types that do
// not resolve, leave nothing to check.
//
// pg: src/backend/commands/alter.c — AlterObjectRename_internal, AlterObjectNamespace_internal (IsThereFunctionInNamespace)
func (c *Catalog) checkLackedRoutineFree(owa *nodes.ObjectWithArgs, name string, schema *Schema) error {
	if schema == nil {
		return nil
	}
	argOIDs, err := c.routineArgOIDs(owa)
	if err != nil || argOIDs == nil {
		return nil
	}
	return c.isThereFunctionInNamespace(name, argOIDs, schema)
}

// checkNewOwner checks the role an OWNER TO names, which PostgreSQL looks up
// before the object: an object a snapshot does not hold takes no owner the
// catalog knows is missing.
//
// pg: src/backend/commands/alter.c — ExecAlterOwnerStmt
func (c *Catalog) checkNewOwner(stmt *nodes.AlterOwnerStmt) error {
	if stmt.Newowner == nil {
		return nil
	}
	return c.checkRole(c.ownerRoleName(stmt.Newowner))
}
