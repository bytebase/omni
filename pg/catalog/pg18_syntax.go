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
// PostgreSQL 17's grammar has no ENFORCED keyword for.
func refusePG18Syntax(stmt nodes.Node) error {
	var refusal error
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		if refusal != nil {
			return false
		}
		switch n := n.(type) {
		case *nodes.Constraint:
			if n.EnforcedSpecified || n.Contype == nodes.CONSTR_ATTR_ENFORCED || n.Contype == nodes.CONSTR_ATTR_NOT_ENFORCED {
				refusal = enforcedSyntaxError()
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
