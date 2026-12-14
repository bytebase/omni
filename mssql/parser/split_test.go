package parser

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/mssql/ast"
)

func assertSplitInvariants(t *testing.T, sql string, segs []Segment) {
	t.Helper()
	if len(segs) == 0 {
		return
	}
	require.Equal(t, 0, segs[0].ByteStart, "first segment must start at byte 0")
	for i, seg := range segs {
		require.GreaterOrEqual(t, seg.ByteEnd, seg.ByteStart, "segment %d negative range", i)
		require.LessOrEqual(t, seg.ByteEnd, len(sql), "segment %d out of bounds", i)
		require.Equal(t, sql[seg.ByteStart:seg.ByteEnd], seg.Text, "segment %d text mismatch", i)
		if i > 0 {
			require.Equal(t, segs[i-1].ByteEnd, seg.ByteStart, "segment %d byte contiguity broken", i)
		}
	}
}

func TestSplitValidScripts(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Segment
	}{
		{
			name:  "empty and whitespace only",
			input: "   \n\t  ",
			want:  nil,
		},
		{
			name:  "GO batch separator with multiple batches",
			input: "-- first statement\ndeclare @temp table(a int)\n-- second statement\ninsert into @temp values(1)\n-- third statement\nselect * from @temp\n-- go statement\ngo\ngo\ngo\ngo\n\t\t\t",
			want: []Segment{
				{Text: "-- first statement\ndeclare @temp table(a int)", ByteStart: 0, ByteEnd: 45, Empty: false},
				{Text: "\n-- second statement\ninsert into @temp values(1)", ByteStart: 45, ByteEnd: 93, Empty: false},
				{Text: "\n-- third statement\nselect * from @temp", ByteStart: 93, ByteEnd: 132, Empty: false},
				{Text: "\n-- go statement\ngo", ByteStart: 132, ByteEnd: 151, Empty: true},
				{Text: "\ngo", ByteStart: 151, ByteEnd: 154, Empty: true},
				{Text: "\ngo", ByteStart: 154, ByteEnd: 157, Empty: true},
				{Text: "\ngo", ByteStart: 157, ByteEnd: 160, Empty: true},
			},
		},
		{
			name:  "multiple UPDATE statements with blank lines",
			input: "\n\n\n\n\n\n\n\nUPDATE SalesLT.Address SET City = \"Shanghai\";\n\nUPDATE SalesLT.Address SET PostalCode = 0;\n\n\nUPDATE SalesLT.ProductModelProductDescription SET Culture = \"zh-cn\";\n\n",
			want: []Segment{
				{Text: "\n\n\n\n\n\n\n\nUPDATE SalesLT.Address SET City = \"Shanghai\";", ByteStart: 0, ByteEnd: 53, Empty: false},
				{Text: "\n\nUPDATE SalesLT.Address SET PostalCode = 0;", ByteStart: 53, ByteEnd: 97, Empty: false},
				{Text: "\n\n\nUPDATE SalesLT.ProductModelProductDescription SET Culture = \"zh-cn\";", ByteStart: 97, ByteEnd: 168, Empty: false},
			},
		},
		{
			name:  "unicode in table names uses rune columns",
			input: "SELECT * FROM 表名; INSERT INTO 表 VALUES (1);",
			want: []Segment{
				{Text: "SELECT * FROM 表名;", ByteStart: 0, ByteEnd: 21, Empty: false},
				{Text: " INSERT INTO 表 VALUES (1);", ByteStart: 21, ByteEnd: 49, Empty: false},
			},
		},
		{
			name:  "leading newlines",
			input: "\n\nSELECT 1;",
			want: []Segment{
				{Text: "\n\nSELECT 1;", ByteStart: 0, ByteEnd: 11, Empty: false},
			},
		},
		{
			name:  "leading spaces and newlines",
			input: "\n  \n  SELECT 1;",
			want: []Segment{
				{Text: "\n  \n  SELECT 1;", ByteStart: 0, ByteEnd: 15, Empty: false},
			},
		},
		{
			name:  "multi-statement with leading whitespace",
			input: "SELECT 1;\n\n  SELECT 2;",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: "\n\n  SELECT 2;", ByteStart: 9, ByteEnd: 22, Empty: false},
			},
		},
		{
			name:  "lone semicolon preserved as empty segment",
			input: ";",
			want: []Segment{
				{Text: ";", ByteStart: 0, ByteEnd: 1, Empty: true},
			},
		},
		{
			name:  "double semicolon between statements preserved as empty segment",
			input: "SELECT 1;;SELECT 2;",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: ";", ByteStart: 9, ByteEnd: 10, Empty: true},
				{Text: "SELECT 2;", ByteStart: 10, ByteEnd: 19, Empty: false},
			},
		},
		{
			name:  "leading semicolon before WITH CTE preserved as empty segment",
			input: ";WITH cte AS (SELECT 1 AS a) SELECT a FROM cte;",
			want: []Segment{
				{Text: ";", ByteStart: 0, ByteEnd: 1, Empty: true},
				{Text: "WITH cte AS (SELECT 1 AS a) SELECT a FROM cte;", ByteStart: 1, ByteEnd: 47, Empty: false},
			},
		},
		{
			name:  "comment-only script preserved as empty segment",
			input: "-- just a comment",
			want: []Segment{
				{Text: "-- just a comment", ByteStart: 0, ByteEnd: 17, Empty: true},
			},
		},
		{
			name:  "trailing comment after valid statement preserved as empty segment",
			input: "SELECT 1; -- trailing",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: " -- trailing", ByteStart: 9, ByteEnd: 21, Empty: true},
			},
		},
		{
			name:  "semicolon inside block comment between statements is not split",
			input: "SELECT 1; /* ; */ SELECT 2;",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: " /* ; */ SELECT 2;", ByteStart: 9, ByteEnd: 27, Empty: false},
			},
		},
		{
			name:  "unterminated trailing block comment after valid statement stays non-empty",
			input: "SELECT 1; /* unterminated",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: " /* unterminated", ByteStart: 9, ByteEnd: 25, Empty: false},
			},
		},
		{
			name:  "unterminated trailing string after valid statement stays non-empty",
			input: "SELECT 1; 'unterminated",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: " 'unterminated", ByteStart: 9, ByteEnd: 23, Empty: false},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Split(tt.input)
			assertSplitInvariants(t, tt.input, got)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestSplitFallbackUnparseableScripts(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Segment
	}{
		{
			name:  "syntax error in second statement preserves positions",
			input: "SELECT 1;\nSELECT FROM",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: "\nSELECT FROM", ByteStart: 9, ByteEnd: 21, Empty: false},
			},
		},
		{
			name:  "syntax error after non-ascii string",
			input: "SELECT N'你好';\nSELECT FROM",
			want: []Segment{
				{Text: "SELECT N'你好';", ByteStart: 0, ByteEnd: 17, Empty: false},
				{Text: "\nSELECT FROM", ByteStart: 17, ByteEnd: 29, Empty: false},
			},
		},
		{
			name:  "semicolons inside single-quoted string with doubled quote and trailing backslash",
			input: `SELECT 'a;b''c\'; SELECT FROM`,
			want: []Segment{
				{Text: `SELECT 'a;b''c\';`, ByteStart: 0, ByteEnd: 17, Empty: false},
				{Text: " SELECT FROM", ByteStart: 17, ByteEnd: 29, Empty: false},
			},
		},
		{
			name:  "semicolons inside double-quoted and bracketed identifiers",
			input: `SELECT "a;""b", [c;]]d]; SELECT FROM`,
			want: []Segment{
				{Text: `SELECT "a;""b", [c;]]d];`, ByteStart: 0, ByteEnd: 24, Empty: false},
				{Text: " SELECT FROM", ByteStart: 24, ByteEnd: 36, Empty: false},
			},
		},
		{
			name:  "semicolons inside line and nested block comments",
			input: "-- comment ; ignored\nSELECT /* outer /* inner ; */ ; */ 1; SELECT FROM",
			want: []Segment{
				{Text: "-- comment ; ignored\nSELECT /* outer /* inner ; */ ; */ 1;", ByteStart: 0, ByteEnd: 58, Empty: false},
				{Text: " SELECT FROM", ByteStart: 58, ByteEnd: 70, Empty: false},
			},
		},
		{
			name:  "lone semicolons and trailing comment marked empty",
			input: "SELECT FROM;; -- trailing",
			want: []Segment{
				{Text: "SELECT FROM;", ByteStart: 0, ByteEnd: 12, Empty: false},
				{Text: ";", ByteStart: 12, ByteEnd: 13, Empty: true},
				{Text: " -- trailing", ByteStart: 13, ByteEnd: 25, Empty: true},
			},
		},
		{
			name:  "GO batch separators in unparseable script",
			input: "SELECT 1\n-- sep\nGO\nGO 2\nSELECT FROM",
			want: []Segment{
				{Text: "SELECT 1", ByteStart: 0, ByteEnd: 8, Empty: false},
				{Text: "\n-- sep\nGO", ByteStart: 8, ByteEnd: 18, Empty: true},
				{Text: "\nGO 2", ByteStart: 18, ByteEnd: 23, Empty: true},
				{Text: "\nSELECT FROM", ByteStart: 23, ByteEnd: 35, Empty: false},
			},
		},
		{
			name:  "GO immediately followed by line comment without whitespace",
			input: "SELECT 1\nGO-- comment\nGO 2-- count comment\nSELECT FROM",
			want: []Segment{
				{Text: "SELECT 1", ByteStart: 0, ByteEnd: 8, Empty: false},
				{Text: "\nGO-- comment", ByteStart: 8, ByteEnd: 21, Empty: true},
				{Text: "\nGO 2-- count comment", ByteStart: 21, ByteEnd: 42, Empty: true},
				{Text: "\nSELECT FROM", ByteStart: 42, ByteEnd: 54, Empty: false},
			},
		},
		{
			name:  "GO after a block comment on its line is not a batch separator",
			input: "SELECT 1\n/* batch */ GO\nSELECT 2 /* multi\n*/ GO 2\nSELECT FROM",
			want: []Segment{
				{Text: "SELECT 1\n/* batch */ GO\nSELECT 2 /* multi\n*/ GO 2\nSELECT FROM", ByteStart: 0, ByteEnd: 61, Empty: false},
			},
		},
		{
			name:  "GO after a lone carriage return is not a batch separator",
			input: "SELECT 1\rGO\rGO 2\rSELECT FROM",
			want: []Segment{
				{Text: "SELECT 1\rGO\rGO 2\rSELECT FROM", ByteStart: 0, ByteEnd: 28, Empty: false},
			},
		},
		{
			name:  "GO beside Unicode whitespace is not a batch separator",
			input: "SELECT 1\n\u00a0GO\u00a0\nGO\u00a02\u3000\nSELECT FROM",
			want: []Segment{
				{Text: "SELECT 1\n\u00a0GO\u00a0\nGO\u00a02\u3000\nSELECT FROM", ByteStart: 0, ByteEnd: 36, Empty: false},
			},
		},
		{
			name:  "GO followed by a multiline block comment is not a batch separator",
			input: "SELECT 1\nGO /*\n*/ SELECT FROM",
			want: []Segment{
				{Text: "SELECT 1\nGO /*\n*/ SELECT FROM", ByteStart: 0, ByteEnd: 29, Empty: false},
			},
		},
		{
			name:  "GO followed by a block comment is not a batch separator",
			input: "SELECT 1\nGO /* comment */\nGO/* tight */\nGO 2/* count */\nSELECT FROM",
			want: []Segment{
				{Text: "SELECT 1\nGO /* comment */\nGO/* tight */\nGO 2/* count */\nSELECT FROM", ByteStart: 0, ByteEnd: 67, Empty: false},
			},
		},
		{
			name:  "rejected ODBC comment opener --(* stays non-empty",
			input: "SELECT 1; --(* invalid",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: " --(* invalid", ByteStart: 9, ByteEnd: 22, Empty: false},
			},
		},
		{
			name:  "GO followed by --(* is a batch separator, and by an unclosed block comment is not",
			input: "GO--(* invalid\nGO /* unclosed",
			want: []Segment{
				{Text: "GO--(* invalid", ByteStart: 0, ByteEnd: 14, Empty: true},
				{Text: "\nGO /* unclosed", ByteStart: 14, ByteEnd: 29, Empty: false},
			},
		},
		{
			name:  "GO inside string or block comment does not split",
			input: "SELECT 'hello\nGO\nworld', /*\nGO\n*/ FROM",
			want: []Segment{
				{Text: "SELECT 'hello\nGO\nworld', /*\nGO\n*/ FROM", ByteStart: 0, ByteEnd: 38, Empty: false},
			},
		},
		{
			name:  "GO with zero count or trailing identifier is not a batch separator",
			input: "GO 0\nGO foo\nSELECT FROM",
			want: []Segment{
				{Text: "GO 0\nGO foo\nSELECT FROM", ByteStart: 0, ByteEnd: 23, Empty: false},
			},
		},
		{
			name:  "unterminated string stays non-empty",
			input: "SELECT 1; SELECT 'unterminated",
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: " SELECT 'unterminated", ByteStart: 9, ByteEnd: 30, Empty: false},
			},
		},
		{
			name:  "unterminated block comment stays non-empty",
			input: "SELECT FROM; /* unterminated",
			want: []Segment{
				{Text: "SELECT FROM;", ByteStart: 0, ByteEnd: 12, Empty: false},
				{Text: " /* unterminated", ByteStart: 12, ByteEnd: 28, Empty: false},
			},
		},
		{
			name:  "unterminated double-quoted identifier stays non-empty",
			input: `SELECT 1; SELECT "unclosed`,
			want: []Segment{
				{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
				{Text: ` SELECT "unclosed`, ByteStart: 9, ByteEnd: 26, Empty: false},
			},
		},
		{
			name:  "trailing whitespace after semicolon is omitted",
			input: "SELECT FROM;\n  \t\n",
			want: []Segment{
				{Text: "SELECT FROM;", ByteStart: 0, ByteEnd: 12, Empty: false},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify Parse fails so Split exercises the fallback path.
			_, err := Parse(tt.input)
			require.Error(t, err, "expected Parse to fail for fallback test case")

			got := Split(tt.input)
			assertSplitInvariants(t, tt.input, got)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestSplitBySemicolonDirect(t *testing.T) {
	require.Nil(t, splitBySemicolon("", 0, true))
	require.Nil(t, splitBySemicolon(" \t\r\n ", 0, true))

	// Procedure body with internal semicolons stays intact under Split (parsed).
	procSQL := procBatchSQL(true, true)
	parsedSegs := Split(procSQL)
	assertSplitInvariants(t, procSQL, parsedSegs)
	require.Len(t, parsedSegs, 3)
	require.False(t, parsedSegs[0].Empty)
	require.True(t, parsedSegs[1].Empty)
	require.False(t, parsedSegs[2].Empty)

	// CRLF around GO in lexical fallback.
	crlf := "SELECT 1\r\nGO -- sep\r\nSELECT FROM"
	got := splitBySemicolon(crlf, 0, true)
	assertSplitInvariants(t, crlf, got)
	require.Equal(t, []Segment{
		{Text: "SELECT 1", ByteStart: 0, ByteEnd: 8, Empty: false},
		{Text: "\r\nGO -- sep", ByteStart: 8, ByteEnd: 19, Empty: true},
		{Text: "\r\nSELECT FROM", ByteStart: 19, ByteEnd: 32, Empty: false},
	}, got)

	// Unterminated block comment in lexical fallback stays non-empty.
	unclosedComment := "SELECT 1; /* unterminated"
	gotComment := splitBySemicolon(unclosedComment, 0, true)
	assertSplitInvariants(t, unclosedComment, gotComment)
	require.Equal(t, []Segment{
		{Text: "SELECT 1;", ByteStart: 0, ByteEnd: 9, Empty: false},
		{Text: " /* unterminated", ByteStart: 9, ByteEnd: 25, Empty: false},
	}, gotComment)

	// A line comment ending at a lone carriage return leaves GO mid-line.
	crComment := "SELECT 1\rGO\r-- sep\rGO 2\rSELECT FROM"
	gotCR := splitBySemicolon(crComment, 0, true)
	assertSplitInvariants(t, crComment, gotCR)
	require.Equal(t, []Segment{
		{Text: crComment, ByteStart: 0, ByteEnd: 35, Empty: false},
	}, gotCR)

	// Repeated multiline block comments stay linear-time without rescanning.
	manyComments := strings.Repeat("/*\n*/", 16000) + "SELECT FROM"
	gotMany := splitBySemicolon(manyComments, 0, true)
	assertSplitInvariants(t, manyComments, gotMany)
	require.Len(t, gotMany, 1)
	require.False(t, gotMany[0].Empty)
}

func TestStatementSegments(t *testing.T) {
	for _, tt := range []struct {
		name string
		sql  string
		// texts are the statements' segments, and starts where their nodes start.
		texts  []string
		starts []int
	}{
		{"no statement", "", []string{}, nil},
		{"single statement", "SELECT 1", []string{"SELECT 1"}, []int{0}},
		{"leading whitespace", " \n\tSELECT 1", []string{" \n\tSELECT 1"}, []int{3}},
		{"two statements", "SELECT 1; SELECT 2", []string{"SELECT 1;", " SELECT 2"}, []int{0, 10}},
		{"multi-byte text", "\tSELECT N'你好'", []string{"\tSELECT N'你好'"}, []int{1}},
		{"GO batch separator", "SELECT 1\nGO\nSELECT 2", []string{"SELECT 1", "\nGO", "\nSELECT 2"}, []int{0, 9, 12}},
		{"empty statements", ";;SELECT 1", []string{";;SELECT 1"}, []int{2}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			list, err := Parse(tt.sql)
			require.NoError(t, err)
			texts := []string{}
			var starts []int
			for i, segment := range StatementSegments(tt.sql, list) {
				require.Equal(t, tt.sql[segment.ByteStart:segment.ByteEnd], segment.Text)
				texts = append(texts, segment.Text)
				starts = append(starts, ast.NodeLoc(list.Items[i]).Start)
			}
			require.Equal(t, tt.texts, texts)
			require.Equal(t, tt.starts, starts)
		})
	}
}
