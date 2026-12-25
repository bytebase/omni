package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// AccessMethod represents a registered index/table access method.
//
// pg: src/backend/commands/amcmds.c — CreateAccessMethod
type AccessMethod struct {
	OID     uint32
	Name    string
	Type    byte   // 'i' = index, 't' = table
	Handler uint32 // handler function OID (informational only)
}

// OpFamily represents an operator family (groups related operator classes).
//
// pg: src/include/catalog/pg_opfamily.h
type OpFamily struct {
	OID       uint32
	Name      string
	AMOID     uint32
	Schema    uint32
	OwnerName string
	Operators map[string]bool
	// Members are the family's operators and support functions, those its
	// classes need and the loose ones.
	Members []OpFamilyMember
}

// OpClass represents an operator class for an access method.
//
// pg: src/include/catalog/pg_opclass.h
type OpClass struct {
	OID       uint32
	Name      string
	FamilyOID uint32
	AMOID     uint32
	TypeOID   uint32
	IsDefault bool
	Schema    uint32
	OwnerName string
	Operators map[string]bool
}

// opClassKey identifies a default operator class by (amOID, typeOID).
type opClassKey struct {
	amOID   uint32
	typeOID uint32
}

// CreateAccessMethod registers a new access method.
//
// pg: src/backend/commands/amcmds.c — CreateAccessMethod
func (c *Catalog) CreateAccessMethod(stmt *nodes.CreateAmStmt) error {
	// Duplicate check.
	if c.accessMethodByName[stmt.Amname] != nil {
		return errDuplicateObject("access method", stmt.Amname)
	}

	// Both index and table access-method handlers take one `internal` argument.
	// pg: src/backend/commands/amcmds.c — lookup_am_handler_func
	handlerOID, err := c.resolveAMHandlerOID(stmt.HandlerName, stmt.Amtype)
	if err != nil {
		return err
	}

	am := &AccessMethod{
		OID:     c.oidGen.Next(),
		Name:    stmt.Amname,
		Type:    stmt.Amtype,
		Handler: handlerOID,
	}
	c.accessMethods[am.OID] = am
	c.accessMethodByName[am.Name] = am
	if handlerOID != 0 {
		c.recordDependency('m', am.OID, 0, 'f', handlerOID, 0, DepNormal)
	}

	return nil
}

func (c *Catalog) resolveAMHandlerOID(handlerName *nodes.List, amType byte) (uint32, error) {
	if handlerName == nil {
		return 0, errUndefinedObject("handler function", "")
	}
	schemaName, funcName := qualifiedName(handlerName)
	want := []uint32{INTERNALOID}
	if funcName == "" {
		return 0, c.errUndefinedFunction("", want)
	}
	findInNamespace := func(nsOID uint32) *BuiltinProc {
		if ns := c.schemas[nsOID]; ns != nil {
			if bp := c.findExactProc(ns, funcName, want); bp != nil {
				return bp
			}
			if nsOID == PGCatalogNamespace {
				for _, p := range c.procByName[funcName] {
					if p.OID < FirstNormalObjectId && int(p.NArgs) == 1 && p.ArgTypes[0] == INTERNALOID {
						return p
					}
				}
			}
		}
		return nil
	}
	var bp *BuiltinProc
	if schemaName != "" {
		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return 0, err
		}
		bp = findInNamespace(schema.OID)
	} else {
		for _, nsOID := range c.routineSearchPathWithCatalog() {
			if found := findInNamespace(nsOID); found != nil {
				bp = found
				break
			}
		}
	}
	if bp == nil {
		return 0, c.errUndefinedFunction(funcName, want)
	}
	switch amType {
	case 't':
		if !c.mayReturn(bp, TABLEAMHANDLEROID) {
			return 0, &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("function %s must return type table_am_handler", funcName)}
		}
	case 'i':
		if !c.mayReturn(bp, INDEXAMHANDLEROID) {
			return 0, &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("function %s must return type index_am_handler", funcName)}
		}
	default:
		return 0, &Error{Code: CodeInternalError,
			Message: fmt.Sprintf("unrecognized access method type: %c", amType)}
	}
	return bp.OID, nil
}

func (c *Catalog) lookupIndexAccessMethod(name string) (*AccessMethod, error) {
	am := c.accessMethodByName[name]
	if am == nil {
		return nil, errUndefinedObject("access method", name)
	}
	if am.Type != 'i' {
		return nil, &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("access method %q is not of type INDEX", name)}
	}
	return am, nil
}

func (c *Catalog) lookupOpFamily(am *AccessMethod, schemaName, famName string) (*OpFamily, error) {
	if schemaName != "" {
		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return nil, err
		}
		for _, fam := range c.opFamilies {
			if fam.Schema == schema.OID && fam.AMOID == am.OID && fam.Name == famName {
				return fam, nil
			}
		}
		return nil, errUndefinedObject("operator family",
			fmt.Sprintf("%s for access method %s", famName, am.Name))
	}
	var best *OpFamily
	for _, nsOID := range c.searchPathWithCatalog() {
		for _, fam := range c.opFamilies {
			if fam.Schema == nsOID && fam.AMOID == am.OID && fam.Name == famName {
				if best == nil || fam.OID < best.OID {
					best = fam
				}
			}
		}
		if best != nil {
			return best, nil
		}
	}
	return nil, errUndefinedObject("operator family",
		fmt.Sprintf("%s for access method %s", famName, am.Name))
}

func (c *Catalog) lookupOpClass(am *AccessMethod, schemaName, className string) (*OpClass, error) {
	if schemaName != "" {
		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return nil, err
		}
		for _, opc := range c.opClasses {
			if opc.Schema == schema.OID && opc.AMOID == am.OID && opc.Name == className {
				return opc, nil
			}
		}
		return nil, errUndefinedObject("operator class",
			fmt.Sprintf("%s for access method %s", className, am.Name))
	}
	var best *OpClass
	for _, nsOID := range c.searchPathWithCatalog() {
		for _, opc := range c.opClasses {
			if opc.Schema == nsOID && opc.AMOID == am.OID && opc.Name == className {
				if best == nil || opc.OID < best.OID {
					best = opc
				}
			}
		}
		if best != nil {
			return best, nil
		}
	}
	return nil, errUndefinedObject("operator class",
		fmt.Sprintf("%s for access method %s", className, am.Name))
}

// CreateOpFamily registers a new operator family.
//
// pg: src/backend/commands/opclasscmds.c — CreateOpFamily
func (c *Catalog) CreateOpFamily(stmt *nodes.CreateOpFamilyStmt) error {
	am, err := c.lookupIndexAccessMethod(stmt.Amname)
	if err != nil {
		return err
	}

	schemaName, famName := qualifiedName(stmt.Opfamilyname)
	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}
	for _, existing := range c.opFamilies {
		if existing.Schema == schema.OID && existing.AMOID == am.OID && existing.Name == famName {
			return errDuplicateObject("operator family", famName)
		}
	}

	fam := &OpFamily{
		OID:       c.oidGen.Next(),
		Name:      famName,
		AMOID:     am.OID,
		Schema:    schema.OID,
		OwnerName: c.currentOwner(),
	}
	c.opFamilies[fam.OID] = fam
	c.recordDependency('Q', fam.OID, 0, 'm', am.OID, 0, DepNormal)

	return nil
}

// OpFamilyMember is an operator or support function of an operator family,
// a row of pg_amop or pg_amproc: what it holds at a strategy or support
// number for a pair of types.
//
// pg: src/include/catalog/pg_amop.h
// pg: src/include/catalog/pg_amproc.h
type OpFamilyMember struct {
	IsFunction  bool
	Number      int
	Left, Right uint32
	// Object is the operator, or the support function.
	Object uint32
	// Class is the operator class the member goes with, or zero for a
	// loose member of the family.
	Class uint32
	// Hard is set for a member that may not be dropped alone: one its
	// operator class needs or, for some support functions, its family.
	Hard bool
}

// indexAMRoutine is what an index access method's handler answers that
// CREATE OPERATOR CLASS, ALTER OPERATOR FAMILY, CLUSTER and the index
// build read.
//
// pg: src/include/access/amapi.h — IndexAmRoutine
type indexAMRoutine struct {
	strategies   int // amstrategies; zero lets an operator take any number
	support      int // amsupport
	optsProc     int // amoptsprocnum, zero where there is none
	canOrder     bool
	canOrderByOp bool
	canHash      bool
	canUnique    bool
	canMulticol  bool
	canInclude   bool
	canGetTuple  bool // amgettuple is set, which an exclusion constraint needs
	clusterable  bool
	storage      bool
	adjust       amAdjust
}

// amAdjust names an access method's amadjustmembers, which decides which
// members go with an operator class.
type amAdjust int

const (
	amAdjustNone amAdjust = iota
	amAdjustBtree
	amAdjustHash
	amAdjustGist
	amAdjustGin
	amAdjustSpgist
)

// The built-in index access methods' handlers.
//
// pg: src/include/catalog/pg_am.dat
var builtinAMHandlers = map[string]string{
	"btree": "bthandler", "hash": "hashhandler", "gist": "gisthandler",
	"gin": "ginhandler", "spgist": "spghandler", "brin": "brinhandler",
}

// The built-in access methods' OIDs, which some checks name.
//
// pg: src/include/catalog/pg_am.dat
const (
	btreeAMOID = 403
	hashAMOID  = 405
)

// btreeEqualStrategy is btree's equality strategy number.
//
// pg: src/include/access/stratnum.h — BTEqualStrategyNumber
const btreeEqualStrategy = 3

// The kinds of a CREATE OPERATOR CLASS item.
//
// pg: src/include/nodes/parsenodes.h — OPCLASS_ITEM_OPERATOR
const (
	opclassItemOperator    = 1
	opclassItemFunction    = 2
	opclassItemStorageType = 3
)

// indexAMRoutine returns what an index access method's handler answers,
// and false for an access method whose handler is not one of PostgreSQL's,
// which the catalog cannot ask.
//
// pg: src/backend/access/index/amapi.c — GetIndexAmRoutineByAmId
func (c *Catalog) indexAMRoutine(am *AccessMethod) (indexAMRoutine, bool) {
	handler := builtinAMHandlers[am.Name]
	if am.OID >= FirstNormalObjectId {
		p := c.procByOID[am.Handler]
		if p == nil || p.OID >= FirstNormalObjectId {
			return indexAMRoutine{}, false
		}
		handler = p.Name
	}
	r, ok := c.release.indexAMs[handler]
	return r, ok
}

// DefineOpClass creates an operator class, and its family when it names
// none and none of its name exists, with the operators and support
// functions it lists.
//
// pg: src/backend/commands/opclasscmds.c — DefineOpClass
func (c *Catalog) DefineOpClass(stmt *nodes.CreateOpClassStmt) error {
	schemaName, className := qualifiedName(stmt.Opclassname)
	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}
	am, err := c.lookupIndexAccessMethod(stmt.Amname)
	if err != nil {
		return err
	}
	routine, known := c.indexAMRoutine(am)
	typeOID, err := c.typenameTypeID(stmt.Datatype)
	if err != nil {
		return err
	}

	// The family: the one named, else the one of the class's name, which is
	// made when there is none. A family of pg_catalog's, or one a snapshot
	// does not hold, takes the class without its members being kept.
	var fam *OpFamily
	newFamily := false
	if stmt.Opfamilyname != nil {
		if fam, _, err = c.getOpFamily(am, stmt.Opfamilyname); err != nil && !(c.snapshot && missingObject(err)) {
			return err
		}
	} else {
		for _, f := range c.opFamilies {
			if f.Schema == schema.OID && f.AMOID == am.OID && f.Name == className {
				fam = f
				break
			}
		}
		if fam == nil {
			newFamily = true
			fam = &OpFamily{Name: className, AMOID: am.OID, Schema: schema.OID, OwnerName: c.currentOwner()}
		}
	}

	members, storage, err := c.opClassMembers(am, routine, known, typeOID, stmt.Items)
	if err != nil {
		return err
	}
	if storage != 0 {
		if storage == typeOID {
			storage = 0
		} else if known && !routine.storage {
			return errInvalidObjectDefinition(fmt.Sprintf(
				"storage type cannot be different from data type for access method \"%s\"", am.Name))
		}
	}

	for _, existing := range c.opClasses {
		if existing.Schema == schema.OID && existing.AMOID == am.OID && existing.Name == className {
			return errDuplicateObject("operator class", className)
		}
	}
	// No visibility applies: a default class of the type anywhere is one.
	if stmt.IsDefault {
		taken := c.opClassByKey[opClassKey{amOID: am.OID, typeOID: typeOID}] != nil
		if name := builtinDefaultOpClasses[[2]uint32{am.OID, typeOID}]; am.OID < FirstNormalObjectId && name != "" &&
			c.release.builtinOpClass(am.Name, name) {
			taken = true
		}
		if taken {
			return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf(
				"could not make operator class \"%s\" be default for type %s", className, nameListToString(stmt.Datatype.Names))}
		}
	}

	opc := &OpClass{
		OID:       c.oidGen.Next(),
		Name:      className,
		AMOID:     am.OID,
		TypeOID:   typeOID,
		IsDefault: stmt.IsDefault,
		Schema:    schema.OID,
		OwnerName: c.currentOwner(),
	}
	for i := range members {
		members[i].Class, members[i].Hard = opc.OID, true
	}
	if fam != nil {
		c.adjustMembers(routine, known, fam, opc, members)
		// pg_amop and pg_amproc hold one member at a number for two types.
		for _, m := range members {
			if fam.member(c, m.IsFunction, m.Number, m.Left, m.Right) != nil {
				index := "pg_amop_fam_strat_index"
				if m.IsFunction {
					index = "pg_amproc_fam_proc_index"
				}
				return &Error{Code: CodeUniqueViolation, Message: fmt.Sprintf(
					"duplicate key value violates unique constraint \"%s\"", index)}
			}
		}
	}

	if newFamily {
		fam.OID = c.oidGen.Next()
		c.opFamilies[fam.OID] = fam
		c.recordDependency('Q', fam.OID, 0, 'm', am.OID, 0, DepNormal)
	}
	if fam != nil {
		opc.FamilyOID = fam.OID
		c.addOpFamilyMembers(fam, members)
		// The class lists the operators bound to it; a loose one is the
		// family's alone, and goes with its operator.
		for _, m := range members {
			if op := c.operByOID[m.Object]; op != nil && !m.IsFunction && m.Class == opc.OID {
				if opc.Operators == nil {
					opc.Operators = make(map[string]bool)
				}
				opc.Operators[op.Name] = true
			}
		}
	}
	c.opClasses[opc.OID] = opc
	c.recordDependency('q', opc.OID, 0, 'm', am.OID, 0, DepNormal)
	if opc.FamilyOID != 0 {
		c.recordDependency('q', opc.OID, 0, 'Q', opc.FamilyOID, 0, DepNormal)
	}
	c.recordDependency('q', opc.OID, 0, 't', typeOID, 0, DepNormal)
	if opc.IsDefault {
		c.opClassByKey[opClassKey{amOID: am.OID, typeOID: typeOID}] = opc
	}
	return nil
}

// AlterOpFamily adds operators and support functions to an operator family,
// or drops them.
//
// pg: src/backend/commands/opclasscmds.c — AlterOpFamily
func (c *Catalog) AlterOpFamily(stmt *nodes.AlterOpFamilyStmt) error {
	am, err := c.lookupIndexAccessMethod(stmt.Amname)
	if err != nil {
		return err
	}
	routine, known := c.indexAMRoutine(am)
	fam, builtin, err := c.getOpFamily(am, stmt.Opfamilyname)
	if err != nil {
		// A snapshot holds no operator families.
		if c.snapshot && missingObject(err) {
			return nil
		}
		return err
	}
	if stmt.IsDrop {
		return c.alterOpFamilyDrop(stmt, am, routine, known, fam, builtin)
	}

	// pg: src/backend/commands/opclasscmds.c — AlterOpFamilyAdd
	members, _, err := c.opClassMembers(am, routine, known, 0, stmt.Items)
	if err != nil {
		return err
	}
	if fam == nil {
		return c.addBuiltinFamilyMembers(am, stmt.Opfamilyname, members)
	}
	c.adjustMembers(routine, known, fam, nil, members)
	for _, m := range members {
		if fam.member(c, m.IsFunction, m.Number, m.Left, m.Right) != nil {
			kind := "operator"
			if m.IsFunction {
				kind = "function"
			}
			return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf(
				"%s %d(%s,%s) already exists in operator family \"%s\"", kind, m.Number,
				c.formatType(m.Left, -1), c.formatType(m.Right, -1), nameListToString(stmt.Opfamilyname))}
		}
	}
	c.addOpFamilyMembers(fam, members)
	return nil
}

// alterOpFamilyDrop drops the operators and support functions an ALTER
// OPERATOR FAMILY ... DROP names by number and types.
//
// pg: src/backend/commands/opclasscmds.c — AlterOpFamilyDrop, dropOperators, dropProcedures
func (c *Catalog) alterOpFamilyDrop(stmt *nodes.AlterOpFamilyStmt, am *AccessMethod, routine indexAMRoutine,
	known bool, fam *OpFamily, builtin bool) error {
	var dropped []OpFamilyMember
	if stmt.Items != nil {
		for _, raw := range stmt.Items.Items {
			item, ok := raw.(*nodes.CreateOpClassItem)
			if !ok {
				continue
			}
			m := OpFamilyMember{IsFunction: item.Itemtype == opclassItemFunction, Number: item.Number}
			if err := c.checkMemberNumber(routine, known, m); err != nil {
				return err
			}
			var err error
			if m.Left, m.Right, err = c.processTypesSpec(item.ClassArgs); err != nil {
				return err
			}
			if err := c.addFamilyMember(&dropped, m); err != nil {
				return err
			}
		}
	}
	// Operators are dropped before support functions.
	slices.SortStableFunc(dropped, func(a, b OpFamilyMember) int {
		switch {
		case a.IsFunction == b.IsFunction:
			return 0
		case a.IsFunction:
			return 1
		}
		return -1
	})
	famName := nameListToString(stmt.Opfamilyname)
	_, builtinName := qualifiedName(stmt.Opfamilyname)
	builtinKey := builtinFamilyKey{am.OID, builtinName}
	for _, d := range dropped {
		kind := "operator"
		if d.IsFunction {
			kind = "function"
		}
		desc := fmt.Sprintf("%s %d (%s, %s) of operator family %s for access method %s", kind, d.Number,
			c.formatType(d.Left, -1), c.formatType(d.Right, -1), famName, am.Name)
		if builtin {
			if c.builtinFamilyMember(builtinKey, d) >= 0 || c.snapshot {
				// A member a statement added, or in a snapshot, which
				// holds none of a family's members, one the server's
				// statements may have added.
				continue
			}
			if c.builtinFamilyMemberGone(builtinKey, d) || d.Left >= FirstNormalObjectId || d.Right >= FirstNormalObjectId {
				// One a statement added whose operator or function went
				// with it, or of a user's type, which initdb made none of.
				return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("%s %d(%s,%s) does not exist in operator family \"%s\"",
					kind, d.Number, c.formatType(d.Left, -1), c.formatType(d.Right, -1), famName)}
			}
			// One of initdb's, which is pinned, or none: the catalog does
			// not hold the family's own members to tell.
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
				"cannot drop %s because it is required by the database system", desc)}
		}
		m := fam.member(c, d.IsFunction, d.Number, d.Left, d.Right)
		if m == nil {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("%s %d(%s,%s) does not exist in operator family \"%s\"",
				kind, d.Number, c.formatType(d.Left, -1), c.formatType(d.Right, -1), famName)}
		}
		if m.Hard {
			owner := fmt.Sprintf("operator family %s for access method %s", c.opFamilyDisplayName(fam), am.Name)
			if opc := c.opClasses[m.Class]; opc != nil {
				owner = fmt.Sprintf("operator class %s for access method %s", c.opClassDisplayName(opc), am.Name)
			}
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
				"cannot drop %s: %s because %s requires it", desc, c.memberObjectDescription(*m), owner)}
		}
	}
	for _, d := range dropped {
		if builtin {
			// The member stays, without its operator or function, so a
			// later DROP of it finds it gone.
			if i := c.builtinFamilyMember(builtinKey, d); i >= 0 {
				c.builtinFamilyMembers[builtinKey][i].Object = 0
			}
			continue
		}
		c.removeOpFamilyMember(fam, *fam.member(c, d.IsFunction, d.Number, d.Left, d.Right))
	}
	return nil
}

// builtinFamilyKey names an operator family of pg_catalog's.
type builtinFamilyKey struct {
	am   uint32
	name string
}

// addBuiltinFamilyMembers adds members to a family of pg_catalog's, as
// ALTER OPERATOR FAMILY ... ADD does. The catalog keeps only the members
// statements add, so one of initdb's added again is not refused.
//
// pg: src/backend/commands/opclasscmds.c — AlterOpFamilyAdd, storeOperators, storeProcedures
func (c *Catalog) addBuiltinFamilyMembers(am *AccessMethod, names *nodes.List, members []OpFamilyMember) error {
	_, name := qualifiedName(names)
	key := builtinFamilyKey{am.OID, name}
	for _, m := range members {
		if c.builtinFamilyMember(key, m) >= 0 {
			kind := "operator"
			if m.IsFunction {
				kind = "function"
			}
			return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf(
				"%s %d(%s,%s) already exists in operator family \"%s\"", kind, m.Number,
				c.formatType(m.Left, -1), c.formatType(m.Right, -1), nameListToString(names))}
		}
	}
	if c.builtinFamilyMembers == nil {
		c.builtinFamilyMembers = make(map[builtinFamilyKey][]OpFamilyMember)
	}
	c.builtinFamilyMembers[key] = append(c.builtinFamilyMembers[key], members...)
	return nil
}

// builtinFamilyMemberGone reports whether a member a statement added to a
// family of pg_catalog's with m's kind, number and types went with its
// operator or function, and no member of that kind, number and types
// remains.
func (c *Catalog) builtinFamilyMemberGone(key builtinFamilyKey, m OpFamilyMember) bool {
	if c.builtinFamilyMember(key, m) >= 0 {
		return false
	}
	return slices.ContainsFunc(c.builtinFamilyMembers[key], func(x OpFamilyMember) bool {
		return x.IsFunction == m.IsFunction && x.Number == m.Number && x.Left == m.Left && x.Right == m.Right
	})
}

// builtinFamilyMember returns the index of the member a statement added to
// a family of pg_catalog's with m's kind, number and types, or -1. A member
// whose operator or function is gone went with it.
//
// pg: src/backend/commands/opclasscmds.c — storeOperators (DEPENDENCY_AUTO on the member's operator or function)
func (c *Catalog) builtinFamilyMember(key builtinFamilyKey, m OpFamilyMember) int {
	for i, x := range c.builtinFamilyMembers[key] {
		if x.IsFunction != m.IsFunction || x.Number != m.Number || x.Left != m.Left || x.Right != m.Right {
			continue
		}
		if x.IsFunction && c.procByOID[x.Object] == nil || !x.IsFunction && c.operByOID[x.Object] == nil {
			continue
		}
		return i
	}
	return -1
}

// opClassMembers reads the operators, support functions and storage type a
// CREATE OPERATOR CLASS for type typeOID, or an ALTER OPERATOR FAMILY ...
// ADD (typeOID zero), lists, checked as PostgreSQL checks them. An access
// method the catalog cannot ask (known false) has its numbers and
// signatures taken as given. In a snapshot, which holds no user operators,
// a member whose operator or function is not found is left out.
//
// pg: src/backend/commands/opclasscmds.c — DefineOpClass, AlterOpFamilyAdd
func (c *Catalog) opClassMembers(am *AccessMethod, routine indexAMRoutine, known bool,
	typeOID uint32, items *nodes.List) ([]OpFamilyMember, uint32, error) {
	var members []OpFamilyMember
	var storage uint32
	if items == nil {
		return nil, 0, nil
	}
	skip := func(err error) bool { return c.snapshot && missingObject(err) }
	for _, raw := range items.Items {
		item, ok := raw.(*nodes.CreateOpClassItem)
		if !ok {
			continue
		}
		switch item.Itemtype {
		case opclassItemOperator:
			m := OpFamilyMember{Number: item.Number}
			if err := c.checkMemberNumber(routine, known, m); err != nil {
				return nil, 0, err
			}
			var op *BuiltinOperator
			var err error
			switch {
			case item.Name.Objargs != nil && len(item.Name.Objargs.Items) > 0:
				op, err = c.lookupOperWithArgs(item.Name)
			case typeOID == 0:
				err = &Error{Code: CodeSyntaxError, Message: "operator argument types must be specified in ALTER OPERATOR FAMILY"}
			default:
				// An operator named without types takes the class's type twice.
				if op = c.opernameGetOprid(item.Name.Objname, typeOID, typeOID); op == nil {
					err = &Error{Code: CodeUndefinedFunction, Message: "operator does not exist: " +
						c.opSignatureString(item.Name.Objname, typeOID, typeOID)}
				}
			}
			if err != nil {
				if skip(err) {
					continue
				}
				return nil, 0, err
			}
			ordering := item.OrderFamily != nil
			if ordering {
				if _, _, err := c.getOpFamily(c.accessMethods[btreeAMOID], item.OrderFamily); err != nil && !skip(err) {
					return nil, 0, err
				}
			}
			// pg: src/backend/commands/opclasscmds.c — assignOperTypes
			switch {
			case op.Kind != 'b':
				return nil, 0, errInvalidObjectDefinition("index operators must be binary")
			case ordering && known && !routine.canOrderByOp:
				return nil, 0, errInvalidObjectDefinition(fmt.Sprintf(
					"access method \"%s\" does not support ordering operators", am.Name))
			case !ordering && !c.operatorMayReturn(op, BOOLOID):
				return nil, 0, errInvalidObjectDefinition("index search operators must return boolean")
			}
			m.Object, m.Left, m.Right = op.OID, op.Left, op.Right
			if err := c.addFamilyMember(&members, m); err != nil {
				return nil, 0, err
			}
		case opclassItemFunction:
			m := OpFamilyMember{IsFunction: true, Number: item.Number}
			if err := c.checkMemberNumber(routine, known, m); err != nil {
				return nil, 0, err
			}
			proc, err := c.lookupFuncWithArgs(nodes.OBJECT_FUNCTION, item.Name)
			if err != nil {
				if skip(err) {
					continue
				}
				return nil, 0, err
			}
			m.Object = proc.OID
			if item.ClassArgs != nil {
				if m.Left, m.Right, err = c.processTypesSpec(item.ClassArgs); err != nil {
					return nil, 0, err
				}
			}
			if err := c.assignProcTypes(&m, am, routine, known, typeOID, proc); err != nil {
				return nil, 0, err
			}
			if err := c.addFamilyMember(&members, m); err != nil {
				return nil, 0, err
			}
		case opclassItemStorageType:
			if typeOID == 0 {
				return nil, 0, &Error{Code: CodeSyntaxError, Message: "STORAGE cannot be specified in ALTER OPERATOR FAMILY"}
			}
			if storage != 0 {
				return nil, 0, errInvalidObjectDefinition("storage type specified more than once")
			}
			var err error
			if storage, err = c.typenameTypeID(item.Storedtype); err != nil {
				return nil, 0, err
			}
		}
	}
	return members, storage, nil
}

// checkMemberNumber checks an operator's strategy number, or a support
// function's number, against the access method's.
//
// pg: src/backend/commands/opclasscmds.c — DefineOpClass
func (c *Catalog) checkMemberNumber(routine indexAMRoutine, known bool, m OpFamilyMember) error {
	if !known {
		return nil
	}
	kind, most := "operator", routine.strategies
	if most <= 0 {
		most = 32767 // SHRT_MAX: a number need only fit pg_amop's int2
	}
	if m.IsFunction {
		kind, most = "function", routine.support
	}
	if m.Number <= 0 || m.Number > most {
		return errInvalidObjectDefinition(fmt.Sprintf("invalid %s number %d, must be between 1 and %d", kind, m.Number, most))
	}
	return nil
}

// processTypesSpec reads the one or two types a member is given for, the
// second the first when there is one.
//
// pg: src/backend/commands/opclasscmds.c — processTypesSpec
func (c *Catalog) processTypesSpec(args *nodes.List) (left, right uint32, err error) {
	if args == nil || len(args.Items) == 0 {
		return 0, 0, nil
	}
	tn, _ := args.Items[0].(*nodes.TypeName)
	if left, err = c.typenameTypeID(tn); err != nil {
		return 0, 0, err
	}
	right = left
	if len(args.Items) > 1 {
		tn, _ := args.Items[1].(*nodes.TypeName)
		if right, err = c.typenameTypeID(tn); err != nil {
			return 0, 0, err
		}
	}
	if len(args.Items) > 2 {
		return 0, 0, &Error{Code: CodeSyntaxError, Message: "one or two argument types must be specified"}
	}
	return left, right, nil
}

// assignProcTypes checks a support function's signature where the access
// method fixes it, and settles the types the function is registered for:
// those given, else those its arguments imply, else the class's type.
//
// pg: src/backend/commands/opclasscmds.c — assignProcTypes
func (c *Catalog) assignProcTypes(m *OpFamilyMember, am *AccessMethod, routine indexAMRoutine,
	known bool, typeOID uint32, proc *BuiltinProc) error {
	ordering, hashing, word := routine.canOrder, routine.canHash, "ordering"
	if !c.release.amPropertySupportChecks {
		ordering, hashing, word = am.OID == btreeAMOID, am.OID == hashAMOID, "btree"
	}
	if !known {
		ordering, hashing = false, false
	}
	arg := func(i int) uint32 {
		if i < len(proc.ArgTypes) {
			return proc.ArgTypes[i]
		}
		return 0
	}
	fail := func(format string, a ...any) error { return errInvalidObjectDefinition(fmt.Sprintf(format, a...)) }
	switch {
	case known && routine.optsProc != 0 && m.Number == routine.optsProc:
		if typeOID != 0 {
			if m.Left != 0 && m.Left != typeOID || m.Right != 0 && m.Right != typeOID {
				return fail("associated data types for operator class options parsing functions must match opclass input type")
			}
		} else if m.Left != m.Right {
			return fail("left and right associated data types for operator class options parsing functions must match")
		}
		if !c.mayReturn(proc, VOIDOID) || proc.NArgs != 1 || arg(0) != INTERNALOID {
			return fail("invalid operator class options parsing function")
		}
	case ordering:
		switch m.Number {
		case 1: // BTORDER_PROC
			if proc.NArgs != 2 {
				return fail("%s comparison functions must have two arguments", word)
			}
			if !c.mayReturn(proc, INT4OID) {
				return fail("%s comparison functions must return integer", word)
			}
			m.Left, m.Right = cmp.Or(m.Left, arg(0)), cmp.Or(m.Right, arg(1))
		case 2: // BTSORTSUPPORT_PROC
			if proc.NArgs != 1 || arg(0) != INTERNALOID {
				return fail("%s sort support functions must accept type \"internal\"", word)
			}
			if !c.mayReturn(proc, VOIDOID) {
				return fail("%s sort support functions must return void", word)
			}
		case 3: // BTINRANGE_PROC: the test value's type and the offset's
			if proc.NArgs != 5 {
				return fail("%s in_range functions must have five arguments", word)
			}
			if !c.mayReturn(proc, BOOLOID) {
				return fail("%s in_range functions must return boolean", word)
			}
			m.Left, m.Right = cmp.Or(m.Left, arg(0)), cmp.Or(m.Right, arg(2))
		case 4: // BTEQUALIMAGE_PROC
			if proc.NArgs != 1 {
				return fail("%s equal image functions must have one argument", word)
			}
			if !c.mayReturn(proc, BOOLOID) {
				return fail("%s equal image functions must return boolean", word)
			}
			if m.Left != m.Right {
				return fail("%s equal image functions must not be cross-type", word)
			}
		case 6: // BTSKIPSUPPORT_PROC
			if proc.NArgs != 1 || arg(0) != INTERNALOID {
				return fail("btree skip support functions must accept type \"internal\"")
			}
			if !c.mayReturn(proc, VOIDOID) {
				return fail("btree skip support functions must return void")
			}
			if m.Left != m.Right {
				return fail("btree skip support functions must not be cross-type")
			}
		}
	case hashing:
		switch m.Number {
		case 1: // HASHSTANDARD_PROC
			if proc.NArgs != 1 {
				return fail("hash function 1 must have one argument")
			}
			if !c.mayReturn(proc, INT4OID) {
				return fail("hash function 1 must return integer")
			}
		case 2: // HASHEXTENDED_PROC
			if proc.NArgs != 2 {
				return fail("hash function 2 must have two arguments")
			}
			if !c.mayReturn(proc, INT8OID) {
				return fail("hash function 2 must return bigint")
			}
		}
		m.Left, m.Right = cmp.Or(m.Left, arg(0)), cmp.Or(m.Right, arg(0))
	}
	m.Left, m.Right = cmp.Or(m.Left, typeOID), cmp.Or(m.Right, typeOID)
	if m.Left == 0 || m.Right == 0 {
		return fail("associated data types must be specified for index support function")
	}
	return nil
}

// addFamilyMember adds a member to those a statement lists, which may
// hold one at a number for two types.
//
// pg: src/backend/commands/opclasscmds.c — addFamilyMember
func (c *Catalog) addFamilyMember(list *[]OpFamilyMember, m OpFamilyMember) error {
	for _, old := range *list {
		if old.IsFunction == m.IsFunction && old.Number == m.Number && old.Left == m.Left && old.Right == m.Right {
			kind := "operator"
			if m.IsFunction {
				kind = "function"
			}
			return errInvalidObjectDefinition(fmt.Sprintf("%s number %d for (%s,%s) appears more than once",
				kind, m.Number, c.formatType(m.Left, -1), c.formatType(m.Right, -1)))
		}
	}
	*list = append(*list, m)
	return nil
}

// adjustMembers decides, as the access method's amadjustmembers does from
// 14, which members go with an operator class and may not be dropped alone.
// The members of a CREATE OPERATOR CLASS come with opc set and go with it,
// those of an ALTER OPERATOR FAMILY ... ADD (opc nil) are loose; btree and
// hash bind a member of one type to the family's class of that type and
// loosen one of two types and an optional support function, and gist, gin
// and spgist loosen operators and optional support functions and hold the
// rest to the class or family.
//
// pg: src/backend/access/nbtree/nbtvalidate.c — btadjustmembers
// pg: src/backend/access/hash/hashvalidate.c — hashadjustmembers
// pg: src/backend/access/gist/gistvalidate.c — gistadjustmembers
// pg: src/backend/access/gin/ginvalidate.c — ginadjustmembers
// pg: src/backend/access/spgist/spgvalidate.c — spgadjustmembers
func (c *Catalog) adjustMembers(routine indexAMRoutine, known bool, fam *OpFamily, opc *OpClass, members []OpFamilyMember) {
	if !known || routine.adjust == amAdjustNone {
		return
	}
	loosen := func(m *OpFamilyMember) { m.Class, m.Hard = 0, false }
	switch routine.adjust {
	case amAdjustBtree, amAdjustHash:
		amOID := uint32(btreeAMOID)
		if routine.adjust == amAdjustHash {
			amOID = hashAMOID
		}
		// The class of the type last asked for, starting with the new one.
		var classType, class uint32
		if opc != nil {
			classType, class = opc.TypeOID, opc.OID
		}
		// Operators come before support functions.
		for _, wantFunction := range []bool{false, true} {
			for i := range members {
				m := &members[i]
				if m.IsFunction != wantFunction {
					continue
				}
				if m.IsFunction && m.Number != 1 || m.Left != m.Right {
					loosen(m)
					continue
				}
				if m.Left != classType {
					classType, class = m.Left, c.opClassForFamilyType(amOID, fam, m.Left, opc)
				}
				if class != 0 {
					m.Class, m.Hard = class, true
				} else {
					loosen(m)
				}
			}
		}
	default:
		required := map[amAdjust][]int{
			amAdjustGist:   {1, 2, 5, 6, 7}, // consistent, union, penalty, picksplit, equal
			amAdjustGin:    {2, 3},          // extractValue, extractQuery
			amAdjustSpgist: {1, 2, 3, 4, 5}, // config, choose, picksplit, inner and leaf consistent
		}[routine.adjust]
		for i := range members {
			m := &members[i]
			if m.IsFunction && slices.Contains(required, m.Number) {
				m.Hard = true
			} else {
				loosen(m)
			}
		}
	}
}

// opClassForFamilyType finds the operator class of an access method in a
// family for a type: the one being made (pending) or one that exists.
//
// pg: src/backend/utils/cache/lsyscache.c — opclass_for_family_datatype
func (c *Catalog) opClassForFamilyType(amOID uint32, fam *OpFamily, typeOID uint32, pending *OpClass) uint32 {
	if pending != nil && pending.AMOID == amOID && pending.TypeOID == typeOID {
		return pending.OID
	}
	var found uint32
	for _, opc := range c.opClasses {
		if opc.AMOID == amOID && opc.FamilyOID == fam.OID && opc.TypeOID == typeOID && (found == 0 || opc.OID < found) {
			found = opc.OID
		}
	}
	return found
}

// member finds a family's member of a kind at a number for two types. A
// member whose operator or function is gone went with it.
func (f *OpFamily) member(c *Catalog, isFunction bool, number int, left, right uint32) *OpFamilyMember {
	for i := range f.Members {
		m := &f.Members[i]
		if m.IsFunction != isFunction || m.Number != number || m.Left != left || m.Right != right {
			continue
		}
		if isFunction && c.procByOID[m.Object] == nil || !isFunction && c.operByOID[m.Object] == nil {
			continue
		}
		return m
	}
	return nil
}

// addOpFamilyMembers adds members to a family and records what they depend
// on: a member its class or family needs depends normally on its operator
// or function, so that dropping one needs CASCADE and then drops the class
// or family, and a loose operator depends automatically from the family, so
// that dropping it drops the member alone.
//
// pg: src/backend/commands/opclasscmds.c — storeOperators, storeProcedures
func (c *Catalog) addOpFamilyMembers(fam *OpFamily, members []OpFamilyMember) {
	for _, m := range members {
		fam.Members = append(fam.Members, m)
		refType := byte('f')
		if !m.IsFunction {
			refType = 'O'
			if op := c.operByOID[m.Object]; op != nil {
				if fam.Operators == nil {
					fam.Operators = make(map[string]bool)
				}
				fam.Operators[op.Name] = true
			}
		}
		if m.Object < FirstNormalObjectId {
			continue
		}
		ownerType, ownerOID := c.memberOwner(fam, m)
		switch {
		case m.Hard:
			c.recordDependency(ownerType, ownerOID, 0, refType, m.Object, 0, DepNormal)
		case !m.IsFunction:
			c.recordDependency('Q', fam.OID, 0, 'O', m.Object, 0, DepAuto)
		}
	}
}

// memberOwner names what a member belongs to: its class, or its family.
func (c *Catalog) memberOwner(fam *OpFamily, m OpFamilyMember) (byte, uint32) {
	if m.Class != 0 {
		return 'q', m.Class
	}
	return 'Q', fam.OID
}

// removeOpFamilyMember drops a member from its family, with what it
// depends on.
func (c *Catalog) removeOpFamilyMember(fam *OpFamily, m OpFamilyMember) {
	fam.Members = slices.DeleteFunc(fam.Members, func(x OpFamilyMember) bool { return x == m })
	refType := byte('f')
	if !m.IsFunction {
		refType = 'O'
	}
	// The dependency goes with the last member that holds the object.
	ownerType, ownerOID := c.memberOwner(fam, m)
	if !slices.ContainsFunc(fam.Members, func(x OpFamilyMember) bool {
		if x.IsFunction != m.IsFunction || x.Object != m.Object || x.Hard != m.Hard {
			return false
		}
		t, o := c.memberOwner(fam, x)
		return t == ownerType && o == ownerOID
	}) {
		switch {
		case m.Hard:
			c.removeDep(ownerType, ownerOID, refType, m.Object)
		case !m.IsFunction:
			c.removeDep('Q', fam.OID, 'O', m.Object)
		}
	}
	if !m.IsFunction {
		c.forgetOpFamilyOperatorName(fam, m.Object)
	}
}

// forgetOpFamilyOperatorName drops an operator's name from those a family
// lists when no member left holds an operator of that name.
func (c *Catalog) forgetOpFamilyOperatorName(fam *OpFamily, opOID uint32) {
	op := c.operByOID[opOID]
	if op == nil {
		return
	}
	if !slices.ContainsFunc(fam.Members, func(x OpFamilyMember) bool {
		other := c.operByOID[x.Object]
		return !x.IsFunction && other != nil && other.Name == op.Name
	}) {
		delete(fam.Operators, op.Name)
	}
}

// getOpFamily finds the operator family of an access method a qualified
// name gives, in its schema or on the search path. builtin is set for one
// of pg_catalog's, whose members the catalog does not hold, and fam is nil
// then.
//
// pg: src/backend/commands/opclasscmds.c — get_opfamily_oid, OpFamilyCacheLookup
func (c *Catalog) getOpFamily(am *AccessMethod, names *nodes.List) (fam *OpFamily, builtin bool, err error) {
	schemaName, name := qualifiedName(names)
	path := c.routineSearchPathWithCatalog()
	if schemaName != "" {
		s, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return nil, false, err
		}
		path = []uint32{s.OID}
	}
	for _, nsOID := range path {
		for _, f := range c.opFamilies {
			if f.Schema == nsOID && f.AMOID == am.OID && f.Name == name && (fam == nil || f.OID < fam.OID) {
				fam = f
			}
		}
		if fam != nil {
			return fam, false, nil
		}
		if nsOID == PGCatalogNamespace && am.OID < FirstNormalObjectId && c.release.builtinOpFamily(am.Name, name) {
			return nil, true, nil
		}
	}
	return nil, false, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf(
		"operator family \"%s\" does not exist for access method \"%s\"", nameListToString(names), am.Name)}
}

// memberObjectDescription names a member's operator or function with its
// argument types, as format_operator and format_procedure do.
//
// pg: src/backend/catalog/objectaddress.c — getObjectDescription (OCLASS_AMOP, OCLASS_AMPROC)
func (c *Catalog) memberObjectDescription(m OpFamilyMember) string {
	var name string
	var args []string
	if m.IsFunction {
		p := c.procByOID[m.Object]
		name = c.qualifiedIfHidden(c.procNamespace(p.OID), p.Name)
		for _, t := range p.ArgTypes {
			args = append(args, c.formatType(t, -1))
		}
	} else {
		op := c.operByOID[m.Object]
		name = c.qualifiedIfHidden(c.operatorNamespace(op), op.Name)
		for _, t := range []uint32{op.Left, op.Right} {
			if t != 0 {
				args = append(args, c.formatType(t, -1))
			} else {
				args = append(args, "NONE")
			}
		}
	}
	return name + "(" + strings.Join(args, ",") + ")"
}

// getOpClass finds the operator class of an access method a qualified name
// gives, in its schema or on the search path. builtin is set for one of
// pg_catalog's, which the catalog does not hold, and opc is nil then.
//
// pg: src/backend/commands/opclasscmds.c — get_opclass_oid, OpClassCacheLookup
func (c *Catalog) getOpClass(am *AccessMethod, names *nodes.List) (opc *OpClass, builtin bool, err error) {
	schemaName, name := qualifiedName(names)
	path := c.routineSearchPathWithCatalog()
	if schemaName != "" {
		s, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return nil, false, err
		}
		path = []uint32{s.OID}
	}
	for _, nsOID := range path {
		for _, o := range c.opClasses {
			if o.Schema == nsOID && o.AMOID == am.OID && o.Name == name && (opc == nil || o.OID < opc.OID) {
				opc = o
			}
		}
		if opc != nil {
			return opc, false, nil
		}
		if nsOID == PGCatalogNamespace && am.OID < FirstNormalObjectId && c.release.builtinOpClass(am.Name, name) {
			return nil, true, nil
		}
	}
	return nil, false, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf(
		"operator class \"%s\" does not exist for access method \"%s\"", nameListToString(names), am.Name)}
}

// opClassObjectNames splits the [access method, name...] list that DROP
// OPERATOR CLASS and OPERATOR FAMILY carry into the access method and the
// qualified name.
func opClassObjectNames(obj nodes.Node) (amName string, names *nodes.List) {
	list, ok := obj.(*nodes.List)
	if !ok || len(list.Items) < 2 {
		return "", &nodes.List{}
	}
	return stringVal(list.Items[0]), &nodes.List{Items: list.Items[1:]}
}

// opFamilyDisplayName names a family as an object description does:
// qualified unless its schema is pg_catalog or on the search path.
//
// pg: src/backend/catalog/objectaddress.c — getOpFamilyDescription
func (c *Catalog) opFamilyDisplayName(fam *OpFamily) string {
	return c.qualifiedIfHidden(fam.Schema, fam.Name)
}

// opClassDisplayName names a class as an object description does.
//
// pg: src/backend/catalog/objectaddress.c — getObjectDescription (OCLASS_OPCLASS)
func (c *Catalog) opClassDisplayName(opc *OpClass) string {
	return c.qualifiedIfHidden(opc.Schema, opc.Name)
}

// qualifiedIfHidden writes a name with its schema unless the schema is on
// the search path.
func (c *Catalog) qualifiedIfHidden(nsOID uint32, name string) string {
	if slices.Contains(c.routineSearchPathWithCatalog(), nsOID) {
		return name
	}
	if s := c.schemas[nsOID]; s != nil {
		return s.Name + "." + name
	}
	return name
}

// LookupAccessMethod returns the access method with the given name, or nil.
func (c *Catalog) LookupAccessMethod(name string) *AccessMethod {
	return c.accessMethodByName[name]
}

// extractOpClassObject reads the [amName, name] or [amName, schema, name] list
// that ALTER/RENAME/DROP OPERATOR CLASS and OPERATOR FAMILY carry.
func extractOpClassObject(obj nodes.Node) (amName, schemaName, name string) {
	list, ok := obj.(*nodes.List)
	if !ok || len(list.Items) < 2 {
		return "", "", ""
	}
	amName = stringVal(list.Items[0])
	switch len(list.Items) {
	case 2:
		return amName, "", stringVal(list.Items[1])
	case 3:
		return amName, stringVal(list.Items[1]), stringVal(list.Items[2])
	default:
		return amName, stringVal(list.Items[len(list.Items)-2]), stringVal(list.Items[len(list.Items)-1])
	}
}

// The OWNER TO, RENAME and SET SCHEMA of an operator class or family below
// take a missing one, or a missing access method, on a snapshot as one the
// snapshot does not hold (snapshot_scope.go) and change nothing. The new
// owner is checked all the same, and so is a new name in the schema a name
// gives, and in the schema SET SCHEMA moves it to; named without one, the
// class is in whichever schema of the search path holds it.
// pg: src/backend/commands/alter.c — ExecAlterOwnerStmt, AlterObjectRename_internal

func (c *Catalog) alterOpClassOwner(stmt *nodes.AlterOwnerStmt) error {
	amName, schemaName, className := extractOpClassObject(stmt.Object)
	am, err := c.lookupIndexAccessMethod(amName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			return c.checkNewOwner(stmt)
		}
		return err
	}
	opc, err := c.lookupOpClass(am, schemaName, className)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			return c.checkNewOwner(stmt)
		}
		return err
	}
	if stmt.Newowner == nil {
		return nil
	}
	owner := c.ownerRoleName(stmt.Newowner)
	if err := c.checkRole(owner); err != nil {
		return err
	}
	opc.OwnerName = owner
	return nil
}

func (c *Catalog) alterOpFamilyOwner(stmt *nodes.AlterOwnerStmt) error {
	amName, schemaName, famName := extractOpClassObject(stmt.Object)
	am, err := c.lookupIndexAccessMethod(amName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			return c.checkNewOwner(stmt)
		}
		return err
	}
	fam, err := c.lookupOpFamily(am, schemaName, famName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			return c.checkNewOwner(stmt)
		}
		return err
	}
	if stmt.Newowner == nil {
		return nil
	}
	owner := c.ownerRoleName(stmt.Newowner)
	if err := c.checkRole(owner); err != nil {
		return err
	}
	fam.OwnerName = owner
	return nil
}

func (c *Catalog) renameOpClass(stmt *nodes.RenameStmt) error {
	amName, schemaName, className := extractOpClassObject(stmt.Object)
	am, err := c.lookupIndexAccessMethod(amName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			return nil
		}
		return err
	}
	opc, err := c.lookupOpClass(am, schemaName, className)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			if s := c.schemaByName[schemaName]; s != nil {
				for _, other := range c.opClasses {
					if other.Schema == s.OID && other.AMOID == am.OID && other.Name == stmt.Newname {
						return errDuplicateObject("operator class", stmt.Newname)
					}
				}
			}
			return nil
		}
		return err
	}
	for _, other := range c.opClasses {
		if other.Schema == opc.Schema && other.AMOID == opc.AMOID && other.Name == stmt.Newname {
			return errDuplicateObject("operator class", stmt.Newname)
		}
	}
	opc.Name = stmt.Newname
	opcSchema := ""
	if s := c.schemas[opc.Schema]; s != nil {
		opcSchema = s.Name
	}
	c.updateRangeOpclassRefs(opc.OID, opcSchema, opc.Name, false)
	return nil
}

func (c *Catalog) renameOpFamily(stmt *nodes.RenameStmt) error {
	amName, schemaName, famName := extractOpClassObject(stmt.Object)
	am, err := c.lookupIndexAccessMethod(amName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			return nil
		}
		return err
	}
	fam, err := c.lookupOpFamily(am, schemaName, famName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			if s := c.schemaByName[schemaName]; s != nil {
				for _, other := range c.opFamilies {
					if other.Schema == s.OID && other.AMOID == am.OID && other.Name == stmt.Newname {
						return errDuplicateObject("operator family", stmt.Newname)
					}
				}
			}
			return nil
		}
		return err
	}
	for _, other := range c.opFamilies {
		if other.Schema == fam.Schema && other.AMOID == fam.AMOID && other.Name == stmt.Newname {
			return errDuplicateObject("operator family", stmt.Newname)
		}
	}
	fam.Name = stmt.Newname
	return nil
}

func (c *Catalog) alterOpClassNamespace(stmt *nodes.AlterObjectSchemaStmt, newSchema *Schema) error {
	amName, schemaName, className := extractOpClassObject(stmt.Object)
	am, err := c.lookupIndexAccessMethod(amName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			return c.checkSetNamespace(nil, newSchema)
		}
		return err
	}
	opc, err := c.lookupOpClass(am, schemaName, className)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			if err := c.checkSetNamespace(nil, newSchema); err != nil {
				return err
			}
			for _, other := range c.opClasses {
				if other.Schema == newSchema.OID && other.AMOID == am.OID && other.Name == className {
					return errDuplicateObject("operator class", className)
				}
			}
			return nil
		}
		return err
	}
	if opc.Schema == newSchema.OID {
		return nil
	}
	// pg: src/backend/commands/alter.c — AlterObjectNamespace_internal
	if err := c.checkSetNamespace(c.schemas[opc.Schema], newSchema); err != nil {
		return err
	}
	for _, other := range c.opClasses {
		if other.OID != opc.OID && other.Schema == newSchema.OID && other.AMOID == opc.AMOID && other.Name == opc.Name {
			return errDuplicateObject("operator class", opc.Name)
		}
	}
	opc.Schema = newSchema.OID
	c.updateRangeOpclassRefs(opc.OID, newSchema.Name, opc.Name, true)
	return nil
}

func (c *Catalog) alterOpFamilyNamespace(stmt *nodes.AlterObjectSchemaStmt, newSchema *Schema) error {
	amName, schemaName, famName := extractOpClassObject(stmt.Object)
	am, err := c.lookupIndexAccessMethod(amName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			return c.checkSetNamespace(nil, newSchema)
		}
		return err
	}
	fam, err := c.lookupOpFamily(am, schemaName, famName)
	if err != nil {
		if c.snapshotLacks(err, schemaName) {
			if err := c.checkSetNamespace(nil, newSchema); err != nil {
				return err
			}
			for _, other := range c.opFamilies {
				if other.Schema == newSchema.OID && other.AMOID == am.OID && other.Name == famName {
					return errDuplicateObject("operator family", famName)
				}
			}
			return nil
		}
		return err
	}
	if fam.Schema == newSchema.OID {
		return nil
	}
	// pg: src/backend/commands/alter.c — AlterObjectNamespace_internal
	if err := c.checkSetNamespace(c.schemas[fam.Schema], newSchema); err != nil {
		return err
	}
	for _, other := range c.opFamilies {
		if other.OID != fam.OID && other.Schema == newSchema.OID && other.AMOID == fam.AMOID && other.Name == fam.Name {
			return errDuplicateObject("operator family", fam.Name)
		}
	}
	fam.Schema = newSchema.OID
	return nil
}

// removeOpClass unregisters an operator class and clears its dependency and
// comment rows.
func (c *Catalog) removeOpClass(oid uint32) {
	if opc := c.opClasses[oid]; opc != nil {
		// The members the class needs go with it.
		if fam := c.opFamilies[opc.FamilyOID]; fam != nil {
			var gone []OpFamilyMember
			fam.Members = slices.DeleteFunc(fam.Members, func(m OpFamilyMember) bool {
				if m.Class == oid {
					gone = append(gone, m)
				}
				return m.Class == oid
			})
			for _, m := range gone {
				if !m.IsFunction {
					c.forgetOpFamilyOperatorName(fam, m.Object)
				}
			}
		}
		if opc.IsDefault {
			key := opClassKey{amOID: opc.AMOID, typeOID: opc.TypeOID}
			if c.opClassByKey[key] == opc {
				delete(c.opClassByKey, key)
			}
		}
		delete(c.opClasses, oid)
	}
	delete(c.extensionMembers, oid)
	c.removeComments('q', oid)
	c.removeDepsOf('q', oid)
	c.removeDepsOn('q', oid)
	c.removeDepsOn('o', oid)
}

// cascadeDropOpClass removes an operator class after dropping all objects
// (such as indexes and their backing constraints) that depend on it.
func (c *Catalog) cascadeDropOpClass(oid uint32) {
	for _, dep := range c.findNormalDependents('o', oid) {
		c.dropDependentObject(dep.ObjType, dep.ObjOID)
	}
	for _, dep := range c.findNormalDependents('q', oid) {
		c.dropDependentObject(dep.ObjType, dep.ObjOID)
	}
	c.removeOpClass(oid)
}

// removeOpFamily unregisters an operator family and clears its dependency and
// comment rows.
func (c *Catalog) removeOpFamily(oid uint32) {
	delete(c.opFamilies, oid)
	delete(c.extensionMembers, oid)
	c.removeComments('Q', oid)
	c.removeDepsOf('Q', oid)
	c.removeDepsOn('Q', oid)
}

// cascadeDropOpFamily removes an operator family after cascading through all
// operator classes (and their indexes) that belong to it.
func (c *Catalog) cascadeDropOpFamily(oid uint32) {
	deps := c.findNormalDependents('Q', oid)
	sort.Slice(deps, func(i, j int) bool { return deps[i].ObjOID < deps[j].ObjOID })
	for _, dep := range deps {
		if dep.ObjType == 'q' {
			c.cascadeDropOpClass(dep.ObjOID)
			continue
		}
		c.dropDependentObject(dep.ObjType, dep.ObjOID)
	}
	c.removeOpFamily(oid)
}

// removeAccessMethod unregisters a user-defined access method and clears its
// dependency and comment rows.
func (c *Catalog) removeAccessMethod(oid uint32) {
	if oid < FirstNormalObjectId {
		return
	}
	if am := c.accessMethods[oid]; am != nil {
		delete(c.accessMethods, oid)
		if c.accessMethodByName[am.Name] == am {
			delete(c.accessMethodByName, am.Name)
		}
	}
	delete(c.extensionMembers, oid)
	c.removeComments('m', oid)
	c.removeDepsOf('m', oid)
	c.removeDepsOn('m', oid)
}

// accessMethodHasOpClass reports whether any operator class belongs to the
// access method.
func (c *Catalog) accessMethodHasOpClass(amOID uint32) bool {
	for _, opc := range c.opClasses {
		if opc.AMOID == amOID {
			return true
		}
	}
	return false
}

// accessMethodNeedsCascade reports whether DROP ACCESS METHOD needs CASCADE.
// Operator families and classes depend on their access method automatically
// (opclasscmds.c records DEPENDENCY_AUTO), so they alone do not block the
// drop; an object that uses one of them, such as an index, does.
func (c *Catalog) accessMethodNeedsCascade(amOID uint32) bool {
	opClassUsed := func(oid uint32) bool {
		return len(c.findNormalDependents('q', oid)) > 0 || len(c.findNormalDependents('o', oid)) > 0
	}
	for _, dep := range c.findNormalDependents('m', amOID) {
		switch dep.ObjType {
		case 'q':
			if opClassUsed(dep.ObjOID) {
				return true
			}
		case 'Q':
			for _, member := range c.findNormalDependents('Q', dep.ObjOID) {
				if member.ObjType != 'q' || opClassUsed(member.ObjOID) {
					return true
				}
			}
		default:
			return true
		}
	}
	return false
}

// cascadeDropAccessMethod drops all relations, indexes, operator classes, and
// operator families that use an access method, then unregisters it.
func (c *Catalog) cascadeDropAccessMethod(oid uint32) {
	deps := c.findNormalDependents('m', oid)
	sort.Slice(deps, func(i, j int) bool { return deps[i].ObjOID < deps[j].ObjOID })
	for _, user := range deps {
		switch user.ObjType {
		case 'r':
			if rel := c.relationByOID[user.ObjOID]; rel != nil {
				c.cascadeDropRelation(rel)
			}
		case 'i':
			c.dropDependentObject('i', user.ObjOID)
		case 'q':
			c.cascadeDropOpClass(user.ObjOID)
		case 'Q':
			c.cascadeDropOpFamily(user.ObjOID)
		default:
			c.dropDependentObject(user.ObjType, user.ObjOID)
		}
	}
	c.removeAccessMethod(oid)
}
