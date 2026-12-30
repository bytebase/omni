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
// The outermost query is the last statement's of a result pipe:
//
//   - Its LIMIT n, FETCH n or TOP n becomes min(n, limit). A TOP, or a limit in
//     parentheses, of an operand of a set operation is not the whole query's.
//   - With no limiting clause, " LIMIT <limit>" is appended at its end, inside
//     any wrapping parentheses.
//
// A statement that is not a query is returned trimmed and unchanged. An error
// (a parse error, a non-integer count, OFFSET without LIMIT or FETCH, an ORDER
// BY after a parenthesized query with a limit) means the caller should wrap the
// statement instead.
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
	if query.taken {
		return "", fmt.Errorf("the query in parentheses has a limit, and Snowflake takes no other after it: %s", statement)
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

// spliceLimitNumber replaces the integer at loc by min(n, limit). A non-integer
// at loc is an error.
func spliceLimitNumber(text string, loc ast.Loc, limitCount int) (string, error) {
	if !loc.IsValid() || loc.End > len(text) || loc.Start > loc.End {
		return "", fmt.Errorf("invalid limit number location %v", loc)
	}
	userLimit, err := strconv.Atoi(text[loc.Start:loc.End])
	if err != nil {
		return "", fmt.Errorf("non-integer limit count %q: %w", text[loc.Start:loc.End], err)
	}
	return text[:loc.Start] + strconv.Itoa(min(userLimit, limitCount)) + text[loc.End:], nil
}

// limitClauses are the clauses that limit the rows of a query, and the query's
// range, at whose end a LIMIT can go.
type limitClauses struct {
	limit, offset, top ast.Node
	fetch              *ast.FetchClause
	loc                ast.Loc
	// taken is set where a limit in the query's parentheses lets no other
	// follow them.
	taken bool
}

// outermostLimit returns the clauses that limit the outermost query of node:
// those after its closing parenthesis, or else its own, which the last SELECT of
// a set operation holds. It is nil for a statement that is not a query.
func outermostLimit(node ast.Node) *limitClauses {
	switch n := node.(type) {
	case *ast.SelectStmt:
		return &limitClauses{limit: n.Limit, offset: n.Offset, top: n.Top, fetch: n.Fetch, loc: n.Loc}
	case *ast.QueryExpr:
		if len(n.OrderBy) == 0 && n.Limit == nil && n.Offset == nil && n.Fetch == nil {
			return outermostLimit(n.Query)
		}
		inner := outermostLimit(n.Query)
		taken := n.Limit == nil && n.Fetch == nil && inner != nil && (inner.taken || inner.limit != nil || inner.fetch != nil || inner.top != nil)
		return &limitClauses{limit: n.Limit, offset: n.Offset, fetch: n.Fetch, loc: n.Loc, taken: taken}
	case *ast.SetOperationStmt:
		right := outermostLimit(n.Right)
		if right == nil || ast.NodeLoc(n.Right).End != n.Loc.End {
			return &limitClauses{loc: n.Loc} // the last operand is in parentheses
		}
		right.top = nil
		return right
	case *ast.ResultScanStmt:
		return outermostLimit(n.Query)
	default:
		return nil
	}
}

func isSpaceOrSemicolon(r rune) bool {
	return unicode.IsSpace(r) || r == ';'
}
