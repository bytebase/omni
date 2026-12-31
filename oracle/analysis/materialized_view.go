package analysis

import (
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oracle/parser"
)

// MaterializedViewParts returns a materialized view's build and refresh clause
// and its query. An older sync stored both as the definition: BUILD DEFERRED
// REFRESH COMPLETE ON DEMAND AS SELECT ....
func MaterializedViewParts(view *metadata.MaterializedViewMetadata) (refresh, query string) {
	refresh, query = view.GetRefresh(), view.GetDefinition()
	if refresh != "" {
		return refresh, query
	}
	lexer := parser.NewLexer(query)
	for i, depth := 0, 0; ; i++ {
		token := lexer.NextToken()
		if token.Type == 0 {
			return "", query
		}
		word := strings.ToUpper(query[token.Loc:token.End])
		if i == 0 && word != "BUILD" && word != "REFRESH" && word != "NEVER" && word != "ON" {
			return "", query
		}
		switch word {
		case "(":
			depth++
		case ")":
			depth--
		case "AS":
			if depth == 0 {
				return strings.TrimSpace(query[:token.Loc]), strings.TrimLeft(query[token.End:], " \t\r\n")
			}
		}
	}
}
