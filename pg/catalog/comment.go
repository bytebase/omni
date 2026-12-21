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
		_, rel, err := c.findRelation(schemaName, tableName)
		if err != nil {
			return err
		}
		// Validate relkind allows column comments.
		// pg: src/backend/catalog/objectaddress.c — get_relation_by_qualified_name
		if rel.RelKind != 'r' && rel.RelKind != 'v' && rel.RelKind != 'm' &&
			rel.RelKind != 'c' && rel.RelKind != 'f' && rel.RelKind != 'p' {
			return errWrongObjectType(tableName, "a table, view, or composite type")
		}
		idx, ok := rel.colByName[colName]
		if !ok {
			return errUndefinedColumn(colName)
		}
		key = commentKey{ObjType: 'r', ObjOID: rel.OID, SubID: rel.Columns[idx].AttNum}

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
		// pg: src/backend/commands/comment.c — CommentObject (OBJECT_FUNCTION etc.)
		// LookupFuncWithArgs allows aggregates when objtype is OBJECT_FUNCTION.
		if owa, ok := stmt.Object.(*nodes.ObjectWithArgs); ok {
			_, bp, _, err := c.resolveRoutineTargetOpts(nodes.ObjectType(stmt.Objtype), owa, false)
			if err != nil {
				return err
			}
			key = commentKey{ObjType: 'f', ObjOID: bp.OID}
		}

	case nodes.OBJECT_SCHEMA:
		name := extractSimpleObjectName(stmt.Object)
		s := c.schemaByName[name]
		if s == nil {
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
			bt = c.typeByName[typeKey{ns: schema.OID, name: domainName}]
		} else {
			for _, nsOID := range c.searchPathWithCatalog() {
				if found := c.typeByName[typeKey{ns: nsOID, name: domainName}]; found != nil {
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
		var foundDC *DomainConstraint
		for _, dc := range dt.Constraints {
			if dc.Name == conName {
				foundDC = dc
				break
			}
		}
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

	case nodes.OBJECT_CONVERSION,
		nodes.OBJECT_OPERATOR,
		nodes.OBJECT_OPCLASS,
		nodes.OBJECT_OPFAMILY,
		nodes.OBJECT_LANGUAGE,
		nodes.OBJECT_FDW,
		nodes.OBJECT_FOREIGN_SERVER,
		nodes.OBJECT_CAST,
		nodes.OBJECT_TRANSFORM,
		nodes.OBJECT_STATISTIC_EXT,
		nodes.OBJECT_TSPARSER,
		nodes.OBJECT_TSDICTIONARY,
		nodes.OBJECT_TSTEMPLATE,
		nodes.OBJECT_TSCONFIGURATION,
		nodes.OBJECT_EXTENSION,
		nodes.OBJECT_ACCESS_METHOD,
		nodes.OBJECT_PUBLICATION,
		nodes.OBJECT_DATABASE,
		nodes.OBJECT_TABLESPACE,
		nodes.OBJECT_ROLE,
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
