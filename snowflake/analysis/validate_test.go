package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateQuery(t *testing.T) {
	tests := []struct {
		statement   string
		valid       bool
		gotAllQuery bool
		err         bool
	}{
		{
			statement:   "SHOW TABLES;",
			valid:       true,
			gotAllQuery: true,
		},
		{
			// Result-pipe: read-only source + trailing SELECT over $1 is a query.
			statement:   "SHOW TABLES ->> SELECT * FROM $1;",
			valid:       true,
			gotAllQuery: true,
		},
		{
			// Result-pipe with a non-read-only source must not classify as a query.
			statement:   "CALL P() ->> SELECT * FROM $1;",
			valid:       false,
			gotAllQuery: false,
		},
		{
			// A non-read-only statement piped FROM a SHOW must not classify as a query.
			statement:   "SHOW TABLES ->> DELETE FROM T1;",
			valid:       false,
			gotAllQuery: false,
		},
		{
			// A write piped into a query is still a write.
			statement:   "DELETE FROM T1 ->> SELECT * FROM $1;",
			valid:       false,
			gotAllQuery: false,
		},
		{
			// UNSET, like SET, changes a session variable and returns no data.
			statement:   "UNSET X;",
			valid:       true,
			gotAllQuery: false,
		},
		{
			statement:   "LIST @S;",
			valid:       true,
			gotAllQuery: true,
		},
		{
			statement:   "REMOVE @S;",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "DESC TABLE bytebase;",
			valid:       true,
			gotAllQuery: true,
		},
		{
			statement:   "SELECT * FROM t1 WHERE c1 = 1; SELECT * FROM t2;",
			valid:       true,
			gotAllQuery: true,
		},
		{
			statement:   "CREATE TABLE t1 (c1 INT);",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "UPDATE t1 SET c1 = 1;",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "EXPLAIN SELECT * FROM t1;",
			valid:       true,
			gotAllQuery: true,
		},
		{
			statement:   `select* from t`,
			valid:       true,
			gotAllQuery: true,
		},
		{
			statement:   `explain select * from t;`,
			valid:       true,
			gotAllQuery: true,
		},
		{
			statement:   "select * from t where a = 'klasjdfkljsa$tag$; -- lkjdlkfajslkdfj'",
			valid:       true,
			gotAllQuery: true,
		},
		{
			statement:   `create table t (a int);`,
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   `SET max_execution_time = 1000; select * from t`,
			valid:       true,
			gotAllQuery: false,
		},
		{
			// Comments do not nest: the first */ ends this one, and the DELETE runs.
			statement:   `/* /* */ DELETE FROM t; -- */ SELECT 1`,
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "EXPLAIN SELECT 1 ->> INSERT INTO t VALUES (1)",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "SELECT 1 ->> DELETE FROM t ->> SELECT 1",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "SELECT 1 ->> USE DATABASE d",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "SELECT * FROM (WITH p AS PROCEDURE () RETURNS TABLE (a INT) LANGUAGE SQL AS 'DELETE FROM u' CALL p())",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "SELECT a FROM t WHERE EXISTS (WITH p AS PROCEDURE () RETURNS TABLE (a INT) LANGUAGE SQL AS 'DELETE FROM u' CALL p())",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "WITH c AS (SELECT * FROM (WITH p AS PROCEDURE () RETURNS TABLE (a INT) LANGUAGE SQL AS 'DELETE FROM u' CALL p())) SELECT * FROM c",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "SHOW TABLES ->> SELECT * FROM (WITH p AS PROCEDURE () RETURNS TABLE (a INT) LANGUAGE SQL AS 'DELETE FROM u' CALL p())",
			valid:       false,
			gotAllQuery: false,
		},
		{
			statement:   "SET x = (SELECT a FROM (WITH p AS PROCEDURE () RETURNS TABLE (a INT) LANGUAGE SQL AS 'DELETE FROM u' CALL p()))",
			valid:       false,
			gotAllQuery: false,
		},
		{
			// A carriage return ends the comment, and the DELETE runs.
			statement:   "SELECT 1 -- a\r; DELETE FROM t",
			valid:       false,
			gotAllQuery: false,
		},
	}

	for _, test := range tests {
		gotValid, gotAllQuery, err := Engine.ValidateQuery(test.statement)
		if test.err {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
			require.Equal(t, test.valid, gotValid, test.statement)
			require.Equal(t, test.gotAllQuery, gotAllQuery, test.statement)
		}
	}
}
