package catalog

import (
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
	mariadbparser "github.com/bytebase/omni/mariadb/parser"
)

// The catalog holds some stored programs as their CREATE statement's text
// instead of parsing them: a package, whose body omni's parser does not read,
// and a function or procedure created under an sql_mode with ANSI_QUOTES,
// such as ORACLE, whose grammar omni's parser does not read either. Such an
// object is compared by its text and sql_mode, and recreated from its text.

// sqlModeReadsAsText reports whether a routine created under mode is held as
// text: the mode quotes identifiers with '"', alone or through a combination
// that implies ANSI_QUOTES (measured on mariadb:11.4.13).
func sqlModeReadsAsText(mode string) bool {
	for _, m := range strings.Split(strings.ToUpper(mode), ",") {
		switch strings.TrimSpace(m) {
		case "ANSI_QUOTES", "ANSI", "DB2", "MAXDB", "MSSQL", "ORACLE", "POSTGRESQL":
			return true
		}
	}
	return false
}

// PackagePart is a package's specification or body as the CREATE statement
// that made it, with the session it was created under.
type PackagePart struct {
	Definition          string
	SQLMode             string
	CharacterSetClient  string
	CollationConnection string
	// HasSessionContext records that the fields above were known, so an
	// empty sql_mode is told apart from an unknown one.
	HasSessionContext bool
}

// Package is a MariaDB package: its specification and, once created, its body.
type Package struct {
	Name     string
	Database *Database
	Spec     *PackagePart
	Body     *PackagePart // nil while the package has no body
}

// textDefinition is the text a stored program is held by and compared as:
// the statement without OR REPLACE and DEFINER, which SHOW CREATE writes
// neither of as it was given, or the surrounding space and terminator.
func textDefinition(definition string) string {
	def := strings.TrimSpace(definition)
	s := headerScanner{text: def}
	if s.word("CREATE") && s.word("OR") && s.word("REPLACE") {
		def = "CREATE " + def[s.pos:]
	}
	return strings.TrimSuffix(strings.TrimSpace(stripLeadingDefiner(def)), ";")
}

// delimitedText wraps the CREATE of a routine held as text in DELIMITER ;;, so
// that a splitter keeps with it the declarations ORACLE writes before BEGIN,
// each ending in ';'. It ends in "DELIMITER ;" and a newline, so a ';' written
// after it ends an empty statement.
func delimitedText(definition string) string {
	return "DELIMITER ;;\n" + definition + ";;\nDELIMITER ;\n"
}

// qualifiedText is the CREATE text of a program held as text with its name
// qualified by database, as the other statements of a migration name their
// objects, unless the text names a database itself.
func qualifiedText(definition, database string) string {
	h, ok := scanCreateHeader(definition)
	if !ok || h.schema != "" || database == "" {
		return definition
	}
	return definition[:h.nameStart] + migrationQuoteIdent(database) + "." + definition[h.nameStart:]
}

// defineRoutineText installs a function or procedure held as text.
func (c *Catalog) defineRoutineText(db *Database, name string, isProcedure bool, h createHeader, definition string, ctx *SessionContext) error {
	routines := db.Functions
	if isProcedure {
		routines = db.Procedures
	}
	key := toLower(name)
	if _, exists := routines[key]; exists && !h.orReplace {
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
		r.SQLMode, r.CharacterSetClient, r.CollationConnection = ctx.SQLMode, ctx.CharacterSetClient, ctx.CollationConnection
		r.HasSessionContext = true
	}
	routines[key] = r
	return nil
}

// definePackageText installs a package's specification or body. A body needs
// its specification (1305), and a second specification or body of a name is
// refused unless it replaces the first or IF NOT EXISTS keeps it (1304), as on
// mariadb:11.4.13.
func (c *Catalog) definePackageText(db *Database, name string, body bool, h createHeader, definition string, ctx *SessionContext) error {
	key := toLower(name)
	pkg := db.Packages[key]
	part := &PackagePart{Definition: textDefinition(definition)}
	if ctx != nil {
		part.SQLMode, part.CharacterSetClient, part.CollationConnection = ctx.SQLMode, ctx.CharacterSetClient, ctx.CollationConnection
		part.HasSessionContext = true
	}
	kind := "PACKAGE"
	if body {
		kind = "PACKAGE BODY"
	}
	switch {
	case body && pkg == nil:
		return &Error{Code: ErrNoSuchFunction, SQLState: sqlState(ErrNoSuchFunction), Message: "PACKAGE " + db.Name + "." + name + " does not exist"}
	case (body && pkg.Body != nil || !body && pkg != nil) && !h.orReplace:
		if h.ifNotExists {
			return nil
		}
		return &Error{Code: ErrDupFunction, SQLState: sqlState(ErrDupFunction), Message: kind + " " + name + " already exists"}
	case body:
		pkg.Body = part
	default:
		// Replacing a specification drops the body (mariadb:11.4.13).
		db.Packages[key] = &Package{Name: name, Database: db, Spec: part}
	}
	return nil
}

// createHeader is what the start of a CREATE FUNCTION, PROCEDURE or PACKAGE
// [BODY] statement names.
type createHeader struct {
	start       int // offset of CREATE
	isProcedure bool
	isPackage   bool
	isBody      bool
	orReplace   bool
	ifNotExists bool
	schema      string
	name        string
	nameStart   int // offset of the name, or of its database where one is written
}

// scanCreateHeader reads the header of a stored-program CREATE statement:
//
//	CREATE [OR REPLACE] [DEFINER = account] [AGGREGATE]
//	    {FUNCTION | PROCEDURE | PACKAGE [BODY]} [IF NOT EXISTS] [db.]name
//
// It reads '"' as quoting an identifier, as every sql_mode that holds a
// routine as text does; a package of another mode writes its name unquoted
// or in backticks. ok is false for any other statement.
func scanCreateHeader(text string) (h createHeader, ok bool) {
	s := headerScanner{text: text}
	s.skip()
	h.start = s.pos
	if !s.word("CREATE") {
		return h, false
	}
	if s.word("OR") {
		if !s.word("REPLACE") {
			return h, false
		}
		h.orReplace = true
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
	switch {
	case s.word("FUNCTION"):
	case s.word("AGGREGATE"):
		if !s.word("FUNCTION") {
			return h, false
		}
	case s.word("PROCEDURE"):
		h.isProcedure = true
	case s.word("PACKAGE"):
		h.isPackage = true
		h.isBody = s.word("BODY")
	default:
		return h, false
	}
	if s.word("IF") {
		if !s.word("NOT") || !s.word("EXISTS") {
			return h, false
		}
		h.ifNotExists = true
	}
	h.nameStart = s.pos
	name, ok := s.ident()
	if !ok {
		return h, false
	}
	if s.symbol('.') {
		h.schema = name
		if name, ok = s.ident(); !ok {
			return h, false
		}
	}
	h.name = name
	return h, true
}

// headerScanner reads the words of a statement header, skipping the space
// and comments between them.
type headerScanner struct {
	text string
	pos  int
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
		case strings.HasPrefix(rest, "/*") && !strings.HasPrefix(rest, "/*!") && !strings.HasPrefix(rest, "/*M!"):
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

func (s *headerScanner) symbol(b byte) bool {
	if s.pos >= len(s.text) || s.text[s.pos] != b {
		return false
	}
	s.pos++
	s.skip()
	return true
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
			s.pos = i + 1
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
	database string
	// session is what the SDL set before it: the sql_mode, known when modeSet,
	// and the character set and collation where SET NAMES or the like named them.
	session SessionContext
	modeSet bool
}

// sdlTexts finds the statements of an SDL text held as text: every CREATE
// PACKAGE [BODY], and a CREATE FUNCTION or PROCEDURE written under an sql_mode
// that reads as text. It returns them, and sql with each of them blanked out,
// byte for byte, so that parsing the rest keeps every offset. The sql_mode and
// database are followed through the SET and USE statements in written order.
func sdlTexts(sql string) ([]sdlText, string) {
	var texts []sdlText
	var blanked []byte
	scratch := New()
	var session SessionContext
	modeSet, database := false, ""
	for _, seg := range mariadbparser.Split(sql) {
		if seg.Empty() {
			continue
		}
		h, ok := scanCreateHeader(seg.Text)
		if ok && (h.isPackage || sqlModeReadsAsText(session.SQLMode)) {
			// The text ends at its last token: a comment before the ';' is no part
			// of it, and would swallow a terminator written after it.
			text := seg.Text[h.start:]
			if tokens := mariadbparser.Tokenize(text); len(tokens) > 0 {
				text = text[:tokens[len(tokens)-1].End]
			}
			texts = append(texts, sdlText{header: h, text: text, database: database, session: session, modeSet: modeSet})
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
		list, err := mariadbparser.Parse(seg.Text)
		if err != nil {
			// The whole text is parsed again, which reports the error where it is.
			continue
		}
		for _, stmt := range list.Items {
			if use, ok := stmt.(*nodes.UseStmt); ok {
				database = use.Database
				continue
			}
			before := scratch.session
			_ = scratch.processUtility(stmt, seg.Text)
			after := scratch.session
			if after.SQLMode != before.SQLMode || isSQLModeSet(stmt) {
				session.SQLMode, modeSet = after.SQLMode, after.SQLMode != "DEFAULT"
				if !modeSet {
					session.SQLMode = ""
				}
			}
			if after.CharsetClient != before.CharsetClient || after.CollationConnection != before.CollationConnection {
				session.CharacterSetClient, session.CollationConnection = after.CharsetClient, after.CollationConnection
			}
		}
	}
	if blanked == nil {
		return nil, sql
	}
	return texts, string(blanked)
}

// installSDLText installs a statement LoadSDL held as text, in the database
// it names or, unqualified, the one current where it is written.
func (c *Catalog) installSDLText(t sdlText) error {
	name := t.header.schema
	if name == "" {
		name = t.database
	}
	db, err := c.resolveDatabase(name)
	if err != nil {
		return err
	}
	// The session is known only where the SDL set an sql_mode, '' among them:
	// an unknown one compares with no other.
	var ctx *SessionContext
	if t.modeSet {
		ctx = &t.session
	}
	if t.header.isPackage {
		return c.definePackageText(db, t.header.name, t.header.isBody, t.header, t.text, ctx)
	}
	return c.defineRoutineText(db, t.header.name, t.header.isProcedure, t.header, t.text, ctx)
}

// isSQLModeSet reports whether stmt is a SET that assigns sql_mode.
func isSQLModeSet(stmt nodes.Node) bool {
	set, ok := stmt.(*nodes.SetStmt)
	if !ok {
		return false
	}
	for _, a := range set.Assignments {
		if normalizeSetVariableName(a.Column) == "sql_mode" {
			return true
		}
	}
	return false
}
