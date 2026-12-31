package analysis

import (
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/metadata"
)

func TestViewParts(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       *metadata.ViewMetadata
		statement  string
	}{
		{
			name:      "query alone",
			text:      "CREATE VIEW v AS SELECT 1 AS a;",
			want:      &metadata.ViewMetadata{Definition: "SELECT 1 AS a"},
			statement: "CREATE VIEW [s].[v]\nAS\nSELECT 1 AS a",
		},
		{
			name: "every clause",
			text: "-- the header\r\ncreate   view [s].[old name] ([a], \"b]c\", [AS]) with view_metadata, SchemaBinding as\n-- the query\nWITH c AS (SELECT 1 x, 2 y, 3 z) SELECT x, y, z FROM c WITH CHECK OPTION ; -- done",
			want: &metadata.ViewMetadata{
				Definition:   "-- the query\nWITH c AS (SELECT 1 x, 2 y, 3 z) SELECT x, y, z FROM c -- done",
				Columns:      []*metadata.ColumnMetadata{{Name: "a", Position: 1}, {Name: "b]c", Position: 2}, {Name: "AS", Position: 3}},
				ListsColumns: true,
				Clauses:      []string{"WITH VIEW_METADATA, SCHEMABINDING"},
				CheckOption:  "CASCADED",
			},
			statement: "CREATE VIEW [s].[v] ([a], [b]]c], [AS])\nWITH VIEW_METADATA, SCHEMABINDING\nAS\n-- the query\nWITH c AS (SELECT 1 x, 2 y, 3 z) SELECT x, y, z FROM c -- done\nWITH CHECK OPTION",
		},
		{
			name:      "names that are keywords",
			text:      "CREATE VIEW [with].[as] ([with], [check]) AS (SELECT [option], ';' FROM [view])",
			want:      &metadata.ViewMetadata{Definition: "(SELECT [option], ';' FROM [view])", Columns: []*metadata.ColumnMetadata{{Name: "with", Position: 1}, {Name: "check", Position: 2}}, ListsColumns: true},
			statement: "CREATE VIEW [s].[v] ([with], [check])\nAS\n(SELECT [option], ';' FROM [view])",
		},
		{
			name:      "ALTER and CREATE OR ALTER",
			text:      "CREATE OR ALTER VIEW dbo.v AS SELECT 1 a",
			want:      &metadata.ViewMetadata{Definition: "SELECT 1 a"},
			statement: "CREATE VIEW [s].[v]\nAS\nSELECT 1 a",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ViewParts(tc.text)
			if !ok || !proto.Equal(got, tc.want) {
				t.Fatalf("ViewParts = %s, %v, want %s", protojson.Format(got), ok, protojson.Format(tc.want))
			}
			got.Name = "v"
			if statement := ViewStatement("s", got); statement != tc.statement {
				t.Errorf("ViewStatement = %q, want %q", statement, tc.statement)
			}
			// The form an older sync stored gives the same statement.
			if statement := ViewStatement("s", &metadata.ViewMetadata{Name: "v", Definition: tc.text}); statement != tc.statement {
				t.Errorf("ViewStatement of the whole text = %q, want %q", statement, tc.statement)
			}
			again, ok := ViewParts(tc.statement)
			if !ok {
				t.Fatal("the statement is not a view's")
			}
			again.Name = "v"
			if !proto.Equal(again, got) {
				t.Errorf("ViewParts of the statement = %s, want %s", protojson.Format(again), protojson.Format(got))
			}
		})
	}
	for _, text := range []string{"", "SELECT 1", "WITH c AS (SELECT 1 a) SELECT a FROM c", "CREATE TABLE t (a int)", "CREATE VIEW v", "CREATE VIEW v AS", "/* Definition of view s.v is encrypted. */"} {
		if got, ok := ViewParts(text); ok {
			t.Errorf("ViewParts(%q) = %s", text, protojson.Format(got))
		}
	}
	// The definition of an encrypted view is a comment, which is written as it is.
	encrypted := &metadata.ViewMetadata{Name: "v", Definition: "/* Definition of view s.v is encrypted. */", Clauses: []string{"WITH ENCRYPTION, SCHEMABINDING"}}
	if got := ViewStatement("s", encrypted); got != encrypted.Definition || !IsSchemaBound(encrypted) {
		t.Errorf("encrypted view = %q, schema-bound %v", got, IsSchemaBound(encrypted))
	}
}

// TestViewStatementListsColumns writes the names of a synced view's columns only
// where its statement lists them. SQL Server refuses a list for a SELECT * view
// that is older than a column of its table.
func TestViewStatementListsColumns(t *testing.T) {
	view := &metadata.ViewMetadata{Name: "v", Definition: "SELECT * FROM t", Columns: []*metadata.ColumnMetadata{{Name: "a", Type: "int"}, {Name: "b", Type: "int"}}}
	if got, want := ViewStatement("s", view), "CREATE VIEW [s].[v]\nAS\nSELECT * FROM t"; got != want {
		t.Errorf("ViewStatement = %q, want %q", got, want)
	}
	view.ListsColumns = true
	if got, want := ViewStatement("s", view), "CREATE VIEW [s].[v] ([a], [b])\nAS\nSELECT * FROM t"; got != want {
		t.Errorf("ViewStatement = %q, want %q", got, want)
	}
}
