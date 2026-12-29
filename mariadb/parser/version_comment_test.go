package parser

import "testing"

func TestVersionedCommentBoundaries(t *testing.T) {
	mode := LexOptions{ServerVersion: 110808}
	for _, tc := range []struct {
		sql   string
		count int
	}{
		{"SELECT 1 AS a /*!99999 ; SELECT 2 AS b */", 1},
		{"SELECT 1 AS a /*!99999 /* x */ ; SELECT 2 AS b */", 1},
		{"SELECT 1 AS a /*!99999 ' */; SELECT 2 AS b -- '", 2},
		{"SELECT 1 AS a /*!99999 /* */; SELECT 2 AS b -- */", 1},
	} {
		parts := mode.Split(tc.sql)
		if len(parts) != tc.count {
			t.Errorf("Split(%q) = %+v", tc.sql, parts)
		}
		list, err := ParseWithOptions(tc.sql, ParseOptions{Lex: mode})
		if err != nil || len(list.Items) != tc.count {
			t.Errorf("ParseWithOptions(%q) = %v, %v", tc.sql, list, err)
		}
	}
	const skipped = "/*M!110809 SELECT 1 */"
	if segs := mode.Split(skipped + "; SELECT 1"); len(segs) != 2 || !segs[0].Empty() || segs[1].Empty() {
		t.Errorf("segments: %+v", segs)
	}
	if _, err := ParseWithOptions("SELECT 1 /*!99999 /* x */", ParseOptions{Lex: mode}); err == nil {
		t.Error("missing closing delimiter was accepted")
	}
}

func TestVersionedCommentOracle(t *testing.T) {
	mode := LexOptions{ServerVersion: 110808}
	o := startMariaDB(t)
	for _, sql := range []string{"SELECT 1 /*M!110808 + 1 */", "SELECT 1 /*M!110809 + 1 */", "SELECT 1 /*!80000 + 1 */", "SELECT 1 /*M!80000 + 1 */"} {
		var got int
		if err := o.db.QueryRowContext(o.ctx, sql).Scan(&got); err != nil {
			t.Fatalf("%q: %v", sql, err)
		}
		want := 1
		for _, tok := range mode.Tokenize(sql) {
			if tok.Type == '+' {
				want++
			}
		}
		if got != want {
			t.Errorf("%q: server returned %d, tokens imply %d", sql, got, want)
		}
	}
}
