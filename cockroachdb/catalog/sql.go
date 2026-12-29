package catalog

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"
	plpgsqlparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/plpgsql/parser"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"
	"google.golang.org/protobuf/proto"
)

// parseOne parses sql, which must hold exactly one statement, with
// CockroachDB's parser.
func parseOne(sql string) (tree.Statement, error) {
	stmts, err := crparser.Parse(sql)
	if err != nil {
		return nil, err
	}
	if len(stmts) != 1 {
		return nil, fmt.Errorf("expected one statement, got %d", len(stmts))
	}
	return stmts[0].AST, nil
}

// dropDatabase unqualifies every table name in node that names database, in
// place, and reports whether it changed one. CockroachDB stores the relations
// of a view, an index and a SQL routine body under their database, so a
// definition replayed on a database of another name would still read the old
// one. The formatter's hook is the one walk CockroachDB's tree offers over
// every TableName; the hook receives the node itself, so the change sticks.
func dropDatabase(node tree.NodeFormatter, database string) bool {
	if database == "" {
		return false
	}
	changed := false
	ctx := tree.NewFmtCtx(tree.FmtSimple, tree.FmtReformatTableNames(func(ctx *tree.FmtCtx, tn *tree.TableName) {
		if tn.ExplicitCatalog && string(tn.CatalogName) == database {
			tn.ExplicitCatalog = false
			tn.CatalogName = ""
			changed = true
		}
		ctx.WithReformatTableNames(nil, func() { ctx.FormatNode(tn) })
	}))
	ctx.FormatNode(node)
	ctx.Close()
	return changed
}

// relationQuery returns a view's query with the database's own name dropped
// from its relations. A query that names no relation in database, or that
// does not parse, is returned as stored.
func relationQuery(query, database string) string {
	query = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(query), ";"))
	stmt, err := parseOne(query)
	if err != nil {
		return query
	}
	if !dropDatabase(stmt, database) {
		return query
	}
	return tree.AsString(stmt)
}

// storageParams parses a table's storage parameters as CreateOptions holds
// them.
func storageParams(options string) (tree.StorageParams, error) {
	if strings.TrimSpace(options) == "" {
		return nil, nil
	}
	stmt, err := parseOne("CREATE TABLE t () WITH (" + options + ")")
	if err != nil {
		return nil, fmt.Errorf("storage parameters %q: %w", options, err)
	}
	return stmt.(*tree.CreateTable).StorageParams, nil
}

// storedParams returns storage parameters as CockroachDB stores them: a table
// given a TTL expiration also gets ttl = 'on'.
func storedParams(params tree.StorageParams) tree.StorageParams {
	hasTTL := params.GetVal("ttl") != nil
	expires := params.GetVal("ttl_expire_after") != nil || params.GetVal("ttl_expiration_expression") != nil
	if hasTTL || !expires {
		return params
	}
	return append(tree.StorageParams{{Key: "ttl", Value: tree.NewStrVal("on")}}, params...)
}

// storageParamKey is a storage parameter's value without the type CockroachDB
// annotates a stored literal with ('3 days':::INTERVAL).
func storageParamKey(value tree.Expr) string {
	switch e := unparen(value).(type) {
	case *tree.AnnotateTypeExpr:
		if isLiteral(unparen(e.Expr)) {
			return tree.AsString(unparen(e.Expr))
		}
	case *tree.CastExpr:
		if isLiteral(unparen(e.Expr)) {
			return tree.AsString(unparen(e.Expr))
		}
	}
	return tree.AsString(value)
}

// formatStorageParams lists storage parameters as SHOW CREATE TABLE does,
// with bare keys.
func formatStorageParams(params tree.StorageParams) string {
	parts := make([]string, len(params))
	for i, param := range params {
		parts[i] = param.Key
		if param.Value != nil {
			parts[i] += " = " + tree.AsString(param.Value)
		}
	}
	return strings.Join(parts, ", ")
}

// queryRelations returns the relations a view's query names, by object ID.
func queryRelations(query string) []string {
	stmt, err := parseOne(strings.TrimSuffix(strings.TrimSpace(query), ";"))
	if err != nil {
		return nil
	}
	var relations []string
	storedRelations(stmt, func(tn *tree.TableName) {
		relations = append(relations, getObjectID(schemaOf(tn), string(tn.ObjectName)))
	})
	return relations
}

// storedRelations calls visit for each relation a statement names that is
// not a CTE in scope.
func storedRelations(stmt tree.NodeFormatter, visit func(*tree.TableName)) {
	refs := cteReferences(stmt)
	i := 0
	ctx := tree.NewFmtCtx(tree.FmtSimple, tree.FmtReformatTableNames(func(ctx *tree.FmtCtx, tn *tree.TableName) {
		if i >= len(refs) || !refs[i] {
			visit(tn)
		}
		i++
		ctx.WithReformatTableNames(nil, func() { ctx.FormatNode(tn) })
	}))
	ctx.FormatNode(stmt)
	ctx.Close()
}

// cteReferences reports, for each table name a statement holds in the order
// its formatter writes them, whether it names a CTE in scope. A WITH's names
// are in scope from the WITH to the parenthesis that closes around it, which
// takes in nested queries; a CTE's own body sees the CTEs before it, and
// itself only under RECURSIVE.
func cteReferences(stmt tree.NodeFormatter) []bool {
	// A marker stands in for each table name; its prefix is one the text
	// holds nowhere, so no identifier the query writes can pass for one.
	plain := tree.AsString(stmt)
	tableMarker := "omni_table_name_"
	for strings.Contains(plain, tableMarker) {
		tableMarker = "x" + tableMarker
	}
	var names []string
	ctx := tree.NewFmtCtx(tree.FmtSimple, tree.FmtReformatTableNames(func(ctx *tree.FmtCtx, tn *tree.TableName) {
		ctx.WriteString(tableMarker + strconv.Itoa(len(names)))
		name := ""
		if !tn.ExplicitSchema {
			name = string(tn.ObjectName)
		}
		names = append(names, name)
	}))
	ctx.FormatNode(stmt)
	text := ctx.CloseAndGetString()
	refs := make([]bool, len(names))
	tokens, ok := crparser.Tokens(text)
	if !ok {
		return refs
	}
	type frame struct {
		names     map[string]bool
		cte       string // the CTE whose body this parenthesis holds
		recursive bool   // the frame's WITH list is RECURSIVE
	}
	stack := []*frame{{names: make(map[string]bool)}}
	is := func(i int, word string) bool { return i < len(tokens) && tokens[i].TokenID == tokenID(word) }
	// cteHeader reads "name [(columns)] AS [[NOT] MATERIALIZED] (" at i and
	// returns the CTE's name and the index of its body's parenthesis.
	cteHeader := func(i int) (string, int, bool) {
		if i >= len(tokens) {
			return "", 0, false
		}
		name := tokens[i].Str
		i++
		if is(i, "(") {
			for i < len(tokens) && !is(i, ")") {
				i++
			}
			i++
		}
		if !is(i, "as") {
			return "", 0, false
		}
		i++
		if is(i, "not") {
			i++
		}
		if is(i, "materialized") {
			i++
		}
		if !is(i, "(") {
			return "", 0, false
		}
		return name, i, true
	}
	openCTE := func(i int) int {
		name, body, ok := cteHeader(i)
		if !ok {
			return i
		}
		top := stack[len(stack)-1]
		if top.recursive {
			top.names[name] = true
		}
		stack = append(stack, &frame{names: make(map[string]bool), cte: name})
		return body + 1
	}
	for i := 0; i < len(tokens); {
		t := tokens[i]
		switch {
		case is(i, "("):
			stack = append(stack, &frame{names: make(map[string]bool)})
			i++
		case is(i, ")"):
			closed := stack[len(stack)-1]
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
			i++
			if closed.cte != "" {
				stack[len(stack)-1].names[closed.cte] = true
				if is(i, ",") {
					i = openCTE(i + 1)
				}
			}
		case is(i, "with"):
			i++
			if is(i, "recursive") {
				stack[len(stack)-1].recursive = true
				i++
			}
			i = openCTE(i)
		case t.TokenID == tokenID("x") && strings.HasPrefix(t.Str, tableMarker):
			if n, err := strconv.Atoi(strings.TrimPrefix(t.Str, tableMarker)); err == nil && n >= 0 && n < len(names) && names[n] != "" {
				for _, f := range stack {
					if f.names[names[n]] {
						refs[n] = true
						break
					}
				}
			}
			i++
		default:
			i++
		}
	}
	return refs
}

// cteNames returns the names a query's WITH clauses bind: a word followed by
// AS ( or by a column list and AS (, after WITH, RECURSIVE or a comma. An
// unqualified relation of one of these names is the CTE, not a stored
// relation.
func cteNames(query string) map[string]bool {
	tokens, ok := crparser.Tokens(query)
	if !ok {
		return nil
	}
	is := func(i int, word string) bool { return i < len(tokens) && tokens[i].TokenID == tokenID(word) }
	names := make(map[string]bool)
	for i := 1; i+1 < len(tokens); i++ {
		if !is(i-1, "with") && !is(i-1, "recursive") && !is(i-1, ",") {
			continue
		}
		j := i + 1
		if is(j, "(") {
			for j < len(tokens) && !is(j, ")") {
				j++
			}
			j++
		}
		if j+1 < len(tokens) && is(j, "as") {
			names[tokens[i].Str] = true
		}
	}
	return names
}

// tokenID is the lexer's token for a keyword, a punctuation mark, or, for a
// plain word such as x, an identifier. Comparing tokens by it keeps a string
// literal's text, '(' or 'with', from passing for syntax.
func tokenID(word string) int32 {
	tokenIDsMu.Lock()
	defer tokenIDsMu.Unlock()
	id, ok := tokenIDs[word]
	if !ok {
		if tokens, ok := crparser.Tokens(word); ok && len(tokens) == 1 {
			id = tokens[0].TokenID
		}
		tokenIDs[word] = id
	}
	return id
}

var (
	tokenIDsMu sync.Mutex
	tokenIDs   = make(map[string]int32)
)

// routineDefinition returns a CREATE FUNCTION or CREATE PROCEDURE with the
// database's own name dropped from the relations its body names, SQL or
// PL/pgSQL. A definition that names no relation in database, or that does not
// parse, is returned as stored.
func routineDefinition(definition, database string) string {
	definition = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(definition), ";"))
	stmt, err := parseOne(definition)
	if err != nil {
		return definition
	}
	routine, ok := stmt.(*tree.CreateRoutine)
	if !ok {
		return definition
	}
	language := ""
	for _, option := range routine.Options {
		if l, ok := option.(tree.RoutineLanguage); ok {
			language = strings.ToLower(string(l))
		}
	}
	changed := false
	for i, option := range routine.Options {
		body, ok := option.(tree.RoutineBodyStr)
		if !ok {
			continue
		}
		var text string
		switch language {
		case "sql":
			stmts, err := crparser.Parse(string(body))
			if err != nil {
				return definition
			}
			var parts []string
			for _, s := range stmts {
				if dropDatabase(s.AST, database) {
					changed = true
				}
				parts = append(parts, tree.AsString(s.AST)+";")
			}
			text = "\n" + strings.Join(parts, "\n") + "\n"
		case "plpgsql":
			block, err := plpgsqlparser.Parse(string(body))
			if err != nil {
				return definition
			}
			if dropDatabase(block.AST, database) {
				changed = true
			}
			text = "\n" + tree.AsString(block.AST) + "\n"
		default:
			return definition
		}
		routine.Options[i] = tree.RoutineBodyStr(text)
	}
	if !changed {
		return definition
	}
	return tree.AsString(routine)
}

// isProcedure reports whether a routine definition creates a procedure.
func isProcedure(definition string) bool {
	stmt, err := parseOne(definition)
	if err != nil {
		return false
	}
	routine, ok := stmt.(*tree.CreateRoutine)
	return ok && routine.IsProcedure
}

// parseIndex parses a synced index definition, as pg_indexes states it.
func parseIndex(definition string) (*tree.CreateIndex, bool) {
	if definition == "" {
		return nil, false
	}
	stmt, err := parseOne(definition)
	if err != nil {
		return nil, false
	}
	index, ok := stmt.(*tree.CreateIndex)
	return index, ok
}

// indexStatement renders a secondary index on schema.table from its synced
// definition, through CockroachDB's own formatter: the definition carries what
// IndexMetadata has no field for (STORING, a hash-sharded or inverted index, a
// partial index's predicate, visibility). A definition that does not parse is
// rendered from the index's key list.
func indexStatement(schema, table string, index *metadataIndex) string {
	if parsed, ok := parseIndex(index.Definition); ok {
		parsed.Name = tree.Name(index.Name)
		parsed.Table = tree.MakeTableNameWithSchema("", tree.Name(schema), tree.Name(table))
		parsed.Table.ExplicitCatalog = false
		parsed.IfNotExists = false
		parsed.Concurrently = false
		return tree.AsString(parsed)
	}
	var buf strings.Builder
	if index.Unique {
		buf.WriteString("CREATE UNIQUE INDEX ")
	} else {
		buf.WriteString("CREATE INDEX ")
	}
	fmt.Fprintf(&buf, "%s ON %s.%s (%s)", quoteIdent(index.Name), quoteIdent(schema), quoteIdent(table), keyList(index))
	return buf.String()
}

// primaryKeyClause renders a primary key as the constraint CREATE TABLE
// declares, with the key's directions and hash sharding from its synced
// definition.
func primaryKeyClause(index *metadataIndex) string {
	if parsed, ok := parseIndex(index.Definition); ok {
		clause := fmt.Sprintf("CONSTRAINT %s PRIMARY KEY (%s)", quoteIdent(index.Name), tree.AsString(&parsed.Columns))
		if parsed.Sharded != nil {
			clause += tree.AsString(parsed.Sharded)
		}
		if len(parsed.StorageParams) > 0 {
			clause += " WITH (" + tree.AsString(&parsed.StorageParams) + ")"
		}
		return clause
	}
	return fmt.Sprintf("CONSTRAINT %s PRIMARY KEY (%s)", quoteIdent(index.Name), keyList(index))
}

// partitionClause renders a primary key's partitions, which its synced
// definition holds, as the clause CREATE TABLE states them in.
func partitionClause(index *metadataIndex) string {
	parsed, ok := parseIndex(index.Definition)
	if !ok || !parsed.PartitionByIndex.ContainsPartitions() {
		return ""
	}
	return tree.AsString(parsed.PartitionByIndex)
}

// unpartitioned returns an index without the partitions its definition holds.
func unpartitioned(index *metadataIndex) *metadataIndex {
	parsed, ok := parseIndex(index.Definition)
	if !ok || !parsed.PartitionByIndex.ContainsPartitions() {
		return index
	}
	parsed.PartitionByIndex = nil
	bare := proto.CloneOf(index)
	bare.Definition = tree.AsString(parsed)
	return bare
}

func keyList(index *metadataIndex) string {
	parts := make([]string, len(index.Expressions))
	for i, expression := range index.Expressions {
		parts[i] = expression
		if i < len(index.Descending) && index.Descending[i] {
			parts[i] += " DESC"
		}
	}
	return strings.Join(parts, ", ")
}

// defaultExpression returns a column default as DEFAULT can take it.
// DEFAULT takes a b_expr, so an expression only an a_expr derives (COLLATE,
// a boolean operator, IS, IN, LIKE) is parenthesized: written bare, its
// COLLATE would read as the column's own collation.
func defaultExpression(expr string) string {
	parsed, err := crparser.ParseExpr(expr)
	if err != nil {
		return expr
	}
	switch parsed.(type) {
	case *tree.CollateExpr, *tree.AndExpr, *tree.OrExpr, *tree.NotExpr, *tree.IsNullExpr, *tree.IsNotNullExpr,
		*tree.ComparisonExpr, *tree.RangeCond, *tree.IsOfTypeExpr:
		return "(" + expr + ")"
	}
	return expr
}

// sequenceKey is a sequence's schema and name joined by a byte no identifier
// holds, as usedSequences and sequenceCalls return them.
func sequenceKey(schema, name string) string {
	return schema + "\x00" + name
}

// usedSequences returns the sequences, as sequenceKey (schema public when the
// name is bare), whose nextval, currval or setval expr calls.
func usedSequences(expr string) []string {
	if strings.TrimSpace(expr) == "" {
		return nil
	}
	parsed, err := crparser.ParseExpr(expr)
	if err != nil {
		return nil
	}
	v := &sequenceCollector{}
	tree.WalkExprConst(v, parsed)
	return v.names
}

type sequenceCollector struct{ names []string }

func (v *sequenceCollector) VisitPre(expr tree.Expr) (bool, tree.Expr) {
	if sequence := sequenceCalled(expr); sequence != nil {
		v.names = append(v.names, sequenceKey(schemaOf(sequence), string(sequence.ObjectName)))
	}
	return true, expr
}

func (*sequenceCollector) VisitPost(expr tree.Expr) tree.Expr { return expr }

// routineCall is one call a routine's body makes: the name as metadata keys
// it (schema.name where the call names a schema, name alone where it does
// not) and the number of arguments it passes.
type routineCall struct {
	name string
	args int
}

// routineCalls returns the calls a routine's body makes. A word of the body
// followed by "(" is a call; one that is no routine matches nothing.
func routineCalls(definition string) []routineCall {
	tokens, _ := crparser.Tokens(routineBody(definition))
	var calls []routineCall
	for i, token := range tokens {
		if i+1 >= len(tokens) || tokens[i+1].Str != "(" {
			continue
		}
		name := token.Str
		if i >= 2 && tokens[i-1].Str == "." {
			name = tokens[i-2].Str + "." + token.Str
		}
		calls = append(calls, routineCall{name: name, args: argumentCount(tokens[i+1:])})
	}
	return calls
}

// argumentCount counts the arguments of the parenthesized list tokens opens.
func argumentCount(tokens []crparser.TokenString) int {
	depth, brackets, commas, any := 0, 0, 0, false
	for _, token := range tokens {
		switch token.Str {
		case "[":
			brackets++
		case "]":
			brackets--
		case "(":
			depth++
			if depth == 1 {
				continue
			}
		case ")":
			depth--
			if depth == 0 {
				if !any {
					return 0
				}
				return commas + 1
			}
		case ",":
			// A comma inside an ARRAY[...] or a nested call separates no
			// argument of this call.
			if depth == 1 && brackets == 0 {
				commas++
				continue
			}
		}
		any = true
	}
	return commas + 1
}

// signatureArity counts the parameters of a synced signature, name(types).
func signatureArity(signature string) int {
	open := strings.Index(signature, "(")
	if open < 0 || !strings.HasSuffix(signature, ")") {
		return -1
	}
	inner := strings.TrimSpace(signature[open+1 : len(signature)-1])
	if inner == "" {
		return 0
	}
	depth, count := 0, 1
	for _, r := range inner {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				count++
			}
		}
	}
	return count
}

// calledOverloads returns the routines, by object ID, a call can reach: the
// ones of its name taking its number of arguments, or every one of its name
// when none does (a parameter default, a variadic one) or the count is
// unknown (-1). It reports the match ambiguous when more than one remains:
// telling same-arity overloads apart takes the argument types.
func calledOverloads(call routineCall, byName map[string][]string) ([]string, bool) {
	candidates := byName[call.name]
	if call.args >= 0 {
		var matching []string
		for _, id := range candidates {
			_, signature, _ := strings.Cut(id, objectIDSeparator)
			if signatureArity(signature) == call.args {
				matching = append(matching, id)
			}
		}
		if len(matching) > 0 {
			candidates = matching
		}
	}
	return candidates, len(candidates) > 1
}

// expressionCalls returns the calls expr makes, with their argument counts.
func expressionCalls(expr string) []routineCall {
	if strings.TrimSpace(expr) == "" {
		return nil
	}
	parsed, err := crparser.ParseExpr(expr)
	if err != nil {
		return nil
	}
	v := &funcCollector{}
	tree.WalkExprConst(v, parsed)
	return v.calls
}

// calledFunctions returns the names of the functions expr calls, unquoted,
// schema-qualified where expr qualifies them.
func calledFunctions(expr string) []string {
	if strings.TrimSpace(expr) == "" {
		return nil
	}
	parsed, err := crparser.ParseExpr(expr)
	if err != nil {
		return nil
	}
	v := &funcCollector{}
	tree.WalkExprConst(v, parsed)
	return v.names
}

type funcCollector struct {
	names []string
	calls []routineCall
}

func (v *funcCollector) VisitPre(expr tree.Expr) (bool, tree.Expr) {
	if call, ok := expr.(*tree.FuncExpr); ok {
		// The key is the name's parts unquoted, as metadata names it:
		// schema.name, or name alone.
		if name, ok := call.Func.FunctionReference.(*tree.UnresolvedName); ok && name.NumParts > 0 {
			key := name.Parts[0]
			if name.NumParts > 1 {
				key = name.Parts[1] + "." + key
			}
			v.names = append(v.names, key)
			v.calls = append(v.calls, routineCall{name: key, args: len(call.Exprs)})
		}
	}
	return true, expr
}

func (*funcCollector) VisitPost(expr tree.Expr) tree.Expr { return expr }

// columnType returns a synced type name as CockroachDB reads it back. The
// sync states INT4 as "integer", which CockroachDB reads as INT8 under its
// default integer size, and a built-in array by its element type's internal
// name ("_text"), which is written as the element type's array.
func columnType(t string) string {
	if t == "integer" {
		return "INT4"
	}
	if element, ok := strings.CutPrefix(t, "_"); ok && element != "" && !strings.ContainsAny(element, `."`) {
		return columnType(element) + "[]"
	}
	return t
}

// quoteIdent double-quotes a name, as pg's renderer writes every name.
func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
