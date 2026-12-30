package analysis

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// RewriteResultLimit rewrites one statement so its outermost query returns at
// most limit rows, splicing into the original text by node offsets. The output
// is the statement with trailing whitespace and ';' trimmed, plus "\n;".
//
// Only the right-most SELECT of the outermost query is touched (the last
// operand of a set operation, the query of a result pipe):
//
//   - LIMIT n, FETCH n and TOP n become min(n, limit); n = 0 becomes limit.
//     A LIMIT or FETCH after the query's closing parenthesis goes first.
//   - With no limiting clause, " LIMIT <limit>" is appended at the end of that
//     SELECT, inside any wrapping parentheses.
//
// A statement that is not a query is returned trimmed and unchanged. An error
// (a parse error, a non-integer count, OFFSET without LIMIT or FETCH) means
// the caller should wrap the statement instead.
func RewriteResultLimit(statement string, limit int) (string, error) {
	trimmed := strings.TrimRightFunc(statement, isSpaceOrSemicolon)

	file, err := parser.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("statement: %s: %w", statement, err)
	}
	if len(file.Stmts) != 1 {
		return "", fmt.Errorf("expected exactly 1 statement, got %d", len(file.Stmts))
	}

	query := outermostLimit(file.Stmts[0])
	if query == nil {
		return trimmed + "\n;", nil
	}
	count := query.limit
	if count == nil && query.fetch != nil {
		count = query.fetch.Count
	}
	// LIMIT must precede OFFSET, so a bare OFFSET cannot take an appended LIMIT.
	if count == nil && query.offset != nil {
		return "", fmt.Errorf("statement has OFFSET without LIMIT/FETCH: %s", statement)
	}
	if count == nil {
		count = query.top
	}
	if count != nil {
		spliced, err := spliceLimitNumber(trimmed, ast.NodeLoc(count), limit)
		if err != nil {
			return "", fmt.Errorf("statement: %s: %w", statement, err)
		}
		return spliced + "\n;", nil
	}

	end := query.loc.End
	if !query.loc.IsValid() || end > len(trimmed) {
		return "", fmt.Errorf("invalid query location %v for statement: %s", query.loc, statement)
	}
	return trimmed[:end] + fmt.Sprintf(" LIMIT %d", limit) + trimmed[end:] + "\n;", nil
}

// spliceLimitNumber replaces the integer at loc by min(n, limit), where 0
// means no limit and becomes limit. A non-integer at loc is an error.
func spliceLimitNumber(text string, loc ast.Loc, limitCount int) (string, error) {
	if !loc.IsValid() || loc.End > len(text) || loc.Start > loc.End {
		return "", fmt.Errorf("invalid limit number location %v", loc)
	}
	userLimit, err := strconv.Atoi(text[loc.Start:loc.End])
	if err != nil {
		return "", fmt.Errorf("non-integer limit count %q: %w", text[loc.Start:loc.End], err)
	}
	limit := userLimit
	if limit == 0 || limitCount < limit {
		limit = limitCount
	}
	return text[:loc.Start] + strconv.Itoa(limit) + text[loc.End:], nil
}

// limitClauses are the clauses that limit the rows of a query, and the query's
// range, at whose end a LIMIT can go.
type limitClauses struct {
	limit, offset, top ast.Node
	fetch              *ast.FetchClause
	loc                ast.Loc
}

// outermostLimit returns the clauses that limit the outermost query of node:
// those after its closing parenthesis, or else those of its right-most SELECT.
// It is nil for a statement that is not a query.
func outermostLimit(node ast.Node) *limitClauses {
	switch n := node.(type) {
	case *ast.SelectStmt:
		return &limitClauses{limit: n.Limit, offset: n.Offset, top: n.Top, fetch: n.Fetch, loc: n.Loc}
	case *ast.QueryExpr:
		if len(n.OrderBy) == 0 && n.Limit == nil && n.Offset == nil && n.Fetch == nil {
			return outermostLimit(n.Query)
		}
		return &limitClauses{limit: n.Limit, offset: n.Offset, fetch: n.Fetch, loc: n.Loc}
	case *ast.SetOperationStmt:
		return outermostLimit(n.Right)
	case *ast.ResultScanStmt:
		return outermostLimit(n.Query)
	case *ast.ShowStmt:
		if n.Pipe != nil {
			return outermostLimit(n.Pipe)
		}
		return nil
	default:
		return nil
	}
}

func isSpaceOrSemicolon(r rune) bool {
	return unicode.IsSpace(r) || r == ';'
}
