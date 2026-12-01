package catalog

import "testing"

// The server picks what these SYSTEM_TIME partitionings leave out, so the
// stored tables differ while the declared ones are the same schema.
func TestDiffPartitionsFoldsServerChosenSystemTime(t *testing.T) {
	const versioned = "CREATE TABLE t (id INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME "
	for _, tc := range []struct {
		name, a, b string
		changed    bool
	}{
		{"default partition count", "LIMIT 10", "LIMIT 10 PARTITIONS 2", false},
		{"STARTS left out", "INTERVAL 1 DAY", "INTERVAL 1 DAY STARTS TIMESTAMP'2026-11-13 00:00:00'", false},
		{"STARTS as a date", "INTERVAL 1 DAY STARTS '2026-11-13'", "INTERVAL 1 DAY STARTS TIMESTAMP'2026-11-13 00:00:00'", false},
		{"AUTO history grown", "INTERVAL 1 DAY STARTS '2026-11-01 00:00:00' AUTO PARTITIONS 3", "INTERVAL 1 DAY STARTS TIMESTAMP'2026-11-01 00:00:00' AUTO PARTITIONS 14", false},
		{"AUTO count left out", "LIMIT 100 AUTO", "LIMIT 100 AUTO PARTITIONS 5", false},
		{"AUTO listed history grown", "INTERVAL 1 DAY AUTO (PARTITION h0 HISTORY, PARTITION c CURRENT COMMENT 'x')", "INTERVAL 1 DAY AUTO (PARTITION h0 HISTORY, PARTITION p1 HISTORY, PARTITION c CURRENT COMMENT 'x')", false},
		{"AUTO list against count", "LIMIT 10 AUTO (PARTITION p0 HISTORY, PARTITION pn CURRENT)", "LIMIT 10 AUTO PARTITIONS 6", false},
		{"AUTO CURRENT comment changed", "LIMIT 10 AUTO (PARTITION p0 HISTORY, PARTITION pn CURRENT COMMENT 'x')", "LIMIT 10 AUTO (PARTITION p0 HISTORY, PARTITION pn CURRENT COMMENT 'y')", true},
		{"AUTO history renamed", "LIMIT 10 AUTO (PARTITION h0 HISTORY, PARTITION pn CURRENT)", "LIMIT 10 AUTO PARTITIONS 4", true},
		{"AUTO interval changed", "INTERVAL 1 DAY AUTO", "INTERVAL 1 HOUR AUTO", true},
		{"AUTO STARTS changed", "INTERVAL 1 DAY STARTS '2026-11-01 00:00:00' AUTO", "INTERVAL 1 DAY STARTS '2026-11-02 00:00:00' AUTO", true},
		{"AUTO added", "INTERVAL 1 DAY PARTITIONS 3", "INTERVAL 1 DAY AUTO PARTITIONS 3", true},
		{"count without AUTO", "INTERVAL 1 DAY PARTITIONS 3", "INTERVAL 1 DAY PARTITIONS 4", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, to := loadCat(t, dbDDL+versioned+tc.a+";"), loadCat(t, dbDDL+versioned+tc.b+";")
			te := findTable(Diff(from, to), "t")
			if got := te != nil && te.PartitionChanged; got != tc.changed {
				t.Errorf("PartitionChanged = %v, want %v", got, tc.changed)
			}
		})
	}
}
