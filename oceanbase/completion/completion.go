// Package completion provides parser-native C3-style SQL completion for MySQL.
package completion

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oceanbase/catalog"
	"github.com/bytebase/omni/oceanbase/parser"
)

type resolveOptions struct {
	caseSensitive         bool
	disableColumnFallback bool
}

// Complete returns completion candidates for the given SQL at the cursor offset.
// cat may be nil if no catalog context is available.
func Complete(sql string, cursorOffset int, cat *catalog.Catalog) []analysis.Candidate {
	return completeInContext(sql, cursorOffset, cat, resolveOptions{})
}

func completeInContext(sql string, cursorOffset int, cat *catalog.Catalog, opts resolveOptions) []analysis.Candidate {
	prefix, collectOffset, inBacktick := extractIdentTokenAt(sql, cursorOffset)
	collectSQL := sql
	if inBacktick {
		collectSQL = cleanSQLForBacktickCollect(sql, collectOffset, cursorOffset)
	}

	result := standardCompleteWithOptions(collectSQL, collectOffset, cat, opts)
	if len(result) == 0 {
		result = trickyCompleteWithOptions(collectSQL, collectOffset, cat, opts)
	}

	return filterByPrefix(result, prefix)
}

// filterByPrefix filters candidates whose text starts with prefix (case-insensitive).
func filterByPrefix(candidates []analysis.Candidate, prefix string) []analysis.Candidate {
	if prefix == "" {
		return candidates
	}
	upper := strings.ToUpper(prefix)
	var result []analysis.Candidate
	for _, c := range candidates {
		if strings.HasPrefix(strings.ToUpper(c.Text), upper) {
			result = append(result, c)
		}
	}
	return result
}

func standardCompleteWithOptions(sql string, cursorOffset int, cat *catalog.Catalog, opts resolveOptions) []analysis.Candidate {
	cs := parser.Collect(sql, cursorOffset)
	return resolveWithOptions(cs, cat, sql, cursorOffset, opts)
}

// trickyComplete handles edge cases that the standard C3 approach cannot
// resolve (e.g., partially typed identifiers in ambiguous positions).
func trickyComplete(sql string, cursorOffset int, cat *catalog.Catalog) []analysis.Candidate {
	return trickyCompleteWithOptions(sql, cursorOffset, cat, resolveOptions{})
}

func trickyCompleteWithOptions(sql string, cursorOffset int, cat *catalog.Catalog, opts resolveOptions) []analysis.Candidate {
	if cursorOffset > len(sql) {
		cursorOffset = len(sql)
	}
	prefix := sql[:cursorOffset]
	suffix := ""
	if cursorOffset < len(sql) {
		suffix = sql[cursorOffset:]
	}

	strategies := []string{
		prefix + " __placeholder__" + suffix,
		prefix + " __placeholder__ " + suffix,
		prefix + " 1" + suffix,
	}

	for _, patched := range strategies {
		cs := parser.Collect(patched, cursorOffset)
		if cs != nil && (len(cs.Tokens) > 0 || len(cs.Rules) > 0) {
			return resolveWithOptions(cs, cat, sql, cursorOffset, opts)
		}
	}
	return nil
}

func resolveWithOptions(cs *parser.CandidateSet, cat *catalog.Catalog, sql string, cursorOffset int, opts resolveOptions) []analysis.Candidate {
	if cs == nil {
		return nil
	}
	var result []analysis.Candidate

	// Token candidates -> keywords
	for _, tok := range cs.Tokens {
		name := parser.TokenName(tok)
		if name == "" {
			continue
		}
		result = append(result, analysis.Candidate{Text: name, Type: analysis.CandidateKeyword})
	}

	// Rule candidates -> catalog objects
	result = append(result, resolveRulesWithOptions(cs, cat, sql, cursorOffset, opts)...)

	return dedup(result)
}

// dedup removes duplicate candidates (same text+type, case-insensitive).
func dedup(cs []analysis.Candidate) []analysis.Candidate {
	type key struct {
		text string
		typ  analysis.CandidateType
	}
	seen := make(map[key]bool, len(cs))
	result := make([]analysis.Candidate, 0, len(cs))
	for _, c := range cs {
		k := key{strings.ToLower(c.Text), c.Type}
		if seen[k] {
			continue
		}
		seen[k] = true
		result = append(result, c)
	}
	return result
}
