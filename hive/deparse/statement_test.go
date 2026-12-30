package deparse

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/hive/parser"
)

// TestPartitionSpec holds what a partition name states: the columns and
// values ADD PARTITION takes, Hive's escapes read back, and nothing for the
// partition a null value lives in.
func TestPartitionSpec(t *testing.T) {
	for _, partition := range []struct {
		name string
		spec string
		ok   bool
	}{
		{name: "dt=2024-01-01", spec: "`dt`='2024-01-01'", ok: true},
		{name: "dt=2024-01-01/hr=05", spec: "`dt`='2024-01-01', `hr`='05'", ok: true},
		// Hive escapes the characters that would end a level, name one, or spell
		// an escape, so a value holding any of them reads back whole.
		{name: "dt=a%2Fb", spec: "`dt`='a/b'", ok: true},
		{name: "dt=a%3Db/hr=a%2Fb", spec: "`dt`='a=b', `hr`='a/b'", ok: true},
		{name: "dt=a%25b", spec: "`dt`='a%b'", ok: true},
		{name: "dt=a%23b", spec: "`dt`='a#b'", ok: true},
		// A value's quote and backslash are the two a replay escapes again.
		{name: "dt=a%27b", spec: "`dt`='a\\'b'", ok: true},
		{name: "dt=a%5Cb", spec: "`dt`='a\\\\b'", ok: true},
		// Hive escapes a column's name as it escapes a value's.
		{name: "d%25t=2024-01-01", spec: "`d%t`='2024-01-01'", ok: true},
		{name: "d%3Di%2Fx=a%2Fb", spec: "`d=i/x`='a/b'", ok: true},
		{name: "dt=__HIVE_DEFAULT_PARTITION__", ok: false},
		{name: "dt=a/dt=__HIVE_DEFAULT_PARTITION__", ok: false},
		{name: "dt", ok: false},
	} {
		spec, ok := PartitionSpec(partition.name)
		require.Equal(t, partition.ok, ok, partition.name)
		require.Equal(t, partition.spec, spec, partition.name)
	}
}

// TestMaterializedViewQuery holds the text a materialized view's query
// replays from: the expansion, which quotes every name and, for a partitioned
// view, wraps the query in the projection Hive reads the partitions through, or
// the text the view was created with, which its normalisation may have left
// without the backquotes a name needs.
func TestMaterializedViewQuery(t *testing.T) {
	// p_events_mv's pair, as the pinned server states them.
	const (
		partitionedOriginal = "SELECT id, dt FROM omni_dump.events"
		partitionedExpanded = "SELECT `id`, `dt` FROM (SELECT `events`.`id`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`"
	)
	for _, query := range []struct {
		name        string
		original    string
		expanded    string
		partitioned bool
		want        string
	}{
		{
			name:     "a view whose partitions are not its own",
			original: "SELECT 1bad\nFROM omni_dump.z_users",
			expanded: "SELECT `z_users`.`1bad`\n\nFROM `omni_dump`.`z_users`",
			want:     "SELECT `z_users`.`1bad`\n\nFROM `omni_dump`.`z_users`",
		},
		{
			name:        "a partitioned view whose expansion quotes only names the text states",
			original:    partitionedOriginal,
			expanded:    partitionedExpanded,
			partitioned: true,
			want:        partitionedOriginal,
		},
		{
			name:        "a partitioned view whose expansion quotes a name the text lost",
			original:    "SELECT id AS it's, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `it's`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `it's`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a keyword",
			original:    "SELECT id AS select, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `select`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `select`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a number",
			original:    "SELECT id AS 123, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `123`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `123`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a name beginning with an underscore",
			original:    "SELECT id AS _id, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `_id`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `_id`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a name holding a dollar sign",
			original:    "SELECT id AS a$b, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `a$b`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `a$b`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a name beginning with a digit",
			original:    "SELECT id AS 1bad, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `1bad`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			// Hive's identifier begins with a letter or a digit, and the corpus
			// creates a view named that way from the text it states.
			want: "SELECT id AS 1bad, dt FROM omni_dump.events",
		},
		{
			name:        "a partitioned view whose expansion is no projection",
			original:    partitionedOriginal,
			expanded:    "SELECT `id`, `dt` FROM `omni_dump`.`events`",
			partitioned: true,
			want:        partitionedOriginal,
		},
		{
			name:        "a partitioned view whose literal holds a backquoted name",
			original:    "SELECT id, dt FROM omni_dump.events WHERE body = \"`x y`\"",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id`, `events`.`dt` FROM `omni_dump`.`events` WHERE `events`.`body` = \"`x y`\") `p_events_mv`",
			partitioned: true,
			want:        "SELECT id, dt FROM omni_dump.events WHERE body = \"`x y`\"",
		},
		{
			name:        "a projection over a query of its own",
			expanded:    "SELECT `a`, `dt` FROM (SELECT `x`.`a`, `x`.`dt` FROM (SELECT `b` AS `a`, `c` AS `dt` FROM `db`.`t`) `x`) `mv`",
			partitioned: true,
			want:        "SELECT `x`.`a`, `x`.`dt` FROM (SELECT `b` AS `a`, `c` AS `dt` FROM `db`.`t`) `x`",
		},
		{
			name:        "a query holding a parenthesis in a double-quoted literal",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `id`, `dt` FROM `db`.`t` WHERE `body` = \")\") `mv`",
			partitioned: true,
			want:        "SELECT `id`, `dt` FROM `db`.`t` WHERE `body` = \")\"",
		},
		{
			name:        "a query holding a parenthesis in a literal",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `id`, `dt` FROM `db`.`t` WHERE `note` = 'a ) note') `mv`",
			partitioned: true,
			want:        "SELECT `id`, `dt` FROM `db`.`t` WHERE `note` = 'a ) note'",
		},
	} {
		require.Equal(t, query.want, MaterializedViewQuery(query.original, query.expanded, query.partitioned), query.name)
	}
}

// TestPartitionSpecEscapesLineBreak holds a value Hive states with a line break in it: the
// literal escapes the break, so a restore reaches the statement whole instead of
// the splitter cutting it at the value's own semicolon.
func TestPartitionSpecEscapesLineBreak(t *testing.T) {
	// Hive names the partition by its directory and percent-encodes the break.
	spec, ok := PartitionSpec("dt=a%3B%0Ab")
	require.True(t, ok)
	require.Equal(t, "`dt`='a;\\nb'", spec)

	script := "ALTER TABLE `db`.`t` ADD PARTITION (" + spec + ") LOCATION 'file:/tmp/db/t/dt=a%3B%0Ab';\n"
	segments := parser.Split(script)
	require.Len(t, segments, 2)
	require.True(t, segments[1].Empty())
}
