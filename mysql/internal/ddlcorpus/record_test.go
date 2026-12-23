package ddlcorpus

import (
	"testing"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

func TestClean(t *testing.T) {
	for _, c := range []struct{ release, in, want string }{
		{"5.7.44", "Error on rename of './rel/t_part#P#P0' to './rel/t_swap' (errno: 137 - No more records (read after end of file))",
			"Error on rename of './rel/t_part#P#P0' to './rel/t_swap' (errno: *)"},
		{"5.7.44", "Error on rename of './rel/t_part#P#P0' to './rel/t_swap' (errno: 0 - Success)",
			"Error on rename of './rel/t_part#P#P0' to './rel/t_swap' (errno: *)"},
		{"8.0.46", "Error on rename of './rel/t_p0' to './rel/t_newparent' (errno: 150 - Foreign key constraint is incorrectly formed)",
			"Error on rename of './rel/t_p0' to './rel/t_newparent' (errno: 150 - Foreign key constraint is incorrectly formed)"},
		{"8.0.46", "Error on rename of './mysql/innodb_index_stats' to './mysql/#sql-1_2' (errno: 138 - Unsupported extension used for table)",
			"Error on rename of './mysql/innodb_index_stats' to './mysql/#sql-*' (errno: 138 - Unsupported extension used for table)"},
		{"5.7.16", "Table 't_new' is read only", "Table 't_new' is read only"},
	} {
		if got := clean(ddlcorpus.MustVersion(c.release), c.in); got != c.want {
			t.Errorf("clean(%s, %q) = %q, want %q", c.release, c.in, got, c.want)
		}
	}
}
