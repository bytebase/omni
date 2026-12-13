package analysis

import (
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mssql"
)

type statementTypeCorpusCase struct {
	Statement string   `yaml:"statement"`
	Want      []string `yaml:"want"`
}

var statementTypeNames = map[analysis.StatementType]string{
	analysis.StatementTypeUnspecified: "STATEMENT_TYPE_UNSPECIFIED",
	analysis.AlterDatabase:            "ALTER_DATABASE",
	analysis.AlterIndex:               "ALTER_INDEX",
	analysis.AlterTable:               "ALTER_TABLE",
	analysis.CreateDatabase:           "CREATE_DATABASE",
	analysis.CreateIndex:              "CREATE_INDEX",
	analysis.CreateSchema:             "CREATE_SCHEMA",
	analysis.CreateTable:              "CREATE_TABLE",
	analysis.CreateView:               "CREATE_VIEW",
	analysis.DropDatabase:             "DROP_DATABASE",
	analysis.DropIndex:                "DROP_INDEX",
	analysis.DropSchema:               "DROP_SCHEMA",
	analysis.DropTable:                "DROP_TABLE",
	analysis.DropView:                 "DROP_VIEW",
	analysis.Truncate:                 "TRUNCATE",
	analysis.Delete:                   "DELETE",
	analysis.Insert:                   "INSERT",
	analysis.Update:                   "UPDATE",
	analysis.Execute:                  "EXECUTE",
}

func TestStatementTypeCorpus(t *testing.T) {
	content, err := os.ReadFile("testdata/statement-type.yaml")
	require.NoError(t, err)
	var cases []statementTypeCorpusCase
	require.NoError(t, yaml.Unmarshal(content, &cases))
	require.NotEmpty(t, cases)

	for _, tc := range cases {
		t.Run(tc.Statement, func(t *testing.T) {
			stmts, err := mssql.Parse(tc.Statement)
			require.NoError(t, err)
			require.NotEmpty(t, stmts)

			seen := make(map[string]bool)
			for _, s := range stmts {
				if s.Empty() {
					continue
				}
				name, ok := statementTypeNames[statementTypeOf(s.AST)]
				require.True(t, ok, "statement type %d has no corpus name", statementTypeOf(s.AST))
				seen[name] = true
			}
			got := make([]string, 0, len(seen))
			for name := range seen {
				got = append(got, name)
			}
			slices.Sort(got)
			want := slices.Clone(tc.Want)
			slices.Sort(want)
			require.Equal(t, want, got)
		})
	}
}
