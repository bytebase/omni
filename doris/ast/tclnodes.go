package ast

// TCL (Transaction Control Language) statement nodes.

// BeginStmt represents a BEGIN [WITH LABEL label_name] statement.
type BeginStmt struct {
	Label     string // optional label name from WITH LABEL clause; empty if absent
	WithLabel bool   // WITH LABEL was stated, even when its name was omitted
	Loc
}

// CommitStmt represents a COMMIT [WORK] [AND [NO] CHAIN] [[NO] RELEASE] statement.
type CommitStmt struct {
	Work    bool   // true if WORK keyword was present
	Chain   string // "AND CHAIN", "AND NO CHAIN", or "" if absent
	Release string // "RELEASE", "NO RELEASE", or "" if absent
	Loc
}

// RollbackStmt represents a ROLLBACK [WORK] [AND [NO] CHAIN] [[NO] RELEASE] statement.
type RollbackStmt struct {
	Work    bool   // true if WORK keyword was present
	Chain   string // "AND CHAIN", "AND NO CHAIN", or "" if absent
	Release string // "RELEASE", "NO RELEASE", or "" if absent
	Loc
}

// StartTransactionStmt represents START TRANSACTION [WITH CONSISTENT SNAPSHOT].
type StartTransactionStmt struct {
	ConsistentSnapshot bool // WITH CONSISTENT SNAPSHOT
	Loc
}

var _ Node = (*StartTransactionStmt)(nil)
