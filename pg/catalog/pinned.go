package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/pg/ast"
)

// refusePinnedDrop refuses a DROP of a cast or system catalog that initdb
// made and pinned: PostgreSQL finds the object, and findDependentObjects
// then refuses to delete it, with or without CASCADE. Only a statement that
// names one object is judged here, because PostgreSQL looks every object up
// before it deletes any, and the catalog does not look these up. Routines,
// operators, operator classes and families, languages, text search objects
// and conversions are judged where their DROP looks them up.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (IsPinnedObject)
// pg: src/backend/catalog/catalog.c — IsPinnedObject
func (c *Catalog) refusePinnedDrop(stmt *nodes.DropStmt) error {
	if c.snapshot || stmt.Objects == nil || len(stmt.Objects.Items) != 1 {
		return nil
	}
	obj := stmt.Objects.Items[0]
	var desc string
	switch nodes.ObjectType(stmt.RemoveType) {
	case nodes.OBJECT_CAST:
		desc = c.pinnedCast(obj)
	case nodes.OBJECT_TABLE:
		// A system catalog is refused as one until allow_system_table_mods,
		// and then as pinned.
		schemaName, name := extractDropObjectName(obj)
		if schemaName == "pg_catalog" && c.allowSystemTableMods() {
			if rel := c.systemRelations().byName[[2]string{schemaName, name}]; rel != nil && rel.RelKind == 'r' {
				desc = "table " + quoteIdentifier(name)
			}
		}
	}
	if desc == "" {
		return nil
	}
	return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop %s because it is required by the database system", desc)}
}

// pinnedCast describes the built-in cast a DROP CAST names, "" when it names
// another or none.
//
// pg: src/backend/catalog/objectaddress.c — get_object_address (OBJECT_CAST)
func (c *Catalog) pinnedCast(obj nodes.Node) string {
	list, ok := obj.(*nodes.List)
	if !ok || len(list.Items) != 2 {
		return ""
	}
	var types [2]uint32
	for i, item := range list.Items {
		tn, ok := item.(*nodes.TypeName)
		if !ok {
			return ""
		}
		oid, _, err := c.resolveTypeName(tn)
		if err != nil {
			return ""
		}
		types[i] = oid
	}
	cast := c.castIndex[castKey{source: types[0], target: types[1]}]
	if cast == nil {
		return ""
	}
	for i := range BuiltinCasts {
		if cast == &BuiltinCasts[i] {
			return fmt.Sprintf("cast from %s to %s", c.formatType(types[0], -1), c.formatType(types[1], -1))
		}
	}
	return ""
}
