package completion

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mongo/catalog"
	"github.com/bytebase/omni/mongo/parser"
)

// Complete completes the mongosh script at the caret against the default
// database; MongoDB has no schemas. Without its metadata, completion offers
// only built-in keywords, methods, and operators.
//
// Collection candidates are formatted for the active access syntax:
//   - dot access (`db.|`): valid JavaScript identifiers stay bare; others use `getCollection("name")`.
//   - bracket access (`db[|`): formatted as `"name"]`.
//   - inside an open bracket quote (`db["|` or `db['|`): escaped content without outer delimiters.
//
// Results are deduplicated and sorted deterministically.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, script string, caretLine, caretOffset int) []analysis.Candidate {
	cat := buildSessionCatalog(ctx, request)
	bytePos := analysis.CaretOffset(script, caretLine, caretOffset)
	raw := Complete(script, bytePos, cat)
	inBracket, quote := bracketContextAt(script, bytePos)

	type candKey struct {
		typ        analysis.CandidateType
		text       string
		definition string
	}
	seen := make(map[candKey]bool, len(raw))
	result := make([]analysis.Candidate, 0, len(raw))
	for _, c := range raw {
		text := c.Text
		if c.Type == analysis.CandidateCollection {
			text = formatCollectionCandidate(c.Text, inBracket, quote)
		}
		candidate := analysis.Candidate{
			Text:       text,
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

func buildSessionCatalog(ctx context.Context, request analysis.CompletionRequest) *catalog.Catalog {
	cat := catalog.New()
	load := request.Catalog.MetadataLoader()
	if request.DefaultDatabase == "" || load == nil {
		return cat
	}
	meta, err := load(ctx, request.DefaultDatabase)
	if err != nil || meta == nil {
		return cat
	}
	cat.LoadMetadata(meta)
	return cat
}

// bracketContextAt reports whether the completion context at cursorOffset is
// bracket collection access (`db[...`) and, if the user has already opened a
// string quote inside the brackets (`db["...` or `db['...`), which quote char.
func bracketContextAt(input string, cursorOffset int) (inBracket bool, quote byte) {
	cursorOffset = max(0, min(cursorOffset, len(input)))
	prefix := extractPrefix(input, cursorOffset)
	tokens := tokenize(input, cursorOffset-len(prefix))
	if detectContext(tokens) != contextAfterBracket {
		return false, 0
	}
	last := tokens[len(tokens)-1]
	if last.Type == parser.TokString && last.Loc >= 0 && last.Loc < len(input) {
		if q := input[last.Loc]; q == '"' || q == '\'' {
			return true, q
		}
	}
	return true, 0
}

func formatCollectionCandidate(name string, inBracket bool, quote byte) string {
	if inBracket {
		if quote == '"' || quote == '\'' {
			return escapeJSString(name, quote)
		}
		return `"` + escapeJSString(name, '"') + `"]`
	}
	if !isValidJSIdentifier(name) {
		return `getCollection("` + escapeJSString(name, '"') + `")`
	}
	return name
}

func escapeJSString(s string, quote byte) string {
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	q := string(quote)
	return strings.ReplaceAll(escaped, q, `\`+q)
}

func isValidJSIdentifier(name string) bool {
	if len(name) == 0 {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isStart := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$'
		if i == 0 {
			if !isStart {
				return false
			}
		} else if !isStart && (c < '0' || c > '9') {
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
