package shell

import (
	"errors"

	"github.com/bytebase/omni/mongo/parser"
	"github.com/bytebase/omni/review"
)

// parse parses a single MongoDB shell statement and returns the operation.
// The input must contain exactly one executable statement: parse errors and
// extra statements are rejected rather than silently dropped.
//
// Input that contains no executable statements (e.g., only comments or
// whitespace) is treated as a no-op: parse returns an operation with
// OpType = OpNoOp and no error, mirroring mongosh, where evaluating a
// comment-only line is silently successful.
func parse(statement string) (*operation, error) {
	nodes, err := parser.Parse(statement)
	if err != nil {
		var pe *parser.ParseError
		if errors.As(err, &pe) {
			return nil, &ParseError{
				Line:    pe.Line,
				Column:  pe.Column,
				Message: pe.Message,
			}
		}
		return nil, err
	}

	switch len(nodes) {
	case 0:
		// Comment-only / whitespace-only input: no-op, no error.
		return &operation{OpType: OpNoOp}, nil
	case 1:
		return translateNode(nodes[0])
	default:
		line, column := review.Index(statement).Position(nodes[1].GetLoc().Start)
		return nil, &ParseError{
			Line:    line,
			Column:  column,
			Message: "expected a single statement, got multiple",
		}
	}
}
