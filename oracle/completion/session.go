package completion

import (
	"cmp"
	"context"
	"slices"
	"strings"

	omnianalysis "github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oracle/parser"
)

var oracleQuerySceneStartKeywords = map[string]bool{
	"EXPLAIN": true,
	"SELECT":  true,
	"WITH":    true,
}

// Complete offers the completions at the caret, treating the request's default
// database as the default schema, as an Oracle database is a schema. A
// read-only editor gets only query-initiating keywords (SELECT, WITH, EXPLAIN)
// at a statement's start, and nil inside a statement that is not a query.
func (engine) Complete(ctx context.Context, request omnianalysis.CompletionRequest, script string, caretLine, caretOffset int) []omnianalysis.Candidate {
	bytePos := omnianalysis.CaretOffset(script, caretLine, caretOffset)
	sql, pos := isolateStatementAtCursor(script, bytePos)

	var tokens []parser.Token
	if request.ReadOnly {
		tokens = parser.Tokenize(sql)
		if querySceneDisallowsCompletion(tokens, pos) {
			return nil
		}
	}

	opts := buildSessionOptions(ctx, request)
	raw := complete(sql, pos, nil, opts...)
	caretInQuotes := caretInsideDoubleQuotes(sql, pos)
	inFuncCall := isOracleFunctionCallContext(sql, pos)

	type candKey struct {
		typ        omnianalysis.CandidateType
		text       string
		definition string
	}
	seen := make(map[candKey]omnianalysis.Candidate, len(raw))
	for _, c := range raw {
		candidate := omnianalysis.Candidate{
			Type:       c.Type,
			Text:       formatSessionCandidateText(c, caretInQuotes, inFuncCall),
			Definition: c.Definition,
			Comment:    c.Comment,
		}
		k := candKey{typ: candidate.Type, text: candidate.Text, definition: candidate.Definition}
		if _, exists := seen[k]; !exists {
			seen[k] = candidate
		}
	}

	result := make([]omnianalysis.Candidate, 0, len(seen))
	for _, candidate := range seen {
		result = append(result, candidate)
	}
	slices.SortFunc(result, compareSessionCandidates)

	if request.ReadOnly {
		result = filterCandidatesByReadOnly(sql, tokens, pos, result)
	}
	// A package variable is the user's, not a server system variable.
	for i := range result {
		if result[i].Type == omnianalysis.CandidateVariable {
			result[i].Type = omnianalysis.CandidateUserVariable
		}
	}
	return result
}

// caretInsideDoubleQuotes reports whether byteOffset in sql sits inside an
// unclosed double-quoted identifier, respecting Oracle q/nq-quoted string
// literals, single-quoted strings, and SQL comments.
func caretInsideDoubleQuotes(sql string, byteOffset int) bool {
	_, _, inDQuote := scanSQLState(sql, byteOffset)
	return inDQuote
}

// quoteIdentifierIfNeeded double-quotes an Oracle identifier when it would
// otherwise be invalid or case-folded as a bare identifier. When caretInQuotes
// is true, outer delimiters are omitted while embedded double quotes are still
// doubled.
func quoteIdentifierIfNeeded(name string, caretInQuotes bool) string {
	if caretInQuotes {
		return strings.ReplaceAll(name, `"`, `""`)
	}
	return quoteIdentifierForSQL(name)
}

func buildSessionOptions(ctx context.Context, request omnianalysis.CompletionRequest) []option {
	defaultSchema, load := request.DefaultDatabase, request.Catalog.MetadataLoader()
	var opts []option
	if defaultSchema != "" {
		opts = append(opts, withDefaultSchema(defaultSchema))
	}
	if request.Catalog.ListDatabaseNames != nil {
		if names, err := request.Catalog.ListDatabaseNames(ctx); err == nil && len(names) > 0 {
			opts = append(opts, withSchemaNames(names))
		}
	}
	if load != nil {
		cache := make(map[string]*metadatapb.DatabaseSchemaMetadata)
		loadSchema := func(schema string) *metadatapb.DatabaseSchemaMetadata {
			if schema == "" {
				return nil
			}
			if cached, ok := cache[schema]; ok {
				return cached
			}
			meta, err := load(ctx, schema)
			if err != nil || meta == nil {
				cache[schema] = nil
				return nil
			}
			cache[schema] = meta
			return meta
		}
		if defaultSchema != "" {
			if defaultMeta := loadSchema(defaultSchema); defaultMeta != nil {
				opts = append(opts, withSchema(defaultSchema, defaultMeta))
			}
		}
		opts = append(opts, withSchemaLoader(loadSchema))
	}
	return opts
}

var oracleBuiltinDataTypeSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(oracleDataTypes))
	for _, typ := range oracleDataTypes {
		set[typ] = struct{}{}
	}
	return set
}()

func formatSessionCandidateText(c omnianalysis.Candidate, caretInQuotes, inFuncCall bool) string {
	switch c.Type {
	case omnianalysis.CandidateKeyword:
		return c.Text
	case omnianalysis.CandidateType_:
		if !caretInQuotes {
			if _, builtin := oracleBuiltinDataTypeSet[c.Text]; builtin {
				return c.Text
			}
		}
		return quoteIdentifierIfNeeded(c.Text, caretInQuotes)
	case omnianalysis.CandidateFunction:
		name := strings.TrimSuffix(c.Text, "()")
		if caretInQuotes {
			return quoteIdentifierIfNeeded(name, true)
		}
		if !inFuncCall {
			return quoteIdentifierIfNeeded(name, false)
		}
		if !oracleBuiltinFunctionKeywords[strings.ToUpper(name)] {
			name = quoteIdentifierIfNeeded(name, false)
		}
		return name + "()"
	default:
		return quoteIdentifierIfNeeded(c.Text, caretInQuotes)
	}
}

// isOracleFunctionCallContext reports whether a function candidate at pos
// should receive a trailing "()" call suffix (false in DDL/DCL object-reference
// contexts like DROP/ALTER FUNCTION or GRANT/REVOKE ... ON, or when an opening
// parenthesis already follows the caret).
func isOracleFunctionCallContext(sql string, pos int) bool {
	pos = max(0, min(pos, len(sql)))
	if hasFollowingOpenParen(sql, pos) {
		return false
	}
	collectOffset := pos
	for collectOffset > 0 && isOracleIdentByte(sql[collectOffset-1]) {
		collectOffset--
	}
	tokens := parser.Tokenize(sql[:collectOffset])
	start := currentStatementStartTokenIndex(tokens, collectOffset)
	if start >= len(tokens) {
		return true
	}
	stmtToks := tokens[start:]
	firstKw := strings.ToUpper(parser.TokenName(stmtToks[0].Type))
	if firstKw == "GRANT" || firstKw == "REVOKE" || firstKw == "COMMENT" {
		for _, tok := range stmtToks[1:] {
			if strings.EqualFold(parser.TokenName(tok.Type), "ON") {
				return false
			}
		}
	}
	// Walk back past optional qualifier chain ("schema.") before the caret.
	idx := len(stmtToks) - 1
	for idx >= 1 && stmtToks[idx].Type == '.' {
		idx -= 2
	}
	if idx >= 1 && strings.EqualFold(parser.TokenName(stmtToks[idx].Type), "FUNCTION") {
		prev := strings.ToUpper(parser.TokenName(stmtToks[idx-1].Type))
		if prev == "DROP" || prev == "ALTER" || prev == "CREATE" || prev == "REPLACE" {
			return false
		}
	}
	return true
}

func hasFollowingOpenParen(sql string, pos int) bool {
	i := pos
	for i < len(sql) && isOracleIdentByte(sql[i]) {
		i++
	}
	for i < len(sql) && (sql[i] == ' ' || sql[i] == '\t' || sql[i] == '\n' || sql[i] == '\r') {
		i++
	}
	return i < len(sql) && sql[i] == '('
}

func compareSessionCandidates(a, b omnianalysis.Candidate) int {
	return cmp.Or(
		cmp.Compare(a.Type, b.Type),
		cmp.Compare(a.Text, b.Text),
		cmp.Compare(a.Definition, b.Definition),
		cmp.Compare(a.Comment, b.Comment),
	)
}

func filterCandidatesByReadOnly(sql string, tokens []parser.Token, byteOffset int, candidates []omnianalysis.Candidate) []omnianalysis.Candidate {
	if !isAtStatementStartCompletion(sql, tokens, byteOffset) {
		return candidates
	}
	result := make([]omnianalysis.Candidate, 0, len(candidates))
	for _, candidate := range candidates {
		if (candidate.Type == omnianalysis.CandidateKeyword || candidate.Type == omnianalysis.CandidateType_) &&
			!oracleQuerySceneStartKeywords[strings.ToUpper(candidate.Text)] {
			continue
		}
		result = append(result, candidate)
	}
	return result
}

func querySceneDisallowsCompletion(tokens []parser.Token, byteOffset int) bool {
	idx := currentStatementMainTokenIndex(tokens, byteOffset)
	if idx < 0 || tokens[idx].End >= byteOffset {
		return false
	}
	if strings.EqualFold(tokens[idx].Str, "EXPLAIN") {
		return false
	}
	switch tokens[idx].Type {
	case parser.SELECT, parser.WITH:
		return false
	default:
		return true
	}
}

func isAtStatementStartCompletion(sql string, tokens []parser.Token, byteOffset int) bool {
	collectOffset := max(0, min(byteOffset, len(sql)))
	for collectOffset > 0 && isOracleIdentByte(sql[collectOffset-1]) {
		collectOffset--
	}
	start := currentStatementStartTokenIndex(tokens, collectOffset)
	if start >= len(tokens) {
		return true
	}
	token := tokens[start]
	return token.Type == ';' || token.Loc >= collectOffset
}

func currentStatementStartTokenIndex(tokens []parser.Token, offset int) int {
	start := 0
	for i, token := range tokens {
		if token.Loc >= offset {
			break
		}
		if token.Type == ';' {
			start = i + 1
		}
	}
	return start
}

func currentStatementMainTokenIndex(tokens []parser.Token, byteOffset int) int {
	start := currentStatementStartTokenIndex(tokens, byteOffset)
	if start >= len(tokens) {
		return -1
	}
	token := tokens[start]
	if token.Loc >= byteOffset || token.Type == ';' {
		return -1
	}
	if token.Type == parser.WITH {
		depth := 0
		for i := start + 1; i < len(tokens); i++ {
			t := tokens[i]
			if t.Loc >= byteOffset || t.Type == ';' {
				break
			}
			switch t.Type {
			case '(':
				depth++
			case ')':
				if depth > 0 {
					depth--
				}
			default:
				if depth == 0 && (t.Type == parser.SELECT || t.Type == parser.INSERT ||
					t.Type == parser.UPDATE || t.Type == parser.DELETE || t.Type == parser.MERGE) {
					return i
				}
			}
		}
	}
	return start
}
