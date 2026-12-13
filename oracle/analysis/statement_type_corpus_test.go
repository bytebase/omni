package analysis

import (
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oracle/ast"
)

type statementTypeCorpusCase struct {
	Statement string   `yaml:"statement"`
	Want      []string `yaml:"want"`
}

var statementTypeNames = map[analysis.StatementType]string{
	analysis.StatementTypeUnspecified: "STATEMENT_TYPE_UNSPECIFIED",
	analysis.CreateDatabase:           "CREATE_DATABASE",
	analysis.CreateTable:              "CREATE_TABLE",
	analysis.CreateIndex:              "CREATE_INDEX",
	analysis.CreateView:               "CREATE_VIEW",
	analysis.CreateSequence:           "CREATE_SEQUENCE",
	analysis.CreateSchema:             "CREATE_SCHEMA",
	analysis.CreateFunction:           "CREATE_FUNCTION",
	analysis.CreateTrigger:            "CREATE_TRIGGER",
	analysis.CreateProcedure:          "CREATE_PROCEDURE",
	analysis.CreateType:               "CREATE_TYPE",
	analysis.DropDatabase:             "DROP_DATABASE",
	analysis.DropTable:                "DROP_TABLE",
	analysis.DropView:                 "DROP_VIEW",
	analysis.DropIndex:                "DROP_INDEX",
	analysis.DropSequence:             "DROP_SEQUENCE",
	analysis.DropFunction:             "DROP_FUNCTION",
	analysis.DropTrigger:              "DROP_TRIGGER",
	analysis.DropProcedure:            "DROP_PROCEDURE",
	analysis.DropType:                 "DROP_TYPE",
	analysis.AlterDatabase:            "ALTER_DATABASE",
	analysis.AlterTable:               "ALTER_TABLE",
	analysis.AlterIndex:               "ALTER_INDEX",
	analysis.AlterView:                "ALTER_VIEW",
	analysis.AlterSequence:            "ALTER_SEQUENCE",
	analysis.AlterType:                "ALTER_TYPE",
	analysis.Truncate:                 "TRUNCATE",
	analysis.Rename:                   "RENAME",
	analysis.Comment:                  "COMMENT",
	analysis.Insert:                   "INSERT",
	analysis.Update:                   "UPDATE",
	analysis.Delete:                   "DELETE",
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
			list, err := Parse(tc.Statement)
			require.NoError(t, err)
			require.NotEmpty(t, list.Items)

			seen := make(map[string]bool)
			for _, item := range list.Items {
				raw, ok := item.(*ast.RawStmt)
				require.True(t, ok)
				name, ok := statementTypeNames[statementTypeOf(raw.Stmt)]
				require.True(t, ok, "statement type %d has no corpus name", statementTypeOf(raw.Stmt))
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
