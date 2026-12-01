package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The stored forms are what SQL Server 2022 keeps in sys.check_constraints,
// sys.default_constraints and sys.computed_columns for the written ones.
func TestSameParsedExpression(t *testing.T) {
	for _, c := range []struct {
		stored, written string
		same            bool
	}{
		{"([a]>(0))", "a > 0", true},
		{"([a]>(-1))", "a > -1", true},
		{"([a]>(1))", "a > +1", true},
		{"(([a]-(-1))>(0))", "a - -1 > 0", true},
		{"(NOT ([a]>=(1) AND [a]<=(10)))", "a NOT BETWEEN 1 AND 10", true},
		{"(NOT ([b]='z' OR [b]='y' OR [b]='x'))", "b NOT IN ('x','y','z')", true},
		{"([b]<>'' AND NOT [b] like '%[0-9]%')", "b <> '' AND b NOT LIKE '%[0-9]%'", true},
		{"(CONVERT([nvarchar](max),[b])<>N'')", "CAST(b AS nvarchar(max)) <> N''", true},
		{"(case when [a]>(1) then (1) else (0) end=(1))", "IIF(a>1,1,0)=1", true},
		{"(upper([b])=([b]) collate Latin1_General_CS_AS)", "UPPER(b) = b COLLATE Latin1_General_CS_AS", true},
		{"([a] IS NULL OR [a]=(1) AND [b]='x')", "a IS NULL OR a = 1 AND b = 'x'", true},
		{"(getdate())", "CURRENT_TIMESTAMP", true},
		{"(user_name())", "USER", true},
		{"(suser_sname())", "SYSTEM_USER", true},
		{"(((1)+(2))*(3))", "(1 + 2) * 3", true},

		{"(((1)+(2))*(3))", "1 + 2 * 3", false},
		{"([a]>(0))", "a >= 0", false},
		{"([a]>(0))", "b > 0", false},
		{"([b]='x')", "b = 'X'", false},
		{"([b]=N'x')", "b = 'x'", false},
		{"([a]=(2) OR [a]=(1))", "a IN (1,3)", false},
		{"([a]=(2) OR [a]=(1))", "a IN (2,1)", false},
		{"(NOT [b] like 'x')", "b LIKE 'x'", false},
		{"(suser_sname())", "CURRENT_USER", false},
		{"([a]>(0))", "a >", false},
		{"([a]>(0))", "[A] > 0", false},
		{"([a]>(0))", "A > 0", false},
		{"([dbo].[f]([a])>(0))", "dbo.F(a) > 0", false},
		{"(CONVERT([dbo].[t],[a])>(0))", "CAST(a AS dbo.T) > 0", false},
		{"(len([b])>(0))", "LEN(b) > 0", true},
		{"(CONVERT([bigint],[a])>(0))", "CAST(a AS BIGINT) > 0", true},
	} {
		require.Equal(t, c.same, expressionsEqual(c.stored, c.written), "%s vs %s", c.stored, c.written)
	}
	require.True(t, computedTypesEqual("AS ([a]*(2)) PERSISTED", "AS a * 2 PERSISTED"))
	require.False(t, computedTypesEqual("AS ([a]*(2)) PERSISTED", "AS a * 2"))
}
