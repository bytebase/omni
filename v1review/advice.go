package v1review

import (
	"errors"
	"math"
	"unicode/utf8"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/v1review/code"
)

// Rule evaluates one V1 rule type for one engine and returns its advice: the
// judgment of the engine's rule function rendered as the V1 advisor rendered
// it. An error is a rule that could not run, such as a missing payload; its
// text is the V1 advisor's.
type Rule[N any] func(in *Input[N]) ([]Advice, error)

// Statement is one statement of the reviewed script as Bytebase split and
// parsed it.
type Statement[N any] struct {
	// Node is the statement's AST.
	Node N
	// Text is the statement's text as the splitter cut it, leading
	// whitespace and comments included.
	Text string
	// Start is where the splitter places the statement, nil when it places
	// it nowhere.
	Start *Position
}

// BaseLine is the 0-based line of the script on which Text begins.
func (s Statement[N]) BaseLine() int {
	if s.Start == nil {
		return 0
	}
	return int(s.Start.Line) - 1
}

// Position is a place in the reviewed script: a 1-based line, and a column
// only where the V1 advisor reported one.
type Position struct {
	Line, Column int32
}

// Advice is one piece of V1 advice. Bytebase sets its status from the rule's
// level.
type Advice struct {
	Code code.Code
	// Title is the advice's title; empty means the rule type.
	Title   string
	Content string
	// Start is where the advice points, nil for nowhere; End is where it
	// ends, nil when it names no end.
	Start, End *Position
	// Warning reports the advice as a warning whatever the rule's level.
	Warning bool
}

// Input is what Bytebase hands a Rule: the parsed statements and the
// Request.
type Input[N any] struct {
	// Statements are the script's parsed statements, and Nodes[i] is
	// Statements[i].Node.
	Statements []Statement[N]
	Nodes      []N
	Request
}

// Request is what a rule reads besides the statements: the rule's type and
// payload, and the snapshots and facts the V1 advisors read from their
// context.
type Request struct {
	// Type is the rule type's name, such as "NAMING_TABLE".
	Type string
	// Payload is the rule's payload.
	Payload Payload
	// Original and Final are the schema before and after the script, nil
	// when Bytebase holds no snapshot.
	Original, Final *Schema
	// DBSchema is the synced schema and ObjectCaseSensitive the instance's
	// object name case sensitivity, as Bytebase holds them.
	DBSchema            *metadata.DatabaseSchemaMetadata
	ObjectCaseSensitive bool
	// CurrentDatabase is the database the script runs in.
	CurrentDatabase string
	// SessionUser is the user the script runs as; PostgreSQL rules resolve
	// the synced search path's $user to it.
	SessionUser string
	// PriorBackup holds the prior-backup facts, set only for
	// BUILTIN_PRIOR_BACKUP_CHECK.
	PriorBackup *PriorBackupFacts
}

// DB returns the synced schema as a Schema, empty when there is none.
func (r *Request) DB() Schema {
	if r.DBSchema == nil {
		return Schema{}
	}
	return Schema{Metadata: r.DBSchema, ObjectCaseSensitive: r.ObjectCaseSensitive}
}

// Payload is a V1 rule payload. At most one field is set, as in Bytebase's
// proto; nil is a payload of that kind left unset.
type Payload struct {
	Number      *NumberPayload
	StringArray *StringArrayPayload
	Naming      *NamingPayload
	NamingCase  *CaseConfig
	Comment     *CommentPayload
}

// NumberPayload is the V1 NumberRulePayload.
type NumberPayload struct{ Number int }

// StringArrayPayload is the V1 StringArrayRulePayload.
type StringArrayPayload struct{ List []string }

// NamingPayload is the V1 NamingRulePayload. MaxLength 0 means
// DefaultNameLengthLimit.
type NamingPayload struct {
	Format    string
	MaxLength int
}

// CommentPayload is the V1 CommentConventionRulePayload.
type CommentPayload struct {
	Required  bool
	MaxLength int
}

// DefaultNameLengthLimit is the name length a naming payload's MaxLength of 0
// stands for.
const DefaultNameLengthLimit = 63

func requireNumber[N any](in *Input[N], msg string) (int, error) {
	if in.Payload.Number == nil {
		return 0, errors.New(msg)
	}
	return in.Payload.Number.Number, nil
}

func requireStrings[N any](in *Input[N], msg string) ([]string, error) {
	if in.Payload.StringArray == nil {
		return nil, errors.New(msg)
	}
	return in.Payload.StringArray.List, nil
}

func requireNaming[N any](in *Input[N], msg string) (*NamingPayload, int, error) {
	p := in.Payload.Naming
	if p == nil {
		return nil, 0, errors.New(msg)
	}
	maxLength := p.MaxLength
	if maxLength == 0 {
		maxLength = DefaultNameLengthLimit
	}
	return p, maxLength, nil
}

// panicNilSchema fails as the V1 advisor did when it read a snapshot Bytebase
// did not hold: with a nil pointer dereference, which Bytebase recovers into
// the rule's error.
func panicNilSchema() {
	var s *Schema
	nilSchemaSink = s.Metadata
}

var nilSchemaSink any

// LinePosition returns a position on line, clamping lines before the first.
func LinePosition(line int) *Position {
	return &Position{Line: int32(min(max(line, 1), math.MaxInt32))}
}

// RuneLine returns the 1-based line of byteOffset in sql, counting a CR, an
// LF, or a CRLF as one line break.
func RuneLine(sql string, byteOffset int) int32 {
	byteOffset = min(max(byteOffset, 0), len(sql))
	line := int32(1)
	for i := 0; i < byteOffset; {
		r, size := utf8.DecodeRuneInString(sql[i:])
		if i+size > byteOffset {
			break
		}
		switch r {
		case '\r':
			line++
		case '\n':
			if i == 0 || sql[i-1] != '\r' {
				line++
			}
		default:
		}
		i += size
	}
	return line
}
