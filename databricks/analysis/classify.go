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

// ChangesSession reports whether statement leaves something in its session that
// a later statement may need: the catalog and schema names resolve in, a
// setting, a variable, a temporary object or an open transaction. A statement
// the parser does not accept may.
func ChangesSession(statement string) bool {
	res, err := parser.Parse(statement)
	if err != nil {
		return true
	}
	for _, stmt := range res.Statements {
		ps, ok := stmt.(*parser.ParsedStmt)
		if !ok {
			return true
		}
		switch ps.Kind {
		case parser.StmtUse, parser.StmtSetCatalog, parser.StmtSet, parser.StmtReset,
			parser.StmtDeclare, parser.StmtDropVariable, parser.StmtTransaction, parser.StmtExecuteImmediate:
			return true
		default:
			if createsTemporary(statement) {
				return true
			}
		}
	}
	return false
}

// createsTemporary reports whether statement is a CREATE [OR REPLACE] [GLOBAL]
// TEMPORARY of any object.
func createsTemporary(statement string) bool {
	l := parser.NewLexer(statement)
	if l.NextToken().Kind != parser.KwCreate {
		return false
	}
	for {
		switch l.NextToken().Kind {
		case parser.KwOr, parser.KwReplace, parser.KwGlobal:
		case parser.KwTemporary:
			return true
		default:
			return false
		}
	}
}
