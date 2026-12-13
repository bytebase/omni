package completion

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

func catchCaretUTF16(t *testing.T, input string) (string, int, int) {
	t.Helper()
	line := 1
	col := 0
	for i, r := range input {
		if r == '|' {
			return input[:i] + input[i+1:], line, col
		}
		if r == '\n' {
			line++
			col = 0
			continue
		}
		if r > 0xFFFF {
			col += 2
		} else {
			col++
		}
	}
	t.Fatalf("missing caret marker in %q", input)
	return "", 0, 0
}

func hasSessionCandidate(cands []analysis.Candidate, text string, typ analysis.CandidateType) bool {
	for _, c := range cands {
		if c.Text == text && c.Type == typ {
			return true
		}
	}
	return false
}

func mssqlTestDatabases() map[string]*metadatapb.DatabaseSchemaMetadata {
	return map[string]*metadatapb.DatabaseSchemaMetadata{
		"Company": {
			Name: "Company",
			Schemas: []*metadatapb.SchemaMetadata{
				{
					Name: "dbo",
					Tables: []*metadatapb.TableMetadata{
						{
							Name: "Employees",
							Columns: []*metadatapb.ColumnMetadata{
								{Name: "Id", Type: "int"},
								{Name: "Name", Type: "varchar"},
							},
						},
						{
							Name: "Address",
							Columns: []*metadatapb.ColumnMetadata{
								{Name: "EmployeeId", Type: "int"},
								{Name: "Street", Type: "varchar"},
							},
						},
						{
							Name: "Order Items",
							Columns: []*metadatapb.ColumnMetadata{
								{Name: "Item ID", Type: "int"},
								{Name: "Select", Type: "varchar"},
								{Name: "@amount", Type: "money"},
							},
						},
						{
							Name: "a]b",
							Columns: []*metadatapb.ColumnMetadata{
								{Name: "Id", Type: "int"},
							},
						},
						{
							Name: `a"b`,
							Columns: []*metadatapb.ColumnMetadata{
								{Name: "Id", Type: "int"},
							},
						},
					},
					Functions: []*metadatapb.FunctionMetadata{
						{Name: "Calc Total"},
					},
					Procedures: []*metadatapb.ProcedureMetadata{
						{Name: "SyncEmployees"},
					},
				},
				{
					Name: "MySchema",
					Tables: []*metadatapb.TableMetadata{
						{
							Name: "SalaryLevel",
							Columns: []*metadatapb.ColumnMetadata{
								{Name: "SalaryUpBound", Type: "int"},
							},
						},
					},
				},
			},
		},
		"School": {
			Name: "School",
			Schemas: []*metadatapb.SchemaMetadata{
				{
					Name: "dbo",
					Tables: []*metadatapb.TableMetadata{
						{
							Name: "Student",
							Columns: []*metadatapb.ColumnMetadata{
								{Name: "Id", Type: "int"},
								{Name: "ParentName", Type: "varchar"},
							},
						},
					},
				},
			},
		},
		"Warehouse": {
			Name: "Warehouse",
			Schemas: []*metadatapb.SchemaMetadata{
				{
					Name: "dbo",
					Tables: []*metadatapb.TableMetadata{
						{
							Name: "Item",
							Columns: []*metadatapb.ColumnMetadata{
								{Name: "Sku", Type: "varchar"},
							},
						},
					},
				},
			},
		},
	}
}

func TestCaretTokenIsQuoted(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "unquoted identifier", input: "SELECT * FROM Emp|", want: false},
		{name: "open bracket identifier", input: "SELECT * FROM [Emp|", want: true},
		{name: "caret inside closed brackets", input: "SELECT * FROM [Emp|]", want: true},
		{name: "caret inside empty brackets", input: "SELECT * FROM [|]", want: true},
		{name: "caret after closed brackets", input: "SELECT * FROM [Emp]|", want: false},
		{name: "escaped closing bracket inside open bracket", input: "SELECT * FROM [a]]b|", want: true},
		{name: "open double quote identifier", input: `SELECT * FROM "Emp|`, want: true},
		{name: "caret inside closed double quotes", input: `SELECT * FROM "Emp|"`, want: true},
		{name: "caret after closed double quotes", input: `SELECT * FROM "Emp"|`, want: false},
		{name: "space before bracketed identifier is not quoted", input: "SELECT * FROM | [Order Items]", want: false},
		{name: "bracket inside string literal", input: "SELECT '[abc', | FROM Employees", want: false},
		{name: "bracket inside block comment", input: "SELECT /* [ */ | FROM Employees", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stmt, line, col := catchCaretUTF16(t, tc.input)
			pos := analysis.CaretOffset(stmt, line, col)
			require.Equal(t, tc.want, CaretTokenIsQuoted(stmt, pos))
		})
	}
}

func TestQuoteIdentifierIfNeeded(t *testing.T) {
	require.Equal(t, "Employees", QuoteIdentifierIfNeeded("Employees", false))
	require.Equal(t, "_temp", QuoteIdentifierIfNeeded("_temp", false))
	require.Equal(t, "#temp", QuoteIdentifierIfNeeded("#temp", false))
	require.Equal(t, "[@amount]", QuoteIdentifierIfNeeded("@amount", false))
	require.Equal(t, "[Order Items]", QuoteIdentifierIfNeeded("Order Items", false))
	require.Equal(t, "[Select]", QuoteIdentifierIfNeeded("Select", false))
	require.Equal(t, "[123col]", QuoteIdentifierIfNeeded("123col", false))
	require.Equal(t, "[a]]b]", QuoteIdentifierIfNeeded("a]b", false))
	require.Equal(t, "[]", QuoteIdentifierIfNeeded("", false))

	require.Equal(t, "Order Items", QuoteIdentifierIfNeeded("Order Items", true))
	require.Equal(t, "a]]b", QuoteIdentifierIfNeeded("a]b", true))
}

func TestCompleteSession_QuotingFunctionsAndPseudoColumn(t *testing.T) {
	dbs := mssqlTestDatabases()
	request := analysis.CompletionRequest{
		DefaultDatabase: "Company",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"Company", "School", "Warehouse"}, nil
			},
			GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
				return &analysis.Database{Name: name, Metadata: dbs[name]}, nil
			},
		},
	}

	// Regular identifiers stay unquoted; identifiers with spaces, brackets, or keywords get bracket-quoted.
	stmt, line, col := catchCaretUTF16(t, "SELECT * FROM |")
	got := Engine.Complete(context.Background(), request, stmt, line, col)
	require.True(t, hasSessionCandidate(got, "Employees", analysis.CandidateTable), "got %v", got)
	require.True(t, hasSessionCandidate(got, "[Order Items]", analysis.CandidateTable), "got %v", got)
	require.True(t, hasSessionCandidate(got, "[a]]b]", analysis.CandidateTable), "got %v", got)
	require.True(t, slices.IsSortedFunc(got, compareSessionCandidates))

	// Inside bracketed or double-quoted identifiers, omit outer delimiters while escaping the active delimiter.
	stmtBrk, lineB, colB := catchCaretUTF16(t, "SELECT * FROM [a|]")
	gotBrk := Engine.Complete(context.Background(), request, stmtBrk, lineB, colB)
	require.True(t, hasSessionCandidate(gotBrk, "a]]b", analysis.CandidateTable), "got %v", gotBrk)
	require.False(t, hasSessionCandidate(gotBrk, "a]b", analysis.CandidateTable), "got %v", gotBrk)

	stmtDQ, lineDQ, colDQ := catchCaretUTF16(t, `SELECT * FROM "a|"`)
	gotDQ := Engine.Complete(context.Background(), request, stmtDQ, lineDQ, colDQ)
	require.True(t, hasSessionCandidate(gotDQ, `a""b`, analysis.CandidateTable), "got %v", gotDQ)
	require.False(t, hasSessionCandidate(gotDQ, `a"b`, analysis.CandidateTable), "got %v", gotDQ)

	// Columns with spaces / reserved keywords / leading '@' are bracket-quoted.
	stmtC, lineC, colC := catchCaretUTF16(t, "SELECT | FROM [Order Items]")
	gotC := Engine.Complete(context.Background(), request, stmtC, lineC, colC)
	require.True(t, hasSessionCandidate(gotC, "[Item ID]", analysis.CandidateColumn), "got %v", gotC)
	require.True(t, hasSessionCandidate(gotC, "[Select]", analysis.CandidateColumn), "got %v", gotC)
	require.True(t, hasSessionCandidate(gotC, "[@amount]", analysis.CandidateColumn), "got %v", gotC)
	require.False(t, hasSessionCandidate(gotC, "@amount", analysis.CandidateColumn), "got %v", gotC)

	// Built-in functions stay unquoted with "()"; non-regular user functions are bracket-quoted before "()".
	stmtF, lineF, colF := catchCaretUTF16(t, "SELECT COU| FROM Employees")
	gotF := Engine.Complete(context.Background(), request, stmtF, lineF, colF)
	require.True(t, hasSessionCandidate(gotF, "COUNT()", analysis.CandidateFunction), "got %v", gotF)

	stmtCoalesce, lineCo, colCo := catchCaretUTF16(t, "SELECT COAL| FROM Employees")
	gotCo := Engine.Complete(context.Background(), request, stmtCoalesce, lineCo, colCo)
	require.True(t, hasSessionCandidate(gotCo, "COALESCE()", analysis.CandidateFunction), "got %v", gotCo)

	// Niladic built-in functions are emitted without parentheses (invalid T-SQL with "()").
	for _, tc := range []struct {
		sql  string
		want string
	}{
		{"SELECT CURRENT_TIMESTAM|", "CURRENT_TIMESTAMP"},
		{"SELECT CURRENT_USE|", "CURRENT_USER"},
		{"SELECT SESSION_USE|", "SESSION_USER"},
		{"SELECT SYSTEM_USE|", "SYSTEM_USER"},
		{"SELECT US|", "USER"},
	} {
		stmtN, lineN, colN := catchCaretUTF16(t, tc.sql)
		gotN := Engine.Complete(context.Background(), request, stmtN, lineN, colN)
		require.True(t, hasSessionCandidate(gotN, tc.want, analysis.CandidateFunction), "%q: missing %s in %v", tc.sql, tc.want, gotN)
		require.False(t, hasSessionCandidate(gotN, tc.want+"()", analysis.CandidateFunction), "%q: unexpected %s() in %v", tc.sql, tc.want, gotN)
	}

	require.Equal(t, "[Calc Total]()", formatSessionCandidateText(analysis.Candidate{Text: "Calc Total", Type: analysis.CandidateFunction}, 0, true))
	require.Equal(t, "[Calc Total]", formatSessionCandidateText(analysis.Candidate{Text: "Calc Total", Type: analysis.CandidateFunction}, 0, false))
	require.Equal(t, "Calc Total", formatSessionCandidateText(analysis.Candidate{Text: "Calc Total", Type: analysis.CandidateFunction}, '[', true))

	// DDL object-reference context omits "()" on function names.
	stmtDropFn, lineDF, colDF := catchCaretUTF16(t, "DROP FUNCTION dbo.|")
	gotDropFn := Engine.Complete(context.Background(), request, stmtDropFn, lineDF, colDF)
	require.True(t, hasSessionCandidate(gotDropFn, "[Calc Total]", analysis.CandidateFunction), "got %v", gotDropFn)
	require.False(t, hasSessionCandidate(gotDropFn, "[Calc Total]()", analysis.CandidateFunction), "got %v", gotDropFn)

	// $action pseudo-column is NOT bracket-quoted.
	stmtA, lineA, colA := catchCaretUTF16(t, "MERGE INTO Employees AS d USING Address AS s ON d.Id = s.EmployeeId WHEN MATCHED THEN UPDATE SET d.Name = s.Street OUTPUT |")
	gotA := Engine.Complete(context.Background(), request, stmtA, lineA, colA)
	require.True(t, hasSessionCandidate(gotA, "$action", analysis.CandidateColumn), "got %v", gotA)
	require.False(t, hasSessionCandidate(gotA, "[$action]", analysis.CandidateColumn), "got %v", gotA)
}

func TestCompleteSession_StatementScopedDatabaseLoading(t *testing.T) {
	dbs := mssqlTestDatabases()
	loads := map[string]int{}
	request := analysis.CompletionRequest{
		DefaultDatabase: "company", // case-folded; canonicalizes to "Company"
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"Company", "School", "Warehouse"}, nil
			},
			GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
				loads[name]++
				return &analysis.Database{Name: name, Metadata: dbs[name]}, nil
			},
		},
	}

	// Default-DB query loads only Company, not School or Warehouse.
	stmt, line, col := catchCaretUTF16(t, "SELECT | FROM Employees")
	got := Engine.Complete(context.Background(), request, stmt, line, col)
	require.True(t, hasSessionCandidate(got, "Id", analysis.CandidateColumn), "got %v", got)
	require.Equal(t, 1, loads["Company"])
	require.Zero(t, loads["School"])
	require.Zero(t, loads["Warehouse"])

	// USE lists all databases without loading School or Warehouse metadata.
	clear(loads)
	stmtUse, lineUse, colUse := catchCaretUTF16(t, "USE |")
	gotUse := Engine.Complete(context.Background(), request, stmtUse, lineUse, colUse)
	require.True(t, hasSessionCandidate(gotUse, "School", analysis.CandidateDatabase), "got %v", gotUse)
	require.True(t, hasSessionCandidate(gotUse, "Warehouse", analysis.CandidateDatabase), "got %v", gotUse)
	require.Zero(t, loads["School"])
	require.Zero(t, loads["Warehouse"])

	// Cross-database reference loads School, still skips Warehouse.
	clear(loads)
	stmtCross, lineCross, colCross := catchCaretUTF16(t, "SELECT School.dbo.Student.|")
	gotCross := Engine.Complete(context.Background(), request, stmtCross, lineCross, colCross)
	require.True(t, hasSessionCandidate(gotCross, "ParentName", analysis.CandidateColumn), "got %v", gotCross)
	require.Equal(t, 1, loads["School"])
	require.Zero(t, loads["Warehouse"])

	// Database referenced only in a preceding statement is isolated away and not loaded.
	clear(loads)
	stmtMulti, lineMulti, colMulti := catchCaretUTF16(t, "SELECT * FROM School.dbo.Student; SELECT | FROM Employees")
	gotMulti := Engine.Complete(context.Background(), request, stmtMulti, lineMulti, colMulti)
	require.True(t, hasSessionCandidate(gotMulti, "Name", analysis.CandidateColumn), "got %v", gotMulti)
	require.Zero(t, loads["School"])
}

func TestCompleteSession_StatementIsolationAndUnsyncedDB(t *testing.T) {
	dbs := mssqlTestDatabases()
	request := analysis.CompletionRequest{
		DefaultDatabase: "Company",
		DefaultSchema:   "MySchema",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
				return &analysis.Database{Name: name, Metadata: dbs[name]}, nil
			},
		},
	}

	// DefaultSchema resolves SalaryLevel unqualified.
	stmtS, lineS, colS := catchCaretUTF16(t, "SELECT | FROM SalaryLevel")
	gotS := Engine.Complete(context.Background(), request, stmtS, lineS, colS)
	require.True(t, hasSessionCandidate(gotS, "SalaryUpBound", analysis.CandidateColumn), "got %v", gotS)

	// Following statement after semicolon does not leak alias scope.
	stmtFollow, lineF, colF := catchCaretUTF16(t, "SELECT a.|; SELECT * FROM dbo.Address AS a")
	gotF := Engine.Complete(context.Background(), request, stmtFollow, lineF, colF)
	require.False(t, hasSessionCandidate(gotF, "Street", analysis.CandidateColumn), "got %v", gotF)

	// GO batch separator isolates statements.
	stmtGo, lineGo, colGo := catchCaretUTF16(t, "SELECT 1\nGO\nSELECT * FROM |")
	gotGo := Engine.Complete(context.Background(), request, stmtGo, lineGo, colGo)
	require.True(t, hasSessionCandidate(gotGo, "SalaryLevel", analysis.CandidateTable), "got %v", gotGo)

	// Unsynced database returns no schema/table/column candidates.
	unsyncedRequest := analysis.CompletionRequest{
		DefaultDatabase: "Company",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"Company"}, nil
			},
			GetDatabase: func(context.Context, string) (*analysis.Database, error) {
				return nil, nil
			},
		},
	}
	for _, input := range []string{"SELECT * FROM |", "SELECT |"} {
		stmtU, lineU, colU := catchCaretUTF16(t, input)
		for _, c := range Engine.Complete(context.Background(), unsyncedRequest, stmtU, lineU, colU) {
			require.NotContains(t, []analysis.CandidateType{analysis.CandidateSchema, analysis.CandidateTable, analysis.CandidateColumn}, c.Type, input)
		}
	}
}
