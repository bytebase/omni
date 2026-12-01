package parser

import (
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/oracle/ast"
)

// Exported token aliases used by completion callers and tests.
const (
	IDENT = tokIDENT

	SELECT    = kwSELECT
	INSERT    = kwINSERT
	UPDATE    = kwUPDATE
	DELETE    = kwDELETE
	MERGE     = kwMERGE
	CREATE    = kwCREATE
	ALTER     = kwALTER
	DROP      = kwDROP
	TRUNCATE  = kwTRUNCATE
	COMMENT   = kwCOMMENT
	GRANT     = kwGRANT
	REVOKE    = kwREVOKE
	COMMIT    = kwCOMMIT
	ROLLBACK  = kwROLLBACK
	SAVEPOINT = kwSAVEPOINT
	SET       = kwSET
	BEGIN     = kwBEGIN
	DECLARE   = kwDECLARE
	WITH      = kwWITH

	FROM      = kwFROM
	WHERE     = kwWHERE
	GROUP     = kwGROUP
	HAVING    = kwHAVING
	ORDER     = kwORDER
	BY        = kwBY
	AS        = kwAS
	JOIN      = kwJOIN
	ON        = kwON
	USING     = kwUSING
	UNION     = kwUNION
	INTERSECT = kwINTERSECT
	MINUS     = kwMINUS
	OFFSET    = kwOFFSET
	FETCH     = kwFETCH

	TABLE     = kwTABLE
	VIEW      = kwVIEW
	SEQUENCE  = kwSEQUENCE
	SYNONYM   = kwSYNONYM
	INDEX     = kwINDEX
	USER      = kwUSER
	ROLE      = kwROLE
	TYPE      = kwTYPE
	PACKAGE   = kwPACKAGE
	PROCEDURE = kwPROCEDURE
	FUNCTION  = kwFUNCTION
	TRIGGER   = kwTRIGGER
)

// reverseOracleKeywordMap maps a keyword token type to its uppercase spelling.
// It is built at package init and only read afterwards, so concurrent callers
// of TokenName need no locking.
var reverseOracleKeywordMap = buildReverseOracleKeywordMap()

func buildReverseOracleKeywordMap() map[int]string {
	m := make(map[int]string, len(oracleKeywords))
	for word, tok := range oracleKeywords {
		m[tok] = strings.ToUpper(word)
	}
	return m
}

// TokenName returns the SQL keyword string for a token type, or "" when the
// token is not a keyword useful for completion.
func TokenName(tokenType int) string {
	if tokenType > 0 && tokenType < 256 {
		return string(rune(tokenType))
	}
	if name, ok := reverseOracleKeywordMap[tokenType]; ok {
		return name
	}
	switch tokenType {
	case tokIDENT, tokQIDENT, tokICONST, tokFCONST, tokSCONST, tokNCHARLIT, tokBIND:
		return ""
	}
	return ""
}

// IsReservedKeyword reports whether word is an Oracle SQL reserved word that
// cannot be used as a nonquoted identifier.
func IsReservedKeyword(word string) bool {
	tok, ok := oracleKeywords[strings.ToUpper(word)]
	if !ok {
		return false
	}
	return isOracleSQLReservedKeyword(Token{Type: tok, Str: strings.ToUpper(word)})
}

// IsLiteralTokenType reports whether a token type is a string or number literal.
func IsLiteralTokenType(typ int) bool {
	switch typ {
	case tokICONST, tokFCONST, tokSCONST, tokNCHARLIT:
		return true
	default:
		return false
	}
}

// Tokenize runs the Oracle lexer and returns all non-EOF tokens.
func Tokenize(sql string) []Token {
	// Completion sees every branch of a conditional compilation directive:
	// the caret may stand in one the preprocessor would not select.
	lex := NewLexer(sql)
	var tokens []Token
	for {
		tok := lex.nextRaw()
		if tok.Type == tokEOF {
			break
		}
		tokens = append(tokens, tok)
	}
	return tokens
}

// completionTokens returns the tokens completion at caret reads: the code
// with each conditional compilation directive resolved, so that candidates
// and scope come from one variant of it. Of each $IF it keeps the branch
// that holds the caret, and otherwise the branch the preprocessor selects,
// the first whose condition the text does not settle; an $ERROR goes. A
// condition or $ERROR message that holds the caret is kept.
func completionTokens(sql string, caret int) []Token {
	r := &ccResolver{sql: sql, toks: Tokenize(sql), caret: caret}
	for r.pos < len(r.toks) {
		r.code(true)
		r.pos++ // a stray $THEN, $ELSIF, $ELSE, or $END
	}
	return r.out
}

// ccResolver resolves the directives of raw tokens for completionTokens.
// It reads each $IF's structure once, into groups, so that resolving the
// branches nested in a kept one reads no token again.
type ccResolver struct {
	sql    string
	toks   []Token
	pos    int
	caret  int
	out    []Token
	groups map[int]*ccGroup
	depth  int // nesting depth of the $IF being read (see ifGroup)
}

// ccBranch is a branch of an $IF: its condition, unset for $ELSE, and its
// body, the tokens toks[body:end] at bytes from to to.
type ccBranch struct {
	cond      nodes.Loc
	hasCond   bool
	body, end int
	from, to  int
}

// ccGroup is the structure of an $IF: its branches, the token after its
// $END, the tokens of a condition that holds the caret, and whether a
// condition is left without its $THEN.
type ccGroup struct {
	branches              []ccBranch
	after                 int
	caretFrom, caretTo    int
	unterminatedCondition bool
}

// code reads code up to the $THEN, $ELSIF, $ELSE, or $END that ends it,
// emitting its tokens when emit is set.
func (r *ccResolver) code(emit bool) {
	for r.pos < len(r.toks) {
		tok := r.toks[r.pos]
		if tok.Type != tokDIRECTIVE {
			if emit {
				r.out = append(r.out, tok)
			}
			r.pos++
			continue
		}
		switch tok.Str {
		case "$IF":
			r.pos++
			r.ifGroup(emit)
		case "$ERROR":
			// Its message goes, but where the caret is in it.
			start := r.pos + 1
			for r.pos++; r.pos < len(r.toks) && !(r.toks[r.pos].Type == tokDIRECTIVE && r.toks[r.pos].Str == "$END"); r.pos++ {
			}
			to := len(r.sql)
			if r.pos < len(r.toks) {
				to = r.toks[r.pos].Loc
			}
			if emit && tok.End <= r.caret && r.caret <= to {
				r.out = append(r.out, r.toks[start:r.pos]...)
			}
			r.pos++
		default:
			return
		}
	}
}

// ifGroup reads an $IF after its $IF token, through its $END, emitting the
// branch it keeps when emit is set: a condition that holds the caret,
// which stands for the whole $IF, or else the branch choose picks.
func (r *ccResolver) ifGroup(emit bool) {
	if r.depth >= maxNestingDepth {
		// Completion is best effort: an $IF nested this deep is left out,
		// rather than recursing until the stack overflows.
		r.skipGroup()
		return
	}
	r.depth++
	defer func() { r.depth-- }()
	g := r.group(r.pos)
	switch {
	case !emit:
	case g.caretFrom >= 0:
		r.out = append(r.out, r.toks[g.caretFrom:g.caretTo]...)
	case !g.unterminatedCondition:
		if i := r.choose(g.branches); i >= 0 {
			r.pos = g.branches[i].body
			r.code(true)
		}
	}
	r.pos = g.after
}

// skipGroup moves past the $END of the $IF whose condition starts at r.pos,
// and of the $IF and $ERROR directives nested in it, in one loop.
func (r *ccResolver) skipGroup() {
	inError := false
	for open := 1; r.pos < len(r.toks) && open > 0; r.pos++ {
		tok := r.toks[r.pos]
		if tok.Type != tokDIRECTIVE {
			continue
		}
		switch {
		case tok.Str == "$END" && inError:
			// The $END of an $ERROR message closes no $IF.
			inError = false
		case inError:
		case tok.Str == "$IF":
			open++
		case tok.Str == "$ERROR":
			inError = true
		case tok.Str == "$END":
			open--
		}
	}
}

// group returns the structure of the $IF whose condition starts at token
// start, reading it the first time.
func (r *ccResolver) group(start int) *ccGroup {
	if g, ok := r.groups[start]; ok {
		return g
	}
	g := &ccGroup{caretFrom: -1}
	r.pos = start
	for directive := "$IF"; directive == "$IF" || directive == "$ELSIF" || directive == "$ELSE"; {
		b := ccBranch{cond: nodes.Loc{Start: -1, End: -1}, hasCond: directive != "$ELSE"}
		if b.hasCond {
			from := r.pos
			for r.pos < len(r.toks) && r.toks[r.pos].Type != tokDIRECTIVE {
				r.pos++
			}
			if r.pos > from {
				b.cond = nodes.Loc{Start: r.toks[from].Loc, End: r.toks[r.pos-1].End}
			}
			to := len(r.sql)
			if r.pos < len(r.toks) {
				to = r.toks[r.pos].Loc
			}
			if g.caretFrom < 0 && r.toks[from-1].End <= r.caret && r.caret <= to {
				g.caretFrom, g.caretTo = from, r.pos
			}
			if r.pos == len(r.toks) || r.toks[r.pos].Str != "$THEN" {
				// A condition still being written, or a malformed one.
				g.unterminatedCondition = true
				break
			}
			r.pos++ // consume $THEN
		}
		b.body, b.from = r.pos, r.toks[r.pos-1].End
		r.code(false)
		b.end, b.to, directive = r.pos, len(r.sql), ""
		if r.pos < len(r.toks) {
			b.to, directive = r.toks[r.pos].Loc, r.toks[r.pos].Str
			r.pos++
		}
		g.branches = append(g.branches, b)
	}
	g.after = r.pos
	if r.groups == nil {
		r.groups = map[int]*ccGroup{}
	}
	r.groups[start] = g
	return g
}

// choose returns the index of the branch to keep, or -1 for none.
func (r *ccResolver) choose(branches []ccBranch) int {
	for i, b := range branches {
		if b.from <= r.caret && r.caret <= b.to {
			return i
		}
	}
	for i, b := range branches {
		if !b.hasCond || b.cond.Start < 0 {
			return i
		}
		if value, ok, _ := staticCondition(r.sql, b.cond); !ok || value != ccFalse {
			return i
		}
	}
	return -1
}

// RuleCandidate represents a grammar rule candidate at the completion cursor.
type RuleCandidate struct {
	Rule string
}

// CandidateSet holds token and rule candidates collected for completion.
type CandidateSet struct {
	Tokens []int
	Rules  []RuleCandidate
	seen   map[int]bool
	seenR  map[string]bool
}

func newCandidateSet() *CandidateSet {
	return &CandidateSet{
		seen:  make(map[int]bool),
		seenR: make(map[string]bool),
	}
}

func (cs *CandidateSet) addToken(t int) {
	if cs == nil || cs.seen[t] {
		return
	}
	cs.seen[t] = true
	cs.Tokens = append(cs.Tokens, t)
}

func (cs *CandidateSet) addRule(rule string) {
	if cs == nil || cs.seenR[rule] {
		return
	}
	cs.seenR[rule] = true
	cs.Rules = append(cs.Rules, RuleCandidate{Rule: rule})
}

// HasToken reports whether the candidate set contains a token type.
func (cs *CandidateSet) HasToken(t int) bool {
	return cs != nil && cs.seen[t]
}

// HasRule reports whether the candidate set contains a grammar rule.
func (cs *CandidateSet) HasRule(rule string) bool {
	return cs != nil && cs.seenR[rule]
}

var oracleTopLevelCompletionTokens = []int{
	kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwMERGE, kwCREATE, kwALTER, kwDROP,
	kwTRUNCATE, kwCOMMENT, kwGRANT, kwREVOKE, kwCOMMIT, kwROLLBACK, kwSAVEPOINT,
	kwSET, kwBEGIN, kwDECLARE, kwWITH, kwCALL, kwEXPLAIN, kwLOCK, kwRENAME,
}

// Collect returns parser-native completion candidates for sql at cursorOffset.
//
// The initial implementation is deliberately conservative: it provides stable
// top-level token candidates and a few structural rule signals. Later phases add
// deeper clause and scope instrumentation.
func Collect(sql string, cursorOffset int) *CandidateSet {
	if cursorOffset < 0 {
		cursorOffset = 0
	}
	if cursorOffset > len(sql) {
		cursorOffset = len(sql)
	}

	prefix := completionPrefix(sql, cursorOffset)
	collectOffset := cursorOffset - len(prefix)
	cs, _ := collectOracleCandidates(sql, multisetOperatorsAsWords(completionTokens(sql, cursorOffset)), collectOffset, prefix)
	return cs
}

// multisetOperatorsAsWords retypes the EXCEPT of MULTISET EXCEPT, an
// operator inside an expression, as a word, so the scans that end a select
// list or a query at a set operator pass over it: SELECT a MULTISET EXCEPT
// b AS c FROM t names its column C. An EXCEPT a query follows is the set
// operator, after a column named MULTISET too: SELECT multiset EXCEPT
// SELECT c FROM t.
func multisetOperatorsAsWords(tokens []Token) []Token {
	for i := 1; i < len(tokens); i++ {
		if tokens[i].Type != kwEXCEPT || tokens[i-1].Type != kwMULTISET {
			continue
		}
		next := i + 1
		if next < len(tokens) && (tokens[next].Type == kwALL || tokens[next].Type == kwDISTINCT) {
			next++
		}
		for next < len(tokens) && tokens[next].Type == '(' {
			next++
		}
		if next < len(tokens) && (tokens[next].Type == kwSELECT || tokens[next].Type == kwWITH) {
			continue
		}
		tokens[i].Type = tokIDENT
	}
	return tokens
}

func collectOracleCandidates(_ string, allTokens []Token, collectOffset int, prefix string) (*CandidateSet, *CompletionIntent) {
	cs := newCandidateSet()
	tokens := tokensBeforeOffset(allTokens, collectOffset)
	if atOracleStatementStart(tokens) {
		addTopLevelCandidates(cs)
		return cs, &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindUnknown}}
	}

	// Partial top-level keyword, e.g. SEL|.
	if len(tokens) == 0 && prefix != "" {
		addTopLevelCandidates(cs)
		return cs, &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindUnknown}}
	}
	if ddlIntent, handled := inferOracleDDLCompletionIntent(cs, allTokens, tokens, collectOffset); handled {
		addRulesForOracleIntent(cs, ddlIntent)
		addOracleStructuralTokenCandidates(cs, allTokens, tokens, collectOffset)
		return cs, ddlIntent
	}
	intent := inferOracleCompletionIntent(allTokens, tokens, collectOffset)
	addRulesForOracleIntent(cs, intent)
	addOracleStructuralTokenCandidates(cs, allTokens, tokens, collectOffset)
	return cs, intent
}

func addRulesForOracleIntent(cs *CandidateSet, intent *CompletionIntent) {
	if intent == nil {
		return
	}
	for _, kind := range intent.ObjectKinds {
		switch kind {
		case ObjectKindTable, ObjectKindView:
			cs.addRule("table_ref")
		case ObjectKindColumn:
			cs.addRule("columnref")
		case ObjectKindSchema:
			cs.addRule("schema_ref")
		case ObjectKindSequence:
			cs.addRule("sequence_ref")
		case ObjectKindSequenceMember:
			cs.addRule("sequence_member_ref")
		case ObjectKindProcedure:
			cs.addRule("proc_ref")
		case ObjectKindFunction:
			cs.addRule("func_name")
			addOracleKeywordCandidatesBy(cs, isOracleFunctionKeyword)
		case ObjectKindPackage:
			cs.addRule("package_ref")
		case ObjectKindType:
			cs.addRule("type_name")
			addOracleKeywordCandidatesBy(cs, isOracleTypeKeyword)
		case ObjectKindIndex:
			cs.addRule("index_ref")
		case ObjectKindTrigger:
			cs.addRule("trigger_ref")
		case ObjectKindConstraint:
			cs.addRule("constraint_ref")
		case ObjectKindSynonym:
			cs.addRule("synonym_ref")
		case ObjectKindPackageMember:
			cs.addRule("package_member_ref")
		case ObjectKindDatabaseLink:
			cs.addRule("database_link_ref")
		case ObjectKindVariable:
			cs.addRule("variable_ref")
		}
		if kind == ObjectKindColumn {
			addOracleKeywordCandidatesBy(cs, isOraclePseudoColumnKeyword)
		}
	}
}

func addOracleKeywordCandidatesBy(cs *CandidateSet, pred func(int) bool) {
	tokens := make([]int, 0)
	for _, tok := range oracleKeywords {
		if pred(tok) {
			tokens = append(tokens, tok)
		}
	}
	sort.Slice(tokens, func(i, j int) bool {
		return TokenName(tokens[i]) < TokenName(tokens[j])
	})
	for _, tok := range tokens {
		cs.addToken(tok)
	}
}

func completionPrefix(sql string, cursorOffset int) string {
	if cursorOffset > len(sql) {
		cursorOffset = len(sql)
	}
	if cursorOffset < 0 {
		cursorOffset = 0
	}
	i := cursorOffset
	for i > 0 {
		c := sql[i-1]
		if isCompletionIdentByte(c) {
			i--
			continue
		}
		break
	}
	return sql[i:cursorOffset]
}

func isCompletionIdentByte(c byte) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') ||
		c == '_' || c == '$' || c == '#'
}

func tokensBeforeOffset(tokens []Token, offset int) []Token {
	result := tokens[:0]
	for _, tok := range tokens {
		if tok.Loc >= offset {
			break
		}
		result = append(result, tok)
	}
	return result
}

func atOracleStatementStart(tokens []Token) bool {
	for i := len(tokens) - 1; i >= 0; i-- {
		switch tokens[i].Type {
		case ';':
			return true
		case tokEOF:
			continue
		default:
			return false
		}
	}
	return true
}

func addTopLevelCandidates(cs *CandidateSet) {
	for _, tok := range oracleTopLevelCompletionTokens {
		cs.addToken(tok)
	}
}

func inferOracleCompletionIntent(allTokens []Token, before []Token, collectOffset int) *CompletionIntent {
	intent := &CompletionIntent{}
	if len(before) == 0 {
		return intent
	}

	if before[len(before)-1].Type == '@' {
		intent.ObjectKinds = []ObjectKind{ObjectKindDatabaseLink}
		return intent
	}

	if dmlIntent := inferOracleDMLCompletionIntent(allTokens, before, collectOffset); len(dmlIntent.ObjectKinds) > 0 {
		return dmlIntent
	}

	if q, ok := oracleDottedQualifierBefore(before); ok {
		if oracleCursorInTableRef(allTokens, collectOffset) {
			intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
			intent.Qualifier.Schema = q
			return intent
		}
		intent.ObjectKinds = []ObjectKind{ObjectKindColumn, ObjectKindPackageMember, ObjectKindSequenceMember}
		intent.Qualifier.Object = q
		return intent
	}

	prev := previousNonPunctuation(before)
	if oracleCursorInPLSQLDeclarationType(allTokens, collectOffset) {
		intent.ObjectKinds = []ObjectKind{ObjectKindType}
		return intent
	}
	if prev.Type == kwBEGIN || prev.Type == kwTHEN || prev.Type == kwELSE {
		intent.ObjectKinds = []ObjectKind{ObjectKindUnknown}
		return intent
	}
	if prev.Type == kwFROM || prev.Type == kwJOIN {
		intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
		return intent
	}
	if prev.Type == kwWHERE || prev.Type == kwON || prev.Type == kwBY || prev.Type == kwUSING {
		intent.ObjectKinds = []ObjectKind{ObjectKindColumn}
		return intent
	}
	if prev.Type == kwINTO && oracleCursorInSelectInto(allTokens, collectOffset) {
		intent.ObjectKinds = []ObjectKind{ObjectKindVariable}
		return intent
	}
	if prev.Type == kwEXISTS {
		intent.ObjectKinds = []ObjectKind{ObjectKindUnknown}
		return intent
	}
	if prev.Type == kwSELECT {
		intent.ObjectKinds = []ObjectKind{ObjectKindColumn, ObjectKindFunction}
		return intent
	}
	if oracleTokenStartsExpression(prev.Type) {
		intent.ObjectKinds = []ObjectKind{ObjectKindColumn, ObjectKindFunction}
		return intent
	}
	if oracleCursorInSelectTarget(allTokens, collectOffset) ||
		oracleCursorInExpressionClause(allTokens, collectOffset) ||
		oracleCursorInOrderingExpression(allTokens, collectOffset) {
		intent.ObjectKinds = []ObjectKind{ObjectKindColumn, ObjectKindFunction}
		return intent
	}
	if oracleCursorInTableRef(allTokens, collectOffset) {
		intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
		return intent
	}
	return intent
}

func inferOracleDDLCompletionIntent(cs *CandidateSet, allTokens []Token, before []Token, collectOffset int) (*CompletionIntent, bool) {
	intent := &CompletionIntent{}
	stmtStart, _ := oracleStatementTokenBounds(allTokens, collectOffset)
	if stmtStart >= len(allTokens) {
		return intent, false
	}
	first := allTokens[stmtStart]
	prev := previousNonPunctuation(before)
	if q, ok := oracleDottedQualifierBefore(before); ok {
		context := oracleKeywordBeforeDottedQualifier(before)
		switch first.Type {
		case kwDROP:
			switch context.Type {
			case kwTABLE:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable, ObjectKindView}, Qualifier: MultipartName{Schema: q}}, true
			case kwVIEW:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindView}, Qualifier: MultipartName{Schema: q}}, true
			case kwSEQUENCE:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindSequence}, Qualifier: MultipartName{Schema: q}}, true
			case kwPROCEDURE:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindProcedure}, Qualifier: MultipartName{Schema: q}}, true
			case kwFUNCTION:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindFunction}, Qualifier: MultipartName{Schema: q}}, true
			case kwINDEX:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindIndex}, Qualifier: MultipartName{Schema: q}}, true
			case kwSYNONYM:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindSynonym}, Qualifier: MultipartName{Schema: q}}, true
			case kwTRIGGER:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTrigger}, Qualifier: MultipartName{Schema: q}}, true
			}
		case kwCOMMENT:
			switch context.Type {
			case kwCOLUMN:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindColumn}, Qualifier: MultipartName{Object: q}}, true
			case kwTABLE:
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable, ObjectKindView}, Qualifier: MultipartName{Schema: q}}, true
			}
		case kwGRANT, kwREVOKE:
			if context.Type == kwON {
				return &CompletionIntent{ObjectKinds: oracleGrantRevokeObjectKinds(before[stmtStart:]), Qualifier: MultipartName{Schema: q}}, true
			}
		case kwALTER:
			if context.Type == kwTABLE {
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable}, Qualifier: MultipartName{Schema: q}}, true
			}
		case kwTRUNCATE:
			if context.Type == kwTABLE {
				return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable}, Qualifier: MultipartName{Schema: q}}, true
			}
		}
	}
	switch first.Type {
	case kwCREATE:
		if prev.Type == kwCREATE {
			for _, tok := range []int{kwTABLE, kwVIEW, kwINDEX, kwSEQUENCE, kwSYNONYM, kwPROCEDURE, kwFUNCTION, kwPACKAGE, kwTRIGGER, kwUSER, kwROLE, kwTYPE} {
				cs.addToken(tok)
			}
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindUnknown}}, true
		}
		if oracleCreateIndexTableContext(allTokens[stmtStart:], collectOffset) {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable, ObjectKindView}}, true
		}
		if q, ok := oracleCreateIndexColumnContext(allTokens[stmtStart:], collectOffset); ok {
			return &CompletionIntent{
				ObjectKinds: []ObjectKind{ObjectKindColumn},
				Qualifier:   MultipartName{Object: q},
			}, true
		}
		if prev.Type == kwREFERENCES {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable, ObjectKindView}}, true
		}
		if q, ok := oracleCreateTableColumnReferenceContext(allTokens[stmtStart:], collectOffset); ok {
			return &CompletionIntent{
				ObjectKinds: []ObjectKind{ObjectKindColumn},
				Qualifier:   MultipartName{Object: q},
			}, true
		}
		if oracleCreateTableConstraintColumnContext(allTokens[stmtStart:], collectOffset) {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindColumn}}, true
		}
		if oracleCreateTableColumnStartContext(allTokens[stmtStart:], collectOffset) {
			for _, tok := range []int{kwCONSTRAINT, kwPRIMARY, kwUNIQUE, kwFOREIGN, kwCHECK} {
				cs.addToken(tok)
			}
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindUnknown}}, true
		}
		if oracleCreateTableColumnOptionContext(allTokens[stmtStart:], collectOffset) {
			for _, tok := range []int{kwNOT, kwNULL, kwDEFAULT, kwPRIMARY, kwUNIQUE, kwREFERENCES, kwCHECK} {
				cs.addToken(tok)
			}
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindUnknown}}, true
		}
		if oracleCreateTableTypeContext(allTokens[stmtStart:], collectOffset) {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindType}}, true
		}
	case kwALTER:
		switch prev.Type {
		case kwSEQUENCE:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindSequence}}, true
		case kwVIEW:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindView}}, true
		case kwPROCEDURE:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindProcedure}}, true
		}
		if prev.Type == kwTABLE {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable}}, true
		}
		if oracleSeenToken(before[stmtStart:], kwTABLE) && prev.Type == kwADD {
			for _, tok := range []int{kwCOLUMN, kwCONSTRAINT, kwPRIMARY, kwUNIQUE, kwFOREIGN, kwCHECK} {
				cs.addToken(tok)
			}
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindUnknown}}, true
		}
		if oracleSeenToken(before[stmtStart:], kwTABLE) && oracleSeenToken(before[stmtStart:], kwDROP) && prev.Type == kwCOLUMN {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindColumn}}, true
		}
		if oracleSeenToken(before[stmtStart:], kwTABLE) && prev.Type == kwMODIFY {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindColumn}}, true
		}
		if oracleSeenToken(before[stmtStart:], kwTABLE) && oracleSeenToken(before[stmtStart:], kwDROP) && prev.Type == kwCONSTRAINT {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindConstraint}}, true
		}
	case kwDROP:
		switch prev.Type {
		case kwTABLE:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable}}, true
		case kwVIEW:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindView}}, true
		case kwSEQUENCE:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindSequence}}, true
		case kwPROCEDURE:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindProcedure}}, true
		case kwFUNCTION:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindFunction}}, true
		case kwINDEX:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindIndex}}, true
		case kwSYNONYM:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindSynonym}}, true
		case kwTRIGGER:
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTrigger}}, true
		}
	case kwTRUNCATE:
		if prev.Type == kwTABLE {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable}}, true
		}
	case kwCOMMENT:
		if q, ok := oracleDottedQualifierBefore(before); ok && oracleSeenToken(before[stmtStart:], kwCOLUMN) {
			return &CompletionIntent{
				ObjectKinds: []ObjectKind{ObjectKindColumn},
				Qualifier:   MultipartName{Object: q},
			}, true
		}
		if prev.Type == kwTABLE {
			return &CompletionIntent{ObjectKinds: []ObjectKind{ObjectKindTable}}, true
		}
	case kwGRANT, kwREVOKE:
		if prev.Type == kwON {
			return &CompletionIntent{ObjectKinds: oracleGrantRevokeObjectKinds(before[stmtStart:])}, true
		}
	}
	return intent, false
}

func oracleGrantRevokeObjectKinds(tokens []Token) []ObjectKind {
	kinds := []ObjectKind{ObjectKindTable, ObjectKindView}
	for _, tok := range tokens {
		if tok.Type == kwON {
			break
		}
		switch tok.Type {
		case kwSELECT:
			return append(kinds, ObjectKindSequence)
		case kwEXECUTE:
			return []ObjectKind{ObjectKindProcedure, ObjectKindFunction, ObjectKindPackage, ObjectKindType}
		}
	}
	return kinds
}

func oracleCreateTableTypeContext(tokens []Token, offset int) bool {
	if len(tokens) < 2 || tokens[0].Type != kwCREATE || tokens[1].Type != kwTABLE {
		return false
	}
	for i := 2; i < len(tokens); i++ {
		if tokens[i].Loc >= offset {
			return false
		}
		if tokens[i].Type == '(' {
			closeIdx := oracleMatchingParen(tokens, i)
			return closeIdx < 0 || tokens[closeIdx].Loc >= offset
		}
	}
	return false
}

func oracleCreateTableColumnStartContext(tokens []Token, offset int) bool {
	if !oracleCreateTableOpenBefore(tokens, offset) {
		return false
	}
	return lastTokenBeforeOffset(tokens, offset).Type == ','
}

func oracleCreateTableColumnOptionContext(tokens []Token, offset int) bool {
	if !oracleCreateTableOpenBefore(tokens, offset) {
		return false
	}
	prev := previousNonPunctuation(tokensBeforeOffset(tokens, offset))
	return isOracleTypeKeyword(prev.Type) || prev.Type == tokICONST || prev.Type == ')'
}

func oracleCreateTableConstraintColumnContext(tokens []Token, offset int) bool {
	if !oracleCreateTableOpenBefore(tokens, offset) {
		return false
	}
	before := tokensBeforeOffset(tokens, offset)
	openIdx := lastUnclosedParenBeforeOffset(tokens, offset)
	if openIdx < 0 || openIdx >= len(before) {
		return false
	}
	for i := openIdx - 1; i >= 0; i-- {
		switch before[i].Type {
		case kwPRIMARY, kwFOREIGN:
			return true
		case kwREFERENCES, kwCHECK, ',':
			return false
		}
	}
	return false
}

func oracleCreateTableColumnReferenceContext(tokens []Token, offset int) (string, bool) {
	if !oracleCreateTableOpenBefore(tokens, offset) {
		return "", false
	}
	openIdx := lastUnclosedParenBeforeOffset(tokens, offset)
	if openIdx < 2 {
		return "", false
	}
	tableTok := tokens[openIdx-1]
	if !isOracleCompletionIdent(tableTok) {
		return "", false
	}
	for i := openIdx - 2; i >= 0; i-- {
		if tokens[i].Type == kwREFERENCES {
			return tableTok.Str, true
		}
		if tokens[i].Type == ',' || tokens[i].Type == kwPRIMARY || tokens[i].Type == kwFOREIGN {
			return "", false
		}
	}
	return "", false
}

func oracleCreateIndexTableContext(tokens []Token, offset int) bool {
	if len(tokens) < 2 || tokens[0].Type != kwCREATE || !oracleSeenToken(tokensBeforeOffset(tokens, offset), kwINDEX) {
		return false
	}
	return previousNonPunctuation(tokensBeforeOffset(tokens, offset)).Type == kwON
}

func oracleCreateIndexColumnContext(tokens []Token, offset int) (string, bool) {
	if len(tokens) < 2 || tokens[0].Type != kwCREATE || !oracleSeenToken(tokensBeforeOffset(tokens, offset), kwINDEX) {
		return "", false
	}
	openIdx := lastUnclosedParenBeforeOffset(tokens, offset)
	if openIdx < 1 {
		return "", false
	}
	tableTok := tokens[openIdx-1]
	if !isOracleCompletionIdent(tableTok) {
		return "", false
	}
	for i := openIdx - 2; i >= 0; i-- {
		if tokens[i].Type == kwON {
			return tableTok.Str, true
		}
	}
	return "", false
}

func oracleCreateTableOpenBefore(tokens []Token, offset int) bool {
	if len(tokens) < 2 || tokens[0].Type != kwCREATE || tokens[1].Type != kwTABLE {
		return false
	}
	return lastUnclosedParenBeforeOffset(tokens, offset) >= 0
}

func inferOracleDMLCompletionIntent(allTokens []Token, before []Token, collectOffset int) *CompletionIntent {
	intent := &CompletionIntent{}
	stmtStart, _ := oracleStatementTokenBounds(allTokens, collectOffset)
	if stmtStart >= len(allTokens) {
		return intent
	}
	first := allTokens[stmtStart]
	prev := previousNonPunctuation(before)
	if q, ok := oracleDottedQualifierBefore(before); ok {
		context := oracleKeywordBeforeDottedQualifier(before)
		switch first.Type {
		case kwINSERT:
			if context.Type == kwINTO {
				intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
				intent.Qualifier = MultipartName{Schema: q}
				return intent
			}
		case kwUPDATE:
			if context.Type == kwUPDATE {
				intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
				intent.Qualifier = MultipartName{Schema: q}
				return intent
			}
		case kwDELETE:
			if context.Type == kwFROM {
				intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
				intent.Qualifier = MultipartName{Schema: q}
				return intent
			}
		case kwMERGE:
			if context.Type == kwINTO || context.Type == kwUSING {
				intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
				intent.Qualifier = MultipartName{Schema: q}
				return intent
			}
		}
	}
	switch first.Type {
	case kwINSERT:
		if prev.Type == kwINTO {
			intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
			return intent
		}
		if oracleInsertColumnListContext(allTokens[stmtStart:], collectOffset) {
			intent.ObjectKinds = []ObjectKind{ObjectKindColumn}
			return intent
		}
		if oracleSeenToken(before[stmtStart:], kwVALUES) {
			intent.ObjectKinds = []ObjectKind{ObjectKindColumn, ObjectKindFunction}
			return intent
		}
	case kwUPDATE:
		if prev.Type == kwUPDATE {
			intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
			return intent
		}
		if oracleSeenToken(before[stmtStart:], kwSET) || prev.Type == kwWHERE {
			intent.ObjectKinds = []ObjectKind{ObjectKindColumn, ObjectKindFunction}
			return intent
		}
	case kwDELETE:
		if prev.Type == kwFROM {
			intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
			return intent
		}
		if prev.Type == kwWHERE || oracleSeenToken(before[stmtStart:], kwWHERE) {
			intent.ObjectKinds = []ObjectKind{ObjectKindColumn, ObjectKindFunction}
			return intent
		}
	case kwMERGE:
		if prev.Type == kwINTO || prev.Type == kwUSING {
			intent.ObjectKinds = []ObjectKind{ObjectKindTable, ObjectKindView}
			return intent
		}
		if prev.Type == kwON || oracleSeenToken(before[stmtStart:], kwON) {
			intent.ObjectKinds = []ObjectKind{ObjectKindColumn, ObjectKindFunction}
			return intent
		}
	}
	return intent
}

func oracleInsertColumnListContext(tokens []Token, offset int) bool {
	intoIdx := -1
	for i, tok := range tokens {
		if tok.Type == kwINTO {
			intoIdx = i
			break
		}
	}
	if intoIdx < 0 {
		return false
	}
	for i := intoIdx + 1; i < len(tokens); i++ {
		if tokens[i].Loc >= offset {
			return false
		}
		if tokens[i].Type == '(' {
			closeIdx := oracleMatchingParen(tokens, i)
			return closeIdx < 0 || tokens[closeIdx].Loc >= offset
		}
		if tokens[i].Type == kwVALUES || tokens[i].Type == kwSELECT {
			return false
		}
	}
	return false
}

func oracleSeenToken(tokens []Token, tokenType int) bool {
	for _, tok := range tokens {
		if tok.Type == tokenType {
			return true
		}
	}
	return false
}

func lastTokenBeforeOffset(tokens []Token, offset int) Token {
	for i := len(tokens) - 1; i >= 0; i-- {
		if tokens[i].Loc < offset {
			return tokens[i]
		}
	}
	return Token{}
}

func previousNonPunctuation(tokens []Token) Token {
	for i := len(tokens) - 1; i >= 0; i-- {
		switch tokens[i].Type {
		case ',', '(', ')':
			continue
		default:
			return tokens[i]
		}
	}
	return Token{}
}

func oracleTokenStartsExpression(tokenType int) bool {
	switch tokenType {
	case kwAND, kwOR, kwBETWEEN, kwIN, kwTHEN, kwELSE, '+', '-', '*', '/', '=', '<', '>', '|':
		return true
	default:
		return false
	}
}

func oracleDottedQualifierBefore(tokens []Token) (string, bool) {
	if len(tokens) < 2 || tokens[len(tokens)-1].Type != '.' {
		return "", false
	}
	qualifier := tokens[len(tokens)-2]
	if !isOracleCompletionIdent(qualifier) {
		return "", false
	}
	return qualifier.Str, true
}

func oracleKeywordBeforeDottedQualifier(tokens []Token) Token {
	if _, ok := oracleDottedQualifierBefore(tokens); !ok {
		return Token{}
	}
	for i := len(tokens) - 3; i >= 0; i-- {
		switch tokens[i].Type {
		case ',', '(', ')', '.':
			continue
		default:
			return tokens[i]
		}
	}
	return Token{}
}

func oracleCursorInSelectTarget(tokens []Token, offset int) bool {
	stmtStart, stmtEnd := oracleStatementTokenBounds(tokens, offset)
	selectIdx := -1
	for i := stmtStart; i < stmtEnd; i++ {
		if tokens[i].Type == kwSELECT && tokens[i].Loc < offset {
			selectIdx = i
		}
	}
	if selectIdx < 0 {
		return false
	}
	for i := selectIdx + 1; i < stmtEnd; i++ {
		if tokens[i].Loc >= offset {
			break
		}
		if tokens[i].Type == kwFROM {
			return false
		}
	}
	for i := selectIdx + 1; i < stmtEnd; i++ {
		if tokens[i].Loc >= offset {
			return true
		}
		if tokens[i].Type == kwFROM {
			return true
		}
	}
	return false
}

func oracleCursorInExpressionClause(tokens []Token, offset int) bool {
	stmtStart, _ := oracleStatementTokenBounds(tokens, offset)
	for i := len(tokens) - 1; i >= stmtStart; i-- {
		if tokens[i].Loc >= offset {
			continue
		}
		switch tokens[i].Type {
		case kwWHERE, kwON, kwHAVING:
			return true
		case kwSTART, kwCONNECT:
			return true
		case kwFROM, kwJOIN, kwGROUP, kwORDER:
			return false
		}
	}
	return false
}

func oracleCursorInOrderingExpression(tokens []Token, offset int) bool {
	stmtStart, _ := oracleStatementTokenBounds(tokens, offset)
	before := tokensBeforeOffset(tokens[stmtStart:], offset)
	for i := len(before) - 1; i >= 0; i-- {
		switch before[i].Type {
		case kwGROUP, kwORDER:
			return i+1 < len(before) && before[i+1].Type == kwBY
		case kwWHERE, kwFROM, kwJOIN, kwHAVING, kwON, kwUNION, kwINTERSECT, kwMINUS, kwEXCEPT:
			return false
		}
	}
	return false
}

func oracleCursorInSelectInto(tokens []Token, offset int) bool {
	stmtStart, stmtEnd := oracleStatementTokenBounds(tokens, offset)
	seenSelect := false
	for i := stmtStart; i < stmtEnd; i++ {
		if tokens[i].Loc >= offset {
			break
		}
		switch tokens[i].Type {
		case kwSELECT:
			seenSelect = true
		case kwFROM:
			return false
		case kwINTO:
			return seenSelect
		}
	}
	return false
}

func oracleCursorInPLSQLDeclarationType(tokens []Token, offset int) bool {
	stmtStart, stmtEnd := oracleStatementTokenBounds(tokens, offset)
	if stmtStart >= stmtEnd || tokens[stmtStart].Type != kwDECLARE {
		return false
	}
	before := tokensBeforeOffset(tokens[stmtStart:stmtEnd], offset)
	for _, tok := range before {
		if tok.Type == kwBEGIN {
			return false
		}
	}
	prev := previousNonPunctuation(before)
	return isOracleCompletionIdent(prev)
}

func oracleCursorInTableRef(tokens []Token, offset int) bool {
	stmtStart, stmtEnd := oracleStatementTokenBounds(tokens, offset)
	depth := 0
	lastClause := 0
	for i := stmtStart; i < stmtEnd; i++ {
		if tokens[i].Loc >= offset {
			break
		}
		switch tokens[i].Type {
		case '(':
			depth++
			continue
		case ')':
			if depth > 0 {
				depth--
			}
			continue
		}
		if depth != 0 {
			continue
		}
		switch tokens[i].Type {
		case kwFROM, kwJOIN:
			lastClause = tokens[i].Type
		case kwWHERE, kwON, kwGROUP, kwHAVING, kwORDER, kwCONNECT, kwSTART,
			kwUNION, kwINTERSECT, kwMINUS, kwEXCEPT, kwOFFSET, kwFETCH:
			lastClause = tokens[i].Type
		}
	}
	return lastClause == kwFROM || lastClause == kwJOIN
}

func addOracleStructuralTokenCandidates(cs *CandidateSet, allTokens []Token, before []Token, offset int) {
	prev := previousNonPunctuation(before)
	switch prev.Type {
	case kwEXISTS:
		cs.addToken(kwSELECT)
	case kwBEGIN, kwTHEN, kwELSE:
		for _, tok := range []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwMERGE, kwNULL, kwBEGIN} {
			cs.addToken(tok)
		}
	}
	if oracleCursorAfterFromRelation(allTokens, offset) {
		for _, tok := range []int{kwWHERE, kwJOIN, kwGROUP, kwORDER, kwHAVING} {
			cs.addToken(tok)
		}
	}
}

func oracleCursorAfterFromRelation(tokens []Token, offset int) bool {
	stmtStart, stmtEnd := oracleStatementTokenBounds(tokens, offset)
	depth := 0
	lastFromOrJoin := -1
	lastBoundary := -1
	for i := stmtStart; i < stmtEnd; i++ {
		if tokens[i].Loc >= offset {
			break
		}
		switch tokens[i].Type {
		case '(':
			depth++
			continue
		case ')':
			if depth > 0 {
				depth--
			}
			continue
		}
		if depth != 0 {
			continue
		}
		switch tokens[i].Type {
		case kwFROM, kwJOIN:
			lastFromOrJoin = i
			lastBoundary = -1
		case kwWHERE, kwON, kwUSING, kwGROUP, kwHAVING, kwORDER, kwUNION, kwINTERSECT, kwMINUS, kwEXCEPT:
			lastBoundary = i
		}
	}
	if lastFromOrJoin < 0 || lastBoundary > lastFromOrJoin {
		return false
	}
	_, _, ok := parseOracleRangeReference(tokens, lastFromOrJoin+1, nil)
	return ok
}

func lastUnclosedParenBeforeOffset(tokens []Token, offset int) int {
	var stack []int
	for i, tok := range tokens {
		if tok.Loc >= offset {
			break
		}
		switch tok.Type {
		case '(':
			stack = append(stack, i)
		case ')':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if len(stack) == 0 {
		return -1
	}
	return stack[len(stack)-1]
}
