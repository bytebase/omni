// Command compatcheck fails a change to committed engine answers that only a
// recording may make. It compares each compat.tsv, simulate.tsv and span.tsv the
// commits since <base> change with the file at their merge base (see
// compat.Guard), fails a change to a recorded corpus's answers that touches
// nothing a recording reads (recorded), and fails a pin bump that also changes
// non-test Go code: a pin bump's diff must be what the release changed, so
// omni's fixes go in later changes. A pin bump is a file recorded at a new
// pin, as its # pin: line shows; an edit to pins.tsv alone bumps nothing.
//
// CI runs it on every pull request. From the repo root:
//
//	go run ./enginetest/cmd/compatcheck origin/main
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/enginetest/simulate"
	"github.com/bytebase/omni/enginetest/span"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: compatcheck <base-ref>")
		os.Exit(2)
	}
	base := os.Args[1]
	mergeBase := strings.TrimSpace(git("merge-base", base, "HEAD"))
	changed := strings.Fields(git("diff", "--name-only", base+"...HEAD"))

	bumped := map[string]bool{}
	var code, guarded []string
	for _, f := range changed {
		if strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") {
			code = append(code, f)
		}
		guard := guards[path.Base(f)]
		if guard == nil {
			continue
		}
		before, ok := show(mergeBase, f)
		if !ok {
			continue // a new file: every row is new
		}
		after, ok := show("HEAD", f)
		if !ok {
			continue // a deleted file
		}
		problems, repinned, err := guard(mergeBase+":"+f, before, f, after)
		if err != nil {
			fail(err)
		}
		for _, msg := range problems {
			guarded = append(guarded, f+": "+msg)
		}
		if repinned {
			bumped[top(f)] = true
		}
	}

	var problems []string
	if len(bumped) > 0 && len(code) > 0 {
		problems = append(problems, fmt.Sprintf("a pin bump changes the pin and the recorded answers only, but this change also edits %s; fix omni in a separate change",
			strings.Join(code, ", ")))
	}
	problems = append(problems, guarded...)
	problems = append(problems, unrecorded(changed)...)
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "compatcheck: %d problems:\n%s\n", len(problems), strings.Join(problems, "\n"))
		os.Exit(1)
	}
	fmt.Println("compatcheck: committed answers change only as recordings change them")
}

// guards holds each kind of committed answer file to its rules: what a
// change may not do to it, and whether the change recorded it at a new pin.
var guards = map[string]func(beforeName string, before []byte, afterName string, after []byte) ([]string, bool, error){
	"compat.tsv": func(beforeName string, before []byte, afterName string, after []byte) ([]string, bool, error) {
		b, err := compat.Parse(beforeName, before)
		if err != nil {
			return nil, false, err
		}
		a, err := compat.Parse(afterName, after)
		if err != nil {
			return nil, false, err
		}
		return compat.Guard(b, a), compat.PinChanged(b, a), nil
	},
	"simulate.tsv": func(beforeName string, before []byte, afterName string, after []byte) ([]string, bool, error) {
		b, err := simulate.Parse(beforeName, before)
		if err != nil {
			return nil, false, err
		}
		a, err := simulate.Parse(afterName, after)
		if err != nil {
			return nil, false, err
		}
		return simulate.Guard(b, a), simulate.PinChanged(b, a), nil
	},
	"span.tsv": func(beforeName string, before []byte, afterName string, after []byte) ([]string, bool, error) {
		b, err := span.Parse(beforeName, before)
		if err != nil {
			return nil, false, err
		}
		a, err := span.Parse(afterName, after)
		if err != nil {
			return nil, false, err
		}
		return span.Guard(b, a), span.PinChanged(b, a), nil
	},
}

// recorded holds each corpus whose answers a recording writes whole, by the
// directories of those answers, and what a recording reads: the change that
// moves an answer touches one of these too, or the answer was edited by hand.
// A verify run (OMNI_RECORD=verify) is what checks the answers against the
// servers; this checks only that a change gives a recording a reason.
var recorded = []struct {
	answers []string
	inputs  []string
}{{
	// pg/catalog's DDL corpus: docs/specs/2026-12-17-pg-ddl-behavior-across-releases-design.md, section 7.
	answers: []string{
		"pg/catalog/testdata/exec/answers/",
		"pg/catalog/testdata/exec/setups/",
		"pg/catalog/testdata/exec/baseline/",
		"pg/catalog/testdata/exec/objects/",
		"pg/catalog/testdata/exec/index.tsv",
	},
	inputs: []string{
		"pg/catalog/testdata/exec/cases/",
		"pg/catalog/testdata/exec/fixture/",
		"pg/catalog/testdata/exec/kinds.tsv",
		"pg/catalog/testdata/exec/dependents.tsv",
		"pg/catalog/testdata/exec/swaps.tsv",
		"pg/internal/ddlcorpus/",
		"pg/internal/testcontainer/",
		"pg/testdata/pins.tsv",
	},
}}

// unrecorded fails an answer that changes with none of its recording's inputs.
func unrecorded(changed []string) []string {
	var problems []string
	for _, c := range recorded {
		var moved []string
		input := false
		for _, f := range changed {
			if under(f, c.answers) {
				moved = append(moved, f)
			}
			if under(f, c.inputs) {
				input = true
			}
		}
		if len(moved) > 0 && !input {
			problems = append(problems, fmt.Sprintf("%s change with none of what a recording reads (%s); record them again rather than editing them",
				strings.Join(moved, ", "), strings.Join(c.inputs, ", ")))
		}
	}
	return problems
}

// under reports whether a repo path is one of paths or inside one of them.
func under(f string, paths []string) bool {
	for _, p := range paths {
		if f == p || strings.HasSuffix(p, "/") && strings.HasPrefix(f, p) {
			return true
		}
	}
	return false
}

// top returns the top-level directory of a repo path: its engine.
func top(f string) string {
	dir, _, _ := strings.Cut(f, "/")
	return dir
}

// show returns a file's content at a revision, and false if it has none there.
func show(rev, f string) ([]byte, bool) {
	out, err := exec.Command("git", "show", rev+":"+f).Output()
	if err != nil {
		return nil, false
	}
	return out, true
}

func git(args ...string) string {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		fail(fmt.Errorf("git %s: %w", strings.Join(args, " "), err))
	}
	return string(out)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "compatcheck:", err)
	os.Exit(1)
}
