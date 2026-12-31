package parser

// Segment represents one top-level SQL statement extracted from a source string.
//
// Text is the raw substring of the input from ByteStart (inclusive) to
// ByteEnd (exclusive). It is NOT trimmed — leading/trailing whitespace and
// comments are preserved verbatim. The trailing `;` delimiter (if present)
// is NOT part of Text or ByteEnd; it lives between this segment's ByteEnd
// and the next segment's ByteStart.
type Segment struct {
	Text      string // the raw text of the statement (no trailing semicolon)
	ByteStart int    // inclusive start byte offset in the original source
	ByteEnd   int    // exclusive end byte offset; points AT the trailing ; if present, otherwise at len(input)
}

// Empty reports whether the segment contains no meaningful SQL content —
// that is, only whitespace and comments. It works by re-lexing Text and
// checking whether the first token is tokEOF.
//
// Split returns empty segments; a caller that parses or executes statements
// skips them.
func (s Segment) Empty() bool {
	return NewLexer(s.Text).NextToken().Type == tokEOF
}

// constructKind says what closes a construct that Split is inside.
type constructKind int

const (
	noConstruct constructKind = iota
	// constructDeclare is a DECLARE section; the BEGIN of its block closes it.
	constructDeclare
	// constructBody holds statements; an END that starts a statement closes it.
	constructBody
	// constructHeader is a FOR or a WHILE up to its DO or LOOP.
	constructHeader
	// constructUntil is a REPEAT from its UNTIL; the END after the condition
	// closes it.
	constructUntil
	// constructCase is a CASE expression; an END after a value closes it.
	constructCase
)

// construct is an open construct. holdsBody is that of the statement it is in.
type construct struct {
	kind      constructKind
	holdsBody bool
}

// Split extracts top-level SQL statements from input.
//
// The returned slice contains one Segment per delimiter-separated chunk,
// including the chunks that hold no statement — a lone semicolon, whitespace,
// a comment, or comment-only text after the last `;` — which Segment.Empty
// reports. A caller that accounts for every delimiter (Bytebase's execution
// log) needs them; a caller that parses or executes statements skips them.
//
// Split is infallible — it always returns a result, even for malformed
// input. Lexing errors are suppressed internally; callers who need them
// should use NewLexer(input).Errors() directly.
//
// Split correctly handles:
//   - Single-quoted strings with doubled-quote and \ escapes
//   - Double-quoted identifiers with "" escape
//   - $$...$$ dollar strings
//   - X'...' hex literals
//   - Line comments (-- and //) and block comments (/* */)
//   - Snowflake Scripting blocks, nested and with DECLARE, and the control flow
//     in them. BEGIN, END, IF, REPEAT and the like are scripting only where a
//     statement starts; elsewhere they are names or functions
//     (https://docs.snowflake.com/en/developer-guide/snowflake-scripting/blocks)
//   - Bodies that are blocks (CREATE TASK/PROCEDURE/FUNCTION ... AS BEGIN ... END;)
//
// Split does NOT handle:
//   - IF/FOR/WHILE/REPEAT/CASE at top level (these are only valid inside a BEGIN..END body)
//   - DELIMITER directive (MySQL-specific, not used in Snowflake)
func Split(input string) []Segment {
	if len(input) == 0 {
		return nil
	}

	// Single-quoted strings span newlines in every lexer (see NewLexer), so a
	// multi-line single-quoted routine body ('class Foo { ...; ... }' spanning
	// several lines, a Java / JS / SQL handler) tokenizes as ONE string and a
	// ';' on a continuation line inside it does NOT read as a statement
	// terminator.
	l := newSplitLexer(input)
	var segments []Segment
	stmtStart := 0

	var open []construct
	push := func(kind constructKind, holdsBody bool) {
		open = append(open, construct{kind, holdsBody})
	}
	top := func() constructKind {
		if len(open) == 0 {
			return noConstruct
		}
		return open[len(open)-1].kind
	}

	starts := true     // whether the next token starts a statement
	holdsBody := false // whether the statement can have a block for a body
	parens := 0        // the parentheses open in the statement
	prev := tokEOF
	takesStatement := false      // whether prev is :=, DEFAULT or the ASYNC of a child job
	parenHoldsStatement := false // whether prev is the ( of r := (...) or ASYNC (...)
	startStatement := func() { starts, parens = true, 0 }

	tok := l.NextToken()
	for tok.Type != tokEOF {
		next := l.NextToken()
		started := starts && next.Type != int(':') // loop := 1 assigns a variable
		starts = false
		if started {
			holdsBody = tok.Type == kwCREATE || tok.Type == kwALTER || tok.Type == kwWITH
			if prev == kwBEGIN && tokIsWord(tok, "ATOMIC") {
				startStatement() // BEGIN ATOMIC <statement>
			}
		}
		if tok.Type == kwPROCEDURE && top() == constructDeclare {
			holdsBody = true // <name> PROCEDURE ... AS BEGIN
		}
		inBlock := top() != noConstruct && top() != constructDeclare

		switch tok.Type {
		case int(';'):
			// No expression holds a `;`, so a CASE still open is a mistake.
			for top() == constructCase {
				open = open[:len(open)-1]
			}
			if len(open) == 0 {
				// The segment stops before the `;`; the next starts after it.
				segments = append(segments, Segment{
					Text:      input[stmtStart:tok.Loc.Start],
					ByteStart: stmtStart,
					ByteEnd:   tok.Loc.Start,
				})
				stmtStart = tok.Loc.End
			}
			startStatement()
		case tokFlow:
			// Any statement can follow in a result pipe.
			if parens == 0 {
				startStatement()
			}
		case int('('):
			parens++
		case int(')'):
			parens--
		case kwSELECT:
			// An AS of the query names a column or a table.
			holdsBody = holdsBody && parens > 0
		case kwBEGIN, kwDECLARE:
			// ALTER ALERT ... MODIFY ACTION BEGIN has no AS.
			isBody := holdsBody && parens == 0 && (prev == kwAS || prev == kwACTION) ||
				parenHoldsStatement && startsBlockStatement(next)
			switch {
			case !started && !isBody:
				// A name.
			case tok.Type == kwDECLARE:
				push(constructDeclare, holdsBody)
				startStatement()
			case isTCLBeginFollower(next):
				// A transaction.
			case started && top() == constructDeclare:
				open[len(open)-1].kind = constructBody
				startStatement()
			default:
				push(constructBody, holdsBody)
				startStatement()
			}
		case kwIF:
			if started && inBlock {
				push(constructBody, false)
			}
		case kwSCRIPT_REPEAT:
			if started && inBlock {
				push(constructBody, false)
				startStatement()
			}
		case kwFOR, kwSCRIPT_WHILE:
			if started && inBlock {
				push(constructHeader, false)
			}
		case kwDO, kwSCRIPT_LOOP:
			switch {
			case top() == constructHeader && parens == 0:
				open[len(open)-1].kind = constructBody
				startStatement()
			case tok.Type == kwSCRIPT_LOOP && started && inBlock:
				push(constructBody, false)
				startStatement()
			}
		case kwSCRIPT_UNTIL:
			if started && top() == constructBody {
				open[len(open)-1].kind = constructUntil
			}
		case kwCASE:
			switch {
			case prev == kwEND:
				// END CASE.
			case started && inBlock:
				push(constructBody, false)
			default:
				push(constructCase, holdsBody)
			}
		case kwTHEN, kwELSE:
			if top() != constructCase {
				startStatement()
			}
		case kwEND:
			kind := top()
			if kind == constructBody && started ||
				kind == constructUntil && prev == int(')') && parens == 0 ||
				kind == constructCase && !valueFollows(prev) {
				holdsBody = open[len(open)-1].holdsBody
				open = open[:len(open)-1]
			}
		}
		parenHoldsStatement = top() != noConstruct && tok.Type == int('(') && takesStatement
		takesStatement = prev == int(':') && tok.Type == int('=') || tok.Type == kwDEFAULT ||
			tokIsWord(tok, "ASYNC") && (started || takesStatement)
		prev, tok = tok.Type, next
	}

	// Trailing segment — whatever remains after the last `;` (or the whole
	// input if there was no `;`). ByteEnd is len(input) in this case.
	if stmtStart < len(input) {
		segments = append(segments, Segment{
			Text:      input[stmtStart:],
			ByteStart: stmtStart,
			ByteEnd:   len(input),
		})
	}

	return segments
}

// isTCLBeginFollower reports whether tok, right after a BEGIN that starts a
// statement, makes it start a transaction rather than a block.
//
// TCL forms: BEGIN;, BEGIN TRANSACTION, BEGIN WORK, BEGIN NAME <id>, BEGIN EOF
func isTCLBeginFollower(tok Token) bool {
	switch tok.Type {
	case int(';'), tokEOF, kwTRANSACTION, kwWORK, kwNAME:
		return true
	}
	return false
}

// startsBlockStatement reports whether tok, after ( BEGIN, starts a statement of
// a block. After a column named BEGIN, the expression goes on instead.
func startsBlockStatement(tok Token) bool {
	switch tok.Type {
	case kwIS, kwAND, kwOR, kwNOT, kwIN, kwBETWEEN, kwLIKE, kwILIKE, kwRLIKE, kwCOLLATE:
		return false
	}
	return (isNameToken(tok.Type) || tok.Type >= kwABORT) && !tokIsWord(tok, "REGEXP")
}

// valueFollows reports whether an expression needs a value after a token of
// type prev, so that an END there is a name.
func valueFollows(prev int) bool {
	switch prev {
	case int(')'), int(']'), int('}'):
		return false
	case kwCASE, kwWHEN, kwTHEN, kwELSE, kwAND, kwOR, kwNOT:
		return true
	}
	return prev < tokInt || prev >= tokDoubleColon && prev <= tokBang
}
