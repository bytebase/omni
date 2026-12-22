package catalog

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// storedExprMatcher compares an expression stored on one table with one
// stored on another, a parent and its child, as PostgreSQL compares them
// when it attaches one to the other: a column of the first stands for the
// second's column of the same name.
//
// PostgreSQL stores a constant as its value, which the type's input
// function read, and compares or prints that value. The catalog keeps the
// literal as written and runs no input function, so it can read the value
// only of a type whose literal is its value: an integer, a boolean, and a
// string type without a length. Two constants of one such type compare by
// value; two of another type that are written differently may be one value
// ('2024-1-1' and '2024-01-01' are one date), and are taken to be.
type storedExprMatcher struct {
	c      *Catalog
	attmap map[int16]int16 // the first table's column numbers to the second's
	// folded compares the expressions as eval_const_expressions leaves
	// them, as an index's are compared: a part that reads no column is a
	// constant.
	folded bool
	// constant remembers which parts are constants, each read once.
	constant map[AnalyzedExpr]bool
}

// newStoredExprMatcher returns a matcher of expressions stored on from with
// those stored on to.
func (c *Catalog) newStoredExprMatcher(from, to *Relation, folded bool) *storedExprMatcher {
	attmap := make(map[int16]int16, len(from.Columns))
	for _, col := range from.Columns {
		if i, ok := to.colByName[col.Name]; ok {
			attmap[col.AttNum] = to.Columns[i].AttNum
		}
	}
	return &storedExprMatcher{c: c, attmap: attmap, folded: folded, constant: make(map[AnalyzedExpr]bool)}
}

// storedExprsMatch reports whether the expression a stored on from, a CHECK
// constraint's or a generated column's, may read as the expression b stored
// on to: each prints as its table's columns are named now, and the two
// texts must be the same.
//
// pg: src/backend/commands/tablecmds.c — constraints_equivalent, decompile_conbin
// pg: src/backend/commands/tablecmds.c:16219 (REL_15_20) — MergeAttributesIntoExisting
func (c *Catalog) storedExprsMatch(from *Relation, a AnalyzedExpr, to *Relation, b AnalyzedExpr) bool {
	if c.exprText(from, a) == c.exprText(to, b) {
		return true
	}
	return c.newStoredExprMatcher(from, to, false).match(a, b)
}

// indexExpressionsMatch reports whether the expression columns and the
// predicate of cidx, an index of child, may be those of pidx, an index of
// parent: printed alike and calling the same functions and operators, or
// alike to equal() once eval_const_expressions has folded the parts of each
// that read no column, parent's columns read as child's.
//
// pg: src/backend/catalog/index.c — CompareIndexInfo
// pg: src/backend/utils/cache/relcache.c — RelationGetIndexExpressions, RelationGetIndexPredicate
func (c *Catalog) indexExpressionsMatch(child *Relation, cidx *Index, parent *Relation, pidx *Index) bool {
	if len(cidx.Exprs) != len(pidx.Exprs) || (cidx.WhereClause == "") != (pidx.WhereClause == "") {
		return false
	}
	if len(pidx.Exprs) == 0 && pidx.WhereClause == "" {
		return true
	}
	// The text names a function or operator as the search path finds it,
	// so two indexes written alike may call different ones.
	if slices.Equal(cidx.Exprs, pidx.Exprs) && cidx.WhereClause == pidx.WhereClause && slices.Equal(c.indexRoutines(cidx), c.indexRoutines(pidx)) {
		return true
	}
	// An expression a snapshot keeps as written matches by its text alone.
	if len(cidx.AnalyzedExprs) != len(cidx.Exprs) || len(pidx.AnalyzedExprs) != len(pidx.Exprs) ||
		slices.Contains(cidx.AnalyzedExprs, nil) || slices.Contains(pidx.AnalyzedExprs, nil) ||
		(cidx.AnalyzedWhere == nil) != (cidx.WhereClause == "") || (pidx.AnalyzedWhere == nil) != (pidx.WhereClause == "") {
		return false
	}
	m := c.newStoredExprMatcher(parent, child, true)
	for i, e := range pidx.AnalyzedExprs {
		if !m.match(e, cidx.AnalyzedExprs[i]) {
			return false
		}
	}
	return m.match(pidx.AnalyzedWhere, cidx.AnalyzedWhere)
}

// match reports whether a may be b.
func (m *storedExprMatcher) match(a, b AnalyzedExpr) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	a, b = m.arrayOfCasts(a), m.arrayOfCasts(b)
	if m.folded && m.isConstant(a) && m.isConstant(b) {
		return a.exprType() == b.exprType() && m.foldedCollation(a) == m.foldedCollation(b) && foldedConstantsMayMatch(a, b)
	}
	switch x := a.(type) {
	case *VarExpr:
		y, ok := b.(*VarExpr)
		if !ok || x.LevelsUp != 0 || y.LevelsUp != 0 || x.RangeIdx != y.RangeIdx || x.AttNum == 0 {
			// A whole-row reference names its own table's row type.
			return false
		}
		attnum, mapped := m.attmap[x.AttNum]
		if x.AttNum < 0 {
			attnum, mapped = x.AttNum, true
		}
		return mapped && attnum == y.AttNum && x.TypeOID == y.TypeOID && x.TypeMod == y.TypeMod && x.Collation == y.Collation
	case *ConstExpr:
		y, ok := b.(*ConstExpr)
		return ok && x.TypeOID == y.TypeOID && x.TypeMod == y.TypeMod && x.Collation == y.Collation && constsMayMatch(x, y)
	case *CollateExprQ:
		// A collation prints by its name as the search path finds it.
		y, ok := b.(*CollateExprQ)
		if !ok || (x.CollOID != 0 && y.CollOID != 0 && x.CollOID != y.CollOID) || (x.CollOID == 0 || y.CollOID == 0) && x.CollName != y.CollName {
			return false
		}
		return m.match(x.Arg, y.Arg)
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	if va.Type() != vb.Type() {
		return false
	}
	if va.Kind() == reflect.Pointer {
		va, vb = va.Elem(), vb.Elem()
	}
	return m.values(va, vb)
}

var analyzedExprType = reflect.TypeFor[AnalyzedExpr]()

// values compares two values of one type field by field, the expressions
// nested in them matched. How a coercion or call was written counts only
// where it prints: equal() leaves it out, and an index is compared with
// equal(); a stored CHECK prints a cast written as a call as a call, and an
// implicit cast where an operator's or a function's argument is shown as an
// explicit one is.
//
// pg: src/backend/nodes/equalfuncs.c — equal (COMPARE_COERCIONFORM_FIELD)
// pg: src/backend/utils/adt/ruleutils.c — get_func_expr, get_oper_expr (showimplicit)
func (m *storedExprMatcher) values(a, b reflect.Value) bool {
	if a.IsValid() != b.IsValid() {
		return false
	}
	if !a.IsValid() {
		return true
	}
	if a.Type() != b.Type() {
		return false
	}
	switch a.Kind() {
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		if a.Type() == analyzedExprType || a.Kind() == reflect.Pointer && a.Type().Implements(analyzedExprType) {
			return m.match(a.Interface().(AnalyzedExpr), b.Interface().(AnalyzedExpr))
		}
		return m.values(a.Elem(), b.Elem())
	case reflect.Slice:
		if a.Len() != b.Len() {
			return false
		}
		for i := range a.Len() {
			if !m.values(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Struct:
		for i := range a.NumField() {
			f := a.Type().Field(i)
			if !f.IsExported() {
				continue
			}
			if f.Type.Kind() == reflect.Uint8 && strings.HasSuffix(f.Name, "Format") || f.Name == "SQLSyntax" {
				if !m.folded && printedFormat(a.Field(i)) != printedFormat(b.Field(i)) {
					return false
				}
				continue
			}
			if !m.values(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	}
	return a.Equal(b)
}

// printedFormat is how a call or coercion written as format prints: an
// implicit cast as an explicit one.
func printedFormat(format reflect.Value) any {
	if format.Kind() == reflect.Uint8 && format.Uint() == 'i' {
		return uint64('e')
	}
	if format.Kind() == reflect.Uint8 {
		return format.Uint()
	}
	return format.Interface()
}

// arrayOfCasts reads, in a snapshot, the cast of an ARRAY[] constructor to
// an array type its elements relabel to as the constructor of the cast
// elements: PostgreSQL prints the first,
// (ARRAY['a'::character varying])::text[], for the array a varchar IN list
// builds, and reads that text back as the second,
// ARRAY[('a'::character varying)::text], which the snapshot holds. Outside
// a snapshot the two are what the statements built, and differ.
//
// pg: src/backend/parser/parse_expr.c — transformTypeCast (ARRAY[] input), transformAExprIn
// pg: src/backend/utils/adt/ruleutils.c — get_rule_expr (T_ArrayCoerceExpr)
func (m *storedExprMatcher) arrayOfCasts(e AnalyzedExpr) AnalyzedExpr {
	if !m.c.snapshot {
		return e
	}
	cast, ok := e.(*FuncCallExpr)
	if !ok || cast.FuncOID != 0 || len(cast.Args) != 1 {
		return e
	}
	arr, ok := cast.Args[0].(*ArrayExprQ)
	elem := m.c.getArrayElementType(cast.ResultType)
	if !ok || elem == 0 || len(arr.Elements) == 0 || arr.ArrayType == cast.ResultType {
		return e
	}
	if pathway, _ := m.c.FindCoercionPathway(arr.ElementType, elem, 'e'); pathway != CoercionRelabel {
		return e
	}
	out := &ArrayExprQ{ElementType: elem, ArrayType: cast.ResultType, Elements: make([]AnalyzedExpr, len(arr.Elements))}
	for i, el := range arr.Elements {
		if el == nil || el.exprType() != arr.ElementType {
			return e
		}
		out.Elements[i] = &RelabelExpr{Arg: el, ResultType: elem, TypeMod: -1, Format: 'e'}
	}
	return out
}

// isConstant reports whether eval_const_expressions folds e, an index's
// expression or a part of it, to a constant: it reads no column, and an
// index's functions are immutable.
//
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions
func (m *storedExprMatcher) isConstant(e AnalyzedExpr) bool {
	if constant, ok := m.constant[e]; ok {
		return constant
	}
	constant := true
	switch e.(type) {
	case *VarExpr, *ParamExpr, *SubLinkExpr, *AggExpr, *WindowFuncExpr, *SQLValueFuncExpr,
		*CoerceToDomainValueExpr, *SetOpColumnExpr:
		constant = false
	default:
		for _, child := range AnalyzedExprChildren(e) {
			if !m.isConstant(child) {
				constant = false
				break
			}
		}
	}
	m.constant[e] = constant
	return constant
}

// foldedCollation is the collation of the constant e folds to: none for a
// type that takes none, the one a COLLATE under e's coercions names, as
// PostgreSQL coerces beneath a COLLATE, or else e's own, its type's default
// when it has none.
//
// pg: src/backend/parser/parse_coerce.c — coerce_type (CollateExpr)
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator (T_CollateExpr)
func (m *storedExprMatcher) foldedCollation(e AnalyzedExpr) uint32 {
	if m.c.typeCollation(e.exprType()) == 0 {
		return 0
	}
	for n := e; n != nil; {
		switch v := n.(type) {
		case *RelabelExpr:
			n = v.Arg
			continue
		case *CoerceViaIOExpr:
			n = v.Arg
			continue
		case *CollateExprQ:
			if v.CollOID != 0 {
				return v.CollOID
			}
		}
		break
	}
	if coll := e.exprCollation(); coll != 0 {
		return coll
	}
	return DEFAULT_COLLATION_OID
}

// foldedConstantsMayMatch reports whether two expressions of one type that
// fold to constants may fold to one value. It is false only when both values
// can be read and differ.
func foldedConstantsMayMatch(a, b AnalyzedExpr) bool {
	if x, ok := a.(*ConstExpr); ok {
		if y, ok := b.(*ConstExpr); ok && x.IsNull != y.IsNull {
			return false
		}
	}
	x, ok1 := readConstant(a)
	y, ok2 := readConstant(b)
	return !ok1 || !ok2 || x == y
}

// readConstant returns the value a constant expression folds to, written
// out, when its value can be read: a constant whose literal is its value,
// under a COLLATE, a string or literal relabeled as a string type without a
// length, and an array of such, or the cast of one to another array of
// strings.
//
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions_mutator (T_CollateExpr, T_RelabelType, T_ArrayExpr, T_ArrayCoerceExpr)
func readConstant(e AnalyzedExpr) (string, bool) {
	switch v := e.(type) {
	case *CollateExprQ:
		return readConstant(v.Arg)
	case *ConstExpr:
		if v.IsNull {
			return "NULL", true
		}
		value, ok := constValue(v)
		return strconv.Quote(value), ok
	case *RelabelExpr:
		if v.TypeMod < 0 && isPlainStringType(v.ResultType) && (isPlainStringType(v.Arg.exprType()) || v.Arg.exprType() == UNKNOWNOID) {
			return readConstant(v.Arg)
		}
	case *ArrayExprQ:
		values := make([]string, len(v.Elements))
		for i, el := range v.Elements {
			value, ok := readConstant(el)
			if !ok {
				return "", false
			}
			values[i] = value
		}
		return "[" + strings.Join(values, ",") + "]", true
	case *FuncCallExpr:
		if v.FuncOID == 0 && len(v.Args) == 1 && isStringArrayType(v.ResultType) && isStringArrayType(v.Args[0].exprType()) {
			return readConstant(v.Args[0])
		}
	}
	return "", false
}

// constsMayMatch reports whether two constants of one type, typmod and
// collation may hold one value: both NULL, or values that are the same or
// that the catalog cannot read.
func constsMayMatch(x, y *ConstExpr) bool {
	if x.IsNull || y.IsNull {
		return x.IsNull == y.IsNull
	}
	if x.Value == y.Value {
		return true
	}
	a, ok1 := constValue(x)
	b, ok2 := constValue(y)
	return !ok1 || !ok2 || a == b
}

// constValue returns the value of a constant other than NULL, written out
// as its type's output function writes it, when the literal the catalog
// keeps is its value: an integer, a boolean, or a string of a type without
// a length, which a length would pad or cut.
//
// pg: src/backend/utils/adt/int.c — int4in
// pg: src/backend/utils/adt/bool.c — boolin
// pg: src/backend/utils/adt/varchar.c — bpcharin, varcharin
func constValue(v *ConstExpr) (string, bool) {
	switch v.TypeOID {
	case INT2OID, INT4OID, INT8OID:
		i, err := strconv.ParseInt(strings.TrimSpace(v.Value), 10, 64)
		return strconv.FormatInt(i, 10), err == nil
	case BOOLOID:
		b, ok := parseBoolConst(v.Value)
		return strconv.FormatBool(b), ok
	case TEXTOID, UNKNOWNOID:
		return v.Value, true
	case VARCHAROID, BPCHAROID:
		return v.Value, v.TypeMod < 0
	}
	return "", false
}

// isPlainStringType reports whether a value of t is its text: text, or
// varchar, which text relabels to and from.
func isPlainStringType(t uint32) bool {
	return t == TEXTOID || t == VARCHAROID
}

// isStringArrayType reports whether t is an array of text or varchar.
func isStringArrayType(t uint32) bool {
	return t == TEXTARRAYOID || t == VARCHARARRAYOID
}
