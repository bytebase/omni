package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// ---------------------------------------------------------------------------
// Enum types
// pg: src/backend/commands/typecmds.c
// ---------------------------------------------------------------------------

// EnumValue represents one label of an enum type.
type EnumValue struct {
	OID       uint32
	EnumOID   uint32
	SortOrder float32
	Label     string
}

// EnumType holds the metadata for a user-created enum type.
type EnumType struct {
	TypeOID  uint32
	Values   []*EnumValue
	labelMap map[string]*EnumValue
}

// DefineEnum creates a new enum type from a parsed CREATE TYPE ... AS ENUM statement.
//
// pg: src/backend/commands/typecmds.c — DefineEnum
func (c *Catalog) DefineEnum(stmt *nodes.CreateEnumStmt) error {
	schemaName, name := qualifiedName(stmt.TypeName)
	values := stringListItems(stmt.Vals)

	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}

	// pg: src/backend/commands/typecmds.c — DefineEnum (moveArrayTypeName)
	shell, err := c.claimTypeName(schema.OID, name)
	if err != nil {
		return err
	}

	// Each label is checked for length, then inserted, which the unique
	// index refuses for a label given twice. From 16 the labels are
	// inserted in batches, each checked whole before it is inserted.
	// pg: src/backend/catalog/pg_enum.c — EnumValuesCreate (pg_enum_typid_label_index)
	// pg: src/backend/catalog/pg_enum.c (REL_16_16) — EnumValuesCreate (CatalogTuplesMultiInsertWithInfo)
	batch := 1
	if c.release.enumLabelsMultiInsert {
		batch = enumLabelsPerInsert
	}
	seen := make(map[string]bool, len(values))
	for start := 0; start < len(values); start += batch {
		labels := values[start:min(start+batch, len(values))]
		for _, v := range labels {
			if err := checkEnumLabel(v); err != nil {
				return err
			}
		}
		for _, v := range labels {
			if seen[v] {
				return &Error{
					Code:    CodeUniqueViolation,
					Message: fmt.Sprintf("duplicate key value violates unique constraint \"pg_enum_typid_label_index\" (enum label %q already exists)", v),
				}
			}
			seen[v] = true
		}
	}

	// Allocate OIDs.
	typeOID, err := c.fillShell(shell)
	if err != nil {
		return err
	}
	// The array is named before the type is registered, so that a refusal
	// leaves no part of the type behind.
	arrayTypeName, err := c.newArrayTypeName(name, schema.OID, createdTypeName(name, shell)...)
	if err != nil {
		return err
	}
	arrayOID := c.oidGen.Next()

	// Create enum values.
	enumValues := make([]*EnumValue, len(values))
	labelMap := make(map[string]*EnumValue, len(values))
	for i, label := range values {
		ev := &EnumValue{
			OID:       c.oidGen.Next(),
			EnumOID:   typeOID,
			SortOrder: float32(i + 1),
			Label:     label,
		}
		enumValues[i] = ev
		labelMap[label] = ev
	}

	c.recordTypeOwner(typeOID)
	c.recordTypeOwner(arrayOID)
	// Register the enum type.
	enumType := &BuiltinType{
		OID:       typeOID,
		TypeName:  name,
		Namespace: schema.OID,
		Len:       4,
		ByVal:     true,
		Type:      'e',
		Category:  'E',
		IsDefined: true,
		Delim:     ',',
		Array:     arrayOID,
		Align:     'i',
		Storage:   'p',
		TypeMod:   -1,
	}
	c.typeByOID[typeOID] = enumType
	c.typeByName[typeKey{ns: schema.OID, name: name}] = enumType

	// Register array type.
	arrayType := &BuiltinType{
		OID:       arrayOID,
		TypeName:  arrayTypeName,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      typeOID,
		Align:     'i',
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[arrayOID] = arrayType
	c.typeByName[typeKey{ns: schema.OID, name: arrayType.TypeName}] = arrayType

	c.enumTypes[typeOID] = &EnumType{
		TypeOID:  typeOID,
		Values:   enumValues,
		labelMap: labelMap,
	}

	// Enum types use the built-in anyenum operators (OID 3516-3521) which
	// are resolved via IsBinaryCoercible(enumOID, ANYENUMOID) during
	// operator resolution.
	// pg: src/include/catalog/pg_operator.dat — enum_eq/ne/lt/gt/le/ge operators

	return nil
}

// enumLabelsPerInsert is how many labels EnumValuesCreate inserts at once
// from 16: MAX_CATALOG_MULTI_INSERT_BYTES over the size of a pg_enum row
// (an oid, a type oid, a float4 sort order and a name).
//
// pg: src/include/catalog/indexing.h — MAX_CATALOG_MULTI_INSERT_BYTES
const enumLabelsPerInsert = 65535 / (4 + 4 + 4 + 64)

// checkEnumLabel refuses an enum label longer than a name holds: labels are
// stored in a name column, NAMEDATALEN - 1 bytes ("Labels must be 63 bytes
// or less.").
//
// pg: src/backend/catalog/pg_enum.c — EnumValuesCreate, AddEnumLabel, RenameEnumLabel
func checkEnumLabel(label string) error {
	if len(label) > maxPGIdentifierBytes {
		return &Error{Code: CodeInvalidName, Message: fmt.Sprintf("invalid enum label %q", label)}
	}
	return nil
}

// AlterEnumStmt handles ALTER TYPE ... ADD VALUE and ALTER TYPE ... RENAME VALUE.
//
// pg: src/backend/commands/typecmds.c — AlterEnum
func (c *Catalog) AlterEnumStmt(stmt *nodes.AlterEnumStmt) error {
	schemaName, name := qualifiedName(stmt.Typname)

	schema, err := c.resolveTargetSchema(schemaName)
	if err != nil {
		return err
	}

	bt := c.namedType(schema.OID, name)
	if bt == nil {
		return errUndefinedType(name)
	}
	// pg: src/backend/commands/typecmds.c — AlterEnum (typenameTypeId)
	if err := c.checkTypeDefined(bt.OID); err != nil {
		return err
	}
	if bt.Type != 'e' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not an enum type", name)}
	}

	et := c.enumTypes[bt.OID]
	if et == nil {
		return errUndefinedType(name)
	}

	// RENAME VALUE: oldval is set when renaming.
	// pg: src/backend/catalog/pg_enum.c — RenameEnumLabel
	if stmt.Oldval != "" {
		if err := checkEnumLabel(stmt.Newval); err != nil {
			return err
		}
		ev, exists := et.labelMap[stmt.Oldval]
		if !exists {
			return &Error{Code: CodeInvalidParameterValue,
				Message: fmt.Sprintf("%q is not an existing enum label", stmt.Oldval)}
		}
		if _, dup := et.labelMap[stmt.Newval]; dup {
			return errDuplicateObject("enum label", stmt.Newval)
		}
		delete(et.labelMap, stmt.Oldval)
		ev.Label = stmt.Newval
		et.labelMap[stmt.Newval] = ev
		return nil
	}

	// ADD VALUE
	newValue := stmt.Newval
	ifNotExists := stmt.SkipIfNewvalExists

	var before, after string
	if stmt.NewvalIsAfter {
		after = stmt.NewvalNeighbor
	} else if stmt.NewvalNeighbor != "" {
		before = stmt.NewvalNeighbor
	}

	// The new label's length is checked first, even with IF NOT EXISTS.
	// pg: src/backend/catalog/pg_enum.c — AddEnumLabel
	if err := checkEnumLabel(newValue); err != nil {
		return err
	}

	// Check duplicate label.
	if _, exists := et.labelMap[newValue]; exists {
		if ifNotExists {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("enum label %q already exists, skipping", newValue))
			return nil
		}
		return errDuplicateObject("enum label", newValue)
	}

	// Determine sort order.
	// pg: src/backend/commands/typecmds.c — AddEnumLabel (neighbor validation)
	var sortOrder float32
	insertIdx := len(et.Values) // default: append

	if before != "" {
		found := false
		for i, ev := range et.Values {
			if ev.Label == before {
				if i == 0 {
					sortOrder = ev.SortOrder - 1
				} else {
					sortOrder = (et.Values[i-1].SortOrder + ev.SortOrder) / 2
				}
				insertIdx = i
				found = true
				break
			}
		}
		if !found {
			return &Error{Code: CodeInvalidParameterValue,
				Message: fmt.Sprintf("%q is not an existing enum label", before)}
		}
	} else if after != "" {
		found := false
		for i, ev := range et.Values {
			if ev.Label == after {
				if i == len(et.Values)-1 {
					sortOrder = ev.SortOrder + 1
				} else {
					sortOrder = (ev.SortOrder + et.Values[i+1].SortOrder) / 2
				}
				insertIdx = i + 1
				found = true
				break
			}
		}
		if !found {
			return &Error{Code: CodeInvalidParameterValue,
				Message: fmt.Sprintf("%q is not an existing enum label", after)}
		}
	} else {
		if len(et.Values) > 0 {
			sortOrder = et.Values[len(et.Values)-1].SortOrder + 1
		} else {
			sortOrder = 1
		}
	}

	ev := &EnumValue{
		OID:       c.oidGen.Next(),
		EnumOID:   bt.OID,
		SortOrder: sortOrder,
		Label:     newValue,
	}

	// Insert at correct position.
	et.Values = append(et.Values, nil)
	copy(et.Values[insertIdx+1:], et.Values[insertIdx:])
	et.Values[insertIdx] = ev
	et.labelMap[newValue] = ev

	return nil
}

// findTypeDependents finds relations that have columns using this type.
func (c *Catalog) findTypeDependents(typeOID uint32) []uint32 {
	var relOIDs []uint32
	for _, rel := range c.relationByOID {
		for _, col := range rel.Columns {
			if col.TypeOID == typeOID {
				relOIDs = append(relOIDs, rel.OID)
				break
			}
		}
	}
	return relOIDs
}

// EnumValues returns the labels of an enum type, or nil if not an enum.
func (c *Catalog) EnumValues(typeOID uint32) []string {
	et := c.enumTypes[typeOID]
	if et == nil {
		return nil
	}
	labels := make([]string, len(et.Values))
	for i, ev := range et.Values {
		labels[i] = ev.Label
	}
	return labels
}

// ---------------------------------------------------------------------------
// Domain types
// pg: src/backend/commands/typecmds.c
// ---------------------------------------------------------------------------

// DomainConstraint represents a CHECK constraint on a domain.
type DomainConstraint struct {
	OID           uint32
	Name          string
	DomainOID     uint32
	CheckExpr     string
	CheckAnalyzed AnalyzedExpr // analyzed form (for Tier 2 deparse)
	ConValidated  bool         // true if constraint has been validated
	// nameGuessed marks a not-null constraint LoadMetadata named: the sync
	// records no not-null constraint's name, so the server's may differ
	// (yieldGuessedDomainName).
	nameGuessed bool
}

// DomainType holds metadata for a user-created domain type.
type DomainType struct {
	TypeOID          uint32
	BaseTypeOID      uint32
	BaseTypMod       int32
	NotNull          bool
	Default          string
	CollationName    string
	UserCollationOID uint32
	Constraints      []*DomainConstraint
	// defaultTypeRefs holds the user-defined types the default records a
	// dependency on (see exprTypeRefs). It is never changed in place.
	defaultTypeRefs map[uint32]bool
	// notNullConstraints are the domain's not-null constraints from 17
	// (release.domainNotNullConstraints), which carry no expression: one
	// while NotNull is set, or two where 17's CREATE DOMAIN wrote NOT NULL
	// twice. Constraints holds the CHECK constraints alone.
	notNullConstraints []*DomainConstraint
}

// constraintNamed returns the domain's constraint of name, a CHECK or a NOT
// NULL, and whether it is a NOT NULL; nil when it has none of the name.
func (dt *DomainType) constraintNamed(name string) (*DomainConstraint, bool) {
	for _, dc := range dt.Constraints {
		if dc.Name == name {
			return dc, false
		}
	}
	for _, dc := range dt.notNullConstraints {
		if dc.Name == name {
			return dc, true
		}
	}
	return nil, false
}

// writtenNotNullName is the name of the domain's not-null constraint, from
// 17, where a statement gave or chose it; "" before 17, without one, and
// for one a sync named, whose name the server may not share.
func (dt *DomainType) writtenNotNullName() string {
	if !dt.NotNull || len(dt.notNullConstraints) == 0 || dt.notNullConstraints[0].nameGuessed {
		return ""
	}
	return dt.notNullConstraints[0].Name
}

// customDomainNotNullName is the written name of the domain's not-null
// constraint where a NOT NULL that gives none would not take it: where it
// is not <domain>_not_null, or another constraint of the schema holds that.
// A migration names it only then, and so writes no syntax 17 added for a
// name the server would give it anyway.
func (c *Catalog) customDomainNotNullName(dt *DomainType) string {
	name := dt.writtenNotNullName()
	bt := c.typeByOID[dt.TypeOID]
	if bt == nil || name != makePGObjectName(bt.TypeName, "", "not_null") {
		return name
	}
	if c.constraintNameHeldBesides(bt.Namespace, name, dt.notNullConstraints[0]) {
		return name
	}
	return ""
}

// domainNotNullRenamedForCheck reports whether a migration from d0 to d1
// renames the domain's not-null constraint because a CHECK d1 adds takes
// the name it has in d0: both name it, and the names differ.
func domainNotNullRenamedForCheck(d0, d1 *DomainType) bool {
	from, to := d0.writtenNotNullName(), d1.writtenNotNullName()
	if from == "" || to == "" || from == to {
		return false
	}
	dc, notNull := d1.constraintNamed(from)
	return dc != nil && !notNull
}

// allConstraints returns the domain's CHECK and NOT NULL constraints.
func (dt *DomainType) allConstraints() []*DomainConstraint {
	return append(slices.Clip(dt.Constraints), dt.notNullConstraints...)
}

// addDomainNotNullConstraint gives the domain dt of type bt a not-null
// constraint, named name or, without one, <domain>_not_null numbered as
// ChooseConstraintName numbers it past every constraint of the schema. A
// name the domain's constraints hold is refused (42710).
//
// pg: src/backend/commands/typecmds.c — domainAddNotNullConstraint
func (c *Catalog) addDomainNotNullConstraint(bt *BuiltinType, dt *DomainType, name string) error {
	if name != "" {
		c.yieldGuessedDomainName(bt, dt, name)
		if dc, _ := dt.constraintNamed(name); dc != nil {
			return errDomainConstraintExists(name, bt.TypeName)
		}
	} else {
		name = c.chooseDomainConstraintName(bt, "not_null", "")
	}
	dt.notNullConstraints = append(dt.notNullConstraints, &DomainConstraint{
		OID: c.oidGen.Next(), Name: name, DomainOID: bt.OID, ConValidated: true,
		nameGuessed: c.installingSnapshot,
	})
	return nil
}

// yieldGuessedDomainName moves the domain's not-null constraint a sync
// named out of the way of name, which a statement gives another of its
// constraints: the server's name for it may well be another, as a table's
// not-null constraints' are (yieldGuessedName).
func (c *Catalog) yieldGuessedDomainName(bt *BuiltinType, dt *DomainType, name string) {
	for _, dc := range dt.notNullConstraints {
		if dc.Name == name && dc.nameGuessed {
			dc.Name = c.chooseDomainConstraintName(bt, "not_null", name)
		}
	}
}

// dropDomainConstraint removes a domain's constraint, with what it records
// and its comment.
func (c *Catalog) dropDomainConstraint(dt *DomainType, dc *DomainConstraint) {
	c.removeDepsOf('c', dc.OID)
	dt.Constraints = slices.DeleteFunc(dt.Constraints, func(x *DomainConstraint) bool { return x == dc })
	dt.notNullConstraints = slices.DeleteFunc(dt.notNullConstraints, func(x *DomainConstraint) bool { return x == dc })
	delete(c.comments, commentKey{ObjType: 'd', ObjOID: dc.OID})
}

// removeDefinedDomain takes a domain CREATE DOMAIN refused part way back
// out: the type and its array, what they and the constraints made so far
// record, and the shell it filled, which comes back.
func (c *Catalog) removeDefinedDomain(schema *Schema, shell, domType, arrayType *BuiltinType) {
	if dt := c.domainTypes[domType.OID]; dt != nil {
		for _, dc := range dt.allConstraints() {
			c.removeDepsOf('c', dc.OID)
		}
	}
	c.removeDepsOf('t', domType.OID)
	delete(c.domainTypes, domType.OID)
	delete(c.typeByOID, arrayType.OID)
	delete(c.typeByName, typeKey{ns: schema.OID, name: arrayType.TypeName})
	delete(c.typeOwners, arrayType.OID)
	if shell != nil {
		c.typeByOID[shell.OID] = shell
		c.typeByName[typeKey{ns: schema.OID, name: domType.TypeName}] = shell
	} else {
		delete(c.typeByOID, domType.OID)
		delete(c.typeByName, typeKey{ns: schema.OID, name: domType.TypeName})
		delete(c.typeOwners, domType.OID)
	}
}

// chooseDomainConstraintName names a constraint of the domain of type bt
// given none, <domain>_<label> numbered 1, 2, ... past every constraint of
// the schema, the domain's own included, and past avoid.
//
// pg: src/backend/catalog/pg_constraint.c — ChooseConstraintName
func (c *Catalog) chooseDomainConstraintName(bt *BuiltinType, label, avoid string) string {
	name := makePGObjectName(bt.TypeName, "", label)
	for i := 1; name == avoid || c.constraintNameInNamespace(bt.Namespace, name); i++ {
		name = makePGObjectName(bt.TypeName, "", fmt.Sprintf("%s%d", label, i))
	}
	return name
}

// errDomainConstraintExists refuses a domain constraint of a name the
// domain's constraints hold.
//
// pg: src/backend/commands/typecmds.c — domainAddCheckConstraint, domainAddNotNullConstraint
func errDomainConstraintExists(name, domain string) error {
	return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("constraint %q for domain %q already exists", name, domain)}
}

// domainDefaultTypeRefs returns the user-defined types a domain's default
// records a dependency on once it is coerced to the domain's base type, as
// cookDefault stores it: an untyped literal becomes a constant of the base
// type.
//
// pg: src/backend/catalog/heap.c — cookDefault
func (c *Catalog) domainDefaultTypeRefs(analyzed AnalyzedExpr, baseOID uint32) map[uint32]bool {
	refs := map[uint32]bool{}
	if coerced, err := c.coerceToTargetType(analyzed, analyzed.exprType(), baseOID, 'a'); err == nil && coerced != nil {
		analyzed = coerced
	}
	exprTypeRefs(analyzed, refs)
	return refs
}

// removeDomainDefaultDependencies forgets what a domain's default named: every
// dependency of the domain but its base type and its own collation.
func (c *Catalog) removeDomainDefaultDependencies(typeOID uint32, dt *DomainType) {
	c.deps = slices.DeleteFunc(c.deps, func(d DepEntry) bool {
		own := d.RefType == 't' && d.RefOID == dt.BaseTypeOID || d.RefType == 'L' && d.RefOID == dt.UserCollationOID
		return d.ObjType == 't' && d.ObjOID == typeOID && !own
	})
}

// DefineDomain creates a new domain type from a parsed CREATE DOMAIN statement.
//
// pg: src/backend/commands/typecmds.c — DefineDomain
func (c *Catalog) DefineDomain(stmt *nodes.CreateDomainStmt) error {
	schemaName, name := qualifiedName(stmt.Domainname)
	baseType := convertTypeNameToInternal(stmt.Typname)

	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}

	// Claim the name before resolving base type or validating constraints.
	// pg: src/backend/commands/typecmds.c — DefineDomain (moveArrayTypeName)
	shell, err := c.claimTypeName(schema.OID, name)
	if err != nil {
		return err
	}

	// Resolve base type, with its modifiers encoded as the type's typmodin
	// would encode them.
	// pg: src/backend/commands/typecmds.c — DefineDomain (typenameType)
	baseOID, baseMod, err := c.resolveTypeName(stmt.Typname)
	if err != nil {
		return err
	}
	if err := c.checkTypeDefined(baseOID); err != nil {
		return err
	}

	// Validate base type kind — reject pseudo-types.
	// pg: src/backend/commands/typecmds.c — DefineDomain (typtype check, line 777-786)
	if bt := c.typeByOID[baseOID]; bt != nil {
		switch bt.Type {
		case 'b', 'c', 'd', 'e', 'r', 'm':
			// OK: base, composite, domain, enum, range, multirange
		default:
			return errDatatypeMismatch(fmt.Sprintf("%q is not a valid base type for a domain", baseType.Name))
		}
	}

	// Process constraints.
	// pg: src/backend/commands/typecmds.c — DefineDomain (constraint processing)
	var nullDefined bool
	var typNotNull bool
	var sawDefault bool
	var defaultExpr string
	var defaultText string // the DEFAULT expression as the statement writes it
	var defaultRawExpr nodes.Node
	type domCheckDef struct {
		name    string
		expr    string
		rawExpr nodes.Node
	}
	var checkDefs []domCheckDef
	// conOrder holds the CHECK and, from 17, NOT NULL constraints in the
	// order written, which the domain gets them in: a CHECK by its index in
	// checkDefs, a NOT NULL as -1 with its name, if any.
	type domConDef struct {
		check  int
		nnName string
	}
	var conOrder []domConDef
	var domCollList *nodes.List
	if stmt.CollClause != nil {
		domCollList = stmt.CollClause.Collname
	}
	if stmt.Constraints != nil {
		for _, item := range stmt.Constraints.Items {
			// pgparser may put COLLATE clause here as *nodes.CollateClause.
			if cc, ok := item.(*nodes.CollateClause); ok {
				domCollList = cc.Collname
				continue
			}
			con, ok := item.(*nodes.Constraint)
			if !ok {
				continue
			}
			switch con.Contype {
			case nodes.CONSTR_NOTNULL:
				// pg: src/backend/commands/typecmds.c — DefineDomain (conflicting NULL/NOT NULL)
				if nullDefined && !typNotNull {
					return &Error{Code: CodeSyntaxError,
						Message: "conflicting NULL/NOT NULL constraints"}
				}
				// PostgreSQL 18 refuses a second NOT NULL, and NO INHERIT,
				// which a domain has no children for.
				if c.release.domainNotNullOnce {
					if nullDefined {
						return errInvalidObjectDefinition("redundant NOT NULL constraint definition")
					}
					if con.IsNoInherit {
						return errInvalidObjectDefinition("not-null constraints for domains cannot be marked NO INHERIT")
					}
				}
				typNotNull = true
				nullDefined = true
				conOrder = append(conOrder, domConDef{check: -1, nnName: con.Conname})
			case nodes.CONSTR_NULL:
				// pg: src/backend/commands/typecmds.c — DefineDomain (conflicting NULL/NOT NULL)
				if nullDefined && typNotNull {
					return &Error{Code: CodeSyntaxError,
						Message: "conflicting NULL/NOT NULL constraints"}
				}
				typNotNull = false
				nullDefined = true
			case nodes.CONSTR_DEFAULT:
				// pg: src/backend/commands/typecmds.c — DefineDomain (multiple default rejection)
				if sawDefault {
					return &Error{Code: CodeSyntaxError,
						Message: "multiple default expressions"}
				}
				sawDefault = true
				if con.CookedExpr != "" {
					defaultExpr = con.CookedExpr
				} else if con.RawExpr != nil {
					defaultRawExpr = con.RawExpr
					defaultText = c.defaultText(con)
				}
			case nodes.CONSTR_CHECK:
				// pg: src/backend/commands/typecmds.c — DefineDomain (NO INHERIT rejection)
				if con.IsNoInherit {
					return errInvalidObjectDefinition("check constraints for domains cannot be marked NO INHERIT")
				}
				expr := con.CookedExpr
				conOrder = append(conOrder, domConDef{check: len(checkDefs)})
				checkDefs = append(checkDefs, domCheckDef{name: con.Conname, expr: expr, rawExpr: con.RawExpr})
			case nodes.CONSTR_UNIQUE:
				return &Error{Code: CodeSyntaxError,
					Message: "unique constraints not possible for domains"}
			case nodes.CONSTR_PRIMARY:
				return &Error{Code: CodeSyntaxError,
					Message: "primary key constraints not possible for domains"}
			case nodes.CONSTR_EXCLUSION:
				return &Error{Code: CodeSyntaxError,
					Message: "exclusion constraints not possible for domains"}
			case nodes.CONSTR_FOREIGN:
				return &Error{Code: CodeSyntaxError,
					Message: "foreign key constraints not possible for domains"}
			case nodes.CONSTR_ATTR_DEFERRABLE, nodes.CONSTR_ATTR_NOT_DEFERRABLE,
				nodes.CONSTR_ATTR_DEFERRED, nodes.CONSTR_ATTR_IMMEDIATE:
				// pg: src/backend/commands/typecmds.c — DefineDomain (deferrability rejection)
				return &Error{Code: CodeFeatureNotSupported,
					Message: "specifying constraint deferrability not supported for domains"}
			case nodes.CONSTR_ATTR_ENFORCED, nodes.CONSTR_ATTR_NOT_ENFORCED:
				// pg: src/backend/commands/typecmds.c — DefineDomain (enforceability rejection)
				return errInvalidObjectDefinition("specifying constraint enforceability not supported for domains")
			case nodes.CONSTR_GENERATED, nodes.CONSTR_IDENTITY:
				// pg: src/backend/commands/typecmds.c:1038 (REL_18_7) — DefineDomain
				// pg: src/backend/commands/typecmds.c:1018 (REL_17_12) — DefineDomain
				if !c.release.domainGeneratedRefused {
					return &Error{Code: CodeInternalError,
						Message: fmt.Sprintf("unrecognized constraint subtype: %d", int(con.Contype))}
				}
				return &Error{Code: CodeFeatureNotSupported,
					Message: "specifying GENERATED not supported for domains"}
			}
		}
	}
	notNull := typNotNull

	// Validate COLLATE clause — collation must exist and base type must be collatable.
	// pg: src/backend/commands/typecmds.c — DefineDomain (collation check)
	var domCollName string
	var domUserCollOID uint32
	if domCollList != nil {
		var cerr error
		domCollName, domUserCollOID, cerr = c.resolveColumnCollation(domCollList, baseOID)
		if cerr != nil {
			return cerr
		}
	}

	// What the default and the CHECK constraints name is recorded as the
	// type and its constraints are made.
	// pg: src/backend/catalog/heap.c — GenerateTypeDependencies (recordDependencyOnExpr)
	// pg: src/backend/catalog/pg_constraint.c — CreateConstraintEntry (recordDependencyOnExpr)
	if defaultRawExpr != nil {
		if analyzed, err := c.AnalyzeDomainExpr(defaultRawExpr, baseOID, baseMod); err == nil {
			if err := c.checkCoercedReferences(analyzed, baseOID); err != nil {
				return err
			}
		}
	}
	for _, chk := range checkDefs {
		if chk.rawExpr == nil {
			continue
		}
		if analyzed, err := c.AnalyzeDomainExpr(chk.rawExpr, baseOID, baseMod); err == nil {
			if err := c.checkExprReferences(analyzed); err != nil {
				return err
			}
		}
	}

	// Allocate OIDs.
	typeOID, err := c.fillShell(shell)
	if err != nil {
		return err
	}
	// The array is named before the type is registered, so that a refusal
	// leaves no part of the type behind.
	arrayTypeName, err := c.newArrayTypeName(name, schema.OID, createdTypeName(name, shell)...)
	if err != nil {
		return err
	}
	arrayOID := c.oidGen.Next()

	// The DEFAULT is cooked as a column's is, before the domain exists.
	// pg: src/backend/commands/typecmds.c — DefineDomain (cookDefault)
	var defaultAnalyzed AnalyzedExpr
	var defaultRead []AnalyzedExpr // what a DEFAULT kept as written reads
	if defaultRawExpr != nil {
		analyzed, err := c.AnalyzeDomainDefaultExpr(defaultRawExpr)
		if err != nil && c.unknownOnSnapshot(err) {
			if defaultRead, err = c.writtenReads(defaultRawExpr, c.AnalyzeDomainDefaultExpr); err != nil {
				return err
			}
			defaultExpr = defaultText
		} else if err != nil && !c.installingSnapshot {
			return err
		}
		// It must cast to the base type by assignment.
		// pg: src/backend/catalog/heap.c — cookDefault
		if err == nil && analyzed != nil && !c.installingSnapshot {
			if _, err := c.coerceToTargetTypeWithFormat(analyzed, analyzed.exprType(), baseOID, 'a', 'i'); err != nil {
				return err
			}
		}
		defaultAnalyzed = analyzed
	}

	// Register the domain type.
	// pg: src/backend/commands/typecmds.c — DefineDomain (inherits typcategory from base type)
	domCategory := byte('D')
	if bt := c.typeByOID[baseOID]; bt != nil {
		domCategory = bt.Category
	}
	c.recordTypeOwner(typeOID)
	c.recordTypeOwner(arrayOID)
	domType := &BuiltinType{
		OID:       typeOID,
		TypeName:  name,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'd',
		Category:  domCategory,
		IsDefined: true,
		Delim:     ',',
		Array:     arrayOID,
		BaseType:  baseOID,
		TypeMod:   baseMod,
		// typndims is the array bounds the base type's name writes.
		// pg: src/backend/commands/typecmds.c — DefineDomain (typNDims = list_length(stmt->typeName->arrayBounds))
		NDims:   int32(typeNameNdims(stmt.Typname)),
		Align:   'i',
		Storage: 'x',
		NotNull: notNull,
	}

	// Copy properties from base type, overriding typcollation when COLLATE is given.
	if bt := c.typeByOID[baseOID]; bt != nil {
		domType.Len = bt.Len
		domType.ByVal = bt.ByVal
		domType.Align = bt.Align
		domType.Storage = bt.Storage
		domType.Collation = c.effectiveColumnCollation(baseOID, domCollName, domUserCollOID)
	}

	c.typeByOID[typeOID] = domType
	c.typeByName[typeKey{ns: schema.OID, name: name}] = domType

	// Register array type.
	arrayType := &BuiltinType{
		OID:       arrayOID,
		TypeName:  arrayTypeName,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      typeOID,
		Align:     'i',
		Storage:   'x',
		TypeMod:   -1,
		Collation: domType.Collation,
	}
	c.typeByOID[arrayOID] = arrayType
	c.typeByName[typeKey{ns: schema.OID, name: arrayType.TypeName}] = arrayType

	var defaultTypeRefs map[uint32]bool
	if defaultAnalyzed != nil {
		defaultExpr = c.DeparseExpr(defaultAnalyzed, nil, false)
		defaultTypeRefs = c.domainDefaultTypeRefs(defaultAnalyzed, baseOID)
	}
	dt := &DomainType{
		TypeOID:          typeOID,
		BaseTypeOID:      baseOID,
		BaseTypMod:       baseMod,
		NotNull:          notNull,
		Default:          defaultExpr,
		CollationName:    domCollName,
		UserCollationOID: domUserCollOID,
		defaultTypeRefs:  defaultTypeRefs,
	}
	c.domainTypes[typeOID] = dt

	// Each CHECK is analyzed and made boolean once the domain and its array
	// exist, as a later one may name them and coerce to the domain; a
	// refused one takes the domain back out.
	// pg: src/backend/commands/typecmds.c — DefineDomain
	// (domainAddCheckConstraint)
	checksAnalyzed := make([]AnalyzedExpr, len(checkDefs))
	checksRead := make([][]AnalyzedExpr, len(checkDefs))
	for i, chk := range checkDefs {
		if chk.rawExpr == nil {
			continue
		}
		analyzed, err := c.analyzeDomainCheck(chk.rawExpr, baseOID, baseMod)
		if err != nil && c.unknownOnSnapshot(err) {
			if checksRead[i], err = c.writtenReads(chk.rawExpr, func(n nodes.Node) (AnalyzedExpr, error) {
				return c.AnalyzeDomainExpr(n, baseOID, baseMod)
			}); err == nil {
				checkDefs[i].expr = cmp.Or(chk.expr, c.writtenText(chk.rawExpr))
			}
		}
		if err != nil && !c.installingSnapshot {
			c.removeDefinedDomain(schema, shell, domType, arrayType)
			return err
		}
		checksAnalyzed[i] = analyzed
	}
	if domUserCollOID != 0 {
		c.recordDependency('t', typeOID, 0, 'L', domUserCollOID, 0, DepNormal)
	}

	// pg: src/backend/catalog/heap.c — StoreAttrDefault's counterpart
	// for a domain, GenerateTypeDependencies, records what the default names.
	if defaultAnalyzed != nil {
		c.recordDependencyOnExpr('t', typeOID, defaultAnalyzed, DepNormal)
	}
	for _, e := range defaultRead {
		c.recordDependencyOnExpr('t', typeOID, e, DepNormal)
	}

	// Add the constraints in the order written: a CHECK, and from 17 a NOT
	// NULL, of a name another of the domain's holds is refused; one without
	// a name is named as ChooseConstraintName names it, past every
	// constraint of the schema.
	// pg: src/backend/commands/typecmds.c — DefineDomain (domainAddCheckConstraint, domainAddNotNullConstraint)
	// A sync's domain has its CHECKs' names and none for its NOT NULL,
	// whose name is guessed once they all hold theirs.
	if c.installingSnapshot {
		var checks, notNulls []domConDef
		for _, def := range conOrder {
			if def.check < 0 {
				notNulls = append(notNulls, def)
			} else {
				checks = append(checks, def)
			}
		}
		conOrder = append(checks, notNulls...)
	}
	for _, def := range conOrder {
		if def.check < 0 {
			if !c.release.domainNotNullConstraints {
				continue
			}
			if err := c.addDomainNotNullConstraint(domType, dt, def.nnName); err != nil {
				c.removeDefinedDomain(schema, shell, domType, arrayType)
				return err
			}
			continue
		}
		i, chk := def.check, checkDefs[def.check]
		conName := chk.name
		if conName == "" {
			conName = c.chooseDomainConstraintName(domType, "check", "")
		} else if dc, _ := dt.constraintNamed(conName); dc != nil {
			c.removeDefinedDomain(schema, shell, domType, arrayType)
			return errDomainConstraintExists(conName, name)
		}
		dc := &DomainConstraint{
			OID:          c.oidGen.Next(),
			Name:         conName,
			DomainOID:    typeOID,
			CheckExpr:    chk.expr,
			ConValidated: true, // pg: CREATE DOMAIN always creates validated constraints
		}
		if analyzed := checksAnalyzed[i]; analyzed != nil {
			dc.CheckAnalyzed = analyzed
			dc.CheckExpr = c.DeparseExpr(analyzed, nil, true)
			// pg: src/backend/catalog/pg_constraint.c:370-380
			// Record dependencies from constraint to referenced functions/operators.
			c.recordDependencyOnExpr('c', dc.OID, analyzed, DepNormal)
		}
		for _, e := range checksRead[i] {
			c.recordDependencyOnExpr('c', dc.OID, e, DepNormal)
		}
		dt.Constraints = append(dt.Constraints, dc)
	}

	// Domain depends on base type.
	c.recordDependency('t', typeOID, 0, 't', baseOID, 0, DepNormal)

	return nil
}

// AlterDomainStmt alters an existing domain from a parsed ALTER DOMAIN statement.
//
// pg: src/backend/commands/typecmds.c — AlterDomainStmt
func (c *Catalog) AlterDomainStmt(stmt *nodes.AlterDomainStmt) error {
	schemaName, name := qualifiedName(stmt.Typname)

	schema, err := c.resolveTargetSchema(schemaName)
	if err != nil {
		return err
	}

	bt := c.namedType(schema.OID, name)
	if bt == nil {
		return errUndefinedType(name)
	}
	// pg: src/backend/parser/parse_type.c — typenameType (a shell type)
	if err := c.checkTypeDefined(bt.OID); err != nil {
		return err
	}
	if bt.Type != 'd' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not a domain", name)}
	}

	dt := c.domainTypes[bt.OID]
	if dt == nil {
		return errUndefinedType(name)
	}

	switch stmt.Subtype {
	case 'T': // SET DEFAULT or DROP DEFAULT
		if stmt.Def != nil {
			var setDefault string
			var read []AnalyzedExpr // what a default kept as written reads
			var analyzed AnalyzedExpr
			if con, ok := stmt.Def.(*nodes.Constraint); ok && con.CookedExpr != "" {
				setDefault = con.CookedExpr
			} else {
				var err error
				if analyzed, err = c.AnalyzeDomainDefaultExpr(stmt.Def); err != nil {
					if !c.unknownOnSnapshot(err) {
						return err
					}
					rawExpr := stmt.Def
					if con, ok := stmt.Def.(*nodes.Constraint); ok && con.RawExpr != nil {
						rawExpr = con.RawExpr
					}
					if read, err = c.writtenReads(rawExpr, c.AnalyzeDomainDefaultExpr); err != nil {
						return err
					}
					setDefault = c.writtenText(rawExpr)
				}
				if analyzed != nil {
					setDefault = c.DeparseExpr(analyzed, nil, false)
				}
				// The default must cast to the base type by assignment. A
				// synced default is restored as it was.
				// pg: src/backend/catalog/heap.c — cookDefault
				if analyzed != nil && !c.installingSnapshot {
					if _, err := c.coerceToTargetTypeWithFormat(analyzed, analyzed.exprType(), dt.BaseTypeOID, 'a', 'i'); err != nil {
						return err
					}
				}
			}
			// pg: src/backend/catalog/heap.c — GenerateTypeDependencies (recordDependencyOnExpr)
			if err := c.checkCoercedReferences(analyzed, dt.BaseTypeOID); err != nil {
				return err
			}
			c.removeDomainDefaultDependencies(bt.OID, dt)
			dt.defaultTypeRefs = nil
			if analyzed != nil {
				c.recordDependencyOnExpr('t', bt.OID, analyzed, DepNormal)
				dt.defaultTypeRefs = c.domainDefaultTypeRefs(analyzed, dt.BaseTypeOID)
			}
			for _, e := range read {
				c.recordDependencyOnExpr('t', bt.OID, e, DepNormal)
			}
			dt.Default = setDefault
		} else {
			c.removeDomainDefaultDependencies(bt.OID, dt)
			dt.Default = ""
			dt.defaultTypeRefs = nil
		}
	case 'N': // DROP NOT NULL (pg: AlterDomainNotNull(..., false))
		// From 17 it drops the domain's not-null constraint.
		// pg: src/backend/commands/typecmds.c — AlterDomainNotNull (findDomainNotNullConstraint)
		if bt.NotNull && len(dt.notNullConstraints) > 0 {
			c.dropDomainConstraint(dt, dt.notNullConstraints[0])
		}
		dt.NotNull = false
		bt.NotNull = false
	case 'O': // SET NOT NULL (pg: AlterDomainNotNull(..., true))
		// pg: src/backend/commands/typecmds.c — AlterDomainNotNull (get_rels_with_domain)
		if bt.NotNull {
			return nil
		}
		if c.release.domainNotNullConstraints {
			if err := c.addDomainNotNullConstraint(bt, dt, ""); err != nil {
				return err
			}
		}
		if err := c.checkDomainRowsUnused(bt.OID); err != nil {
			if c.release.domainNotNullConstraints {
				c.dropDomainConstraint(dt, dt.notNullConstraints[len(dt.notNullConstraints)-1])
			}
			return err
		}
		dt.NotNull = true
		bt.NotNull = true
	case 'C': // ADD CONSTRAINT
		// pg: src/backend/commands/typecmds.c — AlterDomainAddConstraint
		if con, ok := stmt.Def.(*nodes.Constraint); ok {
			switch con.Contype {
			case nodes.CONSTR_CHECK:
				// OK — CHECK constraint on domain
			case nodes.CONSTR_NOTNULL:
				// PG 17: ALTER DOMAIN ... ADD [CONSTRAINT name] NOT NULL
				if con.Deferrable || con.Initdeferred {
					return &Error{Code: CodeFeatureNotSupported,
						Message: "specifying constraint deferrability not supported for domains"}
				}
				// A domain NOT NULL already takes none, of whatever name.
				// pg: src/backend/commands/typecmds.c — AlterDomainAddConstraint (validateDomainNotNullConstraint)
				if bt.NotNull {
					return nil
				}
				if c.release.domainNotNullConstraints {
					if err := c.addDomainNotNullConstraint(bt, dt, con.Conname); err != nil {
						return err
					}
				}
				if !con.SkipValidation {
					if err := c.checkDomainRowsUnused(bt.OID); err != nil {
						if c.release.domainNotNullConstraints {
							c.dropDomainConstraint(dt, dt.notNullConstraints[len(dt.notNullConstraints)-1])
						}
						return err
					}
				}
				dt.NotNull = true
				bt.NotNull = true
				return nil
			default:
				return &Error{Code: CodeSyntaxError,
					Message: "only CHECK constraints can be added to domains"}
			}
			addCheckExpr := con.CookedExpr
			// A name the domain's constraints hold is refused; without one,
			// the constraint is named past every constraint of the schema.
			// pg: src/backend/commands/typecmds.c — domainAddCheckConstraint
			conName := con.Conname
			if conName == "" {
				conName = c.chooseDomainConstraintName(bt, "check", "")
			} else {
				c.yieldGuessedDomainName(bt, dt, conName)
				if dc, _ := dt.constraintNamed(conName); dc != nil {
					return errDomainConstraintExists(conName, name)
				}
			}
			dc := &DomainConstraint{
				OID:          c.oidGen.Next(),
				Name:         conName,
				DomainOID:    bt.OID,
				CheckExpr:    addCheckExpr,
				ConValidated: !con.SkipValidation, // pg: default true unless NOT VALID
			}
			if con.RawExpr != nil {
				analyzed, err := c.analyzeDomainCheck(con.RawExpr, dt.BaseTypeOID, dt.BaseTypMod)
				if err != nil && c.unknownOnSnapshot(err) {
					read, err := c.writtenReads(con.RawExpr, func(n nodes.Node) (AnalyzedExpr, error) {
						return c.AnalyzeDomainExpr(n, dt.BaseTypeOID, dt.BaseTypMod)
					})
					if err != nil {
						return err
					}
					for _, e := range read {
						c.recordDependencyOnExpr('c', dc.OID, e, DepNormal)
					}
					dc.CheckExpr = cmp.Or(dc.CheckExpr, c.writtenText(con.RawExpr))
				} else if err != nil {
					return err
				}
				// pg: src/backend/catalog/pg_constraint.c — CreateConstraintEntry (recordDependencyOnExpr)
				if err := c.checkExprReferences(analyzed); err != nil {
					return err
				}
				if analyzed != nil {
					dc.CheckAnalyzed = analyzed
					dc.CheckExpr = c.DeparseExpr(analyzed, nil, true)
					// pg: src/backend/catalog/pg_constraint.c:370-380
					c.recordDependencyOnExpr('c', dc.OID, analyzed, DepNormal)
				}
			}
			// pg: src/backend/commands/typecmds.c — AlterDomainAddConstraint (validateDomainCheckConstraint)
			if !con.SkipValidation {
				if err := c.checkDomainRowsUnused(bt.OID); err != nil {
					c.removeDepsOf('c', dc.OID)
					return err
				}
			}
			dt.Constraints = append(dt.Constraints, dc)
		}
	case 'X': // DROP CONSTRAINT
		// From 17 a not-null constraint is found too, and its drop drops the
		// domain's NOT NULL.
		// pg: src/backend/commands/typecmds.c — AlterDomainDropConstraint
		dropConstraint := stmt.Name
		dc, notNull := dt.constraintNamed(dropConstraint)
		if dc != nil {
			c.dropDomainConstraint(dt, dc)
			if notNull {
				dt.NotNull = false
				bt.NotNull = false
			}
		} else {
			// pg: src/backend/commands/typecmds.c — AlterDomainDropConstraint (missing_ok)
			if stmt.MissingOk {
				c.addWarning(codeNotice, fmt.Sprintf("constraint %q of domain %q does not exist, skipping", dropConstraint, name))
				return nil
			}
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("constraint %q does not exist", dropConstraint)}
		}
	case 'V': // VALIDATE CONSTRAINT
		// pg: src/backend/commands/typecmds.c — AlterDomainValidateConstraint
		validateName := stmt.Name
		dc, notNull := dt.constraintNamed(validateName)
		if dc == nil {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("constraint %q does not exist", validateName)}
		}
		if notNull {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("constraint %q of domain %q is not a check constraint", validateName, name)}
		}
		// pg: src/backend/commands/typecmds.c — AlterDomainValidateConstraint (validateDomainCheckConstraint)
		if err := c.checkDomainRowsUnused(bt.OID); err != nil {
			return err
		}
		dc.ConValidated = true
	}

	return nil
}

// DomainInfo returns the domain metadata for the given type OID, or nil.
func (c *Catalog) DomainInfo(typeOID uint32) *DomainType {
	return c.domainTypes[typeOID]
}

// ---------------------------------------------------------------------------
// Composite types
// pg: src/backend/commands/typecmds.c
// ---------------------------------------------------------------------------

// DefineCompositeType creates a new composite type from a parsed CREATE TYPE ... AS statement.
//
// pg: src/backend/commands/typecmds.c — DefineCompositeType
func (c *Catalog) DefineCompositeType(stmt *nodes.CompositeTypeStmt) error {
	// PG: DefineCompositeType checks existing type name (42710), then validates
	// attributes and calls DefineRelation with relkind='c'.
	rv := stmt.Typevar
	if rv == nil {
		return errInvalidParameterValue("composite type requires a name")
	}

	schema, err := c.relationCreationSchema(rv)
	if err != nil {
		return err
	}
	// DefineRelation claims the name again and fills a shell of it.
	if _, err := c.claimTypeName(schema.OID, rv.Relname); err != nil {
		return err
	}
	// DefineRelation refuses pg_global before MergeAttributes reads the
	// attributes.
	// pg: src/backend/commands/tablecmds.c — DefineRelation
	if err := c.checkDefaultRelationTablespace(rv.Relpersistence); err != nil {
		return err
	}

	// Check duplicate attribute names before resolving attribute types, matching
	// PostgreSQL's MergeAttributes check order.
	if stmt.Coldeflist != nil {
		seen := make(map[string]bool, len(stmt.Coldeflist.Items))
		for _, item := range stmt.Coldeflist.Items {
			if cd, ok := item.(*nodes.ColumnDef); ok {
				if seen[cd.Colname] {
					return errDuplicateColumn(cd.Colname)
				}
				seen[cd.Colname] = true
			}
		}
	}

	createStmt := &nodes.CreateStmt{
		Relation:  rv,
		TableElts: stmt.Coldeflist,
	}

	return c.DefineRelation(createStmt, 'c')
}

// ---------------------------------------------------------------------------
// Range types
// pg: src/backend/commands/typecmds.c
// ---------------------------------------------------------------------------

// RangeType holds the metadata for a user-created range type.
type RangeType struct {
	OID               uint32
	Name              string
	Namespace         uint32
	SubTypeOID        uint32
	ArrayOID          uint32
	MultirangeOID     uint32 // auto-generated multirange type
	CollationSchema   string // explicit or user-collation schema (empty for unqualified built-in)
	CollationName     string // explicit COLLATION name; empty = subtype default
	UserCollationOID  uint32 // OID of user-defined collation, or 0
	SubtypeOpclass    string
	SubtypeOpclassOID uint32
	Canonical         string
	CanonicalOID      uint32
	SubtypeDiff       string
	SubtypeDiffOID    uint32
	MultirangeName    string
}

// DefineRange creates a new range type from a parsed CREATE TYPE ... AS RANGE statement.
//
// pg: src/backend/commands/typecmds.c — DefineRange
func (c *Catalog) DefineRange(stmt *nodes.CreateRangeStmt) error {
	schemaName, name := qualifiedName(stmt.TypeName)

	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}

	// A defined type of the name must be an array type its element made,
	// which moves out of the way; a shell is filled.
	// pg: src/backend/commands/typecmds.c — DefineRange (moveArrayTypeName)
	existing := c.typeByName[typeKey{ns: schema.OID, name: name}]
	if existing != nil && existing.IsDefined {
		moved, err := c.moveArrayTypeName(existing, name, schema.OID)
		if err != nil {
			return err
		}
		if !moved {
			return errDuplicateObject("type", name)
		}
		existing = nil
	}
	if existing != nil {
		if shellOwner := c.typeOwners[existing.OID]; shellOwner != "" && shellOwner != c.currentOwner() {
			return &Error{
				Code:    CodeInsufficientPrivilege,
				Message: fmt.Sprintf("must be owner of type %s", name),
			}
		}
	}

	// Parse params (DefElem list): subtype is required.
	// pg: src/backend/commands/typecmds.c — DefineRange (duplicate param detection)
	var subtypeOID uint32
	var hasCollation bool
	var rangeCollList *nodes.List
	var subtypeOpclass, canonical, subtypeDiff, multirangeTypeName string
	var subtypeOpclassDef, canonicalDef, subtypeDiffDef, multirangeTypeNameDef *nodes.DefElem
	seenParams := make(map[string]bool)
	if stmt.Params != nil {
		for _, item := range stmt.Params.Items {
			def, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			// An option given twice is refused when the second is read.
			// pg: src/backend/commands/typecmds.c — DefineRange (errorConflictingDefElem)
			if seenParams[def.Defname] {
				return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
			}
			seenParams[def.Defname] = true
			// Each attribute's value is read as it is met: the subtype as a
			// type name, the others as qualified names.
			// pg: src/backend/commands/define.c — defGetTypeName, defGetQualifiedName
			switch def.Defname {
			case "collation", "subtype_opclass", "canonical", "subtype_diff", "multirange_type_name":
				if _, err := defGetQualifiedName(def); err != nil {
					return err
				}
			}
			switch def.Defname {
			case "subtype":
				// Resolve the subtype, refusing a shell. A quoted name is
				// one name, as written: 'integer' is no type.
				// pg: src/backend/commands/typecmds.c — DefineRange (typenameTypeId)
				tn, err := defGetTypeName(def)
				if err != nil {
					return err
				}
				oid, err := c.typenameTypeID(tn)
				if err != nil {
					return err
				}
				subtypeOID = oid
			case "collation":
				hasCollation = true
				if l, ok := def.Arg.(*nodes.List); ok {
					rangeCollList = l
				} else if tn, ok := def.Arg.(*nodes.TypeName); ok && tn.Names != nil {
					rangeCollList = tn.Names
				} else if s := defElemString(def); s != "" {
					rangeCollList = &nodes.List{Items: []nodes.Node{&nodes.String{Str: s}}}
				}
			case "subtype_opclass":
				subtypeOpclass = formatCatalogOptionName(def)
				subtypeOpclassDef = def
			case "canonical":
				canonical = formatCatalogOptionName(def)
				canonicalDef = def
			case "subtype_diff":
				subtypeDiff = formatCatalogOptionName(def)
				subtypeDiffDef = def
			case "multirange_type_name":
				multirangeTypeName = formatCatalogOptionName(def)
				multirangeTypeNameDef = def
			default:
				return &Error{
					Code:    CodeSyntaxError,
					Message: fmt.Sprintf("type attribute %q not recognized", def.Defname),
				}
			}
		}
	}

	// pg: src/backend/commands/typecmds.c — DefineRange (must have a subtype)
	if subtypeOID == 0 {
		return &Error{Code: CodeSyntaxError, Message: `type attribute "subtype" is required`}
	}

	// Validate subtype is not a pseudo-type.
	// pg: src/backend/commands/typecmds.c — DefineRange (line 1469)
	if st := c.typeByOID[subtypeOID]; st != nil && st.Type == 'p' {
		return errDatatypeMismatch(fmt.Sprintf("range subtype cannot be %s", st.TypeName))
	}

	// Compute alignment from subtype.
	// pg: src/backend/commands/typecmds.c — DefineRange (line 1520)
	align := byte('d') // default double alignment for range types
	if st := c.typeByOID[subtypeOID]; st != nil {
		if st.Align == 'd' {
			align = 'd'
		} else {
			align = 'i' // minimum is int alignment for ranges
		}
	}

	// Allocate OIDs (reuse shell OID when completing a shell type) and validate
	// support functions before mutating catalog state.
	typeOID := c.oidGen.Next()
	if existing != nil {
		typeOID = existing.OID
	}
	var subtypeOpclassOID, canonicalOID, subtypeDiffOID uint32
	if subtypeOpclassDef != nil && subtypeOpclass != "" {
		opcSchema, opcName := splitDefElemQualifiedName(subtypeOpclassDef)
		if opcName == "" {
			return errUndefinedObject("operator class", subtypeOpclass+" for access method btree")
		}
		btreeAM := c.accessMethodByName["btree"]
		opcRef := opClassRef{schema: opcSchema, name: opcName, typeOID: subtypeOID}
		if err := c.validateIndexOpClass(opcRef, btreeAM); err != nil {
			return err
		}
		if btreeAM != nil {
			subtypeOpclassOID = c.resolveOpClassOID(opcRef, btreeAM.OID)
		}
	} else {
		defaultOpcOID, ok := c.resolveDefaultBtreeOpClass(subtypeOID)
		if !ok {
			return &Error{
				Code:    CodeUndefinedObject,
				Message: fmt.Sprintf("data type %s has no default operator class for access method \"btree\"", c.formatType(subtypeOID, -1)),
			}
		}
		subtypeOpclassOID = defaultOpcOID
	}
	// The collation is checked after the operator class: a subtype that is
	// not collatable refuses one before it is looked up.
	// pg: src/backend/commands/typecmds.c — DefineRange (type_is_collatable)
	var rangeCollSchema, rangeCollName string
	var rangeUserCollOID uint32
	if hasCollation {
		if st := c.typeByOID[subtypeOID]; st != nil && st.Collation == 0 && st.Category != 'S' {
			return &Error{Code: CodeWrongObjectType, Message: "range collation specified but subtype does not support collation"}
		}
		if rangeCollList != nil {
			var cerr error
			rangeCollSchema, _ = qualifiedName(rangeCollList)
			rangeCollName, rangeUserCollOID, cerr = c.resolveCollationList(rangeCollList)
			if cerr != nil {
				return cerr
			}
			if rangeUserCollOID != 0 && rangeCollSchema == "" {
				for _, s := range c.schemas {
					if s != nil {
						if uc := s.Collations[rangeCollName]; uc != nil && uc.OID == rangeUserCollOID {
							rangeCollSchema = s.Name
							break
						}
					}
				}
			} else if rangeUserCollOID == 0 && rangeCollSchema == "pg_catalog" {
				rangeCollSchema = ""
			}
		}
	}

	// A canonical function takes the range, so it needs a shell the range
	// fills. Before 13 the range makes the shell then, which no function
	// takes yet.
	// pg: src/backend/commands/typecmds.c — DefineRange (findRangeCanonicalFunction)
	if canonicalDef != nil && canonical != "" {
		if existing == nil {
			if c.release.rangeCanonicalShellRequired {
				return errInvalidObjectDefinition("cannot specify a canonical function without a pre-created shell type")
			}
			return &Error{
				Code:    CodeUndefinedFunction,
				Message: fmt.Sprintf("function %s(%s) does not exist", canonical, name),
			}
		}
		var resolved string
		resolved, canonicalOID, err = c.resolveRoutineRef(canonicalDef, []uint32{typeOID}, typeOID, name)
		if err != nil {
			return err
		}
		if bp := c.procByOID[canonicalOID]; bp != nil && bp.Volatile != 'i' && !c.volatilityUnknown(canonicalOID) {
			return errInvalidObjectDefinition("range canonical function must be immutable")
		}
		canonical = resolved
	}
	if subtypeDiffDef != nil && subtypeDiff != "" {
		var resolved string
		resolved, subtypeDiffOID, err = c.resolveRoutineRef(subtypeDiffDef, []uint32{subtypeOID, subtypeOID}, FLOAT8OID, "double precision")
		if err != nil {
			return err
		}
		if bp := c.procByOID[subtypeDiffOID]; bp != nil && bp.Volatile != 'i' && !c.volatilityUnknown(subtypeDiffOID) {
			return errInvalidObjectDefinition("range subtype diff function must be immutable")
		}
		subtypeDiff = resolved
	}
	mrSchemaObj := schema
	multirangeName := makeMultirangeTypeName(name)
	explicitMultirangeName := ""
	if multirangeTypeNameDef != nil && multirangeTypeName != "" {
		mrSchema, mrName := splitDefElemQualifiedName(multirangeTypeNameDef)
		if mrName == "" {
			return errInvalidParameterValue("multirange_type_name cannot be empty")
		}
		mrSchemaObj, err = c.creationSchema(mrSchema)
		if err != nil {
			return err
		}
		multirangeName = mrName
		explicitMultirangeName = mrName
	}
	// PostgreSQL creates the range, the multirange, the range's array and
	// the multirange's array in turn, and its lookups do not find a type
	// the statement created until moveArrayTypeName makes the statement's
	// changes visible: a name one of them took may be picked again for the
	// next, which pg_type's unique index refuses. A shell the range fills
	// keeps its name visible, and TypeCreate refuses to fill a shell with
	// the multirange or an array, whose OIDs are assigned already. The names
	// are settled here, before anything is registered, so a refusal leaves
	// no part of the range behind.
	// pg: src/backend/commands/typecmds.c — DefineRange
	// pg: src/backend/catalog/pg_type.c — TypeCreate, makeMultirangeTypeName
	sameSchema := mrSchemaObj.OID == schema.OID
	unseen := createdTypeName(name, existing)
	var seen []string
	old := c.typeByName[typeKey{ns: mrSchemaObj.OID, name: multirangeName}]
	switch {
	case explicitMultirangeName == "":
		// A generated name is never the range's own.
		if old != nil {
			return errDuplicateObject("type", multirangeName)
		}
	case sameSchema && multirangeName == name:
		if existing != nil {
			return errShellOID()
		}
		return errTypeNameIndex()
	case old != nil && old.IsDefined:
		var mrUnseen []string
		if sameSchema {
			mrUnseen = unseen
		}
		moved, err := c.moveArrayTypeName(old, multirangeName, mrSchemaObj.OID, mrUnseen...)
		if err != nil {
			return err
		}
		if !moved {
			return errDuplicateObject("type", multirangeName)
		}
		seen, unseen = unseen, nil
	case old != nil:
		if err := c.checkShellOwner(old); err != nil {
			return err
		}
		return errShellOID()
	}
	if sameSchema {
		unseen = append(unseen, multirangeName)
	}
	arrayTypeName, err := c.makeArrayTypeName(name, schema.OID, unseen, seen)
	if err != nil {
		return err
	}
	if slices.Contains(unseen, arrayTypeName) {
		return errTypeNameIndex()
	}
	unseen = append(unseen, arrayTypeName)
	// The multirange's array is named where the range is and put where the
	// multirange is.
	multirangeArrayName, err := c.makeArrayTypeName(multirangeName, schema.OID, unseen, seen)
	if err != nil {
		return err
	}
	if !sameSchema {
		unseen = []string{multirangeName}
		if old := c.typeByName[typeKey{ns: mrSchemaObj.OID, name: multirangeArrayName}]; old != nil {
			if old.IsDefined {
				return errDuplicateObject("type", multirangeArrayName)
			}
			if err := c.checkShellOwner(old); err != nil {
				return err
			}
			return errShellOID()
		}
	}
	if slices.Contains(unseen, multirangeArrayName) {
		return errTypeNameIndex()
	}
	// The range's constructors, and the multirange's, are made in the
	// range's schema once the types are: a routine of the same name and
	// argument types there refuses them. The multirange's take the range,
	// which only a shell the range fills may have been given already, and
	// an array of it, which nothing has been.
	// pg: src/backend/commands/typecmds.c — makeRangeConstructors, makeMultirangeConstructors
	// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
	type constructor struct {
		name string
		args []uint32
	}
	constructors := []constructor{{name, []uint32{subtypeOID, subtypeOID}}, {name, []uint32{subtypeOID, subtypeOID, TEXTOID}}}
	if c.release.multirangeConstructors {
		constructors = append(constructors, constructor{multirangeName, nil}, constructor{multirangeName, []uint32{typeOID}})
	}
	for _, ctor := range constructors {
		if c.procWithArgs(schema.OID, ctor.name, ctor.args) != nil {
			return &Error{Code: CodeDuplicateFunction, Message: fmt.Sprintf("function %q already exists with same argument types", ctor.name)}
		}
	}

	arrayOID := c.oidGen.Next()
	if rangeUserCollOID != 0 {
		c.recordDependency('t', typeOID, 0, 'L', rangeUserCollOID, 0, DepNormal)
	}

	c.recordTypeOwner(typeOID)
	c.recordTypeOwner(arrayOID)
	// Register or upgrade the range type.
	if existing != nil {
		existing.Len = -1
		existing.ByVal = false
		existing.Type = 'r'
		existing.Category = 'R'
		existing.IsDefined = true
		existing.Delim = ','
		existing.Array = arrayOID
		existing.Align = align
		existing.Storage = 'x'
		existing.TypeMod = -1
	} else {
		rangeType := &BuiltinType{
			OID:       typeOID,
			TypeName:  name,
			Namespace: schema.OID,
			Len:       -1,
			ByVal:     false,
			Type:      'r',
			Category:  'R',
			IsDefined: true,
			Delim:     ',',
			Array:     arrayOID,
			Align:     align,
			Storage:   'x',
			TypeMod:   -1,
		}
		c.typeByOID[typeOID] = rangeType
		c.typeByName[typeKey{ns: schema.OID, name: name}] = rangeType
	}

	// Auto-create multirange type and its array type (PG14+), aligned as
	// the range is.
	// pg: src/backend/commands/typecmds.c — DefineRange (multirange auto-creation)
	multirangeOID := c.oidGen.Next()
	multirangeArrayOID := c.oidGen.Next()

	multirangeType := &BuiltinType{
		OID:       multirangeOID,
		TypeName:  multirangeName,
		Namespace: mrSchemaObj.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'm', // TYPTYPE_MULTIRANGE
		Category:  'R',
		IsDefined: true,
		Delim:     ',',
		Array:     multirangeArrayOID,
		Align:     align,
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[multirangeOID] = multirangeType
	c.typeByName[typeKey{ns: mrSchemaObj.OID, name: multirangeName}] = multirangeType
	c.recordTypeOwner(multirangeOID)

	// Register array type.
	arrayType := &BuiltinType{
		OID:       arrayOID,
		TypeName:  arrayTypeName,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      typeOID,
		Align:     align,
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[arrayOID] = arrayType
	c.typeByName[typeKey{ns: schema.OID, name: arrayType.TypeName}] = arrayType

	multirangeArrayType := &BuiltinType{
		OID:       multirangeArrayOID,
		TypeName:  multirangeArrayName,
		Namespace: mrSchemaObj.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      multirangeOID,
		Align:     align,
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[multirangeArrayOID] = multirangeArrayType
	c.typeByName[typeKey{ns: mrSchemaObj.OID, name: multirangeArrayName}] = multirangeArrayType
	c.recordTypeOwner(multirangeArrayOID)

	// Store range metadata.
	c.rangeTypes[typeOID] = &RangeType{
		OID:               typeOID,
		Name:              name,
		Namespace:         schema.OID,
		SubTypeOID:        subtypeOID,
		ArrayOID:          arrayOID,
		MultirangeOID:     multirangeOID,
		CollationSchema:   rangeCollSchema,
		CollationName:     rangeCollName,
		UserCollationOID:  rangeUserCollOID,
		SubtypeOpclass:    subtypeOpclass,
		SubtypeOpclassOID: subtypeOpclassOID,
		Canonical:         canonical,
		CanonicalOID:      canonicalOID,
		SubtypeDiff:       subtypeDiff,
		SubtypeDiffOID:    subtypeDiffOID,
		MultirangeName:    explicitMultirangeName,
	}

	// Range depends on subtype and any configured operator class / support functions.
	c.recordDependency('t', typeOID, 0, 't', subtypeOID, 0, DepNormal)
	if subtypeOpclassOID != 0 {
		c.recordDependency('t', typeOID, 0, 'o', subtypeOpclassOID, 0, DepNormal)
	}
	if canonicalOID != 0 {
		c.recordDependency('t', typeOID, 0, 'f', canonicalOID, 0, DepNormal)
	}
	if subtypeDiffOID != 0 {
		c.recordDependency('t', typeOID, 0, 'f', subtypeDiffOID, 0, DepNormal)
	}
	// Multirange is an internal companion of its range type.
	c.recordDependency('t', multirangeOID, 0, 't', typeOID, 0, DepInternal)

	c.makeRangeConstructors(schema, name, typeOID, subtypeOID)
	if c.release.multirangeConstructors {
		c.makeMultirangeConstructors(schema, multirangeName, multirangeOID, typeOID, arrayOID)
	}
	return nil
}

// makeRangeConstructors makes the two functions that build a value of the
// range rangeOID from its bounds, and the bounds' inclusivity: name(subtype,
// subtype) and name(subtype, subtype, text), in the range's schema.
//
// pg: src/backend/commands/typecmds.c — makeRangeConstructors
func (c *Catalog) makeRangeConstructors(schema *Schema, name string, rangeOID, subtypeOID uint32) {
	c.makeTypeConstructor(schema, name, rangeOID, rangeOID, []uint32{subtypeOID, subtypeOID}, "range_constructor2", false, 0)
	c.makeTypeConstructor(schema, name, rangeOID, rangeOID, []uint32{subtypeOID, subtypeOID, TEXTOID}, "range_constructor3", false, 0)
}

// makeMultirangeConstructors makes the three functions that build a value
// of the multirange multirangeOID: name(), name(range) and name(VARIADIC
// range[]), named for the multirange and put in the range's schema.
//
// pg: src/backend/commands/typecmds.c — makeMultirangeConstructors
func (c *Catalog) makeMultirangeConstructors(schema *Schema, name string, multirangeOID, rangeOID, rangeArrayOID uint32) {
	c.makeTypeConstructor(schema, name, multirangeOID, multirangeOID, nil, "multirange_constructor0", true, 0)
	c.makeTypeConstructor(schema, name, multirangeOID, multirangeOID, []uint32{rangeOID}, "multirange_constructor1", true, 0)
	c.makeTypeConstructor(schema, name, multirangeOID, multirangeOID, []uint32{rangeArrayOID}, "multirange_constructor2", true, rangeOID)
}

// makeTypeConstructor makes one constructor of the type typeOID: an
// immutable, parallel safe function of the internal language that returns
// ret, owned by the bootstrap superuser, with no ACL. It depends
// internally on the type, so it goes when the type goes, a DROP FUNCTION
// refuses it, and neither pg_dump nor Bytebase's sync lists it: the type's
// CREATE makes it again. variadic, when not 0, makes its one argument a
// VARIADIC array of that element type.
//
// pg: src/backend/commands/typecmds.c — makeRangeConstructors, makeMultirangeConstructors
// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
func (c *Catalog) makeTypeConstructor(schema *Schema, name string, typeOID, ret uint32, args []uint32, prosrc string, strict bool, variadic uint32) {
	if args == nil {
		args = []uint32{}
	}
	procOID := c.oidGen.Next()
	bp := &BuiltinProc{
		OID:      procOID,
		Name:     name,
		Kind:     PROKIND_FUNCTION,
		IsStrict: strict,
		Volatile: 'i',
		Parallel: 's',
		Variadic: variadic,
		NArgs:    int16(len(args)),
		RetType:  ret,
		ArgTypes: args,
	}
	up := &UserProc{
		OID:           procOID,
		Name:          name,
		Schema:        schema,
		Kind:          PROKIND_FUNCTION,
		ArgTypes:      args,
		RetType:       ret,
		Volatile:      'i',
		Parallel:      's',
		IsStrict:      strict,
		Language:      "internal",
		Body:          prosrc,
		constructorOf: typeOID,
	}
	if variadic != 0 {
		bp.ArgModes, bp.AllArgTypes = []byte{'v'}, slices.Clone(args)
		up.ArgModes, up.AllArgTypes = []byte{'v'}, slices.Clone(args)
	}
	c.procByOID[procOID] = bp
	c.procByName[name] = append(c.procByName[name], bp)
	c.userProcs[procOID] = up
	c.recordDependency('f', procOID, 0, 't', typeOID, 0, DepInternal)
}

// typeConstructors returns the constructor functions of bt and of the
// types made with it (its multirange), which go with it.
func (c *Catalog) typeConstructors(bt *BuiltinType) []uint32 {
	family := map[uint32]bool{}
	for _, oid := range c.typeFamilyOIDs(bt) {
		family[oid] = true
	}
	var out []uint32
	for oid, up := range c.userProcs {
		if up.constructorOf != 0 && family[up.constructorOf] {
			out = append(out, oid)
		}
	}
	slices.Sort(out)
	return out
}

// RangeInfo returns the range metadata for the given type OID, or nil.
func (c *Catalog) RangeInfo(typeOID uint32) *RangeType {
	return c.rangeTypes[typeOID]
}

const maxPGIdentifierBytes = 63

func clipUTF8Bytes(s string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	n := 0
	for i := range s {
		if i > maxBytes {
			break
		}
		n = i
	}
	return s[:n]
}

// makeMultirangeTypeName mirrors PostgreSQL's makeMultirangeTypeName: replaces
// the first occurrence of "range" with "multirange" or appends "_multirange",
// clipping within PG's 63-byte identifier limit on a UTF-8 boundary.
func makeMultirangeTypeName(rangeTypeName string) string {
	const suffix = "_multirange"
	if idx := strings.Index(rangeTypeName, "range"); idx >= 0 {
		return clipUTF8Bytes(rangeTypeName[:idx]+"multirange"+rangeTypeName[idx+len("range"):], maxPGIdentifierBytes)
	}
	return clipUTF8Bytes(rangeTypeName, maxPGIdentifierBytes-len(suffix)) + suffix
}

func (c *Catalog) resolveDefaultBtreeOpClass(subtypeOID uint32) (uint32, bool) {
	btreeAM := c.accessMethodByName["btree"]
	if btreeAM == nil {
		return 0, false
	}
	if opc := c.opClassByKey[opClassKey{amOID: btreeAM.OID, typeOID: subtypeOID}]; opc != nil {
		return opc.OID, true
	}
	if baseOID := c.getBaseType(subtypeOID); baseOID != subtypeOID {
		if opc := c.opClassByKey[opClassKey{amOID: btreeAM.OID, typeOID: baseOID}]; opc != nil {
			return opc.OID, true
		}
	}
	for key, types := range builtinOpClasses {
		if key[0] != "btree" || strings.HasSuffix(key[1], "_pattern_ops") || key[1] == "record_image_ops" {
			continue
		}
		for _, opcType := range types {
			if c.opClassAcceptsType(subtypeOID, opcType) {
				return 0, true
			}
		}
	}
	return 0, false
}

// ---------------------------------------------------------------------------
// Base types (CREATE TYPE name / CREATE TYPE name (...))
// pg: src/backend/commands/typecmds.c — DefineType
// ---------------------------------------------------------------------------

// DefineType creates a new base type.
//
// Two-phase protocol:
//  1. Shell type (no parameters): creates an undefined shell entry.
//  2. Full definition (with parameters): requires existing shell type, parses
//     params, looks up I/O functions, registers the complete type + array type.
//
// pg: src/backend/commands/typecmds.c — DefineType
func (c *Catalog) DefineType(stmt *nodes.DefineStmt) (retErr error) {
	schemaName, name := qualifiedName(stmt.Defnames)

	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}

	// Look to see if type already exists.
	// pg: src/backend/commands/typecmds.c — DefineType (line 238-254)
	existing := c.typeByName[typeKey{ns: schema.OID, name: name}]
	if existing != nil && existing.IsDefined {
		// If it's a defined auto-generated array type, rename it out of the way.
		moved, err := c.moveArrayTypeName(existing, name, schema.OID)
		if err != nil {
			return err
		}
		if !moved {
			return errDuplicateObject("type", name)
		}
		existing = nil
	}

	// If parameterless CREATE TYPE, make a shell type.
	// pg: src/backend/commands/typecmds.c — DefineType (line 260-269)
	if stmt.Definition == nil || len(stmt.Definition.Items) == 0 {
		if existing != nil {
			return &Error{
				Code:    CodeDuplicateObject,
				Message: fmt.Sprintf("type \"%s\" already exists", name),
			}
		}
		c.makeShellType(schema, name)
		return nil
	}

	// Full definition: it fills the shell type its I/O functions were made
	// for. Before 13 a missing one is made here, and no function takes it.
	// pg: src/backend/commands/typecmds.c — DefineType
	if existing == nil && c.release.baseTypeShellRequired {
		return &Error{
			Code:    CodeDuplicateObject,
			Message: fmt.Sprintf("type \"%s\" does not exist", name),
		}
	}

	// Each attribute is taken once, then read, so that LIKE gives way to
	// the attributes written beside it wherever it stands.
	// pg: src/backend/commands/typecmds.c — DefineType
	defs := map[string]*nodes.DefElem{}
	for _, item := range stmt.Definition.Items {
		def, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		key := def.Defname
		switch key {
		case "analyse":
			key = "analyze"
		case "subscript":
			if !c.release.typeSubscripting {
				key = ""
			}
		case "like", "internallength", "input", "output", "receive", "send", "typmod_in", "typmod_out", "analyze",
			"category", "preferred", "delimiter", "element", "default", "passedbyvalue", "alignment", "storage", "collatable":
		default:
			key = ""
		}
		if key == "" {
			// A WARNING, for backward compatibility.
			c.addWarning(CodeSyntaxError, fmt.Sprintf("type attribute \"%s\" not recognized", def.Defname))
			continue
		}
		if defs[key] != nil {
			return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
		}
		defs[key] = def
	}

	var (
		internalLength int16 = -1  // variable-length
		category       byte  = 'U' // TYPCATEGORY_USER
		preferred      bool
		delimiter      byte = ',' // DEFAULT_TYPDELIM
		elemType       uint32
		byValue        bool
		alignment      byte = 'i' // TYPALIGN_INT
		storage        byte = 'p' // TYPSTORAGE_PLAIN
		collation      uint32
	)
	names := map[string]*nodes.List{}
	if def := defs["like"]; def != nil {
		tn, err := defGetTypeName(def)
		if err != nil {
			return err
		}
		likeOID, _, err := c.resolveTypeName(tn)
		if err != nil {
			return err
		}
		if lt := c.typeByOID[likeOID]; lt != nil {
			// pg: src/backend/parser/parse_type.c — typenameType
			if !lt.IsDefined {
				return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type \"%s\" is only a shell", lt.TypeName)}
			}
			internalLength = lt.Len
			byValue = lt.ByVal
			alignment = lt.Align
			storage = lt.Storage
		}
	}
	if def := defs["internallength"]; def != nil {
		if internalLength, err = defGetTypeLength(def); err != nil {
			return err
		}
	}
	for _, key := range []string{"input", "output", "receive", "send", "typmod_in", "typmod_out", "analyze", "subscript"} {
		if def := defs[key]; def != nil {
			if names[key], err = defGetQualifiedName(def); err != nil {
				return err
			}
		}
	}
	if def := defs["category"]; def != nil {
		s, err := defGetStringValue(def)
		if err != nil {
			return err
		}
		// Its first byte, the terminator of an empty string included, must
		// be printable ASCII.
		category = 0
		if *s != "" {
			category = (*s)[0]
		}
		if category < 32 || category > 126 {
			return errInvalidParameterValue(fmt.Sprintf("invalid type category \"%s\": must be simple ASCII", *s))
		}
	}
	if def := defs["preferred"]; def != nil {
		if preferred, err = defGetBoolean(def); err != nil {
			return err
		}
	}
	if def := defs["delimiter"]; def != nil {
		s, err := defGetStringValue(def)
		if err != nil {
			return err
		}
		delimiter = 0
		if *s != "" {
			delimiter = (*s)[0]
		}
	}
	if def := defs["element"]; def != nil {
		tn, err := defGetTypeName(def)
		if err != nil {
			return err
		}
		if elemType, err = c.typenameTypeID(tn); err != nil {
			return err
		}
		// Disallow arrays of pseudotypes.
		if et := c.typeByOID[elemType]; et != nil && et.Type == 'p' {
			return errDatatypeMismatch(fmt.Sprintf("array element type cannot be %s", c.formatType(elemType, -1)))
		}
	}
	if def := defs["default"]; def != nil {
		if _, err := defGetStringValue(def); err != nil {
			return err
		}
	}
	if def := defs["passedbyvalue"]; def != nil {
		if byValue, err = defGetBoolean(def); err != nil {
			return err
		}
	}
	if def := defs["alignment"]; def != nil {
		s, err := defGetStringValue(def)
		if err != nil {
			return err
		}
		// An unquoted name has been read as a type name, so the names the
		// grammar gives the types are taken too.
		switch strings.ToLower(*s) {
		case "double", "float8", "pg_catalog.float8":
			alignment = 'd'
		case "int4", "pg_catalog.int4":
			alignment = 'i'
		case "int2", "pg_catalog.int2":
			alignment = 's'
		case "char", "pg_catalog.bpchar":
			alignment = 'c'
		default:
			return errInvalidParameterValue(fmt.Sprintf("alignment \"%s\" not recognized", *s))
		}
	}
	if def := defs["storage"]; def != nil {
		if storage, err = typeStorage(def); err != nil {
			return err
		}
	}
	if def := defs["collatable"]; def != nil {
		collatable, err := defGetBoolean(def)
		if err != nil {
			return err
		}
		if collatable {
			collation = DEFAULT_COLLATION_OID
		}
	}

	if names["input"] == nil {
		return errInvalidObjectDefinition("type input function must be specified")
	}
	if names["output"] == nil {
		return errInvalidObjectDefinition("type output function must be specified")
	}
	if names["typmod_in"] == nil && names["typmod_out"] != nil {
		return errInvalidObjectDefinition("type modifier output function is useless without a type modifier input function")
	}

	// The support functions, which a shell this statement makes cannot be
	// taken by: its output function is missing.
	// pg: src/backend/commands/typecmds.c — findTypeInputFunction etc.
	var typoid uint32
	if existing != nil {
		typoid = existing.OID
	}
	// The functions taking or returning opaque that the type's take the
	// type, cstring or it, once the type is made (before 13).
	retypes := &opaqueRetypes{args: map[*BuiltinProc]bool{}}
	input, err := c.findTypeInputFunction(names["input"], typoid, retypes)
	if err != nil {
		return err
	}
	// Before 13 the shell is made here, which only an output function
	// taking opaque, made to take it, takes.
	// pg: src/backend/commands/typecmds.c:265 (REL_12_22) — DefineType (TypeShellMake)
	if existing == nil && c.release.opaquePseudoType {
		if opaque, oerr := c.lookupFuncName(names["output"], []uint32{OPAQUEOID}, true); oerr == nil && opaque != nil {
			existing = c.makeShellType(schema, name)
			typoid = existing.OID
			defer func() {
				if retErr != nil {
					c.dropMadeShellType(schema, existing)
				}
			}()
		}
	}
	if existing == nil {
		return &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("function %s(%s) does not exist",
			nameListToString(names["output"]), quoteIdentifier(name))}
	}
	output, err := c.findTypeOutputFunction(names["output"], typoid, retypes)
	if err != nil {
		return err
	}
	var receive, send, typmodin, typmodout, analyze, subscript *BuiltinProc
	if names["receive"] != nil {
		if receive, err = c.findTypeReceiveFunction(names["receive"], typoid); err != nil {
			return err
		}
	}
	if names["send"] != nil {
		if send, err = c.findTypeSendFunction(names["send"], typoid); err != nil {
			return err
		}
	}
	// Before 13 the I/O functions' results are checked once all four are
	// found.
	// pg: src/backend/commands/typecmds.c — DefineType (12)
	if !c.release.baseTypeShellRequired {
		for _, check := range []struct {
			proc *BuiltinProc
			key  string
			typ  uint32
		}{{input, "input", typoid}, {output, "output", CSTRINGOID}, {receive, "receive", typoid}, {send, "send", BYTEAOID}} {
			// An input or output function that returns opaque is made to
			// return the type or cstring.
			// pg: src/backend/commands/typecmds.c:454 (REL_12_22) — DefineType
			if check.key == "input" || check.key == "output" {
				if retype := c.retypeOpaqueResult(check.proc, nameListToString(names[check.key]), check.typ); retype != nil {
					retypes.fns = append(retypes.fns, retype)
					continue
				}
			}
			if err := c.checkTypeFunctionResult(check.proc, "type "+check.key+" function", names[check.key], check.typ); err != nil {
				return err
			}
		}
	}
	if names["typmod_in"] != nil {
		if typmodin, err = c.findTypeTypmodinFunction(names["typmod_in"]); err != nil {
			return err
		}
	}
	if names["typmod_out"] != nil {
		if typmodout, err = c.findTypeTypmodoutFunction(names["typmod_out"]); err != nil {
			return err
		}
	}
	if names["analyze"] != nil {
		if analyze, err = c.findTypeAnalyzeFunction(names["analyze"]); err != nil {
			return err
		}
	}
	// An ELEMENT with no SUBSCRIPT subscripts as raw_array_subscript_handler
	// does, which needs a fixed-length type passed by reference over a
	// fixed-length element.
	// pg: src/backend/commands/typecmds.c — DefineType
	var subscriptOID uint32
	if names["subscript"] != nil {
		if subscript, err = c.findTypeSubscriptingFunction(names["subscript"]); err != nil {
			return err
		}
		subscriptOID = subscript.OID
	} else if elemType != 0 && c.release.typeSubscripting {
		if et := c.typeByOID[elemType]; internalLength <= 0 || byValue || et == nil || et.Len <= 0 {
			return errInvalidParameterValue("element type cannot be specified without a subscripting function")
		}
		subscriptOID = rawArraySubscriptHandler
	}

	// The representation must be one PostgreSQL can store.
	// pg: src/backend/catalog/pg_type.c — TypeCreate
	if err := checkTypeRepresentation(internalLength, byValue, alignment, storage); err != nil {
		return err
	}

	// pg: src/backend/catalog/pg_type.c — TypeCreate (shell ownership check)
	if shellOwner := c.typeOwners[existing.OID]; shellOwner != "" && shellOwner != c.currentOwner() {
		return &Error{
			Code:    CodeInsufficientPrivilege,
			Message: fmt.Sprintf("must be owner of type %s", name),
		}
	}

	// The type fills a shell, whose name PostgreSQL's lookups still find.
	arrayTypeName, err := c.newArrayTypeName(name, schema.OID)
	if err != nil {
		return err
	}

	// Allocate array OID.
	arrayOID := c.oidGen.Next()

	// Update shell type to full type.
	// pg: src/backend/commands/typecmds.c — TypeCreate (line 572-604)
	existing.Len = internalLength
	existing.ByVal = byValue
	existing.Type = 'b' // TYPTYPE_BASE
	existing.Category = category
	existing.IsPreferred = preferred
	existing.IsDefined = true
	existing.Delim = delimiter
	for _, retype := range retypes.fns {
		retype()
	}
	existing.Input = input.OID
	existing.Output = output.OID
	existing.Receive = procOID(receive)
	existing.Send = procOID(send)
	existing.ModIn = procOID(typmodin)
	existing.ModOut = procOID(typmodout)
	existing.Analyze = procOID(analyze)
	existing.Subscript = subscriptOID
	existing.Elem = elemType
	existing.Array = arrayOID
	existing.Align = alignment
	existing.Storage = storage
	existing.TypeMod = -1
	existing.Collation = collation

	// Array alignment: must be at least TYPALIGN_INT.
	// pg: src/backend/commands/typecmds.c — DefineType (line 613)
	arrayAlign := alignment
	if arrayAlign != 'd' {
		arrayAlign = 'i'
	}

	arrayType := &BuiltinType{
		OID:       arrayOID,
		TypeName:  arrayTypeName,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     delimiter,
		Elem:      existing.OID,
		Align:     arrayAlign,
		Storage:   'x', // TYPSTORAGE_EXTENDED
		TypeMod:   -1,
		ModIn:     existing.ModIn,
		ModOut:    existing.ModOut,
		Collation: collation,
	}
	c.typeByOID[arrayOID] = arrayType
	c.typeByName[typeKey{ns: schema.OID, name: arrayTypeName}] = arrayType
	c.recordTypeOwner(existing.OID)
	c.recordTypeOwner(arrayOID)
	return nil
}

// AlterTypeStmt changes what ALTER TYPE ... SET may change of a base type:
// its storage and its support functions other than input and output. The
// type's implicit array takes its typmod functions, and the domains over it
// its storage, send and analyze functions.
//
// pg: src/backend/commands/typecmds.c — AlterType, AlterTypeRecurse
func (c *Catalog) AlterTypeStmt(stmt *nodes.AlterTypeStmt) error {
	schemaName, name := qualifiedName(stmt.TypeName)
	var bt *BuiltinType
	if schemaName != "" {
		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return err
		}
		bt = c.namedType(schema.OID, name)
	} else {
		for _, nsOID := range c.searchPathWithCatalog() {
			if found := c.namedType(nsOID, name); found != nil {
				bt = found
				break
			}
		}
	}
	if bt == nil {
		return errUndefinedType(name)
	}
	// pg: src/backend/parser/parse_type.c — typenameType
	if !bt.IsDefined {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type \"%s\" is only a shell", writtenName(schemaName, name))}
	}

	// The options are read in order, each checked as it is read.
	type update struct {
		set bool
		oid uint32
	}
	var storageSet bool
	var storage byte
	var receive, send, typmodin, typmodout, analyze, subscript update
	var options []nodes.Node
	if stmt.Options != nil {
		options = stmt.Options.Items
	}
	for _, item := range options {
		def, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		// A function option without a value (NONE) removes the function.
		find := func(target *update, lookup func(*nodes.List) (*BuiltinProc, error)) error {
			*target = update{set: true}
			if def.Arg == nil {
				return nil
			}
			names, err := defGetQualifiedName(def)
			if err != nil {
				return err
			}
			proc, err := lookup(names)
			if err != nil {
				return err
			}
			target.oid = proc.OID
			return nil
		}
		var err error
		switch def.Defname {
		case "storage":
			if storage, err = typeStorage(def); err != nil {
				return err
			}
			// A type that is not varlena keeps PLAIN, and one that has
			// left PLAIN cannot go back to it.
			if storage != 'p' && bt.Len != -1 {
				return errInvalidObjectDefinition("fixed-size types must have storage PLAIN")
			}
			if storage == 'p' && bt.Storage != 'p' {
				return errInvalidObjectDefinition("cannot change type's storage to PLAIN")
			}
			storageSet = true
		case "receive":
			err = find(&receive, func(names *nodes.List) (*BuiltinProc, error) { return c.findTypeReceiveFunction(names, bt.OID) })
		case "send":
			err = find(&send, func(names *nodes.List) (*BuiltinProc, error) { return c.findTypeSendFunction(names, bt.OID) })
		case "typmod_in":
			err = find(&typmodin, c.findTypeTypmodinFunction)
		case "typmod_out":
			err = find(&typmodout, c.findTypeTypmodoutFunction)
		case "analyze":
			err = find(&analyze, c.findTypeAnalyzeFunction)
		case "subscript":
			if !c.release.typeSubscripting {
				return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("type attribute \"%s\" not recognized", def.Defname)}
			}
			err = find(&subscript, c.findTypeSubscriptingFunction)
		case "input", "output", "internallength", "passedbyvalue", "alignment", "like", "category",
			"preferred", "default", "element", "delimiter", "collatable":
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("type attribute \"%s\" cannot be changed", def.Defname)}
		default:
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("type attribute \"%s\" not recognized", def.Defname)}
		}
		if err != nil {
			return err
		}
	}

	// Only a plain base type may change, not an array.
	if bt.Type != 'b' || c.isImplicitArray(bt) {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%s is not a base type", c.formatType(bt.OID, -1))}
	}

	// A built-in type is shared by every catalog, so it is written as this
	// catalog's copy.
	var recurse func(t *BuiltinType, array bool)
	recurse = func(t *BuiltinType, array bool) {
		t = c.ownType(t)
		if storageSet && !array {
			t.Storage = storage
		}
		for _, u := range []struct {
			update
			field *uint32
		}{{receive, &t.Receive}, {send, &t.Send}, {typmodin, &t.ModIn}, {typmodout, &t.ModOut}, {analyze, &t.Analyze}, {subscript, &t.Subscript}} {
			if u.set && (!array || u.field == &t.ModIn || u.field == &t.ModOut) {
				*u.field = u.oid
			}
		}
		if array {
			return
		}
		// The implicit array takes the typmod functions.
		if arr := c.typeByOID[t.Array]; arr != nil && (typmodin.set || typmodout.set) {
			recurse(arr, true)
		}
		// A domain keeps domain_recv, no typmod functions and no subscripting.
		receive.set, typmodin.set, typmodout.set, subscript.set = false, false, false, false
		if !storageSet && !send.set && !analyze.set {
			return
		}
		for oid, dt := range c.domainTypes {
			if dt.BaseTypeOID == t.OID {
				if domain := c.typeByOID[oid]; domain != nil {
					recurse(domain, false)
				}
			}
		}
	}
	recurse(bt, false)
	return nil
}

// typeStorage reads a type's STORAGE.
//
// pg: src/backend/commands/typecmds.c — DefineType, AlterType
func typeStorage(def *nodes.DefElem) (byte, error) {
	s, err := defGetStringValue(def)
	if err != nil {
		return 0, err
	}
	switch strings.ToLower(*s) {
	case "plain":
		return 'p', nil
	case "external":
		return 'e', nil
	case "extended":
		return 'x', nil
	case "main":
		return 'm', nil
	}
	return 0, errInvalidParameterValue(fmt.Sprintf("storage \"%s\" not recognized", *s))
}

// defGetTypeLength reads INTERNALLENGTH: an integer, or VARIABLE for -1.
//
// pg: src/backend/commands/define.c — defGetTypeLength
func defGetTypeLength(def *nodes.DefElem) (int16, error) {
	switch v := def.Arg.(type) {
	case nil:
		return 0, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires a parameter", def.Defname)}
	case *nodes.Integer:
		return int16(v.Ival), nil
	case *nodes.Float:
		return 0, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires an integer value", def.Defname)}
	case *nodes.String:
		if strings.EqualFold(v.Str, "variable") {
			return -1, nil
		}
	case *nodes.TypeName:
		// The grammar may read VARIABLE as a type name.
		if strings.EqualFold(typeNameAsWritten(v), "variable") {
			return -1, nil
		}
	}
	s, _ := defGetStringValue(def)
	return 0, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("invalid argument for %s: \"%s\"", def.Defname, *s)}
}

// checkTypeRepresentation checks a base type's size, alignment and storage
// together: a size is positive, -1 (varlena) or -2 (cstring); a type passed
// by value is 1, 2, 4 or 8 bytes long and aligned to its size; a varlena is
// aligned to int4 or double and a cstring to char; and only a varlena may be
// stored other than PLAIN.
//
// pg: src/backend/catalog/pg_type.c — TypeCreate
func checkTypeRepresentation(size int16, byValue bool, align, storage byte) error {
	if size <= 0 && size != -1 && size != -2 {
		return errInvalidObjectDefinition(fmt.Sprintf("invalid type internal size %d", size))
	}
	if byValue {
		want, ok := map[int16]byte{1: 'c', 2: 's', 4: 'i', 8: 'd'}[size]
		if !ok {
			return errInvalidObjectDefinition(fmt.Sprintf("internal size %d is invalid for passed-by-value type", size))
		}
		if align != want {
			return errInvalidObjectDefinition(fmt.Sprintf("alignment \"%c\" is invalid for passed-by-value type of size %d", align, size))
		}
	} else if size == -1 && align != 'i' && align != 'd' || size == -2 && align != 'c' {
		return errInvalidObjectDefinition(fmt.Sprintf("alignment \"%c\" is invalid for variable-length type", align))
	}
	if storage != 'p' && size != -1 {
		return errInvalidObjectDefinition("fixed-size types must have storage PLAIN")
	}
	return nil
}

// findTypeInputFunction finds a base type's input function, which takes
// cstring, or cstring, oid and integer, but not both.
//
// pg: src/backend/commands/typecmds.c — findTypeInputFunction
func (c *Catalog) findTypeInputFunction(names *nodes.List, typoid uint32, retypes *opaqueRetypes) (*BuiltinProc, error) {
	proc, err := c.findTypeIOFunction(names, []uint32{CSTRINGOID, OIDOID, INT4OID}, "type input function")
	// Before 13, one taking opaque for cstring is found too, which is
	// ambiguous beside any other of the four forms, and is made to take
	// cstring.
	// pg: src/backend/commands/typecmds.c:1722 (REL_12_22) — findTypeInputFunction
	var refusal *Error
	if c.release.opaquePseudoType && !(errors.As(err, &refusal) && refusal.Code == CodeAmbiguousFunction) {
		one, oerr := c.lookupFuncName(names, []uint32{OPAQUEOID}, true)
		if oerr != nil {
			return nil, oerr
		}
		three, oerr := c.lookupFuncName(names, []uint32{OPAQUEOID, OIDOID, INT4OID}, true)
		if oerr != nil {
			return nil, oerr
		}
		opaque := cmp.Or(one, three)
		if opaque != nil && (proc != nil || one != nil && three != nil) {
			return nil, &Error{Code: CodeAmbiguousFunction, Message: fmt.Sprintf("type input function %s has multiple matches", nameListToString(names))}
		}
		if opaque != nil {
			retypes.argument(c, opaque, nameListToString(names), `"cstring"`, CSTRINGOID)
			proc, err = opaque, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return proc, c.checkTypeIOResult(proc, "type input function", names, typoid)
}

// findTypeOutputFunction finds a base type's output function, which takes
// the type.
//
// pg: src/backend/commands/typecmds.c — findTypeOutputFunction
func (c *Catalog) findTypeOutputFunction(names *nodes.List, typoid uint32, retypes *opaqueRetypes) (*BuiltinProc, error) {
	proc, err := c.findTypeSupportFunction(names, typoid)
	// Before 13, one taking opaque for the type is found next, and is made
	// to take the type; one the input function's lookup made take cstring
	// takes opaque no longer.
	// pg: src/backend/commands/typecmds.c:1795 (REL_12_22) — findTypeOutputFunction
	if proc == nil && c.release.opaquePseudoType {
		if opaque, oerr := c.lookupFuncName(names, []uint32{OPAQUEOID}, true); oerr == nil && opaque != nil && !retypes.args[opaque] {
			retypes.argument(c, opaque, nameListToString(names), c.FormatType(typoid, -1), typoid)
			proc, err = opaque, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return proc, c.checkTypeIOResult(proc, "type output function", names, CSTRINGOID)
}

// findTypeReceiveFunction finds a base type's receive function, which takes
// internal, or internal, oid and integer, but not both.
//
// pg: src/backend/commands/typecmds.c — findTypeReceiveFunction
func (c *Catalog) findTypeReceiveFunction(names *nodes.List, typoid uint32) (*BuiltinProc, error) {
	proc, err := c.findTypeIOFunction(names, []uint32{INTERNALOID, OIDOID, INT4OID}, "type receive function")
	if err != nil {
		return nil, err
	}
	return proc, c.checkTypeIOResult(proc, "type receive function", names, typoid)
}

// findTypeSendFunction finds a base type's send function, which takes the
// type.
//
// pg: src/backend/commands/typecmds.c — findTypeSendFunction
func (c *Catalog) findTypeSendFunction(names *nodes.List, typoid uint32) (*BuiltinProc, error) {
	proc, err := c.findTypeSupportFunction(names, typoid)
	if err != nil {
		return nil, err
	}
	return proc, c.checkTypeIOResult(proc, "type send function", names, BYTEAOID)
}

// findTypeTypmodinFunction finds a type's typmod input function, which
// takes cstring[] and returns integer.
//
// pg: src/backend/commands/typecmds.c — findTypeTypmodinFunction
func (c *Catalog) findTypeTypmodinFunction(names *nodes.List) (*BuiltinProc, error) {
	proc, err := c.findTypeSupportFunction(names, CSTRINGARRAYOID)
	if err != nil {
		return nil, err
	}
	return proc, c.checkTypeFunctionResult(proc, "typmod_in function", names, INT4OID)
}

// findTypeTypmodoutFunction finds a type's typmod output function, which
// takes integer and returns cstring.
//
// pg: src/backend/commands/typecmds.c — findTypeTypmodoutFunction
func (c *Catalog) findTypeTypmodoutFunction(names *nodes.List) (*BuiltinProc, error) {
	proc, err := c.findTypeSupportFunction(names, INT4OID)
	if err != nil {
		return nil, err
	}
	return proc, c.checkTypeFunctionResult(proc, "typmod_out function", names, CSTRINGOID)
}

// findTypeAnalyzeFunction finds a type's analyze function, which takes
// internal and returns boolean.
//
// pg: src/backend/commands/typecmds.c — findTypeAnalyzeFunction
func (c *Catalog) findTypeAnalyzeFunction(names *nodes.List) (*BuiltinProc, error) {
	proc, err := c.findTypeSupportFunction(names, INTERNALOID)
	if err != nil {
		return nil, err
	}
	return proc, c.checkTypeFunctionResult(proc, "type analyze function", names, BOOLOID)
}

// findTypeSubscriptingFunction finds a type's subscripting function, which
// takes and returns internal and is not array_subscript_handler, which only
// an implicit array type may have.
//
// pg: src/backend/commands/typecmds.c — findTypeSubscriptingFunction
func (c *Catalog) findTypeSubscriptingFunction(names *nodes.List) (*BuiltinProc, error) {
	proc, err := c.findTypeSupportFunction(names, INTERNALOID)
	if err != nil {
		return nil, err
	}
	if err := c.checkTypeFunctionResult(proc, "type subscripting function", names, INTERNALOID); err != nil {
		return nil, err
	}
	if proc.OID == arraySubscriptHandler {
		return nil, errInvalidObjectDefinition(fmt.Sprintf("user-defined types cannot use subscripting function %s", nameListToString(names)))
	}
	return proc, nil
}

// findTypeSupportFunction finds the function of names that takes arg alone.
//
// pg: src/backend/parser/parse_func.c — LookupFuncName
func (c *Catalog) findTypeSupportFunction(names *nodes.List, arg uint32) (*BuiltinProc, error) {
	proc, err := c.lookupFuncName(names, []uint32{arg}, true)
	if err == nil && proc == nil {
		err = c.errTypeFunctionMissing(names, arg)
	}
	return proc, err
}

// findTypeIOFunction finds the function of names that takes args or their
// first alone, which must not both exist.
//
// pg: src/backend/commands/typecmds.c — findTypeInputFunction, findTypeReceiveFunction
func (c *Catalog) findTypeIOFunction(names *nodes.List, args []uint32, what string) (*BuiltinProc, error) {
	one, err := c.lookupFuncName(names, args[:1], true)
	if err != nil {
		return nil, err
	}
	three, err := c.lookupFuncName(names, args, true)
	if err != nil {
		return nil, err
	}
	switch {
	case one != nil && three != nil:
		return nil, &Error{Code: CodeAmbiguousFunction, Message: fmt.Sprintf("%s %s has multiple matches", what, nameListToString(names))}
	case one != nil:
		return one, nil
	case three != nil:
		return three, nil
	}
	return nil, c.errTypeFunctionMissing(names, args[0])
}

// errTypeFunctionMissing reports that no function of names takes arg.
func (c *Catalog) errTypeFunctionMissing(names *nodes.List, arg uint32) error {
	return &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("function %s(%s) does not exist", nameListToString(names), c.FormatType(arg, -1))}
}

// checkTypeIOResult checks the result of an input, output, receive or send
// function as it is found; before 13, DefineType checks them once all four
// are found.
func (c *Catalog) checkTypeIOResult(proc *BuiltinProc, what string, names *nodes.List, result uint32) error {
	if !c.release.baseTypeShellRequired {
		return nil
	}
	return c.checkTypeFunctionResult(proc, what, names, result)
}

// checkTypeFunctionResult refuses a type support function that does not
// return result, or may (mayReturn); a missing optional function passes.
func (c *Catalog) checkTypeFunctionResult(proc *BuiltinProc, what string, names *nodes.List, result uint32) error {
	if proc == nil || c.mayReturn(proc, result) {
		return nil
	}
	return errInvalidObjectDefinition(fmt.Sprintf("%s %s must return type %s", what, nameListToString(names), c.formatType(result, -1)))
}

// procOID is the OID of proc, 0 for none.
func procOID(proc *BuiltinProc) uint32 {
	if proc == nil {
		return 0
	}
	return proc.OID
}

// analyzeDomainCheck analyzes a domain's CHECK expression and makes it
// boolean.
//
// pg: src/backend/commands/typecmds.c — domainAddCheckConstraint
func (c *Catalog) analyzeDomainCheck(expr nodes.Node, baseOID uint32, baseMod int32) (AnalyzedExpr, error) {
	analyzed, err := c.AnalyzeDomainExpr(expr, baseOID, baseMod)
	if err != nil || analyzed == nil || c.installingSnapshot {
		return analyzed, err
	}
	return c.coerceToBoolean(analyzed, "CHECK")
}

// writtenName joins a name and the schema a statement gave it, as
// NameListToString writes a name list.
func writtenName(schema, name string) string {
	if schema == "" {
		return name
	}
	return schema + "." + name
}

// isTableRowType reports whether bt is the row type of a table, view or
// the like rather than a free-standing composite type. A built-in composite
// type is a system catalog's.
func (c *Catalog) isTableRowType(bt *BuiltinType) bool {
	if bt.Type != 'c' {
		return false
	}
	rel := c.relationByOID[bt.RelID]
	return rel == nil || rel.RelKind != 'c'
}

// errTableRowType refuses ALTER TYPE on a table's row type, which follows
// its table.
//
// pg: src/backend/commands/typecmds.c — RenameType, AlterTypeOwner, AlterTypeNamespaceInternal
func (c *Catalog) errTableRowType(bt *BuiltinType) error {
	return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%s is a table's row type\nHint: Use ALTER TABLE instead.", c.formatType(bt.OID, -1))}
}

// errAlterArrayType refuses ALTER TYPE on an array type, which follows its
// element type.
//
// pg: src/backend/commands/typecmds.c — RenameType, AlterTypeOwner, AlterTypeNamespace_oid
func (c *Catalog) errAlterArrayType(bt *BuiltinType) error {
	return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot alter array type %s\nHint: You can alter type %s, which will alter the array type as well.", c.formatType(bt.OID, -1), c.formatType(bt.Elem, -1))}
}
