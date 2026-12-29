package catalog

import (
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// maxParseSessionValue bounds the strings a parse session holds: no sql_mode
// is longer, and a script cannot make the check build a string of its choice.
const maxParseSessionValue = 4096

// parseSession is the session a script's statements are lexed in: it follows
// the session sql_mode through the script's SET statements, so that the
// statements after one that turns ANSI_QUOTES on read '"' as an identifier
// quote. It reads a mode written as a string, a name, a number, DEFAULT,
// @@sql_mode, a user variable set to one of these, or their CONCAT or REPLACE;
// any other value, or a mode the server refuses, leaves the mode as it was.
type parseSession struct {
	sqlMode, globalSQLMode string
	vars                   map[string]userVarValue // user variables holding an sql_mode
}

// NewParseSession returns a parser session in the default sql_mode.
func NewParseSession() mysqlparser.Session {
	return &parseSession{sqlMode: "DEFAULT", globalSQLMode: "DEFAULT", vars: map[string]userVarValue{}}
}

// parseSession starts a parser session in the catalog's own sql_mode and with
// the user variables it can read.
func (c *Catalog) parseSession() *parseSession {
	vars := map[string]userVarValue{}
	for name, v := range c.userVars {
		if (v.kind == userVarString || v.kind == userVarNumeric) && len(v.str) <= maxParseSessionValue {
			vars[name] = v
		}
	}
	return &parseSession{sqlMode: c.session.SQLMode, globalSQLMode: c.globalSQLMode, vars: vars}
}

func (s *parseSession) ANSIQuotes() bool {
	return slices.Contains(strings.Split(expandSQLModeForRead(s.sqlMode), ","), "ANSI_QUOTES")
}

func (s *parseSession) NoBackslashEscapes() bool {
	return slices.Contains(strings.Split(expandSQLModeForRead(s.sqlMode), ","), "NO_BACKSLASH_ESCAPES")
}

func (s *parseSession) Exec(stmt nodes.Node, _ string) {
	set, ok := stmt.(*nodes.SetStmt)
	if !ok {
		return
	}
	// MySQL reads every value as the session was before the statement, and a
	// statement with an assignment it refuses changes nothing.
	sqlMode, globalSQLMode, vars := s.sqlMode, s.globalSQLMode, map[string]*userVarValue{}
	active := setScopeSession
	for _, a := range set.Assignments {
		if a.Column == nil {
			continue
		}
		if name, ok := strings.CutPrefix(a.Column.Column, "@"); ok && !strings.HasPrefix(name, "@") {
			if v, ok := s.value(a.Value); ok {
				vars[toLower(name)] = &v
			} else {
				vars[toLower(name)] = nil
			}
			continue
		}
		// A scope keyword holds for the assignments after it, whatever they set.
		scope := resolveSetAssignmentScope(a, &active)
		if normalizeSetVariableName(a.Column) != "sql_mode" || scope == setScopePersistOnly {
			continue
		}
		mode := s.globalSQLMode
		if isDefaultSetKeywordOrIdent(a.Value) {
			if scope != setScopeSession {
				mode = "DEFAULT"
			}
		} else {
			v, ok := s.value(a.Value)
			if !ok {
				continue
			}
			var err error
			if mode, err = validateAndNormalizeSQLMode(v); err != nil {
				return
			}
		}
		if scope == setScopeSession {
			sqlMode = mode
		} else {
			globalSQLMode = mode
		}
	}
	s.sqlMode, s.globalSQLMode = sqlMode, globalSQLMode
	for name, v := range vars {
		if v == nil {
			delete(s.vars, name)
		} else {
			s.vars[name] = *v
		}
	}
}

// value is the value an expression sets, if the session can tell.
func (s *parseSession) value(expr nodes.ExprNode) (userVarValue, bool) {
	switch e := expr.(type) {
	case *nodes.ParenExpr:
		return s.value(e.Expr)
	case *nodes.StringLit:
		return userVarValue{kind: userVarString, str: e.Value}, len(e.Value) <= maxParseSessionValue
	case *nodes.ColumnRef:
		return userVarValue{kind: userVarString, str: e.Column}, e.Table == "" && e.Schema == ""
	case *nodes.IntLit:
		return userVarValue{kind: userVarNumeric, str: strconv.FormatInt(e.Value, 10)}, true
	case *nodes.VariableRef:
		if !e.System {
			v, ok := s.vars[toLower(e.Name)]
			return v, ok
		}
		if !strings.EqualFold(e.Name, "sql_mode") {
			return userVarValue{}, false
		}
		if strings.EqualFold(e.Scope, "GLOBAL") {
			return userVarValue{kind: userVarString, str: expandSQLModeForRead(s.globalSQLMode)}, true
		}
		return userVarValue{kind: userVarString, str: expandSQLModeForRead(s.sqlMode)}, true
	case *nodes.FuncCallExpr:
		if e.Schema != "" {
			return userVarValue{}, false
		}
		var args []string
		for _, arg := range e.Args {
			v, ok := s.value(arg)
			if !ok || v.kind != userVarString {
				return userVarValue{}, false
			}
			args = append(args, v.str)
		}
		var str string
		switch {
		case strings.EqualFold(e.Name, "CONCAT") && len(args) > 0:
			str = strings.Join(args, "")
		case strings.EqualFold(e.Name, "REPLACE") && len(args) == 3 && args[1] != "":
			if len(args[0])+strings.Count(args[0], args[1])*(len(args[2])-len(args[1])) > maxParseSessionValue {
				return userVarValue{}, false
			}
			str = strings.ReplaceAll(args[0], args[1], args[2])
		default:
			return userVarValue{}, false
		}
		return userVarValue{kind: userVarString, str: str}, len(str) <= maxParseSessionValue
	}
	return userVarValue{}, false
}
