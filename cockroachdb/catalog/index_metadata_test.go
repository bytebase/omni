package catalog

import (
	"testing"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestIndexStatement holds an index's parts to the CREATE INDEX they come from,
// read as the sync reads it and from the statement an older sync stored.
func TestIndexStatement(t *testing.T) {
	for _, tt := range []struct {
		statement string
		want      *metadatapb.IndexMetadata
	}{
		{
			`CREATE UNIQUE INDEX "I x" ON s.t (a ASC, "B" DESC) STORING (c, "D")`,
			&metadatapb.IndexMetadata{Visible: true, Unique: true, Type: "btree", Expressions: []string{"a", `"B"`}, Descending: []bool{false, true}, StoringColumns: []string{"c", "D"}},
		},
		{
			`CREATE INDEX "I x" ON s.t (lower(a) DESC, (a + 1) ASC) WHERE b != ' WHERE '`,
			&metadatapb.IndexMetadata{Visible: true, Type: "btree", Expressions: []string{"lower(a)", "a + 1"}, Descending: []bool{true, false}, Predicate: "b != ' WHERE '"},
		},
		{
			`CREATE INVERTED INDEX "I x" ON s.t (a ASC, b gin_trgm_ops)`,
			&metadatapb.IndexMetadata{Visible: true, Type: "gin", Expressions: []string{"a", "b"}, Descending: []bool{false, false}, OpclassNames: []string{"", "gin_trgm_ops"}, OpclassDefaults: []bool{true, false}},
		},
		{
			`CREATE VECTOR INDEX "I x" ON s.t (a ASC, b vector_cosine_ops) WITH ('build_beam_size' = 16)`,
			&metadatapb.IndexMetadata{Visible: true, Type: "cspann", Expressions: []string{"a", "b"}, Descending: []bool{false, false}, OpclassNames: []string{"", "vector_cosine_ops"}, OpclassDefaults: []bool{true, false}, Options: []string{"build_beam_size=16"}},
		},
		{
			`CREATE INDEX "I x" ON s.t (a ASC) USING HASH WITH ('bucket_count' = 8) NOT VISIBLE`,
			&metadatapb.IndexMetadata{Type: "btree", Expressions: []string{"a"}, Descending: []bool{false}, Options: []string{"bucket_count=8"}, Clauses: []string{"USING HASH", "NOT VISIBLE"}},
		},
		{
			`CREATE INDEX "I x" ON s.t (a ASC) USING HASH STORING (b) WITH ('bucket_count' = 4) WHERE b > 0 VISIBILITY 0.50`,
			&metadatapb.IndexMetadata{Visible: true, Type: "btree", Expressions: []string{"a"}, Descending: []bool{false}, StoringColumns: []string{"b"}, Predicate: "b > 0", Options: []string{"bucket_count=4"}, Clauses: []string{"USING HASH", "VISIBILITY 0.50"}},
		},
		{
			`CREATE INDEX "I x" ON s.t (a ASC) PARTITION BY LIST (a) (PARTITION one VALUES IN (1)) VISIBILITY 0.25`,
			&metadatapb.IndexMetadata{Visible: true, Type: "btree", Expressions: []string{"a"}, Descending: []bool{false}, Clauses: []string{"PARTITION BY LIST (a) (PARTITION one VALUES IN (1))", "VISIBILITY 0.25"}},
		},
	} {
		stmt, err := parseOne(tt.statement)
		require.NoError(t, err)
		index := &metadatapb.IndexMetadata{Name: "I x"}
		SetIndexParts(index, stmt.(*tree.CreateIndex))
		tt.want.Name = "I x"
		require.True(t, proto.Equal(tt.want, index), "want %v\ngot  %v", tt.want, index)
		require.Equal(t, tt.statement, indexStatement("s", "t", index))
		old := &metadatapb.IndexMetadata{Name: "I x", Unique: index.Unique, Expressions: index.Expressions, Descending: index.Descending, Definition: tt.statement}
		require.Equal(t, tt.statement, indexStatement("s", "t", old))
		require.Equal(t, indexKey("s", "t", index, nil), indexKey("s", "t", old, nil))
	}
}
