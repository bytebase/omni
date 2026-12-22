package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// transformJsonFuncExpr analyzes JSON_EXISTS, JSON_VALUE and JSON_QUERY.
//
// pg: src/backend/parser/parse_expr.c — transformJsonFuncExpr
func (ac *analyzeCtx) transformJsonFuncExpr(n *nodes.JsonFuncExpr) (AnalyzedExpr, error) {
	out := &JsonExprQ{ResultTypMod: -1, Wrapper: int(n.Wrapper), Quotes: int(n.Quotes)}
	name := "JSON_VALUE"
	switch n.Op {
	case nodes.JSON_EXISTS_OP:
		out.Op, out.ResultType, name = JsonExprExists, BOOLOID, "JSON_EXISTS"
	case nodes.JSON_QUERY_OP:
		out.Op, out.ResultType = JsonExprQuery, JSONBOID
	default:
		out.Op, out.ResultType = JsonExprValue, TEXTOID
	}
	if n.Output != nil && n.Op != nodes.JSON_QUERY_OP {
		if f := n.Output.Format; f != nil && (f.FormatType != nodes.JS_FORMAT_DEFAULT || f.Encoding != nodes.JS_ENC_DEFAULT) {
			return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("cannot specify FORMAT JSON in RETURNING clause of %s()", name)}
		}
	}
	if err := checkJsonOptions(out, n.OnEmpty, n.OnError); err != nil {
		return nil, err
	}
	if err := ac.jsonInput(out, n.ContextItem, n.Pathspec, n.Passing); err != nil {
		return nil, err
	}
	if typ, typmod, has, err := ac.transformJsonOutput(n.Output, false); err != nil {
		return nil, err
	} else if has {
		out.ResultType, out.ResultTypMod = typ, typmod
	}
	return out, ac.jsonBehaviors(out, n.OnEmpty, n.OnError)
}

// jsonInput analyzes the document a SQL/JSON query function or JSON_TABLE
// reads, its path, and the values it passes to the path. The document is
// cast to jsonb; JSON_QUERY and JSON_TABLE format one that is not json as
// jsonb first.
//
// pg: src/backend/parser/parse_expr.c — transformJsonFuncExpr, transformJsonPassingArgs
func (ac *analyzeCtx) jsonInput(out *JsonExprQ, item *nodes.JsonValueExpr, path nodes.Node, passing *nodes.List) error {
	var err error
	if item != nil {
		format := nodes.JS_FORMAT_DEFAULT
		if out.Op == JsonExprQuery || out.Op == JsonExprTable {
			format = nodes.JS_FORMAT_JSONB
		}
		if out.Expr, err = ac.transformJsonValueArg(item, format, JSONBOID, false); err != nil {
			return err
		}
	}
	if spec, ok := path.(*nodes.JsonTablePathSpec); ok {
		path = spec.String
	}
	if path != nil {
		expr, err := ac.transformExpr(path)
		if err != nil {
			return err
		}
		typ := expr.exprType()
		if out.Path, err = ac.coerceToTargetType(expr, typ, JSONPATHOID, 'e', 'i'); err != nil {
			if typ == UNKNOWNOID {
				return err
			}
			return errDatatypeMismatch(fmt.Sprintf("JSON path expression must be of type jsonpath, not of type %s", ac.catalog.typeName(typ)))
		}
	}
	if passing != nil {
		for _, item := range passing.Items {
			arg, ok := item.(*nodes.JsonArgument)
			if !ok || arg.Val == nil {
				continue
			}
			expr, err := ac.transformJsonValueArg(arg.Val, nodes.JS_FORMAT_JSONB, 0, true)
			if err != nil {
				return err
			}
			out.Passing = append(out.Passing, expr)
			out.PassingNames = append(out.PassingNames, arg.Name)
		}
	}
	return nil
}

// checkJsonOptions refuses the quotes and the ON EMPTY and ON ERROR behaviors
// a SQL/JSON query function does not take.
//
// pg: src/backend/parser/parse_expr.c — transformJsonFuncExpr
func checkJsonOptions(out *JsonExprQ, onEmpty, onError *nodes.JsonBehavior) error {
	wrapped := nodes.JsonWrapper(out.Wrapper) == nodes.JSW_CONDITIONAL || nodes.JsonWrapper(out.Wrapper) == nodes.JSW_UNCONDITIONAL
	if wrapped && nodes.JsonQuotes(out.Quotes) == nodes.JS_QUOTES_OMIT {
		return &Error{Code: CodeSyntaxError, Message: "SQL/JSON QUOTES behavior must not be specified when WITH WRAPPER is used"}
	}
	check := func(b *nodes.JsonBehavior, on string) error {
		if b == nil {
			return nil
		}
		valid := b.Btype == nodes.JSON_BEHAVIOR_ERROR
		switch b.Btype {
		case nodes.JSON_BEHAVIOR_TRUE, nodes.JSON_BEHAVIOR_FALSE, nodes.JSON_BEHAVIOR_UNKNOWN:
			valid = out.Op == JsonExprExists && on == "ERROR"
		case nodes.JSON_BEHAVIOR_NULL, nodes.JSON_BEHAVIOR_DEFAULT:
			valid = out.Op == JsonExprValue || out.Op == JsonExprQuery
		case nodes.JSON_BEHAVIOR_EMPTY, nodes.JSON_BEHAVIOR_EMPTY_ARRAY:
			valid = out.Op == JsonExprQuery || out.Op == JsonExprTable
		case nodes.JSON_BEHAVIOR_EMPTY_OBJECT:
			valid = out.Op == JsonExprQuery
		}
		if !valid {
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("invalid ON %s behavior", on)}
		}
		return nil
	}
	if err := check(onEmpty, "EMPTY"); err != nil {
		return err
	}
	return check(onError, "ERROR")
}

// jsonBehaviors analyzes a SQL/JSON query function's ON EMPTY and ON ERROR.
//
// pg: src/backend/parser/parse_expr.c — transformJsonBehavior
func (ac *analyzeCtx) jsonBehaviors(out *JsonExprQ, onEmpty, onError *nodes.JsonBehavior) error {
	var err error
	if out.OnEmpty, err = ac.transformJsonBehavior(out, onEmpty); err != nil {
		return err
	}
	out.OnError, err = ac.transformJsonBehavior(out, onError)
	return err
}

func (ac *analyzeCtx) transformJsonBehavior(out *JsonExprQ, b *nodes.JsonBehavior) (*JsonBehaviorQ, error) {
	if b == nil {
		return nil, nil
	}
	q := &JsonBehaviorQ{Type: b.Btype}
	if b.Btype == nodes.JSON_BEHAVIOR_EMPTY {
		q.Type = nodes.JSON_BEHAVIOR_EMPTY_ARRAY
	}
	if b.Btype != nodes.JSON_BEHAVIOR_DEFAULT {
		return q, nil
	}
	srfs := ac.srfs
	expr, err := ac.transformExpr(b.Expr)
	if err != nil {
		return nil, err
	}
	c := ac.catalog
	strict := ac.strict()
	if strict && !validJsonBehaviorDefault(expr) {
		return nil, errDatatypeMismatch("can only specify a constant, non-aggregate function, or operator expression for DEFAULT")
	}
	if readsThisLevel(expr) {
		return nil, errDatatypeMismatch("DEFAULT expression must not contain column references")
	}
	if strict && ac.srfs != srfs {
		return nil, errDatatypeMismatch("DEFAULT expression must not return a set")
	}
	typ := expr.exprType()
	if strict && out.Op != JsonExprExists {
		exprColl := c.typeCollation(typ)
		if coll, ok := expr.(*CollateExprQ); ok {
			exprColl = coll.CollOID
		}
		if target := c.typeCollation(out.ResultType); target != 0 && exprColl != 0 && target != exprColl {
			return nil, &Error{Code: CodeCollationMismatch, Message: "collation of DEFAULT expression conflicts with RETURNING clause"}
		}
	}
	null, _ := expr.(*ConstExpr)
	isNull := null != nil && null.IsNull
	if typ == out.ResultType && (out.ResultTypMod < 0 || isNull) {
		q.Expr = expr
		return q, nil
	}
	// A NULL, a jsonb and a boolean but for an integer are coerced when the
	// function runs.
	if isNull || typ == JSONBOID || typ == BOOLOID && c.getBaseType(out.ResultType) != INT4OID {
		q.Expr = expr
		return q, nil
	}
	context := byte('e')
	if category := c.jsonTypeCategory(out.ResultType); category == 'S' || category == 'V' {
		context = 'a'
	}
	if strict && typ != UNKNOWNOID && !c.CanCoerce(typ, out.ResultType, context) {
		return nil, &Error{Code: CodeCannotCoerce, Message: fmt.Sprintf("cannot cast behavior expression of type %s to %s", c.formatType(typ, -1), c.formatType(out.ResultType, -1))}
	}
	q.Expr, err = ac.coerceToTargetType(expr, typ, out.ResultType, context, 'e')
	return q, err
}

// validJsonBehaviorDefault reports whether a DEFAULT behavior is a
// constant, a function or operator call, or one under coercions and COLLATE.
//
// pg: src/backend/parser/parse_expr.c — ValidJsonBehaviorDefaultExpr
func validJsonBehaviorDefault(e AnalyzedExpr) bool {
	switch v := e.(type) {
	case *ConstExpr, *FuncCallExpr, *OpExpr:
		return true
	case *RelabelExpr:
		return validJsonBehaviorDefault(v.Arg)
	case *CoerceViaIOExpr:
		return validJsonBehaviorDefault(v.Arg)
	case *CollateExprQ:
		return validJsonBehaviorDefault(v.Arg)
	}
	return false
}

// transformJsonTable analyzes a JSON_TABLE in FROM, which may read the items
// before it whether or not it says LATERAL.
//
// pg: src/backend/parser/parse_jsontable.c — transformJsonTable
func (ac *analyzeCtx) transformJsonTable(jt *nodes.JsonTable) (JoinNode, error) {
	doc := &JsonExprQ{Op: JsonExprTable, ResultTypMod: -1}
	if err := checkJsonOptions(doc, nil, jt.OnError); err != nil {
		return nil, err
	}
	if err := ac.jsonInput(doc, jt.ContextItem, jt.Pathspec, jt.Passing); err != nil {
		return nil, err
	}
	var err error
	if doc.OnError, err = ac.transformJsonBehavior(doc, jt.OnError); err != nil {
		return nil, err
	}
	names := make(map[string]bool)
	if err := jsonTableNames(jt.Pathspec, jt.Columns, names); err != nil {
		return nil, err
	}
	tf := &TableFuncQ{DocExpr: doc}
	paths := 0
	pathName := func(spec *nodes.JsonTablePathSpec) string {
		if spec != nil && spec.Name != "" {
			return spec.Name
		}
		for {
			name := fmt.Sprintf("json_table_path_%d", paths)
			paths++
			if !names[name] {
				return name
			}
		}
	}
	if tf.Json, err = ac.jsonTableLevel(tf, "", pathName(jt.Pathspec), jt.Columns, pathName); err != nil {
		return nil, err
	}

	rte := &RangeTableEntry{Kind: RTETableFunc, ERef: "json_table", TableFunc: tf}
	if jt.Alias != nil && jt.Alias.Aliasname != "" {
		rte.Alias, rte.ERef = jt.Alias.Aliasname, jt.Alias.Aliasname
	}
	for _, col := range tf.Columns {
		rte.ColNames = append(rte.ColNames, col.Name)
		rte.ColTypes = append(rte.ColTypes, col.TypeOID)
		rte.ColTypMods = append(rte.ColTypMods, col.TypeMod)
		rte.ColCollations = append(rte.ColCollations, ac.catalog.typeCollation(col.TypeOID))
	}
	return ac.addTableFunc(rte, jt.Alias, jt.Lateral)
}

// jsonTableLevel analyzes the columns of one COLUMNS list: its own, then
// those of each NESTED PATH in it.
//
// pg: src/backend/parser/parse_jsontable.c — transformJsonTableColumns, transformJsonTableNestedColumns
func (ac *analyzeCtx) jsonTableLevel(tf *TableFuncQ, path, name string, columns *nodes.List, pathName func(*nodes.JsonTablePathSpec) string) (*JsonTableLevelQ, error) {
	level := &JsonTableLevelQ{Path: path, PathName: name}
	if columns == nil {
		return level, nil
	}
	for _, item := range columns.Items {
		col, ok := item.(*nodes.JsonTableColumn)
		if !ok || col.Coltype == nodes.JTC_NESTED {
			continue
		}
		out, err := ac.jsonTableColumn(col)
		if err != nil {
			return nil, err
		}
		level.Columns = append(level.Columns, len(tf.Columns))
		tf.Columns = append(tf.Columns, out)
	}
	for _, item := range columns.Items {
		col, ok := item.(*nodes.JsonTableColumn)
		if !ok || col.Coltype != nodes.JTC_NESTED {
			continue
		}
		sub, err := ac.jsonTableLevel(tf, pathText(col.Pathspec), pathName(col.Pathspec), col.Columns, pathName)
		if err != nil {
			return nil, err
		}
		level.Nested = append(level.Nested, sub)
	}
	return level, nil
}

func (ac *analyzeCtx) jsonTableColumn(col *nodes.JsonTableColumn) (TableFuncColQ, error) {
	out := TableFuncColQ{Name: col.Name, TypeOID: INT4OID, TypeMod: -1, ForOrdinality: col.Coltype == nodes.JTC_FOR_ORDINALITY}
	if out.ForOrdinality {
		return out, nil
	}
	var err error
	if out.TypeOID, out.TypeMod, err = ac.catalog.resolveTypeName(col.TypeName); err != nil {
		return out, err
	}
	expr := &JsonExprQ{Op: JsonExprValue, ResultType: out.TypeOID, ResultTypMod: out.TypeMod, Wrapper: int(col.Wrapper), Quotes: int(col.Quotes)}
	switch {
	case col.Coltype == nodes.JTC_EXISTS:
		expr.Op = JsonExprExists
	case col.Coltype == nodes.JTC_FORMATTED || col.Wrapper != nodes.JSW_UNSPEC || col.Quotes != nodes.JS_QUOTES_UNSPEC || ac.catalog.jsonTableComposite(out.TypeOID):
		expr.Op = JsonExprQuery
	}
	path := pathText(col.Pathspec)
	if col.Pathspec == nil {
		path = `$."` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(col.Name) + `"`
	}
	expr.Path = &ConstExpr{TypeOID: JSONPATHOID, TypeMod: -1, Value: path}
	out.ColExpr = expr
	if err := checkJsonOptions(expr, col.OnEmpty, col.OnError); err != nil {
		return out, err
	}
	return out, ac.jsonBehaviors(expr, col.OnEmpty, col.OnError)
}

// jsonTableComposite reports whether a JSON_TABLE column of the type reads
// its path as JSON_QUERY does.
//
// pg: src/backend/parser/parse_jsontable.c — isCompositeType
func (c *Catalog) jsonTableComposite(typ uint32) bool {
	base := c.getBaseType(typ)
	return base == JSONOID || base == JSONBOID || base == RECORDOID || c.typeIsArray(base) || c.typeRelation(base) != nil
}

// pathText is the text of a path given as a literal.
func pathText(spec *nodes.JsonTablePathSpec) string {
	if spec == nil {
		return ""
	}
	if lit, ok := spec.String.(*nodes.A_Const); ok {
		if s, ok := lit.Val.(*nodes.String); ok {
			return s.Str
		}
	}
	return ""
}

// jsonTableNames refuses a name two columns or paths of a JSON_TABLE share.
//
// pg: src/backend/parser/parse_jsontable.c — CheckDuplicateColumnOrPathNames
func jsonTableNames(spec *nodes.JsonTablePathSpec, columns *nodes.List, seen map[string]bool) error {
	add := func(name string) error {
		if name != "" && seen[name] {
			return &Error{Code: CodeDuplicateAlias, Message: fmt.Sprintf("duplicate JSON_TABLE column or path name: %s", name)}
		}
		seen[name] = true
		return nil
	}
	if spec != nil {
		if err := add(spec.Name); err != nil {
			return err
		}
	}
	if columns == nil {
		return nil
	}
	for _, item := range columns.Items {
		col, ok := item.(*nodes.JsonTableColumn)
		if !ok {
			continue
		}
		if col.Coltype == nodes.JTC_NESTED {
			if err := jsonTableNames(col.Pathspec, col.Columns, seen); err != nil {
				return err
			}
		} else if err := add(col.Name); err != nil {
			return err
		}
	}
	return nil
}

// addTableFunc enters an XMLTABLE or JSON_TABLE in the range table. One that
// reads an item before it is LATERAL whether or not it says so.
//
// pg: src/backend/parser/parse_clause.c — transformRangeTableFunc (is_lateral)
func (ac *analyzeCtx) addTableFunc(rte *RangeTableEntry, alias *nodes.Alias, lateral bool) (JoinNode, error) {
	var err error
	if rte.aliasColumns, err = applyColumnAliases(alias, rte.ERef, rte.ColNames); err != nil {
		return nil, err
	}
	tf := rte.TableFunc
	exprs := []AnalyzedExpr{tf.DocExpr, tf.RowExpr}
	for _, ns := range tf.Namespaces {
		exprs = append(exprs, ns.Expr)
	}
	for _, col := range tf.Columns {
		exprs = append(exprs, col.ColExpr, col.DefaultExpr)
	}
	rte.Lateral = lateral || readsThisLevel(exprs...)
	ac.query.RangeTable = append(ac.query.RangeTable, rte)
	return &RangeTableRef{RTIndex: len(ac.query.RangeTable) - 1}, nil
}

// readsThisLevel reports whether an expression reads a column of its own
// query level, including from a subquery in it.
//
// pg: src/backend/optimizer/util/var.c — contain_vars_of_level
func readsThisLevel(exprs ...AnalyzedExpr) bool {
	found := false
	for _, expr := range exprs {
		if expr == nil {
			continue
		}
		walkLevels(expr, 0, func(e AnalyzedExpr, down int) bool {
			if v, ok := e.(*VarExpr); ok && v.LevelsUp == down {
				found = true
			}
			return !found
		})
	}
	return found
}
