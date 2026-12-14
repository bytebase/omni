package shell

import (
	"errors"
	"testing"
)

// TestParseSingleStatementContract pins the strict single-statement contract:
// parse errors and extra statements are rejected rather than silently dropped
// (BYT-9950: dropped statements made migrations appear to skip commands).
func TestParseSingleStatementContract(t *testing.T) {
	t.Run("valid single statement", func(t *testing.T) {
		op, err := parse(`db.users.find({ name: "alice" })`)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if op.OpType != OpFind {
			t.Errorf("expected OpFind, got %v", op.OpType)
		}
	})

	t.Run("comment-only input is a no-op", func(t *testing.T) {
		op, err := parse("// just a comment\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if op.OpType != OpNoOp {
			t.Errorf("expected OpNoOp, got %v", op.OpType)
		}
	})

	t.Run("invalid statement is rejected", func(t *testing.T) {
		_, err := parse("db.users.find({ name: })")
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Fatalf("expected *ParseError, got %T: %v", err, err)
		}
	})

	t.Run("valid statement followed by invalid is rejected", func(t *testing.T) {
		_, err := parse("db.users.find();\nthis is not mongosh")
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Fatalf("expected *ParseError, got %T: %v", err, err)
		}
		if pe.Line != 2 {
			t.Errorf("expected error on line 2, got %d", pe.Line)
		}
	})

	t.Run("multiple valid statements are rejected", func(t *testing.T) {
		_, err := parse("db.users.find();\n/* é */ db.orders.find(); db.items.find();")
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Fatalf("expected *ParseError, got %T: %v", err, err)
		}
		want := ParseError{Line: 2, Column: 9, Message: "expected a single statement, got multiple"}
		if *pe != want {
			t.Errorf("got %+v, want %+v", *pe, want)
		}
	})
}

// TestParseCreateIndexArithmeticTTL pins the BYT-9950 statement: arithmetic
// expressions are not supported, and parse must surface the error instead of
// silently dropping the statement.
func TestParseCreateIndexArithmeticTTL(t *testing.T) {
	_, err := parse(`db.cs_customer_frequency.createIndex(
  { trans_date: 1 },
  { expireAfterSeconds: 90 * 24 * 60 * 60, name: "cs_customer_frequency_idx2" }
);`)
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *ParseError, got %T: %v", err, err)
	}
}
