package completion

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
	omniredshift "github.com/bytebase/omni/redshift"
	"github.com/bytebase/omni/redshift/catalog"
	"github.com/bytebase/omni/redshift/parser"
)

// Complete offers completions at the 1-based caretLine and 0-based UTF-16
// code-unit caretOffset. The default schema goes before "public" on the search
// path. Without the default database's metadata it offers only keywords and
// what the statement itself names.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, statement string, caretLine, caretOffset int) []analysis.Candidate {
	cat := buildSessionCatalog(ctx, request)

	bytePos := analysis.CaretOffset(statement, caretLine, caretOffset)
	stmt, pos := statementAtCaret(statement, bytePos)
	caretInQuotes := CaretInsideDoubleQuotes(stmt, pos)
	raw := Complete(stmt, pos, cat)

	type candKey struct {
		typ        analysis.CandidateType
		text       string
		definition string
	}
	seen := make(map[candKey]bool, len(raw))
	result := make([]analysis.Candidate, 0, len(raw))
	for _, c := range raw {
		candidate := analysis.Candidate{
			Text:       formatSessionCandidateText(c, caretInQuotes),
			Type:       c.Type,
			Definition: c.Definition,
			Comment:    c.Comment,
		}
		k := candKey{typ: candidate.Type, text: candidate.Text, definition: candidate.Definition}
		if seen[k] {
			continue
		}
		seen[k] = true
		result = append(result, candidate)
	}
	slices.SortFunc(result, compareSessionCandidates)
	return result
}

// CaretInsideDoubleQuotes reports whether byteOffset in sql sits inside an
// unclosed double-quoted identifier, respecting Redshift comments, string
// literals, and dollar-quoted strings.
func CaretInsideDoubleQuotes(sql string, byteOffset int) bool {
	return insideDoubleQuotes(sql, byteOffset)
}

func insideDoubleQuotes(sql string, offset int) bool {
	if offset <= 0 {
		return false
	}
	if offset > len(sql) {
		offset = len(sql)
	}
	lex := parser.NewLexerRange(sql, 0, offset)
	for {
		tok := lex.NextToken()
		if tok.Type == 0 {
			break
		}
	}
	return lex.Err != nil && lex.Err.Error() == "unterminated quoted identifier"
}

// QuoteIdentifierIfNeeded double-quotes a Redshift identifier when it is not a
// valid lowercase unquoted identifier or collides with a reserved keyword.
// When caretInQuotes is true, outer delimiters are omitted while embedded
// double quotes are still doubled.
func QuoteIdentifierIfNeeded(name string, caretInQuotes bool) string {
	if caretInQuotes {
		return strings.ReplaceAll(name, `"`, `""`)
	}
	if strings.ToLower(name) != name || parser.IsReservedKeyword(strings.ToUpper(name)) || !isValidUnquotedIdentifier(name) {
		return quoteIdent(name)
	}
	return name
}

// statementAtCaret isolates the single statement containing bytePos so neither
// earlier statements nor broken trailing statements affect completion or cost.
func statementAtCaret(statement string, bytePos int) (string, int) {
	bytePos = max(0, min(bytePos, len(statement)))
	segs := omniredshift.Split(statement)
	if len(segs) == 0 {
		return statement, bytePos
	}
	for i, seg := range segs {
		if bytePos < seg.ByteStart {
			continue
		}
		if bytePos == seg.ByteEnd {
			if i+1 < len(segs) {
				continue
			}
			if strings.HasSuffix(seg.Text, ";") {
				return "", 0
			}
		}
		if bytePos <= seg.ByteEnd {
			return seg.Text, bytePos - seg.ByteStart
		}
	}
	last := segs[len(segs)-1]
	return last.Text, bytePos - last.ByteStart
}

func buildSessionCatalog(ctx context.Context, request analysis.CompletionRequest) *catalog.Catalog {
	loadDatabase := request.Catalog.MetadataLoader()
	if loadDatabase == nil || request.DefaultDatabase == "" {
		return nil
	}
	protoMeta, err := loadDatabase(ctx, request.DefaultDatabase)
	if err != nil || protoMeta == nil {
		return nil
	}

	cat := catalog.New()
	cat.LoadMetadata(protoMeta)

	searchPath := []string{"public"}
	if request.DefaultSchema != "" && request.DefaultSchema != "public" {
		searchPath = []string{request.DefaultSchema, "public"}
	}
	cat.SetSearchPath(searchPath)
	return cat
}

func formatSessionCandidateText(c analysis.Candidate, caretInQuotes bool) string {
	switch c.Type {
	case analysis.CandidateKeyword, analysis.CandidateType_:
		return c.Text
	default:
		return QuoteIdentifierIfNeeded(c.Text, caretInQuotes)
	}
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func isValidUnquotedIdentifier(s string) bool {
	if s == "" || !utf8.ValidString(s) {
		return false
	}
	first, size := utf8.DecodeRuneInString(s)
	if !unicode.IsLetter(first) && first != '_' {
		return false
	}
	for _, ch := range s[size:] {
		if !unicode.IsLetter(ch) && !unicode.IsDigit(ch) && ch != '_' {
			return false
		}
	}
	return true
}

func compareSessionCandidates(a, b analysis.Candidate) int {
	return cmp.Or(
		cmp.Compare(a.Type, b.Type),
		cmp.Compare(a.Text, b.Text),
		cmp.Compare(a.Definition, b.Definition),
		cmp.Compare(a.Comment, b.Comment),
	)
}
