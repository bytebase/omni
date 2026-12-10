package driver

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bytebase/omni/driver"
)

// sessionOpener is the part of a Driver that probe uses.
type sessionOpener interface {
	Session(ctx context.Context) (driver.Session, error)
}

// Probe implements driver.Prober. Without opts.Autocommit the pre-executions
// and the statement run between START TRANSACTION and ROLLBACK, and the
// rollback runs even when ctx is canceled, for at most five seconds, so the
// connection leaves the transaction. opts.Autocommit runs the statement alone,
// for a statement OceanBase refuses inside a transaction. An empty
// pre-execution is skipped and one that fails stops the probe. The result is
// the statement's first; a statement that returned none gives an empty Result.
func (d *Driver) Probe(ctx context.Context, statement string, opts driver.ProbeOptions) (*driver.Result, error) {
	return probe(ctx, d, statement, opts)
}

func probe(ctx context.Context, querier sessionOpener, statement string, opts driver.ProbeOptions) (*driver.Result, error) {
	if opts.Autocommit && len(opts.PreExecutions) > 0 {
		return nil, errors.New("a probe with pre-executions cannot run outside a transaction")
	}
	session, err := querier.Session(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = session.Close() }()
	if !opts.Autocommit {
		if err := runProbeStep(ctx, session, "START TRANSACTION"); err != nil {
			return nil, fmt.Errorf("failed to start the probe transaction: %w", err)
		}
		defer func() {
			rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_, _ = session.Query(rollbackCtx, "ROLLBACK", driver.QueryOptions{})
		}()
	}
	for _, preExecution := range opts.PreExecutions {
		if preExecution == "" {
			continue
		}
		if err := runProbeStep(ctx, session, preExecution); err != nil {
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
	if results[0].Err != nil {
		return nil, results[0].Err
	}
	return results[0], nil
}

// runProbeStep runs one statement before the probed one and fails on its
// error.
func runProbeStep(ctx context.Context, session driver.Session, statement string) error {
	results, err := session.Query(ctx, statement, driver.QueryOptions{})
	if err != nil {
		return err
	}
	for _, result := range results {
		if result.Err != nil {
			return result.Err
		}
	}
	return nil
}
