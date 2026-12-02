package catalog

import (
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
	mysqlparser "github.com/bytebase/omni/mariadb/parser"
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
	sqlMode, globalSQLMode string            // "" is the server's default
	vars                   map[string]string // user variables holding an sql_mode
}

// NewParseSession returns a parser session in the default sql_mode.
func NewParseSession() mysqlparser.Session {
	return &parseSession{vars: map[string]string{}}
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
		if a.Scope != "" {
			scope = strings.ToUpper(a.Scope)
		}
		name := strings.ToLower(a.Column.Column)
		if v, ok := strings.CutPrefix(name, "@"); ok && !strings.HasPrefix(v, "@") {
			if mode, ok := s.value(a.Value); ok {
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
		mode, ok := s.value(a.Value)
		if d, isDefault := a.Value.(*nodes.DefaultExpr); isDefault && d.Column == "" {
			// A session's DEFAULT is the global mode, and the global one's the server's.
			mode, ok = "", true
			if session {
				mode = s.globalSQLMode
			}
		}
		if !ok {
			continue
		}
		if session {
			s.sqlMode = mode
		} else {
			s.globalSQLMode = mode
		}
	}
}

// value is the sql_mode an expression sets, if the session can tell.
func (s *parseSession) value(expr nodes.ExprNode) (string, bool) {
	switch e := expr.(type) {
	case *nodes.ParenExpr:
		return s.value(e.Expr)
	case *nodes.StringLit:
		return e.Value, len(e.Value) <= maxParseSessionValue
	case *nodes.ColumnRef:
		return e.Column, e.Table == ""
	case *nodes.IntLit:
		// A number sets the modes of its bits: ANSI_QUOTES is bit 2, and bits
		// 8 to 12 and 18 are the modes that hold it.
		if e.Value&(1<<2|0x1F00|1<<18) != 0 {
			return "ANSI_QUOTES", true
		}
		return "", true
	case *nodes.VariableRef:
		if !e.System {
			mode, ok := s.vars[strings.ToLower(e.Name)]
			return mode, ok
		}
		if !strings.EqualFold(e.Name, "sql_mode") {
			return "", false
		}
		if strings.EqualFold(e.Scope, "GLOBAL") {
			return s.globalSQLMode, true
		}
		return s.sqlMode, true
	case *nodes.FuncCallExpr:
		if !strings.EqualFold(e.Name, "CONCAT") || e.Schema != "" {
			return "", false
		}
		var sb strings.Builder
		for _, arg := range e.Args {
			part, ok := s.value(arg)
			if !ok {
				return "", false
			}
			if sb.Len()+len(part) > maxParseSessionValue {
				return "", false
			}
			sb.WriteString(part)
		}
		return sb.String(), true
	}
	return "", false
}

// parseSession starts a parser session in the catalog's own sql_mode.
func (c *Catalog) parseSession() *parseSession {
	return &parseSession{sqlMode: c.session.SQLMode, vars: map[string]string{}}
}
