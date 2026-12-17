package catalog

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/deparse"
)

// analyzeExpr is the main expression analysis dispatcher.
func analyzeExpr(c *Catalog, expr nodes.ExprNode, scope *analyzerScope) (AnalyzedExpr, error) {
	switch n := expr.(type) {
	case *nodes.ColumnRef:
		return analyzeColumnRef(n, scope)
	case *nodes.IntLit:
		if n.Text != "" {
			return &ConstExprQ{Value: n.Text}, nil
		}
		return &ConstExprQ{Value: strconv.FormatInt(n.Value, 10)}, nil
	case *nodes.StringLit:
		return &ConstExprQ{Value: n.Value, IsString: true}, nil
	case *nodes.FloatLit:
		return &ConstExprQ{Value: n.Value}, nil
	case *nodes.NullLit:
		return &ConstExprQ{IsNull: true, Value: "NULL"}, nil
	case *nodes.BoolLit:
		if n.Value {
			return &ConstExprQ{Value: "TRUE"}, nil
		}
		return &ConstExprQ{Value: "FALSE"}, nil
	case *nodes.KeywordArg:
		return &ConstExprQ{Value: n.Keyword, Keyword: true}, nil
	case *nodes.NextValueForExpr, *nodes.PreviousValueForExpr:
		return nil, unsupportedAnalyzerExpr()
	case *nodes.DefaultExpr:
		if n.Column != "" {
			if _, err := analyzeColumnRef(&nodes.ColumnRef{Schema: n.Schema, Table: n.Table, Column: n.Column}, scope); err != nil {
				return nil, err
			}
		}
		return nil, unsupportedAnalyzerExpr()
	case *nodes.LikeExpr:
		left, err := analyzeExpr(c, n.Expr, scope)
		if err != nil {
			return nil, err
		}
		pat, err := analyzeExpr(c, n.Pattern, scope)
		if err != nil {
			return nil, err
		}
		if n.Escape != nil {
			if _, err := analyzeExpr(c, n.Escape, scope); err != nil {
				return nil, err
			}
			return nil, unsupportedAnalyzerExpr()
		}
		op := "LIKE"
		if n.Not {
			op = "NOT LIKE"
		}
		return &OpExprQ{Op: op, Left: left, Right: pat}, nil
	case *nodes.ExtractExpr:
		if _, err := analyzeExpr(c, n.Expr, scope); err != nil {
			return nil, err
		}
		return nil, unsupportedAnalyzerExpr()
	case *nodes.IntervalExpr:
		if _, err := analyzeExpr(c, n.Value, scope); err != nil {
			return nil, err
		}
		return nil, unsupportedAnalyzerExpr()
	case *nodes.CollateExpr:
		if _, err := analyzeExpr(c, n.Expr, scope); err != nil {
			return nil, err
		}
		return nil, unsupportedAnalyzerExpr()
	case *nodes.ConvertExpr:
		arg, err := analyzeExpr(c, n.Expr, scope)
		if err != nil {
			return nil, err
		}
		if n.TypeName != nil && n.Charset == "" {
			if rt, ok := convertTargetResolvedType(n.TypeName); ok {
				return &CastExprQ{Arg: arg, TargetType: rt}, nil
			}
		}
		return nil, unsupportedAnalyzerExpr()
	case *nodes.RowExpr:
		for _, item := range n.Items {
			if _, err := analyzeExpr(c, item, scope); err != nil {
				return nil, err
			}
		}
		return nil, unsupportedAnalyzerExpr()
	case *nodes.MatchExpr:
		for _, col := range n.Columns {
			if _, err := analyzeColumnRef(col, scope); err != nil {
				return nil, err
			}
		}
		if n.Against != nil {
			if _, err := analyzeExpr(c, n.Against, scope); err != nil {
				return nil, err
			}
		}
		return nil, unsupportedAnalyzerExpr()
	case *nodes.ParamMarkerExpr:
		// A `?` parameter marker cannot appear in a view definition — the only
		// thing this analyzer processes — and the engine rejects such a view.
		// Reject it here rather than carry a marker through the normalizing
		// deparse, which cannot round-trip its positional binding (a comma-form
		// LIMIT ?,? reverses the count/offset bindings).
		return nil, &Error{
			Code:     1351,
			SQLState: "HY000",
			Message:  "View's SELECT contains a '?' (parameter marker)",
		}
	case *nodes.FuncCallExpr:
		return analyzeFuncCall(c, n, scope)
	case *nodes.ParenExpr:
		return analyzeExpr(c, n.Expr, scope)
	case *nodes.BinaryExpr:
		return analyzeBinaryExpr(c, n, scope)
	case *nodes.UnaryExpr:
		return analyzeUnaryExpr(c, n, scope)
	case *nodes.InExpr:
		return analyzeInExpr(c, n, scope)
	case *nodes.BetweenExpr:
		return analyzeBetweenExpr(c, n, scope)
	case *nodes.IsExpr:
		return analyzeIsExpr(c, n, scope)
	case *nodes.CaseExpr:
		return analyzeCaseExpr(c, n, scope)
	case *nodes.CastExpr:
		return analyzeCastExpr(c, n, scope)
	case *nodes.PositionExpr:
		return analyzePositionExpr(c, n, scope)
	case *nodes.SubqueryExpr:
		return analyzeScalarSubquery(c, n, scope)
	case *nodes.ExistsExpr:
		return analyzeExistsSubquery(c, n, scope)
	default:
		return nil, unsupportedAnalyzerExpr()
	}
}

func unsupportedAnalyzerExpr() error {
	return &Error{
		Code:     0,
		SQLState: "HY000",
		Message:  "unsupported expression type in analyzer",
	}
}

// analyzeColumnRef resolves a column reference against the scope.
// Uses the Full resolution methods to support correlated subquery references
// (setting LevelsUp > 0 when the column comes from a parent scope).
func analyzeColumnRef(ref *nodes.ColumnRef, scope *analyzerScope) (AnalyzedExpr, error) {
	if ref.Schema != "" {
		rteIdx, attNum, levelsUp, err := scope.resolveSchemaQualifiedColumnFull(ref.Schema, ref.Table, ref.Column)
		if err != nil {
			return nil, err
		}
		return &VarExprQ{RangeIdx: rteIdx, AttNum: attNum, LevelsUp: levelsUp}, nil
	}
	if ref.Table != "" {
		rteIdx, attNum, levelsUp, err := scope.resolveQualifiedColumnFull(ref.Table, ref.Column)
		if err != nil {
			return nil, err
		}
		return &VarExprQ{RangeIdx: rteIdx, AttNum: attNum, LevelsUp: levelsUp}, nil
	}
	rteIdx, attNum, levelsUp, err := scope.resolveColumnFull(ref.Column)
	if err != nil {
		if scope.namesOutput(ref.Column) {
			return nil, unsupportedAnalyzerExpr()
		}
		return nil, err
	}
	return &VarExprQ{RangeIdx: rteIdx, AttNum: attNum, LevelsUp: levelsUp}, nil
}

// analyzeFuncCall resolves a function call expression.
func analyzeFuncCall(c *Catalog, fc *nodes.FuncCallExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	if c != nil && c.validatingViewBody && !c.loadingSDL {
		if err := c.validateViewFuncExists(fc, c.validatingViewDB); err != nil {
			return nil, err
		}
	}
	lower := strings.ToLower(fc.Name)
	// Sequence functions (NEXTVAL, LASTVAL, SETVAL) take a sequence table
	// identifier as their first argument, not a column reference. Analyze any
	// remaining value arguments for column validity, then fall back to the
	// unsupported-expression path so the sequence name is not misread as an
	// unknown column (1054) or represented as a plain column argument in the IR.
	if fc.Schema == "" && !fc.SpacedParen && !fc.NameQuoted && len(fc.Args) >= 1 &&
		(lower == "nextval" || lower == "lastval" || lower == "setval") {
		for _, arg := range fc.Args[1:] {
			if _, err := analyzeExpr(c, arg, scope); err != nil {
				return nil, err
			}
		}
		return nil, unsupportedAnalyzerExpr()
	}
	isQualifiedRoutine := fc.Schema != "" && !qualifiedBuiltin(fc, lower)
	var args []AnalyzedExpr
	handledTemporalPrecision := false
	if fc.Schema == "" && !fc.SpacedParen && !fc.NameQuoted && len(fc.Args) == 1 && isTemporalPrecisionFuncName(lower) {
		if fsp, ok := optTimePrecisionArg(fc); ok && fsp >= 0 && fsp <= 6 {
			handledTemporalPrecision = true
			if fsp > 0 {
				args = []AnalyzedExpr{&ConstExprQ{Value: strconv.Itoa(fsp)}}
			}
		}
	}
	if !handledTemporalPrecision {
		args = make([]AnalyzedExpr, 0, len(fc.Args))
		for _, arg := range fc.Args {
			a, err := analyzeExpr(c, arg, scope)
			if err != nil {
				if isQualifiedRoutine && (c == nil || !c.validatingViewBody) {
					var ce *Error
					if errors.As(err, &ce) && ce.Code == ErrNoSuchColumn {
						return nil, unsupportedAnalyzerExpr()
					}
				}
				return nil, err
			}
			if c != nil && c.validatingViewBody && fc.Schema == "" && geometryConstructors[lower] {
				if typ := knownArgType(arg, a, scope); typ != "" {
					return nil, &Error{Code: 4079, SQLState: "HY000", Message: fmt.Sprintf("Illegal parameter data type %s for operation '%s'", typ, lower)}
				}
			}
			args = append(args, a)
		}
	}
	if lower == "coalesce" || lower == "ifnull" {
		return &CoalesceExprQ{Args: args}, nil
	}
	// TRIM_ORACLE reads as oracle_schema.TRIM, which is another function than
	// TRIM: it returns NULL where TRIM returns ''. The name keeps the schema.
	if strings.EqualFold(fc.Schema, "oracle_schema") && fc.Package == "" && strings.HasPrefix(lower, "trim") {
		lower = "oracle_schema." + lower
	}
	// Any other qualified name calls a stored routine, a package's when it has
	// three parts, and keeps all of them: f(1) is another routine than
	// d.pkg.f(1). Only oracle_schema and mariadb_schema name builtins, TRIM
	// and SUBSTRING, through a qualifier.
	routine := ""
	if fc.Schema != "" && !qualifiedBuiltin(fc, lower) {
		raw := fc.RawName
		if raw == "" {
			raw = fc.Name
		}
		routine = quoteIdent(fc.Schema) + "."
		if fc.Package != "" {
			routine += quoteIdent(fc.Package) + "."
		}
		routine += quoteIdent(raw)
	}
	result := &FuncCallExprQ{
		Name:    lower,
		Routine: routine,
		Args:    args,
		// A spaced gated keyword is a generic call, not the builtin, so it is
		// never the aggregate: `count (a)` is a stored-function call, not COUNT.
		// Nor is a stored routine's call.
		IsAggregate: isAggregateFunc(fc.Name) && !fc.SpacedParen && routine == "",
		Distinct:    fc.Quantifier.RemovesDuplicates(),
		SpacedParen: fc.SpacedParen,
	}
	// PERCENTILE_CONT, PERCENTILE_DISC and MEDIAN carry their own window, a
	// PARTITION BY list or nothing, and the first two a WITHIN GROUP order:
	// neither parses without the other.
	if fc.WithinGroup || (lower == "median" && fc.Over != nil && fc.Schema == "") {
		if fc.WithinGroup && len(fc.OrderBy) == 1 {
			order, err := analyzeExpr(c, fc.OrderBy[0].Expr, scope)
			if err != nil {
				return nil, err
			}
			result.WithinGroup, result.WithinGroupDesc = order, fc.OrderBy[0].Desc
		}
		if fc.Over != nil {
			over := &WindowDefQ{}
			for _, e := range fc.Over.PartitionBy {
				a, err := analyzeExpr(c, e, scope)
				if err != nil {
					return nil, err
				}
				over.PartitionBy = append(over.PartitionBy, a)
			}
			result.Over = over
		}
	}
	// A dynamic column function's AS types are part of the call: COLUMN_GET
	// does not parse without one.
	if len(fc.ArgTypes) > 0 {
		result.ArgTypes = make([]string, len(fc.Args))
		for i := range fc.Args {
			result.ArgTypes[i] = deparse.DynColArgType(fc, i)
		}
	}
	// Analyze ORDER BY (e.g., GROUP_CONCAT) and window OVER expressions so
	// column references inside them are checked against scope.
	if !fc.WithinGroup {
		defer func(clause string) { scope.clause = clause }(scope.clause)
		scope.clause = "ORDER BY"
		for _, item := range fc.OrderBy {
			if item != nil && item.Expr != nil {
				if _, err := analyzeExpr(c, item.Expr, scope); err != nil {
					return nil, err
				}
			}
		}
		if fc.Over != nil {
			scope.clause = "GROUP BY"
			for _, e := range fc.Over.PartitionBy {
				if _, err := analyzeExpr(c, e, scope); err != nil {
					return nil, err
				}
			}
			scope.clause = "ORDER BY"
			for _, item := range fc.Over.OrderBy {
				if item != nil && item.Expr != nil {
					if _, err := analyzeExpr(c, item.Expr, scope); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	result.ResultType = functionReturnType(result.Name, result.Args)
	return result, nil
}

// geometryConstructors are the functions that build a geometry of the
// geometries they take.
var geometryConstructors = map[string]bool{
	"linestring": true, "polygon": true, "multipoint": true, "multilinestring": true,
	"multipolygon": true, "geometrycollection": true,
}

// knownArgType returns the type of an argument that is certainly no geometry, a
// literal or a column, as MariaDB names it, and "" for any other.
func knownArgType(arg nodes.ExprNode, analyzed AnalyzedExpr, scope *analyzerScope) string {
	switch x := arg.(type) {
	case *nodes.IntLit:
		return "int"
	case *nodes.StringLit:
		return "varchar"
	case *nodes.FloatLit:
		if !strings.ContainsAny(x.Value, "eE") {
			return "decimal"
		}
	}
	if v, ok := analyzed.(*VarExprQ); ok && v.LevelsUp == 0 {
		if entry, ok := scope.entryOfRTE(v.RangeIdx); ok {
			if typ := toLower(scope.cols[entry][v.AttNum-1].DataType); fixedTypes[typ] {
				return typ
			}
		}
	}
	return ""
}

// qualifiedBuiltin reports a qualified call that is still a builtin:
// oracle_schema's and mariadb_schema's TRIM and SUBSTRING, which the parser
// reads with their own syntax (the TRIM forms are named trim_leading and so on).
func qualifiedBuiltin(fc *nodes.FuncCallExpr, lower string) bool {
	if fc.Package != "" || !(strings.EqualFold(fc.Schema, "oracle_schema") || strings.EqualFold(fc.Schema, "mariadb_schema")) {
		return false
	}
	lower = strings.TrimPrefix(lower, "oracle_schema.")
	return strings.HasPrefix(lower, "trim") || lower == "substring" || lower == "substr"
}

// analyzePositionExpr resolves POSITION(substr IN str). The node has to be
// analyzed and not skipped: an unanalyzed expression fails the whole view
// body, createView then stores a nil AnalyzedQuery, and the view's columns get no type.
//
// mariadb:11.8.8 resolves POSITION(a IN b) to locate(a, b) and stores it that
// way, so that is the call this records. Its result type is the one LOCATE
// already gets from the function table, which is to say none: that table has
// no entry for either spelling.
func analyzePositionExpr(c *Catalog, pe *nodes.PositionExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	substr, err := analyzeExpr(c, pe.Substr, scope)
	if err != nil {
		return nil, err
	}
	str, err := analyzeExpr(c, pe.Str, scope)
	if err != nil {
		return nil, err
	}
	result := &FuncCallExprQ{Name: "locate", Args: []AnalyzedExpr{substr, str}}
	result.ResultType = functionReturnType(result.Name, result.Args)
	return result, nil
}

// analyzeBinaryExpr resolves a binary expression.
func analyzeBinaryExpr(c *Catalog, expr *nodes.BinaryExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	if sub, ok := expr.Right.(*nodes.SubqueryExpr); ok && sub.Quantifier != "" {
		return analyzeQuantifiedComparison(c, expr, sub, scope)
	}
	left, err := analyzeExpr(c, expr.Left, scope)
	if err != nil {
		return nil, err
	}
	right, err := analyzeExpr(c, expr.Right, scope)
	if err != nil {
		return nil, err
	}

	switch expr.Op {
	case nodes.BinOpAnd:
		return &BoolExprQ{Op: BoolAnd, Args: []AnalyzedExpr{left, right}}, nil
	case nodes.BinOpOr:
		return &BoolExprQ{Op: BoolOr, Args: []AnalyzedExpr{left, right}}, nil
	default:
		return &OpExprQ{Op: binaryOpToString(expr.Op), Left: left, Right: right}, nil
	}
}

// analyzeQuantifiedComparison resolves `x op {ANY|SOME|ALL} (SELECT ...)`. The
// parser keeps the quantifier on the subquery; read without it, the comparison
// is one against a scalar subquery. SOME is a synonym for ANY.
func analyzeQuantifiedComparison(c *Catalog, expr *nodes.BinaryExpr, sub *nodes.SubqueryExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	var kind SubLinkKind
	switch strings.ToUpper(sub.Quantifier) {
	case "ANY", "SOME":
		kind = SubLinkAny
	case "ALL":
		kind = SubLinkAll
	default:
		return nil, &Error{
			Code:     0,
			SQLState: "HY000",
			Message:  "unsupported subquery quantifier in analyzer: " + sub.Quantifier,
		}
	}
	left, err := analyzeExpr(c, expr.Left, scope)
	if err != nil {
		return nil, err
	}
	innerQ, err := c.analyzeSelectStmtIn(sub.Select, scope, scope.visibleCTEs(), scope.source)
	if err != nil {
		return nil, err
	}
	return &SubLinkExprQ{
		Kind:     kind,
		TestExpr: left,
		Op:       binaryOpToString(expr.Op),
		Subquery: innerQ,
	}, nil
}

// analyzeUnaryExpr resolves a unary expression.
func analyzeUnaryExpr(c *Catalog, expr *nodes.UnaryExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	operand, err := analyzeExpr(c, expr.Operand, scope)
	if err != nil {
		return nil, err
	}

	switch expr.Op {
	case nodes.UnaryPlus:
		return operand, nil
	case nodes.UnaryMinus:
		return &OpExprQ{Op: "-", Right: operand}, nil
	case nodes.UnaryNot:
		return &BoolExprQ{Op: BoolNot, Args: []AnalyzedExpr{operand}}, nil
	case nodes.UnaryBitNot:
		return &OpExprQ{Op: "~", Right: operand}, nil
	case nodes.UnaryBinary:
		return &OpExprQ{Op: "BINARY", Right: operand}, nil
	default:
		return nil, &Error{
			Code:     0,
			SQLState: "HY000",
			Message:  "unsupported unary operator in analyzer",
		}
	}
}

// analyzeInExpr resolves an IN expression.
func analyzeInExpr(c *Catalog, expr *nodes.InExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	arg, err := analyzeExpr(c, expr.Expr, scope)
	if err != nil {
		return nil, err
	}

	if expr.Select != nil {
		// IN (SELECT ...) / NOT IN (SELECT ...)
		innerQ, err := c.analyzeSelectStmtIn(expr.Select, scope, scope.visibleCTEs(), scope.source)
		if err != nil {
			return nil, err
		}
		subLink := &SubLinkExprQ{
			Kind:     SubLinkIn,
			TestExpr: arg,
			Op:       "=",
			Subquery: innerQ,
		}
		if expr.Not {
			return &BoolExprQ{Op: BoolNot, Args: []AnalyzedExpr{subLink}}, nil
		}
		return subLink, nil
	}

	list := make([]AnalyzedExpr, 0, len(expr.List))
	for _, item := range expr.List {
		a, err := analyzeExpr(c, item, scope)
		if err != nil {
			return nil, err
		}
		list = append(list, a)
	}

	return &InListExprQ{Arg: arg, List: list, Negated: expr.Not}, nil
}

// analyzeBetweenExpr resolves a BETWEEN expression.
func analyzeBetweenExpr(c *Catalog, expr *nodes.BetweenExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	arg, err := analyzeExpr(c, expr.Expr, scope)
	if err != nil {
		return nil, err
	}
	lower, err := analyzeExpr(c, expr.Low, scope)
	if err != nil {
		return nil, err
	}
	upper, err := analyzeExpr(c, expr.High, scope)
	if err != nil {
		return nil, err
	}

	return &BetweenExprQ{Arg: arg, Lower: lower, Upper: upper, Negated: expr.Not}, nil
}

// analyzeIsExpr resolves an IS expression.
func analyzeIsExpr(c *Catalog, expr *nodes.IsExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	arg, err := analyzeExpr(c, expr.Expr, scope)
	if err != nil {
		return nil, err
	}

	switch expr.Test {
	case nodes.IsNull:
		return &NullTestExprQ{Arg: arg, IsNull: !expr.Not}, nil
	case nodes.IsTrue:
		op := "IS TRUE"
		if expr.Not {
			op = "IS NOT TRUE"
		}
		return &OpExprQ{Op: op, Left: arg}, nil
	case nodes.IsFalse:
		op := "IS FALSE"
		if expr.Not {
			op = "IS NOT FALSE"
		}
		return &OpExprQ{Op: op, Left: arg}, nil
	case nodes.IsUnknown:
		op := "IS UNKNOWN"
		if expr.Not {
			op = "IS NOT UNKNOWN"
		}
		return &OpExprQ{Op: op, Left: arg}, nil
	default:
		return nil, &Error{
			Code:     0,
			SQLState: "HY000",
			Message:  "unsupported IS test type in analyzer",
		}
	}
}

// analyzeCaseExpr resolves a CASE expression.
func analyzeCaseExpr(c *Catalog, expr *nodes.CaseExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	var testExpr AnalyzedExpr
	if expr.Operand != nil {
		var err error
		testExpr, err = analyzeExpr(c, expr.Operand, scope)
		if err != nil {
			return nil, err
		}
	}

	whens := make([]*CaseWhenQ, 0, len(expr.Whens))
	for _, w := range expr.Whens {
		cond, err := analyzeExpr(c, w.Cond, scope)
		if err != nil {
			return nil, err
		}
		then, err := analyzeExpr(c, w.Result, scope)
		if err != nil {
			return nil, err
		}
		whens = append(whens, &CaseWhenQ{Cond: cond, Then: then})
	}

	var def AnalyzedExpr
	if expr.Default != nil {
		var err error
		def, err = analyzeExpr(c, expr.Default, scope)
		if err != nil {
			return nil, err
		}
	}

	return &CaseExprQ{TestExpr: testExpr, Args: whens, Default: def}, nil
}

// analyzeCastExpr resolves a CAST expression.
func analyzeCastExpr(c *Catalog, expr *nodes.CastExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	arg, err := analyzeExpr(c, expr.Expr, scope)
	if err != nil {
		return nil, err
	}

	var targetType *ResolvedType
	if expr.TypeName != nil {
		targetType = dataTypeToResolvedType(expr.TypeName)
	}

	return &CastExprQ{Arg: arg, TargetType: targetType}, nil
}

// convertTargetResolvedType maps a CONVERT(expr, type) target DataType to a
// ResolvedType when the IR can represent it without losing semantics (such as
// charset/collation modifiers, fractional-second precision, or unmapped types).
func convertTargetResolvedType(dt *nodes.DataType) (*ResolvedType, bool) {
	if dt == nil || dt.Charset != "" || dt.Collate != "" || dt.Binary {
		return nil, false
	}
	rt := dataTypeToResolvedType(dt)
	if rt.BaseType == BaseTypeUnknown {
		return nil, false
	}
	switch rt.BaseType {
	case BaseTypeDateTime, BaseTypeTime:
		if dt.Length > 0 {
			return nil, false
		}
	case BaseTypeFloat:
		if dt.Length > 0 || dt.Scale > 0 {
			return nil, false
		}
	}
	return rt, true
}

// dataTypeToResolvedType maps a parser DataType to a ResolvedType for CAST targets.
func dataTypeToResolvedType(dt *nodes.DataType) *ResolvedType {
	name := strings.ToLower(dt.Name)
	switch name {
	case "signed", "signed integer":
		return &ResolvedType{BaseType: BaseTypeBigInt}
	case "unsigned", "unsigned integer":
		return &ResolvedType{BaseType: BaseTypeBigInt, Unsigned: true}
	case "char", "varchar":
		rt := &ResolvedType{BaseType: BaseTypeChar}
		if dt.Length > 0 {
			rt.Length = dt.Length
		}
		return rt
	case "binary":
		rt := &ResolvedType{BaseType: BaseTypeBinary}
		if dt.Length > 0 {
			rt.Length = dt.Length
		}
		return rt
	case "decimal":
		return &ResolvedType{BaseType: BaseTypeDecimal, Precision: dt.Length, Scale: dt.Scale}
	case "date":
		return &ResolvedType{BaseType: BaseTypeDate}
	case "datetime":
		return &ResolvedType{BaseType: BaseTypeDateTime}
	case "time":
		return &ResolvedType{BaseType: BaseTypeTime}
	case "json":
		return &ResolvedType{BaseType: BaseTypeJSON}
	case "float":
		return &ResolvedType{BaseType: BaseTypeFloat}
	case "double":
		return &ResolvedType{BaseType: BaseTypeDouble}
	default:
		return &ResolvedType{BaseType: BaseTypeUnknown}
	}
}

// analyzeScalarSubquery resolves a scalar subquery expression: (SELECT ...).
func analyzeScalarSubquery(c *Catalog, subq *nodes.SubqueryExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	innerQ, err := c.analyzeSelectStmtIn(subq.Select, scope, scope.visibleCTEs(), scope.source)
	if err != nil {
		return nil, err
	}
	return &SubLinkExprQ{
		Kind:     SubLinkScalar,
		Subquery: innerQ,
	}, nil
}

// analyzeExistsSubquery resolves an EXISTS (SELECT ...) expression.
func analyzeExistsSubquery(c *Catalog, expr *nodes.ExistsExpr, scope *analyzerScope) (AnalyzedExpr, error) {
	innerQ, err := c.analyzeSelectStmtIn(expr.Select, scope, scope.visibleCTEs(), scope.source)
	if err != nil {
		return nil, err
	}
	return &SubLinkExprQ{
		Kind:     SubLinkExists,
		Subquery: innerQ,
	}, nil
}

// isTemporalPrecisionFuncName reports whether lower is a MariaDB temporal
// function taking an opt_time_precision argument.
func isTemporalPrecisionFuncName(lower string) bool {
	switch lower {
	case "now", "current_timestamp", "localtime", "localtimestamp", "sysdate",
		"utc_timestamp", "curtime", "current_time", "utc_time":
		return true
	default:
		return false
	}
}

// isAggregateFunc returns true if the function name is a known aggregate.
func isAggregateFunc(name string) bool {
	switch strings.ToLower(name) {
	case "count", "sum", "avg", "min", "max",
		"group_concat", "json_arrayagg", "json_objectagg",
		"bit_and", "bit_or", "bit_xor",
		"std", "stddev", "stddev_pop", "stddev_samp",
		"var_pop", "var_samp", "variance",
		"any_value":
		return true
	}
	return false
}
