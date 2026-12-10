package driver

import (
	"context"
	"fmt"

	"github.com/bytebase/omni/driver"
)

// sessionOpener is the part of a Driver that probe uses.
type sessionOpener interface {
	Session(ctx context.Context) (driver.Session, error)
}

// Probe implements driver.Prober. Without opts.Autocommit the pre-executions
// and the statement run between START TRANSACTION and ROLLBACK; with it they
// run as written, since an EXPLAIN answers the same either way. An empty
// pre-execution is skipped, one whose statement fails does not stop the probe,
// and the result is the statement's last; a statement that returned none gives
// an empty Result.
func (d *Driver) Probe(ctx context.Context, statement string, opts driver.ProbeOptions) (*driver.Result, error) {
	return probe(ctx, d, statement, opts)
}

func probe(ctx context.Context, querier sessionOpener, statement string, opts driver.ProbeOptions) (*driver.Result, error) {
	session, err := querier.Session(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = session.Close() }()
	if !opts.Autocommit {
		if _, err := session.Query(ctx, "START TRANSACTION", driver.QueryOptions{}); err != nil {
			return nil, fmt.Errorf("failed to start the probe transaction: %w", err)
		}
		defer func() { _, _ = session.Query(ctx, "ROLLBACK", driver.QueryOptions{}) }()
	}
	for _, preExecution := range opts.PreExecutions {
		if preExecution == "" {
			continue
		}
		if _, err := session.Query(ctx, preExecution, driver.QueryOptions{}); err != nil {
			return nil, fmt.Errorf("failed to execute pre-execution: %s: %w", preExecution, err)
		}
	}
	results, err := session.Query(ctx, statement, driver.QueryOptions{})
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return &driver.Result{}, nil
	}
	result := results[len(results)-1]
	if result.Err != nil {
		return nil, result.Err
	}
	return result, nil
}
