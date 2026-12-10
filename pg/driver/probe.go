package driver

import (
	"context"
	"errors"
	"fmt"

	"github.com/bytebase/omni/driver"
)

// sessionOpener is the part of a Driver that probe uses.
type sessionOpener interface {
	Session(ctx context.Context) (driver.Session, error)
}

// Probe implements driver.Prober. Without opts.Autocommit the pre-executions
// and the statement run between BEGIN and ROLLBACK, and in tenant mode they run
// as the database's owner, the role the statement would run as. A
// pre-execution that fails stops the probe. The result is the statement's
// first, and a statement that returned none fails the probe.
func (d *Driver) Probe(ctx context.Context, statement string, opts driver.ProbeOptions) (*driver.Result, error) {
	return probe(ctx, d, d.tenantMode, statement, opts)
}

func probe(ctx context.Context, querier sessionOpener, tenantMode bool, statement string, opts driver.ProbeOptions) (*driver.Result, error) {
	if opts.Autocommit && len(opts.PreExecutions) > 0 {
		return nil, errors.New("a probe with pre-executions cannot run outside a transaction")
	}
	session, err := querier.Session(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = session.Close() }()
	if !opts.Autocommit {
		var preExecutions []string
		if tenantMode {
			ownerRole, err := OwnerRoleStatement(ctx, session)
			if err != nil {
				return nil, err
			}
			preExecutions = append(preExecutions, ownerRole)
		}
		preExecutions = append(preExecutions, opts.PreExecutions...)
		if err := runProbeStep(ctx, session, "BEGIN;"); err != nil {
			return nil, fmt.Errorf("failed to start the probe transaction: %w", err)
		}
		defer func() { _, _ = session.Query(ctx, "ROLLBACK;", driver.QueryOptions{}) }()
		for _, preExecution := range preExecutions {
			if err := runProbeStep(ctx, session, preExecution); err != nil {
				return nil, fmt.Errorf("failed to execute pre-execution: %s: %w", preExecution, err)
			}
		}
	}
	results, err := session.Query(ctx, statement, driver.QueryOptions{})
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, errors.New("the probe returned no result")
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
