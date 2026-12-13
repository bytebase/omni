package completion

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/dynamodb/catalog"
	"github.com/bytebase/omni/metadata"
)

func TestComplete(t *testing.T) {
	cat := catalog.New()
	cat.AddTable("Music")
	cat.AddTable("Albums")
	cat.AddTable("Artists")

	tests := []struct {
		name       string
		input      string
		pos        int
		wantTables []string // expected table candidates
		wantMinKW  int      // minimum keyword candidates expected
	}{
		{
			name:       "after_from_empty",
			input:      "SELECT * FROM ",
			pos:        14,
			wantTables: []string{"Albums", "Artists", "Music"},
		},
		{
			name:       "after_from_prefix",
			input:      "SELECT * FROM M",
			pos:        15,
			wantTables: []string{"Music"},
		},
		{
			name:       "after_select_keyword",
			input:      "SEL",
			pos:        3,
			wantTables: nil,
			wantMinKW:  1, // at least SELECT
		},
		{
			name:      "empty_input",
			input:     "",
			pos:       0,
			wantMinKW: 10, // many keywords
		},
		{
			name:       "after_join",
			input:      "SELECT * FROM Music JOIN ",
			pos:        25,
			wantTables: []string{"Albums", "Artists", "Music"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			candidates := complete(tc.input, tc.pos, cat)

			// Check table candidates
			if tc.wantTables != nil {
				var gotTables []string
				for _, c := range candidates {
					if c.Type == analysis.CandidateTable {
						gotTables = append(gotTables, c.Text)
					}
				}
				if len(gotTables) != len(tc.wantTables) {
					t.Errorf("table candidates = %v, want %v", gotTables, tc.wantTables)
				}
			}

			// Check minimum keyword count
			if tc.wantMinKW > 0 {
				kwCount := 0
				for _, c := range candidates {
					if c.Type == analysis.CandidateKeyword {
						kwCount++
					}
				}
				if kwCount < tc.wantMinKW {
					t.Errorf("keyword count = %d, want >= %d", kwCount, tc.wantMinKW)
				}
			}
		})
	}
}

// TestCompletePositionOutOfRange is a negative test guarding against a slice
// panic when the caller passes a cursor position past the end of the input.
// Complete() is exported, so it must clamp internally rather than rely on a
// caller-side clamp. extractPrefix() already clamps pos, but Complete() used
// the original unclamped pos when slicing input[:pos-len(prefix)], which
// panicked with "slice bounds out of range" for any pos > len(input).
//
// Spec note (oracle = generated ANTLR PartiQL lexer, truth2): tokenizing
// "SELECT * FROM " yields "... FROM WS EOF" — no partial identifier follows
// FROM — so a cursor at/after the end is equivalent to a cursor at the end:
// prefix is empty and the context is FROM, so tables are suggested.
func TestCompletePositionOutOfRange(t *testing.T) {
	cat := catalog.New()
	cat.AddTable("Music")
	cat.AddTable("Albums")
	cat.AddTable("Artists")

	cases := []struct {
		name  string
		input string
		pos   int
	}{
		{name: "from_context_far_past_end", input: "SELECT * FROM ", pos: 100},
		{name: "from_context_one_past_end", input: "SELECT * FROM ", pos: len("SELECT * FROM ") + 1},
		{name: "with_prefix_past_end", input: "SELECT * FROM M", pos: 100},
		{name: "empty_input_past_end", input: "", pos: 5},
		{name: "huge_positive_offset", input: "SELECT", pos: 1 << 30},
		{name: "negative_offset", input: "SELECT", pos: -3},
		{name: "negative_offset_empty_input", input: "", pos: -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Complete(%q, %d) panicked: %v", tc.input, tc.pos, r)
				}
			}()
			_ = complete(tc.input, tc.pos, cat)
		})
	}

	// Beyond "does not panic": a cursor past the end of "SELECT * FROM "
	// must behave exactly like a cursor at the end — FROM context, all tables
	// suggested, empty prefix.
	atEnd := complete("SELECT * FROM ", len("SELECT * FROM "), cat)
	pastEnd := complete("SELECT * FROM ", 100, cat)
	if !equalCandidates(atEnd, pastEnd) {
		t.Fatalf("past-end completion differs from at-end completion:\n at-end = %v\n past-end = %v", atEnd, pastEnd)
	}
	if countType(pastEnd, analysis.CandidateTable) != 3 {
		t.Errorf("past-end FROM context: table candidates = %d, want 3", countType(pastEnd, analysis.CandidateTable))
	}
}

// TestKeywordsNoDuplicates guards against duplicate entries in the keyword
// candidate list. "NOT" was listed twice; it is a single PartiQL keyword
// (oracle: PartiQLLexer.g4 -> `NOT: 'NOT';`, truth2), so it must appear in
// completion output exactly once.
func TestKeywordsNoDuplicates(t *testing.T) {
	seen := map[string]int{}
	for _, kw := range keywords {
		seen[kw]++
	}
	for kw, n := range seen {
		if n > 1 {
			t.Errorf("keyword %q appears %d times in keywords list, want exactly 1", kw, n)
		}
	}
	if seen["NOT"] != 1 {
		t.Errorf("keyword %q appears %d times, want 1", "NOT", seen["NOT"])
	}

	// And the dedup must surface through Complete(): "NOT" must be emitted
	// once for an input where it matches as a prefix.
	cat := catalog.New()
	got := complete("NO", len("NO"), cat)
	notCount := 0
	for _, c := range got {
		if c.Type == analysis.CandidateKeyword && c.Text == "NOT" {
			notCount++
		}
	}
	if notCount != 1 {
		t.Errorf("Complete(\"NO\") emitted NOT %d times, want 1", notCount)
	}
}

func equalCandidates(a, b []analysis.Candidate) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func countType(cs []analysis.Candidate, typ analysis.CandidateType) int {
	n := 0
	for _, c := range cs {
		if c.Type == typ {
			n++
		}
	}
	return n
}

func TestCompleteWithMetadataColumns(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{
		Name: "xx-ap-east-1",
		Schemas: []*metadata.SchemaMetadata{
			{
				Name: "",
				Tables: []*metadata.TableMetadata{
					{
						Name: "Music",
						Columns: []*metadata.ColumnMetadata{
							{Name: "Artist"},
							{Name: "SongTitle"},
						},
					},
					{
						Name: "Album",
						Columns: []*metadata.ColumnMetadata{
							{Name: "AlbumId"},
							{Name: "Title"},
						},
					},
					{
						Name: "order",
						Columns: []*metadata.ColumnMetadata{
							{Name: "OrderId"},
						},
					},
				},
			},
		},
	}

	cat := catalog.New()
	cat.LoadMetadata(meta)

	tests := []struct {
		name     string
		input    string
		cat      *catalog.Catalog
		wantCols []string
		wantTabs []string
	}{
		{
			name:     "select item from table",
			input:    "SELECT | FROM Music",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "select item with prefix",
			input:    "SELECT Ar| FROM Music",
			cat:      cat,
			wantCols: []string{"Artist"},
		},
		{
			name:     "where clause columns",
			input:    "SELECT * FROM Music WHERE |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "having clause columns",
			input:    "SELECT Artist FROM Music GROUP BY Artist HAVING |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "order by clause columns",
			input:    "SELECT * FROM Music ORDER BY |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "update set columns",
			input:    "UPDATE Music SET |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "comma separated tables",
			input:    "SELECT | FROM Music,Album",
			cat:      cat,
			wantCols: []string{"AlbumId", "Artist", "SongTitle", "Title"},
		},
		{
			name:     "aliased table with comment",
			input:    "SELECT | FROM Music AS m /* music */",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "quoted keyword table name",
			input:    `SELECT | FROM "order"`,
			cat:      cat,
			wantCols: []string{"OrderId"},
		},
		{
			name:     "multi statement semicolon isolation",
			input:    "SELECT * FROM Album; SELECT | FROM Music",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "semicolon inside string literal",
			input:    "SELECT | FROM Music WHERE Artist = 'a;b'",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "no from clause falls back to all tables",
			input:    "SELECT |",
			cat:      cat,
			wantCols: []string{"AlbumId", "Artist", "OrderId", "SongTitle", "Title"},
		},
		{
			name:     "from clause offers tables not columns",
			input:    "SELECT * FROM |",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{"Album", "Music", "order"},
		},
		{
			name:     "nil catalog derives tables and columns from metadata",
			input:    "SELECT * FROM |",
			cat:      nil,
			wantCols: nil,
			wantTabs: []string{"Album", "Music", "order"},
		},
		{
			name:     "nil catalog resolves columns from metadata",
			input:    "SELECT | FROM Music",
			cat:      nil,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "qualified alias restricts columns to that table",
			input:    "SELECT m.| FROM Music m, Album a",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "nested subquery does not leak table into outer query",
			input:    "SELECT | FROM Album WHERE EXISTS (SELECT 1 FROM Music)",
			cat:      cat,
			wantCols: []string{"AlbumId", "Title"},
		},
		{
			name:     "string literal FROM does not suppress column completion",
			input:    "SELECT * FROM Music WHERE Artist = 'FROM' |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "cursor immediately after semicolon starts new statement",
			input:    "SELECT * FROM Music WHERE Artist;|",
			cat:      cat,
			wantCols: nil,
		},
		{
			name:     "expression parentheses keep outer FROM scope",
			input:    "SELECT (|) FROM Music",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "string literal FROM Album does not leak Album columns",
			input:    "SELECT | FROM Music WHERE Artist = 'x FROM Album WHERE y'",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "correlated subquery resolves outer qualified alias",
			input:    "SELECT * FROM Album a WHERE EXISTS (SELECT 1 FROM Music m WHERE a.|)",
			cat:      cat,
			wantCols: []string{"AlbumId", "Title"},
		},
		{
			name:     "block comment containing subquery does not hijack scope",
			input:    "SELECT | FROM Music WHERE Artist = 'a' /* (SELECT 1 FROM Album */",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "line comment containing subquery does not hijack scope",
			input:    "SELECT | FROM Music -- (SELECT 1 FROM Album\nWHERE Artist = 'a'",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "parenthesized table in FROM resolves table columns",
			input:    "SELECT m.| FROM (Music) m",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "parenthesized subquery in FROM projects only selected columns",
			input:    "SELECT m.| FROM (SELECT Artist AS performer FROM Music) m",
			cat:      cat,
			wantCols: []string{"performer"},
		},
		{
			name:     "parenthesized star subquery in FROM expands inner table columns",
			input:    "SELECT m.| FROM (SELECT * FROM Music) m",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "expression FROM inside TRIM does not suggest tables or suppress columns",
			input:    "SELECT TRIM(' ' FROM |) FROM Music",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "expression FROM inside SUBSTRING does not suppress later select-list columns",
			input:    "SELECT SUBSTRING(Artist FROM 1 FOR 3), | FROM Music",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "expression FROM inside WHERE expression keeps column context",
			input:    "SELECT * FROM Music WHERE SUBSTRING(Artist FROM |)",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "derived select expression without alias does not emit operand as column",
			input:    "SELECT s.| FROM (SELECT c1 + c2 FROM Music) s",
			cat:      cat,
			wantCols: nil,
		},
		{
			name:     "set operation isolates first arm sources",
			input:    "SELECT | FROM Music UNION SELECT * FROM Album",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "set operation isolates second arm sources",
			input:    "SELECT * FROM Music UNION ALL SELECT | FROM Album",
			cat:      cat,
			wantCols: []string{"AlbumId", "Title"},
		},
		{
			name:     "quoted table name preserves case",
			input:    `SELECT | FROM "music"`,
			cat:      cat,
			wantCols: nil,
		},
		{
			name:     "collection literal commas stay inside select item",
			input:    "SELECT s.| FROM (SELECT [1, 2] AS vals, {'a': 1, 'b': 2} AS doc FROM Music) s",
			cat:      cat,
			wantCols: []string{"doc", "vals"},
		},
		{
			name:     "unfinished quoted table name keeps FROM context",
			input:    `SELECT * FROM "Mu|`,
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{"Music"},
		},
		{
			name:     "UPDATE target offers table candidates",
			input:    "UPDATE | SET Artist = 'a'",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{"Album", "Music", "order"},
		},
		{
			name:     "RETURNING expressions offer target table columns",
			input:    "INSERT INTO Music VALUE {'Artist': 'x'} RETURNING MODIFIED NEW |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "DELETE RETURNING offers target table columns",
			input:    "DELETE FROM Music RETURNING ALL OLD |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "quoted qualifier alias requires exact case match",
			input:    `SELECT "M".| FROM Music AS "m"`,
			cat:      cat,
			wantCols: nil,
		},
		{
			name:     "correlated subquery includes outer columns for unqualified completion",
			input:    "SELECT * FROM Album a WHERE EXISTS (SELECT | FROM Music m)",
			cat:      cat,
			wantCols: []string{"AlbumId", "Artist", "SongTitle", "Title"},
		},
		{
			name:     "deeply nested derived sources resolve inner columns beyond depth 4",
			input:    "SELECT s.| FROM (SELECT * FROM (SELECT * FROM (SELECT * FROM (SELECT * FROM (SELECT * FROM Music))))) s",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "FROM-list comma offers table names",
			input:    "SELECT * FROM Music, |",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{"Album", "Music", "order"},
		},
		{
			name:     "quoted wildcard qualifier expands matching alias",
			input:    `SELECT s.| FROM (SELECT "m".* FROM Music AS "m") s`,
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "mismatched quoted wildcard qualifier yields no columns",
			input:    `SELECT s.| FROM (SELECT "M".* FROM Music AS "m") s`,
			cat:      cat,
			wantCols: nil,
		},
		{
			name:     "unfinished block comment suppresses table suggestions",
			input:    "SELECT * FROM /* |",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{},
		},
		{
			name:     "SELECT VALUE subquery does not invent attribute name",
			input:    "SELECT s.| FROM (SELECT VALUE m.Artist FROM Music AS m) AS s",
			cat:      cat,
			wantCols: nil,
		},
		{
			name:     "unfinished single-quoted literal suppresses column completion",
			input:    "SELECT * FROM Music WHERE Artist = 'Ar|",
			cat:      cat,
			wantCols: nil,
		},
		{
			name:     "quoted column prefix preserves preceding table qualifier",
			input:    `SELECT m."S| FROM Music m, Album a`,
			cat:      cat,
			wantCols: []string{"SongTitle"},
		},
		{
			name:     "PIVOT value and AT key expressions suggest FROM columns",
			input:    "PIVOT | AT key FROM Music",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "PIVOT AT key expression suggests FROM columns",
			input:    "PIVOT Artist AT | FROM Music",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "LET binding expression suggests FROM columns",
			input:    "SELECT * FROM Music LET | AS title",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "second LET binding does not suggest tables after comma",
			input:    "SELECT * FROM Music LET Artist AS a, |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "SELECT wildcard with EXCLUDE removes excluded column from derived tuple",
			input:    "SELECT s.| FROM (SELECT * EXCLUDE m.Artist FROM Music m) s",
			cat:      cat,
			wantCols: []string{"SongTitle"},
		},
		{
			name:     "UPDATE REMOVE targets suggest table columns",
			input:    "UPDATE Music REMOVE |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "FROM REMOVE targets suggest table columns",
			input:    "FROM Music REMOVE |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "ON CONFLICT DO UPDATE does not suggest tables",
			input:    "INSERT INTO Music VALUE {'Artist': 'x'} ON CONFLICT DO UPDATE |",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{},
		},
		{
			name:     "CREATE INDEX ON suggests tables instead of columns",
			input:    "CREATE INDEX ON |",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{"Album", "Music", "order"},
		},
		{
			name:     "DROP INDEX idx ON suggests tables instead of columns",
			input:    "DROP INDEX idx ON |",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{"Album", "Music", "order"},
		},
		{
			name:     "CREATE INDEX path list suggests target table columns",
			input:    "CREATE INDEX ON Music (|)",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "CREATE INDEX path list after comma suggests target table columns",
			input:    "CREATE INDEX ON Music (Artist, |)",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "DROP TABLE suggests existing catalog tables",
			input:    "DROP TABLE |",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{"Album", "Music", "order"},
		},
		{
			name:     "CREATE TABLE does not suggest existing catalog tables",
			input:    "CREATE TABLE |",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{},
		},
		{
			name:     "UNPIVOT operand in FROM list suggests preceding table columns",
			input:    "SELECT * FROM Music m, UNPIVOT | AS v",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "conflict target list suggests INSERT INTO table columns",
			input:    "INSERT INTO Music VALUE {'Artist': 'x'} ON CONFLICT (|) DO NOTHING",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "FROM-scoped DML payload expression suggests FROM source columns only",
			input:    "FROM Music INSERT INTO Album |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "quoted concatenation expression does not fabricate output alias after dot token",
			input:    `SELECT s.| FROM (SELECT "m"."Artist" || "m"."SongTitle" FROM Music AS "m") s`,
			cat:      cat,
			wantCols: nil,
		},
		{
			name:     "LIMIT and OFFSET clauses suggest source columns",
			input:    "SELECT * FROM Music LIMIT |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "OFFSET clause suggests source columns",
			input:    "SELECT * FROM Music OFFSET |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "block comment containing /* closes at first */",
			input:    "SELECT * FROM Music /* text /* marker */ WHERE |",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
			wantTabs: []string{},
		},
		{
			name:     "qualified wildcard with whitespace expands derived columns",
			input:    "SELECT s.| FROM (SELECT m . * FROM Music m) s",
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "quoted qualified wildcard with whitespace expands derived columns",
			input:    `SELECT s.| FROM (SELECT "m" . * FROM Music AS "m") s`,
			cat:      cat,
			wantCols: []string{"Artist", "SongTitle"},
		},
		{
			name:     "multi-statement FROM completion with trailing statement on next line",
			input:    "select count(1) from t1 where id; SELECT * FROM |\nselect * from QRTZ_J0B_DETAILS qjd where J0B_NAME like '%gray';",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{"Album", "Music", "order"},
		},
		{
			name:     "leading operator before SELECT does not suggest tables or columns",
			input:    "-| SELECT * FROM Music SELECT * FROM ",
			cat:      cat,
			wantCols: nil,
			wantTabs: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, pos := splitMarker(t, tc.input)
			got := completeWithMetadata(sql, pos, tc.cat, meta)

			var gotCols, gotTabs []string
			for _, c := range got {
				switch c.Type {
				case analysis.CandidateColumn:
					gotCols = append(gotCols, c.Text)
				case analysis.CandidateTable:
					gotTabs = append(gotTabs, c.Text)
				}
			}
			if !equalStringSlices(gotCols, tc.wantCols) {
				t.Errorf("columns = %v, want %v", gotCols, tc.wantCols)
			}
			if tc.wantTabs != nil && !equalStringSlices(gotTabs, tc.wantTabs) {
				t.Errorf("tables = %v, want %v", gotTabs, tc.wantTabs)
			}
		})
	}
}

func TestCompleteKeywordSuppressionAndQuotedPunctuationPrefix(t *testing.T) {
	cat := catalog.New()
	meta := &metadata.DatabaseSchemaMetadata{
		Schemas: []*metadata.SchemaMetadata{
			{
				Tables: []*metadata.TableMetadata{
					{
						Name: "Order-Items",
						Columns: []*metadata.ColumnMetadata{
							{Name: "Item-Code", Type: "STRING"},
						},
					},
					{
						Name: "ItemMaster",
						Columns: []*metadata.ColumnMetadata{
							{Name: "Id", Type: "STRING"},
						},
					},
				},
			},
		},
	}

	for _, suppressed := range []string{
		"SELECT * FROM \"Order-Items\" -- SEL|",
		"SELECT * FROM \"Order-Items\" /* SEL|",
		"SELECT * FROM \"Order-Items\" WHERE \"Item-Code\" = 'SEL|",
		"SELECT * FROM \"Order-Items\" WHERE \"Item-Code\" = `SEL|",
	} {
		sql, pos := splitMarker(t, suppressed)
		if got := completeWithMetadata(sql, pos, cat, meta); len(got) != 0 {
			t.Errorf("%q: expected zero candidates (including keywords), got %v", suppressed, got)
		}
	}

	hasCandidate := func(cs []analysis.Candidate, text string, typ analysis.CandidateType) bool {
		for _, c := range cs {
			if c.Text == text && c.Type == typ {
				return true
			}
		}
		return false
	}

	sqlTab, posTab := splitMarker(t, `SELECT * FROM "Order-I|`)
	gotTab := completeWithMetadata(sqlTab, posTab, cat, meta)
	if !hasCandidate(gotTab, "Order-Items", analysis.CandidateTable) {
		t.Errorf(`expected "Order-Items" for quoted prefix "Order-I, got %v`, gotTab)
	}
	if hasCandidate(gotTab, "ItemMaster", analysis.CandidateTable) {
		t.Errorf(`did not expect ItemMaster for quoted prefix "Order-I, got %v`, gotTab)
	}

	sqlCol, posCol := splitMarker(t, `SELECT "Item-C| FROM "Order-Items"`)
	gotCol := completeWithMetadata(sqlCol, posCol, cat, meta)
	if !hasCandidate(gotCol, "Item-Code", analysis.CandidateColumn) {
		t.Errorf(`expected "Item-Code" for quoted column prefix "Item-C, got %v`, gotCol)
	}

	sqlExcl, posExcl := splitMarker(t, "INSERT INTO ItemMaster VALUE {'Id': '1'} ON CONFLICT DO UPDATE |")
	gotExcl := completeWithMetadata(sqlExcl, posExcl, cat, meta)
	if !hasCandidate(gotExcl, "EXCLUDED", analysis.CandidateKeyword) {
		t.Errorf("expected EXCLUDED keyword after ON CONFLICT DO UPDATE, got %v", gotExcl)
	}
	if countType(gotExcl, analysis.CandidateTable) != 0 {
		t.Errorf("did not expect tables after ON CONFLICT DO UPDATE, got %v", gotExcl)
	}

	var deepPrefix, deepSuffix string
	for range 200 {
		deepPrefix += "SELECT * FROM ("
		deepSuffix += ") s"
	}
	deepSQL := deepPrefix + "SELECT * FROM ItemMaster" + deepSuffix
	deepQuery := "SELECT r.| FROM (" + deepSQL + ") r"
	if got := completeWithMetadata(deepQuery, len("SELECT r."), cat, meta); got == nil {
		t.Fatalf("expected non-nil bounded completion result for deeply nested derived query")
	}
}

func TestCompleteNilCatalogDoesNotPanic(t *testing.T) {
	got := complete("SELECT * FROM ", 14, nil)
	if countType(got, analysis.CandidateTable) != 0 {
		t.Errorf("expected no tables for nil catalog, got %v", got)
	}
	if countType(got, analysis.CandidateKeyword) == 0 {
		t.Errorf("expected keyword candidates for nil catalog")
	}
}

func TestCandidateTypePopulated(t *testing.T) {
	cat := catalog.New()
	cat.AddTable("Music")
	meta := &metadata.DatabaseSchemaMetadata{
		Schemas: []*metadata.SchemaMetadata{
			{
				Tables: []*metadata.TableMetadata{
					{
						Name: "Music",
						Columns: []*metadata.ColumnMetadata{
							{Name: "Artist"},
						},
					},
				},
			},
		},
	}

	sqlTab, posTab := splitMarker(t, "SELECT * FROM |")
	gotTab := completeWithMetadata(sqlTab, posTab, cat, meta)
	sawTable, sawKeyword := false, false
	for _, c := range gotTab {
		if c.Text == "Music" && c.Type == analysis.CandidateTable {
			sawTable = true
		}
		if c.Text == "SELECT" && c.Type == analysis.CandidateKeyword {
			sawKeyword = true
		}
	}
	if !sawTable || !sawKeyword {
		t.Fatalf("expected table and keyword candidates, sawTable=%v sawKeyword=%v", sawTable, sawKeyword)
	}

	sqlCol, posCol := splitMarker(t, "SELECT | FROM Music")
	gotCol := completeWithMetadata(sqlCol, posCol, cat, meta)
	sawCol := false
	for _, c := range gotCol {
		if c.Text == "Artist" && c.Type == analysis.CandidateColumn {
			sawCol = true
		}
	}
	if !sawCol {
		t.Fatalf("expected column candidate Artist with CandidateColumn type")
	}
}

func splitMarker(t *testing.T, input string) (string, int) {
	t.Helper()
	for i := 0; i < len(input); i++ {
		if input[i] == '|' {
			return input[:i] + input[i+1:], i
		}
	}
	t.Fatalf("missing '|' marker in %q", input)
	return "", 0
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
