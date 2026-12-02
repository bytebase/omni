package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mysql/catalog"
)

var _ analysis.SDLChecker = Engine

// CheckSDL allows the statements an SDL text declares a schema with, outside
// the SET sql_mode framing that SDLParseText leaves out.
func (e engine) CheckSDL(files []analysis.SDLFile) [][]analysis.SDLFinding {
	results := make([][]analysis.SDLFinding, 0, len(files))
	for _, file := range files {
		results = append(results, analysis.DisallowedSDLStatements(e, catalog.SDLParseText(file.Text), func(_ analysis.ParsedStatement, statementType StatementType) bool {
			switch statementType {
			case CreateTable, CreateIndex, CreateView, CreateFunction, CreateProcedure, CreateTrigger, CreateEvent:
				return true
			default:
				return false
			}
		}))
	}
	return results
}
