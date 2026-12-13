package completion

import (
	"context"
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

func trinoTestCatalogs() map[string]*metadatapb.DatabaseSchemaMetadata {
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
					Name: "sch",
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
					Name: "wh",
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

func TestCatalogNeeded(t *testing.T) {
	require.False(t, CatalogNeeded("", "company", "select * from school.sch.student"))
	require.True(t, CatalogNeeded("company", "company", "select * from "))
	require.True(t, CatalogNeeded("school", "company", "select * from school."))
	require.False(t, CatalogNeeded("warehouse", "company", "select * from school."))
	// Catalog names with embedded double quotes are always loaded.
	require.True(t, CatalogNeeded(`weird"cat`, "company", "select * from "))
}

func TestCompleteSession_ThreeLevelResolutionAndLazyCatalogLoad(t *testing.T) {
	catalogs := trinoTestCatalogs()
	loads := map[string]int{}
	request := analysis.CompletionRequest{
		DefaultDatabase: "Company",
		DefaultSchema:   "dbo",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"Company", "School", "Warehouse"}, nil
			},
			GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
				loads[name]++
				return &analysis.Database{Name: name, Metadata: catalogs[name]}, nil
			},
		},
	}

	// FROM lists all catalogs, current-catalog schemas, and current-schema tables,
	// while loading full metadata only for DefaultDatabase.
	stmt, line, col := catchCaretUTF16(t, "SELECT * FROM |")
	got := Engine.Complete(context.Background(), request, stmt, line, col)
	require.True(t, hasSessionCandidate(got, "company", analysis.CandidateCatalog), "got %v", got)
	require.True(t, hasSessionCandidate(got, "school", analysis.CandidateCatalog), "got %v", got)
	require.True(t, hasSessionCandidate(got, "warehouse", analysis.CandidateCatalog), "got %v", got)
	require.True(t, hasSessionCandidate(got, "dbo", analysis.CandidateSchema), "got %v", got)
	require.True(t, hasSessionCandidate(got, "myschema", analysis.CandidateSchema), "got %v", got)
	require.True(t, hasSessionCandidate(got, "employees", analysis.CandidateTable), "got %v", got)
	require.Equal(t, 1, loads["Company"])
	require.Zero(t, loads["School"])
	require.Zero(t, loads["Warehouse"])

	// Naming School in the statement loads School and offers its schemas, still not Warehouse.
	clear(loads)
	stmtSchool, lineS, colS := catchCaretUTF16(t, "SELECT * FROM School.|")
	gotSchool := Engine.Complete(context.Background(), request, stmtSchool, lineS, colS)
	require.True(t, hasSessionCandidate(gotSchool, "sch", analysis.CandidateSchema), "got %v", gotSchool)
	require.Equal(t, 1, loads["School"])
	require.Zero(t, loads["Warehouse"])

	// Three-level catalog.schema.table completion.
	clear(loads)
	stmtThree, line3, col3 := catchCaretUTF16(t, "SELECT * FROM School.sch.|")
	gotThree := Engine.Complete(context.Background(), request, stmtThree, line3, col3)
	require.True(t, hasSessionCandidate(gotThree, "student", analysis.CandidateTable), "got %v", gotThree)
	require.Equal(t, 1, loads["School"])
	require.Zero(t, loads["Warehouse"])

	// Catalog referenced only in an earlier statement is not loaded.
	clear(loads)
	stmtMulti, lineM, colM := catchCaretUTF16(t, "SELECT * FROM School.sch.Student; SELECT | FROM Employees")
	gotMulti := Engine.Complete(context.Background(), request, stmtMulti, lineM, colM)
	require.True(t, hasSessionCandidate(gotMulti, "id", analysis.CandidateColumn), "got %v", gotMulti)
	require.True(t, hasSessionCandidate(gotMulti, "name", analysis.CandidateColumn), "got %v", gotMulti)
	require.Zero(t, loads["School"])
	require.Zero(t, loads["Warehouse"])

	// Trailing semicolon after a cross-catalog query does not load that catalog.
	clear(loads)
	stmtAfterSemi, lineAS, colAS := catchCaretUTF16(t, "SELECT * FROM School.sch.Student; |")
	gotAS := Engine.Complete(context.Background(), request, stmtAfterSemi, lineAS, colAS)
	require.True(t, hasSessionCandidate(gotAS, "SELECT", analysis.CandidateKeyword), "got %v", gotAS)
	require.Zero(t, loads["School"])
	require.Zero(t, loads["Warehouse"])

	// UTF-16 caret after emoji resolves in-scope columns.
	stmtEmoji, lineE, colE := catchCaretUTF16(t, "SELECT '😀', | FROM Employees")
	gotEmoji := Engine.Complete(context.Background(), request, stmtEmoji, lineE, colE)
	require.True(t, hasSessionCandidate(gotEmoji, "id", analysis.CandidateColumn), "got %v", gotEmoji)
	require.True(t, hasSessionCandidate(gotEmoji, "name", analysis.CandidateColumn), "got %v", gotEmoji)
}

func TestCompleteSession_NilAndDefaultOnlyConfig(t *testing.T) {
	// Nil callbacks return no object candidates and never panic.
	stmt, line, col := catchCaretUTF16(t, "SELECT * FROM |")
	for _, c := range Engine.Complete(context.Background(), analysis.CompletionRequest{}, stmt, line, col) {
		require.NotContains(t, []analysis.CandidateType{
			analysis.CandidateCatalog, analysis.CandidateSchema, analysis.CandidateTable, analysis.CandidateView, analysis.CandidateColumn,
		}, c.Type)
	}

	// DefaultDatabase + GetDatabase works even when ListDatabaseNames is nil.
	catalogs := trinoTestCatalogs()
	request := analysis.CompletionRequest{
		DefaultDatabase: "Company",
		DefaultSchema:   "dbo",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
				return &analysis.Database{Name: name, Metadata: catalogs[name]}, nil
			},
		},
	}
	got := Engine.Complete(context.Background(), request, stmt, line, col)
	require.True(t, hasSessionCandidate(got, "employees", analysis.CandidateTable), "got %v", got)

	// DefaultDatabase is loaded even when ListDatabaseNames returns a non-empty list omitting it.
	loads := map[string]int{}
	omittedRequest := analysis.CompletionRequest{
		DefaultDatabase: "Company",
		DefaultSchema:   "dbo",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"School"}, nil
			},
			GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
				loads[name]++
				return &analysis.Database{Name: name, Metadata: catalogs[name]}, nil
			},
		},
	}
	gotOmitted := Engine.Complete(context.Background(), omittedRequest, stmt, line, col)
	require.True(t, hasSessionCandidate(gotOmitted, "company", analysis.CandidateCatalog), "got %v", gotOmitted)
	require.True(t, hasSessionCandidate(gotOmitted, "school", analysis.CandidateCatalog), "got %v", gotOmitted)
	require.True(t, hasSessionCandidate(gotOmitted, "employees", analysis.CandidateTable), "got %v", gotOmitted)
	require.Equal(t, 1, loads["Company"])
	require.Zero(t, loads["School"])
}

func TestCompleteSession_CoverageMatrix(t *testing.T) {
	catalogs := trinoTestCatalogs()
	request := analysis.CompletionRequest{
		DefaultDatabase: "Company",
		DefaultSchema:   "dbo",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"Company", "School", "Warehouse"}, nil
			},
			GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
				return &analysis.Database{Name: name, Metadata: catalogs[name]}, nil
			},
		},
	}

	type wantSpec struct {
		text string
		typ  analysis.CandidateType
	}
	tests := []struct {
		name       string
		input      string
		want       []wantSpec
		absentText []string
	}{
		{
			name:  "FROM offers catalogs, schemas, and current-schema tables",
			input: "SELECT * FROM |",
			want: []wantSpec{
				{"company", analysis.CandidateCatalog},
				{"school", analysis.CandidateCatalog},
				{"dbo", analysis.CandidateSchema},
				{"myschema", analysis.CandidateSchema},
				{"address", analysis.CandidateTable},
				{"employees", analysis.CandidateTable},
			},
		},
		{
			name:       "schema-qualified FROM offers that schema's tables",
			input:      "SELECT * FROM dbo.|",
			want:       []wantSpec{{"address", analysis.CandidateTable}, {"employees", analysis.CandidateTable}},
			absentText: []string{"salarylevel"},
		},
		{
			name:  "schema-qualified FROM for non-current schema",
			input: "SELECT * FROM myschema.|",
			want:  []wantSpec{{"salarylevel", analysis.CandidateTable}},
		},
		{
			name:  "SELECT column context offers in-scope columns",
			input: "SELECT | FROM Employees",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"name", analysis.CandidateColumn}},
		},
		{
			name:  "WHERE column context offers in-scope columns",
			input: "SELECT * FROM Employees WHERE |",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"name", analysis.CandidateColumn}},
		},
		{
			name:  "alias-qualified column context",
			input: "SELECT tableAlias.| FROM Employees AS tableAlias",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"name", analysis.CandidateColumn}},
		},
		{
			name:  "CTE name offered as a relation after FROM",
			input: "WITH MyCTE_01 AS (SELECT * FROM dbo.Employees) SELECT * FROM |",
			want:  []wantSpec{{"mycte_01", analysis.CandidateTable}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stmt, line, col := catchCaretUTF16(t, tc.input)
			got := Engine.Complete(context.Background(), request, stmt, line, col)
			for _, w := range tc.want {
				require.Truef(t, hasSessionCandidate(got, w.text, w.typ), "missing {%s, %v} in %v", w.text, w.typ, got)
			}
			for _, absent := range tc.absentText {
				for _, c := range got {
					require.NotEqualf(t, absent, c.Text, "unexpected %q in %v", absent, got)
				}
			}
		})
	}
}
