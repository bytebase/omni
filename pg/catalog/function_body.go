package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/parser"
)

// sqlFnParams are the input parameters of the SQL function whose body is
// bound. A name no column takes is one of them, bare or qualified with the
// function's name, and $n is the nth.
//
// pg: src/backend/executor/functions.c — sql_fn_post_column_ref, sql_fn_param_ref
type sqlFnParams struct {
	name    string
	procOID uint32 // set once the function has its OID; it names the function in a deparse
	names   []string
	types   []uint32
}

func (p *sqlFnParams) lookup(name string) int {
	if p == nil || name == "" {
		return 0
	}
	for i, n := range p.names {
		if n == name {
			return i + 1
		}
	}
	return 0
}

// reference returns what a name refers to when its first part is a parameter,
// bare or after the function's name: the parameter, or a field or all the
// fields of it. It returns nil for any other name.
func (p *sqlFnParams) reference(name []nodes.Node) nodes.Node {
	num, fields := 0, []nodes.Node(nil)
	if len(name) > 1 && stringVal(name[0]) == p.name {
		num, fields = p.lookup(stringVal(name[1])), name[2:]
	}
	if num == 0 && len(name) < 3 {
		num, fields = p.lookup(stringVal(name[0])), name[1:]
	}
	if num == 0 {
		return nil
	}
	param := &nodes.ParamRef{Number: num}
	if len(fields) == 0 {
		return param
	}
	return &nodes.A_Indirection{Arg: param, Indirection: &nodes.List{Items: fields}}
}

// sqlBody is a routine's SQL-standard body.
type sqlBody struct {
	atomic bool // BEGIN ATOMIC, or a RETURN alone
	stmts  []*storedQuery
	fn     *sqlFnParams
}

// sqlFnInputParams returns the parameters a SQL function's body can name:
// its IN, INOUT and VARIADIC ones.
func sqlFnInputParams(name string, params *nodes.List, argOIDs []uint32) *sqlFnParams {
	fn := &sqlFnParams{name: name, types: argOIDs}
	if params != nil {
		for _, item := range params.Items {
			fp, ok := item.(*nodes.FunctionParameter)
			if !ok || fp.Mode == nodes.FUNC_PARAM_OUT || fp.Mode == nodes.FUNC_PARAM_TABLE {
				continue
			}
			fn.names = append(fn.names, fp.Name)
		}
	}
	for len(fn.names) < len(fn.types) {
		fn.names = append(fn.names, "")
	}
	return fn
}

// sqlBodyStmts returns the statements of a SQL-standard body: the RETURN
// statement, or those between BEGIN ATOMIC and END.
func sqlBodyStmts(sqlBody nodes.Node) []nodes.Node {
	switch n := sqlBody.(type) {
	case nil:
		return nil
	case *nodes.List:
		stmts := n.Items
		if len(n.Items) == 1 {
			if inner, ok := n.Items[0].(*nodes.List); ok {
				stmts = inner.Items
			}
		}
		return stmts
	default:
		return []nodes.Node{sqlBody}
	}
}

// analyzeBodyStmt analyzes a statement of a SQL routine's body, or with a nil
// fn one outside any routine.
func (c *Catalog) analyzeBodyStmt(n nodes.Node, fn *sqlFnParams) (*Query, error) {
	opts := AnalyzeOptions{DisallowParams: fn == nil, fn: fn, OpaqueUnknownFunctions: c.snapshot}
	if fn != nil {
		opts.ParamTypes = fn.types
	}
	return c.analyzeStmt(n, opts)
}

// refuseInto refuses SELECT INTO, which a body or a rule may not hold.
func refuseInto(n nodes.Node) error {
	if sel, ok := n.(*nodes.SelectStmt); ok && sel.IntoClause != nil {
		return &Error{Code: CodeSyntaxError, Message: "SELECT ... INTO is not allowed here"}
	}
	return nil
}

// analyzeSQLFunctionBody analyzes each statement of a SQL function's string
// body as CREATE FUNCTION does, which refuses a body naming what does not
// exist. A utility statement is not analyzed, and nothing a statement would
// create is there for the statements after it. It returns the last
// statement, nil for a utility one.
//
// pg: src/backend/executor/functions.c — fmgr_sql_validator
func (c *Catalog) analyzeSQLFunctionBody(stmts []nodes.Node, fn *sqlFnParams) (last *Query, err error) {
	for _, s := range stmts {
		last = nil
		switch v := unwrapRawStmt(s).(type) {
		case *nodes.SelectStmt:
			if v.IntoClause == nil { // SELECT INTO is CREATE TABLE AS
				last, err = c.analyzeBodyStmt(v, fn)
			}
		case *nodes.InsertStmt, *nodes.UpdateStmt, *nodes.DeleteStmt, *nodes.MergeStmt, *nodes.ReturnStmt:
			last, err = c.analyzeBodyStmt(v, fn)
		case *nodes.CallStmt:
			_, err = c.checkCall(v.Funccall, fn)
		}
		if err != nil {
			return nil, err
		}
	}
	return last, nil
}

// analyzeSQLStandardBody analyzes the statements of a SQL-standard body
// (RETURN, or BEGIN ATOMIC's). It refuses a utility statement, after
// analyzing the query a CALL, EXPLAIN, DECLARE CURSOR or CREATE TABLE AS
// holds.
//
// pg: src/backend/commands/functioncmds.c — interpret_AS_clause
func (c *Catalog) analyzeSQLStandardBody(stmts []nodes.Node, fn *sqlFnParams) ([]*storedQuery, error) {
	var out []*storedQuery
	for _, s := range stmts {
		s = unwrapRawStmt(s)
		if err := refuseInto(s); err != nil {
			return nil, err
		}
		var held nodes.Node
		switch v := s.(type) {
		case *nodes.SelectStmt, *nodes.InsertStmt, *nodes.UpdateStmt, *nodes.DeleteStmt, *nodes.MergeStmt, *nodes.ReturnStmt:
			stored, err := c.storeQuery(s, func() (*Query, error) { return c.analyzeBodyStmt(v, fn) })
			if err != nil {
				return nil, err
			}
			out = append(out, stored)
			continue
		case *nodes.CallStmt:
			if _, err := c.checkCall(v.Funccall, fn); err != nil {
				return nil, err
			}
		case *nodes.ExplainStmt:
			held = v.Query
		case *nodes.DeclareCursorStmt:
			held = v.Query
		case *nodes.CreateTableAsStmt:
			held = v.Query
		}
		if isDML(held) && !c.snapshot {
			if _, err := c.analyzeBodyStmt(held, fn); err != nil {
				return nil, err
			}
		}
		return nil, &Error{
			Code:    CodeFeatureNotSupported,
			Message: fmt.Sprintf("%s is not yet supported in unquoted SQL function body", commandTag(s)),
		}
	}
	return out, nil
}

// deparseSQLBody prints a SQL-standard body: BEGIN ATOMIC's statements, or a
// RETURN alone.
//
// pg: src/backend/utils/adt/ruleutils.c — print_function_sqlbody
func (c *Catalog) deparseSQLBody(body *sqlBody) string {
	d := &deparseCtx{catalog: c, buf: &bytes.Buffer{}, hasParentNamespace: true, fn: body.fn}
	if !body.atomic {
		return c.deparseBodyStmt(d, body.stmts[0])
	}
	d.prettyIndent = true
	d.buf.WriteString("BEGIN ATOMIC\n")
	for _, s := range body.stmts {
		d.indentLevel = 1
		c.deparseBodyStmt(d, s)
		d.buf.WriteString(";\n")
	}
	d.buf.WriteString("END")
	return d.buf.String()
}

func (c *Catalog) deparseBodyStmt(d *deparseCtx, s *storedQuery) string {
	if s.query != nil {
		d.getQueryDef(s.query)
	} else {
		if d.prettyIndent {
			d.buf.WriteByte(' ')
		}
		d.buf.WriteString(s.text)
	}
	return d.buf.String()
}

// checkSQLFunctionBody runs what fmgr_sql_validator checks of a string body
// when check_function_bodies is on: every statement parses and, unless an
// argument is polymorphic, is analyzed, and the last one returns the
// function's result type.
//
// pg: src/backend/executor/functions.c — fmgr_sql_validator
func (c *Catalog) checkSQLFunctionBody(body string, fn *sqlFnParams, kind byte, retType uint32, outTypes []uint32) error {
	list, err := c.parseSQL(body)
	if err != nil {
		var syntax *parser.ParseError
		if errors.As(err, &syntax) {
			code := syntax.Code
			if code == "" {
				code = CodeSyntaxError
			}
			return &Error{Code: code, Message: syntax.Message}
		}
		return err
	}
	if err := c.refuseReleaseSyntax(list); err != nil {
		return err
	}
	for _, t := range fn.types {
		if isPolymorphic(t) {
			return nil
		}
	}
	var stmts []nodes.Node
	if list != nil {
		stmts = list.Items
	}
	return c.judgeBody(func() error {
		last, err := c.analyzeSQLFunctionBody(stmts, fn)
		if err != nil {
			return err
		}
		return c.checkSQLFunctionResult(last, kind, retType, outTypes)
	})
}

// judgeBody runs check, which analyzes a body, as a catalog built from SQL
// does. A snapshot keeps a body naming what it does not hold, but a session
// that turns check_function_bodies on asks that a body be checked against
// what the catalog holds.
func (c *Catalog) judgeBody(check func() error) error {
	if !c.snapshot || !c.checkFunctionBodies() {
		return check()
	}
	c.snapshot = false
	defer func() { c.snapshot = true }()
	return check()
}

// checkFunctionBodies reports the session's check_function_bodies, which
// pg_dump turns off so a function may name what is created after it. A
// catalog loaded from a snapshot checks no body unless the session sets it
// on: a name the snapshot does not hold may still exist on the server.
func (c *Catalog) checkFunctionBodies() bool {
	switch strings.Trim(strings.ToLower(c.sessionSettings["check_function_bodies"]), "'\" ") {
	case "off", "false", "0", "no", "f", "n":
		return false
	case "on", "true", "1", "yes", "t", "y":
		return !c.installingSnapshot
	}
	return !c.snapshot && !c.installingSnapshot
}

// checkSQLFunctionResult checks that the last statement of a SQL function
// returns what the function is declared to: one column coercible by
// assignment to a scalar result, or the columns of a row result. last is nil
// for a utility statement.
//
// pg: src/backend/executor/functions.c — check_sql_fn_retval
func (c *Catalog) checkSQLFunctionResult(last *Query, kind byte, retType uint32, outTypes []uint32) error {
	if retType == VOIDOID || kind == 'p' || isPolymorphic(retType) {
		return nil
	}
	mismatch := func(detail string) error {
		return &Error{
			Code:    CodeInvalidFunctionDefinition,
			Message: fmt.Sprintf("return type mismatch in function declared to return %s: %s", c.FormatType(retType, -1), detail),
		}
	}
	if last == nil || last.DML != nil && len(last.DML.ReturningList) == 0 {
		return mismatch("Function's final statement must be SELECT or INSERT/UPDATE/DELETE/MERGE RETURNING.")
	}
	var cols []uint32
	for _, te := range last.output() {
		cols = append(cols, te.Expr.exprType())
	}
	coercible := func(from, to uint32) bool {
		switch {
		case from == 0 || isPolymorphic(from) || isPolymorphic(to):
			return true // a type the catalog does not resolve
		case from == UNKNOWNOID:
			from = TEXTOID // a result column's literal resolves to text
		}
		return from == to || c.CanCoerce(from, to, 'a')
	}
	typ := c.typeByOID[retType]
	if typ == nil {
		return nil
	}
	switch {
	case typ.Type == 'c' || retType == RECORDOID:
		if len(cols) == 1 && cols[0] == RECORDOID && retType != RECORDOID {
			ac := &analyzeCtx{catalog: c, query: last}
			if rel := c.relationByOID[typ.RelID]; rel != nil {
				_, err := ac.coerceRecordToComplex(last.output()[0].Expr, retType, rel, 'i')
				return err
			}
		}
		if len(cols) == 1 && kind != 'p' && cols[0] != 0 && (cols[0] == RECORDOID || coercible(cols[0], retType)) {
			return nil
		}
		var want []uint32
		if retType == RECORDOID {
			if len(outTypes) == 0 {
				return nil
			}
			want = outTypes
		} else {
			rel := c.relationByOID[typ.RelID]
			if rel == nil {
				return nil
			}
			for _, col := range rel.Columns {
				want = append(want, col.TypeOID)
			}
		}
		if len(cols) > len(want) {
			return mismatch("Final statement returns too many columns.")
		}
		for i, t := range cols {
			if !coercible(t, want[i]) {
				return mismatch(fmt.Sprintf("Final statement returns %s instead of %s at column %d.", c.FormatType(t, -1), c.FormatType(want[i], -1), i+1))
			}
		}
		if len(cols) < len(want) {
			return mismatch("Final statement returns too few columns.")
		}
	case typ.Type == 'p':
		return nil
	default:
		if len(cols) != 1 {
			return mismatch("Final statement must return exactly one column.")
		}
		if !coercible(cols[0], retType) {
			return mismatch(fmt.Sprintf("Actual return type is %s.", c.FormatType(cols[0], -1)))
		}
	}
	return nil
}

// checkCall resolves the procedure a CALL names among the routines on the
// search path, and returns its OID, or 0 for one only the server can tell.
//
// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (proc_call)
func (c *Catalog) checkCall(fc *nodes.FuncCall, fn *sqlFnParams) (uint32, error) {
	if fc == nil {
		return 0, nil
	}
	opts := AnalyzeOptions{DisallowParams: fn == nil, fn: fn}
	if fn != nil {
		opts.ParamTypes = fn.types
	}
	ac := &analyzeCtx{catalog: c, query: &Query{}, opts: opts}
	var argTypes []uint32
	var argNames []string
	if fc.Args != nil {
		for i, arg := range fc.Args.Items {
			name := ""
			if na, ok := arg.(*nodes.NamedArgExpr); ok && na != nil {
				name, arg = na.Name, na.Arg
			}
			expr, err := ac.transformClause(arg, clauseCall)
			if err != nil && c.snapshot {
				return 0, nil
			}
			if err != nil {
				return 0, err
			}
			argTypes = append(argTypes, expr.exprType())
			if name != "" && argNames == nil {
				argNames = make([]string, i, len(fc.Args.Items))
			}
			if argNames != nil {
				argNames = append(argNames, name)
			}
		}
	}
	schemaName, name := qualifiedName(fc.Funcname)
	var searchNS []uint32
	if schemaName != "" {
		ns := c.schemaByName[schemaName]
		if ns == nil {
			return 0, errUndefinedSchema(schemaName)
		}
		searchNS = []uint32{ns.OID}
	} else {
		searchNS = c.routineSearchPathWithCatalog()
	}
	// Every routine visible on the search path is a candidate; one in a
	// later schema with the signature of an earlier one is hidden.
	// pg: src/backend/catalog/namespace.c — FuncnameGetCandidates
	var candidates []*BuiltinProc
	for _, nsOID := range searchNS {
		for _, p := range c.procByName[name] {
			pNS := uint32(PGCatalogNamespace)
			if p.OID >= FirstNormalObjectId {
				up := c.userProcs[p.OID]
				if up == nil || up.Schema == nil {
					continue
				}
				pNS = up.Schema.OID
			}
			if pNS != nsOID || slices.ContainsFunc(candidates, func(q *BuiltinProc) bool { return slices.Equal(q.ArgTypes, p.ArgTypes) }) {
				continue
			}
			candidates = append(candidates, p)
		}
	}
	// CALL passes an argument for each OUT parameter too, which the call
	// signature here leaves out; accept a call to such a procedure.
	for _, p := range candidates {
		if up := c.userProcs[p.OID]; up != nil && p.Kind == 'p' && slices.Contains(up.ArgModes, 'o') {
			return 0, nil
		}
	}
	undefined := &Error{
		Code:    CodeUndefinedFunction,
		Message: fmt.Sprintf("procedure %s(%s) does not exist", name, c.formatArgTypes(argTypes)),
	}
	if len(candidates) == 0 {
		return 0, undefined
	}
	best, _, err := c.resolveFuncOverload(candidates, argTypes, argNames, false, fc.FuncVariadic)
	if err != nil {
		var ce *Error
		if errors.As(err, &ce) && ce.Code == CodeUndefinedFunction {
			return 0, undefined
		}
		// Ambiguity and the rest are left to PostgreSQL.
		return 0, nil
	}
	if best == nil {
		return 0, undefined
	}
	if best.Kind != 'p' {
		return 0, &Error{
			Code:    CodeWrongObjectType,
			Message: fmt.Sprintf("%s(%s) is not a procedure", name, c.formatArgTypes(argTypes)),
		}
	}
	return best.OID, nil
}

func (c *Catalog) formatArgTypes(types []uint32) string {
	parts := make([]string, len(types))
	for i, t := range types {
		parts[i] = c.FormatType(t, -1)
	}
	return strings.Join(parts, ", ")
}

// procBody is the body PostgreSQL stores for a routine: a SQL-standard body
// as print_function_sqlbody prints it today, with the names of what it uses
// as they are now; otherwise the text it was given.
func (c *Catalog) procBody(up *UserProc) string {
	if up == nil {
		return ""
	}
	if up.sqlBody != nil {
		return c.deparseSQLBody(up.sqlBody)
	}
	return up.Body
}
