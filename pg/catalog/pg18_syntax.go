package catalog

import (
	nodes "github.com/bytebase/omni/pg/ast"
)

// refusePG18Syntax refuses, in a catalog simulating a release before
// PostgreSQL 18, a statement written in syntax PostgreSQL 18 added, as the
// older release's grammar refuses it: with a syntax error. The parser reads
// PostgreSQL 18's grammar, so the statement reaches the catalog as a tree.
// ProcessUtility does not ask it while LoadMetadata installs a snapshot,
// which holds what its server took.
//
// The forms it refuses: a constraint's ENFORCED or NOT ENFORCED clause, which
// PostgreSQL 17's grammar has no ENFORCED keyword for; a generated column
// whose kind is VIRTUAL, written or left out, where PostgreSQL 17's
// ColConstraintElem requires STORED (opt_virtual_or_stored, gram.y:4081 at
// REL_18_7); and RETURNING WITH (...) (returning_with_clause, gram.y:12392 at
// REL_18_7), wherever a statement holds INSERT, UPDATE, DELETE or MERGE.
func refusePG18Syntax(stmt nodes.Node) error {
	if holdsDML(stmt) {
		if err := refuseReturningWith(stmt); err != nil {
			return err
		}
	}
	var refusal error
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		if refusal != nil {
			return false
		}
		switch n := n.(type) {
		case *nodes.Constraint:
			switch {
			case n.EnforcedSpecified || n.Contype == nodes.CONSTR_ATTR_ENFORCED || n.Contype == nodes.CONSTR_ATTR_NOT_ENFORCED:
				refusal = enforcedSyntaxError()
			case n.Contype == nodes.CONSTR_GENERATED && n.GeneratedKind == 'v':
				refusal = virtualSyntaxError()
			}
			return false
		case *nodes.ATAlterConstraint:
			if n.AlterEnforceability {
				refusal = enforcedSyntaxError()
			}
			return false
		case *nodes.CreateForeignTableStmt:
			// The walker does not reach the CREATE TABLE it embeds.
			refusal = refusePG18Syntax(&n.Base)
			return false
		case *nodes.List, *nodes.CreateStmt, *nodes.ColumnDef,
			*nodes.AlterTableStmt, *nodes.AlterTableCmd, *nodes.CreateDomainStmt, *nodes.AlterDomainStmt,
			*nodes.CreateSchemaStmt:
			// The statements, and their parts, that hold constraints.
			return true
		}
		return false
	})
	return refusal
}

// enforcedSyntaxError is PostgreSQL 17's refusal of ENFORCED, an identifier
// to its grammar wherever a constraint's attributes stand.
func enforcedSyntaxError() error {
	return &Error{Code: CodeSyntaxError, Message: `syntax error at or near "ENFORCED"`}
}

// virtualSyntaxError is PostgreSQL 17's refusal of a generated column with no
// STORED after its expression: VIRTUAL, or whatever follows the expression,
// is the token its grammar stops at.
func virtualSyntaxError() error {
	return &Error{Code: CodeSyntaxError, Message: "syntax error: PostgreSQL 17 requires STORED after a generation expression; a VIRTUAL generated column, written so or with the kind left out, is PostgreSQL 18"}
}

// holdsDML reports whether stmt is, or may hold, an INSERT, UPDATE, DELETE or
// MERGE: a SQL-standard function body, a rule's actions, a prepared, copied,
// explained or cursor's query, and a query a view or table is defined by,
// whose WITH may hold one.
func holdsDML(stmt nodes.Node) bool {
	switch stmt.(type) {
	case *nodes.InsertStmt, *nodes.UpdateStmt, *nodes.DeleteStmt, *nodes.MergeStmt, *nodes.SelectStmt,
		*nodes.CreateFunctionStmt, *nodes.RuleStmt, *nodes.PrepareStmt, *nodes.CopyStmt, *nodes.ExplainStmt,
		*nodes.DeclareCursorStmt, *nodes.ViewStmt, *nodes.CreateTableAsStmt, *nodes.CreateSchemaStmt:
		return true
	}
	return false
}

// refuseReturningWith refuses RETURNING WITH (...) anywhere in stmt, as
// PostgreSQL 17's grammar does at WITH.
func refuseReturningWith(stmt nodes.Node) error {
	var refusal error
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		if refusal != nil {
			return false
		}
		if rc, ok := n.(*nodes.ReturningClause); ok && rc.Options != nil && len(rc.Options.Items) > 0 {
			refusal = &Error{Code: CodeSyntaxError, Message: `syntax error at or near "WITH"`}
			return false
		}
		return true
	})
	return refusal
}

// refuseReleaseSyntax refuses, in a catalog simulating a release before
// PostgreSQL 18, the statements of a body it parses as that release's raw
// parser would: a quoted SQL function body, or a statement of a PL/pgSQL
// body. ProcessUtility asks refusePG18Syntax of the statements it runs.
func (c *Catalog) refuseReleaseSyntax(list *nodes.List) error {
	if c.Version() >= PG18 || c.installingSnapshot || list == nil {
		return nil
	}
	for _, item := range list.Items {
		if err := refusePG18Syntax(unwrapRawStmt(item)); err != nil {
			return err
		}
	}
	return nil
}
