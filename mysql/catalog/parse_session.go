package catalog

import (
	"maps"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// parseSession is the session a script's statements are lexed in: it runs the
// script's SET statements on a scratch catalog, so that the statements after
// one that turns ANSI_QUOTES on read '"' as an identifier quote.
type parseSession struct {
	scratch *Catalog
}

// NewParseSession returns a parser session in the default sql_mode.
func NewParseSession() mysqlparser.Session {
	return &parseSession{scratch: New()}
}

// parseSession starts a parser session from the catalog's own session.
func (c *Catalog) parseSession() *parseSession {
	s := New()
	s.session.SQLMode, s.globalSQLMode = c.session.SQLMode, c.globalSQLMode
	s.userVars = maps.Clone(c.userVars)
	return &parseSession{scratch: s}
}

func (s *parseSession) ANSIQuotes() bool {
	return slices.Contains(strings.Split(expandSQLModeForRead(s.scratch.session.SQLMode), ","), "ANSI_QUOTES")
}

func (s *parseSession) Exec(stmt nodes.Node, _ string) {
	// A SET the server refuses leaves the session as it was, as here.
	if set, ok := stmt.(*nodes.SetStmt); ok {
		_ = s.scratch.execSet(set)
	}
}
