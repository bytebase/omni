package parser

import (
	"context"
	"testing"
)

// TestDashCommentBytes_OceanBase asks OceanBase, for every byte, whether "--"
// and that byte start a line comment. The rest of the line is an open quote,
// which OceanBase refuses unless the line is a comment, so its verdict on the
// text is its verdict on the byte. (A quote, '#' and '-' are accepted as well:
// the first closes the string, the others leave a "-" before a comment.) Only
// Split is given a ';' in the line: OceanBase runs the statement before one
// without reading on to the quote.
//
// The open quote also keeps the plan cache out of the answer. Its fast parser
// reads \v and \f as whitespace, so "SELECT 5 --\f7", which the parser refuses,
// runs once "SELECT 5 --7" has been planned.
func TestDashCommentBytes_OceanBase(t *testing.T) {
	db := oceanBaseOracle(t)
	ctx := context.Background()
	for b := 0; b < 256; b++ {
		dash := "--" + string([]byte{byte(b)})
		for _, c := range []struct{ sql, split string }{
			{"SELECT 5 " + dash + " ' \n+1", "SELECT 5 " + dash + " ; ' \n+1"},
			{"SELECT 5 /*! " + dash + " */ ' \n+1 */", "SELECT 5 /*! " + dash + " */ ; ' \n+1 */"},
		} {
			engine, err := engineAccepts(ctx, db, c.sql)
			if err != nil {
				t.Fatalf("%q: OceanBase gave no verdict: %v", c.sql, err)
			}
			if _, perr := Parse(c.sql); (perr == nil) != engine {
				t.Errorf("%q: omni's error is %v, OceanBase accepts=%v", c.sql, perr, engine)
			}
			if n := len(nonEmptySegments(c.split)); engine && n != 1 {
				t.Errorf("%q: Split returned %d statements, OceanBase reads one", c.split, n)
			}
		}
	}
}
