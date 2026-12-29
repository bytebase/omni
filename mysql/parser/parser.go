package parser

import (
	"fmt"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// Parser is a recursive descent parser for MySQL SQL.
type Parser struct {
	// partitionExpr is the part of a partition clause around the current token.
	partitionExpr partitionExprKind

	// routine is what the stored program around the current token holds its body to.
	routine routineScope

	lexer   *Lexer
	cur     Token // current token
	prev    Token // previous token (for error reporting)
	nextBuf Token // buffered next token for 2-token lookahead
	hasNext bool  // whether nextBuf is valid

	castSized bool // the cast type just read wrote a size, even one of 0 (see castArrayRefused)

	// parenRunStart and parenRunPast cache the last firstTokenPastParens scan:
	// the offset of the run's first '(' and the first token past the run.
	parenRunStart int
	parenRunPast  Token

	// parenHasComma holds parenGroupHasComma's verdict for each '(' of the
	// groups it scanned: one scan answers for every group it passes, so a
	// nested INTERVAL (INTERVAL (...)) costs one pass and not one per level.
	parenHasComma map[int]bool

	// parenQuery holds parenOpensQuery's verdict for each '(' of the runs it
	// classified, and parenAfter, for each '(' of the blocks it scanned, the
	// type of the token after the matching ')'.
	parenQuery map[int]bool
	parenAfter map[int]int

	// parenQueryFail holds every parseSelectWithParens failure by the offset
	// of its '('. parseSubqueryHead speculates a query at each level of a
	// nested `((((SELECT 1) = 0) = 0) = 0)` and rewinds when it fails, and the
	// next level down fails on the same tokens; recording the failures keeps
	// that linear.
	parenQueryFail map[int]parenQueryFailRecord

	// parenQueryReplay holds the same failures in completion mode, where a
	// failed parse also leaves candidates behind (parenQueryFailure).
	parenQueryReplay map[parenQueryKey]*parenQueryFailure

	nestingLimit int
	depth        int // nesting depth of the productions being parsed (see enterNesting)

	// lookupRefusal is the first name the statement made the server look up and
	// not find, which is the code it answers with when the statement does not
	// parse in the end. See noteLookup and preferLookup.
	lookupRefusal *ParseError

	noBareDefault  bool // inside an expression that takes DEFAULT(col) but no bare DEFAULT
	noTrailingInto bool // inside a CREATE/ALTER VIEW query_expression (disallows trailing INTO after FROM/LIMIT/locking)

	newlines []int // offsets of the input's newlines, found on first use (see lineCol)

	// Completion mode fields.
	completing bool          // true when collecting completion candidates
	cursorOff  int           // byte offset of the cursor in source
	candidates *CandidateSet // collected candidates
	collecting bool          // true once cursor position is reached
	maxCollect int           // max exploration depth
}

// Parse parses a SQL string into an AST list.
// It uses Split() internally to handle DELIMITER directives and compound blocks,
// then parses each segment individually.
func Parse(sql string) (*nodes.List, error) {
	return ParseInSession(sql, nil)
}

// A Session is the server session a script runs in. Its sql_mode decides how a
// statement lexes, and the statements before it can change that.
// A session may also implement NoBackslashEscapes() bool.
type Session interface {
	// ANSIQuotes reports whether the sql_mode quotes identifiers with '"'.
	ANSIQuotes() bool
	// Exec applies a parsed statement to the session; sql is the text its Loc indexes.
	Exec(stmt nodes.Node, sql string)
}

// ParseInSession parses sql as Parse does, lexing each statement under the
// session as the statements before it leave it. A nil session is Parse's
// default sql_mode.
func ParseInSession(sql string, session Session) (*nodes.List, error) {
	return ParseWithOptions(sql, ParseOptions{Session: session})
}

// ParseOptions controls one call to ParseWithOptions. Its zero value
// gives the same behavior as Parse.
type ParseOptions struct {
	// Session, when set, supplies the mode before each statement.
	Session Session
	Lex     LexOptions
	// MaxNestingDepth lowers the recursion limit for callers with a smaller
	// stack budget. Values outside 1..10000 leave the default in effect.
	MaxNestingDepth int
}

// ParseWithOptions parses a script using the supplied lexical settings
// and tracks session changes between statements.
func ParseWithOptions(sql string, opts ParseOptions) (*nodes.List, error) {
	session := opts.Session
	if session != nil {
		opts.Lex = opts.Lex.sessionMode(session)
	}
	var allStmts []nodes.Node
	for seg := range opts.Lex.Segments(sql) {
		if seg.Empty() {
			continue
		}
		list, err := parseSingle(seg.Text, seg.ByteStart, opts)
		if err != nil {
			// Re-enrich error with full SQL for correct absolute line/col.
			if pe, ok := err.(*ParseError); ok {
				pe.Line, pe.Column = lineColStatic(sql, pe.Position)
				pe.RelatedText = extractLineStatic(sql, pe.Position)
			}
			return nil, err
		}
		if session != nil {
			for _, stmt := range list.Items {
				session.Exec(stmt, sql)
			}
			opts.Lex = opts.Lex.sessionMode(session)
		}
		allStmts = append(allStmts, list.Items...)
	}
	if len(allStmts) == 0 {
		return &nodes.List{}, nil
	}
	return &nodes.List{Items: allStmts}, nil
}

// ParseExpr parses text holding one expression and nothing else.
func ParseExpr(text string) (nodes.ExprNode, error) {
	return parseFragment(text, (*Parser).parseExpr)
}

// ParseDataType parses text holding one data type and nothing else, such as
// "varchar(255)" or "enum('a','b')".
func ParseDataType(text string) (*nodes.DataType, error) {
	return parseFragment(text, (*Parser).parseDataType)
}

// parseFragment parses text as the one node parse reads.
func parseFragment[T nodes.Node](text string, parse func(*Parser) (T, error)) (T, error) {
	var zero T
	p := &Parser{lexer: NewLexer(text)}
	p.advance()
	node, err := parse(p)
	if err == nil && p.cur.Type != tokEOF {
		err = p.syntaxErrorAtCur()
	}
	// As in parseSingle, a lexing error is the more specific cause.
	if lexErr := p.lexerError(); lexErr != nil {
		return zero, p.enrichError(lexErr)
	}
	if err != nil {
		return zero, p.enrichError(p.preferLookup(err))
	}
	if treeTooHigh(node, len(text)) {
		return zero, p.enrichError(nestedTooDeeply(0))
	}
	if p.lookupRefusal != nil {
		return zero, p.enrichError(p.lookupRefusal)
	}
	return node, nil
}

// parseSingle parses a single SQL segment (without DELIMITER directives) into an AST list.
// baseOffset is added to all token positions so Loc values are absolute within the original input.
func parseSingle(sql string, baseOffset int, opts ParseOptions) (*nodes.List, error) {
	p := &Parser{
		lexer: NewLexerWithOffset(sql, baseOffset),
	}
	p.nestingLimit = opts.MaxNestingDepth
	p.lexer.mode = opts.Lex
	p.advance()

	var stmts []nodes.Node
	for p.cur.Type != tokEOF {
		// Skip semicolons
		if p.cur.Type == ';' {
			p.advance()
			continue
		}
		stmtStart := p.cur.Loc
		stmt, err := p.parseStmt()
		if err != nil {
			// A lexing error (unterminated comment/string/identifier) is the more
			// specific cause; report it in preference to the derived syntax error.
			if lexErr := p.lexerError(); lexErr != nil {
				return nil, p.enrichError(lexErr)
			}
			return nil, p.enrichError(p.preferLookup(err))
		}
		if stmt == nil {
			// parseStmt returned nil without error — unconsumed tokens remain.
			if lexErr := p.lexerError(); lexErr != nil {
				return nil, p.enrichError(lexErr)
			}
			if p.cur.Type != tokEOF {
				return nil, p.enrichError(p.preferLookup(p.syntaxErrorAtCur()))
			}
			break
		}
		if treeTooHigh(stmt, p.prev.End-stmtStart) {
			return nil, p.enrichError(nestedTooDeeply(stmtStart))
		}
		// The server resolved every name it looks up as it reduced the clause, so
		// a statement that parses can still be refused here: `ALTER TABLE a
		// COLLATE utf8mb4` reads as a statement and is 1273 all the same.
		if p.lookupRefusal != nil {
			return nil, p.enrichError(p.lookupRefusal)
		}
		stmts = append(stmts, stmt)
		// A statement ends at a ';' or at the end of the text. Any other token
		// here starts a second statement with no separator in front of it,
		// which the server refuses with 1064.
		//
		// Ref: sql_statement in MySQL 8.0 sql/sql_yacc.yy, which follows
		// simple_statement_or_begin with ';' or END_OF_INPUT and nothing else.
		if p.cur.Type != ';' && p.cur.Type != tokEOF {
			if lexErr := p.lexerError(); lexErr != nil {
				return nil, p.enrichError(lexErr)
			}
			return nil, p.enrichError(p.preferLookup(p.syntaxErrorAtCur()))
		}
	}

	// A malformed token that ran to EOF without its closing delimiter is recorded
	// on the lexer rather than panicking; surface it as a clean parse error even
	// when the statements otherwise parsed successfully.
	if lexErr := p.lexerError(); lexErr != nil {
		return nil, p.enrichError(lexErr)
	}

	if len(stmts) == 0 {
		return &nodes.List{}, nil
	}
	return &nodes.List{Items: stmts}, nil
}

// lexerError converts a recorded lexer error, if any, into a ParseError with an
// absolute position. It returns nil when the lexer recorded no error.
//
// An executable comment that never closed is reported last, because a token
// inside its body that ran off the end is the more specific cause.
func (p *Parser) lexerError() *ParseError {
	if p.lexer.hasErr {
		return &ParseError{
			Message:  p.lexer.errMsg,
			Position: p.lexer.errPos + p.lexer.baseOffset,
		}
	}
	if p.lexer.execUnclosed {
		return &ParseError{
			Message:  "unterminated comment",
			Position: p.lexer.execUnclosedPos + p.lexer.baseOffset,
		}
	}
	return nil
}

// advance consumes the current token and moves to the next one.
func (p *Parser) advance() Token {
	p.prev = p.cur
	if p.hasNext {
		p.cur = p.nextBuf
		p.hasNext = false
	} else {
		p.cur = p.lexer.NextToken()
	}
	return p.prev
}

// peekNext returns the next token after cur without consuming it.
func (p *Parser) peekNext() Token {
	if !p.hasNext {
		p.nextBuf = p.lexer.NextToken()
		p.hasNext = true
	}
	return p.nextBuf
}

// match checks if the current token type matches any of the given types.
// If it matches, the token is consumed and returned with ok=true.
func (p *Parser) match(types ...int) (Token, bool) {
	for _, t := range types {
		if p.cur.Type == t {
			return p.advance(), true
		}
	}
	return Token{}, false
}

// expect consumes the current token if it matches the expected type.
// Returns an error if the token does not match.
func (p *Parser) expect(tokenType int) (Token, error) {
	if p.cur.Type == tokenType {
		return p.advance(), nil
	}
	if p.cur.Type == tokEOF {
		return Token{}, p.syntaxErrorAtCur()
	}
	return Token{}, &ParseError{
		Message:  "unexpected token",
		Position: p.cur.Loc,
	}
}

// parseIfExists reads sql_yacc.yy's if_exists: nothing, or IF EXISTS. IF
// alone is a syntax error, as the grammar has no other IF there.
func (p *Parser) parseIfExists() (bool, error) {
	if p.cur.Type != kwIF {
		return false, nil
	}
	p.advance()
	if _, err := p.expect(kwEXISTS_KW); err != nil {
		return false, err
	}
	return true, nil
}

// parseOptIfNotExists reads sql_yacc.yy's opt_if_not_exists: nothing, or
// IF NOT EXISTS. IF without NOT EXISTS is a syntax error.
func (p *Parser) parseOptIfNotExists() (bool, error) {
	if p.cur.Type != kwIF {
		return false, nil
	}
	p.advance()
	if _, err := p.expect(kwNOT); err != nil {
		return false, err
	}
	if _, err := p.expect(kwEXISTS_KW); err != nil {
		return false, err
	}
	return true, nil
}

// pos returns the byte position of the current token.
func (p *Parser) pos() int {
	return p.cur.Loc
}

// inputText returns the input between start and end byte positions, without the
// executable-comment syntax (/*!NNNNN, */) the lexer stepped over in that range.
// start and end are absolute (include baseOffset), so we subtract it to index into the segment text.
func (p *Parser) inputText(start, end int) string {
	start -= p.lexer.baseOffset
	end -= p.lexer.baseOffset
	if start < 0 {
		start = 0
	}
	if end > len(p.lexer.input) {
		end = len(p.lexer.input)
	}
	if start >= end {
		return ""
	}
	return p.lexer.expandedText(start, end)
}

// ParseError represents a parse error with position information.
type ParseError struct {
	Message  string
	Position int
	// Code is the error number MySQL answers with where the refusal is not a
	// syntax error: a name it looks up while it parses and does not find, as
	// 1273 for a collation no server of the pin has, or a rule a trigger's or
	// function's body breaks, as 1362 for SET NEW in an AFTER trigger. 0 is a
	// syntax error, which the server answers with 1064. A caller that reports
	// the server's code reads this field. compat.tsv's judge counts a lookup's
	// answer as parsed, and mysql/parser's omniVerdict reads it the same way.
	Code        int
	Line        int    // 1-based line number
	Column      int    // 1-based column number
	RelatedText string // source text of the line where the error occurred
}

func (e *ParseError) Error() string {
	if e.Line > 0 {
		if e.RelatedText != "" {
			return fmt.Sprintf("%s (line %d, column %d)\nrelated text: %s", e.Message, e.Line, e.Column, e.RelatedText)
		}
		return fmt.Sprintf("%s (line %d, column %d)", e.Message, e.Line, e.Column)
	}
	return e.Message
}

// syntaxErrorAtCur returns a ParseError describing a syntax error at the current token.
// If the current token is EOF, the message says "at end of input".
// Otherwise it says "at or near" with the token text.
func (p *Parser) syntaxErrorAtCur() *ParseError {
	return p.syntaxErrorAtTok(p.cur)
}

// syntaxErrorAtTok returns a ParseError describing a syntax error at the given token.
func (p *Parser) syntaxErrorAtTok(tok Token) *ParseError {
	line, col := p.lineCol(tok.Loc)
	var msg string
	if tok.Type == tokEOF {
		msg = "syntax error at end of input"
	} else {
		text := tok.Str
		if text == "" {
			text = string(rune(tok.Type))
		}
		msg = fmt.Sprintf("syntax error at or near %q", text)
	}
	return &ParseError{
		Message:  msg,
		Position: tok.Loc,
		Line:     line,
		Column:   col,
	}
}

// lineCol computes the 1-based line and column for a byte offset in the input.
// The offset is absolute (includes baseOffset), so we subtract it to index into segment text.
//
// Every syntax error asks, and completion resumes after each statement that
// fails, so the newlines are found once and searched: counting them from the
// start of the input for each error made completion over a run of n failing
// tokens quadratic.
func (p *Parser) lineCol(offset int) (int, int) {
	offset -= p.lexer.baseOffset
	input := p.lexer.input
	if offset < 0 {
		offset = 0
	}
	if offset > len(input) {
		offset = len(input)
	}
	if p.newlines == nil {
		p.newlines = make([]int, 0, strings.Count(input, "\n"))
		for i := 0; i < len(input); i++ {
			if input[i] == '\n' {
				p.newlines = append(p.newlines, i)
			}
		}
	}
	// The newlines before offset.
	n := sort.SearchInts(p.newlines, offset)
	lastNewline := -1
	if n > 0 {
		lastNewline = p.newlines[n-1]
	}
	return 1 + n, offset - lastNewline
}

// lineColStatic computes line and column from raw input (for use outside a Parser).
func lineColStatic(input string, offset int) (int, int) {
	if offset > len(input) {
		offset = len(input)
	}
	line := 1
	lastNewline := -1
	for i := 0; i < offset; i++ {
		if input[i] == '\n' {
			line++
			lastNewline = i
		}
	}
	col := offset - lastNewline
	return line, col
}

// noteLookup records a check the server makes while it parses and answers with
// the code of the name it looked up. The first one is the one the server reports,
// since it stops there.
func (p *Parser) noteLookup(pe *ParseError) {
	if p.lookupRefusal == nil {
		p.lookupRefusal = pe
	}
}

// preferLookup reports the lookup refusal the statement reached before the error
// that ended its parse. MySQL raises that code at the name itself, so nothing
// after it is read: `ALTER TABLE a COLLATE utf8mb4 zzz` is 1273 and not the 1064
// the trailing zzz is. parseSingle reads a refusal it recorded on a statement
// that did parse as well, since the server refuses that statement too.
func (p *Parser) preferLookup(err error) error {
	if p.lookupRefusal == nil {
		return err
	}
	if pe, ok := err.(*ParseError); ok && pe.Code != 0 {
		return pe
	}
	return p.lookupRefusal
}

// checkCollation records the lookup MySQL makes while it parses a collation
// name: the name is resolved then, and one the server does not have is 1273,
// ER_UNKNOWN_COLLATION, whatever the rest of the statement would answer.
//
// Ref: opt_collate, collation_name, collate_clause and the expression's
// COLLATE_SYM arm in MySQL 8.0.46 sql/sql_yacc.yy, all of which resolve the
// name through the server's charset list as they reduce.
func (p *Parser) checkCollation(name string, pos int) {
	if knownCollation(name) {
		return
	}
	p.noteLookup(&ParseError{
		Message:  "Unknown collation: '" + name + "'",
		Position: pos,
		Code:     1273,
	})
}

// enrichError fills in Line/Column and RelatedText on a ParseError using the parser's input.
func (p *Parser) enrichError(err error) error {
	if pe, ok := err.(*ParseError); ok {
		if pe.Line == 0 {
			pe.Line, pe.Column = p.lineCol(pe.Position)
		}
		if pe.RelatedText == "" {
			pe.RelatedText = p.extractLine(pe.Position)
		}
	}
	return err
}

// extractLine returns the source line containing the given byte offset.
// The offset is absolute (includes baseOffset), so we subtract it to index into segment text.
func (p *Parser) extractLine(offset int) string {
	offset -= p.lexer.baseOffset
	input := p.lexer.input
	if offset < 0 || offset > len(input) {
		return ""
	}
	// Find start of line
	start := offset
	for start > 0 && input[start-1] != '\n' {
		start--
	}
	// Find end of line
	end := offset
	for end < len(input) && input[end] != '\n' {
		end++
	}
	line := input[start:end]
	// Trim to reasonable length
	if len(line) > 200 {
		line = line[:200] + "..."
	}
	return line
}

// extractLineStatic returns the source line containing the given byte offset (for use outside a Parser).
func extractLineStatic(input string, offset int) string {
	if offset < 0 || offset > len(input) {
		return ""
	}
	start := offset
	for start > 0 && input[start-1] != '\n' {
		start--
	}
	end := offset
	for end < len(input) && input[end] != '\n' {
		end++
	}
	line := input[start:end]
	if len(line) > 200 {
		line = line[:200] + "..."
	}
	return line
}
