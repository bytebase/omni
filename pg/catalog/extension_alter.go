package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// maxFuncArgs is the most arguments a routine takes.
//
// pg: src/include/pg_config_manual.h — FUNC_MAX_ARGS
const maxFuncArgs = 100

// alterExtension runs ALTER EXTENSION ... UPDATE. The extension must exist,
// TO may be given once, and the version it names must be a valid name. The
// catalog does not hold the extension's control and script files, so it
// cannot tell which versions an update path reaches: it takes any valid
// version and records it, as CREATE EXTENSION records VERSION, and records
// UPDATE with no TO, the default version, as no version.
//
// pg: src/backend/commands/extension.c — ExecAlterExtensionStmt
func (c *Catalog) alterExtension(stmt *nodes.AlterExtensionStmt) error {
	ext := c.extByName[stmt.Extname]
	if ext == nil {
		return errUndefinedObject("extension", stmt.Extname)
	}
	if err := c.checkExtensionControlPath(); err != nil {
		return err
	}
	var newVersion *nodes.DefElem
	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok || de.Defname != "new_version" {
				continue
			}
			if newVersion != nil {
				return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
			}
			newVersion = de
		}
	}
	ctl := c.release.extensionControls[ext.Name]
	if newVersion == nil || newVersion.Arg == nil {
		// UPDATE with no TO updates to the default version.
		if ctl != nil {
			if err := c.checkExtensionUpdatePath(ext, ctl, ctl.defaultVersion); err != nil {
				return err
			}
		}
		if !c.isDefaultExtensionVersion(ext.Name, ext.Version) {
			ext.membersUnknown = true
		}
		ext.Version = ""
		return nil
	}
	version := defElemString(newVersion)
	if err := checkValidVersionName(version); err != nil {
		return err
	}
	if version == ext.Version {
		c.addWarning(CodeWarningSkip, fmt.Sprintf("version %q of extension %q is already installed", version, ext.Name))
		return nil
	}
	if ctl != nil {
		if err := c.checkExtensionUpdatePath(ext, ctl, version); err != nil {
			return err
		}
	}
	// An update from a version the catalog knows to another runs a script,
	// unless no update path reaches it, which is refused too. The script's
	// search path names the extension's schema, which must be one a search
	// path can name as itself. A version the catalog does not know may be
	// the one asked for, which runs nothing.
	// pg: src/backend/commands/extension.c — ApplyExtensionUpdates, execute_extension_script
	if ext.Version != "" {
		if s := c.schemas[ext.SchemaOID]; s != nil {
			if err := c.checkExtensionSchemaName(s.Name); err != nil {
				return err
			}
		}
	}
	if !c.isDefaultExtensionVersion(ext.Name, ext.Version) || !c.isDefaultExtensionVersion(ext.Name, version) {
		ext.membersUnknown = true
	}
	ext.Version = version
	return nil
}

// checkExtensionUpdatePath refuses to update ext to version when no update
// scripts lead from its installed version there: the version it was
// created or updated to, or the control file's default. An installed
// version the scripts do not name, as a snapshot may hold, is not judged.
//
// pg: src/backend/commands/extension.c — ExecAlterExtensionStmt, identify_update_path
func (c *Catalog) checkExtensionUpdatePath(ext *Extension, ctl *extensionControl, version string) error {
	if c.installingSnapshot {
		return nil
	}
	old := ext.Version
	if old == "" {
		old = ctl.defaultVersion
	}
	if old == version || !ctl.knows(old) || ctl.updatePath(old, version) {
		return nil
	}
	return errInvalidParameterValue(fmt.Sprintf("extension %q has no update path from version %q to version %q", ext.Name, old, version))
}

// checkValidVersionName refuses a version name a script file name could not
// hold unambiguously.
//
// pg: src/backend/commands/extension.c — check_valid_version_name
func checkValidVersionName(version string) error {
	var detail string
	switch {
	case version == "":
		detail = "Version names must not be empty."
	case strings.Contains(version, "--"):
		detail = `Version names must not contain "--".`
	case version[0] == '-' || version[len(version)-1] == '-':
		detail = `Version names must not begin or end with "-".`
	case strings.Contains(version, "/"):
		detail = "Version names must not contain directory separator characters."
	default:
		return nil
	}
	return &Error{Code: CodeInvalidParameterValue, Message: fmt.Sprintf("invalid extension version name: %q: %s", version, detail)}
}

// A memberAddress is the object ALTER EXTENSION ADD or DROP names, under
// the keys the catalog records extension membership by.
type memberAddress struct {
	// desc names the object for messages.
	desc string
	// oids are the object's OID and, for a composite type, its relation's,
	// under which Diff looks a composite up.
	oids []uint32
	// cast is the cast named, which has no OID in the catalog.
	cast *castKey
	// dependents are the OIDs ADD and DROP take along from 17: a type's
	// array and multirange, a relation's row type and its array.
	dependents []uint32
	// dependentType marks an implicit array type or a relation's row type,
	// which belongs to no extension of its own before 17.
	dependentType bool
	// schema is the OID of the schema named, for SCHEMA.
	schema uint32
}

// unseen reports whether the catalog holds no key for the object: a kind it
// does not track, or a built-in object of one it tracks only for users. The
// statement is taken and changes nothing.
func (m memberAddress) unseen() bool {
	return len(m.oids) == 0 && m.cast == nil
}

// alterExtensionContents runs ALTER EXTENSION ... ADD or DROP: it finds the
// extension and the object, as get_object_address does, and adds the object
// to the extension's members or drops it from them.
//
// pg: src/backend/commands/extension.c — ExecAlterExtensionContentsStmt, ExecAlterExtensionContentsRecurse
func (c *Catalog) alterExtensionContents(stmt *nodes.AlterExtensionContentsStmt) error {
	switch stmt.Objtype {
	case nodes.OBJECT_DATABASE, nodes.OBJECT_EXTENSION, nodes.OBJECT_INDEX, nodes.OBJECT_PUBLICATION,
		nodes.OBJECT_ROLE, nodes.OBJECT_STATISTIC_EXT, nodes.OBJECT_SUBSCRIPTION, nodes.OBJECT_TABLESPACE:
		return &Error{Code: CodeInvalidObjectDefinition, Message: "cannot add an object of this type to an extension"}
	}
	ext := c.extByName[stmt.Extname]
	if ext == nil {
		return errUndefinedObject("extension", stmt.Extname)
	}
	adding := stmt.Action > 0
	m, err := c.extensionMemberAddress(stmt.Objtype, stmt.Object)
	if err != nil {
		// A member the catalog cannot see, such as an object of an extension
		// whose script it does not hold, may still be the one DROP names
		// (extensionMembersUnknown). Otherwise PostgreSQL refuses it too:
		// as missing, or as no member of the extension. A missing language
		// is one where languages are known (lookupLanguage).
		if !adding && missingObject(err) && stmt.Objtype != nodes.OBJECT_LANGUAGE && !isNsObjectKind(stmt.Objtype) && c.extensionMembersUnknown(ext) {
			return nil
		}
		return err
	}
	if m.unseen() {
		return nil
	}
	recurse := c.release.dependentTypesExtensionMembers

	if adding {
		// Before 17, an implicit array or a row type is a member only once
		// ADD names it: the catalog records a membership ADD made, and
		// cannot tell one from the extension script it ran.
		if !m.dependentType || recurse || c.extensionMembershipMoved[m.oids[0]] {
			if owner, ok := c.memberExtension(m); ok {
				return errAlreadyExtensionMember(m.desc, owner)
			}
		}
		if recurse {
			for _, oid := range m.dependents {
				if owner, ok := c.extensionMembers[oid]; ok {
					return errAlreadyExtensionMember(c.typeMemberDesc(oid), owner)
				}
			}
		}
		if m.schema != 0 && m.schema == ext.SchemaOID {
			return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("cannot add schema %q to extension %q because the schema contains the extension", c.schemas[m.schema].Name, ext.Name)}
		}
		for _, oid := range m.oids {
			c.extensionMembers[oid] = ext.Name
			c.noteMembershipMoved(oid)
		}
		if m.cast != nil {
			c.extensionCasts[*m.cast] = ext.Name
		}
		if recurse {
			for _, oid := range m.dependents {
				c.extensionMembers[oid] = ext.Name
				c.noteMembershipMoved(oid)
			}
		}
		return nil
	}

	// A member of an extension the catalog cannot name ("") may be this one.
	owner, ok := c.memberExtension(m)
	// Before 17, an implicit array or a row type is a member only once ADD
	// names it, which the catalog records.
	if m.dependentType && !recurse && !c.extensionMembershipMoved[m.oids[0]] {
		ok = false
	}
	if !ok || owner != "" && owner != ext.Name {
		return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("%s is not a member of extension %q", m.desc, ext.Name)}
	}
	drop := func(oid uint32) {
		if owner, ok := c.extensionMembers[oid]; ok && (owner == "" || owner == ext.Name) {
			delete(c.extensionMembers, oid)
			c.noteMembershipMoved(oid)
		}
	}
	for _, oid := range m.oids {
		drop(oid)
	}
	if m.cast != nil {
		delete(c.extensionCasts, *m.cast)
	}
	if recurse {
		for _, oid := range m.dependents {
			drop(oid)
		}
	} else {
		// Before 17, the implicit arrays and the row type that go with the
		// object were never members of their own, unless ADD named them:
		// the catalog marked them with the rest of the extension's script.
		for _, oid := range m.dependents {
			if bt := c.typeByOID[oid]; bt != nil && c.inferredDependentMember(bt) {
				if owner, ok := c.extensionMembers[oid]; ok && (owner == "" || owner == ext.Name) {
					delete(c.extensionMembers, oid)
				}
			}
		}
	}
	return nil
}

// inferredDependentMember reports whether bt is an implicit array or a
// relation's row type, other than a multirange's array, whose membership
// ALTER EXTENSION did not record: before 17 it is a member only through
// what it belongs to.
func (c *Catalog) inferredDependentMember(bt *BuiltinType) bool {
	if c.extensionMembershipMoved[bt.OID] {
		return false
	}
	switch {
	case bt.Elem != 0 && bt.Category == 'A':
		elem := c.typeByOID[bt.Elem]
		return elem == nil || elem.Type != 'm'
	case bt.Type == 'c' && bt.RelID != 0:
		rel := c.relationByOID[bt.RelID]
		return rel != nil && rel.RelKind != 'c'
	}
	return false
}

// noteMembershipMoved records that ALTER EXTENSION moved the object oid into
// or out of an extension.
func (c *Catalog) noteMembershipMoved(oid uint32) {
	if c.extensionMembershipMoved == nil {
		c.extensionMembershipMoved = map[uint32]bool{}
	}
	c.extensionMembershipMoved[oid] = true
}

// A diffKey names an object the way Diff matches it across catalogs: by
// kind and qualified name, or by identity for a routine.
type diffKey struct {
	// kind is 'c' for a relation or sequence, 't' a type, 'f' a routine,
	// 'a' an access method, 'o' a collation, 'w' a foreign-data wrapper,
	// 's' a server and 'e' an event trigger.
	kind         byte
	schema, name string
}

// diffKeyOf returns the diffKey of the object oid, for the kinds Diff leaves
// out as extension members.
func (c *Catalog) diffKeyOf(oid uint32) (diffKey, bool) {
	if rel := c.relationByOID[oid]; rel != nil && rel.Schema != nil {
		return diffKey{'c', rel.Schema.Name, rel.Name}, true
	}
	if seq := c.sequenceByOID[oid]; seq != nil && seq.Schema != nil {
		return diffKey{'c', seq.Schema.Name, seq.Name}, true
	}
	if bt := c.typeByOID[oid]; bt != nil {
		if s := c.schemas[bt.Namespace]; s != nil {
			return diffKey{'t', s.Name, bt.TypeName}, true
		}
	}
	if up := c.userProcs[oid]; up != nil {
		return diffKey{kind: 'f', name: funcIdentity(c, up)}, true
	}
	if am := c.accessMethods[oid]; am != nil {
		return diffKey{kind: 'a', name: am.Name}, true
	}
	if schema, uc := collationByOID(c, oid); uc != nil {
		return diffKey{'o', schema, uc.Name}, true
	}
	if evt := c.eventTriggers[oid]; evt != nil {
		return diffKey{kind: 'e', name: evt.Name}, true
	}
	for _, fdw := range c.fdws {
		if fdw != nil && fdw.OID == oid {
			return diffKey{kind: 'w', name: fdw.Name}, true
		}
	}
	for _, srv := range c.foreignServers {
		if srv != nil && srv.OID == oid {
			return diffKey{kind: 's', name: srv.Name}, true
		}
	}
	return diffKey{}, false
}

// objectByDiffKey finds the object of c that key names.
func (c *Catalog) objectByDiffKey(key diffKey) (uint32, bool) {
	switch key.kind {
	case 'a':
		if am := c.accessMethodByName[key.name]; am != nil {
			return am.OID, true
		}
		return 0, false
	case 'f':
		for _, up := range c.userProcs {
			if funcIdentity(c, up) == key.name {
				return up.OID, true
			}
		}
		return 0, false
	case 'e':
		if evt := c.eventTriggerByName[key.name]; evt != nil {
			return evt.OID, true
		}
		return 0, false
	case 'w':
		if fdw := c.fdws[key.name]; fdw != nil {
			return fdw.OID, true
		}
		return 0, false
	case 's':
		if srv := c.foreignServers[key.name]; srv != nil {
			return srv.OID, true
		}
		return 0, false
	}
	s := c.schemaByName[key.schema]
	if s == nil {
		return 0, false
	}
	switch key.kind {
	case 'c':
		if rel := s.Relations[key.name]; rel != nil {
			return rel.OID, true
		}
		if seq := s.Sequences[key.name]; seq != nil {
			return seq.OID, true
		}
	case 't':
		if bt := c.typeByName[typeKey{ns: s.OID, name: key.name}]; bt != nil {
			return bt.OID, true
		}
	case 'o':
		if uc := s.Collations[key.name]; uc != nil {
			return uc.OID, true
		}
	}
	return 0, false
}

// diffMemberFilters returns whether Diff leaves an object of from, and one
// of to, out as an extension's member, which the extension creates and
// drops. An object ALTER EXTENSION ADD or DROP moved into or out of an
// extension on either side is the same object on both, whose membership no
// migration statement changes: to decides for both sides, so that Diff
// leaves it out on both when it ends a member and compares it on both when
// it does not, and no migration creates or drops it.
func diffMemberFilters(from, to *Catalog) (skipFrom, skipTo func(oid uint32) bool) {
	skipFrom, skipTo = from.isExtensionMember, to.isExtensionMember
	if from == nil || to == nil {
		return skipFrom, skipTo
	}
	moved := map[diffKey]bool{}
	for _, c := range []*Catalog{from, to} {
		for oid := range c.extensionMembershipMoved {
			if key, ok := c.diffKeyOf(oid); ok {
				moved[key] = true
			}
		}
	}
	if len(moved) == 0 {
		return skipFrom, skipTo
	}
	skipFrom = func(oid uint32) bool {
		if key, ok := from.diffKeyOf(oid); ok && moved[key] {
			if toOID, ok := to.objectByDiffKey(key); ok {
				return to.isExtensionMember(toOID)
			}
		}
		return from.isExtensionMember(oid)
	}
	return skipFrom, skipTo
}

// memberExtension returns the extension m belongs to, "" for one the catalog
// cannot name, and whether it belongs to one.
func (c *Catalog) memberExtension(m memberAddress) (string, bool) {
	if m.cast != nil {
		owner, ok := c.extensionCasts[*m.cast]
		return owner, ok
	}
	owner, ok := c.extensionMembers[m.oids[0]]
	return owner, ok
}

func errAlreadyExtensionMember(desc, owner string) error {
	if owner == "" {
		return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("%s is already a member of an extension", desc)}
	}
	return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("%s is already a member of extension %q", desc, owner)}
}

// typeMemberDesc names a type ADD takes along with the object it names.
func (c *Catalog) typeMemberDesc(oid uint32) string {
	if bt := c.typeByOID[oid]; bt != nil {
		return "type " + bt.TypeName
	}
	return fmt.Sprintf("type %d", oid)
}

// extensionMemberAddress finds the object ALTER EXTENSION ADD or DROP names,
// with get_object_address's errors, through the lookups the catalog's other
// statements on the same kind of object use. It returns an unseen member for
// a kind the catalog does not track, and for a built-in object of a kind it
// tracks only for users; and, on a catalog loaded from a snapshot, for a
// missing object of a kind a snapshot does not carry.
//
// pg: src/backend/catalog/objectaddress.c — get_object_address
func (c *Catalog) extensionMemberAddress(objtype nodes.ObjectType, object nodes.Node) (memberAddress, error) {
	var none memberAddress
	// notCarried keeps a refusal of a missing object of a kind a snapshot
	// does not hold from refusing the statement on a snapshot.
	notCarried := func(err error) (memberAddress, error) {
		if c.snapshot && missingObject(err) {
			return none, nil
		}
		return none, err
	}
	switch objtype {
	case nodes.OBJECT_TABLE, nodes.OBJECT_SEQUENCE, nodes.OBJECT_VIEW, nodes.OBJECT_MATVIEW, nodes.OBJECT_FOREIGN_TABLE:
		return c.extensionMemberRelation(objtype, object)

	case nodes.OBJECT_TYPE, nodes.OBJECT_DOMAIN:
		oid, name, err := c.commentTypeOID(object)
		if err != nil {
			if tn, ok := object.(*nodes.TypeName); ok && missingObject(err) {
				if schema, _ := typeNameParts(tn); schema == "information_schema" {
					return none, nil
				}
			}
			return none, err
		}
		bt := c.typeByOID[oid]
		if bt == nil {
			return none, nil
		}
		if objtype == nodes.OBJECT_DOMAIN && bt.Type != 'd' {
			return none, errWrongObjectType(name, "a domain")
		}
		m := memberAddress{desc: "type " + name, oids: []uint32{oid}}
		m.dependents = c.typeFamilyOIDs(bt)[1:]
		if bt.Elem != 0 && bt.Category == 'A' {
			m.dependentType = true
		}
		if bt.Type == 'c' && bt.RelID != 0 {
			if rel := c.relationByOID[bt.RelID]; rel != nil && rel.RelKind == 'c' {
				m.oids = append(m.oids, rel.OID)
			} else {
				m.dependentType = true
			}
		}
		return m, nil

	case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE, nodes.OBJECT_AGGREGATE:
		owa, ok := object.(*nodes.ObjectWithArgs)
		if !ok {
			return none, nil
		}
		bp, err := c.lookupFuncWithArgs(objtype, owa)
		if err != nil {
			if c.snapshotLacksAggregate(objtype, owa, err) {
				return none, nil
			}
			return none, err
		}
		return memberAddress{desc: "function " + bp.Name, oids: []uint32{bp.OID}}, nil

	case nodes.OBJECT_SCHEMA:
		name := stringVal(object)
		s := c.schemaByName[name]
		if s == nil {
			if name == "information_schema" || c.snapshotMayHoldSchema(name) {
				return none, nil
			}
			return none, errUndefinedSchema(name)
		}
		return memberAddress{desc: "schema " + name, oids: []uint32{s.OID}, schema: s.OID}, nil

	case nodes.OBJECT_ACCESS_METHOD:
		name := stringVal(object)
		am := c.accessMethodByName[name]
		if am == nil {
			return notCarried(errUndefinedObject("access method", name))
		}
		return memberAddress{desc: "access method " + name, oids: []uint32{am.OID}}, nil

	case nodes.OBJECT_FDW:
		name := stringVal(object)
		fdw := c.fdws[name]
		if fdw == nil {
			if c.allowImplicitForeignServer {
				return none, nil
			}
			return none, errUndefinedObject("foreign-data wrapper", name)
		}
		return memberAddress{desc: "foreign-data wrapper " + name, oids: []uint32{fdw.OID}}, nil

	case nodes.OBJECT_FOREIGN_SERVER:
		name := stringVal(object)
		srv := c.foreignServers[name]
		if srv == nil {
			if c.allowImplicitForeignServer {
				return none, nil
			}
			return none, errUndefinedObject("server", name)
		}
		return memberAddress{desc: "server " + name, oids: []uint32{srv.OID}}, nil

	case nodes.OBJECT_EVENT_TRIGGER:
		name := stringVal(object)
		evt := c.eventTriggerByName[name]
		if evt == nil {
			return notCarried(errUndefinedObject("event trigger", name))
		}
		return memberAddress{desc: "event trigger " + name, oids: []uint32{evt.OID}}, nil

	case nodes.OBJECT_COLLATION:
		list, ok := object.(*nodes.List)
		if !ok {
			return none, nil
		}
		_, oid, err := c.resolveCollationList(list)
		if err != nil {
			return notCarried(err)
		}
		if oid == 0 {
			return none, nil
		}
		return memberAddress{desc: "collation " + nameItemsString(list.Items), oids: []uint32{oid}}, nil

	case nodes.OBJECT_OPERATOR:
		owa, ok := object.(*nodes.ObjectWithArgs)
		if !ok {
			return none, nil
		}
		op, err := c.lookupOperWithArgs(owa)
		if err != nil {
			return notCarried(err)
		}
		return memberAddress{desc: "operator " + op.Name, oids: []uint32{op.OID}}, nil

	case nodes.OBJECT_OPCLASS, nodes.OBJECT_OPFAMILY:
		amName, schemaName, name := extractOpClassObject(object)
		am, err := c.lookupIndexAccessMethod(amName)
		if err != nil {
			return notCarried(err)
		}
		if schemaName != "" && c.schemaByName[schemaName] == nil {
			return none, errUndefinedSchema(schemaName)
		}
		var oid uint32
		kind := "operator class"
		if objtype == nodes.OBJECT_OPCLASS {
			opc, lookupErr := c.lookupOpClass(am, schemaName, name)
			if opc != nil {
				oid = opc.OID
			}
			err = lookupErr
		} else {
			kind = "operator family"
			fam, lookupErr := c.lookupOpFamily(am, schemaName, name)
			if fam != nil {
				oid = fam.OID
			}
			err = lookupErr
		}
		if err != nil {
			// The catalog holds no built-in operator class or family, but
			// knows the names of the built-in classes of a built-in method.
			// A method a user made has none built in.
			if missingObject(err) && am.OID < FirstNormalObjectId && (schemaName == "" || schemaName == "pg_catalog") {
				if objtype == nodes.OBJECT_OPCLASS && builtinOpClasses[[2]string{am.Name, name}] == nil {
					return notCarried(err)
				}
				return none, nil
			}
			return notCarried(err)
		}
		return memberAddress{desc: kind + " " + name + " for access method " + amName, oids: []uint32{oid}}, nil

	case nodes.OBJECT_CAST:
		list, ok := object.(*nodes.List)
		if !ok || len(list.Items) != 2 {
			return none, nil
		}
		source, sourceName, err := c.commentTypeOID(list.Items[0])
		if err != nil {
			return none, err
		}
		target, targetName, err := c.commentTypeOID(list.Items[1])
		if err != nil {
			return none, err
		}
		key := castKey{source: source, target: target}
		desc := fmt.Sprintf("cast from %s to %s", sourceName, targetName)
		if c.castIndex[key] == nil {
			return notCarried(&Error{Code: CodeUndefinedObject, Message: desc + " does not exist"})
		}
		return memberAddress{desc: desc, cast: &key}, nil

	case nodes.OBJECT_TRANSFORM:
		return none, c.checkTransformObject(object, false)

	case nodes.OBJECT_LANGUAGE:
		l, err := c.lookupLanguage(extractSimpleObjectName(object))
		if err != nil || l == nil {
			return none, err
		}
		return memberAddress{desc: "language " + l.Name, oids: []uint32{l.OID}}, nil
	case nodes.OBJECT_TSPARSER, nodes.OBJECT_TSTEMPLATE, nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSCONFIGURATION,
		nodes.OBJECT_CONVERSION:
		return c.nsObjectMember(objtype, object)
	}
	return none, nil
}

// extensionMemberRelation finds the relation ALTER EXTENSION names as a
// table, sequence, view, materialized view or foreign table: any relation
// of that name, a system catalog or view among them, which must then be of
// the kind named.
//
// pg: src/backend/catalog/objectaddress.c — get_relation_by_qualified_name
func (c *Catalog) extensionMemberRelation(objtype nodes.ObjectType, object nodes.Node) (memberAddress, error) {
	var none memberAddress
	list, ok := object.(*nodes.List)
	if !ok {
		return none, nil
	}
	schemaName, relName := qualifiedName(list)
	shown := nameItemsString(list.Items)
	if len(list.Items) == 3 {
		shown = nameItemsString(list.Items[1:])
	}
	schemaName = c.relationSchema(schemaName, relName)
	var oid uint32
	var kind byte
	var rel *Relation
	if sys := c.systemRelations().byName[[2]string{schemaName, relName}]; sys != nil {
		oid, kind = sys.OID, sys.RelKind
	} else {
		if schemaName == "" {
			return none, errUndefinedTable(shown)
		}
		s := c.schemaByName[schemaName]
		if s == nil {
			if schemaName == "information_schema" {
				return none, nil
			}
			return none, errUndefinedSchema(schemaName)
		}
		switch {
		case s.Relations[relName] != nil:
			rel = s.Relations[relName]
			oid, kind = rel.OID, rel.RelKind
		case s.Sequences[relName] != nil:
			oid, kind = s.Sequences[relName].OID, 'S'
		case s.Indexes[relName] != nil:
			oid, kind = s.Indexes[relName].OID, 'i'
		default:
			return none, errUndefinedTable(shown)
		}
	}
	var want string
	switch objtype {
	case nodes.OBJECT_TABLE:
		if kind != 'r' && kind != 'p' {
			want = "a table"
		}
	case nodes.OBJECT_SEQUENCE:
		if kind != 'S' {
			want = "a sequence"
		}
	case nodes.OBJECT_VIEW:
		if kind != 'v' {
			want = "a view"
		}
	case nodes.OBJECT_MATVIEW:
		if kind != 'm' {
			want = "a materialized view"
		}
	case nodes.OBJECT_FOREIGN_TABLE:
		if kind != 'f' {
			want = "a foreign table"
		}
	}
	if want != "" {
		return none, errWrongObjectType(relName, want)
	}
	m := memberAddress{desc: "relation " + shown, oids: []uint32{oid}}
	if rel != nil {
		for _, dep := range []uint32{rel.RowTypeOID, rel.ArrayOID} {
			if dep != 0 {
				m.dependents = append(m.dependents, dep)
			}
		}
	}
	return m, nil
}
