package catalog

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bytebase/omni/metadata"
	nodes "github.com/bytebase/omni/mysql/ast"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// The metadata states an event by its parts. eventStatement writes them as a
// CREATE EVENT, and eventParts reads them from one.

// UpgradeMetadata states by its parts each event that an older sync stored as
// its CREATE EVENT.
func UpgradeMetadata(meta *metadata.DatabaseSchemaMetadata) {
	for _, schema := range meta.GetSchemas() {
		for i, event := range schema.GetEvents() {
			schema.Events[i] = upgradedEvent(event)
		}
	}
}

// upgradedEvent returns an event by its parts: event itself, or the parts of
// the CREATE EVENT that an older sync stored. SHOW CREATE EVENT doubles the backslashes of a
// comment under every sql_mode.
func upgradedEvent(event *metadata.EventMetadata) *metadata.EventMetadata {
	if event.GetDefinition() == "" {
		return event
	}
	parts, _, ok := eventParts(event.GetDefinition(), mysqlparser.LexOptions{ANSIQuotes: true})
	if !ok {
		return event
	}
	parts.Name = event.GetName()
	parts.TimeZone = event.GetTimeZone()
	parts.SqlMode = event.GetSqlMode()
	parts.CharacterSetClient = event.GetCharacterSetClient()
	parts.CollationConnection = event.GetCollationConnection()
	return parts
}

// EventBody returns the body of the server's CREATE EVENT statement, and the
// words before it that belong to no clause the metadata has a field for.
func EventBody(statement string) (body, unread string) {
	parts, unread, _ := eventParts(statement, mysqlparser.LexOptions{ANSIQuotes: true})
	return parts.GetBody(), unread
}

// eventParts returns the parts a CREATE EVENT states, but for its name, whose
// header lex reads. A server's header writes no string in '"', and quotes names
// so under ANSI_QUOTES. The statement is read clause by clause and not parsed, so
// that one of a release newer than the parser reads too: unread is what belongs
// to no clause below. The body is cut as text. ok is false for a statement with
// no body, which is no CREATE EVENT.
func eventParts(statement string, lex mysqlparser.LexOptions) (event *metadata.EventMetadata, unread string, ok bool) {
	header, body, ok := cutEventBody(statement, lex)
	if !ok {
		return nil, "", false
	}
	event = &metadata.EventMetadata{
		Definer: accountName(eventDefiner(header, lex)),
		Status:  metadata.EventMetadata_STATUS_ENABLED,
		Body:    body,
	}
	tokens := lex.Tokenize(header)
	word := func(i int) string {
		if i >= len(tokens) {
			return ""
		}
		return strings.ToUpper(header[tokens[i].Loc:tokens[i].End])
	}
	follow := func(i int, words ...string) bool {
		for j, w := range words {
			if word(i+j) != w {
				return false
			}
		}
		return true
	}

	i := 0
	for i < len(tokens) && !follow(i, "ON", "SCHEDULE") {
		i++
	}
	start := i + 2
	i = scheduleEnd(word, start, len(tokens))
	if start < min(i, len(tokens)) {
		setEventSchedule(event, header[tokens[start].Loc:tokens[i-1].End])
	}

	var others []string
	statusStated := false
	for i < len(tokens) {
		switch {
		case follow(i, "ON", "COMPLETION", "NOT", "PRESERVE"):
			i += 4
		case follow(i, "ON", "COMPLETION", "PRESERVE"):
			event.OnCompletionPreserve = true
			i += 3
		case follow(i, "ENABLE"):
			statusStated = true
			i++
		case follow(i, "DISABLE", "ON", "SLAVE"), follow(i, "DISABLE", "ON", "REPLICA"):
			event.Status, statusStated = metadata.EventMetadata_STATUS_REPLICA_DISABLED, true
			i += 3
		case follow(i, "DISABLE"):
			event.Status, statusStated = metadata.EventMetadata_STATUS_DISABLED, true
			i++
		case follow(i, "COMMENT") && i+1 < len(tokens):
			event.Comment = tokens[i+1].Str
			i += 2
		default:
			others = append(others, header[tokens[i].Loc:tokens[i].End])
			i++
		}
	}
	if len(others) > 0 && !statusStated {
		// A status of a newer release: an event left off does less harm than one
		// turned on.
		event.Status = metadata.EventMetadata_STATUS_DISABLED
	}
	return event, strings.Join(others, " "), true
}

// scheduleEnd returns the index of the token after the schedule that begins at
// start. A schedule is a run of values, and a word that follows a value is the
// unit of an interval, STARTS, ENDS, or the first word of the next clause.
func scheduleEnd(word func(int) string, start, count int) int {
	depth := 0
	interval, value := false, false
	for i := start; i < count; i++ {
		w := word(i)
		switch {
		case w == "(":
			depth++
			value = false
		case w == ")":
			depth--
			value = true
		case depth > 0:
		case w == "ON" || w == "ENABLE" || w == "DISABLE" || w == "COMMENT":
			return i
		case w == "EVERY" || w == "INTERVAL":
			interval, value = true, false
		case w == "AT" || w == "STARTS" || w == "ENDS" || w == "DIV" || w == "MOD" || w == "COLLATE":
			value = false
		case isPlainWord(w) && value:
			if !interval {
				return i
			}
			interval = false
		case isPlainWord(w):
			// A function, or the type of the literal that follows.
		default:
			// A literal ends in a quote or a digit, and an operator does not.
			last := w[len(w)-1]
			value = last == '\'' || last == '"' || last == '`' || '0' <= last && last <= '9'
		}
	}
	return max(start, count)
}

// isPlainWord says whether w is an unquoted word.
func isPlainWord(w string) bool {
	for i := range len(w) {
		if c := w[i]; c != '_' && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			return false
		}
	}
	return w != ""
}

// eventDefiner returns the account a CREATE EVENT header names, as it is written.
func eventDefiner(header string, lex mysqlparser.LexOptions) string {
	tokens := lex.Tokenize(header)
	word := func(i int) string {
		if i >= len(tokens) {
			return ""
		}
		return header[tokens[i].Loc:tokens[i].End]
	}
	for i := range tokens {
		if !strings.EqualFold(word(i), "DEFINER") || word(i+1) != "=" {
			continue
		}
		for j := i + 3; j < len(tokens); j++ {
			if strings.EqualFold(word(j), "EVENT") && word(j-1) != "@" {
				return header[tokens[i+2].Loc:tokens[j-1].End]
			}
		}
	}
	return ""
}

// cutEventBody cuts a CREATE EVENT statement at the DO before its body.
func cutEventBody(statement string, lex mysqlparser.LexOptions) (header, body string, ok bool) {
	event := false
	for _, tok := range lex.Tokenize(statement) {
		switch word := statement[tok.Loc:tok.End]; {
		case strings.EqualFold(word, "EVENT"):
			event = true
		case event && strings.EqualFold(word, "DO"):
			body = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(statement[tok.End:]), ";"))
			return strings.TrimSpace(statement[:tok.Loc]), body, body != ""
		default:
		}
	}
	return "", "", false
}

// setEventSchedule sets the parts of a schedule, AT time or EVERY value unit
// [STARTS time] [ENDS time].
func setEventSchedule(event *metadata.EventMetadata, schedule string) {
	schedule = withoutComments(schedule)
	at := map[string]int{}
	end := map[string]int{}
	var unit mysqlparser.Token
	depth := 0
	tokens := mysqlparser.Tokenize(schedule)
	for i, tok := range tokens {
		switch word := strings.ToUpper(schedule[tok.Loc:tok.End]); word {
		case "(":
			depth++
		case ")":
			depth--
		case "AT", "EVERY", "STARTS", "ENDS":
			if _, seen := at[word]; depth > 0 || seen {
				continue
			}
			at[word], end[word] = tok.Loc, tok.End
			if word != "AT" && word != "EVERY" && unit == (mysqlparser.Token{}) && i > 0 {
				unit = tokens[i-1]
			}
		default:
		}
	}
	if len(tokens) == 0 {
		return
	}
	if unit == (mysqlparser.Token{}) {
		unit = tokens[len(tokens)-1]
	}
	clause := func(word string, until ...string) string {
		start, ok := end[word]
		if !ok {
			return ""
		}
		stop := len(schedule)
		for _, next := range until {
			if at, ok := at[next]; ok {
				stop = at
				break
			}
		}
		return scheduleValue(schedule[start:stop])
	}
	if _, once := at["AT"]; once {
		event.ExecuteAt = clause("AT")
		return
	}
	if start, ok := end["EVERY"]; ok && start < unit.Loc {
		event.IntervalValue = scheduleValue(schedule[start:unit.Loc])
		event.IntervalField = strings.ToUpper(schedule[unit.Loc:unit.End])
	}
	event.Starts = clause("STARTS", "ENDS")
	event.Ends = clause("ENDS")
}

// withoutComments returns a schedule with a space in place of each comment, so
// that it can be written on one line.
func withoutComments(schedule string) string {
	var b strings.Builder
	end := 0
	for _, tok := range mysqlparser.Tokenize(schedule) {
		if gap := schedule[end:tok.Loc]; strings.TrimSpace(gap) == "" {
			b.WriteString(gap)
		} else {
			b.WriteByte(' ')
		}
		b.WriteString(schedule[tok.Loc:tok.End])
		end = tok.End
	}
	return b.String()
}

// scheduleValue returns the time or interval a schedule states: a literal's
// value without its quotes, or the expression as written.
func scheduleValue(text string) string {
	text = strings.TrimSpace(text)
	if n := len(text); n >= 2 && (text[0] == '\'' || text[0] == '"') && text[n-1] == text[0] && isScheduleLiteral(text[1:n-1]) {
		return text[1 : n-1]
	}
	if isScheduleLiteral(text) && !isAllDigits(text) {
		// Digits and operators, such as 60-30, which are no literal's value.
		return "(" + text + ")"
	}
	return text
}

// scheduleText is the inverse of scheduleValue.
func scheduleText(value string) string {
	if isScheduleLiteral(value) && !isAllDigits(value) {
		return "'" + value + "'"
	}
	return value
}

// isScheduleLiteral reports whether s holds only what a time or an interval is
// written with.
func isScheduleLiteral(s string) bool {
	return s != "" && strings.Trim(s, "0123456789 :.-") == ""
}

// accountName returns user@host for an account as a statement quotes it.
func accountName(account string) string {
	var b strings.Builder
	for i := 0; i < len(account); i++ {
		quote := account[i]
		if quote == ' ' {
			continue
		}
		if quote != '`' && quote != '\'' && quote != '"' {
			b.WriteByte(quote)
			continue
		}
		for i++; i < len(account); i++ {
			if account[i] == quote {
				if i+1 == len(account) || account[i+1] != quote {
					break
				}
				i++
			}
			b.WriteByte(account[i])
		}
	}
	return b.String()
}

// quotedAccount is the inverse of accountName. A host holds no '@'.
func quotedAccount(account string) string {
	i := strings.LastIndexByte(account, '@')
	switch {
	case i >= 0:
		return quoteIdent(account[:i]) + "@" + quoteIdent(account[i+1:])
	case account == "" || strings.HasPrefix(strings.ToUpper(account), "CURRENT_"):
		return account
	default:
		return quoteIdent(account)
	}
}

// eventSchedule returns the ON SCHEDULE clause of an event.
func eventSchedule(event *metadata.EventMetadata) string {
	if event.GetExecuteAt() != "" {
		return "AT " + scheduleText(event.GetExecuteAt())
	}
	schedule := "EVERY " + scheduleText(event.GetIntervalValue()) + " " + event.GetIntervalField()
	if event.GetStarts() != "" {
		schedule += " STARTS " + scheduleText(event.GetStarts())
	}
	if event.GetEnds() != "" {
		schedule += " ENDS " + scheduleText(event.GetEnds())
	}
	return schedule
}

func onCompletion(event *metadata.EventMetadata) string {
	if event.GetOnCompletionPreserve() {
		return "PRESERVE"
	}
	return "NOT PRESERVE"
}

func eventStatusText(status metadata.EventMetadata_Status) string {
	switch status {
	case metadata.EventMetadata_STATUS_DISABLED:
		return "DISABLE"
	case metadata.EventMetadata_STATUS_REPLICA_DISABLED:
		// SHOW CREATE EVENT writes ON REPLICA from MySQL 8.4, which only those
		// releases take. Every release to 9.7.4 takes this one.
		return "DISABLE ON SLAVE"
	default:
		return "ENABLE"
	}
}

// eventCommentEscapes writes a comment as SHOW CREATE EVENT (mysql:5.7.16, 8.0.46 and 8.4.13).
var eventCommentEscapes = strings.NewReplacer("\\", "\\\\", "'", "''", "\n", "\\n", "\r", "\\r", "\x00", "\\0")

// eventStatement returns the CREATE EVENT that makes event, in the form of
// SHOW CREATE EVENT without its DEFINER. noBackslash says that the statement
// runs under NO_BACKSLASH_ESCAPES. An event with no body, which the account may
// not read, has no statement.
func eventStatement(event *metadata.EventMetadata, noBackslash bool) string {
	event = upgradedEvent(event)
	if event.GetDefinition() != "" {
		// It has no body, so it is no CREATE EVENT.
		return textDefinition(event.GetDefinition())
	}
	if event.GetBody() == "" {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE EVENT %s ON SCHEDULE %s", quoteIdent(event.GetName()), eventSchedule(event))
	b.WriteString(" ON COMPLETION " + onCompletion(event) + " " + eventStatusText(event.GetStatus()))
	if comment := event.GetComment(); comment != "" {
		if noBackslash {
			comment = strings.ReplaceAll(comment, "'", "''")
		} else {
			comment = eventCommentEscapes.Replace(comment)
		}
		fmt.Fprintf(&b, " COMMENT '%s'", comment)
	}
	b.WriteString(" DO " + event.GetBody())
	return b.String()
}

// loadEvent installs a synced event. One that this parser does not read, whose
// body is of a newer release, is held as text.
func (c *Catalog) loadEvent(event *metadata.EventMetadata) error {
	event = upgradedEvent(event)
	if event.GetDefinition() != "" {
		return errors.New("not a CREATE EVENT statement")
	}
	db := c.GetDatabase(c.CurrentDatabase())
	stmt, err := parseFirstStatement[*nodes.CreateEventStmt](eventStatement(event, false))
	text := eventStatement(event, noBackslashEscapes(event.GetSqlMode()))
	if text != "" && (err != nil || sqlModeReadsAsText(event.GetSqlMode())) {
		err = c.defineEventText(db, event.GetName(), createHeader{}, text, nil)
	} else if err == nil {
		err = c.DefineEvent(stmt)
	}
	if err != nil {
		return err
	}
	if e := db.Events[toLower(event.GetName())]; e != nil {
		e.Definer = quotedAccount(event.GetDefiner())
	}
	return nil
}

// eventMetadata states an event of the catalog.
func eventMetadata(e *Event) *metadata.EventMetadata {
	statement := showCreateEvent(e)
	var lex mysqlparser.LexOptions
	if e.Definition != "" {
		lex = sqlModeLexOptions(e.SQLMode)
	}
	event, _, ok := eventParts(statement, lex)
	if !ok {
		event = &metadata.EventMetadata{}
	}
	event.Name = e.Name
	event.Definer = accountName(e.Definer)
	if e.HasSessionContext {
		event.SqlMode = e.SQLMode
		event.CharacterSetClient = e.CharacterSetClient
		event.CollationConnection = e.CollationConnection
		event.TimeZone = e.TimeZone
	}
	return event
}

// noBackslashEscapes reports whether a sql_mode reads a backslash as itself.
func noBackslashEscapes(sqlMode string) bool {
	return strings.Contains(strings.ToUpper(sqlMode), "NO_BACKSLASH_ESCAPES")
}

// sqlModeLexOptions is how a text written under a sql_mode is read.
func sqlModeLexOptions(sqlMode string) mysqlparser.LexOptions {
	return mysqlparser.LexOptions{ANSIQuotes: sqlModeReadsAsText(sqlMode), NoBackslashEscapes: noBackslashEscapes(sqlMode)}
}
