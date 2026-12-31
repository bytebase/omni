package parser

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// checkpoint stores parser cursor state for LL(k) backtracking.
type checkpoint struct {
	pos           int
	gtPending     int
	gtStart       int
	gtEnd         int
	parenDepth    int
	seen          seenCalls
	markers       markers
	queryDepth    int
	hasTransform  bool
	hasConditions bool
	hasEmptyPipe  bool
	hasPipe       bool
	limitLoc      ast.Loc
	limitAll      bool
	offsetLoc     ast.Loc
	tableRefCount int
	nameCount     int
	bodyCount     int
	cteScopeCount int
}

// Parser is a hand-written recursive-descent parser for Databricks / Spark SQL.
type caseScanEntry struct {
	start       int
	end         int
	lastWhenPos int
	ends        int
}

type openCaseRun struct {
	parenDepth int
	count      int
}

// seenCalls is what the calls read so far hold, outside a subquery, that a
// pipeline refuses.
type seenCalls struct {
	window   bool
	grouping bool     // grouping(x) or grouping_id(x)
	windows  []string // the windows that OVER names
}

// markers are the first tokens of the statement that are markers of each kind,
// counted from 1.
type markers struct{ positional, named int }

type scriptScope struct {
	label      string              // normalized label name (empty for unlabeled compound block)
	isLoop     bool                // true for WHILE/REPEAT/LOOP/FOR; false for BEGIN..END
	forVar     string              // normalized FOR cursor variable name, if any
	conditions map[string]struct{} // declared condition names in this compound block
	hasLocals  bool                // true once a variable is declared, and in FOR, whose row has names
}

type Parser struct {
	src                   string
	toks                  []Token
	pos                   int
	gtPending             int
	gtStart               int
	gtEnd                 int
	depth                 int
	parenDepth            int
	openCaseRuns          []openCaseRun
	caseScanCache         []caseScanEntry
	caseScanConfirmedOpen map[int]int
	matchingClose         []int
	lparenRunStart        int
	lparenRunEnd          int
	inCompound            bool
	inFromStatement       bool
	sawCalendarInterval   bool
	disallowColumnRefs    bool
	inWindowFrameBound    bool
	inHandler             bool // inside the BEGIN ... END block of a handler
	inCreate              bool // inside a CREATE statement
	inFunctionBody        bool
	seen                  seenCalls
	markers               markers
	scriptScopes          []scriptScope
	conditionalDepth      int // branches, loops and handlers of a script around the token
	queryDepth            int
	hasTransform          bool
	hasEmptyPipe          bool
	hasConditions         bool
	hasPipe               bool
	replaceOn             bool // the INSERT read last is a REPLACE ON
	sourceParen           int  // token that opens an INSERT's source, see findSourceParen
	keysClause            int  // KEYS after an AUTO CDC source, see findKeysClause
	flowInsert            flowInsert
	limitLoc              ast.Loc
	limitAll              bool
	offsetLoc             ast.Loc
	tableRefs             []TableRef
	names                 []NameRef
	// body holds the statements read so far of the compound statements around.
	body []*ParsedStmt
	// schemaEvolution says that the DML statement being read may add columns.
	schemaEvolution bool
	// insert is what the INSERT read last writes.
	insert    insertRows
	cteScopes []map[string]struct{}

	// inMultiInsertFrom is set while the FROM clause of a multi-insert query
	// (SqlBaseParser.g4:624, fromClause multiInsertQueryBody+) is parsed.
	inMultiInsertFrom bool

	// furthest is the error of the attempt that read most of the text. Parse
	// reports it: an alternative that gave up earlier says less about what is
	// wrong, and the workspace mostly names this token too.
	furthest *ParseError

	probe *probe // set while ExpectedAt tries a word, nil in Parse
}

// Parse parses a script of Databricks SQL: statements separated by semicolons
// and BEGIN ... END blocks. It accepts what a Databricks SQL warehouse's
// parser accepts (see testdata/README.md), with byte offsets relative to sql.
// Its error is at the token furthest into sql that any reading of it stopped at.
func Parse(sql string) (*ParseResult, error) {
	result, furthest, err := parse(sql)
	var parseErr *ParseError
	if errors.As(err, &parseErr) && furthest != nil && furthest.Position > parseErr.Position {
		return nil, furthest
	}
	return result, err
}

func parse(sql string) (*ParseResult, *ParseError, error) {
	toks, err := lex(sql)
	if err != nil {
		return nil, nil, err
	}
	p := &Parser{
		src:  sql,
		toks: toks,
	}
	if p.cur().Kind == tokEOF {
		return nil, p.furthest, p.errorf("empty SQL input")
	}
	var stmts []Statement
	for p.cur().Kind != tokEOF {
		stmt, err := p.parseTopLevelStatement()
		if err != nil {
			return nil, p.furthest, err
		}
		if m := p.markers; m.positional > 0 && m.named > 0 {
			return nil, p.furthest, p.errorAt(p.toks[max(m.positional, m.named)-1], "a statement cannot have both ? and named parameters")
		}
		p.markers = markers{}
		stmts = append(stmts, stmt)
		if p.cur().Kind == tokEOF {
			break
		}
		if !p.match(tokSemicolon) {
			return nil, p.furthest, p.errorf("unexpected trailing token %q", p.cur().Text)
		}
		// Spark's singleStatement permits SEMICOLON* whereas
		// singleCompoundStatement permits at most one trailing ';'.
		if ps, ok := stmt.(*ParsedStmt); !ok || ps.Kind != StmtCompound {
			for p.match(tokSemicolon) {
			}
		}
	}
	return &ParseResult{Statements: stmts, Names: p.names}, nil, nil
}

func (p *Parser) save() checkpoint {
	return checkpoint{
		pos:           p.pos,
		gtPending:     p.gtPending,
		gtStart:       p.gtStart,
		gtEnd:         p.gtEnd,
		parenDepth:    p.parenDepth,
		seen:          p.seen,
		markers:       p.markers,
		queryDepth:    p.queryDepth,
		hasTransform:  p.hasTransform,
		hasEmptyPipe:  p.hasEmptyPipe,
		hasConditions: p.hasConditions,
		hasPipe:       p.hasPipe,
		limitLoc:      p.limitLoc,
		limitAll:      p.limitAll,
		offsetLoc:     p.offsetLoc,
		tableRefCount: len(p.tableRefs),
		nameCount:     len(p.names),
		bodyCount:     len(p.body),
		cteScopeCount: len(p.cteScopes),
	}
}

func (p *Parser) restore(cp checkpoint) {
	p.pos = cp.pos
	p.gtPending = cp.gtPending
	p.gtStart = cp.gtStart
	p.gtEnd = cp.gtEnd
	p.parenDepth = cp.parenDepth
	p.seen = cp.seen
	p.markers = cp.markers
	p.queryDepth = cp.queryDepth
	p.hasTransform = cp.hasTransform
	p.hasEmptyPipe = cp.hasEmptyPipe
	p.hasConditions = cp.hasConditions
	p.hasPipe = cp.hasPipe
	p.limitLoc = cp.limitLoc
	p.limitAll = cp.limitAll
	p.offsetLoc = cp.offsetLoc
	if cp.tableRefCount < len(p.tableRefs) {
		p.tableRefs = p.tableRefs[:cp.tableRefCount]
	}
	p.names = p.names[:cp.nameCount]
	p.body = p.body[:cp.bodyCount]
	if cp.cteScopeCount < len(p.cteScopes) {
		p.cteScopes = p.cteScopes[:cp.cteScopeCount]
	}
}

func (p *Parser) resetQueryMeta() {
	p.hasTransform = false
	p.hasEmptyPipe = false
	p.hasConditions = false
	p.hasPipe = false
	p.limitLoc = ast.Loc{}
	p.limitAll = false
	p.offsetLoc = ast.Loc{}
	p.tableRefs = nil
	p.cteScopes = nil
}

func (p *Parser) takeTableRefs() []TableRef {
	if len(p.tableRefs) == 0 {
		return nil
	}
	refs := make([]TableRef, len(p.tableRefs))
	copy(refs, p.tableRefs)
	p.tableRefs = nil
	return refs
}

func (p *Parser) isCTEInScope(name string) bool {
	if len(p.cteScopes) == 0 {
		return false
	}
	norm := normalizeIdentName(name)
	for i := len(p.cteScopes) - 1; i >= 0; i-- {
		if _, ok := p.cteScopes[i][norm]; ok {
			return true
		}
	}
	return false
}

func (p *Parser) recordTableRef(parts []string, loc ast.Loc) {
	if len(parts) == 1 && p.isCTEInScope(parts[0]) {
		return
	}
	ref := TableRef{Parts: parts, Loc: loc}
	if len(parts) > 0 {
		p.tableRefs = append(p.tableRefs, ref)
	}
	p.names = append(p.names, NameRef{TableRef: ref})
}

// parseTableRef parses and records the name of a table or view a query reads.
func (p *Parser) parseTableRef() (*ast.Table, error) {
	start := p.pos
	_, parts, loc, _, err := p.parseIdentifierReferenceParts()
	if err != nil {
		return nil, err
	}
	if parts == nil {
		parts = p.literalName(start, p.pos)
	}
	p.recordTableRef(parts, loc)
	return &ast.Table{Loc: loc, Name: parts}, nil
}

// parseMergeSource parses and records the name of the table a MERGE reads, which
// can be a CTE of its WITH.
func (p *Parser) parseMergeSource() error {
	count := len(p.tableRefs)
	_, err := p.parseTableRef()
	p.tableRefs = p.tableRefs[:min(count, len(p.tableRefs))]
	return err
}

// recordRoutineRef records the name of a routine called, where it is written out.
func (p *Parser) recordRoutineRef(kind NameKind, parts []string, loc ast.Loc) {
	if len(parts) > 0 {
		p.names = append(p.names, NameRef{TableRef: TableRef{Parts: parts, Loc: loc}, Kind: kind})
	}
}

// recordRowsRef records the name of a function whose rows a query reads.
func (p *Parser) recordRowsRef(parts []string, loc ast.Loc) {
	p.names = append(p.names, NameRef{TableRef: TableRef{Parts: parts, Loc: loc}, Kind: NameFunction, Rows: true})
}

// recordWrapped records what TABLE(...) or STREAM(...) in FROM reads, its
// argument in the tokens from lo up to hi: a function's rows, whose name is
// recorded already among those from count on, or a table's.
func (p *Parser) recordWrapped(lo, hi, count int) {
	start := p.toks[lo].Start
	if p.toks[lo].Kind == kwTABLE && p.toks[lo+1].Kind == tokLParen {
		return // TABLE(name), which has recorded its own
	}
	for i, ref := range p.names[count:] {
		if ref.Loc.Start == start && ref.Kind == NameFunction {
			p.names[count+i].Rows = true
			return
		}
	}
	p.recordTableRef(p.literalName(lo, hi), ast.Loc{Start: start, End: p.toks[hi-1].End})
}

// literalName returns the parts of the name the tokens from lo up to hi write,
// where every IDENTIFIER clause in it holds string literals alone, and nil for
// anything else.
func (p *Parser) literalName(lo, hi int) []string {
	var parts []string
	for i := lo; i < hi; i++ {
		switch {
		case p.toks[i].Kind == kwIDENTIFIER && i+1 < hi && p.toks[i+1].Kind == tokLParen:
			var text strings.Builder
			i += 2
			for ; i < hi && (p.toks[i].Kind == tokString || p.toks[i].Kind == tokDoubleQuoted); i++ {
				text.WriteString(unquoteStringLit(p.toks[i].Text))
			}
			if i == hi || p.toks[i].Kind != tokRParen {
				return nil
			}
			toks, err := lex(text.String())
			if err != nil {
				return nil
			}
			inner := &Parser{src: text.String(), toks: toks}
			_, named, _, err := inner.parseMultipartIdentifierParts()
			if err != nil || inner.cur().Kind != tokEOF {
				return nil
			}
			parts = append(parts, named...)
		case p.toks[i].Kind.isIdentifier():
			parts = append(parts, unquoteIdentPart(p.toks[i].Text))
		default:
			return nil
		}
		if i++; i < hi && p.toks[i].Kind != tokDot {
			return nil
		}
	}
	return parts
}

// parseNamedTable parses and records the name of a table a statement is on.
func (p *Parser) parseNamedTable() (string, error) {
	start := p.pos
	raw, parts, loc, _, err := p.parseIdentifierReferenceParts()
	if err == nil {
		if parts == nil {
			parts = p.literalName(start, p.pos)
		}
		p.names = append(p.names, NameRef{TableRef: TableRef{Parts: parts, Loc: loc}})
	}
	return raw, err
}

// parsePath parses and records a path, a string of one or more literals.
func (p *Parser) parsePath() error {
	start := p.pos
	if err := p.parseStringLit(); err != nil {
		return err
	}
	ref := NameRef{TableRef: TableRef{Loc: ast.Loc{Start: p.toks[start].Start, End: p.prevEnd()}}, Kind: NamePath}
	var path strings.Builder
	for _, tok := range p.toks[start:p.pos] {
		if tok.Kind != tokString && tok.Kind != tokDoubleQuoted {
			p.names = append(p.names, ref)
			return nil
		}
		path.WriteString(unquoteStringLit(tok.Text))
	}
	ref.Parts = []string{path.String()}
	p.names = append(p.names, ref)
	return nil
}

// condition notes that the tokens from start on are of a clause that keeps some
// rows and drops others, unless they are constants alone.
func (p *Parser) condition(start int) {
	for i, tok := range p.toks[start:p.pos] {
		switch tok.Kind {
		case tokAsterisk:
			// (*) and (a, *) are the columns, where 2 * 3 is a product.
			p.hasConditions = p.hasConditions || i > 0 && (p.toks[start+i-1].Kind == tokLParen || p.toks[start+i-1].Kind == tokComma)
		case kwNULL, kwTRUE, kwFALSE, kwAND, kwOR, kwNOT, kwIS, kwIN, kwBETWEEN, kwLIKE:
		default:
			p.hasConditions = p.hasConditions || tok.Kind.isIdentifier() || tok.Kind == tokIdent
		}
	}
}

func (p *Parser) cur() Token {
	if p.gtPending > 0 {
		return Token{Kind: tokGT, Text: ">", Start: p.gtStart, End: p.gtEnd}
	}
	if p.pos >= len(p.toks) {
		return p.toks[len(p.toks)-1]
	}
	return p.toks[p.pos]
}

func (p *Parser) peek(offset int) Token {
	if offset == 0 {
		return p.cur()
	}
	if p.gtPending > 0 {
		if offset < p.gtPending {
			return Token{Kind: tokGT, Text: ">", Start: p.gtStart, End: p.gtEnd}
		}
		offset -= p.gtPending
	}
	idx := p.pos + offset
	if idx < 0 {
		idx = 0
	}
	if idx >= len(p.toks) {
		return p.toks[len(p.toks)-1]
	}
	return p.toks[idx]
}

func (p *Parser) ensureMatchingClose() {
	if p.matchingClose != nil {
		return
	}
	mc := make([]int, len(p.toks))
	var stack []int
	for i, tok := range p.toks {
		switch tok.Kind {
		case tokLParen, tokLBracket:
			stack = append(stack, i)
		case tokRParen, tokRBracket:
			if len(stack) > 0 {
				openIdx := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				mc[openIdx] = i
			}
		case tokSemicolon:
			stack = stack[:0]
		}
	}
	p.matchingClose = mc
}

// matchingCloseOffset returns the peek offset of the ')' or ']' matching the
// '(' or '[' at openOffset (relative to p.cur()), or -1 if unmatched before
// ';' or EOF.
func (p *Parser) matchingCloseOffset(openOffset int) int {
	if p.gtPending > 0 {
		depth := 0
		for i := openOffset; ; i++ {
			k := p.peek(i).Kind
			if k == tokEOF || k == tokSemicolon {
				return -1
			}
			if k == tokLParen || k == tokLBracket {
				depth++
			} else if k == tokRParen || k == tokRBracket {
				depth--
				if depth == 0 {
					return i
				}
			}
		}
	}
	p.ensureMatchingClose()
	idx := p.pos + openOffset
	if idx < 0 || idx >= len(p.matchingClose) {
		return -1
	}
	closeIdx := p.matchingClose[idx]
	if closeIdx <= idx {
		return -1
	}
	return closeIdx - p.pos
}

// skipLParensOffset returns the first peek offset >= startOffset whose token is
// not '(', caching consecutive '(' runs so deeply nested parenthesized
// expressions do not rescan leading parens quadratically.
func (p *Parser) skipLParensOffset(startOffset int) int {
	if p.gtPending == 0 {
		abs := p.pos + startOffset
		if abs >= p.lparenRunStart && abs < p.lparenRunEnd {
			return p.lparenRunEnd - p.pos
		}
	}
	i := startOffset
	for p.peek(i).Kind == tokLParen {
		i++
	}
	if p.gtPending == 0 && i > startOffset {
		p.lparenRunStart = p.pos + startOffset
		p.lparenRunEnd = p.pos + i
	}
	return i
}

func (p *Parser) prevEnd() int {
	if p.gtPending > 0 {
		return p.gtEnd
	}
	if p.pos > 0 && p.pos-1 < len(p.toks) {
		return p.toks[p.pos-1].End
	}
	return 0
}

func (p *Parser) advance() Token {
	p.take(takenAsKeyword)
	return p.consume()
}

// advanceName is advance where the current token is read as a name, whatever
// keyword it spells.
func (p *Parser) advanceName() Token {
	p.take(takenAsName)
	return p.consume()
}

func (p *Parser) consume() Token {
	if p.gtPending > 0 {
		p.gtPending--
		return Token{Kind: tokGT, Text: ">", Start: p.gtStart, End: p.gtEnd}
	}
	tok := p.cur()
	if p.pos < len(p.toks)-1 {
		p.pos++
		if tok.Kind == tokLParen || tok.Kind == tokLBracket {
			p.parenDepth++
		} else if tok.Kind == tokRParen || tok.Kind == tokRBracket {
			p.parenDepth--
		}
	}
	return tok
}

func (p *Parser) match(kinds ...TokenKind) bool {
	k := p.cur().Kind
	for _, want := range kinds {
		if k == want {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) expect(kind TokenKind) (Token, error) {
	if p.cur().Kind == kind {
		return p.advance(), nil
	}
	return Token{}, p.errorf("unexpected token %q", p.cur().Text)
}

// expectGT consumes a '>' closing angle bracket in complex data types, splitting
// '>>' or '>>>' tokens cleanly when nested types like ARRAY<ARRAY<INT>> occur.
func (p *Parser) expectGT() error {
	if p.gtPending > 0 {
		p.gtPending--
		return nil
	}
	tok := p.cur()
	switch tok.Kind {
	case tokGT:
		p.advance()
		return nil
	case tokShiftRight:
		p.advance()
		p.gtPending = 1
		p.gtStart = tok.Start + 1
		p.gtEnd = tok.End
		return nil
	case tokShiftRightU:
		p.advance()
		p.gtPending = 2
		p.gtStart = tok.Start + 1
		p.gtEnd = tok.End
		return nil
	default:
		return p.errorf("expected '>', got %q", tok.Text)
	}
}

// errorf is a ParseError at the current token.
func (p *Parser) errorf(format string, args ...any) error {
	return p.errorAt(p.cur(), format, args...)
}

// errorAt is a ParseError at tok.
func (p *Parser) errorAt(tok Token, format string, args ...any) error {
	err := newParseError(tok, format, args...)
	p.stoppedBy(err)
	return err
}

// stoppedBy keeps the error of an attempt as p.furthest unless one before read
// further. A caller that gives an attempt up without an error states it here.
func (p *Parser) stoppedBy(err *ParseError) {
	if p.furthest == nil || err.Position >= p.furthest.Position {
		p.furthest = err
	}
}

// newParseError is a ParseError at tok. A message quotes that token's text, so
// where the input has ended it says so instead of quoting nothing.
func newParseError(tok Token, format string, args ...any) *ParseError {
	if tok.Kind == tokEOF {
		for i, arg := range args {
			if arg == "" {
				args[i] = endOfInput{}
			}
		}
	}
	return &ParseError{
		Message:  strings.Replace(fmt.Sprintf(format, args...), "token end of input", "end of input", 1),
		Position: tok.Start,
	}
}

// endOfInput stands in a message for the text of the token after the last one.
type endOfInput struct{}

// Format writes the words whatever the verb, %q too.
func (endOfInput) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte("end of input")) }

// parseTopLevelStatement parses one top-level singleStatement or
// singleCompoundStatement without consuming its trailing semicolon(s).
func (p *Parser) parseTopLevelStatement() (Statement, error) {
	if p.cur().Kind == kwBEGIN && !p.atTransaction() {
		return p.parseSingleCompoundStatement()
	}
	return p.parseStatementOrSetReset()
}

// parseSingleCompoundStatement implements:
//
//	singleCompoundStatement
//	    : BEGIN (NOT? ATOMIC)? compoundBody? END SEMICOLON? EOF
//	    ;
func (p *Parser) parseSingleCompoundStatement() (Statement, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	start := p.cur().Start
	outer := len(p.body)
	if _, err := p.expect(kwBEGIN); err != nil {
		return nil, err
	}
	p.matchAtomic()
	prevCompound := p.inCompound
	p.inCompound = true
	p.scriptScopes = append(p.scriptScopes, scriptScope{conditions: make(map[string]struct{})})
	defer func() {
		p.inCompound = prevCompound
		p.scriptScopes = p.scriptScopes[:len(p.scriptScopes)-1]
	}()
	if p.cur().Kind != kwEND || p.peek(1).Kind == tokColon {
		if err := p.parseCompoundBody(true); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(kwEND); err != nil {
		return nil, err
	}
	end := p.prevEnd()
	body := slices.Clone(p.body[outer:])
	p.body = p.body[:outer]
	return &ParsedStmt{Kind: StmtCompound, Loc: ast.Loc{Start: start, End: end}, Body: body}, nil
}

// parseBodyStatement parses a statement of a compound statement and adds it to
// the body. What a procedure it creates holds is that procedure's.
func (p *Parser) parseBodyStatement() error {
	outer := len(p.body)
	stmt, err := p.parseStatement()
	if err != nil {
		return err
	}
	node := stmt.(*ParsedStmt)
	node.Conditional = p.conditionalDepth > 0
	node.SeesLocals = slices.ContainsFunc(p.scriptScopes, func(scope scriptScope) bool { return scope.hasLocals })
	p.body = append(p.body[:outer], node)
	return nil
}

// parseBeginEndCompoundBlock implements:
//
//	beginEndCompoundBlock
//	    : beginLabel? BEGIN (NOT? ATOMIC)? compoundBody? END endLabel?
//	    ;
func (p *Parser) parseBeginEndCompoundBlock() error {
	if err := p.enterNesting(); err != nil {
		return err
	}
	defer p.leaveNesting()
	beginLabel, err := p.parseOptionalBeginLabel()
	if err != nil {
		return err
	}
	if _, err := p.expect(kwBEGIN); err != nil {
		return err
	}
	p.matchAtomic()
	prevCompound := p.inCompound
	p.inCompound = true
	p.scriptScopes = append(p.scriptScopes, scriptScope{
		label:      beginLabel,
		isLoop:     false,
		conditions: make(map[string]struct{}),
	})
	defer func() {
		p.inCompound = prevCompound
		p.scriptScopes = p.scriptScopes[:len(p.scriptScopes)-1]
	}()
	if p.cur().Kind != kwEND || p.peek(1).Kind == tokColon {
		if err := p.parseCompoundBody(true); err != nil {
			return err
		}
	}
	if _, err := p.expect(kwEND); err != nil {
		return err
	}
	return p.parseOptionalEndLabel(beginLabel)
}

func (p *Parser) hasActiveLabelOrForVar(norm string) bool {
	for _, sc := range p.scriptScopes {
		if sc.label == norm || sc.forVar == norm {
			return true
		}
	}
	return false
}

func (p *Parser) findActiveLabel(norm string) (found bool, isLoop bool) {
	for i := len(p.scriptScopes) - 1; i >= 0; i-- {
		if p.scriptScopes[i].label == norm {
			return true, p.scriptScopes[i].isLoop
		}
	}
	return false, false
}

func (p *Parser) hasConditionInScope(norm string) bool {
	for i := len(p.scriptScopes) - 1; i >= 0; i-- {
		if _, ok := p.scriptScopes[i].conditions[norm]; ok {
			return true
		}
	}
	return false
}

func (p *Parser) hasBeginLabelAhead() bool {
	cp := p.save()
	defer p.restore(cp)
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return false
	}
	return p.cur().Kind == tokColon
}

func (p *Parser) parseOptionalBeginLabel() (string, error) {
	cp := p.save()
	name, err := p.parseMultipartIdentifier()
	if err != nil {
		p.restore(cp)
		return "", nil
	}
	if p.cur().Kind != tokColon {
		p.restore(cp)
		return "", nil
	}
	p.advance()
	if isQualifiedIdent(name) {
		return "", p.errorf("qualified label name %q is not allowed", name)
	}
	norm := normalizeIdentName(name)
	if p.hasActiveLabelOrForVar(norm) {
		return "", p.errorf("label %q already exists in enclosing scope", name)
	}
	return norm, nil
}

func (p *Parser) parseOptionalEndLabel(beginLabel string) error {
	if p.cur().Kind == tokSemicolon || p.cur().Kind == tokEOF || !p.cur().Kind.isIdentifier() {
		return nil
	}
	name, err := p.parseMultipartIdentifier()
	if err != nil {
		return err
	}
	if isQualifiedIdent(name) {
		return p.errorf("qualified end label %q is not allowed", name)
	}
	if beginLabel == "" {
		return p.errorf("end label %q cannot exist without begin label", name)
	}
	if normalizeIdentName(name) != beginLabel {
		return p.errorf("end label %q does not match begin label %q", name, beginLabel)
	}
	return nil
}

func (p *Parser) tryParseBeginLabel() bool {
	cp := p.save()
	if _, err := p.parseMultipartIdentifier(); err != nil {
		p.restore(cp)
		return false
	}
	if p.cur().Kind == tokColon {
		p.advance()
		return true
	}
	p.restore(cp)
	return false
}

// parseCompoundBody implements:
//
//	compoundBody : (compoundStatements+=compoundStatement SEMICOLON)+ ;
//
// When allowDecls is true (direct body of BEGIN ... END), the declarations come
// first, in the order of the phase constants. When it is false (body of
// IF/CASE/WHILE/REPEAT/LOOP/FOR), DECLARE statements are rejected.
func (p *Parser) parseCompoundBody(allowDecls bool) error {
	if !allowDecls {
		p.conditionalDepth++
		defer func() { p.conditionalDepth-- }()
	}
	count := 0
	phase := phaseVariables
	for {
		if p.isCompoundBodyEnd() {
			break
		}
		stmtPhase, err := p.parseCompoundStatement(allowDecls, phase)
		if err != nil {
			return err
		}
		if stmtPhase > phase {
			phase = stmtPhase
		}
		if _, err := p.expect(tokSemicolon); err != nil {
			return err
		}
		count++
	}
	if count == 0 {
		return p.errorf("expected statement in compound body")
	}
	return nil
}

func (p *Parser) isCompoundBodyEnd() bool {
	// A compound-body terminator keyword followed by ':' is a beginLabel
	// (e.g. `BEGIN ELSE: BEGIN END ELSE; END`), not the end of the body.
	switch p.cur().Kind {
	case kwEND, kwELSE, kwELSEIF, kwUNTIL, kwWHEN:
		return p.peek(1).Kind != tokColon
	case tokEOF:
		return true
	}
	return false
}

func (p *Parser) parseCompoundStatement(allowDecls bool, phase int) (int, error) {
	if err := p.enterNesting(); err != nil {
		return phaseStatements, err
	}
	defer p.leaveNesting()

	// Try labeled compound statements first: beginLabel followed by BEGIN/WHILE/REPEAT/LOOP/FOR.
	cpLabel := p.save()
	if p.tryParseBeginLabel() {
		k := p.cur().Kind
		p.restore(cpLabel)
		switch k {
		case kwBEGIN:
			return phaseStatements, p.parseBeginEndCompoundBlock()
		case kwWHILE:
			return phaseStatements, p.parseWhileStatement()
		case kwREPEAT:
			return phaseStatements, p.parseRepeatStatement()
		case kwLOOP:
			return phaseStatements, p.parseLoopStatement()
		case kwFOR:
			return phaseStatements, p.parseForStatement()
		}
	}

	switch p.cur().Kind {
	case kwBEGIN:
		return phaseStatements, p.parseBeginEndCompoundBlock()
	case kwIF:
		return phaseStatements, p.parseIfElseStatement()
	case kwCASE:
		return phaseStatements, p.parseCaseStatement()
	case kwWHILE:
		return phaseStatements, p.parseWhileStatement()
	case kwREPEAT:
		return phaseStatements, p.parseRepeatStatement()
	case kwLEAVE:
		p.advance()
		name, err := p.parseMultipartIdentifier()
		if err != nil {
			return phaseStatements, err
		}
		if isQualifiedIdent(name) {
			return phaseStatements, p.errorf("qualified label %q is not allowed in LEAVE", name)
		}
		if found, _ := p.findActiveLabel(normalizeIdentName(name)); !found {
			return phaseStatements, p.errorf("label %q does not belong to any surrounding block", name)
		}
		return phaseStatements, nil
	case kwITERATE:
		p.advance()
		name, err := p.parseMultipartIdentifier()
		if err != nil {
			return phaseStatements, err
		}
		if isQualifiedIdent(name) {
			return phaseStatements, p.errorf("qualified label %q is not allowed in ITERATE", name)
		}
		found, isLoop := p.findActiveLabel(normalizeIdentName(name))
		if !found {
			return phaseStatements, p.errorf("label %q does not belong to any surrounding block", name)
		}
		if !isLoop {
			return phaseStatements, p.errorf("ITERATE cannot reference compound block label %q", name)
		}
		return phaseStatements, nil
	case kwLOOP:
		return phaseStatements, p.parseLoopStatement()
	case kwFOR:
		return phaseStatements, p.parseForStatement()
	case kwDECLARE:
		if !allowDecls {
			return phaseVariables, p.errorf("DECLARE is only allowed at the beginning of a BEGIN ... END compound block")
		}
		// Distinguish DECLARE CONDITION, DECLARE HANDLER, and DECLARE variable.
		if p.isDeclareHandlerAhead() {
			if phase > phaseHandlers {
				return phase, p.errorf("DECLARE HANDLER must appear before executable statements")
			}
			return phaseHandlers, p.parseDeclareHandlerStatement()
		}
		if p.isDeclareCursorAhead() {
			if phase > phaseCursors {
				return phase, p.errorf("DECLARE CURSOR must appear before handlers and executable statements")
			}
			return phaseCursors, p.parseDeclareCursor()
		}
		if p.isDeclareConditionAhead() {
			if phase > phaseVariables {
				return phaseVariables, p.errorf("DECLARE CONDITION must appear at the beginning of a compound block")
			}
			return phaseVariables, p.parseDeclareConditionStatement()
		}
		if phase > phaseVariables {
			return phaseVariables, p.errorf("DECLARE variable must appear at the beginning of a compound block")
		}
		p.scriptScopes[len(p.scriptScopes)-1].hasLocals = true
		_, err := p.parseCreateVariable()
		return phaseVariables, err
	case kwSET:
		cp := p.save()
		if err := p.parseSetStatementInsideSqlScript(); err == nil && p.cur().Kind == tokSemicolon {
			return phaseStatements, nil
		}
		p.restore(cp)
	}
	if ok, err := p.parseScriptOnlyStatement(); ok {
		return phaseStatements, err
	}
	if p.atTransaction() {
		return phaseStatements, p.errorf("%s is not allowed in a script", p.cur().Text)
	}

	return phaseStatements, p.parseBodyStatement()
}

func (p *Parser) isDeclareHandlerAhead() bool {
	k := p.peek(1).Kind
	return (k == kwCONTINUE || k == kwEXIT) && p.peek(2).Kind == kwHANDLER
}

func (p *Parser) isDeclareConditionAhead() bool {
	cp := p.save()
	defer p.restore(cp)
	if !p.match(kwDECLARE) {
		return false
	}
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return false
	}
	return p.cur().Kind == kwCONDITION
}

func (p *Parser) parseSetStatementInsideSqlScript() error {
	if _, err := p.expect(kwSET); err != nil {
		return err
	}
	if p.cur().Kind == tokLParen {
		p.advance()
		if _, err := p.parseMultipartIdentifierList(); err != nil {
			return err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
		if _, err := p.expect(tokEq); err != nil {
			return err
		}
		if _, err := p.expect(tokLParen); err != nil {
			return err
		}
		if _, err := p.parseQuery(); err != nil {
			return err
		}
		_, err := p.expect(tokRParen)
		return err
	}
	return p.parseAssignmentList()
}

func (p *Parser) parseDeclareConditionStatement() error {
	if _, err := p.expect(kwDECLARE); err != nil {
		return err
	}
	name, err := p.parseMultipartIdentifier()
	if err != nil {
		return err
	}
	if !isValidSparkConditionName(name) {
		return p.errorf("invalid condition name %q; must match [A-Za-z0-9_]+", name)
	}
	if _, err := p.expect(kwCONDITION); err != nil {
		return err
	}
	if p.match(kwFOR) {
		if _, err := p.expect(kwSQLSTATE); err != nil {
			return err
		}
		p.match(kwVALUE)
		if !p.isStringLit() {
			return p.errorf("expected SQLSTATE string literal, got %q", p.cur().Text)
		}
		tok := p.advance()
		if !validateSQLState(unquoteStringLit(tok.Text)) {
			return p.errorf("invalid SQLSTATE value %s", tok.Text)
		}
	}
	norm := normalizeIdentName(name)
	if len(p.scriptScopes) > 0 {
		if p.hasConditionInScope(norm) {
			return p.errorf("duplicate condition %q in scope", name)
		}
		p.scriptScopes[len(p.scriptScopes)-1].conditions[norm] = struct{}{}
	}
	return nil
}

func (p *Parser) parseDeclareHandlerStatement() error {
	if _, err := p.expect(kwDECLARE); err != nil {
		return err
	}
	if !p.match(kwCONTINUE, kwEXIT) {
		return p.errorf("expected CONTINUE or EXIT, got %q", p.cur().Text)
	}
	if _, err := p.expect(kwHANDLER); err != nil {
		return err
	}
	if _, err := p.expect(kwFOR); err != nil {
		return err
	}
	// conditionValues: Spark forbids mixing general conditions (SQLEXCEPTION / NOT FOUND)
	// with specific conditions (named condition / SQLSTATE) and forbids duplicate entries.
	var seenSQLException, seenNotFound, hasGeneral, hasSpecific bool
	seenStates := make(map[string]struct{})
	seenConds := make(map[string]struct{})
	for {
		switch {
		case p.cur().Kind == kwSQLSTATE:
			cp := p.save()
			p.advance()
			p.match(kwVALUE)
			if p.isStringLit() {
				tok := p.advance()
				val := unquoteStringLit(tok.Text)
				if !validateSQLState(val) {
					return p.errorf("invalid SQLSTATE value %s", tok.Text)
				}
				if _, dup := seenStates[val]; dup {
					return p.errorf("duplicate SQLSTATE %s in handler declaration", tok.Text)
				}
				seenStates[val] = struct{}{}
				hasSpecific = true
			} else {
				p.restore(cp)
				name, err := p.parseMultipartIdentifier()
				if err != nil {
					return err
				}
				norm := normalizeIdentName(name)
				if !p.hasConditionInScope(norm) && !isBuiltinSparkErrorCondition(name) {
					return p.errorf("condition %q is not declared", name)
				}
				if _, dup := seenConds[norm]; dup {
					return p.errorf("duplicate condition %q in handler declaration", name)
				}
				seenConds[norm] = struct{}{}
				hasSpecific = true
			}
		case p.match(kwSQLEXCEPTION):
			if seenSQLException {
				return p.errorf("duplicate SQLEXCEPTION in handler declaration")
			}
			seenSQLException = true
			hasGeneral = true
		case p.cur().Kind == kwNOT && p.peek(1).Kind == kwFOUND:
			p.advance()
			p.advance()
			if seenNotFound {
				return p.errorf("duplicate NOT FOUND in handler declaration")
			}
			seenNotFound = true
			hasGeneral = true
		default:
			name, err := p.parseMultipartIdentifier()
			if err != nil {
				return err
			}
			norm := normalizeIdentName(name)
			if !p.hasConditionInScope(norm) && !isBuiltinSparkErrorCondition(name) {
				return p.errorf("condition %q is not declared", name)
			}
			if _, dup := seenConds[norm]; dup {
				return p.errorf("duplicate condition %q in handler declaration", name)
			}
			seenConds[norm] = struct{}{}
			hasSpecific = true
		}
		if hasGeneral && hasSpecific {
			return p.errorf("cannot mix SQLEXCEPTION/NOT FOUND with specific conditions or SQLSTATE in handler declaration")
		}
		if !p.match(tokComma) {
			break
		}
	}
	p.conditionalDepth++
	defer func() { p.conditionalDepth-- }()
	// Handler action: beginEndCompoundBlock | statement | setStatementInsideSqlScript
	cp := p.save()
	if p.cur().Kind == kwBEGIN || p.hasBeginLabelAhead() {
		prev := p.inHandler
		p.inHandler = true
		err := p.parseBeginEndCompoundBlock()
		p.inHandler = prev
		if err == nil && p.cur().Kind == tokSemicolon {
			return nil
		}
		p.restore(cp)
	}
	if p.cur().Kind == kwSET {
		if err := p.parseSetStatementInsideSqlScript(); err == nil && p.cur().Kind == tokSemicolon {
			return nil
		}
		p.restore(cp)
	}
	return p.parseBodyStatement()
}

func (p *Parser) parseWhileStatement() error {
	beginLabel, err := p.parseOptionalBeginLabel()
	if err != nil {
		return err
	}
	if _, err := p.expect(kwWHILE); err != nil {
		return err
	}
	if _, err := p.parseBooleanExpression(); err != nil {
		return err
	}
	if _, err := p.expect(kwDO); err != nil {
		return err
	}
	p.scriptScopes = append(p.scriptScopes, scriptScope{label: beginLabel, isLoop: true})
	defer func() { p.scriptScopes = p.scriptScopes[:len(p.scriptScopes)-1] }()
	if err := p.parseCompoundBody(false); err != nil {
		return err
	}
	if _, err := p.expect(kwEND); err != nil {
		return err
	}
	if _, err := p.expect(kwWHILE); err != nil {
		return err
	}
	return p.parseOptionalEndLabel(beginLabel)
}

func (p *Parser) parseIfElseStatement() error {
	if _, err := p.expect(kwIF); err != nil {
		return err
	}
	if _, err := p.parseBooleanExpression(); err != nil {
		return err
	}
	if _, err := p.expect(kwTHEN); err != nil {
		return err
	}
	if err := p.parseCompoundBody(false); err != nil {
		return err
	}
	for p.match(kwELSEIF) {
		if _, err := p.parseBooleanExpression(); err != nil {
			return err
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return err
		}
		if err := p.parseCompoundBody(false); err != nil {
			return err
		}
	}
	if p.match(kwELSE) {
		if err := p.parseCompoundBody(false); err != nil {
			return err
		}
	}
	if _, err := p.expect(kwEND); err != nil {
		return err
	}
	_, err := p.expect(kwIF)
	return err
}

func (p *Parser) parseRepeatStatement() error {
	beginLabel, err := p.parseOptionalBeginLabel()
	if err != nil {
		return err
	}
	if _, err := p.expect(kwREPEAT); err != nil {
		return err
	}
	p.scriptScopes = append(p.scriptScopes, scriptScope{label: beginLabel, isLoop: true})
	defer func() { p.scriptScopes = p.scriptScopes[:len(p.scriptScopes)-1] }()
	if err := p.parseCompoundBody(false); err != nil {
		return err
	}
	if _, err := p.expect(kwUNTIL); err != nil {
		return err
	}
	if _, err := p.parseBooleanExpression(); err != nil {
		return err
	}
	if _, err := p.expect(kwEND); err != nil {
		return err
	}
	if _, err := p.expect(kwREPEAT); err != nil {
		return err
	}
	return p.parseOptionalEndLabel(beginLabel)
}

func (p *Parser) parseCaseStatement() error {
	if _, err := p.expect(kwCASE); err != nil {
		return err
	}
	if p.cur().Kind != kwWHEN {
		if _, err := p.parseExpression(); err != nil {
			return err
		}
	}
	whenCount := 0
	for p.match(kwWHEN) {
		if _, err := p.parseExpression(); err != nil {
			return err
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return err
		}
		if err := p.parseCompoundBody(false); err != nil {
			return err
		}
		whenCount++
	}
	if whenCount == 0 {
		return p.errorf("expected WHEN in CASE statement")
	}
	if p.match(kwELSE) {
		if err := p.parseCompoundBody(false); err != nil {
			return err
		}
	}
	if _, err := p.expect(kwEND); err != nil {
		return err
	}
	_, err := p.expect(kwCASE)
	return err
}

func (p *Parser) parseLoopStatement() error {
	beginLabel, err := p.parseOptionalBeginLabel()
	if err != nil {
		return err
	}
	if _, err := p.expect(kwLOOP); err != nil {
		return err
	}
	p.scriptScopes = append(p.scriptScopes, scriptScope{label: beginLabel, isLoop: true})
	defer func() { p.scriptScopes = p.scriptScopes[:len(p.scriptScopes)-1] }()
	if err := p.parseCompoundBody(false); err != nil {
		return err
	}
	if _, err := p.expect(kwEND); err != nil {
		return err
	}
	if _, err := p.expect(kwLOOP); err != nil {
		return err
	}
	return p.parseOptionalEndLabel(beginLabel)
}

func (p *Parser) parseForStatement() error {
	beginLabel, err := p.parseOptionalBeginLabel()
	if err != nil {
		return err
	}
	if _, err := p.expect(kwFOR); err != nil {
		return err
	}
	// Optional (multipartIdentifier AS)? before query.
	forVar := ""
	cp := p.save()
	if name, err := p.parseMultipartIdentifier(); err == nil && p.match(kwAS) {
		if !isQualifiedIdent(name) {
			norm := normalizeIdentName(name)
			if norm == beginLabel || p.hasActiveLabelOrForVar(norm) {
				return p.errorf("FOR variable %q already exists in scope", name)
			}
			forVar = norm
		}
	} else {
		p.restore(cp)
	}
	if _, err := p.parseQuery(); err != nil {
		return err
	}
	if _, err := p.expect(kwDO); err != nil {
		return err
	}
	p.scriptScopes = append(p.scriptScopes, scriptScope{label: beginLabel, isLoop: true, forVar: forVar, hasLocals: true})
	defer func() { p.scriptScopes = p.scriptScopes[:len(p.scriptScopes)-1] }()
	if err := p.parseCompoundBody(false); err != nil {
		return err
	}
	if _, err := p.expect(kwEND); err != nil {
		return err
	}
	if _, err := p.expect(kwFOR); err != nil {
		return err
	}
	return p.parseOptionalEndLabel(beginLabel)
}

func (p *Parser) parseStatementOrSetReset() (Statement, error) {
	if p.cur().Kind == kwSET {
		if p.atWords("SET", "TAG", "ON") {
			return p.parseSetTag()
		}
		if p.peek(1).Kind == kwCATALOG && !p.isStatementEndAt(2) {
			return p.parseSetCatalog()
		}
		return p.parseSetResetStatement()
	}
	if p.cur().Kind == kwRESET {
		return p.parseSetResetStatement()
	}
	return p.parseStatement()
}

func (p *Parser) isStatementEnd() bool {
	if p.cur().Kind == tokEOF || p.cur().Kind == tokSemicolon {
		return true
	}
	// The attempt that got here fails if the caller needed the end.
	if tok := p.cur(); p.furthest == nil || tok.Start > p.furthest.Position {
		p.furthest = newParseError(tok, "unexpected trailing token %q", tok.Text)
	}
	return false
}

func (p *Parser) parseStatement() (Statement, error) {
	if err := p.enterNesting(); err != nil {
		return nil, err
	}
	defer p.leaveNesting()
	p.schemaEvolution = false
	p.inCreate = p.cur().Kind == kwCREATE

	switch p.cur().Kind {
	case kwSELECT, kwVALUES, kwTABLE, tokLParen, kwMAP, kwREDUCE:
		p.resetQueryMeta()
		return p.parseQueryStmt()

	case kwFROM:
		// Could be multiInsertQuery (fromClause multiInsertQueryBody+) or query (fromStatement).
		cp := p.save()
		if stmt, err := p.parseMultiInsertQuery(); err == nil && p.isStatementEnd() {
			return stmt, nil
		}
		p.restore(cp)
		p.resetQueryMeta()
		return p.parseQueryStmt()

	case kwWITH:
		// Could be ctes + dmlStatementNoWith OR query (ctes + queryTerm + queryOrganization).
		cp := p.save()
		if stmt, err := p.parseDMLWithCTEs(); err == nil && p.isStatementEnd() {
			return stmt, nil
		}
		p.restore(cp)
		p.resetQueryMeta()
		return p.parseQueryStmt()

	case kwINSERT, kwUPDATE, kwDELETE, kwMERGE:
		return p.parseDMLStatementNoWith()

	case kwEXECUTE:
		return p.parseExecuteImmediate()

	case kwUSE:
		return p.parseUse()

	case kwSET:
		if p.peek(1).Kind == kwCATALOG && !p.isStatementEndAt(2) {
			return p.parseSetCatalog()
		}
		return nil, p.errorf("unexpected SET")

	case kwCREATE:
		return p.parseCreateStatement()

	case kwREPLACE:
		return p.parseReplaceTable()

	case kwALTER:
		return p.parseAlterStatement()

	case kwDROP:
		return p.parseDropStatement()

	case kwANALYZE:
		return p.parseAnalyze()

	case kwDECLARE:
		if p.isDeclareCursorAhead() {
			return p.parseCursorStatement()
		}
		return p.parseCreateVariable()

	case kwFETCH:
		return p.parseCursorStatement()

	case kwEXPLAIN:
		return p.parseExplain()

	case kwSHOW:
		return p.parseShow()

	case kwDESC, kwDESCRIBE:
		return p.parseDescribe()

	case kwCOMMENT:
		return p.parseCommentOn()

	case kwREFRESH:
		return p.parseRefresh()

	case kwCACHE:
		if p.peek(1).Kind == kwSELECT {
			return p.parseCacheSelect()
		}
		return p.parseCacheTable()

	case kwUNCACHE:
		return p.parseUncacheTable()

	case kwCLEAR:
		return p.parseClearCache()

	case kwLOAD:
		return p.parseLoadData()

	case kwTRUNCATE:
		return p.parseTruncateTable()

	case kwMSCK, kwREPAIR:
		return p.parseRepairTable()

	case kwLIST:
		if p.peek(1).Kind == tokString || p.peek(1).Kind == tokDoubleQuoted || p.atParameterMarker(1) {
			return p.parseFileCommand()
		}
		return p.parseManageResource()

	case kwADD:
		return p.parseManageResource()

	case kwUNSET:
		return p.parseSetTag()

	case kwSYNC:
		return p.parseSync()

	case kwBEGIN, kwCOMMIT, kwROLLBACK:
		if p.atTransaction() {
			return p.parseTransaction(), nil
		}

	case kwCALL:
		return p.parseCall()

	case kwGRANT, kwREVOKE:
		return p.parseGrantRevoke()

	case tokIdent:
		// The statements whose first word Spark's lexer has no token for.
		switch strings.ToUpper(p.cur().Text) {
		case "APPLY":
			return p.parseApplyChanges()
		case "CONVERT":
			return p.parseConvert()
		case "COPY":
			return p.parseCopyInto()
		case "DENY":
			return p.parseGrantRevoke()
		case "FSCK":
			return p.parseFsck()
		case "GENERATE":
			return p.parseGenerate()
		case "CLOSE", "OPEN":
			return p.parseCursorStatement()
		case "GET", "PUT", "REMOVE":
			if p.atWords("GET", "DIAGNOSTICS") {
				return p.parseCursorStatement()
			}
			return p.parseFileCommand()
		case "OPTIMIZE":
			return p.parseOptimize()
		case "REORG":
			return p.parseReorg()
		case "RESTORE":
			return p.parseRestoreTable()
		case "UNDROP":
			return p.parseUndrop()
		case "VACUUM":
			return p.parseVacuum()
		}
	}

	return nil, p.errorf("unexpected token %q at start of statement", p.cur().Text)
}

func (p *Parser) parseQueryStmt() (Statement, error) {
	first := p.cur()
	q, err := p.parseQuery()
	if err != nil {
		return nil, err
	}
	if treeTooHigh(q) {
		return nil, p.errorAt(first, nestingErrorMessage)
	}
	return &ParsedStmt{
		Kind:          StmtQuery,
		Query:         q,
		Loc:           q.Loc,
		HasTransform:  p.hasTransform,
		HasEmptyPipe:  p.hasEmptyPipe,
		HasConditions: p.hasConditions,
		HasPipe:       p.hasPipe,
		LimitLoc:      p.limitLoc,
		LimitAll:      p.limitAll,
		OffsetLoc:     p.offsetLoc,
		TableRefs:     p.takeTableRefs(),
	}, nil
}

func isWord(tok Token, upper string) bool {
	return strings.EqualFold(tok.Text, upper)
}
