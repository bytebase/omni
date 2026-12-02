package driver

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/bytebase/omni/driver"
)

// probeSession records the statements a probe sends and answers each with
// answer, or with one empty result.
type probeSession struct {
	answer     func(ctx context.Context, statement string) ([]*driver.Result, error)
	statements []string
	closed     bool
}

func (s *probeSession) Query(ctx context.Context, statement string, _ driver.QueryOptions) ([]*driver.Result, error) {
	s.statements = append(s.statements, statement)
	if s.answer == nil {
		return []*driver.Result{{Statement: statement}}, nil
	}
	return s.answer(ctx, statement)
}

func (s *probeSession) Close() error {
	s.closed = true
	return nil
}

type probeQuerier struct {
	session *probeSession
	opened  *int
}

func (q probeQuerier) Session(context.Context) (driver.Session, error) {
	if q.opened != nil {
		*q.opened++
	}
	return q.session, nil
}

func TestProbe(t *testing.T) {
	boom := errors.New("boom")

	t.Run("transaction", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		plan := &driver.Result{Statement: "EXPLAIN SELECT @a"}
		var rollbackErr error
		var rollbackDeadline bool
		session := &probeSession{answer: func(ctx context.Context, statement string) ([]*driver.Result, error) {
			switch statement {
			case "EXPLAIN SELECT @a":
				cancel()
				return []*driver.Result{plan, {}}, nil
			case "ROLLBACK":
				rollbackErr = ctx.Err()
				deadline, ok := ctx.Deadline()
				rollbackDeadline = ok && time.Until(deadline) <= 5*time.Second
			}
			return nil, nil
		}}
		result, err := probe(ctx, probeQuerier{session: session}, "EXPLAIN SELECT @a", driver.ProbeOptions{PreExecutions: []string{"", "SET @a = 1"}})
		if err != nil || result != plan {
			t.Fatalf("probe = %v, %v; want the first result", result, err)
		}
		want := []string{"START TRANSACTION", "SET @a = 1", "EXPLAIN SELECT @a", "ROLLBACK"}
		if !slices.Equal(session.statements, want) || !session.closed {
			t.Fatalf("sent %q, closed %v; want %q, closed", session.statements, session.closed, want)
		}
		if rollbackErr != nil {
			t.Fatalf("the rollback ran on a canceled context: %v", rollbackErr)
		}
		if !rollbackDeadline {
			t.Fatal("the rollback has no five-second deadline")
		}
	})

	t.Run("autocommit", func(t *testing.T) {
		var opened int
		_, err := probe(context.Background(), probeQuerier{opened: &opened}, "SELECT 1", driver.ProbeOptions{Autocommit: true, PreExecutions: []string{"SET @a = 1"}})
		if err == nil || err.Error() != "a probe with pre-executions cannot run outside a transaction" || opened != 0 {
			t.Fatalf("probe = %v after %d sessions; want a refusal before any", err, opened)
		}

		session := &probeSession{answer: func(context.Context, string) ([]*driver.Result, error) { return nil, nil }}
		result, err := probe(context.Background(), probeQuerier{session: session}, "SELECT 1", driver.ProbeOptions{Autocommit: true})
		if err != nil || result == nil || result.Statement != "" {
			t.Fatalf("probe = %v, %v; want an empty result", result, err)
		}
		if want := []string{"SELECT 1"}; !slices.Equal(session.statements, want) {
			t.Fatalf("sent %q, want %q", session.statements, want)
		}
	})

	t.Run("failures", func(t *testing.T) {
		ctx := context.Background()
		session := &probeSession{answer: func(context.Context, string) ([]*driver.Result, error) {
			return []*driver.Result{{Err: boom}}, nil
		}}
		_, err := probe(ctx, probeQuerier{session: session}, "EXPLAIN SELECT 1", driver.ProbeOptions{})
		if err == nil || err.Error() != "failed to start the probe transaction: boom" || !errors.Is(err, boom) {
			t.Fatalf("begin failure = %v", err)
		}
		if want := []string{"START TRANSACTION"}; !slices.Equal(session.statements, want) || !session.closed {
			t.Fatalf("sent %q, closed %v; want %q, closed", session.statements, session.closed, want)
		}

		session = &probeSession{answer: func(_ context.Context, statement string) ([]*driver.Result, error) {
			if statement == "SET @a = 1" {
				return []*driver.Result{{}, {Err: boom}}, nil
			}
			return nil, nil
		}}
		_, err = probe(ctx, probeQuerier{session: session}, "EXPLAIN SELECT 1", driver.ProbeOptions{PreExecutions: []string{"SET @a = 1"}})
		if err == nil || err.Error() != "failed to execute pre-execution: SET @a = 1: boom" {
			t.Fatalf("pre-execution failure = %v", err)
		}
		if want := []string{"START TRANSACTION", "SET @a = 1", "ROLLBACK"}; !slices.Equal(session.statements, want) {
			t.Fatalf("sent %q, want %q", session.statements, want)
		}

		session = &probeSession{answer: func(context.Context, string) ([]*driver.Result, error) { return []*driver.Result{{Err: boom}, {}}, nil }}
		if _, err := probe(ctx, probeQuerier{session: session}, "EXPLAIN SELECT 1", driver.ProbeOptions{Autocommit: true}); err != boom {
			t.Fatalf("statement failure = %v, want %v", err, boom)
		}
		session = &probeSession{answer: func(_ context.Context, statement string) ([]*driver.Result, error) {
			if statement == "EXPLAIN SELECT 1" {
				return []*driver.Result{{Err: boom}}, nil
			}
			return nil, nil
		}}
		if _, err := probe(ctx, probeQuerier{session: session}, "EXPLAIN SELECT 1", driver.ProbeOptions{}); err != boom {
			t.Fatalf("statement failure = %v, want %v", err, boom)
		}
		if want := []string{"START TRANSACTION", "EXPLAIN SELECT 1", "ROLLBACK"}; !slices.Equal(session.statements, want) {
			t.Fatalf("sent %q, want %q", session.statements, want)
		}
	})
}
