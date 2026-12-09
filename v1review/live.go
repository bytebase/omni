package v1review

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/v1review/code"
)

// Live is what a LiveRule reads beyond its Input: the review's live
// connection and the settings that decide what the rule reads through it.
type Live struct {
	// Prober runs the rule's probes, nil when the review has no live
	// connection.
	Prober driver.Prober
	// RowEstimator and ColumnExtra are the connection's capabilities, nil
	// for one it lacks.
	RowEstimator driver.RowEstimator
	ColumnExtra  driver.ColumnExtraLookup
	// MaxProbes is how many statements a rule probes at most.
	MaxProbes int
	// EnableGhost reports that the change runs as an online migration, which
	// keeps its temporary data in GhostDatabase. DatabaseExists reports
	// whether the instance has a database; nil reports none.
	EnableGhost    bool
	GhostDatabase  string
	DatabaseExists func(ctx context.Context, name string) bool
	// TenantMode makes STATEMENT_OBJECT_OWNER_CHECK compare owners with the
	// synced database owner instead of the session's role.
	TenantMode bool
}

// LiveRule is a Rule that reads the database through live.
type LiveRule[N any] func(ctx context.Context, in *Input[N], live *Live) ([]Advice, error)

// UnsupportedError is a LiveRule's error when live lacks what the rule
// needs: a review that skips a rule must not look like one that passed it.
type UnsupportedError struct {
	// Need is what the rule needed, as a verb phrase: "probe the database".
	Need string
}

func (e *UnsupportedError) Error() string {
	return fmt.Sprintf("the live connection cannot %s, so this rule did not run", e.Need)
}

// RequireProber returns l.Prober, or an UnsupportedError when it is nil.
func (l *Live) RequireProber() (driver.Prober, error) {
	if l.Prober == nil {
		return nil, &UnsupportedError{Need: "probe the database"}
	}
	return l.Prober, nil
}

// RequireColumnExtra returns l.ColumnExtra, or an UnsupportedError when it is nil.
func (l *Live) RequireColumnExtra() (driver.ColumnExtraLookup, error) {
	if l.ColumnExtra == nil {
		return nil, &UnsupportedError{Need: "read a column's catalogue extra"}
	}
	return l.ColumnExtra, nil
}

// estimate returns the connection's estimate of the rows statement modifies:
// Rows, or CountError when the estimate failed.
func (l *Live) estimate(ctx context.Context, statement string) (Probe, error) {
	if l.Prober == nil {
		return Probe{}, &UnsupportedError{Need: "probe the database"}
	}
	if l.RowEstimator == nil {
		return Probe{}, &UnsupportedError{Need: "estimate affected rows"}
	}
	rows, err := l.RowEstimator.CountAffectedRows(ctx, statement)
	if err != nil {
		return Probe{CountError: err.Error()}, nil
	}
	return Probe{Rows: rows}, nil
}

// ExplainProbe runs query through prober: an empty Probe when it ran, else
// Probe{Error}.
func ExplainProbe(ctx context.Context, prober driver.Prober, opts driver.ProbeOptions, query string) Probe {
	if _, err := prober.Probe(ctx, query, opts); err != nil {
		return Probe{Error: err.Error()}
	}
	return Probe{}
}

// PlanRows runs query, an EXPLAIN that returns a JSON plan, after
// preExecutions and reads the plan's row estimate with parsePlan: Rows,
// Error when the query failed, or CountError when the plan was unreadable.
func PlanRows(ctx context.Context, live *Live, preExecutions []string, query string, parsePlan func(string) (int64, error)) (Probe, error) {
	prober, err := live.RequireProber()
	if err != nil {
		return Probe{}, err
	}
	res, err := prober.Probe(ctx, query, driver.ProbeOptions{PreExecutions: preExecutions})
	if err != nil {
		return Probe{Error: err.Error()}, nil
	}
	plan, err := probePlan(res)
	if err != nil {
		return Probe{CountError: err.Error()}, nil
	}
	rows, err := parsePlan(plan)
	if err != nil {
		return Probe{CountError: err.Error()}, nil
	}
	return Probe{Rows: rows}, nil
}

// probePlan reads result as one JSON plan: every text cell of every row, in
// order, for an engine that splits its plan across rows.
func probePlan(result *driver.Result) (string, error) {
	var plan strings.Builder
	cells := 0
	if result != nil {
		for _, row := range result.Rows {
			for _, cell := range row {
				switch cell.Kind {
				case driver.String:
					plan.WriteString(cell.String)
				case driver.Bytes:
					plan.Write(cell.Bytes)
				default:
					continue
				}
				cells++
			}
		}
	}
	if cells == 0 {
		return "", errors.New("the probe result has no cell to read as a plan")
	}
	return plan.String(), nil
}

// ContainsDDL reports whether classifier names a statement other than an
// INSERT, UPDATE, DELETE or MERGE.
func ContainsDDL[N any](classifier analysis.StatementClassifier, stmts []Statement[N]) bool {
	for _, stmt := range stmts {
		for _, t := range classifier.StatementTypes(analysis.ParsedStatement{Statement: analysis.Statement{Text: stmt.Text}, Node: stmt.Node}) {
			switch t {
			case analysis.StatementTypeUnspecified, analysis.Insert, analysis.Update, analysis.Delete, analysis.Merge:
			default:
				return true
			}
		}
	}
	return false
}

// explainBudget caps the statements a row limit rule probes and counts the
// ones it leaves unchecked.
type explainBudget struct {
	max, used, skipped int
	firstSkipped       *Position
}

func (b *explainBudget) spend(pos *Position) bool {
	if b.used < b.max {
		b.used++
		return true
	}
	if b.skipped == 0 {
		b.firstSkipped = pos
	}
	b.skipped++
	return false
}

// PreExecFunc visits the statements in want, each with the statements to run
// before it on the probe's session.
type PreExecFunc[N any] func(stmts []Statement[N], nodes []N, want []int, visit func(i int, settings []string))

func runProbes[N any](in *Input[N], want []int, preExec PreExecFunc[N], stop func() bool, visit func(int, []string)) {
	if preExec != nil {
		preExec(in.Statements, in.Nodes, want, visit)
		return
	}
	for _, i := range want {
		visit(i, nil)
		if stop() {
			break
		}
	}
}

func dryRunText(text string) string {
	return TrimmedText(text) + ";"
}

// RowLimitConfig configures STATEMENT_INSERT_ROW_LIMIT or
// STATEMENT_AFFECTED_ROW_LIMIT.
type RowLimitConfig[N any] struct {
	// Probes and Judge are the engine's rule: which statements to estimate,
	// and the findings from their estimates.
	Probes func([]N) []int
	Judge  func([]N, map[int]Probe, int) []Finding
	// ExceededCode is the code of the advice; ExceededVerb and
	// ExceededPrefix word its RowLimitExceeded content.
	ExceededCode   code.Code
	ExceededVerb   string
	ExceededPrefix string
	// PositiveOnly skips the rule for a limit that is not positive.
	PositiveOnly bool
	// TrimEstimate estimates the statement's trimmed text with one ";"
	// rather than its text.
	TrimEstimate bool
	// StatementText is the statement as the advice quotes it; nil is its
	// trimmed text with one ";".
	StatementText func(Statement[N], N) string
	// Estimate reads a statement's rows; nil is live's row estimator.
	Estimate func(ctx context.Context, live *Live, stmt Statement[N], node N, settings []string) (Probe, error)
	// BudgetPos is where the warning for statements left unestimated points;
	// nil is Pos of a finding with no range.
	BudgetPos func(Statement[N], N) *Position
	// Pos places the advice; nil is the engine's default.
	Pos PosFunc[N]
	// PreExecutions, when set, chooses the order and session settings of
	// the probes.
	PreExecutions PreExecFunc[N]
}

// RowLimit builds a row limit rule: it estimates the statements the rule
// asks for, at most live.MaxProbes of them, and warns once about the rest.
func (e *Engine[N]) RowLimit(cfg RowLimitConfig[N]) LiveRule[N] {
	pos := cfg.Pos
	if pos == nil {
		pos = e.defaultPos
	}
	stmtText := cfg.StatementText
	if stmtText == nil {
		stmtText = func(stmt Statement[N], _ N) string { return dryRunText(stmt.Text) }
	}
	budgetPos := cfg.BudgetPos
	if budgetPos == nil {
		budgetPos = func(stmt Statement[N], _ N) *Position { return pos(stmt, Finding{}) }
	}
	estimate := cfg.Estimate
	if estimate == nil {
		estimate = func(ctx context.Context, live *Live, stmt Statement[N], _ N, _ []string) (Probe, error) {
			text := stmt.Text
			if cfg.TrimEstimate {
				text = dryRunText(text)
			}
			return live.estimate(ctx, text)
		}
	}
	suffix := ""
	if cfg.ExceededCode == code.StatementAffectedRowExceedsLimit {
		suffix = " (estimated)"
	}
	return func(ctx context.Context, in *Input[N], live *Live) ([]Advice, error) {
		maxRow, err := requireNumber(in, "number_payload is required for this rule")
		if err != nil {
			return nil, err
		}
		if cfg.PositiveOnly && maxRow <= 0 {
			return nil, nil
		}
		stmts, nodes := in.Statements, in.Nodes
		budget := explainBudget{max: live.MaxProbes}
		probes := make(map[int]Probe)
		var probeErr error
		runProbes(in, cfg.Probes(nodes), cfg.PreExecutions,
			func() bool { return probeErr != nil },
			func(i int, settings []string) {
				if probeErr != nil || !budget.spend(budgetPos(stmts[i], nodes[i])) {
					return
				}
				probe, err := estimate(ctx, live, stmts[i], nodes[i], settings)
				if err != nil {
					probeErr = err
					return
				}
				probes[i] = probe
			},
		)
		if probeErr != nil {
			return nil, probeErr
		}

		var advices []Advice
		for _, f := range cfg.Judge(nodes, probes, maxRow) {
			stmt := stmts[f.Statement]
			text := stmtText(stmt, nodes[f.Statement])
			adviceCode, content := cfg.ExceededCode, ""
			switch f.Code {
			case DryRunFailed:
				content = fmt.Sprintf("\"%s\" dry runs failed: %s", text, f.Value)
			case RowCountFailed:
				adviceCode, content = code.Internal, fmt.Sprintf("failed to get row count for \"%s\": %s", text, f.Value)
			case RowLimitExceeded:
				content = fmt.Sprintf("%s\"%s\" %s %s rows%s. The count exceeds %d.", cfg.ExceededPrefix, text, cfg.ExceededVerb, f.Value, suffix, maxRow)
			default:
				continue
			}
			advices = append(advices, Advice{Code: adviceCode, Content: content, Start: pos(stmt, f)})
		}
		if budget.skipped > 0 {
			advices = append(advices, Advice{
				Code:    cfg.ExceededCode,
				Content: fmt.Sprintf("Only the first %d statements were estimated; %d more were not checked against the row limit.", budget.max, budget.skipped),
				Start:   budget.firstSkipped,
				Warning: true,
			})
		}
		return advices, nil
	}
}

// DMLDryRunConfig configures STATEMENT_DML_DRY_RUN.
type DMLDryRunConfig[N any] struct {
	// Probes and Judge are the engine's rule: which statements to dry-run,
	// and the findings from their dry runs.
	Probes func([]N) []int
	Judge  func([]N, map[int]Probe) []Finding
	// Classifier names the script's statements; a script holding one that
	// is not DML is not dry-run, as its DML often reads what its DDL creates.
	Classifier analysis.StatementClassifier
	// StatementText is the statement as it is explained and quoted; nil is
	// its trimmed text with one ";".
	StatementText func(Statement[N]) string
	// Probe dry-runs a statement; nil is EXPLAIN of StatementText.
	Probe func(ctx context.Context, prober driver.Prober, stmt Statement[N], settings []string) Probe
	// FormatContent words a finding; nil quotes StatementText.
	FormatContent func(Statement[N], Finding) string
	// Pos places the advice; nil is the engine's default.
	Pos PosFunc[N]
	// PreExecutions, when set, chooses the order and session settings of
	// the probes.
	PreExecutions PreExecFunc[N]
}

// DMLDryRun builds STATEMENT_DML_DRY_RUN: it dry-runs the statements the rule
// asks for, at most live.MaxProbes of them.
func (e *Engine[N]) DMLDryRun(cfg DMLDryRunConfig[N]) LiveRule[N] {
	pos := cfg.Pos
	if pos == nil {
		pos = e.defaultPos
	}
	stmtText := cfg.StatementText
	if stmtText == nil {
		stmtText = func(stmt Statement[N]) string { return dryRunText(stmt.Text) }
	}
	probeFn := cfg.Probe
	if probeFn == nil {
		probeFn = func(ctx context.Context, prober driver.Prober, stmt Statement[N], settings []string) Probe {
			return ExplainProbe(ctx, prober, driver.ProbeOptions{PreExecutions: settings}, "EXPLAIN "+stmtText(stmt))
		}
	}
	formatContent := cfg.FormatContent
	if formatContent == nil {
		formatContent = func(stmt Statement[N], f Finding) string {
			return fmt.Sprintf("\"%s\" dry runs failed: %s", stmtText(stmt), f.Value)
		}
	}
	return func(ctx context.Context, in *Input[N], live *Live) ([]Advice, error) {
		if ContainsDDL(cfg.Classifier, in.Statements) {
			return nil, nil
		}
		prober, err := live.RequireProber()
		if err != nil {
			return nil, err
		}
		probes := make(map[int]Probe)
		explained := 0
		runProbes(in, cfg.Probes(in.Nodes), cfg.PreExecutions,
			func() bool { return explained >= live.MaxProbes },
			func(i int, settings []string) {
				if explained >= live.MaxProbes {
					return
				}
				explained++
				probes[i] = probeFn(ctx, prober, in.Statements[i], settings)
			},
		)
		var advices []Advice
		for _, f := range cfg.Judge(in.Nodes, probes) {
			stmt := in.Statements[f.Statement]
			advices = append(advices, Advice{Code: code.StatementDMLDryRunFailed, Content: formatContent(stmt, f), Start: pos(stmt, f)})
		}
		return advices, nil
	}
}

// MySQLLiveRules are a MySQL-family engine's live rule functions; a nil
// function is a rule the engine does not have.
type MySQLLiveRules[N any] struct {
	// Classifier names statements for STATEMENT_DML_DRY_RUN.
	Classifier             analysis.StatementClassifier
	OnlineMigration        func([]N, Schema, string, int64) []Finding
	InsertRowLimitProbes   func([]N) []int
	InsertRowLimit         func([]N, map[int]Probe, int) []Finding
	AffectedRowLimitProbes func([]N) []int
	AffectedRowLimit       func([]N, map[int]Probe, int) []Finding
	DMLDryRunProbes        func([]N) []int
	DMLDryRun              func([]N, map[int]Probe) []Finding
}

// AddMySQLLive adds every non-nil rule of rules to e's live rules.
func (e *Engine[N]) AddMySQLLive(rules MySQLLiveRules[N]) {
	if rules.OnlineMigration != nil {
		e.liveRules["ADVICE_ONLINE_MIGRATION"] = e.onlineMigration(rules.OnlineMigration)
	}
	if rules.InsertRowLimit != nil {
		e.liveRules["STATEMENT_INSERT_ROW_LIMIT"] = e.RowLimit(RowLimitConfig[N]{
			Probes:       rules.InsertRowLimitProbes,
			Judge:        rules.InsertRowLimit,
			ExceededCode: code.InsertTooManyRows,
			ExceededVerb: "inserts",
			TrimEstimate: true,
		})
	}
	if rules.AffectedRowLimit != nil {
		e.liveRules["STATEMENT_AFFECTED_ROW_LIMIT"] = e.RowLimit(RowLimitConfig[N]{
			Probes:       rules.AffectedRowLimitProbes,
			Judge:        rules.AffectedRowLimit,
			ExceededCode: code.StatementAffectedRowExceedsLimit,
			ExceededVerb: "affected",
		})
	}
	if rules.DMLDryRun != nil {
		e.liveRules["STATEMENT_DML_DRY_RUN"] = e.DMLDryRun(DMLDryRunConfig[N]{
			Probes:     rules.DMLDryRunProbes,
			Judge:      rules.DMLDryRun,
			Classifier: rules.Classifier,
		})
	}
}

// onlineMigration builds ADVICE_ONLINE_MIGRATION: it advises an online
// migration for each statement fn finds, and with live.EnableGhost checks
// that the migration has its database and is needed at all.
func (e *Engine[N]) onlineMigration(fn func([]N, Schema, string, int64) []Finding) LiveRule[N] {
	return func(ctx context.Context, in *Input[N], live *Live) ([]Advice, error) {
		n, err := requireNumber(in, "number_payload is required for this rule")
		if err != nil {
			return nil, err
		}
		minRows := int64(n)
		if live.EnableGhost && (live.DatabaseExists == nil || !live.DatabaseExists(ctx, live.GhostDatabase)) {
			return []Advice{{Code: code.DatabaseNotExists, Content: fmt.Sprintf("Needs database %q to save temporary data for online migration but it does not exist", live.GhostDatabase)}}, nil
		}
		var advices []Advice
		for _, f := range fn(in.Nodes, in.DB(), in.CurrentDatabase, minRows) {
			stmt := in.Statements[f.Statement]
			advices = append(advices, Advice{
				Code:    code.AdviseOnlineMigrationForStatement,
				Content: fmt.Sprintf("Estimated table row count of %q is %s exceeding the set value %d. Consider using online migration for this statement", f.Table, f.Value, minRows),
				Start:   e.PosFinding(stmt, f),
				End:     e.PosContentEnd(stmt, f),
			})
		}
		switch {
		case len(advices) > 1 || (len(advices) == 1 && len(in.Statements) > 1):
			return advices, nil
		case len(advices) == 1 && len(in.Statements) == 1:
			if live.EnableGhost {
				return nil, nil
			}
			advices[0].Code = code.AdviseOnlineMigration
			return advices, nil
		case len(advices) == 0 && live.EnableGhost:
			return []Advice{{Code: code.AdviseNoOnlineMigration, Content: "Advise to disable online migration because found no statements that need online migration"}}, nil
		}
		return nil, nil
	}
}
