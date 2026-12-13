package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
)

func TestDiagnoseUsesParseErrorPosition(t *testing.T) {
	tests := []struct {
		name      string
		statement string
		want      analysis.Diagnostic
	}{
		{
			name:      "first token",
			statement: "SELECTT FROM",
			want:      analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 1}, Message: `syntax error at or near "SELECTT"`},
		},
		{
			name:      "single line",
			statement: "SELECT * FROM",
			want:      analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 14}, Message: "syntax error at end of input"},
		},
		{
			name:      "second sql statement",
			statement: "SELECT 1;\n\nSELECT * FROM",
			want:      analysis.Diagnostic{Start: analysis.Position{Line: 3, Column: 14}, Message: "syntax error at end of input"},
		},
		{
			name:      "line after non-ascii",
			statement: "SELECT '你好';\nSELECT * FROM",
			want:      analysis.Diagnostic{Start: analysis.Position{Line: 2, Column: 14}, Message: "syntax error at end of input"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, []analysis.Diagnostic{tc.want}, Engine.Diagnose(tc.statement))
		})
	}
}

func TestDiagnoseAcceptsRedshiftSyntax(t *testing.T) {
	tests := []string{
		"CREATE TABLE t (id INT) DISTSTYLE EVEN;",
		"SELECT * FROM sales QUALIFY row_number() OVER () = 1;",
		"COPY sales FROM 's3://bucket/path' IAM_ROLE 'arn:aws:iam::123456789012:role/redshift';",
		"UNLOAD ('SELECT * FROM sales') TO 's3://bucket/out' IAM_ROLE 'arn:aws:iam::123456789012:role/redshift';",
	}

	for _, statement := range tests {
		t.Run(statement, func(t *testing.T) {
			require.Equal(t, []analysis.Diagnostic{}, Engine.Diagnose(statement))
		})
	}
}
