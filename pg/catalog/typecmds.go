package catalog

import (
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

	// Check for duplicate labels.
	// pg: src/backend/catalog/pg_enum.c — EnumValuesCreate (pg_enum_typid_label_index)
	seen := make(map[string]bool, len(values))
	for _, v := range values {
		if seen[v] {
			return &Error{
				Code:    CodeUniqueViolation,
				Message: fmt.Sprintf("duplicate key value violates unique constraint \"pg_enum_typid_label_index\" (enum label %q already exists)", v),
			}
		}
		seen[v] = true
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

// AlterEnumStmt handles ALTER TYPE ... ADD VALUE and ALTER TYPE ... RENAME VALUE.
//
// pg: src/backend/commands/typecmds.c — AlterEnum
func (c *Catalog) AlterEnumStmt(stmt *nodes.AlterEnumStmt) error {
	schemaName, name := qualifiedName(stmt.Typname)

	schema, err := c.resolveTargetSchema(schemaName)
	if err != nil {
		return err
	}

	bt := c.typeByName[typeKey{ns: schema.OID, name: name}]
	if bt == nil {
		return errUndefinedType(name)
	}
	if bt.Type != 'e' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not an enum type", name)}
	}

	et := c.enumTypes[bt.OID]
	if et == nil {
		return errUndefinedType(name)
	}

	// RENAME VALUE: oldval is set when renaming.
	// pg: src/backend/commands/typecmds.c — RenameEnumLabel
	if stmt.Oldval != "" {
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
	baseOID, baseMod, err := c.resolveTypeName(stmt.Typname)
	if err != nil {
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
	var defaultRawExpr nodes.Node
	type domCheckDef struct {
		name    string
		expr    string
		rawExpr nodes.Node
	}
	var checkDefs []domCheckDef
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
				}
			case nodes.CONSTR_CHECK:
				// pg: src/backend/commands/typecmds.c — DefineDomain (NO INHERIT rejection)
				if con.IsNoInherit {
					return errInvalidObjectDefinition("check constraints for domains cannot be marked NO INHERIT")
				}
				expr := con.CookedExpr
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
	if domUserCollOID != 0 {
		c.recordDependency('t', typeOID, 0, 'L', domUserCollOID, 0, DepNormal)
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
		Align:     'i',
		Storage:   'x',
		NotNull:   notNull,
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

	// Analyze and deparse the DEFAULT expression if raw.
	var defaultTypeRefs map[uint32]bool
	if defaultRawExpr != nil {
		if analyzed, err := c.AnalyzeDomainExpr(defaultRawExpr, baseOID, baseMod); err == nil && analyzed != nil {
			defaultExpr = c.DeparseExpr(analyzed, nil, false)
			defaultTypeRefs = c.domainDefaultTypeRefs(analyzed, baseOID)
			// pg: src/backend/catalog/heap.c — StoreAttrDefault's counterpart
			// for a domain, GenerateTypeDependencies, records what the default names.
			c.recordDependencyOnExpr('t', typeOID, analyzed, DepNormal)
		}
	}

	// Create domain metadata.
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

	// Add CHECK constraints if provided (supports multiple).
	// pg: src/backend/commands/typecmds.c — DefineDomain (domainAddCheckConstraint)
	for i, chk := range checkDefs {
		conName := chk.name
		if conName == "" {
			if i == 0 {
				conName = name + "_check"
			} else {
				conName = fmt.Sprintf("%s_check%d", name, i+1)
			}
		}
		dc := &DomainConstraint{
			OID:          c.oidGen.Next(),
			Name:         conName,
			DomainOID:    typeOID,
			CheckExpr:    chk.expr,
			ConValidated: true, // pg: CREATE DOMAIN always creates validated constraints
		}
		// Analyze the CHECK expression using Tier 2 pipeline, then deparse.
		if chk.rawExpr != nil {
			if analyzed, err := c.AnalyzeDomainExpr(chk.rawExpr, baseOID, baseMod); err == nil && analyzed != nil {
				dc.CheckAnalyzed = analyzed
				dc.CheckExpr = c.DeparseExpr(analyzed, nil, true)
				// pg: src/backend/catalog/pg_constraint.c:370-380
				// Record dependencies from constraint to referenced functions/operators.
				c.recordDependencyOnExpr('c', dc.OID, analyzed, DepNormal)
			}
		}
		dt.Constraints = append(dt.Constraints, dc)
	}

	c.domainTypes[typeOID] = dt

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

	bt := c.typeByName[typeKey{ns: schema.OID, name: name}]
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
			var analyzed AnalyzedExpr
			if con, ok := stmt.Def.(*nodes.Constraint); ok && con.CookedExpr != "" {
				setDefault = con.CookedExpr
			} else {
				var err error
				if analyzed, err = c.AnalyzeDomainDefaultExpr(stmt.Def); err != nil {
					return err
				}
				if analyzed != nil {
					setDefault = c.DeparseExpr(analyzed, nil, false)
				}
			}
			c.removeDomainDefaultDependencies(bt.OID, dt)
			dt.defaultTypeRefs = nil
			if analyzed != nil {
				c.recordDependencyOnExpr('t', bt.OID, analyzed, DepNormal)
				dt.defaultTypeRefs = c.domainDefaultTypeRefs(analyzed, dt.BaseTypeOID)
			}
			dt.Default = setDefault
		} else {
			c.removeDomainDefaultDependencies(bt.OID, dt)
			dt.Default = ""
			dt.defaultTypeRefs = nil
		}
	case 'N': // DROP NOT NULL (pg: AlterDomainNotNull(..., false))
		dt.NotNull = false
		bt.NotNull = false
	case 'O': // SET NOT NULL (pg: AlterDomainNotNull(..., true))
		// pg: src/backend/commands/typecmds.c — AlterDomainNotNull (get_rels_with_domain)
		if !bt.NotNull {
			if err := c.checkDomainRowsUnused(bt.OID); err != nil {
				return err
			}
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
				// pg: src/backend/commands/typecmds.c — AlterDomainAddConstraint (validateDomainNotNullConstraint)
				if !bt.NotNull && !con.SkipValidation {
					if err := c.checkDomainRowsUnused(bt.OID); err != nil {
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
			addCheckName := con.Conname
			conName := addCheckName
			if conName == "" {
				conName = name + "_check"
			}
			// Check for duplicate constraint name.
			for _, dc := range dt.Constraints {
				if dc.Name == conName {
					return errDuplicateObject("constraint", conName)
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
				analyzed, err := c.AnalyzeDomainExpr(con.RawExpr, dt.BaseTypeOID, dt.BaseTypMod)
				if err != nil {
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
		dropConstraint := stmt.Name
		found := false
		for i, dc := range dt.Constraints {
			if dc.Name == dropConstraint {
				dt.Constraints = append(dt.Constraints[:i], dt.Constraints[i+1:]...)
				found = true
				break
			}
		}
		if !found {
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
		found := false
		for _, dc := range dt.Constraints {
			if dc.Name == validateName {
				// pg: src/backend/commands/typecmds.c — AlterDomainValidateConstraint (validateDomainCheckConstraint)
				if err := c.checkDomainRowsUnused(bt.OID); err != nil {
					return err
				}
				dc.ConValidated = true
				found = true
				break
			}
		}
		if !found {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("constraint %q does not exist", validateName)}
		}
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
			// Check for duplicate parameters.
			if seenParams[def.Defname] {
				return errInvalidParameterValue("conflicting or redundant options")
			}
			seenParams[def.Defname] = true
			switch def.Defname {
			case "subtype":
				// Resolve the subtype.
				if tn, ok := def.Arg.(*nodes.TypeName); ok {
					oid, _, err := c.resolveTypeName(tn)
					if err != nil {
						return err
					}
					subtypeOID = oid
				} else {
					subtypeName := defElemString(def)
					oid, _, err := c.ResolveType(TypeName{Name: resolveAlias(subtypeName), TypeMod: -1})
					if err != nil {
						return err
					}
					subtypeOID = oid
				}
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

	if subtypeOID == 0 {
		return errInvalidParameterValue(fmt.Sprintf("type %q requires a subtype", name))
	}

	// Validate subtype is not a pseudo-type.
	// pg: src/backend/commands/typecmds.c — DefineRange (line 1469)
	if st := c.typeByOID[subtypeOID]; st != nil && st.Type == 'p' {
		return errDatatypeMismatch(fmt.Sprintf("range subtype cannot be %s", st.TypeName))
	}

	// Validate collation — subtype must be collatable if collation is specified.
	// pg: src/backend/commands/typecmds.c — DefineRange (collation validation)
	var rangeCollSchema, rangeCollName string
	var rangeUserCollOID uint32
	if hasCollation {
		if st := c.typeByOID[subtypeOID]; st != nil && st.Collation == 0 && st.Category != 'S' {
			return errDatatypeMismatch(fmt.Sprintf("collations are not supported by type %s", st.TypeName))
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
		if err := c.validateIndexOpClass(opcRef, btreeAM, nil); err != nil {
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
	if canonicalDef != nil && canonical != "" {
		if existing == nil {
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
		if bp := c.procByOID[canonicalOID]; bp != nil && bp.Volatile != 'i' {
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
		if bp := c.procByOID[subtypeDiffOID]; bp != nil && bp.Volatile != 'i' {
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

	// Auto-create multirange type and its array type (PG14+).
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
		Align:     'i',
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
		Align:     'i',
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

	return nil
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
func (c *Catalog) DefineType(stmt *nodes.DefineStmt) error {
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
		shellOID := c.oidGen.Next()
		shellType := &BuiltinType{
			OID:       shellOID,
			TypeName:  name,
			Namespace: schema.OID,
			Len:       4,
			ByVal:     true,
			Type:      'p', // pseudo until fully defined
			Category:  'U', // TYPCATEGORY_USER
			IsDefined: false,
			Delim:     ',',
			Align:     'i',
			Storage:   'p',
			TypeMod:   -1,
		}
		c.typeByOID[shellOID] = shellType
		c.typeByName[typeKey{ns: schema.OID, name: name}] = shellType
		c.recordTypeOwner(shellOID)
		return nil
	}

	// Full definition: must already have a shell type.
	// pg: src/backend/commands/typecmds.c — DefineType (line 275-279)
	// PostgreSQL reports ERRCODE_DUPLICATE_OBJECT (42710) with "type ... does not exist".
	if existing == nil {
		return &Error{
			Code:    CodeDuplicateObject,
			Message: fmt.Sprintf("type \"%s\" does not exist", name),
		}
	}

	// Parse parameters.
	// pg: src/backend/commands/typecmds.c — DefineType (foreach loop, line 282-339)
	var (
		internalLength int16  = -1 // default: variable-length
		inputName      string      // required
		outputName     string      // required
		receiveName    string
		sendName       string
		typmodinName   string
		typmodoutName  string
		analyzeFnName  string
		category       byte = 'U' // TYPCATEGORY_USER
		preferred      bool
		delimiter      byte = ',' // DEFAULT_TYPDELIM
		elemType       uint32
		defaultValue   string
		byValue        bool
		alignment      byte = 'i' // TYPALIGN_INT
		storage        byte = 'p' // TYPSTORAGE_PLAIN
		collation      uint32
	)

	seenParams := make(map[string]bool)
	for _, item := range stmt.Definition.Items {
		def, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		paramName := def.Defname

		// Map analyse → analyze
		if paramName == "analyse" {
			paramName = "analyze"
		}

		// Check for duplicate parameters.
		if seenParams[paramName] {
			return errInvalidParameterValue("conflicting or redundant options")
		}
		seenParams[paramName] = true

		switch paramName {
		case "internallength":
			if v, ok := defElemInt(def); ok {
				internalLength = int16(v)
			} else {
				s := strings.ToLower(defElemString(def))
				if s == "variable" {
					internalLength = -1
				}
			}
		case "input":
			inputName = defElemString(def)
		case "output":
			outputName = defElemString(def)
		case "receive":
			receiveName = defElemString(def)
		case "send":
			sendName = defElemString(def)
		case "typmod_in":
			typmodinName = defElemString(def)
		case "typmod_out":
			typmodoutName = defElemString(def)
		case "analyze":
			analyzeFnName = defElemString(def)
		case "subscript":
			// Accepted but not tracked in pgddl.
		case "category":
			s := defElemString(def)
			if len(s) > 0 {
				ch := s[0]
				if ch < 32 || ch > 126 {
					return errInvalidParameterValue(fmt.Sprintf("invalid type category \"%s\": must be simple ASCII", s))
				}
				category = ch
			}
		case "preferred":
			preferred = defElemBool(def)
		case "delimiter":
			s := defElemString(def)
			if len(s) > 0 {
				delimiter = s[0]
			}
		case "element":
			// Resolve element type.
			if tn, ok := def.Arg.(*nodes.TypeName); ok {
				oid, _, err := c.resolveTypeName(tn)
				if err != nil {
					return err
				}
				elemType = oid
			} else {
				elemName := defElemString(def)
				oid, _, err := c.ResolveType(TypeName{Name: resolveAlias(elemName), TypeMod: -1})
				if err != nil {
					return err
				}
				elemType = oid
			}
			// Disallow arrays of pseudotypes.
			// pg: src/backend/commands/typecmds.c — DefineType (line 402-407)
			if elemType != 0 {
				if et := c.typeByOID[elemType]; et != nil && et.Type == 'p' {
					return errDatatypeMismatch(fmt.Sprintf("array element type cannot be %s", et.TypeName))
				}
			}
		case "default":
			defaultValue = defElemString(def)
		case "passedbyvalue":
			byValue = defElemBool(def)
		case "alignment":
			a := strings.ToLower(defElemString(def))
			switch {
			case a == "double" || a == "float8" || a == "pg_catalog.float8":
				alignment = 'd'
			case a == "int4" || a == "pg_catalog.int4":
				alignment = 'i'
			case a == "int2" || a == "pg_catalog.int2":
				alignment = 's'
			case a == "char" || a == "pg_catalog.bpchar":
				alignment = 'c'
			default:
				return errInvalidParameterValue(fmt.Sprintf("alignment \"%s\" not recognized", a))
			}
		case "storage":
			a := strings.ToLower(defElemString(def))
			switch a {
			case "plain":
				storage = 'p'
			case "external":
				storage = 'e'
			case "extended":
				storage = 'x'
			case "main":
				storage = 'm'
			default:
				return errInvalidParameterValue(fmt.Sprintf("storage \"%s\" not recognized", a))
			}
		case "collatable":
			if defElemBool(def) {
				collation = DEFAULT_COLLATION_OID
			}
		case "like":
			// LIKE type — copy properties from an existing type.
			// pg: src/backend/commands/typecmds.c — DefineType (line 346-358)
			var likeOID uint32
			var err error
			if tn, ok := def.Arg.(*nodes.TypeName); ok {
				likeOID, _, err = c.resolveTypeName(tn)
			} else {
				likeOID, _, err = c.ResolveType(TypeName{Name: resolveAlias(defElemString(def)), TypeMod: -1})
			}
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
		default:
			// PG issues WARNING for unrecognized attributes.
			c.addWarning(CodeSyntaxError, fmt.Sprintf("type attribute \"%s\" not recognized", def.Defname))
		}
	}

	// Validate required I/O functions.
	// pg: src/backend/commands/typecmds.c — DefineType (line 462-474)
	if inputName == "" {
		return errInvalidObjectDefinition("type input function must be specified")
	}
	if outputName == "" {
		return errInvalidObjectDefinition("type output function must be specified")
	}
	if typmodinName == "" && typmodoutName != "" {
		return errInvalidObjectDefinition("type modifier output function is useless without a type modifier input function")
	}

	// Look up I/O function OIDs.
	// pg: src/backend/commands/typecmds.c — findTypeInputFunction etc.
	// For pgddl: verify function exists in procByName and store OID.
	inputOID := c.findProcByName(inputName)
	outputOID := c.findProcByName(outputName)
	var receiveOID, sendOID, typmodinOID, typmodoutOID, analyzeOID uint32
	if receiveName != "" {
		receiveOID = c.findProcByName(receiveName)
	}
	if sendName != "" {
		sendOID = c.findProcByName(sendName)
	}
	if typmodinName != "" {
		typmodinOID = c.findProcByName(typmodinName)
	}
	if typmodoutName != "" {
		typmodoutOID = c.findProcByName(typmodoutName)
	}
	if analyzeFnName != "" {
		analyzeOID = c.findProcByName(analyzeFnName)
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
	existing.Input = inputOID
	existing.Output = outputOID
	existing.Receive = receiveOID
	existing.Send = sendOID
	existing.ModIn = typmodinOID
	existing.ModOut = typmodoutOID
	existing.Analyze = analyzeOID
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
		ModIn:     typmodinOID,
		ModOut:    typmodoutOID,
		Collation: collation,
	}
	c.typeByOID[arrayOID] = arrayType
	c.typeByName[typeKey{ns: schema.OID, name: arrayTypeName}] = arrayType
	c.recordTypeOwner(existing.OID)
	c.recordTypeOwner(arrayOID)

	_ = defaultValue // Default value is stored on the type but not tracked further in pgddl.
	_ = preferred    // Already set on the type above.

	return nil
}

// AlterTypeStmt validates ALTER TYPE ... SET (...).
//
// pg: src/backend/commands/typecmds.c — AlterType
func (c *Catalog) AlterTypeStmt(stmt *nodes.AlterTypeStmt) error {
	schemaName, name := qualifiedName(stmt.TypeName)
	var bt *BuiltinType
	if schemaName != "" {
		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return err
		}
		bt = c.typeByName[typeKey{ns: schema.OID, name: name}]
	} else {
		for _, nsOID := range c.searchPathWithCatalog() {
			if found := c.typeByName[typeKey{ns: nsOID, name: name}]; found != nil {
				bt = found
				break
			}
		}
	}
	if bt == nil {
		return errUndefinedType(name)
	}
	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			def, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			switch strings.ToLower(def.Defname) {
			case "receive", "send", "typmod_in", "typmod_out", "analyze", "analyse", "subscript", "storage":
				// Valid ALTER TYPE ... SET (...) attribute.
			default:
				return &Error{
					Code:    CodeSyntaxError,
					Message: fmt.Sprintf("type attribute %q not recognized", def.Defname),
				}
			}
		}
	}
	return nil
}

// findProcByName returns the OID of the first function matching the given name,
// or 0 if not found.
//
// (pgddl helper — PG uses findTypeInputFunction/findTypeOutputFunction etc.)
func (c *Catalog) findProcByName(name string) uint32 {
	if procs := c.procByName[name]; len(procs) > 0 {
		return procs[0].OID
	}
	return 0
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
