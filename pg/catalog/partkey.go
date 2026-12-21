package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// checkPartitionKeyType refuses a partition key's COLLATE clause and operator
// class as ComputePartitionAttrs does, for a key of type typeOID: the
// collation must exist, and only a collatable type takes one; a named
// operator class must exist for the strategy's access method, btree or for
// HASH hash, and accept the type, and without one the type must have a
// default class there.
//
// pg: src/backend/commands/tablecmds.c:20690 (REL_18_7) — ComputePartitionAttrs
// pg: src/backend/commands/indexcmds.c — ResolveOpClass
func (c *Catalog) checkPartitionKeyType(pe *nodes.PartitionElem, typeOID uint32, strategy byte) error {
	if pe.Collation != nil {
		if _, _, err := c.resolveColumnCollation(pe.Collation, typeOID); err != nil {
			return err
		}
	}
	amName := "btree"
	if strategy == 'h' {
		amName = "hash"
	}
	am := c.accessMethodByName[amName]
	if am == nil || typeOID == 0 {
		return nil
	}
	if pe.Opclass != nil && len(pe.Opclass.Items) > 0 {
		var names []string
		for _, item := range pe.Opclass.Items {
			names = append(names, stringVal(item))
		}
		ref := opClassRef{schema: strings.Join(names[:len(names)-1], "."), name: names[len(names)-1], typeOID: typeOID}
		return c.validateIndexOpClass(ref, am, nil)
	}
	if !c.hasDefaultOpClass(typeOID, am) {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf(
			"data type %s has no default operator class for access method %q", c.formatType(typeOID, -1), amName)}
	}
	return nil
}

// hasDefaultOpClass reports whether a column of type typeOID takes a default
// operator class of access method am. A built-in access method's are read
// from the classes PostgreSQL ships, any that accepts the type standing for
// its default; a synced or installed catalog, and an extension's type, are
// taken to have one.
//
// pg: src/backend/commands/indexcmds.c — GetDefaultOpClass
func (c *Catalog) hasDefaultOpClass(typeOID uint32, am *AccessMethod) bool {
	if c.snapshot || c.installingSnapshot {
		return true
	}
	// An extension's type may take a class of the extension's that its
	// modeled script leaves out.
	if base := c.getBaseType(typeOID); base >= FirstNormalObjectId && c.isExtensionMember(base) {
		return true
	}
	for _, t := range []uint32{typeOID, c.getBaseType(typeOID)} {
		if c.opClassByKey[opClassKey{amOID: am.OID, typeOID: t}] != nil {
			return true
		}
	}
	for _, opc := range c.opClasses {
		if opc.AMOID == am.OID && c.opClassAcceptsType(typeOID, opc.TypeOID) {
			return true
		}
	}
	if am.OID >= FirstNormalObjectId {
		return false
	}
	for key, types := range builtinOpClasses {
		if key[0] != am.Name {
			continue
		}
		for _, opcType := range types {
			if c.opClassAcceptsType(typeOID, opcType) {
				return true
			}
		}
	}
	return false
}

// checkPartitionKeyExprType refuses a partition key expression as
// ComputePartitionAttrs does once it reads the expression's type: a
// pseudo-type, or a collatable type no collation was derived for
// (CheckAttributeType), a constant, and then the key's COLLATE clause and
// operator class (checkPartitionKeyType). n is the key's position, from 1.
//
// pg: src/backend/commands/tablecmds.c:20598 (REL_18_7) — ComputePartitionAttrs
// pg: src/backend/catalog/heap.c — CheckAttributeType (CHKATYPE_IS_PARTKEY)
func (c *Catalog) checkPartitionKeyExprType(pe *nodes.PartitionElem, expr AnalyzedExpr, n int, strategy byte) error {
	typeOID := expr.exprType()
	base := c.getBaseType(typeOID)
	if t := c.typeByOID[base]; t != nil && t.Type == 'p' {
		return &Error{Code: CodeInvalidTableDefinition, Message: fmt.Sprintf(
			"partition key column %d has pseudo-type %s", n, c.formatType(typeOID, -1))}
	}
	if c.typeCollation(typeOID) != 0 && c.collationConflicts(expr) {
		return &Error{Code: CodeInvalidTableDefinition, Message: fmt.Sprintf(
			"no collation was derived for partition key column %d with collatable type %s", n, c.formatType(typeOID, -1))}
	}
	stripped := expr
	for {
		ce, ok := stripped.(*CollateExprQ)
		if !ok {
			break
		}
		stripped = ce.Arg
	}
	if _, ok := stripped.(*ConstExpr); ok {
		return errInvalidObjectDefinition("cannot use constant expression as partition key")
	}
	return c.checkPartitionKeyType(pe, typeOID, strategy)
}

// collationConflicts reports whether e takes no collation because two of
// its arguments bring different implicit ones, neither the default: the one
// case where the catalog knows a collatable expression has none.
//
// pg: src/backend/parser/parse_collate.c — merge_collation_state (COLLATE_CONFLICT)
func (c *Catalog) collationConflicts(e AnalyzedExpr) bool {
	var seen uint32
	for _, child := range AnalyzedExprChildren(e) {
		coll := child.exprCollation()
		if coll == 0 || coll == DEFAULT_COLLATION_OID {
			continue
		}
		if _, explicit := explicitCollation(child); explicit {
			return false
		}
		if seen != 0 && seen != coll {
			return true
		}
		seen = coll
	}
	return false
}

// checkPartitionedTableConstraint refuses a table constraint a partitioned
// table cannot have: before 17, an exclusion constraint.
//
// pg: src/backend/parser/parse_utilcmd.c:904 (REL_12_22) — transformTableConstraint
func (c *Catalog) checkPartitionedTableConstraint(con *nodes.Constraint, stmt *nodes.CreateStmt) error {
	if stmt.Partspec != nil && con.Contype == nodes.CONSTR_EXCLUSION && !c.release.partitionedExclusion {
		return &Error{Code: CodeFeatureNotSupported, Message: "exclusion constraints are not supported on partitioned tables"}
	}
	return nil
}
