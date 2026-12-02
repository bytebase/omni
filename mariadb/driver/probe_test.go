package driver

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/bytebase/omni/driver"
)

// probeSession records the statements a probe sends and answers each with
// answer, or with one empty result.
type probeSession struct {
	answer     func(statement string) ([]*driver.Result, error)
	statements []string
	closed     bool
}

func (s *probeSession) Query(_ context.Context, statement string, _ driver.QueryOptions) ([]*driver.Result, error) {
	s.statements = append(s.statements, statement)
	if s.answer == nil {
		return []*driver.Result{{Statement: statement}}, nil
	}
	return s.answer(statement)
}

func (s *probeSession) Close() error {
	s.closed = true
	return nil
}

type probeQuerier struct{ session *probeSession }

func (q probeQuerier) Session(context.Context) (driver.Session, error) {
	return q.session, nil
}

func TestProbe(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")

	t.Run("transaction", func(t *testing.T) {
		plan := &driver.Result{Statement: "EXPLAIN SELECT @a"}
		session := &probeSession{answer: func(statement string) ([]*driver.Result, error) {
			switch statement {
			case "EXPLAIN SELECT @a":
				return []*driver.Result{{}, plan}, nil
			case "SET @b = 1":
				// A pre-execution's statement error does not stop the probe.
				return []*driver.Result{{Err: boom}}, nil
			}
			return nil, nil
		}}
		result, err := probe(ctx, probeQuerier{session}, "EXPLAIN SELECT @a", driver.ProbeOptions{PreExecutions: []string{"", "SET @a = 1", "SET @b = 1"}})
		if err != nil || result != plan {
			t.Fatalf("probe = %v, %v; want the last result", result, err)
		}
		want := []string{"START TRANSACTION", "SET @a = 1", "SET @b = 1", "EXPLAIN SELECT @a", "ROLLBACK"}
		if !slices.Equal(session.statements, want) || !session.closed {
			t.Fatalf("sent %q, closed %v; want %q, closed", session.statements, session.closed, want)
		}
	})

	t.Run("autocommit", func(t *testing.T) {
		session := &probeSession{answer: func(string) ([]*driver.Result, error) { return nil, nil }}
		result, err := probe(ctx, probeQuerier{session}, "EXPLAIN SELECT @a", driver.ProbeOptions{Autocommit: true, PreExecutions: []string{"SET @a = 1"}})
		if err != nil || result == nil || result.Statement != "" {
			t.Fatalf("probe = %v, %v; want an empty result", result, err)
		}
		if want := []string{"SET @a = 1", "EXPLAIN SELECT @a"}; !slices.Equal(session.statements, want) {
			t.Fatalf("sent %q, want %q", session.statements, want)
		}
	})

	t.Run("failures", func(t *testing.T) {
		session := &probeSession{answer: func(string) ([]*driver.Result, error) { return nil, boom }}
		_, err := probe(ctx, probeQuerier{session}, "EXPLAIN SELECT 1", driver.ProbeOptions{})
		if err == nil || err.Error() != "failed to start the probe transaction: boom" || !errors.Is(err, boom) {
			t.Fatalf("begin failure = %v", err)
		}
		if want := []string{"START TRANSACTION"}; !slices.Equal(session.statements, want) || !session.closed {
			t.Fatalf("sent %q, closed %v; want %q, closed", session.statements, session.closed, want)
		}

		session = &probeSession{answer: func(statement string) ([]*driver.Result, error) {
			if statement == "SET @a = 1" {
				return nil, boom
			}
			return nil, nil
		}}
		_, err = probe(ctx, probeQuerier{session}, "EXPLAIN SELECT 1", driver.ProbeOptions{PreExecutions: []string{"SET @a = 1"}})
		if err == nil || err.Error() != "failed to execute pre-execution: SET @a = 1: boom" {
			t.Fatalf("pre-execution failure = %v", err)
		}
		if want := []string{"START TRANSACTION", "SET @a = 1", "ROLLBACK"}; !slices.Equal(session.statements, want) {
			t.Fatalf("sent %q, want %q", session.statements, want)
		}

		session = &probeSession{answer: func(string) ([]*driver.Result, error) { return []*driver.Result{{Err: boom}}, nil }}
		if _, err := probe(ctx, probeQuerier{session}, "EXPLAIN SELECT 1", driver.ProbeOptions{Autocommit: true}); err != boom {
			t.Fatalf("statement failure = %v, want %v", err, boom)
		}
		session = &probeSession{answer: func(statement string) ([]*driver.Result, error) {
			if statement == "EXPLAIN SELECT 1" {
				return []*driver.Result{{Err: boom}}, nil
			}
			return nil, nil
		}}
		if _, err := probe(ctx, probeQuerier{session}, "EXPLAIN SELECT 1", driver.ProbeOptions{}); err != boom {
			t.Fatalf("statement failure = %v, want %v", err, boom)
		}
		if want := []string{"START TRANSACTION", "EXPLAIN SELECT 1", "ROLLBACK"}; !slices.Equal(session.statements, want) {
			t.Fatalf("sent %q, want %q", session.statements, want)
		}
	})
}
