package analysis

import "testing"

func TestStatementShape(t *testing.T) {
	// The tokens of "UPDATE t SET v='x'".
	tokens := []ShapeToken{{0, 6, false}, {7, 8, false}, {9, 12, false}, {13, 14, false}, {14, 15, false}, {15, 18, true}}
	for _, tc := range []struct {
		statement string
		tokens    []ShapeToken
		want      string
	}{
		{"UPDATE t SET v='x'", tokens, "UPDATE t SET v = ?"},
		{"", nil, ""},
		{
			"UPDATE /* a */ t SET v = 1 -- b\n",
			[]ShapeToken{{0, 6, false}, {15, 16, false}, {17, 20, false}, {21, 22, false}, {23, 24, false}, {25, 26, true}},
			"UPDATE t SET v = ?",
		},
		{
			"UPDATE /*+ INDEX(t i) */ t SET v = 1 /*!80000 , w = 2 */",
			[]ShapeToken{{0, 6, false}, {25, 26, false}, {27, 30, false}, {31, 32, false}, {33, 34, false}, {35, 36, true}, {46, 47, false}, {48, 49, false}, {50, 51, false}, {52, 53, true}},
			"UPDATE /*+ INDEX(t i) */ t SET v = ? /*!80000 , w = ? */",
		},
		{
			"UPDATE t SET v = 1 /*!80400 + 1 */ /* a */ WHERE id = 1",
			[]ShapeToken{{0, 6, false}, {7, 8, false}, {9, 12, false}, {13, 14, false}, {15, 16, false}, {17, 18, true}, {28, 29, false}, {30, 31, true}, {43, 48, false}, {49, 51, false}, {52, 53, false}, {54, 55, true}},
			"UPDATE t SET v = ? /*!80400 + ? */ /* a */ WHERE id = ?",
		},
		{"DELETE FROM t --+ FULL(t)\n", []ShapeToken{{0, 6, false}, {7, 11, false}, {12, 13, false}}, "DELETE FROM t --+ FULL(t)"},
	} {
		if got := StatementShape(tc.statement, tc.tokens); got != tc.want {
			t.Errorf("StatementShape(%q) = %q, want %q", tc.statement, got, tc.want)
		}
	}
}
