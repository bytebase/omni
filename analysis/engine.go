package analysis

// An engine analysis package exports one value, Engine, implementing each
// capability interface below that the engine supports. Bytebase registers that
// value per engine and converts these types once, so every engine-specific
// decision behind a capability (where a statement's text ends, which segments a
// parse keeps, how a syntax error reads) is the engine package's.

// Position is a 1-based line and column in a script, the column counted in
// code points.
type Position struct {
	Line   int
	Column int
}

// SyntaxError is a statement the engine rejects, positioned in the script the
// caller passed. A capability returns it as is, never wrapped, wherever the
// engine rejects a statement.
type SyntaxError struct {
	Position Position
	// Message is the error as a user reads it.
	Message string
	// RawMessage is the parser's own message, without position or context.
	// Empty means Message.
	RawMessage string
}

func (e *SyntaxError) Error() string { return e.Message }

// ParsedStatement is one statement of a parsed script.
type ParsedStatement struct {
	Statement
	// Node is the engine's AST node for the statement. It is nil only where
	// the engine's Parse documentation says its parse tolerates a statement
	// it cannot read.
	Node any
}

// Diagnostic is one error the editor marks in a script.
type Diagnostic struct {
	Start Position
	// End is exclusive. A zero End marks the one character at Start.
	End     Position
	Message string
}

// LSPPosition is a 0-based line and a 0-based character offset counted in
// UTF-16 code units, the position the editor protocol uses.
type LSPPosition struct {
	Line      uint32
	Character uint32
}

// LSPRange is a half-open range of LSP positions.
type LSPRange struct {
	Start LSPPosition
	End   LSPPosition
}

// ExplainFormat is the plan format a caller asks for.
type ExplainFormat int

const (
	// ExplainFormatDefault leaves the format to the engine.
	ExplainFormatDefault ExplainFormat = iota
	ExplainFormatText
	ExplainFormatJSON
	ExplainFormatXML
	ExplainFormatYAML
)

// String returns the format's name, such as "JSON"; ExplainFormatDefault has
// none.
func (f ExplainFormat) String() string {
	switch f {
	case ExplainFormatText:
		return "TEXT"
	case ExplainFormatJSON:
		return "JSON"
	case ExplainFormatXML:
		return "XML"
	case ExplainFormatYAML:
		return "YAML"
	default:
		return ""
	}
}

// Splitter cuts a script into statements.
type Splitter interface {
	// Split returns the script's segments in order, each segment's text
	// script[Start:End]. A SQL engine splits lexically, so its Split never
	// fails, a delimiter in a string, comment or body ends no segment, and its
	// segments tile the script: each starts where the one before it ends, the
	// first at 0 and the last ending at len(script). A segment holding no
	// statement (whitespace, comments, a lone delimiter) is marked Empty. An
	// engine that finds statements by parsing (MongoDB, Cosmos DB,
	// Elasticsearch) returns the error its parse fails with, and no segment
	// for a script holding no statement.
	Split(script string) ([]Statement, error)
}

// Parser parses a script into statements.
type Parser interface {
	// Parse returns the script's statements, none of them Empty, so a script
	// holding no statement returns none. The first statement the engine
	// rejects returns a *SyntaxError.
	Parse(script string) ([]ParsedStatement, error)
}

// StatementClassifier names what a parsed statement does.
type StatementClassifier interface {
	// StatementTypes returns the types of one statement Parse returned. An
	// empty result records nothing for the statement; StatementTypeUnspecified
	// records a statement the engine does not name.
	StatementTypes(statement ParsedStatement) []StatementType
}

// StatementRanger finds the statements an editor highlights.
type StatementRanger interface {
	// StatementRanges returns the range of each statement in order. A SQL
	// engine finds them lexically, as its Split does, so a script that does
	// not parse still has its ranges.
	StatementRanges(script string) []LSPRange
}

// Diagnoser reports the problems an editor marks in a script.
type Diagnoser interface {
	// Diagnose reports each problem once, where it is in the script, and
	// none for a script holding no statement.
	Diagnose(script string) []Diagnostic
}

// QueryValidator decides whether a script may run in a read-only editor.
type QueryValidator interface {
	// ValidateQuery reports whether every statement of the script is read-only
	// and whether every statement returns rows. A script the engine rejects
	// returns a *SyntaxError.
	ValidateQuery(script string) (readOnly bool, returnsData bool, err error)
}

// Explainer writes the EXPLAIN statement that plans a statement.
type Explainer interface {
	// Explain returns the statement that plans statement in format, falling
	// back to the engine's own format for one it does not offer. It returns
	// ErrExplainAnalyzeExecutes for a statement that would execute what it
	// plans, and a *SyntaxError for one the engine rejects.
	Explain(statement string, format ExplainFormat) (string, error)
}
