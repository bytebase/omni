package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"time"

	nodes "github.com/bytebase/omni/pg/ast"
)

// rangeDatumKind is the kind of a range bound's datum, ordered as what it
// stands for: MINVALUE below every value, MAXVALUE above.
//
// pg: src/include/nodes/parsenodes.h — PartitionRangeDatumKind
type rangeDatumKind int8

const (
	rangeDatumMinValue rangeDatumKind = -1
	rangeDatumValue    rangeDatumKind = 0
	rangeDatumMaxValue rangeDatumKind = 1
)

// A boundDatum is one datum of a partition bound as transformPartitionBound
// leaves it: a range datum's kind, and for a value whether it is NULL and,
// when the catalog knows it, the least and the greatest it may be, as text.
// They are one value for a constant, and two for random(), which PostgreSQL
// evaluates when it reads the bound. A value the catalog does not know, such
// as one another function computes, compares with nothing.
type boundDatum struct {
	kind   rangeDatumKind
	null   bool
	lo, hi string
	known  bool
}

// boundDatums is a partition bound's datums after transformPartitionBound:
// a list bound's values, or a range bound's lower and upper datums.
type boundDatums struct {
	list         []boundDatum
	lower, upper []boundDatum
}

// A partKey is a column of a partition key as a bound's datum is read
// against it: its name in messages, and its type, typmod and collation. An
// expression key has a zero type: the catalog does not type its datums.
type partKey struct {
	name   string
	typ    uint32
	typmod int32
	coll   uint32
}

// unresolvedKeyCollation is the collation of a key under a COLLATE clause
// naming a collation other than C, POSIX and default: one the catalog
// neither compares by nor names.
const unresolvedKeyCollation = ^uint32(0)

// partitionKeyCollation returns the collation a partition key's COLLATE
// clause names, 0 for none, and unresolvedKeyCollation for one the catalog
// does not resolve.
//
// pg: src/backend/commands/tablecmds.c — ComputePartitionAttrs (partcollation)
func partitionKeyCollation(collname *nodes.List) uint32 {
	if collname == nil || len(collname.Items) == 0 {
		return 0
	}
	schema, name := qualifiedName(collname)
	if schema == "" || schema == "pg_catalog" {
		if oid := builtinCollationOID(name); oid != 0 {
			return oid
		}
	}
	return unresolvedKeyCollation
}

// partitionKeyColumns returns the columns of parent's partition key.
//
// pg: src/backend/utils/cache/partcache.c — RelationBuildPartitionKey
func (c *Catalog) partitionKeyColumns(parent *Relation) []partKey {
	pi := parent.PartitionInfo
	keys := make([]partKey, len(pi.KeyAttNums))
	for i, attnum := range pi.KeyAttNums {
		if attnum > 0 && int(attnum) <= len(parent.Columns) {
			col := parent.Columns[attnum-1]
			keys[i] = partKey{name: col.Name, typ: col.TypeOID, typmod: col.TypeMod, coll: col.Collation}
			if i < len(pi.keyCollations) && pi.keyCollations[i] != 0 {
				keys[i].coll = pi.keyCollations[i]
			}
		}
	}
	return keys
}

// newPartitionBound returns the bound spec gives a partition of parent,
// transformed as transformPartitionBound transforms it. A catalog installing
// a snapshot takes the bound the server took: a datum it cannot transform
// stays unread.
//
// pg: src/backend/parser/parse_utilcmd.c — transformPartitionBound
func (c *Catalog) newPartitionBound(parent *Relation, spec *nodes.PartitionBoundSpec) (*PartitionBound, error) {
	listVals, listKeywords := deparseDatumListWithKinds(spec.Listdatums)
	lowerVals, lowerKeywords := deparseDatumListWithKinds(spec.Lowerdatums)
	upperVals, upperKeywords := deparseDatumListWithKinds(spec.Upperdatums)
	bound := &PartitionBound{
		Strategy:      spec.Strategy,
		IsDefault:     spec.IsDefault,
		ListValues:    listVals,
		ListKeywords:  listKeywords,
		LowerBound:    lowerVals,
		LowerKeywords: lowerKeywords,
		UpperBound:    upperVals,
		UpperKeywords: upperKeywords,
		Modulus:       spec.Modulus,
		Remainder:     spec.Remainder,
	}
	if parent == nil || parent.PartitionInfo == nil {
		return bound, nil
	}
	datums, err := c.transformPartitionBound(parent, spec)
	if err != nil {
		if c.installingSnapshot {
			return bound, nil
		}
		return nil, err
	}
	bound.datums = datums
	if spec.IsDefault {
		// The default partition takes its parent's strategy.
		bound.Strategy = parent.PartitionInfo.Strategy
	}
	return bound, nil
}

// transformPartitionBound checks a partition bound against its parent's
// partition key, and reads its datums.
//
// pg: src/backend/parser/parse_utilcmd.c — transformPartitionBound
func (c *Catalog) transformPartitionBound(parent *Relation, spec *nodes.PartitionBoundSpec) (*boundDatums, error) {
	strategy := parent.PartitionInfo.Strategy
	if spec.IsDefault {
		if strategy == 'h' {
			return nil, &Error{Code: CodeInvalidTableDefinition, Message: "a hash-partitioned table may not have a default partition"}
		}
		return &boundDatums{}, nil
	}
	wrongStrategy := func() error {
		return &Error{Code: CodeInvalidTableDefinition, Message: fmt.Sprintf("invalid bound specification for a %s partition", partitionStrategyName(strategy))}
	}
	keys := c.partitionKeyColumns(parent)
	out := &boundDatums{}
	switch strategy {
	case 'h':
		if spec.Strategy != 'h' {
			return nil, wrongStrategy()
		}
		if spec.Modulus <= 0 {
			return nil, &Error{Code: CodeInvalidTableDefinition, Message: "modulus for hash partition must be an integer value greater than zero"}
		}
		if spec.Remainder >= spec.Modulus {
			return nil, &Error{Code: CodeInvalidTableDefinition, Message: "remainder for hash partition must be less than modulus"}
		}
	case 'l':
		if spec.Strategy != 'l' {
			return nil, wrongStrategy()
		}
		if len(keys) == 0 || spec.Listdatums == nil {
			return out, nil
		}
		for _, item := range spec.Listdatums.Items {
			d, err := c.transformPartitionBoundValue(item, keys[0])
			if err != nil {
				return nil, err
			}
			out.list = append(out.list, d)
		}
	case 'r':
		if spec.Strategy != 'r' {
			return nil, wrongStrategy()
		}
		if listLen(spec.Lowerdatums) != len(keys) {
			return nil, &Error{Code: CodeInvalidTableDefinition, Message: "FROM must specify exactly one value per partitioning column"}
		}
		if listLen(spec.Upperdatums) != len(keys) {
			return nil, &Error{Code: CodeInvalidTableDefinition, Message: "TO must specify exactly one value per partitioning column"}
		}
		var err error
		if out.lower, err = c.transformPartitionRangeBounds(spec.Lowerdatums, keys); err != nil {
			return nil, err
		}
		if out.upper, err = c.transformPartitionRangeBounds(spec.Upperdatums, keys); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func listLen(l *nodes.List) int {
	if l == nil {
		return 0
	}
	return len(l.Items)
}

// transformPartitionRangeBounds reads a range bound's datums: MINVALUE and
// MAXVALUE, which come as column references, and values, which may not be
// NULL. Once a column is MINVALUE or MAXVALUE, every later one must be too.
//
// pg: src/backend/parser/parse_utilcmd.c — transformPartitionRangeBounds, validateInfiniteBounds
func (c *Catalog) transformPartitionRangeBounds(list *nodes.List, keys []partKey) ([]boundDatum, error) {
	out := make([]boundDatum, 0, len(list.Items))
	for i, item := range list.Items {
		if ref, ok := item.(*nodes.ColumnRef); ok && ref.Fields != nil && len(ref.Fields.Items) == 1 {
			if name, ok := ref.Fields.Items[0].(*nodes.String); ok {
				switch name.Str {
				case "minvalue":
					out = append(out, boundDatum{kind: rangeDatumMinValue})
					continue
				case "maxvalue":
					out = append(out, boundDatum{kind: rangeDatumMaxValue})
					continue
				}
			}
		}
		d, err := c.transformPartitionBoundValue(item, keys[i])
		if err != nil {
			return nil, err
		}
		if d.null {
			return nil, errInvalidObjectDefinition("cannot specify NULL in range bound")
		}
		out = append(out, d)
	}
	kind := rangeDatumValue
	for _, d := range out {
		if d.kind == kind {
			continue
		}
		switch kind {
		case rangeDatumValue:
			kind = d.kind
		case rangeDatumMaxValue:
			return nil, errDatatypeMismatch("every bound following MAXVALUE must also be MAXVALUE")
		case rangeDatumMinValue:
			return nil, errDatatypeMismatch("every bound following MINVALUE must also be MINVALUE")
		}
	}
	return out, nil
}

// transformPartitionBoundValue reads one datum of a partition bound: an
// expression of no column, coerced as an assignment to the key column's
// type, which PostgreSQL then evaluates to a constant. 12 and 13 hold a
// COLLATE on the datum to the key's collation.
//
// pg: src/backend/parser/parse_utilcmd.c — transformPartitionBoundValue
// pg: src/backend/parser/parse_expr.c — transformColumnRef (EXPR_KIND_PARTITION_BOUND)
func (c *Catalog) transformPartitionBoundValue(raw nodes.Node, key partKey) (boundDatum, error) {
	if exprContainsColumnRef(raw) {
		return boundDatum{}, &Error{Code: CodeFeatureNotSupported, Message: "cannot use column reference in partition bound expression"}
	}
	ac := &analyzeCtx{catalog: c, query: &Query{}, opts: AnalyzeOptions{DisallowParams: true}}
	value, err := ac.transformExpr(raw)
	if err != nil {
		return boundDatum{}, err
	}
	if err := c.refusePartitionBoundExpr(value); err != nil {
		return boundDatum{}, err
	}
	if key.typ == 0 {
		return expressionKeyConstant(value), nil
	}
	if collate, ok := value.(*CollateExprQ); ok {
		if c.release.partitionBoundCollationChecked && collate.CollOID != 0 {
			if c.typeCollation(key.typ) == 0 {
				return boundDatum{}, errDatatypeMismatch(fmt.Sprintf("collations are not supported by type %s", c.formatType(key.typ, -1)))
			}
			if collate.CollOID != DEFAULT_COLLATION_OID && collate.CollOID != key.coll && key.coll != unresolvedKeyCollation {
				return boundDatum{}, errDatatypeMismatch(fmt.Sprintf("collation of partition bound value for column %q does not match partition key collation %q", key.name, c.collationName(key.coll)))
			}
		}
		// Coercion goes beneath a COLLATE, which a noncollatable type
		// drops; the bound takes the key's collation in any case.
		// pg: src/backend/parser/parse_coerce.c — coerce_type
		value = collate.Arg
	}
	from := value.exprType()
	coerced, err := ac.coerceAssigned(value, key.typ)
	if err != nil {
		var refusal *Error
		record := from == RECORDOID && c.typeRelation(c.getBaseType(key.typ)) != nil
		if !record && errors.As(err, &refusal) && (refusal.Code == CodeDatatypeMismatch || refusal.Code == CodeCannotCoerce) {
			return boundDatum{}, errDatatypeMismatch(fmt.Sprintf("specified value cannot be cast to type %s for column %q", c.formatType(key.typ, -1), key.name))
		}
		return boundDatum{}, err
	}
	return c.boundConstant(coerced, key.typ), nil
}

// refusePartitionBoundExpr refuses what a partition bound's datum may not
// hold: a subquery, an aggregate, a grouping operation, a window function or
// a set-returning function.
//
// pg: src/backend/parser/parse_expr.c — transformSubLink (EXPR_KIND_PARTITION_BOUND)
// pg: src/backend/parser/parse_agg.c — check_agglevels_and_constraints, transformWindowFuncCall
// pg: src/backend/parser/parse_func.c — check_srf_call_placement
func (c *Catalog) refusePartitionBoundExpr(e AnalyzedExpr) error {
	aggregate := &Error{Code: CodeGroupingError, Message: "aggregate functions are not allowed in partition bound"}
	window := &Error{Code: CodeWindowingError, Message: "window functions are not allowed in partition bound"}
	var refusal error
	WalkAnalyzedExpr(e, func(e AnalyzedExpr) bool {
		switch v := e.(type) {
		case *SubLinkExpr:
			refusal = &Error{Code: CodeFeatureNotSupported, Message: "cannot use subquery in partition bound"}
		case *AggExpr:
			refusal = aggregate
		case *GroupingFuncExpr:
			refusal = &Error{Code: CodeGroupingError, Message: "grouping operations are not allowed in partition bound"}
		case *WindowFuncExpr:
			refusal = window
		case *FuncCallExpr:
			if proc := c.procByOID[v.FuncOID]; proc != nil && proc.RetSet {
				refusal = &Error{Code: CodeFeatureNotSupported, Message: "set-returning functions are not allowed in partition bound"}
			}
		case *JsonConstructorExprQ:
			// JSON_ARRAYAGG and JSON_OBJECTAGG are aggregates, or window
			// functions with OVER.
			if v.ConstructorType == JsonConstructorArrayAgg || v.ConstructorType == JsonConstructorObjectAgg {
				refusal = aggregate
				if v.HasOver {
					refusal = window
				}
			}
		}
		return refusal == nil
	})
	return refusal
}

// expressionKeyConstant reads a datum of an expression key, whose type the
// catalog does not know: NULL, or a literal, which equals another literal
// written the same once both are coerced to the key's type.
func expressionKeyConstant(e AnalyzedExpr) boundDatum {
	if collate, ok := e.(*CollateExprQ); ok {
		e = collate.Arg
	}
	v, ok := e.(*ConstExpr)
	switch {
	case !ok:
		return boundDatum{}
	case v.IsNull:
		return boundDatum{null: true, known: true}
	case v.TypeMod >= 0:
		return boundDatum{}
	}
	return boundDatum{lo: v.Value, hi: v.Value, known: true}
}

// boundConstant reads the constant a coerced bound value is, when it is a
// literal or a literal cast from an integer type to a wider numeric one. A
// number random() gives is from 0 up to 1, and as an integer 0 or 1. A cast
// to a typmod, which may round or truncate the literal, gives a value the
// catalog does not read.
func (c *Catalog) boundConstant(e AnalyzedExpr, typ uint32) boundDatum {
	for {
		if e.exprTypMod() >= 0 {
			if v, ok := e.(*ConstExpr); ok && v.IsNull {
				return boundDatum{null: true, known: true}
			}
			return boundDatum{}
		}
		switch v := e.(type) {
		case *RelabelExpr:
			e = v.Arg
			continue
		case *CollateExprQ:
			e = v.Arg
			continue
		case *ConstExpr:
			if v.IsNull {
				return boundDatum{null: true, known: true}
			}
			if v.TypeOID != typ && !(isNumericType(v.TypeOID) && isNumericType(typ)) {
				return boundDatum{}
			}
			return boundDatum{lo: v.Value, hi: v.Value, known: true}
		case *FuncCallExpr:
			// A cast from an integer to a wider type keeps its value.
			if len(v.Args) == 1 && v.CoerceFormat != 0 && isIntegerType(v.Args[0].exprType()) && isNumericType(v.ResultType) {
				e = v.Args[0]
				continue
			}
			if len(v.Args) == 1 && v.CoerceFormat != 0 && isNumericType(v.ResultType) && c.isRandomCall(v.Args[0]) {
				return boundDatum{lo: "0", hi: "1", known: true}
			}
			if v.ResultType == typ && c.isRandomCall(v) {
				return boundDatum{lo: "0", hi: "1", known: true}
			}
		}
		return boundDatum{}
	}
}

// isRandomCall reports whether e calls pg_catalog.random().
func (c *Catalog) isRandomCall(e AnalyzedExpr) bool {
	f, ok := e.(*FuncCallExpr)
	return ok && f.FuncName == "random" && len(f.Args) == 0 && f.ResultType == FLOAT8OID && c.procNamespace(f.FuncOID) == PGCatalogNamespace
}

// isNowDependentType reports whether 'now' of type t, a date or time type
// or the unknown type of an expression key, depends on when it is read.
func isNowDependentType(t uint32) bool {
	switch t {
	case 0, DATEOID, TIMEOID, TIMETZOID, TIMESTAMPOID, TIMESTAMPTZOID:
		return true
	}
	return false
}

func isIntegerType(t uint32) bool {
	return t == INT2OID || t == INT4OID || t == INT8OID
}

func isNumericType(t uint32) bool {
	return isIntegerType(t) || t == NUMERICOID || t == FLOAT4OID || t == FLOAT8OID
}

// compareBoundValues compares two known non-null datums of a key column,
// as the key's btree comparison function would. It reports false when the
// catalog cannot tell their order: a collation whose order it does not
// know, a type it does not read, or a typmod, which may round or truncate
// two different values to one.
//
// pg: src/backend/partitioning/partbounds.c — partition_rbound_datum_cmp
func compareBoundValues(key partKey, a, b string) (int, bool) {
	if key.typ == BPCHAROID {
		// pg: src/backend/utils/adt/varchar.c — bpcharcmp (trailing spaces are insignificant)
		a, b = strings.TrimRight(a, " "), strings.TrimRight(b, " ")
	}
	if a == b {
		// 'now' is, to a date or time type, the time each statement reads
		// it at; an expression key may be of one.
		// pg: src/backend/utils/adt/datetime.c — DecodeDateTime (DTK_NOW)
		if isNowDependentType(key.typ) && strings.EqualFold(strings.TrimSpace(a), "now") {
			return 0, false
		}
		return 0, true
	}
	if key.typmod >= 0 {
		return 0, false
	}
	switch key.typ {
	case OIDOID:
		x, ok1 := oidBoundValue(a)
		y, ok2 := oidBoundValue(b)
		if ok1 && ok2 {
			return cmp.Compare(x, y), true
		}
	case INT2OID, INT4OID, INT8OID, NUMERICOID:
		x, ok1 := new(big.Rat).SetString(strings.TrimSpace(a))
		y, ok2 := new(big.Rat).SetString(strings.TrimSpace(b))
		if ok1 && ok2 {
			return x.Cmp(y), true
		}
	case FLOAT4OID, FLOAT8OID:
		bits := 64
		if key.typ == FLOAT4OID {
			bits = 32
		}
		x, err1 := strconv.ParseFloat(strings.TrimSpace(a), bits)
		y, err2 := strconv.ParseFloat(strings.TrimSpace(b), bits)
		if err1 == nil && err2 == nil && !math.IsNaN(x) && !math.IsNaN(y) {
			return cmp.Compare(x, y), true
		}
	case BOOLOID:
		x, err1 := strconv.ParseBool(strings.TrimSpace(a))
		y, err2 := strconv.ParseBool(strings.TrimSpace(b))
		if err1 == nil && err2 == nil {
			switch {
			case x == y:
				return 0, true
			case !x:
				return -1, true
			}
			return 1, true
		}
	case DATEOID:
		x, err1 := time.Parse("2006-01-02", strings.TrimSpace(a))
		y, err2 := time.Parse("2006-01-02", strings.TrimSpace(b))
		if err1 == nil && err2 == nil {
			return x.Compare(y), true
		}
	case TEXTOID, VARCHAROID, NAMEOID, BPCHAROID:
		// A deterministic collation finds two strings equal only when their
		// bytes are, and C and POSIX order them by their bytes.
		// pg: src/backend/utils/adt/varlena.c — varstr_cmp
		if key.coll == builtinCollationOID("C") || key.coll == builtinCollationOID("POSIX") {
			return strings.Compare(a, b), true
		}
	}
	return 0, false
}

// oidBoundValue reads an oid as oidin does: a decimal number, which may
// have a minus sign, -1 reading as 4294967295. It does not read a number
// with a leading zero, which 16 on reads as octal and 15 before as decimal,
// nor a hexadecimal one, which 16 on reads too.
//
// pg: src/backend/utils/adt/oid.c — oidin_subr (REL_12_22)
// pg: src/backend/utils/adt/numutils.c — uint32in_subr (REL_18_7)
func oidBoundValue(s string) (uint32, bool) {
	s = strings.TrimSpace(s)
	negative := false
	if s != "" && (s[0] == '-' || s[0] == '+') {
		negative, s = s[0] == '-', s[1:]
	}
	if s == "" || len(s) > 1 && s[0] == '0' || strings.TrimLeft(s, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.ParseUint(s, 10, 32)
	switch {
	case err != nil:
		return 0, false
	case !negative:
		return uint32(n), true
	case n > 1<<31:
		// strtoul's negation fits neither 32-bit extension.
		return 0, false
	}
	return uint32(-int64(n)), true
}

// compareBoundDatums compares two non-null value datums of a key column: a
// value is below another when its greatest is below the other's least.
func compareBoundDatums(key partKey, a, b boundDatum) (int, bool) {
	if !a.known || !b.known {
		return 0, false
	}
	if a.lo == a.hi && b.lo == b.hi {
		return compareBoundValues(key, a.lo, b.lo)
	}
	if v, ok := compareBoundValues(key, a.hi, b.lo); ok && v < 0 {
		return -1, true
	}
	if v, ok := compareBoundValues(key, a.lo, b.hi); ok && v > 0 {
		return 1, true
	}
	return 0, false
}

// compareRangeBounds compares range bound a, a lower bound when aLower, with
// range bound b, a lower bound when bLower: below zero when a is the lower,
// above when it is the higher, as partition_rbound_cmp does. Of two bounds
// with the same datums an upper bound, which its range leaves out, is the
// lower. It reports false when a datum's order is unknown.
//
// pg: src/backend/partitioning/partbounds.c — partition_rbound_cmp
func compareRangeBounds(keys []partKey, a []boundDatum, aLower bool, b []boundDatum, bLower bool) (int, bool) {
	order := 0
	for i := range keys {
		if i >= len(a) || i >= len(b) {
			return 0, false
		}
		if a[i].kind != b[i].kind {
			if a[i].kind < b[i].kind {
				return -1, true
			}
			return 1, true
		}
		if a[i].kind != rangeDatumValue {
			break
		}
		v, ok := compareBoundDatums(keys[i], a[i], b[i])
		if !ok {
			return 0, false
		}
		if order = v; order != 0 {
			break
		}
	}
	if order == 0 && aLower != bLower {
		if aLower {
			return 1, true
		}
		return -1, true
	}
	return order, true
}

// checkNewPartitionBound refuses a bound for partition relname of parent that
// would make a second default partition, a hash modulus that does not divide
// or is not divided by its neighbors, an empty range, or a partition that
// overlaps another. selfOID is the partition's own relation, which is not
// another. A datum whose value or order the catalog does not know overlaps
// nothing.
//
// pg: src/backend/partitioning/partbounds.c — check_new_partition_bound
func (c *Catalog) checkNewPartitionBound(relname string, parent *Relation, selfOID uint32, bound *PartitionBound) error {
	if bound == nil || parent.PartitionInfo == nil || c.installingSnapshot {
		return nil
	}
	var parts []*Relation
	for _, oid := range c.findPartitionChildRelations(parent.OID) {
		if oid == selfOID {
			continue
		}
		if rel := c.relationByOID[oid]; rel != nil && rel.PartitionBound != nil {
			parts = append(parts, rel)
		}
	}
	overlap := func(with *Relation) error {
		return errInvalidObjectDefinition(fmt.Sprintf("partition %q would overlap partition %q", relname, with.Name))
	}
	if bound.IsDefault {
		for _, p := range parts {
			if p.PartitionBound.IsDefault {
				return errInvalidObjectDefinition(fmt.Sprintf("partition %q conflicts with existing default partition %q", relname, p.Name))
			}
		}
		return nil
	}
	switch parent.PartitionInfo.Strategy {
	case 'h':
		return checkNewHashBound(bound, parts, overlap)
	case 'l':
		if bound.datums == nil {
			return nil
		}
		keys := c.partitionKeyColumns(parent)
		for _, d := range bound.datums.list {
			for _, p := range parts {
				if p.PartitionBound.IsDefault || p.PartitionBound.datums == nil {
					continue
				}
				for _, e := range p.PartitionBound.datums.list {
					switch {
					case d.null || e.null:
						if d.null && e.null {
							return overlap(p)
						}
					default:
						if order, ok := compareBoundDatums(keys[0], d, e); ok && order == 0 {
							return overlap(p)
						}
					}
				}
			}
		}
	case 'r':
		if bound.datums == nil {
			return nil
		}
		keys := c.partitionKeyColumns(parent)
		lower, upper := bound.datums.lower, bound.datums.upper
		if order, ok := compareRangeBounds(keys, lower, true, upper, false); ok && order > 0 {
			return errInvalidObjectDefinition(fmt.Sprintf("empty range bound specified for partition %q", relname))
		}
		for _, p := range parts {
			pb := p.PartitionBound
			if pb.IsDefault || pb.datums == nil {
				continue
			}
			// Two ranges overlap when each starts below where the other ends.
			below, ok1 := compareRangeBounds(keys, lower, true, pb.datums.upper, false)
			above, ok2 := compareRangeBounds(keys, pb.datums.lower, true, upper, false)
			if ok1 && ok2 && below < 0 && above < 0 {
				return overlap(p)
			}
		}
	}
	return nil
}

// checkNewHashBound holds a new hash partition's modulus to the rule that
// every modulus is a factor of the next larger one, and refuses a remainder
// another partition takes.
//
// pg: src/backend/partitioning/partbounds.c — check_new_partition_bound (PARTITION_STRATEGY_HASH)
func checkNewHashBound(bound *PartitionBound, parts []*Relation, overlap func(*Relation) error) error {
	var hash []*Relation
	for _, p := range parts {
		if !p.PartitionBound.IsDefault && p.PartitionBound.Modulus > 0 {
			hash = append(hash, p)
		}
	}
	if len(hash) == 0 {
		return nil
	}
	sort.SliceStable(hash, func(i, j int) bool {
		a, b := hash[i].PartitionBound, hash[j].PartitionBound
		if a.Modulus != b.Modulus {
			return a.Modulus < b.Modulus
		}
		return a.Remainder < b.Remainder
	})
	modulus, remainder := bound.Modulus, bound.Remainder
	if modulus <= 0 || remainder < 0 {
		// transformPartitionBound refused it, or a snapshot holds it.
		return nil
	}
	notFactor := func() error {
		return errInvalidObjectDefinition("every hash partition modulus must be a factor of the next larger modulus")
	}
	// The greatest existing (modulus, remainder) at or below the new one.
	offset := -1
	for i, p := range hash {
		pb := p.PartitionBound
		if pb.Modulus < modulus || pb.Modulus == modulus && pb.Remainder <= remainder {
			offset = i
		}
	}
	if offset < 0 {
		if hash[0].PartitionBound.Modulus%modulus != 0 {
			return notFactor()
		}
	} else {
		if modulus%hash[offset].PartitionBound.Modulus != 0 {
			return notFactor()
		}
		if offset+1 < len(hash) && hash[offset+1].PartitionBound.Modulus%modulus != 0 {
			return notFactor()
		}
	}
	// PostgreSQL marks the remainders below the greatest modulus each
	// partition takes, and walks the new partition's from its remainder (that
	// modulo the greatest, when greater) up in steps of its modulus. The
	// moduli divide one another, so the walk meets a partition exactly when
	// the two remainders agree modulo the smaller modulus: first where it
	// starts when the partition's modulus divides the new one, and at the
	// partition's remainder otherwise. That is read here without marking
	// anything, whose cost would grow with the modulus.
	greatest := hash[len(hash)-1].PartitionBound.Modulus
	start := remainder
	if start >= greatest {
		start %= greatest
	}
	var with *Relation
	first := 0
	for _, p := range hash {
		pm, pr := p.PartitionBound.Modulus, p.PartitionBound.Remainder
		least := min(modulus, pm)
		if remainder%least != pr%least {
			continue
		}
		at := start
		if pm > modulus {
			at = pr
		}
		if with == nil || at < first {
			with, first = p, at
		}
	}
	if with != nil {
		return overlap(with)
	}
	return nil
}
