package analysis

import (
	"os"
	"slices"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mssql/parser"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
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
			list, err := parser.Parse(tc.Statement)
			require.NoError(t, err)
			require.NotEmpty(t, list.Items)

			seen := make(map[string]bool)
			for _, node := range list.Items {
				name, ok := statementTypeNames[statementTypeOf(node)]
				require.True(t, ok, "statement type %d has no corpus name", statementTypeOf(node))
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
