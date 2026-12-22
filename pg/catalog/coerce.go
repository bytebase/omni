package catalog

import (
	"fmt"
	"slices"
)

// CoercionPathway describes how a type cast is performed.
type CoercionPathway int

const (
	CoercionNone    CoercionPathway = iota // no coercion possible
	CoercionRelabel                        // binary compatible (no-op cast)
	CoercionFunc                           // cast via function
	CoercionIO                             // cast via I/O conversion
)

// FindCoercionPathway returns the coercion pathway from source to target
// for the given context ('i'=implicit, 'a'=assignment, 'e'=explicit).
// The second return value is the cast function OID (0 for relabel/none).
func (c *Catalog) FindCoercionPathway(source, target uint32, context byte) (CoercionPathway, uint32) {
	if source == target {
		return CoercionRelabel, 0
	}

	cast := c.castIndex[castKey{source: source, target: target}]
	if cast != nil {
		if !contextPermits(cast.Context, context) {
			return CoercionNone, 0
		}

		switch cast.Method {
		case 'b':
			return CoercionRelabel, 0
		case 'f':
			return CoercionFunc, cast.Func
		case 'i':
			return CoercionIO, 0
		}
	}

	// Domain unwrapping: if source or target is a domain, try the base type.
	// pg: src/backend/parser/parse_coerce.c — find_coercion_pathway (domain handling)
	if cast == nil {
		baseSource := c.getBaseType(source)
		baseTarget := c.getBaseType(target)
		if baseSource != source || baseTarget != target {
			p, f := c.FindCoercionPathway(baseSource, baseTarget, context)
			if p != CoercionNone {
				return p, f
			}
		}
	}

	// Array coercion: if both source and target are array types, check element coercion.
	// Nothing is coerced to oidvector or int2vector this way, which would
	// capture comparisons that belong to the real array types.
	// pg: src/backend/parser/parse_coerce.c — find_coercion_pathway (array coercion)
	if cast == nil && target != OIDVECTOROID && target != INT2VECTOROID {
		sourceType := c.typeByOID[source]
		targetType := c.typeByOID[target]
		if sourceType != nil && targetType != nil &&
			sourceType.Category == 'A' && targetType.Category == 'A' &&
			sourceType.Elem != 0 && targetType.Elem != 0 {
			elemPath, _ := c.FindCoercionPathway(sourceType.Elem, targetType.Elem, context)
			if elemPath != CoercionNone {
				return CoercionFunc, 0 // array coercion via element casting
			}
		}
	}

	// No pg_cast entry found. Try automatic I/O coercion fallback.
	// pg: src/backend/parser/parse_coerce.c — find_coercion_pathway
	//
	// Rules:
	// 1. Assignment or stricter context + target is string category → CoerceViaIO
	// 2. Explicit context + source is string category → CoerceViaIO
	if cast == nil {
		targetType := c.typeByOID[target]
		sourceType := c.typeByOID[source]
		if (context == 'a' || context == 'e') && targetType != nil && targetType.Category == 'S' {
			return CoercionIO, 0
		}
		if context == 'e' && sourceType != nil && sourceType.Category == 'S' {
			return CoercionIO, 0
		}
	}

	return CoercionNone, 0
}

// getBaseType unwraps domain chains to find the underlying base type.
// pg: src/backend/utils/cache/lsyscache.c — getBaseType
func (c *Catalog) getBaseType(typeOID uint32) uint32 {
	for i := 0; i < 32; i++ { // safety limit to prevent infinite loops
		dom := c.domainTypes[typeOID]
		if dom == nil {
			return typeOID
		}
		typeOID = dom.BaseTypeOID
	}
	return typeOID
}

// CanCoerce returns true if source can be coerced to target in the given
// context. A record may be coerced to any composite type, or domain over
// one, which its fields then are; any composite type, or domain over one,
// to record; and an array of composites to record[].
//
// pg: src/backend/parser/parse_coerce.c — can_coerce_type
func (c *Catalog) CanCoerce(source, target uint32, context byte) bool {
	p, _ := c.FindCoercionPathway(source, target, context)
	return p != CoercionNone || c.rowtypeConverts(source, target) ||
		source == RECORDOID && c.typeRelation(target) != nil ||
		target == RECORDOID && c.typeRelation(source) != nil ||
		target == RECORDARRAYOID && c.isComplexArray(source)
}

// isComplexArray reports whether typeOID is an array of a composite type or
// of a domain over one.
//
// pg: src/backend/parser/parse_coerce.c — is_complex_array
func (c *Catalog) isComplexArray(typeOID uint32) bool {
	bt := c.typeByOID[typeOID]
	return bt != nil && bt.Type != 'd' && bt.Category == 'A' && bt.Elem != 0 && c.typeRelation(bt.Elem) != nil
}

// rowtypeConverts reports whether a row of source converts to target in any
// context, keeping the columns target has: the row of a table, or of a
// domain over one, converts to the row type of any table it inherits from,
// a partition's to its parent's, and a typed table's to its type.
//
// pg: src/backend/parser/parse_coerce.c — can_coerce_type, typeIsOfTypedTable
// pg: src/backend/catalog/pg_inherits.c — typeInheritsFrom
func (c *Catalog) rowtypeConverts(source, target uint32) bool {
	rel := c.typeRelation(source)
	if rel == nil || c.domainTypes[target] != nil {
		return false
	}
	if rel.OfTypeOID == target {
		return true
	}
	seen := map[uint32]bool{rel.OID: true}
	queue := slices.Clone(rel.InhParents)
	for len(queue) > 0 {
		parent := c.relationByOID[queue[0]]
		queue = queue[1:]
		if parent == nil || seen[parent.OID] {
			continue
		}
		if parent.RowTypeOID == target {
			return true
		}
		seen[parent.OID] = true
		queue = append(queue, parent.InhParents...)
	}
	return false
}

// IsBinaryCoercible returns true if source can be cast to target as a no-op relabel.
//
// pg: src/backend/parser/parse_coerce.c — IsBinaryCoercibleWithCast
func (c *Catalog) IsBinaryCoercible(source, target uint32) bool {
	if source == target {
		return true
	}

	// Anything is coercible to ANY or ANYELEMENT or ANYCOMPATIBLE.
	if target == ANYOID || target == ANYELEMENTOID || target == ANYCOMPATIBLEOID {
		return true
	}

	// Domain unwrap: reduce source to its base type.
	// pg: IsBinaryCoercibleWithCast — getBaseType(srctype)
	if bt := c.typeByOID[source]; bt != nil && bt.Type == 'd' && bt.BaseType != 0 {
		source = c.getBaseType(source)
		if source == target {
			return true
		}
	}

	// Array type coercible to ANY[COMPATIBLE]ARRAY.
	if target == ANYARRAYOID || target == ANYCOMPATIBLEARRAYOID {
		if c.typeIsArray(source) {
			return true
		}
	}

	// Non-array type coercible to ANY[COMPATIBLE]NONARRAY.
	if target == ANYNONARRAYOID || target == ANYCOMPATIBLENONARRAYOID {
		if !c.typeIsArray(source) {
			return true
		}
	}

	// Enum type coercible to ANYENUM.
	if target == ANYENUMOID {
		if c.typeIsEnum(source) {
			return true
		}
	}

	// Range type coercible to ANY[COMPATIBLE]RANGE.
	if target == ANYRANGEOID || target == ANYCOMPATIBLERANGEOID {
		if c.typeIsRange(source) {
			return true
		}
	}

	// Multirange type coercible to ANY[COMPATIBLE]MULTIRANGE.
	if target == ANYMULTIRANGEOID || target == ANYCOMPATIBLEMULTIRANGEOID {
		if c.typeIsMultirange(source) {
			return true
		}
	}

	// Composite type coercible to RECORD.
	if target == RECORDOID {
		if bt := c.typeByOID[source]; bt != nil && bt.Type == 'c' {
			return true
		}
	}

	// Fall back to pg_cast lookup: a binary cast applied implicitly.
	cast := c.castIndex[castKey{source: source, target: target}]
	return cast != nil && cast.Method == 'b' && cast.Context == 'i'
}

// typeIsEnum returns true if the given OID is an enum type.
//
// pg: src/backend/utils/cache/lsyscache.c — type_is_enum
func (c *Catalog) typeIsEnum(typeOID uint32) bool {
	bt := c.typeByOID[typeOID]
	return bt != nil && bt.Type == 'e'
}

// typeIsArray returns true if the given OID is an array type.
//
// pg: src/backend/utils/cache/lsyscache.c — type_is_array
func (c *Catalog) typeIsArray(typeOID uint32) bool {
	bt := c.typeByOID[typeOID]
	return bt != nil && bt.Elem != 0 && bt.Len == -1
}

// typeIsRange returns true if the given OID is a range type.
//
// pg: src/backend/utils/cache/lsyscache.c — type_is_range
func (c *Catalog) typeIsRange(typeOID uint32) bool {
	if _, ok := c.rangeTypes[typeOID]; ok {
		return true
	}
	if typ := c.typeByOID[typeOID]; typ != nil && typ.Type == 'r' {
		return true
	}
	return false
}

// builtinRanges holds pg_range's rows for the built-in range types: each
// range's subtype and multirange.
//
// pg: src/include/catalog/pg_range.dat
var builtinRanges = map[uint32]struct{ subtype, multirange uint32 }{
	INT4RANGEOID: {INT4OID, INT4MULTIRANGEOID},
	NUMRANGEOID:  {NUMERICOID, NUMMULTIRANGEOID},
	TSRANGEOID:   {TIMESTAMPOID, TSMULTIRANGEOID},
	TSTZRANGEOID: {TIMESTAMPTZOID, TSTZMULTIRANGEOID},
	DATERANGEOID: {DATEOID, DATEMULTIRANGEOID},
	INT8RANGEOID: {INT8OID, INT8MULTIRANGEOID},
}

// rangeSubtype returns a range type's subtype, or 0.
//
// pg: src/backend/utils/cache/lsyscache.c — get_range_subtype
func (c *Catalog) rangeSubtype(rangeOID uint32) uint32 {
	if rt := c.rangeTypes[rangeOID]; rt != nil {
		return rt.SubTypeOID
	}
	return builtinRanges[rangeOID].subtype
}

// rangeMultirange returns a range type's multirange type, or 0.
//
// pg: src/backend/utils/cache/lsyscache.c — get_range_multirange
func (c *Catalog) rangeMultirange(rangeOID uint32) uint32 {
	if rt := c.rangeTypes[rangeOID]; rt != nil {
		return rt.MultirangeOID
	}
	return builtinRanges[rangeOID].multirange
}

// multirangeRange returns the range type of a multirange type, or 0.
//
// pg: src/backend/utils/cache/lsyscache.c — get_multirange_range
func (c *Catalog) multirangeRange(multirangeOID uint32) uint32 {
	for oid, r := range builtinRanges {
		if r.multirange == multirangeOID {
			return oid
		}
	}
	for _, rt := range c.rangeTypes {
		if rt.MultirangeOID == multirangeOID {
			return rt.OID
		}
	}
	return 0
}

// typeIsMultirange returns true if the given OID is a multirange type.
//
// pg: src/backend/utils/cache/lsyscache.c — type_is_multirange
func (c *Catalog) typeIsMultirange(typeOID uint32) bool {
	for _, rt := range c.rangeTypes {
		if rt.MultirangeOID == typeOID {
			return true
		}
	}
	if typ := c.typeByOID[typeOID]; typ != nil && typ.Type == 'm' {
		return true
	}
	return false
}

// selectCommonTypeCore is the shared algorithm for common type selection.
// If context is non-empty, category mismatches produce an error mentioning it.
// If context is empty, category mismatches return (0, nil) for silent failure.
//
// (pgddl helper — shared core for select_common_type and select_common_type_from_oids)
func (c *Catalog) selectCommonTypeCore(typeOIDs []uint32, context string) (uint32, error) {
	if len(typeOIDs) == 0 {
		return TEXTOID, nil
	}

	ptype := typeOIDs[0]
	startIdx := 1

	// If all input types are valid and exactly the same, just pick that type.
	// This is the only way that we will resolve the result as being a domain
	// type; otherwise domains are smashed to their base types for comparison.
	if ptype != UNKNOWNOID {
		allSame := true
		for i := 1; i < len(typeOIDs); i++ {
			if typeOIDs[i] != ptype {
				startIdx = i
				allSame = false
				break
			}
		}
		if allSame {
			return ptype, nil
		}
	}

	// Set up for the full algorithm. Unwrap domains.
	ptype = c.getBaseType(ptype)
	pt := c.typeByOID[ptype]
	if pt == nil {
		return 0, fmt.Errorf("type OID %d not found", ptype)
	}
	pcategory := pt.Category
	pispreferred := pt.IsPreferred

	for i := startIdx; i < len(typeOIDs); i++ {
		ntype := c.getBaseType(typeOIDs[i])

		// Move on if no new information.
		if ntype == UNKNOWNOID || ntype == ptype {
			continue
		}

		nt := c.typeByOID[ntype]
		if nt == nil {
			return 0, fmt.Errorf("type OID %d not found", ntype)
		}
		ncategory := nt.Category
		nispreferred := nt.IsPreferred

		if ptype == UNKNOWNOID {
			// So far only unknowns, so take anything.
			ptype = ntype
			pcategory = ncategory
			pispreferred = nispreferred
		} else if ncategory != pcategory {
			// Both types in different categories — not much hope.
			if context == "" {
				return 0, nil // silent failure
			}
			return 0, errDatatypeMismatch(fmt.Sprintf("%s types %s and %s cannot be matched",
				context, c.typeName(ptype), c.typeName(ntype)))
		} else if !pispreferred &&
			c.CanCoerce(ptype, ntype, 'i') &&
			!c.CanCoerce(ntype, ptype, 'i') {
			// Take new type if can coerce to it implicitly but not the
			// other way; but if we have a preferred type, stay on it.
			ptype = ntype
			pcategory = ncategory
			pispreferred = nispreferred
		}
	}

	// If all inputs were UNKNOWN, resolve as TEXT.
	if ptype == UNKNOWNOID {
		ptype = TEXTOID
	}

	return ptype, nil
}

// selectCommonType picks a common type from a set of analyzed expressions.
// The context string is used in error messages (e.g. "CASE", "UNION", "ARRAY").
// If context is empty, category mismatches return (0, nil) for silent failure
// (matching PG's behavior when context is NULL).
//
// pg: src/backend/parser/parse_coerce.c — select_common_type
func (c *Catalog) selectCommonType(exprs []AnalyzedExpr, context string) (uint32, error) {
	typeOIDs := make([]uint32, len(exprs))
	for i, e := range exprs {
		typeOIDs[i] = e.exprType()
	}
	return c.selectCommonTypeCore(typeOIDs, context)
}

// selectCommonTypeFromOIDs picks a common type from a set of type OIDs.
// If noerror is true, category mismatches return (0, nil) silently.
// If noerror is false, an error is returned with context "argument".
//
// pg: src/backend/parser/parse_coerce.c — select_common_type_from_oids
func (c *Catalog) selectCommonTypeFromOIDs(typeOIDs []uint32, noerror bool) (uint32, error) {
	context := "argument"
	if noerror {
		context = ""
	}
	return c.selectCommonTypeCore(typeOIDs, context)
}

// coerceToCommonType coerces an expression to the common type its construct
// selected, named by context in the error, which an implicit cast must
// reach.
//
// pg: src/backend/parser/parse_coerce.c — coerce_to_common_type
func (c *Catalog) coerceToCommonType(expr AnalyzedExpr, target uint32, context string) (AnalyzedExpr, error) {
	from := expr.exprType()
	coerced, err := c.coerceToTargetType(expr, from, target, 'i')
	if err != nil && !c.CanCoerce(from, target, 'i') {
		return nil, &Error{Code: CodeCannotCoerce, Message: fmt.Sprintf("%s could not convert type %s to %s", context, c.formatType(from, -1), c.formatType(target, -1))}
	}
	return coerced, err
}

// contextPermits checks whether a cast with context castCtx is allowed
// in the requested context reqCtx.
// Cast contexts: 'i'=implicit, 'a'=assignment, 'e'=explicit only.
// Request contexts: 'i'=implicit allows only 'i'; 'a'=assignment allows 'i'+'a'; 'e'=explicit allows all.
func contextPermits(castCtx, reqCtx byte) bool {
	switch reqCtx {
	case 'e':
		return true // explicit permits all
	case 'a':
		return castCtx == 'i' || castCtx == 'a'
	case 'i':
		return castCtx == 'i'
	default:
		return false
	}
}

// getBaseElementType returns the element type OID for an array type,
// unwrapping domains first. Returns 0 if the type is not an array.
//
// pg: src/backend/utils/cache/lsyscache.c — get_base_element_type
func (c *Catalog) getBaseElementType(typeOID uint32) uint32 {
	base := c.getBaseType(typeOID)
	bt := c.typeByOID[base]
	if bt != nil && bt.Elem != 0 && bt.Category == 'A' {
		return bt.Elem
	}
	return 0
}

// typeFuncClass classifies a type's function-return behavior.
type typeFuncClass int

const (
	typeFuncScalar    typeFuncClass = iota // scalar type
	typeFuncComposite                      // composite (row) type
	typeFuncRecord                         // RECORD pseudo-type
	typeFuncOther                          // other pseudo-type
)

// getTypeFuncClass classifies a type for function-in-FROM processing.
//
// pg: src/backend/utils/fmgr/funcapi.c — get_type_func_class
func (c *Catalog) getTypeFuncClass(typeOID uint32) typeFuncClass {
	bt := c.typeByOID[typeOID]
	if bt == nil {
		return typeFuncOther
	}
	if bt.Type == 'c' && bt.RelID != 0 {
		return typeFuncComposite
	}
	if typeOID == RECORDOID {
		return typeFuncRecord
	}
	if bt.Type == 'p' {
		return typeFuncOther
	}
	return typeFuncScalar
}

// enforceGenericTypeConsistency settles the polymorphic parameters of a
// matched routine from the argument types, refusing arguments that do not
// agree, and returns its result type, settled the same way. It replaces
// each anycompatible parameter in declared by the common type, and each
// parameter an unknown argument meets by the type its family settled on.
// actual and declared hold the call's arguments and then the defaults it
// leaves to the routine.
//
// allowPoly is for a routine looked up by its arguments' own declared
// types, as CREATE AGGREGATE looks up its support functions: an argument of
// the polymorphic type a parameter declares then leaves its family
// unsettled, and a family no argument settles stays polymorphic. A call
// does not allow it: there an argument whose type is a polymorphic type, as
// anyarray_in's result is, settles its family on that type, and a family
// whose arguments are all unknown cannot settle.
//
// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency
func (c *Catalog) enforceGenericTypeConsistency(actual, declared []uint32, rettype uint32, allowPoly bool) (uint32, error) {
	var elem, array, rng, mrng uint32
	var compat, compatArray, compatRange, compatRangeElem, compatMrange, compatMrangeRange uint32
	haveNonarray := rettype == ANYNONARRAYOID
	haveEnum := rettype == ANYENUMOID
	haveMrange := rettype == ANYMULTIRANGEOID
	haveCompatNonarray := rettype == ANYCOMPATIBLENONARRAYOID
	haveCompatArray := rettype == ANYCOMPATIBLEARRAYOID
	haveCompatRange := rettype == ANYCOMPATIBLERANGEOID
	haveCompatMrange := rettype == ANYCOMPATIBLEMULTIRANGEOID
	// haveElement: the result or a parameter is anyelement, anynonarray or
	// anyenum, which before 13 kept an anyarray or anyrange argument from
	// settling on the pseudo-type itself.
	// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency (12: have_anyelement)
	haveElement := rettype == ANYELEMENTOID || haveNonarray || haveEnum
	havePolyCompat, havePolyUnknowns := false, false
	nPolyArgs := 0
	var compatTypes []uint32

	mismatch := func(format string, a ...any) error {
		return errDatatypeMismatch(fmt.Sprintf(format, a...))
	}
	// settle settles *settled on the argument's type, refusing another.
	settle := func(settled *uint32, t uint32, family string) error {
		if *settled != 0 && t != *settled {
			return mismatch("arguments declared \"%s\" are not all alike", family)
		}
		*settled = t
		return nil
	}
	for j, decl := range declared {
		act := actual[j]
		switch decl {
		case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID, ANYARRAYOID, ANYRANGEOID, ANYMULTIRANGEOID:
			nPolyArgs++
			switch decl {
			case ANYELEMENTOID:
				haveElement = true
			case ANYNONARRAYOID:
				haveNonarray, haveElement = true, true
			case ANYENUMOID:
				haveEnum, haveElement = true, true
			case ANYMULTIRANGEOID:
				haveMrange = true
			}
			if act == UNKNOWNOID {
				havePolyUnknowns = true
				continue
			}
			if allowPoly && decl == act {
				continue
			}
			var err error
			switch decl {
			case ANYARRAYOID:
				err = settle(&array, c.getBaseType(act), "anyarray")
			case ANYRANGEOID:
				err = settle(&rng, c.getBaseType(act), "anyrange")
			case ANYMULTIRANGEOID:
				err = settle(&mrng, c.getBaseType(act), "anymultirange")
			default:
				err = settle(&elem, act, "anyelement")
			}
			if err != nil {
				return 0, err
			}
		case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID, ANYCOMPATIBLEARRAYOID, ANYCOMPATIBLERANGEOID, ANYCOMPATIBLEMULTIRANGEOID:
			havePolyCompat = true
			switch decl {
			case ANYCOMPATIBLENONARRAYOID:
				haveCompatNonarray = true
			case ANYCOMPATIBLEARRAYOID:
				haveCompatArray = true
			case ANYCOMPATIBLERANGEOID:
				haveCompatRange = true
			case ANYCOMPATIBLEMULTIRANGEOID:
				haveCompatMrange = true
			}
			if act == UNKNOWNOID || allowPoly && decl == act {
				continue
			}
			switch decl {
			case ANYCOMPATIBLEARRAYOID:
				base := c.getBaseType(act)
				e := c.elementType(base)
				if e == 0 {
					return 0, mismatch("argument declared %s is not an array but type %s", "anycompatiblearray", c.formatType(base, -1))
				}
				compatTypes = append(compatTypes, e)
			case ANYCOMPATIBLERANGEOID:
				base := c.getBaseType(act)
				if compatRange != 0 {
					if base != compatRange {
						return 0, mismatch("arguments declared \"%s\" are not all alike", "anycompatiblerange")
					}
					continue
				}
				compatRange = base
				if compatRangeElem = c.rangeSubtype(base); compatRangeElem == 0 {
					return 0, mismatch("argument declared %s is not a range type but type %s", "anycompatiblerange", c.formatType(base, -1))
				}
				compatTypes = append(compatTypes, compatRangeElem)
			case ANYCOMPATIBLEMULTIRANGEOID:
				base := c.getBaseType(act)
				if compatMrange != 0 {
					if base != compatMrange {
						return 0, mismatch("arguments declared \"%s\" are not all alike", "anycompatiblemultirange")
					}
					continue
				}
				compatMrange = base
				if compatMrangeRange = c.multirangeRange(base); compatMrangeRange == 0 {
					return 0, mismatch("argument declared %s is not a multirange type but type %s", "anycompatiblemultirange", c.formatType(base, -1))
				}
			default:
				compatTypes = append(compatTypes, act)
			}
		}
	}
	if nPolyArgs == 0 && !havePolyCompat {
		return rettype, nil
	}

	if nPolyArgs > 0 {
		if array != 0 {
			var arrayElem uint32
			switch {
			case array == ANYARRAYOID && c.release.polymorphicFamilies:
				// An anyarray argument settles anyarray alone, when no
				// other argument and no result needs its element type.
				if nPolyArgs != 1 || rettype != ANYARRAYOID && isPolymorphicFamily1(rettype) {
					return 0, mismatch("cannot determine element type of \"anyarray\" argument")
				}
				arrayElem = ANYELEMENTOID
			case array == ANYARRAYOID && !haveElement:
				// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency (12: ANYARRAY input)
				arrayElem = ANYELEMENTOID
			default:
				if arrayElem = c.elementType(array); arrayElem == 0 {
					return 0, mismatch("argument declared %s is not an array but type %s", "anyarray", c.formatType(array, -1))
				}
			}
			if elem == 0 {
				elem = arrayElem
			} else if arrayElem != elem {
				return 0, mismatch("argument declared %s is not consistent with argument declared %s", "anyarray", "anyelement")
			}
		}
		if mrng != 0 {
			r := c.multirangeRange(mrng)
			if r == 0 {
				return 0, mismatch("argument declared %s is not a multirange type but type %s", "anymultirange", c.formatType(mrng, -1))
			}
			if rng == 0 {
				rng = r
			} else if r != rng {
				return 0, mismatch("argument declared %s is not consistent with argument declared %s", "anymultirange", "anyrange")
			}
		} else if haveMrange && rng != 0 {
			mrng = c.rangeMultirange(rng)
		}
		if rng != 0 {
			var sub uint32
			if rng == ANYRANGEOID && !haveElement && !c.release.polymorphicFamilies {
				// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency (12: ANYRANGE input)
				sub = ANYELEMENTOID
			} else if sub = c.rangeSubtype(rng); sub == 0 {
				return 0, mismatch("argument declared %s is not a range type but type %s", "anyrange", c.formatType(rng, -1))
			}
			if elem == 0 {
				elem = sub
			} else if sub != elem {
				return 0, mismatch("argument declared %s is not consistent with argument declared %s", "anyrange", "anyelement")
			}
		}
		if elem == 0 {
			if !allowPoly {
				// Every argument of the family is unknown.
				return 0, mismatch("could not determine polymorphic type because input has type %s", "unknown")
			}
			elem, array, rng, mrng = ANYELEMENTOID, ANYARRAYOID, ANYRANGEOID, ANYMULTIRANGEOID
		}
		if haveNonarray && elem != ANYELEMENTOID && c.typeIsArray(c.getBaseType(elem)) {
			return 0, mismatch("type matched to anynonarray is an array type: %s", c.formatType(elem, -1))
		}
		if haveEnum && elem != ANYELEMENTOID && !c.typeIsEnum(elem) {
			return 0, mismatch("type matched to anyenum is not an enum type: %s", c.formatType(elem, -1))
		}
	}

	if havePolyCompat {
		if compatMrange != 0 {
			if compatRange != 0 {
				if compatMrangeRange != compatRange {
					return 0, mismatch("argument declared %s is not consistent with argument declared %s", "anycompatiblemultirange", "anycompatiblerange")
				}
			} else {
				compatRange = compatMrangeRange
				if compatRangeElem = c.rangeSubtype(compatRange); compatRangeElem == 0 {
					return 0, mismatch("argument declared %s is not a multirange type but type %s", "anycompatiblemultirange", c.formatType(compatMrange, -1))
				}
				haveCompatRange = true
				compatTypes = append(compatTypes, compatRangeElem)
			}
		} else if haveCompatMrange && compatRange != 0 {
			compatMrange = c.rangeMultirange(compatRange)
		}
		unsettledCompat := func(family string) error {
			return mismatch("could not determine polymorphic type %s because input has type %s", family, "unknown")
		}
		switch {
		case len(compatTypes) > 0:
			common, err := c.selectCommonTypeCore(compatTypes, "argument")
			if err != nil {
				return 0, err
			}
			for _, t := range compatTypes {
				if !c.CanCoerce(t, common, 'i') {
					return 0, mismatch("arguments of anycompatible family cannot be cast to a common type")
				}
			}
			compat = common
			if haveCompatArray {
				if compatArray = c.arrayTypeOf(compat); compatArray == 0 {
					return 0, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find array type for data type %s", c.formatType(compat, -1))}
				}
			}
			if haveCompatRange {
				if compatRange == 0 {
					return 0, unsettledCompat("anycompatiblerange")
				}
				if compatRangeElem != compat {
					return 0, mismatch("anycompatiblerange type %s does not match anycompatible type %s", c.formatType(compatRange, -1), c.formatType(compat, -1))
				}
			}
			if haveCompatMrange {
				if compatMrange == 0 {
					return 0, unsettledCompat("anycompatiblemultirange")
				}
				if compatRangeElem != compat {
					return 0, mismatch("anycompatiblemultirange type %s does not match anycompatible type %s", c.formatType(compatMrange, -1), c.formatType(compat, -1))
				}
			}
			if haveCompatNonarray && c.typeIsArray(c.getBaseType(compat)) {
				return 0, mismatch("type matched to anycompatiblenonarray is an array type: %s", c.formatType(compat, -1))
			}
		case allowPoly:
			compat, compatArray, compatRange, compatMrange = ANYCOMPATIBLEOID, ANYCOMPATIBLEARRAYOID, ANYCOMPATIBLERANGEOID, ANYCOMPATIBLEMULTIRANGEOID
		default:
			// Every argument of the family is unknown: it settles on text,
			// as select_common_type would, but on no range of text.
			compat, compatArray = TEXTOID, TEXTARRAYOID
			if haveCompatRange {
				return 0, unsettledCompat("anycompatiblerange")
			}
			if haveCompatMrange {
				return 0, unsettledCompat("anycompatiblemultirange")
			}
		}
		for j, decl := range declared {
			switch decl {
			case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID:
				declared[j] = compat
			case ANYCOMPATIBLEARRAYOID:
				declared[j] = compatArray
			case ANYCOMPATIBLERANGEOID:
				declared[j] = compatRange
			case ANYCOMPATIBLEMULTIRANGEOID:
				declared[j] = compatMrange
			}
		}
	}

	// An unknown argument takes the type its family settled on.
	noArrayType := func() error {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find array type for data type %s", c.formatType(elem, -1))}
	}
	unsettledRange := func() error {
		if !c.release.polymorphicFamilies {
			// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency (12)
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find range type for data type %s", c.formatType(elem, -1))}
		}
		return mismatch("could not determine polymorphic type %s because input has type %s", "anyrange", "unknown")
	}
	if havePolyUnknowns {
		for j, decl := range declared {
			if actual[j] != UNKNOWNOID {
				continue
			}
			switch decl {
			case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID:
				declared[j] = elem
			case ANYARRAYOID:
				if array == 0 {
					if array = c.arrayTypeOf(elem); array == 0 {
						return 0, noArrayType()
					}
				}
				declared[j] = array
			case ANYRANGEOID:
				if rng == 0 {
					return 0, unsettledRange()
				}
				declared[j] = rng
			case ANYMULTIRANGEOID:
				if mrng == 0 {
					return 0, mismatch("could not determine polymorphic type %s because input has type %s", "anymultirange", "unknown")
				}
				declared[j] = mrng
			}
		}
	}

	switch rettype {
	case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID:
		return elem, nil
	case ANYARRAYOID:
		if array == 0 {
			if array = c.arrayTypeOf(elem); array == 0 {
				return 0, noArrayType()
			}
		}
		return array, nil
	case ANYRANGEOID:
		if rng == 0 {
			return 0, unsettledRange()
		}
		return rng, nil
	case ANYMULTIRANGEOID:
		if mrng == 0 {
			return 0, mismatch("could not determine polymorphic type %s because input has type %s", "anymultirange", "unknown")
		}
		return mrng, nil
	case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID:
		return compat, nil
	case ANYCOMPATIBLEARRAYOID:
		return compatArray, nil
	case ANYCOMPATIBLERANGEOID:
		return compatRange, nil
	case ANYCOMPATIBLEMULTIRANGEOID:
		return compatMrange, nil
	}
	return rettype, nil
}
