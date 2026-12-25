package ddlcorpus

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// A VendorTest is a row of the table that pairs the errors an engine's own
// test suite expects of a DDL statement with the cases that raise them, such
// as MySQL's mtr.tsv.
type VendorTest struct {
	Line    int
	Kind    string // the statement's
	Errno   int
	Case    string // the case that raises it, or ""
	Verdict string // why none does, when Case is ""
	Note    string
}

// LoadVendorTests reads the table at path: kind, errno, "case <id>" or one of
// verdicts, note. verdicts are the reasons no case raises an error, each with
// what it means.
func LoadVendorTests(path string, verdicts map[string]string) ([]VendorTest, error) {
	var out []VendorTest
	file := filepath.Base(path)
	err := ReadTSV(path, 4, func(line int, c []string) error {
		errno, err := strconv.Atoi(c[1])
		if err != nil {
			return fmt.Errorf("%s:%d: errno %q", file, line, c[1])
		}
		r := VendorTest{Line: line, Kind: c[0], Errno: errno, Note: c[3]}
		if id, ok := strings.CutPrefix(c[2], "case "); ok {
			r.Case = id
		} else if _, ok := verdicts[c[2]]; ok {
			r.Verdict = c[2]
		} else {
			return fmt.Errorf("%s:%d: %q is neither case <id> nor a verdict", file, line, c[2])
		}
		out = append(out, r)
		return nil
	})
	return out, err
}

// CheckVendorTests holds the table's cases to the answers: each names a
// case of the corpus that raises the error on some target it answers for.
// file is the table's name, as problems write it.
func CheckVendorTests(file string, rows []VendorTest, c *Corpus, old *Answers) []string {
	ids := map[string]bool{}
	for _, f := range c.Families {
		for _, cs := range f.Cases {
			ids[cs.ID] = true
		}
	}
	var out []string
	for _, r := range rows {
		if r.Case == "" {
			continue
		}
		if !ids[r.Case] {
			out = append(out, fmt.Sprintf("%s:%d: no case %s", file, r.Line, r.Case))
			continue
		}
		byTarget := old.Text[r.Case]
		if len(byTarget) == 0 {
			continue // unanswered, which the corpus check reports
		}
		raised := false
		var got []string
		for _, text := range byTarget {
			res := ResultOf(text)
			if res == strconv.Itoa(r.Errno) {
				raised = true
				break
			}
			got = append(got, res)
		}
		if !raised {
			out = append(out, fmt.Sprintf("%s:%d: %s raises error %d on no target (answers %s)", file, r.Line, r.Case, r.Errno, strings.Join(uniq(got), ", ")))
		}
	}
	return out
}

// uniq is s sorted, without repeats.
func uniq(s []string) []string {
	out := slices.Clone(s)
	slices.Sort(out)
	return slices.Compact(out)
}
