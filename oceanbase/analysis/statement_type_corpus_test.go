package analysis

import (
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oceanbase/parser"
)

// The corpus in testdata/statement-type.yaml is Bytebase's OceanBase statement-type
// fixture, recorded from the classifier the release check gated SDL statements
// on. It is reproduced here, never re-recorded against this implementation.

type statementTypeCorpusCase struct {
	Statement string   `yaml:"statement"`
	Want      []string `yaml:"want"`
}

// statementTypeNames is the corpus's vocabulary: storepb.StatementType names,
// which this package's StatementType values mirror.
var statementTypeNames = map[analysis.StatementType]string{
	analysis.StatementTypeUnspecified: "STATEMENT_TYPE_UNSPECIFIED",
	analysis.CreateDatabase:           "CREATE_DATABASE",
	analysis.CreateTable:              "CREATE_TABLE",
	analysis.CreateView:               "CREATE_VIEW",
	analysis.CreateIndex:              "CREATE_INDEX",
	analysis.CreateEvent:              "CREATE_EVENT",
	analysis.CreateTrigger:            "CREATE_TRIGGER",
	analysis.CreateFunction:           "CREATE_FUNCTION",
	analysis.CreateProcedure:          "CREATE_PROCEDURE",
	analysis.DropDatabase:             "DROP_DATABASE",
	analysis.DropTable:                "DROP_TABLE",
	analysis.DropView:                 "DROP_VIEW",
	analysis.DropIndex:                "DROP_INDEX",
	analysis.DropEvent:                "DROP_EVENT",
	analysis.DropTrigger:              "DROP_TRIGGER",
	analysis.DropFunction:             "DROP_FUNCTION",
	analysis.DropProcedure:            "DROP_PROCEDURE",
	analysis.AlterDatabase:            "ALTER_DATABASE",
	analysis.AlterTable:               "ALTER_TABLE",
	analysis.AlterView:                "ALTER_VIEW",
	analysis.AlterEvent:               "ALTER_EVENT",
	analysis.Truncate:                 "TRUNCATE",
	analysis.Rename:                   "RENAME",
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
		t.Run(firstLine(tc.Statement), func(t *testing.T) {
			list, err := parser.Parse(tc.Statement)
			require.NoError(t, err)
			require.Len(t, list.Items, 1)

			name, ok := statementTypeNames[StatementTypeOf(list.Items[0])]
			require.True(t, ok, "statement type %d has no corpus name", StatementTypeOf(list.Items[0]))
			want := slices.Clone(tc.Want)
			slices.Sort(want)
			require.Equal(t, want, []string{name})
		})
	}
}

func firstLine(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			return s[:i]
		}
	}
	return s
}
