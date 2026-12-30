package parser

import (
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// ALTER SESSION { SET | UNSET } <session_parameter> ... (gap-alter-family)
// ---------------------------------------------------------------------------

func mustAlterSession(t *testing.T, input string) *ast.AlterSessionStmt {
	t.Helper()
	node := mustParseOne(t, input)
	stmt, ok := node.(*ast.AlterSessionStmt)
	if !ok {
		t.Fatalf("parse %q: got %T, want *ast.AlterSessionStmt", input, node)
	}
	return stmt
}

func TestAlterSession_Set(t *testing.T) {
	stmt := mustAlterSession(t, "ALTER SESSION SET LOCK_TIMEOUT = 3600")
	if stmt.Action != ast.AlterSessionSet {
		t.Fatalf("action = %v, want AlterSessionSet", stmt.Action)
	}
	if len(stmt.Options) != 1 {
		t.Fatalf("Options len = %d, want 1", len(stmt.Options))
	}
	opt := stmt.Options[0]
	if opt.Name != "LOCK_TIMEOUT" {
		t.Errorf("option name = %q, want LOCK_TIMEOUT", opt.Name)
	}
	if opt.Lit == nil || opt.Lit.Ival != 3600 {
		t.Errorf("option value = %+v, want int 3600", opt.Lit)
	}
}

func TestAlterSession_SetStringValue(t *testing.T) {
	stmt := mustAlterSession(t, "ALTER SESSION SET DEFAULT_NULL_ORDERING = 'LAST'")
	if stmt.Action != ast.AlterSessionSet {
		t.Fatalf("action = %v, want AlterSessionSet", stmt.Action)
	}
	opt := stmt.Options[0]
	if opt.Name != "DEFAULT_NULL_ORDERING" {
		t.Errorf("option name = %q, want DEFAULT_NULL_ORDERING", opt.Name)
	}
	if opt.Lit == nil || opt.Lit.Kind != ast.LitString || opt.Lit.Value != "LAST" {
		t.Errorf("option value = %+v, want string 'LAST'", opt.Lit)
	}
}

func TestAlterSession_SetNoSpaceWord(t *testing.T) {
	// ERROR_ON_NONDETERMINISTIC_UPDATE=TRUE (no surrounding spaces, word value).
	stmt := mustAlterSession(t, "ALTER SESSION SET ERROR_ON_NONDETERMINISTIC_UPDATE=TRUE")
	opt := stmt.Options[0]
	if opt.Name != "ERROR_ON_NONDETERMINISTIC_UPDATE" {
		t.Errorf("option name = %q", opt.Name)
	}
	if opt.Words != "TRUE" {
		t.Errorf("option words = %q, want TRUE", opt.Words)
	}
}

func TestAlterSession_SetMultiple(t *testing.T) {
	stmt := mustAlterSession(t, "ALTER SESSION SET AUTOCOMMIT = TRUE LOCK_TIMEOUT = 3600")
	if len(stmt.Options) != 2 {
		t.Fatalf("Options len = %d, want 2", len(stmt.Options))
	}
	if stmt.Options[0].Name != "AUTOCOMMIT" || stmt.Options[1].Name != "LOCK_TIMEOUT" {
		t.Errorf("option names = [%q %q], want [AUTOCOMMIT LOCK_TIMEOUT]",
			stmt.Options[0].Name, stmt.Options[1].Name)
	}
}

func TestAlterSession_Unset(t *testing.T) {
	stmt := mustAlterSession(t, "ALTER SESSION UNSET LOCK_TIMEOUT")
	if stmt.Action != ast.AlterSessionUnset {
		t.Fatalf("action = %v, want AlterSessionUnset", stmt.Action)
	}
	if len(stmt.UnsetKeys) != 1 || stmt.UnsetKeys[0] != "LOCK_TIMEOUT" {
		t.Errorf("UnsetKeys = %v, want [LOCK_TIMEOUT]", stmt.UnsetKeys)
	}
}

func TestAlterSession_UnsetMultiple(t *testing.T) {
	stmt := mustAlterSession(t, "ALTER SESSION UNSET LOCK_TIMEOUT, AUTOCOMMIT")
	if len(stmt.UnsetKeys) != 2 || stmt.UnsetKeys[0] != "LOCK_TIMEOUT" || stmt.UnsetKeys[1] != "AUTOCOMMIT" {
		t.Errorf("UnsetKeys = %v, want [LOCK_TIMEOUT AUTOCOMMIT]", stmt.UnsetKeys)
	}
}

func TestAlterSession_Loc(t *testing.T) {
	input := "ALTER SESSION SET LOCK_TIMEOUT = 3600"
	stmt := mustAlterSession(t, input)
	// Loc.Start anchors at the SESSION keyword (ALTER convention), not ALTER.
	if stmt.Loc.Start != len("ALTER ") {
		t.Errorf("Loc.Start = %d, want %d (SESSION keyword)", stmt.Loc.Start, len("ALTER "))
	}
	if int(stmt.Loc.End) != len(input) {
		t.Errorf("Loc.End = %d, want %d", stmt.Loc.End, len(input))
	}
}

func TestAlterSession_Negatives(t *testing.T) {
	for _, in := range []string{
		"ALTER SESSION SET",          // SET with nothing settable
		"ALTER SESSION UNSET",        // UNSET with no keys
		"ALTER SESSION SET = 3600",   // missing parameter name
		"ALTER SESSION FROBNICATE x", // unknown action keyword
	} {
		if _, errs := parseSingle(in, 0); len(errs) == 0 {
			t.Errorf("expected parse error for %q, got none", in)
		}
	}
}

// TestAlterSessionPolicy_NotRegressed confirms that ALTER SESSION POLICY (a
// policy object) is still routed to the policy parser and NOT to the new
// session-parameter parser.
func TestAlterSessionPolicy_NotRegressed(t *testing.T) {
	node := mustParseOne(t, "ALTER SESSION POLICY sp RENAME TO sp2")
	if _, ok := node.(*ast.AlterSessionStmt); ok {
		t.Fatalf("ALTER SESSION POLICY mis-routed to *ast.AlterSessionStmt")
	}
	stmt, ok := node.(*ast.AlterPolicyStmt)
	if !ok {
		t.Fatalf("got %T, want *ast.AlterPolicyStmt", node)
	}
	_ = stmt
}

// ---------------------------------------------------------------------------
// ALTER TABLE ... SEARCH OPTIMIZATION ON <method>(<cols>) [, ...]
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// ALTER VIEW ... SET/UNSET { JOIN | AGGREGATION } POLICY
// ---------------------------------------------------------------------------
