package driver

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestReadLayoutRefuses holds a statement with something readLayout does not
// know to an error: a clause it dropped, a dump would leave out unnoticed.
// TestDumpRestores holds what it does know to the server.
func TestReadLayoutRefuses(t *testing.T) {
	for _, statement := range []string{
		"",
		"ATTACH TABLE db.t (`a` UInt8) ENGINE = Memory",
		"CREATE TABLE",
		"CREATE TABLE db.t (`a` UInt8",
		"CREATE TABLE db.t (`a` UInt8, FOREIGN KEY (a)) ENGINE = Memory",
		"CREATE TABLE db.t (`a` UInt8, CONSTRAINT c SUPPOSE a > 0) ENGINE = Memory",
		"CREATE TABLE db.t (`a` UInt8, INDEX i a GRANULARITY 1) ENGINE = Memory",
		"CREATE TABLE db.t (`a` UInt8) SHARDED BY a ENGINE = Memory",
		"CREATE TABLE db.t (`a` UInt8) ENGINE = Memory QUOTA 3",
		"CREATE TABLE db.t (`a` UInt8) ENGINE = Memory SETTINGS a",
		"CREATE TABLE db.t (`a` UInt8) ENGINE = Memory LAYOUT(FLAT())",
		"CREATE TABLE db.t (`a` UInt8) ENGINE = Memory DEFINER = bob",
		"CREATE TABLE db.t (`a` UInt8) ENGINE =",
		"CREATE MATERIALIZED VIEW db.v EAGERLY TO db.t (`a` UInt8) AS SELECT 1 AS a",
		"CREATE MATERIALIZED VIEW db.v TO db.t EAGERLY (`a` UInt8) AS SELECT 1 AS a",
		"CREATE TABLE db.t (`a` UInt8) ENGINE = Memory COMMENT 'unterminated",
	} {
		layout, err := readLayout(statement)
		require.Error(t, err, statement)
		require.Nil(t, layout, statement)
	}
}
