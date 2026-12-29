package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// commentKey identifies a comment target.
type commentKey struct {
	ObjType byte
	ObjOID  uint32
	SubID   int16 // attnum for columns, 0 otherwise
}

// CommentObject sets or removes a comment on a catalog object from a pgparser AST.
//
// pg: src/backend/commands/comment.c — CommentObject
func (c *Catalog) CommentObject(stmt *nodes.CommentStmt) error {
	var key commentKey

	switch stmt.Objtype {
	case nodes.OBJECT_TABLE, nodes.OBJECT_VIEW, nodes.OBJECT_MATVIEW, nodes.OBJECT_FOREIGN_TABLE,
		nodes.OBJECT_INDEX, nodes.OBJECT_SEQUENCE:
		// A relation PostgreSQL itself defines takes a comment too, which
		// the catalog does not keep, as it keeps no such relation; one of
		// another kind is refused.
		// pg: src/backend/catalog/objectaddress.c — get_relation_by_qualified_name
		schemaName, name := extractCommentObjectName(stmt.Object)
		if sys := c.systemRelationNamed(schemaName, name); sys != nil {
			return commentRelKindCheck(nodes.ObjectType(stmt.Objtype), sys)
		}
	}

	switch stmt.Objtype {
	case nodes.OBJECT_TABLE:
		schemaName, name := extractCommentObjectName(stmt.Object)
		_, rel, err := c.findRelation(schemaName, name)
		if err != nil {
			return err
		}
		if rel.RelKind != 'r' && rel.RelKind != 'p' {
			return errWrongObjectType(name, "a table")
		}
		key = commentKey{ObjType: 'r', ObjOID: rel.OID}

	case nodes.OBJECT_VIEW:
		schemaName, name := extractCommentObjectName(stmt.Object)
		_, rel, err := c.findRelation(schemaName, name)
		if err != nil {
			return err
		}
		if rel.RelKind != 'v' {
			return errWrongObjectType(name, "a view")
		}
		key = commentKey{ObjType: 'r', ObjOID: rel.OID}

	case nodes.OBJECT_MATVIEW:
		schemaName, name := extractCommentObjectName(stmt.Object)
		_, rel, err := c.findRelation(schemaName, name)
		if err != nil {
			return err
		}
		if rel.RelKind != 'm' {
			return errWrongObjectType(name, "a materialized view")
		}
		key = commentKey{ObjType: 'r', ObjOID: rel.OID}

	case nodes.OBJECT_FOREIGN_TABLE:
		schemaName, name := extractCommentObjectName(stmt.Object)
		_, rel, err := c.findRelation(schemaName, name)
		if err != nil {
			return err
		}
		if rel.RelKind != 'f' {
			return errWrongObjectType(name, "a foreign table")
		}
		key = commentKey{ObjType: 'r', ObjOID: rel.OID}

	case nodes.OBJECT_COLUMN:
		var schemaName, tableName, colName string
		list, ok := stmt.Object.(*nodes.List)
		if !ok || list == nil || len(list.Items) < 2 {
			return &Error{Code: CodeSyntaxError, Message: "column name must be qualified"}
		}
		items := list.Items
		switch len(items) {
		case 2:
			tableName = stringVal(items[0])
			colName = stringVal(items[1])
		case 3:
			schemaName = stringVal(items[0])
			tableName = stringVal(items[1])
			colName = stringVal(items[2])
		case 4:
			// database.schema.table.column: checkDatabaseQualifiers
			// refused another database's.
			schemaName = stringVal(items[1])
			tableName = stringVal(items[2])
			colName = stringVal(items[3])
		default:
			return &Error{Code: CodeSyntaxError, Message: "improper relation name (too many dotted names): " + nameItemsString(items[:len(items)-1])}
		}
		// The relation, of any kind, then its column, a system column too,
		// then whether the relation's kind takes column comments. A
		// comment on a column of a relation PostgreSQL itself defines, of a
		// sequence or on a system column is not kept.
		// pg: src/backend/catalog/objectaddress.c — get_object_address_attribute
		// pg: src/backend/commands/comment.c — CommentObject
		rel, kept := c.systemRelationNamed(schemaName, tableName), false
		if rel == nil {
			var err error
			if _, rel, err = c.findRelation(schemaName, tableName); err != nil {
				seq, seqErr := c.findSequence(schemaName, tableName)
				if seqErr != nil {
					return err
				}
				rel = seq.relation()
			} else {
				kept = true
			}
		}
		var attNum int16
		for _, col := range rel.Columns {
			if col.Name == colName {
				attNum = col.AttNum
				break
			}
		}
		if attNum == 0 {
			if attNum = systemColumnAttNum(rel, colName); attNum == 0 {
				return &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column \"%s\" of relation \"%s\" does not exist", colName, writtenName(schemaName, tableName))}
			}
			kept = false
		}
		if rel.RelKind != 'r' && rel.RelKind != 'v' && rel.RelKind != 'm' &&
			rel.RelKind != 'c' && rel.RelKind != 'f' && rel.RelKind != 'p' {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot set comment on relation \"%s\"", rel.Name)}
		}
		if !kept {
			return nil
		}
		key = commentKey{ObjType: 'r', ObjOID: rel.OID, SubID: attNum}

	case nodes.OBJECT_INDEX:
		// An index is looked up as a relation, so a missing one is 42P01,
		// not DROP INDEX's 42704.
		// pg: src/backend/catalog/objectaddress.c — get_relation_by_qualified_name
		schemaName, name := extractCommentObjectName(stmt.Object)
		_, idx, err := c.findIndexRelation(schemaName, name)
		if err != nil {
			return err
		}
		key = commentKey{ObjType: 'i', ObjOID: idx.OID}

	case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE, nodes.OBJECT_AGGREGATE:
		// A built-in routine takes a comment too.
		// pg: src/backend/catalog/objectaddress.c — get_object_address (OBJECT_FUNCTION etc.)
		if owa, ok := stmt.Object.(*nodes.ObjectWithArgs); ok {
			bp, err := c.lookupFuncWithArgs(nodes.ObjectType(stmt.Objtype), owa)
			if err != nil {
				if c.snapshotLacksAggregate(nodes.ObjectType(stmt.Objtype), owa, err) {
					return nil
				}
				return err
			}
			key = commentKey{ObjType: 'f', ObjOID: bp.OID}
		}

	case nodes.OBJECT_SCHEMA:
		name := extractSimpleObjectName(stmt.Object)
		s := c.schemaByName[name]
		if s == nil {
			if c.snapshotMayHoldSchema(name) {
				return nil
			}
			return errUndefinedSchema(name)
		}
		key = commentKey{ObjType: 'n', ObjOID: s.OID}

	case nodes.OBJECT_TYPE, nodes.OBJECT_DOMAIN:
		// pg: src/backend/catalog/objectaddress.c — get_object_address_type
		oid, name, err := c.commentTypeOID(stmt.Object)
		if err != nil {
			return err
		}
		if nodes.ObjectType(stmt.Objtype) == nodes.OBJECT_DOMAIN {
			if bt := c.typeByOID[oid]; bt == nil || bt.Type != 'd' {
				return errWrongObjectType(name, "a domain")
			}
		}
		key = commentKey{ObjType: 't', ObjOID: oid}

	case nodes.OBJECT_SEQUENCE:
		schemaName, name := extractCommentObjectName(stmt.Object)
		seq, err := c.findSequence(schemaName, name)
		if err != nil {
			return err
		}
		key = commentKey{ObjType: 's', ObjOID: seq.OID}

	case nodes.OBJECT_TABCONSTRAINT:
		var schemaName, tableName, conName string
		if list, ok := stmt.Object.(*nodes.List); ok {
			items := list.Items
			switch len(items) {
			case 2:
				tableName = stringVal(items[0])
				conName = stringVal(items[1])
			case 3:
				schemaName = stringVal(items[0])
				tableName = stringVal(items[1])
				conName = stringVal(items[2])
			}
		}
		rel, isSeq, err := c.openTableLikeRelation(schemaName, tableName)
		if err != nil {
			return err
		}
		var con *Constraint
		if !isSeq && rel != nil {
			for _, cc := range c.consByRel[rel.OID] {
				if cc.Name == conName {
					con = cc
					break
				}
			}
		}
		if con == nil {
			return errUndefinedObject("constraint", conName)
		}
		key = commentKey{ObjType: 'c', ObjOID: con.OID}

	case nodes.OBJECT_POLICY:
		var schemaName, tableName, policyName string
		if list, ok := stmt.Object.(*nodes.List); ok {
			items := list.Items
			switch len(items) {
			case 2:
				tableName = stringVal(items[0])
				policyName = stringVal(items[1])
			case 3:
				schemaName = stringVal(items[0])
				tableName = stringVal(items[1])
				policyName = stringVal(items[2])
			}
		}
		rel, isSeq, err := c.openTableLikeRelation(schemaName, tableName)
		if err != nil {
			return err
		}
		var policy *Policy
		if !isSeq && rel != nil {
			for _, p := range c.policiesByRel[rel.OID] {
				if p.Name == policyName {
					policy = p
					break
				}
			}
		}
		if policy == nil {
			return errUndefinedObject("policy", policyName)
		}
		key = commentKey{ObjType: 'p', ObjOID: policy.OID}

	case nodes.OBJECT_DOMCONSTRAINT:
		// COMMENT ON CONSTRAINT name ON DOMAIN type
		// pg: src/backend/commands/comment.c — CommentObject (OBJECT_DOMCONSTRAINT)
		var schemaName, domainName, conName string
		if list, ok := stmt.Object.(*nodes.List); ok {
			items := list.Items
			switch len(items) {
			case 2:
				if tn, ok := items[0].(*nodes.TypeName); ok {
					schemaName, domainName = qualifiedName(tn.Names)
				} else {
					domainName = stringVal(items[0])
				}
				conName = stringVal(items[1])
			case 3:
				schemaName = stringVal(items[0])
				domainName = stringVal(items[1])
				conName = stringVal(items[2])
			}
		}
		var bt *BuiltinType
		if schemaName != "" {
			schema, err := c.resolveTargetSchema(schemaName)
			if err != nil {
				return err
			}
			bt = c.namedType(schema.OID, domainName)
		} else {
			for _, nsOID := range c.searchPathWithCatalog() {
				if found := c.namedType(nsOID, domainName); found != nil {
					bt = found
					break
				}
			}
		}
		if bt == nil {
			return errUndefinedType(domainName)
		}
		if bt.Type != 'd' {
			return errWrongObjectType(domainName, "a domain")
		}
		dt := c.domainTypes[bt.OID]
		if dt == nil {
			return errUndefinedType(domainName)
		}
		foundDC, _ := dt.constraintNamed(conName)
		if foundDC == nil {
			return errUndefinedObject("constraint", conName)
		}
		key = commentKey{ObjType: 'd', ObjOID: foundDC.OID}

	case nodes.OBJECT_TRIGGER:
		var schemaName, tableName, trigName string
		if list, ok := stmt.Object.(*nodes.List); ok {
			items := list.Items
			switch len(items) {
			case 2:
				tableName = stringVal(items[0])
				trigName = stringVal(items[1])
			case 3:
				schemaName = stringVal(items[0])
				tableName = stringVal(items[1])
				trigName = stringVal(items[2])
			}
		}
		rel, isSeq, err := c.openTableLikeRelation(schemaName, tableName)
		if err != nil {
			return err
		}
		var found bool
		if !isSeq && rel != nil {
			for _, trig := range c.triggersByRel[rel.OID] {
				if trig.Name == trigName {
					key = commentKey{ObjType: 'g', ObjOID: trig.OID}
					found = true
					break
				}
			}
		}
		if !found {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("trigger %q does not exist", trigName)}
		}

	case nodes.OBJECT_EVENT_TRIGGER:
		name := extractSimpleObjectName(stmt.Object)
		evt := c.eventTriggerByName[name]
		if evt == nil {
			// A snapshot holds no event trigger.
			if c.snapshot {
				return nil
			}
			return errUndefinedObject("event trigger", name)
		}
		key = commentKey{ObjType: 'E', ObjOID: evt.OID}

	case nodes.OBJECT_RULE:
		var schemaName, tableName, ruleName string
		if list, ok := stmt.Object.(*nodes.List); ok {
			items := list.Items
			switch len(items) {
			case 2:
				tableName = stringVal(items[0])
				ruleName = stringVal(items[1])
			case 3:
				schemaName = stringVal(items[0])
				tableName = stringVal(items[1])
				ruleName = stringVal(items[2])
			}
		}
		_, rel, err := c.findRelation(schemaName, tableName)
		if err != nil {
			return err
		}
		var rule *Rule
		if rel.Rules != nil {
			rule = rel.Rules[ruleName]
		}
		if rule == nil {
			// A view's or materialized view's _RETURN rule is not kept
			// as a rule; a comment on it is not kept either.
			// pg: src/backend/rewrite/rewriteDefine.c — DefineQueryRewrite
			if ruleName == "_RETURN" && (rel.RelKind == 'v' || rel.RelKind == 'm') {
				return nil
			}
			// A snapshot holds no rule.
			if c.snapshot {
				return nil
			}
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("rule %q for relation %q does not exist", ruleName, rel.Name)}
		}
		key = commentKey{ObjType: 'R', ObjOID: rule.OID}

	case nodes.OBJECT_COLLATION:
		list, ok := stmt.Object.(*nodes.List)
		if !ok {
			return fmt.Errorf("unsupported comment target for collation")
		}
		_, oid, err := c.resolveCollationList(list)
		if err != nil {
			return err
		}
		if oid == 0 {
			// A built-in collation's comment is not part of a schema.
			return nil
		}
		key = commentKey{ObjType: 'L', ObjOID: oid}

	case nodes.OBJECT_OPERATOR:
		// pg: src/backend/catalog/objectaddress.c — get_object_address (OBJECT_OPERATOR)
		owa, ok := stmt.Object.(*nodes.ObjectWithArgs)
		if !ok {
			return nil
		}
		op, err := c.lookupOperWithArgs(owa)
		if err != nil {
			// A snapshot holds no operator.
			if opSchema, _ := qualifiedName(owa.Objname); c.snapshotLacks(err, opSchema) {
				return nil
			}
			return err
		}
		key = commentKey{ObjType: 'O', ObjOID: op.OID}

	case nodes.OBJECT_OPCLASS, nodes.OBJECT_OPFAMILY:
		// The access method, which must be an index method, then the
		// class or family of it. A built-in one takes the comment, which
		// is not kept.
		// pg: src/backend/catalog/objectaddress.c — get_object_address_opcf
		// A snapshot holds no access method, operator class or family but
		// a bundled extension's.
		amName, names := opClassObjectNames(stmt.Object)
		opcSchema, _ := qualifiedName(names)
		am, err := c.lookupIndexAccessMethod(amName)
		if err != nil {
			if c.snapshotLacks(err, opcSchema) {
				return nil
			}
			return err
		}
		if nodes.ObjectType(stmt.Objtype) == nodes.OBJECT_OPCLASS {
			opc, _, err := c.getOpClass(am, names)
			if err != nil || opc == nil {
				if c.snapshotLacks(err, opcSchema) {
					return nil
				}
				return err
			}
			key = commentKey{ObjType: 'q', ObjOID: opc.OID}
		} else {
			fam, _, err := c.getOpFamily(am, names)
			if err != nil || fam == nil {
				if c.snapshotLacks(err, opcSchema) {
					return nil
				}
				return err
			}
			key = commentKey{ObjType: 'Q', ObjOID: fam.OID}
		}

	case nodes.OBJECT_TSPARSER, nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSTEMPLATE, nodes.OBJECT_TSCONFIGURATION,
		nodes.OBJECT_CONVERSION:
		// The catalog keeps these and no comment on them.
		// pg: src/backend/catalog/objectaddress.c — get_object_address
		return c.checkNsObjectName(nodes.ObjectType(stmt.Objtype), stmt.Object)
	case nodes.OBJECT_STATISTIC_EXT:
		// The catalog keeps no extended statistics; it checks the schema
		// the name gives, and keeps no comment.
		// pg: src/backend/catalog/objectaddress.c — get_object_address
		return c.checkUnkeptObjectSchema(stmt.Object)

	case nodes.OBJECT_ACCESS_METHOD, nodes.OBJECT_FDW,
		nodes.OBJECT_FOREIGN_SERVER, nodes.OBJECT_ROLE, nodes.OBJECT_TABLESPACE:
		// The catalog keeps these by name and no comment on them; it
		// checks that the one named exists, as DROP does. A snapshot holds
		// no tablespace or access method, nor every role, nor the wrappers
		// of an extension the catalog does not bundle, and an SDL may name
		// wrappers and servers it does not declare.
		// pg: src/backend/catalog/objectaddress.c — get_object_address_unqualified
		name := extractSimpleObjectName(stmt.Object)
		switch stmt.Objtype {
		case nodes.OBJECT_ACCESS_METHOD:
			if c.accessMethodByName[name] == nil && !c.snapshot {
				return errUndefinedObject("access method", name)
			}
		case nodes.OBJECT_FDW:
			if c.fdws[name] == nil && !c.allowImplicitForeignServer && !c.snapshotMayHoldExtensionMember() {
				return errUndefinedObject("foreign-data wrapper", name)
			}
		case nodes.OBJECT_FOREIGN_SERVER:
			if c.foreignServers[name] == nil && !c.allowImplicitForeignServer {
				return errUndefinedObject("server", name)
			}
		case nodes.OBJECT_ROLE:
			return c.checkRole(name)
		case nodes.OBJECT_TABLESPACE:
			return c.checkTablespace(name)
		}
		return nil

	case nodes.OBJECT_LANGUAGE:
		// pg: src/backend/catalog/objectaddress.c — get_object_address_unqualified
		l, err := c.lookupLanguage(extractSimpleObjectName(stmt.Object))
		if err != nil || l == nil {
			return err
		}
		key = commentKey{ObjType: 'l', ObjOID: l.OID}
	case nodes.OBJECT_TRANSFORM:
		return c.checkTransformObject(stmt.Object, false)
	case nodes.OBJECT_CAST:
		// The catalog keeps casts and no comment on them.
		_, _, err := c.lookupCastObject(stmt.Object, false)
		return err
	case nodes.OBJECT_EXTENSION:
		// The catalog keeps extensions and no comment on them; it checks
		// that the one named exists, as DROP EXTENSION does. An SDL names
		// extensions it does not create.
		// pg: src/backend/catalog/objectaddress.c — get_object_address_unqualified (get_extension_oid)
		name := extractSimpleObjectName(stmt.Object)
		if c.extByName[name] == nil && !c.snapshot && !c.allowImplicitForeignServer {
			return errUndefinedObject("extension", name)
		}
		return nil
	case nodes.OBJECT_PUBLICATION,
		nodes.OBJECT_DATABASE,
		nodes.OBJECT_LARGEOBJECT:
		// No-op: these object types are not tracked by pgddl.
		return nil

	default:
		return fmt.Errorf("unsupported comment object type %d", stmt.Objtype)
	}

	if stmt.Comment == "" {
		delete(c.comments, key)
	} else {
		c.comments[key] = stmt.Comment
	}
	return nil
}

// commentTypeOID resolves the type COMMENT ON TYPE or DOMAIN names, and
// gives its name as written for messages. The parser gives a TypeName, as
// gram.y does; a modifier is checked as for any type name, and an array
// bound names the array type.
func (c *Catalog) commentTypeOID(obj nodes.Node) (uint32, string, error) {
	if tn, ok := obj.(*nodes.TypeName); ok {
		// The parser gives the names as written (and a keyword type as
		// pg_catalog's name): look them up exactly, with no alias and the
		// schema kept, as LookupTypeName does.
		schemaName, name := typeNameParts(tn)
		typmod := int32(-1)
		if tn.Typmods != nil && len(tn.Typmods.Items) > 0 {
			typmod = 0
		}
		isArray := tn.ArrayBounds != nil && len(tn.ArrayBounds.Items) > 0
		oid, _, err := c.lookupType(schemaName, name, name, isArray, typmod)
		if err != nil {
			return 0, typeNameString(tn), err
		}
		return oid, typeNameString(tn), nil
	}
	schemaName, name := extractCommentObjectName(obj)
	schema, err := c.resolveTargetSchema(schemaName)
	if err != nil {
		return 0, name, err
	}
	bt := c.typeByName[typeKey{ns: schema.OID, name: name}]
	if bt == nil {
		return 0, name, errUndefinedType(name)
	}
	return bt.OID, name, nil
}

// typeNameString writes a TypeName's qualified name, with [] for an array.
func typeNameString(tn *nodes.TypeName) string {
	var parts []string
	if tn.Names != nil {
		for _, item := range tn.Names.Items {
			parts = append(parts, stringVal(item))
		}
	}
	name := strings.Join(parts, ".")
	if tn.ArrayBounds != nil && len(tn.ArrayBounds.Items) > 0 {
		name += "[]"
	}
	return name
}

// extractCommentObjectName extracts schema and name from a comment Object node.
// The Object can be a *nodes.List of String nodes or a *nodes.String.
func extractCommentObjectName(obj nodes.Node) (schema, name string) {
	switch n := obj.(type) {
	case *nodes.List:
		return qualifiedName(n)
	case *nodes.String:
		return "", n.Str
	default:
		return "", ""
	}
}

// systemRelationNamed returns the relation PostgreSQL itself defines that a
// statement names, looked up as relation_openrv does, or nil.
func (c *Catalog) systemRelationNamed(schemaName, name string) *Relation {
	return c.systemRelations().byName[[2]string{c.relationSchema(schemaName, name), name}]
}

// commentRelKindCheck refuses COMMENT ON TABLE, VIEW and the like on a
// relation of another kind.
//
// pg: src/backend/catalog/objectaddress.c — get_relation_by_qualified_name
func commentRelKindCheck(objtype nodes.ObjectType, rel *Relation) error {
	switch objtype {
	case nodes.OBJECT_TABLE:
		if rel.RelKind != 'r' && rel.RelKind != 'p' {
			return errWrongObjectType(rel.Name, "a table")
		}
	case nodes.OBJECT_VIEW:
		if rel.RelKind != 'v' {
			return errWrongObjectType(rel.Name, "a view")
		}
	case nodes.OBJECT_MATVIEW:
		if rel.RelKind != 'm' {
			return errWrongObjectType(rel.Name, "a materialized view")
		}
	case nodes.OBJECT_FOREIGN_TABLE:
		if rel.RelKind != 'f' {
			return errWrongObjectType(rel.Name, "a foreign table")
		}
	case nodes.OBJECT_INDEX:
		if rel.RelKind != 'i' && rel.RelKind != 'I' {
			return errWrongObjectType(rel.Name, "an index")
		}
	case nodes.OBJECT_SEQUENCE:
		if rel.RelKind != 'S' {
			return errWrongObjectType(rel.Name, "a sequence")
		}
	}
	return nil
}

// extractSimpleObjectName extracts a simple name from a comment Object node.
func extractSimpleObjectName(obj nodes.Node) string {
	switch n := obj.(type) {
	case *nodes.String:
		return n.Str
	case *nodes.List:
		if len(n.Items) > 0 {
			return stringVal(n.Items[len(n.Items)-1])
		}
	}
	return ""
}

// GetComment returns the comment for the given object, if any.
func (c *Catalog) GetComment(objType byte, objOID uint32, subID int16) (string, bool) {
	s, ok := c.comments[commentKey{ObjType: objType, ObjOID: objOID, SubID: subID}]
	return s, ok
}

// removeComments deletes all comments for the given object (including sub-objects like columns).
func (c *Catalog) removeComments(objType byte, objOID uint32) {
	for k := range c.comments {
		if k.ObjType == objType && k.ObjOID == objOID {
			delete(c.comments, k)
		}
	}
}
