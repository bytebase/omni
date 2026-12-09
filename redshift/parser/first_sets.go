package parser

import "slices"

// simpleTypenameLeadTokens is the single source of truth for tokens that
// unambiguously start a SimpleTypename production (excluding GenericType
// which is covered by the type_function_name category check).
//
// Grammar reference: SimpleTypename in postgres/src/backend/parser/gram.y:14339.
//
// DO NOT extend this list without also extending parseSimpleTypename's
// dispatch switch in type.go, and vice versa. The oracle test
// TestSimpleTypenameLeadTokensMatchPG enforces this invariant against
// PG 17.
var simpleTypenameLeadTokens = []int{
	INT_P, INTEGER, SMALLINT, BIGINT, REAL, FLOAT_P, DOUBLE_P,
	DECIMAL_P, DEC, NUMERIC,
	BIT, CHARACTER, CHAR_P, VARCHAR, NATIONAL, NCHAR,
	BOOLEAN_P, JSON,
	TIMESTAMP, TIME, INTERVAL,
}

var simpleTypenameLeadSet = func() map[int]bool {
	m := make(map[int]bool, len(simpleTypenameLeadTokens))
	for _, t := range simpleTypenameLeadTokens {
		m[t] = true
	}
	return m
}()

// isSimpleTypenameStart reports whether the current token can start a
// SimpleTypename production. This is the single source of truth for all
// SimpleTypename FIRST-set probes. Callers must use this function rather
// than hand-writing token case clusters.
func (p *Parser) isSimpleTypenameStart() bool {
	if simpleTypenameLeadSet[p.cur.Type] {
		return true
	}
	// GenericType fallthrough: type_function_name opt_type_modifiers
	return p.isTypeFunctionName()
}

// isConstTypenameStart reports whether the current token starts a
// type-cast literal at PG's AexprConst grammar position. This is the
// FIRST set used by isAExprConstTypeCast / parseTypeCastedConst, which
// handles the union of two PG productions:
//
//	ConstTypename:  Numeric | ConstBit | ConstCharacter | ConstDatetime | JsonType  (gram.y:14370)
//	ConstInterval:  INTERVAL                                                          (gram.y:14688)
//
// Strictly speaking, INTERVAL is in ConstInterval, not ConstTypename —
// PG's AexprConst rule has both `ConstTypename Sconst` and
// `ConstInterval Sconst` as separate alternatives. omni's parser routes
// both alternatives through the same parseTypeCastedConst entry point
// (see expr.go), so the predicate's FIRST set is the union. Hence the
// "Const" in the name refers to the broader "type-cast literal lead"
// rather than the strict ConstTypename production.
//
// In omni this union coincides exactly with simpleTypenameLeadSet
// (SimpleTypename = the union plus GenericType fallback plus a couple
// of historical bits), so we reuse simpleTypenameLeadSet rather than
// maintaining a second slice. The only behavioral difference between
// isSimpleTypenameStart and isConstTypenameStart is the GenericType /
// type_function_name fallthrough — SimpleTypename has it, this predicate
// does not, because typed-string-literal contexts do not accept
// arbitrary identifier-typed names.
//
// NOTE: this predicate CANNOT be validated via a PG oracle at the
// AexprConst grammar position because that position is ambiguous with
// `func_name Sconst`, which accepts almost any keyword. See
// TestIsConstTypenameStartRejectsNonTypeStarters for the negative
// coverage that replaces the oracle test.
func (p *Parser) isConstTypenameStart() bool {
	return simpleTypenameLeadSet[p.cur.Type]
}

// isTypenameStart reports whether the current token starts a Typename
// production.
//
//	Typename:
//	    SimpleTypename opt_array_bounds
//	    | SETOF SimpleTypename opt_array_bounds
//	    | SimpleTypename ARRAY '[' Iconst ']'
//	    | SETOF SimpleTypename ARRAY '[' Iconst ']'
//	    | SimpleTypename ARRAY
//	    | SETOF SimpleTypename ARRAY
//
// Composed from isSimpleTypenameStart plus SETOF. There is no
// typenameLeadTokens slice — the FIRST set is fully expressible as
// {SETOF} ∪ FIRST(SimpleTypename), and we reuse the latter.
//
// At the FIRST-set level, FIRST(Typename) equals FIRST(func_type),
// because func_type's %TYPE alternatives all start with
// type_function_name, which is already in FIRST(Typename) via
// SimpleTypename's GenericType path. The oracle test below probes the
// RETURNS position of CREATE FUNCTION, which is grammatically func_type,
// and that's a sound oracle for Typename's FIRST set.
func (p *Parser) isTypenameStart() bool {
	if p.cur.Type == SETOF {
		return true
	}
	return p.isSimpleTypenameStart()
}

// aExprLeadTokens is the set of tokens that start an a_expr but are
// NOT covered by isConstTypenameStart or the isColId category check.
// Includes literal tokens, expression-opener keywords, the parameter
// reference, the SQL value functions (which use func_expr_common_subexpr,
// a distinct production from columnref), and unary punctuation.
//
// Grammar reference: a_expr in postgres/src/backend/parser/gram.y around
// line 14780. The FIRST set of a_expr is the most general expression
// FIRST set in PG; this slice captures the explicit token leads that
// don't fall through to the category or const-typename predicates.
//
// COLLATE is INTENTIONALLY EXCLUDED — it is a postfix operator
// (`a_expr COLLATE any_name`), not an expression starter. Adding it
// would make isAExprStart over-permissive.
//
// Keep it in step with pg/parser's aExprLeadTokens, whose oracle test
// TestAExprLeadTokensMatchPG holds it to PostgreSQL 17.
var aExprLeadTokens = []int{
	// Literals (lex tokens, no category)
	ICONST, FCONST, SCONST, BCONST, XCONST,
	// Reserved keywords that are literal-like
	NULL_P, TRUE_P, FALSE_P,
	// Parameter reference
	PARAM,
	// Expression-opener keywords
	CASE, EXISTS, NOT, LEAST, GREATEST, COALESCE, NULLIF,
	CAST, ARRAY, ROW, INTERVAL,
	// SQL value functions / context constants. These are matched by
	// func_expr_common_subexpr in gram.y, a distinct production from the
	// columnref path, so they must appear explicitly in the lead set
	// rather than falling through isColId.
	CURRENT_TIMESTAMP, CURRENT_DATE, CURRENT_TIME,
	CURRENT_USER, SESSION_USER, USER,
	CURRENT_CATALOG, CURRENT_ROLE, CURRENT_SCHEMA, SYSTEM_USER,
	LOCALTIME, LOCALTIMESTAMP,
	// Punctuation openers (Go rune values)
	int('('), int('+'), int('-'),
}

var aExprLeadSet = func() map[int]bool {
	m := make(map[int]bool, len(aExprLeadTokens))
	for _, t := range aExprLeadTokens {
		m[t] = true
	}
	return m
}()

// isAExprStart reports whether the current token starts an a_expr
// production. Composed from:
//   - aExprLeadSet (explicit literal/keyword/punctuation/value-func leads)
//   - isConstTypenameStart (typed literals like `int '42'`)
//   - isColId() (identifier path via columnref)
//
// NOTE on isTypeFunctionName: PG's a_expr columnref alternative uses
// ColId, NOT type_function_name. The TypeFuncNameKeyword category
// contains join/operator keywords (INNER, LEFT, LIKE, ILIKE, IS,
// ISNULL, NOTNULL, OVERLAPS, CROSS, NATURAL, FULL, RIGHT, OUTER, JOIN,
// TABLESAMPLE, BINARY, FREEZE, CONCURRENTLY, COLLATION, AUTHORIZATION,
// SIMILAR, VERBOSE) that CANNOT start an expression. The TypeFuncName
// keywords that ARE SQL value functions (CURRENT_SCHEMA, and the four
// reserved ones like CURRENT_USER) have their own func_expr_common_subexpr
// rule and are listed explicitly in aExprLeadTokens. See
// TestAExprLeadTokensMatchPG for the oracle that locks this down.
//
// COLLATE is excluded — it's a postfix operator, not an expression lead.
//
// Validated against PG 17 by TestAExprLeadTokensMatchPG.
func (p *Parser) isAExprStart() bool {
	if aExprLeadSet[p.cur.Type] {
		return true
	}
	if p.isConstTypenameStart() {
		return true
	}
	return p.isColId()
}

// tableConstraintLeadTokens is the FIRST set of tokens that start a
// TableConstraint clause inside CREATE TABLE / ALTER TABLE.
//
// Grammar reference: TableConstraint in postgres/src/backend/parser/gram.y.
//
//	TableConstraint:
//	    CONSTRAINT name ConstraintElem
//	    | ConstraintElem  // CHECK | UNIQUE | PRIMARY KEY | FOREIGN KEY | EXCLUDE
//
// DO NOT extend this list without also extending parseTableConstraint's
// dispatch in create_table.go, and vice versa.
var tableConstraintLeadTokens = []int{
	CONSTRAINT, CHECK, UNIQUE, PRIMARY, FOREIGN, EXCLUDE,
}

var tableConstraintLeadSet = func() map[int]bool {
	m := make(map[int]bool, len(tableConstraintLeadTokens))
	for _, t := range tableConstraintLeadTokens {
		m[t] = true
	}
	return m
}()

// isTableConstraintStart reports whether the current token starts a
// TableConstraint clause inside CREATE TABLE / ALTER TABLE.
//
// Used at the disambiguation point where parseTableElement /
// parseTypedTableElement / parseAlterTableAdd decide between a column
// definition and a table-level constraint.
//
// No PG oracle test: TableConstraint is only reachable through
// CREATE/ALTER TABLE, where the surrounding column-definition rules
// admit overlapping leads (e.g. an IDENT could start a column name).
// Negative coverage is provided by the existing parseTableElement /
// parseTypedTableElement / parseAlterTableAdd tests in the corpus,
// plus the in-Go unit test TestIsTableConstraintStartCoverage.
func (p *Parser) isTableConstraintStart() bool {
	return tableConstraintLeadSet[p.cur.Type]
}

// startsTableConstraint reports whether a TableConstraint, rather than a
// column definition, starts at the current token. Every lead token but
// EXCLUDE is reserved; EXCLUDE is an unreserved keyword, so it is also a
// column name. It starts a constraint only when what ConstraintElem puts
// after it follows, access_method_clause (USING) or '(':
//
//	ConstraintElem: ... | EXCLUDE access_method_clause '(' ExclusionConstraintList ')' ...
//
// Before anything else it names a column, as in CREATE TABLE t (exclude int).
func (p *Parser) startsTableConstraint() bool {
	if !p.isTableConstraintStart() {
		return false
	}
	if p.cur.Type == EXCLUDE {
		next := p.peekNext().Type
		return next == '(' || next == USING
	}
	return true
}

// startsColNameKeywordColumnRef reports whether the current token, a
// col_name_keyword where a c_expr starts, is the ColId of a columnref
// rather than the lead of a form of its own. Each such form goes on with
// '(' (row, EXISTS select_with_parens, and func_expr_common_subexpr's
// COALESCE, NULLIF, XMLROOT, JSON_OBJECT and the rest) or is a typed
// constant (ConstTypename Sconst, ConstInterval Sconst); and func_name,
// which an Sconst may follow, takes no col_name_keyword. Before any other
// token the keyword names a column: SELECT nullif, OFFSET row.
//
// Grammar reference: c_expr, columnref and func_expr_common_subexpr in
// postgres/src/backend/parser/gram.y. No PG oracle test: the set is a
// keyword category, which TestStartsColNameKeywordColumnRef checks against
// the whole Keywords table.
func (p *Parser) startsColNameKeywordColumnRef() bool {
	if !p.isColNameKeyword() {
		return false
	}
	if next := p.peekNext().Type; next == '(' || next == SCONST {
		return false
	}
	return !p.isAExprConstTypeCast()
}

// startsIndirectFuncName reports whether the current token is a ColId that an
// indirection follows, where a func_expr_windowless starts: the head of a
// func_name (gram.y func_name: ColId indirection), as in s.f(a).
func (p *Parser) startsIndirectFuncName() bool {
	next := p.peekNext().Type
	return p.isColId() && (next == '.' || next == '[')
}

// isColIdElemStart reports whether an index, partition or statistics element
// is a bare ColId (gram.y index_elem, part_elem, stats_param), not a
// func_expr_windowless that the ColId begins with a '(' or an indirection.
func (p *Parser) isColIdElemStart() bool {
	return p.isColId() && p.peekNext().Type != '(' && !p.startsIndirectFuncName()
}

// selectLimitLeadTokens is the FIRST set of select_limit: a limit_clause
// starts with LIMIT or FETCH, an offset_clause with OFFSET.
//
// Grammar reference: select_limit, limit_clause, and offset_clause in
// postgres/src/backend/parser/gram.y.
//
// DO NOT extend this list without also extending parseSelectLimit's and
// parseLimitClause's dispatch in select.go, and vice versa.
var selectLimitLeadTokens = []int{LIMIT, OFFSET, FETCH}

var selectLimitLeadSet = func() map[int]bool {
	m := make(map[int]bool, len(selectLimitLeadTokens))
	for _, t := range selectLimitLeadTokens {
		m[t] = true
	}
	return m
}()

// isSelectLimitStart reports whether the current token starts a
// select_limit, where parseSelectOptions decides whether one follows the
// sort or locking clauses of a select_no_parens.
//
// No oracle test: the three tokens are reserved keywords that start
// nothing else at that position, so TestIsSelectLimitStartMatchesSlice
// checks the predicate against the whole Keywords table instead.
func (p *Parser) isSelectLimitStart() bool {
	return selectLimitLeadSet[p.cur.Type]
}

// anyWithLeadTokens is gram.y's any_with: WITH, and WITH_LA, which the
// lexer makes of a WITH before TIME or ORDINALITY (parser.c base_yylex).
// opt_with's non-empty forms are the same two tokens, and so is the FIRST
// set of with_clause (WITH cte_list | WITH_LA cte_list | WITH RECURSIVE
// cte_list), which takes WITH_LA so that a CTE may be named TIME or
// ORDINALITY.
//
// Grammar reference: any_with (gram.y:11799), opt_with (gram.y:1178) and
// with_clause (gram.y:13010) at REL_18_7.
//
// DO NOT extend this list: WITH_LA is the only token the lexer makes of a
// WITH.
var anyWithLeadTokens = []int{WITH, WITH_LA}

var anyWithLeadSet = func() map[int]bool {
	m := make(map[int]bool, len(anyWithLeadTokens))
	for _, t := range anyWithLeadTokens {
		m[t] = true
	}
	return m
}()

// isAnyWithStart reports whether the current token is an any_with, or the
// WITH of an opt_with: a WITH whatever the lexer made of it.
//
// No PG oracle test: WITH is reserved and WITH_LA a lookahead token, so
// TestAnyWithLeadPredicates checks the predicate against the whole Keywords
// table and WITH_LA instead.
func (p *Parser) isAnyWithStart() bool {
	return anyWithLeadSet[p.cur.Type]
}

// isWithClauseStart reports whether the current token starts a with_clause.
// FIRST(with_clause) is any_with's, so it is a thin alias for
// isAnyWithStart; the name says what the call site decides.
func (p *Parser) isWithClauseStart() bool {
	return p.isAnyWithStart()
}

// subTypeLeadTokens is the FIRST set of sub_type, the quantifier after a
// subquery_Op in a_expr subquery_Op sub_type select_with_parens and a_expr
// subquery_Op sub_type '(' a_expr ')'.
//
// Grammar reference: sub_type (gram.y:16635 at REL_18_7).
//
// DO NOT extend this list without also extending parseSubqueryOp's
// dispatch in expr.go, and vice versa.
var subTypeLeadTokens = []int{ANY, SOME, ALL}

var subTypeLeadSet = func() map[int]bool {
	m := make(map[int]bool, len(subTypeLeadTokens))
	for _, t := range subTypeLeadTokens {
		m[t] = true
	}
	return m
}()

// isSubTypeStart reports whether the current token starts a sub_type, where
// the operand after a subquery_Op (a MathOp, OPERATOR(...), [NOT] LIKE or
// [NOT] ILIKE) is decided.
//
// No PG oracle test: the three tokens are reserved keywords, none of which
// starts an a_expr, so TestIsSubTypeStartMatchesSlice checks the predicate
// against the whole Keywords table instead.
func (p *Parser) isSubTypeStart() bool {
	return subTypeLeadSet[p.cur.Type]
}

// isOptTableQualifiedNameStart reports whether tok, the token after TEMP,
// TEMPORARY or UNLOGGED in OptTempTableName, starts opt_table
// qualified_name: TABLE or a ColId. Otherwise the keyword is the table's
// name (SELECT INTO temp).
//
// Grammar reference: OptTempTableName and opt_table in
// postgres/src/backend/parser/gram.y. No PG oracle test: the set is TABLE
// and isColIdToken's categories, which TestKeywordLeadPredicates checks
// against the whole Keywords table.
func isOptTableQualifiedNameStart(tok Token) bool {
	return tok.Type == TABLE || isColIdToken(tok)
}

// tempLeadTokens is what makes LOCAL or GLOBAL lead OptTempTableName's
// LOCAL TEMP and GLOBAL TEMP forms; before anything else LOCAL or GLOBAL is
// the table's name.
//
// DO NOT extend this list without also extending parseOptTempTableName.
var tempLeadTokens = []int{TEMPORARY, TEMP}

// isTempStart reports whether tok is one of tempLeadTokens.
func isTempStart(tok Token) bool {
	return slices.Contains(tempLeadTokens, tok.Type)
}

// isDeallocateTargetStart reports whether tok, the token after PREPARE in
// DeallocateStmt, starts its target: ALL or a name. Otherwise PREPARE is the
// name (DEALLOCATE prepare).
//
// Grammar reference: DeallocateStmt in postgres/src/backend/parser/gram.y.
func isDeallocateTargetStart(tok Token) bool {
	return tok.Type == ALL || isColIdToken(tok)
}

// createStmtTailLeadTokens is the FIRST set of what follows CREATE TABLE's
// name in CreateStmt: '(' OptTableElementList, OF any_name, PARTITION OF.
// Any other token goes on with create_as_target, whose table_access_method_clause,
// OptWith, OnCommitOption and OptTableSpace come before AS.
//
// Grammar reference: CreateStmt and create_as_target in
// postgres/src/backend/parser/gram.y.
//
// DO NOT extend this list without also extending finishCreateStmt's
// dispatch in parser.go, and vice versa.
var createStmtTailLeadTokens = []int{'(', OF, PARTITION}

var createStmtTailLeadSet = func() map[int]bool {
	m := make(map[int]bool, len(createStmtTailLeadTokens))
	for _, t := range createStmtTailLeadTokens {
		m[t] = true
	}
	return m
}()

// isCreateStmtTailStart reports whether the token after CREATE TABLE's name
// goes on with CreateStmt rather than create_as_target.
//
// No PG oracle test: '(' and the reserved OF and PARTITION start nothing
// else there, so TestIsCreateStmtTailStartMatchesSlice checks the predicate
// against the whole Keywords table instead.
func (p *Parser) isCreateStmtTailStart() bool {
	return createStmtTailLeadSet[p.cur.Type]
}

// seqOptElemLeadTokens is the FIRST set of SeqOptElem, what ALTER SEQUENCE
// name takes as AlterSeqStmt's SeqOptList; any other token after the name
// goes on with alter_table_cmds (AlterTableStmt: ALTER SEQUENCE
// qualified_name alter_table_cmds). NO also starts NO INHERIT and NO FORCE
// there, so isSeqOptElemStart asks the token after it.
//
// Grammar reference: AlterSeqStmt, SeqOptElem and AlterTableStmt in
// postgres/src/backend/parser/gram.y.
//
// DO NOT extend this list without also extending parseSeqOptElem in
// sequence.go, and vice versa.
var seqOptElemLeadTokens = []int{AS, CACHE, CYCLE, NO, INCREMENT, LOGGED, MAXVALUE, MINVALUE, OWNED, SEQUENCE, START, RESTART, UNLOGGED}

// isSeqOptElemStart reports whether the current token starts a SeqOptElem
// after ALTER SEQUENCE name.
//
// No PG oracle test: TestIsSeqOptElemStartMatchesSlice checks the predicate
// against the whole Keywords table.
func (p *Parser) isSeqOptElemStart() bool {
	if !slices.Contains(seqOptElemLeadTokens, p.cur.Type) {
		return false
	}
	if p.cur.Type == NO {
		switch p.peekNext().Type {
		case CYCLE, MAXVALUE, MINVALUE:
			return true
		}
		return false
	}
	return true
}

// isSeqOptElemLead reports whether the current token starts a SeqOptElem
// where nothing else can start with it: after a SeqOptList's first element,
// and in CREATE SEQUENCE's OptSeqOptList. NO leads there whatever follows
// it, so NO INHERIT fails at INHERIT, as in gram.y.
//
// Its set is seqOptElemLeadTokens, which pg/parser's TestSeqOptElemLeadTokensMatchPG
// holds to PostgreSQL.
func (p *Parser) isSeqOptElemLead() bool {
	return isSeqOptElemLeadToken(p.cur)
}

// isSeqOptElemLeadToken reports whether tok is one of seqOptElemLeadTokens.
// It is the form of isSeqOptElemLead a caller uses when the token it asks
// about is not p.cur, as the one after IDENTITY's '(' is.
func isSeqOptElemLeadToken(tok Token) bool {
	return slices.Contains(seqOptElemLeadTokens, tok.Type)
}

// isFrameDirectionStart reports whether tok is PRECEDING or FOLLOWING, which
// follow UNBOUNDED or the a_expr in a frame_bound.
func isFrameDirectionStart(tok Token) bool {
	return tok.Type == PRECEDING || tok.Type == FOLLOWING
}

// isJsonFormatStart reports whether a json_format_clause starts at the
// current token. PostgreSQL's lexer makes FORMAT before JSON a FORMAT_LA,
// the token json_format_clause starts with; any other FORMAT is the
// unreserved keyword, a name.
func (p *Parser) isJsonFormatStart() bool {
	return p.cur.Type == FORMAT && p.keywordLeads(func(t Token) bool { return t.Type == JSON })
}

// isRowsFromStart reports whether func_table's ROWS FROM '(' rowsfrom_list
// ')' starts at the current token. ROWS is an unreserved keyword: before
// any token but FROM it is a relation or function name, as in
// FROM rows(1).
func (p *Parser) isRowsFromStart() bool {
	return p.cur.Type == ROWS && p.keywordLeads(func(t Token) bool { return t.Type == FROM })
}

// isBareAliasStart reports whether the current token is the ColId of an
// alias_clause without AS: a ColId that does not lead the clause or join
// that may follow a table_ref.
func (p *Parser) isBareAliasStart() bool {
	return p.isColId() && !p.isReservedForClause() && !p.isJoinKeyword()
}

// isXmlRootNoValueStart reports whether xml_root_version's NO VALUE starts at
// the current token. NO is unreserved: before anything but VALUE it is an
// a_expr, the version (XMLROOT(a, VERSION no)).
func (p *Parser) isXmlRootNoValueStart() bool {
	return p.cur.Type == NO && p.keywordLeads(func(t Token) bool { return t.Type == VALUE_P })
}

// isJsonNestedColumnStart reports whether json_table_column_definition's
// NESTED [PATH] Sconst starts at the current token. NESTED is unreserved:
// before anything but PATH or a string it is a column name.
func (p *Parser) isJsonNestedColumnStart() bool {
	return p.cur.Type == NESTED && p.keywordLeads(func(t Token) bool { return t.Type == PATH || t.Type == SCONST })
}

// isFrameCurrentRowStart reports whether frame_bound's CURRENT_P ROW starts
// at the current token. CURRENT is unreserved: before anything but ROW it
// is a column name in the bound's a_expr (frame_bound: a_expr PRECEDING).
func (p *Parser) isFrameCurrentRowStart() bool {
	return p.cur.Type == CURRENT_P && p.keywordLeads(func(t Token) bool { return t.Type == ROW })
}

// isAlterIdentityOptionStart reports whether tok, the token after SET in
// ALTER [COLUMN] name SET, starts alter_identity_column_option's SET
// GENERATED or SET SeqOptElem. None of these tokens goes on with any other
// SET of alter_table_cmd (DEFAULT, NOT NULL, DATA TYPE, STATISTICS, STORAGE,
// COMPRESSION, EXPRESSION, reloptions). The grammar takes SET AS, SET
// RESTART and SET OWNED BY too and refuses them in its action.
//
// Grammar reference: alter_identity_column_option in
// postgres/src/backend/parser/gram.y. No PG oracle test:
// TestKeywordLeadPredicates checks it against the whole Keywords table.
func isAlterIdentityOptionStart(tok Token) bool {
	return tok.Type == GENERATED || slices.Contains(seqOptElemLeadTokens, tok.Type)
}

// isFuncTypeStart reports whether the current token starts a func_type
// production.
//
//	func_type:
//	    Typename
//	    | type_function_name attrs '%' TYPE_P
//	    | SETOF type_function_name attrs '%' TYPE_P
//
// At the FIRST-set level, FIRST(func_type) = FIRST(Typename), because:
//   - The %TYPE alternatives start with type_function_name, which is
//     already in FIRST(Typename) via SimpleTypename's GenericType path
//     (parseSimpleTypename → parseGenericType → parseTypeFunctionName).
//   - The SETOF prefix is already in FIRST(Typename) via the
//     `SETOF SimpleTypename` alternative.
//
// So isFuncTypeStart is a thin alias for isTypenameStart. The separate
// name documents the call site's intent: "this point is checking whether
// the next token is a func_type lead". Renaming the concept at the call
// site is cheaper than threading the comment everywhere.
//
// Validated against PG 17 by TestFuncTypeLeadTokensMatchPG, which probes
// the parameter type position of CREATE FUNCTION (a func_type position)
// and confirms the predicate matches PG's accept set keyword-for-keyword.
func (p *Parser) isFuncTypeStart() bool {
	return p.isTypenameStart()
}

// numericOnlyLeadTokens is the FIRST set of NumericOnly: FCONST,
// SignedIconst's ICONST, and the sign either takes.
//
// Grammar reference: NumericOnly and SignedIconst in
// postgres/src/backend/parser/gram.y.
//
// DO NOT extend this list without also extending parseNumericOnlyRequired
// in sequence.go, and vice versa.
var numericOnlyLeadTokens = []int{ICONST, FCONST, '+', '-'}

// isNumericOnlyStart reports whether the current token starts a NumericOnly,
// as after RESTART, whose number is optional.
//
// No PG oracle test: no keyword starts a NumericOnly, and every position
// with an optional one takes other keywords after it, so
// TestIsNumericOnlyStartMatchesSlice checks the whole Keywords table.
func (p *Parser) isNumericOnlyStart() bool {
	return slices.Contains(numericOnlyLeadTokens, p.cur.Type)
}

// isRedshiftShowClauseFollow reports whether tok, after a single-word Redshift
// SHOW lead (CONSTRAINTS, FUNCTIONS, PARAMETERS, PROCEDURES, TEMPLATE,
// TEMPLATES), begins that command's clause rather than ending a bare
// `SHOW <parameter>` or `SHOW <prefix>.<parameter>`.
func isRedshiftShowClauseFollow(tok Token) bool {
	return tok.Type != 0 && tok.Type != ';' && tok.Type != '.'
}

// isRedshiftDocShowStart reports whether the tokens after SHOW begin one of
// the Redshift SHOW commands parsed strictly by parseRedshiftDocShowStmt in
// redshift_template_show.go:
//   - SHOW USER LOCKOUT
//   - SHOW COLUMN GRANTS ...
//   - SHOW { RLS | MASKING } POLICIES ...
//   - SHOW { CONSTRAINTS | FUNCTIONS | PARAMETERS | PROCEDURES | TEMPLATE | TEMPLATES } <clause>
//
// Validated by TestIsRedshiftDocShowStart in first_sets_test.go.
func (p *Parser) isRedshiftDocShowStart() bool {
	next := p.peekNext()
	switch {
	case p.cur.Type == USER && p.redshiftTokIsWord(next, "lockout"):
		return true
	case p.cur.Type == COLUMN && p.redshiftTokIsWord(next, "grants"):
		return true
	case (p.redshiftCurIsWord("rls") || p.redshiftCurIsWord("masking")) && p.redshiftTokIsWord(next, "policies"):
		return true
	case p.redshiftCurIsWord("constraints") ||
		p.redshiftCurIsWord("functions") ||
		p.redshiftCurIsWord("parameters") ||
		p.redshiftCurIsWord("procedures") ||
		p.redshiftCurIsWord("template") ||
		p.redshiftCurIsWord("templates"):
		return isRedshiftShowClauseFollow(next)
	default:
		return false
	}
}

// isRedshiftTemplateLead reports whether tok is the unquoted TEMPLATE keyword
// that introduces CREATE [OR REPLACE] TEMPLATE, ALTER TEMPLATE, or DROP
// TEMPLATE. Validated by TestIsRedshiftTemplateLead in first_sets_test.go.
func (p *Parser) isRedshiftTemplateLead(tok Token) bool {
	return tok.Type == TEMPLATE && !p.isDelimitedIdentToken(tok)
}

// redshiftTypenameContinuations is the multiword type grammar: each simple type
// lead that takes a second word, mapped to the words that carry it, as
// parseSimpleTypename reads them in type.go.
//
// DO NOT extend this map without also extending parseSimpleTypename's multiword
// branches, and vice versa.
var redshiftTypenameContinuations = map[int][]int{
	DOUBLE_P:  {PRECISION},
	CHARACTER: {VARYING},
	CHAR_P:    {VARYING},
	NATIONAL:  {CHARACTER, CHAR_P},
	NCHAR:     {VARYING},
	BIT:       {VARYING},
	BINARY:    {VARYING},
	TIMESTAMP: {WITH, WITHOUT},
	TIME:      {WITH, WITHOUT},
	INTERVAL:  {YEAR_P, MONTH_P, DAY_P, HOUR_P, MINUTE_P, SECOND_P},
}

// isRedshiftMultiwordTypenameStart reports whether the current token begins a
// type that runs past it, as CHARACTER VARYING and DOUBLE PRECISION do. Such a
// token names the type, never a function parameter: `f(character varying)` is
// one parameter of that type, not a parameter named character of type varying.
//
// Validated by TestIsRedshiftMultiwordTypenameStart in first_sets_test.go.
func (p *Parser) isRedshiftMultiwordTypenameStart() bool {
	next := p.peekNext().Type
	for _, tok := range redshiftTypenameContinuations[p.cur.Type] {
		if tok == next {
			return true
		}
	}
	return false
}

// isRedshiftDatashareNameStart reports whether the tokens are the unquoted word
// DATASHARE and one name after it: the target of ON DATASHARE datashare_name,
// and the grantee of GRANT EXECUTE ON PROCEDURE ... TO DATASHARE datashare_name.
// DATASHARE is unreserved, so DATASHARE with no name after it is a relation or a
// grantee of that spelling.
//
// Validated by TestIsRedshiftDatashareNameStart in first_sets_test.go.
func (p *Parser) isRedshiftDatashareNameStart() bool {
	return p.redshiftKeywordIs("datashare") && isColIdToken(p.peekNext())
}

// isRedshiftConnectStart reports whether the tokens after GRANT begin
// r_GRANT's CONNECT alternative: the unquoted word CONNECT and then TO, or ON
// WORKGROUP.
//
// Validated by TestIsRedshiftFederatedPermissionStart in first_sets_test.go.
func (p *Parser) isRedshiftConnectStart() bool {
	return p.redshiftKeywordIs("connect") && (p.peekNext().Type == TO || p.peekNext().Type == ON)
}

// isRedshiftDebugStart reports whether the tokens after GRANT or REVOKE begin
// r_GRANT's and r_REVOKE's DEBUG alternative: the unquoted word DEBUG and then
// ON DATABASE.
//
// Validated by TestIsRedshiftFederatedPermissionStart in first_sets_test.go.
func (p *Parser) isRedshiftDebugStart() bool {
	return p.redshiftKeywordIs("debug") && p.peekNext().Type == ON
}

// isRedshiftAdminsOfAccountStart reports whether the grantee is
// ADMINS OF ACCOUNT '<account_id>', which only DEBUG takes.
//
// Validated by TestIsRedshiftIdentityGranteeStart in first_sets_test.go.
func (p *Parser) isRedshiftAdminsOfAccountStart() bool {
	return p.redshiftKeywordIs("admins") && p.peekNext().Type == OF
}

// isRedshiftPublicGranteeStart reports whether PUBLIC is the pseudo-role rather
// than the prefix of a <prefix>:<name> identity, which a colon after it makes.
//
// Validated by TestIsRedshiftIdentityGranteeStart in first_sets_test.go.
func (p *Parser) isRedshiftPublicGranteeStart() bool {
	return p.redshiftKeywordIs("public") && p.peekNext().Type != ':'
}

// isRedshiftRoleIdentityStart reports whether ROLE introduces an Identity Center
// role name, ROLE <prefix>:<name>, rather than being the prefix itself, as in
// ROLE:<name>. ROLE is unreserved.
//
// Validated by TestIsRedshiftIdentityGranteeStart in first_sets_test.go.
func (p *Parser) isRedshiftRoleIdentityStart() bool {
	return p.redshiftKeywordIs("role") && isColIdToken(p.peekNext())
}

// isRedshiftRoleGranteeStart reports whether ROLE introduces a role grantee,
// ROLE role_name, rather than a username of that spelling: ROLE is unreserved,
// so ROLE alone is the username "role".
//
// Validated by TestIsRedshiftNamedGranteeStart in first_sets_test.go.
func (p *Parser) isRedshiftRoleGranteeStart() bool {
	return p.cur.Type == ROLE && isColIdToken(p.peekNext())
}

// isRedshiftGroupGranteeStart reports whether GROUP introduces a group grantee,
// GROUP group_name, rather than a username of that spelling.
//
// Validated by TestIsRedshiftNamedGranteeStart in first_sets_test.go.
func (p *Parser) isRedshiftGroupGranteeStart() bool {
	return p.cur.Type == GROUP_P && isColIdToken(p.peekNext())
}

// isRedshiftScopedPermissionStart reports whether the tokens begin a scoped
// permission, whose privilege list is followed by FOR: the leading privilege
// with FOR right after it. A longer privilege list is read first and reaches the
// same clause with its own FOR.
//
// Validated by TestIsRedshiftScopedPermissionStart in first_sets_test.go.
func (p *Parser) isRedshiftScopedPermissionStart() bool {
	return p.peekNext().Type == FOR
}

// redshiftIntegrationOptionWords is the FIRST set of the integration options
// shared by CREATE DATABASE ... FROM INTEGRATION and ALTER DATABASE ...
// INTEGRATION SET, as RedshiftDocs.g4's createDatabase and alterDatabase rules
// write them. The words are unreserved identifiers, so no token slice can hold
// them; each is matched as an unquoted word.
//
// DO NOT extend this list without also extending
// parseRedshiftIntegrationOptions, and vice versa.
var redshiftIntegrationOptionWords = []string{
	"acceptinvchars",
	"query_all_states",
	"refresh_interval",
	"truncatecolumns",
	"history_mode",
	"auto_remediation",
}

// isRedshiftIntegrationOptionStart reports whether the current token starts one
// of the integration options above.
//
// Validated by TestIsRedshiftIntegrationOptionStart in first_sets_test.go.
func (p *Parser) isRedshiftIntegrationOptionStart() bool {
	for _, word := range redshiftIntegrationOptionWords {
		if p.redshiftKeywordIs(word) {
			return true
		}
	}
	return false
}

// isRedshiftCreateDatabaseSourceStart reports whether the tokens after
// CREATE DATABASE's name begin Redshift's data-source clause: FROM, as in
// FROM INTEGRATION, FROM ARN and FROM DATASHARE, or WITH PERMISSIONS before a
// datashare. A bare WITH belongs to the PostgreSQL createdb options instead.
//
// Validated by TestIsRedshiftCreateDatabaseSourceStart in first_sets_test.go.
func (p *Parser) isRedshiftCreateDatabaseSourceStart() bool {
	switch p.cur.Type {
	case FROM:
		return true
	case WITH:
		return p.redshiftTokIsWord(p.peekNext(), "permissions")
	default:
		return false
	}
}

// isRedshiftAlterDatabaseIntegrationStart reports whether the token after
// ALTER DATABASE's name is Redshift's INTEGRATION clause. INTEGRATION is
// unreserved, so only its unquoted spelling starts the clause; a delimited
// "integration" is an option name.
//
// Validated by TestIsRedshiftAlterDatabaseIntegrationStart in
// first_sets_test.go.
func (p *Parser) isRedshiftAlterDatabaseIntegrationStart() bool {
	return p.redshiftKeywordIs("integration")
}

// isRedshiftDataMovementOptionStart reports whether the token after a comma in
// a Redshift COPY or UNLOAD option tail starts another option. The docs write
// the tail's options as identifiers, so any ColLabel that no clause follows is
// one; FROM, TO, WHERE and the statement terminators end the list instead.
//
// Validated by TestIsRedshiftDataMovementOptionStart in first_sets_test.go.
func (p *Parser) isRedshiftDataMovementOptionStart() bool {
	if !p.isColLabel() {
		return false
	}
	switch p.cur.Type {
	case FROM, TO, WHERE, ';', 0:
		return false
	}
	return true
}

// isRedshiftCopyColumnStart reports whether the single name between COPY's
// table and FROM/TO begins the docs' optional column placeholder, as in
// `COPY a a FROM ...`. The docs write the column list as one ID, so only a
// name immediately before FROM or TO is that placeholder; a second name is not.
//
// Validated by TestIsRedshiftCopyColumnStart in first_sets_test.go.
func (p *Parser) isRedshiftCopyColumnStart() bool {
	if !p.isColLabel() {
		return false
	}
	switch p.peekNext().Type {
	case FROM, TO:
		return true
	default:
		return false
	}
}

// isRedshiftConnectByStart reports whether the tokens begin r_SELECT_synopsis's
// hierarchical-query clause, whose START WITH is optional and whose CONNECT BY
// is not:
//
//	[ ( START WITH <expr> ) CONNECT BY <expr> ]
//
// START is unreserved and CONNECT is no keyword of this package, so both words
// also name a relation or an alias: only START before WITH and CONNECT before
// BY begin the clause (SELECT * FROM t START WITH 1 CONNECT BY 1).
//
// Validated by TestIsRedshiftConnectByStart in first_sets_test.go.
func (p *Parser) isRedshiftConnectByStart() bool {
	if p.cur.Type == START {
		return p.peekNext().Type == WITH || p.cursorAfterCur()
	}
	return p.redshiftKeywordIs("connect") && (p.peekNext().Type == BY || p.cursorAfterCur())
}

// isRedshiftVacuumTwoWordModeStart reports whether the current token begins one
// of the two VACUUM modes r_VACUUM_command writes with two words, SORT ONLY and
// DELETE ONLY. Without ONLY the word is the relation VACUUM acts on, as the
// docs' optional table name allows (VACUUM SORT).
//
// Validated by TestIsRedshiftVacuumTwoWordModeStart in first_sets_test.go.
func (p *Parser) isRedshiftVacuumTwoWordModeStart() bool {
	if p.cur.Type != DELETE_P && !p.redshiftKeywordIs("sort") {
		return false
	}
	return p.peekNext().Type == ONLY || p.cursorAfterCur()
}

// redshiftPartitionTransformTokens is the FIRST set of the partition_transform
// calls that keep their own name: YEAR, MONTH, DAY, HOUR and TRUNCATE. BUCKET is
// no keyword of this package, so isRedshiftPartitionTransformCallStart matches
// it as the word.
var redshiftPartitionTransformTokens = []int{YEAR_P, MONTH_P, DAY_P, HOUR_P, TRUNCATE}

// isRedshiftPartitionTransformCallStart reports whether the current token begins
// one of the partition_transform calls above rather than naming the column a
// bare transform holds. Each of the six is unreserved, so each names a column
// unless '(' follows it.
//
// Grammar reference: materializedViewCreateSqlCommand_partition_transform in
// RedshiftDocs.g4. Validated by TestIsRedshiftPartitionTransformCallStart in
// first_sets_test.go.
func (p *Parser) isRedshiftPartitionTransformCallStart() bool {
	if p.peekNext().Type != '(' {
		return false
	}
	return slices.Contains(redshiftPartitionTransformTokens, p.cur.Type) || p.redshiftKeywordIs("bucket")
}

// isRedshiftNumberStart reports whether the current token starts one of the
// docs' NUMBER values. testdata/tokens.tsv samples NUMBER as an integer, so a
// float is no NUMBER: AUTO REFRESH YES INTERVAL, BUCKET's bucket count and an
// identity's seed and step all take a SignedIconst.
//
// Validated by TestIsRedshiftNumberStart in first_sets_test.go.
func (p *Parser) isRedshiftNumberStart() bool {
	switch p.cur.Type {
	case ICONST:
		return true
	case '+', '-':
		// A sign with no integer after it is no NUMBER, and
		// parseNumericOnly would read it as zero.
		return p.peekNext().Type == ICONST
	}
	return false
}

// redshiftMatViewTableOptionWords is the FIRST set of the ordinary
// materialized-view clauses, in the order materializedViewCreateSqlCommand
// writes them. None of the words is a keyword of this package, so each is
// matched as the unquoted word, and AUTO stands for AUTO REFRESH's two.
//
// DO NOT extend this list without also extending parseRedshiftMatViewTableOptions.
var redshiftMatViewTableOptionWords = []string{
	"backup",
	"diststyle",
	"distkey",
	"sortkey",
	"compound",
	"interleaved",
	"auto",
}

// isRedshiftMatViewTableOptionStart reports whether the current token begins one
// of the ordinary clauses above, which stage names: 0 before BACKUP, 1 before
// DISTSTYLE, 2 before DISTKEY, 3 before SORTKEY and 4 before AUTO REFRESH.
//
// Validated by TestIsRedshiftMatViewTableOptionStart in first_sets_test.go.
func (p *Parser) isRedshiftMatViewTableOptionStart(stage int) bool {
	for _, word := range redshiftMatViewTableOptionWords {
		if !p.redshiftKeywordIs(word) {
			continue
		}
		switch word {
		case "backup":
			return stage <= 0
		case "diststyle":
			return stage <= 1
		case "distkey":
			return stage <= 2
		case "sortkey", "compound", "interleaved":
			return stage <= 3
		default: // "auto"
			return stage <= 4
		}
	}
	return false
}

// isRedshiftIcebergMaterializedViewOptionStart reports whether the current token
// begins one of the clauses the docs put after USING ICEBERG on a materialized
// view: LOCATION, PARTITIONED BY or TABLE PROPERTIES. PARTITIONED is no keyword
// of this package, so it is matched as the unquoted word; LOCATION, BY and TABLE
// are keywords.
//
// Grammar reference: materializedViewCreateSqlCommand in RedshiftDocs.g4.
// Validated by TestIsRedshiftIcebergMaterializedViewOptionStart in
// first_sets_test.go.
func (p *Parser) isRedshiftIcebergMaterializedViewOptionStart() bool {
	return p.cur.Type == LOCATION || p.redshiftKeywordIs("partitioned") || p.cur.Type == TABLE
}

// isRedshiftRoleSpecStart reports whether tok begins a RoleSpec, which a
// role_list repeats after a comma: a NonReservedWord, or one of the three roles
// PostgreSQL writes as keywords. WITH begins no RoleSpec, so a comma before it
// ends the list, which is how r_CREATE_GROUP repeats its WITH clause
// (CREATE GROUP g WITH USER u, WITH USER v).
//
// Grammar reference: RoleSpec in postgres/src/backend/parser/gram.y, and
// createGroup in RedshiftDocs.g4. Validated by TestIsRedshiftRoleSpecStart in
// first_sets_test.go.
func isRedshiftRoleSpecStart(tok Token) bool {
	switch tok.Type {
	case CURRENT_ROLE, CURRENT_USER, SESSION_USER:
		return true
	}
	// parseRoleSpec's other form is parseNonReservedWord, whose FIRST set is
	// wider than ColId's: a type or function name keyword such as FULL names a
	// role too.
	if tok.Type == IDENT {
		return true
	}
	if kw := LookupKeyword(tok.Str); kw != nil && kw.Token == tok.Type {
		switch kw.Category {
		case UnreservedKeyword, ColNameKeyword, TypeFuncNameKeyword:
			return true
		}
	}
	return false
}
