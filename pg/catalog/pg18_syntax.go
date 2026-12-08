package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/parser"
)

// refusePG18Syntax refuses, in a catalog simulating a release before
// PostgreSQL 18, a statement written in syntax PostgreSQL 18 added, as the
// older release's grammar refuses it: with a syntax error. The parser reads
// PostgreSQL 18's grammar, so the statement reaches the catalog as a tree.
// ProcessUtility does not ask it while LoadMetadata installs a snapshot,
// which holds what its server took.
//
// The forms it refuses:
//   - a constraint's ENFORCED or NOT ENFORCED clause, which PostgreSQL 17's
//     grammar has no ENFORCED keyword for;
//   - a table's NOT NULL constraint (NOT NULL col), which 17's ConstraintElem
//     has no alternative for;
//   - NO INHERIT after a column's or a domain's NOT NULL, which 17's
//     ColConstraintElem does not take;
//   - ALTER CONSTRAINT ... INHERIT, which 17 has no alternative for, and
//     ALTER CONSTRAINT ... NO INHERIT, which 17's processCASbits refuses as
//     a foreign key's;
//   - a generated column whose kind is VIRTUAL, written or left out, where
//     PostgreSQL 17's ColConstraintElem requires STORED
//     (opt_virtual_or_stored, gram.y:4081 at REL_18_7);
//   - RETURNING WITH (...) (returning_with_clause, gram.y:12392 at REL_18_7),
//     wherever the statement holds an INSERT, UPDATE, DELETE or MERGE;
//   - a VACUUM or ANALYZE relation written ONLY name, ONLY (name) or name *:
//     PostgreSQL 18's vacuum_relation reads a relation_expr (gram.y:12021 at
//     REL_18_7) where 17's read a qualified_name;
//   - ALTER DEFAULT PRIVILEGES ... ON LARGE OBJECTS (defacl_privilege_target,
//     gram.y:8176 at REL_18_7);
//   - a key's WITHOUT OVERLAPS (opt_without_overlaps, gram.y:4411 at
//     REL_18_7), which 17's grammar stops at, and a foreign key's PERIOD
//     (optionalPeriodName, gram.y:4426), which 17 reads as a column's name
//     and stops at the name after it.
//
// PostgreSQL 17 takes one form 18 refuses, an operator class item's RECHECK,
// which parseSQL reads by the release's grammar.
func refusePG18Syntax(stmt nodes.Node) error {
	if err := refuseReturningWith(stmt); err != nil {
		return err
	}
	var refusal error
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		if refusal != nil {
			return false
		}
		switch n := n.(type) {
		case *nodes.VacuumStmt:
			refusal = refuseExtendedVacuumRelation(n)
			return false
		case *nodes.AlterDefaultPrivilegesStmt:
			if n.Action != nil && n.Action.Objtype == nodes.OBJECT_LARGEOBJECT {
				refusal = &Error{Code: CodeSyntaxError, Message: `syntax error at or near "LARGE"`}
			}
			return false
		case *nodes.CreateFunctionStmt:
			// A SQL-standard body (BEGIN ATOMIC ... END) is parsed with the
			// CREATE FUNCTION that holds it, by 17's grammar too.
			for _, st := range sqlBodyStmts(n.SqlBody) {
				if refusal = refusePG18Syntax(unwrapRawStmt(st)); refusal != nil {
					break
				}
			}
			return false
		case *nodes.Constraint:
			switch {
			case n.WithoutOverlaps:
				refusal = pg17SyntaxError("WITHOUT")
			case n.FkWithPeriod:
				refusal = pg17SyntaxError(periodColumnToken(n.FkAttrs))
			case n.PkWithPeriod:
				refusal = pg17SyntaxError(periodColumnToken(n.PkAttrs))
			case enforcedWritten(n):
				refusal = enforcedSyntaxError()
			case n.Contype == nodes.CONSTR_GENERATED && n.GeneratedKind == 'v':
				refusal = virtualSyntaxError()
			case n.Contype == nodes.CONSTR_NOTNULL && n.Keys != nil:
				refusal = pg17SyntaxError("NOT")
			case n.Contype == nodes.CONSTR_NOTNULL && n.IsNoInherit:
				refusal = pg17SyntaxError("NO")
			}
			return false
		case *nodes.ATAlterConstraint:
			switch {
			case n.AlterEnforceability:
				refusal = enforcedSyntaxError()
			case n.AlterInheritability && n.Noinherit:
				refusal = &Error{Code: CodeFeatureNotSupported, Message: "FOREIGN KEY constraints cannot be marked NO INHERIT"}
			case n.AlterInheritability:
				refusal = pg17SyntaxError("INHERIT")
			}
			return false
		case *nodes.AlterDomainStmt:
			// A domain's NOT NULL names its value in Keys, as gram.y's
			// DomainConstraintElem does; 17 takes it.
			if con, ok := n.Def.(*nodes.Constraint); ok && enforcedWritten(con) {
				refusal = enforcedSyntaxError()
			}
			return false
		case *nodes.CreateForeignTableStmt:
			// The walker does not reach the CREATE TABLE it embeds.
			refusal = refusePG18Syntax(&n.Base)
			return false
		case *nodes.List, *nodes.CreateStmt, *nodes.ColumnDef,
			*nodes.AlterTableStmt, *nodes.AlterTableCmd, *nodes.CreateDomainStmt,
			*nodes.CreateSchemaStmt:
			// The statements, and their parts, that hold constraints.
			return true
		}
		return false
	})
	return refusal
}

// refuseExtendedVacuumRelation refuses the first relation of a VACUUM or
// ANALYZE written as an extended_relation_expr, at the token PostgreSQL 17's
// grammar stops at: ONLY, or the '*' after the name.
func refuseExtendedVacuumRelation(stmt *nodes.VacuumStmt) error {
	if stmt.Rels == nil {
		return nil
	}
	for _, item := range stmt.Rels.Items {
		rel, ok := item.(*nodes.VacuumRelation)
		if !ok || !rel.Extended {
			continue
		}
		near := "*"
		if rel.Relation != nil && !rel.Relation.Inh {
			near = "ONLY"
		}
		return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("syntax error at or near %q", near)}
	}
	return nil
}

// periodColumnToken is the token PostgreSQL 17 refuses after a foreign key's
// PERIOD: the period's column, the last of the list, as an identifier writes
// it.
func periodColumnToken(cols *nodes.List) string {
	if cols == nil || len(cols.Items) == 0 {
		return "PERIOD"
	}
	return quoteIdentifier(stringVal(cols.Items[len(cols.Items)-1]))
}

// enforcedWritten reports whether con, or the column constraint list item it
// is, writes ENFORCED or NOT ENFORCED.
func enforcedWritten(con *nodes.Constraint) bool {
	return con.EnforcedSpecified || con.Contype == nodes.CONSTR_ATTR_ENFORCED || con.Contype == nodes.CONSTR_ATTR_NOT_ENFORCED
}

// enforcedSyntaxError is PostgreSQL 17's refusal of ENFORCED, an identifier
// to its grammar wherever a constraint's attributes stand.
func enforcedSyntaxError() error {
	return pg17SyntaxError("ENFORCED")
}

// pg17SyntaxError is PostgreSQL 17's grammar refusing the token it names.
func pg17SyntaxError(token string) error {
	return &Error{Code: CodeSyntaxError, Message: `syntax error at or near "` + token + `"`}
}

// virtualSyntaxError is PostgreSQL 17's refusal of a generated column with no
// STORED after its expression: VIRTUAL, or whatever follows the expression,
// is the token its grammar stops at.
func virtualSyntaxError() error {
	return &Error{Code: CodeSyntaxError, Message: "syntax error: PostgreSQL 17 requires STORED after a generation expression; a VIRTUAL generated column, written so or with the kind left out, is PostgreSQL 18"}
}

// refuseReturningWith refuses RETURNING WITH (...) anywhere in stmt, as
// PostgreSQL 17's grammar does at WITH: in a SQL-standard function body, a
// rule's actions, a prepared, copied, explained or cursor's query, or a WITH
// that a view's or table's query, or a subquery, holds.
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

// parseSQL parses statement text the catalog runs or validates as the
// server's raw parser would, by the release's grammar: PostgreSQL 17 still
// takes an operator class item's RECHECK, which 18 removed, and a domain's
// NOT NULL NO INHERIT, which 18 refuses.
func (c *Catalog) parseSQL(sql string) (*nodes.List, error) {
	return parser.ParseRelease(sql, int(c.Version()))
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
