package parser

import (
	"errors"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"
)

// TestDashCommentBytes_Oracle asks TiDB, for every byte, whether "--" and that
// byte start a line comment. The rest of the line is a ';' and an open quote,
// which TiDB refuses unless the line is a comment, so its verdict on the text
// is its verdict on the byte. (A quote, '#' and '-' are accepted as well: the
// first closes the string, the others leave a "-" before a comment.) In an
// executable comment the line also holds the first "*/". TiDB v5.0.0 answers
// the same.
func TestDashCommentBytes_Oracle(t *testing.T) {
	tc := startTiDB(t)
	for b := 0; b < 256; b++ {
		dash := "--" + string([]byte{byte(b)})
		for _, sql := range []string{
			"SELECT 5 " + dash + " ; ' \n+1",
			"SELECT 5 /*! " + dash + " */ ; ' \n+1 */",
		} {
			err := tc.canExecute(sql)
			var me *gomysql.MySQLError
			if err != nil && (!errors.As(err, &me) || me.Number != 1064) {
				t.Fatalf("%q: TiDB gave no verdict: %v", sql, err)
			}
			if _, perr := Parse(sql); (perr == nil) != (err == nil) {
				t.Errorf("%q: omni's error is %v, TiDB's is %v", sql, perr, err)
			}
			if n := len(nonEmptySegments(sql)); err == nil && n != 1 {
				t.Errorf("%q: Split returned %d statements, TiDB reads one", sql, n)
			}
		}
	}
}
