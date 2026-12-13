package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mysql/catalog"
)

var (
	_ analysis.SDLChecker     = Engine
	_ analysis.SDLParseTexter = Engine
)

// SDLParseText is catalog.SDLParseText.
func (engine) SDLParseText(text string) string {
	return catalog.SDLParseText(text)
}

// CheckSDL allows the statements an SDL text declares a schema with, outside
// the SET sql_mode framing that SDLParseText leaves out.
func (e engine) CheckSDL(files []analysis.SDLFile) [][]analysis.SDLFinding {
	results := make([][]analysis.SDLFinding, 0, len(files))
	for _, file := range files {
		text := catalog.SDLParseText(file.Text)
		statements, err := e.Parse(text)
		if err != nil {
			finding := analysis.SDLSyntaxErrorFinding(err.Error(), 0)
			var syntaxErr *analysis.SyntaxError
			if errors.As(err, &syntaxErr) {
				finding.Line = syntaxErr.Position.Line
			}
			results = append(results, []analysis.SDLFinding{finding})
			continue
		}
		results = append(results, analysis.DisallowedSDLStatements(e, text, statements, func(_ analysis.ParsedStatement, statementType analysis.StatementType) bool {
			switch statementType {
			case analysis.CreateTable, analysis.CreateIndex, analysis.CreateView, analysis.CreateFunction, analysis.CreateProcedure, analysis.CreateTrigger, analysis.CreateEvent:
				return true
			default:
				return false
			}
		}))
	}
	return results
}
