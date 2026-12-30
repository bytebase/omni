package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/snowflake/analysis"
)

func TestRewriteResultLimit(t *testing.T) {
	tests := []struct {
		sql   string
		limit int
		want  string
	}{
		{"SELECT * FROM T LIMIT 15;", 10, "SELECT * FROM T LIMIT 10\n;"},
		{"SELECT * FROM T LIMIT 5;", 10, "SELECT * FROM T LIMIT 5\n;"},
		{"SELECT * FROM T LIMIT 0", 10, "SELECT * FROM T LIMIT 0\n;"},
		{"SELECT * FROM T OFFSET 12 FETCH 123;", 10, "SELECT * FROM T OFFSET 12 FETCH 10\n;"},
		{"SELECT TOP 125 * FROM T;", 10, "SELECT TOP 10 * FROM T\n;"},
		{"TABLE T", 10, "TABLE T LIMIT 10\n;"},
		{"SELECT * FROM T;  \n", 10, "SELECT * FROM T LIMIT 10\n;"},
		// A limit after the closing parenthesis is the whole query's.
		{"(SELECT * FROM T LIMIT 50) LIMIT 20", 10, "(SELECT * FROM T LIMIT 50) LIMIT 10\n;"},
		{"(SELECT * FROM T) UNION (SELECT * FROM U) FETCH FIRST 20 ROWS ONLY", 10, "(SELECT * FROM T) UNION (SELECT * FROM U) FETCH FIRST 10 ROWS ONLY\n;"},
		{"(SELECT * FROM T) ORDER BY A", 10, "(SELECT * FROM T) ORDER BY A LIMIT 10\n;"},
		{"WITH C AS (SELECT 1) (SELECT * FROM C)", 10, "WITH C AS (SELECT 1) (SELECT * FROM C LIMIT 10)\n;"},
		{"SELECT * FROM T FOR UPDATE NOWAIT", 10, "SELECT * FROM T LIMIT 10 FOR UPDATE NOWAIT\n;"},
		// The whole of a set operation is limited, not its last operand.
		{"SELECT A FROM T UNION SELECT B FROM U", 10, "SELECT A FROM T UNION SELECT B FROM U LIMIT 10\n;"},
		{"SELECT A FROM T UNION SELECT B FROM U LIMIT 50", 10, "SELECT A FROM T UNION SELECT B FROM U LIMIT 10\n;"},
		{"SELECT A FROM T UNION SELECT TOP 5 B FROM U", 10, "SELECT A FROM T UNION SELECT TOP 5 B FROM U LIMIT 10\n;"},
		{"SELECT A FROM T UNION (SELECT B FROM U)", 10, "SELECT A FROM T UNION (SELECT B FROM U) LIMIT 10\n;"},
		{"SELECT A FROM T UNION (SELECT B FROM U LIMIT 5)", 10, "SELECT A FROM T UNION (SELECT B FROM U LIMIT 5) LIMIT 10\n;"},
		{"SELECT A FROM T UNION SELECT B FROM U INTERSECT (SELECT C FROM V LIMIT 5)", 10, "SELECT A FROM T UNION SELECT B FROM U INTERSECT (SELECT C FROM V LIMIT 5) LIMIT 10\n;"},
		{"(SELECT A FROM T UNION ALL (SELECT B FROM U))", 10, "(SELECT A FROM T UNION ALL (SELECT B FROM U) LIMIT 10)\n;"},
		{"SHOW TABLES ->> SELECT * FROM $1;", 100, "SHOW TABLES ->> SELECT * FROM $1 LIMIT 100\n;"},
		// A statement that is not a query is returned unchanged.
		{"SHOW TABLES", 10, "SHOW TABLES\n;"},
	}
	for _, tc := range tests {
		got, err := analysis.RewriteResultLimit(tc.sql, tc.limit)
		require.NoErrorf(t, err, "%q", tc.sql)
		require.Equalf(t, tc.want, got, "%q", tc.sql)
	}
	for _, sql := range []string{
		"SELECT * FROM T OFFSET 2",
		// An account refuses a second limit.
		"(SELECT * FROM T LIMIT 50) ORDER BY A",
		"((SELECT TOP 50 * FROM T)) ORDER BY A",
		"SELECT * FROM T LIMIT $x",
		"SELECT 1; SELECT 2",
		"SELEC 1",
	} {
		_, err := analysis.RewriteResultLimit(sql, 10)
		require.Errorf(t, err, "%q", sql)
	}
}
