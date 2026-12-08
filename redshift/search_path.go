package redshift

import (
	"strings"

	"github.com/bytebase/omni/redshift/ast"
)

// SearchPathTracker replays the search path changes of a script's statements
// in order: SET, RESET, and the transactions that scope them. Its zero value
// starts from the caller's starting search path.
type SearchPathTracker struct {
	// current is the search path the next statement runs under, or nil for the
	// starting one.
	current []string
	// session leaves out SET LOCAL, which lasts until the transaction ends, and
	// transaction is the session search path that ROLLBACK restores.
	session, transaction []string
	inTransaction        bool
	// Autocommit runs each statement outside BEGIN as a transaction of its
	// own, as the SQL editor's driver does, so a SET LOCAL there changes
	// nothing; otherwise the script is one transaction of the caller's.
	Autocommit bool
}

// Current returns the schemas of the search path the next statement runs
// under, skipping "$user", or nil for the starting search path.
func (t *SearchPathTracker) Current() []string {
	return t.current
}

// Apply records the search path change node makes, if any. Redshift documents
// no savepoints, so a savepoint statement changes nothing.
func (t *SearchPathTracker) Apply(node ast.Node) {
	switch n := node.(type) {
	case *ast.TransactionStmt:
		switch n.Kind {
		case ast.TRANS_STMT_BEGIN, ast.TRANS_STMT_START:
			// A BEGIN inside a transaction only warns.
			if !t.inTransaction {
				t.transaction, t.inTransaction = t.session, true
			}
		case ast.TRANS_STMT_COMMIT:
			t.commit()
		case ast.TRANS_STMT_ROLLBACK:
			// A ROLLBACK outside a transaction only warns.
			if t.inTransaction {
				t.session = t.transaction
			}
			t.commit()
		default:
		}
	case *ast.TruncateStmt:
		// TRUNCATE commits the transaction it runs in:
		// https://docs.aws.amazon.com/redshift/latest/dg/r_TRUNCATE.html
		t.commit()
	case *ast.VariableSetStmt:
		if schemas, ok := searchPathFromSet(n); ok && (!n.IsLocal || t.inTransaction || !t.Autocommit) {
			t.current = schemas
			if !n.IsLocal {
				t.session = schemas
			}
		}
	default:
	}
}

// commit ends the transaction, keeping its session changes and dropping SET LOCAL.
func (t *SearchPathTracker) commit() {
	t.current, t.inTransaction = t.session, false
}

// searchPathFromSet returns the schemas a SET search_path names, skipping
// "$user", or none for RESET, RESET ALL or SET ... TO DEFAULT, which restore
// the starting search path. ok is false for any other statement.
func searchPathFromSet(n *ast.VariableSetStmt) ([]string, bool) {
	if n.Kind == ast.VAR_RESET_ALL {
		return nil, true
	}
	if !strings.EqualFold(n.Name, "search_path") {
		return nil, false
	}
	if n.Kind == ast.VAR_SET_DEFAULT || n.Kind == ast.VAR_RESET {
		return nil, true
	}
	if n.Args == nil {
		return nil, false
	}
	var schemas []string
	for _, arg := range n.Args.Items {
		c, ok := arg.(*ast.A_Const)
		if !ok {
			continue
		}
		s, ok := c.Val.(*ast.String)
		if !ok || s.Str == "" || s.Str == "$user" {
			continue
		}
		schemas = append(schemas, s.Str)
	}
	return schemas, len(schemas) > 0
}
