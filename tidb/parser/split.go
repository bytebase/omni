package parser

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
		// Skip block comments, but NOT conditional comments /*!...*/.
		// Conditional comments contain executable SQL — segment is not empty.
		if b == '/' && i+1 < len(t) && t[i+1] == '*' {
			if i+2 < len(t) && t[i+2] == '!' {
				return false
			}
			// TiDB-specific comments also contain executable SQL.
			if i+3 < len(t) && t[i+2] == 'T' && t[i+3] == '!' {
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
	// Keep MySQL function bodies together in dumps, including the return
	// type between the parameter list and BEGIN.
	beforeFunctionBody := false
	expectCharString := false
	// closes keeps the scans for executable comments' closes linear in total:
	// TiDB reads on past an opener that never closes, so every later opener
	// would rescan the rest of the input.
	var closes splitCloses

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
				atStmtStart = true
				routineHeaderParen = -1
				beforeFunctionBody = false
				inRoutineChars = false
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

		// Block comment (including conditional /*!...*/): transparent to atStmtStart.
		case b == '/' && i+1 < len(sql) && sql[i+1] == '*':
			i = skipBlockComment(sql, i, &closes)

		// Dash line comment: transparent to atStmtStart.
		case isDashComment(sql, i):
			i = skipDashComment(sql, i)

		// Hash line comment: transparent to atStmtStart.
		case b == '#':
			i = skipHashComment(sql, i)

		// BEGIN can be an unquoted name. It opens a block only at a
		// statement position (MySQL sql/sql_yacc.yy, sp_unlabeled_block).
		// Keep transaction modes separate from labels such as work: WHILE.
		case (b == 'b' || b == 'B') && matchWord(sql, i, "BEGIN"):
			endOfWord := skipToEndOfWord(sql, i)
			next := nextWordAfter(sql, endOfWord)
			prev := prevWord(sql, i)
			isLabel := next != "" && nextNonSpaceChar(sql, skipToEndOfWord(sql, skipWhitespace(sql, endOfWord))) == ':'
			isTransactionWord := !isLabel && (next == "WORK" || next == "PESSIMISTIC" || next == "OPTIMISTIC")
			after := nextNonSpaceChar(sql, endOfWord)
			isCompound := atBodyStart && !isTransactionWord && prev != "XA" && after != ';' && after != 0
			if isCompound {
				beforeFunctionBody = false
				depth++
				atStmtStart = true
			} else {
				atStmtStart = false
			}
			i = endOfWord

		// PROCEDURE or FUNCTION in a CREATE [DEFINER=...] header — enter the
		// routine header so the body position after the parameter list is
		// known (including SHOW CREATE PROCEDURE output). Non-CREATE statements
		// and identifiers named "procedure" elsewhere (e.g. a column in
		// CREATE TABLE/VIEW) are excluded by isCreateRoutineHeader.
		case (b == 'p' || b == 'P') && matchWord(sql, i, "PROCEDURE"),
			(b == 'f' || b == 'F') && matchWord(sql, i, "FUNCTION"):
			endOfWord := skipToEndOfWord(sql, i)
			if depth == 0 && routineHeaderParen < 0 && isCreateRoutineHeader(sql, stmtStart, i, &closes) {
				routineHeaderParen = 0
				beforeFunctionBody = b == 'f' || b == 'F'
			}
			atStmtStart = false
			i = endOfWord

		case beforeFunctionBody && (b == 'r' || b == 'R') && matchWord(sql, i, "RETURN"):
			beforeFunctionBody = false
			atStmtStart = false
			i = skipToEndOfWord(sql, i)

		// Keep trigger bodies in MySQL dumps intact after FOR EACH ROW.
		case (b == 'e' || b == 'E') && matchWord(sql, i, "EACH"):
			i = closes.skipTriggerOrder(sql, skipToEndOfWord(sql, i))
			atStmtStart = true

		// A handler's statement follows its last condition (parser.y, ProcedureHcond).
		case (b == 'h' || b == 'H') && depth > 0 && matchWord(sql, i, "HANDLER"):
			i = closes.skipHandlerConditions(sql, skipToEndOfWord(sql, i))
			atStmtStart = true

		// IF — compound flow-control iff at stmt-start and not preceded by END.
		// atStmtStart encodes grammar-position disambiguation: IF in expression
		// context (after SELECT/SET/'='/',' /'(' or as DROP ... IF EXISTS) is a
		// function or DDL modifier, not a compound opener.
		case (b == 'i' || b == 'I') && matchWord(sql, i, "IF"):
			endOfWord := skipToEndOfWord(sql, i)
			prev := prevWord(sql, i)
			if prev != "END" && atBodyStart {
				depth++
				beforeFunctionBody = false
			}
			atStmtStart = false
			i = endOfWord

		// CASE — opener unless preceded by END (expr form ends with END, stmt
		// form with END CASE).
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

		// WHILE — opener unless preceded by END.
		case (b == 'w' || b == 'W') && matchWord(sql, i, "WHILE"):
			endOfWord := skipToEndOfWord(sql, i)
			if prevWord(sql, i) != "END" {
				depth++
			}
			atStmtStart = false
			i = endOfWord

		// LOOP — opener unless preceded by END or used as a function.
		case (b == 'l' || b == 'L') && matchWord(sql, i, "LOOP"):
			endOfWord := skipToEndOfWord(sql, i)
			if prevWord(sql, i) != "END" {
				depth++
			}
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

		// END — close a compound opener.
		case (b == 'e' || b == 'E') && matchWord(sql, i, "END"):
			endOfWord := skipToEndOfWord(sql, i)
			// In sql_yacc.yy a block ends where another statement could
			// start. The exceptions are an expression's CASE ... END
			// and REPEAT ... UNTIL expr END REPEAT. Elsewhere END can
			// name a column, variable or alias, even inside a routine.
			var closes bool
			if caseExprDepth != 0 {
				closes = !caseNeedsOperand(sql, caseTokenEnd)
			} else {
				closes = (atStmtStart || nextWordAfter(sql, endOfWord) == "REPEAT") && prevWord(sql, i) != "XA"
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
		case (b == 'e' || b == 'E') && matchWord(sql, i, "ELSEIF"):
			i = skipToEndOfWord(sql, i)
			atStmtStart = false
		case (b == 'e' || b == 'E') && matchWord(sql, i, "ELSE"):
			i = skipToEndOfWord(sql, i)
			atStmtStart = caseExprDepth == 0
		case (b == 'd' || b == 'D') && matchWord(sql, i, "DO"):
			i = skipToEndOfWord(sql, i)
			// A standalone DO takes an expression. WHILE ... DO takes statements.
			atStmtStart = !atStmtStart
		case (b == 'u' || b == 'U') && matchWord(sql, i, "UNTIL"):
			i = skipToEndOfWord(sql, i)
			atStmtStart = false

		default:
			// Check for delimiter match at current position (only at top level).
			if depth == 0 && matchDelimiter(sql, i, delim) {
				seg := Segment{
					Text:      sql[stmtStart:i],
					ByteStart: stmtStart,
					ByteEnd:   i,
				}
				segments = append(segments, seg)
				i += len(delim)
				stmtStart = i
				atStmtStart = true
				routineHeaderParen = -1
				beforeFunctionBody = false
				inRoutineChars = false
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
			switch b {
			case ';', ':':
				atStmtStart = true
			case ' ', '\t', '\r', '\n':
				// whitespace — transparent to atStmtStart.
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
// comment (/*!...*/, /*T!...*/, or a /*T![feature] gate TiDB supports), as the
// lexer reads one (execOpener). The lexer searches for THAT comment's own close
// at the first */ outside every token (lexer.go), so Split must agree on where
// it ends; an ordinary comment, a gate for a feature TiDB does not support
// included, closes at the first */ whatever surrounds it.
func isExecutableCommentStart(sql string, i int) bool {
	_, ok := execOpener(sql, i)
	return ok
}

// skipBlockCommentMySQL skips a block comment starting at position i. An
// ordinary MySQL, MariaDB, or TiDB block comment ends at the FIRST closing
// */, even if its content contains further /* sequences; an executable
// comment (/*!...*/ or /*T!...*/) ends at the first */ outside every token,
// as the lexer reads it. Returns position after the closing */ (or end of
// input).
func skipBlockCommentMySQL(sql string, i int) int {
	return skipBlockComment(sql, i, nil)
}

// skipBlockComment is skipBlockCommentMySQL with the memo Split keeps for the
// closes of its executable comments; closes may be nil.
func skipBlockComment(sql string, i int, closes *splitCloses) int {
	if isExecutableCommentStart(sql, i) {
		end, closed := skipExecutableComment(sql, i, closes)
		if !closed {
			// TiDB drops the opener of an executable comment that never closes and
			// reads the rest as ordinary SQL, so a ';' after it is still a
			// statement boundary: step over "/*" only and keep scanning.
			return i + 2
		}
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
func skipExecutableComment(sql string, i int, closes *splitCloses) (int, bool) {
	if closes == nil {
		return scanExecutableComment(sql, i, nil)
	}
	if closes.memo == nil {
		if !execMemoAfter(closes.walked, len(sql)) {
			end, closed := scanExecutableComment(sql, i, nil)
			closes.walked += end - i
			return end, closed
		}
		closes.memo = newExecCloseMemo(len(sql))
	}
	closes.memo.begin()
	end, closed := scanExecutableComment(sql, i, closes.memo)
	res := -1
	if closed {
		res = end - 2
	}
	closes.memo.end(res)
	return end, closed
}

// splitCloses is the state that keeps one Split's executable-comment scans
// linear in total: the bytes they have walked, and the memo built once that
// passes twice the input's length (exec_close_memo.go).
type splitCloses struct {
	walked int
	memo   *execCloseMemo
}

// scanExecutableComment is skipExecutableComment's scan. With a memo, it stops
// at the first offset a recorded scan stood on and returns that scan's result.
func scanExecutableComment(sql string, i int, m *execCloseMemo) (int, bool) {
	i += 2 // skip /*
	for i < len(sql) {
		if m != nil {
			if res, ok := m.visit(i); ok {
				if res < 0 {
					return len(sql), false
				}
				return res + 2, true
			}
		}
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
			if body, ok := execOpener(sql, i); ok {
				// TiDB does not nest executable comments: an opener inside one is
				// dropped, as the lexer drops it.
				i = body
				continue
			}
			if m != nil {
				// Openers nested in one another start their nested comments at
				// different offsets, each running to the same "*/".
				if at := m.rawClose(sql, i+2); at >= 0 {
					i = at + 2
				} else {
					i = len(sql)
				}
				continue
			}
			i = skipOrdinaryBlockComment(sql, i)
		default:
			i++
		}
	}
	return i, false
}

// skipTriggerOrder returns where the body of a trigger starts, given the end of its EACH: past
// ROW [{FOLLOWS | PRECEDES} trigger_name].
func (c *splitCloses) skipTriggerOrder(sql string, i int) int {
	i = c.skipSpaceAndComments(sql, i)
	if !matchWord(sql, i, "ROW") {
		return i
	}
	i = c.skipSpaceAndComments(sql, skipToEndOfWord(sql, i))
	if !matchWord(sql, i, "FOLLOWS") && !matchWord(sql, i, "PRECEDES") {
		return i
	}
	i = c.skipSpaceAndComments(sql, skipToEndOfWord(sql, i))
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
func (c *splitCloses) skipHandlerConditions(sql string, i int) int {
	i = c.skipSpaceAndComments(sql, i)
	if !matchWord(sql, i, "FOR") {
		return i
	}
	for {
		// i is at FOR or at a comma.
		i = c.skipSpaceAndComments(sql, max(i+1, skipToEndOfWord(sql, i)))
		switch {
		case matchWord(sql, i, "NOT"): // NOT FOUND
			i = skipToEndOfWord(sql, c.skipSpaceAndComments(sql, skipToEndOfWord(sql, i)))
		case matchWord(sql, i, "SQLSTATE"): // SQLSTATE [VALUE] 'state'
			i = c.skipSpaceAndComments(sql, skipToEndOfWord(sql, i))
			if matchWord(sql, i, "VALUE") {
				i = c.skipSpaceAndComments(sql, skipToEndOfWord(sql, i))
			}
			if i < len(sql) && sql[i] == '\'' {
				i = skipSingleQuoteMySQL(sql, i)
			} else if i < len(sql) && sql[i] == '"' {
				i = skipDoubleQuoteMySQL(sql, i)
			}
		case i < len(sql) && sql[i] == '`':
			i = skipBacktick(sql, i)
		default: // an error number, a condition's name, SQLWARNING or SQLEXCEPTION
			for i < len(sql) && isIdentChar(sql[i]) {
				i++
			}
		}
		i = c.skipSpaceAndComments(sql, i)
		if i >= len(sql) || sql[i] != ',' {
			return i
		}
	}
}

// skipSpaceAndComments skips whitespace and comments from i.
func (c *splitCloses) skipSpaceAndComments(sql string, i int) int {
	for i < len(sql) {
		switch {
		case sql[i] == ' ' || sql[i] == '\t' || sql[i] == '\n' || sql[i] == '\r':
			i++
		case isDashComment(sql, i):
			i = skipDashComment(sql, i)
		case sql[i] == '#':
			i = skipHashComment(sql, i)
		case sql[i] == '/' && i+1 < len(sql) && sql[i+1] == '*':
			i = skipBlockComment(sql, i, c)
		default:
			return i
		}
	}
	return i
}

// isCreateRoutineHeader reports whether sql[stmtStart:procPos] consists of
// CREATE followed by optional DEFINER = <user>[@<host>] / CURRENT_USER[()],
// with only whitespace and comments between tokens.
func isCreateRoutineHeader(sql string, stmtStart, procPos int, closes *splitCloses) bool {
	skipWSComments := func(i int) int {
		return closes.skipSpaceAndComments(sql, i)
	}
	skipDefinerAtom := func(i int) (int, bool) {
		if i >= procPos {
			return i, false
		}
		switch sql[i] {
		case '\'':
			return skipSingleQuoteMySQL(sql, i), true
		case '"':
			return skipDoubleQuoteMySQL(sql, i), true
		case '`':
			return skipBacktick(sql, i), true
		case '%':
			return i + 1, true
		default:
			end := i
			for end < procPos && (isIdentByte(sql[end]) || sql[end] == '$' || sql[end] == '.' || sql[end] == '-' || sql[end] >= 0x80) {
				end++
			}
			return end, end > i
		}
	}

	i := skipWSComments(stmtStart)
	if !matchWord(sql, i, "CREATE") {
		return false
	}
	i = skipWSComments(skipToEndOfWord(sql, i))
	if i == procPos {
		return true
	}
	if !matchWord(sql, i, "DEFINER") {
		return false
	}
	i = skipWSComments(skipToEndOfWord(sql, i))
	if i >= procPos || sql[i] != '=' {
		return false
	}
	i = skipWSComments(i + 1)
	if matchWord(sql, i, "CURRENT_USER") {
		i = skipWSComments(skipToEndOfWord(sql, i))
		if i < procPos && sql[i] == '(' {
			i = skipWSComments(i + 1)
			if i >= procPos || sql[i] != ')' {
				return false
			}
			i = skipWSComments(i + 1)
		}
		return i == procPos
	}
	var ok bool
	if i, ok = skipDefinerAtom(i); !ok {
		return false
	}
	i = skipWSComments(i)
	if i < procPos && sql[i] == '@' {
		i = skipWSComments(i + 1)
		if i, ok = skipDefinerAtom(i); !ok {
			return false
		}
		i = skipWSComments(i)
	}
	return i == procPos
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
