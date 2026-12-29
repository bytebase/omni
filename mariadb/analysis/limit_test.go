package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/mariadb/parser"
	"github.com/bytebase/omni/mariadb/resultlimit"
)

func TestRewriteResultLimit(t *testing.T) {
	testCases := []struct {
		stmt  string
		count int
		want  string
	}{
		{
			stmt:  "SELECT * FROM t LIMIT 0,20;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 0,10;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 123,20;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 123,10;",
		},
		{
			stmt:  "SELECT * FROM t;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 10;",
			count: 5,
			want:  "SELECT * FROM t LIMIT 5;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 5;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 5;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 0;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 0;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 123;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 10 OFFSET 123;",
			count: 5,
			want:  "SELECT * FROM t LIMIT 5 OFFSET 123;",
		},
		{
			stmt:  "SELECT * FROM t2 JOIN t1 ON t2.c2 = t1.c2 where t2.c2 > 10;",
			count: 10,
			want:  "SELECT * FROM t2 JOIN t1 ON t2.c2 = t1.c2 where t2.c2 > 10 LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t1 ORDER BY c2;",
			count: 10,
			want:  "SELECT * FROM t1 ORDER BY c2 LIMIT 10;",
		},
		{
			stmt:  "SELECT COUNT(col1) AS col2 FROM t GROUP BY col2 HAVING col2 = 2;",
			count: 10,
			want:  "SELECT COUNT(col1) AS col2 FROM t GROUP BY col2 HAVING col2 = 2 LIMIT 10;",
		},
		{
			stmt:  "SELECT firstName, lastName FROM employees UNION SELECT contactFirstName, contactLastName FROM customers;",
			count: 10,
			want:  "SELECT firstName, lastName FROM employees UNION SELECT contactFirstName, contactLastName FROM customers LIMIT 10;",
		},
		{
			stmt:  "(SELECT * FROM t LIMIT 100) LIMIT 20;",
			count: 10,
			want:  "(SELECT * FROM t LIMIT 100) LIMIT 10;",
		},
		{
			stmt:  "(SELECT * FROM t) FOR UPDATE;",
			count: 10,
			want:  "(SELECT * FROM t) LIMIT 10 FOR UPDATE;",
		}, {
			stmt:  "SELECT customerNumber, checkNumber, amount FROM payments WHERE amount = (SELECT MAX(amount) FROM payments);",
			count: 10,
			want:  "SELECT customerNumber, checkNumber, amount FROM payments WHERE amount = (SELECT MAX(amount) FROM payments) LIMIT 10;",
		}, {
			stmt:  "SELECT firstName, lastName FROM employees UNION SELECT contactFirstName, contactLastName FROM customers LIMIT 10;",
			count: 10,
			want:  "SELECT firstName, lastName FROM employees UNION SELECT contactFirstName, contactLastName FROM customers LIMIT 10;",
		}, {
			stmt:  "WITH RECURSIVE cte_count (n) AS ( SELECT 1 UNION ALL SELECT n + 1 FROM cte_count WHERE n < 3 ) SELECT n FROM cte_count;",
			count: 10,
			want:  "WITH RECURSIVE cte_count (n) AS ( SELECT 1 UNION ALL SELECT n + 1 FROM cte_count WHERE n < 3 ) SELECT n FROM cte_count LIMIT 10;",
		},
		// EXCEPT need mysql >= 8.0.31
		// {
		// 	stmt:  "SELECT firstName FROM employees EXCEPT SELECT contactFirstName FROM customers;",
		// 	count: 20,
		// 	want:  "SELECT firstName FROM employees EXCEPT SELECT contactFirstName FROM customers LIMIT 10;",
		// },
		{
			stmt:  "SELECT col1, col2 FROM table1 PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 10 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 LIMIT 20 PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 10 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 LIMIT 5 PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 5 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 LIMIT 0 PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 10 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 LIMIT row_count PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 10 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 LIMIT row_count OFFSET 100 PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 10 OFFSET 100 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 LIMIT 100,20 PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 100,10 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 LIMIT 100,5 PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 100,5 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 LIMIT 100,row_count PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 LIMIT 100,10 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT * FROM (SELECT * FROM t LIMIT 100) s JOIN u PROCEDURE ANALYSE(10, 2000);",
			count: 10,
			want:  "SELECT * FROM (SELECT * FROM t LIMIT 100) s JOIN u LIMIT 10 PROCEDURE ANALYSE(10, 2000);",
		},
		{
			stmt:  "SELECT col1, col2 FROM table1 ORDER BY col1;",
			count: 10,
			want:  "SELECT col1, col2 FROM table1 ORDER BY col1 LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t FOR UPDATE;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10 FOR UPDATE;",
		},
		{
			stmt:  "SELECT * FROM t LOCK IN SHARE MODE;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10 LOCK IN SHARE MODE;",
		},
		{
			stmt:  "SELECT * FROM t INTO OUTFILE '/tmp/a';",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10 INTO OUTFILE '/tmp/a';",
		},
		{
			stmt:  "SELECT * FROM t /* into */ INTO OUTFILE '/tmp/a';",
			count: 10,
			want:  "SELECT * FROM t /* into */ LIMIT 10 INTO OUTFILE '/tmp/a';",
		},
		{
			stmt:  "SELECT * FROM t INTO /* into */ OUTFILE '/tmp/a';",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10 INTO /* into */ OUTFILE '/tmp/a';",
		},
		{
			stmt:  "SELECT c INTO @v FROM t LIMIT 20;",
			count: 10,
			want:  "SELECT c INTO @v FROM t LIMIT 10;",
		},
		{
			stmt:  "SELECT c FROM t INTO @v FOR UPDATE;",
			count: 10,
			want:  "SELECT c FROM t LIMIT 10 INTO @v FOR UPDATE;",
		},
		{
			stmt:  "SELECT * INTO OUTFILE '/tmp/a' FROM t;",
			count: 10,
			want:  "SELECT * INTO OUTFILE '/tmp/a' FROM t LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t -- note",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10 -- note",
		},
		{
			stmt:  "SELECT * FROM t /* block comment */;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10 /* block comment */;",
		},
		{
			stmt:  "SELECT * FROM t # mysql comment",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10 # mysql comment",
		},
	}

	for _, tc := range testCases {
		got, err := resultlimit.Rewrite(tc.stmt, tc.count)
		require.NoError(t, err, tc.stmt)
		require.Equal(t, tc.want, got, tc.stmt)
	}
}

func TestRewriteResultLimitErrors(t *testing.T) {
	testCases := []struct {
		stmt    string
		count   int
		wantErr bool
		want    string
	}{
		{
			stmt:    "SELECT * FROM t LIMIT 1 + 2",
			count:   5,
			wantErr: true,
		},
		{
			stmt:    "SELECT * FROM t LIMIT @row_count",
			count:   5,
			wantErr: true,
		},
		{
			stmt:    "SELECT * FROM a; SELECT * FROM b;",
			count:   5,
			wantErr: true,
		},
		{
			stmt:    "SELECT col1 FROM table1 PROCEDURE ANALYSE(10, 2000); SELECT * FROM b;",
			count:   5,
			wantErr: true,
		},
		{
			stmt:  "UPDATE t SET a = 1",
			count: 5,
			want:  "UPDATE t SET a = 1",
		},
	}

	for _, tc := range testCases {
		got, err := resultlimit.Rewrite(tc.stmt, tc.count)
		if tc.wantErr {
			require.Error(t, err, tc.stmt)
			continue
		}
		require.NoError(t, err, tc.stmt)
		require.Equal(t, tc.want, got, tc.stmt)
	}
}

func TestRewriteResultLimitUnicodeBeforeInto(t *testing.T) {
	got, err := resultlimit.Rewrite("SELECT 'ı' FROM t INTO OUTFILE '/tmp/a';", 10)
	require.NoError(t, err)
	require.Equal(t, "SELECT 'ı' FROM t LIMIT 10 INTO OUTFILE '/tmp/a';", got)
}

func TestRewriteResultLimitMariaDBForms(t *testing.T) {
	for _, tc := range []struct{ stmt, want string }{
		{"SELECT a FROM t PROCEDURE ANALYSE()", "SELECT a FROM t LIMIT 10 PROCEDURE ANALYSE()"},
		{"SELECT a FROM (SELECT b FROM u LIMIT 50) x PROCEDURE ANALYSE(10, 2000);", "SELECT a FROM (SELECT b FROM u LIMIT 50) x LIMIT 10 PROCEDURE ANALYSE(10, 2000);"},
		{"SELECT a FROM t LIMIT 50 PROCEDURE ANALYSE()", "SELECT a FROM t LIMIT 10 PROCEDURE ANALYSE()"},
	} {
		got, err := resultlimit.Rewrite(tc.stmt, 10)
		require.NoError(t, err, tc.stmt)
		require.Equal(t, tc.want, got, tc.stmt)
	}
	for _, stmt := range []string{
		"SELECT * FROM t OFFSET 5 ROWS",
		"SELECT * FROM t FETCH FIRST 50 ROWS ONLY",
		"SELECT a FROM t ORDER BY a FETCH FIRST 50 ROWS WITH TIES",
		"SELECT a FROM t ORDER BY a FETCH FIRST 5 ROWS WITH TIES",
	} {
		_, err := resultlimit.Rewrite(stmt, 10)
		require.Error(t, err, stmt)
	}
}

// MariaDB 11.8.8 accepts each rewrite and rejects LIMIT after the locking clause
// or after a trailing INTO.
func TestRewriteResultLimitBeforeLockingClauseAndInto(t *testing.T) {
	testCases := []struct {
		stmt string
		want string
	}{
		{"SELECT a FROM t FOR UPDATE INTO @x", "SELECT a FROM t LIMIT 10 FOR UPDATE INTO @x"},
		{"SELECT a FROM t LOCK IN SHARE MODE INTO @x", "SELECT a FROM t LIMIT 10 LOCK IN SHARE MODE INTO @x"},
		{"SELECT a FROM t FOR UPDATE NOWAIT INTO OUTFILE '/tmp/a'", "SELECT a FROM t LIMIT 10 FOR UPDATE NOWAIT INTO OUTFILE '/tmp/a'"},
		{"SELECT a FROM t INTO @x FOR UPDATE", "SELECT a FROM t LIMIT 10 INTO @x FOR UPDATE"},
		{"SELECT a FROM t2 UNION SELECT a FROM t INTO @x", "SELECT a FROM t2 UNION SELECT a FROM t LIMIT 10 INTO @x"},
		{"SELECT a FROM t2 UNION SELECT a FROM t FOR UPDATE", "SELECT a FROM t2 UNION SELECT a FROM t LIMIT 10 FOR UPDATE"},
		{"SELECT a FROM t2 UNION SELECT a FROM t3 UNION SELECT a FROM t FOR UPDATE INTO @x", "SELECT a FROM t2 UNION SELECT a FROM t3 UNION SELECT a FROM t LIMIT 10 FOR UPDATE INTO @x"},
		{"SELECT a FROM t2 UNION (SELECT a FROM t FOR UPDATE)", "SELECT a FROM t2 UNION (SELECT a FROM t FOR UPDATE) LIMIT 10"},
		{"SELECT a FROM (SELECT a FROM t) d INTO @x", "SELECT a FROM (SELECT a FROM t) d LIMIT 10 INTO @x"},
		{"SELECT 1 UNION SELECT 1 INTO @x ORDER BY 1", "SELECT 1 UNION SELECT 1 INTO @x ORDER BY 1 LIMIT 10"},
		{"SELECT a FROM t2 UNION SELECT a INTO @x FROM t ORDER BY a", "SELECT a FROM t2 UNION SELECT a INTO @x FROM t ORDER BY a LIMIT 10"},
	}
	for _, tc := range testCases {
		got, err := resultlimit.Rewrite(tc.stmt, 10)
		require.NoError(t, err, tc.stmt)
		require.Equal(t, tc.want, got, tc.stmt)
		_, err = parser.Parse(got)
		require.NoError(t, err, got)
	}
}

func TestStatementWithResultLimit(t *testing.T) {
	testCases := []struct {
		stmt  string
		count int
		want  string
	}{
		// Rewrite path: no LIMIT, and an existing LIMIT smaller, larger and 0.
		{
			stmt:  "SELECT * FROM t;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 5;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 5;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 123;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT 0;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 0;",
		},
		{
			stmt:  "SELECT * FROM t1 UNION SELECT * FROM t2;",
			count: 10,
			want:  "SELECT * FROM t1 UNION SELECT * FROM t2 LIMIT 10;",
		},
		{
			stmt:  "WITH a AS (SELECT * FROM t) SELECT * FROM a;",
			count: 10,
			want:  "WITH a AS (SELECT * FROM t) SELECT * FROM a LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t FOR UPDATE;",
			count: 10,
			want:  "SELECT * FROM t LIMIT 10 FOR UPDATE;",
		},
		{
			stmt:  "SELECT a FROM t PROCEDURE ANALYSE()",
			count: 10,
			want:  "SELECT a FROM t LIMIT 10 PROCEDURE ANALYSE()",
		},
		// A statement the rewrite leaves alone is not wrapped.
		{
			stmt:  "UPDATE t SET a = 1",
			count: 10,
			want:  "UPDATE t SET a = 1",
		},
		{
			stmt:  "EXPLAIN SELECT * FROM t",
			count: 10,
			want:  "EXPLAIN SELECT * FROM t",
		},
		// A rewrite failure is wrapped, trimming the statement inside it.
		{
			stmt:  "SELECT * FROM t LIMIT 1 + 2",
			count: 5,
			want:  "SELECT * FROM (SELECT * FROM t LIMIT 1 + 2) result LIMIT 5;",
		},
		{
			stmt:  "SELECT * FROM t LIMIT @row_count",
			count: 5,
			want:  "SELECT * FROM (SELECT * FROM t LIMIT @row_count) result LIMIT 5;",
		},
		{
			stmt:  "SELECT * FROM t FETCH FIRST 50 ROWS ONLY",
			count: 10,
			want:  "SELECT * FROM (SELECT * FROM t FETCH FIRST 50 ROWS ONLY) result LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM t OFFSET 5 ROWS",
			count: 10,
			want:  "SELECT * FROM (SELECT * FROM t OFFSET 5 ROWS) result LIMIT 10;",
		},
		{
			stmt:  "  SELECT * FROM t LIMIT 1 + 2 ;;;  ",
			count: 10,
			want:  "SELECT * FROM (SELECT * FROM t LIMIT 1 + 2) result LIMIT 10;",
		},
		{
			stmt:  "SELECT * FROM a; SELECT * FROM b;",
			count: 10,
			want:  "SELECT * FROM (SELECT * FROM a; SELECT * FROM b) result LIMIT 10;",
		},
		{
			stmt:  "SELEC 1",
			count: 10,
			want:  "SELECT * FROM (SELEC 1) result LIMIT 10;",
		},
		{
			stmt:  "",
			count: 10,
			want:  "SELECT * FROM () result LIMIT 10;",
		},
	}
	for _, tc := range testCases {
		require.Equal(t, tc.want, StatementWithResultLimit(tc.stmt, tc.count), tc.stmt)
	}
}
