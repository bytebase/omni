package v1reviewtest

import (
	"context"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/v1review"
)

// ProbeCall records how a rule asked the connection to probe.
type ProbeCall struct {
	PreExecutions []string
	Autocommit    bool
	Statement     string
}

// Prober is a driver.Prober, RowEstimator and ColumnExtraLookup for tests. It
// records what a live rule asks for and answers from the fields a test sets.
type Prober struct {
	Probes    []ProbeCall
	Estimates []string
	Lookups   []v1review.ColumnRef

	// ProbeFunc, when set, answers each probe instead of ProbeErr and Result.
	ProbeFunc func(opts driver.ProbeOptions, statement string) (*driver.Result, error)
	// ProbeErr makes every probe fail, as a refused statement does.
	ProbeErr error
	// Result is what a probe answers; nil is no rows.
	Result *driver.Result
	// Rows is the row count an estimate answers.
	Rows int64
	// EstimateErr makes every estimate fail.
	EstimateErr error
	// Extras is what a catalogue lookup answers.
	Extras map[v1review.ColumnRef]string
	// LookupErr makes every catalogue lookup fail.
	LookupErr error
}

// Live returns a live connection with every capability that probes through p.
func (p *Prober) Live() *v1review.Live {
	return &v1review.Live{Prober: p, RowEstimator: p, ColumnExtra: p, MaxProbes: maxProbes}
}

// Probe records the probe and answers it.
func (p *Prober) Probe(_ context.Context, statement string, opts driver.ProbeOptions) (*driver.Result, error) {
	p.Probes = append(p.Probes, ProbeCall{PreExecutions: opts.PreExecutions, Autocommit: opts.Autocommit, Statement: statement})
	if p.ProbeFunc != nil {
		return p.ProbeFunc(opts, statement)
	}
	if p.ProbeErr != nil {
		return nil, p.ProbeErr
	}
	if p.Result == nil {
		return &driver.Result{}, nil
	}
	return p.Result, nil
}

// CountAffectedRows records the statement and answers Rows.
func (p *Prober) CountAffectedRows(_ context.Context, statement string) (int64, error) {
	p.Estimates = append(p.Estimates, statement)
	return p.Rows, p.EstimateErr
}

// ColumnExtra records the lookup and answers Extras.
func (p *Prober) ColumnExtra(_ context.Context, database, table, column string) (string, error) {
	ref := v1review.ColumnRef{Database: database, Table: table, Column: column}
	p.Lookups = append(p.Lookups, ref)
	return p.Extras[ref], p.LookupErr
}

// TextRows is a probe's answer of one text cell per row, as a plan comes
// back.
func TextRows(cells ...string) *driver.Result {
	result := &driver.Result{}
	for _, cell := range cells {
		result.Rows = append(result.Rows, []driver.Value{{Kind: driver.String, String: cell}})
	}
	return result
}
