package catalog

import (
	"maps"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
	obparser "github.com/bytebase/omni/oceanbase/parser"
)

// maxParseSessionValue bounds the strings a parse session holds: no sql_mode
// is longer, and a script cannot make the check build a string of its choice.
const maxParseSessionValue = 4096

// parseSession is the session a script's statements are lexed in: it follows
// the session sql_mode through the script's SET statements, so that the
// statements after one that turns ANSI_QUOTES on read '"' as an identifier
// quote. It reads a mode written as a string, a name, a number, DEFAULT,
// @@sql_mode, a user variable set to one of these, or their CONCAT; any other
// value leaves the mode as it was.
type parseSession struct {
	sqlMode, globalSQLMode string               // "" is the server's default
	vars                   map[string]modeValue // user variables holding an sql_mode
}

// modeValue is a value a SET may give sql_mode: a list of names, or a number,
// which names the modes of its bits.
type modeValue struct {
	text   string
	number bool
}

// NewParseSession returns a parser session in the default sql_mode.
func NewParseSession() obparser.Session {
	return &parseSession{}
}

func (s *parseSession) clone() *parseSession {
	return &parseSession{sqlMode: s.sqlMode, globalSQLMode: s.globalSQLMode, vars: maps.Clone(s.vars)}
}

func (s *parseSession) ANSIQuotes() bool {
	for _, mode := range strings.Split(strings.ToUpper(s.sqlMode), ",") {
		switch strings.TrimSpace(mode) {
		case "ANSI_QUOTES", "ANSI", "DB2", "MAXDB", "MSSQL", "ORACLE", "POSTGRESQL":
			return true
		}
	}
	return false
}

func (s *parseSession) NoBackslashEscapes() bool {
	for _, mode := range strings.Split(s.sqlMode, ",") {
		if strings.EqualFold(strings.TrimSpace(mode), "NO_BACKSLASH_ESCAPES") {
			return true
		}
	}
	return false
}

func (s *parseSession) Exec(stmt nodes.Node, _ string) {
	set, ok := stmt.(*nodes.SetStmt)
	if !ok {
		return
	}
	scope := ""
	for _, a := range set.Assignments {
		if a.Column == nil {
			continue
		}
		// OceanBase does not carry a scope keyword to the assignments after it.
		scope = strings.ToUpper(a.Scope)
		name := strings.ToLower(a.Column.Column)
		if v, ok := strings.CutPrefix(name, "@"); ok && !strings.HasPrefix(v, "@") {
			if mode, ok := s.value(a.Value); ok {
				if s.vars == nil {
					s.vars = map[string]modeValue{}
				}
				s.vars[v] = mode
			} else {
				delete(s.vars, v)
			}
			continue
		}
		session := scope == "" || scope == "SESSION" || scope == "LOCAL"
		if rest, ok := strings.CutPrefix(name, "@@"); ok {
			name, session = rest, true
			for _, prefix := range []string{"session.", "local.", "global."} {
				if rest, ok := strings.CutPrefix(name, prefix); ok {
					name, session = rest, prefix != "global."
				}
			}
		}
		if name != "sql_mode" {
			continue
		}
		v, ok := s.value(a.Value)
		if d, isDefault := a.Value.(*nodes.DefaultExpr); isDefault && d.Column == "" {
			// A session's DEFAULT is the global mode, and the global one's the server's.
			v, ok = modeValue{}, true
			if session {
				v.text = s.globalSQLMode
			}
		}
		mode := v.text
		// A number sets the modes of its bits, of which OceanBase reads only
		// ANSI_QUOTES's, bit 2.
		if n, err := strconv.ParseInt(mode, 10, 64); v.number && err == nil {
			mode = ""
			if n&(1<<2) != 0 {
				mode = "ANSI_QUOTES"
			}
		}
		if !ok || !validSQLMode(mode) {
			continue
		}
		if session {
			s.sqlMode = mode
		} else {
			s.globalSQLMode = mode
		}
	}
}

// value is the value an expression sets, if the session can tell.
func (s *parseSession) value(expr nodes.ExprNode) (modeValue, bool) {
	switch e := expr.(type) {
	case *nodes.ParenExpr:
		return s.value(e.Expr)
	case *nodes.StringLit:
		return modeValue{text: e.Value}, len(e.Value) <= maxParseSessionValue
	case *nodes.ColumnRef:
		return modeValue{text: e.Column}, e.Table == ""
	case *nodes.IntLit:
		return modeValue{text: strconv.FormatInt(e.Value, 10), number: true}, true
	case *nodes.VariableRef:
		if !e.System {
			v, ok := s.vars[strings.ToLower(e.Name)]
			return v, ok
		}
		if !strings.EqualFold(e.Name, "sql_mode") {
			return modeValue{}, false
		}
		if strings.EqualFold(e.Scope, "GLOBAL") {
			return modeValue{text: s.globalSQLMode}, true
		}
		return modeValue{text: s.sqlMode}, true
	case *nodes.FuncCallExpr:
		if !strings.EqualFold(e.Name, "CONCAT") || e.Schema != "" {
			return modeValue{}, false
		}
		var sb strings.Builder
		for _, arg := range e.Args {
			part, ok := s.value(arg)
			if !ok {
				return modeValue{}, false
			}
			if sb.Len()+len(part.text) > maxParseSessionValue {
				return modeValue{}, false
			}
			sb.WriteString(part.text)
		}
		return modeValue{text: sb.String()}, true
	}
	return modeValue{}, false
}

// sqlModeNames are the modes OceanBase 4.3.5.6 takes by name; it refuses a SET of any other.
var sqlModeNames = map[string]bool{
	"ALLOW_INVALID_DATES": true, "ANSI": true, "ANSI_QUOTES": true, "DB2": true,
	"ERROR_FOR_DIVISION_BY_ZERO": true, "HIGH_NOT_PRECEDENCE": true, "IGNORE_SPACE": true,
	"MAXDB": true, "MSSQL": true, "MYSQL323": true, "MYSQL40": true, "NO_AUTO_CREATE_USER": true,
	"NO_AUTO_VALUE_ON_ZERO": true, "NO_BACKSLASH_ESCAPES": true, "NO_DIR_IN_CREATE": true,
	"NO_ENGINE_SUBSTITUTION": true, "NO_FIELD_OPTIONS": true, "NO_KEY_OPTIONS": true,
	"NO_TABLE_OPTIONS": true, "NO_UNSIGNED_SUBTRACTION": true, "NO_ZERO_DATE": true,
	"NO_ZERO_IN_DATE": true, "ONLY_FULL_GROUP_BY": true, "ORACLE": true,
	"PAD_CHAR_TO_FULL_LENGTH": true, "PIPES_AS_CONCAT": true, "POSTGRESQL": true,
	"REAL_AS_FLOAT": true, "STRICT_ALL_TABLES": true, "STRICT_TRANS_TABLES": true,
	"TIME_TRUNCATE_FRACTIONAL": true, "TRADITIONAL": true,
}

// validSQLMode reports whether the server takes mode, a list of mode names.
func validSQLMode(mode string) bool {
	// OceanBase skips the spaces around the list, but not around a name in it.
	for _, name := range strings.Split(strings.Trim(mode, " "), ",") {
		if name != "" && !sqlModeNames[strings.ToUpper(name)] {
			return false
		}
	}
	return true
}
