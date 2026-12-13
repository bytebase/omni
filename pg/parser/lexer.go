// Package parser implements a PostgreSQL-compatible SQL lexer and parser.
// This lexer is a direct translation of PostgreSQL's scan.l.
package parser

import (
	"fmt"
	"github.com/bytebase/omni/pg/internal/metacmd"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Non-keyword token base - must be after all keyword tokens
// Keywords use 258 + 0..491 (492 keywords), so we start at 800
const nonKeywordTokenBase = 800

const (
	// Special tokens
	lex_EOF = 0
)

// Internal lexer token types for non-keywords.
// These start at nonKeywordTokenBase and are mapped to parser constants in parse.go.
const (
	lex_ICONST = nonKeywordTokenBase + iota
	lex_FCONST
	lex_SCONST  // String constant
	lex_BCONST  // Bit string constant (B'...')
	lex_XCONST  // Hex string constant (X'...')
	lex_USCONST // Unicode string constant (U&'...')
	lex_IDENT
	lex_UIDENT         // Unicode identifier (U&"...")
	lex_TYPECAST       // ::
	lex_DOT_DOT        // ..
	lex_COLON_EQUALS   // :=
	lex_EQUALS_GREATER // =>
	lex_LESS_EQUALS    // <=
	lex_GREATER_EQUALS // >=
	lex_NOT_EQUALS     // <> or !=
	lex_PARAM          // $1, $2, etc.
	lex_Op
)

// LexerState represents the current state of the lexer (for string/comment handling).
type LexerState int

const (
	stateInitial LexerState = iota
	stateXB                 // bit string literal
	stateXC                 // extended C-style comments
	stateXD                 // delimited identifiers (double-quoted)
	stateXH                 // hexadecimal byte string
	stateXQ                 // standard quoted strings
	stateXQS                // quote stop (detect continued strings)
	stateXE                 // extended quoted strings (backslash escapes)
	stateXDOLQ              // dollar-quoted strings
	stateXUI                // quoted identifier with Unicode escapes
	stateXUS                // quoted string with Unicode escapes
	stateXEU                // Unicode surrogate pair in extended quoted string
)

// Token represents a lexical token.
type Token struct {
	Type int    // Token type (IDENT, ICONST, keyword token, etc.)
	Str  string // String value for identifiers, operators, string literals
	Ival int64  // Integer value for ICONST
	Loc  int    // Byte offset of token start in the source text
	End  int    // Byte offset past the end of the token in the source text
}

// Lexer implements a PostgreSQL-compatible SQL lexer.
type Lexer struct {
	input string // Input SQL text
	pos   int    // Current position in input (byte offset)
	end   int    // Offset past the last byte to lex; len(input) for the whole text
	start int    // Start position of current token

	state              LexerState // Current lexer state
	stateBeforeStrStop LexerState // State before entering xqs

	// Literal buffer for building string/identifier values
	literalbuf strings.Builder

	// Dollar quote delimiter
	dolqstart string

	// Unicode surrogate handling
	utf16FirstPart rune

	// Comment nesting depth
	xcdepth int

	// Configuration
	StandardConformingStrings bool // If true, backslash is not escape in standard strings
	BackslashQuote            int  // 0=off, 1=on, 2=safe_encoding
	EscapeStringWarning       bool

	// Warning tracking
	warnOnFirstEscape bool
	sawNonASCII       bool

	// lookahead marks the lexer that reads the token after U&'...' or
	// U&"...": it lexes as core_yylex does, leaving a Unicode literal
	// undecoded and looking no further for UESCAPE.
	lookahead bool

	// op caches what lexOperator learned about the operator run it last
	// scanned.
	op opRun

	// Error handling
	Err error
}

// BackslashQuote values
const (
	BackslashQuoteOff = iota
	BackslashQuoteOn
	BackslashQuoteSafeEncoding
)

// NewLexer creates a new lexer for the given input.
func NewLexer(input string) *Lexer {
	return NewLexerRange(input, 0, len(input))
}

// NewLexerRange returns a lexer over input[start:end] that reports every
// position as an offset into input, so a caller that split a script can
// lex one segment in place with absolute positions. Text past end is not
// read.
func NewLexerRange(input string, start, end int) *Lexer {
	start, end = clampRange(start, end, len(input))
	return &Lexer{
		input:                     input,
		pos:                       start,
		end:                       end,
		state:                     stateInitial,
		StandardConformingStrings: true,
		BackslashQuote:            BackslashQuoteSafeEncoding,
		EscapeStringWarning:       true,
	}
}

// clampRange bounds a [start, end) range to [0, n] with start <= end, so
// a caller's bad bounds cannot index outside the text.
func clampRange(start, end, n int) (int, int) {
	end = max(0, min(end, n))
	start = max(0, min(start, end))
	return start, end
}

// NextToken returns the next token from the input.
func (l *Lexer) NextToken() Token {
	tok := l.nextTokenInner()
	tok.End = l.pos
	return tok
}

// lexAgain is what a state's lexing function returns after it only moved
// the lexer to another state (into a comment, a string, ...): nextTokenInner
// loops instead of each function calling NextToken again, which nested one
// call per comment or string piece and overflowed the stack on long scripts.
const lexAgain = -1

func (l *Lexer) nextTokenInner() Token {
	for {
		tok := l.nextTokenStep()
		if tok.Type != lexAgain {
			return tok
		}
	}
}

// nextTokenStep lexes in the current state: a token, or lexAgain when the
// state changed and lexing continues in the new one.
func (l *Lexer) nextTokenStep() Token {
	for {
		// At EOF inside a string, identifier, comment or surrogate pair, the
		// state's own function reports the unterminated construct: an empty
		// one ("'" as the last byte) is as unterminated as any other.
		if l.pos >= l.end && l.state == stateInitial {
			// An unterminated construct reports its error at the construct's
			// start (PostgreSQL's yylloc), not at end of input. lexComment
			// reaches this branch after setting Err, with l.start still at
			// the "/*" that opened the comment.
			if l.Err != nil {
				return Token{Type: lex_EOF, Loc: l.start}
			}
			return Token{Type: lex_EOF, Loc: l.pos}
		}

		switch l.state {
		case stateInitial:
			l.start = l.pos
			return l.lexInitial()
		case stateXC:
			l.lexComment()
			continue
		case stateXB, stateXH:
			return l.lexBitOrHexString()
		case stateXQ, stateXE, stateXUS:
			return l.lexQuotedString()
		case stateXQS:
			return l.lexQuoteContinue()
		case stateXEU:
			return l.lexUnicodeSurrogate()
		case stateXD, stateXUI:
			return l.lexDelimitedIdent()
		case stateXDOLQ:
			return l.lexDollarQuote()
		default:
			l.Err = fmt.Errorf("unknown lexer state: %d", l.state)
			return Token{Type: lex_EOF, Loc: l.start}
		}
	}
}

// lexInitial handles tokens in the initial state.
func (l *Lexer) lexInitial() Token {
	l.skipWhitespace()
	if l.pos >= l.end {
		return Token{Type: lex_EOF, Loc: l.pos}
	}

	l.start = l.pos
	ch := l.input[l.pos]

	// Check for C-style comment start
	if ch == '/' && l.pos+1 < l.end && l.input[l.pos+1] == '*' {
		l.pos += 2
		l.xcdepth = 0
		l.state = stateXC
		// Return to main loop to handle comment
		return Token{Type: lexAgain}
	}

	// Check for SQL comment
	if ch == '-' && l.pos+1 < l.end && l.input[l.pos+1] == '-' {
		l.skipLineComment()
		return Token{Type: lexAgain}
	}

	// psql metacommand (\restrict, \echo, ...): backslash + letter at any
	// top-level position is never valid SQL, and psql consumes it through
	// end of line. Treat it like a comment so scripts written for psql —
	// pg_dump/pg_dumpall output included — lex cleanly.
	if metacmd.IsMetaCommand(l.input[:l.end], l.pos) {
		l.skipLineComment()
		return Token{Type: lexAgain}
	}

	// Bit string: B'...'
	if (ch == 'b' || ch == 'B') && l.pos+1 < l.end && l.input[l.pos+1] == '\'' {
		l.pos += 2
		l.state = stateXB
		l.literalbuf.Reset()
		l.literalbuf.WriteByte('b')
		return Token{Type: lexAgain}
	}

	// Hex string: X'...'
	if (ch == 'x' || ch == 'X') && l.pos+1 < l.end && l.input[l.pos+1] == '\'' {
		l.pos += 2
		l.state = stateXH
		l.literalbuf.Reset()
		l.literalbuf.WriteByte('x')
		return Token{Type: lexAgain}
	}

	// National character: N'...' -> treat as NCHAR followed by string
	if (ch == 'n' || ch == 'N') && l.pos+1 < l.end && l.input[l.pos+1] == '\'' {
		// Look up NCHAR keyword
		kw := LookupKeyword("nchar")
		if kw != nil {
			l.pos++ // consume only 'n'
			return Token{Type: kw.Token, Str: kw.Name, Loc: l.start}
		}
		// If NCHAR isn't a keyword, return 'n' as identifier
		l.pos++
		return Token{Type: lex_IDENT, Str: "n", Loc: l.start}
	}

	// Extended quoted string: E'...'
	if (ch == 'e' || ch == 'E') && l.pos+1 < l.end && l.input[l.pos+1] == '\'' {
		l.pos += 2
		l.state = stateXE
		l.warnOnFirstEscape = false
		l.sawNonASCII = false
		l.literalbuf.Reset()
		return Token{Type: lexAgain}
	}

	// Unicode string: U&'...'
	if (ch == 'u' || ch == 'U') && l.pos+1 < l.end && l.input[l.pos+1] == '&' {
		if l.pos+2 < l.end && l.input[l.pos+2] == '\'' {
			if !l.StandardConformingStrings {
				l.Err = fmt.Errorf("unsafe use of string constant with Unicode escapes")
				return Token{Type: lex_EOF, Loc: l.start}
			}
			l.pos += 3
			l.state = stateXUS
			l.literalbuf.Reset()
			return Token{Type: lexAgain}
		}
		// Unicode identifier: U&"..."
		if l.pos+2 < l.end && l.input[l.pos+2] == '"' {
			l.pos += 3
			l.state = stateXUI
			l.literalbuf.Reset()
			return Token{Type: lexAgain}
		}
		// Just 'U&' without quote - return 'u' as identifier
		l.pos++
		return Token{Type: lex_IDENT, Str: "u", Loc: l.start}
	}

	// Standard quoted string: '...'
	if ch == '\'' {
		l.pos++
		l.warnOnFirstEscape = true
		l.sawNonASCII = false
		if l.StandardConformingStrings {
			l.state = stateXQ
		} else {
			l.state = stateXE
		}
		l.literalbuf.Reset()
		return Token{Type: lexAgain}
	}

	// Double-quoted identifier: "..."
	if ch == '"' {
		l.pos++
		l.state = stateXD
		l.literalbuf.Reset()
		return Token{Type: lexAgain}
	}

	// Dollar-quoted string: $tag$...$tag$
	if ch == '$' {
		if tag := l.scanDollarTag(); tag != "" {
			l.dolqstart = tag
			l.state = stateXDOLQ
			l.literalbuf.Reset()
			return Token{Type: lexAgain}
		}
		// Check for parameter: $1, $2, etc.
		if l.pos+1 < l.end && isDigit(l.input[l.pos+1]) {
			return l.lexParam()
		}
		// Single $ is returned as itself
		l.pos++
		return Token{Type: int(ch), Str: string(ch), Loc: l.start}
	}

	// Two-character special tokens (must check before operators)
	if l.pos+1 < l.end {
		ch2 := l.input[l.pos : l.pos+2]
		switch ch2 {
		case "::":
			l.pos += 2
			return Token{Type: lex_TYPECAST, Str: "::", Loc: l.start}
		case "..":
			l.pos += 2
			return Token{Type: lex_DOT_DOT, Str: "..", Loc: l.start}
		case ":=":
			l.pos += 2
			return Token{Type: lex_COLON_EQUALS, Str: ":=", Loc: l.start}
		}
	}

	// Operators (including multi-char operators like ->, ||, etc.)
	// Must check before self-delimiting because some chars overlap
	if isOpChar(ch) {
		return l.lexOperator()
	}

	// Numbers - check for leading dot numeric BEFORE self-delimiting
	// because .5 should be parsed as a numeric, not as . followed by 5
	if ch == '.' && l.pos+1 < l.end && isDigit(l.input[l.pos+1]) {
		return l.lexNumber()
	}

	// Self-delimiting characters that are NOT operator chars
	// Note: +, -, *, /, %, ^, <, >, = are handled by lexOperator above
	if isSelfOnly(ch) {
		l.pos++
		return Token{Type: int(ch), Str: string(ch), Loc: l.start}
	}

	// Numbers starting with digit
	if isDigit(ch) {
		return l.lexNumber()
	}

	// Identifiers and keywords
	if isIdentStart(ch) {
		return l.lexIdent()
	}

	// Any other character
	l.pos++
	return Token{Type: int(ch), Str: string(ch), Loc: l.start}
}

// skipWhitespace skips whitespace characters.
func (l *Lexer) skipWhitespace() {
	for l.pos < l.end {
		ch := l.input[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f' || ch == '\v' {
			l.pos++
		} else if ch == '-' && l.pos+1 < l.end && l.input[l.pos+1] == '-' {
			l.skipLineComment()
		} else {
			break
		}
	}
}

// skipLineComment skips a -- comment to end of line.
func (l *Lexer) skipLineComment() {
	l.pos += 2 // skip --
	for l.pos < l.end {
		ch := l.input[l.pos]
		l.pos++
		if ch == '\n' || ch == '\r' {
			break
		}
	}
}

// lexComment handles C-style comments /* ... */
func (l *Lexer) lexComment() {
	for l.pos < l.end {
		ch := l.input[l.pos]

		// Check for nested comment start
		if ch == '/' && l.pos+1 < l.end && l.input[l.pos+1] == '*' {
			l.xcdepth++
			l.pos += 2
			continue
		}

		// Check for comment end
		if ch == '*' && l.pos+1 < l.end && l.input[l.pos+1] == '/' {
			l.pos += 2
			if l.xcdepth <= 0 {
				l.state = stateInitial
				return
			}
			l.xcdepth--
			continue
		}

		l.pos++
	}

	// Reached EOF inside comment
	l.Err = fmt.Errorf("unterminated /* comment")
	l.state = stateInitial
}

// lexBitOrHexString handles B'...' and X'...' strings.
func (l *Lexer) lexBitOrHexString() Token {
	for l.pos < l.end {
		ch := l.input[l.pos]
		if ch == '\'' {
			l.pos++
			l.stateBeforeStrStop = l.state
			l.state = stateXQS
			return Token{Type: lexAgain}
		}
		l.literalbuf.WriteByte(ch)
		l.pos++
	}

	if l.state == stateXB {
		l.Err = fmt.Errorf("unterminated bit string literal")
	} else {
		l.Err = fmt.Errorf("unterminated hexadecimal string literal")
	}
	l.state = stateInitial
	return Token{Type: lex_EOF, Loc: l.start}
}

// lexQuotedString handles '...' E'...' and U&'...' strings.
func (l *Lexer) lexQuotedString() Token {
	for l.pos < l.end {
		ch := l.input[l.pos]

		// End quote - check for doubled quote first
		if ch == '\'' {
			// Check for doubled quote (escaped single quote)
			if l.pos+1 < l.end && l.input[l.pos+1] == '\'' {
				l.literalbuf.WriteByte('\'')
				l.pos += 2
				continue
			}
			// Single quote - end of string, check for continuation
			l.pos++
			l.stateBeforeStrStop = l.state
			l.state = stateXQS
			return Token{Type: lexAgain}
		}

		// For extended strings, handle escape sequences
		if l.state == stateXE && ch == '\\' && l.pos+1 < l.end {
			l.pos++
			if tok, ok := l.handleEscapeSequence(); !ok {
				return tok
			}
			if l.state != stateXE {
				// A first surrogate: its pair is read in stateXEU.
				return Token{Type: lexAgain}
			}
			continue
		}

		l.literalbuf.WriteByte(ch)
		l.pos++
	}

	l.Err = fmt.Errorf("unterminated quoted string")
	l.state = stateInitial
	return Token{Type: lex_EOF, Loc: l.start}
}

// handleEscapeSequence processes the escape sequence whose backslash is
// at l.pos-1 in an E'...' string, as scan.l's <xe> rules do. It returns
// false, with the token carrying the error, when the escape is invalid.
func (l *Lexer) handleEscapeSequence() (Token, bool) {
	escStart := l.pos - 1
	ch := l.input[l.pos]
	l.pos++

	switch ch {
	case 'b':
		l.literalbuf.WriteByte('\b')
	case 'f':
		l.literalbuf.WriteByte('\f')
	case 'n':
		l.literalbuf.WriteByte('\n')
	case 'r':
		l.literalbuf.WriteByte('\r')
	case 't':
		l.literalbuf.WriteByte('\t')
	case 'v':
		l.literalbuf.WriteByte('\v')
	case '0', '1', '2', '3', '4', '5', '6', '7':
		// {xeoctesc}: \0 through \777, kept to a byte. A zero or
		// high-bit byte makes the string's encoding worth checking.
		l.pos--
		c := byte(l.scanOctal())
		l.literalbuf.WriteByte(c)
		if c == 0 || c > 127 {
			l.sawNonASCII = true
		}
	case 'x':
		// {xehexesc}: \xN or \xNN; a bare \x is the letter x.
		if l.pos < l.end && isHexDigit(l.input[l.pos]) {
			c := byte(l.scanHex(2))
			l.literalbuf.WriteByte(c)
			if c == 0 || c > 127 {
				l.sawNonASCII = true
			}
		} else {
			l.literalbuf.WriteByte('x')
		}
	case 'u', 'U':
		// {xeunicode} is \u and four hex digits or \U and eight;
		// anything shorter is {xeunicodefail}.
		n := 4
		if ch == 'U' {
			n = 8
		}
		if l.hexDigitsAhead(n) < n {
			return l.fail(invalidUnicodeEscape(), escStart), false
		}
		c := l.scanHex(n)
		switch {
		case isUTF16SurrogateFirst(c):
			l.utf16FirstPart = rune(c)
			l.state = stateXEU
		case isUTF16SurrogateSecond(c):
			return l.fail(fmt.Errorf("invalid Unicode surrogate pair"), escStart), false
		case !isValidUnicodeCodepoint(c):
			// addunicode's yyerror.
			return l.fail(fmt.Errorf("invalid Unicode escape value"), escStart), false
		default:
			l.writeUnicodeChar(rune(c))
		}
	default:
		l.literalbuf.WriteByte(ch)
	}
	return Token{}, true
}

// invalidUnicodeEscape is scan.l's {xeunicodefail} error.
func invalidUnicodeEscape() error {
	return &scanError{msg: "invalid Unicode escape", code: "22025"}
}

// fail records a lexer failure reported at byte pos and returns the EOF
// token that carries it to the parser.
func (l *Lexer) fail(err error, pos int) Token {
	l.Err = err
	l.state = stateInitial
	return Token{Type: lex_EOF, Loc: pos}
}

// scanError is a lexer failure PostgreSQL raises with ereport rather than
// yyerror: its message does not quote the input, it may carry a SQLSTATE
// other than 42601, and pg_verifymbstr's encoding failure has no position.
type scanError struct {
	msg   string
	code  string // SQLSTATE; empty means 42601
	noPos bool
}

func (e *scanError) Error() string { return e.msg }

// hexDigitsAhead counts the hex digits at l.pos, up to n.
func (l *Lexer) hexDigitsAhead(n int) int {
	i := 0
	for i < n && l.pos+i < l.end && isHexDigit(l.input[l.pos+i]) {
		i++
	}
	return i
}

// scanOctal scans an octal escape sequence.
func (l *Lexer) scanOctal() int {
	val := 0
	for i := 0; i < 3 && l.pos < l.end; i++ {
		ch := l.input[l.pos]
		if ch < '0' || ch > '7' {
			break
		}
		val = val*8 + int(ch-'0')
		l.pos++
	}
	return val
}

// scanHex scans n hex digits.
func (l *Lexer) scanHex(n int) int {
	val := 0
	for i := 0; i < n && l.pos < l.end; i++ {
		ch := l.input[l.pos]
		if !isHexDigit(ch) {
			break
		}
		val = val*16 + hexValue(ch)
		l.pos++
	}
	return val
}

// writeUnicodeChar writes a Unicode code point to the literal buffer.
func (l *Lexer) writeUnicodeChar(r rune) {
	var buf [4]byte
	n := utf8.EncodeRune(buf[:], r)
	l.literalbuf.Write(buf[:n])
}

// lexQuoteContinue handles quote continuation (string literal spanning lines).
func (l *Lexer) lexQuoteContinue() Token {
	// end is the offset just past the closing delimiter. The continuation
	// scan below may advance past whitespace and comments; when no
	// continuation follows, the lexer rewinds to end so Token.End stops at
	// the delimiter and the skipped trivia is lexed normally next time.
	end := l.pos
	// Check if there's whitespace with newline followed by quote
	// SQL requires at least one newline in the whitespace to continue a string
	hasNewline := false

	for l.pos < l.end {
		ch := l.input[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\f' || ch == '\v' {
			l.pos++
		} else if ch == '\n' || ch == '\r' {
			hasNewline = true
			l.pos++
		} else if ch == '-' && l.pos+1 < l.end && l.input[l.pos+1] == '-' {
			// SQL comment - after comment there's an implicit newline
			l.skipLineComment()
			hasNewline = true
		} else {
			break
		}
	}

	// If we see a quote after whitespace with newline, continue the string
	if hasNewline && l.pos < l.end && l.input[l.pos] == '\'' {
		l.pos++
		l.state = l.stateBeforeStrStop
		return Token{Type: lexAgain}
	}

	// No continuation - return the completed string. Rewind to the closing
	// delimiter so the token ends there; finishUnicode lexes past it for
	// UESCAPE itself.
	l.pos = end
	l.state = stateInitial

	str := l.literalbuf.String()

	switch l.stateBeforeStrStop {
	case stateXB:
		return Token{Type: lex_BCONST, Str: str, Loc: l.start}
	case stateXH:
		return Token{Type: lex_XCONST, Str: str, Loc: l.start}
	case stateXQ, stateXE:
		// An escape may have produced a zero byte or bytes that are not
		// UTF-8; PostgreSQL then checks the whole string, and its error
		// has no position.
		if l.sawNonASCII {
			if err := verifyUTF8(str); err != nil {
				return l.fail(err, l.start)
			}
		}
		return Token{Type: lex_SCONST, Str: str, Loc: l.start}
	case stateXUS:
		return l.finishUnicode(str, false)
	default:
		return Token{Type: lex_SCONST, Str: str, Loc: l.start}
	}
}

// lexUnicodeSurrogate reads the escape that must follow a first
// surrogate in an E'...' string, as scan.l's <xeu> rules do. Anything else,
// end of input included, is an invalid pair reported where it stands.
func (l *Lexer) lexUnicodeSurrogate() Token {
	escStart := l.pos
	if l.pos+1 < l.end && l.input[l.pos] == '\\' && (l.input[l.pos+1] == 'u' || l.input[l.pos+1] == 'U') {
		n := 4
		if l.input[l.pos+1] == 'U' {
			n = 8
		}
		l.pos += 2
		if l.hexDigitsAhead(n) < n {
			return l.fail(invalidUnicodeEscape(), escStart)
		}
		c := l.scanHex(n)
		if !isUTF16SurrogateSecond(c) {
			return l.fail(fmt.Errorf("invalid Unicode surrogate pair"), escStart)
		}
		l.writeUnicodeChar(surrogateToCodepoint(l.utf16FirstPart, rune(c)))
		l.state = stateXE
		return Token{Type: lexAgain}
	}
	// <xeu>. matches the one byte that is there instead.
	l.pos = min(escStart+1, l.end)
	return l.fail(fmt.Errorf("invalid Unicode surrogate pair"), escStart)
}

// lexDelimitedIdent handles "..." identifiers.
func (l *Lexer) lexDelimitedIdent() Token {
	for l.pos < l.end {
		ch := l.input[l.pos]

		// End quote
		if ch == '"' {
			l.pos++
			// Check for "" (escaped quote)
			if l.pos < l.end && l.input[l.pos] == '"' {
				l.literalbuf.WriteByte('"')
				l.pos++
				continue
			}
			// End of identifier
			oldState := l.state
			l.state = stateInitial

			str := l.literalbuf.String()
			if str == "" {
				l.Err = fmt.Errorf("zero-length delimited identifier")
				return Token{Type: lex_EOF, Loc: l.start}
			}

			// A Unicode identifier (U&"...") takes an optional UESCAPE.
			if oldState == stateXUI {
				return l.finishUnicode(str, true)
			}
			// A delimited identifier keeps its case but is truncated like
			// any other (scan.l, <xd>{xdstop}).
			return Token{Type: lex_IDENT, Str: truncateIdentifier(str), Loc: l.start}
		}

		l.literalbuf.WriteByte(ch)
		l.pos++
	}

	l.Err = fmt.Errorf("unterminated quoted identifier")
	l.state = stateInitial
	return Token{Type: lex_EOF, Loc: l.start}
}

// lexDollarQuote handles $tag$...$tag$ strings.
func (l *Lexer) lexDollarQuote() Token {
	for l.pos < l.end {
		ch := l.input[l.pos]

		if ch == '$' {
			// Check for ending delimiter
			endTag := l.peekDollarTag()
			if endTag == l.dolqstart {
				l.pos += len(endTag)
				l.state = stateInitial
				return Token{Type: lex_SCONST, Str: l.literalbuf.String(), Loc: l.start}
			}
		}

		l.literalbuf.WriteByte(ch)
		l.pos++
	}

	l.Err = fmt.Errorf("unterminated dollar-quoted string")
	l.state = stateInitial
	return Token{Type: lex_EOF, Loc: l.start}
}

// scanDollarTag scans and returns a dollar tag ($...$) if present.
func (l *Lexer) scanDollarTag() string {
	if l.pos >= l.end || l.input[l.pos] != '$' {
		return ""
	}

	start := l.pos
	l.pos++ // skip first $

	// Tag can be empty ($$ ... $$) or have identifier chars
	for l.pos < l.end {
		ch := l.input[l.pos]
		if ch == '$' {
			l.pos++
			return l.input[start:l.pos]
		}
		if l.pos == start+1 {
			// First char must be letter or underscore
			if !isIdentStart(ch) {
				l.pos = start
				return ""
			}
		} else {
			// Subsequent chars can include digits
			if !isIdentCont(ch) {
				l.pos = start
				return ""
			}
		}
		l.pos++
	}

	l.pos = start
	return ""
}

// peekDollarTag peeks at a dollar tag without advancing position.
func (l *Lexer) peekDollarTag() string {
	savedPos := l.pos
	tag := l.scanDollarTag()
	l.pos = savedPos
	return tag
}

// lexParam handles parameter tokens ($1, $2, etc.)
func (l *Lexer) lexParam() Token {
	l.pos++ // skip $
	start := l.pos
	for l.pos < l.end && isDigit(l.input[l.pos]) {
		l.pos++
	}

	// Check for trailing junk
	if l.pos < l.end && isIdentStart(l.input[l.pos]) {
		l.Err = fmt.Errorf("trailing junk after parameter")
		l.consumeJunkIdent()
		return Token{Type: lex_EOF, Loc: l.start}
	}

	// scan.l's {param} reads the number with pg_strtoint32_safe and refuses
	// one past int32 at the '$' (scan.l:994 at REL_18_7). PostgreSQL 17
	// read it with atol and wrapped it into an int.
	val, err := strconv.ParseInt(l.input[start:l.pos], 10, 32)
	if err != nil {
		l.Err = fmt.Errorf("parameter number too large")
		return Token{Type: lex_EOF, Loc: l.start}
	}
	return Token{Type: lex_PARAM, Ival: val, Loc: l.start}
}

// lexOperator handles operator tokens (scan.l, {operator}). The token is
// the run of operator characters at pos, cut before any "/*" or "--" inside
// it, with trailing + and - removed unless a character before the last is
// one of ~!@#^&|`?%.
func (l *Lexer) lexOperator() Token {
	start := l.pos
	end := l.opRunEnd(start)
	if c := l.opCommentStart(start + 1); c < end {
		end = c
	}
	if end-start > 1 && isPlusMinus(l.input[end-1]) && l.opSpecialStart(start) >= end-1 {
		end = max(l.opLastKept(end)+1, start+1)
	}
	l.pos = end
	op := l.input[start:end]

	// Single-char ops that should be returned as their char value
	if len(op) == 1 && isSelf(op[0]) {
		return Token{Type: int(op[0]), Str: op, Loc: l.start}
	}

	// Two-char special tokens
	if len(op) == 2 {
		switch op {
		case "=>":
			return Token{Type: lex_EQUALS_GREATER, Str: op, Loc: l.start}
		case ">=":
			return Token{Type: lex_GREATER_EQUALS, Str: op, Loc: l.start}
		case "<=":
			return Token{Type: lex_LESS_EQUALS, Str: op, Loc: l.start}
		case "<>":
			return Token{Type: lex_NOT_EQUALS, Str: op, Loc: l.start}
		case "!=":
			return Token{Type: lex_NOT_EQUALS, Str: op, Loc: l.start}
		}
	}

	if len(op) >= 63 { // NAMEDATALEN
		l.Err = fmt.Errorf("operator too long")
		return Token{Type: lex_EOF, Loc: l.start}
	}

	return Token{Type: lex_Op, Str: op, Loc: l.start}
}

// opRun remembers what lexOperator found in a run of operator characters,
// so a run that splits into many tokens is scanned once rather than once per
// token. Before it, 3,000 '+' took 18 seconds to lex: each token rescanned
// the run and searched it again for each trailing '+' it removed. Every
// field is a position in input, which does not change, so a snapshot that
// moves pos back leaves the cache valid.
type opRun struct {
	start, end int // input[start:end] is the run; end is 0 when none is cached

	// comment is the first "/*" or "--" at or after commentFrom inside the
	// run, or end.
	commentFrom, comment int
	// special is the first of ~!@#^&|`?% at or after specialFrom inside the
	// run, or end.
	specialFrom, special int
	// kept is the last byte before keptBefore that is neither + nor -, or
	// start-1.
	keptBefore, kept int
}

// opRunEnd returns the end of the run of operator characters that holds
// start, scanning it only when start lies outside the cached run.
func (l *Lexer) opRunEnd(start int) int {
	if r := &l.op; r.end > 0 && r.start <= start && start < r.end {
		return r.end
	}
	end := start
	for end < l.end && isOpChar(l.input[end]) {
		end++
	}
	l.op = opRun{start: start, end: end, commentFrom: -1, specialFrom: -1, keptBefore: -1}
	return end
}

// opCommentStart returns the first "/*" or "--" at or after from in the
// cached run, or the run's end.
func (l *Lexer) opCommentStart(from int) int {
	r := &l.op
	if r.commentFrom < 0 || from < r.commentFrom || from > r.comment {
		i := from
		for i+1 < r.end && !(l.input[i] == '/' && l.input[i+1] == '*') && !(l.input[i] == '-' && l.input[i+1] == '-') {
			i++
		}
		if i+1 >= r.end {
			i = r.end
		}
		r.commentFrom, r.comment = from, i
	}
	return r.comment
}

// opSpecialStart returns the first of ~!@#^&|`?% at or after from in the
// cached run, or the run's end.
func (l *Lexer) opSpecialStart(from int) int {
	r := &l.op
	if r.specialFrom < 0 || from < r.specialFrom || from > r.special {
		i := from
		for i < r.end && !keepsTrailingPlusMinus(l.input[i]) {
			i++
		}
		r.specialFrom, r.special = from, i
	}
	return r.special
}

// opLastKept returns the last byte before end in the cached run that is
// neither + nor -, or the run's start minus one.
func (l *Lexer) opLastKept(end int) int {
	r := &l.op
	if r.keptBefore != end {
		i := end - 1
		for i >= r.start && isPlusMinus(l.input[i]) {
			i--
		}
		r.keptBefore, r.kept = end, i
	}
	return r.kept
}

func isPlusMinus(c byte) bool { return c == '+' || c == '-' }

// keepsTrailingPlusMinus reports whether an operator holding c before its
// last character keeps a trailing + or - (scan.l, {operator}).
func keepsTrailingPlusMinus(c byte) bool {
	return c == '~' || c == '!' || c == '@' || c == '#' || c == '^' ||
		c == '&' || c == '|' || c == '`' || c == '?' || c == '%'
}

// lexNumber handles integer and floating-point literals.
func (l *Lexer) lexNumber() Token {
	start := l.pos

	// Check for hex, octal, or binary prefix
	if l.input[l.pos] == '0' && l.pos+1 < l.end {
		next := l.input[l.pos+1]
		if next == 'x' || next == 'X' {
			return l.lexHexNumber()
		}
		if next == 'o' || next == 'O' {
			return l.lexOctalNumber()
		}
		if next == 'b' || next == 'B' {
			return l.lexBinaryNumber()
		}
	}

	// Decimal integer or numeric
	l.scanDecInteger()

	isFloat := false

	// Check for decimal point
	if l.pos < l.end && l.input[l.pos] == '.' {
		// Check for .. (DOT_DOT)
		if l.pos+1 < l.end && l.input[l.pos+1] == '.' {
			// Return the integer part, let .. be handled separately
			goto done
		}
		l.pos++
		l.scanDecInteger()
		isFloat = true
	}

	// Check for exponent
	if l.pos < l.end && (l.input[l.pos] == 'e' || l.input[l.pos] == 'E') {
		l.pos++
		hasSign := false
		if l.pos < l.end && (l.input[l.pos] == '+' || l.input[l.pos] == '-') {
			l.pos++
			hasSign = true
		}
		if l.pos >= l.end || !isDigit(l.input[l.pos]) {
			l.Err = fmt.Errorf("trailing junk after numeric literal")
			// Flex takes the longest match: "1efoo" is {integer_junk}
			// (literal + identifier "efoo"), while "1e+foo" is {real_fail}
			// ("1e+"), which beats the shorter {integer_junk} "1e".
			if !hasSign {
				l.consumeJunkIdent()
			}
			return Token{Type: lex_EOF, Loc: l.start}
		}
		l.scanDecInteger()
		isFloat = true
	}

done:
	// Check for trailing identifier
	if l.pos < l.end && isIdentStart(l.input[l.pos]) {
		l.Err = fmt.Errorf("trailing junk after numeric literal")
		l.consumeJunkIdent()
		return Token{Type: lex_EOF, Loc: l.start}
	}

	numStr := l.input[start:l.pos]
	// Remove underscores for parsing
	numStr = strings.ReplaceAll(numStr, "_", "")

	if isFloat {
		return Token{Type: lex_FCONST, Str: numStr, Loc: l.start}
	}

	// Try to parse as integer
	val, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		// Too large, treat as float
		return Token{Type: lex_FCONST, Str: numStr, Loc: l.start}
	}

	return Token{Type: lex_ICONST, Ival: val, Str: numStr, Loc: l.start}
}

// scanDecInteger scans scan.l's {decinteger}, {decdigit}(_?{decdigit})*:
// an underscore only between two digits. An underscore it leaves behind
// starts an identifier, which the caller reports as trailing junk.
func (l *Lexer) scanDecInteger() {
	if l.pos >= l.end || !isDigit(l.input[l.pos]) {
		return
	}
	l.pos++
	for l.pos < l.end {
		switch {
		case isDigit(l.input[l.pos]):
			l.pos++
		case l.input[l.pos] == '_' && l.pos+1 < l.end && isDigit(l.input[l.pos+1]):
			l.pos += 2
		default:
			return
		}
	}
}

// lexHexNumber handles 0x... hex integers.
func (l *Lexer) lexHexNumber() Token {
	return l.lexRadixNumber(16, isHexDigit, "invalid hexadecimal integer")
}

// lexOctalNumber handles 0o... octal integers.
func (l *Lexer) lexOctalNumber() Token {
	return l.lexRadixNumber(8, isOctalDigit, "invalid octal integer")
}

// lexBinaryNumber handles 0b... binary integers.
func (l *Lexer) lexBinaryNumber() Token {
	return l.lexRadixNumber(2, isBinaryDigit, "invalid binary integer")
}

// lexRadixNumber scans a 0x/0o/0b integer the way PostgreSQL's flex rules
// do, where the longest match wins. Over the identifier run R that follows
// the prefix:
//   - R empty or "_": {hexfail} 0[xX]_? ties {integer_junk} and, being
//     listed first, wins: "invalid hexadecimal integer" over "0x" / "0x_".
//   - R entirely (_?{hexdigit})+: {hexinteger} spans the whole run and wins.
//   - otherwise {integer_junk} ("0" followed by an identifier) is the
//     longest match: "trailing junk after numeric literal" over "0x" + R,
//     which covers "0xg", "0x_g", "0x1_" and "0x1__2" alike.
func (l *Lexer) lexRadixNumber(base int, isRadixDigit func(byte) bool, invalidMsg string) Token {
	start := l.pos
	l.pos += 2 // skip the 0x/0o/0b prefix
	runStart := l.pos
	for l.pos < l.end && isIdentCont(l.input[l.pos]) {
		l.pos++
	}
	run := l.input[runStart:l.pos]
	if run == "" || run == "_" {
		l.Err = fmt.Errorf("%s", invalidMsg)
		return Token{Type: lex_EOF, Loc: l.start}
	}
	if !isRadixDigitRun(run, isRadixDigit) {
		l.Err = fmt.Errorf("trailing junk after numeric literal")
		return Token{Type: lex_EOF, Loc: l.start}
	}

	numStr := strings.ReplaceAll(l.input[start:l.pos], "_", "")
	val, err := strconv.ParseInt(numStr[2:], base, 64)
	if err != nil {
		return Token{Type: lex_FCONST, Str: numStr, Loc: l.start}
	}
	return Token{Type: lex_ICONST, Ival: val, Str: numStr, Loc: l.start}
}

// isRadixDigitRun reports whether run matches (_?digit)+: at least one
// digit, single underscores allowed before any digit, none trailing.
func isRadixDigitRun(run string, isRadixDigit func(byte) bool) bool {
	sawDigit := false
	prevUnderscore := false
	for i := 0; i < len(run); i++ {
		switch {
		case run[i] == '_':
			if prevUnderscore {
				return false
			}
			prevUnderscore = true
		case isRadixDigit(run[i]):
			sawDigit = true
			prevUnderscore = false
		default:
			return false
		}
	}
	return sawDigit && !prevUnderscore
}

// lexIdent handles identifiers and keywords.
func (l *Lexer) lexIdent() Token {
	start := l.pos

	// Scan identifier
	for l.pos < l.end && isIdentCont(l.input[l.pos]) {
		l.pos++
	}

	ident := l.input[start:l.pos]

	// Check if it's a keyword
	kw := LookupKeyword(ident)
	if kw != nil {
		return Token{Type: kw.Token, Str: kw.Name, Loc: l.start}
	}

	// Not a keyword: downcase and truncate, as downcase_truncate_identifier
	// (src/backend/parser/scansup.c) does.
	return Token{Type: lex_IDENT, Str: truncateIdentifier(downcaseIdentifier(ident)), Loc: l.start}
}

// namedatalen is PostgreSQL's NAMEDATALEN. An identifier keeps at most
// namedatalen-1 bytes.
const namedatalen = 64

// downcaseIdentifier lowercases the ASCII letters A-Z and leaves every other
// byte as it is. downcase_identifier (src/backend/parser/scansup.c) applies
// tolower() to a high-bit byte only in a single-byte server encoding; in
// UTF-8 a multibyte character keeps its case, so ÄB folds to Äb.
func downcaseIdentifier(s string) string {
	i := 0
	for i < len(s) && (s[i] < 'A' || s[i] > 'Z') {
		i++
	}
	if i == len(s) {
		return s
	}
	b := []byte(s)
	for ; i < len(b); i++ {
		if 'A' <= b[i] && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

// truncateIdentifier clips an identifier of namedatalen bytes or more to the
// longest prefix of at most namedatalen-1 bytes that ends on a character
// boundary, as truncate_identifier (src/backend/parser/scansup.c) does
// through pg_mbcliplen.
func truncateIdentifier(s string) string {
	if len(s) < namedatalen {
		return s
	}
	n := 0
	for {
		l := utf8LeadLen(s[n])
		if n+l > namedatalen-1 {
			return s[:n]
		}
		n += l
	}
}

// utf8LeadLen returns the byte length of the UTF-8 character that lead
// starts, reading the lead byte alone as pg_utf_mblen (src/common/wchar.c)
// does. A byte that cannot lead a character counts as one.
func utf8LeadLen(lead byte) int {
	switch {
	case lead&0x80 == 0:
		return 1
	case lead&0xe0 == 0xc0:
		return 2
	case lead&0xf0 == 0xe0:
		return 3
	case lead&0xf8 == 0xf0:
		return 4
	}
	return 1
}

// Character classification functions

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isHexDigit(ch byte) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

func isOctalDigit(ch byte) bool {
	return ch >= '0' && ch <= '7'
}

func isBinaryDigit(ch byte) bool {
	return ch == '0' || ch == '1'
}

func hexValue(ch byte) int {
	if ch >= '0' && ch <= '9' {
		return int(ch - '0')
	}
	if ch >= 'a' && ch <= 'f' {
		return int(ch - 'a' + 10)
	}
	return int(ch - 'A' + 10)
}

// consumeJunkIdent extends the current token over the identifier that made
// a numeric literal or parameter invalid. PostgreSQL's junk rules
// ({integer_junk}, {param_junk}, ...) match the literal followed by a whole
// {identifier}, so the diagnostic quotes "123abc" rather than the valid "123".
func (l *Lexer) consumeJunkIdent() {
	for l.pos < l.end && isIdentCont(l.input[l.pos]) {
		l.pos++
	}
}

func isIdentStart(ch byte) bool {
	// A-Z, a-z, _, and high bytes (for UTF-8)
	return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '_' || ch >= 128
}

func isIdentCont(ch byte) bool {
	// A-Z, a-z, 0-9, _, $, and high bytes
	return isIdentStart(ch) || (ch >= '0' && ch <= '9') || ch == '$'
}

func isSelf(ch byte) bool {
	// Characters that are self-delimiting tokens
	return ch == ',' || ch == '(' || ch == ')' || ch == '[' || ch == ']' ||
		ch == '.' || ch == ';' || ch == ':' || ch == '+' || ch == '-' ||
		ch == '*' || ch == '/' || ch == '%' || ch == '^' || ch == '<' ||
		ch == '>' || ch == '='
}

func isSelfOnly(ch byte) bool {
	// Characters that are ONLY self-delimiting (not part of operators)
	return ch == ',' || ch == '(' || ch == ')' || ch == '[' || ch == ']' ||
		ch == '.' || ch == ';' || ch == ':'
}

func isOpChar(ch byte) bool {
	// Characters that can appear in operators
	return ch == '~' || ch == '!' || ch == '@' || ch == '#' || ch == '^' ||
		ch == '&' || ch == '|' || ch == '`' || ch == '?' || ch == '+' ||
		ch == '-' || ch == '*' || ch == '/' || ch == '%' || ch == '<' ||
		ch == '>' || ch == '='
}

// Unicode surrogate pair handling

func isUTF16SurrogateFirst(c int) bool {
	return c >= 0xD800 && c <= 0xDBFF
}

func isUTF16SurrogateSecond(c int) bool {
	return c >= 0xDC00 && c <= 0xDFFF
}

func surrogateToCodepoint(high, low rune) rune {
	return ((high - 0xD800) << 10) + (low - 0xDC00) + 0x10000
}

// isValidUnicodeCodepoint is PostgreSQL's is_valid_unicode_codepoint: zero
// is not a code point an escape may name.
func isValidUnicodeCodepoint(c int) bool {
	return c > 0 && c <= 0x10FFFF
}

// verifyUTF8 is pg_verifymbstr for a UTF8 database: a zero byte or an
// invalid sequence fails, reported without a position.
func verifyUTF8(s string) error {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == 0 || (r == utf8.RuneError && size == 1) {
			n := min(utf8LeadLen(s[i]), len(s)-i)
			var b strings.Builder
			for j := 0; j < n; j++ {
				if j > 0 {
					b.WriteByte(' ')
				}
				fmt.Fprintf(&b, "0x%02x", s[i+j])
			}
			return &scanError{
				msg:   fmt.Sprintf("invalid byte sequence for encoding \"UTF8\": %s", b.String()),
				code:  "22021",
				noPos: true,
			}
		}
		i += size
	}
	return nil
}

// finishUnicode completes a U&'...' string or U&"..." identifier whose
// closing quote ends at l.pos, as base_yylex (src/backend/parser/parser.c)
// does: it lexes the next token, takes UESCAPE and the string literal after
// it as the escape character, and de-escapes the text. A failure lexing the
// next token is reported first, since PostgreSQL meets it in the lookahead.
func (l *Lexer) finishUnicode(str string, ident bool) Token {
	if l.lookahead {
		if ident {
			return Token{Type: lex_IDENT, Str: str, Loc: l.start}
		}
		return Token{Type: lex_USCONST, Str: str, Loc: l.start}
	}
	end := l.pos
	escape := byte('\\')
	next := NewLexerRange(l.input, end, l.end)
	next.StandardConformingStrings = l.StandardConformingStrings
	next.BackslashQuote = l.BackslashQuote
	next.EscapeStringWarning = l.EscapeStringWarning
	next.lookahead = true
	tok := next.NextToken()
	if next.Err == nil && tok.Type == UESCAPE {
		tok = next.NextToken()
		switch {
		case next.Err != nil:
		case tok.Type != lex_SCONST:
			next.Err = fmt.Errorf("UESCAPE must be followed by a simple string literal")
		case len(tok.Str) != 1 || !isUescapeChar(tok.Str[0]):
			next.Err = fmt.Errorf("invalid Unicode escape character")
		default:
			escape = tok.Str[0]
			end = tok.End
		}
	}
	if next.Err != nil {
		l.pos = tok.End
		return l.fail(next.Err, tok.Loc)
	}
	l.pos = end

	decoded, off, err := decodeUnicodeString(str, escape)
	if err != nil {
		// str_udeescape points at the escape: its offset in the literal
		// after the three bytes of U&' or U&".
		return l.fail(err, l.start+3+off)
	}
	if ident {
		// It is truncated only now, after de-escaping, as base_yylex does
		// for UIDENT.
		return Token{Type: lex_IDENT, Str: truncateIdentifier(decoded), Loc: l.start}
	}
	return Token{Type: lex_USCONST, Str: decoded, Loc: l.start}
}

// isUescapeChar is check_uescapechar (parser.c): an escape character
// cannot be a hex digit, '+', a quote, or white space.
func isUescapeChar(c byte) bool {
	return !isHexDigit(c) && c != '+' && c != '\'' && c != '"' &&
		c != ' ' && c != '\t' && c != '\n' && c != '\r' && c != '\f' && c != '\v'
}

// decodeUnicodeString is str_udeescape (parser.c): it replaces each escape
// followed by four hex digits, or by '+' and six, with the code point, and
// a doubled escape with the escape itself, combining surrogate pairs. On
// failure it returns the byte offset in s that PostgreSQL points at.
func decodeUnicodeString(s string, escape byte) (string, int, error) {
	if strings.IndexByte(s, escape) < 0 {
		return s, 0, nil
	}
	invalidPair := func() error { return &scanError{msg: "invalid Unicode surrogate pair"} }
	var buf strings.Builder
	pairFirst := 0
	i := 0
	for i < len(s) {
		if s[i] != escape {
			if pairFirst != 0 {
				return "", i, invalidPair()
			}
			buf.WriteByte(s[i])
			i++
			continue
		}
		var c, n int
		switch {
		case i+1 < len(s) && s[i+1] == escape:
			if pairFirst != 0 {
				return "", i, invalidPair()
			}
			buf.WriteByte(escape)
			i += 2
			continue
		case hexDigitsAt(s, i+1, 4):
			c, n = hexInt(s[i+1:i+5]), 5
		case i+1 < len(s) && s[i+1] == '+' && hexDigitsAt(s, i+2, 6):
			c, n = hexInt(s[i+2:i+8]), 8
		default:
			return "", i, &scanError{msg: "invalid Unicode escape"}
		}
		if !isValidUnicodeCodepoint(c) {
			return "", i, &scanError{msg: "invalid Unicode escape value"}
		}
		if pairFirst != 0 {
			if !isUTF16SurrogateSecond(c) {
				return "", i, invalidPair()
			}
			c = int(surrogateToCodepoint(rune(pairFirst), rune(c)))
			pairFirst = 0
		} else if isUTF16SurrogateSecond(c) {
			return "", i, invalidPair()
		}
		if isUTF16SurrogateFirst(c) {
			pairFirst = c
		} else {
			buf.WriteRune(rune(c))
		}
		i += n
	}
	if pairFirst != 0 {
		return "", len(s), invalidPair()
	}
	return buf.String(), 0, nil
}

// hexDigitsAt reports whether s holds n hex digits from offset i.
func hexDigitsAt(s string, i, n int) bool {
	if i+n > len(s) {
		return false
	}
	for j := i; j < i+n; j++ {
		if !isHexDigit(s[j]) {
			return false
		}
	}
	return true
}

// hexInt reads a run of hex digits.
func hexInt(s string) int {
	v := 0
	for i := 0; i < len(s); i++ {
		v = v*16 + hexValue(s[i])
	}
	return v
}
