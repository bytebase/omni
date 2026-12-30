package analysis

import (
	"github.com/bytebase/omni/databricks/parser"
)

// statementReadsRows reports whether the server answers statement with rows.
// SELECT, WITH (when its main statement is a query), FROM-first queries,
// SHOW, DESCRIBE/DESC, LIST, EXPLAIN (including EXPLAIN ANALYZE), TABLE, and
// VALUES return rows. Empty/comment-only inputs or multi-statement scripts return
// (false, nil). Lexical and syntax errors from databricks/parser are propagated
// with statement-relative byte offsets.
func statementReadsRows(statement string) (bool, error) {
	if err := firstLexError(statement); err != nil {
		return false, err
	}
	seg, ok := singleNonEmptySegment(statement)
	if !ok {
		return false, nil
	}
	if body, off, isEA := explainAnalyzeBody(seg.Text); isEA {
		res, err := parser.Parse(body)
		if err != nil {
			return false, offsetParseError(err, seg.ByteStart+off)
		}
		return res != nil && len(res.Statements) == 1, nil
	}
	res, err := parser.Parse(seg.Text)
	if err != nil {
		return false, offsetParseError(err, seg.ByteStart)
	}
	if res == nil || len(res.Statements) != 1 {
		return false, nil
	}
	return astReadsRows(res.Statements[0]), nil
}

// ClassifyStatement reports whether statement is expected to return rows.
// SELECT, WITH (unless it writes), FROM-first queries, SHOW, DESCRIBE, DESC,
// LIST, EXPLAIN, TABLE, and VALUES are reads; everything else (or an unparseable
// statement) is a command.
func ClassifyStatement(statement string) bool {
	reads, err := statementReadsRows(statement)
	return err == nil && reads
}

func singleNonEmptySegment(script string) (parser.Segment, bool) {
	var found parser.Segment
	count := 0
	for _, seg := range parser.Split(script) {
		if seg.Empty() {
			continue
		}
		found = seg
		count++
		if count > 1 {
			return parser.Segment{}, false
		}
	}
	return found, count == 1
}

func astReadsRows(stmt parser.Statement) bool {
	ps, ok := stmt.(*parser.ParsedStmt)
	if !ok || ps == nil {
		return false
	}
	switch ps.Kind {
	case parser.StmtQuery, parser.StmtShow, parser.StmtDescribe, parser.StmtList, parser.StmtExplain:
		return true
	default:
		return false
	}
}
