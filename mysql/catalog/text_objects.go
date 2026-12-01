package catalog

import (
	"cmp"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// A stored program created under an sql_mode with ANSI_QUOTES writes '"' around
// identifiers, which omni's parser reads as a string. The catalog holds such a
// function, procedure or event as its CREATE statement's text, and such a
// trigger from its header, as a trigger's body is held as text anyway. The
// program compares by its text and sql_mode, and is created under its own
// sql_mode.

// sqlModeReadsAsText reports whether a program created under mode is held as
// text: the mode quotes identifiers with '"', alone or through ANSI (or a
// combination MySQL 5.7 still accepts).
func sqlModeReadsAsText(mode string) bool {
	for _, m := range strings.Split(strings.ToUpper(mode), ",") {
		switch strings.TrimSpace(m) {
		case "ANSI_QUOTES", "ANSI", "DB2", "MAXDB", "MSSQL", "ORACLE", "POSTGRESQL":
			return true
		}
	}
	return false
}

// sameSQLMode compares two sql_mode lists as the sets of modes they turn on.
func sameSQLMode(a, b string) bool {
	return expandSQLModeForRead(a) == expandSQLModeForRead(b)
}

// textDefinition is the text a program is held by and compared as: the
// statement without DEFINER, which SHOW CREATE writes and a migration leaves
// out, or the surrounding space and terminator.
func textDefinition(definition string) string {
	return strings.TrimSuffix(strings.TrimSpace(stripLeadingDefiner(strings.TrimSpace(definition))), ";")
}

// qualifiedText is the CREATE text of a program held as text with its name
// qualified by database and quoted in backticks, as the other statements of a
// migration name their objects, unless the text names a database itself.
func qualifiedText(definition, database string) string {
	h, ok := scanCreateHeader(definition)
	if !ok || h.schema != "" || database == "" {
		return definition
	}
	return definition[:h.nameStart] + migrationQuoteIdent(database) + "." + migrationQuoteIdent(h.name) + definition[h.nameEnd:]
}

// defineRoutineText installs a function or procedure held as text.
func (c *Catalog) defineRoutineText(db *Database, name string, isProcedure bool, h createHeader, definition string, ctx *SessionContext) error {
	routines := db.Functions
	if isProcedure {
		routines = db.Procedures
	}
	key := toLower(name)
	if _, exists := routines[key]; exists {
		if h.ifNotExists {
			return nil
		}
		if isProcedure {
			return errDupProcedure(name)
		}
		return errDupFunction(name)
	}
	r := &Routine{
		Name:            name,
		Database:        db,
		IsProcedure:     isProcedure,
		Definition:      textDefinition(definition),
		Characteristics: map[string]string{},
	}
	if ctx != nil {
		r.SQLMode, r.HasSessionContext = ctx.SQLMode, true
	}
	// The signature is read where the text parses once its '"' identifiers are in
	// backticks, so that a call to the function resolves its return type.
	if quoted, ok := backtickQuoted(r.Definition); ok {
		if stmt, err := parseRoutine(quoted, isProcedure); err == nil {
			for _, p := range stmt.Params {
				r.Params = append(r.Params, &RoutineParam{Direction: p.Direction, Name: p.Name, TypeName: formatParamType(p.TypeName)})
			}
			if stmt.Returns != nil {
				r.Returns = formatReturnType(stmt.Returns, db.Charset)
			}
			for _, ch := range stmt.Characteristics {
				r.Characteristics[ch.Name] = ch.Value
			}
		}
	}
	routines[key] = r
	return nil
}

// backtickQuoted is text with each '"'-quoted token quoted in backticks, which
// reads it as the ANSI_QUOTES modes do, at the same offsets. ok is false where
// such a token holds a quote character, whose requoting would move them.
func backtickQuoted(text string) (string, bool) {
	b := []byte(text)
	for _, tok := range mysqlparser.Tokenize(text) {
		if tok.End-tok.Loc < 2 || text[tok.Loc] != '"' || text[tok.End-1] != '"' {
			continue
		}
		if strings.ContainsAny(text[tok.Loc+1:tok.End-1], "\"`") {
			return "", false
		}
		b[tok.Loc], b[tok.End-1] = '`', '`'
	}
	return string(b), true
}

// defineEventText installs an event held as text.
func (c *Catalog) defineEventText(db *Database, name string, h createHeader, definition string, ctx *SessionContext) error {
	key := toLower(name)
	if _, exists := db.Events[key]; exists {
		if h.ifNotExists {
			return nil
		}
		return errDupEvent(name)
	}
	e := &Event{Name: name, Database: db, Definition: textDefinition(definition)}
	if ctx != nil {
		e.SQLMode, e.HasSessionContext = ctx.SQLMode, true
	}
	db.Events[key] = e
	return nil
}

// textTriggerStmt is the statement of a trigger held as text, with the body
// left unparsed.
func textTriggerStmt(h createHeader, text string) *nodes.CreateTriggerStmt {
	stmt := &nodes.CreateTriggerStmt{
		Schema:      h.schema,
		IfNotExists: h.ifNotExists,
		Name:        h.name,
		Timing:      h.timing,
		Event:       h.event,
		Table:       &nodes.TableRef{Schema: h.tableSchema, Name: h.table},
		BodyText:    strings.TrimSpace(text[h.bodyStart:]),
	}
	if h.orderName != "" {
		stmt.Order = &nodes.TriggerOrder{Follows: h.follows, TriggerName: h.orderName}
	}
	return stmt
}

// withUnstatedFrom is the session a program held as text is created under:
// its own, whose sql_mode its text is read in, with each other part an SDL
// leaves unstated taken from old, the program it recreates, when known.
func withUnstatedFrom(own SessionContext, old *SessionContext) SessionContext {
	if old != nil {
		own.CharacterSetClient = cmp.Or(own.CharacterSetClient, old.CharacterSetClient)
		own.CollationConnection = cmp.Or(own.CollationConnection, old.CollationConnection)
		own.TimeZone = cmp.Or(own.TimeZone, old.TimeZone)
	}
	return own
}

// textTrigger reports whether a trigger's known sql_mode reads as text.
func textTrigger(t *Trigger) bool {
	return t != nil && t.HasSessionContext && sqlModeReadsAsText(t.SQLMode)
}

// createHeader is what the start of a CREATE FUNCTION, PROCEDURE, EVENT or
// TRIGGER statement names.
type createHeader struct {
	start       int // offset of CREATE
	kind        string
	ifNotExists bool
	schema      string
	name        string
	nameStart   int // offset of the name, or of its database where one is written
	nameEnd     int // offset just past the name

	// A trigger's timing, event, table and order, and where its body starts.
	timing, event      string
	tableSchema, table string
	tableStart         int
	follows            bool
	orderName          string
	bodyStart          int
}

// scanCreateHeader reads the header of a stored-program CREATE statement:
//
//	CREATE [DEFINER = account] {FUNCTION | PROCEDURE | EVENT} [IF NOT EXISTS] [db.]name
//	CREATE [DEFINER = account] TRIGGER [IF NOT EXISTS] [db.]name {BEFORE | AFTER}
//	    {INSERT | UPDATE | DELETE} ON [db.]table FOR EACH ROW [{FOLLOWS | PRECEDES} name]
//
// It reads '"' as quoting an identifier, as every sql_mode that holds a
// program as text does. ok is false for any other statement.
func scanCreateHeader(text string) (h createHeader, ok bool) {
	s := headerScanner{text: text}
	s.skip()
	h.start = s.pos
	if !s.word("CREATE") {
		return h, false
	}
	if s.word("DEFINER") {
		if !s.symbol('=') {
			return h, false
		}
		end, ok := scanDefinerAccount(text, s.pos)
		if !ok {
			return h, false
		}
		s.pos = end
		s.skip()
	}
	for _, kind := range []string{"FUNCTION", "PROCEDURE", "EVENT", "TRIGGER"} {
		if s.word(kind) {
			h.kind = kind
			break
		}
	}
	if h.kind == "" {
		return h, false
	}
	if s.word("IF") {
		if !s.word("NOT") || !s.word("EXISTS") {
			return h, false
		}
		h.ifNotExists = true
	}
	h.nameStart = s.pos
	if h.schema, h.name, ok = s.qualifiedIdent(); !ok {
		return h, false
	}
	h.nameEnd = s.identEnd
	if h.kind != "TRIGGER" {
		return h, true
	}
	if h.timing = s.oneOf("BEFORE", "AFTER"); h.timing == "" {
		return h, false
	}
	if h.event = s.oneOf("INSERT", "UPDATE", "DELETE"); h.event == "" || !s.word("ON") {
		return h, false
	}
	h.tableStart = s.pos
	if h.tableSchema, h.table, ok = s.qualifiedIdent(); !ok {
		return h, false
	}
	if !s.word("FOR") || !s.word("EACH") || !s.word("ROW") {
		return h, false
	}
	if order := s.oneOf("FOLLOWS", "PRECEDES"); order != "" {
		h.follows = order == "FOLLOWS"
		if h.orderName, ok = s.ident(); !ok {
			return h, false
		}
	}
	h.bodyStart = s.pos
	return h, true
}

// headerScanner reads the words of a statement header, skipping the space
// and comments between them.
type headerScanner struct {
	text     string
	pos      int
	identEnd int // offset just past the last identifier read
}

func (s *headerScanner) skip() {
	for s.pos < len(s.text) {
		rest := s.text[s.pos:]
		switch {
		case rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\n' || rest[0] == '\r':
			s.pos++
		case rest[0] == '#' || strings.HasPrefix(rest, "-- ") || strings.HasPrefix(rest, "--\t") || strings.HasPrefix(rest, "--\n"):
			end := strings.IndexByte(rest, '\n')
			if end < 0 {
				end = len(rest) - 1
			}
			s.pos += end + 1
		case strings.HasPrefix(rest, "/*") && !strings.HasPrefix(rest, "/*!"):
			end := strings.Index(rest[2:], "*/")
			if end < 0 {
				s.pos = len(s.text)
				return
			}
			s.pos += end + 4
		default:
			return
		}
	}
}

// word consumes kw, an upper-case keyword, if it comes next.
func (s *headerScanner) word(kw string) bool {
	end := s.pos + len(kw)
	if end > len(s.text) || !strings.EqualFold(s.text[s.pos:end], kw) || (end < len(s.text) && isHeaderIdentByte(s.text[end])) {
		return false
	}
	s.pos = end
	s.skip()
	return true
}

// oneOf consumes the first of kws that comes next and returns it, or "".
func (s *headerScanner) oneOf(kws ...string) string {
	if i := slices.IndexFunc(kws, s.word); i >= 0 {
		return kws[i]
	}
	return ""
}

func (s *headerScanner) symbol(b byte) bool {
	if s.pos >= len(s.text) || s.text[s.pos] != b {
		return false
	}
	s.pos++
	s.skip()
	return true
}

// qualifiedIdent consumes [db.]name.
func (s *headerScanner) qualifiedIdent() (schema, name string, ok bool) {
	if name, ok = s.ident(); !ok {
		return "", "", false
	}
	if s.symbol('.') {
		schema = name
		if name, ok = s.ident(); !ok {
			return "", "", false
		}
	}
	return schema, name, true
}

// ident consumes an identifier, bare or quoted in backticks or '"', and
// returns it unquoted.
func (s *headerScanner) ident() (string, bool) {
	if s.pos >= len(s.text) {
		return "", false
	}
	if q := s.text[s.pos]; q == '`' || q == '"' {
		var b strings.Builder
		for i := s.pos + 1; i < len(s.text); i++ {
			if s.text[i] != q {
				b.WriteByte(s.text[i])
				continue
			}
			if i+1 < len(s.text) && s.text[i+1] == q {
				b.WriteByte(q)
				i++
				continue
			}
			s.pos, s.identEnd = i+1, i+1
			s.skip()
			return b.String(), b.Len() > 0
		}
		return "", false
	}
	start := s.pos
	for s.pos < len(s.text) && isHeaderIdentByte(s.text[s.pos]) {
		s.pos++
	}
	if s.pos == start {
		return "", false
	}
	name := s.text[start:s.pos]
	s.identEnd = s.pos
	s.skip()
	return name, true
}

// isHeaderIdentByte reports whether b continues an unquoted identifier: a
// letter, digit, '_' or '$', or a byte of a multibyte character.
func isHeaderIdentByte(b byte) bool {
	return b >= 0x80 || b == '_' || b == '$' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// sdlText is a statement of an SDL text that LoadSDL holds as text, with the
// database and sql_mode current where it is written.
type sdlText struct {
	header   createHeader
	text     string
	offset   int // of the statement in the SDL
	database string
	sqlMode  string
}

// sdlTexts finds the statements of an SDL text held as text: a CREATE
// FUNCTION, PROCEDURE, EVENT or TRIGGER written under an sql_mode that reads
// as text. It returns them, and sql with each of them blanked out, byte for
// byte, so that parsing the rest keeps every offset. The sql_mode and database,
// defaultDB until a USE, are followed through the SET and USE statements in
// written order.
func sdlTexts(sql, defaultDB string) ([]sdlText, string) {
	var texts []sdlText
	var blanked []byte
	scratch := New()
	sqlMode, database := "", defaultDB
	for _, seg := range mysqlparser.Split(sql) {
		if seg.Empty() {
			continue
		}
		if h, ok := scanCreateHeader(seg.Text); ok && sqlModeReadsAsText(sqlMode) && splitsAsWritten(seg.Text, sqlMode) {
			// The text ends at its last token: a comment before the ';' is no part of it.
			text := seg.Text[h.start:]
			if tokens := mysqlparser.Tokenize(text); len(tokens) > 0 {
				text = text[:tokens[len(tokens)-1].End]
			}
			h.bodyStart -= h.start
			h.nameStart -= h.start
			h.tableStart -= h.start
			texts = append(texts, sdlText{header: h, text: text, offset: seg.ByteStart + h.start, database: database, sqlMode: sqlMode})
			if blanked == nil {
				blanked = []byte(sql)
			}
			for i := seg.ByteStart; i < seg.ByteEnd; i++ {
				if blanked[i] != '\n' {
					blanked[i] = ' '
				}
			}
			continue
		}
		s := headerScanner{text: seg.Text}
		s.skip()
		if !s.word("SET") && !s.word("USE") {
			continue
		}
		list, err := mysqlparser.Parse(seg.Text)
		if err != nil {
			// The whole text is parsed again, which reports the error where it is.
			continue
		}
		for _, stmt := range list.Items {
			if use, ok := stmt.(*nodes.UseStmt); ok {
				database = use.Database
				continue
			}
			_ = scratch.processUtility(stmt, seg.Text)
			sqlMode = scratch.session.SQLMode
		}
	}
	if blanked == nil {
		return nil, sql
	}
	return texts, string(blanked)
}

// SDLParseText returns an SDL text as a check that parses it in the default
// sql_mode, as Bytebase's release check does, should read it: each statement
// LoadSDL holds as text and each SET of the session sql_mode alone are blanked
// out byte for byte, so that parsing the rest keeps every offset.
func SDLParseText(sql string) string {
	_, parsed := sdlTexts(sql, "")
	var blanked []byte
	for _, seg := range mysqlparser.Split(parsed) {
		if seg.Empty() || !setsOnlySQLMode(seg.Text) {
			continue
		}
		if blanked == nil {
			blanked = []byte(parsed)
		}
		for i := seg.ByteStart; i < seg.ByteEnd; i++ {
			if blanked[i] != '\n' {
				blanked[i] = ' '
			}
		}
	}
	if blanked == nil {
		return parsed
	}
	return string(blanked)
}

// setsOnlySQLMode reports whether text is one SET statement whose every
// assignment is to the session sql_mode.
func setsOnlySQLMode(text string) bool {
	list, err := mysqlparser.Parse(text)
	if err != nil || list == nil || len(list.Items) != 1 {
		return false
	}
	set, ok := list.Items[0].(*nodes.SetStmt)
	if !ok {
		return false
	}
	scope := setScopeSession
	for _, asgn := range set.Assignments {
		if normalizeSetVariableName(asgn.Column) != "sql_mode" || resolveSetAssignmentScope(asgn, &scope) != setScopeSession {
			return false
		}
	}
	return true
}

// splitsAsWritten reports whether the splitter, which reads a backslash as an
// escape, ends a statement where the server does under mode: no '"' identifier
// holds a backslash, nor, under NO_BACKSLASH_ESCAPES, a string. Otherwise the
// splitter can read on past the quote that ends it, so the statement is parsed
// instead, which reports where it goes wrong.
func splitsAsWritten(text, mode string) bool {
	noEscapes := strings.Contains(","+strings.ToUpper(strings.ReplaceAll(mode, " ", ""))+",", ",NO_BACKSLASH_ESCAPES,")
	for _, tok := range mysqlparser.Tokenize(text) {
		if tok.End <= tok.Loc {
			continue
		}
		quoted := text[tok.Loc:tok.End]
		if (quoted[0] == '"' || (noEscapes && quoted[0] == '\'')) && strings.Contains(quoted, "\\") {
			return false
		}
	}
	return true
}

// installSDLText installs a function, procedure or event LoadSDL held as
// text, in the database it names or, unqualified, the one current where it
// is written.
func (c *Catalog) installSDLText(t sdlText) error {
	name := t.header.schema
	if name == "" {
		name = t.database
	}
	if name == "" {
		return errNoDatabaseSelected()
	}
	db, err := c.resolveDatabase(name)
	if err != nil {
		return err
	}
	ctx := &SessionContext{SQLMode: t.sqlMode}
	if t.header.kind == "EVENT" {
		return c.defineEventText(db, t.header.name, t.header, t.text, ctx)
	}
	return c.defineRoutineText(db, t.header.name, t.header.kind == "PROCEDURE", t.header, t.text, ctx)
}

// installSDLTexts installs the functions, procedures and events LoadSDL held
// as text whose database exists, or every one when final, and returns the
// rest. LoadSDL calls it as it creates databases, so that a view finds the
// functions written before it. Its triggers run with the parsed statements.
func (c *Catalog) installSDLTexts(texts []sdlText, final bool) ([]sdlText, error) {
	var rest []sdlText
	for _, t := range texts {
		if t.header.kind == "TRIGGER" {
			continue
		}
		if name := cmp.Or(t.header.schema, t.database); !final && name != "" && c.GetDatabase(name) == nil {
			rest = append(rest, t)
			continue
		}
		if err := c.installSDLText(t); err != nil {
			return nil, err
		}
	}
	return rest, nil
}

// mergeSDLTextTriggers places the statement of each trigger held as text
// among the parsed statements where the SDL writes it, so that it is ordered
// among its table's triggers as written. It returns the statements and the
// sql_mode of each trigger statement it added.
func mergeSDLTextTriggers(stmts []nodes.Node, texts []sdlText) ([]nodes.Node, map[nodes.Node]string) {
	modes := make(map[nodes.Node]string)
	for _, t := range texts {
		if t.header.kind != "TRIGGER" {
			continue
		}
		stmt := textTriggerStmt(t.header, t.text)
		stmt.Loc = nodes.Loc{Start: t.offset, End: t.offset + len(t.text)}
		at := slices.IndexFunc(stmts, func(n nodes.Node) bool { return sdlStmtStart(n) > t.offset })
		if at < 0 {
			at = len(stmts)
		}
		stmts = slices.Insert(stmts, at, nodes.Node(stmt))
		modes[stmt] = t.sqlMode
	}
	return stmts, modes
}

// sdlStmtStart is the offset of a statement LoadSDL accepts, or -1.
func sdlStmtStart(n nodes.Node) int {
	switch s := n.(type) {
	case *nodes.CreateTableStmt:
		return s.Loc.Start
	case *nodes.CreateDatabaseStmt:
		return s.Loc.Start
	case *nodes.CreateIndexStmt:
		return s.Loc.Start
	case *nodes.CreateViewStmt:
		return s.Loc.Start
	case *nodes.CreateFunctionStmt:
		return s.Loc.Start
	case *nodes.CreateTriggerStmt:
		return s.Loc.Start
	case *nodes.CreateEventStmt:
		return s.Loc.Start
	case *nodes.UseStmt:
		return s.Loc.Start
	case *nodes.SetStmt:
		return s.Loc.Start
	}
	return -1
}

// stampTextTrigger records on the trigger stmt created the sql_mode the SDL
// created it under.
func (c *Catalog) stampTextTrigger(stmt *nodes.CreateTriggerStmt, mode string) {
	db := c.GetDatabase(stmt.Schema)
	if stmt.Schema == "" {
		db = c.GetDatabase(c.CurrentDatabase())
	}
	if db == nil {
		return
	}
	if tr := db.Triggers[toLower(stmt.Name)]; tr != nil {
		tr.SQLMode, tr.CharacterSetClient, tr.CollationConnection, tr.HasSessionContext = mode, "", "", true
	}
}
