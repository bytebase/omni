package catalog

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// qualifiedName extracts schema and name from a list of String nodes.
// If the list has one element, schema is empty. If two, first is schema.
// Used for CreateEnumStmt.TypeName, DropStmt.Objects, CreateDomainStmt.Domainname, etc.
func qualifiedName(names *nodes.List) (schema, name string) {
	if names == nil {
		return "", ""
	}
	items := names.Items
	switch len(items) {
	case 1:
		return "", stringVal(items[0])
	case 2:
		return stringVal(items[0]), stringVal(items[1])
	case 3:
		// catalog.schema.name — ignore catalog
		return stringVal(items[1]), stringVal(items[2])
	default:
		return "", ""
	}
}

// stringVal extracts the string value from a *nodes.String node.
func stringVal(n nodes.Node) string {
	if s, ok := n.(*nodes.String); ok {
		return s.Str
	}
	return ""
}

// intVal extracts the integer value from a *nodes.Integer node.
func intVal(n nodes.Node) int64 {
	if i, ok := n.(*nodes.Integer); ok {
		return i.Ival
	}
	return 0
}

// deparseAConst converts an A_Const node to its string representation.
func deparseAConst(n nodes.Node) string {
	val, _ := deparseDatumWithKind(n)
	return val
}

// deparseDatumWithKind converts a datum node to its string representation and
// reports whether it was an unquoted SQL keyword (NULL, MINVALUE, MAXVALUE).
func deparseDatumWithKind(n nodes.Node) (string, bool) {
	switch v := n.(type) {
	case *nodes.A_Const:
		if v.Isnull {
			return "NULL", true
		}
		return deparseDatumWithKind(v.Val)
	case *nodes.Integer:
		return fmt.Sprintf("%d", v.Ival), false
	case *nodes.Float:
		return v.Fval, false
	case *nodes.String:
		return v.Str, false
	case *nodes.Boolean:
		if v.Boolval {
			return "true", false
		}
		return "false", false
	case *nodes.ColumnRef:
		if v.Fields != nil && len(v.Fields.Items) == 1 {
			name := stringVal(v.Fields.Items[0])
			upper := strings.ToUpper(name)
			if upper == "MINVALUE" || upper == "MAXVALUE" {
				return upper, true
			}
			if name != "" {
				return name, false
			}
		}
		return fmt.Sprintf("%v", n), false
	default:
		return fmt.Sprintf("%v", n), false
	}
}

// deparseDatumListWithKinds converts a list of datum nodes to strings alongside
// flags indicating whether each entry is an unquoted keyword (NULL, MINVALUE, MAXVALUE).
func deparseDatumListWithKinds(list *nodes.List) ([]string, []bool) {
	if list == nil {
		return nil, nil
	}
	values := make([]string, 0, len(list.Items))
	keywords := make([]bool, 0, len(list.Items))
	for _, item := range list.Items {
		val, isKeyword := deparseDatumWithKind(item)
		values = append(values, val)
		keywords = append(keywords, isKeyword)
	}
	return values, keywords
}

// stringListItems extracts all string values from a List of String nodes.
func stringListItems(list *nodes.List) []string {
	if list == nil {
		return nil
	}
	result := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		result = append(result, stringVal(item))
	}
	return result
}

// extractRawTypmods extracts all integer typmod values from a pgparser Typmods list.
// (pgddl helper — PG extracts these in each type's typmodin function)
func extractRawTypmods(typmods *nodes.List) []int32 {
	mods, _ := parseRawTypmods(typmods)
	return mods
}

// parseRawTypmods extracts all integer typmod values from a pgparser Typmods list
// and returns the first non-integer item (if any) for typmodin validation.
func parseRawTypmods(typmods *nodes.List) ([]int32, nodes.Node) {
	if typmods == nil || len(typmods.Items) == 0 {
		return nil, nil
	}
	var mods []int32
	var badItem nodes.Node
	for _, item := range typmods.Items {
		switch v := item.(type) {
		case *nodes.A_Const:
			switch val := v.Val.(type) {
			case *nodes.Integer:
				mods = append(mods, int32(val.Ival))
			case *nodes.String:
				if parsed, err := strconv.ParseInt(strings.TrimSpace(val.Str), 10, 32); err == nil {
					mods = append(mods, int32(parsed))
				} else if badItem == nil {
					badItem = item
				}
			default:
				if badItem == nil {
					badItem = item
				}
			}
		case *nodes.Integer:
			mods = append(mods, int32(v.Ival))
		default:
			if badItem == nil {
				badItem = item
			}
		}
	}
	return mods, badItem
}

// encodeTypModByName applies PG's type-specific typmod encoding.
// pg: each type's typmodin function (e.g. varchartypmodin, numerictypmodin)
// intervalFullPrecision is an interval typmod's precision when it names none.
const intervalFullPrecision = 0xFFFF

func encodeTypModByName(typName string, rawMods []int32) int32 {
	if len(rawMods) == 0 {
		return -1
	}
	switch typName {
	case "varchar", "bpchar":
		return rawMods[0] + 4 // VARHDRSZ
	case "numeric":
		scale := int32(0)
		if len(rawMods) > 1 {
			scale = rawMods[1]
		}
		// The scale keeps 11 bits, of which the top one is its sign (15).
		return ((rawMods[0] << 16) | scale&0x7FF) + 4 // VARHDRSZ
	case "interval":
		// pg: src/backend/utils/adt/timestamp.c — intervaltypmodin
		precision := int32(intervalFullPrecision)
		if len(rawMods) > 1 {
			precision = rawMods[1]
		} else if rawMods[0] == nodes.INTERVAL_FULL_RANGE {
			return -1
		}
		return rawMods[0]<<16 | precision
	default:
		return rawMods[0]
	}
}

// resolveTypeName resolves a pgparser TypeName to an OID and typmod.
//
// (pgddl helper — combines PG's LookupTypeNameOid + typenameTypMod logic)
func (c *Catalog) resolveTypeName(tn *nodes.TypeName) (uint32, int32, error) {
	if tn == nil {
		return 0, -1, fmt.Errorf("NULL type name")
	}

	if tn.PctType {
		oid, err := c.lookupPctType(tn.Names)
		return oid, -1, err
	}

	// Extract schema and type name from Names list.
	// The parser represents types as qualified names: e.g., ["pg_catalog", "int4"].
	schema, name := typeNameParts(tn)

	// Strip pg_catalog prefix since our search path includes it implicitly.
	if schema == "pg_catalog" {
		schema = ""
	}

	// Compute typmod from Typmods list.
	hasTypmods := tn.Typmods != nil && len(tn.Typmods.Items) > 0
	rawMods, badModItem := parseRawTypmods(tn.Typmods)
	typmod := int32(-1)
	if len(rawMods) > 0 {
		typmod = rawMods[0] // pass raw first mod for ResolveType validation
	}
	// pgparser sets Typemod=0 (Go zero value) when no modifier is specified,
	// while PG uses -1. Accept both as "no modifier".
	if tn.Typemod > 0 {
		typmod = tn.Typemod
	}

	isArray := tn.ArrayBounds != nil && len(tn.ArrayBounds.Items) > 0

	// Use the existing type resolution logic.
	oid, tm, err := c.ResolveType(TypeName{
		Schema:  schema,
		Name:    name,
		TypeMod: typmod,
		IsArray: isArray,
	})
	if err != nil {
		return 0, -1, err
	}

	// pg: src/backend/parser/parse_type.c — typenameTypeMod
	// Reject modifiers on types without a typmodin function even when the
	// modifier expression is non-integer (e.g. a(a) 's'), and reject non-integer
	// modifiers for built-in types whose typmodin expects integer arguments
	// (e.g. BIT(a) 's').
	if hasTypmods {
		if bt := c.typeByOID[oid]; c.refusedShell(bt) {
			return 0, -1, &Error{
				Code:    CodeSyntaxError,
				Message: fmt.Sprintf("type modifier cannot be specified for shell type \"%s\"", nameListToString(tn.Names)),
			}
		}
		if bt := c.typeByOID[oid]; bt != nil {
			modType := bt
			if isArray && bt.Elem != 0 {
				if elem := c.typeByOID[bt.Elem]; elem != nil {
					modType = elem
				}
			}
			// A snapshot's shell stands for a type whose modifier input
			// function, which reads the modifiers (PostGIS's
			// geometry(Point,4326)), the catalog does not know: the
			// modifiers are taken unread.
			if modType.ModIn == 0 && !c.snapshotShells[modType.OID] {
				return 0, -1, &Error{
					Code:    CodeSyntaxError,
					Message: fmt.Sprintf("type modifier is not allowed for type %q", modType.TypeName),
				}
			}
			if badModItem != nil && modType.OID < FirstNormalObjectId {
				return 0, -1, &Error{
					Code:    CodeInvalidTextRepresentation,
					Message: fmt.Sprintf("invalid input syntax for type integer: %q", deparseAConst(badModItem)),
				}
			}
		}
	}

	// Encode typmod in PG format using type-specific encoding.
	// pg: each type's typmodin function (varchartypmodin, numerictypmodin, etc.)
	if len(rawMods) > 0 {
		tm = encodeTypModByName(name, rawMods)
	}

	return oid, tm, nil
}

// typenameTypeID resolves a type name to the OID of a type that is not a
// shell.
//
// pg: src/backend/parser/parse_type.c — typenameTypeId, typenameType
func (c *Catalog) typenameTypeID(tn *nodes.TypeName) (uint32, error) {
	oid, _, err := c.resolveTypeName(tn)
	if err != nil {
		return 0, err
	}
	if t := c.typeByOID[oid]; c.refusedShell(t) {
		return 0, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type \"%s\" is only a shell", nameListToString(tn.Names)), shell: true}
	}
	return oid, nil
}

// typeNameParts extracts schema and type name from a nodes.TypeName.Names list.
//
//   - 1 component:  name                  → ("", name)
//   - 2 components: schema.name           → (schema, name)
//   - 3 components: catalog.schema.name   → (schema, name)
//   - 4+ components:                      → ("", "")
//
// A statement naming another database's type, or a type with four or more
// parts, is refused before any lookup (checkDatabaseQualifiers), so a
// catalog part reaching here names the catalog's own database and is
// dropped. ("", "") keeps a name of four or more parts that a caller outside
// ProcessUtility passes from resolving as the local type of its last part.
func typeNameParts(tn *nodes.TypeName) (schema, name string) {
	if tn.Names == nil {
		return "", ""
	}
	items := tn.Names.Items
	switch len(items) {
	case 0:
		return "", ""
	case 1:
		return "", stringVal(items[0])
	case 2:
		return stringVal(items[0]), stringVal(items[1])
	case 3:
		return stringVal(items[1]), stringVal(items[2])
	default:
		return "", ""
	}
}

// nodeConstraintType converts a pgparser ConstrType to the catalog ConstraintType.
func nodeConstraintType(ct nodes.ConstrType) (ConstraintType, bool) {
	switch ct {
	case nodes.CONSTR_PRIMARY:
		return ConstraintPK, true
	case nodes.CONSTR_UNIQUE:
		return ConstraintUnique, true
	case nodes.CONSTR_FOREIGN:
		return ConstraintFK, true
	case nodes.CONSTR_CHECK:
		return ConstraintCheck, true
	case nodes.CONSTR_EXCLUSION:
		return ConstraintExclude, true
	default:
		return 0, false
	}
}

// convertConstraintNode converts a pgparser Constraint node to a catalog ConstraintDef.
func convertConstraintNode(con *nodes.Constraint) (ConstraintDef, bool) {
	ct, ok := nodeConstraintType(con.Contype)
	if !ok {
		return ConstraintDef{}, false
	}

	def := ConstraintDef{
		Name: con.Conname,
		Type: ct,
	}

	// Extract deferrable flags (applies to PK, UNIQUE, FK).
	def.Deferrable = con.Deferrable
	def.Deferred = con.Initdeferred
	def.SkipValidation = con.SkipValidation
	// Only the parser marks a constraint NOT ENFORCED, and it records that
	// the clause was written; a node built by hand is enforced.
	if ct == ConstraintCheck || ct == ConstraintFK {
		def.NotEnforced = con.EnforcedSpecified && !con.IsEnforced
	}
	def.NoInherit = con.IsNoInherit
	def.IndexSpace = con.Indexspace
	def.Options = con.Options

	switch ct {
	case ConstraintPK, ConstraintUnique:
		def.Columns = stringListItems(con.Keys)
		def.IncludeColumns = constraintIncludeItems(con.Including)
		def.NullsNotDistinct = con.NullsNotDistinct
		def.IndexName = con.Indexname // user-specified USING INDEX name
		def.WithoutOverlaps = con.WithoutOverlaps
	case ConstraintFK:
		def.Columns = stringListItems(con.FkAttrs)
		def.RefColumns = stringListItems(con.PkAttrs)
		def.FKWithPeriod = con.FkWithPeriod
		def.PKWithPeriod = con.PkWithPeriod
		if con.Pktable != nil {
			def.RefSchema = con.Pktable.Schemaname
			def.RefTable = con.Pktable.Relname
		}
		def.FKUpdAction = normalizeFKAction(con.FkUpdaction)
		def.FKDelAction = normalizeFKAction(con.FkDelaction)
		def.DeleteSetColumns = stringListItems(con.FkDelsetcols)
		def.FKMatchType = normalizeFKMatch(con.FkMatchtype)
	case ConstraintCheck:
		def.RawCheckExpr = con.RawExpr
		def.CheckExpr = con.CookedExpr
		// Raw check expression text will be filled from analyzeUtilityExpr + DeparseExpr
		// in addCheckConstraint.
	case ConstraintExclude:
		def.WhereClause = con.WhereClause
		// EXCLUDE without USING builds a btree index, DEFAULT_INDEX_TYPE.
		// pg: src/backend/parser/gram.y — access_method_clause
		def.AccessMethod = cmp.Or(con.AccessMethod, "btree")
		def.IncludeColumns = constraintIncludeItems(con.Including)
		// Extract exclusion columns and operators from con.Exclusions.
		// pgparser output: list of pair-Lists, each [IndexElem, opList].
		// Manual construction: flat alternating [IndexElem, opList, IndexElem, opList, ...].
		if con.Exclusions != nil {
			items := con.Exclusions.Items
			// Detect format: if first item is a List (not IndexElem), use nested pair format.
			if len(items) > 0 {
				if _, isPair := items[0].(*nodes.List); isPair {
					// Nested pair format (pgparser output).
					for _, item := range items {
						pair, ok := item.(*nodes.List)
						if !ok || len(pair.Items) < 2 {
							continue
						}
						elem, _ := pair.Items[0].(*nodes.IndexElem)
						if elem != nil && exclusionElemColumn(elem) != "" {
							def.Columns = append(def.Columns, exclusionElemColumn(elem))
							def.ExclOpClasses = append(def.ExclOpClasses, indexElemOpClass(elem))
						}
						if opList, ok := pair.Items[1].(*nodes.List); ok {
							opSchema, opName := qualifiedName(opList)
							def.ExclOpSchemas = append(def.ExclOpSchemas, opSchema)
							def.ExclOps = append(def.ExclOps, opName)
							def.ExclElems = append(def.ExclElems, elem)
						}
					}
				} else {
					// Flat alternating format (manual construction).
					for i := 0; i < len(items)-1; i += 2 {
						elem, _ := items[i].(*nodes.IndexElem)
						if elem != nil && exclusionElemColumn(elem) != "" {
							def.Columns = append(def.Columns, exclusionElemColumn(elem))
							def.ExclOpClasses = append(def.ExclOpClasses, indexElemOpClass(elem))
						}
						if opList, ok := items[i+1].(*nodes.List); ok {
							opSchema, opName := qualifiedName(opList)
							def.ExclOpSchemas = append(def.ExclOpSchemas, opSchema)
							def.ExclOps = append(def.ExclOps, opName)
							def.ExclElems = append(def.ExclElems, elem)
						}
					}
				}
			}
		}
	}

	return def, true
}

// exclusionElemColumn is the column an exclusion constraint's element
// names: its column, or a column written as an expression in parentheses,
// which ComputeIndexAttrs takes as the column; "" for any other expression.
//
// pg: src/backend/commands/indexcmds.c — ComputeIndexAttrs
func exclusionElemColumn(elem *nodes.IndexElem) string {
	if elem.Name != "" {
		return elem.Name
	}
	if ref, ok := elem.Expr.(*nodes.ColumnRef); ok && ref.Fields != nil && len(ref.Fields.Items) == 1 {
		if s, ok := ref.Fields.Items[0].(*nodes.String); ok {
			return s.Str
		}
	}
	return ""
}

func constraintIncludeItems(list *nodes.List) []string {
	if list == nil || len(list.Items) == 0 {
		return nil
	}
	out := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		switch v := item.(type) {
		case *nodes.String:
			out = append(out, v.Str)
		case *nodes.IndexElem:
			if v.Name != "" {
				out = append(out, v.Name)
			}
		}
	}
	return out
}

// indexElemOpClass reads an IndexElem's operator class as a dotted name, or
// "" when the element names none.
func indexElemOpClass(elem *nodes.IndexElem) string {
	if elem == nil || elem.Opclass == nil {
		return ""
	}
	parts := make([]string, 0, len(elem.Opclass.Items))
	for _, item := range elem.Opclass.Items {
		parts = append(parts, stringVal(item))
	}
	return strings.Join(parts, ".")
}

// normalizeFKAction maps pgparser FK action bytes to PG pg_constraint format.
// PG uses: 'a'=NO ACTION, 'r'=RESTRICT, 'c'=CASCADE, 'n'=SET NULL, 'd'=SET DEFAULT.
// pgparser uses the same chars. Default (zero) maps to 'a' (NO ACTION).
func normalizeFKAction(action byte) byte {
	switch action {
	case 'a', 'r', 'c', 'n', 'd':
		return action
	default:
		return 'a' // NO ACTION
	}
}

// normalizeFKMatch maps pgparser FK match type to PG format.
// 's'=SIMPLE, 'f'=FULL, 'p'=PARTIAL. Default maps to 's'.
func normalizeFKMatch(matchType byte) byte {
	switch matchType {
	case 's', 'f', 'p':
		return matchType
	default:
		return 's' // SIMPLE
	}
}

// convertTypeNameToInternal converts a pgparser TypeName to a catalog TypeName.
func convertTypeNameToInternal(tn *nodes.TypeName) TypeName {
	if tn == nil {
		return TypeName{TypeMod: -1}
	}
	if tn.PctType {
		// Name is the reference as TypeNameToString writes it, for a
		// message that shows the type name.
		var items []nodes.Node
		if tn.Names != nil {
			items = tn.Names.Items
		}
		return TypeName{Name: nameItemsString(items) + "%TYPE", TypeMod: -1, pctType: tn.Names}
	}
	schema, name := typeNameParts(tn)
	if schema == "pg_catalog" {
		schema = ""
	}
	typmod := int32(-1)
	if tn.Typmods != nil && len(tn.Typmods.Items) > 0 {
		if ac, ok := tn.Typmods.Items[0].(*nodes.A_Const); ok {
			if ac.Val != nil {
				typmod = int32(intVal(ac.Val))
			}
		} else if i, ok := tn.Typmods.Items[0].(*nodes.Integer); ok {
			typmod = int32(i.Ival)
		}
	}
	// pgparser sets Typemod=0 (Go zero value) when no modifier is specified,
	// while PG uses -1. Accept both as "no modifier".
	if tn.Typemod > 0 {
		typmod = tn.Typemod
	}
	isArray := tn.ArrayBounds != nil && len(tn.ArrayBounds.Items) > 0
	return TypeName{
		Schema:  schema,
		Name:    name,
		TypeMod: typmod,
		IsArray: isArray,
	}
}

// typeNameNdims is the attndims a column declared with tn gets: the number of
// array bounds tn writes, which a name such as _int4 or a domain over an
// array does not.
//
// pg: src/backend/commands/tablecmds.c — BuildDescForRelation (attdim = list_length(entry->typeName->arrayBounds))
func typeNameNdims(tn *nodes.TypeName) int16 {
	if tn == nil || tn.ArrayBounds == nil {
		return 0
	}
	return int16(len(tn.ArrayBounds.Items))
}

// defElemString extracts a string value from a DefElem.Arg.
func defElemString(d *nodes.DefElem) string {
	if d.Arg == nil {
		return ""
	}
	switch v := d.Arg.(type) {
	case *nodes.String:
		return v.Str
	case *nodes.TypeName:
		_, n := typeNameParts(v)
		return n
	default:
		return fmt.Sprintf("%v", d.Arg)
	}
}

// defElemInt extracts an int64 value from a DefElem.Arg.
func defElemInt(d *nodes.DefElem) (int64, bool) {
	if d.Arg == nil {
		return 0, false
	}
	switch v := d.Arg.(type) {
	case *nodes.Integer:
		return v.Ival, true
	case *nodes.Float:
		// Float node stores large integers as strings.
		var n int64
		fmt.Sscanf(v.Fval, "%d", &n)
		return n, true
	case *nodes.A_Const:
		switch val := v.Val.(type) {
		case *nodes.Integer:
			return val.Ival, true
		case *nodes.Float:
			var n int64
			fmt.Sscanf(val.Fval, "%d", &n)
			return n, true
		}
	default:
		return 0, false
	}
	return 0, false
}

// defElemBool extracts a boolean value from a DefElem.Arg.
func defElemBool(d *nodes.DefElem) bool {
	if d.Arg == nil {
		// A DefElem with nil Arg typically means TRUE (e.g., "CYCLE" without explicit value).
		return true
	}
	switch v := d.Arg.(type) {
	case *nodes.Boolean:
		return v.Boolval
	case *nodes.Integer:
		return v.Ival != 0
	case *nodes.String:
		return strings.ToLower(v.Str) == "true" || v.Str == "1"
	default:
		return false
	}
}

// isSerialType checks if a type name represents a SERIAL type and returns
// the serial width (2=smallserial, 4=serial, 8=bigserial), or 0 if not serial.
// A serial is written as one unqualified name, matched as the grammar leaves
// it: pg_catalog.serial and "SERIAL" are names of types that do not exist.
//
// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition
func isSerialType(tn *nodes.TypeName) byte {
	if tn == nil || tn.Names == nil || len(tn.Names.Items) != 1 || tn.PctType {
		return 0
	}
	switch stringVal(tn.Names.Items[0]) {
	case "smallserial", "serial2":
		return 2
	case "serial", "serial4":
		return 4
	case "bigserial", "serial8":
		return 8
	default:
		return 0
	}
}
