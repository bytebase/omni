package deparse

import (
	"slices"
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/stretchr/testify/require"
)

// TestReads holds the objects a statement reads, of those the test names: x, y
// and z, in the database db.
func TestReads(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      []string
	}{
		{"CREATE VIEW db.v (`id` UInt64) AS SELECT id FROM db.x", []string{"x"}},
		{"CREATE VIEW db.v AS SELECT x.id, 'db.z' FROM db.`y` AS x", []string{"y"}},
		{"CREATE VIEW db.v AS SELECT ` db.x `.id FROM db.t AS ` db.x `", nil},
		{"CREATE VIEW db.v AS SELECT id FROM other.x, db.t AS t, db.y AS q", []string{"y"}},
		{"CREATE VIEW db.v AS SELECT id FROM db.t INNER JOIN db.x ON f(a, b) = c , db.y WHERE a > 1 ORDER BY a, z", []string{"x", "y"}},
		{"CREATE VIEW db.v AS SELECT id FROM (SELECT id FROM db.x UNION ALL SELECT id FROM db.y) AS s, db.z", []string{"x", "y", "z"}},
		{"CREATE VIEW db.v AS WITH q AS (SELECT id FROM x) SELECT id FROM q", []string{"x"}},
		{"CREATE VIEW db.v AS SELECT id FROM db.t WHERE id GLOBAL NOT IN (db.x) AND id IN y", []string{"x", "y"}},
		{"CREATE MATERIALIZED VIEW db.v REFRESH EVERY 1 DAY TO db.x (`id` UInt64) AS SELECT id FROM db.t", []string{"x"}},
		{"CREATE TABLE db.v (`id` UInt64 DEFAULT dictGet('db.x', 'z', id), `n` String ALIAS dictGetOrNull(db.y, 'n', id)) ENGINE = MergeTree", []string{"x", "y"}},
		{"CREATE TABLE db.v (`id` UInt64) COMMENT 'z' ENGINE = Dictionary('db.x')", []string{"x"}},
		{"CREATE TABLE db.v (`id` UInt64) ENGINE = Dictionary('other.x')", nil},
		{"CREATE VIEW db.v AS SELECT joinGet('db.x', 'n', id) FROM dictionary('y')", []string{"x", "y"}},
		{"CREATE DICTIONARY db.v (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'x' DB 'db')) LAYOUT(FLAT())", []string{"x"}},
		{"CREATE DICTIONARY db.v (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'x' DB 'other')) LAYOUT(FLAT())", nil},
		{"CREATE DICTIONARY db.v (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(HOST 'other.example.com' PORT 9000 TABLE 'x')) LAYOUT(FLAT())", nil},
		{"CREATE DICTIONARY db.v (`id` UInt64) PRIMARY KEY id SOURCE(MYSQL(TABLE 'x' QUERY 'SELECT id FROM db.y')) LAYOUT(FLAT())", nil},
		{"CREATE DICTIONARY db.v (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(INVALIDATE_QUERY 'SELECT 1 FROM db.z' QUERY 'SELECT id FROM db.y WHERE n = \\'db.x\\'')) LAYOUT(FLAT())", []string{"y"}},
		{"SELECT id FROM db.x WHERE a = 'unterminated", []string{"x"}},
		{"SELECT id FROM", nil},
	} {
		var got []string
		for _, name := range reads(tc.statement, "db") {
			if slices.Contains([]string{"x", "y", "z"}, name) {
				got = append(got, name)
			}
		}
		slices.Sort(got)
		require.Equal(t, tc.want, slices.Compact(got), tc.statement)
	}
}

// TestOrderObjectsInACycle writes every object of a reference cycle, and what
// reads the cycle after it.
func TestOrderObjectsInACycle(t *testing.T) {
	var names []string
	for _, o := range orderObjects(&metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{
				{Name: "a_mv", Engine: "MaterializedView", Clickhouse: &metadatapb.ClickHouseTableMetadata{MaterializedView: &metadatapb.ClickHouseMaterializedViewMetadata{Target: "db.t", Query: "SELECT id FROM db.b"}}},
				{Name: "t", Engine: "MergeTree", SortingKeys: []string{"tuple()"}, Clickhouse: &metadatapb.ClickHouseTableMetadata{}},
			},
			Views: []*metadatapb.ViewMetadata{
				{Name: "a", Definition: "SELECT id FROM db.b"},
				{Name: "b", Definition: "SELECT id FROM db.a"},
			},
		}},
	}) {
		names = append(names, o.name())
	}
	require.Equal(t, []string{"t", "a", "b", "a_mv"}, names)
}
