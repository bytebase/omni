package driver

import (
	"context"
	"errors"

	omnidriver "github.com/bytebase/omni/driver"
)

// sessionOpener is the part of a Driver that probe uses.
type sessionOpener interface {
	Session(ctx context.Context) (omnidriver.Session, error)
}

// Probe implements omnidriver.Prober for a statement run alone with
// opts.Autocommit, and refuses any other probe: BEGIN opens a PL/SQL block, so
// EXPLAIN PLAN FOR cannot be wrapped in a transaction, and the session has no
// other transaction control to roll a probe back with. The result is the
// statement's first; a statement that returned none gives an empty Result.
func (d *Driver) Probe(ctx context.Context, statement string, opts omnidriver.ProbeOptions) (*omnidriver.Result, error) {
	return probe(ctx, d, statement, opts)
}

func probe(ctx context.Context, querier sessionOpener, statement string, opts omnidriver.ProbeOptions) (*omnidriver.Result, error) {
	if !opts.Autocommit || len(opts.PreExecutions) > 0 {
		return nil, errors.New("an autocommit-only probe runs alone without pre-executions")
	}
	session, err := querier.Session(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = session.Close() }()
	results, err := session.Query(ctx, statement, omnidriver.QueryOptions{})
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return &omnidriver.Result{}, nil
	}
	if results[0].Err != nil {
		return nil, results[0].Err
	}
	return results[0], nil
}
