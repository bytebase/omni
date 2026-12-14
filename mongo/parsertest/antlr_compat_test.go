package parsertest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/mongo/parser"
)

// TestANTLRExampleFiles reads every .js file from the ANTLR example directory,
// parses it through parser.Parse(), and validates that:
//  1. No error is returned.
//  2. At least one statement is produced.
//  3. Every statement has valid position tracking.
func TestANTLRExampleFiles(t *testing.T) {
	dir := filepath.Join("testdata")

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read examples directory: %v", err)
	}

	var jsFiles []os.DirEntry
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".js") {
			jsFiles = append(jsFiles, e)
		}
	}
	if len(jsFiles) == 0 {
		t.Fatal("no .js files found in examples directory")
	}

	t.Logf("Found %d .js example files", len(jsFiles))

	passed := 0
	failed := 0

	for _, f := range jsFiles {
		name := f.Name()
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("cannot read file: %v", err)
			}
			content := string(data)

			nodes, err := parser.Parse(content)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}

			if len(nodes) == 0 {
				t.Fatal("expected at least one statement, got 0")
			}

			for i, node := range nodes {
				if loc := node.GetLoc(); loc.Start < 0 || loc.End <= loc.Start {
					t.Errorf("stmt[%d] has the range %+v", i, loc)
				}
			}
		})
	}

	t.Logf("Results: %d passed, %d failed out of %d total", passed, failed, len(jsFiles))
}
