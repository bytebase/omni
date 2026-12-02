package driver

import (
	"context"
	"errors"
	"slices"
	"testing"

	omnidriver "github.com/bytebase/omni/driver"
)

// probeSession records the statements a probe sends and answers each with
// answer.
type probeSession struct {
	answer     func(statement string) ([]*omnidriver.Result, error)
	statements []string
	closed     bool
}

func (s *probeSession) Query(_ context.Context, statement string, _ omnidriver.QueryOptions) ([]*omnidriver.Result, error) {
	s.statements = append(s.statements, statement)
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

func (q probeQuerier) Session(context.Context) (omnidriver.Session, error) {
	if q.opened != nil {
		*q.opened++
	}
	return q.session, nil
}

func TestProbe(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")

	for _, opts := range []omnidriver.ProbeOptions{{}, {Autocommit: true, PreExecutions: []string{"ALTER SESSION SET NLS_DATE_FORMAT = 'YYYY'"}}} {
		var opened int
		_, err := probe(ctx, probeQuerier{opened: &opened}, "SELECT 1 FROM DUAL", opts)
		if err == nil || err.Error() != "an autocommit-only probe runs alone without pre-executions" || opened != 0 {
			t.Fatalf("probe(%+v) = %v after %d sessions; want a refusal before any", opts, err, opened)
		}
	}

	plan := &omnidriver.Result{Statement: "EXPLAIN PLAN FOR SELECT 1 FROM DUAL"}
	session := &probeSession{answer: func(string) ([]*omnidriver.Result, error) { return []*omnidriver.Result{plan, {}}, nil }}
	result, err := probe(ctx, probeQuerier{session: session}, "EXPLAIN PLAN FOR SELECT 1 FROM DUAL", omnidriver.ProbeOptions{Autocommit: true})
	if err != nil || result != plan {
		t.Fatalf("probe = %v, %v; want the first result", result, err)
	}
	if want := []string{"EXPLAIN PLAN FOR SELECT 1 FROM DUAL"}; !slices.Equal(session.statements, want) || !session.closed {
		t.Fatalf("sent %q, closed %v; want %q, closed", session.statements, session.closed, want)
	}

	session = &probeSession{answer: func(string) ([]*omnidriver.Result, error) { return nil, nil }}
	if result, err := probe(ctx, probeQuerier{session: session}, "EXPLAIN PLAN FOR SELECT 1 FROM DUAL", omnidriver.ProbeOptions{Autocommit: true}); err != nil || result == nil {
		t.Fatalf("probe = %v, %v; want an empty result", result, err)
	}

	session = &probeSession{answer: func(string) ([]*omnidriver.Result, error) { return []*omnidriver.Result{{Err: boom}}, nil }}
	if _, err := probe(ctx, probeQuerier{session: session}, "EXPLAIN PLAN FOR SELECT * FROM NO_SUCH_TABLE", omnidriver.ProbeOptions{Autocommit: true}); err != boom {
		t.Fatalf("statement failure = %v, want %v", err, boom)
	}
}
