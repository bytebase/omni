package ddlcorpus

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// MTRVerdicts are why no case raises an error mysql-test expects of a DDL
// statement, the verdicts mtr.tsv names besides case <id>.
var MTRVerdicts = map[string]string{
	"alternative":    "the test accepts another error, which a case raises",
	"debug":          "needs a debug build's fault injection",
	"engine":         "needs a storage engine the image lacks (NDB, ...)",
	"not-ddl":        "the --error belongs to another command than the statement",
	"os":             "needs a file system or platform state",
	"out-of-scope":   "raised for an object outside the corpus",
	"plugin":         "needs a plugin or component (keyring, ...)",
	"privileges":     "needs a user without a privilege",
	"replication":    "needs replication or Group Replication",
	"server-setting": "needs a server setting or restart no target starts with",
	"session":        "needs another session",
}

// An MTRRow is an mtr.tsv row.
type MTRRow struct {
	Line    int
	Kind    string
	Errno   int
	Case    string // the case that raises it, or ""
	Verdict string // why none does, when Case is ""
	Note    string
}

// LoadMTR reads dir's mtr.tsv.
func LoadMTR(dir string) ([]MTRRow, error) {
	var out []MTRRow
	err := ddlcorpus.ReadTSV(filepath.Join(dir, "mtr.tsv"), 4, func(line int, c []string) error {
		errno, err := strconv.Atoi(c[1])
		if err != nil {
			return fmt.Errorf("mtr.tsv:%d: errno %q", line, c[1])
		}
		r := MTRRow{Line: line, Kind: c[0], Errno: errno, Note: c[3]}
		if id, ok := strings.CutPrefix(c[2], "case "); ok {
			r.Case = id
		} else if _, ok := MTRVerdicts[c[2]]; ok {
			r.Verdict = c[2]
		} else {
			return fmt.Errorf("mtr.tsv:%d: verdict %q is neither case <id> nor one of MTRVerdicts", line, c[2])
		}
		out = append(out, r)
		return nil
	})
	return out, err
}

// CheckMTR holds mtr.tsv's cases to the answers: each names a case of the
// corpus that raises the error on some target it answers for.
func CheckMTR(rows []MTRRow, c *Corpus, old *ddlcorpus.Answers) []string {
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
			out = append(out, fmt.Sprintf("mtr.tsv:%d: no case %s", r.Line, r.Case))
			continue
		}
		byTarget := old.Text[r.Case]
		if len(byTarget) == 0 {
			continue // unanswered, which the corpus check reports
		}
		raised := false
		var got []string
		for _, text := range byTarget {
			res := ddlcorpus.ResultOf(text)
			if res == strconv.Itoa(r.Errno) {
				raised = true
				break
			}
			got = append(got, res)
		}
		if !raised {
			out = append(out, fmt.Sprintf("mtr.tsv:%d: %s raises error %d on no target (answers %s)", r.Line, r.Case, r.Errno, strings.Join(uniq(got), ", ")))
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
