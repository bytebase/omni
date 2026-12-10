package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/v1review/code"
)

// SDLFile is one file of a declarative schema.
type SDLFile struct {
	// Path is the file's path, such as "schemas/public/tables/users.sql".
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

// SDLParseTexter is implemented by an engine whose SDL files hold statements
// a syntax check of the file is not to parse.
type SDLParseTexter interface {
	// SDLParseText returns an SDL text as a syntax check should parse it, with
	// every offset kept.
	SDLParseText(text string) string
}

// DisallowedSDLStatements returns a finding, at the line the statement ends
// on, for each type of each of an SDL text's statements that allowed rejects.
func DisallowedSDLStatements(classifier StatementClassifier, text string, statements []ParsedStatement, allowed func(ParsedStatement, StatementType) bool) []SDLFinding {
	positions := NewPositions(text)
	var findings []SDLFinding
	for _, statement := range statements {
		if statement.Empty {
			continue
		}
		for _, statementType := range classifier.StatementTypes(statement) {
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

// SDLSyntaxErrorFinding is the finding of an SDL text that does not parse, on
// line, or 0 when the error names none.
func SDLSyntaxErrorFinding(content string, line int) SDLFinding {
	return SDLFinding{Code: code.StatementSyntaxError, Error: true, Title: "SQL syntax error", Content: content, Line: line}
}
