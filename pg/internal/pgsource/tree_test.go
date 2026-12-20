package pgsource

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tags are the source tags of pg/testdata/sources.tsv, oldest first.
func tags(t testing.TB) []string {
	t.Helper()
	b, err := os.ReadFile(sources)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, strings.Split(line, "\t")[0])
	}
	return out
}

func TestTree(t *testing.T) {
	for _, tag := range tags(t) {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			root := Tree(t, tag)
			for _, f := range []string{"src/backend/parser/gram.y", "src/backend/utils/errcodes.txt", "src/include/nodes/parsenodes.h"} {
				if _, err := os.Stat(filepath.Join(root, f)); err != nil {
					t.Errorf("%s: %v", tag, err)
				}
			}
			if again := Tree(t, tag); again != root {
				t.Errorf("Tree(%s) moved from %s to %s", tag, root, again)
			}
		})
	}
}
