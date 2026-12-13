package parser

import (
	nodes "github.com/bytebase/omni/tidb/ast"
)

// parseDropRoutineStmt parses a DROP FUNCTION or DROP PROCEDURE statement.
// The caller has already consumed DROP. The current token is FUNCTION or PROCEDURE.
//
//	DROP {FUNCTION | PROCEDURE} [IF EXISTS] sp_name
func (p *Parser) parseDropRoutineStmt(start int, isProcedure bool) (*nodes.DropRoutineStmt, error) {
	p.advance() // consume FUNCTION or PROCEDURE

	stmt := &nodes.DropRoutineStmt{
		Loc:         nodes.Loc{Start: start},
		IsProcedure: isProcedure,
	}

	// IF EXISTS. parser.y DropProcedureStmt: "DROP" "PROCEDURE" IfExists TableName.
	ifExists, err := p.parseIfExists()
	if err != nil {
		return nil, err
	}
	stmt.IfExists = ifExists

	// Completion: after DROP FUNCTION/PROCEDURE [IF EXISTS], offer function_ref/procedure_ref.
	p.checkCursor()
	if p.collectMode() {
		if isProcedure {
			p.addRuleCandidate("procedure_ref")
		} else {
			p.addRuleCandidate("function_ref")
		}
		return nil, &ParseError{Message: "collecting"}
	}

	// Routine name
	ref, err := p.parseTableRef()
	if err != nil {
		return nil, err
	}
	stmt.Name = ref

	stmt.Loc.End = p.prev.End
	return stmt, nil
}
