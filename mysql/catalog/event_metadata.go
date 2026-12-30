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
// its CREATE EVENT. An event whose statement does not read is left as it is.
func UpgradeMetadata(meta *metadata.DatabaseSchemaMetadata) {
	for _, schema := range meta.GetSchemas() {
		for i, event := range schema.GetEvents() {
			schema.Events[i] = upgradedEvent(event)
		}
	}
}

// upgradedEvent returns an event by its parts: event itself, or the parts of
// the CREATE EVENT that an older sync stored. It returns event where that
// statement does not read. SHOW CREATE EVENT doubles the backslashes of a
// comment under every sql_mode.
func upgradedEvent(event *metadata.EventMetadata) *metadata.EventMetadata {
	if event.GetDefinition() == "" {
		return event
	}
	parts, err := eventParts(event.GetDefinition(), mysqlparser.LexOptions{ANSIQuotes: true})
	if err != nil {
		return event
	}
	parts.Name = event.GetName()
	parts.TimeZone = event.GetTimeZone()
	parts.SqlMode = event.GetSqlMode()
	parts.CharacterSetClient = event.GetCharacterSetClient()
	parts.CollationConnection = event.GetCollationConnection()
	return parts
}

// EventBody returns the body of the server's CREATE EVENT statement, or "" for
// one that does not read, such as one with a clause no field holds.
func EventBody(statement string) string {
	parts, err := eventParts(statement, mysqlparser.LexOptions{ANSIQuotes: true})
	if err != nil {
		return ""
	}
	return parts.GetBody()
}

// eventParts returns the parts a CREATE EVENT states, whose header lex reads. A
// server's header writes no string in '"', and quotes names so under ANSI_QUOTES.
// The body is cut as text, so one written under any sql_mode reads.
func eventParts(statement string, lex mysqlparser.LexOptions) (*metadata.EventMetadata, error) {
	header, body, ok := cutEventBody(statement, lex)
	if !ok {
		return nil, errors.New("not a CREATE EVENT statement")
	}
	list, err := mysqlparser.ParseWithOptions(header+"\nDO SELECT 1", mysqlparser.ParseOptions{Lex: lex})
	if err != nil {
		return nil, err
	}
	var stmt *nodes.CreateEventStmt
	if list != nil && len(list.Items) == 1 {
		stmt, _ = list.Items[0].(*nodes.CreateEventStmt)
	}
	if stmt == nil {
		return nil, errors.New("not a CREATE EVENT statement")
	}
	event := &metadata.EventMetadata{
		Name:                 stmt.Name,
		Definer:              accountName(eventDefiner(header, lex)),
		Comment:              stmt.Comment,
		OnCompletionPreserve: canonicalOnCompletion(stmt.OnCompletion) == "PRESERVE",
		Body:                 body,
	}
	switch canonicalEventStatus(stmt.Enable) {
	case "DISABLE":
		event.Status = metadata.EventMetadata_STATUS_DISABLED
	case "DISABLE ON SLAVE":
		event.Status = metadata.EventMetadata_STATUS_REPLICA_DISABLED
	default:
		event.Status = metadata.EventMetadata_STATUS_ENABLED
	}
	if stmt.Schedule != nil {
		setEventSchedule(event, stmt.Schedule.RawText)
	}
	return event, nil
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
// not read, has no statement, and one stored as a statement that does not read
// as parts has that statement.
func eventStatement(event *metadata.EventMetadata, noBackslash bool) string {
	event = upgradedEvent(event)
	if event.GetDefinition() != "" {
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

// loadEvent installs a synced event.
func (c *Catalog) loadEvent(event *metadata.EventMetadata) error {
	asText := sqlModeReadsAsText(event.GetSqlMode())
	event = upgradedEvent(event)
	statement := eventStatement(event, asText && noBackslashEscapes(event.GetSqlMode()))
	var err error
	db := c.GetDatabase(c.CurrentDatabase())
	if asText && statement != "" {
		err = c.defineEventText(db, event.GetName(), createHeader{}, statement, nil)
	} else {
		var stmt *nodes.CreateEventStmt
		if stmt, err = parseFirstStatement[*nodes.CreateEventStmt](statement); err == nil {
			err = c.DefineEvent(stmt)
		}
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
	event, err := eventParts(statement, lex)
	if err != nil {
		event = &metadata.EventMetadata{Definition: statement}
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
