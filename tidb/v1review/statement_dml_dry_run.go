package v1review

import (
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/v1review"
)

// StatementDMLDryRunProbes returns, in order, the indexes of the top-level
// statements the V1 rule STATEMENT_DML_DRY_RUN dry-runs: every INSERT,
// UPDATE and DELETE, and every BATCH (non-transactional DML). An EXPLAIN
// wrapping a DML is not probed. The live rule probes each one (a BATCH with its
// DRY RUN form, then its inner DML) and passes the results to
// StatementDMLDryRun.
func StatementDMLDryRunProbes(stmts []ast.Node) []int {
	var probes []int
	for i, stmt := range stmts {
		switch stmt.(type) {
		case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.BatchStmt:
			probes = append(probes, i)
		}
	}
	return probes
}

// StatementDMLDryRun reports each probed statement whose dry run failed, in
// statement order: DryRunFailed, with Value the probe's error and Statement
// its index. A statement with no probe result was not dry-run and is not
// reported. Findings anchor the statement (Start = End = 0). Ported from
// Bytebase's V1 rule STATEMENT_DML_DRY_RUN.
func StatementDMLDryRun(stmts []ast.Node, probes map[int]v1review.Probe) []v1review.Finding {
	var findings []v1review.Finding
	for _, i := range StatementDMLDryRunProbes(stmts) {
		probe, ok := probes[i]
		if !ok || probe.Error == "" {
			continue
		}
		findings = append(findings, v1review.Finding{Code: v1review.DryRunFailed, Value: probe.Error, Statement: i})
	}
	return findings
}

// BatchDMLDryRunSQL derives the two statements the live rule probes for a BATCH
// whose text is text: its DRY RUN form (text itself when the BATCH already
// has a dry-run mode, else text with "DRY RUN " inserted before the inner
// DML), and the inner DML's text for EXPLAIN. ok is false when the inner DML
// is not an INSERT, UPDATE or DELETE or does not start within text after
// offset 0. An inner DML with no end inside text runs to the end of text.
func BatchDMLDryRunSQL(stmt *ast.BatchStmt, text string) (dryRun, inner string, ok bool) {
	var loc ast.Loc
	switch s := stmt.DML.(type) {
	case *ast.DeleteStmt:
		loc = s.Loc
	case *ast.UpdateStmt:
		loc = s.Loc
	case *ast.InsertStmt:
		loc = s.Loc
	default:
		return "", "", false
	}
	if loc.Start <= 0 || loc.Start > len(text) {
		return "", "", false
	}
	dryRun = text[:loc.Start] + "DRY RUN " + text[loc.Start:]
	if stmt.DryRun != ast.BatchDryRunNone {
		dryRun = text
	}
	end := loc.End
	if end <= loc.Start || end > len(text) {
		end = len(text)
	}
	return dryRun, text[loc.Start:end], true
}
