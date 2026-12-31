package analysis

import (
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/parser"
)

const checkOption = "WITH CHECK OPTION"

// ViewParts returns the parts a CREATE VIEW or ALTER VIEW states. The statement
// is split at its keywords and not parsed. ok is false for any other text, such
// as a view's query alone.
func ViewParts(statement string) (view *metadata.ViewMetadata, ok bool) {
	// Most views are stored by their parts: only the first word of a query is
	// read.
	first := parser.NewLexer(statement).NextToken()
	if word := strings.ToUpper(statement[first.Loc:first.End]); word != "CREATE" && word != "ALTER" {
		return nil, false
	}
	tokens := parser.Tokenize(statement)
	word := func(i int) string {
		if i < 0 || i >= len(tokens) {
			return ""
		}
		return strings.ToUpper(statement[tokens[i].Loc:tokens[i].End])
	}
	i := 1
	if word(i) == "OR" {
		i += 2
	}
	if word(i) != "VIEW" {
		return nil, false
	}
	i += 2
	for word(i) == "." {
		i += 2
	}
	view = &metadata.ViewMetadata{}
	if word(i) == "(" {
		for i++; i < len(tokens) && word(i) != ")"; i++ {
			if word(i) != "," {
				view.ColumnNames = append(view.ColumnNames, tokens[i].Str)
			}
		}
		i++
	}
	if word(i) == "WITH" {
		var options []string
		for i++; i < len(tokens) && word(i) != "AS"; i++ {
			if word(i) != "," {
				options = append(options, word(i))
			}
		}
		view.Options = "WITH " + strings.Join(options, ", ")
	}
	if word(i) != "AS" || i+1 >= len(tokens) {
		return nil, false
	}
	query, end := tokens[i].End, len(tokens)
	rest := ""
	if word(end-1) == ";" {
		end--
		rest = statement[tokens[end].End:]
		statement = statement[:tokens[end].Loc]
	}
	if word(end-3) == "WITH" && word(end-2) == "CHECK" && word(end-1) == "OPTION" {
		view.CheckOption = "CASCADED"
		rest = statement[tokens[end-1].End:] + rest
		statement = statement[:tokens[end-3].Loc]
	}
	view.Definition = strings.TrimSpace(strings.TrimSpace(statement[query:]) + " " + strings.TrimSpace(rest))
	return view, true
}

// UpgradedView returns a view by its parts: view itself, or the parts of the
// CREATE VIEW that an older sync stored as the definition.
func UpgradedView(view *metadata.ViewMetadata) *metadata.ViewMetadata {
	parts, ok := ViewParts(view.GetDefinition())
	if !ok {
		return view
	}
	return &metadata.ViewMetadata{
		Name:              view.GetName(),
		Definition:        parts.Definition,
		ColumnNames:       parts.ColumnNames,
		Options:           parts.Options,
		CheckOption:       parts.CheckOption,
		Comment:           view.GetComment(),
		DependencyColumns: view.GetDependencyColumns(),
		Columns:           view.GetColumns(),
		Triggers:          view.GetTriggers(),
		Indexes:           view.GetIndexes(),
		SkipDump:          view.GetSkipDump(),
	}
}

// ViewStatement returns the CREATE VIEW that makes view. Its schema and name are
// those of today: the text SQL Server keeps still has the ones from before a
// rename. A view whose definition the server withholds is a comment saying so.
func ViewStatement(schema string, view *metadata.ViewMetadata) string {
	view = UpgradedView(view)
	query := view.GetDefinition()
	if !holdsCode(query) {
		return query
	}
	var b strings.Builder
	b.WriteString("CREATE VIEW ")
	if schema != "" {
		b.WriteString(bracket(schema) + ".")
	}
	b.WriteString(bracket(view.GetName()))
	if names := view.GetColumnNames(); len(names) > 0 {
		quoted := make([]string, len(names))
		for i, name := range names {
			quoted[i] = bracket(name)
		}
		b.WriteString(" (" + strings.Join(quoted, ", ") + ")")
	}
	if view.GetOptions() != "" {
		b.WriteString("\n" + view.GetOptions())
	}
	b.WriteString("\nAS\n" + query)
	if view.GetCheckOption() != "" {
		b.WriteString("\n" + checkOption)
	}
	return b.String()
}

// IsSchemaBound reports whether view is WITH SCHEMABINDING, also for one whose
// definition the server withholds.
func IsSchemaBound(view *metadata.ViewMetadata) bool {
	return strings.Contains(UpgradedView(view).GetOptions(), "SCHEMABINDING")
}

// holdsCode reports whether text holds more than comments.
func holdsCode(text string) bool {
	return parser.NewLexer(text).NextToken().Type != 0
}

func bracket(name string) string {
	return "[" + strings.ReplaceAll(name, "]", "]]") + "]"
}
