package completion

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/databricks/parser"
)

// TestReservedWordsMatchTheGrammar holds reservedWords to the keywords the
// grammar leaves out of ansiNonReserved.
func TestReservedWordsMatchTheGrammar(t *testing.T) {
	grammar, err := os.ReadFile("../testdata/SqlBaseParser.g4")
	require.NoError(t, err)
	rule := regexp.MustCompile(`(?s)\nansiNonReserved\n(.*?)\n    ;`).FindSubmatch(grammar)
	require.NotNil(t, rule)
	words := map[string]bool{}
	for _, word := range regexp.MustCompile(`\b[A-Z][A-Z_]+\b`).FindAllString(regexp.MustCompile(`//.*`).ReplaceAllString(string(rule[1]), ""), -1) {
		words[word] = true
	}
	require.Greater(t, len(words), 200)
	for word := range reservedWords {
		require.False(t, words[word], word)
		toks, err := parser.Tokenize(strings.ToLower(word))
		require.NoError(t, err)
		require.True(t, toks[0].Kind.IsIdentifier() && toks[0].Kind != parser.TokIdent, word)
	}
}
