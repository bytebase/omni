// Package pgregress holds pg/parser to PostgreSQL on PostgreSQL's own
// regression scripts, testdata/sql: src/test/regress/sql of the parser pin's
// source tag, REL_18_7. ExtractStatements splits a script into the
// statements psql sends; TestPGRegressMatchesPG compares Parse's verdict on
// each with PostgreSQL's. README.md says how to refresh the corpus.
package pgregress

import (
	"bytes"
	"regexp"
	"strings"
)

// ExtractedStmt represents a single SQL statement extracted from a .sql file.
type ExtractedStmt struct {
	SQL        string // The complete SQL text (without trailing semicolon)
	File       string // Source filename (basename)
	StartLine  int    // 1-based line number where this statement starts
	HasPsqlVar bool   // True if the statement contains psql variable interpolation
}

// ExtractStatements splits a PostgreSQL regression test .sql file into the
// statements psql sends the server. It runs psql's metacommands (those that
// send or discard the query buffer, and \if and its branches), skips COPY
// FROM stdin data blocks, and reads dollar-quoted bodies and every
// PostgreSQL string literal form.
func ExtractStatements(filename string, content []byte) []ExtractedStmt {
	lines := preprocessLines(content)
	return splitStatements(filename, lines)
}

// processedLine is a line of the script with COPY's inline data removed.
type processedLine struct {
	text    string // the line, or "" for a line of COPY data
	lineNum int    // original 1-based line number
}

// copyFromDataCandidateRE detects COPY statements that may be followed by
// inline psql data blocks. COPY (query) FROM STDIN is rejected by PostgreSQL
// and does not enter COPY data mode, so callers must filter it out.
var copyFromDataCandidateRE = regexp.MustCompile(`(?i)\bCOPY\b\s+[^;]*\bFROM\b\s+(STDIN|STDOUT)\b`)

// preprocessLines removes the inline data of COPY FROM STDIN and \copy FROM
// STDIN, which runs from the line after the command to a line \. and never
// reaches the parser.
func preprocessLines(content []byte) []processedLine {
	rawLines := bytes.Split(content, []byte("\n"))
	result := make([]processedLine, 0, len(rawLines))
	copyDataBlocks := 0

	for i, raw := range rawLines {
		lineNum := i + 1
		line := string(raw)
		line = strings.TrimRight(line, "\r")

		// In COPY data mode, skip until every pending \. terminator.
		if copyDataBlocks > 0 {
			if line == "\\." {
				copyDataBlocks--
			}
			// Skip this line either way (data or terminator)
			result = append(result, processedLine{lineNum: lineNum})
			continue
		}

		result = append(result, processedLine{
			text:    line,
			lineNum: lineNum,
		})

		// Check if this line completes a COPY FROM STDIN statement.
		// Note: this is a heuristic for psql regression files; COPY data commands
		// are typically complete on one raw line, even when psql \; separates
		// multiple server commands on that line.
		copyDataBlocks += countCopyDataBlocks(line)
	}

	return result
}

// countCopyDataBlocks is a quick heuristic to detect COPY statements whose data
// follows inline in the regression SQL stream.
func countCopyDataBlocks(line string) int {
	count := 0
	for _, loc := range copyFromDataCandidateRE.FindAllStringIndex(line, -1) {
		if isCopyDataBlockCandidate(line[loc[0]:loc[1]]) {
			count++
		}
	}
	return count
}

func isCopyDataBlockCandidate(candidate string) bool {
	rest := strings.TrimSpace(candidate[len("COPY"):])
	if strings.HasPrefix(strings.ToUpper(rest), "BINARY ") {
		rest = strings.TrimSpace(rest[len("BINARY "):])
	}
	return !strings.HasPrefix(rest, "(")
}

// extractState represents the scanner state for statement splitting.
type extractState int

const (
	stNormal       extractState = iota
	stSingleQuote               // inside '...'
	stEscapeString              // inside E'...' with backslash escapes
	stDoubleQuote               // inside "..."
	stDollarQuote               // inside $$...$$ or $tag$...$tag$
	stBlockComment              // inside /* ... */
)

// A query is the statement being read: the text psql's query buffer holds,
// and the scanner's reading of it.
type query struct {
	buf             []byte
	startLine       int  // the line of the statement's first token
	hasContent      bool // the statement's first token is in buf
	hasSQL          bool // buf holds more than comments
	parenDepth      int  // nesting depth of (...)
	atomicDepth     int  // nesting depth of BEGIN ATOMIC ... END
	atomicCaseDepth int  // CASE ... END expressions inside BEGIN ATOMIC
	lastWord        string
	currentWord     []byte
}

// saved copies q, for a branch of \if to return to.
func (q query) saved() query {
	q.buf = append([]byte(nil), q.buf...)
	q.currentWord = append([]byte(nil), q.currentWord...)
	return q
}

// A branch is one level of psql's \if nesting.
type branch struct {
	running bool  // the branch being read runs
	taken   bool  // a branch of this \if ran, or runs
	outer   bool  // the branch the \if stands in runs
	kept    query // the query as the last running branch left it
}

// splitStatements takes preprocessed lines and splits them into the
// statements psql sends: it scans for semicolons outside strings, comments,
// dollar-quoted bodies and parentheses, and runs psql's metacommands (\g and
// the others that send the query buffer, \r, \if and its branches).
func splitStatements(filename string, lines []processedLine) []ExtractedStmt {
	var result []ExtractedStmt
	var q query
	var branches []*branch
	state := stNormal
	blockDepth := 0
	dollarTag := ""
	// backslashQuotes is psql's reading of standard_conforming_strings
	// off, which a statement of the script set: a backslash escapes the
	// next character in a plain string literal too.
	backslashQuotes := false
	quoteEscapes := false // the string being read takes backslash escapes

	running := func() bool { return len(branches) == 0 || branches[len(branches)-1].running }

	// finishWord is called when a non-identifier character is seen in stNormal.
	// It checks whether the last two words form "BEGIN ATOMIC" or the current
	// word is "END" to manage atomicDepth.
	finishWord := func() {
		if len(q.currentWord) == 0 {
			return
		}
		word := strings.ToUpper(string(q.currentWord))
		q.currentWord = q.currentWord[:0]

		if word == "ATOMIC" && q.lastWord == "BEGIN" {
			q.atomicDepth++
		} else if word == "CASE" && q.atomicDepth > 0 {
			q.atomicCaseDepth++
		} else if word == "END" && q.atomicCaseDepth > 0 {
			// A CASE closes wherever it stands, inside parentheses too.
			q.atomicCaseDepth--
		} else if word == "END" && q.atomicDepth > 0 && q.parenDepth == 0 {
			q.atomicDepth--
		}
		q.lastWord = word
	}

	// lineStart is how much of q.buf the lines before the current one
	// wrote.
	lineStart := 0

	// discard empties the statement being read without returning it.
	discard := func() {
		q = query{}
		lineStart = 0
	}

	// emit ends the statement being read. psql sends it only from a branch
	// that runs; in one that does not, the text is dropped.
	emit := func() {
		sql := strings.TrimSpace(string(q.buf))
		if sql != "" && q.hasSQL && running() {
			result = append(result, ExtractedStmt{
				SQL:        sql,
				File:       filename,
				StartLine:  q.startLine,
				HasPsqlVar: ContainsPsqlVariable(sql),
			})
			if on, set := standardConformingStrings(sql); set {
				backslashQuotes = !on
			}
		}
		discard()
	}

	// metacommand runs one psql metacommand. A conditional moves between
	// branches as psql's does (command.c): the text a branch that does not
	// run added to the query is dropped when the branch ends, and the text
	// of one that runs is kept. Other commands act only in a branch that
	// runs.
	metacommand := func(cmd metaCommand) {
		switch cmd.name {
		case "if":
			outer := running()
			b := &branch{outer: outer, kept: q.saved()}
			b.running = outer && psqlTrue(cmd.args)
			b.taken = b.running || !outer
			branches = append(branches, b)
			return
		case "elif", "else", "endif":
			if len(branches) == 0 {
				return // psql refuses it, and nothing changes
			}
			b := branches[len(branches)-1]
			if b.running {
				b.kept = q.saved()
			} else {
				q = b.kept.saved()
				lineStart = min(lineStart, len(q.buf))
			}
			switch cmd.name {
			case "elif":
				b.running = !b.taken && psqlTrue(cmd.args)
			case "else":
				b.running = !b.taken
			default:
				branches = branches[:len(branches)-1]
				return
			}
			b.taken = b.taken || b.running
			return
		}
		if !running() {
			return
		}
		switch {
		case psqlSends(cmd.name):
			emit()
		case cmd.name == "r" || cmd.name == "reset":
			discard()
		}
	}

	for _, pl := range lines {
		text := pl.text
		n := len(text)
		lineStart = len(q.buf)

		for i := 0; i < n; i++ {
			ch := text[i]

			// psql drops the whitespace and -- comments before a
			// statement's first token, and sends the statement from there.
			if !q.hasContent && state == stNormal {
				if isSpaceByte(ch) {
					continue
				}
				if ch == '-' && i+1 < n && text[i+1] == '-' {
					break
				}
				if ch != '\\' {
					q.startLine = pl.lineNum
					q.hasContent = true
				}
			}

			switch state {
			case stNormal:
				// Track words for BEGIN ATOMIC / END detection
				if isIdentCont(ch) {
					q.currentWord = append(q.currentWord, ch)
				} else {
					finishWord()
				}

				switch {
				case ch == '\\' && i+1 < n && text[i+1] == ';':
					// psql's \; separates two statements it sends in one query.
					emit()
					i++

				case ch == '\\':
					// A backslash outside quotes starts psql metacommands,
					// which never reach the server. psql reads SQL again
					// after \\, or on the next line.
					cmds, next := readMetaCommands(text, i)
					for _, cmd := range cmds {
						metacommand(cmd)
					}
					i = next - 1

				case ch == ';':
					// Only split on semicolons outside parens and outside BEGIN ATOMIC blocks
					if q.parenDepth == 0 && q.atomicDepth == 0 {
						// Statement terminator
						emit()
					} else {
						q.buf = append(q.buf, ch)
					}

				case ch == '(':
					q.parenDepth++
					q.hasSQL = true
					q.buf = append(q.buf, ch)

				case ch == ')':
					if q.parenDepth > 0 {
						q.parenDepth--
					}
					q.hasSQL = true
					q.buf = append(q.buf, ch)

				case ch == '-' && i+1 < n && text[i+1] == '-':
					// Line comment: include rest of line in buffer
					q.buf = append(q.buf, text[i:]...)
					i = n // skip rest of line
					// Note: do NOT set hasSQL — comments alone don't make a statement

				case ch == '/' && i+1 < n && text[i+1] == '*':
					// Block comment start
					state = stBlockComment
					blockDepth = 1
					q.buf = append(q.buf, "/*"...)
					i++ // skip *
					// Note: do NOT set hasSQL — block comments alone don't make a statement

				case ch == '\'':
					// The prefix was already written to buf.
					switch quotePrefix(text, i) {
					case "e":
						state = stEscapeString
					case "":
						state = stSingleQuote
						quoteEscapes = backslashQuotes
					default:
						// U&'', B'' and X'' never read a backslash as an
						// escape.
						state = stSingleQuote
						quoteEscapes = false
					}
					q.hasSQL = true
					q.buf = append(q.buf, ch)

				case ch == '"':
					state = stDoubleQuote
					q.hasSQL = true
					q.buf = append(q.buf, ch)

				case ch == '$':
					tag := tryParseDollarTagStr(text, i)
					if tag != "" {
						dollarTag = tag
						state = stDollarQuote
						q.hasSQL = true
						q.buf = append(q.buf, tag...)
						i += len(tag) - 1 // -1 because loop increments
					} else {
						q.hasSQL = true
						q.buf = append(q.buf, ch)
					}

				default:
					if !isSpaceByte(ch) {
						q.hasSQL = true
					}
					q.buf = append(q.buf, ch)
				}

			case stSingleQuote:
				q.buf = append(q.buf, ch)
				if ch == '\\' && quoteEscapes && i+1 < n {
					i++
					q.buf = append(q.buf, text[i])
				} else if ch == '\'' {
					if i+1 < n && text[i+1] == '\'' {
						// Escaped quote ''
						q.buf = append(q.buf, '\'')
						i++
					} else {
						state = stNormal
					}
				}

			case stEscapeString:
				q.buf = append(q.buf, ch)
				if ch == '\\' {
					// Backslash escape: consume next char
					if i+1 < n {
						i++
						q.buf = append(q.buf, text[i])
					}
				} else if ch == '\'' {
					if i+1 < n && text[i+1] == '\'' {
						q.buf = append(q.buf, '\'')
						i++
					} else {
						state = stNormal
					}
				}

			case stDoubleQuote:
				q.buf = append(q.buf, ch)
				if ch == '"' {
					if i+1 < n && text[i+1] == '"' {
						q.buf = append(q.buf, '"')
						i++
					} else {
						state = stNormal
					}
				}

			case stDollarQuote:
				if ch == '$' && i+len(dollarTag) <= n && text[i:i+len(dollarTag)] == dollarTag {
					q.buf = append(q.buf, dollarTag...)
					i += len(dollarTag) - 1
					state = stNormal
				} else {
					q.buf = append(q.buf, ch)
				}

			case stBlockComment:
				if ch == '/' && i+1 < n && text[i+1] == '*' {
					blockDepth++
					q.buf = append(q.buf, "/*"...)
					i++
				} else if ch == '*' && i+1 < n && text[i+1] == '/' {
					blockDepth--
					q.buf = append(q.buf, "*/"...)
					i++
					if blockDepth == 0 {
						state = stNormal
					}
				} else {
					q.buf = append(q.buf, ch)
				}
			}
		}

		// Flush trailing word at end of line for BEGIN ATOMIC detection.
		if state == stNormal {
			finishWord()
		}

		// End of line. psql separates the lines of a statement with a
		// newline, and leaves none for a line that added nothing to it: a
		// blank line, or one of metacommands alone.
		if q.hasContent && len(q.buf) > lineStart {
			q.buf = append(q.buf, '\n')
		}
	}

	// Emit any remaining statement
	emit()

	return result
}

// quotePrefix returns the prefix of the string literal whose quote is at
// text[i], lowercased: "e", "b", "x", "n" or "u&", or "" for none. A prefix
// is a token of its own, so a letter that ends a longer word is none.
func quotePrefix(text string, i int) string {
	standsAlone := func(j int) bool { return j < 0 || !isIdentCont(text[j]) }
	if i >= 2 && text[i-1] == '&' && (text[i-2] == 'u' || text[i-2] == 'U') && standsAlone(i-3) {
		return "u&"
	}
	if i >= 1 && standsAlone(i-2) {
		switch c := text[i-1] | 0x20; c {
		case 'e', 'b', 'x', 'n':
			return string(c)
		}
	}
	return ""
}

// scsSettingRE matches a statement that sets standard_conforming_strings
// for the session, and the value it sets.
var scsSettingRE = regexp.MustCompile(`(?is)^(?:--[^\n]*\n\s*)*(?:set\s+(?:session\s+)?standard_conforming_strings\s*(?:=|\bto\b)\s*'?(\w+)'?|reset\s+(?:standard_conforming_strings|all))\s*$`)

// standardConformingStrings reads a statement that sets
// standard_conforming_strings, as psql learns it from the server once the
// statement ran: the setting's new value, which RESET and DEFAULT return to
// on, and whether sql sets it at all.
func standardConformingStrings(sql string) (on, set bool) {
	m := scsSettingRE.FindStringSubmatch(sql)
	if m == nil {
		return false, false
	}
	switch strings.ToLower(m[1]) {
	case "off", "false", "no", "0":
		return false, true
	}
	return true, true
}

// tryParseDollarTagStr tries to parse a dollar-quote tag at position i in s.
// Returns the full tag (e.g., "$$" or "$body$") or "" if not a valid dollar tag.
func tryParseDollarTagStr(s string, i int) string {
	if i >= len(s) || s[i] != '$' {
		return ""
	}

	// Try to match $[tag]$ where tag is [a-zA-Z_][a-zA-Z0-9_]*
	j := i + 1

	// Empty tag: $$
	if j < len(s) && s[j] == '$' {
		return "$$"
	}

	// Tag must start with letter or underscore
	if j >= len(s) {
		return ""
	}
	if !isIdentStart(s[j]) {
		return ""
	}

	// Consume identifier characters
	j++
	for j < len(s) && isIdentCont(s[j]) {
		j++
	}

	// Must end with $
	if j >= len(s) || s[j] != '$' {
		return ""
	}

	return s[i : j+1]
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentCont(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// ContainsPsqlVariable detects psql variable interpolation patterns in SQL text.
// These patterns (:varname, :'varname', :"varname", :{?varname}) are expanded by the psql client
// before being sent to the server, so they are not valid SQL and cannot be parsed
// by a standard SQL parser.
//
// The function uses a best-effort approach: it scans through the SQL text tracking
// string literal context (single-quoted, double-quoted, dollar-quoted) and comments
// to avoid false positives from colons inside strings or comments. It correctly
// skips :: (PostgreSQL type cast) and := (PL/pgSQL assignment).
func ContainsPsqlVariable(sql string) bool {
	_, replaced := ReplacePsqlVariables(sql)
	return replaced
}

// ReplacePsqlVariables replaces psql variable interpolation patterns with
// valid SQL placeholders, allowing the statement to be parsed for grammar checking.
// Returns the sanitized SQL and true if any replacements were made.
//
// Replacements:
//
//	:varname   -> psql_var
//	:'varname' -> 'psql_var'
//	:"varname" -> "psql_var"
//	:{?varname} -> psql_var
func ReplacePsqlVariables(sql string) (string, bool) {
	// Quick exit
	if !strings.Contains(sql, ":") {
		return sql, false
	}

	var buf strings.Builder
	buf.Grow(len(sql))

	n := len(sql)
	i := 0
	replaced := false

	for i < n {
		ch := sql[i]

		switch {
		// Single-quoted string
		case ch == '\'':
			start := i
			i++
			for i < n {
				if sql[i] == '\'' {
					i++
					if i < n && sql[i] == '\'' {
						i++
						continue
					}
					break
				}
				if sql[i] == '\\' {
					i++
					if i < n {
						i++
					}
					continue
				}
				i++
			}
			buf.WriteString(sql[start:i])

		// Double-quoted identifier
		case ch == '"':
			start := i
			i++
			for i < n {
				if sql[i] == '"' {
					i++
					if i < n && sql[i] == '"' {
						i++
						continue
					}
					break
				}
				i++
			}
			buf.WriteString(sql[start:i])

		// Dollar-quoted string
		case ch == '$':
			tag := tryParseDollarTagStr(sql, i)
			if tag != "" {
				start := i
				i += len(tag)
				for i < n {
					if sql[i] == '$' && i+len(tag) <= n && sql[i:i+len(tag)] == tag {
						i += len(tag)
						break
					}
					i++
				}
				buf.WriteString(sql[start:i])
			} else {
				buf.WriteByte(ch)
				i++
			}

		// Line comment
		case ch == '-' && i+1 < n && sql[i+1] == '-':
			start := i
			i += 2
			for i < n && sql[i] != '\n' {
				i++
			}
			buf.WriteString(sql[start:i])

		// Block comment
		case ch == '/' && i+1 < n && sql[i+1] == '*':
			start := i
			i += 2
			depth := 1
			for i < n && depth > 0 {
				if sql[i] == '/' && i+1 < n && sql[i+1] == '*' {
					depth++
					i += 2
				} else if sql[i] == '*' && i+1 < n && sql[i+1] == '/' {
					depth--
					i += 2
				} else {
					i++
				}
			}
			buf.WriteString(sql[start:i])

		// Colon: check for psql variable
		case ch == ':':
			isVar := false
			replType := 0 // 0: :var, 1: :'var', 2: :"var", 3: :{?var}
			varEnd := i + 1

			if i+1 < n {
				next := sql[i+1]
				// :: type cast
				if next == ':' {
					buf.WriteString("::")
					i += 2
					continue
				}
				// := assignment
				if next == '=' {
					buf.WriteString(":=")
					i += 2
					continue
				}
				// :varname
				if isIdentStart(next) {
					isVar = true
					replType = 0
					varEnd = i + 2
					for varEnd < n && isIdentCont(sql[varEnd]) {
						varEnd++
					}
				} else if next == '\'' {
					// :'varname'
					isVar = true
					replType = 1
					// Scan until closing quote
					varEnd = i + 2 // skip :'
					// Note: psql variable names inside quotes can contain anything but quote?
					// Standard psql says "The variable name must be surrounded by single quotes"
					// We'll just scan until the next single quote.
					for varEnd < n {
						if sql[varEnd] == '\'' {
							// Check for escaped quote? psql variables usually simple.
							// Assuming simple variable names for regression tests.
							varEnd++
							break
						}
						varEnd++
					}
				} else if next == '{' && i+2 < n && sql[i+2] == '?' {
					// :{?varname}, whether varname is set
					isVar = true
					replType = 3
					varEnd = i + 3
					for varEnd < n && sql[varEnd] != '}' {
						varEnd++
					}
					if varEnd < n {
						varEnd++
					}
				} else if next == '"' {
					// :"varname"
					isVar = true
					replType = 2
					varEnd = i + 2 // skip :"
					for varEnd < n {
						if sql[varEnd] == '"' {
							varEnd++
							break
						}
						varEnd++
					}
				}
			}

			if isVar {
				// Check if the variable name is a SQL keyword that shouldn't be replaced
				// (e.g. :NULL in array slice [1:NULL])
				varName := ""
				switch replType {
				case 0:
					varName = sql[i+1 : varEnd]
				case 3:
					varName = ""
				default:
					// quoted, skip quotes
					varName = sql[i+2 : varEnd-1]
				}

				if strings.ToUpper(varName) == "NULL" {
					isVar = false
					// Rewind varEnd to i+1 so we just consume the colon in default case?
					// No, we need to process the colon and following chars normally.
					// Just fall through to default processing.
				}
			}

			if isVar {
				replaced = true
				switch replType {
				case 0:
					buf.WriteString("psql_var")
				case 1:
					buf.WriteString("'psql_var'")
				case 2:
					buf.WriteString("\"psql_var\"")
				case 3:
					buf.WriteString("psql_var")
				}
				i = varEnd
			} else {
				buf.WriteByte(ch)
				i++
			}

		default:
			buf.WriteByte(ch)
			i++
		}
	}

	return buf.String(), replaced
}
