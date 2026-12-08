package analysis

import (
	"strings"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/lexbase"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/scanner"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"
)

// searchPathTracker replays a script's search path changes as CockroachDB
// makes them: SET, RESET, DISCARD ALL, and the transactions and savepoints
// that scope SET LOCAL. Unlike PostgreSQL, CockroachDB keeps a SET made in a
// transaction that rolls back.
type searchPathTracker struct {
	initial []string
	// current is the search path the next statement runs under; session
	// leaves out SET LOCAL, which lasts until the transaction ends.
	current, session []string
	// database is the database a statement switched the session to (USE,
	// SET database), or nil for the connection's.
	database *string
	// autocommit runs each statement outside BEGIN as a transaction of its
	// own, as the SQL editor's driver does, so a SET LOCAL there changes
	// nothing; otherwise the script is one transaction of the caller's.
	autocommit    bool
	inTransaction bool
	// generation counts non-local SETs, so restoring a savepoint can tell one
	// made since it even when the value it assigned equals the saved one.
	generation int
	// savepoints are the open savepoints, innermost last.
	savepoints []savepointSearchPath
}

// savepointSearchPath is the state ROLLBACK TO a savepoint restores.
type savepointSearchPath struct {
	name       tree.Name
	current    []string
	generation int
}

// newSearchPathTracker starts from initial, or public when it is empty.
func newSearchPathTracker(initial []string) *searchPathTracker {
	if len(initial) == 0 {
		initial = []string{"public"}
	}
	return &searchPathTracker{initial: initial, current: initial, session: initial}
}

// apply records the database and search path change stmt makes, if any. It
// returns false for a change it cannot follow: a SET LOCAL of the database or
// a database it cannot read.
func (t *searchPathTracker) apply(stmt tree.Statement) bool {
	switch n := stmt.(type) {
	case *tree.BeginTransaction:
		t.savepoints, t.inTransaction = nil, true
	case *tree.CommitTransaction, *tree.RollbackTransaction:
		t.current, t.savepoints, t.inTransaction = t.session, nil, false
	case *tree.Savepoint:
		t.savepoints = append(t.savepoints, savepointSearchPath{name: n.Name, current: t.current, generation: t.generation})
	case *tree.RollbackToSavepoint:
		// ROLLBACK TO undoes a SET LOCAL made since the savepoint, but not a
		// SET, and keeps the savepoint.
		if i := t.savepoint(n.Savepoint); i >= 0 {
			t.current = t.session
			if t.generation == t.savepoints[i].generation {
				t.current = t.savepoints[i].current
			}
			t.savepoints = t.savepoints[:i+1]
		}
	case *tree.ReleaseSavepoint:
		// RELEASE keeps every change made since the savepoint.
		if i := t.savepoint(n.Savepoint); i >= 0 {
			t.savepoints = t.savepoints[:i]
		}
	case *tree.Discard:
		if n.Mode == tree.DiscardModeAll {
			t.current, t.session, t.database = t.initial, t.initial, nil
			t.generation++
		}
	case *tree.SetVar:
		if n.Local && t.autocommit && !t.inTransaction {
			return true
		}
		if n.ResetAll {
			t.database = nil
		}
		if strings.EqualFold(n.Name, "database") {
			if n.Local {
				return false
			}
			if n.Reset {
				t.database = nil
				return true
			}
			if len(n.Values) != 1 {
				return false
			}
			var database string
			switch v := n.Values[0].(type) {
			case tree.DefaultVal:
				t.database = nil
				return true
			case *tree.UnresolvedName:
				database = v.Parts[0]
			case *tree.StrVal:
				database = v.RawString()
			case *tree.NumVal:
				database = v.OrigString()
			default:
				return false
			}
			t.database = &database
		}
		if n.ResetAll || strings.EqualFold(n.Name, "search_path") {
			t.current = getSearchPath(n, t.initial)
			if !n.Local {
				t.session = t.current
				t.generation++
			}
		}
	default:
	}
	return true
}

// savepoint returns the index of the innermost open savepoint named name, or -1.
func (t *searchPathTracker) savepoint(name tree.Name) int {
	for i := len(t.savepoints) - 1; i >= 0; i-- {
		if t.savepoints[i].name == name {
			return i
		}
	}
	return -1
}

// callsSetConfig reports whether statement calls set_config, which can change
// the database or search path of the statements after it through an
// expression the tracker cannot follow. It reads tokens, so a string literal
// that holds the name does not count, and neither does an alias written after
// AS with a column list. Any other set_config followed by a parenthesis counts,
// so an alias written without AS is refused too.
func callsSetConfig(statement string) bool {
	var sc scanner.SQLScanner
	sc.Init(statement)
	defer sc.Cleanup()
	var lval scanSym
	var previous int32
	named := false
	for {
		sc.Scan(&lval)
		if lval.id == 0 || lval.id == lexbase.ERROR {
			return false
		}
		if named && lval.id == '(' {
			return true
		}
		named = lval.id == lexbase.IDENT && lval.str == "set_config" && previous != lexbase.AS
		previous = lval.id
	}
}
