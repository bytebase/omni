package completion

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
	omnipg "github.com/bytebase/omni/pg"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/catalog"
	"github.com/bytebase/omni/pg/parser"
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
	inFuncCall := isPGFunctionCallContext(stmt, pos)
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
			Text:       formatSessionCandidateText(c, caretInQuotes, inFuncCall),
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
// unclosed double-quoted identifier, respecting PostgreSQL comments, string
// literals, and dollar-quoted strings.
func CaretInsideDoubleQuotes(sql string, byteOffset int) bool {
	return insideDoubleQuotes(sql, byteOffset)
}

// QuoteIdentifierIfNeeded double-quotes a PostgreSQL identifier when it is not
// a valid lowercase unquoted identifier or is a keyword other than an
// unreserved one. quote_identifier quotes the same keywords: a
// type_func_name keyword such as LEFT is no table or column name unquoted,
// and a col_name keyword such as BETWEEN no function name, so the inserted
// name reads back as the name wherever it goes. When caretInQuotes is true,
// outer delimiters are omitted while embedded double quotes are still
// doubled.
//
// pg: src/backend/utils/adt/ruleutils.c — quote_identifier
func QuoteIdentifierIfNeeded(name string, caretInQuotes bool) string {
	if caretInQuotes {
		return strings.ReplaceAll(name, `"`, `""`)
	}
	if strings.ToLower(name) != name || !isValidUnquotedIdentifier(name) {
		return quoteIdent(name)
	}
	if kw := parser.LookupKeyword(name); kw != nil && kw.Category != parser.UnreservedKeyword {
		return quoteIdent(name)
	}
	return name
}

// statementAtCaret isolates the single statement containing bytePos so neither
// earlier statements nor broken trailing statements affect completion or cost.
func statementAtCaret(statement string, bytePos int) (string, int) {
	bytePos = max(0, min(bytePos, len(statement)))
	segs := omnipg.Split(statement)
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
	searchPath := []string{"public"}
	if request.DefaultSchema != "" && request.DefaultSchema != "public" {
		searchPath = []string{request.DefaultSchema, "public"}
	}
	cat.SetSearchPath(searchPath)
	_, _ = cat.LoadMetadata(ctx, protoMeta, catalog.LoadMetadataOptions{})
	// LoadMetadata skips sequences when Full is false; register them so
	// relation/sequence completion sees sequences without full DDL loading.
	for _, schema := range protoMeta.GetSchemas() {
		for _, seq := range schema.GetSequences() {
			if seq.GetName() == "" {
				continue
			}
			_ = cat.DefineSequence(&ast.CreateSeqStmt{
				Sequence: &ast.RangeVar{
					Schemaname: schema.GetName(),
					Relname:    seq.GetName(),
				},
			})
		}
	}
	return cat
}

func formatSessionCandidateText(c analysis.Candidate, caretInQuotes, inFuncCall bool) string {
	switch c.Type {
	case analysis.CandidateKeyword, analysis.CandidateType_:
		return c.Text
	case analysis.CandidateFunction:
		name := strings.TrimSuffix(c.Text, "()")
		quoted := QuoteIdentifierIfNeeded(name, caretInQuotes)
		if caretInQuotes || !inFuncCall {
			return quoted
		}
		return quoted + "()"
	default:
		return QuoteIdentifierIfNeeded(c.Text, caretInQuotes)
	}
}

func isPGFunctionCallContext(sql string, pos int) bool {
	pos = max(0, min(pos, len(sql)))
	if hasFollowingOpenParen(sql, pos) {
		return false
	}
	prefix := extractPrefix(sql, pos)
	collectOffset := pos - len(prefix)
	tokens := parser.Tokenize(sql[:collectOffset])
	if len(tokens) == 0 {
		return true
	}
	firstKw := strings.ToUpper(parser.TokenName(tokens[0].Type))
	switch firstKw {
	case "DROP", "ALTER":
		if len(tokens) >= 2 && strings.EqualFold(parser.TokenName(tokens[1].Type), "FUNCTION") {
			return false
		}
	case "GRANT", "REVOKE", "COMMENT":
		for _, tok := range tokens[1:] {
			if strings.EqualFold(parser.TokenName(tok.Type), "ON") {
				return false
			}
		}
	}
	return true
}

func hasFollowingOpenParen(sql string, pos int) bool {
	i := pos
	for i < len(sql) && isPGIdentCont(sql[i]) {
		i++
	}
	for i < len(sql) && (sql[i] == ' ' || sql[i] == '\t' || sql[i] == '\n' || sql[i] == '\r') {
		i++
	}
	return i < len(sql) && sql[i] == '('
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
