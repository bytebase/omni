package ddlcorpus

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// randomSnapshots are two states of one schema, with the values a readout
// meets: texts of several lines, with blank and indented ones, NULL, the
// empty string, an arrow, and what looks like a row's line.
func randomSnapshots(r *rand.Rand) (before, after *Snapshot) {
	values := []string{"", Null, "1", "a = b", "a: b", "one → two", "CREATE TABLE `t` (\n  `a` int,\n\n  `b` int\n)", "x\n", "+ tables  rel.t", "# no comment"}
	pick := func() string { return values[r.IntN(len(values))] }
	before, after = NewSnapshot(), NewSnapshot()
	for _, rel := range []string{"tables", "show create table"} {
		for k := range 6 {
			name := fmt.Sprintf("rel.t%d", k)
			row := &Row{Name: name, Cols: map[string]string{"A": pick(), "text": pick()}, Facts: map[string]string{"rebuilt: a new table id": "1"}}
			next := &Row{Name: name, Cols: map[string]string{}, Facts: map[string]string{"rebuilt: a new table id": fmt.Sprint(1 + r.IntN(2))}}
			for c, v := range row.Cols {
				switch r.IntN(4) {
				case 0:
					next.Cols[c] = pick()
				case 1: // the column goes
				default:
					next.Cols[c] = v
				}
			}
			if in := r.IntN(4); in != 0 {
				_ = before.Add(rel, name, row)
				if in == 1 {
					continue
				}
			}
			_ = after.Add(rel, name, next)
		}
	}
	return before, after
}

// TestReadChanges: a change reads back from an answer's text as the two
// snapshots gave it. Where both values hold an arrow, or neither, the change
// is told from them; where one does, it is not.
func TestReadChanges(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 500 {
		before, after := randomSnapshots(r)
		want := ChangesBetween(before, after)
		want = slices.DeleteFunc(want, func(c Change) bool {
			for col := range c.Old {
				if strings.Contains(c.Old[col], arrow) != strings.Contains(c.New[col], arrow) {
					return true
				}
			}
			return false
		})
		headers := map[string]bool{}
		for _, c := range want {
			headers[c.header()] = true
		}
		delta, err := Delta(before, after)
		if err != nil {
			t.Fatal(err)
		}
		got := ReadChanges("   ALTER TABLE t\nresult: ok\n" + changesText(delta))
		got = slices.DeleteFunc(got, func(c Change) bool { return !headers[c.header()] })
		byHeader := cmpopts.SortSlices(func(a, b Change) bool { return a.header() < b.header() })
		if diff := cmp.Diff(want, got, byHeader, cmpopts.EquateEmpty()); diff != "" {
			t.Fatalf("read back (-want +got):\n%s\nfrom\n%s", diff, strings.Join(delta, ""))
		}

		base, err := Baseline(after)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(ChangesBetween(NewSnapshot(), after), ReadBaseline(base), byHeader, cmpopts.EquateEmpty()); diff != "" {
			t.Fatalf("the baseline read back (-want +got):\n%s\nfrom\n%s", diff, base)
		}
	}
	if got := ReadChanges("result: ERROR 1\nmessage: no\n"); got != nil {
		t.Errorf("an answer with no changes reads as %v", got)
	}
}
