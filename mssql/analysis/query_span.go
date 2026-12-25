package analysis

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mssql/ast"
)

// ResolveOptions configures ResolveQuerySpan.
type ResolveOptions struct {
	// DefaultDatabase qualifies table names that name no database.
	DefaultDatabase string
	// DefaultSchema qualifies table names that name no schema; empty means
	// dbo.
	DefaultSchema string
	// IgnoreCaseSensitive matches identifiers case-insensitively.
	IgnoreCaseSensitive bool
	// CaseSensitiveNames matches the names in a database (schemas, tables,
	// columns) as written even under IgnoreCaseSensitive, which then folds only
	// the names the server's collation compares (databases, temp tables, table
	// variables): the default database's catalog collation is case-sensitive.
	CaseSensitiveNames bool
	// ServerCaseSensitive matches the names the server's collation compares
	// (databases, temp tables, table variables) as written even under
	// IgnoreCaseSensitive: the server's collation is case-sensitive.
	ServerCaseSensitive bool
	Catalog             Catalog
	// TempTables holds the temp tables and table variables the batch has
	// declared so far. ResolveQuerySpan reads it and adds the ones the
	// statement declares: DECLARE @t TABLE, CREATE TABLE #t and SELECT ...
	// INTO #t. A nil map turns the tracking off.
	TempTables map[string]*tempTable
	// PlanOutput holds the plan options the batch has turned on, keyed by
	// option name, such as "SHOWPLAN_XML" or "STATISTICS XML". ResolveQuerySpan
	// records the options a SET turns on or off and marks the span from them.
	// A nil map turns the marking off.
	PlanOutput map[string]bool
}

// ResolveQuerySpan returns the column lineage of one T-SQL statement,
// resolving the tables and views it names through opts.Catalog.
//
// A parse error is the parser's error, unwrapped. A statement that reads user
// and system tables together returns errMixUserSystemTables. A table missing
// from the catalog is not an error: the span carries it in NotFoundError. A
// column the query's tables do not have is an error, as it is to SQL Server, so
// a caller refuses the statement before running it. A table source or
// expression whose lineage is not modeled returns a *TypeNotSupportedError,
// possibly wrapped. Statements that are not queries return their QueryType and
// the tables they access, with no Results.
func ResolveQuerySpan(statement string, opts ResolveOptions) (*analysis.ResolvedSpan, error) {
	span, _, _, err := resolveQuerySpan(statement, opts)
	return span, err
}

// resolveQuerySpan is ResolveQuerySpan, also returning the database a USE
// statement switches the session to, and an *untracedError when the statement
// reads a value whose columns this package cannot trace. Such a statement is
// legal and its rows are right; a masking caller must withhold them, because it
// cannot tell which column a policy applies to.
func resolveQuerySpan(statement string, opts ResolveOptions) (span *analysis.ResolvedSpan, use string, untraced *untracedError, err error) {
	q := opts.extractor()
	span, untraced, err = q.getQuerySpan(statement)
	if err != nil {
		return nil, "", nil, err
	}
	if opts.PlanOutput != nil {
		markPlanOutput(&span.Type, &span.ExplainAnalyze, q.setOption, opts.PlanOutput)
	}
	return span, q.use, untraced, nil
}

func (opts ResolveOptions) extractor() *querySpanExtractor {
	return newQuerySpanExtractor(opts.DefaultDatabase, opts.DefaultSchema, opts.Catalog, opts.TempTables, opts.IgnoreCaseSensitive && !opts.CaseSensitiveNames, caseRules{
		ignoreDatabaseCase: opts.IgnoreCaseSensitive,
		ignoreServerCase:   opts.IgnoreCaseSensitive && !opts.ServerCaseSensitive,
	})
}

var (
	// showplanOptions plan a statement instead of running it.
	showplanOptions = []string{"SHOWPLAN_ALL", "SHOWPLAN_TEXT", "SHOWPLAN_XML"}
	// statisticsOptions run a statement and return its plan as well.
	statisticsOptions = []string{"STATISTICS XML", "STATISTICS PROFILE"}
)

// markPlanOutput records what a SET statement turns on or off in output and
// marks the statements a plan comes back for, since reading a plan needs
// Bytebase's explain permission. While a SHOWPLAN option is on a read is an
// Explain; while a STATISTICS option is on a statement is marked
// ExplainAnalyze. A SET that names one of these options is marked the same
// way, and any other SET follows the batch's options like every other
// statement.
func markPlanOutput(queryType *analysis.QueryType, explainAnalyze *bool, set *ast.SetOptionStmt, output map[string]bool) {
	if set != nil {
		// Anything but OFF counts as on, so an unexpected form costs a check
		// rather than skipping one.
		on := true
		if value, ok := set.Value.(*ast.ColumnRef); ok && strings.EqualFold(value.Column, "OFF") {
			on = false
		}
		for _, option := range set.Options {
			name := strings.ToUpper(option)
			switch {
			case slices.Contains(showplanOptions, name):
				output[name] = on
				*queryType = analysis.Explain
			case slices.Contains(statisticsOptions, name):
				output[name] = on
				*explainAnalyze = true
			default:
			}
		}
	}
	isOn := func(name string) bool { return output[name] }
	if slices.ContainsFunc(showplanOptions, isOn) && *queryType == analysis.Select {
		*queryType = analysis.Explain
	}
	if slices.ContainsFunc(statisticsOptions, isOn) {
		*explainAnalyze = true
	}
}
