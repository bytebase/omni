package catalog

import (
	"regexp"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// CanonicalizeIndexExpressions rewrites every index key expression in meta, on
// tables, their partitions and subpartitions, and materialized views, with
// CanonicalizeIndexKeyExpression. It mutates meta in place and is idempotent.
func CanonicalizeIndexExpressions(meta *metadatapb.DatabaseSchemaMetadata) {
	if meta == nil {
		return
	}
	for _, s := range meta.GetSchemas() {
		for _, t := range s.GetTables() {
			canonicalizeIndexList(t.GetIndexes())
			for _, p := range t.GetPartitions() {
				canonicalizePartitionIndexes(p)
			}
		}
		for _, mv := range s.GetMaterializedViews() {
			canonicalizeIndexList(mv.GetIndexes())
		}
	}
}

func canonicalizePartitionIndexes(p *metadatapb.TablePartitionMetadata) {
	if p == nil {
		return
	}
	canonicalizeIndexList(p.GetIndexes())
	for _, sub := range p.GetSubpartitions() {
		canonicalizePartitionIndexes(sub)
	}
}

func canonicalizeIndexList(indexes []*metadatapb.IndexMetadata) {
	for _, idx := range indexes {
		for i, expr := range idx.Expressions {
			idx.Expressions[i] = CanonicalizeIndexKeyExpression(expr)
		}
	}
}

// CanonicalizeIndexKeyExpression returns one index key expression in the shape
// pg_get_indexdef(oid, col, true) prints, which is an index_elem the renderer
// can write verbatim into a CREATE INDEX key list:
//
//   - a bare column identifier (`id`, `"Name"`) or a bare function call
//     (`lower(name)`) is returned unchanged;
//   - anything else is an a_expr and is wrapped in one pair of parentheses.
//
// Redundant outer parentheses are collapsed first, so `((a + b))` and `a + b`
// both become `(a + b)`. Canonical input round-trips unchanged.
func CanonicalizeIndexKeyExpression(s string) string {
	s = strings.TrimSpace(s)
	for {
		stripped, ok := stripMatchedOuterParens(s)
		if !ok {
			break
		}
		s = strings.TrimSpace(stripped)
	}
	if s == "" {
		return s
	}
	if isBareColumnIdent(s) || isBareFunctionCall(s) {
		return s
	}
	return "(" + s + ")"
}

// stripMatchedOuterParens returns s without its outermost '(' ')' pair iff
// those parens enclose the entire expression. Parens inside single- and
// double-quoted strings are ignored.
func stripMatchedOuterParens(s string) (string, bool) {
	if len(s) < 2 || s[0] != '(' || s[len(s)-1] != ')' {
		return s, false
	}
	depth := 0
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inSingle:
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
				} else {
					inSingle = false
				}
			}
		case inDouble:
			if c == '"' {
				if i+1 < len(s) && s[i+1] == '"' {
					i++
				} else {
					inDouble = false
				}
			}
		case c == '\'':
			inSingle = true
		case c == '"':
			inDouble = true
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 && i != len(s)-1 {
				return s, false
			}
		}
	}
	if depth != 0 {
		return s, false
	}
	return s[1 : len(s)-1], true
}

// reBareColumnIdent matches an unquoted identifier: PostgreSQL accepts Unicode
// letters, and `$` after the first character. Misreading such a column as an
// expression would wrap it, which PRIMARY KEY and UNIQUE emission reject.
var reBareColumnIdent = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_$]*$`)

// isBareColumnIdent reports whether s is a simple identifier, unquoted
// (`name`) or double-quoted (`"Name"`, `"has ""quote"" inside"`).
func isBareColumnIdent(s string) bool {
	s = strings.TrimSpace(s)
	if reBareColumnIdent.MatchString(s) {
		return true
	}
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return false
	}
	inner := s[1 : len(s)-1]
	if inner == "" {
		return false
	}
	for i := 0; i < len(inner); i++ {
		if inner[i] != '"' {
			continue
		}
		if i+1 < len(inner) && inner[i+1] == '"' {
			i++
			continue
		}
		return false
	}
	return true
}

// isBareFunctionCall reports whether s is an identifier, optionally
// schema-qualified, followed by a parenthesized argument list whose '('
// matches the last ')' of s. Matching the last ')' keeps a compound such as
// `lower(name) + abs(score)` from reading as a bare call.
func isBareFunctionCall(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || !isIdentStart(s[0]) {
		return false
	}
	i := scanIndexFuncIdent(s, 0)
	if i < len(s) && s[i] == '.' {
		if j := scanIndexFuncIdent(s, i+1); j > i+1 {
			i = j
		} else {
			return false
		}
	}
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) || s[i] != '(' {
		return false
	}
	if !strings.HasSuffix(s, ")") {
		return false
	}
	depth := 0
	inSingle := false
	inDouble := false
	for j := i; j < len(s); j++ {
		c := s[j]
		switch {
		case inSingle:
			if c == '\'' {
				if j+1 < len(s) && s[j+1] == '\'' {
					j++
				} else {
					inSingle = false
				}
			}
		case inDouble:
			if c == '"' {
				if j+1 < len(s) && s[j+1] == '"' {
					j++
				} else {
					inDouble = false
				}
			}
		case c == '\'':
			inSingle = true
		case c == '"':
			inDouble = true
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return j == len(s)-1
			}
		}
	}
	return false
}

// scanIndexFuncIdent returns the index after the ASCII identifier starting at
// pos, or pos if there is none. Unlike isIdentCont it stops at `$`, so a call
// such as `f$x(a)` is wrapped, which is still a valid index_elem.
func scanIndexFuncIdent(s string, pos int) int {
	if pos >= len(s) || !isIdentStart(s[pos]) {
		return pos
	}
	i := pos + 1
	for i < len(s) && (isIdentStart(s[i]) || (s[i] >= '0' && s[i] <= '9')) {
		i++
	}
	return i
}
