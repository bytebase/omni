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
	ctx := context.Background()
	boom := errors.New("boom")

	t.Run("tenant mode", func(t *testing.T) {
		plan := &driver.Result{Statement: "EXPLAIN SELECT 1"}
		session := &probeSession{answer: func(statement string) ([]*driver.Result, error) {
			switch statement {
			case currentDatabaseOwnerQuery:
				return []*driver.Result{{Rows: [][]driver.Value{{{Kind: driver.String, String: "app owner"}}}}}, nil
			case "EXPLAIN SELECT 1":
				return []*driver.Result{plan, {}}, nil
			}
			return nil, nil
		}}
		result, err := probe(ctx, probeQuerier{session: session}, true, "EXPLAIN SELECT 1", driver.ProbeOptions{PreExecutions: []string{"", "SET a = 1"}})
		if err != nil || result != plan {
			t.Fatalf("probe = %v, %v; want the first result", result, err)
		}
		want := []string{currentDatabaseOwnerQuery, "BEGIN;", `SET SESSION ROLE "app owner";`, "", "SET a = 1", "EXPLAIN SELECT 1", "ROLLBACK;"}
		if !slices.Equal(session.statements, want) || !session.closed {
			t.Fatalf("sent %q, closed %v; want %q, closed", session.statements, session.closed, want)
		}
	})

	t.Run("autocommit", func(t *testing.T) {
		var opened int
		_, err := probe(ctx, probeQuerier{opened: &opened}, false, "SELECT 1", driver.ProbeOptions{Autocommit: true, PreExecutions: []string{"SET a = 1"}})
		if err == nil || err.Error() != "a probe with pre-executions cannot run outside a transaction" || opened != 0 {
			t.Fatalf("probe = %v after %d sessions; want a refusal before any", err, opened)
		}

		session := &probeSession{}
		if _, err := probe(ctx, probeQuerier{session: session}, true, "SELECT 1", driver.ProbeOptions{Autocommit: true}); err != nil {
			t.Fatal(err)
		}
		if want := []string{"SELECT 1"}; !slices.Equal(session.statements, want) {
			t.Fatalf("sent %q, want %q", session.statements, want)
		}
	})

	t.Run("failures", func(t *testing.T) {
		session := &probeSession{answer: func(string) ([]*driver.Result, error) { return []*driver.Result{{Err: boom}}, nil }}
		_, err := probe(ctx, probeQuerier{session: session}, false, "EXPLAIN SELECT 1", driver.ProbeOptions{})
		if err == nil || err.Error() != "failed to start the probe transaction: boom" || !errors.Is(err, boom) {
			t.Fatalf("begin failure = %v", err)
		}

		session = &probeSession{answer: func(statement string) ([]*driver.Result, error) {
			if statement == "SET a = 1" {
				return []*driver.Result{{Err: boom}}, nil
			}
			return nil, nil
		}}
		_, err = probe(ctx, probeQuerier{session: session}, false, "EXPLAIN SELECT 1", driver.ProbeOptions{PreExecutions: []string{"SET a = 1"}})
		if err == nil || err.Error() != "failed to execute pre-execution: SET a = 1: boom" {
			t.Fatalf("pre-execution failure = %v", err)
		}
		if want := []string{"BEGIN;", "SET a = 1", "ROLLBACK;"}; !slices.Equal(session.statements, want) || !session.closed {
			t.Fatalf("sent %q, closed %v; want %q, closed", session.statements, session.closed, want)
		}

		session = &probeSession{answer: func(string) ([]*driver.Result, error) { return nil, nil }}
		_, err = probe(ctx, probeQuerier{session: session}, false, "EXPLAIN SELECT 1", driver.ProbeOptions{})
		if err == nil || err.Error() != "the probe returned no result" {
			t.Fatalf("empty answer = %v", err)
		}

		session = &probeSession{answer: func(string) ([]*driver.Result, error) { return []*driver.Result{{Err: boom}}, nil }}
		if _, err := probe(ctx, probeQuerier{session: session}, false, "EXPLAIN SELECT 1", driver.ProbeOptions{Autocommit: true}); err != boom {
			t.Fatalf("statement failure = %v, want %v", err, boom)
		}
		session = &probeSession{answer: func(statement string) ([]*driver.Result, error) {
			if statement == "EXPLAIN SELECT 1" {
				return []*driver.Result{{Err: boom}}, nil
			}
			return nil, nil
		}}
		if _, err := probe(ctx, probeQuerier{session: session}, false, "EXPLAIN SELECT 1", driver.ProbeOptions{}); err != boom {
			t.Fatalf("statement failure = %v, want %v", err, boom)
		}
		if want := []string{"BEGIN;", "EXPLAIN SELECT 1", "ROLLBACK;"}; !slices.Equal(session.statements, want) {
			t.Fatalf("sent %q, want %q", session.statements, want)
		}
	})
}
