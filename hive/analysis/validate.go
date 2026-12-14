package analysis

import (
	"errors"
	"strings"

	"github.com/bytebase/omni/hive/parser"
)

// ValidateQuery reports whether every statement in script is a read-only HiveQL
// query that returns rows.
//
// Classification uses hive/parser's Hive 4.0.1 grammar rather than keyword
// prefixes: CTE-prefixed or FROM-first inserts (`WITH ... INSERT ...`,
// `FROM ... INSERT ...`), external script transforms (`MAP`/`REDUCE`/
// `TRANSFORM`), and `EXPLAIN ANALYZE` (which executes what it plans) are all
// rejected. Read-only metadata statements (`SHOW`, `DESCRIBE`, `DESC`) and
// non-executing `EXPLAIN` statements are allowed.
func (engine) ValidateQuery(script string) (readOnly bool, returnsData bool, err error) {
	if err := firstLexError(script); err != nil {
		return false, false, syntaxError(script, err)
	}
	for _, seg := range parser.Split(script) {
		if seg.Empty() {
			continue
		}
		trimmed := strings.TrimRightFunc(seg.Text, isSpaceOrSemicolon)
		res, err := parser.Parse(trimmed)
		if err != nil {
			return false, false, syntaxError(script, offsetParseError(err, seg.ByteStart))
		}
		if !isReadOnlyStatement(res.Statement) {
			return false, false, nil
		}
	}
	return true, true, nil
}

func isReadOnlyStatement(stmt *parser.Statement) bool {
	if stmt == nil {
		return false
	}
	switch stmt.Kind {
	case parser.StmtQuery:
		return !stmt.HasTransform
	case parser.StmtExplain:
		return stmt.Explain != nil && !stmt.Explain.Analyze
	case parser.StmtDDL:
		return stmt.FirstKeyword == parser.KW_SHOW ||
			stmt.FirstKeyword == parser.KW_DESCRIBE ||
			stmt.FirstKeyword == parser.KW_DESC
	default:
		return false
	}
}

func firstLexError(text string) error {
	l := parser.NewLexer(text)
	for l.NextToken().Type != parser.TokEOF {
		if err := l.Err(); err != nil {
			return err
		}
	}
	return l.Err()
}

func offsetParseError(err error, base int) error {
	if base == 0 {
		return err
	}
	var pe *parser.ParseError
	if errors.As(err, &pe) {
		return &parser.ParseError{
			Message:  pe.Message,
			Position: pe.Position + base,
		}
	}
	return err
}
