package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/v1review/code"
)

// SDLFile is one file of a declarative schema.
type SDLFile struct {
	Path string
	Text string
}

// SDLChecker checks the files of a declarative schema before its release.
type SDLChecker interface {
	// CheckSDL returns the findings of each file. A file holding a statement
	// SDL does not declare has only those findings, coded
	// StatementDisallowedInSDL, and one that does not parse only a
	// StatementSyntaxError.
	CheckSDL(files []SDLFile) [][]SDLFinding
}

// DisallowedSDLStatements returns a finding, at the line the statement ends
// on, for each type of each statement of an SDL text that allowed rejects, or
// the text's syntax error.
func DisallowedSDLStatements(engine interface {
	Parser
	StatementClassifier
}, text string, allowed func(ParsedStatement, StatementType) bool) []SDLFinding {
	statements, err := engine.Parse(text)
	if err != nil {
		return []SDLFinding{{Code: code.StatementSyntaxError, Error: true, Title: "SQL syntax error", Content: err.Error()}}
	}
	positions := NewPositions(text)
	var findings []SDLFinding
	for _, statement := range statements {
		if statement.Empty {
			continue
		}
		for _, statementType := range engine.StatementTypes(statement) {
			if allowed(statement, statementType) {
				continue
			}
			findings = append(findings, SDLFinding{
				Code:  code.StatementDisallowedInSDL,
				Error: true,
				Title: "Disallowed statement in SDL file",
				Content: fmt.Sprintf("Statement type '%s' is not allowed in SDL files.\n\n"+
					"SDL files should only contain CREATE and COMMENT statements to declare the desired schema.\n\n"+
					"Common fixes:\n"+
					"- To modify an object: Update its CREATE statement in the SDL file\n"+
					"- To rename an object: Change the name in its CREATE statement\n"+
					"- To remove an object: Delete its CREATE statement from the SDL file\n"+
					"- Do not use ALTER, RENAME, DROP, or DML statements (INSERT/UPDATE/DELETE)\n\n"+
					"Statement text:\n%s", statementType, statement.Text),
				Line: positions.At(statement.Start).Line + strings.Count(statement.Text, "\n"),
			})
		}
	}
	return findings
}
