package parser

import "strings"

// Segment represents a portion of SQL text delimited by top-level semicolons.
type Segment struct {
	Text      string // the raw text of this segment (without trailing semicolon)
	ByteStart int    // byte offset of start in original sql
	ByteEnd   int    // byte offset of end (exclusive) in original sql
}

// Empty returns true if the segment contains only whitespace and comments.
func (s Segment) Empty() bool {
	t := s.Text
	i := 0
	for i < len(t) {
		b := t[i]
		// Skip whitespace.
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
			i++
			continue
		}
		// Skip -- line comments (MySQL requires space/tab/newline after --).
		if isDashComment(t, i) {
			i = skipDashComment(t, i)
			continue
		}
		// Skip # line comments.
		if b == '#' {
			i = skipHashComment(t, i)
			continue
		}
		// Skip block comments, but NOT conditional comments /*!...*/ or /*M!...*/.
		// Conditional comments contain executable SQL — segment is not empty.
		if b == '/' && i+1 < len(t) && t[i+1] == '*' {
			// A comment MariaDB skips unread is a comment; one that never closes
			// keeps the segment, so the lexer reports it.
			if skippedComment(t, i) {
				end := skippedCommentEnd(t, i)
				if end < 0 {
					return false
				}
				i = end
				continue
			}
			if _, ok := execOpener(t, i); ok {
				return false
			}
			// An unterminated block comment (no closing */ before EOF) is malformed
			// input, not empty whitespace: keep the segment so the lexer surfaces a
			// clean "unterminated comment" error instead of Split silently dropping it.
			if !blockCommentTerminated(t, i) {
				return false
			}
			prev := i
			i = skipBlockCommentMySQL(t, i)
			if i == prev {
				return false
			}
			continue
		}
		// Found a non-whitespace, non-comment character.
		return false
	}
	return true
}

// blockCommentTerminated reports whether the block comment starting at i has a
// closing "*/" before the end of sql.
func blockCommentTerminated(sql string, i int) bool {
	i += 2 // skip /*
	for i < len(sql) {
		if sql[i] == '*' && i+1 < len(sql) && sql[i+1] == '/' {
			return true
		}
		i++
	}
	return false
}

// isIdentByte returns true if b is a valid identifier byte [a-zA-Z0-9_].
func isIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// matchWord performs a case-insensitive keyword match at position i in sql,
// ensuring word boundaries on both sides. kw must be uppercase.
func matchWord(sql string, i int, kw string) bool {
	// Check left boundary: must be start of string or non-ident byte.
	if i > 0 && isIdentByte(sql[i-1]) {
		return false
	}
	// Check length.
	if i+len(kw) > len(sql) {
		return false
	}
	// Case-insensitive compare.
	for j := 0; j < len(kw); j++ {
		c := sql[i+j]
		// Uppercase the byte.
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c != kw[j] {
			return false
		}
	}
	// Check right boundary: must be end of string or non-ident byte.
	if i+len(kw) < len(sql) && isIdentByte(sql[i+len(kw)]) {
		return false
	}
	return true
}

// skipToEndOfWord advances past identifier bytes starting at position i.
func skipToEndOfWord(sql string, i int) int {
	for i < len(sql) && isIdentByte(sql[i]) {
		i++
	}
	return i
}

// skipWhitespace skips spaces, tabs, and newlines (NOT comments).
func skipWhitespace(sql string, i int) int {
	for i < len(sql) {
		b := sql[i]
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
			i++
		} else {
			break
		}
	}
	return i
}

// nextWordAfter skips whitespace after pos, reads the next word, and returns it uppercase.
// Returns "" if no word follows.
func nextWordAfter(sql string, pos int) string {
	j := skipWhitespace(sql, pos)
	if j >= len(sql) || !isIdentByte(sql[j]) {
		return ""
	}
	start := j
	j = skipToEndOfWord(sql, j)
	// Uppercase the word.
	word := make([]byte, j-start)
	for k := start; k < j; k++ {
		c := sql[k]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		word[k-start] = c
	}
	return string(word)
}

// prevWord finds the last word before position i (skipping trailing whitespace backwards)
// and returns it uppercase. Returns "" if no word is found.
func prevWord(sql string, i int) string {
	// Skip whitespace backwards.
	j := i - 1
	for j >= 0 {
		b := sql[j]
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
			j--
		} else {
			break
		}
	}
	if j < 0 || !isIdentByte(sql[j]) {
		return ""
	}
	end := j + 1
	for j >= 0 && isIdentByte(sql[j]) {
		j--
	}
	start := j + 1
	word := make([]byte, end-start)
	for k := start; k < end; k++ {
		c := sql[k]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		word[k-start] = c
	}
	return string(word)
}

// matchDelimiter returns true if sql[i:] starts with the given delimiter string.
func matchDelimiter(sql string, i int, delim string) bool {
	if i+len(delim) > len(sql) {
		return false
	}
	return sql[i:i+len(delim)] == delim
}

// nextNonSpaceChar returns the next non-whitespace character after pos, or 0 if none.
func nextNonSpaceChar(sql string, pos int) byte {
	j := skipWhitespace(sql, pos)
	if j >= len(sql) {
		return 0
	}
	return sql[j]
}

// caseNeedsOperand reports whether END at this point in a CASE expression
// is a name. In sql_yacc.yy (simple_expr, when_list), the closing END
// follows a complete result expression. Skip comments between tokens by
// looking at the end of the last significant token.
func caseNeedsOperand(sql string, end int) bool {
	switch sql[end-1] {
	case '.':
		// A decimal literal like 1. can precede the closing END.
		j := end - 1
		for j > 0 && sql[j-1] >= '0' && sql[j-1] <= '9' {
			j--
		}
		return j == end-1 || j > 0 && isIdentByte(sql[j-1])
	case '@', '(', ',', '=', '<', '>', '!', '~', '+', '-', '*', '/', '%', '&', '|', '^':
		return true
	}
	word := prevWord(sql, end)
	switch word {
	case "CASE", "WHEN", "THEN", "ELSE", "SELECT", "AS", "AND", "OR", "XOR", "NOT",
		"BETWEEN", "LIKE", "REGEXP", "RLIKE", "DIV", "MOD":
		// A qualified identifier or user variable can itself spell a keyword.
		start := end - len(word)
		return start == 0 || sql[start-1] != '.' && sql[start-1] != '@'
	}
	return false
}

// Split splits SQL text into segments at top-level semicolons.
// It is a pure lexical scanner that does not parse SQL, so it works
// on both valid and invalid SQL. Segments do NOT include the trailing
// semicolon delimiter. A segment holding no statement (a lone delimiter,
// or only whitespace and comments before one or at the end of the input)
// is returned too, and its Empty reports true, so a caller can account for
// every delimiter; callers that want statements skip it. The whitespace and
// comments before a DELIMITER directive belong to no segment. Returns nil
// for empty input.
func Split(sql string) []Segment {
	if len(sql) == 0 {
		return nil
	}

	var segments []Segment
	stmtStart := 0
	i := 0
	depth := 0   // compound block nesting depth
	delim := ";" // active delimiter
	// An expression can contain nested CASE expressions but no statements.
	// Remember the outermost one's depth until its matching END.
	caseExprDepth := 0
	caseTokenEnd := 0 // end of the last non-comment token in a CASE expression
	// A statement may start after a delimiter, label or block opener.
	// Whitespace and comments preserve that position.
	atStmtStart := true
	// Track the routine parameter list so BEGIN and IF after it can open
	// the body: -1 outside a header, 0 before '(', then the paren depth.
	routineHeaderParen := -1
	// inRoutineChars is true right after a CREATE PROCEDURE's parameter list ')'
	// while scanning optional routine characteristics (DETERMINISTIC, COMMENT
	// '...', SQL SECURITY ..., etc.) before the body begins.
	inRoutineChars := false
	// beforeFunctionBody is true from a CREATE FUNCTION's FUNCTION to its body. The
	// body is a compound statement or a RETURN, so past the parameter list the
	// first BEGIN or IF ahead of a RETURN opens the body.
	beforeFunctionBody := false
	// The DECLARE section of a package body can itself contain routines.
	inPackage := false
	expectCharString := false
	// setTarget is where the statement SET STATEMENT ... FOR wraps starts, the innermost one
	// when they nest, -1 before one.
	setTarget := -1

	for i < len(sql) {
		// Check for DELIMITER directive (only at statement-start position).
		// Require DELIMITER followed by whitespace to distinguish from labels
		// like "delimiter: LOOP".
		if atStmtStart && matchWord(sql, i, "DELIMITER") {
			j := skipToEndOfWord(sql, i)
			if j < len(sql) && (sql[j] == ' ' || sql[j] == '\t') {
				j = skipWhitespace(sql, j)
				delimStart := j
				for j < len(sql) && sql[j] != '\n' && sql[j] != '\r' {
					j++
				}
				delimEnd := j
				for delimEnd > delimStart && (sql[delimEnd-1] == ' ' || sql[delimEnd-1] == '\t') {
					delimEnd--
				}
				if delimEnd > delimStart {
					delim = sql[delimStart:delimEnd]
				}
				if j < len(sql) && sql[j] == '\r' {
					j++
				}
				if j < len(sql) && sql[j] == '\n' {
					j++
				}
				i = j
				stmtStart = i
				setTarget = -1
				atStmtStart = true
				routineHeaderParen = -1
				inPackage = false
				inRoutineChars = false
				beforeFunctionBody = false
				expectCharString = false
				continue
			}
		}

		b := sql[i]

		// Whitespace and comments preserve the previous token in a CASE
		// expression and leave routine characteristics open.
		significant := b != ' ' && b != '\t' && b != '\r' && b != '\n' &&
			!(b == '/' && i+1 < len(sql) && sql[i+1] == '*') && !isDashComment(sql, i) && b != '#'

		// While scanning optional CREATE PROCEDURE characteristics between ')'
		// and the routine body, keep atStmtStart=true across characteristic
		// keywords and COMMENT string literals so a bare IF body opens cleanly.
		if inRoutineChars && significant {
			if expectCharString && (b == '\'' || b == '"') {
				if b == '\'' {
					i = skipSingleQuoteMySQL(sql, i)
				} else {
					i = skipDoubleQuoteMySQL(sql, i)
				}
				expectCharString = false
				atStmtStart = true
				continue
			}
			expectCharString = false
			if end, isComment, ok := matchRoutineCharWord(sql, i); ok {
				expectCharString = isComment
				atStmtStart = true
				i = end
				continue
			}
			inRoutineChars = false
		}

		// A function's RETURNS clause separates its body from the parameter list.
		atBodyStart := atStmtStart || beforeFunctionBody && depth == 0 && routineHeaderParen < 0
		switch {
		// Single-quoted string — non-stmt-start after.
		case b == '\'':
			i = skipSingleQuoteMySQL(sql, i)
			atStmtStart = false

		// Double-quoted string (MySQL treats as string literal).
		case b == '"':
			i = skipDoubleQuoteMySQL(sql, i)
			atStmtStart = false

		// Backtick-quoted identifier.
		case b == '`':
			i = skipBacktick(sql, i)
			atStmtStart = false

		// Block comment: transparent to atStmtStart.
		case b == '/' && i+1 < len(sql) && sql[i+1] == '*':
			i = skipBlockCommentMySQL(sql, i)

		// Dash line comment: transparent to atStmtStart.
		case isDashComment(sql, i):
			i = skipDashComment(sql, i)

		// Hash line comment: transparent to atStmtStart.
		case b == '#':
			i = skipHashComment(sql, i)

		// BEGIN can be an unquoted name. It opens a block only at a
		// statement position (MySQL sql/sql_yacc.yy, sp_unlabeled_block).
		// BEGIN WORK, a lone BEGIN and XA BEGIN start transactions.
		case (b == 'b' || b == 'B') && matchWord(sql, i, "BEGIN"):
			endOfWord := skipToEndOfWord(sql, i)
			next := nextWordAfter(sql, endOfWord)
			prev := prevWord(sql, i)
			after := nextNonSpaceChar(sql, endOfWord)
			// Package routines can start after a return type or AS at
			// the package's outer level (CREATE PACKAGE BODY).
			isCompound := (atBodyStart || inPackage && depth == 1) && next != "WORK" && prev != "XA" && after != ';' && after != 0
			if isCompound {
				beforeFunctionBody = false
				depth++
				atStmtStart = true
			} else {
				atStmtStart = false
			}
			i = endOfWord
			// BEGIN NOT ATOMIC: the block's first statement follows ATOMIC, whatever
			// comments stand between the three words.
			if isCompound {
				j := skipSpaceAndComments(sql, i)
				if matchWord(sql, j, "NOT") {
					k := skipSpaceAndComments(sql, skipToEndOfWord(sql, j))
					if matchWord(sql, k, "ATOMIC") {
						i = skipToEndOfWord(sql, k)
					}
				}
			}

		// FOR — SET STATEMENT ... FOR takes a whole statement, so what follows it is at
		// stmt-start: `SET STATEMENT a = 1 FOR IF b THEN c; END IF`. Elsewhere the next word
		// is no IF: FOR EACH ROW, FOR UPDATE. FOR name IN opens MariaDB's FOR loop, which
		// END FOR closes, wherever it stands: a routine's body after its RETURNS or its
		// characteristics is no position atStmtStart knows. No other FOR is followed by a
		// name and IN.
		case (b == 'f' || b == 'F') && matchWord(sql, i, "FOR") && !inLexerIdent(sql, i, i+3):
			if prevWord(sql, i) != "END" && forLoopFollows(sql, skipToEndOfWord(sql, i)) {
				depth++
				atStmtStart = false
			} else {
				atStmtStart = true
				// The last such FOR, so nested wrappers end at the innermost statement.
				if depth == 0 {
					setTarget = skipToEndOfWord(sql, i)
				}
			}
			i = skipToEndOfWord(sql, i)

		// PROCEDURE or FUNCTION in a CREATE [OR REPLACE] [DEFINER = ...] header —
		// enter the routine header so the body position after the parameter
		// list is known (including SHOW CREATE PROCEDURE output and SET
		// STATEMENT ... FOR). Non-CREATE statements and identifiers named
		// "procedure" elsewhere are excluded by createsPackage(head).
		case (b == 'p' || b == 'P') && matchWord(sql, i, "PROCEDURE"),
			(b == 'f' || b == 'F') && matchWord(sql, i, "FUNCTION"):
			endOfWord := skipToEndOfWord(sql, i)
			head := sql[stmtStart:i]
			if setTarget > stmtStart && startsWithWord(sql[stmtStart:setTarget], "SET") {
				head = sql[setTarget:i]
			}
			if depth == 0 && routineHeaderParen < 0 && !packageInLongerToken(sql, i, endOfWord) && createsPackage(head) {
				routineHeaderParen = 0
				beforeFunctionBody = b == 'f' || b == 'F'
			}
			atStmtStart = false
			i = endOfWord

		// PACKAGE as the object of CREATE [OR REPLACE] [DEFINER = user] opens MariaDB's
		// package, which its END closes: the ';' after each routine it lists do not end
		// it. Anywhere else PACKAGE is a word (DROP PACKAGE, a column named package).
		case (b == 'p' || b == 'P') && matchWord(sql, i, "PACKAGE"):
			// A PACKAGE that touches an @, a dot or another byte of a name is part of a
			// longer token, a definer's host such as root@package or root@foo.package.
			// Under SET STATEMENT ... FOR, the head is the wrapped statement's.
			head := sql[stmtStart:i]
			if setTarget > stmtStart && startsWithWord(sql[stmtStart:setTarget], "SET") {
				head = sql[setTarget:i]
			}
			if depth == 0 && !packageInLongerToken(sql, i, i+len("PACKAGE")) && createsPackage(head) {
				inPackage = true
				depth++
			}
			atStmtStart = false
			i = skipToEndOfWord(sql, i)

		// IF — compound flow-control iff at stmt-start and not preceded by END.
		// atStmtStart encodes MySQL's yacc grammar-position disambiguation:
		// IF in expression context (after '=', ',', '(', keywords like DROP/
		// CREATE/SELECT/SET) is a function or DDL modifier, not a compound.
		case (b == 'i' || b == 'I') && matchWord(sql, i, "IF"):
			endOfWord := skipToEndOfWord(sql, i)
			prev := prevWord(sql, i)
			if prev != "END" && atBodyStart {
				depth++
				beforeFunctionBody = false
			}
			// After IF the next tokens form either the condition expression
			// (compound) or the argument list (function) — either way, the
			// immediately following content is expression context.
			atStmtStart = false
			i = endOfWord

		// Oracle mode allows PROCEDURE p AS BEGIN (no parameter list)
		// and PROCEDURE p() IS BEGIN. AS in SELECT ... AS begin is an alias.
		case (atStmtStart || routineHeaderParen == 0) && (matchWord(sql, i, "AS") || matchWord(sql, i, "IS")):
			routineHeaderParen = -1
			atStmtStart = true
			i = skipToEndOfWord(sql, i)

		case (b == 'r' || b == 'R') && matchWord(sql, i, "RETURN"):
			// RETURN right after the parameter list introduces an Oracle-mode
			// return type. After RETURNS type it begins the return expression.
			beforeFunctionBody = beforeFunctionBody && atStmtStart
			atStmtStart = false
			i = skipToEndOfWord(sql, i)

		// EACH ROW in a trigger: its body follows, so an IF there is the compound one.
		case (b == 'e' || b == 'E') && matchWord(sql, i, "EACH"):
			i = skipTriggerOrder(sql, skipToEndOfWord(sql, i))
			atStmtStart = true

		// HANDLER FOR in a block: the handler's statement follows its conditions,
		// so an IF there is the compound one.
		case (b == 'h' || b == 'H') && depth > 0 && matchWord(sql, i, "HANDLER"):
			i = skipHandlerConditions(sql, skipToEndOfWord(sql, i))
			atStmtStart = true

		// CASE — always paired with END (expr form) or END CASE (stmt form).
		case (b == 'c' || b == 'C') && matchWord(sql, i, "CASE"):
			endOfWord := skipToEndOfWord(sql, i)
			if prevWord(sql, i) != "END" {
				depth++
				if !atBodyStart && caseExprDepth == 0 {
					caseExprDepth = depth
				}
			}
			atStmtStart = false
			i = endOfWord

		// WHILE / LOOP — opener unless preceded by END (end-WHILE / end-LOOP).
		case (b == 'w' || b == 'W') && matchWord(sql, i, "WHILE"):
			endOfWord := skipToEndOfWord(sql, i)
			if prevWord(sql, i) != "END" {
				depth++
			}
			atStmtStart = false
			i = endOfWord

		case (b == 'l' || b == 'L') && matchWord(sql, i, "LOOP"):
			endOfWord := skipToEndOfWord(sql, i)
			if prevWord(sql, i) != "END" {
				depth++
			}
			// LOOP keyword introduces the loop body (stmt-start), unless
			// this is END LOOP (closer) or the `LOOP(...)` function (rare).
			if prevWord(sql, i) != "END" && nextNonSpaceChar(sql, endOfWord) != '(' {
				atStmtStart = true
			} else {
				atStmtStart = false
			}
			i = endOfWord

		// REPEAT — opener unless preceded by END or followed by '(' (function).
		case (b == 'r' || b == 'R') && matchWord(sql, i, "REPEAT"):
			endOfWord := skipToEndOfWord(sql, i)
			prev := prevWord(sql, i)
			if prev != "END" && nextNonSpaceChar(sql, endOfWord) != '(' {
				depth++
				atStmtStart = true
			} else {
				atStmtStart = false
			}
			i = endOfWord

		// END — close a compound opener. atStmtStart stays false because the
		// token after END is either an end-label, IF/CASE/WHILE/LOOP/REPEAT
		// (the compound-close suffix), or the next token in a statement.
		case (b == 'e' || b == 'E') && matchWord(sql, i, "END"):
			endOfWord := skipToEndOfWord(sql, i)
			// In sql_yacc.yy a block ends where another statement could
			// start. The exceptions are an expression's CASE ... END
			// and REPEAT ... UNTIL expr END REPEAT. Elsewhere END can
			// name a column, variable or alias, even inside a routine.
			// An empty package specification can end right after its name.
			var closes bool
			if caseExprDepth != 0 {
				closes = !caseNeedsOperand(sql, caseTokenEnd)
			} else {
				closes = (atStmtStart || inPackage && depth == 1 || nextWordAfter(sql, endOfWord) == "REPEAT") && prevWord(sql, i) != "XA"
			}
			if depth > 0 && closes {
				if depth == caseExprDepth {
					caseExprDepth = 0
				}
				depth--
			}
			atStmtStart = false
			i = endOfWord

		// THEN and ELSE introduce statements except in a CASE expression.
		case (b == 't' || b == 'T') && matchWord(sql, i, "THEN"):
			i = skipToEndOfWord(sql, i)
			atStmtStart = caseExprDepth == 0
		case (b == 'e' || b == 'E') && matchWord(sql, i, "ELSE"):
			i = skipToEndOfWord(sql, i)
			atStmtStart = caseExprDepth == 0
		case (b == 'e' || b == 'E') && matchWord(sql, i, "ELSEIF"):
			i = skipToEndOfWord(sql, i)
			atStmtStart = false // ELSEIF is followed by its own condition expr
		case (b == 'd' || b == 'D') && matchWord(sql, i, "DO"):
			i = skipToEndOfWord(sql, i)
			// A standalone DO takes an expression. WHILE ... DO takes statements.
			atStmtStart = !atStmtStart
		case (b == 'u' || b == 'U') && matchWord(sql, i, "UNTIL"):
			i = skipToEndOfWord(sql, i)
			atStmtStart = false // UNTIL is followed by its predicate expr

		default:
			// Delimiter match — segment split at top level.
			if depth == 0 && matchDelimiter(sql, i, delim) {
				seg := Segment{
					Text:      sql[stmtStart:i],
					ByteStart: stmtStart,
					ByteEnd:   i,
				}
				segments = append(segments, seg)
				i += len(delim)
				stmtStart = i
				setTarget = -1
				atStmtStart = true
				routineHeaderParen = -1
				inPackage = false
				inRoutineChars = false
				beforeFunctionBody = false
				expectCharString = false
				continue
			}
			// Track the CREATE PROCEDURE parameter list. Nested type parens
			// (DECIMAL(10,2)) balance out; when the header's own '(' closes, the
			// body (or optional routine characteristics) follows at a
			// statement-start position.
			if routineHeaderParen >= 0 {
				switch b {
				case '(':
					routineHeaderParen++
				case ')':
					if routineHeaderParen > 0 {
						routineHeaderParen--
						if routineHeaderParen == 0 {
							routineHeaderParen = -1
							inRoutineChars = true
							atStmtStart = true
							i++
							continue
						}
					}
				}
			}
			// Single character classification.
			switch b {
			case ';':
				atStmtStart = true
			case ':':
				atStmtStart = true
			case ' ', '\t', '\r', '\n':
				// whitespace — transparent to atStmtStart
			default:
				atStmtStart = false
			}
			i++
		}
		if caseExprDepth != 0 && significant {
			caseTokenEnd = i
		}
	}

	// Trailing content after the last delimiter.
	if stmtStart < len(sql) {
		seg := Segment{
			Text:      sql[stmtStart:],
			ByteStart: stmtStart,
			ByteEnd:   len(sql),
		}
		segments = append(segments, seg)
	}

	if len(segments) == 0 {
		return nil
	}
	return segments
}

// createsPackage reports whether head, the text of a statement up to a PACKAGE, PROCEDURE or
// FUNCTION, is the head of its CREATE: CREATE, OR REPLACE, and a definer, CURRENT_USER[()],
// CURRENT_ROLE[()] or user[@host], a name bare or quoted. Comments may stand anywhere between
// the words.
//
// Ref: create_routine's sp_handler_package_spec and sp_handler_package_body arms, and
// definer_opt, in MariaDB 11.8 sql/sql_yacc.yy.
func createsPackage(head string) bool {
	toks := packageHeadTokens(head)
	if toks == nil {
		return false
	}
	at := func(i int, word string) bool { return i < len(toks) && strings.EqualFold(toks[i], word) }
	i := 0
	if !at(i, "CREATE") {
		return false
	}
	i++
	if at(i, "OR") {
		if !at(i+1, "REPLACE") {
			return false
		}
		i += 2
	}
	if at(i, "DEFINER") {
		i++
		if at(i, "=") {
			i++
		}
		switch {
		case at(i, "CURRENT_USER") || at(i, "CURRENT_ROLE"):
			i++
			if at(i, "(") && at(i+1, ")") {
				i += 2
			}
		case i < len(toks) && toks[i] != "@" && toks[i] != "=" && toks[i] != "(" && toks[i] != ")":
			i++
			// user@host, or user@ with the host empty, as mariadb:11.8.8 reads root@.
			if at(i, "@") {
				i++
				if i < len(toks) {
					i++
				}
			}
		default:
			return false
		}
	}
	// AGGREGATE, which only a FUNCTION follows.
	if at(i, "AGGREGATE") {
		i++
	}
	return i == len(toks)
}

// maxPackageHeadTokens is the most tokens a CREATE PACKAGE or FUNCTION head holds:
// CREATE OR REPLACE DEFINER = user @ host AGGREGATE, nine.
const maxPackageHeadTokens = 9

// packageHeadTokens cuts a statement's head into words, quoted names and strings, and the
// characters @ = ( ), dropping whitespace and comments and reading an executable comment's
// text as the lexer does. It returns nil for anything else, which no CREATE PACKAGE head
// holds: a first word other than CREATE, more tokens than maxPackageHeadTokens, or another
// character. It stops there, so a statement that names package many times is not scanned
// again from its start at each one.
func packageHeadTokens(head string) []string {
	var toks []string
	// execClose is where the executable comment being read closes, -1 outside one. Executable
	// comments do not nest: an opener inside one is dropped, as the lexer drops it.
	execClose := -1
	i := 0
	for i < len(head) {
		if len(toks) > maxPackageHeadTokens || (len(toks) == 1 && !strings.EqualFold(toks[0], "CREATE")) {
			return nil
		}
		if i == execClose {
			i += 2
			execClose = -1
			continue
		}
		c := head[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case isDashComment(head, i):
			i = skipDashComment(head, i)
		case c == '#':
			i = skipHashComment(head, i)
		case c == '/' && i+1 < len(head) && head[i+1] == '*':
			bodyStart, ok := execOpener(head, i)
			switch {
			case !ok:
				// An ordinary comment, or a versioned one the server skips.
				i = skipBlockCommentMySQL(head, i)
			case execClose >= 0:
				i = bodyStart
			default:
				// The server reads the text of /*! ... */ and /*M! ... */ as the statement's.
				end, closed := skipExecutableComment(head, i)
				execClose = len(head)
				if closed {
					execClose = end - 2
				}
				i = bodyStart
			}
		case c == '\'':
			j := skipSingleQuoteMySQL(head, i)
			toks = append(toks, head[i:j])
			i = j
		case c == '"':
			j := skipDoubleQuoteMySQL(head, i)
			toks = append(toks, head[i:j])
			i = j
		case c == '`':
			j := skipBacktick(head, i)
			toks = append(toks, head[i:j])
			i = j
		case c == '@' || c == '=' || c == '(' || c == ')':
			toks = append(toks, string(c))
			i++
		case isPackageHeadIdentByte(c):
			j := i
			for j < len(head) && isPackageHeadIdentByte(head[j]) && j != execClose {
				j++
			}
			toks = append(toks, head[i:j])
			i = j
		default:
			return nil
		}
	}
	if len(toks) > maxPackageHeadTokens {
		return nil
	}
	return toks
}

// startsWithWord reports whether text's first word, after whitespace and comments, is word.
func startsWithWord(text, word string) bool {
	return matchWord(text, skipSpaceAndComments(text, 0), word)
}

// packageInLongerToken reports whether sql[start:end], a PACKAGE, is part of a longer name or
// account in the lexer's alphabet.
func packageInLongerToken(sql string, start, end int) bool {
	return (start > 0 && (sql[start-1] == '@' || isPackageHeadIdentByte(sql[start-1]))) ||
		(end < len(sql) && isPackageHeadIdentByte(sql[end]))
}

// isPackageHeadIdentByte reports a byte of an unquoted name or host as the lexer reads one: a
// letter, a digit, _ and $, any byte of a multi-byte UTF-8 character, and the dots of a host
// such as 127.0.0.1, which the lexer reads after @.
func isPackageHeadIdentByte(b byte) bool {
	return isIdentByte(b) || b == '$' || b >= 0x80 || b == '.'
}

// skipSpaceAndComments skips whitespace and comments from i. An executable comment is
// text the server reads, so it stops there.
func skipSpaceAndComments(sql string, i int) int {
	for i < len(sql) {
		switch {
		case sql[i] == ' ' || sql[i] == '\t' || sql[i] == '\n' || sql[i] == '\r':
			i++
		case isDashComment(sql, i):
			i = skipDashComment(sql, i)
		case sql[i] == '#':
			i = skipHashComment(sql, i)
		case sql[i] == '/' && i+1 < len(sql) && sql[i+1] == '*' && !isExecutableCommentStart(sql, i):
			i = skipBlockCommentMySQL(sql, i)
		default:
			return i
		}
	}
	return i
}

// inLexerIdent reports whether sql[start:end] is part of a longer name in the lexer's
// alphabet, which takes $ and multi-byte UTF-8 where matchWord's boundary does not: the for
// of for$r or forë is no FOR.
func inLexerIdent(sql string, start, end int) bool {
	return (start > 0 && isIdentChar(sql[start-1])) || (end < len(sql) && isIdentChar(sql[end]))
}

// forLoopFollows reports whether a FOR loop's record and IN follow i, the end of a FOR: a
// name, bare or quoted, then IN, with comments allowed between.
func forLoopFollows(sql string, i int) bool {
	j := skipSpaceAndComments(sql, i)
	switch {
	case j < len(sql) && sql[j] == '`':
		j = skipBacktick(sql, j)
	case j < len(sql) && isIdentChar(sql[j]):
		// The lexer's alphabet: $ and multi-byte UTF-8 too.
		for j < len(sql) && isIdentChar(sql[j]) {
			j++
		}
	default:
		return false
	}
	k := skipSpaceAndComments(sql, j)
	return matchWord(sql, k, "IN") && !inLexerIdent(sql, k, k+2)
}

// skipTriggerOrder returns where the body of a trigger starts, given the end of its EACH: past
// ROW [{FOLLOWS | PRECEDES} trigger_name].
func skipTriggerOrder(sql string, i int) int {
	i = skipSpaceAndComments(sql, i)
	if !matchWord(sql, i, "ROW") {
		return i
	}
	i = skipSpaceAndComments(sql, skipToEndOfWord(sql, i))
	if !matchWord(sql, i, "FOLLOWS") && !matchWord(sql, i, "PRECEDES") {
		return i
	}
	i = skipSpaceAndComments(sql, skipToEndOfWord(sql, i))
	switch {
	case i < len(sql) && sql[i] == '`':
		return skipBacktick(sql, i)
	case i < len(sql) && sql[i] == '\'':
		return skipSingleQuoteMySQL(sql, i)
	case i < len(sql) && sql[i] == '"':
		return skipDoubleQuoteMySQL(sql, i)
	}
	for i < len(sql) && isIdentChar(sql[i]) {
		i++
	}
	return i
}

// skipHandlerConditions returns where the statement of a DECLARE ... HANDLER FOR starts, given
// the end of its HANDLER: past condition_value [, condition_value] ....
func skipHandlerConditions(sql string, i int) int {
	i = skipSpaceAndComments(sql, i)
	if !matchWord(sql, i, "FOR") {
		return i
	}
	for {
		// i is at FOR or at a comma.
		i = skipSpaceAndComments(sql, max(i+1, skipToEndOfWord(sql, i)))
		switch {
		case matchWord(sql, i, "NOT"): // NOT FOUND
			i = skipToEndOfWord(sql, skipSpaceAndComments(sql, skipToEndOfWord(sql, i)))
		case matchWord(sql, i, "SQLSTATE"): // SQLSTATE [VALUE] 'state'
			i = skipSpaceAndComments(sql, skipToEndOfWord(sql, i))
			if matchWord(sql, i, "VALUE") {
				i = skipSpaceAndComments(sql, skipToEndOfWord(sql, i))
			}
			if i < len(sql) && sql[i] == '\'' {
				i = skipSingleQuoteMySQL(sql, i)
			} else if i < len(sql) && sql[i] == '"' {
				i = skipDoubleQuoteMySQL(sql, i)
			}
		case i < len(sql) && sql[i] == '`':
			i = skipBacktick(sql, i)
		case i < len(sql) && sql[i] >= '0' && sql[i] <= '9':
			// sp_cond takes a whole numeric token, including the fraction
			// in HANDLER FOR 1.5 BEGIN ... END.
			i += NewLexer(sql[i:]).NextToken().End
		default: // a condition's name, SQLWARNING or SQLEXCEPTION
			for i < len(sql) && isIdentChar(sql[i]) {
				i++
			}
		}
		i = skipSpaceAndComments(sql, i)
		if i >= len(sql) || sql[i] != ',' {
			return i
		}
	}
}

// skipSingleQuoteMySQL skips a single-quoted string starting at position i.
// Handles a doubled quote and a backslash escape. Returns position after the
// closing quote (or end of input if unterminated).
func skipSingleQuoteMySQL(sql string, i int) int {
	i++ // skip opening '
	for i < len(sql) {
		ch := sql[i]
		if ch == '\\' {
			i += 2 // skip backslash and escaped char
			continue
		}
		if ch == '\'' {
			i++
			if i < len(sql) && sql[i] == '\'' {
				i++ // escaped ''
				continue
			}
			return i
		}
		i++
	}
	return i // unterminated
}

// skipDoubleQuoteMySQL skips a double-quoted string starting at position i.
// MySQL treats double-quoted strings as string literals (not identifiers).
// Handles "" escape and \ backslash escape. Returns position after the closing
// quote (or end of input if unterminated).
func skipDoubleQuoteMySQL(sql string, i int) int {
	i++ // skip opening "
	for i < len(sql) {
		ch := sql[i]
		if ch == '\\' {
			i += 2 // skip backslash and escaped char
			continue
		}
		if ch == '"' {
			i++
			if i < len(sql) && sql[i] == '"' {
				i++ // escaped ""
				continue
			}
			return i
		}
		i++
	}
	return i // unterminated
}

// skipBacktick skips a backtick-quoted identifier starting at position i.
// Only a doubled backtick is an escape. Returns position after the closing
// backtick (or end of input if unterminated).
func skipBacktick(sql string, i int) int {
	i++ // skip opening `
	for i < len(sql) {
		if sql[i] == '`' {
			i++
			if i < len(sql) && sql[i] == '`' {
				i++ // escaped ``
				continue
			}
			return i
		}
		i++
	}
	return i // unterminated
}

// isDashComment returns true if position i starts a MySQL -- comment.
// MySQL requires -- to be followed by a space, tab, newline, or end-of-input.
func isDashComment(sql string, i int) bool {
	if sql[i] != '-' || i+1 >= len(sql) || sql[i+1] != '-' {
		return false
	}
	// Must be followed by whitespace or end of input.
	if i+2 >= len(sql) {
		return true
	}
	c := sql[i+2]
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// skipDashComment skips a -- line comment starting at position i.
// Returns position after the newline (or end of input).
func skipDashComment(sql string, i int) int {
	i += 2 // skip --
	for i < len(sql) && sql[i] != '\n' {
		i++
	}
	if i < len(sql) {
		i++ // skip the \n
	}
	return i
}

// skipHashComment skips a # line comment starting at position i.
// Returns position after the newline (or end of input).
func skipHashComment(sql string, i int) int {
	i++ // skip #
	for i < len(sql) && sql[i] != '\n' {
		i++
	}
	if i < len(sql) {
		i++ // skip the \n
	}
	return i
}

// isExecutableCommentStart reports whether sql[i:] opens an executable
// comment (/*!...*/). The lexer searches for THAT comment's own close at the
// first */ outside every token (lexer.go), so Split must agree on where it
// ends; an ordinary comment closes at the first */ whatever surrounds it.
func isExecutableCommentStart(sql string, i int) bool {
	_, ok := execOpener(sql, i)
	return ok
}

// skipBlockCommentMySQL skips a block comment starting at position i. An
// ordinary MySQL or MariaDB block comment ends at the FIRST closing */, even
// if its content contains further /* sequences; an executable comment
// (/*!...*/) ends at the first */ outside every token, as the lexer reads
// it. Returns position after the closing */ (or end of input).
func skipBlockCommentMySQL(sql string, i int) int {
	if skippedComment(sql, i) {
		// MariaDB skips a comment versioned for MySQL 5.7 or 8.0 with its
		// nesting counted; one that never closes keeps the rest in one
		// segment, and the lexer reports it.
		if end := skippedCommentEnd(sql, i); end >= 0 {
			return end
		}
		return len(sql)
	}
	if isExecutableCommentStart(sql, i) {
		// MySQL and MariaDB reject an executable comment that never closes, so
		// the remainder stays in one segment and the lexer reports the error.
		end, _ := skipExecutableComment(sql, i)
		return end
	}
	return skipOrdinaryBlockComment(sql, i)
}

// skipOrdinaryBlockComment skips a non-executable block comment starting at i.
// Block comments do not nest, so it ends at the FIRST closing */ whatever its
// content holds. Returns the position after that */, or end of input.
func skipOrdinaryBlockComment(sql string, i int) int {
	i += 2 // skip /*
	for i < len(sql) {
		if sql[i] == '*' && i+1 < len(sql) && sql[i+1] == '/' {
			return i + 2
		}
		i++
	}
	return i
}

// skipExecutableComment finds the close of an executable comment the way the
// lexer's execCommentClose does: at the first */ outside every string, quoted
// identifier and line comment, because a */ the lexer reads as part of a token
// closes nothing. Returns the position after the closing */ and whether one was
// found. Split has to agree with the lexer here, or a ';' after such a comment
// is a statement boundary to one and not to the other.
func skipExecutableComment(sql string, i int) (int, bool) {
	i += 2 // skip /*
	for i < len(sql) {
		switch {
		case sql[i] == '*' && i+1 < len(sql) && sql[i+1] == '/':
			return i + 2, true
		case sql[i] == '\'':
			i = skipSingleQuoteMySQL(sql, i)
		case sql[i] == '"':
			i = skipDoubleQuoteMySQL(sql, i)
		case sql[i] == '`':
			i = skipBacktick(sql, i)
		case isDashComment(sql, i):
			i = skipDashComment(sql, i)
		case sql[i] == '#':
			i = skipHashComment(sql, i)
		case sql[i] == '/' && i+1 < len(sql) && sql[i+1] == '*':
			if skippedComment(sql, i) {
				if end := skippedCommentEnd(sql, i); end >= 0 {
					i = end
				} else {
					i = len(sql)
				}
				continue
			}
			if body, ok := execOpener(sql, i); ok {
				// Executable comments do not nest: an opener inside one is
				// dropped, as the lexer drops it.
				i = body
				continue
			}
			i = skipOrdinaryBlockComment(sql, i)
		default:
			i++
		}
	}
	return i, false
}

// matchRoutineCharWord reports whether sql[i:] begins with a keyword that can
// appear in a CREATE PROCEDURE characteristic clause between the parameter list
// and the routine body (COMMENT '...', LANGUAGE SQL, [NOT] DETERMINISTIC,
// {CONTAINS|NO|READS|MODIFIES} SQL [DATA], SQL SECURITY {DEFINER|INVOKER}).
func matchRoutineCharWord(sql string, i int) (end int, isComment bool, ok bool) {
	for _, kw := range []string{
		"COMMENT", "LANGUAGE", "DETERMINISTIC", "NOT", "NO",
		"CONTAINS", "READS", "MODIFIES", "SQL", "DATA",
		"SECURITY", "DEFINER", "INVOKER",
	} {
		if matchWord(sql, i, kw) {
			return skipToEndOfWord(sql, i), kw == "COMMENT", true
		}
	}
	return i, false, false
}
