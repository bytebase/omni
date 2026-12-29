package catalog

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"

	nodes "github.com/bytebase/omni/pg/ast"
)

// RemoveObjects dispatches DROP statements for non-relation object types.
// Handles OBJECT_INDEX, OBJECT_SEQUENCE, OBJECT_TYPE, OBJECT_FUNCTION,
// OBJECT_PROCEDURE, and OBJECT_TRIGGER.
//
// For OBJECT_TABLE and OBJECT_VIEW, use RemoveRelations instead.
// For OBJECT_SCHEMA, use RemoveSchemas instead.
//
// pg: src/backend/commands/dropcmds.c — RemoveObjects
func (c *Catalog) RemoveObjects(stmt *nodes.DropStmt) error {
	if err := c.refusePinnedDrop(stmt); err != nil {
		return err
	}
	switch nodes.ObjectType(stmt.RemoveType) {
	case nodes.OBJECT_INDEX:
		return c.removeIndexObjects(stmt)
	case nodes.OBJECT_SEQUENCE:
		return c.removeSequenceObjects(stmt)
	case nodes.OBJECT_TYPE, nodes.OBJECT_DOMAIN:
		return c.removeTypeObjects(stmt)
	case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE:
		return c.removeFunctionObjects(stmt)
	case nodes.OBJECT_AGGREGATE:
		// pg: src/backend/commands/dropcmds.c — RemoveObjects (OBJECT_AGGREGATE)
		// For pgddl, aggregates are stored as functions with prokind='a'.
		// Treat DROP AGGREGATE as DROP FUNCTION since pgddl doesn't distinguish them.
		return c.removeFunctionObjects(stmt)
	case nodes.OBJECT_TRIGGER:
		return c.removeTriggerObjects(stmt)
	case nodes.OBJECT_EVENT_TRIGGER:
		return c.removeEventTriggerObjects(stmt)
	case nodes.OBJECT_POLICY:
		return c.removePolicyObjects(stmt)
	case nodes.OBJECT_TABLE, nodes.OBJECT_VIEW, nodes.OBJECT_MATVIEW:
		return c.RemoveRelations(stmt)
	case nodes.OBJECT_FOREIGN_TABLE:
		// DROP FOREIGN TABLE: route to RemoveRelations (real handling).
		// pg: src/backend/commands/tablecmds.c — RemoveRelations
		return c.RemoveRelations(stmt)
	case nodes.OBJECT_SCHEMA:
		return c.RemoveSchemas(stmt)
	case nodes.OBJECT_EXTENSION:
		return c.removeExtensionObjects(stmt)

	case nodes.OBJECT_COLLATION:
		return c.removeCollationObjects(stmt)
	case nodes.OBJECT_RULE:
		return c.removeRuleObjects(stmt)
	case nodes.OBJECT_OPERATOR:
		return c.removeOperatorObjects(stmt)
	case nodes.OBJECT_ACCESS_METHOD:
		return c.removeAccessMethodObjects(stmt)
	case nodes.OBJECT_FDW:
		return c.removeFdwObjects(stmt)
	case nodes.OBJECT_FOREIGN_SERVER:
		return c.removeForeignServerObjects(stmt)
	case nodes.OBJECT_OPCLASS:
		return c.removeOpClassObjects(stmt)
	case nodes.OBJECT_OPFAMILY:
		return c.removeOpFamilyObjects(stmt)
	case nodes.OBJECT_TSPARSER, nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSTEMPLATE, nodes.OBJECT_TSCONFIGURATION,
		nodes.OBJECT_CONVERSION:
		return c.removeNsObjects(stmt)
	case nodes.OBJECT_STATISTIC_EXT:
		// The catalog keeps no extended statistics; it checks the schema
		// each name gives, which IF EXISTS lets be missing.
		// pg: src/backend/commands/dropcmds.c — RemoveObjects, does_not_exist_skipping
		if stmt.Objects != nil {
			for _, obj := range stmt.Objects.Items {
				if err := c.checkUnkeptObjectSchema(obj); err != nil {
					if stmt.Missing_ok && missingObject(err) {
						schemaName, _ := qualifiedName(obj.(*nodes.List))
						c.addWarning(CodeWarningSkip, fmt.Sprintf("schema %q does not exist, skipping", schemaName))
						continue
					}
					return err
				}
			}
		}
		return nil
	case nodes.OBJECT_LANGUAGE:
		return c.removeLanguageObjects(stmt)
	case nodes.OBJECT_TRANSFORM:
		// The catalog keeps no transform; it checks the type and language
		// each names, which IF EXISTS lets be missing.
		// pg: src/backend/commands/dropcmds.c — RemoveObjects, does_not_exist_skipping
		if stmt.Objects != nil {
			for _, obj := range stmt.Objects.Items {
				if err := c.checkTransformObject(obj, stmt.Missing_ok); err != nil {
					return err
				}
			}
		}
		return nil
	case nodes.OBJECT_CAST:
		return c.removeCastObjects(stmt)
	case nodes.OBJECT_PUBLICATION:
		return nil

	default:
		return errInvalidParameterValue("unsupported object type for DROP")
	}
}

// removeIndexObjects handles DROP INDEX for one or more indexes.
func (c *Catalog) removeIndexObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	// DROP INDEX CONCURRENTLY takes one index and no CASCADE, refused
	// before any name is looked up.
	// pg: src/backend/commands/tablecmds.c — RemoveRelations (drop->concurrent)
	if stmt.Concurrent {
		if len(stmt.Objects.Items) != 1 {
			return &Error{Code: CodeFeatureNotSupported, Message: "DROP INDEX CONCURRENTLY does not support dropping multiple objects"}
		}
		if stmt.Behavior == int(nodes.DROP_CASCADE) {
			return &Error{Code: CodeFeatureNotSupported, Message: "DROP INDEX CONCURRENTLY does not support CASCADE"}
		}
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	type target struct {
		schema *Schema
		name   string
		idx    *Index
	}
	var targets []target
	dropIdxOIDs := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		schemaName, idxName := extractDropObjectName(obj)

		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			if stmt.Missing_ok && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("index %q does not exist, skipping", idxName))
				continue
			}
			return err
		}

		idx, err := c.findNamedIndex(schema, idxName)
		if err != nil {
			// pg: src/backend/commands/tablecmds.c — RangeVarCallbackForDropRelation, DropErrorMsgWrongType
			if sys := c.systemRelationNamed(schemaName, idxName); sys != nil && missingObject(err) {
				return dropKindRefusal(idxName, sys.RelKind, nodes.OBJECT_INDEX)
			}
			if stmt.Missing_ok && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("index %q does not exist, skipping", idxName))
				continue
			}
			return err
		}

		// An index of a partitioned table cannot be dropped concurrently,
		// unless it is temporary, which drops it plainly.
		// pg: src/backend/commands/tablecmds.c — RemoveRelations (RELKIND_PARTITIONED_INDEX)
		if stmt.Concurrent {
			if table := c.relationByOID[idx.RelOID]; table != nil && table.RelKind == 'p' && table.Persistence != 't' {
				return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot drop partitioned index %q concurrently", idxName)}
			}
		}
		if c.isExtensionMember(idx.OID) {
			return errDependentObjects("extension", c.extensionMembers[idx.OID])
		}
		if idx.ConstraintOID != 0 {
			return &Error{
				Code:    CodeDependentObjects,
				Message: fmt.Sprintf("cannot drop index %q because constraint requires it", idxName),
			}
		}
		if idx.ParentIndexOID != 0 {
			return &Error{
				Code:    CodeDependentObjects,
				Message: fmt.Sprintf("cannot drop index %q because parent index requires it", idxName),
			}
		}
		if !dropIdxOIDs[idx.OID] {
			dropIdxOIDs[idx.OID] = true
			targets = append(targets, target{schema: schema, name: idxName, idx: idx})
		}
	}
	for changed := true; changed; {
		changed = false
		var added []target
		for oid, child := range c.indexes {
			if child != nil && child.Schema != nil && child.ParentIndexOID != 0 && dropIdxOIDs[child.ParentIndexOID] && !dropIdxOIDs[oid] {
				dropIdxOIDs[oid] = true
				added = append(added, target{schema: child.Schema, name: child.Name, idx: child})
				changed = true
			}
		}
		sort.Slice(added, func(i, j int) bool { return added[i].idx.OID < added[j].idx.OID })
		targets = append(targets, added...)
	}
	if !cascade {
		for _, t := range targets {
			if t.idx.ConstraintOID != 0 {
				return &Error{
					Code:    CodeDependentObjects,
					Message: fmt.Sprintf("cannot drop index %q because constraint requires it", t.name),
				}
			}
			for _, refClass := range []byte{'r', 'i'} {
				for _, dep := range c.findNormalDependents(refClass, t.idx.OID) {
					if dep.ObjType == 'i' && dropIdxOIDs[dep.ObjOID] {
						continue
					}
					return errDependentObjects("index", t.name)
				}
			}
		}
	}
	for _, t := range targets {
		if c.indexes[t.idx.OID] != t.idx {
			continue
		}
		if cascade {
			c.dropDependentObject('i', t.idx.OID)
		} else {
			c.removeIndex(t.schema, t.name, t.idx)
		}
	}
	return nil
}

// removeSequenceObjects handles DROP SEQUENCE for one or more sequences.
func (c *Catalog) removeSequenceObjects(stmt *nodes.DropStmt) error {
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	if stmt.Objects == nil {
		return nil
	}
	type target struct {
		seq  *Sequence
		name string
	}
	var targets []target
	dropSeqOIDs := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		schemaName, seqName := extractDropObjectName(obj)

		seq, err := c.findSequence(schemaName, seqName)
		if err != nil {
			// pg: src/backend/commands/tablecmds.c — RangeVarCallbackForDropRelation, DropErrorMsgWrongType
			if sys := c.systemRelationNamed(schemaName, seqName); sys != nil && missingObject(err) {
				return dropKindRefusal(seqName, sys.RelKind, nodes.OBJECT_SEQUENCE)
			}
			if stmt.Missing_ok && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("sequence %q does not exist, skipping", seqName))
				continue
			}
			return err
		}
		if c.isExtensionMember(seq.OID) {
			return errDependentObjects("extension", c.extensionMembers[seq.OID])
		}
		if err := c.refuseIdentitySequenceDrop(seq); err != nil {
			return err
		}
		if !dropSeqOIDs[seq.OID] {
			dropSeqOIDs[seq.OID] = true
			targets = append(targets, target{seq: seq, name: seqName})
		}
	}
	if !cascade {
		for _, t := range targets {
			for _, dep := range c.findNormalDependents('s', t.seq.OID) {
				if dep.ObjType == 's' && dropSeqOIDs[dep.ObjOID] {
					continue
				}
				return errDependentObjects("sequence", t.name)
			}
		}
	}
	for _, t := range targets {
		if c.sequenceByOID[t.seq.OID] == nil {
			continue
		}
		if cascade && len(c.findNormalDependents('s', t.seq.OID)) > 0 {
			c.dropDependents('s', t.seq.OID)
		}
		if c.sequenceByOID[t.seq.OID] != nil {
			c.removeSequence(t.seq.Schema, t.seq)
		}
	}
	return nil
}

// removeTypeObjects handles DROP TYPE for one or more types (enum or domain).
func (c *Catalog) removeTypeObjects(stmt *nodes.DropStmt) error {
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	if stmt.Objects == nil {
		return nil
	}
	type target struct {
		bt       *BuiltinType
		typeName string
		compRel  *Relation
	}
	var targets []target
	dropTypeOIDs := map[uint32]bool{}
	dropRelOIDs := map[uint32]bool{}
	dropDomainConOIDs := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		// The parser gives a plain name as a list of strings, and a type name
		// with modifiers, array bounds or SETOF as a TypeName. SETOF names the
		// type itself.
		// pg: src/backend/catalog/objectaddress.c — get_object_address_type
		var tn *nodes.TypeName
		var schemaName, typeName string
		if t, ok := obj.(*nodes.TypeName); ok {
			tn = t
			schemaName, typeName = qualifiedName(t.Names)
		} else {
			schemaName, typeName = extractDropObjectName(obj)
		}
		shownName := typeName
		if tn != nil && tn.ArrayBounds != nil {
			shownName += "[]"
		}

		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			if stmt.Missing_ok {
				if _, ok := err.(*Error); ok {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("type %q does not exist, skipping", shownName))
					continue
				}
			}
			return err
		}

		bt := c.namedType(schema.OID, typeName)
		if bt == nil {
			if stmt.Missing_ok {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("type %q does not exist, skipping", shownName))
				continue
			}
			return errUndefinedType(shownName)
		}

		if tn != nil && tn.Typmods != nil {
			// pg: src/backend/parser/parse_type.c — typenameTypeMod
			if bt.ModIn == 0 {
				return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("type modifier is not allowed for type %q", typeName)}
			}
			if _, _, modErr := c.resolveTypeName(tn); modErr != nil {
				return modErr
			}
		}
		if nodes.ObjectType(stmt.RemoveType) == nodes.OBJECT_DOMAIN {
			if (tn != nil && tn.ArrayBounds != nil) || bt.Type != 'd' {
				return errWrongObjectType(shownName, "a domain")
			}
		}
		if tn != nil && tn.ArrayBounds != nil {
			// The array type is the object named; its element type owns it.
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop type %s because type %s requires it", shownName, typeName)}
		}

		// Built-in / system types are pinned and cannot be dropped (2BP01).
		// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_PIN)
		if bt.OID < FirstNormalObjectId {
			return &Error{
				Code:    CodeDependentObjects,
				Message: fmt.Sprintf("cannot drop type %s because it is required by the database system", bt.TypeName),
			}
		}

		// An array type, and a range's multirange, are part of the type
		// they were made for, which they depend on internally.
		// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_INTERNAL)
		if owner := c.typeOwningType(bt); owner != nil {
			ownerName := c.formatType(owner.OID, -1)
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
				"cannot drop type %s because type %s requires it\nHint: You can drop type %s instead.", c.formatType(bt.OID, -1), ownerName, ownerName)}
		}

		isUserBaseOrShell := bt.OID >= FirstNormalObjectId && bt.Elem == 0 && (bt.Type == 'b' || !bt.IsDefined)
		if bt.Type != 'e' && bt.Type != 'd' && bt.Type != 'r' && !(bt.Type == 'c' && bt.RelID != 0) && !isUserBaseOrShell {
			return errWrongObjectType(typeName, "a droppable type")
		}

		if c.isExtensionMember(bt.OID) {
			return errDependentObjects("extension", c.extensionMembers[bt.OID])
		}

		var compRel *Relation
		if bt.Type == 'c' && bt.RelID != 0 {
			if rel := c.relationByOID[bt.RelID]; rel != nil {
				if rel.RelKind == 'c' {
					compRel = rel
					dropRelOIDs[rel.OID] = true
				} else {
					// Table/view/matview/sequence row type has an internal dependency on its relation;
					// PostgreSQL refuses directly dropping it even with CASCADE.
					return &Error{
						Code:    CodeDependentObjects,
						Message: fmt.Sprintf("cannot drop type %s because table %s requires it", typeName, rel.Name),
					}
				}
			}
		}
		for _, oid := range c.typeFamilyOIDs(bt) {
			dropTypeOIDs[oid] = true
		}
		if dt := c.domainTypes[bt.OID]; dt != nil {
			for _, dc := range dt.allConstraints() {
				dropDomainConOIDs[dc.OID] = true
			}
		}
		targets = append(targets, target{bt: bt, typeName: typeName, compRel: compRel})
	}

	if !cascade {
		for _, t := range targets {
			if t.compRel != nil {
				for _, dep := range c.relationDependents(t.compRel.OID, 0) {
					if dep.Normal && !(dep.ObjType == 'r' && dropRelOIDs[dep.ObjOID]) {
						return errDependentObjects("type", t.typeName)
					}
				}
			}
			for _, relOID := range c.typeRelationDependents(t.bt) {
				if !dropRelOIDs[relOID] && !c.typeColumnsTakenAlong(relOID, t.bt) {
					return errDependentObjects("type", t.typeName)
				}
			}
			for _, dep := range c.typeNormalDependents(t.bt) {
				if (dep.ObjType == 't' && dropTypeOIDs[dep.ObjOID]) ||
					(dep.ObjType == 'r' && dropRelOIDs[dep.ObjOID]) ||
					(dep.ObjType == 'c' && dropDomainConOIDs[dep.ObjOID]) ||
					c.takenAlong(dep, 't', c.typeFamilyOIDs(t.bt)...) {
					continue
				}
				return errDependentObjects("type", t.typeName)
			}
			if c.typeAutoDependentsNeedCascade(t.bt, func(objType byte, oid uint32) bool { return objType == 'r' && dropRelOIDs[oid] }) {
				return errDependentObjects("type", t.typeName)
			}
			famOIDs := map[uint32]bool{}
			for _, oid := range c.typeFamilyOIDs(t.bt) {
				famOIDs[oid] = true
			}
			for _, cast := range c.castIndex {
				if famOIDs[cast.Source] || famOIDs[cast.Target] {
					return errDependentObjects("type", t.typeName)
				}
			}
		}
	}

	for _, t := range targets {
		if c.typeByOID[t.bt.OID] == nil {
			continue
		}
		if cascade {
			done, _ := c.beginDrop('t', t.bt.OID, c.typeFamilyOIDs(t.bt)...)
			c.cascadeDropTypeUsers(t.bt, maps.Clone(dropRelOIDs))
			c.dropTypeDependents(t.bt)
			if done != nil {
				done()
			}
		}
		if t.compRel != nil {
			if c.relationByOID[t.compRel.OID] != nil {
				if cascade {
					c.cascadeDropRelation(t.compRel)
				} else {
					c.removeRelation(t.compRel.Schema, t.compRel.Name, t.compRel)
				}
			}
			continue
		}
		c.deleteUserType(t.bt)
	}
	return nil
}

// typeFamilyOIDs returns the OIDs that belong to bt as one logical type: the
// type itself, its array type, and for a range type its companion multirange
// and multirange array.
func (c *Catalog) typeFamilyOIDs(bt *BuiltinType) []uint32 {
	if bt == nil {
		return nil
	}
	oids := []uint32{bt.OID}
	if bt.Array != 0 {
		oids = append(oids, bt.Array)
	}
	if bt.Type == 'r' {
		if rt := c.rangeTypes[bt.OID]; rt != nil && rt.MultirangeOID != 0 {
			oids = append(oids, rt.MultirangeOID)
			if mr := c.typeByOID[rt.MultirangeOID]; mr != nil && mr.Array != 0 {
				oids = append(oids, mr.Array)
			}
		}
	}
	return oids
}

func (c *Catalog) typeRelationDependents(bt *BuiltinType) []uint32 {
	var out []uint32
	seen := map[uint32]bool{}
	for _, oid := range c.typeFamilyOIDs(bt) {
		for _, relOID := range c.findTypeDependents(oid) {
			if !seen[relOID] {
				seen[relOID] = true
				out = append(out, relOID)
			}
		}
	}
	return out
}

func (c *Catalog) typeNormalDependents(bt *BuiltinType) []DepEntry {
	var out []DepEntry
	family := map[uint32]bool{}
	for _, oid := range c.typeFamilyOIDs(bt) {
		family[oid] = true
	}
	for _, oid := range c.typeFamilyOIDs(bt) {
		for _, dep := range c.findNormalDependents('t', oid) {
			if dep.ObjType == 't' && family[dep.ObjOID] {
				continue
			}
			out = append(out, dep)
		}
	}
	// What calls a constructor of the type depends on the type through it.
	// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_INTERNAL)
	for _, oid := range c.typeConstructors(bt) {
		out = append(out, c.findNormalDependents('f', oid)...)
	}
	return out
}

func (c *Catalog) dropTypeDependents(bt *BuiltinType) {
	for _, oid := range c.typeConstructors(bt) {
		c.dropDependents('f', oid)
	}
	for _, oid := range c.typeFamilyOIDs(bt) {
		c.dropDependents('t', oid)
	}
}

// deleteUserType removes a non-composite user-defined type and its companion
// array/multirange entries, ownership records, grants, comments, and deps.
func (c *Catalog) deleteUserType(bt *BuiltinType) {
	if bt == nil {
		return
	}
	famOIDs := map[uint32]bool{}
	for _, oid := range c.typeFamilyOIDs(bt) {
		famOIDs[oid] = true
	}
	for key, cast := range c.castIndex {
		if famOIDs[cast.Source] || famOIDs[cast.Target] {
			delete(c.castIndex, key)
			delete(c.extensionCasts, key)
		}
	}
	if dt := c.domainTypes[bt.OID]; dt != nil {
		for _, dc := range dt.allConstraints() {
			c.removeDepsOf('c', dc.OID)
		}
	}
	for _, oid := range c.typeConstructors(bt) {
		if up := c.userProcs[oid]; up != nil {
			c.removeFunction(oid, up.Name)
		}
	}
	if bt.Type == 'r' {
		if rt := c.rangeTypes[bt.OID]; rt != nil && rt.MultirangeOID != 0 {
			if mr := c.typeByOID[rt.MultirangeOID]; mr != nil {
				if mr.Array != 0 {
					if mra := c.typeByOID[mr.Array]; mra != nil {
						delete(c.typeByName, typeKey{ns: mra.Namespace, name: mra.TypeName})
					}
					delete(c.typeByOID, mr.Array)
					delete(c.typeOwners, mr.Array)
					delete(c.extensionMembers, mr.Array)
					c.removeGrantsForObject('T', mr.Array)
					c.removeComments('t', mr.Array)
					c.removeDepsOf('t', mr.Array)
					c.removeDepsOn('t', mr.Array)
				}
				delete(c.typeByName, typeKey{ns: mr.Namespace, name: mr.TypeName})
			}
			delete(c.typeByOID, rt.MultirangeOID)
			delete(c.typeOwners, rt.MultirangeOID)
			delete(c.extensionMembers, rt.MultirangeOID)
			c.removeGrantsForObject('T', rt.MultirangeOID)
			c.removeComments('t', rt.MultirangeOID)
			c.removeDepsOf('t', rt.MultirangeOID)
			c.removeDepsOn('t', rt.MultirangeOID)
		}
	}

	switch bt.Type {
	case 'e':
		delete(c.enumTypes, bt.OID)
	case 'd':
		delete(c.domainTypes, bt.OID)
	case 'r':
		delete(c.rangeTypes, bt.OID)
	}

	if bt.Array != 0 {
		if at := c.typeByOID[bt.Array]; at != nil {
			delete(c.typeByName, typeKey{ns: at.Namespace, name: at.TypeName})
		}
		delete(c.typeByOID, bt.Array)
		delete(c.typeOwners, bt.Array)
		delete(c.extensionMembers, bt.Array)
		c.removeGrantsForObject('T', bt.Array)
		c.removeComments('t', bt.Array)
		c.removeDepsOf('t', bt.Array)
		c.removeDepsOn('t', bt.Array)
	}

	delete(c.typeByName, typeKey{ns: bt.Namespace, name: bt.TypeName})
	delete(c.typeByOID, bt.OID)
	delete(c.typeOwners, bt.OID)
	delete(c.extensionMembers, bt.OID)
	c.removeGrantsForObject('T', bt.OID)
	c.removeComments('t', bt.OID)
	c.removeDepsOf('t', bt.OID)
	c.removeDepsOn('t', bt.OID)
}

// removeFunctionObjects handles DROP FUNCTION/PROCEDURE/ROUTINE/AGGREGATE for one or more routines.
func (c *Catalog) removeFunctionObjects(stmt *nodes.DropStmt) error {
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	objType := nodes.ObjectType(stmt.RemoveType)
	dropKindStr := "function"
	switch objType {
	case nodes.OBJECT_PROCEDURE:
		dropKindStr = "procedure"
	case nodes.OBJECT_AGGREGATE:
		dropKindStr = "aggregate"
	case nodes.OBJECT_ROUTINE:
		dropKindStr = "routine"
	}
	if stmt.Objects == nil {
		return nil
	}
	type target struct {
		bp   *BuiltinProc
		name string
	}
	var targets []target
	var pinned *BuiltinProc
	dropProcOIDs := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		owa, ok := obj.(*nodes.ObjectWithArgs)
		if !ok {
			continue
		}
		_, funcName := qualifiedName(owa.Objname)
		bp, err := c.lookupFuncWithArgs(objType, owa)
		if err != nil {
			if stmt.Missing_ok && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("%s %s does not exist, skipping", dropKindStr, funcName))
				continue
			}
			if c.snapshotLacksAggregate(objType, owa, err) {
				continue
			}
			return err
		}
		// pg: src/backend/commands/dropcmds.c — RemoveObjects
		if objType == nodes.OBJECT_FUNCTION && bp.Kind == PROKIND_AGGREGATE {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is an aggregate function\nHint: Use DROP AGGREGATE to drop aggregate functions.", nameListToString(owa.Objname))}
		}
		if c.userProcs[bp.OID] == nil {
			// A built-in routine is pinned, which the deletion refuses once
			// every object named is found.
			if pinned == nil {
				pinned = bp
			}
			continue
		}
		if c.isExtensionMember(bp.OID) {
			return errDependentObjects("extension", c.extensionMembers[bp.OID])
		}
		// A type's constructor goes only with the type.
		// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_INTERNAL)
		if owner := c.userProcs[bp.OID].constructorOf; owner != 0 {
			typeName := c.formatType(owner, -1)
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
				"cannot drop function %s because type %s requires it\nHint: You can drop type %s instead.", c.funcnameSignatureString(bp.Name, bp.ArgTypes), typeName, typeName)}
		}
		if !dropProcOIDs[bp.OID] {
			dropProcOIDs[bp.OID] = true
			targets = append(targets, target{bp: bp, name: funcName})
		}
	}

	// pg: src/backend/catalog/dependency.c — findDependentObjects
	if pinned != nil {
		return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop function %s because it is required by the database system",
			c.funcnameSignatureString(pinned.Name, pinned.ArgTypes))}
	}

	if !cascade {
		for _, t := range targets {
			for _, dep := range c.findNormalDependents('f', t.bp.OID) {
				if dep.ObjType == 'f' && dropProcOIDs[dep.ObjOID] {
					continue
				}
				return errDependentObjects(dropKindStr, t.name)
			}
			for _, cast := range c.castIndex {
				if cast.Func == t.bp.OID {
					return errDependentObjects(dropKindStr, t.name)
				}
			}
			if c.autoDependentColumnsNeedCascade('f', t.bp.OID, func(objType byte, oid uint32) bool { return objType == 'f' && dropProcOIDs[oid] }) {
				return errDependentObjects(dropKindStr, t.name)
			}
		}
	}

	for _, t := range targets {
		if c.userProcs[t.bp.OID] == nil {
			continue
		}
		if cascade && len(c.findNormalDependents('f', t.bp.OID)) > 0 {
			done, _ := c.beginDrop('f', t.bp.OID)
			c.dropDependents('f', t.bp.OID)
			if done != nil {
				done()
			}
		}
		if c.userProcs[t.bp.OID] != nil {
			c.removeFunction(t.bp.OID, t.name)
		}
	}
	return nil
}

// removeTriggerObjects handles DROP TRIGGER for one or more triggers.
func (c *Catalog) removeTriggerObjects(stmt *nodes.DropStmt) error {
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	if stmt.Objects == nil {
		return nil
	}
	var targets []*Trigger
	dropTrigOIDs := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		list, ok := obj.(*nodes.List)
		if !ok {
			continue
		}

		var schemaName, tableName, trigName string
		items := list.Items
		switch len(items) {
		case 2:
			tableName = stringVal(items[0])
			trigName = stringVal(items[1])
		case 3:
			schemaName = stringVal(items[0])
			tableName = stringVal(items[1])
			trigName = stringVal(items[2])
		default:
			continue
		}

		rel, isSeq, err := c.openTableLikeRelation(schemaName, tableName)
		if err != nil {
			if stmt.Missing_ok && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("trigger %q for relation %q does not exist, skipping", trigName, tableName))
				continue
			}
			return err
		}

		var found *Trigger
		if !isSeq && rel != nil {
			for _, trig := range c.triggersByRel[rel.OID] {
				if trig.Name == trigName {
					found = trig
					break
				}
			}
		}

		if found == nil {
			if stmt.Missing_ok {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("trigger %q for relation %q does not exist, skipping", trigName, tableName))
				continue
			}
			return errUndefinedTrigger(trigName, tableName)
		}
		if c.isExtensionMember(found.OID) {
			return errDependentObjects("extension", c.extensionMembers[found.OID])
		}
		if found.ParentTriggerOID != 0 {
			return errDependentObjects("trigger", found.Name)
		}
		if !dropTrigOIDs[found.OID] {
			dropTrigOIDs[found.OID] = true
			targets = append(targets, found)
		}
	}
	if !cascade {
		for _, trig := range targets {
			for _, dep := range c.findNormalDependents('g', trig.OID) {
				if dep.ObjType == 'g' && dropTrigOIDs[dep.ObjOID] {
					continue
				}
				return errDependentObjects("trigger", trig.Name)
			}
		}
	}
	for _, trig := range targets {
		if c.triggers[trig.OID] == nil {
			continue
		}
		if cascade {
			c.dropDependents('g', trig.OID)
		}
		c.removeTrigger(trig)
	}
	return nil
}

// removePolicyObjects handles DROP POLICY for one or more policies.
// DROP POLICY uses the same pattern as DROP TRIGGER: Objects contains
// sublists of [table, policy] or [schema, table, policy].
//
// pg: src/backend/commands/policy.c — RemoveRoleFromObjectPolicy (drop path)
func (c *Catalog) removePolicyObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	var targets []*Policy
	seen := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		list, ok := obj.(*nodes.List)
		if !ok {
			continue
		}

		var schemaName, tableName, policyName string
		items := list.Items
		switch len(items) {
		case 2:
			tableName = stringVal(items[0])
			policyName = stringVal(items[1])
		case 3:
			schemaName = stringVal(items[0])
			tableName = stringVal(items[1])
			policyName = stringVal(items[2])
		default:
			continue
		}

		rel, isSeq, err := c.openTableLikeRelation(schemaName, tableName)
		if err != nil {
			if stmt.Missing_ok && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("policy %q for table %q does not exist, skipping", policyName, tableName))
				continue
			}
			return err
		}

		var found *Policy
		if !isSeq && rel != nil {
			for _, p := range c.policiesByRel[rel.OID] {
				if p.Name == policyName {
					found = p
					break
				}
			}
		}

		if found == nil {
			if stmt.Missing_ok {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("policy %q for table %q does not exist, skipping", policyName, tableName))
				continue
			}
			return &Error{
				Code:    CodeUndefinedObject,
				Message: fmt.Sprintf("policy %q for table %q does not exist", policyName, tableName),
			}
		}
		if c.isExtensionMember(found.OID) {
			return errDependentObjects("extension", c.extensionMembers[found.OID])
		}
		if !seen[found.OID] {
			seen[found.OID] = true
			targets = append(targets, found)
		}
	}
	for _, pol := range targets {
		c.removePolicy(pol)
	}
	return nil
}

func (c *Catalog) removeCollationObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	type collTarget struct {
		schema *Schema
		name   string
		oid    uint32
	}
	var targets []collTarget
	seen := map[uint32]bool{}

	for _, obj := range stmt.Objects.Items {
		schemaName, name := extractDropObjectName(obj)
		var targetSchema *Schema
		var collOID uint32
		if schemaName != "" {
			s := c.schemaByName[schemaName]
			if s == nil {
				if stmt.Missing_ok {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("collation %q does not exist, skipping", name))
					continue
				}
				return errUndefinedSchema(schemaName)
			}
			if s.OID == PGCatalogNamespace && isBuiltinCollationName(name) {
				return errDependentObjects("system", name)
			}
			targetSchema = s
			if uc := s.Collations[name]; uc != nil {
				collOID = uc.OID
			}
		} else {
			for _, nsOID := range c.searchPathWithCatalog() {
				s := c.schemas[nsOID]
				if s == nil {
					continue
				}
				if nsOID == PGCatalogNamespace && isBuiltinCollationName(name) {
					return errDependentObjects("system", name)
				}
				if uc := s.Collations[name]; uc != nil {
					targetSchema = s
					collOID = uc.OID
					break
				}
			}
		}
		if collOID == 0 {
			if stmt.Missing_ok || c.snapshot {
				if stmt.Missing_ok {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("collation %q does not exist, skipping", name))
				}
				continue
			}
			return errUndefinedObject("collation", name)
		}
		if c.isExtensionMember(collOID) {
			return errDependentObjects("extension", c.extensionMembers[collOID])
		}
		if !seen[collOID] {
			seen[collOID] = true
			targets = append(targets, collTarget{schema: targetSchema, name: name, oid: collOID})
		}
	}

	if !cascade {
		for _, t := range targets {
			if slices.ContainsFunc(c.findNormalDependents('L', t.oid), func(dep DepEntry) bool { return !c.takenAlong(dep, 'L', t.oid) }) ||
				c.autoDependentColumnsNeedCascade('L', t.oid, nil) {
				return errDependentObjects("collation", t.name)
			}
		}
	}

	restore := func() {}
	if cascade && len(targets) > 0 {
		restore = c.snapshotForAlterRollback()
	}

	for _, t := range targets {
		uc := t.schema.Collations[t.name]
		if uc == nil || uc.OID != t.oid {
			continue
		}
		if cascade {
			if err := c.cascadeDropCollation(t.schema, t.name, t.oid); err != nil {
				restore()
				return err
			}
		} else {
			delete(t.schema.Collations, t.name)
			c.removeDepsOn('L', t.oid)
		}
		c.removeComments('L', t.oid)
	}
	return nil
}

func (c *Catalog) cascadeDropCollation(schema *Schema, name string, collOID uint32) error {
	deps := c.findNormalDependents('L', collOID)

	type colTarget struct {
		relOID  uint32
		colName string
	}
	var colDrops []colTarget
	seenCol := map[colTarget]bool{}

	for _, dep := range deps {
		if dep.ObjType != 'r' || dep.ObjSubID <= 0 {
			continue
		}
		rel := c.relationByOID[dep.ObjOID]
		if rel == nil || rel.RelKind == 'c' {
			continue
		}
		for _, col := range rel.Columns {
			if col.AttNum == int16(dep.ObjSubID) {
				if col.UserCollationOID == collOID || col.Collation == collOID || col.Generated != 0 {
					ct := colTarget{relOID: rel.OID, colName: col.Name}
					if !seenCol[ct] {
						seenCol[ct] = true
						colDrops = append(colDrops, ct)
					}
				} else if col.HasDefault && col.Generated == 0 {
					c.clearColumnDefaultDeps(rel, col)
					col.HasDefault = false
					col.Default = ""
					col.DefaultAnalyzed = nil
				}
				break
			}
		}
	}

	// Drop root column definitions (InhCount == 0) first and recurse down
	// inheritance/partition hierarchies, repeating until a fixed point so
	// merged child columns whose InhCount drops to 0 are also removed.
	for progressed := true; progressed; {
		progressed = false
		for _, ct := range colDrops {
			rel := c.relationByOID[ct.relOID]
			if rel == nil {
				continue
			}
			idx, exists := rel.colByName[ct.colName]
			if !exists {
				continue
			}
			col := rel.Columns[idx]
			if col.InhCount != 0 {
				continue
			}
			if err := c.checkChildColumnDrops(rel, col.Name, true); err != nil {
				return err
			}
			if err := c.atDropColumn(rel.Schema, rel, col.Name, true, true, false); err != nil {
				return err
			}
			for _, childOID := range c.findChildRelations(rel.OID) {
				if child := c.relationByOID[childOID]; child != nil {
					if err := c.atDropColumn(child.Schema, child, ct.colName, true, true, true); err != nil {
						return err
					}
				}
			}
			progressed = true
		}
	}

	// If any dependent column still remains (e.g. an inherited column whose
	// parent did not depend on collOID), attempt the drop so PostgreSQL's
	// refusal (42P16) aborts DROP COLLATION before deleting the collation.
	for _, ct := range colDrops {
		rel := c.relationByOID[ct.relOID]
		if rel == nil {
			continue
		}
		if _, exists := rel.colByName[ct.colName]; exists {
			if err := c.atDropColumn(rel.Schema, rel, ct.colName, true, false, false); err != nil {
				return err
			}
		}
	}

	// Drop remaining non-column dependents (composites, domains, ranges, views, indexes, etc.).
	for _, dep := range c.findNormalDependents('L', collOID) {
		if dep.ObjType == 'r' && dep.ObjSubID > 0 {
			if rel := c.relationByOID[dep.ObjOID]; rel != nil && rel.RelKind == 'c' {
				c.cascadeDropRelation(rel)
			}
			continue
		}
		c.dropDependentObject(dep.ObjType, dep.ObjOID)
	}

	if schema != nil {
		delete(schema.Collations, name)
	}
	c.removeDepsOn('L', collOID)
	return nil
}

// removeRuleObjects handles DROP RULE [IF EXISTS] name ON rel [CASCADE|RESTRICT].
//
// pg: src/backend/rewrite/rewriteRemove.c — get_rewrite_oid, RemoveRewriteRuleById
func (c *Catalog) removeRuleObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	type ruleTarget struct {
		rel  *Relation
		rule *Rule
	}
	var targets []ruleTarget
	seenRule := map[uint32]bool{}

	for _, obj := range stmt.Objects.Items {
		list, ok := obj.(*nodes.List)
		if !ok || len(list.Items) < 2 {
			continue
		}
		var schemaName, relName string
		if len(list.Items) == 2 {
			relName = stringVal(list.Items[0])
		} else {
			schemaName = stringVal(list.Items[len(list.Items)-3])
			relName = stringVal(list.Items[len(list.Items)-2])
		}
		ruleName := stringVal(list.Items[len(list.Items)-1])

		rel, otherRelExists, err := c.findRuleTargetRelation(schemaName, relName)
		if err != nil {
			if stmt.Missing_ok && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("rule %q for relation %q does not exist, skipping", ruleName, relName))
				continue
			}
			return err
		}
		if otherRelExists {
			if stmt.Missing_ok || c.snapshot {
				if stmt.Missing_ok {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("rule %q for relation %q does not exist, skipping", ruleName, relName))
				}
				continue
			}
			return &Error{
				Code:    CodeUndefinedObject,
				Message: fmt.Sprintf("rule %q for relation %q does not exist", ruleName, relName),
			}
		}

		if rel.RelKind == 'v' && ruleName == "_RETURN" {
			if c.isExtensionMember(rel.OID) {
				return errDependentObjects("extension", c.extensionMembers[rel.OID])
			}
			return errDependentObjects("view", rel.Name)
		}

		var rule *Rule
		if rel.Rules != nil {
			rule = rel.Rules[ruleName]
		}
		if rule == nil {
			if stmt.Missing_ok || c.snapshot {
				if stmt.Missing_ok {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("rule %q for relation %q does not exist, skipping", ruleName, rel.Name))
				}
				continue
			}
			return &Error{
				Code:    CodeUndefinedObject,
				Message: fmt.Sprintf("rule %q for relation %q does not exist", ruleName, rel.Name),
			}
		}
		if c.isExtensionMember(rule.OID) {
			return errDependentObjects("extension", c.extensionMembers[rule.OID])
		}
		if !seenRule[rule.OID] {
			seenRule[rule.OID] = true
			targets = append(targets, ruleTarget{rel: rel, rule: rule})
		}
	}

	if !cascade {
		for _, t := range targets {
			if t.rule != nil && len(c.findNormalDependents('R', t.rule.OID)) > 0 {
				return errDependentObjects("rule", t.rule.Name)
			}
		}
	}

	for _, t := range targets {
		if t.rule == nil || c.rules[t.rule.OID] == nil {
			continue
		}
		if cascade && len(c.findNormalDependents('R', t.rule.OID)) > 0 {
			c.dropDependents('R', t.rule.OID)
		}
		if c.rules[t.rule.OID] != nil {
			c.removeRule(t.rel, t.rule)
		}
	}
	return nil
}

// findRuleTargetRelation finds the relation a rule is named on, as
// get_object_address_relobject opens it: the first relation of the name on
// the search path. An index or a composite type is not one to open (42809),
// and a sequence opens but holds no rule (otherRelExists).
//
// pg: src/backend/catalog/objectaddress.c — get_object_address_relobject
// pg: src/backend/access/table/table.c — table_openrv_extended (validate_relation_kind)
func (c *Catalog) findRuleTargetRelation(schemaName, relName string) (*Relation, bool, error) {
	find := func(s *Schema) (*Relation, bool, error) {
		if r := s.Relations[relName]; r != nil {
			if r.RelKind == 'c' {
				return nil, false, errCannotOpenRelation(relName, "composite types")
			}
			return r, false, nil
		}
		if idx := s.Indexes[relName]; idx != nil {
			kind := "indexes"
			if rel := c.relationByOID[idx.RelOID]; rel != nil && rel.RelKind == 'p' {
				kind = "partitioned indexes"
			}
			return nil, false, errCannotOpenRelation(relName, kind)
		}
		if s.Sequences[relName] != nil {
			return nil, true, nil
		}
		return nil, false, nil
	}
	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil, false, errUndefinedSchema(schemaName)
		}
		if r, other, err := find(s); r != nil || other || err != nil {
			return r, other, err
		}
		return nil, false, errUndefinedTable(relName)
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		s := c.schemas[nsOID]
		if s == nil {
			continue
		}
		if r, other, err := find(s); r != nil || other || err != nil {
			return r, other, err
		}
	}
	return nil, false, errUndefinedTable(relName)
}

// errCannotOpenRelation is table_open's refusal of a relation of a kind it
// does not open: an index, a partitioned index or a composite type.
//
// pg: src/backend/access/table/table.c — validate_relation_kind
func errCannotOpenRelation(name, kinds string) error {
	return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(
		"cannot open relation %q\nDetail: This operation is not supported for %s.", name, kinds)}
}

func (c *Catalog) removeOperatorObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	var targets []*BuiltinOperator
	var pinned error
	dropOpOIDs := make(map[uint32]bool)
	for _, item := range stmt.Objects.Items {
		owa, ok := item.(*nodes.ObjectWithArgs)
		if !ok || owa == nil {
			continue
		}
		op, err := c.lookupOperWithArgs(owa)
		if err != nil {
			// With IF EXISTS, LookupOperName finds nothing for a postfix
			// operator rather than refusing it.
			var e *Error
			postfix := errors.As(err, &e) && e.Code == CodeSyntaxError
			if (stmt.Missing_ok && (missingObject(err) || postfix)) || (c.snapshot && missingObject(err)) {
				if stmt.Missing_ok {
					c.addWarning(CodeWarningSkip, "operator does not exist, skipping")
				}
				continue
			}
			return err
		}
		if op.OID < FirstNormalObjectId {
			if pinned == nil {
				pinned = &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
					"cannot drop operator %s because it is required by the database system",
					c.memberObjectDescription(OpFamilyMember{Object: op.OID}))}
			}
			continue
		}
		if c.isExtensionMember(op.OID) {
			return errDependentObjects("extension", c.extensionMembers[op.OID])
		}
		if !dropOpOIDs[op.OID] {
			dropOpOIDs[op.OID] = true
			targets = append(targets, op)
		}
	}
	// Every name is looked up before anything is dropped.
	if pinned != nil {
		return pinned
	}
	if !cascade {
		for _, op := range targets {
			for _, dep := range c.findNormalDependents('O', op.OID) {
				if !(dep.ObjType == 'O' && dropOpOIDs[dep.ObjOID]) {
					return errDependentObjects("operator", op.Name)
				}
			}
			if c.autoDependentColumnsNeedCascade('O', op.OID, nil) {
				return errDependentObjects("operator", op.Name)
			}
		}
	}
	for _, op := range targets {
		c.detachOperatorFromOpFamilies(op)
		if cascade {
			c.dropDependents('O', op.OID)
		}
		c.removeOperator(op.OID)
	}
	return nil
}

// detachOperatorFromOpFamilies removes a dropped operator from the families
// that hold it as a loose member, which depend on it automatically: the
// family stays.
func (c *Catalog) detachOperatorFromOpFamilies(op *BuiltinOperator) {
	var fams []uint32
	for _, d := range c.deps {
		if d.ObjType == 'Q' && d.RefType == 'O' && d.RefOID == op.OID && d.DepType == DepAuto {
			fams = append(fams, d.ObjOID)
		}
	}
	for _, famOID := range fams {
		c.removeDep('Q', famOID, 'O', op.OID)
		fam := c.opFamilies[famOID]
		if fam == nil {
			continue
		}
		fam.Members = slices.DeleteFunc(fam.Members, func(m OpFamilyMember) bool {
			return !m.IsFunction && !m.Hard && m.Object == op.OID
		})
		c.forgetOpFamilyOperatorName(fam, op.OID)
	}
}

func (c *Catalog) removeAccessMethodObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	var targets []*AccessMethod
	seen := make(map[uint32]bool)
	for _, item := range stmt.Objects.Items {
		name := stringVal(item)
		if name == "" {
			if list, ok := item.(*nodes.List); ok && len(list.Items) > 0 {
				name = stringVal(list.Items[len(list.Items)-1])
			}
		}
		am := c.accessMethodByName[name]
		if am == nil {
			if stmt.Missing_ok || c.snapshot {
				if stmt.Missing_ok {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("access method %q does not exist, skipping", name))
				}
				continue
			}
			return errUndefinedObject("access method", name)
		}
		if am.OID < FirstNormalObjectId {
			return &Error{
				Code:    CodeDependentObjects,
				Message: fmt.Sprintf("cannot drop access method %s because it is required by the database system", am.Name),
			}
		}
		if c.isExtensionMember(am.OID) {
			return errDependentObjects("extension", c.extensionMembers[am.OID])
		}
		if !seen[am.OID] {
			seen[am.OID] = true
			targets = append(targets, am)
		}
	}
	if !cascade {
		for _, am := range targets {
			if c.accessMethodNeedsCascade(am.OID) {
				return errDependentObjects("access method", am.Name)
			}
		}
	}
	for _, am := range targets {
		c.cascadeDropAccessMethod(am.OID)
	}
	return nil
}

func (c *Catalog) removeOpClassObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	var targets []*OpClass
	var pinned error
	seen := make(map[uint32]bool)
	for _, item := range stmt.Objects.Items {
		amName, names := opClassObjectNames(item)
		// get_index_am_oid is asked with missing_ok false: IF EXISTS does not
		// skip an access method that does not exist.
		am, err := c.lookupIndexAccessMethod(amName)
		if err != nil {
			if c.snapshot && missingObject(err) {
				continue
			}
			return err
		}
		opc, builtin, err := c.getOpClass(am, names)
		if err != nil {
			if (stmt.Missing_ok || c.snapshot) && missingObject(err) {
				if stmt.Missing_ok {
					_, className := qualifiedName(names)
					c.addWarning(CodeWarningSkip, fmt.Sprintf("operator class %q does not exist, skipping", className))
				}
				continue
			}
			return err
		}
		if builtin {
			if pinned == nil {
				_, className := qualifiedName(names)
				pinned = &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
					"cannot drop operator class %s for access method %s because it is required by the database system", className, am.Name)}
			}
			continue
		}
		if c.isExtensionMember(opc.OID) {
			return errDependentObjects("extension", c.extensionMembers[opc.OID])
		}
		if !seen[opc.OID] {
			seen[opc.OID] = true
			targets = append(targets, opc)
		}
	}
	// Every name is looked up before anything is dropped.
	if pinned != nil {
		return pinned
	}
	if !cascade {
		for _, opc := range targets {
			for _, refClass := range []byte{'o', 'q'} {
				if len(c.findNormalDependents(refClass, opc.OID)) > 0 {
					return errDependentObjects("operator class", opc.Name)
				}
			}
		}
	}
	for _, opc := range targets {
		if c.opClasses[opc.OID] == nil {
			continue
		}
		if cascade {
			c.cascadeDropOpClass(opc.OID)
		} else {
			c.removeOpClass(opc.OID)
		}
	}
	return nil
}

// removeOpFamilyObjects drops the operator families a DROP OPERATOR FAMILY
// names, with their classes, which depend on them automatically.
//
// pg: src/backend/commands/dropcmds.c — RemoveObjects
// pg: src/backend/catalog/objectaddress.c — get_object_address_opcf
func (c *Catalog) removeOpFamilyObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	var targets []*OpFamily
	var pinned error
	seen := make(map[uint32]bool)
	for _, item := range stmt.Objects.Items {
		amName, names := opClassObjectNames(item)
		// get_index_am_oid is asked with missing_ok false: IF EXISTS does not
		// skip an access method that does not exist.
		am, err := c.lookupIndexAccessMethod(amName)
		if err != nil {
			if c.snapshot && missingObject(err) {
				continue
			}
			return err
		}
		fam, builtin, err := c.getOpFamily(am, names)
		if err != nil {
			if (stmt.Missing_ok || c.snapshot) && missingObject(err) {
				if stmt.Missing_ok {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("operator family \"%s\" does not exist for access method \"%s\", skipping",
						nameListToString(names), am.Name))
				}
				continue
			}
			return err
		}
		if builtin {
			if pinned == nil {
				_, famName := qualifiedName(names)
				pinned = &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
					"cannot drop operator family %s for access method %s because it is required by the database system", famName, am.Name)}
			}
			continue
		}
		if c.isExtensionMember(fam.OID) {
			return errDependentObjects("extension", c.extensionMembers[fam.OID])
		}
		if !seen[fam.OID] {
			seen[fam.OID] = true
			targets = append(targets, fam)
		}
	}
	// Every name is looked up before anything is dropped.
	if pinned != nil {
		return pinned
	}
	if !cascade {
		for _, fam := range targets {
			for _, dep := range c.findNormalDependents('Q', fam.OID) {
				// A class of the family goes with it, unless something else
				// depends on the class.
				if opc := c.opClasses[dep.ObjOID]; dep.ObjType == 'q' && opc != nil && opc.FamilyOID == fam.OID {
					if len(c.findNormalDependents('o', opc.OID)) == 0 && len(c.findNormalDependents('q', opc.OID)) == 0 {
						continue
					}
				}
				return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
					"cannot drop operator family %s for access method %s because other objects depend on it",
					c.opFamilyDisplayName(fam), c.accessMethods[fam.AMOID].Name)}
			}
		}
	}
	for _, fam := range targets {
		if c.opFamilies[fam.OID] != nil {
			c.cascadeDropOpFamily(fam.OID)
		}
	}
	return nil
}

// removeCastObjects handles DROP CAST. Each cast is looked up as
// get_object_address finds it (lookupCastObject); one that IF EXISTS finds
// missing is skipped with a notice. An extension's cast is refused, as a
// built-in one is. A snapshot holds no cast, so a cast it lacks is taken as
// dropped.
//
// pg: src/backend/commands/dropcmds.c — RemoveObjects, does_not_exist_skipping (OBJECT_CAST)
func (c *Catalog) removeCastObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	var keys []castKey
	for _, obj := range stmt.Objects.Items {
		key, desc, err := c.lookupCastObject(obj, stmt.Missing_ok)
		if err != nil {
			return err
		}
		if desc == "" {
			continue
		}
		if c.isBuiltinCast(key) {
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop %s because it is required by the database system", desc)}
		}
		// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_EXTENSION)
		if ext := c.extensionCasts[key]; ext != "" {
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop %s because extension %s requires it", desc, ext)}
		}
		keys = append(keys, key)
	}
	for _, key := range keys {
		delete(c.castIndex, key)
		delete(c.extensionCasts, key)
	}
	return nil
}

// lookupCastObject finds the cast a DROP CAST or COMMENT ON CAST names,
// (source AS target), as get_object_address does: each type by
// LookupTypeNameOid, which takes a shell, and then the cast between them
// (get_cast_oid), each refused with 42704 when missing. With missingOK a
// missing type or cast is skipped with does_not_exist_skipping's notice. It
// returns the cast's key and its description, "" when there is none to
// act on: one skipped, or one a snapshot, which holds no casts, lacks.
//
// pg: src/backend/catalog/objectaddress.c — get_object_address (OBJECT_CAST)
// pg: src/backend/commands/functioncmds.c — get_cast_oid
func (c *Catalog) lookupCastObject(obj nodes.Node, missingOK bool) (castKey, string, error) {
	list, ok := obj.(*nodes.List)
	if !ok || len(list.Items) != 2 {
		return castKey{}, "", errInvalidParameterValue("a cast names a source and a target type")
	}
	var types [2]uint32
	for i, item := range list.Items {
		tn, ok := item.(*nodes.TypeName)
		if !ok {
			return castKey{}, "", errInvalidParameterValue("a cast names a source and a target type")
		}
		oid, _, err := c.resolveTypeName(tn)
		if err != nil {
			schema, _ := typeNameParts(tn)
			if c.snapshotLacks(err, schema) {
				return castKey{}, "", nil
			}
			if missingOK && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("type %q does not exist, skipping", typeNameString(tn)))
				return castKey{}, "", nil
			}
			return castKey{}, "", err
		}
		types[i] = oid
	}
	key := castKey{source: types[0], target: types[1]}
	desc := fmt.Sprintf("cast from %s to %s", c.formatType(types[0], -1), c.formatType(types[1], -1))
	if c.castIndex[key] == nil {
		if c.snapshot {
			return castKey{}, "", nil
		}
		if missingOK {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("cast from type %s to type %s does not exist, skipping", typeNameString(list.Items[0].(*nodes.TypeName)), typeNameString(list.Items[1].(*nodes.TypeName))))
			return castKey{}, "", nil
		}
		return castKey{}, "", &Error{Code: CodeUndefinedObject,
			Message: fmt.Sprintf("cast from type %s to type %s does not exist", c.formatType(types[0], -1), c.formatType(types[1], -1))}
	}
	return key, desc, nil
}
